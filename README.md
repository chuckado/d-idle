<p align="center"><img src="assets/branding/out/banner-1280x320.png" alt="d.idle" width="640"></p>

# d.idle

Chat and help: the [d.idle Discord](https://discord.gg/U2v9q4h5UH).

d.idle is an incremental, idle-style layer on top of classic **Diablo II: Lord of Destruction 1.14d** (offline single player).
A bot, written in Go (standard library only), plays one hero for you: it reads the game's memory, decides what to do
(level, quest, farm, shop, survive) and acts through the game's own input. You give orders and answer questions on a local
web page; the hero never waits for you. Automation is the progression: what the hero does by itself is earned, in tiers
(direction: [ADR 0016](docs/adr/0016-automation-ladder.md), [docs/decisions.md](docs/decisions.md), "Current truth").
The engine it runs on is **d2d**, an open-source reimplementation of the 1.14d engine; our fork of it is published as
[d2d-didle](https://github.com/shatteredeagle/d2d-didle) (GPL, annotated tags).

You bring your own Diablo II 1.14d game files. No game files are in this repository or in any download from it.

## Status

- Current release candidate: [didle-v0.1.6](https://github.com/shatteredeagle/d-idle/releases/tag/didle-v0.1.6), published as a pre-release. Installs on the default (stable) update setting do not see it; to be offered it, set `update_channel` to `rc` (docs/standalone-update.md). Release notes: [docs/releases/0.1.6.md](docs/releases/0.1.6.md). Linux, Windows and macOS (Apple silicon with macOS 15 or newer only; signed with the project's Developer ID and notarized by Apple; tested on the project's own Macs only). The Windows zip has not been run on a Windows machine yet. Expect rough edges. The previous pre-release is [didle-v0.1.5](https://github.com/shatteredeagle/d-idle/releases/tag/didle-v0.1.5).
- Checked so far: the bundle drill for 0.1.5 built the Linux bundle from the release commit, checked the hashes and the launcher's own checks and compared the licence files ([docs/probes/bundle-drill-0.1.5.md](docs/probes/bundle-drill-0.1.5.md)); the 0.1.3 drill did the same on Linux and Windows ([docs/probes/bundle-drill-0.1.3.md](docs/probes/bundle-drill-0.1.3.md)).
  Neither drill played a hero with a real game folder, and a Windows machine without the Visual C++ runtime was not tested. The official arena rows were not rerun for 0.1.5, so this release claims no new verified numbers (release notes: [docs/releases/0.1.5.md](docs/releases/0.1.5.md)).
- What the bot can play: the longest unattended results are in early Normal Act 1 with a Sorceress; Acts 2 to 5, Nightmare,
  Hell and the other classes are code, offline simulations and short runs, not proven play. The evidence for every row is in
  [docs/capabilities.md](docs/capabilities.md); the generated project state is [docs/plan/STATUS.md](docs/plan/STATUS.md).
- Skills: which skills work per class and build is tracked in the generated [skill proof matrix](docs/skill-proof-matrix.md);
  a skill is called proven only after a lab run on d2d with no memory writes after the start.
- Fidelity: d2d differs from the original game. We measure the gap and have not closed it ([docs/d2d-baselines-early.md](docs/d2d-baselines-early.md)).

## Install the stand-alone bundle (Linux, Windows, macOS arm64)

One folder, no installer, no Docker. Download from the [0.1.6 release page](https://github.com/shatteredeagle/d-idle/releases/tag/didle-v0.1.6):

| File | What |
|---|---|
| Linux: `didle-<version>-linux-x86_64.tar.gz` | the bundle |
| Windows: `didle-<version>-windows-x86_64.zip` | the bundle |
| macOS: `d.idle-0.1.6.dmg` or `didle-<version>-darwin-arm64.tar.gz` | installer or bundle |
| `SHA256SUMS` | hashes of the files above |
| `MANIFEST.json`, `MANIFEST.json.sig` | the release manifest and its signature (checked by the updater) |
| `SOURCE.txt` | where the source of each shipped binary is |

macOS: open the dmg and drag d.idle to Applications, or unpack the `darwin-arm64.tar.gz` and start `didle` (Developer ID signed and notarized; Apple silicon, macOS 15 or newer).

> **Windows: you will see "Windows protected your PC".** That is expected. The Windows program is not signed yet (signing is a later
> decision), so Windows SmartScreen does not know it. If you trust the download (check the hash in step 1 first if you want to be sure),
> click **More info**, then **Run anyway**. The warning appears the first time only. Nothing is installed; delete the folder to remove d.idle.

1. Verify the download: put the files in one folder and run `sha256sum -c SHA256SUMS` (Linux) or compare `Get-FileHash` output with it (Windows).
   The manifest is signed with an Ed25519 release key; `didle --update` verifies that signature before it trusts anything
   (design: [docs/design/standalone-selfupdate-2026-12-01.md](docs/design/standalone-selfupdate-2026-12-01.md), section 4). A separate
   command for checking the signature by hand is not documented yet.
2. Unpack it anywhere. Open a terminal in the folder.
3. `./didle --check` (Windows: `didle.exe --check`) checks the bundle and your game folder and starts nothing.
4. `./didle` asks for your game folder, a hero name, a class and who may open the dashboard (default: this computer only),
   remembers the answers, and prints a local dashboard link that contains your access token. Do not share that link.

Player guide (first hour, where files and saves live, the launcher's messages): [docs/standalone-quickstart.md](docs/standalone-quickstart.md)
(Windows notes: [docs/standalone-windows.md](docs/standalone-windows.md)). Hero saves on Windows go to `Documents\My Games\d2d`; back them up.

### Requirements

- **Your own Diablo II: Lord of Destruction at version 1.14d** (not Diablo II: Resurrected). A folder or a `.zip` of it. The launcher only reads it.
- **Linux (x86_64):** glibc 2.38 or newer and libstdc++ with GLIBCXX 3.4.32 or newer (read from the shipped files with `readelf`; not run on an
  older distribution) ([drill](docs/probes/bundle-drill-0.1.3.md), section 3; same engine build in 0.1.5). The 2.41 in the release gate is its ceiling, not the real floor.
- **Windows (x86_64):** the bundle ships the Visual C++ runtime DLLs it needs next to the engine. It ran on a PC that has the runtime installed;
  a PC without it is untested.
- Offline single player only. Nothing here talks to Battle.net.

### Updates are opt-in

didle never checks or downloads by itself. `didle --update --check` asks whether a newer release exists; `didle --update`
downloads, verifies signature, size and hash, stages the new version and asks before installing; `didle --rollback` goes back one
version. Your `data/` folder is never replaced. A once-per-start version check can be switched on in the settings
(`update_check`, default off), and `DIDLE_UPDATE=off` disables every outbound update call. Details: [docs/standalone-update.md](docs/standalone-update.md).
Install 0.1.6 by hand: **0.1.4 on Linux or Windows cannot update itself to this release; reinstall by hand once** (stop didle, download your system's archive, check it against `SHA256SUMS`, unpack it into a new folder, move your old folder's `data/` folder into it, start the new `didle`). macOS 0.1.4 and 0.1.5: take the new dmg (or tar.gz) by hand once. 0.1.5 on Linux or Windows can update with `didle --update`. 0.1.0 to 0.1.3 never could update themselves. Details: [docs/releases/0.1.6.md](docs/releases/0.1.6.md). Automatic updates are off by default (`update_check`) and the update path is being finished: see Known issues in the release notes.

### Licence and source

The bundle contains GPL code (the d2d fork) and third-party libraries. `licenses/` and `SOURCE.txt` in the bundle say what and where
(the launcher refuses a folder without them); the repo-side list is [docs/standalone-licences.md](docs/standalone-licences.md). The fork source is
at [d2d-didle](https://github.com/shatteredeagle/d2d-didle) under the tags `SOURCE.txt` names.

## Other ways to run it

- **Container.** A d2d container profile exists for operators and testers ([docs/container.md](docs/container.md)); it is a second way to package d.idle and is no longer the main route ([ADR 0032](docs/adr/0032-standalone-app.md)).
- **From source** (developers; also needs your game files and a d2d build): [docs/running.md](docs/running.md), [docs/quickstart.md](docs/quickstart.md) (the player guide is [docs/standalone-quickstart.md](docs/standalone-quickstart.md)).
- **Original Game.exe under Wine** is frozen as a fidelity reference and is not the product ([ADR 0009](docs/adr/0009-d2d-primary-backend.md), [ADR 0013](docs/adr/0013-retire-game-exe-gates.md)).

## How we check it

- **Drills (Gate 0):** scripted live checks of each basic primitive on a hidden d2d instance with a throwaway character (`cmd/d2drill`, [docs/primitives.md](docs/primitives.md)).
- **Proving Ground:** scripted lockstep quest scenarios used as a merge gate, built first by decision ([ADR 0020](docs/adr/0020-proving-ground-and-stat-skill-agency.md), [ADR 0027](docs/adr/0027-proving-ground-gate-and-night-window.md)); the decisions page says how much of it is enforced today.
- **Soak ladder:** 2 h, 8 h and 24 h unattended runs, judged by the gates in [docs/contracts/soak-gates.md](docs/contracts/soak-gates.md).
- **Differential proofs:** a change to d2d is checked against the original game's own code running under an emulator (`tools/emu`, [docs/research/](docs/research/README.md)), not against our assumptions.

## Architecture diagrams

Interactive diagrams of how the pieces fit, made with Archify 3.3.4 (2026-12-02) and hosted on the project's GitHub Pages site: [all diagrams](https://shatteredeagle.github.io/d-idle/diagrams/index.html). The two marked code analysis are generated from the Go import graph; the rest are hand-authored views. Specs, provenance and known gaps: [docs/diagrams/README.md](docs/diagrams/README.md).

- [Architecture](https://shatteredeagle.github.io/d-idle/diagrams/didle-architecture.html): the layers (watch UI, runner, behaviours, environment, d2d backend) and what talks to what.
- [Runner step loop](https://shatteredeagle.github.io/d-idle/diagrams/didle-runner-loop.html): the run goroutine against the guard step loop: how one decision step is taken.
- [Goal manager and behaviours](https://shatteredeagle.github.io/d-idle/diagrams/didle-goals-behaviours.html): how the goal manager picks goals and hands work to behaviours.
- [Combat pipeline](https://shatteredeagle.github.io/d-idle/diagrams/didle-combat-pipeline.html): from a skill choice to a cast on d2d: profile, capability table, combat loop.
- [Town, economy and merc flow](https://shatteredeagle.github.io/d-idle/diagrams/didle-town-merc-flow.html): what the hero does in town: supply need, shopping, repair, stash, mercenary revive.
- [Plan data into decisions](https://shatteredeagle.github.io/d-idle/diagrams/didle-plandata-flow.html): how builds and class tables feed the bot, so a build is data and not code.
- [The d2d backend link](https://shatteredeagle.github.io/d-idle/diagrams/didle-d2d-link.html): how the bot talks to the d2d engine: control socket, view tap, lab-only verbs.
- [Memory access and cheat ledger](https://shatteredeagle.github.io/d-idle/diagrams/didle-memory-cheat-ledger.html): reads are free; the few allowed write purposes go through a ledger; measured runs allow none.
- [Scenario and Proving Ground pipeline](https://shatteredeagle.github.io/d-idle/diagrams/didle-proving-ground.html): scripted lockstep scenarios as a merge gate: tiers, verdict, assertions.
- [Merge queue and release pipeline](https://shatteredeagle.github.io/d-idle/diagrams/didle-merge-release.html): how a branch passes the gates and merges, and how a release is built, signed and drafted.
- [Stand-alone bundle](https://shatteredeagle.github.io/d-idle/diagrams/didle-standalone-bundle.html): the folder the user unpacks: launcher, bot, viewer, engine, licences, data (drawn from the slice 1 doc).
- [Self-update flow](https://shatteredeagle.github.io/d-idle/diagrams/didle-selfupdate-flow.html): the opt-in, user-clicked update sequence with a signed manifest: check, download, verify, stage, swap, roll back.
- [Package dependency graph (code analysis)](https://shatteredeagle.github.io/d-idle/diagrams/didle-code-deps.html): generated from the Go import graph; reduced view of the top 15 modules and the 34 strongest edges.
- [Coupling hotspots (code analysis)](https://shatteredeagle.github.io/d-idle/diagrams/didle-code-hotspots.html): the top five modules by size times fan-in and the imports between them; a reading order, not defect severity.

## Build and test (developers)

```sh
go version             # Go 1.27 or newer (go.mod's `go 1.24` is only the language floor)
go build ./...         # standard library only, no network
go test ./internal/... # unit tests run against recorded snapshots, no game needed
```

## Layout

| path | what |
|---|---|
| `cmd/` | binaries: `didlebundle` (the stand-alone launcher), `d2bot` (the bot and its dashboard), `d2fleet` (many bots), `d2soak` and `d2dsoak` (long-run verdicts), `d2drill` (live drill suite), `d2dview` (game view), tools |
| `internal/` | packages: memory reading, input, navigation, combat, town, leveling, gear, merc, API; `internal/drill` holds the drills |
| `web/` | dashboard front end (embedded) |
| `deploy/`, `packaging/` | container files and a NAS app template |
| `backlog/` | the work items (Backlog.md tasks) every piece of work is briefed and tracked with; the contracts are in `docs/contracts/` |
| `docs/` | design, evidence and research notes; `docs/INDEX.md` is the map; `docs/research/` and `docs/probes/` hold traces, drill and soak reports |
| `tools/` | developer and maintainer scripts (some assume the maintainer's lab and are documented as such); `tools/emu` is the emulator harness |

## Contributing

This repo is developed mostly by AI coding agents working from written briefs. Every job is a task in `backlog/tasks/` with the paths
it owns and the gates it must pass; [AGENTS.md](AGENTS.md) holds the rules for agents and humans, [GLOSSARY.md](GLOSSARY.md) the vocabulary.

- Open an issue or a pull request against `main`; describe what you verified and how (live run, unit test, or neither). One topic per pull request.
- Tag every game fact you rely on as verified (say how), secondary or unverified, like the rest of the docs do.
- Community contributors commit under their own name and email; when an AI agent helped, add the trailer `Agent: <tool name>` (see "Where you work" in AGENTS.md).
- Do not add game files, extracted game tables beyond what `THIRD_PARTY.md` allows, decompiled code or anything that talks to Battle.net. Keep to the Go standard library.
- The name is styled **d.idle**, lowercase d.
- Want to help with decomp traces and independent verification using your own copy of the game and your own agent? See [docs/contributing/agent-work.md](docs/contributing/agent-work.md).

Who has contributed what: [CONTRIBUTORS.md](CONTRIBUTORS.md). Pull requests are merged here directly; the history starts at an initial snapshot.
CI in one line: every push to `main` and every pull request runs `.github/workflows/ci.yml` (leakcheck, hygiene, gofmt and vet, then the short tests).
Maintainer-only operations material lives elsewhere and is not needed to build, test or contribute.

## Where things live

Start with [docs/START-HERE.md](docs/START-HERE.md) (one page: what this is, where the direction lives, how work flows, how to run the checks).

| Looking for | Go to |
|---|---|
| Every doc, by area | [docs/INDEX.md](docs/INDEX.md) |
| Where we are now | [docs/plan/STATUS.md](docs/plan/STATUS.md) |
| Direction (the automation ladder) | [docs/adr/0016-automation-ladder.md](docs/adr/0016-automation-ladder.md), [docs/decisions.md](docs/decisions.md) |
| Rules for agents and contributors | [AGENTS.md](AGENTS.md), [GLOSSARY.md](GLOSSARY.md) |
| Contracts and gate numbers | [docs/contracts/README.md](docs/contracts/README.md) |
| Work items | `backlog/tasks/`, [docs/backlog-howto.md](docs/backlog-howto.md) |
| Code | `cmd/` (programs), `internal/` (packages), `tools/` (scripts and checks) |
| Research and probes | [docs/research/README.md](docs/research/README.md), [docs/probes/](docs/probes/), [docs/soaks/](docs/soaks/) |

## Licence

GPL-3.0-or-later, same as d2d ([ADR 0010](docs/adr/0010-licence-same-as-d2d.md)); see `LICENSE`. Third-party code and provenance: `THIRD_PARTY.md`; bundle libraries: [docs/standalone-licences.md](docs/standalone-licences.md).
Diablo II is a trademark of Blizzard Entertainment. This project is not affiliated with or endorsed by Blizzard Entertainment. No warranty.
