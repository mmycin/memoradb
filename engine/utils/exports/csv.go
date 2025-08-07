package exports

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/mmycin/memoradb/engine/store"
)

func ExportToCSV(filename string, bodies []store.Body) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	headers := []string{"ID", "Key", "Value"}
	if err := writer.Write(headers); err != nil {
		return err
	}

	for i, b := range bodies {
		record := []string{
			fmt.Sprintf("%d", i+1),
			b.Key,
			b.Value,
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}