# card: C1-2
"""Size ratchet: each row of forge/budgets.json measured against its ceiling; a raised ceiling needs a raise line (B20).

size_ratchet.py [--root D] [--base R]    exit 0 green, 1 a value above its ceiling, an unrecorded raise or a mechanism item with no complete row in forge/mechanisms.json that is new or was answered at the base, 2 cannot judge
Units: bytes, nonblank_lines, rows (of a JSON {"rows": [...]}), limit (read by another tool; only its raise is judged here), mechanisms (B16 items), kept (TESTING.md reason lines).
A row with `ceiling: null` is measured and printed, never judged (W-226); dropping a ceiling needs the raise line.
A path with no file is `absent: 0`. `stage_start_load: null` is `not set` (F248): listed and counted, outside the exit.
The figure line `tests: <t> lines, product: <p> lines (ratio <t/p>)` is never a verdict (B20 (f)): a file it cannot read makes the line n/a naming the file (t-1992 N1); a measured nonblank_lines row still reads strictly (exit 2).
"""
import fnmatch
import os
import re
import sys

import ratchets

REL = "forge/budgets.json"
UNITS = ("bytes", "nonblank_lines", "rows", "limit", "mechanisms", "kept")
MECH = ("forge/tools/*.py", "forge/hooks/*.py", "factory/tools/*.py", "factory/hooks/*.py", "measure/tools/*.py", "forge/hooks/git/*",
        "forge/tools/*.sh", "forge/hooks/*.json",
        "forge/*.json", "forge/*.yaml", "factory/data/*.yaml", ".github/workflows/release.yml",
        ".github/workflows/board-data.yml", "forge/models/*/joint.json")  # L-677NVY: the joint file owes a mechanism row
GATES, VIEWS = "factory/data/gate-rules.yaml", "factory/data/dashboard.yaml"  # JSON rows with `id` (frame 2c, count_rows)
ROWS, KEYS = "forge/mechanisms.json", ("protects", "origin", "cost", "pays", "detector", "skip")  # the six answers, in the tree
TESTS = ("forge/tests/**/*.py", "measure/tests/**/*.py", "factory/tests/**/*.py")
PRODUCT = tuple(d + "/**/*.py" for d in ("forge/tools", "forge/hooks", "factory/tools", "factory/hooks", "forge/board", "measure/tools")) + ("forge/hooks/git/*",)
GO_ROOTS = ("factory/tools/", "factory/hooks/", "factory/cmd/", "forge/tools/")


def valid_budget(row):
    if not isinstance(row, dict) or row.get("unit") not in UNITS:
        return False
    if "floor" in row:  # F9: a floor row is told by its shape, any key
        return (row["unit"] == "limit" and "ceiling" not in row
                and type(row.get("floor")) is int and 0 <= row["floor"] <= 100)
    return open_row(row) or type(row.get("ceiling")) is int and row["ceiling"] >= 0


def check_rows(data):
    rows = data.get("rows") if isinstance(data, dict) else None
    if not isinstance(rows, dict):
        raise ratchets.Refuse('%s: must hold {"rows": {...}}' % REL)
    for key, row in rows.items():
        if key == "stage_start_load" and row is None:
            continue
        if key == "stage_start_load":  # F3: an unknown form is never a pass; L5 (C4-6) defines the object
            raise ratchets.Refuse("%s: stage_start_load object: C4-6 not built" % REL)
        ok = valid_budget(row)
        paths = row.get("paths") if ok else None
        if not ok or (row["unit"] not in ("limit", "mechanisms") and not (isinstance(paths, list) and paths and all(isinstance(p, str) for p in paths))):
            raise ratchets.Refuse("%s row %s: check unit, paths and integer ceiling (a floor row needs unit limit, no ceiling, an integer floor 0..100)" % (REL, key))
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


def glob(f, p): return fnmatch.fnmatchcase(f, p) and f.count("/") == p.count("/")  # L-134: the one path glob, shared with dispatch.py::hit


def items(root, rev, out=str):
    """B16 (b): MECH files, settings hook commands, ci ids, gate and view rows by id, encoded (N23, H1); an unlisted tree or an unread shape is exit 2 (AR-27)."""
    names = ratchets.tree_names(root, rev)
    found = {ratchets.encode(f) for f in names if any(glob(f, p) for p in MECH)}
    found |= {ratchets.encode(f.rsplit("/", 1)[0]) for f in names
              if f.endswith(".go") and f.startswith(GO_ROOTS)}
    return found | hooks(root, rev, out) | ids(root, rev, "forge/ci-jobs.json", "ci:") | ids(root, rev, GATES, "gate:", "rows") | ids(root, rev, VIEWS, "view:", "rows")  # t-2128 G10 -> t-10570LOQ N7a: view rows counted like gates; no file, no items


def hooks(root, rev, out):
    """Settings hook commands: the script token of any extension, else the command, built encoded (t-2128 G3, N23); an entry
    with no command is printed and is no item (G6, the Lead)."""
    doc, found = ratchets.base_doc(root, rev, ".claude/settings.json", str) or {}, set()
    try:
        for event, x in ratchets.hook_entries(doc):
            c = x.get("command")
            if c is None:
                out("not counted: %s hook entry without a command (type %s)" % (event, x.get("type")))
                continue
            found |= {"settings:" + ratchets.encode(s) for s in re.findall(r"[^/\s\"]+\.\w+", c) or [" ".join(c.split())]}
    except (AttributeError, TypeError):
        raise ratchets.Refuse(".claude/settings.json: hooks must be {event: [{hooks: [{...}]}]}")
    return found


def ids(root, rev, rel, prefix, key=None):
    """`<prefix><id>` of each row of a JSON file at rev (a list, or the list under key); a row with no string id is exit 2 (G5)."""
    doc = ratchets.base_doc(root, rev, rel, str)
    try:
        return {prefix + ratchets.encode(r["id"]) for r in (doc[key] if key else doc)} if doc is not None else set()
    except (KeyError, TypeError):
        raise ratchets.Refuse("%s: each row needs a string id" % rel)


def answered(row, key):
    """An answer: text that is not blank and does not start `not found`; a detector that starts `none` is a wish (COORDINATOR)."""
    v = row.get(key) if isinstance(row, dict) else None
    v = v.strip().lower() if isinstance(v, str) else ""
    return bool(v) and not v.startswith("not found") and not (key == "detector" and v.startswith("none"))


def gaps(root, rev, found):
    """({item: keys not answered} for the items of found, ids naming no item) of ROWS at rev; None when rev holds no ROWS."""
    born = []
    doc = ratchets.base_doc(root, rev, ROWS, born.append)
    if born:
        return None
    try:
        rows = {ratchets.ident(r): r for r in doc["rows"]}
        if len(rows) != len(doc["rows"]):
            raise ValueError("a repeated id")
    except (KeyError, TypeError, ValueError) as exc:
        raise ratchets.Refuse('%s at %s: must be {"rows": [{"id": "<item>", ...}]} (%s)' % (ROWS, rev[:12], exc))
    miss = {i: [k for k in KEYS if not answered(rows.get(i), k)] for i in found}
    return {i: m for i, m in miss.items() if m}, sorted(set(rows) - found)


def owed(root, base, out):
    """B16 (b), the owner's word of 02.12.2026: an answer (item, key) missing at HEAD that was not missing at the base is a finding
    (gaps only shrink; a new item, or one complete at the base, counts every key); so is ROWS absent at HEAD while the base holds
    it; a rev with no ROWS has every item as a gap."""
    head, old = items(root, "HEAD"), items(root, base)
    g_now, g_was = gaps(root, "HEAD", head), gaps(root, base, old)
    now = g_now or ({i: list(KEYS) for i in head}, [])
    was = g_was or ({i: list(KEYS) for i in old}, [])
    for s in now[1]:
        out("ignored: mechanism row `%s` names no item" % s)
    out("mechanism rows: %d of %d items answered" % (len(head) - len(now[0]), len(head)))
    new = {i: [k for k in ks if k not in was[0].get(i, ())] for i, ks in now[0].items()}
    for item in sorted(i for i in new if new[i]):
        out(ratchets.finding("mechanism::" + item, "no complete row in %s: lacks %s" % (ROWS, ", ".join(new[item]))))
    gone = g_now is None and g_was is not None
    if gone:
        out(ratchets.finding("mechanism::" + ROWS, "deleted at HEAD, the base holds it"))
    return 1 if gone or any(new.values()) else 0


def kept(root, rel):
    """B16 (a): `- ` lines under `Kept outside the layers`: in the heading's own paragraph (any wrap), then on to the first line
    that is not blank, indented, `- ` or `none yet.` (t-2128 G4: a later section is not counted; no heading: 0)."""
    n, para = 0, True
    for ln in ratchets.text_file(root, rel).partition("Kept outside the layers")[2].split("\n")[1:]:
        para = para and bool(ln.strip())
        if ln.startswith("- "):
            n += 1
        elif not para and ln.strip() and not ln[0].isspace() and ln.strip() != "none yet.":
            break
    return n


def measure(root, row):
    """The row's value, or None when no file of its paths exists."""
    if row["unit"] == "mechanisms":
        return len(items(root, "HEAD", print))
    files = [f for f in ratchets.files_of(root, row["paths"]) if not f.endswith("_test.go")]
    if not files:
        return None
    each = {"bytes": lambda f: os.path.getsize(os.path.join(root, f)), "nonblank_lines": lambda f: nonblank(root, f), "kept": lambda f: kept(root, f)}
    return sum(map(each.get(row["unit"], lambda f: count_rows(root, f)), files))


def judge_row(root, key, row, out):
    if key == "stage_start_load":
        out("%s: %s" % (key, "not set: first measured run (F9)" if row is None else "set (judged by the stage start card)"))
        return 0
    if row["unit"] == "limit":
        field = "floor" if "floor" in row else "ceiling"
        out("%s: %s %d (read by its tool)" % (key, "floor" if field == "floor" else "limit", row[field]))
        return 0
    value = measure(root, row)
    out("%s: %s (%s)" % (key, "absent: 0" if value is None else "%d %s" % (value, row["unit"]),
                         "no ceiling: measured only" if open_row(row) else "ceiling %d" % row["ceiling"]))
    if open_row(row) or (value or 0) <= row["ceiling"]:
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
            elif "floor" in before:
                if row["floor"] < before["floor"]:
                    keys[key] = "floor %d -> %d" % (before["floor"], row["floor"])
            elif before["ceiling"] is not None and (row["ceiling"] is None or row["ceiling"] > before["ceiling"]):
                keys[key] = "ceiling %d -> %s" % (before["ceiling"], "none" if row["ceiling"] is None else row["ceiling"])
    return {k: (what, ("word",)) for k, what in keys.items()}


def figure(root):
    try:  # N17: never a verdict, so an unreadable test or hook file (a binary blob) is n/a, not exit 2 (t-1992 N1)
        go = ratchets.files_of(root, ("factory/**/*.go", "forge/tools/**/*.go"))
        tests = ratchets.files_of(root, TESTS) + [f for f in go if f.endswith("_test.go")]
        product = ratchets.files_of(root, PRODUCT) + [f for f in go if f.startswith(GO_ROOTS) and not f.endswith("_test.go")]
        t, p = (sum(nonblank(root, f) for f in files) for files in (tests, product))
    except ratchets.Refuse as exc:
        return "tests: n/a lines, product: n/a lines (ratio n/a: %s)" % exc
    return "tests: %d lines, product: %d lines (ratio %s)" % (t, p, "%.2f" % (t / p) if p else "n/a")


def run(argv):
    a = ratchets.parser(__doc__.split("\n")[0]).parse_args(argv)
    a.root = ratchets.root_of(a)
    rows = check_rows(ratchets.read_json(os.path.join(a.root, REL), REL))
    base = ratchets.base_of(a.root, a.base)
    codes = [judge_row(a.root, k, r, print) for k, r in rows.items()]
    old = ratchets.base_doc(a.root, base, REL, print)
    if old is None:
        print("mechanism lines not judged: no base or no budgets.json there")
    else:
        codes.append(ratchets.judge_raises(a.root, base, REL, raised(check_rows(old), rows), print))
        codes.append(owed(a.root, base, print))
        if any(codes[-2:]):
            print(ratchets.ci.BASE_DOOR)
    print(figure(a.root))
    return ratchets.verdict(codes)


def main(argv):
    return ratchets.guarded(run, argv)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
