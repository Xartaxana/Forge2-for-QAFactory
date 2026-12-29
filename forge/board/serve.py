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
import cardfacts  # the two refs it reads as main
import journal  # Forge's cross-process file lock, shared by every port for this checkout.
import answers
import digest
import project
import words as registry
import child
ASSETS = {"/": ("index.html", "text/html"), "/board.js": ("board.js", "text/javascript"),
          "/board.css": ("board.css", "text/css")}
NO_TEXTS = "The board's texts cannot be read: restore forge/board/texts.json."
# the text keys of the lines of cardfacts.judge: a live task by the role of its launch, then each other line by its own key
AT_WORK = {"builder": "now.building", "designer": "now.designing", "critic": "now.checking", "scout": "now.gathering"}
LINES = {"returned": "now.returned", "left": "now.left", "accepted": "now.accepted", "not_landed": "now.not_landed",
         "held_landed": "now.held_landed", "rejected": "now.rejected", "named": "now.named", "waits_closed": "now.waits_closed",
         "main_unread": "now.main_unread", "waits_architect": "now.waits_architect", "waits_owner": "now.waits_owner"}
DOUBTS = ("named", "waits_closed", "main_unread")  # not confirmed: they stand beside the line of what happens now
GIT_WAIT_S = 5  # each git call of a load; the slowest measured took 0.55 s
KEPT = (None, None)  # (what the facts were read from, digest.computed's answer)
SPEND_CAP_S = 1800  # the first count reads every transcript of the computer
SPENDING = threading.Lock()  # one run at a time: two presses, two tabs
SPEND = dict(running=False, since=None, code=None, why="")  # the last run of this server


def screen():
    """(language code, {key: text}) by the project's setting: Russian where worklist says so (a data file that does not say
    included), else the setting's own column of texts.json, else English. A text that is empty or no string is left out."""
    root = str(ROOT)
    code = "ru" if worklist.says_russian(root) else worklist.chat_language(root, lambda line: None)
    try:
        columns = json.loads((BOARD / "texts.json").read_bytes())
        code = code if isinstance(columns.get(code), dict) else "en"
        return code, {k: v for k, v in columns[code].items() if isinstance(v, str) and v}
    except (OSError, ValueError, KeyError, AttributeError):
        raise ValueError(NO_TEXTS)


def say(key, **values):
    """The page's board.js::say for the server's own words: a key the table lacks shows as itself, values go in one pass."""
    try:
        table = screen()[1]
    except ValueError as exc:
        return str(exc)
    return fill(table, key, values)


def fill(table, key, values):
    return re.sub(r"\{(\w+)\}", lambda m: str(values.get(m[1], m[0])), table.get(key, key))


def local_time(table, at):
    """A UTC stamp of the journal or of git in this machine's time, in the column's form; what is no time shows as written."""
    try:
        return datetime.fromisoformat(at.replace("Z", "+00:00")).astimezone().strftime(table.get("now.time", "now.time"))
    except (ValueError, OverflowError, OSError):
        return at


def worded(table, entries):
    """(the line of what happens now or None, the lines not confirmed) of one card's entries. A person's text goes in as a value,
    in the one pass of `fill`, and the page sets it as text."""
    now, doubts = None, []
    for e in entries:
        name = "waits_" + e["who"] if e["key"] == "waits_for" else e["key"]
        key = AT_WORK.get(e["role"], "now.at_it") if e["key"] == "live" else LINES.get(name, name)
        line = fill(table, key, dict(e, t=local_time(table, e.get("at", ""))))
        if e["key"] in DOUBTS:
            doubts.append(line)
        else:
            now = line
    return now, doubts


def marks(root):
    """What the facts are read from besides the list: each journal file by size and time, and the commits of main. None when that
    cannot be said, and then nothing is kept."""
    try:
        stats = [(path, os.stat(path)) for path in journal.files(root)]
        refs, why = journal.git_text(root, ["for-each-ref", "--format=%(objectname) %(refname)", cardfacts.MAIN, cardfacts.TRUNK], GIT_WAIT_S)
        return None if why else (refs, [(path, s.st_size, s.st_mtime_ns) for path, s in stats])
    except Exception:  # digest.computed reads the same and says what failed
        return None


def facts(records, stamp):
    """digest.computed, kept while the list, the rows, the journal and main stay: a judgement costs about a second. One that says
    main was not read is not kept."""
    global KEPT
    root = str(ROOT)
    key = (root, stamp, marks(root))
    kept = KEPT  # read once: another request may replace it between two reads
    if key == kept[0]:
        return kept[1]
    got = digest.computed(root, records, GIT_WAIT_S)
    if key[2] and not digest.main_unread(got[1]):
        KEPT = (key, got)
    return got


class Refused(ValueError):
    """A refusal of the board's own, worded in the page's language when it is read."""
    def __init__(self, key, **values):
        super().__init__(key)
        self.key, self.values = key, values

    def __str__(self):
        return say(self.key, **self.values)


def failure(exc):
    """The error reply of a GET: it carries the texts when they can be read, so a failed first load is not a blank page."""
    try:
        code, texts = screen()
    except ValueError:
        return {"error": str(exc)}
    return {"error": str(exc), "lang": code, "texts": texts}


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
        raise Refused("error.no_list")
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


def unsorted(texts):
    """The pseudo-epic of a record with no feature: shown in every area (area null), so no card is lost to a missing feature (draft E2)."""
    name = texts.get("unsorted.label", "unsorted.label")
    return {"id": "unsorted", "area": None, "label": name, "title": name, "examples": "",
            "goal": texts.get("unsorted.goal", "unsorted.goal"), "source": "worklist.yaml",
            "features": [{"id": "unsorted", "title": name, "source": "worklist.yaml"}]}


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


def card(r, rows, words, responses, rank, order):
    """One queued record as the page shows it."""
    task = dict(id=r["id"], key=r.get("key"), feature=r.get("feature") or "unsorted", title=r.get("title_ru") or r["text"],
                note=r.get("note_ru"), original=r["text"], state=r["state"], stage=r.get("stage"), column=worklist.column_of(r),
                milestones=r.get("milestones") or [], refs=r.get("refs") or [], ownerIds=r.get("owner_ids") or [],
                source=r.get("doc"), priority=r.get("priority"), number=r.get("number"), rank=rank,
                question=worklist.question_of(r), condition=worklist.condition_of(r), milestone=worklist.earliest(r, order))
    task["idea"] = task["column"] == "idea" and "idea" in (r["kind"], r.get("stage"))  # the first column holds bugs and tasks too
    task["responses"] = [x for x in responses if r["id"] in (x["task"], x.get("related"))]
    task["decisions"] = [{"id": k, "title": words[k].get("words") or words[k].get("text", ""), "detail": words[k].get("open")}
                         for k in task["ownerIds"] if k in words]
    return task


def answered(tasks, questions, nows):
    """Take the line `waits for you` off a card whose question she has answered and no session has closed yet."""
    asked = {q["id"] for q in questions}
    for t in tasks:
        if t["question"] and t["id"] not in asked and {"key": "waits_for", "who": "owner"} in nows.get(t["id"], []):
            t["now"] = None


def snapshot(work=None):
    records, rows, stamp = work or read_work()
    records, nows = facts(records, stamp)
    code, texts = screen()
    words, word_bytes = owner_words()
    # the joined registries list the forge's records first; an answer moved there must keep its place by date
    responses = sorted(answers.board_answers(words.values()), key=lambda r: str(r["date"]))
    ranks = worklist.queue_rank(records, rows)
    order = worklist.milestone_order(records)
    by_key = {r["key"]: r for r in records if r["kind"] == "milestone" and isinstance(r.get("key"), str)}
    milestones = [{"id": k, "title": by_key[k].get("title_ru") or by_key[k]["text"], "note": by_key[k].get("note_ru"),
                   "source": by_key[k].get("doc")} for k in order]
    # The finished ones, for the timeline only: a dropped milestone was folded into another and stands on no line.
    past = [{"id": r["key"], "title": r.get("title_ru") or r["text"], "note": r.get("note_ru")}
            for r in sorted(by_key.values(), key=worklist.in_group_key) if r["state"] == "done"]
    tasks, questions = [], []
    for r in records:
        if not worklist.is_queued(r, rows):
            continue
        task = card(r, rows, words, responses, ranks.get(r["id"]), order)
        task["now"], task["doubts"] = worded(texts, nows.get(r["id"], []))
        tasks.append(task)
        question = task["question"]
        if question and not question.get("resolved") and r["state"] not in registry.CLOSED:
            questions.append(dict(question, id=r["id"]))
    backlog = sorted(ranks, key=ranks.get)
    closed = {(r["task"], r["question"]) for r in responses if not r["superseded"] and r["mode"] in ("answer", "approve")}
    for q in questions:
        q["key"] = version(json.dumps([q["id"], q["text"], q.get("context")]).encode())
    questions = [q for q in questions if (q["id"], q["key"]) not in closed]
    answered(tasks, questions, nows)
    # the computed states too: a click on a card whose state moved meanwhile is stale; a new time or `left` refuses nothing
    revision = version(stamp + word_bytes + json.dumps([r["state"] for r in records]).encode())
    return dict(lang=code, texts=texts, epics=rows["epics"] + [unsorted(texts)], milestones=milestones, past=past, tasks=tasks, backlog=backlog, questions=questions,
                responses=responses, revision=revision, checkout=CHECKOUT, board_areas=setting("board_areas"),
                owner_state=dict(moves=worklist.OWNER_MOVES, text_max=worklist.TEXT_MAX))


def chosen(q, body):
    """(mode, answer text) of a body's answer to q, or a refusal."""
    mode, option, comment = body.get("mode"), body.get("option"), body.get("comment", "")
    if not isinstance(comment, str):
        raise Refused("error.text_needed")
    decision = q.get("when") == "decision"
    if mode not in (("approve", "clarify") if decision else ("answer",)):
        raise Refused("error.choose_action")
    title = ""
    if mode == "approve":  # stored as the owner's words, so it takes the chat language
        title = screen()[1].get("approve.stored", "Approved")  # never a key as the owner's words
    if option is not None:
        selected = next((o for o in q.get("options", []) if o["id"] == option), None)
        if not selected or mode != "answer":
            raise Refused("error.choose_option")
        if selected.get("commentPrompt") and not comment.strip():
            raise ValueError(selected["commentPrompt"])
        if selected.get("defer"):
            mode = "defer"
        title = selected["label"]
    if not title and not comment.strip():
        raise Refused("error.empty_answer")
    answer = "\n\n".join(s for s in (title, comment) if s)
    if len(answer.encode("utf-8")) > registry.WORDS_MAX:
        raise Refused("error.too_long")
    return mode, answer


def answer_question(body, current):
    q = next((q for q in current["questions"] if q["id"] == body.get("id")), None)
    if not q:
        raise Refused("error.question_gone")
    mode, answer = chosen(q, body)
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
    # N1: words.py is the one issuer of W ids; the record goes without an id and with this board's own session.
    run = subprocess.run([sys.executable, "-B", str(FORGE / "tools/words.py"), "--root", str(FORGE.parent), "add", "-",
                          "--session", "board-" + CHECKOUT[:12]], input=json.dumps(record).encode(),
                         capture_output=True, timeout=30, env=dict(os.environ, PYTHONIOENCODING="utf-8"))
    out = (run.stdout + run.stderr).decode("utf-8", "replace")
    if run.returncode == 1 and "registry busy" in out:  # F2: exit 1 is also an uncaught crash; show words.py's text then
        raise Refused("error.registry_busy")
    if run.returncode:
        raise Refused("error.not_saved", detail=out.strip())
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
            raise Refused("error.milestone")
        try:
            chosen = worklist.moved_keys(task["milestones"], group, order)
        except ValueError:
            raise Refused("error.milestone")
    elif "milestones" in body and "group" not in body:
        chosen = body["milestones"]
        if not isinstance(chosen, list) or len(chosen) > len(known) or not all(isinstance(k, str) and k in known for k in chosen):
            raise Refused("error.milestone")
    else:
        return None
    return ",".join(dict.fromkeys(chosen)) or "none"


def move(body, id_, arg, by_id):
    """A new place in the queue: before or after one card, with the milestones a drop across groups composed."""
    before, after = body.get("before"), body.get("after")
    if (before is None) == (after is None):
        raise Refused("error.position")
    side, near = ("--before", before) if after is None else ("--after", after)
    if not isinstance(near, str) or near not in by_id:
        raise Refused("error.no_card")
    owner_set(id_, *(["--milestones", arg] if arg else []), side, near)


def state_flags(body):
    """The owner-set flags of a state change: types and the three states here, the rest is the store's to judge."""
    state, text, date = (body.get(k) for k in ("state", "text", "date"))
    if state not in tuple(worklist.OWNER_STATE_FIELDS) or not all(v is None or isinstance(v, str) for v in (text, date)):
        raise Refused("error.state")
    # `=`: a value that starts with `-` is never read as a flag; a text on `open` goes as a reason, which the store refuses
    values = {"--probe-action" if state == "held" else "--reason": text, "--redecide": date}
    return ["--state", state] + [flag + "=" + v for flag, v in values.items() if v is not None]


def change(body):
    work = read_work()
    current = snapshot(work)
    if body.get("revision") != current["revision"]:
        raise Refused("error.stale")
    if body.get("action") == "answer":
        answer_question(body, current)
        return
    by_id = {t["id"]: t for t in current["tasks"]}
    id_ = body.get("id")
    if not isinstance(id_, str) or id_ not in by_id:
        raise Refused("error.no_card")
    action = body.get("action")
    # known = every milestone record not dropped (a done key is a legal value, finding 1); order = the live timeline.
    known = set(worklist.known_milestones({"records": work[0]}))
    if action == "position" and "milestones" in body:  # a cross-group drop names its `group`; the server composes (s7)
        raise Refused("error.milestone")
    arg = milestones_arg(body, by_id[id_], known, [m["id"] for m in current["milestones"]]) if action in ("position", "milestones") else None
    if action == "position":
        move(body, id_, arg, by_id)
    elif action == "milestones":
        if arg is None:
            raise Refused("error.milestone")
        owner_set(id_, "--milestones", arg)
    elif action == "priority":
        priority = body.get("priority")
        if priority not in ("P1", "P2", "P3", "none"):
            raise Refused("error.priority")
        owner_set(id_, "--priority", priority)
    elif action == "state":
        owner_set(id_, *state_flags(body))
    else:
        raise Refused("error.action")


def told(code, out):
    """The line a run ended with: for `not shared` (exit 3) the tool's own line, else the last one."""
    if code is None:
        return "cannot start " + sys.executable
    lines = [x for x in out.decode("utf-8", "replace").splitlines() if x.strip()]
    own = [x for x in lines if code == 3 and x.startswith("spend: not shared: ")]
    return re.sub(r"^spend: (not shared: )?", "", (own or lines or [""])[-1])  # the board's own words stand before it


def spend_run():
    """Count, share and make the page, in a thread of its own: it takes no board lock and writes nothing of the work list."""
    argv = [sys.executable, "-B", str(FORGE / "tools/spend_share.py"), "--root", str(ROOT), "--page"]
    # unbuffered: with stderr joined to stdout, a held stdout line would end up after the refusal
    env = dict(os.environ, PYTHONIOENCODING="utf-8", PYTHONUNBUFFERED="1")
    code = None
    try:
        got, out, capped = child.run_child(argv, env, "", SPEND_CAP_S, err=subprocess.STDOUT)
        if capped:
            why = "no end after 30 minutes"
        else:
            code, why = got, told(got, out)
    except Exception as exc:  # the run must end and be told, or the button waits for ever
        why = "%s: %s" % (type(exc).__name__, exc)
    SPEND.update(running=False, code=code, why=why)


def spend_press():
    with SPENDING:
        if not SPEND["running"]:
            SPEND.update(running=True, since=datetime.now(timezone.utc).isoformat(), code=None, why="")
            threading.Thread(target=spend_run, daemon=True).start()


def spend_page():
    """The page file, or None. The spend tool is imported here so that its fault costs the button, never the board."""
    try:
        import spend
        path = Path(spend.page_file(str(ROOT)))
        return path if path.is_file() else None
    except Exception:  # no memory folder, or a tool that does not import
        return None


def spend_state():
    table = screen()[1]
    got, page = dict(SPEND), spend_page()
    try:
        at = page and datetime.fromtimestamp(page.stat().st_mtime, timezone.utc).isoformat()
    except OSError:
        at = None
    return dict(got, since=got["since"] and local_time(table, got["since"]), page=at and local_time(table, at))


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

    def send_spend_page(self):
        page = spend_page()
        if page is None:
            return self.send_error(404)
        self.reply(page.read_bytes(), "text/html")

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
            elif url.path == "/api/spend":
                self.reply(spend_state())
            elif url.path == "/spend":
                self.send_spend_page()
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
            self.reply(failure(exc), status=500)

    def do_POST(self):
        size = self.headers.get("Content-Length", "")
        size = int(size) if size.isdecimal() and len(size) < 20 else 0  # int() raises on a number of thousands of digits
        self.connection.settimeout(10)  # a body that never comes must not hold the thread; http.server then closes the connection
        raw = self.rfile.read(min(size, 65537))  # before any refusal: closing on unread bytes resets the connection and loses the answer
        if (not self.local() or self.headers.get("Origin") != "http://" + self.headers["Host"]
                or self.headers.get("Content-Type") != "application/json"):
            return self.send_error(403)
        if self.path not in ("/api/board", "/api/spend"):
            return self.send_error(404)
        try:
            if not 0 < size <= 65536:
                return self.send_error(400)
            body = json.loads(raw)
            if not isinstance(body, dict):
                return self.send_error(400)
            if self.path == "/api/spend":
                spend_press()
                return self.reply(spend_state())
            with LOCK:
                lockfile = Path(tempfile.gettempdir()) / f"forge-board-{CHECKOUT}.lock"
                fd = journal.take_lock(lockfile, wait_s=1)
                if fd is None:
                    raise Refused("error.busy")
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
