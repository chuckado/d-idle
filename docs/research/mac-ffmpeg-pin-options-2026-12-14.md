# arm64 macOS ffmpeg for the 0.1.10 rc: pin options (2026-12-14)

> status: research, docs only (card ui110d). Consumer: the owner's pin decision in `docs/ui-build.md` ("What the owner must do", step 1). Classic bot, macOS arm64. Tags: V (fetched or read, source named), S (secondary/snippet), U (unverified or from memory). The legal reading is the owner's; nothing here is a legal conclusion. H.264 patent licensing is separate from copyright and not covered (`docs/research/legal-note.md`).

## 1. Result

1. **No ready-made arm64 macOS ffmpeg that is LGPL-only exists among the four usual sources.** evermeet.cx has no Apple Silicon build and its Intel build is GPL; osxexperts and martin-riedl.de arm64 builds are GPL (libx264/libx265); Homebrew's bottle is GPL-3.0-or-later and dynamic. Details in section 3. (V for each, how noted.)
2. **The realistic route is our own build** from a pinned FFmpeg release tarball with a minimal configure line (section 4): a static-ish arm64 binary with only the pieces the bot uses, `h264_videotoolbox` as the encoder, no external library. The bot needs very little (section 2). The line below is **UNVERIFIED as a whole**: I was not allowed to run a build on the lab Mac mini in this session (the sandbox classifier refused `./configure` of the downloaded source), so no binary was produced, hashed or `otool`-inspected here.
3. Recommendation (section 7): self-build on the lab Mac mini, 9.1 tarball, `--disable-gpl --disable-nonfree --disable-autodetect --disable-everything` plus an explicit enable list; no `--enable-version3` needed, so the result is LGPL-2.1-or-later.

## 2. What the bot asks of ffmpeg (V, read in this worktree)

- Encoder probe: `ffmpeg -hide_banner -encoders`; on `darwin` it needs `h264_videotoolbox`; else `h264_vaapi`/`libx264` (`internal/watch/h264/detect.go`, lines 41-79).
- Command line (`internal/watch/h264/args.go`, lines 89-123): input `-f image2pipe -c:v mjpeg -i -` (MJPEG frames on stdin; `x11grab` only on Linux), filters `-vf <scale/crop pre>,format=yuv420p`, `-c:v h264_videotoolbox -realtime 1 -profile:v main -b:v 1500k -g K -bf 0`, `-r FPS`, output `-an -f mp4 -movflags frag_every_frame+empty_moov+default_base_moof+omit_tfhd_offset -` or `-f mpegts ... -`.
- So the minimum component set: demuxer `image2pipe`, decoder `mjpeg` (+ parser), filters `fps`, `scale` (even sides), `format=yuv420p` (V: `pre` is `fps=F,scale=trunc(iw/2)*2:trunc(ih/2)*2,` at `args.go` line 106; the `Input` case, line 100, lets a caller pass other input arguments, so check what the tap passes), encoder `h264_videotoolbox`, muxers `mp4` and `mpegts`, protocol `pipe`. No network, no audio, no external library.
- Pin plumbing (V): `release/macos/ffmpeg.manifest` today holds placeholders for `url`, `sha256`, `license=lgpl`, `arch=arm64`, `version`. `tools/macapp.sh --ffmpeg FILE` (`check_ffmpeg`, lines 72-90) requires the file's sha256 to equal `sha256=` (the hash of the **extracted binary**, not of the zip), a Mach-O with an arm64 slice, and rejects a binary whose `-version` output contains `--enable-gpl` or `--enable-nonfree`. It reads keys with `sed`, so extra keys in the manifest are ignored. NOTE: that check **executes** the binary; fine for our own build, but never run a third-party prebuilt on the owner's Macs before it has been inspected statically. `cmd/didlepack --ffmpeg FILE --ffmpeg-source https://... [--ffmpeg-sha256 HEX]` copies it to `bin/ffmpeg`, needs `licenses/FFmpeg-LICENSE.txt` in `--licenses` and a public `https://` source URL (`pack.go`, `validateFFmpeg`). `data/ffmpeg/manifest.json` has the parallel `darwin-arm64` entry (`url`, `sha256`, `sourceUrl`, `licence`, `encoders`), all empty.

## 3. The prebuilt candidates

| Source | arm64 macOS? | Licence of the binary | Verdict |
|---|---|---|---|
| evermeet.cx | **No** (page: "I do not plan to provide native ffmpeg binaries for Apple Silicon ARM"; title says 64-bit Intel) | Intel build configure line contains `--enable-gpl --enable-libx264 --enable-libx265 --enable-version3` | out |
| osxexperts.net | yes (ffmpeg 8.0 Apple Silicon on the Wayback copy) | its published build script uses `--enable-gpl --enable-libx264 --enable-libx265`; binary not downloaded | out (GPL) |
| martin-riedl.de | yes | `--enable-gpl --enable-libx264 --enable-libx265 ... --enable-openssl` | out (GPL) |
| Homebrew `ffmpeg` bottle | yes (`arm64_tahoe`, `arm64_sequoia`) | formula licence `GPL-3.0-or-later`; depends on x264, x265, openssl@4 and 8 more | out (GPL, dynamic) |
| Jellyfin `jellyfin-ffmpeg` portable | yes (`..._portable_macarm64-gpl.tar.xz`, 32.9 MB) | name says GPL | out |
| Self-build | yes | whatever we configure | section 4 |

Evidence (all V unless noted):
- evermeet: `https://evermeet.cx/ffmpeg/` fetched 2026-12-14; the page text "Silicon ARM Info" and the sentence quoted above; the example `configuration:` line includes `--enable-gpl`.
- osxexperts: `https://www.osxexperts.net/` does not resolve from the lab Mac mini and the TLS handshake failed from the dev box, so I read the Wayback copy (`https://web.archive.org/web/2025/https://www.osxexperts.net/`, S): "Download ffmpeg 8.0 (Apple Silicon)" with a SHA256 `77d2c853...`, a note that the files are "for educational purposes only", and instructions to ad hoc sign them (`codesign -s -`), i.e. **unsigned/ad hoc**. The build script on that page is `./configure ... --enable-gpl ... --enable-libx264 --enable-libx265`. That is the author's recipe, not proof for the binary: U for the binary itself.
- martin-riedl: `https://ffmpeg.martin-riedl.de/` lists a release `9.1` for `macos/arm64` (build id `1795207104_9.1`, zip 28 623 086 bytes, sha256 `1f66e9a690a7f1c9e60b012379f8869c11818d1797f45b21dbb2f2564ba61ae1` from `.../ffmpeg.zip.sha256`). Its `versions.txt` configure line includes `--enable-version3 --enable-gpl --enable-libx264 --enable-libx265 --enable-openssl --enable-libvvenc ...` (V, fetched). Statically linked but GPL, so `macapp.sh` would refuse it. Signing state not inspected (U): their pkg/zip is probably unsigned or ad hoc.
- Homebrew: `https://formulae.brew.sh/api/formula/ffmpeg.json` (V): version 9.1, licence GPL-3.0-or-later, dependencies `dav1d lame libvmaf libvpx openssl@4 opus sdl2-compat svt-av1 x264 x265 xz`. Even if there were a `--disable-gpl` tap build (`homebrew-ffmpeg/ffmpeg` tap options, U), it is dynamic against `/opt/homebrew` dylibs: it would need relinking and would not be a single signable file.
- Jellyfin: `https://api.github.com/repos/jellyfin/jellyfin-ffmpeg/releases/latest` (V): tag `v8.1.3-2`, assets `..._portable_mac64-gpl.tar.xz`, `..._portable_macarm64-gpl.tar.xz`.
- Other names (conda-forge, MacPorts, the retired ffmpeg-kit): not checked, U. ffmpeg-kit was an LGPL-variant library, not a CLI, and is retired (U, from memory).
- Third-party static builds also carry a provenance risk: we would trust a hobbyist's server for a binary we ship and sign with our Developer ID. A self-build removes that.

## 4. The self-build

**Source pin (V).** `https://ffmpeg.org/releases/ffmpeg-9.1.tar.xz`, 12 557 532 bytes, sha256 `1a4d394ae63d190a526cd052eb4415c156b5c5e2df37efab41a7de0b8fde2433` (computed by me from my download on 2026-12-14; ffmpeg.org's `.sha256` file returns 404, so the hash is ours; `.asc` exists, not checked: no gpg available). Git tag `n9.1` exists in `FFmpeg/FFmpeg` (V, GitHub API, tag object `9d106a4c5a139fac2a62c349817017191217a9d8`, an annotated tag; I did not resolve the commit). 9.1 is the newest release on the releases index and matches what martin-riedl calls the current release (V).

**Configure line (U as a whole; proposed).**

```
./configure --prefix="$PWD/out" --cc=clang --arch=arm64 \
  --disable-gpl --disable-nonfree --disable-autodetect --disable-debug \
  --disable-doc --disable-ffplay --disable-ffprobe --disable-network \
  --disable-everything \
  --enable-videotoolbox --enable-encoder=h264_videotoolbox \
  --enable-decoder=mjpeg --enable-parser=mjpeg \
  --enable-demuxer=image2pipe --enable-protocol=pipe \
  --enable-muxer=mp4 --enable-muxer=mpegts \
  --enable-filter=fps,scale,format,null
```

What I verified by reading `configure` of 9.1 (V, extracted from the tarball, nothing executed): `h264_videotoolbox_encoder_deps="pthreads"`, `..._select="atsc_a53 videotoolbox_encoder"`, `videotoolbox_encoder_deps="videotoolbox VTCompressionSessionPrepareToEncodeFrames"`, `videotoolbox_deps="corefoundation coremedia corevideo VTDecompressionSessionDecodeFrame"`, `mpegts_muxer_select` pulls `h264_mp4toannexb_bsf` itself, `--disable-autodetect` and `--disable-everything` exist. None of these needs GPL or version3. What is **not** verified: that this exact line configures, builds, lists `h264_videotoolbox` in `-encoders`, and that the `Input` case needs no further demuxer. Fallback if the component list is too tight: drop `--disable-everything` and keep `--disable-autodetect` (bigger binary, still no external library).

Why no `--enable-version3`: nothing selected needs it, so the build stays LGPL-2.1-or-later (`LICENSE.md` of FFmpeg: LGPL 2.1+ unless GPL/version3 options are on, U for the exact wording, read from memory; `https://ffmpeg.org/legal.html` has the compliance checklist, V fetched). `ffmpeg-packaging.md` assumes the LGPL-3 flavour; either is fine for `macapp.sh`, which only rejects `--enable-gpl`/`--enable-nonfree`.

**Dynamic dependencies (U until `otool -L` is run on the result).** Expected: `/usr/lib/libSystem.B.dylib`, `libc++`/`libz` only if enabled, plus system frameworks CoreFoundation, CoreMedia, CoreVideo, VideoToolbox (and CoreServices/QuartzCore via `*_extralibs`). All shipped by macOS, so the file is one standalone executable; no `@rpath` fix-ups and nothing to bundle. Check with `otool -L bin/ffmpeg` and `lipo -archs` on the Mac mini (static inspection only).

**Cost.** A few minutes of CPU on the Mac mini (10 cores; U for the time), no extra libraries to build (the reason to prefer this over Homebrew-style builds), Xcode command-line tools present there (V: `clang 21.0.0`; `nasm`, `pkg-config`, `gpg` absent, none needed for arm64 with no external libs, U). Needs a repeatable recipe in the release tooling (a script such as `tools/macffmpeg.sh` that downloads the pinned tarball, checks the sha256, configures, builds, strips, prints the hash) so the build is reproducible by the owner. Whether the macOS toolchain makes the output byte-reproducible: not tested (U); the manifest therefore pins **our built binary's** hash, and the recipe is the fallback to rebuild it.

## 5. Signing and notarization

- Any ffmpeg shipped in `bin/ffmpeg` of the notarized app must carry our Developer ID signature with the hardened runtime and a secure timestamp. `tools/macsign.sh` already signs every Mach-O under `Contents` with `--options runtime --timestamp --identifier app.didle.bin.<name>`, and `--audit` reports a miss (V, `docs/ui-build.md`). A third-party signature (ad hoc, Developer ID of someone else) is replaced when we re-sign (U: needs `codesign --force`; check `macsign.sh` uses it). VideoToolbox encoding needs no entitlement (U for the real binary; the doc records only the stand-in test).
- Prebuilts: evermeet and martin-riedl sign state not inspected (U); osxexperts says ad hoc (S). Irrelevant to the choice because all are GPL, but it shows we would re-sign in any case. Apple notarization rejects unsigned or non-hardened Mach-O files inside an app, so the self-build must go through the same `macapp.sh` path before `notarytool` (V, existing flow).
- An arm64-only ffmpeg is fine because the app and bot are arm64-only for the Mac bundle (`arch=arm64` in the manifest, V). An Intel Mac would need a second pin (`data/ffmpeg/manifest.json` has an empty `darwin-amd64` entry, V).

## 6. LGPL duties and update mechanics

- Duties (S, from `ffmpeg.org/legal.html` and the repo's own notes in `release/macos/ffmpeg.manifest`): ship the LGPL text as `licenses/FFmpeg-LICENSE.txt` (didlepack insists), name an https source for the exact build, mention FFmpeg in the notices, keep ffmpeg a separate executable (it is). For the self-build the source offer is: the pinned tarball URL and sha256, the exact configure line, and "no patches". Put the recipe (`tools/macffmpeg.sh` or the configure line) in the same public repo or the release page so "the exact build" is reproducible. No GPL/nonfree component means no whole-bundle source offer.
- Where the fields go (V): `didlepack --ffmpeg bin/ffmpeg --ffmpeg-sha256 <hash of binary> --ffmpeg-source https://ffmpeg.org/releases/ffmpeg-9.1.tar.xz` (the tarball is the source; the configure line must also be public: add it to the release notes or `SOURCE.txt` text) and `tools/macapp.sh --ffmpeg bin/ffmpeg ...` checking the same hash from the manifest.
- Update: bump the tarball version, rebuild, replace `sha256` and `version`; FFmpeg publishes releases and security fixes on `ffmpeg.org`; the 0.1.10 updater swaps `bin/` as a whole with the bundle (V, `docs/ffmpeg-packaging.md`).

## 7. Ranked recommendation (the owner decides)

1. **Self-build 9.1 on the lab Mac mini** (section 4): the only route where licence, contents and provenance are all ours; no GPL libraries can sneak in, no dylibs, and `macapp.sh` accepts it. Cost: one build script and a first run to confirm `-encoders` lists `h264_videotoolbox` and `otool -L` shows only system frameworks (both not done here). 2. A GitHub-hosted macOS arm64 runner could do the same build in CI (S/U) if the owner prefers not to depend on the mini. 3. Any prebuilt: not acceptable while the surveyed ones are all GPL; revisit only if a source publishes an LGPL variant and its `-buildconf` shows no `--enable-gpl`. The H.264 patent and Apple-framework licensing question remains the owner's.

**Manifest lines for the top choice** (fill `sha256` and `url` after the first real build; `sha256` is the hash of the extracted `ffmpeg`, as `macapp.sh` checks it):

```
url=https://<release asset URL of the built ffmpeg-9.1-macos-arm64-lgpl.zip>
sha256=<sha256 of the extracted bin/ffmpeg, from tools/macffmpeg.sh output>
license=lgpl
arch=arm64
version=9.1
# source=https://ffmpeg.org/releases/ffmpeg-9.1.tar.xz  (tarball sha256 1a4d394ae63d190a526cd052eb4415c156b5c5e2df37efab41a7de0b8fde2433)
# configure=see docs/research/mac-ffmpeg-pin-options-2026-12-14.md section 4 (frozen in the script)
```

## 8. Open items

- Run the build (not possible in this run); confirm `-encoders`, `-buildconf` (no `--enable-gpl`), `otool -L`, `lipo -archs`, size, then the real sha256.
- Confirm what the tap passes as `Input` (any other demuxer or decoder needed); run one real MJPEG-to-H.264 pass on the lab Mac mini (live work, not in this card).
- Confirm `macsign.sh` re-signs with `--force` and that a hardened, timestamped ffmpeg passes `--audit` and `notarytool`.
- Owner: LGPL-2.1 vs 3 flavour, H.264 patent position, where the public source offer lives.
