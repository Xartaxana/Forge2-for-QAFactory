# card: B13
"""Tests of refs.py (B13, amended by B15, B16, B20): ONE table, strongest first, a fixture repository per row.
Columns: files (None deletes a default; "@base" = (files, cfg) committed before the row's world, "@env" = environment),
cfg (merged over CFG), args, expected exit, text the output must hold. A bad reference is assembled at run time."""
import hashlib
import json
import os
import subprocess
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
import refs  # noqa: E402
from helpers import data_file
from test_project import manifest_of

LR = "part" + "2:126"  # a line reference, built at run time
P3, P9 = "part" + "3:9", "part" + "9:1"
ALLOW = {"file": "rules/r.md", "token": "example.com:8080", "reason": "a host"}
CFG = {"scan": [{"glob": "forge/specs/*.md"}, {"glob": "rules/*.md"}, {"glob": "AGENTS.md"}], "line_ok": [{"glob": "logs/journal/*.jsonl"}],
       "code_kinds": [{"glob": "**/*.py", "comment": "#"}, {"glob": "**/*.mjs", "comment": "//"}], "card_id": "A<n> | B<n> | C<d>-<n>", "line_ref_aliases": ["part2", "part3", "part9"],
       "path_scan": ["rules/*.md"], "path_suffixes": [".md", ".py"], "local_roots": ["C:/Other/repo"]}
PLAN = "forge/archive/p.md"
SPEC = "### B1 one\n- owns: forge/tools/a.py\n### B2 two\n"
sha = lambda text: hashlib.sha256(text.encode()).hexdigest()
SRC = {"forge/specs/SOURCES.md": "| file | sha256 |\n|---|---|\n| c.md | %s |\n" % sha("orig")}


def copy(body, rows, **extra):
    """An edited spec copy c.md (its bytes differ from the recorded sha) with the legacy rows `rows`."""
    return dict({"forge/specs/c.md": "### B3 c\n" + body, **SRC}, **extra), {"legacy": [{"file": "forge/specs/c.md", "tokens": r, "reason": "t"}
                                                                                       for r in rows]}


BASE = copy("%s %s\n" % (LR, P3), [[LR]])  # the base: one legacy token, both references written
HEAD = copy("%s %s\n" % (LR, P3), [[LR, P3]])
TH = "| file | sha256 |\n|--|--|\n"
WORDS = '{"schema": "words/2", "records": [{"id": "W-1", "kind": "word", "%s": "%s"}]}'
SRC1 = {"forge/specs/SOURCES.md": "| file | sha256 |\n|---|---|\n| c.md | %s |\n" % sha("### B3 c\n")}  # c.md is a pinned row
STUB = "# card: B1\nimport sys\n"
listing = lambda version, **cfg: manifest_of(version, {"forge/refs.json": json.dumps(dict(CFG, **cfg))})
NEW = copy(LR + "\n", [[LR]])
AB = {"rules/a.md": "example.com:8080\n", "rules/b.md": "example.com:8080\n"}
ANY = dict(ALLOW, file="rules/*.md")
ROWS = [
    # L-56: the owner-words store is scanned, the record id is named; the carrier locator is exempt
    ({"forge/owner-words.yaml": WORDS % ("words", "see README" + ".md:12")}, {}, ["check"], 1, "W-1: words: line reference README.md:12"),
    # carrier narrowing: a line ref passes only into a pinned SOURCES row or outside the repository; list fields are judged too
    ({"forge/owner-words.yaml": WORDS % ("carrier", "forge/specs/c.md" + ":1901"), "forge/specs/c.md": "### B3 c\n", **SRC1}, {}, ["check"], 0, "green"),
    ({"forge/owner-words.yaml": WORDS % ("carrier", "/Elsewhere/repo/x.md" + ":7")}, {}, ["check"], 0, "green"),
    # slimming pass 3: a moved spec resolves at its archive twin, line number not judged; absent at both is red naming both
    ({"forge/owner-words.yaml": WORDS % ("carrier", "forge/specs/reviews/m.md" + ":9"), "forge/archive/reviews/m.md": "x\n"}, {}, ["check"], 0, "green"),
    ({"forge/owner-words.yaml": WORDS % ("carrier", "forge/specs/reviews/m.md" + ":9")}, {}, ["check"], 1,
     "(absent at forge/specs/reviews/m.md and at forge/archive/reviews/m.md)"),
    ({"forge/owner-words.yaml": WORDS % ("carrier", "forge/specs/s.md" + ":5")}, {}, ["check"], 1, "W-1: carrier: line reference forge/specs/s.md:5"),
    ({"forge/owner-words.yaml": WORDS.replace('"%s": "%s"', '"executed_in": ["a/b.py:9"]')}, {}, ["check"], 1, "W-1: executed_in: line reference a/b.py:9"),
    # L-55: every line of a SOURCES.md table is read or named (row text), a blank line ends a table
    ({"forge/specs/SOURCES.md": TH + "| c.md | %s |\nprose glued\n" % sha("a")}, {}, ["check"], 2, "does not start with a pipe: prose glued"),
    ({"forge/specs/SOURCES.md": TH + "| c.md | %s |\n\nprose\n\n| d.md | %s |\n| e.md | %s |\n" % (sha("a"), sha("b"), sha("b"))}, {}, ["check"], 2, "no file/sha256 header: | d.md"),
    ({"forge/specs/SOURCES.md": TH + "| c.md | %s |\n\n| d.md | %s |\n" % (sha("a"), sha("b"))}, {}, ["check"], 2, "no file/sha256 header: | d.md"),  # F5: one headerless row
    ({"forge/specs/SOURCES.md": TH + "| c.md | %s |\n\nprose\n\n| path | sha256 |\n|--|--|\n| d.md | %s |\n" % (sha("a"), sha("b"))}, {}, ["check"], 0, "green"),
    # card K4 `check --base` and the ci.py road: FORGE_BASE is read as every base job reads it (t-2104 F1: it was ignored)
    (dict(HEAD[0], **{"@base": BASE, "@env": {"FORGE_BASE": "HEAD"}}), HEAD[1], ["check"], 1, "gains token " + P3),
    (dict(HEAD[0], **{"@base": BASE}), HEAD[1], ["check", "--base", "HEAD"], 1, refs.ratchets.ci.BASE_DOOR + "\nrefs: red, 1 findings"),  # t-11000AQF S2: one door, last
    (dict(HEAD[0], **{"@base": BASE}), HEAD[1], ["check", "--base", "nope"], 2, "base nope: not a commit"),
    (dict(copy(LR + "\n", [[LR]])[0], **{"@base": BASE}), copy(LR, [[LR]])[1], ["check", "--base", "HEAD"], 0, "green"),  # a row losing a token
    (dict(HEAD[0], **{"@base": ({**copy(LR, [])[0], "forge/refs.json": None}, {})}), HEAD[1], ["check", "--base", "HEAD"], 1, "new legacy row lists"),
    (dict(HEAD[0], **{"@base": BASE}), HEAD[1], ["legacy", "forge/specs/c.md", "--base", "HEAD"], 0, LR),
    (copy("old " + LR + "\n", [[LR]])[0], copy("", [[LR]])[1], ["check"], 0, "legacy rows not judged against a base"),
    # card K4 / AR-20: a new token is red, an old one never blocks, a swap is red, an edited copy with no row is red
    (copy("one " + LR + " and new " + P3 + "\n", [[LR]])[0], copy("", [[LR]])[1], ["check"], 1, "new line reference"),
    (copy("swapped " + P3 + "\n", [[LR]])[0], copy("", [[LR]])[1], ["check"], 1, "new line reference"),
    (copy("old B77\n", [["B77"]])[0], copy("", [["B77"]])[1], ["check"], 0, "green"),
    (copy("new B78\n", [["B77"]])[0], copy("", [["B77"]])[1], ["check"], 1, "unresolved id: card id B78"),
    (copy("old " + LR + "\n", [])[0], {}, ["check"], 1, "legacy forge/specs/c.md --base"),
    # B20: ONE allow-list rule (judge_list): dead scanner exit 2 before stale; stale red; no reason red (t-2104 F4)
    ({"rules/r.md": "B99 fine\n"}, {"scan": [{"glob": "nomatch/*.md"}], "allow": [ALLOW]}, ["check"], 2, "scanner found nothing"),
    ({"rules/r.md": "B99 fine\n"}, {"allow": [ALLOW]}, ["check"], 1, "stale: rules/r.md::example.com:8080"),
    ({"rules/r.md": "example.com:8080\n"}, {"allow": [dict(ALLOW, reason="")]}, ["check"], 1, "row has no reason"),
    ({"rules/r.md": "example.com:8080\n"}, {"allow": [ALLOW]}, ["check"], 0, "green"),
    # retro sweep 30.12 F8: a glob row allows its token in the files it matches, is stale with no finding, asks one reason
    (AB, {"allow": [ANY]}, ["check"], 0, "green"),
    (dict(AB, **{"rules/b.md": "x.org:90\n"}), {"allow": [ANY]}, ["check"], 1, "line reference x.org:90"),
    (AB, {"allow": [ANY, dict(ANY, file="rules/z/**")]}, ["check"], 1, "stale: rules/z/**::example.com:8080\nrefs: red, 1 findings"),
    ({"rules/a[1].md": AB["rules/a.md"], "rules/a1.md": AB["rules/a.md"]}, {"allow": [dict(ALLOW, file="rules/a[1].md")]}, ["check"], 1,
     "rules/a1.md:1: line reference example.com:8080\nrefs: red, 1 findings"),
    ({"m/a.mjs": "// x\n", "m/sub/b.mjs": "// x\n"}, {"allow": [{"file": "m/*.mjs", "token": "card line", "reason": "r"}]}, ["check"], 1,
     "in the first 3 lines\nrefs: red, 1 findings"),
    (AB, {"allow": [dict(ANY, reason="")]}, ["check"], 1, "row has no reason\nrefs: red, 1 findings"),
    (AB, {"allow": [ANY, dict(ALLOW, file="rules/a.md")]}, ["check"], 0, "green"),
    # card K1, K2, K6 and edges: a key not found exactly once is red; a broken key is red
    ({"rules/r.md": "cites B99\n"}, {}, ["check"], 1, "rules/r.md:1: card id B99 has no heading; " + refs.HEAD_DOOR),  # door by constant (L-162JGZ)
    ({"rules/r.md": "B2\n", "forge/specs/t.md": "### B2 again\n"}, {}, ["check"], 1, "forge/specs/s.md, forge/specs/t.md"),
    ({"forge/specs/t.md": "### B5 f\n- status: deferred\n- status: withdrawn\n"}, {}, ["check"], 1, "forge/specs/t.md: card B5 has two status lines; " + refs.STATUS_DOOR),  # AR-27
    ({"rules/r.md": "cites B1 and B2 plan 3.1 and plan 3\n"}, {}, ["check"], 0, "green"),
    pytest.param({"rules/r.md": "cites plan 3.11, plan 12a and plan 1234 bytes, plan 40,000 bytes\n", PLAN: "### 3. Plan\n11. x\n### 12a. y\n"}, {}, ["check"], 0, "green", id="plan-digits"),
    ({"rules/r.md": "cites plan 3.2\n"}, {}, ["check"], 1, "plan 3.2` does not resolve exactly once; " + refs.PLAN_DOOR),
    ({"rules/r.md": "cites L-7\n"}, {}, ["check"], 1, "cannot resolve L-7: no work list; " + refs.DOOR),
    ({"rules/r.md": "cites L-7\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-7')\n"}, {}, ["check"], 0, "green"),
    ({"rules/r.md": "cites L-8\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-7')\n"}, {}, ["check"], 1, "L-8: not in the list"),
    ({"rules/r.md": "cites L-7\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "sys.exit(3)\n"}, {}, ["check"], 2, "worklist.yaml unreadable"),
    # N2: one id grammar; a tagged L id is read whole, a token that starts like an id and fails the grammar is red
    ({"rules/r.md": "cites L-7KQZ\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-7KQZ')\n"}, {}, ["check"], 0, "green"),
    ({"rules/r.md": "cites L-7\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-7KQZ')\n"}, {}, ["check"], 1, "L-7: not in the list"),
    ({"rules/r.md": "cites L-7KQ\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-7KQ')\n"}, {}, ["check"], 1, "malformed id L-7KQ; " + refs.L_DOOR),
    ({"rules/r.md": "cites L-7kqz\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-7KQZ')\n"}, {}, ["check"], 1, "malformed id L-7kqz"),
    ({"rules/r.md": "cites L-7KQZ-2\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-7KQZ')\n"}, {}, ["check"], 0, "green"),
    ({"rules/r.md": "cites https://x.org/L-7KQ and PL-12\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-1')\n"}, {}, ["check"], 0, "green"),
    ({"rules/r.md": "cites L-07KQZ\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-7KQ')\n"}, {}, ["check"], 1, "malformed id L-07KQZ"),
    ({"t.py": "# card: L-7KQZ\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-7KQZ')\n"}, {}, ["check"], 0, "green"),
    ({"t.py": "# card: L-7KQZ\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-1')\n"}, {}, ["check"], 1, "card line names L-7KQZ: not in the work list"),
    ({"t.py": "# card: L-7KQ\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-7KQ')\n"}, {}, ["check"], 1, "card line names L-7KQ: malformed id"),
    # card K2: line references (an alias for every spec file present, read from the folder: t-2104 F3)
    ({"rules/r.md": "see part4b-2:45 and part5:38-49\n", "forge/specs/20261125-x-spec-part4b-2.md": "x\n", "forge/specs/20261125-x-spec-part5.md": "x\n"},
     {}, ["check"], 1, "line reference part4b-2:45"),
    ({"rules/r.md": "see part8:1\n"}, {}, ["check"], 0, "green"),
    ({"rules/r.md": "see " + LR + " and README.md:12\n", "forge/specs/20261125-x-spec-part2.md": "x\n"}, {}, ["check"], 1, LR),
    ({"rules/r.md": "see example.com:8080\n"}, {}, ["check"], 1, "example.com:8080"),
    ({"rules/r.md": "at 22:20 ~21:38 C:/Bakery https://example.com:8080 sha256:abc kt:A14\n"}, {}, ["check"], 0, "green"),
    ({"rules/r.md": "see logs/journal/s1.jsonl:4\n"}, {}, ["check"], 0, "green"),
    # card K3 card lines: missing red, absent card red, shebang may precede, empty exempt, the widened remark forms (F9 b)
    ({"t.py": "x = 1\n"}, {}, ["check"], 1, "t.py: no `# card: <id>` line"),
    ({"t.py": "# card: B99\n"}, {}, ["check"], 1, "card line names B99: no heading; " + refs.HEAD_DOOR),
    ({"t.py": "#!/usr/bin/python\n# card: B1\n"}, {}, ["check"], 0, "green"),
    ({"t.py": ""}, {}, ["check"], 0, "green"),
    ({"t.mjs": "// card: B2, B1\n"}, {}, ["check"], 0, "green"),
    ({"t.py": "# card: B1 (amends B2)\n"}, {}, ["check"], 0, "green"),
    ({"t.py": "# card: B1 B2\n"}, {}, ["check"], 1, "no `# card: <id>` line"),
    # t-9713 (f): a one-off file names the work-list record it waits on; an id the list lacks is a finding naming it
    ({"t.py": "# card: L-5\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-5')\n"}, {}, ["check"], 0, "green"),
    ({"t.py": "# card: L-5\n", "forge/worklist.yaml": "x\n", "forge/tools/worklist.py": STUB + "print('L-7')\n"}, {}, ["check"], 1, "card line names L-5: not in the work list"),
    ({"t.mjs": "// card: L-5\n"}, {}, ["check"], 1, "card line names L-5: not in the work list"),
    # the card_id row is read and used (t-2104 F6): a form it admits passes, a form it does not admit is exit 2
    ({"t.py": "# card: S1-2\n", "forge/specs/t.md": "### S1-2 x\n"}, {"card_id": "A<n> | B<n> | S<d>-<n>"}, ["check"], 0, "green"),
    ({"t.py": "# card: B1\n"}, {"card_id": "nonsense"}, ["check"], 2, "card_id"),
    # card K5 `cards`: a card with code owns and no file naming it, widened owns lines too (F5); never red
    ({"t.py": "# card: B2\n"}, {}, ["cards"], 0, "not built: B1"),
    ({"forge/specs/t.md": "### B5 five\n- owns (inside accepted cards): forge/tools/five.py\n"}, {}, ["cards"], 0, "not built: B1, B5"),
    # card edges: unreadable inputs are exit 2, naming the input (absent plan copy, refs.json, SOURCES.md, no headings, encoding)
    ({"rules/r.md": "plan 3.1\n", PLAN: None}, {}, ["check"], 2, "rules/r.md"),
    ({"forge/refs.json": "{"}, {}, ["check"], 2, "forge/refs.json"),
    ({"forge/specs/SOURCES.md": "| file | sha256 |\n|--|--|\n| c.md | nothex |\n"}, {}, ["check"], 2, "forge/specs/SOURCES.md"),
    ({"forge/specs/s.md": "no cards\n"}, {}, ["check"], 2, "no card heading"),
    ({"rules/r.md": b"\xff\xfe\n"}, {}, ["check"], 2, "rules/r.md: not UTF-8"),
    # a frozen copy is exempt (its bytes match the recorded sha)
    ({"forge/specs/c.md": "### B3 c\n" + LR + "\n", "forge/specs/SOURCES.md": "| file | sha256 |\n|--|--|\n| c.md | %s |\n" % sha("### B3 c\n" + LR + "\n")},
     {}, ["check"], 0, "green"),
    # B16 class (4) and B20 class (5) with their edges
    ({"AGENTS.md": "# P\n- `rules/r.md`: rules\n", "CLAUDE.md": "x\n", "rules/r.md": "ok\n"}, {}, ["check"], 0, "green"),
    ({"AGENTS.md": "# P\nWorkers must obey.\n", "CLAUDE.md": "x\n"}, {}, ["check"], 1, "holds text, not a pointer"),
    ({"AGENTS.md": "# P\n- `rules/none.md`: gone\n", "CLAUDE.md": "x\n"}, {}, ["check"], 1, "does not exist"),
    ({"CLAUDE.md": "x\n"}, {}, ["check"], 1, "AGENTS.md: absent"),
    # phase 3 spec, section 7: outside the home AGENTS.md is the project's page; a legacy row a release adds is no growth
    ({"AGENTS.md": "# P\nOurs.\n", "CLAUDE.md": "x\n", **data_file(forge_home=False, plan_page=PLAN)}, {}, ["check"], 0,
     "AGENTS.md not judged: a page of the project"),
    (dict(NEW[0], **{"forge/manifest.json": listing("2.0.0", **NEW[1]), "@base": ({**copy("", [])[0], "forge/manifest.json": listing("1.0.0")}, {})}),
     NEW[1], ["check", "--base", "HEAD"], 0, "green"),
    ({"rules/r.md": "x\n"}, {}, ["check"], 0, "AGENTS.md not judged: no CLAUDE.md"),
    ({"rules/r.md": "`rules/r.md` `forge/specs/s.md` `r.md` `<id>.md` `3.1` `e.g.`\n"}, {}, ["check"], 0, "green"),
    ({"rules/r.md": "`rules/gone.md`\n"}, {}, ["check"], 1, "rules/gone.md"),
    ({"rules/r.md": "`gone.md`\n"}, {}, ["check"], 1, "gone.md"),
    # AR-27: a folder before a `::` or `#` cut is red naming the uncut word; a file before a cut and a bare folder stay green
    *[({"rules/r.md": "`%s`\n" % w}, {}, ["check"], 1, "tracked file: %s (door" % w) for w in ("forge/specs#gone.md", "forge/specs/#gone.md", "forge/specs::f")],
    ({"rules/r.md": "`forge/specs/s.md::f` `rules/r.md#anchor` `forge/specs`\n"}, {}, ["check"], 0, "green"),
    ({"rules/r.md": "`C:/Other/repo/rules/r.md`\n"}, {}, ["check"], 0, "green"),
    ({"rules/r.md": "`D:/Elsewhere/x.md`\n"}, {}, ["check"], 0, "not judged: outside the repository"),
    # slimming pass 3: an archived card heading resolves; the archive is not scanned; a path into it passes; two homes are red
    ({"forge/archive/h.md": "### B9 nine\n", "rules/r.md": "B9 `forge/archive/h.md`\n"}, {}, ["check"], 0, "green"),
    ({"forge/archive/h.md": "### B9 nine\nB77 `forge/archive/gone.md`\n"}, {}, ["check"], 0, "green"),
    ({"forge/archive/h.md": "### B1 one\n", "rules/r.md": "B1\n"}, {}, ["check"], 1, "headings in forge/archive/h.md, forge/specs/s.md"),
    ({"rules/r.md": "`forge/archive/gone.md`\n"}, {}, ["check"], 1, "path does not name a tracked file"),
]


def build(tmp, files, cfg):
    for rel, body in files.items():
        if rel.startswith("@"):
            continue
        p = os.path.join(tmp, rel)
        if body is None:
            if os.path.exists(p):
                os.remove(p)
            continue
        os.makedirs(os.path.dirname(p), exist_ok=True)
        with open(p, "wb") as fh:
            fh.write(body if isinstance(body, bytes) else body.encode())


def world(tmp, files, cfg):
    defaults = {"forge/specs/s.md": SPEC, PLAN: "### 3. Plan\n1. x\n", "forge/refs.json": json.dumps(dict(CFG, **cfg))}
    build(tmp, {**defaults, **data_file(plan_page=PLAN), **files}, cfg)


@pytest.mark.parametrize("files,cfg,args,code,says", ROWS, ids=range(len(ROWS)))
def test_refs(tmp_path, capsys, monkeypatch, files, cfg, args, code, says):
    root = str(tmp_path)
    monkeypatch.delenv("FORGE_BASE", raising=False)
    for k, v in files.get("@env", {}).items():
        monkeypatch.setenv(k, v)
    if "@base" in files:
        world(root, files["@base"][0], files["@base"][1])
        git = lambda *a: subprocess.run(["git", "-C", root, "-c", "user.name=t", "-c", "user.email=t@t"] + list(a), check=True, capture_output=True)
        git("init", "-q")
        git("add", "-A")
        git("commit", "-qm", "base")
    world(root, files, cfg)
    assert refs.main(["--root", root] + args) == code
    out = capsys.readouterr().out  # S2: no door on a green check or on a run judged against no base (S4: born)
    assert says in out and (refs.ratchets.ci.BASE_DOOR not in out or code == 1 and "new legacy" not in says and ("--base" in args or "@env" in files))


def test_card_index_keys(tmp_path):  # the Lead's decision (C4-1): two `- keys:` lines are both the card's keys, in file order
    world(str(tmp_path), {"forge/specs/s.md": "### B1 one\n- keys: K1 a\n- keys: K2 b\n### B2 two\n- keys: K3 c\n"}, {})
    idx = refs.card_index(str(tmp_path), rels=["forge/specs/s.md"])
    assert (idx["B1"]["keys"], idx["B2"]["keys"]) == ("- keys: K1 a - keys: K2 b", "- keys: K3 c")


def test_archived_card_keeps_built_state(tmp_path):  # review t-9922 finding 1: owns are read where headings are, so archive is not `not judged`
    world(str(tmp_path), {"forge/archive/b.md": "### B7 seven\n- owns: forge/tools/seven.py\n", "forge/tools/seven.py": "# card: B7\n"}, {})
    subprocess.run(["git", "-C", str(tmp_path), "init", "-q"], check=True)
    subprocess.run(["git", "-C", str(tmp_path), "add", "-A"], check=True)
    nb, nj = refs.card_states(str(tmp_path))
    assert "B7" not in nb + nj
    world(str(tmp_path), data_file(forge_home=False, project_files=["forge/archive/**", "forge/project/**"]), {})
    assert "B7" in refs.card_states(str(tmp_path))[0]  # fix round spec E: outside the home a shipped card line is no evidence


def test_absolute_in_repo_carrier_absent_at_both_names_both(tmp_path, capsys, monkeypatch):  # review t-9940JGZ F3: the absolute form lost the twin note
    root = tmp_path.as_posix()  # a backslash of a Windows path breaks the JSON of WORDS
    monkeypatch.delenv("FORGE_BASE", raising=False)  # CI sets it; the world has no git
    world(root, {"forge/owner-words.yaml": WORDS % ("carrier", root + "/forge/specs/gone.md:5")}, {})
    assert refs.main(["--root", root, "check"]) == 1
    assert "(absent at forge/specs/gone.md and at forge/archive/gone.md)" in capsys.readouterr().out
