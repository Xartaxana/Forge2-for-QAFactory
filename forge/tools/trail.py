# card: L-437PKP
"""The trail check of an accept or a return: which files a scout's or a critic's Trail names that its transcript never shows
(forge/specs/20261223-trail-check-spec.md). A warning the Lead judges, never a refusal. It proves a file was met, never that it
was read well; every doubt errs to a miss, not to an accusation."""
import os
import re

import band  # the one transcript road (AR-13)
from journal import ROLE_NOTE
from retro import HANDLE, result_text, transcript_rows  # the one transcript reader

ROLES = ("critic", "scout")
MARKS = r"[\s#*\d.()\[\]-]*"
HEAD = re.compile(MARKS + r"trail\b(?![./\\-]\w)", re.I)
STOP = re.compile(r"\s*#{1,6}\s|" + MARKS + r"not done\b", re.I)
REPORT = re.compile(r"^[ \t#*>`-]*report:[ \t*`\"'<]*([^\s*`\"'<][^\n]*?\.md)(?![\w/\\]|\.\w)", re.I | re.M)
NAME = re.compile(r"(?<![\w./\\*-])[\w./\\*-]*\.(?:py|md|json|jsonl|yaml|yml|txt|go|sh|toml|html)(?!\w)", re.I)
SHOWN = 8


def strings(value):
    """Every string value inside a tool input, raw: json.dumps writes a newline as backslash-n and puts a letter before a name."""
    if isinstance(value, str):
        yield value
    elif isinstance(value, (dict, list)):
        for v in value.values() if isinstance(value, dict) else value:
            yield from strings(v)


def base(path):
    return re.split(r"[\\/]", path)[-1]


def met(name, text):
    return re.search(r"(?<!\w)%s(?!\w)" % re.escape(name.lower()), text.lower())


def read(path):
    """(tool_use blocks, tool_result blocks, final message) of one transcript."""
    with open(path, "rb"):  # the reader takes an unreadable file for an empty one; here it must say `not judged`
        pass
    calls, results, text, handback = [], [], "", None
    for _stamp, blocks, message in transcript_rows(path):
        for b in blocks:
            if b.get("type") == "tool_use":
                calls.append(b)
                if b.get("name") == "SubagentHandback":
                    handback = str((b.get("input") or {}).get("message") or "")
            elif b.get("type") == "tool_result":
                results.append(b)
            elif b.get("type") == "text" and message.get("role") == "assistant" and str(b.get("text") or "").strip():
                text = str(b["text"])
    return calls, results, text if handback is None else handback


def met_in(calls, results, report):
    """The text a name must stand in. The hand-back, a call that names the worker's own report and the text of a written file would
    each back the claim with the claim itself."""
    out, skip = [], set()
    for b in calls:
        inp = b.get("input")
        values = list(strings(inp))
        if b.get("name") == "SubagentHandback" or report and any(met(base(report), v) for v in values):
            skip.add(b.get("id"))
        elif b.get("name") in ("Write", "Edit", "NotebookEdit"):
            skip.add(b.get("id"))
            out.append(str(inp.get("file_path") or "") if isinstance(inp, dict) else "")
        else:
            out += values
    return "\n".join(out + [result_text(r.get("content")) for r in results if r.get("tool_use_id") not in skip])


def report_text(root, report, calls):
    """The report file (a relative path against root), else the last Write to it in the transcript, else None."""
    try:
        with open(os.path.join(root, report), encoding="utf-8", errors="replace") as fh:
            return fh.read()
    except (OSError, ValueError):
        pass
    wrote = [b["input"].get("content") for b in calls if b.get("name") == "Write" and isinstance(b.get("input"), dict)
             and base(str(b["input"].get("file_path"))).lower() == base(report).lower()]
    return wrote[-1] if wrote and isinstance(wrote[-1], str) else None


def section(text):
    """The last Trail section of text, up to the next heading or `not done` line; None without one."""
    rows = text.splitlines()
    at = [i for i, row in enumerate(rows) if HEAD.match(row)]
    if not at:
        return None
    rest = rows[at[-1] + 1:]
    end = next((i for i, row in enumerate(rest) if STOP.match(row)), len(rest))
    return "\n".join([rows[at[-1]]] + rest[:end])


def names(part, own):
    """{lower-case name: name as written} of the file names to judge, in order; own is the report's own name."""
    out = {}
    for m in NAME.finditer(part):
        token = m.group(0)
        stars = len(token) - len(token.lstrip("*"))
        # markdown emphasis around a name, or bold over several names, is no part of its path
        if stars and (part.startswith("*" * stars, m.end()) or stars == 2 and token[2:3] not in ("/", "\\", ".")):
            token = token[stars:]
        name = base(token)
        if not ("*" in token or ".." in token or name.startswith((".", "-")) or name.lower() == own):
            out.setdefault(name.lower(), name)
    return out


def unchecked(why):
    return "trail_unchecked", "%s; check one trail line by hand" % why


def judge(root, sessions, handle):
    """(word, rest) of one dispatch's line."""
    if not handle:
        return unchecked("no handle in its dispatch line")
    path = next((p for s in sessions for p in band.transcripts(s) if os.path.basename(p) == "agent-%s.jsonl" % handle), None)
    if path is None:
        return unchecked("no transcript on this host")
    calls, results, final = read(path)
    report = (REPORT.findall(final) or [None])[-1]
    text = report_text(root, report, calls) if report else final
    if text is None:
        return unchecked("report file not readable")
    part = section(text)
    if part is None:
        return unchecked("no Trail section")
    named = names(part, base(report or "").lower())
    if not named:
        return unchecked("no file name in the Trail")
    seen = met_in(calls, results, report)
    bad = [ascii(n)[1:-1] for n in named.values() if not met(n, seen)]
    if not bad:
        return "trail check", "%d file names, each met in its transcript" % len(named)
    more = " +%d more" % (len(bad) - SHOWN) if len(bad) > SHOWN else ""
    return "trail_unbacked", ("%s%s -- named in the trail, met in no call or result of its transcript; look each up before the "
                              "report is used" % (", ".join(bad[:SHOWN]), more))


def lines(root, task, entries):
    """One line per critic or scout dispatch of task since its last accept in entries (journal.load), [] with none."""
    window = []
    for e in entries:
        o = e[4] or {}
        if o.get("task") == task and o.get("event") == "accept":
            window = []
        elif o.get("task") == task and o.get("event") == "dispatch":
            window.append((e[1][:-len(".jsonl")], str(o.get("note") or "")))
    todo = {}  # handle (or the line's place, with none) -> role, handle, the sessions whose journals name it
    for n, (session, note) in enumerate(window):
        role, handle = ROLE_NOTE.match(note), HANDLE.search(note)
        if role and role.group(1) in ROLES:
            handle = handle.group(1) if handle else None
            todo.setdefault(handle or n, (role.group(1), handle, []))[2].append(session)
    out = []
    for role, handle, sessions in todo.values():
        try:
            word, rest = judge(root, sessions, handle)
        except Exception as exc:  # noqa: BLE001 -- one dispatch's failure hides no other
            word, rest = unchecked("not judged: %s" % ascii(exc))
        out.append("%s %s %s: %s" % (word, task, role, rest))
    return out
