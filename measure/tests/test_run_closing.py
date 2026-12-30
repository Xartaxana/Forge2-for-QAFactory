# card: L-698CWD
"""The closing check of a measuring run (measure/tools/run_closing.py). Expected values: sections 4 to 7 and 10 of
forge/specs/20261230-run-closing-check-draft.md."""
import json
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "measure" / "tools"))
import run_closing

HEADER = "| run | stage | n | question, verbatim | how sorted | file sent | asked at | answered at |"
FORM = 'not of the form; it is: %s; n is "factory 1, 2" or "dead_end"; no other text outside the table' % HEADER
COUNT = "s1: 3 stops, 5 questions, 4 answered; without an answer: 5; carried, nobody asked: 3"
START = {"kind": "start", "flow": "story"}
RESUMED = {"kind": "resumed", "choice": "answered"}
LOG = [START, {"kind": "waiting", "open": [1, 2]}, RESUMED, {"kind": "carried", "n": 3},
       {"kind": "dead_end", "stage": "story_check"}, {"kind": "resumed", "choice": "go_on"}, {"kind": "waiting", "open": [4, 5]},
       {"kind": "carried", "n": 5}, {"kind": "resumed", "choice": "without"}, {"kind": "done"}]


def row(n, sent, run="s1", stage="story_check"):
    return "| %s | %s | %s | q | sorted | %s | t | t |\n" % (run, stage, n, sent)


def put(path, text):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")


def jsonl(path, rows):
    put(path, "".join((r if isinstance(r, str) else json.dumps(r)) + "\n" for r in rows))


def whole(top):
    """A hand-over with nothing lost: (results, judge, argv)."""
    res, judge = top / "res", top / "judge"
    jsonl(top / "work" / ".light-factory" / "free" / "r-1" / "stages.jsonl", LOG)
    put(res / "questions.md", "# q\n\n" + HEADER + "\n|---|---|---|---|---|---|---|---|\n" + row("factory 1, 2", "`answers/s-1.md`")
        + row("dead_end (nothing for the judge)", "answers/s-2.md") + row("factory 4", "answers/s-3.md")
        + row("factory 5", "none -- closed by the person"))
    for k in (1, 2, 3):
        put(res / "answers" / ("s-%d.md" % k), "yes\n")
    put(res / "README.md", "- `%s`\nK18: 0 plans read\nK19: 0 records read\n" % COUNT)
    put(judge / "outcome-c" / "questions-answers.md", "## 1. a\nwho answered: x\n\nyes\n\n## 2. b\nwho answered: x\nno\n")
    return res, judge, [str(res), "--judge", str(judge), "--run", "c=s1=%s" % (top / "work")]


def run(capsys, argv):
    code = run_closing.main(argv)
    return code, capsys.readouterr()


def reds(capsys, argv):
    code, got = run(capsys, argv)
    assert code == 1
    return [line[5:] for line in got.out.splitlines()[:-1] if line.startswith("red: ")]


def edit(path, old, new):
    put(path, path.read_text(encoding="utf-8").replace(old, new))


def test_every_loss_is_named(tmp_path, capsys):
    res, judge, argv = whole(tmp_path / "one")
    jsonl(tmp_path / "one" / "work" / ".light-factory" / "free" / "r-1" / "stages.jsonl", LOG + [{"kind": "waiting", "open": [6]}])
    edit(res / "questions.md", "| factory 4 |", "| factory 9 |")
    edit(res / "questions.md", "none -- closed by the person", "answers/s-4.md")
    put(res / "answers" / "s-4.md", "yes\n")
    put(judge / "outcome-c" / "questions-answers.md", "no group\n")
    (judge / "deep" / "empty").mkdir(parents=True)
    assert reds(capsys, argv) == [
        "s1: asked, with no row in questions.md: 4, 6", "s1: has a row in questions.md, never asked: 9",
        "s1: closed without an answer, and its row names a reply: 5", "s1: outcome-c holds 0 groups of questions, questions.md has 3 rows for the judge",
        "README.md does not hold this line: s1: 4 stops, 6 questions, 4 answered; without an answer: 5, 6; carried, nobody asked: 3",
        "empty folder: %s" % (judge / "deep" / "empty")]

    res, judge, argv = whole(tmp_path / "two")
    jsonl(tmp_path / "two" / "work" / ".light-factory" / "free" / "r-1" / "stages.jsonl",
          LOG + [{"kind": "waiting", "open": [7]}, {"kind": "resumed", "choice": "handed"}, '{"kind":"wai', {"kind": "asked"}])
    jsonl(tmp_path / "request.jsonl", [{"kind": "start"}, {"kind": "waiting", "open": [1]}, RESUMED, {"kind": "gate"}])
    put(res / "questions.md", (res / "questions.md").read_text(encoding="utf-8") + row("factory 7 (nothing for the judge)", "answers/s-4.md")
        + row("factory 1 and 2", "answers/s-1.md") + row("factory 1", "answers/s-1.md", run="s9"))
    put(res / "answers" / "s-4.md", "yes\n")
    (res / "answers" / "s-3.md").unlink()
    put(res / "README.md", "")
    assert reds(capsys, argv + ["--run", "b=r1=%s" % (tmp_path / "request.jsonl"), "--judged"]) == [
        "s1: stages.jsonl, broken line(s): 13", "s1: questions.md, line 7: no reply file, or an empty one: answers/s-3.md",
        "s1: closed without an answer, and its row names a reply: 7",
        "README.md does not hold this line: s1: 4 stops, 6 questions, 4 answered; without an answer: 5, 7; carried, nobody asked: 3",
        "s1: 1 row(s) of a kind this tool does not know: asked", 's1: README.md has no line "K25: s1;"',
        "r1: asked, with no row in questions.md: 1", "r1: outcome-b holds no questions-answers.md, questions.md has 0 rows for the judge",
        "README.md does not hold this line: r1: 1 stops, 1 questions, 1 answered; without an answer: none; carried, nobody asked: none",
        "questions.md, line 10: " + FORM, "s9: has rows in questions.md and no --run names it",
        'README.md has no line "K18:"', 'README.md has no line "K19:"']


def test_a_lost_reply_or_outcome_is_named(tmp_path, capsys):
    res, judge, argv = whole(tmp_path)
    jsonl(tmp_path / "work" / ".light-factory" / "free" / "r-1" / "stages.jsonl", LOG[:-1])  # cut after `without`: 4 is not answered
    edit(res / "questions.md", "| factory 1, 2 |", "| factory 1 to 2 |")
    edit(res / "questions.md", "answers/s-2.md", "none -- lost")
    put(res / "questions.md", (res / "questions.md").read_text(encoding="utf-8") + row("factory 2", "answers/s-1.md"))
    edit(res / "README.md", "K18: 0 plans read", "K18:")
    edit(judge / "outcome-c" / "questions-answers.md", "who answered: x\nno\n", "who answered: x\n\n")
    put(judge / "outcome-d" / "answer.md", "x\n")
    assert reds(capsys, argv + ["--free", "a"]) == [
        "s1: closed without an answer, and its row names a reply: 4", "s1: answered, and its row says none: dead_end story_check",
        "s1: outcome-c holds 1 groups of questions, questions.md has 3 rows for the judge",
        "README.md does not hold this line: s1: 3 stops, 5 questions, 3 answered; without an answer: 4, 5; carried, nobody asked: 3",
        "s1: questions.md, line 9: names the reply file of another row: answers/s-1.md", "s1: has two rows in questions.md: 2",
        "outcome-d: named by no --run and no --free", "outcome-a: named by --free, the judge's folder has none",
        'README.md has no line "K18:"']


def test_a_whole_hand_over_is_green(tmp_path, capsys):
    code, got = run(capsys, whole(tmp_path)[2])
    lines = got.out.splitlines()
    assert (code, lines[0], lines[-1]) == (0, COUNT, "green")


def test_the_live_check(capsys):
    res = ROOT / "measure" / "runs" / "20261229-live-check"
    argv = [str(res), "--judge", "none", "--run", "a=live-story-1=%s" % (res / "stages.jsonl")]
    count = "live-story-1: 4 stops, 6 questions, 4 answered; without an answer: 5, 6; carried, nobody asked: 4, 7"
    assert reds(capsys, argv) == ["README.md does not hold this line: " + count, "questions.md, line 3: " + FORM]


def test_a_zero_is_red(tmp_path, capsys):
    argv = whole(tmp_path)[2]
    for name, rows, want in (("story", [START], "s1: no stop in stages.jsonl"), ("empty", [], "s1: stages.jsonl has no row"),
                             ("request", [{"kind": "start"}], "s1: no stop in stages.jsonl")):
        jsonl(tmp_path / name, rows)
        assert want in reds(capsys, argv[:-1] + ["c=s1=%s" % (tmp_path / name)])


def test_what_cannot_be_read_is_2(tmp_path, capsys):
    res, judge, argv = whole(tmp_path)
    jsonl(tmp_path / "work" / ".light-factory" / "free" / "r-2" / "stages.jsonl", LOG)
    gone = str(tmp_path / "gone")
    for args, path in ((argv, str(tmp_path / "work")), ([argv[0], "--judge", gone, *argv[3:]], gone), (argv, str(res / "questions.md"))):
        if path.endswith("questions.md"):
            (res / "questions.md").unlink()
        code, got = run(capsys, args)
        assert code == 2 and got.err.startswith("cannot read: %s: " % path) and not got.out
