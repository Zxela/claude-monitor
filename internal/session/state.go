package session

import (
	"time"

	"github.com/zxela/claude-monitor/internal/transcript"
)

// Session status values.
const (
	StatusIdle             = "idle"
	StatusThinking         = "thinking"
	StatusToolUse          = "tool_use"
	StatusAwaitingUser     = "awaiting_user"
	StatusAwaitingChildren = "awaiting_children"
	StatusEnded            = "ended"
	StatusAbandoned        = "abandoned"
)

const (
	activeThreshold = 30 * time.Second
	// Subagents emit end_turn and then stop writing.
	subagentWaitingThreshold = 5 * time.Second
	// A Session silent this long with no recorded end is Abandoned (ADR 0001).
	abandonedThreshold = 4 * time.Hour
	// BurnRateWindow is how far back CostRate looks.
	BurnRateWindow = 5 * time.Minute
)

type recentCost struct {
	at  time.Time
	usd float64
}

// recordRecentCost keeps a Message's cost at its Event's time for burnRate,
// replacing any earlier line of the same Message, and drops costs that fell
// out of BurnRateWindow.
func (s *Session) recordRecentCost(msgID string, mc MessageCosts) {
	if mc.At.IsZero() {
		return
	}
	if s.recentCosts == nil {
		s.recentCosts = make(map[string]recentCost)
	}
	s.recentCosts[msgID] = recentCost{at: mc.At, usd: mc.CostUSD}
	for id, c := range s.recentCosts {
		if mc.At.Sub(c.at) >= BurnRateWindow {
			delete(s.recentCosts, id)
		}
	}
}

// burnRate is the cost of the Session's Messages in the trailing
// BurnRateWindow, per minute of that window the Session has existed for,
// with a one-minute floor.
func (s *Session) burnRate(now time.Time) float64 {
	var usd float64
	for _, c := range s.recentCosts {
		if now.Sub(c.at) < BurnRateWindow {
			usd += c.usd
		}
	}
	if usd == 0 {
		return 0
	}
	mins := BurnRateWindow.Minutes()
	if !s.StartedAt.IsZero() {
		mins = min(mins, now.Sub(s.StartedAt).Minutes())
	}
	return usd / max(mins, 1)
}

// Turn is what one Event says about its Session's turn.
type Turn struct {
	Summary    bool
	StopReason string
	ToolName   string
	Role       string
}

// RecordTurn records the Session's last turn. An Event that is not a turn
// leaves it unchanged.
func (s *Session) RecordTurn(t Turn) {
	switch {
	case t.Summary:
		s.turn = StatusThinking // a compact keeps the Session active
	case t.StopReason == "end_turn":
		s.turn = StatusAwaitingUser
	case t.StopReason == "tool_use", t.ToolName != "":
		s.turn = StatusToolUse
	case t.Role == "assistant", t.Role == "user":
		s.turn = StatusThinking
	}
}

// LastTurn reports the status the Session's last turn left it in, as persisted.
func (s *Session) LastTurn() string { return s.turn }

// SetLastTurn restores a status saved from LastTurn.
func (s *Session) SetLastTurn(status string) { s.turn = status }

// RecordedEnd reports when Claude Code reported the Session finished, or zero.
func (s *Session) RecordedEnd() time.Time { return s.recordedEnd }

// SetRecordedEnd records when the Session finished; the zero time clears it.
func (s *Session) SetRecordedEnd(at time.Time) { s.recordedEnd = at }

// over returns ended or abandoned if the Session is one of them at now, else "".
func (s *Session) over(now time.Time) string {
	switch {
	case !s.recordedEnd.IsZero():
		return StatusEnded
	case now.Sub(s.LastActive) >= abandonedThreshold:
		return StatusAbandoned
	}
	return ""
}

// DeriveStored sets the Status of a Session read from SQLite, which is never
// active: ended, abandoned or idle.
func (s *Session) DeriveStored(now time.Time) {
	s.Status = StatusIdle
	if over := s.over(now); over != "" {
		s.Status = over
	}
}

// awaitingUser reports whether a Top-level session's last turn ended and
// nobody has replied, short of it being Abandoned at now.
func (s *Session) awaitingUser(now time.Time) bool {
	topLevel := s.ParentID == "" && (s.AgentKind == "" || s.AgentKind == transcript.KindTopLevel)
	return topLevel && s.turn == StatusAwaitingUser && now.Sub(s.LastActive) < abandonedThreshold
}

// derive sets Status, IsActive, NeedsAttention and CostRate from the last
// turn, the Child sessions' activity and now. CostRate is 0 once the
// Session's own Events go quiet or it is Awaiting user. It reports whether
// the Session's own Events are recent.
func (s *Session) derive(now time.Time, childActive func() bool) (self bool) {
	threshold := activeThreshold
	if s.ParentID != "" && s.turn == StatusAwaitingUser {
		threshold = subagentWaitingThreshold
	}
	self = now.Sub(s.LastActive) < threshold
	s.IsActive = self
	s.Status = s.turn
	s.CostRate = 0
	if over := s.over(now); over != "" {
		s.IsActive = false
		s.NeedsAttention = false
		s.Status = over
		return self
	}
	if !self {
		s.Status = StatusIdle
	}
	if s.awaitingUser(now) {
		s.IsActive = false
		s.Status = StatusAwaitingUser
	} else if self {
		s.CostRate = s.burnRate(now)
	}
	if s.Status == StatusIdle && childActive() {
		s.IsActive = true
		s.Status = StatusAwaitingChildren
	}
	s.NeedsAttention = s.Status == StatusAwaitingUser
	return self
}

// deriveLocked derives sess's state at now. Caller holds s.mu.
func (s *Store) deriveLocked(sess *Session, now time.Time) (self bool) {
	return sess.derive(now, func() bool {
		for _, id := range sess.Children {
			if child, ok := s.sessions[id]; ok && child.recordedEnd.IsZero() && now.Sub(child.LastActive) < activeThreshold {
				return true
			}
		}
		return false
	})
}

// settleLocked derives the stored sess in place. A last turn that has gone
// quiet is forgotten, unless the Session is Awaiting user, so a later Event
// that is not a turn leaves the Session idle. Caller holds s.mu for writing.
func (s *Store) settleLocked(sess *Session, now time.Time) {
	if !s.deriveLocked(sess, now) && !sess.awaitingUser(now) {
		sess.turn = StatusIdle
	}
}
