// claude-monitor daemon — watches Claude Code JSONL session files and
// broadcasts activity over WebSocket, with a REST API for session data.
package main

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/zxela/claude-monitor/internal/docker"
	"github.com/zxela/claude-monitor/internal/hub"
	"github.com/zxela/claude-monitor/internal/parser"
	"github.com/zxela/claude-monitor/internal/pipeline"
	"github.com/zxela/claude-monitor/internal/repo"
	"github.com/zxela/claude-monitor/internal/session"
	"github.com/zxela/claude-monitor/internal/sessionquery"
	"github.com/zxela/claude-monitor/internal/store"
	"github.com/zxela/claude-monitor/internal/store/migrations"
	"github.com/zxela/claude-monitor/internal/update"
	"github.com/zxela/claude-monitor/internal/watcher"
	_ "modernc.org/sqlite"
)

// version is set by -ldflags at build time.
var version = "dev"

// writeJSON writes a JSON success response, logging any encoding error.
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("json encode error: %v", err)
	}
}

// writeJSONError writes a JSON error response with the given message and status code.
func writeJSONError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": msg}); err != nil {
		log.Printf("json encode error response: %v", err)
	}
}

// guardedMethods is the set of HTTP verbs probed against the mux to discover
// which method(s) a known API/ws path actually accepts. Order is the Allow
// header order.
var guardedMethods = []string{http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete, http.MethodPatch}

// apiMethodGuard wraps the static FileServer so wrong-method requests to known
// /api or /ws paths return 405 + Allow instead of a bare 404. Non-API paths,
// and unknown /api paths (no registered route), fall through to the FileServer.
func apiMethodGuard(mux *http.ServeMux, next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/ws" {
			next.ServeHTTP(w, r)
			return
		}

		// Probe each method: if a probe resolves to a concrete registered
		// pattern (not the catch-all "/"), that method is allowed for this path.
		var allowed []string
		for _, m := range guardedMethods {
			if m == r.Method {
				continue // the real method already failed to match (we're the catch-all)
			}
			probe, _ := http.NewRequest(m, r.URL.Path, nil)
			if _, pattern := mux.Handler(probe); pattern != "" && pattern != "/" {
				allowed = append(allowed, m)
			}
		}

		if len(allowed) == 0 {
			// No registered route for this path under any method — genuinely unknown.
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Set("Allow", strings.Join(allowed, ", "))
		writeJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

//go:embed static
var staticFiles embed.FS

// broadcastEvent is the envelope sent to WebSocket clients.
type broadcastEvent struct {
	Event   string           `json:"event"`
	Session *session.Session `json:"session,omitempty"`
	Data    *parser.Event    `json:"data,omitempty"`
}

// repeatable is a flag.Value that accumulates multiple --watch values.
type repeatable []string

func (r *repeatable) String() string { return fmt.Sprintf("%v", *r) }
func (r *repeatable) Set(v string) error {
	*r = append(*r, v)
	return nil
}

func handleMigrate(args []string) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("cannot determine home directory: %v", err)
	}
	dbPath, err := openDataDir(homeDir)
	if err != nil {
		log.Fatalf("cannot create data directory: %v", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("cannot open database: %v", err)
	}

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		log.Fatalf("cannot set WAL mode: %v", err)
	}

	sub := ""
	if len(args) > 0 {
		sub = args[0]
	}

	switch sub {
	case "", "up":
		applied, err := migrations.RunUp(db)
		if err != nil {
			db.Close()
			log.Fatalf("migration failed: %v", err)
		}
		if applied == 0 {
			current, _, _, _ := migrations.Status(db)
			fmt.Printf("Schema version: %d (up to date)\n", current)
		} else {
			current, _, _, _ := migrations.Status(db)
			fmt.Printf("Applied %d migration(s). Schema version: %d (up to date)\n", applied, current)
		}

	case "status":
		current, latest, pending, err := migrations.Status(db)
		if err != nil {
			db.Close()
			log.Fatalf("cannot read status: %v", err)
		}
		fmt.Printf("Database: %s\n", dbPath)
		fmt.Printf("Schema version: %d (latest: %d)\n", current, latest)
		if len(pending) > 0 {
			fmt.Println("Pending migrations:")
			for _, name := range pending {
				fmt.Printf("  - %s\n", name)
			}
		} else {
			fmt.Println("No pending migrations.")
		}

	case "rollback":
		name, err := migrations.RunDown(db)
		if err != nil {
			db.Close()
			log.Fatalf("rollback failed: %v", err)
		}
		current, _, _, _ := migrations.Status(db)
		fmt.Printf("Rolled back: %s\nSchema version: %d\n", name, current)

	default:
		db.Close()
		fmt.Fprintf(os.Stderr, "Unknown migrate command: %s\nUsage: claude-monitor migrate [status|rollback]\n", sub)
		os.Exit(1)
	}
	db.Close()
}

func handleHook(args []string) {
	sub := ""
	if len(args) > 0 {
		sub = args[0]
	}

	switch sub {
	case "install":
		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Fatalf("cannot determine home directory: %v", err)
		}

		// Install the hook scripts
		hookDir := filepath.Join(homeDir, ".claude-monitor", "hooks")
		if err := os.MkdirAll(hookDir, 0o755); err != nil {
			log.Fatalf("cannot create hooks directory: %v", err)
		}

		hookScript := filepath.Join(hookDir, "ensure-running.sh")
		scriptContent := `#!/bin/sh
# Claude Code SessionStart hook — ensures claude-monitor is running.
if curl -sf http://127.0.0.1:${CLAUDE_MONITOR_PORT:-7700}/health >/dev/null 2>&1; then
  exit 0
fi
nohup claude-monitor ${CLAUDE_MONITOR_ARGS:-} >/dev/null 2>&1 &
for i in 1 2 3; do
  sleep 0.5
  if curl -sf http://127.0.0.1:${CLAUDE_MONITOR_PORT:-7700}/health >/dev/null 2>&1; then
    echo "claude-monitor started on http://127.0.0.1:${CLAUDE_MONITOR_PORT:-7700}"
    exit 0
  fi
done
echo "claude-monitor started in background"
`
		if err := os.WriteFile(hookScript, []byte(scriptContent), 0o755); err != nil {
			log.Fatalf("cannot write hook script: %v", err)
		}

		endScript := filepath.Join(hookDir, "session-end.sh")
		// Claude Code gives SessionEnd hooks 1.5s by default.
		endContent := `#!/bin/sh
# Claude Code SessionEnd hook — tells claude-monitor the session is over.
curl -s --max-time 1 -X POST -H 'Content-Type: application/json' --data-binary @- \
  "http://127.0.0.1:${CLAUDE_MONITOR_PORT:-7700}/api/hooks/session-end" >/dev/null 2>&1
exit 0
`
		if err := os.WriteFile(endScript, []byte(endContent), 0o755); err != nil {
			log.Fatalf("cannot write hook script: %v", err)
		}

		// Print the settings.json snippet for the user
		fmt.Println("Hook scripts installed to:")
		fmt.Println(" ", hookScript)
		fmt.Println(" ", endScript)
		fmt.Println()
		fmt.Println("Add this to your ~/.claude/settings.json (or .claude/settings.json):")
		fmt.Println()
		fmt.Printf(`{
  "hooks": {
    "SessionStart": [
      {
        "matcher": ".*",
        "hooks": [
          {
            "type": "command",
            "command": "%s"
          }
        ]
      }
    ],
    "SessionEnd": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "%s"
          }
        ]
      }
    ]
  }
}
`, hookScript, endScript)
		fmt.Println()
		fmt.Println("claude-monitor will auto-start when you open Claude Code, and mark sessions ended when they finish.")

	default:
		fmt.Fprintf(os.Stderr, "Usage: claude-monitor hook install\n")
		fmt.Fprintf(os.Stderr, "\nInstalls Claude Code hooks that auto-start claude-monitor on session start and report when a session ends.\n")
		os.Exit(1)
	}
}

// statusRecorder wraps http.ResponseWriter to capture the status code.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// loggingMiddleware logs method, path, status code, and duration for each request.
// Long-lived connections (WebSocket and SSE) are passed through without logging.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/ws") {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
	})
}

const swaggerInit = `
SwaggerUIBundle({
  url: '/api/openapi.yaml',
  dom_id: '#swagger-ui',
  presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset],
  layout: "BaseLayout"
});
`

// Pinned with SRI: the page runs on the API's origin, so a hijacked floating
// @5 release would have full read access to session data.
const swaggerHTML = `<!DOCTYPE html>
<html><head>
<title>Claude Monitor API</title>
<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.34.1/swagger-ui.css" integrity="sha384-4c3vsE5f+trhFyHrFrLM1fFGUn531NIaC7dcqEWIJdoRQJ5CkJbSuSCwXLpaS1KF" crossorigin="anonymous">
</head><body>
<div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5.34.1/swagger-ui-bundle.js" integrity="sha384-XFYN47VzPiDY6qPtxYKg0nqUeW/upo20xf1j2SUE7gT/i35FJB4cuS/71Iegzk8Z" crossorigin="anonymous"></script>
<script>` + swaggerInit + `</script>
</body></html>`

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.SetOutput(os.Stderr)

	port := flag.Int("port", 7700, "HTTP listen port")
	bind := flag.String("bind", "127.0.0.1", "address to bind to (use 0.0.0.0 for all interfaces)")
	broadcast := flag.Bool("broadcast", false, "listen on all interfaces (shorthand for --bind 0.0.0.0)")
	var extraPaths repeatable
	flag.Var(&extraPaths, "watch", "additional directory to watch (repeatable)")
	var allowedHosts repeatable
	flag.Var(&allowedHosts, "allowed-host", "extra hostname the UI may be reached by, besides localhost and IP addresses (repeatable)")
	dockerEnabled := flag.Bool("docker", false, "auto-discover .claude/projects mounts from running Docker containers")
	dockerSocket := flag.String("docker-socket", "/var/run/docker.sock", "path to Docker socket")
	swaggerEnabled := flag.Bool("swagger", false, "deprecated: API docs are always served at /api (flag retained for backward compatibility, no effect)")
	rebuildHistory := flag.Bool("rebuild-history", false, "re-read every JSONL file from the start instead of resuming from saved offsets, and re-run the one-time v013 workflow-identity backfill")
	// Handle --version before any other initialization.
	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "-version") {
		fmt.Printf("claude-monitor %s\n", version)
		os.Exit(0)
	}

	// Handle subcommands before flag.Parse().
	if len(os.Args) >= 2 && os.Args[1] == "migrate" {
		handleMigrate(os.Args[2:])
		return
	}
	if len(os.Args) >= 2 && os.Args[1] == "hook" {
		handleHook(os.Args[2:])
		return
	}

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `claude-monitor — real-time observability dashboard for Claude Code sessions.

Usage:
  claude-monitor [flags]
  claude-monitor hook install
  claude-monitor migrate [status|rollback]
  claude-monitor --version

Flags:
`)
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, `
Environment:
  CLAUDE_MONITOR_NO_UPDATE_CHECK=1   Disable startup update check

Data:
  Session history is stored in ~/.claude-monitor/history.db

Examples:
  claude-monitor                                  # Start with defaults (localhost:7700)
  claude-monitor --port 8080 --watch /extra/path  # Custom port + extra watch dir
  claude-monitor --broadcast                      # All interfaces (API docs always at /api)
  claude-monitor --rebuild-history                # Re-read all history from scratch
`)
	}

	flag.Parse()

	// --broadcast is shorthand for --bind 0.0.0.0
	if *broadcast {
		*bind = "0.0.0.0"
	}

	// Claim the port before touching the database. A second daemon (two Claude
	// Code sessions starting at once, each running the SessionStart hook) would
	// otherwise migrate and replay all history into the shared DB, then fail to
	// bind and exit 0.
	addr := fmt.Sprintf("%s:%d", *bind, *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("cannot listen on %s (is claude-monitor already running?): %v", addr, err)
	}
	// Serve right away so clients get a fast 503 during startup (migrations,
	// history replay) instead of a connection that hangs until it finishes.
	var appHandler atomic.Value // http.Handler, stored once startup completes
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h, _ := appHandler.Load().(http.Handler)
			if h == nil {
				http.Error(w, "starting", http.StatusServiceUnavailable)
				return
			}
			h.ServeHTTP(w, r)
		}),
		ReadTimeout: 15 * time.Second,
		IdleTimeout: 60 * time.Second,
		// WriteTimeout intentionally omitted: WebSocket (54s ping) and SSE
		// streams need long-lived writes. Per-write deadlines are enforced
		// by gorilla/websocket writeWait and http.ResponseController.
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	// Auto-enable Docker discovery if the socket exists and --docker wasn't explicitly set.
	if !*dockerEnabled {
		if _, err := os.Stat(*dockerSocket); err == nil {
			*dockerEnabled = true
			log.Println("docker socket found, auto-enabling container discovery")
		}
	}

	sessionStore := session.NewStore()
	h := hub.NewHub()

	// Open SQLite database.
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("cannot determine home directory: %v", err)
	}
	dbPath, err := openDataDir(homeDir)
	if err != nil {
		log.Fatalf("cannot create data directory: %v", err)
	}
	historyDB, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("cannot open database: %v", err)
	}

	// One-time, idempotent v013 identity backfill: link agent transcripts that
	// predate Workstream-2 identity stamping (parent_id/workflow_id/agent_id/
	// agent_kind). Runs synchronously AFTER migrations (inside store.Open) and
	// BEFORE the watcher's bootstrap scan (fw.Start below), so live ingestion sees
	// already-linked rows. It is marker-guarded (settings key "backfill_v013_done")
	// so steady-state startups short-circuit with no walk; --rebuild-history
	// forces it past the marker. Include any --watch dirs so agent transcripts
	// under custom watch paths are linked too.
	backfillPaths := append(store.DefaultBackfillBasePaths(), []string(extraPaths)...)
	if res, err := historyDB.RunBackfillV013(backfillPaths, *rebuildHistory); err != nil {
		// Never Fatalf: a partial/failed backfill must not block the daemon. The
		// marker stays unset so it retries on the next start.
		log.Printf("warning: backfill v013 failed (will retry next start): %v", err)
	} else if res.Scanned > 0 || res.Updated > 0 {
		log.Printf("backfill v013: scanned=%d updated=%d skipped=%d errors=%d",
			res.Scanned, res.Updated, res.Skipped, res.Errors)
	}

	prices := parser.Prices()
	if err := loadPricing(historyDB, prices); err != nil {
		log.Printf("warning: could not load model pricing from DB: %v", err)
	} else {
		log.Printf("loaded model pricing entries from DB")
	}

	// Load preview_max_length setting and apply to parser.
	if v, err := historyDB.GetSetting("preview_max_length"); err == nil {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			parser.SetPreviewMaxLength(n)
			log.Printf("preview_max_length set to %d", n)
		}
	}

	// Repo resolver with persisted cwd→repo cache.
	resolver := repo.NewResolver(repo.ExecGit{})
	if cached, err := historyDB.LoadCwdRepos(); err == nil {
		resolver.LoadCache(cached)
	}

	fw, err := watcher.New([]string(extraPaths))
	if err != nil {
		historyDB.Close()
		log.Fatalf("failed to create watcher: %v", err)
	}
	defer historyDB.Close()

	// Create pipeline with broadcast callback.
	pipe := pipeline.New(sessionStore, historyDB, resolver, func(event *parser.Event, sess *session.Session, isNew, sendDetail bool) {
		// Always send session_update
		eventType := "session_update"
		if isNew {
			eventType = "session_new"
		}
		payload, err := json.Marshal(broadcastEvent{
			Event:   eventType,
			Session: sess,
		})
		if err != nil {
			log.Printf("broadcast marshal error: %v", err)
		} else {
			h.Broadcast(payload)
		}

		// Send full event detail for meaningful events
		if sendDetail {
			detail, err := json.Marshal(broadcastEvent{
				Event:   "event",
				Session: sess,
				Data:    event,
			})
			if err != nil {
				log.Printf("broadcast marshal error: %v", err)
			} else {
				h.Broadcast(detail)
			}
		}
	})
	defer pipe.Stop()

	// Bootstrap callback: process through pipeline (no broadcast — handled internally).
	fw.SetBootstrapCallback(func(ev watcher.Event) {
		pipe.Process(ev)
	})

	// Resume each file from where the last run persisted it; files without a
	// usable offset (first run, truncated, replaced) are read from the start.
	if *rebuildHistory {
		log.Println("--rebuild-history: re-reading all history from the start")
	} else if saved, err := historyDB.LoadFileOffsets(); err != nil {
		log.Printf("warning: could not load file offsets, re-reading all history: %v", err)
	} else {
		offsets := make(map[string]watcher.FileOffset, len(saved))
		for _, o := range saved {
			offsets[o.Path] = watcher.FileOffset{Offset: o.Offset, Inode: o.Inode}
		}
		fw.Resume(offsets, pipe.Restore)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start hub and watcher.
	go h.Run()

	// Check for updates in the background (non-blocking).
	// Issue 40: cache env var to avoid double-read.
	noUpdateCheck := os.Getenv("CLAUDE_MONITOR_NO_UPDATE_CHECK")
	if noUpdateCheck != "1" && noUpdateCheck != "true" {
		go func() {
			rel, err := update.CheckLatest(version)
			if err != nil {
				log.Printf("update check: %v", err)
				return
			}
			if rel != nil {
				log.Printf("update available: %s (current: %s) — %s", rel.Version, version, rel.URL)
				payload, err := json.Marshal(map[string]string{
					"event":   "update_available",
					"version": rel.Version,
					"url":     rel.URL,
				})
				if err == nil {
					h.Broadcast(payload)
				}
			}
		}()
	}

	events := fw.Start(ctx)

	var dc *docker.Client
	if *dockerEnabled {
		dc = docker.NewClient(*dockerSocket)
		dockerCh, err := docker.Watch(ctx, dc, 5*time.Second)
		if err != nil {
			log.Printf("docker discovery: %v (continuing without Docker)", err)
		} else {
			go func() {
				for {
					select {
					case ev, ok := <-dockerCh:
						if !ok {
							return
						}
						if ev.Added {
							log.Printf("docker: watching %s (%s)", ev.HostPath, ev.ContainerName)
							fw.Add(ev.HostPath, ev.ContainerName)
						} else {
							log.Printf("docker: stopped watching %s (%s)", ev.HostPath, ev.ContainerName)
							fw.Remove(ev.HostPath)
						}
					case <-ctx.Done():
						return
					}
				}
			}()
		}
	}

	// Process watcher events through the pipeline.
	// The pipeline handles: parse → resolve repo → apply session → broadcast + batch persist.
	eventsDone := make(chan struct{})
	go func() {
		for ev := range events {
			pipe.Process(ev)
		}
		close(eventsDone)
	}()

	// Poll for dropped events every 5 seconds and broadcast a warning if the count increases.
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		var lastDropped int64
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				current := fw.DroppedEvents()
				if current > lastDropped {
					delta := current - lastDropped
					lastDropped = current
					payload, err := json.Marshal(map[string]any{
						"type":  "dropped_events",
						"count": current,
						"delta": delta,
					})
					if err == nil {
						h.Broadcast(payload)
					}
					log.Printf("warning: %d event(s) dropped (total: %d) — event channel was full", delta, current)
				}
			}
		}
	}()

	// Retention compaction — runs hourly, compresses/deletes old event content.
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				hotDays := defaultHotDays
				warmDays := defaultWarmDays
				if v, err := historyDB.GetSetting("retention_hot_days"); err == nil {
					if n, err := strconv.Atoi(v); err == nil && n > 0 {
						hotDays = n
					}
				}
				if v, err := historyDB.GetSetting("retention_warm_days"); err == nil {
					if n, err := strconv.Atoi(v); err == nil && n > 0 {
						warmDays = n
					}
				}
				if compressed, err := historyDB.CompactHotToWarm(hotDays); err != nil {
					log.Printf("retention compact hot→warm error: %v", err)
				} else if compressed > 0 {
					log.Printf("retention: compressed %d event content entries (hot→warm)", compressed)
				}
				if deleted, err := historyDB.CompactWarmToCold(warmDays); err != nil {
					log.Printf("retention compact warm→cold error: %v", err)
				} else if deleted > 0 {
					log.Printf("retention: deleted %d event content entries (warm→cold)", deleted)
				}
			}
		}
	}()

	// HTTP routes — handlers are defined in handlers.go.
	queries := sessionquery.New(sessionStore, historyDB)
	mux := http.NewServeMux()

	// Static files — strip the "static/" prefix from embedded FS.
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		// fs.Sub on an embedded FS should never fail.
		panic(fmt.Sprintf("static embed error: %v", err))
	}
	fileServer := http.FileServer(http.FS(staticFS))
	// The catch-all at "/" would otherwise swallow method mismatches that
	// ServeMux would surface as 405 for known API routes, returning a bare 404.
	// For /api and /ws paths, probe the mux with each HTTP method to detect a
	// registered route; if one exists, the verb was wrong, so respond 405 with
	// an Allow header. Genuinely unknown paths still fall through to 404 (static
	// FileServer), and non-API paths are served as static/SPA assets unchanged.
	mux.Handle("/", apiMethodGuard(mux, fileServer))

	mux.HandleFunc("GET /ws", handleWs(h))
	mux.HandleFunc("GET /api/sessions", handleSessions(queries))
	mux.HandleFunc("GET /api/sessions/{id}", handleSessionByID(queries))
	mux.HandleFunc("POST /api/hooks/session-end", handleSessionEnd(pipe))
	mux.HandleFunc("GET /api/stats", handleStats(queries, fw))
	mux.HandleFunc("GET /api/stats/trends", handleStatsTrends(historyDB))
	mux.HandleFunc("GET /api/stats/tools", handleToolUsage(historyDB))
	mux.HandleFunc("GET /api/skills/sessions", handleSessionSkills(historyDB))
	mux.HandleFunc("GET /api/repos", handleRepos(historyDB))
	mux.HandleFunc("GET /api/repos/{id}/stats", handleRepoStats(historyDB))
	mux.HandleFunc("GET /api/repos/{id}/sessions", handleRepoSessions(historyDB, queries))
	mux.HandleFunc("GET /api/workflows", handleWorkflows(historyDB))
	mux.HandleFunc("GET /api/search", handleSearch(historyDB))
	mux.HandleFunc("GET /api/search/full", handleSearchFull(historyDB))
	mux.HandleFunc("GET /api/search/combined", handleSearchCombined(historyDB))
	mux.HandleFunc("GET /api/sessions/{id}/events", handleSessionEvents(historyDB))
	mux.HandleFunc("GET /api/sessions/{id}/autopsy", handleSessionAutopsy(queries, historyDB))
	mux.HandleFunc("GET /api/sessions/{id}/replay", handleSessionReplay(historyDB))
	mux.HandleFunc("GET /api/settings", handleSettings(historyDB))
	mux.HandleFunc("PUT /api/settings/{key}", handleSettingsUpdate(historyDB))
	mux.HandleFunc("GET /api/pricing", handlePricingGet(historyDB))
	mux.HandleFunc("PUT /api/pricing/{model_prefix}", handlePricingUpdate(historyDB, prices))
	mux.HandleFunc("GET /api/storage", handleStorage(historyDB))
	mux.HandleFunc("DELETE /api/cache/repos", handleCacheClear(resolver, historyDB))
	mux.HandleFunc("GET /health", handleHealth(historyDB, fw))
	mux.HandleFunc("GET /api/version", handleVersion())

	// Favicon — return 204 No Content to suppress browser console errors.
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	// API docs — always served. Swagger UI HTML at GET /api, spec at GET /api/openapi.yaml.
	// `GET /api` is an exact (non-trailing-slash) pattern in Go 1.22 ServeMux, so it does
	// NOT match /api/sessions, /api/stats, /api/openapi.yaml, etc. — no route conflict.
	mux.HandleFunc("GET /api", handleSwaggerUI())
	mux.HandleFunc("GET /api/openapi.yaml", handleSwaggerYAML())
	// Legacy /swagger paths redirect to /api (the --swagger flag is now a deprecated no-op).
	mux.HandleFunc("GET /swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/api", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /swagger/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/api", http.StatusMovedPermanently)
	})
	// --swagger is retained for backward compatibility but has no effect; silence unused var.
	_ = swaggerEnabled

	appHandler.Store(loggingMiddleware(hostGuard(allowedHosts, securityHeaders(mux))))

	// Graceful shutdown on SIGINT / SIGTERM; a second signal exits immediately.
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		quit := make(chan os.Signal, 2)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		sig := <-quit
		log.Printf("received signal %s, shutting down (signal again to force)", sig)
		go func() {
			<-quit
			log.Println("forced exit")
			os.Exit(1)
		}()

		// 1. Cancel context — stops watcher (closes events channel), docker watcher, retention ticker.
		cancel()

		// 2. Wait for event processing goroutine to drain remaining events.
		<-eventsDone

		// 3. Flush pipeline — saves batched events and session data.
		pipe.Stop()

		// 4. Send WebSocket close frames and stop the hub goroutine.
		h.GracefulStop()

		// 5. Shutdown HTTP server.
		shutCtx, shutCancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer shutCancel()
		if err := srv.Shutdown(shutCtx); err != nil {
			log.Printf("http shutdown error: %v", err)
		}
	}()

	log.Printf("claude-monitor listening on http://%s", addr)
	if err := <-serveErr; err != nil && err != http.ErrServerClosed {
		log.Printf("http server error: %v", err)
		return
	}
	// Serve returns as soon as Shutdown starts; wait for it to drain in-flight
	// requests before the deferred historyDB.Close runs.
	<-shutdownDone
	log.Println("claude-monitor stopped")
}
