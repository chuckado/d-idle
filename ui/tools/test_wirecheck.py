#!/usr/bin/env python3
"""Self-test of wirecheck.py: python3 -I ui/tools/test_wirecheck.py (stdlib only, temp dirs)."""
import contextlib, importlib.util, io, json, os, tempfile, unittest

HERE = os.path.dirname(os.path.abspath(__file__))
spec = importlib.util.spec_from_file_location("wirecheck", os.path.join(HERE, "wirecheck.py"))
wc = importlib.util.module_from_spec(spec)
spec.loader.exec_module(wc)


class T(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.TemporaryDirectory()
        self.fx = os.path.join(self.d.name, "fx")
        self.gd = os.path.join(self.d.name, "gd")
        os.mkdir(self.fx)
        os.mkdir(self.gd)
        self.known = os.path.join(self.d.name, "known.txt")

    def tearDown(self):
        self.d.cleanup()

    def put(self, name, body, golden=None):
        with open(os.path.join(self.fx, name + ".json"), "w") as h:
            json.dump(body, h)
        if golden is not None:
            with open(os.path.join(self.gd, name + ".shape"), "w") as h:
                h.write("\n".join(golden) + "\n")

    def run_main(self, *extra):
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            rc = wc.main(["wirecheck", "--fixtures", self.fx, "--goldens", self.gd, "--known", self.known, *extra])
        return rc, out.getvalue()

    def mapped(self, *names):
        for n in names:
            wc.MAP[n] = (n,)

    def test_ok_and_counts(self):
        self.put("a_real", {"x": 1, "l": [{"y": "s"}]}, [":object", ".x:number", ".l:array", ".l[]:object", ".l[].y:string"])
        self.put("b_real", {"x": 1})
        self.mapped("a_real")
        rc, out = self.run_main()
        self.assertEqual(rc, 0, out)
        self.assertIn("1 pinned, 1 UNPINNED", out)
        self.assertIn("UNPINNED b_real", out)

    def test_missing_path_fails_naming_all_three(self):
        self.put("a_real", {"x": 1, "extra": True}, [":object", ".x:number"])
        self.mapped("a_real")
        rc, out = self.run_main()
        self.assertEqual(rc, 1)
        self.assertIn("a_real.json", out)
        self.assertIn(".extra:bool", out)
        self.assertIn("a_real.shape", out)

    def test_null_golden_covers_any_type(self):
        self.put("a_real", {"x": 1}, [":object", ".x:null"])
        self.mapped("a_real")
        self.assertEqual(self.run_main()[0], 0)

    def test_known_gap_ratchet(self):
        self.put("a_real", {"x": 1, "extra": True}, [":object", ".x:number"])
        self.mapped("a_real")
        self.assertEqual(self.run_main("--write-known")[0], 0)
        rc, out = self.run_main()
        self.assertEqual(rc, 0, out)
        self.assertIn("1 known gaps", out)
        self.put("a_real", {"x": 1, "extra": True, "more": 2}, [":object", ".x:number"])
        rc, out = self.run_main()
        self.assertEqual(rc, 1)
        self.assertIn(".more:number", out)

    def test_key_with_space_is_one_path(self):
        body = {"sealed": {"not immune": "x"}}
        self.put("a_real", body, [":object", ".sealed:object", ".sealed.not immune:string"])
        self.mapped("a_real")
        self.assertEqual(self.run_main()[0], 0)

    def test_key_with_space_missing_fails(self):
        body = {"sealed": {"not immune": "x"}}
        self.put("a_real", body, [":object", ".sealed:object"])
        self.mapped("a_real")
        rc, out = self.run_main()
        self.assertEqual(rc, 1)
        self.assertIn(".sealed.not immune:string", out)


if __name__ == "__main__":
    unittest.main()
