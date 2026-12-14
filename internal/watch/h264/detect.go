package h264

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// FindFFmpeg returns the ffmpeg to run: an explicit path, else next to the executable (exeDir/ffmpeg and
// exeDir/bin/ffmpeg: the bundle puts it in bin/ with the bot), else PATH. An empty exeDir skips that step.
func FindFFmpeg(explicit, exeDir string) (string, error) {
	if explicit != "" {
		if fi, err := os.Stat(explicit); err != nil || fi.IsDir() {
			return "", errors.New("ffmpeg " + explicit + " is not a file")
		}
		return explicit, nil
	}
	name := "ffmpeg"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if exeDir != "" {
		for _, p := range []string{filepath.Join(exeDir, name), filepath.Join(exeDir, "bin", name)} {
			if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
				return p, nil
			}
		}
	}
	p, err := exec.LookPath("ffmpeg")
	if err != nil {
		return "", errors.New("ffmpeg was not found next to the bot or on PATH")
	}
	return p, nil
}

// ChooseEncoder asks the binary which H.264 encoders it has (ffmpeg -encoders) and picks the best for goos: a hardware
// one first (videotoolbox on macOS, VAAPI on Linux when the render node exists), then libx264 (software; GPL builds
// only, see docs/ffmpeg-packaging.md). It returns an error naming what is missing; the caller then serves MJPEG.
// Run is a seam for tests (default: exec the binary); stat checks the render node (default os.Stat).
func ChooseEncoder(binary, goos, renderNode string, run func(ctx context.Context, name string, arg ...string) ([]byte, error), stat func(string) (os.FileInfo, error)) (Encoder, error) {
	if run == nil {
		run = func(ctx context.Context, name string, arg ...string) ([]byte, error) {
			return exec.CommandContext(ctx, name, arg...).Output()
		}
	}
	if stat == nil {
		stat = os.Stat
	}
	if renderNode == "" {
		renderNode = "/dev/dri/renderD128"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := run(ctx, binary, "-hide_banner", "-encoders")
	if err != nil {
		return "", errors.New("ffmpeg did not list its encoders: " + err.Error())
	}
	has := func(name string) bool {
		for _, ln := range strings.Split(string(out), "\n") {
			if f := strings.Fields(ln); len(f) >= 2 && f[1] == name && strings.HasPrefix(f[0], "V") {
				return true
			}
		}
		return false
	}
	switch {
	case goos == "darwin" && has("h264_videotoolbox"):
		return Videot, nil
	case goos == "linux" && has("h264_vaapi") && func() bool { _, e := stat(renderNode); return e == nil }():
		return VAAPI, nil
	case has("libx264"):
		return X264, nil
	}
	return "", errors.New("this ffmpeg has no usable H.264 encoder (needs h264_videotoolbox, h264_vaapi or libx264)")
}
