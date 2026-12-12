#!/bin/sh
# Fonts for the spike (not committed): Fira Sans Regular/SemiBold and Cinzel Bold, SIL OFL 1.1, from github.com/google/fonts (same set as the Slint spike).
set -eu
cd "$(dirname "$0")"; mkdir -p fonts; cd fonts
B=https://raw.githubusercontent.com/google/fonts/main/ofl
curl -sLO "$B/firasans/FiraSans-Regular.ttf"; curl -sLO "$B/firasans/FiraSans-SemiBold.ttf"
curl -sL -o "Cinzel[wght].ttf" "$B/cinzel/Cinzel%5Bwght%5D.ttf"
python3 -m fontTools.varLib.instancer "Cinzel[wght].ttf" wght=700 -o Cinzel-Bold.ttf   # needs fontTools; raylib's stb_truetype reads the default instance only
