package combat

import (
	"fmt"
	"strings"
	"time"

	"d2lod-bot/internal/d2"
)

// Logging only (card escapelog): none of this changes what Decide returns. It answers, from the death logs, why the hero
// died with a portal scroll in the kit and no portal cast (docs/probes/deathsum-2026-12-16.md).

// escapeGap is the least time between two escape-blocked lines with the same guard, wanted and final action. A change
// of any of the three logs at once, so the first occurrence of each case is never swallowed.
const escapeGap = 3 * time.Second

func isEscape(a SafetyAction) bool {
	return a == TownPortal || a == Chicken || a == CrowdAbandon
}

// EscapeBlock says which rule kept the safety layer from an escape it wanted.
type EscapeBlock struct {
	Guard  string // meleeCastGuard, softcoreReflex, potionFirst, override (a later pack or refill rule)
	Wanted SafetyAction
	Reason string
}

// EscapeBlocked reports whether the safety layer wanted to escape in a fight (a town portal, a chicken or a crowd
// abandon) and final, the action it ended with, is none of those. in is the input Decide saw. Pure.
func EscapeBlocked(in SafetyInput, final SafetyAction) (EscapeBlock, bool) {
	if !in.InFight || in.InTown || in.Max <= 0 || in.Life <= 0 || isEscape(final) {
		return EscapeBlock{}, false
	}
	base := decideBase(in)
	if isEscape(base) {
		if b, why := in.castBlocked(); base == TownPortal && b && Decide(in) != TownPortal {
			return EscapeBlock{"meleeCastGuard", base, why}, true
		}
		if Decide(in) != base {
			return EscapeBlock{"decide", base, ""}, true
		}
		return EscapeBlock{"override", base, ""}, true
	}
	// below the chicken line the rule drinks (or, softcore, fights on) instead of leaving
	if pct(in.Life, in.Max) <= in.chickenLine() {
		g := "potionFirst"
		if in.Softcore {
			g = "softcoreReflex"
		}
		return EscapeBlock{g, Chicken, "life at or under the chicken line, chose " + final.String()}, true
	}
	return EscapeBlock{}, false
}

// noteEscapeBlocked writes one line when EscapeBlocked says an escape was wanted and not taken. hasScroll is whether a
// town portal scroll or tome is in the snapshot's kit (not in.HasPortal, which a staged boss run or a portal back-off clears).
func (f *Fighter) noteEscapeBlocked(in SafetyInput, final SafetyAction, snap *d2.Snapshot) {
	b, ok := EscapeBlocked(in, final)
	if !ok {
		return
	}
	k := "escapeBlocked/" + b.Guard + "/" + b.Wanted.String() + "/" + final.String()
	now := f.now()
	f.diagMu.Lock()
	if at, seen := f.evidAt[k]; seen && now.Sub(at) < escapeGap {
		f.diagMu.Unlock()
		return
	}
	if f.evidAt == nil {
		f.evidAt = map[string]time.Time{}
	}
	f.evidAt[k] = now
	f.diagMu.Unlock()
	hasScroll := snap.Inventory != nil && f.portalItem(snap) != nil
	f.info("escape blocked", "guard", b.Guard, "wanted", b.Wanted.String(), "final", final.String(), "life", pct(in.Life, in.Max),
		"adjacent", in.Adjacent, "crowd", in.Crowd, "scroll", hasScroll, "staged", in.Staged, "reason", b.Reason)
}

// Drink is one potion drunk, for the death line.
type Drink struct {
	Kind PotionKind
	Tier int
	At   time.Time
}

const drinkRingMax = 16

// noteDrinkTier appends to the ring of recent drinks. Called from noteDrunk with dmu held.
func (f *Fighter) noteDrinkTier(k PotionKind, tier int, now time.Time) {
	f.drinks = append(f.drinks, Drink{k, tier, now})
	if n := len(f.drinks) - drinkRingMax; n > 0 {
		f.drinks = append([]Drink(nil), f.drinks[n:]...)
	}
}

// RecentDrinks lists the potions drunk within the window before now, oldest first (for the death autopsy).
func (f *Fighter) RecentDrinks(window time.Duration) []Drink {
	f.dmu.Lock()
	defer f.dmu.Unlock()
	now := f.now()
	var out []Drink
	for _, d := range f.drinks {
		if now.Sub(d.At) <= window {
			out = append(out, d)
		}
	}
	return out
}

// DrinkTiers formats drinks as "healing:t3@2s,rejuvenation:t1@7s" (seconds before now), newest first.
func DrinkTiers(ds []Drink, now time.Time) string {
	var b strings.Builder
	for i := len(ds) - 1; i >= 0; i-- {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%s:t%d@%ds", ds[i].Kind, ds[i].Tier, int(now.Sub(ds[i].At).Round(time.Second)/time.Second))
	}
	return b.String()
}
