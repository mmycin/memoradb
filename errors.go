package memoradb

import "errors"

var (
	// ErrNotInitialized indicates the database directory has not been initialized yet.
	ErrNotInitialized = errors.New("memoradb: database not initialized")
	// ErrAlreadyInitialized indicates the database directory already contains a vault.
	ErrAlreadyInitialized = errors.New("memoradb: database already initialized")
	// ErrInvalidCredentials indicates the username or password is incorrect.
	ErrInvalidCredentials = errors.New("memoradb: invalid username or password")
	// ErrInvalidInput indicates a malformed argument (username, password, store name, or key).
	ErrInvalidInput = errors.New("memoradb: invalid input")
	// ErrStoreNotFound indicates the requested store does not exist.
	ErrStoreNotFound = errors.New("memoradb: store not found")
	// ErrStoreExists indicates a store with the same name already exists.
	ErrStoreExists = errors.New("memoradb: store already exists")
	// ErrKeyNotFound indicates the requested key does not exist in the store.
	ErrKeyNotFound = errors.New("memoradb: key not found")
	// ErrKeyExists indicates a key with the target name already exists.
	ErrKeyExists = errors.New("memoradb: key already exists")
	// ErrSnapshotNotFound indicates the requested snapshot does not exist.
	ErrSnapshotNotFound = errors.New("memoradb: snapshot not found")
	// ErrSnapshotExists indicates a snapshot with the same title already exists.
	ErrSnapshotExists = errors.New("memoradb: snapshot already exists")
	// ErrNoRollbackPoint indicates there is no pre-rollback state to restore.
	ErrNoRollbackPoint = errors.New("memoradb: no rollback checkpoint available")
	// ErrTrashItemNotFound indicates the requested trash item does not exist.
	ErrTrashItemNotFound = errors.New("memoradb: trash item not found")
	// ErrDBClosed indicates an operation was attempted on a closed DB.
	ErrDBClosed = errors.New("memoradb: database is closed")
	// ErrCorruptData indicates an encrypted file or vault metadata is corrupted.
	ErrCorruptData = errors.New("memoradb: corrupt data")
)
