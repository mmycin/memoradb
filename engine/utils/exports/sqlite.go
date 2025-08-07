package exports

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	"github.com/mmycin/memoradb/engine/store"
)

func ExportBodyToSQLite(dbFile string, bodies []store.Body, storename string) error {
	db, err := sql.Open("sqlite3", dbFile)
	if err != nil {
		return err
	}
	defer db.Close()
	if storename == `""` {
		return fmt.Errorf("storename is empty")
	}
	createTableSQL := `CREATE TABLE IF NOT EXISTS "` + storename + `" (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		key TEXT NOT NULL,
		value TEXT NOT NULL
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		return fmt.Errorf("create table: %w", err)
	}

	// Prepare insert statement using the dynamic table name
	insertSQL := `INSERT INTO "` + storename + `" (key, value) VALUES (?, ?)`
	stmt, err := db.Prepare(insertSQL)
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
