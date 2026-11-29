package shell

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mmycin/memoradb"
	"github.com/mmycin/memoradb/internal/crypto"
)

func openTestDB(t *testing.T) *memoradb.DB {
	t.Helper()
	db, err := memoradb.Init(t.TempDir(), "alice", "secret123", memoradb.WithKDFIterations(crypto.MinKDFIterations))
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestTokenizeAndParseKVArgs(t *testing.T) {
	tokens, err := Tokenize(`SET "github.com/go-chi/chi" = "https://github.com/go-chi/chi";`)
	if err != nil {
		t.Fatalf("Tokenize failed: %v", err)
	}
	if len(tokens) != 4 || tokens[0] != "SET" || tokens[1] != "github.com/go-chi/chi" || tokens[2] != "=" || tokens[3] != "https://github.com/go-chi/chi" {
		t.Fatalf("unexpected tokens: %#v", tokens)
	}

	k, v, err := ParseKVArgs(tokens[1:])
	if err != nil || k != "github.com/go-chi/chi" || v != "https://github.com/go-chi/chi" {
		t.Fatalf("ParseKVArgs failed: k=%q v=%q err=%v", k, v, err)
	}

	k2, v2, err := ParseKVArgs([]string{"greeting", "hello", "world"})
	if err != nil || k2 != "greeting" || v2 != "hello world" {
		t.Fatalf("ParseKVArgs without '=' failed: k=%q v=%q err=%v", k2, v2, err)
	}
}

func TestSessionCommandsAndLua(t *testing.T) {
	db := openTestDB(t)
	var out, errOut bytes.Buffer
	sess := NewSession(db, strings.NewReader(""), &out, &errOut)
	defer sess.Close()

	run := func(cmd string) {
		t.Helper()
		exit, err := sess.Exec(cmd)
		if err != nil {
			t.Fatalf("cmd %q failed: %v", cmd, err)
		}
		if exit {
			t.Fatalf("unexpected exit on %q", cmd)
		}
	}

	run("PING")
	if !strings.Contains(out.String(), "PONG") {
		t.Fatalf("expected PONG, got %q", out.String())
	}

	run("CREATE STORE go-packages")
	run("USE go-packages")
	run(`SET github.com/spf13/cobra = "https://github.com/spf13/cobra"`)

	out.Reset()
	run("GET github.com/spf13/cobra")
	if strings.TrimSpace(out.String()) != "https://github.com/spf13/cobra" {
		t.Fatalf("unexpected GET output: %q", out.String())
	}

	run("SNAPSHOT CREATE before-delete")
	run("DELETE github.com/spf13/cobra")

	out.Reset()
	run("TRASH LIST")
	if !strings.Contains(out.String(), "github.com/spf13/cobra") {
		t.Fatalf("expected deleted key in trash list, got %q", out.String())
	}

	run("SNAPSHOT ROLLBACK before-delete")
	out.Reset()
	run("GET github.com/spf13/cobra")
	if strings.TrimSpace(out.String()) != "https://github.com/spf13/cobra" {
		t.Fatalf("expected restored key after rollback, got %q", out.String())
	}

	exportPath := filepath.Join(t.TempDir(), "pkgs.json")
	run(`EXPORT json "` + exportPath + `"`)

	// Lua mode verification
	if err := sess.ExecLua(`
		local ok, err = set("github.com/yuin/gopher-lua", "https://github.com/yuin/gopher-lua")
		assert(ok, err)
		local val = get("github.com/yuin/gopher-lua")
		assert(val == "https://github.com/yuin/gopher-lua", "unexpected value: " .. tostring(val))
		local all = list_all()
		assert(all["github.com/spf13/cobra"] ~= nil)
	`); err != nil {
		t.Fatalf("ExecLua failed: %v", err)
	}
}
