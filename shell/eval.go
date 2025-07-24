package shell

import (
	"fmt"
	"github.com/mmycin/memoradb/commands"
)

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
