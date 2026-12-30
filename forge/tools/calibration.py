# card: L-585NRG
"""The weekly reading's counts (forge/calibration.md): the one kept tool in place of the five scripts of reading 2.

calibration.py [--root D] --since <ISO time> [journal|rejects|git|transcripts|priority|all]
journal      window sizes; rows 6, 18, K5, K6, K8, K11; refusals, causes, escalations, dispatches by role
rejects      row 3: trails of tasks rejected twice, the mark of each second reject, spec rejects by role (L-460WAS)
git          rows 2 and 8 from origin/main
transcripts  rows 4, 5, 18(e), 34 per session: this host's transcript, else the line its retro file holds (retro.py)
priority     row PR1: her moves of agents' priorities and the agents' spread, from forge/worklist.yaml
K6 is one number: a dispatch line does not say whether the review is of a plan or of code. A date-only --since is its 00:00Z.
A task is judged when it has a journal line in the window; all its lines are then read. Counts only, never a person's text."""
import argparse
import collections
import os
import re
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
import band  # the one transcript road
import dispatch
import journal
import project
import retro  # the one home of the transcript counts
import worklist  # the one reader of the work list

Counter = collections.Counter
NOT_A_TRY = ("phantom", "dead session", "launch failed")  # a reject of these, or of cause tooling, judged no attempt
MOVES = ("escalated", "accept", "reject")  # not dispatch: the Lead often writes `escalated` just after the redispatch (F2)
NAMED = re.compile(r"\bt-\d+|\b[LWD]-\d+|\b[A-Z]\d+-\d+|review|critic|#\d+")

def note(r):
    return str(r.get("note") or "")


def role_of(r):
    m = journal.ROLE_NOTE.match(note(r))
    return m.group(1) if m else "?"


class Window:
    """The journals through journal.load: rows of the window, every line of each task that has one there, and its roles."""

    def __init__(self, root, since):
        self.root, self.since = root, since
        self.entries, self.bad, found = journal.load(root)
        self.all = [dict(o, _s=f[:-6], _ts=str(o.get("ts", ""))) for _t, f, _n, _raw, o in self.entries if o]
        self.rows = [r for r in self.all if r["_ts"] >= since]
        live = {r.get("task") for r in self.rows} - {None, ""}
        self.tasks = collections.defaultdict(list)
        for r in self.all:
            if r.get("task") in live:
                self.tasks[r["task"]].append(r)
        self.roles = {t: [role_of(r) for r in rs if r.get("event") == "dispatch"] for t, rs in self.tasks.items()}
        self.sessions = sorted({r["_s"] for r in self.rows} - {retro.GIT[:-6]})

    def of(self, event):
        return [r for r in self.rows if r.get("event") == event]


def tries(rows):
    return [r for r in rows if r.get("event") == "reject" and r.get("cause") != "tooling" and not any(s in note(r) for s in NOT_A_TRY)]


def next_move(rows, r):
    after = rows[next(i for i, x in enumerate(rows) if x is r) + 1:]
    attempts = tries(after)  # a reject that is no attempt (tooling, a phantom) is no move either
    return next((x["event"] for x in after if x.get("event") in MOVES and (x["event"] != "reject" or any(x is t for t in attempts))), None)


def mark(rows, second):
    text = note(second).lstrip().lower()  # case and leading space as journal.vet_reject; older notes hold `last round` inside
    promised = journal.escalating(note(second))
    if text.startswith("converging"):
        return "converging"
    if "last round" in text and not promised:
        return "last round"
    if next_move(rows, second) == "escalated":
        return "escalated after"
    return "escalating:" if promised else "none"  # a promise with no `escalated` line after it


def missed(rows, counted):
    """A second reject in a row with no mark, or a third, with no `escalated` before the next accept or reject."""
    streak = 0
    for r in rows:
        if r.get("event") in ("accept", "escalated"):
            streak = 0
        elif any(r is x for x in counted):
            streak += 1
            if streak >= 3 and next_move(rows, r) != "escalated" or streak == 2 and mark(rows, r) in ("none", "escalating:"):
                return True
    return False


def trail(rows):
    out = []
    for r in rows:
        ev = r.get("event")
        if ev == "dispatch":
            out.append("D" + role_of(r)[0])
        elif ev == "accept":
            out.append("A")
        elif ev == "escalated":
            out.append("E" + note(r)[:1])
        elif ev == "reject":
            out.append("R%s%s" % ((r.get("cause") or "?")[:1], "c" if note(r).lstrip().lower().startswith("converging") else ""))
    return " ".join(out)


def spec_rejects(w):
    """The roles of the dispatches the window's spec rejects closed (row 3: journal.py::scan's role)."""
    closed = {(f, n): role or "none" for t in journal.scan(w.entries).values() for f, n, _c, role in t["rej"]}
    return [closed.get((f, n), "?") for ts, f, n, _raw, o in w.entries
            if o and o.get("event") == "reject" and o.get("cause") == "spec" and str(o.get("ts", "")) >= w.since]


def rejects(w):
    marks, misses, streaks = Counter(), [], 0
    for t, rs in sorted(w.tasks.items()):
        counted = tries(rs)
        if len(counted) < 2:
            continue
        streaks += 1
        if counted[1]["_ts"] >= w.since:
            marks[mark(rs, counted[1])] += 1
        if missed(rs, counted):
            misses.append("   %s %s %s %s" % (t, rs[-1]["_s"][:8], rs[-1]["_ts"][:10], trail(rs)))
    esc = [t for t, rs in w.tasks.items() if any(r.get("event") == "escalated" for r in rs) and not tries(rs)]
    spec = spec_rejects(w)
    out = ["row 3: tasks with rejects: %d" % sum(any(r.get("event") == "reject" for r in rs) for rs in w.tasks.values()),
           "row 3: tasks with two or more non-tooling rejects: %d | second reject in the window: %d %s"
           % (streaks, sum(marks.values()), dict(marks)),
           "row 3: a second or third reject with no `escalated` next: %d" % len(misses)] + misses
    out.append("row 3: escalated with no reject trail: %d %s" % (len(esc), sorted(esc)[:12]))
    out.append("row 3: spec rejects in the window: %d %s" % (len(spec), dict(Counter(spec))))
    return out


VERDICT_DIRS = ("forge/specs/reviews", "forge/archive/reviews")


def names_verdict(root, text):
    """Does a word of an accept note name, by path or bare, an .md file that stands in one of VERDICT_DIRS. A wrong no lists the
    accept to be read by hand; a wrong yes would hide one. Not told apart: a plan's review or a Lead's walk kept in the same folder."""
    for word in re.split(r"[\s,;()\[\]<>`'\"=]+", text.replace(chr(92), "/")):
        word = re.sub(r"(#.*|:\d+)?[.:!?]*$", "", word)
        name = word.rsplit("/", 1)[-1]
        if name.endswith(".md") and ("/" not in word or "reviews/" in word) and any(
                os.path.isfile(os.path.join(root, d, name)) for d in VERDICT_DIRS):
            return True
    return False


def acceptances(w):
    acc = w.of("accept")
    open_ = []
    for t, rs in w.tasks.items():
        last = max((i for i, r in enumerate(rs) if r.get("event") == "dispatch"), default=None)
        if last is not None and not any(r.get("event") in ("accept", "reject") for r in rs[last + 1:]):
            open_.append("   %s %s %s %s" % (t, rs[last]["_ts"][:10], rs[last]["_s"][:8], role_of(rs[last])))
    bacc = [r for r in acc if "builder" in w.roles.get(r.get("task"), [])]
    no_wit = [r for r in bacc if not r.get("witness")]
    no_crit = [r for r in bacc if "critic" not in w.roles[r["task"]] and "critic" not in note(r) and not names_verdict(w.root, note(r))]
    out = ["row 6: tasks whose last dispatch has no accept or reject: %d" % len(open_)] + open_
    out.append("rows 6, 18: accepts: %d | on tasks with a builder dispatch: %d | of them without a stored witness: %d | with no "
               "critic dispatch on the task and no 'critic' or verdict file in the note (a critic that ran under its own task id: name it in the "
               "accept note): %d" % (len(acc), len(bacc), len(no_wit), len(no_crit)))
    out += ["   no %s: %s %s %s" % (what, r["task"], r["_ts"][:10], r["_s"][:8])
            for what, rs in (("witness", no_wit), ("critic", no_crit)) for r in rs[:40]]
    scout = [r for r in acc if set(w.roles.get(r.get("task"), [])) == {"scout"}]
    nospot = [r for r in scout if not re.search(r"spot|check|verif|trail|control", note(r), re.I)]
    out.append("K11: scout-only accepts: %d | note names no spot check: %d" % (len(scout), len(nospot)))
    out += ["   %s %s" % (r["task"], r["_s"][:8]) for r in nospot[:10]]
    k8 = [r for r in acc if re.search("fixes checked by (Lead|Architect)", note(r))]
    out.append("K8: accepts with 'fixes checked by Lead' or 'fixes checked by Architect': %d %s"
               % (len(k8), [(r.get("task"), r["_s"][:8]) for r in k8][-8:]))
    return out


def head_of(r):
    return note(r).split(":")[0]


def journal_part(w):
    out = ["window from %s | lines: %d of %d | journals: %d (sessions: %d) | tasks: %d | unreadable lines or files: %d" % (
        w.since, len(w.rows), len(w.all), len({r["_s"] for r in w.rows}), len(w.sessions), len(w.tasks), len(w.bad))]
    out += acceptances(w)
    critic = [r for r in w.of("dispatch") if role_of(r) == "critic"]
    out.append("K6: critic dispatch lines: %d | without reviewed: %d" % (len(critic), sum("reviewed:" not in note(r) for r in critic)))
    caps = Counter((r["event"], (w.roles.get(r.get("task")) or ["?"])[-1]) for r in w.rows if r.get("event") in ("cap_warning", "cut"))
    out.append("K5: cap lines by last dispatched role: %s" % dict(caps))
    out.append("refuse lines by writer: %s" % dict(Counter(str(r.get("by")) for r in w.of("refuse"))))
    out.append("defect_found: %d" % len(w.of("defect_found")))
    out.append("reject causes: %s" % dict(Counter(str(r.get("cause") or "none") for r in w.of("reject"))))
    out.append("builder rejects (cause capability|spec) / builder accepts: %d / %d" % (
        sum(r.get("cause") in ("capability", "spec") and "builder" in w.roles.get(r.get("task"), []) for r in w.of("reject")),
        sum("builder" in w.roles.get(r.get("task"), []) for r in w.of("accept"))))
    out.append("escalated by target: %s" % dict(Counter(map(head_of, w.of("escalated")))))
    out.append("dispatch_skipped by agent: %s" % dict(Counter(map(head_of, w.of("dispatch_skipped")))))
    out.append("dispatches by role: %s" % dict(Counter(map(role_of, w.of("dispatch")))))
    out.append("session_end lines: %s" % [(r["_s"][:8], r["_ts"][:10]) for r in w.of("session_end")])
    return out


def code_folders(root):
    """(folders of the code rows with the word ratchet, why row 2 cannot be counted)."""
    try:
        code = project.read(root, ("code",), out=lambda text: print(text, file=sys.stderr))["code"]
    except project.Broken as exc:
        return (), str(exc).split("\n")[0]
    folders = tuple(path + "/" for path in project.paths(code, "ratchet"))
    return folders, "" if folders else "no code row with the word ratchet"


def numstat(rest):
    """[(added, removed, path, old path)] of one commit of `git log -z --numstat`; the two paths differ for a moved file alone.
    Git writes it as an empty path and two more words, the old path and the new one: no name is read out of braces."""
    words, files = iter(rest.lstrip("\0\n").split("\0")), []
    for word in words:
        if word.count("\t") >= 2:
            added, removed, path = word.split("\t", 2)
            old = path or next(words)
            files.append((added, removed, path or next(words), old))
    return files


def commit(w, folders, h, text):
    """(sha, date, subject, on a mechanism path, has an axis line, has a tier line, non-test code lines, names its ground)."""
    d, _, text = text.partition("\x02")
    body, _, rest = text.partition("\0")  # a message holds no NUL: whatever mark it holds stays in it
    files = numstat(rest)
    mech = bool(files) and not dispatch.mechanism_paths([p for f in files for p in f[2:]], w.root).startswith("none")
    code = sum(int(f[0]) + int(f[1]) for f in files
               if f[0].isdigit() and (f[2] + "/").startswith(folders) and "/tests/" not in f[2] and "_test." not in f[2])
    return (h, d, body.split("\n")[0][:80], mech, bool(re.search(r"^axis \d+:|^axes: not a mechanism", body, re.M)),
            bool(re.search(r"^tier:", body, re.M)), code, bool(NAMED.search(body)))


def git_part(w):
    run = subprocess.run(["git", "-C", w.root, "log", "--no-show-signature", "origin/main", "--since=" + w.since, "--no-merges", "--numstat", "-z", "-M",
                          "--format=%x01%h%x02%ad%x02%B", "--date=short"], capture_output=True, text=True, encoding="utf-8", errors="replace")
    if run.returncode:
        return ["rows 2, 8: unmeasured, git log failed: %s" % run.stderr.strip()[:200]]
    folders, unmeasured = code_folders(w.root)
    parts = re.split(r"(?:\A|\0)\x01([0-9a-f]+)\x02", run.stdout)
    all_ = [commit(w, folders, h, text) for h, text in zip(parts[1::2], parts[2::2])]
    mech = [c for c in all_ if c[3]]
    big = [c for c in all_ if c[6] > 100]
    out = ["non-merge commits on origin/main since %s: %d" % (w.since, len(all_)),
           "row 8: on mechanism paths: %d | no axis line: %d | no tier line: %d%s" % (
               len(mech), sum(not c[4] for c in mech), sum(not c[5] for c in mech), dispatch.mechanism_lists(w.root, None)[2])]
    out += ["   %s %s axis:%s tier:%s %s" % (c[0], c[1], "y" if c[4] else "-", "y" if c[5] else "-", c[2])
            for c in mech if not (c[4] and c[5])][:60]
    if unmeasured:
        return out + ["row 2: unmeasured: %s" % unmeasured]
    out.append("row 2: over 100 non-test code lines: %d | message names a task, card, review or PR: %d"
               % (len(big), sum(c[7] for c in big)))
    return out + ["   %s %s %d lines named:%s %s" % (c[0], c[1], c[6], "y" if c[7] else "-", c[2]) for c in big[:40]]


def session_tx(w, sid):
    """(where from, counter) of one session."""
    paths = band.transcripts(sid)
    if paths:
        counts = retro.session_counts_tx(paths, (w.since, "9999"), retro.handle_roles(w.all))
        return "transcript here, %d subagents" % (len(paths) - 1), counts
    path = retro.retro_path(w.root, sid)
    block = retro.counts_lines(retro.read(path)) if os.path.exists(path) else None
    stored = retro.stored_counts(block or [])
    return ("retro file (its own window)" if stored else "none: no transcript here, no stored line"), stored


def transcripts_part(w):
    out = []
    for sid in w.sessions:
        source, c = session_tx(w, sid)
        out.append("== %s: %s" % (sid[:8], source))
        out += ["   " + line for line in retro.tx_count_lines(c) or (["nothing counted in the window"] if source.startswith("transcript") else [])]
    return out or ["no session in the window"]


def priority(w):
    """Row PR1. Her source is a word id or a pane time, any other is an agent's."""
    data, err = worklist.read_store(w.root)
    if err:
        return ["PR1: unmeasured: %s" % err]
    entries, agents, moves = 0, Counter(), []
    for rec in (data or {}).get("records", []):
        after_agent = False
        # by date first: a merge can reorder a record's history
        for h in sorted((h for h in rec.get("history", []) if h.get("field") == "priority"), key=lambda h: h["date"]):
            source = note(h).removeprefix("priority by ")
            hers = bool(worklist.WID_RE.fullmatch(source) or worklist.PANE_RE.fullmatch(source))
            if h["date"] >= w.since:
                entries += 1
                if not hers and h.get("to"):
                    agents[h["to"]] += 1
                elif hers and after_agent and h.get("from") != h.get("to"):
                    moves.append("%s %s->%s" % (rec["id"], h.get("from"), h.get("to")))
            after_agent = not hers
    spread = {v: agents[v] for v in sorted(agents)}  # P1, P2, P3: the first of equal counts is the most
    total = sum(spread.values())
    top = max(spread, key=spread.get, default=None)
    return ["PR1: priority entries in the window: %d | by agents: %d %s | her moves of agents' priorities: %d of %d %s | "
            "most on one value: %s" % (entries, total, spread, len(moves), total, moves,
                                       "%s %d of %d" % (top, spread[top], total) if top else "none")]


PARTS = {"journal": journal_part, "rejects": rejects, "git": git_part, "transcripts": transcripts_part, "priority": priority}


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--root", default=ROOT)
    ap.add_argument("--since", required=True, help="ISO time, e.g. 2026-12-15T15:04:21Z")
    ap.add_argument("part", nargs="?", default="all", choices=list(PARTS) + ["all"])
    a = ap.parse_args(argv)
    if not re.fullmatch(r"\d{4}-\d\d-\d\d(T[\d:]+Z)?", a.since):
        print("refused: --since is an ISO time, e.g. 2026-12-15T15:04:21Z")
        return 2
    w = Window(a.root, a.since if "T" in a.since else a.since + "T00:00:00Z")
    for name, part in PARTS.items():
        if a.part in (name, "all"):
            print("\n".join(part(w)))
    return 0


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    sys.exit(main())
