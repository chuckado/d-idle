// Command machocheck is the macOS counterpart of the Linux ABI step of .github/workflows/didle-release.yml.
// It reads every Mach-O file under the given paths with the standard library (no otool, so it also runs on Linux) and
// fails when one is not arm64 only, needs a newer macOS than -max-minos, or links something that is neither a system
// library nor shipped inside the bundle (a Homebrew path would work on the build runner and fail on a clean Mac).
//
//	machocheck [-max-minos 15.0] PATH...
package main

import (
	"debug/macho"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// allowed install-name prefixes: system libraries and the bundle's own d2d/lib.
var allowed = []string{"/usr/lib/", "/System/Library/", "@executable_path/lib/", "@loader_path/"}

const (
	lcVersionMinMacOSX = 0x24
	lcBuildVersion     = 0x32
)

func main() {
	max := flag.String("max-minos", "15.0", "highest minimum macOS version a file may require")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: machocheck [-max-minos 15.0] PATH...")
		os.Exit(64)
	}
	n, problems, err := check(flag.Args(), *max, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "machocheck:", err)
		os.Exit(1)
	}
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, "machocheck:", p)
	}
	if n == 0 {
		fmt.Fprintln(os.Stderr, "machocheck: no Mach-O file found")
		os.Exit(1)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
}

// check walks the roots and returns the number of Mach-O files seen and one line per violation.
func check(roots []string, maxMinos string, log io.Writer) (int, []string, error) {
	limit, err := parseVersion(maxMinos)
	if err != nil {
		return 0, nil, err
	}
	var n int
	var problems []string
	for _, root := range roots {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || !d.Type().IsRegular() { // symlinks name files that are walked on their own
				return err
			}
			ps, ok, err := checkFile(p, root, limit)
			if err != nil {
				return err
			}
			if ok {
				n++
				fmt.Fprintf(log, "ok-checked %s\n", p)
			}
			problems = append(problems, ps...)
			return nil
		})
		if err != nil {
			return n, problems, err
		}
	}
	return n, problems, nil
}

func checkFile(p, root string, limit uint32) (problems []string, isMacho bool, err error) {
	f, err := macho.Open(p)
	if err != nil {
		var fe *macho.FormatError
		if !errors.As(err, &fe) {
			return nil, false, err
		}
		ff, ferr := macho.OpenFat(p)
		if ferr != nil {
			return nil, false, nil // not a Mach-O file (licence text, VERSION, ...)
		}
		defer ff.Close()
		// A fat container holding exactly one arm64 slice is what CocoaPods builds ship; check that slice. The
		// path stays the container's own, so @loader_path and @executable_path resolve from where the file lies.
		if len(ff.Arches) == 1 && ff.Arches[0].File != nil && ff.Arches[0].Cpu == macho.CpuArm64 {
			ps, err := checkMacho(ff.Arches[0].File, p, root, limit)
			return ps, true, err
		}
		var archs []string
		for _, a := range ff.Arches {
			if a.File == nil {
				archs = append(archs, "unreadable")
			} else {
				archs = append(archs, a.Cpu.String())
			}
		}
		return []string{fmt.Sprintf("%s: universal binary (arm64 only expected; slices: %s)", p, strings.Join(archs, ", "))}, true, nil
	}
	defer f.Close()
	ps, err := checkMacho(f, p, root, limit)
	return ps, true, err
}

// checkMacho runs the per-binary checks on one thin Mach-O (or the slice of a fat container lying at p).
func checkMacho(f *macho.File, p, root string, limit uint32) (problems []string, err error) {
	if f.Cpu != macho.CpuArm64 {
		problems = append(problems, fmt.Sprintf("%s: cpu %v, want arm64", p, f.Cpu))
	}
	libs, err := f.ImportedLibraries()
	if err != nil {
		return nil, err
	}
	for _, l := range libs {
		ok := false
		for _, pre := range allowed {
			ok = ok || strings.HasPrefix(l, pre)
		}
		reason := ""
		if !ok && strings.HasPrefix(l, "@rpath/") {
			ok, reason = resolveRpath(f, p, root, l)
		}
		if !ok {
			if reason != "" {
				reason = ": " + reason
			}
			problems = append(problems, fmt.Sprintf("%s: links %s (not a system library, not inside the bundle%s)", p, l, reason))
		}
	}
	if v, found := minos(f); !found {
		problems = append(problems, p+": no minimum macOS version in the load commands")
	} else if v > limit {
		problems = append(problems, fmt.Sprintf("%s: needs macOS %s, newer than %s", p, fmtVersion(v), fmtVersion(limit)))
	}
	return problems, nil
}

// resolveRpath resolves an @rpath/<x> import through the LC_RPATH entries of f (the binary at p) and accepts it only
// when a candidate is a regular file that, after symlink resolution, lies inside root. The reason names why not.
func resolveRpath(f *macho.File, p, root, lib string) (bool, string) {
	own := rpathsOf(f)
	app, inApp := enclosingApp(p)
	var mainRp []string
	if inApp {
		mainRp = mainRpaths(app)
	}
	if len(own) == 0 && len(mainRp) == 0 {
		if inApp {
			return false, "no LC_RPATH, main executable has no matching rpath"
		}
		return false, "no LC_RPATH"
	}
	rootReal, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false, "bundle root unreadable"
	}
	if st, err := os.Stat(rootReal); err == nil && !st.IsDir() {
		rootReal = filepath.Dir(rootReal)
	}
	rest := strings.TrimPrefix(lib, "@rpath/")
	execDir, execOK := executableDir(f, p)
	found, outside := false, false
	try := func(rpaths []string, loaderDir, execDir string, execOK bool) bool {
		for _, rp := range rpaths {
			var base string
			switch {
			case strings.HasPrefix(rp, "@loader_path/") || rp == "@loader_path":
				base = filepath.Join(loaderDir, strings.TrimPrefix(rp, "@loader_path"))
			case strings.HasPrefix(rp, "@executable_path/") || rp == "@executable_path":
				if !execOK {
					continue
				}
				base = filepath.Join(execDir, strings.TrimPrefix(rp, "@executable_path"))
			case filepath.IsAbs(rp):
				base = rp
			default: // @rpath or anything else is never expanded again
				continue
			}
			real, err := filepath.EvalSymlinks(filepath.Join(base, rest))
			if err != nil {
				continue
			}
			if st, err := os.Stat(real); err != nil || !st.Mode().IsRegular() {
				continue
			}
			found = true
			if rel, err := filepath.Rel(rootReal, real); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				return true
			}
			outside = true
		}
		return false
	}
	if try(own, filepath.Dir(p), execDir, execOK) {
		return true, ""
	}
	// dyld also searches the LC_RPATH entries of the images that loaded this one, up to the main executable; the load
	// chain is unknown from a file alone, so the main executable of the enclosing app stands in for it.
	if inApp {
		macos := filepath.Join(app, "Contents", "MacOS")
		if try(mainRp, macos, macos, true) {
			return true, ""
		}
	}
	if outside {
		return false, "resolves outside the bundle"
	}
	if !found {
		if inApp && len(mainRp) == 0 {
			return false, "not found through any LC_RPATH, main executable has no matching rpath"
		}
		return false, "not found through any LC_RPATH"
	}
	return false, ""
}

func rpathsOf(f *macho.File) []string {
	var rp []string
	for _, l := range f.Loads {
		if r, ok := l.(*macho.Rpath); ok {
			rp = append(rp, r.Path)
		}
	}
	return rp
}

// enclosingApp returns the nearest *.app directory above p.
func enclosingApp(p string) (string, bool) {
	for d := filepath.Dir(p); ; d = filepath.Dir(d) {
		if strings.HasSuffix(d, ".app") {
			return d, true
		}
		if parent := filepath.Dir(d); parent == d {
			return "", false
		}
	}
}

var mainRpathCache = map[string][]string{}

// mainRpaths lists the LC_RPATH entries of the Mach-O files directly in app/Contents/MacOS, cached per app.
func mainRpaths(app string) []string {
	if rp, ok := mainRpathCache[app]; ok {
		return rp
	}
	var rp []string
	ents, _ := os.ReadDir(filepath.Join(app, "Contents", "MacOS"))
	for _, e := range ents {
		path := filepath.Join(app, "Contents", "MacOS", e.Name())
		if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() {
			continue
		}
		if f, err := macho.Open(path); err == nil {
			rp = append(rp, rpathsOf(f)...)
			f.Close()
		} else if ff, err := macho.OpenFat(path); err == nil {
			for _, a := range ff.Arches {
				if a.File != nil {
					rp = append(rp, rpathsOf(a.File)...)
				}
			}
			ff.Close()
		}
	}
	mainRpathCache[app] = rp
	return rp
}

// executableDir is the directory @executable_path stands for. A file alone cannot say which executable loads it, so
// the choice is: the file's own directory when it is an executable (app binary in Contents/MacOS, or a plain tool);
// for a library or framework binary the Contents/MacOS of the nearest enclosing *.app; otherwise unknown
// (the @executable_path rpath is then skipped and the import stays a problem).
func executableDir(f *macho.File, p string) (string, bool) {
	if f.Type == macho.TypeExec {
		return filepath.Dir(p), true
	}
	for d := filepath.Dir(p); ; d = filepath.Dir(d) {
		if strings.HasSuffix(d, ".app") {
			return filepath.Join(d, "Contents", "MacOS"), true
		}
		if parent := filepath.Dir(d); parent == d {
			return "", false
		}
	}
}

// minos reads the minimum macOS version (packed x<<16|y<<8|z) from LC_BUILD_VERSION or the older LC_VERSION_MIN_MACOSX.
func minos(f *macho.File) (uint32, bool) {
	for _, l := range f.Loads {
		raw, ok := l.(macho.LoadBytes)
		if !ok || len(raw) < 16 {
			continue
		}
		switch f.ByteOrder.Uint32(raw) {
		case lcBuildVersion:
			if f.ByteOrder.Uint32(raw[8:]) == 1 { // platform 1 = macOS
				return f.ByteOrder.Uint32(raw[12:]), true
			}
		case lcVersionMinMacOSX:
			return f.ByteOrder.Uint32(raw[8:]), true
		}
	}
	return 0, false
}

func parseVersion(s string) (uint32, error) {
	var v [3]uint32
	parts := strings.Split(s, ".")
	if len(parts) > 3 {
		return 0, fmt.Errorf("bad version %q", s)
	}
	for i, p := range parts {
		n, err := strconv.ParseUint(p, 10, 8)
		if err != nil {
			return 0, fmt.Errorf("bad version %q", s)
		}
		v[i] = uint32(n)
	}
	return v[0]<<16 | v[1]<<8 | v[2], nil
}

func fmtVersion(v uint32) string { return fmt.Sprintf("%d.%d.%d", v>>16, v>>8&0xff, v&0xff) }
