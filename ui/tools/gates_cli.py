#!/usr/bin/env python3
"""Runs on the dev box. Turns files into the gate table.
  gates_cli.py table --measure M.json [--measure M2.json ...] [--sections a,b,c] [--shot NAME=NEW.png:REF.png ...] [--conf gates.conf] [--pre NAME=PASS|FAIL:detail ...]
  gates_cli.py diff NEW.png REF.png          prints the three percentages
  gates_cli.py bless NEW.png REF.png         copies NEW over REF (HUMAN ONLY; refuses when CI=1)
Exit 1 on a hard-gate FAIL."""
import json, os, shutil, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import gates_lib as g


def main(argv):
    if argv[0] == "diff":
        p = g.diff_pct(open(argv[1], "rb").read(), open(argv[2], "rb").read())
        print("pct>0=%.4f pct>2=%.4f pct>10=%.4f" % (p[0], p[2], p[10]))
        return 0
    if argv[0] == "bless":
        if os.environ.get("CI"):
            print("bless is never run by CI", file=sys.stderr)
            return 2
        shutil.copyfile(argv[1], argv[2])
        print("blessed", argv[2])
        return 0
    if argv[0] != "table":
        print(__doc__, file=sys.stderr)
        return 2
    opts, shots, pre, conf = {}, [], [], os.path.join(os.path.dirname(os.path.abspath(__file__)), "gates.conf")
    i = 1
    while i < len(argv):
        k, v = argv[i], argv[i + 1]
        i += 2
        if k == "--measure": opts.setdefault("m", []).append(v)
        elif k == "--sections": opts["sec"] = tuple(x for x in v.split(",") if x)
        elif k == "--shot": shots.append(v)
        elif k == "--pre": pre.append(v)
        elif k == "--conf": conf = v
    rows = []
    for p in pre:
        n, rest = p.split("=", 1)
        st, _, d = rest.partition(":")
        rows.append((n, st, d))
    if "m" in opts:
        merged = {"results": []}
        for f in opts["m"]:
            merged["results"] += json.load(open(f)).get("results", [])
        rows += g.eval_measure(merged, opts.get("sec", g.SECTIONS))
    c = g.read_conf(open(conf).read()) if os.path.exists(conf) else {}
    tl = int(c["pixel_tol_level"]) if c.get("pixel_tol_level") else None
    tp = float(c["pixel_max_pct"]) if c.get("pixel_max_pct") else None
    for s in shots:
        n, files = s.split("=", 1)
        new, ref = files.split(":", 1)
        try:
            rows.append(g.eval_pixel(n, g.diff_pct(open(new, "rb").read(), open(ref, "rb").read()), tl, tp))
        except (ValueError, OSError) as e:
            rows.append(("pixel " + n, "FAIL" if tp is not None else "INFO", str(e)))
    out, code = g.table(rows)
    print(out)
    return code


sys.exit(main(sys.argv[1:]))
