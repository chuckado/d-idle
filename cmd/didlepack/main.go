// Command didlepack assembles the portable d.idle folder (docs/standalone-bundle.md, docs/standalone-bundle2.md)
// from binaries somebody already built, and optionally packs it into a deterministic .tar.gz or .zip. It copies files and
// writes SOURCE.txt and VERSION; it builds nothing and contains no engine source or patch.
//
//	didlepack --out DIR --version V --didle F --d2bot F --d2dview F --d2d F [--lib F]... --licenses DIR \
//	    --d2d-repo URL --d2d-commit HASH [--d2d-tag T] --bot-repo URL --bot-commit HASH [--bot-tag T] [--os linux|windows|darwin] [--ui-dir didle-ui.app] [--tar FILE.tar.gz] [--zip FILE.zip]
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

type listFlag []string

func (l *listFlag) String() string     { return strings.Join(*l, ",") }
func (l *listFlag) Set(v string) error { *l = append(*l, v); return nil }

// defaultVersion is what --version defaults to: `git describe` of the current folder (so a tagged checkout gives its
// tag), "dev" when git or a tag history is not there. The result must still pass the same check as an explicit value.
func defaultVersion() string {
	out, err := exec.Command("git", "describe", "--tags", "--always", "--dirty").Output()
	if v := strings.TrimSpace(string(out)); err == nil && versionRE.MatchString(v) {
		return v
	}
	return "dev"
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("didlepack", flag.ContinueOnError)
	fl.SetOutput(stderr)
	var in Inputs
	var libs listFlag
	tar := fl.String("tar", "", "also write a deterministic .tar.gz of the folder here")
	zipOut := fl.String("zip", "", "also write a deterministic .zip of the folder here (the Windows download)")
	fl.StringVar(&in.OS, "os", "", "target system: linux (default), windows (.exe names, DLLs next to d2d.exe) or darwin (linux layout; dylibs go to d2d/lib)")
	fl.StringVar(&in.Out, "out", "", "folder to create (must not exist)")
	fl.StringVar(&in.Version, "version", "", "bundle version, e.g. 0.1.0 (default: git describe of the current folder, else dev). Build didle with the same value: -ldflags \"-X main.bundleVersion=V\" so didle --version agrees with SOURCE.txt and VERSION")
	fl.StringVar(&in.Didle, "didle", "", "the launcher binary")
	fl.StringVar(&in.D2Bot, "d2bot", "", "the bot binary")
	fl.StringVar(&in.D2DView, "d2dview", "", "the tap binary")
	fl.StringVar(&in.D2D, "d2d", "", "the fork's d2d binary")
	fl.Var(&libs, "lib", "a shared library d2d links (repeatable); goes to d2d/lib/")
	fl.StringVar(&in.Licenses, "licenses", "", "folder with the licence texts (must hold GPL-3.0.txt)")
	fl.StringVar(&in.UIDir, "ui-dir", "", "optional: with --os darwin a built and signed didle-ui.app (tools/macsign.sh --app) for bin/didle-ui.app, the tar keeps its in-bundle symlinks; with linux or windows a Flutter bundle folder holding didle-ui[.exe], lib/, data/ for bin/didle-ui/ (symlinks refused)")
	fl.StringVar(&in.FFmpeg, "ffmpeg", "", "optional: the ffmpeg binary for the H.264 live video (docs/ffmpeg-packaging.md); goes to bin/ffmpeg[.exe]; needs --ffmpeg-source and licenses/FFmpeg-LICENSE.txt")
	fl.StringVar(&in.FFmpegSHA256, "ffmpeg-sha256", "", "optional: refuse the ffmpeg file unless it has this sha256 (data/ffmpeg/manifest.json)")
	fl.StringVar(&in.FFmpegSource, "ffmpeg-source", "", "public https URL of the source of that exact ffmpeg build (the LGPL offer written into SOURCE.txt)")
	fl.StringVar(&in.Overlay, "overlay", "", "folder with excel/*.txt, the d.idle table fragments (data/overlay/didle-v1); goes to d2d/overlay/")
	fl.StringVar(&in.D2DRepo, "d2d-repo", "", "public URL of the d2d source")
	fl.StringVar(&in.D2DCommit, "d2d-commit", "", "full commit hash the d2d binary was built from")
	fl.StringVar(&in.D2DTag, "d2d-tag", "", "tag of that commit (optional)")
	fl.StringVar(&in.BotRepo, "bot-repo", "", "public URL of the bot source")
	fl.StringVar(&in.BotCommit, "bot-commit", "", "full commit hash the Go binaries were built from")
	fl.StringVar(&in.BotTag, "bot-tag", "", "tag of that commit (optional)")
	if err := fl.Parse(args); err != nil {
		return 64
	}
	in.Libs = libs
	if in.Version == "" {
		in.Version = defaultVersion()
	}
	if err := Assemble(in); err != nil {
		fmt.Fprintf(stderr, "didlepack: %v\n", err)
		return 64
	}
	fmt.Fprintf(stdout, "assembled %s\n", in.Out)
	if *tar != "" {
		if err := WriteTarGz(in.Out, "didle-"+in.Version, *tar); err != nil {
			fmt.Fprintf(stderr, "didlepack: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "wrote %s\n", *tar)
	}
	if *zipOut != "" {
		if err := WriteZip(in.Out, "didle-"+in.Version, *zipOut); err != nil {
			fmt.Fprintf(stderr, "didlepack: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "wrote %s\n", *zipOut)
	}
	return 0
}
