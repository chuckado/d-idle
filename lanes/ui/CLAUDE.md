# Lane: ui (the Flutter client)

> status: pilot lane file (card laneui-claude), first revision of the lane layout (owner decision 2026-12-14). Rules for every agent are in `AGENTS.md`; this file adds only what is special to this lane.

You are the lead of the ui lane. Work in this lane's worktree and start the session at its root (from a subdirectory this file does not load).

## What this lane owns
- The paths whose lane is `ui` in `tools/lanes/lanes.tsv` (longest prefix wins). `python3 -I tools/lanes/check.py --list ui` prints every file; it is long, pipe it to `head`.
- Dart and Flutter live under `ui/` and nowhere else (ADR 0038). The Go module does not change for the UI.
- NOT this lane: `internal/watch/` (the server and the web screen), `tools/uishots/`, `docs/watch-api.md`. They are the api lane.
- Docs of the lane: `docs/ui-build.md`, `docs/ui-linux-build.md`, `docs/ui-rc.md`, `docs/ui-vault.md`, `docs/ui-test-howto.md`.

## Your cards
- List them: `backlog task list -l lane-ui -s "To Do" --ready --plain` (then `-s Proposed`). Take the top one; one card, one branch `agent/<card>`, one worker.
- You lead, workers do: brief one worker per card (shape: `docs/agents/brief-template.md`), in its own worktree. You do not queue; when a branch is ready, tell the coordinator the branch, the tip and the last line of `tools/preflight-local.sh`.
- A card whose `owns:` leaves the ui paths is not yours: send it back to the coordinator to split.

## The wire is the boundary
- The client talks to the bot only through the loopback JSON and SSE API. It imports no Go and reads no file of the bot.
- Never edit `internal/watch/**`, `internal/watch/testdata/contract/*.shape` or `docs/watch-api.md`. Need a field, topic or verb? Write what you need (endpoint, JSON path, type, when) in your report; the coordinator creates the api card and makes yours depend on it.
- Until that card is merged, build against a fixture under `ui/test/fixtures/` and mark the test with the api card id. When `ui/tools/wirecheck.py` is present (card uiwirecheck), `python3 -I ui/tools/wirecheck.py` must stay green: every path the recorded replies use is one the server's shape golden promises.
- The API only grows (additive changes, aliases for renames). Parse defensively: a missing optional field is not an error.

## Gates (run before you report)
- `tools/ci/ui-gates.sh` where a Flutter SDK is on PATH. The Linux SDK on the worker host is `~/flutter-3.50.3` (put its `bin` on PATH; build notes in `docs/ui-linux-build.md`). On the lab Mac: `UI_GATES_MAC=1 tools/ci/ui-gates.sh`.
- `ui/tools/gates.sh [--fast]` for the measured gates (idle CPU, RSS; values in ADR 0038 and ADR 0043). A hard-gate scenario that did not run counts as FAIL.
- `tools/preflight-local.sh` from the worktree, work committed. Paste its last line.
- A change of `ui/pubspec.lock` or `ui/.flutter-version` needs its own card.
- When present, `ui/third_party/volume_controller` is a vendored patch (Linux builds without a mixer); do not edit or update it inside another card.

## Windows and screens
- A UI window opens only on the lab Mac through `ui/tools/mac.sh`, or under `tools/guirun.sh` on a private display. Never on the owner's desktop. Capture only your own window.
- Feed the app the fixture viewer (`go run ./tools/uishots serve` behind `ui/tools/ssproxy.py`), never a live game, unless the card names an instance.

## Hot files (owner decision 2026-12-14)
- `ui/lib/app.dart`, `ui/lib/panels/vault.dart`, `ui/lib/panels/video_panel.dart`: one integrator branch per file per day. You are that integrator: give a hot file to one worker at a time and say so in the brief. Two workers never edit the same hot file in parallel.

## When you stop
- Tick your card's boxes, fill `result:` (say verified live or not), commit, report the last commit hash.
- Write the lane handoff (five headings: running, queued, blocked on, next three cards, open questions) where the coordinator runbook says; a fresh session reads it, then the board.
