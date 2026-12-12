#!/usr/bin/env python3
"""cropdiff.py A.png B.png NAME=x,y,w,h ... -> per crop: % pixels differing, % over 2 levels, max channel delta."""
import sys
import numpy as np
from PIL import Image
a = np.asarray(Image.open(sys.argv[1]).convert("RGB")).astype(np.int16)
b = np.asarray(Image.open(sys.argv[2]).convert("RGB")).astype(np.int16)
for spec in sys.argv[3:]:
    name, r = spec.split("=")
    x, y, w, h = map(int, r.split(","))
    d = np.abs(a[y:y+h, x:x+w] - b[y:y+h, x:x+w]).max(axis=2)
    n = d.size
    print(f"{name:28s} {w}x{h} differ={100*(d>0).sum()/n:.2f}% over2={100*(d>2).sum()/n:.3f}% maxdelta={int(d.max())}")
