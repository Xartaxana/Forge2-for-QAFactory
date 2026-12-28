# card: L-705ZSB
"""One run starts a project: its data file, its pages and its empty stores. Nothing that exists is overwritten.

Run: start_project.py --session S --chat-language L --product NAME [--root D].
Exit 0 written; 2 refused, nothing written; 1 a write failed after the look (what stands is named)."""
import argparse
import json
import os
import sys

import journal
import project
import words
import worklist

# in the order of writing; the data file is last: without it every tool says so, and a run cut half-way cannot pass for a project
TARGETS = (worklist.LIST, words.REG, worklist.ROWS, words.BOOT, "forge/project/COORDINATOR.md", "forge/project/ROLES.md",
           "forge/project/PRINCIPLES.md", project.REL)
FOLDERS = ("forge", "forge/project", "logs/journal")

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
          "secret_patterns": "forge/secret-patterns.yaml",
          "project_files": ["forge/project/**", "forge/BOOT.md", "forge/worklist.yaml", "forge/worklist-rows.yaml",
                            "forge/owner-words.yaml", "forge/baselines/**", "forge/specs/**", "forge/archive/**", "logs/**"]}


def area(product):
    """The one board area of a new project; the product's name stands in this row only, never in a page (a `P5` there would cite)."""
    return {"id": "project", "label": product, "plan": "Plan: %s" % product, "epics": "Epics",
            "goal": "Goal: write it in forge/project/project.json, board_areas",
            "aim": "What the product is for: write it in forge/project/project.json, board_areas"}


def data_text(product, language):
    given = dict(VALUES, chat_language=language, board_areas=[area(product)])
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


def look_problem(root):
    """The refusal when any target stands (an empty file, a folder, a dangling link all count), else None."""
    there = [rel for rel in TARGETS if os.path.lexists(os.path.join(root, rel))]
    if not there:
        return None
    lines = ["refused, nothing written: %d of %d targets exist: %s" % (len(there), len(TARGETS), ", ".join(there)),
             "door: restore each from git, or remove it yourself"]
    gone = [rel for rel in TARGETS if rel not in there]
    if gone:
        lines.append("not there: %s -- in a project that has begun: git checkout HEAD -- <path>" % ", ".join(gone))
    return "\n".join(lines)


def judge(a, root):
    """(session, problems): every problem of the call at once; an absent folder gets no root or target check."""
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
    if not os.path.isdir(root):  # a mistyped path never becomes a tree
        return session, problems + ["%s is no folder" % root]
    return session, problems + [p for p in (root_problem(root), look_problem(root)) if p]


def unfinished(path, why, written, also=""):
    """Name what stands after a write that stopped half-way; exit 1."""
    print("not finished: %s: %s; written: %s; remove what is written%s, then run again" % (path, why, ", ".join(written) or "none", also))
    return 1


def write(root, texts):
    """Create the folders and the targets in order; 0, or 1 with what was written. Nothing is removed."""
    written, path = [], None
    try:
        for path in FOLDERS:
            os.makedirs(os.path.join(root, path), exist_ok=True)
        for path in TARGETS:
            if path == worklist.LIST:
                why = worklist.create_empty(root)
            else:
                why = words.create_empty(root, path, texts.get(path))
            if why:  # another run's file: it is not named for removal
                return unfinished(path, why, written)
            written.append(path)
    except OSError as exc:  # a target may have been opened and not filled; what stands in a folder's place is not this run's
        return unfinished(path, exc, written, ", and %s if it stands" % path if path in TARGETS else "")
    return 0


def main(argv=None):
    p = argparse.ArgumentParser(prog="start_project.py", description=__doc__.split("\n")[0])
    p.add_argument("--session")
    p.add_argument("--chat-language", required=True)
    p.add_argument("--product", required=True)
    p.add_argument("--root", default=os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
    a = p.parse_args(argv)
    root = os.path.abspath(a.root)
    session, problems = judge(a, root)
    if problems:
        print(words.refusal_text(problems))
        return 2
    code = write(root, {**TEXTS, project.REL: data_text(a.product, a.chat_language)})
    if code:
        return code
    branch = journal.git_text(root, ["symbolic-ref", "--short", "-q", "HEAD"], ok=(0, 1))[0]  # None: git cannot say
    trunk = ["the forge reads `main` as the trunk; if yours has another name: git branch -m <your trunk> main"] if (branch or "").strip() not in ("", "main") else []
    table = VALUES["secret_patterns"]
    bring = [] if os.path.isfile(os.path.join(root, table)) else ["before the first commit: bring %s; the commit hook refuses without it" % table]
    print("\n".join(["started in %s: %d files" % (root, len(TARGETS)), *("  " + rel for rel in TARGETS),
                     *trunk,
                     "now: python -B forge/tools/project.py check",
                     "then: replace the lines in angle brackets in forge/BOOT.md and the pages of forge/project/",
                     *bring,
                     "before the first push: write forge/remote.json; the push hook refuses without it",
                     "first task: python -B forge/tools/dispatch.py new --session %s ... (python -B forge/tools/dispatch.py form)" % session]))
    return 0


if __name__ == "__main__":
    for stream in (sys.stdout, sys.stderr):
        stream.reconfigure(encoding="utf-8")
    sys.exit(main())
