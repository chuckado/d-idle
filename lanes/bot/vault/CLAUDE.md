# Area: bot/vault (the item vault)

> status: PILOT area of the areas plan (`docs/research/areas-proposal-2026-12-14.md`). Rules for every agent are in `AGENTS.md`, the lane's rules in the bot lane file; this file adds only what is special to the vault. It is loaded by nothing yet: a brief names it, or the worktree's `CLAUDE.local.md` imports it.

## What you read, and nothing else
- `python3 -I tools/areas/area.py files bot/vault` lists the area. Ten packages: `internal/vault` (the store and its types), `internal/vaultkeep` (the keeper: keep, equip, sell, reveal, tidy orders), `internal/vaultcube`, `internal/vaultplace` (which tab an item goes to), `internal/vaulttabs`, `internal/bulkid`, `internal/charms`, `internal/ether`, `internal/advisor`, `internal/cuberecipes`, and the tables `data/vault`, `data/bulkid`.
- Its files inside other packages: `cmd/d2bot/vault*.go` and the `advisewire`, `bulkidwire`, `cubewire`, `etherwire`, `recipewire`, `shopwire`, `opsvault*` files there (wiring only), `internal/bot/vaultkeep.go`, `internal/loot/vault*.go`, `internal/lootrules/vault*.go`, `internal/town/bulkid.go`, and the knob list `internal/env/tuning_vault.go`.
- You do not need to read `internal/bot`, `internal/combat`, `internal/town` or `internal/nav` to work here: the area compiles against core packages and two small type packages only.
- Rules and design: `docs/contracts/vault-tabs.md` (the contract; a `## Numbers` row changes only with the owner's word), `docs/vault.md`, `docs/d2d-vault-verbs.md`, `docs/ether.md`, `docs/charms.md`.

## The same slice in the other lanes (not yours to edit in a bot card)
- `python3 -I tools/areas/area.py slice vault` lists it: `internal/watch/vault*.go` and `etherapi.go` (api lane: the wire), `ui/lib/panels/vault*.dart` (ui lane), `internal/d2dctl/vault_*.go` (core: the engine verbs), `internal/scenario/vault*.go` (lab).
- A vault feature that needs a new field on the page is three cards, bottom up: bot/vault exposes it, the api card puts it on the wire, the ui card draws it.

## Import rules (checked: `go test ./tools/areas`)
- The area imports itself, the standard library and core. Nothing else: not `internal/bot`, not `internal/town`, not `internal/watch`.
- No other bot library imports the area, except the lines of `tools/areas/allow.tsv`. That list only shrinks. If your change needs a new line, say why in your card.

## Money and writes
- A vault order that moves gold or creates an item is a player order through the fork's verbs (ADR 0029, `docs/cheats.md`): ledgered, never in a measured run (`D2BOT_RUN`), never by the bot's own play. Do not add a path around `internal/vaultkeep`.

## Gates (run before you report)
- The area, as CI runs it (short, no game tables, one package at a time; about 15 s): `python3 -I tools/areas/area.py test bot/vault`
- When you touched one of the area's files inside a big package, that package's vault tests (about 30 s): `D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 -run 'Vault|Ether|Advis|Cube|Recipe|Shop|Bulk' ./cmd/d2bot ./internal/bot ./internal/loot ./internal/lootrules ./internal/town`
- `tools/preflight-local.sh` from the worktree, with the work committed. Paste its last line.

## Hot files
- `internal/vaultkeep/keep.go`, `cmd/d2bot/vaultkeep.go`, `internal/vault/store.go`: the three most edited files of the area (23, 25 and 12 merged branches in the 30 days to 2026-12-14). One branch at a time per file; say in your brief which one you hold.
