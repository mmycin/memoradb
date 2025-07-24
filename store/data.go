package store

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
)


// load loads data from file.
func (s *Store) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.Open(s.filename)
	if err != nil {
		return err
	}
	defer file.Close()

	fi, err := file.Stat()
	if err != nil {
		return err
	}

	if fi.Size() == 0 {
		s.data = Data{Count: 0, Body: []body{}}
		return nil
	}

	bufBytes := make([]byte, fi.Size())
	n, err := file.Read(bufBytes)
	if err != nil || int64(n) != fi.Size() {
		return errors.New("failed to read full file content")
	}

	buf := bytes.NewReader(bufBytes)

	var count int32
	if err := binary.Read(buf, binary.LittleEndian, &count); err != nil || count < 0 {
		return errors.New("invalid count in file")
	}

	s.data.Count = count
	s.data.Body = make([]body, 0, count)

	for i := int32(0); i < count; i++ {
		var keyLen, valLen int32

		if err := binary.Read(buf, binary.LittleEndian, &keyLen); err != nil || keyLen < 0 {
			return errors.New("invalid key length")
		}
		keyBytes := make([]byte, keyLen)
		if _, err := buf.Read(keyBytes); err != nil {
			return err
		}

		if err := binary.Read(buf, binary.LittleEndian, &valLen); err != nil || valLen < 0 {
			return errors.New("invalid value length")
		}
		valBytes := make([]byte, valLen)
		if _, err := buf.Read(valBytes); err != nil {
			return err
		}

		s.data.Body = append(s.data.Body, body{
			Key:   string(keyBytes),
			Value: string(valBytes),
		})
	}

	return nil
}

// save writes the store data to disk.
func (s *Store) save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveNoLock()
}

// saveNoLock writes without acquiring mutex.
func (s *Store) saveNoLock() error {
	file, err := os.OpenFile(s.filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	buf := &bytes.Buffer{}
	if err := binary.Write(buf, binary.LittleEndian, s.data.Count); err != nil {
		return err
	}

	for _, e := range s.data.Body {
		kb := []byte(e.Key)
		vb := []byte(e.Value)

		if err := binary.Write(buf, binary.LittleEndian, int32(len(kb))); err != nil {
			return err
		}
		if _, err := buf.Write(kb); err != nil {
			return err
		}
		if err := binary.Write(buf, binary.LittleEndian, int32(len(vb))); err != nil {
			return err
		}
		if _, err := buf.Write(vb); err != nil {
			return err
		}
	}

	_, err = file.Write(buf.Bytes())
	return err
}
