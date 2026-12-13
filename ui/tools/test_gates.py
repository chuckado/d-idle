import json, os, re, subprocess, sys, tempfile, unittest
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import gates_lib as g

def m(fc, uc, rss, ac=50.0):
    return {"results": [{"scenario": "focused", "cpu_pct_of_one_core": fc, "rss_mb": rss},
                        {"scenario": "unfocused", "cpu_pct_of_one_core": uc, "rss_mb": rss},
                        {"scenario": "active", "cpu_pct_of_one_core": ac, "rss_mb": rss}]}

def st(rows, name):
    return [r[1] for r in rows if r[0] == name][0]

class Measure(unittest.TestCase):
    def test_pass(self):
        r = g.eval_measure(m(1, 2, 120))
        self.assertEqual([x[1] for x in r], ["PASS", "PASS", "PASS", "INFO"])
    def test_boundaries(self):
        self.assertEqual(st(g.eval_measure(m(10.0, 0, 100)), "cpu focused [live]"), "PASS")
        self.assertEqual(st(g.eval_measure(m(10.01, 0, 100)), "cpu focused [live]"), "FAIL")
        self.assertEqual(st(g.eval_measure(m(0, 10.01, 100)), "cpu unfocused [live]"), "FAIL")
        self.assertEqual(st(g.eval_measure(m(0, 0, 250.0)), "rss [live]"), "PASS")
        self.assertEqual(st(g.eval_measure(m(0, 0, 250.1)), "rss [live]"), "FAIL")
    def test_active_never_fails(self):
        r = g.eval_measure(m(1, 1, 100, ac=99.0))
        self.assertEqual(st(r, "cpu active (info)"), "INFO")
        self.assertEqual(g.table(r)[1], 0)
    def test_missing_scenario_fails(self):
        r = g.eval_measure({"results": [{"scenario": "focused", "cpu_pct_of_one_core": 1, "rss_mb": 1}]})
        self.assertEqual(st(r, "cpu unfocused [live]"), "FAIL")
        self.assertEqual(g.table(g.eval_measure({"results": []}))[1], 1)
    def test_every_section_is_gated(self):
        res = [{"scenario": sc, "section": sec, "cpu_pct_of_one_core": 1, "rss_mb": 100}
               for sec in g.SECTIONS for sc in ("focused", "unfocused")]
        r = g.eval_measure({"results": res}, g.SECTIONS)
        self.assertEqual(g.table(r)[1], 0)
        self.assertEqual(len([x for x in r if x[0].startswith("cpu focused")]), len(g.SECTIONS))
    def test_one_slow_section_fails(self):
        res = [{"scenario": sc, "section": sec, "cpu_pct_of_one_core": 1, "rss_mb": 100}
               for sec in g.SECTIONS for sc in ("focused", "unfocused")]
        res[4]["cpu_pct_of_one_core"] = 12  # quests focused
        r = g.eval_measure({"results": res}, g.SECTIONS)
        self.assertEqual(st(r, "cpu focused [quests]"), "FAIL")
        self.assertEqual(g.table(r)[1], 1)
        res[4]["cpu_pct_of_one_core"], res[5]["rss_mb"] = 1, 300
        self.assertEqual(st(g.eval_measure({"results": res}, g.SECTIONS), "rss [quests]"), "FAIL")
    def test_section_that_did_not_run_fails(self):
        res = [{"scenario": sc, "section": "live", "cpu_pct_of_one_core": 1, "rss_mb": 100} for sc in ("focused", "unfocused")]
        r = g.eval_measure({"results": res}, g.SECTIONS)
        self.assertEqual(st(r, "cpu focused [journal]"), "FAIL")
        self.assertEqual(st(r, "rss [settings]"), "FAIL")
        self.assertEqual(g.table(r)[1], 1)
    def test_sections_match_the_app(self):
        src = open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "lib", "panels", "shell.dart")).read()
        ids = re.findall(r"Section\('(\w+)', '", src)
        self.assertEqual(tuple(ids), g.SECTIONS)
    def test_exit_code(self):
        self.assertEqual(g.table(g.eval_measure(m(1, 1, 300)))[1], 1)
        self.assertEqual(g.table(g.eval_measure(m(1, 1, 100)))[1], 0)

def img(w, h, f):
    return g.write_png(w, h, bytes(c for y in range(h) for x in range(w) for c in f(x, y)))

class Pixel(unittest.TestCase):
    def test_identical_and_levels(self):
        a = img(10, 10, lambda x, y: (100, 100, 100))
        self.assertEqual(g.diff_pct(a, a), {0: 0.0, 2: 0.0, 10: 0.0})
        b = img(10, 10, lambda x, y: (100, 100, 105) if x < 5 else (100, 100, 100))  # half of the pixels off by 5
        p = g.diff_pct(a, b)
        self.assertEqual((p[0], p[2], p[10]), (50.0, 50.0, 0.0))
        c = img(10, 10, lambda x, y: (100, 100, 100 + (1 if y == 0 else 0)))
        self.assertEqual(g.diff_pct(a, c)[0], 10.0)
        self.assertEqual(g.diff_pct(a, c)[2], 0.0)
    def test_size_mismatch(self):
        with self.assertRaises(ValueError):
            g.diff_pct(img(2, 2, lambda x, y: (0, 0, 0)), img(3, 2, lambda x, y: (0, 0, 0)))
    def test_tolerance_gate(self):
        p = {0: 5.0, 2: 3.0, 10: 1.0}
        self.assertEqual(g.eval_pixel("a", p, None, None)[1], "INFO")
        self.assertEqual(g.eval_pixel("a", p, 2, 3.0)[1], "PASS")
        self.assertEqual(g.eval_pixel("a", p, 2, 2.99)[1], "FAIL")
        self.assertEqual(g.eval_pixel("a", p, 10, 2.0)[1], "PASS")
    def test_conf(self):
        self.assertEqual(g.read_conf("# x\na=\nb = 3 # c\n"), {"a": None, "b": "3"})
    def test_cli_exit(self):
        d = tempfile.mkdtemp()
        mp = os.path.join(d, "m.json")
        json.dump(m(1, 1, 300), open(mp, "w"))
        cli = os.path.join(os.path.dirname(os.path.abspath(__file__)), "gates_cli.py")
        r = subprocess.run([sys.executable, cli, "table", "--sections", "live", "--measure", mp], capture_output=True, text=True)
        self.assertEqual(r.returncode, 1, r.stdout)
        json.dump(m(1, 1, 100), open(mp, "w"))
        r = subprocess.run([sys.executable, cli, "table", "--sections", "live", "--measure", mp, "--pre", "static=FAIL:analyze"], capture_output=True, text=True)
        self.assertEqual(r.returncode, 1, r.stdout)
        r = subprocess.run([sys.executable, cli, "table", "--sections", "live", "--measure", mp, "--pre", "static=PASS:ok"], capture_output=True, text=True)
        self.assertEqual(r.returncode, 0, r.stdout)
    def test_bless_refused_in_ci(self):
        cli = os.path.join(os.path.dirname(os.path.abspath(__file__)), "gates_cli.py")
        r = subprocess.run([sys.executable, cli, "bless", "/nonexistent", "/tmp/x"], capture_output=True, env={**os.environ, "CI": "1"})
        self.assertEqual(r.returncode, 2)

class UiGatesScript(unittest.TestCase):
    def run_with(self, fail):
        d = tempfile.mkdtemp()
        for t in ("flutter", "dart"):
            p = os.path.join(d, t)
            open(p, "w").write('#!/bin/sh\n[ "$*" = "%s" ] && exit 1\nexit 0\n' % fail)
            os.chmod(p, 0o755)
        sh = os.path.join(os.path.dirname(os.path.abspath(__file__)), "../../tools/ci/ui-gates.sh")
        return subprocess.run([sh], capture_output=True, text=True, env={**os.environ, "PATH": d + ":" + os.environ["PATH"]})
    def test_pass(self):
        self.assertEqual(self.run_with("none").returncode, 0)
    def test_seeded_failure(self):
        for f in ("analyze", "test", "format --set-exit-if-changed .", "pub get --enforce-lockfile"):
            r = self.run_with(f)
            self.assertEqual(r.returncode, 1, f)
            self.assertIn("FAIL", r.stdout)

if __name__ == "__main__":
    unittest.main()
