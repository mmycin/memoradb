package shell

import (
	"fmt"
	"os"

	// "github.com/mmycin/memoradb/engine"
)

// Terminate gracefully shuts down the MemoraDB shell.
func Terminate() {
	// Add any cleanup logic here if needed (flush, close files, etc.)
	// engine.DeleteMemoryStore()
	fmt.Println("\nTerminating session... Goodbye!")
	os.Exit(0)
}
