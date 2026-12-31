# card: L-705ZSB
"""The one reader of the project data file and the one joiner of split tables (t-11242ZSB).

A tool takes a value of the project through read(): a missing key is named, never replaced by a default.
Run: project.py check [--root D]. Exit 0 green, 1 red, 2 usage or cannot judge (a link loop)."""
import fnmatch
import glob
import hashlib
import json
import os
import re
import subprocess
import sys
from collections import namedtuple

REL = "forge/project/project.json"
LIMIT = 262144
TABLE_LIMIT = 1048576  # one half of a split table: the mechanism rows alone are over a hundred KB
ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
DOOR = " (door: restore it from git; start_project.py writes one only in a folder that has no project yet)"
WORD = re.compile(r"[a-z0-9][a-z0-9_-]*")
USES = ("ratchet", "dead-code", "refs", "rule-code", "mutate-python", "mutate-go", "mechanism", "go", "product-lines",
        "forge-lines", "test-lines", "tests", "suppress", "suppress-go")
LIST = "list"  # a list key: never null, "none" is written []
ABSENT = object()  # a half that is not there; a file that says `null` is a document
TREE = ""  # the head of a range when it is the working tree, not a commit


class Broken(Exception):
    """The one error; each caller turns it into its own refusal."""


class Loop(Exception):
    """A folder under a `**` part leads back into one on its own path, where a glob does not end (t-11785THK)."""


Problem = namedtuple("Problem", "key text")  # key None: the file as a whole cannot be read


class _Obj(dict):
    repeated = ()  # the keys that stood twice in this object


def _pairs(pairs):
    obj = _Obj(pairs)
    if len(obj) != len(pairs):
        keys = [k for k, _ in pairs]
        obj.repeated = tuple(sorted({k for k in keys if keys.count(k) > 1}))
    return obj


def _no_constant(text):
    raise ValueError("%s is no number" % text)


def _git(root, rev, *args):
    # every GIT_* is dropped: a git hook's GIT_DIR would answer for another tree; `git replace` stand-ins are not read
    env = dict({k: v for k, v in os.environ.items() if not k.startswith("GIT_")}, GIT_NO_REPLACE_OBJECTS="1")
    try:
        done = subprocess.run(["git", "-C", root] + list(args), capture_output=True, timeout=30, env=env)
    except (OSError, ValueError, subprocess.SubprocessError) as exc:
        raise Broken("git cannot read revision %s (%s)" % (rev, type(exc).__name__))
    if done.returncode:
        raise Broken("git cannot read revision %s" % rev)
    return done.stdout


def _bytes(root, rel, rev, limit):
    """The bytes of rel in the tree or at rev, ABSENT when it is not there; Broken with the cause, no absolute path."""
    if rev is None:
        try:
            with open(os.path.join(root, rel), "rb") as fh:
                raw = fh.read(limit + 1)
        except FileNotFoundError:
            return ABSENT
        except OSError as exc:
            raise Broken("cannot be read (%s)" % (exc.strerror or type(exc).__name__))
    else:
        if not _git(root, rev, "ls-tree", "-z", "--full-tree", rev, "--", rel):
            return ABSENT
        raw = _git(root, rev, "cat-file", "blob", "%s:%s" % (rev, rel))
    if len(raw) > limit:
        raise Broken("over %d bytes" % limit)
    return raw


def _parse(raw):
    if not raw.strip():
        raise Broken("empty")
    try:
        return json.loads(raw.decode("utf-8"), object_pairs_hook=_pairs, parse_constant=_no_constant)
    except UnicodeDecodeError as exc:
        raise Broken("not UTF-8 at byte offset %d" % exc.start)
    except (ValueError, RecursionError) as exc:
        raise Broken("not valid JSON (%s)" % str(exc)[:100])


def _repeats(value):
    """Every key that stands twice anywhere inside value; a stack, since a deep value must not raise."""
    stack, found = [value], []
    while stack:
        item = stack.pop()
        if isinstance(item, _Obj):
            found += item.repeated
            stack += item.values()
        elif isinstance(item, list):
            stack += item
    return found


def _shown(text):
    return text if text.isprintable() else json.dumps(text)  # one problem stays one line


# ---- judges: a value in, the fault's text or "" out

def _schema(v):
    return "" if v == "project/1" else "must be the text project/1"


def _bool(v):
    return "" if isinstance(v, bool) else "must be true or false"


def _text(v):
    return "" if isinstance(v, str) and v else "must be a non-empty text"


def _word(v):
    return "" if isinstance(v, str) and WORD.fullmatch(v) else "must be a word of the form %s" % WORD.pattern


def _scope(v):
    return _word(v) or ("must not be forge, both or unknown" if v in ("forge", "both", "unknown") else "")


def _language(v):
    return "" if isinstance(v, str) and re.fullmatch("[a-z]{2,3}", v) else "must be two or three lower-case letters"


def _number(v):
    return "" if type(v) is int and v >= 1 else "must be a whole number from 1"


def _path(v, pattern=False):
    if not isinstance(v, str) or not v:
        return "must be a path: a non-empty text"
    if "\\" in v:
        return "holds a backslash; write %s" % _shown(v.replace("\\", "/"))
    parts = v.split("/")
    if v.startswith("/") or re.match("[A-Za-z]:", v) or ".." in parts:
        return "%s leaves the repository" % _shown(v)
    if "" in parts or "." in parts:
        return "%s holds an empty or . part, or a trailing /" % _shown(v)
    if any(ord(c) < 32 or ord(c) == 127 for c in v):
        return "%s holds a control character" % _shown(v)
    if not pattern and ("*" in v or "?" in v):
        return "%s names one path: no * or ?" % _shown(v)
    return ""


def _glob(v):
    return _path(v, pattern=True)


def _absolute(v):
    if isinstance(v, str) and re.match(r"[A-Za-z]:[\\/]|/", v):
        return ""
    return "must be an absolute path: a drive letter and a slash, or a leading /"


def _list(item, once=None):
    """A list of rows judged by item; once(row) gives the values that stand a single time in the list."""
    def judge(v):
        if not isinstance(v, list):
            return "must be a list"
        seen = set()
        for number, row in enumerate(v, 1):
            fault = item(row)
            for key in once(row) if once and not fault else ():
                fault = fault or ("%s stands twice" % (key,) if key in seen else "")
                seen.add(key)
            if fault:
                return "row %d: %s" % (number, fault)
        return ""
    return judge


def _row(**fields):
    def judge(row):
        if not isinstance(row, dict):
            return "must be an object with %s" % ", ".join(fields)
        for name in fields:
            if name not in row:
                return "lacks the field %s" % name
        for name in row:
            if name not in fields:
                return "holds the extra field %s" % _shown(name)
        for name, judge_field in fields.items():
            fault = judge_field(row[name])
            if fault:
                return "%s: %s" % (name, fault)
        return ""
    return judge


def _name(row):
    fault = _row(id=_word, kind=_text, value=_text)(row)
    if fault:
        return fault
    if row["kind"] == "folder":
        return "a folder value is one path part" if "/" in row["value"] or _path(row["value"]) else ""
    if row["kind"] != "regex":
        return "kind must be folder or regex"
    try:
        empty = re.compile(row["value"]).search("")
    except (re.error, OverflowError, RecursionError) as exc:
        return "value does not compile: %s" % str(exc)[:100]
    return "value matches the empty text" if empty else ""


def _uses(v):
    if not isinstance(v, list) or not v:
        return "must be a non-empty list of words"
    for word in v:
        if word not in USES:
            return "unknown word %s; known: %s" % (_shown(word) if isinstance(word, str) else "(no text)", ", ".join(USES))
    return ""


def _by_id(row):
    return [row["id"]]


def _by_use(row):
    return ["%s with the word %s" % (row["path"], word) for word in row["uses"]]


_spend = _row(groups=_list(_row(name=_text, folders=_list(_text)), lambda row: [row["name"]]))

# key: (judge, nullable, means)
KEYS = {
    "schema": (_schema, False, "the form of this file"),
    "forge_home": (_bool, False, "true only in the repository where the forge itself is developed"),
    "names": (_list(_name, _by_id), LIST, "the names of this project a general file must not hold"),
    "project_files": (_list(_glob), LIST, "the paths that belong to the project, not to the forge"),
    "product_root": (_path, True, "the folder of the product"),
    "product_scope": (_scope, True, "the scope word of the product in the owner's records"),
    "product_rules": (_path, True, "the product's own rule file"),
    "product_design": (_path, True, "the product's design page"),
    "plan_page": (_path, True, "the plan whose items a text cites as plan <h>.<n>"),
    "docs_data": (_path, True, "the map of the product's code to its pages"),
    "code": (_list(_row(path=_path, uses=_uses), _by_use), LIST, "the code folders and what judges each"),
    "counted_rows": (_list(_row(path=_path, prefix=_word)), LIST, "the data files whose rows count as mechanisms"),
    "measure_root": (_path, True, "the folder of measuring runs, held back from a push"),
    "rates": (_path, True, "the price table of models"),
    "price_module": (_path, True, "the module that turns tokens into money"),
    "dispatch_module": (_path, True, "the module that adds the project's own words to a dispatch"),
    "calibration_tool": (_path, True, "the tool that counts calibration rows"),
    "other_vendor_adapter": (_path, True, "the program that runs another vendor's session"),
    "carry_ledgers": (_path, True, "the folder of carry ledgers"),
    "secret_patterns": (_path, False, "the table of secret paths and values"),
    "protected_roots": (_list(_absolute), LIST, "folders outside the repository no agent writes to"),
    "other_repos": (_list(_row(repo=_text, note=_text)), LIST, "other repositories a session is told about"),
    "board_areas": (_list(_row(id=_word, label=_text, plan=_text, epics=_text, goal=_text, aim=_text), _by_id), LIST,
                    "the areas of the board; the first is the default"),
    "results": (_list(_row(kind=_text, path=_path, page=_path)), LIST, "the kinds of results that are texts, and their pages"),
    "spend": (_spend, True, "the token spend page: the project groups by session folder"),
    "chat_language": (_language, False, "the language of the chat with the owner, for example en"),
    "first_task": (_number, True, "the number of the first task of a new project"),
    "journal_tokens": (_bool, False, "true: the journal, which git keeps, holds token counts; false: only the context in use in a cap warning or a cut"),
}


def _one(path):
    return [path]


# the keys whose paths must exist: key -> the paths its value names
ON_DISK = {key: _one for key, (judge, _, _) in KEYS.items() if judge is _path}
ON_DISK["project_files"] = list
ON_DISK["results"] = lambda rows: [row["page"] for row in rows]
ON_DISK["code"] = ON_DISK["counted_rows"] = lambda rows: list(dict.fromkeys(row["path"] for row in rows))


def _fault(doc, key):
    judge, nullable, means = KEYS[key]
    if key not in doc:
        hint = {True: "null means none", LIST: "[] means none", False: "a value is needed"}[nullable]
        return "missing: %s; %s" % (means, hint)
    if doc[key] is not None:
        return judge(doc[key])
    if nullable is True:
        return ""
    return "null is not legal: %s%s" % (means, "; write [] for none" if nullable == LIST else "")


def _faults(doc):
    """{key: fault}: a key that stands twice is that fault, whatever its value."""
    faults = {key: _fault(doc, key) for key in KEYS}
    for key, value in doc.items():
        inner = _repeats(value)
        if key in doc.repeated:
            faults[key] = "stands twice"
        elif inner:
            faults[key] = "the key %s stands twice inside it" % _shown(inner[0])
        elif key not in KEYS:
            faults[key] = "unknown: remove it, or see KEYS in forge/tools/project.py"
    return {key: fault for key, fault in faults.items() if fault}


def load(root, rev=None):
    """(data, problems), never raising: data holds the sound keys only; (None, []) when rev holds no data file (born)."""
    head = "%s:%s: " % (rev[:12], REL) if rev else REL + ": "

    def whole(cause):
        return {}, [Problem(None, head + cause + ("" if rev else DOOR))]

    try:
        raw = _bytes(root, REL, rev, LIMIT)
        if raw is ABSENT:
            return (None, []) if rev else whole("absent")
        doc = _parse(raw)
    except Broken as exc:
        return whole(str(exc))
    if not isinstance(doc, dict):
        return whole("not one JSON object")
    faults = _faults(doc)
    data = {key: value for key, value in doc.items() if key in KEYS and key not in faults}
    return data, [Problem(key, "%skey %s: %s" % (head, _shown(key), fault)) for key, fault in faults.items()]


def read(root, keys, rev=None, out=print):
    """{key: value} of the keys a tool reads, None at a commit with no data file; Broken on a fault of one of them."""
    data, problems = load(root, rev)
    if data is None:
        return None
    mine = [p.text for p in problems if p.key is None or p.key in keys]
    for problem in problems:
        if problem.key is not None and problem.key not in keys:
            out(problem.text)
    if mine:
        raise Broken("\n".join(mine))
    return {key: data[key] for key in keys}


# ---- split tables: table -> {part: the fields of a row key; () the string itself; None an object's own keys}
# (a part of None: the whole file is that list)

TABLES = {
    "forge/mechanisms.json": {"rows": ("id",)},
    "forge/ci-jobs.json": {None: ("id",)},
    "forge/budgets.json": {"rows": None},
    "forge/refs.json": {"allow": ("file", "token"), "legacy": ("file",), "scan": ("glob",), "code_kinds": ("glob",),
                        "line_ok": ("glob",), "line_ref_aliases": (), "local_roots": (), "path_scan": (),
                        "path_suffixes": ()},
    "forge/rule-cuts.json": {"files": (), "not_confirming": ()},
    "forge/carriers.json": {None: ("carrier",)},
}


def _half(root, rel, rev):
    try:
        raw = _bytes(root, rel, rev, TABLE_LIMIT)
        if raw is ABSENT:
            return ABSENT
        doc = _parse(raw)
        again = _repeats(doc)
        if again:
            raise Broken("the key %s stands twice" % _shown(again[0]))
    except Broken as exc:
        raise Broken("%s: %s" % (rel, exc))
    return doc


def _row_keys(part, fields):
    """The keys of a part's rows; a general row with no key is left to the table's own checks."""
    if fields is None:
        return {(key,) for key in part}
    if not fields:
        return {(row,) for row in part if isinstance(row, str)}
    keys = (tuple(row.get(field) for field in fields) for row in part if isinstance(row, dict))
    return {key for key in keys if all(isinstance(value, str) for value in key)}


def _misshapen(part, fields):
    """The fault of the first row that has not the form of the part's key, or ""; the values of an object are the table's own."""
    for number, row in enumerate(part if fields is not None else (), 1):
        if fields and not (isinstance(row, dict) and all(isinstance(row.get(field), str) for field in fields)):
            return "row %d must be an object with the text %s" % (number, " and ".join(fields))
        if not fields and not isinstance(row, str):
            return "row %d must be a text" % number
    return ""


def _join(files, name, base, add, fields):
    table, twin = files
    want = dict if fields is None else list
    if not isinstance(base, want) or not isinstance(add, want):
        raise Broken("%s: %s must be of the same type as in %s: %s" % (twin, name, table, "object" if want is dict else "list"))
    fault = _misshapen(add, fields)  # only here is it known that the row came from the twin: a reader names the general file
    if fault:
        raise Broken("%s: %s: %s" % (twin, name, fault))
    both = _row_keys(base, fields) & _row_keys(add, fields)
    if both:
        raise Broken("%s and %s: both hold the row %s" % (table, twin, _shown("::".join(min(both)))))
    return dict(base, **add) if want is dict else base + add


def rows(root, table, rev=None, brought_to=None):
    """The general table with the project's rows after its own; None when rev holds no general file (born).
    brought_to: the head of a range judged against rev (a commit, or TREE). In a range that brings a new release of the
    table the general half is the head's: what the release changed is no change of the project's."""
    if table not in TABLES:
        raise Broken("%s: no split table" % table)
    general = _half(root, table, rev)
    if general is ABSENT:
        if rev:
            return None
        raise Broken("%s: absent" % table)
    if brought_to is not None and delivered(root, rev, brought_to, table):
        try:
            return _with_own(root, table, _half(root, table, brought_to or None), rev, general)
        except Broken:
            pass  # the two do not join (the release took a row over from the twin): both at rev, as with no release
    return _with_own(root, table, general, rev)


def _with_own(root, table, general, rev, was=None):
    """general joined with the project's half at rev. was: the general half the release replaced: a ceiling of the project's
    over a row the release dropped goes with the row."""
    if general is None:
        raise Broken("%s: null is no table" % table)
    twin = "forge/project/" + table.rsplit("/", 1)[-1]
    own = _half(root, twin, rev)
    if own is ABSENT:
        return general
    parts, files = TABLES[table], (table, twin)
    if None in parts:
        return _join(files, "the file", general, own, parts[None])
    if not isinstance(general, dict) or not isinstance(own, dict):
        raise Broken("%s: it and %s must each be one JSON object" % (twin, table))
    joined, lifted = dict(general), table == "forge/budgets.json" and "ceilings" in own
    for name, add in own.items():
        if lifted and name == "ceilings":
            continue
        if name not in parts:
            raise Broken("%s: the key %s does not join" % (twin, _shown(name)))
        if name not in general:
            raise Broken("%s: no list %s, which %s holds" % (table, name, twin))
        joined[name] = _join(files, name, general[name], add, parts[name])
    if lifted:
        gone = was.get("rows") if isinstance(was, dict) else None
        joined["rows"] = _ceilings(files, general.get("rows"), joined.get("rows"), own["ceilings"], gone or ())
    return joined


def _ceilings(files, general, joined, add, gone):
    """The rows of joined with the twin's ceilings laid over the rows of the general table: a project's own room."""
    table, twin = files
    if not isinstance(add, dict) or not isinstance(general, dict):
        raise Broken("%s: ceilings must be an object over the rows of %s" % (twin, table))
    out = dict(joined)
    for key, number in add.items():
        row = general.get(key)
        if key not in general and key in gone:
            continue
        if key not in general:
            why = "is no row of %s" % table
        elif not (isinstance(row, dict) and type(row.get("ceiling")) is int):
            why = "names a row that has no ceiling"
        elif type(number) is not int or number < 0:
            why = "must be a whole number from 0"
        else:
            out[key] = dict(row, ceiling=number)
            continue
        raise Broken("%s: ceilings: %s %s" % (twin, _shown(key), why))
    return out


# ---- a release brought by a range

def updated(root, base, head):
    """({path: row} of the manifest at base, at head) when the range brings another version of a release, else None: an
    absent manifest, or one that cannot be trusted, excuses nothing. head: a commit, or TREE."""
    import release_manifest  # late: it imports this module
    docs = []
    for rev in (base, head or None):
        try:
            raw = _bytes(root, release_manifest.MANIFEST, rev, TABLE_LIMIT)
            if raw is ABSENT:
                return None
            docs.append(release_manifest.read(raw))
        except Broken:
            return None
    if docs[0]["version"] == docs[1]["version"]:
        return None
    return tuple({row["path"]: row for row in doc["files"]} for doc in docs)


def listed_bytes(root, rev, path, row):
    """The bytes of path at rev (TREE: the tree) when they give the digest of the manifest's row, else None."""
    try:
        raw = _bytes(root, path, rev or None, TABLE_LIMIT)
    except Broken:
        return None
    return None if raw is ABSENT or hashlib.sha256(raw).hexdigest() != row["sha256"] else raw


def delivered(root, base, head, rel):
    """True when a release brought rel between base and head: another version, both manifests list rel with different
    digests, and the file at head is the listed one."""
    found = updated(root, base, head)
    if not found:
        return False
    old, new = (held.get(rel) for held in found)
    return bool(old and new and old["sha256"] != new["sha256"] and listed_bytes(root, head, rel, new) is not None)


def paths(code, *words):
    """The paths of the code rows that have one of the words: word by word, each in the order written, once."""
    return list(dict.fromkeys(row["path"] for word in words for row in code if word in row["uses"]))


def _match(pattern, parts):
    if not pattern:
        return not parts
    if pattern[0] == "**":
        return any(_match(pattern[1:], parts[i:]) for i in range(len(parts) + 1))
    return bool(parts) and fnmatch.fnmatchcase(parts[0], pattern[0]) and _match(pattern[1:], parts[1:])


def covers(patterns, rel):
    """True when rel matches one path or glob: `**` stands for any number of parts, `*` never crosses a folder."""
    return any(_match(pattern.replace("[", "[[]").split("/"), rel.split("/")) for pattern in patterns)


def _descend(root, rel, above, clear):
    """above: identity -> path of each folder from the walk's start down to here; clear: walked to the end, no loop."""
    full = os.path.join(root, rel) or os.curdir
    try:
        at = os.stat(full)
        here = (at.st_dev, at.st_ino)
        if here in above:  # the entry met again may be a real folder under the link, so the last link is named
            chain = [*above.values(), rel]
            link = next((p for p in reversed(chain) if os.path.islink(os.path.join(root, p))), rel)
            raise Loop("%s: a link loop: it leads back into a folder on its own path; door: remove the link, or name narrower paths"
                       % link.replace(os.sep, "/"))
        if here in clear:
            return
        with os.scandir(full) as held:
            below = sorted(e.name for e in held if e.is_dir(follow_symlinks=False) or e.is_symlink() and os.path.isdir(e.path))
    except OSError:  # absent, dangling or unlistable: the reader's own handling says what that is
        return
    above[here] = rel
    for name in below:
        _descend(root, os.path.join(rel, name), above, clear)
    del above[here]
    clear.add(here)


def no_loop(root, patterns):
    """Raise Loop where a `**` part would walk for ever; asked before a recursive glob, which follows links."""
    clear = set()
    for pattern in patterns:
        parts = pattern.split("/")
        if "**" not in parts:
            continue
        head = "/".join(parts[:parts.index("**")])  # only what these parts match is walked, never the whole root
        for start in glob.glob(head, root_dir=root, include_hidden=True) if head else [""]:
            _descend(root, start, {}, clear)


def _there(root, path):
    if "*" not in path and "?" not in path:
        return os.path.exists(os.path.join(root, path))
    pattern = path.replace("[", "[[]")
    try:
        no_loop(root, [pattern])
    except Loop:  # a file met through no link is there, whatever loops beside it; only an unfound one cannot be judged
        want = path + "/*" if path.split("/")[-1] == "**" else path  # glob: what stands before a last `**` is a folder, never the file
        for folder, _, names in os.walk(root):
            at = os.path.relpath(folder, root).replace(os.sep, "/")
            if any(covers([want], name if at == "." else at + "/" + name) and os.path.isfile(os.path.join(folder, name)) for name in names):
                return True
        raise
    matches = glob.iglob(pattern, root_dir=root, recursive=True, include_hidden=True)
    return any(os.path.isfile(os.path.join(root, match)) for match in matches)


def check(root, out=print):
    """Every problem of the data file and every lost path in one run; a lost path is red at the forge's home only."""
    data, problems = load(root)
    try:
        lost = ["%s: key %s: not there: %s" % (REL, key, path) for key, paths in ON_DISK.items()
                if data.get(key) is not None for path in paths(data[key]) if not _there(root, path)]
    except Loop as exc:
        for problem in problems:
            out(problem.text)
        out("project: cannot judge, %s" % exc)
        return 2
    for line in [p.text for p in problems] + lost:
        out(line)
    red = len(problems) + (len(lost) if data.get("forge_home") else 0)
    name = os.path.abspath(os.path.join(root, REL))
    out("project: red, %d problems, %s" % (red, name) if red else "project: green, %d keys, %s" % (len(data), name))
    return 1 if red else 0


def main(argv):
    import argparse  # here: hooks load this module on every call
    for stream in (sys.stdout, sys.stderr):
        fix = getattr(stream, "reconfigure", None)
        if fix:
            fix(errors="backslashreplace")
    parser = argparse.ArgumentParser(prog="project.py", description=__doc__.split("\n")[0])
    parser.add_argument("command", choices=("check",))
    parser.add_argument("--root")
    return check(parser.parse_args(argv).root or ROOT)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
