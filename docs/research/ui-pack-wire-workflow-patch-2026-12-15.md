# Packing the UI into the release archives: workflow patch text (card uipackwire, 2026-12-15)

> status: ready for the owner to apply. `.github/workflows/` is a protected path; this card edited no workflow. Tags: V = read in the named file and line of main at this card's base, or run by me (stated); S = secondary; U = unverified (never run in CI). Target: the classic 1.14d line; nothing here is D2R.

## 0. Starting point

- V (`.github/workflows/didle-release.yml:751-755`): `ui-linux`, `ui-mac` and `ffmpeg-mac` upload `didle-ui-linux` (the Flutter bundle folder), `didle-ui-mac` (`ui-out/didle-ui-mac.zip`, a ditto zip of `didle_ui.app`) and `didle-ffmpeg-mac` (`ffmpeg`, `FFmpeg-LICENSE.txt`, `ffmpeg.sha256`); the comment says packing is "a later card". No job `needs` them.
- V (`cmd/didlepack/ui.go`, `main.go:57-58`): `--ui-dir` takes a Flutter folder for linux/windows (entry `didle-ui[.exe]`, symlinks refused, goes to `bin/didle-ui/`) or an `.app` for darwin (`Contents/Info.plist`, goes to `bin/didle-ui.app`, symlinks kept). `--ffmpeg FILE` needs `--ffmpeg-source https://...` and `licenses/FFmpeg-LICENSE.txt`; `--ffmpeg-sha256` compares the file as given (`pack.go:393-438`).
- V (dry run 2, per the brief): `ref`, `build`, `ui-linux` (full `flutter test`, release build) and `ffmpeg-mac` (pinned ffmpeg 9.1, sha256 in `release/macos/ffmpeg.manifest`) passed. `ui-mac` has not run; whether it lands on a hosted or the lab runner does not matter to this patch.
- V (reading): `build` and `mac` call `didlepack` without `--ui-dir` and `--ffmpeg` (`didle-release.yml:466` and `:194` at base).

## 1. Design (what the patch does and why)

1. **One switch.** Repository variable `DIDLE_UI_PACK`. Not `true` (unset, `false`, anything else): every new step is skipped (`if: vars.DIDLE_UI_PACK == 'true'` or the shell test `[ "$UI_PACK" = true ]`), `--ui-dir`/`--ffmpeg` are not passed, no new check runs. The archives, the manifest, the file set (`tools/didle-release-files.sh`, no new top-level asset: V, it lists six to eight names) and the signing path are byte-for-byte what they are today.
2. **The UI jobs also start when the switch is on** (hunk for `ui-linux`, `ui-mac`, `ffmpeg-mac`): `DIDLE_UI_LINUX`/`DIDLE_UI_MAC` keep working as before; `DIDLE_UI_PACK=true` additionally starts them (the Mac two only when the macOS bundle is built: `DIDLE_MAC_ENABLED` or the `mac` input). The owner sets one variable, not three.
3. **needs edges.** `mac` gets `needs: [ref, ui-mac, ffmpeg-mac]` and `build` gets `ui-linux` added. A skipped need would skip a job whose `if` has no status function, so `mac`'s `if` now starts with `!cancelled() && needs.ref.result == 'success'` (`build` already had both, V `:325`). Neither `if` tests the UI jobs' result: with the switch off that must not matter.
4. **How a red UI job is handled.** Both UI jobs are `continue-on-error: true`. What `needs.<job>.result` reports for such a job after a failure is not something I could verify (U; I recall `success`, with the failure only in the check-run conclusion). The patch therefore does not rely on it. With the switch on, two independent guards run as the first steps that need the artifact: (a) a "Require the UI inputs" step that fails unless `needs.<job>.result == 'success'` (catches `failure`/`skipped` if the result is reported honestly), and (b) `actions/download-artifact` by name, which fails when the artifact does not exist (V behaviour of v4 for a missing name: S, its README; U here). A failed UI job uploaded nothing (`if-no-files-found: error`, V `:807-810`), so (b) catches the case where (a) is blind. Either way the failing step is in `build`/`mac`, so the run is red, `mac`'s failure stops `build` (`needs.mac.result != 'failure'`, V `:325`), and `sign`/`draft` are skipped (they need `build` success, V `:650,:704`). With the switch off both guards are skipped.
5. **Order cost (not a behaviour change).** The edges make `mac` and `build` wait for a UI job that is enabled, including with the switch off (for example `DIDLE_UI_LINUX=true` as in the dry runs). The result is ignored then, but the release waits up to 45 minutes. A hosted-runner job that never gets a runner (queued) would hold `mac` and `build` the same way. Keep `DIDLE_UI_LINUX` and `DIDLE_UI_MAC` off for a real release unless `DIDLE_UI_PACK` is on.
6. **Linux (job `build`).** Steps added before "Assemble the two bundles": require, download `didle-ui-linux` to `ui-in/linux`, then check it: `chmod 755 ui-in/linux/didle-ui` (S: `upload-artifact` does not keep file modes; without this the tar would hold a non-executable `bin/didle-ui/didle-ui`; `didlepack` copies the mode it sees, `ui.go` `copyUIFolder`), `lib/` and `data/` present, and an ABI check of the UI's ELF files against the same pinned glibc/libstdc++ limits as the d2d check (V, `release/fork-pins.json` `linux_abi`). NEEDED libraries not shipped in `lib/` (libmpv, GTK) are printed as notes, not failures: a pinned list for them does not exist (section 3). The loop passes `--ui-dir ui-in/linux` for `linux` only.
7. **Windows.** There is no `ui-windows` job (V, the nine jobs listed in section 5). The Windows zip is packed exactly as today, without `bin/didle-ui/`. With the switch on, Verify asserts the zip holds no `bin/didle-ui` so a later accidental change is noticed. Adding Windows needs the plan's wave 12 (a Windows machine, `ui/windows`), not this card.
8. **macOS (job `mac`).** The UI and ffmpeg go into the **darwin tar through `didlepack`**, not through `tools/macapp.sh` flags. Reason (V reading): `mac-sign` unpacks that tar (`:282`), signs the folder inside-out with `macsign.sh --tar` (it signs a `*.app` in the folder as a unit and every other Mach-O, `macsign.sh:182-196`), and then calls `macapp.sh` on that same signed folder, which copies it into `d.idle.app`. So the dmg, the app and the updater tar all carry the same UI and ffmpeg with no change to `macapp.sh`. Passing `--ui-app`/`--ffmpeg` to `macapp.sh` as well would be wrong: `ditto "$uistage" .../bin/didle-ui.app` merges into the existing app folder, and `check_ffmpeg` compares the pin to the file's hash, which signing has changed (`macapp.sh:75-90,122-148`). The interface of `macapp.sh` stays as is: no card needed.
   - New steps before "Assemble": require, download both artifacts (explicit names, one step each), then "Prepare": unzip with `ditto -x -k` (keeps symlinks), stamp with `tools/macsign.sh --stamp-ui --commit <HEAD>` (writes `BUILD`; the commit is passed because the runner tree has untracked `out/`, `fork/`, so the default would say `-dirty`), re-seal ad hoc, check the ffmpeg binary against the manifest `sha256=` BEFORE signing (it fails on the placeholder), `chmod`, ad hoc sign, and hand the arguments over as `PACK_UI_ARGS` in `GITHUB_ENV`. `--ffmpeg-source` is the manifest's `source_url`; the licence text is copied into `stage-lic`.
   - `--ffmpeg-sha256` is not passed to `didlepack` (the file is signed by then); the check is the manifest compare above.
   - "Assemble" appends `${PACK_UI_ARGS:-}` after `$args`; after the existing smoke of the unpacked tar a block (only with the switch on) checks the stamped app, `codesign --verify --strict --deep`, the executable bit and a `ffmpeg -version` run.
   - The existing `go run ./release/machocheck` runs over the whole folder and now sees the app's frameworks and `ffmpeg` too (U whether the 23 media_kit frameworks pass its arm64/minos/link rules; a fail here is a finding, fixed in `release/machocheck`, see section 3).
9. **mac-sign.** After `macsign.sh --tar`, with the app present: `tools/macsign.sh --audit` on `bin/didle-ui.app` (every Mach-O signed, hardened runtime, secure timestamp; V `macsign.sh:134-152`) and a hardened-runtime check of `bin/ffmpeg`; after `macapp.sh`, the audit again on the app inside `d.idle.app` before it is deleted. No change to the notarize/dmg steps (the zip notarized by `macsign.sh` now includes the UI; its 45-minute limit is U for a 45 MB larger folder).
10. **Dry run with `ref`.** `sign` and `draft` conditions are not touched (V: both keep `!(workflow_dispatch && inputs.dry_run)` and `needs.ref.outputs.custom != 'true'`, `:650,:704`), so a dry run never reaches the release key. One gap found: `mac-sign` has NO such guard (V `:228`: only `needs.mac.result` and `DIDLE_MAC_SIGN`), so a dry run with `DIDLE_MAC_SIGN=true` would sign a branch build with the Developer ID secrets of `app-release`, using a tag checkout. Patch B (optional, independent) closes it. The UI changes make that gap bigger (a UI archive is now signed), so apply B with A.

## 2. Patch A (the pack wiring)

```diff
--- a/.github/workflows/didle-release.yml
+++ b/.github/workflows/didle-release.yml
@@ -8,6 +8,8 @@
 #     DIDLE_MAC_ENABLED=true or, on a manual run, the input `mac`. With neither the draft is exactly the six files it was;
 #     with it seven (the darwin tar.gz); with the job `mac-sign` too (DIDLE_MAC_SIGN) eight (the notarized d.idle-<version>.dmg,
 #     a download only: in SHA256SUMS, never in MANIFEST.json). The set is checked by tools/didle-release-files.sh.
+#   - the Flutter window and ffmpeg are in the archives only with the repository variable DIDLE_UI_PACK=true (default off): jobs
+#     ui-linux, ui-mac and ffmpeg-mac then run and `build` and `mac` pack their artifacts; without it nothing changes.
 # Warning: GitHub creates a missing environment on first use WITHOUT reviewers, and `app-release` has none today (V). Until the owner adds one,
 # `sign` runs unattended on any tag didle-v* pushed by a collaborator with write access. Set the variable last.
 name: didle-release
@@ -90,8 +92,11 @@
   # but the runner is up anyway and the binaries are then signed where they are built). Nothing here is signed with a
   # real key and nothing is published: the archive goes to the `build` job, which adds it to the manifest.
   mac:
-    needs: ref
-    if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && (vars.DIDLE_MAC_ENABLED == 'true' || inputs.mac) }}
+    needs: [ref, ui-mac, ffmpeg-mac]
+    # ui-mac and ffmpeg-mac are skipped unless the UI is on: a skipped need must not skip `mac`, hence !cancelled(). Their own
+    # result is NOT tested here (continue-on-error jobs may report success after a failure, U): the step "Require the UI inputs"
+    # and the artifact download decide, and only when DIDLE_UI_PACK is true.
+    if: ${{ !cancelled() && needs.ref.result == 'success' && vars.DIDLE_RELEASE_ENABLED == 'true' && (vars.DIDLE_MAC_ENABLED == 'true' || inputs.mac) }}
     runs-on: macos-15
     timeout-minutes: 30
     permissions:
@@ -166,6 +171,58 @@
             codesign --force --sign - "$f"
           done
 
+      # ---- UI and ffmpeg in the archive: only with the repository variable DIDLE_UI_PACK=true (default off: nothing below runs)
+      - name: Require the UI inputs (DIDLE_UI_PACK)
+        if: ${{ vars.DIDLE_UI_PACK == 'true' }}
+        env:
+          UI_MAC_RESULT: ${{ needs['ui-mac'].result }}
+          FFMPEG_MAC_RESULT: ${{ needs['ffmpeg-mac'].result }}
+        run: |
+          set -eu
+          [ "$UI_MAC_RESULT" = success ] || { echo "DIDLE_UI_PACK is on but job ui-mac is $UI_MAC_RESULT" >&2; exit 1; }
+          [ "$FFMPEG_MAC_RESULT" = success ] || { echo "DIDLE_UI_PACK is on but job ffmpeg-mac is $FFMPEG_MAC_RESULT" >&2; exit 1; }
+
+      - name: Download the UI app (DIDLE_UI_PACK)
+        if: ${{ vars.DIDLE_UI_PACK == 'true' }}
+        uses: actions/download-artifact@d3f86a106a0bac45b974a628896c90dbdf5c8093  # v4.3.0
+        with:
+          name: didle-ui-mac
+          path: ui-in/didle-ui-mac
+
+      - name: Download ffmpeg (DIDLE_UI_PACK)
+        if: ${{ vars.DIDLE_UI_PACK == 'true' }}
+        uses: actions/download-artifact@d3f86a106a0bac45b974a628896c90dbdf5c8093  # v4.3.0
+        with:
+          name: didle-ffmpeg-mac
+          path: ui-in/didle-ffmpeg-mac
+
+      # The app arrives as a zip made by ditto (ui-mac keeps the framework symlinks that upload-artifact would flatten). It is
+      # stamped (BUILD, tools/macsign.sh --stamp-ui) and sealed ad hoc here; mac-sign re-signs it inside-out with the real identity.
+      # ffmpeg is checked against the sha256 pinned in release/macos/ffmpeg.manifest BEFORE it is signed (signing changes the bytes),
+      # then ad hoc signed like the Go binaries. The paths are handed to the next step through PACK_UI_ARGS.
+      - name: Prepare the UI app and ffmpeg (DIDLE_UI_PACK)
+        if: ${{ vars.DIDLE_UI_PACK == 'true' }}
+        run: |
+          set -eu
+          [ -f ui-in/didle-ui-mac/didle-ui-mac.zip ] || { echo "artifact didle-ui-mac holds no didle-ui-mac.zip" >&2; exit 1; }
+          [ -f ui-in/didle-ffmpeg-mac/ffmpeg ] && [ -f ui-in/didle-ffmpeg-mac/FFmpeg-LICENSE.txt ] || { echo "artifact didle-ffmpeg-mac holds no ffmpeg and FFmpeg-LICENSE.txt" >&2; exit 1; }
+          rm -rf ui-app && mkdir ui-app
+          ditto -x -k ui-in/didle-ui-mac/didle-ui-mac.zip ui-app
+          [ "$(find ui-app -mindepth 1 -maxdepth 1 -name '*.app' | wc -l | tr -d ' ')" = 1 ] || { echo "didle-ui-mac.zip must hold exactly one .app" >&2; exit 1; }
+          app=$(find ui-app -mindepth 1 -maxdepth 1 -name '*.app')
+          bash tools/macsign.sh --stamp-ui --commit "$(git rev-parse HEAD)" "$app"
+          codesign --force --deep --sign - "$app"
+          codesign --verify --strict --deep "$app"
+          m=release/macos/ffmpeg.manifest
+          get() { sed -n "s/^$1=//p" "$m" | head -n 1; }
+          pin=$(get sha256)
+          printf '%s' "$pin" | grep -Eq '^[0-9a-f]{64}$' || { echo "ffmpeg.manifest sha256 is not a pinned 64-hex value" >&2; exit 1; }
+          got=$(shasum -a 256 ui-in/didle-ffmpeg-mac/ffmpeg | awk '{print $1}')
+          [ "$got" = "$pin" ] || { echo "ffmpeg artifact sha256 $got does not match the pin $pin" >&2; exit 1; }
+          chmod 755 ui-in/didle-ffmpeg-mac/ffmpeg
+          codesign --force --sign - ui-in/didle-ffmpeg-mac/ffmpeg
+          echo "PACK_UI_ARGS=--ui-dir $app --ffmpeg ui-in/didle-ffmpeg-mac/ffmpeg --ffmpeg-source $(get source_url)" >> "$GITHUB_ENV"
+
       - name: Assemble, check and pack the macOS bundle
         env:
           VERSION: ${{ steps.tag.outputs.version }}
@@ -174,6 +231,8 @@
           set -eu
           lic=$(jq -r .licenses_dir release/fork-pins.json)
           rm -rf stage-lic && cp -r "$lic" stage-lic && rm -f stage-lic/README.txt
+          # the ffmpeg licence text travels with the binary (didlepack refuses --ffmpeg without it)
+          if [ -n "${PACK_UI_ARGS:-}" ]; then cp ui-in/didle-ffmpeg-mac/FFmpeg-LICENSE.txt stage-lic/; fi
           [ -f stage-lic/GPL-3.0.txt ] || { echo "$lic/GPL-3.0.txt is missing" >&2; exit 1; }
           # the macOS libraries need their licence texts in the bundle (SDL3 zlib, OpenAL Soft LGPL, StormLib MIT)
           for f in SDL3.txt OpenAL-Soft-LGPL-2.0.txt StormLib-MIT.txt; do
@@ -193,7 +252,7 @@
           # shellcheck disable=SC2086
           go run ./cmd/didlepack --os darwin --out "bundle-mac/didle-$VERSION" --version "$VERSION" \
             --didle out/mac/didle --d2bot out/mac/d2bot --d2dview out/mac/d2dview \
-            --d2d "$fork_root/d2d" $args \
+            --d2d "$fork_root/d2d" $args ${PACK_UI_ARGS:-} \
             --licenses stage-lic --overlay data/overlay/didle-v1 \
             --d2d-repo "https://github.com/$(jq -r .repo release/fork-pins.json)" --d2d-commit "$fork_sha" \
             --bot-repo "https://github.com/$GITHUB_REPOSITORY" --bot-commit "$(git rev-parse HEAD)" --bot-tag "$BOT_TAG" \
@@ -212,6 +271,15 @@
           tar xzf "mac-out/didle-$VERSION-darwin-arm64.tar.gz" -C "$RUNNER_TEMP"
           [ -x "$RUNNER_TEMP/didle-$VERSION/d2d/d2d" ] || { echo "d2d lost its executable bit in the archive" >&2; exit 1; }
           "$RUNNER_TEMP/didle-$VERSION/d2d/d2d" --help >/dev/null
+          # with the UI on: the app and ffmpeg are in the archive, intact and runnable (U until the first run)
+          if [ -n "${PACK_UI_ARGS:-}" ]; then
+            u="$RUNNER_TEMP/didle-$VERSION/bin"
+            [ -f "$u/didle-ui.app/Contents/Info.plist" ] && [ -f "$u/didle-ui.app/Contents/Resources/BUILD" ] || { echo "the archive holds no stamped bin/didle-ui.app" >&2; exit 1; }
+            codesign --verify --strict --deep "$u/didle-ui.app"
+            [ -x "$u/ffmpeg" ] || { echo "ffmpeg lost its executable bit in the archive" >&2; exit 1; }
+            codesign --verify --strict "$u/ffmpeg"
+            "$u/ffmpeg" -hide_banner -version | head -n 1
+          fi
 
       - uses: actions/upload-artifact@ea165f8d65b6e75b540449e92b4886f43607fa02  # v4.6.2
         with:
@@ -282,6 +350,12 @@
           tar xzf "mac-in/didle-$version-darwin-arm64.tar.gz" -C mac-work
           tools/macsign.sh --notarize --tar "mac-out/didle-$version-darwin-arm64.tar.gz" --out mac-zip "mac-work/didle-$version"
           cp mac-in/SOURCE-mac.txt mac-out/
+          # with the UI in the folder (DIDLE_UI_PACK at the mac job): every Mach-O of the app signed with the runtime flag and a
+          # secure timestamp, and ffmpeg signed with the runtime flag
+          if [ -d "mac-work/didle-$version/bin/didle-ui.app" ]; then
+            bash tools/macsign.sh --audit "mac-work/didle-$version/bin/didle-ui.app"
+            codesign -dvv "mac-work/didle-$version/bin/ffmpeg" 2>&1 | grep -q 'flags=0x[0-9a-f]*([^)]*runtime' || { echo "bin/ffmpeg has no hardened runtime flag" >&2; exit 1; }
+          fi
           # the signature adds bytes: the manifest wants the unpacked size of the SIGNED folder
           find "mac-work/didle-$version" -type f -exec stat -f %z {} + | awk '{s+=$1} END {print s}' > mac-out/unpacked.txt
       # The installer: d.idle.app (the signed bundle above plus the launcher cmd/didleapp and the menu bar helper) in a dmg, notarized and stapled
@@ -298,6 +372,10 @@
           mkdir -p mac-app
           swiftc -O -swift-version 5 -o mac-app/d.idle-menubar release/macos/menubar/main.swift
           tools/macapp.sh --notarize --dmg --menubar mac-app/d.idle-menubar --out mac-app "mac-work/didle-$version"
+          # macapp.sh copies the folder, UI app and ffmpeg included, into the app and seals it again: audit what the dmg holds
+          if [ -d "mac-work/didle-$version/bin/didle-ui.app" ]; then
+            bash tools/macsign.sh --audit "mac-app/d.idle.app/Contents/Resources/bundle/bin/didle-ui.app"
+          fi
           rm -rf mac-app/d.idle.app mac-app/dmg-stage mac-app/d.idle-menubar
           rm -f mac-app/*-app.zip
           spctl -a -vvv -t open --context context:primary-signature "mac-app/d.idle-$version.dmg"
@@ -320,8 +398,9 @@
           retention-days: 14
 
   build:
-    needs: [ref, mac, mac-sign]
+    needs: [ref, mac, mac-sign, ui-linux]
     # `mac` is skipped when macOS is off: that must not skip the build. A failed mac job (when it ran) stops the release.
+    # ui-linux is skipped unless the UI is on; its result is not tested here: the step "Require the UI inputs" does, only with DIDLE_UI_PACK.
     if: ${{ !cancelled() && needs.ref.result == 'success' && vars.DIDLE_RELEASE_ENABLED == 'true' && needs.mac.result != 'failure' && needs['mac-sign'].result != 'failure' }}
     runs-on: ubuntu-latest
     timeout-minutes: 60
@@ -444,9 +523,53 @@
           go build -trimpath -o out/tools/d2sign ./cmd/d2sign
           go build -trimpath -o out/tools/didlesign ./release/didlesign
 
+      # ---- UI in the Linux archive: only with the repository variable DIDLE_UI_PACK=true (default off: nothing below runs).
+      # The Windows zip has no UI: no ui-windows job exists yet, so --ui-dir is passed for linux only.
+      - name: Require the UI inputs (DIDLE_UI_PACK)
+        if: ${{ vars.DIDLE_UI_PACK == 'true' }}
+        env:
+          UI_LINUX_RESULT: ${{ needs['ui-linux'].result }}
+        run: |
+          set -eu
+          [ "$UI_LINUX_RESULT" = success ] || { echo "DIDLE_UI_PACK is on but job ui-linux is $UI_LINUX_RESULT" >&2; exit 1; }
+
+      - name: Download the Linux UI bundle (DIDLE_UI_PACK)
+        if: ${{ vars.DIDLE_UI_PACK == 'true' }}
+        uses: actions/download-artifact@d3f86a106a0bac45b974a628896c90dbdf5c8093  # v4.3.0
+        with:
+          name: didle-ui-linux
+          path: ui-in/linux
+
+      - name: Check the Linux UI bundle (DIDLE_UI_PACK)
+        if: ${{ vars.DIDLE_UI_PACK == 'true' }}
+        run: |
+          set -eu
+          # upload-artifact does not keep file modes (S, its README): restore the entry binary's before the pack
+          chmod 755 ui-in/linux/didle-ui
+          [ -d ui-in/linux/lib ] && [ -d ui-in/linux/data ] || { echo "didle-ui-linux holds no lib/ and data/" >&2; exit 1; }
+          # every ELF of the UI: glibc and libstdc++ symbol versions within the pinned limits (the bundle's own ABI baseline)
+          maxg=$(jq -r .linux_abi.max_glibc release/fork-pins.json)
+          maxx=$(jq -r .linux_abi.max_glibcxx release/fork-pins.json)
+          fail=0
+          for f in ui-in/linux/didle-ui $(find ui-in/linux/lib -type f -name '*.so*'); do
+            for pair in "GLIBC_:$maxg" "GLIBCXX_:$maxx"; do
+              pre=${pair%%:*}; lim=${pair#*:}
+              top=$(objdump -T "$f" | grep -o "$pre[0-9][0-9.]*" | sed "s/^$pre//" | sort -V | tail -n 1)
+              if [ -n "$top" ] && [ "$(printf '%s\n%s\n' "$top" "$lim" | sort -V | tail -n 1)" != "$lim" ]; then
+                echo "$f needs $pre$top, newer than the pinned $pre$lim" >&2; fail=1
+              fi
+            done
+            # informational: NEEDED libraries that are not shipped next to the UI (libmpv, GTK: system packages). A pinned list is a later card.
+            for n in $(readelf -d "$f" | sed -n 's/.*(NEEDED).*\[\(.*\)\]/\1/p'); do
+              [ -e "ui-in/linux/lib/$n" ] || echo "note: $f needs system library $n"
+            done
+          done
+          exit $fail
+
       - name: Assemble the two bundles
         env:
           VERSION: ${{ steps.meta.outputs.version }}
+          UI_PACK: ${{ vars.DIDLE_UI_PACK }}
           BOT_COMMIT: ${{ steps.meta.outputs.bot_commit }}
           FORK_REPO: ${{ steps.meta.outputs.fork_repo }}
           FORK_TAG: ${{ steps.meta.outputs.fork_tag }}
@@ -462,6 +585,8 @@
             args=""
             for l in $(jq -r ".libs.$os[]" release/fork-pins.json); do args="$args --lib fork/$os-root/$l"; done
             case $os in linux) ext=""; pk="--tar didle-out/didle-$VERSION-linux-x86_64.tar.gz" ;; windows) ext=".exe"; pk="--zip didle-out/didle-$VERSION-windows-x86_64.zip" ;; esac
+            ui=""
+            if [ "$UI_PACK" = true ] && [ "$os" = linux ]; then ui="--ui-dir ui-in/linux"; fi
             # shellcheck disable=SC2086
             go run ./cmd/didlepack --os "$os" --out "bundle-$os/didle-$VERSION" --version "$VERSION" \
               --didle "out/$os/didle$ext" --d2bot "out/$os/d2bot$ext" --d2dview "out/$os/d2dview$ext" \
@@ -469,7 +594,7 @@
               --licenses stage-lic --overlay data/overlay/didle-v1 \
               --d2d-repo "https://github.com/$FORK_REPO" --d2d-commit "$FORK_COMMIT" --d2d-tag "$FORK_TAG" \
               --bot-repo "https://github.com/$GITHUB_REPOSITORY" --bot-commit "$BOT_COMMIT" --bot-tag "$BOT_TAG" \
-              $pk
+              $ui $pk
           done
           cp "bundle-linux/didle-$VERSION/SOURCE.txt" didle-out/SOURCE.txt
 
@@ -578,6 +703,7 @@
       - name: Verify what was built (nothing is published here)
         env:
           VERSION: ${{ steps.meta.outputs.version }}
+          UI_PACK: ${{ vars.DIDLE_UI_PACK }}
         run: |
           set -eu
           ( cd didle-out && sha256sum -c SHA256SUMS )
@@ -586,8 +712,18 @@
           got=$("$RUNNER_TEMP/didle-$VERSION/didle" --version | head -n 1)
           case "$got" in *"$VERSION"*) ;; *) echo "didle --version says: $got" >&2; exit 1 ;; esac
           unzip -l "didle-out/didle-$VERSION-windows-x86_64.zip" | grep -q "didle-$VERSION/didle.exe"
+          if [ "$UI_PACK" = true ]; then
+            # the Linux archive holds the UI and its entry binary is executable; the Windows zip has no UI yet and must say so by absence
+            tar tvzf "didle-out/didle-$VERSION-linux-x86_64.tar.gz" | grep -Eq "^-rwx[^ ]* .* didle-$VERSION/bin/didle-ui/didle-ui\$" || { echo "linux tar: bin/didle-ui/didle-ui missing or not executable" >&2; exit 1; }
+            tar tzf "didle-out/didle-$VERSION-linux-x86_64.tar.gz" | grep -q "^didle-$VERSION/bin/didle-ui/data/" || { echo "linux tar: bin/didle-ui/data/ missing" >&2; exit 1; }
+            ! unzip -l "didle-out/didle-$VERSION-windows-x86_64.zip" | grep -q "didle-$VERSION/bin/didle-ui" || { echo "windows zip unexpectedly holds a UI" >&2; exit 1; }
+          fi
           if [ -f "didle-out/didle-$VERSION-darwin-arm64.tar.gz" ]; then
             tar tzf "didle-out/didle-$VERSION-darwin-arm64.tar.gz" | grep -q "^didle-$VERSION/d2d/d2d$"
+            if [ "$UI_PACK" = true ]; then
+              tar tzf "didle-out/didle-$VERSION-darwin-arm64.tar.gz" | grep -q "^didle-$VERSION/bin/didle-ui.app/Contents/Info.plist$" || { echo "darwin tar: bin/didle-ui.app missing" >&2; exit 1; }
+              tar tzf "didle-out/didle-$VERSION-darwin-arm64.tar.gz" | grep -q "^didle-$VERSION/bin/ffmpeg$" || { echo "darwin tar: bin/ffmpeg missing" >&2; exit 1; }
+            fi
             out/tools/didlemanifest summary -in didle-out/MANIFEST.json | grep -q "darwin/arm64"
           fi
           if [ -f "didle-out/d.idle-$VERSION.dmg" ]; then
@@ -748,13 +884,13 @@
           esac
 
   # ---- Flutter UI build jobs (card uiworkflow; plan docs/research/ui-in-0.1.10-packaging-plan-2026-12-14.md, option A) ----
-  # OFF by default (repository variables DIDLE_UI_LINUX, DIDLE_UI_MAC), continue-on-error, and NO other job needs them:
-  # they cannot block or change the release. They only upload the built app as an artifact; putting it into the archives
-  # (didlepack --ui-dir) is a later card. Not run in CI yet (U). No third-party action: the Flutter SDK is a plain git clone
+  # OFF by default (repository variables DIDLE_UI_LINUX, DIDLE_UI_MAC, or DIDLE_UI_PACK), continue-on-error. With DIDLE_UI_PACK off, `mac` and `build` wait for them but ignore their result:
+  # they cannot block or change the release. They upload the built app as an artifact; with DIDLE_UI_PACK=true (which also
+  # starts them) the jobs `build` and `mac` download it and pack it (didlepack --ui-dir, --ffmpeg). No third-party action: the Flutter SDK is a plain git clone
   # at the tag of ui/.flutter-version, its commit checked against release/ui-pins.json by tools/ui-ci-check.sh.
   ui-linux:
     needs: ref
-    if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && vars.DIDLE_UI_LINUX == 'true' }}
+    if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && (vars.DIDLE_UI_LINUX == 'true' || vars.DIDLE_UI_PACK == 'true') }}
     continue-on-error: true
     runs-on: ubuntu-24.04
     # debian:13 is the ABI baseline of the Linux bundle (glibc 2.41), see the ABI check in `build`.
@@ -812,7 +948,7 @@
 
   ui-mac:
     needs: ref
-    if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && vars.DIDLE_UI_MAC == 'true' }}
+    if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && (vars.DIDLE_UI_MAC == 'true' || (vars.DIDLE_UI_PACK == 'true' && (vars.DIDLE_MAC_ENABLED == 'true' || inputs.mac))) }}
     continue-on-error: true
     runs-on: macos-15
     timeout-minutes: 45
@@ -866,7 +1002,7 @@
   # mac-sign signs bin/ffmpeg with the rest of the folder once a later card passes it to `mac`. Needs no secrets.
   ffmpeg-mac:
     needs: ref
-    if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && vars.DIDLE_UI_MAC == 'true' }}
+    if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && (vars.DIDLE_UI_MAC == 'true' || (vars.DIDLE_UI_PACK == 'true' && (vars.DIDLE_MAC_ENABLED == 'true' || inputs.mac))) }}
     continue-on-error: true
     runs-on: macos-15
     timeout-minutes: 30
```

## 3. Patch B (optional but recommended: mac-sign never on a dry run)

```diff
--- a/.github/workflows/didle-release.yml
+++ b/.github/workflows/didle-release.yml
@@ -224,8 +224,10 @@
   # DIDLE_MAC_SIGN=true (not set) on top of the mac job, and the environment `app-release` (no required reviewer today, V). The secrets
   # are named here only; their values are the owner's one-time setup. The keychain lives in RUNNER_TEMP and is deleted after.
   mac-sign:
-    needs: mac
-    if: ${{ needs.mac.result == 'success' && vars.DIDLE_MAC_SIGN == 'true' }}
+    needs: [ref, mac]
+    # Never on a dry run: it signs with the Developer ID secrets of the environment, and a dry run may build a branch, not the tag
+    # this job checks out below.
+    if: ${{ needs.mac.result == 'success' && vars.DIDLE_MAC_SIGN == 'true' && needs.ref.outputs.custom != 'true' && !(github.event_name == 'workflow_dispatch' && inputs.dry_run) }}
     runs-on: macos-15
     environment: app-release
     timeout-minutes: 45
```

## 4. What the Verify steps need, and what the tools need

| Check | Where | Status |
|---|---|---|
| `sha256sum -c SHA256SUMS`, manifest summary, `didle --version` from the extracted Linux tar, windows zip lists `didle.exe` | `build` "Verify what was built" | exists (V `:583-590` at base) |
| Linux tar: `bin/didle-ui/didle-ui` is mode `-rwx`, `bin/didle-ui/data/` present; Windows zip holds no UI | same step, added, only with the switch | patch A |
| Darwin tar: `bin/didle-ui.app/Contents/Info.plist` and `bin/ffmpeg` present | same step, added | patch A |
| ABI of the UI ELF files (glibc, libstdc++ max versions) | `build`, new step "Check the Linux UI bundle" | patch A. The existing "Check the Linux ABI" step only covers `d2d/` (V `root=".../d2d"`). NEEDED libraries are printed, not enforced |
| Stamped app, `codesign --strict --deep`, ffmpeg executable and runnable in the unpacked mac tar | `mac` assemble step | patch A (U until run) |
| `macsign.sh --audit` of the signed app and of the app inside `d.idle.app`, hardened runtime of `bin/ffmpeg` | `mac-sign` | patch A (needs DIDLE_MAC_SIGN, owner step E2) |
| `tools/didle-release-files.sh check` | `draft` | unchanged: no new top-level asset (V) |

Tool changes: **none are needed for the patch to run.** Follow-up cards if the owner wants them (not done here): (1) `tools/ui-ci-check.sh` or `release/fork-pins.json` get a pinned list of system libraries the UI may need (`libmpv.so.2`, GTK) so the NEEDED note becomes a failure (file: `release/fork-pins.json` `linux_abi`, new key; the check text in `build`); (2) if `release/machocheck` rejects the app's frameworks (rules in `release/machocheck`), a small allow rule for `bin/didle-ui.app` or a separate check call; (3) `upload-artifact` mode loss: a cleaner fix is to tar the Linux bundle inside `ui-linux` (workflow only, but changes the artifact the dry run already proved); the `chmod` here is the smaller change; (4) the UI's provenance line for `SOURCE.txt` on darwin (V: `uiText` adds none for darwin, `ui.go`) and the Linux text promises UI licences in `licenses/` that `stage-lic` may not hold (U, plan section 3, owner legal item E7).

## 5. Owner steps, expected result, rollback

1. Apply patch A (and B) to `.github/workflows/didle-release.yml` (protected path): `git apply A.diff B.diff` from a clean checkout of the same base, or paste the hunks. Review the diff; no secret or environment changes.
2. Set `DIDLE_UI_PACK=true` last (variables: `DIDLE_RELEASE_ENABLED` already true; `DIDLE_MAC_ENABLED=true` or the dispatch input `mac` for the Mac half).
3. Dry run: `workflow_dispatch`, `dry_run=true`, `ref=main`, optional `mac=true`. Expected jobs: `ref`, `ui-linux`, `ui-mac` and `ffmpeg-mac` (if the Mac half is on), `mac` (waits for the two Mac UI jobs), `build`; skipped: `mac-sign` (with B), `sign`, `draft`. Expected artifacts: `didle-ui-linux`, `didle-ui-mac`, `didle-ffmpeg-mac`, `didle-mac`, `didle-assets` with a Linux tar holding `bin/didle-ui/` and a darwin tar holding `bin/didle-ui.app` and `bin/ffmpeg`. "Verify what was built" green is gate E1 of the plan; E2 (audit) needs `DIDLE_MAC_SIGN` on a real tag run, not a dry run once B is in.
4. Likely first failures (all U): `machocheck` on the frameworks; `codesign --force --deep --sign -` on the app; a `ui-mac` that never gets a runner (the `mac` job then waits: cancel the run).
5. Rollback: set `DIDLE_UI_PACK` to anything but `true` (or delete it): the next run packs exactly as before (case 1 below). To drop the code, `git apply -R` the two diffs. Archives already published are unaffected either way.

## 6. Validation and case table

- V (run for this card): `git apply --check` of patch A and of patch B against the real `.github/workflows/didle-release.yml` at the base commit (both ok), and of B after A (sequence ok).
- V: `yaml.safe_load` of the patched scratch copies (A, B, A+B) outside the repo: parses, the same nine jobs; `mac` needs `[ref, ui-mac, ffmpeg-mac]`, `build` needs `[ref, mac, mac-sign, ui-linux]`, `mac-sign` needs `[ref, mac]` with B.
- V: `bash -n` of every `run:` block of the patched copy: no syntax error. `actionlint` and `shellcheck` are not installed here (not run).
- U: GitHub's evaluation of the expressions and the `needs` result of a `continue-on-error` job; nothing has run in CI.

| Case | `mac` | `build` | Outcome |
|---|---|---|---|
| 1. Pack off (variable unset), UI vars off | runs as today (the UI needs are skipped; `!cancelled()` and `ref` success keep it running) | runs as today | no new step runs; archives identical to today; `sign`/`draft` unchanged |
| 1b. Pack off, `DIDLE_UI_LINUX=true`, ui-linux red | as today | waits for ui-linux, ignores its result, no UI step | release unchanged (only later by the UI job's duration) |
| 2. Pack on, all three artifacts present | require ok, packs app + ffmpeg | require ok, packs `bin/didle-ui/` into the Linux tar | tars hold the UI; Verify and audit run; Windows zip has no UI |
| 3. Pack on, an artifact missing (job skipped, vars off in an old setup, or upload failed) | "Require" or the download step fails | same for `ui-linux` | red run in `mac`/`build`, nothing signed or drafted (`mac` red stops `build`; `build` red skips `sign` and `draft`) |
| 4. Pack on, a UI job red (continue-on-error) | require fails if the result reads `failure`; otherwise the download fails (no artifact) | same | red run, loudly, same as 3 |
| 5. Dry run with `ref`, any of the above | with B, `mac-sign` skipped | `sign`/`draft` skipped (`custom`, `dry_run`) | never signs with the release key; the Developer ID is not used with B |
