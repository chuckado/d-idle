# Update drill on the Neo: paste block and evidence tool

> status: PROCESS. Gate G5 (`release/gates.json`) needs `docs/probes/update-drill-real-*.md` with a line `GATE G5: MET`. There is no generator for a real client, so the owner runs the block below on the Neo and an agent turns the output into that file with `tools/updatedrill-evidence.sh`. Checklist item 14 of `docs/releases/0.1.6-neo-checklist.md` is the same drill; its `DATA` was a placeholder, not a variable: the real folder is below.
> Tags: V = verified in the repo or by the self-test, U = not verified on a Neo.

## Before you start (owner)

1. Install 0.1.5 (the old build) into `~/Library/Application Support/d.idle/bundle` and start it once so a hero exists, then quit it.
2. Edit `~/Library/Application Support/d.idle/bundle/data/didle.json` so it has `"update_channel": "rc"`.
3. The 0.1.6 pre-release must be published on the real feed (checklist item 15), or the check finds nothing (U).

## The paste block (run in Terminal, one go)

It writes `~/didle-update-drill.txt` and also prints it. Each step starts with a `@@ name` line the parser needs; do not edit them. It stops once and asks you to start d.idle and quit it again, because the staged update is applied at the next real start (V `tools/updatedrill.sh` comments).

```sh
B="$HOME/Library/Application Support/d.idle/bundle"; D="$B/data"; O="$HOME/didle-update-drill.txt"
sums() { ( cd "$D" && { find save -type f | sort; ls instances/*/active-char didle.json; } | while IFS= read -r f; do shasum "$f"; done ); }
{
echo "@@ platform"; sw_vers 2>/dev/null | tr '\n' ' '; uname -m
echo "@@ version-before"; "$B/didle" --version
echo "@@ channel"; grep update_channel "$D/didle.json"
echo "@@ active-char"; cat "$D"/instances/main/active-char; echo
echo "@@ shasum-before"; sums
echo "@@ check"; "$B/didle" --update --check
echo "@@ update"; printf 'y\n' | "$B/didle" --update
echo "@@ pause"; echo "start d.idle now, wait until its page loads, quit it, then press Enter" >&2; read -r _ < /dev/tty
echo "@@ version-after-update"; "$B/didle" --version
echo "@@ shasum-after-update"; sums
echo "@@ rollback"; "$B/didle" --rollback
echo "@@ version-after-rollback"; "$B/didle" --version
echo "@@ shasum-after-rollback"; sums
echo "done: now send $O" >&2
} 2>&1 | tee "$O"
```

Then (optional, after you are done looking) `"$B/didle" --clean-update` deletes the kept 0.1.5 copy.

Notes: the old checklist `cat DATA/...` failed because `DATA` was never set; `D` above is the real path. Quote the paths (the folder name has a space). `sums` lists the three things G5 compares (the `save` files, every `instances/*/active-char`, `didle.json`) as `shasum` lines with paths relative to `data/`, so before and after compare line by line.

## Turning the paste into evidence (agent)

```sh
tools/updatedrill-evidence.sh ~/didle-update-drill.txt --host macos [--date 2026-12-11] [--out-dir docs/probes]
```

- Writes `docs/probes/update-drill-real-<date>-<host>.md`, exit 0 only for MET.
- `GATE G5: MET` needs ALL of: platform line; old version; `"rc"` in the channel line; `--update --check` output naming a version other than the old one; a line with "verified" in the `--update` output; version after update differs from old; non-empty rollback output; version after rollback equals the old one; the before list names `save`, `active-char` and `didle.json`; and the DATA RULE below. Anything else gives `GATE G5: PARTIAL (...)` and a FAIL list in the doc.
- DATA RULE (owner decision 2026-12-11; replaces "the hash lists stay equal", because the first real start of the new version saves the ACTIVE hero at stop; real Neo run: `Doofette.d2s` and `.ma0` changed, the old `.d2s` content became `.d2s.bak`): every file in the before list still exists after the update and after the rollback; `didle.json` and every `instances/*/active-char` are identical; every `save/` file outside the active hero is identical; the active hero (the name in `active-char`, taken from an optional `@@ active-char` section of the paste, else inferred as the single hero whose files changed, tag U) may change only `<Name>.d2s`, `<Name>.ma0` and `<Name>.d2s.bak`, and a changed `<Name>.d2s` needs its old content kept as `<Name>.d2s.bak` (before-hash of `.d2s` equals after-hash of `.bak`); its `.key` and `.map` stay identical; the after-rollback list equals the after-update list (rollback must not touch data). A lost file, a changed other-hero file, a changed `active-char` or `didle.json`, an active hero `.d2s` without its `.bak`, or a rollback that changes data stays PARTIAL.
- `--note TEXT` puts an operator note in the evidence file (e.g. that the pause was automated and `active-char` was seeded by the operator as a setup write, because 0.1.5 does not create one).
- Lines containing `token=` (the dashboard login link) are replaced by a marker and a home path prefix (a user directory under the macOS, Linux or Windows home root) becomes `$HOME` (Windows `%USERPROFILE%`), because the leakcheck commit hook flags a masked user directory, in the doc and its embedded verbatim paste. The pasted file itself is never copied elsewhere.
- U: the exact wording of the real client's check and "verified" lines is from the harness fake and the Go tests, not from a real run; if the Neo prints other words the parser says PARTIAL and names the section, then adjust the parser rather than the paste.
- Self-test: `bash tools/updatedrill-evidence_test.sh` (V: good, real shape, corrupt active hero, lost file, other-hero change, active-char change, key change, rollback differs, missing rollback, token line, empty paste).
