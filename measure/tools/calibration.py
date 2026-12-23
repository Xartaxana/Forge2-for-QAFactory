# card: L-585NRG
"""The weekly reading's counts (forge/calibration.md): the one kept tool in place of the five scripts of reading 2.

calibration.py [--root D] --since <ISO time> [journal|rejects|git|transcripts|all]
journal      window sizes; rows 6, 18, K5, K6, K8, K11; refusals, causes, escalations, dispatches by role
rejects      row 3: trails of tasks rejected twice, the mark of each second reject, spec rejects by role (L-460WAS)
git          rows 2 and 8 from origin/main
transcripts  rows 4, 5, 18(e), 34 per session: this host's transcript, else the line its retro file holds (retro.py)
A task is judged when it has a journal line in the window; all its lines are then read. Counts only, never a person's text."""
import argparse
import collections
import os
import re
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
sys.path.insert(0, os.path.join(ROOT, "forge", "tools"))
import band  # noqa: E402  (the one transcript road)
import dispatch  # noqa: E402
import journal  # noqa: E402
import retro  # noqa: E402  (the one home of the transcript counts)

Counter = collections.Counter
NOT_A_TRY = ("phantom", "dead session", "launch failed")  # a reject of these, or of cause tooling, judged no attempt
MOVES = ("dispatch", "escalated", "accept", "reject")
ROLE = re.compile(r"role:(\w+)")
CODE_ROOTS = ("forge/tools/", "forge/hooks/", "factory/", "measure/tools/")
NAMED = re.compile(r"\bt-\d+|\b[LWD]-\d+|\b[A-Z]\d+-\d+|review|critic|#\d+")
KINDS = (("the Lead's own ruling or edit between attempts", r"Lead's|ruling|my edges|the Lead edits|ruled"),
         ("second homes or siblings the statement did not list", r"second home|two homes|restate|sibling|twice"),
         ("owns too narrow, piece boundary, readers", r"owns|piece|still read|caller"),
         ("a word or decision that arrived after the draft", r"after the draft|after dispatch|arrived|before GQ|under the draft|superseded"),
         ("a base-judged CI job missing from the DoD", r"base-judged|CI on"),
         ("project differs / free agent answers missing", r"project differs|free agent"))


def note(r):
    return str(r.get("note") or "")


def role_of(r):
    m = ROLE.search(note(r))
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
    return next((x["event"] for x in after if x.get("event") in MOVES), None)


def mark(rows, second):
    if note(second).startswith("converging"):
        return "converging"
    if "last round" in note(second):
        return "last round"
    return "escalated after" if next_move(rows, second) == "escalated" else "none"


def missed(rows, counted):
    """A second reject in a row with no converging mark, or a third, whose next move is not `escalated`."""
    streak = 0
    for r in rows:
        if r.get("event") in ("accept", "escalated"):
            streak = 0
        elif any(r is x for x in counted):
            streak += 1
            if (streak >= 3 or streak == 2 and not note(r).startswith("converging")) and next_move(rows, r) != "escalated":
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
            out.append("R%s%s" % ((r.get("cause") or "?")[:1], "c" if note(r).startswith("converging") else ""))
    return " ".join(out)


def spec_rejects(w):
    """[(role of the dispatch the reject closed, note)] of the window's spec rejects (row 3: journal.py::scan's role)."""
    closed = {(f, n): role or "none" for t in journal.scan(w.entries).values() for f, n, _c, role in t["rej"]}
    return [(closed.get((f, n), "?"), note(o)) for ts, f, n, _raw, o in w.entries
            if o and o.get("event") == "reject" and o.get("cause") == "spec" and str(o.get("ts", "")) >= w.since]


def rejects(w):
    marks, misses, streaks = Counter(), [], 0
    for t, rs in sorted(w.tasks.items()):
        counted = tries(rs)
        if len(counted) < 2:
            continue
        streaks += 1
        if any(r["_ts"] >= w.since for r in counted):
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
    out.append("row 3: spec rejects in the window: %d %s" % (len(spec), dict(Counter(r for r, _ in spec))))
    for name, pat in KINDS:  # a keyword reading of the notes: an estimate, kinds overlap
        hit = Counter(r for r, n in spec if re.search(pat, n))
        out.append("   %3d %s %s" % (sum(hit.values()), name, dict(hit)))
    return out


def acceptances(w):
    acc = w.of("accept")
    open_ = []
    for t, rs in w.tasks.items():
        last = max((i for i, r in enumerate(rs) if r.get("event") == "dispatch"), default=None)
        if last is not None and not any(r.get("event") in ("accept", "reject") for r in rs[last + 1:]):
            open_.append("   %s %s %s %s" % (t, rs[last]["_ts"][:10], rs[last]["_s"][:8], role_of(rs[last])))
    bacc = [r for r in acc if "builder" in w.roles.get(r.get("task"), [])]
    no_wit = [r for r in bacc if not r.get("witness")]
    no_crit = [r for r in bacc if "critic" not in w.roles[r["task"]] and "critic" not in note(r)]
    out = ["row 6: tasks whose last dispatch has no accept or reject: %d" % len(open_)] + open_
    out.append("rows 6, 18: accepts: %d | on tasks with a builder dispatch: %d | of them without a stored witness: %d | with no "
               "critic dispatch on the task and no 'critic' in the note: %d" % (len(acc), len(bacc), len(no_wit), len(no_crit)))
    out += ["   no %s: %s %s %s" % (what, r["task"], r["_ts"][:10], r["_s"][:8])
            for what, rs in (("witness", no_wit), ("critic", no_crit)) for r in rs[:40]]
    scout = [r for r in acc if set(w.roles.get(r.get("task"), [])) == {"scout"}]
    nospot = [r for r in scout if not re.search(r"spot|check|verif|trail|control", note(r), re.I)]
    out.append("K11: scout-only accepts: %d | note names no spot check: %d" % (len(scout), len(nospot)))
    out += ["   %s %s" % (r["task"], r["_s"][:8]) for r in nospot[:10]]
    k8 = [r for r in acc if "fixes checked by Lead" in note(r)]
    out.append("K8: accepts with 'fixes checked by Lead': %d %s" % (len(k8), [(r.get("task"), r["_s"][:8]) for r in k8][-8:]))
    return out


def head_of(r):
    return note(r).split(":")[0]


def journal_part(w):
    out = ["window from %s | lines: %d of %d | journals: %d (sessions: %d) | tasks: %d | unreadable lines or files: %d" % (
        w.since, len(w.rows), len(w.all), len({r["_s"] for r in w.rows}), len(w.sessions), len(w.tasks), len(w.bad))]
    out += acceptances(w)
    critic = [r for r in w.of("dispatch") if role_of(r) == "critic"]
    out.append("K6: critic dispatch lines: %d | without reviewed: %d" % (len(critic), sum("reviewed:" not in note(r) for r in critic)))
    out.append("K6: one number: a dispatch line does not say whether the review is of a plan or of code")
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


def commit(w, chunk):
    """(sha, date, subject, on a mechanism path, has an axis line, has a tier line, non-test code lines, names its ground)."""
    head, rest = chunk.split("\x03", 1)
    h, d, body = head.split("\x02", 2)
    files = [l.split("\t") for l in rest.strip().split("\n") if l.count("\t") == 2]
    mech = bool(files) and not dispatch.mechanism_paths([f[2] for f in files], w.root).startswith("none")
    code = sum(int(f[0]) + int(f[1]) for f in files
               if f[0].isdigit() and f[2].startswith(CODE_ROOTS) and "/tests/" not in f[2] and "_test." not in f[2])
    return (h, d, body.split("\n")[0][:80], mech, bool(re.search(r"^axis \d+:|^axes: not a mechanism", body, re.M)),
            bool(re.search(r"^tier:", body, re.M)), code, bool(NAMED.search(body)))


def git_part(w):
    run = subprocess.run(["git", "-C", w.root, "log", "origin/main", "--since=" + w.since, "--no-merges", "--numstat",
                          "--format=%x01%h%x02%ad%x02%B%x03", "--date=short"], capture_output=True, text=True, encoding="utf-8")
    if run.returncode:
        return ["rows 2, 8: unmeasured, git log failed: %s" % run.stderr.strip()[:200]]
    all_ = [commit(w, c) for c in run.stdout.split("\x01")[1:]]
    mech = [c for c in all_ if c[3]]
    big = [c for c in all_ if c[6] > 100]
    out = ["non-merge commits on origin/main since %s: %d" % (w.since, len(all_)),
           "row 8: on mechanism paths: %d | no axis line: %d | no tier line: %d" % (
               len(mech), sum(not c[4] for c in mech), sum(not c[5] for c in mech))]
    out += ["   %s %s axis:%s tier:%s %s" % (c[0], c[1], "y" if c[4] else "-", "y" if c[5] else "-", c[2])
            for c in mech if not (c[4] and c[5])][:60]
    out.append("row 2: over 100 non-test code lines: %d | message names a task, card, review or PR: %d"
               % (len(big), sum(c[7] for c in big)))
    return out + ["   %s %s %d lines named:%s %s" % (c[0], c[1], c[6], "y" if c[7] else "-", c[2]) for c in big[:40]]


def session_tx(w, sid):
    """(where from, counter) of one session."""
    paths = band.transcripts(sid)
    if paths:
        return "transcript here, %d subagents" % (len(paths) - 1), retro.session_counts_tx(paths, (w.since, "9999"))
    path = retro.retro_path(w.root, sid)
    block = retro.counts_lines(retro.read(path)) if os.path.exists(path) else None
    stored = retro.stored_counts(block or [])
    return ("retro file (its own window)" if stored else "none: no transcript here, no stored line"), stored


def transcripts_part(w):
    out = []
    for sid in w.sessions:
        source, c = session_tx(w, sid)
        out.append("== %s: %s" % (sid[:8], source))
        out += ["   " + line for line in retro.tx_count_lines(c)]
    return out or ["no session in the window"]


PARTS = {"journal": journal_part, "rejects": rejects, "git": git_part, "transcripts": transcripts_part}


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--root", default=ROOT)
    ap.add_argument("--since", required=True, help="ISO time, e.g. 2026-12-15T15:04:21Z")
    ap.add_argument("part", nargs="?", default="all", choices=list(PARTS) + ["all"])
    a = ap.parse_args(argv)
    if not re.fullmatch(r"\d{4}-\d\d-\d\d(T[\d:]+Z?)?", a.since):
        print("refused: --since is an ISO time, e.g. 2026-12-15T15:04:21Z")
        return 2
    w = Window(a.root, a.since)
    for name, part in PARTS.items():
        if a.part in (name, "all"):
            print("\n".join(part(w)))
    return 0


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    sys.exit(main())
