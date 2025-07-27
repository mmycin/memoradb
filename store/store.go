package store

import (
	"errors"
	"os"
)


// NewStore initializes the store and loads data if file exists.
func NewStore(filename string) (*Store, error) {
	s := &Store{filename: filename}
	if err := s.load(); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.data = Data{Count: 0, Body: []Body{}}
			if err := s.save(); err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}
	return s, nil
}
