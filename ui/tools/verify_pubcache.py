#!/usr/bin/env python3
"""Verify a release build's private pub cache against ui/pubspec.lock (stdlib only, Python 3.9 ok).

  verify_pubcache.py verify --lock pubspec.lock --cache DIR [--manifest OUT.json] [--archive-dir D]

Per hosted package (https://pub.dev) in the lock, all must hold or the exit code is 1 (fail closed):
  1. DIR/hosted/pub.dev/<name>-<version> exists;
  2. DIR/hosted-hashes/pub.dev/<name>-<version>.sha256, which pub writes, equals the lock's sha256;
  3. the archive (downloaded from pub.dev, or D/<name>-<version>.tar.gz when --archive-dir is given) hashes to the lock's sha256;
  4. every file of the archive is byte-identical in the extracted package dir, and the dir holds no extra file;
  5. the cache holds no hosted package dir that the lock does not list.
Not verified: sdk packages (the Flutter SDK dir, checked separately by mac.sh), the SDK's own bin/cache, CocoaPods, pub.dev itself
(a lock hash is only as good as the lock). A git, path or non-pub.dev source in the lock is an error, not a skip.
The manifest records the lock's sha256 and the sorted resolved package list.
"""
import argparse, hashlib, io, json, os, re, sys, tarfile, urllib.request

HOST = "https://pub.dev"


def parse_lock(text):
    """Minimal reader of the pub lock layout: name at 2 spaces, keys at 4, description keys at 6."""
    pk, cur, in_desc = {}, None, False
    started = False
    for line in text.splitlines():
        if line.startswith("packages:"):
            started = True
            continue
        if not started or not line.strip() or line.lstrip().startswith("#"):
            continue
        if not line.startswith(" "):
            started = False
            continue
        ind = len(line) - len(line.lstrip())
        m = re.match(r"\s*([^:]+):\s*(.*)$", line)
        if not m:
            continue
        k, v = m.group(1), m.group(2).strip().strip('"')
        if ind == 2:
            cur = pk.setdefault(k, {"desc": {}})
            in_desc = False
        elif ind == 4 and cur is not None:
            in_desc = k == "description"
            if not in_desc:
                cur[k] = v
        elif ind == 6 and cur is not None and in_desc:
            cur["desc"][k] = v
    return pk


def sha(b):
    return hashlib.sha256(b).hexdigest()


def fetch(name, ver, archive_dir):
    fn = "%s-%s.tar.gz" % (name, ver)
    if archive_dir:
        with open(os.path.join(archive_dir, fn), "rb") as f:
            return f.read()
    with urllib.request.urlopen("%s/api/archives/%s" % (HOST, fn), timeout=60) as r:
        return r.read()


def read_dir(root):
    out = {}
    for d, _, fs in os.walk(root):
        for f in fs:
            p = os.path.join(d, f)
            rel = os.path.relpath(p, root).replace(os.sep, "/")
            if os.path.islink(p):
                out[rel] = None  # a symlink is never in a pub archive we accept
            else:
                with open(p, "rb") as fh:
                    out[rel] = fh.read()
    return out


def verify(lock_path, cache, archive_dir):
    errs = []
    with open(lock_path, "rb") as f:
        raw = f.read()
    pk = parse_lock(raw.decode())
    want = set()
    resolved = []
    for name, p in sorted(pk.items()):
        src, ver = p.get("source"), p.get("version")
        if src == "sdk":
            resolved.append("%s %s sdk" % (name, ver))
            continue
        d = p["desc"]
        if src != "hosted" or d.get("url") != HOST or not re.fullmatch(r"[0-9a-f]{64}", d.get("sha256", "")):
            errs.append("%s: source %r url %r not a hashed pub.dev package" % (name, src, d.get("url")))
            continue
        key = "%s-%s" % (name, ver)
        want.add(key)
        resolved.append("%s %s %s" % (name, ver, d["sha256"]))
        pdir = os.path.join(cache, "hosted", "pub.dev", key)
        hfile = os.path.join(cache, "hosted-hashes", "pub.dev", key + ".sha256")
        if not os.path.isdir(pdir):
            errs.append(key + ": not in cache")
            continue
        try:
            with open(hfile) as f:
                if f.read().strip() != d["sha256"]:
                    errs.append(key + ": hosted-hashes file differs from lock")
        except OSError:
            errs.append(key + ": no hosted-hashes file")
        try:
            arc = fetch(name, ver, archive_dir)
        except Exception as e:  # network or missing archive: cannot verify, so fail
            errs.append("%s: archive unavailable (%s)" % (key, e))
            continue
        if sha(arc) != d["sha256"]:
            errs.append(key + ": archive sha256 differs from lock")
            continue
        have = read_dir(pdir)
        seen = set()
        with tarfile.open(fileobj=io.BytesIO(arc), mode="r:gz") as t:
            for m in t.getmembers():
                if not m.isfile():
                    continue
                n = m.name[2:] if m.name.startswith("./") else m.name
                seen.add(n)
                if have.get(n) != t.extractfile(m).read():
                    errs.append("%s: %s missing or differs" % (key, n))
        for n in sorted(set(have) - seen):
            errs.append("%s: extra file %s" % (key, n))
    hosted = os.path.join(cache, "hosted", "pub.dev")
    if os.path.isdir(hosted):
        for n in sorted(os.listdir(hosted)):
            if n not in want and n != ".cache":  # .cache is pub's own version-listing cache
                errs.append(n + ": in cache, not in lock")
    return errs, {"lockSha256": sha(raw), "packages": resolved}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("cmd", choices=["verify"])
    ap.add_argument("--lock", required=True)
    ap.add_argument("--cache", required=True)
    ap.add_argument("--manifest")
    ap.add_argument("--archive-dir")
    a = ap.parse_args()
    errs, man = verify(a.lock, a.cache, a.archive_dir)
    for e in errs:
        print("PUBCACHE MISMATCH: " + e, file=sys.stderr)
    if errs:
        sys.exit(1)
    if a.manifest:
        with open(a.manifest, "w") as f:
            json.dump(man, f, indent=1)
            f.write("\n")
    print("pub cache verified: %d packages, lock sha256 %s" % (len(man["packages"]), man["lockSha256"]))


if __name__ == "__main__":
    main()
