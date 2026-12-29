#!/usr/bin/env python3
# card: L-705ZSB
"""Build a release of the forge from one commit of its home.

Run: forge_build.py build OUT [--without PART]... [--against CHECKOUT]
     forge_build.py prove [--without PART]... [--no-tests]
Every byte is read from the commit HEAD named at the start, so the working tree and the system's line ends reach nothing.
build: stdout is the digest. Exit 0 done, 1 refused, 2 cannot build here; every refusal is one line that names its door.
prove: build into a temporary folder, install the release into an empty repository, run its checks, then its CI rows as its
workflow runs them, on the first commit and on the commit of an update to a next version that the command plants.
Exit 0 green, 1 a step is red, 2 there is no build."""
import argparse
import functools
import hashlib
import itertools
import json
import os
import re
import shlex
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

import factory_build as fb
import page_merge
import product_docs
import project
import ratchets
import release_manifest
import ties
import words

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "hooks"))
import secret_scan  # its blobs() is the one reader that refuses a missing blob

ROOT = Path(__file__).resolve().parents[2]
DATA, VERSION, CHANGELOG = "forge/forge-build.json", "forge/VERSION", "forge/CHANGELOG.md"
FORM = re.compile(release_manifest.VERSION_FORM.pattern + r"\r?\n?")
SHAPE = project._row(
    schema=lambda v: "" if v == "forge-build/1" else "must be the text forge-build/1",
    add=project._list(project._row(**{"from": project._path, "to": project._path, "part": project._word})),
    parts=project._list(project._row(id=project._word, gives=project._text, files=project._list(project._path),
                                     keys=lambda v: "" if isinstance(v, dict) else "must be an object"), project._by_id),
    must=project._list(project._path),
    lines=project._list(project._path, lambda path: [path]),
    next=project._list(project._text))
# the eight commands of the N14 close spec, section 2, as a new project runs them
CHECKS = ("project.py check", "words.py check", "refs.py check", "worklist.py check", "size_ratchet.py", "rule_cuts.py",
          "ties.py", "ci.py check")
SUITE = "suite"  # the CI entry of the tests and of `crap`, which takes their one run: on the first commit alone
PYTHON = sys.executable
CAP_S = 900  # one step; the whole suite of a new project took about a minute on Actions
START = ("--session", "prove-session-0001", "--chat-language", "en", "--product", "Bakery")
PAGE, BUDGETS = "forge/COORDINATOR.md", "forge/budgets.json"  # where the next version and the project's own edit are planted
OWN_LINE = b"- The project's own line: the bread is out of the oven before nine."


def refuse(text, door, code=1):
    return fb.PackageRefused(code, "%s; door: %s" % (text, door))


def git(root, *args):
    return fb.run(["git", "--no-optional-locks", *args], root, secret_scan.HIO.genv()).stdout  # a hook's GIT_DIR would answer for another tree


def head(root):
    try:
        return git(root, "rev-parse", "--verify", "HEAD^{commit}").decode().strip()
    except (OSError, subprocess.CalledProcessError) as exc:
        raise refuse("git cannot name HEAD: " + fb.detail(exc).partition("\n")[0], "run in a git checkout that has a commit", 2)


def at_commit(root, commit, rel, door, code):
    try:
        return git(root, "cat-file", "blob", "%s:%s" % (commit, rel))
    except subprocess.CalledProcessError as exc:
        raise refuse("%s is not read at HEAD: %s" % (rel, fb.flat(exc)), door, code)


def data_fault(data):
    """The first fault of the data file that its shape alone does not show, or None."""
    for row in data["add"]:
        if row["part"] not in ("core", "page"):
            return "add %s: part is core or page" % row["to"]
    for part in data["parts"]:
        if part["id"] in ("core", "page") or not part["files"]:
            return "part %s: the word is taken, or the part has no files" % part["id"]
        fault = release_manifest.key_fault(part, part["files"])
        if fault:
            return fault
    return None


def data_of(raw):
    try:
        data = project._parse(raw)
        fault = "a key stands twice" if project._repeats(data) else SHAPE(data) or data_fault(data)
    except project.Broken as exc:
        fault = str(exc)
    if fault:
        raise refuse("%s: %s" % (DATA, fault), "fix the data file", 2)
    return data


def version_of(raw, log):
    """The version, judged against the top section of the changelog."""
    text = raw.decode("utf-8", "replace")
    if not FORM.fullmatch(text):
        raise refuse("%s is not one line <n>.<n>.<n>[-<word>[.<word>]*]" % VERSION, "write one such line", 2)
    version = text.strip()
    lines = log.decode("utf-8", "replace").split("\n")
    at = next((i for i, line in enumerate(lines) if line.startswith("## ")), len(lines))
    under = itertools.takewhile(lambda line: not line.startswith("## "), lines[at + 1:])
    if at == len(lines) or lines[at][3:].strip() != version or not any(line.strip() for line in under):
        raise refuse("%s: the first section is not `## %s` with lines under it" % (CHANGELOG, version), "write that section on top")
    return version


def settings(root, commit):
    """(the data file, project_files, the version), all of the commit."""
    data = data_of(at_commit(root, commit, DATA, "commit the data file", 2))
    try:
        own = project.read(str(root), ("project_files",), commit, out=lambda line: print(line, file=sys.stderr))
    except project.Broken as exc:
        raise refuse(" ".join(str(exc).split()), "fix the key and commit it", 2)
    if own is None:
        raise refuse("%s is not at HEAD" % project.REL, "commit it", 2)
    version = version_of(at_commit(root, commit, VERSION, "commit a version line", 2),
                         at_commit(root, commit, CHANGELOG, "commit the changelog", 1))
    return data, own["project_files"], version


def listed(root, commit):
    """{path: (mode, blob)} of the commit; names come as raw bytes, so no quoting rule reaches a Cyrillic one."""
    found = {}
    for row in git(root, "ls-tree", "-r", "-z", "--full-tree", commit).split(b"\0")[:-1]:
        meta, name = row.split(b"\t", 1)
        mode, _, blob = meta.decode().split()
        try:
            found[name.decode("utf-8")] = (mode, blob)
        except UnicodeDecodeError:
            raise refuse("a name is not UTF-8: %s" % fb.shown(name.decode("utf-8", "replace")), "rename the file")
    return found


def clash(paths):
    """Refuse paths one folder cannot hold side by side: one twice, a file that is another's folder, one name on Windows."""
    taken = set()
    for path in paths:
        if path in taken:
            door = "the build writes it: take it out of git or of add.to" if path == release_manifest.MANIFEST else "fix add.to in the data file"
            raise refuse("%s stands twice" % fb.shown(path), door, 2)
        taken.add(path)
    names = {}
    for path in paths:
        parts = path.split("/")
        for n in range(1, len(parts) + 1):
            prefix = "/".join(parts[:n])
            if n < len(parts) and prefix in taken:
                raise refuse("%s is a file and a folder" % fb.shown(prefix), "fix add.to in the data file", 2)
            other = names.setdefault(tuple(map(fb.host_name, parts[:n])), prefix)
            if other != prefix:
                raise refuse("%s and %s are one name on Windows" % (fb.shown(other), fb.shown(prefix)), "rename one of them")


def general_of(tree, own, data):
    """{path: part} of the general files; a tracked file that is neither general nor the project's is refused."""
    part_of = {}
    for part in data["parts"]:
        for path in part["files"]:
            if part_of.setdefault(path, part["id"]) != part["id"]:
                raise refuse("%s is named by the parts %s and %s" % (path, part_of[path], part["id"]), "fix the data file", 2)
    general = {}
    for path in tree:
        if project.covers(own, path):
            continue
        if not project.covers(ties.GENERAL, path):
            raise refuse("%s is outside the forge's folders and project_files" % fb.shown(path),
                         "name it in project_files, or add its folder to ties.py GENERAL", 2)
        general[path] = part_of.get(path, "core")
    for path in [*part_of, *ties.BLOCKED]:
        if path not in general:
            raise refuse("%s is absent at HEAD or is a project file" % path, "fix project_files or the part", 2)
    return general


def chosen(tree, own, data, without):
    """[(path, mode, blob, part)] of the release, sorted by path."""
    ids = [part["id"] for part in data["parts"]]
    for word in without:
        if word not in ids:
            raise refuse("no part %s; the parts: %s" % (fb.shown(word), ", ".join(ids) or "none"), "name one of them")
    general = general_of(tree, own, data)
    for path in data["lines"]:
        if path not in general or path in ties.BLOCKED or "~" in path:
            raise refuse("lines: %s is absent at HEAD, no general file, cut at a marker or holds `~`" % fb.shown(path), "fix key lines in the data file", 2)
    rows = [(path, *tree[path], part) for path, part in general.items()]
    for add in data["add"]:
        source, to = add["from"], add["to"]
        if source not in tree or to in general:
            raise refuse("add %s -> %s: the source is absent at HEAD, or the target is a general file" % (source, to), "fix the data file", 2)
        rows.append((to, *tree[source], add["part"]))
    clash([row[0] for row in rows] + [release_manifest.MANIFEST])
    rows = sorted(row for row in rows if row[3] not in without)
    for path, mode, _, _ in rows:
        if mode in ("120000", "160000"):
            raise refuse("%s is a link or a submodule" % fb.shown(path), "replace it by a file")
    return rows


def contents(root, names, rows):
    """{blob: bytes} of the chosen rows; names: {blob: tracked path}, for the refusal."""
    shas, found = list(dict.fromkeys(row[2] for row in rows)), {}
    try:
        for raw in secret_scan.blobs(str(root), shas, secret_scan.HIO.genv()):  # an inherited GIT_DIR names another tree
            found[shas[len(found)]] = raw
    except secret_scan.Cannot as exc:
        path = names[shas[len(found)]]
        raise refuse("git cannot give %s: %s" % (fb.shown(path), " ".join(str(exc).split())), "fetch the whole history", 2)
    return found


def recorded(root, commit, tree):
    """The ids both registries of the commit hold; an absent one is empty, an unreadable one leaves nothing to judge by."""
    known = set()
    for rel in (rel for rel in words.REGS if rel in tree):
        records, fault = words.parse_bytes(at_commit(root, commit, rel, "commit the registry", 2), rel, False)
        if fault:
            raise refuse(" ".join(fault.split()), "repair the registry and commit it", 2)
        known.update(words.by_id(records))
    return known


def uncited(files, known, sources):
    """No file of a release cites a record: it ships none. Judged over what is written, since `add` brings project files in;
    sources: {path: the file at the home it is made from}, the one to mend. The manifest repeats the parts and every file's name."""
    for path, _, raw, _ in files:
        for _, line, rid in [] if ratchets.is_binary(path) else words.cites_in(path, words.decoded(raw), known):
            where = "%s:%d" % (fb.shown(sources.get(path, path)), line)
            if path == release_manifest.MANIFEST:  # its line numbers are of no file at the home
                where = "a part in %s or the name of a file" % DATA
            raise refuse("%s: %s: a general file cites no record" % (where, rid), words.CITE_DOOR)


def shaped(path, raw):
    """A file cut at its marker ends with that line and one LF, so a project's lines below leave the part above as it was."""
    if path not in ties.BLOCKED:
        return raw
    lines = raw.split(b"\n")
    at = [i for i, line in enumerate(lines) if line.rstrip(b"\r") == ties.HEAD_LINE.encode()]
    if len(at) != 1:
        raise refuse("%s: the line `%s` stands %d times, not once" % (path, ties.HEAD_LINE, len(at)), "keep one such line", 2)
    return b"\n".join(lines[:at[0] + 1]) + b"\n"


def links(files):
    """Every link of the release's own pages leads to a file or folder of the release."""
    paths = [row[0] for row in files] + [release_manifest.MANIFEST]
    names = {"/".join(path.split("/")[:n]) for path in paths for n in range(1, path.count("/") + 2)}
    for path, _, raw, part in files:
        if part == "page" and path.endswith(".md"):
            try:
                product_docs.relink(raw.decode("utf-8"), path, "", names)
            except ratchets.Refuse as exc:
                raise refuse(" ".join(str(exc).split()), "fix the link in the page's source")


def lined(files, lines):
    """A page an update compares line by line is a text: UTF-8 with LF ends."""
    for path, _, raw, _ in files:
        if path in lines and (b"\r" in raw or b"\0" in raw or raw.decode("utf-8", "replace").encode("utf-8") != raw):
            raise refuse("lines: %s is no UTF-8 text with LF ends" % fb.shown(path), "save it so and commit it", 2)


def hook_files(files):
    """A host's settings file of the release is a hook file: an install would else carry it in unread."""
    for path, _, raw, _ in files:
        if path in page_merge.JSON_PAGES:
            try:
                page_merge.hooks(raw)
            except page_merge.Cannot as exc:
                raise refuse("%s is no hook file: %s" % (path, " ".join(str(exc).split())), "mend it and commit it")


def write(stage, files):
    for path, executable, raw, _ in files:
        try:
            if os.name == "nt" and set(path) & {":", chr(92)}:  # Windows would write a stream, or leave the folder
                raise OSError("Windows reads it as another place")
            target = stage / path
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(raw)
            if executable:
                target.chmod(0o755)
        except OSError as exc:
            raise refuse("cannot write %s: %s" % (fb.shown(path), exc.strerror or exc), "rename the file")
    made = {p.relative_to(stage).as_posix() for p in stage.rglob("*")}
    lost = [path for path, _, _, _ in files if path not in made]  # a device name is taken and written nowhere
    if lost:
        raise refuse("the system did not keep the name %s" % fb.shown(lost[0]), "rename the file")


def left_out(root, commit, own, sources):
    """The general files, and the project's own a release is made from, whose working state is not the commit's."""
    raw = git(root, "diff", "--name-only", "--no-renames", "-z", commit) + git(root, "ls-files", "-z", "--others", "--exclude-standard")
    return sorted({name for name in raw.decode("utf-8", "replace").split("\0")
                   if name in sources or name and project.covers(ties.GENERAL, name) and not project.covers(own, name)})


def release_checkout(root, checkout, version):
    """Refuse a CHECKOUT that is not the top of another repository's checkout, or that holds this version's tag."""
    def common(folder):
        return os.path.realpath(os.path.join(folder, git(folder, "rev-parse", "--git-common-dir").decode().strip()))

    try:
        top = git(checkout, "rev-parse", "--show-toplevel").decode().strip()
    except (OSError, subprocess.CalledProcessError):
        top = None
    if not (checkout and top and os.path.samefile(top, checkout)):
        raise refuse("%s is not the top of a git checkout" % fb.shown(checkout), "name a clone of the release repository")
    if common(checkout) == common(root):
        raise refuse("%s is this repository, its v* tags are not the forge's" % fb.shown(checkout), "name a clone of the release repository")
    if git(checkout, "tag", "-l", "v" + version).strip():
        raise refuse("the tag v%s exists in %s" % (version, fb.shown(checkout)), "raise forge/VERSION and the changelog")


def differs(checkout, path, executable, raw, mode, blob):
    """The line on a path both hold that is not as built, or None: no link on the disk, the bytes on the disk, the whole mode of the
    index, and the index's own blob: a filter or `assume-unchanged` of the clone commits other bytes than the disk shows."""
    there = os.path.join(checkout, path)
    if os.path.normcase(os.path.realpath(there)) != os.path.normcase(os.path.join(os.path.realpath(checkout), path)):
        return "M link " + path
    if not os.path.isfile(there) or Path(there).read_bytes() != raw:
        return "M " + path
    if mode != ("100755" if executable else "100644"):
        return "M mode " + path
    name = hashlib.new("sha256" if len(blob) == 64 else "sha1", b"blob %d\0" % len(raw) + raw).hexdigest()
    return "M staged " + path if blob != name else None


def against(files, checkout):
    """The lines that say how CHECKOUT differs from the built files; nothing is changed there."""
    held = fb.tracked(".", checkout, secret_scan.HIO.genv())
    built = {path: (executable, raw) for path, executable, raw, _ in files}
    lines = ["%s is dirty: its tracked names are compared with the bytes on its disk" % fb.shown(checkout)] \
        if git(checkout, "status", "--porcelain").strip() else []
    added = ["A " + path for path in sorted(built.keys() - held.keys())]
    gone = ["D " + path for path in sorted(held.keys() - built.keys())]
    changed = [line for path in sorted(built.keys() & held.keys()) if (line := differs(checkout, path, *built[path], *held[path][:2]))]
    lines += added + gone + changed + ["A %d, D %d, M %d" % (len(added), len(gone), len(changed))]
    modes = [shlex.quote(path) for path, (executable, _) in built.items() if executable]
    return lines + (["git update-index --chmod=+x -- " + " ".join(modes)] if modes else [])


def build(root, out, without=(), checkout=None, publishing=True):
    """Write the release of HEAD beside `out` and rename it in; returns the digest. publishing: say the steps of a release."""
    out = fb.place_of(out, Path(root).resolve())
    commit = head(root)
    data, own, version = settings(root, commit)
    if checkout is not None:
        release_checkout(root, checkout, version)
    tree = listed(root, commit)
    rows = chosen(tree, own, data, without)
    raws = contents(root, {blob: path for path, (_, blob) in tree.items()}, rows)
    files = [(path, mode == "100755", shaped(path, raws[blob]), part) for path, mode, blob, part in rows]
    if not without:
        links(files)
    lined(files, data["lines"])
    hook_files(files)
    absent = [path for path in data["must"] if path not in {row[0] for row in files}]
    if absent:
        raise refuse("%s is absent and `must` names it" % absent[0], "bring the file")
    listing = [release_manifest.row_of(path, raw, part, executable, path in data["lines"]) for path, executable, raw, part in files]
    digest = release_manifest.digest_of(listing)
    parts = [{key: part[key] for key in ("id", "gives", "keys")} for part in data["parts"] if part["id"] not in without]
    top = {"schema": release_manifest.SCHEMA, "version": version, "source": commit, "digest": digest, "parts": parts}
    files.append((release_manifest.MANIFEST, False, release_manifest.rendered(top, listing), "core"))
    uncited(files, recorded(root, commit, tree), {add["to"]: add["from"] for add in data["add"]})
    said = ["version %s, commit %s, %d files, parts: %s"
            % (version, commit[:12], len(files), ", ".join(part["id"] for part in parts) or "none, the core alone")]
    dirty = left_out(root, commit, own, {DATA, project.REL, *(add["from"] for add in data["add"])})
    if dirty:
        said.append("not in the build, HEAD is built: %d changed or untracked files of the release: %s"
                    % (len(dirty), ", ".join(map(fb.shown, dirty[:5]))))
    said += against(files, checkout) if checkout else ["versions of the release checkout not judged: no --against"]
    fb.staged(out, lambda stage: write(stage, files))  # last: what fails above leaves nothing at OUT
    print("\n".join(said + (data["next"] if publishing and not without else [])), file=sys.stderr)
    return digest


def fault_of(argv, folder, env, log, want=0):
    """None when the step is green, else why; what it printed is in `log`: a file, so a cut step leaves no pipe to wait on."""
    with open(log, "wb") as out:
        try:
            code = subprocess.run(argv, cwd=folder, env=env, stdin=subprocess.DEVNULL, stdout=out,
                                  stderr=subprocess.STDOUT, timeout=CAP_S).returncode
        except OSError as exc:
            return "did not start: %s" % exc
        except subprocess.TimeoutExpired:
            return "no end in %s s, stopped" % CAP_S
    return None if code == want else "exit %d" % code


def noted(said):
    """The lines of a step's output that say a row was not judged or not run, or count tests, and its last line. A line with
    `not judged` anywhere in it gets the id of the verdict line below it: a row says it in its own words, two rows in the same."""
    rid, kept = "", []
    for at, line in reversed(list(enumerate(said))):
        verdict = re.match(r"(?:ok   |FAIL )(\S+)", line)
        rid = verdict[1] if verdict else rid
        if at == len(said) - 1:
            kept.append(line)
        elif re.match(r"(.*\b)?not judged|not run|[0-9]+ passed", line):
            named = rid and "not judged" in line and not line.startswith("not judged here:")  # that one ends with its id
            kept.append(line + (" [%s]" % rid if named else ""))
    return kept[::-1]


def step(name, argv, want=0, *, folder, env, log, red):
    """Run one step and say it; returns its lines. `want`: the exit a green one ends with. A red one is added to `red` with its last 60 lines; a green one shows its
    last line, and above it each line that says a row was not judged or not run, and the counts of pytest."""
    why = fault_of(argv, folder, env, log, want)
    said = log.read_bytes().decode("utf-8", "replace").splitlines()
    print("red %s: %s" % (name, why) if why else "ok %s: %s" % (name, " | ".join(noted(said)) or "no output"), flush=True)
    if why:
        red.append(name)
        print("\n".join(said[-60:]), flush=True)
    return said


def failed(name, why, red):
    red.append(name)
    print("red %s: %s" % (name, why), flush=True)


def installed(release, folder, args, turn, run, red):
    """A dry run of the release's installer, then the same call with the plan code that the dry run printed."""
    call = [PYTHON, "-B", str(release / "forge/tools/install.py"), str(folder), *args]
    codes = [line[len("plan code: "):] for line in run("install.py, the plan of " + turn, call) if line.startswith("plan code: ")]
    if not codes:
        return failed("install.py, " + turn, "no plan code in the dry run, so nothing is written", red)
    run("install.py, " + turn, [*call, "--write", codes[-1]])


def committed(message, turn, run):
    run("git add, " + turn, ["git", "add", "-A"])
    run("git commit, " + turn, ["git", "commit", "-q", "-m", message])


def first_commit(release, folder, run, red):
    """An install into an empty repository, with every part the release holds, and the checks of a new project."""
    for name, argv in (("git init", ["git", "init", "-q", "-b", "main"]),
                       ("git config user.name", ["git", "config", "user.name", "prove"]),
                       ("git config user.email", ["git", "config", "user.email", "prove@example.invalid"])):
        run(name, argv)
    doc = release_manifest.read((release / release_manifest.MANIFEST).read_bytes())
    parts = [word for part in doc["parts"] for word in ("--part", part["id"])]
    installed(release, folder, [*START, *parts], "the install", run, red)
    committed("the first commit", "first commit", run)
    for check in CHECKS:
        run(check, [PYTHON, "-B", *("forge/tools/" + check).split()])


def raised_ceiling(raw):
    """The budgets with the first byte ceiling raised."""
    doc = json.loads(raw)
    rows = [row for row in doc["rows"].values() if isinstance(row, dict) and row.get("unit") == "bytes" and row.get("ceiling")]
    if not rows:
        raise refuse("%s has no byte ceiling to raise" % BUDGETS, "keep one in the release", 2)
    rows[0]["ceiling"] += 1000
    return (json.dumps(doc, indent=2) + "\n").encode("utf-8")


def planted(release, copy):
    """Copy the release into `copy` as its next version: a raised version, a rule dropped, a ceiling raised and lines of
    PAGE changed. Returns the page as the project edits it first, one line that the release changes too and one of its own,
    and the page as --keep-mine must leave it."""
    doc = release_manifest.read((release / release_manifest.MANIFEST).read_bytes())
    page = (release / PAGE).read_bytes().split(b"\n")
    rules = [at for at, line in enumerate(page) if line.startswith(b"- ") and page.count(line) == 1]
    if len(rules) < 4:
        raise refuse("%s has fewer than four rule lines to change" % PAGE, "keep them in the release", 2)
    both, comes, goes = (rules[len(rules) * quarter // 4] for quarter in (1, 2, 3))  # apart, so each is judged alone
    theirs, mine = list(page), list(page)
    theirs[both] += b" (the next version)"
    theirs[comes] += b" (the next version)"
    del theirs[goes]
    mine[both] += b" (ours)"
    mine.insert(len(mine) - 1, OWN_LINE)
    wanted = list(theirs)
    wanted[both] = mine[both]
    wanted.insert(len(wanted) - 1, OWN_LINE)
    number = doc["version"].partition("-")[0].split(".")
    version = ".".join([*number[:2], str(int(number[2]) + 1)])
    log = (release / CHANGELOG).read_bytes()
    at = log.index(b"\n## ") + 1
    changes = {PAGE: b"\n".join(theirs), BUDGETS: raised_ceiling((release / BUDGETS).read_bytes()),
               VERSION: version.encode() + b"\n",
               CHANGELOG: log[:at] + ("## %s\n\n- the release that `prove` plants\n\n" % version).encode() + log[at:]}
    shutil.copytree(release, copy)
    for path, raw in changes.items():
        (copy / path).write_bytes(raw)
    rows = [release_manifest.row_of(row["path"], (copy / row["path"]).read_bytes(), row["part"], row.get("exec", False), "by" in row)
            for row in doc["files"]]
    head = dict({key: value for key, value in doc.items() if key != "files"}, version=version,
                digest=release_manifest.digest_of(rows))
    (copy / release_manifest.MANIFEST).write_bytes(release_manifest.rendered(head, rows))
    return b"\n".join(mine), b"\n".join(wanted)


def updated(copy, pages, folder, run, red):
    """The project edits a page of the forge and commits, then takes the next version: a stop at the line both changed,
    the answer --keep-mine, the commit. `pages`: what planted() returned. Returns the commit before the update, the base its CI rows are judged against."""
    mine, wanted = pages
    (folder / PAGE).parent.mkdir(parents=True, exist_ok=True)  # an install that failed left none
    (folder / PAGE).write_bytes(mine)
    committed("our own lines", "our own lines", run)
    base = run("git rev-parse, the base", ["git", "rev-parse", "HEAD"])
    call = [PYTHON, "-B", str(copy / "forge/tools/install.py"), str(folder)]
    status = ["git", "status", "--porcelain", "--ignored", "--untracked-files=all"]  # an ignored file is a write too
    before = run("git status before the stop", status)
    waits = [line for line in run("install.py, the stop", call, 1) if line.startswith("waits: ")]
    wrote = sorted(set(run("git status after the stop", status)) ^ set(before))
    if len(waits) != 1 or wrote:
        failed("the stop", "one line waits and nothing is written: %d wait, git status: %s"
               % (len(waits), " ".join(wrote) or "clean"), red)
    installed(copy, folder, ["--keep-mine"], "the update", run, red)
    if (folder / PAGE).read_bytes() != wanted:
        failed("the page after the update", "%s does not hold the project's lines and the release's" % PAGE, red)
    committed("the update", "second commit", run)
    return base[-1] if base else ""


def entries_of(said):
    """The entries' ids in what `ci.py matrix` printed, none where it printed no such object."""
    try:
        return [entry["id"] for entry in json.loads([line for line in said if line.startswith("{")][-1])["include"]]
    except (ValueError, LookupError, TypeError):
        return []


def ci_rows(run, tests, red, update):
    """Every entry of `ci.py matrix` as the workflow runs it: on the first commit with no base, then on the commit of the
    update with the commit before it as base. The list is read at each: an update may add or retire an entry."""
    ci, before = [PYTHON, "-B", "forge/tools/ci.py"], []
    base = "0" * 40  # what a first push gives
    for turn in ("first commit", "second commit"):
        if turn == "second commit":
            base = update() or base
            print("not run on the second commit: the tests and crap (the CI entry %s)%s"
                  % (SUITE, ", they run on the first alone" if tests else ", nor on the first: --no-tests"), flush=True)
        entries = entries_of(run("ci.py matrix, " + turn, [*ci, "matrix"]))
        wants_suite = tests and turn == "first commit"
        if set(entries) <= {SUITE} or wants_suite and SUITE not in entries:  # nothing ran is no green
            failed("the entries of ci.py matrix, " + turn, ", ".join(entries) or "none", red)
        if before and set(before) != set(entries):
            print("the matrix of the update adds: %s; no longer has: %s" % tuple(
                ", ".join(sorted(set(a) - set(b))) or "none" for a, b in ((entries, before), (before, entries))), flush=True)
        before = entries
        span = ["--base", base, "--head", "HEAD"]
        run("ci.py check, " + turn, [*ci, "check", *span])
        for entry in entries:
            if entry != SUITE or wants_suite:
                run("%s, %s" % (entry, turn), [*ci, *span, "--only", entry])


def prove(root, without=(), tests=True):
    """Every step runs whatever the earlier ones gave (`step` says each). Returns the exit."""
    env = secret_scan.HIO.genv()
    for name in ("FORGE_BASE", "FORGE_SESSION", "FORGE_CI_LOCAL"):  # the last would skip the tests row
        env.pop(name, None)
    env.update(GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_NOSYSTEM="1")  # no hooks or signing of the person
    red = []
    with tempfile.TemporaryDirectory(prefix="forge-prove-", ignore_cleanup_errors=True) as scratch:  # it lifts read-only
        release, folder, log = Path(scratch, "release"), Path(scratch, "project"), Path(scratch, "step.log")
        build(root, release, without, publishing=False)
        copy = Path(scratch, "update")
        pages = planted(release, copy)  # a release it cannot plant in is refused before a step runs
        folder.mkdir()
        if not tests:
            print("tests not run: --no-tests leaves out the CI entry %s, the tests and crap" % SUITE, flush=True)
        run = functools.partial(step, folder=folder, env=env, log=log, red=red)
        hosted = functools.partial(step, folder=folder, env=dict(env, GITHUB_ACTIONS="true"), log=log, red=red)  # a row not judged is red, and a fed row is fed
        first_commit(release, folder, run, red)
        ci_rows(hosted, tests, red, lambda: updated(copy, pages, folder, run, red))
    if os.path.lexists(scratch):
        print("left on disk, remove it by hand: %s" % scratch)
    print("prove: red: %s" % ", ".join(red) if red else "prove: green")
    return 1 if red else 0


def main(argv=None, root=ROOT):
    parser = argparse.ArgumentParser(prog="forge_build.py", description=__doc__.split("\n")[0])
    actions = parser.add_subparsers(dest="action", required=True)
    command = actions.add_parser("build")
    command.add_argument("out")
    command.add_argument("--without", action="append", default=[], metavar="PART")
    command.add_argument("--against", metavar="CHECKOUT")
    command = actions.add_parser("prove")
    command.add_argument("--without", action="append", default=[], metavar="PART")
    command.add_argument("--no-tests", action="store_true")
    args = parser.parse_args(argv)
    try:
        if args.action == "prove":
            return prove(root, args.without, not args.no_tests)
        print(build(root, args.out, args.without, args.against))
    except fb.PackageRefused as exc:
        print(("refused: " if exc.code == 1 else "cannot build here: ") + exc.text, file=sys.stderr)
        return 2 if args.action == "prove" else exc.code
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        print("cannot build here: %s; door: fix what the line names, then rerun" % fb.flat(exc), file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8", newline="\n")
    sys.stderr.reconfigure(encoding="utf-8", errors="backslashreplace")
    sys.exit(main())
