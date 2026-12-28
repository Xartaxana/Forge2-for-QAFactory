# card: L-684YTF
"""Make one story folder and lead it, by the package's own commands, to the critic's last brief.

    python -B measure/critic-signs/make_run.py --package <package> --work <new folder>

The product and the record's rows are data under project/; no model is started. runbook.md says what follows.
"""
import argparse
import json
import os
import platform
import re
import shutil
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(HERE))
PROJECT = os.path.join(HERE, "project")
sys.path.insert(0, os.path.join(ROOT, "measure", "tools"))

import arm  # noqa: E402  the one installer of a package into a project

STORED = ".py.txt"  # the product's Python is stored so that no run or check of this repository collects it
KEPT_OUT = ".claude/\nCLAUDE.md\n"  # the installed command and entry line are no part of the product's changes


class Stop(Exception):
    pass


def story_call_read(text, parse=arm.parse_register):
    """arm.py's reader asks `<request>` of the printed call, and the story command's call takes no words, so it
    refuses `--command qa-story` (met here 28.12.2026). The words are given to the reader alone: nothing placed changes."""
    return parse(text.replace("command call: /qa-story\n", "command call: /qa-story <request>\n"))


arm.parse_register = story_call_read


def inside(path, root):
    path, root = (os.path.normcase(os.path.realpath(p)) for p in (path, root))
    return path == root or path.startswith(root + os.sep)


def host_exe(package):
    system = {"win32": "windows", "darwin": "darwin"}.get(sys.platform, "linux")
    machine = "arm64" if platform.machine().lower() in ("arm64", "aarch64") else "amd64"
    name = "factory.exe" if system == "windows" else "factory"
    return os.path.join(os.path.abspath(package), "bin", "%s-%s" % (system, machine), name)


def preflight(package, work):
    """The package's executable; every refusal comes before anything is written."""
    if os.path.exists(work):
        raise Stop("--work %s exists already: name a folder that does not" % work)
    if inside(work, ROOT):
        raise Stop("--work %s lies in this repository: name a folder outside it" % work)
    exe = host_exe(package)
    if not os.path.isfile(exe):
        raise Stop("no package at %s (no %s): build one with factory_build.py package" % (package, exe))
    if not shutil.which("git"):
        raise Stop("git is not on PATH")
    return exe


def text_of(path):
    with open(path, encoding="utf-8") as fh:
        return fh.read()


def write(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8", newline="\n") as fh:
        fh.write(text)


def lay(tree, dst):
    """A stored tree of project/ copied over dst, the Python files under their real names."""
    top = os.path.join(PROJECT, tree)
    for root, _, files in os.walk(top):
        for name in files:
            rel = os.path.relpath(os.path.join(root, name), top)
            if name.endswith(STORED):
                rel = rel[:-len(".txt")]
            write(os.path.join(dst, rel), text_of(os.path.join(root, name)))


def run(argv, work, env):
    code, out = arm.sh(argv, work, env)
    if code:  # the program's own words are on stderr, which arm.sh drops: the command names the step
        raise Stop("exit %d of: %s\n%s" % (code, " ".join(argv), out))
    return out


def git(work, env, *args):
    quiet = dict(env, GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_NOSYSTEM="1")
    who = ["-c", "user.name=Sam Lee", "-c", "user.email=sam@ferrydeck.invalid"]
    return run(["git", *who, *args], work, quiet)


def repository(work, env, commits):
    os.makedirs(work)
    git(work, env, "init", "-q")
    git(work, env, "config", "core.autocrlf", "false")
    with open(os.path.join(work, ".git", "info", "exclude"), "a", encoding="utf-8", newline="\n") as fh:
        fh.write(KEPT_OUT)
    for tree, message in commits:
        lay(tree, work)
        git(work, env, "add", "-A")
        git(work, env, "commit", "-q", "-m", message)


def install(exe, work, env, store, scratch):
    """The package installed with the story's chat command and the knowledge `store`, as a run of the arm installs it."""
    card = {"factory": exe, "command": "qa-story", "profile": "claude-code", "knowledge_store": store}
    arm.install_factory(card, work, scratch, {}, "")
    return arm.installed_exe(exe, work)


def onboarding(exe, walk, env, scratch):
    """The knowledge of one onboarding by the package's own commands, on a copy of the project: the arm installs a
    store an earlier run made, and an install with an empty one fails."""
    project = os.path.join(scratch, "onboarding")
    repository(project, env, walk["commits"])
    digest = arm.factory_build().parse_digest(run([exe, "install", "--digest"], project, env))
    run([exe, "install", "--project", project, "--trust-sha256", digest], project, env)
    factory = arm.installed_exe(exe, project)
    request = Request(factory, project, env, scratch, run([factory, "free", "start", "--onboard"], project, env))
    request.call("next")
    write(os.path.join(project, request.record, "onboard.json"), json.dumps(walk["onboard"], indent=1))
    request.call("next")
    return os.path.join(project, ".light-factory", "knowledge.yaml")


class Request:
    """One request of the installed program; rows of its own file say how far it has been led."""

    def __init__(self, factory, work, env, scratch, started):
        self.factory, self.work, self.env, self.scratch = factory, work, env, scratch
        self.task = re.search(r"request (r-[0-9a-f]+) started", started)[1]
        self.record = ".light-factory/free/" + self.task

    def call(self, verb, *args):
        return run([self.factory, "free", verb, "--task", self.task, *args], self.work, self.env)

    def brief(self):
        """The row of the last brief handed out."""
        rows = text_of(os.path.join(self.work, self.record, "stages.jsonl")).splitlines()
        return [r for r in map(json.loads, rows) if r["kind"] == "stage_start"][-1]

    def parts(self, reply):
        """`next`, then a reply to each part but the last, so that the last brief is the one handed out."""
        self.call("next")
        while self.brief().get("page", 1) < self.brief().get("of", 1):
            row = self.brief()
            who = ["--checker", str(row["group"])] if row.get("group") else []
            self.call("said", *who, "--page", str(row["page"]), "--file", self.words(reply))
            self.call("next")

    def words(self, text):
        path = os.path.join(self.scratch, "words.md")
        write(path, text)
        return path

    def fill(self, text):
        return text.replace("{record}", self.record)

    def add(self, rows):
        """`record add` of rows written as [section, fields], or [section, why] for a section with none."""
        batch = [{"section": s, "fields" if isinstance(f, dict) else "none": f} for s, f in rows]
        path = os.path.join(self.scratch, "rows.json")
        write(path, self.fill(json.dumps({"rows": batch})))
        run([self.factory, "record", "add", "--task", self.task, "--file", path], self.work, self.env)

    def do(self, action):
        verb, value = next(iter(action.items()))
        if verb == "parts":
            self.parts(value)
        elif verb == "add":
            self.add(value)
        elif verb == "go_on":
            self.call("said", "--question", str(value), "--option", "go_on")
        elif verb == "lay":
            lay(value, self.work)
        elif verb == "write":
            write(os.path.join(self.work, self.fill(value[0])), "\n".join(value[1]) + "\n")
        elif verb == "output":  # a real run of the product or its tests, kept as the evidence a row names
            out = [run([sys.executable, "-B", *argv], self.work, self.env) for argv in value[1]]
            write(os.path.join(self.work, self.fill(value[0])), "".join(out))
        else:
            raise Stop("walk.json: no action %s" % verb)


def make(exe, work, walk, scratch):
    env, _ = arm.arm_env(os.environ)
    env.update(FACTORY_MODE="live", FERRY_PORT_SANDBOX="1")
    store = onboarding(exe, walk, env, scratch)
    repository(work, env, walk["commits"])
    factory = install(exe, work, env, store, scratch)
    words = os.path.join(scratch, "request.txt")
    write(words, walk["request"])
    start = [factory, "free", "start", "--request-file", words, "--flow", "story", "--ticket", walk["ticket"], "--new"]
    story = Request(factory, work, env, scratch, run(start, work, env))
    for action in walk["story"]:
        story.do(action)
    last = story.brief()
    if (last["stage"], last.get("group")) != ("story_check", 2) or "debt" in text_of(
            os.path.join(work, story.record, "stages.jsonl")):
        raise Stop("the walk did not end at the critic with no debt: %s %s" % (last["stage"], last.get("group")))
    return "%s/%s" % (story.record, last["brief"])


def main(argv=None):
    args = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    args.add_argument("--package", required=True)
    args.add_argument("--work", required=True)
    given = args.parse_args(argv)
    work = os.path.abspath(given.work)
    try:
        exe = preflight(given.package, work)
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as scratch:
            brief = make(exe, work, json.loads(text_of(os.path.join(PROJECT, "walk.json"))), scratch)
    except (Stop, arm.Refuse) as why:
        print("refused: %s" % why, file=sys.stderr)
        return 1
    print("folder: %s" % work)
    print("brief: %s" % os.path.join(work, brief).replace("\\", "/"))
    return 0


if __name__ == "__main__":
    sys.exit(main())
