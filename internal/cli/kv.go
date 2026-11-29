package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/mmycin/memoradb"
	"github.com/mmycin/memoradb/internal/export"
	"github.com/mmycin/memoradb/internal/table"
	"github.com/spf13/cobra"
)

var (
	setCreateStore  bool
	getAsTable      bool
	deletePermanent bool
	listAsJSON      bool
)

var setCmd = &cobra.Command{
	Use:   "set <store> <key> <value>",
	Short: "Insert or update a key-value pair in a store",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		var st *memoradb.Store
		if setCreateStore {
			st, err = db.OpenOrCreateStore(args[0])
		} else {
			st, err = db.OpenStore(args[0])
		}
		if err != nil {
			return err
		}
		if err := st.Set(args[1], args[2]); err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

var getCmd = &cobra.Command{
	Use:   "get <store> <key>",
	Short: "Retrieve a value by key from a store",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		st, err := db.OpenStore(args[0])
		if err != nil {
			return err
		}
		val, ok := st.Get(args[1])
		if !ok {
			return fmt.Errorf("%w: %s", memoradb.ErrKeyNotFound, args[1])
		}
		if getAsTable {
			return table.RenderJSONTable(os.Stdout, val)
		}
		if table.IsJSONObjectOrArray(val) {
			fmt.Println(table.FormatPrettyJSON(val))
		} else {
			fmt.Println(val)
		}
		return nil
	},
}

var updateCmd = &cobra.Command{
	Use:   "update <store> <key> <value>",
	Short: "Update an existing key's value",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		st, err := db.OpenStore(args[0])
		if err != nil {
			return err
		}
		if err := st.Update(args[1], args[2]); err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

var deleteCmd = &cobra.Command{
	Use:   "delete <store> <key>",
	Short: "Delete a key from a store (moves to trash unless --permanent)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		st, err := db.OpenStore(args[0])
		if err != nil {
			return err
		}
		if deletePermanent {
			err = st.Purge(args[1])
		} else {
			err = st.Delete(args[1])
		}
		if err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

var renameKeyCmd = &cobra.Command{
	Use:   "rename-key <store> <old-key> <new-key>",
	Short: "Rename a key in a store",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		st, err := db.OpenStore(args[0])
		if err != nil {
			return err
		}
		if err := st.RenameKey(args[1], args[2]); err != nil {
			return err
		}
		fmt.Println("OK")
		return nil
	},
}

var listCmd = &cobra.Command{
	Use:   "list <store>",
	Short: "List all entries in a store",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		st, err := db.OpenStore(args[0])
		if err != nil {
			return err
		}
		entries := st.All()
		if listAsJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(entries)
		}
		renderEntryTable(entries)
		return nil
	},
}

var searchCmd = &cobra.Command{
	Use:   "search <store> <query>",
	Short: "Search keys and values in a store",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		st, err := db.OpenStore(args[0])
		if err != nil {
			return err
		}
		renderEntryTable(st.Search(args[1]))
		return nil
	},
}

var exportCmd = &cobra.Command{
	Use:   "export <store> <format> [output-file]",
	Short: "Export a store to json, csv, yaml, markdown, html, or sqlite",
	Args:  cobra.RangeArgs(2, 3),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := openDB()
		if err != nil {
			return err
		}
		defer db.Close()

		st, err := db.OpenStore(args[0])
		if err != nil {
			return err
		}
		format, err := export.ParseFormat(args[1])
		if err != nil {
			return err
		}
		outPath := args[0] + export.DefaultExtension(format)
		if len(args) == 3 {
			outPath = args[2]
		}
		if err := st.Export(format, outPath); err != nil {
			return err
		}
		fmt.Printf("Exported %s to %s\n", args[0], outPath)
		return nil
	},
}

func renderEntryTable(entries []memoradb.Entry) {
	rows := make([][]string, 0, len(entries))
	for _, e := range entries {
		val := e.Value
		if table.IsJSONObjectOrArray(val) {
			val = "[JSON]"
		}
		rows = append(rows, []string{e.Key, val})
	}
	if len(rows) == 0 {
		rows = [][]string{{"NULL", "NULL"}}
	}
	table.RenderTable(os.Stdout, []string{"Key", "Value"}, rows, true)
}

func init() {
	setCmd.Flags().BoolVar(&setCreateStore, "create", false, "Create the store automatically if it does not exist")
	getCmd.Flags().BoolVar(&getAsTable, "table", false, "Render JSON value as a table")
	deleteCmd.Flags().BoolVar(&deletePermanent, "permanent", false, "Permanently delete key without moving to trash")
	listCmd.Flags().BoolVar(&listAsJSON, "json", false, "Output entries as JSON")
}
