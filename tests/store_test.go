package tests

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mmycin/memoradb/engine/store"
)

func testDBPath() string {
	return filepath.Join(os.TempDir(), "memora_test.db")
}

func cleanupTestDB(t *testing.T, path string) {
	t.Helper()
	err := os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("failed to remove test DB file: %v", err)
	}
}

func TestStore_SetGet(t *testing.T) {
	path := testDBPath()
	cleanupTestDB(t, path)
	defer cleanupTestDB(t, path)

	s, err := store.NewStore(path)
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	key := "my key"
	value := "some value"
	if err := s.Set(key, value); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, ok := s.Get(key)
	if !ok {
		t.Fatalf("Expected key to exist")
	}
	if got != value {
		t.Errorf("Expected %q, got %q", value, got)
	}
}

func TestStore_Persistence(t *testing.T) {
	path := testDBPath()
	cleanupTestDB(t, path)
	defer cleanupTestDB(t, path)

	// First instance: write data
	s1, err := store.NewStore(path)
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}
	if err := s1.Set("hello", "world"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Second instance: reload and check data
	s2, err := store.NewStore(path)
	if err != nil {
		t.Fatalf("Failed to reload store: %v", err)
	}
	val, ok := s2.Get("hello")
	if !ok {
		t.Fatal("Expected key after reload")
	}
	if val != "world" {
		t.Errorf("Expected value to be 'world', got %q", val)
	}
}

func TestStore_GetMissingKey(t *testing.T) {
	path := testDBPath()
	cleanupTestDB(t, path)
	defer cleanupTestDB(t, path)

	s, err := store.NewStore(path)
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}
	_, ok := s.Get("does_not_exist")
	if ok {
		t.Fatal("Expected missing key to return false")
	}
}

func TestStore_WhitespacePreservation(t *testing.T) {
	path := testDBPath()
	cleanupTestDB(t, path)
	defer cleanupTestDB(t, path)

	s, err := store.NewStore(path)
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	key := "   spaced key  "
	value := "  value with spaces\t\n"
	if err := s.Set(key, value); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, ok := s.Get(key)
	if !ok {
		t.Fatal("Expected key to be found")
	}
	if got != value {
		t.Errorf("Expected value %q, got %q", value, got)
	}
}

func TestStore_All(t *testing.T) {
	path := testDBPath()
	cleanupTestDB(t, path)
	defer cleanupTestDB(t, path)

	s, err := store.NewStore(path)
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	data := map[string]string{
		"a": "alpha",
		"b": "beta",
		"c": "gamma",
	}
	for k, v := range data {
		if err := s.Set(k, v); err != nil {
			t.Fatalf("Set failed: %v", err)
		}
	}

	entries := s.All()
	if len(entries) != len(data) {
		t.Fatalf("Expected %d entries, got %d", len(data), len(entries))
	}

	for _, entry := range entries {
		want, ok := data[entry.Key]
		if !ok {
			t.Errorf("Unexpected key: %s", entry.Key)
		}
		if entry.Value != want {
			t.Errorf("Expected value %q for key %q, got %q", want, entry.Key, entry.Value)
		}
	}
}

func TestStore_Delete(t *testing.T) {
	path := testDBPath()
	cleanupTestDB(t, path)
	defer cleanupTestDB(t, path)

	s, err := store.NewStore(path)
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	if err := s.Set("temp", "delete me"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	if err := s.Delete("temp"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	if _, ok := s.Get("temp"); ok {
		t.Fatal("Expected key to be deleted")
	}
}

func TestStore_UpdateKey(t *testing.T) {
	path := testDBPath()
	cleanupTestDB(t, path)
	defer cleanupTestDB(t, path)

	s, err := store.NewStore(path)
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	if err := s.Set("old", "value"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	if err := s.UpdateKey("old", "new"); err != nil {
		t.Fatalf("UpdateKey failed: %v", err)
	}

	if _, ok := s.Get("old"); ok {
		t.Fatal("Old key should not exist")
	}

	val, ok := s.Get("new")
	if !ok || val != "value" {
		t.Fatalf("New key not found or incorrect value: got %q", val)
	}
}

func TestStore_UpdateKeyConflict(t *testing.T) {
	path := testDBPath()
	cleanupTestDB(t, path)
	defer cleanupTestDB(t, path)

	s, err := store.NewStore(path)
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	s.Set("k1", "v1")
	s.Set("k2", "v2")

	err = s.UpdateKey("k1", "k2")
	if err == nil {
		t.Fatal("Expected conflict error on key update")
	}
}
