#!/usr/bin/env python3
"""fairmake.py ROOT OUT: ROOT holds {flutter,slint}-{mac,linux}/{live,vault,quests}[2x].png (lossless renders).
Writes OUT/<toolkit>-<view>[-2x]-{mac,linux,diff}.png (palette-reduced, no dither, to stay under the repo size guard; 2x = top-left 1280x800
crop) and OUT/metrics.txt computed on the lossless full-size pictures. Diff = pixels differing by more than 2 levels in red over a dimmed Mac picture."""
import os, sys
import numpy as np
from PIL import Image
root, out = sys.argv[1:3]
os.makedirs(out, exist_ok=True)
def q(im, path):
    im.quantize(256, dither=Image.Dither.NONE).save(path, optimize=True)
lines = []
for tk in ("flutter", "slint"):
    for view in ("live", "vault", "quests"):
        for s in ("", "2x"):
            if s and view == "quests": continue
            pa = f"{root}/{tk}-mac/{view}{s}.png"; pb = f"{root}/{tk}-linux/{view}{s}.png"
            A = Image.open(pa).convert("RGB"); B = Image.open(pb).convert("RGB")
            a = np.asarray(A).astype(int); b = np.asarray(B).astype(int)
            d = np.abs(a - b).max(axis=2)
            lines.append("%-8s %-7s %-4s %dx%d  differ %.4f%%  >2 levels %.4f%%  >10 levels %.4f%%  max %d" % (tk, view, s or "1x", a.shape[1], a.shape[0], 100*(d>0).mean(), 100*(d>2).mean(), 100*(d>10).mean(), d.max()))
            heat = Image.fromarray(np.where((d > 2)[..., None], np.array([255, 40, 40]), (a * 0.25)).astype("uint8"))
            name = f"{tk}-{view}" + ("-2x" if s else "")
            crop = (0, 0, 1280, 800)
            for im, suf in ((A, "mac"), (B, "linux"), (heat, "diff")):
                q(im.crop(crop) if s else im, f"{out}/{name}-{suf}.png")
open(f"{out}/metrics.txt", "w").write("\n".join(lines) + "\n")
print("\n".join(lines))
