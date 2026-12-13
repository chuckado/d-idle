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

func (in Inputs) validateUI() error {
	if in.UIDir == "" {
		return nil
	}
	if in.OS != "darwin" {
		return fmt.Errorf("--ui-dir needs --os darwin (the app bundle carries symlinks only the macOS update path admits)")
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
