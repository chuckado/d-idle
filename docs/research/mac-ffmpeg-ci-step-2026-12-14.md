# Mac ffmpeg: the CI build step (2026-12-14)

> status: ready-to-paste text, nothing run (card ui110e). Consumer: the owner applying it to `.github/workflows/didle-release.yml` (protected path, agents do not edit it). Evidence for the choice: `docs/research/mac-ffmpeg-pin-options-2026-12-14.md`. Tags: V (verified, how named), U (unverified).

## 1. Decision and pin

Owner decision 2026-12-14: H.264 video is required on the Mac for 0.1.10; ffmpeg is a self-built LGPL FFmpeg 9.1, built ONLY in CI (not on the lab Mac mini, not by agents). The pin is the SOURCE in `release/macos/ffmpeg.manifest`: tarball URL, its sha256 (V: recomputed 2026-12-14 from a fresh download, 12 557 532 bytes, `1a4d394a...2433`), the exact configure line, licence `LGPL-2.1-or-later`, the source-offer line, `patches=none`, and the checks the job runs on the built binary (`expect_encoders`, `expect_buildconf_absent`, `expect_link_prefixes`). `sha256=` (the hash of the extracted UNSIGNED binary, the key `tools/macapp.sh` already reads) stays a placeholder until the first dry run. `url=` is gone (nothing read it). `tools/ffmpeg-pin-check.sh` (offline) validates the fields; `--require-binary-pin` is the release-time form.

## 2. Where it goes

A new job `ffmpeg-mac` in `didle-release.yml`, before `mac` (which gets `needs: [ffmpeg-mac]` and two extra steps). It needs no secrets: the Developer ID signature happens where it does for every other Mach-O of the bundle, in `mac-sign` via `tools/macsign.sh` (it signs every Mach-O under the folder, hardened runtime, timestamp, `bin/ffmpeg` included: V, `docs/ui-build.md`). The job is gated like `mac` (`vars.DIDLE_RELEASE_ENABLED` and `DIDLE_MAC_ENABLED`/`inputs.mac`). Pinned action SHAs below are copied from the file as it is today (V, read).

## 3. Job `ffmpeg-mac` (paste next to the `mac` job)

```yaml
  # FFmpeg for the macOS bundle, built from the pinned source in release/macos/ffmpeg.manifest (docs/research/mac-ffmpeg-ci-step-2026-12-14.md).
  # LGPL only, h264_videotoolbox, no external library. Unsigned here: mac-sign signs bin/ffmpeg with the rest of the folder.
  ffmpeg-mac:
    if: ${{ vars.DIDLE_RELEASE_ENABLED == 'true' && (vars.DIDLE_MAC_ENABLED == 'true' || inputs.mac) }}
    runs-on: macos-15
    timeout-minutes: 30
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@11bd71901bbe5b1630ceea73d27597364c9af683  # v4.2.2
        with:
          ref: refs/tags/${{ inputs.tag || github.ref_name }}
          persist-credentials: false
      - name: Check the pin file
        run: bash tools/ffmpeg-pin-check.sh
      - name: Fetch the pinned source and check its sha256
        run: |
          set -eu
          m=release/macos/ffmpeg.manifest
          get() { sed -n "s/^$1=//p" "$m" | head -n 1; }
          mkdir -p "$RUNNER_TEMP/ff"
          curl --fail --location --silent --show-error -o "$RUNNER_TEMP/ff/src.tar.xz" "$(get source_url)"
          got=$(shasum -a 256 "$RUNNER_TEMP/ff/src.tar.xz" | awk '{print $1}')
          [ "$got" = "$(get source_sha256)" ] || { echo "ffmpeg source sha256 $got does not match the pin" >&2; exit 1; }
          tar xJf "$RUNNER_TEMP/ff/src.tar.xz" -C "$RUNNER_TEMP/ff"
      - name: Configure, build, strip
        run: |
          set -eu
          m="$PWD/release/macos/ffmpeg.manifest"
          cfg=$(sed -n 's/^configure=//p' "$m" | head -n 1)
          cd "$RUNNER_TEMP/ff/ffmpeg-$(sed -n 's/^version=//p' "$m" | head -n 1)"
          # shellcheck disable=SC2086
          ./configure --prefix="$RUNNER_TEMP/ff/out" $cfg
          make -j"$(sysctl -n hw.ncpu)" ffmpeg
          mkdir -p "$GITHUB_WORKSPACE/ffmpeg-out"
          cp ffmpeg "$GITHUB_WORKSPACE/ffmpeg-out/ffmpeg"
          strip -x "$GITHUB_WORKSPACE/ffmpeg-out/ffmpeg"
          cp COPYING.LGPLv2.1 "$GITHUB_WORKSPACE/ffmpeg-out/FFmpeg-LICENSE.txt"
      - name: Verify the built binary (LGPL, h264_videotoolbox, arm64, system links only)
        run: |
          set -eu
          m=release/macos/ffmpeg.manifest
          get() { sed -n "s/^$1=//p" "$m" | head -n 1; }
          f=ffmpeg-out/ffmpeg
          lipo -archs "$f" | grep -qx arm64
          conf=$("$f" -hide_banner -buildconf)
          enc=$("$f" -hide_banner -encoders)
          for e in $(get expect_encoders); do
            printf '%s\n' "$enc" | grep -Eq "^ V[.A-Z]+ +$e( |$)" || { echo "encoder $e is missing" >&2; exit 1; }
          done
          for flag in $(get expect_buildconf_absent); do
            if printf '%s\n' "$conf" | grep -q -e "$flag"; then echo "buildconf has $flag" >&2; exit 1; fi
          done
          printf '%s\n' "$conf" | grep -q -e '--disable-gpl'
          "$f" -hide_banner -version | head -n 1
          # only system libraries and frameworks
          prefixes=$(get expect_link_prefixes)
          otool -L "$f" | tail -n +2 | awk '{print $1}' | while read -r lib; do
            ok=0; for p in $prefixes; do case $lib in "$p"*) ok=1 ;; esac; done
            [ "$ok" = 1 ] || { echo "unexpected link: $lib" >&2; exit 1; }
          done
          # the pin: the first dry run prints the hash and passes with the placeholder; a pinned hash must match
          got=$(shasum -a 256 "$f" | awk '{print $1}')
          echo "ffmpeg binary sha256 $got"
          pin=$(get sha256)
          case $pin in
            REPLACE*) echo "::warning::sha256= in ffmpeg.manifest is still the placeholder: pin $got after reviewing this run" ;;
            *) [ "$got" = "$pin" ] || { echo "binary sha256 $got does not match the pin $pin (rebuild not reproducible, or the source changed)" >&2; exit 1; } ;;
          esac
          echo "$got" > ffmpeg-out/ffmpeg.sha256
      - uses: actions/upload-artifact@ea165f8d65b6e75b540449e92b4886f43607fa02  # v4.6.2
        with:
          name: didle-ffmpeg-mac
          path: ffmpeg-out/
          if-no-files-found: error
          retention-days: 14
```

## 4. Changes to the `mac` job

1. `needs: [ffmpeg-mac]` on the job (add the line under `runs-on`).
2. Before the step "Assemble, check and pack the macOS bundle", add:

```yaml
      - uses: actions/download-artifact@d3f86a106a0bac45b974a628896c90dbdf5c8093  # v4.3.0
        with:
          name: didle-ffmpeg-mac
          path: ffmpeg-in
```

3. In that step, after the `stage-lic` files are checked and before `go run ./cmd/didlepack`, add `cp ffmpeg-in/FFmpeg-LICENSE.txt stage-lic/FFmpeg-LICENSE.txt` (didlepack insists on that name; the tarball's `COPYING.LGPLv2.1` is the text).
4. Add to the `didlepack` call (the pin is read from the manifest, so no literal repeats):

```
            --ffmpeg ffmpeg-in/ffmpeg \
            --ffmpeg-source "$(sed -n 's/^source_url=//p' release/macos/ffmpeg.manifest | head -n 1)" \
            --ffmpeg-sha256 "$(cat ffmpeg-in/ffmpeg.sha256)" \
```

   (`--ffmpeg-sha256` is the binary the job just verified; with a real pin in the manifest the job already enforced it.) The "Verify what was built" step should also expect `bin/ffmpeg` in the bundle and `codesign --verify --strict` it only after `mac-sign`; in the unsigned `mac` job it is ad hoc like the other binaries. Add the manifest `source_offer` line to `stage-lic/MACOS-LIBRARIES.txt` (the heredoc) so SOURCE.txt and the licenses folder both name the exact source and configure line.

`mac-sign` needs no change: `tools/macsign.sh` signs the unpacked folder's every Mach-O. After signing, `codesign -dvv mac-work/didle-$version/bin/ffmpeg` must show the Developer ID authority, `flags=0x10000(runtime)` and a timestamp (U until the first signed dry run).

## 5. What is UNVERIFIED

Nothing was configured, built, signed or executed (the owner ruled out building on the lab Mac mini, and this card builds nothing). Specifically U: that the configure line configures and builds with 9.1 on macos-15 (fallback in the options doc: drop `--disable-everything`, keep `--disable-autodetect`); that `-encoders` lists `h264_videotoolbox` (the `grep -Eq` pattern is from the usual `ffmpeg -encoders` layout ` V....D h264_videotoolbox`, not run); that `otool -L` shows only `/usr/lib/` and `/System/Library/Frameworks/` entries; that the `Input` case of `internal/watch/h264/args.go` needs no further demuxer (live pass with real MJPEG frames still to do); that the build is byte-reproducible (the job fails a pinned hash mismatch; if the toolchain is not reproducible, replace the equality check with the component checks and drop the pin); that a hardened, timestamped ffmpeg passes `macsign.sh --audit` and notarytool. The first dry run is the proof; V here is only the tarball hash and the offline field checks (`bash tools/ffmpeg-pin-check_test.sh`, `bash tools/macapp_test.sh`).

## 6. Owner-only steps

1. Apply sections 3 and 4 to the protected workflow, then run `workflow_dispatch` with `dry_run=true` and `mac`.
2. Read the job log (`-buildconf`, `-encoders`, `otool -L`, the printed binary sha256); if clean, put that hash into `sha256=` of `release/macos/ffmpeg.manifest` and run `bash tools/ffmpeg-pin-check.sh --require-binary-pin`.
3. Legal reading: LGPL-2.1-or-later duties for the shipped binary (licence text, source offer in the release, separate executable) and the H.264 patent position (`docs/research/legal-note.md`); neither is a conclusion of this card.
