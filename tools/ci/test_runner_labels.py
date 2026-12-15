import io
import os
import sys
import tempfile
import unittest
from contextlib import redirect_stdout

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import runner_labels  # noqa: E402

REPO = os.path.abspath(os.path.join(HERE, "..", ".."))

CLEAN = "name: x\non: [push]\njobs:\n  a:\n    runs-on: ubuntu-latest\n    steps:\n      - run: echo hi\n"
REL = "name: r\njobs:\n  build:\n    runs-on: ubuntu-latest\n  ui-mac:\n    runs-on: [self-hosted, labmac]\n  later:\n    runs-on: macos-15\n"


class T(unittest.TestCase):
    def run_tree(self, files):
        with tempfile.TemporaryDirectory() as d:
            wf = os.path.join(d, ".github", "workflows")
            os.makedirs(wf)
            for k, v in files.items():
                with open(os.path.join(wf, k), "w") as f:
                    f.write(v)
            buf = io.StringIO()
            with redirect_stdout(buf):
                rc = runner_labels.main(["--root", d])
            return rc, buf.getvalue()

    def test_clean(self):
        rc, out = self.run_tree({"ci.yml": CLEAN})
        self.assertEqual(rc, 0)
        self.assertTrue(out.startswith("ok"))

    def test_labmac_in_ci(self):
        rc, out = self.run_tree({"ci.yml": CLEAN.replace("ubuntu-latest", "[self-hosted, labmac]")})
        self.assertEqual(rc, 1)
        self.assertIn("ci.yml:5:", out)

    def test_labmac_in_matrix(self):
        y = "jobs:\n  a:\n    strategy:\n      matrix:\n        os: [ubuntu-latest, 'LabMac']\n    runs-on: ${{ matrix.os }}\n"
        rc, out = self.run_tree({"desktop-app.yml": y})
        self.assertEqual(rc, 1)
        self.assertIn("desktop-app.yml:5:", out)

    def test_self_hosted_in_desktop_app(self):
        rc, _ = self.run_tree({"desktop-app.yml": "jobs:\n  a:\n    runs-on: self-hosted\n"})
        self.assertEqual(rc, 1)

    def test_labmac_other_release_job(self):
        rc, out = self.run_tree({"didle-release.yml": REL.replace("macos-15", "labmac")})
        self.assertEqual(rc, 1)
        self.assertIn("job later", out)
        self.assertNotIn(":6:", out)

    def test_only_ui_mac_passes(self):
        rc, _ = self.run_tree({"didle-release.yml": REL, "ci.yml": CLEAN})
        self.assertEqual(rc, 0)

    def test_hosted_macos_name_passes(self):
        rc, _ = self.run_tree({"ci.yml": CLEAN.replace("ubuntu-latest", "macos-15")})
        self.assertEqual(rc, 0)
        rc, _ = self.run_tree({"ci.yml": CLEAN.replace("ubuntu-latest", "macos-latest")})
        self.assertEqual(rc, 0)

    def test_bare_macos_fails(self):
        rc, out = self.run_tree({"ci.yml": CLEAN.replace("ubuntu-latest", "macOS")})
        self.assertEqual(rc, 1)
        self.assertIn("ci.yml:5:", out)

    def test_self_hosted_arm64_fails(self):
        rc, out = self.run_tree({"ci.yml": CLEAN.replace("ubuntu-latest", "[self-hosted, ARM64]")})
        self.assertEqual(rc, 1)
        self.assertIn("ARM64", out)

    def test_bare_arm64_in_matrix_fails(self):
        y = "jobs:\n  a:\n    strategy:\n      matrix:\n        os: [ubuntu-latest, arm64]\n    runs-on: ${{ matrix.os }}\n"
        rc, _ = self.run_tree({"desktop-app.yml": y})
        self.assertEqual(rc, 1)

    def test_bare_macos_ok_in_ui_mac(self):
        rc, _ = self.run_tree({"didle-release.yml": REL.replace("labmac", "labmac, macOS")})
        self.assertEqual(rc, 0)

    def test_comment_ignored(self):
        rc, _ = self.run_tree({"ci.yml": "# labmac self-hosted\n" + CLEAN.replace("echo hi", "echo hi # labmac")})
        self.assertEqual(rc, 0)

    def test_quoted_hash_not_comment(self):
        rc, _ = self.run_tree({"ci.yml": CLEAN.replace("echo hi", "echo '#' labmac")})
        self.assertEqual(rc, 1)

    def test_expression_in_runs_on(self):
        rc, out = self.run_tree({"ci.yml": CLEAN.replace("ubuntu-latest", "${{ inputs.runner }}")})
        self.assertEqual(rc, 1)
        self.assertIn("runs-on expression", out)

    def test_matrix_os_ok(self):
        rc, _ = self.run_tree({"ci.yml": CLEAN.replace("ubuntu-latest", "${{ matrix.os }}")})
        self.assertEqual(rc, 0)

    def test_runs_on_mapping_block(self):
        for body in ("group: lab", "labels: [x]"):
            rc, out = self.run_tree({"ci.yml": "jobs:\n  a:\n    runs-on:\n      %s\n" % body})
            self.assertEqual(rc, 1, body)
            self.assertIn("mapping form", out)

    def test_runs_on_mapping_flow(self):
        rc, out = self.run_tree({"ci.yml": "jobs:\n  a:\n    runs-on: {group: lab}\n"})
        self.assertEqual(rc, 1)
        self.assertIn("mapping form", out)

    def test_runs_on_block_list_ok(self):
        rc, _ = self.run_tree({"ci.yml": "jobs:\n  a:\n    runs-on:\n      - ubuntu-latest\n"})
        self.assertEqual(rc, 0)

    def test_matrix_expression(self):
        for body in ("os: ${{ fromJSON(vars.X) }}", "include: ${{ fromJson(secrets.Y) }}"):
            y = "jobs:\n  a:\n    strategy:\n      matrix:\n        %s\n    runs-on: ${{ matrix.os }}\n" % body
            rc, out = self.run_tree({"ci.yml": y})
            self.assertEqual(rc, 1, body)
            self.assertIn("dynamic value", out)

    def test_runs_on_vars(self):
        rc, out = self.run_tree({"ci.yml": "jobs:\n  a:\n    runs-on: ${{ vars.R }}\n"})
        self.assertEqual(rc, 1)

    def test_ui_mac_exempt_from_new_rules(self):
        y = "jobs:\n  ui-mac:\n    strategy:\n      matrix:\n        os: ${{ fromJSON(vars.X) }}\n    runs-on:\n      group: lab\n"
        rc, _ = self.run_tree({"didle-release.yml": y})
        self.assertEqual(rc, 0)

    def test_step_vars_outside_strategy_ok(self):
        rc, _ = self.run_tree({"ci.yml": CLEAN.replace("echo hi", "echo ${{ vars.X }}")})
        self.assertEqual(rc, 0)

    def test_real_workflows(self):
        buf = io.StringIO()
        with redirect_stdout(buf):
            rc = runner_labels.main(["--root", REPO])
        self.assertEqual(rc, 0, buf.getvalue())


if __name__ == "__main__":
    unittest.main()
