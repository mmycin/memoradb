// cmd/stop_unix.go
//go:build !windows

package terminator

import (
	"syscall"
)

func TerminateProcess(pid int) error {
	return syscall.Kill(pid, syscall.SIGTERM)
}
