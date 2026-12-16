// Package loadout is the player's combat loadout, schema didle.loadout/1 (docs/design/combat-loadout-2026-11-28.md,
// card loadoutmodel): one file per hero, an ordered list of skill slots by NAME, or a pointer to a preset the hero
// follows (the class example, another shipped profile, or Auto). It compiles to the delivery.Rotation the Fighter
// reads. It knows no class and no skill: classes, skills and their delivery come from the capability table, presets
// from the caller (internal/combat writes presets from profiles.json, internal/agency writes Auto).
package loadout

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Schema is the file schema this package reads and writes.
const Schema = "didle.loadout/1"

// MaxSlots is the slot cap: the game's own hotkey count (design 4.5; U as a product number, Q4).
const MaxSlots = 16

// Follow values. A preset is "preset:<id>" with the id of a shipped preset of the class.
const (
	FollowOwn     = ""
	FollowExample = "example"
	FollowAuto    = "auto"
	presetPrefix  = "preset:"
)

// File is one hero's loadout as stored.
type File struct {
	Schema string `json:"schema"`
	Class  string `json:"class"`
	Follow string `json:"follow"`
	Name   string `json:"name,omitempty"`
	Slots  []Slot `json:"slots,omitempty"`
}

// Slot is one entry of an own list. The slot's use is not stored: it is the skill's delivery purpose.
type Slot struct {
	Skill string `json:"skill"`
	// When is a conjunction of words (option B, data/loadout/words.json): the slot applies only while all hold.
	When []Word `json:"when,omitempty"`
	// Sealed marks a phrase copied from a preset with a word the account has not learned.
	Sealed bool `json:"sealed,omitempty"`
}

// Word is one condition of a slot.
type Word struct {
	Word string `json:"word"`
	N    int    `json:"n,omitempty"`
}

// Example is the file of a hero that has none: it follows its class example, which is today's behaviour.
func Example(class string) *File {
	return &File{Schema: Schema, Class: class, Follow: FollowExample}
}

// Decode parses a file strictly: an unknown field, a wrong schema or trailing data is an error.
func Decode(b []byte) (*File, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var f File
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("loadout: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("loadout: trailing data after the object")
	}
	if f.Schema != Schema {
		return nil, fmt.Errorf("loadout: schema %q, want %q", f.Schema, Schema)
	}
	return &f, nil
}

// Encode writes the file as indented JSON with a final newline.
func (f *File) Encode() ([]byte, error) {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// PresetID returns the id of a "preset:<id>" follow, "" otherwise.
func (f *File) PresetID() string {
	if id, ok := strings.CutPrefix(f.Follow, presetPrefix); ok {
		return id
	}
	return ""
}

// Validation codes (design 3.2). The editor shows the text, the API returns the code.
const (
	CodeClassMismatch    = "class_mismatch"
	CodeSkillUnknown     = "skill_unknown"
	CodeSkillOtherClass  = "skill_other_class"
	CodeSkillUnsupported = "skill_unsupported"
	CodeSkillBlocked     = "skill_blocked"
	CodeWordUnknown      = "word_unknown"
	CodeTooManySlots     = "too_many_slots"
	CodeFollowUnknown    = "follow_unknown"
	CodeFollowWithSlots  = "follow_with_slots"
)

// Problem is one validation finding. Slot is the 0-based slot index, -1 for the file.
type Problem struct {
	Code string `json:"code"`
	Slot int    `json:"slot"`
	Text string `json:"text"`
}

func (p Problem) String() string {
	if p.Slot < 0 {
		return p.Code + ": " + p.Text
	}
	return fmt.Sprintf("%s (slot %d): %s", p.Code, p.Slot+1, p.Text)
}

// Error carries every problem of a file.
type Error struct{ Problems []Problem }

func (e *Error) Error() string {
	s := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		s[i] = p.String()
	}
	return "loadout: " + strings.Join(s, "; ")
}

// Validate checks the file for a hero of class heroClass against the capability table and the presets of the class.
// A slot whose skill the hero has not learned is not an error (it simply never applies).
func Validate(f *File, heroClass string, caps *Caps, lib *Library) error {
	var ps []Problem
	add := func(code string, slot int, format string, a ...any) {
		ps = append(ps, Problem{Code: code, Slot: slot, Text: fmt.Sprintf(format, a...)})
	}
	if f.Class == "" || f.Class != heroClass {
		add(CodeClassMismatch, -1, "file is for %q, hero is %q", f.Class, heroClass)
	}
	switch {
	case f.Follow == FollowOwn:
	case f.Follow == FollowExample:
		if lib == nil || lib.Example == nil {
			add(CodeFollowUnknown, -1, "no example for %q", heroClass)
		}
	case f.Follow == FollowAuto:
		if lib == nil || lib.Auto == nil {
			add(CodeFollowUnknown, -1, "no Auto preset for %q", heroClass)
		}
	case f.PresetID() != "":
		if lib == nil || lib.Presets[f.PresetID()] == nil {
			add(CodeFollowUnknown, -1, "no preset %q for %q", f.PresetID(), heroClass)
		}
	default:
		add(CodeFollowUnknown, -1, "follow %q is not example, auto or preset:<id>", f.Follow)
	}
	if f.Follow != FollowOwn && len(f.Slots) > 0 {
		add(CodeFollowWithSlots, -1, "following %q takes no slots", f.Follow)
	}
	if len(f.Slots) > MaxSlots {
		add(CodeTooManySlots, -1, "%d slots, most is %d", len(f.Slots), MaxSlots)
	}
	words, _ := ShippedWords() // a table that does not load leaves every word unknown
	for i, s := range f.Slots {
		ps = append(ps, wordProblems(words, caps, i, s)...)
		row, ok := caps.Row(s.Skill)
		switch {
		case !ok:
			add(CodeSkillUnknown, i, "%q is not a known skill", s.Skill)
		case row.Class != "" && row.Class != heroClass:
			add(CodeSkillOtherClass, i, "%q is a %s skill, not %s", s.Skill, row.Class, heroClass)
		case row.Blocked:
			add(CodeSkillBlocked, i, "%s: not supported yet", s.Skill) // no reason: the evidence is engineering, not a hint
		default:
			if u, why := caps.Use(s.Skill); u.Role == "" && u.Lane != LaneMove {
				add(CodeSkillUnsupported, i, "%q: not supported yet (%s)", s.Skill, why)
			}
		}
	}
	if f.Follow == FollowOwn {
		ps = append(ps, fallbackProblem(f, caps)...)
	}
	if len(ps) > 0 {
		return &Error{Problems: ps}
	}
	return nil
}
