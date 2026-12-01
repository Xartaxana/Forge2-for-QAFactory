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
    ([PREP, ACC], "forge/tools/x.py (new)", [], {"branch": "ahead"}, 1, "held: forge/tools/x.py by t-2 (accepted, not in main)"),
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


def check(tmp_path, given, owns):
    text = HEAD % ("\n".join(given), "\n".join(owns))
    return run("dispatch.py", ["check", "-"], tmp_path, text.replace("@", str(tmp_path).replace("\\", "/")).encode())


# expected from: card B18 (d) edges and K4 (the first-word rule, URLs, the doors, 200 checked / 201 refused)
@pytest.mark.parametrize("given,owns,code,word", [
    (["@/no/spec.md"], ["a (new)"], 1, "given missing: %s/no/spec.md -- " + DOOR),
    (["@/spec.md -- the frame"], ["a (new)"], 0, "ok"),
    (["https://github.com/o/r/pull/3", "q2a"], ["a (new)"], 0, "not a path, not checked: https://github.com/o/r/pull/3"),
    (["q2a"], ["forge/x.py"], 1, "owns missing: forge/x.py (mark it (new))"),
    (["q2a"], ["forge/x.py (new)"], 0, "ok"),
    (["q2a"], ["a%d (new)" % i for i in range(199)], 0, "ok"),  # 1 given + 199 owns = 200 entries
    (["q2a"], ["a%d (new)" % i for i in range(200)], 1, "paths not checked: 201 over 200 -- own the directory, or split the dispatch"),
])
def test_paths(tmp_path, given, owns, code, word):
    put(tmp_path, "spec.md", b"x")
    got, out = check(tmp_path, given, owns)
    assert got == code and word.replace("%s", str(tmp_path).replace("\\", "/")) in out


# expected from: card B18 (f), K6 (`new` prints the duties line; a header without it is `missing: duties`)
def test_duties(tmp_path):
    got, out = fresh(tmp_path)
    assert got == 0 and "duties: one verification run after your last edit, its output in your hand-back; you never run journal.py" in out
    got, out = run("dispatch.py", ["check", "-"], tmp_path, (HEAD % ("q2a", "a (new)")).replace("duties: d\n", "").encode())
    assert got == 1 and "missing: duties" in out
