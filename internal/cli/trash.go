package cli

import (
	"fmt"
	"os"

	"github.com/mmycin/memoradb"
	"github.com/mmycin/memoradb/internal/table"
	"github.com/spf13/cobra"
)

var trashCmd = &cobra.Command{
	Use:   "trash",
	Short: "Manage soft-deleted keys and stores",
}

var trashListStore string

var trashListCmd = &cobra.Command{
	Use:   "list",
	Short: "List items in trash",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		var items []memoradb.TrashItem
		if trashListStore != "" {
			items, err = db.ListTrashByStore(trashListStore)
		} else {
			items, err = db.ListTrash()
		}
		if err != nil {
			return err
		}

		rows := make([][]string, 0, len(items))
		for _, item := range items {
			target := item.Key
			if item.Kind == memoradb.TrashKindStore {
				target = fmt.Sprintf("[%d entries]", len(item.Entries))
			}
			rows = append(rows, []string{
				item.ID,
				string(item.Kind),
				item.StoreName,
				target,
				item.DeletedAt.Local().Format("2006-01-02 15:04:05"),
			})
		}
		if len(rows) == 0 {
			rows = [][]string{{"NULL", "NULL", "NULL", "NULL", "NULL"}}
		}
		table.RenderTable(os.Stdout, []string{"TrashID", "Kind", "Store", "Target", "DeletedAt"}, rows, false)
		return nil
	},
}

var trashRestoreOverwrite bool

var trashRestoreCmd = &cobra.Command{
	Use:   "restore <id>",
	Short: "Restore a soft-deleted key or store from trash",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		if err := db.RestoreTrash(args[0], trashRestoreOverwrite); err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

var trashDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Permanently remove an item from trash",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		if err := db.DeleteTrash(args[0]); err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

var trashEmptyCmd = &cobra.Command{
	Use:   "empty",
	Short: "Permanently remove all items from trash",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		if err := db.EmptyTrash(); err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

func init() {
	trashListCmd.Flags().StringVar(&trashListStore, "store", "", "Filter trash items by store name")
	trashRestoreCmd.Flags().BoolVar(&trashRestoreOverwrite, "overwrite", false, "Overwrite existing key or store on conflict")
	trashCmd.AddCommand(trashListCmd, trashRestoreCmd, trashDeleteCmd, trashEmptyCmd)
}
