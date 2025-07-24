package store

import "github.com/mmycin/memoradb/algorithms"

// Get returns value for key and bool flag.
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	encodedKey := algorithm.Encode(key)

	for _, e := range s.data.Body {
		if e.Key == encodedKey {
			return algorithm.Decode(e.Value), true
		}
	}
	return "", false
}

// Set inserts or updates a key-value pair.
func (s *Store) Set(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	encodedKey := algorithm.Encode(key)
	encodedValue := algorithm.Encode(value)

	for i, e := range s.data.Body {
		if e.Key == encodedKey {
			s.data.Body[i].Value = encodedValue
			return s.saveNoLock()
		}
	}

	s.data.Body = append(s.data.Body, body{Key: encodedKey, Value: encodedValue})
	s.data.Count++
	return s.saveNoLock()
}

// All returns all key-value pairs (decoded).
func (s *Store) All() []body {
	s.mu.RLock()
	defer s.mu.RUnlock()

	cpy := make([]body, len(s.data.Body))
	for i, e := range s.data.Body {
		cpy[i] = body{
			Key:   algorithm.Decode(e.Key),
			Value: algorithm.Decode(e.Value),
		}
	}
	return cpy
}
