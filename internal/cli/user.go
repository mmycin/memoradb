package cli

import (
	"fmt"

	"github.com/mmycin/memoradb"
	"github.com/spf13/cobra"
)

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Manage vault user credentials",
}

var userShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show the vault username",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		fmt.Println(db.Username())
		return nil
	},
}

var userChangeUsernameCmd = &cobra.Command{
	Use:   "change-username <new-username>",
	Short: "Change the vault username",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		if err := db.ChangeUsername(args[0]); err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

var newPasswordFlag string

var userChangePasswordCmd = &cobra.Command{
	Use:   "change-password",
	Short: "Change the vault password (re-wraps the encryption key)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, err := resolveDBDir()
		if err != nil {
			return err
		}
		user, oldPass, err := resolveAuthCredentials()
		if err != nil {
			return err
		}
		db, err := memoradb.Open(dir, user, oldPass)
		if err != nil {
			return err
		}
		defer db.Close()

		newPass := newPasswordFlag
		if newPass == "" {
			newPass, err = promptSecret("New password: ")
			if err != nil {
				return err
			}
			confirm, err := promptSecret("Confirm new password: ")
			if err != nil {
				return err
			}
			if newPass != confirm {
				return fmt.Errorf("passwords do not match")
			}
		}

		if err := db.ChangePassword(oldPass, newPass); err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

func init() {
	userChangePasswordCmd.Flags().StringVar(&newPasswordFlag, "new-password", "", "New password (prompts securely if omitted)")
	userCmd.AddCommand(userShowCmd, userChangeUsernameCmd, userChangePasswordCmd)
}
