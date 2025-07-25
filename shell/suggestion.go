package shell

import (
	"strings"

	"github.com/agnivade/levenshtein"
	"github.com/mmycin/memoradb/commands"
)

func SuggestCommand(input string) string {
	commands := commands.Commands
	input = strings.ToLower(input)
	minDistance := len(input) + 10 // large number
	suggestion := ""

	for _, cmd := range commands {
		// Compare only the command name part before first space (optional)
		cmdName := strings.ToLower(cmd.Name)
		// Optionally strip params: cmdName = strings.Split(cmdName, " ")[0]

		dist := levenshtein.ComputeDistance(input, cmdName)
		if dist < minDistance {
			minDistance = dist
			suggestion = cmd.Name
		}
	}

	// Threshold for suggestion
	if minDistance <= 3 && suggestion != "" {
		return suggestion
	}
	return ""
}