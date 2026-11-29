//go:build !windows

package platform

import (
	"os"
	"os/exec"
	"syscall"
	"time"
)

func OwnGroup(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func Stop(p *os.Process, exited <-chan struct{}) {
	syscall.Kill(-p.Pid, syscall.SIGTERM)
	go func() {
		select {
		case <-exited:
		case <-time.After(5 * time.Second):
			syscall.Kill(-p.Pid, syscall.SIGKILL)
		}
	}()
}
