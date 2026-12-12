# Security review: tar symlinks in the update extractor (TASK-69110, uiextract)

> status: second-agent security review required by TASK-69110 before merge. Reviewed tip `agent/uiextract` 43db8533c (in the merge gate as #3021 at review time, not yet on origin/main). Reviewer: independent Opus agent, read-mostly; tests run on the head box only (per-package `go test -p 1`). Tags: V = read in the code at 43db8533c or run, S = reasoning, U = not checked.

## Verdict

**SAFE TO MERGE.** No blocker, no high, no medium. Five low or informational notes below; none needs a change before merge.

## Threat model and where extraction sits

- The archive is the attacker. It reaches `Stage` only after: the manifest signature is checked before the manifest is parsed (V `internal/didleupdate/fetch.go:298`, `Verify(raw, sig)`), and the downloaded asset's size and SHA-256 are checked against that signed manifest before the `.part` file is renamed into place (V `fetch.go:399`). Both callers (`cmd/didlebundle/update.go:177-188`, `internal/didleupdate/adapter.go:224-240`) call `Download` and then `Stage` on the returned path. Extraction therefore runs AFTER verification (V).
- Consequence (S): an attacker who can make an archive extract at all already holds the signing key and ships arbitrary executables (`didle`, `bin/*`). The link rules are defence in depth against a buggy or compromised build pipeline and keep the "never touches data/ or .upd/, never writes outside the bundle" invariants true. Findings are ranked with that in mind.
- No privileged step follows (V): the updater runs as the user, `fileMode` refuses setuid, setgid and sticky (`extract.go:293`), the only `Chmod` in the install copy is on a file just created with `O_EXCL` (`cmd/didleapp/install.go:252,263`), `RemoveAll` does not follow links, `OSFS.Exists` uses `Lstat` (`swap_fs.go`), `OSFS.CopyTree` (data backup) skips links, and the swap moves whole top-level items by rename (`swap.go` `swapItem`), so every link keeps its directory chain and its relative meaning.

## How the link rule holds (V read, S argument)

1. `SafeLinkTarget` (`extract.go:212`): target non-empty, relative, no backslash, colon, NUL or control char, at most `MaxPath`; only leading `..`; no empty, `.` or late `..` segment; climbs no higher than the link's own depth; the first resolved segment must be a program item (`extract.go:259`, case-sensitive map, so `Bin`, `DATA`, `.upd` are refused).
2. `noLinkOnPath` (`extract.go:185`, run from `admit` once any link exists, `extract.go:176`) refuses any entry whose real path (Lstat walk) passes through or lands on a symlink; `os.Symlink` refuses an existing path (`extract.go:270`); the lower-cased `seen` map refuses duplicates and children of a non-directory.
3. Together (induction, S): a link's own directory chain contains no link, so its leading `..` climbs the lexical directories and stays at or below the root; every later segment is a real directory, a file, or another link that by the same rule resolves below the root into a program item. No chain of links can leave the root or reach `data/` or `.upd/`, either in `.upd/new` or after the swap into the bundle. Loops are possible and harmless (ELOOP at use).
4. Off everywhere but macOS: `stageLimits` (`stage.go:219`, called at `stage.go:72`) sets `AllowLinks = (GOOS == "darwin")` and `MaxLinks = 0` otherwise, whatever the caller passed (V `TestStageLimitsGate`). Zip links stay refused by mode (`extract.go` zip branch); hard links, devices, fifos and any other type fall to the default refusal (`extract.go:381` area).
5. Unicode and case folding: the lower-case map cannot see APFS normalization folding; the Lstat walk can. The lab Mac probe (`docs/probes/extract-apfs-codesign-2026-12-11.md` on agent/extractmac a4808a278) shows the NFC/NFD cases refused on APFS. Not re-run here (S, cited).

## Adversarial tests run (V)

Scratch detached worktree at 43db8533c, reviewer file `internal/didleupdate/zz_review_links_test.go` (not committed anywhere; cases listed so they can be re-created). Command: `go test -p 1 -count=1 ./internal/didleupdate/ ./cmd/didleapp/` on the head box: both `ok`, reviewer tests included.

Refused (each also checks nothing was written next to the destination and the destination was removed):
- top-level dir link `bin -> d2d` then `BIN/x`; implicit dir `bin/a/x` then link `bin/a`; link below a link (`bin/l -> ../d2d`, then `bin/l/m`); dir entry through a top-level dir link (`licenses -> bin`, then `licenses/sub/`)
- cased program item and data targets (`../Bin/x`, `../Data`); non-ASCII target written as a PAX `linkpath` (`../../étc`); a long PAX linkpath with a late `..` after 60 segments; wrapper-relative climb (`../../didle-0.2.0/bin`); top-level `VERSION -> ../VERSION`
- setuid and setgid regular files; block device; on `stageLimits(..., "linux")` a symlink and a hard link to a file inside
- a 64 MB zero gzip bomb with `MaxFile = MaxTotal = 1 MB`

Accepted and checked with `filepath.EvalSymlinks` to resolve inside the root: forward through a dir link (`bin/b -> a/real`), a link that climbs exactly to the root (`d2d/lib/up -> ../../bin`), a chain through it (`bin/c -> ../d2d/lib/up/b`), a top-level `VERSION -> bin/v`.

The author's own hostile table (`extract_links_test.go`: absolute, drive letter, backslash, late and only dot-dot, into data/.upd, write through dir link and chains, case collision, count cap, long chains, loops) also passes. Not run here: macOS (no lab Mac use in this review).

## Findings

| # | Sev | Where | Finding | Exploit sketch / why not | Smallest fix |
|---|---|---|---|---|---|
| 1 | low | `stage.go:92-99` | `Stage` reopens the archive by path; the hash was checked by `Download` on a file that sits in `<bundle>/.upd/dl`. | Not exploitable: replacing the file between `Download` and `Stage` needs write access to the bundle, which already lets the attacker replace `didle` itself (same user). | Optional: hash while extracting (TeeReader into SHA-256, refuse at EOF before READY.json) so Stage does not rely on the caller. |
| 2 | low | `extract.go:212` | Link target segments are not run through the entry-name rules (Windows-reserved names, trailing dot or space, `<>"\|?*`). | Not exploitable: links exist only on darwin, and the segments are names inside the root; at worst a dangling link. | None needed; if wanted, apply the `cleanName` segment checks to the target segments after the leading `..`. |
| 3 | low | `stage.go:219` | `stageLimits` forces links ON for every darwin stage, so a darwin caller cannot opt out. | Not a vulnerability; a design choice that the card states. | Document it in the `StageOptions.Limits` comment (one line). |
| 4 | low | `cmd/didleapp/install.go:235` | The install copy calls `SafeLinkTarget` without the program-item check and without a real-tree walk. | Not exploitable: the source is the bundle inside the signed `.app` (trusted input); `WalkDir` never descends into a link, so no entry is copied through one, and `copyFile` uses `O_EXCL`. | None; the comment in `TestSafeLinkTarget` already says the install copy does not restrict top-level names. |
| 5 | info | `extract.go:176,185,270` | The safety argument depends on BOTH the Lstat walk and the `EEXIST` refusal; the lower-case map alone is insufficient on APFS. | A future refactor that drops either reopens write-through on APFS (S). | Keep `TestAdmitRefusesPathThroughRealLink`; the APFS probe rows should become a darwin CI test when a Mac runner exists. |

Not findings (checked): dangling links are accepted and harmless; `checkVersionFile` and `Validate` (`os.DirFS`) follow links but every link resolves inside the root; `RunSelfTest` execs `<bundle>/didle`, which may be a link to a program item (inside); rollback and `prev-<from>` keep links as links (V `TestApplyHappy` link checks); tar `TypeXGlobalHeader` is refused by the default branch (availability only, didlepack writes with Go's `archive/tar`, S).

## Recommended actions

- Merge uiextract as is (with extractsec c0627fef9 for the GOOS-aware adversarial rows).
- Optional follow-ups, one small card if wanted: findings 1 and 3.
