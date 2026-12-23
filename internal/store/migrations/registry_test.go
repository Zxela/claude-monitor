package migrations

import (
	"database/sql"
	"math"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// rollDownTo rolls back migrations one at a time until the named migration has
// been rolled back, so tests targeting a specific migration's Down don't break
// every time a new head migration is added.
func rollDownTo(t *testing.T, db *sql.DB, name string) {
	t.Helper()
	for {
		got, err := RunDown(db)
		if err != nil {
			t.Fatalf("RunDown: %v", err)
		}
		if got == name {
			return
		}
	}
}

func TestGetVersion_FreshDB(t *testing.T) {
	db := openTestDB(t)
	v, err := GetVersion(db)
	if err != nil {
		t.Fatal(err)
	}
	if v != 0 {
		t.Errorf("expected version 0, got %d", v)
	}
}

func TestRunUp_AppliesAllMigrations(t *testing.T) {
	saved := registry
	defer func() { registry = saved }()
	registry = nil

	Register(1, Migration{
		Name: "create_test_table",
		Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`CREATE TABLE test (id TEXT)`)
			return err
		},
		Down: func(tx *sql.Tx) error {
			_, err := tx.Exec(`DROP TABLE test`)
			return err
		},
	})
	Register(2, Migration{
		Name: "add_test_column",
		Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`ALTER TABLE test ADD COLUMN name TEXT DEFAULT ''`)
			return err
		},
		Down: func(tx *sql.Tx) error {
			_, err := tx.Exec(`CREATE TABLE test_bak AS SELECT id FROM test;
				DROP TABLE test; ALTER TABLE test_bak RENAME TO test`)
			return err
		},
	})

	db := openTestDB(t)

	applied, err := RunUp(db)
	if err != nil {
		t.Fatal(err)
	}
	if applied != 2 {
		t.Errorf("expected 2 applied, got %d", applied)
	}

	v, err := GetVersion(db)
	if err != nil {
		t.Fatal(err)
	}
	if v != 2 {
		t.Errorf("expected version 2, got %d", v)
	}

	// Verify table and column exist.
	_, err = db.Exec(`INSERT INTO test (id, name) VALUES ('a', 'hello')`)
	if err != nil {
		t.Fatalf("insert failed: %v", err)
	}
}

func TestRunUp_SkipsAlreadyApplied(t *testing.T) {
	saved := registry
	defer func() { registry = saved }()
	registry = nil

	Register(1, Migration{
		Name: "create_test_table",
		Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`CREATE TABLE test (id TEXT)`)
			return err
		},
		Down: func(tx *sql.Tx) error {
			_, err := tx.Exec(`DROP TABLE test`)
			return err
		},
	})

	db := openTestDB(t)

	// Run once.
	if _, err := RunUp(db); err != nil {
		t.Fatal(err)
	}

	// Add second migration.
	Register(2, Migration{
		Name: "add_column",
		Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`ALTER TABLE test ADD COLUMN val TEXT DEFAULT ''`)
			return err
		},
		Down: func(tx *sql.Tx) error {
			return nil
		},
	})

	// Run again — should only apply migration 2.
	applied, err := RunUp(db)
	if err != nil {
		t.Fatal(err)
	}
	if applied != 1 {
		t.Errorf("expected 1 applied, got %d", applied)
	}

	v, err := GetVersion(db)
	if err != nil {
		t.Fatal(err)
	}
	if v != 2 {
		t.Errorf("expected version 2, got %d", v)
	}
}

func TestRunDown_RollsBackLastMigration(t *testing.T) {
	saved := registry
	defer func() { registry = saved }()
	registry = nil

	Register(1, Migration{
		Name: "create_test_table",
		Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`CREATE TABLE test (id TEXT)`)
			return err
		},
		Down: func(tx *sql.Tx) error {
			_, err := tx.Exec(`DROP TABLE test`)
			return err
		},
	})

	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatal(err)
	}

	name, err := RunDown(db)
	if err != nil {
		t.Fatal(err)
	}
	if name != "create_test_table" {
		t.Errorf("expected name 'create_test_table', got %q", name)
	}

	v, err := GetVersion(db)
	if err != nil {
		t.Fatal(err)
	}
	if v != 0 {
		t.Errorf("expected version 0, got %d", v)
	}
}

func TestRunDown_NothingToRollback(t *testing.T) {
	saved := registry
	defer func() { registry = saved }()
	registry = nil

	db := openTestDB(t)
	_, err := RunDown(db)
	if err == nil {
		t.Error("expected error when nothing to rollback")
	}
}

func TestStatus(t *testing.T) {
	saved := registry
	defer func() { registry = saved }()
	registry = nil

	Register(1, Migration{Name: "first", Up: func(tx *sql.Tx) error { return nil }, Down: func(tx *sql.Tx) error { return nil }})
	Register(2, Migration{Name: "second", Up: func(tx *sql.Tx) error { return nil }, Down: func(tx *sql.Tx) error { return nil }})

	db := openTestDB(t)

	current, latest, pending, err := Status(db)
	if err != nil {
		t.Fatal(err)
	}
	if current != 0 {
		t.Errorf("current: got %d, want 0", current)
	}
	if latest != 2 {
		t.Errorf("latest: got %d, want 2", latest)
	}
	if len(pending) != 2 {
		t.Errorf("pending: got %d, want 2", len(pending))
	}
}

// TestOpus48Pricing_SeededAndReversible runs the REAL migration registry to head
// and asserts migration 014 seeds the claude-opus-4-8 model_pricing row at $5/$25
// (matching Opus 4.5/4.6/4.7), then rolls back 014 and confirms only that row is
// removed (011's rows survive).
func TestOpus48Pricing_SeededAndReversible(t *testing.T) {
	// Uses the real package registry (no swap) so all numbered migrations apply.
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}

	var input, output, cacheRead, cacheCreate float64
	err := db.QueryRow(
		`SELECT input_per_mtok, output_per_mtok, cache_read_per_mtok, cache_create_per_mtok FROM model_pricing WHERE model_prefix = 'claude-opus-4-8'`,
	).Scan(&input, &output, &cacheRead, &cacheCreate)
	if err != nil {
		t.Fatalf("claude-opus-4-8 row not found after RunUp: %v", err)
	}
	if input != 5.0 {
		t.Errorf("input_per_mtok = %v, want 5", input)
	}
	if output != 25.0 {
		t.Errorf("output_per_mtok = %v, want 25", output)
	}
	// Cache rates follow the Opus convention from migration 011: cache read is
	// 10% of input and 5m cache create is 1.25x input.
	if cacheRead != 0.50 {
		t.Errorf("cache_read_per_mtok = %v, want 0.50", cacheRead)
	}
	if cacheCreate != 6.25 {
		t.Errorf("cache_create_per_mtok = %v, want 6.25", cacheCreate)
	}

	// Roll back through head until 014 itself is rolled back.
	rollDownTo(t, db, "opus_4_8_pricing")

	// The opus-4-8 row must be gone.
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM model_pricing WHERE model_prefix = 'claude-opus-4-8'`).Scan(&n); err != nil {
		t.Fatalf("count after down: %v", err)
	}
	if n != 0 {
		t.Errorf("claude-opus-4-8 row should be removed after RunDown, found %d", n)
	}

	// But the rows seeded by migration 011 must remain intact.
	if err := db.QueryRow(`SELECT COUNT(*) FROM model_pricing WHERE model_prefix = 'claude-opus-4-6'`).Scan(&n); err != nil {
		t.Fatalf("count opus-4-6 after down: %v", err)
	}
	if n != 1 {
		t.Errorf("claude-opus-4-6 (from migration 011) should survive 014 rollback, found %d", n)
	}
}

// TestOpus48Pricing_DownPreservesUserEditedRow verifies migration 014's Down is
// value-gated: if the user has edited the claude-opus-4-8 price (e.g. via the
// pricing API) away from the seeded values, a rollback must NOT delete it, since
// Up used INSERT OR IGNORE and never created/owned that edited row.
func TestOpus48Pricing_DownPreservesUserEditedRow(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}

	// Simulate a user edit of the price after the migration seeded it.
	if _, err := db.Exec(
		`UPDATE model_pricing SET input_per_mtok = 9.0, output_per_mtok = 45.0 WHERE model_prefix = 'claude-opus-4-8'`,
	); err != nil {
		t.Fatalf("simulate user edit: %v", err)
	}

	// Roll back through head until 014 itself is rolled back. (A single bare
	// RunDown here only rolled back whatever the head migration was, so this
	// test was vacuous — 014's Down never actually ran.)
	rollDownTo(t, db, "opus_4_8_pricing")

	// The user-edited row must survive the rollback, untouched.
	var in, out float64
	err := db.QueryRow(
		`SELECT input_per_mtok, output_per_mtok FROM model_pricing WHERE model_prefix = 'claude-opus-4-8'`,
	).Scan(&in, &out)
	if err != nil {
		t.Fatalf("user-edited claude-opus-4-8 row should survive 014 rollback, but: %v", err)
	}
	if in != 9.0 || out != 45.0 {
		t.Errorf("user edit not preserved: input=%v output=%v, want 9/45", in, out)
	}
}

// TestFable5Pricing_SeededAndReversible runs the REAL migration registry to head
// and asserts migration 018 seeds the claude-fable-5 model_pricing row at $10/$50
// (double the Opus 4.x rate), then rolls back 018 and confirms only that row is
// removed (earlier seeds survive).
func TestFable5Pricing_SeededAndReversible(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}

	var input, output, cacheRead, cacheCreate float64
	err := db.QueryRow(
		`SELECT input_per_mtok, output_per_mtok, cache_read_per_mtok, cache_create_per_mtok FROM model_pricing WHERE model_prefix = 'claude-fable-5'`,
	).Scan(&input, &output, &cacheRead, &cacheCreate)
	if err != nil {
		t.Fatalf("claude-fable-5 row not found after RunUp: %v", err)
	}
	if input != 10.0 {
		t.Errorf("input_per_mtok = %v, want 10", input)
	}
	if output != 50.0 {
		t.Errorf("output_per_mtok = %v, want 50", output)
	}
	// Cache rates follow the convention from migration 011: cache read is
	// 10% of input and 5m cache create is 1.25x input.
	if cacheRead != 1.0 {
		t.Errorf("cache_read_per_mtok = %v, want 1.0", cacheRead)
	}
	if cacheCreate != 12.50 {
		t.Errorf("cache_create_per_mtok = %v, want 12.50", cacheCreate)
	}

	// Roll back through head until 018 itself is rolled back.
	rollDownTo(t, db, "fable_5_pricing")

	// The fable-5 row must be gone.
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM model_pricing WHERE model_prefix = 'claude-fable-5'`).Scan(&n); err != nil {
		t.Fatalf("count after down: %v", err)
	}
	if n != 0 {
		t.Errorf("claude-fable-5 row should be removed after RunDown, found %d", n)
	}

	// But rows seeded by earlier migrations must remain intact.
	if err := db.QueryRow(`SELECT COUNT(*) FROM model_pricing WHERE model_prefix = 'claude-opus-4-8'`).Scan(&n); err != nil {
		t.Fatalf("count opus-4-8 after down: %v", err)
	}
	if n != 1 {
		t.Errorf("claude-opus-4-8 (from migration 014) should survive 018 rollback, found %d", n)
	}
}

// TestFable5Pricing_DownPreservesUserEditedRow verifies migration 018's Down is
// value-gated: if the user has edited the claude-fable-5 price away from the
// seeded values, a rollback must NOT delete it.
func TestFable5Pricing_DownPreservesUserEditedRow(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}

	// Simulate a user edit of the price after the migration seeded it.
	if _, err := db.Exec(
		`UPDATE model_pricing SET input_per_mtok = 8.0, output_per_mtok = 40.0 WHERE model_prefix = 'claude-fable-5'`,
	); err != nil {
		t.Fatalf("simulate user edit: %v", err)
	}

	// Roll back through head until 018 itself is rolled back.
	rollDownTo(t, db, "fable_5_pricing")

	// The user-edited row must survive the rollback, untouched.
	var in, out float64
	err := db.QueryRow(
		`SELECT input_per_mtok, output_per_mtok FROM model_pricing WHERE model_prefix = 'claude-fable-5'`,
	).Scan(&in, &out)
	if err != nil {
		t.Fatalf("user-edited claude-fable-5 row should survive 018 rollback, but: %v", err)
	}
	if in != 8.0 || out != 40.0 {
		t.Errorf("user edit not preserved: input=%v output=%v, want 8/40", in, out)
	}
}

func TestFailedMigration_RollsBack(t *testing.T) {
	saved := registry
	defer func() { registry = saved }()
	registry = nil

	Register(1, Migration{
		Name: "good",
		Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`CREATE TABLE test (id TEXT)`)
			return err
		},
		Down: func(tx *sql.Tx) error { return nil },
	})
	Register(2, Migration{
		Name: "bad",
		Up: func(tx *sql.Tx) error {
			return sql.ErrNoRows // simulate failure
		},
		Down: func(tx *sql.Tx) error { return nil },
	})

	db := openTestDB(t)
	_, err := RunUp(db)
	if err == nil {
		t.Fatal("expected error from bad migration")
	}

	// Version should be 1 (good migration applied, bad one rolled back).
	v, err := GetVersion(db)
	if err != nil {
		t.Fatal(err)
	}
	if v != 1 {
		t.Errorf("expected version 1 after failed migration 2, got %d", v)
	}
}

// Runner B reads version 0, then runner A applies every migration before B's
// first write. B must not re-apply them on top of A's commits.
func TestRunUp_ConcurrentRunnerDoesNotReapply(t *testing.T) {
	saved := registry
	defer func() { registry = saved }()
	registry = nil

	path := filepath.Join(t.TempDir(), "test.db")
	open := func() *sql.DB {
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		return db
	}
	dbA, dbB := open(), open()
	// WAL lets A commit while B holds a read snapshot; rollback journal would deadlock.
	if _, err := dbA.Exec(`PRAGMA journal_mode=WAL; CREATE TABLE runs (v INTEGER)`); err != nil {
		t.Fatal(err)
	}

	var aErr error
	ranA := false
	Register(1, Migration{
		Name: "one",
		Up: func(tx *sql.Tx) error {
			if !ranA {
				ranA = true
				_, aErr = RunUp(dbA)
			}
			_, err := tx.Exec(`INSERT INTO runs VALUES (1)`)
			return err
		},
		Down: func(tx *sql.Tx) error { return nil },
	})
	Register(2, Migration{
		Name: "two",
		Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`INSERT INTO runs VALUES (2)`)
			return err
		},
		Down: func(tx *sql.Tx) error { return nil },
	})

	_, bErr := RunUp(dbB)
	if aErr != nil {
		t.Fatalf("runner A: %v", aErr)
	}
	if bErr == nil {
		t.Error("runner B wrote on a stale snapshot; want an error")
	}

	var n int
	if err := dbA.QueryRow(`SELECT COUNT(*) FROM runs`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("migrations ran %d times in total, want 2", n)
	}
	if v, err := GetVersion(dbA); err != nil || v != 2 {
		t.Errorf("version = %d, %v; want 2", v, err)
	}
}

// TestMigration017_ReattributesChildRepos runs the REAL registry to head, then
// re-applies migration 017 against populated data (by rolling its version back to
// 16 and running up again) to verify children — including a multi-level chain —
// are re-pointed at their parent's repo_id, root sessions are left alone, and a
// second application is a no-op (idempotent).
func TestMigration017_ReattributesChildRepos(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}

	// Seed sessions AFTER the initial RunUp (so 017's first pass saw an empty
	// table). A root in a real repo, a child with a phantom worktree repo, and a
	// grandchild with its own phantom repo. parent_repo is a sibling root in a
	// different project that must be untouched.
	seed := func(id, parentID, repoID string) {
		t.Helper()
		if _, err := db.Exec(
			`INSERT INTO sessions (id, parent_id, repo_id) VALUES (?, ?, ?)`,
			id, parentID, repoID,
		); err != nil {
			t.Fatalf("seed %s: %v", id, err)
		}
	}
	// Insert in REVERSE depth order (grandchild, then child, then root) so the
	// child/grandchild rows get LOWER rowids than their parents. SQLite walks an
	// UPDATE in rowid order reading values written earlier in the same statement,
	// so this ordering means a single pass advances each chain by only one level —
	// the grandchild genuinely requires the fixpoint loop's second pass to reach
	// the root project. (With the natural parent-first order, one pass would
	// cascade the whole chain and the multi-pass loop would never be exercised.)
	seed("grandchild", "child", "agent-cafef00d") // phantom, one level deeper
	seed("child", "root", "agent-deadbeef")       // phantom worktree repo
	seed("root", "", "github.com/acme/widget")
	seed("other-root", "", "github.com/acme/other")

	// Re-apply 017 against the now-populated table: roll the version back to 16
	// (017's Down is a no-op, leaving rows intact; later migrations stacked on
	// top roll back too) then RunUp re-applies 017 and everything above it.
	rollbackTo16 := func() {
		t.Helper()
		for {
			v, err := GetVersion(db)
			if err != nil {
				t.Fatalf("GetVersion: %v", err)
			}
			if v <= 16 {
				break
			}
			if _, err := RunDown(db); err != nil {
				t.Fatalf("RunDown from v%d: %v", v, err)
			}
		}
	}
	rollbackTo16()
	if v, _ := GetVersion(db); v != 16 {
		t.Fatalf("after rollback: version = %d, want 16", v)
	}
	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp (applies 017): %v", err)
	}

	repoOf := func(id string) string {
		t.Helper()
		var r string
		if err := db.QueryRow(`SELECT COALESCE(repo_id,'') FROM sessions WHERE id = ?`, id).Scan(&r); err != nil {
			t.Fatalf("read repo of %s: %v", id, err)
		}
		return r
	}

	if got := repoOf("child"); got != "github.com/acme/widget" {
		t.Errorf("child repo = %q, want inherited github.com/acme/widget", got)
	}
	// Multi-level: grandchild should propagate up to the root project via the fixpoint loop.
	if got := repoOf("grandchild"); got != "github.com/acme/widget" {
		t.Errorf("grandchild repo = %q, want propagated github.com/acme/widget", got)
	}
	if got := repoOf("root"); got != "github.com/acme/widget" {
		t.Errorf("root repo = %q, want unchanged github.com/acme/widget", got)
	}
	if got := repoOf("other-root"); got != "github.com/acme/other" {
		t.Errorf("other-root repo = %q, want unchanged github.com/acme/other", got)
	}

	// Idempotent: rolling back and re-applying again must yield identical results.
	rollbackTo16()
	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp 017 (2nd): %v", err)
	}
	if got := repoOf("grandchild"); got != "github.com/acme/widget" {
		t.Errorf("after 2nd apply: grandchild repo = %q, want github.com/acme/widget", got)
	}
}

// columnExists reports whether a column is present on a table.
func columnExists(t *testing.T, db *sql.DB, table, col string) bool {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		t.Fatalf("pragma_table_info(%s): %v", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan column: %v", err)
		}
		if name == col {
			return true
		}
	}
	return false
}

// indexExists reports whether a named index exists.
func indexExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name=?`, name).Scan(&n); err != nil {
		t.Fatalf("index lookup: %v", err)
	}
	return n > 0
}

// TestMigration013_DownRoundTrip runs the REAL registry to head, rolls back past
// migration 013 (workflow columns), asserts the columns + index are dropped, then
// re-applies to head — verifying 013's Down is correct and reversible. It rolls
// back to version 12 generically so it stays valid as later migrations stack on 013.
func TestMigration013_DownRoundTrip(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	for _, col := range []string{"workflow_id", "agent_id", "agent_kind"} {
		if !columnExists(t, db, "sessions", col) {
			t.Fatalf("after RunUp: sessions.%s missing", col)
		}
	}
	if !indexExists(t, db, "idx_sessions_workflow") {
		t.Fatal("after RunUp: idx_sessions_workflow missing")
	}

	// Roll back everything above migration 12 (013 and anything stacked on it).
	for {
		v, err := GetVersion(db)
		if err != nil {
			t.Fatalf("GetVersion: %v", err)
		}
		if v <= 12 {
			break
		}
		if _, err := RunDown(db); err != nil {
			t.Fatalf("RunDown from v%d: %v", v, err)
		}
	}

	// 013's columns and index must be gone.
	for _, col := range []string{"workflow_id", "agent_id", "agent_kind"} {
		if columnExists(t, db, "sessions", col) {
			t.Errorf("after rollback past 013: sessions.%s should be dropped", col)
		}
	}
	if indexExists(t, db, "idx_sessions_workflow") {
		t.Error("after rollback past 013: idx_sessions_workflow should be dropped")
	}

	// Re-apply to head — 013 (and anything above) must cleanly re-create the columns.
	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp after rollback: %v", err)
	}
	if !columnExists(t, db, "sessions", "workflow_id") {
		t.Error("after re-RunUp: workflow_id not restored")
	}
	if !indexExists(t, db, "idx_sessions_workflow") {
		t.Error("after re-RunUp: idx_sessions_workflow not restored")
	}
}

// TestToolResultJoinIndex_UpDown verifies migration 019 creates the covering
// index used by the ToolUsage/SessionSkills tool_use→tool_result self-join,
// and that rolling it back removes it.
func TestToolResultJoinIndex_UpDown(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	if !indexExists(t, db, "idx_events_result_lookup") {
		t.Fatal("idx_events_result_lookup missing after RunUp")
	}

	rollDownTo(t, db, "tool_result_join_index")
	if indexExists(t, db, "idx_events_result_lookup") {
		t.Error("idx_events_result_lookup should be dropped after RunDown")
	}

	// Re-apply to head — must cleanly re-create the index.
	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp: %v", err)
	}
	if !indexExists(t, db, "idx_events_result_lookup") {
		t.Error("idx_events_result_lookup not restored after re-RunUp")
	}
}

// TestFixOpus48Pricing_CorrectsBadRowAndRecomputes verifies migration 020:
// a claude-opus-4-8 pricing row at the known-bad 3x rates ($15/$75) is
// corrected to $5/$25, affected event costs are recomputed from tokens, and
// session aggregates (including restart-inflated error_count) are re-synced
// with the events ledger.
func TestFixOpus48Pricing_CorrectsBadRowAndRecomputes(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	rollDownTo(t, db, "fix_opus_4_8_pricing") // version now 19

	// Recreate the bad state: 3x pricing row, an event costed at the inflated
	// rate, an error event, and a session row with inflated aggregates
	// (cost at 3x, error_count doubled by restart replay).
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("exec %q: %v", q, err)
		}
	}
	mustExec(`UPDATE model_pricing SET input_per_mtok=15.0, output_per_mtok=75.0,
		cache_read_per_mtok=1.5, cache_create_per_mtok=18.75 WHERE model_prefix='claude-opus-4-8'`)
	mustExec(`INSERT INTO sessions (id, model, total_cost, input_tokens, error_count)
		VALUES ('s-020', 'claude-opus-4-8', 15.0, 1000000, 2)`)
	mustExec(`INSERT INTO events (session_id, uuid, message_id, model, cost_usd, input_tokens, timestamp)
		VALUES ('s-020', 'u1', 'm1', 'claude-opus-4-8', 15.0, 1000000, '2026-06-01T00:00:00Z')`)
	mustExec(`INSERT INTO events (session_id, uuid, message_id, is_error, timestamp)
		VALUES ('s-020', 'u2', '', 1, '2026-06-01T00:00:01Z')`)

	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp: %v", err)
	}

	var in, out, cr, cc float64
	if err := db.QueryRow(`SELECT input_per_mtok, output_per_mtok, cache_read_per_mtok,
		cache_create_per_mtok FROM model_pricing WHERE model_prefix='claude-opus-4-8'`).
		Scan(&in, &out, &cr, &cc); err != nil {
		t.Fatalf("pricing row: %v", err)
	}
	if in != 5.0 || out != 25.0 || cr != 0.50 || cc != 6.25 {
		t.Errorf("pricing row = %v/%v/%v/%v, want 5/25/0.5/6.25", in, out, cr, cc)
	}

	var evCost float64
	if err := db.QueryRow(`SELECT cost_usd FROM events WHERE message_id='m1'`).Scan(&evCost); err != nil {
		t.Fatalf("event cost: %v", err)
	}
	if evCost != 5.0 {
		t.Errorf("event cost_usd = %v, want 5.0 (1M input tokens at $5/MTok)", evCost)
	}

	var sessCost float64
	var errCount int
	if err := db.QueryRow(`SELECT total_cost, error_count FROM sessions WHERE id='s-020'`).
		Scan(&sessCost, &errCount); err != nil {
		t.Fatalf("session row: %v", err)
	}
	if sessCost != 5.0 {
		t.Errorf("session total_cost = %v, want 5.0", sessCost)
	}
	if errCount != 1 {
		t.Errorf("session error_count = %d, want 1 (doubled count must be recomputed)", errCount)
	}
}

// TestFixOpus48Pricing_PreservesCustomPricing verifies migration 020's value
// gate: a deliberately customized claude-opus-4-8 row (any rates other than
// the known-bad 15/75) is left untouched and its events are not recomputed.
func TestFixOpus48Pricing_PreservesCustomPricing(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	rollDownTo(t, db, "fix_opus_4_8_pricing")

	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("exec %q: %v", q, err)
		}
	}
	mustExec(`UPDATE model_pricing SET input_per_mtok=12.0, output_per_mtok=60.0,
		cache_read_per_mtok=1.2, cache_create_per_mtok=15.0 WHERE model_prefix='claude-opus-4-8'`)
	mustExec(`INSERT INTO sessions (id, model, total_cost, input_tokens)
		VALUES ('s-020c', 'claude-opus-4-8', 12.0, 1000000)`)
	mustExec(`INSERT INTO events (session_id, uuid, message_id, model, cost_usd, input_tokens, timestamp)
		VALUES ('s-020c', 'u1', 'm1', 'claude-opus-4-8', 12.0, 1000000, '2026-06-01T00:00:00Z')`)

	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp: %v", err)
	}

	var in, out float64
	if err := db.QueryRow(`SELECT input_per_mtok, output_per_mtok FROM model_pricing
		WHERE model_prefix='claude-opus-4-8'`).Scan(&in, &out); err != nil {
		t.Fatalf("pricing row: %v", err)
	}
	if in != 12.0 || out != 60.0 {
		t.Errorf("custom pricing row = %v/%v, want 12/60 untouched", in, out)
	}

	var evCost float64
	if err := db.QueryRow(`SELECT cost_usd FROM events WHERE message_id='m1'`).Scan(&evCost); err != nil {
		t.Fatalf("event cost: %v", err)
	}
	if evCost != 12.0 {
		t.Errorf("event cost_usd = %v, want 12.0 untouched (custom pricing)", evCost)
	}
}

// TestClaude5xPricing_SeedsAndRecomputes verifies migration 021 seeds the 5.x
// rows, reprices events that fell back to the default rate (longest prefix
// wins), re-syncs session totals, and leaves a pre-existing custom row and its
// events alone.
func TestClaude5xPricing_SeedsAndRecomputes(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	rollDownTo(t, db, "claude_5x_pricing")

	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("exec %q: %v", q, err)
		}
	}
	mustExec(`INSERT INTO model_pricing (model_prefix, input_per_mtok, output_per_mtok,
		cache_read_per_mtok, cache_create_per_mtok) VALUES ('claude-sonnet-5-5', 1.0, 1.0, 1.0, 1.0)`)
	mustExec(`INSERT INTO sessions (id, model, total_cost) VALUES ('s-021', 'claude-opus-5-5', 6.0)`)
	// 1M input tokens each, costed at the Sonnet 4.6 fallback ($3).
	for _, ev := range []struct{ uuid, msg, model string }{
		{"u1", "m1", "claude-opus-5-5[1m]"},
		{"u2", "m2", "claude-opus-5"},
		{"u3", "m3", "claude-sonnet-5-5"},
	} {
		mustExec(`INSERT INTO events (session_id, uuid, message_id, model, cost_usd, input_tokens, timestamp)
			VALUES ('s-021', ?, ?, ?, 3.0, 1000000, '2026-10-01T00:00:00Z')`, ev.uuid, ev.msg, ev.model)
	}

	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp: %v", err)
	}

	for msg, want := range map[string]float64{"m1": 4.0, "m2": 5.0, "m3": 3.0} {
		var got float64
		if err := db.QueryRow(`SELECT cost_usd FROM events WHERE message_id=?`, msg).Scan(&got); err != nil {
			t.Fatalf("event %s: %v", msg, err)
		}
		if got != want {
			t.Errorf("event %s cost_usd = %v, want %v", msg, got, want)
		}
	}

	var sessCost float64
	if err := db.QueryRow(`SELECT total_cost FROM sessions WHERE id='s-021'`).Scan(&sessCost); err != nil {
		t.Fatalf("session row: %v", err)
	}
	if sessCost != 12.0 {
		t.Errorf("session total_cost = %v, want 12.0", sessCost)
	}

	var in float64
	if err := db.QueryRow(`SELECT input_per_mtok FROM model_pricing WHERE model_prefix='claude-sonnet-5-5'`).Scan(&in); err != nil {
		t.Fatalf("sonnet-5-5 row: %v", err)
	}
	if in != 1.0 {
		t.Errorf("custom sonnet-5-5 input_per_mtok = %v, want 1.0 untouched", in)
	}

	rollDownTo(t, db, "claude_5x_pricing")
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM model_pricing WHERE model_prefix IN ('claude-opus-5-5','claude-opus-5')`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("seeded rows should be removed on rollback, found %d", n)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM model_pricing WHERE model_prefix='claude-sonnet-5-5'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("custom sonnet-5-5 row should survive rollback, found %d", n)
	}
}

func TestDropCollapsedKeylessEvents(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	rollDownTo(t, db, "drop_collapsed_keyless_events")

	for _, q := range []string{
		`INSERT INTO events (id, session_id, uuid, type, content_preview, timestamp) VALUES (1, 's', '', 'mode', 'collapsed', '2026-10-01T00:00:00Z')`,
		`INSERT INTO events (id, session_id, uuid, type, content_preview, timestamp) VALUES (2, 's', 'u2', 'user', 'kept', '2026-10-01T00:00:01Z')`,
		`INSERT INTO event_content (event_id, tier, content) VALUES (1, 'hot', 'x')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp: %v", err)
	}

	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM events`).Scan(&n); err != nil || n != 1 {
		t.Errorf("events = %d (err %v), want 1", n, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM event_content`).Scan(&n); err != nil || n != 0 {
		t.Errorf("event_content = %d (err %v), want 0", n, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM events_fts WHERE events_fts MATCH 'kept'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("fts match for kept row = %d (err %v), want 1", n, err)
	}
}

func TestSessionAITitlePRLink_UpDown(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	for _, col := range []string{"ai_title", "pr_links"} {
		if !columnExists(t, db, "sessions", col) {
			t.Fatalf("after RunUp: sessions.%s missing", col)
		}
	}

	rollDownTo(t, db, "session_ai_title_pr_link")
	for _, col := range []string{"ai_title", "pr_links"} {
		if columnExists(t, db, "sessions", col) {
			t.Errorf("after RunDown: sessions.%s should be dropped", col)
		}
	}
	// Versions may have gaps; the next Down must find a registered migration.
	if _, err := RunDown(db); err != nil {
		t.Fatalf("RunDown below 025: %v", err)
	}

	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp: %v", err)
	}
	if !columnExists(t, db, "sessions", "pr_links") {
		t.Error("pr_links not restored after re-RunUp")
	}
}

func TestRecountSessionEvents(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	rollDownTo(t, db, "recount_session_events")
	for _, q := range []string{
		`INSERT INTO sessions (id, event_count, message_count) VALUES ('s', 99, 42)`,
		`INSERT INTO sessions (id, event_count, message_count) VALUES ('empty', 7, 5)`,
		`INSERT INTO events (session_id, uuid, message_id, type, timestamp) VALUES ('s', 'a1', 'm1', 'assistant', '2026-10-01T00:00:00Z')`,
		`INSERT INTO events (session_id, uuid, type, timestamp) VALUES ('s', 'u1', 'user', '2026-10-01T00:00:01Z')`,
		`INSERT INTO events (session_id, uuid, type, timestamp) VALUES ('s', 'x1', 'system', '2026-10-01T00:00:02Z')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp: %v", err)
	}
	var ev, msg int
	if err := db.QueryRow(`SELECT event_count, message_count FROM sessions WHERE id='s'`).Scan(&ev, &msg); err != nil {
		t.Fatal(err)
	}
	if ev != 3 || msg != 2 {
		t.Errorf("counts = %d events, %d messages; want 3, 2", ev, msg)
	}
	if err := db.QueryRow(`SELECT event_count, message_count FROM sessions WHERE id='empty'`).Scan(&ev, &msg); err != nil {
		t.Fatal(err)
	}
	if ev != 0 || msg != 0 {
		t.Errorf("empty session counts = %d events, %d messages; want 0, 0", ev, msg)
	}
}

func TestHaiku55LongContextPricing_RecomputesAcrossBoundary(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	rollDownTo(t, db, "haiku_5_5_long_context_pricing")

	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("exec %q: %v", q, err)
		}
	}
	mustExec(`INSERT INTO sessions (id, model, total_cost) VALUES ('s-026', 'claude-haiku-5-5', 1.0)`)
	// Both rows were costed on the base card.
	for _, ev := range []struct {
		uuid, msg                  string
		in, cacheRead, cacheCreate int
	}{
		{"u1", "at", 100_000, 0, 0},
		{"u2", "over", 1, 60_000, 40_000},
	} {
		mustExec(`INSERT INTO events (session_id, uuid, message_id, model, cost_usd,
			input_tokens, output_tokens, cache_read_tokens, cache_creation_tokens, timestamp)
			VALUES ('s-026', ?, ?, 'claude-haiku-5-5', 0.5, ?, 1000, ?, ?, '2026-10-01T00:00:00Z')`,
			ev.uuid, ev.msg, ev.in, ev.cacheRead, ev.cacheCreate)
	}

	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp: %v", err)
	}

	want := map[string]float64{
		"at":   100_000*0.10/1e6 + 1000*0.50/1e6,
		"over": 1*0.50/1e6 + 60_000*0.05/1e6 + 40_000*0.625/1e6 + 1000*2.50/1e6,
	}
	for msg, w := range want {
		var got float64
		if err := db.QueryRow(`SELECT cost_usd FROM events WHERE message_id=?`, msg).Scan(&got); err != nil {
			t.Fatalf("event %s: %v", msg, err)
		}
		if math.Abs(got-w) > 1e-12 {
			t.Errorf("event %s cost_usd = %v, want %v", msg, got, w)
		}
	}
	var sessCost float64
	if err := db.QueryRow(`SELECT total_cost FROM sessions WHERE id='s-026'`).Scan(&sessCost); err != nil {
		t.Fatal(err)
	}
	if w := want["at"] + want["over"]; math.Abs(sessCost-w) > 1e-12 {
		t.Errorf("session total_cost = %v, want %v", sessCost, w)
	}

	var threshold int64
	var longIn float64
	if err := db.QueryRow(`SELECT long_context_threshold, long_input_per_mtok FROM model_pricing
		WHERE model_prefix='claude-haiku-5-5'`).Scan(&threshold, &longIn); err != nil {
		t.Fatal(err)
	}
	if threshold != 100_000 || longIn != 0.50 {
		t.Errorf("haiku-5-5 tier = %d / %v, want 100000 / 0.50", threshold, longIn)
	}

	rollDownTo(t, db, "haiku_5_5_long_context_pricing")
	if columnExists(t, db, "model_pricing", "long_context_threshold") {
		t.Error("long_context_threshold should be dropped on rollback")
	}
}

func TestHaiku55LongContextPricing_SkipsEditedRow(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	rollDownTo(t, db, "haiku_5_5_long_context_pricing")
	if _, err := db.Exec(`UPDATE model_pricing SET input_per_mtok = 0.2 WHERE model_prefix='claude-haiku-5-5'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO events (session_id, uuid, message_id, model, cost_usd, input_tokens, timestamp)
		VALUES ('s', 'u', 'm', 'claude-haiku-5-5', 0.04, 200000, '2026-10-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp: %v", err)
	}
	var threshold int64
	var cost float64
	if err := db.QueryRow(`SELECT long_context_threshold FROM model_pricing WHERE model_prefix='claude-haiku-5-5'`).Scan(&threshold); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT cost_usd FROM events WHERE message_id='m'`).Scan(&cost); err != nil {
		t.Fatal(err)
	}
	if threshold != 0 || cost != 0.04 {
		t.Errorf("edited row: threshold %d, event cost %v; want 0 and 0.04 untouched", threshold, cost)
	}
}

func TestResumeFromOffsets_UpDown(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	newCols := []string{"status", "last_active_exact", "started_at_exact", "repo_source_rank", "repo_toplevel", "repo_inherited"}
	for _, col := range newCols {
		if !columnExists(t, db, "sessions", col) {
			t.Fatalf("sessions.%s missing", col)
		}
	}
	if _, err := db.Exec(`INSERT INTO file_offsets (path, session_id, byte_offset) VALUES ('/p', 's', 1)`); err != nil {
		t.Fatalf("file_offsets: %v", err)
	}

	rollDownTo(t, db, "resume_from_offsets")
	for _, col := range newCols {
		if columnExists(t, db, "sessions", col) {
			t.Errorf("sessions.%s still present after rollback", col)
		}
	}
	if _, err := db.Exec(`SELECT 1 FROM file_offsets`); err == nil {
		t.Error("file_offsets still present after rollback")
	}
	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp: %v", err)
	}
}

func TestCwdRepoRank_UpDown(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	newCols := []string{"source_rank", "repo_toplevel"}
	for _, col := range newCols {
		if !columnExists(t, db, "cwd_repos", col) {
			t.Fatalf("cwd_repos.%s missing", col)
		}
	}

	rollDownTo(t, db, "cwd_repo_rank")
	for _, col := range newCols {
		if columnExists(t, db, "cwd_repos", col) {
			t.Errorf("cwd_repos.%s still present after rollback", col)
		}
	}
	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp: %v", err)
	}
}

func TestRunDown_SkipsUnregisteredVersions(t *testing.T) {
	saved := registry
	defer func() { registry = saved }()
	registry = nil
	noop := func(*sql.Tx) error { return nil }
	Register(1, Migration{Name: "one", Up: noop, Down: noop})
	Register(4, Migration{Name: "four", Up: noop, Down: noop})

	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatal(err)
	}
	for _, want := range []struct {
		name    string
		version int
	}{{"four", 1}, {"one", 0}} {
		name, err := RunDown(db)
		if err != nil {
			t.Fatalf("RunDown: %v", err)
		}
		v, _ := GetVersion(db)
		if name != want.name || v != want.version {
			t.Errorf("RunDown rolled back %q to v%d, want %q to v%d", name, v, want.name, want.version)
		}
	}
}

func TestAwaitingUserStatus_RenamesWaiting(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	rollDownTo(t, db, "awaiting_user_status")
	if _, err := db.Exec(`INSERT INTO sessions (id, status) VALUES ('w', 'waiting'), ('t', 'thinking')`); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	for id, want := range map[string]string{"w": "awaiting_user", "t": "thinking"} {
		var got string
		if err := db.QueryRow(`SELECT status FROM sessions WHERE id = ?`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("status of %s = %q, want %q", id, got, want)
		}
	}
}

func TestRecordedEnd_UpDown(t *testing.T) {
	db := openTestDB(t)
	if _, err := RunUp(db); err != nil {
		t.Fatalf("RunUp: %v", err)
	}
	if !columnExists(t, db, "sessions", "recorded_end_at") {
		t.Fatal("sessions.recorded_end_at missing")
	}
	rollDownTo(t, db, "session_recorded_end")
	if columnExists(t, db, "sessions", "recorded_end_at") {
		t.Error("sessions.recorded_end_at still present after rollback")
	}
	if _, err := RunUp(db); err != nil {
		t.Fatalf("re-RunUp: %v", err)
	}
}
