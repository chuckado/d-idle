package bot

import (
	"bytes"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/questboard"
)

// The margin model calls Andariel safe at any level here; the act gate data (plandata actgates.json) still caps the word at
// risky below its level, with a reason, for a melee and a caster build.
func TestActGateCapsASafeBossWord(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g, _, _ := smBoardRig(t, class, nil)
			g.w.set(func(w *world) { w.level, w.maxL, w.life = 8, 1400, 1400 })
			g.r.SetQuestMargin(func(s *d2.Snapshot, boss, diff string, potions int) (questboard.Hero, *questboard.Encounter, bool) {
				h := questboard.Hero{Class: class.String(), Level: s.Player.Level, MercHired: true, MercAlive: true, Potions: 8}
				if boss == "" {
					return h, nil, true
				}
				return h, &questboard.Encounter{Name: boss, Kind: "boss", Best: 3, Low: 2, Known: true}, true
			})
			g.run()
			defer g.finish()
			g.waitFor("snapshot", func() bool { return g.r.QuestClass() != "" })
			q, c := sistersAndariel(t, g.r)
			rd, ok := g.r.QuestReadiness(q, c)
			if !ok || rd.Word != questboard.ReadyRisky {
				t.Fatalf("word %v ok=%v: %+v", rd.Word, ok, rd)
			}
			found := false
			for _, r := range rd.Reasons {
				found = found || r.Code == "gate_level"
			}
			if !found {
				t.Fatalf("no gate_level reason: %+v", rd.Reasons)
			}
		})
	}
}

func sistersAndariel(t *testing.T, r *Runner) (questboard.Quest, questboard.Chunk) {
	t.Helper()
	x, _ := r.QuestBoard()
	if x == nil {
		t.Fatal("no board")
	}
	rt := r.qbRT()
	q, err := rt.board.Quest("sisters_to_the_slaughter")
	if err != nil {
		t.Fatal(err)
	}
	c, err := q.ChunkByID("andariel")
	if err != nil {
		t.Fatal(err)
	}
	return q, c
}

// A gate that stays unmet logs again whenever the set of short items changes (torso, level, ...) and once more when it is met.
func TestActGateLogsEachChange(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g, _, _ := smBoardRig(t, class, nil)
			buf := &bytes.Buffer{}
			g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
			rt := &boardRT{r: g.r}
			sh := func(codes ...string) []questboard.Reason {
				var out []questboard.Reason
				for _, c := range codes {
					out = append(out, questboard.Reason{Code: c, Text: "x " + c})
				}
				return out
			}
			rt.logGate("q", sh("gate_level", "gate_torso"))
			rt.logGate("q", sh("gate_level", "gate_torso")) // same set: silent
			rt.logGate("q", sh("gate_torso"))
			rt.logGate("q", nil)
			rt.logGate("q", nil)
			if n := strings.Count(buf.String(), "act gate"); n != 3 {
				t.Fatalf("%d lines, want 3:\n%s", n, buf)
			}
			if !strings.Contains(buf.String(), "gate_torso: x gate_torso") || !strings.Contains(buf.String(), "act gate met") {
				t.Fatalf("lines:\n%s", buf)
			}
		})
	}
}

// Card mercchores (owner direction 2026-12-06): a margin wall no longer holds an act boss whose act gate row the hero meets.
// The merc state only moves the odds: dead, none or alive, the word is risky (startable by a tap) with the margin kept as a
// "hard fight" reason, for a melee and a caster build. Under the gate level, or with quests.gateOverWall 0, the wall stands.
func TestActGateMetLiftsTheMarginWall(t *testing.T) {
	type mercCase struct {
		name         string
		hired, alive bool
	}
	mercs := []mercCase{{"dead", true, false}, {"none", false, false}, {"alive", true, true}}
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, mc := range mercs {
			for _, tc := range []struct {
				name  string
				level int
				knob  int
				want  questboard.Word
			}{{"gate met", 20, 1, questboard.ReadyRisky}, {"under gate", 10, 1, questboard.ReadyTooHard}, {"knob off", 20, 0, questboard.ReadyTooHard}} {
				t.Run(class.String()+"/"+mc.name+"/"+tc.name, func(t *testing.T) {
					g, _, _ := smBoardRig(t, class, func(tn *env.Tuning) { tn.Quests.GateOverWall = tc.knob })
					g.w.set(func(w *world) { w.level, w.maxL, w.life = tc.level, 1400, 1400 })
					g.w.belt(101, 102, 103, 104, 105, 106, 107, 108)
					dbg := &bytes.Buffer{}
					g.r.e.Log = slog.New(slog.NewTextHandler(dbg, nil))
					defer func() {
						if t.Failed() {
							t.Log(dbg.String())
						}
					}()
					g.r.SetQuestMargin(func(s *d2.Snapshot, boss, diff string, potions int) (questboard.Hero, *questboard.Encounter, bool) {
						h := questboard.Hero{Class: class.String(), Level: s.Player.Level, MercHired: mc.hired, MercAlive: mc.alive, Potions: 8}
						if boss == "" {
							return h, nil, true
						}
						return h, &questboard.Encounter{Name: boss, Kind: "boss", Best: 0.4, Low: 0.3, Known: true}, true
					})
					g.run()
					defer g.finish()
					g.waitFor("snapshot", func() bool { return g.r.QuestClass() != "" })
					q, c := sistersAndariel(t, g.r)
					rd, ok := g.r.QuestReadiness(q, c)
					if !ok {
						t.Fatal("no readiness")
					}
					gateShort := false
					for _, r := range rd.Reasons {
						gateShort = gateShort || strings.HasPrefix(r.Code, "gate_") && r.Code != questboard.ReasonGateMet
					}
					if tc.name == "gate met" && gateShort {
						t.Fatalf("the rig hero does not meet the gate: %+v", rd.Reasons)
					}
					if rd.Word != tc.want {
						t.Fatalf("word %v, want %v: %s %+v", rd.Word, tc.want, rd.Sentence, rd.Reasons)
					}
					if tc.want == questboard.ReadyRisky {
						codes := map[string]bool{}
						for _, r := range rd.Reasons {
							codes[r.Code] = true
						}
						if !codes[questboard.ReasonGateMet] || !codes[questboard.ReasonMarginLow] || codes[questboard.ReasonMarginWall] {
							t.Fatalf("reasons %+v", rd.Reasons)
						}
						if mc.alive == codes[questboard.ReasonNoMerc] {
							t.Fatalf("merc %s: no_merc reason %v: %+v", mc.name, codes[questboard.ReasonNoMerc], rd.Reasons)
						}
					}
				})
			}
		}
	}
}

// The knob quests.andarielGateLevel lowers only the level item of the Andariel gate: a clvl 11 hero is short of the data row
// (18) by default and meets it at knob 11, for a melee and a caster class; the default path (knob 0) is the row.
func TestActGateAndarielLevelKnob(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, knob := range []int{0, 11} {
			t.Run(class.String()+"/"+strconv.Itoa(knob), func(t *testing.T) {
				g, _, _ := smBoardRig(t, class, func(tn *env.Tuning) { tn.Quests.AndarielGateLevel = knob })
				g.w.set(func(w *world) { w.level, w.maxL, w.life = 11, 1400, 1400 })
				g.w.belt(101, 102, 103, 104, 105, 106, 107, 108)
				g.r.SetQuestMargin(func(s *d2.Snapshot, boss, diff string, potions int) (questboard.Hero, *questboard.Encounter, bool) {
					h := questboard.Hero{Class: class.String(), Level: s.Player.Level, MercHired: true, MercAlive: true, Potions: 8}
					if boss == "" {
						return h, nil, true
					}
					return h, &questboard.Encounter{Name: boss, Kind: "boss", Best: 3, Low: 2, Known: true}, true
				})
				g.run()
				defer g.finish()
				g.waitFor("snapshot", func() bool { return g.r.QuestClass() != "" })
				q, c := sistersAndariel(t, g.r)
				rd, ok := g.r.QuestReadiness(q, c)
				if !ok {
					t.Fatal("no readiness")
				}
				levelShort := false
				for _, r := range rd.Reasons {
					levelShort = levelShort || r.Code == "gate_level"
				}
				if want := knob == 0; levelShort != want {
					t.Fatalf("knob %d: gate_level short = %v, want %v: %+v", knob, levelShort, want, rd.Reasons)
				}
			})
		}
	}
}

// Card deathrules R4 (owner decision 2026-12-11): at the DEFAULT tuning the Andariel gate no longer asks clvl 18; a clvl 11 hero
// meets the level item, for a melee and a caster class.
func TestActGateAndarielLevelDefaultIsEleven(t *testing.T) {
	for _, tc := range []struct {
		class d2.Class
		clvl  int
	}{{d2.Paladin, 10}, {d2.Paladin, 11}, {d2.Sorceress, 10}, {d2.Sorceress, 11}} {
		class, clvl := tc.class, tc.clvl
		t.Run(fmt.Sprintf("%v-%d", class, clvl), func(t *testing.T) {
			g, _, _ := smBoardRig(t, class, func(*env.Tuning) {})
			g.w.set(func(w *world) { w.level, w.maxL, w.life = clvl, 1400, 1400 })
			g.w.belt(101, 102, 103, 104, 105, 106, 107, 108)
			g.r.SetQuestMargin(func(s *d2.Snapshot, boss, diff string, potions int) (questboard.Hero, *questboard.Encounter, bool) {
				h := questboard.Hero{Class: class.String(), Level: s.Player.Level, MercHired: true, MercAlive: true, Potions: 8}
				if boss == "" {
					return h, nil, true
				}
				return h, &questboard.Encounter{Name: boss, Kind: "boss", Best: 3, Low: 2, Known: true}, true
			})
			g.run()
			defer g.finish()
			g.waitFor("snapshot", func() bool { return g.r.QuestClass() != "" })
			q, c := sistersAndariel(t, g.r)
			rd, ok := g.r.QuestReadiness(q, c)
			if !ok {
				t.Fatal("no readiness")
			}
			short := false
			for _, r := range rd.Reasons {
				short = short || r.Code == "gate_level"
			}
			if want := clvl < 11; short != want {
				t.Fatalf("clvl %d: gate_level short = %v, want %v: %+v", clvl, short, want, rd.Reasons)
			}
		})
	}
}

// Card gatekitwait: after the data's wall minutes at the level gate with gold 0 the potion floor and the torso item relax;
// before that, with gold, or short of level, they do not. A melee and a caster build.
func TestActGateWallRelief(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g, _, _ := smBoardRig(t, class, nil)
			clk := newClock()
			g.r.e.Clock = clk
			rt := &boardRT{r: g.r}
			name := strings.ToLower(class.String())
			fam, err := questFamily(name)
			if err != nil {
				t.Fatal(err)
			}
			row, err := plandata.ActGateFor(plandata.GateAndariel, "normal", fam, name)
			if err != nil {
				t.Fatal(err)
			}
			snap := func(gold int) *d2.Snapshot { return &d2.Snapshot{Player: &d2.Player{Gold: gold}} }
			short := []plandata.ActShort{{Code: "gate_potions"}, {Code: "gate_torso"}}
			min := time.Duration(row.Wall.Minutes) * time.Minute
			if rt.atWall("q", row, short, snap(0)) {
				t.Fatal("relief at once")
			}
			clk.now = clk.now.Add(min - time.Minute)
			if rt.atWall("q", row, short, snap(0)) {
				t.Fatal("relief before N")
			}
			clk.now = clk.now.Add(time.Minute)
			if !rt.atWall("q", row, short, snap(0)) {
				t.Fatal("no relief after N")
			}
			// gold breaks the stand and restarts the count
			if rt.atWall("q", row, short, snap(row.Wall.GoldBelow+1)) {
				t.Fatal("relief with gold")
			}
			clk.now = clk.now.Add(min)
			if rt.atWall("q", row, short, snap(0)) {
				t.Fatal("count did not restart")
			}
			// a missing level never relaxes
			lvl := append([]plandata.ActShort{{Code: "gate_level"}}, short...)
			clk.now = clk.now.Add(2 * min)
			rt.atWall("q", row, lvl, snap(0))
			clk.now = clk.now.Add(2 * min)
			if rt.atWall("q", row, lvl, snap(0)) {
				t.Fatal("relief under the level")
			}
		})
	}
}
