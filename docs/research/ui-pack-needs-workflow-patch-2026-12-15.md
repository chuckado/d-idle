# UI pack: build and mac must not wait for the UI jobs when the pack is off (patch C)

> status: proposal for the owner to apply (protected YAML); no workflow file is edited here. Tags: V = read in the file or the run, U = unverified.

## Finding

- V (dry run 3, `gh run view 49666763799 --json jobs`): ref 22:46:40Z; ui-linux passed 22:49:49Z; ui-mac and ffmpeg-mac queued from 22:46:43Z and were cancelled 23:01:45Z; `mac` and `mac-sign` were skipped at 23:01:45Z; `build` started 23:01:48Z and passed at 23:04:27Z (3 minutes). So `build` waited on `mac` (skipped, but a job with a false `if` still waits for its needs to finish) and `mac` waited on `ui-mac` and `ffmpeg-mac`.
- V (workflow, `mac` needs line 95, `build` needs line 403): the edges added by patch A are `mac: [ref, ui-mac, ffmpeg-mac]` and `build: [ref, mac, mac-sign, ui-linux]`. The `if:` guards only decide whether the job then runs; they cannot shorten the wait.
- V (GitHub semantics, observed above): `needs` is static; there is no conditional edge, and `if` is evaluated after the needs finish.

## Options

| Option | Idea | Graph size | Risk to the real release path | Verdict |
|---|---|---|---|---|
| (b) UI jobs finish instantly when pack off | keep edges | none | none | Does not help: with `DIDLE_UI_MAC` true, ui-mac is wanted on macOS and still needs a runner; even a skipped job must wait for its own needs. Rejected. |
| (a) pack variant: `build-pack` / `mac-pack` copies | duplicate the two jobs, pack-on copies carry the edges | +2 jobs, about 380 duplicated lines (the pack steps sit in the middle of mac and build, before the manifest and sign) | Two copies of the release job drift apart; sign/draft need to accept either | Safest for the pack-off path, but the largest and a maintenance trap. |
| (c) `assemble` job after build and the UI jobs | re-pack downstream | +1 job, but the UI must enter before `mac-sign` (mac) and before the manifest, checksums and review summary (build); a late re-pack means redoing manifest, sums, signing input | High: changes what `sign` and `draft` consume | Rejected: the pack is not separable after the fact. |
| (d) no edge, wait inside the job (CHOSEN) | build and mac `needs` revert to the pre-patch-A shape; the existing step "Require the UI inputs" (already gated on `DIDLE_UI_PACK == 'true'`) polls this run's job list through the API, then checks the conclusion | no new job; 2 steps rewritten | Pack off: identical to before patch A (step never runs). Pack on: the job holds its runner while waiting. | Smallest exact diff. |

Costs of (d), stated plainly:
- U: `mac` holds a macOS runner while waiting for `ui-mac`, which also needs one; with a single macOS runner this deadlocks until the wait deadline (then fails loudly). The wait comes late (after the Go build and sign steps of mac), so the usual overlap is large.
- U: the wait counts against the job `timeout-minutes` (mac 30, build 60); the deadlines are 20 and 40 minutes. The owner may raise the mac timeout.
- U: a UI job not yet listed when the wait starts is retried for 5 minutes, then the step fails ("never appeared").
- V: needs `actions: read` and `GH_TOKEN`: both jobs already have `permissions: actions: read`; the patch adds `GH_TOKEN: ${{ github.token }}`. `gh` and `jq` are on the hosted runners (U for macos-15).
- sign and draft: unchanged. They need only `ref`/`build`/`sign` and already skip on a dry run (V, `if` lines 788 and 842).

## The diff (against main, `.github/workflows/didle-release.yml`)

```diff
--- a/.github/workflows/didle-release.yml
+++ b/.github/workflows/didle-release.yml
@@ -92,10 +92,9 @@
   # but the runner is up anyway and the binaries are then signed where they are built). Nothing here is signed with a
   # real key and nothing is published: the archive goes to the `build` job, which adds it to the manifest.
   mac:
-    needs: [ref, ui-mac, ffmpeg-mac]
-    # ui-mac and ffmpeg-mac are skipped unless the UI is on: a skipped need must not skip `mac`, hence !cancelled(). Their own
-    # result is NOT tested here (continue-on-error jobs may report success after a failure, U): the step "Require the UI inputs"
-    # and the artifact download decide, and only when DIDLE_UI_PACK is true.
+    needs: [ref]
+    # No edge to ui-mac or ffmpeg-mac: a static edge would hold this job behind a macOS runner queue with DIDLE_UI_PACK off. With the pack
+    # on, the step "Require the UI inputs" waits for them and checks their result.
     if: ${{ !cancelled() && needs.ref.result == 'success' && vars.DIDLE_RELEASE_ENABLED == 'true' && (vars.DIDLE_MAC_ENABLED == 'true' || inputs.mac) }}
     runs-on: macos-15
     timeout-minutes: 30
@@ -175,12 +174,26 @@
       - name: Require the UI inputs (DIDLE_UI_PACK)
         if: ${{ vars.DIDLE_UI_PACK == 'true' }}
         env:
-          UI_MAC_RESULT: ${{ needs['ui-mac'].result }}
-          FFMPEG_MAC_RESULT: ${{ needs['ffmpeg-mac'].result }}
+          GH_TOKEN: ${{ github.token }}
         run: |
           set -eu
-          [ "$UI_MAC_RESULT" = success ] || { echo "DIDLE_UI_PACK is on but job ui-mac is $UI_MAC_RESULT" >&2; exit 1; }
-          [ "$FFMPEG_MAC_RESULT" = success ] || { echo "DIDLE_UI_PACK is on but job ffmpeg-mac is $FFMPEG_MAC_RESULT" >&2; exit 1; }
+          # No `needs` edge to the UI jobs (a static edge would make this job wait for a macOS runner even with the pack off, dry run 3):
+          # wait here on the run's own job list, only when the pack is on. Fails loudly on any job that is not a success.
+          deadline=$(( $(date +%s) + 1200 ))
+          appear=$(( $(date +%s) + 300 ))
+          for j in ui-mac ffmpeg-mac; do
+            while :; do
+              row=$(gh api "repos/$GITHUB_REPOSITORY/actions/runs/$GITHUB_RUN_ID/attempts/$GITHUB_RUN_ATTEMPT/jobs?per_page=100" --jq ".jobs[] | select(.name == \"$j\") | .status + \" \" + (.conclusion // \"-\")" 2>/dev/null) || row=""
+              case "$row" in
+                "completed success") break ;;
+                completed*) echo "DIDLE_UI_PACK is on but job $j finished as: $row" >&2; exit 1 ;;
+              esac
+              now=$(date +%s)
+              if [ -z "$row" ] && [ "$now" -gt "$appear" ]; then echo "DIDLE_UI_PACK is on but job $j never appeared in this run" >&2; exit 1; fi
+              if [ "$now" -gt "$deadline" ]; then echo "DIDLE_UI_PACK is on but job $j did not finish in time (last state: ${row:-none})" >&2; exit 1; fi
+              sleep 20
+            done
+          done
 
       - name: Download the UI app (DIDLE_UI_PACK)
         if: ${{ vars.DIDLE_UI_PACK == 'true' }}
@@ -400,9 +413,9 @@
           retention-days: 14
 
   build:
-    needs: [ref, mac, mac-sign, ui-linux]
+    needs: [ref, mac, mac-sign]
     # `mac` is skipped when macOS is off: that must not skip the build. A failed mac job (when it ran) stops the release.
-    # ui-linux is skipped unless the UI is on; its result is not tested here: the step "Require the UI inputs" does, only with DIDLE_UI_PACK.
+    # No edge to ui-linux (see mac): the step "Require the UI inputs" waits for it and checks its result, only with DIDLE_UI_PACK.
     if: ${{ !cancelled() && needs.ref.result == 'success' && vars.DIDLE_RELEASE_ENABLED == 'true' && needs.mac.result != 'failure' && needs['mac-sign'].result != 'failure' }}
     runs-on: ubuntu-latest
     timeout-minutes: 60
@@ -530,10 +543,26 @@
       - name: Require the UI inputs (DIDLE_UI_PACK)
         if: ${{ vars.DIDLE_UI_PACK == 'true' }}
         env:
-          UI_LINUX_RESULT: ${{ needs['ui-linux'].result }}
+          GH_TOKEN: ${{ github.token }}
         run: |
           set -eu
-          [ "$UI_LINUX_RESULT" = success ] || { echo "DIDLE_UI_PACK is on but job ui-linux is $UI_LINUX_RESULT" >&2; exit 1; }
+          # No `needs` edge to the UI jobs (a static edge would make this job wait for a macOS runner even with the pack off, dry run 3):
+          # wait here on the run's own job list, only when the pack is on. Fails loudly on any job that is not a success.
+          deadline=$(( $(date +%s) + 2400 ))
+          appear=$(( $(date +%s) + 300 ))
+          for j in ui-linux; do
+            while :; do
+              row=$(gh api "repos/$GITHUB_REPOSITORY/actions/runs/$GITHUB_RUN_ID/attempts/$GITHUB_RUN_ATTEMPT/jobs?per_page=100" --jq ".jobs[] | select(.name == \"$j\") | .status + \" \" + (.conclusion // \"-\")" 2>/dev/null) || row=""
+              case "$row" in
+                "completed success") break ;;
+                completed*) echo "DIDLE_UI_PACK is on but job $j finished as: $row" >&2; exit 1 ;;
+              esac
+              now=$(date +%s)
+              if [ -z "$row" ] && [ "$now" -gt "$appear" ]; then echo "DIDLE_UI_PACK is on but job $j never appeared in this run" >&2; exit 1; fi
+              if [ "$now" -gt "$deadline" ]; then echo "DIDLE_UI_PACK is on but job $j did not finish in time (last state: ${row:-none})" >&2; exit 1; fi
+              sleep 20
+            done
+          done
 
       - name: Download the Linux UI bundle (DIDLE_UI_PACK)
         if: ${{ vars.DIDLE_UI_PACK == 'true' }}
```

## Cases

| Case | Expected | How |
|---|---|---|
| pack off, UI jobs running | mac (if enabled) and build start right after `ref`, as before patch A; UI jobs run in parallel and are not waited for | no edge; step skipped |
| pack off, UI jobs cancelled or red or queued forever | build and mac unaffected (dry run 3 would have finished in 3 minutes) | same |
| pack on, all artifacts | build waits for ui-linux, mac for ui-mac and ffmpeg-mac, then downloads and packs as today | poll returns success |
| pack on, a UI job failed or was cancelled or skipped | the Require step fails with `job X finished as: completed <conclusion>` | proved with a stub `gh` (below) |
| pack on, job succeeded but artifact missing | the existing download or "Check/Prepare" step fails (artifact not found, or "holds no ...") | unchanged steps |
| pack on, UI job never listed or still running at the deadline | step fails: "never appeared" / "did not finish in time" | stub run |
| dry run (`dry_run` input) | never signs: `sign` and `draft` have `!(workflow_dispatch && inputs.dry_run)` (V); mac-sign likewise (V, line 298) | unchanged |

## Checks done

- `git apply --check` of the diff on the real file: OK.
- YAML parse (PyYAML) of the patched scratch copy outside the repo: OK; `mac` needs `[ref]`, `build` needs `[ref, mac, mac-sign]`; no `needs.ui-*` reference is left.
- `bash -n` on both rewritten run blocks: OK. The loop was run with a stub `gh` for success (rc 0), cancelled (rc 1, loud message) and in_progress (rc 1 at the deadline, deadline shortened to 3 s).
- U: the `--jq` expression and the jobs endpoint with `/attempts/N/jobs` were not run against GitHub; the dry run below proves them. actionlint was not available.

## Owner steps and proof run

1. Apply the diff (`git apply`) on a branch, push, merge.
2. Dry run A (the case that failed): `DIDLE_UI_PACK` unset, `DIDLE_UI_LINUX` and `DIDLE_UI_MAC` true, mac on or off. Pass: build (and mac when on) start within a minute of `ref` while ui-mac is still queued.
3. Dry run B: `DIDLE_UI_PACK=true`, `DIDLE_MAC_ENABLED` false. Pass: build log shows the wait and then the UI download; the Linux tar holds the UI. Then, to prove loud failure, rerun with the ui-linux job cancelled by hand: the Require step must fail with the conclusion in its message.
4. Rollback: revert the commit; the workflow returns to patch A (needs edges), which is correct for pack on but slow for pack off.
