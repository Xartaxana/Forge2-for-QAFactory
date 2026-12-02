# card: B18
"""Dispatch half of card B18: path checks (K4), held owns (K5), the duties line (K6). Every run uses a tmp_path root."""
import json
import shutil
import subprocess

import pytest

from test_token_tools import BASE, put, run, seeded
import dispatch  # noqa: E402 -- on sys.path through test_token_tools

DOOR = "write the absolute path, or prose without a slash"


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
    ([PREP], "forge/tools/x.py (new)", [], None, 1, "held: forge/tools/x.py by t-2 (open) -- return or accept t-2 if it is dead"),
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
    got = dispatch.main(["--root", r] + BASE + ["--owns", r + "/" + ours, "--session", "s1"] + [x.replace("@", r) for x in extra])
    out = capsys.readouterr().out
    assert got == code and word.replace("@", r) in out and out.count("carry no owns") == ("carry no owns" in word)
    assert ("note:" in out) == ("(closed," in word and code == 0)  # the note only where a closed task is the last writer
    assert (sum(f.read_text().count("\n") for f in tmp_path.glob("logs/journal/*.jsonl")) > 1 + len(rows) + ("broken" == git_kw)) == (code == 0)  # a refusal writes nothing


def fresh(tmp_path):
    """A first issue with no journal file at all: a repo, and an old journal to seed the id from."""
    (tmp_path / "m").mkdir()
    repo(tmp_path / "m")
    put(tmp_path, "seed/a.jsonl", b'{"task": "t-5"}\n')
    return run("dispatch.py", BASE + ["--owns", "forge/x.py (new)", "--seed-from", str(tmp_path / "seed")], tmp_path / "m")


HEAD = ("task: t\nrole: builder\ncaps: x\ngiven:\n%s\nowns:\n%s\nnon-goals: n\nhandoff: h\nedges: e\nDoD: `c`\nsiblings: s\n"
        "test: t\nduties: d\n")


# expected from: card B18 (f), K6 (`new` prints the duties line; a header without it is `missing: duties`); (e) with no journal at
# all nothing can hold a path (`held owns: no journal`, folded here from its own test: one python start fewer, N6)
def test_duties(tmp_path):
    got, out = fresh(tmp_path)
    assert got == 0 and "held owns: no journal" in out and "duties: one verification run after your last edit, its output in your hand-back; you never run journal.py" in out
    got, out = run("dispatch.py", ["check", "-"], tmp_path, (HEAD % ("q2a", "a (new)")).replace("duties: d\n", "").encode())
    assert got == 1 and "missing: duties" in out


AB = "forge/tests/test_a.py forge/tests/test_b.py"
# expected from: spec 20261202-code-held-build section 2.1, test rows 1-7 (one table row each; a row with two commands is two rows)
@pytest.mark.parametrize("role,dod,test,want", [
    ("builder", "`python -B -m pytest %s -q`" % AB, "none -- t", ["warning: wide test run (2 whole files): `pytest forge/tests/test_a.py forge/tests/test_b.py -q` -- narrow it by -k, :: or fewer files (CLAUDE.md Worker duties); nothing is refused"]),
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
