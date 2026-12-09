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
PLAN = BOARD / "plan.json"
STORE = FORGE / "worklist.yaml"
WORDS = FORGE / "owner-words.yaml"
LOCK = threading.Lock()
CHECKOUT = hashlib.sha256(os.fsencode(FORGE.resolve())).hexdigest()
sys.path.insert(0, str(FORGE / "tools"))
import journal  # Forge's cross-process file lock, shared by every port for this checkout.
import answers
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


def snapshot(raw=None):
    if raw is None:
        raw = PLAN.read_bytes()
    plan = json.loads(raw)
    records = {r["id"]: r for r in json.loads(STORE.read_bytes())["records"]}
    word_bytes = WORDS.read_bytes()
    words = {r["id"]: r for r in json.loads(word_bytes)["records"]}
    responses = list(answers.board_answers(words.values()))
    questions = []
    mapped = {t["id"] for t in plan["tasks"]}
    for task in plan["tasks"]:
        task["responses"] = [r for r in responses if task["id"] in (r["task"], r.get("related"))]
        task["decisions"] = [{"id": key, "title": words[key].get("words") or words[key].get("text", ""),
                              "detail": words[key].get("open")} for key in task.get("ownerIds", [])]
        if re.fullmatch(journal.id_form("L"), task["id"]):
            record = records[task["id"]]
            task.update(state=record["state"], priority=record.get("priority"),
                        original=record["text"])
            question = task.get("question")
            if question is None and record["kind"] == "question" and record["for"] == "owner":
                question = {"text": record["text"]}
            if question and not question.get("resolved") and record["state"] not in ("done", "dropped"):
                questions.append(dict(question, id=task["id"]))
    for key, record in records.items():
        if (key not in mapped and record["kind"] == "question" and record["for"] == "owner"
                and record["state"] not in ("done", "dropped")):
            questions.append({"id": key, "text": record["text"]})
    backlog = [t["id"] for t in plan["tasks"] if t.get("state") not in ("done", "dropped")]
    closed = {(r["task"], r["question"]) for r in responses if not r["superseded"] and r["mode"] in ("answer", "approve")}
    for q in questions:
        q["key"] = version(json.dumps([q["id"], q["text"], q.get("context")]).encode())
    questions = [q for q in questions if (q["id"], q["key"]) not in closed]
    revision = version(raw + word_bytes + json.dumps(records, sort_keys=True).encode())
    return dict(plan, backlog=backlog, questions=questions, responses=responses, revision=revision, checkout=CHECKOUT)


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
    title = "Одобрить" if mode == "approve" else ""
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
                 for f in e["features"])), "unknown")
    fields = dict(task=q["id"], question=q["key"], mode=mode)
    if q.get("related"):
        fields["related"] = q["related"]
    record = dict(kind="word", date=datetime.now().strftime("%Y-%m-%d~%H:%M"),
                  scope=area, scope_by="lead", asked="\n".join(filter(None, (q["text"], q.get("context")))),
                  carrier=answers.BOARD_ANSWER + urlencode(fields), words=answer,
                  executed_in=["forge/board/plan.json · " + q["id"]], open=None)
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


def save(plan):
    # Keep one entry per line so a reorder is a small, readable Git diff.
    sections = []
    for key, items in plan.items():
        rows = ",\n".join("    " + json.dumps(item, ensure_ascii=False) for item in items)
        sections.append(f'  "{key}": [\n{rows}\n  ]')
    with tempfile.NamedTemporaryFile(dir=BOARD, delete=False) as tmp:
        name = tmp.name
        try:
            tmp.write(("{\n" + ",\n".join(sections) + "\n}\n").encode())
            tmp.close()
            os.replace(name, PLAN)
        finally:
            Path(name).unlink(missing_ok=True)


def change(body):
    raw = PLAN.read_bytes()
    current = snapshot(raw)
    if body.get("revision") != current["revision"]:
        raise ValueError("План изменился. Обновите страницу и повторите действие.")
    if body.get("action") == "answer":
        answer_question(body, current)
        return
    plan = json.loads(raw)
    tasks = plan["tasks"]
    task = next((t for t in tasks if t["id"] == body.get("id")), None)
    if task is None:
        raise ValueError("Карточка не найдена.")
    if body.get("action") == "position":
        backlog = current["backlog"]
        if "area" in body:
            features = {f["id"] for e in plan["epics"] if e["area"] == body["area"] for f in e["features"]}
            if task["feature"] not in features:
                raise ValueError("Карточка относится к другому направлению.")
            scoped = {t["id"] for t in tasks if t["feature"] in features}
            backlog = [key for key in backlog if key in scoped]
        if task["id"] not in backlog:
            raise ValueError("У завершённых и снятых задач нет позиции в бэклоге.")
        position = body.get("position")
        if type(position) is not int or not 1 <= position <= len(backlog):
            raise ValueError("Укажите позицию в пределах очереди.")
        by_id = {t["id"]: t for t in tasks}
        backlog.remove(task["id"])
        backlog.insert(position - 1, task["id"])
        queue = iter(backlog)
        scheduled = set(backlog)
        plan["tasks"] = [by_id[next(queue)] if t["id"] in scheduled else t for t in tasks]
    elif body.get("action") == "milestones":
        chosen = body.get("milestones")
        known = {m["id"] for m in plan["milestones"]}
        if not isinstance(chosen, list) or not all(isinstance(k, str) and k in known for k in chosen):
            raise ValueError("Неизвестная веха.")
        task["milestones"] = list(dict.fromkeys(chosen))
    elif body.get("action") == "priority":
        priority = body.get("priority")
        if priority not in ("P1", "P2", "P3", "none"):
            raise ValueError("Неизвестный приоритет.")
        if re.fullmatch(journal.id_form("L"), task["id"]):
            run = subprocess.run([sys.executable, "-B", str(FORGE / "tools/worklist.py"),
                                  "owner-set", task["id"], "--priority", priority, "--by", "pane"],
                                 cwd=FORGE.parent, capture_output=True, timeout=30,
                                 env=dict(os.environ, PYTHONIOENCODING="utf-8"))
            if run.returncode:
                raise ValueError((run.stderr or run.stdout).decode("utf-8", "replace").strip())
            return
        if priority == "none":
            task.pop("priority", None)
        else:
            task["priority"] = priority
    else:
        raise ValueError("Неизвестное действие.")
    # N4 (F6 narrowed): after import-board the order lives in the store, so a plan.json write would be silently lost; N5 removes this.
    if any(r["kind"] == "milestone" for r in json.loads(STORE.read_bytes())["records"]):
        raise ValueError("Доска переезжает в список работ: эта правка откроется с новой доской")
    save(plan)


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
                plan = json.loads(PLAN.read_bytes())
                allowed = {f["source"] for e in plan["epics"] for f in e["features"]}
                allowed.update(e["source"] for e in plan["epics"] if "source" in e)
                allowed.update(t["source"] for t in plan["tasks"] if "source" in t)
                allowed.add("worklist.yaml")
                allowed.update(r["source"] for t in plan["tasks"] for r in t.get("refs", []))
                allowed.update(m["source"] for m in plan.get("milestones", []) if "source" in m)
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
        if (not self.local() or self.headers.get("Origin") != "http://" + self.headers["Host"]
                or self.headers.get("Content-Type") != "application/json"):
            return self.send_error(403)
        if self.path != "/api/board":
            return self.send_error(404)
        try:
            size = int(self.headers.get("Content-Length", 0))
            if not 0 < size <= 65536:
                return self.send_error(400)
            body = json.loads(self.rfile.read(size))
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


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--open", action="store_true")
    parser.add_argument("--port", type=int, default=8733)
    args = parser.parse_args()
    try:
        instance = ThreadingHTTPServer(("127.0.0.1", args.port), Handler)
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
