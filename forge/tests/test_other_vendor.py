# card: L-681YTF
"""The command of the other-vendor review; expected values: spec 20261227-other-vendor-command-spec (steps 1 to 5, the
verdict file, the price, the refusals, the children, the exits). No vendor's program runs: a stand-in replaces the adapter.

Not applicable: diff.relative and submodule rows of the git-child battery (the tool runs no diff, reads no submodule)."""
import json
import shutil
import sys
from datetime import datetime, timezone
from pathlib import Path

import helpers
import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
import journal
import other_vendor as ov

SPEC = "forge/specs/x-spec.md"
PRICE = {"exit", "wall_s", "model_asked", "verdict"}
HARNESS = {"serving", "responses", "calls", "effort", "usage", "limits", "models_recorded", "denials"}


def git(folder, *args):
    out, why = journal.git_text(str(folder), ["-c", "user.name=t", "-c", "user.email=t@t", *args])
    assert out is not None, why
    return out.strip()


def commit(tree, files):
    for name, text in files.items():
        (tree / name).parent.mkdir(parents=True, exist_ok=True)
        (tree / name).write_bytes(text.encode("utf-8"))
    git(tree, "add", "-A", "-f")
    git(tree, "commit", "-qm", "t")
    return git(tree, "rev-parse", "HEAD")


@pytest.fixture(scope="module")
def template(tmp_path_factory):
    """(the root checkout, its commit), built once: a git process costs the file its ten seconds."""
    root = tmp_path_factory.mktemp("template")
    git(root, "init", "-q", "--template=")
    git(root, "config", "core.autocrlf", "false")
    return root, commit(root, {"CLAUDE.md": "RULES\n", ov.ROLE: "---\nx: y\n---\nROLE\n", SPEC: "SPEC é\n",
                               ".codex/agents/critic.toml": 'model = "m-1"\n', ".gitignore": "task.md\ninput/\n"})


class World:
    def __init__(self, template, base, patch):
        base = base / "a b é"  # spaces and non-ASCII in every path
        self.root, self.base, self.patch, self.calls = base / "root", base, patch, []
        self.sha = template[1]
        shutil.copytree(template[0], self.root)
        self.task, self.input, self.home = base / "my task.md", base / "diff é.txt", base / "home"
        self.task.write_bytes(("review " + SPEC + "\r\n").encode())
        self.input.write_bytes(b"diff\n")
        self.home.mkdir()
        self.scratch, self.out, self.reviews = base / "scratch", base / "out", self.root / ov.REVIEWS
        self.own = base / "own"  # the tool's checkout: an invented data file names an invented adapter
        for rel, text in {**helpers.data_file(other_vendor_adapter="scales/adapter.py"), "scales/adapter.py": ""}.items():
            put(self.own / rel, text.encode())
        patch.setattr(ov, "ROOT", self.own)
        self.reply = (0, json.dumps({"result": "found é\n\n", "harness": {}}).encode())

    def no_tree(self):
        """For a row about what follows the session: the tree is test_tree_argv's, a build is six git processes."""
        self.patch.setattr(ov, "ready", lambda a, sha, task: self.scratch.mkdir(exist_ok=True))

    def stand_in(self):
        self.patch.setattr(ov, "run_adapter", lambda argv, cwd: self.calls.append((argv, cwd)) or self.reply)

    def run(self, *more, **flags):
        given = {"commit": self.sha, "spec": SPEC, "task": self.task, "slug": "x", "scratch": self.scratch,
                 "home": self.home, "root": self.root, "exe": sys.executable, **flags}
        argv = [w for k, v in given.items() if v is not None for w in ("--" + k, str(v))]
        return ov.main(argv + [str(w) for w in more])

    def fresh(self):
        shutil.rmtree(self.scratch, onexc=lambda f, p, e: (Path(p).chmod(0o700), f(p)))  # git's read-only objects

    def verdicts(self):
        return sorted(self.reviews.glob("*.md"))


@pytest.fixture
def world(template, tmp_path, monkeypatch):
    return World(template, tmp_path, monkeypatch)


def head(world, sessions, unread, model="m-1"):
    return ("other-vendor review | model: %s | reviewed: %s | sessions: %d | parts not read: %s\nspec: %s\n\n"
            % (model, world.sha, sessions, unread, SPEC)).encode("utf-8")


def test_tree_argv_and_git_environment(world):
    other = world.base / "other"
    other.mkdir()
    git(other, "init", "-q")
    before = commit(other, {"f": "1\n"})
    git(world.root, "config", "--unset", "core.autocrlf")  # so the person's own setting counts
    (world.base / ".gitconfig").write_text("[core]\n\tautocrlf = true\n")
    for name, value in (("HOME", world.base), ("GIT_DIR", other / ".git"), ("GIT_WORK_TREE", other),
                        ("GIT_LITERAL_PATHSPECS", "1")):
        world.patch.setenv(name, str(value))
    world.stand_in()
    world.patch.chdir(world.base)  # the adapter's cwd is another folder: it must get absolute paths
    assert world.run("--exe=-x y", "--model", "m-2", input=world.input, model="m-9", scratch="scratch", home="home") == 0
    scratch = world.scratch
    assert (scratch / "task.md").read_bytes() == world.task.read_bytes()
    assert (scratch / "input" / world.input.name).read_bytes() == b"diff\n"
    assert (scratch / SPEC).read_bytes() == "SPEC é\n".encode()  # the commit's bytes under the person's autocrlf
    assert (scratch / ".git").is_dir() and git(scratch, "status", "--porcelain", "--ignored") == ""
    assert {"task.md", "CLAUDE.md"} <= set(git(scratch, "ls-files").splitlines())
    assert git(other, "rev-parse", "HEAD") == before and git(other, "status", "--porcelain") == ""
    role = str(scratch / ".claude" / "agents" / "critic.md")
    assert world.calls == [([*ov.adapter(ov.ROOT), "session", "--exe", sys.executable, "--exe", "-x y", "--home", str(world.home),
                             "--model", "m-2", "--effort", "medium", "--role-file", role], str(scratch))]


@pytest.mark.parametrize("breaks", [False, True])
def test_a_tree_that_is_not_clean_or_not_built_spends_no_session(world, capsys, breaks):
    build = ov.build

    def stray(a, sha, task):
        build(a, sha, task)
        (world.scratch / "stray").write_text("x")
        if breaks:
            raise OSError("disk full")

    world.patch.setattr(ov, "build", stray)
    world.stand_in()
    assert world.run() == 3
    assert str(world.scratch) in capsys.readouterr().err and world.scratch.is_dir()
    assert world.calls == [] and world.verdicts() == []


def test_later_parts_keep_the_marks_and_the_first_date(world):
    class Clock:
        day = 1

        @classmethod
        def now(cls, zone=None):
            return datetime(2030, 1, cls.day if zone is timezone.utc else 9, tzinfo=zone)

    world.patch.setattr(ov, "datetime", Clock)
    world.no_tree()
    world.stand_in()
    assert world.run(commit=world.sha[:8]) == 0
    Clock.day = 2
    [verdict] = world.verdicts()
    assert verdict.name == "20300101-x-other-vendor-review.md"
    first = head(world, 1, "none") + "## Part whole\n\nfound é\n".encode()
    assert verdict.read_bytes() == first
    marked = first.replace(b"\n", b"\r\n") + b"1. real \xff"  # a hand mark: CRLF, not UTF-8, no last newline
    verdict.write_bytes(marked)
    name = "p" * 80
    world.fresh()
    assert world.run(part=name) == 0
    second = marked.replace(b"sessions: 1", b"sessions: 2") + ("\n\n## Part %s\n\nfound é\n" % name).encode()
    assert verdict.read_bytes() == second
    world.fresh()
    assert world.run(part='{"$x"}', unread='money "core" $é') == 0
    assert verdict.read_bytes() == second.replace(b"sessions: 2", b"sessions: 3").replace(
        b"read: none", 'read: money "core" $é'.encode()) + '\n## Part {"$x"}\n\nfound é\n'.encode()


@pytest.mark.parametrize("reply", [(7, b'{"error":{"why":"two\\nlines"}}'), (0, b"not json"), (0, b"{}"), None])
def test_a_failed_session_is_spent_and_writes_no_part(world, capsys, reply):
    world.no_tree()
    if reply is None:  # the wait ran out, on a real child
        world.patch.setattr(ov, "adapter", lambda root: [sys.executable, "-c", "import time; time.sleep(20)"])
        world.patch.setattr(ov, "WAIT", 0.2)
    else:
        world.stand_in()
        world.reply = reply
    assert world.run(out=world.out) == 4
    said = capsys.readouterr()
    assert said.err.startswith("other-vendor: session failed: exit ") and said.err.count("\n") == 1
    assert set(json.loads(said.out)) == PRICE | {"error", "session_files"} and world.verdicts() == []
    world.reviews.mkdir(parents=True)
    verdict = world.reviews / "20260101-x-other-vendor-review.md"
    verdict.write_bytes(head(world, 1, "none") + b"## Part whole\n\nA\n")
    world.fresh()
    assert world.run(part="two", unread="rest") == 4
    assert verdict.read_bytes() == head(world, 2, "none") + b"## Part whole\n\nA\n"


@pytest.mark.parametrize("later", [False, True])
def test_an_answer_that_cannot_be_written_is_kept(world, capsys, later):
    """Another run writes the slug's file, or the Lead breaks its first line, while the session runs."""
    world.no_tree()
    name = datetime.now(timezone.utc).strftime("%Y%m%d") if not later else "20260101"
    if later:
        verdict(world)

    def session(argv, cwd):
        put(world.reviews / (name + "-x-other-vendor-review.md"), b"theirs\n")
        return world.reply

    world.patch.setattr(ov, "run_adapter", session)
    assert world.run(part="two") == 5
    kept = world.scratch / "other-vendor-answer.md"
    assert kept.read_bytes() == "## Part two\n\nfound é\n".encode() and str(kept) in capsys.readouterr().err
    assert [p.read_bytes() for p in world.verdicts()] == [b"theirs\n"]


@pytest.mark.parametrize("later", [False, True])
def test_a_write_cut_short_leaves_no_half_answer(world, capsys, later):
    """The new bytes cannot take the verdict's place: it keeps what it had, and a failed session's count is owed by hand."""
    def full(source, target):
        raise OSError("disk full")

    world.no_tree()
    world.stand_in()
    world.patch.setattr(ov.os, "replace", full)
    if later:
        verdict(world)
    before = [p.read_bytes() for p in world.verdicts()] or [b""]
    world.reply = (0, json.dumps({"result": "A", "harness": {"session_file": "S"}}).encode())
    assert world.run(part="two") == 5
    price = json.loads(capsys.readouterr().out)
    assert price["verdict"] is None and "disk full" in price["error"] and price["session_files"] == ["S"]
    world.fresh()
    world.reply = (7, b"{}")
    assert world.run(part="two") == (4 if later else 2)  # an empty first file is refused, not added to
    assert ("count it by hand" in capsys.readouterr().err) is later
    assert [p.read_bytes() for p in world.reviews.iterdir()] == before


def test_the_tree_holds_the_commit_bytes_whatever_gitattributes_says(world):
    git(world.root, "config", "filter.up.smudge", "tr a-z A-Z")
    files = {"subst": "$Format:%H$\n", "id": "$Id$\n", ".gitattributes": SPEC + " export-ignore\nsubst export-subst\n"
             "* text eol=crlf ident filter=up working-tree-encoding=UTF-16\n"}
    info = put(world.root / ".git/info/attributes", b"* -text -filter -ident -working-tree-encoding\n")
    sha = commit(world.root, files)
    info.unlink()
    world.stand_in()
    assert world.run(commit=sha) == 0
    assert all((world.scratch / n).read_bytes() == t.encode() for n, t in {**files, SPEC: "SPEC é\n"}.items())


def test_a_shallow_root_gives_any_commit_it_holds_and_a_link_as_its_text(world):
    git(world.root, "update-index", "--add", "--cacheinfo", "120000,%s,link" % git(world.root, "rev-parse", "HEAD:CLAUDE.md"))
    sha = git(world.root, "commit-tree", git(world.root, "write-tree"), "-m", "no branch names it")
    put(world.root / ".git/shallow", sha.encode() + b"\n")
    world.stand_in()
    assert world.run(commit=sha) == 0 and (world.scratch / "link").read_bytes() == b"RULES\n" and not (world.scratch / "link").is_symlink()


def test_a_part_names_the_other_models_the_record_served(world):
    world.no_tree()
    world.stand_in()
    world.reply = (0, json.dumps({"result": "A", "modelUsage": {"m-1": {}, "m\n2": {}}}).encode())
    assert world.run() == 0 and world.run(part="two") == 0
    assert all(b"## Part %s | served: m 2\n\nA\n" % n in world.verdicts()[0].read_bytes() for n in (b"whole", b"two"))


def put(path, data=b"x"):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(data)
    return path


def verdict(w, data=None, date="20260101"):
    put(w.reviews / (date + "-x-other-vendor-review.md"), data or head(w, 1, "none") + b"## Part whole\n\nA\n")


REFUSALS = {
    "no commit": ("--commit", lambda w: {"commit": "nope"}),
    "empty spec": ("--spec", lambda w: {"spec": ""}),
    "spec not at the commit": ("--spec", lambda w: {"spec": "forge/no.md"}),
    "task without the spec path": ("--spec", lambda w: put(w.task, b"review it") and {}),
    "no task": ("--task", lambda w: {"task": w.base / "none"}),
    "task not UTF-8": ("--task", lambda w: put(w.task, b"\xff") and {}),
    "blank task": ("--task", lambda w: put(w.task, b" \n") and {}),
    "no critic file": ("--commit", lambda w: (w.root / ov.ROLE).unlink() or {"commit": commit(w.root, {})}),
    "a task.md": ("--commit", lambda w: {"commit": commit(w.root, {"task.md": "t"})}),
    "a Task.md": ("--commit", lambda w: {"commit": commit(w.root, {"Task.md": "t"})}),
    "root a subfolder": ("--root", lambda w: {"root": w.root / "forge"}),
    "out in the home": ("--out", lambda w: {"out": w.home / "o"}),
    "model with a bar": ("--model", lambda w: {"model": "a|b"}),
    "blank part": ("--part", lambda w: {"part": " "}),
    "an input": ("--commit", lambda w: {"commit": commit(w.root, {"input/a": "t"})}),
    "slug form": ("--slug", lambda w: {"slug": "a_B"}),
    "slug long": ("--slug", lambda w: {"slug": "a" * 61}),
    "scratch full": ("--scratch", lambda w: put(w.scratch / "f") and {}),
    "scratch a file": ("--scratch", lambda w: {"scratch": w.task}),
    "scratch in the root": ("--scratch", lambda w: {"scratch": w.root / "s"}),
    "out full": ("--out", lambda w: put(w.out / "f") and {"out": w.out}),
    "out in the scratch": ("--out", lambda w: {"out": w.scratch / "o"}),
    "no home": ("--home", lambda w: {"home": w.base / "none"}),
    "no exe": ("--exe", lambda w: {"exe": None}),
    "input absent": ("--input", lambda w: {"input": w.base / "none"}),
    "one base name": ("--input", lambda w: {"input": w.input, "extra": ["--input", put(w.base / "d" / w.input.name)]}),
    "a wildcard expanded": ("unrecognized", lambda w: {"input": w.input, "extra": [w.task]}),
    "no model": ("--model", lambda w: put(w.root / ".codex/agents/critic.toml", b"name = 1\n") and {}),
    "empty model": ("--model", lambda w: {"model": ""}),
    "part with a newline": ("--part", lambda w: {"part": "a\nb"}),
    "unread with a bar": ("--unread", lambda w: {"unread": "a|b"}),
    "part long": ("--part", lambda w: {"part": "p" * 81}),
    "later part unnamed": ("--part", lambda w: verdict(w) or {}),
    "first line broken": ("--slug", lambda w: verdict(w, b"hello\n") or {"part": "two"}),
    "other commit": ("--commit", lambda w: verdict(w) or {"part": "two", "commit": commit(w.root, {"g": "1"})}),
    "other model": ("--model", lambda w: verdict(w) or {"part": "two", "model": "m-2"}),
    "part twice": ("--part", lambda w: verdict(w) or {"part": "whole"}),
    "part and served": ("--part", lambda w: verdict(w, head(w, 1, "none") + b"## Part p | served: m\n") or {"part": "p"}),
    "two files": ("--slug", lambda w: verdict(w) or verdict(w, date="20260102") or {"part": "two"}),
}


@pytest.mark.parametrize("row", REFUSALS)
def test_a_refused_argument_writes_nothing(world, capsys, row):
    named, prepare = REFUSALS[row]
    flags = prepare(world)
    extra = flags.pop("extra", [])

    def state():
        return [sorted((str(p), p.is_file() and p.read_bytes()) for p in f.rglob("*")) + [f.exists()]
                for f in (world.scratch, world.out, world.reviews)]

    world.stand_in()
    before = state()
    assert world.run(*extra, **flags) == 2
    err = capsys.readouterr().err
    assert named in err and err.count("\n") == 1, err
    assert state() == before and world.calls == []
