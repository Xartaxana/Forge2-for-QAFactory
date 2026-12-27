# card: L-677NVY
"""The TLC runner's verdict, its refusals and its run list. No java starts: the outputs have the forms TLC 2.19 printed."""
import hashlib
import importlib.util
import json
import os
import re
import subprocess

import pytest

SPEC = importlib.util.spec_from_file_location("tlc", os.path.join(os.path.dirname(os.path.dirname(__file__)), "tools", "tlc.py"))
tlc = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(tlc)

MAIN = {"run": "m", "module": "M", "config": "m.cfg", "kind": "main", "expect": 0, "says": "s", "fires": ["Go", "Stop"]}
CONTROL = {"run": "c", "module": "M", "config": "c.cfg", "kind": "control", "expect": 12, "says": "s", "invariant": "Inv"}
DONE = "9 states generated, 3 distinct states found, 0 states left on queue.\n"


def cov(name, at):
    return "<%s line 4, col 1 to line 4, col 8 of module M>: %s\n" % (name, at)


def broken(name):
    return "Error: Invariant %s is violated.\n" % name


BOTH = cov("Go", "3:9") + cov("Stop", "3:4")


# expected from: section 5 of forge/specs/20261226-writers-protocol-spec-model.md, the rows of its section 6
@pytest.mark.parametrize("row,code,out,holds", [
    (CONTROL, 12, broken("Other"), "TLC names Other, expected Inv"),
    (MAIN, 0, cov("Go", "3:9") + cov("Stop", "0:0") + DONE, "never fired: Stop"),
    (MAIN, 0, cov("Go", "3:9") + DONE, "never fired: Stop"),
    (CONTROL, 0, "", "exit 0, expected 12"),
    (MAIN, 0, BOTH + DONE.replace("0 states left", "7 states left"), "not searched to the end: 7 states left on queue"),
    (MAIN, 0, BOTH, "not searched to the end: an unknown number of states left on queue"),
    (MAIN, 0, cov("Go", "3:9") + cov("Stop", "0:4") + DONE, None),
    (CONTROL, 12, broken("Inv"), None),
])
def test_run_verdict(row, code, out, holds):
    bad = tlc.problems(row, code, out)
    assert holds in bad if holds else bad == []


def tla(tmp_path, monkeypatch, row, code=0, out="", argv=(), java="java"):
    """One row of a runs.json with the pin of a fake jar, judged by tlc.main."""
    jar = tmp_path / "jar"
    jar.write_bytes(b"jar")
    pin = {"version": "v", "url": "http://x", "sha256": hashlib.sha256(b"jar").hexdigest()}
    (tmp_path / "runs.json").write_text(json.dumps({"jar": pin, "runs": [row]}), encoding="utf-8")
    monkeypatch.setattr(tlc.shutil, "which", lambda name: java)
    monkeypatch.setattr(tlc.subprocess, "run", lambda cmd, **kw: subprocess.CompletedProcess(cmd, code, out, ""))
    return tlc.main(["--models", str(tmp_path), "--jar", str(jar), *argv])


# expected from: section 5, `evidence`
def test_red_run_shows_the_counterexample(tmp_path, monkeypatch, capsys):
    out = broken("Inv") + "State 2: <Go>\nThe coverage statistics at\n" + cov("Go", "3:9") * 40
    assert tla(tmp_path, monkeypatch, MAIN, 12, out) == 1
    text = capsys.readouterr().out
    assert "RED" in text and "State 2:" in text and "The coverage statistics" not in text


# expected from: the brief's edge "no java, a failed download or a wrong hash -> exit 2 and one plain line"
def test_a_doubt_is_exit_2_and_one_line(tmp_path, monkeypatch, capsys):
    other = tmp_path / "other"
    other.write_bytes(b"other")
    no_invariant = {k: v for k, v in CONTROL.items() if k != "invariant"}
    for row, kw, has in ((CONTROL, {"argv": ["--jar", str(other)]}, "sha256"), (CONTROL, {"java": None}, "no java"),
                         (no_invariant, {}, "runs.json")):
        assert tla(tmp_path, monkeypatch, row, **kw) == 2
        lines = capsys.readouterr().out.splitlines()
        assert len(lines) == 1 and lines[0].startswith("tlc: cannot judge:") and has in lines[0]


def read(name):
    with open(os.path.join(tlc.MODELS, name), encoding="utf-8") as fh:
        return fh.read()


ALL = {"MCJournal": ["UniqueIds", "GuardAtWrite", "ReadIsWriteOrder", "LineKept"],
       "MCWorklist": ["HoldRule", "NoReturnedHold", "EntryKept", "RecordKept"]}


# expected from: S2 of forge/specs/20261226-writers-protocol-seams.md (names of runs, files, invariants, actions)
def test_run_list_joins_its_files():
    runs = tlc.load(tlc.MODELS)["runs"]
    assert sorted(r["config"] for r in runs) == sorted(f for f in os.listdir(tlc.MODELS) if f.endswith(".cfg"))
    listed = {r["run"]: read(r["config"]).split("INVARIANTS")[1].split() for r in runs}
    for r in runs:
        module = read(r["module"][2:] + ".tla")
        assert r["config"] == r["run"] + ".cfg"
        for name in listed[r["run"]] + r.get("fires", []):
            assert re.search(r"^%s\b.*==" % name, module, re.M), name
        if r["kind"] == "control":
            assert listed[r["run"]] == [r["invariant"]]
        else:
            assert listed[r["run"]] == ALL[r["module"]]
            actions = re.findall(r"(\w+)\(", module.split("\nNext ==")[1].split("\nSpec ==")[0])
            actions += re.findall(r"\\/ (Tick)\b", module)
            off = "ReadUnlocked" if r["run"].endswith("-main") else "ReadUnlocked|Merge.*"  # the other two merge nothing
            assert sorted(r["fires"]) == sorted(a for a in set(actions) if not re.fullmatch(off, a))
