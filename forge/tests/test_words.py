# card: B3
"""One table per behaviour for forge/tools/words.py (card B3): `check` over a small temp tree, the `add` battery, the linked
worktree refusal. Every row ends with `expected from:` (forge/TESTING.md rule 4); in-process through main(argv)."""
import argparse
import codecs
import contextlib
import datetime
import hashlib
import importlib
import io
import json
import os
import subprocess
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
import words  # noqa: E402

ratchets = importlib.import_module("ratchets")  # after the path line, one marker for the three
refs = importlib.import_module("refs")
worklist = importlib.import_module("worklist")
project_doc = importlib.import_module("test_project").doc

BOOT_OK = ("decided by the owner: forge/owner-words.yaml\nstate: order, milestones and priority of work -- forge/worklist.yaml\n# Heading\n"
           "## Sub\na plan line (plan 3.2)\n")
DESIGN, PLAN = "forge/DESIGN.md", "forge/project/plan.md"
CFG = project_doc(product_scope="crumb", product_design=DESIGN, plan_page=PLAN, chat_language="en",
          project_files=["bakery/**", "forge/project/**", "forge/specs/**", "forge/worklist.yaml", "forge/owner-words.yaml"])
P31 = "".join("- P%d: t\n" % i for i in range(1, 32))  # plan record S7: P1-P31, one line each


def rec(i, **kw):
    r = {"id": "W-%d" % i, "kind": "word", "date": "2026-11-25~01:30", "scope": "forge", "scope_by": "owner", "asked": "q",
         "carrier": "forge/specs/p.md:1 (h)", "words": "слова", "executed_in": [], "open": "not traced"}
    r.update(kw)
    return {k: v for k, v in r.items() if v is not None}


def world(tmp_path, records, files=None):
    root = str(tmp_path)
    files = dict(files or {})
    files.setdefault("forge/project/project.json", json.dumps(CFG))
    if records is not None:
        files[words.REG] = records if isinstance(records, bytes) else words.render(records).encode("utf-8")
    files.setdefault(PLAN, "### 3. Section\n1. a\n2. b\n")
    files.setdefault("forge/specs/p.md", "x\n")
    files.setdefault("forge/specs/SOURCES.md", "| file | sha256 |\n|---|---|\n| p.md | %s |\n" % hashlib.sha256(b"x\n").hexdigest())
    files.setdefault(words.PRINCIPLES, P31)
    for rel, text in [(k, v) for k, v in files.items() if v is not None]:  # None: the file is absent
        p = os.path.join(root, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        with open(p, "wb") as fh:
            fh.write(text if isinstance(text, bytes) else text.encode("utf-8"))
    return root


def run(root, *args, stdin=b""):
    buf = io.StringIO()
    old = sys.stdin
    sys.stdin = io.TextIOWrapper(io.BytesIO(stdin))
    try:
        with contextlib.redirect_stdout(buf):
            code = words.main(["--root", root] + list(args))
    finally:
        sys.stdin = old
    return code, buf.getvalue()


@pytest.fixture(autouse=True)
def _session(monkeypatch):
    monkeypatch.setenv("FORGE_SESSION", "t-9737-builder")  # N1: add issues a tagged id and refuses with no session


def issued(i, **kw):
    """A record as `add` takes it: words.py issues the id (N1 item 3)."""
    r = rec(i, **kw)
    r.pop("id")
    return r


FORGE, LEAD, FACT = rec(1), rec(2, scope_by="lead"), rec(3, scope="crumb")
CHECK = [  # (records, files, exit, fragments in the output, expected from)
    ([rec(1, date="2999-01-01")], {}, 0, ["0 citations"], "spec N3 row 2: check reads no clock"),
    ([rec(1), rec(7, id="W-7KQZ"), rec(7, id="W-7KQZ")], {}, 1, ["W-7KQZ: id W-7KQZ exists"], "N1 edge I5: an existing id in the registry is refused (exists)"),
    ([FORGE], {"bakery/a.md": "(case: W-1)"}, 1, ["bakery/a.md:1: W-1 scope mismatch"], "card B3 K2; plan 3.11 (money case)"),
    ([LEAD], {"bakery/a.md": "(case: W-2)"}, 0, ["listed: bakery/a.md:1: W-2 scope mismatch", "named by the lead"], "card B3 K2"),
    ([FACT], {"CLAUDE.md": "x\n(case: W-3)"}, 1, ["CLAUDE.md:2: W-3 scope mismatch"], "card B3 check: a forge rule citing the product"),
    ([FACT], {"forge/worklist.yaml": "owner:W-3"}, 0, ["1 citations"], "card B3 check (B11): worklist cites are never judged for scope"),
    ([FORGE], {"forge/worklist.yaml": "owner:W-9"}, 1, ["forge/worklist.yaml:1: W-9 no such record"], "card B3 check (B11): worklist cites stay judged for existence"),
    ([FACT], {"forge/COORDINATOR.md": "(case: W-3)"}, 1, ["forge/COORDINATOR.md:1: W-3 scope mismatch"], "card B3 check: only forge/worklist.yaml is skipped"),
    ([rec(1, scope="unknown", scope_by="lead")], {"CLAUDE.md": "W-1"}, 0, ["listed: CLAUDE.md:1: W-1 scope unknown"], "card B3"),
    ([FORGE], {"CLAUDE.md": "(case: W-1, D-4)"}, 1, ["decision cited as owner's word"], "card B3 check; v1.10 1694-1695"),
    ([FORGE], {"CLAUDE.md": "W-9 and D-0056 and FH-D-1"}, 1, ["CLAUDE.md:1: W-9 no such record " + words.NO_RECORD_DOOR], "card B3 K2 (a missing id; old ids not read)"),
    ([FORGE, rec(2, supersedes="W-1")], {"CLAUDE.md": "W-1"}, 1, ["W-1 superseded by W-2 " + words.SUPERSEDED_DOOR], "card B3 edge: later word supersedes"),
    ([FORGE, rec(2, scope_by="lead", supersedes="W-1"), rec(1, id="D-1", kind="decision", text="t", decided_by="lead",
      rests_on=["W-1"], words=None, scope_by="lead")], {}, 0, ["D-1 rests on W-1, superseded by W-2"],
     "card B3 edge: a decision resting on a superseded word is listed"),
    ([FORGE], {"forge/specs/x.md": "W-9", "forge/tests/t.py": "W-9"}, 0, ["0 citations"], "card B3 edge: specs copies not counted"),
    ([FORGE], {}, 0, ["listed: BOOT not written yet"], "card B3: BOOT absent -> BOOT not written yet"),
    ([FORGE], {"forge/BOOT.md": BOOT_OK}, 0, ["0 citations"], "card B1 line classes: plan, exempt (her words stay records: no word class)"),
    ([FORGE, rec(4900)], {"forge/BOOT.md": BOOT_OK + "her words (W-4900)\n"}, 1, ["BOOT.md:6: owner word on BOOT: cite the plan item"],
     "critic t-2025 F3: a live word record is still refused on BOOT"),
    ([FORGE, rec(4900)], {"forge/BOOT.md": BOOT_OK + "x (W-4900) (plan 3.2)\n"}, 1, ["BOOT.md:6: owner word on BOOT: cite the plan item"],
     "critic t-2028 F5: a W id before a resolving plan citation is still refused"),
    ([FORGE, rec(3, id="D-3", kind="decision", text="t", decided_by="lead", rests_on=["W-1"], words=None, scope_by="lead")],
     {"forge/BOOT.md": BOOT_OK + "x (D-3) (plan 3.2)\n"}, 1, ["BOOT.md:6: decision cited as owner's word"],
     "t-2028 F5 class: a live D id before a resolving plan citation is still refused"),
    ([FORGE, rec(4900)], {"forge/BOOT.md": BOOT_OK.replace("priority", "x (W-4900)")}, 1, ["BOOT.md:2: owner word on BOOT: cite the plan item"],
     "critic t-2030 F6: an exempt phase line holding a W id is refused, not exempt"),
    ([FORGE, rec(3, id="D-3", kind="decision", text="t", decided_by="lead", rests_on=["W-1"], words=None, scope_by="lead")],
     {"forge/BOOT.md": BOOT_OK.replace("priority", "x (D-3)")}, 1, ["BOOT.md:2: decision cited as owner's word"],
     "critic t-2034 M3-D: an exempt phase line holding a D id is refused, not exempt"),
    ([FORGE, rec(4900), rec(3, id="D-3", kind="decision", text="t", decided_by="lead", rests_on=["W-1"], words=None, scope_by="lead")],
     {"forge/BOOT.md": BOOT_OK + "x (D-3) (W-4900) (plan 3.2)\n"}, 1, ["BOOT.md:6: owner word on BOOT: cite the plan item"],
     "critic t-2030 M3: W and D on one line -> the W red (W before D)"),
    ([FORGE], {"forge/BOOT.md": BOOT_OK + "no citation here\nx (P1)\n"}, 0, ["citations"], "slimming pass 3 rulings s.1: uncited legal, (P1) resolves"),
    ([FORGE], {"forge/BOOT.md": BOOT_OK + "x (P99)\n"}, 1, ["BOOT.md:6: P99 no such principle"], "rulings s.1: a BOOT (P<n>) must stand in PRINCIPLES"),
    ([FORGE], {"forge/BOOT.md": BOOT_OK + "x (plan 3.9)\ny (plan 8)\n"}, 1, ["BOOT.md:6: plan id absent: 3.9", "BOOT.md:7: plan id absent: 8"],
     "card B1 class 2: <h>.<n> under a ### heading"),
    ([FORGE], {"forge/BOOT.md": BOOT_OK + "z (D-1)\n"}, 1, ["BOOT.md:6: decision cited as owner's word"], "v1.10 1694-1695"),
    ([FORGE], {"forge/BOOT.md": "her words (W-1)\n"}, 1, ["exempt line 1 must stand exactly once, found 0"], "card B1 K2: exempt lines once each"),
    ([FORGE], {"forge/pic.PNG": b"\x89PNG\r\n\x1a\n W-9999XYZ"}, 0, ["listed: 1 files not judged (binary): forge/pic.PNG"],
     "L-423PKP ruling: a binary suffix (any case) is skipped and listed, exit 0"),
    ([FORGE], {"bakery/u16.md": "(case: W-9998XYZ)".encode("utf-16")}, 1, ["bakery/u16.md:1: W-9998XYZ no such record"],
     "L-423PKP F3 (r2): a UTF-16 file with a BOM is decoded, its ASCII citation seen"),
    ([FORGE], {"bakery/u16be.md": codecs.BOM_UTF16_BE + "(case: W-9997XYZ)".encode("utf-16-be")}, 1, ["bakery/u16be.md:1: W-9997XYZ no such record"],
     "L-423PKP N2 (r3): a UTF-16 BE file with a BOM is decoded, its ASCII citation seen"),
    ([FORGE], {"forge/u.md": b"a\x00 W-9 x"}, 1, ["forge/u.md:1: W-9 no such record"], "L-423PKP edge: a NUL file with a text suffix stays judged"),
    (None, {}, 2, ["cannot judge: forge/owner-words.yaml"], "card B3 edge: registry absent -> exit 2"),
    (b'{"schema": "words/2",\n"records": [\n x]}', {}, 2, ["owner-words.yaml:3: broken syntax"], "card B3 edge: broken YAML names the line"),
    (b'{"schema": "words/2",\n"records": []}\n\xff', {}, 2, ["owner-words.yaml:3: not UTF-8"], "card B3 edge: non-UTF-8 names the line"),
    (b"[]", {}, 2, ["not a words/2 registry"], "card B3 edge: schema"),
    (b'{"schema": "words/1", "records": []}\n', {}, 2, ["not a words/2 registry"], "t-2010 M3: a wrong schema on a dict"),
    ([FORGE], {"CLAUDE.md": "(case: W-1, see FH-D-1200)"}, 0, ["1 citations"], "t-2010 B3-1: FH-D-1200 is no citation"),
    ([FORGE], {"CLAUDE.md": "(case: W-1)", "forge/delivered/CLAUDE.md.txt": "(case: W-9996XYZ)"}, 0, ["1 citations"],
     "phase 3 spec, section 7: a kept text repeats a judged page"),
    ([FORGE], {"CLAUDE.md": "(case: W-1; old D-0056)"}, 0, ["1 citations"], "t-2010 B3-1: D-0056 is no citation"),
    ([FORGE], {"CLAUDE.md": "(case: W-1; D-1200)"}, 1, ["decision cited as owner's word"], "t-2010 B3-1: a real D- still red"),
    ([FORGE], {"CLAUDE.md": b"\xff W-9 rule"}, 1, ["CLAUDE.md:1: W-9 no such record"], "t-2010 B3-3: non-UTF-8 judged"),
    ([FORGE], {"forge/BOOT.md": BOOT_OK, PLAN: None}, 2, ["cannot judge: forge/BOOT.md:5: plan copy"],
     "t-2010 B3-4; B1 edge: plan copy absent"),
    ([FORGE], {"forge/BOOT.md": BOOT_OK, "forge/project/project.json": json.dumps(dict(CFG, plan_page=None))}, 0,
     ["listed: forge/BOOT.md: plan keys not judged"], "N14 spec 3: no plan page is said, never red"),
    ([rec(1, scope="x")], {}, 1, ["W-1: scope 'x' is not one of"], "card B3: check reads the shape of every record"),
    ([FORGE], {"CLAUDE.md": "(case: P20)", ".claude/agents/scout.md": "P1, P31", "bakery/a.md": "P99"}, 0,
     ["3 principle citations"], "plan S7, t-2054 edges: P<n> resolves; unchecked files and missing ones skipped"),
    ([FORGE], {"forge/COORDINATOR.md": "a\nb (P32, P0)"}, 1, ["forge/COORDINATOR.md:2: P32 no such principle",
     "forge/COORDINATOR.md:2: P0 no such principle"], "t-2054 edge: P<n> outside 1-31 red with file:line and number"),
    ([FORGE], {words.PRINCIPLES: None, "CLAUDE.md": "P20"}, 1, ["red: forge/PRINCIPLES.md: absent"],
     "t-2054 edge: forge/PRINCIPLES.md absent -> red naming the file"),
    ([FORGE], {"CLAUDE.md": "fix P40-1 (P20)"}, 0, ["1 principle citations"],
     "Lead t-2054 follow-up: P<n>-<digit> is a fix id -- not counted, not red"),
    ([FORGE], {words.PRINCIPLES: P31 + "- P7: again\n"}, 1, ["forge/PRINCIPLES.md:32: P7 stands twice"],
     "t-2054 edge: a `- P<n>:` line twice -> red"),
    ([FORGE], {"forge/rule-origins.md": "P99"}, 1, ["forge/rule-origins.md:1: P99 no such principle"], "Lead ruling on t-10916EVD: moved cites stay judged"),
    ([FORGE], {words.OWN_PRINCIPLES: "x\n- P7: t\n"}, 1, ["forge/project/PRINCIPLES.md:2: P7 stands twice, first at forge/PRINCIPLES.md:7"],
     "N12 spec 7, T1"),
    ([FORGE], {words.OWN_PRINCIPLES: "- P101: t\n", "forge/project/ROLES.md": "P101, P05, P11-1 (P102)"}, 1,
     ["ROLES.md:1: P102 no such principle", "ROLES.md:1: P05 no such principle", "3 principle citations"], "N12 spec 7, T2"),
    ([FORGE], {words.OWN_PRINCIPLES: "* P101: t\n"}, 1, ["forge/project/PRINCIPLES.md:1: P101 no such principle"], "N12 spec 7, T3"),
    ([FORGE], {words.OWN_PRINCIPLES: "# own\nfrom 101\n", "forge/project/ROLES.md": "P20"}, 0, ["1 principle citations"], "N12 spec 7, T4"),
]


@pytest.mark.parametrize("records,files,code,frags,source", CHECK)
def test_check(tmp_path, records, files, code, frags, source):
    got, out = run(world(tmp_path, records, files), "check")
    assert got == code and all(f in out for f in frags), out


PTR = "state: order, milestones and priority of work -- forge/worklist.yaml"
BOOT_STATE = [  # (BOOT text, fragments expected in the output, expected from)
    (BOOT_OK, ["0 citations"], "N9 F13 (a), K-h: the pointer once -> green"),
    (BOOT_OK.replace(PTR + "\n", ""), ["exempt line 2 must stand exactly once, found 0"], "K-h: pointer absent -> found 0"),
    (BOOT_OK + PTR + "\n", ["exempt line 2 must stand exactly once, found 2"], "K-h: pointer twice -> found 2"),
    (BOOT_OK + "phase 2: x -- 2026-12-10\n", ["BOOT.md:6: order of work on BOOT"], "K-i: a phase line beside the pointer"),
    (BOOT_OK.replace(PTR, "state: phase 2 open, N7 next -- forge/worklist.yaml"), ["found 0", "BOOT.md:2: order of work on BOOT"],
     "K-i, s9: a state line with other content is no pointer and red"),
    (BOOT_OK + "state: phase 2 open, N7 next -- forge/worklist.yaml\n", ["BOOT.md:6: order of work on BOOT"], "K-i: a second state line"),
    (BOOT_OK.replace("forge/worklist.yaml", "forge/plan.md"), ["found 0"],
     "K-h: the pointer naming forge/plan.md is an edited pointer"),
]


@pytest.mark.parametrize("text,frags,source", BOOT_STATE)
def test_boot_state_line(tmp_path, text, frags, source):
    got, out = run(world(tmp_path, [FORGE], {"forge/BOOT.md": text}), "check")
    assert all(f in out for f in frags) and (got == 0) == (frags == ["0 citations"]), out


BAD = [  # (mutation of a valid word record, fragment of the refusal, expected from)
    ({"words": ""}, "words is missing or empty", "card B3 edge: empty words"),
    ({"scope": "both2"}, "scope 'both2' is not one of", "card B3 edge: scope outside the set"),
    ({"date": "2026-13-45"}, "date '2026-13-45' is not YYYY-MM-DD", "card B3 edge: bad date"),
    ({"kind": "note"}, "kind 'note' is not one of word, decision", "card B3 edge: kind outside the set"),
    ({"carrier": None}, "carrier is missing or empty", "card B3 edge: a word without carrier"),
    ({"extra": 1}, "unknown field 'extra' for kind word", "card B3 (every bad field named)"),
    ({"executed_in": [], "open": None}, "open is missing or empty", "card B3: `[]` with `open: <why>`"),
    ({"executed_in": "x"}, "executed_in must be a list", "card B3 common fields"),
    ({"supersedes": "W-7700"}, "supersedes 'W-7700' names no earlier record", "card B3 edge: supersedes"),
    ({"words": "я" * 4096 + "a"}, "words is 8193 bytes, over 8192; split into records by topic, each verbatim", "card B3 edge: 8193 refused"),
    ({"id": "D-2", "kind": "decision", "text": "t", "decided_by": "boss", "rests_on": [], "words": None},
     "decided_by 'boss' is not one of owner, lead, architect", "card B3 decision fields"),
    ({"id": "D-2", "kind": "decision", "text": "t", "decided_by": "architect", "rests_on": ["W-1"], "words": None,
      "scope_by": "architect"}, None, "card B3: the Architect decides and names the scope"),
    ({"id": "D-2", "kind": "decision", "text": "t", "decided_by": "lead", "rests_on": ["W-1"], "words": None,
      "open": "x", "scope_by": "lead"}, None, "card B3: a decision resting on an existing word is accepted"),
    ({"id": "D-2", "kind": "decision", "text": "t", "decided_by": "lead", "rests_on": [], "words": None}, "rests_on is empty and basis",
     "card B3: rests_on empty only with basis"),
    ({"words": "я" * 4096, "id": "W-2"}, None, "card B3 edge: 8192 bytes accepted"),
    # L-56: the one judge of line references (refs), as worklist.py::text_check; `carrier` is the verbatim source locator
    ({"words": "see README" + ".md:12"}, "words cites a line reference README.md:12", "L-56: a line reference in the text is refused"),
    ({"carrier": "plan.md" + ":1901"}, "carrier cites a line reference plan.md:1901", "carrier narrowing (Lead): a carrier into a file no SOURCES row pins is judged"),
    ({"carrier": "forge/specs/p.md" + ":1901"}, None, "carrier narrowing: a pinned SOURCES row passes"),
    ({"carrier": "/Elsewhere/old/x.md" + ":7"}, None, "carrier narrowing: outside the repository passes"),
    ({"executed_in": ["forge/tools/x.py" + ":575"]}, "executed_in cites a line reference forge/tools/x.py:575", "F6 (review): a list field is judged"),
    ({"words": "\ud800", "id": "W-2"}, "text is not encodable as UTF-8", "rule 11: encoding battery"),
]


@pytest.mark.parametrize("mut,frag,source", BAD)
def test_add(tmp_path, mut, frag, source):
    root = world(tmp_path, [rec(1)])
    before = open(os.path.join(root, words.REG), "rb").read()
    path = os.path.join(root, "new.json")
    with open(path, "wb") as fh:
        fh.write(json.dumps(issued(2, **mut)).encode("ascii"))
    code, out = run(root, "add", path)
    after = open(os.path.join(root, words.REG), "rb").read()
    if frag is None:
        assert code == 0 and after.startswith(before[:-4]) and after.count(b"\n") == before.count(b"\n") + 1
    else:
        assert code == 2 and frag in out and after == before, out


@pytest.mark.parametrize("date,code", [("2026-11-28", 0), ("2026-11-29~23:59", 0), ("2026-11-30", 2)])
def test_add_date_not_come(tmp_path, monkeypatch, date, code):  # expected from: spec N3 row 1; the clock stands at noon UTC of 2026-11-28
    class Noon(datetime.datetime):
        @classmethod
        def now(cls, tz=None):
            return cls(2026, 11, 28, 12, tzinfo=tz)
    monkeypatch.setattr(datetime, "datetime", Noon)
    root = world(tmp_path, [rec(1)])
    got, out = run(root, "add", "-", stdin=json.dumps(issued(2, date=date, scope="x" if code else "forge")).encode("ascii"))
    assert got == code and ("date 2026-11-30 has not come yet\n  - scope 'x'" in out) == bool(code), out


def test_add_refusals(tmp_path):
    """expected from: t-2010 B3-2 (a non-canonical file is refused, bytes unchanged) and B3-5 (a missing input is exit 2)."""
    root = world(tmp_path, [rec(1)])
    path = os.path.join(root, words.REG)
    hand = words.render([rec(1)]).encode("utf-8").replace(b'{"schema"', b'{"note": "x", "schema"')
    with open(path, "wb") as fh:
        fh.write(hand)
    code, out = run(root, "add", "-", stdin=json.dumps(issued(2)).encode("ascii"))
    assert code == 2 and "not canonical" in out and "words.render" in out and open(path, "rb").read() == hand
    with open(path, "wb") as fh:
        fh.write(words.render([rec(1)]).encode("utf-8").replace(b"\n", b"\r\n"))
    code, out = run(root, "add", "-", stdin=json.dumps(issued(2)).encode("ascii"))
    assert code == 0 and b'"id": "W-2' in open(path, "rb").read() and b'"id": "W-1"' in open(path, "rb").read()
    code, out = run(root, "add", os.path.join(root, "nope.json"))
    assert code == 2 and out.startswith("refused: cannot read ") and "nope.json" in out


def test_add_input_and_resolve(tmp_path):
    """expected from: card B3 edges (non-UTF-8 and broken input refused, nothing written); B20 resolve; B3 show."""
    root = world(tmp_path, [rec(1), rec(2, supersedes="W-1")])
    for raw, frag in ((b'{"words": "\xff"}', "not UTF-8"), (b"{", "not JSON"), (b"[]", "not one JSON object")):
        code, out = run(root, "add", "-", stdin=raw)
        assert code == 2 and frag in out
    assert run(world(tmp_path / "x", None), "add", "-", stdin=b"{}")[0] == 2
    assert run(root, "resolve", "W-2") == (0, "W-2 word live\n")
    assert run(root, "resolve", "W-1") == (1, "W-1 word superseded by W-2\n")
    assert run(root, "resolve", "W-5")[0] == 1 and run(root, "show", "W-5")[0] == 1
    assert '"words": "слова"' in run(root, "show", "W-1")[1]
    assert run(str(tmp_path / "none"), "show", "W-1")[0] == 2
    assert words.plan_key_ok(str(tmp_path / "none"), "3", PLAN) is None and words.resolve_id(root, "W-9") is None


def test_linked_worktree_refused(tmp_path, monkeypatch, capsys):
    """expected from: card B14 (amends B3): a root that is a linked worktree is refused, a main checkout and a non-repository pass;
    edge: git unavailable to the worktree test -> the write proceeds with the line `worktree not judged: <error>` (L-50)."""
    main, wt = tmp_path / "main", str(tmp_path / "wt")
    world(main, [rec(1)])
    git = ["git", "-C", str(main), "-c", "user.name=t", "-c", "user.email=t@t"]
    for args in (["init", "-q"], ["add", "-A"], ["commit", "-q", "--allow-empty", "-m", "x"], ["worktree", "add", "-q", wt, "-b", "w/x"]):
        subprocess.run(git + args, check=True, capture_output=True)
    world(tmp_path / "wt2", [rec(1)])
    new = json.dumps(issued(2)).encode("ascii")
    assert not words.linked_worktree(str(main)) and not words.linked_worktree(str(tmp_path / "wt2"))
    assert words.linked_worktree(wt)
    code, out = run(wt, "add", "-", stdin=new)
    assert code == 2 and "linked worktree" in out and 'run python -B "%s/forge/tools/words.py"' % str(main).replace(os.sep, "/") in out
    assert run(str(main), "add", "-", stdin=new)[0] == 0
    assert [words.journal.linked_worktree(p)[0] for p in (str(main), wt, str(tmp_path / "wt2"))] == ["main", "linked", "main"]
    capsys.readouterr()
    monkeypatch.setenv("PATH", "")  # no git: unknown, told, never a silent main
    assert words.journal.linked_worktree(wt)[0] == "unknown" and not words.linked_worktree(wt)
    assert "worktree not judged: " in capsys.readouterr().out


def test_add_after_a_missing_line_feed(tmp_path):
    """expected from: card B4 N4 beyond B4, error direction: a registry whose last line lacks its line feed is refused as
    not canonical (exit 2) and its bytes stay; words.py refuses rather than guess."""
    root = world(tmp_path, words.render([rec(1)]).encode("utf-8").rstrip(b"\n"))
    path = os.path.join(root, words.REG)
    before = open(path, "rb").read()
    code, out = run(root, "add", "-", stdin=json.dumps(issued(2)).encode("ascii"))
    assert code == 2 and "not canonical" in out and open(path, "rb").read() == before


def wl(*recs):
    """A work list as the store writes it: one JSON record per line (L-38, L-85, L-119)."""
    r = [dict({"id": "L-%d" % i, "kind": "task", "topic": "t", "text": "x", "source": "s", "created": "c", "state": "open"}, **kw)
         for i, kw in enumerate(recs, 1)]
    return '{"schema": "worklist/1", "records": [\n' + ",\n".join("  " + json.dumps(x) for x in r) + "\n]}\n"


OLD, NEW = rec(1), rec(2, supersedes="W-1")
HIST = [{"date": "d", "from": "open", "to": "open", "note": "cites W-1"}]
FD = DESIGN
EDGES = [  # (files, exit, fragments, expected from) -- records OLD (superseded by NEW) and NEW
    ({words.WORKLIST: wl({"state": "done", "text": "see W-1"})}, 0, ["listed: forge/worklist.yaml:2: W-1 superseded by W-2"],
     "L-38 + Lead edge 1: a done record is judged for existence, a superseded id is listed"),
    ({words.WORKLIST: wl({"state": "dropped", "text": "see W-9"})}, 1, ["forge/worklist.yaml:2: W-9 no such record"],
     "Lead edge 1: a missing id in a closed record stays red"),
    ({words.WORKLIST: wl({"state": "open", "text": "see W-1"})}, 1, ["forge/worklist.yaml:2: W-1 superseded by W-2"],
     "Lead edge 1: an open record is judged as today"),
    ({words.WORKLIST: wl({"state": "open", "history": HIST})}, 0, ["listed: forge/worklist.yaml:2: W-1 superseded by W-2"],
     "L-85: a superseded id in a history note is listed, never red"),
    ({words.WORKLIST: wl({"state": "open", "history": [{"note": "cites W-9"}]})}, 1, ["forge/worklist.yaml:2: W-9 no such record"],
     "Lead edge 1: a missing id in a history note stays red"),
    ({FD: "workers read W-1\n"}, 1, ["%s:1: W-1 superseded by W-2 %s" % (FD, words.SUPERSEDED_DOOR)], "L-119 + Lead edge 2: the design page reads as live"),
    ({FD: "workers read W-9\n"}, 1, ["%s:1: W-9 no such record" % FD], "L-119: a missing id in the design page is red"),
    # slimming pass 3: the archive is history, never judged; the same cite beside it is red (the control)
    ({"forge/archive/x/d.md": "see W-1\n"}, 0, [], "archive: a superseded cite under forge/archive is not judged"),
]


@pytest.mark.parametrize("files,code,frags,why", EDGES, ids=[e[3][:40] for e in EDGES])
def test_closed_records_history_and_design(tmp_path, files, code, frags, why):
    got, out = run(world(tmp_path, [OLD, NEW], files), "check")
    assert got == code and all(f in out for f in frags), (why, out)


REC_ROWS = [
    ([OLD, NEW, rec(3, text=None, executed_in=["W-9"])], 1, ["W-3: executed_in: W-9 no such record " + words.NO_RECORD_DOOR], "L-119 + F10: a missing id in a record's executed_in is red, with its door"),
    ([OLD, NEW, rec(3, text=None, executed_in=["W-401KQ"])], 1, ["W-3: executed_in: W-401KQ malformed id; " + words.id_door("W")], "F3 (t-9766JGZ): the exist path's malformed id carries its door"),
    ([OLD, NEW, rec(3, open="waits for W-1")], 0, ["listed: W-3: open: W-1 superseded by W-2"], "L-119: a superseded id in a record's text is listed"),
]


def test_record_citing_itself_or_its_supersedes_not_listed(tmp_path):
    """F1 (t-9572): W-1 is superseded; its own `open` field names itself and W-2 names the id it supersedes."""
    got, out = run(world(tmp_path, [rec(1, open="W-1"), rec(2, supersedes="W-1", open="W-1")]), "check")
    assert got == 0 and "W-1 superseded" not in out, out


def test_scope_cite_in_the_design_is_no_mismatch(tmp_path):
    """L-204HOU: the design page sits under forge/ but describes the product; it is read as live, never scope-judged."""
    got, out = run(world(tmp_path, [OLD, NEW, rec(3, scope="crumb")], {FD: "see W-3\n"}), "check")
    assert got == 0 and "scope mismatch" not in out, out


def test_design_absent_is_listed(tmp_path):
    """F2 (t-9572): the review's own line; exit stays 0."""
    got, out = run(world(tmp_path, [OLD, NEW]), "check")
    assert got == 0 and "listed: product design absent: not judged" in out, out


@pytest.mark.parametrize("records,code,frags,why", REC_ROWS, ids=[r[3][:40] for r in REC_ROWS])
def test_ids_inside_registry_records(tmp_path, records, code, frags, why):
    got, out = run(world(tmp_path, records), "check")
    assert got == code and all(f in out for f in frags), (why, out)


def added(root, *extra, rec_=None, **env):
    code, out = run(root, "add", "-", *extra, stdin=json.dumps(rec_ if rec_ is not None else issued(9)).encode("utf-8"))
    return code, out


def refused_write(monkeypatch, path, call, refusals, code, waits):
    """call() while os.replace is refused `refusals` times; expected from: spec N1 test rows, waits and edges."""
    before, real, left, slept = open(path, "rb").read(), os.replace, [PermissionError()] * refusals, []
    monkeypatch.setattr(os, "replace", lambda *a: real(*a) if not left else (_ for _ in ()).throw(left.pop()))
    monkeypatch.setattr(words, "time", argparse.Namespace(sleep=slept.append))  # its own waits: on Linux subprocess sleeps too
    got, out = call()
    assert (got, slept, os.path.exists(path + ".tmp")) == (code, waits, False), out
    assert ("held open by another program; nothing written" in out) == (open(path, "rb").read() == before) == (code == 2)
    assert call()[0] == 0  # the lock is released


HELD = [(2, 0, [0.05, 0.2]), (4, 2, [0.05, 0.2, 1])]


@pytest.mark.parametrize("refusals,code,waits", HELD)
def test_add_replace_refused(tmp_path, monkeypatch, refusals, code, waits):
    pytest.raises(FileNotFoundError, words.replace_file, str(tmp_path / "no" / "f"), b"x")  # no replace fault: its own error
    path = os.path.join(world(tmp_path, [rec(1)]), words.REG)
    refused_write(monkeypatch, path, lambda: added(str(tmp_path)), refusals, code, waits)


def test_add_issues_tagged_id_above_every_number(tmp_path):
    """expected from: N1 item 3 + test row 1: the issued id is W-<1+max over plain AND tagged numbers><tag of the session>."""
    root = world(tmp_path, [rec(1), rec(7, id="W-7KQZ")])
    code, out = added(root)
    tag = words.journal.tag_of("t-9737-builder")
    assert code == 0 and out == "added W-8%s\n" % tag and len(tag) == 3 and tag.isalpha() and tag.isupper(), out
    assert added(root, "--session", "other-session")[1] == "added W-9%s\n" % words.journal.tag_of("other-session")
    assert words.main(["--root", root, "check"]) == 0
    dec = issued(2, kind="decision", text="t", decided_by="lead", rests_on=["W-1"], words=None, scope_by="lead")
    assert added(root, rec_=dec) == (0, "added D-1%s\n" % tag)  # a decision counts its own series


def test_add_refuses_explicit_id_and_no_session(tmp_path, monkeypatch):
    """expected from: N1 item 3 + edges: a caller-given id is refused, no session is refused, bytes stay."""
    root = world(tmp_path, [rec(1)])
    before = open(os.path.join(root, words.REG), "rb").read()
    code, out = added(root, rec_=rec(2))
    assert code == 2 and "omit id: words.py issues it" in out
    monkeypatch.delenv("FORGE_SESSION")
    code, out = added(root)
    assert code == 2 and "no session id" in out
    assert open(os.path.join(root, words.REG), "rb").read() == before


def test_malformed_tagged_cite_is_red_registered_one_green(tmp_path):
    """expected from: N1 item 5 + test row: `W-401KQ` is red, a registered `W-401KQZ` green, D-0056 and FH-D-1 unread."""
    files = {"CLAUDE.md": "(case: W-401KQ)\n"}
    got, out = run(world(tmp_path / "a", [rec(1)], files), "check")
    assert got == 1 and "CLAUDE.md:1: W-401KQ malformed id; " + words.id_door("W") in out, out
    got, out = run(world(tmp_path / "b", [rec(1), rec(401, id="W-401KQZ")], {"CLAUDE.md": "(case: W-401KQZ)\n"}), "check")
    assert got == 0, out
    got, out = run(world(tmp_path / "c", [rec(1)], {"CLAUDE.md": "W-9 and D-0056 and FH-D-1\n"}), "check")
    assert got == 1 and "W-9 no such record" in out and "D-0056" not in out and "FH-D-1" not in out, out


def test_add_refuses_a_second_supersession(tmp_path):
    """expected from: N1 item 8 (F6): an id superseded once is refused a second time at add and at check, naming both."""
    root = world(tmp_path, [rec(1), rec(2, supersedes="W-1")])
    code, out = added(root, rec_=issued(3, supersedes="W-1"))
    assert code == 2 and "supersedes W-1, already superseded by W-2" in out, out
    got, out = run(world(tmp_path / "x", [rec(1), rec(2, supersedes="W-1"), rec(3, supersedes="W-1")]), "check")
    assert got == 1 and "W-3: supersedes W-1, already superseded by W-2" in out, out


@pytest.mark.parametrize("base, ours, theirs, want_ids, frag", [
    ([rec(1)], [rec(1), rec(2)], [rec(1), rec(3)], ["W-1", "W-2", "W-3"], None),  # both append (08.12): union, ours first
    ([], [rec(2)], [rec(2, asked="other")], ["W-2"], "W-2: clash, two different records"),
    ([rec(1)], [rec(1)], [rec(1, asked="x")], ["W-1"], "W-1: changed on theirs outside words.py"),
    ([rec(1)], [], [rec(1)], None, "W-1: present at the base, gone on ours"),
    ([rec(1)], [rec(1), rec(2, supersedes="W-1")], [rec(1), rec(3, supersedes="W-1")], None, "already superseded by W-2"),
    (None, [rec(1)], [rec(1)], ["W-1"], None),  # base absent (%O empty): []; one copy of a record new on both sides, equal
])
def test_merge3_words(base, ours, theirs, want_ids, frag):
    """expected from: card N1 item 2 (landing): union ours first; a gone or changed base record, a clash, a second superseder
    are problems; a record new on both sides and equal is one copy."""
    merged, probs = words.merge3(base, ours, theirs)
    assert (not probs) if frag is None else any(frag in p for p in probs), probs
    assert want_ids is None or [r["id"] for r in merged] == want_ids


def test_parse_bytes_canonical_and_crlf(tmp_path):
    """expected from: card N1 item 1: canonical -> append's message; CRLF canonical accepted; read_registry unchanged."""
    good = words.render([rec(1)]).encode("utf-8")
    assert words.parse_bytes(good.replace(b"\n", b"\r\n"), "n", True) == ([rec(1)], None)
    recs, err = words.parse_bytes(good.rstrip(b"\n"), "n", True)
    assert recs is None and err.startswith("n is not canonical (hand-edited)") and "words.render(records)" in err
    assert words.parse_bytes(good.rstrip(b"\n"), "n", False)[1] is None
    assert words.parse_bytes(b"[]", "n", False) == (None, "n:1: not a words/2 registry")
    root = world(tmp_path, b"\xff")
    assert words.read_registry(root) == (None, "%s:1: not UTF-8" % words.REG)


def _git(root, *args, check=True):
    return subprocess.run(["git", "-C", str(root), "-c", "user.name=t", "-c", "user.email=t@t"] + list(args), check=check,
                          capture_output=True, text=True)


def _commit_rec(root, i, branch=None):
    if branch:
        _git(root, "checkout", "-q", "-b", branch)
    assert added(root, rec_=issued(i, asked="q%d" % i))[0] == 0  # unlike text: both sides conflict
    _git(root, "commit", "-qam", "r%d" % i)


def test_add_merge_gate(tmp_path, monkeypatch):
    """expected from: card N1 item 3: a stopped merge or cherry-pick refuses add (exit 2) with its own abort door and the
    config line, bytes unchanged; the config set -> no config line; no repository -> writes; git failing -> told, writes."""
    root = world(tmp_path / "r", [rec(1)])
    code, out = added(world(tmp_path / "plain", [rec(1)]))  # no repository: writes, silent (reaches NO_REPO, before the monkeypatch)
    assert code == 0 and "merge state not judged" not in out, out
    _git(root, "init", "-q"), _git(root, "add", "-A"), _git(root, "commit", "-qm", "base")
    main = _git(root, "branch", "--show-current").stdout.strip()
    _commit_rec(root, 2, "side")
    _git(root, "checkout", "-q", main)
    assert added(root, rec_=issued(3, asked="q3"))[0] == 0 and _git(root, "commit", "-qam", "m3")
    path = os.path.join(root, words.REG)
    assert _git(root, "merge", "side", check=False).returncode == 1
    before = open(path, "rb").read()
    code, out = added(root, rec_=issued(4))
    assert code == 2 and "MERGE_HEAD present" in out and "door: git merge --abort;" in out, out
    assert "git config merge.forge-store.driver '%s'" % words.driver_want() in out and open(path, "rb").read() == before
    _git(root, "config", "merge.forge-store.driver", words.driver_want())
    out = added(root, rec_=issued(4))[1]  # fixes spec: today's key alone is half a configuration; the inner driver is named first
    assert 0 <= out.find("git config merge.forge-store-inner.driver '") < out.find("git config merge.forge-store.recursive 'forge-store-inner'")
    assert "git config merge.forge-store.driver " not in out, out
    for key, value in words.driver_keys():
        _git(root, "config", key, value)
    assert "driver is not set" not in added(root, rec_=issued(4))[1]
    _git(root, "merge", "--abort")
    _git(root, "cherry-pick", "side", check=False)
    code, out = added(root, rec_=issued(4))
    assert code == 2 and "CHERRY_PICK_HEAD present" in out and "door: git cherry-pick --abort;" in out, out
    _git(root, "cherry-pick", "--abort")
    real = words.journal.git_rc
    monkeypatch.setattr(words.journal, "git_rc", lambda r, a, *k, **kw: (None, None, "boom") if "--verify" in a else real(r, a, *k, **kw))
    code, out = added(root, rec_=issued(4))
    assert code == 0 and "merge state not judged: boom" in out, out


def test_judged_texts_walk_nested_values_not_history(tmp_path):
    """expected from: I9 (draft N3): a work-list record's nested str are judged where they nest; the history note stays on the existence road."""
    nested = {"refs": [{"id": "a", "source": "s", "title": "see W-9"}], "question": {"text": "q", "context": "see W-9"}, "history": HIST}
    got, out = run(world(tmp_path, [OLD, NEW], {words.WORKLIST: wl(nested)}), "check")
    assert got == 1 and out.count("forge/worklist.yaml:2: W-9 no such record") == 2, out
    assert "listed: forge/worklist.yaml:2: W-1 superseded by W-2" in out and "red: forge/worklist.yaml:2: W-1" not in out, out


def test_add_names_every_problem_at_once(tmp_path, monkeypatch):  # expected from: L-458WAS draft B1 W1-W5
    root = world(tmp_path, [rec(1)])
    path = os.path.join(root, words.REG)
    before = open(path, "rb").read()
    code, out = added(root, rec_=rec(2, kind="note", date="2026-13-45", scope="both2"))
    assert code == 2 and out.splitlines() == [
        "refused: 4 problems in one call, each named below:", "  - omit id: words.py issues it", "  - kind 'note' is not one of word, decision",
        "  - date '2026-13-45' is not YYYY-MM-DD, optionally ~HH:MM", "  - scope 'both2' is not one of crumb, forge, both, unknown"]
    assert added(root, rec_=issued(2, scope="both2")) == (2, "refused: scope 'both2' is not one of crumb, forge, both, unknown\n")
    assert "kind ['word'] is not one of word, decision" in added(root, rec_=issued(2, kind=["word"]))[1]
    f = tmp_path / "enc.json"
    f.write_bytes(json.dumps(issued(2, words="\ud800", scope="both2")).encode("ascii"))
    code, out = run(root, "add", str(f))
    assert code == 2 and out.startswith("refused: 2 problems") and "  - text is not encodable as UTF-8" in out.splitlines()
    monkeypatch.delenv("FORGE_SESSION")
    sess = "  - no session id: pass --session <id> (B2 prints it at start)"
    assert added(root, rec_=issued(9, scope="both2"))[1].splitlines() == [
        "refused: 2 problems in one call, each named below:", sess, "  - scope 'both2' is not one of crumb, forge, both, unknown"]
    lines = run(root, "add", "-", stdin=b"{")[1].splitlines()
    assert lines[1] == sess and lines[2].startswith("  - input is not JSON (")
    assert open(path, "rb").read() == before


@pytest.mark.parametrize("probs, want", [(["a"], "a"), (["a", "a"], "a"), (["a", "b\nc"], "2 problems in one call, each named below:\n  - a\n  - b c")])
def test_refusal_text(probs, want):  # expected from: draft B1 W6 (I5 one as is, I6 indented list)
    assert words.refusal_text(probs) == want
    with pytest.raises(ValueError):
        words.refusal_text([])


def _tracked_world(tmp_path, tracked, untracked):  # a repository holding `tracked`; `untracked` written after `git add`; bakery/bin/ ignored
    root = world(tmp_path, [FORGE], {".gitignore": "bakery/bin/\n", **tracked})
    _git(root, "init", "-q")
    _git(root, "add", "-A")
    for rel, data in untracked.items():
        os.makedirs(os.path.dirname(os.path.join(root, rel)), exist_ok=True)
        open(os.path.join(root, rel), "wb").write(data)
    return root


# expected from: L-518LOQ item 5 (words.py check judges git ls-files only) and its edge rows
def test_tracked_ignored_and_untracked_files_are_not_read(tmp_path):
    bad = b"\xff W-9 rule"  # non-UTF-8 with a missing id: red when read (row t-2010 B3-3)
    root = _tracked_world(tmp_path, {}, {"bakery/bin/linux-amd64/tool": bad, "bakery/new.md": bad})
    code, out = run(root, "check")
    assert code == 0 and "walked the tree" not in out, out


def test_tracked_file_is_still_judged(tmp_path):  # L-518LOQ item 5 row 2
    code, out = run(_tracked_world(tmp_path, {"bakery/t.md": "W-9 rule"}, {}), "check")
    assert code == 1 and "bakery/t.md:1: W-9 no such record" in out, out


def test_walk_fallback_names_itself_without_git(tmp_path):  # L-518LOQ item 5 edge: not a repository
    code, out = run(world(tmp_path, [FORGE], {"bakery/t.md": "W-9 rule"}), "check")
    assert code == 1 and "words: git ls-files unavailable, walked the tree" in out and "bakery/t.md:1: W-9" in out, out


def test_tracked_ignores_an_inherited_git_dir(tmp_path, monkeypatch):  # N1: a git hook's GIT_DIR answered for another tree (t-2134); expected: the root's own files
    other = _tracked_world(tmp_path / "other", {"bakery/other.md": "x"}, {})
    own = _tracked_world(tmp_path / "own", {"bakery/own.md": "x"}, {})
    monkeypatch.setenv("GIT_DIR", os.path.join(other, ".git"))
    assert "bakery/own.md" in ratchets.tracked(own) and "bakery/other.md" not in ratchets.tracked(own)


def test_refs_tracked_says_it_walked_when_git_is_absent(tmp_path, monkeypatch, capsys):  # N5: git absent raised, then walked silently; expected: one stderr line, the walk's list
    root = _tracked_world(tmp_path, {"bakery/t.md": "x"}, {"bakery/u.md": b"y"})
    monkeypatch.setenv("PATH", str(tmp_path / "nowhere"))
    got = refs.tracked(root)
    assert "bakery/u.md" in got and capsys.readouterr().err == "refs: git ls-files unavailable, walked the tree\n"


@pytest.mark.skipif(os.name != "nt", reason="a drive exists on Windows alone")
def test_carrier_name_on_another_drive():  # expected from: phase 2 spec N1; Z: is not the drive of the current folder
    assert [words.carrier_name(t + ".md" + ":3", "Z:/repo") for t in ("/repo/forge/x", "/other/x")] == ["forge/x.md", None]


def test_add_help_names_the_fields(tmp_path, capsys):  # expected from: dispatch t-11081RIL edge R1
    with pytest.raises(SystemExit):
        words.main(["add", "--help"])
    out = capsys.readouterr().out
    assert all(x in out for x in ("no id", "existing W-ids only", "existing files", "words: the verbatim", "text: the decision"))
    values = {"date": "2026-12-25", "scope": "forge", "scope_by": "owner", "asked": "q", "carrier": "forge/specs/p.md",
              "executed_in": ["forge/specs/p.md"], "words": "w", "text": "t", "decided_by": "owner", "rests_on": ["W-1"]}
    root = world(tmp_path, [rec(1)])
    for kind in ("word", "decision"):
        named = out.split(kind + ", required: ")[1].splitlines()[0].split(", ")
        body = {k: kind if k == "kind" else values[k] for k in named}
        assert run(root, "add", "-", stdin=json.dumps(body).encode())[0] == 0


def test_add_names_it_open_cards(tmp_path):  # expected from: spec 3.3 H2
    card = lambda i, state: dict(id=i, kind="task", topic="t", text="x", source="s", created="2026-01-01", state=state)
    store = json.dumps({"schema": "worklist/1", "records": [card("L-1", "open"), card("L-2", "done")]})
    root = world(tmp_path, [rec(1)], {words.WORKLIST: store})
    code, out = added(root, rec_=issued(9, words="L-1, L-2"))
    assert code == 0 and out.endswith("\nopen cards it names: L-1\n"), out
    with open(os.path.join(root, words.WORKLIST), "w") as fh:
        fh.write("{")
    code, out = added(root, rec_=issued(9, words="L-1"))
    assert code == 0 and "added W-" in out and "\nopen cards it names: unknown -- " in out, out
    assert len(words.read_registry(root)[0]) == 3


def two(tmp_path, own, forge, files=None, **cfg):
    """world with both registries; forge None: the file is absent."""
    files = dict(files or {})
    files[words.FORGE_REG] = words.render(forge).encode() if isinstance(forge, list) else forge
    if cfg:
        files["forge/project/project.json"] = json.dumps(dict(CFG, **cfg))
    return world(tmp_path, own, files)


def stored(root):
    paths = (os.path.join(root, rel) for rel in words.REGS)
    return [open(p, "rb").read() if os.path.exists(p) else None for p in paths]


def dec(i, **kw):
    return rec(i, id="D-%d" % i, kind="decision", text="t", decided_by="lead", rests_on=["W-1"], words=None, **kw)


A, B, A2 = rec(1), rec(2), rec(1, asked="x")
SUP2, SUP3 = rec(2, supersedes="W-1"), rec(3, supersedes="W-1")
MERGE = [  # (base, ours, theirs, others, more, ids, fragment); expected from: N6 spec 5.1 and 5.3
    ([A, B], [B], [A, B], ([A], []), {}, ["W-2"], None),  # moved on ours
    ([A, B], [A, B], [B], ([], [A]), {}, ["W-2"], None),  # moved on theirs
    ([A], [], [], ([A], [A]), {}, [], None),
    ([A], [], [A2], ([A], []), {}, None, "W-1: changed on theirs"),
    ([A], [], [A], ([], []), {}, None, "W-1: present at the base, gone on ours"),
    ([A], [], [A], ([A2], []), {}, None, "gone on ours; forge/forge-words.yaml holds other bytes"),
    ([A], [], [A], (None, []), {}, None, "so a move to forge/forge-words.yaml cannot be seen (door: use git merge"),
    ([A], [], [A], (None, []), {"rel": words.FORGE_REG}, None, "(door: a revert of a promote"),
    ([A], [], [], ([A], None), {}, [], None),  # moved on ours, unknown on theirs
    ([A], [], [A], (None, None), {"inner": True}, ["W-1"], None),
    ([A, B], [B], [B], ([A], [A]), {"inner": True}, ["W-2", "W-1"], None),  # gone on both: the virtual base keeps it
    ([A], [], [A, dec(2)], ([A], []), {}, ["D-2"], None),  # theirs' new record rests on a record we moved
    ([A], [A], [A, SUP2], ([SUP3], []), {}, None, "already superseded by W-3"),  # the other successor is in the other file
]


@pytest.mark.parametrize("base, ours, theirs, others, more, ids, frag", MERGE)
def test_merge3_of_a_moved_record(base, ours, theirs, others, more, ids, frag):
    merged, probs = words.merge3(base, ours, theirs, others, **more)
    assert (not probs) if frag is None else any(frag in p for p in probs), probs
    assert ids is None or [r["id"] for r in merged] == ids


def test_promote_moves_the_closure_byte_for_byte(tmp_path):  # expected from: N6 spec 3, row T2
    records = [rec(1), rec(2), rec(3), dec(4, supersedes="W-2", open="see W-3"), rec(5)]
    root = two(tmp_path, records, [])
    lines = stored(root)[0].split(b"\n")
    code, out = run(root, "promote", "D-4")
    own, forge = stored(root)
    assert (code, out) == (0, "promoted 4: W-1, W-2, W-3, D-4\n")
    assert forge.split(b"\n")[1:5] == lines[1:4] + [lines[4].rstrip(b",")]  # the receiving file holds the old lines
    assert own.split(b"\n") == [lines[0], lines[5], lines[6], lines[7]]
    assert run(root, "check")[0] == 0


def test_promote_names_a_successor_that_stays(tmp_path):  # expected from: N6 spec 3 step 7, fork 1
    code, out = run(two(tmp_path, [A, SUP2], []), "promote", "W-1")
    assert code == 0 and "W-1 is superseded by W-2, which stays in forge/owner-words.yaml" in out, out


def test_a_cut_promote_is_red_and_the_same_command_finishes_it(tmp_path, monkeypatch):  # expected from: N6 spec 3, row T3
    root = two(tmp_path, [A, B], [])
    real, calls = os.replace, []

    def cut(src, dst):
        calls.append(dst)
        if len(calls) == 2:
            raise OSError("cut")
        real(src, dst)
    monkeypatch.setattr(words.os, "replace", cut)
    with pytest.raises(OSError):
        run(root, "promote", "W-1")
    monkeypatch.setattr(words.os, "replace", real)
    assert all(b'"W-1"' in raw for raw in stored(root))
    code, out = run(root, "check")
    both = "W-1 stands in both forge/owner-words.yaml and forge/forge-words.yaml (door: words.py promote W-1, in the main checkout"
    assert code == 1 and both in out, out
    assert run(root, "resolve", "W-1")[0] == 1 and words.id_cause(root, "W-1").startswith(words.both_text())
    assert words.id_cause(root, "W-9") == "not in forge/owner-words.yaml nor forge/forge-words.yaml"  # the file stands here
    with pytest.raises(worklist.Refuse, match="cannot resolve W-1: stands in both .* resolve W-1 names the way out"):
        worklist.done_fields({"kind": "question"}, worklist.argparse.Namespace(answer="W-1"), "s", "t", two(tmp_path / "d", [A], [A2]))
    assert worklist.done_fields(q := {"kind": "question"}, worklist.argparse.Namespace(answer="W-1"), "s", "t", root) is None and q["answer"] == "W-1"
    assert run(root, "promote", "W-1")[0] == 0 and run(root, "check")[0] == 0


DOUBLED = words.render([A]).replace('"asked": "q"', '"asked": "p", "asked": "q"').encode()
REFUSALS = [  # (own, forge, ids, config, state, pieces); expected from: N6 spec 3 steps 2-4, row T4
    ([B], [A], ["W-1"], {}, None, ["W-1 already stands in forge/forge-words.yaml"]),
    ([B], [A], ["W-9", "W-1"], {}, None, ["W-9 stands in neither", "W-1 already stands in"]),
    ([A], [A2], ["W-1"], {}, None, ["two different records"]),
    (DOUBLED, [], ["W-1"], {}, None, ["forge/owner-words.yaml is not canonical"]),
    ([A], None, ["W-1"], {}, None, ["restore it from git"]),
    ([A], [], ["W-1"], {"forge_home": False}, None, ["changes only where the forge is developed"]),
    ([A], [], ["W-1"], {}, "linked", ["is a linked worktree"]),
    ([A], [], ["W-1"], {}, "merge", ["MERGE_HEAD present"]),
]


@pytest.mark.parametrize("own, forge, ids, cfg, state, pieces", REFUSALS)
def test_promote_refused_writes_nothing(tmp_path, monkeypatch, own, forge, ids, cfg, state, pieces):
    root = two(tmp_path, own, forge, **cfg)
    if state == "linked":
        monkeypatch.setattr(words, "linked_worktree", lambda r: True)
    if state == "merge":
        _git(root, "init", "-q")
        _git(root, "commit", "-q", "--allow-empty", "-m", "c")
        with open(os.path.join(root, ".git", "MERGE_HEAD"), "w") as fh:
            fh.write(_git(root, "rev-parse", "HEAD").stdout)
    before = stored(root)
    code, out = run(root, "promote", *ids)
    assert code == 2 and all(p in out for p in pieces) and stored(root) == before, out


def shipped(i, **kw):
    return rec(i, scope="crumb", **kw)


BOTH_FILES = [  # (own, forge, home, files, exit, piece); expected from: N6 spec 4, row T5
    ([A], [A], True, {}, 1, "(door: words.py promote W-1, in the main checkout"),
    ([A2], [A], True, {}, 1, "two different records (door: the Lead decides"),
    ([A], [A], False, {}, 1, "(door: remove the copy in forge/owner-words.yaml)"),
    ([], [], True, {"CLAUDE.md": "W-9"}, 1, "CLAUDE.md:1: W-9 no such record"),
    ([SUP2], [A], True, {}, 0, "0 citations"),
    ([dec(2)], [A], True, {}, 0, "0 citations"),
    ([SUP3], [SUP2, A], True, {}, 1, "W-3: supersedes W-1, already superseded by W-2"),
    ([SUP2], [A], True, {"CLAUDE.md": "W-1"}, 1, "red: CLAUDE.md:1: W-1 superseded by W-2"),
    ([SUP2], [A], False, {"CLAUDE.md": "W-1"}, 0, "listed: CLAUDE.md:1: W-1 superseded by W-2"),
    ([SUP2], [A], False, {"bakery/a.md": "W-1"}, 1, "red: bakery/a.md:1: W-1 superseded by W-2"),
]


@pytest.mark.parametrize("own, forge, home, files, code, piece", BOTH_FILES)
def test_check_over_both_files(tmp_path, own, forge, home, files, code, piece):
    got, out = run(two(tmp_path, own, forge, files, forge_home=home), "check")
    assert got == code and piece in out, out


def raw_file(*records, **top):
    return json.dumps(dict({"schema": "words/2", "records": list(records)}, **top)).encode()


BATTERY = [  # (the forge's file, home, exit, piece); expected from: N6 spec 7, battery record-file, row T6
    (None, True, 0, "listed: forge/forge-words.yaml absent: read as empty"),
    (b"", True, 2, "forge/forge-words.yaml:1: broken syntax"),
    (b'{"schema": "words/2"}', True, 2, "not a words/2 registry"),
    (raw_file({k: v for k, v in A.items() if k != "asked"}), True, 1, "W-1: asked is missing"),
    (raw_file(records=None), True, 2, "not a words/2 registry"),
    (raw_file(dict(A, supersedes=None)), True, 0, "0 citations"),
    (raw_file(dict(A, scope=None)), False, 1, "W-1: scope None is not one of"),
    (raw_file(records={}), True, 2, "not a words/2 registry"),
    (raw_file("row"), True, 2, "not a words/2 registry"),
    (raw_file(dict(A, id=1)), True, 1, "id 1 does not match"),
    (raw_file(dict(A, extra=1)), True, 1, "unknown field 'extra'"),
    (raw_file(A, extra=1), True, 0, "0 citations"),
    (raw_file(dict(A, scope="x")), True, 1, "scope 'x' is not one of"),
    (raw_file(dict(A, scope="x", executed_in=["W-9"])), False, 0, "0 citations"),  # outside the home neither is judged
    (b'{"schema": "words/1", "records": []}', True, 2, "not a words/2 registry"),
]


@pytest.mark.parametrize("forge, home, code, piece", BATTERY)
def test_the_forge_file_battery(tmp_path, forge, home, code, piece):
    got, out = run(two(tmp_path, [], forge, forge_home=home), "check")
    assert got == code and piece in out, out


def test_add_numbers_over_both_files_and_writes_the_projects(tmp_path):  # expected from: N6 spec 3 add, row T7
    root = two(tmp_path, [B], [rec(5)])
    before = stored(root)[1]
    code, out = added(root, rec_=issued(1, supersedes="W-5"))
    assert code == 0 and out.startswith("added W-6") and stored(root)[1] == before, out
    os.remove(os.path.join(root, "forge", "project", "project.json"))
    code, out = added(root, rec_=issued(1, scope="crumb"))
    assert code == 2 and "forge/project/project.json: absent" in out, out
    assert added(root, rec_=issued(1))[0] == 0


def test_a_general_file_citing_a_record(tmp_path):  # expected from: the no-words-registry spec, section 5 and N4 edges 1 to 9
    files = {"CLAUDE.md": "\\bW-402KQZ\\b", ".claude/skills/s/SKILL.md": "_W-1_", "forge/tests/t.py": "W-1 '\\nW-401KQZ' W-402KQZ",
             "forge/project/ROLES.md": "\\u2014W-402KQZ"}
    root = two(tmp_path, [FORGE, rec(401, id="W-401KQZ")], [], files)
    old = "CLAUDE.md:1: W-402KQZ no such record"
    code, out = run(root, "check")
    assert code == 1 and "git cannot list them" in out and old in out, out
    with open(os.path.join(root, ".git"), "w") as fh:  # a repository git cannot read
        fh.write("x")
    code, out = run(root, "check")
    assert code == 2 and "cannot judge: general files: git cannot list them" in out, out
    os.remove(os.path.join(root, ".git"))
    _git(root, "init", "-q")
    code, out = run(root, "check")
    assert code == 2 and "cannot judge: general files: 0 read" in out, out
    _git(root, "add", "-A")
    code, out = run(root, "check")
    red = sorted(line.partition(" (door")[0] for line in out.splitlines() if line.startswith("red: "))
    assert code == 1 and "general files: 4 read, 3 citations" in out and "id goes to a line under the page's heading" in out, out
    assert red == ["red: .claude/skills/s/SKILL.md:1: W-1: a general file cites no record",
                   "red: CLAUDE.md:1: W-402KQZ: a general file cites no record",
                   "red: forge/project/ROLES.md:1: W-402KQZ no such record",
                   "red: forge/tests/t.py:1: W-401KQZ: a general file cites no record"], out
    assert run(root, "promote", "--dry-run", "--cited")[1].endswith("would promote 2: W-1, W-401KQZ\n")
    with open(os.path.join(root, "forge", "project", "project.json"), "w") as fh:
        json.dump(dict(CFG, forge_home=False), fh)
    os.remove(os.path.join(root, words.FORGE_REG))
    code, out = run(root, "check")
    assert code == 1 and old in out and "general files" not in out and "absent: read as empty" not in out, out


def test_a_general_file_citing_a_principle_of_the_project(tmp_path):  # expected from: N12 spec 7, row T5
    files = {words.OWN_PRINCIPLES: "- P101: t\n", "CLAUDE.md": "P101", "forge/project/ROLES.md": "P101"}
    root = world(tmp_path, [FORGE], files)
    code, out = run(root, "check")
    assert code == 1 and "do not ship" in out and "CLAUDE.md:1: P101" in out and "ROLES.md:1" not in out, out
    with open(os.path.join(root, "forge", "project", "project.json"), "w") as fh:
        json.dump(dict(CFG, forge_home=False), fh)
    code, out = run(root, "check")
    assert code == 0 and "do not ship" not in out, out


NOTHING = {"product_root": None, "product_scope": None, "product_design": None}


@pytest.mark.parametrize("scope, cfg, code, piece", [  # expected from: N6 spec 4, row T9
    ("crumb", {"product_root": None}, 0, "1 citations"),
    ("crumb", {"forge_home": False}, 0, "1 citations"),
    ("forge", NOTHING, 0, "this project keeps no product design: not judged"),
    ("forge", {"chat_language": 1, "product_root": 1}, 2, "cannot judge: forge/project/project.json: key product_root"),
])
def test_check_takes_its_words_from_the_data_file(tmp_path, scope, cfg, code, piece):
    got, out = run(two(tmp_path, [rec(1, scope=scope)], [], {"CLAUDE.md": "W-1"}, **cfg), "check")
    assert got == code and piece in out, out


def test_create_empty_refuses_what_exists(tmp_path):  # expected from: N6 spec 3 create_empty, row T10
    root = str(tmp_path)
    os.makedirs(os.path.join(root, "forge"))
    assert words.create_empty(root, words.FORGE_REG) is None and worklist.create_empty(root) is None
    assert words.read_half(root, words.FORGE_REG) == ([], None) and worklist.read_store(root, True)[0]["records"] == []
    with open(os.path.join(root, words.REG), "wb"):
        pass
    for rel, make in ((words.REG, words.create_empty), (words.WORKLIST, worklist.create_empty)):
        before = open(os.path.join(root, rel), "rb").read()
        assert make(root).startswith(rel + " exists: restore it from git") and open(os.path.join(root, rel), "rb").read() == before
