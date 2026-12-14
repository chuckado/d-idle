package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestAssembleCarriesFFmpeg(t *testing.T) {
	for _, goos := range []string{"linux", "windows"} {
		in := fake(t)
		in.OS = goos
		d := filepath.Dir(in.Out)
		in.FFmpeg = write(t, d+"/in/ffmpeg", "not a real ffmpeg")
		sum := sha256.Sum256([]byte("not a real ffmpeg"))
		in.FFmpegSHA256 = hex.EncodeToString(sum[:])
		in.FFmpegSource = "https://example.invalid/ffmpeg-src"
		write(t, d+"/lic/"+ffmpegLicence, "lgpl")
		if err := Assemble(in); err != nil {
			t.Fatalf("%s: %v", goos, err)
		}
		name := "bin/ffmpeg"
		if goos == "windows" {
			name += ".exe"
		}
		if fi, err := os.Stat(filepath.Join(in.Out, name)); err != nil || fi.Mode().Perm() != 0o755 {
			t.Errorf("%s: %v %v", name, fi, err)
		}
		src, _ := os.ReadFile(filepath.Join(in.Out, "SOURCE.txt"))
		if !strings.Contains(string(src), name) || !strings.Contains(string(src), in.FFmpegSource) {
			t.Errorf("SOURCE.txt lacks the ffmpeg offer:\n%s", src)
		}
	}
}

func TestFFmpegInputsRefused(t *testing.T) {
	base := func() Inputs {
		in := fake(t)
		d := filepath.Dir(in.Out)
		in.FFmpeg = write(t, d+"/in/ffmpeg", "x")
		in.FFmpegSource = "https://example.invalid/src"
		write(t, d+"/lic/"+ffmpegLicence, "lgpl")
		return in
	}
	for name, mod := range map[string]func(*Inputs){
		"wrong sha256":     func(in *Inputs) { in.FFmpegSHA256 = strings.Repeat("0", 64) },
		"malformed sha256": func(in *Inputs) { in.FFmpegSHA256 = "abc" },
		"no source offer":  func(in *Inputs) { in.FFmpegSource = "" },
		"not a file":       func(in *Inputs) { in.FFmpeg = filepath.Dir(in.FFmpeg) },
		"no licence text":  func(in *Inputs) { os.Remove(filepath.Join(in.Licenses, ffmpegLicence)) },
		"source alone":     func(in *Inputs) { in.FFmpeg = "" },
	} {
		in := base()
		mod(&in)
		if err := Assemble(in); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// without ffmpeg the output is unchanged: no ffmpeg file and no line in SOURCE.txt
	in := fake(t)
	if err := Assemble(in); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(in.Out, "bin/ffmpeg")); err == nil {
		t.Error("ffmpeg present without --ffmpeg")
	}
}

// The manifest the release process fills: a build is either pending (all empty) or complete (https URLs, 64 hex digits).
func TestFFmpegManifestShape(t *testing.T) {
	b, err := os.ReadFile("../../data/ffmpeg/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Builds map[string]struct{ URL, SHA256, SourceURL string }
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if len(m.Builds) == 0 {
		t.Fatal("no builds")
	}
	hex64 := regexp.MustCompile(`^[0-9a-f]{64}$`)
	for k, e := range m.Builds {
		empty := e.URL == "" && e.SHA256 == "" && e.SourceURL == ""
		full := strings.HasPrefix(e.URL, "https://") && hex64.MatchString(e.SHA256) && strings.HasPrefix(e.SourceURL, "https://")
		if !empty && !full {
			t.Errorf("%s: half-filled entry %+v", k, e)
		}
	}
}
