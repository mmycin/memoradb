package shell

import (
	"fmt"

	"strings"
	
	"github.com/fatih/color"    // for colored output, optional
	"github.com/mmycin/memoradb/commands"
	"github.com/yuin/gopher-lua"
)

var Lua *lua.LState = lua.NewState()

// InitLua registers all Go functions to Lua environment once
func InitLua() {
	Lua.SetGlobal("help", Lua.NewFunction(func(L *lua.LState) int {
		commands.Help()
		return 0
	}))
	// TODO: add get/set/del, etc here later
}

// LuaShell executes a single Lua command string
func LuaShell(command string) {
	err := Lua.DoString(command)
	if err != nil {
		// Basic cleanup of error message
		errMsg := err.Error()

		// If it contains "at EOF", suggest incomplete statement
		if strings.Contains(errMsg, "at EOF") {
			fmt.Println(color.RedString("Syntax Error: Incomplete Lua statement or missing closing block."))
			fmt.Println(color.YellowString("Tip: Make sure all blocks are properly closed and statements are complete."))
		} else if strings.Contains(errMsg, "attempt to call a non-function object") {
			fmt.Println(color.RedString("Runtime Error: You tried to call something that is not a function."))
		} else {
			// Generic error display
			fmt.Println(color.RedString("Lua Error:"), errMsg)
		}

		return
	}
}