# Gate precheck, held Group 1 stack (2026-12-11)

Method (V, run): throwaway detached worktree on origin/main (7d0114e1a), then `git merge --no-ff <tip>` for each branch in queue order, starting with w-act3chain bb7ebe004. After each merge: `gofmt -l` on changed Go files and `nice -n 19 go test -p 1 -count=1 ./cmd/stepcat ./internal/watch ./internal/agency ./internal/questboard ./internal/plandata` on the worker host. Branches before w-act3chain were not tested. Tips are the ones in queue-held.sh ORDER. The stack was cumulative (a failure would carry on to later branches; none did).

| Branch | Tip | Merge | gofmt | 5 packages |
|---|---|---|---|---|
| w-act3chain | bb7ebe004 | clean | clean | pass |
| w-act2chain | 15856aee3 | clean | clean | pass |
| w-gidskip | 9dee5e16d | clean | clean | pass |
| w-act5 | a519a5f01 | clean | clean | pass |
| w-seals | 1d93024aa | clean | clean | pass |
| w-stairs | 64a854fc8 | clean | clean | pass |
| w-park | 866c409e5 | clean | clean | pass |
| w-tidy1 | 1d4e9570c | clean | clean | pass |
| w-nophone | 7f899590a | clean | clean | pass |
| w-whywait | 36510954d | clean | clean | pass |
| w-dualwield | e704dddb8 | clean | clean | pass |
| w-routetable | 4f61342ed | clean | clean | pass |
| w-baalrestart | 769efe3be | clean | clean | pass |
| drillrows | 4b28465e8 | clean | clean | pass |
| w-nofallback | 433f10040 | clean | clean | pass |
| w-rogue | 223a898ad | clean | clean | pass |
| w-lastchar | 68f5c6e02 | clean | clean | pass |
| **w-apiadd** | c0a43829d | **CONFLICT** | - | not run |

## w-apiadd conflict (the only failure)

12 golden files conflict, all `internal/watch/testdata/quests/{awaiting,next-alldone,next-level,offers,offers-ether,running}-{paladin,sorceress}.json` (one-line JSON each).

Nature: w-apiadd appends `"words":{"caption":...,"strip":{...}}` to each golden. The stack before it (act3chain/gidskip/act2chain line) changed the same one-line files: Gidbinn quest `auto` flags (`blade_old_religion` autoOk false / auto "never", NPC Ormus instead of Hratli), `arcane_sanctuary` and other chunk entries. Both sides edit the single line, so git cannot merge it, and a hand merge is wrong.

Fix for the owner: after merging the stack (or origin/main once w-gidskip is in), take the main side of the 12 files and regenerate them with the Quests goldens update flag of `internal/watch` (so the new `words` block rides on the current quest list), then rerun the 5 packages. Not fixed here (held branches untouched).
