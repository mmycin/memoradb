package cli

import (
	"fmt"
	"os"

	"github.com/mmycin/memoradb/internal/table"
	"github.com/spf13/cobra"
)

var storeCmd = &cobra.Command{
	Use:   "store",
	Short: "Manage encrypted data stores",
}

var storeCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new encrypted store",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		if _, err := db.CreateStore(args[0]); err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

var storeListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all persistent stores",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		stores, err := db.ListStores()
		if err != nil {
			return err
		}
		rows := make([][]string, 0, len(stores))
		for _, s := range stores {
			rows = append(rows, []string{s})
		}
		if len(rows) == 0 {
			rows = [][]string{{"NULL"}}
		}
		table.RenderTable(os.Stdout, []string{"Store"}, rows, false)
		return nil
	},
}

var storeDropPermanent bool

var storeDropCmd = &cobra.Command{
	Use:   "drop <name>",
	Short: "Delete a store (moves to trash unless --permanent is set)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		if storeDropPermanent {
			err = db.PurgeStore(args[0])
		} else {
			err = db.DropStore(args[0])
		}
		if err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

var storeRenameCmd = &cobra.Command{
	Use:   "rename <old-name> <new-name>",
	Short: "Rename an existing store",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		if err := db.RenameStore(args[0], args[1]); err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

func init() {
	storeDropCmd.Flags().BoolVar(&storeDropPermanent, "permanent", false, "Permanently delete store without moving to trash")
	storeCmd.AddCommand(storeCreateCmd, storeListCmd, storeDropCmd, storeRenameCmd)
}
