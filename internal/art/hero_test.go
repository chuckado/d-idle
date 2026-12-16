package art

import (
	"bytes"
	"errors"
	"image/png"
	"testing"
)

func decode(t *testing.T, s *Store, key string) (w, h int, rgb [3]uint32) {
	t.Helper()
	b, err := s.PNG(key)
	if err != nil {
		t.Fatalf("%s: %v", key, err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	r, g, bl, _ := img.At(1, 0).RGBA()
	return img.Bounds().Dx(), img.Bounds().Dy(), [3]uint32{r >> 8, g >> 8, bl >> 8}
}

func TestPanelCharAndInvAreDifferentHalves(t *testing.T) {
	s, err := Open(synthInstall(t), "")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, k := range []string{"panel-char", "panel-inv"} {
		if w, h, _ := decode(t, s, k); w != panelW || h != panelH {
			t.Errorf("%s %dx%d", k, w, h)
		}
	}
	// Synthetic sheet: the first four frames are 1x1 (index 9), the last four fill their quadrants (11).
	b, _ := s.PNG("panel-char")
	img, _ := png.Decode(bytes.NewReader(b))
	if r, _, _, a := img.At(0, 0).RGBA(); r>>8 != 9 || a == 0 {
		t.Errorf("panel-char top-left = %d, want the stats half (9)", r>>8)
	}
	b, _ = s.PNG("panel-inv")
	img, _ = png.Decode(bytes.NewReader(b))
	if r, _, _, _ := img.At(0, 0).RGBA(); r>>8 != 11 {
		t.Errorf("panel-inv top-left = %d, want the inventory half (11)", r>>8)
	}
}

// Two classes, each with its own palette name: class art uses fechar and tabs use Menu0 (both the Alt table,
// blue channel 4), not the ACT1 table (green 2).
func TestClassKeys(t *testing.T) {
	s, err := Open(synthInstall(t), "")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, code := range []string{"sor", "pal"} {
		for _, kind := range []string{"class", "classtab"} {
			k, err := ClassKey(kind, code)
			if err != nil || !ValidKey(k) {
				t.Fatalf("%s %s: %q %v", kind, code, k, err)
			}
			w, h, rgb := decode(t, s, k)
			if w != 4 || h != 2 {
				t.Errorf("%s %dx%d", k, w, h)
			}
			if rgb[1] != 4 {
				t.Errorf("%s drawn with the wrong palette: %v", k, rgb)
			}
		}
	}
	// Frame 0 only: the Sorceress idle file has two frames.
	if _, _, rgb := decode(t, s, "class-sor"); rgb[0] != 5 {
		t.Errorf("not frame 0: %v", rgb)
	}
}

func TestClassKeyErrors(t *testing.T) {
	if _, err := ClassKey("class", "xyz"); err == nil || !contains(err.Error(), `"xyz"`) {
		t.Errorf("unknown class error = %v", err)
	}
	if _, err := ClassKey("portrait", "sor"); err == nil {
		t.Error("unknown kind accepted")
	}
	for _, k := range []string{"class-xyz", "classtab-", "class-sor-1", "class-SOR", `class-..\x`, "classtab-so"} {
		if ValidKey(k) {
			t.Errorf("%q valid", k)
		}
	}
	s, err := Open(synthInstall(t), "")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.PNG("class-xyz"); !errors.Is(err, ErrBadKey) {
		t.Errorf("class-xyz: %v", err)
	}
	// Valid class, no file in this install: ErrNotFound, never another class's art.
	if _, err := s.PNG("class-ama"); !errors.Is(err, ErrNotFound) {
		t.Errorf("class-ama: %v", err)
	}
}

func contains(s, sub string) bool { return bytes.Contains([]byte(s), []byte(sub)) }
