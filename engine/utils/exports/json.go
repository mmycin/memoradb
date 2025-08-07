package exports

import (
	"encoding/json"
	"os"

	"github.com/mmycin/memoradb/engine/store"
)

func ExportToJSON(filename string, bodies []store.Body) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ") // Pretty-print with indentation

	return encoder.Encode(bodies)
}