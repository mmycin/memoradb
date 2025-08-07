package exports

import (
	"fmt"
	"os"

	"github.com/mmycin/memoradb/engine/store"
)

func ExportToMarkdown(filename string, bodies []store.Body) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Write header
	_, err = file.WriteString("| Key | Value |\n|-----|-------|\n")
	if err != nil {
		return err
	}

	// Write rows
	for _, b := range bodies {
		line := fmt.Sprintf("| %s | %s |\n", b.Key, b.Value)
		if _, err := file.WriteString(line); err != nil {
			return err
		}
	}

	return nil
}
