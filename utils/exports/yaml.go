package exports

import (
	"os"

	"gopkg.in/yaml.v2"
)

func ExportToYAML(filename string, data any) error {
	out, err := yaml.Marshal(data)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, out, 0644)
}
