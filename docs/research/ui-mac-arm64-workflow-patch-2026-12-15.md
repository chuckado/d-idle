# ui-mac arm64 only: why the CI app is universal, and the workflow patch (card uiarm64)

> status: proposal for the owner. The workflow file is protected (`.github/workflows`), so nothing is applied here. Tags: V = read in a file or in the dry run 8 log (run 49690864514, jobs `ui-mac` and `mac`), U = unverified or from memory. Classic target: this is the macOS release bundle, not D2.

## 1. Why the CI build is universal and the lab build was not

- V The failure: job `mac`, step "Assemble, check and pack the macOS bundle", `machocheck` printed `universal binary (arm64 only expected)` for 23 Mach-O files of `bundle-mac/didle-0.1.9/bin/didle-ui.app` (App, FlutterMacOS and the media_kit pods such as Ass, Avcodec, Mpv, Mbedtls, Xml2). The 8 other checked files (Go binaries, d2d, dylibs) passed. `ok-checked` count 31, universal count 23 (log of job `mac`).
- V The cause is printed by the build itself, in job `ui-mac` (self-hosted lab Mac, Apple Silicon, Flutter 3.50.3), right after `Running pod install`: `Xcode 27 no longer requires macOS binaries to support the x86_64 architecture. To build ARM-only macOS apps now, run: "flutter config --enable-macos-arm64-only". This will become the default behavior in a future Flutter release.` So `flutter build macos --release` on this SDK builds arm64 + x86_64 unless that setting is on.
- V The repo never sets it: `grep` for `enable-macos-arm64-only` finds it only in two research docs; the workflow's `ui-mac` job runs `flutter config --no-analytics` and `flutter build macos --release` (`.github/workflows/didle-release.yml` lines 1008, 1011-1013); `ui/tools/mac.sh` and `tools/macapp.sh` just run `flutter build macos --release` (`ui/tools/mac.sh:48,53`, `tools/macapp.sh:127`). No Podfile or xcconfig sets `ARCHS`, `VALID_ARCHS` or `EXCLUDED_ARCHS`; the only `ONLY_ACTIVE_ARCH` is `YES` in the Debug configuration (`ui/macos/Runner.xcodeproj/project.pbxproj:654`), so Release builds every architecture Flutter asks for. `ui/macos/Podfile` post_install calls only `flutter_additional_macos_build_settings(target)`.
- V The earlier lab apps were arm64 only because of that setting, not because of the host: `docs/research/ui-mac-window-flutter-2026-12-10.md:21` records `lipo -archs` arm64 for the app, `App` and `FlutterMacOS`, "the default build is x86_64+arm64 at 41.3 MB until `flutter config --enable-macos-arm64-only`", and `docs/research/flutter-decision-pack-2026-12-10.md:133` says the same.
- U Why the CI run did not have it: `flutter config` is stored per user, outside the SDK checkout (U: a settings file in the user's home or config dir; I did not read the Flutter 3.50.3 source). The CI job clones a fresh SDK into `RUNNER_TEMP` and the runner service may use a different user or HOME than the lab sessions that set the flag, so the earlier setting does not apply. The log proves only that it was off in this run.
- V `docs/ui-build.md:37` lists "universal (Intel) builds" as NOT verified and `docs/ui-build.md:47` says its lab run was an ad hoc stand-in; the release policy is arm64 only (`.github/workflows/didle-release.yml:277` comment "arm64 only, minimum macOS 15.0"; `release/machocheck/main.go:92,99`).

## 2. What machocheck checks, and why it must stay

- V `release/machocheck/main.go:checkFile`: a fat (universal) file is one finding and the function returns at once (line 92); a thin file is checked for cpu arm64 (99), imported libraries (system path or inside the folder, 106-114) and minimum macOS not above `max_minos` 15.0 (`release/fork-pins.json:35`, lines 115-119).
- U Consequence: the 23 fat files were never checked for links or minos. After the fix these checks run on the app for the first time. A pod or the Flutter engine may link `@rpath` or need a macOS version above 15.0 (the Xcode 27 SDK may set a higher minos; the Runner's own target is 12.0, `project.pbxproj:652`). If so, the next dry run shows a second, separate failure that is not an arm64 problem.

## 3. Options, ranked

1. Build arm64 only with the Flutter setting (recommended, smallest). Add `flutter config --enable-macos-arm64-only` before the build in `ui-mac`. V the message names exactly this command for this SDK and the lab docs record it working. Reasons: no post-processing, the signature Flutter/Xcode wrote stays valid, half the size (20 MB against 41 MB, V in the two docs), and it will be the default later. Risk U: the setting applies to the runner user's config, so the step must run in every job, and the new assertion catches a miss. An environment-variable form is not known to me (U), so I do not propose one. Passing `ARCHS=arm64` to `xcodebuild` through Flutter is not possible with this CLI (U: no pass-through flag known), and a Podfile or xcconfig edit would be a change in `ui/macos` for the UI lane and re-opens the lab build; not needed.
2. `lipo -thin arm64` on every fat Mach-O of the app, then ad hoc re-sign. Works (U) but is a post-process on 23+ files: thinning invalidates every signature and the sealed resources of each framework, so the whole app must be re-signed afterwards. The `mac` job already runs `codesign --force --deep --sign -` and `codesign --verify --strict --deep` on the app after stamping (`didle-release.yml:226-228`), and `mac-sign` re-signs inside-out with the Developer ID identity (`tools/macsign.sh`), so notarization would still work because signing happens last (U, not run). Worse than option 1: more code in a protected file, and the pods' bitcode-free thin result is untested. Keep as fallback if the setting turns out not to cover a pod.
3. Relax machocheck for `didle-ui.app` (accept fat files). Worse: it ships a 41 MB app with an Intel slice that the policy, the `arm64` archive name and the manifest (`darwin/arm64`) say is not shipped, doubles what is notarized and updated, and weakens a check that also guards the Go binaries and d2d. It would also hide the unchecked links and minos of those files (section 2).

## 4. The patch (ui-mac job, protected file, owner applies)

Adds the config step before the build and a failing assertion after "Check the app". Checked: `git apply --check` on the real `.github/workflows/didle-release.yml` at the base of this branch passed; a scratch copy with the patch parsed with PyYAML (steps of `ui-mac`: ..., "Flutter config, arm64 only", "flutter build macos --release", "Check the app", "Assert arm64 only", "Zip the app (symlinks kept)", upload). The assertion shell was not run on a Mac (U): it uses `file`, `lipo -archs` and `find`, all present on macOS, and bash process substitution (macOS bash 3.2 supports it).

```diff
--- a/.github/workflows/didle-release.yml
+++ b/.github/workflows/didle-release.yml
@@ -1008,6 +1008,10 @@
           flutter config --no-analytics
           flutter --version
           bash tools/ui-ci-check.sh
+      # Flutter 3.50.3 builds x86_64+arm64 unless this setting is on (the build log says so); the bundle policy is arm64 only.
+      # The setting lives in the runner user's Flutter config, so it is set here on every run, not assumed.
+      - name: Flutter config, arm64 only
+        run: flutter config --enable-macos-arm64-only
       - name: flutter build macos --release
         working-directory: ui
         run: flutter build macos --release
@@ -1018,6 +1022,19 @@
           test -d "$app/Contents/MacOS"
           echo "app=$app"
           echo "APP=$app" >> "$GITHUB_ENV"
+      # Fail here, not later in job mac (machocheck): every Mach-O of the app, frameworks and pods included, is arm64 only.
+      - name: Assert arm64 only
+        run: |
+          set -eu
+          n=0; bad=0
+          while IFS= read -r f; do
+            file -b "$f" | grep -q 'Mach-O' || continue
+            a=$(lipo -archs "$f")
+            n=$((n + 1))
+            [ "$a" = arm64 ] || { echo "not arm64 only: $f ($a)" >&2; bad=$((bad + 1)); }
+          done < <(find "$APP" -type f)
+          echo "arm64 check: $n Mach-O file(s), $bad not arm64 only"
+          [ "$n" -gt 1 ] && [ "$bad" = 0 ]
       # ditto keeps the framework symlinks; upload-artifact would flatten them, so the app travels as a zip.
       - name: Zip the app (symlinks kept)
         run: |
```

Save the block as `uiarm64.diff` and run `git apply uiarm64.diff` in a checkout of main (or paste the two added steps by hand). The same text goes to the lab-ops card that owns the runner (setting only, no repo file).

## 5. How it is checked, what the mac job still has to pass, owner steps, rollback

- The check: `Assert arm64 only` in `ui-mac` fails the job early if any Mach-O of the built app (main binary, App, FlutterMacOS, every pod framework) reports anything but `arm64` from `lipo -archs`, or if fewer than 2 are found. Then `machocheck` in job `mac` re-checks the packed bundle on the artifact.
- After machocheck the `mac` job still has to pass, all UNVERIFIED because the run stopped at machocheck: links and minos of the 23 app files (section 2); `codesign --verify --strict` of the Go binaries, d2d and `d2d/lib/*.dylib`; `didle --version` smoke; unpack of the tar and `d2d --help` (`didle-release.yml:278-289`); with the UI on, `codesign --verify --strict --deep` of the unpacked `bin/didle-ui.app` and of `bin/ffmpeg`, and `ffmpeg -version` (lines 290-295); upload of `didle-mac`. Later jobs, not in this run: `mac-sign` (`macsign.sh --notarize`, then `macsign.sh --audit` of the app and the hardened-runtime check of `bin/ffmpeg`, lines 366-373; secrets, environment `app-release`, off today), and `build` "Verify what was built" (SHA256SUMS, MANIFEST summary, `darwin/arm64`, `bin/didle-ui.app/Contents/Info.plist` and `bin/ffmpeg` in the darwin tar, lines 734-762). The stamp and ad hoc seal of the app before packing (lines 226-228) is unaffected by thin builds, since it runs on the zip from `ui-mac`.
- Owner steps: (1) apply the diff (protected file); (2) re-run the dry run with `DIDLE_UI_PACK` true on the same ref and read the `ui-mac` assert line (`arm64 check: N Mach-O file(s), 0 not arm64 only`) and the `mac` job; (3) if machocheck now reports links or minos for pods, that is a new finding for the UI lane, not a reason for option 3; (4) real signing and notarization stay the owner's (`docs/ui-build.md` "What the owner runs to notarise").
- Rollback: revert the two added steps (the config setting is harmless to leave; to undo it on the runner user run `flutter config --no-enable-macos-arm64-only`, U exact flag spelling). With the steps gone the build is universal again and `mac` fails at machocheck exactly as in run 49690864514, so there is no silent state: set `DIDLE_UI_PACK` to false to ship without the UI meanwhile.
- Not verified here: no workflow or tool file was edited, nothing ran on a Mac; the Flutter 3.50.3 source was not read (the log message is the evidence for the flag).
