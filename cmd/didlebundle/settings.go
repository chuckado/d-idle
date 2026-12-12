package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Settings is what the launcher remembers between starts (<data>/didle.json). Flags override and are saved, so the
// second start needs no arguments. The first-run wizard of a later slice writes the same file.
type Settings struct {
	Schema int    `json:"schema,omitempty"` // file format, see SettingsSchema; a file without it loads as 1
	Game   string `json:"game,omitempty"`   // the user's own game folder, read in place
	Name   string `json:"name,omitempty"`   // hero name
	Class  *int   `json:"class,omitempty"`  // d2d class index of a NEW hero; unused once the hero has a save
	Goals  string `json:"goals,omitempty"`  // goal spec of d2bot
	Access string `json:"access,omitempty"` // "loopback" (default), "lan" or "tailscale"; see access.go
	Iface  string `json:"iface,omitempty"`  // access "lan": the interface to listen on when there are several

	UpdateCheck   bool   `json:"update_check,omitempty"`   // opt-in: one startup request that only prints a message; absent means off
	UpdateChannel string `json:"update_channel,omitempty"` // "rc" shows release candidates; empty or "stable" does not

	// Notify chooses the desktop notifications (notify.go). Absent: crash and update-ready only. Additive to schema 1;
	// an older didle ignores it (and drops it when it saves the file).
	Notify *NotifyPrefs `json:"notify,omitempty"`

	// Tray: false turns the Windows tray icon off (tray.go). Absent means on.
	Tray *bool `json:"tray,omitempty"`
}

// SettingsSchema is the didle.json format this binary reads and writes. A newer one is refused rather than
// half-understood (and then overwritten on the next save).
const SettingsSchema = 1

const (
	AccessLoopback = "loopback"
	AccessLAN      = "lan"
	DefaultGoals   = "campaign:normal_act1" // the tester profile's default (deploy/d2d-container/entrypoint.sh)
)

func LoadSettings(file string) (Settings, error) {
	var s Settings
	b, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("%s is not valid settings JSON (%v); fix or delete it", filepath.Base(file), err)
	}
	if s.Schema > SettingsSchema {
		return Settings{}, fmt.Errorf("%s has schema %d but this didle only knows schema %d (%s): it was written by a newer didle; use the didle version that matches it",
			file, s.Schema, SettingsSchema, VersionLine())
	}
	s.Schema = SettingsSchema
	return s, nil
}

// SaveSettings writes atomically (temp file in the same folder, then rename).
func SaveSettings(file string, s Settings) error {
	s.Schema = SettingsSchema
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}

// Validate normalises the settings and says what is missing. An empty access means loopback: a fresh config never
// listens beyond this computer.
func (s Settings) Validate() (Settings, error) {
	s, err := s.ValidateFolder()
	if err != nil {
		return s, err
	}
	if err := ValidName(s.Name); err != nil {
		return s, err
	}
	return s, nil
}

// ValidateFolder is Validate without the hero: what checking the game folder needs (--check names no hero or class).
func (s Settings) ValidateFolder() (Settings, error) {
	if s.Access == "" {
		s.Access = AccessLoopback
	}
	switch s.Access {
	case AccessLoopback, AccessLAN, AccessTailscale:
	default:
		return s, fmt.Errorf("access %q is not known; the choices are loopback, lan and tailscale", s.Access)
	}
	switch s.UpdateChannel {
	case "", "stable", "rc":
	default:
		return s, fmt.Errorf("update_channel %q is not known; the choices are stable and rc", s.UpdateChannel)
	}
	if err := s.Notify.Validate(); err != nil {
		return s, err
	}
	if s.Goals == "" {
		s.Goals = DefaultGoals
	}
	if s.Game == "" {
		return s, errors.New("no game folder: pass --game with the folder of your classic Diablo II 1.14d install")
	}
	return s, nil
}

// Missing lists, one sentence each, what a start cannot do without and the settings lack (game folder, and the hero
// name unless only the folder is being checked).
func (s Settings) Missing(needHero bool) []string {
	var m []string
	if s.Game == "" {
		m = append(m, "the game folder; pass --game with the folder of your classic Diablo II 1.14d install, or run didle once without --check to answer the first-run questions")
	}
	if needHero && s.Name == "" {
		m = append(m, "the hero name; pass --name (2 to 15 letters), or run didle once without --check to answer the first-run questions")
	}
	return m
}

var heroName = regexp.MustCompile(`^[A-Za-z]([A-Za-z_-]*[A-Za-z])?$`)

// ValidName is Diablo II's rule (2 to 15 letters, an inner - or _), the same the container entrypoint applies.
func ValidName(n string) error {
	if n == "" {
		return errors.New("no hero name: pass --name (2 to 15 letters)")
	}
	if len(n) < 2 || len(n) > 15 || !heroName.MatchString(n) {
		return fmt.Errorf("hero name %q is not allowed: 2 to 15 letters, an inner - or _ is fine", n)
	}
	return nil
}

// HasSave tells whether the hero already has a save where the launcher's d2d keeps it: <data>/save (fsys rooted at
// the data root), because the plan sets D2D_USER_DIR=<data> on every OS (fork userdir.hpp, tag didle-line-20261201).
// A saved hero is loaded from Character Select, otherwise a new one is created (TASK-25 live defect: checking only
// one of the two places created a NEW hero over the saved one at every restart).
func HasSave(data fs.FS, name string) bool {
	return globSave(data, path.Join("save", name+".d2s"))
}

// HasLegacySave finds a hero in the places d2d used before D2D_USER_DIR was set (XDG folders inside the data folder,
// the container layout). d2d no longer looks there, so a hit means "move it", never "load it".
func HasLegacySave(data fs.FS, name string) bool {
	return globSave(data, path.Join("instances", "*", "d2d", "config", "d2d", "save", name+".d2s")) ||
		globSave(data, path.Join("config", "d2d", "save", name+".d2s"))
}

func globSave(data fs.FS, pat string) bool {
	m, _ := fs.Glob(data, pat)
	return len(m) > 0
}

// ActiveHero is the hero the player last switched to or created: the supervisor writes <data>/instances/<inst>/active-char
// on every Character Select switch (internal/charsel, entrypoint.sh reads it the same way). It counts only when the name
// is valid and the hero has a save in <data>/save; "" otherwise. didle.json "name" is the first hero the wizard saw and
// is never updated by a switch, so without this every reopen played the first hero.
func ActiveHero(data fs.FS) string {
	files, _ := fs.Glob(data, path.Join("instances", "*", "active-char"))
	got := ""
	for _, f := range files {
		b, err := fs.ReadFile(data, f)
		if err != nil {
			continue
		}
		n := strings.TrimSpace(string(b))
		if ValidName(n) == nil && HasSave(data, n) {
			got = n
		}
	}
	return got
}
