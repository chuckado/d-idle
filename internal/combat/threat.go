package combat

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/input"
)

// Missile threat model (card botthreat; docs/botthreat.md). Everything is read from the loaded tables, nothing is
// keyed on a monster or class name except the AI column (runners).

// framesPerSec and subtilesPerVel: path speed per frame = Vel x 0.046875 subtiles, 25 frames per second
// (S: docs/research/monster-missile-trace.md Q6; the same arithmetic reproduces its reach column).
const (
	framesPerSec   = 25.0
	subtilesPerVel = 0.046875
)

// MissileThreat is what the bot knows about one missiles.txt row.
type MissileThreat struct {
	Name      string
	Speed     float64 // subtiles per second, 0 when the row has no Vel
	Dmg       int     // MaxDamage column (the row's own damage; monster missiles take most damage from their owner: I)
	ToHit     bool    // the row rolls to-hit (blockable, dodgeable)
	Blockable bool    // I: the row carries physical damage or rolls to-hit (V trace: all ToHit rows are blockable)
}

// ThreatFromRow derives a MissileThreat from a missiles.txt row.
func ThreatFromRow(m *data.Missile) MissileThreat {
	return MissileThreat{
		Name: m.Name, Speed: float64(m.Vel) * subtilesPerVel * framesPerSec, Dmg: m.MaxDamage,
		ToHit: m.ToHit, Blockable: m.ToHit || m.MaxDamage > 0,
	}
}

// ThreatTable is keyed by missile id.
type ThreatTable map[int]MissileThreat

// BuildThreatTable reads every row of the loaded missiles table. A nil DB gives a nil table.
func BuildThreatTable(db *data.DB) ThreatTable {
	if db == nil {
		return nil
	}
	t := ThreatTable{}
	for _, m := range db.Missiles {
		t[m.ID] = ThreatFromRow(m)
	}
	return t
}

// Verdict is the answer to "what do I do about this missile".
type Verdict int

const (
	VerdictDodge       Verdict = iota // slow enough to leave its path
	VerdictIgnore                     // too fast to dodge and no shooter to answer
	VerdictKillShooter                // too fast to dodge: the shooter is the target
)

func (v Verdict) String() string { return [...]string{"dodge", "ignore", "kill-shooter"}[v] }

// Classify decides for a missile dist subtiles away. reactSec is the time from poll to the character actually
// moving (I: 0.1-0.3 s for a poll plus a click). An unknown row (no speed) keeps the old behaviour: dodge.
func (t MissileThreat) Classify(dist, reactSec float64, shooterKnown bool) Verdict {
	if t.Speed <= 0 || dist/t.Speed >= reactSec {
		return VerdictDodge
	}
	if shooterKnown {
		return VerdictKillShooter
	}
	return VerdictIgnore
}

// Incoming is the ranked view of the hostile missiles near the player.
type Incoming struct {
	Dodge    []input.Point // positions worth stepping away from
	Shooters []uint32      // owner ids of missiles that cannot be dodged
}

// RankIncoming classifies every hostile missile within radius subtiles, most damaging first. A class missing from
// the table counts as dodgeable (the old rule).
func RankIncoming(snap *d2.Snapshot, tbl ThreatTable, radius, reactSec float64) Incoming {
	var in Incoming
	if snap == nil || snap.Player == nil {
		return in
	}
	me := input.Point{X: snap.Player.X, Y: snap.Player.Y}
	owners := map[uint32]bool{}
	for _, u := range snap.Monsters {
		owners[u.ID] = true
	}
	type scored struct {
		pt  input.Point
		dmg int
	}
	var dodge []scored
	seen := map[uint32]bool{}
	for _, m := range hostileMissileUnits(snap) {
		pt := input.Point{X: m.X, Y: m.Y}
		d := pdist(me, pt)
		if d >= radius {
			continue
		}
		th, ok := tbl[m.Class]
		if !ok {
			dodge = append(dodge, scored{pt, 0})
			continue
		}
		switch th.Classify(d, reactSec, owners[m.OwnerID] && m.OwnerType == 1) {
		case VerdictDodge:
			dodge = append(dodge, scored{pt, th.Dmg})
		case VerdictKillShooter:
			if !seen[m.OwnerID] {
				seen[m.OwnerID] = true
				in.Shooters = append(in.Shooters, m.OwnerID)
			}
		}
	}
	sort.SliceStable(dodge, func(i, j int) bool { return dodge[i].dmg > dodge[j].dmg })
	for _, s := range dodge {
		in.Dodge = append(in.Dodge, s.pt)
	}
	return in
}

// hostileMissileUnits is hostileMissiles with the units kept.
func hostileMissileUnits(snap *d2.Snapshot) []d2.Unit {
	if snap == nil || snap.Player == nil {
		return nil
	}
	friendly := Friendlies(snap, nil)
	var out []d2.Unit
	for _, m := range snap.Missiles {
		if _, ok := friendly[m.OwnerID]; ok || (m.OwnerID == snap.Player.ID && m.OwnerType == 0) {
			continue
		}
		out = append(out, m)
	}
	return out
}

// ShooterPeak is the largest single ranged hit a monster row can deal at difficulty d, from the monstats columns
// (attack 1, attack 2, special 1 and the elemental slots). unblockable is I: a ranged monster whose attack columns
// carry no physical damage but an elemental one (Skeleton Mage, Bighead rows in the trace's list). Zero for a melee row.
func ShooterPeak(m *data.Monster, d d2.Difficulty) (peak int, unblockable bool) {
	if m == nil || !m.Shooter() || d < 0 || int(d) > 2 {
		return 0, false
	}
	phys := max(m.A1Max[d], m.A2Max[d])
	elem := 0
	for _, e := range m.Elem {
		elem = max(elem, e.Max)
	}
	peak = max(phys, m.S1Max[d], elem)
	return peak, phys == 0 && elem > 0
}

// ShooterPeakPct is ShooterPeak in points: the columns read as percentages of the monlvl DM row (data.MonsterHit),
// raised to the record sizes of the missiles and skills the row fires (ShooterPeakRecords). An unknown row or table
// gives (0, false): the monster is not kill-first, never a flat guess.
func ShooterPeakPct(db *data.DB, m *data.Monster, d d2.Difficulty) (peak int, unblockable bool) {
	if m == nil || !m.Shooter() || d < 0 || int(d) > 2 {
		return 0, false
	}
	h, err := db.MonsterHit(m, data.Difficulty(d), m.Level[d])
	if err != nil {
		return 0, false
	}
	phys, elem := h.Phys, h.Elem
	if rp, re, err := ShooterPeakRecords(db.MissileByName, db.SkillByName, m); err == nil {
		phys, elem = max(phys, rp), max(elem, re)
	}
	return max(phys, elem), phys == 0 && elem > 0
}

// ShooterPeakRecords is the largest hit in points of the missile records (missiles.txt MaxDamage, physical) and skill
// records (skills.txt MaxDam, and EMax for an elemental skill) the row fires: vampirefireball, meteor, UnHolyBolt, pot
// clouds that the monstats columns never list. The records are read at their base values: U, a monster skill level
// scales them in game.exe and that scaling is not modelled. A missile or skill name the tables lack is an error that
// names the row.
func ShooterPeakRecords(missile func(string) *data.Missile, skill func(string) *data.Skill, m *data.Monster) (phys, elem int, err error) {
	if m == nil {
		return 0, 0, fmt.Errorf("combat: shooter records of an unknown monster")
	}
	for _, n := range m.Missiles {
		ms := missile(n)
		if ms == nil {
			return 0, 0, fmt.Errorf("combat: monster %q fires missile %q which missiles.txt lacks", m.Key, n)
		}
		phys = max(phys, ms.MaxDamage)
	}
	for _, n := range m.SkillNames {
		sk := skill(n)
		if sk == nil {
			return 0, 0, fmt.Errorf("combat: monster %q uses skill %q which skills.txt lacks", m.Key, n)
		}
		if !sk.FiresMissile {
			continue
		}
		phys = max(phys, sk.MaxDam)
		elem = max(elem, sk.EMax)
	}
	return phys, elem, nil
}

// Runs reports whether the monster closes on a retreating player: its monstats Run column is set (the pace its think
// uses when it chases; Act 2 Panther Woman, Leaper, Claw Viper, Scarab, Vulture, Greater Mummy, Vampire; S, the real
// column values are not checked against the shipped tables here, U) or it flies (V: blood hawks charge). A walk-away
// retreat does not break contact.
func Runs(m *data.Monster) bool { return m != nil && (m.Run > 0 || m.Flying) }

// Stands reports whether a monster that does not come to the player is behaving normally: its monstats AI is listed
// in classdata/standers.json (S: docs/research/mon-wake-trace.md).
func Stands(m *data.Monster) bool { return m != nil && standerAIs()[strings.ToLower(m.AI)] }

var standerAIs = sync.OnceValue(func() map[string]bool {
	var f struct{ AI []string }
	b, err := classFS.ReadFile("classdata/standers.json")
	if err == nil {
		err = json.Unmarshal(b, &f)
	}
	if err != nil {
		panic("combat: classdata/standers.json: " + err.Error())
	}
	m := map[string]bool{}
	for _, n := range f.AI {
		m[strings.ToLower(n)] = true
	}
	return m
})

// anyRunner reports whether a living hostile within d subtiles runs.
func anyRunner(hs []Target, d float64) bool {
	for _, h := range hs {
		if h.Dist <= d && Runs(h.Mon) {
			return true
		}
	}
	return false
}
