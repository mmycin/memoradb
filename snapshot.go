package memoradb

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/mmycin/memoradb/internal/crypto"
)

const (
	presentSnapshotFile    = ".present.mdb"
	purposeSnapshot        = "snapshot"
	purposeSnapshotPresent = "snapshot-present"
)

// SnapshotInfo describes a point-in-time encrypted snapshot of all persistent stores.
type SnapshotInfo struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	CreatedAt  time.Time `json:"created_at"`
	StoreCount int       `json:"store_count"`
	EntryCount int       `json:"entry_count"`
}

type snapshotPayload struct {
	Info   SnapshotInfo   `json:"info"`
	Stores []storePayload `json:"stores"`
}

// CreateSnapshot captures all persistent stores into an encrypted snapshot.
// If title is empty, an automatic timestamped title is generated.
func (db *DB) CreateSnapshot(title string) (SnapshotInfo, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return SnapshotInfo{}, ErrDBClosed
	}

	title = strings.TrimSpace(title)
	if title == "" {
		title = "snap-" + time.Now().UTC().Format("20060102-150405")
	}

	existing, err := db.loadAllSnapshotsLocked()
	if err != nil {
		return SnapshotInfo{}, err
	}
	for _, s := range existing {
		if s.payload.Info.Title == title {
			return SnapshotInfo{}, fmt.Errorf("%w: %s", ErrSnapshotExists, title)
		}
	}

	stores, err := db.loadAllDiskPayloadsLocked()
	if err != nil {
		return SnapshotInfo{}, err
	}

	entryCount := 0
	for _, st := range stores {
		entryCount += len(st.Entries)
	}

	idBytes, err := crypto.GenerateRandomBytes(8)
	if err != nil {
		return SnapshotInfo{}, err
	}

	info := SnapshotInfo{
		ID:         hex.EncodeToString(idBytes),
		Title:      title,
		CreatedAt:  time.Now().UTC(),
		StoreCount: len(stores),
		EntryCount: entryCount,
	}

	payload := snapshotPayload{
		Info:   info,
		Stores: stores,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return SnapshotInfo{}, fmt.Errorf("marshal snapshot: %w", err)
	}
	enc, err := crypto.Encrypt(db.dek, raw, purposeSnapshot)
	if err != nil {
		return SnapshotInfo{}, err
	}

	snapPath := filepath.Join(db.dir, snapshotsDir, info.ID+storeExt)
	if err := crypto.WriteFileAtomic(snapPath, enc, 0o600); err != nil {
		return SnapshotInfo{}, err
	}
	return info, nil
}

// ListSnapshots returns all snapshots sorted newest-first.
func (db *DB) ListSnapshots() ([]SnapshotInfo, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	if db.closed {
		return nil, ErrDBClosed
	}

	loaded, err := db.loadAllSnapshotsLocked()
	if err != nil {
		return nil, err
	}
	infos := make([]SnapshotInfo, 0, len(loaded))
	for _, item := range loaded {
		infos = append(infos, item.payload.Info)
	}
	sort.Slice(infos, func(i, j int) bool {
		return infos[i].CreatedAt.After(infos[j].CreatedAt)
	})
	return infos, nil
}

// RollbackSnapshot restores all persistent stores to the state captured in titleOrID,
// saving the current state to an internal checkpoint so RestorePresent can undo the rollback.
func (db *DB) RollbackSnapshot(titleOrID string) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return ErrDBClosed
	}

	target, err := db.findSnapshotLocked(titleOrID)
	if err != nil {
		return err
	}

	currentStores, err := db.loadAllDiskPayloadsLocked()
	if err != nil {
		return err
	}

	presentPayload := snapshotPayload{
		Info: SnapshotInfo{
			ID:        "present",
			Title:     "present",
			CreatedAt: time.Now().UTC(),
		},
		Stores: currentStores,
	}
	presentRaw, err := json.Marshal(presentPayload)
	if err != nil {
		return fmt.Errorf("marshal present checkpoint: %w", err)
	}
	presentEnc, err := crypto.Encrypt(db.dek, presentRaw, purposeSnapshotPresent)
	if err != nil {
		return err
	}
	presentPath := filepath.Join(db.dir, snapshotsDir, presentSnapshotFile)
	if err := crypto.WriteFileAtomic(presentPath, presentEnc, 0o600); err != nil {
		return err
	}

	return db.applyStorePayloadsLocked(target.payload.Stores)
}

// RestorePresent reverts the most recent RollbackSnapshot using the saved pre-rollback checkpoint.
func (db *DB) RestorePresent() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return ErrDBClosed
	}

	presentPath := filepath.Join(db.dir, snapshotsDir, presentSnapshotFile)
	enc, err := os.ReadFile(presentPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNoRollbackPoint
		}
		return fmt.Errorf("read present checkpoint: %w", err)
	}
	raw, err := crypto.Decrypt(db.dek, enc, purposeSnapshotPresent)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrCorruptData, err)
	}
	var payload snapshotPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return fmt.Errorf("%w: invalid present checkpoint json: %v", ErrCorruptData, err)
	}

	if err := db.applyStorePayloadsLocked(payload.Stores); err != nil {
		return err
	}
	if err := os.Remove(presentPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove present checkpoint: %w", err)
	}
	return nil
}

// DeleteSnapshot deletes the snapshot matching titleOrID.
func (db *DB) DeleteSnapshot(titleOrID string) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return ErrDBClosed
	}

	target, err := db.findSnapshotLocked(titleOrID)
	if err != nil {
		return err
	}
	if err := os.Remove(target.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete snapshot: %w", err)
	}
	return nil
}

// DeleteAllSnapshots deletes all snapshots (and any pre-rollback checkpoint).
func (db *DB) DeleteAllSnapshots() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return ErrDBClosed
	}

	dir := filepath.Join(db.dir, snapshotsDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read snapshots dir: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), storeExt) {
			continue
		}
		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove snapshot %s: %w", e.Name(), err)
		}
	}
	return nil
}

func (db *DB) applyStorePayloadsLocked(targetStores []storePayload) error {
	dir := filepath.Join(db.dir, storesDirName)
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read stores dir: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), storeExt) {
			continue
		}
		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("clear store file %s: %w", e.Name(), err)
		}
	}

	db.stores = make(map[string]*Store, len(targetStores))
	for _, p := range targetStores {
		if err := db.saveStorePayloadLocked(p); err != nil {
			return err
		}
		db.stores[p.Name] = storeFromPayload(db, p)
	}
	return nil
}

type loadedSnapshot struct {
	path    string
	payload snapshotPayload
}

func (db *DB) loadAllSnapshotsLocked() ([]loadedSnapshot, error) {
	dir := filepath.Join(db.dir, snapshotsDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read snapshots dir: %w", err)
	}

	var out []loadedSnapshot
	for _, e := range entries {
		if e.IsDir() || e.Name() == presentSnapshotFile || !strings.HasSuffix(e.Name(), storeExt) {
			continue
		}
		path := filepath.Join(dir, e.Name())
		enc, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read snapshot %s: %w", e.Name(), err)
		}
		raw, err := crypto.Decrypt(db.dek, enc, purposeSnapshot)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrCorruptData, err)
		}
		var payload snapshotPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return nil, fmt.Errorf("%w: invalid snapshot json: %v", ErrCorruptData, err)
		}
		out = append(out, loadedSnapshot{path: path, payload: payload})
	}
	return out, nil
}

func (db *DB) findSnapshotLocked(titleOrID string) (loadedSnapshot, error) {
	loaded, err := db.loadAllSnapshotsLocked()
	if err != nil {
		return loadedSnapshot{}, err
	}
	for _, s := range loaded {
		if s.payload.Info.ID == titleOrID || s.payload.Info.Title == titleOrID {
			return s, nil
		}
	}
	return loadedSnapshot{}, fmt.Errorf("%w: %s", ErrSnapshotNotFound, titleOrID)
}
