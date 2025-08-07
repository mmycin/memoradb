package commands

import (
	"os"
	"github.com/mmycin/memoradb/engine/table" // Adjust import path for your RenderTable func
)

// Help shows the list of supported MemoraDB shell commands with descriptions.
func Help() {
	header := []string{"Command", "Description"}
	result := make([][]string, len(Commands))
    for i, cmd := range Commands {
        result[i] = []string{cmd.Name, cmd.Help}
    }

	table.RenderTable(os.Stdout, header, result, "", false)
}


func LuaHelp() {
	header := []string{"Command", "Description"}
	result := make([][]string, len(LuaCommands))
	for i, cmd := range LuaCommands {
		result[i] = []string{cmd.Name, cmd.Help}
	}
	table.RenderTable(os.Stdout, header, result, "", false)
}