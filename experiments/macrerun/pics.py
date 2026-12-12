#!/usr/bin/env python3
"""pics.py DATA_DIR LINUX_FLUTTER_GOLDENS: palette-reduces the pictures kept in the repo (size guard), writes the red-over-dim diff
pictures (pixels differing by more than 2 levels) for the Flutter window vs the Linux CPU golden, prints metrics lines.
Needs numpy and PIL. The metrics are computed on the lossless originals before reduction."""
import os, sys
import numpy as np
from PIL import Image

d, gold = sys.argv[1], sys.argv[2]

def rgb(p): return Image.open(p).convert("RGB")

def metric(a, b):
    x, y = np.asarray(a).astype(int), np.asarray(b).astype(int)
    m = np.abs(x - y).max(axis=2)
    n = m.size
    return 100 * (m > 0).sum() / n, 100 * (m > 2).sum() / n, 100 * (m > 10).sum() / n, m

def reduce(im, out, colors=64):
    im.quantize(colors, dither=Image.Dither.NONE).save(out, optimize=True)

pairs = [("live", "live", "live"), ("hover-vault", "vault", "vault"), ("quests", "quests", "quests")]
for win, g, name in pairs:
    a, b = rgb(f"{d}/flutter/offline/{win}.png"), rgb(f"{gold}/{g}.png")
    dif, o2, o10, m = metric(a, b)
    print(f"flutter window({win}) vs linux golden({g}): differ {dif:.2f}% over2 {o2:.2f}% over10 {o10:.2f}%")
    dim = (np.asarray(a).astype(float) * 0.35).astype(np.uint8)
    dim[m > 2] = (255, 0, 0)
    reduce(Image.fromarray(dim), f"{d}/pics/flutter-{name}-diff.png", 16)
    reduce(a, f"{d}/pics/flutter-{name}-macwindow.png")
for src, dst in [("slint/software/vault.png", "slint-vault-macwindow.png"), ("slint/femtovg/vault.png", "slint-femtovg-vault-macwindow.png"),
                 ("slint/software/resize-1000x640.png", "slint-resize-1000x640.png"), ("flutter/offline/resize-1000x640.png", "flutter-resize-1000x640.png")]:
    reduce(rgb(f"{d}/{src}"), f"{d}/pics/{dst}")
for f in sorted(os.listdir(f"{d}/pics")):
    print(f, os.path.getsize(f"{d}/pics/{f}"))
