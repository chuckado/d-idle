package boss

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestEncounterRows(t *testing.T) {
	rows, err := Encounters()
	if err != nil {
		t.Fatal(err)
	}
	a := rows[NameAndariel]
	if !a.Enabled || a.Stage.Area != AreaCatacombs4 || !a.PortalBeforePull || a.Retreat != "portal" {
		t.Fatalf("andariel row: %+v", a)
	}
	for _, n := range []string{NameDuriel, NameMephisto, NameDiablo} {
		if r, ok := rows[n]; !ok || r.Enabled || r.Stage.Note == "" {
			t.Errorf("%s should be a documented stub: %+v", n, r)
		}
	}
	if m := rows[NameMephisto]; m.Stage.Area != AreaDurance3 || m.Stage.Alt == "" {
		t.Errorf("mephisto stub wants area %d and an alt spot: %+v", AreaDurance3, m.Stage)
	}
	if d := rows[NameDiablo]; d.Stage.Area != AreaChaosSanctuary {
		t.Errorf("diablo stub area: %+v", d.Stage)
	}
	// every enabled row must belong to a script of this package
	all := map[string]bool{}
	for _, m := range []map[string]*Script{Act1(), Act2(), Act3(), Act4()} {
		for n := range m {
			all[n] = true
		}
	}
	for n, r := range rows {
		if !all[n] {
			t.Errorf("row %q matches no script", n)
		}
		if r.Stage.Area != 0 && !scriptHasArena(n, r.Stage.Area) {
			t.Errorf("row %q stage area %d is not the arena", n, r.Stage.Area)
		}
	}
}

// A stub may be partial but still needs a boss and a stage.at; a malformed file is an error, not a silent skip.
func TestEncounterStubValidation(t *testing.T) {
	if err := (Encounter{Boss: "Diablo", Stage: Stage{At: "point", Area: 108}}).Validate(); err != nil {
		t.Fatalf("stub rejected: %v", err)
	}
	for name, e := range map[string]Encounter{
		"no boss":   {Stage: Stage{At: "point"}},
		"bad at":    {Boss: "Diablo", Stage: Stage{At: "centre"}},
		"empty row": {},
	} {
		if e.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func scriptHasArena(name string, area int) bool {
	for _, m := range []map[string]*Script{Act1(), Act2(), Act3(), Act4()} {
		if s, ok := m[name]; ok {
			return s.Arena == area
		}
	}
	return false
}

func TestEncounterValidate(t *testing.T) {
	good := Encounter{Boss: "x", Enabled: true, Stage: Stage{At: "arrival"}, PortalBeforePull: true, Retreat: "portal", RetreatPct: 40, MaxTrips: 2, ChickenPct: 10}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mod := range map[string]func(e *Encounter){
		"chicken above retreat": func(e *Encounter) { e.ChickenPct = 50 },
		"no trips":              func(e *Encounter) { e.MaxTrips = 0 },
		"no portal opened":      func(e *Encounter) { e.PortalBeforePull = false },
		"unknown retreat":       func(e *Encounter) { e.Retreat = "run" },
		"bad anchor":            func(e *Encounter) { e.Stage.At = "" },
		"no boss":               func(e *Encounter) { e.Boss = "" },
		"zero retreat":          func(e *Encounter) { e.RetreatPct = 0 },
	} {
		e := good
		mod(&e)
		if e.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// duel is a hero against a boss that hits every 1.5 s for hit points, with the fighter's leave-game line modelled by
// chickenAt (percent). The numbers are mechanics, not measurements (U): the point is the order of the survival lines.
type duel struct {
	*fake
	hit         int // boss damage per hit
	every       time.Duration
	heroPctPerS int // boss life percent taken per second
	chickenAt   int // fighter leave line, percent
	baseChicken int
	acc         time.Duration
	portalOpen  bool
	trips       int
	staged      bool
	tuned       []int
	scale       int         // game seconds per slice second (a lockstep lab runs the game faster than the wall slice); 0 = 1
	stepHook    func() bool // asked after every step; true ends the slice (the fighter's staged yield)
}

func (d *duel) Attack(ctx context.Context, id uint32, slice time.Duration) error {
	d.logf("attack %d", id)
	for step := time.Duration(0); step < slice*time.Duration(max(d.scale, 1)); step += 500 * time.Millisecond {
		d.now = d.now.Add(500 * time.Millisecond)
		d.acc += 500 * time.Millisecond
		for _, m := range d.mons {
			if m.ID != id || !m.Alive() {
				continue
			}
			m.hp -= d.heroPctPerS / 2
			m.LifePct = max0(m.hp)
			if m.hp <= 0 {
				m.Mode, m.LifePct = 0, 0
				return nil
			}
		}
		if d.acc >= d.every {
			d.acc -= d.every
			d.life -= d.hit
			if d.life <= 0 {
				return ErrDead
			}
		}
		if d.life*100/d.max <= d.chickenAt {
			d.logf("fighter-chicken")
			return ErrChicken
		}
		if d.stepHook != nil && d.stepHook() {
			d.logf("yield")
			return nil
		}
	}
	return nil
}

func (d *duel) OpenPortal(ctx context.Context) error {
	d.logf("open-portal at %d,%d", d.pos.X, d.pos.Y)
	d.portalOpen, d.staged = true, true
	return nil
}

func (d *duel) PortalTrip(ctx context.Context) error {
	d.logf("portal-trip")
	d.trips++
	d.life, d.potions = d.max, 8
	d.now = d.now.Add(40 * time.Second)
	return nil
}

func (d *duel) BossSurvival(pct int) func() {
	d.tuned = append(d.tuned, pct)
	d.chickenAt = pct
	return func() { d.chickenAt = d.baseChicken }
}

func newDuel(maxLife int, hit int, dps int, melee bool) *duel {
	f := newFake()
	f.area, f.max, f.life, f.level, f.potions, f.melee = AreaCatacombs4, maxLife, maxLife, 14, 4, melee
	f.addBoss(Mon{Class: ClassAndariel, UniqueNo: -1, Name: NameAndariel, Pos: Pt{150, 130}}, AreaCatacombs4, 100)
	d := &duel{fake: f, hit: hit, every: 1500 * time.Millisecond, heroPctPerS: dps, chickenAt: 25, baseChicken: 25}
	return d
}

func andarielRun(t *testing.T, d *duel) (Result, error) {
	t.Helper()
	s := andariel()
	s.Kite = nil // the walk-kite is review G4, a different card
	return Run(context.Background(), s, d.fake, d, Opts{RetreatForce: true})
}

// Two builds: a Paladin-shaped hero (250 life, hits hard) and a Sorceress-shaped one (170 life, slower kill). The boss
// hit is 45 points: 18 and 26 percent of the life bar (review G1).
func TestStagingPortalBeforePullAndRetreat(t *testing.T) {
	for _, h := range []struct {
		name          string
		life, dps     int
		melee         bool
		wantTripsAtLe int
	}{
		{"paladin", 250, 5, true, 3},
		{"sorceress", 170, 3, false, 3},
	} {
		t.Run(h.name, func(t *testing.T) {
			d := newDuel(h.life, 45, h.dps, h.melee)
			res, err := andarielRun(t, d)
			if err != nil {
				t.Fatalf("run: %v (phases %v notes %v)", err, res.Phases, res.Notes)
			}
			if d.mons[0].Alive() {
				t.Fatal("not killed")
			}
			if d.did("open-portal") != 1 {
				t.Fatalf("portal opened %d times, want once before the pull: %v", d.did("open-portal"), d.log)
			}
			if i, j := indexOf(d.log, "open-portal"), indexOf(d.log, "attack"); i < 0 || j < 0 || i > j {
				t.Fatalf("portal must come before the first attack: %v", d.log)
			}
			if d.did("fighter-chicken") != 0 || d.did("chicken") != 0 {
				t.Fatalf("left the game: %v", d.log)
			}
			if len(d.tuned) == 0 || d.tuned[0] != 10 {
				t.Fatalf("fighter line not set from the row: %v", d.tuned)
			}
			if d.trips == 0 || d.trips > h.wantTripsAtLe {
				t.Fatalf("trips %d, want 1..%d", d.trips, h.wantTripsAtLe)
			}
			if d.chickenAt != d.baseChicken {
				t.Fatalf("fighter line not restored: %d", d.chickenAt)
			}
		})
	}
}

// Without the portal (no Stager) the old lines run and the fighter's own leave line is untouched.
func TestEncounterIgnoredWithoutStager(t *testing.T) {
	d := newDuel(250, 45, 5, true)
	s := andariel()
	s.Kite = nil
	if _, err := Run(context.Background(), s, d.fake, actionsOnly{d}, Opts{RetreatForce: true}); err != nil && !errors.Is(err, ErrDead) && !errors.Is(err, ErrEscaped) {
		t.Fatalf("%v", err)
	}
	if d.did("open-portal") != 0 || d.trips != 0 {
		t.Fatal("staging used without a stager")
	}
}

// The trip cap: with a boss nobody can kill the third retreat is the last; the script's own lines decide afterwards.
func TestRetreatTripsAreCapped(t *testing.T) {
	d := newDuel(170, 45, 0, false) // hero does no damage
	d.mons[0].hp = 100
	_, err := andarielRun(t, d)
	rows, _ := Encounters()
	if d.trips > rows[NameAndariel].MaxTrips {
		t.Fatalf("trips %d over cap %d", d.trips, rows[NameAndariel].MaxTrips)
	}
	if err == nil {
		t.Fatal("an unkillable boss ended without error")
	}
}

// Review G1 for the old line: at the shared chickenPct (25) the same hero leaves the game; the row keeps it in the fight.
func TestRowChangesOutcomeAgainstDefaultLine(t *testing.T) {
	d := newDuel(170, 45, 3, false)
	s := andariel()
	s.Kite = nil
	_, err := Run(context.Background(), s, d.fake, actionsOnly{d}, Opts{})
	if !errors.Is(err, ErrChicken) {
		t.Fatalf("without the row's portal the hero should leave the game at the shared line: %v", err)
	}
}

// actionsOnly exposes just the Actions methods of a duel.
type actionsOnly struct{ d *duel }

func (a actionsOnly) Travel(c context.Context, x int) error { return a.d.Travel(c, x) }
func (a actionsOnly) ExitTo(c context.Context, x int) error { return a.d.ExitTo(c, x) }
func (a actionsOnly) GoTo(c context.Context, p Pt) error    { return a.d.GoTo(c, p) }
func (a actionsOnly) Explore(c context.Context, b time.Duration, s func() bool) error {
	return a.d.Explore(c, b, s)
}
func (a actionsOnly) Attack(c context.Context, id uint32, s time.Duration) error {
	return a.d.Attack(c, id, s)
}
func (a actionsOnly) ClearAround(c context.Context, p Pt, r int, b time.Duration) error {
	return a.d.ClearAround(c, p, r, b)
}
func (a actionsOnly) Antidote(c context.Context) error                { return a.d.Antidote(c) }
func (a actionsOnly) DrinkHealing(c context.Context) error            { return a.d.DrinkHealing(c) }
func (a actionsOnly) Loot(c context.Context, s LootSpec) (int, error) { return a.d.Loot(c, s) }
func (a actionsOnly) ToTown(c context.Context) error                  { return a.d.ToTown(c) }
func (a actionsOnly) Chicken(c context.Context) error                 { return a.d.Chicken(c) }

func indexOf(log []string, prefix string) int {
	for i, l := range log {
		if len(l) >= len(prefix) && l[:len(prefix)] == prefix {
			return i
		}
	}
	return -1
}

// Card bossbehaviour. With Opts.Behaviour the row's stageFirst opens the portal before the door crowd, a hero under the row's
// pullMinPct takes one top-up trip before any clear or attack, and the crowd is fought with the retreat line live; with it off
// the order is the old one (crowd, then portal) and no top-up. Paladin- and Sorceress-shaped heroes (Andariel rows exist for both;
// the Sorceress row has no stageFirst, so her order stays the old one even with the switch on, and the test pins that).
func TestStageFirstOrderAndTopUp(t *testing.T) {
	for _, h := range []struct {
		name      string
		class     string
		melee     bool
		maxLife   int
		lifePct   int
		behaviour bool
		portalFst bool // the "stage" phase comes before "outer-clear"
		topUp     bool
	}{
		{"paladin on, hurt", "paladin", true, 250, 55, true, true, true},
		{"paladin on, healthy", "paladin", true, 250, 100, true, true, false},
		{"paladin off", "paladin", true, 250, 100, false, false, false},
		{"sorceress on keeps the old order", "sorceress", false, 170, 100, true, false, false},
	} {
		t.Run(h.name, func(t *testing.T) {
			d := newDuel(h.maxLife, 20, 12, h.melee)
			d.class = h.class
			d.life = d.max * h.lifePct / 100
			d.pos = Pt{181, 342}
			for i := 0; i < 8; i++ {
				d.addBoss(Mon{Class: 60, Pos: Pt{175 + i, 340}, UniqueNo: -1}, AreaCatacombs4, 5)
			}
			s := andariel()
			s.Kite = nil
			res, err := Run(context.Background(), s, d.fake, d, Opts{RetreatForce: true, Behaviour: h.behaviour})
			if err != nil {
				t.Fatalf("run: %v (phases %v notes %v log %v)", err, res.Phases, res.Notes, d.log)
			}
			pi, oi := phaseIndex(res.Phases, "stage"), phaseIndex(res.Phases, "outer-clear")
			if oi < 0 || pi < 0 {
				t.Fatalf("phases %v: want both stage and outer-clear (log %v)", res.Phases, d.log)
			}
			if (pi < oi) != h.portalFst {
				t.Errorf("portal before the crowd: %v, want %v (phases %v)", pi < oi, h.portalFst, res.Phases)
			}
			if got := has(res, "stage-heal"); got != h.topUp {
				t.Errorf("top-up %v, want %v (phases %v notes %v)", got, h.topUp, res.Phases, res.Notes)
			}
			if h.topUp && indexOf(d.log, "portal-trip") > indexOf(d.log, "clear") {
				t.Errorf("the top-up trip must come before the first clear: %v", d.log)
			}
		})
	}
}

func phaseIndex(ph []string, name string) int {
	for i, p := range ph {
		if p == name {
			return i
		}
	}
	return -1
}

// hurtOnClear is a duel whose door crowd hurts: the first clear slice drops the hero to 30 percent, as the Andariel antechamber
// did to a clvl 14 hero (V clips of this card: life 63 to 16 percent in 36 s of outer clear, the run cancelled from outside).
type hurtOnClear struct {
	*duel
	hurt bool
	to   int // life percent after the first slice (default 30)
}

func (h *hurtOnClear) ClearAround(ctx context.Context, p Pt, r int, b time.Duration) error {
	if !h.hurt {
		h.hurt = true
		if h.to == 0 {
			h.to = 30
		}
		h.life = h.max * h.to / 100
	}
	return h.duel.ClearAround(ctx, p, r, b)
}

func TestOuterClearRetreatsThroughThePortal(t *testing.T) {
	for _, h := range []struct {
		class string
		melee bool
		max   int
	}{{"paladin", true, 250}, {"sorceress", false, 170}} {
		d := &hurtOnClear{duel: newDuel(h.max, 20, 12, h.melee)}
		d.class = h.class
		d.pos = Pt{181, 342}
		for i := 0; i < 8; i++ {
			d.addBoss(Mon{Class: 60, Pos: Pt{175 + i, 340}, UniqueNo: -1}, AreaCatacombs4, 5)
		}
		s := andariel()
		s.Kite = nil
		// the sorceress row has no stageFirst: force the order through a paladin-shaped class key so one path is exercised for
		// both hero shapes; the retreat line itself is class-free (row data)
		d.class = "paladin"
		res, err := Run(context.Background(), s, d.fake, struct {
			Actions
			Stager
			FightTuner
		}{d, d, d}, Opts{RetreatForce: true, Behaviour: true})
		if err != nil {
			t.Fatalf("%s: %v (%v %v)", h.class, err, res.Phases, d.log)
		}
		if i, j := phaseIndex(res.Phases, "stage-retreat"), phaseIndex(res.Phases, "locate"); d.trips == 0 || i < 0 || j >= 0 && i > j {
			t.Errorf("%s: the retreat did not come during the outer clear (before locate): phases %v", h.class, res.Phases)
		}
		if d.trips == 0 || indexOf(d.log, "portal-trip") > indexOf(d.log, "attack") {
			t.Errorf("%s: no retreat trip during the outer clear: trips %d log %v", h.class, d.trips, d.log)
		}
		if d.life*100/d.max < 30 && d.mons[0].Alive() {
			t.Errorf("%s: still hurt and the boss alive", h.class)
		}
	}
}

// Crowd line (card bossbehaviour): with five or more hostiles around the hero the row's retreat line rises (Paladin and unscoped
// rows carry crowdN, crowdRetreatPct; the Sorceress row since card sorcstandoff too), a lone boss does not count as a crowd.
func TestCrowdRaisesTheRetreatLine(t *testing.T) {
	for _, h := range []struct {
		class     string
		melee     bool
		crowd     int
		boss      bool
		lifePct   int
		wantRetre bool
	}{
		{"paladin", true, 8, false, 60, false}, // card andfix P1: the crowd line is the retreat line, a drink at 60 handles the scratch
		{"paladin", true, 8, false, 44, true},
		{"paladin", true, 2, false, 60, false},
		{"paladin", true, 0, true, 60, false}, // only her: the 45 line
		{"paladin", true, 8, false, 40, true},
		{"sorceress", false, 8, false, 60, false}, // card sorcstandoff: her row has the crowd line too (45 since andfix P1)
		{"sorceress", false, 8, false, 44, true},
		{"sorceress", false, 2, false, 60, false}, // no crowd: her own line of 40
		{"sorceress", false, 8, false, 35, true},  // under her own line of 40
	} {
		d := newDuel(250, 20, 12, h.melee)
		d.pos = Pt{181, 342}
		d.life = d.max * h.lifePct / 100
		for i := 0; i < h.crowd; i++ {
			d.addBoss(Mon{Class: 60, Pos: Pt{178 + i%3, 340 + i/3}, UniqueNo: -1}, AreaCatacombs4, 5)
		}
		e, ok, _ := pickEncounter(NameAndariel, Hero{Class: h.class, Melee: h.melee})
		if !ok {
			t.Fatal("no row")
		}
		v, _ := d.fake.View(context.Background())
		got := v.LifePct() < (&e).retreatLine(v)
		if got != h.wantRetre {
			t.Errorf("%s crowd %d life %d: retreat %v, want %v (line %d)", h.class, h.crowd, h.lifePct, got, h.wantRetre, (&e).retreatLine(v))
		}
	}
}

// Between waves of the outer clear a hurt hero with nobody close takes a heal trip through the portal (not counted against the
// retreat trips), then the sweep goes on.
func TestTopUpBetweenWavesOfTheOuterClear(t *testing.T) {
	d := &hurtOnClear{duel: newDuel(250, 20, 12, true), to: 60} // 60: over the retreat line, under the pull line
	d.class, d.pos = "paladin", Pt{181, 342}
	d.life = d.max // healthy at the pull
	for i := 0; i < 8; i++ {
		d.addBoss(Mon{Class: 60, Pos: Pt{175 + i, 340}, UniqueNo: -1}, AreaCatacombs4, 5)
	}
	s := andariel()
	s.Kite = nil
	res, err := Run(context.Background(), s, d.fake, struct {
		Actions
		Stager
		FightTuner
	}{d, d, d}, Opts{RetreatForce: true, Behaviour: true})
	if err != nil {
		t.Fatalf("%v %v", err, d.log)
	}
	if !has(res, "stage-heal") || has(res, "stage-retreat") {
		t.Fatalf("want a top-up and no retreat: %v notes %v", res.Phases, res.Notes)
	}
	if d.trips == 0 {
		t.Fatalf("no portal trip: %v", d.log)
	}
}

// Owner direction 2026-12-04: the staging room is the stairs room (stageAt "arrival"), the crowd is cleared ring by ring around
// the stage point with a walk back to it between rings. Paladin row: rings 14, 24, 34 in that order, the hero returns to the stage
// point between them; with Opts.Rings off the old single sweep (radius 30) runs; the Sorceress row (stageAt "lair_door") keeps the
// sweep whatever the switch says.
func TestHoldRingsClearFromTheStairsRoom(t *testing.T) {
	for _, h := range []struct {
		name      string
		class     string
		melee     bool
		rings     bool
		wantClear []string
	}{
		{"paladin rings", "paladin", true, true, []string{"clear 14", "clear 24", "clear 34"}},
		{"paladin single sweep", "paladin", true, false, []string{"clear 30"}},
		{"sorceress keeps the door tactic", "sorceress", false, true, []string{"clear 30"}},
	} {
		t.Run(h.name, func(t *testing.T) {
			d := newDuel(250, 20, 12, h.melee)
			d.class, d.pos = h.class, Pt{181, 342}
			for i := 0; i < 8; i++ {
				d.addBoss(Mon{Class: 60, Pos: Pt{175 + i, 340}, UniqueNo: -1}, AreaCatacombs4, 5)
			}
			s := andariel()
			s.Kite = nil
			res, err := Run(context.Background(), s, d.fake, d, Opts{RetreatForce: true, Behaviour: true, Rings: h.rings})
			if err != nil {
				t.Fatalf("%v %v", err, d.log)
			}
			var got []string
			for _, l := range d.log {
				if len(l) > 6 && l[:6] == "clear " && l != "clear 12" {
					got = append(got, l)
				}
			}
			if len(got) < len(h.wantClear) {
				t.Fatalf("clears %v, want %v (phases %v)", got, h.wantClear, res.Phases)
			}
			for i, w := range h.wantClear {
				if got[i] != w {
					t.Errorf("clear %d = %q, want %q (all %v)", i, got[i], w, got)
				}
			}
			if h.rings && h.class == "paladin" && !has(res, "hold-ring") {
				t.Errorf("no walk back between rings: %v", res.Phases)
			}
		})
	}
}

func TestStageAtValidation(t *testing.T) {
	good := Encounter{Boss: "x", Enabled: true, Stage: Stage{At: "arrival"}, PortalBeforePull: true, Retreat: "portal", RetreatPct: 40, MaxTrips: 2, ChickenPct: 10, StageAt: "arrival", HoldRings: []int{10, 20}}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mod := range map[string]func(e *Encounter){
		"unknown room":  func(e *Encounter) { e.StageAt = "crater" },
		"falling rings": func(e *Encounter) { e.HoldRings = []int{20, 10} },
		"zero ring":     func(e *Encounter) { e.HoldRings = []int{0, 10} },
	} {
		e := good
		mod(&e)
		if e.Validate() == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

// The ring clear does not wait for five visible hostiles: the next room's crowd is not in the unit list from the arrival room.
func TestHoldRingsRunWithFewVisibleHostiles(t *testing.T) {
	for _, h := range []struct {
		class string
		melee bool
		rings bool
		want  bool
	}{{"paladin", true, true, true}, {"paladin", true, false, false}, {"sorceress", false, true, false}} {
		d := newDuel(250, 20, 12, h.melee)
		d.class, d.pos = h.class, Pt{181, 342}
		d.addBoss(Mon{Class: 60, Pos: Pt{175, 340}, UniqueNo: -1}, AreaCatacombs4, 5)
		s := andariel()
		s.Kite = nil
		res, err := Run(context.Background(), s, d.fake, d, Opts{RetreatForce: true, Behaviour: true, Rings: h.rings})
		if err != nil {
			t.Fatalf("%v", err)
		}
		if got := has(res, "hold-ring"); got != h.want {
			t.Errorf("%s rings %v: hold-ring %v, want %v (%v)", h.class, h.rings, got, h.want, res.Phases)
		}
	}
}

// Card andfix P1: every Andariel row drinks at 60 and has no crowd line above 50, so a crowd scratch at 59 to 65 percent no longer
// spends a trip; with no healing potion the row retreats under 60 (it cannot drink). Sorceress and Paladin rows, plus the Barbarian.
func TestRetreatRuleDrinkThenRetreat(t *testing.T) {
	for _, h := range []struct {
		class  string
		melee  bool
		potion int
		life   int
		retire bool
	}{
		{"paladin", true, 5, 59, false},
		{"paladin", true, 5, 44, true},
		{"paladin", true, 0, 59, true},
		{"paladin", true, 0, 61, false},
		{"sorceress", false, 5, 59, false},
		{"sorceress", false, 5, 39, true},
		{"sorceress", false, 0, 59, true},
		{"barbarian", true, 5, 59, false},
		{"barbarian", true, 0, 59, true},
	} {
		e, ok, err := pickEncounter(NameAndariel, Hero{Class: h.class, Melee: h.melee})
		if err != nil || !ok {
			t.Fatalf("%s: %v %v", h.class, ok, err)
		}
		if e.DrinkPct != 60 {
			t.Errorf("%s: drinkPct %d, want 60", h.class, e.DrinkPct)
		}
		d := newDuel(250, 20, 12, h.melee)
		d.pos = Pt{181, 342}
		d.life = d.max * h.life / 100
		for i := 0; i < 8; i++ { // a crowd: the old line was 65
			d.addBoss(Mon{Class: 60, Pos: Pt{178 + i%3, 340 + i/3}, UniqueNo: -1}, AreaCatacombs4, 5)
		}
		v, _ := d.fake.View(context.Background())
		v.Potions = h.potion
		if got := v.LifePct() < (&e).retreatLine(v); got != h.retire {
			t.Errorf("%s potions %d life %d: retreat %v, want %v (line %d)", h.class, h.potion, h.life, got, h.retire, (&e).retreatLine(v))
		}
	}
}
