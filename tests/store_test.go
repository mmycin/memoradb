package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mmycin/memoradb/store"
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
