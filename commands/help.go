package commands

import (
	"os"
	"github.com/mmycin/memoradb/table" // Adjust import path for your RenderTable func
)

// Help shows the list of supported MemoraDB shell commands with descriptions.
func Help() {
	header := []string{"Command", "Description"}
	rows := [][]string{
		{".help", "Show this help message"},
		{"cls", "Clear the screen"},
		{"GET key", "Retrieve value by key"},
		{"SET key = value", "Insert or update a key-value pair"},
		{"UPDATE key = value", "Update an existing key's value"},
		{"DELETE key", "Delete a key-value pair"},
		{"SHOW ALL", "Display all key-value pairs"},
		{"SHOW USER", "Show the current authenticated user"},
		{"CHANGE PASSWORD", "Change the current user password"},
		{"CHANGE USERNAME", "Change the current username"},
		{"CREATE STORE store_name", "Create a new data store"},
		{"USE store_name", "Switch to a data store"},
		{"UNUSE store_name", "Unselect current data store"},
		{"LIST ALL", "List all available stores"},
		{"QUIT", "Exit the MemoraDB shell"},
		{"MODE DEFAULT", "Set the default Shell Mode"},
		{"MODE SCRIPT", "Set the shell to run Lua scripts"},
		{"QUIT", "Exit the MemoraDB shell"},
	}

	table.RenderTable(os.Stdout, header, rows, false)
}
