package shell

import (
	"fmt"

	"strings"

	"github.com/fatih/color" 
	"github.com/mmycin/memoradb/engine/commands"
	"github.com/mmycin/memoradb/engine/services"
	lua "github.com/yuin/gopher-lua"
)

var Lua *lua.LState = lua.NewState()

// InitLua registers all Go functions to Lua environment once
func InitLua() {
	Lua.SetGlobal("help", Lua.NewFunction(func(L *lua.LState) int {
		commands.LuaHelp()
		return 0
	}))

	Lua.SetGlobal("cls", Lua.NewFunction(func(L *lua.LState) int {
		commands.ClearScreen()
		return 0
	}))
	
	Lua.SetGlobal("ping", Lua.NewFunction(func(L *lua.LState) int {
		fmt.Println("PONG")
		return 0
	}))

	Lua.SetGlobal("change_password", Lua.NewFunction(func(L *lua.LState) int {
		services.ChangePassword()
		return 0
	}))

	Lua.SetGlobal("change_username", Lua.NewFunction(func(L *lua.LState) int {
		username := L.ToString(1)
		services.ChangeUsername(username)
		return 0
	}))

	Lua.SetGlobal("show_stores", Lua.NewFunction(func(L *lua.LState) int {
		services.ShowStores()
		return 0
	}))

	Lua.SetGlobal("show_user", Lua.NewFunction(func(L *lua.LState) int {
		services.ShowUser()
		return 0
	}))

	Lua.SetGlobal("use", Lua.NewFunction(func(L *lua.LState) int {
		store := L.ToString(1)
		services.UseStore(store)
		return 0
	}))

	Lua.SetGlobal("use_store", Lua.NewFunction(func(L *lua.LState) int {
		store := L.ToString(1)
		services.UseStore(store)
		return 0
	}))

	Lua.SetGlobal("unuse", Lua.NewFunction(func(L *lua.LState) int {
		services.Unuse()
		fmt.Println("Store unselected.")
		return 0
	}))

	Lua.SetGlobal("unuse_store", Lua.NewFunction(func(L *lua.LState) int {
		services.Unuse()
		fmt.Println("Store unselected.")
		return 0
	}))

	Lua.SetGlobal("create_store", Lua.NewFunction(func(L *lua.LState) int {
		store := L.ToString(1)
		services.CreateStore(store)
		return 0
	}))

	Lua.SetGlobal("drop_store", Lua.NewFunction(func(L *lua.LState) int {
		store := L.ToString(1)
		services.DropStore(store)
		return 0
	}))

	Lua.SetGlobal("set", Lua.NewFunction(func(L *lua.LState) int {
		key := L.ToString(1)
		value := L.ToString(2)
		services.SetKeyValue([]string{key, value})
		return 0
	}))

	Lua.SetGlobal("get", Lua.NewFunction(func(L *lua.LState) int {
		key := L.ToString(1)
		services.GetKeyValue([]string{key})
		return 0
	}))

	Lua.SetGlobal("update", Lua.NewFunction(func(L *lua.LState) int {
		key := L.ToString(1)
		value := L.ToString(2)
		services.UpdateKeyValue([]string{key, value})
		return 0
	}))

	Lua.SetGlobal("rename_store", Lua.NewFunction(func(L *lua.LState) int {
		oldName := L.ToString(1)
		newName := L.ToString(2)
		services.RenameStore([]string{"store", oldName, newName})
		return 0
	}))

	Lua.SetGlobal("rename_key", Lua.NewFunction(func(L *lua.LState) int {
		oldKey := L.ToString(1)
		newKey := L.ToString(2)
		services.RenameKey([]string{"key", oldKey, newKey})
		return 0
	}))

	Lua.SetGlobal("delete_key", Lua.NewFunction(func(L *lua.LState) int {
		key := L.ToString(1)
		services.DeleteKey(key)
		return 0
	}))

	Lua.SetGlobal("list_all", Lua.NewFunction(func(L *lua.LState) int {
		services.GetAllKeys() // empty rest slice
		return 0
	}))

	Lua.SetGlobal("export_csv", Lua.NewFunction(func(L *lua.LState) int {
		fileName := L.ToString(1)
		services.ExportToCSV(fileName)
		fmt.Println("OK")
		return 0
	}))

	Lua.SetGlobal("export_json", Lua.NewFunction(func(L *lua.LState) int {
		fileName := L.ToString(1)
		services.ExportToJSON(fileName)
		fmt.Println("OK")
		return 0
	}))

	Lua.SetGlobal("export_markdown", Lua.NewFunction(func(L *lua.LState) int {
		fileName := L.ToString(1)	
		services.ExportToMarkdown(fileName)
		fmt.Println("OK")
		return 0
	}))

	Lua.SetGlobal("export_yaml", Lua.NewFunction(func(L *lua.LState) int {
		fileName := L.ToString(1)
		services.ExportToYAML(fileName)
		fmt.Println("OK")
		return 0
	}))

	Lua.SetGlobal("export_html", Lua.NewFunction(func(L *lua.LState) int {
		fileName := L.ToString(1)
		services.ExportToHTMLTable(fileName)
		fmt.Println("OK")
		return 0
	}))

	Lua.SetGlobal("export_sqlite", Lua.NewFunction(func(L *lua.LState) int {
		fileName := L.ToString(1)
		services.ExportToSQLite(fileName)
		fmt.Println("OK")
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