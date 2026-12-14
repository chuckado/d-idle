import hashlib, io, os, subprocess, sys, tarfile, tempfile, unittest

HERE = os.path.dirname(os.path.abspath(__file__))
SCRIPT = os.path.join(HERE, "verify_pubcache.py")


def targz(files):
    b = io.BytesIO()
    with tarfile.open(fileobj=b, mode="w:gz") as t:
        for n, c in files.items():
            i = tarfile.TarInfo(n)
            i.size = len(c)
            t.addfile(i, io.BytesIO(c))
    return b.getvalue()


class VerifyTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        r = self.tmp.name
        self.arc = os.path.join(r, "arc")
        os.makedirs(self.arc)
        files = {"pubspec.yaml": b"name: foo\n", "lib/foo.dart": b"int x = 1;\n"}
        data = targz(files)
        h = hashlib.sha256(data).hexdigest()
        open(os.path.join(self.arc, "foo-1.0.0.tar.gz"), "wb").write(data)
        self.lock = os.path.join(r, "pubspec.lock")
        open(self.lock, "w").write(
            "packages:\n  flutter:\n    dependency: direct main\n    description: flutter\n    source: sdk\n    version: \"0.0.0\"\n"
            "  foo:\n    dependency: direct main\n    description:\n      name: foo\n      sha256: %s\n"
            "      url: \"https://pub.dev\"\n    source: hosted\n    version: \"1.0.0\"\nsdks:\n  dart: \">=3.0.0\"\n" % h)
        self.cache = os.path.join(r, "cache")
        pd = os.path.join(self.cache, "hosted", "pub.dev", "foo-1.0.0", "lib")
        os.makedirs(pd)
        os.makedirs(os.path.join(self.cache, "hosted-hashes", "pub.dev"))
        for n, c in files.items():
            open(os.path.join(self.cache, "hosted", "pub.dev", "foo-1.0.0", n), "wb").write(c)
        open(os.path.join(self.cache, "hosted-hashes", "pub.dev", "foo-1.0.0.sha256"), "w").write(h)
        self.man = os.path.join(r, "m.json")

    def tearDown(self):
        self.tmp.cleanup()

    def run_v(self):
        return subprocess.run([sys.executable, "-I", SCRIPT, "verify", "--lock", self.lock, "--cache", self.cache,
                               "--archive-dir", self.arc, "--manifest", self.man], capture_output=True, text=True)

    def test_ok(self):
        r = self.run_v()
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("foo 1.0.0", open(self.man).read())

    def test_tampered_file(self):
        open(os.path.join(self.cache, "hosted", "pub.dev", "foo-1.0.0", "lib", "foo.dart"), "ab").write(b"evil();")
        r = self.run_v()
        self.assertEqual(r.returncode, 1)
        self.assertIn("differs", r.stderr)
        self.assertFalse(os.path.exists(self.man))

    def test_extra_file_and_extra_package(self):
        open(os.path.join(self.cache, "hosted", "pub.dev", "foo-1.0.0", "extra.dart"), "w").write("x")
        os.makedirs(os.path.join(self.cache, "hosted", "pub.dev", "bar-2.0.0"))
        r = self.run_v()
        self.assertEqual(r.returncode, 1)
        self.assertIn("extra file", r.stderr)
        self.assertIn("bar-2.0.0", r.stderr)

    def test_bad_hash_file(self):
        open(os.path.join(self.cache, "hosted-hashes", "pub.dev", "foo-1.0.0.sha256"), "w").write("0" * 64)
        self.assertEqual(self.run_v().returncode, 1)


if __name__ == "__main__":
    unittest.main()
