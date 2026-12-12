#!/usr/bin/env python3
"""measure.py APP_BINARY: cold start (exec -> first frame, 5 runs), steady RSS and CPU idle (offline fixture and live API+SSE),
and the scripted 5 s vault scroll (BENCH=vault). Works on macOS and Linux (CPU from /proc or ps). Starts and kills only its own children."""
import os, re, subprocess, sys, time, signal

APP = sys.argv[1]
API = os.environ.get("D2_API", "http://127.0.0.1:18942")


def start(env_extra):
    env = dict(os.environ, **env_extra)
    t0 = time.time()
    p = subprocess.Popen([APP], stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, env=env, text=True, bufsize=1)
    return p, t0


def first_frame(p, t0):
    for line in p.stdout:
        m = re.search(r"BENCH first_frame_ms=(\d+) epoch_ms=(\d+)", line)
        if m:
            return int(m.group(1)), int(m.group(2)) - t0 * 1000
    return None, None


def stop(p):
    p.send_signal(signal.SIGTERM)
    try:
        p.wait(5)
    except subprocess.TimeoutExpired:
        p.kill()


def ps(pid, field):
    return float(subprocess.check_output(["ps", "-o", field + "=", "-p", str(pid)]).split()[0])


def cpu_seconds(pid):
    # cumulative CPU time via ps "time" is too coarse on macOS; use ps -o cputime-like via top-less approach: /proc on Linux, ps -o time on macOS (10 ms resolution)
    if os.path.exists("/proc/%d/stat" % pid):
        f = open("/proc/%d/stat" % pid).read().rsplit(")", 1)[1].split()
        return (int(f[11]) + int(f[12])) / os.sysconf("SC_CLK_TCK")
    t = subprocess.check_output(["ps", "-o", "time=", "-p", str(pid)]).decode().strip()
    parts = t.split(":")
    h = 0
    if len(parts) == 3:
        h, m, s = parts
    else:
        m, s = parts
    return int(h) * 3600 + int(m) * 60 + float(s)


def rss_mb(pid):
    return ps(pid, "rss") / 1024.0


print("== cold start (exec to first frame), live API + SSE")
cold = []
for i in range(5):
    p, t0 = start({"BENCH": "live", "BENCH_IDLE": "1", "D2_API": API})
    main_ms, since_exec = first_frame(p, t0)
    cold.append(since_exec)
    print("run %d: main_to_first_frame_ms=%s exec_to_first_frame_ms=%.0f" % (i + 1, main_ms, since_exec))
    stop(p)
    time.sleep(1)
cold.sort()
print("cold start exec->first frame ms: min %.0f median %.0f max %.0f" % (cold[0], cold[len(cold) // 2], cold[-1]))

for label, env in (("offline fixture (no network)", {"D2_OFFLINE": "1"}), ("live API + SSE change every 2 s", {"D2_API": API})):
    print("== steady state, %s" % label)
    p, t0 = start(dict(env, BENCH="live", BENCH_IDLE="1"))
    first_frame(p, t0)
    time.sleep(20)  # settle
    c0, w0 = cpu_seconds(p.pid), time.time()
    time.sleep(30)
    c1, w1 = cpu_seconds(p.pid), time.time()
    print("RSS %.0f MB after 50 s; CPU %.2f%% of one core over 30 s (ps time, 1 s resolution on macOS)" % (rss_mb(p.pid), 100 * (c1 - c0) / (w1 - w0)))
    stop(p)
    time.sleep(1)

print("== scripted 5 s vault scroll, release")
for i in range(3):
    p, t0 = start({"BENCH": "vault", "D2_API": API})
    out = p.stdout.read()
    p.wait()
    for l in out.splitlines():
        if l.startswith("BENCH"):
            print(l)
