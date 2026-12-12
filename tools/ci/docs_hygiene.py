#!/usr/bin/env python3
"""Docs hygiene check (docs/process/docs-hygiene.md). Stdlib only, no network.

  python3 -I tools/ci/docs_hygiene.py [--root DIR] [--today YYYY-MM-DD] [--generated auto|yes|no] [--no-knobs]

FAIL (exit 1)
  1. a relative link in docs/**/*.md or the root README.md points to a missing file or a missing heading anchor
     (code fences and inline code are ignored, URLs and the literal `...` placeholder are skipped;
     exceptions live in tools/ci/docs_hygiene_allow.txt, one `path | target | reason` per line, none by default);
  2. a `> status:` banner links (markdown link) to a doc that does not exist (backticked names in banner prose are history, not pointers);
  3. a generated block is stale against its generator's own check: docs/INDEX.md (tools/cleanup/build_index.py --check),
     docs/plan/STATUS.md (tools/backlog/status.py status), docs/knobs.md (go test ./tools/knobdump). docs/BACKLOG.md has
     no check mode (lines are appended at merge, tools/sharedgen), so it is not compared. These blocks are rewritten by the
     merge step, so the check runs on main (a push to main in CI) only; on agent/* branches and the merge preview (detached HEAD) it is skipped (--generated yes forces it).
WARN (exit 0, listed)
  4. a data/darklaunch row of status dark or trial whose review_by is before today;
  5. a doc under docs/ (not docs/archive) with no inbound link or path mention, untouched for 30 days.
"""
import argparse
import datetime
import json
import os
import re
import subprocess
import sys

FENCE_OPEN = re.compile(r"^\s*(`{3,}|~{3,})")
INLINE = re.compile(r"`[^`\n]*`")
LINK = re.compile(r"(?<!\!)\[[^\]\n]*\]\(\s*<?([^)\s>]+)>?(?:\s+\"[^\"]*\")?\s*\)|!\[[^\]\n]*\]\(\s*<?([^)\s>]+)>?")
SCHEME = re.compile(r"^[a-zA-Z][a-zA-Z0-9+.-]*:")
HEAD = re.compile(r"^ {0,3}(#{1,6})\s+(.*?)\s*#*\s*$")
HTML_ID = re.compile(r"""<a\s[^>]*?(?:name|id)=["']([^"']+)["']""", re.I)
ALLOW_FILE = "tools/ci/docs_hygiene_allow.txt"


def git(root, *a):
    return subprocess.run(["git", "-C", root] + list(a), capture_output=True, text=True).stdout


def strip_fences(text):
    out, fence = [], None
    for ln in text.split("\n"):
        m = FENCE_OPEN.match(ln)
        if fence is None:
            if m:
                fence = m.group(1)
                continue
            out.append(ln)
        elif m and m.group(1)[0] == fence[0] and len(m.group(1)) >= len(fence) and not ln.strip().strip(fence[0]):
            fence = None
    return "\n".join(out)


def strip_code(text):
    return INLINE.sub("", strip_fences(text))


def slug(h):
    h = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", h)
    h = INLINE.sub(lambda m: m.group(0)[1:-1], h)
    h = h.strip().lower()
    h = re.sub(r"[^\w\- ]", "", h, flags=re.U)
    return h.replace(" ", "-")


class Docs:
    def __init__(self, root):
        self.root = root
        self.files = [f for f in git(root, "ls-files", "-z", "*.md").split("\0") if f and os.path.exists(os.path.join(root, f))]
        self.fileset = set(self.files)
        self.text = {}
        self._anchors = {}

    def read(self, f):
        if f not in self.text:
            with open(os.path.join(self.root, f), encoding="utf-8", errors="replace") as fh:
                self.text[f] = fh.read()
        return self.text[f]

    def anchors(self, f):
        if f not in self._anchors:
            raw = self.read(f)
            out, seen = set(), {}
            body = strip_fences(raw)
            for ln in body.split("\n"):
                m = HEAD.match(ln)
                if m:
                    s = slug(m.group(2))
                    n = seen.get(s, 0)
                    seen[s] = n + 1
                    out.add(s if n == 0 else "%s-%d" % (s, n))
            out.update(HTML_ID.findall(raw))
            self._anchors[f] = out
        return self._anchors[f]

    def exists(self, rel):
        return os.path.exists(os.path.join(self.root, rel))


def in_scope(f):
    return f.startswith("docs/") or f == "README.md"


def load_allow(root):
    allow = {}
    p = os.path.join(root, ALLOW_FILE)
    if os.path.exists(p):
        with open(p, encoding="utf-8") as fh:
            lines = fh.read().split("\n")
        for ln in lines:
            ln = ln.strip()
            if not ln or ln.startswith("#"):
                continue
            parts = [x.strip() for x in ln.split("|")]
            if len(parts) != 3 or not all(parts):
                allow.setdefault("__bad__", []).append(ln)
                continue
            allow[(parts[0], parts[1])] = parts[2]
    return allow


def resolve(f, target):
    """Return (repo-relative path or None, anchor or None)."""
    path, _, anc = target.partition("#")
    if not path:
        return f, anc
    path = path.split("?")[0]
    if path.startswith("/"):
        return None, None  # site-absolute: not a repo path we can judge
    return os.path.normpath(os.path.join(os.path.dirname(f), path)), anc


def check_links(d, allow, fails, inbound):
    for f in d.files:
        if not in_scope(f):
            continue
        text = d.read(f)
        body = strip_code(text)
        banner_lines = set()
        for ln in body.split("\n"):
            if ln.lstrip().startswith("> status:"):
                banner_lines.add(ln)
        for ln in body.split("\n"):
            is_banner = ln in banner_lines
            for m in LINK.finditer(ln):
                t = (m.group(1) or m.group(2) or "").strip()
                if not t or t == "..." or t.startswith("...") or SCHEME.match(t) or t.startswith("//"):
                    continue
                if (f, t) in allow:
                    continue
                rel, anc = resolve(f, t)
                if rel is None:
                    continue
                if rel.startswith(".."):
                    continue  # leaves the repo (private sibling checkouts)
                if not d.exists(rel):
                    fails.append(("banner" if is_banner else "link", f, "%s -> missing file %s" % (t, rel)))
                    continue
                inbound.setdefault(rel, set()).add(f)
                if is_banner:
                    continue
                if anc and rel.endswith(".md") and rel in d.fileset:
                    if anc.lower() not in {a.lower() for a in d.anchors(rel)} and not re.match(r"^L\d", anc):
                        fails.append(("link", f, "%s -> missing anchor #%s in %s" % (t, anc, rel)))


def check_generated(root, d, mode, branch, fails, run_knobs):
    on_main = branch == "main" or (not branch and os.environ.get("GITHUB_REF_NAME") == "main")
    if mode == "no" or (mode == "auto" and not on_main):
        return "skipped (branch %s, not main: the merge step regenerates these)" % (branch or "detached")
    idx = os.path.join(root, "tools/cleanup/build_index.py")
    if os.path.exists(idx) and os.path.exists(os.path.join(root, "docs/INDEX.md")):
        r = subprocess.run([sys.executable, "-I", idx, "--check"], cwd=root, capture_output=True, text=True)
        if r.returncode:
            fails.append(("stale", "docs/INDEX.md", "differs from `python3 -I tools/cleanup/build_index.py` (rewrite with it)"))
    st = os.path.join(root, "tools/backlog/status.py")
    sp = os.path.join(root, "docs/plan/STATUS.md")
    if os.path.exists(st) and os.path.exists(sp):
        r = subprocess.run([sys.executable, "-I", st, "status"], cwd=root, capture_output=True, text=True)
        with open(sp, encoding="utf-8") as fh:
            cur = fh.read()
        i = cur.find("<!-- statusgen:begin")
        j = cur.find("<!-- statusgen:end -->")
        if r.returncode == 0 and i >= 0 and j > i:
            if cur[i:j + len("<!-- statusgen:end -->")].strip() != r.stdout.strip():
                fails.append(("stale", "docs/plan/STATUS.md", "generated block differs from `python3 -I tools/backlog/status.py status`"))
        elif r.returncode:
            fails.append(("stale", "docs/plan/STATUS.md", "generator failed: " + r.stderr.strip()[-200:]))
    if run_knobs and os.path.isdir(os.path.join(root, "tools/knobdump")):
        r = subprocess.run(["go", "test", "./tools/knobdump"], cwd=root, capture_output=True, text=True)
        if r.returncode:
            fails.append(("stale", "docs/knobs.md", "`go test ./tools/knobdump` fails (rewrite with `go run ./tools/knobdump -write`): " + (r.stdout + r.stderr).strip()[-160:].replace("\n", " ")))
    return "checked"


def check_darklaunch(root, today, warns):
    dd = os.path.join(root, "data/darklaunch")
    if not os.path.isdir(dd):
        return
    for fn in sorted(os.listdir(dd)):
        if not fn.endswith(".json"):
            continue
        try:
            with open(os.path.join(dd, fn), encoding="utf-8") as fh:
                row = json.load(fh)
            rb = datetime.date.fromisoformat(row.get("review_by", ""))
        except (ValueError, OSError):
            continue  # malformed rows are tools/darklaunch/check.py's job
        if row.get("status") in ("dark", "trial") and rb < today:
            warns.append("data/darklaunch/%s: review_by %s is past (%d days), status %s" % (fn, rb, (today - rb).days, row.get("status")))


def check_orphans(root, d, inbound, today, warns):
    recent = set()
    since = (today - datetime.timedelta(days=30)).isoformat()
    for ln in git(root, "log", "--since=" + since, "--name-only", "--format=").split("\n"):
        if ln:
            recent.add(ln)
    cand = [f for f in d.files if f.startswith("docs/") and not f.startswith("docs/archive/") and f != "docs/INDEX.md"
            and f not in recent and "/README.md" not in f[4:] and not f.endswith("/README.md")]
    if not cand:
        return []
    # path mentions (not only links) count as inbound; INDEX is excluded, it lists every doc
    corpus = "\n".join(d.read(f) for f in d.files if f != "docs/INDEX.md" and not f.startswith("docs/archive/")) if len(d.files) < 20000 else ""
    out = []
    for f in cand:
        if inbound.get(f) and (inbound[f] - {f, "docs/INDEX.md"}):
            continue
        base = os.path.basename(f)
        if corpus.count(f) > 1 or corpus.count(base) > 1:
            continue
        out.append(f)
    return sorted(out)


def main(argv):
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=None)
    ap.add_argument("--today", default=None)
    ap.add_argument("--generated", default="auto", choices=["auto", "yes", "no"])
    ap.add_argument("--no-knobs", action="store_true")
    a = ap.parse_args(argv)
    root = a.root or git(os.getcwd(), "rev-parse", "--show-toplevel").strip()
    today = datetime.date.fromisoformat(a.today) if a.today else datetime.datetime.now(datetime.timezone.utc).date()
    branch = git(root, "branch", "--show-current").strip()
    d = Docs(root)
    allow = load_allow(root)
    fails, warns, inbound = [], [], {}
    for bad in allow.get("__bad__", []):
        fails.append(("allow", ALLOW_FILE, "needs `path | target | reason`: " + bad))
    check_links(d, allow, fails, inbound)
    gen = check_generated(root, d, a.generated, branch, fails, not a.no_knobs)
    check_darklaunch(root, today, warns)
    orphans = check_orphans(root, d, inbound, today, warns)
    for kind, f, msg in sorted(set(fails)):
        print("FAIL %s: %s: %s" % (kind, f, msg))
    for w in warns:
        print("WARN darklaunch: " + w)
    for o in orphans[:10]:
        print("WARN orphan: %s (no inbound link, untouched 30 days)" % o)
    print("docs hygiene: %d FAIL, %d WARN darklaunch overdue, %d WARN orphan docs (first 10 listed); generated blocks %s"
          % (len(set(fails)), len(warns), len(orphans), gen))
    return 1 if fails else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
