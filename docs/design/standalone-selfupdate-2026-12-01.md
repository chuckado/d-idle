# Stand-alone d.idle: user-clicked self-update (design, 2026-12-01)

> status: design (card selfupdate-design). Nothing here is built. Builds on [research/standalone-release-and-update-2026-12-01.md](../research/standalone-release-and-update-2026-12-01.md) (merged), [standalone-bundle.md](../standalone-bundle.md), [standalone-windows.md](../standalone-windows.md), [self-update-release.md](../self-update-release.md) and [self-update-client.md](../self-update-client.md) (the container updater). Tags: V = read in this repo (file named), U = unverified or from memory. Classic 1.14d only; D2R is out of scope.
> status: key decision of 2026-12-01 applied: the bundle reuses the existing updater key (environment `app-release`, secret `D2SIGN_PRIVATE_KEY`, public key `deploy/d2d-container/pubkeys/current.pub` embedded as `container-current.pub`); older lines about a separate `didle-release` key are superseded.
> Note: no backlog card with `owns: docs/design/standalone-selfupdate-2026-12-01.md` exists in this worktree; the coordinator creates it at merge (ownership check).

## 0. User decisions this design follows (2026-12-01, from the brief)

Tags `didle-v<semver>` in both repos; one GitHub Release per version on the public bot repo; coordinator builds `0.1.0-rc1` by hand, then a bot-repo CI job makes a DRAFT Release from `0.1.0` and a person publishes; Windows zip only (plus a Linux archive); no Authenticode for the beta; the update is USER-CLICKED and built now (button or `didle --update`), never automatic, nothing downloaded without a click; the check runs on a click AND, only if the opt-in setting `update_check` (default off) is on, once at startup, where it only shows a message; D4: opt-in user-clicked downloads only, the project hosts no game files.

## 1. What is reused and what is new

- V Reused as is (package `internal/selfupdate`): strict manifest parse and validation, `Sign`/`Verify` (base64 Ed25519 over the exact manifest bytes, any of several trusted keys), `ParseVersion`/`CompareVersions` (strict `x.y.z`), key encode/decode, `Fingerprint`, and the `cmd/d2sign` tool (`keygen`, `manifest`, `sign -key-env`, `verify`, `summary`) (`manifest.go`, `docs/self-update-release.md`).
- V Not reusable unchanged: the manifest type (`files[].dest` is a container directory, no OS or arch, `min_image` and `compat.bot_api` are container ABI), the tar.gz-only unpack, the `current` symlink store (`store.go`), and the fetch client's tag filter shaped for `app-v*` and one asset set (`fetch.go`: `ghRelease`, `Latest`). Windows has no symlink guarantee and ships a zip.
- Decision: a NEW package `internal/didleupdate` for the portable line, importing `internal/selfupdate` for signing, versions and keys; it does not edit `internal/selfupdate` (owned by the container updater; both stay independent). Its manifest is `schema: 2` with a different shape (section 3), so a portable updater can never parse a container manifest as its own, nor the reverse (V: `strictDecode` refuses unknown fields, `manifest.go`).
- V The dashboard hook already exists: `watch.Updater` is a small interface (`Status() selfupdate.Status`, `Check`, `Download`, `Apply`, `Cancel`, `Rollback`, `Inbox`, `MarkSeen`) with the banner, `/api/update/*` routes, token plus origin checks on POSTs, and "nothing downloads or applies without a click" (`internal/watch/update.go`, `docs/self-update-client.md`). The new package supplies an implementation of that interface, so the page and its tests are reused.

## 2. Where the code runs

- `didle` (the launcher, `cmd/didlebundle`) owns the bundle folder, the single-instance lock and the process start, so it owns APPLY. It is the only program that ever swaps files (V lock: `data/didle.lock`, flock or `LockFileEx`, `lock_unix.go`, `lock_windows.go`).
- CHECK, DOWNLOAD, VERIFY and STAGE are `internal/didleupdate` functions, callable from (a) `didle --update` and (b) d2bot's watch page through the `watch.Updater` adapter, with the bundle root given by the launcher in `DIDLE_BUNDLE_DIR` (new env, U: d2bot reads it only when set; absent means no update UI, the same rule as `D2BOT_UPDATE_DIR` today, V `cmd/d2bot/update.go`).
- Staging is therefore possible while the game runs; applying is only ever at the next start of `didle`, after it holds the lock, with nothing of the bundle running. The dashboard says "Update 0.2.0 is ready: stop didle (Ctrl+C) and start it again". A later slice may add a "Restart now" button; not needed for the first cut.
- The launcher never runs a downloaded file before the signature and every hash pass, and never runs anything from the staging folder except the new `didle` self-test (section 7, step 6) after the swap.

## 3. Release assets and manifest

One GitHub Release per version, tag `didle-v<semver>` (rc: `didle-v0.1.0-rc1`). Assets (naming is `didle-<version>-<os>-<arch>.<ext>`; V today's naming target in the research doc section 1 is `didle-<ver>-linux-x86_64` and `didle-<ver>-windows-x86_64.zip`; this design fixes the spelling):

| Asset | Content |
|---|---|
| `didle-0.1.0-linux-x86_64.tar.gz` | the bundle folder content (what `didlepack --tar` writes), top level `didle`, `bin/`, `d2d/`, `licenses/`, `SOURCE.txt`, `VERSION` |
| `didle-0.1.0-windows-x86_64.zip` | same for Windows (`didle.exe`, `.exe` programs, DLLs next to `d2d.exe`) |
| `MANIFEST.json`, `MANIFEST.json.sig` | signed, one per release, covers both OS archives |
| `SHA256SUMS` | the three hashes above for humans (the manifest is what the updater trusts) |
| `SOURCE.txt` | the GPL source offer (as today) |

Archives hold NO `data/` entry (the packer builds a bundle, not user state; the extractor refuses `data` anyway, section 6). The manual path (download, unzip into a new folder) keeps working and stays the documented fallback; the signed manifest is only for the self-update.

`MANIFEST.json` (schema 2; canonical bytes from `d2sign manifest`-style marshalling, a `didle` sub-command or a flag, slice 1):

```
{ "schema": 2, "kind": "didle-portable", "version": "0.2.0", "seq": 5, "issued": "<RFC 3339>",
  "channel": "stable", "notes": "<short text, plain>",
  "min_updatable_from": "0.1.0",
  "data_schema": 1,
  "source": { "bot": "<tag>", "d2d": "<tag>", "offer": "SOURCE.txt" },
  "assets": [ { "os": "linux", "arch": "x86_64", "name": "didle-0.2.0-linux-x86_64.tar.gz",
                "sha256": "<64 hex>", "size": 123, "unpacked_size": 456 },
              { "os": "windows", "arch": "x86_64", "name": "didle-0.2.0-windows-x86_64.zip", ... } ],
  "revoke": { "versions": [], "min_version": "" } }
```

- U `seq` is monotonic across releases (same rule as the container manifest, V `docs/self-update-release.md`); the updater keeps `seq_floor` in `data/update/state.json` and refuses a manifest whose `seq` or `version` is below it (anti-rollback to a vulnerable build). An rc has its own seq like any release; `channel` is `stable` or `rc`, and `rc` is offered only when `update_channel` is `rc` (new setting, default `stable`, U).
- `data_schema` is the `didle.json` schema (V `SettingsSchema`, `settings.go`) the release writes; an updater whose current `data/didle.json` schema is NEWER than the release's refuses (a downgrade guard) and says why. U: whether bot store versions need a similar field; they refuse newer files on their own (V `internal/store/file.go`, research doc section 0).
- Revocation: the `revoke` block of a manifest the updater accepted (a revoked CURRENT version prints a warning with the replacing version); no separate REVOKED file in the first cut (U: add later if a bad release must be pulled from users who see only the older manifest).
- Strict decode: unknown fields, trailing data, a `name` with a path separator or `..`, an unknown `os`, an `sha256` that is not 64 lower-case hex, `size` above the cap (default 600 MB, U: real size unknown until a bundle exists) are all errors.

## 4. Verifying: key, signature, hashes

- The public key is EMBEDDED in the binary: `internal/didleupdate/pubkeys/*.pub` through `go:embed`, one file per key, at most two (current and next, for rotation; V the container design keeps two, `docs/self-update-release.md`). It is the SAME pair as the container updater (decision 2026-12-01): `deploy/d2d-container/pubkeys/current.pub`, embedded as `container-current.pub`.
- Order (V pattern from the container engine, `docs/self-update-client.md`): fetch `MANIFEST.json` and `.sig`, size-capped; `Verify(keys, raw, sig)` first, then parse; only then is any field believed, including the asset URL host (only `github.com`, `api.github.com`, `*.githubusercontent.com`, also on redirects, V the container client's allow-list); then compare `seq` and version; then download the one archive for this `os`/`arch` to `data/update/dl/` with the size from the manifest as a hard cap and a streaming SHA-256; mismatch of size or hash deletes the file and fails. Signature failure never writes the ETag or any state.
- An unsigned or differently signed draft in the Release list is simply a version the updater cannot verify: refused, the old install untouched.

### Private key custody (never generated or printed by an agent)

1. No new key pair (decision 2026-12-01): the bundle reuses the container updater's pair, whose private key already exists in the user's custody (V `docs/self-update-release.md`). The public key is `deploy/d2d-container/pubkeys/current.pub`, embedded in the didle binary as `container-current.pub`; no keygen step.
2. Nothing to commit for the key; keep the existing `.key` offline with its backup. A lost key means no more updates can be signed for installed copies. Rotation: as for the container (a release signed by the old key that embeds the NEXT public key first).
3. The key is the existing GitHub Environment secret `D2SIGN_PRIVATE_KEY` in environment `app-release` (required reviewer planned, but NOT set: V 2026-12-12, the environment has none; docs/self-update-didle.md "Environment protection") on the bot repo, so a draft-creating job cannot sign without a human approval (V `docs/self-update-release.md` "Turning it on"). Agents and the coordinator never see the value.
4. rc1 is built by hand; to test the whole path it needs a signature, so the user signs the rc1 `MANIFEST.json` on their machine (`d2sign sign -key FILE -in MANIFEST.json`, V) or runs the CI sign job once. rc1 itself must already embed the public key, so key generation comes BEFORE the rc1 build.

## 5. Layout, what is replaced, what is kept

V bundle (`standalone-bundle.md`): `didle(.exe)`, `bin/`, `d2d/`, `licenses/`, `SOURCE.txt`, `VERSION`, `data/`. V `D2D_USER_DIR=<bundle>/data` on every OS since 2026-12-01, so the hero save is `data/save/` and the bundle folder is the whole backup (`standalone-windows.md` section 7; U on a PC for the Windows legs).

- Replaced as a unit ("program items"): `didle(.exe)`, `bin`, `d2d`, `licenses`, `SOURCE.txt`, `VERSION`. The item list is an allow-list in code; the archive may contain only these top-level names (anything else, including `data`, `update`, `.upd`, makes the whole archive refused: this is also the guard against a hostile archive writing user state).
- Never touched: `data/` (settings `didle.json`, `save/` hero files, `watch.token`, `patch/LODPatch_114d.exe`, stores, logs) and the user's Diablo II folder (read in place, V). Windows legacy heroes in Documents (V `savedir.go` message) are not touched either.
- Update working area: `<bundle>/.upd/` (same volume as the bundle so renames are atomic; not inside `data/`, so data backups and a `--data` move do not carry it; a hidden dot name so it does not look like user state). `state.json` (seq floor, version floor, ETag, last check) lives in `data/update/` because it is per-install state, small, and should follow the data.
- If `--data` or `DIDLE_DATA` points elsewhere, nothing changes: program items are always relative to the bundle folder, user state is wherever it is.

## 6. Staging (safe to do while the game runs)

1. Preconditions: free disk space at least `size + unpacked_size` times 1.2 on the bundle's volume (Linux `syscall.Statfs`, Windows `GetDiskFreeSpaceEx` through `syscall.NewLazyDLL`; stdlib only, no `x/sys`, U that this is enough). Too little: stop with the numbers, nothing written. Any ENOSPC later is handled the same way (section 9).
2. Download to `.upd/dl/<name>.part`, verify size and SHA-256, rename to `<name>`.
3. Extract to `.upd/new/` with a hardened extractor (tar.gz for Linux reuses the idea of `selfupdate.Unpack`: regular files and directories only, no absolute path, no `..`, no links or devices, entry count and total size caps, V `store.go`; a NEW zip extractor for Windows with the same rules plus: reject names containing `:` or reserved device names such as `NUL`, trailing dots or spaces, and a path that would exceed the 255 character rule the launcher already enforces on Windows, V `standalone-windows.md` section 8). Preserve the executable bit on Linux from the archive mode; refuse setuid.
4. Validate the staged tree with the same `FindLayout` the launcher uses at start (V `layout.go`: each program exists and is executable, `licenses/` and `SOURCE.txt` present) and check `VERSION`'s first line equals the manifest version.
5. Write `.upd/READY.json` last (manifest version, seq, the manifest bytes' SHA-256), fsync file and parent directory (the Windows directory fsync is a known no-op, V `syncdir_windows.go`). No `READY.json` means no apply: a half-staged `.upd/` is wiped at the next start.

## 7. Applying at the next start (the swap)

Runs at the very top of `didle` (before settings, before any child), after the lock is held, only when `.upd/READY.json` exists and verifies (re-hash of `MANIFEST` bytes recorded in it is cheap; the staged files were hashed at download, and a changed `.upd` is out of scope: an attacker who can write the user's folder already owns it, U threat note).

1. Write `.upd/journal.json` `{from, to, items:[...], done:[], state:"swapping"}` (fsync).
2. Data safety copy: copy the small user state to `.upd/data-backup-<from>/` (`data/didle.json`, `data/save/`, `data/watch.token`; not logs, not the 6 MB patch exe). Failure here (disk full) aborts before any swap.
3. For each program item, in order `d2d, bin, licenses, SOURCE.txt, VERSION, didle(.exe)`: `rename(<bundle>/item, .upd/old/item)` then `rename(.upd/new/item, <bundle>/item)`, recording each completed item in `done`. Directory renames on one volume are atomic and cheap; no copying of the large `d2d/` tree. On Windows an AV scanner or Explorer can hold a handle: retry with backoff up to about 10 s, then roll back (section 8) and say "close Explorer windows in the folder and retry".
4. The launcher item is last because it is the running file. Linux: renaming over a running binary is allowed (rename replaces the directory entry; the old process keeps its inode, U from POSIX memory but standard). Windows: a running `.exe` cannot be overwritten or deleted but can be RENAMED on NTFS (U, widely observed, must be proven in the Windows drill, section 12). If the drill shows otherwise, the fallback is a helper: `didle` copies itself to `%TEMP%\didle-swap-<pid>.exe`, starts it with `--swap-from <bundle>`, exits, and the helper performs steps 3 to 8 (then the helper's own file is removed at the next start). The slice list keeps this as a toggle behind one function (`swapLauncher`).
5. Set journal `state:"swapped"`.
6. SELF-TEST BEFORE COMMIT: the still-running old process executes the NEW launcher as a child: `<bundle>/didle(.exe) --selftest-update <to>` with a 30 s limit. The new program checks: layout (`FindLayout`), `VERSION` equals `<to>`, `data/didle.json` schema is not newer than it understands, and `--version` text. It never starts d2d or touches the game. Exit 0 = pass.
7. Pass: journal `state:"committed"`, delete `.upd/new`, `.upd/dl`, `READY.json`; keep `.upd/old` as `.upd/prev-<from>` (ONE previous generation, older ones deleted) for rollback; write `data/update/state.json` (seq floor, last applied). Then the old process execs or starts the new `didle` with the original arguments (Linux `syscall.Exec`; Windows start a new process and exit with its status) so the user simply sees the new version start. Print `updated 0.1.0 -> 0.2.0`.
8. Fail (non-zero, timeout, cannot start): roll back (section 8), print why, and START THE OLD VERSION as if nothing happened (the old code is still the process running).

Why a self-test from the old process: if the new launcher is broken, it cannot repair itself; the old, working one must catch it. This is the same idea as the container boot shim (V `cmd/didleboot`: health check then automatic rollback, `docs/self-update-client.md` "not done here" list), reduced to one start.

## 8. Rollback and recovery

- Automatic (self-test failed, a rename failed): undo every journal-`done` item in reverse (`rename(.upd/old/item, bundle/item)` after moving the half-new item to `.upd/failed/`), restore nothing from `data-backup` (data was not touched: only programs moved), journal `state:"rolledback"`, keep the staged archive for diagnosis, clear the `READY` marker so it is not retried at every start (the user clicks again after a fix).
- Killed mid-swap (power cut, Task Manager): at the next start the journal says `swapping` or `swapped`. Rule: ROLL BACK. Items listed in `done` are renamed back from `.upd/old`; the first item possibly half-done is checked on both sides (present in `old` and absent live means move it back; present in `new` and live means finished). Then the normal start continues on the old version, and the dashboard offers the update again. Recovery code lives in the launcher that finds the journal, whichever version it is (the new and the old both carry it from the first release; U for an older build that predates the feature, that is why the first self-update-capable release is `0.1.0`).
- The only real hole: Windows between "rename old `didle.exe` away" and "rename new one in" there is no `didle.exe` (microseconds). A kill exactly there leaves the folder without a launcher; recovery is documented in the README: copy `.upd/old/didle.exe` back, or unzip the release again over a new folder and move `data/`. U, accepted.
- Manual: `didle --rollback` (also a "Roll back to 0.1.0" button when `.upd/prev-*` exists): swaps program items back using the same code path and journal in the opposite direction. Data is NOT rolled back by default: a newer data file stops an older bot loudly (V `ErrFutureVersion`, research doc section 0), which is safe, so if the update migrated data the user is told and can run `didle --rollback --restore-data` to restore `.upd/data-backup-<from>/` (progress since the update is lost: confirm prompt, and the current `data/` is first moved to `.upd/data-after-<to>/`, never deleted).
- Disk: the previous generation costs about one bundle (U, size unknown). `.upd/prev-*` is deleted by `didle --clean-update` and when the next update commits.

## 9. Failure modes

| Failure | Behaviour | Test |
|---|---|---|
| No network, GitHub 403 rate limit (unauthenticated; U 60 per hour per address), 5xx | message with the reason and "try later"; state unchanged; the check never retries in a loop | fake server returns each status |
| Manifest or `.sig` missing, bad base64, wrong key, tampered bytes | refused as "not signed by the d.idle release key"; ETag not stored; nothing downloaded | table over the cases |
| Manifest validly signed but `seq` or version at or below the floor, or revoked | refused with the reason ("downgrade", "revoked") | fake server |
| Archive hash or size mismatch, truncated download | `.part` deleted, error names expected and actual; install untouched | fake server serves wrong bytes |
| Hostile archive: `..`, absolute path, symlink, `data/` entry, zip bomb | refused at extract, `.upd/new` wiped | crafted archives |
| Disk full while downloading or extracting | stops, `.upd/` wiped, message "need N MB free on <volume>"; install untouched | small tmpfs or an injected writer returning ENOSPC |
| Disk full during the swap (the data backup copy fails first) | abort before step 3; if a rename fails later it is rolled back | injected failure |
| Killed mid-download | `.part` left, wiped or resumed from zero next time (no resume in the first cut) | kill test on the extractor |
| Killed mid-swap | recovery by journal (section 8) | journal replay test at every step index |
| New launcher fails the self-test | automatic rollback, old version keeps running | fake bundle whose new `didle` exits 1 |
| Running instance holds the lock when `--update` is asked | stage only, say "applies at next start" | lock test |
| Update applies while `data/` newer than the release knows | refuse at check time (data_schema), not at swap | manifest test |

## 10. UI hook

- Dashboard: `didleupdate.Adapter` implements `watch.Updater` (V interface above). Status maps onto `selfupdate.Status` (state `idle, checking, downloading, ready, error`, current and available versions, notes). "Apply" returns "will apply at next start" (no in-process restart), so the banner copy for portable is: Download -> "downloaded and verified, 0.2.0 is ready; stop and start didle to install". `Rollback` maps to the manual rollback (the next-start rule applies too). `Inbox` (a local release folder) is dropped for the portable line, or kept as the test seam for a file-based fake (U).
- Launcher: `didle --update` = check + download + stage, prints the notes and the sizes, asks "Install 0.2.0 now? [y/N]" when no instance is running (then applies at once and exits), else stages. `didle --update --check` prints "0.2.0 is available" and downloads nothing. `didle --rollback`, `didle --clean-update`. All flags are explicit; the launcher never calls them itself.
- Setting `update_check` in `data/didle.json` (default OFF, last wizard question defaulting to No, schema field already exists, V `SettingsSchema`; adding a field needs no schema bump if absent means off, U). When on, `didle` starts a goroutine at startup: one check, result line "Update 0.2.0 is available: run didle --update" printed once and exposed to the dashboard banner as `available`; nothing downloads. The request carries no identifier beyond `User-Agent: didle-updater/<ver>` (V pattern in `fetch.go`); the README names the one host. A failure is silent apart from a log line.
- Env switch `DIDLE_UPDATE=off` disables every outbound update call for packagers (same idea as `D2BOT_UPDATE_CHECK=off`, V `cmd/d2bot/update.go`).

## 11. Tests with a fake server

- `internal/didleupdate` takes a `Client{BaseURL, HTTP, AllowHost}` like the container client (V `fetch.go`), so tests run an `httptest.Server` that serves a Releases list JSON, `MANIFEST.json`, its signature and archives built in-test by a helper (`buildBundleZip(t, files)` and tar.gz twin) signed with a throwaway key generated inside the test (the test key lives in memory; the real key is never needed). The embedded pubkey list is a package variable the test replaces.
- Coverage by section: manifest strictness and OS asset selection (table), verify order (the server counts requests: nothing is fetched after a bad signature), floors and revocation, the hardened extractors (crafted archives), the staging state machine with a fake clock and an injectable filesystem (`fs` interface with failure injection for ENOSPC and "file in use"), the journal replay at every step (the swap is a list of renames, so a test runs it to step k, stops, runs recovery, and asserts the tree equals the old one), self-test failure path with a fake `didle` (a tiny test binary built with `go test` helper process, like the existing `TestExecRunner`, V `execrun`), `data/` byte-for-byte unchanged across update, rollback and failed update (hash the data tree before and after).
- Windows legs build with `GOOS=windows go vet ./...` (V pattern from the bundle docs) and the swap/rename logic is exercised on Linux through the `fs` interface with a mode that refuses rename of the "running exe" and overwrites; a real Windows drill proves the platform facts (section 12).
- Live GitHub: one manual drill only (a throwaway test repo release), not in unit tests; the real endpoint behaviours (ETag, redirect hosts, rate limit headers) are U until then, exactly as for the container client (V `self-update-client.md` "Untested live").

## 12. Release CI job outline (bot repo, from 0.1.0)

New workflow `.github/workflows/didle-release.yml` (the existing `app-release.yml` stays inert and untouched, V; shaped as a copy of its build/sign split). Trigger: `push` of tag `didle-v*` and `workflow_dispatch` with a tag input. Tag rules protect `didle-v*`.

1. `build` (no secrets): checkout the bot tag; resolve the fork's SAME tag from a pinned file in the repo (`release/fork-pins.json`: tag and commit, U new file) and download the fork's per-OS d2d artifacts for it (needs the fork release job to exist, research doc section 1 option B, not written); verify them against the pinned commit; `go build -trimpath -ldflags "-X main.bundleVersion=<ver> -X main.botCommit=<sha> -X main.version=<ver>"` for `didle`, `d2bot`, `d2dview` for both OS (cross-compile on Linux, `CGO_ENABLED=0`, U); `didlepack --version <ver> --os linux --tar` and `--os windows --zip`; build the manifest from the archives (`didleupdate` subcommand or a `d2sign` mode), emit `SHA256SUMS`, `SOURCE.txt`; upload as a workflow artifact. Check list from the research doc: `didle --check` and `--dry-run` from each unpacked archive on its OS (a Windows runner step; U).
2. `sign` (environment `app-release`, required reviewer intended; none set today, V 2026-12-12): downloads the artifact, prints `d2sign summary` of the manifest into the job summary, signs with `d2sign sign -key-env D2SIGN_PRIVATE_KEY`, verifies with the embedded public key and the asset hashes (`d2sign verify`), uploads `MANIFEST.json.sig`. The reviewer reads the summary before approving.
3. `draft`: `gh release create didle-v<ver> --draft --prerelease=<rc?> --notes-file ...` with all assets. NEVER publishes. A person reads the asset list and presses Publish (the user's rule). The `rc` versions are created with `--prerelease`.
4. Inert until the user sets repository variable `DIDLE_RELEASE_ENABLED=true` (the container workflow's order rule applies: environment and secret first, V `docs/self-update-release.md`).
- rc1 by hand: the coordinator runs steps 1 locally from the checked-out tags and uploads a draft by hand; the user signs the manifest (section 4.4); one end-to-end drill of the whole update path from rc1 to the first CI-built release is the acceptance test of the line.

## 13. Slices (each a card, a worker can take one)

Slice order is a dependency chain; names are suggestions. Owns are new files unless noted. Tests are offline unless stated.

| # | Slice | Owns | Depends | Test strategy |
|---|---|---|---|---|
| 1 | `upd1-manifest`: schema-2 manifest type, strict parse and validate, OS/arch asset pick, version and seq floor logic, embedded pubkeys with a replace hook, `Verify` wrapper, a `d2sign` mode (or `cmd/didlemanifest`) to build and summarise it | `internal/didleupdate/manifest*.go`, `internal/didleupdate/pubkeys/` (empty until the user commits the `.pub`), `cmd/d2sign` only if the card says so | none | table tests, throwaway key in test, tamper and strictness cases |
| 2 | `upd2-fetch`: client with host allow-list, releases list filter `didle-v*`, channel setting, ETag, rate-limit message, size-capped manifest and archive download with streaming hash | `internal/didleupdate/fetch*.go` | 1 | `httptest` fake server, every row of section 9 network/signature/hash |
| 3 | `upd3-extract`: hardened tar.gz and zip extractors, free-space probe (Statfs, `GetDiskFreeSpaceEx`), `.upd/` staging with `READY.json`, wipe of half stages | `internal/didleupdate/extract*.go`, `stage*.go`, `space_*.go` | 1 | crafted hostile archives, injected ENOSPC, `GOOS=windows go vet` |
| 4 | `upd4-swap`: journal, renames over an `fs` interface, self-test call, rollback, recovery, `--rollback`, `--clean-update`, data backup copy | `internal/didleupdate/swap*.go`, `journal*.go` | 3 | replay at every step index on tmp dirs, `data/` hash unchanged, fake `didle` helper process |
| 5 | `upd5-launcher`: `didle --update [--check]`, `--selftest-update`, start-time apply hook at the top of `run`, `update_check` setting and the startup message, `DIDLE_UPDATE=off`, README block | `cmd/didlebundle/update*.go`, `cmd/didlebundle/main.go` (hook lines only; coordinate with the card owning it), `cmd/didlebundle/settings.go` (one field) | 2, 4 | run tests with a fake runner like `TestRunEndToEnd`; no real network |
| 6 | `upd6-dashboard`: `Adapter` implementing `watch.Updater`, `DIDLE_BUNDLE_DIR` wiring in d2bot, banner copy for "ready, applies at next start" | `internal/didleupdate/adapter*.go`, `cmd/d2bot/update.go` (a new `didle` branch, no change to the container path) | 2, 3 | existing watch update handler tests with the adapter and a fake engine, golden banner unchanged for the container |
| 7 | `upd7-ci`: `didle-release.yml`, manifest-build step, `release/fork-pins.json`, dry-run mode, documentation of the user steps | `.github/workflows/didle-release.yml`, `release/`, `docs/self-update-didle.md` | 1 | workflow lint where available; a dispatch dry run on a fork repo is U and the user's go |
| 8 | `upd8-drill`: Windows and Linux drill of the whole path rc1 to rc2 (rename of the running `.exe`, AV/Explorer lock retry, long paths, kill mid-swap, disk full), record as a probe doc | `docs/probes/selfupdate-drill-*.md` | 5, 6 and a signed rc pair | live on the real Windows PC and one Linux; decides the `swapLauncher` fallback (section 7.4) |

Build flexibility (V `AGENTS.md`): no class or build literal anywhere; the item allow-list and OS names are data in one table. Hero save untouched, so no combat or class tests apply; the two-build rule is not relevant to an updater (said here so a reviewer does not ask).

## 14. Open (U)

- Whether a running `.exe` can be renamed on the target Windows versions (slice 8 decides; fallback designed).
- Real archive sizes (the 600 MB cap, free-space factor 1.2, the cost of keeping one previous generation).
- GitHub unauthenticated API limits and the redirect hosts for release assets (used from the container client's assumptions, never run).
- Antivirus behaviour on a launcher that renames its own executable and starts a child from the bundle (research doc risk 3, V `standalone-windows.md` section 4 for the general warning).
- macOS: not covered (`lock_other.go` refuses it, V); an `os` value is reserved in the manifest.
- Whether to also publish a Linux `.zip` (a tar.gz keeps modes; zip loses them unless the extractor restores from the archive's external attributes).

## Needs the user

1. Nothing to generate: the bundle signs with the existing updater key (decision 2026-12-01). rc1 must embed `deploy/d2d-container/pubkeys/current.pub` as `container-current.pub` before it is built, because every copy embeds the key.
2. The GitHub Environment `app-release` and secret `D2SIGN_PRIVATE_KEY` already exist for the container workflow; set tag protection for `didle-v*`; only then the variable `DIDLE_RELEASE_ENABLED=true`.
3. Sign the rc1 manifest locally (or approve one CI sign run), then run a drill on the real Windows PC for slice 8.
4. Say whether `rc` versions may appear to users who did not set `update_channel` (recommended: no).
