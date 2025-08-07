package exports

import (
	"fmt"
	"os"

	"github.com/mmycin/memoradb/engine/store"
)

func ExportToHTMLTable(filename string, bodies []store.Body) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	_, _ = f.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<title>MemoraDB Data</title>\n</head>\n<body>\n")
	_, _ = f.WriteString("<table border='1'>\n<tr><th>Key</th><th>Value</th></tr>\n")
	for _, b := range bodies {
		row := fmt.Sprintf("<tr><td>%s</td><td>%s</td></tr>\n", b.Key, b.Value)
		_, _ = f.WriteString(row)
	}
	_, _ = f.WriteString("</table>")
	_, _ = f.WriteString("</body>\n</html>")
	return nil
}