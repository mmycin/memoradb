package shell

import (
	"errors"
	"strings"
	"unicode"
)

var ErrUnterminatedQuote = errors.New("unterminated quote in command")

// Tokenize splits a shell command line into tokens, supporting single and double quotes
// with backslash escapes, and strips an optional trailing semicolon.
func Tokenize(input string) ([]string, error) {
	s := strings.TrimSpace(input)
	s = strings.TrimSuffix(s, ";")
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}

	var tokens []string
	var cur strings.Builder
	inToken := false
	var quote rune

	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		r := runes[i]

		if quote != 0 {
			if r == '\\' && quote == '"' && i+1 < len(runes) {
				next := runes[i+1]
				if next == '"' || next == '\\' || next == 'n' || next == 't' {
					switch next {
					case 'n':
						cur.WriteRune('\n')
					case 't':
						cur.WriteRune('\t')
					default:
						cur.WriteRune(next)
					}
					i++
					continue
				}
			}
			if r == quote {
				quote = 0
				continue
			}
			cur.WriteRune(r)
			continue
		}

		if r == '"' || r == '\'' {
			quote = r
			inToken = true
			continue
		}

		if unicode.IsSpace(r) {
			if inToken {
				tokens = append(tokens, cur.String())
				cur.Reset()
				inToken = false
			}
			continue
		}

		if r == '\\' && i+1 < len(runes) {
			cur.WriteRune(runes[i+1])
			inToken = true
			i++
			continue
		}

		cur.WriteRune(r)
		inToken = true
	}

	if quote != 0 {
		return nil, ErrUnterminatedQuote
	}
	if inToken {
		tokens = append(tokens, cur.String())
	}
	return tokens, nil
}

// ParseKVArgs parses arguments for SET / UPDATE, supporting both
// "SET key = value" and "SET key value" (including multi-word unquoted values).
func ParseKVArgs(args []string) (key, value string, err error) {
	if len(args) < 2 {
		return "", "", errors.New("usage: <key> [=] <value>")
	}
	key = args[0]
	rest := args[1:]
	if rest[0] == "=" {
		if len(rest) < 2 {
			return "", "", errors.New("missing value after '='")
		}
		rest = rest[1:]
	} else if strings.HasPrefix(key, "=") || strings.HasSuffix(key, "=") {
		// Handle "key=value" if someone wrote it without spaces
		if idx := strings.Index(key, "="); idx > 0 {
			valPart := key[idx+1:]
			key = key[:idx]
			if valPart != "" {
				rest = append([]string{valPart}, rest...)
			}
		}
	}
	return key, strings.Join(rest, " "), nil
}
