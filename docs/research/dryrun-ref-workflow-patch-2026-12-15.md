# Dry run of the UI jobs from a branch: patch text for didle-release.yml (card dryrunref, 2026-12-15)

> status: ready for the owner to apply. `.github/workflows/` is a protected path; nothing in the workflow was edited by this card. Tags: V verified (how), S secondary, U unverified.

## 0. The problem

- V (read of `.github/workflows/didle-release.yml` at current main): every `actions/checkout` step uses `refs/tags/<inputs.tag || github.ref_name>`. A dispatch can only build an existing tag.
- V (`git tag -l`, `git cat-file -e didle-v0.1.9:<path>`): the only tags a dispatch can name are `didle-v0.1.0` to `didle-v0.1.9`; `release/ui-pins.json`, `tools/ui-ci-check.sh` and `tools/ffmpeg-pin-check.sh` are not in `didle-v0.1.9`. So `ui-linux`, `ui-mac` and `ffmpeg-mac` cannot run on any tag.
- V (workflow `on:`): pushing any `didle-v*` tag starts a real run: `sign` (environment `app-release`, no reviewer, real key) and `draft`. That is not a dry run.
- Fix: an optional dispatch input `ref`, honoured only on a manual dry run, so `main` (or a branch, or a commit) can be built.

## 1. The patch (apply to `.github/workflows/didle-release.yml`)

Design (V for the shell logic, tested in section 4; U for the GitHub behaviour, never run):

- New input `ref` (string, default empty). Empty means today's behaviour in every case.
- New first job `ref` picks the ref once and validates it. Outputs `ref` (`refs/tags/<tag>`, `refs/heads/<branch>` or the 40-hex sha) and `custom` (`true` only when an input ref was used).
- A non-empty `ref` is accepted only when `github.event_name == 'workflow_dispatch'` and `inputs.dry_run` is `true`; otherwise the job fails (it does not silently fall back). A push event has no inputs, so it always gets the tag.
- Branch names: `^[A-Za-z0-9][A-Za-z0-9._/-]{0,199}$`, no `..`, no `//`, no trailing `/` or `.`, no `.lock` suffix, no `/.` component, so no leading `-` and no shell or git syntax. A 40-hex string is taken as a commit. The value only reaches the shell through `env:` and `with: ref:`, never through `${{ }}` inside `run:`.
- Used by the five checkouts that only build and test: `mac`, `build`, `ui-linux`, `ui-mac`, `ffmpeg-mac`. NOT used by `mac-sign` and `sign` (they keep the tag) or `draft` (it checks out `needs.build.outputs.bot_commit`, unchanged).
- Hard guard: `sign` and `draft` keep their existing `!(github.event_name == 'workflow_dispatch' && inputs.dry_run)` and now also require `needs.ref.outputs.custom != 'true'`, so even if the dry-run condition were edited away, a run that used an input ref cannot sign or publish.
- The `build`, `sign` and `draft` jobs gain `ref` in `needs`; `build` also requires `needs.ref.result == 'success'` (its `!cancelled()` `if` would otherwise run after a failed `ref`).

```diff
diff --git a/.github/workflows/didle-release.yml b/.github/workflows/didle-release.yml
--- a/.github/workflows/didle-release.yml
+++ b/.github/workflows/didle-release.yml
@@ -23,6 +23,10 @@ on:
         description: "Build and verify only: no signing with the real key, no release"
         type: boolean
         default: true
+      ref:
+        description: "DRY RUN ONLY: build this branch name or 40-hex commit instead of the tag (empty = the tag, as before). The tag input stays the version label and must match release/release.json on that ref."
+        required: false
+        default: ""
       mac:
         description: "Also build, sign into the manifest and draft the macOS arm64 bundle (default: only when the variable DIDLE_MAC_ENABLED is true)"
         type: boolean
@@ -39,11 +43,54 @@ env:
   GO_VERSION: "1.27.3"
 
 jobs:
+  # Which commit the build jobs check out. The tag today; a branch or a 40-hex commit ONLY on a manual dry run with the input `ref`.
+  # One place validates it. A non-empty `ref` on a real run (dry_run false) fails here, a push event has no inputs, and the jobs
+  # that sign or publish (`mac-sign`, `sign`, `draft`) never use this ref: `sign` and `draft` are also skipped when `custom` is true.
+  ref:
+    if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' }}
+    runs-on: ubuntu-latest
+    timeout-minutes: 5
+    permissions:
+      contents: read
+    outputs:
+      ref: ${{ steps.pick.outputs.ref }}
+      custom: ${{ steps.pick.outputs.custom }}
+    steps:
+      - name: Pick the ref to build
+        id: pick
+        env:
+          RAW_TAG: ${{ inputs.tag || github.ref_name }}
+          EVENT: ${{ github.event_name }}
+          DRY: ${{ inputs.dry_run }}
+          RAW_REF: ${{ inputs.ref }}
+        run: |
+          set -eu
+          printf '%s' "$RAW_TAG" | grep -Eq '^didle-v[0-9]+\.[0-9]+\.[0-9]+$' || { echo "tag must look like didle-vX.Y.Z" >&2; exit 1; }
+          ref="refs/tags/$RAW_TAG"
+          custom=false
+          if [ -n "$RAW_REF" ]; then
+            [ "$EVENT" = workflow_dispatch ] && [ "$DRY" = true ] || { echo "the ref input is honoured only on a manual dry run (dry_run true); refusing" >&2; exit 1; }
+            if printf '%s' "$RAW_REF" | grep -Eq '^[0-9a-f]{40}$'; then
+              ref="$RAW_REF"
+            else
+              printf '%s' "$RAW_REF" | grep -Eq '^[A-Za-z0-9][A-Za-z0-9._/-]{0,199}$' || { echo "ref must be a branch name (letters, digits, . _ / -) or a 40-hex commit" >&2; exit 1; }
+              case "$RAW_REF" in
+                *..*|*//*|*/|*.|*.lock|*/.*) echo "ref is not a valid branch name" >&2; exit 1 ;;
+              esac
+              ref="refs/heads/$RAW_REF"
+            fi
+            custom=true
+            echo "DRY RUN: building $ref (version label $RAW_TAG)" | tee -a "$GITHUB_STEP_SUMMARY"
+          fi
+          echo "ref=$ref" >> "$GITHUB_OUTPUT"
+          echo "custom=$custom" >> "$GITHUB_OUTPUT"
+
   # The macOS arm64 bundle. Runs on a macOS runner because codesign, the Mach-O check and the `didle --version` smoke need
   # one; the Go programs are built here natively (CGO off, same flags as `build`; a cross build on Linux would work too,
   # but the runner is up anyway and the binaries are then signed where they are built). Nothing here is signed with a
   # real key and nothing is published: the archive goes to the `build` job, which adds it to the manifest.
   mac:
+    needs: ref
     if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && (vars.DIDLE_MAC_ENABLED == 'true' || inputs.mac) }}
     runs-on: macos-15
     timeout-minutes: 30
@@ -63,7 +110,7 @@ jobs:
 
       - uses: actions/checkout@11bd71901bbe5b1630ceea73d27597364c9af683  # v4.2.2
         with:
-          ref: refs/tags/${{ steps.tag.outputs.tag }}
+          ref: ${{ needs.ref.outputs.ref }}
           persist-credentials: false
 
       - uses: actions/setup-go@d35c59abb061a4a6fb18e82ac0862c26744d6ab5  # v5.5.0
@@ -273,9 +320,9 @@ jobs:
           retention-days: 14
 
   build:
-    needs: [mac, mac-sign]
+    needs: [ref, mac, mac-sign]
     # `mac` is skipped when macOS is off: that must not skip the build. A failed mac job (when it ran) stops the release.
-    if: ${{ !cancelled() && vars.DIDLE_RELEASE_ENABLED == 'true' && needs.mac.result != 'failure' && needs['mac-sign'].result != 'failure' }}
+    if: ${{ !cancelled() && needs.ref.result == 'success' && vars.DIDLE_RELEASE_ENABLED == 'true' && needs.mac.result != 'failure' && needs['mac-sign'].result != 'failure' }}
     runs-on: ubuntu-latest
     timeout-minutes: 60
     permissions:
@@ -305,7 +352,7 @@ jobs:
 
       - uses: actions/checkout@11bd71901bbe5b1630ceea73d27597364c9af683  # v4.2.2
         with:
-          ref: refs/tags/${{ steps.tag.outputs.tag }}
+          ref: ${{ needs.ref.outputs.ref }}
           persist-credentials: false
 
       - uses: actions/setup-go@d35c59abb061a4a6fb18e82ac0862c26744d6ab5  # v5.5.0
@@ -599,8 +646,8 @@ jobs:
           retention-days: 14
 
   sign:
-    needs: build
-    if: ${{ !cancelled() && needs.build.result == 'success' && vars.DIDLE_RELEASE_ENABLED == 'true' && !(github.event_name == 'workflow_dispatch' && inputs.dry_run) }}
+    needs: [ref, build]
+    if: ${{ !cancelled() && needs.build.result == 'success' && needs.ref.outputs.custom != 'true' && vars.DIDLE_RELEASE_ENABLED == 'true' && !(github.event_name == 'workflow_dispatch' && inputs.dry_run) }}
     runs-on: ubuntu-latest
     # No required reviewer is set on this environment today (V); the key is an environment secret, never a repository secret.
     environment: app-release
@@ -653,8 +700,8 @@ jobs:
           retention-days: 14
 
   draft:
-    needs: [build, sign]
-    if: ${{ !cancelled() && needs.build.result == 'success' && needs.sign.result == 'success' && vars.DIDLE_RELEASE_ENABLED == 'true' && !(github.event_name == 'workflow_dispatch' && inputs.dry_run) }}
+    needs: [ref, build, sign]
+    if: ${{ !cancelled() && needs.build.result == 'success' && needs.sign.result == 'success' && needs.ref.outputs.custom != 'true' && vars.DIDLE_RELEASE_ENABLED == 'true' && !(github.event_name == 'workflow_dispatch' && inputs.dry_run) }}
     runs-on: ubuntu-latest
     timeout-minutes: 10
     permissions:
@@ -706,6 +753,7 @@ jobs:
   # (didlepack --ui-dir) is a later card. Not run in CI yet (U). No third-party action: the Flutter SDK is a plain git clone
   # at the tag of ui/.flutter-version, its commit checked against release/ui-pins.json by tools/ui-ci-check.sh.
   ui-linux:
+    needs: ref
     if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && vars.DIDLE_UI_LINUX == 'true' }}
     continue-on-error: true
     runs-on: ubuntu-24.04
@@ -725,7 +773,7 @@ jobs:
             ca-certificates git curl unzip xz-utils python3 clang cmake ninja-build pkg-config libgtk-3-dev libmpv-dev
       - uses: actions/checkout@11bd71901bbe5b1630ceea73d27597364c9af683  # v4.2.2
         with:
-          ref: refs/tags/${{ inputs.tag || github.ref_name }}
+          ref: ${{ needs.ref.outputs.ref }}
           persist-credentials: false
       - name: Flutter SDK at the pinned tag
         run: |
@@ -763,6 +811,7 @@ jobs:
           if-no-files-found: error
 
   ui-mac:
+    needs: ref
     if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && vars.DIDLE_UI_MAC == 'true' }}
     continue-on-error: true
     runs-on: macos-15
@@ -772,7 +821,7 @@ jobs:
     steps:
       - uses: actions/checkout@11bd71901bbe5b1630ceea73d27597364c9af683  # v4.2.2
         with:
-          ref: refs/tags/${{ inputs.tag || github.ref_name }}
+          ref: ${{ needs.ref.outputs.ref }}
           persist-credentials: false
       - name: Flutter SDK at the pinned tag
         run: |
@@ -816,6 +865,7 @@ jobs:
   # (docs/research/mac-ffmpeg-ci-step-2026-12-14.md). LGPL only, h264_videotoolbox, no external library. Unsigned here:
   # mac-sign signs bin/ffmpeg with the rest of the folder once a later card passes it to `mac`. Needs no secrets.
   ffmpeg-mac:
+    needs: ref
     if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && vars.DIDLE_UI_MAC == 'true' }}
     continue-on-error: true
     runs-on: macos-15
@@ -825,7 +875,7 @@ jobs:
     steps:
       - uses: actions/checkout@11bd71901bbe5b1630ceea73d27597364c9af683  # v4.2.2
         with:
-          ref: refs/tags/${{ inputs.tag || github.ref_name }}
+          ref: ${{ needs.ref.outputs.ref }}
           persist-credentials: false
       - name: Check the pin file
         run: bash tools/ffmpeg-pin-check.sh
```

`git apply --check` of exactly this text against the current repo file passes (V, run in this worktree).

## 2. What still needs the tag, and what the dry run will say or not prove

- The `tag` input stays required and is only a label: it must look like `didle-vX.Y.Z` (regex in `ref`, `mac` and `build`), it need not exist as a git tag.
- V (`tools/didle-release-meta.sh`): the `build` job's "Read release.json" step requires `release/release.json` `version` on the built ref to equal the label. Main today says 0.1.9 (V, read), so `tag=didle-v0.1.9` works with `ref=main`; once main moves to 0.1.10, the label must be `didle-v0.1.10`.
- The version string in the binaries, the bundle folder name, `SOURCE.txt`, `MANIFEST.json` (`-bot "$BOT_TAG"`) and the archive names all come from that label. The dry-run artifacts therefore look like a 0.1.9 build of main's code. They carry the real `bot_commit` (`git rev-parse HEAD` of the built ref), so the commit is honest, the version is a label.
- The `sign` step "The tag still points at the built commit" compares the tag's commit to `bot_commit`; it never runs on a dry run (skipped), so it is not exercised.
- The `build` job's fork checks (`release/fork-pins.json` run and tag) and the `prevtag` comparison read the repo's releases and the fork, not the label; they run as today (U on a dry run from main: they ran only on tags).
- Not proven by the dry run: that a pushed tag builds the same thing (the `refs/tags` path is the untouched fallback), signing, the draft release, the `sign` approval, notarization, anything that needs the secrets.
- `concurrency.group` still keys on the tag label: a dry run and a real run of the same label queue behind each other (`cancel-in-progress` is false), they do not cancel.
- Existing hole, unchanged by this patch (V, `mac-sign` `if`): `mac-sign` has no dry-run skip. If `DIDLE_MAC_SIGN=true` and the mac job ran, a dry run uses the Developer ID secrets of `app-release`. It checks out the tag, not `ref`. For this dry run leave `DIDLE_MAC_SIGN` unset (the packaging plan item 4 suggests turning it on for the dry run; do that only in a later run, once the owner accepts the point above).

## 3. Owner steps, risks, rollback

Steps:
1. Apply the patch (owner only; protected path), commit it to the default branch (the dispatch runs the workflow file of the branch it is started from; a dispatch needs the file on the default branch to be offered in the UI). `git apply <the diff above, saved as a file>` works from the repo root.
2. Repository variables, all `true` (stated as already true by the owner, not re-checked here): `DIDLE_RELEASE_ENABLED`, `DIDLE_UI_LINUX`, `DIDLE_UI_MAC`. `DIDLE_MAC_ENABLED` and `DIDLE_MAC_SIGN` stay unset.
3. Run: `gh workflow run didle-release.yml -f tag=didle-v0.1.9 -f dry_run=true -f ref=main` (add `-f mac=true` to also run the `mac` job; it fails fast when `release/fork-pins.json` `mac.run_id` is not a succeeded fork run of the pinned prefix, and the dry run needs it only for the macOS tar.gz). Then `gh run list --workflow didle-release.yml -L 1` and `gh run view <id>`.
4. Read the run.

Jobs expected (U, never run):
- `ref`: green; step summary line "DRY RUN: building refs/heads/main (version label didle-v0.1.9)".
- `mac` and `mac-sign`: skipped (mac skipped unless `mac=true` or `DIDLE_MAC_ENABLED`; `mac-sign` skipped).
- `build`: runs (`needs.mac` skipped is allowed); produces artifact `didle-assets` (two bundles, `SOURCE.txt`, `MANIFEST.json` unsigned, `SHA256SUMS`); includes "Verify what was built" and the Linux ABI check. Whether it passes on main today is itself what the dry run shows.
- `sign`, `draft`: skipped (dry run and `custom`).
- `ui-linux` (debian:13 container, 45 min cap): green or red; artifact `didle-ui-linux`. `continue-on-error`, so a red job leaves the run conclusion green: look at the job list, not the run badge.
- `ui-mac` (macos-15, 45 min cap): artifact `didle-ui-mac` (zip of the `.app`). Same `continue-on-error` note.
- `ffmpeg-mac` (macos-15, 30 min cap): fetches the pinned `ffmpeg-9.1.tar.xz`, checks its sha256, builds LGPL ffmpeg 9.1 with `h264_videotoolbox`, verifies encoders, buildconf and link prefixes, prints `ffmpeg binary sha256 <hash>` and a `::warning::` that `sha256=` in `release/macos/ffmpeg.manifest` is still the placeholder (V, the placeholder is in the file). Artifact `didle-ffmpeg-mac` holds `ffmpeg`, `FFmpeg-LICENSE.txt`, `ffmpeg.sha256`. After reviewing the run, copy that hash into `sha256=` of `release/macos/ffmpeg.manifest` (a normal card, not part of this patch). The configure line is U until this run passes.

Artifacts: `didle-assets`, `didle-ui-linux`, `didle-ui-mac`, `didle-ffmpeg-mac`, 14 day retention on the existing ones (the UI and ffmpeg uploads use the default retention).

Risks:
- GitHub creates a missing environment without reviewers on first use (workflow header, V). The patched dry run never reaches `sign` or `draft`, so `app-release` is not entered. A mistaken `dry_run=false` with `ref` empty is today's real run: the `ref` job does not change that. With `ref` set and `dry_run=false` the `ref` job fails before anything builds.
- Secrets: the build, ui and ffmpeg jobs use none (`GH_TOKEN` is the job's own token). `mac-sign` is the only dry-run path to secrets (section 2): keep `DIDLE_MAC_SIGN` unset.
- Cost: three macOS-15 jobs (`ui-mac`, `ffmpeg-mac`, plus `mac` with `mac=true`), billed at the macOS rate (S, GitHub's multiplier is about 10x Linux minutes), up to 45 + 30 (+ 30) minutes of caps, and one 45 minute Linux container job. A failed first run is expected and repeats the cost.
- A branch name is fetched as written: a branch that does not exist fails at checkout with a clear message (U). Anyone with write access can already dispatch a dry run; the new input lets them build any branch, including code that runs in `go run`/`flutter` steps. None of those steps hold secrets; keep it that way when adding steps to the build jobs.

Rollback: revert the commit that applied the patch (`git revert`), or delete the `ref` job and restore the five `ref:` lines to `refs/tags/${{ inputs.tag || github.ref_name }}`. The `tag` input and all existing behaviour are unchanged by the patch, so a revert has no state to clean up; delete the artifacts of the dry run by hand if wanted.

## 4. Validation done

- Scratch copy of the workflow outside the repo, patched with a script, diffed with `git diff` in a scratch git repo; `git apply --check` of that diff against the repo file in this worktree: passes (V).
- `python3 -c 'import yaml'` is installed (PyYAML 6.0.3): the patched file parses; job graph read back: `ref` has no needs, `mac`, `ui-linux`, `ui-mac`, `ffmpeg-mac` need `ref`, `build` needs `[ref, mac, mac-sign]`, `sign` needs `[ref, build]`, `draft` needs `[ref, build, sign]`; every `needs.<job>` reference in a job is declared in its own `needs` (checked by script) (V).
- The `ref` job's `run:` script was extracted from the parsed YAML and run under bash with the event, dry flag, tag and ref as env. Results (V): empty ref gives `refs/tags/didle-v0.1.9`, custom false; `main` gives `refs/heads/main`, custom true; `agent/ui-dry` gives `refs/heads/agent/ui-dry`; a 40-hex string is passed as is; `main` with `dry_run` false is refused; `main` on a push event is refused; push with no ref gives the tag; `-x`, `a..b`, `a/`, `a;b`, `x.lock` and a label that is not `didle-vX.Y.Z` are refused.
- actionlint is not installed on this box (V, `which`), so it was not run (U). The owner or the worker host can run `actionlint .github/workflows/didle-release.yml` after applying. GitHub's own parse (a dispatch showing the `ref` input) is the real check (U).
- Not validated: the checkout action's behaviour with a bare sha at depth 1 (it fetches the sha directly, S: action documentation), and the ten-input limit is not near (four inputs).

## 5. Names in the brief that differ from the file

- The publishing job is called `draft`, not `release` (V, `jobs:` list). Jobs present: `mac`, `mac-sign`, `build`, `sign`, `draft`, `ui-linux`, `ui-mac`, `ffmpeg-mac`.
