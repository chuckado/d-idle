package bot

import (
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/boss"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/quest"
	"d2lod-bot/internal/questboard"
)

// applyActGates caps the readiness word of every act boss quest the board starts by itself (autoStart ready) at risky while the
// hero is short of its act gate row (plandata actgates.json: level, potions, body armour, resist). It only lowers a word: a
// player's Start tap is never held by it (docs/questboard.md), the board's own auto-start takes safe words only. A missing row
// (an unknown archetype, another difficulty) fails closed with a reason that names it. Callers hold rt.mu.
func (rt *boardRT) applyActGates(s *d2.Snapshot) {
	if rt.ready == nil || s == nil || s.Player == nil {
		return
	}
	diff := strings.ToLower(difficultyName(s.Player.Difficulty))
	for _, q := range rt.board.Quests() {
		if q.AutoStart != "ready" {
			continue
		}
		var short []questboard.Reason
		fam, err := rt.board.Families.Family(rt.class)
		var row plandata.ActGate
		if err == nil {
			row, err = plandata.ActGateFor(strings.ToLower(q.Boss), diff, fam, rt.class)
			if q.Boss == plandata.GateAndariel {
				row = row.WithLevel(rt.r.e.Tune.Quests.AndarielGateLevel)
			}
		}
		if err != nil {
			short = []questboard.Reason{{Code: "gate_row", Text: "have no act gate row for this boss yet"}}
			if why := err.Error(); why != rt.gateErr {
				rt.gateErr = why
				rt.r.e.Log.Warn("act gate row missing: the board will not start the boss by itself", "quest", q.ID, "err", why)
			}
		} else {
			h := rt.actHero(s, q.Boss)
			gs := row.Short(h)
			if rt.atWall(q.ID, row, gs, s) {
				row = row.Relieved()
				gs = row.Short(h)
			}
			for _, g := range gs {
				short = append(short, questboard.Reason{Code: g.Code, Text: g.Text})
			}
		}
		rt.logGate(q.ID, short)
		if len(short) == 0 {
			if err == nil {
				rt.gateOverWall(q)
			}
			continue
		}
		for _, c := range q.Chunks {
			k := questboard.ChunkKey(q.ID, c.ID)
			if rt.ready[k] != questboard.ReadySafe {
				continue
			}
			rt.ready[k] = questboard.ReadyRisky
			if rt.explain == nil {
				rt.explain = map[string]questboard.Readiness{}
			}
			rd := rt.explain[k]
			rd.Word = questboard.ReadySafe
			rt.explain[k] = rd.WithShort(short)
		}
	}
}

// atWall reports that the hero has stood at the level gate, short of other items and out of gold, for the row's wall minutes
// (data: plandata ActWall). The start of the stand is kept in gateSeen under "wall/<quest>" and cleared when any condition
// breaks. Once true it stays true while the stand lasts, so the relieved row is what the board reads from then on.
// Callers hold rt.mu.
func (rt *boardRT) atWall(quest string, row plandata.ActGate, short []plandata.ActShort, s *d2.Snapshot) bool {
	key := "wall/" + quest
	gold, _ := releaseWake(s)
	stuck := row.Wall.Minutes > 0 && len(short) > 0 && gold <= row.Wall.GoldBelow
	for _, g := range short {
		stuck = stuck && g.Code != "gate_level"
	}
	if !stuck {
		delete(rt.gateSeen, key)
		delete(rt.gateSeen, key+"/logged")
		return false
	}
	now := rt.r.e.Clock.Now()
	if rt.gateSeen == nil {
		rt.gateSeen = map[string]string{}
	}
	since, err := time.Parse(time.RFC3339Nano, rt.gateSeen[key])
	if err != nil {
		rt.gateSeen[key] = now.Format(time.RFC3339Nano)
		return false
	}
	if now.Sub(since) < time.Duration(row.Wall.Minutes)*time.Minute {
		return false
	}
	if rt.gateSeen[key+"/logged"] == "" {
		rt.gateSeen[key+"/logged"] = "1"
		rt.r.e.Log.Info("act gate wall: lowering the potion floor and dropping the body-armour item", "quest", quest, "minutes", row.Wall.Minutes, "gold", gold, "potions", row.Wall.Potions)
	}
	return true
}

// gateOverWall lifts a margin wall on the chunks of an act boss quest whose act gate row the hero meets (knob
// quests.gateOverWall): the word becomes risky, so a Start tap can start it, and the margin stays as a reason. The row
// already reads the merc-less level while no merc lives (ActGate.Short), so a missing or dead merc lowers the odds but
// never holds the boss by itself (owner direction 2026-12-06). Auto-start is untouched: it takes safe words only.
// Callers hold rt.mu.
func (rt *boardRT) gateOverWall(q questboard.Quest) {
	if rt.r.e.Tune.Quests.GateOverWall == 0 {
		return
	}
	for _, c := range q.Chunks {
		k := questboard.ChunkKey(q.ID, c.ID)
		if rt.ready[k] != questboard.ReadyTooHard {
			continue
		}
		rd, ok := rt.explain[k]
		if !ok {
			rd = questboard.Readiness{Word: questboard.ReadyTooHard}
		}
		rd = rd.OverWall(questboard.Reason{Code: questboard.ReasonGateMet, Text: "meet the act gate, so the fight is allowed"})
		if rd.Word == questboard.ReadyTooHard {
			continue
		}
		rt.ready[k] = rd.Word
		if rt.explain == nil {
			rt.explain = map[string]questboard.Readiness{}
		}
		rt.explain[k] = rd
		if rt.gateSeen == nil {
			rt.gateSeen = map[string]string{}
		}
		if rt.gateSeen["overwall/"+k] != rd.Sentence {
			rt.gateSeen["overwall/"+k] = rd.Sentence
			rt.r.e.Log.Info("act gate met over the margin wall: the boss may start", "chunk", k, "why", rd.Sentence)
		}
	}
}

// logGate writes one log line whenever the set of unmet gate items of a boss quest changes (torso, potions, resist, level),
// including back to met, so a gate that stays unmet for hours says which item holds it. Callers hold rt.mu.
func (rt *boardRT) logGate(quest string, short []questboard.Reason) {
	codes := make([]string, 0, len(short))
	texts := make([]string, 0, len(short))
	for _, r := range short {
		codes = append(codes, r.Code)
		texts = append(texts, r.Code+": "+r.Text)
	}
	key := strings.Join(codes, ",")
	rt.r.inv.noteGateEval(quest, key == "", rt.r.e.Clock.Now())
	if rt.gateSeen == nil {
		rt.gateSeen = map[string]string{}
	}
	if old, seen := rt.gateSeen[quest]; seen && old == key || !seen && key == "" {
		return
	}
	rt.gateSeen[quest] = key
	if key == "" {
		rt.r.e.Log.Info("act gate met: the board may start the boss", "quest", quest)
		return
	}
	rt.r.e.Log.Info("act gate unmet: the board holds the boss back", "quest", quest, "short", strings.Join(texts, "; "))
}

// actHero reads the hero as the act gate needs it, from the world the board just built (belt and pack potions, merc).
func (rt *boardRT) actHero(s *d2.Snapshot, bossName string) plandata.ActHero {
	p := s.Player
	return plandata.ActHero{
		Level: p.Level, MercAlive: rt.w.HasMerc, Potions: rt.w.Potions, MaxLife: p.MaxLife, Antidotes: rt.w.Antidotes, TwoWeapons: rt.twoWeapons(s), Torso: s.Inventory.Equipped(d2.BodyTorso) != nil,
		LowestResist: min(p.Resist.Fire, p.Resist.Cold, p.Resist.Lightning, p.Resist.Poison), ResistKnown: true,
		RetreatOn: boss.RetreatOn(bossName, boss.Hero{Class: strings.ToLower(p.Class.String()), Melee: MeleeTank(p.Class), Hardcore: rt.r.Mode().Mode == Hardcore}, rt.r.e.Tune.Boss.Retreat != 0),
	}
}

// autoInput is what the auto-start controller reads each tick: the pause and fight state and the hero state that the retry
// rule of a boss quest compares between attempts (level, body armour, a living merc).
func (r *Runner) autoInput(snap *d2.Snapshot) questboard.AutoInput {
	in := questboard.AutoInput{Paused: r.PlayerPauseView().State != PauseRunning, Calm: r.safeToPause(snap), Farming: r.goldFarmOn() || r.boardFarming() || r.goalOnHopArea()}
	if snap != nil && snap.Player != nil {
		in.Level = snap.Player.Level
		in.Torso = snap.Inventory.Equipped(d2.BodyTorso) != nil
		in.Merc = d2.FindMerc(snap).Alive
		in.Gold, in.Kit = releaseWake(snap)
	}
	return in
}

// goalOnHopArea: the running farm or kill goal stands on the area an act hop starts from (Durance of Hate 3 for the red
// portal). Owner rule 2026-12-10: a bot farming Mephisto must not take the hop, so the goal counts as farming for it.
func (r *Runner) goalOnHopArea() bool {
	r.mu.Lock()
	g, area := r.goal, r.spec.area
	r.mu.Unlock()
	if g == nil || (g.Type != goals.FarmArea && g.Type != goals.KillBoss) || area <= 0 {
		return false
	}
	for _, h := range quest.Hops {
		if h.FromArea == area {
			return true
		}
	}
	return false
}

var (
	famOnce sync.Once
	fams    questboard.Families
	famErr  error
)

// questFamily is the board family (melee, caster, summoner) of a lower-case class name; an unknown class is an error naming it.
func questFamily(class string) (string, error) {
	famOnce.Do(func() {
		var b *questboard.Board
		if b, famErr = questboard.Load(); famErr == nil {
			fams = b.Families
		}
	})
	if famErr != nil {
		return "", famErr
	}
	return fams.Family(class)
}

// andarielKitFrom is the level the Andariel kit is shopped from (two levels below it): the class floor, or with the quest
// board on the act gate level of the board's own start when that is higher, so the hero does not carry the boss purse and
// shuttle to town from the first day it passes the floor.
func (r *Runner) andarielKitFrom(class d2.Class) int {
	low := r.andarielLow(class)
	if !r.questBoardOn() {
		return low
	}
	name := strings.ToLower(class.String())
	fam, err := questFamily(name)
	if err != nil {
		return low
	}
	g, err := plandata.ActGateFor(plandata.GateAndariel, "normal", fam, name)
	if err != nil {
		return low
	}
	g = g.WithLevel(r.e.Tune.Quests.AndarielGateLevel)
	return max(low, min(g.Level, g.LevelMerc))
}

// twoWeapons reports a melee item in both hands, by the same pair rule the fighter casts Double Swing with (decomp80).
func (rt *boardRT) twoWeapons(s *d2.Snapshot) bool {
	code := func(body int) string {
		u := s.Inventory.Equipped(body)
		if u == nil || rt.r.e.Data == nil || u.Class < 0 || u.Class >= len(rt.r.e.Data.Items) || rt.r.e.Data.Items[u.Class] == nil {
			return ""
		}
		return rt.r.e.Data.Items[u.Class].Code
	}
	e := gear.Equipped{Weapon: code(d2.BodyRHand), Offhand: code(d2.BodyLHand)}
	if e.Weapon == "" || e.Offhand == "" {
		return false
	}
	// The pair rule reads skills.txt from the gear tables, whose lookups panic when the tables are absent (a fake boot,
	// CI without game data). Without them the pair cannot be judged: not two weapons, so a gate that needs them stays unmet.
	if gear.Available() != nil {
		return false
	}
	ok, _ := gear.SkillHandsOK("Double Swing", e)
	return ok
}
