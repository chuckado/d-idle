# Putting 0.1.5 on the Neo for the update drill (owner steps)

> status: PROCESS, companion to [update-drill-neo.md](update-drill-neo.md) (its "Before you start" step 1). Docs only; nothing here was run on a Neo.
> Tags: V = read in the repo or from `gh release view` (read-only, 2026-12-10), U = not verified on a Neo.

## What the facts say

- V The 0.1.5 release `didle-v0.1.5` is still a draft. Its macOS assets: `didle-0.1.5-darwin-arm64.tar.gz` (43,715,425 bytes, sha256 `8c3a5274b2bbafd473e47c8da3848597d961f829bf73371748d4aacd11159c50`), `d.idle-0.1.5.dmg` (52,447,628 bytes, sha256 `9019080dbd1887e88821023eae6943c9ee308a4c607da2a628b0166486a57150`), `SHA256SUMS` (533 bytes), `MANIFEST.json`, `MANIFEST.json.sig`, `SOURCE.txt`. The digests are GitHub's own, so you can check the download against them as well as against `SHA256SUMS`.
- V Use the tar.gz, not the dmg. The tar.gz holds the bundle folder `didle-0.1.5/` (program files `didle`, `bin`, `d2d`, `licenses`, `SOURCE.txt`, `VERSION`; no `data/`; docs/self-update-didle.md "Archive"). The dmg drag-install puts a signed `d.idle.app` in Applications, and the app copies its embedded bundle to `~/Library/Application Support/d.idle/bundle` on its first launch (`cmd/didleapp/install.go` `Ensure`). The tar.gz unpacked into that folder is the same layout, minus the app shell.
- V DANGER: if you open the installed 0.1.6 `d.idle.app` while the working copy is 0.1.5, `Ensure` sees the app's bundle is newer and replaces the working copy with 0.1.6 (keeping `data/`, old program files to `bundle.prev`). That would silently destroy the drill. During the drill start d.idle only from Terminal (`"$B/didle"`), never from the app or the menu bar helper, and quit the menu bar helper first.
- V `didle --update` swaps the folder `~/Library/Application Support/d.idle/bundle` and backs up only `didle.json`, `save/` and `watch.token`, always from `<bundle>/data` (`internal/didleupdate/swap.go`). The paste block reads that same `data/`. So the drill must use `bundle/data`, not `DIDLE_DATA` or `--data`.
- V Data format: 0.1.5 and 0.1.6 both declare `data_schema: 1` (release/release.json, `git show didle-v0.1.5:release/release.json`), and the 0.1.6 notes say "Heroes saved by 0.1.5 load unchanged". Going the other way (a 0.1.5 build reading data last written by 0.1.6) is U: 0.1.6 adds `data/unlocks/automations.json`, layers `tuning.json` differently, and runs heroes in d.idle mode (Marks), and nobody has tested 0.1.5 on that. Do not feed 0.1.5 your real data.

## Recommendation: a throwaway data folder (safest)

Move the whole 0.1.6 bundle, real `data/` included, aside and never touch it. Install 0.1.5 fresh with its own empty `data/`, make one new hero there, run the drill, then swap the real folder back. Your real heroes are never opened by 0.1.5 and never inside the swap's reach. The drill only needs a hero to exist (U: it needs a save and an `active-char`).

## Steps (Terminal on the Neo)

1. Quit d.idle and the menu bar helper (`"$HOME/Library/Application Support/d.idle/bundle/didle" --stop`, or quit it from the menu bar; U: confirm with `pgrep -fl didle` that nothing is left). Then the backup you already have, plus one more copy:
   ```sh
   S="$HOME/Library/Application Support/d.idle"
   cp -R "$S/bundle" "$HOME/d.idle-bundle-0.1.6-backup"
   ```
2. Download the 0.1.5 macOS archive and the sums (needs `gh auth status` to show the repo owner; if not, `gh auth login` first. Browser alternative: open the draft on github.com/shatteredeagle/d-idle/releases, which only you can see, and download the same three files into `~/Downloads`):
   ```sh
   mkdir -p ~/Downloads/didle-0.1.5 && cd ~/Downloads/didle-0.1.5
   gh release download didle-v0.1.5 --repo shatteredeagle/d-idle \
     --pattern 'didle-0.1.5-darwin-arm64.tar.gz' --pattern SHA256SUMS
   ```
   If `gh` cannot find the tag of a draft, list drafts with `gh release list --repo shatteredeagle/d-idle` and use the tag it shows (U: a draft's tag may show as `untagged-...`; then use `gh release download <that tag>`).
3. Check the hash both ways (both must print OK / the same value):
   ```sh
   grep darwin-arm64.tar.gz SHA256SUMS | shasum -a 256 -c -
   shasum -a 256 didle-0.1.5-darwin-arm64.tar.gz   # expect 8c3a5274b2bb...159c50
   ```
4. Move the real 0.1.6 bundle aside (this is the whole folder: program files and real `data/`) and unpack 0.1.5 in its place:
   ```sh
   mv "$S/bundle" "$HOME/d.idle-bundle-0.1.6-aside"
   mkdir -p "$S/_unpack" && tar -xzf ~/Downloads/didle-0.1.5/didle-0.1.5-darwin-arm64.tar.gz -C "$S/_unpack"
   mv "$S/_unpack/didle-0.1.5" "$S/bundle" && rmdir "$S/_unpack"
   B="$S/bundle"; cat "$B/VERSION"; "$B/didle" --version     # expect 0.1.5
   ls "$B/data" 2>&1 | head                                   # expect missing or empty (V: no data/ in the archive)
   ```
   U: the archive's extraction may leave quarantine flags only if downloaded by a browser; `xattr -dr com.apple.quarantine "$B"` if macOS refuses to start it (U: the bundle is notarized, so it should not).
5. Start 0.1.5 once from Terminal (NOT the app), create one throwaway hero in the setup page (it will ask for your Diablo II game folder again, U: the path lives in the old `didle.json`, which you did not copy), let it reach the page, then quit it:
   ```sh
   "$B/didle"
   ```
6. Set the rc channel (drill "Before you start" step 2): edit `"$B/data/didle.json"` so it contains `"update_channel": "rc"` (keep the other keys), and confirm `grep update_channel "$B/data/didle.json"`.
7. Run the paste block from [update-drill-neo.md](update-drill-neo.md) unchanged. When it pauses, start d.idle from Terminal (`"$B/didle"`), wait for the page, quit, press Enter. Do not open the app.
8. Send `~/didle-update-drill.txt` to the agent for `tools/updatedrill-evidence.sh`.

## Restore your real 0.1.6 install and heroes

9. Quit d.idle (Terminal copy), then put the real folder back; it was never modified:
   ```sh
   rm -rf "$S/bundle"                      # the drill copy (0.1.5 or 0.1.6 after the update, throwaway data)
   mv "$HOME/d.idle-bundle-0.1.6-aside" "$S/bundle"
   "$S/bundle/didle" --version             # expect 0.1.6
   ls "$S/bundle/data/save" | head         # your real heroes
   ```
10. Optionally keep the drill copy for the evidence doc: `mv "$S/bundle" "$HOME/d.idle-drill-bundle"` instead of `rm -rf`. Delete `~/d.idle-bundle-0.1.6-backup` and `~/Downloads/didle-0.1.5` when you are satisfied.

## After the drill: what `--rollback` means

`didle --rollback` (in the paste block) restores the 0.1.5 program files kept by the swap, with the throwaway data. It never gets you back to the real heroes; step 9 does, because they live in the folder set aside in step 4. If something goes wrong mid-drill, step 9 is also the recovery: the aside folder and the step 1 backup are complete copies of the 0.1.6 install and real data.

## If you would rather reuse real data (not recommended)

Instead of steps 4 to 5: unpack 0.1.5 as above, then `cp -R "$HOME/d.idle-bundle-0.1.6-backup/data" "$B/data"`. Risk: the U data-format question above, and the swap will rewrite `didle.json` and `save/` backups inside that folder. If you do this, also keep the aside folder and restore from it in step 9.
