package d2dmerc

import (
	"fmt"
	"regexp"
	"strings"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/merc"
)

// rowRe is the first line of a hire row as d2d's menu verb prints it: "<name> - Lvl: n  Life: n  Def: n  Cost: n"
// (ParseMenuLine collapses the runs of blanks). U: the format comes from the fork's store.cpp:41 as quoted in
// docs/research/hirereader-trace.md and from earlier captures of two rows (docs/d2d-spike.md); no full window was
// captured live.
var rowRe = regexp.MustCompile(`^(.+?) - Lvl: (\d+) Life: (\d+) Def: (\d+) Cost: (\d+)$`)

// ParseOffers turns the lines of the open hire window into offers, in the order shown (Row 0 is the first). Lines
// without "Lvl:" (the NPC name, Cancel, an aura line under a row) are skipped; a line that has it but does not match
// the row format fails the whole read with an error naming the line, so a changed format never yields half a list.
// No rows at all is ErrNoOffers. Class and Aura stay empty: the verb does not print them (the aura needs the fork's
// dump hire, out of scope). Life and defence are validated but MercOffer has no field for them yet.
func ParseOffers(lines []d2dctl.MenuLine) ([]merc.HireOffer, error) {
	var out []merc.HireOffer
	for _, l := range lines {
		if !strings.Contains(l.Text, "Lvl:") {
			continue
		}
		m := rowRe.FindStringSubmatch(l.Text)
		if m == nil {
			return nil, fmt.Errorf("d2dmerc: unreadable hire row %q", l.Text)
		}
		out = append(out, merc.HireOffer{Row: len(out), Name: m[1], Level: atoi(m[2]), Price: atoi(m[5])})
	}
	if len(out) == 0 {
		return nil, ErrNoOffers
	}
	return out, nil
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

// Affordable keeps the offers whose price is within gold. The purse is carried plus stash: the server pays carried
// first, then the stash (docs/research/merc-hire-reader-2026-12-11.md B5), so the caller passes the sum.
func Affordable(offers []merc.HireOffer, gold int) []merc.HireOffer {
	var out []merc.HireOffer
	for _, o := range offers {
		if o.Price <= gold {
			out = append(out, o)
		}
	}
	return out
}
