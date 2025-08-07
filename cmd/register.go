package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/mmycin/memoradb/engine/auth"
	"github.com/mmycin/memoradb/engine/utils"
	"github.com/spf13/cobra"
)

var registerCmd = &cobra.Command{
	Use:   "register",
	Short: "Register a new user",
	Long:  "Register a new user with name and password in MemoraDB.",
	Run: func(cmd *cobra.Command, args []string) {
		name, _ := cmd.Flags().GetString("name")
		password, _ := cmd.Flags().GetString("password")

		if name == "" || password == "" {
			fmt.Println("❌ Please provide both --name and --password flags.")
			os.Exit(1)
		}

		dataDir := utils.DATADIR
		memDir := filepath.Join(dataDir, utils.Encode(".mem"))

		// Create directory if it doesn't exist
		if _, err := os.Stat(memDir); os.IsNotExist(err) {
			err := os.MkdirAll(memDir, 0755)
			if err != nil {
				fmt.Printf("❌ Failed to create .mem dir: %v\n", err)
				os.Exit(1)
			}
		}

		// Read files in .mem dir
		files, err := os.ReadDir(memDir)
		if err != nil {
			fmt.Printf("❌ Failed to read .mem dir: %v\n", err)
			os.Exit(1)
		}

		// If any file exists, assume user already registered
		if len(files) > 0 {
			fmt.Println("⚠️  User already exists. Skipping registration.")
			return
		}

		// No user found, create new user file
		fileName := fmt.Sprintf("%d", time.Now().Unix())
		fileName = utils.Encode(fileName)
		filePath := filepath.Join(memDir, fileName)

		user := auth.User{
			Username: name,
			Password: password,
		}

		err = auth.Register(user, filePath)
		if err != nil {
			fmt.Printf("❌ Registration failed: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("✅ Registration successful!")
	},
}

func init() {
	rootCmd.AddCommand(registerCmd)

	registerCmd.Flags().StringP("name", "n", "", "User name (required)")
	registerCmd.Flags().StringP("password", "p", "", "Password (required)")
	registerCmd.MarkFlagRequired("name")
	registerCmd.MarkFlagRequired("password")
}
