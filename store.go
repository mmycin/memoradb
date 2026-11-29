package memoradb

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mmycin/memoradb/internal/crypto"
	"github.com/mmycin/memoradb/internal/export"
)

// MemoryStoreName is the reserved name for the transient in-memory store.
const MemoryStoreName = ":memory:"

const (
	maxKeyBytes    = 1024
	maxValueBytes  = 10 * 1024 * 1024 // 10 MiB
	purposeStore   = "store"
)

// ExportFormat aliases internal/export.Format for the public API.
type ExportFormat = export.Format

const (
	ExportJSON     ExportFormat = export.FormatJSON
	ExportCSV      ExportFormat = export.FormatCSV
	ExportYAML     ExportFormat = export.FormatYAML
	ExportMarkdown ExportFormat = export.FormatMarkdown
	ExportHTML     ExportFormat = export.FormatHTML
	ExportSQLite   ExportFormat = export.FormatSQLite
)

// Entry represents a single key-value record in a Store.
type Entry struct {
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type storePayload struct {
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Entries   []Entry   `json:"entries"`
}

// Store is a thread-safe encrypted key-value namespace.
type Store struct {
	db        *DB
	name      string
	isMemory  bool
	createdAt time.Time
	updatedAt time.Time
	entries   map[string]Entry
	mu        sync.RWMutex
}

func newMemoryStore(db *DB) *Store {
	now := time.Now().UTC()
	return &Store{
		db:        db,
		name:      MemoryStoreName,
		isMemory:  true,
		createdAt: now,
		updatedAt: now,
		entries:   make(map[string]Entry),
	}
}

func storeFromPayload(db *DB, p storePayload) *Store {
	entries := make(map[string]Entry, len(p.Entries))
	for _, e := range p.Entries {
		entries[e.Key] = e
	}
	return &Store{
		db:        db,
		name:      p.Name,
		createdAt: p.CreatedAt,
		updatedAt: p.UpdatedAt,
		entries:   entries,
	}
}

func (s *Store) toPayloadLocked() storePayload {
	return storePayload{
		Name:      s.name,
		CreatedAt: s.createdAt,
		UpdatedAt: s.updatedAt,
		Entries:   s.allLocked(),
	}
}

// Name returns the store's name.
func (s *Store) Name() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.name
}

// IsMemory reports whether this is the transient ":memory:" store.
func (s *Store) IsMemory() bool {
	return s.isMemory
}

// Count returns the number of entries in the store.
func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.entries)
}

// Has reports whether key exists in the store.
func (s *Store) Has(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.entries[key]
	return ok
}

// Get retrieves the value for key.
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.entries[key]
	return e.Value, ok
}

// GetEntry retrieves the full Entry (including timestamps) for key.
func (s *Store) GetEntry(key string) (Entry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.entries[key]
	return e, ok
}

// Set inserts or updates key with value, preserving whitespace.
func (s *Store) Set(key, value string) error {
	if err := validateKV(key, value); err != nil {
		return err
	}

	if !s.isMemory {
		s.db.mu.RLock()
		defer s.db.mu.RUnlock()
		if s.db.closed {
			return ErrDBClosed
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	createdAt := now
	if existing, ok := s.entries[key]; ok {
		createdAt = existing.CreatedAt
	}
	s.entries[key] = Entry{
		Key:       key,
		Value:     value,
		CreatedAt: createdAt,
		UpdatedAt: now,
	}
	s.updatedAt = now

	if s.isMemory {
		return nil
	}
	return s.db.saveStorePayloadLocked(s.toPayloadLocked())
}

// Update updates an existing key's value, returning ErrKeyNotFound if key does not exist.
func (s *Store) Update(key, value string) error {
	if err := validateKV(key, value); err != nil {
		return err
	}

	if !s.isMemory {
		s.db.mu.RLock()
		defer s.db.mu.RUnlock()
		if s.db.closed {
			return ErrDBClosed
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.entries[key]
	if !ok {
		return fmt.Errorf("%w: %s", ErrKeyNotFound, key)
	}

	now := time.Now().UTC()
	s.entries[key] = Entry{
		Key:       key,
		Value:     value,
		CreatedAt: existing.CreatedAt,
		UpdatedAt: now,
	}
	s.updatedAt = now

	if s.isMemory {
		return nil
	}
	return s.db.saveStorePayloadLocked(s.toPayloadLocked())
}

// RenameKey renames oldKey to newKey.
func (s *Store) RenameKey(oldKey, newKey string) error {
	if err := validateKey(oldKey); err != nil {
		return err
	}
	if err := validateKey(newKey); err != nil {
		return err
	}
	if oldKey == newKey {
		return nil
	}

	if !s.isMemory {
		s.db.mu.RLock()
		defer s.db.mu.RUnlock()
		if s.db.closed {
			return ErrDBClosed
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.entries[newKey]; exists {
		return fmt.Errorf("%w: %s", ErrKeyExists, newKey)
	}
	entry, ok := s.entries[oldKey]
	if !ok {
		return fmt.Errorf("%w: %s", ErrKeyNotFound, oldKey)
	}

	now := time.Now().UTC()
	entry.Key = newKey
	entry.UpdatedAt = now
	delete(s.entries, oldKey)
	s.entries[newKey] = entry
	s.updatedAt = now

	if s.isMemory {
		return nil
	}
	return s.db.saveStorePayloadLocked(s.toPayloadLocked())
}

// Delete soft-deletes key from the store (and records it in Trash for persistent stores).
func (s *Store) Delete(key string) error {
	return s.removeKey(key, true)
}

// Purge permanently deletes key from the store without recording it in Trash.
func (s *Store) Purge(key string) error {
	return s.removeKey(key, false)
}

func (s *Store) removeKey(key string, moveToTrash bool) error {
	if !s.isMemory {
		s.db.mu.RLock()
		defer s.db.mu.RUnlock()
		if s.db.closed {
			return ErrDBClosed
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.entries[key]
	if !ok {
		return fmt.Errorf("%w: %s", ErrKeyNotFound, key)
	}

	delete(s.entries, key)
	s.updatedAt = time.Now().UTC()

	if s.isMemory {
		return nil
	}

	if moveToTrash {
		if err := s.db.recordTrashLocked(TrashItem{
			Kind:      TrashKindRecord,
			StoreName: s.name,
			Key:       entry.Key,
			Value:     entry.Value,
			DeletedAt: time.Now().UTC(),
		}); err != nil {
			// Restore in-memory state if recording trash failed before disk save.
			s.entries[key] = entry
			return err
		}
	}

	return s.db.saveStorePayloadLocked(s.toPayloadLocked())
}

// Keys returns all keys in sorted order.
func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.entries))
	for k := range s.entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// All returns all entries sorted by Key.
func (s *Store) All() []Entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.allLocked()
}

func (s *Store) allLocked() []Entry {
	out := make([]Entry, 0, len(s.entries))
	for _, e := range s.entries {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Key < out[j].Key
	})
	return out
}

// Search returns all entries whose Key or Value contains query (case-insensitive), sorted by Key.
func (s *Store) Search(query string) []Entry {
	q := strings.ToLower(query)
	s.mu.RLock()
	defer s.mu.RUnlock()

	var matches []Entry
	for _, e := range s.entries {
		if q == "" || strings.Contains(strings.ToLower(e.Key), q) || strings.Contains(strings.ToLower(e.Value), q) {
			matches = append(matches, e)
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Key < matches[j].Key
	})
	return matches
}

// Export writes all entries in the store to outputPath in the given ExportFormat.
func (s *Store) Export(format ExportFormat, outputPath string) error {
	entries := s.All()
	records := make([]export.Record, len(entries))
	for i, e := range entries {
		records[i] = export.Record{Key: e.Key, Value: e.Value}
	}
	return export.Export(format, outputPath, s.Name(), records)
}

func encryptStorePayload(dek []byte, payload storePayload) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal store payload: %w", err)
	}
	return crypto.Encrypt(dek, raw, purposeStore)
}

func decryptStorePayload(dek, data []byte) (storePayload, error) {
	raw, err := crypto.Decrypt(dek, data, purposeStore)
	if err != nil {
		return storePayload{}, fmt.Errorf("%w: %v", ErrCorruptData, err)
	}
	var payload storePayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return storePayload{}, fmt.Errorf("%w: invalid store json: %v", ErrCorruptData, err)
	}
	return payload, nil
}

func validateKey(key string) error {
	if len(key) == 0 || len(key) > maxKeyBytes {
		return fmt.Errorf("%w: key must be between 1 and %d bytes", ErrInvalidInput, maxKeyBytes)
	}
	return nil
}

func validateKV(key, value string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	if len(value) > maxValueBytes {
		return fmt.Errorf("%w: value exceeds maximum size of %d bytes", ErrInvalidInput, maxValueBytes)
	}
	return nil
}
