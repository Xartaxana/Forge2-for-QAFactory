# card: B18
"""Dispatch half of card B18: path checks (K4), held owns (K5), the duties line (K6). Every run uses a tmp_path root."""
import json
import os
import re
import shutil
import subprocess

import pytest

from test_token_tools import BASE, keyed, put, run, seeded
import dispatch  # noqa: E402 -- on sys.path through test_token_tools

DOOR = "a file that stands only on another branch or worktree: its absolute path there; else prose without a slash"


def git(root, *args):
    subprocess.run(["git", "-C", str(root), "-c", "user.email=a@b", "-c", "user.name=n"] + list(args), check=True, capture_output=True)


def repo(root, main="main", branch=None):
    """A repo whose trunk is `main`; branch: None (no w/t-2), "ahead" (a commit main lacks) or "merged" (at main)."""
    git(root, "init", "-q", "-b", main)
    git(root, "commit", "-q", "--allow-empty", "-m", "x")
    if branch:
        git(root, "checkout", "-q", "-b", "w/t-2")
        branch == "ahead" and git(root, "commit", "-q", "--allow-empty", "-m", "y")
        git(root, "checkout", "-q", main)


def lines(root, rows, tail=""):
    seeded(root)
    put(root, "logs/journal/o.jsonl", ("".join(json.dumps(dict(task=t, event=e, ts="2026-11-30T10:00:0%dZ" % i, **kw)) + "\n"
                                               for i, (t, e, kw) in enumerate(rows)) + tail).encode())


PREP = ("t-2", "prepare", {"owns": ["forge/tools"]})
NOTE = "note: %s was last written by t-2 (closed, not in main): its branch w/t-2 may hold newer bytes than main"
ACC, REJ, BARE = ("t-2", "accept", {}), ("t-2", "reject", {}), ("t-2", "prepare", {})
V = [PREP, ACC, ("t-2", "prepare", {"owns": ["v.md"]}), REJ]
# L-658BVJ, draft H section 5 as amended (review N1, N2, N6): rows of one role, BPREP then NARROW
BPREP, NARROW = (("t-2", "prepare", {"role": "builder", "owns": o}) for o in (["forge/tools"], ["v.md"]))
DROPNOTE = ("note: forge/tools/x.py was in an earlier header of t-2 (open), a newer header of the same role dropped it: "
            "w/t-2 or its worktree may hold newer bytes than main; look there before you edit it")
GOOD = ["the spec: @/spec.md heading `### B18`", "@/spec.md -- the frame", "@/spec.md", "`@/spec.md` -- prose", "@/a b/spec.md",
        "@/spec.md; @/spec.md; card C1-5", "@/spec.md,", "@/spec.md` and `z", "(@/spec.md)", "@/spec.md) more", "@/spec.md. Then",
        "@/spec.md::candidate and ::entry", "`@/spec.md::candidate` -- prose", "[@/spec.md]", "@/spec.md#h x", "@/d",
        "@/d/h#a.md -- prose", "`(@/spec.md)` x", "@/spec.md;#h", "@/spec.md)#h"]
BAD = ["@/no/spec.md -- the frame", "`@/no/n2.md` -- prose", "@/no/n3.md;:", "@/no/x.md heading `### B18`", "@/no/x.md::f the reader",
       "@/#gone.md", "@/d#gone.md", "@/d::f -- prose", "@/no/x.md#u://v", "@/no/x.md::http://e", "`@/no/x.md#u://v` x", "@/d;#gone.md"]


@pytest.fixture(scope="module")
def made(tmp_path_factory):
    """One repo (w/t-2 ahead), each other shape one git call off a copy of it, its .git copied per row: five git calls a row broke
    the 10 s of a new test file (TESTING.md, N6)."""
    cache = {"ahead": tmp_path_factory.mktemp("ahead")}
    repo(cache["ahead"], branch="ahead")
    shapes = {"merged": ["branch", "-f", "w/t-2", "main"], "two": ["branch", "w/t-3", "w/t-2"], "": ["branch", "-D", "w/t-2"], "trunk": ["branch", "-m", "main", "trunk"]}

    def get(root, kw):
        key = kw.get("main") or kw.get("branch", "")
        if key not in cache:
            cache[key] = tmp_path_factory.mktemp(key or "bare")
            shutil.copytree(cache["ahead"] / ".git", cache[key] / ".git")
            (cache[key] / ".git/refs/heads/w/t-2").write_text("deadbeef\n") if key == "broken-ref" else git(cache[key], *shapes[key])
        shutil.copytree(cache[key] / ".git", root / ".git")
    return get


# expected from: card B18 (e) edges and K5 (components: tools2 is not inside tools; ` (new)` stripped; the same task never flags;
# a closed task only prints a note while its branch is not in main (the owner's word of 01.12.2026, t-9174: this dispatch); an unknown never reads as free; `held owns: <n> open dispatches carry no
# owns` once, absent at 0, t-9118 F7) and D-4 (a refused `new` writes nothing); t-9118 N1 (a path once held by a task stays noted
# until its branch is in main, whatever a later prepare of it owns); card B18 (d), K4 and t-9118 F1, N2-N4 (a given keeps its
# whole text when it exists, else its leading backticked span's inner text or its first word, trailing `,;:` cut; `new` backticks
# every spaced entry; t-9118 N7: the first word loses wrapping ticks, `(` `[` and the trailing `.,;:)]` of refs.py words_of --
# `@/spec.md`` and ``z` given to `new` is the hand-written header `` `@/spec.md` and `z` ``; N8: a span not at the start is prose; r4 N9, AR-27: a cut passes only as a file, a missing given
# names its uncut word; N10, W1, W2: `[` `]` `#` cut, the uncut word first, the span strips the word's set; r5 N11, AR-27: what stands after a cut never turns a missing path into a note; W3: the cut loses the word's trailing set).`new` (not `check`) is the door: the card's own K4 example passes it. The 200 cap rows live in
# test_token_tools.py::test_dispatch_check.
@pytest.mark.parametrize("rows,ours,extra,git_kw,code,word", [
    ([PREP], "forge/tools/x.py (new)", [], None, 1, "held: forge/tools/x.py by t-2 (open) -- accept or reject t-2 if it is done or dead"),
    ([PREP], "forge/tools (new)", [], None, 1, "held: forge/tools by t-2 (open)"),  # equal
    ([("t-2", "prepare", {"owns": ["forge/tools/x.py (new)"]})], "forge (new)", [], None, 1, "by t-2 (open)"),  # containing
    ([PREP], "forge/tools2/x.py (new)", [], None, 0, "ok"),
    ([PREP], "forge/tools/x.py (new)", ["--task", "t-2"], None, 0, "ok"),
    ([PREP, ACC], "forge/tools/x.py (new)", [], {"branch": "ahead"}, 0, NOTE % "forge/tools/x.py"),
    ([PREP, REJ],"forge/tools/x.py (new)", [], {"branch": "ahead"}, 0, "(closed, not in main): its branch w/t-2 may hold newer bytes than main"),  # F6: a reject too
    ([PREP, ("t-3", "prepare", {"owns": ["forge/tools"]}), ACC], "forge/tools/x.py (new)", [], {"branch": "ahead"}, 1, "held: forge/tools/x.py by t-3 (open)"),  # edge 1: the open refusal wins, no note
    ([PREP, ("t-3", "prepare", {"owns": ["forge/tools"]}), ACC, ("t-3", "accept", {}), ("t-2", "prepare", {"owns": ["forge/tools"]}), ACC],
     "forge/tools/x.py (new)", [], {"branch": "two"}, 0, "(closed, not in main): its branch w/t-2 may hold newer bytes than main"),  # edge 2: t-2 closed last, so its bytes are newest
    ([("t-2", "prepare", {"owns": ["forge/a b.py"]})], "forge/a b.py (new)", [], None, 1, "held: forge/a b.py by t-2 (open)"),  # spaced: unquoted
    ([PREP, ACC], "forge/tools/x.py (new)", [], {"branch": "merged"}, 0, "ok"),
    ([PREP, ACC], "forge/tools/x.py (new)", [], {}, 0, "ok"),
    ([PREP, ACC], "forge/tools/x.py (new)", [], {"branch": "ahead", "main": "trunk"}, 0, "(closed, held owns not judged: git failed:"),  # F1: a finished task's git unknown is said, never a refusal
    ([PREP, ACC], "forge/tools/x.py (new)", [], {"branch": "broken-ref"}, 0, "(closed, held owns not judged: git failed: warning: ignoring broken ref"),  # an unreadable ref is an unknown, not a free branch
    ([("t-2", "prepare", {"owns": "forge/tools"}), ACC], "forge/tools/x.py (new)", [], {"branch": "ahead"}, 0, "ok"),  # edge 3: a finished task's unknown blocks nobody
    ([PREP], "forge/tools/x.py (new)", [], "broken", 1, "held owns not judged: journal incomplete"),
    ([("t-2", "prepare", {"owns": "forge/tools"})], "forge/tools/x.py (new)", [], None, 1, "held owns not judged: journal incomplete"),
    ([PREP, ACC, BARE, REJ], "forge/tools/x.py (new)", [], {"branch": "ahead"}, 0, NOTE % "forge/tools/x.py"),
    (V, "forge/tools/x.py (new)", [], {"branch": "ahead"}, 0, NOTE % "forge/tools/x.py"),
    (V, "v.md (new)", [], {"branch": "ahead"}, 0, NOTE % "v.md"),
    ([PREP, ACC, BARE, REJ], "forge/tools/x.py (new)", [], {"branch": "merged"}, 0, "ok"),
    ([("t-3", "prepare", {}), ("t-4", "prepare", {})], "a (new)", [], None, 0, "held owns: 2 open dispatches carry no owns"),
    ([BPREP, ("t-2", "prepare", {"role": "builder"})], "forge/tools/x.py (new)", [], None, 1, "held: forge/tools/x.py by t-2 (open)"),  # no owns narrows nothing
    ([BPREP, NARROW], "forge/tools/x.py (new)", [], None, 0, DROPNOTE),
    ([BPREP, NARROW], "v.md (new)", [], None, 1, "held: v.md by t-2 (open)"),
    ([("t-2", "prepare", {"role": "builder", "owns": "forge/tools"}), NARROW], "forge/tools/x.py (new)", [], None, 1, "held owns not judged"),
    ([BPREP, NARROW, ("t-2", "prepare", {"role": "builder", "owns": ["w.md"]}), REJ], "forge/tools/x.py (new)", [], {"branch": "ahead"}, 0, NOTE % "forge/tools/x.py"),
    ([PREP, ("t-2", "prepare", {"owns": ["v.md"]})], "forge/tools/x.py (new)", [], None, 1, "held: forge/tools/x.py by t-2 (open)"),  # no role: supersedes nothing
    ([BPREP, NARROW, ("t-3", "prepare", {"role": "builder", "owns": ["forge/tools"]}), ("t-3", "prepare", {"role": "builder", "owns": ["z.md"]}), BPREP, NARROW],
     "forge/tools/x.py (new)", [], None, 0, DROPNOTE),  # E7: t-2 dropped it last, so the note names t-2
    ([], "a (new)", ["--given"] + GOOD, None, 0, "ok"),
    ([], "a (new)", ["--given"] + BAD, None, 1, "".join("given missing: @/%s -- %s\n" % (f, DOOR) for f in
                                                         ("no/spec.md", "no/n2.md", "no/n3.md", "no/x.md", "no/x.md::f", "#gone.md", "d#gone.md", "d::f", "no/x.md#u://v", "no/x.md::http://e", "no/x.md#u://v", "d;#gone.md"))),
])
def test_held_owns(tmp_path, capsys, made, rows, ours, extra, git_kw, code, word):
    lines(tmp_path, rows, "{broken\n" if git_kw == "broken" else "")
    put(tmp_path, "spec.md", b"x")
    put(tmp_path, "a b/spec.md", b"x")
    put(tmp_path, "d/h#a.md", b"x")  # W1: a file named with `#`, in a folder no file of BAD is in (N9)
    if isinstance(git_kw, dict):
        made(tmp_path, git_kw)
    r = str(tmp_path).replace("\\", "/")
    # in-process main(): a python start a row broke the 10 s (N6); the process road is test_duties and test_held_owns_no_journal
    got = dispatch.main(["--root", r] + BASE + ["--owns", r + "/" + ours] + [x.replace("@", r) for x in extra])
    out = capsys.readouterr().out
    assert got == code and word.replace("@", r) in out and out.count("carry no owns") == ("carry no owns" in word)
    assert ("note:" in out) == (("(closed," in word or word == DROPNOTE) and code == 0)  # the note: a closed last writer, or a dropped path
    assert (sum(f.read_text().count("\n") for f in tmp_path.glob("logs/journal/*.jsonl")) > 1 + len(rows) + ("broken" == git_kw)) == (code == 0)  # a refusal writes nothing


def fresh(tmp_path):
    """A first issue with no journal file at all: a repo, and an old journal to seed the id from."""
    (tmp_path / "m").mkdir()
    repo(tmp_path / "m")
    keyed(tmp_path / "m")
    put(tmp_path, "seed/a.jsonl", b'{"task": "t-5"}\n')
    return run("dispatch.py", BASE + ["--owns", "forge/x.py (new)", "--seed-from", str(tmp_path / "seed")], tmp_path / "m")


HEAD = ("task: t\nrole: builder\ncaps: x\ngiven:\n%s\nowns:\n%s\nnon-goals: n\nhandoff: h\nedges: e\nDoD: `c`\nsiblings: s\n"
        "test: t\nduties: d\n")


# expected from: card B18 (f), K6 (`new` prints the duties line; a header without it is `missing: duties`); (e) with no journal at
# all nothing can hold a path (`held owns: no journal`, folded here from its own test: one python start fewer, N6)
def test_duties(tmp_path):
    got, out = fresh(tmp_path)
    assert got == 0 and "held owns: no journal" in out and "duties: one verification run after your last edit, its output in your hand-back; you never run journal.py" in out
    keyed(tmp_path)
    got, out = run("dispatch.py", ["check", "-"], tmp_path, (HEAD % ("q2a", "a (new)")).replace("duties: d\n", "").encode())
    assert got == 1 and "missing: duties" in out


AB = "forge/tests/test_a.py forge/tests/test_b.py"
# expected from: spec 20261202-code-held-build section 2.1, test rows 1-7 (one table row each; a row with two commands is two rows)
@pytest.mark.parametrize("role,dod,test,want", [
    ("builder", "`python -B -m pytest %s -q`" % AB, "none -- t", ["warning: wide test run (2 whole files): `pytest forge/tests/test_a.py forge/tests/test_b.py -q` -- narrow it by -k (an expression that the rows this task adds match too), :: or fewer files (CLAUDE.md Worker duties); nothing is refused"]),
    ("builder", "`pytest %s -k x`" % AB, "none -- t", []),
    ("builder", "`pytest forge\\tests`; `pytest -q`", "none -- t", ["(a directory)", "(no path)"]),
    ("builder", "`pytest forge/tests/test_a.py::t forge/tests/test_b.py`; `pytest a.py::t b.py c.py`", "none -- t", ["(2 whole files)"]),
    ("critic", "`pytest %s -q`" % AB, "none -- t", []),
    ("builder", "`python -B forge/tools/refs.py check`; `pytest forge/tests`", "none -- t", ["(a directory)"]),
    ("builder", "`python -B x.py`", "`pytest forge/tests`", ["(a directory)"]),
])
def test_wide_warning(tmp_path, role, dod, test, want):
    seeded(tmp_path)
    put(tmp_path, "forge/tools/x.py", b"")
    args = list(BASE[:-2]) + ["--test", test, "--owns", str(tmp_path).replace("\\", "/") + "/forge/tools/x.py"]
    args[2], args[args.index("--dod") + 1] = role, dod
    got, out = run("dispatch.py", args, tmp_path)
    warned = [ln for ln in out.splitlines() if ln.startswith("warning: wide test run")]
    assert got == 0 and len(warned) == len(want) and all(w in ln for w, ln in zip(want, warned))


# expected from: forge/specs/20261202-dispatch-context-draft.md (plan t-9233) 3.2, 3.3 and 4.1 rows R1-R8, shed of the ledger count and
# IMPORT_FORMS by its section 6 order (code over 8326 lines): `context` prints facts at HEAD from the owned files; caps AT and BEYOND;
# R8's 202 is card B18 (d): dispatch.py::reach counts the given plus the owns (201 owns + 1 given)
def doc(*lines):
    return ('"""H.\n' + "\n".join(lines) + '\n"""\n').encode()


def world(tmp_path_factory, files):
    w = tmp_path_factory.mktemp("ctx")
    for rel, data in files.items():
        put(w, rel, data if isinstance(data, bytes) else data.encode())
    git(w, "init", "-q", "-b", "main")
    git(w, "add", "-A", ".")
    git(w, "commit", "-q", "-m", "x")
    keyed(w)  # untracked: the reader counts are of HEAD
    return str(w).replace("\\", "/")


def ctx(w, capsys, *owns, all_=False):
    got = dispatch.main(["--root", w, "context"] + ["--all"] * all_ + ["--owns", *owns])
    return got, capsys.readouterr().out.splitlines()


@pytest.fixture(scope="module")
def wa(tmp_path_factory):
    files = {"forge/tools/d.py": doc(), "forge/tests/test_d.py": "import d  # d.py", "forge/tools/e.py": "import d", "forge/COORDINATOR.md": "see d.py", "forge/specs/x.md": "d.py",
             "t2/s.py": doc("It never refuses: x.", "plain line", "Exit: 0 done"), "t2/c.py": doc("Exit: 0 green, 2 cannot judge"),
             "forge/hooks/p.py": doc(), "forge/tests/test_p.py": "x", "AGENTS.md": "x", "forge/x.json": "x", "forge/worklist.yaml": "x",
             "forge/tools/k.py": doc(), "factory/tools/k.py": doc(), "forge/d1.md": "forge/tools/k.py", "forge/d2.md": "k.py",
             "forge/tools/q.py": doc(), "forge/q1.md": "see Q.PY", "forge/q2.md": "xq.py",
             "forge/lib/ten.py": doc(), "forge/lib/eleven.py": doc(), "inv/i8.py": doc(*["never %d" % i for i in range(8)]),
             "inv/i9.py": doc(*["never %d" % i for i in range(9)]), "zy/two.py": doc("never a", "never b"),
             "cut/c200.py": doc("never " + "x" * 194), "cut/c201.py": doc("never " + "x" * 195), "ex20/own.py": doc(), "ex21/own.py": doc()}
    files.update({"forge/r/t%d.md" % i: "ten.py" for i in range(10)})
    files.update({"forge/r/e%d.md" % i: "eleven.py" for i in range(11)})
    files.update({"ex20/s%d.py" % i: doc("Exit: 0 ok") for i in range(20)})
    files.update({"ex21/s%d.py" % i: doc("Exit: 0 ok") for i in range(21)})
    return world(tmp_path_factory, files)


def test_context_readers_outside_owns(wa, capsys):  # R1: the names outside the owns, ledgers and records out; R5, R6 beside it
    assert "readers: forge/tools/d.py: 1 outside owns: forge/COORDINATOR.md" in ctx(wa, capsys, "forge/tools/d.py", "forge/tests/test_d.py")[1]
    assert "readers: forge/tools/k.py: 1 outside owns: forge/d1.md" in ctx(wa, capsys, "forge/tools/k.py")[1]
    assert "readers: forge/x/q.py: 0 outside owns" in ctx(wa, capsys, "forge/x/q.py (new)")[1]  # a (new) path shares the basename with q.py at HEAD
    assert "readers: forge/tools/q.py: 1 outside owns: forge/q1.md" in ctx(wa, capsys, "forge/tools/q.py")[1]


def test_context_invariants_and_exits(wa, capsys):  # R2: rule lines of the head, the exit line of each sibling, nothing of a plain line
    out = ctx(wa, capsys, "t2/s.py")[1]
    assert "invariants: t2/s.py: It never refuses: x." in out and "invariants: t2/s.py: Exit: 0 done" in out
    assert [x for x in out if x.startswith("exits: ")] == ["exits: t2/c.py: Exit: 0 green, 2 cannot judge"] and "plain line" not in "".join(out)


def test_context_mechanism(wa, capsys):  # R3
    out = ctx(wa, capsys, "forge/hooks/p.py", "forge/tools/n.py (new)", "forge/tests/test_p.py", "AGENTS.md", "forge/x.json", "forge/worklist.yaml")[1]
    assert ("mechanism: forge/hooks/p.py (MECHANISM, MECH), forge/tools/n.py (new) (MECHANISM, MECH), AGENTS.md (MECHANISM), "
            "forge/x.json (MECH)") in out and "invariants: forge/tools/n.py: new, no file yet" in out
    assert "mechanism: none" in ctx(wa, capsys, "forge/tests/test_p.py")[1]


def lines_at(n):
    return ["zz/n%d.py (new)" % i for i in range(n)]


@pytest.mark.parametrize("owns,want,absent", [  # R4: every cap AT, then BEYOND
    (["forge/lib/ten.py"], ["readers: forge/lib/ten.py: 10 outside owns: " + ", ".join("forge/r/t%d.md" % i for i in range(10))], ["more"]),
    (["forge/lib/eleven.py"], ["readers: forge/lib/eleven.py: 11 outside owns: " + ", ".join(sorted("forge/r/e%d.md" % i for i in range(11))[:10])
                               + ", and 1 more"], []),
    (["inv/i8.py"], ["invariants: inv/i8.py: never 7"], ["more"]),
    (["inv/i9.py"], ["invariants: inv/i9.py: never 7", "invariants: inv/i9.py: and 1 more"], ["never 8"]),
    (["cut/c200.py"], ["invariants: cut/c200.py: never " + "x" * 194], ["..."]),
    (["cut/c201.py"], ["invariants: cut/c201.py: never " + "x" * 194 + "..."], ["x" * 195]),
    (["ex21/own.py"], ["exits: ex21/s0.py: Exit: 0 ok", "exits: ex21/: and 1 more"], []),
    (["zy/two.py"] + lines_at(28), ["invariants: zy/two.py: never b"], ["more lines"]),
    (lines_at(30), ['context: 1 more lines -- python -B forge/tools/dispatch.py --root %s context --all --owns "zz/n0.py (new)"'], []),
])
def test_context_caps(wa, capsys, owns, want, absent):
    out = ctx(wa, capsys, *owns)[1]
    assert all(any(x.startswith(w % wa if "%s" in w else w) for x in out) for w in want) and not any(a in "\n".join(out) for a in absent)
    assert len(out) <= 1 + 60 + 1 and (len(out) == 62) == (owns == lines_at(30))


def test_context_caps_all_and_counts(wa, capsys):  # R4 `--all`; the exits cap holds 20 at AT
    got = ctx(wa, capsys, "forge/lib/eleven.py", all_=True)[1]
    assert any(x.startswith("readers: forge/lib/eleven.py: 11 outside owns: ") and ", and" not in x for x in got)
    assert len([x for x in ctx(wa, capsys, "ex20/own.py")[1] if x.startswith("exits: ")]) == 20
    assert len(ctx(wa, capsys, *lines_at(30), all_=True)[1]) == 1 + 1 + 60


def test_context_no_owns_is_exit_2(wa, capsys):  # R7: no --owns
    assert ctx(wa, capsys) == (2, ["context: no --owns"])


@pytest.fixture(scope="module")
def wb(tmp_path_factory):
    k = (1 << 20) - len(doc("never a", ""))  # the docstring file is exactly 1 MiB, and one byte more
    files = {"big/at.py": doc("never a", "x" * k), "big/over.py": doc("never a", "x" * (k + 1)), "bin0.png": b"a\0b", "bin0.md": b"a\0b", "syn.py": "def (:\n", "bom.py": b"\xef\xbb\xbf" + doc("never a"),
             "forge/tools/t.py": doc(), "factory/RULES.md": "x", "forge/bin.png": b"a\0b", "forge/cp.md": b"\xff\xfe", "forge/gone.md": "x"}
    w = world(tmp_path_factory, files)
    os.remove(w + "/forge/gone.md")
    return w


@pytest.mark.parametrize("owns,want", [  # R7 (world B): a path outside the root, a directory, `.`, 1 MiB AT and over, a NUL, a SyntaxError
    (["../x.py"], "context: ../x.py: not inside the root, not read"), (["forge/tools"], "mechanism: forge/tools (MECHANISM, MECH)"),
    (["factory"], "mechanism: factory (MECHANISM, MECH)"), ([".", "forge/tools/t.py"], "mechanism: . (MECHANISM, MECH), forge/tools/t.py (MECHANISM, MECH)"),
    ([".", "forge/tools/t.py"], "readers: .: 0 outside owns"), (["big/at.py"], "invariants: big/at.py: never a"), (["big/over.py"], "invariants: big/over.py: over 1 MiB, not read"),
    (["bin0.png"], "invariants: bin0.png: not text, not read"), (["bin0.md"], "invariants: bin0.md: no head form"),  # L-423PKP: a NUL in a .md is text
(["syn.py"], "invariants: syn.py: not parsed: "), (["bom.py"], "invariants: bom.py: never a"),
    (["forge/gone.md"], "invariants: forge/gone.md: absent, not read"), (["forge/tools"], "invariants: forge/tools: a directory, not read"),
    (["forge/tools/t.py"], "readers: 3 files not read (absent, binary, not UTF-8 or over 1 MiB): "),
])
def test_context_edges(wb, capsys, owns, want):
    assert any(x.startswith(want) for x in ctx(wb, capsys, *owns)[1])
    assert "context: %s/../x.py: not inside the root, not read" % wb in ctx(wb, capsys, wb + "/../x.py")[1]  # an absolute path outside


def test_context_no_repository(tmp_path, capsys):  # R7: no tree at HEAD -> said, mechanism and invariants still print, exit 0
    keyed(tmp_path)
    got, out = ctx(str(tmp_path).replace("\\", "/"), capsys, "forge/tools/n.py (new)")
    assert got == 0 and " at HEAD not read " in out[0] and out[1].startswith("mechanism: forge/tools/n.py (new)") and out[2].startswith("readers not listed: ")


@pytest.mark.parametrize("role,owns,boom,code,words", [  # R8: `new` keeps its exit and its line, whatever the context does
    ("builder", ["x/a.py"], False, 0, ["duties:", "context: facts"]), ("builder", ["x/a.py"], True, 0, ["context not printed: "]),
    ("critic", [], False, 0, []), ("builder", ["x/n%d.py (new)" % i for i in range(201)], False, 1, ["context: facts", "paths not checked: 202 over 200"]),
])
def test_dispatch_new_context(tmp_path, capsys, monkeypatch, role, owns, boom, code, words):
    seeded(tmp_path)
    put(tmp_path, "x/a.py", b"")
    monkeypatch.setattr(dispatch, "context_lines", lambda *a, **k: 1 / 0) if boom else None
    args = list(BASE)
    args[2] = role
    assert dispatch.main(["--root", str(tmp_path)] + args + ["--owns"] + owns) == code
    out = capsys.readouterr().out
    assert "context: facts" not in out or out.index("duties:") < out.index("context: facts")  # after the header, before the rest
    assert [w for w in words if w not in out] == [] and any(x.startswith("context") for x in out.splitlines()) == bool(words)
    j = tmp_path / "logs/journal/s1.jsonl"
    assert (j.exists() and '"event": "prepare"' in j.read_text()) == (not code)


def test_shared_cut_and_glob_keep_old_outputs():  # L-134: the old edge outputs of dispatch.cut and dispatch.hit
    import size_ratchet
    x = " " + "a" * 200 + " "
    assert [dispatch.cut(x, True), dispatch.cut(x, False), dispatch.cut("a" * 201, False)] == ["a" * 200, "a" * 200, "a" * 200 + "..."]
    assert dispatch.cut("a" * 201, True) == "a" * 201
    assert (dispatch.hit("forge/tools/x.py", "forge/tools/*.py", False), dispatch.hit("forge/tools/a/x.py", "forge/tools/*.py", False)) == (True, False)
    assert size_ratchet.glob("a/b", "a/*") and not size_ratchet.glob("a/b/c", "a/*")


# expected from: worklist L-138 (an empty owns refused, never stored '.') and L-90 (a refused `new` shows no issued id; a pass prints it)
@pytest.mark.parametrize("owns,code,issued", [
    ([""], 1, False), (["", ""], 1, False), (["  "], 1, False), (["x/a.py", ""], 1, False),
    (["/elsewhere/q.py"], 1, False), (["x/a.py"], 0, True), (["x/nope.py"], 1, False),  # a missing path (F2)
    (["./"], 1, False), (["x/.."], 1, False), (["ROOT"], 1, False),  # F3: a path that is the repo root itself, however written
])
def test_new_refusal_prints_no_id(tmp_path, capsys, owns, code, issued):
    seeded(tmp_path)
    put(tmp_path, "x/a.py", b"")
    owns = [str(tmp_path) if o == "ROOT" else o for o in owns]
    assert dispatch.main(["--root", str(tmp_path)] + list(BASE) + ["--owns"] + owns) == code
    out = capsys.readouterr().out
    assert (("task: t-" in out) == issued) and (issued or not code or "(not issued" in out or "task:" not in out)
    j = tmp_path / "logs/journal/s1.jsonl"
    assert (j.exists() and '"event": "prepare"' in j.read_text()) == issued


# expected from: L-90 (a refused `new` shows no id anywhere) on the --worktree-base road, which prints the id inside every owns line
def test_refusal_under_worktree_base_shows_no_id(tmp_path, capsys):
    import re
    seeded(tmp_path)
    put(tmp_path, "x/a.py", b"")
    assert dispatch.main(["--root", str(tmp_path)] + list(BASE) + ["--worktree-base", "/wt", "--owns", "x/a.py", "/elsewhere/q.py"]) == 1
    out = capsys.readouterr().out.replace(str(tmp_path), "")
    assert "task: (not issued: refused)" in out and not re.search(r"\bt-\d+", out) and "x/a.py" in out


# expected from: L-90 for a refusal made only by a held-owns clash (check passes, code 0)
def test_held_owns_only_refusal_shows_no_id(tmp_path, capsys):
    seeded(tmp_path)
    put(tmp_path, "x/a.py", b"")
    args = ["--root", str(tmp_path)] + list(BASE) + ["--worktree-base", "/wt", "--owns", "x/a.py"]
    assert dispatch.main(args) == 0
    capsys.readouterr()
    assert dispatch.main(args) == 1
    out = capsys.readouterr().out.replace(str(tmp_path), "")
    assert "held: x/a.py by t-" in out and "task: (not issued: refused)" in out and "/t-" not in out


# expected from: F4 -- a raise inside check keeps the buffered diagnostics (id hidden) and still propagates
def test_raise_in_check_keeps_buffer(tmp_path, capsys, monkeypatch):
    seeded(tmp_path)
    put(tmp_path, "x/a.py", b"")
    monkeypatch.setattr(dispatch, "check", lambda *a, **k: 1 / 0)
    with pytest.raises(ZeroDivisionError):
        dispatch.main(["--root", str(tmp_path)] + list(BASE) + ["--owns", "x/a.py"])
    out = capsys.readouterr().out
    assert "task: (not issued: refused)" in out and "task: t-" not in out and "duties:" in out


# expected from: work-list L-101; ruling R8 (doors keyed by variable only, F13)
@pytest.mark.parametrize("run_, door", [
    ("FORGE_CI_LOCAL=1 python -B forge/tools/ci.py", "(ci.py --local, crap_ratchet.py --local)"),
    ("FORGE_BASE=x python -B forge/tools/lint_ratchet.py", "(--base)"),
    ("VAR=1 python -B x.py --opt FORGE_BASE=1", "when it has one"),
])
def test_env_prefix_door(run_, door):
    assert door in dispatch.envs("dod: `%s`" % run_)[0]


# expected from: work-list L-101 (an env-prefix DoD fails under cmd.exe; warn, never refuse; `=` inside arguments is no prefix)
@pytest.mark.parametrize("dod,warns", [
    ("`VAR=1 python -B x.py`", True),
    ("`python -B a.py; VAR=1 python b.py`", True),
    ("`python -B -m pytest x.py -k a=b`", False),
    ("`python -B forge/tools/size_ratchet.py --base=x`", False),
    ("`python -B -m pytest x.py -k \"a=b\"`", False),
    ("`python -B -c \"print(1); x=1 \"`", False),
    ("`python -B -m pytest x.py -k \"a; b=1 c\"`", False),
])
def test_env_prefix_warning(tmp_path, dod, warns):
    seeded(tmp_path)
    put(tmp_path, "forge/tools/x.py", b"")
    args = list(BASE[:-2]) + ["--test", "none -- t", "--owns", str(tmp_path).replace("\\", "/") + "/forge/tools/x.py"]
    args[args.index("--dod") + 1] = dod
    got, out = run("dispatch.py", args, tmp_path)
    assert got == 0 and ("warning: environment prefix" in out) == warns


# expected from: work-list L-100 (a builder owning a forge/tools or forge/hooks .py reports complexity; others print the line as before)
@pytest.mark.parametrize("role,path,want", [
    ("builder", "forge/tools/x.py", True), ("builder", "forge/hooks/x.py", True),
    ("builder", "factory/x.py", True), ("builder", "measure/tools/x.py", True),
    ("critic", "forge/tools/x.py", False), ("builder", "forge/tools/x.md", False), ("builder", "forge/tests/x.py", False),
])
def test_crap_clause(tmp_path, role, path, want):
    seeded(tmp_path)
    put(tmp_path, path, b"")
    args = list(BASE[:-2]) + ["--test", "none -- t", "--owns", str(tmp_path).replace("\\", "/") + "/" + path]
    args[2] = role
    got, out = run("dispatch.py", args, tmp_path)
    assert got == 0 and ("crap_ratchet.py --local --list, none above crap_limit" in out) == want


SIGN = "; sign a commit with every attribution line your own session's host gave you (its system reminder), as it stands, and with none when it gave none; never copy one from the dispatch"
# expected from: dispatch t-9586 edges (a builder owning a mechanism path gets the commit-line clause, after the crap clause; others none)
@pytest.mark.parametrize("role,path,want", [
    ("builder", "forge/tools/x.py", True), ("builder", "forge/tests/test_x.py", False),
    ("critic", "forge/tools/x.py", False), ("builder", "CLAUDE.md", True), ("scout", "forge/tools/x.py", False), ("designer", "forge/tools/x.py", False),
])
def test_duties_mech_and_signing_clause(tmp_path, role, path, want):
    seeded(tmp_path)
    put(tmp_path, path, b"")
    args = list(BASE[:-2]) + ["--test", "none -- t", "--unknowns", "none -- t", "--owns", str(tmp_path).replace("\\", "/") + "/" + path]
    args[2] = role
    got, out = run("dispatch.py", args, tmp_path)
    line = next(r for r in out.splitlines() if r.startswith("duties: "))
    assert got == 0 and ("and `tier: builder`" in line) == want
    assert line.endswith(SIGN) == (role == "builder")  # D1, D2 of t-10996AQF
    assert "crap_limit; a commit" in line or "crap_ratchet" not in line or not want


def test_new_issues_tagged_id(tmp_path):
    """Draft N5: `dispatch.py new` prints the task as t-<n><tag of the session>; the number is 1 + the largest, as before."""
    import journal
    seeded(tmp_path)
    got, out = run("dispatch.py", ["s7" if x == "s1" else x for x in BASE] + ["--owns", str(tmp_path).replace("\\", "/") + "/x (new)"], tmp_path)
    assert got == 0 and ("task: t-9" + journal.tag_of("s7") + "\n") in out


def test_new_given_twice_keeps_both(tmp_path, capsys):  # dispatch.py new: --given x --given y is both, in order (argparse used to keep the last)
    seeded(tmp_path)
    assert dispatch.main(["--root", str(tmp_path)] + BASE + ["--given", "alpha", "--given", "beta", "--owns"]) in (0, 1)
    out = capsys.readouterr().out
    assert "alpha" in out and "beta" in out and out.index("alpha") < out.index("beta")


def test_joined_values(tmp_path, capsys):  # expected from: retro sweep 28.12.2026 F2; the dispatch's edge: a blank value is missing
    seeded(tmp_path)
    more = [w for f in ("--edges", "--test", "--non-goals", "--siblings") for w in (f, "a", "b \r\n \n c", f, "d\n")]
    assert dispatch.main(["--root", str(tmp_path)] + BASE + more + ["--owns", "x (new)"]) == 0
    out, want = capsys.readouterr().out, ("edges: e", "test: none -- t", "non-goals: n", "siblings: none -- s")
    assert all("\n%s; a; b; c; d\n" % w in out for w in want), out
    assert dispatch.main(["--root", str(tmp_path)] + BASE[:-2] + ["--test", " \n ", "--owns", "y (new)"]) == 1 and "missing: test" in capsys.readouterr().out


CLAUSES = {"gone between two calls": "designer", "shaped like a secret": "critic", "on each side of it": "builder"}  # expected from: retro sweep F12, F11


@pytest.mark.parametrize("role,path,remote,go,cloud", [  # expected from: retro sweep F8, F10-F12
    ("designer", "x.go", None, False, False), ("critic", "x.go", "1", False, False), ("scout", "x.py", " TRUE", False, True),
    ("builder", "x.go", "true", True, True), ("builder", "factory/tools/p", None, True, False), ("builder", "factory/x.py", None, False, False)])
def test_duties_per_role_go_and_cloud(tmp_path, capsys, monkeypatch, role, path, remote, go, cloud):
    seeded(tmp_path)
    monkeypatch.delenv("CLAUDE_CODE_REMOTE", raising=False)
    remote and monkeypatch.setenv("CLAUDE_CODE_REMOTE", remote)
    args = list(BASE) + ["--unknowns", "none -- t", "--owns", path + " (new)"]
    args[2] = role
    dispatch.main(["--root", str(tmp_path)] + args)
    line = next(r for r in capsys.readouterr().out.splitlines() if r.startswith("duties: "))
    assert {w: w in line for w in CLAUSES} == {w: r == role for w, r in CLAUSES.items()}, line
    assert ("cyclomatic after your last Go edit" in line, "PATH=$HOME/.forge-venv312/bin:$PATH" in line) == (go, cloud), line


@pytest.mark.parametrize("path,mod,want", [  # expected from: forge/CLOUD.md (the words), factory/go.mod's `toolchain` line
    ("x.go", "go 1.26.0\n\ntoolchain go9.9.9 // pin\n", True), ("x.py", "toolchain go9.9.9\n", False), ("x.go", "go 1.26.0\n", False), ("x.go", None, False)])
def test_cloud_toolchain_words(tmp_path, capsys, monkeypatch, path, mod, want):
    seeded(tmp_path)
    mod and put(tmp_path, "factory/go.mod", mod.encode())
    monkeypatch.setenv("CLAUDE_CODE_REMOTE", "true")
    assert dispatch.main(["--root", str(tmp_path)] + BASE + ["--owns", path + " (new)"]) == 0
    assert ("GOTOOLCHAIN=go9.9.9 stands before factory_build.py package" in (out := capsys.readouterr().out), "GOTOOLCHAIN" in out) == (want, want), out


@pytest.mark.parametrize("src", ["raise NameError('x')\n", "import sys\nsys.exit(3)\n", None])
@pytest.mark.parametrize("name,said", [  # expected from: AR-27; reviews t-11287CWD K2, t-11294CWD N2: a hook that does not load is said, `new` goes on
    ("SESSION_START", "whether this is a cloud host is not judged"), ("BUDGET", "caps: missing")])
def test_a_hook_that_does_not_load_is_said(tmp_path, capsys, monkeypatch, name, said, src):
    seeded(tmp_path)
    src and put(tmp_path, "hook.py", src.encode())
    monkeypatch.setattr(dispatch, name, str(tmp_path / "hook.py"))
    assert dispatch.main(["--root", str(tmp_path)] + BASE + ["--owns", "factory/x.go (new)"]) == 0 and said in capsys.readouterr().out


@pytest.mark.parametrize("values,code,said", [  # expected from: the coordinator's order on t-11277CWD: a repeat is exit 2 naming the flag
    (("a", "b"), 2, "given twice"), (("a", "a"), 2, "given twice"), (("a",), 0, "task: t-"), (("a\nb",), 2, "holds a newline")])
def test_unjoined_flags_once_and_one_line(tmp_path, capsys, values, code, said):
    seeded(tmp_path)
    for f in dispatch.ONCE if len(values) > 1 else ["carry-skip", "changes"]:
        base = list(BASE)
        if "--" + f in base:
            del base[(i := base.index("--" + f)):i + 2]
        try:
            got = dispatch.main(["--root", str(tmp_path)] + base + [w for v in values for w in ("--" + f, v)] + ["--owns", f + " (new)"])
        except SystemExit as exc:
            got = exc.code
        out, err = capsys.readouterr()
        assert got == code and said in out + err and (len(values) < 2 or "--%s " % f in err), (f, out, err)


# expected from: t-10313WAS (a re-prepare of a rejected task prints a `retry:` line and the page's repeated-failure section; tooling is no attempt)
PAGE = os.path.join(dispatch.ROOT, dispatch.EVIDENCE)
SECTION = "no third attempt of that kind"


def retry_run(root, capsys, causes, page, *, owns="x/a.py"):
    rows = [BARE] + [("t-2", "reject", {"cause": c}) for c in causes]
    lines(root, rows)
    put(root, "x/a.py", b"")
    if page is not None:
        put(root, dispatch.EVIDENCE, page.encode())
    code = dispatch.main(["--root", str(root)] + list(BASE) + ["--task", "t-2", "--owns", owns])
    return code, capsys.readouterr().out


def section(n):
    return "# T\n\n" + dispatch.RETRY_HEAD + "\n" + "".join("rule line %d\n\n" % i for i in range(n)) + "\n## NEXT section\nnext body\n"


def own_page(*lines):
    return "# T\n\n" + dispatch.RETRY_HEAD + "\n" + "".join(l + "\n" for l in lines) + "\n## NEXT section\nnext body\n"


TEXT = own_page("first rule line", "", "second rule line")


@pytest.mark.parametrize("causes,page,want,unwanted", [
    ([], TEXT, [], ["retry:"]),
    (["capability"], TEXT, ["retry: 1 earlier reject(s)", "  first rule line", "  second rule line"], ["next body", "## NEXT", "of cause spec"]),
    (["spec", "capability"], TEXT, ["retry: 2 earlier", "(causes: spec, capability)", "retry: 1 of cause spec"], ["retry: 2 of cause spec"]),
    (["spec", "spec"], TEXT, ['retry: 2 of cause spec -- forge/COORDINATOR.md, Escalation and delegation: "After two rejects'], ["Delegation and roles:"]),
    (["spec"], section(2), ['retry: 1 of cause spec -- forge/COORDINATOR.md, Delegation and roles: "A spec that changes'], ["Escalation and delegation"]),
    (["spec"] * 3, TEXT, ["retry: 3 of cause spec", "Escalation and delegation"], []),
    (["tooling"], TEXT, [], ["retry:"]),
    (["tooling", "spec"], TEXT, ["retry: 1 earlier", "(causes: spec)", "retry: 1 of cause spec"], []),
    ([None, 7], TEXT, ["retry: 2 earlier", "(causes: None, 7)"], ["of cause spec"]),  # a hand-edited journal line: a cause is any JSON value
    (["spec"], None, ["retry: 1", "rule not printed: %s absent" % dispatch.EVIDENCE], []),  # the exit code stays 0 (asserted below)
    (["spec"], "# T\n## Other\nx\n", ["rule not printed: no section"], []),
    (["spec"], own_page("", "  "), ["retry: 1", "rule not printed: no section"], ["next body"]),  # a heading with a blank body
    (["spec"], "# T\n" + dispatch.RETRY_HEAD + "\n## NEXT\nnext body\n", ["rule not printed: no section"], ["next body"]),
    (["spec"], section(dispatch.RETRY_MAX), ["rule line %d" % (dispatch.RETRY_MAX - 1)], ["[cut:", "next body"]),
    (["spec"], section(dispatch.RETRY_MAX + 1), ["rule line %d" % (dispatch.RETRY_MAX - 1), "[cut: 1 more lines"], ["rule line %d" % dispatch.RETRY_MAX, "next body"]),
])
def test_retry_lines_on_reprepare(tmp_path, capsys, causes, page, want, unwanted):
    # a refused `new` shows no retry line: a freshly issued id has no rejects, so that edge cannot occur
    code, out = retry_run(tmp_path, capsys, causes, page)
    assert code == 0 and [w for w in want if w not in out] == [] and [u for u in unwanted if u in out] == []
    if page and causes == ["spec"]:
        assert len([l for l in out.splitlines() if l.startswith("  rule line")]) == min(dispatch.RETRY_MAX, page.count("rule line"))


@pytest.mark.parametrize("n,first", [(1, "Delegation and roles"), (2, "Escalation and delegation")])
def test_retry_spec_line_after_the_rule_block(tmp_path, capsys, n, first):
    out = retry_run(tmp_path, capsys, ["spec"] * n, TEXT)[1].splitlines()
    assert max(i for i, l in enumerate(out) if l.startswith("  ")) < next(i for i, l in enumerate(out) if "of cause spec" in l)
    said = [l.split("forge/COORDINATOR.md, ")[1] for l in out if "of cause spec" in l]  # expected from: L-653BVV, T1a and T1b
    assert said[0].startswith(first + ":") and said[1:] == ['Dispatch form: "A statement for code that reads a language it does not own'
                                                          ' ... states a model of that language and the invariant with its allowed error direction'
                                                          ' ... A list of commands, forms or marks gives test rows, never the statement"']


def test_spec_quotes_stand_in_coordinator():
    text = open(os.path.join(dispatch.ROOT, "forge/COORDINATOR.md"), encoding="utf-8").read()
    for section, pieces in dispatch.SPEC_RULES:
        body = text.split("\n## %s\n" % section)[1].split("\n## ")[0]
        assert [p for p in pieces if p not in body] == []


def test_retry_rule_of_the_real_page_is_printed():
    assert [l for l in dispatch.retry_rule(dispatch.ROOT) if "rule not printed" in l] == []  # guards a rename of the heading


def test_retry_lines_leave_the_header_check_alone(tmp_path, capsys):
    code, out = retry_run(tmp_path, capsys, ["spec"], TEXT)
    assert "retry:" in out
    capsys.readouterr()
    assert dispatch.check(out, str(tmp_path)) == 0
    short = "\n".join(l for l in out.splitlines() if not l.startswith("owns:"))
    assert dispatch.check(short, str(tmp_path)) != 0  # positive control: the check does see a missing header line


# expected from: L-460WAS N2 (the local CI jobs a DoD does not name; a fact, exit codes unchanged)
def job(i, cmd, **kw):
    return dict(id=i, command=cmd, card="C", state="built", **kw)


JOBS = [job("tests", "python -B -m pytest forge/tests -q", local=False), job("lint", "python -B forge/tools/lint_ratchet.py"),
        job("worklist", "python -B forge/tools/worklist.py check --base {base}"), job("pages", "go -C factory run ./cmd/factory pages_check"),
        dict(job("w1", "python -B factory/tools/rows.py walk"), state="not_built")]
LINE = ("ci jobs: 3 of 3 built local jobs of forge/ci-jobs.json are not named in the DoD: lint, worklist, pages -- CI runs every job on every "
        "pull request (ci.py has no path filter); all of them against origin/main: `python -B forge/tools/ci.py --local --head HEAD` "
        "(a fact, nothing is refused)")
def MANY(n):
    return [job("j%d" % i, "python -B forge/tools/j%d.py" % i) for i in range(n)]


PYT = "`python -B -m pytest forge/tests/test_x.py -k a`"


def ci_run(root, capsys, dod, jobs=JOBS, role="critic", owns=("x/a.py",)):  # critic: a builder's DoD is added to (Node D)
    lines(root, [])
    put(root, "x/a.py", b"")
    if jobs is not None:
        put(root, "forge/ci-jobs.json", (jobs if isinstance(jobs, str) else json.dumps(jobs)).encode())
    args = list(BASE)
    i = args.index("--dod")
    args[i:i + 2] = ["--dod", dod] if dod else []
    args[args.index("--role") + 1] = role
    code = dispatch.main(["--root", str(root)] + args + ["--owns", *owns])
    return code, capsys.readouterr().out


@pytest.mark.parametrize("dod,jobs,want,unwanted,code", [
    (PYT, JOBS, [LINE], [], 0),
    (PYT, None, ["ci jobs not printed: "], ["refused", "ci jobs: "], 0),
    ("`python -B forge/tools/ci.py --only lint --base main`", JOBS, ["2 of 3", ": worklist, pages --"], [], 0),
    ("`python -B forge/tools/ci.py --only=lint --only worklist`", JOBS, [": lint, pages --"], [], 0),
    (dispatch.CI_RUN.join("``"), JOBS, [], ["ci jobs"], 0),
    ("`python -B forge/tools/ci.py check --base main`", JOBS, ["3 of 3"], [], 0),
    ("`python -B forge\\tools\\lint_ratchet.py`; `python -B forge/tools/worklist.py check --base main`", JOBS, ["1 of 3", ": pages --"], [], 0),
    ("`python -B forge/tools/worklist.py list`", JOBS, ["3 of 3"], [], 0),
    ("`python -B \"forge/tools/ci.py\" --only lint`", JOBS, ["2 of 3", ": worklist, pages --"], [], 0),
    ("`timeout 600 python -B forge/tools/ci.py --only lint`", JOBS, ["2 of 3", ": worklist, pages --"], [], 0),  # a wrapper word hides no run (F3)
    ("`python -B forge/tools/ci.py --only lint,worklist`", JOBS, ["1 of 3", ": pages --"], [], 0),  # T2: `a,b` names both rows
    ("`python -B forge/tools/ci.py --only g`", [dict(j, group="g") if j["id"] in ("lint", "worklist") else j for j in JOBS], ["1 of 3", ": pages --"], [], 0),
    (PYT, MANY(20), ["j19 --"], ["more"], 0),
    (PYT, MANY(21), ["21 of 21", "j19, and 1 more --"], ["j20"], 0),
    (PYT, "{bad", ["ci jobs not printed: ", "not valid JSON"], [], 0),
    (PYT, [job("x", "python -B {x}")], ["1 of 1", ": x --"], [], 0),
    (None, JOBS, ["missing: DoD", "3 of 3"], ['"event": "prepare"'], 1),
])
def test_ci_jobs_line(tmp_path, capsys, dod, jobs, want, unwanted, code):
    got, out = ci_run(tmp_path, capsys, dod, jobs)
    wrote = any('"event": "prepare"' in open(os.path.join(d, f), encoding="utf-8").read()
                for d, _, fs in os.walk(tmp_path / "logs") for f in fs)
    assert want != [LINE] or out.count(LINE) == 1  # F2: the line is printed once
    assert got == code and [w for w in want if w not in out] == [] and [u for u in unwanted if u in out] == [] and wrote == (code == 0)


def test_ci_jobs_critic_with_owns_and_no_owns(tmp_path, capsys):
    assert LINE in ci_run(tmp_path, capsys, PYT, role="critic")[1]
    assert dispatch.ci_lines(str(tmp_path), "x", []) == []


# expected from: spec 20261224-rules-round-statements Node A, item 3 and edge 2
FORM = b"# C\n## Other\nx\n## Dispatch form\n- rule one\n"
BLOCK = "\n".join(dispatch.REQUIREMENTS) + "\n"  # B1, B2 of t-10996AQF: one block, after the section and in `new --help`


@pytest.mark.parametrize("page,want", [
    (FORM, "  - rule one\n" + BLOCK), (b"# C\n", "no section"), (FORM + b"## Dispatch form\ny\n", "stands 2 times"),
    (b"## Dispatch form\n\n", "no section"), (None, "absent"), (b"\xff", "not text"),
])
def test_form_prints_the_section_or_the_reason(tmp_path, capsys, page, want):
    page is None or put(tmp_path, dispatch.PAGE, page)
    assert dispatch.main(["--root", str(tmp_path), "form"]) == 0 and want in (out := capsys.readouterr().out) and (page != FORM or out == want)
    with pytest.raises(SystemExit, match="^0$"):
        dispatch.main(["new", "--help"])
    assert BLOCK in (told := capsys.readouterr().out) and "one of: " + ", ".join(dispatch.ROLES) in " ".join(told.split()) and "--note at most %d characters" % dispatch.journal.NOTE_MAX in BLOCK and all(x.isascii() and len(x) < 200 for x in dispatch.REQUIREMENTS)


# expected from: spec 20261224-rules-round-statements Node D, item 1 and its edges
ADD = "; `python -B forge/tools/ci.py --local --head HEAD` once after the commit (the checks a push runs, no test set: not the wide local run the worker rule forbids)"
ONLY = "`python -B forge/tools/ci.py --only lint`"


@pytest.mark.parametrize("dod,jobs,role,owns,want", [
    (PYT, JOBS, "builder", ("x/a.py",), PYT + ADD), ("pytest x", JOBS, "builder", ("x/a.py",), "`pytest x`" + ADD),
    ("`c` then ci.py", JOBS, "builder", ("x/a.py",), "`c` then ci.py" + ADD), (ONLY, JOBS, "builder", ("x/a.py",), ONLY),
    (PYT, JOBS, "critic", ("x/a.py",), PYT), (PYT, JOBS, "builder", (), PYT), (PYT, None, "builder", ("x/a.py",), PYT),
    (PYT, "{bad", "builder", ("x/a.py",), PYT), (None, JOBS, "builder", ("x/a.py",), ""),
])
def test_builder_dod_gets_the_local_ci_run(tmp_path, capsys, dod, jobs, role, owns, want):
    code, out = ci_run(tmp_path, capsys, dod, jobs, role, owns)
    assert "\nDoD: %s\n" % want in out
    stored = [json.loads(l).get("dod") for p in (tmp_path / "logs").rglob("*.jsonl") for l in p.read_text(encoding="utf-8").splitlines()
              if '"event": "prepare"' in l]
    assert stored == ([want] if code == 0 else []) and ("ci jobs: " in out) == (want == ONLY or role == "critic" or dod is None)


# expected from: dispatch t-10996AQF edges C1-C4 (case t-10944IMT): the refusal of an open holder gains one fact line when main names it
FACT = ("\nfact: main names t-2 in %s %s. If that commit is its work, its close line may live in a journal not merged here (another session's branch): land that branch's journal "
        "(git fetch origin <branch>; git merge), or accept t-2 here naming that commit (B14 rule 6). If it only mentions t-2 (a dispatch record, a review), the task may still be running: the hold stands")
HELD = "held: x/a.py by t-2 (open) -- accept or reject t-2 if it is done or dead (B14 rule 6), or narrow your owns; an open task holds the owns of the newest header of each role that names any"


@pytest.mark.parametrize("subjects,named", [
    (["work of t-2: done"], "work of t-2: done"), (["a (t-2)", "b w/t-2"], "b w/t-2"), (["x"], None), (["t-20 and t-2ABC and at-2"], None),
    (["t-2 off main"], None), (["t-2 on origin"], "t-2 on origin"), (None, None),
])
def test_held_refusal_names_the_commit_of_main(tmp_path, subjects, named):
    if subjects is not None:
        repo(tmp_path)
        subjects[0].startswith("t-2 o") and git(tmp_path, "checkout", "-q", "-b", "w/t-2")  # stays there: HEAD is not main
        for m in subjects:
            git(tmp_path, "commit", "-q", "--allow-empty", "-m", m)
        subjects == ["t-2 on origin"] and git(tmp_path, "update-ref", "refs/remotes/origin/main", "HEAD")
    sha = named and subprocess.run(["git", "-C", str(tmp_path), "log", "-1", "--format=%h"], capture_output=True, text=True).stdout.strip()
    assert dispatch.judge_held((("open", {"t-2": ["x"]}),), ["x/a.py"], str(tmp_path)) == HELD + (FACT % (sha, named) if named else "")


def test_outside_owns_refusal_names_the_form_that_passes(tmp_path, capsys):  # expected from: dispatch t-11081RIL edge D2
    lines(tmp_path / "root", [])
    args = ["--root", str(tmp_path / "root"), "new", "--role", "critic", "--session", "s-1", "--non-goals", "n", "--handoff", "h",
            "--edges", "e", "--dod", "`c`", "--siblings", "none", "--owns"]
    assert dispatch.main(args + [(tmp_path / "x.md").as_posix() + " (new)"]) == 1
    form = re.search(r"file://\S+ \(new\)", capsys.readouterr().out)
    assert form and dispatch.main(args + [form.group(0)]) == 0
