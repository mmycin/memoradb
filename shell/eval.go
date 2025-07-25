package shell

import (
	"fmt"
	"strings"

	"github.com/mmycin/memoradb/commands"
	"github.com/mmycin/memoradb/utils"
)

var storeDir = "./.data/" + utils.Encode(".store")
var storeName string
var isStoreSelected bool

func Eval(command string) {
	switch command {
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
			changePassword()
		} else if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "username") {
			changeUsername(rest[1])
		} else {
			fmt.Println("Error: unknown command")
		}

	case "show":
		if strings.EqualFold(strings.ToLower(restStr), "stores") {
			showStores()
		} else if strings.EqualFold(strings.ToLower(restStr), "user") {
			showUser()
		} else {
			fmt.Println("Error: unknown command")
		}

	case "use":
		if len(rest) == 1 {
			useStore(rest[0])
		} else {
			fmt.Println("Error: missing store name")
		}

	case "unuse":
		storeName = ""
		isStoreSelected = false
		fmt.Println("Store unselected.")

	case "create":
		if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "store") {
			createStore(rest[1])
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "drop":
		if len(rest) == 2 && strings.EqualFold(strings.ToLower(rest[0]), "store") {
			dropStore(rest[1])
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "set":
		if len(rest) >= 2 {
			setKeyValue(rest)
		} else {
			fmt.Println("Error: missing key or value")
		}

	case "get":
		if len(rest) == 1 {
			getKeyValue(rest)
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "update":
		if len(rest) == 2 {
			updateKeyValue(rest)
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}
	
	case "rename":
		if len(rest) == 3 && strings.EqualFold(strings.ToLower(rest[0]), "store") {
			renameStore(rest)
		} else if len(rest) == 3 && strings.EqualFold(strings.ToLower(rest[0]), "key") {
			renameKey(rest)
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}

	case "delete":
		if len(rest) == 1 {
			deleteKey(rest[0])
		} else {
			fmt.Println("Error: unknown or incomplete command")
		}
	
	case "list":
		if len(rest) == 1  && strings.EqualFold(strings.ToLower(rest[0]), "all") {
			getAllKeys()
		} else {
			fmt.Println("Error: unknown command")
		}

	default:
		fmt.Println("Error: unknown command")
	}
}