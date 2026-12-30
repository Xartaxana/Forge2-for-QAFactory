# card: B11
"""forge/board/serve.py::answer_question (N1 item 6): the board no longer issues W ids; it sends the record with no id and
a `board-` session to words.py add and returns the id words.py printed. In-process; subprocess.run is the outside door."""
import json
import os
import re
import shutil
import subprocess
import sys

from datetime import datetime, timezone

import pytest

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
    call(monkeypatch, 1, b"registry busy: x\n")
    with pytest.raises(ValueError, match=re.escape(serve.say("error.registry_busy"))):  # in this tree's language
        serve.answer_question({"id": "q1", "mode": "answer", "comment": "yes"}, current())
    call(monkeypatch, 2, b"refused: omit id: words.py issues it\n")
    with pytest.raises(ValueError, match="omit id"):
        serve.answer_question({"id": "q1", "mode": "answer", "comment": "yes"}, current())


def test_answer_question_crash_shows_words_text(monkeypatch):
    """expected from: review F2: exit 1 that is no registry busy line (an uncaught crash) shows words.py's own text."""
    call(monkeypatch, 1, b"IsADirectoryError: [Errno 21] x.tmp\n")
    with pytest.raises(ValueError, match="IsADirectoryError"):
        serve.answer_question({"id": "q1", "mode": "answer", "comment": "yes"}, current())


AREAS = [dict(id=i, label=i.title(), plan="p", epics="e", goal="g", aim="m") for i in ("bread", "oven")]


def world(monkeypatch, tmp_path, records, rows=None, **project):
    """A tmp checkout: forge/worklist.yaml, worklist-rows.yaml, owner-words.yaml, project.json; serve reads and serves it."""
    import test_project
    from worklist import render
    forge = tmp_path / "forge"
    forge.mkdir(exist_ok=True)
    test_project.put(tmp_path, "forge/project/project.json", test_project.doc(**dict(dict(product_scope="bread", board_areas=AREAS, chat_language="ru"), **project)))
    (forge / "worklist.yaml").write_text(render(records, []), encoding="utf-8")
    (forge / "owner-words.yaml").write_text(__import__("words").render([]))
    (forge / "worklist-rows.yaml").write_text(json.dumps(rows or {
        "kinds": [{"id": k, "label": k, "color": "c"} for k in ("task", "question")] + [{"id": "milestone", "label": "m", "color": "c", "queue": False}],
        "topics": [{"id": "t", "label": "t"}], "sources": [{"id": "session", "check": "path"}],
        "epics": [{"id": "E", "area": "bread", "label": "l", "title": "t", "goal": "g", "source": "e.md",
                   "features": [{"id": "F", "title": "t", "source": "f.md"}]}]}))
    for name, value in (("ROOT", tmp_path), ("FORGE", forge)):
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
        ms("L-1M", "b", 2048), ms("L-2M", "a", 1024), dict(ms("L-8M", "y", 512), state="done"), dict(ms("L-9M", "x", 256), state="done"),
        dict(ms("L-10M", "w", 128), state="dropped"),
        rec("L-3A", feature="F", milestones=["b"], number=1024, title_ru="Три", stage="specified", doc="d.md", question=q, kind="idea"),
        rec("L-4A", feature="F", milestones=["a"], number=1024, probe={"action": "выйдет релиз", "who": "lead"}, stage="idea"),
        rec("L-5A", kind="question", title_ru="Пять?", note_ru="Почему", **{"for": "owner"}), rec("L-6A", state="done", question={"resolved": "r"}),
        rec("L-7A", question={"resolved": "r"}, kind="idea", **{"for": "architect"})])
    got = serve.snapshot()
    assert [m["id"] for m in got["milestones"]] == ["a", "b"] and "kind" not in got["milestones"][0]
    assert got["past"] == [{"id": k, "title": "M " + k, "note": "n " + k} for k in ("x", "y")]  # the timeline: done, by number, no dropped
    assert got["epics"][-1]["id"] == "unsorted" and got["epics"][-1]["area"] is None
    tasks = {t["id"]: t for t in got["tasks"]}
    assert "L-1M" not in tasks and tasks["L-5A"]["feature"] == "unsorted" and tasks["L-3A"]["title"] == "Три"
    assert got["backlog"] == ["L-4A", "L-3A", "L-5A", "L-7A"] and tasks["L-4A"]["rank"] == 1 and tasks["L-6A"]["rank"] is None
    assert tasks["L-3A"]["column"] == "specified" and tasks["L-6A"]["column"] == "done" and tasks["L-3A"]["source"] == "d.md"
    assert (tasks["L-4A"]["condition"], tasks["L-3A"]["condition"]) == ("выйдет релиз", None)
    assert sorted(i for i, t in tasks.items() if t["idea"]) == ["L-4A", "L-7A"]  # by stage, by kind; L-3A is in another column
    assert (tasks["L-5A"]["now"], tasks["L-7A"]["now"]) == ("Ждёт вас", "Ждёт Архитектора")  # an answered question takes off no other line
    said = dict(word("W-1", "2026-01-01"), carrier=serve.answers.BOARD_ANSWER + "task=L-5A&mode=answer&question=" + [x["key"] for x in got["questions"] if x["id"] == "L-5A"][0])
    (tmp_path / "forge" / "owner-words.yaml").write_text(__import__("words").render([said]), encoding="utf-8")
    assert [t["now"] for t in serve.snapshot()["tasks"] if t["id"] == "L-5A"] == [None]  # answered, not closed yet
    key = serve.version(json.dumps(["L-3A", "ask", "c"]).encode())
    assert sorted((x["id"], x["key"] if x["id"] == "L-3A" else 0) for x in got["questions"]) == [("L-3A", key), ("L-5A", 0)]
    assert [(x["text"], x["context"]) for x in got["questions"] if x["id"] == "L-5A"] == [("Пять?", "Почему")]  # never the agents' English text


def test_change_goes_through_owner_set(monkeypatch, tmp_path):
    """expected from: N5 change() line: each write is one `owner-set ... --by pane` argv; a drop across groups is ONE
    argv with --milestones and --before/--after; bad input is refused before any subprocess; serve writes no store bytes itself."""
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
            ({"action": "position", "id": "L-3A", "after": "L-4A", "group": "b"}, ["--milestones", "b,z", "--after", "L-4A"]),
            ({"action": "state", "id": "L-3A", "state": "held", "text": "-ждёт"}, ["--state", "held", "--probe-action=-ждёт"]),
            ({"action": "state", "id": "L-3A", "state": "held", "date": "2027-01-05"}, ["--state", "held", "--redecide=2027-01-05"]),
            ({"action": "state", "id": "L-3A", "state": "dropped", "text": ""}, ["--state", "dropped", "--reason="]),
            ({"action": "state", "id": "L-3A", "state": "open"}, ["--state", "open"])]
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
           {"action": "milestones", "id": "L-3A", "milestones": ["a"] * 30},
           {"action": "state", "id": "L-3A", "state": "done"}, {"action": "state", "id": "L-3A", "state": ["held"]},
           {"action": "state", "id": "L-3A", "state": "held", "text": 5}, {"action": "state", "id": "L-3A", "state": "held", "date": 5}]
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


def test_missing_rows_file_names_it(monkeypatch, tmp_path):
    """expected from: review t-10014JGZ B(ii): load_rows' refusal names the rows file; a missing work list keeps its own text."""
    store = world(monkeypatch, tmp_path, [rec("L-3A")])
    (store.parent / "worklist-rows.yaml").unlink()
    with pytest.raises(ValueError, match="rows file .*worklist-rows"):
        serve.read_work()
    store.unlink()
    with pytest.raises(ValueError, match="Список работ ещё не создан"):
        serve.read_work()


def test_calibration_picks_latest_past_stamp(monkeypatch):
    """expected from: calibration's own docstring-free contract (L-444PGG row): newest calibrated stamp not in the future wins, naive = UTC,
    a bad stamp and other events are skipped, `complete` = files found and none bad."""
    def ev(ts, name="calibrated"):
        return (ts, "f", 1, "", {"event": name})

    rows = [ev("2026-01-02T00:00:00"), ev("2026-01-01T00:00:00+00:00"), ev("junk"), ev("2026-01-05T00:00:00", "other"),
            ev("2999-01-01T00:00:00+00:00"), ("2026-01-06T00:00:00", "f", 2, "", None)]
    monkeypatch.setattr(serve.journal, "load", lambda root: (rows, [], True))
    assert serve.calibration() == {"last": "2026-01-02T00:00:00+00:00", "complete": True}
    monkeypatch.setattr(serve.journal, "load", lambda root: ([], ["bad"], True))
    assert serve.calibration() == {"last": None, "complete": False}


def board(monkeypatch, tmp_path, records):
    """A real ThreadingHTTPServer on port 0 over a tmp world; returns (server, request) with request(method, path, body, headers)."""
    import http.client
    import threading
    world(monkeypatch, tmp_path, records)
    monkeypatch.setattr(serve.tempfile, "gettempdir", lambda: str(tmp_path))
    server = serve.ThreadingHTTPServer(("127.0.0.1", 0), serve.Handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()

    def request(method, path, body=None, headers=None):
        port = server.server_port
        h = {"Host": "127.0.0.1:%d" % port}
        h.update(headers or {})
        conn = http.client.HTTPConnection("127.0.0.1", port, timeout=10)
        conn.request(method, path, body=body, headers=h)
        resp = conn.getresponse()
        data = resp.read()
        conn.close()
        return resp.status, data
    return server, request


def test_do_get_routes_and_refusals(monkeypatch, tmp_path):
    """expected from: Handler.do_GET as written: a foreign Host is 403; assets, /api/board, /api/calibration answer 200; an unknown path
    404; a source outside the allowlist or outside the checkout 404; a failing read is a 500 json error."""
    server, request = board(monkeypatch, tmp_path, [ms("L-1M", "a", 1024), rec("L-3A", doc="d.md")])
    try:
        (tmp_path / "forge" / "d.md").write_text("body")
        monkeypatch.setattr(serve.journal, "load", lambda root: ([], [], True))
        second = subprocess.run([sys.executable, "-B", serve.__file__, "--port", str(server.server_port)], capture_output=True, timeout=20)
        assert (second.returncode, b"is busy. Choose a free port with --port." in second.stderr) == (1, True)  # dispatch edge 1
        assert request("GET", "/", headers={"Host": "evil.example"})[0] == 403
        for path, needle in (("/", b"<"), ("/board.js", b""), ("/board.css", b""), ("/api/calibration", b'"complete": true'),
                             ("/source?path=d.md", b"body")):
            status, data = request("GET", path)
            assert status == 200 and needle in data, path
        assert request("GET", "/api/board")[0] == 200 and json.loads(request("GET", "/api/board")[1])["tasks"][0]["id"] == "L-3A"
        assert [request("GET", p)[0] for p in ("/nope", "/source?path=other.md", "/source?path=", "/source?path=../x")] == [404] * 4
        (tmp_path / "forge" / "worklist.yaml").unlink()
        status, data = request("GET", "/api/board")
        assert status == 500 and {"error", "lang", "texts"} <= set(json.loads(data))  # t-11434ZSB edge 9: a failed first load has its words
    finally:
        server.shutdown()


def test_do_post_gates_and_change(monkeypatch, tmp_path):
    """expected from: Handler.do_POST as written: 403 for a foreign Host, Origin or Content-Type; 404 for another path; 400 for a zero, huge
    or non-object body; a ValueError is 409; a held lock is 409 'занят'; an OSError is 500; a good priority change is 200 with the fresh
    snapshot, one owner-set argv, and the lock released."""
    server, request = board(monkeypatch, tmp_path, [rec("L-3A")])
    port = server.server_port
    ok = {"Origin": "http://127.0.0.1:%d" % port, "Content-Type": "application/json"}
    seen = []
    monkeypatch.setattr(subprocess, "run", lambda cmd, **kw: seen.append(cmd[cmd.index("owner-set"):]) or Done(0, b""))

    def post(body, path="/api/board", **over):
        return request("POST", path, body if isinstance(body, bytes) else json.dumps(body).encode(), dict(ok, **over))
    try:
        def rev():
            return json.loads(request("GET", "/api/board")[1])["revision"]

        assert post({}, **{"Host": "evil.example"})[0] == 403 and post({}, Origin="http://x")[0] == 403
        assert post({}, **{"Content-Type": "text/plain"})[0] == 403 and post({}, path="/x")[0] == 404
        assert [post(b)[0] for b in (b"", b"x" * 65537, b"[1]")] == [400, 400, 400]
        assert [post(b"", **{"Content-Length": n})[0] for n in ("junk", "9" * 5000)] == [400, 400]
        status, data = post({"revision": "stale", "action": "priority"})
        assert status == 409 and "План изменился" in json.loads(data)["error"]
        status, data = post({"revision": rev(), "action": "priority", "id": "L-3A", "priority": "P1"})
        assert status == 200 and json.loads(data)["tasks"][0]["id"] == "L-3A" and seen == [["owner-set", "L-3A", "--priority", "P1", "--by", "pane"]]
        held = serve.journal.take_lock(tmp_path / ("forge-board-%s.lock" % serve.CHECKOUT), wait_s=0)
        try:
            status, data = post({"revision": rev(), "action": "priority", "id": "L-3A", "priority": "P1"})
        finally:
            serve.journal.release_lock(held)
        assert status == 409 and "занят" in json.loads(data)["error"] and len(seen) == 1
        monkeypatch.setattr(subprocess, "run", lambda cmd, **kw: (_ for _ in ()).throw(OSError("boom")))
        status, data = post({"revision": rev(), "action": "priority", "id": "L-3A", "priority": "P1"})
        assert status == 500 and json.loads(data)["error"] == "boom"
    finally:
        server.shutdown()


def test_change_answer_and_refusals(monkeypatch, tmp_path):
    """expected from: change() as written: action answer goes to answer_question with the current snapshot; an unknown action, a stale
    revision, a missing id and a `position` carrying `milestones` are ValueErrors and call no subprocess."""
    world(monkeypatch, tmp_path, [ms("L-1M", "a", 1024), rec("L-3A", milestones=["a"], question={"text": "ask"})])
    seen = call(monkeypatch, 0, b"added W-77KQZ\n")
    rev = serve.snapshot()["revision"]
    serve.change({"revision": rev, "action": "answer", "id": "L-3A", "mode": "answer", "comment": "yes"})
    assert seen["record"]["words"] == "yes"
    seen.clear()
    for body in ({"revision": rev, "action": "dance", "id": "L-3A"}, {"revision": "x", "action": "answer"},
                 {"revision": rev, "action": "priority"}, {"revision": rev, "action": "milestones", "id": "L-3A"}, {"revision": rev, "action": "position", "id": "L-3A", "milestones": ["a"]}):
        with pytest.raises(ValueError):
            serve.change(body)
    assert seen == {}


@pytest.mark.parametrize("area,product,sent", [("bread", "bread", "bread"), ("forge", None, "forge"), ("oven", "bread", "unknown"),
                                               ("bread", None, "unknown"), ("bread", 5, None)])
def test_answer_scope_by_product(monkeypatch, tmp_path, area, product, sent):
    """expected from: N15 draft section 6, T3: (epic area, product_scope, scope sent); a broken product_scope refuses by name."""
    world(monkeypatch, tmp_path, [], product_scope=product)
    seen = call(monkeypatch, 0, b"added W-77KQZ\n")
    cur = dict(current(), tasks=[{"id": "q1", "feature": "F"}], epics=[{"area": area, "features": [{"id": "F"}]}])
    body = {"id": "q1", "mode": "answer", "comment": "yes"}
    if sent is None:
        with pytest.raises(ValueError, match="product_scope"):
            serve.answer_question(body, cur)
        assert seen == {}
    else:
        serve.answer_question(body, cur)
        assert seen["record"]["scope"] == sent


def word(wid, date):
    return {"id": wid, "kind": "word", "date": date, "scope": "forge", "asked": "q", "words": "said " + wid,
            "carrier": serve.answers.BOARD_ANSWER + "task=L-3A&question=k&mode=answer"}


def test_snapshot_reads_both_registries(monkeypatch, tmp_path):
    """expected from: N15 draft section 6, T1 and section 1, direction of error: bytes are read before the records."""
    store = world(monkeypatch, tmp_path, [rec("L-3A", owner_ids=["W-1", "W-2"])])
    files = {"owner-words.yaml": word("W-1", "2026-01-01"), "forge-words.yaml": word("W-2", "2026-01-02")}
    for name, record in files.items():
        (store.parent / name).write_text(__import__("words").render([record]), encoding="utf-8")
    got = serve.snapshot()
    assert [d["id"] for d in got["tasks"][0]["decisions"]] == ["W-1", "W-2"]
    assert [r["wordId"] for r in got["responses"]] == ["W-1", "W-2"]
    for name in files:
        before = serve.snapshot()["revision"]
        with open(store.parent / name, "a") as fh:
            fh.write(" ")
        assert serve.snapshot()["revision"] != before, name
    read = serve.registry.read_registry

    def raced(root):
        (store.parent / "owner-words.yaml").write_text(__import__("words").render([word("W-3", "2026-01-03")]), encoding="utf-8")
        return read(root)
    monkeypatch.setattr(serve.registry, "read_registry", raced)
    got = serve.snapshot()
    assert [r["wordId"] for r in got["responses"]] == ["W-2", "W-3"] and serve.snapshot()["revision"] != got["revision"]
    monkeypatch.setattr(serve.registry, "read_registry", read)
    (store.parent / "forge-words.yaml").write_text("{")
    with pytest.raises(ValueError, match="forge/forge-words.yaml"):
        serve.snapshot()
    (store.parent / "forge-words.yaml").unlink()
    (store.parent / "owner-words.yaml").unlink()
    with pytest.raises(ValueError, match="forge/owner-words.yaml"):
        serve.snapshot()


def test_snapshot_serves_board_areas(monkeypatch, tmp_path):
    """expected from: N15 draft section 6, T2 and section 5: the key as written; its fault or the file's is a ValueError."""
    import test_project
    for areas in (AREAS, []):
        world(monkeypatch, tmp_path, [], board_areas=areas, rates=5)
        assert serve.snapshot()["board_areas"] == areas
    data = tmp_path / "forge" / "project" / "project.json"
    absent = test_project.doc()
    del absent["board_areas"]
    for content, named in ((absent, "board_areas"), (test_project.doc(board_areas=None), "board_areas"),
                           (test_project.doc(board_areas={}), "board_areas"), (None, "project.json")):
        data.unlink() if content is None else data.write_text(json.dumps(content))
        with pytest.raises(ValueError, match=named):
            serve.snapshot()


PROBE = """
const make=tag=>({tag,children:[],dataset:{},style:{setProperty(){}},append(...c){this.children.push(...c)},prepend(){},
  replaceChildren(...c){this.children=c},setAttribute(){},showModal(){},querySelector:()=>make(),querySelectorAll:()=>[]});
const found={}, document={querySelector:s=>found[s]??=make(),createElement:make,querySelectorAll:()=>[]};
const window={addEventListener(){}}, location={hash:""}, setInterval=()=>{}, fetch=()=>new Promise(()=>{});
"""
CASES = """
data={milestones:[],questions:[],backlog:[],responses:[]};
const all=(n,tag)=>n?.children?[...(n.tag===tag?[n]:[]),...n.children.flatMap(c=>all(c,tag))]:[];
const offered=(state,priority)=>(show({id:"L",state,priority,e:{},f:{}}),all($("#detailBody"),"option").map(o=>o.value));
replyDrafts.set("decision",{comment:"",option:"a"}); // chosen while it was a question
const radios=when=>all(replyForm({key:when,when,options:[{id:"a"}]}),"input").length;
const due=(day,s=0)=>(displayCalibration({complete:true,last:"2026-12-01T12:00:00"},new Date(2026,11,1+day,12,0,s)),
  [$("#calibration").dataset.level,$("#calibration").textContent.includes("срок сегодня")]);
const face=t=>nowFace(t).map(n=>n.textContent);
console.log(JSON.stringify([[face({now:"n",doubts:["a","b"]}),face({doubts:["a","b"]}),face({})],offered("open","P2"),offered("done","P2"),offered("open"),radios("decision"),replyDrafts.get("decision").option,radios("now"),due(6),due(7),due(7,1)]));
"""


@pytest.mark.skipif(not shutil.which("node") and not os.environ.get("CI"), reason="node runs the page's script; none on this machine")
def test_board_script(tmp_path):
    """expected from: t-11404ZSB D1, D6 and D5 (day 6 normal, day 7 due today, one second later overdue, as session_start.py counts)."""
    script = tmp_path / "probe.js"
    with open(os.path.join(FORGE, "board", "board.js"), encoding="utf-8") as fh:
        script.write_text(PROBE + fh.read() + "texts=%s;" % json.dumps(columns()["ru"]) + CASES, encoding="utf-8")
    got = json.loads(subprocess.run(["node", str(script)], capture_output=True, check=True, timeout=30).stdout)
    four = ["none", "P1", "P2", "P3"]
    mark = columns()["ru"]["now.unconfirmed"]  # dispatch edge 2: two lines on one card
    assert got == [[["n", mark], ["a", mark], []], four[1:], four, four, 0, None, 2, ["normal", False], ["soon", True], ["late", False]]


@pytest.mark.parametrize("language,comment,stored", [("ru", "", "Одобрить"), (5, "", "Одобрить"), ("en", "", "Approved"), ("de", "but", "Approved\n\nbut")])
def test_approval_word_by_chat_language(monkeypatch, tmp_path, language, comment, stored):
    """expected from: t-11404ZSB D2: the button's word is Russian for `ru` and a broken key, `Approved` for anything else."""
    world(monkeypatch, tmp_path, [], chat_language=language)
    seen = call(monkeypatch, 0, b"added W-77KQZ\n")
    asked = dict(current(), questions=[{"id": "q1", "key": "k", "text": "ask?", "when": "decision"}])
    serve.answer_question({"id": "q1", "mode": "approve", "comment": comment}, asked)
    assert seen["record"]["words"] == stored


OPTIONS = {"options": [{"id": "a", "label": "Rye"}, {"id": "b", "label": "Later", "defer": True}, {"id": "c", "label": "Else", "commentPrompt": "Say what"}]}


# expected from: board.md, the answer to a question: one of its options, a word of one's own, or both; a refusal names what is missing
@pytest.mark.parametrize("asked,body,got", [
    pytest.param(OPTIONS, {"mode": "answer", "option": "a"}, ("answer", "Rye"), id="an-option"),
    pytest.param(OPTIONS, {"mode": "answer", "option": "a", "comment": "two"}, ("answer", "Rye\n\ntwo"), id="an-option-and-a-word"),
    pytest.param(OPTIONS, {"mode": "answer", "option": "b"}, ("defer", "Later"), id="put-off"),
    pytest.param(OPTIONS, {"mode": "answer", "option": "c", "comment": "wheat"}, ("answer", "Else\n\nwheat"), id="a-word-it-asks-for"),
    pytest.param(OPTIONS, {"mode": "answer", "option": "c", "comment": " "}, "Say what", id="the-word-is-missing"),
    pytest.param(OPTIONS, {"mode": "answer", "option": "z"}, "error.choose_option", id="no-such-option"),
    pytest.param({}, {"mode": "answer", "option": "a"}, "error.choose_option", id="a-question-with-no-options"),
    pytest.param({**OPTIONS, "when": "decision"}, {"mode": "approve", "option": "a"}, "error.choose_option", id="an-option-with-an-approval"),
    pytest.param({}, {"mode": "answer", "comment": 5}, "error.text_needed", id="no-text"),
    pytest.param({}, {"mode": "approve"}, "error.choose_action", id="an-approval-nobody-asked"),
    pytest.param({}, {"mode": "answer", "comment": " \n"}, "error.empty_answer", id="empty"),
    pytest.param({}, {"mode": "answer", "comment": "\u0436" * 4096}, ("answer", "\u0436" * 4096), id="at-the-limit"),
    pytest.param({}, {"mode": "answer", "comment": "\u0436" * 4096 + "x"}, "error.too_long", id="over-the-limit"),
])
def test_chosen(monkeypatch, tmp_path, asked, body, got):
    world(monkeypatch, tmp_path, [], chat_language="en")
    if isinstance(got, tuple):
        assert serve.chosen(asked, body) == got
    else:
        with pytest.raises(ValueError) as refused:
            serve.chosen(asked, body)
        assert str(refused.value) == columns()["en"].get(got, got)


def source(name):
    with open(os.path.join(FORGE, "board", name), encoding="utf-8") as fh:
        return fh.read()


def columns():
    """texts.json as written; a key that stands twice in one object fails here, where json alone would keep the last."""
    def once(pairs):
        assert len(dict(pairs)) == len(pairs), pairs
        return dict(pairs)
    return json.loads(source("texts.json"), object_pairs_hook=once)


def test_texts_hold_every_asked_key_in_both_languages():
    """expected from: t-11434ZSB edges 2 and 3: one key set, one placeholder set per key, no empty text; asked == held."""
    got = columns()
    ru, en = got["ru"], got["en"]
    literals = re.findall(r"""["']([a-z]+\.[a-z0-9_]+)["']""", "".join(map(source, ("board.js", "serve.py", "index.html"))))
    asked = {k for k in literals if k.rsplit(".", 1)[1] not in ("js", "css", "html", "json", "yaml", "py")}
    assert got["schema"] == "board-texts/1" and set(ru) == set(en) == asked, (asked ^ set(ru), set(ru) ^ set(en))
    holes = {k: sorted(re.findall(r"\{\w+\}", ru[k])) for k in ru}
    assert holes == {k: sorted(re.findall(r"\{\w+\}", en[k])) for k in en}
    assert all(v.strip() for v in list(ru.values()) + list(en.values())) and not re.search("[\u0400-\u04ff]", "".join(en.values()))


@pytest.mark.parametrize("setting,code", [("ru", "ru"), ("ru-RU", "ru"), ("en", "en"), ("de", "en"), ("absent", "ru"), ("cut", "ru")])
def test_language_by_setting(monkeypatch, tmp_path, setting, code):
    """expected from: t-11434ZSB edge 1: ru and ru-RU Russian; en, de English; an absent key or unreadable file as says_russian."""
    world(monkeypatch, tmp_path, [], chat_language=setting)
    data = tmp_path / "forge" / "project" / "project.json"
    if setting == "absent":
        doc = json.loads(data.read_text())
        del doc["chat_language"]
        data.write_text(json.dumps(doc))
    elif setting == "cut":
        data.write_text("{")
    assert serve.screen() == (code, columns()[code])


def test_server_refusals_and_payload_in_english(monkeypatch, tmp_path):
    """expected from: t-11434ZSB edge 10: every refusal of the server's own is in the page's language; the payload carries the table."""
    store = world(monkeypatch, tmp_path, [rec("L-3A")], chat_language="en")
    got = serve.snapshot()
    assert (got["lang"], got["texts"], got["epics"][-1]["title"]) == ("en", columns()["en"], columns()["en"]["unsorted.label"])
    for body, key in (({"revision": "x"}, "error.stale"), ({"revision": got["revision"], "id": "no"}, "error.no_card"),
                      ({"revision": got["revision"], "action": "answer"}, "error.question_gone")):
        with pytest.raises(ValueError) as refused:
            serve.change(body)
        assert str(refused.value) == columns()["en"][key]
    store.unlink()
    with pytest.raises(ValueError, match="no work list"):
        serve.read_work()
    assert serve.failure(ValueError("x")) == {"error": "x", "lang": "en", "texts": columns()["en"]}


GOOD = '{"ru": {"a.b": "r"}, "en": {"a.b": "e"}, "de": {"a.b": "d"}}'


@pytest.mark.parametrize("content,table", [
    (GOOD, {"a.b": "d"}),  # a third column is all a third language needs
    (None, None), ("", None), ('{"ru": {', None), ("[1]", None), ('{"ru": {}}', None), ('{"en": "e"}', None),
    ('{"en": {}}', {}), ('{"en": {"a.b": null, "c.d": 5, "e.f": ""}}', {}),
    ('{"en": {"a.b": "1", "a.b": "2", "z.z": "x"}, "extra": 1}', {"a.b": "2", "z.z": "x"})])
def test_texts_file_battery(monkeypatch, tmp_path, content, table):
    """expected from: t-11434ZSB edges 3 and 4 and the battery: no file, cut or wrong shape is a plain English refusal; a text that
    is absent, null, empty or no string is left out, so the page shows the key and never an empty label."""
    world(monkeypatch, tmp_path, [], chat_language="de")
    monkeypatch.setattr(serve, "BOARD", tmp_path)
    if content is not None:
        (tmp_path / "texts.json").write_text(content)
    if table is None:
        with pytest.raises(ValueError, match="board's texts cannot be read"):
            serve.screen()
        assert list(serve.failure(ValueError("x"))) == ["error"] and "cannot be read" in serve.say("a.b")
    else:
        assert serve.screen()[1] == table and serve.say("no.key") == "no.key"
        assert serve.chosen({"when": "decision"}, {"mode": "approve"}) == ("approve", "Approved")  # never a key as the owner's words


@pytest.mark.skipif(not shutil.which("node") and not os.environ.get("CI"), reason="node runs the page's script; none on this machine")
def test_script_puts_hostile_text_as_text(tmp_path):
    """expected from: t-11434ZSB edges 3, 5 and 9: a value with markup or a brace is shown as it is; index.html holds no words."""
    script = tmp_path / "say.js"
    case = 'texts={"a.b":\'<b> "{v}" & {w} {\'};console.log(JSON.stringify([say("a.b",{v:"{w}<i>"}),say("no.key")]));'
    script.write_text(PROBE + source("board.js") + case, encoding="utf-8")
    got = json.loads(subprocess.run(["node", str(script)], capture_output=True, check=True, timeout=30).stdout)
    assert got == ['<b> "{w}<i>" & {w} {', "no.key"] and "innerHTML" not in source("board.js")
    words = {w.strip() for w in re.findall(r">([^<>]*)<", source("index.html"))} - {""}
    assert words == {"F", "Forge", "/", "?"} and not re.search("[\u0400-\u04ff]", source("index.html"))


EPIC_CASE = """
document.documentElement={};
const rows=(area,n)=>Array.from({length:n},(_,i)=>({id:area+i,area,label:area+i,title:area+i,goal:"g",features:[{id:area+i+"f",title:"f"}]}));
const done=[{id:"L-1",feature:"a0f",column:"done"}], none={id:"unsorted",area:null,label:"",title:"",goal:"g",features:[{id:"unsorted",title:""}]};
const seen=tasks=>{install({lang:"en",texts:{},board_areas:[{id:"a"},{id:"b"}],epics:[...rows("a",13),...rows("b",8),none],tasks,milestones:[]});
  return Object.fromEntries(data.epics.map(e=>[e.id,JSON.stringify(e.paint)]));};
const first=seen([]), sorted=seen(done), distinct=a=>new Set(Object.entries(first).filter(([id])=>id[0]===a).map(([,p])=>p)).size;
console.log(JSON.stringify([distinct("a"),distinct("b"),"unsorted" in first&&first.unsorted===undefined,data.epics.at(-1).id,Object.keys(first).every(id=>first[id]===sorted[id])]));
"""


@pytest.mark.skipif(not shutil.which("node") and not os.environ.get("CI"), reason="node runs the page's script; none on this machine")
def test_epics_of_one_area_differ_in_colour(tmp_path):
    """expected from: 13 and 8 epics, each area with no colour twice; no colour for the pseudo-epic; an epic that sinks when done keeps its own."""
    script = tmp_path / "epics.js"
    script.write_text(PROBE + source("board.js") + EPIC_CASE, encoding="utf-8")
    got = json.loads(subprocess.run(["node", str(script)], capture_output=True, check=True, timeout=30).stdout)
    assert got == [13, 8, True, "a0", True]


FAILED_READS = """
const failed=(lang,title)=>({ok:false,json:async()=>({error:"broken",lang,texts:{"page.title":title}})}), replies=[failed("en","Plan")];
"""
FAILED_CASES = """
document.documentElement={};
setTimeout(async()=>{
  const got=[lang,document.title];
  install({lang:"en",texts:{"page.title":"Plan"},board_areas:[],epics:[],tasks:[],milestones:[]});
  replies.push(failed("ru","План")); await load();
  displayCalibration({complete:true,last:"2026-12-01T12:00:00"}); // the table holds no meta.locale
  console.log(JSON.stringify([...got,lang,document.title,$("#notice").textContent,$("#calibration").textContent]));
});
"""


@pytest.mark.skipif(not shutil.which("node") and not os.environ.get("CI"), reason="node runs the page's script; none on this machine")
def test_failed_read_and_the_page_language(tmp_path):
    """expected from: t-11434ZSB edges 1, 3 and 9: a failed first read brings the words; a later one leaves an open page's language."""
    script = tmp_path / "failed.js"
    waits = "fetch=()=>new Promise(()=>{})"
    assert waits in PROBE
    probe = PROBE.replace(waits, "fetch=u=>u===\"/api/board\"&&replies.length?Promise.resolve(replies.shift()):new Promise(()=>{})")
    script.write_text(FAILED_READS + probe + source("board.js") + FAILED_CASES, encoding="utf-8")
    got = json.loads(subprocess.run(["node", str(script)], capture_output=True, check=True, timeout=30).stdout)
    assert got == ["en", "Plan", "en", "Plan", "broken", "calibration.last"]


def journalled(tmp_path, *rows):
    (tmp_path / "logs" / "journal").mkdir(parents=True, exist_ok=True)
    with open(tmp_path / "logs" / "journal" / "S.jsonl", "a", encoding="utf-8") as fh:
        fh.write("".join(json.dumps(dict({"ts": "2026-12-10T10:00:00Z"}, **r)) + "\n" for r in rows))


def git(root, *args):
    env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}  # a hook's GIT_DIR would commit to this repository
    subprocess.run(["git", "-C", str(root), "-c", "user.name=t", "-c", "user.email=t@t", *args], check=True, env=env, capture_output=True)


def builder(task):
    return ({"task": task, "event": "prepare", "role": "builder", "work": "L-3", "owns": ["a.py"]}, {"task": task, "event": "dispatch", "note": "role:builder x"})


@pytest.mark.parametrize("language,line,form", [("ru", "Сейчас: идёт работа, с ", "%d.%m.%Y %H:%M"), ("en", "Now: being built, since ", "%Y-%m-%d %H:%M")])
def test_the_page_and_the_digest_follow_the_facts(monkeypatch, tmp_path, language, line, form):
    """expected from: spec 20261229-board-true section 5 (the live row, local time) and section 8 N4 tests; the dispatch's edges 7, 8, 9."""
    world(monkeypatch, tmp_path, [rec("L-3", stage="idea")], chat_language=language)
    git(tmp_path, "init", "-q", "-b", "main")
    git(tmp_path, "commit", "-q", "--allow-empty", "-m", "x")
    asked, real = [], serve.cardfacts.mainline
    monkeypatch.setattr(serve.cardfacts, "mainline", lambda *a, **k: asked.append(1) or real(*a, **k))
    idle = serve.snapshot()["revision"]
    assert serve.snapshot()["revision"] == idle and len(asked) == 1  # nothing changed: nothing is judged again
    journalled(tmp_path, *builder("t-1"))
    got = serve.snapshot()
    since = datetime(2026, 12, 10, 10, tzinfo=timezone.utc).astimezone().strftime(form)
    assert (got["tasks"][0]["column"], got["tasks"][0]["now"]) == ("in_work", line + since) and got["revision"] != idle
    assert json.loads(serve.digest.digest_bytes(tmp_path))["cards"][0]["column"] == "in_work"
    with pytest.raises(ValueError, match=re.escape(serve.say("error.stale"))):
        serve.change({"revision": idle, "action": "priority", "id": "L-3", "priority": "P1"})
    journalled(tmp_path, *builder("t-2"), {"task": "t-1", "event": "accept", "left": "x"}, {"task": "t-2", "event": "accept", "ts": "2026-12-10T11:00:00Z", "left": "<b>{t}"})
    left = serve.snapshot()
    assert left["revision"] == got["revision"] and left["tasks"][0]["now"].endswith(": <b>{t}")
    git(tmp_path, "commit", "-q", "--allow-empty", "-m", "done: L-3")  # main alone moves; the accepted work is not in it
    assert serve.snapshot()["tasks"][0]["now"] == columns()[language]["now.not_landed"]
    (tmp_path / "a.py").write_text("x", encoding="utf-8")
    git(tmp_path, "add", "a.py")
    git(tmp_path, "commit", "-q", "-m", "the work of t-1 and t-2")
    assert serve.snapshot()["tasks"][0]["column"] == "done"


def test_facts_that_fail_leave_the_stored_states(monkeypatch, tmp_path):
    """expected from: section 8 N4 edges: stored states and one main_unread line; the page is not blank, and the next good read is true."""
    world(monkeypatch, tmp_path, [rec("L-3", stage="specified")])
    git(tmp_path, "init", "-q", "-b", "main")
    git(tmp_path, "commit", "-q", "--allow-empty", "-m", "x")
    journalled(tmp_path, *builder("t-1"))
    unread = ([], [serve.journal.Bad("unreadable file S.jsonl", "S.jsonl")], True)
    for module, name, broken in ((serve.worklist, "read_now", lambda *a: {}["no facts"]), (serve.journal, "load", lambda *a: unread)):
        with monkeypatch.context() as m:
            m.setattr(module, name, broken)
            task = serve.snapshot()["tasks"][0]
        assert (task["column"], task["now"], task["doubts"]) == ("specified", None, [columns()["ru"]["now.main_unread"]])
        assert serve.snapshot()["tasks"][0]["column"] == "in_work"
        serve.KEPT = (None, None)


def test_a_write_between_the_two_reads(monkeypatch, tmp_path, capsys):
    """expected from: read_work: the revision hashes what the page shows; section 5: a history that was not read is said."""
    path = world(monkeypatch, tmp_path, [rec("L-3", title_ru="old")])
    work = serve.read_work()
    path.write_text(serve.worklist.render([rec("L-3", title_ru="new")], []), encoding="utf-8")
    assert serve.snapshot(work)["tasks"][0]["title"] == "old"
    assert serve.digest.digest_bytes(tmp_path) and "main was not judged" in capsys.readouterr().err  # no git here


def spend_stub(monkeypatch, page_file):
    """`spend` with a stubbed page_file (None: the module does not import)."""
    import types
    monkeypatch.setitem(sys.modules, "spend", page_file and types.SimpleNamespace(page_file=page_file))


def test_spend_press_and_the_states_of_a_run(monkeypatch, tmp_path):
    """expected from: draft t-11567ZSB section 6, items 1 and 2, edges 1, 3, 7, 8, 9 and its first test row."""
    import threading
    server, request = board(monkeypatch, tmp_path, [])
    spend_stub(monkeypatch, lambda root: str(tmp_path / "none.html"))
    monkeypatch.setattr(serve, "SPEND", dict(running=False, since=None, code=None, why=""))
    ran, gate, end = [], threading.Event(), [None]

    def run(argv, env, text, cap, err):
        ran.append((argv[1:], env["PYTHONIOENCODING"], env["PYTHONUNBUFFERED"], text, cap, err))
        gate.wait(10)
        if isinstance(end[0], Exception):
            raise end[0]
        return end[0]
    monkeypatch.setattr(serve.child, "run_child", run)
    ok = {"Origin": "http://127.0.0.1:%d" % server.server_port, "Content-Type": "application/json"}

    def state(method="GET", **over):
        status, data = request(method, "/api/spend", b"{}" if method == "POST" else None, dict(ok, **over))
        return json.loads(data) if status == 200 else status
    try:
        assert [state("POST", **o) for o in ({"Origin": "http://x"}, {"Host": "evil.example"}, {"Content-Type": "text/plain"})] == [403] * 3
        assert state() == {"running": False, "since": None, "code": None, "why": "", "page": None} and not ran
        for result, code, why in (((0, b"sent: 1 files\n", False), 0, "sent: 1 files"),
                                  ((2, b"spend: not shared: offline\nspend: no memory folder\n\n", False), 2, "no memory folder"),
                                  ((3, b"spend: not shared: offline\nfiles 1\n", False), 3, "offline"),
                                  ((1, b"files 1\n", True), None, "no end after 30 minutes"),
                                  ((None, b"", False), None, "cannot start " + sys.executable),
                                  (OSError("boom"), None, "OSError: boom")):
            end[0], before = result, len(ran)
            gate.clear()
            first, second = state("POST"), state("POST")
            assert first["running"] and second["running"] and first["since"]
            gate.set()
            for _ in range(500):
                got = state()
                if not got["running"]:
                    break
                threading.Event().wait(0.01)
            assert (got["running"], got["code"], got["why"], len(ran) - before) == (False, code, why, 1)
        tool = [str(serve.FORGE / "tools/spend_share.py"), "--root", str(serve.ROOT), "--page"]
        assert ran[0] == (["-B"] + tool, "utf-8", "1", "", 1800, subprocess.STDOUT)
    finally:
        gate.set()
        server.shutdown()


def test_spend_page_bytes_or_404(monkeypatch, tmp_path):
    """expected from: draft section 6, item 3, edges 2, 5, 11 and its second test row."""
    import memory
    server, request = board(monkeypatch, tmp_path, [])
    page = tmp_path / "spend.html"

    def refused(root):
        raise memory.Refuse("no memory folder")
    try:
        spend_stub(monkeypatch, lambda root: str(page))
        assert request("GET", "/spend")[0] == 404 and json.loads(request("GET", "/api/spend")[1])["page"] is None
        page.write_bytes(b"<p>spent</p>")
        assert request("GET", "/spend") == (200, b"<p>spent</p>") and json.loads(request("GET", "/api/spend")[1])["page"]
        assert request("GET", "/spend", headers={"Host": "evil.example"})[0] == 403
        for broken in (refused, None):
            spend_stub(monkeypatch, broken)
            assert (request("GET", "/spend")[0], request("GET", "/api/board")[0]) == (404, 200)
    finally:
        server.shutdown()


SPEND_CASES = """
document.documentElement={};
texts={"spend.open":"open {t}","spend.running":"since {t}","spend.partly":"partly {why}","spend.failed":"failed {why}"};
const seen=()=>[$("#spend").hidden,$("#spendOpen").hidden,$("#spendOpen").textContent,$("#spendState").textContent];
const states=[null,{running:true,since:"9"},{running:false,since:"9",code:0,page:"10"},
  {running:false,since:"9",code:3,why:"<b>",page:"10"},{running:false,since:"9",code:null,why:""},{running:false,since:null,code:null}];
(async()=>{
  const got=states.map(s=>(displaySpend(s),seen()));
  const early=loadSpend(), old=answer; // a focus asks, then the press; the first answer comes last
  gone=true; await $("#spendRun").onclick(); old({ok:true,json:async()=>states[2]}); await early;
  got.push($("#spend").hidden,sent);
  console.log(JSON.stringify(got));
})();
"""


@pytest.mark.skipif(not shutil.which("node") and not os.environ.get("CI"), reason="node runs the page's script; none on this machine")
def test_spend_box_in_the_header(tmp_path):
    """expected from: draft section 6, items 4, edges 7, 8, 13 and its third test row."""
    script = tmp_path / "spend.js"
    waits = "fetch=()=>new Promise(()=>{})"
    answers = "fetch=(u,o)=>gone?(sent=o?.method,Promise.resolve({ok:false})):new Promise(r=>{answer=r})"
    script.write_text("let gone=false,sent=null,answer=null;" + PROBE.replace(waits, answers) + source("board.js") + SPEND_CASES, encoding="utf-8")
    got = json.loads(subprocess.run(["node", str(script)], capture_output=True, check=True, timeout=30).stdout)
    assert [got[0][0], got[6], got[7]] == [True, True, "POST"]
    assert got[1:6] == [[False, True, "", "since 9"], [False, False, "open 10", ""], [False, False, "open 10", "partly <b>"],
                        [False, True, "", "failed "], [False, True, "", ""]]
