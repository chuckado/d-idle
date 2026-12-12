# The "wrought" host, the decomp containers, and moving oracle work off the worker host (2026-12-11)

> status: current research (card wroughtdoc). Read-only survey; nothing was started, stopped or changed.

Tags: **V** seen today on the machine or in a file (how stated), **S** secondary (a memory note), **U** unverified.

## Short answer

1. `wrought` in `labrun hosts` is the container for the separate Warcraft III decompilation project, NOT a Diablo II box. It is not the right target for our oracle work. (V: `labrun` config; memory note `wrought-project`.)
2. The Diablo II oracle toolchain already lives in a different NAS container, `d2-decomp`, which is RUNNING and healthy today and has the 1.14d game files. (V: NAS manager container list, `ssh` to it, `decomp-status`.)
3. Recommendation: do NOT start `wrought`. Register `d2-decomp` as a labrun host and move oracle reruns there, after one proof run that the oracle scripts work in it.

## 1. What `wrought` is

- V: `~/.local/bin/labrun` defines host `wrought`: ssh alias `wrought-lab`, user `lab`, HOME `/data/home`, jobs mirrored to the job mirror folder, env for Wine prefix `/data/wine-msvc`, Ghidra at `/opt/ghidra`, JDK at `/opt/jdk`, and `CL` pointing at MSVC 12 `cl.exe` under Wine. Auto-routing sends `verify_match`, `reccmp`, `analyzeHeadless`, `oracle.py`, `build-port.sh`, `cl.exe` to it.
- V: NAS container `wrought-lab` (image `wrought-lab:latest`), state EXITED, "Exited (143) 2 weeks ago", autostart off. Exit 143 is SIGTERM: it was stopped (a manual stop or a host shutdown), not a crash. (NAS manager read-only container list.)
- S: memory `wrought-project` / `lab-machines`: built 2026-11-17 for the Wrought project (classic Warcraft III decomp, MSVC 12 byte matching, Unicorn oracles for that game, `reccmp`). Capped 6 cpu / 8 GB. Ports: ssh 2251 on the NAS. Data under the NAS appdata folder `wrought-lab`. It ran a forge runner and an agent PR pipeline for the Wrought repo.
- Why it is DOWN: stopped about two weeks ago and never restarted; autostart is off, so a NAS reboot does not bring it back either. Why it was stopped: U (no note found; the Wrought project was "paused" per memory).
- Its oracle scripts (`oracle.py`, `tools/emu` of the Wrought repo) are for Warcraft III, not our `tools/emu`. The label "oracle.py" in the route table is the Wrought one. It does not carry Diablo II files (S: "no Blizzard files in the image; /data has them" refers to Warcraft III data under `~/wrought-orig`, U whether any D2 data is there).

## 2. What the D2 oracle runs use today

- V (repo `tools/emu/README.md`, `docs/process/upstream-pr-standard.md`): our oracles are Python scripts using the Unicorn emulator (and Capstone) that run game.exe 1.14d's own functions, compared line for line with a test binary built from the d2d fork. The proofs cite `uv run python <oracle>.py N SEED` and `D2_MPQ_DIR` / `D2_PATCH_INSTALLER` for the real game data. No Wine and no live game is needed for the emulator oracles themselves.
- V (labrun config): the NAS builder (the builder host) sets `D2_MPQ_DIR=/gamedata`, so d2d test builds and some data-driven tests already run there today. (The builder is up now: `labrun builder-status` shows the three lanes free, 187 GB free on `/data`, 7 GB memory available.)
- U: the exact wall time of one oracle run. The prnext cards (prnext3 Council, prnext4 Radament, prnext5 imbue) record case counts (for example 483 checks, 864 cases) but I found no timing lines. Ask the card owners for a number before sizing.
- U: which of the PR candidates currently run on the worker host versus the builder; the cards say "worker host" for the oracle step (for example the `cvm_run.sh` and `cmk_run.sh` headers), which in these docs means the worker host.

## 3. The D2 container that already has everything

- V (NAS manager list today): `d2-decomp`, image `d2-decomp-box:latest`, RUNNING, "Up 4 days (healthy)", autostart off, ssh mapped to NAS port 2232. Twin `d2-decomp-gemini`, RUNNING, port 2233, same image base, a separate login for another agent CLI. `d2-builder` (port 2250) also runs.
- V (ssh and `decomp-status`, read only): toolchain gcc 15.2, cmake 4.2.3, python 3.14.4 with unicorn 2.1.4 and capstone, Wine 10.0, Ghidra 12.2, Claude Code. `/game` holds 1.14d (`Game.exe` hash prefix 631066c1649c4ea9, MPQs, `Patch_D2.mpq`), and the LOD patch installer is under `/data/assets`. Repos in `/data`: our repo, the d2d fork, and `d2decomped` (the last one is 1176 commits behind its origin and needs a fetch).
- S (memory `d2-decomp-box`): cap 8 cpus and 12 GB; the box is shared with the always-on agent session that runs in its tmux. Today it shows load about 1.8 and `free` reports about 7 GB available, so it is not idle: a Ghidra headless run (needs a few GB heap) plus an oracle plus the resident agent should be sized to one job at a time.
- V: sizing: 8 cpus and 12 GB is enough for Unicorn oracles (single thread, small memory) and for one headless Ghidra analysis of Game.exe. It is tight for Ghidra plus a d2d build plus Wine at once. `wrought` itself (6 cpu / 8 GB, Ghidra + Wine + MSVC) would be smaller and no better.
- U: that every `tools/emu` script runs unchanged there; they expect a scratch d2d build and `labrun`-style paths. A first proof run is needed.

## 4. Steps and approvals to bring things up

Option A (recommended): use the already running `d2-decomp`. No NAS manager change.
1. Add a `labrun` host entry (a config edit in `~/.local/bin/labrun`, a lab-tool change, not NAS manager) for the ssh alias `d2-decomp` (the alias exists on the dev box), with env `D2_MPQ_DIR=/game`, the venv PATH, and no auto-routing at first (explicit `labrun d2-decomp -- ...`).
2. Proof run: one finished oracle (for example the prnext5 imbue differential, 0 mismatches expected) on the container, compare its output to the recorded result. Record the wall time in the card.
3. Move imbue and Council reruns there, one job at a time, nice 19, as with the builder. Owner approval needed only for the `labrun` config change and for using the shared agent box for jobs; no UI-visible NAS manager change, so the "visible in the UI" rule is not triggered.

Option B: start `wrought-lab`. It is a plain NAS manager Docker start (Docker tab, Start; autostart stays off). It satisfies the UI-visible rule because it is a normal template container. Cost: 6 cpu / 8 GB while up, and the NAS carries the media stack, so a long Ghidra run can slow it. Risk: low for the NAS; for us it brings little because it lacks the D2 data and scripts. Also the Wrought runner would restart (S: it was started by hand after builds). Not recommended for D2.

Do not run both Claude-style containers sharing one login at once (S, memory `d2-decomp-box`).

## 5. What can move and what cannot

Can move to `d2-decomp` (after the proof run):
- Unicorn oracle reruns (imbue, Council, Radament) and their `diff` against a d2d test binary. The binary is built on the builder (the builder host) or in the container itself (gcc 15, cmake).
- Ghidra headless decompilation scoping for prnext6/7 (read-only analysis of `Game.exe`; the project keeps its own database).
- Wine-based oracle work that does not need a visible window (the container has `xvfb-hidden`).

Cannot move (needs the worker host):
- Anything driving a live Diablo II instance (agent games run hidden on the worker host's private displays).
- Runs that need a saved character, the bot, or the live memory reader.
- U: oracle scripts that read files only present in the worker host lab checkout (the private fork's lab patch set); check each script's inputs first.

## 6. Recommendation

1. Leave `wrought-lab` stopped; remove the `wrought` auto-route for `oracle.py` or point it at `d2-decomp`, because the pattern matches our own `oracle` files and would send D2 work to the wrong, down host.
2. Add `d2-decomp` to `labrun`, run one proof job, then move oracle reruns off the worker host. Keep one job at a time because the box is shared with a resident agent.
3. Open questions for the owner: OK to use `d2-decomp` as a worker? Timing numbers for current oracle runs (ask prnext owners). Whether the stale `d2decomped` checkout there may be fetched.
