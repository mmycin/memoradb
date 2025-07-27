package store

import (
	"sync"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)


type Body struct {
	Key   string
	Value string
}

type Data struct {
	Count int32
	Body  []Body
}

type Store struct {
	filename string
	data     Data
	mu       sync.RWMutex
}

func (s *Store) Validate() error {
	return validation.ValidateStruct(&s.data,
		validation.Field(&s.data.Count, validation.Required, validation.Min(0)),
		validation.Field(&s.data.Body, validation.Required, validation.Length(0, 1000)),
	)
}

func (b *Body) Validate() error {
	return validation.ValidateStruct(b,
		validation.Field(&b.Key, validation.Required, validation.Length(1, 100)),
		validation.Field(&b.Value, validation.Required, validation.Length(1, 1000)),
	)
}

func (d *Data) Validate() error {	
	return validation.ValidateStruct(d,
		validation.Field(&d.Count, validation.Required, validation.Min(0)),
		validation.Field(&d.Body, validation.Required, validation.Length(0, 1000)),
	)
}

