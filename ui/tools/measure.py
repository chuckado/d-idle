#!/usr/bin/env python3
"""Runs ON the lab Mac: steady RSS and CPU of the release build, focused-idle and unfocused (owner gates 2026-12-11:
CPU <= 10 %, RSS <= 250 MB). Starts and stops only its own app (by pid). Prints one JSON object; exit 1 on a breach.
usage: measure.py APP.app API_URL [SETTLE_S=60] [WINDOW_S=30]
CPU is the cputime delta of the process over WINDOW_S as a share of one core (ps resolution 10 ms)."""
import json, os, subprocess, sys, time

APP = os.path.abspath(sys.argv[1])
API = sys.argv[2]
SETTLE = float(sys.argv[3]) if len(sys.argv) > 3 else 60
WINDOW = float(sys.argv[4]) if len(sys.argv) > 4 else 30
BIN = APP + "/Contents/MacOS/didle_ui"
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gates_lib import CPU_MAX, RSS_MAX
# MEASURE_ENV="K=V K=V": extra environment of the app (a view, a cursor cell). MEASURE_INFO=1: foreground active use is
# measured, never gated (owner 2026-12-11): only the focused scenario runs and nothing breaches.
EXTRA = "".join(" --env %s" % kv for kv in os.environ.get("MEASURE_ENV", "").split())
INFO = os.environ.get("MEASURE_INFO") == "1"
# MEASURE_SECTION=quests opens that section first (DIDLE_INITIAL_SECTION) and tags the results; only the live section runs the
# INFO "active" scenario (MEASURE_ACTIVE=0 skips it).
SECTION = os.environ.get("MEASURE_SECTION", "live")
if SECTION != "live":
    EXTRA += " --env DIDLE_INITIAL_SECTION=%s" % SECTION
ACTIVE = os.environ.get("MEASURE_ACTIVE", "1" if SECTION == "live" else "0") == "1"


def sh(cmd):
    return subprocess.run(cmd, shell=True, capture_output=True, text=True).stdout.strip()


def cpu_time(pid):
    t = sh("ps -o time= -p %d" % pid)  # M:SS.cc or H:MM:SS.cc
    secs = 0.0
    for part in t.split(":"):
        secs = secs * 60 + float(part)
    return secs


def scenario(name):
    sh("open -n --env DIDLE_UI_ADDR=%s%s %s" % (API, EXTRA, APP))
    time.sleep(3)
    pids = sh("pgrep -f '%s'" % BIN).split()
    if not pids:
        return {"scenario": name, "section": SECTION, "error": "app did not start"}
    pid = int(pids[0])
    sh("osascript -e 'tell application \"%s\" to activate'" % ("didle_ui" if name in ("focused", "active") else "Finder"))
    time.sleep(SETTLE)
    rss = float(sh("ps -o rss= -p %d" % pid)) / 1024
    t0 = cpu_time(pid)
    if name == "active":  # tab-key presses into our own focused window (INFO only; needs Accessibility, else it is just idle)
        end = time.time() + WINDOW
        while time.time() < end:
            sh("osascript -e 'tell application \"System Events\" to key code 48'")
            time.sleep(0.5)
    else:
        time.sleep(WINDOW)
    cpu = (cpu_time(pid) - t0) / WINDOW * 100
    rss = max(rss, float(sh("ps -o rss= -p %d" % pid)) / 1024)
    sh("kill %d" % pid)
    time.sleep(2)
    return {"scenario": name, "section": SECTION, "cpu_pct_of_one_core": round(cpu, 2), "rss_mb": round(rss, 1),
            "ok": INFO or name == "active" or (cpu <= CPU_MAX and rss <= RSS_MAX)}


if "true" in sh("ioreg -n Root -d1 -a | grep -A1 CGSSessionScreenIsLocked").lower():
    print(json.dumps({"error": "console locked: stop and report"}))
    sys.exit(2)
res = [scenario("focused")] if INFO else [scenario("focused"), scenario("unfocused")] + ([scenario("active")] if ACTIVE else [])
print(json.dumps({"gates": {"cpu_pct_max": CPU_MAX, "rss_mb_max": RSS_MAX}, "api": API, "results": res}))
sys.exit(0 if all(r.get("ok") for r in res) else 1)
