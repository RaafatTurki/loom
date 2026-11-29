//go:build windows

package platform

import (
	"os"
	"os/exec"
	"syscall"
)

func OwnGroup(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}

func Stop(p *os.Process, exited <-chan struct{}) { p.Kill() }
