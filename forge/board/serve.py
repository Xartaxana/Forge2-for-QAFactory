# card: B11
"""Local Forge board. Run python forge/board/serve.py --open from any directory."""
import argparse
from datetime import datetime, timezone
import hashlib
import json
import os
import re
import subprocess
import sys
import tempfile
import threading
import urllib.request
import webbrowser
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import parse_qs, urlencode, urlsplit


BOARD = Path(__file__).resolve().parent
FORGE = BOARD.parent
ROOT = FORGE.parent
LOCK = threading.Lock()
CHECKOUT = hashlib.sha256(os.fsencode(FORGE.resolve())).hexdigest()
sys.path.insert(0, str(FORGE / "tools"))
import worklist
import journal  # Forge's cross-process file lock, shared by every port for this checkout.
import answers
import project
import words as registry
ASSETS = {"/": ("index.html", "text/html"), "/board.js": ("board.js", "text/javascript"),
          "/board.css": ("board.css", "text/css")}


def version(data):
    return hashlib.sha256(data).hexdigest()


def calibration():
    entries, bad, found = journal.load(str(FORGE.parent))
    last = None
    now = datetime.now(timezone.utc)
    for ts, _, _, _, event in entries:
        if not event or event.get("event") != "calibrated":
            continue
        try:
            stamp = datetime.fromisoformat(ts)
            if stamp.tzinfo is None:
                stamp = stamp.replace(tzinfo=timezone.utc)
        except ValueError:
            continue
        if stamp <= now and (last is None or stamp > last):
            last = stamp
    return {"last": last.isoformat() if last else None, "complete": bool(found and not bad)}


def read_work():
    """(records, rows, stamp): the store and the rows file through worklist's own readers (N5: no second copy of the plan); stamp is
    the very bytes parsed plus the rows bytes, so the revision hashes what the page shows (review t-10011JGZ finding 4)."""
    try:
        raw = (ROOT / worklist.LIST).read_bytes()
    except FileNotFoundError:
        raise ValueError("Список работ ещё не создан.")
    except OSError as exc:
        raise ValueError(str(exc))
    try:
        rows_raw = worklist.rows_bytes(str(ROOT))  # the one reader and text of the rows read (review t-10015JGZ D)
    except worklist.Refuse as exc:
        raise ValueError(str(exc))
    data, err = worklist.sealed_store(raw, worklist.LIST, False)
    if err:
        raise ValueError(err)
    try:
        rows = worklist.rows_of_bytes(rows_raw)
    except worklist.Refuse as exc:
        raise ValueError(str(exc))
    return data["records"], rows, raw + rows_raw


# The pseudo-epic of a record with no feature: shown in every area (area null), so no card is lost to a missing feature (draft E2).
UNSORTED = {"id": "unsorted", "area": None, "label": "Без эпика", "title": "Без эпика", "examples": "",
            "goal": "Записи, которые ещё не разложены по эпикам и фичам.", "source": "worklist.yaml",
            "features": [{"id": "unsorted", "title": "Без эпика", "source": "worklist.yaml"}]}


def setting(key):
    """One key of the project's data file; its fault is this request's error. Faults of other keys are for project.py check."""
    try:
        return project.read(str(ROOT), (key,), out=lambda text: None)[key]
    except project.Broken as exc:
        raise ValueError(str(exc))


def owner_words():
    """({id: record}, bytes) of both registries. The bytes come first: a record written between the two reads leaves an old
    revision, and the next save is refused."""
    raw = b"".join(registry.read_raw(str(ROOT), rel)[0] or b"" for rel in registry.REGS)
    records, err = registry.read_registry(str(ROOT))
    if err:
        raise ValueError(err)
    return registry.by_id(records), raw


def scope_of(area):
    """The scope word of an answer: the epic's area where words.py knows it as a scope, else `unknown`, never a guess."""
    if area is None or area in ("forge", "both", "unknown"):
        return area or "unknown"
    return area if area == setting("product_scope") else "unknown"


def snapshot(work=None):
    records, rows, stamp = work or read_work()
    words, word_bytes = owner_words()
    # the joined registries list the forge's records first; an answer moved there must keep its place by date
    responses = sorted(answers.board_answers(words.values()), key=lambda r: str(r["date"]))
    ranks = worklist.queue_rank(records, rows)
    order = worklist.milestone_order(records)
    by_key = {r["key"]: r for r in records if r["kind"] == "milestone" and isinstance(r.get("key"), str)}
    milestones = [{"id": k, "title": by_key[k].get("title_ru") or by_key[k]["text"], "note": by_key[k].get("note_ru"),
                   "source": by_key[k].get("doc")} for k in order]
    # The finished ones, for the timeline only (W-726IMT): a dropped milestone was folded into another and stands on no line.
    past = [{"id": r["key"], "title": r.get("title_ru") or r["text"], "note": r.get("note_ru")}
            for r in sorted(by_key.values(), key=worklist.in_group_key) if r["state"] == "done"]
    tasks, questions = [], []
    for r in records:
        if not worklist.is_queued(r, rows):
            continue
        task = dict(id=r["id"], key=r.get("key"), feature=r.get("feature") or "unsorted", title=r.get("title_ru") or r["text"],
                    note=r.get("note_ru"), original=r["text"], state=r["state"], stage=r.get("stage"), column=worklist.column_of(r),
                    milestones=r.get("milestones") or [], refs=r.get("refs") or [], ownerIds=r.get("owner_ids") or [],
                    source=r.get("doc"), priority=r.get("priority"), number=r.get("number"), rank=ranks.get(r["id"]),
                    question=worklist.question_of(r), condition=worklist.condition_of(r), milestone=worklist.earliest(r, order))
        task["responses"] = [x for x in responses if r["id"] in (x["task"], x.get("related"))]
        task["decisions"] = [{"id": k, "title": words[k].get("words") or words[k].get("text", ""), "detail": words[k].get("open")}
                             for k in task["ownerIds"] if k in words]
        tasks.append(task)
        question = task["question"]
        if question and not question.get("resolved") and r["state"] not in registry.CLOSED:
            questions.append(dict(question, id=r["id"]))
    backlog = sorted(ranks, key=ranks.get)
    closed = {(r["task"], r["question"]) for r in responses if not r["superseded"] and r["mode"] in ("answer", "approve")}
    for q in questions:
        q["key"] = version(json.dumps([q["id"], q["text"], q.get("context")]).encode())
    questions = [q for q in questions if (q["id"], q["key"]) not in closed]
    revision = version(stamp + word_bytes)
    return dict(epics=rows["epics"] + [UNSORTED], milestones=milestones, past=past, tasks=tasks, backlog=backlog, questions=questions,
                responses=responses, revision=revision, checkout=CHECKOUT, board_areas=setting("board_areas"))


def answer_question(body, current):
    q = next((q for q in current["questions"] if q["id"] == body.get("id")), None)
    if not q:
        raise ValueError("Вопрос уже закрыт или изменился. Обновите доску.")
    mode, option, comment = body.get("mode"), body.get("option"), body.get("comment", "")
    if not isinstance(comment, str):
        raise ValueError("Введите ответ текстом.")
    decision = q.get("when") == "decision"
    if mode not in (("approve", "clarify") if decision else ("answer",)):
        raise ValueError("Выберите действие для этого вопроса.")
    title = ""
    if mode == "approve":  # stored as the owner's words, so it takes the chat language
        title = "Одобрить" if worklist.says_russian(str(ROOT)) else "Approved"
    if option is not None:
        selected = next((o for o in q.get("options", []) if o["id"] == option), None)
        if not selected or mode != "answer":
            raise ValueError("Выберите один из вариантов этого вопроса.")
        if selected.get("commentPrompt") and not comment.strip():
            raise ValueError(selected["commentPrompt"])
        if selected.get("defer"):
            mode = "defer"
        title = selected["label"]
    if not title and not comment.strip():
        raise ValueError("Выберите вариант или напишите ответ.")
    answer = "\n\n".join(s for s in (title, comment) if s)
    if len(answer.encode("utf-8")) > registry.WORDS_MAX:
        raise ValueError("Ответ слишком длинный для реестра (предел 8192 байта UTF-8).")
    task = next((t for t in current["tasks"] if t["id"] == q["id"]), {})
    area = next((e["area"] for e in current["epics"] if any(f["id"] == task.get("feature")
                 for f in e["features"])), None)
    fields = dict(task=q["id"], question=q["key"], mode=mode)
    if q.get("related"):
        fields["related"] = q["related"]
    record = dict(kind="word", date=datetime.now().strftime("%Y-%m-%d~%H:%M"),
                  scope=scope_of(area), scope_by="lead", asked="\n".join(filter(None, (q["text"], q.get("context")))),
                  carrier=answers.BOARD_ANSWER + urlencode(fields), words=answer,
                  executed_in=["forge/worklist.yaml · " + q["id"]], open=None)
    # N1 (W-390): words.py is the one issuer of W ids; the record goes without an id and with this board's own session.
    run = subprocess.run([sys.executable, "-B", str(FORGE / "tools/words.py"), "--root", str(FORGE.parent), "add", "-",
                          "--session", "board-" + CHECKOUT[:12]], input=json.dumps(record).encode(),
                         capture_output=True, timeout=30, env=dict(os.environ, PYTHONIOENCODING="utf-8"))
    out = (run.stdout + run.stderr).decode("utf-8", "replace")
    if run.returncode == 1 and "registry busy" in out:  # F2: exit 1 is also an uncaught crash; show words.py's text then
        raise ValueError("Реестр занят параллельной записью. Повторите сохранение.")
    if run.returncode:
        raise ValueError("Реестр не сохранил ответ. " + out.strip())
    m = re.search(r"^added (\S+)", out, re.M)
    return m.group(1) if m else None


def owner_set(task, *flags):
    """The one write road (N5): worklist.py owner-set under the pane's own control; its refusal text passes through."""
    run = subprocess.run([sys.executable, "-B", str(FORGE / "tools/worklist.py"), "--root", str(ROOT), "owner-set", task,
                          *flags, "--by", "pane"], cwd=ROOT, capture_output=True, timeout=30,
                         env=dict(os.environ, PYTHONIOENCODING="utf-8"))
    if run.returncode:
        raise ValueError((run.stderr or run.stdout).decode("utf-8", "replace").strip())


def milestones_arg(body, task, known, order):
    """The --milestones value of a body: its `milestones` list, or the list s7 composes for `group` (worklist.moved_keys); None if neither."""
    if "group" in body and "milestones" not in body:
        group = body["group"]
        if group is not None and (not isinstance(group, str) or group not in known):
            raise ValueError("Неизвестная веха.")
        try:
            chosen = worklist.moved_keys(task["milestones"], group, order)
        except ValueError:
            raise ValueError("Неизвестная веха.")
    elif "milestones" in body and "group" not in body:
        chosen = body["milestones"]
        if not isinstance(chosen, list) or len(chosen) > len(known) or not all(isinstance(k, str) and k in known for k in chosen):
            raise ValueError("Неизвестная веха.")
    else:
        return None
    return ",".join(dict.fromkeys(chosen)) or "none"


def change(body):
    work = read_work()
    current = snapshot(work)
    if body.get("revision") != current["revision"]:
        raise ValueError("План изменился. Обновите страницу и повторите действие.")
    if body.get("action") == "answer":
        answer_question(body, current)
        return
    by_id = {t["id"]: t for t in current["tasks"]}
    id_ = body.get("id")
    if not isinstance(id_, str) or id_ not in by_id:
        raise ValueError("Карточка не найдена.")
    action = body.get("action")
    # known = every milestone record not dropped (a done key is a legal value, finding 1); order = the live timeline.
    known = set(worklist.known_milestones({"records": work[0]}))
    if action == "position" and "milestones" in body:  # a cross-group drop names its `group`; the server composes (s7)
        raise ValueError("Неизвестная веха.")
    arg = milestones_arg(body, by_id[id_], known, [m["id"] for m in current["milestones"]]) if action in ("position", "milestones") else None
    if action == "position":
        before, after = body.get("before"), body.get("after")
        if (before is None) == (after is None):
            raise ValueError("Укажите карточку, до или после которой встанет эта.")
        side, near = ("--before", before) if after is None else ("--after", after)
        if not isinstance(near, str) or near not in by_id:
            raise ValueError("Карточка не найдена.")
        owner_set(id_, *(["--milestones", arg] if arg else []), side, near)
    elif action == "milestones":
        if arg is None:
            raise ValueError("Неизвестная веха.")
        owner_set(id_, "--milestones", arg)
    elif action == "priority":
        priority = body.get("priority")
        if priority not in ("P1", "P2", "P3", "none"):
            raise ValueError("Неизвестный приоритет.")
        owner_set(id_, "--priority", priority)
    else:
        raise ValueError("Неизвестное действие.")


class Handler(BaseHTTPRequestHandler):
    def reply(self, body, mime="application/json", status=200):
        if mime == "application/json":
            body = json.dumps(body, ensure_ascii=False).encode()
        self.send_response(status)
        self.send_header("Content-Type", mime + "; charset=utf-8")
        self.send_header("Cache-Control", "no-store")
        self.send_header("X-Content-Type-Options", "nosniff")
        self.send_header("X-Frame-Options", "DENY")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def local(self):
        return self.headers.get("Host") == f"127.0.0.1:{self.server.server_port}"

    def do_GET(self):
        if not self.local():
            return self.send_error(403)
        url = urlsplit(self.path)
        try:
            if url.path in ASSETS:
                name, mime = ASSETS[url.path]
                self.reply((BOARD / name).read_bytes(), mime)
            elif url.path == "/api/board":
                self.reply(snapshot())
            elif url.path == "/api/calibration":
                self.reply(calibration())
            elif url.path == "/source":
                records, rows, _ = read_work()
                allowed = {f["source"] for e in rows["epics"] for f in e["features"]}
                allowed.update(e["source"] for e in rows["epics"] if "source" in e)
                allowed.add("worklist.yaml")
                for r in records:  # task and milestone docs, every ref source
                    allowed.update(filter(None, [r.get("doc")]))
                    allowed.update(x["source"] for x in r.get("refs") or [])
                source = parse_qs(url.query).get("path", [""])[0]
                path = (FORGE / source).resolve()
                if source not in allowed or not path.is_relative_to(FORGE.parent):
                    return self.send_error(404)
                self.reply(path.read_bytes(), "text/plain")
            else:
                self.send_error(404)
        except (OSError, KeyError, ValueError) as exc:
            self.reply({"error": str(exc)}, status=500)

    def do_POST(self):
        size = self.headers.get("Content-Length", "")
        size = int(size) if size.isdecimal() and len(size) < 20 else 0  # int() raises on a number of thousands of digits
        self.connection.settimeout(10)  # a body that never comes must not hold the thread; http.server then closes the connection
        raw = self.rfile.read(min(size, 65537))  # before any refusal: closing on unread bytes resets the connection and loses the answer
        if (not self.local() or self.headers.get("Origin") != "http://" + self.headers["Host"]
                or self.headers.get("Content-Type") != "application/json"):
            return self.send_error(403)
        if self.path != "/api/board":
            return self.send_error(404)
        try:
            if not 0 < size <= 65536:
                return self.send_error(400)
            body = json.loads(raw)
            if not isinstance(body, dict):
                return self.send_error(400)
            with LOCK:
                lockfile = Path(tempfile.gettempdir()) / f"forge-board-{CHECKOUT}.lock"
                fd = journal.take_lock(lockfile, wait_s=1)
                if fd is None:
                    raise ValueError("План занят. Повторите сохранение.")
                try:
                    change(body)
                    result = snapshot()
                finally:
                    journal.release_lock(fd)
                self.reply(result)
        except ValueError as exc:
            self.reply({"error": str(exc)}, status=409)
        except (OSError, KeyError, subprocess.SubprocessError) as exc:
            self.reply({"error": str(exc)}, status=500)


class BoardServer(ThreadingHTTPServer):
    allow_reuse_address = os.name != "nt"  # on Windows the option lets a second server take a live port


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--open", action="store_true")
    parser.add_argument("--port", type=int, default=8733)
    args = parser.parse_args()
    try:
        instance = BoardServer(("127.0.0.1", args.port), Handler)
    except OSError:
        # A second click should reopen this checkout's running board.
        url = f"http://127.0.0.1:{args.port}/"
        if args.open:
            local = urllib.request.build_opener(urllib.request.ProxyHandler({}))
            try:
                with local.open(url + "api/board", timeout=2) as reply:
                    same_plan = json.load(reply).get("checkout") == CHECKOUT
                if same_plan:
                    webbrowser.open(url)
                    sys.exit(0)
            except (OSError, ValueError):
                pass
        parser.exit(1, f"Port {args.port} is busy. Choose a free port with --port.\n")
    with instance as server:
        url = f"http://127.0.0.1:{server.server_port}/"
        print(url, flush=True)
        if args.open:
            webbrowser.open(url)
        server.serve_forever()
