# card: B11
"""A card's state from the facts, computed where it is read: the journal's lines of the tasks that move it and the commits of
main. No write and no read of a store here (worklist.py read_now and writable apply what judge says): on 28.12.2026 a card
whose work was launched still stood on the board as an idea, because a state moved only when somebody typed it.

judge -> (fields, now). fields: what differs from the store (`state` and its fields; `fact` = date and text of the history
entry of a write; `idle` = no task of an in_work card is live). now: [{"key": ...}] for the page, no page text: at most one
line (live, returned, held_landed, rejected, not_landed, left, accepted), then the doubts (named, waits_closed, main_unread).
Every doubt leaves the card where it is: a wrong `done` hides work."""
import datetime
import re

import journal
import words

ANY_ID = r"(?:%s|%s)" % (journal.id_form("L"), journal.id_form("t"))
ID_RE = re.compile(r"(?<![\w/-])%s(?![\w/-])" % ANY_ID)  # whole, as worklist.whole_id: L-70 is not in L-701 or w/t-70
CARD = journal.id_form("L")
DONE_RE = re.compile(r"^done:[ \t]*(%s(?:[ \t]*,[ \t]*%s)*)[ \t\r]*$" % (CARD, CARD), re.M)
MADE_BY_FACTS = "by the facts: "
STARTS = ("builder", "designer")  # their launch puts a card in work; a critic's or a scout's only says who is at it
MAIN, TRUNK = "refs/remotes/origin/main", "refs/heads/main"


def stamp(seconds):
    """A commit's time as the stored text, so that every date here compares as text."""
    return datetime.datetime.fromtimestamp(seconds, datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def commit(sha, at, merge, message, paths=None):
    """One commit of main as judge reads it; paths None = not asked of git."""
    done = {p.strip() for line in DONE_RE.findall(message) for p in line.split(",")}
    return {"sha": sha, "at": at, "merge": merge, "ids": set(ID_RE.findall(message)), "done": done, "paths": paths}


def texts(value):
    """The strings of a journal field that is a list; another shape is no fact."""
    return [x for x in value if isinstance(x, str)] if isinstance(value, list) else []


def take_verdict(t, ts, session, o):
    """An accept or a reject onto the task. A second accept that found no branch keeps the head of the first, unless a launch came
    between: that round's work is not in it. A bare accept after a reject says the last word again, at its own time."""
    before, t["verdict"] = t["verdict"][1], (ts, o["event"])
    if o["event"] == "reject":
        t["head"] = ""
        return
    done, left = texts(o.get("done")), o.get("left") if isinstance(o.get("left"), str) else ""
    if before == "reject" and not (done or left) and t["words"]:
        done, left = t["words"][-1][1:3]
    kept = "" if any(x[0] > t["accepted"] for x in t["launches"]) else t["head"]
    t["accepted"], t["head"] = ts, str(o.get("head") or "") or kept
    if done or left:
        t["words"].append((ts, done, left, session))


def task_of(task, lines, state):
    """One task from its own journal lines. While its newest verdict is a reject, its accept and its word say nothing."""
    t = {"id": task, "card": journal.task_card(lines, task), "live": state if state in ("open", "pending") else "", "owns": [],
         "builder": False, "launches": [], "words": [], "head": "", "verdict": ("", ""), "accepted": "", "returned": "", "prepared": ""}
    for e in lines:
        o = e[4]
        ts, event = str(o.get("ts", "")), o.get("event")
        if event == "dispatch":
            m = journal.ROLE_NOTE.match(str(o.get("note") or ""))
            t["launches"].append((ts, e[1][:-6], m.group(1) if m else ""))
            t["builder"] |= bool(m) and m.group(1) == "builder"
        elif event == "prepare":
            t["prepared"], t["owns"] = ts, t["owns"] + texts(o.get("owns"))
            t["builder"] |= o.get("role") == "builder"
        elif event == "return":
            t["returned"] = ts
        elif event in journal.CLOSING:
            take_verdict(t, ts, e[1][:-6], o)
    if t["verdict"][1] == "reject":
        t["words"], t["accepted"] = [], ""
    times = [x[0] for x in t["launches"]] or [t["prepared"]]
    t["first"], t["last"] = min(times), max(times)
    return t


def collect(entries):
    """{card: [task]} in one pass over a loaded journal: the card's own tasks and those whose accept names it in `done`."""
    of = {}
    for e in entries:
        task = (e[4] or {}).get("task")
        if task:
            of.setdefault(task, []).append(e)
    states, cards = journal.states(entries), {}
    for task, lines in of.items():
        t = task_of(task, lines, states.get(task, ""))
        for card in ({t["card"]} | {c for w in t["words"] for c in w[1]}) - {""}:
            cards.setdefault(card, []).append(t)
    return cards


def newest_word(rid, tasks):
    """The newest accept that names the card in `done`, or says `left` for a task whose card it is; else None."""
    said = [{"at": at, "kind": "done" if rid in done else "left", "left": left, "by": by, "task": t}
            for t in tasks for at, done, left, by in t["words"] if rid in done or (left and t["card"] == rid)]
    return max(said, key=lambda w: w["at"], default=None)


def by_facts(entry):
    """A history entry worklist.settle wrote; the facts give these two states only."""
    return entry.get("to") in ("in_work", "done") and str(entry.get("note", "")).startswith(MADE_BY_FACTS)


def later_than_said(rec):
    """ts -> True when the event is later than the last change of the state by a person or a session. An entry written from the
    facts is no such change: a card judges the same before and after it is settled."""
    at = max((str(h.get("date", "")) for h in rec.get("history", []) if h.get("from") != h.get("to") and "field" not in h
              and not by_facts(h)), default=str(rec.get("created", "")))
    return lambda ts: ts > at


def newest_entry(rec):
    return max((str(h.get("date", "")) for h in rec.get("history", [])), default=str(rec.get("created", "")))


def record_path(path):
    import dispatch  # late: dispatch.py imports worklist.py, which imports this module
    return path.startswith(dispatch.RECORDS)


def touches(paths, owns):
    """A path of owns is among paths; the records count only for a task that owns nothing else."""
    import dispatch  # late, as record_path
    code = any(not record_path(o) for o in owns)
    return any(dispatch.related(p, o) for p in paths or [] if not (code and record_path(p)) for o in owns)


def task_landed(t, commits):
    """The commit of main that holds the task's work: its head, else (a rebuilt branch) the newest non-merge commit after its
    newest launch that names it and touches its owns; None when neither. A head made before the first launch is the base the
    branch was cut from and holds nothing of the task."""
    head = next((c for c in commits if c["sha"] == t["head"] and c["at"] > t["first"]), None)
    return head or max((c for c in commits if not c["merge"] and c["at"] > t["last"] and t["id"] in c["ids"]
                        and touches(c["paths"], t["owns"])), key=lambda c: c["at"], default=None)


def landing(word, own, later, commits):
    """The commit of the task that said `done`, once it and every builder task accepted since are landed; else None."""
    if not word or word["kind"] != "done" or commits is None:
        return None
    need = [word["task"]] + [t for t in own if t["builder"] and t["accepted"] and later(t["accepted"])]
    found = [task_landed(t, commits) for t in need]
    return found[0] if all(found) else None


def done_by(rid, own, word, landed, later, commits):
    """(commit, date, text) that finishes a card with no live task, else None: the landed `done` word, else a `done:` line."""
    if word and landed and later(word["at"]):
        return landed["sha"], max(word["at"], landed["at"]), "%s accepted, in main at %s" % (word["task"]["id"], landed["sha"][:9])
    # a newer `left`, or a newer reject of a builder's work, is a doubt on an older `done:` line
    floor = max([word["at"] if word and word["kind"] == "left" else ""]
                + [t["verdict"][0] for t in own if t["builder"] and t["verdict"][1] == "reject"])
    line = max((c for c in commits or [] if rid in c["done"] and later(c["at"]) and c["at"] > floor), key=lambda c: c["at"], default=None)
    return (line["sha"], line["at"], "`done:` line in main at %s" % line["sha"][:9]) if line else None


def state_of(rec, own, word, landed, later, commits):
    """The state fields that differ from the store of a record that is not closed or held."""
    live = any(t["live"] for t in own)
    done = None if live or rec["kind"] == "question" else done_by(rec["id"], own, word, landed, later, commits)
    if done:
        return {"state": "done", "commit": done[0], "fact": (done[1], MADE_BY_FACTS + done[2])}
    if rec["state"] == "in_work":
        return {}  # its holder stands
    launches = sorted((at, by, t["id"]) for t in own for at, by, role in t["launches"] if role in STARTS and later(at))
    if launches:
        since, by, text = launches[0][0], launches[-1][1], "%s launched" % launches[0][2]
    elif word and word["kind"] == "done" and not landed and later(word["at"]):
        since, by, text = word["at"], word["by"], "%s accepted, not in main" % word["task"]["id"]
    else:
        return {}
    return {"state": "in_work", "by": by, "since": since, "idle": not live, "fact": (since, MADE_BY_FACTS + text)}


def live_line(own):
    """The line of a card somebody is at, or whose work waits to be accepted; None with no live task."""
    running = [(max(t["launches"]), t) for t in own if t["live"] == "open" and t["launches"]]
    if running:
        (at, _, role), _ = max(running, key=lambda x: x[0])
        return {"key": "live", "role": role, "at": at}
    if any(t["live"] for t in own):
        return {"key": "returned", "at": max(t["returned"] for t in own if t["live"])}
    return None


def line_of(rec, own, word, landed, commits):
    """The one line of the face of a card with no live task as data, or None."""
    # the hold itself is younger than what it holds; a reopening before it is not
    later = later_than_said(dict(rec, history=[h for h in rec.get("history", []) if h.get("to") != "held"]))
    if rec["state"] == "held" and done_by(rec["id"], own, word, landed, later, commits):
        return {"key": "held_landed"}
    at, verdict = max((t["verdict"] for t in own), default=("", ""))
    if verdict == "reject" and (not word or at > word["at"]):
        return {"key": "rejected", "at": at}
    if word and word["kind"] == "done":
        return None if landed or commits is None else {"key": "not_landed"}
    if word:
        return {"key": "left", "at": word["at"], "left": word["left"]}
    return {"key": "accepted", "at": at} if verdict == "accept" else None


def waits_closed(rec, records, since):
    """The records the card's condition names that were closed after `since`."""
    waits = set(ID_RE.findall(str((rec.get("probe") or {}).get("action", "")))) - {rec["id"]}
    moved = {r["id"]: max((str(h.get("date", "")) for h in r.get("history", []) if h.get("from") != h.get("to")), default="")
             for r in records if r["id"] in waits and r["state"] in words.CLOSED}
    return [{"key": "waits_closed", "id": i} for i, at in moved.items() if at > since]


def doubts(rec, commits, records):
    """What is not confirmed, each newer than the card's newest history entry, so one `set` of any kind clears it."""
    since = newest_entry(rec)
    named = max((c["at"] for c in commits or [] if not c["merge"] and c["at"] > since and rec["id"] in c["ids"] - c["done"]
                 and any(not (record_path(p) or p.startswith("logs/")) for p in c["paths"] or [])), default=None)
    return ([{"key": "named", "at": named}] if named else []) + waits_closed(rec, records, since) + (
        [{"key": "main_unread"}] if commits is None else [])


def judge(rec, tasks, commits, records):
    """(fields, now) of one record; tasks = collect()'s of its id, commits None = main could not be read."""
    if rec["state"] in words.CLOSED:
        return {}, []
    own = [t for t in tasks if t["card"] == rec["id"]]
    word, later = newest_word(rec["id"], tasks), later_than_said(rec)
    # a held card asks whether the work landed at all: the hold is younger than the word it is judged by
    landed = landing(word, own, later, commits)
    fields = {} if rec["state"] == "held" else state_of(rec, own, word, landed, later, commits)
    if fields.get("state") == "done":
        return fields, []
    line = live_line(own) or line_of(rec, own, word, landed, commits)
    return fields, ([line] if line else []) + doubts(rec, commits, records)


def mainline(root, since, timeout=30):
    """(commits of origin/main, or main where that ref is absent, since the day `since`; "") or (None, why): git absent or
    failing, or a shallow clone, whose missing history would read as `not landed`. journal.git_rc drops every GIT_*."""
    rc, out, why = journal.git_rc(root, ["rev-parse", "--is-shallow-repository", "--verify", "-q", MAIN], timeout, ok=(0, 1))
    if rc is None:
        return None, why
    if out.split()[:1] != ["false"]:
        return None, "shallow clone"
    out, why = journal.git_text(root, ["log", "-z", "--no-show-signature", "--no-color", "--encoding=UTF-8", "--since=%sT00:00:00Z" % since,
                                       "--format=%H%x1f%ct%x1f%P%x1f%B", MAIN if rc == 0 else TRUNK, "--"], timeout)
    if out is None:
        return None, why
    rows = (r.split("\x1f", 3) for r in out.split("\0") if r)  # NUL: the one character a message cannot hold
    return [commit(sha, stamp(int(at)), " " in parents, message) for sha, at, parents, message in rows], ""


def add_paths(root, commits, timeout=30):
    """Set the touched paths of these commits by one git call; "" or why. The flags pin what a person's git config changes."""
    if not commits:
        return ""
    out, why = journal.git_text(root, ["show", "--no-show-signature", "--no-color", "--no-relative", "--no-renames",
                                       "--ignore-submodules=none", "--name-only", "-z", "--format=%x1e%H%x1f"]
                                + [c["sha"][:20] for c in commits], timeout)
    if out is None:
        return why
    paths = {sha: [n.strip("\n") for n in names.split("\0") if n.strip("\n")]
             for sha, _, names in (part.partition("\x1f") for part in out.split("\x1e") if part)}
    for c in commits:
        c["paths"] = paths.get(c["sha"], [])
    return ""


def wanted(recs, cards, commits):
    """The commits whose paths a judgement of recs reads: those that name a card after its newest history entry, or a task of
    a card after that task's newest launch."""
    after = {}
    for r in recs:
        after[r["id"]] = newest_entry(r)
        after.update({t["id"]: t["last"] for t in cards.get(r["id"], [])})
    return [c for c in commits if not c["merge"] and any(c["at"] > after[i] for i in c["ids"] if i in after)]


def judge_all(root, recs, records, loaded=None, timeout=30):
    """{id: (fields, now)} of recs: one journal read (none with `loaded`), one log and at most one show. A card with a condition is
    judged again beside the cards the facts finished: the store does not say that they are closed."""
    if not recs:
        return {}
    cards = collect((loaded or journal.load(root))[0])
    commits, _ = mainline(root, min(str(r["created"])[:10] for r in recs), timeout)
    if commits is not None and add_paths(root, wanted(recs, cards, commits), timeout):
        commits = None
    out = {r["id"]: judge(r, cards.get(r["id"], []), commits, records) for r in recs}
    ended = [dict(r, state="done", history=[{"from": r["state"], "to": "done", "date": out[r["id"]][0]["fact"][0]}])
             for r in recs if out[r["id"]][0].get("state") == "done"]
    out.update({r["id"]: judge(r, cards.get(r["id"], []), commits, records + ended) for r in recs if ended and r.get("probe")})
    return out
