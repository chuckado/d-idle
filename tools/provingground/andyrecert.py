#!/usr/bin/env python3
"""G1 recertification judge (card andyrecert): counts Andariel kills per class from finished run directories.

  andyrecert.py report [--out DIR ...] [--ledger FILE ...] [--engine COMMIT] [--date YYYY-MM-DD] [--write FILE]

Reads every results.json under the --out directories (default ~/.cache/andyrecert/sum), the RUN.txt beside it (line
`engine <commit>`, written by andyrecert.sh) and, for the label, ledger.jsonl lines (key scenario, class, seed, run_label).
Per class it takes the registered seeds in order (primary, then spares, data/seeds/heldout.d/andyrecert.json), skips VOID
runs (no measured event: cut by the window or the wall cap) and judges the first 10 valid ones. A kill counts only when the
boss_killed assert is ok, the ledger label is Earned, writes after start is 0 and the engine is the shipped commit.
Prints `<class>: kills x of 10`, and writes a `GATE G1: MET|PARTIAL` line file (the form tools/didle-gate-check.sh reads,
release/gates.json G1 marker). MET needs 10 valid runs per class and 8 or more counted kills in each.
"""
import argparse, datetime, glob, json, os, sys

REG = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "data", "seeds", "heldout.d", "andyrecert.json")
PINS = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "release", "fork-pins.json")
ROWS = {"paladin-b-recert": ("level.fresh-andariel-b-recert", "Paladin"), "sorc-b-recert": ("level.fresh-andariel-sorc-b-recert", "Sorceress")}
NEED, KILLS = 10, 8


def load(p):
    with open(p) as f:
        return json.load(f)


def ledger_labels(files):
    lab = {}
    for fn in files:
        for line in open(fn, errors="replace"):
            try:
                r = json.loads(line)
            except ValueError:
                continue
            if r.get("scenario") and r.get("run_label"):
                lab[(r["scenario"], r.get("class"), r.get("seed"))] = r["run_label"]
    return lab


def runs(outs):
    for out in outs:
        for p in sorted(glob.glob(os.path.join(out, "**", "results.json"), recursive=True)):
            try:
                r = load(p)
            except ValueError:
                continue
            # the runner's results.json wraps the row in {"results": [row]}; the synthetic test files are flat
            rows = r.get("results") if isinstance(r, dict) and "id" not in r else [r]
            rows = [x for x in rows or [] if isinstance(x, dict) and "id" in x]
            if not rows:
                continue
            eng = ""
            runtxt = os.path.join(os.path.dirname(p), "RUN.txt")
            for d in (os.path.dirname(p), os.path.dirname(os.path.dirname(p))):
                runtxt = os.path.join(d, "RUN.txt")
                if os.path.exists(runtxt):
                    for line in open(runtxt):
                        if line.startswith("engine "):
                            eng = line.split()[1]
                    break
            for x in rows:
                yield x, eng


def judge_run(r, eng, pin, labels):
    """(state, note): state is kill, miss or void."""
    a = {x.get("kind"): x for x in r.get("asserts") or []}
    bk = a.get("boss_killed")
    if r.get("cause") or r.get("status") in ("VOID", "BLOCKED", "PENDING") or bk is None or bk.get("unobserved"):
        return "void", "no measured event (%s)" % (r.get("cause") or r.get("status"))
    wr = (r.get("state") or {}).get("writes_after_start", -1)
    lab = labels.get((r["id"], r["class"], r["seed"]), "no ledger line")
    if eng[:len(pin)] != pin or not eng:
        return "void", "engine %s is not the shipped %s" % (eng or "unknown", pin)
    killed = bool(bk.get("ok"))
    if not killed:
        return "miss", "Andariel not killed (%s)" % (bk.get("got") or r.get("status"))
    if wr != 0:
        return "miss", "killed but writes after start %s (cheated)" % wr
    if lab != "Earned":
        return "miss", "killed but label %s, not Earned" % lab
    return "kill", "Earned"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("cmd", choices=["report"])
    ap.add_argument("--out", action="append")
    ap.add_argument("--ledger", action="append", default=[])
    ap.add_argument("--engine", help="shipped engine commit prefix (default: release/fork-pins.json commit, 8 chars)")
    ap.add_argument("--date", default=datetime.date.today().isoformat())
    ap.add_argument("--write", help="write the GATE G1 line file here (docs/probes/andariel-table-<engine>-<date>.md)")
    a = ap.parse_args()
    pin = a.engine or load(PINS)["commit"][:8]
    outs = a.out or [os.path.expanduser("~/.cache/andyrecert/sum")]
    reg = load(REG)["andyrecert_g1"]
    labels = ledger_labels(a.ledger)
    found = {}
    for r, eng in runs(outs):
        found[(r["id"], r["class"], r["seed"])] = (r, eng)
    lines, met = [], True
    for key, (row, cls) in ROWS.items():
        seeds = reg["seeds"][key] + reg["spare_seeds"][key]
        valid = kills = pending = void = 0
        detail = []
        for n, s in enumerate(seeds):
            if valid >= NEED:
                break
            if (row, cls, s) not in found:
                pending += n < NEED
                continue
            r, eng = found[(row, cls, s)]
            st, note = judge_run(r, eng, pin, labels)
            if st == "void":
                void += 1
            else:
                valid += 1
                kills += st == "kill"
            detail.append("| %d | %s | %s | %s | %s | %s | %s |" % (s, st.upper(), note, labels.get((row, cls, s), "no ledger line"),
                          (r.get("state") or {}).get("writes_after_start", "?"), r.get("virtual_min", "?"), (r.get("prov") or {}).get("host", "?")))
        ok = valid >= NEED and kills >= KILLS
        met = met and ok
        lines.append("%s: kills %d of %d (valid %d, VOID %d, not yet run %d of the first %d seeds; need %d kills of %d valid)%s" % (
            cls, kills, NEED, valid, void, pending, NEED, KILLS, NEED, "" if valid >= NEED else " INCOMPLETE"))
        lines += ["", "| seed | state | note | run_label | writes after start | virtual min | host |", "|---|---|---|---|---|---|---|"] + detail + [""]
    gate = "GATE G1: %s" % ("MET" if met else "PARTIAL")
    body = "# Andariel table, shipped engine %s, %s\n\n> status: GENERATED by tools/provingground/andyrecert.py report (card andyrecert); never edit by hand.\n\n%s\n\nEngine: `%s` (release/fork-pins.json). Rule: 8 or more Earned kills of 10 valid runs per class (writes after start 0); VOID runs are replaced by spare seeds.\n\n%s\n" % (
        pin, a.date, gate, pin, "\n".join(lines))
    print("\n".join(l for l in lines if l.startswith(("Paladin", "Sorceress", "|"))))
    print(gate)
    if a.write:
        with open(a.write, "w") as f:
            f.write(body)
    return 0


if __name__ == "__main__":
    sys.exit(main())
