# card: L-698CWD
"""The closing check of a measuring run: what the factory recorded as asked against what the operator wrote and the judge sees.

python -B measure/tools/run_closing.py <results folder> --judge <judge's folder>|none --run <letter>=<run>=<path> [--run ...]
    [--free <letter> ...] [--judged]        (from the repository root; <path>: a stages.jsonl or the run's work folder)
Exit 0 every check green; 1 at least one `red:` line; 2 `cannot read: <path>: <why>`, no verdict. Writes nothing.
The one form of <results folder>/questions.md, beside which only blank lines and lines starting with # may stand:
| run | stage | n | question, verbatim | how sorted | file sent | asked at | answered at |
`n` is `factory 1, 2`, `factory 1 to 3` or `dead_end`, then any words with no digit; a row that gives the judge nothing ends
`n` with `(nothing for the judge)`; `file sent` is one path, or `none -- <why>`. Never green: a zero, an unread file, an
unmatched stop (forge/specs/20261230-run-closing-check-draft.md; the holes the judge found, row F10)."""
import argparse
import errno
import os
import re
import sys
from collections import Counter
from pathlib import Path

import arm

HEADER = "| run | stage | n | question, verbatim | how sorted | file sent | asked at | answered at |"
SEPARATOR = re.compile(r"\|(\s*:?-+:?\s*\|){8}")
NUMBERS = re.compile(r"(?:factory (\d+(?:, \d+| to \d+)*)|dead_end)\D*")
NOTHING = "(nothing for the judge)"
KNOWN = frozenset("start stage_start stage_session road gate gate_return check_return debt doubted ceiling knowledge_written "
                  "knowledge_dropped knowledge_staled knowledge_not_written save_note saved done".split())


def read(path):
    try:
        return path.read_text(encoding="utf-8-sig")  # PowerShell 5 writes a byte order mark
    except UnicodeDecodeError:
        raise OSError(errno.EILSEQ, "not UTF-8 text", str(path)) from None


def rows_of(path):
    if path.is_file():
        logs = [[r or {} for r in arm.log_rows(path)]]
    else:
        logs = arm.stage_logs(path)[0]
    if len(logs) != 1:
        raise OSError(errno.EINVAL, "%d requests, name one stages.jsonl" % len(logs), str(path))
    return logs[0]


def dead_name(ends, stage):
    """The name of the next dead end at a stage, the same for the log's rows and for those of questions.md."""
    ends[str(stage)] += 1
    nth = ends[str(stage)]
    return "dead_end %s" % stage + (" (%d)" % nth if nth > 1 else "")


def damaged(kind, row):
    if kind == "waiting":
        nums = row.get("open")
        return not (isinstance(nums, list) and nums and all(type(n) is int for n in nums))
    return kind == "carried" and type(row.get("n")) is not int


def walk(run, rows):
    """What one stages.jsonl records as asked (the draft, section 5): `asked` is {question: answered}."""
    asked, carried, ends, unknown = {}, set(), Counter(), Counter()
    log = {"rows": len(rows), "stops": 0, "asked": asked, "broken": [], "unknown": unknown, "notes": [], "start": None}
    closes = max((i for i, r in enumerate(rows, 1) if r.get("kind") in ("gate", "done")), default=0)
    stop = []  # the questions of the stop that is still open
    for k, row in enumerate(rows, 1):
        kind = row.get("kind")
        if not isinstance(kind, str) or damaged(kind, row):
            log["broken"].append(k)
            continue
        if kind == "start" and log["start"] is None:
            log["start"] = row
        if kind in ("waiting", "dead_end"):
            stop = row["open"] if kind == "waiting" else [dead_name(ends, row.get("stage"))]
            log["stops"] += 1
            asked.update(dict.fromkeys(stop, False))
        elif kind == "resumed":  # any other choice (`handed`: the step is given back) leaves the stop open
            if stop and (isinstance(stop[0], str) or row.get("choice") == "answered" or (row.get("choice") == "without" and k < closes)):
                asked.update(dict.fromkeys(stop, True))
                stop = []
        elif kind == "stopped":
            stop = []
        elif kind == "carried":
            carried.add(row["n"])
            log["notes"].append("%s: %d carried at %s: %s" % (run, row["n"], row.get("stage"), row.get("why")))
        elif kind == "unattended":
            log["notes"].append("%s: unattended at %s" % (run, row.get("stage")))
        elif kind not in KNOWN:
            unknown[kind] += 1
    # decided after the walk: a `carried` row stands before or after the `resumed` of its stop
    asked.update(dict.fromkeys(carried & asked.keys(), False))
    log["nobody"] = carried - asked.keys()
    return log


def numbers(cell):
    """The factory's numbers in an `n` cell ([] for a dead end), None for another form: no number is lost in silence."""
    found = NUMBERS.fullmatch(cell)
    if not found:
        return None
    out = []
    for part in found[1].split(", ") if found[1] else []:
        ends = [int(x) for x in part.split(" to ")]
        if len(ends) > 2 or (len(ends) == 2 and not ends[0] <= ends[1] <= 999):
            return None
        out.extend(range(ends[0], ends[-1] + 1))
    return out


def row_of(line, k):
    line = line.rstrip()
    cells = [c.strip() for c in line[1:-1].split("|")]
    if not (line.startswith("|") and line.endswith("|") and len(cells) == 8):
        return None
    nums = numbers(cells[2])
    if nums is None:
        return None
    sent = cells[5].strip("`").strip()
    return {"line": k, "run": cells[0], "stage": cells[1], "nums": nums, "quiet": cells[2].endswith(NOTHING), "sent": sent,
            "none": sent == "none" or sent.startswith("none "), "why": sent.startswith("none -- ") and bool(sent[8:].strip())}


def table(text):
    """(rows, numbers of the lines not of the form, whether the header is right) of one questions.md."""
    lines = text.split("\n")
    head = next((i for i, line in enumerate(lines) if line.startswith("|")), None)
    if head is None or lines[head].rstrip() != HEADER:
        return [], [1 if head is None else head + 1], False
    rows, bad = [], set()
    sep = head + 1 < len(lines) and SEPARATOR.fullmatch(lines[head + 1].rstrip())
    if not sep:
        bad.add(head + 2)
    for i, line in enumerate(lines):
        if i == head or (sep and i == head + 1) or not line.strip() or line.startswith("#"):
            continue
        row = row_of(line, i + 1) if i > head else None
        if row:
            rows.append(row)
        else:
            bad.add(i + 1)
    return rows, sorted(bad), True


def shown(questions):
    return ", ".join(map(str, sorted(questions, key=lambda q: (isinstance(q, str), q)))) or "none"


def count_line(run, log):
    asked = log["asked"]
    return "%s: %d stops, %d questions, %d answered; without an answer: %s; carried, nobody asked: %s" % (
        run, log["stops"], len(asked), sum(asked.values()), shown([q for q in asked if not asked[q]]), shown(log["nobody"]))


def held_by(rows):
    """({question: a row of it names a reply}, the questions that stand in two rows) of one run's rows."""
    held, twice, ends = {}, set(), Counter()
    for row in rows:
        for q in dict.fromkeys(row["nums"]) or [dead_name(ends, row["stage"])]:
            if q in held:
                twice.add(q)
            held[q] = held.get(q, False) or not row["none"]
    return held, twice


def check_log(run, log, lines, red):
    """R1 to R3, R13, R14: what the log and the README say of one run."""
    if not log["rows"]:
        red(run, 1, "%s: stages.jsonl has no row" % run)
    elif not log["stops"]:
        red(run, 3, "%s: no stop in stages.jsonl" % run)
    if log["broken"]:
        red(run, 2, "%s: stages.jsonl, broken line(s): %s" % (run, ", ".join(map(str, log["broken"]))))
    for kind, n in log["unknown"].items():
        red(run, 14, "%s: %d row(s) of a kind this tool does not know: %s" % (run, n, kind))
    if count_line(run, log) not in lines:
        red(run, 13, "README.md does not hold this line: %s" % count_line(run, log))


def check_rows(run, log, rows, red):
    """R5, R6, R8, R9, R16: the numbers of one run, both ways."""
    held, twice = held_by(rows)
    asked = log["asked"]
    for rid, found, text in (
            (5, asked.keys() - held.keys(), "asked, with no row in questions.md"),
            (6, held.keys() - asked.keys(), "has a row in questions.md, never asked"),
            (8, [q for q in asked if not asked[q] and held.get(q)], "closed without an answer, and its row names a reply"),
            (9, [q for q in asked if asked[q] and not held.get(q, True)], "answered, and its row says none"),
            (16, twice, "has two rows in questions.md")):
        if found:
            red(run, rid, "%s: %s: %s" % (run, text, shown(found)))


def check_reply(results, row, seen, red):
    """R7 and R15 of one row."""
    if row["why"]:  # before the path: a long reason is no file name
        return
    path = next((p for p in (results / row["sent"], Path(row["sent"])) if p.is_file()), None)
    if row["none"] or path is None or not read(path).strip():
        red(row["run"], 7, "%s: questions.md, line %d: no reply file, or an empty one: %s" % (row["run"], row["line"], row["sent"]))
    elif results.resolve() in path.resolve().parents:  # the fixed files of measure/mybooks/answers/ are shared lawfully
        if path.resolve() in seen:
            red(row["run"], 15, "%s: questions.md, line %d: names the reply file of another row: %s" % (row["run"], row["line"], row["sent"]))
        seen.add(path.resolve())


def groups(text):
    """The question groups the judge sees: headings counted in sequence, so neither a heading inside a reply nor an empty
    group counts."""
    lines, heads = text.split("\n"), []
    for i, line in enumerate(lines[:-1]):
        if line.startswith("## %d. " % (len(heads) + 1)) and lines[i + 1].startswith("who answered: "):
            heads.append(i)
    return sum(any(x.strip() for x in lines[a + 2:b]) for a, b in zip(heads, heads[1:] + [len(lines)]))


def check_groups(judge, letter, run, rows, red):
    """R11: numbers, not texts, are compared: the judge's copy has words cut on purpose."""
    path = judge / ("outcome-" + letter) / "questions-answers.md"
    g = groups(read(path)) if path.is_file() else None
    r = sum(not (row["quiet"] or row["why"]) for row in rows)
    if g is None or g != r or (not g and rows):
        holds = "no questions-answers.md" if g is None else "%d groups of questions" % g
        red(run, 11, "%s: outcome-%s holds %s, questions.md has %d rows for the judge" % (run, letter, holds, r))


def check_folders(results, judge, runs, free, red):
    """R12, and R17 both ways: an outcome nobody named, a free one that is not there."""
    def refuse(error):
        raise error
    for top in filter(None, (results, judge)):
        for root, dirs, files in os.walk(top, onerror=refuse):
            if not dirs and not files:
                red(None, 12, "empty folder: %s" % root)
    for p in sorted(judge.iterdir()) if judge else []:
        if p.is_dir() and p.name.startswith("outcome-") and p.name[8:] not in runs + free:
            red(None, 17, "%s: named by no --run and no --free" % p.name)
    for x in free if judge else []:
        if not (judge / ("outcome-" + x)).is_dir():
            red(None, 17, "outcome-%s: named by --free, the judge's folder has none" % x)


def said(lines, key):
    """Whether a line begins with the key and says something after it: a bare `K18:` is a zero."""
    return any(line.startswith(key) and line != key for line in lines)


def check_readme(lines, logs, judged, red, notes):
    """R18, R19."""
    for key in ("K18:", "K19:"):
        if not said(lines, key):
            red(None, 18, 'README.md has no line "%s"' % key)
    started = {run: log["start"].get("flow") for run, log in logs.items() if log["start"]}
    if None not in started.values():  # no plain request beside the stories
        return
    stories = [run for run, flow in started.items() if flow == "story"]
    if stories and not judged:
        notes.append("K25 is asked for after the judge, by --judged")
    for run in stories if judged else []:
        if not said(lines, "K25: %s;" % run):
            red(run, 19, '%s: README.md has no line "K25: %s;"' % (run, run))


def check_form(bad, rows, logs, red):
    """R4 and R10: the lines of questions.md that no run's check reads."""
    for k in bad:
        red(None, 4, 'questions.md, line %d: not of the form; it is: %s; n is "factory 1, 2" or "dead_end"; no other text outside the table' % (k, HEADER))
    for run in dict.fromkeys(row["run"] for row in rows if row["run"] not in logs):
        red(None, 10, "%s: has rows in questions.md and no --run names it" % run)


def check(a):
    """(count lines, notes, red lines) of one hand-over; OSError for what cannot be read."""
    results, judge = Path(a.results), None if a.judge == "none" else Path(a.judge)
    for folder in filter(None, (results, judge)):
        if not folder.is_dir():
            raise OSError(errno.ENOENT, "no such folder", str(folder))
    rows, bad, header = table(read(results / "questions.md"))
    # blanks, backticks and a list dash do not make another line
    lines = [x.strip(" \t`").removeprefix("- ").strip(" \t`") for x in read(results / "README.md").split("\n")]
    logs = {run: walk(run, rows_of(Path(path))) for _, run, path in a.run}
    order, found, seen = list(logs), [], set()

    def red(run, rid, text):
        found.append((order.index(run) if run in order else len(order), rid, text))

    notes = [n for log in logs.values() for n in log["notes"]]
    for letter, run, _ in a.run:
        check_log(run, logs[run], lines, red)
        if header:
            mine = [row for row in rows if row["run"] == run]
            check_rows(run, logs[run], mine, red)
            for row in mine:
                check_reply(results, row, seen, red)
            if judge:
                check_groups(judge, letter, run, mine, red)
    check_form(bad, rows, logs, red)
    check_folders(results, judge, [r[0] for r in a.run], a.free, red)
    check_readme(lines, logs, a.judged, red, notes)
    if not header:
        notes.append("questions.md was not read, no question was compared")
    notes += ["outcome-%s: free, its questions were not compared" % x for x in a.free]
    return [count_line(run, log) for run, log in logs.items()], notes, [text for *_, text in sorted(found, key=lambda f: f[:2])]


def run_of(text):
    parts = text.split("=", 2)
    if len(parts) != 3 or not all(parts):
        raise argparse.ArgumentTypeError("%r is not <letter>=<run>=<path>" % text)
    return parts


def arguments(argv):
    ap = argparse.ArgumentParser(prog="run_closing.py", description=__doc__.split("\n")[0])
    ap.add_argument("results")
    ap.add_argument("--judge", required=True)
    ap.add_argument("--run", action="append", required=True, type=run_of)
    ap.add_argument("--free", action="append", default=[])
    ap.add_argument("--judged", action="store_true")
    a = ap.parse_args(argv)
    for what, given in (("letter", [r[0] for r in a.run] + a.free), ("run", [r[1] for r in a.run]),
                        ("path", [os.path.abspath(r[2]) for r in a.run])):
        if len(set(given)) != len(given):
            ap.error("a %s is given twice" % what)
    return a


def main(argv):
    a = arguments(argv)
    try:
        counts, notes, reds = check(a)
    except OSError as error:
        print("cannot read: %s: %s" % (error.filename, error.strerror), file=sys.stderr)
        return 2
    last = ("red: %d line(s) above" % len(reds) if reds else "green") + ("; the judge's folder was not checked" if a.judge == "none" else "")
    print("\n".join(counts + ["note: " + n for n in notes] + ["red: " + r for r in reds] + [last]))
    return 1 if reds else 0


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")  # paths may hold Cyrillic
    sys.exit(main(sys.argv[1:]))
