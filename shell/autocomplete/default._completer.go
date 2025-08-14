package autocomplete

import (
	"strings"
	"unicode"

	"github.com/mmycin/memoradb/engine/commands"
)

type DefaultCompleter struct{}

func (c *DefaultCompleter) Do(line []rune, pos int) ([][]rune, int) {
	input := string(line)
	trimmed := strings.TrimLeft(input, " ")
	
	// Handle empty input
	if len(trimmed) == 0 {
		return c.getAllBasicCommands(), 0
	}

	fields := strings.Fields(trimmed)

	// Enhanced command definitions with more comprehensive coverage
	baseCmdSet := make(map[string]struct{})

	for _, cmd := range commands.Commands {
		parts := strings.Fields(cmd.Name)
		if len(parts) > 0 {
			baseCmdSet[parts[0]] = struct{}{}
		}
	}

	// Convert the set to a slice
	var baseCmds []string
	for cmd := range baseCmdSet {
		baseCmds = append(baseCmds, cmd)
	}

	// Handle different completion scenarios
	switch len(fields) {
	case 0:
		return c.getAllBasicCommands(), 0
		
	case 1:
		// Completing the first command
		if !strings.HasSuffix(trimmed, " ") {
			return c.casePreserveSuggest(fields[0], baseCmds)
		}
		// First command is complete, suggest second level
		return c.getSecondLevelSuggestions(strings.ToUpper(fields[0])), 0
		
	case 2:
		// Completing the second argument
		if !strings.HasSuffix(trimmed, " ") {
			return c.getSecondLevelCompletion(strings.ToUpper(fields[0]), fields[1])
		}
		// Second argument is complete, suggest third level if available
		return c.getThirdLevelSuggestions(strings.ToUpper(fields[0]), strings.ToUpper(fields[1])), 0
		
	case 3:
		// Completing the third argument
		if !strings.HasSuffix(trimmed, " ") {
			return c.getThirdLevelCompletion(strings.ToUpper(fields[0]), strings.ToUpper(fields[1]), fields[2])
		}
		
	default:
		// For commands with more than 3 parts, provide contextual help
		return c.getContextualSuggestions(fields), 0
	}

	return [][]rune{}, 0
}

// getAllBasicCommands returns all basic commands as suggestions
func (c *DefaultCompleter) getAllBasicCommands() [][]rune {
	baseCmds := []string{
		".HELP", "CLS", "GET", "SET", "UPDATE", "DELETE", "DROP",
		"CHANGE", "CREATE", "USE", "LIST", "UNUSE", "SHOW", "QUIT", 
		"EXIT", "MODE", "RENAME", "CLEAR",
	}
	
	var out [][]rune
	for _, cmd := range baseCmds {
		out = append(out, []rune(cmd))
	}
	return out
}

// getSecondLevelSuggestions returns suggestions for second level commands
func (c *DefaultCompleter) getSecondLevelSuggestions(firstCmd string) [][]rune {
	subCmds := map[string][]string{
		"CHANGE": {"USERNAME", "PASSWORD"},
		"CREATE": {"STORE"},
		"SHOW":   {"USER", "STORES", "CURRENT"},
		"MODE":   {"DEFAULT", "SCRIPT", "LUA"},
		"LIST":   {"ALL", "KEYS", "STORES"},
		"DROP":   {"STORE", "KEY"},
		"RENAME": {"STORE", "KEY"},
		"DELETE": {"KEY"},
		"UNUSE":  {"STORE"},
		"CURRENT": {"STORE", "USER"},
	}
	
	if options, exists := subCmds[firstCmd]; exists {
		var out [][]rune
		for _, opt := range options {
			out = append(out, []rune(opt))
		}
		return out
	}
	return [][]rune{}
}

// getSecondLevelCompletion provides completion for second level arguments
func (c *DefaultCompleter) getSecondLevelCompletion(firstCmd, secondArg string) ([][]rune, int) {
	subCmds := map[string][]string{
		"CHANGE": {"USERNAME", "PASSWORD"},
		"CREATE": {"STORE"},
		"SHOW":   {"USER", "STORES", "CURRENT"},
		"MODE":   {"DEFAULT", "SCRIPT", "LUA"},
		"LIST":   {"ALL", "KEYS", "STORES"},
		"DROP":   {"STORE", "KEY"},
		"RENAME": {"STORE", "KEY"},
		"DELETE": {"KEY"},
		"UNUSE":  {"STORE"},
		"CURRENT": {"STORE", "USER"},
		"EXPORT": {"CSV", "JSON", "MARKDOWN", "YAML", "HTML", "SQLITE"},
	}
	
	if options, exists := subCmds[firstCmd]; exists {
		return c.casePreserveSuggest(secondArg, options)
	}
	return [][]rune{}, 0
}

// getThirdLevelSuggestions returns suggestions for third level commands
func (c *DefaultCompleter) getThirdLevelSuggestions(firstCmd, secondCmd string) [][]rune {
	// For commands that expect user input (like store names, usernames, etc.)
	// we can provide helpful hints or common patterns
	
	switch firstCmd {
	case "RENAME":
		switch secondCmd {
		case "STORE", "KEY":
			// These expect user-defined names, so we provide helpful hints
			return [][]rune{[]rune("<current_name>")}
		}
	case "DROP":
		switch secondCmd {
		case "STORE":
			return [][]rune{[]rune("<store_name>")}
		}
	case "CREATE":
		switch secondCmd {
		case "STORE":
			return [][]rune{[]rune("<store_name>")}
		}
	}
	
	return [][]rune{}
}

// getThirdLevelCompletion provides completion for third level arguments
func (c *DefaultCompleter) getThirdLevelCompletion(firstCmd, secondCmd, thirdArg string) ([][]rune, int) {
	// This would typically integrate with the actual database to provide
	// real store names, keys, etc. For now, we provide generic suggestions
	
	suggestions := []string{}
	
	switch firstCmd {
	case "RENAME":
		switch secondCmd {
		case "STORE", "KEY":
			// In a real implementation, this would query existing stores/keys
			suggestions = []string{"<current_name>"}
		}
	case "USE":
		// In a real implementation, this would query existing stores
		suggestions = []string{"<store_name>"}
	}
	
	if len(suggestions) > 0 {
		return c.casePreserveSuggest(thirdArg, suggestions)
	}
	
	return [][]rune{}, 0
}

// getContextualSuggestions provides context-aware suggestions for complex commands
func (c *DefaultCompleter) getContextualSuggestions(fields []string) [][]rune {
	if len(fields) < 2 {
		return [][]rune{}
	}
	
	firstCmd := strings.ToUpper(fields[0])
	secondCmd := strings.ToUpper(fields[1])
	
	// Provide contextual help based on command structure
	switch firstCmd {
	case "RENAME":
		switch secondCmd {
		case "STORE":
			if len(fields) == 3 {
				return [][]rune{[]rune("<new_name>")}
			}
		case "KEY":
			if len(fields) == 3 {
				return [][]rune{[]rune("<new_key>")}
			}
		}
	case "SET", "UPDATE":
		if len(fields) == 2 {
			return [][]rune{[]rune("<value>")}
		}
	}
	
	return [][]rune{}
}

// casePreserveSuggest returns suffix completions preserving the input casing
func (c *DefaultCompleter) casePreserveSuggest(current string, options []string) ([][]rune, int) {
	var out [][]rune
	curRunes := []rune(current)
	curLen := len(curRunes)
	curUpper := strings.ToUpper(current)

	for _, opt := range options {
		optUpper := strings.ToUpper(opt)
		if strings.HasPrefix(optUpper, curUpper) {
			optRunes := []rune(opt)
			if curLen < len(optRunes) {
				suffixRunes := optRunes[curLen:]
				// Apply the same case pattern as the input
				adjustedSuffix := c.applyCasePattern(curRunes, suffixRunes)
				out = append(out, adjustedSuffix)
			} else if curLen == len(optRunes) {
				// Exact match - suggest space or completion indicator
				out = append(out, []rune{})
			}
		}
	}
	return out, 0
}

// applyCasePattern applies the case pattern from input to the suffix
func (c *DefaultCompleter) applyCasePattern(input []rune, suffix []rune) []rune {
	if len(input) == 0 {
		return suffix
	}

	result := make([]rune, len(suffix))
	
	// Determine the case pattern from the input
	isAllUpper := true
	isAllLower := true
	isFirstUpper := false
	
	for i, r := range input {
		if unicode.IsLetter(r) {
			if i == 0 && unicode.IsUpper(r) {
				isFirstUpper = true
			}
			if unicode.IsUpper(r) {
				isAllLower = false
			} else {
				isAllUpper = false
			}
		}
	}

	// Apply the pattern to the suffix
	for i, r := range suffix {
		if unicode.IsLetter(r) {
			if isAllUpper {
				result[i] = unicode.ToUpper(r)
			} else if isAllLower {
				result[i] = unicode.ToLower(r)
			} else if isFirstUpper && i == 0 {
				// Title case: first letter upper, rest lower
				result[i] = unicode.ToUpper(r)
			} else if isFirstUpper {
				result[i] = unicode.ToLower(r)
			} else {
				// Mixed case: preserve original case from option
				result[i] = r
			}
		} else {
			result[i] = r
		}
	}
	
	return result
}


// GetCommandHelp provides help text for commands (could be used by shell)
func (c *DefaultCompleter) GetCommandHelp(cmd string) string {
	helpText := map[string]string{
		"GET":           "GET <key> - Retrieve value for a key",
		"SET":           "SET <key> <value> - Set a key-value pair",
		"UPDATE":        "UPDATE <key> <value> - Update existing key with new value",
		"DELETE":        "DELETE KEY <key> - Delete a key",
		"USE":           "USE <store> - Select a store to work with",
		"CREATE":        "CREATE STORE <name> - Create a new store",
		"DROP":          "DROP STORE <name> | DROP KEY <key> - Delete store or key",
		"CHANGE":        "CHANGE USERNAME <name> | CHANGE PASSWORD - Change user settings",
		"RENAME":        "RENAME STORE <old> <new> | RENAME KEY <old> <new> - Rename store or key",
		"SHOW":          "SHOW USER | SHOW STORES | SHOW CURRENT - Display information",
		"LIST":          "LIST ALL | LIST KEYS | LIST STORES - List items",
		"MODE":          "MODE DEFAULT | MODE SCRIPT | MODE LUA - Change shell mode",
		"CLS":           "CLS - Clear screen",
		"QUIT":          "QUIT | EXIT - Exit the application",
		".HELP":         ".HELP - Show help information",
	}
	
	return helpText[strings.ToUpper(cmd)]
}