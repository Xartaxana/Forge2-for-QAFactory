# card: L-642HJZ
"""landing.py's fourth judgment on one temp git world: a field of an owner-words record put back to an earlier value.
expected from: forge/specs/20261225-store-revert-check-spec.md, its test rows and refusal text."""
import json

import pytest

from test_landing import g, run

REG = "forge/owner-words.yaml"
ROW = "  W-1 %s: %s at head, %s at the merge base {mb} (" + REG + ")"
OPEN = ROW % ("open", '"not traced"', "null")
DONE = ROW % ("executed_in", "[]", '["PR 7"]')
NOTE = "only values the merge base holds are judged here: merge driver forge-store"


@pytest.fixture(scope="module")
def sw(tmp_path_factory):
    root = tmp_path_factory.mktemp("s")
    d = str(root)
    one, two = {"id": "W-1", "open": "not traced", "executed_in": []}, {"id": "W-2", "open": None}
    new = dict(one, open=None, executed_in=["PR 7"])

    def commit(*records, on=(), msg="c", text=None):
        if on:
            g(d, "checkout", "-qb", *on)
        lines = ",\n".join("  " + json.dumps(r) for r in records)  # one record per line, as words.render writes
        (root / REG).write_text(text or '{"schema": "words/2", "records": [\n%s\n]}\n' % lines)
        g(d, "add", "-A")
        g(d, "commit", "-qm", msg, "--allow-empty")

    g(d, "init", "-q", "-b", "main")
    (root / "forge").mkdir()
    (root / ".gitattributes").write_text(REG + " merge=forge-store\n")
    commit(one, two)
    base = g(d, "rev-parse", "HEAD")
    commit(new, two, msg="M")
    mb = g(d, "rev-parse", "HEAD")
    for name in ("ours", "early"):
        commit(one, two, on=(name, base), msg="kept: W-1" if name == "early" else "own")  # the early line: before M
        g(d, "merge", "-q", "-s", "ours", "main", "-m", "ours")
    for name, line in (("door", "kept: W-1"), ("other", "kept: W-1000")):
        commit(one, two, on=(name, "ours"), msg=line)
    commit(one, dict(two, open="x"), on=("stale", base))
    commit(dict(new, open="not traced"), two, on=("plain", "main"))
    commit(dict(new, open="a new text"), two, on=("legal", "main"))
    commit(one, two, on=("hand", base))
    g(d, "merge", "-q", "--no-commit", "main")
    commit(one, two, {"id": "W-3"})
    commit(new, two, on=("moved", "main"))
    commit(dict(new, open="mine"), two, on=("twin", "main"))
    g(d, "merge", "-q", "--no-commit", "moved")
    commit(new, two)
    commit(on=("broken", "main"), text="{\n")
    commit(new, two, on=("fix", "broken"))
    commit(on=("marked", "main"), text="<<<<<<< x\n")
    reflow = json.dumps({"schema": "words/2", "records": [dict(new, open="y"), two]}, indent=1)
    commit(on=("flow", "main"), text=reflow)
    commit(new, two, on=("flowed", "flow"))
    g(str(tmp_path_factory.mktemp("c")), "clone", "-q", "--depth", "2", "--branch", "plain", root.as_uri(), "shallow")
    return d, {"mb": mb[:8], "shallow": str(next(root.parent.glob("c*/shallow")))}


@pytest.mark.parametrize("head,base,code,said", [
    ("ours", "main", 1, ["red, 2 record field(s) went back", OPEN, DONE, 'a line "kept: <record id>"', NOTE]),  # row 1
    ("stale", "main", 0, ["landing: green"]),  # row 2
    ("plain", "main", 1, ["red, 1 record field(s)", OPEN]),  # row 3
    ("early", "main", 1, [OPEN, DONE]),  # row 6a
    ("hand", "main", 1, [OPEN, DONE]),  # row 4
    ("door", "main", 0, ["landing: green"]),  # row 6
    ("twin", "moved", 0, ["landing: green", NOTE]),  # row 1a
    ("shallow", "HEAD~1", 2, ["cannot judge", "shallow"]),  # row 8
    ("broken", "main", 2, ["cannot judge", REG + " at head"]),  # row 9
    ("fix", "broken", 2, ["cannot judge", REG + " at the merge base", "lands by the Lead"]),  # row 9
    ("marked", "main", 1, ["conflict marker line(s)", REG + ":1"]),  # row 9, a conflicted store
    ("flowed", "flow", 2, ["cannot judge", "W-1", "not among the versions"]),  # row 10
    ("legal", "main", 0, ["landing: green"]),  # row 5
    ("other", "main", 1, [OPEN]),  # row 7
])
def test_a_record_field_that_went_back(sw, head, base, code, said):
    d, ids = sw
    got, out = run(ids["shallow"], "HEAD", base) if head == "shallow" else run(d, head, base)
    assert got == code and all(part.format(**ids) in out if "{mb}" in part else part in out for part in said), out
    assert head != "plain" or "executed_in:" not in out, out


FORGE = "forge/forge-words.yaml"
W1, OLD, MID = ({"id": "W-1", "open": value} for value in ("new", "old", "mid"))


def lines(*records):
    return '{"schema": "words/2", "records": [\n%s\n]}\n' % ",\n".join("  " + json.dumps(r) for r in records)


@pytest.fixture(scope="module")
def two(tmp_path_factory):
    """W-1 written `old`, then `new` at main; each branch off main leaves the two files its own way."""
    root = tmp_path_factory.mktemp("two")
    d = str(root)

    def commit(own, forge, on=None, msg="c"):
        if on:
            g(d, "checkout", "-qb", on, "main")
        (root / REG).write_text(own)
        (root / FORGE).write_text(forge)
        g(d, "add", "-A")
        g(d, "commit", "-qm", msg, "--allow-empty")

    g(d, "init", "-q", "-b", "main")
    (root / "forge").mkdir()
    commit(lines(OLD), lines())
    commit(lines(W1), lines())
    commit(lines(), lines(W1), on="moved")
    commit(lines(), lines(OLD), on="moved-back")
    commit(lines(), lines(MID), on="shipped-back")  # a value only the forge's file ever held
    commit(lines(), lines(W1))
    g(d, "tag", "shipped")
    commit(lines(), lines(MID))
    commit(lines(), lines(), on="neither")
    commit(lines(), lines(), on="kept", msg="kept: W-1")
    commit(lines(), "<<<<<<< x\n", on="marked")
    commit(lines(), "{\n", on="broken")
    return d


@pytest.mark.parametrize("head, code, said", [  # expected from: N6 spec 6 (landing.py), row S1
    ("moved", 0, "landing: green"),
    ("moved-back", 1, 'W-1 open: "old" at head, "new" at the merge base'),
    ("moved-back", 1, "(" + FORGE + ")"),
    ("shipped-back", 1, 'W-1 open: "mid" at head, "new" at the merge base'),
    ("neither", 1, "record(s) of the merge base in neither registry"),
    ("kept", 0, "landing: green"),
    ("marked", 1, FORGE + ":1"),
    ("broken", 2, FORGE + " at head"),
])
def test_a_record_over_both_files(two, head, code, said):
    got, out = run(two, head, "shipped" if head == "shipped-back" else "main")
    assert got == code and said in out, out
