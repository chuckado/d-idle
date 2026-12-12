# Update extractor links on APFS and codesign (2026-12-11)

> status: probe result for agent/uiextract (43db8533c, TASK-69110 AC4) and agent/extractsec (45a740083). Tags: V = run on the lab Mac mini (M4, macOS, Go 1.26.3, arm64) through labrun on the lab Mac; no window, no desktop. Tree under test: extractsec merged onto uiextract (extractsec alone lacks `Limits.AllowLinks`).

## Result in one line

No admitted-but-should-refuse case found (V). The bundle with Flutter-style symlinks extracted by the new extractor passes `codesign --verify --strict --deep` after the recorded ad-hoc recipe (V). TASK-69110 AC4 can be ticked.

## 1. Go tests on the Mac (V)

`go test -count=1 -p 1 ./internal/didleupdate ./cmd/didleapp` at the uiextract tip (adv file moved away): both ok (didleupdate 40 s, didleapp 0.2 s). With `extract_links_adv_test.go` added, all uiextract tests pass (TestExtractSafeFrameworkLinks, TestExtractHostileLinksRefused incl. link_case_collision and write_through_*, TestAdmitRefusesPathThroughRealLink, TestExtractLinkLoopAndCount, TestSafeLinkTarget, TestDarwinExtractKeepsSignatureAndRuns). In `TestExtractAdversarialLinks` 3 of 5 rows FAIL on macOS, all test-side assumptions, none a vulnerability:

- "chain at the cap of 256": the test compares `EvalSymlinks` output with `dst`; macOS temp dirs sit under `/var`, which is a link to `/private/var`, so the prefix check fails. The extraction itself was fine. Fix in extractsec: `EvalSymlinks(dst)` first.
- "NFC and NFD names ... stay links" and "file under a link whose name differs in normalization": written as Linux behaviour (two distinct names). On APFS the second name is the same directory entry and the extractor REFUSES it (`path runs through a symlink`). Refusal is the safe outcome; the rows should be gated on `runtime.GOOS` or expect refusal on darwin.

## 2. APFS facts and the new Mac-only cases (V)

APFS here folds Unicode normalization: a file created as NFC `café` is found by its NFD name (`foldsNormalization` in the test; the test skips where the volume does not fold). Case folding as expected.

`internal/didleupdate/darwin_apfs_links_test.go` (`//go:build darwin`, TestAPFSNameFoldingCannotWriteThroughLink), every case must be refused and nothing may appear under the link target:

| case | outcome |
|---|---|
| NFD file under an NFC link to d2d | refused, `path runs through a symlink` (the real-tree Lstat guard; the lower-case name check cannot see it) |
| NFD link over NFC link | refused, same |
| NFD directory entry over an NFC link | refused, same |
| NFC link over an NFD regular file / NFD directory | refused, `a link over an existing path` (symlink EEXIST) |
| file under `bin/LNK` after link `bin/lnk` | refused, `parent path is a file` |
| link `bin/F` after file `bin/f` | refused, `duplicate name (case-insensitive)` |
| link target `../D2D/end`, `../Data/x`, `../DIDLE/y` (differs by case from a program item) | refused, `link target is not inside a program item` (the item map is exact-case, so the stricter side wins) |

Nothing was admitted that should be refused. The Lstat guard is the only defence for the normalization cases and it holds on APFS; keep it (a change that dropped `noLinkOnPath` would fail rows 1 to 3). U: other folding corners (compatibility forms, Unicode versions differing between Go's ToLower and APFS) are not enumerated; they matter only after a link exists, and then the guard looks at the real tree.

## 3. AC4: codesign on an extracted symlinked bundle (V)

`TestAPFSFlutterBundleExtractsAndVerifies` builds a `didle_ui.app` shaped like the Flutter spike (Contents/MacOS executable, `App.framework` and `FlutterMacOS.framework` with `Versions/A`, `Versions/Current -> A`, `App -> Versions/Current/App`, `Resources -> Versions/Current/Resources`), signs it with `experiments/flutter-mac/resign-adhoc.sh` (the recipe of docs/research/flutter-codesign-recipe-2026-12-10.md), packs it as a tar.gz with symlinks and wrapper `didle-spike/bin/`, extracts with `ExtractTarGz` (`AllowLinks`), then runs `codesign --verify --strict --deep --verbose=2` on the extracted app: exit 0, links still links. Control: after changing one byte of a framework resource the same command fails (`a sealed resource is missing or invalid`). The test binary stands in for the Mach-O files; the real spike archive was not re-extracted here (the earlier w-symlinks round trip in the recipe doc, section 3, did that).

Not covered: Gatekeeper/quarantine, launching the extracted app, notarization (U, recipe doc section 4).

## 4. Dead end

The recipe's earlier failure ("nested code is modified or invalid") was a stale outer seal, not the symlinks; re-signing inside-out cures it (recipe doc section 1).
