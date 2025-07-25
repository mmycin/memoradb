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

	Lua.SetGlobal("cls", Lua.NewFunction(func(L *lua.LState) int {
		commands.ClearScreen()
		return 0
	}))

	Lua.SetGlobal("change_password", Lua.NewFunction(func(L *lua.LState) int {
		changePassword()
		return 0
	}))

	Lua.SetGlobal("change_username", Lua.NewFunction(func(L *lua.LState) int {
		username := L.ToString(1)
		changeUsername(username)
		return 0
	}))

	Lua.SetGlobal("show_stores", Lua.NewFunction(func(L *lua.LState) int {
		showStores()
		return 0
	}))

	Lua.SetGlobal("show_user", Lua.NewFunction(func(L *lua.LState) int {
		showUser()
		return 0
	}))

	Lua.SetGlobal("use", Lua.NewFunction(func(L *lua.LState) int {
		store := L.ToString(1)
		useStore(store)
		return 0
	}))

	Lua.SetGlobal("use_store", Lua.NewFunction(func(L *lua.LState) int {
		store := L.ToString(1)
		useStore(store)
		return 0
	}))

	Lua.SetGlobal("unuse", Lua.NewFunction(func(L *lua.LState) int {
		storeName = ""
		isStoreSelected = false
		fmt.Println("Store unselected.")
		return 0
	}))

	Lua.SetGlobal("unuse_store", Lua.NewFunction(func(L *lua.LState) int {
		storeName = ""
		isStoreSelected = false
		fmt.Println("Store unselected.")
		return 0
	}))

	Lua.SetGlobal("create_store", Lua.NewFunction(func(L *lua.LState) int {
		store := L.ToString(1)
		createStore(store)
		return 0
	}))

	Lua.SetGlobal("drop_store", Lua.NewFunction(func(L *lua.LState) int {
		store := L.ToString(1)
		dropStore(store)
		return 0
	}))

	Lua.SetGlobal("set", Lua.NewFunction(func(L *lua.LState) int {
		key := L.ToString(1)
		value := L.ToString(2)
		setKeyValue([]string{key, value})
		return 0
	}))

	Lua.SetGlobal("get", Lua.NewFunction(func(L *lua.LState) int {
		key := L.ToString(1)
		getKeyValue([]string{key})
		return 0
	}))

	Lua.SetGlobal("update", Lua.NewFunction(func(L *lua.LState) int {
		key := L.ToString(1)
		value := L.ToString(2)
		updateKeyValue([]string{key, value})
		return 0
	}))

	Lua.SetGlobal("rename_store", Lua.NewFunction(func(L *lua.LState) int {
		oldName := L.ToString(1)
		newName := L.ToString(2)
		renameStore([]string{"store", oldName, newName})
		return 0
	}))

	Lua.SetGlobal("rename_key", Lua.NewFunction(func(L *lua.LState) int {
		oldKey := L.ToString(1)
		newKey := L.ToString(2)
		renameKey([]string{"key", oldKey, newKey})
		return 0
	}))

	Lua.SetGlobal("delete_key", Lua.NewFunction(func(L *lua.LState) int {
		key := L.ToString(1)
		deleteKey(key)
		return 0
	}))

	Lua.SetGlobal("list_all", Lua.NewFunction(func(L *lua.LState) int {
		getAllKeys() // empty rest slice
		return 0
	}))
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