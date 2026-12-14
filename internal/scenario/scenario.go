// Package scenario is the data model and the pure logic of the Proving Ground (docs/process/proving-ground.md): a
// scenario declares a minimal precondition (Pre), how the real bot is driven (Trigger, Budget) and what must hold in
// GAME STATE afterwards (Assert). Nothing here talks to a game: the runner (cmd/d2scenario) builds the state with the
// setup builder, plays it on a lockstep d2d slot and reads a State back; Evaluate turns that into a verdict.
package scenario

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"d2lod-bot/internal/leveler"
)

// Version is the scenario file format ("didle.scenario/1"); a file with another version is refused.
const Version = "didle.scenario/1"

// Tiers: fast is the merge-gate subset (seconds to a few virtual minutes each), full is every scenario times the
// class matrix (nightly, long lane), nightly is the act runs (later).
const (
	TierFast    = "fast"
	TierFull    = "full"
	TierNightly = "nightly"
)

// Kinds of scenario.
const (
	KindStep      = "step"      // one quest step or chunk alone, from its own precondition
	KindBehaviour = "behaviour" // something the bot does outside quests (chores, belt, recovery, flail, loot ...)
	KindE2E       = "e2e"       // a chain played end to end
)

// Start modes. "town": the hero is saved in town and the bot walks out itself (no gameplay write after the start, a
// save cannot hold a field position). "field": the runner warps the hero with a lab verb and hands the live d2d to the
// bot (attach); the position is declared SETUP and the run is CHEATED-position, mechanics only.
const (
	StartTown  = "town"
	StartField = "field"
)

// File is one scenario file: a list of scenarios sharing a version.
type File struct {
	Version   string     `json:"version"`
	Scenarios []Scenario `json:"scenarios"`
}

// Scenario is one case. Class and seed come from the matrix at run time, never from the file's pre-state builder.
type Scenario struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Kind  string `json:"kind"`
	Tier  string `json:"tier"`
	// Status "pending" marks a skeleton: it is listed and counted but never run (PendingReason says what is missing).
	Status        string `json:"status,omitempty"`
	PendingReason string `json:"pending_reason,omitempty"`
	// Quest links a step scenario to the quest board data (data/questboard) so the arbiter's shadow mode and the
	// questspec checker can drive from the same declaration.
	Quest *QuestRef `json:"quest,omitempty"`
	// Step is the declared action and target; Pre and Assert are the declared pre and post facts of that step.
	Step   *StepDecl `json:"step,omitempty"`
	Covers []string  `json:"covers,omitempty"` // behaviour ids of behaviours.json
	// Touches are path prefixes of the code this scenario guards; the merge gate runs the fast scenarios whose prefixes
	// match the files a merge changed (empty: always part of the fast gate).
	Touches []string `json:"touches,omitempty"`
	Pre     Pre      `json:"pre"`
	Trigger Trigger  `json:"trigger"`
	Budget  Budget   `json:"budget"`
	Assert  []Assert `json:"assert"`
	Matrix  Matrix   `json:"matrix"`
	// Needs lists capabilities the d2d build must have (verbs, dump keys). A missing one makes the run BLOCKED, not red.
	Needs []string `json:"needs,omitempty"`
	// D2D selects the build: "lab" (default) or "sandbox" (the shipped build of the friend sandbox, env D2D_BIN_SANDBOX).
	Build string `json:"build,omitempty"`
	// Provenance is the text for docs/probes/test-characters.md: what is CHEATED or IMPOSSIBLE about the setup.
	Provenance string `json:"provenance,omitempty"`
	// Faults names a fault set of cmd/d2scenario/faults.json: the runner puts the fault proxy between the bot and the game
	// (field start only; lab soak, never a gate row; docs/probes/faultsoak-design-2026-11-26.md). The soak driver may override it.
	Faults string `json:"faults,omitempty"`
	Notes  string `json:"notes,omitempty"`
	// Witness names the known-bad state this row was seen RED on (a commit or an arm), so the row is known to be able to
	// fail (review 2026-12-04 finding 9; `d2scenario witness` lists the rows without one, report-only).
	Witness *Witness `json:"witness,omitempty"`
	// ExpectLabel is the run label the row is meant to be able to reach (Earned, Verified from gate, Verified or Unverified
	// for a deliberate control). `d2scenario validate` fails when the row's data cannot reach it (predict.go).
	ExpectLabel string `json:"expect_label,omitempty"`
}

// Witness is the proof that a row can go RED: Commit is a known-bad commit (or a tag) the row was run against, Arm the id of
// a sibling row or knob arm that is the known-bad variant. Exactly one is set; Note says where the RED result is recorded.
type Witness struct {
	Commit string `json:"commit,omitempty"`
	Arm    string `json:"arm,omitempty"`
	Note   string `json:"note,omitempty"`
}

// QuestRef names a chunk of data/questboard.
type QuestRef struct {
	Quest string `json:"quest"`
	Chunk string `json:"chunk"`
}

// StepDecl is the action/target declaration shared with the arbiter and the questspec checker.
type StepDecl struct {
	Action string   `json:"action"` // interact, talk, travel, kill, chore ...
	Target string   `json:"target"`
	Nodes  []string `json:"nodes,omitempty"` // task-layer node ids this scenario exercises
}

// Pre is the declared precondition. Every field is optional; the builder applies only what is set.
type Pre struct {
	Start string `json:"start,omitempty"` // town (default) or field
	Area  int    `json:"area,omitempty"`  // levels.txt id, only for start=field
	Level int    `json:"level,omitempty"`
	// FromSave starts the hero from an earned save of this milestone instead of setup verbs (earned.go; the run is EARNED).
	FromSave string `json:"from_save,omitempty"`
	// GearTier is "<class>/T<n>": the hero wears the fixed gear tier of data/gearTiers before the start (card gearsetup, ADR 0033).
	// With no other pre write the setup is SETUP-EQUIPPED, with any other it is CHEATED; items outside the table are refused.
	GearTier string `json:"gear_tier,omitempty"`
	// GateProfile declares the row as a fixed gate-state profile (owner decision 2026-12-08, docs/process/run-labels.md section 6):
	// the gear tier PLUS level, purse, merc, quest words, waypoints and belt, all written before the start and identical every
	// run. Needs gear_tier; any other pre field leaves the row CHEATED. The setup tag is SETUP-GATE (label "Verified from gate").
	GateProfile string `json:"gate_profile,omitempty"`
	// KitExtra is given into the pack after the tier's own kit (the tier clears the pack first, so items in Items or Pack
	// would be wiped; card arenagates: the gate's six healing potions). Needs GearTier; ledgered as part of the tier.
	KitExtra []Item `json:"kit_extra,omitempty"`
	// HeroProfile is the hero library profile of the prepared hero (internal/scenario/hero): "played" (opt-in: the points
	// are spent as the build table spends them and the main attack is bound, so the hero fights with its class skills) or
	// "banked" (every point left unspent, as before the profile existed). Mandatory: Validate refuses a scenario without it.
	HeroProfile string  `json:"hero_profile,omitempty"`
	Gold        int     `json:"gold,omitempty"`
	Stash       int     `json:"stash,omitempty"`
	Difficulty  string  `json:"difficulty,omitempty"` // normal (default), nightmare, hell
	Waypoints   []int   `json:"waypoints,omitempty"`  // waypoint bits to activate (internal/saves waypointTable order)
	Quests      []QWord `json:"quests,omitempty"`     // quest records written as the hero's own state
	// SaveEdit edits the hero's .d2s offline between the prep game and the bot's game (saveedit.go); no memory write. CHEATED.
	SaveEdit *SaveEdit `json:"save_edit,omitempty"`
	Board    *QuestRef `json:"board,omitempty"` // chunk the player accepted (the plan store)
	// BoardAlso lists further chunks accepted in the same game (a plan file that holds more than one record).
	BoardAlso []QuestRef `json:"board_also,omitempty"`
	Items     []Item     `json:"items,omitempty"`
	Belt      []string   `json:"belt,omitempty"` // potion codes in belt order
	Merc      *int       `json:"merc,omitempty"` // hireling.txt Id, nil: none
	// MercLevel is the level of the hired merc (`debug merc level`, devp23 labverbs; 0 keeps the verb's level 1 merc), then healed.
	MercLevel int `json:"merc_level,omitempty"`
	// RoomsUp brings every room of the level into play after the goto (`debug rooms up`, devp28): a town's NPCs (Ormus, Meshif,
	// Alkor) and a level's objects exist only once their room is up. Needs start field.
	RoomsUp bool `json:"rooms_up,omitempty"`
	LifePct int  `json:"life_pct,omitempty"`
	// ClearSpare kills every monster of the level except those of this MonStats id, after the goto (`debug kill spare <id>`,
	// V fork source debug_fight.cpp): the boss arena's duel (card arenarun). Needs start field; the run is CHEATED.
	ClearSpare string `json:"clear_spare,omitempty"`
	// FullLife refills life to the maximum after the verbs (`debug stat 6`, 24.8 fixed point; U until a live read): a level
	// or gear setup write leaves the life of the old level (card arenarun: clvl 15 started at 57 of 187).
	FullLife bool `json:"full_life,omitempty"`
	// Pack is the pack seed: items given to the backpack (the same as Items with where pack, for scenarios that read
	// better with the two lists apart).
	Pack []Item `json:"pack,omitempty"`
	// Worn is the worn start state: each item is given and worn in its slot (lab verbs, before the save).
	Worn []WornItem `json:"worn,omitempty"`
	// Vault seeds the hero's Vault records (docs/process/proving-ground.md, pre.vault_records).
	Vault *VaultSeed `json:"vault_records,omitempty"`
	// Spawn puts monsters beside the hero after the field warp (`debug spawn`, SETUP; field start only, the run is CHEATED).
	Spawn []Spawn `json:"spawn,omitempty"`
	// Warp moves the hero to a cell of the level right after the field warp, before spawns and objects (`debug warp x y`, tile
	// cells of 5 subtiles; SETUP, field start only, the run is CHEATED). The second hero start of a level: the arrival point of a
	// walked-in hero is not the point `debug goto` puts it at.
	Warp *Cell `json:"warp,omitempty"`
	// Objects puts level objects down after the field warp (`debug object add`, devp25 stepverbs; SETUP, field start only).
	Objects []ObjectAdd `json:"objects,omitempty"`
	// Stats are raw `debug stat <id> <value>` writes after the level (stat ids of stats.txt, values as the game stores them:
	// life and mana are fixed point, value x 256). SETUP only: a hero that stands for a geared one in a mechanics drill
	// (card qdmatrix), the run is CHEATED.
	Stats []StatSet `json:"stats,omitempty"`
	// Resists are the hero's resistances for a gate drill (`debug stat 39..46`, the lab fork's resist extension, docs/probes/labstat-2026-12-13.md).
	// SETUP only; the run is CHEATED. Without the extension the engine answers an error and the setup is BLOCKED.
	Resists *ResistSet `json:"resists,omitempty"`
	// Ether is the Ether balance of the account wallet at the start (a credit line in its ledger).
	Ether int `json:"ether,omitempty"`
	// Skills are hard skill points put into a class skill after the level (`debug points <id> <n>`, V docs/d2-spike.md: only a
	// class skill of the character is accepted). SETUP for a drill whose skill no build table learns yet (Whirlwind); the run is CHEATED.
	Skills []SkillSet `json:"skills,omitempty"`
	// Bind puts a class skill on a hand after the points are spent (`cmd select`, the player's own command), by skills.txt
	// NAME: the skill the drill is about instead of the build's main attack. Played profile only; the self-check refuses a
	// hero whose hand does not hold it or who has not learned it. SETUP of the drill: the run is CHEATED.
	Bind []HandBind `json:"bind,omitempty"`
	// Summon casts a summon skill at setup, after the points and the binds (`cmd skill`, the player's own command, N times
	// beside the hero), so a minion drill starts with its army. Played profile and field start only (the handed-over game
	// keeps the summons; a saved one would not). The self-check wants at least Min summons standing. The run is CHEATED.
	Summon []Summon `json:"summon,omitempty"`
}

// HandBind is one Pre.Bind row: a skills.txt skill name and the hand ("right", the default, or "left").
type HandBind struct {
	Skill string `json:"skill"`
	Hand  string `json:"hand,omitempty"`
}

// Summon is one Pre.Summon row: a skills.txt skill name, the casts (default 1) and the summons that must stand after
// them (default 1: a golem recast replaces the golem, and Raise Skeleton needs a corpse, which a fresh field has not).
type Summon struct {
	Skill string `json:"skill"`
	N     int    `json:"n,omitempty"`
	Min   int    `json:"min,omitempty"`
}

// validateHandSkills checks pre.bind and pre.summon without the game tables: names (never ids), hands, counts, and the
// profile and start they need. Whether a name is a skill of the class is the runner's check (the game tables) and
// TestPreSkillNamesExistForTheClass over the checked-in scenarios.
func (s Scenario) validateHandSkills() error {
	at := "scenario " + s.ID
	name := func(key, n string) error {
		if strings.TrimSpace(n) == "" || strings.TrimSpace(n) != n {
			return fmt.Errorf("%s: %s: skill name %q", at, key, n)
		}
		if _, err := strconv.Atoi(n); err == nil {
			return fmt.Errorf("%s: %s: skill %q is an id; name the skill (the class table resolves it)", at, key, n)
		}
		return nil
	}
	if (len(s.Pre.Bind) > 0 || len(s.Pre.Summon) > 0) && (s.Pre.HeroProfile != HeroPlayed || s.Pre.Level < 2) {
		return fmt.Errorf("%s: pre.bind and pre.summon need pre.hero_profile %s and pre.level 2 or more (a banked hero has learned nothing)", at, HeroPlayed)
	}
	hands := map[string]string{}
	for _, b := range s.Pre.Bind {
		if err := name("pre.bind", b.Skill); err != nil {
			return err
		}
		h := b.HandName()
		if h != "left" && h != "right" {
			return fmt.Errorf("%s: pre.bind %s: hand %q (want left or right)", at, b.Skill, b.Hand)
		}
		if o, dup := hands[h]; dup {
			return fmt.Errorf("%s: pre.bind: %s and %s both on the %s hand", at, o, b.Skill, h)
		}
		hands[h] = b.Skill
	}
	for _, m := range s.Pre.Summon {
		if err := name("pre.summon", m.Skill); err != nil {
			return err
		}
		if s.Pre.Start != StartField {
			return fmt.Errorf("%s: pre.summon needs start field (a saved game does not keep the summons)", at)
		}
		if m.N < 0 || m.N > 20 || m.Min < 0 || m.Min > max(m.N, 1) {
			return fmt.Errorf("%s: pre.summon %s: n %d min %d (n 1..20, min at most n)", at, m.Skill, m.N, m.Min)
		}
	}
	return nil
}

// HandName is the hand of the bind with the default applied.
func (b HandBind) HandName() string {
	if b.Hand == "" {
		return "right"
	}
	return b.Hand
}

// Casts and Standing are N and Min with the defaults applied.
func (m Summon) Casts() int    { return max(m.N, 1) }
func (m Summon) Standing() int { return max(m.Min, 1) }

// SkillSet is one Pre.Skills row: a skills.txt id and the points.
type SkillSet struct {
	Skill  int `json:"skill"`
	Points int `json:"points"`
}

// Spawn is one `debug spawn` of Pre.Spawn: a monsters.txt id, how many, and "" (normal), "champion" or "unique".
type Spawn struct {
	// Super names a SuperUniques.txt row (`debug spawn super <name>`, devp25 stepverbs); Monster, N and Mod stay empty then.
	Super   string `json:"super,omitempty"`
	Monster string `json:"monster,omitempty"`
	N       int    `json:"n,omitempty"`
	Mod     string `json:"mod,omitempty"`
}

// ObjectAdd is one `debug object add <class> [x y]`: an objects.txt id, at the hero (X and Y 0) or at that cell.
// Cell is a position in tile cells (5 subtiles).
type Cell struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type ObjectAdd struct {
	Class int `json:"class"`
	X     int `json:"x,omitempty"`
	Y     int `json:"y,omitempty"`
}

// QWord is one quest record (fork layout: act 1 records 0..6, docs/forkcheats.md) and its 16-bit word.
type QWord struct {
	Record int    `json:"record"`
	Word   uint16 `json:"word"`
}

// Item is one item given to the pack (or stash, belt, body) by a declared SETUP verb.
type Item struct {
	Code  string `json:"code"`
	Where string `json:"where,omitempty"` // pack (default), ground (at the hero's feet), stash, body
	Count int    `json:"count,omitempty"`
	// Quality is the item quality of the `debug give` verb (4 magic, 6 rare: docs/forkcheats.md, V); 0 leaves the code's default.
	Quality int `json:"quality,omitempty"`
	// Unid gives the item unidentified (verb flag `unid`).
	Unid bool `json:"unid,omitempty"`
}

// Trigger says how the real bot is driven. Goals is the bot's --goals value; Knobs are tuning overrides.
type Trigger struct {
	Goals string         `json:"goals,omitempty"`
	Knobs map[string]any `json:"knobs,omitempty"`
	// Build is the leveler build (stat and skill table) the hero plays by name, for example "sorceress_fire_normal30": the
	// runner writes it as levelerBuild into the bot's config file. Empty keeps the class default. It must be a table of
	// the class of every matrix class (Validate).
	Build string `json:"build,omitempty"`
	// Acts are the acts the bot may travel in (1-based), written as acts into the bot's config file. Empty keeps the bot's
	// default ([1] plus the act the hero stands in, internal/bot allowedActs).
	Acts []int `json:"acts,omitempty"`
	// Mode is the play mode the run is for: "" or "softcore" (the default) or "hardcore". Hardcore makes the runner write the
	// operator field (config.json hardcore true), so the bot loads the hardcore overlay (card hcarena, ADR 0035); the game's own
	// hardcore bit must agree or the bot refuses to start (card modeflag), so the row needs a hardcore character. The scenario
	// never reads the flag itself.
	Mode string `json:"mode,omitempty"`
	// Driver plays the part of the person: "" (none) or "board-taps", which runs the bot like the friend sandbox does
	// (--ladder --watch, the quest board is built) and taps Start and Hand in on the board of Quest (V docs/probes/cainl3/poll.py).
	Driver string `json:"driver,omitempty"`
	// TapQuest names the quest whose board is tapped; empty means the scenario's own quest (a behaviour scenario names it). A comma
	// list taps those quests in board order, "*" every quest of the board (a campaign stage; the budget bounds the stage).
	TapQuest string `json:"tap_quest,omitempty"`
	// TapTry makes the tapper also press the owner's "Try anyway" (verb try, confirmed) on a chunk the board refuses by readiness
	// (the boss arena tests the fight, not the readiness gate; a measured run never takes the override, V questsapi.go). HTTP tapper only.
	TapTry bool `json:"tap_try,omitempty"`
	// TapRetryMin makes the tapper press "Try again" (verb retry) on a chunk of its quest the board parked, once this many virtual
	// minutes have passed since the park, at most tapRetryMax times (the player who levels the hero and tries again; 0: a park
	// ends the tapper, as before). HTTP tapper on the virtual grid only. A campaign (a comma list or "*") never ends on a park:
	// it taps Stop on the parked chunk, plays the other quests and taps that chunk again after this many minutes (0: 10
	// virtual minutes), at most tapRetryMax times (card parkedhead).
	TapRetryMin int `json:"tap_retry_min,omitempty"`
	// TapChunks limits the taps to these chunks of the scenario's quest (empty: every chunk, a whole chain).
	TapChunks []string `json:"tap_chunks,omitempty"`
	// API are calls the runner makes on the bot's answer listener, with a scenario-local token, as the viewer would
	// (the bot runs with --ladder --watch). Each is sent once, in order, After wall seconds after the bot started.
	API []APICall `json:"api,omitempty"`
	// RestartAtS stops the bot once, this many wall seconds after it started, and starts it again on the same hero and
	// state directory with the rest of the budget (a restart of the service; managed runs only). 0: no restart.
	RestartAtS int `json:"restart_at_s,omitempty"`
	// RestartNewRelease makes the restart look like a new bot release: the first leg runs with D2BOT_RELEASE_ID
	// scenario-release-1, the second with scenario-release-2 (needs restart_at_s).
	RestartNewRelease bool `json:"restart_new_release,omitempty"`
}

// APICall is one request of Trigger.API. Path starts with /api/; the body is sent as JSON.
type APICall struct {
	After  int    `json:"after_s"`
	Method string `json:"method,omitempty"` // default POST
	// Listener is "answer" (default: the bot's answer listener, where the POST routes are) or "view" (the viewer listener:
	// the GET routes such as /api/vault/shop, whose `locked` field is the reveal state).
	Listener string         `json:"listener,omitempty"`
	Path     string         `json:"path"`
	Body     map[string]any `json:"body,omitempty"`
	// Until makes a GET wait for a state instead of a clock: the call is repeated every second (up to WithinS wall seconds)
	// until the JSON field at path Until equals UntilEquals; the reply kept is the last one. Wall-clock reads miss on a
	// fast host (a Mac lab run is a few minutes of play in about a minute), so a reveal is read when it happened.
	Until       string `json:"until,omitempty"`
	UntilEquals any    `json:"until_equals,omitempty"`
	WithinS     int    `json:"within_s,omitempty"`
}

// Satisfied reports whether a reply body meets the call's Until condition (true when the call has none).
func (c APICall) Satisfied(body []byte) bool {
	if c.Until == "" {
		return true
	}
	v, ok := JSONPath(body, c.Until)
	return ok && jsonEqual(v, c.UntilEquals)
}

// TappedQuest is the quest id the board driver taps ("" when the scenario has no driver).
func (s Scenario) TappedQuest() string {
	switch {
	case s.Trigger.Driver != DriverBoardTaps:
		return ""
	case s.Trigger.TapQuest != "":
		return s.Trigger.TapQuest
	}
	return s.Quest.Quest
}

// DriverBoardTaps is the Trigger.Driver value that taps the quest board.
const DriverBoardTaps = "board-taps"

// Budget bounds the run in VIRTUAL minutes (the lockstep clock); WallMin is a safety net in wall minutes.
type Budget struct {
	VirtualMin float64 `json:"virtual_min"`
	WallMin    int     `json:"wall_min,omitempty"`
	// StopOn ends the run by itself on an event instead of at the virtual budget: "boss_killed" stops the bot StopGraceS
	// virtual seconds (default 90) after the boss_killed assert's kill line and the run is judged (official.go). The virtual
	// budget stays the cap; the wall minutes only the VOID cap.
	StopOn     string `json:"stop_on,omitempty"`
	StopGraceS int    `json:"stop_grace_s,omitempty"`
}

// Matrix is the class and seed set of the full tier; the fast tier uses the first class and first seed unless the
// run names them. Classes are names (Paladin, Sorceress ...), resolved by ClassIndex.
type Matrix struct {
	Classes []string `json:"classes"`
	Seeds   []int64  `json:"seeds"`
}

// classIndex is d2d's UI-order index for a NEW character (internal/d2dinput.Spec, docs/d2d-fidelity.md: 0 Barbarian,
// 1 Necromancer, 2 Paladin, 3 Amazon, 4 Sorceress, 5 Druid, 6 Assassin). V live for Paladin, Necromancer and Sorceress;
// V by a failed Proving Ground run (barb1, job 20261120-200655-c7ae): index 3 made an Amazon, so the old Amazon 0 and
// Barbarian 3 were swapped. Druid and Assassin are S (data/smoke/rules.json).
var classIndex = map[string]int{"Barbarian": 0, "Necromancer": 1, "Paladin": 2, "Amazon": 3, "Sorceress": 4, "Druid": 5, "Assassin": 6}

// ClassIndex returns the d2d class index or an error naming the class (never a silent Sorceress).
func ClassIndex(name string) (int, error) {
	i, ok := classIndex[name]
	if !ok {
		return 0, fmt.Errorf("scenario: unknown class %q", name)
	}
	return i, nil
}

// LoadFile reads and validates one scenario file; unknown fields are an error (a typo must not silently drop a fact).
func LoadFile(path string) (File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return File{}, err
	}
	var f File
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return File{}, fmt.Errorf("%s: %w", path, err)
	}
	if f.Version != Version {
		return File{}, fmt.Errorf("%s: version %q, want %q", path, f.Version, Version)
	}
	for i := range f.Scenarios {
		f.Scenarios[i].applyDefaults()
		if err := f.Scenarios[i].Validate(); err != nil {
			return File{}, fmt.Errorf("%s: %w", path, err)
		}
	}
	return f, nil
}

// LoadDir loads every *.json scenario file of dir (sorted) except behaviours.json and tiers.json, and rejects duplicate
// ids.
func LoadDir(dir string) ([]Scenario, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	var all []Scenario
	seen := map[string]string{}
	for _, n := range names {
		if b := filepath.Base(n); b == "behaviours.json" || b == "tiers.json" {
			continue
		}
		f, err := LoadFile(n)
		if err != nil {
			return nil, err
		}
		for _, s := range f.Scenarios {
			if err := CheckOfficialFile(s.ID, n); err != nil {
				return nil, err
			}
			if prev, dup := seen[s.ID]; dup {
				return nil, fmt.Errorf("scenario id %q in %s and %s", s.ID, prev, n)
			}
			seen[s.ID] = n
			all = append(all, s)
		}
	}
	return all, nil
}

func (s *Scenario) applyDefaults() {
	if s.Pre.Start == "" {
		s.Pre.Start = StartTown
	}
	if s.Pre.Difficulty == "" {
		s.Pre.Difficulty = "normal"
	}
	if s.Build == "" {
		s.Build = "lab"
	}
	if s.Trigger.Goals == "" {
		s.Trigger.Goals = "campaign"
	}
	if s.Budget.WallMin == 0 {
		s.Budget.WallMin = int(s.Budget.VirtualMin/5*1.6) + 10 // abrun.sh: 5x is the slow end of the measured 8x to 60x
	}
}

// Validate checks the scenario alone (cross-file checks are in Check).
func (s Scenario) Validate() error {
	at := "scenario " + s.ID
	if !validID(s.ID) {
		return fmt.Errorf("scenario id %q: lower case letters, digits, '.', '-' and '_' only", s.ID)
	}
	if s.Title == "" {
		return fmt.Errorf("%s: no title", at)
	}
	switch s.Kind {
	case KindStep, KindBehaviour, KindE2E:
	default:
		return fmt.Errorf("%s: kind %q", at, s.Kind)
	}
	switch s.Tier {
	case TierFast, TierFull, TierNightly:
	default:
		return fmt.Errorf("%s: tier %q", at, s.Tier)
	}
	if s.Status != "" && s.Status != "active" && s.Status != "pending" {
		return fmt.Errorf("%s: status %q", at, s.Status)
	}
	if s.Pending() && s.PendingReason == "" {
		return fmt.Errorf("%s: pending without pending_reason", at)
	}
	if s.Kind == KindStep && (s.Quest == nil || s.Step == nil) {
		return fmt.Errorf("%s: a step scenario declares quest and step", at)
	}
	switch s.Trigger.Driver {
	case "":
	case DriverBoardTaps:
		if s.Quest == nil && s.Trigger.TapQuest == "" {
			return fmt.Errorf("%s: driver board-taps needs a quest or trigger.tap_quest", at)
		}
		if s.Pre.Board != nil {
			return fmt.Errorf("%s: driver board-taps accepts the chunk itself: drop pre.board", at)
		}
	default:
		return fmt.Errorf("%s: trigger.driver %q", at, s.Trigger.Driver)
	}
	for i, c := range s.Trigger.API {
		if !strings.HasPrefix(c.Path, "/api/") || c.After < 0 || (c.Method != "" && c.Method != "GET" && c.Method != "POST") {
			return fmt.Errorf("%s: trigger.api[%d]: want path /api/..., after_s >= 0, method GET or POST", at, i)
		}
		if c.Listener != "" && c.Listener != "answer" && c.Listener != "view" {
			return fmt.Errorf("%s: trigger.api[%d]: listener %q (want answer or view)", at, i, c.Listener)
		}
		if c.Until != "" && (c.UntilEquals == nil || c.WithinS < 1 || c.WithinS > 600 || (c.Method != "GET")) {
			return fmt.Errorf("%s: trigger.api[%d]: until needs method GET, until_equals and within_s 1..600", at, i)
		}
		if c.Until == "" && (c.UntilEquals != nil || c.WithinS != 0) {
			return fmt.Errorf("%s: trigger.api[%d]: until_equals and within_s need until", at, i)
		}
	}
	if s.Trigger.RestartNewRelease && s.Trigger.RestartAtS <= 0 {
		return fmt.Errorf("%s: trigger.restart_new_release needs restart_at_s", at)
	}
	if s.Trigger.RestartAtS < 0 {
		return fmt.Errorf("%s: trigger.restart_at_s must be >= 0", at)
	}
	for _, a := range s.Trigger.Acts {
		if a < 1 || a > 5 {
			return fmt.Errorf("%s: trigger.acts %d is not an act (1 to 5)", at, a)
		}
	}
	switch s.Trigger.Mode {
	case "", "softcore", "hardcore":
	default:
		return fmt.Errorf("%s: trigger.mode %q is not softcore or hardcore", at, s.Trigger.Mode)
	}
	if s.Trigger.Build != "" {
		lb, err := leveler.LoadBuild(s.Trigger.Build, "")
		if err != nil {
			return fmt.Errorf("%s: trigger.build: %w", at, err)
		}
		for _, c := range s.Matrix.Classes {
			if !strings.EqualFold(c, lb.Class) {
				return fmt.Errorf("%s: trigger.build %q is a %s table, matrix class %s", at, s.Trigger.Build, lb.Class, c)
			}
		}
	}
	if s.Pre.Start != StartTown && s.Pre.Start != StartField {
		return fmt.Errorf("%s: pre.start %q", at, s.Pre.Start)
	}
	if s.Pre.Start == StartField && s.Pre.Area == 0 {
		return fmt.Errorf("%s: pre.start field needs pre.area", at)
	}
	if s.Faults != "" && s.Pre.Start != StartField {
		return fmt.Errorf("%s: faults need pre.start field (the fault proxy sits in front of an attached d2d)", at)
	}
	if s.Build != "lab" && s.Build != "sandbox" {
		return fmt.Errorf("%s: d2d %q", at, s.Build)
	}
	if s.Budget.VirtualMin <= 0 {
		return fmt.Errorf("%s: budget.virtual_min must be positive (every scenario has a timeout)", at)
	}
	if len(s.Matrix.Classes) == 0 || len(s.Matrix.Seeds) == 0 {
		return fmt.Errorf("%s: matrix needs classes and seeds", at)
	}
	for _, c := range s.Matrix.Classes {
		if _, err := ClassIndex(c); err != nil {
			return fmt.Errorf("%s: %w", at, err)
		}
	}
	if !s.Pending() && len(s.Assert) == 0 {
		return fmt.Errorf("%s: no assertions", at)
	}
	if err := s.validateOfficial(); err != nil {
		return err
	}
	for i, a := range s.Assert {
		if err := a.Validate(); err != nil {
			return fmt.Errorf("%s: assert %d: %w", at, i, err)
		}
	}
	for i, w := range s.Pre.Worn {
		if err := w.Validate(); err != nil {
			return fmt.Errorf("%s: worn %d: %w", at, i, err)
		}
	}
	if s.Pre.Vault != nil {
		if err := s.Pre.Vault.Validate(); err != nil {
			return fmt.Errorf("%s: %w", at, err)
		}
	}
	if s.Pre.Ether < 0 {
		return fmt.Errorf("%s: pre.ether %d", at, s.Pre.Ether)
	}
	switch s.Pre.HeroProfile {
	case HeroPlayed, HeroBanked:
	case "": // no default: a harness-wide default changed 207 setups in one commit without touching a scenario file
		return fmt.Errorf("%s: pre.hero_profile is missing (say %s or %s; tools/provingground/migrate_hero_profile.py)", at, HeroBanked, HeroPlayed)
	default:
		return fmt.Errorf("%s: pre.hero_profile %q (want %s or %s)", at, s.Pre.HeroProfile, HeroPlayed, HeroBanked)
	}
	if s.Pre.GateProfile != "" {
		if s.Pre.GearTier == "" {
			return fmt.Errorf("%s: pre.gate_profile needs pre.gear_tier (the gate state is the tier plus the declared profile fields)", at)
		}
		if !s.Pre.gateFieldsOnly() {
			return fmt.Errorf("%s: pre.gate_profile allows only level, gold, merc, quests, waypoints, belt, board, full_life and kit_extra besides the gear tier (any other write is CHEATED)", at)
		}
	}
	if s.Pre.HeroProfile == HeroPlayed && s.rawPoints() {
		return fmt.Errorf("%s: pre.hero_profile played with raw pre.stats of the level or the points (the stats declare the points; use banked or drop them)", at)
	}
	if err := s.validateFromSave(); err != nil {
		return err
	}
	if err := s.validateSaveEdit(); err != nil {
		return err
	}
	if err := s.validateHandSkills(); err != nil {
		return err
	}
	if s.Pre.Level < 0 || s.Pre.Level > 99 {
		return fmt.Errorf("%s: pre.level %d", at, s.Pre.Level)
	}
	return nil
}

// Pending reports a skeleton.
func (s Scenario) Pending() bool { return s.Status == "pending" }

func validID(id string) bool {
	if id == "" {
		return false
	}
	return strings.IndexFunc(id, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_')
	}) < 0
}

// StatSet is one raw stat write of Pre.Stats.
type StatSet struct {
	Stat  int `json:"stat"`
	Value int `json:"value"`
}

// ResistSet is Pre.Resists: points added to what the worn items give (the panel shows the sum, Normal has no penalty).
// Fire, Cold, Lightning and Poison go to ItemStatCost ids 39, 43, 41 and 45; the Max fields to 40, 44, 42 and 46 (the cap is 75 plus these, at most 95).
// A field left 0 is not written. Range -200..200 (the engine refuses more).
type ResistSet struct {
	Fire         int `json:"fire,omitempty"`
	Cold         int `json:"cold,omitempty"`
	Lightning    int `json:"lightning,omitempty"`
	Poison       int `json:"poison,omitempty"`
	MaxFire      int `json:"max_fire,omitempty"`
	MaxCold      int `json:"max_cold,omitempty"`
	MaxLightning int `json:"max_lightning,omitempty"`
	MaxPoison    int `json:"max_poison,omitempty"`
}

// ResistLimit is the largest absolute value of one resist write (the fork's d2s::Stats::kLabResLimit).
const ResistLimit = 200

// resistStat lists the writes of a ResistSet: the name for the ledger reason and the ItemStatCost id (V the fork's
// panel_stats kRes {39 fire, 43 cold, 41 lightning, 45 poison}; max ids are each one above, 40 44 42 46).
func (r ResistSet) writes() []struct {
	Name  string
	Stat  int
	Value int
} {
	all := []struct {
		Name  string
		Stat  int
		Value int
	}{{"fire", 39, r.Fire}, {"max fire", 40, r.MaxFire}, {"lightning", 41, r.Lightning}, {"max lightning", 42, r.MaxLightning},
		{"cold", 43, r.Cold}, {"max cold", 44, r.MaxCold}, {"poison", 45, r.Poison}, {"max poison", 46, r.MaxPoison}}
	var out []struct {
		Name  string
		Stat  int
		Value int
	}
	for _, w := range all {
		if w.Value != 0 {
			out = append(out, w)
		}
	}
	return out
}

// Hero profiles (the same words as internal/scenario/hero).
const (
	HeroPlayed = "played"
	HeroBanked = "banked"
)

// HeroProfile is the profile the runner prepares the hero with: the declared pre.hero_profile. There is no default:
// Validate refuses a scenario without one, so every setup change of this kind is a diff of scenario files.
func (s Scenario) HeroProfile() string { return s.Pre.HeroProfile }

// rawPoints reports a raw write of the level (12), the stat points (4) or the skill points (5) in pre.stats.
func (s Scenario) rawPoints() bool {
	for _, st := range s.Pre.Stats {
		if st.Stat == 4 || st.Stat == 5 || st.Stat == 12 {
			return true
		}
	}
	return false
}

// PointsScenario is true when every behaviour the scenario covers is about spending points.
func (s Scenario) PointsScenario() bool {
	for _, c := range s.Covers {
		if !strings.HasPrefix(c, "points.") && !strings.HasPrefix(c, "hook.points") {
			return false
		}
	}
	return len(s.Covers) > 0
}
