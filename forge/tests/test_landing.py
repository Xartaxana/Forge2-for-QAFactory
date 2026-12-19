# card: L-469LOQ
"""landing.py on temp repos: the ccr-31bbe3ed-ng613n shape (a merge of main with -s ours drops main's files)."""
import os
import subprocess
import sys

TOOL = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools", "landing.py")


def g(d, *a):
    subprocess.run(["git", "-C", d, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"] + list(a),
                   check=True, capture_output=True)


def put(d, name, text="x"):
    p = os.path.join(d, name)
    os.makedirs(os.path.dirname(p), exist_ok=True)
    with open(p, "w") as fh:
        fh.write(text + name * 20)  # long body so a rename is detected as one
    g(d, "add", "-A")
    g(d, "commit", "-qm", "c " + name)


def run(d, base="main", head="HEAD"):
    r = subprocess.run([sys.executable, "-B", TOOL, "--root", d, "--base", base, "--head", head], capture_output=True, text=True)
    return r.returncode, r.stdout


def repo(tmp_path):
    d = str(tmp_path)
    g(d, "init", "-q", "-b", "main")
    put(d, "a.txt")
    g(d, "checkout", "-qb", "side")
    return d


def test_ours_merge_loses_main_files(tmp_path):
    d = repo(tmp_path)
    g(d, "checkout", "-q", "main")
    put(d, "f/new1.txt")
    put(d, "f/new2.txt")
    g(d, "checkout", "-q", "side")
    put(d, "own.txt")
    g(d, "merge", "-q", "-s", "ours", "main", "-m", "merge main ours")
    code, out = run(d, base="main")
    assert code == 1 and "f/new1.txt" in out and "f/new2.txt" in out and "merge " in out
    assert "not found" not in out


def test_own_delete_and_rename_and_plain_are_green(tmp_path):
    d = repo(tmp_path)
    assert run(d)[0] == 0
    put(d, "b.txt")
    g(d, "rm", "-q", "a.txt")
    g(d, "commit", "-qm", "del a")
    g(d, "mv", "b.txt", "c.txt")
    g(d, "commit", "-qm", "rename b")
    assert run(d)[0] == 0
    g(d, "checkout", "-q", "main")
    g(d, "checkout", "-qb", "side2")
    g(d, "mv", "a.txt", "z.txt")
    g(d, "commit", "-qm", "rename a")
    assert run(d)[0] == 0


def test_missing_base_cannot_judge(tmp_path):
    d = repo(tmp_path)
    code, out = run(d, base="nope")
    assert code == 2 and "cannot judge" in out
