package table

import (
	"io"
	"strconv"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// RenderSymbols returns a double-bordered symbol set for table rendering.
func RenderSymbols() tw.Symbols {
	return tw.NewSymbolCustom("Double").
		WithRow("═").
		WithColumn("║").
		WithTopLeft("╔").
		WithTopMid("╦").
		WithTopRight("╗").
		WithMidLeft("╠").
		WithCenter("╬").
		WithMidRight("╣").
		WithBottomLeft("╚").
		WithBottomMid("╩").
		WithBottomRight("╝")
}

// RenderTable renders a table with a serial ID column and optional count footer to w.
func RenderTable(w io.Writer, header []string, rows [][]string, footer bool) {
	updatedHeader := append([]string{"ID"}, header...)
	updatedRows := make([][]string, len(rows))
	for i, row := range rows {
		serial := strconv.Itoa(i + 1)
		updatedRows[i] = append([]string{serial}, row...)
	}

	rend := tw.Rendition{
		Symbols: RenderSymbols(),
	}

	tbl := tablewriter.NewTable(
		w,
		tablewriter.WithRenderer(renderer.NewBlueprint(rend)),
	)

	tbl.Header(updatedHeader)
	_ = tbl.Bulk(updatedRows)

	if footer && len(updatedHeader) >= 2 {
		f := make([]string, len(updatedHeader))
		f[len(updatedHeader)-2] = "Count"
		f[len(updatedHeader)-1] = strconv.Itoa(len(rows))
		tbl.Footer(f)
	}

	_ = tbl.Render()
}
