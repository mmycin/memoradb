package shell

import (
	"fmt"
	"strings"

	"github.com/mmycin/memoradb/engine/commands"
	"github.com/mmycin/memoradb/engine/services"
)


func Eval(command string) {
	command = strings.ToLower(strings.TrimSpace(command))
	switch command {
	case "ping":
		fmt.Println("PONG")
	case ".help":
		commands.Help()
	case "cls":
		commands.ClearScreen()
	default:
		fmt.Println("Error: unknown command")
	}
}

func EvalMulti(commands []string) {
	root := strings.ToLower(strings.TrimSpace(commands[0]))
	rest := commands[1:]
	restStr := strings.TrimSpace(strings.Join(rest, " "))

	switch root {
	case "change":
		if len(rest) == 1 && strings.EqualFold(strings.ToLower(rest[0]), "password") {
			services.ChangePassword()
		} else if len(rest) == 1 && strings.EqualFold(strings.ToLower(rest[0]), "username") {
			var username string
			fmt.Print("Enter new username: ")
			_, err := fmt.Scanf("%s", &username)
			if err != nil {
				fmt.Println("Error reading username:", err)
				return
			}
			username = strings.TrimSpace(username)
			if username == "" {
				fmt.Println("Error: empty username")
				return
			}
			services.ChangeUsername(username)
		} else if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "username") {
			services.ChangeUsername(rest[1])
		} else {
			fmt.Println("Error: unknown command")
		}

	case "show":
		if strings.EqualFold(strings.ToLower(restStr), "stores") {
			services.ShowStores()
		} else if strings.EqualFold(strings.ToLower(restStr), "user") {
			services.ShowUser()
		} else {
			fmt.Println("Error: unknown command")
		}

	case "current":
		if len(rest) == 1 && strings.EqualFold(strings.ToLower(rest[0]), "store") {
			services.ShowStore()
		} else if len(rest) == 1 && strings.EqualFold(strings.ToLower(rest[0]), "user") {
			services.ShowUser()
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "use":
		if len(rest) == 1 {
			services.UseStore(rest[0])
		} else {
			fmt.Println("Error: missing store name")
		}

	case "unuse":
		services.Unuse()

	case "create":
		if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "store") {
			services.CreateStore(rest[1])
			fmt.Println("OK")
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "drop":
		if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "store") {
			services.DropStore(rest[1])
			fmt.Println("OK")
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "set":
		if len(rest) >= 2 {
			services.SetKeyValue(rest)
		} else {
			fmt.Println("Error: missing key or value")
		}

	case "get":
		if len(rest) == 1 {
			services.GetKeyValue(rest)
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "update":
		if len(rest) == 2 {
			services.UpdateKeyValue(rest)
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}
	
	case "rename":
		if len(rest) == 3 && strings.EqualFold(strings.ToLower(rest[0]), "store") {
			services.RenameStore(rest)
		} else if len(rest) == 3 && strings.EqualFold(strings.ToLower(rest[0]), "key") {
			services.RenameKey(rest)
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "delete":
		if len(rest) == 1 {
			services.DeleteKey(rest[0])
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}
	
	case "list":
		if len(rest) == 1  && strings.EqualFold(strings.ToLower(rest[0]), "all") {
			services.GetAllKeys()
		} else {
			fmt.Println("Error: unknown command")
		}

	case "no":
		if len(rest) == 1 && strings.EqualFold(strings.ToLower(rest[0]), "store") {
			services.NoStore()
		} else {
			fmt.Println("Error: unknown command")
		}

	case "export":
		if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "csv") {
			services.ExportToCSV(rest[1])
			fmt.Println("OK")
		} else if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "json") {
			services.ExportToJSON(rest[1])
			fmt.Println("OK")
		} else if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "markdown") {
			services.ExportToMarkdown(rest[1])
			fmt.Println("OK")
		} else if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "yaml") {
			services.ExportToYAML(rest[1])
			fmt.Println("OK")
		} else if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "html") {
			services.ExportToHTMLTable(rest[1])
			fmt.Println("OK")
		} else if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "sqlite") {
			services.ExportToSQLite(rest[1])
			fmt.Println("OK")
		} else {
			fmt.Println("Error: unknown command")
		}

	default:
		fmt.Println("Error: unknown command")
	}
}