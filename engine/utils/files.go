package utils

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var DATADIR string

func init() {
	exePath, err := os.Executable()
	if err != nil {
		// fallback: use current working dir
		DATADIR, _ = os.Getwd()
		return
	}
	exeDir := filepath.Dir(exePath)
	DATADIR = filepath.Join(exeDir, ".data")
}

// WriteToFile writes a string or []byte to a file.
func WriteToFile[T any](data T, fileName string) error {
	file, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer file.Close()

	switch v := any(data).(type) {
	case string:
		_, err = file.WriteString(v)
	case []byte:
		_, err = file.Write(v)
	default:
		return errors.New("unsupported data type for WriteToFile: only string and []byte are allowed")
	}

	return err
}

// ReadFromFile reads the contents of a file and returns it as either string or []byte.
func ReadFromFile[T any](fileName string) (T, error) {
	var zero T

	data, err := os.ReadFile(fileName)
	if err != nil {
		return zero, err
	}

	switch any(zero).(type) {
	case string:
		return any(string(data)).(T), nil
	case []byte:
		return any(data).(T), nil
	default:
		return zero, errors.New("unsupported data type for ReadFromFile: only string and []byte are allowed")
	}
}


func GetFileName(path ...string) string {
	fmt.Println(path)
	for i := range path {
		path[i] = Encode(path[i])
	}
	stringPath := strings.Join(path, "/")
	return strings.TrimSuffix(stringPath, filepath.Ext(stringPath))
}