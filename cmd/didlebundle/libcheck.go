package main

import (
	"bufio"
	"debug/elf"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Linux dependency check: d2d is a dynamic ELF whose NEEDED libraries are not all in the bundle (libcurl, libstorm,
// SDL3's X11/audio stack come from the system). Without this a missing one shows up as the loader's one-line error
// from a child process. Pure Go (debug/elf), nothing is executed. V (2026-12-01): the 0.1.0 tarball's d2d lists
// libstorm.so.9 and libcurl.so.4 as NEEDED and ships neither; RPATH is $ORIGIN/lib (readelf -d).

// systemLibDirs is where the loader looks after LD_LIBRARY_PATH and RPATH when the ld.so.cache is not read (the cache
// is a private binary format; /etc/ld.so.conf and the Debian multiarch folders cover the usual layouts).
var systemLibDirs = []string{
	"/lib/x86_64-linux-gnu", "/usr/lib/x86_64-linux-gnu", "/lib64", "/usr/lib64", "/lib", "/usr/lib", "/usr/local/lib",
}

// libHints names the package that provides a library, for the message. Debian/Ubuntu first, Fedora second.
var libHints = map[string]string{
	"libcurl.so.4":    "libcurl4 (Debian/Ubuntu) or libcurl (Fedora)",
	"libstorm.so.9":   "libstorm9 (Debian/Ubuntu) or StormLib (Fedora, Arch)",
	"libSDL3.so.0":    "libsdl3-0 (Debian 13/Ubuntu 25.04+) or SDL3",
	"libopenal.so.1":  "libopenal1 (Debian/Ubuntu) or openal-soft",
	"libsndio.so.7":   "libsndio7.0 (Debian/Ubuntu) or sndio",
	"libdecor-0.so.0": "libdecor-0-0 (Debian/Ubuntu) or libdecor",
	"libz.so.1":       "zlib1g (Debian/Ubuntu) or zlib",
	"libbz2.so.1.0":   "libbz2-1.0 (Debian/Ubuntu) or bzip2-libs",
	// The Flutter window (bin/didle-ui/): GTK3 and libmpv for the video (S: Flutter Linux and media_kit requirements).
	"libgtk-3.so.0": "libgtk-3-0 (Debian/Ubuntu) or gtk3 (Fedora, Arch)",
	"libmpv.so.2":   "libmpv2 (Debian/Ubuntu) or mpv-libs (Fedora) or mpv (Arch)",
	"libmpv.so.1":   "libmpv1 (older Debian/Ubuntu) or mpv-libs",
}

// LibReport is the result of CheckLibs.
type LibReport struct {
	Missing   []string // sonames no search folder holds
	NeedGlibc string   // highest GLIBC_x.y any checked file imports, "" when none
	HaveGlibc string   // highest GLIBC_x.y the system libc.so.6 defines, "" when it was not found
}

// OK is true when nothing is missing and the system glibc is at least as new as the files need (unknown: ok).
func (r LibReport) OK() bool { return len(r.Missing) == 0 && !r.GlibcTooOld() }

func (r LibReport) GlibcTooOld() bool {
	return r.NeedGlibc != "" && r.HaveGlibc != "" && cmpVer(r.NeedGlibc, r.HaveGlibc) > 0
}

// Message is the one paragraph a person can act on.
func (r LibReport) Message() string { return r.MessageFor("d2d") }

// MessageFor is Message for another program (the bundled window).
func (r LibReport) MessageFor(prog string) string {
	var parts []string
	if len(r.Missing) > 0 {
		var m []string
		for _, n := range r.Missing {
			if h := libHints[n]; h != "" {
				n += " (package " + h + ")"
			}
			m = append(m, n)
		}
		parts = append(parts, prog+" needs system libraries this computer lacks: "+strings.Join(m, ", ")+
			". Install them with your package manager and start again")
	}
	if r.GlibcTooOld() {
		parts = append(parts, fmt.Sprintf("%s needs glibc %s but this system has %s; use a newer distribution "+
			"(or a release built on an older one)", prog, strings.TrimPrefix(r.NeedGlibc, "GLIBC_"), strings.TrimPrefix(r.HaveGlibc, "GLIBC_")))
	}
	return strings.Join(parts, ". ")
}

// CheckLibs inspects the d2d binary and every .so in libDir. ldPath is the value of LD_LIBRARY_PATH. A file that is not
// an ELF (a test stand-in) is skipped; an unreadable folder is just not searched.
func CheckLibs(daemon, libDir, ldPath string, sys []string) LibReport {
	var rep LibReport
	files := []string{daemon}
	if es, err := os.ReadDir(libDir); err == nil {
		for _, e := range es {
			if !e.IsDir() && strings.Contains(e.Name(), ".so") {
				files = append(files, filepath.Join(libDir, e.Name()))
			}
		}
	}
	dirs := []string{libDir}
	for _, d := range strings.Split(ldPath, ":") {
		if d != "" {
			dirs = append(dirs, d)
		}
	}
	dirs = append(dirs, sys...)
	have := map[string]bool{} // sonames the bundle itself ships
	for _, f := range files[1:] {
		have[filepath.Base(f)] = true
	}
	miss := map[string]bool{}
	for _, f := range files {
		ef, err := elf.Open(f)
		if err != nil {
			continue
		}
		libs, _ := ef.ImportedLibraries()
		if syms, err := ef.ImportedSymbols(); err == nil {
			for _, s := range syms {
				if strings.HasPrefix(s.Version, "GLIBC_") && cmpVer(s.Version, rep.NeedGlibc) > 0 {
					rep.NeedGlibc = s.Version
				}
			}
		}
		ef.Close()
		for _, l := range libs {
			if !have[l] && !inDirs(dirs, l) {
				miss[l] = true
			}
		}
	}
	for l := range miss {
		rep.Missing = append(rep.Missing, l)
	}
	sort.Strings(rep.Missing)
	for _, d := range dirs {
		if v := definedGlibc(filepath.Join(d, "libc.so.6")); v != "" {
			rep.HaveGlibc = v
			break
		}
	}
	return rep
}

func inDirs(dirs []string, name string) bool {
	for _, d := range dirs {
		if _, err := os.Stat(filepath.Join(d, name)); err == nil {
			return true
		}
	}
	return false
}

// definedGlibc is the highest GLIBC_x.y version the libc at path defines ("" if it is not one).
func definedGlibc(path string) string {
	ef, err := elf.Open(path)
	if err != nil {
		return ""
	}
	defer ef.Close()
	vs, err := ef.DynamicVersions()
	if err != nil {
		return ""
	}
	best := ""
	for _, v := range vs {
		if strings.HasPrefix(v.Name, "GLIBC_") && !strings.HasPrefix(v.Name, "GLIBC_PRIVATE") && cmpVer(v.Name, best) > 0 {
			best = v.Name
		}
	}
	return best
}

// cmpVer compares "GLIBC_2.9" with "GLIBC_2.43" numerically ("" is lowest).
func cmpVer(a, b string) int {
	pa, pb := verParts(a), verParts(b)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

func verParts(s string) []int {
	_, s, _ = strings.Cut(s, "_")
	if s == "" {
		return nil
	}
	var out []int
	for _, p := range strings.Split(s, ".") {
		n, _ := strconv.Atoi(p)
		out = append(out, n)
	}
	return out
}

// ldSoConfDirs reads /etc/ld.so.conf (and its include globs) for extra library folders.
func ldSoConfDirs(file string) []string {
	f, err := os.Open(file)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line, _, _ := strings.Cut(sc.Text(), "#")
		line = strings.TrimSpace(line)
		switch {
		case line == "":
		case strings.HasPrefix(line, "include "):
			pat := strings.TrimSpace(strings.TrimPrefix(line, "include "))
			if !filepath.IsAbs(pat) {
				pat = filepath.Join(filepath.Dir(file), pat)
			}
			m, _ := filepath.Glob(pat)
			for _, g := range m {
				out = append(out, ldSoConfDirs(g)...)
			}
		case strings.HasPrefix(line, "/"):
			out = append(out, line)
		}
	}
	return out
}

// systemDirs is the search list used for real: the fixed folders plus ld.so.conf.
func systemDirs() []string {
	return append(append([]string(nil), ldSoConfDirs("/etc/ld.so.conf")...), systemLibDirs...)
}
