# Lab Mac self-hosted runner for the `ui-mac` job: design and threat model (card runnerdoc, 2026-12-15)

> status: design, not built. Owner order 2026-12-15. Nobody has touched the lab Mac for this card. Deliverable 1 of 4; the others are the label check `tools/ci/runner_labels.py` (TASK-74574), the setup and remove scripts, and the YAML patch doc (TASK-74577).

Tags. V: read by the author on 2026-12-15 in the cited page or file. U: not verified. Every statement about the lab Mac itself is U unless it cites a repo file: nobody has looked at the machine for this card. Sources are the links `[Sn]` (list at the end). Names: "the lab Mac" is the machine, `RUNNER_HOST` its ssh alias (a parameter, never written down), `ghrunner` the new runner user, "the lab account" the existing macOS account that the lab tooling (`tools/labmac.sh`, labrun) uses, "the head box" the machine the coordinator runs on.

## Decisions for the owner

The coordinator relays these as one popup. Each has the default this doc assumes.

1. **Armed on demand, or always on?** Default: on demand. The runner exists only between "arm" and the end of one job (or a 3 h TTL). Between releases nothing is registered, so no workflow, fork PR or stolen token can reach the lab Mac. Cost: someone runs one arm command before a tag push or dispatch. A job that finds no runner waits in the queue up to 24 h, then is cancelled (V, [S9]); `ui-mac` is `continue-on-error`, so the release is not blocked (V, workflow line 816).
2. **Who mints the one-job runner config?** It needs a token with admin access to the repo (V, [S6]). Default: the coordinator, through the owner's existing `gh` login on the head box, never on the lab Mac. If that login lacks admin scope (U), the owner runs the arm command personally.
3. **Block the runner user from the LAN?** Default: yes, a pf rule that drops traffic from the `ghrunner` uid to private address ranges, except the DNS resolver. Whether pf `user` matching works on the lab Mac's macOS is U; if the verification step fails, the fallback is to accept the risk and record it, not to move the Mac to another VLAN (that would break the lab).
4. **Tighten the lab account's home to mode 0700?** Default: yes. New macOS users are in group `staff`; if the lab account's home is group-readable (U), `ghrunner` can read the lab's code, game data and anything not in a 0700 subfolder.
5. **LaunchDaemon or LaunchAgent?** Default: a root-owned LaunchDaemon that runs the job as `ghrunner` without a login session. The build is ad-hoc signed (`CODE_SIGN_IDENTITY = "-"` in `ui/macos/Runner.xcodeproj`, V), so it should need no keychain or GUI session (U until the first dry run). Fallback if `flutter build macos` fails headless: GitHub's own LaunchAgent (`svc.sh`) with auto-login of `ghrunner`, which costs a logged-in session on the console.

## 1. Why only `ui-mac`

- GitHub-hosted `macos-15` arm64 never gave `ui-mac` a runner: three cancellations after 15 minutes (owner, 2026-12-15; not rechecked).
- `ui-mac` holds no secret. Its token is `permissions: contents: read`, checkout uses `persist-credentials: false`, and it only uploads the artifact `didle-ui-mac` (V, `.github/workflows/didle-release.yml` lines 813 to 862). It has `continue-on-error: true` and `timeout-minutes: 45`, and no other job `needs:` it (V, lines 751 to 753).
- `mac-sign` and `sign` hold the Developer ID, notary and release signing secrets (environment `app-release`; V, lines 226 to 268 and 648 to 687). `draft` writes the release. `mac` produces the bundle that is signed into the manifest. A self-hosted machine that ran them would put those secrets, or the bytes they sign, on a box reachable by any writer. They stay on GitHub-hosted runners.
- `ffmpeg-mac` holds no secret but its binary ships inside the signed bundle (V, lines 864 to 866). It worked on hosted runners. Keep it there; one self-hosted job is the smallest surface.
- `ref`, `build`, `ui-linux` run on Ubuntu and need nothing from a Mac.
- `ci`, `pr-review`, `desktop-app` run on `pull_request`; `tester-image`, `app-release`, `didle-mac-bundle` are dispatch only (V, their `on:` blocks). None of them may name the runner. TASK-74574 enforces this: the tokens `labmac` and `self-hosted` are allowed only inside job `ui-mac` of `didle-release.yml`, and dynamic `runs-on` values are refused (V, `tools/ci/runner_labels.py` docstring on branch `agent/runnerlabels`).
- Labels: `runs-on: [self-hosted, macOS, ARM64, labmac]`. `self-hosted`, the OS and the architecture are default labels, and a runner must have all labels of the array to take the job (V, [S8]). `labmac` is the only custom label and is the one that matters.

## 2. Threat model

### What the label check does not stop

The check runs in CI on main and on PRs. It cannot stop code that runs before or outside it:
- A `push` event runs the workflow file of the pushed commit (V, [S5]). Anyone with write access can push a branch whose new workflow says `runs-on: [self-hosted, labmac]`.
- `workflow_dispatch` runs the workflow file at the branch or tag chosen at dispatch time, and only needs the file to exist on the default branch (V, [S5]). A writer can dispatch `didle-release` from a branch where any job, or any step of `ui-mac`, is changed.
- A fork PR runs the PR's own workflow files once approved. Approval is "all external contributors": every fork PR from a non-collaborator waits for a person with write access (V, [S4]; setting applied by the coordinator, not rechecked). GitHub says to check changes under `.github/workflows/` before approving (V, [S3]).

So the real boundary is: **anyone with write access, and any fork PR that a writer approves, can run arbitrary code as `ghrunner` while the runner is armed.** GitHub says self-hosted runners "should almost never be used for public repositories" and can be "persistently compromised by untrusted code" (V, [S1]). The design accepts the first by keeping the runner offline by default, and answers the second with a clean user and a wiped home every time.

### Attackers

| Attacker | Path to the runner | Gate today |
|---|---|---|
| Fork PR author | PR edits a workflow to name `labmac` | A writer must approve the run (V, [S3], [S4]); runner must be armed at that moment |
| Collaborator, or a stolen collaborator token with write | Pushes a branch with a workflow on `labmac`; pushes a `didle-v*` tag; dispatches `didle-release` with a `ref` of any branch or 40-hex commit (V, workflow lines 26 to 29 and 71 to 83) | None beyond write access. Runner must be armed |
| Malicious pub or CocoaPods dependency | Runs in `pub get` or `pod install` inside `ui-mac` | `pubspec.lock` hash and `pub get --enforce-lockfile` (V, `tools/ui-ci-check.sh`); pods are not hash-verified (V, `docs/ui-build.md` line 71) |
| Compromised action | `actions/checkout`, `actions/upload-artifact` | Pinned by full commit SHA (V, workflow lines 822, 858) |
| Compromised Flutter repo | `git clone -b <tag>` | Commit checked against `release/ui-pins.json` (V, workflow line 831 and `tools/ui-ci-check.sh`) |

Who has write access today is U (the doc does not list people).

### Assets

- **LAN position of the lab Mac.** The other lab machines and every unauthenticated service on the home network are reachable from it (U which ones). This is the main asset.
- **SSH keys and agent.** The lab account holds keys that reach other lab machines (U). `ghrunner` must have none and must not reach the lab account's agent socket.
- **The lab's own work.** The lab account's home holds the lab mirror, engine binaries and the game data files used by the Proving Ground (V, `docs/process/mac-lab.md` and `docs/process/drain-on-mac-feasibility-2026-12-11.md`). Running soak jobs must not be disturbed.
- **Signing secrets.** Developer ID certificate, notary key, release key. They are NOT on the runner and never will be: they live in GitHub environment `app-release` used only by hosted jobs (V, workflow).
- **The repo token.** The job's `GITHUB_TOKEN` is read-only `contents` (V, workflow line 819-820; default workflow token read-only, set by the coordinator, not rechecked). On a public repo it is worth little. The job also holds a run-scoped token for artifact upload (U exact scope).
- **Integrity of `didle-ui-mac`.** Today nothing ships it (V, workflow line 752-753: "a later card"). Once a later card puts it into the archives, `mac-sign` would sign whatever `ui-mac` produced. A tainted runner then means a signed, tainted app.
- **Files of other macOS users**, and the machine's admin rights.

### Blast radius, written out

If code runs as `ghrunner` (all of this is the design's target state; none of it is verified):
- It can: read and write `ghrunner`'s home and the shared world-writable places (`/tmp` and the macOS shared users folder); use CPU, disk and network for up to the job timeout plus the arm TTL; make outbound HTTPS anywhere; upload a tainted `didle-ui-mac` artifact for that run; read the read-only `GITHUB_TOKEN`; read any file of another user that is world- or `staff`-readable.
- It cannot (by design): read the lab account's 0700 home or its ssh keys; use sudo (standard user, not in `admin`); read secrets (none are passed to `ui-mac`); write the runner's root-owned wrapper, LaunchDaemon plist or pinned tools; survive to the next run (home wiped, all `ghrunner` processes killed by root after every job); reach private LAN addresses if decision 3 holds.
- Residual, accepted: a local privilege escalation bug in macOS would give root. Outbound internet is open (needed for GitHub, pub.dev, CocoaPods, the Flutter clone). Without the pf rule (decision 3), the LAN is reachable.

## 3. Design decisions

### 3.1 Ephemeral, armed on demand (recommended) vs persistent

- **Recommended: one-job just-in-time runner, armed per release run.** The coordinator calls `POST /repos/{owner}/{repo}/actions/runners/generate-jitconfig` with labels `macOS, ARM64, labmac` (V, [S6]: body `name`, `runner_group_id`, `labels`; needs admin access). Whether the JIT runner also gets `self-hosted` automatically is U; the setup script passes it explicitly if the API accepts it. The returned `encoded_jit_config` is passed to `run.sh` (the runner's `run` command takes `jitconfig`, V, [S10]). A JIT runner does "at most one job before being automatically removed" (V, [S1]).
- **Why not persistent.** A persistent runner is always reachable, keeps its credentials on disk, and a job can change its own runner directory and wait for the next job (V, [S1] on persistent compromise). It would also be reachable by every approved fork PR at any time.
- **Why not ephemeral with re-registration by a launchd loop.** `config.sh --ephemeral` needs a fresh registration token per job; the token lasts one hour and needs repo admin (V, [S6], [S7]). A loop on the lab Mac would need an admin-scoped token stored on the lab Mac, which is worse than anything the runner protects. Minting stays on the head box.
- **Not armed, nothing runs.** A tag push or dispatch while disarmed leaves `ui-mac` queued for up to 24 h, then cancelled (V, [S9]); the rest of the release runs as today.
- **Arm TTL 3 h.** If no job arrives, the wrapper kills the runner. GitHub removes an ephemeral runner that has not connected for more than 1 day (V, [S11]); the remove script deletes it at once through `DELETE /repos/{owner}/{repo}/actions/runners/{runner_id}` (V, [S6]).

### 3.2 Runner groups and label scope

- Runner groups that restrict runners to repositories or workflows are an organization feature (V, [S2]: "Organization owners using the GitHub Team plan can create additional organization-level runner groups"). This repo is under a personal account (V, `git remote`), so the runner is repository-level in the default group (V, [S2] default group; [S7] "to add a self-hosted runner to a user repository, you must be the repository owner"). No group boundary is available; the label, the label check and arming on demand replace it.
- Labels are chosen at mint time only; the job can not change them.

### 3.3 Dedicated standard user `ghrunner`

- Created by the owner with `sysadminctl -addUser ghrunner` as a standard user (no `-admin`), no password login wanted (U exact flags; the setup card checks `sysadminctl` help on the lab Mac).
- No ssh keys, no `authorized_keys` (nobody logs in as `ghrunner`), no keychain items, no Apple ID, not in `admin`, no sudoers entry, not in the `com.apple.access_ssh` group.
- Home wiped and recreated from an empty skeleton by root before and after every job. This also drops the pub cache, CocoaPods cache and Xcode DerivedData, so every run downloads them again: slower, but no cache to poison.
- Other users' homes: the setup script reports their modes; tightening the lab account's home to 0700 is owner decision 4.

### 3.4 launchd: root LaunchDaemon that runs the job as `ghrunner`

- GitHub's `svc.sh` on macOS installs a LaunchAgent in the user's own `Library/LaunchAgents` folder and refuses to run with sudo (V, [S12]). A LaunchAgent lives in that user's session and the user can rewrite it, so a job could edit its own service.
- Recommended: one LaunchDaemon in `/Library/LaunchDaemons`, root-owned, whose root-owned wrapper (`/usr/local/libexec/ghrunner/`, mode 0755, not writable by `ghrunner`) does one cycle per arm:
  1. Wait for an arm file in a spool directory owned by the lab account, mode 0700 (`ghrunner` cannot read it). The daemon watches it (`WatchPaths`).
  2. Read the JIT config from the file, delete the file.
  3. Kill any `ghrunner` process, wipe and recreate `ghrunner`'s home, unpack the pinned runner tarball after checking its SHA-256.
  4. Start `run.sh` as `ghrunner` with the JIT config in the environment variable `ACTIONS_RUNNER_INPUT_JITCONFIG`, not on the command line. The runner reads `ACTIONS_RUNNER_INPUT_<arg>` variables and removes them from its environment (V, [S10]; exact casing of the name U). The config then never appears in `ps`, on disk after step 2, or in a log.
  5. When `run.sh` exits or the TTL (3 h) ends: kill every `ghrunner` process, wipe the home, append one line (time, runner name, exit code, no token) to a root-owned log.
- Cleanup is done by root after the job, not by the runner's job hooks (`ACTIONS_RUNNER_HOOK_JOB_COMPLETED`): hooks run as the runner's own account (V, [S13]), so a hostile job could disable them.
- Headless risk: `flutter build macos` and `pod install` with no login session are U (decision 5).

### 3.5 LAN egress

- macOS's application firewall filters inbound only (U). Egress per user needs pf. Recommended: a pf anchor loaded by the LaunchDaemon that blocks `user ghrunner` to the RFC 1918 private ranges, link-local and the IPv6 private ranges, except the DNS resolver. Feasibility U (decision 3).
- Outbound HTTPS to the internet stays open; the runner needs port 443 to `github.com`, `api.github.com`, `*.actions.githubusercontent.com` and others (V, [S14]), plus pub.dev, the CocoaPods CDN and the Flutter repo.

### 3.6 Tool pins and updates

- **Runner.** Pinned version and SHA-256 in `tools/lab-mac-runner-setup.sh`; GitHub's release notes list a SHA-256 per package (V, [S15]: latest on 2026-12-15 is v2.339.0, `actions-runner-osx-arm64-2.339.0.tar.gz`). The runner updates itself by default when a job is assigned; with updates disabled it must be updated within 63 days or it gets no jobs (V, [S14]). Whether a JIT runner can disable updates is U. Either way the wrapper unpacks the pinned tarball each arm, so a self-update never persists. Bump the pin at least monthly (a card, the coordinator queues it).
- **Xcode 27.1.** Installed and kept by the owner (U current state). No automatic updates. License and first-launch steps done once by the owner as admin (U whether done).
- **Flutter.** Cloned per job at the tag of `ui/.flutter-version` (3.50.3) and checked against `release/ui-pins.json` (V, workflow and `tools/ui-ci-check.sh`). Nothing to keep on the Mac.
- **CocoaPods.** The job's fallback `brew install cocoapods` (V, line 835) must not run on the lab Mac: `ghrunner` cannot write the Homebrew prefix (U) and should not install software. The setup script installs a pinned CocoaPods into a root-owned, read-only prefix and the wrapper puts it on `PATH`. The YAML patch replaces the fallback with a hard failure on `labmac`. Which version: the lab needed 1.11.3 with pinned gems (V, `docs/ui-build.md` line 65); the setup card decides.
- **Ruby, git, python3.** From macOS or the owner's existing install (U).

### 3.7 Concurrency

- One JIT config means one job. The wrapper keeps a lock: a second arm while one is live is refused.
- The runner shares CPU with the lab's soak and Proving Ground jobs. Rule for the coordinator: arm only when `tools/labmac.sh status` shows no measured run, or accept that the measured run is marked disturbed. Disk: a run needs several GB (Flutter SDK, DerivedData, Pods); the Mac had 9.8 GiB free on 2026-12-11 (U today; from `docs/process/coordinator-handoff-2026-12-11.md`, not rechecked). The arm step refuses below a floor (20 GB proposed, U whether enough).

### 3.8 Offline switch and removal

- **Stop now, from the head box (coordinator, no root):** `tools/lab-mac-runner-remove.sh --disarm RUNNER_HOST` deletes a pending arm file, drops a stop file the wrapper reacts to (kill, wipe), and deletes any `labmac` runner through the API. Expected: `gh api repos/{owner}/{repo}/actions/runners` lists no `labmac` runner.
- **Stop now, from GitHub (owner or coordinator):** set the repository variable `DIDLE_UI_MAC` to anything but `true`; `ui-mac` is then skipped (V, workflow line 815). This also skips `ffmpeg-mac` (V, line 869).
- **Remove for good (owner, root, on the lab Mac):** `sudo bash tools/lab-mac-runner-remove.sh --purge` boots out and deletes the LaunchDaemon, the wrapper, the pf anchor, the pinned tools and the spool, then `sysadminctl -deleteUser ghrunner`. The YAML goes back to `macos-15` through a PR.

### 3.9 Token handling

- The admin-scoped token that mints JIT configs stays on the head box in the owner's `gh` login (decision 2). It is never sent to the lab Mac.
- The JIT config travels over ssh on stdin into the 0700 spool (`umask 077`), never as an argument, never echoed. The scripts run with `set +x` around it. The config is single use: once the runner has taken a job, or the 1-day cleanup has run, it is worthless (V, [S1], [S11]).
- No registration token, PAT or GitHub App key is stored on the lab Mac.

## 4. Out of scope

- Moving `mac`, `mac-sign`, `sign`, `draft`, `ffmpeg-mac` or any CI job to the lab Mac.
- Putting `didle-ui-mac` into the shipped archives (a later card; it should then require a run from a tag the owner pushed).
- Network redesign (VLANs, router rules).
- An org or a GitHub plan change to get runner groups.
- Autoscaling, a second runner, the second Mac mini.
- Applying anything: `.github/workflows/*.yml`, repository variables and settings are the owner's (lane rule).

## 5. Steps, in order

Deliverables of the next cards (planned names): `tools/lab-mac-runner-setup.sh` (modes `install`, root, run by the owner; `arm`, run by the coordinator from the head box), `tools/lab-mac-runner-remove.sh` (`--disarm`, `--purge`), `tools/lab-mac-runner-setup_test.sh` (offline shell test with a fake `ssh` and fake `gh`), `docs/process/lab-mac-runner-yaml-patch.md` (TASK-74577: the exact YAML text for the owner).

**Owner only**
1. Answer the five decisions at the top.
2. On the lab Mac, as admin: `sudo sysadminctl -addUser ghrunner` as a standard user (exact flags from the setup card). Expected: `id ghrunner` shows no `admin` group.
3. Confirm Xcode 27.1 is selected and its license accepted (`xcode-select -p`, `xcodebuild -version`). Expected: version 27.1.
4. Run the root part: `sudo bash tools/lab-mac-runner-setup.sh install` (after the coordinator has copied the script and you have read it). Expected: one line per item ok: daemon loaded, wrapper root-owned, pf anchor loaded, CocoaPods pinned, home modes reported.
5. Apply the YAML patch from `docs/process/lab-mac-runner-yaml-patch.md` through a PR (only `ui-mac`: `runs-on`, the CocoaPods line). Expected: `python3 -I tools/ci/runner_labels.py` prints `ok`.
6. GitHub side: confirm fork PR approval is "all external contributors" and the default workflow token is read-only (both set by the coordinator; one look). Expected: Settings > Actions shows both.

**Coordinator**
7. Copy the scripts to the lab Mac's lab account (no root) for step 4.
8. Before each release run: `tools/lab-mac-runner-setup.sh arm RUNNER_HOST`. Expected: one runner named `labmac-<time>` online in the repo's runner list, labels including `labmac`.
9. First run: dispatch `didle-release` with `dry_run: true` and `DIDLE_UI_MAC=true` set by the owner (dispatch stays with the coordinator and owner).

**Verification after setup (each with the expected observable)**
10. `ui-mac` log header names the self-hosted runner `labmac-<time>`, and the job ends green with artifact `didle-ui-mac`.
11. After the job the runner list has no `labmac` runner (JIT removed itself, V [S1]).
12. On the lab Mac, `ps -U ghrunner` is empty and `ghrunner`'s home is the empty skeleton.
13. As `ghrunner` (a test step in the dry run branch, never merged): `ls` of the lab account's home fails with "Permission denied"; a TCP connect to a private LAN address times out (if decision 3); `sudo -n true` fails.
14. The wrapper log has one line for the run and no token text (`grep -c` of the JIT prefix is 0).
15. `tools/lab-mac-runner-remove.sh --disarm RUNNER_HOST` with nothing armed exits 0 and changes nothing.

## Sources

| Id | URL | What was read (2026-12-15) |
|---|---|---|
| S1 | https://docs.github.com/en/actions/reference/security/secure-use | V: self-hosted runners on public repos, persistent compromise, JIT one job, runner groups, token least privilege |
| S2 | https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/manage-access | V: runner groups for organizations, default group |
| S3 | https://docs.github.com/en/actions/how-tos/manage-workflow-runs/approve-runs-from-forks | V: approval of fork runs, check `.github/workflows/` |
| S4 | https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository | V: approval options, read-only default token, `pull_request_target` always runs (no workflow here uses it, V grep) |
| S5 | https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows | V: `push` uses the tip commit, `workflow_dispatch` uses the chosen ref, fork PR token read-only and no secrets |
| S6 | https://docs.github.com/en/rest/actions/self-hosted-runners | V: generate-jitconfig, registration token 1 h, delete runner, admin access |
| S7 | https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/add-runners | V: user repo runner needs the repo owner, token 1 h |
| S8 | https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/use-in-a-workflow | V: default labels, all labels must match |
| S9 | https://docs.github.com/en/actions/reference/limits | V: self-hosted queue 24 h, job 5 days |
| S10 | https://github.com/actions/runner/blob/main/src/Runner.Listener/CommandSettings.cs and `src/Runner.Common/Constants.cs` | V (source): `ACTIONS_RUNNER_INPUT_` env args, `jitconfig` for `run` |
| S11 | https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/remove-runners | V: auto removal 14 days, ephemeral 1 day, force remove |
| S12 | https://github.com/actions/runner/blob/main/src/Misc/layoutbin/darwin.svc.sh.template | V (source): LaunchAgent in the user's Library, refuses sudo |
| S13 | https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/run-scripts | V: job hook variables, run as the runner's account |
| S14 | https://docs.github.com/en/actions/reference/runners/self-hosted-runners | V: outbound 443 and domains, auto update, 63 days, macOS 11+ ARM64 |
| S15 | https://github.com/actions/runner/releases/latest | V: v2.339.0, SHA-256 per package in the notes |

[S1]: https://docs.github.com/en/actions/reference/security/secure-use
[S2]: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/manage-access
[S3]: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/approve-runs-from-forks
[S4]: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository
[S5]: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
[S6]: https://docs.github.com/en/rest/actions/self-hosted-runners
[S7]: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/add-runners
[S8]: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/use-in-a-workflow
[S9]: https://docs.github.com/en/actions/reference/limits
[S10]: https://github.com/actions/runner/blob/main/src/Runner.Listener/CommandSettings.cs
[S11]: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/remove-runners
[S12]: https://github.com/actions/runner/blob/main/src/Misc/layoutbin/darwin.svc.sh.template
[S13]: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/run-scripts
[S14]: https://docs.github.com/en/actions/reference/runners/self-hosted-runners
[S15]: https://github.com/actions/runner/releases/latest
