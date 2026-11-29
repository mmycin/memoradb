package shell

import (
	"sort"
	"strings"

	"github.com/agnivade/levenshtein"
)

type suggestion struct {
	name string
	dist int
}

// Suggest returns up to limit closest matching command templates for an unrecognized input.
// It never executes any suggested command automatically.
func Suggest(input string, limit int) []string {
	input = strings.ToLower(strings.TrimSpace(input))
	if input == "" || limit <= 0 {
		return nil
	}

	inputWords := strings.Fields(input)
	var matches []suggestion

	for _, cmd := range Commands {
		// Compare against the command verb prefix (tokens before <...> or [...])
		verb := commandVerb(cmd.Name)
		verbLower := strings.ToLower(verb)

		dist := levenshtein.ComputeDistance(input, verbLower)
		if len(inputWords) > 0 {
			verbWords := strings.Fields(verbLower)
			prefixLen := len(verbWords)
			if len(inputWords) < prefixLen {
				prefixLen = len(inputWords)
			}
			inputPrefix := strings.Join(inputWords[:prefixLen], " ")
			if d := levenshtein.ComputeDistance(inputPrefix, verbLower); d < dist {
				dist = d
			}
		}

		maxDist := 2
		if len(verbLower) > 8 {
			maxDist = 3
		}
		if strings.HasPrefix(verbLower, input) || dist <= maxDist {
			matches = append(matches, suggestion{name: cmd.Name, dist: dist})
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].dist != matches[j].dist {
			return matches[i].dist < matches[j].dist
		}
		return matches[i].name < matches[j].name
	})

	if len(matches) > limit {
		matches = matches[:limit]
	}
	out := make([]string, len(matches))
	for i, m := range matches {
		out[i] = m.name
	}
	return out
}

func commandVerb(template string) string {
	parts := strings.Fields(template)
	var verb []string
	for _, p := range parts {
		if strings.HasPrefix(p, "<") || strings.HasPrefix(p, "[") {
			break
		}
		verb = append(verb, p)
	}
	return strings.Join(verb, " ")
}
