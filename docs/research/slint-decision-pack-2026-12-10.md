# Slint decision pack: everything ready for the owner's yes (2026-12-10)

> status: decision pack, docs only (card slintpack, TASK-53500). The owner leans to Slint; Flutter is the alternative; nothing is decided. Everything below is PROPOSED TEXT: agents never write `docs/adr/*` (AGENTS.md "Agent skills and guard rule"), so the ADR, the AGENTS.md exception and the licence wording are for the owner or a grill session to adopt. Tags: V = read in this tree or on the named branch (file:line), S = secondary, U = unverified, an estimate or from memory. No code, no game, no Mac touched. No number below is new: each is quoted from the doc named next to it.
>
> Sources, short names: NS = [native-ui-next-steps](native-ui-next-steps-2026-12-10.md) (agent/uinext, #2824, merged; V); SL = [slint-licence-retina](slint-licence-retina-2026-12-10.md); FP = [ui-fair-pixel-compare](ui-fair-pixel-compare-2026-12-10.md); MB = [native-ui-mac-bundle](native-ui-mac-bundle-2026-12-10.md); PL = [standalone-native-ui-plan](standalone-native-ui-plan-2026-12-10.md); BC = [bake-off-comparison](bake-off-comparison-2026-12-10.md); BS/BG/BF = the three bake-off entries; MS = [ui-mac-window-slint](ui-mac-window-slint-2026-12-10.md); **RR = `ui-mac-window-rerun-2026-12-10.md` (agent/macrerun, #2843): NOT on `origin/main` at the time of writing, read from the branch with `git show agent/macrerun:docs/research/ui-mac-window-rerun-2026-12-10.md` (V). Cite RR only after it merges; if its name changes, fix the links here.**

## 0. The decision in one paragraph

Slint, software renderer on every OS, as a separate Rust program `didle-ui` in a top-level `ui/` crate, a client of the loopback JSON/SSE API only, shipped inside the existing bundle and signed by the existing script. What it buys (V): the only candidate whose pixels are identical across OSes with an exact rule (Live 0 px, Quests 0 px, Vault 20 px of delta 1 at 1x; 1 px of delta 1 at 2x offscreen, FP table lines 75-80, MS "Pixel difference"), a real Mac window equal to its headless render (MS), one plain Mach-O with no symlinks so the update extractor needs no change (MB section 2 table, "Extractor limit"). What it costs: a second toolchain (Rust) and an ADR for it, a GPLv3-only combination in the UI binary (section 4), no GPU renderer if identity is to hold, and a real-window memory figure above the pack's own gate (section 6 risk 2).

## 1. PROPOSED ADR text (for the coordinator to number and the owner to adopt)

Next free ADR number on `origin/main` today is 0038 (V: `docs/adr/` ends at 0037, `0037-release-gates-and-night-window.md`); other open branches may take it first, so the coordinator assigns. Style follows 0037: front matter `status`, `date`, `decision-makers`, then `Source:` line, `## Context`, `## Decision`, `## Consequences` (V: `docs/adr/0037-release-gates-and-night-window.md:1-12`). Amends ADR 0032 D1 "no cgo" only for the Go option, which this ADR does not take (V: `docs/adr/0032-standalone-app.md:14`); amends AGENTS.md "Where you work" (V: AGENTS.md says "Go 1.27.3. Module `d2lod-bot`, standard library ONLY").

```
---
status: proposed
date: 2026-12-10
decision-makers: user
---
# 00NN: The native app window is a separate Rust program built with Slint

Source: owner decisions of 2026-12-10 (natively drawn UI, tolerance-based
"identical", any language as a client of the local API, Mac first) and the
bake-off of the same day (docs/research/bake-off-comparison-2026-12-10.md).
Amends the AGENTS.md rule "standard library ONLY" for the directory ui/ only.

## Context
The self-contained app (ADR 0032) opens the dashboard in the browser. The
owner wants one natively drawn window on every OS: no Electron, no CEF, no
webview (decision 2026-12-10). Three toolkits were built against the same
fixtures: Flutter, Slint and Gio. Slint was the only one whose software
renderer gives the same pixels on Linux and macOS under an exact rule
(Live 0 differing pixels, Quest board 0, Vault 20 pixels of delta 1;
docs/research/ui-fair-pixel-compare-2026-12-10.md), lowest memory and the
fastest measured full repaint on the Mac (docs/research/bake-off-comparison-
2026-12-10.md). The UI is a separate process and a client of the bot's
loopback API, so the Go core does not link it.

## Decision
1. A crate in ui/ (own Cargo.toml and Cargo.lock, outside the root Go module
   and outside the roots of the ship digest) builds the program didle-ui.
   It imports no Go package and talks only to the local API (JSON and SSE)
   with the access token, which it receives in its environment.
2. The Go core stays standard library only, cgo-free and Go-only. Rust is
   allowed under ui/ and nowhere else. The toolchain is pinned by
   ui/rust-toolchain.toml; builds use --locked; the dependency set is the
   locked graph reviewed once at adoption, and a change to Cargo.lock needs a
   card that names ui/Cargo.lock in owns.
3. The renderer is Slint's software renderer on every OS. Switching a
   platform to a GPU renderer (FemtoVG, Skia) is a new ADR, because it gives
   up the cross-OS identity this decision is made for.
4. Licence: the UI binary uses Slint under its GPL-3.0-only option; d.idle's
   own files stay GPL-3.0-or-later; the UI binary as conveyed is combined
   under GPL-3.0 only. A legal reading is confirmed through the legal-note
   process before the first release that ships didle-ui.
5. The browser dashboard stays: it is the fallback when didle-ui is missing,
   fails twice in a row, or the session is headless, and it is the
   accessibility fallback until the native window is shown to work with a
   screen reader.
6. UI compatibility promise: the panel manifest, layout manifest
   (watch.layout/N), endpoints, data attributes and token names are versioned
   contracts; changes are additive, old manifests keep loading, renames keep
   aliases, golden fixtures in tests (owner promise 2026-11-09).

## Consequences
- CI gains a Rust toolchain on the Mac runner (and on the Linux worker for
  golden tests). tools/ci/check.sh, ownscheck and leakcheck learn ui/.
- reviewers need Rust; gofmt and go vet do not cover ui/ (cargo fmt, clippy).
- THIRD_PARTY.md and licenses/ gain Slint and font (OFL) notices.
- The Go-side bundle work (didle ui command, tray row, BUILD stamp fix,
  orphan sweep, server cards for SSE data and the answer credential) is
  toolkit-independent and lands whichever way the toolkit decision goes.
- Revert: delete ui/; the helper falls back to the browser.

## Alternatives rejected
Flutter, Gio, Ebitengine, system webview: see the pack, section 1b.
```

### 1b. Alternatives rejected, with the measured numbers (not part of the ADR block above unless the owner wants them)

| Alternative | Why not | Numbers and where |
|---|---|---|
| **Flutter** (Dart, Impeller) | Real window against a CPU golden differs in 57 to 69 % of pixels (14 % over 2 levels): the GPU path draws edges and glyphs differently, so an exact rule can never hold (V RR "Window vs offscreen"). Even CPU against CPU across OSes is 3.0 to 3.8 % at 1x (glyph edges; text crops 5 to 12 %) (V FP:75-100). Symlinked frameworks make the update extractor change (a signed-update security path) and nested inside-out signing (V NS section 3 table; MB section 2 "Flutter"). | Slower to the first window by about a week and a half with two agents: 17 agent-days against 13 (U, NS section 1 intro, quoting MB's estimate). RSS 120 to 151 MB in a presented window (V RR table), 326 MB on a software GPU in the bake-off (V BC risk row). 23 MB Linux bundle, 2.6 GB SDK (V BC). The one place Flutter wins: VoiceOver and semantics are the best tested of the three (S NS section 4 item 4). |
| **Gio** (Go, cgo) | No desktop screen reader (V BG, MB:67 via NS section 4 item 4), no software renderer, pre-1.0 with breaking minor versions and one author for about 73 % of commits (V PL:28, 64). Linux against Mac Metal 3.41 % of pixels differ, max 13 (V PL:51); about 40 % differ at all in BC's rule (V BC:100). Needs an ADR too: cgo is forbidden in the root module and Gio needs it on macOS and Linux (V NS section 2c; PL:244-246). | Small and Go: 7.9 MB macOS arm64 (V BG via NS section 3 table); builds in the same language. If the owner values one language over identity, Gio is the runner-up. |
| **Ebitengine / system webview (W)** | Ebitengine has no CPU renderer and a game-oriented text stack (V PL:66); the system-webview option fails the owner's "no webview for the app window" decision (V NS preamble, memory `d2-ui-native-decisions`). | n/a |

## 2. Repo layout proposal

```
ui/                         separate top-level directory, NOT part of the Go module d2lod-bot
  Cargo.toml                package didle-ui; features: window (winit), accessibility (AccessKit)
  Cargo.lock                COMMITTED (a binary crate; --locked in CI). Not vendored (see below)
  rust-toolchain.toml       pinned stable
  build.rs                  slint-build over ui/slint/*.slint
  slint/                    .slint files, one file per panel (new feature = new panel file)
  fonts/                    Fira Sans, Fira Figures, Cinzel + OFL texts (embedded in the binary)
  src/api.rs                std-only HTTP + SSE client, token from env DIDLE_UI_TOKEN, addr from DIDLE_UI_ADDR
  src/main.rs, window.rs    window mode; --view <name> headless render for goldens
  tests/golden/<os>/*.png   goldens, per OS (compare on the same OS, MB:82 via NS section 4 item 3)
  README.md                 build, run, golden update commands
```

- Why top-level `ui/` outside the module (V NS section 2a: "a nested crate `ui/` ... outside the root Go module and outside the roots of the ship digest"; V PL:333 and `docs/process/ship-digest.md` say the nested crate is outside the three digest roots). Go tooling ignores directories that hold no `.go` files and a `go.mod`-less directory inside the module is still part of the module, so `ui/` has no Go files at all; U that `go vet ./...` and `tools/ci/check.sh` need no exclusion, check on the first PR.
- Cargo.lock: commit it, do not vendor sources. The bake-off lockfile held 492 crates (V SL:32); vendoring would add a very large tree to the repo (U size, not measured) and the repo has a size guard (V FP "Pictures": pictures were palette-reduced "to stay under the repo size guard"). Reproducibility comes from `--locked` plus crates.io checksums in the lock file (U that crates.io is reachable from the Mac runner; cargo cache in CI covers it). If the owner wants offline builds, `cargo vendor` into the release artifact only, as the corresponding-source tarball (also helps the GPL source offer, section 4).
- Build commands (V from MS "What was built": `cargo build --release --features window` took 57 s first build on the lab Mac, not cross-built):
  - `cd ui && cargo build --release --locked --features window,accessibility` (Mac runner; Linux and Windows the same on their runners)
  - `cd ui && cargo test --locked` (unit tests, API client against the fake)
  - golden check: `didle-ui --view live|vault|quests [--hover X,Y] [SCALE=2]` renders headless to a PNG (V: the flags exist in the spike, FP "Method")
  - `cd ui && cargo fmt --check && cargo clippy --locked -- -D warnings` (U exact flags)
- Ownership: new `docs/OWNERS` rows are the coordinator's; the cards below name `ui/` paths in `owns:`. A UI card must not own `internal/watch/**` or `docs/ui-design-system.md` paths of other cards (see section 5 for the Go-side cards).
- The API contract it consumes (V NS section 1 target: `GET /api/hero`, `/api/events` SSE on the viewer listener, default `127.0.0.1:8891`; NS T5: the SSE stream today carries only a sequence number, server cards C1 and C2 add data and an answer-listener credential; MS: the fixture viewer has `/api/hero` and `/api/vault` with a server cap of 100 per page, `limit=500` is refused). Compatibility promise (V memory `d2-ui-compat-promise`, owner 2026-11-09): the layout manifest `watch.layout/N`, panel manifest, data attributes, endpoints and token names are versioned contracts, additive changes only, old manifests keep loading, renames keep aliases, golden fixtures in tests. Applied to the native client:
  1. `didle-ui` sends the manifest version it understands (`watch.layout/N`, `Accept`-style header or query; exact field U, a server card must define it) and ignores unknown fields and unknown panels (render nothing, log once).
  2. The server never removes or renames a field the shipped `didle-ui` reads; a rename keeps the old name as an alias for at least one release (promise: "renames keep aliases").
  3. Each endpoint the client uses has a recorded fixture under `ui/tests/fixtures/` taken from the real `internal/watch` handlers (V MS: `tools/uishots serve` serves them frozen) and a Go test that the live handler's JSON still contains every key the fixture's client reads. This is the "golden fixtures in tests" part and is the one new test the Go side gets.
  4. New features arrive as new panels (new `.slint` file plus a manifest entry), never as edits to an existing panel's markup (the promise's reason: many agents bolting features on broke earlier UI).
  5. Dependency direction: the UI may be older than the bot (bot adds fields) or the bot older than the UI (UI treats missing fields as absent); a "too old" server answers a version field and the UI shows a one-line notice and offers the browser.

## 3. CI and release changes

Existing (V NS section 3, quoting `.github/workflows/didle-release.yml`): job `mac` on `macos-15` (lines 45-47), off unless `DIDLE_MAC_ENABLED` or the `mac` input (7-9, 25-26, 46); `mac-sign` job (line 178) gated by `vars.DIDLE_MAC_SIGN == 'true'` in the environment `app-release` with a required reviewer (lines 175-181), signing secrets as `MACSIGN_*` (201-203); `didlepack --os darwin --tar` (146-152); `machocheck` (157); ad-hoc `codesign --force --sign -` (115-118) and `codesign --verify --strict` (159). `ci.yml` runs Linux jobs on `ubuntu-latest` and a Windows job on `windows-latest` (V `.github/workflows/ci.yml:28,50,63`).

| Question | Proposal | Tag |
|---|---|---|
| Where Rust builds for development and agent drills | the lab Mac (M4 mini, Homebrew Rust, 57 s first build, MS) for Mac, the Linux worker for Linux goldens (NS section 3) | V |
| Where Rust builds for release | the `mac` job on `macos-15`: add `actions/cache` for `~/.cargo` and `ui/target` and one step `cargo build --release --locked` before `didlepack`. The existing job already needs a Rust-free path, so keep it Go-only when `ui/` is absent (helper falls back to browser) | design U |
| Cross-build from Linux to Mac | not shown to work; do not plan on it (V NS section 3, MB:59 "U") | U |
| Linux target | build on a Linux runner in the Linux release job (new step next to the Go build); needs libxkbcommon, fontconfig and a windowing stack for the winit backend (U exact package list; the headless `--view` path needs none, so golden tests run anywhere) | U |
| Windows target | build on `windows-latest`; Slint/winit supports Windows (S, from memory; not exercised in this repo, all the bake-off numbers are Linux and Mac). Treat Windows as week-three work, after the Mac window is accepted (ADR 0032 D2 order: Linux, Windows, Mac last for the bundle; this UI work is Mac first by owner decision, so the two orders cross and the coordinator should say which wins for `didle-ui`; V `docs/adr/0032-standalone-app.md:15` "D2 Order") | U |
| `didlepack` flag | `didlepack` takes named programs today (V NS section 3 table, didle-release.yml:146-148); add `--ui <path>` (or one more named program) so the binary lands in `bin/` of the archive. Small Go change, own card | V design |
| Bundle placement | `Resources/bundle/bin/didle-ui` (the working-copy tree), not `Contents/MacOS`, because the helper and launcher find siblings in the working copy and updates replace the working copy (V MB section 2 table row "Where"; NS section 6 notes the bake-off pack says `Contents/MacOS` and follows MB) | V |
| Signing | no change: `macsign.sh --sign-only` over `Resources/bundle` signs every Mach-O it finds with `--options runtime --timestamp` (V MB:40 via NS; `macsign.sh:60-70`). Hook point in the workflow: the `mac` job (ad-hoc sign, line 115-118) and `mac-sign` job (Developer ID, line 178) both pick `didle-ui` up automatically once it is in the folder | V |
| Entitlements | expected none (S MB:24 "Hardened runtime entitlements: NONE active"; MS did an ad-hoc inside-out hardened-runtime sign of a `d.idle-ui.app`, the Developer ID plus notarization run was not done there, U). If `didle-ui` dies at start under hardened runtime, add one key at a time in the order listed in `release/macos/entitlements.plist` | S/U |
| Notarization | one more file in the same zip, no new step (V MB table "Notarization") | V |
| Update manifest and extractor | none for Slint: `MANIFEST.json` lists one asset per OS/arch with name, sha256, size, `unpacked_size` of the whole archive, not files (V `internal/didleupdate/manifest.go:62-69` via MB); `ExtractTarGz` accepts regular files and directories only (V `internal/didleupdate/extract.go:232-233`) and `didle-ui` is a single Mach-O, so nothing changes except `unpacked_size` grows (disk-space check, U). Add a fixture test that an archive carrying `bin/didle-ui` extracts (NS day 5 row) | V |
| Bundle manifest needs | (a) `didle-ui` listed as an optional program in the bundle layout (V `FindLayoutOS` checks only bot, tap and d2d, `cmd/didlebundle/layout.go:55`, so a missing UI must not fail layout: keep it optional); (b) the BUILD stamp must hash it (NS T3, fix at `tools/macapp.sh:91-97` and `cmd/didleapp/install.go:141-146`): today a UI-only change at equal VERSION never refreshes an installed copy; (c) `didle-ui` named in the orphan sweeps and stop chain (NS T4) | V |
| Ship digest | `ui/` is outside the three digest roots (V PL:333); the Go-side handoff (`cmd/didlebundle`) and the server cards do move it, so they ride a release that re-soaks (V NS section 3 last row, PL section 9.3) | V |
| New checks | `tools/ci/check.sh`, ownscheck and leakcheck must learn a nested non-Go directory (V NS section 3 "Separately"; how much is U); `cargo test`, `cargo fmt --check`, clippy and the golden comparison become one CI job on the Linux worker and one on the Mac runner | U |

## 4. Licence: wording and the counsel question

Facts (V SL section 1): the 13 Slint crates in the bake-off (version 1.19.1) declare `GPL-3.0-only OR LicenseRef-Slint-Royalty-free-2.0 OR LicenseRef-Slint-Software-3.0`, user's choice; d.idle is `GPL-3.0-or-later` (V `docs/adr/0010-licence-same-as-d2d.md` via SL; `THIRD_PARTY.md` line 3 says the same). Slint's FAQ: linking under GPLv3 does not force our source files to GPLv3, but the work as a whole must be GPL (V SL, from the Slint FAQ, fetched there). The recommended route is the GPL option (V SL "Recommendation"). The reading below is U: SL says itself "TECHNICAL SUMMARY, NOT LEGAL ADVICE" and that gnu.org returned 403 so section 13 and the FSF FAQ were from memory (V SL lines 3, 23).

**Wording to adopt (proposed text, U legal reading):**

`LICENSE` / `README` licence section (add one paragraph, keep the GPLv3 text):

> d.idle's own source files are licensed under the GNU General Public License, version 3 or (at your option) any later version (GPL-3.0-or-later). The optional native window `didle-ui` (directory `ui/`) is a separate program that links the Slint toolkit, which d.idle uses under the terms of the GNU General Public License, version 3 only (GPL-3.0-only), one of the licences Slint offers. The `didle-ui` binary as distributed is therefore a combined work licensed under GPL-3.0 only. The rest of d.idle is unaffected and stays under GPL-3.0-or-later. Source for every component, including the exact Slint version and `ui/Cargo.lock`, is offered with each release (`SOURCE.txt`).

`THIRD_PARTY.md` new row (same table format as the existing rows, V `THIRD_PARTY.md:5-8`):

| Item | License | Use | Obligation |
|---|---|---|---|
| Slint 1.19.1 (`slint`, `i-slint-core`, `i-slint-renderer-software`, ... crates) and the crates it pulls in (MIT, Apache-2.0, BSD, Unicode, Zlib, BSL, per SL's tally of 492 crates) | Slint used under GPL-3.0-only | linked into `ui/` program `didle-ui` only | ship the GPL text (already in `licenses/GPL-3.0.txt`), name the exact version and the lock file in `SOURCE.txt`, keep upstream copyright notices in `licenses/` |
| Fira Sans, Fira Figures, Cinzel (embedded fonts) | SIL OFL 1.1 (U: confirm per font file) | embedded in `didle-ui` | ship the OFL texts with copyright lines |

Per-file headers in `ui/`: `// SPDX-License-Identifier: GPL-3.0-or-later` for our own files, as elsewhere in the repo (U that the repo uses SPDX headers; mirror what the Go files do).

**Process item.** Add a line to `docs/research/legal-note.md` (the owner's legal-note process, V SL line 3 and 57; file not re-read here, U exists with that name on main) before any release that ships `didle-ui`.

**Question for the owner's counsel (U, for a lawyer, not an agent):**
1. d.idle is GPL-3.0-or-later; the UI binary links Slint under GPL-3.0-only. Is conveying that binary in the same download as the or-later Go program, under the paragraph above, compliant, and does the or-later grant of our own files remain effective for anyone who takes only our files?
2. Is `didle-ui` (a separate process talking HTTP to the Go program) a separate work at all, so that the bot's licence is not affected? (SL:27 says "likely", U.)
3. Does the corresponding-source duty need the Slint crates' sources in `SOURCE.txt` or is a version plus lock file enough, and does it cover the built-in third-party crates (492 in the bake-off lockfile)?
4. Fallback if counsel dislikes it: the royalty-free licence 2.0 needs an `AboutSlint` dialog reachable from the top-level menu or a Slint badge on the download page, and may not expose Slint's APIs (V SL table row 2). Cost: one dialog; the licence is then not GPL for that binary.

## 5. Week-one task list (two agents, Mac first)

Two lanes in parallel, as in NS section 1a (Lane A UI, Lane B Go side). Sizes use the repo's scale (U which letters; I use S/M/L): S about half a day, M about a day, L two or more days, all estimates (U), consistent with MB's M0 to M5 estimates quoted in NS section 1 (about 13 agent-days for the whole Slint path, U). Card ids: NEW ids to be assigned (check uniqueness across all worktrees, private AGENTS rule); the base 53510 onward is proposed and must be rechecked. `owns` are proposals; the coordinator fixes them in `docs/OWNERS`.

**Day 0, before any card, needs the owner (V NS T6, section 4):** a Mac session where a window can open off the owner's desktop. Update: RR says the console on the lab Mac was unlocked for the re-run and a real window ran (V RR "Setup"), so T6 is partly answered for the lab M4 over ssh; the display is 1x only and Screen Recording is not granted (V RR "What was measured how"). Retina and the compositor screenshot remain owner steps (FP steps 2 and 3).

| Order | Card (id proposed) | Lane | Title | owns | Acceptance (short) | Size |
|---|---|---|---|---|---|---|
| 1 | 53510 `ui-scaffold` | A | Create `ui/` crate, port the bake-off Live view | `ui/**`, `.github/workflows/ui.yml` | `cargo build --release --locked` on the lab Mac and the Linux worker; headless PNG of Live equals the bake-off hash (V method SL:50; Live 1x `76c9bb9f...3d48b`, SL line 50) | M |
| 2 | 53511 `ui-bundle-go` | B | `didle ui` command, tray row `open_window`, BUILD stamp fix, orphan sweep (NS T1-T4) | `cmd/didlebundle/**`, tray model, `tools/macapp.sh`, `cmd/didleapp/**` | token via environment not argv, `ui.lock`, browser fallback when the binary is missing or exits twice quickly; a UI-only change at equal VERSION refreshes the working copy (test); `didle stop` ends `didle-ui` | M |
| 3 | 53512 `ui-sse-api` | A | Std-only API + SSE client, hero model, reconnect, token errors | `ui/src/api.rs`, `ui/tests/fixtures/**` | renders hero from a fake d2bot and from the real viewer; token refusal shows a notice; reconnect after the server restarts (the SSE gap is T5, card 8 below) | M |
| 4 | 53513 `ui-window-shell` | A | Window shell: sidebar (Live, Vault, Quests), winit window, resize, theme tokens, close quits only `didle-ui` | `ui/slint/shell.slint`, `ui/src/window.rs` | window opens on the lab Mac, resize 1000x640, 1600x900, 1280x800 reflows (V RR "Interactivity" shows the same hooks work), close exits 0 and the hero keeps playing | M |
| 5 | 53514 `ui-live-view` | A | Live view: hero card, meters, activity log, Start/pause orders | `ui/slint/live.slint` | hero name, level, life, mana match the web page next to it (NS owner check step 2); orders refused without the token (BC G8) | M |
| 6 | 53515 `ui-vault-grid` | A | Vault grid (2000 items, virtualised) with hover tooltip | `ui/slint/vault.slint` | Vault + tooltip render, 20 px max delta 1 vs Linux at most (V FP:78); scroll frame render cost recorded with `BENCH_SCROLL=1 SCALE=1/2` (V MS: p95 2.79 ms at 1x, 8.96 ms at 2x on the M4, headless) | M |
| 7 | 53516 `ui-quest-strip` | A | Quest strip on Live and the quest board page | `ui/slint/quests.slint` | 0 differing pixels vs Linux (V FP:79) | S |
| 8 | 53517 `ui-server-cards` | B | Server cards C1 and C2: SSE events carrying data, answer-listener credential (NS T5) | `internal/watch/**` (coordinator to confirm the owner of this path) | `/api/events` carries event data; a native client can answer the listener with its token; compatibility fixture test of section 2 item 3 | M |
| 9 | 53518 `ui-bundle-mac` | B | `macapp.sh` puts `bin/didle-ui` in the bundle; `didlepack --ui`; fixture test that the updater extracts it | `tools/macapp.sh`, `cmd/didlepack/**`, `internal/didleupdate/*_test.go` | `codesign --verify --deep --strict` passes on the ad-hoc app (NS day 4); extract test passes; no extractor code change | M |
| 10 | 53519 `ui-neo-drill` | both | Install on the owner's Mac (M4 or Neo), open window, close, kill `didle-ui` with -9, open twice, screenshots | `docs/research/ui-neo-drill-*.md` | NS owner acceptance checks 1-3 pass; BC G5 (bot keeps running when the UI is killed, helper restarts within 2 s) | M |

**Decisions the cards embed (to put in the cards or the ADR):**

- **Software renderer everywhere.** Policy: `SLINT_RENDERER=software`; GPU renderer allowed only by a new ADR (ADR proposal point 3). Reason (V): FemtoVG differs from the software render in 65 % of pixels, max 249 (V BC:24 and BS); in the Mac re-run FemtoVG window vs Linux offscreen 69.1 % (Live) and 65.1 % (Vault) differ (V RR table); software window 0 and 0.002 % (V RR). The cost is in section 6 risk 1. Gate to keep (V BC section 5 G2): the real window equals the headless render at 1x and 2x.
- **Accessibility stance.** Gate G6 in the bake-off pack is "VoiceOver reads the hero name, life, mana and the Start button" (V BC:125). Slint: every control carries `accessible-role`, `accessible-label` and so on; with the `accessibility` feature the winit backend exposes the tree through AccessKit to macOS NSAccessibility, Windows UI Automation and Linux AT-SPI (V BS:59); "Not checked with a screen reader here (U)". So: whether Slint works with VoiceOver is U, and a desktop screen reader on Windows (NVDA, Narrator) and Linux (Orca) is U. Stance proposal: ship with the `accessibility` feature on; the browser dashboard stays as the accessible path (V PL:179 via NS section 4 item 4); a VoiceOver pass over the Live hero is card 53519's check and kill criterion K3 (V NS section 5: "VoiceOver gets nothing usable from Slint" reopens Flutter).
- **HiDPI/Retina plan.** Everything measured at 2x is offscreen or an override; the only display in the lab is 1x (V FP step 2; RR "Retina 2x (U)"). What exists (V): headless 2560x1600 render equals Linux (1 px delta 1 for Live, 0 for Vault, FP:80 and MS); at 2x first frame about 2.5x slower than 1x and RSS +22 MB on a loaded Linux host (V SL:41-49); on the M4 headless 2x scroll frame p50 8.76 ms, p95 8.96 ms (V RR via MS table; render only, not a presented frame). A real window at `SLINT_SCALE_FACTOR=2` on the 1x display got clamped by macOS to 1920x928 (V MS). Plan: card 53519 runs on an owner-provided Retina Mac (MacBook Neo is Retina, U that it can host the run, FP step 2) with `NSScreen.backingScaleFactor` printed as 2; draw at the OS scale factor; goldens are kept per scale (1x and 2x) per OS; keep the software renderer unless 2x p95 passes the pack's G4 (frame p95 under 16 ms at 2x, V BC:125). Slint software has no per-frame interval hook (V RR "What was measured how"), so the paced check at 2x uses `take_snapshot` render cost, not frame intervals.

## 6. First-week risk list

1. **2x with the software renderer is the cost of identity.** 4x the pixels: first frame about 2.5x slower, RSS +22 MB (V SL:41-49); Mac headless 2x scroll p95 8.96 ms (V RR via MS), inside 16 ms on the M4 but untested with a presented frame (U). Mitigation: kill criterion K2 (BC section 5: if p95 at 2x is over 16 ms, identity costs too much and Flutter wins).
2. **Real-window memory is above the pack's own gate.** The real Mac window sits at about 114 MB RSS, flat (V RR table: 114.1 MB at 10 s onward); the bake-off pack's G3 says "idle CPU 0 and RSS under 80 MB after 10 minutes" (V BC:125) and the bake-off quoted 40 MB (V BC:15, S). Two numbers disagree and the later one is the real window on Mac. Owner must restate G3 or accept; the later run is the one to trust (V). Not a Slint blocker but the card 53510 acceptance should not copy "80 MB" without this note.
3. **No Mac window has opened on the owner's own Retina Mac yet** (V RR "Setup": lab M4 only, 1x, no desktop screenshots; NS section 6). First-time notarized launch under hardened runtime is U (K1: notarization or launch from the bundle fails and is not fixed in a day, V NS section 5).
4. **Colour management/compositor is unmeasured.** Every comparison is the toolkit's own frame; no compositor screenshot (V FP row "Colour management"; RR "Screenshots": Screen Recording is not granted, not touched). Owner click needed to measure (FP step 3), or accept the in-app `take_snapshot` as the truth.
5. **VoiceOver on Slint is untested** (U, BS:59). If it fails, the accessibility gate fails and the browser remains the only accessible path; K3 reopens Flutter.
6. **Licence reading is a lawyer question** (section 4, U). Do not ship `didle-ui` in a public release before it is answered; fallback is the royalty-free option with `AboutSlint`.
7. **Second toolchain in the release workflow** is the largest operational change: Rust on the Mac runner, a cargo cache, a pin, reviewers who read Rust (NS section 3 "Release-job risk"). The `mac` and `mac-sign` jobs are off by default (V didle-release.yml:25-26, 180), so a broken UI build can be gated off while the Go bundle still ships because the helper falls back to the browser (V MB table "Is it required").
8. **Windows and Linux windows are unmeasured.** Every window result is Mac or headless Linux (V MS, RR); Wine is no stand-in (V PL:56 for Gio, same caveat applies). The owner said Mac first; keep Windows out of week one.
9. **Day estimates are estimates.** They are MB's agent-day figures spread over a calendar (U, NS preamble), and the shared Mac drills depend on a session being available; the lab Mac also runs the soaks (V RR "Setup": load 2 to 3 of 10 cores), so latency numbers are pessimistic and drill time competes with them.
10. **The 15 s rebuild per `.slint` edit** (V BC:98) slows UI iteration against Flutter's 544 ms hot reload; live preview exists (U). Budget for it when sizing cards 4 to 7.
11. **Go-side card collisions.** Cards 2, 8 and 9 touch `cmd/didlebundle`, `internal/watch` and `tools/macapp.sh`, which other release work also touches (0.1.7/0.1.8, NS section 4 item 9); the memory decision says the UI build starts after the 0.1.7 cut (V NS, via memory `d2-ui-native-decisions`). Sequence with the coordinator before assigning.

## 7. What I could not verify

- RR was read from `agent/macrerun` because it is not merged; its tables are quoted, not re-run.
- I did not re-fetch any licence text; every legal statement carries SL's tag.
- Whether the Go tooling and `tools/ci/check.sh` ignore a Rust-only `ui/` is not tested.
- Windows support for Slint and the Linux package list are from memory.
- Card ids 53510 to 53519 are proposals; uniqueness across worktrees was not rechecked beyond `53500`.
