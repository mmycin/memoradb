package commands

var Commands = []Command{
	{"PING", "Check if the DB engine is running"},
	{".HELP", "Show this help message"},
	{"CLS", "Clear the screen"},
	{"CURRENT STORE", "Show the current data store"},
	{"GET key", "Retrieve value by key"},
	{"SET key = value", "Insert or update a key-value pair"},
	{"UPDATE key = value", "Update an existing key's value"},
	{"DELETE key", "Delete a key-value pair"},
	{"DROP store_name", "Delete a data store"},
	{"SHOW STORES", "Show all available data stores"},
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
}