# card: B2
"""L-462WAS: the old factory repositories on every host, the cloud block on the cloud host only, cut last, inside CAP."""
import importlib
import json
import os
import shutil
import subprocess
import sys

import pytest

FORGE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, os.path.join(FORGE, "hooks"))
sst = importlib.import_module("session_start")
QA, OLDF = "Xartaxana/QAFactory (qa-factory/)", "Xartaxana/Forge-for-QAFactory (old forge, frozen 25.11.2026, ai-packages/qa-factory/)"
START = "cloud start: bash forge/tools/cloud_start.sh (unshallow, Python 3.12 for the local gates), then read forge/CLOUD.md"


def world(tmp_path, monkeypatch):
    for d in ("me/forge", "me/logs/journal", "QAFactory/.git", "Forge-for-QAFactory"):
        (tmp_path / d).mkdir(parents=True)
    (tmp_path / "me/forge/BOOT.md").write_text("boot", encoding="utf-8")
    (tmp_path / "me/logs/journal/me.jsonl").write_text('{"ts": "2026-12-01T00:00:00Z", "task": "t-1", "event": "dispatch"}\n', encoding="utf-8")
    for a in (("init", "-q", "-b", "main"), ("add", "forge"), ("commit", "-q", "-m", "x")):
        subprocess.run(["git", "-C", str(tmp_path / "me"), "-c", "user.name=t", "-c", "user.email=t@t", *a], capture_output=True, check=True)
    monkeypatch.setattr(sst, "process_list", lambda now: (None, 0, "off"))
    monkeypatch.setattr(sst, "T0", None)  # L-662XHI: a T0 left by an earlier test of the worker spends the start budget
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
        assert START in got and (full in got) is whole and (cut in got) is not whole and "[cut: nb]" in got and "REPOS" in got and sst.emitted(got) <= sst.CAP and got.endswith("\nre-read now"), extra


def test_repos_line_everywhere_cloud_block_on_the_cloud_only_unknown_in_a_linked_worktree(tmp_path, monkeypatch):
    root = world(tmp_path, monkeypatch)
    ON = "cloud host (CLAUDE_CODE_REMOTE=true): attach another repo read only with the add_repo tool (it may be deferred: load it by name first); it lands beside this checkout\n"
    for value, cloud in ((" TRUE\n", True), ("1", False), ("", False)):
        monkeypatch.setenv("CLAUDE_CODE_REMOTE", value)
        repos = "old factory repos: %s; %s\n" % ((QA + ": attached", OLDF + ": not attached") if cloud else (QA, OLDF))
        tail = ON + sst.CLOUD_ROADS + "\n" + START + "\n" if cloud else ""
        assert sst.WHERE + "\n" + repos + tail + "re-read now, whole" in sst.compose(root, "resume", sid="me"), value
    subprocess.run(["git", "-C", root, "worktree", "add", "-q", str(tmp_path / "wt"), "-b", "w/t"], capture_output=True, check=True)
    assert sst.repos_text(str(tmp_path / "wt"), True).count(": unknown -- linked worktree") == 2


# expected from: the edges S1-S11 of dispatch t-10997AQF (card L-462WAS)
@pytest.mark.skipif(not shutil.which("bash"), reason="no bash on this host: cloud_start.sh is a bash script")
def test_cloud_start_script(tmp_path):
    def git(*a):
        subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@t", *a], capture_output=True, check=True)

    def run(clone, **env):
        base = dict(os.environ, CLAUDE_CODE_REMOTE="true", FORGE_CLOUD_VENV=str(venv), FORGE_CLOUD_PYTHON=sys.executable, FORGE_CLOUD_REQUIREMENTS=str(req))
        r = subprocess.run(["bash", str(tmp_path / clone / "forge/tools/cloud_start.sh")], env=dict(base, **env), capture_output=True, text=True)
        return r.returncode, r.stdout.splitlines()
    src, venv, req = tmp_path / "src", tmp_path / "venv", tmp_path / "req.txt"
    (src / "forge/tools").mkdir(parents=True)
    shutil.copy(os.path.join(FORGE, "tools", "cloud_start.sh"), src / "forge/tools")
    for a in (("init", "-q", "-b", "main"), ("add", "forge"), ("commit", "-q", "-m", "x"), ("commit", "-q", "--allow-empty", "-m", "y")):
        git("-C", str(src), *a)
    for name, depth in (("full", ()), ("shallow", ("--depth", "1")), ("broken", ("--depth", "1"))):
        git("clone", "-q", *depth, src.as_uri(), str(tmp_path / name))
    git("-C", str(tmp_path / "broken"), "remote", "set-url", "origin", str(tmp_path / "gone"))
    req.write_text("", encoding="utf-8")
    subprocess.run([sys.executable, "-m", "venv", "--without-pip", str(venv)], check=True)
    code, out = run("full", CLAUDE_CODE_REMOTE="")
    assert code == 0 and len(out) == 1 and "nothing done" in out[0], out  # S1
    code, out = run("full")
    assert code == 0 and "complete, nothing fetched" in out[0] and "ready" in out[2] and out[-1].endswith("PATH=%s/bin:$PATH" % venv) and "git push" in out[-1], out  # S3 S6 S10, F1
    assert run("full") == (code, out)  # S11
    code, out = run("shallow")
    assert code == 0 and "1 commits before, 2 after" in out[0] and "0 behind" in out[1], out  # S2 S5
    assert "nothing fetched" in run("shallow")[1][0]  # S11 after S2
    code, out = run("broken")
    assert code == 1 and "fetch failed: fatal:" in out[0] and "ready" in out[2], out  # S4
    code, out = run("full", FORGE_CLOUD_VENV=str(tmp_path / "none"), FORGE_CLOUD_PYTHON=str(tmp_path / "absent"))
    assert code == 1 and "lint fails where pyflakes is absent, and suppress, universality and crap print not judged here" in out[2] and not (tmp_path / "none").exists(), out  # S8, F7
    # expected from: findings F8, F9, F5 of forge/specs/reviews/20261225-t-10997AQF-cloud-start-review.md
    (tmp_path / "shim").mkdir()
    (tmp_path / "shim/timeout").write_text("#!/bin/sh\nexit 124\n", encoding="utf-8")
    (tmp_path / "shim/timeout").chmod(0o755)
    code, out = run("full", FORGE_CLOUD_VENV=str(tmp_path / "late"), PATH=str(tmp_path / "shim") + os.pathsep + os.environ["PATH"])
    assert code == 1 and "venv not made: no answer within 600 s" in out[2], out  # F8
    for pin, env in (("no-such-package-forge==1.0", {}), ("pip==0.1", {"PYTHONOPTIMIZE": "1"})):  # F9, then F5 on the venv F9 made
        req.write_text(pin + "\n", encoding="utf-8")
        code, out = run("full", FORGE_CLOUD_VENV=str(tmp_path / "pipvenv"), PIP_NO_INDEX="1", **env)
        assert code == 1 and "pip install failed: ERROR" in out[2] and "NOT ready" in out[-1], (pin, out)
