//go:build windows

package terminator

import (
	"syscall"
)

const DETACHED_PROCESS = 0x00000008
const CREATE_NEW_PROCESS_GROUP = 0x00000200

func GetDetachedAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		CreationFlags: DETACHED_PROCESS | CREATE_NEW_PROCESS_GROUP,
	}
}

