# card: L-472LOQ
"""arm.py prepare leaves each clone ONE root commit (L-472LOQ: git log -p in the copy printed the seeded change).
expected from: the card's edge (one commit, no other ref, empty reflog, no tag) and L-472LOQ."""
import importlib
import json
import os
import re
import subprocess
import sys

import pytest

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


# expected from: the t-10796IMT dispatch: the led arm answers `none` to the grant; a card with no key acts as today.
@pytest.mark.parametrize("key, want", [
    ({"launch_grant": "none"}, [["probe", "--profile", "p"], ["grant", "--answer", "none"]]),
    ({}, [["probe", "--profile", "p"], ["grant", "--answer", "grant", "--tool-config", "m.json"], ["probe", "--profile", "p"]])])
def test_launch_grant(tmp_path, monkeypatch, key, want):
    exe = tmp_path / "pkg" / "bin" / "os-arch" / "factory"
    for path in (exe, tmp_path / "work" / ".light-factory" / "factory" / "bin" / "os-arch" / "factory", tmp_path / "k.yaml"):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text("")
    calls = []
    monkeypatch.setattr(arm, "sh", lambda argv, cwd, env=None: calls.append(argv[1:]) or (0, "d" * 64 if "--digest" in argv else "launch: confirmed"))
    monkeypatch.setattr(arm, "parse_register", lambda text: ("CLAUDE.md", "line", "c.md", "call <request>", "block\n"))
    card = {"factory": str(exe), "profile": "p", "knowledge_store": str(tmp_path / "k.yaml"), **key}
    arm.install_factory(card, str(tmp_path / "work"), str(tmp_path), {"mcp_config": "m.json"}, str(tmp_path))
    assert [c[1:] for c in calls if c[0] == "host_adapter" and c[1] != "register"] == want


# expected from: the dispatch's "the harness's own project space on Windows known to the leak scan"; the slug rule is own_space's.
def test_own_space_windows(monkeypatch):
    monkeypatch.setattr(arm, "WINDOWS", True, raising=False)
    monkeypatch.setattr(arm.tempfile, "gettempdir", lambda: "C:\\U\\Temp")
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", "C:\\U\\.claude")
    work, slug = "C:\\runs\\r1\\app", "C--runs-r1-app"
    own = ["C:\\U\\Temp\\claude\\%s\\s\\tasks\\a.output" % slug, "/c/u/.claude/projects/%s/s/tool-results/b.txt" % slug]
    other = ["C:\\U\\Temp\\claude\\%s-x\\s" % slug, "C:/forge/key.yaml"]
    raw = json.dumps({"message": {"content": [{"type": "tool_use", "input": {"command": "cat " + " ".join(own + other)}}]}})
    found = arm.scan_paths([raw], work)[0]
    assert len(found) == 4 and sorted(arm.own_space(p, work) for p in found) == [False, False, True, True]
    assert any(arm.under(p, arm.posix_path("c:\\Forge")) for p in found)


# expected from: measure/rates.yaml claude-sonnet-5-5 (2, 10, cache_read 0.10, writes 2.50 and 4 per million): 16000/10^6 by hand.
@pytest.mark.parametrize("stage, price", [("s1", 0.016), ("gone", "unmeasured: no transcript of stage session gone")])
def test_session_money(tmp_path, monkeypatch, stage, price):
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "home"))
    work = tmp_path / "work"
    store = tmp_path / "home" / "projects" / re.sub(r"[^A-Za-z0-9]", "-", str(work))

    def line(mid, inp, out, read, w5, w1):
        usage = {"input_tokens": inp, "output_tokens": out, "cache_read_input_tokens": read,
                 "cache_creation": {"ephemeral_5m_input_tokens": w5, "ephemeral_1h_input_tokens": w1}}
        return json.dumps({"message": {"id": mid, "model": "claude-sonnet-5-5", "usage": usage}}) + "\n"
    for path, text in ((store / "s1.jsonl", line("A", 1000, 5, 10000, 2000, 0) + line("A", 1000, 100, 10000, 2000, 0)),
                       (store / "s1" / "subagents" / "agent-1.jsonl", line("B", 500, 200, 0, 0, 1000)),
                       (work / ".light-factory" / "free" / "r-1" / "stages.jsonl",
                        '{"kind":"road","road":"launched"}\n{"kind":"stage_session","session":"%s"}\n' % stage)):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text)
    got = arm.session_money(str(work), "2026-12-22")
    assert (got["price"], got["transcripts"], got["roads"]) == (price, 2, ["launched"])
