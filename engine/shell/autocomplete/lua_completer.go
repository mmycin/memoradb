package autocomplete

import (
	"strings"
	"unicode"
)

type LuaCompleter struct{}

func (c *LuaCompleter) Do(line []rune, pos int) ([][]rune, int) {
	input := string(line)
	trimmed := strings.TrimLeft(input, " ")
	
	// Handle empty input
	if len(trimmed) == 0 {
		return [][]rune{}, 0
	}

	suggestions := [][]rune{}

	// Lua functions available in the shell
	luaFunctions := []string{
		"help", "ping", "cls", "change_password", "change_username", "show_stores", 
		"show_user", "use", "use_store", "unuse", "unuse_store", "create_store", 
		"drop_store", "set", "get", "update", "rename_store", "rename_key", 
		"delete_key", "list_all", "export_csv", "export_json", "export_markdown", 
		"export_yaml", "export_html", "export_sqlite",
	}

	// Find the current word being typed
	currentWord := c.getCurrentWord(trimmed, pos)
	
	// Check if we're in the middle of typing a function name
	if c.isTypingFunction(trimmed, pos) {
		return c.casePreserveSuggest(currentWord, luaFunctions)
	}

	return suggestions, 0
}

// getCurrentWord extracts the current word being typed at the cursor position
func (c *LuaCompleter) getCurrentWord(input string, pos int) string {
	if pos > len(input) {
		pos = len(input)
	}

	// Find the start of the current word
	start := pos
	for start > 0 {
		char := input[start-1]
		if !unicode.IsLetter(rune(char)) && char != '_' {
			break
		}
		start--
	}

	// Find the end of the current word
	end := pos
	for end < len(input) {
		char := input[end]
		if !unicode.IsLetter(rune(char)) && char != '_' {
			break
		}
		end++
	}

	return input[start:end]
}

// isTypingFunction determines if the cursor is positioned to complete a function name
func (c *LuaCompleter) isTypingFunction(input string, pos int) bool {
	if pos > len(input) {
		pos = len(input)
	}

	// Look backwards from cursor to see if we're typing a function name
	i := pos - 1
	for i >= 0 {
		char := input[i]
		if unicode.IsLetter(rune(char)) || char == '_' {
			i--
			continue
		}
		// If we hit a non-identifier character, check what it is
		if char == '(' || char == ' ' || char == '\t' || char == '\n' {
			// We might be starting a new function call
			break
		}
		// If we hit something else (like operators), we're not typing a function
		return false
	}

	// Check if we're at the start of input or after whitespace/opening parentheses
	if i < 0 {
		return true // Start of input
	}

	char := input[i]
	return char == ' ' || char == '\t' || char == '\n' || char == '(' || char == ',' || char == '='
}

// casePreserveSuggest returns suffix completions preserving the input casing
func (c *LuaCompleter) casePreserveSuggest(current string, options []string) ([][]rune, int) {
	var out [][]rune
	curRunes := []rune(current)
	curLen := len(curRunes)
	curLower := strings.ToLower(current)

	for _, opt := range options {
		optLower := strings.ToLower(opt)
		if strings.HasPrefix(optLower, curLower) {
			optRunes := []rune(opt)
			if curLen < len(optRunes) {
				suffixRunes := optRunes[curLen:]
				// Apply the same case pattern as the input
				adjustedSuffix := c.applyCasePattern(curRunes, suffixRunes)
				out = append(out, adjustedSuffix)
			} else {
				out = append(out, []rune{})
			}
		}
	}
	return out, 0
}

// applyCasePattern applies the case pattern from input to the suffix
func (c *LuaCompleter) applyCasePattern(input []rune, suffix []rune) []rune {
	if len(input) == 0 {
		return suffix
	}

	result := make([]rune, len(suffix))
	
	// Determine the case pattern from the input
	isAllUpper := true
	isAllLower := true
	
	for _, r := range input {
		if unicode.IsLetter(r) {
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