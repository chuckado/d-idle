# YAML patch for job `ui-mac`: run on the lab Mac runner (card runneryaml, TASK-74577)

> status: ready for the owner to apply. Verified offline on a scratch copy (see "Checks run"); not applied anywhere. Design and threat model: `docs/process/lab-mac-runner.md` (card runnerdoc).

`.github/workflows/*.yml` is applied by the owner only. This file is the exact text. The patch touches job `ui-mac` of `.github/workflows/didle-release.yml` and nothing else: `runs-on` and one CocoaPods step. `timeout-minutes: 45`, `continue-on-error: true`, `permissions: contents: read`, the `if:` line and every other line stay. `ffmpeg-mac` stays on `macos-15`, and so do `ui-linux`, `mac`, `mac-sign` and every other job: only `ui-mac` holds no secret and has no dependent job, so only it may name the lab Mac.

## Order

Apply this AFTER steps 1 to 4 of `docs/process/lab-mac-runner.md` section 5 (decisions answered, user created, Xcode checked, setup script installed). If the patch merges first, `ui-mac` finds no runner with the label `labmac`, waits in the queue up to 24 h and is cancelled. That is harmless because the job is `continue-on-error`, but it wastes the run. The runner is armed per release run (design section 3.1); a disarmed lab Mac simply leaves `ui-mac` queued.

## How to apply

The owner opens one PR whose only change is this patch to `.github/workflows/didle-release.yml` (no other file). Either apply the unified diff (save the diff block below as `patch.diff`, then `git apply patch.diff` from the repo root) or make the two replacements by hand.

`DIDLE_UI_MAC` stays an on/off switch: the job's `if:` is unchanged. Re-verified on 2026-12-15 against the file as it stands on this branch (other patches moved the lines): `git apply --check` passes on the diff below. If the file moves again before you apply it, make the two replacements by hand; each old_str still occurs once.

Labels: the runner is minted with the custom labels `labmac` and `self-hosted` only, so the job asks for exactly `[self-hosted, labmac]`. A bare `macOS` or `ARM64` in any `runs-on` outside `ui-mac` would match a self-hosted runner that has the default labels, so `tools/ci/runner_labels.py` now rejects them. U: whether GitHub adds the default labels (`macOS`, `ARM64`) to a JIT runner by itself; with `[self-hosted, labmac]` the job matches either way.

### Replacement 1: runner labels

old_str (occurs once in the file; the `ui-mac:` header makes the block unique):

```yaml
  ui-mac:
    needs: ref
    if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && (vars.DIDLE_UI_MAC == 'true' || (vars.DIDLE_UI_PACK == 'true' && (vars.DIDLE_MAC_ENABLED == 'true' || inputs.mac))) }}
    continue-on-error: true
    runs-on: macos-15
```

new_str:

```yaml
  ui-mac:
    needs: ref
    if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && (vars.DIDLE_UI_MAC == 'true' || (vars.DIDLE_UI_PACK == 'true' && (vars.DIDLE_MAC_ENABLED == 'true' || inputs.mac))) }}
    continue-on-error: true
    runs-on: [self-hosted, labmac]
```

### Replacement 2: CocoaPods is checked, never installed

old_str (occurs once):

```yaml
      - name: CocoaPods (media_kit runs pod install; docs/ui-build.md)
        run: pod --version || brew install cocoapods
```

new_str:

```yaml
      - name: CocoaPods (media_kit runs pod install; docs/ui-build.md)
        run: |
          set -eu
          pod --version || { echo "CocoaPods missing on the lab runner; install the pinned version with the setup script" >&2; exit 1; }
```

### Unified diff

```diff
--- a/.github/workflows/didle-release.yml
+++ b/.github/workflows/didle-release.yml
@@ -952,7 +952,7 @@
     needs: ref
     if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && (vars.DIDLE_UI_MAC == 'true' || (vars.DIDLE_UI_PACK == 'true' && (vars.DIDLE_MAC_ENABLED == 'true' || inputs.mac))) }}
     continue-on-error: true
-    runs-on: macos-15
+    runs-on: [self-hosted, labmac]
     timeout-minutes: 45
     permissions:
       contents: read
@@ -970,7 +970,9 @@
           if [ -n "$(git -C "$FLUTTER_ROOT" status --porcelain)" ]; then echo "SDK git checkout has local changes" >&2; exit 1; fi
           echo "$FLUTTER_ROOT/bin" >> "$GITHUB_PATH"
       - name: CocoaPods (media_kit runs pod install; docs/ui-build.md)
-        run: pod --version || brew install cocoapods
+        run: |
+          set -eu
+          pod --version || { echo "CocoaPods missing on the lab runner; install the pinned version with the setup script" >&2; exit 1; }
       - name: Pins (SDK commit, pubspec.lock hash, media_kit versions, pub get --enforce-lockfile)
         run: |
           set -eu
```

## After applying: what the commands print

- `python3 -I tools/ci/runner_labels.py` prints `ok: runner labels (labmac/self-hosted only in didle-release.yml job ui-mac)` and exits 0. On a copy where the same label, or a bare `macOS` or `ARM64`, sits in any other job (for example `build`) it exits 1 with `forbidden runner label ... only job ui-mac of didle-release.yml may use it`.
- `tools/ci/actionlint.sh` should print nothing (exit 0); actionlint accepts a custom label next to `self-hosted`. UNVERIFIED: no actionlint binary was present when this doc was written.

## Revert

Revert the PR (or put `runs-on: macos-15` and the old CocoaPods line back). The label check keeps passing either way: `ui-mac` is the only job allowed to name the label, and no job naming it is also fine. To stop the job without a PR, set the repository variable `DIDLE_UI_MAC` to anything but `true`. Removing the runner itself is section 3.8 of the design doc.

## Checks run (offline, 2026-12-15)

Scratch tree with all current workflow files and the patched `didle-release.yml`; both old_str blocks matched exactly once before replacing. The unified diff passes `git apply --check` on the current `.github/workflows/didle-release.yml` of this branch.

- `python3 -I tools/ci/runner_labels.py --root <patched tree>`: `ok: runner labels (labmac/self-hosted only in didle-release.yml job ui-mac)`, exit 0.
- Same tree with `runs-on: [self-hosted, labmac]` also put into job `build`: `didle-release.yml:326: forbidden runner label 'self-hosted' (job build)` and the same for `'labmac'`, exit 1. The check bites.
- `tools/ci/actionlint.sh`: WARN, binary not found, skipped.
