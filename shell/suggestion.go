package shell

import (
	"strings"

	"github.com/agnivade/levenshtein"
	"github.com/mmycin/memoradb/commands"
)

// SuggestCommand returns a suggested command based on the input command.
func SuggestCommand(input string) string {
	commands := commands.Commands
	input = strings.ToLower(strings.TrimSpace(input))
	if input == "" {
		return ""
	}

	inputWords := strings.Fields(input)
	minDistance := 3 // Fixed threshold for acceptable suggestions
	suggestion := ""

	for _, cmd := range commands {
		cmdName := strings.ToLower(cmd.Name)
		cmdWords := strings.Fields(cmdName)
		
		// Compare the first word of the input with the first word of the command
		if len(inputWords) > 0 && len(cmdWords) > 0 {
			firstWordDist := levenshtein.ComputeDistance(inputWords[0], cmdWords[0])
			// For multi-word commands, also consider the full command
			fullDist := levenshtein.ComputeDistance(input, cmdName)

			// Suggest if either the first word is close or the full command is close
			if firstWordDist <= 1 || (fullDist <= minDistance && len(inputWords) <= len(cmdWords)+1) {
				if suggestion == "" || fullDist < levenshtein.ComputeDistance(input, strings.ToLower(suggestion)) {
					suggestion = cmd.Name
				}
			}
		}
	}

	return suggestion
}