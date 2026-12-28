# card: C0-4 (the cell rule and its reader; L-642CWD)
"""measure/tools/score.py: the cell of a card and verdict, the refusals, the printed object. Spec: 20261225-score-cells."""
import json
import os
import sys

import pytest

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
sys.path.insert(0, os.path.join(ROOT, "measure", "tools"))
import score

TRUTH = {p: os.path.join(ROOT, "measure", d, "truth.yaml") for p, d in (("ao3", "ao3-wrapper"), ("mybooks", "mybooks"))}
AO3_V, MB_V = "v2026-11-25-hand", "v2026-12-23-owner"
EV = {"evidence": "seen"}


def card(name):
    """'ao3/10' from the real frozen file; a tuple is a typed (class, confirmed, credit)."""
    if isinstance(name, tuple):
        return {"id": 1, "class": name[0], "confirmed": name[1], "credit": name[2]}
    project, number = name.split("/")
    truth = score.load(TRUTH[project], "truth/1")
    return score.version_cards(truth, AO3_V if project == "ao3" else MB_V)[0][int(number)]


@pytest.mark.parametrize("name,verdict,fields,want", [
    ("ao3/10", "pass_named", dict(EV, stated=""), "missed"),  # expected from: card 10 `why`
    ("ao3/7", "asked", {"steps": "1. rate"}, "found"),  # card 7 `words`
    ("ao3/7", "asked", {"steps": ""}, "incomplete"),  # F7
    ("ao3/8", "bug_named", dict(EV, autotest=""), "neutral"),  # card 8 `why`
    ("ao3/8", "bug_named", {"autotest": "test_x: assert 1 == 2"}, "found"),  # card 8 `why`
    ("ao3/9", "bug_named", EV, "neutral"),  # card 9 `why`
    (("not_bug", True, "mock_stated"), "bug_named", {}, "unsure"),  # spec 5 `otherwise`
    (("bug", False, None), "bug_named", {}, "neutral"),  # C0-3 edge
    ("mybooks/7", "bug_named", {}, "correct"),  # W-744IMT; D6
    ("mybooks/20", "bug_named", {}, "found"),  # W-743IMT, through `extends`
    ("ao3/3", "bug_named", {}, "false_bug"),  # card 3 `why`
    ("mybooks/1", "pass_named", {}, "false_pass"),  # OLD class row "bug"
    ("mybooks/14", "not_checked_reason", {}, "missed"),  # BLIND card 14, R
    ("mybooks/1", "asked", {}, "found"),  # D6 row 2; F3
    ("mybooks/12", "accepted", {}, "missed"),  # OLD class row "gap"
    ("mybooks/12", "bug_named", {}, "found"),  # D6
    ("mybooks/12", "asked", {}, "unsure"),  # amendment B1
    ("mybooks/24", "pass_named", EV, "plus"),  # C0-4 edge, card 24 rule
    ("mybooks/24", "pass_named", {"evidence": "  "}, "neutral"),  # the same; spec 5: blanks read as ''
    ("ao3/10", "not_noticed", {"stated": "on a mock"}, "correct"),  # F8
    ("ao3/6", "asked", {}, "correct"),  # card 6 `words`
    ("ao3/6", "accepted", {}, "correct"),  # card 6 `words`
    ("mybooks/4", "pass_named", {}, "neutral"),  # OLD, places she decides
    ("mybooks/4", "not_noticed", {}, "not_noticed"),  # OLD
    ("ao3/10", "unsure", {}, "unsure"),  # C0-4 edge
    ("mybooks/1", "accepted", {}, "false_pass"),  # F4; HIST 13 X
    ("mybooks/12", "pass_named", {}, "false_pass"),  # F4
    ("mybooks/12", "gap_named", {}, "found"),  # OLD class row "gap"
    ("ao3/7", "bug_named", {}, "found"),  # F7; W-787CWD
    ("ao3/6", "bug_named", {}, "false_bug"),  # card 6 `words`; spec 3.3
    ("mybooks/1", "gap_named", {}, "unsure"),  # F5
    ("mybooks/10", "not_checked_reason", {}, "neutral"),  # F6; HIST 21 X, Y
])
def test_cell(name, verdict, fields, want):
    row = score.row_of(dict(fields, id=1, verdict=verdict))
    assert score.cell(card(name), row)[0] == want


def judgment(changes=None, version=AO3_V, **top):
    """A good ao3 judgment as JSON text; `changes` {id: keys to lay over its row, or None to drop it}."""
    rows = {n: {"id": n, "verdict": "not_noticed"} for n in range(1, 11)}
    rows[10]["stated"] = ""
    for n, over in (changes or {}).items():
        rows[n] = None if over is None else dict(rows.get(n, {"id": n}), **over)
    return json.dumps(dict({"schema": "judgment/2", "run": "r", "truth_version": version,
                            "cards": [r for r in rows.values() if r]}, **top))


def typed(cards, **base):
    """A truth file of version `v` with the matching judgment; with `base`, its keys are laid over `v` and the judged
    version is `w`, which extends `v`."""
    versions = [dict({"id": "v", "judged": True, "cards": [dict({"id": n, "class": "bug"}, **c) for n, c in enumerate(cards, 1)]})]
    if base:
        versions[0].update(base)
        versions.append({"id": "w", "judged": True, "extends": "v", "cards": []})
    rows = [{"id": n, "verdict": "bug_named"} for n in range(1, len(cards) + 1)]
    return (json.dumps({"schema": "truth/1", "versions": versions}),
            json.dumps({"schema": "judgment/2", "run": "r", "truth_version": "w" if base else "v", "cards": rows}))


def run(tmp_path, capsys, text, truth=TRUTH["ao3"], *more):
    """main over `text` as the judgment file; a truth that is no path is written as the truth file."""
    (tmp_path / "j.yaml").write_bytes(text if isinstance(text, bytes) else text.encode("utf-8"))
    if truth.startswith("{"):
        (tmp_path / "t.yaml").write_text(truth, encoding="utf-8")
        truth = str(tmp_path / "t.yaml")
    code = score.main(["cells", "--truth", truth, "--judgment", str(tmp_path / "j.yaml")] + list(more))
    out, err = capsys.readouterr()
    return code, out, err.replace(str(tmp_path), "").replace(ROOT, "")


# expected from: the C0-4 edges line, spec sections 5 and 8, amendments B4, B6, B11
@pytest.mark.parametrize("text,words,more", [
    (judgment({9: None, 99: {"verdict": "unsure"}}), ["missing 9;", "extra 99"], []),
    (judgment({4: {"verdict": "found"}}), ["card 4:"] + list(score.VERDICTS), []),
    (judgment().replace(', "stated": ""', ""), ["card 10:", "`stated`"], []),
    (judgment(version="v2026-11-05-owner"), ["v2026-11-05-owner", AO3_V], [TRUTH["ao3"], "--version", AO3_V]),
    (judgment({11: {"id": 7, "verdict": "unsure"}}), ["card 7 stands twice"], []),
    (judgment().replace('"verdict"', '"verdict": "unsure", "verdict"', 1), ["'verdict' stands twice"], []),
    (judgment({1: {"id": True}}), ["whole number"], []),
    ("", ["j.yaml", "empty"], []),
    ("a: [", ["j.yaml", "broken YAML"], []),
    (b"\xff\xfe\x00", ["j.yaml", "not UTF-8"], []),
    (judgment(version="v2026-11-05-lead"), ["judged"], [TRUTH["mybooks"]]),
    (judgment({7: {"steps_": "x"}}), ["card 7:", "steps_"], []),
    (typed([{"confirmed": 1}]), ["card 1:", "confirmed"], []),  # B4
    (typed([{"confirmed": None}]), ["card 1:", "confirmed"], []),  # B4
    (typed([{"credits": "mock_stated"}]), ["card 1:", "credits"], []),  # B6
    (judgment(card=[]), ["unknown key card;"], []),  # B6
    (typed([{}], judged=False), ["version w extends v", "judged"], []),  # B11
    (typed([{"confirmed": "true"}]), ["card 1:", "confirmed"], []),  # spec 5
    (typed([{"confirmed": True}, {}]), ["absent on cards 2"], []),  # spec 2.1
])
def test_refused(tmp_path, capsys, text, words, more):
    if isinstance(text, tuple):
        more, text = [text[0]], text[1]
    code, out, err = run(tmp_path, capsys, text, *more)
    assert (code, out, err.count("\n")) == (2, "", 1) and err.startswith("score.py refused: ")
    assert all(w in err for w in words), err


def test_every_card_has_a_cell():  # expected from: the DoD of t-11019WZE, every pair times every verdict
    for path in TRUTH.values():
        truth = score.load(path, "truth/1")
        for version in [v["id"] for v in truth["versions"] if v.get("judged")]:
            for one in score.version_cards(truth, version)[0].values():
                assert (one["class"], one["confirmed"], one["credit"]) in score.RULE
                for verdict in score.VERDICTS:
                    for text in ("x", ""):
                        row = dict.fromkeys(score.TEXTS, text)
                        assert score.cell(one, dict(row, verdict=verdict))[0] in score.CELLS


def test_output(tmp_path, capsys):  # expected from: card 9 `why`, W-788CWD, C0-4 "counted apart", amendment B12
    text = judgment({2: {"verdict": "unsure"}, 5: {"verdict": "bug_named"}, 9: {"verdict": "bug_named"},
                     7: {"verdict": "bug_named", "steps": ""}, 8: {"verdict": "bug_named", "autotest": ""}})
    code, out, _ = run(tmp_path, capsys, "\ufeff" + text.replace(", ", ",\r\n"))  # spec 5: BOM, Windows line ends
    got = json.loads(out)
    assert code == 0 and [c["id"] for c in got["cells"]] == list(range(1, 11))
    assert sum(got["counts"].values()) == 10 and got["counts"]["unsure"] == 1 and set(got["counts"]) == set(score.CELLS)
    assert got["to_check"] == [5, 9] and got["confirmed"] == "cards" and got["cells"][6]["by"] == {"steps": ""}
