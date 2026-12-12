package watch

import (
	"regexp"
	"strconv"
)

// TipView is the finished item tooltip a native client draws without porting inventory-tip.js: a colour role for the name
// (q-unique and so on, never a hex), the title, the lines with their kind (base, req, prop, eth, sock, meta, note, bad,
// type) and the badges. It is the Go twin of build() in web/inventory-tip.js (S: same cases, ported by reading; the page
// keeps building its own). Additive: old clients ignore the field.
type TipView struct {
	Cls    string    `json:"cls"`
	Title  string    `json:"title"`
	Lines  []TipLine `json:"lines"`
	Badges []string  `json:"badges"`
}

// TipLine is one tooltip line; K is its kind.
type TipLine struct {
	K string `json:"k"`
	T string `json:"t"`
}

var tipArmorLine = regexp.MustCompile(`(?i)^(defen[cs]e|one-hand damage|two-hand damage|throw damage|damage|durability|required|quantity|item level|sockets?|socketed|ethereal|smite damage|chance to block|quality)`)

func tipRange(a, b int) string {
	if a == b {
		return strconv.Itoa(a)
	}
	return strconv.Itoa(a) + " to " + strconv.Itoa(b)
}

// tipViewOf builds the tooltip of a vault row. The vault has no game tip text, no durability and no mark, so only the
// table-built branch of the page's build() applies.
func tipViewOf(it VaultItem) TipView {
	var L []TipLine
	add := func(k, t string) {
		if t != "" {
			L = append(L, TipLine{k, t})
		}
	}
	title := it.Name
	if title == "" {
		title = it.Code
	}
	if b := it.Base; b != nil {
		if b.Name != "" && b.Name != title {
			add("type", b.Name)
		}
		if b.MinAC != 0 || b.MaxAC != 0 {
			add("base", "Base defense: "+tipRange(b.MinAC, b.MaxAC))
		}
		if b.TwoHandedDam && b.TwoMaxDam != 0 {
			add("base", "Two-Hand damage: "+tipRange(b.TwoMinDam, b.TwoMaxDam))
		} else if b.MinDam != 0 || b.MaxDam != 0 {
			w := "One-Hand"
			if b.TwoHandedDam {
				w = "Two-Hand"
			}
			add("base", w+" damage: "+tipRange(b.MinDam, b.MaxDam))
		}
		if b.Block != 0 {
			add("base", "Base chance to block: "+strconv.Itoa(b.Block)+"%")
		}
		if b.Speed != 0 {
			add("base", "Base weapon speed: "+strconv.Itoa(b.Speed))
		}
		if b.Dur != 0 {
			add("base", "Durability: "+strconv.Itoa(b.Dur))
		}
		if b.ReqStr != 0 {
			add("req", "Required strength: "+strconv.Itoa(b.ReqStr))
		}
		if b.ReqDex != 0 {
			add("req", "Required dexterity: "+strconv.Itoa(b.ReqDex))
		}
		if b.ReqLvl != 0 {
			add("req", "Required level: "+strconv.Itoa(b.ReqLvl))
		}
	}
	if it.Ethereal {
		add("eth", "Ethereal (cannot be repaired)")
	}
	if it.Sockets != 0 {
		add("sock", "Socketed (0/"+strconv.Itoa(it.Sockets)+")")
	}
	for _, p := range it.Props {
		add("prop", p)
	}
	if !it.Identified {
		add("bad", "Unidentified")
	} else if len(it.Props) == 0 {
		switch it.Quality {
		case "magic", "rare", "set", "unique", "crafted":
			add("note", "Magic properties are not read on this backend.")
		}
	}
	if it.Level != 0 {
		add("meta", "Item level: "+strconv.Itoa(it.Level))
	}
	if it.SellPrice != 0 {
		exact := !it.Identified || it.Quality == "normal" || it.Quality == "low"
		if exact {
			add("meta", "Sells for "+strconv.Itoa(it.SellPrice)+" gold")
		} else {
			add("meta", "Base price "+strconv.Itoa(it.SellPrice)+" gold (affixes add to it)")
		}
	}
	cls := "q-" + it.Quality
	if it.Quality == "" {
		cls = "q-normal"
	}
	if (it.Quality == "" || it.Quality == "normal" || it.Quality == "superior") && (it.Ethereal || it.Sockets != 0) {
		cls = "q-low"
	}
	return TipView{Cls: cls, Title: title, Lines: append([]TipLine{}, L...), Badges: []string{}}
}
