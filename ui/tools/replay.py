#!/usr/bin/env python3
"""Serves the recorded replies of a real Proving Ground bot (ui/test/fixtures/*_real.json) as the watch API, for a window run
when no bot is alive. Same wire as the bot: GET /api/<route> JSON, /api/events SSE (hello, then change events), 404 for /stream
and /api/update/*, like the real bot. With --token T every /api request needs `Authorization: Bearer T` (else 401), so the
wrong-token banner can be tried. A POST answers 200 {"ok":true} (the Start verb). Usage: replay.py FIXTURE_DIR PORT [--token T]"""
import http.server, json, os, socketserver, sys, time

D, PORT = sys.argv[1], int(sys.argv[2])
TOKEN = sys.argv[sys.argv.index("--token") + 1] if "--token" in sys.argv else ""
FILES = {"config": "config_real", "hero": "hero_real", "glance": "glance_real", "uptime": "uptime_real", "quests": "quests_real",
         "alerts": "alerts_real", "vault": "vault_real", "journal": "journal_real", "characters": "characters_real",
         "codex": "codex_real", "commands": "commands_real", "history": "history_real", "loadout": "loadout_real",
         "hero/points": "points_real", "log": "log_now"}


class H(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *a):
        pass

    def reply(self, code, body=b"{}"):
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def authed(self):
        return not TOKEN or self.headers.get("Authorization") == "Bearer " + TOKEN

    def do_POST(self):
        self.rfile.read(int(self.headers.get("Content-Length") or 0))
        self.reply(200 if self.authed() else 401, b'{"ok":true,"reason":"replayed","state":"accepted"}')

    def do_GET(self):
        path = self.path.split("?")[0]
        if not path.startswith("/api/"):
            return self.reply(404, b'{"ok":false,"code":"route"}')
        if not self.authed():
            return self.reply(401, b'{"ok":false,"code":"auth"}')
        route = path[5:]
        if route == "events":
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Cache-Control", "no-store")
            self.end_headers()
            try:
                self.wfile.write(b'retry: 2000\nid: 0\nevent: hello\ndata: {"schema":"watch.event/1","seq":0}\n\n')
                self.wfile.flush()
                seq = 0
                while True:
                    time.sleep(5)
                    seq += 1
                    self.wfile.write(('id: %d\nevent: change\ndata: {"schema":"watch.event/1","seq":%d}\n\n' % (seq, seq)).encode())
                    self.wfile.flush()
            except OSError:
                return
        f = FILES.get(route)
        if not f:
            return self.reply(404, b'{"ok":false,"code":"route"}')
        with open(os.path.join(D, f + ".json"), "rb") as fh:
            body = fh.read()
        if route == "config":  # the recorded answer port belongs to the dead bot: answer on this port instead
            c = json.loads(body)
            c["answerPort"] = PORT
            body = json.dumps(c).encode()
        self.reply(200, body)


class S(socketserver.ThreadingMixIn, http.server.HTTPServer):
    daemon_threads = True


S(("127.0.0.1", PORT), H).serve_forever()
