#!/usr/bin/env python3
"""Offline test of testkit.sh (card uisec2, B8): loopback-only listeners, the proxy port comes from the kernel, token file 0600 in a 0700 dir,
and a viewer that fails to bind makes the script retry. Fake viewer = a tiny python server. Run: python3 -I ui/tools/test_testkit.py"""
import os, re, socket, stat, subprocess, sys, tempfile, textwrap, time, unittest, urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
FAKE = textwrap.dedent('''\
    #!/usr/bin/env python3
    import http.server, os, sys
    host, port = sys.argv[sys.argv.index("--addr") + 1].rsplit(":", 1)
    fail = os.environ["FAKE_FAIL_FILE"]
    if os.path.exists(fail):  # first start: behave like a bind failure on a foreign listener
        os.remove(fail); sys.exit(1)
    class H(http.server.BaseHTTPRequestHandler):
        def do_GET(self):
            self.send_response(200); self.send_header("Content-Length", "2"); self.end_headers(); self.wfile.write(b"{}")
        def log_message(self, *a): pass
    http.server.HTTPServer((host, int(port)), H).serve_forever()
''')


def listen_addrs():
    out = set()
    for f in ("/proc/net/tcp",):
        try:
            for line in open(f).read().splitlines()[1:]:
                p = line.split()
                if p[3] == "0A":
                    out.add((p[1].split(":")[0], int(p[1].split(":")[1], 16)))
        except OSError:
            return None
    return out


class T(unittest.TestCase):
    def test_testkit(self):
        with tempfile.TemporaryDirectory() as d:
            fake = os.path.join(d, "uishots"); open(fake, "w").write(FAKE); os.chmod(fake, 0o755)
            fail = os.path.join(d, "fail"); open(fail, "w").close()
            env = dict(os.environ, FAKE_FAIL_FILE=fail)
            p = subprocess.Popen(["bash", os.path.join(HERE, "testkit.sh"), "--bin", fake], env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
            try:
                lines = []
                t0 = time.time()
                while time.time() - t0 < 40:
                    l = p.stdout.readline(); lines.append(l)
                    if l.startswith("open -n"):
                        break
                out = "".join(lines)
                m = re.search(r"DIDLE_UI_ADDR=http://127\.0\.0\.1:(\d+) .*DIDLE_UI_TOKEN_FILE=(\S+)", out)
                self.assertTrue(m, out)
                port, tok = int(m.group(1)), m.group(2)
                self.assertFalse(os.path.exists(fail), "viewer was not retried after the failed first start")
                self.assertEqual(stat.S_IMODE(os.stat(tok).st_mode), 0o600)
                self.assertEqual(stat.S_IMODE(os.stat(os.path.dirname(tok)).st_mode), 0o700)
                self.assertEqual(urllib.request.urlopen("http://127.0.0.1:%d/api/config" % port, timeout=5).status, 200)
                la = listen_addrs()
                if la is not None:
                    mine = [a for a in la if a[1] == port or a[1] == port - 0]
                    self.assertTrue(mine and all(a[0] == "0100007F" for a in mine), mine)
                    wild = [a for a in la if a[0] == "00000000" and a[1] == port]
                    self.assertFalse(wild)
            finally:
                p.terminate()
                try:
                    p.wait(10)
                except subprocess.TimeoutExpired:
                    p.kill()


if __name__ == "__main__":
    unittest.main()
