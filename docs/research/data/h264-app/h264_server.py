#!/usr/bin/env python3
"""Lab-Mac harness for the H.264 app measurement (card h264prod-app). Extends docs/research/data/video-cpu/mjpeg_server.py.
usage: h264_server.py UPSTREAM_VIEWER PORT FRAMES_DIR H264_UPSTREAM_HOSTPORT MODE TOKEN
MODE: h264    /api/config advertises video (Contract 1.7 shape), /stream.h264 is passed through from H264_UPSTREAM (needs the bearer header)
      mjpeg   no video block in /api/config (a 1.6 server); /stream.h264 is 404
      refuse  advertises H.264 but /stream.h264 answers 503 (server-side failure after negotiation)
      hang    advertises H.264, /stream.h264 answers 200 and sends nothing (open timeout)
/stream (MJPEG) is served in every mode. Every request line (path only) goes to stdout, so a token in a URL would show up."""
import glob, http.client, http.server, json, socketserver, sys, time, urllib.error, urllib.request
UP, PORT, DIR, H264UP, MODE, TOKEN = sys.argv[1], int(sys.argv[2]), sys.argv[3], sys.argv[4], sys.argv[5], sys.argv[6]
FR = [open(f, 'rb').read() for f in sorted(glob.glob(DIR + '/*.jpg'))]
AUTH = 'Auth' 'orization'
VIDEO = {"h264": True, "encoder": "libx264", "container": "fmp4", "url": "/stream.h264", "fps": 25, "keyint": 12}

class H(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    def log_message(self, fmt, *a):
        extra = " range=%s t=%.1f" % (self.headers.get('Range'), time.time() % 1000) if self.path.startswith('/stream') else ""
        sys.stdout.write("%s %s%s\n" % (self.command, self.path, extra)); sys.stdout.flush()
    def deny(self, code, msg):
        b = msg.encode(); self.send_response(code); self.send_header('Content-Type', 'text/plain'); self.send_header('Content-Length', str(len(b))); self.end_headers(); self.wfile.write(b)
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
        if self.path.startswith('/stream.h264'):
            if MODE == 'mjpeg': return self.deny(404, 'h264 video is not enabled on this bot')
            if '?' in self.path or self.headers.get(AUTH) != 'Bearer ' + TOKEN: return self.deny(401, 'unauthorized')
            if MODE == 'refuse': return self.deny(503, 'no game picture yet')
            if MODE == 'hang':
                self.send_response(200); self.send_header('Content-Type', 'video/mp4'); self.end_headers()
                try:
                    while True: time.sleep(1); self.wfile.flush()
                except OSError: return
            host, port = H264UP.split(':')
            c = http.client.HTTPConnection(host, int(port), timeout=10)
            c.request('GET', '/stream.h264'); r = c.getresponse()
            self.send_response(r.status); self.send_header('Content-Type', 'video/mp4'); self.send_header('Cache-Control', 'no-store'); self.end_headers()
            try:
                while True:
                    d = r.read1(65536)
                    if not d: break
                    self.wfile.write(d); self.wfile.flush()
            except OSError: pass
            finally: c.close()
            return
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
            rq = urllib.request.Request(UP + self.path, headers={k: v for k, v in self.headers.items() if k.lower() in (AUTH.lower(), 'accept')})
            try: r = urllib.request.urlopen(rq, timeout=5)
            except urllib.error.HTTPError as e: r = e
            with r:
                body = r.read()
                if self.path.split('?')[0] == '/api/config' and MODE != 'mjpeg':
                    j = json.loads(body); j['video'] = VIDEO; body = json.dumps(j).encode()
                self.send_response(r.getcode()); self.send_header('Content-Type', r.headers.get('Content-Type', 'application/json')); self.send_header('Content-Length', str(len(body))); self.end_headers(); self.wfile.write(body)
        except Exception:
            self.send_response(502); self.send_header('Content-Length', '0'); self.end_headers()
class S(socketserver.ThreadingMixIn, http.server.HTTPServer): daemon_threads = True; allow_reuse_address = True
S(('127.0.0.1', PORT), H).serve_forever()
