package database

import "database/sql"

func Migrate(db *sql.DB) error {

	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS movies (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		image_url TEXT NULL,
		description TEXT NOT NULL,
		duration INTEGER NOT NULL,
		constraint chk_duration_positive check (duration > 0)
		)
		`)
	return err
}
