# card: L-739ZSB
"""The token counts sent to a private repository: here a bare repository in tmp_path, each computer a home folder of its own.

expected from: forge/specs/20261229-spend-all-devices-draft.md, section 5 (items, the table "What a person sees", edges)."""
import json
import os
import subprocess
import sys
import time

import pytest

import test_spend
from test_spend import put, reply, repo, session
from test_spend_counts import computer, store
import child
import journal
import spend_counts
import spend_share

home = test_spend.home  # its autouse fixture: no test sees the real home folder
VISIBLE = spend_share.visible  # before a test replaces it


def git(where, *args):
    env = dict(os.environ, GIT_CONFIG_NOSYSTEM="1")
    where = str(where).replace("file:///" if os.name == "nt" else "file://", "")
    argv = ["git", "--git-dir=%s" % where, "-c", "user.name=t", "-c", "user.email=t@t"] + list(args)
    return subprocess.run(argv, env=env, check=True, capture_output=True, text=True).stdout.strip()


def bare(at):
    subprocess.run(["git", "init", "-q", "--bare", str(at)], check=True)
    return at.as_uri()  # not a path: git refuses a remote whose name begins with a slash


def held(url):
    """The paths of the branch, or none before the first send."""
    found = git(url, "for-each-ref", "refs/heads/forge-spend")
    return git(url, "ls-tree", "-r", "--name-only", "forge-spend").split("\n") if found else []


def theirs(tmp_path, url, *files):
    """A commit on the branch made by somebody else, on top of what it holds."""
    work = tmp_path / ("work%d" % len(list(tmp_path.glob("work*"))))
    subprocess.run(["git", "init", "-q", str(work)], check=True)
    at = ["--work-tree=%s" % work]
    if held(url):
        git(work / ".git", *at, "fetch", "-q", url, "forge-spend")
        git(work / ".git", *at, "reset", "-q", "--hard", "FETCH_HEAD")
    for rel in files:
        put(work / rel, {})
    git(work / ".git", *at, "add", "-A")
    git(work / ".git", *at, "commit", "-q", "-m", "theirs")
    git(work / ".git", "push", "-q", url, "HEAD:refs/heads/forge-spend")


def joins(tmp_path, monkeypatch, name, url, device=None, tokens=5):
    at = computer(tmp_path, monkeypatch, name)
    monkeypatch.setenv("XDG_CONFIG_HOME", str(at / "xdg"))
    session(at, "s-" + name, reply("m-" + name, input_tokens=tokens))
    put(store(at) / "setting.json", {"repository": url, "device": device or name})
    return at


@pytest.fixture
def world(tmp_path, monkeypatch):
    """(root, address of an empty bare repository); a file address stands for the https one, and it is taken for private."""
    monkeypatch.setattr(spend_share, "ADDRESS", r"(.+)")
    monkeypatch.setattr(spend_share, "PAUSE", (0, 0))
    monkeypatch.setattr(spend_share, "visible", lambda url, *a: ("private", ""))
    return repo(tmp_path), bare(tmp_path / "private.git")


def send(root, *more):
    return spend_share.main(["--root", root] + list(more))


def test_two_computers_meet_in_one_branch(tmp_path, monkeypatch, capsys, world):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url, "Laptop")
    put(a / "home" / ".gitconfig", "[core]", "hooksPath = %s" % (a / "hooks").as_posix(), "[commit]", "gpgSign = true", "[gpg]", "program = none")
    put(a / "hooks" / "pre-push", "#!/bin/sh", "exit 1")  # the person's hooks are not run, and git has no user name
    os.chmod(a / "hooks" / "pre-push", 0o755)
    assert send(root) == 0
    assert capsys.readouterr().out == "sent: 1 files; other devices: none\n"
    put(store(a) / "shared" / "laptop" / "stray.txt", "x")
    put(store(a) / "setting.json", {"repository": url, "device": "laptop"})
    before = git(url, "rev-parse", "forge-spend")
    assert send(root) == 0  # the same device again, in another case
    assert git(url, "diff", "--name-only", before, "forge-spend") == "laptop/device.json"
    assert held(url) == ["laptop/2026-02/s-a.json", "laptop/device.json"]
    b = joins(tmp_path, monkeypatch, "b", url, tokens=7)
    capsys.readouterr()
    (tmp_path / "out").mkdir()
    assert send(root, "--memory", str(tmp_path / "out"), "--page") == 0
    out = capsys.readouterr().out.splitlines()
    assert out[0] == "sent: 1 files; other devices: laptop" and out[-1] == "devices: b 1, laptop 1"
    data = json.loads((tmp_path / "out" / "spend.html").read_text(encoding="utf-8"))
    assert sorted((r[4], data["devices"][r[11]]["name"]) for r in data["rows"]) == [(5, "laptop"), (7, "b")]
    assert json.loads((store(b) / "last-run.json").read_text())["why"] == ""


def test_a_push_beaten_by_another_takes_the_next_round(tmp_path, monkeypatch, capsys, world):
    root, url = world
    joins(tmp_path, monkeypatch, "a", url)
    real, late = spend_share.copy_own, ["b/device.json"]

    def between(*args):
        if late:
            theirs(tmp_path, url, late.pop())
        return real(*args)

    monkeypatch.setattr(spend_share, "copy_own", between)
    assert send(root) == 0 and capsys.readouterr().out == "sent: 1 files; other devices: b\n"
    assert held(url) == ["a/2026-02/s-a.json", "a/device.json", "b/device.json"]
    assert git(url, "log", "--format=%s", "forge-spend").split("\n") == ["counts", "theirs"]  # on top, never forced


def test_a_public_repository_gets_nothing(tmp_path, monkeypatch, capsys, world):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url)
    monkeypatch.setattr(spend_share, "visible", VISIBLE)  # a path answers without a login, as a public repository does
    assert send(root) == 3
    line = "%s is public: nothing was sent." % url
    assert "spend: not shared: " + line in capsys.readouterr().err
    assert held(url) == [] and os.listdir(store(a) / "shared") == [".git"]
    assert json.loads((store(a) / "last-run.json").read_text())["why"].startswith(line)


@pytest.mark.parametrize("code,words,verdict", [
    (0, "", "public"),
    (0, "warning: could not read Username", "public"),
    (None, "fatal: could not read Username for 'https://github.com': terminal prompts disabled", "private"),
    (None, "fatal: unable to access 'https://github.com/': Could not resolve host: github.com", "unknown"),
    (None, "git gave no answer in time", "unknown"),
])
def test_answer(code, words, verdict):
    assert spend_share.answer(code, words) == verdict


def test_a_broken_clone_still_sends_and_climbs_to_no_repository(tmp_path, monkeypatch, capsys, world):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url)
    above = tmp_path / "a" / ".git"
    subprocess.run(["git", "init", "-q", str(tmp_path / "a")], check=True)
    git(above, "--work-tree=%s" % (tmp_path / "a"), "commit", "-q", "--allow-empty", "-m", "mine")
    mine = git(above, "rev-parse", "HEAD"), (above / "config").read_bytes()
    # the guard against a home inside git is N1's and is set aside: the calls alone must keep to the clone
    monkeypatch.setattr(spend_counts, "folder", lambda root: str(store(a)))
    clone = store(a) / "shared"

    def dirty():
        put(clone / "a" / "device.json", "half a merge")
        put(clone / ".git" / "MERGE_HEAD", git(url, "rev-parse", "forge-spend"))

    def second():
        put(store(a) / "setting.json", {"repository": bare(tmp_path / "second.git"), "device": "a"})

    assert send(root) == 0
    for harm in (dirty, lambda: put(clone / ".git" / "index.lock"), lambda: put(clone / ".git" / "HEAD"),
                 lambda: spend_share.drop(str(clone / ".git")), second):
        harm()
        to = json.loads((store(a) / "setting.json").read_text())["repository"]
        before = held(to) and git(to, "rev-parse", "forge-spend")
        assert send(root) == 0, capsys.readouterr().err
        assert git(to, "rev-parse", "forge-spend") != before and "a/2026-02/s-a.json" in held(to)
    assert (git(above, "rev-parse", "HEAD"), (above / "config").read_bytes()) == mine


def person_branch(tmp_path, monkeypatch, at, url):
    theirs(tmp_path, url, "src/app.py")


def rewritten(tmp_path, monkeypatch, at, url):
    other = bare(tmp_path / "mirror.git")
    put(at / "home" / ".gitconfig", '[url "%s"]' % other, "pushInsteadOf = %s" % url)


def also_pushed(tmp_path, monkeypatch, at, url):
    other = bare(tmp_path / "mirror.git")
    put(at / "home" / ".gitconfig", '[remote "%s"]' % url, "pushurl = %s" % url, "pushurl = %s" % other)


def taken(tmp_path, monkeypatch, at, url):
    theirs(tmp_path, url, "a/device.json")


def read_only(tmp_path, monkeypatch, at, url):
    git(url, "config", "receive.hideRefs", "refs/heads/forge-spend")


def absent(tmp_path, monkeypatch, at, url):
    put(store(at) / "setting.json", {"repository": url + "-none", "device": "a"})


def offline(tmp_path, monkeypatch, at, url):
    monkeypatch.setattr(spend_share, "visible", lambda url, *a: ("unknown", "no network"))


def busy(tmp_path, monkeypatch, at, url):
    monkeypatch.setattr(spend_share, "WAIT", 0)
    lock = spend_counts.lock(str(store(at)), "share.lock", 0)
    monkeypatch.setattr(spend_counts, "lock", lambda path, name, wait, real=spend_counts.lock: real(path, name, 0))
    assert lock is not None


def in_git(tmp_path, monkeypatch, at, url):
    put(at / ".git", "x")


def no_clone(tmp_path, monkeypatch, at, url):
    put(store(at) / "shared", "a file where the clone's folder belongs")


@pytest.mark.parametrize("harm,line", [
    (person_branch, "the branch forge-spend of {url} holds other files: nothing was sent."),
    (rewritten, "your git settings send {url} to another address: nothing was sent."),
    (also_pushed, "your git settings send {url} to another address: nothing was sent."),
    (taken, "the name a is taken by another computer, or by this one before"),
    (read_only, "the push failed 4 times ("),
    (absent, "git cannot open {url}-none: it does not exist, or this computer has no login for it."),
    (offline, "cannot tell whether {url} is private: nothing was sent (no network); the next run tries again"),
    (busy, "another run holds "),
    (in_git, "{home} cannot be used ("),
    (no_clone, "git failed in {home}{sep}shared ("),
])
def test_what_a_person_sees(tmp_path, monkeypatch, capsys, world, harm, line):
    root, url = world
    at = joins(tmp_path, monkeypatch, "a", url)
    harm(tmp_path, monkeypatch, at, url)
    before = held(url) and git(url, "rev-parse", "forge-spend")
    assert send(root) == 3
    err = capsys.readouterr().err
    assert "spend: not shared: " + line.format(url=url, home=store(at), sep=os.sep) in err and "mirror" not in err
    assert (held(url) and git(url, "rev-parse", "forge-spend")) == before


@pytest.mark.parametrize("to,ok", [
    ("git@example.invalid:you/repo", True),
    ("ssh://git@example.invalid/you/repo", True),
    ("git@example.invalid:you/other", False),
    ("https://elsewhere.invalid/you/repo", False),
    ("C:/you/repo", False),
    ("ext::sh you/repo", False),
])
def test_where_git_would_go(tmp_path, to, ok):
    url = "https://example.invalid/you/repo"
    put(tmp_path / "home" / ".gitconfig", '[url "%s"]' % to, "insteadOf = %s" % url)
    clone = spend_share.Clone(str(tmp_path / "home"), url, "you/repo", 0)
    if ok:
        clone.check_address()  # configuration is read, no address is opened
    else:
        with pytest.raises(spend_share.memory.Refuse, match="to another address"):
            clone.check_address()


HTTPS = "https://example.invalid/you/repo"
MUST = "must hold "
ONLY = "must be an https address with no name or password in it"


@pytest.mark.parametrize("setting,page,code,line", [
    (None, False, 0, "not shared: no setting at "),
    (None, True, 0, "files 0, "),
    ("cut {", False, 3, MUST),
    ("[1]", True, 3, MUST),
    ({"repository": HTTPS, "device": "d" * 41}, False, 3, MUST),
    ({"repository": "git@example.invalid:you/repo"}, False, 3, ONLY),
    ({"repository": "https://you:s3cret@example.invalid/you/repo"}, True, 3, ONLY),
    ({"repository": HTTPS + "?token=s3cret"}, False, 3, ONLY),
])
def test_settings(tmp_path, capsys, setting, page, code, line):
    root = repo(tmp_path)
    file = tmp_path / "home" / ".forge" / "spend" / "setting.json"
    if setting is not None:
        put(file, setting)
    (tmp_path / "out").mkdir()
    assert send(root, *(["--memory", str(tmp_path / "out"), "--page"] if page else [])) == code
    got = capsys.readouterr()
    assert line in got.out + got.err and "s3cret" not in got.out + got.err
    assert (tmp_path / "out" / "spend.html").exists() == page


def ago(hours):
    return {"sent": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(time.time() - hours * 3600)), "why": "no network " * 30}


@pytest.mark.parametrize("setting,last,line", [
    (None, None, ""),
    ({"repository": "ssh://x/y"}, None, "cannot be read, counts are not sent"),
    ({"repository": HTTPS, "device": "d" * 40}, None, "were never sent -- python -B forge/tools/spend_share.py"),
    ({"repository": HTTPS}, "cut {", "were never sent -- "),
    ({"repository": HTTPS}, ago(23), ""),
    ({"repository": HTTPS}, ago(25), "were last sent 1 days ago (no network "),
    ({"repository": HTTPS}, ago(-2), "were last sent 0 days ago (no network "),
])
def test_the_start_line(tmp_path, setting, last, line):
    at = tmp_path / "home" / ".forge" / "spend"
    for name, value in (("setting.json", setting), ("last-run.json", last)):
        if value is not None:
            put(at / name, value)
    got = spend_share.at_session_start(str(tmp_path))
    assert line in got and bool(got) == bool(line) and len(got) <= 200


def test_a_time_out_ends_a_grandchild_and_a_child_may_join_its_streams(tmp_path):
    begun = time.monotonic()  # the alias is a shell of git's own: it holds the pipes after git alone is killed
    code, _, why = journal.git_rc(str(tmp_path), ["-c", "alias.wait=!sleep 8", "wait"], timeout=1, env={"LC_ALL": "C"})
    assert code is None and spend_share.said(why) == "git gave no answer in time" and time.monotonic() - begun < 6
    say = [sys.executable, "-B", "-c", "import sys; sys.stderr.write('refused')"]
    assert child.run_child(say, dict(os.environ), "", 30, err=subprocess.STDOUT)[1] == b"refused"
    assert child.run_child(say, dict(os.environ), "", 30)[1] == b""


@pytest.fixture(autouse=True)
def no_cloud(monkeypatch):
    monkeypatch.delenv("CLAUDE_CODE_REMOTE", raising=False)  # the machine that runs these may itself be a cloud host


def cloud(monkeypatch, code=0, out=b"private\n", capped=False):  # a cloud host whose gh answers so; the calls made of it
    calls = []
    monkeypatch.setenv("CLAUDE_CODE_REMOTE", "true")
    monkeypatch.setattr(child, "run_child", lambda argv, *a, **k: calls.append(" ".join(argv[1:5])) or (code, out, capped))
    return calls


@pytest.mark.parametrize("gh,verdict", [  # section 8, item 1; the last row's address is not on github.com
    ((0, b"private\n"), "private"), ((0, b"public\n"), "public"), ((0, b"internal\n"), "public"),
    ((0, b"true\nprivate\n"), "unknown"), ((1, b"private\n"), "unknown"), ((None, b""), "unknown"),
    ((0, b"private\n", True), "unknown"), ((0, b"private\n", False, HTTPS), "unknown")])
def test_a_cloud_host_asks_gh_what_is_private(monkeypatch, gh, verdict):
    calls, url = cloud(monkeypatch, *gh[:3]), (gh[3:] or ["https://github.com/you/repo.git"])[0]
    assert VISIBLE(url)[0] == verdict and calls == ["api --hostname github.com repos/you/repo"] * (url != HTTPS)


def test_cloud_sessions_are_one_device_that_never_sends_less(tmp_path, monkeypatch, capsys, world):
    root, url = world
    calls = cloud(monkeypatch)
    for name, tokens, stands in (("one", 9, 9), ("two", 5, 9), ("three", 11, 11)):  # each a machine made anew
        session(joins(tmp_path, monkeypatch, name, url, "cloud"), "s-one", reply("m-one", input_tokens=tokens))
        assert send(root) == 0, capsys.readouterr().err
        assert json.loads(git(url, "show", "forge-spend:cloud/2026-02/s-one.json"))["rows"][0][5] == stands
        assert "cloud/2026-02/s-%s.json" % name in held(url)  # the file after the one left alone is still sent
    with monkeypatch.context() as pc:  # the same folder sent by a computer: its own count is the truth, a smaller one too
        pc.setattr(spend_share, "on_cloud", lambda: False)
        pc.setattr(spend_share, "computer", lambda home: "cloud")
        session(joins(tmp_path, monkeypatch, "pc", url, "cloud"), "s-one", reply("m-one", input_tokens=2))
        assert send(root) == 0 and json.loads(git(url, "show", "forge-spend:cloud/2026-02/s-one.json"))["rows"][0][5] == 2
    joins(tmp_path, monkeypatch, "new", url, "cloud")
    monkeypatch.setattr(spend_share, "visible", VISIBLE)  # gh is not asked of a file address: unknown
    assert send(root) == 3 and "; if this session has not attached it: add_repo tool, access push" in capsys.readouterr().err
    assert spend_share.at_session_start(root) == ""  # never sent, and silent there
    monkeypatch.setitem(sys.modules, "session_start", None)  # a hook that cannot be loaded: a computer, which asks git
    assert VISIBLE(url)[0] == "public" and calls == []
    monkeypatch.setattr(spend_share, "visible", lambda url, *a: ("private", ""))
    assert send(root) == 3 and "the name cloud is taken" in capsys.readouterr().err
