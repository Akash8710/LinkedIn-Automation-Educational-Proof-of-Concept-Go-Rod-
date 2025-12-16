package storage

import "database/sql"

func Init(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS actions (id INTEGER PRIMARY KEY)`)
	return err
}
