#!/usr/bin/env python3
"""Per-hero metrics table for one or more recert run folders (docs/process/progression-levers-2026-12-11.md sections 3-4).

  python3 -I tools/provingground/rowmetrics.py [--json] [--min-clvl 14] RUNDIR|NIGHTDIR ...

RUNDIR holds RUN.txt and out/ (bot.log, taps.log, ledger.jsonl); a NIGHTDIR is a folder of such RUNDIRs
(level.*-NNNN). Read-only, stdlib only, one streaming pass over bot.log (a night row is about 240 MB).
Method (same as road-guard-catacombs section 3 and recert-time-budget section 1): one `minute` line per
virtual minute; an interval is charged to the area/step of its first line; the picker state of a minute is
the last `farm picker` line before it; a leveling minute has step "Fighting in ..." or "Quest: fighting (Level up ...".
"""
import argparse
import glob
import gzip
import json
import os
import re
import statistics
import sys

AREAS = {1: "Rogue Encampment", 2: "Blood Moor", 3: "Cold Plains", 4: "Stony Field", 5: "Dark Wood", 6: "Black Marsh",
         7: "Tamoe Highland", 8: "Den of Evil", 9: "Cave 1", 13: "Cave 2", 20: "Underground Passage 1",
         21: "Tower Cellar 1", 22: "Tower Cellar 2", 23: "Tower Cellar 3", 24: "Tower Cellar 4", 25: "Tower Cellar 5",
         26: "Monastery Gate", 27: "Outer Cloister", 28: "Barracks", 29: "Jail 1", 30: "Jail 2", 31: "Jail 3",
         32: "Inner Cloister", 33: "Cathedral", 34: "Catacombs 1", 35: "Catacombs 2", 36: "Catacombs 3", 37: "Catacombs 4"}
CATACOMBS = (34, 35, 36, 37)
WP_WATCH = (27, 29, 32, 35)
MSGS = ("minute", "pace", "farm picker", "shop: bought", "chores done", "town budget", "wp: activated",
        "death autopsy", "poverty mode: on", "boss run")
MSG_RE = re.compile(r'"msg":"((?:[^"\\]|\\.)*)"')
EXIT_RE = re.compile(r"Save and Exit requested \(([a-z/ ]+?)\)")
FIGHT_RE = re.compile(r"combat fight area=(\d+) .*end=(\w+)")


def potion_class(item):
    i = item.lower()
    if "healing potion" in i:
        return "healing"
    if "mana potion" in i:
        return "mana"
    if "rejuvenation" in i:
        return "rejuvenation"
    if "town portal" in i:
        return "tp scroll" if "scroll" in i else "tp tome"
    if "identify" in i:
        return "id scroll" if "scroll" in i else "id tome"
    return "other"


def route_state(guards):
    """closed/open verdict of the road guard from a picker line's `guards` text."""
    for p in guards.split("; "):
        if p.startswith("route="):
            t = p.lower()
            if "healing potion" in t or "potions <" in t:
                return "closed_potions"
            if "portal" in t or "tome" in t:
                return "closed_portal"
            if "mana" in t:
                return "closed_mana"
            return "closed_other"
    return "open"


def med(xs):
    return statistics.median(xs) if xs else None


def scan(botlog, min_clvl):
    m = {"areas": {}, "wp_first": {}, "bought": {}, "gold_spent": 0, "chicken_by_area": {}, "exits": {},
         "levelups": {}, "chores": 0, "heal_chores": 0, "heal_only": 0, "poverty_on": 0, "deaths_autopsy": 0,
         "boss_runs": {}, "paces": 0, "frozen_paces": 0}
    prev = None          # previous minute line fields
    pace_prev = None
    last_pace = None
    picker = ("open", None)
    pick_hold = []       # (state, potions, gold) per picker line at clvl >= min_clvl
    lvl_state = {}       # state -> [minutes, xp] for leveling minutes at clvl >= min_clvl
    area_all, area_hi = {}, {}
    last = None
    with (gzip.open(botlog, "rt", errors="replace") if botlog.endswith(".gz") else open(botlog, errors="replace")) as f:
        for line in f:
            if '"msg":"' not in line:
                continue
            mm = MSG_RE.search(line)
            if not mm:
                continue
            msg = mm.group(1)
            if msg.startswith("combat fight area="):
                fm = FIGHT_RE.search(msg)
                if fm and fm.group(2) == "chicken":
                    a = int(fm.group(1))
                    m["chicken_by_area"][a] = m["chicken_by_area"].get(a, 0) + 1
                continue
            if msg.startswith("d2d: Save and Exit requested"):
                em = EXIT_RE.search(msg)
                k = em.group(1) if em else "other"
                m["exits"][k] = m["exits"].get(k, 0) + 1
                continue
            base = msg
            for pre in ("wp: activated", "death autopsy"):
                if msg.startswith(pre):
                    base = pre
            if base not in MSGS:
                continue
            try:
                o = json.loads(line)
            except ValueError:
                continue
            if base == "minute":
                last = o
                if prev is not None:
                    dxp = max(0, o["xp"] - prev["xp"])
                    a = prev.get("area")
                    for tab in (area_all, area_hi) if prev["clvl"] >= 13 else (area_all,):
                        e = tab.setdefault(a, [0, 0]); e[0] += 1; e[1] += dxp
                    if prev["clvl"] >= min_clvl and (prev.get("step", "").startswith("Fighting in")
                                                     or prev.get("step", "").startswith("Quest: fighting (Level up")):
                        e = lvl_state.setdefault(picker[0], [0, 0]); e[0] += 1; e[1] += dxp
                if prev is None or o["clvl"] != prev["clvl"]:
                    m["levelups"].setdefault(o["clvl"], o.get("age", 0))
                prev = o
            elif base == "pace":
                m["paces"] += 1
                v = o.get("virtual", 0)
                if pace_prev is not None and v == pace_prev:
                    m["frozen_paces"] += 1
                pace_prev = last_pace = v
            elif base == "farm picker":
                picker = (route_state(o.get("guards", "")), o.get("chose"))
                if prev is not None and o.get("level", 0) >= min_clvl:
                    pick_hold.append((picker[0], prev.get("potions", 0), prev.get("gold", 0)))
            elif base == "shop: bought":
                c = potion_class(o.get("item", ""))
                e = m["bought"].setdefault(c, [0, 0]); e[0] += 1; e[1] += o.get("price", 0)
                m["gold_spent"] += o.get("price", 0)
            elif base == "chores done":
                d = o.get("done") or []
                m["chores"] += 1
                if "heal" in d:
                    m["heal_chores"] += 1
                    if not set(d) - {"heal", "belt", "beltafter", "beltbuy"}:
                        m["heal_only"] += 1
            elif base == "wp: activated":
                a = o.get("area")
                if a is None:
                    nm = re.search(r"wp: activated (\d+)", msg)
                    a = int(nm.group(1)) if nm else None
                if a is not None and a not in m["wp_first"]:
                    m["wp_first"][a] = {"vmin": prev.get("age") if prev else 0, "clvl": prev["clvl"] if prev else 0,
                                        "how": o.get("how", "click")}
            elif base == "death autopsy":
                m["deaths_autopsy"] += 1
            elif base == "poverty mode: on":
                m["poverty_on"] += 1
            elif base == "boss run":
                k = o.get("boss", "?")
                e = m["boss_runs"].setdefault(k, [0, 0]); e[0] += 1; e[1] += 1 if o.get("killed") else 0
    m["last"] = last
    m["last_pace"] = last_pace
    m["area_all"], m["area_hi"], m["lvl_state"], m["pick_hold"] = area_all, area_hi, lvl_state, pick_hold
    return m


def hero(rundir, min_clvl):
    out = os.path.join(rundir, "out")
    logs = (glob.glob(os.path.join(out, "*bot.log*")) or glob.glob(os.path.join(rundir, "*bot.log*")))
    if not logs:
        return {"run": os.path.basename(rundir), "error": "no bot.log"}
    run = open(os.path.join(rundir, "RUN.txt")).read() if os.path.exists(os.path.join(rundir, "RUN.txt")) else ""
    m = scan(logs[0], min_clvl)
    last = m["last"] or {}
    vmin = last.get("age", 0)
    seed = re.search(r"seed (\d+)", run)
    cls = re.search(r"class (\w+)", run)
    r = {"run": os.path.basename(rundir), "seed": int(seed.group(1)) if seed else None, "class": cls.group(1) if cls else None,
         "clvl": last.get("clvl"), "xp": last.get("xp"), "virtual_min": vmin, "deaths": last.get("deaths", 0),
         "death_autopsies": m["deaths_autopsy"], "gold_end": last.get("gold"), "levelups_vmin": m["levelups"]}
    r["areas_all"] = {AREAS.get(a, str(a)): {"id": a, "min": v[0], "xp": v[1]} for a, v in sorted(m["area_all"].items(), key=lambda kv: -kv[1][0])}
    r["areas_clvl13plus"] = {AREAS.get(a, str(a)): {"id": a, "min": v[0], "xp": v[1]} for a, v in sorted(m["area_hi"].items(), key=lambda kv: -kv[1][0])}
    tot = sum(v[0] for v in m["lvl_state"].values())
    r["leveling_minutes_by_picker_state"] = {k: {"min": v[0], "xp_per_min": round(v[1] / v[0], 1) if v[0] else 0,
                                                 "share_pct": round(100 * v[0] / tot, 1) if tot else 0} for k, v in m["lvl_state"].items()}
    r["closed_on_potions_pct"] = r["leveling_minutes_by_picker_state"].get("closed_potions", {}).get("share_pct", 0.0)
    r["min_clvl"] = min_clvl
    ph = {}
    for st, p, g in m["pick_hold"]:
        ph.setdefault(st, []).append((p, g))
    r["picks_median_holding"] = {st: {"picks": len(v), "potions": med([p for p, _ in v]), "gold": med([g for _, g in v])} for st, v in ph.items()}
    r["bought"] = {k: {"count": v[0], "gold": v[1]} for k, v in sorted(m["bought"].items())}
    r["gold_spent_shop"] = m["gold_spent"]
    r["chores_visits"] = m["chores"]
    r["heal_chores"] = m["heal_chores"]
    r["heal_only_visits"] = m["heal_only"]
    r["visits_per_hour"] = round(m["chores"] / (vmin / 60), 1) if vmin else None
    r["poverty_on"] = m["poverty_on"]
    r["waypoints_first_active"] = {str(a): m["wp_first"].get(a) for a in WP_WATCH}
    r["waypoints_all"] = {AREAS.get(a, str(a)): v for a, v in sorted(m["wp_first"].items())}
    r["catacombs_min"] = sum(v[0] for a, v in m["area_all"].items() if a in CATACOMBS)
    r["barracks_chickens"] = m["chicken_by_area"].get(28, 0)
    r["chickens_by_area"] = {AREAS.get(a, str(a)): n for a, n in sorted(m["chicken_by_area"].items(), key=lambda kv: -kv[1])}
    r["exits"] = m["exits"]
    taps = glob.glob(os.path.join(out, "*.taps.log")) or glob.glob(os.path.join(out, "taps.txt"))
    tap = {}
    if taps:
        for ln in open(taps[0], errors="replace"):
            tm = re.search(r"tap start (\w+)", ln)
            if tm:
                tap[tm.group(1)] = tap.get(tm.group(1), 0) + 1
    r["tap_starts"] = tap
    ba = m["boss_runs"].get("Andariel", [0, 0])
    r["andariel"] = {"tap_starts": tap.get("andariel", 0), "boss_runs": ba[0], "kills": ba[1]}
    stalled = [ln.strip() for ln in run.splitlines() if ln.startswith(("STALLED", "INVALID-STALLED"))]
    r["stall"] = {"marker": bool(stalled), "run_txt": stalled[:2], "pace_samples": m["paces"], "frozen_pace_samples": m["frozen_paces"]}
    r["rc"] = next((ln for ln in run.splitlines() if ln.startswith("rc ")), None)
    return r


def table(r):
    if "error" in r:
        return "== %s: %s\n" % (r["run"], r["error"])
    L = []
    w = L.append
    w("== %s  seed %s %s  clvl %s  xp %s  %s vmin" % (r["run"], r["seed"], r["class"], r["clvl"], r["xp"], r["virtual_min"]))
    w("   level-ups (vmin): " + " ".join("%s@%s" % (k, v) for k, v in sorted(r["levelups_vmin"].items(), key=lambda kv: int(kv[0]))))
    w("   deaths %s (autopsies %s)  exits %s  poverty-on %s  stall marker %s (frozen pace %s of %s)" % (
        r["deaths"], r["death_autopsies"], r["exits"], r["poverty_on"], "YES" if r["stall"]["marker"] else "no",
        r["stall"]["frozen_pace_samples"], r["stall"]["pace_samples"]))
    w("   areas (all run | clvl13+), minutes/XP:")
    for k, v in list(r["areas_all"].items())[:8]:
        hi = r["areas_clvl13plus"].get(k)
        w("     %-18s %5d min %8d xp   | %s" % (k, v["min"], v["xp"], "%d min %d xp" % (hi["min"], hi["xp"]) if hi else "-"))
    w("   leveling minutes at clvl>=%d by picker state:" % r["min_clvl"])
    for k, v in sorted(r["leveling_minutes_by_picker_state"].items()):
        w("     %-15s %5d min %5.1f%%  %5.1f xp/min" % (k, v["min"], v["share_pct"], v["xp_per_min"]))
    w("   closed on potions: %.1f%%" % r["closed_on_potions_pct"])
    for k, v in sorted(r["picks_median_holding"].items()):
        w("     picks %-15s n=%-4d median potions %s gold %s" % (k, v["picks"], v["potions"], v["gold"]))
    w("   bought: " + ", ".join("%s %d (%d g)" % (k, v["count"], v["gold"]) for k, v in r["bought"].items()) + "  total %d g" % r["gold_spent_shop"])
    w("   town visits %d (%.1f/h)  heal chores %d  heal-only visits %d" % (r["chores_visits"], r["visits_per_hour"] or 0, r["heal_chores"], r["heal_only_visits"]))
    w("   waypoints first active: " + "  ".join("%s=%s" % (a, ("vmin %s clvl %s %s" % (v["vmin"], v["clvl"], v["how"])) if v else "no") for a, v in r["waypoints_first_active"].items()))
    w("   Catacombs min %d  Barracks chickens %d  chickens by area %s" % (r["catacombs_min"], r["barracks_chickens"], dict(list(r["chickens_by_area"].items())[:5])))
    w("   Andariel: tap starts %d, boss runs %d, kills %d  (taps %s)" % (r["andariel"]["tap_starts"], r["andariel"]["boss_runs"], r["andariel"]["kills"], r["tap_starts"]))
    return "\n".join(L) + "\n"


def rundirs(paths):
    out = []
    for p in paths:
        if os.path.exists(os.path.join(p, "RUN.txt")) or glob.glob(os.path.join(p, "out", "*bot.log*")):
            out.append(p)
        else:
            out += sorted(d for d in glob.glob(os.path.join(p, "level.*-[0-9]*")) if os.path.isdir(d))
    return out


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("paths", nargs="+")
    ap.add_argument("--json", action="store_true")
    ap.add_argument("--min-clvl", type=int, default=14, help="clvl from which picker states and holdings count (default 14)")
    a = ap.parse_args(argv)
    dirs = rundirs(a.paths)
    if not dirs:
        print("rowmetrics: no run folder under %s" % a.paths, file=sys.stderr)
        return 2
    res = [hero(d, a.min_clvl) for d in dirs]
    if a.json:
        json.dump(res, sys.stdout, indent=1, default=str)
        print()
    else:
        for r in res:
            sys.stdout.write(table(r))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
