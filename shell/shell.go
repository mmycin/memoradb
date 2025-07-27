package shell

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/chzyer/readline"
	"github.com/fatih/color"
	"github.com/mmycin/memoradb/commands"
	"github.com/mmycin/memoradb/shell/autocomplete"
	"github.com/mmycin/memoradb/utils"
)

// StartShellSession runs the interactive shell session.
func StartShellSession() {
	// Initialize Lua bindings once
	InitLua()

	rl, err := readline.NewEx(&readline.Config{
		Prompt:            "memora > ",
		HistoryFile:       ".data/" + utils.Encode(".history"),
		HistoryLimit:      300,
		HistorySearchFold: false,
		AutoComplete:      &autocomplete.DefaultCompleter{},
		InterruptPrompt:   "^C",
		EOFPrompt:         "exit",
	})
	if err != nil {
		panic(err)
	}
	defer rl.Close()

	// Capture interrupt (Ctrl+C) to gracefully terminate
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\nReceived interrupt signal.")
		Terminate()
	}()

	for {
		line, err := rl.Readline()
		if err != nil {
			Terminate()
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		command := strings.TrimSuffix(line, ";")
		command = strings.TrimSpace(command)

		// Handle quit commands
		if strings.EqualFold(command, "quit") || strings.EqualFold(command, ".quit") {
			Terminate()
		}

		// Handle shell modes
		if strings.EqualFold(command, "mode default") {
			fmt.Println("Default mode set.")
			rl.SetPrompt("memora> ")
			rl.Config.AutoComplete = &autocomplete.DefaultCompleter{}
			continue
		}

		if strings.EqualFold(command, "mode script") {
			fmt.Println("Script mode set. Type Lua commands. Use `exit` to leave.")
			rl.SetPrompt("(script) memora> ")
			rl.Config.AutoComplete = &autocomplete.LuaCompleter{}
			rl.Config.HistoryFile = utils.Encode(".data/" + utils.Encode(".lua_history"))
			rl.Config.InterruptPrompt = "^C"
			rl.Config.EOFPrompt = "exit"
			for {
				scriptLine, err := rl.Readline()
				if err != nil {
					break
				}
				go func() {
					<-sigChan
					fmt.Println("\nReceived interrupt signal.")
					Terminate()
				}()

				scriptLine = strings.TrimSpace(scriptLine)
				if scriptLine == "exit" {
					break
				}

				LuaShell(scriptLine)
			}
			rl.SetPrompt("memora> ")
			rl.Config.AutoComplete = &autocomplete.DefaultCompleter{}
			continue
		}

		// Process the command with enhanced autocorrection
		handleCommand(command)
	}
}

// handleCommand processes a single command with intelligent autocorrection
func handleCommand(command string) {
	command = strings.TrimSpace(command)
	if command == "" {
		return
	}

	// First, check if it's a valid command (exact match)
	if isValidCommand(command) {
		executeValidCommand(command)
		return
	}

	// If not valid, try autocorrection
	autocorrectResult := AutocorrectAdvanced(command)

	if autocorrectResult.Suggestion != "" {
		handleAutocorrectSuggestion(command, autocorrectResult)
	} else {
		handleUnknownCommand(command)
	}
}

// isValidCommand checks if a command exists (exact match, case-insensitive)
func isValidCommand(input string) bool {
	input = strings.ToUpper(strings.TrimSpace(input))

	for _, cmd := range commands.Commands {
		cmdName := strings.ToUpper(cmd.Name)

		// Check for exact match or structural match
		if input == cmdName || matchesCommandStructure(input, cmdName) {
			return true
		}
	}
	return false
}

// executeValidCommand executes a known valid command
func executeValidCommand(command string) {
	// Normalize the command to match against the command list
	normalizedCommand := strings.ToUpper(strings.TrimSpace(command))
	commandList := strings.Fields(command)

	// Find the exact command match from the Commands list
	for _, cmd := range commands.Commands {
		cmdName := strings.ToUpper(cmd.Name)

		// For commands with parameters, compare only the command structure
		if matchesCommandStructure(normalizedCommand, cmdName) {
			if len(commandList) > 1 {
				EvalMulti(commandList)
			} else {
				Eval(command)
			}
			return
		}
	}

	// Fallback to original logic if no exact match found
	if len(commandList) > 1 {
		EvalMulti(commandList)
	} else {
		Eval(command)
	}
}

// matchesCommandStructure checks if user input matches a command structure
func matchesCommandStructure(userInput, commandTemplate string) bool {
	userParts := strings.Fields(userInput)
	templateParts := strings.Fields(commandTemplate)

	// Handle exact matches first
	if userInput == commandTemplate {
		return true
	}

	// For commands like "GET key", "SET key = value", check if structure matches
	if len(userParts) == 0 || len(templateParts) == 0 {
		return false
	}

	// Check if the command starts match
	if userParts[0] != templateParts[0] {
		return false
	}

	// Handle different command patterns
	switch templateParts[0] {
	case "GET":
		return len(userParts) >= 2 && len(templateParts) >= 2
	case "SET", "UPDATE":
		// Allow both "SET key value" and "SET key = value" formats
		return len(userParts) >= 3 && len(templateParts) >= 4
	case "DELETE", "DROP", "USE", "UNUSE":
		return len(userParts) >= 2 && len(templateParts) >= 2
	case "CREATE":
		return len(userParts) >= 3 && len(templateParts) >= 3 &&
			strings.ToUpper(userParts[1]) == templateParts[1] // "STORE"
	case "CHANGE":
		return len(userParts) >= 2 && len(templateParts) >= 2 &&
			(strings.ToUpper(userParts[1]) == "PASSWORD" || strings.ToUpper(userParts[1]) == "USERNAME")
	case "SHOW":
		return len(userParts) >= 2 && len(templateParts) >= 2 &&
			(strings.ToUpper(userParts[1]) == "STORES" || strings.ToUpper(userParts[1]) == "USER")
	case "LIST":
		return len(userParts) >= 2 && len(templateParts) >= 2 &&
			strings.ToUpper(userParts[1]) == "ALL"
	case "MODE":
		return len(userParts) >= 2 && len(templateParts) >= 2 &&
			(strings.ToUpper(userParts[1]) == "DEFAULT" || strings.ToUpper(userParts[1]) == "SCRIPT")
	case ".HELP", "CLS", "QUIT":
		return len(userParts) == 1 && len(templateParts) == 1
	default:
		// For other commands, do basic structural comparison
		return len(userParts) >= len(templateParts)-countParameterPlaceholders(templateParts)
	}
}

// countParameterPlaceholders counts how many parameter placeholders are in the template
func countParameterPlaceholders(templateParts []string) int {
	count := 0
	for _, part := range templateParts {
		if isParameterPlaceholder(part) {
			count++
		}
	}
	return count
}

// isParameterPlaceholder checks if a word is a parameter placeholder
func isParameterPlaceholder(word string) bool {
	placeholders := []string{"key", "value", "store_name", "="}
	word = strings.ToLower(word)

	for _, placeholder := range placeholders {
		if word == placeholder {
			return true
		}
	}

	return false
}

// handleAutocorrectSuggestion deals with autocorrected command suggestions
func handleAutocorrectSuggestion(originalCommand string, result AutocorrectResult) {
	// Different handling based on confidence level
	switch {
	case result.Confidence == 0:
		// Exact match (shouldn't happen here, but just in case)
		executeValidCommand(result.Suggestion)

	case result.Confidence == 1:
		// Very close match - execute with a gentle notification
		fmt.Printf("%s (auto-corrected from '%s')\n",
			color.YellowString("→ %s", result.Suggestion),
			originalCommand)
		executeValidCommand(result.Suggestion)

	case result.Confidence <= 2:
		// Close match - ask for confirmation or auto-execute based on context
		if shouldAutoExecute(originalCommand, result.Suggestion) {
			fmt.Printf("%s %s\n",
				color.GreenString("→ Did you mean:"),
				color.CyanString(result.Suggestion))
			executeValidCommand(result.Suggestion)
		} else {
			promptForConfirmation(originalCommand, result)
		}

	default:
		// Less confident match - show suggestion without executing
		showSuggestionOnly(originalCommand, result)
	}
}

// shouldAutoExecute determines if a command should be auto-executed based on heuristics
func shouldAutoExecute(original, suggestion string) bool {
	// Auto-execute if:
	// 1. It's a simple typo (1-2 character difference)
	// 2. It's a case difference only
	// 3. It's a common abbreviation expansion

	original = strings.ToLower(strings.TrimSpace(original))
	suggestion = strings.ToLower(strings.TrimSpace(suggestion))

	// Case difference only
	if strings.EqualFold(original, suggestion) {
		return true
	}

	// Very small edit distance
	if len(original) > 3 && abs(len(original)-len(suggestion)) <= 1 {
		return true
	}

	// Common abbreviations (you can expand this list)
	abbreviations := map[string]string{
		"ls":   "list all",
		"rm":   "delete",
		"cp":   "copy",
		"mv":   "rename",
		"pwd":  "show current",
		"cd":   "use",
		"exit": "quit",
	}

	if abbrev, exists := abbreviations[original]; exists && abbrev == suggestion {
		return true
	}

	return false
}

// promptForConfirmation asks the user to confirm the suggestion
func promptForConfirmation(original string, result AutocorrectResult) {
	// For now, just show the suggestion
	// In a more advanced implementation, you could pause for user input
	fmt.Printf("%s '%s'? %s\n",
		color.YellowString("Command not recognized. Did you mean"),
		color.CyanString(result.Suggestion),
		color.WhiteString("(showing suggestion only)"))

	// Show multiple suggestions if available
	showAlternativeSuggestions(original)
}

// showSuggestionOnly displays suggestion without executing
func showSuggestionOnly(original string, result AutocorrectResult) {
	fmt.Printf("%s '%s'\n",
		color.RedString("Command not recognized. Did you mean"),
		color.CyanString(result.Suggestion))

	// Show additional context for multi-word commands
	if result.IsMultiWord {
		fmt.Printf("%s %s\n",
			color.WhiteString("Tip:"),
			color.WhiteString("This is a multi-word command"))
	}

	// Show multiple suggestions
	showAlternativeSuggestions(original)
}

// showAlternativeSuggestions shows multiple possible suggestions
func showAlternativeSuggestions(original string) {
	alternatives := GetSimilarCommands(original, 3)

	if len(alternatives) > 1 {
		fmt.Printf("%s\n", color.WhiteString("Other suggestions:"))
		for i, alt := range alternatives[1:] { // Skip the first one as it's already shown
			if i < 2 { // Limit to top 2 alternatives
				fmt.Printf("  %s %s\n",
					color.WhiteString("•"),
					color.CyanString(alt.Suggestion))
			}
		}
	}
}

// handleUnknownCommand deals with completely unrecognized commands
func handleUnknownCommand(command string) {
	fmt.Printf("%s '%s'\n", color.RedString("Command not recognized:"), command)

	// Show some helpful information
	fmt.Printf("%s %s\n",
		color.WhiteString("Tip:"),
		color.WhiteString("Type '.help' or 'help' to see available commands"))

	// Try to give contextual help based on the input
	provideContextualHelp(command)
}

// provideContextualHelp gives context-specific help based on user input
func provideContextualHelp(input string) {
	input = strings.ToLower(input)

	helpMap := map[string]string{
		"help":   "Try: '.help' or 'help'",
		"list":   "Try: 'list all', 'list keys', or 'show stores'",
		"show":   "Try: 'show user', 'show stores', or 'show current'",
		"create": "Try: 'create store <name>'",
		"delete": "Try: 'delete key <keyname>'",
		"use":    "Try: 'use <storename>'",
		"get":    "Try: 'get <keyname>'",
		"set":    "Try: 'set <key> <value>'",
		"update": "Try: 'update <key> <value>'",
		"change": "Try: 'change username <name>' or 'change password'",
		"rename": "Try: 'rename store <old> <new>' or 'rename key <old> <new>'",
		"drop":   "Try: 'drop store <name>'",
		"mode":   "Try: 'mode default' or 'mode script'",
		"clear":  "Try: 'cls' to clear screen",
		"quit":   "Try: 'quit' or 'exit'",
	}

	// Check if input contains any keywords we can help with
	for keyword, helpText := range helpMap {
		if strings.Contains(input, keyword) {
			fmt.Printf("%s %s\n", color.BlueString("Help:"), color.WhiteString(helpText))
			return
		}
	}
}
