package export

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportAllFormats(t *testing.T) {
	dir := t.TempDir()
	records := []Record{
		{Key: "github.com/go-chi/chi", Value: "https://github.com/go-chi/chi"},
		{Key: "special|chars", Value: "<script>alert(1)</script>\nline2, \"quoted\""},
	}

	// JSON
	jsonPath := filepath.Join(dir, "out.json")
	if err := Export(FormatJSON, jsonPath, "go-packages", records); err != nil {
		t.Fatalf("JSON export failed: %v", err)
	}
	rawJSON, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("read JSON: %v", err)
	}
	var gotJSON []Record
	if err := json.Unmarshal(rawJSON, &gotJSON); err != nil {
		t.Fatalf("unmarshal JSON: %v", err)
	}
	if len(gotJSON) != 2 || gotJSON[0] != records[0] {
		t.Fatalf("unexpected JSON records: %+v", gotJSON)
	}

	// CSV
	csvPath := filepath.Join(dir, "out.csv")
	if err := Export(FormatCSV, csvPath, "go-packages", records); err != nil {
		t.Fatalf("CSV export failed: %v", err)
	}
	rawCSV, _ := os.ReadFile(csvPath)
	if !strings.Contains(string(rawCSV), "github.com/go-chi/chi") {
		t.Fatalf("CSV missing expected key: %s", rawCSV)
	}

	// YAML
	yamlPath := filepath.Join(dir, "out.yaml")
	if err := Export(FormatYAML, yamlPath, "go-packages", records); err != nil {
		t.Fatalf("YAML export failed: %v", err)
	}
	rawYAML, _ := os.ReadFile(yamlPath)
	if !strings.Contains(string(rawYAML), "github.com/go-chi/chi") {
		t.Fatalf("YAML missing expected key: %s", rawYAML)
	}

	// Markdown
	mdPath := filepath.Join(dir, "out.md")
	if err := Export(FormatMarkdown, mdPath, "go-packages", records); err != nil {
		t.Fatalf("Markdown export failed: %v", err)
	}
	rawMD, _ := os.ReadFile(mdPath)
	if !strings.Contains(string(rawMD), `special\|chars`) || !strings.Contains(string(rawMD), "<br>") {
		t.Fatalf("Markdown escaping failed: %s", rawMD)
	}

	// HTML
	htmlPath := filepath.Join(dir, "out.html")
	if err := Export(FormatHTML, htmlPath, "go-packages", records); err != nil {
		t.Fatalf("HTML export failed: %v", err)
	}
	rawHTML, _ := os.ReadFile(htmlPath)
	if strings.Contains(string(rawHTML), "<script>") || !strings.Contains(string(rawHTML), "&lt;script&gt;") {
		t.Fatalf("HTML escaping failed: %s", rawHTML)
	}

	// SQLite
	dbPath := filepath.Join(dir, "out.db")
	if err := Export(FormatSQLite, dbPath, "go-packages", records); err != nil {
		t.Fatalf("SQLite export failed: %v", err)
	}
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM "go-packages"`).Scan(&count); err != nil {
		t.Fatalf("query sqlite: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 rows in sqlite, got %d", count)
	}
}
