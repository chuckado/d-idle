# Flutter UI on Linux and Windows: what it takes (2026-12-12)

> status: research, docs only (card uiwinlin, TASK-74200). Follows the Mac-first plans: [flutter-app-week-one-plan-2026-12-11.md](flutter-app-week-one-plan-2026-12-11.md), [flutter-tripwires-and-gates-2026-12-11.md](flutter-tripwires-and-gates-2026-12-11.md), [flutter-mac-bundle-options-2026-12-10.md](flutter-mac-bundle-options-2026-12-10.md), [standalone-native-ui-plan-2026-12-10.md](standalone-native-ui-plan-2026-12-10.md). Tags: V = read in this repo (file named) or fetched (URL named); S = secondary or general knowledge; U = unverified. Target is the desktop Flutter SDK pinned in `ui/.flutter-version` (3.50.3, V). Nothing was built or run for this doc. No Blizzard art. Hosts are named by role only.

## 0. Summary

- The UI is a separate program (`didle-ui`) that talks to the bot over the loopback watch API (V standalone-native-ui-plan section "separate program"). So the UI never needs the game or the bot code on its own OS, only a reachable bot address and token. This is what makes Windows cheap: the bot already ships a Windows bundle (V docs/releases/0.1.6.md: Windows zip with `didle.exe`; d2d for Windows from the fork artifact `d2d-Windows`, V docs/self-update-didle.md), so Windows friends already have a bot; the UI is an additional folder inside the same zip.
- Linux: same build line as Mac with GTK 3 dev packages; ship inside the existing `.tar.gz` bundle, not as a separate AppImage (section 2).
- Windows: needs Visual Studio "Desktop development with C++" to build (V flutter.dev below), a Windows runner (the lab has one by role), a zip layout with the VC++ runtime DLLs next to the exe, and an unsigned-first policy that matches today's bundle (V 0.1.6 notes: "Windows binaries are not code-signed").
- Nothing in `ui/` has a `linux/` or `windows/` runner yet (V `ls ui`: `macos` only). Both need `flutter create --platforms=linux,windows .` and a review of the generated files (S).
- Effort: about 9 cards (section 9). Biggest unknowns are font and DPI differences, the Windows unsigned-SmartScreen experience and the Linux GL driver spread (all U until a machine runs it).

## 1. What ui/ pins today (V)

- `ui/.flutter-version`: `3.50.3`. `ui/pubspec.yaml`: Dart SDK `^3.14.2`, only `flutter` and dev packages `flutter_test`, `flutter_lints ^6.0.0`; assets `assets/tokens.json`; one fragment shader `assets/shaders/glow.frag`. No plugin packages, so no per-OS plugin code to port (V pubspec). That is the best news for portability: the runner folders are the only per-OS code (S).
- Gates today run on the lab Mac mini only (V `ui/tools/README.md`): static (format, analyze, test, `pub get --enforce-lockfile`), idle CPU focused and unfocused <= 10 % of one core, RSS <= 250 MB, pixel diff INFO until the owner sets a tolerance (`gates.conf`: `pixel_tol_level` and `pixel_max_pct` empty).
- The Mac app ships inside the darwin bundle; the updater's extractor admits relative in-bundle symlinks for darwin only (V `internal/didleupdate/extract.go`: `AllowLinks`, `MaxLinks: 256`, tests `extract_links_test.go`, `extract_links_adv_test.go`).

## 2. Linux

### 2.1 Build requirements

- V (https://docs.flutter.dev/platform-integration/linux/setup, fetched 2026-12-12): Ubuntu/Debian build packages `clang cmake ninja-build pkg-config libgtk-3-dev libstdc++-12-dev`. The Flutter Linux embedder is GTK 3 (S, the packages above are the proof).
- V (https://docs.flutter.dev/platform-integration/linux/building): `flutter build linux --release` puts the app in `build/linux/x64/release/bundle/`; "include everything in the bundle directory"; runtime needs `libgtk-3-0 libblkid1 liblzma5`; inspect with `ldd`. The docs page states it reflects Flutter 3.50 (page updated 2026-11-03), the pinned line.
- Fragment shader: Impeller on Linux is not necessarily the default renderer on 3.50 (U; check `flutter build linux` release notes for 3.50). Our `glow.frag` must be compiled by the Flutter shader tool at build time; that is OS independent (S), but the GL or Vulkan driver at run time is the risk (section 7, R2).
- ABI: the bot's Linux bundle is held to a glibc and libstdc++ pin (V docs/self-update-didle.md: baseline Debian 13, glibc 2.41, GLIBCXX 3.4.33, enforced by the release workflow step "Check the Linux ABI of the bundle"). Build the UI in the same `debian:13` container so the bundle's `libflutter_linux_gtk.so` and the app need nothing newer (S that the Flutter engine lib is prebuilt against an older baseline; check with `readelf` as the existing gate does, U).
- GTK is a SYSTEM library, not bundled. The d2d side avoided system `.so` by shipping `lib/` plus a short allow-list (V). For the UI, `libgtk-3-0` and its stack (X11 or Wayland, GL) cannot be shipped sensibly (S). The gate's allow-list gets a GTK entry and the launcher names the package when it is missing (as `libcheck.go` already does for libsndio and libdecor, V self-update doc).

### 2.2 AppImage versus the existing bundle

| Option | Verdict |
|---|---|
| Extra folder `bin/didle-ui/` (or `ui/`) inside `didle-<ver>-linux-amd64.tar.gz` | Chosen. One archive, one signed manifest, the updater already extracts regular files and dirs on Linux (V `extract.go`). Needs one new name only if the folder is not under `bin/` (V: `programItems` is `didle, didle.exe, bin, d2d, licenses, SOURCE.txt, VERSION`). Put it under `bin/` to avoid a list change. |
| AppImage of the whole bot plus UI | Rejected. The bot bundle is a folder with `data/` beside it; an AppImage is a read-only squashfs, and self-update replaces the folder (V swap design). AppImage needs FUSE 2 on many distros (S) and a new signing and update path. |
| AppImage of the UI only, next to the tar.gz | Possible later; adds a second asset and a second version-skew problem (same objection as option (b) in flutter-mac-bundle-options). Not now. |
| Snap, Flatpak, deb/rpm | Not for the bundle: they own the install location and the updater. A Flatpak sandbox would also hide the bot's loopback and `data/` dir (S). Out of scope. |

How the UI starts next to the bot: the launcher (`didle`) already starts the bot and knows the dashboard address and token (V standalone-native-ui-plan: "the launcher passes the address and token to a trusted child without printing it"). On Linux the launcher spawns `bin/didle-ui/didle_ui` the same way; `--background` keeps working because the UI is optional (S). Autostart stays the launcher's concern (V standalone-bundle.md: notify-send on Linux, skipped silently when absent). If no GTK or no display exists (headless server running the bot), the launcher must not fail: UI start is best effort and the browser dashboard remains (S, design rule to put in the card's acceptance).

Symlinks: a Flutter Linux bundle has none by default (S), so the extractor needs no change on Linux (the Mac-only `AllowLinks` stays off). Verify with `find bundle -type l` in the build job (U).

### 2.3 Linux signing

None required. The bundle's integrity is the signed `MANIFEST.json` (V self-update doc), so a Linux UI folder is covered by the existing signature with no new key. Distro package signing does not apply to a tar.gz.

## 3. Windows

### 3.1 Does Windows need the bot, or only a viewer?

- V: the release already has a Windows zip with `didle.exe` (docs/releases/0.1.6.md), the d2d fork builds a Windows artifact (V self-update doc), and the launcher has Windows pieces: Job Object for stop-the-tree, hidden start, autostart through `HKCU\...\Run`, toasts (V standalone-bundle.md). So friends on Windows run the bot LOCALLY inside that zip, under the Windows d2d build. The 0.1.6 notes say the zip was built and its manifest signed but "not yet run on a Windows machine" (V 0.1.6.md line about Windows), and tray, toast and autostart were not hand-checked (V).
- Consequence: the UI on Windows is the same local-loopback viewer as on Linux and Mac, started by `didle.exe`. No remote-viewer mode is needed for friends (S).
- A viewer-only Windows build (the bot runs on a Linux box or the lab, the Windows machine only watches) needs a non-loopback transport. The watch API is loopback with a token by design (V standalone-native-ui-plan); exposing it is a security decision, not a build task. Out of scope here; listed as an open question (section 10).
- Gap: the Windows bot itself is untested in play (V 0.1.6.md). The UI plan must not be gated on it for build and viewer tests (which can use the recorded fixtures, V `ui/test/fixtures`), but a Windows UI release should wait for the bot-on-Windows drill (S).

### 3.2 Build requirements

- V (https://docs.flutter.dev/platform-integration/windows/setup, fetched 2026-12-12): Visual Studio with the "Desktop development with C++" workload (workload id `Microsoft.VisualStudio.Workload.NativeDesktop`). Exact Windows and Visual Studio version minimums are on that page; I did not extract them (U, read before the card starts, and pin them in `ui/tools`).
- V (https://docs.flutter.dev/platform-integration/windows/building): output is `build\windows\runner\<mode>\` with `.exe`, all `.dll` files from that folder, the `data` directory, plus the Visual C++ redistributables; app-local option copies `msvcp140.dll`, `vcruntime140.dll`, `vcruntime140_1.dll` next to the exe. The page shows the layout (`flutter_windows.dll`, the exe, the three runtime DLLs, `data\app.so`, `icudtl.dat`, ...). Flutter's own listed routes: MSIX (store or own site, needs a `.pfx` for the own-site route), your own zip, or an installer such as Inno Setup or WiX.
- Our fit: a zip. The bot's Windows release is already a `.zip` (V). The UI folder goes under `bin\` in it. The updater's zip extractor refuses zip links (V `extract.go`), which is fine, a Windows Flutter output has no symlinks (S). It enforces `MaxPath: 200` (V DefaultLimits), so check the longest Flutter path (`data\flutter_assets\...`, S) against it in a build step; a long asset name would fail an update (U).
- Licence note for redistributing the VC++ DLLs: the MS redistributable terms apply (S/U, not read; the legal-note line the tripwire doc already requires before any UI release covers it, V flutter-tripwires section 7 item 4).

### 3.3 Signing: options and cost

The 0.1.6 policy is unsigned Windows binaries with a SmartScreen warning risk (V 0.1.6.md). Options for the UI exe (the whole zip is covered by the signed manifest regardless, V):

| Option | What | Cost |
|---|---|---|
| Stay unsigned | Same as didle.exe today; first-run SmartScreen warning (V 0.1.6.md says Windows may warn) | none |
| OV or EV code-signing certificate from a CA | Signs `.exe` and `.dll`; reputation builds over time (S) | UNPRICED (not sourced; vendor quotes change; get two before deciding) |
| Azure Trusted Signing (Microsoft's managed service) | Cloud signing; eligibility rules by region and organisation (S) | UNPRICED (not sourced) |
| MSIX with own `.pfx` | Flutter's own-site route (V flutter.dev building page) | cost of the certificate, UNPRICED |
| Store MSIX | Flutter docs: the store signs it, no manual certificate (V flutter.dev) | store account fee, UNPRICED |

Recommendation (S): stay unsigned for the first Windows UI build, note it in the release notes as for didle.exe, decide on a certificate only after the owner sees how many friends hit the warning. Never put a signing key or password in CI variables without the owner (the Mac sign job already uses a gated environment, V self-update doc `app-release`).

## 4. Updater integration (internal/didleupdate)

V from code and docs, applied to the two OSes:

1. Archive layout: Linux tar.gz and Windows zip; top-level entries must be in `programItems` (V `extract.go:41`). UI under `bin/<ui-dir>/` needs no code change. A top-level `ui/` would need `programItems` and the swap journal list (V flutter-mac-bundle-options finding 3: `journal.go`) to gain a name; avoid.
2. Symlinks: not needed on Linux or Windows. `AllowLinks` stays false for those stage paths; add a test that a Flutter Linux and Windows bundle listing has no link entries (S).
3. Executable bits: tar keeps modes (S); the zip route on Windows ignores them. Confirm the extractor restores 0755 on `bin/<ui-dir>/didle_ui` and the `.so` files (U, read `extract.go` mode handling before relying on it).
4. Limits: `MaxEntries 20000, MaxFile 1 GiB, MaxTotal 4 GiB, MaxPath 200` (V). A Flutter release bundle is a few dozen files and tens of MB (S), well inside.
5. Swap: the folder swap replaces program items and keeps `data/` (V). A running UI holds files open: on Windows a loaded DLL or exe cannot be replaced while running. The existing flow applies a staged update only at the next start, after the launcher has stopped children (V self-update doc: "applied at the next start"), so the UI must be closed by the launcher's stop chain before the swap (S). Add the UI process to the Job Object on Windows (V: the job object kills the tree when the launcher goes) and to the stop chain on Linux (U).
6. Manifest: one shared `MANIFEST.json` for all platforms (V D2 in self-update doc). Adding the UI folder changes the archive contents, not the manifest schema; a darwin-style new platform entry is not needed for Linux or Windows (S).
7. Version skew: bot and UI ship in one archive, so they update together (this is why option (b) was rejected for Mac, V). The UI also checks the API version at start (compat promise, V tripwires section 7 item 8).

## 5. Runners and CI

| Role | Machine class | Use | Source |
|---|---|---|---|
| Linux worker | the 16-core lab Linux box | `flutter build linux`, analyze, test, headless run under a private virtual display via `tools/guirun.sh` | V AGENTS.private.md (GUI isolation: GUI programs only through guirun, never the owner's desktop) |
| Mac runner | the lab Mac mini | current gates | V ui/tools/README.md |
| Windows runner | the lab Windows machine (role: Windows runner) | `flutter build windows`, tests, gate runs | S: the lab has one; capacity and access not checked here (U, ask the coordinator for the access recipe; do not guess) |
| Hosted | GitHub `ubuntu-*` / `windows-latest` | release build job | S: the release workflow already builds Linux/Windows bundles hosted, V self-update doc |

- Release builds: the Linux bundle is built in a `debian:13` container (V). Add the UI build to that job. Windows: the release workflow currently cross-builds `didle.exe` with Go on Linux and takes `d2d-Windows` from the fork artifact (V). The UI cannot cross-build from Linux: Flutter requires building on the target OS (S, the docs list a Windows toolchain as a prerequisite). So the release workflow gains a `windows-latest` job (cost: new job, SDK download cache, U minutes) feeding an artifact into `didlepack`.
- Pin: `ui/.flutter-version` and `pubspec.lock` with `--enforce-lockfile` (V) apply on all OSes; the Windows and Linux jobs install the SDK from that file (card).
- Not required checks at first: same proposal as Mac (V README: separate job, `continue-on-error`, promoted after two green weeks) so a Windows outage cannot hold the merge queue.

## 6. Gates per OS (idle CPU <= 10 %, RSS <= 250 MB)

Source of the thresholds: V `ui/tools/README.md` and `gates_lib.py`. Today `measure.py` reads ps cputime deltas (30 s after a 60 s settle). Per OS (S for the commands, U for the numbers):

| Metric | Linux | Windows |
|---|---|---|
| CPU idle focused | `ps -o cputime` delta or `/proc/<pid>/stat` utime+stime over the window; one core = 100 % | `Get-Process` `TotalProcessorTime` delta divided by wall time and by 1 core (do not divide by logical processors, to match the Mac definition "of one core") |
| CPU unfocused | focus another private-display window (a plain terminal or `xmessage`-class window under the same Xvfb); with Wayland-only sessions the check differs (U) | start `notepad`, activate it, and read the same counter; window activation via a small helper or `Start-Process` plus `AppActivate` (U) |
| RSS | `/proc/<pid>/status` `VmRSS`, sum with child processes if any | `WorkingSet64` (WorkingSet includes shared pages; document that it is not the same as Mac RSS, U) or `PrivateMemorySize64` as an extra row |
| Pixel capture | `RepaintBoundary` image written by the test (the Mac gate already uses `SHOT_OUT`, V README), so no OS screenshot is needed | same |

Two traps: (1) a software GL fallback (llvmpipe on a virtual display) burns CPU that a real GPU does not, so a Xvfb run can fail the idle gate for the wrong reason (U, measure first; if so, the gate states "under virtual display, software GL" and the real-GPU number comes from a physical machine); (2) the idle gate on Mac relies on the app pausing frames when unfocused; confirm the Flutter embedder on GTK and Win32 does the same (U).

Gates stay HARD only for OSes where a measured baseline exists; the new OS rows start INFO like the pixel rows (V README pattern), then go HARD after a baseline (card).

## 7. Pixel-tolerance harness per OS

- V: the owner rule is "same layout, fonts, colours; anti-aliasing differences allowed" and the tolerance is not set (V week-one plan line 81, gates.conf). The brief records an owner note that fonts differ about 3 % across platforms (U as a number, I have no measurement; it is the owner's observation).
- Rule: a baseline per OS, never one cross-OS golden. The gate compares a window capture against its OWN OS reference (V week-one plan: "same OS, real Impeller window against its own"). Existing `test/goldens/*` are produced by `flutter test` with the test font and can run on every OS only if the test fonts are bundled; confirm they do not depend on the host fonts (V tripwires T2 says text edges change with scale; U for fonts).
- Fonts: the app ships its own open-licence fonts or the system's (V standalone-native-ui-plan: any font file can be embedded; the game's own typeface is not ours to ship). To remove the OS font difference, bundle the font in `assets/` and never use the system font stack (S). Then the remaining difference is rasteriser (FreeType on Linux, DirectWrite-style on Windows, CoreText on Mac) at edges, which is what the 3 % is (S).
- Proposal for tolerance fields (needs the owner's decision, V gates.conf): per OS `pixel_tol_level` and `pixel_max_pct` keys (`pixel_tol_level.linux=` ...) and the same `bless` rule (humans only, refuses in CI, V README).
- Scale: capture at 1x and 2x on every OS; Windows and Linux fractional scales (125 %, 150 %) are the common ones (S, V tripwires T2 names 1.5x).
- Do not hand-pick the first baseline from a virtual display and then compare it with a real one (V tripwires T2: the spike pictures came from a headless Linux display).

## 8. Risks

| # | Risk | Tag | Mitigation |
|---|---|---|---|
| R1 | Windows bot itself untested in play | V (0.1.6 notes) | UI Windows release waits for a bot-on-Windows drill; UI build and fixture tests do not |
| R2 | Linux GL driver spread (Mesa versions, virtual machines, Wayland vs X11, no GPU) | S | test two clean distros (V week-one T5), keep the browser dashboard fallback |
| R3 | GTK 3 runtime missing or only GTK 4 on a minimal distro | S | gate and launcher message name `libgtk-3-0`; UI is optional |
| R4 | Linux fractional scale and Wayland fonts differ | S | per-OS baselines, bundled font |
| R5 | Windows SmartScreen warns on an unsigned UI exe | V (same for didle.exe) | stay unsigned first, decide a certificate later (UNPRICED) |
| R6 | A running UI blocks the Windows swap | S | stop chain and Job Object cover the UI |
| R7 | Windows path length (`MaxPath` 200) breaks extract of the Flutter assets | U | build step measures the longest path; shorten asset names or raise the limit with review |
| R8 | CI cost: a Windows hosted job per release plus the SDK cache | U | build only on the release workflow and on UI paths |
| R9 | Idle CPU on a software-GL virtual display fails the HARD gate falsely | U | label scenario "software GL", measure a real GPU once |
| R10 | Text input and IME differ per OS (tripwire T1 was written for Mac) | S | rerun T1 on each OS before shipping text fields |
| R11 | Flutter 3.50 desktop specifics on Windows (no multi-window, DPI awareness) are not read | U | read the 3.50 release notes before the first Windows card |

## 9. Staged plan (cards, no dates; S/U effort in cards of about one agent session each)

Prerequisite: the Mac window is accepted (V week-one plan: Windows is "week three").

| Stage | Card | What | Effort | Tag |
|---|---|---|---|---|
| L1 | uilinux-runner | `flutter create --platforms=linux .` in a worktree, review generated CMake and GTK files, build under a private virtual display on the Linux worker, run `flutter test` and idle gate in INFO mode | 1 | S |
| L2 | uilinux-bundle | UI folder under `bin/` in `didlepack` for linux, launcher spawn (best effort), ABI gate update for GTK, `find -type l` assertion, selftest that the update extract keeps modes | 2 | S |
| L3 | uilinux-drill | two clean distros, GL variants, Wayland and X11, fractional scale, T1 text input; report | 1 | U |
| W1 | uiwin-runner | `flutter create --platforms=windows .`, build and test on the Windows runner (after reading the 3.50 Windows setup page for version minimums and pinning them), record the toolchain in `ui/tools` | 1 | S |
| W2 | uiwin-bundle | zip layout with the three VC++ DLLs next to the exe, `didlepack` for windows, MaxPath check, launcher spawn plus Job Object membership, stop-before-swap test | 2 | S |
| W3 | uiwin-gates | PowerShell measure for CPU and WorkingSet, focus helper, INFO rows, baseline then HARD | 1 | U |
| X1 | ui-pixel-per-os | per-OS baselines and tolerance keys, bundled font, owner sets numbers | 1 | U |
| X2 | ui-release-jobs | `windows-latest` and Linux UI build jobs in the release workflow, feeding `didlepack`, `continue-on-error` until two green weeks | 1 | U |
| X3 | ui-win-sign-decision | owner decision on certificate vs unsigned with quotes (UNPRICED today) | 0.5 | U |

Order: L1, L2, X2 (Linux half), L3, then W1, W2, W3, X1, X3. Any stage may stop and leave the browser dashboard as the UI for that OS (V decision: the revert path is deleting `ui/`).

## 10. Open questions for the coordinator and owner

1. Windows machine access recipe and capacity (role only; not read here).
2. Is a viewer-only Windows or Linux client (bot elsewhere, UI here) wanted? It needs a non-loopback authenticated transport, a separate design.
3. Pixel tolerance numbers per OS and whether the bundled font replaces the system font (owner).
4. Windows certificate decision (UNPRICED).
5. Does `tools/guirun.sh` give a GL context usable by Flutter on the Linux worker (U, never run here)?
6. Which Flutter engine renderer is the 3.50 default on Linux and Windows (U; changes the shader risk).
