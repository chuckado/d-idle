# Whole-main verification after 0.1.8 Group 1 (2026-12-11)

> status: current (card aftg1). Tags: V = run this session on the worker host at nice 19, tree = origin/main `42089179a`, throwaway worktree. Nothing was fixed; failures go to the coordinator.

| # | check | result | time |
|---|---|---|---|
| 1 | `go vet ./...` | PASS | 27 s |
| 2 | `go test -p 2 ./...` | FAIL (2 packages, 9 tests, see below) | 554 s |
| 3 | `go test -race -p 1 ./internal/bot/... ./internal/boss/... ./internal/quest/... ./internal/watch/... ./internal/task/...` | PASS (no DATA RACE) | 701 s (box load ~25) |
| 4 | `env -u D2BOT_RUN go run ./cmd/effcfg --app --check` | PASS; config hash `bfaf8094fdc6` (unchanged), tables `013b1325d246` | 1 s |
| 5 | ship digest (`--digest --short`) | `6dc72a03bfc4` (rc `didle-v0.1.6` = `1767faa24` is `96788aa88162`; 074b695315be was main at `63b1c3c18`, 41 paths from the rc; now 96 paths); report-only | 1 s |
| 6 | `tools/ci/check.sh --hygiene-only` | PASS (0 FAIL; owner-overlap and orphan-doc WARNs only) | 88 s |

## 2. Failing tests (V, first error lines)

`cmd/didlebundle` (64.6 s):
- `TestDryRunPrintsOnlyWhatIsAdded`: `bundlefix_test.go:59: rc 64`
- `TestRunRefusesHeroInLegacyFolder`: `winfix2_test.go:21: no save: rc 64` with `didle: the socket path ".../gotmp/TestRunRefusesHeroInLegacyFolder.../d2d.sock.ctl" is too long for the system (98 > 96 characters); set XDG_RUNTIME_DIR to a shorter folder`
- `TestCrashNotifiesAndCleanStopDoesNot`, `TestStaleStateAtStartNotifiesCrash`, `TestCleanStopRemovesRunDirAndLeaksNoToken`, `TestStatusStopLifecycleEndToEnd`, `TestLauncherStartsTheTrayOnWindowsAndMac`, `TestUpdateCheckSettingOnlyMessages`, `TestRunTerminalFlagKeepsTheConsoleQuestions`: `condition never became true` (notify_test.go:173/198, webwizard_test.go:254), same 2.1 s timeout shape.

`deploy/d2d-container`: `TestBundle`: `tester_report_test.go:142: run: exit status 3 ... tester-report: NOT written: lab name in a file name`.

Likely cause (U): the host environment, not the code. The socket-path error comes from the long Go temp path under the worker host's cache directory (limit 96 characters); the seven timeouts probably share it (the launcher cannot create its control socket). The TestBundle failure is the leak guard seeing a lab name in the temp path. Not confirmed on a short TMPDIR; a re-run with `TMPDIR=/tmp XDG_RUNTIME_DIR=/tmp/x` would separate host from code.

## 5. Ship digest diff

`go run ./cmd/effcfg --digest-diff 1767faa24 HEAD`: 96 shipped paths differ (87 changed, 9 added), mostly `cmd/d2bot`, `cmd/didlebundle`, `internal/boss`, `internal/bot`, `internal/quest`, `internal/questboard`, `internal/d2dinput`, `internal/gear`, `data/questboard`. The earlier doc measured 21 files at `6a3001545`; the rest came with later Group 1 merges. `release/gates.json` has no `ship_digest` yet (record it with the soaked commit).
