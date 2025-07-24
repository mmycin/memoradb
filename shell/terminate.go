package shell

import (
	"fmt"
	"os"
)

// Terminate gracefully shuts down the MemoraDB shell.
func Terminate() {
	fmt.Println("\nTerminating session... Goodbye!")
	// Add any cleanup logic here if needed (flush, close files, etc.)

	os.Exit(0)
}
