package authorization

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/mmycin/memoradb/auth"
	"golang.org/x/term"
)

func Authorize() bool {
	for {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Enter username: ")
		username, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading username:", err)
			return false
		}
		username = strings.TrimSpace(username)

		// Read password (no echo)
		fmt.Print("Enter password: ")
		bytePassword, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			fmt.Println("\nError reading password:", err)
			return false
		}
		password := string(bytePassword)
		password = strings.TrimSpace(password)

		user := auth.User{
			Username: username,
			Password: password,
		}

		authenticated, err := Authenticate(user)
		if err != nil {
			fmt.Printf("\nAuthentication failed: %s. Try again.\n\n", err)
			continue
		}

		if authenticated {
			break
		} 
	}
	return true
}
