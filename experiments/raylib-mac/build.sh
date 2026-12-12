#!/bin/sh
# Build the raylib spike. RAYLIB = a raylib 5.5 source tree already built with `make -C src PLATFORM=PLATFORM_DESKTOP` (libraylib.a in src/).
# Linux: needs X11/GL dev headers. macOS: clang + system frameworks only (no Homebrew, no cmake).
set -eu
cd "$(dirname "$0")"
RAYLIB=${RAYLIB:?set RAYLIB to the raylib-5.5 directory}
case $(uname) in
Darwin) cc -O2 -std=gnu11 -Wall -I"$RAYLIB/src" main.c "$RAYLIB/src/libraylib.a" -framework Cocoa -framework IOKit -framework OpenGL -framework CoreVideo -lm -lpthread -o didle-raylib ;;
*) cc -O2 -std=gnu11 -Wall -I"$RAYLIB/src" main.c "$RAYLIB/src/libraylib.a" -lGL -lm -lpthread -ldl -lrt -lX11 -o didle-raylib ;;
esac
