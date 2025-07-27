package exports

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	"github.com/mmycin/memoradb/store"
)


func ExportBodyToSQLite(dbFile string, bodies []store.Body) error {
	db, err := sql.Open("sqlite3", dbFile)
	if err != nil {
		return err
	}
	defer db.Close()

	// Create table if not exists
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS data (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		key TEXT NOT NULL,
		value TEXT NOT NULL
	);`
	_, err = db.Exec(createTableSQL)
	if err != nil {
		return fmt.Errorf("create table: %w", err)
	}

	// Prepare insert statement
	stmt, err := db.Prepare("INSERT INTO data(key, value) VALUES(?, ?)")
	if err != nil {
		return fmt.Errorf("prepare insert: %w", err)
	}
	defer stmt.Close()

	// Insert rows
	for _, b := range bodies {
		_, err := stmt.Exec(b.Key, b.Value)
		if err != nil {
			return fmt.Errorf("insert row: %w", err)
		}
	}

	return nil
}