package combat

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/merc"
)

// semSim is the sim with the semantic Belt verb; every other SemanticInput method stays nil (never called here).
type semSim struct {
	*sim
	input.SemanticInput
	belts []beltCall
	err   error
}

type beltCall struct {
	slot int
	merc bool
}

func (s *semSim) Belt(slot int, m bool) error {
	s.belts = append(s.belts, beltCall{slot, m})
	return s.err
}

func mercHarness(t *testing.T, st merc.MercState) (*harness, *bytes.Buffer, *merc.MercState) {
	t.Helper()
	h := newHarness(t)
	var buf bytes.Buffer
	h.f.e.Log = slog.New(slog.NewTextHandler(&buf, nil))
	cur := st
	h.f.MercState = func() (merc.MercState, error) { return cur, nil }
	return h, &buf, &cur
}

func twoMonsters(h *harness) {
	h.s.addMon(10, clsFallen, 106, 100, 500, 0, 0)
	h.s.addMon(11, clsFallen, 107, 101, 500, 0, 0)
}

func TestMercPotionGivenBelowThreshold(t *testing.T) {
	h, buf, st := mercHarness(t, merc.MercState{Known: true, Owned: true, Alive: true, LifePct: 40})
	ss := &semSim{sim: h.s}
	h.f.e.In = ss
	h.s.stock(itHP1, 2, 3)
	twoMonsters(h)
	snap, _ := h.s.snapshot()
	hs := Hostiles(snap, h.f.hostileCtx(snap.Player))
	if !h.f.mercPotion(snap, hs) {
		t.Fatalf("no potion given\n%s", buf)
	}
	if len(ss.belts) != 1 || ss.belts[0] != (beltCall{2, true}) {
		t.Errorf("belt verb calls %v, want column 2 with the merc flag", ss.belts)
	}
	if !strings.Contains(buf.String(), "merc: gave healing potion col=3") {
		t.Errorf("log:\n%s", buf)
	}
	if h.f.mercPotion(snap, hs) || len(ss.belts) != 1 {
		t.Error("a second potion inside the gap")
	}
	h.s.t = h.s.t.Add(mercPotionGap)
	if !h.f.mercPotion(snap, hs) || len(ss.belts) != 2 {
		t.Error("no potion after the gap")
	}
	st.LifePct = 75
	h.s.t = h.s.t.Add(mercPotionGap)
	if h.f.mercPotion(snap, hs) {
		t.Error("given at the threshold itself (rule is below)")
	}
}

func TestMercPotionGuards(t *testing.T) {
	h, _, st := mercHarness(t, merc.MercState{Known: true, Owned: true, Alive: true, LifePct: 40})
	ss := &semSim{sim: h.s}
	h.f.e.In = ss
	h.s.stock(itHP1, 0, 3)
	snap, _ := h.s.snapshot()
	hs := Hostiles(snap, h.f.hostileCtx(snap.Player))
	if h.f.mercPotion(snap, hs) {
		t.Error("trivial fight (no hostiles)")
	}
	twoMonsters(h)
	snap, _ = h.s.snapshot()
	hs = Hostiles(snap, h.f.hostileCtx(snap.Player))
	for name, s := range map[string]merc.MercState{
		"dead":    {Known: true, Owned: true, LifePct: 0},
		"unknown": {LifePct: 40},
		"not own": {Known: true, Alive: true, LifePct: 40},
	} {
		*st = s
		if h.f.mercPotion(snap, hs) {
			t.Errorf("%s merc got a potion", name)
		}
	}
	*st = merc.MercState{Known: true, Owned: true, Alive: true, LifePct: 40}
	h.f.MercState = nil
	if h.f.mercPotion(snap, hs) {
		t.Error("rule on without the wiring")
	}
	h.f.MercState = func() (merc.MercState, error) { return merc.MercState{}, errors.New("x") }
	if h.f.mercPotion(snap, hs) {
		t.Error("read error")
	}
	if len(ss.belts) != 0 {
		t.Errorf("verb called %v", ss.belts)
	}
}

func TestMercPotionNoVerbLogsOncePerMinute(t *testing.T) {
	h, buf, _ := mercHarness(t, merc.MercState{Known: true, Owned: true, Alive: true, LifePct: 40}) // sim has no semantic input
	h.s.stock(itHP1, 0, 3)
	twoMonsters(h)
	snap, _ := h.s.snapshot()
	hs := Hostiles(snap, h.f.hostileCtx(snap.Player))
	for i := 0; i < 3; i++ {
		if h.f.mercPotion(snap, hs) {
			t.Fatal("a potion went without a verb")
		}
	}
	if n := strings.Count(buf.String(), "merc: potion wanted (no verb)"); n != 1 {
		t.Errorf("%d lines in a minute, want 1\n%s", n, buf)
	}
	h.s.t = h.s.t.Add(61 * time.Second)
	h.f.mercPotion(snap, hs)
	if n := strings.Count(buf.String(), "merc: potion wanted (no verb)"); n != 2 {
		t.Errorf("%d lines after a minute, want 2", n)
	}
}

func TestMercPotionVerbFailureBacksOff(t *testing.T) {
	h, buf, _ := mercHarness(t, merc.MercState{Known: true, Owned: true, Alive: true, LifePct: 40})
	ss := &semSim{sim: h.s, err: errors.New("busy")}
	h.f.e.In = ss
	h.s.stock(itHP1, 0, 3)
	twoMonsters(h)
	snap, _ := h.s.snapshot()
	hs := Hostiles(snap, h.f.hostileCtx(snap.Player))
	if h.f.mercPotion(snap, hs) || h.f.mercPotion(snap, hs) || len(ss.belts) != 1 {
		t.Errorf("calls %v: a failed verb must wait out the gap", ss.belts)
	}
	if !strings.Contains(buf.String(), "merc: potion failed") {
		t.Errorf("log:\n%s", buf)
	}
}

// The crowd of TestSafetyCrowdFromSnapshot at full life: the ordinary rule says nothing, with the merc down the
// character leaves by portal.
func TestSafetyCrowdWithMercDownLeaves(t *testing.T) {
	h, buf, st := mercHarness(t, merc.MercState{Known: true, Owned: true, Alive: true, LifePct: 100})
	h.f.e.Tune.Combat.CrowdAdjacent = 3
	h.s.stock(itHP1, 0, 3)
	for i := 0; i < 9; i++ {
		h.s.addMon(uint32(10+i), clsFallen, 105+float64(i%3), 98+float64(i%5), 30, 5, 5)
	}
	snap, _ := h.s.snapshot()
	if a := h.f.Safety(snap); a != SafetyNone {
		t.Fatalf("merc alive, full life: %v", a)
	}
	st.Alive, st.LifePct = false, 0
	if a := h.f.Safety(snap); a != TownPortal {
		t.Fatalf("merc down: %v", a)
	}
	h.f.Safety(snap)
	if n := strings.Count(buf.String(), "merc: down in a crowd, leaving"); n != 1 {
		t.Errorf("%d log lines for two ticks, want 1\n%s", n, buf)
	}
	h.f.MercState = nil
	if a := h.f.Safety(snap); a != SafetyNone {
		t.Errorf("rule off: %v", a)
	}
	*st = merc.MercState{Known: true} // no merc owned: nothing to leave behind
	h.f.MercState = func() (merc.MercState, error) { return *st, nil }
	if a := h.f.Safety(snap); a != SafetyNone {
		t.Errorf("no merc owned: %v", a)
	}
}

// RunnerGuard interplay: a retreat is a walk away, which a close runner makes pointless, so the fight goes on.
func TestMercDownLeaveRetreatRespectsRunnerGuard(t *testing.T) {
	cat := MapCatalog{Monsters: map[int]*data.Monster{3: {Key: "zombie1", AI: "Zombie", Run: 3, Killable: true}}}
	snap := &d2.Snapshot{State: d2.StateInGame, Player: &d2.Player{ID: 1, X: 100, Y: 100, Area: 5},
		Monsters: []d2.Unit{{ID: 11, Class: 3, Mode: 1, X: 102, Y: 100}}}
	down := merc.MercState{Known: true, Owned: true}
	for _, c := range []struct {
		guard int
		want  SafetyAction
	}{{1, SafetyNone}, {0, CrowdRetreat}} {
		h, _, _ := mercHarness(t, down)
		h.f.e.Tune.Combat.RunnerGuard = c.guard
		h.f.SetCatalog(cat)
		in := crowdIn(100, 8, 0, func(i *SafetyInput) { i.HasPortal = false })
		if got := h.f.mercDownLeave(snap, in); got != c.want {
			t.Errorf("runner guard %d: %v want %v", c.guard, got, c.want)
		}
	}
	// a portal is not a walk: it is taken even with a runner close
	h, _, _ := mercHarness(t, down)
	h.f.SetCatalog(cat)
	if got := h.f.mercDownLeave(snap, crowdIn(100, 8, 0, nil)); got != TownPortal {
		t.Errorf("portal with a runner close: %v", got)
	}
	// surrounded: the cast would fail, so no portal (retreat or fight)
	if got := h.f.mercDownLeave(snap, crowdIn(100, 8, 3, func(i *SafetyInput) { i.CanRetreat = false })); got != SafetyNone {
		t.Errorf("surrounded: %v", got)
	}
}

// Card mercchores: the merc-down leave is offered at most once per merc.leaveGapSec (5 s, Kolbot's mid-fight merc trip
// rate), and never while a boss script switched the merc watch off (Andariel). The rule reads no class: a melee and a
// caster hero get the same answers.
func TestMercDownLeaveGapAndWatchOff(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			h, _, _ := mercHarness(t, merc.MercState{Known: true, Owned: true})
			snap := &d2.Snapshot{State: d2.StateInGame, Player: &d2.Player{ID: 1, X: 100, Y: 100, Area: 5, Class: class}}
			in := crowdIn(100, 8, 0, nil)
			if got := h.f.mercDownLeave(snap, in); got != TownPortal {
				t.Fatalf("first: %v", got)
			}
			if got := h.f.mercDownLeave(snap, in); got != SafetyNone {
				t.Fatalf("inside the gap: %v", got)
			}
			h.f.e.Clock.Sleep(time.Duration(h.f.e.Tune.Merc.LeaveGapSec)*time.Second + time.Millisecond)
			if got := h.f.mercDownLeave(snap, in); got != TownPortal {
				t.Fatalf("after the gap: %v", got)
			}
			h.f.SetMercWatch(false)
			h.f.e.Clock.Sleep(time.Minute)
			if got := h.f.mercDownLeave(snap, in); got != SafetyNone {
				t.Fatalf("watch off: %v", got)
			}
			h.f.SetMercWatch(true)
			if got := h.f.mercDownLeave(snap, in); got != TownPortal {
				t.Fatalf("watch back on: %v", got)
			}
		})
	}
}

const itAntidote = 9200

// snapReader serves the sim's snapshot as the env's state reader (the harness has none).
type snapReader struct {
	d2.StateReader
	s *sim
}

func (r snapReader) Snapshot() (*d2.Snapshot, error) { return r.s.snapshot() }

// putSim is semSim plus the d2d belt put: the pack antidote moves into the belt box.
type putSim struct {
	*semSim
	puts    [][2]int
	putFail bool
	noLand  bool
}

func (p *putSim) BeltPut(id uint32, box int) error {
	p.puts = append(p.puts, [2]int{int(id), box})
	if p.putFail {
		return errTest
	}
	if p.noLand {
		return nil
	}
	p.sim.mu.Lock()
	defer p.sim.mu.Unlock()
	for i := range p.sim.belt {
		if u := &p.sim.belt[i]; u.ID == id {
			u.Item.Where, u.Item.GX, u.Item.GY = d2.ContBelt, box%beltCols, box/beltCols
		}
	}
	return nil
}

type testErr string

func (e testErr) Error() string { return string(e) }

const errTest = testErr("verb failed")

func feedHarness(t *testing.T, class d2.Class) (*harness, *bytes.Buffer) {
	t.Helper()
	h, buf, _ := mercHarness(t, merc.MercState{Known: true, Owned: true, Alive: true, LifePct: 100})
	h.s.class = class
	h.f.cat.(MapCatalog).Items[itAntidote] = ItemClass{Potion: PotionAntidote, Tier: 1}
	h.f.e.Read = snapReader{s: h.s}
	return h, buf
}

func antidote(id uint32, where d2.Container, box int) d2.Unit {
	return d2.Unit{Type: d2.TypeItem, Class: itAntidote, ID: id, Item: &d2.Item{Where: where, GX: box % beltCols, GY: box / beltCols}}
}

// Card mercfeedfix: GiveMercAntidotes feeds from a belt column, first puts a pack antidote into the belt, and logs every
// early exit. Two builds (Sorceress, Paladin).
func TestGiveMercAntidotes(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String()+" belt column", func(t *testing.T) {
			h, buf := feedHarness(t, class)
			ps := &putSim{semSim: &semSim{sim: h.s}}
			h.f.e.In = ps
			h.s.belt = append(h.s.belt, antidote(1, d2.ContBelt, 2), antidote(2, d2.ContBelt, 6))
			if got := h.f.GiveMercAntidotes(1); got != 1 || len(ps.puts) != 0 || len(ps.belts) != 1 || ps.belts[0] != (beltCall{2, true}) {
				t.Errorf("gave %d puts %v belts %v\n%s", got, ps.puts, ps.belts, buf)
			}
		})
		t.Run(class.String()+" pack only", func(t *testing.T) {
			h, buf := feedHarness(t, class)
			ps := &putSim{semSim: &semSim{sim: h.s}}
			h.f.e.In = ps
			h.s.stock(itHP1, 0, 2) // healing owns column 1
			h.s.belt = append(h.s.belt, antidote(7, d2.ContInventory, 0))
			if got := h.f.GiveMercAntidotes(1); got != 1 {
				t.Fatalf("gave %d\n%s", got, buf)
			}
			if len(ps.puts) != 1 || ps.puts[0] != [2]int{7, 1} { // first empty column, bottom box
				t.Errorf("puts %v, want id 7 into box 1", ps.puts)
			}
			if len(ps.belts) != 1 || ps.belts[0] != (beltCall{1, true}) {
				t.Errorf("belts %v, want column 2 with the merc flag", ps.belts)
			}
			if !strings.Contains(buf.String(), "antidote put in belt") || !strings.Contains(buf.String(), "gave antidote col=2") {
				t.Errorf("log:\n%s", buf)
			}
		})
		t.Run(class.String()+" none", func(t *testing.T) {
			h, buf := feedHarness(t, class)
			ps := &putSim{semSim: &semSim{sim: h.s}}
			h.f.e.In = ps
			if got := h.f.GiveMercAntidotes(2); got != 0 || len(ps.puts)+len(ps.belts) != 0 || !strings.Contains(buf.String(), "none in the belt or the pack") {
				t.Errorf("gave %d\n%s", got, buf)
			}
		})
		t.Run(class.String()+" no put verb", func(t *testing.T) {
			h, buf := feedHarness(t, class)
			ss := &semSim{sim: h.s}
			h.f.e.In = ss
			h.s.belt = append(h.s.belt, antidote(7, d2.ContInventory, 0))
			if got := h.f.GiveMercAntidotes(1); got != 0 || len(ss.belts) != 0 || !strings.Contains(buf.String(), "input has no belt put") {
				t.Errorf("gave %d\n%s", got, buf)
			}
		})
		t.Run(class.String()+" put fails or does not land", func(t *testing.T) {
			for _, c := range []struct {
				fail, noLand bool
				want         string
			}{{true, false, "belt put failed"}, {false, true, "did not land"}} {
				h, buf := feedHarness(t, class)
				ps := &putSim{semSim: &semSim{sim: h.s}, putFail: c.fail, noLand: c.noLand}
				h.f.e.In = ps
				h.s.belt = append(h.s.belt, antidote(7, d2.ContInventory, 0))
				if got := h.f.GiveMercAntidotes(1); got != 0 || len(ps.belts) != 0 || !strings.Contains(buf.String(), c.want) {
					t.Errorf("gave %d, want log %q\n%s", got, c.want, buf)
				}
			}
		})
		t.Run(class.String()+" no semantic input", func(t *testing.T) {
			h, buf := feedHarness(t, class)
			h.s.belt = append(h.s.belt, antidote(1, d2.ContBelt, 0))
			if got := h.f.GiveMercAntidotes(1); got != 0 || !strings.Contains(buf.String(), "no semantic input") {
				t.Errorf("gave %d\n%s", got, buf)
			}
		})
	}
}

// drinkSim is putSim whose own-drink Belt verb also removes the front potion of the column from the sim belt.
type drinkSim struct{ *putSim }

func (d *drinkSim) Belt(slot int, m bool) error {
	_ = d.semSim.Belt(slot, m)
	if m {
		return nil
	}
	d.sim.mu.Lock()
	defer d.sim.mu.Unlock()
	for i, u := range d.sim.belt {
		if u.Item.GX == slot {
			d.sim.belt = append(d.sim.belt[:i], d.sim.belt[i+1:]...)
			break
		}
	}
	return nil
}

// Card mercantidote2: with no free belt column the smallest lesser-kind (mana) column is drunk empty and takes the antidote;
// healing columns are never touched. Two builds (Sorceress, Paladin).
func TestGiveMercAntidotesFreesColumn(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String()+" mana column freed", func(t *testing.T) {
			h, buf := feedHarness(t, class)
			ds := &drinkSim{&putSim{semSim: &semSim{sim: h.s}}}
			h.f.e.In = ds
			h.s.stock(itHP1, 0, 2)
			h.s.stock(itHP1, 1, 2)
			h.s.stock(itHP1, 2, 1)
			h.s.stock(itMP1, 3, 2)
			h.s.belt = append(h.s.belt, antidote(7, d2.ContInventory, 0))
			if got := h.f.GiveMercAntidotes(1); got != 1 {
				t.Fatalf("gave %d\n%s", got, buf)
			}
			if len(ds.puts) != 1 || ds.puts[0] != [2]int{7, 3} {
				t.Errorf("puts %v, want id 7 into box 3", ds.puts)
			}
			want := []beltCall{{3, false}, {3, false}, {3, true}}
			if len(ds.belts) != len(want) {
				t.Fatalf("belts %v, want %v", ds.belts, want)
			}
			for i := range want {
				if ds.belts[i] != want[i] {
					t.Errorf("belts %v, want %v", ds.belts, want)
				}
			}
			if !strings.Contains(buf.String(), "freeing belt column 4") {
				t.Errorf("log:\n%s", buf)
			}
		})
		t.Run(class.String()+" four healing columns", func(t *testing.T) {
			h, buf := feedHarness(t, class)
			ds := &drinkSim{&putSim{semSim: &semSim{sim: h.s}}}
			h.f.e.In = ds
			for c := 0; c < 4; c++ {
				h.s.stock(itHP1, c, 2)
			}
			h.s.belt = append(h.s.belt, antidote(7, d2.ContInventory, 0))
			if got := h.f.GiveMercAntidotes(1); got != 0 || len(ds.belts) != 0 || len(ds.puts) != 0 || !strings.Contains(buf.String(), "no belt column to free") {
				t.Errorf("gave %d belts %v puts %v\n%s", got, ds.belts, ds.puts, buf)
			}
		})
	}
}
