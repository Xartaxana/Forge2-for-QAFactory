# card: B11
"""A card's state from the facts, computed where it is read: the journal's lines of the tasks that move it and the commits of
main. No write and no read of a store here (worklist.py read_now and writable apply what judge says): on 28.12.2026 a card
whose work was launched still stood on the board as an idea, because a state moved only when somebody typed it.

judge -> (fields, now). fields: what differs from the store (`state` and its fields; `fact` = date and text of the history
entry of a write; `idle` = no task of an in_work card is live). now: [{"key": ...}] for the page, no page text: at most one
line (live, returned, held_landed, rejected, not_landed, left, accepted, waits_for with `who`),
then what is not confirmed (named, waits_closed, main_unread).

The rule, instead of a list of orders of events (three reviews each found one more order with a wrong `done`): `evidence` says
that a card is finished, `doubts` that it is not, `task_landed` that a task's work is in main. A card is done when its newest
evidence is newer than every doubt and all its accepted work is in main; `weigh` compares once, the state and the line ask it.
What is not known leaves the card where it is: a wrong `done` hides work."""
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
ASIDE = ("critic", "scout")  # their launch is no round of the work, and a task of theirs alone has nothing of its own to land
PATHS_A_CALL = 1000  # commits one `git show` is asked of: 5,000 ids are over the command line of Windows, and no history was read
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


def take_accept(t, ts, by, o):
    """An accept onto the task. One that found no head keeps the head before it, unless a round or a reject came between: that work
    is not in it."""
    head = o.get("head") if isinstance(o.get("head"), str) else ""
    if head or t["accepts"] and max(t["rounds"] + t["rejects"], default="") >= t["accepts"][-1]["at"]:
        t["head"], t["head_at"] = head, ts if head else ""
    t["accepts"].append({"at": ts, "by": by, "done": texts(o.get("done")), "left": o.get("left") if isinstance(o.get("left"), str) else ""})


def task_of(task, lines, state=""):
    """One task from its own journal lines. floor: a commit that names the task holds its accepted work only when it is younger."""
    t = {"id": task, "card": journal.task_card(lines, task), "live": state if state in ("open", "pending") else "", "owns": [],
         "launches": [], "rounds": [], "rejects": [], "accepts": [], "accepted": False, "head": "", "head_at": "", "returned": ""}
    roles = set()
    for e in lines:
        o, by = e[4], e[1][:-6]
        ts, event = str(o.get("ts", "")), o.get("event")
        if event == "dispatch":
            m = journal.ROLE_NOTE.match(str(o.get("note") or ""))
            role = m.group(1) if m else ""
            roles.add(role)
            t["launches"].append((ts, by, role))
            t["rounds"] += [] if role in ASIDE else [ts]
        elif event == "prepare":
            roles.add(str(o.get("role") or ""))
            t["owns"] += texts(o.get("owns"))
        elif event == "return":
            t["returned"] = ts
        elif event == "reject":
            t["rejects"].append(ts)
            t["accepted"] = False
        elif event == "accept":
            take_accept(t, ts, by, o)
            t["accepted"] = True
    t["builder"] = "builder" in roles
    t["work"] = not roles or not roles <= set(ASIDE)  # a task of unknown role has work of its own to land
    t["floor"] = max(t["rounds"] + t["rejects"] + [t["head_at"]])
    return t


def collect(entries):
    """{card: [task]} in one pass over a loaded journal. The tasks of a card are those it is the card of and those an accept of
    which names it in `done`, though a reject came after: the reject took that word back."""
    of = {}
    for e in entries:
        task = (e[4] or {}).get("task")
        if task:
            of.setdefault(task, []).append(e)
    states, cards = journal.states(entries), {}
    for task, lines in of.items():
        t = task_of(task, lines, states.get(task, ""))
        for card in ({t["card"]} | {c for a in t["accepts"] for c in a["done"]}) - {""}:
            cards.setdefault(card, []).append(t)
    return cards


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


def task_landed(t, builders, commits):
    """The commit of main that holds the task's accepted work, else None: its head, or (a rebuilt branch) the newest non-merge
    commit above its floor that names it and touches its owns. A critic's or a scout's task has nothing of its own: it is landed
    with the accepted `builders` of the card, when there are any."""
    if not t["work"]:
        found = [task_landed(b, [], commits) for b in builders]
        return max(found, key=lambda c: c["at"]) if found and all(found) else None
    head = next((c for c in commits if c["sha"] == t["head"]), None)
    return head or max((c for c in commits if not c["merge"] and c["at"] > t["floor"] and t["id"] in c["ids"]
                        and touches(c["paths"], t["owns"])), key=lambda c: c["at"], default=None)


def word_on(rid, t, accept):
    """What an accept says of the card: `left` (about the task's own card alone), `done` or ""."""
    return "left" if accept["left"] and t["card"] == rid else "done" if rid in accept["done"] else ""


def evidence(rid, tasks, commits):
    """What says that the card is finished, as (time, task, session, commit): an accept that names it in `done`, a `done:` line."""
    return ([(a["at"], t, a["by"], None) for t in tasks for a in t["accepts"] if word_on(rid, t, a) == "done"]
            + [(c["at"], None, "", c) for c in commits or [] if rid in c["done"]])


def doubts(rid, tasks):
    """What says that it is not, as (time, line of the face or None): a round, a reject of a work task, an accept with `left`."""
    return ([(at, None) for t in tasks for at in t["rounds"]]
            + [(at, {"key": "rejected", "at": at}) for t in tasks if t["work"] for at in t["rejects"]]
            + [(a["at"], {"key": "left", "at": a["at"], "left": a["left"]}) for t in tasks for a in t["accepts"]
               if word_on(rid, t, a) == "left"])


def weigh(rid, tasks, commits):
    """The one comparison. at, task, by: of the newest evidence, "" and None without any; missing: accepted work of the card, or
    of the task of that evidence, is not found in main; commit: what landed that evidence; beaten: a doubt is as new or newer."""
    found, against = evidence(rid, tasks, commits), doubts(rid, tasks)
    at = max((e[0] for e in found), default="")
    newest = sorted((e for e in found if e[0] == at), key=lambda e: e[1] is None)  # in one second an accept, which has to land, before a line
    builders = [t for t in tasks if t["builder"] and t["accepted"]]
    landed = {t["id"]: task_landed(t, builders, commits or []) for t in builders + [e[1] for e in newest if e[1]]}
    _, task, by, line = newest[0] if newest else ("", None, "", None)
    return {"at": at, "task": task, "by": by, "missing": commits is None or not all(landed.values()), "against": against,
            "commit": landed[task["id"]] if task else line, "beaten": any(d[0] >= at for d in against)}


def finished(rec, tasks, case, later):
    """The card is done by the facts later than its last change of state."""
    return bool(case["at"] and later(case["at"]) and not case["beaten"] and not case["missing"] and rec["kind"] != "question"
                and not any(t["live"] for t in tasks))


def state_of(rec, tasks, case, later):
    """The state fields that differ from the store of a record that is not closed or held."""
    if finished(rec, tasks, case, later):
        sha, task = case["commit"]["sha"], case["task"]
        text = "%s accepted, in main at %s" % (task["id"], sha[:9]) if task else "`done:` line in main at %s" % sha[:9]
        return {"state": "done", "commit": sha, "fact": (max(case["at"], case["commit"]["at"]), MADE_BY_FACTS + text)}
    if rec["state"] == "in_work":
        return {}  # its holder stands
    launches = sorted((at, by, t["id"]) for t in tasks for at, by, role in t["launches"] if role in STARTS and later(at))
    if launches:
        since, by, text = launches[0][0], launches[-1][1], "%s launched" % launches[0][2]
    elif case["task"] and case["missing"] and later(case["at"]):
        since, by, text = case["at"], case["by"], "%s accepted, not in main" % case["task"]["id"]
    else:
        return {}
    return {"state": "in_work", "by": by, "since": since, "idle": not any(t["live"] for t in tasks), "fact": (since, MADE_BY_FACTS + text)}


def live_line(tasks):
    """The line of a card somebody is at, or whose work waits to be accepted; None with no live task."""
    running = [(max(t["launches"]), t) for t in tasks if t["live"] == "open" and t["launches"]]
    if running:
        (at, _, role), _ = max(running, key=lambda x: x[0])
        return {"key": "live", "role": role, "at": at}
    if any(t["live"] for t in tasks):
        return {"key": "returned", "at": max(t["returned"] for t in tasks if t["live"])}
    return None


def bare_accepts(rid, tasks):
    """The times of the accepts that say nothing of the card and owed a word: a round or a reject of the task is not older than
    the newest word on the card before the accept."""
    accepts, out = [(a["at"], word_on(rid, t, a), t) for t in tasks for a in t["accepts"]], []
    for at, word, t in accepts:
        since = max((x for x, said, _ in accepts if said and x < at), default="")
        if not word and any(x >= since for x in t["rounds"] + t["rejects"]):
            out.append(at)
    return out


def line_of(rec, tasks, case, commits):
    """The one line of the face of a card with no live task, or None: the newest of a doubt with a line, the evidence and a bare
    accept; in one second in this order."""
    # the hold itself is younger than what it holds; a reopening before it is not
    later = later_than_said(dict(rec, history=[h for h in rec.get("history", []) if h.get("to") != "held"]))
    if rec["state"] == "held" and finished(rec, tasks, case, later):
        return {"key": "held_landed"}
    lines = [(at, 2, line) for at, line in case["against"] if line]
    lines += [(case["at"], 1, {"key": "not_landed"} if case["missing"] and commits is not None else None)] if case["at"] else []
    lines += [(at, 0, {"key": "accepted", "at": at}) for at in bare_accepts(rec["id"], tasks)]
    return max(lines, key=lambda x: x[:2], default=(None,))[-1]


def waits_for(rec, state):
    """The line of an open card that is somebody else's and holds no condition: without it the card looks like one nobody took."""
    if state != "open" or rec.get("for") not in ("architect", "owner") or rec.get("probe") or rec.get("redecide"):
        return None
    return {"key": "waits_for", "who": rec["for"]}


def waits_closed(rec, records, since):
    """The records the card's condition names that were closed after `since`."""
    waits = set(ID_RE.findall(str((rec.get("probe") or {}).get("action", "")))) - {rec["id"]}
    moved = {r["id"]: max((str(h.get("date", "")) for h in r.get("history", []) if h.get("from") != h.get("to")), default="")
             for r in records if r["id"] in waits and r["state"] in words.CLOSED}
    return [{"key": "waits_closed", "id": i} for i, at in moved.items() if at > since]


def unconfirmed(rec, commits, records):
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
    case = weigh(rec["id"], tasks, commits)
    fields = {} if rec["state"] == "held" else state_of(rec, tasks, case, later_than_said(rec))
    if fields.get("state") == "done":
        return fields, []
    line = live_line(tasks) or line_of(rec, tasks, case, commits) or waits_for(rec, fields.get("state", rec["state"]))
    return fields, ([line] if line else []) + unconfirmed(rec, commits, records)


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
    """Set the touched paths of these commits, PATHS_A_CALL of them in one git call; "" or why, and then some have none. The flags
    pin what a person's git config changes."""
    for i in range(0, len(commits), PATHS_A_CALL):
        part = commits[i:i + PATHS_A_CALL]
        out, why = journal.git_text(root, ["show", "--no-show-signature", "--no-color", "--no-relative", "--no-renames",
                                           "--ignore-submodules=none", "--name-only", "-z", "--format=%x1e%H%x1f"]
                                    + [c["sha"][:20] for c in part], timeout)
        if out is None:
            return why
        paths = {sha: [n.strip("\n") for n in names.split("\0") if n.strip("\n")]
                 for sha, _, names in (x.partition("\x1f") for x in out.split("\x1e") if x)}
        for c in part:
            c["paths"] = paths.get(c["sha"], [])
    return ""


def wanted(recs, cards, commits):
    """The commits whose paths a judgement of recs reads: those that name a card after its newest history entry, or an accepted
    task of a card, with work of its own, above that task's floor."""
    after = {}
    for r in recs:
        after[r["id"]] = newest_entry(r)
        after.update({t["id"]: t["floor"] for t in cards.get(r["id"], []) if t["work"] and t["accepts"]})
    return [c for c in commits if not c["merge"] and any(c["at"] > after[i] for i in c["ids"] if i in after)]


def judge_all(root, recs, records, loaded=None, timeout=30):
    """{id: (fields, now)} of recs: one journal read (none with `loaded`), one log and the shows of add_paths. A card with a condition is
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
