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
	rl, err := readline.New("$ > ")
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

		// Evaluate command
		Eval(command)
	}
}
