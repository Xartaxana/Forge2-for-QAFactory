# card: L-705ZSB
"""What the tools do with the project data file. expected from: forge-standalone-n3 draft 3.1, 3.2, 4 (S1-S4), 5, 6 (M1, B1, V1)."""
import json

import pytest

import test_refs as tr  # first: the two test files put forge/tools on the path
import test_rule_cuts as cuts
import test_band as tb
import test_other_vendor as tov
import mutate_once
import refs
import rule_cuts
from helpers import CODE, data_file

CARD, CITES = {"forge/specs/s.md": "### B7 seven\n"}, "B99 plan 3.1\n"
OWN = {"forge/owner-words.yaml": tr.WORDS % ("words", "see README" + ".md:12")}
SHIPPED = {"forge/forge-words.yaml": OWN["forge/owner-words.yaml"].replace("W-1", "W-2")}
LIST = {"forge/worklist.yaml": "x\n", "forge/tools/worklist.py": tr.STUB + "print('L-7')\n", "rules/r.md": "L-9\n"}
WORD = {"forge/owner-words.yaml": tr.WORDS % ("words", "x"), "rules/r.md": CITES}


# `says`: every entry is in the output, one after `!` is not; `data`: keys of the data file, outside the home by default
@pytest.mark.parametrize("data, files, code, says", [
    ({}, {}, 0, ["no cards yet: not judged", "!refs: green"]),
    ({}, WORD, 0, ["card ids not judged", "plan keys not judged"]),
    ({}, {**WORD, "rules/r.md": tr.LR + "\n"}, 1, ["line reference"]),
    ({}, LIST, 1, ["L-9: not in the list"]),
    ({}, CARD, 0, ["refs: green"]),  # the shipped a.py names B1, another project's card
    ({}, {**CARD, "rules/r.md": "B99\n"}, 1, ["card id B99 has no heading"]),
    ({"plan_page": "scales/plan.md"}, {**CARD, "scales/plan.md": "### 3. x\n", "forge/refs.json": json.dumps({**tr.CFG, "scan": [{"glob": "forge/*.md"}]}),
                                       "forge/x.md": "B99 L-9 plan 9.9\n"}, 0, ["forge/x.md: keys not judged", "refs: green"]),
    ({"plan_page": "scales/plan.md"}, {**CARD, "rules/r.md": "plan 3.1\n"}, 2, ["plan page scales/plan.md unreadable"]),
    ({"forge_home": True}, {}, 2, ["no card heading"]),
    ({}, {**CARD, "scales/tools/x.py": "x\n"}, 1, ["scales/tools/x.py: no"]),
    ({}, {**CARD, "notes/x.py": "x\n"}, 0, ["refs: green"]),
    ({"code": CODE + [{"path": "forge/project", "uses": ["refs"]}]}, {**CARD, "forge/project/x.py": "x\n"}, 1, ["x.py: no"]),
    ({"code": [{"path": "scales/weigh.py", "uses": ["refs"]}]}, {**CARD, "scales/weigh.py": "x\n"}, 1, ["weigh.py: no"]),
    ({"code": []}, {**CARD, "scales/tools/x.py": "x\n"}, 0, ["card lines not judged: no code row with the word refs"]),
    ({"forge_home": True}, {**CARD, **OWN, **SHIPPED}, 1, ["owner-words.yaml: W-1: words:", "forge-words.yaml: W-2:"]),
    ({}, {**CARD, **OWN, **SHIPPED}, 1, ["owner-words.yaml: W-1: words:", "!W-2"]),
    ({}, {**CARD, "forge/forge-words.yaml": "{", **OWN}, 2, ["forge/forge-words.yaml"]),
])
def test_refs_states(tmp_path, monkeypatch, capsys, data, files, code, says):
    monkeypatch.delenv("FORGE_BASE", raising=False)  # the CI road sets it for every job
    tr.build(str(tmp_path), {"forge/refs.json": json.dumps(tr.CFG), "forge/tools/a.py": "# card: B1\n",
                             **data_file(**{"forge_home": False, **data}), **files}, {})
    assert refs.main(["--root", str(tmp_path), "check"]) == code
    assert cuts.holds(out := capsys.readouterr().out, says), out


@pytest.mark.parametrize("data, changed, code, says", [
    ({}, "scales/tools/x.py", 0, ["1 covered"]),
    ({}, "notes/x.py", 1, ["not read: notes/x.py"]),
    ({"code": []}, "scales/tools/x.py", 1, ["rule-to-code not judged: no code row with the word rule-code", "not read"]),
    ({rule_cuts.REL: "{not json"}, "notes/x.py", 2, ["not valid JSON"]),
])
def test_rule_to_code(tmp_path, capsys, data, changed, code, says):
    root, git = str(tmp_path), lambda *a: cuts.subprocess.run(
        ["git", "-C", str(tmp_path), "-c", "user.name=t", "-c", "user.email=t@t", *a], check=True, capture_output=True)
    cuts.put(root, {"CLAUDE.md": cuts.B1, rule_cuts.REL: data.pop(rule_cuts.REL, cuts.CFG_TEXT), **data_file(**data)})
    git("init", "-q"), git("add", "-A")
    git("commit", "-qm", "base")
    cuts.put(root, {"CLAUDE.md": "", changed: "x\n"}), git("add", "-A")
    git("commit", "-qm", 'rule-to-code: "Lantern quokka rules" -- ' + changed)
    assert rule_cuts.main(["--root", root, "--base", "HEAD~1"]) == code
    assert cuts.holds(out := capsys.readouterr().out, says), out


@pytest.mark.parametrize("keys, says", [
    ({"price_module": None}, "no price module: not judged"),
    ({"rates": None}, "no price table: not judged"),
    ({"rates": 1}, "key rates:"),
    ({}, "scales/price.py cannot be loaded (SystemExit)"),
])
def test_b1_no_price_keeps_the_tokens(tmp_path, keys, says):
    data = data_file(**{"price_module": "scales/price.py", "rates": "scales/rates.yaml", **keys})
    cuts.put(str(tmp_path), {**data, "scales/price.py": "raise SystemExit(3)\n", "projects/p/s.jsonl": tb.msg("1", input_tokens=7) + "\n"})
    out = tb.band.report("s", str(tmp_path), str(tmp_path), tb.band.prices(str(tmp_path)))
    assert says in out["no_rates"] and out["main"]["in"] == 7


vendor, template = tov.world, tov.template


@pytest.mark.parametrize("path, says", [(None, "other_vendor_adapter is null"), ("scales/gone.py", "scales/gone.py is not there")])
def test_v1_no_adapter_writes_nothing(vendor, capsys, path, says):
    cuts.put(str(vendor.own), data_file(other_vendor_adapter=path))
    assert vendor.run(out=vendor.out) == 2
    assert says in capsys.readouterr().err
    assert not (vendor.scratch.exists() or vendor.out.exists() or vendor.verdicts())


def test_m1_no_go_row_and_a_row_of_one_file(tmp_path, monkeypatch, capsys):
    data = data_file(code=[{"path": "g.py", "uses": ["mutate-python"]}])
    cuts.put(str(tmp_path), {**data, "g.py": "A = 1\n", "g.go": "1\n", "test_g.py": "import g\ndef test_a():\n    assert g.A == 1\n"})
    for args in (["init", "-q"], ["add", "-A"], ["-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "c"]):
        cuts.subprocess.run(["git", "-C", str(tmp_path), *args], check=True)
    for target, code, says in (("g.go", 2, "no Go root: no code row"), ("g.py", 0, "outcome: killed")):
        monkeypatch.setattr("sys.argv", ["m", "--root", str(tmp_path), "--target", target, "--old", "1", "--new", "2",
                                         "--test", "test_g.py::test_a"])
        assert mutate_once.main() == code and says in capsys.readouterr().out
