# Gaming mode for the worker host (options A and D of the quiet-worker analysis)

> status: current. Follows `docs/process/quiet-worker-options-2026-12-11.md` (owner decision 2026-12-11).

## A: the flag

`tools/gaming-mode on|off|status` creates or removes one flag file (`$D2_GAMING_FLAG`, default `${XDG_RUNTIME_DIR:-$HOME/.cache}/d2-gaming-mode`; the runtime dir is cleared at reboot). The non-essential user units skip while it exists, through a drop-in `ExecCondition=/bin/sh -c '! test -e %t/d2-gaming-mode'` (exit 1 is a clean skip, not a failure):
d2-backlog-drift, d2-pg-ledger-pull, d2-vaultsync, d2-vaultsync-drift, d2-tmpjanitor, d2-gocache-trim, d2-autodeploy.

Never quieted: the merge queue and coordinator watchdogs (they keep the loop alive) and the nightly runs. `tools/night-precheck.sh` shows a WARN row `gaming mode off` when the flag exists, so it is not forgotten at night.

`tools/gaming-mode dropins [DIR]` prints the drop-ins, or writes `DIR/<unit>.service.d/10-gaming-mode.conf`. The units live outside the repos (`~/.config/systemd/user`), so applying is a deliberate step: write the drop-ins there and `systemctl --user daemon-reload`. Not guarded (U, not worth it): the stream control service's `pgrep` polling.

Tests: `tools/gaming-mode_test.sh` (flag lifecycle, drop-in text, the guard against a fake flag, `systemd-analyze --user verify`), `tools/night-precheck_test.sh`.

## D: low priority local merge work (ops repo)

`MERGEQ_LOCAL_NICE=19` in the worker env file makes the merge worker nice 19 and ionice class 3 at start, so every local child (preflight checks, leakcheck, hygiene, `go build`, merge steps) inherits it; `MERGE_LOCAL_BUILD_P=4` (default 4) is the `-p` of the local `go build`. The remote gate's `D2_GATE_NICE=10` is unchanged. The setting takes effect when the worker restarts (the coordinator does that, when the queue is idle).
