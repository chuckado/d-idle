// Package apppreset holds the settings the packaged app starts a hero with, as plain data with no imports, so that the
// bundle launcher (cmd/didlebundle), the bot (cmd/d2bot) and the effective-config tool (internal/effcfg) read ONE copy
// (docs/process/effective-config.md). Changing a value here changes the product; release/features.json says which
// values the release notes depend on.
package apppreset

// D2DArgs are the flags the bundle starts d2d with (docs/standalone-bundle.md, Engine flags).
//
// User decision 2026-12-08 (reverses 2026-12-01 "never --vault-pay"): the vault verbs and the player-paid vault cost are on
// by default. --lab-verbs, --lockstep (added only for the lab clock), --no-save and --respec-verb are never shipped.
const D2DArgs = "--item-verbs --vault-verbs --vault-pay --read-combat"

// Toggles is the --toggle value of the app's d2d (cmd/didlebundle/plan.go).
const Toggles = "autoloot=off,autoparty=off"

// Knob keys d2bot lays under every measured or drill run (D2BOT_RUN or D2BOT_GEAR=bot, cmd/d2bot/gearpolicy.go).
const (
	GearDecisionsKey   = "resource.gearDecisions"
	PointsDecisionsKey = "resource.pointsDecisions"
)

// PlayerTuning: see cmd/d2bot/ladder.go (playerTuning). Applies with the ladder on (the app and `d2bot play`).
var PlayerTuning = map[string]float64{
	"resource.recoveryEndOnKit":  1,  // recovery ends when the kit is affordable, not at the 900 gold gear target
	"resource.recoveryStallMin":  10, // a recovery with under 50 gold gained after 10 minutes is a stall (default 20 / 100)
	"resource.recoveryStallGold": 50,
	"resource.povertySellMin":    8, // a poor hero walks to town to sell only with 8 junk items (default 4 on foot)
}

var DIdleTuning = map[string]float64{
	"items.ladderRunewords": 1,
	"loot.vaultRevealGold":  1,
	"loot.vaultEquip":       1,
	"loot.vaultSellPrompt":  1,
	"items.advisor":         1,
	// The Plan page respec (user decision 2026-12-08): on with the free Akara token. The paid half stays closed with an
	// honest reason until the pinned fork lists hero.respecgold in `caps` (goldRespecReady, switchwire.go).
	"respec.planSwitch": 1,
	// Points come from the plan table or the class default plan, always (ADR 0036 item 1; Auto-spend is the player's switch).
	// Gear decisions, the gear score and quest auto-start are NOT here: they are earned unlocks (data/unlocks/automations.json,
	// internal/automation), laid per hero when unlocked. Lab and Proving Ground runs keep them on as the player stand-in.
	"resource.pointsDecisions": 1,
	// The mercenary is the player's until the Andariel kill (owner 2026-12-10, card mercplayer): the bot neither claims, hires
	// nor revives by itself. The earned automation auto_merc lays 1 (automationPost knows this key is a preset default).
	"merc.auto": 0,
}
