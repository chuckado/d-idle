# Lab Mac runner: LaunchDaemon for the quick runner (card runnerlaunchd)

> status: proposal. Script `tools/lab-mac-runner-launchd.sh` and its offline test exist; nothing has run on the lab Mac. Context: `docs/process/lab-mac-runner.md` ("What actually runs today", section 3.4).

Tags. V: verified, with the source named (the coordinator's report of 2026-12-15 counts as "V, reported"; the author ran nothing on the Mac). U: unverified. Every macOS behaviour below is U unless marked V.

## Goal

The quick runner (persistent, user `ghrunner`, directory `~ghrunner/actions-runner`, label `labmac`) is started by hand today and is gone after a reboot of the lab Mac. Make it come back by itself, without moving it into the hardened design.

## Proposal

One root-owned LaunchDaemon, label `local.labmac-runner` (parameter `LABEL`):

- `/Library/LaunchDaemons/local.labmac-runner.plist`, root:wheel, 0644 (U: launchd refuses a daemon plist that others can write).
- `UserName` `ghrunner`: launchd starts the job as that user, no login session needed (U; same assumption as decision 5 of the main doc).
- `ProgramArguments`: one root-owned wrapper, `/usr/local/libexec/local.labmac-runner/run-runner.sh`, 0755, in a root-owned directory (0755). It does `cd <runner dir>` and `exec ./run.sh`.
- Why not a script in the runner's home: a wrapper that `ghrunner` can write, run by launchd at every boot, is a persistence point. Root-owned code in root-owned directories means the daemon definition and wrapper cannot be edited from a job. Residual: `run.sh` and the rest of the runner directory belong to `ghrunner` and are what the wrapper executes. A job can rewrite them, exactly as today. The daemon does not make that worse and does not fix it.
- `WorkingDirectory` the runner directory; `EnvironmentVariables`: `PATH=~ghrunner/.gem/bin:/usr/bin:/bin:/usr/sbin:/sbin`, `GEM_HOME=~ghrunner/.gem`, `LANG=en_US.UTF-8`, and `HOME` (set explicitly; whether launchd sets it from `UserName` is U). The plist holds the expanded paths, not `~`.
- `RunAtLoad` true, `KeepAlive` true, `ThrottleInterval` 30 seconds (U: that a crash loop stays at most one start per 30 s).
- `StandardOutPath` and `StandardErrorPath` `/var/log/local.labmac-runner.log`. The script pre-creates it 0640 owned by `ghrunner` so launchd can open it after dropping privileges (U whether that is needed).
- No `nohup`, no `setsid`: `nohup` without a console fails on macOS and `setsid` does not exist there (V, reported 2026-12-15: incident 1 of the main doc). launchd supervises the process itself; the hand-start trick `trap '' HUP` is not needed.

## What KeepAlive costs against the threat model

`KeepAlive` makes this a persistent runner that is always registered and always listening, so:

- It is not ephemeral and not armed on demand: between releases anything that can target the `labmac` label can run on the lab Mac (threat model, section 2). Nothing is cleaned between jobs.
- No JIT config, no per-job wipe, no pf block of the LAN, no taint logic: all of section 3 of the main doc is still missing.
- A runner that crashes or is killed by a job comes back within `ThrottleInterval` without anyone noticing.
- `uninstall` (or `launchctl bootout`) is the only way to stop it from restarting; killing the process is not enough.

This daemon solves one problem, surviving a reboot. It does not replace the hardened path (`tools/lab-mac-runner-setup.sh install`), which stays the upgrade target, and it should be removed (`uninstall`) before that install, because both would start a runner as the same user.

## Caveat: second independent pass first

The owner decided on 2026-12-15 that the hardened scripts wait for a second independent review pass. This daemon is small, but it adds an always-on boot-time root-launched service, so the same pass should read the plist and the wrapper before the owner runs `install --yes`. Until then the by-hand start stays valid.

## Commands (owner, on the lab Mac)

All run as root through `sudo`. Preview first; `--dry-run` prints the wrapper, the plist and every command and changes nothing (exit 0). Without `--yes` the script prints the plan and exits 3.

- Stop the hand-started runner first (V, reported): `cd / && sudo pkill -u ghrunner -f 'Runner.Listener|run.sh'`. Two listeners on one registration conflict (U).
- Preview: `sudo tools/lab-mac-runner-launchd.sh install --dry-run`
- Install and start: `sudo tools/lab-mac-runner-launchd.sh install --yes` (`--no-load` writes the files and loads nothing).
- Parameters, environment only, all validated: `RUNNER_USER` (default `ghrunner`, not root, uid at least 501, not in `admin`), `RUNNER_DIR` (default the runner user's home plus `actions-runner`, absolute, plain characters, below that user's home), `LABEL` (default `local.labmac-runner`).
- Check, script: `tools/lab-mac-runner-launchd.sh status` (plist and wrapper present with owner and mode, `launchctl print system/<LABEL>`, the listener process).
- Check, by hand: `sudo launchctl print system/local.labmac-runner`; on the lab Mac `ps -u ghrunner -o pid,etime,command | grep Runner.Listener` (V, reported); on the head box `gh api repos/<owner>/<repo>/actions/runners --jq '.runners[]|"\(.name) \(.status) busy=\(.busy)"'` should show `labmac-1 online` (V, reported).
- Restart: `sudo launchctl kickstart -k system/local.labmac-runner` (U).
- Stop until the next boot or bootstrap: `sudo launchctl bootout system/local.labmac-runner` (U). It ends the runner process, a running job included.
- Uninstall: `sudo tools/lab-mac-runner-launchd.sh uninstall --yes`: bootout, then delete the plist, the wrapper and its (empty) directory.
- First test of the reboot claim: after install, check `status`, reboot the lab Mac, wait, check `gh api` again. U until then. Also U: whether the runner starts before any login, and whether `flutter build macos` works in this headless context (decision 5 of the main doc).

## Rollback

`uninstall --yes` returns to the by-hand state: nothing but the plist, the wrapper and its directory are removed. The runner directory, its `.runner` and `.credentials`, the GitHub registration, `_work` and the log file under `/var/log` stay. Then start the runner by hand as in the main doc. If the script itself fails: `sudo launchctl bootout system/local.labmac-runner; sudo rm /Library/LaunchDaemons/local.labmac-runner.plist /usr/local/libexec/local.labmac-runner/run-runner.sh; sudo rmdir /usr/local/libexec/local.labmac-runner`.

## What the script guarantees (offline tests, not on the Mac)

`bash tools/lab-mac-runner-launchd_test.sh` runs it under a temp root with fake `id`, `launchctl`, `plutil`, `chown`, `ps`. It asserts:

- `--dry-run` exits 0 and changes and calls nothing; without `--yes` it exits 3 and changes nothing; `--yes` with `--dry-run` is refused.
- Bad `RUNNER_USER`, `LABEL` or `RUNNER_DIR` (root, shell characters, relative, `..`, outside the user's home) are refused.
- The plist has `UserName`, `RunAtLoad`, `KeepAlive`, `ThrottleInterval`, `WorkingDirectory`, `PATH`, `GEM_HOME`, `LANG`; neither plist nor wrapper contains `nohup` or `setsid`; the wrapper is outside `/Users`; modes are 0644 and 0755 (owner root is checked on the Mac, skipped in the test); `plutil -lint` is called when `plutil` exists.
- A symlink as plist, or as wrapper directory, is refused and nothing is written through it. A plist or wrapper without the marker line is refused for install and uninstall.
- `uninstall` removes only the plist, the wrapper and the empty directory (guarded; there is no recursive delete in the script), leaves the runner files and the log, refuses a non-empty directory; a second run is a no-op.
- An admin user or a uid below 501 is refused; a real run without root is refused; `LMRL_TEST_ROOT` is refused for root.

Not covered, only the Mac can settle (U): `launchctl bootstrap`, `kickstart` and `print` syntax and behaviour on the lab Mac's macOS, `UserName` without a login session, log file access, `install -o root -g wheel`, `ThrottleInterval`, and the reboot itself.

## Mac-side items in this document

All U, except those marked V (reported) above: the stop, start and check commands and the `nohup` finding.
