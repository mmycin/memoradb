package shell

import (
	"strings"

	"github.com/agnivade/levenshtein"
	"github.com/mmycin/memoradb/engine/commands"
)

// AutocorrectResult holds the result of autocorrection
type AutocorrectResult struct {
	Suggestion   string
	IsMultiWord  bool
	Confidence   int // Lower is better (0 = exact match, higher = more distant)
}

// Autocorrect returns a suggested command based on the input command.
func Autocorrect(input string) string {
	result := AutocorrectAdvanced(input)
	return result.Suggestion
}

// AutocorrectAdvanced returns detailed autocorrection information
func AutocorrectAdvanced(input string) AutocorrectResult {
	commandsList := commands.Commands
	input = strings.ToLower(strings.TrimSpace(input))
	if input == "" {
		return AutocorrectResult{}
	}

	inputWords := strings.Fields(input)
	minDistance := 999
	bestSuggestion := ""
	isMultiWord := false
	bestConfidence := 999

	// First pass: Look for exact matches (case-insensitive)
	for _, cmd := range commandsList {
		cmdName := strings.ToLower(cmd.Name)
		if input == cmdName {
			return AutocorrectResult{
				Suggestion:  cmd.Name,
				IsMultiWord: len(strings.Fields(cmd.Name)) > 1,
				Confidence:  0,
			}
		}
	}

	// Second pass: Look for close matches using various strategies
	for _, cmd := range commandsList {
		cmdName := strings.ToLower(cmd.Name)
		cmdWords := strings.Fields(cmdName)
		
		// Strategy 1: Compare full command strings
		fullDistance := levenshtein.ComputeDistance(input, cmdName)
		
		// Strategy 2: Compare first words (for commands that start similarly)
		firstWordDistance := 999
		if len(inputWords) > 0 && len(cmdWords) > 0 {
			firstWordDistance = levenshtein.ComputeDistance(inputWords[0], cmdWords[0])
		}

		// Strategy 3: Word-by-word comparison for multi-word commands
		wordByWordDistance := calculateWordByWordDistance(inputWords, cmdWords)

		// Strategy 4: Partial matching - check if input is a prefix of command
		prefixMatch := strings.HasPrefix(cmdName, input)
		
		// Strategy 5: Contains matching - check if command contains all input words
		containsMatch := commandContainsAllWords(cmdWords, inputWords)

		// Determine the best distance and confidence
		currentDistance := minInt(fullDistance, minInt(firstWordDistance, wordByWordDistance))
		
		// Bonus for prefix matches
		if prefixMatch {
			currentDistance = minInt(currentDistance, len(cmdName)-len(input))
		}
		
		// Bonus for contains matches
		if containsMatch {
			currentDistance = minInt(currentDistance, 1)
		}

		// Update best suggestion based on multiple criteria
		shouldUpdate := false
		
		if currentDistance < minDistance {
			shouldUpdate = true
		} else if currentDistance == minDistance {
			// Prefer shorter commands when distances are equal
			if len(cmdName) < len(bestSuggestion) {
				shouldUpdate = true
			} else if len(cmdName) == len(bestSuggestion) {
				// Prefer exact word count matches
				if abs(len(cmdWords)-len(inputWords)) < abs(len(strings.Fields(bestSuggestion))-len(inputWords)) {
					shouldUpdate = true
				}
			}
		}

		// Apply thresholds for acceptable suggestions
		maxAcceptableDistance := calculateMaxAcceptableDistance(input, cmdName)
		
		if shouldUpdate && currentDistance <= maxAcceptableDistance {
			minDistance = currentDistance
			bestSuggestion = cmd.Name
			isMultiWord = len(cmdWords) > 1
			bestConfidence = currentDistance
		}
	}

	return AutocorrectResult{
		Suggestion:  bestSuggestion,
		IsMultiWord: isMultiWord,
		Confidence:  bestConfidence,
	}
}

// IsValidCommand checks if a command exists (exact match, case-insensitive)
func IsValidCommand(input string) bool {
	commands := commands.Commands
	input = strings.ToLower(strings.TrimSpace(input))
	
	for _, cmd := range commands {
		if input == strings.ToLower(cmd.Name) {
			return true
		}
	}
	return false
}

// GetSimilarCommands returns multiple similar commands for better user experience
func GetSimilarCommands(input string, limit int) []AutocorrectResult {
	commands := commands.Commands
	input = strings.ToLower(strings.TrimSpace(input))
	if input == "" {
		return []AutocorrectResult{}
	}

	var results []AutocorrectResult
	inputWords := strings.Fields(input)

	for _, cmd := range commands {
		cmdName := strings.ToLower(cmd.Name)
		cmdWords := strings.Fields(cmdName)
		
		fullDistance := levenshtein.ComputeDistance(input, cmdName)
		wordByWordDistance := calculateWordByWordDistance(inputWords, cmdWords)
		
		distance := minInt(fullDistance, wordByWordDistance)
		maxAcceptable := calculateMaxAcceptableDistance(input, cmdName)
		
		if distance <= maxAcceptable {
			results = append(results, AutocorrectResult{
				Suggestion:  cmd.Name,
				IsMultiWord: len(cmdWords) > 1,
				Confidence:  distance,
			})
		}
	}

	// Sort by confidence (lower is better)
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[i].Confidence > results[j].Confidence {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	// Limit results
	if len(results) > limit {
		results = results[:limit]
	}

	return results
}

// Helper functions

func calculateWordByWordDistance(inputWords, cmdWords []string) int {
	if len(inputWords) == 0 || len(cmdWords) == 0 {
		return 999
	}

	totalDistance := 0
	maxLen := maxInt(len(inputWords), len(cmdWords))
	
	for i := 0; i < maxLen; i++ {
		if i >= len(inputWords) {
			totalDistance += len(cmdWords[i]) // penalty for missing input words
		} else if i >= len(cmdWords) {
			totalDistance += len(inputWords[i]) // penalty for extra input words
		} else {
			totalDistance += levenshtein.ComputeDistance(inputWords[i], cmdWords[i])
		}
	}
	
	return totalDistance
}

func commandContainsAllWords(cmdWords, inputWords []string) bool {
	for _, inputWord := range inputWords {
		found := false
		for _, cmdWord := range cmdWords {
			if strings.Contains(cmdWord, inputWord) || levenshtein.ComputeDistance(inputWord, cmdWord) <= 1 {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func calculateMaxAcceptableDistance(input, command string) int {
	inputLen := len(input)
	cmdLen := len(command)
	
	// Dynamic threshold based on length
	if inputLen <= 3 {
		return 1 // Very short inputs need to be very close
	} else if inputLen <= 6 {
		return 2
	} else {
		return minInt(3, maxInt(inputLen/3, cmdLen/4))
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}