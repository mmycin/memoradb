# MemoraDB

**A serverless, AES-256-GCM encrypted key-value database for Go and the command line.**

MemoraDB stores all keys, values, store metadata, snapshots, and trash encrypted at rest using envelope encryption (`PBKDF2-HMAC-SHA256` + `AES-256-GCM`), without requiring any background server or daemon. Use it directly as an **embeddable Go library** or via the **CLI & interactive shell** (with Lua scripting).

---

## Features

- **Serverless & Zero-Daemon**: Opens directly from a local directory (`~/.memoradb` or custom path).
- **Authenticated Envelope Encryption**:
  - Username + password authentication (`PBKDF2-HMAC-SHA256`, 600,000 iterations) wraps a random 256-bit Data Encryption Key (DEK).
  - Every store, snapshot, and trash file is encrypted with `AES-256-GCM` and purpose-bound AAD (`MDB1:<purpose>`).
  - Store filenames are deterministic HMAC-SHA256 digests so store names are never leaked on disk.
  - Password rotation re-wraps the DEK without re-encrypting every store.
- **Embeddable Go Library**: Clean, thread-safe API (`memoradb.Init`, `memoradb.Open`, `db.OpenOrCreateStore`, `st.Set`, `st.Get`, `st.Search`, `db.CreateSnapshot`, `db.RestoreTrash`, etc.).
- **One-Shot CLI & Interactive Shell**:
  - Direct subcommands (`memoradb set`, `memoradb get`, `memoradb search`, `memoradb export`, etc.).
  - Interactive REPL with tab completion, command suggestions, JSON pretty-printing/table rendering (`GET key::table`), and **Lua scripting mode** (`MODE SCRIPT`).
- **Snapshots & Rollback**: Point-in-time encrypted snapshots with `RollbackSnapshot` and `RestorePresent` undo checkpoints.
- **Soft-Delete Trash & Recovery**: Deleted keys and dropped stores go to encrypted Trash and can be restored or purged.
- **6 Export Formats**: `json`, `csv`, `yaml`, `markdown`, `html`, and `sqlite`.

---

## Installation

```bash
go get github.com/mmycin/memoradb
```

Or build the CLI binary from source:

```bash
go build -o bin/memoradb ./cmd/memoradb
# or with mage:
mage build
```

---

## Go Library Usage

```go
package main

import (
	"fmt"
	"log"

	"github.com/mmycin/memoradb"
)

func main() {
	// Open existing vault or initialize a new encrypted one
	db, err := memoradb.Open("./my-vault", "mycin", "strong-passphrase", memoradb.WithCreate(true))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Open or create a store for Go package GitHub URLs
	pkgs, err := db.OpenOrCreateStore("go-packages")
	if err != nil {
		log.Fatal(err)
	}

	_ = pkgs.Set("github.com/spf13/cobra", "https://github.com/spf13/cobra")
	_ = pkgs.Set("github.com/yuin/gopher-lua", "https://github.com/yuin/gopher-lua")

	if url, ok := pkgs.Get("github.com/spf13/cobra"); ok {
		fmt.Println("Cobra URL:", url)
	}

	// Search keys and values
	for _, entry := range pkgs.Search("lua") {
		fmt.Printf("%s -> %s\n", entry.Key, entry.Value)
	}

	// Create an encrypted snapshot
	_, _ = db.CreateSnapshot("before-cleanup")
}
```

---

## CLI Usage

```bash
# Initialize a new encrypted database (defaults to ~/.memoradb)
memoradb init --dir ./vault --user mycin --password secret

# Create a store and store Go package GitHub URLs
memoradb --dir ./vault --user mycin --password secret store create go-packages
memoradb --dir ./vault --user mycin --password secret set go-packages cobra https://github.com/spf13/cobra
memoradb --dir ./vault --user mycin --password secret get go-packages cobra
memoradb --dir ./vault --user mycin --password secret search go-packages cobra

# Snapshots & Trash
memoradb --dir ./vault --user mycin --password secret snapshot create v1
memoradb --dir ./vault --user mycin --password secret delete go-packages cobra
memoradb --dir ./vault --user mycin --password secret trash list
memoradb --dir ./vault --user mycin --password secret snapshot rollback v1

# Export
memoradb --dir ./vault --user mycin --password secret export go-packages json packages.json

# Launch interactive shell (supports MEMORADB_DIR, MEMORADB_USER, MEMORADB_PASSWORD env vars)
memoradb --dir ./vault
```

---

## Architecture

```
MemoraDB/
├── memoradb.go, store.go, snapshot.go, trash.go, errors.go   # Public Go library (package memoradb)
├── cmd/memoradb/main.go                                      # CLI entrypoint
└── internal/
    ├── crypto/                                               # PBKDF2-HMAC-SHA256, AES-256-GCM, atomic writes
    ├── export/                                               # JSON, CSV, YAML, Markdown, HTML, SQLite exporters
    ├── table/                                                # Terminal table & JSON formatter
    ├── shell/                                                # Interactive REPL, tokenizer, Lua scripting
    └── cli/                                                  # Cobra CLI commands
```

---

## Testing

```bash
go test -race -v ./...
```

---

## License

MIT License — see [LICENSE](LICENSE).
