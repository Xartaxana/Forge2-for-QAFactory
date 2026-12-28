# card: L-681YTF
"""The planned review of another vendor, launched one way (spec 20261227-other-vendor-command-spec): build a clean tree of
the reviewed commit, run one session of the project's adapter in it, write the verdict file, print the price line.

python -B forge/tools/other_vendor.py --commit <rev> --spec <path> --task <file> --slug <slug> --scratch <folder>
--exe <word> [--exe <word> ...] --home <folder> [--input <file> ...] [--part <name>] [--unread <text>] [--model <id>]
[--out <folder>] [--root <checkout>]

Exit 0 a part was written; 2 a refused argument or no adapter, nothing written; 3 the built tree is not clean or could not be built
(the scratch folder left and named); 4 the session failed; 5 the session ran and its part could not be written (the
answer kept in the scratch folder, named). The adapter is the program the project names (key other_vendor_adapter)."""
import argparse
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time
import tomllib
from datetime import datetime, timezone
from pathlib import Path

import journal  # git_text: the one git runner that drops GIT_* (an inherited GIT_DIR would write into the hook's checkout)
import project

ROOT = Path(__file__).resolve().parents[2]
WAIT = 2000  # the adapter ends its own child at 1800 s
ROLE = ".claude/agents/critic.md"
REVIEWS = "forge/specs/reviews"
# bytes, not text: a later part keeps every earlier byte, whatever line ends or encoding the Lead's marks brought
HEAD = re.compile(rb"other-vendor review \| model: (?P<model>[^|\r\n]+) \| reviewed: (?P<sha>[0-9a-f]+) \| "
                  rb"sessions: (?P<n>\d+) \| parts not read: (?P<unread>[^\r\n]+)(?=\r?\n|\Z)")
HARNESS = ("serving", "responses", "calls", "effort", "usage", "limits")


class Stop(Exception):
    def __init__(self, code, why, more=()):
        super().__init__(why)
        self.code, self.more = code, more


def refuse(flag, why):
    raise Stop(2, "%s: %s" % (flag, why))


class Parser(argparse.ArgumentParser):
    def error(self, message):
        raise Stop(2, message)  # one line, where argparse prints its usage too


def parse(argv):
    parser = Parser(prog="other_vendor.py", allow_abbrev=False, add_help=False)
    for flag in ("--commit", "--spec", "--task", "--slug", "--scratch", "--home"):
        parser.add_argument(flag, required=True)
    parser.add_argument("--exe", action="append", required=True)
    parser.add_argument("--input", action="append", default=[])
    for flag in ("--part", "--unread", "--model", "--out"):
        parser.add_argument(flag)
    parser.add_argument("--root", default=str(ROOT))
    a = parser.parse_args(argv)
    for name, value in vars(a).items():
        if name != "exe" and (value == "" or name == "input" and "" in value):
            refuse("--" + name, "an empty value")
    return a


def unfit(value):
    """Whether a word would break the verdict's first line or a part's heading."""
    return not value.strip() or any(c in value for c in "\r\n|")


def check_words(a):
    if not re.fullmatch(r"[a-z0-9]+(-[a-z0-9]+)*", a.slug) or len(a.slug) > 60:
        refuse("--slug", "not lower-case words joined by '-', at most 60 characters")
    for flag, value in (("--part", a.part), ("--unread", a.unread)):
        if value is not None and unfit(value):
            refuse(flag, "blank, or holds a newline or '|'")
    if len(a.part or "") > 80:
        refuse("--part", "longer than 80 characters")


def check_commit(a):
    """The full sha of --commit; the commit holds the spec and the role file, and nothing the tool would write over."""
    out, why = journal.git_text(a.root, ["rev-parse", "--verify", "--end-of-options", a.commit + "^{commit}"])
    if out is None:
        refuse("--commit", "no commit of the root: %s" % why)
    sha = out.strip()

    def holds(path):
        return journal.git_text(a.root, ["cat-file", "-e", "%s:%s" % (sha, path)])[0] is not None

    if not holds(a.spec):
        refuse("--spec", "%s does not exist at the commit" % a.spec)
    if not holds(ROLE):
        refuse("--commit", "the commit holds no %s" % ROLE)
    top, why = journal.git_text(a.root, ["ls-tree", "--name-only", sha])
    if top is None:
        refuse("--commit", "its top level cannot be listed: %s" % why)
    for name in top.splitlines():
        if name.casefold() in ("task.md", "input"):  # Windows writes task.md over Task.md
            refuse("--commit", "the commit holds a top-level %s" % name)
    return sha


def check_task(a):
    try:
        data = Path(a.task).read_bytes()
        text = data.decode("utf-8")
    except (OSError, UnicodeDecodeError) as exc:
        refuse("--task", "not a readable UTF-8 file: %s" % type(exc).__name__)
    if not text.strip():
        refuse("--task", "blank")
    if a.spec not in text:
        refuse("--spec", "the task text does not hold the path %s" % a.spec)
    return data


def inside(path, folder):
    path, folder = (os.path.normcase(os.path.realpath(p)) for p in (path, folder))
    return path == folder or path.startswith(os.path.join(folder, ""))


def taken(folder):
    return os.path.exists(folder) and not (os.path.isdir(folder) and not os.listdir(folder))


def check_places(a):
    if not os.path.exists(os.path.join(a.root, ".git")):
        refuse("--root", "not the top folder of a checkout")  # the scratch folder is judged against the whole tree
    if taken(a.scratch):
        refuse("--scratch", "exists and is not an empty folder")
    if inside(a.scratch, a.root):
        refuse("--scratch", "lies inside the root's work tree")
    if a.out and (taken(a.out) or inside(a.out, a.scratch)):
        refuse("--out", "is not an empty folder, or lies inside the scratch folder")
    if not os.path.isdir(a.home):
        refuse("--home", "not a folder")
    for flag, path in (("--scratch", a.scratch), ("--out", a.out)):
        if path and inside(path, a.home):
            refuse(flag, "lies inside the home")  # the adapter refuses every later session on a foreign file there
    if not all(os.path.isfile(p) for p in a.input):
        refuse("--input", "not a file")
    if len({os.path.normcase(os.path.basename(p)) for p in a.input}) < len(a.input):
        refuse("--input", "two inputs have one base name")


def model_of(a):
    model = a.model
    if model is None:
        try:
            model = tomllib.loads(Path(a.root, ".codex", "agents", "critic.toml").read_bytes().decode("utf-8"))["model"]
        except (OSError, ValueError, KeyError):
            model = None
    if not isinstance(model, str) or unfit(model):
        refuse("--model", "blank, or holds a newline or '|', or none given and .codex/agents/critic.toml has no readable model")
    return model


def check_verdict(a, sha, model):
    """The step's verdict file when this is a later part of it, else None."""
    # the eight digits keep slug `b` off the file of slug `a-b`
    found = sorted(Path(a.root, REVIEWS).glob("[0-9]" * 8 + "-%s-other-vendor-review.md" % a.slug))
    if not found:
        return None
    if len(found) > 1:
        refuse("--slug", "two verdict files match it")
    if a.part is None:
        refuse("--part", "the verdict file exists: a later part needs its name")
    data = found[0].read_bytes()
    head = HEAD.match(data)
    if not head:
        refuse("--slug", "the first line of %s is not a verdict's" % found[0].name)
    if head["sha"] != sha.encode():
        refuse("--commit", "the verdict file reviewed another commit")
    if head["model"] != model.encode("utf-8"):
        refuse("--model", "the verdict file names another model")
    mark = b"## Part " + a.part.encode("utf-8")  # a part name holds no '|', so ' | ' ends it
    if any(line == mark or line.startswith(mark + b" | ") for line in data.splitlines()):
        refuse("--part", "the name is in the verdict file already")
    return found[0]


def git_or_stop(folder, *args):
    out, why = journal.git_text(str(folder), list(args), timeout=900)
    if out is None:
        raise Stop(3, "git %s: %s" % (" ".join(args[:1]), why))
    return out


def as_committed(git_dir):
    """info/attributes outranks a commit's .gitattributes: with these, git hands out and takes in the blobs' own bytes."""
    Path(git_dir, "info").mkdir(exist_ok=True)
    Path(git_dir, "info", "attributes").write_bytes(
        b"* -text -filter -ident -working-tree-encoding\n")


def write_tree(a, sha):
    """The commit's files, each as its blob, into the scratch folder: by a repository of our own that reads the root's objects,
    so any commit the root holds will do (a clone of a shallow root lacks one no branch names)."""
    git_or_stop(a.root, "ls-tree", "-r", "-l", sha)  # asks each size: a partial root fetches here the blobs it lacks
    objects, form = git_or_stop(a.root, "rev-parse", "--path-format=absolute", "--git-path", "objects", "--show-object-format").splitlines()
    with tempfile.TemporaryDirectory() as tmp:
        git_or_stop(tmp, "init", "-q", "--template=", "--object-format=" + form)
        Path(tmp, ".git", "objects", "info", "alternates").write_bytes(objects.encode("utf-8") + b"\n")
        as_committed(os.path.join(tmp, ".git"))
        # a link becomes a file that holds its text, on every system: followed, it would show another file's bytes or leave the tree
        for args in (["config", "core.symlinks", "false"], ["config", "core.worktree", a.scratch], ["read-tree", sha], ["checkout-index", "-a", "-f"]):
            git_or_stop(tmp, *args)


def build(a, sha, task):
    os.makedirs(a.scratch, exist_ok=True)
    write_tree(a, sha)
    Path(a.scratch, "task.md").write_bytes(task)
    for source in a.input:
        os.makedirs(os.path.join(a.scratch, "input"), exist_ok=True)
        shutil.copyfile(source, os.path.join(a.scratch, "input", os.path.basename(source)))
    git_or_stop(a.scratch, "init", "-q")
    as_committed(os.path.join(a.scratch, ".git"))  # else `add` re-encodes or refuses what the commit's attributes name
    for args in (["config", "core.autocrlf", "false"], ["add", "-A", "-f"],
                 ["-c", "user.name=other-vendor", "-c", "user.email=other-vendor@localhost", "-c", "commit.gpgsign=false",
                  "commit", "-q", "--no-verify", "-m", "the given"]):
        git_or_stop(a.scratch, *args)


def ready(a, sha, task):
    """Builds the given and checks it as the adapter will, before a session is spent on it."""
    try:
        build(a, sha, task)
        left = git_or_stop(a.scratch, "status", "--porcelain", "--ignored").splitlines()
    except (Stop, OSError) as exc:
        raise Stop(3, "the tree could not be built, left at %s: %s" % (a.scratch, exc)) from exc
    if left:
        raise Stop(3, "the built tree is not clean, left at %s: %s" % (a.scratch, "; ".join(left[:5])))


def run_adapter(argv, cwd):
    """(exit code, stdout bytes), (None, b"") when the wait ran out."""
    env = dict({k: v for k, v in os.environ.items() if not k.upper().startswith("GIT_")}, GIT_NO_REPLACE_OBJECTS="1")
    try:
        done = subprocess.run(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                              timeout=WAIT)  # its stderr is ours: a crash of the adapter is seen
    except subprocess.TimeoutExpired:
        return None, b""
    return done.returncode, done.stdout


def read_answer(code, out):
    """(the adapter's document, None or why the session failed)."""
    if code is None:
        return {}, "the wait ran out"
    try:
        doc = json.loads(out.decode("utf-8"))
    except ValueError:
        doc = None
    if not isinstance(doc, dict):
        return {}, "the adapter's line is not JSON"
    if code:
        error = doc.get("error")
        return doc, str(error.get("why") if isinstance(error, dict) else "the adapter gave no reason")
    return doc, None if isinstance(doc.get("result"), str) else "no result"


def spent(data, unread=None):
    """The verdict's bytes with one more session in the first line, and `parts not read` replaced when given."""
    head = HEAD.match(data)
    if not head:
        raise ValueError("the first line of the verdict file was changed during the session")
    kept = head["unread"] if unread is None else unread.encode("utf-8")
    return b"".join((data[:head.start("n")], b"%d" % (int(head["n"]) + 1),
                     data[head.end("n"):head.start("unread")], kept, data[head.end("unread"):]))


def part_of(a, answer, served):
    others = ", ".join(" ".join(str(m).split()) for m in served)  # on one line: it goes into a heading
    name = ("whole" if a.part is None else a.part) + (" | served: " + others if others else "")
    block = "## Part %s\n\n%s\n" % (name, answer.rstrip("\r\n"))
    return block.encode("utf-8", "replace")


def replace(path, data):
    """The whole file or none of it: a write cut short would lose the earlier parts and the marks."""
    new = path.with_name(path.name + ".tmp")
    try:
        new.write_bytes(data)
        os.replace(new, path)
    finally:
        new.unlink(missing_ok=True)


def write_part(a, path, sha, model, block):
    if path:
        data = spent(path.read_bytes(), a.unread)  # read now: marks written during the session stay
        replace(path, data + (b"" if data.endswith(b"\n") else b"\n") + b"\n" + block)
        return path
    day = datetime.now(timezone.utc).strftime("%Y%m%d")
    path = Path(a.root, REVIEWS, "%s-%s-other-vendor-review.md" % (day, a.slug))
    first = "other-vendor review | model: %s | reviewed: %s | sessions: 1 | parts not read: %s\nspec: %s\n\n" % (
        model, sha, "none" if a.unread is None else a.unread, a.spec)
    data = first.encode("utf-8") + block
    path.parent.mkdir(parents=True, exist_ok=True)
    open(path, "xb").close()  # x: another run of the slug may have written its part since the check
    replace(path, data)
    return path


def session_files(home):
    return set(Path(home).glob("sessions/*/*/*/rollout-*.jsonl"))


def publish(a, price, log):
    line = json.dumps(price)
    print(line)
    if not a.out:
        return
    try:
        os.makedirs(a.out, exist_ok=True)
        Path(a.out, "price.json").write_bytes(line.encode("ascii") + b"\n")
        if log and os.path.isfile(log):
            shutil.copyfile(log, os.path.join(a.out, "calls.jsonl"))
    except OSError as exc:  # the price line is out already
        print("other-vendor: --out not written: %s" % exc, file=sys.stderr)


def adapter(root):
    """The head of the adapter's argv, a Python program of this checkout; refused when the project keeps none."""
    key = "other_vendor_adapter"
    try:
        path = project.read(str(root), (key,), out=lambda text: print(text, file=sys.stderr))[key]
    except project.Broken as exc:
        raise Stop(2, str(exc)) from exc
    if path is None:
        raise Stop(2, "%s is null: this project keeps no adapter for another vendor, no session was run" % key)
    if not Path(root, path).is_file():
        raise Stop(2, "%s: %s is not there, no session was run" % (key, path))
    return [sys.executable, "-B", str(Path(root, path))]  # called, never imported


def session(a, sha, model, path, head):
    """One session, its part and its price line."""
    argv = [*head, "session", *(w for word in a.exe for w in ("--exe", word)), "--home", a.home, "--model", model,
            "--effort", "medium", "--role-file", os.path.join(a.scratch, *ROLE.split("/"))]
    before, start = session_files(a.home), time.monotonic()
    code, out = run_adapter(argv, a.scratch)
    price = {"exit": code, "wall_s": round(time.monotonic() - start, 1), "model_asked": model, "verdict": None}
    doc, why = read_answer(code, out)
    if why:
        left = [str(p) for p in sorted(session_files(a.home) - before, key=lambda p: p.name)]
        failed = "session failed: exit %s: %s" % ("none" if code is None else code, why)
        publish(a, {**price, "error": why, "session_files": left}, None)
        try:
            if path:
                replace(path, spent(path.read_bytes()))
        except (OSError, ValueError) as exc:
            failed += "; not counted in the verdict file, count it by hand: %s" % exc
        raise Stop(4, failed, ["the session's file, if it ran: %s" % p for p in left])
    harness = doc.get("harness") or {}
    price.update({k: harness.get(k) for k in HARNESS}, models_recorded=sorted(doc.get("modelUsage") or {}),
                 denials=len(doc.get("permission_denials") or []))
    block = part_of(a, doc["result"], [m for m in price["models_recorded"] if m != model])
    try:
        path = write_part(a, path, sha, model, block)
    except (OSError, ValueError) as exc:
        kept = Path(a.scratch, "other-vendor-answer.md")
        publish(a, {**price, "error": "the part was not written: %s" % exc, "session_files": [harness.get("session_file")]},
                harness.get("log"))  # first: a full disk stops the next line too, and the answer is in that file
        kept.write_bytes(block)
        raise Stop(5, "the session ran, its part was not written: %s" % exc, ["the answer is kept at %s" % kept]) from exc
    publish(a, {**price, "verdict": path.relative_to(a.root).as_posix()}, harness.get("log"))


def review(a):
    # the adapter runs with the scratch folder as its cwd: a relative path would be read from there
    a.root, a.scratch, a.home = (os.path.abspath(p) for p in (a.root, a.scratch, a.home))
    check_words(a)
    task = check_task(a)
    check_places(a)
    model = model_of(a)
    sha = check_commit(a)
    path = check_verdict(a, sha, model)
    head = adapter(ROOT)  # the program beside this tool, not of --root; asked before a tree is built or a session spent
    ready(a, sha, task)
    session(a, sha, model, path, head)


def main(argv):
    try:
        review(parse(argv))
    except Stop as stop:
        for line in (str(stop), *stop.more):
            print("other-vendor: %s" % " ".join(line.splitlines()), file=sys.stderr)
        return stop.code
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
