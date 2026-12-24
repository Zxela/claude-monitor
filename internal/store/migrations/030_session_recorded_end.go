package migrations

import "database/sql"

func init() {
	Register(30, Migration{
		Name: "session_recorded_end",
		Up: func(tx *sql.Tx) error {
			// ended_at is the last Event's time; this is the end Claude Code reported.
			_, err := tx.Exec(`ALTER TABLE sessions ADD COLUMN recorded_end_at TEXT NOT NULL DEFAULT ''`)
			return err
		},
		Down: func(tx *sql.Tx) error {
			_, err := tx.Exec(`ALTER TABLE sessions DROP COLUMN recorded_end_at`)
			return err
		},
	})
}
