package cmd

import (
	"fmt"

	"github.com/mmycin/memoradb/web/internals"
	"github.com/spf13/cobra"
)

var port int

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the MemoraDB server",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Starting MemoraDB server on port %d...\n", port)
		// Your server start logic here, e.g., StartServer(port)
		internals.StartServer(port)
		select {} // Block until user terminates
	},
}

func init() {
	// Define --port flag with default value 9876
	serveCmd.Flags().IntVarP(&port, "port", "p", 9876, "Port to run the server on")
	rootCmd.AddCommand(serveCmd)
}
