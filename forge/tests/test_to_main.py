# card: L-709CWD
"""to_main.py on a bare origin, a main checkout and a stand-in gh; no network. Expected values: section 3 and the exit table
of forge/specs/20261229-land-command-draft.md, never a run of the code."""
import itertools
import json
import os
import subprocess
import sys
import types

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "tools"))
to_main = __import__("to_main")

KNOWN = {}  # what git answered since the last change
GREEN = {"name": "all-green", "status": "completed", "conclusion": "success", "html_url": "u"}


def sh(cwd, *args, text=""):
    KNOWN.clear()
    done = subprocess.run(["git", "-C", str(cwd)] + list(args), check=True, capture_output=True, input=text.encode())
    return done.stdout.decode().strip()


class World:
    """One for the file, a branch per row and per story. Git answers a question of to_main.py again from KNOWN until the test or a
    push changes something: a process costs up to 100 ms on Windows, and forty rows ask the same."""

    def __init__(self, tmp, mp):
        for k in [k for k in os.environ if k.startswith("GIT_")]:
            mp.delenv(k)
        self.tmp, self.bare, self.root, self.hooks, self.clock = tmp, tmp / "o.git", tmp / "main", tmp / "hooks", itertools.count()
        sh(tmp, "init", "-q", "--bare", "-b", "main", "o.git")
        sh(tmp, "init", "-q", "-b", "main", "main")
        # no upkeep: git would pack the refs that tip() reads as files
        own = '[user]\nname = t\nemail = t@t\n[core]\nautocrlf = false\nhooksPath = "%s"\n[maintenance]\nauto = false\n[gc]\nauto = 0\n' % self.hooks.as_posix()
        for path, more in ((self.bare / "config", ""), (self.root / ".git" / "config", (
                '[url "%s"]\ninsteadOf = https://github.com/acme/shop.git\n[remote "origin"]\nurl = https://github.com/acme/shop.git\n'
                "fetch = +refs/heads/*:refs/remotes/origin/*\n") % self.bare.as_posix())):
            with open(path, "a") as fh:
                fh.write(own + more)
        self.commit("a.py", "main", None)
        sh(self.root, "reset", "-q", "--hard")
        sh(self.root, "push", "-q", "origin", "main")
        (self.root / "logs" / "journal").mkdir(parents=True)
        self.journal = self.root / "logs" / "journal" / "s1.jsonl"
        real, rc = to_main.child.run_child, to_main.journal.git_rc
        mp.setattr(to_main.child, "run_child", lambda argv, env, text, cap, err: self.gh(argv[1:], text) if argv[0] == "gh"
                   else (KNOWN.clear(), self.calls.append(argv[3:]), real(argv, env, text, cap, err))[2])

        def git_rc(root, args, *a, **kw):
            key = (str(root), *args)
            if key not in KNOWN:
                KNOWN[key] = rc(root, args, *a, **kw)
            return KNOWN[key]

        mp.setattr(to_main.journal, "git_rc", git_rc)
        mp.setattr(to_main, "ROOT", str(self.root))
        mp.setattr(to_main, "POLL_S", 0)
        mp.setattr(to_main, "time", types.SimpleNamespace(monotonic=lambda: next(self.clock), sleep=lambda s: None))

    def reset(self, head):
        self.head, self.calls, self.rows, self.drafts, self.pr, self.runs = head, [], [], [], {}, []
        self.protection, self.merge_exit, self.merges, self.on = {"strict": False, "contexts": ["all-green"]}, 0, True, {}

    def tip(self, branch, where=None):
        """Read from the file: no process, and nothing changed."""
        path = (where or self.root / ".git") / "refs" / "heads" / branch
        return path.read_text().strip() if path.exists() else ""

    def commit(self, path, branch, base="main", text="x"):
        """One commit of one file by one process, no checkout."""
        start = self.tip(branch) or base and (self.tip(base) or sh(self.root, "rev-parse", base))
        sh(self.root, "fast-import", "--quiet", text="commit refs/heads/%s\ncommitter t <t@t> %d +0000\ndata %d\nadd %s\n%sM 100644 inline %s\ndata %d\n%s\n" % (
            branch, 1766966400 + next(self.clock), len(path) + 4, path, "from %s\n" % start if start else "", path, len(text), text))
        return self.tip(branch)

    def merged(self, branch, other):
        sh(self.root, "checkout", "-q", branch)
        sh(self.root, "merge", "-q", "--no-ff", "-m", "join", other)
        sh(self.root, "checkout", "-q", "main")

    def story(self, task, base="main"):
        """An accepted task in a linked worktree of its own, and a stand-in that shows nothing yet."""
        self.tree, self.branch = self.tmp / task, "w/" + task
        self.reset(self.task(task, base))
        sh(self.root, "worktree", "add", "-q", str(self.tree), self.branch)
        return self.head

    def note(self, task, event, **fields):
        line = dict(fields, task=task, event=event, ts="2026-12-29T00:00:00.%06dZ" % next(self.clock))
        with open(self.journal, "a") as fh:
            fh.write(json.dumps(line) + "\n")

    def elsewhere(self, task, event):
        """A line of another session's journal, in origin's main and not in this checkout."""
        line = {"task": task, "event": event, "ts": "2026-12-29T00:00:00.%06dZ" % next(self.clock)}
        self.commit("logs/journal/s-%s.jsonl" % task, "news", text=json.dumps(line))
        sh(self.root, "push", "-q", "origin", "news:main")

    def accepted(self, task, head):
        self.note(task, "prepare", role="builder", work="L-7")
        self.note(task, "dispatch", note="role:builder x")
        self.note(task, "accept", head=head)

    def task(self, task, base="main"):
        head = self.commit(task + ".py", "w/" + task, base)
        self.accepted(task, head)
        return head

    def on_origin(self, ref):
        return self.tip(ref, self.bare)

    def move(self, ref, parents, tree):
        sha = sh(self.bare, "commit-tree", tree + "^{tree}", "-m", "host", *[x for p in parents for x in ("-p", p)])
        sh(self.bare, "update-ref", "refs/heads/" + ref, sha)

    def host_merge(self):
        self.move("main", [self.on_origin("main"), self.head], self.head)
        self.pr["state"] = "MERGED"

    def gh(self, args, text):
        self.calls.append(args)
        what = "protection" if args[-1].endswith("status_checks") else "runs" if args[0] == "api" else args[1]
        if what in self.on:
            self.on[what]()
        if what == "create":
            return 0, b"https://github.com/acme/shop/pull/7\n", False
        if what == "merge":
            self.said = text
            if self.merges:
                self.host_merge()
            return self.merge_exit, b"host words", False
        view = self.pr if isinstance(self.pr, tuple) else dict({"state": "OPEN", "isDraft": False, "headRefOid": self.head, "baseRefName": "main", "mergeable": "MERGEABLE", "title": "T"}, **self.pr)
        got = {"list": self.rows if "--head" in args else self.drafts, "view": view, "protection": self.protection, "runs": self.runs}[what]
        if isinstance(got, tuple):
            return got[0], got[1].encode(), False
        out = "\n".join(map(json.dumps, got)) if what == "runs" else json.dumps(got)
        return 0, out.encode(), False

    def run(self, branch=None):
        code = to_main.main([branch or self.branch, "--wait", "1"])
        return code, self.capsys.readouterr().out

    def did(self, *head):
        return [c for c in self.calls if c[:len(head)] == list(head)]


@pytest.fixture(scope="module")
def world(tmp_path_factory):
    with pytest.MonkeyPatch.context() as mp:
        yield World(tmp_path_factory.mktemp("w"), mp)


@pytest.fixture
def w(world, capsys):
    world.capsys = capsys
    return world


def row(number=7, state="OPEN", draft=False, head="x", **more):
    return dict({"number": number, "state": state, "isDraft": draft, "headRefOid": head, "isCrossRepository": False, "title": "D"}, **more)


def run_of(name="all-green", conclusion="success", status="completed"):
    return dict(GREEN, name=name, conclusion=conclusion, status=status)


def test_what_never_merges(w, monkeypatch):
    one = w.story("t-1")
    w.task("t-12")
    w.commit("forge/specs/note.md", "w/t-12")
    w.commit("b.py", "main")
    sh(w.root, "reset", "-q", "--hard")
    sh(w.root, "push", "-q", "origin", "main")
    w.merged("w/t-12", "main")
    w.task("t-7")
    w.task("t-6")
    w.commit("t-10.py", "w/t-9")
    w.note("t-9", "dispatch", note="role:builder x")
    w.note("t-9", "return")
    w.task("t-8")
    w.task("t-11", "w/t-9")
    w.task("t-4")
    w.note("t-4", "reject")
    w.task("t-13")
    w.commit("late.py", "w/t-13")
    w.commit("c.py", "w/t-3")

    def refs():
        return {p: p.read_text() for p in (w.bare / "refs").rglob("*") if p.is_file()}

    def check(name, code, word, branch="w/t-1", early=False, **host):
        w.reset(w.tip(branch))
        for k, v in host.items():
            setattr(w, k, v)
        before = refs()
        got, out = w.run(branch)
        assert (got, word in out, w.did("pr", "merge")) == (code, True, []), "%s: %s %s" % (name, got, out)
        if early:
            assert (w.did("push"), w.did("pr", "create"), refs()) == ([], [], before), name
        return out

    check("draft at the start", 2, "held", early=True, rows=[row(draft=True)])
    check("another draft in the span", 2, "held", early=True, drafts=[row(9, draft=True, head=one)])
    check("a full list", 2, "may be unseen", early=True, drafts=[row(n) for n in range(100, 1100)])
    check("not a w/ branch", 2, "no w/ branch", "main", early=True)
    for wait in ("0", "3601"):
        assert to_main.main(["w/t-1", "--wait", wait]) == 2 and "outside 1..3600" in w.capsys.readouterr().out
    check("closed", 2, "closed", early=True, rows=[row(state="CLOSED")])
    with monkeypatch.context() as m:
        m.setattr(to_main, "call", lambda argv, cap, text="": (None, "gh cannot be started"))
        check("gh absent", 2, "install GitHub", early=True)
    sh(w.root, "remote", "set-url", "origin", "https://secret@gitlab.com/a/b.git")
    assert "secret" not in check("another host", 2, "not on github.com", early=True)
    sh(w.root, "remote", "set-url", "origin", "https://github.com/acme/shop.git")
    with monkeypatch.context() as m:
        m.setattr(to_main, "ROOT", str(w.tree))
        check("a linked worktree", 2, "not the main checkout", early=True)

    w.hooks.mkdir()
    (w.hooks / "pre-push").write_bytes(b"#!/bin/sh\necho hook says no\nexit 1\n")
    os.chmod(w.hooks / "pre-push", 0o755)
    check("a pre-push hook", 2, "hook says no")
    (w.hooks / "pre-push").unlink()

    check("a red check", 1, "red:", runs=[run_of(conclusion="failure")])
    check("all-green absent", 3, "no check named all-green", runs=[run_of("tests")])
    check("the required one skipped", 1, "red:", runs=[run_of(conclusion="skipped")])
    check("no run", 3, "no check run yet; this call merged nothing")
    check("red beside a running one", 1, "red:", runs=[run_of(status="in_progress", conclusion=None), run_of("t", "failure")])
    check("the answer cut", 3, "wait:", runs=(0, '{"name": '))
    check("exit 1", 3, "wait:", runs=(1, json.dumps(GREEN)))
    check("a red run glued to a warning", 3, "wait:", runs=(0, "warning: x" + json.dumps(run_of("t", "failure")) + "\n" + json.dumps(GREEN)))
    for name, protection in (("protection not read", (1, "Not Found")), ("empty contexts", {"strict": True, "contexts": []})):
        out = check(name, 3, "all-green is waited for", protection=protection, runs=[run_of("tests")])
        assert "no check named all-green" in out, name
    check("a draft during the wait", 3, "held", pr={"isDraft": True}, runs=[GREEN])
    check("conflicting", 3, "conflicts", pr={"mergeable": "CONFLICTING"}, runs=[GREEN])
    check("another base", 3, "goes into release, not into main", pr={"baseRefName": "release"}, runs=[GREEN])
    check("another base at the last look", 3, "goes into release", runs=[GREEN],
          on={"runs": lambda: w.pr.update(baseRefName="release")})
    check("merged into another base", 3, "MERGED into release", pr={"state": "MERGED", "baseRefName": "release"}, runs=[GREEN])
    check("another head", 3, "does not show", pr={"headRefOid": "0" * 40}, runs=[GREEN])

    check("no accept", 2, "no accept of a task", "w/t-3", early=True)
    check("a reject after", 2, "reject of t-4", "w/t-4", early=True)
    w.task("t-5")
    w.note("t-5", "defect_found", note="builder: x")
    check("a defect after", 2, "defect_found of t-5", "w/t-5", early=True)
    w.accepted("t-5", w.tip("w/t-5"))
    check("a new accept", 3, "no check run yet", "w/t-5")
    w.task("t-16")
    check("a defect in origin's journal at the last look", 3, "defect_found of t-16 in origin/main", "w/t-16", runs=[GREEN],
          on={"runs": lambda: w.elsewhere("t-16", "defect_found")})
    w.task("t-17")
    w.elsewhere("t-17", "reject")
    check("a reject in origin's journal", 2, "reject of t-17 in origin/main", "w/t-17", early=True)
    w.accepted("t-17", w.tip("w/t-17"))
    check("accepted anew after it", 3, "no check run yet", "w/t-17")
    w.task("t-18")
    *lines, accept = w.journal.read_text().splitlines()
    reject = json.dumps(dict(json.loads(accept), event="reject"))
    w.journal.write_text("\n".join(lines + [reject, accept]) + "\n")
    w.commit("logs/journal/s-t-18.jsonl", "news", text=reject)
    sh(w.root, "push", "-q", "origin", "news:main")
    check("a reject before the accept in its second, on origin too", 3, "no check run yet", "w/t-18")
    w.merged("w/t-6", "w/t-7")
    check("two joined tasks", 3, "no check run yet", "w/t-6")
    w.commit("more.py", "w/t-6")
    assert "a new accept of t-6" in check("a commit after a join", 2, "1 commit(s) with no accept, beside t-6", "w/t-6", early=True)
    check("records and a merge of main", 3, "no check run yet", "w/t-12")
    check("a commit after the accept", 2, "1 commit(s) with no accept", "w/t-13", early=True)
    check("a returned task under the accepted head", 2, "t-9 is not accepted", "w/t-11", early=True)
    w.merged("w/t-8", "w/t-9")
    check("a returned task merged beside", 2, "t-9 is not accepted", "w/t-8", early=True)
    with monkeypatch.context() as m:
        real = to_main.journal.git_text
        m.setattr(to_main.journal, "git_text", lambda root, args, *a: (None, "boom") if "show" in args else real(root, args, *a))
        check("git show not read", 2, "not read", "w/t-13", early=True)

    w.task("t-14", "refs/remotes/origin/main")
    check("main moved, strict", 3, "main moved", "w/t-14", protection={"strict": True, "contexts": ["all-green"]},
          on={"view": lambda: w.move("main", [w.on_origin("main")], w.on_origin("main"))}, runs=[GREEN])
    check("a defect_found at the second look", 3, "defect_found of t-1", runs=[GREEN],
          on={"runs": lambda: w.note("t-1", "defect_found", note="builder: x")})
    check("main ahead at the start, strict", 2, "main moved", "w/t-7", early=True,
          protection={"strict": True, "contexts": ["all-green"]})
    w.task("t-15")
    check("the branch moved on origin", 3, "moved on origin", "w/t-15", runs=[GREEN],
          on={"view": lambda: w.move("w/t-15", [w.head], w.head)})
    sh(w.bare, "update-ref", "refs/heads/w/t-15", w.head)
    check("another held at the second look", 3, "held", "w/t-15", runs=[GREEN],
          on={"runs": lambda: w.drafts.append(row(9, draft=True, head=w.head))})
    w.move("main", [w.on_origin("main"), w.tip("w/t-15")], "w/t-15")
    check("in main by another branch", 2, "in main already", "w/t-15")
    sound = w.journal.read_bytes()
    w.journal.write_bytes(sound + b"{half\n")
    check("an unparsable line", 2, "unparsable", early=True)
    w.journal.write_bytes(sound)


def test_the_merge_names_the_commit(w):
    head, main, w.runs = w.story("t-21"), w.tip("main"), [GREEN]
    code, out = w.run()
    (merge,) = w.did("pr", "merge")
    assert code == 0, out
    assert merge[merge.index("--match-head-commit") + 1] == head
    assert not {"--admin", "--auto", "--delete-branch"} & set(merge)
    assert "landed-by: forge/tools/to_main.py" in w.said.splitlines()  # what calibration row K27 counts
    assert (w.on_origin(w.branch), w.tree.exists()) == ("", False)
    assert (w.tip("main"), w.tip(w.branch)) == (main, head)


def test_the_state_decides(w):
    w.story("t-22")
    w.runs, w.merges = [GREEN], False
    code, out = w.run()
    assert (code, "still open after the merge call" in out) == (3, True), out
    w.on = {"merge": lambda: w.pr.update(state="CLOSED")}
    code, out = w.run()
    assert (code, "CLOSED" in out, "merged nothing" in out) == (3, True, False), out
    w.pr, w.on = {}, {"merge": lambda: w.on.update(view=lambda: setattr(w, "pr", (1, "gh: 502")))}
    code, out = w.run()
    assert (code, "not known whether it merged" in out) == (3, True), out
    w.pr, w.on, w.merges, w.merge_exit = {}, {}, True, 1
    code, out = w.run()
    assert code == 0, out

    sh(w.root, "fetch", "-q", "origin", "main")
    w.story("t-23", "refs/remotes/origin/main")
    w.runs, w.protection = [GREEN], {"strict": True, "contexts": ["all-green"]}

    def another():  # lands it and deletes the branch, between the first look's two questions
        w.on = {"view": lambda: w.pr.update(state="MERGED")}
        w.move("main", [w.on_origin("main"), w.head], w.head)
        sh(w.bare, "update-ref", "-d", "refs/heads/" + w.branch)

    w.on = {"view": another}
    code, out = w.run()
    assert (code, w.did("pr", "merge"), w.tree.exists()) == (0, [], False), out

    w.story("t-30", "refs/remotes/origin/main")
    w.runs, w.on = [GREEN], {"runs": lambda: (w.host_merge(), w.note("t-30", "defect_found", note="builder: x"))}  # after the last look
    code, out = w.run()
    assert (code, w.did("pr", "merge"), "landed before this call" in out, "defect_found of t-30" in out) == (0, [], True, True), out


def test_a_second_call(w):
    head = w.story("t-24")
    sh(w.root, "push", "-q", "origin", w.branch)
    code, out = w.run()
    assert (code, w.did("push"), len(w.did("pr", "create"))) == (3, [], 1), out
    w.reset(head)
    w.rows = [row(head=head)]
    code, out = w.run()
    assert (code, w.did("push"), w.did("pr", "create")) == (3, [], []), out
    w.reset(head)
    w.host_merge()
    w.rows = [row(state="MERGED", head=head)]
    code, out = w.run()
    assert (code, w.did("pr", "merge"), w.on_origin(w.branch), w.tree.exists()) == (0, [], "", False), out


def test_what_is_left(w):
    w.story("t-25")
    w.runs = [GREEN]
    (w.tree / "scratch.txt").write_text("mine")
    code, out = w.run()
    assert (code, "left: worktree" in out) == (4, True), out
    assert ((w.tree / "scratch.txt").read_text(), w.on_origin(w.branch)) == ("mine", "")

    head = w.story("t-27")
    w.runs, w.merges = [GREEN], False
    w.on = {"merge": lambda: w.pr.update(state="MERGED")}  # the host squashed it: main does not hold the commit
    code, out = w.run()
    assert (code, "left: nothing removed" in out, w.on_origin(w.branch), w.tree.exists()) == (4, True, head, True), out

    head = w.story("t-26")
    w.runs = [GREEN]
    (w.root / ".git" / "info" / "exclude").write_text("inner/\n")
    sh(w.tree, "worktree", "add", "-q", "--detach", "inner")
    (w.tree / "inner" / "scratch.txt").write_text("mine")
    w.on = {"merge": lambda: w.move(w.branch, [head], head)}
    code, out = w.run()
    assert (code, "left: remote branch" in out, "another worktree stands in it" in out) == (4, True, True), out
    assert (w.on_origin(w.branch) in ("", head), (w.tree / "inner" / "scratch.txt").exists()) == (False, True)

    w.hooks.mkdir(exist_ok=True)
    hook = w.hooks / "pre-push"
    gone = "git --git-dir='%s' update-ref -d refs/heads/w/t-29;" % w.bare.as_posix()
    for task, first, want in (("t-28", "", 4), ("t-29", gone, 0)):  # the deletion refused; the host was faster with it
        w.story(task)
        w.runs = [GREEN]
        hook.write_text("#!/bin/sh\nread ref rest\n[ \"$ref\" != '(delete)' ] || { %s exit 1; }\n" % first, newline="\n")
        hook.chmod(0o755)
        code, out = w.run()
        assert (code, "left: remote branch" in out, w.on_origin(w.branch) != "") == (want, want == 4, want == 4), out
    hook.unlink()
