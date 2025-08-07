package utils

import (
	"bytes"
	"encoding/binary"
)

// WriteBuffer takes a string and returns the binary representation
func WriteBuffer(data string) ([]byte, error) {
	buf := &bytes.Buffer{}

	// Convert string to []byte
	b := []byte(data)

	// First write the length of the string (int32)
	if err := binary.Write(buf, binary.LittleEndian, int32(len(b))); err != nil {
		return nil, err
	}

	// Then write the actual bytes
	if _, err := buf.Write(b); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// ReadBuffer takes binary bytes and returns the original string
func ReadBuffer(buf []byte) (string, error) {
	reader := bytes.NewReader(buf)

	// Read the length of the string
	var length int32
	if err := binary.Read(reader, binary.LittleEndian, &length); err != nil {
		return "", err
	}

	// Read the string bytes
	b := make([]byte, length)
	if _, err := reader.Read(b); err != nil {
		return "", err
	}

	return string(b), nil
}
