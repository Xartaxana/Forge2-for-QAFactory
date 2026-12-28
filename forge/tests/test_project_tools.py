# card: L-705ZSB
"""What the tools do with the project data file. expected from: forge-standalone-n3 draft 3.1, 3.2, 4 (rows S1-S4)."""
import json

import pytest

import test_refs as tr  # first: the two test files put forge/tools on the path
import test_rule_cuts as cuts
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
def test_refs_states(tmp_path, capsys, data, files, code, says):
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
