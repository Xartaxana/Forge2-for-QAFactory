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
    seen = call(monkeypatch, 0, b"")
    monkeypatch.setattr(subprocess, "run", lambda cmd, **kw: seen.update(cmd=cmd) or Done(0, b""))
    serve.change({"action": "priority", "id": "L-9KQZ", "priority": "P1", "revision": serve.snapshot()["revision"]})
    cmd = seen["cmd"]
    assert cmd[cmd.index("owner-set") + 1] == "L-9KQZ" and cmd[cmd.index("--priority") + 1] == "P1"
    assert plan.read_bytes() == before
