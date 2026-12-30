# card: B15
"""Tests of carry.py (card B15), one table per layer, strongest first; every expected word is the card's own (keys K1-K23 and
the edges: LIMITS AT green and BEYOND red, EMPTY AND BROKEN). Fixture roots are built in tmp_path; main() runs in-process."""
import json
import os
import subprocess
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
import carry  # noqa: E402
import test_token_tools as tt  # the fixture of a dispatch call
from helpers import data_file

D = "forge/specs/recon/carry"
SPEC = "### A1 One\n- keys: K1 a; K2 b\n### A2 Two\n### A3 Three\n### B7 Dup\n### B7 Dup\n### B8 Eight\n- keys: K1 a; K2 b\n- keys: prose\n**F5** a spec line\n"
PAGE = "a" * 20
COLS = carry.COLS
RC = {"schema": "rule-cuts/1", "files": ["CLAUDE.md", ".claude/skills/*/SKILL.md"], "keep": 0.6, "prefix": 4, "gist_min": 3,
      "not_confirming": []}  # K24's fixture set
WORDS = json.dumps({"schema": "words/2", "records": [{"id": "W-1", "kind": "word"}, {"id": "W-401KQZ", "kind": "word"}]})
OK = dict(id="XX-1", source="a.md", section="(top)", kind="rule", what=PAGE, verdict="carried", where="A1", proof="A1 K1",
          note="-", searched="-", decider="-", topic="-")


@pytest.fixture(autouse=True)
def clean_env(monkeypatch):  # the CI road sets FORGE_BASE for every job: a row names its own base or none (PR 39, 17 rows red on CI only)
    for k in [k for k in os.environ if k.startswith("GIT_")] + ["FORGE_BASE"]:
        monkeypatch.delenv(k, raising=False)


def row(**kw):
    r = dict(OK, **kw)
    return "| " + " | ".join(r[c] for c in COLS) + " |"


def ledger(rows, head=None, freeze=("a.md",), header="| " + " | ".join(COLS) + " |", **over):
    h = dict(carrier="c1", root="C:/old", glob="*.md", **{"source commit": "abc1234"}, prefix="XX", state="open", blocks="none -- t")
    h.update(head or {})
    h.update(over)
    out = ["# t"] + ["%s: %s" % (k, v) for k, v in h.items() if v is not None and k != "glob"] + ["glob: " + h["glob"]]
    if freeze is not None:
        out += ["<!-- freeze:begin -->"] + ["- %s %s" % (f, "0123456789ab") if not f.startswith("none") else "- " + f
                                           for f in freeze] + ["<!-- freeze:end -->"]
    return "\n".join(out + ["", header, "|---|"] + rows) + "\n"


def world(tmp_path, files, topics=True, base=None):
    for rel, text in dict({"forge/refs.json": json.dumps({"card_id": "A<n> | B<n> | C<d>-<n>"}), "forge/specs/s.md": SPEC,
                           "forge/rule-cuts.json": json.dumps(RC), "forge/owner-words.yaml": WORDS, **data_file(), **(base or {}),
                           **({"forge/worklist-rows.yaml": json.dumps({"kinds": [], "topics": [{"id": "gates", "label": "g"}], "sources": []})} if topics else {})},
                          **{"%s/%s" % (D, k): v for k, v in files.items()}).items():
        p = tmp_path / rel
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_bytes(text if isinstance(text, bytes) else text.encode())
    return str(tmp_path)


def run(root, *args):
    return carry.main(["--root", root] + list(args))


R = lambda **kw: [row(**kw)]
fit = lambda n: "s" * (n - len(row(section="")))  # a section that makes the row line exactly n chars
DROP = dict(verdict="dropped", where="-", proof="-", note="why", decider="spec F5")
NF = dict(verdict="not-found", where="A1", proof="-", searched="words")
TH = "x: y\n## H3 t\n- rows not-found: XX-1\n- rows partly: none\n- verdict: dropped -- why\n- decider: architect 2026-11-26\n"
TD = dict(DROP, decider="architect 2026-11-26 H3")  # K17: a row migrated from theme H3
# expected from: card B15 CHECK KEYS (1)-(2) and K3/K4/K5/K13/K17/K22/K23: a bad cell is red naming the row, a good one green
CELLS = [
    (R(), ""), (R(verdict="odd"), "verdict 'odd'"), (R(kind="odd"), "kind 'odd'"), (R(topic="gates"), ""), (R(topic="zz"), "topic 'zz'"),
    (R(where="A9"), "card A9 gone"), (R(where="B7"), "card B7 gone or twice"), (R(where="L-1"), "L-1 cannot resolve"),
    (R(where="gate g1;A1"), ""), (R(verdict="carried-differently", note="how"), ""),
    (R(verdict="carried-differently"), "needs a non-empty note"), (R(**dict(DROP, note="-")), "needs a non-empty note"),
    (R(**DROP), ""), (R(**dict(DROP, decider="-")), "dropped needs a decider"), (R(**dict(DROP, decider="spec F999")), "does not resolve"),
    (R(**dict(DROP, decider="spec A1")), ""), (R(**dict(DROP, decider="architect 2026-11-26 H3")), "no themes file for c1"),
    (R(where="-"), "carried names no card or L-<n>"), (R(where="gate g1", proof="gate g"), "carried names no card or L-<n>"),
    (R(**dict(NF, where="A9")), "card A9 gone"), (R(**dict(NF, where="A9 part2")), "card A9 gone"), (R(**dict(NF, where="A1 part2")), ""),
    (R(**dict(NF, where="none")), ""),
    (R(**dict(DROP, decider="owner W-99999")), "does not resolve"), (R(**dict(DROP, decider="who")), "decider 'who' is in no form " + carry.DECIDER_DOOR),
    (R(**dict(DROP, note="opposite: F5")), "write it `not-found`"), (R(**dict(DROP, note="opposite: F5", decider="architect 2026-11-26")), ""),
    (R(**dict(NF, searched="-")), "needs a non-empty searched"), (R(**NF), ""), (R(**dict(NF, proof="A1 K1")), "proof is - for verdict"),
    (R(proof="-"), "outside the five forms"), (R(proof="A2 K1"), "not among where"), (R(proof="A1 K9"), "K9 is not on A1"),
    (R(proof="A2 K1", where="A2"), "A2 has no keys line"), (R(proof="B8 K2", where="B8"), ""), (R(proof="gate g"), ""), (R(proof="none -- why"), ""),  # B8: two keys lines (C4-1)
    (R(proof="advice -- p1"), ""), (R(proof="none --"), "outside the five forms"),
    (R(what="x" * 19), "what length"), (R(what="x" * 20), ""), (R(what="x" * 240), ""), (R(what="x" * 241), "what length"),
    (R(note="n" * 300, verdict="carried-differently"), ""), (R(note="n" * 301, verdict="carried-differently"), "note length"),
    (R(searched="s" * 400), ""), (R(searched="s" * 401), "searched length outside 0..400"), (R(proof="gate " + "p" * 155), ""),
    (R(proof="gate " + "p" * 156), "proof length"), (R(section=fit(1200)), ""), (R(section=fit(1201)), "row over 1200"), (R(what=PAGE + "\u0416"), "Cyrillic in what"),
    (["| XX-1 | a | b |"], "3 cells, 12 expected"), ([row() + " x |"], "13 cells"), ([row(what="a|b" + PAGE)], "13 cells"),
    # K26 (D-5.3), K28 (D-5.5), K29 (D-5.6)
    (R(section="Ж", searched="Ж", verdict="carried-differently", note='"Ж" x'), ""),
    (R(verdict="carried-differently", note="Ж"), "Cyrillic outside double quotes in note"),
    (R(verdict="carried-differently", note='"a" "Ж'), "Cyrillic outside"), (R(verdict="carried-differently", note="«Ж»"), "Cyrillic outside"),
    (R(verdict="carried-differently", note="see a.md:12 now"), "note holds a line reference a.md:12: cite the section"),
    (R(verdict="carried-differently", note="see a.md now"), ""),
    (R(**dict(DROP, decider="owner W-401KQZ")), ""), (R(**dict(DROP, decider="owner W-1KQ")), "is in no form"),
    (R(where="L-1KQZ"), "L-1KQZ cannot resolve; " + carry.L_HOME_DOOR),
    (R(**dict(DROP, decider="owner W-1")), ""), (R(**dict(DROP, decider="-", note="W-1")), "dropped needs a decider"),
]


@pytest.mark.parametrize("rows,word", CELLS)
def test_row_cells(tmp_path, rows, word):
    root = world(tmp_path, {"l.md": ledger(rows)})
    red, _ = carry.check(root)
    assert (word in "\n".join(red)) if word else not red


# expected from: card B15 CHECK KEYS (1), (3), K1, K6, K18, K21 and edges EMPTY AND BROKEN / SPLIT: head, limits, coverage, ids
GOOD = R()
many = lambda n: [row(id="XX-%d" % i) for i in range(1, n + 1)]
LEDGERS = [
    ({"l.md": ledger(GOOD)}, ""),
    ({"l.md": ledger(GOOD, carrier=None)}, "head line `carrier:` missing"),
    ({"l.md": ledger(GOOD, **{"source commit": "xyz"})}, "source commit not 7-40 hex"),
    ({"l.md": ledger(GOOD, prefix="x")}, "prefix not 2-3 capitals"),
    ({"l.md": ledger(GOOD, state="done")}, "state is open or inventoried"),
    ({"l.md": ledger(GOOD, freeze=None)}, "freeze block missing"),
    ({"l.md": ledger(GOOD, freeze=("none",))}, "freeze block does not parse"),
    ({"l.md": ledger(GOOD, freeze=("none -- empty carrier",))}, ""),
    ({"l.md": ledger(GOOD, header="| id | source | section | kind | what | forge 2 | where | searched |")}, "migrate (B15)"),
    ({"l.md": ledger(GOOD).replace("| id |", "| nope |")}, "header row missing"),
    ({"l.md": ledger(many(300))}, ""), ({"l.md": ledger(many(301))}, "split the carrier into parts"),
    ({"l.md": ledger(many(301), cap="lifted -- one file a.md")}, ""),
    ({"l.md": ledger(many(301), cap="lifted -- one file a.md", freeze=("a.md", "b.md"))}, "split the carrier into parts"),
    ({"l.md": ledger([row(id="XX-2"), row(id="XX-1")])}, "id XX-1 does not increase in file order"),
    ({"l.md": ledger(GOOD, blocks="A9")}, "blocks A9: no such card"), ({"l.md": ledger(GOOD, blocks="A1..A3, B7")}, "blocks B7: no such card or headed twice"),
    ({"l.md": ledger(GOOD, blocks="A3..A1")}, "blocks A3..A1: range not ascending in one series"),  # N3
    ({"l.md": ledger(GOOD, blocks="none")}, "blocks none needs -- <why>"),  # N4
    *[({"l.md": ledger(GOOD, blocks=b)}, w) for b, w in (("none --", "blocks none needs"), ("none -- ", "blocks none needs"),
                                                         ("none why", "blocks none needs"), ("none -- waits B22", ""))],  # F3
    *[({"l.md": ledger(R(section=fit(n))).replace("\n", "\r\n")}, w) for n, w in ((1200, ""), (1201, "row over 1200"))],  # F1
    ({"l.md": ledger(R(**TD)), "c1-themes.md": TH}, ""),  # part 2 (finding 12): a theme with no verdict is red now
    ({"l.md": ledger(GOOD, state="inventoried", freeze=("a.md", "b.md"))}, "frozen file b.md has no row"),
    ({"l.md": ledger(GOOD, state="inventoried")}, ""),
    ({"l.md": ledger(GOOD), "m.md": ledger(R(id="YY-1"), carrier="c2")}, "prefix XX used by carriers c1 and c2"),
    ({"l.md": ledger(GOOD), "m.md": ledger(R(id="YY-1"), carrier="c2", prefix="YY")}, "frozen path a.md also frozen by"),
    ({"l.md": ledger(GOOD), "m.md": ledger(R(id="XX-2"), part="2 of 2")}, "frozen path a.md also frozen by"),
    ({"l.md": ledger(GOOD), "m.md": ledger(GOOD)}, "id XX-1 repeated"),
    ({"l.md": ledger(GOOD), "m.md": ledger(R(id="XX-2"), freeze=("b.md",), part="2 of 2")}, ""),
    # K30 (D-5.7): the folder's entries
    ({"l.md": ledger(GOOD), "c1-themes.md": "x\n", "topic-person-questions.md": "x\n", "topic-person-questions-assessment.md": "x\n"}, ""),
    ({"l.md": ledger(GOOD), "x-assessment.md": "x\n"}, "x-assessment.md: head line `carrier:` missing"),
    ({"l.md": ledger(GOOD), "notes.txt": "x"}, "notes.txt: the carry folder holds ledgers and <carrier>-themes.md only"),
    ({"l.md": ledger(GOOD), "c9-themes.md": "x\n"}, "c9-themes.md: themes file names no carrier"),
    # K32 (D-6), N1, N2: every pipe line is a header, its separator, a row or red
    ({"l.md": ledger(GOOD + [row(id="YY-5")])}, "l.md:16: table line is not a row: first cell YY-5 is not XX-<n>"),
    ({"l.md": ledger(GOOD + [row(id="XX-2").replace("| XX-2 |", "| XX-2|")])}, ""),
    ({"l.md": ledger(GOOD + [row(id="XX-2 a")])}, "first cell XX-2 a is not XX-<n>"),
    ({"l.md": ledger(GOOD + ["", "| x |"])}, "l.md:17: table line outside the table"),
    ({"l.md": ledger(GOOD + ["", "## x", "| " + " | ".join(COLS) + " |", "|---|", row(id="XX-2")])}, ""),
    ({"l.md": ledger(GOOD + ["", "| " + " | ".join(COLS) + " |", row(id="XX-2")])}, "l.md:17: header with no separator on the next line"),
    # K17 THEMES, the edges' themes-file battery (empty, a heading with no id, a non-id token, CRLF, 10 MB: never a traceback)
    *[({"l.md": ledger(R(**dict(TD, **kw))), "c1-themes.md": t}, w) for t, kw, w in (
        (TH.replace("H3", "H4"), {}, "theme H3 not in c1-themes.md"), (TH.replace("- verdict: dropped -- why\n", ""), {}, "theme H3 has no verdict"),
        (TH + "## H4 u\n- rows partly: XX-1\n", {}, "c1-themes.md: row XX-1 in two themes: H3, H4"),
        (TH.replace("dropped --", "carry --"), {}, "theme H3 is now carry: re-migrate the row"),
        (TH.replace("dropped --", "work-list --"), dict(OK, decider=TD["decider"]), ""),
        (TH.replace("dropped -- why", "split -- dropped: a; carry (B1; x): b"), {}, ""),
        # THEMES: a not-found row noted `theme <id> -> <card>` or `theme <id>: <why>` waits (finding 2); any other note stays red
        *[(TH.replace("dropped -- why", "split -- dropped: a; carry (B1; x): b"), dict(NF, note=n), w) for n, w in (("theme H3 -> C9", ""), ("theme H3: fits neither", ""), ("theme H3 later", "theme H3 is now split"),
                                                  ("theme H4 -> C9", "theme H3 is now split"), ("-", "theme H3 is now split"))],
        # DECIDER FORMS: the row cites the theme's own date; a theme with no `- decider:` line is red (finding 5)
        (TH, dict(decider="architect 1999-01-01 H3"), "theme H3 is decided 2026-11-26: the row says 1999-01-01"),
        *[(TH.replace("architect 2026-11-26\n", d), {}, "theme H3 has no architect <date> decider") for d in ("", "architect 2026-11-26x\n", "owner W-1\n")],
        (TH.replace("dropped -- why", "split -- dropped: a, carry it"), {}, "theme H3: split names one part"),
        (TH.replace("XX-1", "XX-2"), {}, "row XX-1 is not listed in theme H3"), ("", {}, "theme H3 not in"),
        ("## \n" + TH, {}, "c1-themes.md:1: heading with no theme id"), (TH.replace("none", "XX-1 zz"), {}, "zz is no row id"),
        (TH.replace("\n", "\r\n"), {}, ""), (TH + "x" * 10 ** 7, {}, ""))],
    # K19 `same as`: one hop AT green, unequal, missing, a chain of two red
    ({"l.md": ledger(GOOD + [row(id="XX-2", note="same as XX-1")])}, ""),
    ({"l.md": ledger(GOOD + [row(id="XX-2", **dict(DROP, note="same as XX-1"))])}, "same as XX-1: verdict dropped differs from its carried"),
    ({"l.md": ledger(R(note="same as XX-9"))}, "l.md:15: same as XX-9: no such row in carrier c1"),
    ({"l.md": ledger(GOOD + [row(id="XX-2", note="same as XX-1"), row(id="XX-3", note="same as XX-2.")])}, "same as XX-2.: it is itself"),
    *[({"l.md": ledger(GOOD + [row(id="XX-2", note=n)])}, w) for n, w in (("same as", "l.md:16: same as names no row id"),
                                                                           ("same as the old one", "same as names no row id"),
                                                                           ("same as:", "same as names no row id"), ("same as, ", "names no row id"),
                                                                           ("same as: XX-9", "same as XX-9: no such row"), ("same as, XX-1", ""),
                                                                           ("same assessment", ""))],  # N2; r3 F3: `same as` ends at a word
]


@pytest.mark.parametrize("files,word", LEDGERS)
def test_ledgers(tmp_path, files, word):
    root = world(tmp_path, files)
    red, _ = carry.check(root)
    assert (word in "\n".join(red)) if word else not red


@pytest.mark.parametrize("extra,keys", [("- verdict: carry -- x\n- verdict: dropped -- y\n", ("decider", "verdict")),
                                        ("", ("decider",))])  # r3 F2: the decider twice alone, rows not judged on the last date
def test_theme_lines_twice(tmp_path, extra, keys):  # N1, the Lead's decision: one red per theme and name; the theme's rows are not judged
    th = TH + "- decider: architect 2026-12-01\n" + extra
    red, _ = carry.check(world(tmp_path, {"l.md": ledger(R(**TD)), "c1-themes.md": th}))
    assert red == ["%s/c1-themes.md: theme H3 has two %s lines" % (D, k) for k in keys]


@pytest.mark.parametrize("extra,word", [(0, ""), (1, "split the carrier into parts")])  # AT 150000 bytes green, 150001 red
def test_bytes_limit(tmp_path, extra, word):
    text = ledger(GOOD)
    red, _ = carry.check(world(tmp_path, {"l.md": text + "x" * (carry.BYTES_MAX - len(text.encode()) + extra)}))
    assert (word in "\n".join(red)) if word else not red


NOTE = "advice content needs review: pages_check verifies index coverage and page structure only"


@pytest.mark.parametrize("index,proof,shown", [(0, "advice -- p1", 1), (1, "advice -- p1", 1), (0, "ok", 0)])
def test_advice_note(tmp_path, index, proof, shown):  # the note ignores the index file; only advice rows raise it
    base = {"factory/data/craft-pages.yaml": "pages: []\n"} if index else None
    _, notes = carry.check(world(tmp_path, {"l.md": ledger(R(proof=proof))}, base=base))
    assert (NOTE in notes) == bool(shown)


def test_notes(tmp_path):  # K22: topic `-` is a counted line, never red; advice proofs before C2-1's file is a line
    red, notes = carry.check(world(tmp_path, {"l.md": ledger(R(proof="advice -- p1"))}))
    assert not red and "topic not set: 1 rows" in notes and NOTE in notes


# expected from: card B15 K24 (D-5.1) and K25 (D-5.2) as written; XX-1 names `Worker duties`, the row under test is XX-5
WD, JR = "CLAUDE.md::Worker duties", "CLAUDE.md::Journal, sessions and retro"
MD = "# R\n## Worker duties\ncarry: XX-1\n   ## Journal, sessions and retro\n#Nohead\n## Twice\n## Twice\n```\n## Fenced\ncarry: XX-9\n```\n"
X5 = lambda where, proof="rule", **kw: [row(id="XX-5", where=where, proof=proof, **kw)]
CAL = "forge/calibration.md::Calibration carry list"
OF = "forge/rule-origins.md"  # spec 20261224 rules-round, Node C item 3: `## <file>::<heading>` there IS the place
O = lambda body: {"CLAUDE.md": MD.replace("carry: XX-1\n", ""), OF: "# o\n" + body}


@pytest.mark.parametrize("rows,md,files,word,note", [
    (X5(JR), MD, None, "", "rows not on a carry: line: 1 (%s 1)" % JR), (X5(WD + " + " + JR), MD, None, "", ""),
    (X5("CLAUDE.md::Worker Duties"), MD, None, 'where CLAUDE.md::Worker Duties: heading "Worker Duties" stands 0 times in CLAUDE.md: exactly once', ""),
    (X5("CLAUDE.md::Nohead"), MD, None, '"Nohead" stands 0 times', ""), (X5("CLAUDE.md::Twice"), MD, None, '"Twice" stands 2 times', ""),
    (X5("CLAUDE.md::Fenced"), MD, None, '"Fenced" stands 0 times', ""),
    (X5(".claude/skills/x/SKILL.md::A"), MD, None, ".claude/skills/x/SKILL.md is not tracked", ""),
    (X5(CAL), MD, None, "where %s: forge/calibration.md is no rule file (not in the files of forge/rule-cuts.json or its twin in forge/project; door: the owner's "
     "word, then the commit line ratchet-raise: rule-cuts.json files -- <W-n>)" % CAL, ""),
    (X5(CAL), MD, RC["files"] + ["forge/calibration.md"], "", ""), (X5("forge/tools/x.py::f"), MD, None, "x.py is no rule file", ""),
    (X5(".claude/skills/g/SKILL.md::1. Git"), MD, None, "", ""),
    ([], MD.replace("carry: XX-1\n", ""), None, "", "rows not on a carry: line: 1 (%s 1)" % WD),
    ([], MD.replace("carry: XX-1", "carry: XX-1, XX-9"), None, "CLAUDE.md::Worker duties: carry id XX-9 is in no ledger", ""),
    ([row(id="XX-9", **dict(DROP, where=WD))], MD.replace("carry: XX-1", "carry: XX-1, XX-9"),
     None, "carry id XX-9 has no carried row naming this section", ""),
    (X5("A1 + " + WD), MD, None, "proof rule needs every where to be <rule file>::<heading>: A1", ""),
    (X5("A1 + " + WD, "A1 K1"), MD, None, "", ""), ([], "carry: XX-7\n" + MD, None, "CLAUDE.md: carry line above the first heading", ""),
    ([], MD + "## Other\ncarry: XX-1\n", None, "CLAUDE.md::Other: carry id XX-1 has no carried row naming this section", ""),
    (X5("CLAUDE.md::(top)"), "#\ncarry: XX-5\n" + MD, None, "", ""),  # F2 (W3): a bare `#` is walk's `(top)`
    ([], O("## CLAUDE.md::Gone\ncarry: XX-1\n"), RC["files"] + [OF], "\nCLAUDE.md::Gone: carry id XX-1 has no carried row", ""),
    ([], O("## %s\ncarry: XX-1\n## CLAUDE.md::Twice\ncarry: XX-1\n" % WD), RC["files"] + [OF], "\nCLAUDE.md::Twice: carry id XX-1 has", ""),
    ([], O("## Worker duties\ncarry: XX-1\n"), RC["files"] + [OF], "%s::Worker duties: carry id XX-1 has" % OF, ""),
    # N8 draft section 6, T4: a page only the twin's `files` names is judged
    ([], {"CLAUDE.md": MD, "forge/extra.md": "## X\ncarry: XX-1\n", "forge/project/rule-cuts.json": json.dumps({"files": ["forge/extra.md"]})},
     None, "forge/extra.md::X: carry id XX-1 has no carried row naming this section", ""),
])
def test_rule_homes(tmp_path, rows, md, files, word, note):
    root = world(tmp_path, {"l.md": ledger([row(where=WD, proof="rule")] + rows)}, base={
        **(md if isinstance(md, dict) else {"CLAUDE.md": md}), "forge/calibration.md": "# C\n## Calibration carry list\n", ".claude/skills/g/SKILL.md": "## 1. Git\n",
        "forge/rule-cuts.json": json.dumps(dict(RC, files=files or RC["files"]))})
    git(root, "init", "-q")
    git(root, "add", "-A")
    (tmp_path / ".claude/skills/x").mkdir(parents=True)
    (tmp_path / ".claude/skills/x/SKILL.md").write_text("## A\n")  # on disk, untracked
    red, notes = carry.check(root)
    assert ((word in "\n" + "\n".join(red)) if word else not red) and note in "\n".join(notes), (red, notes)


@pytest.mark.parametrize("rc,code,word", [  # K24: no set is exit 2, never an empty green set; F4: other keys are B22's
    (None, 2, "forge/rule-cuts.json: absent"), (json.dumps(dict(RC, files=[])), 2, "files absent or malformed"),
    (json.dumps(dict(RC, files="CLAUDE.md")), 2, "files absent or malformed"), ("{", 2, "forge/rule-cuts.json: not valid JSON"),
    (json.dumps(dict(RC, keep=5)), 0, "carry: green")])
def test_rule_cuts_unread(tmp_path, capsys, rc, code, word):
    root = world(tmp_path, {"l.md": ledger(GOOD)}, base={"forge/rule-cuts.json": rc or ""})
    os.remove(os.path.join(root, "forge/rule-cuts.json")) if rc is None else None
    assert run(root, "check") == code and word in capsys.readouterr().out


def test_exception_names_the_ledger(tmp_path, capsys, monkeypatch):  # K32: an exception inside one ledger -> exit 2 naming it
    monkeypatch.setattr(carry, "row_findings", lambda *a: 1 / 0)
    assert run(world(tmp_path, {"l.md": ledger(GOOD)}), "check") == 2
    assert "cannot judge: %s/l.md: ZeroDivisionError" % D in capsys.readouterr().out


# expected from: edges (non-UTF-8 or BOM -> exit 2 naming file and offset; folder absent -> exit 2; --final: every not-found row
# red, an empty set exit 2; topics before B11 is a line, not red) and K16
@pytest.mark.parametrize("files,args,code,word", [
    ({"l.md": b"ab\xff"}, ["check"], 2, "not UTF-8 at byte offset 2"), ({"l.md": b"\xef\xbb\xbfx"}, ["check"], 2, "BOM"),
    ({}, ["check", "--final"], 2, "unknown is never zero"), ({"l.md": ledger(R(**NF))}, ["check"], 0, "green"),
    ({"l.md": ledger(R(**NF))}, ["check", "--final"], 1, "not-found row XX-1 under --final"),
    ({"l.md": ledger(GOOD)}, ["check", "--final"], 0, "green"), ({"l.md": ledger(R(topic="zz"))}, ["check"], 1, "red, 1 findings"),
    ({"l.md": ledger(R(**TD)), "c1-themes.md": b"\xff"}, ["check"], 2, "c1-themes.md: not UTF-8 at byte offset 0"),  # K17
    ({"l.md": ledger(GOOD)}, ["check"], 0, "headings not judged: no source root\nparts union not judged: no carrier glob"),  # check (4), SPLIT
    ({"l.md": ledger(R(**dict(NF, where="none")) + [row(id="XX-2", **NF)])}, ["unplaced"], 0, "XX-1 (c1): %s\n" % PAGE),
    ({"l.md": ledger(R(**NF))}, ["unplaced"], 0, "none"),
])
def test_main(tmp_path, capsys, files, args, code, word):
    root = world(tmp_path, files)
    if not files:
        os.makedirs(os.path.join(root, D), exist_ok=True)
    assert run(root, *args) == code and word in capsys.readouterr().out


def test_folder_absent_and_no_topics(tmp_path, capsys):
    root = world(tmp_path, {}, topics=False)
    assert run(root, "check") == 2 and "ledger folder absent" in capsys.readouterr().out
    world(tmp_path, {"l.md": ledger(GOOD)}, topics=False)
    assert run(root, "check") == 0 and "topic not judged: no worklist-rows.yaml (B11)" in capsys.readouterr().out


# expected from: card B15 DISPATCH, K2, K3, K12, K14: rows --card refuses on a not-found/waits-owner row or an open `blocks`
OPEN = ledger(R(id="XX-2", source="a.md"), blocks="A1, B7..B8", freeze=("a.md", "b.md"))
WAIT = R(**dict(NF, where="A1")) + [row(id="XX-3", **dict(NF, where="A2"))]


@pytest.mark.parametrize("files,card,code,word", [
    ({"l.md": ledger(WAIT)}, "A1", 1, "blocked: A1: rows XX-1 (c1) without a verdict; door: the Architect writes their verdicts (B15)"),
    ({"l.md": ledger(R(**NF)), "m.md": ledger(R(id="YY-1", **NF), carrier="c2", prefix="YY", freeze=("b.md",))}, "A1", 1, "rows XX-1 (c1); YY-1 (c2)"),
    ({"l.md": ledger(R(**dict(NF, where="A1 part2")))}, "A1", 1, "blocked: A1: rows XX-1 (c1)"),
    ({"l.md": ledger(["| XX-1 | a.md | (top) | rule | what is here | found | A1 | words |"])}, "A1", 1,
     "blocked: A1: row XX-1 not in the card form; door: migrate (B15)"),
    ({"l.md": ledger(["| XX-1 | a.md | (top) | rule | what is here | found | A2 | words |"])}, "A1", 0, "carry: A1 -- none"),
    ({"l.md": ledger(R(id="XX-2"), blocks="A1..A3")}, "A2", 1, "blocked: A2: carrier c1 not inventoried"),
    ({"l.md": ledger(R(**dict(NF, where="A2")))}, "A1", 0, "carry: A1 -- none"),
    ({"l.md": ledger(R(**dict(NF, verdict="waits-owner", note="q")))}, "A1", 1, "blocked: A1: rows XX-1"),
    ({"l.md": OPEN}, "A1", 1, "blocked: A1: carrier c1 not inventoried (1/2 files); door: inventory it (B15)"),
    ({"l.md": OPEN}, "B7", 1, "blocked: B7"), ({"l.md": OPEN}, "B8", 1, "blocked: B8"), ({"l.md": OPEN}, "A2", 0, "carry: A2 -- none"),
    ({"l.md": ledger(GOOD, blocks="none -- t")}, "A1", 0, "carry: A1 -- XX-1"),
    ({"l.md": ledger(GOOD)}, "A1", 0, ""),
    ({"l.md": ledger(GOOD + [row(id="YY-5", **NF)])}, "A1", 1, "blocked: A1: line 16 of %s/l.md is not a row and names A1" % D),
])
def test_rows(tmp_path, capsys, files, card, code, word):
    assert run(world(tmp_path, files), "rows", "--card", card) == code and word in capsys.readouterr().out


def test_rows_critic_and_handback(tmp_path, capsys):
    root = world(tmp_path, {"l.md": ledger(GOOD + [row(id="XX-2", **DROP, ) .replace("spec F5", "spec F5")])})
    assert run(root, "rows", "--card", "A1", "--for", "critic") == 0
    assert capsys.readouterr().out.strip() == "XX-1: %s | A1 K1" % PAGE
    hb = tmp_path / "hb.md"
    hb.write_text("carry: XX-1 -> x\n")
    assert run(root, "rows", "--card", "A1", "--handback", str(hb)) == 0
    hb.write_text("nothing\n")
    assert run(root, "rows", "--card", "A1", "--handback", str(hb)) == 1
    assert "no carry line in the hand-back: XX-1" in capsys.readouterr().out
    assert run(str(tmp_path / "none"), "rows", "--card", "A1") == 2


def git(cwd, *a):
    return subprocess.run(["git", "-C", str(cwd)] + list(a), capture_output=True, text=True, check=True).stdout.strip()


# expected from: card B15 CHECK KEYS (5) and K18 (an id gone against the base is red, an id moved between parts is green)
TWO = GOOD + R(id="XX-2")
# door: the dispatch's edge K2 (one door line after the row-gone findings; none without one, also on a red of other findings)
@pytest.mark.parametrize("after,word,doors", [
    ({"l.md": ledger(TWO)}, "", 0), ({"l.md": ledger(R(id="XX-3"))}, "row XX-1 present at the base is gone", 1),
    ({"l.md": ledger(R(id="XX-3"), freeze=("b.md",)), "m.md": ledger(TWO, part="2 of 2")}, "", 0),
    ({"l.md": ledger(TWO + GOOD)}, "id XX-1 repeated", 0),
])
def test_base(tmp_path, after, word, doors):
    root = world(tmp_path, {"l.md": ledger(TWO)})
    git(root, "init", "-q")
    git(root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x")
    git(root, "add", "-A")
    git(root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "base")
    base = git(root, "rev-parse", "HEAD")
    os.remove(os.path.join(root, D, "l.md"))
    world(tmp_path, after)
    red, _ = carry.check(root, base)
    assert (word in "\n".join(red)) if word else not red
    lines = "\n".join(red).split("\n")
    assert lines.count(carry.worklist.BASE_DOOR) == doors and (not doors or lines[-1] == carry.worklist.BASE_DOOR)


# expected from: card B15 FILES (freeze is written only by carry.py freeze from git ls-tree of the source commit, never the
# working tree; `glob: !x` excludes; an empty carrier is `- none -- <why>`)
def test_freeze(tmp_path, capsys):
    old = tmp_path / "old"
    (old / "d").mkdir(parents=True)
    (old / "d" / "a.md").write_text("one")
    (old / "d" / "b.md").write_text("two")
    git(old, "init", "-q")
    git(old, "add", "-A")
    git(old, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "o")
    (old / "d" / "a.md").write_text("changed after the commit")  # the working tree is never read
    sha = git(old, "rev-parse", "HEAD")
    root = world(tmp_path / "r", {"l.md": ledger(GOOD, freeze=None, glob="d/*.md", **{"source commit": sha})})
    path = D + "/l.md"
    assert run(root, "freeze", path, "--source-root", str(old)) == 0
    text = open(os.path.join(root, path), encoding="utf-8").read()
    blob = git(old, "rev-parse", "%s:d/a.md" % sha)[:12]
    assert "- d/a.md %s" % blob in text and "- d/b.md " in text and text.count("freeze:begin") == 1
    text = text.replace("glob: d/*.md", "glob: d/*.md\nglob: !d/b.md")
    open(os.path.join(root, path), "w", encoding="utf-8").write(text)
    assert run(root, "freeze", path, "--source-root", str(old)) == 0
    assert "d/b.md" not in open(os.path.join(root, path), encoding="utf-8").read().split("freeze:end")[0].split("glob: !d/b.md")[1]
    text = open(os.path.join(root, path), encoding="utf-8").read().replace("glob: d/*.md", "glob: zz/*")
    open(os.path.join(root, path), "w", encoding="utf-8").write(text)
    assert run(root, "freeze", path, "--source-root", str(old)) == 0
    assert "- none -- empty carrier" in open(os.path.join(root, path), encoding="utf-8").read()
    text = open(os.path.join(root, path), encoding="utf-8").read().replace(sha, "deadbee")
    open(os.path.join(root, path), "w", encoding="utf-8").write(text)
    assert run(root, "freeze", path, "--source-root", str(old)) == 2 and "unknown in" in capsys.readouterr().out


# expected from: card B15 TOOL, K9 (`dropped` by topic, then `proof waived`, `deferred card`, `waits-owner`), K20 (A4 deferred),
# WORLDS (`waiting`: cards x open carriers from the heads)
VIEW = ledger([row(**dict(DROP, topic="gates")), row(id="XX-2", **DROP), row(id="XX-3", where="A4", proof="none -- why"),
               row(id="XX-4", **dict(NF, verdict="waits-owner", note="q", decider="owner?")), row(id="XX-5", where="A5")], blocks="A1, A3")
SPEC4 = SPEC + "### A4 Four\n- status: deferred\n### A5 Five\n- status: withdrawn\n"  # FIDELITY: both statuses


@pytest.mark.parametrize("cmd,topics,out", [
    ("dropped", True, "gates:\n  XX-1: why | spec F5\ntopic not set:\n  XX-2: why | spec F5\nproof waived:\n  XX-3: none -- why | -\n"
     "deferred card:\n  XX-3: A4 (carried)\n  XX-5: A5 (carried)\nwaits-owner:\n  XX-4: q | owner?\n"),
    ("dropped", False, "topic not judged: no worklist-rows.yaml (B11)\ngates:\n"),
    ("waiting", True, "A1: c1, c2\nA3: c1\ndeferred card:\n  XX-3: A4 (carried)\n  XX-5: A5 (carried)\n"),
])
def test_views(tmp_path, capsys, cmd, topics, out):
    m = ledger(R(id="YY-1"), carrier="c2", prefix="YY", freeze=("b.md",), blocks="A1")
    root = world(tmp_path, {"l.md": VIEW, "m.md": m, "n.md": ledger([], carrier="c3", prefix="ZZ", state="inventoried", blocks="A2")},
                 topics=topics, base={"forge/specs/s.md": SPEC4})
    assert run(root, cmd) == 0 and capsys.readouterr().out.startswith(out)


# expected from: card B15 K15 and edges LATE: built = refs.py cards does not list it `not built` (A1 named by a code file);
# A2 owns no code (`state not judged`, never built); A3 owns code no file names (not built); an unknown --since ref is exit 2
def test_late(tmp_path, capsys):
    spec = SPEC.replace("### A2", "- owns: forge/tools/x.py\n### A2").replace("### A3 Three\n", "### A3 Three\n- owns: forge/tools/y.py\n")
    rc = json.dumps({"card_id": "A<n> | B<n> | C<d>-<n>", "code_kinds": [{"glob": "forge/tools/*.py", "comment": "#"}]})
    rows = R(**NF) + [row(id="XX-2", **dict(NF, where="A2")), row(id="XX-3", **dict(NF, where="A3"))]
    base = {"forge/specs/s.md": spec, "forge/refs.json": rc}
    root = world(tmp_path, {"l.md": ledger(rows)}, base=base)
    assert run(root, "late") == 0
    assert capsys.readouterr().out == "none built\nadded after acceptance not judged: no --since\nstate not judged: A2\n"
    (tmp_path / "forge/tools").mkdir(parents=True)
    git(root, "init", "-q")
    git(root, "add", "-A")
    git(root, "rm", "--cached", "-q", "forge/refs.json")
    git(root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "c0")
    git(root, "add", "-A")
    git(root, "rm", "--cached", "-q", "forge/project/project.json")  # c1 is older than the data file, and judged all the same
    git(root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "c1")
    (tmp_path / "forge/tools/x.py").write_text("# card: A1\n")
    git(root, "add", "-A")
    git(root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "base")
    world(tmp_path, {"l.md": ledger(rows + [row(id="XX-4"), row(id="XX-5", where="A2", proof="none -- x")])}, base=base)
    assert run(root, "late", "--since", "HEAD") == 0
    assert capsys.readouterr().out == "late: A1 -- XX-1\nlate since HEAD: A1 -- XX-4\nstate not judged: A2\n"
    assert run(root, "late") == 0 and "added after acceptance not judged: no --since" in capsys.readouterr().out
    assert run(root, "late", "--since", "nope") == 2 and "nope" in capsys.readouterr().out
    # a card built now but not at the ref is no late row since it (A1: x.py is new in the last commit); a refusal from the tree
    # at the ref names the ref (finding 8: no forge/refs.json there)
    assert run(root, "late", "--since", "HEAD~1") == 0 and "late since" not in capsys.readouterr().out
    assert run(root, "late", "--since", "HEAD~2") == 2 and "cannot judge: --since HEAD~2: forge/refs.json" in capsys.readouterr().out


# expected from: card B15 CHECK KEYS (4): every heading of a frozen file covered (a row's section or a no-mechanism line);
# a blob that differs from its freeze line -> `source moved since freeze: raise source commit, then freeze`; the old repository is read by git only
def commit(repo, msg="o"):
    git(repo, "add", "-A")
    git(repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", msg)
    return git(repo, "rev-parse", "HEAD")


def test_source_root(tmp_path):
    old = tmp_path / "old"
    old.mkdir()
    (old / "a.md").write_text("# A\n## One\n```\n## Fenced\n```\n## Two\n")
    git(old, "init", "-q")
    sha = commit(old)
    blob = git(old, "rev-parse", "HEAD:a.md")[:12]
    text = ledger([row(source="a.md", section=s, id="XX-%d" % i) for i, s in ((1, "A"), (2, "One"))], root=str(old),
                  **{"source commit": sha}).replace("0123456789ab", blob)
    root, two = world(tmp_path / "r", {"l.md": text}), '%s/l.md: heading "Two" of a.md has no row or no-mechanism line' % D
    red, notes = carry.check(root, source_root=str(old))
    assert red == [two] and "parts union not judged: no carrier glob" in notes  # SPLIT: the line prints with a source root too
    for same in (str(old) + "/", str(old).upper() if os.name == "nt" else str(old)):  # the Lead's root rule: equal paths judge
        world(tmp_path / "r", {"l.md": text.replace(str(old), same)})
        assert carry.check(root, source_root=str(old))[0] == [two]
    for line in ("- a.md :: Two -- why", "- *.md :: (files) -- why"):  # a no-mechanism line; a `(files)` group line
        world(tmp_path / "r", {"l.md": text.replace("\n\n|", "\n%s\n\n|" % line)})
        assert carry.check(root, source_root=str(old))[0] == []
    (old / "a.md").write_text("moved")
    (old / "b.md").write_text("new")
    commit(old, "o2")
    ghost = text.replace("<!-- freeze:end -->", "- ghost.md 0123456789ab\n<!-- freeze:end -->")  # frozen, not taken at the commit
    world(tmp_path / "r", {"l.md": ghost})
    assert carry.check(root, source_root=str(old))[0] == [
        "%s/l.md: a.md: source moved since freeze: raise source commit, then freeze" % D,
        "%s/l.md: ghost.md: frozen files differ from the globs at the source commit: re-freeze" % D, two]
    world(tmp_path / "r", {"l.md": ghost.replace(str(old), "C:/elsewhere")})  # N3: another root: no heading, moved or frozen red
    red, notes = carry.check(root, source_root=str(old))
    assert red == [] and "source not judged: %s/l.md root C:/elsewhere is not the source root" % D in notes


# expected from: card B15 WORLDS / HEAD (`root: <repo>/<folder>`): a file in a subfolder source root is read; a file git cannot
# show is exit 2 naming it (an unread source file never reads as a file with no headings)
def test_source_subfolder(tmp_path, capsys):
    old = tmp_path / "old"
    (old / "sub").mkdir(parents=True)
    (old / "sub/a.md").write_text("# A\n## One\n## Two\n")
    git(old, "init", "-q")
    sha, sub = commit(old), str(old / "sub")
    blob = git(old, "rev-parse", "HEAD:sub/a.md")[:12]
    text = ledger([row(source="a.md", section="A")], root=sub, glob="a.md", **{"source commit": sha}).replace("0123456789ab", blob)
    root = world(tmp_path / "r", {"l.md": text})
    red = carry.check(root, source_root=sub)[0]
    assert [h.split('"')[1] for h in red] == ["One", "Two"]
    git(old, "update-index", "--add", "--cacheinfo", "160000,%s,sub/g.md" % ("1" * 40))
    git(old, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "g")  # a gitlink: listed by ls-tree, no blob to show
    text = ledger([row(source="a.md", section="A")], root=sub, glob="*.md", freeze=("a.md", "g.md"),
                  **{"source commit": git(old, "rev-parse", "HEAD")})
    world(tmp_path / "r", {"l.md": text})
    assert run(root, "check", "--source-root", sub) == 2 and "g.md" in capsys.readouterr().out


def test_card_index_reads_keys_status_and_twice(tmp_path):  # card B15: B13's resolver exported (heading twice = two files);
    import refs  # the Lead's decision (t-2123 status analog): the FIRST status line is read, a second is red in refs check
    root = world(tmp_path, {}).replace("\\", "/")
    open(os.path.join(root, "forge/specs/s.md"), "a").write("### C1-1 Z\n- status: deferred\n- status:\n")
    idx = refs.card_index(root)
    assert idx["C1-1"]["status"] == "deferred" and len(idx["B7"]["files"]) == 2 and idx["A1"]["keys"].startswith("- keys: K1")


def test_unreadable_topics_are_exit_2_in_every_command(tmp_path, capsys):  # AR-28: `dropped` reads topics as `check` does
    root = world(tmp_path, {"l.md": ledger(GOOD)})
    (tmp_path / "forge/worklist-rows.yaml").write_text("{")
    assert [run(root, c) for c in ("check", "dropped")] == [2, 2] and "worklist" in capsys.readouterr().out


# dispatch.py's calls of this tool: here, since the general tests ship without it (recon 20261228-L-705ZSB-release-tree-spike)
# the header and its separator: carry.py parse reads a row only under them (D-6); without them the row was a stray and three
# rows of this file were red at the B15 parent already (found at the merge seam t-2123)
LEDGER = ("| id | source | section | kind | what | verdict | where | proof | note | searched | decider | topic |\n|---|\n"
          "| XX-1 | a | (top) | rule | what | carried | A1;B2 | A1 K1 | - | - | - | - |\n")
CARD = lambda c: tt.NOCARD[:-2] + ["--card", c, "--test", "t"]


def with_ledger(tmp_path, text):
    folder = tmp_path / "forge" / "specs" / "recon" / "carry"
    folder.mkdir(parents=True)
    (folder / "x.md").write_text(text)


# expected from: card B15 DISPATCH and K8 (new --card prints `carry:` by calling carry.py rows; a refusal or an absent folder makes new exit 1)
@pytest.mark.parametrize("args,ledger,code,word", [
    (CARD("A1"), None, 1, "ledger folder absent"),
    (CARD("A1"), LEDGER, 0, "carry: A1 -- XX-1"),
    (CARD("B2"), LEDGER.replace("carried |", "not-found |"), 1, "blocked: B2: rows XX-1"),
    (CARD("C9"), LEDGER, 0, "carry: C9 -- none"),
])
def test_dispatch_new_carry(tmp_path, args, ledger, code, word):
    if ledger:
        with_ledger(tmp_path, ledger)
    tt.seeded(tmp_path)
    tt.put(tmp_path, "a.py", b"")
    got, out = tt.run("dispatch.py", args + ["--owns", str(tmp_path).replace("\\", "/") + "/a.py"], tmp_path)
    assert got == code and word in out
    assert any(x["event"] == "prepare" for x in tt.jlines(tmp_path)) == (code == 0)  # D-4: a carry refusal writes nothing


@pytest.mark.parametrize("ids,word", [("XX-1", "ok"), ("XX-9", "XX-9 is in no ledger")])
def test_dispatch_check_carry_ids(tmp_path, ids, word):
    with_ledger(tmp_path, LEDGER)
    text = tt.full(tmp_path).replace("carry: A1 -- skipped: s", "carry: A1 -- " + ids)
    assert word in tt.run("dispatch.py", ["check", "-"], tmp_path, text.encode())[1]


def test_new_names_the_card_refusal_beside_the_others(tmp_path, capsys):
    import dispatch
    tt.keyed(tmp_path)
    # an unknown role, an empty --owns entry and a card this root cannot judge: all three named, exit 2 (a form problem beats exit 1)
    assert dispatch.main(["--root", str(tmp_path), "new", "--role", "nobody", "--owns", "", "--card", "NO-SUCH-CARD", "--session", "s1"]) == 2
    out = capsys.readouterr().out
    assert out.startswith("3 problems in one call") and "unknown role" in out and "empty entry" in out and "cannot judge" in out, out
