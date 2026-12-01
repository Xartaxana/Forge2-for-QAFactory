# card: B17
"""Tests of the start tools of card B17: snapshot.py's shared git deadline (FH-2060). Input comes from outside: --root and the clock."""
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
