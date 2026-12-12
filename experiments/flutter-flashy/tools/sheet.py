#!/usr/bin/env python3
"""Pictures for the doc (Linux, Pillow): contact sheet of the rarity tooltips from the goldens, and GIFs from the real-window frames.
usage: sheet.py goldens OUT.png | gif FRAMES_DIR PREFIX OUT.gif [WIDTH] [MS]"""
import sys
from PIL import Image


def sheet(gold, out):
    names = ["magic", "rare", "set", "unique"]
    rows = []
    for mode in ("shader", "blur"):
        rows.append([Image.open("%s/tooltip-%s-%s.png" % (gold, n, mode)).convert("RGB").crop((20, 30, 400, 360)) for n in names])
    w, h = rows[0][0].size
    sh = Image.new("RGB", (w * 4, h * 2), (11, 9, 8))
    for r, row in enumerate(rows):
        for c, im in enumerate(row):
            sh.paste(im, (c * w, r * h))
    sh = sh.quantize(colors=128, method=Image.Quantize.MEDIANCUT, dither=Image.Dither.NONE)
    sh.save(out, optimize=True)


def gif(d, prefix, out, width=640, ms=90):
    import glob
    fs = sorted(glob.glob("%s/%s-*.png" % (d, prefix)))
    ims = []
    for f in fs:
        im = Image.open(f).convert("RGB")
        im = im.resize((width, int(im.height * width / im.width)), Image.LANCZOS)
        ims.append(im.quantize(colors=96, method=Image.Quantize.MEDIANCUT, dither=Image.Dither.NONE))
    ims[0].save(out, save_all=True, append_images=ims[1:], duration=ms, loop=0, optimize=True)
    print(out, len(ims), "frames")


if sys.argv[1] == "goldens":
    sheet(sys.argv[2], sys.argv[3])
else:
    gif(sys.argv[2], sys.argv[3], sys.argv[4], int(sys.argv[5]) if len(sys.argv) > 5 else 640, int(sys.argv[6]) if len(sys.argv) > 6 else 90)
