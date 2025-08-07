package store

import (
	"fmt"
	"os"
	"sync"

	"github.com/mmycin/memoradb/engine/utils"
)

// Get returns value for key and bool flag.
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	encodedKey := utils.Encode(key)

	for _, e := range s.data.Body {
		if e.Key == encodedKey {
			return utils.Decode(e.Value), true
		}
	}
	return "", false
}

// Set inserts or updates a key-value pair.
func (s *Store) Set(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	encodedKey := utils.Encode(key)
	encodedValue := utils.Encode(value)

	for i, e := range s.data.Body {
		if e.Key == encodedKey {
			s.data.Body[i].Value = encodedValue
			return s.saveNoLock()
		}
	}

	s.data.Body = append(s.data.Body, Body{Key: encodedKey, Value: encodedValue})
	s.data.Count++
	return s.saveNoLock()
}

// All returns all key-value pairs (decoded).
func (s *Store) All() []Body {
	s.mu.RLock()
	defer s.mu.RUnlock()

	cpy := make([]Body, len(s.data.Body))
	for i, e := range s.data.Body {
		cpy[i] = Body{
			Key:   utils.Decode(e.Key),
			Value: utils.Decode(e.Value),
		}
	}
	return cpy
}

// Delete removes the key-value pair from the store.
func (s *Store) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, e := range s.data.Body {
		storedKey := utils.Decode(e.Key)
		if storedKey == key {
			s.data.Body = append(s.data.Body[:i], s.data.Body[i+1:]...)
			s.data.Count--
			return s.saveNoLock()
		}
	}
	return nil
}

// UpdateKey updates a key's value.
func (s *Store) UpdateKey(key, newValue string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	encodedKey := utils.Encode(key)
	encodedValue := utils.Encode(newValue)

	for i, e := range s.data.Body {
		if e.Key == encodedKey {
			s.data.Body[i].Value = encodedValue
			return s.saveNoLock()
		}
	}

	return fmt.Errorf("key not found")
}

func (s *Store) RenameKey(oldKey, newKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	encodedNewKey := utils.Encode(newKey)
	
	// Check if newKey already exists
	for _, entry := range s.data.Body {
		if utils.Decode(entry.Key) == newKey {
			return fmt.Errorf("new key already exists")
		}
	}
	
	for i, e := range s.data.Body {
		if utils.Decode(e.Key) == oldKey {
			s.data.Body[i].Key = encodedNewKey
			return s.saveNoLock()
		}
	}
	
	return fmt.Errorf("old key not found")
}

func RenameStore(oldName, newName string) error {
	var mu sync.Mutex
	mu.Lock()
	defer mu.Unlock()
	var storeDir = utils.DATADIR + "/" + utils.Encode(".store")

	encodedOldName := utils.Encode(oldName)
	encodedNewName := utils.Encode(newName)

	oldPath := storeDir + "/" + encodedOldName
	newPath := storeDir + "/" + encodedNewName


	// Check if old store file exists
	if _, err := os.Stat(oldPath); os.IsNotExist(err) {
		return fmt.Errorf("store %s does not exist", oldName)
	}

	// Check if new store file already exists
	if _, err := os.Stat(newPath); err == nil {
		return fmt.Errorf("store %s already exists", newName)
	}

	// Rename the file
	if err := os.Rename(oldPath, newPath); err != nil {
		return fmt.Errorf("failed to rename store: %v", err)
	}


	return nil
}
