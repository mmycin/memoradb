package authorization

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mmycin/memoradb/engine/auth"
	"github.com/mmycin/memoradb/engine/utils"
	"golang.org/x/term"
)

func Authorize() bool {
	memPath := filepath.Join(utils.DATADIR, utils.Encode(".mem"))
	if _, err := os.Stat(memPath); os.IsNotExist(err) {
		fmt.Println("🔓 No session found. Creating new session...")
		_, _ = Authenticate(auth.User{})
		return true
	}
	exPath := filepath.Join(utils.DATADIR, utils.Encode("var"), utils.Encode(".ex"))	

	// Try to read existing session token
	if content, err := os.ReadFile(exPath); err == nil {
		decoded, err := base64.StdEncoding.DecodeString(string(content))
		if err == nil {
			expireUnix, err := strconv.ParseInt(string(decoded), 10, 64)
			if err == nil && time.Now().Unix() < expireUnix {
				// Not expired, authorize directly
				fmt.Println("🔓 Session valid. Auto-authenticated.")
				return true
			}
		}
	}

	// If not found or expired, proceed with login
	for {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Enter username: ")
		username, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading username:", err)
			return false
		}
		username = strings.TrimSpace(username)

		fmt.Print("Enter password: ")
		bytePassword, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			fmt.Println("\nError reading password:", err)
			return false
		}
		password := strings.TrimSpace(string(bytePassword))
		fmt.Println()

		user := auth.User{
			Username: username,
			Password: password,
		}

		authenticated, err := Authenticate(user)
		if err != nil {
			fmt.Printf("Authentication failed: %s. Try again.\n\n", err)
			continue
		}

		if authenticated {
			// Generate new expiration time (current + 2 mins)
			expireTime := time.Now().Add(15 * time.Minute).Unix()
			encoded := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%d", expireTime)))

			// Ensure directory exists
			_ = os.MkdirAll(filepath.Dir(exPath), 0755)

			// Write to ex file
			err := os.WriteFile(exPath, []byte(encoded), 0644)
			if err != nil {
				fmt.Println("⚠️ Warning: could not save session cache:", err)
			}
			break
		}
	}

	return true
}
