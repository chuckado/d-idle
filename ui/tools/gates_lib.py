"""Pure logic of the UI gates (no Mac, no flutter): threshold checks on measure.py output and the pixel diff.
Hard gates (owner 2026-12-11): focused-idle CPU <= 10 %, unfocused CPU <= 10 %, RSS <= 250 MB. Active use is INFO only."""
import json, struct, zlib

CPU_MAX, RSS_MAX = 10.0, 250.0


# Section ids of the shell (lib/panels/shell.dart `sections`; test_gates.py checks the two lists agree) and the pair --fast measures.
SECTIONS = ("live", "vault", "quests", "alerts", "journal", "hero", "builds", "characters", "orders", "settings")
FAST_SECTIONS = ("live", "vault")


def eval_measure(m, sections=("live",)):
    """m = measure.py JSON (results carry "section", default live). Returns rows (name, status, detail); status is PASS, FAIL,
    INFO or MISSING. Every section in `sections` needs a focused and an unfocused scenario: one that did not run is a FAIL,
    a gate that did not run must not pass. Peak RSS is judged per section."""
    rows = []
    by = {(r.get("section", "live"), r.get("scenario")): r for r in m.get("results", [])}
    for sec in sections:
        rss = []
        for sc in ("focused", "unfocused"):
            r = by.get((sec, sc))
            name = "cpu %s [%s]" % (sc, sec)
            if not r or "cpu_pct_of_one_core" not in r:
                rows.append((name, "FAIL", "not measured: %s" % (r or {}).get("error", "missing")))
                continue
            c = r["cpu_pct_of_one_core"]
            rss.append(r["rss_mb"])
            rows.append((name, "PASS" if c <= CPU_MAX else "FAIL", "%.2f %% of one core (max %g)" % (c, CPU_MAX)))
        if not rss:
            rows.append(("rss [%s]" % sec, "FAIL", "not measured"))
        else:
            v = max(rss)
            rows.append(("rss [%s]" % sec, "PASS" if v <= RSS_MAX else "FAIL", "%.1f MB peak (max %g)" % (v, RSS_MAX)))
    a = by.get(("live", "active"))
    if a and "cpu_pct_of_one_core" in a:
        rows.append(("cpu active (info)", "INFO", "%.2f %% of one core, %.1f MB, not gated" % (a["cpu_pct_of_one_core"], a["rss_mb"])))
    else:
        rows.append(("cpu active (info)", "INFO", "not measured: %s" % (a or {}).get("error", "missing")))
    return rows


def read_png(data):
    """Minimal PNG reader (8 or 16-bit gray/palette/RGB/RGBA, not interlaced): (w, h, channels, bytes of rows)."""
    if data[:8] != b"\x89PNG\r\n\x1a\n":
        raise ValueError("not a png")
    pos, idat, w = 8, b"", None
    while pos < len(data):
        n, typ = struct.unpack(">I4s", data[pos:pos + 8])
        body = data[pos + 8:pos + 8 + n]
        pos += 12 + n
        if typ == b"IHDR":
            w, h, depth, ct, _, _, il = struct.unpack(">IIBBBBB", body)
            if depth not in (8, 16) or il or ct not in (0, 2, 3, 6):
                raise ValueError("unsupported png (depth %d type %d interlace %d)" % (depth, ct, il))
            ch = {0: 1, 2: 3, 3: 1, 6: 4}[ct]
            bps = depth // 8
        elif typ == b"PLTE":
            pal = body
        elif typ == b"IDAT":
            idat += body
    raw, stride, bpp = zlib.decompress(idat), w * ch * bps, ch * bps
    out, prev = bytearray(), bytearray(stride)
    for y in range(h):
        f = raw[y * (stride + 1)]
        line = bytearray(raw[y * (stride + 1) + 1:(y + 1) * (stride + 1)])
        for i in range(stride):
            a = line[i - bpp] if i >= bpp else 0
            b = prev[i]
            c = prev[i - bpp] if i >= bpp else 0
            if f == 1: line[i] = (line[i] + a) & 255
            elif f == 2: line[i] = (line[i] + b) & 255
            elif f == 3: line[i] = (line[i] + (a + b) // 2) & 255
            elif f == 4:
                p = a + b - c
                pa, pb, pc = abs(p - a), abs(p - b), abs(p - c)
                line[i] = (line[i] + (a if pa <= pb and pa <= pc else b if pb <= pc else c)) & 255
        out += line
        prev = line
    if bps == 2:  # 16-bit: keep the high byte of each sample
        out = bytearray(out[0::2])
    if ct == 3:  # palette to RGB
        out = bytearray(b for i in out for b in pal[i * 3:i * 3 + 3])
        ch = 3
    return w, h, ch, bytes(out)


def write_png(w, h, rgb):
    """RGB (3 bytes per pixel) to PNG; used by the tests and the bless helper."""
    def chunk(t, b):
        return struct.pack(">I", len(b)) + t + b + struct.pack(">I", zlib.crc32(t + b))
    rows = b"".join(b"\x00" + rgb[y * w * 3:(y + 1) * w * 3] for y in range(h))
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(rows)) + chunk(b"IEND", b"")


def diff_pct(a, b, levels=(0, 2, 10)):
    """Percent of pixels whose max per-channel absolute difference is > level, for each level.
    RGB only is compared (alpha ignored). Size mismatch raises: it is a failure, not a percentage."""
    wa, ha, ca, da = read_png(a)
    wb, hb, cb, db = read_png(b)
    if (wa, ha) != (wb, hb):
        raise ValueError("size differs: %dx%d vs %dx%d" % (wa, ha, wb, hb))
    n = wa * ha
    cnt = {l: 0 for l in levels}
    for i in range(n):
        pa, pb = da[i * ca:i * ca + min(ca, 3)], db[i * cb:i * cb + min(cb, 3)]
        if ca == 1: pa = pa * 3
        if cb == 1: pb = pb * 3
        d = max(abs(x - y) for x, y in zip(pa, pb))
        for l in levels:
            if d > l:
                cnt[l] += 1
    return {l: 100.0 * cnt[l] / n for l in levels}


def eval_pixel(name, pcts, tol_level, tol_pct):
    """tol_level / tol_pct come from gates.conf; unset (None) means INFO only, never a gate (owner decision pending)."""
    detail = "differs >0: %.3f %%  >2: %.3f %%  >10: %.3f %%" % (pcts[0], pcts[2], pcts[10])
    if tol_level is None or tol_pct is None:
        return ("pixel " + name, "INFO", detail + " (tolerance unset)")
    got = pcts.get(tol_level)
    if got is None:
        raise ValueError("tolerance level %s is not one of the measured levels" % tol_level)
    return ("pixel " + name, "PASS" if got <= tol_pct else "FAIL", detail + " (gate: >%d <= %g %%)" % (tol_level, tol_pct))


def read_conf(text):
    """gates.conf: lines key=value, # comments; empty value = unset."""
    d = {}
    for ln in text.splitlines():
        ln = ln.split("#", 1)[0].strip()
        if "=" in ln:
            k, v = ln.split("=", 1)
            d[k.strip()] = v.strip() or None
    return d


def table(rows):
    w = max(len(r[0]) for r in rows)
    lines = ["%-*s  %-7s %s" % (w, n, s, d) for n, s, d in rows]
    hard_fail = any(s in ("FAIL",) for _, s, _ in rows)
    lines.append("RESULT: " + ("FAIL (hard gate)" if hard_fail else "PASS"))
    return "\n".join(lines), (1 if hard_fail else 0)
