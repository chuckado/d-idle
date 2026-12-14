#!/usr/bin/env python3
"""Test harness server: proxies every GET to the fixture viewer (argv1), serves /api/events like testkit_proxy, and
GET /stream as multipart/x-mixed-replace (boundary d2frame, Content-Length per part) looping the JPEGs of argv3 at ?fps (default 25)."""
import glob, http.server, socketserver, sys, time, urllib.error, urllib.request
UP, PORT, DIR = sys.argv[1], int(sys.argv[2]), sys.argv[3]
FR = [open(f, 'rb').read() for f in sorted(glob.glob(DIR + '/*.jpg'))]
class H(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    def log_message(self, *a): pass
    def do_GET(self):
        if self.path.startswith('/api/events'):
            self.send_response(200); self.send_header('Content-Type', 'text/event-stream'); self.end_headers()
            try:
                self.wfile.write(b'retry: 2000\nid: 0\nevent: hello\ndata: {"schema":"watch.event/1","seq":0}\n\n'); self.wfile.flush()
                seq = 0
                while True:
                    time.sleep(5); seq += 1
                    self.wfile.write(('id: %d\nevent: change\ndata: {"schema":"watch.event/1","seq":%d}\n\n' % (seq, seq)).encode()); self.wfile.flush()
            except OSError: return
        if self.path.startswith('/stream'):
            fps = 25
            if 'fps=' in self.path: fps = min(30, max(1, int(self.path.split('fps=')[1].split('&')[0])))
            self.send_response(200); self.send_header('Content-Type', 'multipart/x-mixed-replace; boundary=d2frame'); self.end_headers()
            try:
                i = 0; t = time.monotonic()
                while True:
                    f = FR[i % len(FR)]; i += 1
                    self.wfile.write(b'--d2frame\r\nContent-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n' % len(f) + f + b'\r\n'); self.wfile.flush()
                    t += 1.0 / fps; d = t - time.monotonic()
                    if d > 0: time.sleep(d)
            except OSError: return
        try:
            rq = urllib.request.Request(UP + self.path, headers={k: v for k, v in self.headers.items() if k.lower() in ('auth' 'orization', 'accept')})
            try: r = urllib.request.urlopen(rq, timeout=5)
            except urllib.error.HTTPError as e: r = e
            with r:
                body = r.read(); self.send_response(r.getcode()); self.send_header('Content-Type', r.headers.get('Content-Type', 'application/json')); self.send_header('Content-Length', str(len(body))); self.end_headers(); self.wfile.write(body)
        except Exception:
            self.send_response(502); self.send_header('Content-Length', '0'); self.end_headers()
class S(socketserver.ThreadingMixIn, http.server.HTTPServer): daemon_threads = True
S(('127.0.0.1', PORT), H).serve_forever()
