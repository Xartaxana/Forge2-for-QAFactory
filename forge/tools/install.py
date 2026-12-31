# card: L-705ZSB
"""An install or an update of a project: the plan of what happens to each file, and with --write the writing of it.

Run the incoming release's own copy: python -B RELEASE/forge/tools/install.py PROJECT [--part ID]... [--keep-mine] [--write PLAN]
and, for a project with no data file yet: --session S --chat-language L --product NAME [--origin URL].
Exit 0 the plan, or written and checked, or nothing to do; 1 a line or a file waits for you, a refusal, a write cut
half-way or a red closing check; 2 cannot judge. The plan writes nothing; the writer is called last, from main alone."""
import argparse
import collections
import difflib
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile

import install_joins
import journal
import models
import page_merge
import project
import ratchets
import release_manifest
import rule_cuts
import size_ratchet
import start_project
import ties
import words
import worklist

DIR = "forge/project/"
CHANGELOG, SHIPPED_CI = "forge/CHANGELOG.md", "forge/start/ci.yml"
BUDGETS = "forge/budgets.json"
WRITES = ("new", "replace", "delete", "join")
OLD_KIT = ("delegation.config.yaml", "tools/journal_validator.py")  # in every version of the old kit, v0.1.0 to v0.9.0
JOIN_DOOR = "door: put your lines into the release's file, commit, run again"

Row = collections.namedtuple("Row", "path act before after note")  # after: the bytes that stand after the run, or None
Release = collections.namedtuple("Release", "folder doc files")
Project = collections.namedtuple("Project", "root doc files tracked")  # doc: its manifest or None; files: {path: bytes or None}
Said = collections.namedtuple("Said", "problems notes clashes pages")  # what the judging of the files found, filled in place


class Cannot(Exception):
    """Nothing can be judged: exit 2."""


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def fold(raw):
    return raw.replace(b"\r\n", b"\n")


def same(a, b):
    return a is not None and b is not None and fold(a) == fold(b)


def holds(raw, digest):
    """The bytes are the delivered ones, converted line ends aside."""
    return digest in (sha(raw), sha(fold(raw)))


# ---- read

def read_file(root, rel):
    """The bytes of a file, or None where no file is (a folder in its place is the place check's)."""
    path = os.path.join(root, rel)
    if not os.path.isfile(path):
        return None
    try:
        with open(path, "rb") as fh:
            return fh.read()
    except OSError as exc:  # a failed read, unlike a failed open, does not name its file
        raise OSError(exc.errno, exc.strerror, path)


def release_of(folder):
    """The incoming release, each file under its digest; the first that is not ends the run."""
    again = "; door: take the release again"
    raw = read_file(folder, release_manifest.MANIFEST)
    if raw is None:
        raise Cannot("%s is absent in %s%s" % (release_manifest.MANIFEST, folder, again))
    try:
        doc = release_manifest.read(raw)
    except project.Broken as exc:
        raise Cannot("%s: %s%s" % (release_manifest.MANIFEST, exc, again))
    files = {}
    for row in doc["files"]:
        held = read_file(folder, row["path"])
        if held is None or sha(held) != row["sha256"]:
            why = "is absent" if held is None else "is not the released file"
            if held is not None and sha(fold(held)) == row["sha256"]:
                why += ", the line ends were converted"
            raise Cannot("release: %s %s%s" % (row["path"], why, again))
        files[row["path"]] = held
    if release_manifest.digest_of(doc["files"]) != doc["digest"]:
        raise Cannot("%s: digest is not the one of its rows%s" % (release_manifest.MANIFEST, again))
    return Release(folder, doc, files)


def target_fault(root, folder):
    """Why this folder is no project to plan for, or ""."""
    if not os.path.isdir(root):
        return "%s is no folder; door: make it, run git init in it" % root
    a, b = (os.path.normcase(os.path.realpath(p)) for p in (root, folder))
    if a == b or a.startswith(os.path.join(b, "")) or b.startswith(os.path.join(a, "")):
        return ("%s is the release folder, or in it, or holds it; door: run the copy of the incoming release, from a folder "
                "outside the project" % root)
    bare, why = journal.git_text(root, ["rev-parse", "--is-bare-repository"])
    if bare is None:
        if journal.NO_REPO in why:
            return "%s is not a git repository; door: git init there" % root
        raise Cannot("git cannot answer: %s; door: put git on PATH, run again" % why)
    if bare.strip() == "true":
        return "%s is a bare repository; door: name a checkout of it" % root
    top = journal.git_text(root, ["rev-parse", "--show-toplevel"])[0]
    if top is None:
        return "%s has no work tree; door: name the top of a checkout" % root
    if not os.path.samefile(top.strip(), root):
        return "%s is a folder inside the repository %s; door: name the top, or git init in the folder" % (root, top.strip())
    return ""


def project_of(root, release):
    raw, doc = read_file(root, release_manifest.MANIFEST), None
    if raw is not None:
        try:
            doc = release_manifest.read(raw)
        except project.Broken as exc:
            raise Cannot("%s: %s; door: %s" % (release_manifest.MANIFEST, exc, command(root, "restore", [release_manifest.MANIFEST])))
    paths = {row["path"] for row in release.doc["files"] + (doc or {}).get("files", [])}
    paths |= {start_project.WORKFLOW, start_project.BESIDE, models.REL, *models.PLACES}
    paths |= {release_manifest.kept_name(path) for path in paths} | {release_manifest.MANIFEST, project.REL}
    tracked = bool(git_names(root, ["ls-files", "-z"]))
    return Project(root, doc, {path: read_file(root, path) for path in sorted(paths)}, tracked)


def data_faults(proj):
    """(refusals, notes) of the data file; a broken one is Cannot. A missing key is for install_joins.data_file."""
    if not os.path.lexists(os.path.join(proj.root, project.REL)):
        return [], []
    data, found = project.load(proj.root)
    broken = [p.text for p in found if p.key is None]
    if not broken:
        doc = json.loads(proj.files[project.REL].decode("utf-8"))
        broken = [p.text for p in found if p.key in doc and p.key in project.KEYS]
    if broken:
        raise Cannot(" ".join(broken) + "; door: restore it from git or mend it, commit, run again")
    refused = []
    notes = ["the release knows no key %s of %s; it stays" % (p.key, project.REL) for p in found if p.key in doc]
    if data.get("forge_home"):
        refused.append("%s is the forge's home, a release is built there; door: name another project" % proj.root)
    return refused, notes


def version_faults(old, new):
    if old is None:
        return []
    have, come = (release_manifest.order(doc["version"]) for doc in (old, new))
    if come < have:
        return ["the project has %s, this release is the older %s; door: git restores the older state of a project"
                % (old["version"], new["version"])]
    if come == have and old["digest"] != new["digest"]:
        return ["the project has another release of the version %s, one version is one release; door: take the release again"
                % new["version"]]
    return []


def kept_faults(proj):
    """The delivered texts the manifest says the project keeps."""
    found = []
    for row in (proj.doc or {}).get("files", []):
        name = release_manifest.kept_name(row["path"])
        if row.get("by") and not (proj.files[name] is not None and holds(proj.files[name], row["sha256"])):
            found.append("the kept text %s is absent, cut or edited; door: %s, COMMIT the commit of the last update"
                         % (name, command(proj.root, "restore --source=COMMIT", [name])))
    return found


# ---- judge

def head_of(raw):
    """(down to the line of the project's own lines, the rest); with no such line the whole is the head."""
    lines = raw.split(b"\n")
    for at, line in enumerate(lines):
        if line.rstrip(b"\r") == ties.HEAD_LINE.encode():
            return b"\n".join(lines[:at + 1]) + b"\n", b"\n".join(lines[at + 1:])
    return raw, b""


def stayed(old, new, since):
    """The row of a file that did not take the release's bytes: the old delivered text, or the new one where it is the same:
    a file that joins `lines` then gets its kept text from this release. The part is the release's: a key of a part names a file of that part."""
    if old["sha256"] == new["sha256"]:
        return dict(new)
    return dict(old, part=new["part"], **{"from": old.get("from") or since})


def verdict(old, new, mine, theirs):
    """(act, after, row) of one file by its bytes alone. old, new: its rows; `edited` with another delivered text is judged
    by the caller, as `join` or `yours`."""
    if new is None:  # gone from the release
        if mine is None:
            return "none", None, None
        return ("delete", None, None) if holds(mine, old["sha256"]) else ("left", mine, None)
    if old is None:
        if mine is None:
            return "new", theirs, new
        if not same(mine, theirs):
            return "refused", mine, None
        return "recorded" if mine == theirs else "replace", theirs, new  # a CR LF its commits hold would stay in them
    if mine is None:
        return "absent", None, new
    if same(mine, theirs):
        return "same" if old["sha256"] == new["sha256"] else "recorded", mine, new
    if holds(mine, old["sha256"]):
        return "replace", theirs, new
    return "edited", mine, new


def join(path, mine, kept, theirs, keep_mine, said):
    """(act, after) of a page both changed: a hook file by key and hook, any other by lines."""
    by_key = path in page_merge.JSON_PAGES
    try:
        if by_key:
            got = page_merge.merge_json(mine, kept, theirs, keep_mine, path)
            note = "by key and hook: %s: %d wait" % (path, len(got.clashes))
        else:
            got = page_merge.merge(mine, kept, theirs, keep_mine, path)
            note = "by lines: %s: %d lines come, %d are yours, %d wait" % (path, *page_merge.counts(mine, kept, theirs, got.clashes))
    except page_merge.Cannot as exc:
        said.problems.append(str(exc))
        return "refused", mine
    said.clashes.extend((path, clash) for clash in got.clashes)
    said.notes.append(note)
    if not by_key:
        said.pages[path] = (mine, kept, theirs, got)
    if got.text is None:
        return "waits", mine
    if not by_key:
        check_join(path, mine, kept, theirs, got, said)
    else:
        said.notes.extend("does not come: %s: %s" % (path, line)
                          for clash in got.clashes for line in clash.theirs if line not in clash.mine)
        if got.text != mine:
            said.notes.append("written anew, line breaks and escapes may change: %s" % path)
    return ("same", mine) if same(got.text, mine) else ("join", got.text)


def check_join(path, mine, kept, theirs, got, said):
    """git's word is not taken: every page joined by lines is counted."""
    lost = page_merge.lost(mine, kept, theirs, got.text)
    held = collections.Counter(line for clash in got.clashes for line in clash.theirs)  # there is one with keep_mine alone
    for line, times in lost.missing:
        if times <= held[line]:
            said.notes.append("does not come: %s: %s" % (path, line))
        else:
            said.problems.append("cannot join %s: a line is lost: %s; %s" % (path, line, JOIN_DOOR))
    said.notes.extend("stands, though one side took it out: %s: %s" % (path, line) for line, _ in lost.stands)
    said.notes.extend("stands twice: %s: %s" % (path, line) for line, _ in lost.twice)


def meet(path, mine, theirs, new, said):
    """(act, after, row) of a file the project had before any manifest knew it (section 5)."""
    if path not in install_joins.KINDS:
        return "yours", mine, None
    try:
        after, notes = install_joins.KINDS[path](path, mine, theirs)
    except page_merge.Cannot as exc:
        said.problems.append(str(exc))
        return "refused", mine, None
    said.notes.extend(notes)
    return "new" if mine is None else "same" if after == mine else "join", after, new


def first_meeting(path, old, act, proj):
    """A file no manifest knew that section 5 judges: F12, and no .gitattributes beside tracked files."""
    return old is None and (act == "refused" or act == "new" and path == install_joins.ATTRIBUTES and proj.tracked)


def model_in(path, raw):
    """The model a place names; None for any other file, for no file and for one that cannot be read."""
    try:
        return models.stands(path, raw) if path in models.PLACES else None
    except project.Broken:
        return None


def carried(path, raw, held):
    """The release's text with the model that held names: a release's default is no change of the project's file."""
    want = model_in(path, held)
    try:
        return raw if raw is None or want is None else models.swapped(path, raw, want)
    except project.Broken:
        return raw


def replaced(path, act, mine, after):
    """(act, after) of a file to be replaced: with the project's model in it, it may be the file that stands."""
    if act != "replace":
        return act, after
    after = carried(path, after, mine)
    return "recorded" if after == mine else act, after


def sides(path, mine, kept, theirs):
    """(kept, theirs) for a join, both with the project's model; a release that drops the model line changes it, so that line waits."""
    if model_in(path, theirs) is None:
        return kept, theirs
    return carried(path, kept, mine), carried(path, carried(path, theirs, kept), mine)


def incoming(old, new, release, proj):
    """This run brings another text of the file than the one the project was given."""
    return (proj.doc or {}).get("version") != release.doc["version"] and (old or {}).get("sha256") != (new or {}).get("sha256")


def note_default(path, mine, kept, theirs, comes, said):
    """Said once, while another text of the release is coming in; the project's value passed no judge, so it may be a key."""
    was, now, stays = (model_in(path, raw) for raw in (mine if kept is None else kept, theirs, mine))
    if comes and stays and now and now not in (was, stays):
        said.notes.append("the release's default model in %s is %s, yours stays %s" % (path, now, models.shown(stays)))


def judge_file(path, old, new, release, proj, keep_mine, said):
    """(Row, the file's row in the new manifest or None)."""
    mine, theirs = proj.files[path], release.files.get(path)
    kept = proj.files.get(release_manifest.kept_name(path))
    whole, tail = mine, b""
    if mine is not None and new and new.get("until"):
        mine, tail = head_of(mine)
    act, after, row = verdict(old, new, mine, theirs)
    since = old and proj.doc["version"]
    note_default(path, mine, kept, theirs, incoming(old, new, release, proj), said)
    act, after = replaced(path, act, mine, after)
    if first_meeting(path, old, act, proj):
        mine, tail = whole, b""
        act, after, row = meet(path, whole, theirs, new, said)
    elif act == "edited" and old["sha256"] != new["sha256"] and old.get("by") and new.get("by") and kept is not None:
        act, after = join(path, mine, *sides(path, mine, kept, theirs), keep_mine, said)
    elif act == "edited":
        act, row = "yours" if old["sha256"] != new["sha256"] else "edited", stayed(old, new, since)
    elif act == "absent":
        row = stayed(old, new, since)
    if act in ("replace", "join") and b"\r\n" in mine:
        said.notes.append("line ends of %s were converted" % path)
    after = whole if act not in WRITES else None if after is None else after + tail
    note = (row or {}).get("from", "")
    return Row(path, act, whole, after, note), row


def change(path, before, after):
    """The row of a file the tool alone writes."""
    if after is None:
        return Row(path, "delete" if before is not None else "none", before, None, "")
    act = "new" if before is None else "same" if same(before, after) else "replace"
    return Row(path, act, before, after, "")


def kept_rows(path, old, row, release, proj):
    """The kept text beside a row with `by`: the release's where the row is the release's, else the one that stands."""
    name = release_manifest.kept_name(path)
    held, theirs = proj.files.get(name), release.files.get(path)
    if not (row or {}).get("by"):
        return [change(name, held, None)] if (old or {}).get("by") else []
    return [change(name, held, theirs if theirs is not None and sha(theirs) == row["sha256"] else held)]


def workflow_rows(release, proj, said):
    """The workflow the start wrote has no row: it follows the shipped text where it still is the delivered one."""
    old = next((r for r in (proj.doc or {}).get("files", []) if r["path"] == SHIPPED_CI), None)
    theirs = release.files.get(SHIPPED_CI)
    path = next((p for p in (start_project.BESIDE, start_project.WORKFLOW) if proj.files[p] is not None), None)
    if old is None or theirs is None or path is None or old["sha256"] == sha(theirs):
        return []
    mine = proj.files[path]
    if same(mine, theirs):
        return []
    if holds(mine, old["sha256"]):
        return [change(path, mine, theirs)]
    said.notes.append("the shipped workflow changed, %s is yours" % path)
    return [Row(path, "yours", mine, mine, "")]


def parts_here(release, old, asked=()):
    have = {part["id"] for part in (old or {}).get("parts", [])} | set(asked)
    return [part for part in release.doc["parts"] if part["id"] in have]


def refused_files(release, rows, proj, wanted):
    """The hand copy and the old kit: a project with no manifest whose forge files are not the release's."""
    if proj.doc is not None:
        return []
    found = []
    differ = [row.path for row in rows if row.act in ("yours", "join", "refused") and row.before is not None]
    differ += [row["path"] for row in release.doc["files"] if row["part"] not in wanted | {"page"}
               and proj.files[row["path"]] is not None and not same(proj.files[row["path"]], release.files[row["path"]])]
    if any(path.startswith("forge/") for path in differ):
        yours = [path for path in sorted(differ) if not path.startswith("forge/")]
        found.append("this copy of the forge has no manifest, so its edits cannot be told from its text: %s; door: delete these "
                     "alone in one commit, run again, then put your edits back%s" % (
                         ", ".join(path for path in sorted(differ) if path not in yours),
                         "; do not delete %s: take out the release's lines alone, where it has any" % ", ".join(yours) if yours else ""))
    kit = [path for path in OLD_KIT if os.path.lexists(os.path.join(proj.root, path))]
    if kit:
        found.append("the old kit is here: %s; door: take it out as forge/docs/move-from-old-kit.md of the release says, commit, "
                     "run again; a file of your own by that name, with no old kit here: take it out for this install alone, then put it back"
                     % ", ".join(kit))
    return found


def data_rows(release, proj, here, asked, rows, said):
    """The data file's row, and what is said of the parts: one that is not whole."""
    old = proj.doc or {}
    had = {part["id"] for part in old.get("parts", [])}
    parts = {row["path"]: row["part"] for row in release.doc["files"]}
    absent = {row.path for row in rows if row.act == "absent"}
    for part in here:
        lacking = sorted(path for path in absent if parts.get(path) == part["id"])
        if lacking:
            said.notes.append("part %s is not whole: %s" % (part["id"], ", ".join(lacking)))
    raw = proj.files[project.REL]
    if raw is None:
        return []
    set_keys = {key: value for part in here if part["id"] in asked for key, value in part["keys"].items()
                if value not in absent}
    left = had - {part["id"] for part in release.doc["parts"]}
    gone = {row["path"] for row in old.get("files", []) if row["part"] in left and row["path"] not in release.files}
    after, refused, notes = install_joins.data_file(raw, set_keys, gone, absent)
    said.problems.extend(refused)
    said.notes.extend(notes)
    return [change(project.REL, raw, after)]


def models_rows(proj, rows, said):
    """The row of forge/project/models.json: made once, of the models that stand after the run; the start makes a new project's."""
    raw = proj.files[models.REL]
    if raw is not None or proj.files[project.REL] is None:
        return [] if raw is None else [change(models.REL, raw, raw)]
    files = {**proj.files, **{row.path: row.after for row in rows}}
    said.notes.extend(models.nulls(files))
    return [change(models.REL, None, models.made(files))]


def key_faults(here, entries):
    """The keys of the parts that would name no row: the project's own file stands there."""
    held = {(row["part"], row["path"]) for row in entries}
    return ["part %s: its key %s names %s, which stays yours, so the manifest could not hold it; door: move your file aside, "
            "commit, run again" % (part["id"], key, value)
            for part in here for key, value in part["keys"].items() if (part["id"], value) not in held]


def rows_of(release, proj, keep_mine, asked=()):
    """(rows, said): one Row for each path, the kept texts, the data file and the manifest among them. Pure over the bytes
    read, but for git's merge in a temporary folder."""
    said = Said([], [], [], {})
    olds = {row["path"]: row for row in (proj.doc or {}).get("files", [])}
    here = parts_here(release, proj.doc, asked)
    wanted = {"core", *(part["id"] for part in here)}
    news = {row["path"]: row for row in release.doc["files"] if row["part"] in wanted}
    rows, entries = [], []
    for path in sorted(news.keys() | olds.keys()):
        old, new = olds.get(path), news.get(path)
        if new is None and path in release.files:  # moved to a part that is not here: nothing of it is said by the release
            row, entry = Row(path, "away", proj.files[path], proj.files[path], ""), None
        else:
            row, entry = judge_file(path, old, new, release, proj, keep_mine, said)
        rows += [row, *kept_rows(path, old, entry, release, proj)]
        entries += [entry] if entry else []
    said.problems.extend(refused_files(release, rows, proj, wanted) + key_faults(here, entries))
    rows += workflow_rows(release, proj, said) + data_rows(release, proj, here, asked, rows, said)
    rows += models_rows(proj, rows, said)
    head = {key: value for key, value in release.doc.items() if key != "files"}
    rendered = release_manifest.rendered(dict(head, parts=here), entries)
    rows.append(change(release_manifest.MANIFEST, proj.files[release_manifest.MANIFEST], rendered))
    return rows, said


def normal(raw):
    """{normal form of a line: the line} of a page, lines with no word left out."""
    lines = raw.decode("utf-8", "replace").split("\n")
    return {" ".join(rule_cuts.norm(line)).casefold(): line.strip() for line in lines if rule_cuts.norm(line)}


def lacking(theirs, mine):
    """normal() of the release's text without the lines the project's file holds already."""
    held = normal(mine or b"")
    return {key: line for key, line in normal(theirs).items() if key not in held}


def leaves(path, page, gone, stays):
    """The lines gone from a page that a file the project keeps would have had. page: its {normal form: line}."""
    return ["leaves %s; the release has it in %s, which stays yours: put it there by hand if you want it: %s"
            % (path, other, page[line]) for other, text in stays.items() for line in sorted(gone & text.keys())]


def whole_page_leaves(rows, befores, stays):
    """The same for a line page replaced whole, or gone: its kept text is among the rows."""
    found = []
    for row in rows:
        if (row.act in ("replace", "delete") and befores.get(release_manifest.kept_name(row.path)) is not None
                and row.path not in page_merge.JSON_PAGES):
            page = normal(row.before)
            found += leaves(row.path, page, page.keys() - normal(row.after or b"").keys(), stays)
    return found


def moved_notes(release, rows, said):
    """Lines that went to another file of the release, told by equal text."""
    acts = {row.path: row.act for row in rows}
    pages = {row["path"]: normal(release.files[row["path"]]) for row in release.doc["files"] if row.get("by")
             and row["path"] not in page_merge.JSON_PAGES}
    befores = {row.path: row.before for row in rows}  # of a page nobody joined: it is the delivered text
    stays = {path: lacking(release.files[path], befores[path]) for path, act in acts.items()
             if act in ("yours", "absent") and path in release.files}  # the workflow's row is not: the release has its template
    found = whole_page_leaves(rows, befores, stays)
    for path, (mine, kept, theirs, got) in said.pages.items():
        m, k, t = normal(mine), normal(kept), normal(theirs)
        gone = m.keys() - normal(got.text).keys() if got.text is not None else set()
        found += leaves(path, m, gone, stays)
        clashed = {key for name, clash in said.clashes if name == path for key in normal("\n".join(clash.base).encode())}
        for other, text in pages.items():
            if other == path:
                continue
            found += ["the release has the delivered text of %s in %s: %s; to keep one copy, move your line there first"
                      % (path, other, k[line]) for line in sorted(clashed - t.keys() & text.keys())]
            before = said.pages[other][1] if other in said.pages else befores.get(other)
            if before is not None:
                came = k.keys() - m.keys() - t.keys() & text.keys() - normal(before).keys()
                found += ["came to %s, you had deleted it in %s: %s" % (other, path, k[line]) for line in sorted(came)]
    return found


# ---- the start, the stores, the tables, the places

def start_of(args, root):
    """(refusals, what the start would make or None). With no data file the start's own judge runs."""
    given = (args.session, args.chat_language, args.product, args.origin)
    if os.path.lexists(os.path.join(root, project.REL)):
        if any(value is not None for value in given):
            return ["%s stands, the start is not run; door: leave --session, --chat-language, --product and --origin out"
                    % project.REL], None
        why = None if os.path.lexists(os.path.join(root, release_manifest.MANIFEST)) else start_project.root_problem(root)
        return [why + "; door: run it on the main checkout"] if why else [], None
    asked = argparse.Namespace(session=args.session, chat_language=args.chat_language or "", product=args.product or "",
                               origin=args.origin)
    session, problems, found = start_project.judge(asked, root)
    refused = [p if "; door: " in p else p + "; door: give the call what the line names, run again" for p in problems]
    return refused, [list(found["targets"]), session, args.chat_language, args.product, args.origin]


def stores_faults(proj, after):
    """The stores of the project as the incoming tools read them; the forge's words as they will stand."""
    found = []
    for rel, schema, parse in ((worklist.LIST, worklist.SCHEMA, worklist.parse_store),
                               (words.REG, words.SCHEMA, lambda raw, name: words.parse_bytes(raw, name, False)),
                               (words.FORGE_REG, words.SCHEMA, lambda raw, name: words.parse_bytes(raw, name, False))):
        raw = after[rel] if rel in after else read_file(proj.root, rel)
        why = parse(raw, rel)[1] if raw is not None else None
        if why:
            named = re.search(rb'"schema"\s*:\s*"([^"]*)"', raw)
            found.append("%s (the file names %s, the tool expects %s); door: bring it to that form or restore it, commit, run "
                         "again" % (why, named[1].decode("utf-8", "replace") if named else "none", schema))
    return found


def table_faults(proj, after):
    """(refusals, the joined budgets or None): each general table as it will stand, joined with the project's half by the
    incoming reader."""
    found, budgets = [], None
    with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as folder:
        os.makedirs(os.path.join(folder, DIR))
        for table in project.TABLES:
            twin = DIR + table.rsplit("/", 1)[-1]
            own = read_file(proj.root, twin)
            general = after[table] if table in after else read_file(proj.root, table)
            if general is None or own is None and table != BUDGETS:
                continue
            for rel, raw in ((table, general), (twin, own)):
                if raw is None:
                    continue
                with open(os.path.join(folder, rel), "wb") as fh:
                    fh.write(raw)
            try:
                joined = project.rows(folder, table)
                if table == BUDGETS:
                    size_ratchet.check_rows(joined)
                    budgets = joined
            except (project.Broken, ratchets.Refuse) as exc:
                where = twin if isinstance(exc, project.Broken) else "%s or %s" % (table, twin)
                found.append("%s; door: change %s there, commit, run again" % (exc, where))
    return found, budgets


def ceiling_notes(root, budgets, rows, start):
    """The byte rows over their ceiling on the texts that will stand; the number is the owner's, so it is not written."""
    sizes = {rel: len(text.encode("utf-8")) for rel, text in start_project.TEXTS.items()} if start else {}
    sizes.update({row.path: len(row.after or b"") for row in rows})
    found = []
    for key, row in (budgets or {}).get("rows", {}).items():
        if not isinstance(row, dict) or row.get("unit") != "bytes" or type(row.get("ceiling")) is not int:
            continue
        paths = row.get("paths") or []
        names = set(ratchets.files_of(root, paths))
        names |= {path for path in sizes if any(size_ratchet.glob(path, name) for name in paths)}
        value = sum(sizes[path] if path in sizes else os.path.getsize(os.path.join(root, path)) for path in names)
        if value > row["ceiling"]:
            found.append("%s: %d of %d: put a ceiling into forge/project/budgets.json before the first push"
                         % (key, value, row["ceiling"]))
    return found


def git_names(root, args, ok=(0,)):
    out, why = journal.git_text(root, args, ok=ok)
    if out is None:
        raise Cannot("git cannot answer: %s; door: mend the repository, run again" % why)
    return [name for name in out.split("\0") if name]


def case_faults(root, paths, tracked):
    """A name that differs from a path of the run in case only, on disk or in the index, on every system."""
    folders, held, found = start_project.folders_of(paths), collections.defaultdict(set), []
    for step in start_project.folders_of(tracked) | set(tracked):
        held[step.rpartition("/")[0]].add(step.rpartition("/")[2])
    for folder in folders | {""}:
        there = os.path.join(root, folder)
        held[folder].update(os.listdir(there) if os.path.isdir(there) else ())
    for step in sorted(folders | paths):
        folder, slash, name = step.rpartition("/")
        found += ["%s and %s are one name but for case; door: rename yours, commit, run again" % (folder + slash + other, step)
                  for other in sorted(held[folder] - {name}) if other.casefold() == name.casefold()]
    return found


def dirty_faults(root, paths):
    """git can undo every write: each path is committed as it stands, or is nowhere. A path git was told not to look at
    (assume-unchanged, skip-worktree), or holds and this system does not find (a path too long), is not known to be so."""
    status = git_names(root, ["--no-optional-locks", "status", "--porcelain", "-z", "--no-renames", "--untracked-files=no"])
    changed = {line[3:] for line in status}
    modes = dict(line.split("\t", 1)[::-1] for line in git_names(root, ["ls-files", "-v", "-s", "-z"]))  # {path: tag, mode, blob, stage}
    tracked, hidden = set(modes), {path for path, said in modes.items() if said[0] != "H"}
    born = journal.git_text(root, ["rev-parse", "-q", "--verify", "HEAD"])[0] is not None
    delivered = os.path.join(root, release_manifest.DELIVERED)
    paths = set(paths) | {p for p in changed if p.startswith(release_manifest.DELIVERED)}
    paths |= {release_manifest.DELIVERED + name for name in (os.listdir(delivered) if os.path.isdir(delivered) else ())}
    dirty = []
    for path in sorted(paths):
        full = os.path.join(root, path)
        there = os.path.isfile(full) or os.path.islink(full)
        if path in changed or there != (path in tracked) or not born and there or path in hidden:
            dirty.append(path)
        if os.path.lexists(full + ".forge-new"):
            dirty.append(path + ".forge-new")
    return ([dirty_line(root, dirty, hidden, born)] if dirty else []), modes


def quoted(name):
    """A name as a shell takes it. In double quotes it would read a $, and the command would land in another folder; cmd knows
    no single quotes: there git finds no such folder and stops. With an apostrophe too the plain head stands bare: PowerShell
    joins the quoted pieces to it, and makes several arguments of pieces that open one."""
    if not re.search(r'[$`"!%]', name):
        return '"%s"' % name
    bare = re.match(r"[\w./:-]*", name, re.A).end() if "'" in name else 0
    return name[:bare] + "'%s'" % name[bare:].replace("'", "'\"'\"'")


def command(root, act, paths=()):
    """One git command on the named paths, to run as printed from any folder."""
    return "git -C %s --literal-pathspecs %s%s" % (
        quoted(root.replace(os.sep, "/")), act, " -- " + " ".join(map(quoted, paths)) if paths else "")


def undo(root, held, new):
    """The commands that put back what this run alone wrote. held: HEAD has these paths; new: it does not."""
    return ([command(root, "restore --source=HEAD --staged --worktree", held)] if held else []) + (
        [command(root, "rm -q -f --cached --ignore-unmatch", new), command(root, "clean -f -q -x", new)] if new else [])


def dirty_line(root, dirty, hidden, born):
    """The one refusal of every unclean path. Whose they are is not known, a cut run's or the person's, so its command loses
    nothing: the stash keeps every byte, untracked and ignored files too. It does not see the hidden ones."""
    if not born:
        return ("the repository has no commit and these stand: %s; door: make the first commit of your files"
                % ", ".join(dirty))
    seen = [path for path in dirty if path not in hidden]
    return ("changed, staged, hidden from git, untracked or ignored: %s; door: commit what is yours (hidden: git update-index "
            "--no-assume-unchanged, then --no-skip-worktree; too long: a shorter path)%s" % (", ".join(dirty), (
                ", or put all of it aside, as after a run that was cut: %s ; to bring it back, the staged too: %s"
                % (command(root, "stash push --all", seen), command(root, "stash pop --index"))) if seen else ""))


def place_faults(proj, release, rows, started=()):
    """(refusals, notes) of the places the run touches, all of them, not only those to write: a cut run left files.
    started: the files the start will make."""
    paths = {project.REL, *started} | {row.path for row in rows if row.act != "yours" or not row.path.startswith(".github/")}
    dirty, modes = dirty_faults(proj.root, paths)
    found = start_project.link_faults(proj.root, paths, start_project.FOLDERS if started else ()) + case_faults(proj.root, paths, modes) + dirty
    writes = sorted([*started, *(row.path for row in rows if row.act in ("new", "replace", "join"))])
    ignored = journal.git_text(proj.root, ["-c", "core.quotePath=false", "check-ignore", "--no-index", "--", *writes],
                               ok=(0, 1))[0] if writes else ""
    notes = ["git ignores it, not in your commits, change that line or git add -f: %s" % path
             for path in (ignored or "").splitlines()]
    bits = {row["path"] for row in release.doc["files"] if row.get("exec")}
    notes += ["the right to run is not set: %s" % path for path in sorted(bits & modes.keys()) if modes[path].startswith("H 100644")]
    return found, notes


def journal_notes(root):
    """No file of the journal stands yet, so no path of the run shows it: git is asked about one that a session would write. Its
    answer is FILE:LINE:PATTERN; a pattern with a ! hides nothing."""
    said = journal.git_text(root, ["check-ignore", "-v", "--no-index", "--", "logs/journal/session.jsonl"], ok=(0, 1))[0]
    found = re.match(r"(.+?:\d+):(?!!)([^\t]+)", said or "")
    return ["git ignores logs/journal, the forge's journal, so it is not in your commits: %s: %s ; take that line out, or put three "
            "lines at the end of the .gitignore in the top folder: !/logs/ and !/logs/journal/ and !/logs/journal/*.jsonl" % found.groups()] if found else []


# ---- print

def sections(log, old):
    """The changelog's sections above the installed version, and whether it has a heading of it."""
    found = []
    for block in re.split(r"(?m)^(?=## )", log.decode("utf-8", "replace").replace("\r\n", "\n")):
        if not block.startswith("## "):
            continue
        head = block.split("\n", 1)[0][3:].strip()
        if release_manifest.VERSION_FORM.fullmatch(head) and release_manifest.order(head) <= release_manifest.order(old):
            return found, head == old
        found.append(block.rstrip())
    return found, False


def head_lines(release, proj):
    new = release.doc["version"]
    if proj.doc is None:
        return ["forge %s into %s, an install" % (new, proj.root)]
    old = proj.doc["version"]
    lines = ["forge %s -> %s in %s" % (old, new, proj.root)]
    if old != new and CHANGELOG in release.files:
        found, has = sections(release.files[CHANGELOG], old)
        lines += found + ([] if has else ["the changelog has no heading of %s: the sections down to the first not newer" % old])
    return lines


def difference(release, proj, row):
    """At most 40 lines of what the release holds against the project's file, and the command for all of it."""
    source = SHIPPED_CI if row.path.startswith(".github/") else row.path
    theirs = release.files[source]
    try:
        a, b = (fold(raw).decode("utf-8").split("\n") for raw in (row.before, theirs))
        shown = list(difflib.unified_diff(a, b, "yours", "the release's", lineterm="", n=1))[:40]
    except UnicodeDecodeError:
        shown = ["not a text"]
    return ["    " + line for line in shown] + ["  all of it: git diff --no-index -- %s %s" % (
        quoted(os.path.join(proj.root, row.path)), quoted(os.path.join(release.folder, source)))]


def file_lines(release, proj, rows):
    """The files by what happens to each."""
    by = collections.defaultdict(list)
    for row in rows:
        if not row.path.startswith(release_manifest.DELIVERED) and row.path != release_manifest.MANIFEST:
            by[row.act].append(row.path)
    lines = []
    if by["replace"] or by["new"] or by["delete"]:
        lines.append("comes: %d files changed, %d new, %d gone" % (len(by["replace"]), len(by["new"]), len(by["delete"])))
    for act, label in (("replace", "changed"), ("new", "new"), ("delete", "gone"), ("join", "joined"),
                       ("recorded", "recorded, the release's text stands"), ("edited", "yours"),
                       ("absent", "deleted by you, not brought back"), ("left", "yours now"),
                       ("away", "yours now, the release has it in a part that is not here")):
        if by[act]:
            lines.append("  %s: %s" % (label, ", ".join(by[act])))
    for path in by["left"]:
        twins = [p for p in by["new"] if p.rsplit("/", 1)[-1] == path.rsplit("/", 1)[-1]]
        lines += ["  %s is yours, and %s comes" % (path, twin) for twin in twins]
    for row in rows:
        if row.act == "yours":
            since = " (yours since %s)" % row.note if row.note else ""
            lines += ["yours, the new version is not in: %s%s" % (row.path, since), *difference(release, proj, row)]
    return lines


def clash_lines(clashes):
    lines = []
    for path, clash in clashes:
        lines.append("waits: %s, line %d" % (path, clash.line) if clash.line else "waits: %s" % path)
        for name, side in (("yours", clash.mine), ("delivered", clash.base), ("the release's", clash.theirs)):
            lines += ["  %s: %s" % (name, line) for line in side] or ["  %s: (deleted)" % name]
    return lines


def json_lines(rows):
    """Of each hook file: every hook the host will run, by its command as before, whole where it is added or gone (a new timeout
    is both); each key, right and ban that comes or goes."""
    lines = []
    for row in rows:
        if row.path not in page_merge.JSON_PAGES:
            continue
        try:
            (old, was), (new, now) = (page_merge.hooks(raw) for raw in (row.before, row.after))
        except page_merge.Cannot:
            lines.append("hooks of %s are not read: it is no hook file" % row.path)
            continue
        before, after = (collections.Counter((place, hook) for hook, at in side.items() for place in at.elements())
                         for side in (was, now))
        for place, hook in sorted(before | after):
            more = after[place, hook] - before[place, hook]
            state = "added" if more > 0 else "gone" if more < 0 else "as before"
            lines.append("hooks the host will run: %s: %s, %s, %s" % (
                row.path, page_merge.place_name(place), hook if more else json.loads(hook).get("command", hook), state))
        held, come = page_merge.stated(old), page_merge.stated(new)
        lines += ["goes: %s: %s" % (row.path, line) for line in held if line not in come]
        lines += ["comes: %s: %s" % (row.path, line) for line in come if line not in held]
    return lines


def part_lines(release, proj, asked):
    here = [part["id"] for part in parts_here(release, proj.doc, asked)]
    away = ["%s (%s)" % (part["id"], part["gives"]) for part in release.doc["parts"] if part["id"] not in here]
    return ["parts here: %s; not here: %s" % (", ".join(here) or "none, the core alone", ", ".join(away) or "none")]


def plan_code(release, keep_mine, said, rows, start):
    """12 hex digits over the release, the answer, each clash shown, each writing row and the start."""
    seen = [release.doc["digest"], keep_mine,
            [[path, clash.mine, clash.base, clash.theirs] for path, clash in said.clashes],
            [[r.path, r.act, *(None if raw is None else sha(raw) for raw in (r.before, r.after))] for r in rows if r.act in WRITES],
            start]
    return sha(json.dumps(seen).encode("utf-8"))[:12]


def plan(args, release, proj):
    """(the lines, the exit, what --write is to write or None)."""
    refused, notes = data_faults(proj)
    refused += version_faults(proj.doc, release.doc) + kept_faults(proj)
    refused += install_joins.unknown_parts(release.doc["parts"], args.part)
    rows, said = rows_of(release, proj, args.keep_mine, args.part)
    start_refused, start = start_of(args, proj.root)
    after = {row.path: row.after for row in rows if row.after is not None}
    place_refused, place_notes = place_faults(proj, release, rows, start[0] if start else ())
    table_refused, budgets = table_faults(proj, after)
    refused += said.problems + start_refused + stores_faults(proj, after) + table_refused + place_refused
    lines = head_lines(release, proj) + file_lines(release, proj, rows) + clash_lines(said.clashes)
    lines += said.notes + moved_notes(release, rows, said) + notes + place_notes + json_lines(rows) + part_lines(release, proj, args.part)
    lines += install_joins.hook_notes(proj.root, command) + journal_notes(proj.root)
    lines += ceiling_notes(proj.root, budgets, rows, start)
    if start:
        lines.append("the start will make: %s" % ", ".join(start[0]))
    waits = bool(said.clashes) and not args.keep_mine
    if refused:
        return lines + [words.refusal_text(list(dict.fromkeys(refused)))], 1, None  # the start and the places see one link
    if waits:
        return lines + ["a line waits for you: put the release's text into the page, commit and run again; or, to keep "
                        "your pages as they are at these places, add --keep-mine"], 1, None
    idle = not (start or place_notes or said.clashes or any(row.act in WRITES for row in rows))
    if idle and proj.doc and proj.doc["digest"] == release.doc["digest"]:
        return lines + ["the same version, nothing changed"], 0, None
    code = plan_code(release, args.keep_mine, said, rows, start)
    lines.append("let the sessions open here finish first")
    if args.write == code:
        return lines, 0, (rows, start)
    if args.write is None:
        return lines + ["to write it: run again with --write %s" % code, "plan code: %s" % code], 0, None
    return lines + ["the plan is not the one of the code given, nothing is written; door: read this plan, run again with its code",
                    "plan code: %s" % code], 1, None


# ---- write

def write_rows(root, rows):
    """(the rows written, the file left beside a path or None, "" or why it stopped). The kept texts after the files, then the
    data file, the manifest last: a run that was cut leaves the old one."""
    written, left = [], None
    todo = [row for row in rows if row.act in WRITES]
    todo.sort(key=lambda r: (r.path == release_manifest.MANIFEST, r.path == project.REL,
                             r.path.startswith(release_manifest.DELIVERED)))
    for row in todo:
        full = os.path.join(root, row.path)
        try:
            if read_file(root, row.path) != row.before:
                raise OSError("changed since the plan was made")
            if row.after is None:
                os.remove(full)
            else:
                os.makedirs(os.path.dirname(full), exist_ok=True)
                with open(full + ".forge-new", "xb") as fh:  # never over a file of another
                    left = row.path + ".forge-new"
                    fh.write(row.after)
                if row.before is not None:
                    shutil.copymode(full, full + ".forge-new")
                os.replace(full + ".forge-new", full)
                left = None
        except OSError as exc:
            return written, left, "%s: %s" % (row.path, exc.strerror or exc)
        written.append(row)
    return written, None, ""


def stopped(lines, commands):
    """Say what stopped and how to undo what was written; the exit."""
    print("\n".join(lines + (["to undo it:", *("  " + line for line in commands)] if commands else ["nothing to undo"])))
    return 1


def run_start(root, start, made):
    """The start's exit, run as its own command would be; made: filled with the files it made."""
    _, session, language, product, origin = start
    given = (("root", root), ("session", session), ("chat-language", language), ("product", product), ("origin", origin))
    try:
        return start_project.main(["--%s=%s" % pair for pair in given if pair[1] is not None], made)
    except OSError as exc:
        print(exc)
        return 1


def mark(root, release, rows):
    """The right to run, set in the index as the last act, over the files of the new manifest."""
    bits = {row["path"] for row in release.doc["files"] if row.get("exec")}
    held = {row["path"] for row in release_manifest.read(rows[-1].after)["files"]}
    paths = sorted(path for path in bits & held if os.path.isfile(os.path.join(root, path)))
    if not paths:
        return
    why = release_manifest.mark_exec(root, paths)
    if why:
        print("before the commit: %s (refused: %s)" % (command(root, "add --chmod=+x", paths), " ".join(why.split())))
        return
    staged = journal.git_text(root, ["diff", "--cached", "--name-only", "-z", "--", *paths])[0]
    if staged:
        print("staged already: %d files with the right to run" % staged.count("\0"))


def read_back(root, row):
    try:
        return read_file(root, row.path) == row.after
    except OSError:
        return False


def project_check(root):
    """"" when the project's new copy of project.py is green on it, else what it said."""
    env = dict(os.environ, PYTHONIOENCODING="utf-8")  # GIT_* is taken out by its one git runner
    call = [sys.executable, "-B", os.path.join(root, "forge/tools/project.py"), "check", "--root", root]
    try:
        r = subprocess.run(call, capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=120, env=env)
    except (OSError, subprocess.SubprocessError) as exc:
        return str(exc)
    return "" if r.returncode == 0 else (r.stdout + r.stderr).strip() or "exit %d" % r.returncode


def write_out(root, release, rows, start):
    """Write the plan, start the project where it has no data file, check what stands; the exit."""
    written, left, why = write_rows(root, rows)
    held = [row.path for row in written if row.before is not None]
    new = [row.path for row in written if row.before is None] + ([left] if left else [])
    count = "written: %d of %d" % (len(written), sum(row.act in WRITES for row in rows))
    if why:
        return stopped(["not finished: %s; %s" % (why, count)], undo(root, held, new))
    made = []
    code = run_start(root, start, made) if start else 0
    new += made
    if code:
        return stopped(["not finished: the start; %s" % count], undo(root, held, new))
    mark(root, release, rows)
    red = ["not read back as written: %s" % row.path for row in written if not read_back(root, row)]
    said_red = project_check(root)
    red += ["project.py check of the new copy is red: %s" % said_red] if said_red else []
    if red:
        return stopped(red, undo(root, held, new))
    print("written and checked; %s" % count)
    closing(root, [row.path for row in written] + (start[0] if start else []))
    return 0


def closing(root, paths):
    """What a written and checked run leaves to the person."""
    print("not judged: tests, CI rows, your own tools; after the commit run python -B forge/tools/ci.py --local --head HEAD")
    tops = sorted({path.split("/")[0] for path in paths})
    if tops:
        print("to stage, with whatever else is changed there: %s" % command(root, "add -A", tops))
    if journal.git_text(root, ["symbolic-ref", "-q", "HEAD"], ok=(0, 1))[0] == "":
        print("the head is detached: make a branch before the commit")
    print("end every session that is open in this project and start a new one: an open session keeps the rules it has read, "
          "and may keep its hooks")


def main(argv=None, folder=None):
    p = argparse.ArgumentParser(prog="install.py", description=__doc__.split("\n")[0], allow_abbrev=False)
    p.add_argument("project")
    p.add_argument("--part", action="append", default=[], metavar="ID", help="bring this part of the release too")
    p.add_argument("--keep-mine", action="store_true", help="at a line both changed, keep yours; the plan shows each")
    p.add_argument("--write", metavar="PLAN", help="write the plan of this code; without it nothing is written")
    for name in ("--session", "--chat-language", "--product", "--origin"):
        p.add_argument(name, help="for a project with no data file yet, as start_project.py takes it")
    args = p.parse_args(argv)
    folder = folder or os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
    root = os.path.abspath(args.project)
    try:
        release = release_of(folder)
        why = target_fault(root, folder)
        lines, code, todo = ([why], 1, None) if why else plan(args, release, project_of(root, release))
    except (Cannot, ratchets.Refuse) as exc:  # Refuse: ceiling_notes met a link loop under a budget path
        lines, code, todo = [str(exc)], 2, None
    except OSError as exc:  # a file or a folder that cannot be read, a path too long for the system
        lines, code, todo = ["%s; door: make it readable, or take a shorter path, run again" % exc], 2, None
    print("\n".join(lines))
    return write_out(root, release, *todo) if todo else code


if __name__ == "__main__":
    for stream in (sys.stdout, sys.stderr):
        stream.reconfigure(encoding="utf-8")
    sys.exit(main())
