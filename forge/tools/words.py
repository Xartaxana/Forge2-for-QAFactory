# card: B3
"""Owner-words registry: forge/owner-words.yaml, schema words/2, written in JSON syntax (valid YAML) and read with json:
no PyYAML, as factory/data/secret-patterns.yaml. Card B3 (amended by B13, B14, B20).

words.py [--root D] check               every W-/D- citation in the rule files exists and is live; BOOT line classes;
                                        every P<n> in CLAUDE.md, forge/COORDINATOR.md, forge/BOOT.md, forge/rule-origins.md, .claude/agents/*.md
                                        resolves to one `- P<n>:` line of forge/PRINCIPLES.md (plan record S7)
words.py [--root D] show <id>           print the record
words.py [--root D] resolve <id>        print `<id> <kind> live|superseded by <id>`; exit 0 only for a live record (B20)
words.py [--root D] add <file|->        the ONE writer: a record as UTF-8 JSON, append-only, every bad field named (B14)

Exit: check 0 green (`listed:` lines are for the owner, never red), 1 red, 2 cannot judge (registry unreadable or absent,
or a BOOT `plan` line with the plan copy absent);
add 0 written, 1 registry busy, 2 refused. Importable: resolve_id(root, id) (B20), plan_key_ok(root, key) (B13: the one
resolver of `plan <h>[.<n>]` keys). Two residuals, known: a paraphrase entered as words is not detectable by code (the
critic compares `words` with the text at `carrier`); a citation inside forge/tests/ or forge/specs/ is not counted
(fixtures and history).
"""
import argparse
import datetime
import json
import os
import re
import sys

import journal  # one OS lock form with the journal (B14): take_lock, jdir, the linked-worktree rule

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
REG = "forge/owner-words.yaml"
PLAN = "forge/archive/20261125-forge2-light-factory-plan.md"  # slimming pass 3: history lives in forge/archive, keys still resolve there
BOOT = "forge/BOOT.md"
PRINCIPLES = "forge/PRINCIPLES.md"
P_FILES = ("CLAUDE.md", "forge/COORDINATOR.md", "forge/rule-origins.md", BOOT)  # plus .claude/agents/*.md; a missing file is skipped
P_CITE_RE = re.compile(r"\bP\d{1,2}\b(?!-\d)")  # t-2054: "fix P11-1" is a fix id, not a principle citation
P_LINE_RE = re.compile(r"- (P\d{1,2}):")
SCHEMA = "words/2"
KINDS = ("word", "decision")
SCOPES = ("factory", "forge", "both", "unknown")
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
CITE_RE = re.compile(r"(?<![\w-])([WD])-([1-9][A-Za-z0-9]*)\b")
CASE_W_RE = re.compile(r"\(case:\s*(W-[^)]*)\)")
# N9 (K-h): the one state line is a pointer to the work list; its text is the Architect's, an edit of it needs a new STATE_LINE
STATE_LINE = "state: order, milestones and priority of work -- forge/worklist.yaml"
EXEMPT = (re.compile(r"decided by the owner: forge/owner-words\.yaml"), re.compile(re.escape(STATE_LINE)))
# slimming pass 3 (archive scope): forge/archive is history, a cite there is never judged
EXEMPT_DIRS = ("forge/specs", "forge/tests", "forge/archive")
# B11: the work list holds forge and factory tasks alike, so a cite there is judged for existence and liveness, never for scope mismatch
WORKLIST = "forge/worklist.yaml"
FACTORY_DESIGN = "forge/FACTORY.md"  # L-119, L-204HOU: BOOT sends workers here; read as live, no scope judgement, so rule_files skips it (judged once)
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


def read_raw(root):
    """(bytes, error) of the registry file."""
    try:
        with open(os.path.join(root, REG), "rb") as fh:
            return fh.read(), None
    except OSError as e:
        return None, "%s: %s" % (REG, e.strerror)


def read_registry(root):
    """Return (records, error); error names file and line, and a half-read registry is never returned."""
    raw, err = read_raw(root)
    return (None, err) if err else parse_bytes(raw, REG, False)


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
    """B20: (kind, None) for a live record, (kind, <superseding id>) for a superseded one, None when absent or unreadable."""
    records, err = read_registry(root)
    rec = None if err else by_id(records).get(rid)
    return None if rec is None else (rec.get("kind"), superseded(records).get(rid))


def id_cause(root, rid, kinds=("word",)):
    """The one cause (F2, L-166JGZ): None when rid is a live record of the tree under root whose kind is in kinds, else why not.
    An absent or unreadable registry is a cause, never a pass. ratchets.resolve and the pre-push hook each add their own door."""
    found = resolve_id(root, rid)
    if found is None:
        return "not in %s or the registry is unreadable" % REG
    kind, newer = found
    if newer is not None:
        return "superseded by %s" % newer
    return None if kind in kinds else "kind %s, wants %s" % (kind, " or ".join(kinds))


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


def executed_problems(rec):
    ex = rec.get("executed_in")
    if not isinstance(ex, list) or not all(isinstance(x, str) and x for x in ex):
        return ["executed_in must be a list of non-empty strings"]
    return [] if ex else text_problem(rec, "open")


def common_problems(rec, known):
    out, rid, sup = [], rec.get("id"), rec.get("supersedes")
    pattern = ID_RE[rec["kind"]] if rec.get("kind") in KINDS else None
    if pattern is None:
        pass  # problems() names an unknown kind
    elif not (isinstance(rid, str) and pattern.fullmatch(rid)):
        out.append("id %r does not match %s" % (rid, pattern.pattern))
    elif rid in known:
        out.append("id %s exists: a record is never changed; write a new record with `supersedes`" % rid)
    out += date_problems(rec.get("date"))
    for key, allowed in (("scope", SCOPES), ("scope_by", WHO)):
        if rec.get(key) not in allowed:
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


def problems(rec, known):
    """Every bad field of one record, named; known maps the ids of the records before it."""
    kind = rec.get("kind")
    if kind not in KINDS:  # L-458WAS: the common fields are judged too
        either = FIELDS["word"] + FIELDS["decision"]
        return (["kind %r is not one of %s" % (kind, ", ".join(KINDS))] + ["unknown field %r" % k for k in rec if k not in either]
                + common_problems(rec, known))
    out = ["unknown field %r for kind %s" % (k, kind) for k in rec if k not in FIELDS[kind]]
    out += common_problems(rec, known)
    return out + (word_problems(rec) if kind == "word" else decision_problems(rec, known))


def add_help():
    """The record forms for `add --help`, built from the validator's constants: a decision's form was looked up in an old
    record each time (retros fc15f60e, ca8be048)."""
    who = " | ".join(WHO)
    needed = ["%s, required: %s" % (k, ", ".join(f for f in FIELDS[k] if f not in NOT_ALWAYS)) for k in KINDS]
    return "\n".join(["the record: one JSON object in UTF-8; no id is given (words.py issues it); unknown fields are refused"] + needed + [
        "  kind: " + " | ".join(KINDS),
        "  date: YYYY-MM-DD, optionally ~HH:MM",
        "  scope: " + " | ".join(SCOPES),
        "  scope_by: " + who,
        "  asked, carrier: non-empty text; no file-and-line reference in any text",
        "  executed_in: a list of paths of existing files that carry it out (add does not check that they exist)",
        "  open: required when executed_in is []; what is not done yet",
        "  words: the verbatim text, at most %d bytes" % WORDS_MAX,
        "  text: the decision's text",
        "  decided_by: " + who,
        "  rests_on: a list of existing W-ids only",
        "  basis: required when rests_on is []",
        "  supersedes: optional; the id of one earlier record not yet superseded"])


def plan_key_ok(root, key):
    """B13: does the plan key `<h>` or `<h>.<n>` resolve in the plan copy: exactly one `###` heading numbered h and, for
    h.n, exactly one item `n. ` under it. None when the plan copy is unreadable (a key is never judged on no data)."""
    lines = text_lines(root, PLAN)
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
            raw = fh.read()
        return raw.decode("utf-16" if raw[:2] in (b"\xff\xfe", b"\xfe\xff") else "utf-8", "replace").split("\n")
    except OSError:
        return None


WALK_TOPS = (".claude/agents", "forge", "factory")


def walked_files(root, tops):  # the old walk, kept for a root git cannot list (not a repository, git absent)
    found = []
    for top in tops:
        for d, dirs, names in os.walk(os.path.join(root, top)):
            rel = os.path.relpath(d, root).replace(os.sep, "/")
            dirs[:] = sorted(x for x in dirs if x != "__pycache__" and rel + "/" + x not in EXEMPT_DIRS)
            found += [rel + "/" + n for n in sorted(names)]
    return found


def exempt_path(p):
    return "__pycache__" in p.split("/") or any(p.startswith(e + "/") for e in EXEMPT_DIRS)


def rule_files(root):
    """(text files to judge, files skipped by a binary suffix): one pass, the predicate is ratchets.is_binary (L-423PKP).
    Only tracked files are judged (L-517LOQ); with git unavailable the tree is walked and one line says so."""
    import ratchets  # late: ratchets imports words at its top
    got = ratchets.tracked(root, WALK_TOPS)  # L-517LOQ: an ignored local build (factory/bin/...) was read as a rule file; None: git cannot say
    if got is None:
        print("words: git ls-files unavailable, walked the tree")
        got = walked_files(root, WALK_TOPS)
    else:
        got = [p for p in got if not exempt_path(p)]
    keep = [p for p in ["CLAUDE.md"] + got if p not in (REG, FACTORY_DESIGN) and os.path.isfile(os.path.join(root, p))]
    skipped = [p for p in keep if ratchets.is_binary(p)]
    return [p for p in keep if p not in skipped], skipped


def cite_findings(rel, n, rid, records):
    """(red, listed) for one cited id: missing, superseded, scope unknown, scope mismatch (red only when the owner named it)."""
    rec, where = by_id(records).get(rid), "%s:%d: %s" % (rel, n, rid)
    if not re.fullmatch(journal.id_form(rid[0]), rid):
        return ["%s malformed id; %s" % (where, id_door(rid[0]))], []
    if rec is None:
        return ["%s no such record %s" % (where, NO_RECORD_DOOR)], []
    if rid in superseded(records):
        return ["%s superseded by %s %s" % (where, superseded(records)[rid], SUPERSEDED_DOOR)], []
    scope = rec.get("scope")
    if scope == "unknown":
        return [], [where + " scope unknown: for the owner"]
    if rel != WORKLIST and scope != "both" and (scope == "forge") == rel.startswith("factory/"):
        msg = where + " scope mismatch (record scope: %s)" % scope
        return ([msg], []) if rec.get("scope_by") == "owner" else ([], [msg + ", named by the %s: for the owner" % rec.get("scope_by")])
    return [], []


def line_findings(rel, n, line, records):
    """(red, listed, citations) of one text line."""
    red, listed, ids = [], [], ["%s-%s" % m.groups() for m in CITE_RE.finditer(line)]
    for rid in ids:
        r, li = cite_findings(rel, n, rid, records)
        red, listed = red + r, listed + li
    red += ["%s:%d: decision cited as owner's word: %s" % (rel, n, g) for g in CASE_W_RE.findall(line) if any(m.group(1) == "D" for m in CITE_RE.finditer(g))]
    return red, listed, len(ids)


def exist_findings(where, text, records, super_red, skip=()):
    """L-119, L-38, L-85: (red, listed, count) of the W-/D- ids in one text judged for existence only; a superseded id is red
    when super_red (the factory design, an open record), else listed (a closed record, a history note, a registry record)."""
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


def worklist_record_findings(rel, n, rec, records):
    """(red, listed, count) of one work-list record: an open record is judged as a rule line (liveness); a closed one, and every
    history note, for existence only (L-38, L-85)."""
    red, listed, count = [], [], 0
    closed = rec.get("state") in CLOSED
    for k, t in judged_texts(rec):
        if closed:
            r, li, c = exist_findings("%s:%d" % (rel, n), t, records, False)
        else:
            r, li, c = line_findings(rel, n, t, records)
        red, listed, count = red + r, listed + li, count + c
    for h in rec.get("history") or []:
        for t in (v for v in h.values() if isinstance(v, str)) if isinstance(h, dict) else []:
            r, li, c = exist_findings("%s:%d" % (rel, n), t, records, False)
            red, listed, count = red + r, listed + li, count + c
    return red, listed, count


def worklist_findings(root, rel, records):
    """The work list is one JSON record per line: a line that is not a record (head, tail) is judged as a rule line."""
    red, listed, count = [], [], 0
    for n, line in enumerate(text_lines(root, rel) or [], 1):
        try:
            rec = json.loads(line.strip().rstrip(","))
        except ValueError:
            rec = None
        if isinstance(rec, dict) and "state" in rec:
            r, li, c = worklist_record_findings(rel, n, rec, records)
        else:
            r, li, c = line_findings(rel, n, line, records)
        red, listed, count = red + r, listed + li, count + c
    return red, listed, count


def factory_design_findings(root, records):
    """L-119: workers read the factory design as live, so a missing or superseded id there is red (no scope judgement)."""
    red, listed, count = [], [], 0
    if text_lines(root, FACTORY_DESIGN) is None:  # F2 (t-9572): absent reads as not judged, never as silently green
        return red, ["factory design absent: not judged"], count
    for n, line in enumerate(text_lines(root, FACTORY_DESIGN) or [], 1):
        r, li, c = exist_findings("%s:%d" % (FACTORY_DESIGN, n), line, records, True)
        red, listed, count = red + r, listed + li, count + c
    return red, listed, count


def citation_findings(root, records):
    red, listed, count = [], [], 0
    import ratchets
    files, skipped = rule_files(root)
    listed += [ratchets.listed_row(skipped)] * bool(skipped)
    for rel in files:
        if rel == WORKLIST:
            r, li, c = worklist_findings(root, rel, records)
            red, listed, count = red + r, listed + li, count + c
            continue
        # ids are ASCII: a non-UTF-8 file is still judged (B3-3); an unreadable file holds no rule text
        for n, line in enumerate(text_lines(root, rel) or [], 1):
            r, li, c = line_findings(rel, n, line, records)
            red, listed, count = red + r, listed + li, count + c
    r, li, c = factory_design_findings(root, records)
    return red + r, listed + li, count + c


class PlanAbsent(Exception):
    """A BOOT class-2 line met no plan copy: check cannot judge (exit 2), it is not a red."""


def boot_line(root, s):
    """The class of one BOOT line: an exempt marker, `ok`, or the red text (B1's classes: plan, exempt, order of work; no word class)."""
    m = re.search(r"\(plan (\S+)\)$", s)
    # t-2025 F3, t-2028 F5: the page states principles, her words stay records (W-101); a W or D id anywhere is refused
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
        return {True: "ok", False: "plan id absent: " + m.group(1), None: "plan copy unreadable"}[plan_key_ok(root, m.group(1))]
    # a BOOT (P<n>) is judged by principle_findings (BOOT is in P_FILES): a second reader printed the red line twice
    return "ok"


def boot_findings(root):
    """(red, listed) for forge/BOOT.md: absent -> `BOOT not written yet`, no line checked."""
    lines = text_lines(root, BOOT)
    if lines is None:
        return [], ["BOOT not written yet"]
    red, seen = [], [0, 0]
    for n, s in enumerate((x.strip() for x in lines), 1):
        c = boot_line(root, s) if s and not s.startswith("#") else "ok"
        if c == "plan copy unreadable":
            raise PlanAbsent("%s:%d: plan copy %s unreadable" % (BOOT, n, PLAN))  # B3-4: a key is never judged on no data
        if c.startswith("exempt:"):
            seen[int(c[7:])] += 1
        elif c != "ok":
            red.append("%s:%d: %s" % (BOOT, n, c))
    red += ["%s: exempt line %d must stand exactly once, found %d" % (BOOT, i + 1, k) for i, k in enumerate(seen) if k != 1]
    return red, []


def principle_keys(root):
    """(keys, red) of forge/PRINCIPLES.md: keys None when the file is absent; a `- P<n>:` line standing twice is red."""
    lines = text_lines(root, PRINCIPLES)
    if lines is None:
        return None, ["%s: absent: no P<n> citation can resolve (plan record S7)" % PRINCIPLES]
    first, red = {}, []
    for n, line in enumerate(lines, 1):
        m = P_LINE_RE.match(line)
        if m and m.group(1) in first:
            red.append("%s:%d: %s stands twice (first at line %d)" % (PRINCIPLES, n, m.group(1), first[m.group(1)]))
        elif m:
            first[m.group(1)] = n
    return set(first), red


def principle_findings(root):
    """(red, count): every P<n> of the checked files names a line of forge/PRINCIPLES.md; P05 is not P5 (keys are literal)."""
    keys, red = principle_keys(root)
    agents = os.path.join(root, ".claude", "agents")
    names = sorted(n for n in os.listdir(agents) if n.endswith(".md")) if os.path.isdir(agents) else []
    count = 0
    for rel in list(P_FILES) + [".claude/agents/" + n for n in names]:
        for n, line in enumerate(text_lines(root, rel) or [], 1):
            for key in P_CITE_RE.findall(line):
                count += 1
                if keys is not None and key not in keys:
                    red.append("%s:%d: %s no such principle in %s" % (rel, n, key, PRINCIPLES))
    return red, count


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
        name = os.path.relpath(name, root).replace("\\", "/")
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


def registry_findings(records):
    """Shape of every record, in order, and the listed decisions that rest on a superseded word."""
    red, listed, known, sup = [], [], {}, superseded(records)
    for r in records:
        red += ["%s: %s" % (r.get("id"), p) for p in problems(r, known)]
        known[str(r.get("id"))] = r
        rests = r.get("rests_on") if isinstance(r.get("rests_on"), list) else []
        listed += ["%s rests on %s, superseded by %s" % (r.get("id"), w, sup[w]) for w in rests if w in sup]
        for k, t in judged_texts(r):  # L-119: ids inside text, basis, executed_in, open: missing red, superseded listed
            if k in REC_FIELDS:
                r1, l1, _ = exist_findings("%s: %s" % (r.get("id"), k), t, records, False,
                                          (r.get("id"), r.get("supersedes")))
                red, listed = red + r1, listed + l1
    return red, listed


def check(root):
    records, err = read_registry(root)
    if err:
        print("cannot judge: " + err)
        return 2
    try:
        (r1, l1), (r2, l2, count), (r3, l3) = registry_findings(records), citation_findings(root, records), boot_findings(root)
    except PlanAbsent as e:
        print("cannot judge: " + str(e))
        return 2
    r4, pcount = principle_findings(root)
    print("%d citations\n%d principle citations" % (count, pcount))
    for tag, rows in (("red", r1 + r2 + r3 + r4), ("listed", l1 + l2 + l3)):
        for row in rows:
            print("%s: %s" % (tag, row))
    return 1 if r1 + r2 + r3 + r4 else 0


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
    """Refusal text while a git operation is stopped in this tree, else None (D-46HOU). No repository -> None; another git failure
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


def merge3(base, ours, theirs):
    """N1 (landing): the registry's three-way merge, pure: (records, problems). base None or [] = absent. Records are append-only:
    ours, then theirs' records ours lacks in theirs' order; a base record gone or changed on a side is a problem, never merged."""
    base, problems = base or [], []
    sides = (("ours", ours), ("theirs", theirs))
    for b in base:
        for name, side in sides:
            same = by_id(side).get(str(b.get("id")))
            if same is None:
                problems.append("%s: present at the base, gone on %s" % (b.get("id"), name))
            elif same != b:
                problems.append("%s: changed on %s outside words.py" % (b.get("id"), name))
    mine = by_id(ours)
    merged = list(ours)
    for r in theirs:
        rid = str(r.get("id"))
        if rid not in mine:
            merged.append(r)
        elif mine[rid] != r and not any(b.get("id") == r.get("id") for b in base):
            problems.append("%s: clash, two different records" % rid)
    own = set(registry_findings(ours)[0]) | set(registry_findings(theirs)[0])
    return merged, problems + [m for m in registry_findings(merged)[0] if m not in own]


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
    """(problems, rec as judged under the id it would get, STAND_IN-tagged with no session); a given id is named (W-390)."""
    bad = ["omit id: words.py issues it"] if "id" in rec else []
    judged = {k: v for k, v in rec.items() if k != "id"}
    if rec.get("kind") in KINDS:
        prefix = "W" if rec["kind"] == "word" else "D"
        judged["id"] = journal.next_id(prefix, [r.get("id") for r in records], session or STAND_IN)
    return bad, judged


def append(root, rec, session, pre=()):
    """Write rec, or name every problem in one refusal (L-458WAS); `pre`: add's own (the session)."""
    path = os.path.join(root, REG)
    raw, err = read_raw(root)
    # CRLF is how git checks the file out under autocrlf: judged as LF, and the write below is LF (git converts back)
    records, err = (None, err) if err else parse_bytes(raw, REG, True)
    probs, blob, judged = list(pre) + ([err] if err else []), None, None
    if not err:
        bad, judged = judged_record(rec, records, session)
        probs += bad + problems(judged, by_id(records)) + line_ref_problems(root, judged)
        try:
            blob = render(records + [{k: judged[k] for k in ORDER if k in judged}]).encode("utf-8")
        except UnicodeEncodeError:
            probs.append("text is not encodable as UTF-8")
    if probs:
        print("refused: " + refusal_text(probs))
        return 2
    with open(path + ".tmp", "wb") as fh:
        fh.write(blob)
    os.replace(path + ".tmp", path)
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
    except Exception as e:  # noqa: BLE001 -- a broken work list or tool is said, never a failed add
        cards, err = [], str(e)
    if err:
        return "open cards it names: unknown -- %s" % err
    return "open cards it names: " + ", ".join(cards) if cards else None


def add(root, raw, session=None):
    if linked_worktree(root):
        print("refused: %s is a linked worktree; the registry is written in the main checkout only: %s" % (root, journal.door(root, "words")))
        return 2
    block = merge_block(root)
    if block:
        print("refused: " + block)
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
    os.makedirs(journal.jdir(root), exist_ok=True)
    lock = os.path.join(journal.jdir(root), ".lock")
    fd = journal.take_lock(lock)
    if fd is None:
        print("registry busy: %s held for over %d s, nothing written" % (lock, journal.LOCK_WAIT_S))
        return 1
    try:
        return append(root, rec, session, pre)
    finally:
        journal.release_lock(fd)


def lookup(root, rid, full):
    """show (full) or resolve: the record, or kind and live state."""
    records, err = read_registry(root)
    if err:
        print("cannot judge: " + err)
        return 2
    rec, res = by_id(records).get(rid), resolve_id(root, rid)
    if rec is None:
        print("%s: no such record" % rid)
        return 1
    if full:
        print(json.dumps(rec, ensure_ascii=False, indent=1))
        return 0
    print("%s %s %s" % (rid, res[0], "live" if res[1] is None else "superseded by " + res[1]))
    return 0 if res[1] is None else 1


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
    a = p.parse_args(argv)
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
