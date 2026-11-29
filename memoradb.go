package memoradb

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/mmycin/memoradb/internal/crypto"
)

const (
	vaultVersion    = 1
	vaultFileName   = "vault.json"
	storesDirName   = "stores"
	snapshotsDir    = "snapshots"
	trashFileName   = "trash.mdb"
	storeExt        = ".mdb"
	kdfNamePBKDF2   = "pbkdf2-sha256"
	purposeVaultDEK = "vault-dek"
	purposeUsername = "vault-username"
)

type options struct {
	createIfMissing bool
	kdfIterations   int
}

// Option configures Init or Open behavior.
type Option func(*options)

// WithCreate makes Open initialize the database automatically if it does not exist yet.
func WithCreate(create bool) Option {
	return func(o *options) {
		o.createIfMissing = create
	}
}

// WithKDFIterations overrides the PBKDF2 iteration count (minimum 1,000; default 600,000).
func WithKDFIterations(iterations int) Option {
	return func(o *options) {
		o.kdfIterations = iterations
	}
}

type vaultFile struct {
	Version     int    `json:"version"`
	Username    string `json:"username"`
	UsernameMAC string `json:"username_mac"`
	KDF         string `json:"kdf"`
	Iterations  int    `json:"iterations"`
	Salt        string `json:"salt"`
	WrappedDEK  string `json:"wrapped_dek"`
}

// DB is an encrypted, serverless, file-backed key-value database.
//
// Lock ordering invariant: db.mu -> store.mu -> db.trashMu. Never acquire in reverse order.
type DB struct {
	dir           string
	username      string
	dek           []byte
	kdfIterations int
	closed        bool
	mu            sync.RWMutex
	stores        map[string]*Store
	memStore      *Store
	trashMu       sync.Mutex
}

// Exists reports whether dir contains an initialized MemoraDB vault.
func Exists(dir string) bool {
	if strings.TrimSpace(dir) == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(dir, vaultFileName))
	return err == nil
}

// Init creates a new encrypted MemoraDB database in dir protected by username and password.
func Init(dir, username, password string, opts ...Option) (*DB, error) {
	cfg := options{kdfIterations: crypto.DefaultKDFIterations}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.kdfIterations < crypto.MinKDFIterations {
		return nil, fmt.Errorf("%w: kdf iterations must be at least %d", ErrInvalidInput, crypto.MinKDFIterations)
	}
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("%w: database directory cannot be empty", ErrInvalidInput)
	}
	if err := validateUsername(username); err != nil {
		return nil, err
	}
	if err := validatePassword(password); err != nil {
		return nil, err
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve database directory: %w", err)
	}
	if Exists(absDir) {
		return nil, ErrAlreadyInitialized
	}

	if err := os.MkdirAll(filepath.Join(absDir, storesDirName), 0o700); err != nil {
		return nil, fmt.Errorf("create stores dir: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(absDir, snapshotsDir), 0o700); err != nil {
		return nil, fmt.Errorf("create snapshots dir: %w", err)
	}

	salt, err := crypto.GenerateRandomBytes(crypto.SaltSize)
	if err != nil {
		return nil, err
	}
	dek, err := crypto.GenerateRandomBytes(crypto.KeySize)
	if err != nil {
		return nil, err
	}
	kek, err := crypto.DeriveKey(password, salt, cfg.kdfIterations)
	if err != nil {
		crypto.ZeroBytes(dek)
		return nil, err
	}
	defer crypto.ZeroBytes(kek)

	wrappedDEK, err := crypto.Encrypt(kek, dek, purposeVaultDEK)
	if err != nil {
		crypto.ZeroBytes(dek)
		return nil, err
	}

	vf := vaultFile{
		Version:     vaultVersion,
		Username:    username,
		UsernameMAC: base64.StdEncoding.EncodeToString(crypto.ComputeMAC(dek, purposeUsername, username)),
		KDF:         kdfNamePBKDF2,
		Iterations:  cfg.kdfIterations,
		Salt:        base64.StdEncoding.EncodeToString(salt),
		WrappedDEK:  base64.StdEncoding.EncodeToString(wrappedDEK),
	}
	if err := writeVaultFile(absDir, vf); err != nil {
		crypto.ZeroBytes(dek)
		return nil, err
	}

	return newDBInstance(absDir, username, dek, cfg.kdfIterations), nil
}

// Open authenticates against an existing MemoraDB database in dir and returns an open DB handle.
func Open(dir, username, password string, opts ...Option) (*DB, error) {
	cfg := options{kdfIterations: crypto.DefaultKDFIterations}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("%w: database directory cannot be empty", ErrInvalidInput)
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve database directory: %w", err)
	}

	if !Exists(absDir) {
		if cfg.createIfMissing {
			return Init(absDir, username, password, opts...)
		}
		return nil, ErrNotInitialized
	}

	vf, err := readVaultFile(absDir)
	if err != nil {
		return nil, err
	}

	dek, err := unwrapVaultDEK(vf, username, password)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Join(absDir, storesDirName), 0o700); err != nil {
		crypto.ZeroBytes(dek)
		return nil, fmt.Errorf("ensure stores dir: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(absDir, snapshotsDir), 0o700); err != nil {
		crypto.ZeroBytes(dek)
		return nil, fmt.Errorf("ensure snapshots dir: %w", err)
	}

	return newDBInstance(absDir, vf.Username, dek, vf.Iterations), nil
}

func newDBInstance(dir, username string, dek []byte, iterations int) *DB {
	db := &DB{
		dir:           dir,
		username:      username,
		dek:           dek,
		kdfIterations: iterations,
		stores:        make(map[string]*Store),
	}
	db.memStore = newMemoryStore(db)
	return db
}

// Close zeroes sensitive key material in memory and closes the DB handle.
func (db *DB) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if db.closed {
		return nil
	}
	db.closed = true
	crypto.ZeroBytes(db.dek)
	db.dek = nil
	db.stores = nil
	return nil
}

// Dir returns the absolute path of the database directory.
func (db *DB) Dir() string {
	return db.dir
}

// Username returns the authenticated username for this database.
func (db *DB) Username() string {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.username
}

// ChangeUsername updates the vault username and its integrity MAC.
func (db *DB) ChangeUsername(newUsername string) error {
	if err := validateUsername(newUsername); err != nil {
		return err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return ErrDBClosed
	}

	vf, err := readVaultFile(db.dir)
	if err != nil {
		return err
	}
	vf.Username = newUsername
	vf.UsernameMAC = base64.StdEncoding.EncodeToString(crypto.ComputeMAC(db.dek, purposeUsername, newUsername))

	if err := writeVaultFile(db.dir, vf); err != nil {
		return err
	}
	db.username = newUsername
	return nil
}

// ChangePassword verifies oldPassword, generates a fresh salt, and re-wraps the DEK with newPassword.
func (db *DB) ChangePassword(oldPassword, newPassword string) error {
	if err := validatePassword(newPassword); err != nil {
		return err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return ErrDBClosed
	}

	vf, err := readVaultFile(db.dir)
	if err != nil {
		return err
	}

	verifiedDEK, err := unwrapVaultDEK(vf, db.username, oldPassword)
	if err != nil {
		return err
	}
	crypto.ZeroBytes(verifiedDEK)

	newSalt, err := crypto.GenerateRandomBytes(crypto.SaltSize)
	if err != nil {
		return err
	}
	newKEK, err := crypto.DeriveKey(newPassword, newSalt, vf.Iterations)
	if err != nil {
		return err
	}
	defer crypto.ZeroBytes(newKEK)

	wrappedDEK, err := crypto.Encrypt(newKEK, db.dek, purposeVaultDEK)
	if err != nil {
		return err
	}

	vf.Salt = base64.StdEncoding.EncodeToString(newSalt)
	vf.WrappedDEK = base64.StdEncoding.EncodeToString(wrappedDEK)
	return writeVaultFile(db.dir, vf)
}

// MemoryStore returns the transient in-memory store (":memory:").
func (db *DB) MemoryStore() *Store {
	return db.memStore
}

// CreateStore creates a new encrypted persistent store on disk.
func (db *DB) CreateStore(name string) (*Store, error) {
	if err := validateStoreName(name); err != nil {
		return nil, err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return nil, ErrDBClosed
	}

	path := db.storePathLocked(name)
	if _, err := os.Stat(path); err == nil {
		return nil, fmt.Errorf("%w: %s", ErrStoreExists, name)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	now := time.Now().UTC()
	st := &Store{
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

// OpenStore opens an existing store (or returns MemoryStore for ":memory:").
func (db *DB) OpenStore(name string) (*Store, error) {
	if name == MemoryStoreName {
		return db.memStore, nil
	}
	if err := validateStoreName(name); err != nil {
		return nil, err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return nil, ErrDBClosed
	}

	return db.openStoreLocked(name)
}

// OpenOrCreateStore opens an existing store or creates it if it does not exist.
func (db *DB) OpenOrCreateStore(name string) (*Store, error) {
	if name == MemoryStoreName {
		return db.memStore, nil
	}
	if err := validateStoreName(name); err != nil {
		return nil, err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return nil, ErrDBClosed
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

// ListStores returns the sorted names of all persistent stores in the database.
func (db *DB) ListStores() ([]string, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	if db.closed {
		return nil, ErrDBClosed
	}

	payloads, err := db.loadAllDiskPayloadsLocked()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(payloads))
	for _, p := range payloads {
		names = append(names, p.Name)
	}
	sort.Strings(names)
	return names, nil
}

// DropStore soft-deletes a persistent store by moving its entries to Trash and removing its file.
func (db *DB) DropStore(name string) error {
	return db.deleteStore(name, true)
}

// PurgeStore permanently deletes a persistent store without moving it to Trash.
func (db *DB) PurgeStore(name string) error {
	return db.deleteStore(name, false)
}

func (db *DB) deleteStore(name string, moveToTrash bool) error {
	if err := validateStoreName(name); err != nil {
		return err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return ErrDBClosed
	}

	st, err := db.openStoreLocked(name)
	if err != nil {
		return err
	}

	if moveToTrash {
		st.mu.RLock()
		entries := st.allLocked()
		st.mu.RUnlock()
		if err := db.recordTrashLocked(TrashItem{
			Kind:      TrashKindStore,
			StoreName: name,
			Entries:   entries,
			DeletedAt: time.Now().UTC(),
		}); err != nil {
			return err
		}
	}

	path := db.storePathLocked(name)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove store file: %w", err)
	}
	delete(db.stores, name)
	return nil
}

// RenameStore renames an existing persistent store.
func (db *DB) RenameStore(oldName, newName string) error {
	if err := validateStoreName(oldName); err != nil {
		return err
	}
	if err := validateStoreName(newName); err != nil {
		return err
	}
	if oldName == newName {
		return nil
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return ErrDBClosed
	}

	st, err := db.openStoreLocked(oldName)
	if err != nil {
		return err
	}

	newPath := db.storePathLocked(newName)
	if _, err := os.Stat(newPath); err == nil {
		return fmt.Errorf("%w: %s", ErrStoreExists, newName)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	st.mu.Lock()
	st.name = newName
	st.updatedAt = time.Now().UTC()
	payload := st.toPayloadLocked()
	st.mu.Unlock()

	if err := db.saveStorePayloadLocked(payload); err != nil {
		return err
	}

	oldPath := db.storePathLocked(oldName)
	if err := os.Remove(oldPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove old store file: %w", err)
	}

	delete(db.stores, oldName)
	db.stores[newName] = st
	return nil
}

func (db *DB) storePathLocked(name string) string {
	id := crypto.StoreFileID(db.dek, name)
	return filepath.Join(db.dir, storesDirName, id+storeExt)
}

func (db *DB) openStoreLocked(name string) (*Store, error) {
	if st, ok := db.stores[name]; ok {
		return st, nil
	}
	path := db.storePathLocked(name)
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrStoreNotFound, name)
		}
		return nil, fmt.Errorf("read store %q: %w", name, err)
	}
	payload, err := decryptStorePayload(db.dek, raw)
	if err != nil {
		return nil, err
	}
	st := storeFromPayload(db, payload)
	db.stores[name] = st
	return st, nil
}

func (db *DB) loadAllDiskPayloadsLocked() ([]storePayload, error) {
	dir := filepath.Join(db.dir, storesDirName)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read stores directory: %w", err)
	}

	var payloads []storePayload
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), storeExt) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read store file %s: %w", entry.Name(), err)
		}
		payload, err := decryptStorePayload(db.dek, raw)
		if err != nil {
			return nil, err
		}
		payloads = append(payloads, payload)
	}
	return payloads, nil
}

func (db *DB) saveStorePayloadLocked(payload storePayload) error {
	raw, err := encryptStorePayload(db.dek, payload)
	if err != nil {
		return err
	}
	return crypto.WriteFileAtomic(db.storePathLocked(payload.Name), raw, 0o600)
}

func readVaultFile(dir string) (vaultFile, error) {
	raw, err := os.ReadFile(filepath.Join(dir, vaultFileName))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return vaultFile{}, ErrNotInitialized
		}
		return vaultFile{}, fmt.Errorf("read vault: %w", err)
	}
	var vf vaultFile
	if err := json.Unmarshal(raw, &vf); err != nil {
		return vaultFile{}, fmt.Errorf("%w: invalid vault json: %v", ErrCorruptData, err)
	}
	if vf.Version != vaultVersion || vf.KDF != kdfNamePBKDF2 || vf.Iterations < crypto.MinKDFIterations {
		return vaultFile{}, fmt.Errorf("%w: unsupported vault format", ErrCorruptData)
	}
	return vf, nil
}

func writeVaultFile(dir string, vf vaultFile) error {
	data, err := json.MarshalIndent(vf, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal vault: %w", err)
	}
	return crypto.WriteFileAtomic(filepath.Join(dir, vaultFileName), append(data, '\n'), 0o600)
}

func unwrapVaultDEK(vf vaultFile, username, password string) ([]byte, error) {
	salt, err := base64.StdEncoding.DecodeString(vf.Salt)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid salt", ErrCorruptData)
	}
	wrapped, err := base64.StdEncoding.DecodeString(vf.WrappedDEK)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid wrapped key", ErrCorruptData)
	}
	expectedMAC, err := base64.StdEncoding.DecodeString(vf.UsernameMAC)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid username mac", ErrCorruptData)
	}

	kek, err := crypto.DeriveKey(password, salt, vf.Iterations)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	defer crypto.ZeroBytes(kek)

	dek, err := crypto.Decrypt(kek, wrapped, purposeVaultDEK)
	if err != nil || len(dek) != crypto.KeySize {
		return nil, ErrInvalidCredentials
	}

	userMatch := subtle.ConstantTimeCompare([]byte(vf.Username), []byte(username)) == 1
	macMatch := crypto.VerifyMAC(dek, expectedMAC, purposeUsername, username)
	if !userMatch || !macMatch {
		crypto.ZeroBytes(dek)
		return nil, ErrInvalidCredentials
	}

	return dek, nil
}

func validateUsername(username string) error {
	if len(username) < 3 || len(username) > 64 {
		return fmt.Errorf("%w: username must be between 3 and 64 characters", ErrInvalidInput)
	}
	for _, r := range username {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return fmt.Errorf("%w: username cannot contain whitespace or control characters", ErrInvalidInput)
		}
	}
	return nil
}

func validatePassword(password string) error {
	if len(password) < 4 || len(password) > 128 {
		return fmt.Errorf("%w: password must be between 4 and 128 characters", ErrInvalidInput)
	}
	return nil
}

func validateStoreName(name string) error {
	if name == "" || len(name) > 128 {
		return fmt.Errorf("%w: store name must be between 1 and 128 bytes", ErrInvalidInput)
	}
	if name == MemoryStoreName {
		return fmt.Errorf("%w: %q is reserved for the in-memory store", ErrInvalidInput, MemoryStoreName)
	}
	if strings.ContainsRune(name, 0) {
		return fmt.Errorf("%w: store name cannot contain null bytes", ErrInvalidInput)
	}
	return nil
}
