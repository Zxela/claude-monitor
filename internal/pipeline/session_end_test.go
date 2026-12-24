package pipeline

import (
	"fmt"
	"testing"
	"time"

	"github.com/zxela/claude-monitor/internal/parser"
	"github.com/zxela/claude-monitor/internal/repo"
	"github.com/zxela/claude-monitor/internal/session"
	"github.com/zxela/claude-monitor/internal/store"
	"github.com/zxela/claude-monitor/internal/watcher"
)

type endHarness struct {
	*Pipeline
	live    *session.Store
	updates []string // "<id> <status>" per session_update
}

func newEndHarness(t *testing.T, db *store.DB) *endHarness {
	h := &endHarness{live: session.NewStore()}
	h.Pipeline = New(h.live, db, repo.NewResolver(repo.NewFakeGit()), func(_ *parser.Event, s *session.Session, isNew, detail bool) {
		if !isNew && !detail {
			h.updates = append(h.updates, s.ID+" "+s.Status)
		}
	})
	t.Cleanup(h.Stop)
	return h
}

func (h *endHarness) turn(uuid string, at time.Time) {
	h.Process(watcher.Event{SessionID: "s", Line: []byte(fmt.Sprintf(
		`{"type":"assistant","uuid":%q,"sessionId":"s","timestamp":%q,"message":{"id":"m%s","role":"assistant","stop_reason":"end_turn","content":[{"type":"text","text":"ok"}]}}`,
		uuid, at.UTC().Format(time.RFC3339Nano), uuid))})
}

func (h *endHarness) end(t *testing.T, id string, at time.Time, want bool) {
	t.Helper()
	found, err := h.EndSession(id, at)
	if err != nil || found != want {
		t.Fatalf("EndSession(%s) = %v, %v, want %v", id, found, err, want)
	}
}

func (h *endHarness) wantStatus(t *testing.T, when, want string) {
	t.Helper()
	s, ok := h.live.Get("s")
	if !ok || s.Status != want {
		t.Errorf("%s: live status = %q (found %v), want %q", when, s.Status, ok, want)
	}
}

func storedStatus(t *testing.T, db *store.DB) (status, endedAt string) {
	t.Helper()
	row, err := db.GetSession("s")
	if err != nil || row == nil {
		t.Fatalf("GetSession: %v %v", row, err)
	}
	return row.ToSession().Status, row.EndedAt
}

func TestEndSession_LiveSession(t *testing.T) {
	db := openTestDB(t)
	h := newEndHarness(t, db)
	now := time.Now()
	h.turn("u1", now.Add(-time.Minute))
	h.flush()
	_, endedAt := storedStatus(t, db)

	h.end(t, "s", now, true)
	h.wantStatus(t, "after the end", session.StatusEnded)
	if len(h.updates) != 1 || h.updates[0] != "s ended" {
		t.Errorf("updates = %v, want one ended session_update", h.updates)
	}
	if status, got := storedStatus(t, db); status != session.StatusEnded || got != endedAt {
		t.Errorf("stored = %q ended_at %q, want ended with ended_at still %q", status, got, endedAt)
	}

	h.turn("u2", now.Add(-time.Second))
	h.wantStatus(t, "after an older Event read late", session.StatusEnded)
	h.Process(watcher.Event{SessionID: "s", Line: []byte(`{"type":"file-history-snapshot","sessionId":"s","uuid":"u3"}`)})
	h.wantStatus(t, "after an Event with no timestamp", session.StatusEnded)

	h.turn("u4", now.Add(time.Second))
	h.wantStatus(t, "after a newer Event", session.StatusAwaitingUser)
	h.turn("u5", now.Add(-time.Second))
	h.wantStatus(t, "after another older Event", session.StatusAwaitingUser)
	h.flush()
	if status, _ := storedStatus(t, db); status == session.StatusEnded {
		t.Error("the cleared end is still stored")
	}
}

func TestEndSession_UnknownID(t *testing.T) {
	db := openTestDB(t)
	h := newEndHarness(t, db)
	h.end(t, "nope", time.Now(), false)
	if row, _ := db.GetSession("nope"); row != nil || len(h.live.All()) != 0 || len(h.updates) != 0 {
		t.Errorf("unknown ID left row %v, live %v, updates %v", row, h.live.All(), h.updates)
	}
}

// A replayed Session (no saved offsets) and a restored one must both keep the end.
func TestEndSession_SurvivesRestart(t *testing.T) {
	for _, restore := range []bool{false, true} {
		t.Run(fmt.Sprintf("restore=%v", restore), func(t *testing.T) {
			db := openTestDB(t)
			now := time.Now()
			first := newEndHarness(t, db)
			first.turn("u1", now.Add(-time.Minute))
			first.end(t, "s", now, true)
			first.Stop()

			h := newEndHarness(t, db)
			if restore {
				h.Restore([]string{"s"})
			}
			h.turn("u1", now.Add(-time.Minute))
			h.wantStatus(t, "after the restart", session.StatusEnded)
			h.turn("u2", now.Add(time.Second))
			h.wantStatus(t, "after a newer Event", session.StatusAwaitingUser)
		})
	}
}

func TestEndSession_StoredSessionThatIsNotLive(t *testing.T) {
	db := openTestDB(t)
	now := time.Now()
	first := newEndHarness(t, db)
	first.turn("u1", now.Add(-time.Minute))
	first.Stop()
	_, endedAt := storedStatus(t, db)

	h := newEndHarness(t, db)
	h.end(t, "s", now, true)
	if status, got := storedStatus(t, db); status != session.StatusEnded || got != endedAt {
		t.Errorf("stored = %q ended_at %q, want ended with ended_at still %q", status, got, endedAt)
	}
	if len(h.updates) != 1 || h.updates[0] != "s ended" {
		t.Errorf("updates = %v, want one ended session_update", h.updates)
	}
	h.turn("u2", now.Add(-time.Second))
	h.wantStatus(t, "once its file is read", session.StatusEnded)
}

// Nothing else tells an open dashboard that a silent Session timed out.
func TestBroadcastAbandoned_OnlyNewlyAbandoned(t *testing.T) {
	h := newEndHarness(t, openTestDB(t))
	now := time.Now()
	for id, silence := range map[string]time.Duration{
		"just": 4*time.Hour + 30*time.Second, "long": 9 * time.Hour, "recent": time.Hour, "ended": 4*time.Hour + 30*time.Second,
	} {
		h.live.Upsert(id, func(s *session.Session) { s.LastActive = now.Add(-silence) })
	}
	h.live.Upsert("ended", func(s *session.Session) { s.SetRecordedEnd(now) })

	h.broadcastAbandoned(now.Add(-time.Minute))
	if len(h.updates) != 1 || h.updates[0] != "just abandoned" {
		t.Errorf("updates = %v, want only the one that just timed out", h.updates)
	}
}
