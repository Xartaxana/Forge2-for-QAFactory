# card: B3
"""Owner-words registry: forge/owner-words.yaml, schema words/2, written in JSON syntax (valid YAML) and read with json:
no PyYAML. Card B3 (amended by B13, B14, B20).

words.py [--root D] check               every W-/D- citation in the project's rule files exists and is live; at the forge's home a
                                        general file cites no record at all; BOOT line classes; every P<n> in CLAUDE.md, forge/COORDINATOR.md, forge/BOOT.md, forge/rule-origins.md,
                                        forge/PRINCIPLES.md and every page of .claude/agents/ and forge/project/ resolves to one
                                        `- P<n>:` line of forge/PRINCIPLES.md or forge/project/PRINCIPLES.md
words.py [--root D] show <id>           print the record
words.py [--root D] resolve <id>        print `<id> <kind> live|superseded by <id>`; exit 0 only for a live record (B20)
words.py [--root D] add <file|->        the ONE writer: a record as UTF-8 JSON, append-only, every bad field named (B14)
words.py [--root D] promote [--dry-run] (<id>... | --cited)
                                        move records, with what they name, into forge/forge-words.yaml (the forge's home only)

Two files, one id space: forge/owner-words.yaml holds the records of the project, forge/forge-words.yaml the forge's own
history, at its home; only this module joins them. At the home a general file cites no record, and no principle that does not
ship: a release carries neither.

Exit: check 0 green (`listed:` lines are for the owner, never red), 1 red, 2 cannot judge (registry unreadable or absent,
or a BOOT `plan` line whose page, plan_page of the data file, cannot be read, or at the home, with a .git, git lists no general file);
add 0 written, 1 registry busy, 2 refused;
promote 0 done, dry run or nothing to move, 1 busy, 2 refused or cannot judge. Importable: resolve_id(root, id) (B20), plan_key_ok(root, key, page) (B13: the one
resolver of `plan <h>[.<n>]` keys). Two residuals, known: a paraphrase entered as words is not detectable by code (the
critic compares `words` with the text at `carrier`); a citation inside forge/specs/ is not counted (history), and inside
forge/tests/ only the general walk of the home counts one (cites_record).
"""
import argparse
import collections
import contextlib
import datetime
import json
import os
import re
import sys
import time

import journal  # one OS lock form with the journal (B14): take_lock, jdir, the linked-worktree rule

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
REG = "forge/owner-words.yaml"
FORGE_REG = "forge/forge-words.yaml"
REGS = (REG, FORGE_REG)
OTHER = {REG: FORGE_REG, FORGE_REG: REG}
Halves = collections.namedtuple("Halves", "own forge")
Book = collections.namedtuple("Book", "records shipped cfg")  # what the citation judges read
SETTINGS_KEYS = ("forge_home", "project_files", "product_root", "product_scope", "product_design", "plan_page")
BOOT = "forge/BOOT.md"
PRINCIPLES = "forge/PRINCIPLES.md"
OWN_PRINCIPLES = "forge/project/PRINCIPLES.md"
P_BOOKS = (PRINCIPLES, OWN_PRINCIPLES)
P_FILES = ("CLAUDE.md", "forge/COORDINATOR.md", "forge/rule-origins.md", BOOT, PRINCIPLES)  # a missing file is skipped
P_DIRS = (".claude/agents", "forge/project")  # and every .md page of these
P_CITE_RE = re.compile(r"\bP\d{1,3}\b(?!-\d)")  # t-2054: "fix P11-1" is a fix id, not a principle citation
P_LINE_RE = re.compile(r"- (P\d{1,3}):")
P_DOOR = "(door: cite a key that stands there; a priority is written in words)"
SCHEMA = "words/2"
KINDS = ("word", "decision")
SCOPES = ("forge", "both", "unknown")  # the project's product_scope goes before them (scopes_of)
WHO = ("owner", "lead", "architect")  # the Architect writes decision records too (forge/COORDINATOR.md, Owner's words)
WORDS_MAX = 8192
COMMON = ("id", "kind", "date", "scope", "scope_by", "asked", "carrier", "executed_in", "open", "supersedes")
FIELDS = {"word": COMMON + ("words",), "decision": COMMON + ("text", "decided_by", "rests_on", "basis")}
NOT_ALWAYS = ("id", "supersedes", "open", "basis")  # a new optional field goes here too: add --help prints the rest as required
ORDER = COMMON[:7] + ("words", "text", "decided_by", "rests_on", "basis") + COMMON[7:]
ID_RE = {"word": re.compile(journal.id_form("W")), "decision": re.compile(journal.id_form("D"))}  # N1: journal.py's one grammar
DATE_RE = re.compile(r"(\d{4}-\d{2}-\d{2})(~([01]\d|2[0-3]):[0-5]\d)?")

def id_expect(prefix):
    """The one expectation text of a malformed id (refs.py reads it for L ids: the same defect, one text)."""
    return "expected %s-<n> or %s-<n><tag>, <n> from 1 without leading zero, <tag> 3 capitals A-Z" % (prefix, prefix)


ID_DOOR_TAIL = ", or fix the token (door: write the cited id in that form)"  # L-162JGZ


def id_door(prefix):
    return id_expect(prefix) + ID_DOOR_TAIL


# F10 (L-162JGZ): an id refusal names its door; the Lead, never a role, records the word or the newer record
OFF_BRANCH = "; a record that stands on main: git merge origin/main; a record of another branch: name it in words with its branch"
NO_RECORD_DOOR = "(door: cite an id that stands in forge/owner-words.yaml, or ask the Lead to record it%s)" % OFF_BRANCH
SUPERSEDED_DOOR = "(door: cite the newer record named here)"
UNREADABLE = "the registry cannot be read"  # another id or a new record opens nothing here: the file is the fault
REPAIR = "repair the file the text names (python -B forge/tools/words.py check lists what is wrong), then run again"
REPAIR_DOOR = "(door: %s)" % REPAIR
FORM_HEAD = "%d problems in one call, each named below:"


def refusal_text(problems):
    """Every form problem of a call in one text (L-458WAS): one as is; several a count line and `  - ` lines (I6)."""
    probs = list(dict.fromkeys(problems))
    if not probs:
        raise ValueError("refusal_text needs at least one problem")
    if len(probs) == 1:
        return probs[0]
    return "\n".join([FORM_HEAD % len(probs)] + ["  - " + p.replace("\n", " ") for p in probs])


# N1: an id-like token is judged by journal.id_form; a malformed one (a two-letter tag) is red, never skipped unseen
# an id after an escape of a string or a pattern (one letter or 0, x and 2 hex digits, u and 4) or inside underscores is an id too
CITE_RE = re.compile(r"(?:(?<![^\W_])(?<!-)|(?<=\\[A-Za-z0])|(?<=\\x[0-9A-Fa-f]{2})|(?<=\\u[0-9A-Fa-f]{4}))([WD])-([1-9][A-Za-z0-9]*)(?![^\W_])")
CASE_W_RE = re.compile(r"\(case:\s*(W-[^)]*)\)")
# N9 (K-h): the one state line is a pointer to the work list; its text is the Architect's, an edit of it needs a new STATE_LINE
STATE_LINE = "state: order, milestones and priority of work -- forge/worklist.yaml"
EXEMPT = (re.compile(r"decided by the owner: forge/owner-words\.yaml"), re.compile(re.escape(STATE_LINE)))
# slimming pass 3 (archive scope): forge/archive is history, a cite there is never judged
EXEMPT_DIRS = ("forge/specs", "forge/tests", "forge/archive", "forge/delivered")
TESTS = "forge/tests/"
UNWALKED = tuple(d for d in EXEMPT_DIRS if d + "/" != TESTS)  # by the general walk: a test ships, so it is judged there
CITE_DOOR = ("say the reason in the rule's own words or name a principle of forge/PRINCIPLES.md; the id goes to a line under the "
             "page's heading in forge/rule-origins.md, whose head holds the rule; a made-up id of a test has one digit or a number "
             "no record holds")
# B11: the work list holds forge and product tasks alike, so a cite there is judged for existence and liveness, never for scope mismatch
WORKLIST = "forge/worklist.yaml"
CLOSED = ("done", "dropped")  # L-38: a closed record is judged for existence only
REC_FIELDS = ("text", "basis", "executed_in", "open")  # L-119: the registry fields where a record cites another


def parse_bytes(raw, name, canonical):
    """N1 (landing): the ONE parse road of the registry, for a file and for a git blob. (records, error); error names `name` and the
    line, and a half-read registry is never returned. With canonical, the bytes must also be what render writes (CRLF read as LF:
    git's autocrlf checkout), else the append's refusal: a re-render of a hand-edited file would drop its extra keys unseen (B3-2)."""
    try:
        data = json.loads(raw.decode("utf-8"))
    except UnicodeDecodeError as e:
        return None, "%s:%d: not UTF-8" % (name, raw[:e.start].count(b"\n") + 1)
    except ValueError as e:
        return None, "%s:%s: broken syntax (%s)" % (name, getattr(e, "lineno", 1), e)
    recs = data.get("records") if isinstance(data, dict) else None
    if not isinstance(recs, list) or data.get("schema") != SCHEMA or not all(isinstance(r, dict) for r in recs):  # M3
        return None, "%s:1: not a %s registry" % (name, SCHEMA)
    if canonical and raw.replace(b"\r\n", b"\n") != render(recs).encode("utf-8", "surrogatepass"):
        return None, "%s is not canonical (hand-edited); a record is only appended to a canonical file: " \
                     "rewrite it with words.render(records) or restore it from git, then add again" % name
    return recs, None


def read_raw(root, rel=REG):
    """(bytes, error) of one registry file."""
    try:
        with open(os.path.join(root, rel), "rb") as fh:
            return fh.read(), None
    except OSError as e:
        return None, "%s: %s" % (rel, e.strerror)


def read_half(root, rel):
    """(records, error) of one file, not judged canonical; the forge's file absent is an empty one, the project's an error."""
    if rel == FORGE_REG and not os.path.lexists(os.path.join(root, rel)):
        return [], None
    raw, err = read_raw(root, rel)
    return (None, err) if err else parse_bytes(raw, rel, False)


def read_halves(root):
    """(Halves, error): both files, never a half-read pair."""
    found = []
    for rel in REGS:
        records, err = read_half(root, rel)
        if err:
            return None, err
        found.append(records)
    return Halves(*found), None


def same(a, b):
    """Byte for byte as render writes a record."""
    return isinstance(a, dict) and isinstance(b, dict) and json.dumps(a, ensure_ascii=False) == json.dumps(b, ensure_ascii=False)


def in_both(halves):
    return sorted(set(by_id(halves.own)) & set(by_id(halves.forge)))


def joined(halves):
    """The forge's records first (a project's record may supersede or rest on one), then the project's; an equal copy left by a cut
    promote is not doubled, a different record of the same id stays."""
    shipped = by_id(halves.forge)
    return halves.forge + [r for r in halves.own if not same(r, shipped.get(str(r.get("id"))))]


def read_registry(root):
    """Return (records, error) over both files; error names file and line, and a half-read registry is never returned."""
    halves, err = read_halves(root)
    return (None, err) if err else (joined(halves), None)


def render(records):
    """The file text: one record per line, so an append is one added line in a diff."""
    body = ",\n".join("  " + json.dumps(r, ensure_ascii=False) for r in records)
    return '{"schema": "%s", "records": [\n%s\n]}\n' % (SCHEMA, body)


def by_id(records):
    return {str(r.get("id")): r for r in records}


def superseded(records):
    """Map id -> id of the record that supersedes it; an id absent from the map is live."""
    return {r["supersedes"]: r["id"] for r in records if isinstance(r.get("supersedes"), str)}


def resolve_id(root, rid):
    """B20: (kind, None) for a live record, (kind, <superseding id>) for a superseded one, None when absent, unreadable or
    held by both files with two different records."""
    halves, err = read_halves(root)
    if err or rid in in_both(halves) and not same(by_id(halves.own)[rid], by_id(halves.forge)[rid]):
        return None
    records = joined(halves)
    rec = by_id(records).get(rid)
    return None if rec is None else (rec.get("kind"), superseded(records).get(rid))


def both_text():
    return "stands in both %s and %s" % (REG, FORGE_REG)


def both_finding(rid, halves, home):
    """One id in both files: the text and its door."""
    if not same(by_id(halves.own)[rid], by_id(halves.forge)[rid]):
        return "%s %s, two different records (door: the Lead decides which record keeps the id)" % (rid, both_text())
    door = "words.py promote %s, in the main checkout, finishes the move" % rid if home else "remove the copy in %s" % REG
    return "%s %s (door: %s)" % (rid, both_text(), door)


def id_cause(root, rid, kinds=("word",)):
    """The one cause (F2, L-166JGZ): None when rid is a live record of the tree under root whose kind is in kinds, else why not.
    An absent or unreadable registry is a cause, never a pass. Each caller adds its own door through cause_door."""
    halves, err = read_halves(root)
    if err:
        return "%s: %s" % (UNREADABLE, err)
    if rid in in_both(halves):
        return "%s (python -B forge/tools/words.py resolve %s names the way out)" % (both_text(), rid)
    records = joined(halves)
    rec = by_id(records).get(rid)
    if rec is None:
        return "not in %s nor %s" % REGS if os.path.lexists(os.path.join(root, FORGE_REG)) else "not in %s" % REG
    newer = superseded(records).get(rid)
    if newer is not None:
        return "superseded by %s" % newer
    return None if rec.get("kind") in kinds else "kind %s, wants %s" % (rec.get("kind"), " or ".join(kinds))


def cause_door(cause, other):
    """The door after a cause of id_cause: the repair door for an unreadable registry, else the caller's own."""
    return REPAIR_DOOR if cause.startswith(UNREADABLE) else other


def text_problem(rec, key):
    v = rec.get(key)
    return [] if isinstance(v, str) and v.strip() else ["%s is missing or empty" % key]


def date_problems(d):
    m = DATE_RE.fullmatch(d) if isinstance(d, str) else None
    try:
        datetime.date.fromisoformat(m.group(1))
    except (AttributeError, ValueError):
        return ["date %r is not YYYY-MM-DD, optionally ~HH:MM" % (d,)]
    return []


def not_come_problems(d):
    """`add` alone (spec N3, F6): `check` and the merge driver read no clock. Today is taken where the day is furthest ahead,
    UTC plus 14 hours, so a right date is never refused; a malformed date is date_problems' to name."""
    today = (datetime.datetime.now(datetime.timezone.utc) + datetime.timedelta(hours=14)).date().isoformat()
    return ["date %s has not come yet" % d[:10]] if not date_problems(d) and d[:10] > today else []


def executed_problems(rec):
    ex = rec.get("executed_in")
    if not isinstance(ex, list) or not all(isinstance(x, str) and x for x in ex):
        return ["executed_in must be a list of non-empty strings"]
    return [] if ex else text_problem(rec, "open")


def scopes_of(product_scope):
    return ((product_scope,) if product_scope else ()) + SCOPES


def common_problems(rec, known, scopes):
    out, rid, sup = [], rec.get("id"), rec.get("supersedes")
    pattern = ID_RE[rec["kind"]] if rec.get("kind") in KINDS else None
    if pattern is None:
        pass  # problems() names an unknown kind
    elif not (isinstance(rid, str) and pattern.fullmatch(rid)):
        out.append("id %r does not match %s" % (rid, pattern.pattern))
    elif rid in known:
        out.append("id %s exists: a record is never changed; write a new record with `supersedes`" % rid)
    out += date_problems(rec.get("date"))
    for key, allowed in (("scope", scopes), ("scope_by", WHO)):
        if allowed is not None and rec.get(key) not in allowed:  # None: the value is not judged
            out.append("%s %r is not one of %s" % (key, rec.get(key), ", ".join(allowed)))
    out += text_problem(rec, "asked") + text_problem(rec, "carrier") + executed_problems(rec)
    if sup is not None and (not isinstance(sup, str) or sup not in known):
        out.append("supersedes %r names no earlier record" % (sup,))
    elif isinstance(sup, str):  # N1 item 8 (F6): one id is superseded once; the landing's merge reaches this through here
        first = [k for k, r in known.items() if r.get("supersedes") == sup and k != rid]
        if first:
            out.append("supersedes %s, already superseded by %s; this record %s would be a second" % (sup, first[0], rid))
    return out


def word_problems(rec):
    out, n = text_problem(rec, "words"), len(str(rec.get("words")).encode("utf-8", "surrogatepass"))
    if not out and n > WORDS_MAX:
        out.append("words is %d bytes, over %d; split into records by topic, each verbatim" % (n, WORDS_MAX))
    return out


def decision_problems(rec, known):
    out, rest = text_problem(rec, "text"), rec.get("rests_on")
    if rec.get("decided_by") not in WHO:
        out.append("decided_by %r is not one of %s" % (rec.get("decided_by"), ", ".join(WHO)))
    if not isinstance(rest, list) or not all(isinstance(x, str) and known.get(x, {}).get("kind") == "word" for x in rest):
        out.append("rests_on must be a list of existing W-ids")
    elif not rest:
        out += ["rests_on is empty and " + p for p in text_problem(rec, "basis")]
    return out


def problems(rec, known, scopes):
    """Every bad field of one record, named; known maps the ids of the records before it."""
    kind = rec.get("kind")
    if kind not in KINDS:  # L-458WAS: the common fields are judged too
        either = FIELDS["word"] + FIELDS["decision"]
        return (["kind %r is not one of %s" % (kind, ", ".join(KINDS))] + ["unknown field %r" % k for k in rec if k not in either]
                + common_problems(rec, known, scopes))
    out = ["unknown field %r for kind %s" % (k, kind) for k in rec if k not in FIELDS[kind]]
    out += common_problems(rec, known, scopes)
    return out + (word_problems(rec) if kind == "word" else decision_problems(rec, known))


def add_help():
    """The record forms for `add --help`, built from the validator's constants: a decision's form was looked up in an old
    record each time (retros fc15f60e, ca8be048)."""
    who = " | ".join(WHO)
    needed = ["%s, required: %s" % (k, ", ".join(f for f in FIELDS[k] if f not in NOT_ALWAYS)) for k in KINDS]
    return "\n".join(["the record: one JSON object in UTF-8; no id is given (words.py issues it); unknown fields are refused"] + needed + [
        "  kind: " + " | ".join(KINDS),
        "  date: YYYY-MM-DD, optionally ~HH:MM",
        "  scope: the project's product_scope | " + " | ".join(SCOPES),
        "  scope_by: " + who,
        "  asked, carrier: non-empty text; no file-and-line reference in any text",
        "  executed_in: a list of paths of existing files that carry it out (add does not check that they exist)",
        "  open: required when executed_in is []; what is not done yet, or, when nothing is to be built, that sentence with the reason",
        "  words: the verbatim text, at most %d bytes" % WORDS_MAX,
        "  text: the decision's text",
        "  decided_by: " + who,
        "  rests_on: a list of existing W-ids only",
        "  basis: required when rests_on is []",
        "  supersedes: optional; the id of one earlier record not yet superseded"])


def plan_key_ok(root, key, page):
    """B13: does the plan key `<h>` or `<h>.<n>` resolve in `page`, the data file's plan_page: exactly one `###` heading numbered h and, for
    h.n, exactly one item `n. ` under it. None when there is no page or it is unreadable (a key is never judged on no data)."""
    lines = None if page is None else text_lines(root, page)
    if lines is None:
        return None
    m = re.fullmatch(r"(\d+[^\W\d_]?)(?:\.(\d+))?", key)
    heads = [i for i, s in enumerate(lines) if m and re.match(r"### %s\.? " % re.escape(m.group(1)), s)]
    if len(heads) != 1 or not m.group(2):
        return len(heads) == 1
    end = next((j for j in range(heads[0] + 1, len(lines)) if lines[j].startswith("#")), len(lines))
    return sum(1 for s in lines[heads[0] + 1:end] if re.match(r"\s*%s\. " % m.group(2), s)) == 1


def text_lines(root, rel):
    """The lines of one file, or None when it cannot be read. Keys are ASCII: a UTF-16 file with a BOM (LE or BE) is decoded as UTF-16,
    any other file as UTF-8, both with errors replaced, so a UTF-16 file without a BOM is judged as replaced bytes (its ASCII is not seen).
    A UTF-32 file is not decoded: an LE one (BOM FF FE 00 00) takes the UTF-16 path, a BE one (BOM 00 00 FE FF) the UTF-8 path,
    so its citations are not seen either way."""
    try:
        with open(os.path.join(root, rel), "rb") as fh:
            return decoded(fh.read())
    except OSError:
        return None


def decoded(raw):
    """The lines of one file's bytes, decoded as text_lines says: one decoding for a file of the tree and of a release."""
    return raw.decode("utf-16" if raw[:2] in (b"\xff\xfe", b"\xfe\xff") else "utf-8", "replace").split("\n")


WALK_TOPS = (".claude/agents", "forge")  # and the product's folder, when the project names one


def walked_files(root, tops):  # the old walk, kept for a root git cannot list (not a repository, git absent)
    found = []
    for top in tops:
        for d, dirs, names in os.walk(os.path.join(root, top)):
            rel = os.path.relpath(d, root).replace(os.sep, "/")
            dirs[:] = sorted(x for x in dirs if x != "__pycache__" and rel + "/" + x not in EXEMPT_DIRS)
            found += [rel + "/" + n for n in sorted(names)]
    return found


def exempt_path(p, folders=EXEMPT_DIRS):
    return "__pycache__" in p.split("/") or any(p.startswith(e + "/") for e in folders)


def rule_files(root, book):
    """(text files to judge, files skipped by a binary suffix): one pass, the predicate is ratchets.is_binary (L-423PKP).
    Only tracked files are judged (L-517LOQ); with git unavailable the tree is walked and one line says so."""
    import ratchets  # late: ratchets imports words at its top
    product = book.cfg["product_root"]
    tops = WALK_TOPS + ((product,) if product else ())
    got = ratchets.tracked(root, tops)  # L-517LOQ: an ignored local build was read as a rule file; None: git cannot say
    if got is None:
        print("words: git ls-files unavailable, walked the tree")
        got = walked_files(root, tops)
    else:
        got = [p for p in got if not exempt_path(p)]
    apart = REGS + (book.cfg["product_design"],)  # registry records and the design page have their own judges
    keep = [p for p in ["CLAUDE.md"] + got if p not in apart and os.path.isfile(os.path.join(root, p))]
    skipped = [p for p in keep if ratchets.is_binary(p)]
    return [p for p in keep if p not in skipped], skipped


def general(rel, cfg):
    """A file of the forge, not of the project."""
    import project
    return not project.covers(cfg["project_files"], rel)


def mismatch(rel, scope, cfg):
    product = cfg["product_root"]
    if product and rel.startswith(product + "/"):
        return scope == "forge"
    return bool(cfg["forge_home"] and product) and scope != "forge"  # outside the home a page may cite the product's scope


def superseded_cite(rel, where, rid, book):
    """A citation of a superseded record. Outside the home, a shipped word the home replaced by one that did not ship is listed."""
    newer = superseded(book.records)[rid]
    outside = not book.cfg["forge_home"] and rid in book.shipped and newer not in book.shipped
    if outside and general(rel, book.cfg):
        return [], ["%s superseded by %s" % (where, newer)]
    return ["%s superseded by %s %s" % (where, newer, SUPERSEDED_DOOR)], []


def cite_findings(rel, n, rid, book):
    """(red, listed) for one cited id: missing, superseded, scope unknown, scope mismatch (red only when the owner named it)."""
    rec, where = by_id(book.records).get(rid), "%s:%d: %s" % (rel, n, rid)
    if not re.fullmatch(journal.id_form(rid[0]), rid):
        return ["%s malformed id; %s" % (where, id_door(rid[0]))], []
    if rec is None:
        return ["%s no such record %s" % (where, NO_RECORD_DOOR)], []
    if rid in superseded(book.records):
        return superseded_cite(rel, where, rid, book)
    scope = rec.get("scope")
    if rid in book.shipped and not book.cfg["forge_home"]:  # its scope speaks of the home
        return [], []
    if scope == "unknown":
        return [], [where + " scope unknown: for the owner"]
    if rel != WORKLIST and scope != "both" and mismatch(rel, scope, book.cfg):
        msg = where + " scope mismatch (record scope: %s)" % scope
        return ([msg], []) if rec.get("scope_by") == "owner" else ([], [msg + ", named by the %s: for the owner" % rec.get("scope_by")])
    return [], []


def line_findings(rel, n, line, book):
    """(red, listed, citations) of one text line."""
    red, listed, ids = [], [], ["%s-%s" % m.groups() for m in CITE_RE.finditer(line)]
    for rid in ids:
        r, li = cite_findings(rel, n, rid, book)
        red, listed = red + r, listed + li
    red += ["%s:%d: decision cited as owner's word: %s" % (rel, n, g) for g in CASE_W_RE.findall(line) if any(m.group(1) == "D" for m in CITE_RE.finditer(g))]
    return red, listed, len(ids)


def exist_findings(where, text, records, super_red, skip=()):
    """L-119, L-38, L-85: (red, listed, count) of the W-/D- ids in one text judged for existence only; a superseded id is red
    when super_red (the product design, an open record), else listed (a closed record, a history note, a registry record)."""
    red, listed, sup, known = [], [], superseded(records), by_id(records)
    ids = ["%s-%s" % m.groups() for m in CITE_RE.finditer(text)]
    for rid in ids:
        if rid in skip:  # F1 (t-9572): a record citing itself or the id it supersedes is not a finding
            continue
        if not re.fullmatch(journal.id_form(rid[0]), rid):
            red.append("%s: %s malformed id; %s" % (where, rid, id_door(rid[0])))
        elif rid not in known:
            red.append("%s: %s no such record %s" % (where, rid, NO_RECORD_DOOR))
        elif rid in sup:
            (red if super_red else listed).append("%s: %s superseded by %s %s" % (where, rid, sup[rid], SUPERSEDED_DOOR))
    return red, listed, len(ids)


def worklist_record_findings(rel, n, rec, book):
    """(red, listed, count) of one work-list record: an open record is judged as a rule line (liveness); a closed one, and every
    history note, for existence only (L-38, L-85)."""
    red, listed, count = [], [], 0
    closed = rec.get("state") in CLOSED
    for k, t in judged_texts(rec):
        if closed:
            r, li, c = exist_findings("%s:%d" % (rel, n), t, book.records, False)
        else:
            r, li, c = line_findings(rel, n, t, book)
        red, listed, count = red + r, listed + li, count + c
    for h in rec.get("history") or []:
        for t in (v for v in h.values() if isinstance(v, str)) if isinstance(h, dict) else []:
            r, li, c = exist_findings("%s:%d" % (rel, n), t, book.records, False)
            red, listed, count = red + r, listed + li, count + c
    return red, listed, count


def worklist_findings(root, rel, book):
    """The work list is one JSON record per line: a line that is not a record (head, tail) is judged as a rule line."""
    red, listed, count = [], [], 0
    for n, line in enumerate(text_lines(root, rel) or [], 1):
        try:
            rec = json.loads(line.strip().rstrip(","))
        except ValueError:
            rec = None
        if isinstance(rec, dict) and "state" in rec:
            r, li, c = worklist_record_findings(rel, n, rec, book)
        else:
            r, li, c = line_findings(rel, n, line, book)
        red, listed, count = red + r, listed + li, count + c
    return red, listed, count


def design_findings(root, book):
    """L-119: workers read the product design as live, so a missing or superseded id there is red (no scope judgement)."""
    red, listed, count = [], [], 0
    design = book.cfg["product_design"]
    if design is None:
        return red, ["this project keeps no product design: not judged"], count
    lines = text_lines(root, design)
    if lines is None:  # F2 (t-9572): absent reads as not judged, never as silently green
        return red, ["product design absent: not judged"], count
    for n, line in enumerate(lines, 1):
        r, li, c = exist_findings("%s:%d" % (design, n), line, book.records, True)
        red, listed, count = red + r, listed + li, count + c
    return red, listed, count


def citation_findings(root, book, judged=frozenset()):
    """judged: the general files held_back has read; a second judge would print a second door for the same id."""
    red, listed, count = [], [], 0
    import ratchets
    files, skipped = rule_files(root, book)
    listed += [ratchets.listed_row(skipped)] * bool(skipped)
    for rel in (f for f in files if f not in judged):
        if rel == WORKLIST:
            r, li, c = worklist_findings(root, rel, book)
            red, listed, count = red + r, listed + li, count + c
            continue
        # ids are ASCII: a non-UTF-8 file is still judged (B3-3); an unreadable file holds no rule text
        for n, line in enumerate(text_lines(root, rel) or [], 1):
            r, li, c = line_findings(rel, n, line, book)
            red, listed, count = red + r, listed + li, count + c
    if book.cfg["product_design"] not in judged:
        r, li, c = design_findings(root, book)
        red, listed, count = red + r, listed + li, count + c
    return red, listed, count


class CannotJudge(Exception):
    """check has nothing to judge by (exit 2), which is not a red: a BOOT line met no plan copy, the home no general file."""


def boot_line(root, s, page):
    """The class of one BOOT line: an exempt marker, `ok`, or the red text (B1's classes: plan, exempt, order of work; no word class)."""
    m = re.search(r"\(plan (\S+)\)$", s)
    # t-2025 F3, t-2028 F5: the page states principles, her words stay records; a W or D id anywhere is refused
    kinds = {c.group(1) for c in CITE_RE.finditer(s)}
    if "W" in kinds:
        return "owner word on BOOT: cite the plan item that states the rule"
    if "D" in kinds:
        return "decision cited as owner's word"
    # t-2030 F6: ids are read before the exempt patterns, so an exempt line holding an id is refused too
    for i, pat in enumerate(EXEMPT):
        if pat.fullmatch(s):
            return "exempt:%d" % i
    # N9 (K-i): any other `phase <n>:` or `state:` line is a second copy of the order of work
    if re.match(r"(phase \d+|state):", s):
        return "order of work on BOOT: it lives in forge/worklist.yaml (door: a milestone or number through worklist.py)"
    if m:
        return {True: "ok", False: "plan id absent: " + m.group(1), None: "plan copy unreadable"}[plan_key_ok(root, m.group(1), page)]
    # a BOOT (P<n>) is judged by principle_findings (BOOT is in P_FILES): a second reader printed the red line twice
    return "ok"


def boot_findings(root, page):
    """(red, listed) for forge/BOOT.md: absent -> `BOOT not written yet`, no line checked."""
    lines = text_lines(root, BOOT)
    if lines is None:
        return [], ["BOOT not written yet"]
    red, seen, listed = [], [0, 0], []
    for n, s in enumerate((x.strip() for x in lines), 1):
        c = boot_line(root, s, page) if s and not s.startswith("#") else "ok"
        if c == "plan copy unreadable" and page is None:
            listed = ["%s: plan keys not judged: this project keeps no plan page" % BOOT]
        elif c == "plan copy unreadable":
            raise CannotJudge("%s:%d: plan copy %s unreadable" % (BOOT, n, page))  # B3-4: a key is never judged on no data
        elif c.startswith("exempt:"):
            seen[int(c[7:])] += 1
        elif c != "ok":
            red.append("%s:%d: %s" % (BOOT, n, c))
    red += ["%s: exempt line %d must stand exactly once, found %d" % (BOOT, i + 1, k) for i, k in enumerate(seen) if k != 1]
    return red, listed


def principle_keys(root):
    """({key: "<file>:<line>"}, red) over both files; a key standing twice is red, both places named. The general file absent:
    None. The project's absent: a project with no principle of its own."""
    if text_lines(root, PRINCIPLES) is None:
        return None, ["%s: absent: no P<n> citation can resolve (door: restore it from git)" % PRINCIPLES]
    first, red = {}, []
    for rel in P_BOOKS:
        for n, line in enumerate(text_lines(root, rel) or [], 1):
            m, here = P_LINE_RE.match(line), "%s:%d" % (rel, n)
            if m and first.setdefault(m.group(1), here) != here:
                red.append("%s: %s stands twice, first at %s (door: keep one; a new principle takes a number not used yet)"
                           % (here, m.group(1), first[m.group(1)]))
    return first, red


def principle_cites(root):
    """(file, line, key) of every P<n> in the walked pages; the key that opens a principle's own line is no citation."""
    pages = list(P_FILES)
    for folder in P_DIRS:
        top = os.path.join(root, folder)
        pages += [folder + "/" + n for n in sorted(os.listdir(top)) if n.endswith(".md")] if os.path.isdir(top) else []
    for rel in pages:
        for n, line in enumerate(text_lines(root, rel) or [], 1):
            own = P_LINE_RE.match(line) if rel in P_BOOKS else None
            for key in P_CITE_RE.findall(line[own.end():] if own else line):
                yield rel, n, key


def principle_findings(root, cfg):
    """(red, listed, count): every P<n> of the walked pages stands in one of the two files; P05 is not P5 (keys are literal)."""
    first, red = principle_keys(root)
    cites = list(principle_cites(root))
    if first is None:
        return red, [], len(cites)
    red += ["%s:%d: %s no such principle in %s or %s %s" % (c + P_BOOKS + (P_DOOR,)) for c in cites if c[2] not in first]
    held = ["%s:%d: %s" % c for c in cites if cfg["forge_home"] and general(c[0], cfg) and first.get(c[2], "").startswith(OWN_PRINCIPLES)]
    note = ["general files cite principles that do not ship (door: say it in the rule's own words): " + ", ".join(held)] if held else []
    return red + note, [], len(cites)


def judged_texts(rec):
    """F7 (t-9285 fix round), widened by one-tracker N3 (K-g, I9): the ONE walk of a record's judged text: (top-level field, text) for
    every str reached through dict and list values at any depth (executed_in, rests_on; refs[].title, question.context, owner_source,
    agent_source, repeats[].source, probe.action of a work-list record). The top-level `history` is skipped: worklist_record_findings
    judges it for existence only. Dict keys are never judged. Both judges use it."""
    def walk(v):
        if isinstance(v, str):
            yield v
        elif isinstance(v, dict):
            for x in v.values():
                yield from walk(x)
        elif isinstance(v, list):
            for x in v:
                yield from walk(x)
    for k, v in rec.items():
        if k != "history":
            for t in walk(v):
                yield k, t


def carrier_name(tok, root):
    """The carrier file of a `file:line` token, normalised and repo-relative (an in-repo absolute path made relative); None when
    it lies outside the repository. The one derivation of carrier_exempt and twin_note (t-9940JGZ F3: a copy dropped the relative step)."""
    name = tok.rsplit(":", 1)[0].replace("\\", "/")
    if name.startswith("/"):  # the tokenizer starts a token after a drive colon, so no token carries a drive letter
        # relpath reads it on the current folder's drive and raises when root is on another: it gets root's drive
        name = os.path.relpath(os.path.splitdrive(os.path.abspath(root))[0] + name, root).replace("\\", "/")
        if name.startswith("../") or name == "..":
            return None
    return os.path.normpath(name).replace("\\", "/")


def carrier_exempt(tok, root, pinned):
    """A line reference inside `carrier` passes only when its file is a pinned row of forge/specs/SOURCES.md (`pinned`: repo-relative
    paths) or lies outside the repository (an absolute path not under `root`); a carrier into a living file is judged."""
    name = carrier_name(tok, root)
    if name is None:
        return True
    return name in pinned or twin_state(name, root) == "archived"


def archive_twin(name):
    """forge/specs/<rest> -> forge/archive/<rest> (reviews/ and recon/ included: one rule); None for any other path. Slimming
    pass 3: moved history is outside every check but "the path exists", so a line number after it is not judged."""
    return "forge/archive/" + name[len("forge/specs/"):] if name.startswith("forge/specs/") else None


def twin_state(name, root):
    """`archived` (absent under forge/specs, present at its archive twin), `absent` (at neither), else None."""
    twin = archive_twin(name)
    if twin is None or os.path.exists(os.path.join(root, name)):
        return None
    return "archived" if os.path.exists(os.path.join(root, twin)) else "absent"


def twin_note(k, tok, root):
    """The two paths a `carrier` line reference into a vanished spec names, for the red text; empty for any other field or token."""
    name = carrier_name(tok, root) if k == "carrier" else None
    return " (absent at %s and at %s)" % (name, archive_twin(name)) if name and twin_state(name, root) == "absent" else ""


def line_refs(rec, root, pinned, tokens_of):
    """[(field, token)] of the line references the judges refuse: every judged text, `carrier` tokens minus carrier_exempt."""
    return [(k, tok) for k, t in judged_texts(rec) for _, tok in tokens_of(t)
            if not (k == "carrier" and carrier_exempt(tok, root, pinned))]


def line_ref_problems(root, rec):
    """L-56: a record text holding a file-and-line reference is refused by the one judge (refs), as worklist.py::text_check does.
    Fail closed: a judge that cannot answer lets nothing through."""
    try:
        import refs  # lazy: refs imports words
        pinned = refs.pinned_sources(root)
        return ["%s cites a line reference %s%s: write path::symbol or a key, never a line number" % (k, tok, twin_note(k, tok, root))
                for k, tok in line_refs(rec, root, pinned, refs.line_ref_tokens)]
    except Exception as e:
        return ["cannot judge line references: %s" % e]


def registry_findings(records, earlier=(), scopes=None, shipped=frozenset()):
    """Shape of every record, in order, and the listed decisions that rest on a superseded word. `earlier` are records known before
    the first one (those whose id stands in `records` are left out): seen, not judged. `scopes`: the legal scope words, None leaves
    the value unjudged. Of a record in `shipped` any scope word passes and `executed_in` is not judged: both speak of the home."""
    mine = {str(r.get("id")) for r in records}
    before = [r for r in earlier if str(r.get("id")) not in mine]
    every = before + list(records)
    red, listed, known, sup = [], [], by_id(before), superseded(every)
    for r in records:
        theirs = str(r.get("id")) in shipped
        word = isinstance(r.get("scope"), str) and r.get("scope")
        red += ["%s: %s" % (r.get("id"), p) for p in problems(r, known, None if theirs and word else scopes)]
        known[str(r.get("id"))] = r
        rests = r.get("rests_on") if isinstance(r.get("rests_on"), list) else []
        listed += ["%s rests on %s, superseded by %s" % (r.get("id"), w, sup[w]) for w in rests if w in sup]
        for k, t in judged_texts(r):  # L-119: ids inside text, basis, executed_in, open: missing red, superseded listed
            if k in REC_FIELDS and not (theirs and k == "executed_in"):
                r1, l1, _ = exist_findings("%s: %s" % (r.get("id"), k), t, every, False, (r.get("id"), r.get("supersedes")))
                red, listed = red + r1, listed + l1
    return red, listed


def cites_record(rel, rid, known):
    """The one judge of a token in a general file, for check and for the build. Outside forge/tests/ every one cites a record.
    Inside, one a registry holds whose number has two digits or more: so a made-up id is told apart by its form and the
    registries, with no list; a real one-digit id in a test is not seen."""
    return not rel.startswith(TESTS) or rid in known and re.match(r"\d\d", rid[2:]) is not None


def cites_in(rel, lines, known):
    """[(file, line, id)] of the records the lines of a general file cite; known: the ids both registries hold."""
    return [(rel, n, "%s-%s" % m.groups()) for n, line in enumerate(lines, 1) for m in CITE_RE.finditer(line)
            if cites_record(rel, "%s-%s" % m.groups(), known)]


def general_cites(root, cfg, known):
    """(the files read, their citations) over the forge's general files, or None when git cannot list them. Wider than
    rule_files on purpose: a skill cites records and `check` does not walk it."""
    import project  # late: a hook loads this module beside journal.py alone
    import ratchets
    import ties
    tracked = ratchets.tracked(root)
    if tracked is None:
        return None
    read, found = set(), []
    for rel in tracked:
        if not project.covers(ties.GENERAL, rel) or not general(rel, cfg) or exempt_path(rel, UNWALKED) or rel in REGS or ratchets.is_binary(rel):
            continue
        lines = text_lines(root, rel)
        if lines is not None:
            read.add(rel)
            found += cites_in(rel, lines, known)
    return read, found


def held_back(root, halves, cfg):
    """(the general files judged, red, listed): at the home a general file cites no record."""
    if not cfg["forge_home"]:
        return set(), [], []
    got = general_cites(root, cfg, set(by_id(joined(halves))))
    if got is None:
        if os.path.lexists(os.path.join(root, ".git")):  # a repository whose git does not answer: its files are not judged
            raise CannotJudge("general files: git cannot list them (door: run git ls-files here and mend what it says)")
        return set(), [], ["general files: git cannot list them, what they cite is not judged"]
    read, cites = got
    if not read:  # git lists nothing where nothing is added yet: no file judged is no green
        raise CannotJudge("general files: 0 read (door: git add the files of the forge)")
    return read, ["%s:%d: %s: a general file cites no record (door: %s)" % (c + (CITE_DOOR,)) for c in cites], []


def pair_findings(root, halves, cfg):
    """(red, listed) of the two files against each other; a project has no forge file, so its absence is said at the home only."""
    home = cfg["forge_home"]
    listed = ["%s absent: read as empty" % FORGE_REG] if home and not os.path.lexists(os.path.join(root, FORGE_REG)) else []
    return [both_finding(i, halves, home) for i in in_both(halves)], listed


def settings(root):
    import project
    return project.read(root, SETTINGS_KEYS)


def check(root):
    import project
    try:
        cfg = settings(root)
    except project.Broken as e:
        print("cannot judge: %s" % e)
        return 2
    halves, err = read_halves(root)
    if err:
        print("cannot judge: " + err)
        return 2
    book = Book(joined(halves), set(by_id(halves.forge)), cfg)
    try:
        judged, r5, l5 = held_back(root, halves, cfg)
        r1, l1 = registry_findings(book.records, scopes=scopes_of(cfg["product_scope"]),
                                   shipped=frozenset() if cfg["forge_home"] else book.shipped)
        (r2, l2, count), (r3, l3) = citation_findings(root, book, judged), boot_findings(root, cfg["plan_page"])
    except CannotJudge as e:
        print("cannot judge: " + str(e))
        return 2
    r0, l0 = pair_findings(root, halves, cfg)
    r4, l4, pcount = principle_findings(root, cfg)
    print("%d citations\n%d principle citations" % (count, pcount))
    if judged:
        print("general files: %d read, %d citations" % (len(judged), len(r5)))
    for tag, rows in (("red", r0 + r1 + r2 + r3 + r4 + r5), ("listed", l0 + l1 + l2 + l3 + l4 + l5)):
        for row in rows:
            print("%s: %s" % (tag, row))
    return 1 if r0 + r1 + r2 + r3 + r4 + r5 else 0


DRIVER_NAME = "forge-store"
DRIVER = '"%s" -B forge/tools/worklist.py merge %s%%O %%A %%B %%P'  # git's own placeholders; the script path resolves at the work-tree top
DRIVER_READ = ("config", "--get-regexp", "^merge[.]" + DRIVER_NAME)  # one git call for the three keys
DOOR = ("door: %s; remove the cause named above; run the git command again. A true conflict: set the record on one side to agree. "
        "A seal: worklist.py reseal --reason on that side (words: rewrite by words.render or restore from git). A clash (unreachable "
        "under tagged ids): the Lead removes the record on one side by hand, then worklist.py reseal --reason (words: rewrite by "
        "words.render), commits.")
ABORT_ANY = "git merge --abort (a cherry-pick, revert or rebase: its own --abort)"
# measured (git 2.43.0, t-9744 E4, t-9752): each stopped operation leaves its own ref; squash, stash pop, am -3 leave none (a residual)
IN_PROGRESS = (("MERGE_HEAD", "git merge --abort"), ("CHERRY_PICK_HEAD", "git cherry-pick --abort"),
               ("REVERT_HEAD", "git revert --abort"), ("REBASE_HEAD", "git rebase --abort"))


def driver_want(inner=""):
    return DRIVER % (sys.executable.replace("\\", "/"), inner)


def driver_keys():
    """(key, value) in the order they are written: with `recursive` alone git falls back to its text merge, so it is last."""
    name = DRIVER_NAME + "-inner"
    return [("merge.%s.driver" % name, driver_want("--inner ")), ("merge.%s.driver" % DRIVER_NAME, driver_want()),
            ("merge.%s.recursive" % DRIVER_NAME, name)]


def driver_gaps(text):
    """The pairs of driver_keys that the output of DRIVER_READ does not hold, in writing order: the one judge of the config."""
    have = dict(line.partition(" ")[::2] for line in text.splitlines())
    return [(k, v) for k, v in driver_keys() if have.get(k, "").strip() != v]


def merge_block(root):
    """Refusal text while a git operation is stopped in this tree, else None. No repository -> None; another git failure
    -> told `merge state not judged`, None (as journal.linked: the write goes on, CI's check --base behind it)."""
    hit = None
    for ref, abort in IN_PROGRESS:
        rc, _, why = journal.git_rc(root, ["rev-parse", "-q", "--verify", ref], ok=(0, 1))
        if rc is None:
            if journal.NO_REPO not in why:
                print("merge state not judged: %s" % why)
            return None
        if rc == 0:
            hit = "%s present: a git operation is in progress in this tree; no store write until it ends. %s" % (ref, DOOR % abort)
            break
    if hit is None:
        return None
    rc, out, why = journal.git_rc(root, list(DRIVER_READ), ok=(0, 1))
    if rc is None:
        return hit + "\ndriver config not read: %s" % why
    for key, value in driver_gaps(out):
        hit += "\nthe stores' merge driver is not set here: git config %s '%s'" % (key, value)
    return hit


def unseen_move(rid, side, rel):
    """The door when git names no commit of a side, so a move there cannot be told from a loss."""
    head = ("%s: present at the base, gone on %s; git names no commit of that side here or its %s cannot be read, so a move to "
            "%s cannot be seen " % (rid, side, OTHER[rel], OTHER[rel]))
    if rel == REG:
        return head + ("(door: use git merge in place of a rebase or cherry-pick; or run words.py promote %s in the main checkout "
                       "on the side that still holds it, commit, repeat; a broken %s: restore it from git on that side)"
                       % (rid, FORGE_REG))
    return head + ("(door: a revert of a promote: see that %s stands in %s, take its line out of %s keeping the form of words.render, "
                   "git add both files, continue; if it does not stand there, abort)" % (rid, REG, FORGE_REG))


def judge_base(b, sides, rel):
    """(changes, losses, moved) of one record of the base. sides: (name, records, the other registry's records or None) per side.
    Moved means the same bytes were read in the other registry of the side it is gone from."""
    rid, probs, lost, unknown, moved = str(b.get("id")), [], [], [], False
    for name, side, other in sides:
        here = by_id(side).get(rid)
        if here is not None:
            if here != b:
                probs.append("%s: changed on %s outside words.py" % (b.get("id"), name))
        elif other is None:
            unknown.append(name)
        elif same(by_id(other).get(rid), b):
            moved = True
        else:
            differs = "; %s holds other bytes" % OTHER[rel] if rid in by_id(other) else ""
            lost.append("%s: present at the base, gone on %s%s" % (b.get("id"), name, differs))
    if not moved:
        lost += [unseen_move(rid, name, rel) for name in unknown]
    return probs, lost, moved and not lost and not probs


def merge3(base, ours, theirs, others=(None, None), inner=False, rel=REG):
    """N1 (landing): the registry's three-way merge, pure: (records, problems). base None or [] = absent. Records are append-only:
    ours, then theirs' records ours lacks in theirs' order; a base record changed or lost on a side is a problem, never merged, one
    moved to the other registry leaves the result. `others`: the other registry's records on our side and on theirs, None unread;
    `rel`: the file merged. inner: git's virtual base keeps what is gone, the outer merge judges it."""
    base, problems, kept, moved = base or [], [], [], set()
    mine, old = by_id(ours), by_id(base)
    sides = (("ours", ours, others[0]), ("theirs", theirs, others[1]))
    for b in base:
        rid = str(b.get("id"))
        changed, gone, out = judge_base(b, sides, rel)
        problems += changed + ([] if inner else gone)
        if inner and rid not in mine and rid not in by_id(theirs):
            kept.append(b)
        if out and not inner:
            moved.add(rid)
    merged = list(ours) + kept
    for r in theirs:
        rid = str(r.get("id"))
        if rid not in mine:
            merged.append(r)
        elif mine[rid] != r and rid not in old:
            problems.append("%s: clash, two different records" % rid)
    merged = [r for r in merged if str(r.get("id")) not in moved]
    seen = list(by_id((others[0] or []) + (others[1] or [])).values())
    own = set(registry_findings(ours, others[0] or ())[0]) | set(registry_findings(theirs, others[1] or ())[0])
    return merged, problems + [m for m in registry_findings(merged, seen)[0] if m not in own]


linked_worktree = journal.linked  # B14 rule 4: the journal's one rule (L-50); a git failure is told, never a silent False


def parse_record(raw):
    try:
        rec = json.loads(raw.decode("utf-8"))
    except UnicodeDecodeError as e:
        return None, "input is not UTF-8 (line %d)" % (raw[:e.start].count(b"\n") + 1)
    except ValueError as e:
        return None, "input is not JSON (%s)" % e
    return (rec, None) if isinstance(rec, dict) else (None, "input is not one JSON object")


STAND_IN = "words-judge-only"  # judges a record with no session; never written (I2)


def judged_record(rec, records, session):
    """(problems, rec as judged under the id it would get, STAND_IN-tagged with no session); a given id is named."""
    bad = ["omit id: words.py issues it"] if "id" in rec else []
    bad += not_come_problems(rec.get("date"))
    judged = {k: v for k, v in rec.items() if k != "id"}
    if rec.get("kind") in KINDS:
        prefix = "W" if rec["kind"] == "word" else "D"
        judged["id"] = journal.next_id(prefix, [r.get("id") for r in records], session or STAND_IN)
    return bad, judged


class Held(PermissionError):
    """replace_file gave up; the text is the refusal both tools print."""


def replace_file(path, raw):
    """Write path through path.tmp. Windows refuses a replace while another program reads the file (t-11492ZSB: the board's read
    ended `worklist.py set` with a traceback, the change lost and the .tmp left)."""
    with open(path + ".tmp", "wb") as fh:
        fh.write(raw)
    for wait in (0.05, 0.2, 1, None):  # the waits of memory.write_atomic
        try:
            return os.replace(path + ".tmp", path)
        except PermissionError:
            if wait is None:
                with contextlib.suppress(OSError):
                    os.remove(path + ".tmp")
                raise Held("%s is held open by another program; nothing written, run it again" % path)
            time.sleep(wait)


def write_registry(root, rel, records):
    """The one place a registry is rewritten."""
    replace_file(os.path.join(root, rel), render(records).encode("utf-8"))


def create_empty(root, rel=REG, text=None):
    """Create a store that is not there; None, or why nothing was written (an empty file counts as existing)."""
    try:
        with open(os.path.join(root, rel), "xb") as fh:
            fh.write((render([]) if text is None else text).encode("utf-8"))
    except FileExistsError:
        return "%s exists: restore it from git, or remove it yourself" % rel
    return None


def add_scopes(root, word):
    """(the legal scope words for a new record, problems). The data file is read only when the answer depends on it."""
    if word in SCOPES:
        return SCOPES, []
    import project
    try:
        return scopes_of(project.read(root, ("product_scope",))["product_scope"]), []
    except project.Broken as e:
        return None, [str(e)]


def append(root, rec, session, pre=()):
    """Write rec, or name every problem in one refusal (L-458WAS); `pre`: add's own (the session)."""
    raw, err = read_raw(root)
    # CRLF is how git checks the file out under autocrlf: judged as LF, and the write below is LF (git converts back)
    records, err = (None, err) if err else parse_bytes(raw, REG, True)
    shipped, why = read_half(root, FORGE_REG)
    probs, judged = list(pre) + [e for e in (err, why) if e], None
    if not err and not why:
        every = shipped + records  # one id space
        bad, judged = judged_record(rec, every, session)
        scopes, broken = add_scopes(root, judged.get("scope"))
        probs += bad + broken + problems(judged, by_id(every), scopes) + line_ref_problems(root, judged)
        new = {k: judged[k] for k in ORDER if k in judged}
        try:
            render(records + [new]).encode("utf-8")
        except UnicodeEncodeError:
            probs.append("text is not encodable as UTF-8")
    if probs:
        print("refused: " + refusal_text(probs))
        return 2
    write_registry(root, REG, records + [new])
    print("added %s" % judged["id"])
    line = cards_line(root, judged)
    if line:
        print(line)
    return 0


def cards_line(root, rec):
    """card: t-11225CWD. The open cards the new record names, or None; the record is written already, so this never refuses."""
    try:
        import worklist  # late: worklist imports this module
        data, err = worklist.read_store(root)
        cards = worklist.named_by(data["records"], rec) if data else []
    except Exception as e:  # a broken work list or tool is said, never a failed add
        cards, err = [], str(e)
    if err:
        return "open cards it names: unknown -- %s" % err
    return "open cards it names: " + ", ".join(cards) if cards else None


def barred(root):
    """Why no registry is written in this tree now, or None."""
    if linked_worktree(root):
        return "%s is a linked worktree; the registry is written in the main checkout only: %s" % (root, journal.door(root, "words"))
    return merge_block(root)


def locked(root, fn):
    """fn() under the journal's lock; 1 when it stays busy."""
    os.makedirs(journal.jdir(root), exist_ok=True)
    lock = os.path.join(journal.jdir(root), ".lock")
    fd = journal.take_lock(lock)
    if fd is None:
        print("registry busy: %s held for over %d s, nothing written" % (lock, journal.LOCK_WAIT_S))
        return 1
    try:
        return fn()
    except Held as e:
        print("refused: %s" % e)
        return 2
    finally:
        journal.release_lock(fd)


def add(root, raw, session=None):
    why = barred(root)
    if why:
        print("refused: " + why)
        return 2
    pre = []
    try:
        session = journal.session_id(session)
    except journal.Refused as e:
        pre, session = [str(e)], None  # named with the record's problems; never written (I2)
    rec, err = parse_record(raw)
    if err:
        print("refused: " + refusal_text(pre + [err]))
        return 2
    return locked(root, lambda: append(root, rec, session, pre))


def named_ids(rec):
    """(field, id) of every record a record names where a check judges ids."""
    if isinstance(rec.get("supersedes"), str):
        yield "supersedes", rec["supersedes"]
    rests = rec.get("rests_on")
    for x in rests if isinstance(rests, list) else []:
        if isinstance(x, str):
            yield "rests_on", x
    for key, text in judged_texts(rec):
        if key in REC_FIELDS:
            for m in CITE_RE.finditer(text):
                yield key, "%s-%s" % m.groups()


def closure(ids, records):
    """(the ids reached from `ids`, problems): a record moves with what it names."""
    known, reached, todo, probs = by_id(records), set(), list(ids), []
    while todo:
        rid = todo.pop()
        if rid in reached or rid not in known:
            continue
        reached.add(rid)
        for field, named in named_ids(known[rid]):
            if named in known:
                todo.append(named)
            else:
                probs.append("%s: %s names %s, which stands in neither %s nor %s (door: restore that record from git, or the "
                             "Lead records a newer one in place of %s)" % (rid, field, named, REG, FORGE_REG, rid))
    return reached, probs


def canonical_halves(root):
    """(Halves, problems) for a writer of both files; an absent forge file is never created: it may have held records."""
    found, probs = [], []
    for rel in REGS:
        raw, err = read_raw(root, rel)
        records, err = (None, err) if err else parse_bytes(raw, rel, True)
        if err:
            err += (" (door: repair the line it names, or restore the file from git)" if os.path.lexists(os.path.join(root, rel))
                    else " (door: restore it from git)")
        probs += [err] if err else []
        found.append(records)
    return (None, probs) if probs else (Halves(*found), [])


def cited_ids(root, cfg, halves):
    """The live records of the project's file that general files cite, or None when git cannot list them; a superseded one is named."""
    got = general_cites(root, cfg, set(by_id(joined(halves))))
    if got is None:
        return None
    cites = got[1]
    own, shipped, newer = by_id(halves.own), by_id(halves.forge), superseded(joined(halves))
    for rel, n, rid in cites:
        if rid in own and rid in newer:
            print("%s:%d: %s superseded by %s: not moved %s" % (rel, n, rid, newer[rid], SUPERSEDED_DOOR))
        if rid not in own and rid not in shipped:
            print("%s:%d: %s no such record" % (rel, n, rid))
    return sorted({rid for _, _, rid in cites if rid in own and rid not in newer})


def move_problems(ids, halves):
    """(the ids to move with their closure, every reason not to)."""
    own, shipped = by_id(halves.own), by_id(halves.forge)
    probs = ["%s stands in neither %s nor %s (door: name an id that words.py show prints)" % (i, REG, FORGE_REG)
             for i in ids if i not in own and i not in shipped]
    probs += ["%s already stands in %s (door: leave it out of the call)" % (i, FORGE_REG)
              for i in ids if i in shipped and i not in own]
    reached, more = closure(ids, joined(halves))
    probs += [both_finding(i, halves, True) for i in sorted(reached) if i in own and i in shipped and not same(own[i], shipped[i])]
    return reached, probs + more


def write_move(root, halves, reached, dry):
    """The receiving file first: a cut leaves equal copies, and the same command finishes."""
    shipped = by_id(halves.forge)
    moved = [r for r in halves.own if str(r.get("id")) in reached]
    ids = [str(r.get("id")) for r in moved]
    if not dry:
        write_registry(root, FORGE_REG, halves.forge + [r for r in moved if str(r.get("id")) not in shipped])
        write_registry(root, REG, [r for r in halves.own if str(r.get("id")) not in reached])
    print("%s %d: %s" % ("would promote" if dry else "promoted", len(moved), ", ".join(ids)))
    newer = superseded(joined(halves))
    for rid in ids:
        if rid in newer and newer[rid] not in reached and newer[rid] not in shipped:
            print("%s is superseded by %s, which stays in %s" % (rid, newer[rid], REG))


def move(root, ids, cited, dry):
    import project
    try:
        cfg = project.read(root, ("forge_home", "project_files"))
    except project.Broken as e:
        print("cannot judge: %s" % e)
        return 2
    if not cfg["forge_home"]:
        print("refused: the shipped registry changes only where the forge is developed (door: in this project the record stays in %s)" % REG)
        return 2
    halves, probs = canonical_halves(root)
    if probs:
        print("refused: " + refusal_text(probs))
        return 2
    if cited:
        ids = cited_ids(root, cfg, halves)
        if ids is None:
            print("cannot judge: git cannot list the files")
            return 2
        if not ids:
            print("nothing to move")
            return 0
    reached, probs = move_problems(ids, halves)
    if probs:
        print("refused: " + refusal_text(probs))
        return 2
    write_move(root, halves, reached, dry)
    return 0


def promote(root, ids, cited, dry):
    if bool(ids) == bool(cited):
        print("usage: words.py promote [--dry-run] (<id>... | --cited): name ids, or --cited, not both")
        return 2
    if dry:
        return move(root, ids, cited, True)
    why = barred(root)
    if why:
        print("refused: " + why)
        return 2
    return locked(root, lambda: move(root, ids, cited, False))


def lookup(root, rid, full):
    """show (full) or resolve: the record, or kind and live state."""
    halves, err = read_halves(root)
    if err:
        print("cannot judge: " + err)
        return 2
    if rid in in_both(halves):
        import project
        try:
            home = project.read(root, ("forge_home",))["forge_home"]
        except project.Broken as e:
            print("cannot judge: %s" % e)
            return 2
        print(both_finding(rid, halves, home))
        return 1
    records = joined(halves)
    rec = by_id(records).get(rid)
    if rec is None:
        print("%s: no such record" % rid)
        return 1
    if full:
        print(json.dumps(rec, ensure_ascii=False, indent=1))
        return 0
    newer = superseded(records).get(rid)
    print("%s %s %s" % (rid, rec.get("kind"), "live" if newer is None else "superseded by " + newer))
    return 0 if newer is None else 1


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--root", default=ROOT)
    sub = p.add_subparsers(dest="cmd", required=True)
    sub.add_parser("check")
    for name in ("show", "resolve"):
        sub.add_parser(name).add_argument("id")
    ap = sub.add_parser("add", epilog=add_help(), formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("file")
    ap.add_argument("--session", help="the session whose tag the issued id carries (else FORGE_SESSION)")
    pp = sub.add_parser("promote", help="move records into forge/forge-words.yaml (the forge's home only)")
    pp.add_argument("ids", nargs="*", metavar="id")
    pp.add_argument("--cited", action="store_true", help="every record of the project's file that a general file cites")
    pp.add_argument("--dry-run", action="store_true", help="say what would move, write nothing")
    a = p.parse_args(argv)
    if a.cmd == "promote":
        return promote(a.root, a.ids, a.cited, a.dry_run)
    if a.cmd == "check":
        return check(a.root)
    if a.cmd == "add":
        try:
            with (sys.stdin.buffer if a.file == "-" else open(a.file, "rb")) as fh:
                raw = fh.read()
        except OSError as e:
            print("refused: cannot read %s: %s" % (a.file, e.strerror or e))
            return 2
        return add(a.root, raw, a.session)
    return lookup(a.root, a.id, a.cmd == "show")


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    sys.exit(main())
