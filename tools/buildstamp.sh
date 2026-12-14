#!/usr/bin/env bash
# Print the BUILD stamp of a bundle folder: sha256 over EVERY file and symlink under it (BUILD itself excluded), in a stable
# order: one line per entry "path mode sha256(content)" or "path -> link target", paths sorted in the C locale. Used by
# tools/macapp.sh; the format "sha256:<hex>" is what cmd/didleapp/install.go compares (opaque string). Bash 3.2 (macOS) safe.
set -euo pipefail
dir=${1:?usage: buildstamp.sh BUNDLE_DIR}
[ -d "$dir" ] || { echo "buildstamp: $dir is not a directory" >&2; exit 1; }
# shasum is perl (core_perl, often off PATH in a service shell); sha256sum is coreutils. An empty digest must never pass.
if command -v sha256sum >/dev/null 2>&1; then sha() { sha256sum | cut -d' ' -f1; }
elif command -v shasum >/dev/null 2>&1; then sha() { shasum -a 256 | cut -d' ' -f1; }
else echo "buildstamp: need sha256sum or shasum" >&2; exit 1; fi
if stat -c %a . >/dev/null 2>&1; then mode() { stat -c %a "$1"; }; else mode() { stat -f %Lp "$1"; }; fi
cd "$dir"
export LC_ALL=C
find . \( -type f -o -type l \) ! -path ./BUILD -print | sort | while IFS= read -r p; do
  if [ -L "$p" ]; then
    printf '%s -> %s\n' "$p" "$(readlink "$p")"
  else
    printf '%s %s %s\n' "$p" "$(mode "$p")" "$(sha < "$p")"
  fi
done | { printf 'sha256:'; sha; }
