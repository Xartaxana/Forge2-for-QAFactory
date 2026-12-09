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


def world(monkeypatch, tmp_path, records, rows=None):
    """A tmp checkout: forge/worklist.yaml, worklist-rows.yaml, owner-words.yaml; serve reads and serves it."""
    from worklist import render
    forge = tmp_path / "forge"
    forge.mkdir(exist_ok=True)
    (forge / "worklist.yaml").write_text(render(records, []))
    (forge / "owner-words.yaml").write_text(__import__("words").render([]))
    (forge / "worklist-rows.yaml").write_text(json.dumps(rows or {
        "kinds": [{"id": k, "label": k, "color": "c"} for k in ("task", "question")] + [{"id": "milestone", "label": "m", "color": "c", "queue": False}],
        "topics": [{"id": "t", "label": "t"}], "sources": [{"id": "session", "check": "path"}],
        "epics": [{"id": "E", "area": "forge", "label": "l", "title": "t", "goal": "g", "source": "e.md",
                   "features": [{"id": "F", "title": "t", "source": "f.md"}]}]}))
    for name, value in (("ROOT", tmp_path), ("FORGE", forge), ("WORDS", forge / "owner-words.yaml")):
        monkeypatch.setattr(serve, name, value)
    return forge / "worklist.yaml"


def rec(rid, **kw):
    return dict({"id": rid, "kind": "task", "topic": "t", "state": "open", "text": "t " + rid, "for": "lead", "source": "session:S",
                 "created": "2026-12-09", "repeats": [], "history": []}, **kw)


def ms(rid, key, number):
    return rec(rid, kind="milestone", key=key, number=number, title_ru="M " + key, note_ru="n " + key, doc="m-%s.md" % key)


def test_snapshot_from_store(monkeypatch, tmp_path):
    """expected from: draft I7, I8 and N5 payload line: milestones by number without kind, backlog by the global rank, column and
    rank from worklist.py, an unsorted record under the pseudo-epic, questions from an object and a kind-question record."""
    q = {"text": "ask", "context": "c"}
    world(monkeypatch, tmp_path, [
        ms("L-1M", "b", 2048), ms("L-2M", "a", 1024),
        rec("L-3A", feature="F", milestones=["b"], number=1024, title_ru="Три", stage="specified", doc="d.md", question=q),
        rec("L-4A", feature="F", milestones=["a"], number=1024),
        rec("L-5A", kind="question", **{"for": "owner"}), rec("L-6A", state="done", question={"resolved": "r"}),
        rec("L-7A", question={"resolved": "r"})])
    got = serve.snapshot()
    assert [m["id"] for m in got["milestones"]] == ["a", "b"] and "kind" not in got["milestones"][0]
    assert got["epics"][-1]["id"] == "unsorted" and got["epics"][-1]["area"] is None
    tasks = {t["id"]: t for t in got["tasks"]}
    assert "L-1M" not in tasks and tasks["L-5A"]["feature"] == "unsorted" and tasks["L-3A"]["title"] == "Три"
    assert got["backlog"] == ["L-4A", "L-3A", "L-5A", "L-7A"] and tasks["L-4A"]["rank"] == 1 and tasks["L-6A"]["rank"] is None
    assert tasks["L-3A"]["column"] == "specified" and tasks["L-6A"]["column"] == "done" and tasks["L-3A"]["source"] == "d.md"
    key = serve.version(json.dumps(["L-3A", "ask", "c"]).encode())
    assert sorted((x["id"], x["key"] if x["id"] == "L-3A" else 0) for x in got["questions"]) == [("L-3A", key), ("L-5A", 0)]


def test_change_goes_through_owner_set(monkeypatch, tmp_path):
    """expected from: N5 change() line and W-477JGZ: each write is one `owner-set ... --by pane` argv; a drop across groups is ONE
    argv with --milestones and --before/--after; bad input is refused before any subprocess; serve writes no store bytes itself."""
    import pytest
    done = dict(ms("L-5M", "z", 512), state="done")  # finding 1: a done milestone is a known value
    store = world(monkeypatch, tmp_path, [ms("L-1M", "a", 1024), ms("L-2M", "b", 2048), done, rec("L-3A", milestones=["a", "z"]), rec("L-4A")])
    before, seen = store.read_bytes(), []
    monkeypatch.setattr(subprocess, "run", lambda cmd, **kw: seen.append(cmd[cmd.index("owner-set"):]) or Done(0, b""))

    def send(**body):
        serve.change(dict(body, revision=serve.snapshot()["revision"]))
    good = [({"action": "priority", "id": "L-3A", "priority": "P1"}, ["--priority", "P1"]),
            ({"action": "milestones", "id": "L-3A", "milestones": ["a", "b"]}, ["--milestones", "a,b"]),
            ({"action": "milestones", "id": "L-3A", "milestones": []}, ["--milestones", "none"]),
            ({"action": "position", "id": "L-3A", "before": "L-4A"}, ["--before", "L-4A"]),
            ({"action": "milestones", "id": "L-3A", "milestones": ["z"]}, ["--milestones", "z"]),
            ({"action": "milestones", "id": "L-3A", "milestones": ["a", "b", "z"]}, ["--milestones", "a,b,z"]),  # review t-10014JGZ A: cap is len(known)=3, order has 2
            ({"action": "milestones", "id": "L-3A", "group": "b"}, ["--milestones", "b,z"]),  # s7: a leaves, b comes, done z stays
            ({"action": "milestones", "id": "L-3A", "group": None}, ["--milestones", "z"]),
            ({"action": "position", "id": "L-3A", "after": "L-4A", "group": "b"}, ["--milestones", "b,z", "--after", "L-4A"])]
    for body, flags in good:
        send(**body)
        assert seen[-1] == ["owner-set", body["id"]] + flags + ["--by", "pane"]
    count = len(seen)
    bad = [{"action": "milestones", "id": "L-3A", "milestones": ["zz"]}, {"action": "milestones", "id": "L-3A", "milestones": ["a", 1]},
           {"action": "milestones", "id": "L-3A", "milestones": ["a", "b", "z", "a"]}, {"action": "position", "id": "L-3A"},
           {"action": "position", "id": "L-3A", "after": "L-4A", "group": "zz"}, {"action": "position", "id": "L-3A", "group": "b"},
           {"action": "position", "id": "L-3A", "after": "L-4A", "milestones": ["b"]}, {"action": "milestones", "id": "L-3A", "group": "z"},
           {"action": "milestones", "id": "L-3A", "group": ["b"]},
           {"action": "position", "id": "L-3A", "before": "L-4A", "after": "L-4A"}, {"action": "position", "id": "L-3A", "before": "L-9"},
           {"action": "position", "id": "L-3A", "before": 4}, {"action": "priority", "id": ["L-3A"], "priority": "P1"},
           {"action": "priority", "id": "L-1M", "priority": "P1"}, {"action": "priority", "id": "L-3A", "priority": "P9"},
           {"action": "milestones", "id": "L-3A", "milestones": ["a"] * 30}]
    for body in bad:
        with pytest.raises(ValueError):
            send(**body)
    assert len(seen) == count and store.read_bytes() == before
    refused = type("R", (), {"returncode": 2, "stdout": b"", "stderr": b"refused: closed"})()  # the tool's text passes through
    monkeypatch.setattr(subprocess, "run", lambda cmd, **kw: refused)
    with pytest.raises(ValueError, match="refused: closed"):
        send(action="priority", id="L-3A", priority="P1")


def test_snapshot_carries_key_earliest_and_revision_covers_rows(monkeypatch, tmp_path):
    """expected from: draft I7 (the detail shows the key), N6 card_of (milestone = earliest), review 5b/5c: the revision moves with the rows bytes."""
    store = world(monkeypatch, tmp_path, [ms("L-1M", "a", 1024), rec("L-3A", key="A1", milestones=["a"])])
    got = serve.snapshot()
    task = got["tasks"][0]
    assert task["key"] == "A1" and task["milestone"] == "a"
    rows = store.parent / "worklist-rows.yaml"
    rows.write_text(rows.read_text() + " ")
    assert serve.snapshot()["revision"] != got["revision"]


def test_answer_scope_unknown_without_feature(monkeypatch):
    """expected from: D5 as built (review 5a): a task with no epic row answers under scope `unknown`, never None."""
    seen = call(monkeypatch, 0, b"added W-77KQZ\n")
    cur = dict(current(), tasks=[{"id": "q1", "feature": "unsorted"}], epics=[{"area": None, "features": [{"id": "unsorted"}]}])
    serve.answer_question({"id": "q1", "mode": "answer", "comment": "yes"}, cur)
    assert seen["record"]["scope"] == "unknown"


def test_source_allowlist_from_store(monkeypatch, tmp_path):
    """expected from: N5 /source line: a record doc, a ref source, a milestone doc and an epic source are served; outside 404."""
    import threading
    import urllib.error
    import urllib.request
    world(monkeypatch, tmp_path, [ms("L-1M", "a", 1024), rec("L-3A", doc="d.md", refs=[{"id": "X", "source": "r.md", "title": "t"}])])
    for name in ("d.md", "r.md", "m-a.md", "e.md", "other.md"):
        (tmp_path / "forge" / name).write_text("body " + name)
    server = serve.ThreadingHTTPServer(("127.0.0.1", 0), serve.Handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    try:
        def get(name):
            try:
                return urllib.request.urlopen("http://127.0.0.1:%d/source?path=%s" % (server.server_port, name)).read().decode()
            except urllib.error.HTTPError as exc:
                return exc.code
        assert [get(n) for n in ("d.md", "r.md", "m-a.md", "e.md", "other.md")] == ["body d.md", "body r.md", "body m-a.md", "body e.md", 404]
    finally:
        server.shutdown()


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


def test_missing_rows_file_names_it(monkeypatch, tmp_path):
    """expected from: review t-10014JGZ B(ii): load_rows' refusal names the rows file; a missing work list keeps its own text."""
    import pytest
    store = world(monkeypatch, tmp_path, [rec("L-3A")])
    (store.parent / "worklist-rows.yaml").unlink()
    with pytest.raises(ValueError, match="rows file .*worklist-rows"):
        serve.read_work()
    store.unlink()
    with pytest.raises(ValueError, match="Список работ ещё не создан"):
        serve.read_work()
