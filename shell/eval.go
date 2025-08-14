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
			_, _ = services.ChangePassword()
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
			err, _ = services.ChangeUsername(username)
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "username") {
			err, _ := services.ChangeUsername(rest[1])
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else {
			fmt.Println("Error: unknown command")
		}

	case "show":
		if strings.EqualFold(strings.ToLower(restStr), "stores") {
			err, _ := services.ShowStores()
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else if strings.EqualFold(strings.ToLower(restStr), "user") {
			err, _ := services.ShowUser()
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else {
			fmt.Println("Error: unknown command")
		}

	case "current":
		if len(rest) == 1 && strings.EqualFold(strings.ToLower(rest[0]), "store") {
			err, _ := services.ShowStore()
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else if len(rest) == 1 && strings.EqualFold(strings.ToLower(rest[0]), "user") {
			err, _ := services.ShowUser()
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "use":
		if len(rest) == 1 {
			err := services.UseStore(rest[0])
			if err == nil {
				fmt.Println("OK")
			}
		} else {
			fmt.Println("Error: missing store name")
		}

	case "unuse":
		services.Unuse()

	case "create":
		if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "store") {
			err := services.CreateStore(rest[1])
			if err == nil {
				fmt.Println("OK")
			} 
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "drop":
		if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "store") {
			err := services.DropStore(rest[1])
			if err == nil {
				fmt.Println("OK")
			} 
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "set":
		if len(rest) >= 2 {
			err, _ := services.SetKeyValue(rest)
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else {
			fmt.Println("Error: missing key or value")
		}

	case "get":
		if len(rest) == 1 {
			err, _ := services.GetKeyValue(rest)
			if err != nil {
				fmt.Println("Error: " + err.Error())
			} 
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "update":
		if len(rest) == 2 {
			err, _ := services.UpdateKeyValue(rest)
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}
	
	case "rename":
		if len(rest) == 3 && strings.EqualFold(strings.ToLower(rest[0]), "store") {
			err, _ := services.RenameStore(rest)
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else if len(rest) == 3 && strings.EqualFold(strings.ToLower(rest[0]), "key") {
			err, _ := services.RenameKey(rest)
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "delete":
		if len(rest) == 1 {
			err, _ := services.DeleteKey(rest[0])
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}
	
	case "list":
		if len(rest) == 1  && strings.EqualFold(strings.ToLower(rest[0]), "all") {
			err, _ := services.GetAllKeys()
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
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
			err := services.ExportToCSV(rest[1])
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "json") {
			err := services.ExportToJSON(rest[1])
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "markdown") {
			err := services.ExportToMarkdown(rest[1])
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "yaml") {
			err := services.ExportToYAML(rest[1])
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "html") {
			err := services.ExportToHTMLTable(rest[1])
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "sqlite") {
			err := services.ExportToSQLite(rest[1])
			if err != nil {
				fmt.Println("Error: " + err.Error())
			}
		} else {
			fmt.Println("Error: unknown command")
		}

	default:
		fmt.Println("Error: unknown command")
	}
}