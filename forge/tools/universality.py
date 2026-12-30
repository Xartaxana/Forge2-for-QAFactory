# card: C1-2
"""Universality scanner: the one scanner of C1-2, three scans.

universality.py [--root D] [--base R] [--update [--record ID]] [--basis]    exit 0 green, 1 red, 2 cannot judge, 3 not judged here
universality.py text [--root D] [--range A..B] [FILE ... | -]    Cyrillic in files, standard input or commit messages, asked by
hand before a push, no gate: 0 none, 1 found, 2 cannot judge or a source with no line. FILE is read from the cwd; --root is the
repository of --range.
Names: every name of forge/universality-names.json in factory/tools, factory/cmd and factory/hooks, case-insensitive, bounded by any
non-letter or a camelCase step: lower to upper, or an acronym's end, a capital before a capital and a lower letter
(JIRAClient = JIRA + Client). So jira_url, run_pytest, python3, PytestRunner and getJiraIssue are flagged (t-1992 N5); a
common word that is a name errs red, its door an allow row; a name joined to a word with no case step or non-letter errs
green (pytestish, JIRAAPI, JIRAs).
Forms (hardcode guard spec N1): the kinds result_place, level, severity and doc_heading of the same list, matched the same way
(longest token first), in those roots AND in factory/data (names stay out of data: a name's legal home). A level or severity
token is a site only in a file holding two distinct tokens of its kind (a lone `critical` or `unit` is noise). A line of a
factory/data file holding the JSON field `default_of` with the value key:<knowledge key> or entry:<project topic> marks the hits
on that line as a declared default: no site, a `default:` line printed. A malformed `default_of` there is red, hit or not. The
marker counts in factory/data only: in code the site stays, its door a data row or an allow row. Code checks the marker's
shape; that its named door exists is the critic's judgment. A token listed under two kinds is refused (exit 2).
Form misses (green): a single level or severity token in a file; a form not in the lists; a token glued to letters with no case
step (unittest for unit); a phrase split across lines or spaced other than one space (`left  to you`); a value built from
pieces ("test" + "-results"); a marker whose named door is false; factory/templates and factory/craft (not scanned: a template
is the default form itself, craft text is advice); a value read from the environment; docs/ and evidence/ places joined by hand.
In code, comments and strings. Cyrillic U+0400-U+04FF: every file of factory/ (factory/data is not name-scanned, its text is).
A file that is not UTF-8 is a red finding naming it (exit 1), as crap, lint and clone report a file they cannot parse.
An allow row is {file, token, reason}, no line. A row that suppresses nothing is `stale:` and red; one without a reason is red.
The list, basis, stale and reason rules, the --update road, the file-set and text readers are ratchets.py's (F246); this
file keeps no copy.
"""
import argparse
import os
import re
import sys

import ratchets

REL = "forge/universality-names.json"
FORMS = ("result_place", "level", "severity", "doc_heading")  # hardcode guard N1: forms vary between projects
PAIRED = ("level", "severity")  # a site only in a file holding two distinct tokens of the kind (F2)
KINDS = ("language", "runner", "framework", "tracker", "case_manager", "harness") + FORMS
DATA_ROOT = "factory/data"
MARKER = "default_of: key:<knowledge key> or entry:<project topic>, factory/data only, one per line"
MARK = re.compile(r'"default_of"\s*:\s*"((?:key|entry)\s*:\s*[A-Za-z0-9_.-]+)"')
NAME_ROOTS = ("factory/tools", "factory/hooks", "factory/cmd")
TEXT_ROOT = "factory"
SCOPE = [TEXT_ROOT + "/**"]  # one glob for the scan and the --update warning (t-1994 F2)
CYRILLIC = re.compile("[\u0400-\u04FF]")
USAGE = "universality.py text [--root D] [--range A..B] [FILE ... | -]  (PowerShell 5.1 pipes in another encoding: give a file there)"
RECORD = ratchets.RECORD
# A name's edge: a non-letter, a lower-to-upper step, or an acronym's end (t-1992 N5: camelCase carried names unflagged).
# Case-sensitive on purpose: only the name itself is matched case-insensitively.
EDGE = r"(?<=[a-z])(?=[A-Z])|(?<=[A-Z])(?=[A-Z][a-z])"


def basis():
    return {"tool": ratchets.TOOL_VERSION, "python": ratchets.python_minor(),
            "constants": {"kinds": list(KINDS), "match": "non-letter- or camelCase-bounded, case-insensitive",
                          "cyrillic": "U+0400-U+04FF", "paired": list(PAIRED), "marker": MARKER},
            "roots": list(NAME_ROOTS) + [DATA_ROOT, TEXT_ROOT]}


def check_names(names):
    if not isinstance(names, dict) or not names:
        raise ratchets.Refuse("%s: names must be a non-empty object (an empty table is never a pass)" % REL)
    for kind, words in names.items():
        if kind not in KINDS:
            raise ratchets.Refuse("%s: kind %s is outside %s" % (REL, kind, ", ".join(KINDS)))
        if not (isinstance(words, list) and words and all(isinstance(w, str) and w.strip() for w in words)):
            raise ratchets.Refuse("%s: kind %s needs a non-empty list of names" % (REL, kind))
    own = {}
    for kind, words in names.items():
        for w in words:
            if own.setdefault(w.strip().lower(), kind) != kind:
                raise ratchets.Refuse("%s: token %s is listed under %s and %s" % (REL, w.strip(), own[w.strip().lower()], kind))
    return names


def key_of(row):
    file, token = row["file"], row["token"]
    if not all(isinstance(x, str) and x.strip() for x in (file, token)):
        raise ValueError("an allow row needs file and token")
    return (file, token.strip().lower())


def pattern(words):
    words = sorted({w.strip() for w in words}, key=len, reverse=True)
    alts = "|".join(map(re.escape, words))
    return re.compile(r"(?:(?<![A-Za-z])|%s)(?i:(%s))(?:(?![A-Za-z])|%s)" % (EDGE, alts, EDGE))  # F8, N5


def marker(line):
    """(door, malformed) of one factory/data line: the marker's `key:x` / `entry:y` text, or a field of another shape (S9)."""
    found = MARK.search(line)
    if "default_of" not in line:
        return None, False
    return (re.sub(r"\s", "", found.group(1)), False) if found and line.count("default_of") == 1 else (None, True)


def counted(hits):
    """The hits whose kind needs no pair, or whose file holds two distinct tokens of it; marked hits count toward the two."""
    seen = {k: {h[1] for h in hits if h[0] == k} for k in PAIRED}
    return [h for h in hits if h[0] not in PAIRED or len(seen[h[0]]) > 1]


def file_scan(rxs, kinds, rel, text):
    """One file's (sites [((file, token), 'file:line (kind)')], red findings [(identity, detail)], `default:` lines)."""
    code, data = rel.startswith(tuple(r + "/" for r in NAME_ROOTS)), rel.startswith(DATA_ROOT + "/")
    rx, hits, red = rxs[0] if code else rxs[1] if data else None, [], []
    for n, line in enumerate(text.split("\n"), 1):
        at, (door, bad) = "%s:%d" % (rel, n), marker(line) if data else (None, False)
        if CYRILLIC.search(line):
            red.append(("%s::cyrillic" % ratchets.encode(rel), at))
        if bad:
            red.append(("%s::default_of" % ratchets.encode(rel), "%s default marker needs key:<key> or entry:<topic>" % at))
        hits += [(kinds[m.group(1).lower()], m.group(1).lower(), at, door, "default_of" in line) for m in rx.finditer(line)] if rx else []
    note = " (a default_of marker counts in factory/data only: move the value to a data row)"
    sites = [((rel, t), "%s (%s)%s" % (at, k, note if mk and not data else "")) for k, t, at, door, mk in counted(hits) if not door]
    return sites, red, ["default: %s %s -> %s" % (at, t, door) for k, t, at, door, _ in hits if door]


def source_files(root):
    files = ratchets.files_of(root, SCOPE)
    config = "forge/factory-build.json"
    if os.path.isfile(os.path.join(root, config)):
        build = ratchets.read_json(os.path.join(root, config), config)
        if not isinstance(build, dict) or build.get("out") != "factory/bin":
            raise ratchets.Refuse("%s: expected factory/bin as the binary directory" % config)
        files = [f for f in files if not f.startswith(build["out"] + "/")]
    skipped = [f for f in files if ratchets.is_binary(f)]  # L-423PKP: by suffix only; a NUL file with a text suffix stays red
    return [f for f in files if f not in skipped], skipped


def scan(root, a, data):
    """The sites, the red findings and the `default:` lines, as one Scan. ratchets.parse_all reads and counts the files
    (t-1998 F2): a file that is not UTF-8 or cannot be read is a red `cannot parse` finding (exit 1), the others kept."""
    names = check_names(data.get("names"))
    kinds = {w.strip().lower(): k for k, ws in names.items() for w in ws}
    forms = [w for k in FORMS for w in names.get(k, ())]
    rxs = pattern(w for ws in names.values() for w in ws), pattern(forms) if forms else None
    files, skipped = source_files(root)
    found, broken, read = ratchets.parse_all(root, files, lambda rel, text: file_scan(rxs, kinds, rel, text), ratchets.utf8_of)
    return ratchets.Scan([h for hs, _, _ in found for h in hs], broken, len(files), read, lines=[],
                         red=[c for _, cs, _ in found for c in cs],
                         green=[g for _, _, gs in found for g in gs] + ["listed: " + ratchets.listed_row(skipped)] * bool(skipped))


def names_removed(old, data):
    """The tool's own raise key (N13): a name at the base gone at HEAD narrows the scan."""
    words = lambda d: {w.strip() for ws in (d.get("names") or {}).values() for w in ws}
    return {ratchets.encode(word): "scan narrowed: name removed" for word in sorted(words(old) - words(data))}


SPEC = ratchets.Spec(REL, key_of, "allow", SCOPE, ("allow row added", "allow emptied"), names_removed,
                     lambda data: check_names(data.get("names")), must_exist=True, listing=False)  # t-1997 X3: no --list


def say(line):  # ASCII whatever the console's code page: a path or git's own words may hold any letter
    print(line.encode("ascii", "backslashreplace").decode("ascii"))


def text_sources(a):
    """One list of (name, bytes) a source given: a file and standard input hold one text, a range one a commit."""
    for path in a.files:
        if path == "-":
            yield [("stdin", sys.stdin.buffer.read())]
        else:
            with open(path, "rb") as fh:
                yield [(path, fh.read())]
    root = a.ranges and ratchets.root_of(a)
    for span in a.ranges:
        got = ratchets.git(root, "log", "--no-show-signature", "--encoding=UTF-8", "-z", "--format=%H%x00%B",
                           "--end-of-options", span, "--")
        if got.returncode:
            raise ratchets.Refuse("git log %s: %s" % (span, got.stderr.decode("utf-8", "replace").split("\n")[0]))
        if ".." not in span:  # git reads one revision as its whole history: the commits after it would pass unread
            raise ratchets.Refuse("--range %s: not A..B" % span)
        parts = got.stdout.split(b"\0")  # id, message, id, message, then one empty tail
        yield [(sha.decode("ascii")[:10], body) for sha, body in zip(parts[::2], parts[1::2])]


def text_lines(name, raw):
    try:
        lines = raw.decode("utf-8-sig").split("\n")  # "\n" only: the line number is the one git and an editor show
    except UnicodeDecodeError as e:
        raise ratchets.Refuse("%s: not UTF-8 at byte offset %d" % (name, e.start))
    return lines if lines[-1] else lines[:-1]


def text_judge(a):
    """(lines read, lines with Cyrillic, whether some source held no line); each hit is printed as it is found."""
    read, hits, empty = 0, 0, False
    for texts in text_sources(a):
        before = read
        for name, raw in texts:
            lines = text_lines(name, raw)
            read += len(lines)
            for n, found in ((n, CYRILLIC.findall(line)) for n, line in enumerate(lines, 1) if CYRILLIC.search(line)):
                hits += 1
                say("%s:%d: %s" % (name, n, " ".join("U+%04X" % ord(c) for c in found[:5])))
        empty = empty or read == before
    return read, hits, empty


def text_main(argv):
    """Cyrillic in a text that leaves the repository. 0 none, 1 found, 2 cannot judge; a source with no line is never a pass."""
    ap = argparse.ArgumentParser(prog="universality.py text", usage=USAGE)
    ap.add_argument("--root")
    ap.add_argument("--range", action="append", default=[], dest="ranges")  # appended: a second range is never dropped unread
    ap.add_argument("files", nargs="*")
    ap.error = lambda message: ap.exit(2, "usage: %s\n" % USAGE)  # argparse's own message echoes the argument, not ASCII
    a = ap.parse_intermixed_args(argv)
    if not (a.files or a.ranges):
        ap.error("no source")
    try:
        read, hits, empty = text_judge(a)
    except (OSError, ratchets.Refuse) as e:
        say("cannot judge: %s" % e)
        return 2
    say("text: %d lines read, %d with Cyrillic" % (read, hits))
    return 2 if empty else 1 if hits else 0


def main(argv):
    if argv[:1] == ["text"]:
        return text_main(argv[1:])
    return ratchets.entry(sys.modules[__name__], argv)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
