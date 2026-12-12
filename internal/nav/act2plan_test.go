package nav

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// Act 2 plan rows (card act2nav, docs/probes/act2-pathfinding-2026-12-12.md). For every Act 2 destination the quests need, on every
// seed of the committed corpus sample (testdata/navcorpus, real recorded levels), the planner must find a way from where the hero
// arrives in the level to where the goal stands. Two movement profiles:
//
//	Paladin    walk only: Navigator.plan over the whole known grid, with the doors of the record opened (the executor opens a door
//	           it meets; same U rule as corpus_test.go: a 5x5 box around the door object)
//	Sorceress  Teleport on "f2": Navigator.planHops over the same grid with the doors CLOSED (a cast does not care about them)
//
// The entry cell is where a hero from the neighbour stands as far as the record shows (exit trigger area or contact segment); the
// recorded goto cell is used only for the Canyon and the town NPC rows, which have no neighbour entry (U).

type a2Spot struct {
	kind string // exit | border | preset | wp | goto | npc
	n    int    // exit/border: destination level; preset: object class
	name string // npc: preset name in the town fixture
}

type a2Row struct {
	id       string
	level    int
	from, to a2Spot
	// walk: "all" the Paladin walks on every seed; "some" it walks on at least one seed and not necessarily on all; "unproven" the
	// walk is only logged. The sample carries no door objects (testdata is cut to the bot view), so a walk that needs a door of the
	// record is U (Maggot Lair, the tombs), and the Arcane Sanctuary is a maze of islands that only a teleport joins on some seeds
	walk string
}

func ex(n int) a2Spot     { return a2Spot{kind: "exit", n: n} }
func bd(n int) a2Spot     { return a2Spot{kind: "border", n: n} }
func ob(c int) a2Spot     { return a2Spot{kind: "preset", n: c} }
func npc(s string) a2Spot { return a2Spot{kind: "npc", name: s} }

var (
	a2WP   = a2Spot{kind: "wp"}
	a2Goto = a2Spot{kind: "goto"}
)

// Level ids: levels.txt (V plandata areas.json): 40 Lut Gholein, 47-49 Sewers 1-3, 50-51 Harem, 52-54 Palace Cellar 1-3, 56 Halls of
// the Dead 1, 57 Halls 2, 60 Halls 3, 58 and 61 Claw Viper Temple 1 and 2, 62-64 Maggot Lair 1-3, 43 Far Oasis, 46 Canyon, 66-72
// tombs, 74 Arcane. Object classes: 354 Cube chest, 355 scroll chest, 356 staff chest, 149 altar, 298 portal, 357 journal, 152 orifice.
func a2Rows() []a2Row {
	rows := []a2Row{
		// Lut Gholein: the hero steps off Warriv's boat; goals are the NPCs the quests talk to (positions: the town fixture), the
		// waypoint and the three ways out
		{"town.wp", 40, npc("warriv2"), a2WP, "all"},
		{"town.sewers", 40, npc("warriv2"), ex(47), "all"},
		{"town.palace", 40, npc("warriv2"), ex(50), "all"},
		{"town.rockywaste", 40, npc("warriv2"), bd(41), "all"},
	}
	for _, n := range []string{"atma", "fara", "drognan", "elzix", "greiz", "lysander", "meshif1", "cain2", "warriv2"} {
		rows = append(rows, a2Row{"town.npc." + n, 40, a2Goto, npc(n), "all"})
	}
	rows = append(rows, []a2Row{
		// Radament: Sewers 1 to 3, the Horadric Scroll chest (355) on level 3, the waypoint on level 2
		{"sewers1.down", 47, ex(40), ex(48), "all"},
		{"sewers2.down", 48, ex(47), ex(49), "all"},
		{"sewers2.wp", 48, ex(47), a2WP, "all"},
		{"sewers3.scroll", 49, ex(48), ob(355), "all"},
		// Halls of the Dead (Cube): Dry Hills (42) to level 1, 2, then 3 with the Cube chest (354)
		{"dryhills.halls", 42, bd(41), ex(56), "all"},
		{"dryhills.wp", 42, bd(41), a2WP, "all"},
		{"halls1.down", 56, ex(42), ex(57), "all"},
		{"halls2.down", 57, ex(56), ex(60), "all"},
		{"halls2.wp", 57, ex(56), a2WP, "all"},
		{"halls3.cube", 60, ex(57), ob(354), "all"},
		// Far Oasis to Maggot Lair 1 to 3 and the Staff of Kings chest (356)
		{"oasis.lair", 43, bd(42), ex(62), "all"},
		{"oasis.wp", 43, bd(42), a2WP, "all"},
		{"maggot1.down", 62, ex(43), ex(63), "some"},
		{"maggot2.down", 63, ex(62), ex(64), "some"},
		{"maggot3.staff", 64, ex(63), ob(356), "some"},
		// Claw Viper Temple (amulet): Lost City, Valley of Snakes, temple 1, temple 2 with the altar (149)
		{"lostcity.valley", 44, bd(43), bd(45), "all"},
		{"lostcity.wp", 44, bd(43), a2WP, "all"},
		{"valley.temple", 45, bd(44), ex(58), "all"},
		{"claw1.down", 58, ex(45), ex(61), "all"},
		{"claw2.altar", 61, ex(58), ob(149), "all"},
		// Palace Cellar 1 to 3 and the portal object (298) to the Arcane Sanctuary
		{"palace.harem1", 50, ex(40), ex(51), "all"},
		{"palace.harem2", 51, ex(50), ex(52), "all"},
		{"palace.cellar1", 52, ex(51), ex(53), "all"},
		{"palace.cellar2", 53, ex(52), ex(54), "all"},
		{"palace.cellar3.portal", 54, ex(53), ob(298), "all"},
		// Canyon of the Magi: no walk from the desert; the hero arrives by waypoint or red portal, then walks to each tomb
		{"canyon.tomb66", 46, a2Goto, ex(66), "all"},
		{"canyon.tomb67", 46, a2Goto, ex(67), "all"},
		{"canyon.tomb68", 46, a2Goto, ex(68), "all"},
		{"canyon.tomb69", 46, a2Goto, ex(69), "all"},
		{"canyon.tomb70", 46, a2Goto, ex(70), "all"},
		{"canyon.tomb71", 46, a2Goto, ex(71), "all"},
		{"canyon.tomb72", 46, a2Goto, ex(72), "all"},
		// Arcane Sanctuary: from the arrival portal (298) to the Summoner's journal (357)
		{"arcane.journal", 74, ob(298), ob(357), "some"},
	}...)
	return rows
}

// a2Env is one seed's level.
type a2Env struct {
	s     *corpusSeed
	level int
	rect  d2map.Rect
	rec   *corpusRec
	g     *d2map.Grid
}

// a2Grid builds the level's grid in the shared frame; open opens the 5x5 box of every door of the record.
func a2Grid(s *corpusSeed, level int, open bool) (*a2Env, bool) {
	k := a2Key{s.name, level, open}
	a2Mu.Lock()
	c, hit := a2Cache[k]
	a2Mu.Unlock()
	if !hit {
		e, ok := a2Build(s, level, open)
		c = a2Cached{e, ok}
		a2Mu.Lock()
		a2Cache[k] = c
		a2Mu.Unlock()
	}
	if !c.ok {
		return nil, false
	}
	e := *c.e
	e.g = c.e.g.Clone() // a sim may write to its truth
	return &e, true
}

type a2Key struct {
	seed  string
	level int
	open  bool
}

type a2Cached struct {
	e  *a2Env
	ok bool
}

var (
	a2Mu    sync.Mutex
	a2Cache = map[a2Key]a2Cached{}
)

func a2Build(s *corpusSeed, level int, open bool) (*a2Env, bool) {
	rect, ok := s.rect(level)
	rec := s.rec(level)
	if !ok || rec == nil || len(s.grid(level)) != rect.H {
		return nil, false
	}
	cells := make([]uint16, rect.W*rect.H)
	for y, row := range s.grid(level) {
		for x := 0; x < rect.W; x++ {
			if x >= len(row) || row[x] != '.' {
				cells[y*rect.W+x] = d2map.BlockWalk
			}
		}
	}
	if open {
		for _, d := range rec.DoorsPost {
			if d.Kind != "door" {
				continue
			}
			cx, cy := int(5*d.X), int(5*d.Y)
			for y := cy - 2; y <= cy+2; y++ {
				for x := cx - 2; x <= cx+2; x++ {
					if x >= 0 && y >= 0 && x < rect.W && y < rect.H {
						cells[y*rect.W+x] = 0
					}
				}
			}
		}
	}
	g := d2map.NewGrid()
	g.SetBlock(rect, cells)
	return &a2Env{s: s, level: level, rect: rect, rec: rec, g: g}, true
}

// a2Town holds the NPC positions (tiles, level-local) of the Lut Gholein fixture, nil when it cannot be read.
var a2Town = func() map[string][2]float64 {
	b, err := os.ReadFile("../town/testdata/townnpc/act2-lutgholein.json")
	if err != nil {
		return nil
	}
	var f struct {
		Presets []struct {
			Name string
			X, Y float64
		}
	}
	if json.Unmarshal(b, &f) != nil {
		return nil
	}
	m := map[string][2]float64{}
	for _, p := range f.Presets {
		if _, dup := m[p.Name]; !dup {
			m[p.Name] = [2]float64{p.X, p.Y}
		}
	}
	return m
}()

// at resolves a spot to an open cell of the level (shared frame), or says why not.
func (e *a2Env) at(sp a2Spot) (input.Point, string) {
	o := input.Point{X: e.rect.X, Y: e.rect.Y}
	near := func(p input.Point, rad int) (input.Point, string) {
		if q, ok := nearestOpen(e.g, e.rect, p, rad); ok {
			return q, ""
		}
		return input.Point{}, fmt.Sprintf("no open cell within %d of %v", rad, p)
	}
	switch sp.kind {
	case "goto":
		f := e.s.frames[e.level]
		return near(input.Point{X: o.X + int(5*f.HX), Y: o.Y + int(5*f.HY)}, 12)
	case "npc":
		p, ok := a2Town[sp.name]
		if !ok {
			return input.Point{}, "npc " + sp.name + " not in the fixture"
		}
		return near(input.Point{X: o.X + int(5*p[0]), Y: o.Y + int(5*p[1])}, 6)
	case "exit":
		for _, x := range e.rec.Bot.Exits {
			if x.Dest == sp.n {
				return near(input.Point{X: o.X + x.Pos.X, Y: o.Y + x.Pos.Y}, 25)
			}
		}
		return input.Point{}, fmt.Sprintf("no tile exit to %d", sp.n)
	case "border":
		for _, a := range e.rec.Bot.Adjacent {
			if a.LevelNo != sp.n {
				continue
			}
			c := a.Contact
			var cells []input.Point
			for y := c.Y; y < c.Bottom(); y++ {
				for x := c.X; x < c.Right(); x++ {
					if e.g.Walkable(o.X+x, o.Y+y) {
						cells = append(cells, input.Point{X: o.X + x, Y: o.Y + y})
					}
				}
			}
			if len(cells) < 3 {
				continue
			}
			return near(cells[len(cells)/2], 12)
		}
		return input.Point{}, fmt.Sprintf("no open contact with %d", sp.n)
	case "preset", "wp":
		for _, p := range e.rec.Bot.Presets {
			if sp.kind == "wp" && p.Waypoint || sp.kind == "preset" && p.ID == sp.n {
				return near(input.Point{X: o.X + p.Pos.X, Y: o.Y + p.Pos.Y}, 12)
			}
		}
		return input.Point{}, "no such preset on the record"
	}
	return input.Point{}, "bad spot " + sp.kind
}

// a2Plan runs both profiles on one seed and returns whether the Paladin walk and the Sorceress teleport plan, and a note; a
// non-empty bad means the row could not be set up (no map, no such spot).
func a2Plan(t *testing.T, s *corpusSeed, r a2Row) (walk, tele bool, bad string) {
	t.Helper()
	open, ok := a2Grid(s, r.level, true)
	closed, ok2 := a2Grid(s, r.level, false)
	if !ok || !ok2 {
		return false, false, "no map"
	}
	from, why := open.at(r.from)
	if why != "" {
		return false, false, "from: " + why
	}
	to, why := open.at(r.to)
	if why != "" {
		return false, false, "to: " + why
	}
	// Paladin: walk, doors opened
	_, n := newKnown(t, open.g, from, true)
	o, err := n.observe()
	if err != nil {
		t.Fatal(err)
	}
	res, err := n.plan(o.lm, from, to, 2, nil, 0)
	walk = err == nil && !res.partial
	// Sorceress: teleport, doors closed; the last landing cell must be within one hop of the goal
	_, n2 := newKnown(t, closed.g, from, true)
	n2.TeleportKey = "f2"
	o2, err := n2.observe()
	if err != nil {
		t.Fatal(err)
	}
	path, reached := n2.planHops(o2, to)
	tele = reached && (len(path) == 0 || dist(path[len(path)-1], to) <= n2.teleRange())
	return walk, tele, ""
}

func a2Seeds(t *testing.T) []*corpusSeed {
	t.Helper()
	seeds := corpusSeeds(navCorpusSample)
	if len(seeds) == 0 {
		t.Fatal("no corpus sample under " + navCorpusSample)
	}
	// under -race the planner is five to ten times slower (docs/process/timing-tests.md): a fixed spread of three seeds
	if raceEnabled && len(seeds) > 3 {
		seeds = []*corpusSeed{seeds[0], seeds[len(seeds)/2], seeds[len(seeds)-1]}
	} else if testing.Short() && len(seeds) > 4 {
		seeds = seeds[:4]
	}
	return seeds
}

// Every Act 2 destination row plans on every seed, as a Paladin (walk) and as a Sorceress (teleport). The Arcane Sanctuary is the
// maze: the row says whether walking has a way from the portal to the journal.
func TestAct2PlanRows(t *testing.T) {
	if a2Town == nil {
		t.Fatal("town fixture ../town/testdata/townnpc/act2-lutgholein.json not readable")
	}
	seeds := a2Seeds(t)
	var table strings.Builder
	for _, r := range a2Rows() {
		ran, walked := 0, 0
		for _, s := range seeds {
			walk, tele, bad := a2Plan(t, s, r)
			// a waypoint object streams in late: a record without the preset has no goal to plan to (U, knownWaypointPos)
			if r.to.kind == "wp" && strings.HasSuffix(bad, "no such preset on the record") {
				continue
			}
			fmt.Fprintf(&table, "%-24s seed %s walk=%v tele=%v %s\n", r.id, s.name, walk, tele, bad)
			if bad != "" {
				t.Errorf("%s seed %s: %s", r.id, s.name, bad)
				continue
			}
			ran++
			if walk {
				walked++
			} else if r.walk == "all" {
				t.Errorf("%s seed %s: Paladin (walk) finds no way", r.id, s.name)
			}
			if !tele {
				t.Errorf("%s seed %s: Sorceress (teleport) finds no way", r.id, s.name)
			}
		}
		minSeeds := min(len(seeds), 3)
		if raceEnabled {
			minSeeds = 1 // three seeds only; a late-streaming waypoint preset may be on one of them
		}
		if ran < minSeeds {
			t.Errorf("%s: planned on %d seeds, want at least %d", r.id, ran, minSeeds)
		}
		if r.walk == "some" && walked == 0 {
			t.Errorf("%s: the Paladin walks on no seed", r.id)
		}
	}
	if os.Getenv("ACT2PLAN_TABLE") != "" {
		t.Log("\n" + table.String())
	}
}

// The true tomb (object 152, the orifice) is on exactly one of the seven tomb levels of a seed, and the Sorceress plans from the
// tomb's entrance to it (the Paladin walk is logged: the tombs are door mazes and the sample has no doors).
func TestAct2TrueTombPlans(t *testing.T) {
	for _, s := range a2Seeds(t) {
		var tombs []int
		for l := 66; l <= 72; l++ {
			if rec := s.rec(l); rec != nil {
				for _, p := range rec.Bot.Presets {
					if p.ID == 152 {
						tombs = append(tombs, l)
						break
					}
				}
			}
		}
		if len(tombs) != 1 {
			t.Errorf("seed %s: orifice on tomb levels %v, want exactly one", s.name, tombs)
			continue
		}
		r := a2Row{fmt.Sprintf("tomb%d.orifice", tombs[0]), tombs[0], ex(46), ob(152), "unproven"}
		walk, tele, bad := a2Plan(t, s, r)
		if bad != "" || !tele {
			t.Errorf("seed %s %s: teleport %v %s", s.name, r.id, tele, bad)
		}
		t.Logf("seed %s %s: Paladin walk %v (U: doors of the record are not in the sample)", s.name, r.id, walk)
	}
}

// The level graph of the recorded Act 2 (tile exits and open border contacts of every level of a seed) routes from Lut Gholein to
// every walkable destination, and not to the Canyon, the tombs, the lair or the Arcane Sanctuary (red portal, waypoint and portal
// object only); the Canyon routes to its seven tombs.
func TestAct2RouteFromLutGholein(t *testing.T) {
	want := map[int][]int{
		47: {47}, 48: {47, 48}, 49: {47, 48, 49},
		50: {50}, 51: {50, 51}, 52: {50, 51, 52}, 53: {50, 51, 52, 53}, 54: {50, 51, 52, 53, 54},
		41: {41}, 42: {41, 42}, 43: {41, 42, 43}, 56: {41, 42, 56}, 57: {41, 42, 56, 57}, 60: {41, 42, 56, 57, 60},
		62: {41, 42, 43, 62}, 63: {41, 42, 43, 62, 63}, 64: {41, 42, 43, 62, 63, 64},
		44: {41, 42, 43, 44}, 45: {41, 42, 43, 44, 45}, 58: {41, 42, 43, 44, 45, 58}, 61: {41, 42, 43, 44, 45, 58, 61},
	}
	for _, s := range a2Seeds(t) {
		n := &Navigator{}
		n.defaults()
		n.seen = map[edgeKey]bool{}
		for l := 40; l <= 74; l++ {
			e, ok := a2Grid(s, l, false)
			if !ok {
				continue
			}
			for _, x := range e.rec.Bot.Exits {
				n.seen[edgeKey{l, x.Dest}] = true
			}
			for _, a := range e.rec.Bot.Adjacent {
				if _, why := e.at(bd(a.LevelNo)); why == "" {
					n.seen[edgeKey{l, a.LevelNo}] = true
				}
			}
		}
		for to, w := range want {
			if got, err := n.Route(40, to); err != nil || fmt.Sprint(got) != fmt.Sprint(w) {
				t.Errorf("seed %s Route(40,%d) = %v, %v; want %v", s.name, to, got, err, w)
			}
		}
		for _, to := range []int{46, 66, 69, 72, 73, 74} {
			if got, err := n.Route(40, to); err == nil {
				t.Errorf("seed %s Route(40,%d) = %v: no walkable way is known", s.name, to, got)
			}
		}
		for to := 66; to <= 72; to++ {
			if got, err := n.Route(46, to); err != nil || fmt.Sprint(got) != fmt.Sprint([]int{to}) {
				t.Errorf("seed %s Route(46,%d) = %v, %v", s.name, to, got, err)
			}
		}
	}
}

// The Act 2 waypoints: nine rows in game.exe's order on act tab 1; every other Act 2 level has none.
func TestAct2WaypointSlots(t *testing.T) {
	want := []int{40, 48, 42, 57, 43, 44, 52, 74, 46}
	for row, lv := range want {
		if a, r, ok := waypointSlot(lv); !ok || a != 1 || r != row {
			t.Errorf("level %d: slot (%d,%d,%v), want (1,%d)", lv, a, r, ok, row)
		}
	}
	for lv := 40; lv <= 74; lv++ {
		found := false
		for _, w := range want {
			found = found || w == lv
		}
		if _, _, ok := waypointSlot(lv); ok != found {
			t.Errorf("level %d: waypoint slot %v, want %v", lv, ok, found)
		}
	}
}
