# Security review: symlinks in the d.idle update extractor (darwin)

> status: current (card updreview). Reviewed tree: origin/main at ce2668dc4, which contains a2e3172a9 (uiextract) and be6bb4a6f (winfix5). Read-only review; no code or test changed.

Question: is it safe to ship the Flutter `.app` bundle (framework links such as `Versions/Current -> A`) through `internal/didleupdate` on macOS?

**Verdict: SAFE TO SHIP.** No exploitable path found. Two medium hardening items (tighten the extractor link rule to the packer's rule; run the darwin tests in CI) are recommended but do not block, because the archive bytes are hash-checked against the signed manifest before any entry is created.

Tags: V = read in the code at the reviewed tree or run; U = not verified. Prior work this builds on: TASK-69127 (review of the uiextract tip, SAFE TO MERGE), TASK-69123 (adversarial tests), docs/probes/extract-apfs-codesign-2026-12-11.md (APFS and codesign on the lab Mac).

## Tests run

On the worker host, `nice -n 19 go test -count=1 -run 'Link|Extract|Stage|APFS|SafeLink' ./internal/didleupdate/ ./cmd/didleapp/ ./cmd/didlepack/`: ok, exit 0 (V). This is Linux: `darwin_apfs_links_test.go` (`//go:build darwin`) did not run here. Its last macOS run is the lab Mac probe above (V there, not re-run by me).

## 1. What is verified before extraction (the main defence)

- Manifest signature: `Client.Check` verifies `release.json` against the pinned keys (`Verify(raw, sig)`, internal/didleupdate/fetch.go:298) before a `Release` exists (V).
- Archive: `Client.Download` streams the body through SHA-256 and a size cap (`a.Size+1`), compares with the signed `a.SHA256`, deletes the `.part` on any mismatch and only then renames it to its final name (fetch.go:376-404) (V).
- `Stage` is called only with the path `Download` returned (adapter.go:240-248, cmd/didlebundle/update.go:177-190) (V). Those are the only `Stage` callers and `Stage` is the only caller of `ExtractTarGz`/`ExtractZip` outside tests (V, grep).

So an attacker who controls the archive but not the signature cannot get one byte to the extractor. Everything below is defence in depth: it matters for a bug in the verification step, or for a signed archive built from a bad input tree.

## 2. Concerns, one by one

| # | Concern | Finding | Tag |
|---|---|---|---|
| 1 | Hash checked over the whole archive before any link? | Yes, the full file is hashed before the rename; extraction starts after (section 1). | V |
| 2 | TOCTOU between hash and extraction | `Stage` re-opens the archive by path (stage.go:92). A process that can write `<bundle>/.upd/dl` between `Download` and `Stage` could swap the file. That process can already write the bundle itself, so no new power. Low, see fix L1. | V |
| 3 | Link first, then a file written through it | `admit` runs `noLinkOnPath` (Lstat of every existing prefix inside dst) once any link exists (extract.go:176-205); files are opened `O_CREAT|O_EXCL` (extract.go:296), which also refuses a final-component link. Tests: `write_through_*`, `TestAdmitRefusesPathThroughRealLink`. | V |
| 4 | A later entry replaces an earlier validated link | Duplicate names refuse case-insensitively (extract.go:157-160); `symlink` refuses when `Lstat(p)` finds anything (extract.go:270, be6bb4a6f), and `os.Symlink` never replaces. | V |
| 5 | Directories that are links | A link is admitted as a non-directory (`admit(name, false)`), so any later entry under it refuses as "parent path is a file" (extract.go:168) before the Lstat walk. Link chains (`bin/a -> b`, `bin/b -> ../d2d`) are covered by the same walk. | V |
| 6 | Case-insensitive aliasing (`Versions` vs `versions`) | The `seen` map is keyed by `strings.ToLower` (extract.go:157); a later path under a case-variant of a link hits the parent-is-file rule. | V |
| 7 | Unicode NFC/NFD and other folding | `ToLower` does not fold normalization, but once a link exists the Lstat walk asks the real file system, so whatever APFS (or HFS+, including its ignorable code points) folds is seen. Before the first link exists, aliasing only merges directories or collides files (`O_EXCL` refuses). Verified on APFS by the lab Mac probe; other folding corners U (the probe says so too). | V (code), V (probe), U (corners) |
| 8 | `.`, `..`, empty, trailing dot or space segments | Refused in names (extract.go:91-101). In link targets: leading `..` only, no `.`, empty or late `..` segment, at least one name after the `..` run, and the climb may not exceed the link's own depth (extract.go:226-245). | V |
| 9 | Link chains escaping the root | Every admitted link resolves to a strict descendant of the root (resolved has at least one segment; its parents are real directories by #3), so any composition of links also stays below the root. `SafeLinkTarget` is lexical, which is sound only because of the no-link-on-path invariant; the code comment says this. | V |
| 10 | Links into user data (`data/`, `.upd/`) | The resolved top-level name must be a program item (extract.go:259); `data` and `.upd` are not, and the allow-list is case-sensitive, so `../Data` refuses. | V |
| 11 | Hard links | `tar.TypeLink` falls to the default branch and refuses (extract.go:391); zip links refuse (extract.go:449). | V |
| 12 | Devices, fifos, sockets, sparse, GNU extensions | Default branch refuses every type except Dir, Reg, Symlink (extract.go:383-392); zip special modes refuse (extract.go:449). | V |
| 13 | Size and count (bombs) | `MaxEntries` 20000, per-file `MaxFile` 1 GiB via `LimitReader(declared+1)`, `MaxTotal` 4 GiB, `MaxLinks` 256 (extract.go:37). `MaxTotal` is checked after the file is written, so the tree can overshoot by up to one `MaxFile` before refusal. Low, fix L2. Space is pre-checked from the signed `UnpackedSize` (stage.go:82). | V |
| 14 | MaxLinks for a real Flutter app | Each framework carries about 4 links (`Versions/Current`, binary, `Resources`, maybe `Headers`/`Modules`); with plugin frameworks this is well under 256. A bundle over the cap is refused, an availability issue only. | U (count not taken from a real release build) |
| 15 | File modes | setuid, setgid, sticky refuse; everything else becomes 0755 or 0644 (extract.go:300-308, 402-414); directories always 0755; no xattrs are applied (Go's tar reader exposes them only in PAX records, which the extractor ignores). | V |
| 16 | Windows-style paths on darwin | Backslash, colon, NUL, control characters, `<>"|?*` and device names refuse in names (extract.go:72-101); backslash, colon and NUL refuse in link targets (extract.go:218). | V |
| 17 | Staging location and permissions | `<bundle>/.upd/new`, created 0755 inside the user's bundle; `newTree` requires it empty (extract.go:141-147); on failure `RemoveAll` (which does not follow links) removes it (extract.go:354-358). Same trust domain as the bundle. | V |
| 18 | Link targets later replaced by an update | The swap renames whole top-level items (swap.go:201-208, 288); a link resolves against the tree it was extracted with. During a swap a link in new `bin/` may briefly see old `d2d/`; that is old signed content, not an escape. Prev generations are kept as whole trees under `.upd/prev-*`, and a link cannot climb above its own root, so a prev link cannot reach the live tree. `OSFS.CopyTree` (data backup only) skips links rather than following them (swap_fs.go). | V |
| 19 | DARWIN gate bypass | `stageLimits(l, runtime.GOOS)` overwrites `AllowLinks` whatever the caller passed (stage.go:72, 219-225); `runtime.GOOS` is a build-time constant and there is no env var or flag. `TestStageLimitsGate` covers it. But `Limits.AllowLinks` is exported and `ExtractTarGz` is exported, so a future caller outside `Stage` could turn links on anywhere. Low, fix L3. | V |
| 20 | Extractor rule looser than the packer rule | The packer admits a link only under `bin/didle-ui.app/` and resolving inside it (cmd/didlepack/ui.go:33-47). The extractor admits a link anywhere in any program item, pointing at any program item (extract.go:248-262): e.g. top-level `didle -> bin/x` or `VERSION -> d2d/y`. Not an escape, but it widens what a signed-but-wrong archive can redirect (the launcher's own entry point). Medium, fix M1. | V |
| 21 | The install twin (cmd/didleapp) | `copyTree` checks each source link with `SafeLinkTarget(rel, t, 0)` only, without a program-item or app-scope check (cmd/didleapp/install.go:228-238). Links stay below the copied root, so no escape; the source is the user's own download. WalkDir does not follow links, so nothing is written under a copied link. Low, fix L4. | V |
| 22 | darwin tests never run in CI | `ci.yml` runs Linux and Windows only; `didle-mac-bundle.yml` (macos-15) runs no `go test`. `darwin_apfs_links_test.go` and the darwin rows of the adversarial test run only when someone runs them on the lab Mac. The Lstat guard is the only defence for the normalization cases (#7), so a regression there would go unseen. Medium, fix M2. | V |
| 23 | Path length for the real app | `MaxPath` 200 includes the `didle-<version>/` wrapper and `bin/didle-ui.app/Contents/Frameworks/...`; Flutter asset paths under `flutter_assets/packages/...` can approach it. Availability only. | U |

## 3. Fixes (none blocks shipping)

- **M1** extract.go:248-262: give `Limits` a link scope (for example `LinkScope string`, set by `Stage` to `bin/didle-ui.app` on darwin) and require both the link name and its resolved target to sit under it, the same rule as `checkUILink` (cmd/didlepack/ui.go:35-47). Better: move `checkUILink`'s logic into `didleupdate` and call the one function from both sides.
- **M2** .github/workflows/didle-mac-bundle.yml: add a step `go test -count=1 ./internal/didleupdate ./cmd/didleapp` on the macos-15 runner, so the APFS and darwin rows run on every change.
- **L1** stage.go:92-108: hash the bytes while extracting (wrap the reader in a SHA-256 tee and compare with `a.SHA256` before writing READY.json), or have `Download` return the open file. Closes the re-open window.
- **L2** extract.go:310-344: refuse when `t.total+declared > MaxTotal` before creating the file.
- **L3** extract.go:248-251: refuse links in `symlink` when `runtime.GOOS != "darwin"` as well, so the gate does not depend on every caller going through `Stage`.
- **L4** cmd/didleapp/install.go:235: apply the same app-scope rule as M1 when copying the bundle.

## 4. Proposed tests (not added in this run)

Fails today, passes after M1 (put in extract_links_test.go, skipped on Windows like its neighbours):

```go
func TestExtractLinkOutsideUIAppRefused(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need a privilege on Windows; links are darwin-only")
	}
	lim := DefaultLimits
	lim.AllowLinks = true
	cases := map[string][]ent{
		"top-level launcher redirected": {{name: "bin/x", body: "x"}, lnk("didle", "bin/x")},
		"link in d2d":                   {{name: "d2d/a", body: "x"}, lnk("d2d/b", "a")},
		"app link leaving the app":      {{name: "d2d/a", body: "x"}, lnk("bin/didle-ui.app/l", "../../d2d/a")},
	}
	for name, es := range cases {
		t.Run(name, func(t *testing.T) {
			if err := ExtractTarGz(bytes.NewReader(mkTar(t, es)), filepath.Join(t.TempDir(), "x"), lim); !errors.Is(err, ErrArchive) {
				t.Fatalf("accepted: %v", err)
			}
		})
	}
}
```

(`mkTar` and `ent` are the helpers in extract_test.go:26.)

Fails today, passes after L2: two regular files of `MaxTotal/2+1` bytes each with `MaxFile` large enough; assert the second is refused and that the second file was never created (`os.Lstat` on its path reports not-exist after the refusal is caught before `RemoveAll`, i.e. test through a `createFile` seam counter).
