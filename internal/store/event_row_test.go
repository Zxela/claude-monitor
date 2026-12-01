package store

import (
	"testing"
	"time"

	"github.com/zxela/claude-monitor/internal/parser"
	"github.com/zxela/claude-monitor/internal/session"
)

func TestPersistBatch_MergePolicy(t *testing.T) {
	t.Parallel()
	ts := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	usage := func(cost float64, in, out, cr, cc int64) func(*parser.Event) {
		return func(e *parser.Event) {
			e.CostUSD, e.InputTokens, e.OutputTokens, e.CacheReadTokens, e.CacheCreationTokens = cost, in, out, cr, cc
		}
	}
	isError := func(v bool) func(*parser.Event) { return func(e *parser.Event) { e.IsError = v } }
	tool := func(name string) func(*parser.Event) { return func(e *parser.Event) { e.ToolName = name } }
	preview := func(s string) func(*parser.Event) { return func(e *parser.Event) { e.ContentText = s } }

	tests := []struct {
		name  string
		lines [][]func(*parser.Event)
		check func(t *testing.T, r EventRow)
	}{
		{
			name:  "an error on any line keeps the row an error",
			lines: [][]func(*parser.Event){{isError(true)}, {isError(false)}},
			check: func(t *testing.T, r EventRow) {
				if !r.IsError {
					t.Error("is_error cleared by a later non-error line")
				}
			},
		},
		{
			name:  "a later error line marks the row",
			lines: [][]func(*parser.Event){{isError(false)}, {isError(true)}},
			check: func(t *testing.T, r EventRow) {
				if !r.IsError {
					t.Error("is_error not set by a later error line")
				}
			},
		},
		{
			name:  "a line without usage keeps the earlier usage",
			lines: [][]func(*parser.Event){{usage(0.02, 100, 50, 10, 5)}, {usage(0, 0, 0, 0, 0)}},
			check: func(t *testing.T, r EventRow) {
				if r.CostUSD != 0.02 || r.InputTokens != 100 || r.OutputTokens != 50 || r.CacheReadTokens != 10 || r.CacheCreationTokens != 5 {
					t.Errorf("usage = %v/%d/%d/%d/%d, want 0.02/100/50/10/5",
						r.CostUSD, r.InputTokens, r.OutputTokens, r.CacheReadTokens, r.CacheCreationTokens)
				}
			},
		},
		{
			name:  "a later line with usage replaces it as a unit",
			lines: [][]func(*parser.Event){{usage(0.02, 100, 50, 10, 5)}, {usage(0.03, 120, 80, 0, 0)}},
			check: func(t *testing.T, r EventRow) {
				if r.CostUSD != 0.03 || r.InputTokens != 120 || r.OutputTokens != 80 || r.CacheReadTokens != 0 || r.CacheCreationTokens != 0 {
					t.Errorf("usage = %v/%d/%d/%d/%d, want 0.03/120/80/0/0",
						r.CostUSD, r.InputTokens, r.OutputTokens, r.CacheReadTokens, r.CacheCreationTokens)
				}
			},
		},
		{
			name:  "tool name survives a later line without one",
			lines: [][]func(*parser.Event){{tool("Bash")}, {tool("")}},
			check: func(t *testing.T, r EventRow) {
				if r.ToolName != "Bash" {
					t.Errorf("tool_name = %q, want Bash", r.ToolName)
				}
			},
		},
		{
			name:  "preview takes the last line",
			lines: [][]func(*parser.Event){{preview("first")}, {preview("second")}},
			check: func(t *testing.T, r EventRow) {
				if r.ContentPreview != "second" {
					t.Errorf("preview = %q, want second", r.ContentPreview)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			db := openTestDB(t)
			for i, opts := range tt.lines {
				ev := &parser.Event{MessageID: "msg-1", Type: "assistant", Role: "assistant", Timestamp: ts.Add(time.Duration(i) * time.Second)}
				for _, o := range opts {
					o(ev)
				}
				if err := db.PersistBatch(&EventBatch{
					Events:   []EventInsert{{SessionID: "s1", Event: ev}},
					Sessions: []*session.Session{{ID: "s1"}},
				}); err != nil {
					t.Fatalf("PersistBatch line %d: %v", i, err)
				}
			}
			rows, err := db.ListEvents("s1", 10, 0)
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != 1 {
				t.Fatalf("got %d rows, want 1", len(rows))
			}
			tt.check(t, rows[0])
		})
	}
}

func TestRowKey(t *testing.T) {
	t.Parallel()
	tests := []struct {
		ev   parser.Event
		want string
	}{
		{parser.Event{MessageID: "m", UUID: "u"}, "m"},
		{parser.Event{UUID: "u"}, "u"},
		{parser.Event{}, ""},
	}
	for _, tt := range tests {
		if got := RowKey(&tt.ev); got != tt.want {
			t.Errorf("RowKey(%+v) = %q, want %q", tt.ev, got, tt.want)
		}
	}
}
