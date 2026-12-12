package d2dinput

import (
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"d2lod-bot/internal/cheat/d2s"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/input"
)

// saveBytes builds a minimal valid v96 expansion save (layout of cmd/d2bot synthD2S) with a progression byte and the
// difficulty marked as last played.
func saveBytes(name string, class, prog byte, last int, expansion bool) []byte {
	h := make([]byte, 0x2FD)
	binary.LittleEndian.PutUint32(h[0:], d2s.Signature)
	binary.LittleEndian.PutUint32(h[4:], d2s.Version)
	copy(h[0x14:], name)
	if expansion {
		h[0x24] = d2s.FlagExpansion
	}
	h[0x25] = prog
	h[0x28] = class
	h[0x2B] = 1
	h[0xA8+last] = 0x80
	copy(h[0x14F:], "Woo!")
	copy(h[0x279:], "WS")
	copy(h[0x2CA:], "w4")
	b := append(h, 'g', 'f', 0xFF, 0x01)
	b = append(b, 'i', 'f')
	b = append(b, make([]byte, 30)...)
	b = append(b, 'J', 'M', 0, 0)
	binary.LittleEndian.PutUint32(b[8:], uint32(len(b)))
	binary.LittleEndian.PutUint32(b[0xC:], d2s.Checksum(b))
	return b
}

// fakeSelect is a character select: Return opens the difficulty box when progression >= box, otherwise it enters the
// game; in the box only the three pick keys enter (Hell only from hell).
type fakeSelect struct {
	box, hell int
	prog      int
	keys      []string
	inBox     bool
	screen    string
	entered   string
}

func (f *fakeSelect) Key(_ context.Context, k string) error {
	f.keys = append(f.keys, k)
	switch {
	case f.screen == "ingame":
	case f.inBox:
		pick := map[string]string{"r": "normal", "n": "nightmare", "h": "hell"}[k]
		if pick != "" && (pick != "hell" || f.prog >= f.hell) {
			f.inBox, f.screen, f.entered = false, "ingame", pick
		}
	case k == "Return":
		if f.prog >= f.box {
			f.inBox = true
		} else {
			f.screen, f.entered = "ingame", "normal"
		}
	}
	return nil
}

func (f *fakeSelect) State(context.Context) (d2dctl.State, *d2dctl.Reply, error) {
	s := f.screen
	if s == "" {
		s = "charselect"
	}
	return d2dctl.State{Screen: s}, nil, nil
}

func noSleep(context.Context, time.Duration) {}

func TestLoadSavedDifficultyBox(t *testing.T) {
	cases := []struct {
		name        string
		class, prog byte
		last        int
		pick        string
		wantKeys    []string
		wantEntered string
		wantErr     bool
	}{
		{"sorc normal below the box", 1, 0, 0, "", []string{"Return"}, "normal", false},
		{"paladin normal at 4", 3, 4, 0, "", []string{"Return"}, "normal", false},
		{"sorc after baal restarts normal", 1, 5, 0, "", []string{"Return", "r"}, "normal", false},
		{"paladin after baal hops nightmare", 3, 5, 0, "nightmare", []string{"Return", "n"}, "nightmare", false},
		{"paladin nightmare hero restarts nightmare", 3, 10, 1, "", []string{"Return", "n"}, "nightmare", false},
		{"sorc hell unlocked", 1, 10, 1, "hell", []string{"Return", "h"}, "hell", false},
		{"sorc hell locked at 5", 1, 5, 0, "hell", nil, "", true},
		{"paladin nightmare impossible below the box", 3, 0, 0, "nightmare", nil, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "Hero.d2s"), saveBytes("Hero", tc.class, tc.prog, tc.last, true), 0o600); err != nil {
				t.Fatal(err)
			}
			f := &fakeSelect{box: 5, hell: 10, prog: int(tc.prog)}
			err := LoadSaved(context.Background(), f, dir, "Hero", tc.pick, noSleep)
			if (err != nil) != tc.wantErr || (err != nil && !errors.Is(err, input.ErrUnsupported)) {
				t.Fatalf("err %v, want error %v", err, tc.wantErr)
			}
			if len(f.keys) != len(tc.wantKeys) {
				t.Fatalf("keys %v, want %v", f.keys, tc.wantKeys)
			}
			for i := range f.keys {
				if f.keys[i] != tc.wantKeys[i] {
					t.Fatalf("keys %v, want %v", f.keys, tc.wantKeys)
				}
			}
			if f.entered != tc.wantEntered {
				t.Errorf("entered %q, want %q", f.entered, tc.wantEntered)
			}
		})
	}
}

// Without a save folder the start is the old one: Return and nothing else.
func TestLoadSavedNoSaveDir(t *testing.T) {
	f := &fakeSelect{box: 5, hell: 10, prog: 5}
	if err := LoadSaved(context.Background(), f, "", "Hero", "", noSleep); err != nil {
		t.Fatal(err)
	}
	if len(f.keys) != 1 || f.keys[0] != "Return" {
		t.Errorf("keys %v", f.keys)
	}
}
