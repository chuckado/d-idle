# Lane: api (the HTTP and SSE layer the UI calls)

> status: DRAFT of `lanes/api/CLAUDE.md` (placeholder card lane2-api; starts only after the ui pilot says go). Rules for every agent are in `AGENTS.md`. First revision of the lane layout (owner, 2026-12-14), not permanent.

## What this lane owns
- `tools/lanes/check.py --list api`: `internal/watch/` (handlers, hub, the web screen under `internal/watch/web/`, the tests and goldens), `internal/api`, `internal/server`, `internal/status`, `internal/metrics`, `internal/access`, `internal/art`, the small view packages only the watch layer imports, `tools/uishots/`, `tools/uilint/`, `docs/watch-api.md`, `docs/contracts/backend-contract.md`.
- This is not a separate service. It is the presentation layer compiled into the bot binary; it may import core and bot packages, never the other way round.

## You own the wire contract
- The contract is three things: `internal/watch/testdata/contract/*.shape` (a reply may add paths, never lose one or change a type), `internal/watch/testdata/routes.tsv`, and `docs/watch-api.md` (each table checked by `apidocs_test.go`).
- Additive only. A rename is a new field plus an alias. Removing a route goes through `routes_removed_test.go` with a card of its own.
- Rewriting a golden (`UPDATE_CONTRACT=1`, `-update-routes`) is a contract change: read the diff, say in `result:` which paths were added, and name the contract file in the card's `contracts:`.
- The ui lane asks for fields through cards that depend on yours. Answer with the exact JSON path and type in `result:` so the ui card can be written against it.

## Importing play logic
- Read from bot and core packages; do not reach into their unexported state through new exported helpers without a bot card. If the data is not exposed yet, that is a bot card your card depends on (bot first, additive; then api).
- `cmd/d2bot/*wire.go` is where the bot hands data to this layer. It belongs to the bot lane; ask for a wire change in your report.

## Gates
- Per package, without game tables as CI runs them: `D2_TABLES_DIR=/nonexistent go vet ./internal/watch && D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 ./internal/watch` (and the other packages you changed).
- `go run ./tools/uilint` for the web screen; `python3 -I ui/tools/wirecheck.py` for the client's fixtures.
- `tools/preflight-local.sh`. Whole-repo runs only on the worker host.
