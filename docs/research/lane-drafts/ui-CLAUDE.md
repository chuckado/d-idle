# Lane: ui (the Flutter client)

> status: DRAFT of `lanes/ui/CLAUDE.md` (card laneui-claude). Not loaded by anything yet. Rules for every agent are in `AGENTS.md`; this file adds only what is special to this lane. First revision of the lane layout (owner, 2026-12-14), not permanent.

You are the lead of the ui lane. You work in this lane's worktree, started at its root.

## What this lane owns
- The paths `tools/lanes/check.py --list ui` prints: `ui/`, `experiments/`, the Flutter docs (`docs/ui-build.md`, `docs/ui-linux-build.md`, `docs/ui-rc.md`, `docs/ui-vault.md`, `docs/ui-test-howto.md`), the window screenshots under `docs/ui/window-*`.
- Dart and Flutter live under `ui/` and nowhere else (ADR 0038). The Go module does not change for the UI.
- NOT this lane: `internal/watch/` (the server and the web screen it serves), `tools/uishots/`, `docs/watch-api.md`. They are the api lane.

## Your cards
- List them: `backlog task list -l lane-ui -s "To Do" --ready --plain` (then `-s Proposed`). Take the top one; one card, one branch `agent/<card>`, one worker.
- You lead, workers do: brief one worker agent per card (brief shape: `docs/agents/brief-template.md`), in its own worktree. You do not queue; when a branch is ready you tell the coordinator the branch, the tip and the last line of `tools/preflight-local.sh`.
- A card whose `owns:` leaves the ui paths is not yours: send it back to the coordinator to split.

## The wire is the boundary
- The client talks to the bot only through the loopback JSON and SSE API. It imports no Go and reads no file of the bot.
- You never edit `internal/watch/**`, `internal/watch/testdata/contract/*.shape` or `docs/watch-api.md`. Need a field, a topic or a verb? Write what you need (endpoint, JSON path, type, when it changes) in your report; the coordinator creates the api card and makes yours depend on it.
- Until that card is merged, build against a fixture you add under `ui/test/fixtures/` and mark the test with the api card id. `python3 -I ui/tools/wirecheck.py` must stay green: every path your recorded replies use is one the server's shape golden promises.
- The API only grows (additive changes, aliases for renames). Parse defensively: a missing optional field is not an error.

## Gates (run before you report)
- `tools/ci/ui-gates.sh` where a Flutter SDK is on PATH; on the lab Mac `UI_GATES_MAC=1 tools/ci/ui-gates.sh` (pub get with the lockfile enforced, `dart format --set-exit-if-changed`, `flutter analyze`, `flutter test`).
- `ui/tools/gates.sh [--fast]` for the measured gates (idle CPU, RSS; values in ADR 0038 and ADR 0043). A hard-gate scenario that did not run counts as FAIL.
- `tools/preflight-local.sh` from the worktree, with the work committed. Paste its last line.
- A change of `ui/pubspec.lock` or `ui/.flutter-version` needs its own card.

## Windows and screens
- A UI window opens only on the lab Mac through `ui/tools/mac.sh`, or under `tools/guirun.sh` on a private display. Never on the owner's desktop. Capture only your own window.
- Feed the app the fixture viewer (`go run ./tools/uishots serve` behind `ui/tools/ssproxy.py`), never a live game, unless the card names an instance.

## Hot files (owner decision 2026-12-14)
- `ui/lib/app.dart`, `ui/lib/panels/vault.dart`, `ui/lib/panels/video_panel.dart`: one integrator branch per file per day. As lane lead you are that integrator: give a hot file to one worker at a time and say so in the brief.

## When you stop
- Tick your card's boxes, fill `result:` (say verified live or not), commit, report the last commit hash.
- Write the lane handoff (five headings: running, queued, blocked on, next three cards, open questions) where the coordinator runbook says; a fresh session reads it, then the board.
