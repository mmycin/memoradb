// cmd/stop_windows.go
//go:build windows

package terminator

import (
	"os"
)

func TerminateProcess(pid int) error {
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}
