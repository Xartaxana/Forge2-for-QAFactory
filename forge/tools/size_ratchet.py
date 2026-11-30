# card: C1-2
"""Size ratchet: each row of forge/budgets.json measured against its ceiling; a raised ceiling needs a raise line (B20).

size_ratchet.py [--root D] [--base R]    exit 0 green, 1 a value above its ceiling or an unrecorded raise, 2 cannot judge
Units: bytes, nonblank_lines, rows (of a JSON {"rows": [...]}), limit (read by another tool; only its raise is judged here).
A row with `ceiling: null` is measured and printed, never judged (W-226); dropping a ceiling needs the raise line.
A path with no file is `absent: 0`. `stage_start_load: null` is `not set` (F248): listed and counted, outside the exit.
The figure line `tests: <t> lines, product: <p> lines (ratio <t/p>)` is never a verdict (B20 (f)): a file it cannot read
makes the line n/a naming the file (t-1992 N1); a measured nonblank_lines row still reads strictly (exit 2).
"""
import os
import sys

import ratchets

REL = "forge/budgets.json"
UNITS = ("bytes", "nonblank_lines", "rows", "limit")
TESTS = ("forge/tests/**/*.py", "factory/tests/**/*.py")
PRODUCT = tuple(d + "/**/*.py" for d in ("forge/tools", "forge/hooks", "factory/tools", "factory/hooks", "measure/tools")) + ("forge/hooks/git/*",)


def check_rows(data):
    rows = data.get("rows") if isinstance(data, dict) else None
    if not isinstance(rows, dict):
        raise ratchets.Refuse('%s: must hold {"rows": {...}}' % REL)
    for key, row in rows.items():
        if key == "stage_start_load" and row is None:
            continue
        if key == "stage_start_load":  # F3: an unknown form is never a pass; L5 (C4-6) defines the object
            raise ratchets.Refuse("%s: stage_start_load object: C4-6 not built" % REL)
        ok = isinstance(row, dict) and row.get("unit") in UNITS
        ok = ok and (open_row(row) or type(row.get("ceiling")) is int and row["ceiling"] >= 0)
        paths = row.get("paths") if ok else None
        if not ok or (row["unit"] != "limit" and not (isinstance(paths, list) and paths and all(isinstance(p, str) for p in paths))):
            raise ratchets.Refuse("%s row %s: needs a known unit, a non-negative integer ceiling and paths" % (REL, key))
    return rows


def open_row(row):
    """W-226: a measured row with no ceiling; a `limit` row always has one (another tool reads it)."""
    return row.get("ceiling") is None and row.get("unit") != "limit"


def nonblank(root, rel):
    return sum(1 for ln in ratchets.text_file(root, rel).split("\n") if ln.strip())


def count_rows(root, rel):
    data = ratchets.read_json(os.path.join(root, rel), rel)
    if not isinstance(data, dict) or not isinstance(data.get("rows"), list):
        raise ratchets.Refuse('%s: must be JSON {"rows": [...]}' % rel)
    return len(data["rows"])


def measure(root, row):
    """The row's value, or None when no file of its paths exists."""
    files = ratchets.files_of(root, row["paths"])
    if not files:
        return None
    if row["unit"] == "bytes":
        return sum(os.path.getsize(os.path.join(root, f)) for f in files)
    if row["unit"] == "nonblank_lines":
        return sum(nonblank(root, f) for f in files)
    return sum(count_rows(root, f) for f in files)


def judge_row(root, key, row, out):
    if key == "stage_start_load":
        out("%s: %s" % (key, "not set: first measured run (F9)" if row is None else "set (judged by the stage start card)"))
        return 0
    if row["unit"] == "limit":
        out("%s: limit %d (read by its tool)" % (key, row["ceiling"]))
        return 0
    value = measure(root, row)
    if open_row(row):
        out("%s: %s (no ceiling: measured only)" % (key, "absent: 0" if value is None else "%d %s" % (value, row["unit"])))
        return 0
    out("%s: %s (ceiling %d)" % (key, "absent: 0" if value is None else "%d %s" % (value, row["unit"]), row["ceiling"]))
    if (value or 0) <= row["ceiling"]:
        return 0
    out(ratchets.finding("%s::%s" % (REL, key), "value %d > ceiling %d" % (value, row["ceiling"])))
    return 1


def raised(old, rows):
    """B2: a key at the base gone at HEAD, a changed unit or paths, a grown ceiling: each needs the line (errs red on any change)."""
    keys = {}
    for key, before in old.items():
        row = rows.get(key)
        if key not in rows:
            keys[key] = "row removed"
        elif isinstance(row, dict) and isinstance(before, dict):
            if (row["unit"], row.get("paths")) != (before["unit"], before.get("paths")):
                keys[key] = "scan narrowed"
            elif before["ceiling"] is not None and (row["ceiling"] is None or row["ceiling"] > before["ceiling"]):
                keys[key] = "ceiling %d -> %s" % (before["ceiling"], "none" if row["ceiling"] is None else row["ceiling"])
    return {k: (what, ("word",)) for k, what in keys.items()}


def figure(root):
    try:  # N17: never a verdict, so an unreadable test or hook file (a binary blob) is n/a, not exit 2 (t-1992 N1)
        t = sum(nonblank(root, f) for f in ratchets.files_of(root, TESTS))
        p = sum(nonblank(root, f) for f in ratchets.files_of(root, PRODUCT))
    except ratchets.Refuse as exc:
        return "tests: n/a lines, product: n/a lines (ratio n/a: %s)" % exc
    return "tests: %d lines, product: %d lines (ratio %s)" % (t, p, "%.2f" % (t / p) if p else "n/a")


def run(argv):
    a = ratchets.parser(__doc__.split("\n")[0]).parse_args(argv)
    rows = check_rows(ratchets.read_json(os.path.join(a.root, REL), REL))
    base = ratchets.base_of(a.root, a.base)
    codes = [judge_row(a.root, k, r, print) for k, r in rows.items()]
    old = ratchets.base_doc(a.root, base, REL, print)
    if old is not None:
        codes.append(ratchets.judge_raises(a.root, base, REL, raised(check_rows(old), rows), print))
    print(figure(a.root))
    return ratchets.verdict(codes)


def main(argv):
    return ratchets.guarded(run, argv)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
