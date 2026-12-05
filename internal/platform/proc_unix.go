//go:build !windows

package platform

import (
	"os/exec"
	"syscall"
)

// Detach makes cmd outlive us and ignore our Ctrl+C.
func Detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }
