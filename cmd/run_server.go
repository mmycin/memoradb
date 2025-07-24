package cmd

import (
	"fmt"
	"strconv"

	"github.com/mmycin/memoradb/web/internals"
	"github.com/spf13/cobra"
)

var runServerCmd = &cobra.Command{
	Use:    "run-server",
	Short:  "Internal command: starts the actual server (not for direct use)",
	Hidden: true,
	Run: func(cmd *cobra.Command, args []string) {
		port := 9876
		if len(args) > 0 {
			if p, err := strconv.Atoi(args[0]); err == nil {
				port = p
			}
		}
		fmt.Printf("🚀 MemoraDB is now running on port %d\n", port)
		internals.StartServer(port)
	},
}

func init() {
	rootCmd.AddCommand(runServerCmd)
}
