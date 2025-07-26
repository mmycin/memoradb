package shell

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/chzyer/readline"
	"github.com/mmycin/memoradb/commands"
	"github.com/mmycin/memoradb/utils"
	"github.com/mmycin/memoradb/shell/autocomplete"
)

// StartShellSession runs the interactive shell session.
func StartShellSession() {
	// Initialize Lua bindings once
	InitLua()

	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "memora > ",
		HistoryFile:     ".data/" + utils.Encode(".history"),
		AutoComplete:    &autocomplete.DefaultCompleter{},
		InterruptPrompt: "^C",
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

		// if !strings.HasSuffix(line, ";") {
		// 	fmt.Println("Error: missing semicolon at the end of the line")
		// 	continue
		// }

		command := strings.TrimSuffix(line, ";")
		command = strings.TrimSpace(command)

		// Handle quit commands
		if strings.EqualFold(command, "quit") || strings.EqualFold(command, ".quit") {
			Terminate()
		}

		// Handle shell modes
		if strings.EqualFold(command, "mode default") {
			fmt.Println("Default mode set.")
			rl.SetPrompt("memora> ") // Reset prompt to default
			continue
		}

		if strings.EqualFold(command, "mode script") {
			fmt.Println("Script mode set. Type Lua commands. Use `exit` to leave.")
			rl.SetPrompt("(script) memora> ") // Change prompt for script mode
			rl.Config.AutoComplete = &autocomplete.LuaCompleter{}
			for {
				scriptLine, _ := rl.Readline()
				
				scriptLine = strings.TrimSpace(scriptLine)
				if scriptLine == "exit" {
					break
				}

				LuaShell(scriptLine)
			}
			rl.SetPrompt("memora> ") // Restore prompt after script mode ends
			continue
		}

		// Evaluate non-script commands with suggestion for unknown commands
		found := false
		command = strings.TrimSpace(command)
		commandList := strings.Fields(command) // split by spaces, handles multiple spaces

		if len(commandList) > 1 {
			EvalMulti(commandList)
			found = true
		} else {
			for _, cmd := range commands.Commands {
				if strings.EqualFold(command, cmd.Name) {
					Eval(command)
					found = true
					break
				}
			}
		}

		if !found {
			suggestion := SuggestCommand(command) // assuming your SuggestCommand uses commands.Commands internally
			if suggestion != "" {
				fmt.Printf("Command not recognized. Did you mean '%s'?\n", suggestion)
			} else {
				fmt.Println("Command not recognized.")
			}
		}

	}

}
