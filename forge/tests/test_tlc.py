# card: L-677NVY
"""The TLC runner's verdict, its refusals and its run list. No java starts: the outputs have the forms TLC 2.19 printed."""
import hashlib
import importlib.util
import json
import os
import re
import subprocess
import urllib.error

import pytest

SPEC = importlib.util.spec_from_file_location("tlc", os.path.join(os.path.dirname(os.path.dirname(__file__)), "tools", "tlc.py"))
tlc = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(tlc)

MAIN = {"run": "m", "module": "M", "config": "m.cfg", "kind": "main", "expect": 0, "says": "s", "fires": ["Go", "Stop"]}
CONTROL = {"run": "c", "module": "M", "config": "c.cfg", "kind": "control", "expect": 12, "says": "s", "invariant": "Inv"}


def cov(name, made):
    return "<%s line 4, col 1 to line 4, col 8 of module M>: 3:%d\n" % (name, made)


def broken(name):
    return "Error: Invariant %s is violated.\n" % name


def tla(tmp_path, monkeypatch, row, code=0, out="", argv=(), java="java", raises=None):
    """One row of a runs.json with the pin of a fake jar, judged by tlc.main."""
    jar = tmp_path / "jar"
    jar.write_bytes(b"jar")
    pin = {"version": "v", "url": "http://x", "sha256": hashlib.sha256(b"jar").hexdigest()}
    (tmp_path / "runs.json").write_text(json.dumps({"jar": pin, "runs": [row]}), encoding="utf-8")

    def run(cmd, **kw):
        if raises:
            raise raises
        return subprocess.CompletedProcess(cmd, code, out, "")

    monkeypatch.setattr(tlc.shutil, "which", lambda name: java)
    monkeypatch.setattr(tlc.subprocess, "run", run)
    return tlc.main(["--models", str(tmp_path), "--jar", str(jar), *argv])


# expected from: section 5 of forge/specs/20261226-writers-protocol-spec-model.md, the rows of its section 6
@pytest.mark.parametrize("row,code,out,exit_,has", [
    (CONTROL, 12, broken("Other"), 1, "TLC names Other, expected Inv"),
    (MAIN, 0, cov("Go", 9) + cov("Stop", 0), 1, "never fired: Stop"),
    (MAIN, 0, cov("Go", 9), 1, "never fired: Stop"),
    (CONTROL, 0, "", 1, "exit 0, expected 12"),
    (MAIN, 12, broken("Inv") + "State 2: <Go>\nThe coverage statistics at\n" + cov("Go", 9) * 40, 1, "State 2:"),
    (MAIN, 0, cov("Go", 9) + cov("Stop", 4), 0, "ok"),
    (CONTROL, 12, broken("Inv"), 0, "ok"),
])
def test_run_verdict(tmp_path, monkeypatch, capsys, row, code, out, exit_, has):
    assert tla(tmp_path, monkeypatch, row, code, out) == exit_
    text = capsys.readouterr().out
    assert has in text and "The coverage statistics" not in text


# expected from: the brief's edge "no java, a failed download or a wrong hash -> exit 2 and one plain line"
@pytest.mark.parametrize("fault,has", [
    ("hash", "sha256"), ("download", "no jar"), ("file", "no jar"), ("java", "no java"), ("row", "runs.json"),
    ("name", "no run nope"), ("cap", "TimeoutExpired"),
])
def test_cannot_judge(tmp_path, monkeypatch, capsys, fault, has):
    row = {k: v for k, v in CONTROL.items() if fault != "row" or k != "invariant"}
    other = tmp_path / "other"
    other.write_bytes(b"other")
    argv = {"hash": ["--jar", str(other)], "file": ["--jar", str(tmp_path / "none")], "name": ["--run", "nope"]}.get(fault, [])
    if fault == "download":
        def refuse(*a, **kw):
            raise urllib.error.URLError("refused")
        argv = ["--jar", ""]
        monkeypatch.delenv("FORGE_TLA_JAR", raising=False)
        monkeypatch.setattr(tlc.urllib.request, "urlopen", refuse)
    raises = subprocess.TimeoutExpired("java", 1) if fault == "cap" else None
    assert tla(tmp_path, monkeypatch, row, argv=argv, java=None if fault == "java" else "java", raises=raises) == 2
    lines = capsys.readouterr().out.splitlines()
    assert len(lines) == 1 and lines[0].startswith("tlc: cannot judge:") and has in lines[0]


def read(name):
    with open(os.path.join(tlc.MODELS, name), encoding="utf-8") as fh:
        return fh.read()


# expected from: S2 of forge/specs/20261226-writers-protocol-seams.md (names of runs, files, invariants, actions)
def test_run_list_joins_its_files():
    runs = tlc.load(tlc.MODELS)["runs"]
    assert sorted(r["config"] for r in runs) == sorted(f for f in os.listdir(tlc.MODELS) if f.endswith(".cfg"))
    listed = {r["run"]: read(r["config"]).split("INVARIANTS")[1].split() for r in runs}
    for r in runs:
        module = read(r["module"][2:] + ".tla")
        assert r["config"] == r["run"] + ".cfg"
        if r["kind"] == "control":
            assert listed[r["run"]] == [r["invariant"]]
            assert all(r["invariant"] in listed[m["run"]] for m in runs if m["kind"] == "main" and m["module"] == r["module"])
        for name in listed[r["run"]] + r.get("fires", []):
            assert re.search(r"^%s\b.*==" % name, module, re.M), name
        if r["run"] in ("journal-main", "worklist-main"):
            actions = re.findall(r"(\w+)\(", module.split("\nNext ==")[1].split("\nSpec ==")[0])
            actions += re.findall(r"\\/ (Tick)\b", module)
            assert sorted(r["fires"]) == sorted(set(actions) - {"ReadUnlocked"})
