package session

import (
	"math"
	"testing"
	"time"

	"github.com/zxela/claude-monitor/internal/transcript"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time                { return c.t }
func (c *clock) advance(d time.Duration)       { c.t = c.t.Add(d) }
func (c *clock) ago(d time.Duration) time.Time { return c.t.Add(-d) }

func clockedStore() (*Store, *clock) {
	c := &clock{t: time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)}
	s := NewStore()
	s.now = c.now
	return s, c
}

// event upserts one Event for id, stamped at the clock's current time.
func event(s *Store, c *clock, id string, t Turn, edit ...func(*Session)) *Session {
	return s.Upsert(id, func(sess *Session) {
		sess.LastActive = c.now()
		sess.RecordTurn(t)
		for _, e := range edit {
			e(sess)
		}
	})
}

func get(t *testing.T, s *Store, id string) *Session {
	t.Helper()
	sess, ok := s.Get(id)
	if !ok {
		t.Fatalf("session %q not found", id)
	}
	return sess
}

func allByID(s *Store) map[string]*Session {
	out := map[string]*Session{}
	for _, sess := range s.All() {
		out[sess.ID] = sess
	}
	return out
}

type state struct {
	active, attention bool
	status            string
}

func stateOf(sess *Session) state {
	return state{sess.IsActive, sess.NeedsAttention, sess.Status}
}

func TestState_LastTurnSetsStatus(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		turn Turn
		want state
	}{
		{"end_turn is awaiting user", Turn{Role: "assistant", StopReason: "end_turn"}, state{false, true, StatusAwaitingUser}},
		{"tool_use stop", Turn{Role: "assistant", StopReason: "tool_use"}, state{true, false, StatusToolUse}},
		{"tool call", Turn{ToolName: "Bash"}, state{true, false, StatusToolUse}},
		{"assistant text", Turn{Role: "assistant"}, state{true, false, StatusThinking}},
		{"user message", Turn{Role: "user"}, state{true, false, StatusThinking}},
		{"compact summary", Turn{Summary: true, StopReason: "end_turn"}, state{true, false, StatusThinking}},
		{"not a turn", Turn{}, state{true, false, ""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, c := clockedStore()
			if got := stateOf(event(s, c, "a", tc.turn)); got != tc.want {
				t.Errorf("Upsert = %+v, want %+v", got, tc.want)
			}
			if got := stateOf(get(t, s, "a")); got != tc.want {
				t.Errorf("Get = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestState_EventThatIsNotATurnKeepsStatus(t *testing.T) {
	t.Parallel()
	s, c := clockedStore()
	event(s, c, "a", Turn{Role: "assistant", StopReason: "end_turn"})
	c.advance(time.Second)
	if got := event(s, c, "a", Turn{}); got.Status != StatusAwaitingUser {
		t.Errorf("Status = %q, want awaiting_user", got.Status)
	}
}

func TestState_GetAndAllDecayWithoutAnEvent(t *testing.T) {
	t.Parallel()
	s, c := clockedStore()
	event(s, c, "a", Turn{ToolName: "Bash"}, func(sess *Session) {
		sess.StartedAt = c.ago(10 * time.Minute)
		sess.SetMessageCosts("m", MessageCosts{CostUSD: 1, At: c.now()})
	})
	if got := get(t, s, "a"); math.Abs(got.CostRate-0.2) > 1e-9 {
		t.Errorf("CostRate = %v, want 0.2 $/min", got.CostRate)
	}

	c.advance(29 * time.Second)
	if got := stateOf(get(t, s, "a")); got != (state{true, false, StatusToolUse}) {
		t.Errorf("Get at 29s = %+v, want active tool_use", got)
	}

	c.advance(time.Second)
	idle := state{false, false, StatusIdle}
	g := get(t, s, "a")
	if got := stateOf(g); got != idle {
		t.Errorf("Get at 30s = %+v, want idle", got)
	}
	if g.CostRate != 0 {
		t.Errorf("Get CostRate at 30s = %v, want 0", g.CostRate)
	}
	if got := stateOf(allByID(s)["a"]); got != idle {
		t.Errorf("All at 30s = %+v, want idle", got)
	}
}

func TestState_SubagentAwaitingIdlesAfterFiveSeconds(t *testing.T) {
	t.Parallel()
	s, c := clockedStore()
	child := func(sess *Session) { sess.ParentID = "p" }
	event(s, c, "done", Turn{Role: "assistant", StopReason: "end_turn"}, child)
	event(s, c, "busy", Turn{ToolName: "Bash"}, child)

	c.advance(5 * time.Second)
	if got := get(t, s, "done"); got.IsActive || got.Status != StatusIdle {
		t.Errorf("finished subagent at 5s = %+v, want idle", stateOf(got))
	}
	if got := get(t, s, "busy"); !got.IsActive || got.Status != StatusToolUse {
		t.Errorf("working subagent at 5s = %+v, want active tool_use", stateOf(got))
	}
}

func TestState_ParentAwaitingChildren(t *testing.T) {
	t.Parallel()
	s, c := clockedStore()
	event(s, c, "p", Turn{Role: "assistant", StopReason: "tool_use"})
	s.Upsert("p", func(sess *Session) { sess.Children = []string{"kid"} })

	c.advance(time.Minute)
	event(s, c, "kid", Turn{Role: "assistant", StopReason: "end_turn"}, func(sess *Session) { sess.ParentID = "p" })
	c.advance(10 * time.Second)

	// The Child session is itself idle after 5s, but keeps its Parent active for 30s.
	if got := get(t, s, "kid"); got.IsActive {
		t.Errorf("child = %+v, want idle", stateOf(got))
	}
	want := state{true, false, StatusAwaitingChildren}
	if got := stateOf(get(t, s, "p")); got != want {
		t.Errorf("Get parent = %+v, want %+v", got, want)
	}
	if got := stateOf(allByID(s)["p"]); got != want {
		t.Errorf("All parent = %+v, want %+v", got, want)
	}
	if got := s.Upsert("p", func(*Session) {}); stateOf(got) != want || got.CostRate != 0 {
		t.Errorf("Upsert parent = %+v cost rate %v, want %+v at 0", stateOf(got), got.CostRate, want)
	}

	c.advance(20 * time.Second)
	if got := stateOf(get(t, s, "p")); got != (state{false, false, StatusIdle}) {
		t.Errorf("parent after child went quiet = %+v, want idle", got)
	}
}

func TestState_QuietTurnIsForgottenOnTheNextUpsert(t *testing.T) {
	t.Parallel()
	s, c := clockedStore()
	event(s, c, "a", Turn{ToolName: "Bash"})
	c.advance(time.Minute)

	// A metadata line: no turn, no new LastActive.
	s.Upsert("a", func(*Session) {})
	if got := get(t, s, "a").LastTurn(); got != StatusIdle {
		t.Errorf("LastTurn = %q, want idle", got)
	}
	if got := stateOf(event(s, c, "a", Turn{})); got != (state{true, false, StatusIdle}) {
		t.Errorf("fresh Event that is not a turn = %+v, want active idle", got)
	}
}

func TestState_AwaitingUserLastsUntilAReply(t *testing.T) {
	t.Parallel()
	s, c := clockedStore()
	event(s, c, "a", Turn{Role: "assistant", StopReason: "end_turn"}, func(sess *Session) {
		sess.StartedAt = c.ago(2 * time.Minute)
		sess.TotalCost = 2
	})
	awaiting := state{false, true, StatusAwaitingUser}

	c.advance(time.Hour)
	if got := get(t, s, "a"); stateOf(got) != awaiting || got.CostRate != 0 {
		t.Errorf("Get after an hour = %+v cost rate %v, want %+v at 0", stateOf(got), got.CostRate, awaiting)
	}
	if got := stateOf(allByID(s)["a"]); got != awaiting {
		t.Errorf("All after an hour = %+v, want %+v", got, awaiting)
	}
	if got := stateOf(s.Upsert("a", func(*Session) {})); got != awaiting {
		t.Errorf("quiet Upsert after an hour = %+v, want %+v", got, awaiting)
	}
	if got := stateOf(event(s, c, "a", Turn{})); got != awaiting {
		t.Errorf("Event that is not a turn = %+v, want %+v", got, awaiting)
	}

	c.advance(time.Minute)
	if got := stateOf(event(s, c, "a", Turn{Role: "user"})); got != (state{true, false, StatusThinking}) {
		t.Errorf("after the reply = %+v, want active thinking", got)
	}
}

func TestState_AwaitingUserIsAbandonedAfterHours(t *testing.T) {
	t.Parallel()
	s, c := clockedStore()
	event(s, c, "a", Turn{Role: "assistant", StopReason: "end_turn"})

	c.advance(abandonedThreshold - time.Second)
	if got := stateOf(get(t, s, "a")); got != (state{false, true, StatusAwaitingUser}) {
		t.Errorf("just before the timeout = %+v, want awaiting user", got)
	}
	c.advance(time.Second)
	abandoned := state{false, false, "abandoned"}
	if got := stateOf(get(t, s, "a")); got != abandoned {
		t.Errorf("at the timeout = %+v, want abandoned", got)
	}
	s.Upsert("a", func(*Session) {})
	if got := get(t, s, "a").LastTurn(); got != StatusIdle {
		t.Errorf("LastTurn once Abandoned = %q, want idle", got)
	}
}

func TestState_AgentsAreNeverAwaitingUser(t *testing.T) {
	t.Parallel()
	s, c := clockedStore()
	// A Workflow agent's ParentID can arrive after its Events.
	event(s, c, "wf", Turn{Role: "assistant", StopReason: "end_turn"}, func(sess *Session) {
		sess.AgentKind = transcript.KindWorkflowAgent
	})
	c.advance(activeThreshold)
	if got := stateOf(get(t, s, "wf")); got != (state{false, false, StatusIdle}) {
		t.Errorf("workflow agent = %+v, want idle", got)
	}
}

func TestState_RestoredAwaitingUser(t *testing.T) {
	t.Parallel()
	s, c := clockedStore()
	saved := &Session{ID: "a", LastActive: c.ago(time.Hour)}
	saved.SetLastTurn(StatusAwaitingUser)
	s.Upsert("a", func(sess *Session) { *sess = *saved })
	if got := stateOf(get(t, s, "a")); got != (state{false, true, StatusAwaitingUser}) {
		t.Errorf("restored = %+v, want awaiting user", got)
	}
}

func TestState_RestoredLastTurn(t *testing.T) {
	t.Parallel()
	s, c := clockedStore()
	saved := &Session{ID: "a", LastActive: c.ago(10 * time.Second)}
	saved.SetLastTurn(StatusToolUse)
	s.Upsert("a", func(sess *Session) { *sess = *saved })
	if got := stateOf(get(t, s, "a")); got != (state{true, false, StatusToolUse}) {
		t.Errorf("restored = %+v, want active tool_use", got)
	}
}

func TestState_CostRateIsTheTrailingFiveMinutes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		started time.Duration
		costs   map[time.Duration]float64 // cost by age
		want    float64
	}{
		{"only recent spend", time.Hour, map[time.Duration]float64{2 * time.Minute: 1}, 0.20},
		{"old burst is ignored", 2 * time.Hour, map[time.Duration]float64{time.Hour: 50, time.Minute: 0.10}, 0.02},
		{"younger than the window", 2 * time.Minute, map[time.Duration]float64{time.Minute: 1}, 0.50},
		{"younger than a minute", 20 * time.Second, map[time.Duration]float64{10 * time.Second: 1}, 1},
		{"nothing in the window", time.Hour, map[time.Duration]float64{6 * time.Minute: 3}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, c := clockedStore()
			got := event(s, c, "a", Turn{Role: "assistant"}, func(sess *Session) {
				sess.StartedAt = c.ago(tc.started)
				i := 0
				for age, usd := range tc.costs {
					sess.SetMessageCosts(string(rune('a'+i)), MessageCosts{CostUSD: usd, At: c.ago(age)})
					i++
				}
			})
			if math.Abs(got.CostRate-tc.want) > 1e-9 {
				t.Errorf("CostRate = %v, want %v", got.CostRate, tc.want)
			}
		})
	}
}

func TestState_CostRateDecaysAndReplacesAMessage(t *testing.T) {
	t.Parallel()
	s, c := clockedStore()
	event(s, c, "a", Turn{Role: "assistant"}, func(sess *Session) {
		sess.StartedAt = c.ago(time.Hour)
		sess.SetMessageCosts("m", MessageCosts{CostUSD: 0.5, At: c.now()})
		sess.SetMessageCosts("m", MessageCosts{CostUSD: 1, At: c.now()}) // a later streamed line of the same Message
	})
	if got := get(t, s, "a").CostRate; math.Abs(got-0.2) > 1e-9 {
		t.Errorf("CostRate = %v, want 0.2", got)
	}
	c.advance(BurnRateWindow)
	event(s, c, "a", Turn{Role: "assistant"})
	if got := get(t, s, "a").CostRate; got != 0 {
		t.Errorf("CostRate once the Message left the window = %v, want 0", got)
	}
}

func TestState_RecordedEndIsEnded(t *testing.T) {
	t.Parallel()
	ended := state{false, false, StatusEnded}
	for name, turn := range map[string]Turn{
		"awaiting user": {Role: "assistant", StopReason: "end_turn"},
		"tool running":  {ToolName: "Bash"},
	} {
		t.Run(name, func(t *testing.T) {
			s, c := clockedStore()
			before := stateOf(event(s, c, "a", turn, func(sess *Session) {
				sess.SetMessageCosts("m", MessageCosts{CostUSD: 1, At: c.now()})
			}))
			got := s.Upsert("a", func(sess *Session) { sess.SetRecordedEnd(c.now()) })
			if stateOf(got) != ended || got.CostRate != 0 {
				t.Errorf("Upsert = %+v cost rate %v, want %+v at 0", stateOf(got), got.CostRate, ended)
			}
			if got := stateOf(get(t, s, "a")); got != ended {
				t.Errorf("Get = %+v, want %+v", got, ended)
			}
			if got := stateOf(s.Upsert("a", func(sess *Session) { sess.SetRecordedEnd(time.Time{}) })); got != before {
				t.Errorf("once cleared = %+v, want %+v", got, before)
			}

			s.Upsert("a", func(sess *Session) { sess.SetRecordedEnd(c.now()) })
			c.advance(abandonedThreshold)
			if got := stateOf(allByID(s)["a"]); got != ended {
				t.Errorf("after hours = %+v, want %+v", got, ended)
			}
		})
	}
}

func TestState_AnySilentSessionIsAbandoned(t *testing.T) {
	t.Parallel()
	s, c := clockedStore()
	event(s, c, "a", Turn{ToolName: "Bash"})
	event(s, c, "kid", Turn{ToolName: "Bash"}, func(sess *Session) { sess.ParentID = "a" })
	c.advance(abandonedThreshold - time.Second)
	if got := stateOf(get(t, s, "a")); got != (state{false, false, StatusIdle}) {
		t.Errorf("just before the timeout = %+v, want idle", got)
	}
	c.advance(time.Second)
	for id, sess := range allByID(s) {
		if got := stateOf(sess); got != (state{false, false, StatusAbandoned}) {
			t.Errorf("%s at the timeout = %+v, want abandoned", id, got)
		}
	}
	if got := stateOf(event(s, c, "a", Turn{Role: "user"})); got != (state{true, false, StatusThinking}) {
		t.Errorf("after a new Event = %+v, want active thinking", got)
	}
}

func TestState_EndedChildDoesNotKeepItsParentWaiting(t *testing.T) {
	t.Parallel()
	s, c := clockedStore()
	event(s, c, "p", Turn{ToolName: "Task"}, func(sess *Session) { sess.Children = []string{"kid"} })
	c.advance(time.Minute)
	event(s, c, "kid", Turn{ToolName: "Bash"}, func(sess *Session) { sess.ParentID = "p" })
	if got := get(t, s, "p").Status; got != StatusAwaitingChildren {
		t.Fatalf("Status = %q, want awaiting_children", got)
	}
	s.Upsert("kid", func(sess *Session) { sess.SetRecordedEnd(c.now()) })
	if got := stateOf(get(t, s, "p")); got != (state{false, false, StatusIdle}) {
		t.Errorf("parent of an Ended Child session = %+v, want idle", got)
	}
}
