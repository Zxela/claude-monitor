package migrations

import "database/sql"

func init() {
	Register(29, Migration{
		Name: "awaiting_user_status",
		Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`UPDATE sessions SET status = 'awaiting_user' WHERE status = 'waiting'`)
			return err
		},
		Down: func(tx *sql.Tx) error {
			_, err := tx.Exec(`UPDATE sessions SET status = 'waiting' WHERE status = 'awaiting_user'`)
			return err
		},
	})
}
