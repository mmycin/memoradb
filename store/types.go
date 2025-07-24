package store

import "sync"	

type body struct {
	Key   string
	Value string
}

type Data struct {
	Count int32
	Body  []body
}

type Store struct {
	filename string
	data     Data
	mu       sync.RWMutex
}