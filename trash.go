package memoradb

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/mmycin/memoradb/internal/crypto"
)

const purposeTrash = "trash"

// TrashKind identifies whether a trashed item is a single record or an entire store.
type TrashKind string

const (
	TrashKindRecord TrashKind = "record"
	TrashKindStore  TrashKind = "store"
)

// TrashItem represents a soft-deleted key or store stored encrypted in Trash.
type TrashItem struct {
	ID        string    `json:"id"`
	Kind      TrashKind `json:"kind"`
	StoreName string    `json:"store_name"`
	Key       string    `json:"key,omitempty"`
	Value     string    `json:"value,omitempty"`
	Entries   []Entry   `json:"entries,omitempty"`
	DeletedAt time.Time `json:"deleted_at"`
}

func (db *DB) trashPath() string {
	return filepath.Join(db.dir, trashFileName)
}

func (db *DB) recordTrashLocked(item TrashItem) error {
	db.trashMu.Lock()
	defer db.trashMu.Unlock()

	items, err := db.readTrashLocked()
	if err != nil {
		return err
	}
	if item.ID == "" {
		idBytes, err := crypto.GenerateRandomBytes(6)
		if err != nil {
			return err
		}
		item.ID = hex.EncodeToString(idBytes)
	}
	items = append(items, item)
	return db.writeTrashLocked(items)
}

func (db *DB) readTrashLocked() ([]TrashItem, error) {
	enc, err := os.ReadFile(db.trashPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read trash: %w", err)
	}
	raw, err := crypto.Decrypt(db.dek, enc, purposeTrash)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCorruptData, err)
	}
	var items []TrashItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("%w: invalid trash json: %v", ErrCorruptData, err)
	}
	return items, nil
}

func (db *DB) writeTrashLocked(items []TrashItem) error {
	if items == nil {
		items = []TrashItem{}
	}
	raw, err := json.Marshal(items)
	if err != nil {
		return fmt.Errorf("marshal trash: %w", err)
	}
	enc, err := crypto.Encrypt(db.dek, raw, purposeTrash)
	if err != nil {
		return err
	}
	return crypto.WriteFileAtomic(db.trashPath(), enc, 0o600)
}

// ListTrash returns all items in Trash sorted newest-first.
func (db *DB) ListTrash() ([]TrashItem, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	if db.closed {
		return nil, ErrDBClosed
	}

	db.trashMu.Lock()
	items, err := db.readTrashLocked()
	db.trashMu.Unlock()
	if err != nil {
		return nil, err
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].DeletedAt.After(items[j].DeletedAt)
	})
	return items, nil
}

// ListTrashByStore returns all Trash items associated with storeName, sorted newest-first.
func (db *DB) ListTrashByStore(storeName string) ([]TrashItem, error) {
	all, err := db.ListTrash()
	if err != nil {
		return nil, err
	}
	var filtered []TrashItem
	for _, item := range all {
		if item.StoreName == storeName {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}

// RestoreTrash restores a deleted record or store from Trash by ID.
// If overwrite is false, ErrKeyExists or ErrStoreExists is returned on conflict.
func (db *DB) RestoreTrash(id string, overwrite bool) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return ErrDBClosed
	}

	db.trashMu.Lock()
	items, err := db.readTrashLocked()
	db.trashMu.Unlock()
	if err != nil {
		return err
	}

	idx := -1
	for i, item := range items {
		if item.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return fmt.Errorf("%w: %s", ErrTrashItemNotFound, id)
	}

	item := items[idx]
	switch item.Kind {
	case TrashKindRecord:
		st, err := db.openOrCreateStoreLocked(item.StoreName)
		if err != nil {
			return err
		}
		st.mu.Lock()
		if _, exists := st.entries[item.Key]; exists && !overwrite {
			st.mu.Unlock()
			return fmt.Errorf("%w: %s", ErrKeyExists, item.Key)
		}
		now := time.Now().UTC()
		st.entries[item.Key] = Entry{
			Key:       item.Key,
			Value:     item.Value,
			CreatedAt: now,
			UpdatedAt: now,
		}
		st.updatedAt = now
		payload := st.toPayloadLocked()
		st.mu.Unlock()

		if err := db.saveStorePayloadLocked(payload); err != nil {
			return err
		}

	case TrashKindStore:
		path := db.storePathLocked(item.StoreName)
		_, statErr := os.Stat(path)
		if statErr == nil && !overwrite {
			return fmt.Errorf("%w: %s", ErrStoreExists, item.StoreName)
		} else if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
			return statErr
		}

		now := time.Now().UTC()
		entries := make(map[string]Entry, len(item.Entries))
		for _, e := range item.Entries {
			entries[e.Key] = e
		}
		st := &Store{
			db:        db,
			name:      item.StoreName,
			createdAt: now,
			updatedAt: now,
			entries:   entries,
		}
		if err := db.saveStorePayloadLocked(st.toPayloadLocked()); err != nil {
			return err
		}
		db.stores[item.StoreName] = st

	default:
		return fmt.Errorf("%w: unknown trash kind %q", ErrCorruptData, item.Kind)
	}

	updated := append(items[:idx], items[idx+1:]...)
	db.trashMu.Lock()
	defer db.trashMu.Unlock()
	return db.writeTrashLocked(updated)
}

func (db *DB) openOrCreateStoreLocked(name string) (*Store, error) {
	if err := validateStoreName(name); err != nil {
		return nil, err
	}
	st, err := db.openStoreLocked(name)
	if err == nil {
		return st, nil
	}
	if !errors.Is(err, ErrStoreNotFound) {
		return nil, err
	}
	now := time.Now().UTC()
	st = &Store{
		db:        db,
		name:      name,
		createdAt: now,
		updatedAt: now,
		entries:   make(map[string]Entry),
	}
	if err := db.saveStorePayloadLocked(st.toPayloadLocked()); err != nil {
		return nil, err
	}
	db.stores[name] = st
	return st, nil
}

// DeleteTrash permanently removes a single item from Trash.
func (db *DB) DeleteTrash(id string) error {
	db.mu.RLock()
	defer db.mu.RUnlock()
	if db.closed {
		return ErrDBClosed
	}

	db.trashMu.Lock()
	defer db.trashMu.Unlock()

	items, err := db.readTrashLocked()
	if err != nil {
		return err
	}

	idx := -1
	for i, item := range items {
		if item.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return fmt.Errorf("%w: %s", ErrTrashItemNotFound, id)
	}
	updated := append(items[:idx], items[idx+1:]...)
	return db.writeTrashLocked(updated)
}

// PurgeTrashOlderThan permanently deletes Trash items deleted before cutoff and returns the count removed.
func (db *DB) PurgeTrashOlderThan(cutoff time.Time) (int, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	if db.closed {
		return 0, ErrDBClosed
	}

	db.trashMu.Lock()
	defer db.trashMu.Unlock()

	items, err := db.readTrashLocked()
	if err != nil {
		return 0, err
	}

	kept := make([]TrashItem, 0, len(items))
	removed := 0
	for _, item := range items {
		if item.DeletedAt.Before(cutoff) {
			removed++
		} else {
			kept = append(kept, item)
		}
	}
	if removed == 0 {
		return 0, nil
	}
	return removed, db.writeTrashLocked(kept)
}

// EmptyTrash permanently deletes all items from Trash.
func (db *DB) EmptyTrash() error {
	db.mu.RLock()
	defer db.mu.RUnlock()
	if db.closed {
		return ErrDBClosed
	}

	db.trashMu.Lock()
	defer db.trashMu.Unlock()

	if err := os.Remove(db.trashPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove trash file: %w", err)
	}
	return nil
}
