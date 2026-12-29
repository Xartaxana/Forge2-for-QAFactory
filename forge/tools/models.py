# card: L-737ZSB
"""One file of the project names the model of every role; this program carries it into the files the hosts read.

Run: models.py show | apply | check [--root D]. Exit 0 green, 1 red or refused, 2 usage."""
import argparse
import json
import os
import re
import shutil
import sys
import tempfile
import tomllib
from collections import namedtuple

import project

REL = "forge/project/models.json"
COMMAND = "python -B forge/tools/models.py apply"
ROLES = ("lead", "architect", "critic", "designer", "builder", "scout")
CLAUDE = {role: ".claude/agents/%s.md" % role for role in ROLES}
CLAUDE["lead"] = ".claude/settings.json"
CODEX = {role: ".codex/agents/%s.toml" % role for role in ROLES}
CODEX["lead"] = ".codex/config.toml"
PLACES = (*CLAUDE.values(), *CODEX.values())
ID = re.compile(r"[A-Za-z0-9@][A-Za-z0-9._:/@+\[\]~-]{0,199}(?<!:)")  # a last `:` would make YAML read a mapping
# a net beside the secret table, which the hooks and CI hold against this file
KEY = re.compile(r"(?i)(?:^|/)(?:sk|pk|rk)-|(?=[a-z]*\d)[0-9a-z]{24}")
SERVICE = re.compile(r"[a-z][a-z0-9-]{0,14}")  # 15 letters: the shortest key the gateway takes has 16
LONG = re.compile(r"(?<=holds the extra field ).{16,}|(?<=^the key ).{16,}(?= stands twice$)")  # so long a name may be a pasted key
KEY_ENV = re.compile(r"[A-Z_][A-Z0-9_]*")
_TAIL = r"(:[0-9]{1,5})?(/[A-Za-z0-9._~/%:+-]*)?"
UPSTREAM = re.compile(r"https://[A-Za-z0-9.-]+" + _TAIL + r"|http://127\.0\.0\.1" + _TAIL)
FORMS = {".json": rb'"model"\s*:\s*("(?:[^"\\]|\\.)*")',
         ".toml": rb'''(?m)^(?:\xef\xbb\xbf)?[ \t]*model[ \t]*=[ \t]*("[^"\r\n]*"|'[^'\r\n]*')''',
         ".md": rb'''(?m)^model:[ \t]*("[^"\r\n]*"|'[^'\r\n]*'|[^\s#"']\S*)'''}
YAML_WORDS = ("null", "true", "false", "yes", "no", "on", "off", "y", "n")
Place = namedtuple("Place", "path role table want raw old fault")


# ---- the file

def _id(v):
    if v is None:
        return ""
    if not isinstance(v, str) or not ID.fullmatch(v):
        return "must be a model id or null"
    return "looks like a key; this file holds only names, the value is not printed" if KEY.search(v) else ""


def _key_env(v):
    if isinstance(v, str) and KEY_ENV.fullmatch(v) and not KEY.search(v):  # serve prints the name
        return ""
    return "must be a variable name of the form %s; the value is not printed" % KEY_ENV.pattern


_table = project._row(**{role: _id for role in ROLES})
_service = project._row(upstream=project._text, key_env=_key_env)


def _services(v):
    if not isinstance(v, dict):
        return "must be an object of services"
    for name, row in v.items():
        if not SERVICE.fullmatch(name):
            return "a service name must be of the form %s" % SERVICE.pattern
        fault = _service(row)
        if not fault and not UPSTREAM.fullmatch(row["upstream"]):
            fault = "upstream must be https://host/path (http only for 127.0.0.1)"
        if fault:
            return "%s: %s" % (name, fault)
    return ""


SHAPE = project._row(schema=lambda v: "" if v == "models/1" else "must be the text models/1",
                     in_use=lambda v: "" if v in ("claude", "api") else "must be claude or api",
                     claude=_table, codex=_table, api=lambda v: "" if v == {} else _table(v), services=_services)


def _joints(doc):
    """The first fault between the parts of a document of a sound shape, or ""."""
    variables = [row["key_env"] for row in doc["services"].values()]
    if len(set(variables)) < len(variables):
        return "two services name one key_env: a key goes to one service"
    for role, value in doc["api"].items():
        name, _, rest = (value or "").partition("/")
        if value is not None and name not in doc["services"]:
            return "%s: its service does not stand in services" % role
        if value is not None and not rest:
            return "%s: nothing after the slash of its id" % role
        if (value is None) != (doc["claude"][role] is None):
            return "%s: null in one of claude and api; write null in both, or a model in both" % role
    if doc["in_use"] == "api" and not doc["api"]:
        return "in_use is api and the table api is empty"
    return ""


def parse(raw):
    """(document, "") of the bytes of the file, or (None, the first fault)."""
    try:
        doc = project._parse(raw.removeprefix(b"\xef\xbb\xbf"))
    except project.Broken as exc:
        return None, str(exc)
    again = project._repeats(doc)
    fault = "the key %s stands twice" % project._shown(again[0]) if again else SHAPE(doc) or _joints(doc)
    fault = LONG.sub("(a long name, not printed)", fault)
    if any(map(KEY.search, re.split(r"[\s:]+", fault))):  # a fault names fields and services; a key may be pasted as either
        fault = "a name in it looks like a key; it is not printed"
    return (None, fault) if fault else (doc, "")


def _read(root, rel):
    """The bytes of rel, None when it is not there; project.Broken when it cannot be read."""
    raw = project._bytes(root, rel, None, project.LIMIT)
    return None if raw is project.ABSENT else raw


def load(root):
    try:
        raw = _read(root, REL)
        doc, fault = (None, "") if raw is None else parse(raw)
    except project.Broken as exc:
        raw, doc, fault = b"", None, str(exc)
    if raw is None:
        raise project.Broken("%s: absent; door: restore it from git; a project that never had it gets it from an update "
                             "of the forge (forge/docs/install.md)" % REL)
    if fault:
        raise project.Broken("%s: %s; door: mend that line" % (REL, fault))
    return doc


# ---- the places

def _head(raw):
    """The `name: rest` lines between the first line `---` and the next one; `model` is its bare word."""
    try:
        lines = [line.rstrip() for line in raw.decode("utf-8").split("\n")]
    except UnicodeDecodeError:
        raise project.Broken("not UTF-8")
    if lines[0] != "---" or "---" not in lines[1:]:
        return {}
    pairs = [line.partition(":") for line in lines[1:lines.index("---", 1)] if re.match(r"[^\s#:][^:]*:", line)]
    doc = {name: rest.strip() for name, _, rest in pairs}
    if sum(name == "model" for name, _, _ in pairs) > 1:
        raise project.Broken("holds two model lines")
    if doc.get("model", "x").startswith("#") or doc.get("model") == "":
        del doc["model"]
    elif "model" in doc:
        word = re.fullmatch(r'''("[^"]*"|'[^']*'|[^\s#"']\S*)(\s+#.*)?''', doc["model"])
        if not word:
            raise project.Broken("its model line is not one word")
        doc["model"] = word.group(1).strip("'\"")
        if word.group(1).lower() in ("null", "~"):  # YAML's null, with no quotes, is no model
            del doc["model"]
    return doc


def _doc(path, raw):
    """The document that carries the model; a UTF-8 mark is cut for reading only."""
    raw = raw.removeprefix(b"\xef\xbb\xbf")
    kind = os.path.splitext(path)[1]
    if kind == ".md":
        return _head(raw)
    if kind == ".toml":
        try:
            return tomllib.loads(raw.decode("utf-8"))
        except (ValueError, RecursionError):
            raise project.Broken("not valid TOML")
    doc = project._parse(raw)
    if not isinstance(doc, dict) or project._repeats(doc):
        raise project.Broken("not one JSON object with each key once")
    return doc


def stands(path, raw):
    """The model the place names, None for no file and for no model."""
    if raw is None:
        return None
    doc = _doc(path, raw)
    if "model" not in doc:
        return None
    if not isinstance(doc["model"], str):
        raise project.Broken("its model is no text")
    return doc["model"]


def swapped(path, raw, value):
    """raw with the bytes of its model value alone changed to value; project.Broken when that cannot be done."""
    old = stands(path, raw)
    if old == value:
        return raw
    if old is None:
        raise project.Broken("holds no model")
    kind = os.path.splitext(path)[1]
    bare = kind == ".md" and value[:1].isalpha() and value.lower() not in YAML_WORDS  # else YAML reads a number, a null or a fault
    written = (value if bare else json.dumps(value)).encode("utf-8")
    want = dict(_doc(path, raw), model=value)
    for found in re.finditer(FORMS[kind], raw):
        new = raw[:found.start(1)] + written + raw[found.end(1):]
        try:
            if _doc(path, new) == want:  # a `model` of a hook, of a table or of the page's body changes something else
                return new
        except project.Broken:  # this match closed a text elsewhere: the next one may be the right one
            continue
    raise project.Broken("its model cannot be changed in place")


def wanted(doc):
    """{path: model or None} of the twelve places."""
    out = {path: doc[doc["in_use"]][role] for role, path in CLAUDE.items()}
    out.update((path, doc["codex"][role]) for role, path in CODEX.items())
    return out


def standing(path, raw):
    """The model of the place as the file may hold it, or None."""
    try:
        value = stands(path, raw)
    except project.Broken:
        return None
    return None if value is None or _id(value) else value


def made(files):
    """The bytes of a file that names what files ({path: bytes or None}) name."""
    doc = {"schema": "models/1", "in_use": "claude"}
    for table, places in (("claude", CLAUDE), ("codex", CODEX)):
        doc[table] = {role: standing(path, files.get(path)) for role, path in places.items()}
    doc.update(api={}, services={})
    return (json.dumps(doc, indent=2) + "\n").encode("ascii")


def nulls(files):
    """A line for each place that is there and stands as null in what made writes."""
    return ["%s names no model that the models file can hold: null in %s, the file itself keeps its text" % (path, REL)
            for path in PLACES if files.get(path) is not None and standing(path, files[path]) is None]


def files_of(root):
    """{path: bytes or None} of the places on the disk; one that cannot be read is there and names no model."""
    files = {}
    for path in PLACES:
        try:
            files[path] = _read(root, path)
        except project.Broken:
            files[path] = b""
    return files


# ---- the commands

def _place(root, doc, path, want):
    role = next(r for r in ROLES if path in (CLAUDE[r], CODEX[r]))
    table = "codex" if path in CODEX.values() else doc["in_use"]
    raw = old = None
    try:
        raw = _read(root, path)
        old = stands(path, raw)
        fault = "is not there" if raw is None else "holds no model" if old is None else ""
    except project.Broken as exc:
        fault = str(exc)
    return Place(path, role, table, want, raw, old, fault)


def _places(root, doc):
    return [_place(root, doc, path, want) for path, want in wanted(doc).items()]


def shown(value):
    """A place's value as printed: it did not pass the file's judge, so it may be a key."""
    if value is None:
        return "none"
    return "(looks like a key, not printed)" if KEY.search(value) else project._shown(value)


def _broken_line(p, fault):
    mend = {"is not there": "bring it back from git", "holds no model": "write a model into it by hand"}.get(fault, "mend it")
    return "%s: %s; door: %s, or write null for %s in the table %s" % (p.path, fault, mend, p.role, p.table)


def _state(p):
    if p.want is None:
        return "left as it is: %s" % shown(p.old)
    if p.fault:
        return p.fault
    return "same" if p.old == p.want else "differs: %s" % shown(p.old)


def show(root, doc):
    print("Claude Code runs on: %s" % doc["in_use"])
    for p in _places(root, doc):
        print("%-9s  %-30s  %-30s  %s" % (p.role, p.want or "null", p.path, _state(p)))
    scout = doc["api"].get("scout")
    if doc["in_use"] == "api" and scout:
        print("a session needs the gateway (forge/api.md) and: export ANTHROPIC_DEFAULT_HAIKU_MODEL=%s" % scout)
    return 0


def check(root, doc):
    places, red = _places(root, doc), 0
    for p in places:
        if p.want is None or (not p.fault and p.old == p.want):
            continue
        red = 1
        if p.fault:
            print(_broken_line(p, p.fault))
        else:
            print("%s: has %s, %s says %s; door: %s writes %s; to keep %s, write it for %s in the table %s first"
                  % (p.path, shown(p.old), REL, p.want, COMMAND, p.want, shown(p.old), p.role, p.table))
    if not red:
        print("models: green, %d places, %d left as they are" % (len(places), sum(p.want is None for p in places)))
    return red


def _planned(root, doc):
    """([(place, new bytes)] of the places to change, [the line of each place that stops the run])."""
    plan, bad = [], []
    for p in _places(root, doc):
        if p.want is None:
            continue
        if p.fault:
            bad.append(_broken_line(p, p.fault))
        elif p.old != p.want:
            try:
                plan.append((p, swapped(p.path, p.raw, p.want)))
            except project.Broken as exc:
                bad.append(_broken_line(p, str(exc)))
    return plan, bad


def _write(root, path, raw):
    target = os.path.realpath(os.path.join(root, path))  # a link stays a link
    handle, part = tempfile.mkstemp(dir=os.path.dirname(target), prefix=".forge-new-")
    try:
        with os.fdopen(handle, "wb") as fh:
            fh.write(raw)
        shutil.copymode(target, part)
        os.replace(part, target)
    except OSError:
        os.chmod(part, 0o600)  # Windows removes no read-only file
        os.remove(part)
        raise


def apply(root, doc):
    plan, bad = _planned(root, doc)
    if bad:
        print("\n".join(bad))
        return 1
    written = []
    for p, new in plan:
        try:
            _write(root, p.path, new)
        except OSError as exc:
            print("stopped at %s: %s; written: %s; door: run it again"
                  % (p.path, exc.strerror or type(exc).__name__, ", ".join(written) or "none"))
            return 1
        written.append(p.path)
        print("%s: %s -> %s" % (p.path, shown(p.old), p.want))
    if not plan:
        print("nothing to change")
    print("start a new session: an open one keeps the models it has read")
    return 0


def main(argv):
    for stream in (sys.stdout, sys.stderr):
        fix = getattr(stream, "reconfigure", None)
        if fix:
            fix(errors="backslashreplace")
    parser = argparse.ArgumentParser(prog="models.py", description=__doc__.split("\n")[0])
    parser.add_argument("command", choices=("show", "apply", "check"))
    parser.add_argument("--root")
    args = parser.parse_args(argv)
    root = args.root or project.ROOT
    try:
        doc = load(root)
    except project.Broken as exc:
        print(exc)
        return 1
    return {"show": show, "apply": apply, "check": check}[args.command](root, doc)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
