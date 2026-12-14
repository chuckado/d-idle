package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeFFmpeg writes a shell script that lists the given encoders for `-encoders` (the only call these tests make).
func fakeFFmpeg(t *testing.T, encoders string) string {
	t.Helper()
	dir := t.TempDir()
	body := "#!/bin/sh\nprintf ' V....D %s encoder\\n'\n"
	body = strings.Replace(body, "%s", encoders, 1)
	if err := os.WriteFile(filepath.Join(dir, "ffmpeg"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func tapOptions(codec string) ladderOptions {
	return ladderOptions{on: true, watch: true, video: true, viewAddr: "127.0.0.1:8891", answerAddr: "127.0.0.1:8892", videoSource: "tap", tapURL: "http://127.0.0.1:8893", videoQuality: 5, instance: "i0", videoCodec: codec}
}

// TestWatchVideoCodec: auto uses H.264 when ffmpeg lists an encoder and falls back to MJPEG otherwise; h264 forced refuses at
// start; mjpeg never builds the relay; an unknown codec is refused. Skipped on Windows (a shell script stands in for ffmpeg).
func TestWatchVideoCodecChoice(t *testing.T) {
	if filepath.Separator == '\\' {
		t.Skip("fake ffmpeg is a shell script")
	}
	t.Setenv("PATH", fakeFFmpeg(t, "libx264"))
	for _, c := range []struct {
		codec string
		want  bool
	}{{"", true}, {"auto", true}, {"h264", true}, {"mjpeg", false}} {
		l := tapOptions(c.codec)
		if err := l.validate(false); err != nil {
			t.Fatalf("%q: %v", c.codec, err)
		}
		r, err := l.newH264()
		if err != nil || (r != nil) != c.want {
			t.Errorf("%q: relay %v err %v, want relay %v", c.codec, r != nil, err, c.want)
		}
		if r != nil {
			if enc, fps, key := r.Info(); enc != "libx264" || fps != 25 || key != 12 {
				t.Errorf("info %s %d %d", enc, fps, key)
			}
		}
	}
	if _, err := tapOptions("vp9").newH264(); err == nil {
		t.Error("unknown codec accepted")
	}
	if r, _ := (ladderOptions{videoCodec: "h264"}).newH264(); r != nil {
		t.Error("relay without --watch-video")
	}

	// an ffmpeg without an H.264 encoder: auto falls back, h264 refuses
	t.Setenv("PATH", fakeFFmpeg(t, "mpeg4"))
	if r, err := tapOptions("auto").newH264(); r != nil || err != nil {
		t.Errorf("auto without an encoder: %v %v", r, err)
	}
	if err := tapOptions("h264").validate(false); err == nil || !strings.Contains(err.Error(), "H.264") {
		t.Errorf("forced h264 without an encoder: %v", err)
	}
	// no ffmpeg at all
	t.Setenv("PATH", t.TempDir())
	if r, err := tapOptions("auto").newH264(); r != nil || err != nil {
		t.Errorf("auto without ffmpeg: %v %v", r, err)
	}
	if err := tapOptions("h264").validate(false); err == nil || !strings.Contains(err.Error(), "ffmpeg") {
		t.Errorf("forced h264 without ffmpeg: %v", err)
	}
}
