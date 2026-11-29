package shell

import (
	"strings"
	"unicode"
)

// DefaultCompleter provides readline auto-completion for MemoraDB shell commands,
// live store names, and keys in the active store.
type DefaultCompleter struct {
	Session *Session
}

func (c *DefaultCompleter) Do(line []rune, pos int) ([][]rune, int) {
	if pos > len(line) {
		pos = len(line)
	}
	trimmed := strings.TrimLeft(string(line[:pos]), " ")
	if trimmed == "" {
		return toRunes([]string{
			".HELP", "CLS", "CREATE STORE", "USE", "UNUSE", "DROP STORE", "RENAME",
			"SHOW STORES", "CURRENT STORE", "SET", "GET", "UPDATE", "DELETE",
			"LIST ALL", "SEARCH", "SNAPSHOT", "TRASH", "EXPORT", "MODE", "QUIT",
		}), 0
	}

	trailingSpace := strings.HasSuffix(trimmed, " ")
	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return nil, 0
	}

	first := strings.ToUpper(fields[0])
	if len(fields) == 1 && !trailingSpace {
		top := []string{
			".HELP", "HELP", "CLS", "PING", "CREATE", "USE", "UNUSE", "DROP",
			"RENAME", "SHOW", "CURRENT", "SET", "GET", "UPDATE", "DELETE",
			"LIST", "SEARCH", "SNAPSHOT", "TRASH", "EXPORT", "CHANGE", "MODE", "QUIT",
		}
		return suggestSuffix(fields[0], top), 0
	}

	subCmds := map[string][]string{
		"CREATE":   {"STORE"},
		"DROP":     {"STORE"},
		"RENAME":   {"STORE", "KEY"},
		"SHOW":     {"STORES", "USER"},
		"CURRENT":  {"STORE", "USER"},
		"LIST":     {"ALL"},
		"SNAPSHOT": {"CREATE", "LIST", "ROLLBACK", "RESTORE", "DELETE"},
		"TRASH":    {"LIST", "RESTORE", "DELETE", "EMPTY"},
		"EXPORT":   {"JSON", "CSV", "YAML", "MARKDOWN", "HTML", "SQLITE"},
		"CHANGE":   {"USERNAME", "PASSWORD"},
		"MODE":     {"DEFAULT", "SCRIPT"},
	}

	if len(fields) == 1 && trailingSpace {
		if first == "USE" && c.Session != nil {
			if stores, err := c.Session.db.ListStores(); err == nil {
				return toRunes(append(stores, ":memory:")), 0
			}
		}
		if (first == "GET" || first == "UPDATE" || first == "DELETE") && c.Session != nil && c.Session.activeStore != nil {
			return toRunes(c.Session.activeStore.Keys()), 0
		}
		if opts, ok := subCmds[first]; ok {
			return toRunes(opts), 0
		}
		return nil, 0
	}

	if len(fields) == 2 && !trailingSpace {
		if first == "USE" && c.Session != nil {
			if stores, err := c.Session.db.ListStores(); err == nil {
				return suggestExactSuffix(fields[1], append(stores, ":memory:")), 0
			}
		}
		if (first == "GET" || first == "UPDATE" || first == "DELETE") && c.Session != nil && c.Session.activeStore != nil {
			return suggestExactSuffix(fields[1], c.Session.activeStore.Keys()), 0
		}
		if opts, ok := subCmds[first]; ok {
			return suggestSuffix(fields[1], opts), 0
		}
		return nil, 0
	}

	if c.Session != nil && len(fields) >= 2 {
		second := strings.ToUpper(fields[1])
		prefix := ""
		if !trailingSpace {
			prefix = fields[len(fields)-1]
		}
		if (first == "DROP" || first == "RENAME") && second == "STORE" {
			if stores, err := c.Session.db.ListStores(); err == nil {
				if trailingSpace && len(fields) == 2 {
					return toRunes(stores), 0
				}
				if !trailingSpace && len(fields) == 3 {
					return suggestExactSuffix(prefix, stores), 0
				}
			}
		}
		if first == "RENAME" && second == "KEY" && c.Session.activeStore != nil {
			keys := c.Session.activeStore.Keys()
			if trailingSpace && len(fields) == 2 {
				return toRunes(keys), 0
			}
			if !trailingSpace && len(fields) == 3 {
				return suggestExactSuffix(prefix, keys), 0
			}
		}
	}

	return nil, 0
}

// LuaCompleter provides readline auto-completion for Lua scripting mode.
type LuaCompleter struct{}

func (c *LuaCompleter) Do(line []rune, pos int) ([][]rune, int) {
	if pos > len(line) {
		pos = len(line)
	}
	input := string(line[:pos])
	start := len(input)
	for start > 0 {
		r := rune(input[start-1])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			break
		}
		start--
	}
	word := input[start:]
	if word == "" {
		return nil, 0
	}

	funcs := []string{
		"help", "ping", "cls", "create_store", "use", "use_store", "unuse", "unuse_store",
		"drop_store", "drop", "rename_store", "show_stores", "current_store",
		"set", "get", "update", "delete", "delete_key", "rename_key", "list_all", "search",
		"snapshot_create", "snapshot_list", "snapshot_rollback", "snapshot_restore", "snapshot_delete",
		"trash_list", "trash_restore", "trash_delete", "trash_empty",
		"export_json", "export_csv", "export_yaml", "export_markdown", "export_html", "export_sqlite",
		"show_user", "change_username",
	}
	return suggestExactSuffix(word, funcs), 0
}

func toRunes(items []string) [][]rune {
	out := make([][]rune, len(items))
	for i, s := range items {
		out[i] = []rune(s)
	}
	return out
}

func suggestExactSuffix(prefix string, options []string) [][]rune {
	var out [][]rune
	for _, opt := range options {
		if strings.HasPrefix(opt, prefix) && len(opt) > len(prefix) {
			out = append(out, []rune(opt[len(prefix):]))
		}
	}
	return out
}

func suggestSuffix(prefix string, options []string) [][]rune {
	upperPrefix := strings.ToUpper(prefix)
	isLower := prefix != "" && prefix == strings.ToLower(prefix)
	var out [][]rune
	for _, opt := range options {
		if strings.HasPrefix(strings.ToUpper(opt), upperPrefix) && len(opt) > len(prefix) {
			suffix := opt[len(prefix):]
			if isLower {
				suffix = strings.ToLower(suffix)
			}
			out = append(out, []rune(suffix))
		}
	}
	return out
}
