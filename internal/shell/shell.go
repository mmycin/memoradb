package shell

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/chzyer/readline"
	"github.com/fatih/color"
	"github.com/mmycin/memoradb"
)

// Run starts an interactive MemoraDB REPL session with command and Lua scripting modes.
func Run(db *memoradb.DB) error {
	sess := NewSession(db, os.Stdin, os.Stdout, os.Stderr)
	defer sess.Close()

	defaultCompleter := &DefaultCompleter{Session: sess}
	luaCompleter := &LuaCompleter{}

	historyFile := filepath.Join(db.Dir(), ".shell_history")
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          formatPrompt(sess.ActiveStoreName(), false),
		HistoryFile:     historyFile,
		HistoryLimit:    500,
		AutoComplete:    defaultCompleter,
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		// Fall back to non-history readline if terminal history file fails.
		rl, err = readline.NewEx(&readline.Config{
			Prompt:          formatPrompt(sess.ActiveStoreName(), false),
			AutoComplete:    defaultCompleter,
			InterruptPrompt: "^C",
			EOFPrompt:       "exit",
		})
		if err != nil {
			return fmt.Errorf("init shell: %w", err)
		}
	}
	defer rl.Close()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-sigChan:
			fmt.Fprintln(sess.out, "\nReceived interrupt signal. Exiting...")
			_ = rl.Close()
		case <-done:
		}
	}()

	printBanner(sess.out, db.Username())

	scriptMode := false
	for {
		rl.SetPrompt(formatPrompt(sess.ActiveStoreName(), scriptMode))
		line, err := rl.Readline()
		if err != nil {
			if err == readline.ErrInterrupt {
				if scriptMode {
					scriptMode = false
					rl.Config.AutoComplete = defaultCompleter
					fmt.Fprintln(sess.out, "Returned to default mode.")
					continue
				}
				continue
			}
			if err == io.EOF {
				break
			}
			break
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if scriptMode {
			if strings.EqualFold(trimmed, "exit") || strings.EqualFold(trimmed, "quit()") || strings.EqualFold(trimmed, "mode default") {
				scriptMode = false
				rl.Config.AutoComplete = defaultCompleter
				fmt.Fprintln(sess.out, "Default mode set.")
				continue
			}
			_ = sess.ExecLua(trimmed)
			continue
		}

		if strings.EqualFold(strings.TrimSuffix(trimmed, ";"), "mode script") {
			scriptMode = true
			rl.Config.AutoComplete = luaCompleter
			fmt.Fprintln(sess.out, "Script mode set. Type Lua commands or 'exit' to return.")
			continue
		}
		if strings.EqualFold(strings.TrimSuffix(trimmed, ";"), "mode default") {
			fmt.Fprintln(sess.out, "Already in default mode.")
			continue
		}

		shouldExit, execErr := sess.Exec(trimmed)
		if execErr != nil {
			printError(sess.errOut, execErr)
		}
		if shouldExit {
			break
		}
	}

	fmt.Fprintln(sess.out, "Goodbye!")
	return nil
}

func formatPrompt(storeName string, scriptMode bool) string {
	if scriptMode {
		return fmt.Sprintf("memora(%s)[lua]> ", storeName)
	}
	return fmt.Sprintf("memora(%s)> ", storeName)
}

func printBanner(out io.Writer, username string) {
	color.New(color.FgCyan, color.Bold).Fprintln(out, "MemoraDB - Serverless Encrypted KV Store")
	fmt.Fprintf(out, "Authenticated as %s. Type '.help' for commands, 'quit' to exit.\n\n", username)
}
