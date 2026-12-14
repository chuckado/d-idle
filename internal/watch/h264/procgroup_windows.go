//go:build windows

package h264

import "os/exec"

// groupKill: the default Cancel (kill the process) stands; ffmpeg starts no children of its own.
func groupKill(cmd *exec.Cmd) {}
