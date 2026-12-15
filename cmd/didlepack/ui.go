package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"d2lod-bot/internal/didleupdate"
)

// relUIApp is where the optional Flutter window lives in the folder. It sits under bin/ because bin is a top-level name
// every installed launcher's update allow-list and swap already know (the same reason as relOverlay).
const relUIApp = "bin/didle-ui.app"

// relUIDir is the Flutter bundle folder of the Linux and Windows downloads (no links, modes kept by the tar).
const relUIDir = "bin/didle-ui"

// uiFolder reports whether --ui-dir is a plain Flutter bundle folder (linux, windows) rather than a macOS app.
func (in Inputs) uiFolder() bool { return in.OS != "darwin" }

// uiExe is the entry binary the bundle folder must hold.
func (in Inputs) uiExe() string {
	if in.OS == "windows" {
		return "didle-ui.exe"
	}
	return "didle-ui"
}

func (in Inputs) validateUI() error {
	if in.UIDir == "" {
		return nil
	}
	if in.uiFolder() {
		fi, err := os.Stat(filepath.Join(in.UIDir, in.uiExe()))
		if err != nil || !fi.Mode().IsRegular() {
			return fmt.Errorf("--ui-dir %q is not a Flutter bundle folder: %s is missing", in.UIDir, in.uiExe())
		}
		return nil
	}
	for _, p := range []string{"Contents/Info.plist", "Contents/MacOS"} {
		if _, err := os.Stat(filepath.Join(in.UIDir, p)); err != nil {
			return fmt.Errorf("--ui-dir %q is not an app bundle: %s is missing", in.UIDir, p)
		}
	}
	return nil
}

// checkUILink is the pack-time twin of the extractor's link rule. rel is the slash path below the packed folder; a
// link is allowed only inside bin/didle-ui.app, relative, and resolving to a name inside that app.
func checkUILink(rel, target string) error {
	return didleupdate.CheckLink(rel, target, 0, relUIApp)
}

// copyUIApp copies the app tree keeping symlinks (checked as for the archive) and file modes.
func copyUIApp(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		to := filepath.Join(dst, rel)
		fi, err := os.Lstat(p)
		if err != nil {
			return err
		}
		switch {
		case fi.IsDir():
			return os.MkdirAll(to, 0o755)
		case fi.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			if err := checkUILink(relUIApp+"/"+filepath.ToSlash(rel), target); err != nil {
				return err
			}
			return os.Symlink(target, to)
		case fi.Mode().IsRegular():
			return copyFile(p, to, fi.Mode().Perm())
		}
		return fmt.Errorf("%s is not a plain file, folder or symlink", p)
	})
}

// copyUIFolder copies a Flutter bundle folder keeping file modes and refusing every symlink: only the macOS update
// path admits links, so a link here would break the update of every Linux and Windows install.
func copyUIFolder(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		to := filepath.Join(dst, rel)
		fi, err := os.Lstat(p)
		if err != nil {
			return err
		}
		switch {
		case fi.Mode()&os.ModeSymlink != 0:
			return fmt.Errorf("--ui-dir: %s is a symlink, not allowed in a Linux or Windows bundle", p)
		case fi.IsDir():
			return os.MkdirAll(to, 0o755)
		case fi.Mode().IsRegular():
			return copyFile(p, to, fi.Mode().Perm())
		}
		return fmt.Errorf("--ui-dir: %s is not a plain file or folder", p)
	})
}

// uiText is the SOURCE.txt line for the folder UI. The darwin path adds none (its app is signed and notarised apart).
func (in Inputs) uiText() string {
	if in.UIDir == "" || !in.uiFolder() {
		return ""
	}
	return "  - " + relUIDir + "/" + in.uiExe() + " (the window, a Flutter app), GPL-3.0-or-later, built from the UI source in the bot commit above;\n    its libraries are in " + relUIDir + "/lib/ and its licences in licenses/.\n"
}
