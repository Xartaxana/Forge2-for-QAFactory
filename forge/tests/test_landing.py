# card: L-469LOQ
"""landing.py on one temp git world: the ccr-31bbe3ed-ng613n shape (a merge of main with -s ours drops main's files)."""
import os
import subprocess
import sys

import pytest

TOOL = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools", "landing.py")


def g(d, *a):
    r = subprocess.run(["git", "-C", d, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"] + list(a),
                       check=True, capture_output=True, text=True)
    return r.stdout.strip()


def put(d, name):
    p = os.path.join(d, name)
    os.makedirs(os.path.dirname(p), exist_ok=True)
    with open(p, "w") as fh:
        fh.write(name * 20)  # long body so a rename is detected as one
    g(d, "add", "-A")
    g(d, "commit", "-qm", "c " + name)


def run(d, head, base="main", env=None):
    cmd = [sys.executable, "-B", TOOL, "--root", d, "--head", head] + (["--base", base] if base else [])
    r = subprocess.run(cmd, capture_output=True, text=True, env=dict(os.environ, **(env or {})))
    return r.returncode, r.stdout


@pytest.fixture(scope="module")
def w(tmp_path_factory):
    d = str(tmp_path_factory.mktemp("w"))
    g(d, "init", "-q", "-b", "main")
    put(d, "a.txt")
    g(d, "branch", "own")
    g(d, "branch", "ours")
    put(d, "f/new1.txt")
    g(d, "checkout", "-q", "own")
    g(d, "rm", "-q", "a.txt")
    g(d, "commit", "-qm", "del a")
    put(d, "b.txt")
    g(d, "mv", "b.txt", "c.txt")
    g(d, "commit", "-qm", "rename b")
    g(d, "checkout", "-q", "ours")
    put(d, "own.txt")
    g(d, "merge", "-q", "main", "-m", "merge main normally")
    first = g(d, "rev-parse", "HEAD")
    g(d, "checkout", "-q", "main")
    put(d, "f/new2.txt")
    g(d, "checkout", "-q", "ours")
    g(d, "merge", "-q", "-s", "ours", "main", "-m", "merge main ours")
    bad = g(d, "rev-parse", "HEAD")
    g(d, "checkout", "-qb", "hop2", first)
    put(d, "h.txt")
    g(d, "merge", "-q", "ours", "-m", "take ours")
    g(d, "checkout", "-qb", "door", "ours")
    g(d, "checkout", "main", "--", "f/new2.txt")
    g(d, "commit", "-qm", "restore")
    g(d, "rm", "-q", "f/new2.txt")
    g(d, "commit", "-qm", "delete on purpose")
    return d, first[:8], bad[:8]


@pytest.mark.parametrize("head", ["ours", "hop2"])
def test_ours_merge_named_in_both_hops(w, head):
    d, first, bad = w
    code, out = run(d, head)
    assert code == 1 and "f/new2.txt" in out and "f/new1.txt" not in out
    assert "merge " + bad in out and first not in out and "door:" in out


@pytest.mark.parametrize("head", ["own", "main", "door"])
def test_own_delete_rename_plain_and_the_door_are_green(w, head):
    assert run(w[0], head)[0] == 0


def test_bad_refs_are_named_and_forge_base_is_honoured(w):
    d = w[0]
    assert "nope" in run(d, "ours", base="nope")[1] and run(d, "ours", base="nope")[0] == 2
    code, out = run(d, "nope")
    assert code == 2 and "nope" in out
    assert run(d, "ours", base=None, env={"FORGE_BASE": "main"})[0] == 1


# expected from: dispatch t-10843IMT item 2 (a changed file's line beginning with seven `<` or `>` and a space is named with its
# line number; indented, mid-line, `=` alone, binary, deleted and unchanged files are not); review t-10849IMT F3, F5 (a bare
# marker and the diff3 base line count; a failing git grep is "cannot judge"); markers are built from pieces
def test_conflict_marker_in_a_changed_file_is_red(tmp_path):
    d = str(tmp_path)
    ours, theirs, mid = "<" * 7 + " HEAD", ">" * 7 + " main", "=" * 7

    def commit(files, rm=()):
        for name, text in files.items():
            (tmp_path / name).parent.mkdir(exist_ok=True)
            (tmp_path / name).write_bytes(text.encode())
        for name in rm:
            (tmp_path / name).unlink()
        g(d, "add", "-A")
        g(d, "commit", "-qm", "c")

    g(d, "init", "-q", "-b", "main")
    commit({"old.md": ours + "\n", "gone.md": theirs + "\n"})
    g(d, "checkout", "-qb", "legal")
    commit({"ok.md": "  %s\nsee %s\n%s\n%sx\n" % (ours, theirs, mid, "<" * 7), "bin": "\0\n" + ours + "\n"}, rm=["gone.md"])
    code, out = run(d, "legal")
    assert code == 0 and "no conflict marker" in out, out
    commit({"a b/\u0444.md": "one\n%s\ntwo\n%s\n%s\n" % (ours, mid, theirs)})
    code, out = run(d, "legal")
    assert code == 1 and [x.strip() for x in out.splitlines()[1:-1]] == ["a b/\u0444.md:2", "a b/\u0444.md:5"] and "resolve the merge" in out, out
    commit({"a b/\u0444.md": "%s\r\n%s\n%sx\n" % ("<" * 7, "|" * 7, "|" * 8)})
    code, out = run(d, "legal")
    assert code == 1 and [x.strip() for x in out.splitlines()[1:-1]] == ["a b/\u0444.md:1", "a b/\u0444.md:2"] and "is indented" in out, out
    g(d, "config", "grep.threads", "x")
    code, out = run(d, "legal")
    assert code == 2 and "git grep" in out, out
