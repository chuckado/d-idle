# Held 0.1.8 merge rehearsal, 2026-12-10

> status: one-off record. Rehearsed on a throwaway branch off origin/main (e1fc1b206), never pushed or queued; held branches untouched.

Branches merged with `git merge --no-ff <tip>` in queue-held.sh ORDER (saveedit skipped), stacking.

| # | branch | result | files / resolution |
|---|---|---|---|
| 1 | w-tapskip | clean | |
| 2 | w-buildstamp | clean | |
| 3 | w-hop | clean | |
| 4 | w-act4 | CONFLICT | internal/saves/saves_test.go: both sides added a test at the same spot; keep both (HEAD's TestQuestStridePerDifficulty, then TestAct4QuestWordsFollowGameExe; the shared closing braces go after the first). |
| 5 | w-act3 | CONFLICT | internal/bot/campsim_objects_test.go: the `plain` list; union = HEAD's list plus "Durance stairs" after "Cain's Cage" (keeps "Harrogath portal"). |
| 6-19 | w-act3chain, w-act2chain, w-gidskip, w-act5, w-seals, w-stairs, w-park, w-tidy1, w-nophone, w-whywait, w-dualwield, w-routetable, w-baalrestart, drillrows | clean | |

Resolution patches (combined diffs of the resolved merge commits): act4-saves_test.patch, act3-campsim_objects_test.patch (kept in the rehearsal session scratchpad; the hunks are described above and are mechanical).

Final rehearsal tree: gofmt of changed Go files clean; `go vet ./internal/... ./cmd/...` on the worker host at nice 19 exit 0; `env -u D2BOT_RUN go run ./cmd/effcfg --app --check` holds, config bfaf8094fdc6 (V, run on the tree). Tests were not run.
