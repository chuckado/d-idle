# Whole-main verification, final (2026-12-11)

> status: current (card aftg1b). Supersedes the numbers of `main-after-group1-2026-12-11.md` (branch agent/aftg1). V = run this session on the worker host at nice 19 in a throwaway worktree of origin/main `d177f44b7d6c2d93488e40d45f07c8140112d2d8` (includes w-brcount and sockpath; night tooling #2922 not in it). Short TMPDIR `/tmp/wr-verify`. Nothing was fixed.

| # | check | result | time |
|---|---|---|---|
| 1 | `go vet ./...` | PASS | 34 s |
| 2 | `go test -p 2 -count=1 ./...` | FAIL: 2 packages, 2 tests (timing under box load ~39), both PASS when re-run alone | 653 s |
| 3 | `go test -race -p 2 ./...` | NOT RUN (step 2 failed) | |
| 4 | `env -u D2BOT_RUN go run ./cmd/effcfg --app --check` | PASS, config `bfaf8094fdc6` | 1 s |
| 5 | `tools/ci/check.sh --hygiene-only` | PASS ("hygiene ok") | 148 s |
| 6 | `go test -p 1 ./cmd/didlebundle ./deploy/d2d-container` with the long session TMPDIR (91 chars) | PASS (43 s, 3 s): sockpath fix confirmed | |

## Failing tests in step 2 (V)
- `cmd/d2dview` `TestPacingEndToEnd`: `pacing_test.go:278: uneven game-time spacing: [50 50 ... 66 67 67 ...]` (fps 16.9, arrival p99 73 ms). Timing test; box was at load ~39 with a 55 percent nice share.
- `internal/dbusmini/sni` `TestRegistersAndReregisters`: `sni_test.go:92: timed out waiting for registration after the watcher appeared` (4.2 s).
- Re-run alone (`go test -p 1 -count=1 ./cmd/d2dview ./internal/dbusmini/sni`): both ok (10.7 s, 0.3 s). Neither is in `tools/ci/flaky.txt` (U: load-sensitive flakes, not code regressions; no repeat run done).
- The 9 failures of the earlier probe (`cmd/didlebundle` x8, `deploy/d2d-container` `TestBundle`) are gone.

## Digest
Tool: `go run ./cmd/effcfg --digest --short` prints `391b18840c62` for `d177f44b7`. Earlier probe: `6dc72a03bfc4` at `42089179a`; the 0.1.6 rc (`didle-v0.1.6`, `1767faa24`) is `96788aa88162`. The shipped tree therefore changed again since the earlier probe. Report-only; `release/gates.json` has no `ship_digest` yet.

## Verdict
Main at `d177f44b7` is green except two load-sensitive timing tests that pass alone; the socket-path failures are fixed. Race run is still owed (run `go test -race -p 1` on the five packages of the earlier probe, or the full set on a quiet box).
