package art

import (
	"fmt"
	"image"
	"image/draw"
	"regexp"
)

// Hero-screen keys (card artkeyshero, docs/research/ui-game-art-source-2026-12-16.md):
//
//	panel-char       the character-stats sheet, frames 0 to 3 of invchar.dc6 (invchar6.dc6 as fallback)
//	class-<code>     the class idle animation of the front-end, frame 0 (<xx>NU1.dc6)
//	classtab-<code>  the class tab banner of BIGMENU (<class>tab.dc6), frame 0
//
// <code> is the skills.txt charclass code (ama, sor, ...), the same code the skill icon keys use.
const (
	frontEndDir = `data\global\ui\FrontEnd\`
	bigMenuDir  = `data\global\ui\BIGMENU\`
	palDir      = `data\global\palette\`

	// Palettes, by name. panel-char uses ACT1 like every panel (V: the lowest neighbour-pixel roughness of
	// eight candidate palettes on invchar frame 0). Class idle art uses fechar (V: roughness 5.4 and 9.2 on the
	// Sorceress and Paladin files against 9.0 and 11.4 for the next best, menu4; judged by a number, no viewer).
	// Class tab banners use Menu0 (S: the lowest roughness on both tested files, 36x29 pixels, so a weak
	// signal; U until someone looks at it).
	palPanel = `ACT1\pal.dat`
	palClass = `fechar\pal.dat`
	palTab   = `Menu0\pal.dat`
)

// classArt names the front-end files of a class: the folder (also the tab file prefix) and the two-letter
// prefix of the animation files. Keyed by the charclass code like skillFiles.
var classArt = map[string]struct{ folder, prefix string }{
	"ama": {"amazon", "AM"}, "sor": {"sorceress", "SO"}, "nec": {"necromancer", "NE"}, "pal": {"paladin", "PA"},
	"bar": {"barbarian", "BA"}, "ass": {"assassin", "AS"}, "dru": {"druid", "DZ"},
}

var classKey = regexp.MustCompile(`^(class|classtab)-([a-z]{3})$`)

// ClassKey is the art key of kind "class" or "classtab" for a class code. An unknown class is an error that
// names it; there is no fallback to another class.
func ClassKey(kind, code string) (string, error) {
	if kind != "class" && kind != "classtab" {
		return "", fmt.Errorf("art: unknown class art kind %q", kind)
	}
	if _, ok := classArt[code]; !ok {
		return "", fmt.Errorf("art: no front-end art for class %q", code)
	}
	return kind + "-" + code, nil
}

func validClassKey(key string) bool {
	m := classKey.FindStringSubmatch(key)
	if m == nil {
		return false
	}
	_, ok := classArt[m[2]]
	return ok
}

// palette returns the decoded palette at palDir+name, cached for the life of the store.
func (s *Store) palette(name string) (*Palette, error) {
	if name == palPanel {
		return s.pal, nil
	}
	s.mu.Lock()
	p, ok := s.pals[name]
	s.mu.Unlock()
	if ok {
		return p, nil
	}
	raw, err := s.read(palDir + name)
	if err != nil {
		return nil, err
	}
	if p, err = ParsePalette(raw); err != nil {
		return nil, err
	}
	s.mu.Lock()
	if s.pals == nil {
		s.pals = map[string]*Palette{}
	}
	s.pals[name] = p
	s.mu.Unlock()
	return p, nil
}

func (s *Store) renderClass(key string) (image.Image, error) {
	m := classKey.FindStringSubmatch(key)
	c := classArt[m[2]]
	file, pal := frontEndDir+c.folder+`\`+c.prefix+`NU1.dc6`, palClass
	if m[1] == "classtab" {
		file, pal = bigMenuDir+c.folder+`tab.dc6`, palTab
	}
	fr, err := s.frames(file)
	if err != nil {
		return nil, err
	}
	p, err := s.palette(pal)
	if err != nil {
		return nil, err
	}
	return fr[0].Image(p), nil
}

// panelChar composes the character-stats panel, frames 0 to 3 of the sheet like the inventory half.
func (s *Store) panelChar() (image.Image, error) { return s.panelSheet(0) }

// panelSheet composes the 2x2 sheet whose frames start at first. invchar.dc6 is tried before invchar6.dc6.
func (s *Store) panelSheet(first int) (image.Image, error) {
	var lastErr error
	for _, name := range []string{"invchar.dc6", "invchar6.dc6"} {
		fr, err := s.frames(panelDir + name)
		if err != nil {
			lastErr = err
			continue
		}
		if len(fr) < first+4 {
			lastErr = fmt.Errorf("art: %s has %d frames, want 8", name, len(fr))
			continue
		}
		dst := image.NewNRGBA(image.Rect(0, 0, panelW, panelH))
		for i, at := range panelQuadrants {
			f := fr[first+i]
			draw.Draw(dst, image.Rectangle{at, at.Add(image.Pt(f.W, f.H))}, f.Image(s.pal), image.Point{}, draw.Src)
		}
		return dst, nil
	}
	return nil, lastErr
}
