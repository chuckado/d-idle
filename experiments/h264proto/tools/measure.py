#!/usr/bin/env python3
"""Runs ON the lab Mac: CPU and RSS of the prototype player over SECS seconds, focused or unfocused (same method as
ui/tools/measure.py: cputime delta of the process from ps, share of one core). Also samples the VideoToolbox XPC helper
(decoding may be charged there, not to the app). Starts and stops only its own app by pid. One JSON object on stdout.
usage: measure.py APP.app URL focused|unfocused [SECS=120]   env: H264_TOKEN, H264_HWDEC"""
import json, os, subprocess, sys, time

APP, URL, SCEN = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
SECS = float(sys.argv[4]) if len(sys.argv) > 4 else 120
BIN = APP + "/Contents/MacOS/h264proto"
LOG = "/tmp/h264proto-%d.log" % os.getpid()


def sh(c):
    return subprocess.run(c, shell=True, capture_output=True, text=True).stdout.strip()


def cpu_time(pid):
    t = sh("ps -o time= -p %d" % pid)
    s = 0.0
    for part in t.split(":"):
        s = s * 60 + float(part)
    return s


def helper_time():  # all VideoToolbox decoder service processes
    tot = 0.0
    for line in sh("ps -axo time=,comm= | grep -i 'VTDecoderXPC' | grep -v grep").splitlines():
        t = line.split()[0]
        s = 0.0
        for part in t.split(":"):
            s = s * 60 + float(part)
        tot += s
    return tot


if os.environ.get("H264_NOCLOCK"):
    os.environ["H264_EXTRA"] = "--env H264_NOCLOCK=1"
env = "--env H264_URL=%s --env H264_LOG=%s --env H264_HWDEC=%s" % (URL, LOG, os.environ.get("H264_HWDEC", "auto-safe"))
if os.environ.get("H264_TOKEN"):
    env += " --env H264_TOKEN=%s" % os.environ["H264_TOKEN"]
sh("open -n %s %s %s" % (env, os.environ.get("H264_EXTRA", ""), APP))
time.sleep(3)
pids = sh("pgrep -f '%s'" % BIN).split()
if not pids:
    print(json.dumps({"error": "app did not start"})); sys.exit(1)
pid = int(pids[0])
sh("osascript -e 'tell application \"%s\" to activate'" % ("h264proto" if SCEN == "focused" else "Finder"))
time.sleep(15)  # settle: startup, decoder warm-up
rss0 = float(sh("ps -o rss= -p %d" % pid)) / 1024
t0, h0 = cpu_time(pid), helper_time()
time.sleep(SECS)
cpu = (cpu_time(pid) - t0) / SECS * 100
helper = (helper_time() - h0) / SECS * 100
rss = max(rss0, float(sh("ps -o rss= -p %d" % pid)) / 1024)
threads = sh("ps -M -p %d | wc -l" % pid)
sh("kill %d" % pid)
time.sleep(2)
log = open(LOG).read() if os.path.exists(LOG) else ""
print(json.dumps({"scenario": SCEN, "secs": SECS, "cpuPct": round(cpu, 1), "vtHelperPct": round(helper, 1), "rssMB": round(rss, 1),
                  "hwdec": os.environ.get("H264_HWDEC", "auto-safe"), "log": log.strip().splitlines()[:6]}))
