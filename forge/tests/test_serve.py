# card: B11
"""forge/board/serve.py::answer_question (N1 item 6, W-390): the board no longer issues W ids; it sends the record with no id and
a `board-` session to words.py add and returns the id words.py printed. In-process; subprocess.run is the outside door."""
import json
import os
import subprocess
import sys

FORGE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, os.path.join(FORGE, "board"))
import serve  # noqa: E402


class Done:
    def __init__(self, code, out):
        self.returncode, self.stdout, self.stderr = code, out, b""


def current():
    return {"questions": [{"id": "q1", "key": "k", "text": "ask?"}], "tasks": [], "epics": []}


def call(monkeypatch, code, out):
    seen = {}

    def fake(cmd, **kw):
        seen["cmd"], seen["record"] = cmd, json.loads(kw["input"])
        return Done(code, out)
    monkeypatch.setattr(subprocess, "run", fake)
    return seen


def test_answer_question_sends_no_id_and_returns_the_issued_one(monkeypatch):
    """expected from: N1 item 6 + test row: words.py add gets no id and a board- session; the printed id comes back."""
    seen = call(monkeypatch, 0, b"added W-77KQZ\n")
    got = serve.answer_question({"id": "q1", "mode": "answer", "comment": "yes"}, current())
    assert got == "W-77KQZ" and "id" not in seen["record"] and seen["record"]["words"] == "yes"
    cmd = seen["cmd"]
    assert cmd[cmd.index("--session") + 1].startswith("board-") and cmd[cmd.index("add") + 1] == "-"


def test_answer_question_busy_and_refused(monkeypatch):
    """expected from: N1 edge: registry busy (exit 1) -> the busy text; a refusal names words.py's own line."""
    import pytest
    call(monkeypatch, 1, b"registry busy: x\n")
    with pytest.raises(ValueError, match="занят"):
        serve.answer_question({"id": "q1", "mode": "answer", "comment": "yes"}, current())
    call(monkeypatch, 2, b"refused: omit id: words.py issues it\n")
    with pytest.raises(ValueError, match="omit id"):
        serve.answer_question({"id": "q1", "mode": "answer", "comment": "yes"}, current())


def test_answer_question_crash_shows_words_text(monkeypatch):
    """expected from: review F2: exit 1 that is no registry busy line (an uncaught crash) shows words.py's own text."""
    import pytest
    call(monkeypatch, 1, b"IsADirectoryError: [Errno 21] x.tmp\n")
    with pytest.raises(ValueError, match="IsADirectoryError"):
        serve.answer_question({"id": "q1", "mode": "answer", "comment": "yes"}, current())


def pane(monkeypatch, tmp_path, task_id, records):
    store, words, plan = tmp_path / "w.yaml", tmp_path / "o.yaml", tmp_path / "plan.json"
    store.write_text(json.dumps({"records": records}))
    words.write_text(json.dumps({"records": []}))
    plan.write_text(json.dumps({"tasks": [{"id": task_id}]}))
    monkeypatch.setattr(serve, "STORE", store)
    monkeypatch.setattr(serve, "WORDS", words)
    monkeypatch.setattr(serve, "PLAN", plan)
    return plan


def rec(rid):
    return {"id": rid, "kind": "task", "state": "open", "text": "t", "for": "lead"}


def test_snapshot_keeps_a_tagged_l_task(monkeypatch, tmp_path):
    """expected from: N2 serve item + test row: `snapshot` joins a tagged L task to its work-list record (the plain-only
    fullmatch left it a bare plan task); a two-letter tag is not an id, so its record is not joined."""
    pane(monkeypatch, tmp_path, "L-9KQZ", [rec("L-9KQZ")])
    assert serve.snapshot()["tasks"][0]["original"] == "t"
    pane(monkeypatch, tmp_path, "L-9KQ", [rec("L-9KQ")])  # a record exists, the grammar still refuses the id
    assert "original" not in serve.snapshot()["tasks"][0]


def test_change_priority_of_a_tagged_l_task_goes_through_owner_set(monkeypatch, tmp_path):
    """expected from: N2 serve item: the pane's priority on a tagged L task is written by worklist.py owner-set (one
    writer), not into plan.json; the plain-only fullmatch sent it to plan.json."""
    plan = pane(monkeypatch, tmp_path, "L-9KQZ", [rec("L-9KQZ")])
    before = plan.read_bytes()
    seen = {}
    monkeypatch.setattr(subprocess, "run", lambda cmd, **kw: seen.update(cmd=cmd) or Done(0, b""))
    serve.change({"action": "priority", "id": "L-9KQZ", "priority": "P1", "revision": serve.snapshot()["revision"]})
    cmd = seen["cmd"]
    assert cmd[cmd.index("owner-set") + 1] == "L-9KQZ" and cmd[cmd.index("--priority") + 1] == "P1"
    assert plan.read_bytes() == before


def test_change_refused_after_import(monkeypatch, tmp_path):
    """expected from: N4 test row + change()'s branches: with a milestone record, position, milestones and non-L priority are
    refused and plan.json keeps its bytes; an answer and an L priority still pass."""
    import pytest
    plan = pane(monkeypatch, tmp_path, "T1", [rec("L-9KQZ")])
    plan.write_text(json.dumps({"tasks": [{"id": "T1", "feature": "f"}, {"id": "T2", "feature": "f"}, {"id": "L-9KQZ"}],
                                "epics": [], "milestones": [{"id": "m"}]}))
    # fix 2: with no milestone record the guard is off and a position write goes through (kills `if any(...)` -> `if True`)
    old = plan.read_bytes()
    serve.change({"action": "position", "id": "T1", "position": 2, "revision": serve.snapshot()["revision"]})
    assert plan.read_bytes() != old and json.loads(plan.read_bytes())["tasks"][1]["id"] == "T1"
    plan.write_bytes(old)
    serve.STORE.write_text(json.dumps({"records": [rec("L-9KQZ"), dict(rec("L-9MSA"), kind="milestone", key="m")]}))
    before = plan.read_bytes()
    for body in ({"action": "position", "id": "T1", "position": 2}, {"action": "milestones", "id": "T1", "milestones": ["m"]},
                 {"action": "priority", "id": "T1", "priority": "P1"}):
        with pytest.raises(ValueError, match="переезжает"):
            serve.change(dict(body, revision=serve.snapshot()["revision"]))
        assert plan.read_bytes() == before
    monkeypatch.setattr(subprocess, "run", lambda cmd, **kw: Done(0, b""))
    serve.change({"action": "priority", "id": "L-9KQZ", "priority": "P1", "revision": serve.snapshot()["revision"]})
    monkeypatch.setattr(serve, "answer_question", lambda body, current: None)
    serve.change({"action": "answer", "revision": serve.snapshot()["revision"]})


def test_coverage_on_store(tmp_path):
    """expected from: check_coverage's regexes (`### A1 `, `### C4-1 `, `Фаза n` rows): red names the spec key with no home only;
    a second record keyed A1 is 'duplicated'; the same key as a ref id is a home."""
    import pytest
    sys.path.insert(0, os.path.join(FORGE, "board"))
    import check_coverage
    from worklist import render
    forge = tmp_path / "forge"
    for d in ("archive", "specs"):
        (forge / d).mkdir(parents=True)
    (forge / "archive/x-light-factory-plan.md").write_text("#### Порядок фаз\n| 1. a |\n\nДля фаз\n", encoding="utf-8")
    (forge / "specs/x-light-factory-spec.md").write_text("### A1 a\n### C4-1 b\n")
    (forge / "owner-words.yaml").write_text(__import__("words").render([]))
    (forge / "worklist-rows.yaml").write_text(json.dumps({
        "kinds": [{"id": "build", "label": "b", "color": "c"}, {"id": "milestone", "label": "m", "color": "c", "queue": False}],
        "topics": [{"id": "build", "label": "b"}], "sources": [{"id": "session", "check": "path"}],
        "epics": [{"id": "E", "area": "forge", "label": "l", "title": "t", "goal": "g", "features": [{"id": "F", "title": "t"}]}]}))

    def make(i, **kw):
        return dict({"id": i, "kind": "build", "topic": "build", "text": "t", "source": "session:S", "created": "2026-12-09",
                     "state": "open", "feature": "F"}, **kw)
    ms = make("L-1MS", kind="milestone", key="phase-1", feature=None)
    del ms["feature"]
    recs = [ms, make("L-1AA", key="A1", milestones=["phase-1"], refs=[{"id": "Фаза 1", "source": "x", "title": "t"}]),
            make("L-1BB", feature=None)]
    del recs[2]["feature"]
    (forge / "x").write_text("x")

    def store(rs):
        (forge / "worklist.yaml").write_text(render(rs, []))
    store(recs)
    with pytest.raises(AssertionError, match=r"\['C4-1'\]"):
        check_coverage.verify(tmp_path)
    store(recs + [make("L-1CC", key="A1")])
    with pytest.raises(AssertionError, match=r"source keys: \['A1'"):
        check_coverage.verify(tmp_path)
    green = [recs[0], dict(recs[1], refs=recs[1]["refs"] + [{"id": "C4-1", "source": "x", "title": "t"}]), recs[2]]
    store(green)
    assert "1 open records without feature" in check_coverage.verify(tmp_path)
    # finding 4: A1 is a card and also another record's ref -> still green (a ref mention is never a duplicate)
    store(green + [make("L-1DD", key="B7", refs=[{"id": "A1", "source": "x", "title": "t"}])])
    check_coverage.verify(tmp_path)
    # fix 3: each guard red alone, on keys outside the expected set
    store(green + [make("L-1EE", key="X9"), make("L-1FF", key="X9")])
    with pytest.raises(AssertionError, match="Keys duplicated in the store"):
        check_coverage.verify(tmp_path)
    store(green + [green[2]])
    with pytest.raises(AssertionError, match="Duplicate record ID"):
        check_coverage.verify(tmp_path)
