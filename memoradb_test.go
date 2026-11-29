package memoradb_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mmycin/memoradb"
	"github.com/mmycin/memoradb/internal/crypto"
)

func testInitDB(t *testing.T, dir, user, pass string) *memoradb.DB {
	t.Helper()
	db, err := memoradb.Init(dir, user, pass, memoradb.WithKDFIterations(crypto.MinKDFIterations))
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	return db
}

func TestInitOpenAndCredentialRotation(t *testing.T) {
	dir := t.TempDir()
	if memoradb.Exists(dir) {
		t.Fatal("expected Exists to be false before Init")
	}

	if _, err := memoradb.Open(dir, "alice", "secret123"); !errors.Is(err, memoradb.ErrNotInitialized) {
		t.Fatalf("expected ErrNotInitialized, got %v", err)
	}

	db := testInitDB(t, dir, "alice", "secret123")
	if !memoradb.Exists(dir) {
		t.Fatal("expected Exists to be true after Init")
	}

	if _, err := memoradb.Init(dir, "alice", "secret123"); !errors.Is(err, memoradb.ErrAlreadyInitialized) {
		t.Fatalf("expected ErrAlreadyInitialized, got %v", err)
	}

	st, err := db.CreateStore("go-packages")
	if err != nil {
		t.Fatalf("CreateStore failed: %v", err)
	}
	if err := st.Set("github.com/go-chi/chi", "https://github.com/go-chi/chi"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	if err := db.ChangeUsername("alice2"); err != nil {
		t.Fatalf("ChangeUsername failed: %v", err)
	}
	if err := db.ChangePassword("wrongpass", "newsecret"); !errors.Is(err, memoradb.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials for wrong old password, got %v", err)
	}
	if err := db.ChangePassword("secret123", "newsecret456"); err != nil {
		t.Fatalf("ChangePassword failed: %v", err)
	}
	_ = db.Close()

	if _, err := memoradb.Open(dir, "alice2", "secret123"); !errors.Is(err, memoradb.ErrInvalidCredentials) {
		t.Fatalf("expected old password to be rejected, got %v", err)
	}
	if _, err := memoradb.Open(dir, "alice", "newsecret456"); !errors.Is(err, memoradb.ErrInvalidCredentials) {
		t.Fatalf("expected old username to be rejected, got %v", err)
	}

	db2, err := memoradb.Open(dir, "alice2", "newsecret456")
	if err != nil {
		t.Fatalf("Open with new credentials failed: %v", err)
	}
	defer db2.Close()

	st2, err := db2.OpenStore("go-packages")
	if err != nil {
		t.Fatalf("OpenStore failed: %v", err)
	}
	got, ok := st2.Get("github.com/go-chi/chi")
	if !ok || got != "https://github.com/go-chi/chi" {
		t.Fatalf("expected persisted value after password rotation, got %q (ok=%v)", got, ok)
	}
}

func TestEncryptionAtRestAndTamperDetection(t *testing.T) {
	dir := t.TempDir()
	db := testInitDB(t, dir, "alice", "secret123")

	st, err := db.CreateStore("secrets-store")
	if err != nil {
		t.Fatalf("CreateStore failed: %v", err)
	}
	secretKey := "my-super-secret-package"
	secretVal := "https://github.com/private/super-secret-repo"
	if err := st.Set(secretKey, secretVal); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	_ = db.Close()

	// Verify raw store files on disk do not expose store name, key, or value in plaintext.
	storesDir := filepath.Join(dir, "stores")
	files, err := os.ReadDir(storesDir)
	if err != nil || len(files) != 1 {
		t.Fatalf("expected 1 encrypted store file, got %d (err=%v)", len(files), err)
	}
	if strings.Contains(files[0].Name(), "secrets-store") {
		t.Fatalf("store filename leaked plaintext name: %s", files[0].Name())
	}

	storePath := filepath.Join(storesDir, files[0].Name())
	raw, err := os.ReadFile(storePath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if strings.Contains(string(raw), secretKey) || strings.Contains(string(raw), secretVal) || strings.Contains(string(raw), "secrets-store") {
		t.Fatal("plaintext leaked in encrypted store file")
	}

	// Flip a byte in ciphertext and verify OpenStore rejects tampered file.
	raw[len(raw)-1] ^= 0xFF
	if err := os.WriteFile(storePath, raw, 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	db2, err := memoradb.Open(dir, "alice", "secret123")
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db2.Close()

	if _, err := db2.OpenStore("secrets-store"); !errors.Is(err, memoradb.ErrCorruptData) {
		t.Fatalf("expected ErrCorruptData on tampered store file, got %v", err)
	}
}

func TestStoreCRUDPersistenceAndMemoryIsolation(t *testing.T) {
	dir := t.TempDir()
	db := testInitDB(t, dir, "alice", "secret123")

	// Memory store deduplication & isolation
	mem := db.MemoryStore()
	if err := mem.Set("tmp", "v1"); err != nil {
		t.Fatalf("mem.Set failed: %v", err)
	}
	if err := mem.Set("tmp", "v2"); err != nil {
		t.Fatalf("mem.Set overwrite failed: %v", err)
	}
	if mem.Count() != 1 {
		t.Fatalf("expected 1 entry in memory store, got %d", mem.Count())
	}

	// Persistent store CRUD
	st, err := db.OpenOrCreateStore("go-packages")
	if err != nil {
		t.Fatalf("OpenOrCreateStore failed: %v", err)
	}
	key := "  spaced key  "
	val := "  value with spaces\t\n"
	if err := st.Set(key, val); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	if got, ok := st.Get(key); !ok || got != val {
		t.Fatalf("whitespace preservation failed: got %q, ok=%v", got, ok)
	}

	if err := st.Update("missing", "x"); !errors.Is(err, memoradb.ErrKeyNotFound) {
		t.Fatalf("expected ErrKeyNotFound, got %v", err)
	}
	if err := st.Set("k1", "v1"); err != nil {
		t.Fatalf("Set k1 failed: %v", err)
	}
	if err := st.Set("k2", "v2"); err != nil {
		t.Fatalf("Set k2 failed: %v", err)
	}
	if err := st.RenameKey("k1", "k2"); !errors.Is(err, memoradb.ErrKeyExists) {
		t.Fatalf("expected ErrKeyExists on RenameKey conflict, got %v", err)
	}
	if err := st.RenameKey("k1", "k1-renamed"); err != nil {
		t.Fatalf("RenameKey failed: %v", err)
	}
	if st.Has("k1") {
		t.Fatal("old key k1 should not exist after RenameKey")
	}
	if got, ok := st.Get("k1-renamed"); !ok || got != "v1" {
		t.Fatalf("expected renamed key value v1, got %q", got)
	}

	matches := st.Search("RENAMED")
	if len(matches) != 1 || matches[0].Key != "k1-renamed" {
		t.Fatalf("unexpected search results: %+v", matches)
	}

	if err := db.RenameStore("go-packages", "packages-v2"); err != nil {
		t.Fatalf("RenameStore failed: %v", err)
	}
	stores, err := db.ListStores()
	if err != nil || len(stores) != 1 || stores[0] != "packages-v2" {
		t.Fatalf("unexpected stores after rename: %v (err=%v)", stores, err)
	}
	_ = db.Close()

	// Re-open and verify memory store is empty and persistent store survived.
	db2, err := memoradb.Open(dir, "alice", "secret123")
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db2.Close()

	if db2.MemoryStore().Count() != 0 {
		t.Fatal("expected memory store to be empty after reopen")
	}
	st2, err := db2.OpenStore("packages-v2")
	if err != nil {
		t.Fatalf("OpenStore packages-v2 failed: %v", err)
	}
	if got, ok := st2.Get("k1-renamed"); !ok || got != "v1" {
		t.Fatalf("expected k1-renamed=v1 after reopen, got %q", got)
	}
}

func TestSnapshotsAndRollbackRestore(t *testing.T) {
	dir := t.TempDir()
	db := testInitDB(t, dir, "alice", "secret123")
	defer db.Close()

	st, _ := db.CreateStore("repos")
	_ = st.Set("cobra", "https://github.com/spf13/cobra")

	snap, err := db.CreateSnapshot("v1")
	if err != nil {
		t.Fatalf("CreateSnapshot failed: %v", err)
	}
	if snap.StoreCount != 1 || snap.EntryCount != 1 {
		t.Fatalf("unexpected snapshot counts: %+v", snap)
	}

	// Mutate DB after snapshot
	_ = st.Set("chi", "https://github.com/go-chi/chi")
	_ = st.Purge("cobra")
	extra, _ := db.CreateStore("extra")
	_ = extra.Set("x", "y")

	if err := db.RollbackSnapshot("v1"); err != nil {
		t.Fatalf("RollbackSnapshot failed: %v", err)
	}

	stores, _ := db.ListStores()
	if len(stores) != 1 || stores[0] != "repos" {
		t.Fatalf("expected only 'repos' store after rollback, got %v", stores)
	}
	reposAfter, _ := db.OpenStore("repos")
	if val, ok := reposAfter.Get("cobra"); !ok || val != "https://github.com/spf13/cobra" {
		t.Fatalf("expected cobra after rollback, got %q", val)
	}
	if reposAfter.Has("chi") {
		t.Fatal("did not expect chi after rollback")
	}

	// Undo rollback via RestorePresent
	if err := db.RestorePresent(); err != nil {
		t.Fatalf("RestorePresent failed: %v", err)
	}
	storesAfterPresent, _ := db.ListStores()
	if len(storesAfterPresent) != 2 {
		t.Fatalf("expected 2 stores after RestorePresent, got %v", storesAfterPresent)
	}
	reposPresent, _ := db.OpenStore("repos")
	if !reposPresent.Has("chi") || reposPresent.Has("cobra") {
		t.Fatal("expected pre-rollback state to be restored")
	}

	if err := db.DeleteSnapshot("v1"); err != nil {
		t.Fatalf("DeleteSnapshot failed: %v", err)
	}
	snaps, _ := db.ListSnapshots()
	if len(snaps) != 0 {
		t.Fatalf("expected 0 snapshots, got %d", len(snaps))
	}
}

func TestTrashAndRecovery(t *testing.T) {
	dir := t.TempDir()
	db := testInitDB(t, dir, "alice", "secret123")
	defer db.Close()

	st, _ := db.CreateStore("repos")
	_ = st.Set("chi", "https://github.com/go-chi/chi")
	if err := st.Delete("chi"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	items, err := db.ListTrashByStore("repos")
	if err != nil || len(items) != 1 {
		t.Fatalf("expected 1 trash item, got %d (err=%v)", len(items), err)
	}

	// Set conflicting key and test overwrite=false vs overwrite=true
	_ = st.Set("chi", "new-url")
	if err := db.RestoreTrash(items[0].ID, false); !errors.Is(err, memoradb.ErrKeyExists) {
		t.Fatalf("expected ErrKeyExists on restore without overwrite, got %v", err)
	}
	if err := db.RestoreTrash(items[0].ID, true); err != nil {
		t.Fatalf("RestoreTrash with overwrite failed: %v", err)
	}
	if got, _ := st.Get("chi"); got != "https://github.com/go-chi/chi" {
		t.Fatalf("expected restored value, got %q", got)
	}

	// Drop entire store -> Trash -> Restore
	if err := db.DropStore("repos"); err != nil {
		t.Fatalf("DropStore failed: %v", err)
	}
	items, _ = db.ListTrash()
	if len(items) != 1 || items[0].Kind != memoradb.TrashKindStore {
		t.Fatalf("expected 1 store trash item, got %+v", items)
	}
	if err := db.RestoreTrash(items[0].ID, false); err != nil {
		t.Fatalf("RestoreTrash store failed: %v", err)
	}
	restoredStore, err := db.OpenStore("repos")
	if err != nil {
		t.Fatalf("OpenStore after store restore failed: %v", err)
	}
	if got, _ := restoredStore.Get("chi"); got != "https://github.com/go-chi/chi" {
		t.Fatalf("expected chi in restored store, got %q", got)
	}

	_ = restoredStore.Delete("chi")
	removed, err := db.PurgeTrashOlderThan(time.Now().Add(time.Minute))
	if err != nil || removed != 1 {
		t.Fatalf("expected PurgeTrashOlderThan to remove 1 item, removed=%d err=%v", removed, err)
	}
}

func TestConcurrentStoreAccess(t *testing.T) {
	dir := t.TempDir()
	db := testInitDB(t, dir, "alice", "secret123")
	defer db.Close()

	st, err := db.CreateStore("concurrent")
	if err != nil {
		t.Fatalf("CreateStore failed: %v", err)
	}

	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				k := fmt.Sprintf("w%d-k%d", worker, i)
				v := fmt.Sprintf("https://github.com/example/pkg-%d-%d", worker, i)
				if err := st.Set(k, v); err != nil {
					t.Errorf("Set failed: %v", err)
					return
				}
				if got, ok := st.Get(k); !ok || got != v {
					t.Errorf("Get mismatch: got %q, want %q", got, v)
					return
				}
				_ = st.Search("example")
			}
		}(g)
	}
	wg.Wait()

	if st.Count() != 80 {
		t.Fatalf("expected 80 entries, got %d", st.Count())
	}
}
