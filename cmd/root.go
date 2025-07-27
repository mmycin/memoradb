/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"

	"github.com/mmycin/memoradb/auth/authorization"
	"github.com/mmycin/memoradb/services"
	"github.com/mmycin/memoradb/shell"
	"github.com/mmycin/memoradb/utils"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "memoradb",
	Short: "MemoraDB - A fast file-backed key-value database",
	Long:  "MemoraDB is a CLI-based, file-backed, reversible key-value cache database written in Go.",
	// Uncomment the following line if your bare application
	// has an action associated with it:
	Run: func(cmd *cobra.Command, args []string) {
		isLoggedIn := authorization.Authorize()
		if isLoggedIn {
			services.CreateStore("MEMORY")
			services.LoadDefaultStore()
			utils.PrintIntro()
			shell.StartShellSession()
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.memoradb.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
