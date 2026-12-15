# Dry run 1 of didle-release: findings (2026-12-15)

> status: diagnosis only, no workflow edited. The workflow is a protected path: the owner applies the patch below. Card `dryrunfix`.

Run 49623843698 (workflow_dispatch, tag label didle-v0.1.9, dry_run true, ref main, started 19:10:07Z, run_number 42, concluded failure at 19:25:17Z).
Tags: V = read in the run log or the run/job JSON (`gh run view --log --job`, `gh api .../actions/runs/<id>/jobs`, check-run annotations) or reproduced here; U = inference.

## What passed (V, job JSON)

`ref`, `build` (Go, bundles, manifest, ABI check; `mac`, `mac-sign`, `sign`, `draft` correctly skipped), and in `ui-linux` the steps: apt packages, checkout, Flutter SDK (Flutter 3.50.3, Dart 3.14.3 in the log), pins, `flutter test` with `GOLDEN_STRICT=1` (19:12:02Z to 19:12:42Z, success). Only `flutter build linux --release` failed (19:12:42Z to 19:13:16Z).

## 1. ui-linux: CMake finds no make and no compiler

Log lines (V, ui-linux job log, step "flutter build linux --release"):

```
Building Linux application...
CMake Error: CMake was unable to find a build program corresponding to "Unix Makefiles".  CMAKE_MAKE_PROGRAM is not set. ...
CMake Error: CMAKE_C_COMPILER not set, after EnableLanguage
CMake Error: CMAKE_CXX_COMPILER not set, after EnableLanguage
Build process failed
```

Root cause (V by reproduction): the container is `debian:13` and the apt step uses `--no-install-recommends` with `clang cmake ninja-build ...`. In Debian 13 that set installs clang-19 and libstdc++-14-dev (log: "Setting up clang-19 (1:19.1.7-3+b1)", "libstdc++-14-dev 14.2.0-19") but NOT `gcc`, `g++` or `make`: the apt "Suggested packages" list in the same log names `gcc make` (they are only suggested, and `--no-install-recommends` is set). So `/usr/bin/make` does not exist, and the Unix Makefiles generator cannot work.

Why Unix Makefiles at all although ninja-build is installed (U): the failing cmake call did not select Ninja. The log does not print the cmake command line (flutter swallows it), so which CMake project or plugin asked for the generator is NOT identifiable from the log; the error appears at the first configure ("Building Linux application...", about 1 s after pub get), before any plugin sub-build, so it is the top-level `ui/linux` configure by the Flutter tool, not a media_kit_* or volume_controller plugin or a FetchContent sub-build (U: those run after the top-level configure succeeds). With the SDK 3.50.3 tool the default evidently is not `-G Ninja` here.

Why the compiler error comes with it (V by reproduction): CMake aborts `EnableLanguage` when no make program is found, and then reports both compilers as "not set" even though `cc`, `c++`, `clang` and `clang++` exist. Reproduced in a plain `debian:13` container with only `clang cmake ninja-build pkg-config` (`--no-install-recommends`):

| invocation | result |
|---|---|
| `which gcc g++ make` | none of the three |
| `cmake /src` (default generator) | the same three CMake Error lines as the run |
| `cmake -G "Unix Makefiles" /src` | the same three lines |
| `cmake -G Ninja /src` | works, Clang 19.1.7 detected |
| after `apt-get install build-essential`, `cmake -G "Unix Makefiles"` | works (GNU 14.2.0) |

So either a make program or the Ninja generator fixes the configure. Not reproducible here: the full flutter build (needs the Flutter SDK and GTK/mpv dev packages); whether the build also needs `gcc`/`g++` rather than clang is untested (U), but `build-essential` removes the question.

### Patch (owner applies; `.github/workflows/didle-release.yml`, job `ui-linux`)

Primary fix, one apt line (matches the Flutter Linux docs list of clang cmake ninja-build pkg-config libgtk-3-dev, plus the make toolchain Debian only suggests):

```yaml
      - name: System packages (docs/ui-linux-build.md step 2)
        run: |
          set -eu
          apt-get update
          DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
            ca-certificates git curl unzip xz-utils python3 build-essential clang cmake ninja-build pkg-config libgtk-3-dev libmpv-dev
```

Optional belt and braces (U that the Flutter tool honours it when it passes no `-G`; CMake itself honours `CMAKE_GENERATOR`, V by CMake docs knowledge, not run): in the job `env:` add `CMAKE_GENERATOR: Ninja`. Do not add it instead of build-essential until verified.

Doc follow-up (a card for the doc owner, not this one): `docs/ui-linux-build.md` line 12 lists the build packages without `build-essential`; local boxes usually have it, which is why this was not seen before (U).

### How to verify

1. Cheap, no Flutter: `docker run --rm -v <dir with a 2-line CMakeLists>:/src:ro debian:13 sh -c 'apt-get update && apt-get install -y --no-install-recommends build-essential clang cmake ninja-build pkg-config && mkdir /b && cd /b && cmake /src'` (what the table above did; docker exists on the coordinator box).
2. Real: re-dispatch with the patched workflow and `ui-linux` must pass "Check the bundle" (`ui/build/linux/x64/release/bundle/didle-ui`, `lib`, `data`) and upload `didle-ui-linux`. Re-dispatch before the patch cannot pass.
3. If it still fails after the fix, the next error will be the real one (GTK, mpv, or a plugin sub-build) and will name its project.

## 2. ui-mac and ffmpeg-mac: never got a runner

Facts (V, job JSON and check-run annotations):

- Both jobs: `labels ["macos-15"]`, `runner_id 0`, `runner_name ""`, `steps []`, created and started 19:10:15Z (right after `ref` passed), `completed_at` 19:25:17Z (15 min 2 s later), conclusion `cancelled`.
- Annotation on each: failure "The job was not acquired by Runner of type hosted even after multiple attempts"; notice "Due to capacity constraints, jobs targeting macOS arm64 runners may experience longer queue times."
- Run-level: one attempt, `updated_at` 19:25:17Z equals the job completion, so the run was closed at the same instant by the platform, not by a step.

Cause (V that no runner was assigned and GitHub gave up; U on why): hosted macOS arm64 capacity. It is not a workflow defect:

- Not `needs`/`if`: both ran their gate (`needs: ref` passed, `vars.DIDLE_RELEASE_ENABLED` and `vars.DIDLE_UI_MAC` true, else they would show `skipped` like `mac` and `mac-sign` did).
- Not concurrency: group `didle-release-<tag>`, `cancel-in-progress: false`; no other run of the group was active (workflow run list shows the previous run finished on 12-15 04:42Z) and a concurrency cancel is labelled differently (U).
- Not `timeout-minutes` (45 and 30): that clock starts when a runner takes the job; no runner ever did, so it never ran (U on exact semantics).
- Not billing or plan: the repo is public (`gh repo view`: PUBLIC, V), hosted runners are free for public repos (U, GitHub docs from memory). The earlier release run 49315526168 on 12-14 ran `mac` and `mac-sign` on `macos-15` successfully; its `mac` job waited 5 min 7 s for a runner (created 15:24:40Z, started 15:29:47Z, V), so the label and the account are fine and queues are slow but non-zero.
- No `runs-on` label problem: `macos-15` is the same label the 0.1.9 release used.

Side effect (V from the workflow): the two jobs are `continue-on-error: true`, yet the run stays "in progress" for the whole stuck queue and ends `failure` because of the cancelled jobs; `build` does not wait for them (its `needs` is ref, mac, mac-sign), so the artifacts were produced at 19:12:29Z.

What to change: nothing is required. Re-dispatch is likely enough (U: queue time at the time of dispatch is not predictable; the 12-14 queue was 5 min, this one exceeded 15). Options if it recurs (all U, owner's call): dispatch off-peak; dispatch the Mac jobs alone from a separate small workflow so a stuck queue does not hold the Linux result; `macos-14` is a different pool but changes the toolchain pin (not recommended without the ui-mac owner). Do not raise `timeout-minutes`: it does not govern the queue.

## Order of work for the owner

1. Apply the apt-line patch (section 1).
2. Re-dispatch the same dry run (tag didle-v0.1.9, dry_run true, ref main). Expect ui-linux green; ui-mac and ffmpeg-mac depend on capacity, and any real failure there is the first genuine Mac signal (their steps have never run).
3. Only then decide the 0.1.10 UI packaging card; see `docs/research/ui-in-0.1.10-packaging-plan-2026-12-14.md` and `docs/research/dryrun-ref-workflow-patch-2026-12-15.md`.
