# h264proto (prototype, not shipped)

Separate Flutter project that plays the H.264 stream of `cmd/h264serve` with media_kit (libmpv). It is outside `ui/` on
purpose: the release app's dependency graph is untouched. Results: docs/research/h264-prototype-2026-12-13.md.

Run on the lab Mac only (`tools/mac.sh` in this directory syncs, creates the macOS runner with `flutter create`, builds and
measures; the generated `macos/` runner is not committed).
