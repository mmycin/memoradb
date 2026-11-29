package cli

import (
	"fmt"
	"os"
	"strconv"

	"github.com/mmycin/memoradb/internal/table"
	"github.com/spf13/cobra"
)

var snapshotCmd = &cobra.Command{
	Use:   "snapshot",
	Short: "Manage encrypted database snapshots",
}

var snapshotCreateCmd = &cobra.Command{
	Use:   "create [title]",
	Short: "Create a snapshot of all persistent stores",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		title := ""
		if len(args) == 1 {
			title = args[0]
		}
		info, err := db.CreateSnapshot(title)
		if err != nil {
			return err
		}
		fmt.Printf("Snapshot created: %s (%s, %d stores, %d entries)\n", info.Title, info.ID, info.StoreCount, info.EntryCount)
		return nil
	},
}

var snapshotListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all snapshots",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		snaps, err := db.ListSnapshots()
		if err != nil {
			return err
		}
		rows := make([][]string, 0, len(snaps))
		for _, sn := range snaps {
			rows = append(rows, []string{
				sn.ID,
				sn.Title,
				strconv.Itoa(sn.StoreCount),
				strconv.Itoa(sn.EntryCount),
				sn.CreatedAt.Local().Format("2006-01-02 15:04:05"),
			})
		}
		if len(rows) == 0 {
			rows = [][]string{{"NULL", "NULL", "0", "0", "NULL"}}
		}
		table.RenderTable(os.Stdout, []string{"SnapID", "Title", "Stores", "Entries", "Created"}, rows, false)
		return nil
	},
}

var snapshotRollbackCmd = &cobra.Command{
	Use:   "rollback <title|id>",
	Short: "Rollback all stores to a snapshot",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		if err := db.RollbackSnapshot(args[0]); err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

var snapshotRestoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Undo the last rollback and restore the pre-rollback state",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		if err := db.RestorePresent(); err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

var snapshotDeleteCmd = &cobra.Command{
	Use:   "delete <title|id>",
	Short: "Delete a snapshot",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		if err := db.DeleteSnapshot(args[0]); err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

func init() {
	snapshotCmd.AddCommand(snapshotCreateCmd, snapshotListCmd, snapshotRollbackCmd, snapshotRestoreCmd, snapshotDeleteCmd)
}
