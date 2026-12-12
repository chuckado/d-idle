#!/usr/bin/env python3
"""Runs ON the lab Mac (card tripprobe): glow-under-load probe. Needs the probe build (flutter build macos -t lib/probe/probe_main.dart).
usage: probe_run.py APP.app OUTDIR load|noload on|off
Starts 4 busy loops (perl, alarm TTL 150 s, killed by pid at the end) when 'load', launches the app with `open -n`, samples its
cputime every second, waits for glow_<budget>.json, prints one JSON summary: CPU share of one core in the active and the settled
idle phase, frame p95/max and frames over 16.7 ms per phase, and the wall time the glow stopped after the last input."""
import json, os, statistics, subprocess, sys, time

app, out, load, budget = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2]), sys.argv[3], sys.argv[4]
BIN = app + "/Contents/MacOS/didle_ui"
sh = lambda c: subprocess.run(c, shell=True, capture_output=True, text=True).stdout.strip()


def cpu_time(pid):
    t = sh("ps -o time= -p %d" % pid)
    s = 0.0
    for p in t.split(":"):
        s = s * 60 + float(p)
    return s


if "true" in sh("ioreg -n Root -d1 -a | grep -A1 CGSSessionScreenIsLocked").lower():
    print(json.dumps({"error": "console locked"}))
    sys.exit(2)
os.makedirs(out, exist_ok=True)
res_file = "%s/glow_%s.json" % (out, budget)
if os.path.exists(res_file):
    os.remove(res_file)
burners = []
if load == "load":
    for _ in range(4):
        burners.append(subprocess.Popen(["perl", "-e", "alarm 150; 1 while 1"]))
time.sleep(2)
load1 = sh("sysctl -n vm.loadavg")
sh("open -n --env PROBE_OUT=%s --env PROBE_MODE=glow --env PROBE_BUDGET=%s %s" % (out, budget, app))
time.sleep(2)
pids = sh("pgrep -f '%s'" % BIN).split()
if not pids:
    print(json.dumps({"error": "app did not start"}))
    [b.kill() for b in burners]
    sys.exit(1)
pid = int(pids[0])
sh("osascript -e 'tell application \"didle_ui\" to activate'")
samples = []  # (epoch ms, cputime)
rss = 0.0
t_end = time.time() + 70
while time.time() < t_end and not os.path.exists(res_file):
    samples.append((int(time.time() * 1000), cpu_time(pid)))
    rss = max(rss, float(sh("ps -o rss= -p %d" % pid) or 0) / 1024)
    time.sleep(1)
sh("kill %d" % pid)
for b in burners:
    b.kill()
if not os.path.exists(res_file):
    print(json.dumps({"error": "no result file"}))
    sys.exit(1)
r = json.load(open(res_file))
m = r["marks"]


def cpu(t0, t1):
    pts = [(t, c) for t, c in samples if t0 <= t <= t1]
    if len(pts) < 2:
        return None
    return round((pts[-1][1] - pts[0][1]) / ((pts[-1][0] - pts[0][0]) / 1000) * 100, 1)


def fr(phase):
    f = [x for x in r["frames"] if x[0] == phase]
    tot = sorted(x[3] / 1000 for x in f)
    if not tot:
        return {"frames": 0}
    q = lambda p: round(tot[min(len(tot) - 1, int(p * len(tot)))], 2)
    return {"frames": len(f), "p50_ms": q(0.5), "p95_ms": q(0.95), "max_ms": round(tot[-1], 2),
            "over_16.7ms": sum(1 for x in tot if x > 16.7)}


off_flips = [x for x in r["flips"] if x[1] is False]
summary = {"load": load, "budget": budget, "load_avg_before": load1, "rss_mb": round(rss, 1),
           "cpu_active_pct_of_one_core": cpu(m["active_start"] + 2000, m["idle_start"]),
           "cpu_idle_settled_pct": cpu(m["idle_start"] + 7000, m["end"]),
           "frames_active": fr("active"), "frames_idle": fr("idle"),
           "glow_stopped_s_after_last_input": [round((x[0] - m["idle_start"]) / 1000, 2) for x in off_flips],
           "dpr": r["dpr"], "physical": r["physical"]}
print(json.dumps(summary))
