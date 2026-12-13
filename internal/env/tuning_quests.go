package env

// QuestsTuning holds the quest board switch (docs/questboard.md, design docs/design/quest-board-2026-11-16.md).
type QuestsTuning struct {
	// StepExec 1: the generic step executor (internal/questspec/exec.go) runs the quest steps that carry an exec row in data/questspec (Cain scroll and reading, Horadric Staff transmute, the orifice); 0 (default): the old handlers.
	StepExec int

	Board int // 1 (default): the quest board drives quests (player taps Start and Hand in); 0: the old floor planner drives them (measured runs)

	// Opt-in auto-start (slice S8); nothing here acts while Board is 0 or while no quest is marked auto.
	AutoDelaySec int // countdown before an auto-start, in seconds; 0 starts at once
	AwayMin      int // minutes without a watch client before the player counts as away
	AutoHoldMin  int // minutes after the player paused or reset when nothing starts by itself
	AutoGapMin   int // minutes between two auto-started chunks
	AutoDayCap   int // auto-started chunks per 24 hours
	// AutoAll 1: every quest the data allows to auto-start counts as opted in and the board hands in its own chunks even
	// while a page is open; 0 (default): only the quests the player marked, handed in only while the player is away.
	AutoAll int

	// The park release (internal/questboard/release.go, card parkrelease): a parked chunk stops holding the board after
	// ParkReleaseMin minutes (0: it holds the board until the player acts) and the board retries it at most
	// ParkReleaseRetries times on a doubling wait, then after the hero changed (a level, the gear, the gold).
	ParkReleaseMin     int
	ParkReleaseRetries int

	// The spend cap (internal/questboard/spendcap.go, card bosscap): after SpendCapFails failed or died slices on one optional
	// quest (data kind "optional"), the bot stops the boss purse and the merc revive spend while that quest is live and the board
	// stops retrying it by itself; the cap lifts after SpendCapLevels levels or the player's Try again. 0 turns the cap off.
	SpendCapFails  int
	SpendCapLevels int

	// LegacyWall: levels under a quest's legacy level floor at which a chunk judged by that floor alone reads too hard and is not
	// offered; 0 = warn only (ADR 0011, "warn, never wall"). Default 2: a hero more than two levels under the floor waits.
	LegacyWall int

	// GateOverWall 1 (default): an act boss quest whose act gate row is met (the merc-less level without a living merc) reads
	// risky instead of too hard when the margin model walls it, so a missing or dead merc never blocks the boss by itself.
	GateOverWall int

	// AndarielGateLevel overrides the character level of the Andariel act gate row (plandata actgates.json, 18 for the Paladin and
	// the Sorceress) with and without a living merc; 0 = the data row. Potions, body armour and resist of the row stay.
	AndarielGateLevel int

	// TalkVerb 1 (default): the NPC quest talk (hand-in, reward, Charsi's imbue, Larzuk's sockets) goes through the fork's
	// quest verbs when the connected d2d lists input.quest-talk, with the click dialogue as the fallback; 0: clicks only.
	TalkVerb int

	// StaffNeedsRadament 1 (default): the Horadric Staff quest is locked until Radament is done (the data row `requires` of
	// data/questboard/act2.json); 0 drops that one cross term, so the Cube, shaft and amulet chunks can run while Radament waits.
	StaffNeedsRadament int
}

func DefaultQuestsTuning() QuestsTuning {
	return QuestsTuning{Board: 1, AutoDelaySec: 20, AwayMin: 10, AutoHoldMin: 15, AutoGapMin: 30, AutoDayCap: 6, ParkReleaseMin: 10, ParkReleaseRetries: 3, SpendCapFails: 12, SpendCapLevels: 2, LegacyWall: 2, GateOverWall: 1, AndarielGateLevel: 11, TalkVerb: 1, StaffNeedsRadament: 1}
}

func questsKnobs() []Knob {
	return []Knob{
		{Key: "quests.board", Label: "Quest board drives quests", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1 (default since the Journey was retired, docs/questboard.md S9): a quest runs only after the player accepts its current chunk (Start); the bot does that chunk, walks to the NPC and stops, and the player taps Hand in. Nothing else starts quests: between chunks the hero acts on the player's mode (Train levels toward the next quest, Idle parks in town, Farm farms loot and gold). Quests the bot cannot do yet show 'not supported yet' and the hero trains instead. 0: the old floor planner plays the quests as before (used by measured runs and gates, no Journey); a hero on 0 has no Start button."},
		{Key: "quests.stepExec", Label: "Generic step executor", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "[dark-launch] 1: quest steps that carry an exec row in data/questspec run on the generic step executor of internal/questspec (approach, act, wait for the declared fact read from the game, bounded retries with backoff, a typed outcome): the Cain scroll (take_scroll), Akara reading it (read_scroll), the Horadric Staff transmute and placing the Staff in the orifice; 0 (default): the old handlers. Card stepexec1, ledger row in data/darklaunch.json."},
		{Key: "quests.autoDelaySec", Label: "Auto-start countdown", Unit: "s", Default: 20, Min: 0, Max: 300, NoHandicap: true,
			Desc: "Seconds an opted-in quest counts down (shown on the page, with Cancel) before it starts by itself; 0 starts at once. Only a SAFE offer ever auto-starts."},
		{Key: "quests.awayMin", Label: "Away after", Unit: "min", Default: 10, Min: 1, Max: 240, NoHandicap: true,
			Desc: "Minutes without any watch client asking for the board before the player counts as away: then a chunk the board started by itself is also handed in by the board. A present player taps Hand in."},
		{Key: "quests.autoHoldMin", Label: "No auto-start after pause or reset", Unit: "min", Default: 15, Min: 0, Max: 240, NoHandicap: true,
			Desc: "No quest starts by itself this many minutes after the player paused or reset the bot."},
		{Key: "quests.autoGapMin", Label: "Minutes between auto-starts", Unit: "min", Default: 30, Min: 0, Max: 600, NoHandicap: true,
			Desc: "At least this long between two auto-started chunks (a bug can then not chain starts)."},
		{Key: "quests.autoDayCap", Label: "Auto-starts per day", Unit: "count", Default: 6, Min: 0, Max: 100, NoHandicap: true,
			Desc: "At most this many auto-started chunks in 24 hours; 0 turns auto-start off."},
		{Key: "quests.autoAll", Label: "Every quest starts by itself", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "[dark-launch] 1 (the d.idle app preset): every quest whose data allows auto-start counts as opted in without a tap (the safe-offer, calm, countdown, gap and day-cap rules above still apply, and the player's Cancel, pause and Idle mode still stop it), and the board hands in a chunk it started itself even while a page is open, so an unattended hero runs the Act 1 chain. The page still lists, reorders and skips quests. 0 (default, lab and measured runs): only quests the player marked auto start by themselves, and the board hands in only while the player is away. Card appprog."},
		{Key: "quests.parkReleaseMin", Label: "Release a parked quest after", Unit: "min", Default: 10, Min: 0, Max: 240, NoHandicap: true,
			Desc: "Minutes a parked chunk (the bot gave up on it) holds the board before the board lets go of it and the other ready quests can start under their own readiness and gates; the released chunk is tried again later by itself (see quests.parkReleaseRetries). Owner decision 2026-12-06: a Tools of the Trade park held Andariel, the Cain scroll and the Countess for 1.7 h. A player-paused bot releases and retries nothing; the player's Stop is never undone by the board. 0: a park holds the board until the player taps Try again or Stop."},
		{Key: "quests.parkReleaseRetries", Label: "Retries of a released quest", Unit: "count", Default: 3, Min: 0, Max: 20, NoHandicap: true,
			Desc: "Times the board starts a released chunk again by itself, the wait doubling each time (quests.parkReleaseMin, then twice that, ...), and only while no other quest wants the board; after that it waits for the hero to gain a level, change the worn gear or the gold by a fifth."},
		{Key: "quests.spendCapFails", Label: "Failed tries before the gold cap", Unit: "count", Default: 12, Min: 0, Max: 100, NoHandicap: true,
			Desc: "Failed or died slices on one OPTIONAL quest (data/questboard kind optional: Tools of the Trade, the Countess, ...) after which the bot gives up spending gold on it: no boss purse withdrawal and no automatic merc revive while that quest is live, and the board no longer starts it by itself. The quest row says it gave up and Try again clears the cap. The count survives a park, a release and a Stop. Evidence: docs/research/earned-hero-broke-2026-12-10.md (51 Smith attempts, 22 revives, 19k gold). 0: no cap."},
		{Key: "quests.spendCapLevels", Label: "Levels that lift the gold cap", Unit: "levels", Default: 2, Min: 1, Max: 20, NoHandicap: true,
			Desc: "The gold cap of quests.spendCapFails lifts by itself when the hero is this many levels above the level it gave up at, and the quest gets a fresh count."},
		{Key: "quests.legacyWall", Label: "Level wall for floor-only quests", Unit: "levels", Default: 2, Min: 0, Max: 10, NoHandicap: true,
			Desc: "A chunk judged only by the old level guide (no boss margin) reads too hard, and is not startable, when the hero is more than this many levels under its floor: the board said risky for a clvl 4 Paladin and the Cain scroll walk through the Underground Passage killed it (Questy bed 2026-11-25, floor 9). 0: warn only, as ADR 0011 had it (the owner's Start anyway still starts it)."},
		{Key: "quests.gateOverWall", Label: "Act gate over the margin wall", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1 (default): an act boss quest whose act gate row (internal/plandata/actgates.json: level, potions, body armour, resist; the merc-less level while no merc lives) is met reads risky, not too hard, when the survival margin walls it, so the player's Start (and a scenario tap) can start it; the margin stays as a 'hard fight' reason. A missing or dead merc lowers the odds but never blocks the boss by itself (owner direction 2026-12-06, Kolbot and SoloLeveling practice, card mercchores). Auto-start still takes safe words only. 0: the margin wall stands."},
		{Key: "quests.andarielGateLevel", Label: "Andariel act gate level", Unit: "levels", Default: 11, Min: 0, Max: 25, NoHandicap: true,
			Desc: "Overrides the character level the Andariel act gate row wants before the board's Start (and a scenario tap) reads the boss as ready, with or without a living merc; default 11 since 2026-12-11 (card deathrules, owner decision: death is inevitable, a failed Andariel is a retry, R4 of docs/research/death-is-inevitable-act1-2026-12-11.md); 0 = the data row (internal/plandata/actgates.json: 18 for the Paladin and the Sorceress). Potions, body armour, resist and the boss kit gate stay as they are. 11 is the SoloPlay line (docs/research/andy11-arm-2026-12-09.md); the class floor boss.andarielMinLevel (11) is a separate knob."},
		{Key: "quests.talkVerb", Label: "Quest talk by verb", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1 (default): the NPC quest talk (the hand-in, a reward, Charsi's imbue, Larzuk's sockets) uses the d2d quest verbs (quest talk, hear, close, service) when the connected d2d lists input.quest-talk: no pointer, the same client messages. A verb that fails for any reason but a game rule (an older build, a joined game, a talk that never opened) falls back to the click dialogue; a rule refusal (no such topic, the service does not take the item) fails the step with its reason. Owner decision 2026-12-07 (docs/design/quest-verbs-and-ui-text-2026-12-07.md). 0: the click dialogue only. The game.exe backend has no verbs and always clicks."},
		{Key: "quests.staffNeedsRadament", Label: "Horadric Staff waits for Radament", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1 (default): the Horadric Staff quest (Cube, shaft, assemble) is locked until Radament is done, as data/questboard/act2.json has it (S: docs/goals/execution.md s3, the scroll gates the quest). 0: that one cross term is dropped, so the Act 2 order does not stall on Radament; SoloLeveling and SoloPlay both run the order cube, Radament, amulet, Summoner, tombs, tunnels, staff, Duriel with no such lock (S, docs/research/gates-synthesis-2026-12-08.md A38). Used by the paired row level.fresh-act2-nostaffx only."},
	}
}
