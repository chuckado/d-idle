# Whole-repo vet, test and race run on the Mac mini, 2026-12-11

Tested sha: `a4f4b739389e4544eafc5d2b9cc3a81b49c1acd3` (origin/main at start). Host: lab Mac mini (darwin/arm64, 10 cores, go1.26.3), throwaway clone, deleted afterwards. The mini was busy (load 8 to 20) during all runs. Not run through `tools/agentrun.sh`: it needs `setsid`, absent on macOS; runs went through `labrun` jobs instead.

## Verdict

- No data race found (V: `go test -race -p 4 ./...` printed no `DATA RACE`, 188 packages ok).
- Every failure is a platform issue (the repo targets Linux) except possibly load flakes noted below. The same 35-odd tests fail with and without `-race`, so none is race related. A Linux worker host run remains the authority for a green whole-repo gate.

## Steps

1. `go vet ./...`: FAIL (platform). `cmd/inputcal` (`input.FindGamePID` undefined) and `internal/sentinel` (`openPanels`, `crashProcs`, `helperCmd`, `Observer`, `ignoredWin`, `dialogRe` undefined): linux-only files, so those packages do not build on darwin. Also makes `cmd/d2sentinel` fail to build.
2. `go test -p 4 ./...`: FAIL, 187 ok. Failing packages: cmd/d2bot (TestInstanceGuardNonBlockingAndOffUnderWrapper, TestGameFDsMetric), cmd/didleboot (TestCheckNowAgainstDevDir, TestWriteShimPidRoundTrip), cmd/didlebundle (TestEntrypointDriftEnv), deploy/d2d-container (TestScrub*), internal/bot (TestCorpseResetAfterFailedTriesAndTakenInTown, 59 s; passed in the race run, so load flake, U), internal/d2dreplay (TestTakeAnyPicksFreeSlotAndFailsWhenAllHeld), internal/effcfg (TestShipDigestStable: macOS `/tmp` is `/private/tmp`, path leaks into manifest), internal/launch (TestLockInstanceHoldsNewAndLegacy, TestCountFDsSelf), internal/mem (TestProcInstance), internal/memfd (TestFDPassingSiblingHelper, TestRemoteReconnect), internal/metrics (TestHandler), internal/watch/palfeed (TestFixtures), tools/friendpack (TestPackFileListAndChecksums, TestInstallScript, TestChecklistPassesOnBuiltPackAndFailsOnBadOne), plus build failures above. Reasons for the /proc, fd-count and flock ones are inferred (S: names and the Linux-only build errors); only TestShipDigestStable's message was read.
3. `go test -race -p 4 ./...`: FAIL with the same failing set minus internal/bot; 188 ok; zero data races.

## The two load-flaky tests

- cmd/d2dview TestPacingEndToEnd: ok in the plain run (10.8 s) and in the race run (3.7 s). Run alone with `-count=3` while the race job was running on the same host (load above 10), it FAILED: `pacing_test.go:278: uneven game-time spacing` (game-time gaps stepped 50, 83, 100, 134 ms). Confirms it is load sensitive, not a race.
- internal/dbusmini/sni TestRegistersAndReregisters: ok in the plain run, the race run and alone `-count=3`. It has no linux-only build tag that I checked (U), but it uses an in-process fake bus, so it runs on darwin.
