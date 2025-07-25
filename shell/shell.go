package shell

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/chzyer/readline"
)

// StartShellSession runs the interactive shell session.
func StartShellSession() {
	// Initialize Lua bindings once
	InitLua()

	rl, err := readline.New("memora> ")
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

		if !strings.HasSuffix(line, ";") {
			fmt.Println("Error: missing semicolon at the end of the line")
			continue
		}

		command := strings.TrimSuffix(line, ";")
		command = strings.TrimSpace(command)

		if strings.EqualFold(command, "quit") || strings.EqualFold(command, ".quit") {
			Terminate()
		}

		if strings.EqualFold(command, "mode default") {
			fmt.Println("Default mode set.")
			rl.SetPrompt("memora> ")  // Reset prompt to default
			continue
		}

		if strings.EqualFold(command, "mode script") {
			fmt.Println("Script mode set. Type Lua commands. Use `exit` to leave.")
			rl.SetPrompt("(script) memora> ")  // Change prompt for script mode
			for {
				scriptLine, err := rl.Readline()
				if err == readline.ErrInterrupt {
					if len(scriptLine) == 0 {
						break
					} else {
						continue
					}
				} else if err != nil {
					break
				}

				scriptLine = strings.TrimSpace(scriptLine)
				if scriptLine == "" || scriptLine == "exit" {
					break
				}

				LuaShell(scriptLine)
			}
			// After script mode ends, restore prompt
			rl.SetPrompt("memora> ")
			continue
		}

		// Evaluate non-script commands (outside Lua)
		Eval(command)
	}
}

