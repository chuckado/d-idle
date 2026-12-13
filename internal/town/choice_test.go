package town_test

import (
	"context"
	"errors"
	"sort"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town"
)

func choiceIDs(cs []town.ChoiceCand) []uint32 {
	var ids []uint32
	for _, c := range cs {
		ids = append(ids, c.Unit.ID)
	}
	return ids
}

func sameSet(a, b []uint32) bool {
	if len(a) != len(b) {
		return false
	}
	x, y := append([]uint32(nil), a...), append([]uint32(nil), b...)
	sort.Slice(x, func(i, j int) bool { return x[i] < x[j] })
	sort.Slice(y, func(i, j int) bool { return y[i] < y[j] })
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

// ChoiceCandidates lists exactly what each service can take, on two builds; the imbue list is sorted by the hint, a worn
// item is listed with its warning, and nothing that is not equipment (a scroll) is ever a candidate.
func TestChoiceCandidatesPerServiceTwoBuilds(t *testing.T) {
	geartest.Need(t)
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		r := larzukRig(t)
		r.W.Player.Class = class
		r.W.Add("dgr", d2.ContEquipment, 0, 0).Item.Body = d2.BodyRHand
		worn := r.W.Items[len(r.W.Items)-1]
		qui := packItem(r, "qui", d2.QualityNormal, 0, 0)
		cap_ := packItem(r, "cap", d2.QualityNormal, 4, 0)
		lbt := packItem(r, "lbt", d2.QualityNormal, 6, 0) // boots take no sockets
		magic := packItem(r, "ssd", d2.QualityMagic, 8, 0)
		sock := packItem(r, "bsw", d2.QualityNormal, 0, 4)
		packBy(r, sock.ID).Item.Flags |= d2.FlagSocketed
		eth := packItem(r, "vbt", d2.QualityNormal, 2, 4)
		packBy(r, eth.ID).Item.Flags |= d2.FlagEthereal
		packItem(r, "tsc", d2.QualityNormal, 9, 3) // a scroll is "normal" too

		imbue, err := r.T.ChoiceCandidates(town.ChoiceImbue)
		if err != nil {
			t.Fatal(err)
		}
		if want := []uint32{worn.ID, qui.ID, cap_.ID, lbt.ID}; !sameSet(choiceIDs(imbue), want) {
			t.Fatalf("%v imbue: got %v want %v", class, choiceIDs(imbue), want)
		}
		for i, c := range imbue {
			if !c.HasGain || (i > 0 && c.Gain > imbue[i-1].Gain) {
				t.Fatalf("%v imbue: not sorted by the hint at %d: %+v", class, i, imbue)
			}
			if c.Unit.ID == worn.ID && (!c.Worn || len(c.Warns) == 0) {
				t.Fatalf("%v: the worn dagger carries no warning: %+v", class, c)
			}
		}
		socks, err := r.T.ChoiceCandidates(town.ChoiceSockets)
		if err != nil {
			t.Fatal(err)
		}
		if want := []uint32{qui.ID, cap_.ID, worn.ID}; !sameSet(choiceIDs(socks), want) {
			t.Fatalf("%v sockets: got %v want %v", class, choiceIDs(socks), want)
		}
		for _, c := range socks {
			if c.HasGain || c.Sockets < 1 {
				t.Fatalf("%v sockets: %+v", class, c)
			}
		}
		pers, err := r.T.ChoiceCandidates(town.ChoicePersonalize)
		if err != nil {
			t.Fatal(err)
		}
		if want := []uint32{magic.ID}; !sameSet(choiceIDs(pers), want) || pers[0].HasGain {
			t.Fatalf("%v personalize: got %v want %v", class, choiceIDs(pers), want)
		}
		if _, err := r.T.ChoiceCandidates("bogus"); err == nil {
			t.Fatal("an unknown service listed candidates")
		}
	}
}

// PrepareChoice re-checks the rule before anything is sent: a vanished or no longer fitting item is ErrNoTarget (the reward is
// not spent), a worn pick is taken off into the pack.
func TestPrepareChoiceChecksAndTakesOff(t *testing.T) {
	geartest.Need(t)
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		r := charsiRig(t)
		r.W.Player.Class = class
		ssd := r.W.Add("ssd", d2.ContEquipment, 0, 0)
		r.W.Items[len(r.W.Items)-1].Item.Body = d2.BodyRHand
		magic := packItem(r, "cap", d2.QualityMagic, 0, 0)
		ctx := context.Background()
		pk, err := r.T.PrepareChoice(ctx, town.ChoiceImbue, ssd.ID)
		if err != nil || !pk.Worn || packBy(r, ssd.ID).Item.Where != d2.ContInventory {
			t.Fatalf("%v: worn pick: %+v %v", class, pk, err)
		}
		if _, err := r.T.PrepareChoice(ctx, town.ChoiceImbue, 99999); !errors.Is(err, town.ErrNoTarget) {
			t.Fatalf("%v gone: %v", class, err)
		}
		if _, err := r.T.PrepareChoice(ctx, town.ChoiceImbue, magic.ID); !errors.Is(err, town.ErrNoTarget) {
			t.Fatalf("%v magic: %v", class, err)
		}
		if _, err := r.T.PrepareChoice(ctx, "bogus", ssd.ID); err == nil {
			t.Fatalf("%v: unknown service accepted", class)
		}
	}
}

// WalkToService stands the hero next to the NPC (nothing is clicked) and refuses a hero in another act.
func TestWalkToService(t *testing.T) {
	geartest.Need(t)
	r := charsiRig(t)
	r.W.Player.X, r.W.Player.Y = r.Charsi.X+60, r.Charsi.Y+60
	if err := r.T.WalkToService(context.Background(), town.ChoiceImbue); err != nil {
		t.Fatal(err)
	}
	if d := r.W.Player.X - r.Charsi.X; d < -8 || d > 8 || len(r.W.Clicks) != 0 || len(r.Mv.Calls) == 0 {
		t.Fatalf("player %d,%d charsi %d,%d calls %v clicks %v", r.W.Player.X, r.W.Player.Y, r.Charsi.X, r.Charsi.Y, r.Mv.Calls, r.W.Clicks)
	}
	calls := len(r.Mv.Calls)
	if err := r.T.WalkToService(context.Background(), town.ChoiceImbue); err != nil || len(r.Mv.Calls) != calls {
		t.Fatalf("a hero at the NPC walked again: %v %v", err, r.Mv.Calls)
	}
	if err := r.T.WalkToService(context.Background(), town.ChoiceSockets); !errors.Is(err, town.ErrNotInTown) {
		t.Fatalf("act 5 service from act 1: %v", err)
	}
}

// The Horadric Malus is a plain weapon base, but Charsi takes it before the imbue: it must never be offered (run
// 20261213-000142-271236-33d564, act1.tools.malus: the stand-in player picked the Malus, the spend then never found it and
// the reward stayed unspent). Two builds.
func TestChoiceCandidatesSkipQuestItems(t *testing.T) {
	geartest.Need(t)
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		r := larzukRig(t)
		r.W.Player.Class = class
		qui := packItem(r, "qui", d2.QualityNormal, 0, 0)
		malus := packItem(r, "hdm", d2.QualityNormal, 4, 0)
		for _, svc := range []string{town.ChoiceImbue, town.ChoiceSockets} {
			cs, err := r.T.ChoiceCandidates(svc)
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range choiceIDs(cs) {
				if id == malus.ID {
					t.Fatalf("%v %s: the Horadric Malus is offered: %v", class, svc, choiceIDs(cs))
				}
			}
			if svc == town.ChoiceImbue && !sameSet(choiceIDs(cs), []uint32{qui.ID}) {
				t.Fatalf("%v imbue: got %v want just the armor %d", class, choiceIDs(cs), qui.ID)
			}
		}
	}
}
