package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// startMonitor runs the test binary against home and returns its base URL and
// a func that shuts it down cleanly.
func startMonitor(t *testing.T, home string) (base string, stop func()) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()

	cmd := exec.Command(testBinary, "--port", fmt.Sprint(port), "--docker-socket", filepath.Join(home, "no-docker.sock"))
	cmd.Env = append(os.Environ(), "HOME="+home, "CLAUDE_MONITOR_NO_UPDATE_CHECK=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	stopped := false
	stop = func() {
		if stopped {
			return
		}
		stopped = true
		_ = cmd.Process.Signal(syscall.SIGTERM)
		_ = cmd.Wait()
	}
	t.Cleanup(stop)

	base = fmt.Sprintf("http://127.0.0.1:%d", port)
	waitFor(t, "server ready", func() bool {
		resp, err := http.Get(base + "/health")
		if err != nil {
			return false
		}
		resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	})
	return base, stop
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

type sessionState struct {
	ID             string `json:"id"`
	Status         string `json:"status"`
	IsActive       bool   `json:"isActive"`
	NeedsAttention bool   `json:"needsAttention"`
	LastActive     string `json:"lastActive"`
}

func fetchSession(t *testing.T, base, id string) sessionState {
	t.Helper()
	resp, err := http.Get(base + "/api/sessions/" + id)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var s sessionState
	_ = json.NewDecoder(resp.Body).Decode(&s)
	return s
}

func postEnd(t *testing.T, base, contentType, body string) int {
	t.Helper()
	resp, err := http.Post(base+"/api/hooks/session-end", contentType, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func appendLine(t *testing.T, path, line string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := io.WriteString(f, line+"\n"); err != nil {
		t.Fatal(err)
	}
}

func TestSessionEndHook(t *testing.T) {
	home := t.TempDir()
	project := filepath.Join(home, ".claude", "projects", "p")
	if err := os.MkdirAll(project, 0o700); err != nil {
		t.Fatal(err)
	}
	transcript := filepath.Join(project, "s1.jsonl")
	assistant := func(uuid string, at time.Time, stop string) string {
		return fmt.Sprintf(`{"type":"assistant","uuid":%q,"sessionId":"s1","timestamp":%q,"message":{"id":%q,"role":"assistant","stop_reason":%q,"content":[{"type":"text","text":"ok"}]}}`,
			uuid, at.UTC().Format(time.RFC3339Nano), "m"+uuid, stop)
	}
	appendLine(t, transcript, assistant("u1", time.Now(), "end_turn"))

	base, stop := startMonitor(t, home)
	waitFor(t, "s1 awaiting user", func() bool { return fetchSession(t, base, "s1").Status == "awaiting_user" })
	before := fetchSession(t, base, "s1")

	for _, tc := range []struct {
		name, contentType, body string
		want                    int
	}{
		{"unknown id", "application/json", `{"session_id":"nope"}`, http.StatusNotFound},
		{"text/plain", "text/plain", `{"session_id":"s1"}`, http.StatusUnsupportedMediaType},
		{"no content type", "", `{"session_id":"s1"}`, http.StatusUnsupportedMediaType},
		{"no session id", "application/json", `{}`, http.StatusBadRequest},
		{"not json", "application/json", `nope`, http.StatusBadRequest},
	} {
		if got := postEnd(t, base, tc.contentType, tc.body); got != tc.want {
			t.Errorf("%s: status %d, want %d", tc.name, got, tc.want)
		}
	}
	if got := fetchSession(t, base, "s1"); got != before {
		t.Errorf("rejected POSTs changed the Session: %+v, want %+v", got, before)
	}
	if got := fetchSession(t, base, "nope"); got.ID != "" {
		t.Errorf("the unknown ID was created: %+v", got)
	}

	ws, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(base, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	// Registration with the hub is asynchronous.
	time.Sleep(200 * time.Millisecond)

	if got := postEnd(t, base, "application/json; charset=utf-8", `{"session_id":"s1","reason":"exit"}`); got != http.StatusOK {
		t.Fatalf("known id: status %d, want 200", got)
	}
	ended := before
	ended.Status, ended.NeedsAttention = "ended", false

	var msg struct {
		Event   string       `json:"event"`
		Session sessionState `json:"session"`
	}
	_ = ws.SetReadDeadline(time.Now().Add(5 * time.Second))
	if err := ws.ReadJSON(&msg); err != nil {
		t.Fatalf("no broadcast: %v", err)
	}
	if msg.Event != "session_update" || msg.Session != ended {
		t.Errorf("broadcast = %+v, want a session_update with %+v", msg, ended)
	}
	if got := fetchSession(t, base, "s1"); got != ended {
		t.Errorf("after the POST = %+v, want %+v", got, ended)
	}

	stop()
	base, stop = startMonitor(t, home)
	waitFor(t, "s1 restored", func() bool { return fetchSession(t, base, "s1").ID == "s1" })
	if got := fetchSession(t, base, "s1").Status; got != "ended" {
		t.Errorf("status after a restart = %q, want ended", got)
	}

	appendLine(t, transcript, assistant("u2", time.Now(), "tool_use"))
	waitFor(t, "a newer Event to clear the end", func() bool { return fetchSession(t, base, "s1").Status == "tool_use" })

	stop()
	base, _ = startMonitor(t, home)
	waitFor(t, "s1 restored", func() bool { return fetchSession(t, base, "s1").ID == "s1" })
	if got := fetchSession(t, base, "s1").Status; got == "ended" {
		t.Error("the cleared end came back after a restart")
	}
}

func TestHookInstall(t *testing.T) {
	home := t.TempDir()
	settings := filepath.Join(home, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settings), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(testBinary, "hook", "install")
	cmd.Env = append(os.Environ(), "HOME="+home)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	hooks := filepath.Join(home, ".claude-monitor", "hooks")
	from, to := strings.Index(string(out), "{"), strings.LastIndex(string(out), "}")
	if from < 0 || to < from {
		t.Fatalf("no JSON snippet in output:\n%s", out)
	}
	var snippet struct {
		Hooks map[string][]struct {
			Hooks []struct{ Type, Command string }
		}
	}
	if err := json.Unmarshal(out[from:to+1], &snippet); err != nil {
		t.Fatalf("snippet is not JSON: %v\n%s", err, out)
	}
	for event, script := range map[string]string{"SessionStart": "ensure-running.sh", "SessionEnd": "session-end.sh"} {
		path := filepath.Join(hooks, script)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("%s: %v", script, err)
		} else if info.Mode()&0o111 == 0 {
			t.Errorf("%s is not executable: %v", script, info.Mode())
		}
		entries := snippet.Hooks[event]
		if len(entries) != 1 || len(entries[0].Hooks) != 1 || entries[0].Hooks[0].Type != "command" || entries[0].Hooks[0].Command != path {
			t.Errorf("snippet %s = %+v, want one command hook running %s", event, entries, path)
		}
	}
	if got, _ := os.ReadFile(settings); string(got) != "{}" {
		t.Errorf("settings.json was edited: %s", got)
	}

	const payload = `{"session_id":"s1","hook_event_name":"SessionEnd","reason":"exit"}`
	runScript := func(port string) error {
		c := exec.Command(filepath.Join(hooks, "session-end.sh"))
		c.Env = append(os.Environ(), "CLAUDE_MONITOR_PORT="+port)
		c.Stdin = strings.NewReader(payload)
		return c.Run()
	}
	sent := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		sent <- fmt.Sprintf("%s %s %s %s", r.Method, r.URL.Path, r.Header.Get("Content-Type"), body)
	}))
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	if err := runScript(port); err != nil {
		t.Errorf("session-end.sh: %v", err)
	}
	want := "POST /api/hooks/session-end application/json " + payload
	select {
	case got := <-sent:
		if got != want {
			t.Errorf("session-end.sh sent %q, want %q", got, want)
		}
	default:
		t.Error("session-end.sh sent nothing")
	}
	srv.Close()
	if err := runScript(port); err != nil {
		t.Errorf("session-end.sh with no monitor running: %v, want exit 0", err)
	}
}
