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

D = "forge/specs/recon/carry"
SPEC = "### A1 One\n- keys: K1 a; K2 b\n### A2 Two\n### A3 Three\n### B7 Dup\n### B7 Dup\n### B8 Eight\n**F5** a spec line\n"
PAGE = "a" * 20
COLS = carry.COLS
OK = dict(id="XX-1", source="a.md", section="(top)", kind="rule", what=PAGE, verdict="carried", where="A1", proof="A1 K1",
          note="-", searched="-", decider="-", topic="-")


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
    return "\n".join(out + ["", header, "|---|", ""] + rows) + "\n"


def world(tmp_path, files, topics=True):
    for rel, text in dict({"forge/refs.json": json.dumps({"card_id": "A<n> | B<n> | C<d>-<n>"}), "forge/specs/s.md": SPEC,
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
    (R(**dict(DROP, decider="owner W-99999")), "does not resolve"), (R(**dict(DROP, decider="who")), "decider 'who' is in no form"),
    (R(**dict(DROP, note="opposite: F5")), "write it `not-found`"), (R(**dict(DROP, note="opposite: F5", decider="architect 2026-11-26")), ""),
    (R(**dict(NF, searched="-")), "needs a non-empty searched"), (R(**NF), ""), (R(**dict(NF, proof="A1 K1")), "proof is - for verdict"),
    (R(proof="-"), "outside the four forms"), (R(proof="A2 K1"), "not among where"), (R(proof="A1 K9"), "K9 is not on A1"),
    (R(proof="A2 K1", where="A2"), "A2 has no keys line"), (R(proof="gate g"), ""), (R(proof="none -- why"), ""),
    (R(proof="advice -- p1"), ""), (R(proof="none --"), "outside the four forms"),
    (R(what="x" * 19), "what length"), (R(what="x" * 20), ""), (R(what="x" * 240), ""), (R(what="x" * 241), "what length"),
    (R(note="n" * 300, verdict="carried-differently"), ""), (R(note="n" * 301, verdict="carried-differently"), "note length"),
    (R(searched="s" * 200), ""), (R(searched="s" * 201), "searched length"), (R(proof="gate " + "p" * 155), ""),
    (R(proof="gate " + "p" * 156), "proof length"), (R(section=fit(1200)), ""), (R(section=fit(1201)), "row over 1200"), (R(what=PAGE + "\u0416"), "Cyrillic"),
    (["| XX-1 | a | b |"], "3 cells, 12 expected"), ([row() + " x |"], "13 cells"), ([row(what="a|b" + PAGE)], "13 cells"),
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
    ({"l.md": ledger(GOOD, blocks="A9")}, "blocks A9: no such card"), ({"l.md": ledger(GOOD, blocks="A1..A3, B7")}, ""),
    ({"l.md": ledger(R(**dict(DROP, decider="architect 2026-11-26 H3"))), "c1-themes.md": "## H3 t\n"}, ""),
    ({"l.md": ledger(GOOD, state="inventoried", freeze=("a.md", "b.md"))}, "frozen file b.md has no row"),
    ({"l.md": ledger(GOOD, state="inventoried")}, ""),
    ({"l.md": ledger(GOOD), "m.md": ledger(R(id="YY-1"), carrier="c2")}, "prefix XX used by carriers c1 and c2"),
    ({"l.md": ledger(GOOD), "m.md": ledger(R(id="YY-1"), carrier="c2", prefix="YY")}, "frozen path a.md also frozen by"),
    ({"l.md": ledger(GOOD), "m.md": ledger(R(id="XX-2"), part="2 of 2")}, "frozen path a.md also frozen by"),
    ({"l.md": ledger(GOOD), "m.md": ledger(GOOD)}, "id XX-1 repeated"),
    ({"l.md": ledger(GOOD), "m.md": ledger(R(id="XX-2"), freeze=("b.md",), part="2 of 2")}, ""),
]


@pytest.mark.parametrize("files,word", LEDGERS)
def test_ledgers(tmp_path, files, word):
    root = world(tmp_path, files)
    red, _ = carry.check(root)
    assert (word in "\n".join(red)) if word else not red


@pytest.mark.parametrize("extra,word", [(0, ""), (1, "split the carrier into parts")])  # AT 150000 bytes green, 150001 red
def test_bytes_limit(tmp_path, extra, word):
    text = ledger(GOOD)
    red, _ = carry.check(world(tmp_path, {"l.md": text + "x" * (carry.BYTES_MAX - len(text.encode()) + extra)}))
    assert (word in "\n".join(red)) if word else not red


def test_notes(tmp_path):  # K22: topic `-` is a counted line, never red; advice proofs before C2-1's file is a line
    red, notes = carry.check(world(tmp_path, {"l.md": ledger(R(proof="advice -- p1"))}))
    assert not red and "topic not set: 1 rows" in notes and "advice pages not judged: no craft-pages.yaml (C2-1)" in notes


# expected from: edges (non-UTF-8 or BOM -> exit 2 naming file and offset; folder absent -> exit 2; --final: every not-found row
# red, an empty set exit 2; topics before B11 is a line, not red) and K16
@pytest.mark.parametrize("files,args,code,word", [
    ({"l.md": b"ab\xff"}, ["check"], 2, "not UTF-8 at byte offset 2"), ({"l.md": b"\xef\xbb\xbfx"}, ["check"], 2, "BOM"),
    ({}, ["check", "--final"], 2, "unknown is never zero"), ({"l.md": ledger(R(**NF))}, ["check"], 0, "green"),
    ({"l.md": ledger(R(**NF))}, ["check", "--final"], 1, "not-found row XX-1 under --final"),
    ({"l.md": ledger(GOOD)}, ["check", "--final"], 0, "green"), ({"l.md": ledger(R(topic="zz"))}, ["check"], 1, "red, 1 findings"),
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
@pytest.mark.parametrize("after,word", [
    ({"l.md": ledger(GOOD + [row(id="XX-2")])}, ""), ({"l.md": ledger(R(id="XX-2"))}, "row XX-1 present at the base is gone"),
    ({"l.md": ledger(R(id="XX-2"), freeze=("b.md",)), "m.md": ledger(GOOD, part="2 of 2")}, ""),
])
def test_base(tmp_path, after, word):
    root = world(tmp_path, {"l.md": ledger(GOOD)})
    git(root, "init", "-q")
    git(root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x")
    git(root, "add", "-A")
    git(root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "base")
    base = git(root, "rev-parse", "HEAD")
    os.remove(os.path.join(root, D, "l.md"))
    world(tmp_path, after)
    red, _ = carry.check(root, base)
    assert (word in "\n".join(red)) if word else not red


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


def test_card_index_reads_keys_status_and_twice(tmp_path):  # card B15: B13's resolver exported (heading twice = two files)
    import refs
    root = world(tmp_path, {}).replace("\\", "/")
    open(os.path.join(root, "forge/specs/s.md"), "a").write("### C1-1 Z\n- status: deferred\n- status:\n")
    idx = refs.card_index(root)
    assert idx["C1-1"]["status"] is None and len(idx["B7"]["files"]) == 2 and idx["A1"]["keys"].startswith("- keys: K1")
