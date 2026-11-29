package export

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	"gopkg.in/yaml.v2"
)

// Format identifies a supported export file format.
type Format string

const (
	FormatJSON     Format = "json"
	FormatCSV      Format = "csv"
	FormatYAML     Format = "yaml"
	FormatMarkdown Format = "markdown"
	FormatHTML     Format = "html"
	FormatSQLite   Format = "sqlite"
)

// Record represents a single key-value entry to export.
type Record struct {
	Key   string `json:"key" yaml:"key"`
	Value string `json:"value" yaml:"value"`
}

// ParseFormat normalizes a format name into a Format.
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "json":
		return FormatJSON, nil
	case "csv":
		return FormatCSV, nil
	case "yaml", "yml":
		return FormatYAML, nil
	case "markdown", "md":
		return FormatMarkdown, nil
	case "html", "htm":
		return FormatHTML, nil
	case "sqlite", "sqlite3", "db":
		return FormatSQLite, nil
	default:
		return "", fmt.Errorf("unsupported export format %q (supported: json, csv, yaml, markdown, html, sqlite)", s)
	}
}

// DefaultExtension returns the default file extension for a Format.
func DefaultExtension(f Format) string {
	switch f {
	case FormatJSON:
		return ".json"
	case FormatCSV:
		return ".csv"
	case FormatYAML:
		return ".yaml"
	case FormatMarkdown:
		return ".md"
	case FormatHTML:
		return ".html"
	case FormatSQLite:
		return ".db"
	default:
		return ".txt"
	}
}

// Export writes records to outputPath in the requested format.
func Export(format Format, outputPath, storeName string, records []Record) error {
	if strings.TrimSpace(outputPath) == "" {
		return fmt.Errorf("output path cannot be empty")
	}
	if dir := filepath.Dir(outputPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create export directory: %w", err)
		}
	}

	switch format {
	case FormatJSON:
		return exportJSON(outputPath, records)
	case FormatCSV:
		return exportCSV(outputPath, records)
	case FormatYAML:
		return exportYAML(outputPath, records)
	case FormatMarkdown:
		return exportMarkdown(outputPath, records)
	case FormatHTML:
		return exportHTML(outputPath, storeName, records)
	case FormatSQLite:
		return exportSQLite(outputPath, storeName, records)
	default:
		return fmt.Errorf("unsupported export format %q", format)
	}
}

func exportJSON(filename string, records []Record) error {
	if records == nil {
		records = []Record{}
	}
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, append(data, '\n'), 0o600)
}

func exportCSV(filename string, records []Record) error {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	if err := writer.Write([]string{"ID", "Key", "Value"}); err != nil {
		return err
	}
	for i, r := range records {
		if err := writer.Write([]string{fmt.Sprintf("%d", i+1), r.Key, r.Value}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func exportYAML(filename string, records []Record) error {
	if records == nil {
		records = []Record{}
	}
	out, err := yaml.Marshal(records)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, out, 0o600)
}

func escapeMarkdownCell(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\r\n", "<br>")
	s = strings.ReplaceAll(s, "\n", "<br>")
	return s
}

func exportMarkdown(filename string, records []Record) error {
	var b strings.Builder
	b.WriteString("| Key | Value |\n| --- | --- |\n")
	for _, r := range records {
		fmt.Fprintf(&b, "| %s | %s |\n", escapeMarkdownCell(r.Key), escapeMarkdownCell(r.Value))
	}
	return os.WriteFile(filename, []byte(b.String()), 0o600)
}

func exportHTML(filename, storeName string, records []Record) error {
	title := "MemoraDB Data"
	if storeName != "" {
		title = "MemoraDB - " + storeName
	}

	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<meta charset=\"utf-8\">\n<title>")
	b.WriteString(html.EscapeString(title))
	b.WriteString("</title>\n</head>\n<body>\n<table border=\"1\">\n<thead><tr><th>Key</th><th>Value</th></tr></thead>\n<tbody>\n")
	for _, r := range records {
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td></tr>\n", html.EscapeString(r.Key), html.EscapeString(r.Value))
	}
	b.WriteString("</tbody>\n</table>\n</body>\n</html>\n")
	return os.WriteFile(filename, []byte(b.String()), 0o600)
}

func exportSQLite(dbFile, storeName string, records []Record) error {
	tableName := strings.TrimSpace(storeName)
	if tableName == "" || tableName == ":memory:" {
		tableName = "data"
	}
	quotedTable := `"` + strings.ReplaceAll(tableName, `"`, `""`) + `"`

	db, err := sql.Open("sqlite3", dbFile)
	if err != nil {
		return err
	}
	defer db.Close()

	createSQL := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		key TEXT NOT NULL UNIQUE,
		value TEXT NOT NULL
	);`, quotedTable)
	if _, err := db.Exec(createSQL); err != nil {
		return fmt.Errorf("create table: %w", err)
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	insertSQL := fmt.Sprintf(`INSERT OR REPLACE INTO %s (key, value) VALUES (?, ?)`, quotedTable)
	stmt, err := tx.Prepare(insertSQL)
	if err != nil {
		return fmt.Errorf("prepare insert: %w", err)
	}
	defer stmt.Close()

	for _, r := range records {
		if _, err := stmt.Exec(r.Key, r.Value); err != nil {
			return fmt.Errorf("insert row: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}
