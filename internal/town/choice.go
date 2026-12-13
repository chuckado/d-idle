package town

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/loot"
	"d2lod-bot/internal/plandata"
)

// The item choice (docs/design/imbue-socket-ui-2026-12-07.md, card C2): the player picks the item of Charsi's imbue,
// Larzuk's sockets and Anya's personalize in the UI. This file is the town's side: the list of items a service can take
// (Town.ChoiceCandidates, the split of PickImbue and PickSocket), the take-off of a worn pick (PrepareChoice) and the walk
// to the NPC (WalkToService). The talk layer (internal/talk/choice.go) turns it into the board's ChoiceSource.

// The services, as the quest board names them (questboard.ServiceImbue and its siblings).
const (
	ChoiceImbue       = "imbue"
	ChoiceSockets     = "sockets"
	ChoicePersonalize = "personalize"
)

// PersonalizeFlow is Anya's reward. U live: nobody has opened her window; the class is V (quest.AnyaNPC, `drehya`), Path is
// empty because no click flow exists (the fork's item service verb is the way; see talk/choice.go).
var PersonalizeFlow = ServiceFlow{Name: "personalize", Act: 5, NPC: 512}

// ChoiceFlow is the flow of a choice service; an unknown service is an error naming it.
func ChoiceFlow(service string) (ServiceFlow, error) {
	switch service {
	case ChoiceImbue:
		return ImbueFlow, nil
	case ChoiceSockets:
		return SocketFlow, nil
	case ChoicePersonalize:
		return PersonalizeFlow, nil
	}
	return ServiceFlow{}, fmt.Errorf("town: unknown item service %q", service)
}

// choiceRule is what a service accepts: data, one row per service (U live for the personalize row; the fork's verb answers
// not_eligible for anything the game refuses, so a too wide row costs one refused pick, never a spent reward).
type choiceRule struct {
	Plain     bool  // white or superior, not ethereal, not socketed (plainBase)
	Sockets   bool  // the base takes sockets at all
	Qualities []int // any of these (empty: no quality rule)
}

var choiceRules = map[string]choiceRule{
	ChoiceImbue:   {Plain: true},
	ChoiceSockets: {Plain: true, Sockets: true},
	// S, d2 player knowledge: Anya names magic, rare, set, unique and crafted items. Whether an item already carries a name
	// is not readable offline (U), so the list may include one the game then refuses (not_eligible).
	ChoicePersonalize: {Qualities: []int{d2.QualityMagic, d2.QualityRare, d2.QualitySet, d2.QualityUnique, d2.QualityCrafted}},
}

// ChoiceCand is one item a service can take, with what the UI card shows.
type ChoiceCand struct {
	Unit    d2.Unit
	Name    string
	Slot    string // weapon, torso, head, ...
	Worn    bool
	Base    string
	Quality string // normal | superior | magic | rare | set | unique | crafted
	Usable  bool
	// Gain is the gear score hint (imbue only): the expected rare's score over what is worn in the slot, times the class's
	// slot weight. HasGain is false for sockets and personalize.
	Gain    float64
	HasGain bool
	// Sockets is what Larzuk gives this base; Runeword names the best runeword that fits it ("" when none).
	Sockets  int
	Runeword string
	Stats    []string
	Warns    []string

	slot0 int     // body location of its first slot
	after float64 // imbue: the score of the imbued rare
}

var qualityWord = map[int]string{
	d2.QualityLow: "low", d2.QualityNormal: "normal", d2.QualitySuperior: "superior", d2.QualityMagic: "magic",
	d2.QualitySet: "set", d2.QualityRare: "rare", d2.QualityUnique: "unique", d2.QualityCrafted: "crafted",
}

// eligible is the service's rule on one carried item (the unit is in the pack or the main weapon set).
func (r choiceRule) eligible(db *data.DB, u d2.Unit, st d2.Stats) bool {
	it := u.Item
	if it == nil {
		return false
	}
	if r.Plain && !plainBase(u, st) {
		return false
	}
	if r.Sockets {
		if u.Class < 0 || u.Class >= len(db.Items) || ExpectedSockets(db, db.Items[u.Class], it.ILvl) <= 0 {
			return false
		}
	}
	if len(r.Qualities) > 0 {
		ok := false
		for _, q := range r.Qualities {
			ok = ok || it.Quality == q
		}
		if !ok {
			return false
		}
	}
	return true
}

// ChoiceCandidates lists what the service can take from a fresh read of the pack and the main worn set: equipment only
// (a plain scroll or potion is also "normal"), best hint first, then pack order. Pure over the snapshot; the same rule
// PrepareChoice re-checks before anything is sent.
func (t *Town) ChoiceCandidates(service string) ([]ChoiceCand, error) {
	rule, ok := choiceRules[service]
	if !ok {
		return nil, fmt.Errorf("town: unknown item service %q", service)
	}
	s, err := t.current()
	if err != nil {
		return nil, err
	}
	return choiceCands(t.e.Data, s.Player, s.Inventory, t.statsOf, rule, service, t.nameOf), nil
}

func choiceCands(db *data.DB, p *d2.Player, inv *d2.Inventory, stats StatsFn, rule choiceRule, service string, name func(d2.Unit) string) []ChoiceCand {
	weights, _ := plandata.ImbueSlotWeights(strings.ToLower(p.Class.String()))
	worn := map[int]float64{}
	type entry struct {
		c     ChoiceCand
		order int
		rank  float64
	}
	var out []entry
	for i, u := range inv.Items {
		if u.Item == nil {
			continue
		}
		in := u.Item.Where == d2.ContInventory
		eq := u.Item.Where == d2.ContEquipment && u.Item.Body < d2.BodyAltR
		if !in && !eq {
			continue
		}
		st := stats(u)
		lc := leveler.Candidate(db, p, u, st)
		if eq {
			worn[u.Item.Body] = lc.Score
		}
		if lc.Slots == nil || !rule.eligible(db, u, st) {
			continue
		}
		// A quest item is a plain weapon or armor base (the Horadric Malus) but the NPC takes it first: never offered.
		if u.Class >= 0 && u.Class < len(db.Items) && loot.QuestCode(db.Items[u.Class].Code) {
			continue
		}
		c := ChoiceCand{Unit: u, Name: name(u), Worn: eq, Usable: lc.Usable, Slot: slotNames[lc.Slots[0]], slot0: lc.Slots[0],
			Quality: qualityWord[u.Item.Quality]}
		if u.Class >= 0 && u.Class < len(db.Items) {
			c.Base = db.Items[u.Class].Name
		}
		switch service {
		case ChoiceImbue:
			rare := u
			it := *u.Item
			it.Quality, it.Flags = d2.QualityRare, it.Flags&^d2.FlagIdentified
			rare.Item = &it
			c.Stats = []string{"no magic properties"}
			c.HasGain = true
			c.after = leveler.Candidate(db, p, rare, nil).Score
		case ChoiceSockets:
			c.Stats = []string{"no magic properties"}
			if u.Class >= 0 && u.Class < len(db.Items) {
				c.Sockets = ExpectedSockets(db, db.Items[u.Class], u.Item.ILvl)
			}
			if v, rw := bestRuneword(db, u, nil); v > 0 {
				c.Runeword = rw
			}
		case ChoicePersonalize:
			c.Stats = []string{fmt.Sprintf("%d magic properties", len(st))}
		}
		if eq {
			c.Warns = append(c.Warns, "worn: it is taken off first")
		}
		if !lc.Usable {
			c.Warns = append(c.Warns, "you cannot use it yet")
		}
		if c.Runeword != "" {
			c.Warns = append(c.Warns, "a runeword wants this base: "+c.Runeword)
		}
		out = append(out, entry{c: c, order: i})
	}
	// Second pass: the imbue hint needs the worn score of the item's slot, known once the whole pack was read.
	for i := range out {
		e := &out[i]
		if e.c.HasGain {
			e.c.Gain = (e.c.after - worn[e.c.slot0]) * slotWeight(weights, e.c.slot0)
			e.rank = e.c.Gain
		}
	}
	if service == ChoiceSockets {
		for i := range out {
			v, _ := bestRuneword(db, out[i].c.Unit, nil)
			out[i].rank = v
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].rank != out[j].rank {
			return out[i].rank > out[j].rank
		}
		return out[i].order < out[j].order
	})
	cs := make([]ChoiceCand, len(out))
	for i := range out {
		cs[i] = out[i].c
	}
	return cs
}

// PrepareChoice is the step before the spend: in the service's act, the item is still carried and still passes the
// service's rule (else ErrNoTarget: nothing was sent, the reward is not spent), and a worn pick is taken off into the pack.
// It returns the pick with the unit as it is in the pack now.
func (t *Town) PrepareChoice(ctx context.Context, service string, item uint32) (Pick, error) {
	f, err := ChoiceFlow(service)
	if err != nil {
		return Pick{}, err
	}
	rule := choiceRules[service]
	_, pk, err := t.serviceTarget(ctx, f, func(s *d2.Snapshot) (Pick, error) {
		u, ok := findIn(s.Inventory, item)
		if !ok || u.Item == nil {
			return Pick{}, fmt.Errorf("%w: item %d", ErrNoTarget, item)
		}
		if w := u.Item.Where; w != d2.ContInventory && !(w == d2.ContEquipment && u.Item.Body < d2.BodyAltR) {
			return Pick{}, fmt.Errorf("%w: item %d is not in the pack or worn", ErrNoTarget, item)
		}
		if !rule.eligible(t.e.Data, u, t.statsOf(u)) {
			return Pick{}, fmt.Errorf("%w: %s no longer fits the %s", ErrNoTarget, t.nameOf(u), service)
		}
		return Pick{Unit: u, Name: t.nameOf(u), Worn: u.Item.Where == d2.ContEquipment, Why: "the player's choice"}, nil
	})
	return pk, err
}

// serviceRange is how close the hero must stand to the NPC before the verb is asked, in subtiles. The game checks 50
// units (V fork, item service); the walk goes to the usual talk distance, well inside it.
const serviceRange = maxInteractDist * 2

// WalkToService walks the hero next to the service's NPC (the walk is the town's usual one: the unit when it is in the
// table, else the NPC's preset position) and returns nil when the hero stands within talking reach. ErrNotInTown when the
// hero is not in the NPC's act town.
func (t *Town) WalkToService(ctx context.Context, service string) error {
	f, err := ChoiceFlow(service)
	if err != nil {
		return err
	}
	s, err := t.current()
	if err != nil {
		return err
	}
	if a := ActOfLevel(s.Player.Area); a == nil || a.No != f.Act {
		return fmt.Errorf("%w: %s needs act %d", ErrNotInTown, f.Name, f.Act)
	}
	npc, have := findNPC(s, []int{f.NPC})
	if have && dist(npc.X, npc.Y, s.Player.X, s.Player.Y) <= serviceRange {
		return nil
	}
	return t.approach(ctx, npc, have, t.npcPreset(f.NPC))
}
