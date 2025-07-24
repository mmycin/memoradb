package table

import "github.com/olekukonko/tablewriter/tw"

// RenderSymbols returns a beautiful double-bordered symbol set for table rendering.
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
