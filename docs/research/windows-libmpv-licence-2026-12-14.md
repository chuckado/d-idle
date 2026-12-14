# Windows libmpv (media_kit) licence check and a pinned ffmpeg plan for Linux/Windows hosts (2026-12-14)

> status: research, docs only (card wimpv, TASK-74459). Answers cards 6 (`uiwin-licence`) and 12 (`uibundle-ffmpeg`) of [ui-all-platforms-scope-2026-12-14.md](ui-all-platforms-scope-2026-12-14.md). Classic 1.14d bot. Tags: VERIFIED (how) or UNVERIFIED. Licence readings are "proposed reading, needs the owner's legal read"; nothing here is a settled legal conclusion. H.264 patent licensing is separate from copyright and is not covered (see `docs/research/legal-note.md`).

## 1. Result in five lines

1. The libmpv that `media_kit_libs_windows_video` 1.0.11 (the version on pub.dev) downloads is an **LGPL-flavoured** build: mpv configured with `-Dgpl=false`, FFmpeg configured with `--disable-gpl --disable-nonfree --enable-version3` (LGPL-3.0-or-later), no libx264. VERIFIED (downloaded the pinned archive, ran `strings` on `libmpv-2.dll`, section 3).
2. The scope doc's pin (`mpv-dev-x86_64-20241021-git-0f78584.7z`) is the **unreleased main branch** (package version 1.0.12), not what pub.dev ships. pub.dev's 1.0.11 pins `mpv-dev-x86_64-20230924-git-652a1dd.7z`. The 2024 build is LGPL-flavoured as well (section 3). VERIFIED (fetched the package tarball and `main`).
3. The MD5 pins match the downloaded files; SHA-256 values are recorded below (we computed them; upstream publishes none).
4. LGPL means: ship licence texts, ship or offer the corresponding source of the exact DLL, keep the DLL replaceable (a separate file next to the exe, which it is). Neither obligation is fully met by what upstream publishes today (no licence files in the archives, no source manifest found). Proposed: mirror the archive and record the build source in `SOURCE.txt`, section 5.
5. A pinned LGPL ffmpeg for the bot on Linux and Windows exists as a ready download (BtbN auto-builds, `lgpl` variant: `--disable-libx264`, with libopenh264, NVENC, AMF, QSV). The bot cannot use it today: `internal/watch/h264/detect.go` knows only VideoToolbox, VAAPI and libx264. Section 6.

## 2. What the package does at build time

Package `media_kit_libs_windows_video`, MIT, latest on pub.dev **1.0.11** (2025-03-24). VERIFIED: `https://pub.dev/api/packages/media_kit_libs_windows_video` and the archive `https://pub.dev/api/archives/media_kit_libs_windows_video-1.0.11.tar.gz`, `windows/CMakeLists.txt` read. `ui/pubspec.lock` has no Windows package yet (the lock lists `media_kit_libs_macos_video` 1.1.4 only, VERIFIED read), so the version we would pin is a choice: 1.0.11 is the only published one that is the newest; a later one needs a git dependency (UNVERIFIED that media_kit 1.2.6 accepts 1.0.12, not tested).

CMake `file(DOWNLOAD)` at configure time, then an MD5 check only (the function `download_and_verify` compares `file(MD5 ...)`; no TLS pin, no SHA-256). VERIFIED (read). Downloaded into `${CMAKE_BINARY_DIR}`, extracted with `cmake -E tar`.

| Item | 1.0.11 (pub.dev) | `main` (1.0.12, not on pub.dev) |
|---|---|---|
| libmpv URL | `https://github.com/media-kit/libmpv-win32-video-build/releases/download/2023-09-24/mpv-dev-x86_64-20230924-git-652a1dd.7z` | `https://github.com/media-kit/libmpv-win32-video-cmake/releases/download/20241021/mpv-dev-x86_64-20241021-git-0f78584.7z` (arm64 sibling `mpv-dev-aarch64-...`, MD5 `5b507a35db13eee6cb7eb21e8be7c83d`) |
| MD5 in CMake | `a832ef24b3a6ff97cd2560b5b9d04cd8` | `6ecf18e85b093c3f7edb16f3ee6603f3` |
| MD5 I computed | `a832ef24b3a6ff97cd2560b5b9d04cd8` (match) | `6ecf18e85b093c3f7edb16f3ee6603f3` (match) |
| SHA-256 I computed | `dce982222d7a23e4a1c6f0fb6cc39f6e899a6714624b95ea49cff6558ee97572` | `e23701df0adc1fe57c8ede3ff313513b0b80519870058c2d35ff02754284a007` |
| size | 8 785 710 bytes | 11 601 537 bytes |
| ANGLE URL | `https://github.com/alexmercerind/flutter-windows-ANGLE-OpenGL-ES/releases/download/v1.0.1/ANGLE.7z` | same |
| ANGLE MD5 / SHA-256 / size | `e866f13e8d552348058afaafe869b1ed` (match) / `cc5911bb15d596fd5a2b362613ad35b7093b427117269a7359054a65746a5f9a` / 5 035 414 | same |

All hashes: VERIFIED (curl download on 2026-12-14, `md5sum`, `sha256sum`). Archive format 7z, so the build host needs a `tar` that reads 7z (Windows `tar.exe` is libarchive and does; UNVERIFIED on the runner image).

DLLs the plugin copies next to the exe (1.0.11, from the CMake `media_kit_libs_windows_video_bundled_libraries` list, VERIFIED read): `libmpv-2.dll`, `d3dcompiler_47.dll`, `libEGL.dll`, `libGLESv2.dll`, `vk_swiftshader.dll`, `vulkan-1.dll`, `zlib.dll`. Release 1.0.11's changelog: "do not bundle MSVCP/UCRT DLLs" (VERIFIED), so the Visual C++ runtime DLLs are ours to ship, as the scope doc says. 1.0.10 still bundled about 60 MSVC/UCRT files (VERIFIED, diff of the two CMake files). ANGLE.7z also contains `libc++.dll`, which 1.0.11 does not copy.

Both upstream GitHub repos that host the archives (`media-kit/libmpv-win32-video-build`, `media-kit/libmpv-win32-video-cmake`) and the ANGLE repo report no licence file in the GitHub API (`license: null`, VERIFIED), and the archives contain no licence or source-offer text (VERIFIED: file lists, section 3). The newest release of the cmake repo is tag `20261123` (VERIFIED, API listing), i.e. upstream still builds; the package on pub.dev has not followed since 2025-03.

## 3. What is inside (licence flavour)

Method: extracted both 7z files on a Linux box (`7z x`), ran `strings -n 8` on `libmpv-2.dll` and read the embedded configure lines and licence strings. Nothing was executed. VERIFIED unless marked.

### 3.1 The 1.0.11 DLL (`mpv v0.36.0-403-g652a1dd907`, FFmpeg n6.0, built 2023-09-24)

| Part | Finding | Reading |
|---|---|---|
| mpv | embedded build line contains `-Dgpl=false -Dlibmpv=true` (no `-Dcplayer` option); `-Dprefix=/__w/libmpv-win32-video-build/...` (GitHub Actions) | mpv built without GPL parts, so LGPL-2.1-or-later (mpv's own statement; the licence text of mpv was not fetched here, S) |
| FFmpeg | configure line has `--disable-gpl --disable-nonfree --enable-version3`; strings `libavcodec license: LGPL version 3 or later` (also libavformat, libavutil, libavfilter, libswscale, libswresample) | LGPL-3.0-or-later |
| H.264 | `--enable-decoder='h264*'`, `--enable-parser=h264`, DXVA2/D3D11VA/NVDEC/QSV(libvpl) hwaccels enabled; no `libx264` and no encoders at all (`--disable-encoders`) | decode only, which is all the d.idle player needs |
| Other static libs named in the configure line | dav1d (BSD-2-Clause), libjxl, libwebp, zimg, libxml2, libsoxr, speex, mysofa, shaderc, fribidi, freetype, mbedTLS, libbs2b, libvpl; mpv features list adds libass, lcms2, uchardet, spirv-cross, libarchive | **libsoxr and fribidi are LGPL-2.1** (U: licence of each from memory, not fetched); uchardet is MPL-1.1/GPL-2.0/LGPL-2.1 tri-licensed (U); the rest permissive (U). No `libx264`, `libx265`, `libass`-GPL or `--enable-gpl` hit (VERIFIED by absence in strings) |
| Imports | `objdump -p` lists only Windows system DLLs and `api-ms-win-crt-*` (UCRT), no `libgcc`/`libstdc++`/`libwinpthread`: statically linked MinGW runtime | needs UCRT (Windows 10 has it in the OS; Windows 7/8 need the Universal CRT update, U) |
| Size | 29 764 622 bytes | |

### 3.2 The unreleased 2024 DLL (`mpv v0.39.0-179-g0f78584518`)

Configure line begins `-Dgpl=false -Ddebug=false ... -Dlibmpv=true -Dpdf-build=enabled -Dlua=disabled -Djavascript=disabled ...` and the FFmpeg line again shows `--disable-gpl --disable-nonfree --enable-version3` (VERIFIED, strings). Libraries named differ (libvpl, libsoxr, libdav1d, libfribidi, libplacebo-related options enabled in the cmake build, U which are linked). The `libavcodec license:` string was not found by my grep; treat the FFmpeg flavour as the same LGPL-3.0-or-later from the configure flags (VERIFIED) rather than from the string. 37 735 936 bytes.

### 3.3 ANGLE.7z (the OpenGL ES to Direct3D layer)

Contents (VERIFIED, `7z x`): `d3dcompiler_47.dll` (dated 2022-08-19), `libEGL.dll`, `libGLESv2.dll`, `vk_swiftshader.dll`, `vulkan-1.dll`, `zlib.dll`, `libc++.dll`, plus `include/` and `lib/`. Built by the repo owner on his machine from Google's ANGLE (the repo README says "I compiled ANGLE for Windows on my machine", VERIFIED, `README.md`); the DLL dates are 2022. No licence text, no ANGLE commit id in the archive.

Proposed reading: ANGLE itself is BSD-3-Clause (Google); `vk_swiftshader.dll` (SwiftShader) and `vulkan-1.dll` (Khronos loader) are Apache-2.0; `libc++.dll` is Apache-2.0 with LLVM exception; `zlib.dll` zlib licence. All U (from memory, not fetched). **`d3dcompiler_47.dll` is a Microsoft file**: it is a proprietary DLL that Microsoft allows redistributing under the terms of the Windows SDK/Visual Studio "redistributable code" lists; whether this copy (a 2022 build) falls under those terms, and what notice they require, is UNVERIFIED and is the one item here that is neither GPL nor LGPL. Flutter's own Windows engine ships its ANGLE copy as `libEGL.dll`/`libGLESv2.dll`/`d3dcompiler_47.dll` too (U), so a collision of names between Flutter's runner folder and the media_kit copy is possible; check the build output for which file wins (U).

## 4. Can d.idle redistribute it? (proposed reading, needs the owner's legal read)

Project licence: GPL-3.0-or-later (`LICENSE` head read, VERIFIED). The ffmpeg-packaging doc already takes the position that a separate program started over a pipe is an aggregate, not a combined work (`docs/ffmpeg-packaging.md`, tagged U there).

- **Direction of compatibility.** LGPL-3.0-or-later and LGPL-2.1-or-later libraries may be used inside a GPL-3.0 whole (LGPL-2.1-or-later can be taken as GPL; LGPL-3.0 is GPL-3.0-compatible). So shipping these DLLs beside a GPL-3.0 bot does not raise a licence-compatibility problem on its face (S, standard reading, not re-fetched). The Flutter app (`didle-ui.exe`, BSD/Apache/MIT parts) dynamically loads `libmpv-2.dll` through `dart:ffi`; with an LGPL library that is the intended use.
- **What LGPL asks of the distributor** (S, from the licence structure, not re-read): include the licence text and a notice; give the corresponding source of the library (as built) or a written offer; allow the user to replace the library with a modified one (a DLL beside the exe satisfies the relinking point; the file must not be fused into the exe). LGPL-3.0 adds installation-information language that applies to "User Products" (consumer devices) and does not bite on a PC download (U, owner's read).
- **Which source?** For `libmpv-2.dll` that is mpv, FFmpeg n6.0 and all statically linked libraries at the versions used in the CI build. Upstream publishes the build recipe repo (a fork of the `mpv-winbuild-cmake` project; the recipe is the `src_packages` folder in the build path seen in the DLL strings, VERIFIED) but I found no per-release source manifest (U, not searched beyond the release pages). Realistic offer: mirror the exact 7z next to the release, plus tarballs of mpv and FFmpeg at the tags named by the DLL (`mpv v0.36.0-403-g652a1dd907`, `FFmpeg n6.0`) and a link to the build recipe repo at the release commit. Statically linked third-party libs (libsoxr, fribidi, ...) are in the same offer.
- **If it were GPL** (it is not, per section 3): the whole `didle-ui` bundle part would be a GPL combination; fine for GPL-3.0-or-later code but would require the source offer for the app too. Not needed here. The risk to watch is a later upstream release flipping to `-Dgpl=true` or `--enable-gpl`; the SHA-256 pin prevents it silently changing, so keep the pin, and re-run the configure-line check at every pin change (a 10-line script, section 7 card A).
- **Files to ship** (`SOURCE.txt` and `licenses/`): the LGPL texts (2.1 and 3), a one-line row per component, the offer text, the exact URL and SHA-256 of the archive used. `didlepack` already writes `SOURCE.txt` and requires `licenses/FFmpeg-LICENSE.txt` for ffmpeg (VERIFIED, `docs/ffmpeg-packaging.md`, `cmd/didlepack`); extending it to a second named archive is a small change (U, not read).
- **MD5-only pin.** MD5 collision resistance is broken; an attacker who can serve the GitHub release asset could craft a colliding file only with prior control of the original (a second-preimage-type attack on MD5 is not practical, S). Practical risk is low, but our CI should check SHA-256 of the extracted DLLs after the build step (scope doc card 8) and should fail on a mismatch. Mirroring the archives in our own release assets would also remove the build-time dependence on two third-party GitHub repos (one of which, ANGLE, last pushed in 2024-09, VERIFIED).
- **Patents** (H.264 decode inside the DLL, hardware decode paths): not a copyright question; ask counsel before a public release, as the existing notes say.

## 5. Proposed handling for the Windows bundle

1. Pin by SHA-256 in a file `release/windows/ui-natives.manifest` (same style as `release/macos/ffmpeg.manifest`): the two archive URLs, the MD5 from CMake, our SHA-256 from section 2, and the expected strings `-Dgpl=false`, `--disable-gpl`, `--disable-nonfree`.
2. Mirror both archives in our release assets (or at least keep the SHA-256 and verify); then point CMake at the mirror by pre-seeding `build/libmpv/` (the CMake function skips the download when the archive already exists with the right MD5, VERIFIED in `download_and_verify`).
3. In CI after `flutter build windows`, run a check script: `strings` the shipped `libmpv-2.dll`, assert the three flags, assert no `--enable-gpl`, `libx264`, `libx265`; fail the job otherwise.
4. Bundle `licenses/` entries: mpv (LGPL-2.1+), FFmpeg (LGPL-3.0+), ANGLE (BSD-3), SwiftShader, Vulkan loader, libc++ and the `d3dcompiler_47.dll` redistribution note; plus the source offer text in `SOURCE.txt`.
5. Visual C++ runtime: ship the three redistributable DLLs next to the exe (the plugin no longer bundles them, VERIFIED changelog); their redistribution terms are Microsoft's (U, owner's read).
6. Choice of version: 1.0.11 with the 2023 build (mpv 0.36) is the only no-surprises pin. If the owner prefers mpv 0.39, that needs a git dependency on `media-kit` main; weigh against reproducibility.

## 6. Pinned LGPL ffmpeg for the bot on Linux and Windows

The bot starts ffmpeg as a separate process (`bin/ffmpeg[.exe]`, discovery in `docs/ffmpeg-packaging.md`, VERIFIED), so the obligations come from that binary only. Mac pattern for reference: `release/macos/ffmpeg.manifest` (key=value: `url`, `sha256`, `license=lgpl`, `arch`, `version`; configure line must not contain `--enable-gpl` or `--enable-nonfree`; VERIFIED read) and `data/ffmpeg/manifest.json` (per-platform `url`, `sha256`, `sourceUrl`, `licence`, `encoders`; the `linux-amd64` and `windows-amd64` entries are empty and pending; VERIFIED read). Both files must keep the rule "LGPL only".

### 6.1 Candidate: BtbN FFmpeg-Builds, `lgpl` variant

Repo `BtbN/FFmpeg-Builds`, MIT (VERIFIED, GitHub API and `LICENSE`); README: static builds for `win64` and `linux64`, Windows 10 22H2 minimum, Linux "RHEL/CentOS 8 (glibc 2.28, linux 4.18) and anything more recent"; variant `lgpl` is "lacking libraries that are GPL-only, most prominently libx264 and libx265" (VERIFIED, README fetched). Builds are daily; "the last build of each month is kept for two years", so pin a dated `autobuild-YYYY-MM-DD-HH-MM` tag or a release-branch file (`ffmpeg-n8.1.4-24-ge1b5b997de-win64-lgpl-8.1.zip`), never the floating `latest` URL.

I downloaded the `latest` `master` builds on 2026-12-14 and read them with `strings` (no binary was run):

| File | SHA-256 (of the file I fetched) | Size | Findings |
|---|---|---|---|
| `ffmpeg-master-latest-win64-lgpl.zip` | `aee213fd787b780b96eeb52695e9d92ac57058978131e0bcb555a50504ae6f9e` | 179 749 440 | `LICENSE.txt` is LGPL-3.0; configure has `--enable-version3`, `--disable-libx264 --disable-libx265 --disable-libxvid`, `--enable-libopenh264`, `--enable-amf`, `--enable-ffnvcodec`, `--enable-libvpl`; strings `libavcodec license: LGPL version 3 or later`; version `N-129980-g60a52807d7-20261214`; strings contain `h264_mf`, `h264_nvenc`, `h264_qsv`, `h264_amf` |
| `ffmpeg-master-latest-linux64-lgpl.tar.xz` | `d858c580ce11e53ab98541fab9d0f0f4f1193e3edb76e9d89e4c650eff29e194` | 59 039 272 | same flags plus `--enable-vaapi`, `--enable-libdrm`; strings contain `h264_vaapi`, `h264_nvenc`, `h264_qsv`, `h264_amf`, `libopenh264` |

All VERIFIED (strings of the configure line, no `--enable-gpl`, `--enable-nonfree`). That the encoders are registered and work at run time is UNVERIFIED: my tooling refused to execute the downloaded binary (rightly: untrusted download), so `ffmpeg -encoders` was not run. The `latest` file floats, so these hashes are only evidence for the method, not a pin. The exe is a single 170 MB zip (about 120+ MB unpacked, U) of everything-enabled, far larger than the bot needs.

Per-encoder reading (proposed, needs the owner's legal read):

| Encoder | Where | Licence note |
|---|---|---|
| `h264_nvenc`, `h264_amf`, `h264_qsv` (hardware, vendor driver) | Windows and Linux (qsv/nvenc/vaapi) | encoder code is in LGPL FFmpeg; the driver is the user's; nothing GPL |
| `h264_mf` (Media Foundation) | Windows only; not seen as an enabled flag, only a string (U whether built in) | OS component |
| `h264_vaapi` | Linux with a render node | as the Mac VideoToolbox case |
| `libopenh264` | software fallback, both | OpenH264 is BSD-2-Clause code; Cisco's patent grant covers only Cisco's own binaries, a self-built libopenh264 gets none (S, Cisco OpenH264 FAQ from memory, U) |

So the LGPL builds do have a software H.264 encoder (`libopenh264`), which the project's own packaging doc assumed did not exist (it names libx264 as the only software option and says a Windows bundle without it serves MJPEG, VERIFIED `docs/ffmpeg-packaging.md`). The cost is code: `internal/watch/h264/detect.go` picks only VideoToolbox, VAAPI (Linux, render node present) or libx264 (VERIFIED read) and `args.go` has no argument branch for `libopenh264`, NVENC, AMF or QSV. Until that Go card exists, an LGPL Linux/Windows ffmpeg without libx264 gives MJPEG only on hosts without VAAPI.

### 6.2 What a pinned plan looks like (per OS)

1. **Choose the artefact.** Prefer a release-branch BtbN build (`n8.1.x` or `n9.1`) over `master` for stability; pin the dated tag and file name, record SHA-256, version string and the upstream FFmpeg git hash. Linux x86_64 and Windows x86_64 are covered; Linux arm64 exists too (`linuxarm64`, README, VERIFIED) but without VAAPI/QSV.
2. **Shrink it (optional, separate card).** A custom `--disable-everything` LGPL build with just `rawvideo`/`mjpeg` input, `h264_*` encoders, `mpegts`/`mp4`/`fragmented` muxers would be a few MB, but needs a build recipe and a source offer for our own build; U on the size. Start with the BtbN file and compare bundle size first (the Mac app is already 45 MB with video, VERIFIED in the scope doc).
3. **Manifests.** Fill `data/ffmpeg/manifest.json` `linux-amd64`/`windows-amd64` (`url`, `sha256`, `sourceUrl`, `licence`, `encoders`), and add `release/windows/ffmpeg.manifest` and `release/linux/ffmpeg.manifest` in the Mac key=value form with `license=lgpl`. `sourceUrl` = the BtbN release page plus the FFmpeg tarball at the build's git hash that we mirror (LGPL offer).
4. **Verify in CI.** Download, `sha256sum -c`, `strings` the configure line and refuse `--enable-gpl`/`--enable-nonfree`/`libx264` (the Mac `macapp.sh` check already refuses such a file, VERIFIED comment; the Windows/Linux packers need the same, U whether `didlepack --ffmpeg` runs it: `cmd/didlepack/ffmpeg_test.go` exists, not read).
5. **Pack.** `didlepack --ffmpeg FILE --ffmpeg-source URL --ffmpeg-sha256 HEX` already copies to `bin/ffmpeg` (`bin/ffmpeg.exe` for `--os windows`) and requires `licenses/FFmpeg-LICENSE.txt` (VERIFIED, `docs/ffmpeg-packaging.md`). Linux and Windows `--os` values: not read.
6. **Go: encoder detection.** Add NVENC/AMF/QSV/libopenh264 detection and argument branches, tested with a fake `-encoders` listing (offline). Order proposal (UNVERIFIED, owner's call): hardware encoder when the machine has one, then libopenh264, else MJPEG. Software H.264 costs bot CPU, so the CPU gate (10 %/25 %) in the scope doc must be measured with that path, not only with hardware encoders.
7. **Fallback unchanged.** An all-empty manifest entry means no ffmpeg in the bundle and MJPEG (existing behaviour, VERIFIED `data/ffmpeg/manifest.json` comment).

## 7. Follow-up cards (proposed, none created)

| Id | Card | Size |
|---|---|---|
| A | `uiwin-natives-pin`: `release/windows/ui-natives.manifest`, check script for the DLL flags and SHA-256, mirror decision, licence file set | S |
| B | `uiwin-notices`: component rows and `SOURCE.txt` text for the Windows UI natives (owner reads the offer wording, `d3dcompiler_47.dll` terms, VC++ redist) | S |
| C | `ffmpeg-pin-linux-windows`: pick BtbN release file, fill `data/ffmpeg/manifest.json`, packer checks | S |
| D | `h264-encoder-detect-more`: libopenh264, NVENC, AMF, QSV in `detect.go`/`args.go` with tests on two OS strings | M |
| E | decision for the owner: ship the BtbN static build as is (about 170 MB zip, 59 MB tar.xz) or pay for a trimmed own build | owner |

## 8. Open questions

1. Owner's legal read of section 4 (LGPL shipping, source-offer wording, aggregate reading with the GPL bot, d3dcompiler_47.dll, VC++ redist).
2. Pin 1.0.11 (mpv 0.36, 2023) or move to the unreleased main (mpv 0.39, 2024) through a git dependency.
3. Does the bot ship the full BtbN ffmpeg (large) or a trimmed own build.
4. Whether `libopenh264` software encoding is acceptable on the CPU gate and for the patent question (the Cisco grant does not cover a third-party build, U).
5. Not run: the extracted DLLs and the downloaded ffmpeg were only inspected statically; no Windows host was touched (no lab Windows machine was used).

## 9. Method and temp files

All downloads and extraction in a scratch directory outside the repo (removed after this note). No binary executed, no Windows machine used. Hashes in sections 2 and 6 are of the files fetched on 2026-12-14.
