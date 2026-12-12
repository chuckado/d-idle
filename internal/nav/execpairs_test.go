package nav

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// Regression pairs of the transition coverage gate (card navexec2). Each pair is seed:from>to@entry of the committed
// corpus sample and failed with the reason in its group before the fix; each must arrive now. The corpus walks on foot
// (the sim's hero does not teleport), the case of the Paladin and of the Sorceress without mana.

// pairArrives crosses one pair in a fresh world the way TestTransitionCoverage does.
func pairArrives(t *testing.T, key string) {
	t.Helper()
	seed, rest, _ := strings.Cut(key, ":")
	ft, entry, _ := strings.Cut(rest, "@")
	fs, ts, _ := strings.Cut(ft, ">")
	from, _ := strconv.Atoi(fs)
	to, _ := strconv.Atoi(ts)
	for _, s := range corpusSeeds(navCorpusSample) {
		if s.name != seed {
			continue
		}
		for _, row := range TransitionRows() {
			if row.From != from || row.To != to {
				continue
			}
			w, ok := s.buildWorld(from)
			if !ok {
				t.Fatalf("%s: no world", key)
			}
			for _, e := range coverageEntries(w, s, to) {
				if e.label != entry {
					continue
				}
				if r := crossPair(s, row, e); !r.arrived {
					t.Errorf("%s: did not arrive (%s): %v", key, r.reason, r.err)
				}
				return
			}
		}
	}
	t.Fatalf("%s: pair not found in the sample", key)
}

func TestCoverageRegressionPairs(t *testing.T) {
	if _, err := transitionTable(); err != nil {
		t.Fatal(err)
	}
	groups := map[string][]string{
		// the hero stands inside the read trigger area of an unwanted exit (it arrived by it): the gate refused every click
		"start inside a read trigger area": {"204:88>78@tile>89", "204:89>88@tile>91", "207:86>78@tile>87", "216:86>78@tile>87", "224:113>112@tile>115", "224:130>131@tile>129"},
		// the waypoint lies in the area and the corridor goes on past it
		"click beyond a read trigger area": {"241:31>32@tile>30", "223:87>86@tile>90"},
		// the hero grazes a wall corner on the straight line to the waypoint (sim and engine do not slide round it)
		"wall corner": {"224:77>78@waypoint#1", "230:106>105@waypoint#1", "228:10>4@tile>5"},
	}
	for name, keys := range groups {
		if raceEnabled { // one pair of each group under -race (card navracefast): the sim is five to ten times slower
			keys = keys[:1]
		}
		t.Run(name, func(t *testing.T) {
			for _, k := range keys {
				t.Run(fmt.Sprint(k), func(t *testing.T) { pairArrives(t, k) })
			}
		})
	}
}
