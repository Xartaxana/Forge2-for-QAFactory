# card: B2
"""L-462WAS: the old factory repositories on every host, the cloud block on the cloud host only, cut last, inside CAP."""
import importlib
import json
import os
import subprocess
import sys

FORGE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, os.path.join(FORGE, "hooks"))
sst = importlib.import_module("session_start")
QA, OLDF = "Xartaxana/QAFactory (qa-factory/)", "Xartaxana/Forge-for-QAFactory (old forge, frozen 25.11.2026, ai-packages/qa-factory/)"


def world(tmp_path, monkeypatch):
    for d in ("me/forge", "me/logs/journal", "QAFactory/.git", "Forge-for-QAFactory"):
        (tmp_path / d).mkdir(parents=True)
    (tmp_path / "me/forge/BOOT.md").write_text("boot", encoding="utf-8")
    (tmp_path / "me/logs/journal/me.jsonl").write_text('{"ts": "2026-12-01T00:00:00Z", "task": "t-1", "event": "dispatch"}\n', encoding="utf-8")
    for a in (("init", "-q", "-b", "main"), ("add", "forge"), ("commit", "-q", "-m", "x")):
        subprocess.run(["git", "-C", str(tmp_path / "me"), "-c", "user.name=t", "-c", "user.email=t@t", *a], capture_output=True, check=True)
    monkeypatch.setattr(sst, "process_list", lambda now: (None, 0, "off"))
    return str(tmp_path / "me")


def test_cap_at_the_boot_page_ceiling_on_the_cloud_host(monkeypatch):
    ceiling = json.load(open(os.path.join(FORGE, "budgets.json"), encoding="utf-8"))["rows"]["boot_page"]["ceiling"]
    monkeypatch.setenv("CLAUDE_CODE_REMOTE", "true")
    monkeypatch.setattr(sst, "boot_block", lambda root: ("B" * ceiling, True, None))
    out = sst.compose(os.path.dirname(FORGE), "resume")
    assert sst.emitted(out) <= sst.CAP and "\nold factory repos: " + QA in out and "\ncloud host (CLAUDE_CODE_REMOTE=true)" in out and out.rsplit("\n", 1)[-1].startswith("re-read now, whole") and out.startswith("B" * ceiling + "\n")


def test_cloud_block_cut_last():
    full, cut = sst.cloud_text({"CLAUDE_CODE_REMOTE": "true"})
    for extra, whole in ((0, True), (1, False)):
        p = {"boot": "", "bad": None, "check": "", "work": "", "now": "n", "last": "l", "snap": "s", "open": "o", "git": "g", "hooks": "h", "old": ("", ""), "wt": ("", ""), "nb": ("N" * 300, "[cut: nb]"), "repos": "REPOS", "cloud": (full, cut), "field": "re-read now"}
        p["boot"] = "b" * (sst.CAP - sst.emitted(sst.render(p, 4)) - 1 + extra)
        got = sst.fit(p)
        assert (full in got) is whole and (cut in got) is not whole and "[cut: nb]" in got and "REPOS" in got and sst.emitted(got) <= sst.CAP and got.endswith("\nre-read now"), extra


def test_repos_line_everywhere_cloud_block_on_the_cloud_only_unknown_in_a_linked_worktree(tmp_path, monkeypatch):
    root = world(tmp_path, monkeypatch)
    ON = "cloud host (CLAUDE_CODE_REMOTE=true): attach another repo read only with the add_repo tool (it may be deferred: load it by name first); it lands beside this checkout\n"
    for value, cloud in ((" TRUE\n", True), ("1", False), ("", False)):
        monkeypatch.setenv("CLAUDE_CODE_REMOTE", value)
        repos = "old factory repos: %s; %s\n" % ((QA + ": attached", OLDF + ": not attached") if cloud else (QA, OLDF))
        tail = ON + sst.CLOUD_ROADS + "\n" if cloud else ""
        assert sst.WHERE + "\n" + repos + tail + "re-read now, whole" in sst.compose(root, "resume", sid="me"), value
    subprocess.run(["git", "-C", root, "worktree", "add", "-q", str(tmp_path / "wt"), "-b", "w/t"], capture_output=True, check=True)
    assert sst.repos_text(str(tmp_path / "wt"), True).count(": unknown -- linked worktree") == 2
