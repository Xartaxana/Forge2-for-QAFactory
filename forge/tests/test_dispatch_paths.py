# card: B18
"""Dispatch half of card B18: path checks (K4), held owns (K5), the duties line (K6). Every run uses a tmp_path root."""
import json
import subprocess

import pytest

from test_token_tools import BASE, new, put, run, seeded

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
ACC = ("t-2", "accept", {})


# expected from: card B18 (e) edges and K5 (components: tools2 is not inside tools; ` (new)` stripped; the same task never flags;
# a closed task is held while its branch is not in main; an unknown never reads as free) and D-4 (a refused `new` writes nothing)
@pytest.mark.parametrize("rows,ours,extra,git_kw,code,word", [
    ([PREP], "forge/tools/x.py (new)", [], None, 1, "held: forge/tools/x.py by t-2 (open) -- return or accept t-2 if it is dead"),
    ([PREP], "forge/tools (new)", [], None, 1, "held: forge/tools by t-2 (open)"),  # equal
    ([("t-2", "prepare", {"owns": ["forge/tools/x.py (new)"]})], "forge (new)", [], None, 1, "by t-2 (open)"),  # containing
    ([PREP], "forge/tools2/x.py (new)", [], None, 0, "ok"),
    ([PREP], "forge/tools/x.py (new)", ["--task", "t-2"], None, 0, "ok"),
    ([PREP, ACC], "forge/tools/x.py (new)", [], {"branch": "ahead"}, 1, "held: forge/tools/x.py by t-2 (closed, not in main)"),
    ([PREP, ("t-2", "reject", {})], "forge/tools/x.py (new)", [], {"branch": "ahead"}, 1, "by t-2 (closed, not in main)"),  # F6: a reject too
    ([("t-2", "prepare", {"owns": ["forge/a b.py"]})], "forge/a b.py (new)", [], None, 1, "held: forge/a b.py by t-2 (open)"),  # spaced: unquoted
    ([PREP, ACC], "forge/tools/x.py (new)", [], {"branch": "merged"}, 0, "ok"),
    ([PREP, ACC], "forge/tools/x.py (new)", [], {}, 0, "ok"),
    ([PREP, ACC], "forge/tools/x.py (new)", [], {"branch": "ahead", "main": "trunk"}, 1, "held owns not judged: git failed:"),
    ([PREP], "forge/tools/x.py (new)", [], "broken", 1, "held owns not judged: journal incomplete"),
    ([("t-2", "prepare", {"owns": "forge/tools"})], "forge/tools/x.py (new)", [], None, 1, "held owns not judged: journal incomplete"),
])
def test_held_owns(tmp_path, rows, ours, extra, git_kw, code, word):
    lines(tmp_path, rows, "{broken\n" if git_kw == "broken" else "")
    if isinstance(git_kw, dict):
        repo(tmp_path, **git_kw)
    got, out = new(tmp_path, [ours], extra=extra)
    assert got == code and word in out and (sum(f.read_text().count("\n") for f in tmp_path.glob("logs/journal/*.jsonl")) > 1 + len(rows) + ("broken" == git_kw)) == (code == 0)  # a refusal writes nothing


def fresh(tmp_path):
    """A first issue with no journal file at all: a repo, and an old journal to seed the id from."""
    (tmp_path / "m").mkdir()
    repo(tmp_path / "m")
    put(tmp_path, "seed/a.jsonl", b'{"task": "t-5"}\n')
    return run("dispatch.py", BASE + ["--owns", "forge/x.py (new)", "--seed-from", str(tmp_path / "seed")], tmp_path / "m")


def test_held_owns_no_journal(tmp_path):
    got, out = fresh(tmp_path)
    assert got == 0 and "held owns: no journal" in out


HEAD = ("task: t\nrole: builder\ncaps: x\ngiven:\n%s\nowns:\n%s\nnon-goals: n\nhandoff: h\nedges: e\nDoD: `c`\nsiblings: s\n"
        "test: t\nduties: d\n")


# expected from: card B18 (d) edges, K4 and the F1 edge of t-9118 (`new` backticks every spaced entry; the entry is judged unwrapped;
# a given keeps its whole text when it exists, else its first word is the path). `new` (not `check`) is the door: the card's own
# K4 example passes it. The 200 cap rows live in test_token_tools.py::test_dispatch_check.
@pytest.mark.parametrize("given,code,word", [
    ("the spec: @/spec.md heading `### B18`", 0, "ok"),
    ("@/spec.md -- the frame", 0, "ok"),
    ("@/spec.md", 0, "ok"),
    ("@/no/spec.md -- the frame", 1, "given missing: @/no/spec.md -- " + DOOR),
])
def test_given_through_new(tmp_path, given, code, word):
    seeded(tmp_path)
    put(tmp_path, "spec.md", b"x")
    r = str(tmp_path).replace("\\", "/")
    got, out = new(tmp_path, ["a (new)"], extra=["--given", given.replace("@", r)])
    assert got == code and word.replace("@", r) in out


# expected from: card B18 (e) edge, t-9118 F7: `held owns: <n> open dispatches carry no owns` once, absent at 0
@pytest.mark.parametrize("rows,line", [
    ([PREP], False),
    ([("t-3", "prepare", {}), ("t-4", "prepare", {})], True),
])
def test_no_owns_line(tmp_path, rows, line):
    lines(tmp_path, rows)
    got, out = new(tmp_path, ["a (new)"])
    assert got == 0 and (out.count("held owns: 2 open dispatches carry no owns") == 1) == line and ("carry no owns" in out) == line


# expected from: card B18 (f), K6 (`new` prints the duties line; a header without it is `missing: duties`)
def test_duties(tmp_path):
    got, out = fresh(tmp_path)
    assert got == 0 and "duties: one verification run after your last edit, its output in your hand-back; you never run journal.py" in out
    got, out = run("dispatch.py", ["check", "-"], tmp_path, (HEAD % ("q2a", "a (new)")).replace("duties: d\n", "").encode())
    assert got == 1 and "missing: duties" in out
