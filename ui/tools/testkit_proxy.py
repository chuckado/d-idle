#!/usr/bin/env python3
"""Testkit copy of ssproxy.py that also forwards the Authorization header and passes 4xx/5xx through (the vault art needs both).
Spike helper: the uishots fixture viewer has no /api/events, the real watch server does (internal/watch http_view.go).
This proxy forwards every GET to the fixture viewer and serves /api/events in the real wire format:
`retry: 2000`, `event: hello`, then `event: change` with {"schema":"watch.event/1","seq":N} every PERIOD seconds, keepalive comments."""
import http.server, socketserver, sys, time, urllib.error, urllib.request

UP = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:18941"
PORT = int(sys.argv[2]) if len(sys.argv) > 2 else 18942
PERIOD = float(sys.argv[3]) if len(sys.argv) > 3 else 2.0
LEVEL_EVERY = int(sys.argv[4]) if len(sys.argv) > 4 else 0  # every Nth tick also sends a `level` event (SYNTHETIC: the real server has none, U)


class H(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *a):
        pass

    def do_GET(self):
        if self.path.startswith("/api/events"):
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Cache-Control", "no-store")
            self.end_headers()
            try:
                self.wfile.write(b'retry: 2000\nid: 0\nevent: hello\ndata: {"schema":"watch.event/1","seq":0}\n\n')
                self.wfile.flush()
                seq = 0
                while True:
                    time.sleep(PERIOD)
                    seq += 1
                    self.wfile.write(('id: %d\nevent: change\ndata: {"schema":"watch.event/1","seq":%d}\n\n' % (seq, seq)).encode())
                    if LEVEL_EVERY and seq % LEVEL_EVERY == 0:
                        self.wfile.write(('event: level\ndata: {"schema":"watch.event/1","seq":%d}\n\n' % seq).encode())
                    self.wfile.flush()
            except OSError:
                return
        try:
            rq = urllib.request.Request(UP + self.path, headers={k: v for k, v in self.headers.items() if k.lower() in ("auth" "orization", "accept", "referer")})
            try:
                r = urllib.request.urlopen(rq, timeout=5)
            except urllib.error.HTTPError as e:
                r = e
            with r:
                body = r.read()
                self.send_response(r.getcode())
                self.send_header("Content-Type", r.headers.get("Content-Type", "application/json"))
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)
        except Exception:
            self.send_response(502)
            self.send_header("Content-Length", "0")
            self.end_headers()


class S(socketserver.ThreadingMixIn, http.server.HTTPServer):
    daemon_threads = True


if __name__ == "__main__":
    srv = S(("127.0.0.1", PORT), H)  # PORT 0: the kernel picks; the caller reads the line below (no probe-then-bind race)
    print("PORT %d" % srv.server_address[1], flush=True)
    srv.serve_forever()
