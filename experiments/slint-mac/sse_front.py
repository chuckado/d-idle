#!/usr/bin/env python3
"""Read-only front for the frozen fixture viewer (go run ./tools/uishots serve), which has no event stream.
GETs are forwarded unchanged to the real watch handlers; GET /api/events is answered in the exact framing of
internal/watch/http_view.go (hello once, then one change event per --tick seconds, keepalive comment every 15 s).
--wobble also makes /api/hero life vary with the sequence number, so a UI update is visible (off for screenshots).
Usage: sse_front.py --listen 127.0.0.1:18942 --upstream 127.0.0.1:18941 [--tick 2] [--wobble]"""
import argparse, http.client, json, threading, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

ap = argparse.ArgumentParser()
ap.add_argument("--listen", default="127.0.0.1:18942")
ap.add_argument("--upstream", default="127.0.0.1:18941")
ap.add_argument("--tick", type=float, default=2.0)
ap.add_argument("--wobble", action="store_true")
a = ap.parse_args()
seq = [1]
cond = threading.Condition()

def ticker():
    while a.tick > 0:
        time.sleep(a.tick)
        with cond:
            seq[0] += 1
            cond.notify_all()

class H(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.0"
    def log_message(self, *x): pass
    def do_GET(self):
        if self.path == "/api/events":
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Cache-Control", "no-store")
            self.end_headers()
            try:
                self.wfile.write(('retry: 2000\nevent: hello\ndata: {"schema":"watch.event/1","seq":%d}\n\n' % seq[0]).encode()); self.wfile.flush()
                last = seq[0]
                while True:
                    with cond:
                        if not cond.wait_for(lambda: seq[0] != last, timeout=15):
                            self.wfile.write(b": keepalive\n\n"); self.wfile.flush(); continue
                        last = seq[0]
                    self.wfile.write(('event: change\nid: %d\ndata: {"schema":"watch.event/1","seq":%d}\n\n' % (last, last)).encode()); self.wfile.flush()
            except (BrokenPipeError, ConnectionResetError):
                return
        c = http.client.HTTPConnection(a.upstream, timeout=10)
        c.request("GET", self.path)
        r = c.getresponse(); body = r.read()
        if a.wobble and self.path == "/api/hero" and r.status == 200:
            h = json.loads(body); h["life"] = 20 + (seq[0] * 17) % 100; body = json.dumps(h).encode()
        self.send_response(r.status)
        self.send_header("Content-Type", r.getheader("Content-Type", "application/json"))
        self.send_header("Content-Length", str(len(body)))
        self.end_headers(); self.wfile.write(body)
    def do_POST(self): self.send_error(405, "read-only front")

threading.Thread(target=ticker, daemon=True).start()
h, p = a.listen.rsplit(":", 1)
ThreadingHTTPServer((h, int(p)), H).serve_forever()
