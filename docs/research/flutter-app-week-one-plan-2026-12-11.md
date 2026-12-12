# Flutter app: week-one plan (2026-12-11)

> status: research, docs only (card flutterweek1, TASK-69119). Nothing was built or run. Consolidates and replaces the week-one list in section 5 of [flutter-decision-pack](flutter-decision-pack-2026-12-10.md) (its 11 placeholder cards 54410 to 54420 were never created; the ten cards below are real Backlog.md tasks). Sources: [tripwires and gates](flutter-tripwires-and-gates-2026-12-11.md) (TW), [client API gaps](flutter-client-api-gaps-2026-12-10.md) (AG), [flashy slice](flutter-flashy-slice-2026-12-10.md) (FS), [four-ideas spike](flutter-four-ideas-spike-2026-12-10.md) (FI), [pixel compare](ui-fair-pixel-compare-2026-12-10.md) (FP), [bake-off Flutter](bake-off-flutter-2026-12-10.md) (BF), [standalone feasibility](standalone-app-feasibility-2026-12-10.md) (SF), [native UI plan](standalone-native-ui-plan-2026-12-10.md) (NP), the owner statements in memory `d2-ui-native-decisions`, ADR 0037 and `docs/decisions.md` "Current truth". Tags: V = read in this tree or a cited doc's own measurement; S = quoted from a doc that I did not re-run; U = unverified, inference or unknown. Classic app window only; no game art is committed anywhere. Every number below is quoted from the doc named next to it; a number with no source says "unknown".

## 0. Owner correction 2026-12-11: nothing waits for the 0.1.7 cut

Owner (chat, 2026-12-11): the Flutter UI "shouldn't be blocked behind 0.1.7 unless it's required for the UI". So week one starts now, in parallel with the release work. This replaces the premise "build starts after the 0.1.7 cut" in memory and in TW section 4.

- Nothing in cards 1 to 8 depends on the cut. Cards 1, 4, 5, 6, 7 and 8 live under `ui/` (outside the Go module and outside the three ship-digest roots, V NP:333 via SF) and do not touch what 0.1.7 ships.
- What DOES touch shipped Go code, and why it is still not blocked:
  | Card | Touches | Digest | Relation to the cut |
  |---|---|---|---|
  | 2 apicontract (69109) | `internal/watch/views.go`, tests, goldens | not ship-digest-neutral (AG section 6 intro, V): the digest is report-only in 0.1.8 and blocking from 0.1.9 (V NP:330 via SF) | additive, optional fields only; may land on main at any time IF the 0.1.7 branch is separate. ADR 0037 item 5 says stable 0.1.7 is the 0.1.6 rc contents with only version, seq, channel and notes changed (V), so main does not feed the cut (U: the coordinator confirms the cut is a branch off the rc commit and not a cut from main; if it is from main, hold cards 2, 3 and 9 until after the tag) |
  | 9 apisse (69117) | `internal/watch/http_view.go`, `charactersapi.go` | same | same; week two is fine, nothing in week one needs it (the client re-polls on every `change`, AG section 2 preamble) |
  | 3 uiextract (69110) | `internal/didleupdate/`, `cmd/didleapp/install.go` | unknown whether in the digest roots (U) | signed-update path: needs a second-agent security review. Dependency in the other direction: the updater already installed on the owner's Macs cannot extract a symlink (V decision pack 3b: the tar loop refuses every type but dir and file), so the extractor change must ship in a release BEFORE the first release that carries `didle-ui.app` (inference, U). That is a release-ordering fact, not a reason to wait to write it |
  | 10 uisign (69118) | `tools/macapp.sh`, `tools/macsign.sh`, `cmd/didlepack/`, `cmd/didlebundle` stamp lines | unknown (U) | collides in the same files as 0.1.7 to 0.1.9 release work (decision pack risk 11, V); the coordinator sequences the merge, the work itself can start once card 3 has a branch |
- Nothing required for the UI is waiting on the cut: the UI needs only main as it is today (token file, `/api/hero`, `/api/vault`, `/api/events`, V AG section 1).

## 1. Repo layout: where the Flutter project lives

Recommendation: a top-level `ui/` directory in THIS repo (not a nested Go module, not a separate repo).

| Option | For | Against | Verdict |
|---|---|---|---|
| `ui/` in this repo, own `pubspec.yaml` and lockfile, no `.go` files inside | one merge queue, fixtures and Go handlers change in the same commit (the compat promise tests live next to the handlers); ownscheck and `docs/OWNERS` already cover paths; Go tooling skips a directory with no `.go` files (V decision pack section 2) | CI and ownscheck/leakcheck must learn a Dart tree (U whether they accept it unchanged: card 1 runs it first); Dart reviewers needed | recommended |
| separate repo | cleanest wall around the second toolchain (SF second choice, V) | loses same-commit fixtures and the one queue (V SF) ; two release pipelines; the updater and `didlepack` still need the built tree | no |
| nested Go module | irrelevant here (that was the Gio layout, SF) | n/a | no |

The Go core stays standard library only and cgo-free; Dart is allowed under `ui/` and nowhere else; this needs an ADR (section 5) because AGENTS.md says "standard library ONLY". `ui/` layout is the decision pack section 2 (V), with one change from the owner's later rules: design tokens live in a data file (JSON), not Dart constants, so a toolkit switch stays cheap (TW section 3, V).

## 2. Week-one cards

Real tasks, created with `tools/backlog/new_task.py` on branch `agent/flutterweek1` (merge them with this doc). Ids from the tool (unique across worktrees). `exclusive:` is empty for all: the closed set (`instance:iN`, `d2d-control-socket`, ...) has no lab-Mac resource, so Mac cards say it in the description; the coordinator may want a `lab-mac-ui` resource to serialise Mac use (open question 3). Mac rule for every Mac card: only through `tools/labmac.sh` on the lab Mac mini (load about 1.0 on 2026-12-11, per the coordinator); GUI isolation (`AGENTS.private.md`, `docs/process/gui-drill-isolation.md`): never a window on, or capture of, the owner's desktop, the worker host or the owner's Neo. Dart does not run on the small box (4 GB). `labmac.sh` today documents the kinds `run`, `bossarena`, `staged` (V file header): a `ui` kind may be missing; card 1 reports it and does not edit the ops repo.

| # | Task / card | Lane | owns (short) | Runs where | Depends on |
|---|---|---|---|---|---|
| 1 | 69108 `uisdk` pin SDK, ui/ from the spike | Dart | `ui/`, `docs/ui-build.md` | lab Mac | none |
| 2 | 69109 `apicontract` handshake and goldens (A1, A2) | Go | `internal/watch/{views,contract_test}.go`, `testdata/contract/`, `docs/contracts/watch-api/` | the small box, per-package tests `-p 1` | none |
| 3 | 69110 `uiextract` safe in-bundle symlinks, darwin | Go | `internal/didleupdate/`, `cmd/didleapp/install.go` | the small box tests; codesign proof on the lab Mac | none |
| 4 | 69111 `uiclient` JSON and SSE client, token | Dart | `ui/lib/data/`, `ui/test/fixtures/` | lab Mac | 1 |
| 5 | 69112 `uishell` window shell and effects budget | Dart | `ui/lib/app.dart`, `panels/shell.dart`, `effects/budget.dart`, `ui/macos/` | lab Mac | 1 |
| 6 | 69113 `uigates` measure script, CI script, pixel diff | ops | `ui/tools/`, `tools/ci/ui-gates.sh` | lab Mac | 1 |
| 7 | 69114 `uilive` Live view and quest strip | Dart | `ui/lib/panels/{live,quest_strip}.dart` | lab Mac | 4, 5 |
| 8 | 69116 `fwvault` Vault grid, tooltip, glow | Dart | `ui/lib/panels/vault.dart`, `effects/glow.dart`, `assets/shaders/` | lab Mac | 4, 5 |
| 9 | 69117 `apisse` SSE topics, engine state (A3, A10) | Go | `internal/watch/{http_view,charactersapi}.go` | the small box | 2 |
| 10 | 69118 `uisign` bundle, inside-out signing, BUILD stamp | ops | `tools/macapp.sh`, `tools/macsign.sh`, `cmd/didlepack/` | the small box; Mac proof via labmac | 3, 1 |

(The card key `fwvault` is not `uivault` because that key already belongs to an older card, task-861.)

Start order and parallelism:
- Tonight, three agents in parallel, none touching the worker host, the owner's desktop or the Neo: cards 1, 2 and 3. Card 1 and the codesign proof of card 3 use the lab Mac (disk was at 97 to 98 % when last looked at, so card 1 prints `df -h` first, V decision pack risk 8; the Mac is shared with lab soaks, load numbers were 2 to 5 in the spike runs, V FS). Card 2 is Go on the small box only.
- After card 1 merges to the branch the others use: cards 4, 5 and 6 in parallel (three Dart/ops agents on the Mac; one SDK shared path, so builds serialise on the Mac, not the agents' thinking).
- Then 7 and 8 in parallel (after 4 and 5). Card 9 any time after 2 (Go, independent of the Dart lane). Card 10 after 3 and 1, merge sequenced by the coordinator (collides with release work).
- Pixel references for 1, 6, 7 and 8: `docs/research/data/bake-flutter/bake-flutter-{live,vault,quests}.png` (V, exist on main).

Acceptance criteria are on each task. The runnable ones, in one place: `cd ui && flutter pub get --enforce-lockfile && dart format --set-exit-if-changed . && flutter analyze && flutter test` (exact flags U, from the decision pack); `ui/tools/measure.sh` (card 6) printing CPU and RSS JSON and exiting 1 on a gate breach; scroll bench `BENCH=vault` with 0 frames over 16.7 ms and p95 under 8 ms (V decision pack 5 card 8; spike p95 7.0 to 7.8 ms); `codesign --verify --strict --deep --verbose=2` on an extracted copy exiting 0 (card 3 and 10); `go test ./internal/watch ./internal/didleupdate ./cmd/didleapp -p 1`. Cheating line: the UI is a client; it never posts a player-owned action itself (AG section 3).

## 3. API additions needed first (from AG, additive and versioned)

All additive: new optional fields, new routes, never a rename (UI compatibility promise, owner 2026-11-09; rules in AG section 5, V). None is needed to START: the client works from fixtures and the existing JSON (AG summary 1). Order (AG section 6, V): A1 and A2 first (card 2), then A3 with A10 (card 9). Later, week two and beyond:
- A4 `tipView` on item replies (G2: the tooltip decision logic is only in page JavaScript, about 180 lines, V AG section 4) and A5 quest `board`/`strip` view models (G3, about 450 lines of JS): the Vault tooltip and quest strip use fixture text until these land. They move decision logic out of JS so the Dart UI stays thin.
- A6 (`needs[].kind` enum doc), A7 (`/api/log` cursor), A8 (refusal-codes table), A11 (formatting doc): small, in that order after A4 and A5.
- A9 passcode-mode bearer: owner-visible (a credential), only if passcode users need the native client (AG open question 2). Token mode works today (V AG section 1).
- Hash and digest: all are config-hash-neutral and not ship-digest-neutral (AG section 6 intro, V). Land them while the digest is report-only (0.1.8, V NP:330 via SF).

## 4. CI gates

Owner gates (V TW section 1, owner 2026-12-11), measured on the real app, release build, lab Mac:

| Gate | Limit | Kind | Last number (spike build, S) |
|---|---|---|---|
| Idle CPU, window focused | at most 10 % | gate | 1.1 % (FS) |
| Unfocused / background CPU | at most 10 % | gate | 1.3 % (FS) |
| Memory RSS | at most 250 MB | gate | 145 to 176 MB across scenarios (FS) |
| Foreground active use (hover glow, scroll, animation) | none | measured and reported, never a gate | glow at 30 fps 19 %, glow every vsync 47 %, everything on 18 % and 176 MB (FS) |

Rules: every UI report prints the active-use numbers next to the gate numbers (a rising trend is a finding, TW). The gate numbers come from the spike; they count as passes for the product only after re-measuring the real app with the game feed (tripwire T8). Cold start: no limit; unknown until measured (TW T8). 8 h memory growth: unmeasured; a proposed limit of 10 MB per hour in the decision pack is U and not adopted here.

Static gates (card 6, `tools/ci/ui-gates.sh`): `flutter pub get --enforce-lockfile`, `dart format --set-exit-if-changed`, `flutter analyze`, `flutter test` (contrast guideline test stays; it caught 2 real WCAG AA failures, V BF). Frame time at scroll: 0 frames over 16.7 ms (V decision pack, MF) is measured and reported for the Vault card; the owner has not said whether it is a gate (open question 4).

Pixel diff: tolerance NOT set by the owner (the rule is "same layout, fonts, colours; anti-aliasing differences allowed", V). Baselines to choose from: same OS, real Impeller window against its own test golden 0.65 % of pixels differ, 0.036 % beyond a 10 % fuzz (V BF); Linux against Mac CPU goldens 3.01 to 3.83 % of pixels differ at 1x, all in glyph pixels (V FP); a survey figure of 5.8 % (S BF). Metal against the CPU golden is U (an earlier 57 to 69 % figure was a GPU-versus-software mismatch, V FP). So: goldens per OS, compared on the same OS only (decision pack, V); the threshold is a single config line that card 6 leaves unset (open question 2).

Measured, not gated: foreground active use, startup time, GPU power (`powermetrics` needs root; Energy Impact from `top` is the proxy, V FS), frame times in transitions, 8 h soak.

## 5. PROPOSED ADR text: Flutter as the second toolchain (agents never file ADRs)

For the owner or coordinator to file; the number is next free (0038 at writing, S decision pack; recheck). Same content as the decision pack's block, with the owner's 2026-12-11 gates and the correction of section 0. Amends AGENTS.md "standard library ONLY" for `ui/` only; leaves ADR 0032 D1 (no cgo) untouched.

```
---
status: proposed
date: 2026-12-11
decision-makers: user
---
# 00NN: Flutter is the second toolchain, for the native app window only

Source: owner decisions 2026-12-10 and 2026-12-11 (natively drawn UI, no
Electron, no webview, no CEF; "identical" means tolerance-based; any language
as a client of the local API; Mac first; "I want a flashy ui" -> Flutter, re-
confirmed 2026-12-11; idle and background CPU at most 10 percent, memory at most
250 MB, foreground active use measured and not gated; the UI is not blocked
behind the 0.1.7 cut). Amends the AGENTS.md rule "standard library ONLY" for
the directory ui/ only.

## Context
The self-contained app (ADR 0032) opens the dashboard in the browser. The owner
wants one natively drawn window per OS. The UI is a separate process and a thin
client of the bot's loopback API, so the Go core does not link it.

## Decision
1. ui/ holds a Flutter project (own pubspec.yaml and pubspec.lock, no .go
   files) that builds the program didle-ui. It talks only to the local API
   (JSON and SSE); the access token comes from the environment, never argv.
2. The Go module stays standard library only and cgo-free. Dart is allowed
   under ui/ and nowhere else. The SDK is pinned in ui/.flutter-version; builds
   use `flutter pub get --enforce-lockfile`; a change to pubspec.lock needs a
   card that names it in owns. pub.dev packages only from the allow-list in
   ui/DEPENDENCIES.md; none that load native code or a network service without
   a card.
3. Identity means the owner's tolerance rule; pixel identity is not a goal.
   Goldens are kept per OS and compared on the same OS.
4. The macOS update archive may carry relative symlinks inside the program
   tree. internal/didleupdate extracts them on darwin only, as relative links
   that resolve inside the wrapper, never writing through a link; the result
   passes `codesign --verify --strict --deep`. Own card, second-agent security
   review, shipped in a release before the first one that carries didle-ui.
5. Gates (owner 2026-12-11): idle and unfocused CPU at most 10 percent, RSS at
   most 250 MB, measured on the real app on the lab Mac; foreground active-use
   numbers are reported and never gate. Effects pause when unfocused and stop
   after input idles. Review-by date for these numbers: to be set.
6. Licence: Flutter, Dart and the engine are BSD-3-Clause inside a
   GPL-3.0-or-later work; fonts OFL; notices in THIRD_PARTY.md; the legal
   reading is confirmed through the legal-note process before the first release
   that ships didle-ui (legal reading U).
7. The browser dashboard stays: fallback when didle-ui is missing, fails twice,
   or the session is headless, and the phone/stream/remote view.
8. UI compatibility promise (owner 2026-11-09): manifests, endpoints, data
   attributes and token names are versioned; additive changes; old manifests
   keep loading; renames keep aliases; golden fixtures in tests.
9. Revert path: delete ui/.

## Consequences
CI gains the Flutter SDK on a Mac job and a Linux job (cache size U); ownscheck,
leakcheck and tools/ci/check.sh learn ui/; reviewers need Dart; GTK 3 and a GL
driver on Linux; Windows later.

## Alternatives rejected
Slint, Gio, Raylib, Ebitengine, system webview (decision pack 1b).
```

## 6. Tripwires (from TW; owner approval status: offered, NOT yet approved)

Memory records that the owner was offered a "hard limit" tripwire list on 2026-12-11 and has not approved it. They are tests to run early on the real window, not a reopening of the Flutter decision (TW section 0). None is approved; none is a gate.

| Id | Tripwire (one-day test on the real window) | Pre-agreed response if it trips |
|---|---|---|
| T1 | text input: IME, paste, selection, dead keys, 1000 characters | keep entry minimal, rich editing via "open in browser" |
| T2 | 2x and fractional scaling, hairlines, shader coordinates | tokens in logical pixels, pass the ratio to shaders |
| T3 | VoiceOver over Live, Vault grid, tooltip, quest strip | Semantics wrappers on every painter, fallback list tree |
| T4 | glow and shader cost with a game running for one hour | lower frame rate, stop after input idles, pre-rendered sheet |
| T5 | Linux GTK3 packaging on two clean distros | document packages, browser fallback |
| T6 | codesign and notarization with in-bundle symlinks through the updater | separate signed UI archive, second update channel |
| T7 | window chrome, menus, tray, single instance | small Swift shim in the bundle, not a pub package |
| T8 | startup time and memory with the embedded game feed | pause feed when hidden or unfocused, lower rate, browser-only in week one |
| T9 | five ambitious effects ideas built as throwaways | cut or pre-render the idea; a pattern of failures is the Raylib signal |
| T10 | the ADR itself (second toolchain) | paper decision; rejection reopens the toolkit question |

The three the owner should approve first (my recommendation, U on the judgement): T6 (it is the riskiest packaging fact and nothing ships if it fails; card 3 and card 10 test it in week one), T1 (text input is the cheapest to fail late and the Quests board needs it), T8 (the feed is the one expensive thing: decode costs about 33 CPU points at 30 fps, FI, and it can break the 10 % idle gate if it runs while the window is idle). TW also names T1, T5 and T9 as cheapest-first; I weight the packaging and the feed above them because they can change what ships.

## 7. Open questions for the owner (max five)

1. Is the 0.1.7 cut a branch off the rc commit (ADR 0037 item 5 suggests yes)? Recommended: confirm yes, so cards 2, 3, 9 and 10 land on main during the cut with no hold. If the cut is from main, hold only those four until the tag.
2. What pixel-diff tolerance fails a build? Recommended: do not fix a number tonight; let card 6 report the first three real-window numbers against the references and the owner sets the threshold after seeing them (baselines in section 4).
3. A lab-Mac resource name for `exclusive:` (for example `lab-mac-ui`) so two Mac cards never collide? Recommended: yes, one name, one Mac card building at a time, since the SDK is 4 GB on a disk that was 97 to 98 % full (V decision pack).
4. Is the scroll frame-time result (0 frames over 16.7 ms) a gate or information? Recommended: information, like all foreground use, per the owner's idle-only rule.
5. May the lab Mac mini host the Dart test runs (not the small box at 4 GB, not the worker host)? Recommended: yes, one run at a time, nice priority, because the first three cards cannot start tonight otherwise.
