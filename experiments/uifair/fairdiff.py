#!/usr/bin/env python3
"""fairdiff.py MAC.png LINUX.png OUTDIR TAG: bake-off metrics (% differing, % >2 levels, max) over the whole picture and over
a text crop and a gradient crop, plus a heatmap (pixels differing by more than 2 levels in red over a dimmed copy of the Mac picture).
Crops are 'name=x,y,w,h' in CROPS env (semicolon separated). Both inputs are app renders without window chrome (nothing to mask)."""
import os, sys
import numpy as np
from PIL import Image
mac, lin, out, tag = sys.argv[1:5]
a = np.asarray(Image.open(mac).convert("RGB")).astype(int); b = np.asarray(Image.open(lin).convert("RGB")).astype(int)
assert a.shape == b.shape, (a.shape, b.shape)
d = np.abs(a - b).max(axis=2)
def stat(name, m):
    n = int(m.sum()); dd = d[m]
    print("%-8s %-9s px=%8d differ %7.3f%%  >2 %7.3f%%  >10 %7.3f%%  max %3d" % (tag, name, n, 100*(dd>0).sum()/n, 100*(dd>2).sum()/n, 100*(dd>10).sum()/n, dd.max()))
full = np.ones(d.shape, bool); stat("whole", full)
for c in filter(None, os.environ.get("CROPS", "").split(";")):
    name, box = c.split("="); x, y, w, h = map(int, box.split(","))
    m = np.zeros(d.shape, bool); m[y:y+h, x:x+w] = True; stat(name, m)
heat = (a * 0.25).astype("uint8"); heat[d > 2] = (255, 40, 40)
Image.fromarray(heat).save(os.path.join(out, tag + "-diff.png"), optimize=True)
