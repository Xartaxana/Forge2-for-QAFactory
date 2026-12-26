# card: L-681YTF
"""The planned review of another vendor, launched one way (spec 20261227-other-vendor-command-spec): build a clean tree of
the reviewed commit, run one session of the exam's adapter in it, write the verdict file, print the price line.

python -B forge/tools/other_vendor.py --commit <rev> --spec <path> --task <file> --slug <slug> --scratch <folder>
--exe <word> [--exe <word> ...] --home <folder> [--input <file> ...] [--part <name>] [--unread <text>] [--model <id>]
[--out <folder>] [--root <checkout>]

Exit 0 a part was written; 2 a refused argument, nothing written; 3 the built tree is not clean or could not be built
(the scratch folder left and named); 4 the session failed."""
import argparse
import json
import os
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile
import time
import tomllib
from datetime import datetime, timezone
from pathlib import Path

import journal  # git_text: the one git runner that drops GIT_* (an inherited GIT_DIR would write into the hook's checkout)

ROOT = Path(__file__).resolve().parents[2]
ADAPTER = [sys.executable, "-B", str(ROOT / "measure" / "tools" / "codex_arm.py")]  # called, never imported
WAIT = 2000  # the adapter ends its own child at 1800 s
ROLE = ".claude/agents/critic.md"
REVIEWS = "forge/specs/reviews"
# bytes, not text: a later part keeps every earlier byte, whatever line ends or encoding the Lead's marks brought
HEAD = re.compile(rb"other-vendor review \| model: (?P<model>[^|\r\n]+) \| reviewed: (?P<sha>[0-9a-f]+) \| "
                  rb"sessions: (?P<n>\d+) \| parts not read: (?P<unread>[^\r\n]+)(?=\r?\n|\Z)")
HARNESS = ("serving", "responses", "calls", "effort", "usage", "limits")


class Stop(Exception):
    def __init__(self, code, why):
        super().__init__(why)
        self.code = code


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


def check_words(a):
    if not re.fullmatch(r"[a-z0-9]+(-[a-z0-9]+)*", a.slug) or len(a.slug) > 60:
        refuse("--slug", "not lower-case words joined by '-', at most 60 characters")
    for flag, value in (("--part", a.part), ("--unread", a.unread)):
        if value is not None and any(c in value for c in "\r\n|"):
            refuse(flag, "holds a newline or '|'")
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
    for name in ("task.md", "input"):
        if holds(name):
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
    if taken(a.scratch):
        refuse("--scratch", "exists and is not an empty folder")
    if inside(a.scratch, a.root):
        refuse("--scratch", "lies inside the root's work tree")
    if a.out and (taken(a.out) or inside(a.out, a.scratch)):
        refuse("--out", "is not an empty folder, or lies inside the scratch folder")
    if not os.path.isdir(a.home):
        refuse("--home", "not a folder")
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
    if not isinstance(model, str) or not model:
        refuse("--model", "none given, and .codex/agents/critic.toml has no readable model")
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
    if b"## Part " + a.part.encode("utf-8") in data.splitlines():
        refuse("--part", "the name is in the verdict file already")
    return found[0]


def git_or_stop(folder, *args):
    out, why = journal.git_text(str(folder), list(args), timeout=300)
    if out is None:
        raise Stop(3, "git %s: %s" % (" ".join(args[:1]), why))
    return out


def build(a, sha, task):
    os.makedirs(a.scratch, exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        tar = os.path.join(tmp, "tree.tar")
        # the person's autocrlf or eol would rewrite the reviewed bytes
        git_or_stop(a.root, "-c", "core.autocrlf=false", "-c", "core.eol=lf", "archive", "--format=tar", "-o", tar, sha)
        with tarfile.open(tar) as packed:
            packed.extractall(a.scratch, filter="data")
    Path(a.scratch, "task.md").write_bytes(task)
    for source in a.input:
        os.makedirs(os.path.join(a.scratch, "input"), exist_ok=True)
        shutil.copyfile(source, os.path.join(a.scratch, "input", os.path.basename(source)))
    for args in (["init", "-q"], ["config", "core.autocrlf", "false"], ["add", "-A", "-f"],
                 ["-c", "user.name=other-vendor", "-c", "user.email=other-vendor@localhost", "-c", "commit.gpgsign=false",
                  "commit", "-q", "-m", "the given"]):
        git_or_stop(a.scratch, *args)


def ready(a, sha, task):
    """Builds the given and checks it as the adapter will, before a session is spent on it."""
    try:
        build(a, sha, task)
        left = git_or_stop(a.scratch, "status", "--porcelain", "--ignored").splitlines()
    except (Stop, OSError, tarfile.TarError) as exc:
        raise Stop(3, "the tree could not be built, left at %s: %s" % (a.scratch, exc)) from exc
    if left:
        raise Stop(3, "the built tree is not clean, left at %s: %s" % (a.scratch, "; ".join(left[:5])))


def run_adapter(argv, cwd):
    """(exit code, stdout bytes), (None, b"") when the wait ran out."""
    env = {k: v for k, v in os.environ.items() if not k.upper().startswith("GIT_")}
    try:
        done = subprocess.run(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL, capture_output=True, timeout=WAIT)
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
    kept = head["unread"] if unread is None else unread.encode("utf-8")
    return b"".join((data[:head.start("n")], b"%d" % (int(head["n"]) + 1),
                     data[head.end("n"):head.start("unread")], kept, data[head.end("unread"):]))


def write_part(a, path, sha, model, answer):
    block = "## Part %s\n\n%s\n" % ("whole" if a.part is None else a.part, answer.rstrip("\r\n"))
    block = block.encode("utf-8", "replace")
    if path:
        data = spent(path.read_bytes(), a.unread)  # read now: marks written during the session stay
        data += (b"" if data.endswith(b"\n") else b"\n") + b"\n" + block
    else:
        day = datetime.now(timezone.utc).strftime("%Y%m%d")
        path = Path(a.root, REVIEWS, "%s-%s-other-vendor-review.md" % (day, a.slug))
        first = "other-vendor review | model: %s | reviewed: %s | sessions: 1 | parts not read: %s\nspec: %s\n\n" % (
            model, sha, "none" if a.unread is None else a.unread, a.spec)
        data = first.encode("utf-8") + block
        path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(data)
    return path


def publish(a, price, log):
    line = json.dumps(price)
    print(line)
    if a.out:
        os.makedirs(a.out, exist_ok=True)
        Path(a.out, "price.json").write_bytes(line.encode("ascii") + b"\n")
        if log and os.path.isfile(log):
            shutil.copyfile(log, os.path.join(a.out, "calls.jsonl"))


def session(a, sha, model, path):
    """One session, its part and its price line."""
    argv = [*ADAPTER, "session", *(w for word in a.exe for w in ("--exe", word)), "--home", a.home, "--model", model,
            "--effort", "medium", "--role-file", os.path.join(a.scratch, *ROLE.split("/"))]
    start = time.monotonic()
    code, out = run_adapter(argv, a.scratch)
    price = {"exit": code, "wall_s": round(time.monotonic() - start, 1), "model_asked": model, "verdict": None}
    doc, why = read_answer(code, out)
    if why:
        if path:
            path.write_bytes(spent(path.read_bytes()))
        publish(a, {**price, "error": why}, None)
        raise Stop(4, "session failed: exit %s: %s" % ("none" if code is None else code, why))
    path = write_part(a, path, sha, model, doc["result"])
    harness = doc.get("harness") or {}
    price.update({k: harness.get(k) for k in HARNESS}, verdict=path.relative_to(a.root).as_posix(),
                 models_recorded=sorted(doc.get("modelUsage") or {}), denials=len(doc.get("permission_denials") or []))
    publish(a, price, harness.get("log"))


def review(a):
    # the adapter runs with the scratch folder as its cwd: a relative path would be read from there
    a.root, a.scratch, a.home = (os.path.abspath(p) for p in (a.root, a.scratch, a.home))
    check_words(a)
    sha = check_commit(a)
    task = check_task(a)
    check_places(a)
    model = model_of(a)
    path = check_verdict(a, sha, model)
    ready(a, sha, task)
    session(a, sha, model, path)


def main(argv):
    try:
        review(parse(argv))
    except Stop as stop:
        print("other-vendor: %s" % " ".join(str(stop).splitlines()), file=sys.stderr)
        return stop.code
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
