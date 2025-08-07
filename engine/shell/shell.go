package shell

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/chzyer/readline"
	"github.com/mmycin/memoradb/engine/shell/autocomplete"
	"github.com/mmycin/memoradb/engine/utils"
)

// StartShellSession runs the interactive shell session.
func StartShellSession() {
	// Initialize Lua bindings once
	InitLua()

	rl, err := readline.NewEx(&readline.Config{
		Prompt:            "memora > ",
		HistoryFile:       utils.DATADIR + "/" + utils.Encode(".history/") + utils.Encode(".shell"),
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
			rl.Config.HistoryFile = utils.DATADIR + "/" + utils.Encode(".history/") + utils.Encode(".lua")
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
				if scriptLine == "exit" || scriptLine == "quit()" {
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