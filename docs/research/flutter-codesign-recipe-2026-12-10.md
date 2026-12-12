# Flutter macOS .app: why codesign --deep fails, and a recipe that verifies (2026-12-10)

> status: spike result (card 54800, from card 54420 of docs/research/flutter-decision-pack-2026-12-10.md). Tags: V = run on the lab Mac mini (M4) via ssh on 2026-12-10, command named; S = secondary; U = not verified (Apple docs knowledge, no credentials here). Script: `experiments/flutter-mac/resign-adhoc.sh`. No window, no notarization attempted.

## 1. Cause

Subject: the spike build `didle_ui.app` (Release, arm64, two versioned frameworks `App.framework` and `FlutterMacOS.framework`), copied with `ditto` so the spike stayed untouched.

- `codesign --verify --strict --deep --verbose=4 didle_ui.app` fails: "nested code is modified or invalid / file modified: .../Frameworks/App.framework" (V, also on the ditto copy: copying is not the cause).
- Each framework verified alone passes (`codesign --verify --strict` on `App.framework` and `FlutterMacOS.framework`: valid on disk, satisfies its Designated Requirement) (V). So the frameworks are fine; the OUTER seal is stale.
- The app's `Contents/_CodeSignature/CodeResources` records one cdhash per nested framework. Read with `python3 -I` plistlib: it holds `App.framework` 7e92ef37..., but the framework on disk is now 2fdb2786...; `FlutterMacOS.framework` matches (a745ff8c...) (V).
- File times fit: the app seal (`CodeResources`, `MacOS/didle_ui`) is 22:04, `App.framework` (its binary, `flutter_assets`, `_CodeSignature`) is 22:10 (V, `ls -laT`). `App.framework` was rebuilt and re-signed AFTER the app was last sealed.
- Conclusion (V for the mismatch, U for the trigger): an incremental `flutter build macos` during the experiments re-embedded and re-signed `App.framework` (new AOT snapshot and assets) without re-sealing the outer app. The first build verified (the spike doc records exit 0 then). Not tested: whether a plain second `flutter build macos --release` always leaves this state; assume yes.
- Not the cause (V): the 6 symlinks (frameworks verify, the re-signed copy verifies with them), extra files from the earlier experiments (the failure is a cdhash mismatch of the framework, not an unsealed file).

## 2. Recipe (verified)

Run on the Mac, on a copy or the build output; macOS only:

```
experiments/flutter-mac/resign-adhoc.sh path/to/didle_ui.app
```

which is, in order (V: output "valid on disk / satisfies its Designated Requirement" for the app and each framework, exit 0):

```
codesign --force --sign - --timestamp=none App.app/Contents/Frameworks/<each>.dylib|.xpc   # none in this app
codesign --force --sign - --timestamp=none App.app/Contents/Frameworks/App.framework
codesign --force --sign - --timestamp=none App.app/Contents/Frameworks/FlutterMacOS.framework
codesign --force --sign - --timestamp=none App.app                                         # last: records the nested cdhashes
codesign --verify --strict --deep --verbose=2 App.app
```

Rules: inside-out, never `--deep` when signing (it hides the order), sign the framework BUNDLE (`Foo.framework`, which follows `Versions/Current`), not files inside it, and always re-sign the app after any change below it. In CI build, then sign, then archive, then verify the extracted result: a signature broken by the later steps is the failure above.

## 3. Archive and extractor round trip (V)

`ditto` of the re-signed app into `didle-spike/bin/didle_ui.app`, `COPYFILE_DISABLE=1 tar -czf a.tgz` on the Mac (8.6 MB class), then the symlink-aware extractor of `agent/w-symlinks` (0b0598d3a) built as a darwin/arm64 test binary (a throwaway `main` calling `didleupdate.ExtractTarGz` with wrapper `didle-spike`, built from `git archive` of that branch's `go.mod`, `internal/didleupdate`, `internal/selfupdate`, ad-hoc signed on the Mac, run there):

- `extract err: <nil>`; the extracted `bin/didle_ui.app` passes `codesign --verify --strict --deep --verbose=2` (exit 0), and `App.framework/{App,Resources}` are still symlinks (`-> Versions/Current/...`) (V).
- Not covered: launching the extracted app, Gatekeeper on a downloaded (quarantined) copy, the exec bits after extraction beyond what verify implies.

## 4. Notarization: what the release workflow needs (U, Apple docs knowledge, nothing run)

Ad-hoc signing passes `codesign --verify` but Gatekeeper rejects a downloaded app. A release needs a Developer ID Application certificate and an App Store Connect API key or app-specific password for `notarytool` (credentials belong in CI secrets, never the repo). Sequence:

1. Build, then sign inside-out with `--sign "Developer ID Application: ..." --options runtime --timestamp` (secure timestamp is required, `--timestamp=none` is ad-hoc only; `--options runtime` = hardened runtime) with `--entitlements app.entitlements` on the main executable. Frameworks and dylibs: same identity, hardened runtime and timestamp, no entitlements.
2. Entitlements (U): release Flutter AOT needs none of `allow-jit` or `allow-unsigned-executable-memory` (those are for the debug JIT engine). Probably only `com.apple.security.network.client` if sandboxed; the spike is not sandboxed (spike doc), so an empty entitlements set may do. Test with the hardened build; add `com.apple.security.cs.allow-jit` only if the app crashes at launch.
3. `codesign --verify --strict --deep`, then zip with `ditto -c -k --keepParent App.app App.zip` (notarytool takes zip, dmg or pkg; our update archive is tar.gz, so the zip is only the submission).
4. `xcrun notarytool submit App.zip --keychain-profile P --wait` (or `--apple-id/--team-id/--password`); on failure `notarytool log <id>`.
5. `xcrun stapler staple App.app` (stapling needs the app, not the zip), `xcrun stapler validate`, `spctl --assess --type execute -vv App.app`. Then make the tar.gz from the stapled app, so the ticket travels inside the bundle.
6. A tar.gz download is not quarantined when fetched by our updater (no browser), so Gatekeeper matters mainly for the first manual install; a stapled app also works offline.

## 5. Open

Hardened-runtime launch of the real AOT build (step 4.2), a clean-build-never-breaks check, Intel/universal builds (spike is arm64 only), and the CI keychain setup.
