#!/usr/bin/env python3
"""Who calls FUN_x? Reverse index over Redivivus `.cpp.map` `calledFunctions`.

Usage:
  callers_from_map.py [--json] [--from-docs FILE ...] <map-dir-or-file> [FUN_xxxxxxxx ...]
  callers_from_map.py --selftest

Input: a directory (walked for *.cpp.map) or one map file. Each map is JSON: a list of
function dicts, or a dict whose `functions` (or first list value) holds them. Per function
the fields `name`, `address`, `namespace`, `calledFunctions` are used (field names VERIFIED
by docs/research/priorart/engine-knowledge-2026-12-05.md; the element form of
`calledFunctions` is UNVERIFIED, so a callee may be an address string or int, a name string,
or a dict with `address`/`name`; all are accepted and resolved to addresses through the name
table where possible).
Queries: FUN_xxxxxxxx, FUN_00xxxxxx, 0x... or a bare hex address. --from-docs adds every
FUN_ address cited in the given markdown files (the 68 addresses of the Act 1/2 audits).
The map data lives in a local clone of the Redivivus repo (Source/), not in this repo;
read-only, nothing from the clone is run.
"""
import json, os, re, sys, glob

FUN_RE = re.compile(r"FUN_([0-9a-fA-F]{8})\b")


def norm(a):
    """Address (int, '0x..', 'FUN_..', hex) to a lowercase 8 digit hex string."""
    if isinstance(a, int):
        return "%08x" % a
    s = str(a).strip()
    if s.upper().startswith("FUN_"):
        s = s[4:]
    s = s[2:] if s.lower().startswith("0x") else s
    return "%08x" % int(s, 16)


def map_files(path):
    if os.path.isfile(path):
        return [path]
    return sorted(glob.glob(os.path.join(path, "**", "*.cpp.map"), recursive=True))


def functions_of(data):
    if isinstance(data, list):
        return data
    if isinstance(data, dict):
        f = data.get("functions")
        if isinstance(f, list):
            return f
        return next((v for v in data.values() if isinstance(v, list)), [])
    return []


def build(path):
    """Return (callers, names): callers[callee_addr] = {caller_addr}, names[addr] = name."""
    funcs = []
    for mp in map_files(path):
        try:
            with open(mp, encoding="utf-8") as f:
                data = json.load(f)
        except (ValueError, OSError):
            continue
        for fn in functions_of(data):
            if isinstance(fn, dict) and "address" in fn:
                funcs.append(fn)
    names, by_name = {}, {}
    for fn in funcs:
        try:
            a = norm(fn["address"])
        except ValueError:
            continue
        fn["_a"] = a
        if fn.get("name"):
            names[a] = fn["name"]
            by_name.setdefault(fn["name"], a)
            if fn.get("namespace"):
                by_name.setdefault(fn["namespace"] + "::" + fn["name"], a)
    callers = {}
    for fn in funcs:
        a = fn.get("_a")
        if a is None:
            continue
        for c in fn.get("calledFunctions") or []:
            key = c.get("address", c.get("name")) if isinstance(c, dict) else c
            try:
                callee = norm(key)
            except (ValueError, TypeError):
                callee = by_name.get(str(key))
            if callee:
                callers.setdefault(callee, set()).add(a)
    return callers, names


def query(callers, names, addr):
    a = norm(addr)
    rows = sorted(callers.get(a, ()))
    return {"query": "FUN_" + a, "name": names.get(a, ""),
            "callers": [{"address": "FUN_" + c, "name": names.get(c, "")} for c in rows]}


def selftest():
    import tempfile
    d = tempfile.mkdtemp()
    os.makedirs(os.path.join(d, "sub"))
    with open(os.path.join(d, "a.cpp.map"), "w") as f:
        json.dump({"functions": [
            {"name": "A", "address": "0x00401000", "calledFunctions": ["0x00402000", "B"]},
            {"name": "B", "address": "0x00402000", "namespace": "ns", "calledFunctions": [{"address": "FUN_00403000"}]}]}, f)
    with open(os.path.join(d, "sub", "b.cpp.map"), "w") as f:
        json.dump([{"name": "C", "address": 0x403000, "calledFunctions": [0x402000, "0x00402000"]}], f)
    with open(os.path.join(d, "bad.cpp.map"), "w") as f:
        f.write("not json")
    callers, names = build(d)
    r = query(callers, names, "FUN_00402000")
    assert [c["address"] for c in r["callers"]] == ["FUN_00401000", "FUN_00403000"], r
    assert r["name"] == "B"
    assert query(callers, names, "00403000")["callers"][0]["name"] == "B"
    assert query(callers, names, "0x401000")["callers"] == []
    assert build(os.path.join(d, "a.cpp.map"))[0]["00402000"] == {"00401000"}
    print("selftest ok")


def main(argv):
    if "--selftest" in argv:
        selftest()
        return 0
    js = "--json" in argv
    args = [a for a in argv if a != "--json"]
    qs = []
    while "--from-docs" in args:
        i = args.index("--from-docs")
        with open(args[i + 1], encoding="utf-8") as f:
            qs += ["FUN_" + m.group(1) for m in FUN_RE.finditer(f.read())]
        del args[i:i + 2]
    if not args:
        sys.stderr.write(__doc__)
        return 2
    path, qs = args[0], qs + args[1:]
    if not os.path.exists(path):
        sys.stderr.write("no such map path: %s\n" % path)
        return 2
    qs = sorted({norm(q) for q in qs})
    callers, names = build(path)
    res = [query(callers, names, q) for q in qs]
    if js:
        print(json.dumps(res, indent=1))
    else:
        for r in res:
            print("%s %s: %d caller(s)" % (r["query"], r["name"], len(r["callers"])))
            for c in r["callers"]:
                print("  %s %s" % (c["address"], c["name"]))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
