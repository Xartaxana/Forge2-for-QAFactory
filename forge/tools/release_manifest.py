# card: L-705ZSB
"""The manifest of a release, forge/manifest.json: its one form, its reader, its digest, and the bit of its executables.
The build writes it and the start judges it; neither holds a copy of the form."""
import hashlib
import json
import os
import re

import journal
import project
import ties

MANIFEST = "forge/manifest.json"
SCHEMA = "forge-manifest/1"
DELIVERED = "forge/delivered/"  # in a project: the text each line page had when it was delivered last
BY_LINES = "lines"  # the mark of a row whose page an update compares line by line
VERSION_FORM = re.compile(r"[0-9]+\.[0-9]+\.[0-9]+(-[0-9a-z]+(\.[0-9a-z]+)*)?")
SHA256 = re.compile(r"[0-9a-f]{64}")
PARTS = project._list(project._row(id=project._word, gives=project._text,
                                   keys=lambda v: "" if isinstance(v, dict) else "must be an object"), project._by_id)
# the keys above `files` that an update reads: (key, its form, what it must be)
HEAD = (("version", VERSION_FORM, "must be <n>.<n>.<n>[-<word>[.<word>]*]"), ("digest", SHA256, "must be 64 lower-case hex digits"),
        ("source", re.compile(r"[0-9a-f]{40}|[0-9a-f]{64}"), "must be the full id of a commit"))
# the keys a row may lack; a key named nowhere here is passed over, so a later release may add one
OPTIONAL = {"exec": lambda v: v is True, "by": lambda v: v == BY_LINES, "until": lambda v: v == ties.HEAD_LINE,
            "from": lambda v: isinstance(v, str) and bool(VERSION_FORM.fullmatch(v))}


def key_fault(part, held):
    """Why a key of a part cannot be set, or "": it is a key of the data file, and its value a file of the part."""
    for key, value in part["keys"].items():
        if key not in project.KEYS or value not in held or project.KEYS[key][0](value):
            return "part %s: key %s is no key of the data file with a file of the part" % (part["id"], " ".join(key.split()))
    return ""


def _row_fault(row):
    if not isinstance(row, dict):
        return "must be an object"
    for name, judge in (("path", project._path), ("part", project._word)):
        why = judge(row.get(name))
        if why:
            return "%s: %s" % (name, why)
    if not (isinstance(row.get("sha256"), str) and SHA256.fullmatch(row["sha256"])):
        return "sha256: must be 64 lower-case hex digits"
    wrong = [name for name, right in OPTIONAL.items() if name in row and not right(row[name])]
    return "%s of %s has not its form" % (wrong[0], row["path"]) if wrong else ""


def _twice(files):
    """One path twice, or twice but for case: one file on Windows and macOS, two rows here."""
    seen = {}
    for row in files:
        other = seen.get(row["path"].casefold())
        if other is not None:
            return "%s and %s: one path twice, or twice but for case" % (other, row["path"])
        seen[row["path"].casefold()] = row["path"]
    return ""


def fault(doc):
    """Why a manifest cannot be trusted, or ""."""
    if not isinstance(doc, dict) or doc.get("schema") != SCHEMA:
        return "not an object of the schema %s" % SCHEMA
    for name, form, must in HEAD:
        if not (isinstance(doc.get(name), str) and form.fullmatch(doc[name])):
            return "%s: %s" % (name, must)
    for name, judge in (("parts", PARTS), ("files", project._list(_row_fault))):
        why = judge(doc.get(name))
        if why:
            return "%s: %s" % (name, why)
    why = _twice(doc["files"])
    for part in doc["parts"]:
        why = why or key_fault(part, [row["path"] for row in doc["files"] if row["part"] == part["id"]])
    return why


def read(raw):
    """The document of these bytes; project.Broken says why it cannot be trusted."""
    doc = project._parse(raw)
    why = "a key stands twice" if project._repeats(doc) else fault(doc)
    if why:
        raise project.Broken(why)
    return doc


def row_of(path, raw, part, executable=False, by_lines=False):
    """The row of one built file."""
    row = {"path": path, "sha256": hashlib.sha256(raw).hexdigest(), "part": part}
    if path in ties.BLOCKED:
        row["until"] = ties.HEAD_LINE
    if by_lines:
        row["by"] = BY_LINES
    if executable:
        row["exec"] = True
    return row


def order(version):
    """The key that sorts versions: three numbers, then a version with a mark before the one without; marks part by part, a
    number before a word."""
    numbers, mark, marks = version.partition("-")
    parts = tuple((0, int(part), "") if part.isdigit() else (1, 0, part) for part in marks.split("."))
    return tuple(map(int, numbers.split("."))), (0, parts) if mark else (1, ())


def kept_name(path):
    """Where a project keeps the delivered text of a line page. Not under the page's own name: a host reads such names as rules."""
    return DELIVERED + path.replace("/", "~") + ".txt"


def digest_of(rows):
    """One digest over the path, the executable bit, the part, the word `by` and the digest of each row, in the order given."""
    total = hashlib.sha256()
    for row in rows:
        total.update(b"%s\0%d\0%s\0%s\0%s\n" % (row["path"].encode("utf-8"), row.get("exec", False), row["part"].encode("utf-8"),
                                                 row.get("by", "").encode("utf-8"), row["sha256"].encode()))
    return total.hexdigest()


def rendered(head, rows):
    """The manifest's bytes. head: the keys above `files`; one row of files to a line."""
    def line(value):
        return json.dumps(value, ensure_ascii=False)

    return (line(head)[:-1] + ', "files": [\n' + ",\n".join(map(line, rows)) + "\n]}\n").encode("utf-8")


def mark_exec(root, paths):
    """Stage each path with the right to run; "" or what git or the system refused. Windows keeps no executable bit, so a
    plain `git add` there commits a hook that git skips on Linux and macOS; a later `git add` keeps the bit set here where
    core.fileMode is false, which `git init` sets on Windows."""
    try:
        for path in paths:
            os.chmod(os.path.join(root, path), 0o755)
    except OSError as exc:
        return str(exc)
    return journal.git_text(root, ["add", "--chmod=+x", "--", *paths])[1]
