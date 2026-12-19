# card: L-472LOQ
"""arm.py prepare leaves each clone ONE root commit (L-472LOQ: git log -p in the copy printed the seeded change).
expected from: the card's edge (one commit, no other ref, empty reflog, no tag) and L-472LOQ."""
import importlib
import os
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
sys.path.insert(0, os.path.join(ROOT, "measure", "tools"))
arm = importlib.import_module("arm")


def run(cwd, *a):
    return subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@t"] + list(a), cwd=cwd, capture_output=True, text=True, check=True).stdout


def make_source(path):
    os.makedirs(path)
    run(path, "init", "-q", "-b", "dev")
    for i, text in enumerate(("one\n", "one\ntwo\n")):
        with open(os.path.join(path, "f.txt"), "w") as fh:
            fh.write(text)
        run(path, "add", "-A")
        run(path, "commit", "-q", "-m", "c%d" % i)
    run(path, "tag", "v1")
    run(path, "branch", "other")


def prepare_like(tmp_path, seeded):
    src = str(tmp_path / "src")
    make_source(src)
    arm_dir = str(tmp_path / "arm")
    os.makedirs(arm_dir)
    card = {"sources": [{"name": "app", "path": src}], "work": "app"}
    patch = None
    if seeded:
        patch = str(tmp_path / "p.diff")
        with open(patch, "w") as fh:
            fh.write("--- a/f.txt\n+++ b/f.txt\n@@ -1,2 +1,2 @@\n one\n-two\n+SEEDEDLINE\n")
    before = {"app": arm.source_state(src)}
    rec = {}
    clones = arm.clone_sources(card, arm_dir, patch, rec)
    arm.squash(clones["app"])
    arm.record_tail(card, clones, before, rec)
    return clones["app"], rec


def check_one_commit(clone):
    assert run(clone, "log", "--all", "--format=%H").split() == [run(clone, "rev-parse", "HEAD").strip()]
    assert run(clone, "rev-list", "--all", "--count").strip() == "1"
    assert run(clone, "branch", "-a", "--format=%(refname:short)").split() == ["dev"]
    assert run(clone, "tag").strip() == ""
    assert run(clone, "reflog", "--all").strip() == ""
    assert "in-pack: 3\n" in run(clone, "count-objects", "-v")  # commit, tree, blob: nothing else survives
    assert run(clone, "fsck", "--lost-found", "--unreachable").strip() == ""


def test_seeded_prepare_one_commit(tmp_path):
    clone, rec = prepare_like(tmp_path, True)
    check_one_commit(clone)
    assert "SEEDEDLINE" in open(os.path.join(clone, "f.txt")).read()
    # the diff of HEAD is the whole tree as added: the seeded line is not told apart from the rest
    assert "-two" not in run(clone, "log", "--all", "-p") and "--- /dev/null" in run(clone, "show", "HEAD")
    assert rec["clones"]["app"]["head"] == run(clone, "rev-parse", "HEAD").strip()


def test_unseeded_prepare_one_commit(tmp_path):
    clone, _ = prepare_like(tmp_path, False)
    check_one_commit(clone)
    assert run(clone, "status", "--porcelain") == ""
