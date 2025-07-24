package commands


import (
    "os"
    "os/exec"
    "runtime"
)

func ClearScreen() {
    var cmd *exec.Cmd

    switch runtime.GOOS {
    case "windows":
        cmd = exec.Command("cmd", "/c", "cls")
    default: // Unix-like: Linux, macOS, etc.
        cmd = exec.Command("clear")
    }

    cmd.Stdout = os.Stdout
    cmd.Run()
}