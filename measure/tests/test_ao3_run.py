# card: L-745CWD
"""outcomes.py, the judge's blind copies of the ao3-wrapper pass.
expected from: spec 20261229-second-project-run 4.4, its two `test:` lines and its edges."""
import importlib.util
import json
import pathlib
import subprocess

import pytest

SCRIPT = pathlib.Path(__file__).resolve().parents[1] / "ao3-wrapper" / "outcomes.py"
spec = importlib.util.spec_from_file_location("ao3_outcomes", SCRIPT)
outcomes = importlib.util.module_from_spec(spec)
spec.loader.exec_module(outcomes)


def made_run(tmp_path, files):
    """A made repository of one run (one commit, then `files` untracked), its arm dir and a results folder."""
    arm, res = tmp_path / "arm", tmp_path / "res"
    work = arm / "ao3-wrapper"
    work.mkdir(parents=True)
    res.mkdir()
    git = lambda *a: subprocess.run(["git", "-C", str(work), "-c", "user.name=t", "-c", "user.email=t@t", *a],
                                    capture_output=True, text=True, check=True).stdout.strip()
    git("init", "-q")
    git("commit", "-q", "--allow-empty", "-m", "c")
    for name, text in files.items():
        (work / name).parent.mkdir(parents=True, exist_ok=True)
        (work / name).write_text(text, encoding="utf-8")
    (arm / "prepare.json").write_text(json.dumps({"run": "ao3-story-1", "work": str(work), "clones": {"ao3-wrapper": {"head": git("rev-parse", "HEAD")}}}))
    (res / "questions.md").write_text("| ao3-story-1 | s | 1 | Is it a bug? | operator | no-decision-yet.md | - | - |\n"
                                      "| ao3-story-1 | s | factory 1 | a stop | operator | factory-go-on.md | - | - |\n", encoding="utf-8")
    return arm, res


def copies(tmp_path, arm, res, judge=None):
    return outcomes.main(["--res", str(res), str(judge or tmp_path / "judge"), "a=%s" % arm])


def test_an_outcome_holds_no_word_of_its_arm(tmp_path):
    arm, res = made_run(tmp_path, {
        "out/report.md": "by qa-story in ao3-story-1, after ao3-onboard-depth-1: .light-factory/free/r-0a1b2c3d/shot one.txt and .light-factory/free/e.txt, not .light-factory/../../prepare.json; .light-factory/free/stages.jsonl, .light-factory/free/record.yaml, .light-factory/knowledge.yaml\n",
        ".light-factory/free/stages.jsonl": '{"flow": "story"}', ".light-factory/free/record.yaml": "story-record/1", ".light-factory/knowledge.yaml": "events: []", "out/run.diff": "by qa-story\n",
        ".light-factory/free/e.txt": "seen by the factory\n",
        "out/отчёт о баге.md": "ok\n",
        "app/src/test/T.kt": "class T {\n    @Test\n    fun rates() {}\n}\n"})
    assert copies(tmp_path, arm, res) == 0
    out = tmp_path / "judge" / "outcome-a"
    report = (out / "out" / "report.md").read_text(encoding="utf-8")
    assert not [w for w in ("qa-story", "ao3-story-1", "depth-1", "light-factory/free/e.txt", "record.yaml", "knowledge.yaml") if w in report]
    assert "evidence-more/1-e.txt" in report and (out / "evidence-more" / "1-e.txt").read_text() == "seen by the tool\n"
    assert [p.name for p in (out / "evidence-more").iterdir()] == ["1-e.txt"]  # `..` took nothing from outside the folder
    assert (out / "out" / "отчёт о баге.md").is_file() and (out / "tests.txt").read_text() == "app/src/test/T.kt:3 rates\n"
    assert (out / "out" / "run.diff").read_text() == "by command\n"  # masked whatever its ending
    asked = (out / "questions-asked.md").read_text(encoding="utf-8")
    assert "Is it a bug?" in asked and "answered by: operator" in asked and "There is no decision" in asked and "a stop" not in asked


def test_an_unmasked_word_is_named(tmp_path, capsys):
    arm, res = made_run(tmp_path, {"out/factory_log.bin": "x", "app/src/test/V.kt": "@Test\nfun `factory rates`() {}\nval factory = V.Factory(r)\nP(s, factory)\n"})
    assert copies(tmp_path, arm, res) == 1
    shown = capsys.readouterr().out
    assert "outcome-a/out/factory_log.bin" in shown and "outcome-a/app/src/test/V.kt" in shown  # code keeps its own name and is named
    assert "P(s, factory)" in (tmp_path / "judge/outcome-a/app/src/test/V.kt").read_text()
    assert "`factory rates`" in (tmp_path / "judge/outcome-a/tests.txt").read_text()  # the name the code has


@pytest.mark.parametrize("where, why", [("inside", "inside the repository"), ("full", "not an empty folder"), ("clash", "become one name"),
                                        ("who", "not owner or operator")])
def test_a_pass_that_cannot_be_copied_is_refused(tmp_path, capsys, where, why):
    arm, res = made_run(tmp_path, {"out/arm.md": "a", "out/free+factory.md": "b"} if where == "clash" else {"out/r.md": "a"})
    judge = SCRIPT.parent / "judge-never-made" if where == "inside" else tmp_path / "judge"
    if where == "full":
        judge.mkdir()
        (judge / "old.txt").write_text("x")
    if where == "who":
        (res / "questions.md").write_text("| ao3-story-1 | s | 1 | q | ? | no-decision-yet.md | - | - |\n")
    assert copies(tmp_path, arm, res, judge) == 2
    assert why in capsys.readouterr().out and not (judge / "outcome-a" / "tests.txt").exists()
