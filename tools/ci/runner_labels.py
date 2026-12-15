#!/usr/bin/env python3
"""Only the job ui-mac of didle-release.yml may name the labmac / self-hosted runner.

The repo is public and several workflows run on pull_request, so a self-hosted
lab runner must never be reachable from them. Stdlib only, text/indent parsing.

Rules, after stripping YAML comments:
  1. The tokens `labmac` and `self-hosted` (case-insensitive, whole token) are
     forbidden everywhere in .github/workflows/* except inside job `ui-mac`
     of didle-release.yml.
  1b. The bare labels `macOS` and `ARM64` (case-insensitive, whole token) are
     forbidden in the `runs-on` and `strategy:` blocks outside that job: a self-hosted
     runner carries the default labels, so `runs-on: macOS` could match it. Hosted
     names such as `macos-15` or `macos-latest` are not bare tokens and pass.
  2. Outside that job, `runs-on` may not be a mapping (group/labels), and the
     `strategy:` and `runs-on` blocks may not use fromJSON( / vars. / secrets.
     (a matrix filled from a repository variable could carry the label).
  3. A `runs-on` whose value is a `${{ ... }}` expression other than
     `${{ matrix.os }}` is forbidden (the matrix itself is covered by rule 1).

Usage: runner_labels.py [--root DIR]   (DIR holds .github/workflows; default repo root)
Exit 1 with one `file:line: why` line per violation, else 0 with one `ok` line.
"""
import argparse
import os
import re
import sys

ALLOWED_FILE = "didle-release.yml"
ALLOWED_JOB = "ui-mac"
TOKEN = re.compile(r"(?<![A-Za-z0-9_-])(labmac|self-hosted)(?![A-Za-z0-9_-])", re.I)
RUNS_ON = re.compile(r"^\s*(?:-\s*)?runs-on\s*:\s*(.*)$")
JOB_KEY = re.compile(r"^  ([A-Za-z0-9_][A-Za-z0-9_-]*)\s*:")
TOP_KEY = re.compile(r"^    ([A-Za-z0-9_-]+)\s*:")
BARE = re.compile(r"(?<![A-Za-z0-9_-])(macos|arm64)(?![A-Za-z0-9_-])", re.I)
DYNAMIC = re.compile(r"fromJSON\s*\(|\bvars\.|\bsecrets\.", re.I)
MAP_KEY = re.compile(r"^\s+(group|labels)\s*:")
OK_EXPR = re.compile(r"^\$\{\{\s*matrix\.os\s*\}\}$")


def strip_comment(line):
    """Drop a `#` comment (at line start or after whitespace), outside quotes."""
    quote = None
    for i, ch in enumerate(line):
        if quote:
            if ch == quote:
                quote = None
        elif ch in "'\"":
            quote = ch
        elif ch == "#" and (i == 0 or line[i - 1] in " \t"):
            return line[:i]
    return line


def check_file(path, name):
    out = []
    in_jobs = False
    job = None
    block = None
    with open(path, encoding="utf-8") as f:
        for n, raw in enumerate(f, 1):
            line = strip_comment(raw.rstrip("\n"))
            if re.match(r"^\S", line):
                in_jobs = line.startswith("jobs:")
                job = None
                block = None
            elif in_jobs:
                m = JOB_KEY.match(line)
                if m:
                    job = m.group(1)
                    block = None
                else:
                    m = TOP_KEY.match(line)
                    if m:
                        block = m.group(1) if m.group(1) in ("strategy", "runs-on") else None
            allowed = name == ALLOWED_FILE and job == ALLOWED_JOB
            if not allowed:
                for m in TOKEN.finditer(line):
                    where = f"job {job}" if job else "outside any job"
                    out.append(f"{name}:{n}: forbidden runner label '{m.group(1)}' ({where}); only job {ALLOWED_JOB} of {ALLOWED_FILE} may use it")
            if not allowed and block:
                for m in BARE.finditer(line):
                    out.append(f"{name}:{n}: bare runner label '{m.group(1)}' in {block} of job {job}; a self-hosted runner could match it")
            if not allowed and block and DYNAMIC.search(line):
                out.append(f"{name}:{n}: dynamic value (fromJSON/vars/secrets) in {block} of job {job}; could carry a runner label")
            if not allowed and block == "runs-on" and MAP_KEY.match(line):
                out.append(f"{name}:{n}: runs-on mapping form (group/labels) not allowed outside job {ALLOWED_JOB} of {ALLOWED_FILE}")
            m = RUNS_ON.match(line)
            if m:
                val = m.group(1).strip()
                if not allowed and val.startswith("{"):
                    out.append(f"{name}:{n}: runs-on mapping form not allowed outside job {ALLOWED_JOB} of {ALLOWED_FILE}")
                if "${{" in val and not OK_EXPR.match(val):
                    out.append(f"{name}:{n}: runs-on expression '{val}' not allowed (only ${{{{ matrix.os }}}})")
    return out


def main(argv=None):
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", ".."))
    args = ap.parse_args(argv)
    wf = os.path.join(args.root, ".github", "workflows")
    bad = []
    if os.path.isdir(wf):
        for name in sorted(os.listdir(wf)):
            if name.endswith((".yml", ".yaml")):
                bad += check_file(os.path.join(wf, name), name)
    for b in bad:
        print(b)
    if bad:
        return 1
    print("ok: runner labels (labmac/self-hosted only in didle-release.yml job ui-mac)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
