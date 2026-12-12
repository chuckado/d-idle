#!/usr/bin/env python3
"""pngdiff.py A.png B.png [--mask x,y,w,h]...  -> % pixels differing, % differing by more than 2 levels, max channel delta.
Alpha is dropped (both sides are opaque). A mask rectangle (window chrome) is excluded from the count."""
import sys
import numpy as np
from PIL import Image

def load(p):
    return np.asarray(Image.open(p).convert("RGB")).astype(np.int16)

a, b = load(sys.argv[1]), load(sys.argv[2])
if a.shape != b.shape:
    print(f"SIZE a={a.shape[1]}x{a.shape[0]} b={b.shape[1]}x{b.shape[0]}: not comparable"); sys.exit(1)
keep = np.ones(a.shape[:2], bool)
args = sys.argv[3:]
while args:
    if args[0] == "--mask":
        x, y, w, h = map(int, args[1].split(",")); keep[y:y + h, x:x + w] = False; args = args[2:]
    else:
        args = args[1:]
d = np.abs(a - b).max(axis=2)
n = int(keep.sum())
diff = int(((d > 0) & keep).sum()); big = int(((d > 2) & keep).sum())
print(f"{a.shape[1]}x{a.shape[0]} compared={n} differ={diff} ({100*diff/n:.4f}%) over2={big} ({100*big/n:.4f}%) maxdelta={int(d[keep].max())}")
