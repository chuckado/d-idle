# Lab Mac self-hosted runner for the `ui-mac` job: design and threat model (card runnerdoc, 2026-12-15)

> status: design decided (owner, 2026-12-15, all defaults); scripts built and tested offline (card runnerscripts, TASK-74579), hardened after an independent review (card runnerharden, TASK-74581), NOT run on the lab Mac. Deliverable 1 of 4; the others are the label check `tools/ci/runner_labels.py` (TASK-74574), the setup and remove scripts (section 6), and the YAML patch doc (TASK-74577).

> What runs today is the quick runner, not the hardened scripts: see "What actually runs today" after the owner decisions.

Tags. V: read by the author on 2026-12-15 in the cited page or file. U: not verified. Every statement about the lab Mac itself is U unless it cites a repo file: nobody has looked at the machine for this card. Sources are the links `[Sn]` (list at the end). Names: "the lab Mac" is the machine, `RUNNER_HOST` its ssh alias (a parameter, never written down), `ghrunner` the new runner user, "the lab account" the existing macOS account that the lab tooling (`tools/labmac.sh`, labrun) uses, "the head box" the machine the coordinator runs on.

## Decisions for the owner: DECIDED (owner, 2026-12-15, all defaults)

The owner chose the default of all five on 2026-12-15. The text below is kept as the reasoning; the fallbacks still apply if a U item fails on the Mac.

1. **Armed on demand, or always on?** DECIDED: on demand. The runner exists only between "arm" and the end of one job (or a 3 h TTL). Between releases nothing is registered, so no workflow, fork PR or stolen token can reach the lab Mac. Cost: someone runs one arm command before a tag push or dispatch. A job that finds no runner waits in the queue up to 24 h, then is cancelled (V, [S9]); `ui-mac` is `continue-on-error`, so the release is not blocked (V, workflow line 816).
2. **Who mints the one-job runner config?** It needs a token with admin access to the repo (V, [S6]). DECIDED: the coordinator, through the owner's existing `gh` login on the head box, never on the lab Mac. If that login lacks admin scope (U), the owner runs the arm command personally.
3. **Block the runner user from the LAN?** DECIDED: yes, a pf rule that drops traffic from the `ghrunner` uid to private address ranges, except the DNS resolver. Whether pf `user` matching works on the lab Mac's macOS is U; if the verification step fails, the fallback is to accept the risk and record it, not to move the Mac to another VLAN (that would break the lab).
4. **Tighten the lab account's home to mode 0700?** DECIDED: yes (`install --tighten-lab-home LAB_USER`). New macOS users are in group `staff`; if the lab account's home is group-readable (U), `ghrunner` can read the lab's code, game data and anything not in a 0700 subfolder.
5. **LaunchDaemon or LaunchAgent?** DECIDED: a root-owned LaunchDaemon that runs the job as `ghrunner` without a login session. The build is ad-hoc signed (`CODE_SIGN_IDENTITY = "-"` in `ui/macos/Runner.xcodeproj`, V), so it should need no keychain or GUI session (U until the first dry run). Fallback if `flutter build macos` fails headless: GitHub's own LaunchAgent (`svc.sh`) with auto-login of `ghrunner`, which costs a logged-in session on the console.

## What actually runs today

Reported by the coordinator on 2026-12-15, who did the setup; not VERIFIED LIVE by the author of this section (U). The 0.1.10 release `ui-mac` job ran on the lab Mac with a quick runner, not the hardened scripts (section 6): dry run 12 showed the UI is in the tars, and tag `didle-v0.1.10` run 49714446105 used it. The hardened scripts (`tools/lab-mac-runner-setup.sh`, `tools/lab-mac-runner-remove.sh`) remain the upgrade path, after a second independent review pass.

What is set up (reported):
- Standard user `ghrunner`; runner v2.339.0, archive sha256-pinned; label `labmac`.
- CocoaPods 1.11.3 installed in that user's gem directory.
- Started by hand with `PATH=~ghrunner/.gem/bin:/usr/bin:/bin:/usr/sbin:/sbin` and `GEM_HOME=~ghrunner/.gem`.
- Persistent (not ephemeral). No pf rule, no JIT config. The lab account's home was tightened to 0700 (decision 4 above).

What the quick path lacks against the threat model (section 2, designs in sections 3.1 and 3.5): it is not ephemeral and not armed on demand, so a registered runner waits between releases; it has no JIT config (3.9); it has no pf block of the LAN (3.5); and it is not a LaunchDaemon (3.4). Treat the lab Mac as exposed to anything that can target the `labmac` label until the hardened path replaces it.

Start, stop, check, restart (all by hand; the exact commands are in the next section, reported):
- After a lab Mac reboot the runner is gone; start it again by hand. A LaunchDaemon that does this is the card `runnerlaunchd`: proposal `docs/process/lab-mac-runner-launchd.md`, script `tools/lab-mac-runner-launchd.sh` (offline tests only, not run on the Mac).

### Exact commands used today (reported)

Reported by the coordinator on 2026-12-15 and run by the owner on the lab Mac; the author did not run them (U here, V by the reporter). Owner commands may use `pkill`; agents may not.
- Stop: `sudo pkill -u ghrunner -f 'Runner.Listener|run.sh'`
- Start or restart, from any directory (the leading `cd /` is needed because the lab account's home is 0700):
  `cd / && sudo pkill -u ghrunner -f 'Runner.Listener|run.sh'; sudo -u ghrunner -H env PATH=<ghrunner home>/.gem/bin:/usr/bin:/bin:/usr/sbin:/sbin GEM_HOME=<ghrunner home>/.gem LANG=en_US.UTF-8 bash -c 'cd ~/actions-runner && (trap "" HUP; ./run.sh > run.log 2>&1 < /dev/null &); sleep 8; tail -n 4 run.log'`
  `<ghrunner home>` is the runner user's home folder (`/Users` plus the user name; written as a placeholder because the leak check rejects home paths). It printed "Listening for Jobs".
- Check, head box: `gh api repos/<owner>/<repo>/actions/runners --jq '.runners[]|"\(.name) \(.status) busy=\(.busy)"'` (listed `labmac-1 online`). On the lab Mac: `ps -u ghrunner -o pid,etime,command | grep Runner.Listener`.
- Install recipe: `sysadminctl` creates user `ghrunner` (then `createhomedir`, or `mkdir` and `chown`, because `-home` does not create the directory), home 0700, not admin, no `.ssh`. Runner archive `actions-runner-osx-arm64-2.339.0.tar.gz`, sha256 `663c02b9a236af59c56083952e19e0e8a92db6118f6dd6bb57f65bb40085d1a0`, unpacked in `~ghrunner/actions-runner`. CocoaPods 1.11.3 with ffi 1.15.5, nap 1.1.1, zeitwerk 2.6.18, i18n 1.14.8 through `/usr/bin/gem` into `~ghrunner/.gem`. Registration: `./config.sh --unattended --replace --url <repo url> --token <1-hour registration token> --labels labmac --name labmac-1 --work _work`, the token from `gh api -X POST repos/<owner>/<repo>/actions/runners/registration-token`. Then the `.path` and `.env` files were written (contents not captured, U).

Incidents on 2026-12-15 (reported):
1. `nohup` without a console fails on macOS. Use a subshell with `trap '' HUP`.
2. `sysadminctl -home` does not create the home directory. Create it yourself.
3. A 0700 lab-account home breaks `sudo -u ghrunner ...` run from inside it. `cd /` first.

## 1. Why only `ui-mac`

- GitHub-hosted `macos-15` arm64 never gave `ui-mac` a runner: three cancellations after 15 minutes (owner, 2026-12-15; not rechecked).
- `ui-mac` holds no secret. Its token is `permissions: contents: read`, checkout uses `persist-credentials: false`, and it only uploads the artifact `didle-ui-mac` (V, `.github/workflows/didle-release.yml` lines 813 to 862). It has `continue-on-error: true` and `timeout-minutes: 45`, and no other job `needs:` it (V, lines 751 to 753).
- `mac-sign` and `sign` hold the Developer ID, notary and release signing secrets (environment `app-release`; V, lines 226 to 268 and 648 to 687). `draft` writes the release. `mac` produces the bundle that is signed into the manifest. A self-hosted machine that ran them would put those secrets, or the bytes they sign, on a box reachable by any writer. They stay on GitHub-hosted runners.
- `ffmpeg-mac` holds no secret but its binary ships inside the signed bundle (V, lines 864 to 866). It worked on hosted runners. Keep it there; one self-hosted job is the smallest surface.
- `ref`, `build`, `ui-linux` run on Ubuntu and need nothing from a Mac.
- `ci`, `pr-review`, `desktop-app` run on `pull_request`; `tester-image`, `app-release`, `didle-mac-bundle` are dispatch only (V, their `on:` blocks). None of them may name the runner. TASK-74574 enforces this: the tokens `labmac` and `self-hosted` are allowed only inside job `ui-mac` of `didle-release.yml`, and dynamic `runs-on` values are refused (V, `tools/ci/runner_labels.py` docstring on branch `agent/runnerlabels`).
- Labels: `runs-on: [self-hosted, labmac]`. A runner must have all labels of the array to take the job (V, [S8]). The runner is minted with the custom labels `labmac` and `self-hosted` only, never `macOS` or `ARM64`: GitHub adds the default labels itself (U whether it does so for a JIT runner), and a `runs-on: macOS` or `runs-on: ARM64` elsewhere must not match through a label we added. `tools/ci/runner_labels.py` also rejects a bare `macOS` or `ARM64` in `runs-on` or a matrix outside job `ui-mac` (hosted names such as `macos-15` pass). U: if GitHub does add `macOS` and `ARM64` to the JIT runner, a bare `runs-on: macOS` in a job could still reach it; the check is what blocks that.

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
- It can: read and write `ghrunner`'s home and the shared world-writable places (`/private/tmp`, `/private/var/tmp`, the macOS shared users folder, its own `/var/folders` temp and cache dirs); use CPU, disk and network for up to the job timeout plus the arm TTL (bounded by `ulimit -u` and `ulimit -f` for the runner process and a free-disk floor the wrapper polls, all U values); make outbound HTTPS anywhere; upload a tainted `didle-ui-mac` artifact for that run; read the read-only `GITHUB_TOKEN`; read any file of another user that is world- or `staff`-readable.
- It tries, and the per-job cleanup removes: a crontab entry (`ghrunner` is in `cron.deny` and root runs `crontab -u ghrunner -r`), a `launchctl submit` or other user-domain launchd job (root runs `launchctl bootout user/UID`, U on macOS), files left in its `DARWIN_USER_DIR` parent (`/var/folders/xx/yyyy`, which holds the `T` and `C` dirs and the clang module cache), and files it owns in `/private/tmp`, `/private/var/tmp` and the shared users folder (`find -user UID -delete`, one filesystem, never root). All of this is U until the Mac has run it. What this list does not cover is not covered: anything else a standard user can write (for example a world-writable folder outside those three) survives, and so would any persistence written into a place root itself later executes.
- It cannot (by design): read the lab account's 0700 home or its ssh keys; use sudo (standard user, not in `admin`); read secrets (none are passed to `ui-mac`); write the runner's root-owned wrapper, LaunchDaemon plist or pinned tools; reach private LAN addresses if decision 3 holds. Surviving to the next run is not ruled out by the design alone: the cleanup above is the control, and a kill or wipe failure is a taint (section 3.4) that stops the next job.
- Residual, accepted: a local privilege escalation bug in macOS would give root. Outbound internet is open (needed for GitHub, pub.dev, CocoaPods, the Flutter clone). Without the pf rule (decision 3), the LAN is reachable.

## 3. Design decisions

### 3.1 Ephemeral, armed on demand (recommended) vs persistent

- **Recommended: one-job just-in-time runner, armed per release run.** The coordinator calls `POST /repos/{owner}/{repo}/actions/runners/generate-jitconfig` with the labels `self-hosted` and `labmac` only (V, [S6]: body `name`, `runner_group_id`, `labels`; needs admin access). Whether the JIT runner also gets `self-hosted` or the default OS and architecture labels automatically is U; the script passes `self-hosted` explicitly and retries with `labmac` alone if the API refuses it. `macOS` and `ARM64` are never requested (section 1). The returned `encoded_jit_config` is passed to `run.sh` (the runner's `run` command takes `jitconfig`, V, [S10]). A JIT runner does "at most one job before being automatically removed" (V, [S1]).
- **Why not persistent.** A persistent runner is always reachable, keeps its credentials on disk, and a job can change its own runner directory and wait for the next job (V, [S1] on persistent compromise). It would also be reachable by every approved fork PR at any time.
- **Why not ephemeral with re-registration by a launchd loop.** `config.sh --ephemeral` needs a fresh registration token per job; the token lasts one hour and needs repo admin (V, [S6], [S7]). A loop on the lab Mac would need an admin-scoped token stored on the lab Mac, which is worse than anything the runner protects. Minting stays on the head box.
- **Not armed, nothing runs.** A tag push or dispatch while disarmed leaves `ui-mac` queued for up to 24 h, then cancelled (V, [S9]); the rest of the release runs as today.
- **Arm TTL 3 h.** If no job arrives, the wrapper kills the runner. GitHub removes an ephemeral runner that has not connected for more than 1 day (V, [S11]); the remove script deletes it at once through `DELETE /repos/{owner}/{repo}/actions/runners/{runner_id}` (V, [S6]).

### 3.2 Runner groups and label scope

- Runner groups that restrict runners to repositories or workflows are an organization feature (V, [S2]: "Organization owners using the GitHub Team plan can create additional organization-level runner groups"). This repo is under a personal account (V, `git remote`), so the runner is repository-level in the default group (V, [S2] default group; [S7] "to add a self-hosted runner to a user repository, you must be the repository owner"). No group boundary is available; the label, the label check and arming on demand replace it.
- Labels are chosen at mint time only; the job can not change them.

### 3.3 Dedicated standard user `ghrunner`

- Created by the owner with `sysadminctl -addUser ghrunner` as a standard user (no `-admin`), no password login wanted (U exact flags; read `sysadminctl` help on the lab Mac). The setup script does not create it: `install` checks that it exists, has a uid other than 0, is not in `admin`, and that `dscl` gives its home as the Users folder entry `ghrunner`, and stops otherwise.
- No ssh keys, no `authorized_keys` (nobody logs in as `ghrunner`), no keychain items, no Apple ID, not in `admin`, no sudoers entry, not in the `com.apple.access_ssh` group.
- Home wiped and recreated from an empty skeleton by root before and after every job. This also drops the pub cache, CocoaPods cache and Xcode DerivedData, so every run downloads them again. The per-user temp and cache dirs under `/var/folders` and the files the user owns in the shared temp places are emptied too (section 3.4); the wipe covers the places listed there, not every place on the disk.
- Other users' homes: `install` reports the mode of every home in the Users folder and flags the ones others can read or search; `--tighten-lab-home LAB_USER` sets the lab account's home to 0700 (decision 4).

### 3.4 launchd: root LaunchDaemon that runs the job as `ghrunner`

- GitHub's `svc.sh` on macOS installs a LaunchAgent in the user's own `Library/LaunchAgents` folder and refuses to run with sudo (V, [S12]). A LaunchAgent lives in that user's session and the user can rewrite it, so a job could edit its own service.
- Recommended: one LaunchDaemon in `/Library/LaunchDaemons`, root-owned, whose root-owned wrapper (`/usr/local/libexec/ghrunner/`, mode 0755, not writable by `ghrunner`) does one cycle per arm:
  1. Wait for an arm file in a spool directory owned by the lab account, mode 0700 (`ghrunner` cannot read it). The daemon watches it (`WatchPaths`). The file has two lines: the runner name and the JIT config.
  2. Refuse a symlink, a non-regular file, a file not owned by the lab account or over 64 KiB. Read the name and the JIT config, delete the file.
  3. Refuse if a taint file exists. Check the pf anchor (section 3.5). Kill any `ghrunner` process, drop its persistence outside the home (cron, launchd user domain, `DARWIN_USER_DIR` parent, files in the shared temp places), wipe and recreate `ghrunner`'s home (refused when `mount` lists a mount point at or under the home; `rm -rf` does not cross mounts), unpack the pinned runner tarball after checking its SHA-256.
  4. Start `run.sh` as `ghrunner` with the JIT config in the environment variable `ACTIONS_RUNNER_INPUT_JITCONFIG`, not on the command line. The wrapper pipes the config on stdin to its own `runjob` step (run through `sudo -H -u ghrunner`), which exports the variable and `exec`s `run.sh`; no `sudo` environment policy is involved. The runner reads `ACTIONS_RUNNER_INPUT_<arg>` variables and removes them from its environment (V, [S10]; exact casing of the name U). The config never appears in the command line, on disk after step 2, or in a log. It does sit in the process environment of `run.sh` until the runner removes it: `ps -E` shows the environment of processes of the same uid, so a job step running as `ghrunner` could in principle read it in that window. The risk is low because the JIT config is single use (the job that read it already holds the runner) and the runner removes the variable at start (V, [S10]); do not describe this as hidden from the job.
  5. When `run.sh` exits, the TTL (3 h) ends, free disk falls below the floor (`DISK_FLOOR_GB`, U) or the stop file appears: kill every `ghrunner` process, drop the persistence and wipe the home as in step 3, append one line (time, runner name, exit code or `ttl`/`disk`/`stopped`, pf state, `procs=ok|survived`, no token) to a root-owned log.
  - **Taint.** If SIGKILL rounds leave a `ghrunner` process alive, or the wipe is refused or fails, the wrapper writes `/usr/local/var/ghrunner/taint` (root-owned). While it exists the wrapper refuses every job (and deletes a pending arm file) and `arm` refuses before minting. The owner clears it on the lab Mac, after looking at `ps -U ghrunner` and `mount`: `sudo bash /usr/local/libexec/ghrunner/lab-mac-runner-setup.sh clear-taint --yes`. That command removes the taint only when the kill and the wipe now succeed; without `--yes` it prints the plan and exits 3.
  - **Lock.** The lock file holds the wrapper pid and the boot time (`kern.boottime`); a lock from another boot is stale even if its pid is alive again, so cleanup is not skipped forever after a reboot.
  - **Process limits.** `runjob` sets `ulimit -u` (1500) and `ulimit -f` (20 GiB per file) before `run.sh`, so a fork bomb or a runaway file cannot starve the lab's soak jobs. The values are U; the first Flutter build may need a higher process limit. The limits do not cap total disk use: the wrapper polls free space instead and stops the job below the floor.
- The per-job wipe is part of the installed design and is not interactive (no `--yes`): it goes through the same guarded function as every other delete (section 6).
- Cleanup is done by root after the job, not by the runner's job hooks (`ACTIONS_RUNNER_HOOK_JOB_COMPLETED`): hooks run as the runner's own account (V, [S13]), so a hostile job could disable them.
- Headless risk: `flutter build macos` and `pod install` with no login session are U (decision 5).

### 3.5 LAN egress

- macOS's application firewall filters inbound only (U). Egress per user needs pf. Recommended: a pf anchor loaded by the LaunchDaemon that blocks `user ghrunner` to the RFC 1918 private ranges, link-local and the IPv6 private ranges, except the DNS resolver. Feasibility U (decision 3).
- Built: anchor file `/etc/pf.anchors/labmac.ghrunner`, loaded into `com.apple/labmac.ghrunner` (U: relies on the `anchor "com.apple/*"` line of the stock `pf.conf`) at install and again at the start of every cycle, so a reboot does not drop it. Rules are TCP and UDP only (pf matches `user` on sockets). The DNS exception is the first `nameserver` of `scutil --dns`, or `--dns IP`.
- **Fail closed.** `install` stores `pf_required=1` in the root-owned `lab.conf`. The wrapper loads the anchor at the start of every cycle and REFUSES the job (log `pf-refused`, arm file deleted, the minted runner stays registered until `remove --disarm`) when the load fails or the loaded rules show no `user` rule. If pf `user` matching turns out not to work on the Mac, the owner takes the decision 3 fallback explicitly: `install --pf-optional` (or editing `pf_required=0`), after which jobs run unfiltered and the log line says `pf=failed`.
- **What pf does NOT block** (list kept honest; each is U until tested on the Mac): ICMP, because pf `user` applies only to TCP and UDP (a `user` rule for ICMP would not load); loopback (blocking it would break the Flutter and pub tooling, and the stock `pf.conf` may skip it anyway); global IPv6 addresses of LAN hosts, because only `fc00::/7` and `fe80::/10` are covered; any LAN host reachable by a name that resolves to a public address, including hairpin NAT through the router's public IP, which looks like internet traffic; the DNS resolver itself on port 53 (the one exception); and anything that is not the `ghrunner` uid (the lab's own traffic is untouched). `100.64.0.0/10` (carrier-grade NAT, some VPN overlays) is blocked.
- Outbound HTTPS to the internet stays open; the runner needs port 443 to `github.com`, `api.github.com`, `*.actions.githubusercontent.com` and others (V, [S14]), plus pub.dev, the CocoaPods CDN and the Flutter repo.

### 3.6 Tool pins and updates

- **Runner.** Pinned version and SHA-256 in `tools/lab-mac-runner-setup.sh`; GitHub's release notes list a SHA-256 per package (V, [S15]: latest on 2026-12-15 is v2.339.0, `actions-runner-osx-arm64-2.339.0.tar.gz`). Pinned: v2.339.0, SHA-256 `663c02b9a236af59c56083952e19e0e8a92db6118f6dd6bb57f65bb40085d1a0` (V, read 2026-12-15 from the release notes of tag v2.339.0, published 2026-12-10, reached through [S15]). `install` downloads it and stops before changing anything on a mismatch; the wrapper checks the hash again before every unpack. The runner updates itself by default when a job is assigned; with updates disabled it must be updated within 63 days or it gets no jobs (V, [S14]). Whether a JIT runner can disable updates is U. Either way the wrapper unpacks the pinned tarball each arm, so a self-update never persists. Bump the pin at least monthly (a card, the coordinator queues it).
- **Xcode 27.1.** Installed and kept by the owner (U current state). No automatic updates. License and first-launch steps done once by the owner as admin (U whether done).
- **Flutter.** Cloned per job at the tag of `ui/.flutter-version` (3.50.3) and checked against `release/ui-pins.json` (V, workflow and `tools/ui-ci-check.sh`). Nothing to keep on the Mac.
- **CocoaPods.** The job's fallback `brew install cocoapods` (V, line 835) must not run on the lab Mac: `ghrunner` cannot write the Homebrew prefix (U) and should not install software. The setup script installs a pinned CocoaPods into a root-owned, read-only prefix and the wrapper puts it on `PATH`. The gems are fetched by `/usr/bin/gem` run as the UNPRIVILEGED `ghrunner` into a staging dir (`ghrunner-pods.stage`), the result is checked (each pinned gem directory must exist), and only then chowned to root, made read-only and moved into place; the network code never runs as root. Root-side modes (`install`, `wrapper`, `clear-taint`, `--purge`) set `PATH=/usr/bin:/bin:/usr/sbin:/sbin`; `arm` and `--disarm` keep the caller's `PATH` because `gh` lives outside it on the head box. The YAML patch replaces the fallback with a hard failure on `labmac`. Which version: the lab needed 1.11.3 with pinned gems (V, `docs/ui-build.md` line 65); the setup card decides. Pinned: CocoaPods 1.11.3 with ffi 1.15.5, nap 1.1.1, zeitwerk 2.6.18, i18n 1.14.8 (V as the lab's working set, `experiments/h264proto/tools/mac.sh` line 4), installed with `gem install --install-dir` into `/usr/local/libexec/ghrunner-pods`, root-owned, not writable by others. Pinned by version only: gem checks no hash, and the transitive gems of CocoaPods are pinned by version only too (they resolve from the gem index at install time); the unprivileged staging limits what a bad gem can do at install, not what it can do inside a later job (U, same residual as section 2). U whether the system Ruby is still 2.6 and whether `ffi` builds there.
- **Ruby, git, python3.** From macOS or the owner's existing install (U).

### 3.7 Concurrency

- One JIT config means one job. The wrapper keeps a lock: a second arm while one is live is refused. Built: `arm` asks the Mac first and refuses before minting when a spool file or the wrapper lock exists; the write itself is an atomic hard link, and if it still loses a race the minted runner is deleted through the API.
- The runner shares CPU with the lab's soak and Proving Ground jobs. Rule for the coordinator: arm only when `tools/labmac.sh status` shows no measured run, or accept that the measured run is marked disturbed. Disk: a run needs several GB (Flutter SDK, DerivedData, Pods); the Mac had 9.8 GiB free on 2026-12-11 (U today; from `docs/process/coordinator-handoff-2026-12-11.md`, not rechecked). The arm step refuses below a floor (20 GB proposed, U whether enough; the constant `MIN_FREE_GB` in the script).

### 3.8 Offline switch and removal

- **Stop now, from the head box (coordinator, no root):** `tools/lab-mac-runner-remove.sh --disarm RUNNER_HOST --yes` deletes a pending arm file, drops a stop file the wrapper reacts to (kill, wipe), and deletes any `labmac` runner through the API. Expected: `gh api repos/{owner}/{repo}/actions/runners` lists no `labmac` runner. Without `--yes` it prints what it would do and exits 3; with nothing armed it exits 0 and changes nothing. If the wrapper never consumed the stop file (nothing was active), the next `arm` clears it and says so on stderr; it does not silently cancel the new arm. A taint (section 3.4) is cleared only on the lab Mac with `clear-taint --yes`.
- **Stop now, from GitHub (owner or coordinator):** set the repository variable `DIDLE_UI_MAC` to anything but `true`; `ui-mac` is then skipped (V, workflow line 815). This also skips `ffmpeg-mac` (V, line 869).
- **Remove for good (owner, root, on the lab Mac):** `sudo bash tools/lab-mac-runner-remove.sh --purge` prints the plan; `sudo bash tools/lab-mac-runner-remove.sh --purge --yes [--keep-log]` boots out and deletes the LaunchDaemon, the wrapper, the pf anchor, the pinned tools and the spool, then wipes `ghrunner`'s home through the guard and runs `sysadminctl -deleteUser ghrunner` (U whether it also deletes the home by default; the wipe makes it moot). The YAML goes back to `macos-15` through a PR.

### 3.9 Token handling

- The admin-scoped token that mints JIT configs stays on the head box in the owner's `gh` login (decision 2). It is never sent to the lab Mac.
- The JIT config travels over ssh on stdin into the 0700 spool (`umask 077`), never as an argument, never echoed. The scripts run with `set +x` around it. On the head box it lives only in a shell variable between `gh api` and the `printf | ssh` pipe (builtin `printf`, no here-string, so no temp file). The config is single use: once the runner has taken a job, or the 1-day cleanup has run, it is worthless (V, [S1], [S11]).
- No registration token, PAT or GitHub App key is stored on the lab Mac.

## 4. Out of scope

- Moving `mac`, `mac-sign`, `sign`, `draft`, `ffmpeg-mac` or any CI job to the lab Mac.
- Putting `didle-ui-mac` into the shipped archives (a later card; it should then require a run from a tag the owner pushed).
- Network redesign (VLANs, router rules).
- An org or a GitHub plan change to get runner groups.
- Autoscaling, a second runner, the second Mac mini.
- Applying anything: `.github/workflows/*.yml`, repository variables and settings are the owner's (lane rule).

## 5. Steps, in order

Deliverables: `tools/lab-mac-runner-setup.sh` (modes `install`, root, run by the owner; `arm`, run by the coordinator from the head box), `tools/lab-mac-runner-remove.sh` (`--disarm`, `--purge`), `tools/lab-mac-runner-setup_test.sh` and `tools/lab-mac-runner-remove_test.sh` (offline shell tests with fake `ssh`, `gh`, `sudo` and system tools; built, section 6), `docs/process/lab-mac-runner-yaml-patch.md` (TASK-74577: the exact YAML text for the owner).

**Owner only**
1. Answer the five decisions at the top. Done: all defaults, 2026-12-15.
2. On the lab Mac, as admin: `sudo sysadminctl -addUser ghrunner` as a standard user (exact flags from the setup card). Expected: `id ghrunner` shows no `admin` group.
3. Confirm Xcode 27.1 is selected and its license accepted (`xcode-select -p`, `xcodebuild -version`). Expected: version 27.1.
4. Run the root part, first without `--yes`: `sudo bash tools/lab-mac-runner-setup.sh install --lab-user LAB_USER --tighten-lab-home LAB_USER` (after the coordinator has copied the scripts and you have read them). Expected: the full plan (files with their text, every command) and exit 3, nothing changed. Then the same line with `--yes`. Expected: one line per item ok: runner sha256 verified, daemon loaded, wrapper root-owned, pf anchor loaded (or a REPORT line: with `pf_required=1` the wrapper then refuses jobs; the decision 3 fallback is `install --pf-optional`), `ghrunner` in `cron.deny`, CocoaPods staged unprivileged and pinned, home modes reported.
5. Apply the YAML patch from `docs/process/lab-mac-runner-yaml-patch.md` through a PR (only `ui-mac`: `runs-on`, the CocoaPods line). Expected: `python3 -I tools/ci/runner_labels.py` prints `ok`.
6. GitHub side: confirm fork PR approval is "all external contributors" and the default workflow token is read-only (both set by the coordinator; one look). Expected: Settings > Actions shows both.

**Coordinator**
7. Copy `tools/lab-mac-runner-setup.sh` and `tools/lab-mac-runner-remove.sh` side by side to the lab Mac's lab account (no root) for step 4; `--purge` needs both.
8. Before each release run: `tools/lab-mac-runner-setup.sh arm RUNNER_HOST`. Expected: one runner named `labmac-<time>` online in the repo's runner list, labels including `labmac`.
9. First run: dispatch `didle-release` with `dry_run: true` and `DIDLE_UI_MAC=true` set by the owner (dispatch stays with the coordinator and owner).

**Verification after setup (each with the expected observable)**
10. `ui-mac` log header names the self-hosted runner `labmac-<time>`, and the job ends green with artifact `didle-ui-mac`.
11. After the job the runner list has no `labmac` runner (JIT removed itself, V [S1]).
12. On the lab Mac, `ps -U ghrunner` is empty and `ghrunner`'s home is the empty skeleton.
13. As `ghrunner` (a test step in the dry run branch, never merged): `ls` of the lab account's home fails with "Permission denied"; a TCP connect to a private LAN address times out (if decision 3); `sudo -n true` fails.
14. The wrapper log has one line for the run and no token text (`grep -c` of the JIT prefix is 0).
15. `tools/lab-mac-runner-remove.sh --disarm RUNNER_HOST` with nothing armed exits 0 and changes nothing (no `--yes` needed). With something armed it prints the plan and needs `--yes`.

## 6. The scripts (card runnerscripts)

Built and tested offline on 2026-12-15. Nothing here has run on the lab Mac: every macOS step is U until step 4 of section 5.

| Command | Where, who | Destructive | Without `--yes` | `--dry-run` |
|---|---|---|---|---|
| `setup.sh install --lab-user U [--tighten-lab-home U] [--dns IP] [--pf-optional]` | lab Mac, root, owner | yes | plan, exit 3 | print, exit 0 |
| `setup.sh arm RUNNER_HOST` | head box, coordinator | no (writes the spool) | runs | print, exit 0 |
| `remove.sh --disarm RUNNER_HOST` | head box, coordinator | yes (API deletes) | plan, exit 3; nothing armed: exit 0 | print, exit 0 |
| `remove.sh --purge [--keep-log]` | lab Mac, root, owner | yes | plan, exit 3 | print, exit 0 |
| `setup.sh clear-taint` | lab Mac, root, owner | yes (kill and wipe, then deletes the taint) | plan, exit 3 | none |
| `setup.sh wrapper`, `setup.sh runjob` | launchd only | per-job wipe, by design | not interactive | none |

- The host comes only from the argument or `RUNNER_HOST`, and must look like an ssh alias (letters, digits, `.`, `_`, `-`; not starting with `-`). The scripts hold no hostname, address or home path.
- **The wipe guard.** Every `rm -rf` goes through `guarded_rm_rf` in `tools/lab-mac-runner-setup.sh` (`remove.sh` sources it). Kind `home` deletes only the path that is exactly the Users folder plus `ghrunner`: it refuses an empty, relative or `/` path, a path with `.`, `..` or `//`, a symlink, any symlink in the parent chain (the resolved parent must equal the given one), system folders, the Users folder itself, `Shared`, another user's home, a user other than `ghrunner`, a user with uid 0 or in `admin`, and a home owned by another uid. It also refuses a uid below 501 and a home that has a mount point at or under it (per `mount`), and the delete is `rm -rfx` on macOS (`rm -rf --one-file-system` in the Linux tests), so it cannot cross a mount. Kind `managed` deletes only the root-owned dirs the script creates (wrapper dir, pods and pods staging dir, state dir). Two more guarded functions use `find -delete`, never `rm -rf`: `guarded_clean_darwin` (only the `/var/folders/xx/yyyy` parent of the runner uid's `DARWIN_USER_DIR`, symlink-free and owned by the runner uid; keeps `0`, `C` and `T`) and `guarded_clean_owned` (only files owned by the runner uid, one filesystem, never the top directory, never uid 0 or below 501). `kill_user_procs` resolves the uid, asserts it is at least 501 and kills with `sudo -u "#uid"`. A refusal returns 1 and deletes nothing; `--purge` checks the guard before it changes anything.
- **Test mode.** `LMR_TEST_ROOT` prefixes every path and enables overrides (`GHRUNNER_USER`, the runner sha256 and URL, TTL, poll, disk floor). It is refused for root, and `GHRUNNER_USER` other than `ghrunner` is refused outside test mode.
- **Tests.** `bash tools/lab-mac-runner-setup_test.sh` and `bash tools/lab-mac-runner-remove_test.sh` (both in `tools/ci/scripts.sh`) run a full install, arm, wrapper cycle, TTL, stop, disarm and purge under a temp root with fake `ssh`, `gh`, `sudo`, `id`, `dscl`, `scutil`, `curl`, `launchctl`, `pfctl`, `gem`, `chown`, `ps` and `sysadminctl`. They assert: the JIT config is in no argv, log or file after the cycle; dry runs change nothing and call nothing; no `--yes` changes nothing; a second arm is refused before minting; disarm with nothing armed is a no-op; ssh goes only to `RUNNER_HOST`; a sha256 mismatch installs nothing; every guard refusal above leaves its sentinel files; only one guarded recursive delete exists. Hostile-job fixtures: a crontab file, a launchd job stub, files in a fake `DARWIN_USER_DIR` parent, files owned by the runner uid in fake temp dirs and the shared folder are all gone after one wrapper cycle (and files of another uid, or a wrong `var/folders` shape, are left alone); a mount listed under the home refuses the wipe and taints; a kill failure before or after the job taints, `arm` and the wrapper refuse until `clear-taint --yes` succeeds; `pf_required=1` with a failing pf load refuses the job and `pf_required=0` runs it; the mint call carries `labmac` and `self-hosted` and no `macOS` or `ARM64`; `GH_DEBUG` does not reach `gh`; a lock of another boot is stale; a stale stop file is cleared by `arm` with a message; an old orphan spool temp file is swept; the runner process gets the `ulimit` values; the disk floor ends a job. `shellcheck -x` runs when installed.
- U items that only the Mac can settle: `sudo -H -u` and `ps -U` behaviour, `/bin/kill -9 -1` as the runner user, `stat -f`, `dscl` output format, pf `user` rules and the `com.apple/*` anchor, `launchctl bootstrap` of the plist, `gem install` of the pins on the system Ruby, the casing of `ACTIONS_RUNNER_INPUT_JITCONFIG`, whether the API accepts `self-hosted` in the JIT labels (the script retries without it), whether GitHub adds `macOS` and `ARM64` to a JIT runner, `launchctl bootout user/UID` on a user with no login session, `crontab -u USER -r` as root, `getconf DARWIN_USER_DIR` through `sudo -u '#uid'`, whether macOS recreates a deleted `0`, `C` or `T` (the script keeps them), `rm -x`, `mount` output format, `kern.boottime`, the `ulimit` values, and `cron.deny` being honoured.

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
