package table

import (
	"os"
	"strconv"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// RenderTable renders a table with serial number and footer showing total count.
func RenderTable(output *os.File, header []string, rows [][]string, title string,footer bool) {
	// Add serial number column
	updatedHeader := append([]string{"ID"}, header...)

	updatedRows := make([][]string, len(rows))
	for i, row := range rows {
		serial := strconv.Itoa(i + 1)
		updatedRows[i] = append([]string{serial}, row...)
	}

	// Wrap symbols in a Rendition
	rend := tw.Rendition{
		Symbols: RenderSymbols(),
	}

	table := tablewriter.NewTable(
		output,
		tablewriter.WithRenderer(renderer.NewBlueprint(rend)),
	)

	table.Header(updatedHeader)
	table.Bulk(updatedRows)

	if footer {
		footer := make([]string, len(updatedHeader))
		footer[len(updatedHeader)-2] = "Count"
		footer[len(updatedHeader)-1] = strconv.Itoa(len(rows))
		table.Footer(footer)
	}

	if title != "" {
		table.Header(title)
	}

	table.Render()
}
