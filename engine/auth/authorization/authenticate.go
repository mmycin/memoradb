package authorization

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/mmycin/memoradb/engine/auth"
	"github.com/mmycin/memoradb/engine/utils"
)

func Authenticate(user auth.User) (bool, error) {
	// 1. Set path to .data/.mem
	dataDir := utils.DATADIR
	memDir := filepath.Join(dataDir, utils.Encode(".mem"))

	// 2. Create directory if it doesn't exist
	if _, err := os.Stat(memDir); os.IsNotExist(err) {
		err := os.MkdirAll(memDir, 0755)
		if err != nil {
			return false, fmt.Errorf("failed to create .mem dir: %w", err)
		}
	}

	// 3. Read files in .mem
	files, err := os.ReadDir(memDir)
	if err != nil {
		return false, fmt.Errorf("failed to read .mem dir: %w", err)
	}

	if len(files) == 0 {
		// No file: create a file with current unix time as name and write "hello"
		fileName := fmt.Sprintf("%d", time.Now().Unix())
		fileName = utils.Encode(fileName)
		filePath := filepath.Join(memDir, fileName)

		err := auth.Register(auth.User{}, filePath)
		if err != nil {
			return false, fmt.Errorf("failed to write initial file: %w", err)
		}
		return true, nil
	} else if len(files) == 1 {
		// 4. Exactly one file: read content
		filePath := filepath.Join(memDir, files[0].Name())

		ok, err := auth.Login(filePath, user)
		if err != nil {
			return false, fmt.Errorf("failed to login: %w", err)
		}
		if !ok {
			return false, errors.New("invalid credentials")
		} else {
			return true, nil
		}
	} else {
		// 5. Multiple files: delete everything and exit
		for _, f := range files {
			_ = os.Remove(filepath.Join(memDir, f.Name()))
		}
		fmt.Println("Data corrupted. Resetting .data directory...")
		return false, errors.New("corrupted .data/.mem directory")
	}
}
