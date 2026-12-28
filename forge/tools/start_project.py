# card: L-705ZSB
"""One run starts a project: its data file, its pages and its empty stores. Nothing that exists is overwritten.

Run: start_project.py --session S --chat-language L --product NAME [--origin URL] [--root D].
Exit 0 written; 2 refused, nothing written; 1 a write failed after the look (what stands is named)."""
import argparse
import json
import os
import re
import sys

import journal
import project
import words
import worklist

# in the order of writing; the data file is last: without it every tool says so, and a run cut half-way cannot pass for a project
TARGETS = (worklist.LIST, words.REG, worklist.ROWS, words.BOOT, "forge/project/COORDINATOR.md", "forge/project/ROLES.md",
           "forge/project/PRINCIPLES.md", project.REL)
FOLDERS = ("forge", "forge/project", "logs/journal", ".github/workflows")
WORKFLOW, BESIDE = ".github/workflows/ci.yml", ".github/workflows/forge-ci.yml"
REMOTE, MANIFEST, VERSION = "forge/remote.json", "forge/manifest.json", "forge/VERSION"
HOOKS = "forge/hooks/git/"
SHIPPED = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "start", "ci.yml")
# `git@host:path`, or a URL with a repository path. A user name stands before `host:path` and in ssh alone: elsewhere a token may
# stand for one. No query and no fragment, no `%` before the path, digits for a port and no `@` in a path: a secret stands there too
ORIGIN = re.compile(r"[^/@:\s%?#]+@(?:\[[0-9A-Fa-f:.]+\]|[^/@:\s%?#]+):(?!//)[^\s@?#]+"
                    r"|(?i:file://(?=/)|(?:ssh://(?:[^/@:\s%?#]+@)?|[a-z][a-z0-9+.-]*://)"
                    r"(?:\[[0-9a-f:.]+\]|[^/@:\s\[\]%?#]+)(?::[0-9]+)?)/+[^/\s@?#][^\s@?#]*")
FILE_ROW = lambda row: (project._path(row.get("path")) or project._word(row.get("part"))) if isinstance(row, dict) else "must be an object"
PARTS = project._list(project._row(id=project._word, gives=project._text,
                                   keys=lambda v: "" if isinstance(v, dict) else "must be an object"), project._by_id)

BOOT_PAGE = """# BOOT: what this project builds, how and why

This page is printed at the start of every session. Replace the lines in angle brackets; the two lines under the last heading stay as they are.

## What we build and why

<What the product is, for whom, and what makes it good: two or three sentences in the owner's own words>

## How we work

<What every change of this product keeps to, one line each>

## Decisions and state

decided by the owner: forge/owner-words.yaml
""" + words.STATE_LINE + "\n"

COORDINATOR_PAGE = """# The project's own rules for the coordinator

The start print names this page beside forge/COORDINATOR.md, and it is read whole with it. It holds only the duties that exist because of this product: its release, its measuring runs, its environments. A general duty stays in forge/COORDINATOR.md.

<One heading per duty, one line per rule>
"""

ROLES_PAGE = """# The project's own rules for each role

`dispatch.py new` prints the section of the dispatched role into the launch text. An empty section prints nothing. Write one rule per line under the role it binds; a rule for every role stands under Worker duties, which no dispatch prints and CLAUDE.md sends to.

""" + "\n\n".join("## %s" % role for role in ("Worker duties", *journal.ROLES)) + "\n"

PRINCIPLES_PAGE = """# The project's own principles

The general principles are in forge/PRINCIPLES.md. The project numbers its own from 101. The form of a line: a hyphen, a space, the letter P with the number, a colon, the principle in one sentence.
"""

# the least that lets a card in: one epic with one feature; the kinds milestone, question and idea are read by code
ROWS_FILE = """{"schema": "worklist-rows/1",
 "kinds": [
  {"id": "task", "label": "Task", "color": "#4caf7d"},
  {"id": "bug", "label": "Bug", "color": "#e5534b"},
  {"id": "idea", "label": "Idea", "color": "#5b8def"},
  {"id": "question", "label": "Question to the owner", "color": "#b07be0"},
  {"id": "milestone", "label": "Milestone", "color": "#c9a227", "queue": false}
 ],
 "topics": [
  {"id": "product", "label": "Product"},
  {"id": "rules", "label": "Rules"},
  {"id": "milestones", "label": "Milestones"}
 ],
 "sources": [
  {"id": "retro", "check": "path", "form": "logs/retro/<session>.md"},
  {"id": "critic", "check": "path", "form": "a verdict file path"},
  {"id": "owner", "check": "registry", "form": "W-<n>"},
  {"id": "snag", "check": "stem", "form": "a task id"},
  {"id": "session", "check": "stem", "form": "a journal file stem"}
 ],
 "epics": [
  {"area": "project", "id": "product", "label": "Product", "title": "Product", "goal": "Replace this row with the parts of the product.", "examples": "", "source": "forge/BOOT.md", "features": [{"id": "start", "title": "The first steps", "source": "forge/BOOT.md"}]}
 ]}
"""

# the stores (targets 1 and 2) have no text here: their own creators render them empty
TEXTS = {worklist.ROWS: ROWS_FILE, words.BOOT: BOOT_PAGE, "forge/project/COORDINATOR.md": COORDINATOR_PAGE,
         "forge/project/ROLES.md": ROLES_PAGE, "forge/project/PRINCIPLES.md": PRINCIPLES_PAGE}

# the values that are not empty; every other key of project.KEYS is written [] or null
VALUES = {"schema": "project/1", "forge_home": False, "first_task": 1,
          "secret_patterns": "forge/secret-patterns.yaml", "product_scope": "project",  # the id of the one board area
          "calibration_tool": "forge/tools/calibration.py",
          "code": [{"path": "forge/tests", "uses": ["tests"]}],  # the row `tests` of the workflow has folders to run
          "project_files": ["forge/project/**", "forge/BOOT.md", "forge/worklist.yaml", "forge/worklist-rows.yaml",
                            "forge/owner-words.yaml", "forge/baselines/**", "forge/specs/**", "forge/archive/**", "logs/**",
                            ".github/workflows/**", REMOTE]}


def area(product):
    """The one board area of a new project; the product's name stands in this row only, never in a page (a `P5` there would cite)."""
    return {"id": "project", "label": product, "plan": "Plan: %s" % product, "epics": "Epics",
            "goal": "Goal: write it in forge/project/project.json, board_areas",
            "aim": "What the product is for: write it in forge/project/project.json, board_areas"}


def data_text(product, language, keys=()):
    given = dict(VALUES, chat_language=language, board_areas=[area(product)], **dict(keys))
    doc = {key: given.get(key, [] if nullable == project.LIST else None) for key, (_, nullable, _) in project.KEYS.items()}
    return json.dumps(doc, ensure_ascii=False, indent=2) + "\n"


def root_problem(root):
    """Why no project may start in this folder, or None; git that cannot answer is said and passed, as in every single-writer tool."""
    kind, why = journal.linked_worktree(root)
    if kind == "linked":
        return "root %s is a linked worktree: %s" % (root, journal.door(root, "start_project") + "; the forge's files must stand there first")
    if journal.NO_REPO in why:
        return "%s is not a git repository: run git init there first" % root
    if kind == "unknown":
        print("worktree not judged: %s" % why)
    return None


def text_at(path):
    """The text of a file as its bytes give it, or None when it cannot be read."""
    try:
        with open(path, "rb") as fh:
            return fh.read().decode("utf-8")
    except (OSError, UnicodeDecodeError):
        return None


def targets_of(root, origin, workflow):
    """The targets of this call: the workflow goes beside a ci.yml that stands, which is the project's own. One with the
    forge's very text is not: a start cut half-way left it, and two such workflows cancel each other's runs."""
    standing = os.path.join(root, WORKFLOW)
    beside = os.path.lexists(standing) and text_at(standing) != workflow
    return (*TARGETS[:-1], BESIDE if beside else WORKFLOW, *([] if origin is None else [REMOTE]), TARGETS[-1])


def look_problem(root, targets):
    """The refusal when any target stands (an empty file, a folder, a dangling link all count), else None."""
    there = [rel for rel in targets if os.path.lexists(os.path.join(root, rel))]
    if not there:
        return None
    lines = ["refused, nothing written: %d of %d targets exist: %s" % (len(there), len(targets), ", ".join(there)),
             "door: restore each from git, or remove it yourself"]
    gone = [rel for rel in targets if rel not in there and rel not in (BESIDE, REMOTE)]  # a start may never have written these
    if gone:
        lines.append("not there: %s -- in a project that has begun: git checkout HEAD -- <path>" % ", ".join(gone))
    return "\n".join(lines)


def key_fault(part, held):
    """Why a key of a part cannot be set, or "": it is a key of the data file, and its value a file of the part."""
    for key, value in part["keys"].items():
        if key not in project.KEYS or value not in held or project.KEYS[key][0](value):
            return "part %s: key %s is no key of the data file with a file of the part" % (part["id"], " ".join(key.split()))
    return ""


def manifest_fault(doc):
    """Why the release's manifest cannot be trusted, or ""."""
    if not isinstance(doc, dict) or doc.get("schema") != "forge-manifest/1":
        return "not an object of the schema forge-manifest/1"
    fault = PARTS(doc.get("parts")) or project._list(FILE_ROW)(doc.get("files"))
    for part in [] if fault else doc["parts"]:
        fault = fault or key_fault(part, [row["path"] for row in doc["files"] if row["part"] == part["id"]])
    return fault


def parts_of(root):
    """(the keys of the parts that are whole, the closing lines, the problem): the manifest is read once, here."""
    try:
        with open(os.path.join(root, MANIFEST), "rb") as fh:
            doc = project._parse(fh.read())
        fault = "a key stands twice" if project._repeats(doc) else manifest_fault(doc)
    except FileNotFoundError:
        return {}, ["parts not judged: no %s, this copy is no release" % MANIFEST], None
    except (OSError, project.Broken) as exc:
        fault = str(exc)
    if fault:
        return {}, [], "%s: %s; door: take the release again" % (MANIFEST, fault)
    keys, whole, broken = {}, [], []
    for part in doc["parts"]:
        held = [row["path"] for row in doc["files"] if row["part"] == part["id"]]
        gone = [path for path in held if not os.path.isfile(os.path.join(root, path))]
        if len(gone) == len(held):  # left out
            continue
        broken += ["part %s is not whole: %s is gone" % (part["id"], path) for path in gone]
        if not gone:
            whole.append(part["id"])
            keys.update(part["keys"])
    said = ", ".join(whole) or ("none whole" if broken else "none, the core alone")
    return keys, ["parts: " + said, *broken], None


def runnable(root):
    """The closing line on the git hooks, found in their folder as the start print counts them: a copy made by hand has no manifest.
    Windows keeps no executable bit, so a plain `git add` there commits a hook that git skips on Linux and macOS: they are staged
    here with the bit, and a later `git add` keeps it where core.fileMode is false, which `git init` sets on Windows."""
    folder = os.path.join(root, HOOKS)
    names = sorted(os.listdir(folder)) if os.path.isdir(folder) else []
    paths = [HOOKS + name for name in names if "." not in name and os.path.isfile(os.path.join(folder, name))]
    if not paths:
        return []
    try:
        for path in paths:
            os.chmod(os.path.join(root, path), 0o755)
        why = journal.git_text(root, ["add", "--chmod=+x", "--", *paths])[1]
    except OSError as exc:
        why = str(exc)
    if why:
        return ["before the first commit: git add --chmod=+x -- %s; without it git skips the forge's hooks on Linux and macOS (tried: %s)" % (
            " ".join(paths), " ".join(why.split()))]
    return ["staged with the right to run: " + ", ".join(paths)]


def judge(a, root):
    """(session, problems, found): every problem of the call at once; an absent folder gets no root or target check.
    found: what the writing needs, read here once."""
    session, problems = None, []
    try:
        session = journal.session_id(a.session)
    except journal.Refused as exc:
        problems.append(str(exc))
    fault = project.KEYS["chat_language"][0](a.chat_language)
    if fault:
        problems.append("--chat-language: %s" % fault)
    if not (a.product.strip() and a.product.isprintable()):
        problems.append("--product: must be a printable text that is not blank")
    if a.origin is not None and not (a.origin.isprintable() and ORIGIN.fullmatch(a.origin)):  # never printed: it may hold a password
        problems.append("--origin: must be a URL of a repository or git@host:path, with no password or token in it, no query, and in http no user name")
    if not os.path.isdir(root):  # a mistyped path never becomes a tree
        return session, problems + ["%s is no folder" % root], None
    workflow = text_at(SHIPPED)
    lost = None if workflow else "forge/start/ci.yml is empty or cannot be read; door: take the release again"
    keys, lines, broken = parts_of(root)
    targets = targets_of(root, a.origin, workflow)
    found = {"targets": targets, "workflow": workflow, "keys": keys, "lines": lines}
    return session, problems + [p for p in (root_problem(root), look_problem(root, targets), lost, broken) if p], found


def unfinished(path, why, written, also=""):
    """Name what stands after a write that stopped half-way; exit 1."""
    print("not finished: %s: %s; written: %s; remove what is written%s, then run again" % (path, why, ", ".join(written) or "none", also))
    return 1


def texts_of(a, found):
    """{target: text}; the two stores have none."""
    texts = {**TEXTS, project.REL: data_text(a.product, a.chat_language, found["keys"])}
    texts[found["targets"][len(TARGETS) - 1]] = found["workflow"]
    if a.origin is not None:
        texts[REMOTE] = json.dumps({"origin": a.origin, "measure_cleared": None, "old_roots": []}, indent=2) + "\n"
    return texts


def write(root, targets, texts):
    """Create the folders and the targets in order; 0, or 1 with what was written. Nothing is removed."""
    written, path = [], None
    try:
        for path in FOLDERS:
            os.makedirs(os.path.join(root, path), exist_ok=True)
        for path in targets:
            if path == worklist.LIST:
                why = worklist.create_empty(root)
            else:
                why = words.create_empty(root, path, texts.get(path))
            if why:  # another run's file: it is not named for removal
                return unfinished(path, why, written)
            written.append(path)
    except OSError as exc:  # a target may have been opened and not filled; what stands in a folder's place is not this run's
        return unfinished(path, exc, written, ", and %s if it stands" % path if path in targets else "")
    return 0


def closing(root, a, session, found):
    """The lines after a start: what stands, what is left to do, and from when the checks run."""
    targets = found["targets"]
    branch = journal.git_text(root, ["symbolic-ref", "--short", "-q", "HEAD"], ok=(0, 1))[0]  # None: git cannot say
    trunk = ["the forge reads `main` as the trunk; if yours has another name: git branch -m <your trunk> main"] if (branch or "").strip() not in ("", "main") else []
    beside = ["%s stands already, it is yours and is not touched: the forge's workflow is %s; if yours has a job all-green too, "
              "rename that job: GitHub cannot tell two checks of one name apart" % (WORKFLOW, BESIDE)] if BESIDE in targets else []
    table = VALUES["secret_patterns"]
    bring = [] if os.path.isfile(os.path.join(root, table)) else ["before the first commit: bring %s; the commit hook refuses without it" % table]
    remote = [] if os.path.isfile(os.path.join(root, REMOTE)) else [
        "before the first push: write %s with the keys origin (your repository's URL), measure_cleared (null) and old_roots ([]); "
        "the push hook refuses without it (--origin URL at the start writes it)" % REMOTE]
    version = text_at(os.path.join(root, VERSION))
    return ["started in %s: %d files" % (root, len(targets)), *("  " + rel for rel in targets), *beside, *(["forge version " + version.strip()] if version else []),
            *found["lines"],
            *trunk,
            "now: python -B forge/tools/project.py check",
            "then: replace the lines in angle brackets in forge/BOOT.md and the pages of forge/project/",
            *bring,
            "git runs the forge's commit and push checks, the secret check among them, from the first session start on, "
            "which sets core.hooksPath when it is unset; a commit made before it is not checked",
            *remote,
            "if the project is on GitHub: make the check all-green required for main in the repository's settings; until then a red run stops no merge",
            "first task: python -B forge/tools/dispatch.py new --session %s ... (python -B forge/tools/dispatch.py form)" % session]


def main(argv=None):
    p = argparse.ArgumentParser(prog="start_project.py", description=__doc__.split("\n")[0])
    p.add_argument("--session")
    p.add_argument("--chat-language", required=True)
    p.add_argument("--product", required=True)
    p.add_argument("--origin", help="the URL of your repository, or git@host:path; writes forge/remote.json")
    p.add_argument("--root", default=os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
    a = p.parse_args(argv)
    root = os.path.abspath(a.root)
    session, problems, found = judge(a, root)
    if problems:
        print(words.refusal_text(problems))
        return 2
    found["lines"] += runnable(root)  # before the writing: a start cut after its last file is refused when it is run again
    code = write(root, found["targets"], texts_of(a, found))
    if code:
        return code
    print("\n".join(closing(root, a, session, found)))
    return 0


if __name__ == "__main__":
    for stream in (sys.stdout, sys.stderr):
        stream.reconfigure(encoding="utf-8")
    sys.exit(main())
