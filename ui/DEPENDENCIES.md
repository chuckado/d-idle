# ui/DEPENDENCIES.md: what `didle-ui` is built from and under which licences

> status: draft for the owner, 2026-12-12 (card uideps). NOT LEGAL ADVICE: an inventory written by an AI agent. Tags: V = read or run this session (source named), S = secondary, U = unverified. Nothing here decides a legal question; section 4 lists what is open. Feeds THIRD_PARTY.md and the proposed Flutter ADR (items 3 and 8).

## 1. How this was read

- Package list: `ui/pubspec.lock` (V, read). It has 27 entries (before card h264prod-app; section 2c adds the media_kit family): 24 hosted on pub.dev (23 transitive, 1 direct dev: `flutter_lints`), plus 3 from the Flutter SDK (`flutter`, `flutter_test`, `sky_engine`). The only direct runtime dependency is `flutter`; `ui/pubspec.yaml` lists no other package (V).
- Licence text: for the 24 hosted packages I read each `LICENSE` file in a local pub cache holding exactly the locked versions (V: directory names match the lock; the archive hash was not re-checked, U). Flutter SDK 3.50.3 and the Dart SDK 3.14.3 `LICENSE` heads were read on the lab Mac mini under `~/maclab/flutterspike/flutter` (V). The shipped bundle's own notice file was decompressed and its component list read (V, section 3).
- Native code and network: grep of each package's `lib/` and `pubspec.yaml` for `dart:ffi`, `package:ffi`, `plugin:`/`pluginClass`, and `HttpClient`, `WebSocket`, `Socket.connect`, `HttpServer`; no package has `android/ios/macos/linux/windows` plugin directories (V). The app itself registers no plugins: `ui/macos/Flutter/GeneratedPluginRegistrant.swift` on the Mac has an empty `RegisterGeneratedPlugins` (V).

## 2. Hosted packages (24)

Role: "runtime (flutter dep)" = a dependency of the `flutter` package itself (V: `packages/flutter/pubspec.yaml` on the Mac lists characters, collection, listen, material_color_utilities, meta, vector_math, sky_engine); "dev/test" = reached only through `flutter_test` or `flutter_lints`. Whether dev/test code is linked into the release binary is U (tree-shaking), but all of them are named in the release bundle's notice file (V, section 3), so treat all as shipped for notice purposes.

| Package | Version | Source | Role | Licence (text read, V) | Native code / network |
|---|---|---|---|---|---|
| async | 2.13.1 | pub.dev (hosted) | dev/test | BSD-3-Clause (Copyright 2015 the Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| boolean_selector | 2.1.2 | pub.dev (hosted) | dev/test | BSD-3-Clause (2016, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| characters | 1.4.1 | pub.dev (hosted) | runtime (flutter dep) | BSD-3-Clause (2019, Dart project authors); its third_party/ dir carries Unicode License V3 data files and one CC BY-SA 3.0 text for hangul.txt (see notes) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| clock | 1.1.3 | pub.dev (hosted) | dev/test | Apache-2.0 (full text, no per-file copyright line) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| collection | 1.19.1 | pub.dev (hosted) | runtime (flutter dep) | BSD-3-Clause (2015, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| fake_async | 1.3.3 | pub.dev (hosted) | dev/test | Apache-2.0 (full text, boilerplate year/owner left blank) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| flutter_lints | 6.0.0 | pub.dev (hosted) | dev (direct) | BSD-3-Clause (2013 The Flutter Authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| leak_tracker | 11.0.2 | pub.dev (hosted) | dev/test (via flutter_test) | BSD-3-Clause (2022, Dart project authors) | no native code (V). Uses dart:io for file output in a baseliner (V); no network (V) |
| leak_tracker_flutter_testing | 3.0.10 | pub.dev (hosted) | dev/test | BSD-3-Clause (2022, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| leak_tracker_testing | 3.0.2 | pub.dev (hosted) | dev/test | BSD-3-Clause (2022, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| lints | 6.1.0 | pub.dev (hosted) | dev/test | BSD-3-Clause (2021, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| listen | 1.0.1 | pub.dev (hosted) | runtime (flutter dep) | BSD-3-Clause (2013 The Flutter Authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| matcher | 0.12.20 | pub.dev (hosted) | dev/test | BSD-3-Clause (2014, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| material_color_utilities | 0.13.0 | pub.dev (hosted) | runtime (flutter dep) | Apache-2.0 (full text; line 190 reads Copyright 2021 Google LLC) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| meta | 1.19.0 | pub.dev (hosted) | runtime (flutter dep) | BSD-3-Clause (2016, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| path | 1.9.1 | pub.dev (hosted) | dev/test | BSD-3-Clause (2014, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| source_span | 1.10.2 | pub.dev (hosted) | dev/test | BSD-3-Clause (2014, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| stack_trace | 1.12.2 | pub.dev (hosted) | dev/test | BSD-3-Clause (2014, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| stream_channel | 2.1.4 | pub.dev (hosted) | dev/test | BSD-3-Clause (2015, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| string_scanner | 1.4.1 | pub.dev (hosted) | dev/test | BSD-3-Clause (2014, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| term_glyph | 1.2.2 | pub.dev (hosted) | dev/test | BSD-3-Clause (2017, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| test_api | 0.7.14 | pub.dev (hosted) | dev/test (via flutter_test) | BSD-3-Clause (2018, Dart project authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| vector_math | 2.4.4 | pub.dev (hosted) | runtime (flutter dep) | BSD-3-Clause (2013 The Flutter Authors) | no native code, no network code (V: grep of lib/ and pubspec for dart:ffi, plugin:, HttpClient, WebSocket, Socket) |
| vm_service | 15.4.0 | pub.dev (hosted) | dev/test (via flutter_test) | BSD-3-Clause (2015, Dart project authors) | no native code (V: no ffi import; the word appears only in doc comments). Network: lib/vm_service_io.dart opens a WebSocket to a VM service URL, a debug/test tool, not used by ui/lib (V: grep) |

Plus the three SDK entries: `flutter` and `flutter_test` (Flutter SDK 3.50.3, BSD-style, section 3) and `sky_engine` (from the engine, BSD-style, U on the exact clause count; its LICENSE is the Flutter engine one).

Notes on the table:
- BSD-3-Clause means the file has the three conditions including "Neither the name ... may be used to endorse" (V: the phrase is present in every one of these files). I did not diff against the SPDX text, so the SPDX id is S. Package LICENSE files carry no `SPDX-License-Identifier` line.
- `clock` and `fake_async` ship the stock Apache-2.0 text with the appendix placeholder `Copyright [yyyy] [name of copyright owner]` unfilled (V). `material_color_utilities` line 190 reads `Copyright 2021 Google LLC` (V, grep). Owner of `clock` and `fake_async` is not stated in the file (U).
- `characters` carries extra data files under `third_party/`: Unicode Consortium files with `UNICODE_LICENSE.txt` (Unicode License V3, V first lines read) and `Wikipedia/hangul.txt` with a CC BY-SA 3.0 licence text (V). A ShareAlike licence on a data file is flagged in section 5 It is treated as NON-SHIPPED test data (owner decision 2026-12-14). V 2026-12-14, release app `d.idle-ui.app` (ad hoc signed, built on the lab Mac mini 2026-12-13 21:06, FontManifest lists IBM Plex Sans): `find <app> -iname '*hangul*'` finds no file; `flutter_assets/` holds only `assets/`, `shaders/`, `packages/media_kit/...`, `AssetManifest.bin`, `FontManifest.json`, `NOTICES.Z`; gunzip of `NOTICES.Z` (1.42 MB) has 0 hits for `hangul`, none for `Wikipedia`, and its only Creative Commons text is the CC0 legalcode URL (no CC BY-SA text). A byte grep of the bundle finds `hangul` only inside binaries as identifiers (`HangulMode` key name in the app binary; the same word in `icudtl.dat`, FlutterMacOS, Harfbuzz and Xml2 as script names), not as the file or its licence.
- Copyleft flags: none of the 24 is GPL, LGPL, MPL or AGPL (V). One CC BY-SA 3.0 data file inside `characters` (above). No package with an unreadable licence (0 "unread").

## 2b. Debug-only addition (card uimarionette, 2026-12-13)

| Package | Version | Source | Role | Licence | Native code / network |
|---|---|---|---|---|---|
| marionette_flutter | 1.0.0 | pub.dev (leancode.co) | dev dependency, imported only by `lib/main_marionette.dart` | Apache-2.0 (V: LICENSE of the upstream repo, pub.dev page) | no plugin dirs; adds VM-service extensions in debug builds (V: trial doc) |
| web | 1.1.2 | pub.dev (transitive of marionette_flutter) | dev | BSD-3-Clause (S: Dart project package, text not read here) | none (S) |

The release bundle does not contain it (V: release build on the lab Mac, no `marionette_flutter` or `MarionetteBinding` string in the app binary or App.framework). The MCP server `marionette_mcp` 1.0.0 (Apache-2.0) is a tool on the Mac, not a dependency of the app. Details: docs/research/marionette-trial-2026-12-13.md.

## 2c. H.264 live video addition (card h264prod-app, 2026-12-13)

`ui/pubspec.yaml` now pins three direct dependencies, `media_kit` 1.2.6, `media_kit_video` 1.3.1 and `media_kit_libs_macos_video` 1.1.4 (exact versions, no caret), which add 31 hosted packages and `flutter_web_plugins` (Flutter SDK) to `ui/pubspec.lock` (V: `git diff` of the lock; 27 entries before, 59 after). Licence column: the `LICENSE` file of each package read in the pub cache on the lab Mac (V); the SPDX id is S (not diffed). Only `lib/state/media_kit_backend.dart` and `lib/main.dart` import media_kit; the MJPEG path does not need it.

| Package | Version | Source | Role | Licence (text read, V) | Native code |
|---|---|---|---|---|---|
| archive | 4.7.1 | pub.dev | transitive of image | MIT (Copyright (c) 2013-2021 Brendan Duncan.) | dart:ffi |
| args | 2.7.0 | pub.dev | dev-time CLI of other packages, transitive | BSD-3-Clause (S: three-condition text, not diffed against SPDX) (Copyright 2013, the Dart project authors.) | none |
| crypto | 3.0.8 | pub.dev | transitive of http/uuid | BSD-3-Clause (S: three-condition text, not diffed against SPDX) (Copyright 2015, the Dart project authors.) | none |
| dbus | 0.8.1 | pub.dev | Linux-only, via wakelock_plus (not used on macOS) | MPL-2.0 () | dart:ffi |
| ffi | 2.2.0 | pub.dev | transitive of media_kit | BSD-3-Clause (S: three-condition text, not diffed against SPDX) (Copyright 2019, the Dart project authors.) | dart:ffi |
| ffi_leak_tracker | 0.1.2 | pub.dev | transitive of media_kit | BSD-3-Clause (Copyright (c) 2026, Halil Durmus) | dart:ffi |
| fixnum | 1.1.1 | pub.dev | transitive | BSD-3-Clause (S: three-condition text, not diffed against SPDX) (Copyright 2014, the Dart project authors.) | none |
| http | 1.7.0 | pub.dev | transitive of media_kit_video/package_info_plus | BSD-3-Clause (S: three-condition text, not diffed against SPDX) (Copyright 2014, the Dart project authors.) | none |
| http_parser | 4.1.3 | pub.dev | transitive of http | BSD-3-Clause (S: three-condition text, not diffed against SPDX) (Copyright 2014, the Dart project authors.) | none |
| image | 4.13.1 | pub.dev | transitive of media_kit | MIT (Copyright (c) 2013-2022 Brendan Duncan.) | none |
| media_kit | 1.2.6 | pub.dev | DIRECT: player (libmpv binding) | MIT (Copyright (c) 2021 & onwards Hitesh Kumar Saini) | dart:ffi |
| media_kit_libs_macos_video | 1.1.4 | pub.dev | DIRECT: ships libmpv and FFmpeg frameworks (macOS) | MIT (Copyright (c) 2021 & onwards Hitesh Kumar Saini) | native macOS code (CocoaPods plugin); vendored in `ui/third_party/volume_controller` with a Linux-only no-throw patch (card uialsa) |
| media_kit_video | 1.3.1 | pub.dev | DIRECT: Video widget, texture | MIT (Copyright (c) 2021 & onwards Hitesh Kumar Saini) | native macOS code (CocoaPods plugin) |
| package_info_plus | 10.2.2 | pub.dev | transitive of media_kit_video | BSD-3-Clause (S: three-condition text, not diffed against SPDX) (Copyright 2017 The Chromium Authors. All rights reserved.) | native macOS code (CocoaPods plugin) |
| package_info_plus_platform_interface | 4.1.0 | pub.dev | transitive | BSD-3-Clause (S: three-condition text, not diffed against SPDX) (Copyright 2017 The Chromium Authors. All rights reserved.) | none |
| petitparser | 7.3.0 | pub.dev | transitive of xml | MIT (Copyright (c) 2006-2026 Lukas Renggli.) | none |
| plugin_platform_interface | 2.1.8 | pub.dev | transitive | BSD-3-Clause (S: three-condition text, not diffed against SPDX) (Copyright 2013 The Flutter Authors. All rights reserved.) | none |
| posix | 6.5.4 | pub.dev | transitive of media_kit | MIT (Copyright (c) 2020 Brett Sutton) | dart:ffi |
| safe_local_storage | 2.0.7 | pub.dev | transitive of media_kit | MIT (Copyright (c) 2022 Hitesh Kumar Saini) | none |
| screen_brightness_android | 2.1.7 | pub.dev | Android only, via media_kit_video (not shipped on macOS) | MIT (Copyright (c) 2021 Jack Liu) | none |
| screen_brightness_platform_interface | 2.1.2 | pub.dev | via media_kit_video | MIT (Copyright (c) 2021 Jack Liu) | none |
| synchronized | 3.6.1+3 | pub.dev | transitive | MIT (Copyright (c) 2016, Alexandre Roux Tekartik.) | none |
| typed_data | 1.4.0 | pub.dev | transitive | BSD-3-Clause (S: three-condition text, not diffed against SPDX) (Copyright 2015, the Dart project authors.) | none |
| universal_platform | 1.1.0 | pub.dev | transitive of media_kit | MIT (Copyright (c) 2019 gskinner.com) | none |
| uri_parser | 3.0.2 | pub.dev | transitive of media_kit | MIT (Copyright (c) 2021 & onwards Hitesh Kumar Saini) | none |
| uuid | 4.7.0 | pub.dev | transitive of media_kit | MIT (Copyright (c) 2021 Yulian Kuncheff) | none |
| volume_controller | 3.7.1 | pub.dev | transitive of media_kit_video (native macOS plugin) | MIT (Copyright (c) 2021 kurenai7968) | native macOS code (CocoaPods plugin) |
| wakelock_plus | 1.8.2 | pub.dev | transitive of media_kit_video (native macOS plugin; the app passes wakelock: false) | BSD-3-Clause (Copyright (c) 2020-2023, creativecreatorormaybenot) | native macOS code (CocoaPods plugin) |
| wakelock_plus_platform_interface | 1.7.0 | pub.dev | transitive | BSD-3-Clause (Copyright (c) 2020-2023, creativecreatorormaybenot) | none |
| win32 | 6.4.0 | pub.dev | Windows only, via wakelock_plus (not used on macOS) | BSD-3-Clause (Copyright (c) 2024, Halil Durmus) | dart:ffi |
| xml | 7.2.0 | pub.dev | transitive | MIT (Copyright (c) 2006-2026 Lukas Renggli.) | none |

Notes:
- `dbus` is MPL-2.0 (file-level copyleft). It is a Linux-only dependency of `wakelock_plus`; no macOS code path calls it, but whether any of its Dart code is compiled into the macOS binary is U (tree-shaking). We ship it unmodified, so MPL-2.0 asks only for the notice and for the source of that file to stay available (S). Flagged for the owner in section 5, item 9.
- `win32` and `screen_brightness_android` are listed by pub but belong to Windows and Android builds; the macOS app has no Windows/Android runner (V: only `ui/macos`).
- The `image`/`archive` pair (MIT) are used by media_kit for screenshots, not at runtime of the live view (S).

### Native libraries shipped inside the app bundle (V unless tagged)

`media_kit_libs_macos_video` 1.1.4 downloads the prebuilt frameworks of `media-kit/libmpv-darwin-build` release v0.6.0 ("video-default" flavour, S: its `macos/Makefile`) and CocoaPods embeds them as 20 `.framework` bundles in `didle_ui.app/Contents/Frameworks` (V: `ls` of the release build on the lab Mac, arm64 only in this build). Licence evidence is from the strings of the built binaries:

| Component | Licence | Evidence |
|---|---|---|
| libmpv (`Mpv.framework`, 3.5 MB) | LGPL-2.1-or-later, GPL parts off | configuration string contains `-Dgpl=false -Dcplayer=false -Dlibmpv=true` (V) |
| FFmpeg (`Avcodec`, `Avformat`, `Avutil`, `Avfilter`, `Swscale`, `Swresample`) | LGPL-3.0-or-later | `libavcodec license: LGPL version 3 or later`; configure line has `--enable-version3`, no `--enable-gpl` (0 hits), no `--enable-nonfree`, no libx264 (V). The H.264 decoder is FFmpeg's own (`--enable-decoder=h264`); on macOS decoding goes to VideoToolbox (`--enable-hwaccel=h264_videotoolbox`) |
| dav1d (`Dav1d`) | BSD-2-Clause | S: upstream licence, not read here |
| mbedTLS (`Mbedtls`, `Mbedcrypto`, `Mbedx509`) | Apache-2.0 (dual-licensed with GPL-2.0-or-later: we take Apache-2.0) | S |
| libass (`Ass`) | ISC | S |
| FreeType (`Freetype`) | FreeType Licence (dual with GPL-2.0: we take FTL) | S |
| HarfBuzz (`Harfbuzz`, 6.6 MB) | MIT ("Old MIT") | S |
| FriBidi (`Fribidi`) | LGPL-2.1-or-later | string "the terms of the GNU Lesser General Public License" in the binary (V) |
| uchardet (`Uchardet`) | MPL-1.1 / GPL-2.0 / LGPL-2.1 tri-licence: we take MPL-1.1 | S |
| libxml2 (`Xml2`) | MIT | S |
| libpng (`Png16`) | libpng licence | S |

LGPL obligations (S, not legal advice): the libraries are dynamic frameworks in the bundle, so a user can replace them; the licence texts must ship (the app's licence view and the bundle notice), and the corresponding source of the exact binaries is available from the build project above (release v0.6.0). Nothing here is GPL, so the GPL-vs-LGPL trap of the prototype brief does not apply to this build. Which notice text ships and how the source offer is worded are for the owner and for the packaging card.

Bundle size (V, `du -sk` of the release `.app` on the lab Mac): see docs/research/h264-app-2026-12-13.md.

## 3. Flutter, Dart and the engine

| Component | Version | Source | Licence | Native code / network |
|---|---|---|---|---|
| Flutter SDK (framework, `packages/flutter`) | 3.50.3 (V: `flutter --version`; `ui/.flutter-version`) | github.com/flutter/flutter | BSD-style, "Copyright 2014 The Flutter Authors", 3 conditions incl. the endorsement clause (V: head of `LICENSE` read; the "Neither the name" phrase counted once) | Dart code only; the app has no plugin |
| Flutter engine | revision 95122026668d (engine.version, V) | github.com/flutter/engine (`sky/packages/sky_engine/LICENSE` per the SDK's `LICENSE.artifacts.md`, V) | BSD-style; its own LICENSE text not read (U) | C++ engine linked in as `FlutterMacOS.framework` (V: in the built `didle_ui.app/Contents/Frameworks`). The engine itself carries no network use for the app's purposes in my reading (U); the app's own HTTP calls to the local bot API use `dart:io` `HttpClient` (V: `ui/lib/panels/settings.dart`, `ui/lib/state/video_model.dart`) |
| Dart SDK | 3.14.3 (V: `bin/cache/dart-sdk/version`) | dart.dev | BSD-style, "Copyright 2012, the Dart project authors" (V: head of `dart-sdk/LICENSE`; endorsement phrase counted once) | Dart VM/AOT runtime is compiled into the app as native code (U on the exact layout) |
| Bundled third-party code in the engine | see below | | mixed | native, compiled in |

The release build `didle_ui.app` (19 MB, built on the lab Mac mini, V) ships `flutter_assets/NOTICES.Z`, a gzip file of 1.36 MB that Flutter generates (V: decompressed on the Mac). It names 97 components (V, list): abseil-cpp, angle, boringssl, brotli, dart, dawn, double-conversion, expat, flatbuffers, freetype2, harfbuzz, icu, libjpeg-turbo, libjxl, libpng, libwebp, libtess2, re2, skia, sqlite, zlib, vulkan and shader tools, the Dart packages of section 2 and more. Licence families counted in its blocks (V, regex count, approximate): Apache-2.0 about 349 blocks, MIT about 225, BSD about 119, Unicode 2, one CC0 declaration for the Ahem test font (public domain). A search for "GNU General Public"/"GPL" hits only the LLVM Apache-2.0 runtime-library exception text that mentions GPLv2 compatibility (blocks `libcxx`, `libcxxabi`, `llvm_libc`, `fuchsia_sdk`; V); no GPL, LGPL or MPL licence text is present (V). Whether each component's terms (e.g. freetype2's choice of FTL or GPLv2, U) were read in full: no. The app must show this notice file (obligation, U on the exact UI).

Not network: the app talks only to the bot's loopback API (V, ADR draft item 2). The Flutter tool downloads the SDK and `pub get` fetches from pub.dev at build time, not at runtime (V: `ui/tools/mac.sh`).

## 4. Fonts, icons, assets (V where noted)

- Bundled font (card uifixes, 2026-12-13): IBM Plex Sans Regular (400), SemiBold (600) and Bold (700) as `ui/assets/fonts/IBMPlexSans-*.ttf`, family `IBMPlexSans` in `ui/pubspec.yaml`. Licence: SIL Open Font License 1.1, Copyright 2017 IBM Corp., Reserved Font Name "Plex" (V: the licence text shipped in the release zip is copied to `ui/assets/fonts/OFL-IBMPlexSans.txt`). Source: the IBM/plex GitHub release tagged plex-sans 1.1.0 (IBM/plex repository), `fonts/complete/ttf/` (unmodified files; the OFL forbids reusing the name for a modified version). Digits are tabular by default in this face (V: all ten advance widths are 600 units in the Regular hmtx table). No woff, no display face yet. The next bullet is the state before this font and is out of date.
- (Historical, before uifixes; no longer true: IBM Plex Sans is bundled, see the bullet above.) No bundled font: `flutter_assets/FontManifest.json` in the release build is `[]` (V), `ui/pubspec.yaml` lists only `assets/tokens.json` and `assets/shaders/glow.frag` (V), and `ui/lib` and `tokens.json` set no `fontFamily` (V: grep for family/mono/font names found nothing). Text therefore renders with the OS default font (macOS system font; not shipped, so no font licence of ours). The Material icon font and Roboto exist in the SDK cache (`material_fonts`, Roboto, `MaterialIcons_LICENSE.txt` is CC BY 4.0 per its first line, V) but are not in the app's FontManifest (V). If a later change uses `Icons.*` or a Google font, add a row here first.
- `ui/assets/shaders/glow.frag`: own code (V: repo file; provenance of the GLSL beyond that U). The release bundle also contains `ink_sparkle.frag` and `stretch_effect.frag` (V, listed in flutter_assets), both from the Flutter SDK (BSD, U on the file header).
- App icon: `ui/macos/Runner/Assets.xcassets/AppIcon.appiconset/app_icon_*.png`: seven PNG sizes; origin (Flutter template default or own) U, not read.
- Bundle id is `com.didle.ui` and the copyright string `Copyright © 2026 d.idle contributors. All rights reserved.` (V: `PRODUCT_BUNDLE_IDENTIFIER` and `PRODUCT_COPYRIGHT` in `ui/macos/Runner/Configs/AppInfo.xcconfig`; V 2026-12-14: the same two values in the release app's `Info.plist`). The bundle id is DECIDED to stay (owner, 2026-12-14).

## 5. Open legal questions (U unless marked DECIDED; the owner's 2026-12-14 decisions are recorded in items 3, 4, 5 and 6)

1. U: Combined work. The app is intended to ship with the GPL-3.0-or-later bot (ADR 0010). Flutter, Dart and most packages are BSD-3-Clause or Apache-2.0, the engine's bundled parts Apache-2.0/MIT/BSD. Whether shipping them side by side in one bundle, as separate programs talking over a loopback API, is "aggregate" or a combined work, and what the GPL asks of the Dart/engine parts (none, as permissive code goes into a GPL whole; the other direction has no obligation) needs a reading by the GPL reviewer ADR 0003 still lacks. Apache-2.0 with GPL-3.0: compatible per the FSF for GPLv3 (S, from memory, not re-read).
2. U: Notices to ship. BSD and Apache-2.0 require the copyright notice and licence text in binary distributions. Is `flutter_assets/NOTICES.Z` plus an About screen enough, or do we ship a plain NOTICES file in the bundle and in the friends pack (`docs/friend-assets.md`)? Which text is the owner willing to ship?
3. DECIDED (owner, 2026-12-14): the CC BY-SA 3.0 `hangul.txt` inside `characters` (section 2) is NON-SHIPPED test data. V 2026-12-14: absent from the built macOS app (file and licence text; evidence in the section 2 notes). Remains: repeat the check on every release build (a candidate for the packaging checklist).
4. Fonts: IBM Plex Sans 400/600/700 (OFL 1.1) is bundled since card uifixes (section 4; V: `ui/pubspec.yaml`, `ui/assets/fonts/`, and the release app's `FontManifest.json`). U: the OFL against GPL distribution is part of the item 1 reading; the licence file ships as `assets/fonts/OFL-IBMPlexSans.txt` (V: in the app). A further face or the Material icon font (CC BY 4.0) needs its own row first.
5. U: Name and trademark. `didle-ui` / "d.idle" naming: DECIDED (owner, 2026-12-14): the names are kept; "Diablo II"/"Blizzard" are used nominatively only (docs/research/legal-note.md section 2: no logos, a "not affiliated" notice in the app). The bundle id stays `com.didle.ui`. STILL OPEN, the owner's: the trademark/mark search for `didle-ui` / "d.idle", to be done before the first non-owner tester gets a build.
6. U: Apple. Developer ID signing/notarization (ADR draft tripwire T6, untested) brings Apple terms; the bundled font is OFL and redistributed with its licence file (item 4).
7. U: App icon and shader provenance (section 4): confirm they are own work or licensed.
8. U: Engine and Dart SDK licence files were read only at their heads here (clause count, owner line); the full engine licence set is what NOTICES.Z represents; nobody has read it end to end.

9. U: H.264 video (section 2c). (a) LGPL-3.0 FFmpeg and LGPL-2.1 libmpv/FriBidi ship as frameworks: wording of the notice and source offer. (b) `dbus` is MPL-2.0 and may be linked into the macOS binary. (c) H.264 itself is a patent-pool question separate from copyright (docs/research/h264-prototype-2026-12-13.md section 6; ask counsel before a public release). (d) Notarization of the 20 nested frameworks (packaging card).

## 6. How to refresh

Run on the lab Mac mini after a lockfile or SDK change: `ui/tools/mac.sh check`, then diff `ui/pubspec.lock` against section 2 and rebuild the component list by gunzipping `flutter_assets/NOTICES.Z`. A lockfile change needs its own card (ADR draft item 3).
