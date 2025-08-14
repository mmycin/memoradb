package services

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/mmycin/memoradb/engine/auth"
	"github.com/mmycin/memoradb/engine/utils"
	"golang.org/x/term"
)

func ShowUser() (error, string) {
	base := utils.Encode(".mem")
	userDir := utils.DATADIR + "/" + base + "/"

	if _, err := os.Stat(userDir); os.IsNotExist(err) {
		fmt.Println("No user found.")
		return errors.New("no user found"), "NULL"
	}

	entries, err := os.ReadDir(userDir)
	if err != nil {
		fmt.Println("Error reading user directory:", err)
		return errors.New("error reading user directory: " + err.Error()), "NULL"
	}
	if len(entries) == 0 {
		fmt.Println("No users found.")
		return errors.New("no users found"), "NULL"
	}

	fileName := userDir + entries[0].Name()
	user, err := auth.ReadUser(fileName)
	if err != nil {
		fmt.Println("Error reading user file:", err)
		return errors.New("error reading user file: " + err.Error()), "NULL"
	}
	fmt.Println("Username:", user.Username)
	return nil, user.Username
}

func ChangePassword() (error, bool) {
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
		return errors.New("passwords do not match"), false
	}

	base := utils.Encode(".mem")
	userDir := utils.DATADIR + "/" + base + "/"
	entries, err := os.ReadDir(userDir)
	if err != nil || len(entries) == 0 {
		fmt.Println("User file not found.")
		return errors.New("user file not found"), false
	}
	fileName := userDir + entries[0].Name()
	err = auth.ChangePassword(fileName, oldPass, newPass)
	if err != nil {
		fmt.Println("Error changing password:", err)
		return errors.New("error changing password: " + err.Error()), false
	} else {
		fmt.Println("Password changed successfully.")
		return nil, true
	}
}

func ChangeUsername(username string) (error, bool) {
	username = strings.TrimSpace(username)
	if username == "" {
		fmt.Println("Error: empty username")
		return errors.New("empty username"), false	
	}
	base := utils.Encode(".mem")
	userDir := utils.DATADIR + "/" + base + "/"
	entries, err := os.ReadDir(userDir)
	if err != nil || len(entries) == 0 {
		fmt.Println("User file not found.")
		return errors.New("user file not found"), false
	}
	fileName := userDir + entries[0].Name()
	err = auth.ChangeUserName(fileName, username)
	if err != nil {
		fmt.Println("Error changing username:", err)
		return errors.New("error changing username: " + err.Error()), false
	} else {
		fmt.Println("Username changed successfully.")
		return nil, true
	}
}
