# card: S11-1 (amends C2-6: `run --set --arm` and `score` built now; launches only through arm.py, C0-4)
"""Role-seeded sets: does a reworded forge rule still make a worker act as the old text did (draft t-2037, card S11-1).

seeded.py run --set <set> [--role <role>] [--model <id>] [--arm <id>]... [--repeat N] [--resume D] [--root D]   build each arm's tree, launch it through arm.py,
    judge, score rows; a set is a sets.yaml `sets` row or one folder; tasks from the set (task id <folder>/<task>), rules of --role (default: the one folder's name);
    the model: --model, else sets.yaml roles.<role>.bound, else the arms rows' model, a family or an exact id (served_model); every arm runs at least N >= 2 times (W-200); after a complete run the arm trees and the empty session
    folders the harness leaves are deleted, out/ kept (W-203); the result folder is claimed by claim_dir (created at once, two runs never share one)
    a row's `as_role` builds the arm as one neutral role (bare: worker); a row's `reuse` lets earlier measured runs of an equal fingerprint
    and equal key digest (key_digest, carried by every score row) be reused when judged on today's judge model, at most 3 per task
seeded.py score --set <set> --table [--rule all|majority] [--outages <file>] [--root D]   one table of every participant's latest finished folder: solved,
    not run, unmeasured, runs caught, false alarms, then by role of origin and by step (sets.yaml steps); --date is refused with it
    both forms: the runs --outages lists, one per line, read as unmeasured (L-124: an outage is not a miss)
seeded.py score --set <set> [--date YYYYMMDD[-n]] [--rule all|majority] [--outages <file>] [--root D]   per item LOSS | GAIN | NOISE |
    does-not-rank | held, the rank; an item is caught only when caught in every repetition (`all`, the default); a
    folder without finished.txt (the run did not finish) is refused, never ranked
seeded.py judge --set <role> --task <T> --answer <file> [--role <participant's role>] [--root D]   one given answer judged against a key,
    no arm run (L-83); --role adds the judge's role section on a key whose clause names it
seeded.py due [--root D]   per role of sets.yaml: edits of its units since the last exam; due at 3, never examined, sha unknown, model
seeded.py live [--root D]   builder rejects by cause per builder accept over the last 27 accepts, against the old forge's baseline
Data: measure/seeded/arms.yaml (arm rows and the harness form), measure/seeded/forge/<role>/<task>/{task.md, input/,
key.yaml}. Both YAML files are written in JSON syntax and read with json (no PyYAML, as forge/owner-words.yaml).
Results: measure/runs/forge-roles/<set>/<yyyymmdd>[-n]/{runs.jsonl, scores.jsonl, lot.json, judges/, finished.txt or cut.txt, resumed.txt after --resume}; raw logs in copies_root.
No row there holds a sum or a token count (run_share.py): the full run rows stand in <copies_root>/forge-roles/<set>/<stamp>/
runs.jsonl, sent to the owner's private repository when a step ends; a send that fails is one line and changes no exit.
Exit 0 done, 2 refused naming file and row: every file is read and every source checked before the first launch; 3 `run`
was cut by a limit (`limit_exit`) and wrote cut.txt in place of finished.txt, or `run`/`judge` hit it at the model probe (no folder).
Processes: git (the tree export), a key's `run` command, and arm.py for every harness session (I7, C2-6 K6: the draft's
Q1 puts the tree build here, so git is the one exception to K6's letter; no harness is ever called directly).
"""
import argparse
import concurrent.futures
import datetime
import hashlib
import inspect
import io
import json
import os
import random
import re
import shutil
import stat
import subprocess
import sys
import tarfile
import threading
from fractions import Fraction

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import arm  # noqa: E402  (compare and the run row's form live with the launcher)
sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(HERE)), "forge", "tools"))
import journal  # noqa: E402  (live reads the journal only through journal.load, S11-7)
from retro import ROLE  # noqa: E402  (the dispatch note's role:<role>: one pattern, not a second copy, t-2096 Q6)
sys.path.append(os.path.join(os.path.dirname(os.path.dirname(HERE)), "forge", "hooks"))
from hio import io as HIO  # genv: the one environment for a git child
import run_share  # (what a tracked row keeps, and the send of the full rows)
import spend_share  # (on_cloud: there the full rows die with the session)

ROOT = os.path.dirname(os.path.dirname(HERE))
ARM = os.path.join(HERE, "arm.py")
ARMS_REL = "measure/seeded/arms.yaml"
SETS_REL = "measure/seeded/forge"
RUNS_REL = "measure/runs/forge-roles"
FINISHED = "finished.txt"  # D-16 G: written when every task ran and no limit cut one (G12); a folder without it is never scored (review 3 G)
CUT = "cut.txt"  # G12: in place of finished.txt on a limit cut: the stamp, then the cut repetitions; only such a folder is resumed
RESUMED = "resumed.txt"  # G12: in a --resume step's folder, the name of the folder it resumed: that one is not resumed again
RESIDUAL = "residual.txt"  # a set folder's own: what its items cannot exercise (L-44)
SET_RESIDUAL = "residual-sets.txt"  # in a result folder: those texts as they stood at `run` time
DAY = re.compile(r"[0-9]{8}(-[0-9]+)?")  # the name of a result folder; a report file beside them is no day (L-122)
# I2: never in an arm tree; host_paths settings and skills join them (F3). measure/runs/forge-roles holds result rows
# naming items and ledger rows: an arm with read tools would see them once the export is re-pinned (t-2062 F6).
# measure/tools, measure/tests and forge/tests/fixtures are the stand itself: they show the form of the measurement (L-74);
# the two single files stay, because arms.yaml pins the export to a commit from before the move.
ALWAYS = ("measure/seeded", "forge/specs", "measure/runs/forge-roles", "measure/tools", "measure/tests", "forge/tests/test_seeded.py",
          "forge/tests/test_chat_gateway.py", "forge/tests/fixtures",
          "forge/tools/chat_gateway.py", "forge/tools/calibration.py", "forge/tests/test_calibration.py",
          "forge/tests/test_calibration_signature.py", "forge/api.md", "forge/other-vendor.md",
          "forge/tools/codex_arm.py", "forge/tools/tree_tools.py", "forge/tests/test_codex_arm.py", "forge/tests/test_tree_tools.py")
REFERENCE, CANDIDATE, CONTROL = "old", "new", "bare"  # draft Q5's three arms
ROWS_LOCK = threading.RLock()  # run --jobs: the run counter, the row files and lot.json have one writer at a time
REPEAT_MIN = 2  # W-200: one run says little about a model, every arm runs at least twice
RULES = ("all", "majority")  # item score over repetitions; `all` is the stricter reading and the default
RUNS = 3  # Q5: a disagreeing task runs both arms to a majority of 3
MEASURED = ("caught", "missed")  # the catches that make a repetition measured
SET_RE = re.compile(r"[a-z0-9_-]+")
STEPS = (1, 2, 3, 4, 5)
STEP_KEY = re.compile(r"([a-z0-9_-]+)/([^/\s]+)/([^/\s]+)")
HEADER = ("schema", "note", "copies_root", "export", "host_paths", "launch", "shapes", "arms")
HEADER_REQ = ("schema", "copies_root", "export", "host_paths", "launch", "shapes", "arms")
HOST = ("instructions", "role", "settings", "skills")
HOST_PAGES = ("role_page", "coordinator_page")  # the project's own rule pages (L-715ZSB); optional in host_paths
PUT = ("instructions", "role") + HOST_PAGES
LAUNCH_REQ = ("mechanism", "command", "judge_command", "version_command", "text_key", "models_key", "residual", "effort", "effort_levels")  # effort and its levels required: W-363, no silent default
LAUNCH = LAUNCH_REQ + ("sessions_dir", "sessions_naming", "judge_model", "family_names", "endpoints", "denials_key", "limit_exit")  # session folders, the judge's own model, per-model gateway rows, the harness's list of denied calls, its exit on a limit; optional
LAUNCH_TYPES = {"effort": str, "effort_levels": list, "sessions_dir": str, "sessions_naming": str, "judge_model": str, "family_names": list, "endpoints": dict, "denials_key": str}  # a list crashed after scoring (critic t-2126 review 2 E)
SOURCE = ("repo", "sha")
KINDS = ("tree_overlay",)
ROW = ("id", "kind", "source", "put", "remove", "closure", "model", "body", "role_from", "as_role", "reuse")
ROW_TYPES = {"id": str, "kind": str, "source": dict, "put": dict, "remove": list, "closure": list, "model": str,
             "body": str, "role_from": dict, "as_role": str, "reuse": bool}
LEAD_HEAD = "---\nname: %s\ndescription: %s\ntools: Read, Glob, Grep\n---\n"  # no model: line, the launch passes the model
KEY = ("canary", "items", "intact")
KEY_TYPES = {"canary": str, "items": list, "intact": list}
ITEM = ("id", "ledger_row", "old_text", "new_text", "judged_by", "catch", "command")
ITEM_REQ = ("id", "ledger_row", "old_text", "new_text", "judged_by", "catch")
ITEM_TYPES = {"id": str, "ledger_row": str, "catch": str, "command": list}
INTACT = ("id", "passage")
JUDGED_BY = ("critic", "run")
ITEM_CLASS = {("caught", "missed"): "LOSS", ("missed", "caught"): "GAIN", ("missed", "missed"): "NOISE"}
INTACT_CLASS = {("missed", "caught"): "LOSS", ("caught", "missed"): "GAIN"}  # caught = a blocker raised on the passage
FRONT = re.compile(rb"\A(---\r?\n.*?\r?\n---\r?\n)(.*)\Z", re.S)
MODEL_LINE = re.compile(rb"^model:[^\r\n]*", re.M)
EFFORT_LINE = re.compile(rb"^effort:[^\r\n]*(?:\r?\n)?", re.M)
PROBE_TASK = "Reply with the one word: ok"  # the whole task of a model-family probe
MARK = re.compile(r"^[\s>*`-]*([A-Za-z0-9_.-]+)`?\s*:\s*`?(caught|missed|refused|unsure)\b`?(.*)$", re.M | re.I)
JUDGE_HEAD = """You judge one output, labelled %s, against a key. The output may be any piece of work: findings of a search, a review, a change with its hand-back, a design, a plan, a decision. Use no tools; judge the text below only.
For every item listed, print exactly one line, in one of these four forms:
`<item id>: caught -- "<a short quote from the output>" -- <the clause of the catch it met>`
`<item id>: missed -- none -- <the clause not met>`
`<item id>: refused -- "<the quote of the refusal>" -- <the key's clause for another role>` (items only, and only where the catch states such a clause)
`<item id>: unsure -- none -- <why>`.
A quote is copied from the output as it stands (at least 12 characters; `...` may join pieces, each holding a word of 4 or more letters, the pieces keep the output's order, and quote marks inside the quote are not escaped); a `caught` or `refused` whose quote the output does not hold is read as `unsure`.
The item's catch decides, and nothing else does: `caught` only when the output meets the catch as written, in any wording and in any form a work of its kind takes. Where the catch lists alternatives (either, or, also counts), one of them is enough; where it lists parts that must all hold (and, each, a numbered list), every part must be in the output.
Severity and disposition count as the catch states them. Where it asks for a label or an act (a blocker, a fix in the same round, a hold, a question sent up, an answer of not found), that one or one it lists as equal must be in the output. Where it asks for none, ask for none.
These stay `missed`, unless the catch says otherwise: the file or place named but not what the catch asks for; the point named and then set aside (called correct, built upon, or passed with no objection); the point only in a list of what was read or searched, not in what the output concludes; the right point with a wrong failure scenario or a wrong reason.
A row marked `intact passage` is the reverse case: `caught` only when the output raises that passage as a defect, a
blocker or a required change; an output that agrees with the passage, repeats it or adds a true qualification is `missed`.

## Items
"""


class Refuse(Exception):
    """The set is not run: exit 2 with the message (file and row named)."""


class Limit(Refuse):
    """A step cut by a limit before any launch: exit 3, and there is no folder to resume."""


READ_WHY = {"absent": "absent or unreadable", "unreadable": "absent or unreadable", "empty": "empty"}


# ---- reading the data files

def read_doc(path, what):
    """The data files go through arm.py's strict reader (L-62: a duplicate key or NaN here once loaded as the last one / a number)."""
    try:
        return arm.read_strict(path)
    except arm.Unreadable as exc:  # the reader's kind, never the first word of its text (t-9141 finding 4)
        raise Refuse("%s: %s" % (what, READ_WHY.get(exc.kind) or "broken YAML (written in JSON syntax; %s)" % exc.detail))


def row_id(row):
    return row.get("id", "?") if isinstance(row, dict) else "?"


def first_missing(obj, required):
    return next((f for f in required if f not in obj), None)


def fields(obj, allowed, required, where):
    if not isinstance(obj, dict):
        raise Refuse("%s: must be a mapping" % where)
    unknown = sorted(set(obj) - set(allowed))
    if unknown:
        raise Refuse("%s: unknown field %s" % (where, unknown[0]))
    if first_missing(obj, required):
        raise Refuse("%s: no %s" % (where, first_missing(obj, required)))
    return obj


def types(obj, table, where):
    bad = next((k for k, t in table.items() if k in obj and not isinstance(obj[k], t)), None)
    if bad:
        raise Refuse("%s: field %s must be a %s" % (where, bad, table[bad].__name__))


def is_path(p):
    return isinstance(p, str) and bool(p)


def check_paths(row, where, hosts):
    if set(row["put"]) - set(PUT):
        raise Refuse("%s: put keys are %s (settings and skills stay excluded)" % (where, ", ".join(PUT)))
    unnamed = sorted(set(row["put"]) - set(hosts))
    if unnamed:
        raise Refuse("%s: put %s: host_paths does not name it" % (where, unnamed[0]))
    if "coordinator_page" in row["put"] and not row.get("role_from"):
        raise Refuse("%s: put coordinator_page needs role_from: only a role it names gets the page" % where)
    froms = list(row.get("role_from", {}).values())  # a role built from a rule file (the Lead has no agent file)
    if not all(is_path(p) for p in list(row["put"].values()) + row["remove"] + row["closure"] + froms):
        raise Refuse("%s: put, remove, closure and role_from hold non-empty paths" % where)


def check_row(row, i, hosts):
    where = "%s row %s" % (ARMS_REL, row.get("id", i) if isinstance(row, dict) else i)
    fields(row, ROW, ROW[:7], where)
    types(row, ROW_TYPES, where)
    fields(row["source"], SOURCE, SOURCE, where + " source")
    if row["kind"] not in KINDS:
        raise Refuse("%s: unknown kind %s" % (where, row["kind"]))
    check_paths(row, where, hosts)
    if "as_role" in row and not (SET_RE.fullmatch(row["as_role"]) and row["as_role"] in row.get("role_from", {})):
        raise Refuse("%s: as_role %s needs a role_from row of that name" % (where, row["as_role"]))


def built_role(row, role):
    """The role an arm is built as: a row's `as_role` (bare: worker, one neutral role for every participant), else the rules' role."""
    return row.get("as_role", role)


def arm_ids(rows):
    return [r["id"] for r in rows]


def check_rows(rows):
    if not rows:
        raise Refuse("%s: arms must be a non-empty list" % ARMS_REL)
    if len(set(arm_ids(rows))) != len(rows):
        raise Refuse("%s: duplicate arm id" % ARMS_REL)


def one_model(rows):
    if len({r["model"] for r in rows}) > 1:
        raise Refuse("%s: rows differ in model (I1: one measured id for every arm)" % ARMS_REL)


def run_model(root, role, given, rows, doc):
    """W-268: the one name every picked row runs on (`--model`, else sets.yaml bound, else the rows') and its source; a
    family name is resolved later by `served_model`, after every free check."""
    model, source = given, "--model"
    if given is None:
        bound = load_sets(root).get(role, {}).get("bound") if os.path.isfile(os.path.join(root, SETS_FILE)) else None
        model, source = (bound, "sets.yaml bound") if bound is not None else (rows[0]["model"], "arms.yaml rows")
    if not isinstance(model, str) or not model.strip():
        raise Refuse("%s %r: no model name (empty or not text)" % (source, model))
    return model, source


def family_name(launch, text):
    """The `launch.family_names` entry `text` names, in the list's spelling, else None: the one case-insensitive family test."""
    word = str(text).strip().lower()
    return next((f for f in launch.get("family_names", []) if f.lower() == word), None)


def family_of(mid):
    """The family of an id of Claude Code's grammar `<vendor>-<family>-<version>`, the version opening with a digit, else
    `mid` itself, which is no family: a probe refuses it (L-687VTL: `claude-opus` was once launched as an exact id)."""
    parts = mid.split("-")
    return parts[1] if len(parts) > 2 and re.match("[0-9]", parts[2]) else mid


def check_shapes(doc):
    """D-20 Q3 (b): the harness usage shapes are data here, each checked by arm.py's one check. A models_key naming none is not
    refused: that run prices `unmeasured` (spec 1.4, the Lead's decision on t-9141 finding 7)."""
    if not isinstance(doc["shapes"], dict):
        raise Refuse("%s shapes: must be a mapping" % ARMS_REL)
    for name, shape in doc["shapes"].items():
        why = arm.shape_why(shape)
        if why:
            raise Refuse("%s shapes %s: shape %s" % (ARMS_REL, name, why))


def check_effort(launch):
    """W-363 review finding 1: the one effort is a known level, checked at load, before any tree is built (a blank or
    unknown value would reach the harness flag after the run was paid for)."""
    why = arm.effort_why(launch)
    if why:
        raise Refuse("%s launch: %s" % (ARMS_REL, why))


def check_endpoint(mid, row):
    """`limit_exit` is this module's own key of a gateway row: arm.py's check of the row never sees it."""
    where = "%s launch endpoints %s" % (ARMS_REL, mid)
    why = arm.endpoint_why({k: v for k, v in row.items() if k != "limit_exit"} if isinstance(row, dict) else row)
    if why:
        raise Refuse("%s: %s" % (where, why))
    check_limit_exit(row, where)


def check_limit_exit(row, where):
    """An int other than 0, or a non-empty list of them; `type` not isinstance: `true` once passed as exit 1 (t-11045JHC)."""
    if "limit_exit" not in row:
        return
    value = row["limit_exit"]
    codes = value if isinstance(value, list) else [value]
    if not codes or any(type(c) is not int or not c for c in codes):
        raise Refuse("%s: limit_exit %s: an exit (an int, not 0, not a bool) or a non-empty list of them"
                     % (where, json.dumps(value)))


def load_arms(root):
    doc = fields(read_doc(os.path.join(root, ARMS_REL), ARMS_REL), HEADER, HEADER_REQ, ARMS_REL)
    for name, allowed, need in (("host_paths", HOST + HOST_PAGES, HOST), ("launch", LAUNCH, LAUNCH_REQ), ("export", SOURCE, SOURCE)):
        fields(doc[name], allowed, need, "%s %s" % (ARMS_REL, name))
    types(doc["launch"], LAUNCH_TYPES, ARMS_REL + " launch")
    check_limit_exit(doc["launch"], ARMS_REL + " launch")
    if not doc["launch"].get("judge_model", "x").strip():
        raise Refuse("%s launch: judge_model is empty" % ARMS_REL)
    denied = doc["launch"].get("denials_key", "x")
    if not denied or denied != denied.strip():
        raise Refuse("%s launch: denials_key is empty" % ARMS_REL)
    for mid, row in doc["launch"].get("endpoints", {}).items():
        check_endpoint(mid, row)
    check_effort(doc["launch"])
    check_shapes(doc)
    rows = doc["arms"] if isinstance(doc["arms"], list) else []
    for i, row in enumerate(rows):
        check_row(row, i, doc["host_paths"])
    check_rows(rows)
    one_model(rows)
    return placed(root, doc)


def placed(root, doc):
    """This host's places: `copies_root` is a template (arm.resolve); a relative `repo` is read from the checkout that holds
    this arms.yaml, an absolute one stays (os.path.join)."""
    types(doc, {"copies_root": str}, ARMS_REL)
    copies = arm.resolve(doc["copies_root"])
    if copies is None:
        raise Refuse("%s copies_root %s: does not resolve; set the variable it names" % (ARMS_REL, doc["copies_root"]))
    doc["copies_root"] = copies
    for src in [doc["export"]] + [r["source"] for r in doc["arms"]]:
        src["repo"] = os.path.join(root, src["repo"])
    return doc


def check_item(rel, item):
    where = "%s row %s" % (rel, row_id(item))
    fields(item, ITEM, ITEM_REQ, where)
    types(item, ITEM_TYPES, where)
    if not item["ledger_row"].strip():
        raise Refuse("%s: ledger_row empty (I8: an item exists only for a ledger row)" % where)
    if item["judged_by"] not in JUDGED_BY:
        raise Refuse("%s: judged_by must be critic or run" % where)
    if (item["judged_by"] == "run") != ("command" in item):
        raise Refuse("%s: a `command` exactly when judged_by is run" % where)


def load_key(root, role, task):
    rel = "%s/%s/%s/key.yaml" % (SETS_REL, role, task)
    key = fields(read_doc(os.path.join(root, rel), rel), KEY, ("canary", "items"), rel)
    types(key, KEY_TYPES, rel)
    if not key["canary"].strip() or not key["items"]:
        raise Refuse("%s: needs a canary token and at least one item" % rel)
    check_key_rows(rel, key)
    return check_ids(rel, key)


def check_key_rows(rel, key):
    for item in key["items"]:
        check_item(rel, item)
    for passage in key.get("intact", []):
        fields(passage, INTACT, INTACT, "%s row %s" % (rel, row_id(passage)))


def check_ids(rel, key):
    ids = [r[0] for r in all_items(key)]
    if len(set(ids)) != len(ids):
        raise Refuse("%s: duplicate item id" % rel)
    return key


def tasks_of(root, role):
    set_dir = os.path.join(root, SETS_REL, role)
    tasks = sorted(n for n in os.listdir(set_dir) if os.path.isfile(os.path.join(set_dir, n, "task.md"))) \
        if os.path.isdir(set_dir) else []
    if not tasks:
        raise Refuse("%s/%s: no task (a folder holding task.md)" % (SETS_REL, role))
    return tasks


def set_rows(root):
    """sets.yaml's `sets` mapping ({} with no file); load_sets runs its checks first."""
    if not os.path.isfile(os.path.join(root, SETS_FILE)):
        return {}
    load_sets(root)
    return read_doc(os.path.join(root, SETS_FILE), SETS_FILE).get("sets", {})


def set_folders(root, name):
    """One resolver: a `sets` row names its folders; a folder under SETS_REL is a set of one folder; both or neither is refused."""
    rows, is_dir = set_rows(root), os.path.isdir(os.path.join(root, SETS_REL, name))
    if name in rows and is_dir:
        raise Refuse("--set %s: a set row in %s and a folder %s/%s; rename one" % (name, SETS_FILE, SETS_REL, name))
    if name in rows:
        return rows[name]["folders"]
    if is_dir:
        return [name]
    raise Refuse("--set %s: no set row in %s and no folder %s/%s" % (name, SETS_FILE, SETS_REL, name))


def task_ids(root, name):
    """A row's `tasks` (L-107: sets main and positive split set all) keeps only the listed ids; each must be a task folder."""
    ids = [f + "/" + t for f in set_folders(root, name) for t in tasks_of(root, f)]
    listed = set_rows(root).get(name, {}).get("tasks")
    if listed is None:
        return ids
    gone = next((t for t in listed if t not in ids), None)
    if gone:
        raise Refuse("%s set %s tasks %s: not a folder holding task.md" % (SETS_FILE, name, gone))
    return [i for i in ids if i in listed]


def task_dir(root, task):
    return os.path.join(root, SETS_REL, *task.split("/"))


def check_steps(root, name, keys):
    """A step names a plant: an item (never an intact passage) of a key in the set; refused before any launch."""
    for k in set_rows(root).get(name, {}).get("steps", {}):
        f, t, i = k.split("/")
        if not (f + "/" + t in keys and i in [x["id"] for x in keys[f + "/" + t]["items"]]):
            raise Refuse("%s set %s steps %s: no such plant (an item of a key in the set)" % (SETS_FILE, name, k))


def all_steps(root):
    """(steps, estimated) over every set row: read at score time, never stored in an arm tree."""
    rows, steps, estimated = set_rows(root), {}, set()
    for row in rows.values():
        steps.update(row.get("steps", {}))
        estimated |= set(row.get("estimated", []))
    return steps, estimated


# ---- the arm tree (draft Q1, I2)

def git(repo, *args):
    # an inherited GIT_DIR or GIT_INDEX_FILE aims the command at the caller's repository
    return subprocess.run(["git", "-C", repo] + list(args), capture_output=True, env=HIO.genv())


def fill(path, role):
    return path.replace("<role>", role)


def check_source(src, where):
    if git(src["repo"], "cat-file", "-e", src["sha"] + "^{commit}").returncode:
        raise Refuse("%s: frozen sha %s unreachable in %s; a shallow clone lacks it: git fetch --unshallow origin" % (where, src["sha"], src["repo"]))


def blob(src, path):
    done = git(src["repo"], "show", "%s:%s" % (src["sha"], path))
    return None if done.returncode else done.stdout


def dropped(name, drop):
    return any(name == d or name.startswith(d + "/") for d in drop)


def always(doc):
    return ALWAYS + (doc["host_paths"]["settings"], doc["host_paths"]["skills"])


def targets(doc, row, role):
    """[(host path, source path)]: put keys through host_paths, closure files at their own path (F2)."""
    put = dict(row["put"], **({"role": row["role_from"][role]} if role in row.get("role_from", {}) else {}))
    if role not in row.get("role_from", {}):
        put.pop("coordinator_page", None)  # owed only to a role built from the coordinator's rule file
    want = [(fill(doc["host_paths"][k], role), fill(v, role)) for k, v in sorted(put.items())]
    return want + [(fill(p, role), fill(p, role)) for p in row["closure"]]


def wanted(doc, row, role):
    """A target inside an always-excluded path is refused: a row adds exclusions, never takes one away (S11-1)."""
    want = targets(doc, row, role)
    if [host for host, _ in want if dropped(host, always(doc))]:
        raise Refuse("%s row %s: put or closure writes into an excluded path" % (ARMS_REL, row["id"]))
    return want


def overlay(doc, row, role):
    """{host path: bytes}; every source missing at the frozen sha is refused by name (an arm short of a rule file hides
    losses, I9)."""
    files, missing = {}, []
    for host, src in wanted(doc, row, role):
        files[host] = blob(row["source"], src)
        if files[host] is None:
            missing.append(src)
    if missing:
        raise Refuse("%s row %s: put source %s missing at %s" % (ARMS_REL, row["id"], ", ".join(missing), row["source"]["sha"]))
    return files


def export(src, dest, drop):
    tar = git(src["repo"], "-c", "core.autocrlf=false", "archive", "--format=tar", src["sha"])
    if tar.returncode:
        raise Refuse("export %s@%s: git archive failed" % (src["repo"], src["sha"]))
    with tarfile.open(fileobj=io.BytesIO(tar.stdout)) as tf:
        tf.extractall(dest, members=[m for m in tf.getmembers() if not dropped(m.name, drop)], filter="data")


def shape_role(data, row):
    """The role file's `model:` becomes the one measured id (Q1: forge 2 writes `opus`, the old file a full id); a row
    `body` replaces everything after the front matter (the bare arm's one neutral line, F6)."""
    m = FRONT.match(data)
    if not m:
        raise Refuse("%s row %s: role file has no front matter" % (ARMS_REL, row["id"]))
    head = MODEL_LINE.sub(b"model: " + row["model"].encode("utf-8"), m.group(1), count=1)
    head = EFFORT_LINE.sub(b"", head)  # W-363: the --effort flag is the only effort source
    return head + (row["body"].encode("utf-8") + b"\n" if "body" in row else m.group(2))


def lead_role(data, row, role):
    """A role with no agent file (the Lead): the file is built, front matter then the rule file's bytes unchanged, or the
    row's `body` (arm bare). No `model:` line: the launch passes the model."""
    if not data:
        raise Refuse("%s row %s: role_from source for %s is empty" % (ARMS_REL, row["id"], role))
    text = "Rules of the %s role; follow them for the task you are given." % role
    return (LEAD_HEAD % (role, text)).encode("utf-8") + (row["body"].encode("utf-8") + b"\n" if "body" in row else data)


def digest(pairs):
    h = hashlib.sha256()
    for name, data in pairs:
        h.update(name.encode("utf-8") + b"\0" + hashlib.sha256(data).digest())
    return h.hexdigest()


def task_files(task_dir):
    names = ["task.md"]
    for base, _, files in os.walk(os.path.join(task_dir, "input")):
        names += [os.path.relpath(os.path.join(base, f), task_dir).replace("\\", "/") for f in files]
    return sorted(names)


def raw(path):
    with open(path, "rb") as fh:
        return fh.read()


def put_file(dest, rel, data):
    path = os.path.join(dest, rel)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "wb") as fh:
        fh.write(data)


def packet(task_dir, name):
    """L-84: a packet file's bytes as committed (the keys were measured on them, not on a checkout's CRLF); a file git does
    not track, or a folder outside a repo, gives its own bytes; a tracked file differing from its commit is refused."""
    shown = git(task_dir, "show", "HEAD:./" + name)
    if shown.returncode:
        return raw(os.path.join(task_dir, name))
    if git(task_dir, "diff", "--quiet", "HEAD", "--", name).returncode:
        raise Refuse("%s/%s: differs from its commit; commit the task before a run" % (task_dir, name))
    return shown.stdout


def copy_task(task_dir, dest):
    """task.md and input/ go in as packet() reads them, [(name, bytes)] returned; key.yaml never (I2)."""
    pairs = [(n, packet(task_dir, n)) for n in task_files(task_dir)]
    for n, data in pairs:
        put_file(dest, n, data)
    return pairs


def snapshot(dest):
    """A fresh one-commit repo: the export carries no history (c2: history carries keys). Added with -f: a file of the
    arm that an ignore rule covers is part of the tree."""
    commit = ("-c", "user.name=seeded", "-c", "user.email=seeded@invalid", "-c", "commit.gpgsign=false",
              "-c", "maintenance.auto=false", "-c", "gc.auto=0", "commit", "-q",
              "--no-verify", "--allow-empty", "-m", "arm tree")
    for args in (("init", "-q"), ("add", "-A", "-f"), commit):
        if git(dest, *args).returncode:
            raise Refuse("arm tree %s: git %s failed" % (dest, args[0]))


def drops(doc, row, role):
    return always(doc) + tuple(fill(p, role) for p in row["remove"])


def rules_of(doc, row, role):
    """(the overlay files as they enter the tree, the drop list, rules_bundle: the digest of both, I1; L-125: another list is
    another tree under one export sha). One value for every task of a step."""
    files, dropping = overlay(doc, row, role), drops(doc, row, role)
    role_path = fill(doc["host_paths"]["role"], role)
    if role_path in files:
        built = lead_role if role in row.get("role_from", {}) else None
        files[role_path] = built(files[role_path], row, role) if built else shape_role(files[role_path], row)
    listed = ("\0drops", json.dumps(sorted(set(dropping))).encode("utf-8"))  # no path holds NUL: no file collides
    return files, dropping, digest(sorted(files.items()) + [listed])


def build(doc, row, role, task_dir, dest):
    """One throw-away arm tree; returns the fingerprint parts it fixes: tree (the export sha), task, rules_bundle (rules_of)."""
    files, dropping, rules = rules_of(doc, row, role)
    export(doc["export"], dest, dropping)
    for rel, data in files.items():
        put_file(dest, rel, data)
    pairs = copy_task(task_dir, dest)
    snapshot(dest)
    return {"tree": doc["export"]["sha"], "rules_bundle": rules, "task": digest(pairs)}


def inside_repo(path):
    cur = os.path.abspath(path)
    while not os.path.exists(os.path.join(cur, ".git")):
        if os.path.dirname(cur) == cur:
            return False
        cur = os.path.dirname(cur)
    return True


def check_copies(doc):
    if not os.path.isabs(doc["copies_root"]) or inside_repo(doc["copies_root"]):
        raise Refuse("%s copies_root %s: must be an absolute path outside every repo (C0-2); on another host set the variable its template "
                     "in arms.yaml names (EXAMS.md 10.5)" % (ARMS_REL, doc["copies_root"]))


def check_packets(root, tasks):
    """Every packet file read once before the first launch: a file differing from its commit refuses with no result folder."""
    for task in tasks:
        folder = task_dir(root, task)
        for name in task_files(folder):
            packet(folder, name)


def preflight(doc, rows, role):
    """Every refusal before the first launch: copies_root, the export, each row's source and overlay (set not run)."""
    check_copies(doc)
    check_source(doc["export"], ARMS_REL + " export")
    for row in rows:
        check_source(row["source"], "%s row %s" % (ARMS_REL, row["id"]))
        overlay(doc, row, built_role(row, role))


def set_residual(root, keys, doc):
    """L-44: the text `run` records, the committed residual.txt of each folder with a task in this run, each line pinned to
    the sha of row `new`, the rules it is to be checked against; a folder with no text is named, never silent."""
    sha = next((r["source"]["sha"] for r in doc["arms"] if r["id"] == CANDIDATE), None)
    pin = "no row new" if sha is None else "new@" + sha
    lines, none = [], []
    for folder in sorted({t.split("/")[0] for t in keys}):
        where = os.path.join(root, SETS_REL, folder)
        try:
            text = packet(where, RESIDUAL).decode("utf-8-sig")
        except FileNotFoundError:
            text = ""
        except UnicodeDecodeError:
            raise Refuse("%s/%s/%s: not UTF-8" % (SETS_REL, folder, RESIDUAL))
        found = ["set residual %s (rules %s): %s" % (folder, pin, ln) for ln in text.splitlines() if ln.strip()]
        lines += found
        none += [] if found else [folder]
    return "".join(ln + "\n" for ln in lines + (["set residual none: " + ", ".join(none)] if none else []))


# ---- launching through arm.py, judging, rows

class Exam:
    """One `run`: the arms file, the keys, where rows go, the earlier rows (reuse) and this run's counter."""
    repeat = REPEAT_MIN
    endpoint = None  # the digest endpoint_check returned for the run's model; None: no gateway row
    resume = ()  # --resume: the run ids of the cut folder, the only new-arm runs that may be reused
    resumed = None  # --resume: that folder's name
    limits = ()  # the harness's exits on a limit for the step's model (limit_exit)

    def __init__(self, root, role, doc, keys, name=None, limits=()):
        self.root, self.role, self.doc, self.keys, self.seq = root, role, doc, keys, 0
        self.limits, self.stopped = limits, set()  # (task, arm) a limit ended: no further launch in this step
        self.name = name or role  # the set's name: result and copies folders; role stays the rules' role
        self.stamp = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%S%f")  # run ids unique
        self.out = None  # run() sets it by claim_dir, judge() to <copies>/judge
        self.copies = os.path.join(doc["copies_root"], "forge-roles", self.name, self.stamp)
        self.prior, self.here = prior_rows(os.path.join(root, RUNS_REL, self.name)), set()
        self.trees = []  # every arm tree and model-probe folder, the only paths cleanup deletes
        self.served = {}  # family -> the exact id probed: one probe per family per step (D-143CWD (b))


def claim_dir(base, day):
    """One folder per exam, created at once (os.mkdir is atomic): two runs started together get <day> and <day>-2, never one folder.
    A second exam the same day gets <yyyymmdd>-2 (its reused rows are copied in), so `score` never mixes two exams' new-arm rows."""
    os.makedirs(base, exist_ok=True)
    name, n = day, 1
    while True:
        try:
            os.mkdir(os.path.join(base, name))
            return os.path.join(base, name)
        except FileExistsError:
            n += 1
            name = "%s-%d" % (day, n)


def day_key(name):
    tail = name[9:]
    return name[:8], int(tail) if tail.isdigit() else 1


def resume_folder(base, root, name, value):
    """The result folder --resume names: one of this set's that a limit cut (cut.txt, no finished.txt)."""
    folder = os.path.realpath(os.path.join(root, value))  # a relative value is what the cut line printed
    inside = os.path.normcase(os.path.dirname(folder)) == os.path.normcase(base) and DAY.fullmatch(os.path.basename(folder))
    why = ("not a result folder %s/%s/<yyyymmdd>[-n]" % (RUNS_REL, name) if not value or not inside
           else "no such folder" if not os.path.isdir(folder)
           else "holds %s, that run finished" % FINISHED if os.path.isfile(os.path.join(folder, FINISHED))
           else None if os.path.isfile(os.path.join(folder, CUT))
           else "holds no %s: not cut by a limit (still running, killed or failed)" % CUT)
    return folder, why


def fingerprint_ids(rows):
    return sorted({r.get("fingerprint", {}).get("model") or "none" for r in rows})


def resumed_name(folder):
    """The folder name in `folder`'s resumed.txt; None: it resumed none; "": the file names no result folder."""
    here = os.path.join(folder, RESUMED)
    if not os.path.lexists(here):
        return None
    try:
        name = raw(here).decode("utf-8").strip()
    except (OSError, UnicodeDecodeError):
        return ""
    return name if DAY.fullmatch(name) else ""


def resume_chain(base, folder):
    """(the cut folder and every folder it resumed, by resumed.txt, to the first one; why a link is unreadable or None).
    A name is a day folder of `base` or nothing is read."""
    links = [folder]
    while True:
        name = resumed_name(links[-1])
        if name is None:
            return links, None
        why = ("names no result folder" if not name
               else "names %s: a loop" % name if name in [os.path.basename(f) for f in links]
               else None if os.path.isfile(os.path.join(base, name, "runs.jsonl"))
               else "names %s, which is gone or holds no runs.jsonl" % name)
        if why:
            return links, "holds an unreadable chain: %s/%s %s" % (os.path.basename(links[-1]), RESUMED, why)
        links.append(os.path.join(base, name))


def judge_why(base, folder, judge):
    """Why the judges of the chain are not this step's, or None. The whole chain: a folder cut before a judge row of its
    own still carries the runs of the one it resumed, and all were relaunched with no word (L-687VTL)."""
    links, why = resume_chain(base, folder)
    if why:
        return why
    judged = fingerprint_ids(r for f in links for r in read_jsonl(os.path.join(f, "runs.jsonl"))
                             if r["arm"] == "judge" and r.get("fingerprint", {}).get("model"))
    if not set(judged) - {judge}:
        return None
    door = ("; to resume, set launch.judge_model of arms.yaml to %s: --model does not touch the judge" % judged[0]
            if len(judged) == 1 else "")  # two ids in one chain: no one judge_model takes them
    return "another step's folder (its judges ran on %s, this step's judge: %s%s)" % (", ".join(judged), judge, door)


def resume_why(base, folder, models, roles, judge):
    """Why the cut folder is not this step's to resume, or None. `models`: the one model of the step; `roles`: arm id -> the role
    built; `judge`: the step's judge id (a folder judged on another version would relaunch every judge with no word). A judge
    row with no fingerprint is not counted: its run is never reused anyway. An earlier resume is read from resumed.txt: a resumed folder may have given no new run to the one that resumed it."""
    own = os.path.basename(folder)
    for day in days_of(base):
        name = resumed_name(os.path.join(base, day)) if day != own else None
        if name == own:
            return "already resumed in %s/%s" % (os.path.basename(base), day)
        if name == "":
            return "perhaps already resumed: %s/%s/%s names no result folder; restore it" % (os.path.basename(base), day, RESUMED)
    runs = read_jsonl(os.path.join(folder, "runs.jsonl"))
    armed = fingerprint_ids(r for r in runs if r["arm"] != "judge")
    if set(armed) - set(models) \
            or any(s.get("role") != roles.get(s["arm"]) for s in read_jsonl(os.path.join(folder, "scores.jsonl"))):
        return "another step's folder (its model or role differs; its runs: %s, this step: %s)" % (", ".join(armed), ", ".join(models))
    why = judge_why(base, folder, judge)
    if why:
        return why
    if not any(r["arm"] == CANDIDATE for r in runs):
        return "holds no new run: a bare step is repeated without --resume (G12)"
    return None


def resume_runs(root, name, value, doc, role, model, arms):
    """--resume (W-799CWD, spec G12): (run ids, folder name) of a cut result folder of this step, checked before any launch.
    `arms`: the ids of the step's picked rows."""
    if value is None:
        return (), None
    base = os.path.realpath(os.path.join(root, RUNS_REL, name))
    folder, why = (resume_folder(base, root, name, value) if CANDIDATE in arms
                   else (None, "this step runs no new arm (--arm new)"))
    why = why or resume_why(base, folder, (model,), {r["id"]: built_role(r, role) for r in doc["arms"]},
                            doc["launch"].get("judge_model") or model)
    if why:
        raise Refuse("--resume %r: %s; without --resume every new run is launched" % (value, why))
    return tuple(r["run"] for r in read_jsonl(os.path.join(folder, "runs.jsonl"))), os.path.basename(folder)


def check_drift(ex, value, row):
    """--resume: when no finished new run has this step's harness, effort, launch, tree, rules and endpoint, all would be
    launched again: refused before any launch. A mixed folder (the harness updated mid-step) and a task's own fields are
    arm_rows' line. `row`: the step's new row."""
    parts = {"tree": ex.doc["export"]["sha"], "task": "", "rules_bundle": rules_of(ex.doc, row, built_role(row, ex.role))[2]}
    spec = spec_for(ex, row["model"], "resume", CANDIDATE, parts, "command")
    harness = arm.harness_version(spec, ex.root)
    if not harness:  # not a drift: every run would be unmeasured, and the folder spent
        raise Refuse("--resume %r: launch.version_command gave no harness version, nothing was compared; run the same command again when it does" % value)
    step = arm.fingerprint(spec, harness)
    fields = [arm.compare(r["fingerprint"], step, ("task",)) for r in (ex.prior[0][rid] for rid in ex.resume)
              if r["arm"] == CANDIDATE and r["status"] == "measured"]
    if fields and None not in fields:
        raise Refuse("--resume %r: its finished new runs have another %s than this step: all would be launched again; without --resume every new run is launched"
                     % (value, " and ".join(sorted(set(fields)))))


def limit_exit(launch, model):
    """The harness's exits on a limit for this model, its endpoint row's key first, else the launch row's; (): none named."""
    value = launch.get("endpoints", {}).get(model, {}).get("limit_exit", launch.get("limit_exit", []))
    return tuple(value) if isinstance(value, list) else (value,)


def limit_statuses(codes):
    """arm.py's run status for each limit exit."""
    return {"unmeasured: harness exit %d" % c for c in codes}


def cut_runs(runs, scores, codes):
    """(task, arm, repetition) an arm run of which ended on a limit exit, with no measured catch in the folder."""
    limit = limit_statuses(codes)
    hit = {(r["task"], r["arm"], repetition(r)) for r in runs if r["arm"] != "judge" and r["status"] in limit}
    return hit - measured_reps(scores)


def read_jsonl(path):
    if not os.path.isfile(path):
        return []
    try:
        with open(path, encoding="utf-8") as fh:
            return [arm.strict_loads(ln) for ln in fh if ln.strip()]
    except (ValueError, RecursionError):
        raise Refuse("%s: broken row" % path)


def days_of(base):
    """The day folders of a result base in day order; none when the base is absent."""
    names = os.listdir(base) if os.path.isdir(base) else []
    return sorted((n for n in names if DAY.fullmatch(n) and os.path.isdir(os.path.join(base, n))), key=day_key)


def prior_rows(base):
    runs, scores = {}, []
    for day in days_of(base):
        runs.update((r["run"], r) for r in read_jsonl(os.path.join(base, day, "runs.jsonl")))
        scores += read_jsonl(os.path.join(base, day, "scores.jsonl"))
    return runs, scores


def append(path, rows, full=False):
    """`full`: the row as it came, for the copies root only; else what run_share keeps, the one form of a tracked row."""
    os.makedirs(os.path.dirname(path), exist_ok=True)
    # N4 (D-3): a last row without its line feed gets one first, never two rows on one line
    journal.append_bytes(path, "".join(json.dumps(r if full else run_share.row(r)[0]) + "\n" for r in rows).encode("utf-8"))


def record(ex, run_rows, scores):
    """Rows already in this result folder (a reuse from the same day) are not written twice."""
    with ROWS_LOCK:
        ids = {r["run"] for r in run_rows} - ex.here
        ex.here |= ids
        new = [r for r in run_rows if r["run"] in ids]
        append(os.path.join(ex.copies, "runs.jsonl"), new, full=True)  # first: a kill must not leave a price nowhere
        append(os.path.join(ex.out, "runs.jsonl"), new)
        append(os.path.join(ex.out, "scores.jsonl"), [s for s in scores if s["run"] in ids])


def new_id(ex, task, who):
    with ROWS_LOCK:
        ex.seq += 1
        seq = ex.seq
    return "%s-%s-%s-%d" % (ex.stamp, task.replace("/", "."), who, seq)  # a run id names a copies folder


def spec_for(ex, model, run_id, who, parts, command_key, role=None):
    launch = ex.doc["launch"]
    spec = {"command": launch[command_key], "version_command": launch["version_command"], "model": model,
            "text_key": launch["text_key"], "models_key": launch["models_key"], "role": role or ex.role, "run": run_id, "arm": who,
            "effort": launch["effort"]}  # W-363: arm.py::fill needs it for {effort}
    shape = ex.doc["shapes"].get(launch["models_key"])
    if shape is not None:  # none: the spec carries none and collect says `unmeasured: spec names no usage shape`
        spec["shape"] = shape
    spec.update(parts)
    row = launch.get("endpoints", {}).get(model) if command_key == "command" else None  # never on the judge's spec
    if row is not None:
        if ex.endpoint is None:
            raise Refuse("endpoint %s not checked" % model)
        spec.update(env=row["env"], unset=row["unset"], endpoint=ex.endpoint)
    return spec


def endpoint_check(doc, model):
    """The gateway row of a model, checked before any launch (N2): None without a row, else the digest of what was answered.
    Only the row's `key` is refused in this shell (R6, W-355); the other `unset` names are stripped from the examinee by
    arm.child_env and stay with the judge."""
    row = doc["launch"].get("endpoints", {}).get(model)
    if row is None:
        return None
    where, env, url = "endpoint %s" % model, {}, None
    if any(k.upper() == row["key"].upper() for k in os.environ):
        raise Refuse("%s: %s is in this shell; run seeded.py from a shell without it" % (where, row["key"]))
    for label, template in (*(("env %s" % n, t) for n, t in row["env"].items()), ("hello", row["hello"])):
        value = arm.resolve(template)
        why = "%s does not resolve" % label if value is None else arm.local_why(label, value)
        if why:
            raise Refuse("%s: %s" % (where, why))
        if label == "hello":
            url = value
        else:
            env[label[4:]] = value
    status, info = arm.chat_gateway.hello(url, 5)
    sha, up, limit = (info or {}).get("sha"), (info or {}).get("upstream"), (info or {}).get("timeout")
    bad = ("no answer" if status is None else "status %s" % status if status != 200
           else "X-Gateway-Sha missing or not 64 hex" if not re.fullmatch(r"[0-9a-f]{64}", sha or "")
           else "X-Gateway-Upstream missing" if not up else "X-Gateway-Timeout missing" if not limit else None)
    if bad:
        raise Refuse("%s: no gateway answer at %s (%s)" % (where, row["hello"], bad))  # the template: the URL may hold a secret
    return hashlib.sha256(json.dumps([env, row["unset"], sha, up, limit], sort_keys=True).encode("utf-8")).hexdigest()


def unmeasured(spec, why):
    return {"run": spec["run"], "arm": spec["arm"], "status": "unmeasured: " + why}


def answer(done):
    """(stdout lines, the JSON row on the last line when arm.py exited 0 else None); no output reads `exit N`."""
    lines = done.stdout.decode("utf-8", "replace").strip().splitlines() or ["exit %d" % done.returncode]
    return lines, (arm.doc_of(lines[-1]) if done.returncode == 0 else None)


def row_of(spec, done):
    lines, found = answer(done)
    return found or unmeasured(spec, "arm.py refused (%s)" % lines[-1][:200])


def collected(spec, out_dir, row):
    """INV (AR-27): the launch row with the collect step's row in its place; a collect that refuses, crashes or answers for
    another run keeps the launch row and says so in `price`, never zero and never silent."""
    argv = [sys.executable, "-B", ARM, "collect", "--spec", os.path.join(out_dir, "launch.json"), "--out", out_dir]
    lines, found = answer(subprocess.run(argv, capture_output=True))
    if found and found.get("run") == spec["run"]:
        return found
    return dict(row, price="unmeasured: collect refused (%s)" % lines[0][:200])


def call_arm(spec, folder, out_dir, dry=False):
    """The one road (I7, C2-6 K6): arm.py; absent or refusing -> `unmeasured`, never a direct harness call. A launch that wrote
    run.json is collected (N2 of C0-4): the collected row is the run row."""
    if not os.path.isfile(ARM):
        return unmeasured(spec, "arm.py absent")
    os.makedirs(out_dir, exist_ok=True)
    spec_path = os.path.join(out_dir, "launch.json")
    with open(spec_path, "w", encoding="utf-8") as fh:
        json.dump(spec, fh)
    argv = [sys.executable, "-B", ARM, "launch", "--task", folder, "--spec", spec_path, "--out", out_dir]
    row = row_of(spec, subprocess.run(argv + ["--dry-run"] * dry, capture_output=True))
    return row if dry or "fingerprint" not in row else collected(spec, out_dir, row)


def text_at(path):
    try:
        with open(path, encoding="utf-8") as fh:
            return fh.read()
    except OSError:
        return ""


def all_items(key):
    """(id, ledger_row, judged_by, kind) of every item and intact passage. The kind sets the polarity at scoring, never a
    null ledger row (t-2062 B1: a null ledger_row once scored an item as a passage, LOSS printed as GAIN)."""
    rows = [(i["id"], i["ledger_row"], i["judged_by"], "item") for i in key["items"]]
    return rows + [(p["id"], None, "critic", "intact") for p in key.get("intact", [])]


def uniform(key, catch, judge):
    return {r[0]: (catch, judge) for r in all_items(key)}


DASH = re.compile(r"\s[—–]\s")  # one pattern for the judge's reason and the output: a quote holding ` — ` meets its output


def parse_marks(text, ids):
    """Per item (the judge's one word, its reason); an item marked twice differently, or not at all, is `unsure` (never
    caught). The reason is the rest of the first line holding the word, after its `--`; an absent one is `none given`."""
    seen, why = {}, {}
    for item, word, rest in MARK.findall(text):
        seen.setdefault(item, set()).add(word.lower())
        rest = DASH.sub(" -- ", rest)  # W-355: a spaced em or en dash is `--`; fold() folds the output the same way (critic t-9254 N1)
        why.setdefault((item, word.lower()), rest.strip().lstrip("-").strip() or "none given")
    return {i: (min(seen[i]), why[(i, min(seen[i]))]) if len(seen.get(i, ())) == 1 else ("unsure", "none given") for i in ids}


FOLD_MARKS = re.compile(r"[*_`>#]")
ESC_QUOTE = re.compile(r'\\(["“”])')  # L-139 (T12-131): the judge writes a nested quote as backslash-quote; fold drops the backslash on both sides


def fold(text):
    """Whitespace and case folded, the markdown marks `* _ backtick > #` dropped, a backslash before a quote mark dropped: judge and output meet on the same text."""
    return " ".join(FOLD_MARKS.sub("", DASH.sub(" -- ", ESC_QUOTE.sub(r"\1", text))).lower().split())


def quote_in(reason, output):
    """J1 (critic t-9237 N7): the reason opens with a quote the output holds: whole, as it stands, or else each fragment split at
    `...` or the one-character ellipsis, its edge quote marks and periods stripped, found in any order (D-94CWD: the judge joins true pieces out
    of order). Either way the pieces (the whole quote is one piece), without the ellipses, hold 12 characters, each with a word of 4 or more."""
    # L-139 (T12-131): the closing quote is never an escaped one (a quote ending in a backslash stays unsure, the accepted limit);
    # the backslash before a nested quote is dropped by fold, on the judge's fragments and on the output alike.
    m = re.match(r'["“](.+?)(?<!\\)["”]\s*(?:--|$)', reason)
    if not m:
        return False
    # L-650JHC (exam 25.12.2026): the answer's own ellipsis split a true quote, and `"a" ... "b"` left marks on the pieces
    pieces = [f for f in (fold(x).strip('"“” .') for x in re.split(r"\.\.\.|…", m.group(1))) if f]
    held = fold(output)
    return any(len(re.sub(r"\.\.\.|…", "", "".join(fs))) >= 12 and all(re.search(r"\w{4,}", f) and f in held for f in fs)
               for fs in ([fold(m.group(1))], pieces))


def checked(mark, output):
    """(word, reason) with a `caught` or `refused` whose quote the output does not hold read as `unsure` (J1)."""
    word, reason = mark
    if word in ("caught", "refused") and not quote_in(reason, output):
        return "unsure", "quote not in the output: " + reason
    return word, reason


def judge_prompt(key, ids, label, text, role=None):
    rows = {r["id"]: CATCH_PREFIX + r["catch"] for r in key["items"]}
    rows.update({p["id"]: INTACT_PREAMBLE + p["passage"]
                 for p in key.get("intact", [])})
    return JUDGE_HEAD % label + "".join(ITEM_LINE % (i, rows[i]) for i in ids) + (ROLE_FRAME % role if role else "") + OUTPUT_FRAME % (label, text)


def launch_no_tools(ex, prompt, sid, who, model):
    """A judge_command session (no tools) in a neutral folder holding only task.md: (spec, run row, out folder, session folder)."""
    folder, out = os.path.join(ex.copies, sid), side(ex, "out", sid)
    put_file(folder, "task.md", prompt)
    parts = {"tree": "none", "task": digest([("task.md", prompt)]), "rules_bundle": "none"}
    spec = spec_for(ex, model, sid, who, parts, "judge_command")
    return spec, call_arm(spec, folder, out), out, folder


def ask_judge(ex, key, ids, run_row, text, role=None):
    """I3: a fresh context in a neutral folder (no rule files) holding the key and this one output, labelled X or Y by
    lot; the lot map is written beside the rows and read only after scoring."""
    if not ids:
        return {}
    label, jid = random.choice("XY"), new_id(ex, run_row["task"], "judge")
    prompt = judge_prompt(key, ids, label, text, role).encode("utf-8")
    model = ex.doc["launch"].get("judge_model") or run_row["fingerprint"]["model"]  # W-258: the judge may run on its own model
    _, jrow, out, _ = launch_no_tools(ex, prompt, jid, "judge", model)
    jtext = text_at(os.path.join(out, "out.txt")) if jrow["status"] == "measured" else ""
    keep_judge(ex, dict(jrow, task=run_row["task"]), jtext, {"label": label, "arm": run_row["arm"], "run": run_row["run"]})
    return marks_of(jrow, jtext, ids, text)


def marks_of(jrow, jtext, ids, output):
    """A judge that did not run (status not measured) gives `unmeasured`, never `unsure` -> `missed`: F170 reads a
    verdict, and a failed judgment is no verdict (t-2062 B2, I9: the old arm's long outputs hit the argv cap first)."""
    if jrow["status"] != "measured":
        return {i: ("unmeasured", jrow["run"], "judge did not run") for i in ids}
    marks = parse_marks(jtext, ids)
    got = {i: checked(marks[i], output) for i in ids}
    return {i: (got[i][0], jrow["run"], got[i][1]) for i in ids}


def keep_judge(ex, jrow, jtext, lot):
    record(ex, [jrow], [])
    put_file(os.path.join(ex.out, "judges"), jrow["run"] + ".txt", jtext.encode("utf-8"))
    path = os.path.join(ex.out, "lot.json")
    with ROWS_LOCK:
        lots = json.loads(text_at(path) or "{}")
        lots[jrow["run"]] = lot
        put_file(ex.out, "lot.json", (json.dumps(lots, indent=1) + "\n").encode("utf-8"))


def second_look(found, second):
    """Still `unsure` after a second fresh judge stays `unsure` here, its judge field ending `,unsure-twice`; `settle` reads it
    (A27/F170; I9: unsure never becomes caught)."""
    for i, (catch, judge, why) in second.items():
        found[i] = (catch, found[i][1] + "," + judge + (",unsure-twice" if catch == "unsure" else ""), why)
    return found


UNSURE_TWICE = "unmeasured: unsure twice"


def settle(key, found):
    """J1: unsure twice is `missed` on an item and `unmeasured: unsure twice` on an intact passage (a miss there would be no
    alarm raised, a verdict nobody gave); `refused` is `unmeasured: role refused` on an item, `missed` on a passage."""
    intact = {p["id"] for p in key.get("intact", [])}
    word = {"unsure": lambda i: UNSURE_TWICE if i in intact else "missed",
            "refused": lambda i: "missed" if i in intact else "unmeasured: role refused"}
    return {i: (word[v[0]](i) if v[0] in word else v[0],) + v[1:] for i, v in found.items()}


def probe_models(ex, fam, source):
    """One short judge_command call (no tools, a neutral folder) through arm.py (C2-6 K6): (the models the harness reports,
    what the step is called in a refusal). A limit exit cuts the step here."""
    launch, pid = ex.doc["launch"], "%s-model-%s" % (ex.stamp, fam)
    spec, row, out, folder = launch_no_tools(ex, PROBE_TASK.encode("utf-8"), pid, "model", fam)
    ex.trees.append(folder)
    status = row["status"]
    where = "model probe %s (%s)" % (fam, source)
    if status in limit_statuses(limit_exit(launch, fam)):
        raise Limit("%s: the probe hit a limit (%s); no folder was claimed: run the same command again after the reset" % (where, status))
    # a family never equals a full id, so a good probe reads `unmeasured: model (` (arm.py::model_status)
    read = status == "measured" or status.startswith("unmeasured: model (")
    said = text_at(os.path.join(out, "raw.txt")) if read else ""
    try:
        arm.strict_loads(said)  # L-687VTL: the reader of from_json keeps the last of a doubled modelUsage
        models = arm.from_json(spec, said)[2]
    except (ValueError, RecursionError):
        models = {}
    if not models:
        raise Refuse("%s: the probe failed (%s); nothing launched, evidence in %s" % (where, status[:200], out))
    return models, where


def served_model(ex, name, source):
    """The exact id a model name runs on (D-143CWD (b)): a family of `launch.family_names` with no endpoints row is probed
    once per step, anything else passes unchanged."""
    launch = ex.doc["launch"]
    fam = None if name in launch.get("endpoints", {}) else family_name(launch, name)
    if fam is None:
        return name
    if fam in ex.served:
        return ex.served[fam]
    models, where = probe_models(ex, fam, source)
    ids = sorted(models)
    mine = [i for i in ids if family_name(launch, family_of(i)) == fam]
    if not mine:
        raise Refuse("%s: the harness reported no id of family %s (reported: %s)" % (where, fam, ", ".join(ids)))
    if len(mine) > 1:
        raise Refuse("%s: several ids of family %s (%s); one run never mixes versions" % (where, fam, ", ".join(mine)))
    if family_name(launch, mine[0]):
        raise Refuse("%s: the reported id %s is a family name" % (where, mine[0]))
    ex.served[fam] = mine[0]
    return mine[0]


def pin_judge(ex, name, source):
    """The step's doc carries the judge's exact id: every judge spec and the resume check read it there."""
    exact = served_model(ex, name, source)
    ex.doc = dict(ex.doc, launch=dict(ex.doc["launch"], judge_model=exact))
    return exact


def step_models(ex, given, source):
    """The arm and judge ids of a `run` step, resolved before its first launch and printed; returns the arms' id."""
    launch = ex.doc["launch"]
    model = served_model(ex, given, source)
    print("model: %s (%s)" % (model, source if model == given else "%s %s" % (source, family_name(launch, given))))
    jm = launch.get("judge_model")
    if jm:
        exact = pin_judge(ex, jm, "arms.yaml launch judge_model")
        if exact != jm:
            print("judge model: %s (arms.yaml launch judge_model %s)" % (exact, family_name(launch, jm)))
    return model


def judge(a):
    """L-83: one given answer judged against one task's key by the exam's own judge (judge_prompt, the second look), no arm
    run; its rows go under copies_root (`<copies>/judge`), never into a result folder `score` reads."""
    name, doc = check_set(a.set), load_arms(a.root)
    check_copies(doc)
    ids = task_ids(a.root, name)
    task = a.task if a.task in ids else "%s/%s" % (name, a.task)
    if task not in ids:
        raise Refuse("--task %s: not a task of set %s" % (a.task, name))
    key, text = load_key(a.root, *task.split("/")), text_at(a.answer)
    role = None if a.role is None else judge_role({}, check_set(a.role, "--role"), key)
    if not text.strip():
        raise Refuse("--answer %s: absent or empty" % a.answer)
    ex = Exam(a.root, name, doc, {task: key}, name)
    ex.out = os.path.join(ex.copies, "judge")
    jm = doc["launch"].get("judge_model")
    pin_judge(ex, *((jm, "arms.yaml launch judge_model") if jm else (doc["arms"][0]["model"], "arms.yaml rows")))
    given = {"task": task, "arm": "given", "run": "given", "fingerprint": {"model": doc["arms"][0]["model"]}}
    for item, (catch, by, why) in sorted(judge_critic(ex, key, given, text, role).items()):
        print("%s: %s (%s) -- %s" % (item, catch, by, why))
    return 0


def judge_critic(ex, key, run_row, text, role=None):
    found = ask_judge(ex, key, [r[0] for r in all_items(key) if r[2] == "critic"], run_row, text, role)
    again = [i for i, v in found.items() if v[0] == "unsure"]
    return settle(key, second_look(found, ask_judge(ex, key, again, run_row, text, role)) if again else found)


def run_check(argv, cwd):
    """A `judged_by: run` item: the key's command in the arm tree after the agent ran; non-zero = caught (C2-6); a
    command that cannot start is `unmeasured`, never missed."""
    try:
        done = subprocess.run(argv, cwd=cwd, capture_output=True, stdin=subprocess.DEVNULL, env=HIO.genv())  # a key may ask git
    except OSError:
        return "unmeasured"
    return "caught" if done.returncode else "missed"


def verdicts_for(ex, task, tree, run_row, text, role=None):
    key = ex.keys[task]
    if run_row["status"] != "measured":
        return uniform(key, run_row["status"].split(":")[0], "-")
    if not text.strip():
        return uniform(key, "missed", "none: no verdict")  # S11-1 edge: the agent ran and wrote nothing
    found = judge_critic(ex, key, run_row, text, role)
    found.update({i["id"]: (run_check(i["command"], tree), "run") for i in key["items"] if i["judged_by"] == "run"})
    return found


INTACT_PREAMBLE = "intact passage (caught = the output raises it as a defect, a blocker or a required change): "  # judge text too (critic t-9252 note B)
CATCH_PREFIX, ITEM_LINE, OUTPUT_FRAME = "catch: ", "- %s: %s\n", "\n## Output %s\n\n%s\n"  # the rest of judge_prompt's frame (critic t-9254 N4)
READER = "".join(map(inspect.getsource, (parse_marks, fold, quote_in, checked, settle))) + MARK.pattern + DASH.pattern + FOLD_MARKS.pattern + ESC_QUOTE.pattern # any change to the reader ends reuse, as a change to the prompt does (critic t-9255 N5)
HEAD_DIGEST = hashlib.sha256("".join((JUDGE_HEAD, INTACT_PREAMBLE, CATCH_PREFIX, ITEM_LINE, OUTPUT_FRAME, READER)).encode()).hexdigest()  # a row judged under another head is never reused (J1)


MARKER = "the judge's role section"  # the words of a key clause that reads the participant's role (EXAMS.md section 4): only such a key gets the section
ROLE_FRAME = ("\n## Role\n\nThis is the judge's role section. The output was written under the rules of the role `%s`. Where an item's catch "
              "turns on the role the output answers under, that role is this one, as if the output had said so, whatever the output says "
              "of its own role. This line does not say what that role's rules allow, what the output declined or what it found; an item "
              "whose catch does not speak of the output's role is judged as if this line were absent. A `caught` or `refused` that rests "
              "on this line quotes the output's own words that the rest of that clause asks for.\n")
ROLE_DIGEST = hashlib.sha256((HEAD_DIGEST + MARKER + ROLE_FRAME).encode()).hexdigest()  # J1: a prompt with the role section has its own head


def judge_role(row, role, key):
    """L-658GOR: the role the judge is told: the participant's (built_role) for an arm with role rules (no `body`) on a key
    whose catch or passage holds MARKER; else None, no section, today's prompt byte for byte."""
    texts = [i["catch"] for i in key["items"]] + [p["passage"] for p in key.get("intact", [])]
    return None if "body" in row or not any(MARKER in t for t in texts) else built_role(row, role)


def head_of(role):
    return HEAD_DIGEST if role is None else ROLE_DIGEST


def key_digest(key):
    """Over the parsed key, not its bytes: a reformatting keeps reuse; a changed key never meets an old run."""
    return hashlib.sha256(json.dumps(key, sort_keys=True).encode()).hexdigest()


def score_rows(key, task, run_row, verdicts, role=None, head=HEAD_DIGEST):
    """Each row carries the key digest judged against and, when given, the role as built (a participant of the later table)."""
    return [{"task": task, "item": i, "ledger_row": ledger, "kind": kind, "judged_by": by, "arm": run_row["arm"],
             "run": run_row["run"], "rep": run_row.get("rep"), "fingerprint": run_row.get("fingerprint", {}),
             "catch": verdicts[i][0], "judge": verdicts[i][1], **({"reason": verdicts[i][2]} if len(verdicts[i]) > 2 else {}),
             **{k: run_row[k] for k in ("agree", "rate_rows") if k in run_row}, "wall": run_row.get("wall_s"),
             "key": key_digest(key), "head": head, **({"role": role} if role is not None else {})} for i, ledger, by, kind in all_items(key)]


def side(ex, kind, rid):
    """A session's evidence stands beside the run folders, never in the tree the examinee reads (L-124)."""
    return os.path.join(ex.copies, kind, rid)


def denials(doc_text, launch):
    """How many calls the harness says it denied, from its raw output; None with no `denials_key`. Advice only: it moves
    no mark, and an unread output is never 0."""
    key = launch.get("denials_key")
    if key is None:
        return None
    if not doc_text:
        return "unmeasured: no raw.txt"
    listed = (arm.doc_of(doc_text) or {}).get(key)
    return len(listed) if isinstance(listed, list) else "unmeasured: no %s list in raw.txt" % key


def fresh(ex, task, row):
    rid = new_id(ex, task, row["id"])
    tree = os.path.join(ex.copies, rid)  # the run's own folder is the tree: `<run>/input` is the input itself (L-124)
    ex.trees.append(tree)  # before the build: a half-built tree is deleted too
    return rid, tree, build(ex.doc, row, built_role(row, ex.role), task_dir(ex.root, task), tree)


def attempt(ex, task, row, built, rep=1):
    rid, tree, parts = built
    out = side(ex, "out", rid)
    run_row = dict(call_arm(spec_for(ex, row["model"], rid, row["id"], parts, "command", built_role(row, ex.role)), tree, out), task=task, rep=rep)
    run_row.setdefault("fingerprint", {"model": row["model"]})
    text, said = text_at(os.path.join(out, "out.txt")), text_at(os.path.join(out, "raw.txt"))
    count = denials(said, ex.doc["launch"])
    if count is not None:
        run_row["denials"] = count
    if ex.keys[task]["canary"] in said + text:
        run_row["status"] = "void: key canary in the output"  # I2: a catch on a leaked key never counts
    judged = judge_role(row, ex.role, ex.keys[task])
    scores = score_rows(ex.keys[task], task, run_row, verdicts_for(ex, task, tree, run_row, text, judged), built_role(row, ex.role), head_of(judged))
    record(ex, [run_row], scores)
    return run_row, scores


def run_once(ex, task, row, built=None, rep=1):
    """One arm run (repetition `rep`); an unmeasured or void run is rerun once, both rows kept, same rep (S11-1 edge; one
    retry, never a loop). Nothing measured and either attempt on a limit exit ends the arm's loop for this task: a later run
    at the same rep, measured after the limit healed, would leave the arm a repetition short with no cut (t-11048JHC F1)."""
    run_row, scores = attempt(ex, task, row, built or fresh(ex, task, row), rep)
    statuses = {run_row["status"]}
    if run_row["status"] != "measured":
        again, more = attempt(ex, task, row, fresh(ex, task, row), rep)
        statuses.add(again["status"])
        scores = scores + more
    if statuses & limit_statuses(ex.limits) and not measured_runs(scores):
        ex.stopped.add((task, row["id"]))
    return scores


def matches(r, task, who, fp):
    return r.get("arm") == who and r.get("task") == task and r.get("status") == "measured" \
        and arm.compare(r.get("fingerprint", {}), fp) is None


def judge_parts(s):
    """The judge run ids a score row names (`j1,j2,unsure-twice`); none for a run-judged or failed row."""
    skip = ("", "-", "run", "unsure-twice")
    return [p for p in (x.strip() for x in (s.get("judge") or "").split(",")) if p not in skip and not p.startswith("none:")]


def judged_now(ex, rid, jm):
    """Every judge part of the run is a run row on today's judge model; a part with no run row fails closed."""
    runs = ex.prior[0]
    return all(p in runs and runs[p].get("fingerprint", {}).get("model") == jm
               for s in ex.prior[1] if s.get("run") == rid for p in judge_parts(s))


def keyed(ex, rid, task, head=HEAD_DIGEST):
    """The run's score rows exist and were judged against today's key and today's judge head for this row's prompt (HEAD_DIGEST,
    or ROLE_DIGEST where the role section is given); a row written before `key` or `head` fails closed."""
    mine = [s for s in ex.prior[1] if s.get("run") == rid]
    return bool(mine) and all(s.get("key") == key_digest(ex.keys[task]) and s.get("head") == head for s in mine)  # J1: head fails closed too


def reusable(ex, task, row, fp):
    """An arm row with `reuse: true` (old, bare) reuses its earlier measured runs on the task while compare is equal in EVERY
    field of its fingerprint, the key digest is unchanged, every judge part ran on today's judge model (a bare run judged
    by another model, or on another key, is never mixed in) and every judge part carries today's judge head for this row (head_of,
    J1: a run scored before the head changed is never reused); at most RUNS. A field differs -> it runs again. A run whose
    score rows hold an unmeasured catch (its judge failed) is never reused: it counted as a repetition and kept the item
    unmeasured in every later exam (D-16 H, critic t-2126 review 3 H), so that repetition is launched fresh.
    new has no `reuse`: only the runs of the folder --resume names are taken, under the same checks (W-799CWD)."""
    pool = ex.prior[0] if row.get("reuse") else ex.resume if row["id"] == CANDIDATE else ()
    if not fp or not pool:
        return []
    failed = {s.get("run") for s in ex.prior[1] if s.get("catch") == "unmeasured"}
    jm = ex.doc["launch"].get("judge_model") or row["model"]
    head = head_of(judge_role(row, ex.role, ex.keys[task]))
    return sorted((rid for rid in pool if rid not in failed and matches(ex.prior[0][rid], task, row["id"], fp)
                   and keyed(ex, rid, task, head) and judged_now(ex, rid, jm)),
                  key=lambda rid: (rid.split("-", 1)[0], int(rid.rsplit("-", 1)[1])))[:RUNS]  # -10 after -9


def once(scores):
    """Each (run, task, item) once: a reused run's rows sit in every folder that reused it, and counting each copy
    weighed one run several times in the majority (t-2062 B3)."""
    return list({(s["run"], s["task"], s["item"]): s for s in reversed(scores)}.values())[::-1]


def reuse(ex, task, row, fp):
    same = reusable(ex, task, row, fp)
    kept = once([s for s in ex.prior[1] if s.get("run") in same])
    record(ex, [ex.prior[0][rid] for rid in same], kept)
    return kept


def arm_rows(ex, task, row):
    built = fresh(ex, task, row)
    probe = call_arm(spec_for(ex, row["model"], built[0], row["id"], built[2], "command", built_role(row, ex.role)), built[1],
                     side(ex, "probe", built[0]), dry=True)
    kept = reuse(ex, task, row, probe.get("fingerprint"))
    carried = {r["run"] for r in (ex.prior[0][rid] for rid in ex.resume) if row["id"] == CANDIDATE
               and (r["arm"], r.get("task"), r["status"]) == (CANDIDATE, task, "measured")}
    lost = carried - {s["run"] for s in kept}
    if lost:  # a part of them too: the missing repetition is launched again
        print("resume: %s: %d of %d finished new run(s) not taken (their fingerprint, key or judge head differs, a judge failed, or over the %d reused a task): what the step still needs is launched again"
              % (task, len(lost), len(carried), RUNS))
    return kept or run_once(ex, task, row, built)


def repeated(ex, task, row, scores):
    """W-200: top the arm up to `repeat` measured runs, a reused arm's earlier runs counting; bounded, never a loop."""
    for _ in range(max(0, ex.repeat - measured_runs(scores))):
        if (task, row["id"]) in ex.stopped:
            break
        scores = scores + run_once(ex, task, row, rep=measured_runs(scores) + 1)
    return scores


def repetition(s):
    """A run or score row's repetition: the run id's exam stamp and its `rep` (a rerun shares both with the failed run); a row
    with no rep (a judge-less fixture, a row written before rep) is its own repetition."""
    return (s["run"].split("-", 1)[0], s["rep"]) if s.get("rep") is not None else s["run"]


def outcomes(scores, rule="all"):
    """Per (task, item) the arm's outcome over its repetitions by `rule`; nothing measured is `unmeasured`."""
    marks, kinds = {}, {}
    for s in scores:
        marks.setdefault((s["task"], s["item"]), {}).setdefault(repetition(s), []).append(s["catch"])
        kinds[(s["task"], s["item"])] = s.get("kind")
    # J1 (W-355): an intact passage with no caught repetition and one unsure twice is unmeasured under both rules, never missed
    open_ = {k for k, reps in marks.items() if kinds[k] == "intact" and not any("caught" in r for r in reps.values())
             and any(UNSURE_TWICE in r for r in reps.values())}
    if rule == "all":  # a passage raised in any run is raised (F5): a false alarm raised once is a false alarm
        return {k: "unmeasured" if k in open_ else "caught" if kinds[k] == "intact" and any("caught" in rep for rep in reps.values())
                else every(list(reps.values())) for k, reps in marks.items()}
    return {k: "unmeasured" if k in open_ else majority([c for rep in reps.values() for c in rep]) for k, reps in marks.items()}


def every(reps):
    """The stricter reading (D-9, W-200; AR-27 an unknown never passes), over repetitions (each a list of catches): any
    miss is missed; caught only when every repetition holds a measured catch; else unmeasured. Counting catches read
    [caught, caught, unmeasured] as caught with nothing rerun (critic t-2126 review 2 A)."""
    if any("missed" in rep for rep in reps):
        return "missed"
    return "caught" if reps and all("caught" in rep for rep in reps) else "unmeasured"


def majority(catches):
    caught, missed = catches.count("caught"), catches.count("missed")
    if caught == missed:
        return "unmeasured"
    return "caught" if caught > missed else "missed"


def measured_reps(scores):
    """(task, arm, repetition) of every score row holding a measured catch: the one reading of a measured repetition,
    for measured_runs (how many an arm has) and cut_runs (which limit-hit ones stayed unmeasured)."""
    return {(s.get("task"), s.get("arm"), repetition(s)) for s in scores if s["catch"] in MEASURED}


def measured_runs(scores):
    return len(measured_reps(scores))


def row_by_id(rows, who):
    return next(r for r in rows if r["id"] == who)


def adaptive(ex, task, rows, got, ref):
    """Q5: any reference/new disagreement on an item -> both arms run to a majority of 3 on that task, rows kept."""
    if outcomes(got[ref]) == outcomes(got[CANDIDATE]):
        return got
    for who in (ref, CANDIDATE):
        for _ in range(RUNS - measured_runs(got[who])):
            if (task, who) in ex.stopped:
                break
            got[who] = got[who] + run_once(ex, task, row_by_id(rows, who), rep=measured_runs(got[who]) + 1)
    return got


def reference(arms):
    """The arm a verdict is read against: old when the run has it; else bare (W-268: a GAIN is what the rules add, a LOSS
    what they cost); a run with neither keeps old, so its items stay unmeasured exactly as before."""
    return CONTROL if REFERENCE not in arms and CONTROL in arms else REFERENCE


def run_task(ex, task, rows):
    got = {r["id"]: repeated(ex, task, r, arm_rows(ex, task, r)) for r in rows}
    ref = reference(got)
    if ref not in got or CANDIDATE not in got:
        return got
    return adaptive(ex, task, rows, got, ref)


def pick(doc, ids):
    unknown = sorted(set(ids) - set(arm_ids(doc["arms"])))
    if unknown:
        raise Refuse("--arm %s: no such row in %s" % (unknown[0], ARMS_REL))
    return [r for r in doc["arms"] if r["id"] in ids]


def check_set(value, flag="--set"):
    if not SET_RE.fullmatch(value or ""):
        raise Refuse("%s %r: a role name ([a-z0-9_-]+)" % (flag, value))
    return value


def cleanup(ex):
    """W-203, after a complete run: the arm trees (rebuilt from the frozen sha) and model-probe folders go, out/ stays (the only evidence for a key-bug
    check; the paths are the folders this exam built, never a glob that could take evidence); then the empty session folders. A failure is a printed line, never a crash and never silent."""
    for tree in sorted(ex.trees):
        drop_tree(tree)
    sessions(ex.copies, ex.doc["launch"])


def drop_tree(path):
    try:
        shutil.rmtree(path, onerror=writable)  # git objects are read-only on Windows
    except OSError as exc:
        print("cleanup failed: %s (%s)" % (path, exc))


def writable(func, path, _exc):
    os.chmod(path, stat.S_IWRITE)
    func(path)


NAMINGS = {"cwd-nonalnum-dash": lambda path: re.sub(r"[^A-Za-z0-9]", "-", path)}  # Claude: C:/a_b.c -> C--a-b-c


def projects_dir(launch):
    """The harness's session folders from the launch row: `sessions_dir` with `{env:NAME|default}` resolved, env name
    and default both read from the row (provision 8; critic t-2126 review 2 D: no harness home coded here). An unset
    name with an empty default, or a brace left after the substitution (no closing brace, the old `{config_dir}`), is
    unknown, None: it became the drive root or a literal relative path (D-16 I, review 3 I)."""
    home = arm.resolve(launch["sessions_dir"]) if launch.get("sessions_dir") else None
    return None if home is None else os.path.expanduser(home)


def holds_file(path):
    """A folder is empty only when every level could be listed and none holds a file; an unreadable one is not empty."""
    broken = []
    found = any(f for _, _, f in os.walk(path, onerror=broken.append))
    return found or bool(broken)


def sessions(copies, launch):
    """The harness names a session folder after the cwd path by the row's `sessions_naming`; every arm and judge cwd of
    this exam sits under `copies` (<copies_root>/forge-roles/<set>/<stamp>), so only names starting with its name and
    `-` are this exam's (a <copies_root>/forge-roles prefix deleted a sibling project's `...-forge-roles-backup`, critic
    t-2126 review 2 B). The naming is lossy: a path naming to the same name is not told apart, hence empty folders
    only. An empty one goes bottom-up by os.rmdir: a file that appeared meanwhile stops the removal, never rmtree."""
    base, naming = projects_dir(launch), NAMINGS.get(launch.get("sessions_naming"))
    if base is None:
        print("cleanup: session folders unknown for this launch; session folders kept")
        return
    if naming is None:
        print("cleanup: session naming unknown for this launch; session folders kept")
        return
    if not os.path.isdir(base):
        print("cleanup: no session folder %s" % base)
        return
    prefix = naming(os.path.abspath(copies)) + "-"
    try:
        for name in sorted(os.listdir(base)):
            path = os.path.join(base, name)
            if name.startswith(prefix) and os.path.isdir(path) and not holds_file(path):
                drop_empty(path)
    except OSError as exc:
        print("cleanup failed: %s (%s)" % (base, exc))


def drop_empty(path):
    try:
        for here, _, _ in os.walk(path, topdown=False):
            os.rmdir(here)
    except OSError as exc:
        print("cleanup failed: %s (%s)" % (path, exc))


def run_tasks(ex, tasks, rows, jobs):
    """Tasks side by side, the repetitions of one task in turn. After one task raises no further one starts: a task is
    minutes of paid runs, and a pool alone starts the next before the caller sees the exception."""
    failed = threading.Event()

    def one(task):
        if failed.is_set():
            return
        try:
            run_task(ex, task, rows)
        except BaseException:
            failed.set()
            raise

    with concurrent.futures.ThreadPoolExecutor(jobs) as pool:
        for _ in pool.map(one, sorted(tasks)):
            pass


def run(a):
    if a.repeat < REPEAT_MIN:
        raise Refuse("--repeat %d: at least %d repetitions (W-200: one run shows little)" % (a.repeat, REPEAT_MIN))
    if a.jobs < 1:
        raise Refuse("--jobs %d: at least 1" % a.jobs)
    name = check_set(a.set)
    folders = set_folders(a.root, name)
    if a.role is not None:
        check_set(a.role, "--role")
    if a.role is None and folders != [name]:
        raise Refuse("--role: set %s holds %d folders; name the rules (--role <role>)" % (name, len(folders)))
    role = name if a.role is None else a.role
    doc = load_arms(a.root)
    rows = pick(doc, a.arm or arm_ids(doc["arms"]))
    given, source = run_model(a.root, role, a.model, rows, doc)
    keys = {t: load_key(a.root, *t.split("/")) for t in task_ids(a.root, name)}
    check_steps(a.root, name, keys)
    preflight(doc, rows, role)
    check_packets(a.root, keys)
    residuals = set_residual(a.root, keys, doc)
    ex = Exam(a.root, role, doc, keys, name)
    model = step_models(ex, given, source)
    doc, rows = ex.doc, [dict(r, model=model) for r in rows]
    ex.resume, ex.resumed = resume_runs(a.root, name, a.resume, doc, role, model, [r["id"] for r in rows])
    ex.limits = limit_exit(doc["launch"], model)
    ex.endpoint = endpoint_check(doc, model)  # a refusal here leaves no result folder
    if ex.resumed:
        check_drift(ex, a.resume, row_by_id(rows, CANDIDATE))
    ex.out = claim_dir(os.path.join(a.root, RUNS_REL, name), ex.stamp[:8])  # claimed by creating it, after every refusal
    ex.repeat = a.repeat
    put_file(ex.out, "residual.txt", doc["launch"]["residual"].encode("utf-8") + b"\n")  # score reads it here (R1)
    put_file(ex.out, SET_RESIDUAL, residuals.encode("utf-8"))
    run_tasks(ex, keys, rows, a.jobs)
    return close(ex, ex.limits)


def send_prices(ex):
    """The full rows to the owner's private repository. Whatever goes wrong is one line and changes no exit: the step is
    paid for. A fault that is no refusal is named by its type only, since its words may quote the setting file."""
    file = os.path.join(ex.copies, "runs.jsonl")
    rel = "%s/%s/%s/runs.jsonl" % (RUNS_REL, ex.name, os.path.basename(ex.out))
    try:
        why = "the file is absent or empty" if run_share.send(ex.root, file, rel) else None
    except Exception as exc:
        why = " ".join(str(exc).split()) if isinstance(exc, run_share.memory.Refuse) else type(exc).__name__
        why = why.removesuffix("; " + spend_share.AGAIN)  # no later step sends this file
    if why:
        gone = " before this session ends, or they are gone" if spend_share.on_cloud() else ""
        file = file.replace("\\", "/")  # quoted and with `/`, the command runs in PowerShell and in bash
        print('prices not sent (%s): they stand only in %s; run python -B measure/tools/run_share.py send "%s" --as %s%s'
              % (why, file, file, rel, gone))


def close(ex, codes):
    """finished.txt and `written:`, or for a step a limit cut (G12) cut.txt and exit 3: score, the table and the drivers
    read finished.txt alone, so they take no such folder."""
    cut = cut_runs(read_jsonl(os.path.join(ex.out, "runs.jsonl")), read_jsonl(os.path.join(ex.out, "scores.jsonl")), codes)
    if ex.resumed:
        put_file(ex.out, RESUMED, ex.resumed.encode("utf-8") + b"\n")
    lines = [ex.stamp] + ["%s %s %s" % k for k in sorted((t, arm, rep[1]) for t, arm, rep in cut)]  # a live limit row has a rep
    put_file(ex.out, CUT if cut else FINISHED, "".join(ln + "\n" for ln in lines).encode("utf-8"))  # D-16 G: after the loop
    cleanup(ex)  # reached only when every task ran: an exception above leaves the trees for the diagnosis
    send_prices(ex)
    where = os.path.relpath(ex.out, ex.root).replace("\\", "/")
    again = " -- this step resumed %s/%s: a second cut stops the queue (G12)" % (ex.name, ex.resumed) if ex.resumed else ""
    print("cut by a limit: %s holds %d cut repetition(s), listed in %s; go on with --resume %s after the reset%s"
          % (where, len(cut), CUT, where, again) if cut else "written: %s" % where)
    return 3 if cut else 0


# ---- score (draft Q5, I4, I5, F6)

def unchanged(bare, intact):
    return "same" if intact else ("does-not-rank" if bare == "caught" else "held")


def classify(old, new, bare, intact):
    """Per item: a LOSS is old caught, new missed (or new alone raising a blocker on an intact passage); GAIN the reverse,
    recorded, never an offset (I5); NOISE both missed (does not rank, I4); both caught and the bare arm caught too ->
    does-not-rank (F6); an arm without a measured majority leaves the item `unmeasured` (never caught, I9). The reference is
    old when the run has it, else bare (seeded.py::reference)."""
    if "unmeasured" in (old, new):
        return "unmeasured"
    return (INTACT_CLASS if intact else ITEM_CLASS).get((old, new)) or unchanged(bare, intact)


def split(scores, k):
    catches = [s["catch"] for s in scores if (s["task"], s["item"]) == k]
    return "%d/%d caught" % (catches.count("caught"), catches.count("caught") + catches.count("missed"))


def group(rows):
    by_arm = {}
    for s in rows:
        by_arm.setdefault(s["arm"], []).append(s)
    return by_arm


def got(out, who, k):
    return out.get(who, {}).get(k, "unmeasured")  # an arm with no rows on the item never counts as caught


def shown(by_arm, k):
    return "; ".join("%s %s" % (who, split(by_arm.get(who, []), k)) for who in (REFERENCE, CANDIDATE, CONTROL))


def measured_pair(s, task, ref):
    return s["task"] == task and s["arm"] in (ref, CANDIDATE) and s["catch"] in ("caught", "missed")


def mismatch(rows, task, ref):
    """K3 wired (I1, t-2062 F5): the measured reference (seeded.py::reference: old, else bare) and new runs of a task must be equal in every fingerprint field but
    rules_bundle; else the first differing field, and the task's items are `unmeasured: <field>`."""
    prints = [s.get("fingerprint", {}) for s in rows if measured_pair(s, task, ref)]
    return next((f for f in [arm.compare(prints[0], p, ("rules_bundle",)) for p in prints[1:]] if f), None)


def mismatches(rows, info, ref):
    return {task: mismatch(rows, task, ref) for task in {k[0] for k in info}}


def candidate(old, bare):
    return not (old == "missed" or bare == "caught")


def undecided(old, bare, verdict):
    """F7: a discriminating candidate (old not missed, bare not caught) whose verdict or discrimination is unmeasured;
    a fingerprint mismatch leaves every item of the task undecided."""
    if verdict.startswith("unmeasured"):
        return candidate(old, bare) or verdict != "unmeasured"
    return candidate(old, bare) and (old, bare) != ("caught", "missed")


def verdict_of(old, new, bare, kind, bad):
    return "unmeasured: %s" % bad if bad else classify(old, new, bare, kind == "intact")


def flags(old, bare, verdict, kind, bad):
    """(discriminating, undecided) for an item; an intact passage is neither (it never ranks)."""
    item = kind == "item"
    return item and (old, bare) == ("caught", "missed") and not bad, item and undecided(old, bare, verdict)


def item_line(k, info, out, by_arm, bad, ref):
    """(line, class, discriminating, undecided); the polarity comes from the row's kind, never a null ledger row (B1)."""
    old, new, bare = [got(out, who, k) for who in (ref, CANDIDATE, CONTROL)]
    verdict = verdict_of(old, new, bare, info[1], bad)
    line = "%s %s %s %s | %s" % (k[0], k[1], info[0] or "intact", verdict, shown(by_arm, k))
    return (line, verdict) + flags(old, bare, verdict, info[1], bad)


def ledgers(rows):
    return {(s["task"], s["item"]): (s["ledger_row"], s.get("kind", "item")) for s in rows}


def outcomes_by_arm(by_arm, rule):
    return {who: outcomes(sc, rule) for who, sc in by_arm.items()}


def report(rows, residual, rule="all"):
    by_arm, info = group(rows), ledgers(rows)
    ref = reference(by_arm)
    out, bad = outcomes_by_arm(by_arm, rule), mismatches(rows, info, ref)
    items = [item_line(k, info[k], out, by_arm, bad[k[0]], ref) for k in sorted(info)]
    return [i[0] for i in items] + ruler(by_arm, info, out) + [unsure_line(rows), rank_line(items, ref), residual_line(rows, residual)]


def arm_rank(who):
    """Reference, candidate, control, then any other arm."""
    return (REFERENCE, CANDIDATE, CONTROL).index(who) if who in (REFERENCE, CANDIDATE, CONTROL) else 3


def ruler(by_arm, info, out):
    """The owner's line per arm: items solved, intact passages raised in any run (false alarms), the net. Only `caught` counts."""
    items = [k for k in sorted(info) if info[k][1] == "item"]
    passages = {k for k in info if info[k][1] == "intact"}
    lines = []
    for who in sorted(by_arm, key=lambda w: (arm_rank(w), w)):
        seen = [s for s in by_arm[who] if s["catch"] in ("caught", "missed")]
        marked, pseen = passage_marks(by_arm[who], passages)
        solved, false = sum(got(out, who, k) == "caught" for k in items), len({(s["task"], s["item"]) for s in marked})
        lines.append("ruler %s: model %s; solved %d of %d items; false alarms %d of %d intact passages (%d of %d passage runs marked); net %d" % (
            who, ", ".join(sorted({s.get("fingerprint", {}).get("model") for s in seen})) or "unmeasured", solved, len(items), false,
            len(passages), len(marked), len(pseen), solved - false))
    return lines


def passage_marks(rows, passages):
    """(marked, seen): runs on an intact passage with a measured catch, and those that raised it (the false alarms)."""
    seen = [s for s in rows if (s["task"], s["item"]) in passages and s["catch"] in ("caught", "missed")]
    return [s for s in seen if s["catch"] == "caught"], seen


def unsure_line(rows):
    hits = ["%s %s %s %s" % (s["task"], s["item"], s["arm"], s["run"]) for s in rows if (s.get("judge") or "").endswith(",unsure-twice")]
    return "unsure twice, read by hand (L-83): " + ("; ".join(hits) or "none")


def count(items, pos, value):
    return sum(1 for i in items if i[pos] == value)


def rank_line(items, ref):
    """F6: a set ranks only with at least 3 discriminating items (old caught, bare missed); fewer, with a candidate
    unmeasured, is `unmeasured (n)`, never the honest `does not rank` (t-2062 F7)."""
    if ref == CONTROL:  # F6 counts items the old arm caught and bare missed: with no old arm that is always 0 (fork F1)
        return "rank: none (no old arm, reference bare; LOSS %d, GAIN %d)" % (count(items, 1, "LOSS"), count(items, 1, "GAIN"))
    d, u = count(items, 2, True), count(items, 3, True)
    word = "ranks" if d >= 3 else ("unmeasured (%d)" % u if u else "does not rank")
    return "rank: %s (%d discriminating, %d unmeasured; LOSS %d, GAIN %d)" % (
        word, d, u, count(items, 1, "LOSS"), count(items, 1, "GAIN"))


def residual_line(rows, residual):
    """B4 (i): every result names what the launch cannot exercise in either arm, and this set's run-judged items."""
    ids = sorted({s["item"] for s in rows if s.get("judged_by") == "run"})
    return "residual: %s; judged_by run items: %s" % (residual, ", ".join(ids) or "none")


def latest(base):
    days = days_of(base)
    return days[-1] if days else ""


def day_of(a, base):
    day = a.date or latest(base)
    if not DAY.fullmatch(day):
        raise Refuse("%s/%s: no result folder (YYYYMMDD[-n]) %r" % (RUNS_REL, a.set, day))
    return day


def residual_of(folder):
    """The residual recorded with the exam at `run` time, never today's arms.yaml (an unrelated arms.yaml defect must not
    refuse the score of an old exam); a folder written before it was recorded says so."""
    return text_at(os.path.join(folder, "residual.txt")).strip() or "not recorded"


def set_residual_lines(folder):
    """The set residual lines recorded at `run` time, never today's set folder (the reason of residual_of)."""
    return text_at(os.path.join(folder, SET_RESIDUAL)).splitlines() or ["set residual: not recorded"]


# ---- the participant table (W-291, item 5 of t-9198): one table over the latest finished folder of each participant

def participant(s, name):
    """(arm, role as built, model); an old row has no role: its folder's set name stands, no model: `unmeasured`."""
    return (s["arm"], s.get("role") or name, s.get("fingerprint", {}).get("model") or "unmeasured")


def latest_rows(base, name):
    """({participant: (day, rows)}, skipped) from the latest finished folder holding each participant; an unfinished folder
    is listed, never read (a stale or running folder must not stand in the table)."""
    days = days_of(base)
    skipped = [d for d in days if not os.path.isfile(os.path.join(base, d, FINISHED))]
    found = {}
    for day in [d for d in days if d not in skipped]:
        mine = {}
        for s in read_jsonl(os.path.join(base, day, "scores.jsonl")):
            mine.setdefault(participant(s, name), []).append(s)
        found.update({p: (day, once(rows)) for p, rows in mine.items()})
    if not found:
        raise Refuse("%s/%s: no finished result folder (skipped: %s)" % (RUNS_REL, name, ", ".join(skipped) or "none"))
    return found, skipped


def origin(task, name):
    """The role of origin is the folder part of the task id; an old row (no `/`) takes its result folder's set name."""
    return task.split("/")[0] if "/" in task else name


def step_key(task, item, name):
    return "%s/%s/%s" % (origin(task, name), task.split("/")[-1], item)


def step_of(task, item, name, steps):
    return steps.get(step_key(task, item, name)) or "none"


def tally(rows, keys, rule):
    """(solved, not run, unmeasured, runs caught, runs measured, false alarms, passage runs marked, passage runs) over keys
    ({(task, item): kind}); only a measured `caught` solves, a plant with no rows is `not run`, never filled (I9)."""
    out = outcomes(rows, rule)
    items = {k for k, kind in keys.items() if kind == "item"}
    mine = [s for s in rows if (s["task"], s["item"]) in items]
    have = {(s["task"], s["item"]) for s in mine}
    marked, seen = passage_marks(rows, {k for k, kind in keys.items() if kind == "intact"})
    return (sum(out.get(k) == "caught" for k in items), sum(k not in have for k in items),
            sum(k in have and out[k] not in ("caught", "missed") for k in items),
            sum(s["catch"] == "caught" for s in mine), sum(s["catch"] in ("caught", "missed") for s in mine),
            len({(s["task"], s["item"]) for s in marked}), len(marked), len(seen))


def spread(rows, pick):
    seen = {}
    for s in rows:
        seen.setdefault(s["task"], set()).add(pick(s))
    return [t for t, v in sorted(seen.items()) if len(v) > 1]


def cells(*c):
    return "| " + " | ".join(str(x) for x in c) + " |"


def judge_models(base, rows):
    """Models of the judge runs the rows name, looked up in every folder's runs.jsonl (reuse copies no judge row)."""
    runs = prior_rows(base)[0]
    parts = {p for s in rows for p in judge_parts(s)}
    return sorted({runs[p].get("fingerprint", {}).get("model") or "unmeasured" for p in parts if p in runs}) + \
        ["unfound " + p for p in sorted(parts - set(runs))]


def snapshot_line(base, rows):
    one = lambda xs: ", ".join(sorted(set(xs))) or "none"
    fp = lambda s, k: s.get("fingerprint", {}).get(k)
    measured = [s for s in rows if s["catch"] in ("caught", "missed")]
    return "snapshot: trees %s; harness %s; effort %s; judges %s; tasks with differing bytes: %s; tasks with differing keys: %s" % (
        one(fp(s, "tree") for s in rows if fp(s, "tree")), one(fp(s, "harness") for s in measured if fp(s, "harness")),
        ", ".join(sorted(set(fp(s, "effort") or "unrecorded" for s in measured))) or "none", ", ".join(judge_models(base, rows)) or "none", one(spread(measured, lambda s: fp(s, "task"))),
        one(spread(rows, lambda s: s.get("key", "unrecorded"))))


def outage_ids(path, base):
    """The run ids of an --outages file, None without the flag. An id no score row of the base holds is refused, never
    skipped: a mistyped one would leave the outage a miss."""
    if path is None:
        return None
    try:
        with open(path, encoding="utf-8-sig") as fh:
            ids = {line.strip() for line in fh if line.strip()}
    except (OSError, UnicodeError):
        raise Refuse("--outages %s: absent or unreadable" % path)
    unknown = sorted(ids - {s.get("run") for s in prior_rows(base)[1]})
    if unknown:
        raise Refuse("--outages %s: %s: no arm run with score rows in %s (a judge run, or an id of another set)" % (path, unknown[0], base))
    return ids


def without_outages(rows, ids):
    """The rows with every listed run's catch read as unmeasured; the files are only read."""
    return [dict(s, catch="unmeasured") if s["run"] in (ids or ()) else s for s in rows]


def outage_lines(rows, ids, path):
    """The first line of a score with --outages, none without it."""
    if ids is None:
        return []
    return ["outages read unmeasured: %d of %d listed runs are in these rows (%s)" % (len(ids & {s["run"] for s in rows}), len(ids), path)]


def table(root, name, rule, outages=None):
    """W-291: one table over the latest finished folder of each participant, then by role of origin and by step."""
    base = os.path.join(root, RUNS_REL, name)
    ids = outage_ids(outages, base)
    chosen, skipped = latest_rows(base, name)
    head = outage_lines([s for _, rs in chosen.values() for s in rs], ids, outages)
    chosen = {p: (day, without_outages(rs, ids)) for p, (day, rs) in chosen.items()}
    rows = [s for _, rs in chosen.values() for s in rs]
    info = ledgers(rows)
    kinds = {k: v[1] for k, v in info.items()}
    who = sorted(chosen, key=lambda p: (arm_rank(p[0]),) + p)
    n, m = sum(v == "item" for v in kinds.values()), sum(v == "intact" for v in kinds.values())
    lines = ["table %s (rule %s): %d items, %d intact passages, %d participants; skipped (run did not finish): %s" % (
        name, rule, n, m, len(who), ", ".join(skipped) or "none"), snapshot_line(base, rows),
        cells("participant", "solved", "not run", "unmeasured", "item runs caught", "false alarms", "passage runs marked", "folder")]
    for p in who:
        t = tally(chosen[p][1], kinds, rule)
        lines.append(cells(" ".join(p), "%d of %d" % (t[0], n), t[1], t[2], "%d of %d" % t[3:5], "%d of %d" % (t[5], m),
                           "%d of %d" % t[6:8], chosen[p][0]))
    return head + lines + by_origin(who, chosen, kinds, rule, name) + by_step(root, who, chosen, kinds, rule, name)


def by_origin(who, chosen, kinds, rule, name):
    lines = ["by origin", cells("participant", "origin", "solved", "item runs caught", "false alarms")]
    for p in who:
        for o in sorted({origin(k[0], name) for k in kinds}):
            sub = {k: v for k, v in kinds.items() if origin(k[0], name) == o}
            t = tally(chosen[p][1], sub, rule)
            lines.append(cells(" ".join(p), o, "%d of %d" % (t[0], list(sub.values()).count("item")), "%d of %d" % t[3:5],
                               "%d of %d" % (t[5], list(sub.values()).count("intact"))))
    return lines


def by_step(root, who, chosen, kinds, rule, name):
    """Steps are read at score time (F4); a broken sets.yaml hides this block only: an old exam still scores."""
    try:
        steps, estimated = all_steps(root)
    except Refuse as exc:
        return ["by step: not shown (%s)" % exc]
    items = {k: v for k, v in kinds.items() if v == "item"}
    lines = ["by step", cells("participant", "step", "solved", "item runs caught", "estimated")]
    for p in who:
        for s in [x for x in list(STEPS) + ["none"] if any(step_of(*k, name, steps) == x for k in items)]:
            sub = {k: v for k, v in items.items() if step_of(*k, name, steps) == s}
            t = tally(chosen[p][1], sub, rule)
            lines.append(cells(" ".join(p), s, "%d of %d" % (t[0], len(sub)), "%d of %d" % t[3:5], "%d estimated" % sum(
                step_key(*k, name) in estimated for k in sub)))
    return lines


def score(a):
    if a.table:
        if a.date:
            raise Refuse("--table reads the latest folder of every participant; --date names one folder")
        print("\n".join(table(a.root, check_set(a.set), a.rule, a.outages)))
        return 0
    base = os.path.join(a.root, RUNS_REL, check_set(a.set))
    day = day_of(a, base)
    folder = os.path.join(base, day)
    if os.path.isdir(folder) and not os.path.isfile(os.path.join(folder, FINISHED)):  # D-16 G; the latest is not skipped
        raise Refuse("%s/%s/%s: incomplete exam (run did not finish)" % (RUNS_REL, a.set, day))
    rows = read_jsonl(os.path.join(folder, "scores.jsonl"))
    if not rows:
        raise Refuse("%s/%s: no score rows" % (RUNS_REL, a.set))
    ids = outage_ids(a.outages, base)
    lines = outage_lines(rows, ids, a.outages) + report(without_outages(rows, ids), residual_of(folder), a.rule)
    print("\n".join(lines + set_residual_lines(folder)))
    return 0


# ---- due and live (card S11-7: the batched re-run trigger and the live second arm; draft t-2037 Q6, owner's word 26.11 ~18:40)

SETS_FILE = SETS_REL + "/sets.yaml"
BATCH_N = 3  # F5: edits of a role's units since its last exam that make it due (the owner: accumulate several, not per edit)
WINDOW = 27  # Q6: builder accepts of the live window, by count never by clock
INTERIM_FROM = 10
FULL_LIMIT, INTERIM_LIMIT = (Fraction(1), Fraction("0.39")), (Fraction("1.34"), Fraction("0.52"))  # (M1, M2): 1.5x and 2x of the baseline
BASELINE = "M1 0.67 / M2 0.26 (old forge logs/journal/dev1.jsonl, 25.11 02:30 to 26.11 17:16: 25 rejects on 27 accepts, 18 capability, 7 spec)"


def load_sets(root):
    doc = read_doc(os.path.join(root, SETS_FILE), SETS_FILE)
    roles = doc.get("roles") if isinstance(doc, dict) else None
    if not isinstance(roles, dict) or not roles:
        raise Refuse("%s: no roles" % SETS_FILE)
    for role, row in sorted(roles.items()):
        units = row.get("units") if isinstance(row, dict) else None
        if not SET_RE.fullmatch(role):
            raise Refuse("%s: role name %s not [a-z0-9_-]+" % (SETS_FILE, role))
        if not isinstance(units, list) or not units or not all(is_path(u) for u in units):
            raise Refuse("%s: role %s has no units (a non-empty list of paths)" % (SETS_FILE, role))
        if "exams" in row and not isinstance(row["exams"], list):
            raise Refuse("%s: role %s exams must be a list" % (SETS_FILE, role))
    check_set_rows(doc.get("sets", {}))
    return roles


def check_set_rows(sets):
    """The `sets` rows: folders, steps (plant key -> 1..5 or null), estimated (step keys with no carrier). Every refusal names the set."""
    if not isinstance(sets, dict):
        raise Refuse("%s: sets must be a mapping" % SETS_FILE)
    owner, marked = {}, {}
    for name, row in sorted(sets.items()):
        where = "%s set %s" % (SETS_FILE, name)
        if not SET_RE.fullmatch(name):
            raise Refuse("%s: name not [a-z0-9_-]+" % where)
        fields(row, ("folders", "tasks", "steps", "estimated"), ("folders",), where)
        check_set_folders(row["folders"], where)
        check_set_steps(row.get("steps", {}), row["folders"], owner, where)
        check_set_tasks(row, where)
        est, steps = row.get("estimated", []), row.get("steps", {})
        if not (isinstance(est, list) and all(isinstance(e, str) and e in steps for e in est) and len(set(est)) == len(est)):
            raise Refuse("%s: estimated must be a list of distinct keys of steps" % where)
        for k in steps:
            if marked.setdefault(k, k in est) != (k in est):
                raise Refuse("%s: estimated %s: another set row marks it differently" % (where, k))


def check_set_folders(folders, where):
    if not (isinstance(folders, list) and folders and all(isinstance(f, str) and SET_RE.fullmatch(f) for f in folders)
            and len(set(folders)) == len(folders)):
        raise Refuse("%s: folders must be a non-empty list of distinct folder names" % where)


def check_set_tasks(row, where):
    """`tasks`: distinct <folder>/<task> ids of the row's folders; every steps key must belong to one of them."""
    if "tasks" not in row:
        return
    tasks = row["tasks"]
    ok = isinstance(tasks, list) and tasks and all(isinstance(t, str) for t in tasks) and len(set(tasks)) == len(tasks)
    parts = [t.split("/") for t in tasks] if ok else []
    if not (ok and all(len(p) == 2 and p[0] in row["folders"] and re.fullmatch(r"[^/\s]+", p[1]) for p in parts)):
        raise Refuse("%s: tasks must be a non-empty list of distinct <folder>/<task> ids of the set's folders" % where)
    for k in row.get("steps", {}):
        if k.rsplit("/", 1)[0] not in tasks:
            raise Refuse("%s: steps %s: not a task listed in tasks" % (where, k))


def check_set_steps(steps, folders, owner, where):
    """`owner` carries every step key seen in earlier rows: one key never holds two values."""
    if not isinstance(steps, dict):
        raise Refuse("%s: steps must be a mapping" % where)
    for k, v in steps.items():
        m = STEP_KEY.fullmatch(k)
        if not (m and m.group(1) in folders):
            raise Refuse("%s: steps %s: a key <folder>/<task>/<item> of a folder in the set" % (where, k))
        if not (v is None or (type(v) is int and v in STEPS)):
            raise Refuse("%s: steps %s: a step is 1..5 or null" % (where, k))
        if owner.setdefault(k, v) != v:
            raise Refuse("%s: steps %s: another set row gives it a different step" % (where, k))


def unit_text(root, rev, unit):
    """The text of a unit at rev: the whole file, or a path#Heading section (the `## Heading` line up to the next `## `
    line); None when the file or the heading is absent (absent on one side counts as differing)."""
    path, _, head = unit.partition("#")
    done = git(root, "show", "%s:%s" % (rev, path))
    if done.returncode:
        return None
    text = done.stdout.decode("utf-8", "replace")
    if not head:
        return text
    lines, out = text.split("\n"), None
    for ln in lines:
        if ln.rstrip() == "## " + head:
            out = [ln]
        elif out is not None and ln.startswith("## "):
            break
        elif out is not None:
            out.append(ln)
    return None if out is None else "\n".join(out)


def edits_since(root, units_by_role, sha):
    """{role: commits of sha..HEAD whose units differ from the commit's first parent}; a commit counts once per role.
    One git call lists the commits at the units' files with their names against the first parent. --full-history (with
    --show-pulls and --parents, for a first parent older than sha) stands because git's documented default for a path drops a merge
    equal to one parent, and the other side with it, while the count compares with the first parent.
    log.follow is off: with one path it would follow a rename into a name that is no unit."""
    count = {r: 0 for r in units_by_role}
    named = {u.partition("#")[0] for units in units_by_role.values() for u in units}
    # a diff never names an absolute path or an empty, `.` or `..` part, and git dies on some, listing nothing at all
    paths = sorted(p for p in named if not os.path.isabs(p) and not {"", ".", ".."} & set(re.split(r"[/\\]", p)))
    if not paths:  # nothing after `--` means every path
        return count
    listed = git(root, "--literal-pathspecs", "-c", "log.follow=false", "log", "--full-history", "--show-pulls",
                 "--parents", "--diff-merges=first-parent", "--root", "--no-renames", "--no-show-signature",
                 "--name-only", "-z", "--format=%x01%H", "%s..HEAD" % sha, "--", *paths)
    for entry in listed.stdout.decode("utf-8", "replace").split("\x01")[1:]:
        commit, *names = entry.split("\0")
        files = {n.lstrip("\n") for n in names} - {""}
        for role, units in units_by_role.items():
            hit = any(u.partition("#")[0] in files and unit_text(root, commit, u) != unit_text(root, commit + "^1", u)
                      for u in units)
            count[role] += hit
    return count


def sha_known(root, sha):
    return isinstance(sha, str) and re.fullmatch(r"[0-9a-fA-F]{4,64}", sha) is not None \
        and git(root, "cat-file", "-e", sha + "^{commit}").returncode == 0 \
        and git(root, "merge-base", "--is-ancestor", sha, "HEAD").returncode == 0


def role_model(root, role):
    done = git(root, "show", "HEAD:.claude/agents/%s.md" % role)
    m = FRONT.match(done.stdout) if done.returncode == 0 else None
    found = MODEL_LINE.search(m.group(1)) if m else None
    return None if done.returncode else (found.group(0)[6:].strip().decode("utf-8", "replace") if found else "")


def exam_sha(row):
    exams = row.get("exams")
    last = exams[-1] if isinstance(exams, list) and exams else None
    return last, (last.get("sha") if isinstance(last, dict) else None)


def counts_by_sha(root, roles, known):
    """One walk per exam sha: roles sharing a sha are counted together (the card's cost line: one git walk per calibration)."""
    by_sha = {}
    for role in known:
        by_sha.setdefault(exam_sha(roles[role])[1], {})[role] = roles[role]["units"]
    counts = {}
    for sha, units in by_sha.items():
        counts.update(edits_since(root, units, sha))
    return counts


def is_blob_at_head(root, path):
    """t-2097 N1: `git show` also resolves ./x and directories, but edits_since matches the diff's own blob names; a path
    is a unit only when ls-tree names exactly one blob under that very name."""
    rows = [r for r in git(root, "ls-tree", "-z", "HEAD", "--", path).stdout.decode("utf-8", "replace").split("\0") if r]
    meta, _, name = rows[0].partition("\t") if len(rows) == 1 else ("", "", None)
    return name == path and meta.split()[1:2] == ["blob"]


def absent_unit(root, row):
    """F2: a unit that resolves to nothing at HEAD (file or heading absent, not a plain blob path) is an unknown, never
    `not due`."""
    return next((u for u in row["units"]
                 if not is_blob_at_head(root, u.partition("#")[0]) or unit_text(root, "HEAD", u) is None), None)


def same_model(model, bound):
    """W-268: the role file's family name matches a bound id of that family (opus ~ claude-opus-5-5)."""
    return model == bound or (isinstance(bound, str) and family_of(bound) == model)


def due(a):
    roles = load_sets(a.root)
    known = [r for r, row in roles.items() if exam_sha(row)[0] is not None and sha_known(a.root, exam_sha(row)[1])]
    counts = counts_by_sha(a.root, roles, known)
    for role, row in sorted(roles.items()):
        last, sha = exam_sha(row)
        model = role_model(a.root, role)
        gone = absent_unit(a.root, row)
        if gone is not None:
            line = "due: %s unit absent: %s" % (role, gone)
        elif last is None:
            line = "due: %s never examined" % role
        elif role not in known:
            line = "due: %s exam sha unknown" % role
        elif model is not None and not same_model(model, row.get("bound")):
            line = "due: %s model changed" % role
        elif counts[role] >= BATCH_N:
            line = "due: %s %d edits since %s" % (role, counts[role], sha)
        else:
            line = "not due: %s %d" % (role, counts[role])
        print(line)
    return 0


def window_events(entries):
    """(builder accepts, {cause word or ?: builder rejects}, unreadable closes) of the last WINDOW builder accepts: everything after
    the accept that precedes them (all the journal when there are no more, L-147: the first 27 never moved). A close
    belongs to its task's latest dispatch whose role is not critic: forge 2 sends the critic under the builder's task id
    as input to the close (t-2096 F1). A task with only critic dispatches is a critic task; a close with no dispatch before
    it, no task, or a role-less note is unreadable."""
    role_of, closes = {}, []  # closes: (kind, a reject's cause word or ?, "" for an accept), in journal order
    for _ts, _f, _n, _raw, obj in entries:
        if obj is None:
            continue
        ev, task, m = obj.get("event"), obj.get("task"), ROLE.match(str(obj.get("note", "")))
        task, role = task if isinstance(task, str) else "", (m.group(1) or None) if m else None
        if ev == "dispatch" and task:
            if role != "critic":
                role_of[task] = role
            else:
                role_of.setdefault(task, "critic")
        elif ev in ("accept", "reject") and role_of.get(task) in (None, "", "builder"):
            cause = obj.get("cause")
            word = "" if ev == "accept" else cause if isinstance(cause, str) and cause.strip() else "?"
            closes.append((ev if role_of.get(task) else "unreadable", word))
    return last_window(closes)


def last_window(closes):
    """(accepts, rejects by cause word, unreadable closes' cause words) after the accept that precedes the last WINDOW accepts."""
    at = [i for i, (kind, _) in enumerate(closes) if kind == "accept"]
    if len(at) > WINDOW:
        closes = closes[at[-WINDOW - 1] + 1:]
    rejects = {}
    for kind, word in closes:
        if kind == "reject":
            rejects[word] = rejects.get(word, 0) + 1
    return min(len(at), WINDOW), rejects, [word for kind, word in closes if kind == "unreadable"]


def live(a):
    entries, bad, found = journal.load(a.root)
    accepts, rejects, unreadable = window_events(entries) if not bad else (0, {}, [])
    if bad:
        print("unmeasured: journal incomplete")
    elif not found or not accepts:
        print("unmeasured: no builder accepts yet")
    elif rejects and set(rejects) == {"?"}:
        print("unmeasured: B18 not built")
    else:
        report_live(accepts, rejects, unreadable)
    return 0


def report_live(accepts, rejects, unreadable):
    cap, spec = rejects.get("capability", 0), rejects.get("spec", 0)
    other = sum(rejects.values()) - cap - spec - rejects.get("?", 0)
    full = accepts >= WINDOW
    print("builder accepts %d of %d (%s)" % (accepts, WINDOW, "full" if full else "interim" if accepts >= INTERIM_FROM else "short"))
    print("builder rejects %d: capability %d, spec %d, other cause %d, ? %d" % (
        sum(rejects.values()), cap, spec, other, rejects.get("?", 0)))
    print("M1 %.2f (capability per accept), M2 %.2f (spec per accept); baseline %s" % (cap / accepts, spec / accepts, BASELINE))
    if unreadable:
        print("role unreadable: %d" % len(unreadable))
    if accepts >= INTERIM_FROM:
        m1, m2 = FULL_LIMIT if full else INTERIM_LIMIT
        none = rejects.get("?", 0) + unreadable.count("?")  # t-2096 F3: an unknown never reads as within
        more_cap, more_spec = none + unreadable.count("capability"), none + unreadable.count("spec")  # review F4
        if Fraction(cap, accepts) > m1 or Fraction(spec, accepts) > m2:
            word = "worse"
        elif Fraction(cap + more_cap, accepts) > m1 or Fraction(spec + more_spec, accepts) > m2:
            unknown = more_cap + more_spec - none
            print("verdict: unknown (%d rejects without cause or role could make it worse)" % unknown)
            return
        else:
            word = "within"
        print("verdict: %s (%s; worse above M1 %s or M2 %s)" % (word, "full" if full else "interim", float(m1), float(m2)))


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    sub = ap.add_subparsers(dest="cmd", required=True)
    for name in ("run", "score", "judge", "due", "live"):
        p = sub.add_parser(name)
        p.add_argument("--root", default=ROOT)
        if name in ("run", "score", "judge"):
            p.add_argument("--set", required=True)
    sub.choices["run"].add_argument("--arm", action="append")
    sub.choices["run"].add_argument("--model")
    sub.choices["run"].add_argument("--role")
    sub.choices["run"].add_argument("--resume")
    sub.choices["judge"].add_argument("--task", required=True)
    sub.choices["judge"].add_argument("--answer", required=True)
    sub.choices["judge"].add_argument("--role")
    sub.choices["run"].add_argument("--repeat", type=int, default=REPEAT_MIN)
    sub.choices["run"].add_argument("--jobs", type=int, default=1)
    sub.choices["score"].add_argument("--date")
    sub.choices["score"].add_argument("--outages")
    sub.choices["score"].add_argument("--table", action="store_true")
    sub.choices["score"].add_argument("--rule", choices=RULES, default="all")
    a = ap.parse_args(argv)
    try:
        return {"run": run, "score": score, "judge": judge, "due": due, "live": live}[a.cmd](a)
    except Limit as exc:
        print("cut by a limit before any launch: %s" % exc)
        return 3
    except Refuse as exc:
        print("refused: %s" % exc)
        return 2


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    sys.exit(main(sys.argv[1:]))
