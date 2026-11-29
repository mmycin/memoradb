package cli

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mmycin/memoradb"
	"github.com/mmycin/memoradb/internal/shell"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const Version = "0.2.0"

var (
	flagDir      string
	flagUser     string
	flagPassword string
)

var rootCmd = &cobra.Command{
	Use:   "memoradb",
	Short: "MemoraDB - Serverless encrypted key-value database",
	Long:  "MemoraDB is a serverless, AES-256-GCM encrypted key-value database with an embeddable Go API, CLI, and interactive shell.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runShell()
	},
}

var shellCmd = &cobra.Command{
	Use:   "shell",
	Short: "Start the interactive MemoraDB shell",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runShell()
	},
}

var initCmd = &cobra.Command{
	Use:     "init",
	Aliases: []string{"register"},
	Short:   "Initialize a new encrypted MemoraDB database",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, err := resolveDBDir()
		if err != nil {
			return err
		}
		if memoradb.Exists(dir) {
			return fmt.Errorf("%w at %s", memoradb.ErrAlreadyInitialized, dir)
		}
		user, pass, err := resolveInitCredentials()
		if err != nil {
			return err
		}
		db, err := memoradb.Init(dir, user, pass)
		if err != nil {
			return err
		}
		defer db.Close()
		fmt.Printf("Initialized encrypted MemoraDB vault at %s (user: %s)\n", db.Dir(), db.Username())
		return nil
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the MemoraDB version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("MemoraDB v%s\n", Version)
	},
}

// Execute runs the root Cobra command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&flagDir, "dir", "d", "", "Database directory (default: $MEMORADB_DIR or ~/.memoradb)")
	rootCmd.PersistentFlags().StringVarP(&flagUser, "user", "u", "", "Username (default: $MEMORADB_USER)")
	rootCmd.PersistentFlags().StringVarP(&flagPassword, "password", "p", "", "Password (default: $MEMORADB_PASSWORD)")

	rootCmd.AddCommand(shellCmd, initCmd, versionCmd)
	rootCmd.AddCommand(storeCmd, snapshotCmd, trashCmd, userCmd)
	rootCmd.AddCommand(setCmd, getCmd, updateCmd, deleteCmd, renameKeyCmd, listCmd, searchCmd, exportCmd)
}

func runShell() error {
	dir, err := resolveDBDir()
	if err != nil {
		return err
	}
	var db *memoradb.DB
	if !memoradb.Exists(dir) {
		fmt.Printf("No database found at %s. Creating a new encrypted vault.\n", dir)
		user, pass, err := resolveInitCredentials()
		if err != nil {
			return err
		}
		db, err = memoradb.Init(dir, user, pass)
		if err != nil {
			return err
		}
	} else {
		user, pass, err := resolveAuthCredentials()
		if err != nil {
			return err
		}
		db, err = memoradb.Open(dir, user, pass)
		if err != nil {
			return err
		}
	}
	defer db.Close()
	return shell.Run(db)
}

func openDB() (*memoradb.DB, error) {
	dir, err := resolveDBDir()
	if err != nil {
		return nil, err
	}
	user, pass, err := resolveAuthCredentials()
	if err != nil {
		return nil, err
	}
	return memoradb.Open(dir, user, pass)
}

func resolveDBDir() (string, error) {
	if strings.TrimSpace(flagDir) != "" {
		return filepath.Abs(flagDir)
	}
	if env := strings.TrimSpace(os.Getenv("MEMORADB_DIR")); env != "" {
		return filepath.Abs(env)
	}
	if env := strings.TrimSpace(os.Getenv("MEMORADB_DATA_DIR")); env != "" {
		return filepath.Abs(env)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Abs(".memoradb")
	}
	return filepath.Join(home, ".memoradb"), nil
}

func resolveAuthCredentials() (string, string, error) {
	user := strings.TrimSpace(flagUser)
	if user == "" {
		user = strings.TrimSpace(os.Getenv("MEMORADB_USER"))
	}
	if user == "" {
		var err error
		user, err = promptLine("Username: ")
		if err != nil {
			return "", "", err
		}
	}

	pass := flagPassword
	if pass == "" {
		pass = os.Getenv("MEMORADB_PASSWORD")
	}
	if pass == "" {
		var err error
		pass, err = promptSecret("Password: ")
		if err != nil {
			return "", "", err
		}
	}
	return user, pass, nil
}

func resolveInitCredentials() (string, string, error) {
	user := strings.TrimSpace(flagUser)
	if user == "" {
		user = strings.TrimSpace(os.Getenv("MEMORADB_USER"))
	}
	if user == "" {
		var err error
		user, err = promptLine("Choose username: ")
		if err != nil {
			return "", "", err
		}
	}

	pass := flagPassword
	if pass == "" {
		pass = os.Getenv("MEMORADB_PASSWORD")
	}
	if pass == "" {
		var err error
		pass, err = promptSecret("Choose password: ")
		if err != nil {
			return "", "", err
		}
		confirm, err := promptSecret("Confirm password: ")
		if err != nil {
			return "", "", err
		}
		if pass != confirm {
			return "", "", fmt.Errorf("passwords do not match")
		}
	}
	return user, pass, nil
}

func promptLine(prompt string) (string, error) {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func promptSecret(prompt string) (string, error) {
	fmt.Print(prompt)
	if term.IsTerminal(int(os.Stdin.Fd())) {
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(b)), nil
	}
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}
