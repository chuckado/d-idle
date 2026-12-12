package nav

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// The transition coverage gate (card navcorpus, docs/nav-corpus.md). For every walkable row of the five act tables and
// every corpus seed, the executor crosses from every PLAY entry of the from level: every tile exit, every border contact
// segment of a neighbour and every waypoint. The recorded arrival cell is never an entry: it is where `debug goto` put the hero (MANIFEST
// Arrival "setup-goto"), a pocket no play path has to start from. A row whose only entry is its own gate starts there.
//
// A pair is (seed, from, to, entry). The gate fails when a pair listed in the baseline (the pairs that arrived before) does
// not arrive now. Every pair that does not arrive gets a reason code:
//
//	no_map         the seed has no record or grid of a level the row needs, or the sim cannot lay the levels out
//	no_entry       the from level has no play entry on open ground (every gate and waypoint of it reads shut on the record)
//	bridge         a bridge row (kind bridge: a walk that needs an object state nav does not own)
//	quest_state    the row's note says a quest gates it (Compelling Orb, palace guards)
//	needs_door     a far-side door (door_far_side), or the gate is reachable on the map only with the doors opened
//	needs_break    the gate is reachable on the map only with the doors opened and the barrels broken
//	no_link        the seed's map has no tile exit or border contact from the level to the target (a seed-dependent row)
//	sealed_pocket  the gate is not reachable from the entry even with every door and barrel opened (the map's own pocket)
//	executor:<why> the gate IS reachable on the map as recorded: the executor failed a walk the map allows (a nav bug or a
//	               sim artifact; <why> is the failure class of corpusrun_test.go)
//
// Env: NAV_CORPUS=<seed root> (default testdata/navcorpus, the committed sample), NAV_COVERAGE_BASELINE=<file> (default
// testdata/navcorpus/coverage-baseline.json), NAV_COVERAGE_WRITE=1 rewrites the baseline with the pairs that arrive now,
// NAV_COVERAGE_OUT=<file> writes the markdown report, NAV_COVERAGE_ACTS=1,2 limits the acts.

const navCorpusSample = "testdata/navcorpus"

type coverageResult struct {
	corpusResult
	reason string
	s      *corpusSeed // for a retry: the seed, row and entry of the pair
	row    Transition
	at     corpusEntry
}

func (r coverageResult) key() string {
	return fmt.Sprintf("%s:%d>%d@%s", r.seed, r.from, r.to, r.entry)
}

// coverageRows are the walkable rows of the tables, optionally limited to some acts.
func coverageRows(acts string) []Transition {
	var out []Transition
	for _, r := range TransitionRows() {
		if !r.walkable() {
			continue
		}
		if acts != "" && !strings.Contains(","+acts+",", fmt.Sprintf(",%d,", actOfLevel(r.From))) {
			continue
		}
		out = append(out, r)
	}
	return out
}

// coverageEntries are the play entries of from for a crossing to to: every entry but the arrival cell and the gate to to
// itself, plus every waypoint; the gate alone when there is nothing else.
func coverageEntries(w *corpusWorld, s *corpusSeed, to int) []corpusEntry {
	var out, gate []corpusEntry
	b := fmt.Sprintf("border>%d", to)
	for _, e := range w.entries(s) {
		switch {
		case e.label == "arrival":
		case e.label == fmt.Sprintf("tile>%d", to) || e.label == b || strings.HasPrefix(e.label, b+"#"):
			gate = append(gate, e)
		default:
			out = append(out, e)
		}
	}
	// a waypoint of the level is a play entry too (the hero arrives on it from town)
	l := w.levels[w.from]
	for i, wp := range l.lm.Waypoints() {
		if p, ok := nearestOpen(w.s.truth, l.rect, input.Point{X: wp.Pos.X, Y: wp.Pos.Y}, 12); ok {
			out = append(out, corpusEntry{fmt.Sprintf("waypoint#%d", i+1), p})
		}
	}
	if len(out) == 0 && len(gate) > 0 {
		return gate[:1]
	}
	return out
}

// runCoverage crosses every row from every entry on every seed and classifies the failures.
func runCoverage(seeds []*corpusSeed, rows []Transition) []coverageResult {
	type job struct {
		s     *corpusSeed
		row   Transition
		entry corpusEntry
	}
	var jobs []job
	var res []coverageResult
	for _, s := range seeds {
		for _, r := range rows {
			w, ok := s.buildWorld(r.From)
			if !ok || w.levels[r.To] == nil {
				res = append(res, coverageResult{corpusResult: corpusResult{seed: s.name, from: r.From, to: r.To, entry: "-"}, reason: "no_map"})
				continue
			}
			es := coverageEntries(w, s, r.To)
			if len(es) == 0 {
				res = append(res, coverageResult{corpusResult: corpusResult{seed: s.name, from: r.From, to: r.To, entry: "-"}, reason: "no_entry"})
			}
			for _, e := range es {
				jobs = append(jobs, job{s, r, e})
			}
		}
	}
	out := make([]coverageResult, len(jobs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(1, runtime.GOMAXPROCS(0)))
	for i, j := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			out[i] = crossPair(j.s, j.row, j.entry)
		}()
	}
	wg.Wait()
	return append(res, out...)
}

// crossPair runs one pair in a fresh world and classifies a failure.
func crossPair(s *corpusSeed, row Transition, e corpusEntry) coverageResult {
	base := corpusResult{seed: s.name, from: row.From, to: row.To, entry: e.label}
	w, ok := s.buildWorld(row.From)
	if !ok {
		return coverageResult{corpusResult: base, reason: "no_map"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	r := w.runCrossing(ctx, row.To, e, crossFor("exec"))
	r.seed = s.name
	cr := coverageResult{corpusResult: r, s: s, row: row, at: e}
	if !r.arrived {
		cr.reason = coverageReason(s, row, e, r)
	}
	return cr
}

// coverageReason classifies a crossing that did not arrive (see the codes above).
func coverageReason(s *corpusSeed, row Transition, e corpusEntry, r corpusResult) string {
	switch {
	case row.Kind == KindBridge:
		return "bridge"
	case strings.Contains(strings.ToLower(row.Note), "quest"):
		return "quest_state"
	case r.err != nil && strings.Contains(r.err.Error(), "door_far_side"):
		return "needs_door"
	}
	w, ok := s.buildWorld(row.From) // a fresh world: the crossing opened doors in its own
	if !ok {
		return "no_map"
	}
	if failClass(r) == "no_exit" && !w.linked(s, row.To) {
		return "no_link"
	}
	switch {
	case w.gateReachable(e.at, row.To, 0):
		return "executor:" + failClass(r)
	case w.gateReachable(e.at, row.To, 5):
		return "needs_door"
	case w.gateReachable(e.at, row.To, 3):
		return "needs_break"
	}
	return "sealed_pocket"
}

// linked says whether the seed's map has any way from the level to `to`: a tile exit or a border contact segment. A
// seed-dependent walk row (the table says "linked in 11 of 24 seeds") has none on the other seeds, and no executor can
// cross what the map does not connect.
func (w *corpusWorld) linked(s *corpusSeed, to int) bool {
	b := fmt.Sprintf("border>%d", to)
	for _, e := range w.entries(s) {
		if e.label == fmt.Sprintf("tile>%d", to) || e.label == b || strings.HasPrefix(e.label, b+"#") {
			return true
		}
	}
	return false
}

// gateReachable says whether a cell of the gate to `to` is reachable from p on the recorded map (8-connected, no corner
// cutting). open 0: as recorded; 5: the doors opened; 3: the doors opened and the barrels broken (the sim's boxes). The gate
// of a tile row is any cell within warpReach of the exit, of a walk row any open cell of the target level.
func (w *corpusWorld) gateReachable(p input.Point, to int, open int) bool {
	g := w.s.truth
	b := g.Bounds()
	free := func(x, y int) bool { return b.Contains(x, y) && g.Walkable(x, y) }
	if open > 0 {
		opened := map[d2map.Point]bool{}
		for _, box := range w.doors {
			if box.W == 5 || open == 3 {
				for _, c := range cellsOf([]d2map.Rect{box}) {
					opened[c] = true
				}
			}
		}
		base := free
		free = func(x, y int) bool { return base(x, y) || b.Contains(x, y) && opened[d2map.Point{X: x, Y: y}] }
	}
	var tiles []d2map.Exit
	for _, e := range w.exits[w.from] {
		if e.Dest == to {
			tiles = append(tiles, e)
		}
	}
	dest := w.levels[to]
	goal := func(x, y int) bool {
		for _, e := range tiles {
			if dist(input.Point{X: x, Y: y}, input.Point{X: e.Pos.X, Y: e.Pos.Y}) <= warpReach {
				return true
			}
		}
		return len(tiles) == 0 && dest != nil && dest.rect.Contains(x, y)
	}
	if !free(p.X, p.Y) {
		return false
	}
	seen := map[d2map.Point]bool{{X: p.X, Y: p.Y}: true}
	q := []d2map.Point{{X: p.X, Y: p.Y}}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		if goal(c.X, c.Y) {
			return true
		}
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				n := d2map.Point{X: c.X + dx, Y: c.Y + dy}
				if (dx == 0 && dy == 0) || seen[n] || !free(n.X, n.Y) {
					continue
				}
				if dx != 0 && dy != 0 && (!free(c.X+dx, c.Y) || !free(c.X, c.Y+dy)) {
					continue
				}
				seen[n] = true
				q = append(q, n)
			}
		}
	}
	return false
}

// coverageReport is the markdown report: per act, per row, and the unwalkable pairs grouped by reason.
func coverageReport(res []coverageResult, nSeeds int) string {
	type tally struct{ pairs, arrived int }
	act := map[int]*tally{}
	row := map[[2]int]*tally{}
	why := map[[2]int]map[string]int{}
	for _, r := range res {
		a, k := actOfLevel(r.from), [2]int{r.from, r.to}
		if act[a] == nil {
			act[a] = &tally{}
		}
		if row[k] == nil {
			row[k] = &tally{}
		}
		act[a].pairs++
		row[k].pairs++
		if r.arrived {
			act[a].arrived++
			row[k].arrived++
			continue
		}
		if why[k] == nil {
			why[k] = map[string]int{}
		}
		why[k][r.reason]++
	}
	var b strings.Builder
	fmt.Fprintf(&b, "seeds %d\n\n| act | pairs | walkable | share |\n|---|---|---|---|\n", nSeeds)
	tp, ta := 0, 0
	for a := 1; a <= 5; a++ {
		if t := act[a]; t != nil {
			fmt.Fprintf(&b, "| %d | %d | %d | %.1f%% |\n", a, t.pairs, t.arrived, 100*float64(t.arrived)/float64(max(t.pairs, 1)))
			tp, ta = tp+t.pairs, ta+t.arrived
		}
	}
	fmt.Fprintf(&b, "| all | %d | %d | %.1f%% |\n\n", tp, ta, 100*float64(ta)/float64(max(tp, 1)))
	var keys [][2]int
	for k := range why {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i][0] < keys[j][0] || keys[i][0] == keys[j][0] && keys[i][1] < keys[j][1]
	})
	b.WriteString("| from | to | pairs | walkable | unwalkable by reason |\n|---|---|---|---|---|\n")
	for _, k := range keys {
		var ws []string
		for c, n := range why[k] {
			ws = append(ws, fmt.Sprintf("%s %d", c, n))
		}
		sort.Strings(ws)
		fmt.Fprintf(&b, "| %d | %d | %d | %d | %s |\n", k[0], k[1], row[k].pairs, row[k].arrived, strings.Join(ws, ", "))
	}
	return b.String()
}

type coverageBaseline struct {
	Note   string   `json:"note"`
	Passed []string `json:"passed"`
}

func TestTransitionCoverage(t *testing.T) {
	root := os.Getenv("NAV_CORPUS")
	if root == "" {
		root = navCorpusSample
	}
	seeds := corpusSeeds(root)
	if len(seeds) == 0 {
		t.Fatalf("no corpus seeds under %s", root)
	}
	if testing.Short() && root == navCorpusSample && len(seeds) > 4 {
		seeds = seeds[:4]
	}
	if raceEnabled && root == navCorpusSample && len(seeds) > 1 {
		seeds = seeds[:1] // the race detector slows the sim five to ten times: all seeds ran past the package's 10 minutes (queue job 2399)
	}
	if _, err := transitionTable(); err != nil {
		t.Fatal(err)
	}
	res := runCoverage(seeds, coverageRows(os.Getenv("NAV_COVERAGE_ACTS")))
	rep := coverageReport(res, len(seeds))
	t.Logf("transition coverage, %s\n%s", root, rep)
	if f := os.Getenv("NAV_COVERAGE_OUT"); f != "" {
		var b strings.Builder
		b.WriteString(rep)
		b.WriteString("\n| seed | from | to | entry | reason | err |\n|---|---|---|---|---|---|\n")
		for _, r := range res {
			if !r.arrived {
				fmt.Fprintf(&b, "| %s | %d | %d | %s | %s | %v |\n", r.seed, r.from, r.to, r.entry, r.reason, r.err)
			}
		}
		if err := os.WriteFile(f, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, r := range res {
		if !r.arrived && r.reason == "" {
			t.Errorf("%s: no arrival and no reason", r.key())
		}
	}
	path := os.Getenv("NAV_COVERAGE_BASELINE")
	if path == "" {
		path = navCorpusSample + "/coverage-baseline.json"
	}
	now := map[string]bool{}
	var passed []string
	for _, r := range res {
		if r.arrived {
			now[r.key()] = true
			passed = append(passed, r.key())
		}
	}
	if os.Getenv("NAV_COVERAGE_WRITE") == "1" {
		sort.Strings(passed)
		b, _ := json.MarshalIndent(coverageBaseline{Note: "pairs seed:from>to@entry that arrived; written by NAV_COVERAGE_WRITE=1 (docs/nav-corpus.md)", Passed: passed}, "", " ")
		if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("baseline %s: %d pairs", path, len(passed))
		return
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Logf("no baseline %s (%v): nothing to compare", path, err)
		return
	}
	var base coverageBaseline
	if err := json.Unmarshal(b, &base); err != nil {
		t.Fatal(err)
	}
	inRun := map[string]bool{}
	for _, r := range res {
		inRun[r.key()] = true
	}
	byKey := map[string]coverageResult{}
	for _, r := range res {
		byKey[r.key()] = r
	}
	regressed := 0
	for _, k := range base.Passed {
		if inRun[k] && !now[k] {
			// once more alone: the sim's deadline is wall time, and a loaded host can starve a parallel crossing
			if r := byKey[k]; r.s != nil && crossPair(r.s, r.row, r.at).arrived {
				t.Logf("flaky under load, arrived on the retry: %s (%s)", k, r.reason)
				continue
			}
			regressed++
			if regressed <= 40 {
				t.Errorf("regressed: %s walked before and does not now", k)
			}
		}
	}
	if regressed > 40 {
		t.Errorf("... %d regressed pairs in all", regressed)
	}
}
