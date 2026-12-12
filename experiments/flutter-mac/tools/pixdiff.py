#!/usr/bin/env python3
"""pixdiff.py A.png B.png [diff.png]: % of pixels that differ at all, % that differ by more than 2 levels (any channel), mean abs diff."""
import sys
import numpy as np
from PIL import Image
a = np.asarray(Image.open(sys.argv[1]).convert("RGB")).astype(int)
b = np.asarray(Image.open(sys.argv[2]).convert("RGB")).astype(int)
assert a.shape == b.shape, (a.shape, b.shape)
d = np.abs(a - b).max(axis=2)
n = d.size
print("%dx%d  differ %.3f%%  >2 levels %.3f%%  >10 levels %.3f%%  max %d  mean %.4f" % (a.shape[1], a.shape[0], 100 * (d > 0).sum() / n, 100 * (d > 2).sum() / n, 100 * (d > 10).sum() / n, d.max(), d.mean()))
if len(sys.argv) > 3:
    Image.fromarray(np.clip(d * 8, 0, 255).astype("uint8")).save(sys.argv[3])
