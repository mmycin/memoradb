package services

import (
	"fmt"
	"os"
	"strings"

	"github.com/mmycin/memoradb/engine/auth"
	"github.com/mmycin/memoradb/engine/utils"
	"golang.org/x/term"
)

func ShowUser() {
	base := utils.Encode(".mem")
	userDir := utils.DATADIR + "/" + base + "/"

	if _, err := os.Stat(userDir); os.IsNotExist(err) {
		fmt.Println("No user found.")
		return
	}

	entries, err := os.ReadDir(userDir)
	if err != nil {
		fmt.Println("Error reading user directory:", err)
		return
	}
	if len(entries) == 0 {
		fmt.Println("No users found.")
		return
	}

	fileName := userDir + entries[0].Name()
	user, err := auth.ReadUser(fileName)
	if err != nil {
		fmt.Println("Error reading user file:", err)
		return
	}
	fmt.Println("Username:", user.Username)
}

func ChangePassword() {
	fmt.Print("Enter Old password: ")
	byteOldPassword, _ := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()

	fmt.Print("Enter New password: ")
	byteNewPassword, _ := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()

	fmt.Print("Confirm password: ")
	byteConfirmPassword, _ := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()

	oldPass := strings.TrimSpace(string(byteOldPassword))
	newPass := strings.TrimSpace(string(byteNewPassword))
	confirm := strings.TrimSpace(string(byteConfirmPassword))

	if newPass != confirm {
		fmt.Println("Passwords do not match.")
		return
	}

	base := utils.Encode(".mem")
	userDir := utils.DATADIR + "/" + base + "/"
	entries, err := os.ReadDir(userDir)
	if err != nil || len(entries) == 0 {
		fmt.Println("User file not found.")
		return
	}
	fileName := userDir + entries[0].Name()
	err = auth.ChangePassword(fileName, oldPass, newPass)
	if err != nil {
		fmt.Println("Error changing password:", err)
	} else {
		fmt.Println("Password changed successfully.")
	}
}

func ChangeUsername(username string) {
	username = strings.TrimSpace(username)
	if username == "" {
		fmt.Println("Error: empty username")
		return
	}
	base := utils.Encode(".mem")
	userDir := utils.DATADIR + "/" + base + "/"
	entries, err := os.ReadDir(userDir)
	if err != nil || len(entries) == 0 {
		fmt.Println("User file not found.")
		return
	}
	fileName := userDir + entries[0].Name()
	err = auth.ChangeUserName(fileName, username)
	if err != nil {
		fmt.Println("Error changing username:", err)
	} else {
		fmt.Println("Username changed successfully.")
	}
}
