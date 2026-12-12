#!/usr/bin/env python3
"""Runs on the lab Mac: steady RSS and CPU of the flashy build per scenario. Starts and stops only its own app (by pid) and its own proxy.
usage: measure_flashy.py APP.app SCENARIO...   scenarios: on off idle unfocused plain
Each scenario: launch through `open -n` (a real window, stdout to a file), bring it to the front, wait 60 s, then
RSS (ps), CPU (top -l 2 -s 5, second sample; ps cputime delta over 30 s) and top's `power` column when it is allowed."""
import os, re, subprocess, sys, time

APP = os.path.abspath(sys.argv[1])
BIN = APP + "/Contents/MacOS/didle_ui"
HERE = os.path.dirname(os.path.abspath(__file__))
API = "http://127.0.0.1:18952"
OUT = os.path.join(os.path.dirname(HERE), "run")
os.makedirs(OUT, exist_ok=True)


def sh(cmd):
    return subprocess.run(cmd, shell=True, capture_output=True, text=True).stdout.strip()


def pid_of_app():
    out = sh("pgrep -f '%s'" % BIN).split()
    return int(out[0]) if out else None


def cpu_time(pid):
    t = sh("ps -o time= -p %d" % pid)
    m, s = t.split(":")
    return int(m) * 60 + float(s)


def top_sample(pid):
    out = sh("top -l 2 -s 5 -stats pid,command,cpu,mem,power -pid %d" % pid)
    rows = [l for l in out.splitlines() if l.strip().startswith(str(pid))]
    return rows[-1] if rows else out[-200:]


def scenario(name):
    env = {"on": ["BENCH=flashy-hold", "CYCLE=1"], "off": ["BENCH=flashy-hold", "CYCLE=1", "FLASHY_REDUCED=1"],
           "idle": ["BENCH=flashy-hold", "NOPOKE=1"], "glow": ["BENCH=flashy-hold"], "glow-vsync": ["BENCH=flashy-hold", "FLASHY_GLOW_FPS=0"], "on-vsync": ["BENCH=flashy-hold", "CYCLE=1", "FLASHY_GLOW_FPS=0"], "unfocused": ["BENCH=flashy-hold"], "plain": []}[name]
    outf = os.path.join(OUT, "out-%s.txt" % name)
    open(outf, "w").close()
    envs = " ".join("--env %s" % e for e in env + ["D2_API=" + API])
    sh("open -n --stdout %s --stderr %s/err.txt %s %s" % (outf, OUT, envs, APP))
    time.sleep(3)
    pid = pid_of_app()
    if pid is None:
        return name + ": app did not start"
    if name != "unfocused":
        sh("osascript -e 'tell application \"didle_ui\" to activate'")
    else:
        sh("osascript -e 'tell application \"Finder\" to activate'")
    time.sleep(57)
    rss = float(sh("ps -o rss= -p %d" % pid)) / 1024
    t0 = cpu_time(pid)
    top = top_sample(pid)  # 5 s
    time.sleep(25)
    t1 = cpu_time(pid)
    cpu = (t1 - t0) / 30 * 100  # 10 ms resolution over 30 s
    ws = sh("pgrep -x WindowServer").split()
    wtop = top_sample(int(ws[0])) if ws else "n/a"
    frames = [l for l in open(outf).read().splitlines() if l.startswith("FRAMES")][-3:]
    sh("kill %d" % pid)
    time.sleep(2)
    return "%s: rss_mb=%.0f cpu_of_one_core_30s=%.2f%%\n  top(app)=%s\n  top(WindowServer)=%s\n  last frames: %s" % (name, rss, cpu, top, wtop, " | ".join(frames))


def main():
    for s in sys.argv[2:]:
        print(scenario(s), flush=True)


main()
