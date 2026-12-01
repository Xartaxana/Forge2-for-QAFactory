# card: B17
"""Tests of the start tools of card B17: snapshot.py's shared git deadline (FH-2060). Input comes from outside: --root and the clock."""
import datetime
import json
import os
import subprocess
import sys

TOOLS = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools")
sys.path.insert(0, TOOLS)
import snapshot  # noqa: E402


def test_snapshot_git_facts_share_one_deadline(tmp_path, monkeypatch, capsys):
    subprocess.run(["git", "-C", str(tmp_path), "init", "-q"], capture_output=True)
    snapshot.main(["--root", str(tmp_path)])  # inside the deadline: git answers
    text = open(capsys.readouterr().out.strip(), encoding="utf-8").read()
    assert "## git status --short\nclean" in text and "(not collected" not in text
    monkeypatch.setattr(snapshot, "GIT_DEADLINE_S", -1)  # the deadline is gone before the first call: every git fact is `?`
    snapshot.main(["--root", str(tmp_path)])
    text = open(capsys.readouterr().out.strip(), encoding="utf-8").read()
    assert text.count("? (not collected: deadline)") == 2 and "## open tasks" in text  # status and branch; the file is still written


HOOKS = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "hooks")
sys.path.insert(0, HOOKS)
import session_start as sst  # noqa: E402


def block6(tmp_path, monkeypatch, files, carriers, sid="me", lists=None):
    """B14 block (6) on a fixture repo: journal files {name: [(ts, task, event)]}, carriers.json text, worklist.yaml text."""
    root = str(tmp_path)
    run = lambda *a: subprocess.run(["git", "-C", root, "-c", "user.name=t", "-c", "user.email=t@t"] + list(a), capture_output=True, check=True)
    run("init", "-q", "-b", "main")
    for rel, text in {"forge/BOOT.md": "boot", "forge/carriers.json": carriers, "forge/worklist.yaml": lists}.items():
        if text is not None:
            os.makedirs(os.path.dirname(os.path.join(root, rel)), exist_ok=True)
            open(os.path.join(root, rel), "w").write(text)
    run("add", "-A")
    run("commit", "-q", "-m", "x")
    os.makedirs(os.path.join(root, "logs", "journal"))
    for name, evs in files.items():
        open(os.path.join(root, "logs", "journal", name + ".jsonl"), "w").write(
            "".join(json.dumps({"ts": t, "task": k, "event": e}) + "\n" for t, k, e in evs))
    monkeypatch.setattr(sst, "process_list", lambda now: (None, 0, "off"))
    return root, lambda: sst.compose(root, "resume", sid=sid)


def test_block6_neighbours_worktrees_dirty_refusals(tmp_path, monkeypatch):  # card B14 K8, rule 5; t-1966 F3
    fresh = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    held = json.dumps({"records": [{"id": "L-7", "state": "in_work", "by": "nb1"}, {"id": "L-8", "state": "open"}]})
    files = {"me": [(fresh, "t-1", "dispatch")], "nb1": [(fresh, "t-2", "dispatch")], "git-hooks": [(fresh, "", "hook")],
             "gone": [(fresh, "t-3", "dispatch"), (fresh, "", "session_end")], "old": [("2026-01-01T00:00:00Z", "t-4", "dispatch")]}
    root, out = block6(tmp_path, monkeypatch, files, '[{"carrier": "forge/BOOT.md", "writer": "hand"}]', lists=held)
    subprocess.run(["git", "-C", root, "worktree", "add", "-q", root + "-wt", "-b", "w/t-2"], check=True)
    open(os.path.join(root, "forge", "BOOT.md"), "w").write("changed")
    text = out()
    assert "session: me\n" in text and "- nb1 last %s: open t-2; takes L-7" % fresh in text  # a neighbour, with its open task and take
    assert "git-hooks last" not in text and "- gone" not in text and "- me last" not in text  # no hooks file, no ended, no own file
    assert "older sessions without session_end: 1" in text and "dirty hand files: forge/BOOT.md" in text
    assert "(w/t-2) -- task open@nb1" in text and text.count("worktrees:") == 1  # the one worktree list, with its task state
    assert text.count("refused here: ") == 1 and "(door: name your files)" in text
    assert "session: unknown -- no session id" in sst.compose(root, "resume")
    subprocess.run(["git", "-C", root, "worktree", "remove", "--force", root + "-wt"], check=True)


def test_block6_unknowns_and_cut(tmp_path, monkeypatch):  # card edges: no writer column / no carriers.json is `unknown`, never `none`; >5 -> 5 and N more
    fresh = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    root, out = block6(tmp_path, monkeypatch, {"n%d" % i: [(fresh, "", "x")] for i in range(7)}, '[{"carrier": "forge/BOOT.md"}]', lists="{broken")
    text = out()
    assert "unknown -- no writer column" in text and "- and 2 more" in text and "takes ?" in text and text.count("- n") == 5 + 1
    os.remove(os.path.join(root, "forge", "carriers.json"))
    assert "dirty hand files: unknown -- no carriers.json (B7)" in out()
    p = {"nb": ("neighbours: 0 dirty", "[cut: neighbours, dirty hand files]"), "sid": "s", "hooks": "h", "boot": "b", "git": "g", "field": "f", "prev": "",
         "check": "", "work": "", "now": "n", "last": "l", "snap": "s", "open": "o", "old": ("o", "o"), "wt": ("w", "w")}
    assert "refused here" in sst.render(p, 4) and "[cut: neighbours, dirty hand files]" in sst.render(p, 4)
