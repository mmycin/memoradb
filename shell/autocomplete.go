package shell

import (
	"strings"
	"unicode"
)

type Completer struct{}

func (c *Completer) Do(line []rune, pos int) ([][]rune, int) {
	input := string(line)
	trimmed := strings.TrimLeft(input, " ")
	fields := strings.Fields(trimmed)

	suggestions := [][]rune{}

	baseCmds := []string{
		".HELP", "CLS", "GET", "SET", "UPDATE", "DELETE", "DROP",
		"CHANGE", "CREATE", "USE", "LIST", "UNUSE", "SHOW", "QUIT", "MODE",
	}
	subCmds := map[string][]string{
		"CHANGE": {"USERNAME", "PASSWORD"},
		"CREATE": {"STORE"},
		"SHOW":   {"USER", "STORES"},
		"MODE":   {"DEFAULT", "SCRIPT"},
		"LIST":   {"ALL"},
	}

	if len(fields) == 0 {
		return c.casePreserveSuggest(trimmed, baseCmds)
	}

	first := fields[0]
	rest := ""
	if len(fields) > 1 {
		rest = fields[1]
	}

	// Autocomplete first word if not ended with space
	if len(fields) == 1 && !strings.HasSuffix(trimmed, " ") {
		return c.casePreserveSuggest(first, baseCmds)
	}

	// Autocomplete second word if first word matches a subcommand key
	if len(fields) >= 2 {
		upperFirst := strings.ToUpper(first)
		if options, ok := subCmds[upperFirst]; ok {
			return c.casePreserveSuggest(rest, options)
		}
	}

	return suggestions, 0
}

// casePreserveSuggest returns suffix completions preserving the input casing
func (c *Completer) casePreserveSuggest(current string, options []string) ([][]rune, int) {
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
			} else {
				out = append(out, []rune{})
			}
		}
	}
	return out, 0
}

// applyCasePattern applies the case pattern from input to the suffix
func (c *Completer) applyCasePattern(input []rune, suffix []rune) []rune {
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