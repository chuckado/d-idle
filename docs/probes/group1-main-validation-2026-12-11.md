# Group 1 main validation, 2026-12-11

Main at `728d019e0` (after w-nofallback, w-rogue, w-lastchar, w-apiadd and hirereader merged). Run on the worker host at nice 19, one command at a time, no -race, in a throwaway worktree of origin/main. Offline; no game. Tag V: verified by running the command.

| Step | Command | Result |
|---|---|---|
| 1 | `env -u D2BOT_RUN go run ./cmd/effcfg --app --check` | PASS (V): 12 features and 2 off items hold, config hash `bfaf8094fdc6` (expected value) |
| 2 | `go vet ./...` | PASS (V), exit 0 |
| 3 | `go test -short -count=1 -p 1` over all 283 packages in three groups (every third package) | PASS (V), all three groups exit 0, no FAIL, no panic. Note: `-short` was used, not the long tests |
| 4 | `tools/ci/check.sh --hygiene-only` | PASS (V): contracts ok, gamecode guard ok, hygiene ok (owner-overlap and contracts-path warnings only, pre-existing; ownscheck and knobbudget skipped on a detached HEAD) |
| 4 | `gofmt -l .` | PASS (V): empty |

Failing tests: none.

Not covered: `-race`, the non-short test set, live runs. The held-branch log ends with `STOP: saveedit missing` (a later branch in the queue script, not part of this check).
