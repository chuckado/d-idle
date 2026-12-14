//go:build !windows

package h264

import (
	"os/exec"
	"syscall"
)

// groupKill puts the encoder in its own process group and makes cancelling kill the whole group, so no ffmpeg child
// outlives the bot's stop (never pkill by name).
func groupKill(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
