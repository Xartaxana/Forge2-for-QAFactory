# card: L-730SKE
"""The texts sent to a private repository: here a bare repository in tmp_path, each computer a home and a memory folder of its own.

expected from: forge/specs/20261230-talk-texts-share-spec.md (The mask, `send` 1-8, `find`, Edges); the mask's rows are the
findings of forge/specs/reviews/20261230-talk-texts-share-plan-review.md, F1 and F2."""
import json
import lzma
import re
import shutil
from pathlib import Path

import pytest

import test_spend
from test_spend import put, repo, session
from test_spend_counts import computer, store
from test_spend_share import VISIBLE, bare, git
import spend_share
import talk_share

home = test_spend.home  # its autouse fixture: no test sees the real home folder
FACTORY = Path(__file__).resolve().parents[2] / "factory" / "data" / "secret-patterns.yaml"
ROWS = json.loads(FACTORY.read_text(encoding="utf-8"))["rows"]

# every value shaped like a secret is made of pieces: pre-commit refuses it whole
A, MIXED = "ab1" * 7, "Ab1x" * 5  # A is hidden only by its name or its variable, MIXED wherever it stands
BEGIN, END = ("-----%s RSA PRIVATE" % word + " KEY-----" for word in ("BEGIN", "END"))
ONE, TWO = "### 1 2026-12-01T10:11 user\n", "### 2 2026-12-01T10:12 assistant\n"


@pytest.fixture(autouse=True)
def no_cloud(monkeypatch):
    for name in ("CLAUDE_CODE_REMOTE", "CLAUDE_CODE_REMOTE_SESSION_ID", "CLAUDE_CODE_SESSION_ID", "FORGE_MEMORY", "FORGE_TEST_TOKEN"):
        monkeypatch.delenv(name, raising=False)


@pytest.mark.parametrize("text,values,out", [
    ("use aws_secret_access_ke" + "y = " + "Qw7/" * 10 + " now", [], "use <key> now"),
    ("x\n%s\nMIIabc\n%s\ny" % (BEGIN, END), [], "x\n<key>\ny"),
    (ONE + BEGIN + "\nMIIabc\n\n" + TWO + "kept\n", [], ONE + "<key>\n\n" + TWO + "kept\n"),
    ("a %s-tail-of-it b" % A, [A, A + "-tail-of-it"], "a <key> b"),
    ("v one\n\n" + TWO + "two w", ["one\n\n" + TWO + "two"], "v <key>\n\n" + TWO + "<key> w"),
    ("MY_API_KEY=" + A, [], "MY_API_KEY=<key>"),
    ('"client_secret": "%s"' % A, [], '"client_secret": "<key>"'),
    ("password = abcdefghijklmnopq", [], "password = abcdefghijklmnopq"),
    ("postgres://bob:" + "pw@db.local/x", [], "<key>db.local/x"),
    ("see task-notification-handler-names", [], "see task-notification-handler-names"),
    ("(sk-" + "a1" * 10 + ")", [], "(<key>)"),
    ("AIza" + "b" * 35 + ".", [], "<key>."),
    ("sk-" + "a" * 19, [], "sk-" + "a" * 19),
    ("AIza" + "b" * 34, [], "AIza" + "b" * 34),
    ("TOKEN: " + A[:15], [], "TOKEN: " + A[:15]),
    ("+postgres://bob:" + "pw@db", [], "+<key>db"),
    ("1.https://bob:" + "pw@h/x", [], "1.<key>h/x"),
    ("see http://localhost:8080/x@y", [], "see http://localhost:8080/x@y"),
    ("**TOKEN:** `%s`" % A, [], "**TOKEN:** `<key>`"),
    ('{\\"token\\": \\"%s\\"}' % A, [], '{\\"token\\": \\"<key>\\"}'),
    ("TOKEN := " + A, [], "TOKEN := <key>"),
    ("-H 'X-Api-Key: %s'" % A, [], "-H 'X-Api-Key: <key>'"),
    ("a\\nsk-" + "a1" * 10, [], "a\\n<key>"),
    (BEGIN.replace("PRIV", "ENCRYPTED PRIV") + "\nMIIabc", [], "<key>"),
    ('-H "Authorization: Basic %s" x' % ("Ym9i" * 3), [], '-H "Authorization: Basic <key>" x'),
    ("-H 'Authorization: Basic short'", [], "-H 'Authorization: Basic short'"),
    ("so " + MIXED + ", then", [], "so <key>, then"),
    ("so ab-" + MIXED[:10] + "_cdefgh", [], "so <key>"),
    ("so ab-" + MIXED[:9] + "_cdefghi", [], "so ab-" + MIXED[:9] + "_cdefghi"),
    ("so " + "ab1" * 8, [], "so <key>"),
    ("commit " + "ab12" * 10 + " " + "ab12" * 16, [], "commit " + "ab12" * 10 + " " + "ab12" * 16),
    ("so sbp_" + "ab12" * 10, [], "so <key>"),
    ("so patAb1." + "ab12" * 16, [], "so patAb1.<key>"),
    ("ab12" * 10 + ".." + "ab12" * 10, [], "ab12" * 10 + ".." + "ab12" * 10),
    ("so hf_" + "aBcD" * 9, [], "so <key>"),
    ("so glpat-" + "aB-1" * 5, [], "so <key>"),
    ("so abc8Q~" + "aB.1" * 8, [], "so <key>"),
    ("toolu_01" + MIXED + " 0b1c2d3e-0b1c-4d2e-8f3a-0b1c2d3e4f5a", [], "toolu_01" + MIXED + " 0b1c2d3e-0b1c-4d2e-8f3a-0b1c2d3e4f5a"),
    ("BOT_TOKEN=123456789:" + A + "~tail", [], "BOT_TOKEN=<key>"),
    ("API key: " + A, [], "API key: <key>"),
    ("пароль: " + A, [], "пароль: <key>"),
    ("x --token " + A, [], "x --token <key>"),
    ("setx MY_TOKEN " + A, [], "setx MY_TOKEN <key>"),
    ("-H 'Authorization: %s'" % A, [], "-H 'Authorization: <key>'"),
    ("-H 'Cookie: sid=%s; b=1'" % A, [], "-H 'Cookie: <key>'"),
    ("curl -u bob:%s x" % A, [], "curl -u bob:<key> x"),
])
def test_the_mask(text, values, out):
    rows = talk_share.table(str(FACTORY.parents[2]))
    got = talk_share.mask(text, values, rows)[0]
    assert got == out and talk_share.mask(got, values, rows) == (out, 0)


def test_a_value_of_the_environment_is_16_characters_or_more():
    assert talk_share.secrets_of({"A_token": "x" * 16, "B_KEY": "y" * 15, "HOMEDIR": "z" * 40}) == ["x" * 16]


def version(messages, form=3, word="m"):
    return "form %d\n" % form + "".join("### %d 2026-12-01T10:11 user\n%s\n\n" % (n, word) for n in range(messages))


@pytest.mark.parametrize("here,there,source,stands", [
    (version(1), None, False, True),
    (version(3), version(2), False, True),
    (version(2), version(3), True, False),
    (version(2, word="longer"), version(2), False, False),
    (version(2, word="x"), version(2, word="longer"), True, True),
    (version(2), version(2), True, False),
    (version(1), version(5, form=2), False, True),
    (version(5, form=2), version(1), True, False),
])
def test_which_of_two_versions_stands(here, there, source, stands):
    assert talk_share.beats(here, there, source) == stands


@pytest.mark.parametrize("new,old,out", [
    (ONE + "TOKEN=<key>,tail\n", ONE + "TOKEN=<key>\n", (ONE + "TOKEN=<key>\n", False)),  # one place each, one hides more
    (TWO + "plum\n### 3 2026-12-01T10:12 user\nopen\n", ONE + "plum\n" + TWO + "<key>\n", None),  # the lines have shifted
    (TWO + "open\n### 3 2026-12-01T10:12 user\n<key>\n", ONE + "<key>\n", None),  # the word itself, said later
])
def test_what_the_branch_hides_stays_hidden(new, old, out):
    assert talk_share.carried(new, old) == (out or (new, True))


@pytest.fixture
def world(tmp_path, monkeypatch):
    """(root, address of an empty bare repository), which is taken for private."""
    monkeypatch.setattr(spend_share, "ADDRESS", r"(.+)")
    monkeypatch.setattr(spend_share, "PAUSE", (0, 0))
    monkeypatch.setattr(spend_share, "visible", lambda url, *a: ("private", ""))
    root = repo(tmp_path, secret_patterns="t.json")
    shutil.copy(FACTORY, Path(root) / "t.json")
    return root, bare(tmp_path / "private.git")


def joins(tmp_path, monkeypatch, name, url, **keys):
    """A computer with its memory folder; keys: the setting's own, over {"talks": true}; None drops one."""
    at = computer(tmp_path, monkeypatch, name)
    monkeypatch.setenv("XDG_CONFIG_HOME", str(at / "xdg"))
    (at / "memory").mkdir(parents=True, exist_ok=True)
    setting = dict({"repository": url, "talks": True}, **keys)
    put(store(at) / "setting.json", {k: v for k, v in setting.items() if v is not None})
    return at


def talk(root, *said, **more):
    return [dict({"type": "user", "cwd": root, "timestamp": "2026-12-01T10:11:00Z",
                  "message": {"role": "user", "content": text}}, **more) for text in said]


def run(capsys, root, at, *args):
    code = talk_share.main(list(args) + ["--root", root, "--memory", str(at / "memory")])
    got = capsys.readouterr()
    return code, got.out, got.err


def held(url):
    found = git(url, "for-each-ref", "refs/heads/forge-talks")
    return git(url, "ls-tree", "-r", "--name-only", "forge-talks").split("\n") if found else []


def shown(url, sid):
    return git(url, "show", "forge-talks:text/%s.txt" % sid)


def test_two_computers_and_a_value_learned_later(tmp_path, monkeypatch, capsys, world):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url)
    session(a, "s-a", *talk(root, "привет " + A))
    (a / "memory" / "text").mkdir()
    (a / "memory" / "text" / "s-bad.txt").write_bytes(b"\xff\xfe")
    (a / "memory" / "text" / "no name.txt").write_text(version(1), encoding="utf-8")
    code, out, err = run(capsys, root, a, "send")
    assert code == 0 and out == "sent: 1 texts; taken: 0; masked: 0 places in 0 texts\n", err
    assert err.count("a text is skipped: ") == 2 and held(url) == ["text/s-a.txt"]
    assert not {"shared", "share.lock", "last-run.json"} & {p.name for p in store(a).iterdir()}
    assert git(url, "log", "--format=%s", "forge-talks") == "texts"

    b = joins(tmp_path, monkeypatch, "b", url)
    assert run(capsys, root, b, "send")[1].startswith("sent: 0 texts; taken: 1;")
    copy = b / "memory" / "text" / "s-a.txt"
    assert copy.read_text(encoding="utf-8").startswith("form 3\n") and A in copy.read_text(encoding="utf-8")

    joins(tmp_path, monkeypatch, "a", url)
    monkeypatch.setenv("FORGE_TEST_TOKEN", A)
    code, out, err = run(capsys, root, a, "send")
    assert out.splitlines()[0].endswith("the branch's history still holds the old one") and A not in out + err
    standing = (store(a) / "talks" / "text" / "s-a.txt").read_text(encoding="utf-8")
    assert A not in shown(url, "s-a") and "\u043f\u0440\u0438\u0432\u0435\u0442 <key>" in standing

    monkeypatch.delenv("FORGE_TEST_TOKEN")  # the other computer never knew the value
    joins(tmp_path, monkeypatch, "b", url)
    assert run(capsys, root, b, "send")[1].startswith("sent: 0 texts; taken: 1;")
    assert A not in shown(url, "s-a") and A not in copy.read_text(encoding="utf-8")

    joins(tmp_path, monkeypatch, "a", url)  # the computer of the transcript no longer knows the value
    assert run(capsys, root, a, "send")[1].startswith("sent: 0 texts;") and A not in shown(url, "s-a")
    session(a, "s-a", *talk(root, "привет " + A, "plum"))
    assert run(capsys, root, a, "send")[1].startswith("sent: 1 texts;")
    assert A not in shown(url, "s-a") and shown(url, "s-a").endswith("plum")
    session(a, "s-a", {"type": "a line more, so each header changes"}, *talk(root, "привет " + A, "plum", "pear"))
    assert "hides less here" in run(capsys, root, a, "send")[2] and A not in shown(url, "s-a")


@pytest.mark.parametrize("talks", [None, "yes"])
def test_not_switched_on(tmp_path, monkeypatch, capsys, world, talks):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url, talks=talks, unknown="extra")
    assert run(capsys, root, a, "send") == (0, talk_share.OFF + "\n", "") and held(url) == []
    (store(a) / "setting.json").unlink()
    assert run(capsys, root, a, "send") == (0, talk_share.OFF + "\n", "")
    put(store(a) / "setting.json", "")  # an empty file is not a choice: it is said
    assert run(capsys, root, a, "send")[0] == 3


def public(monkeypatch, root, url):
    monkeypatch.setattr(spend_share, "visible", VISIBLE)  # a path answers without a login, as a public repository does


def unknown(monkeypatch, root, url):
    monkeypatch.setattr(spend_share, "visible", lambda url, *a: ("unknown", "no answer about " + url))


def no_table(monkeypatch, root, url):
    (Path(root) / "t.json").write_text("{", encoding="utf-8")


def no_mask(monkeypatch, root, url):
    monkeypatch.setattr(talk_share, "mask", lambda text, *a: (text, 0))


def foreign(monkeypatch, root, url):
    work = Path(root).parent / "work"
    put(work / "text" / "заметка.md", "x")
    git(url, "--work-tree=%s" % work, "add", "-A")
    git(url, "--work-tree=%s" % work, "commit", "-q", "-m", "theirs")
    git(url, "update-ref", "refs/heads/forge-talks", "HEAD")


@pytest.mark.parametrize("harm,line", [
    (public, "the repository is public: nothing was sent."),
    (unknown, "cannot tell whether the repository is private: nothing was sent (no answer about the repository)"),
    (no_table, "the pattern table cannot be read: nothing was sent"),
    (no_mask, "the scan still finds a match: nothing was sent"),
    (foreign, "the branch forge-talks of the repository holds other files: nothing was sent."),
])
def test_refused_with_nothing_sent(tmp_path, monkeypatch, capsys, world, harm, line):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url)
    session(a, "s-a", *talk(root, "walnut AIza" + "b" * 35))
    harm(monkeypatch, root, url)
    before = held(url)
    code, out, err = run(capsys, root, a, "send")
    assert code == 3 and "talks: not shared: " + line in err and url not in out + err
    assert held(url) == before


def test_no_part_of_the_address_is_said():
    path = "someowner/private-talks.git"
    url = "https://github.com/" + path
    for words in ("rejected refs to '%s" % url[:-9], 'Get "https://api.github.com/repos/%s": Forbidden' % path[:-4],
                  "remote: see %s/security" % url[:-4], "git@github.com:%s: closed" % path, "see github.com/SomeOwner/Private-Talks"):
        said = talk_share.unaddressed(talk_share.memory.Refuse("the push failed (%s)" % words), url, path)
        assert "owner" not in said.lower() and "private-t" not in said.lower() and "github" not in said and said.startswith("the push failed (")


def test_dry_needs_no_key_and_a_push_beaten_by_another_lands(tmp_path, monkeypatch, capsys, world):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url, talks=None)
    session(a, "s-a", *talk(root, "walnut"))
    assert run(capsys, root, a, "send", "--dry")[1] == "would send: 1 texts; taken: 0; masked: 0 places in 0 texts\n"
    assert held(url) == []
    b = joins(tmp_path, monkeypatch, "b", url)
    session(b, "s-b", *talk(root, "hazel"))
    joins(tmp_path, monkeypatch, "a", url)
    real, late = talk_share.Talks.write, [True]

    def between(clone, rel, text):
        real(clone, rel, text)
        if late and late.pop():
            joins(tmp_path, monkeypatch, "b", url)
            assert talk_share.main(["send", "--root", root, "--memory", str(b / "memory")]) == 0
            joins(tmp_path, monkeypatch, "a", url)

    monkeypatch.setattr(talk_share.Talks, "write", between)
    assert run(capsys, root, a, "send")[0] == 0 and held(url) == ["text/s-a.txt", "text/s-b.txt"]


@pytest.mark.parametrize("sid,marked,line", [
    ("session_01Ab", True, "cloud session id: the form session_"),
    ("cse_01Ab", True, "cloud session id: the form cse_"),
    ("cse_", False, "the form cse_: do not take this session"),
    ("cse_01-b", False, "the form cse_: do not take this session"),
    (None, False, "no session_ id (absent, or another form)"),
])
def test_a_cloud_host_sends_its_own_transcripts(tmp_path, monkeypatch, capsys, world, sid, marked, line):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url, talks=None)
    monkeypatch.setenv("CLAUDE_CODE_REMOTE", "true")
    if sid:
        monkeypatch.setenv("CLAUDE_CODE_REMOTE_SESSION_ID", sid)
    session(a, "u-1", *talk(root, "walnut", entrypoint="sdk-cli"))
    session(a, "u-empty", *talk(root, "<system-reminder>\nx\n</system-reminder>"))
    session(a, "u-else", *talk(str(tmp_path), "another checkout"))
    assert run(capsys, root, a, "send") == (0, talk_share.OFF + "\n", "talks: a text is skipped: u-empty has no message\n")
    assert held(url) == []  # no branch: a cloud host makes none
    monkeypatch.delenv("CLAUDE_CODE_REMOTE")
    joins(tmp_path, monkeypatch, "b", url)
    session(tmp_path / "b", "s-b", *talk(root, "hazel phrase"))
    assert run(capsys, root, tmp_path / "b", "send")[0] == 0
    monkeypatch.setenv("CLAUDE_CODE_REMOTE", "true")
    joins(tmp_path, monkeypatch, "a", url, talks=None)
    code, out, _ = run(capsys, root, a, "send")
    assert code == 0 and line in out and "sent: 1 texts; taken: 0;" in out
    assert held(url) == ["cloud/%s" % str(sid).replace("cse_", "session_")] * marked + ["text/s-b.txt", "text/u-1.txt"]
    assert shown(url, "u-1").startswith("form 3\n### 1 ")
    assert "talks-read/text/u-1.txt" in run(capsys, root, a, "find", "--ru", "none", "--en", "walnut")[1]  # its own, sdk-cli
    code, out, err = run(capsys, root, a, "find", "--ru", "none", "--en", "hazel")
    assert code == 0 and "talks-read/text/s-b.txt" in out and "not read" not in err
    session(a, "u-2", *talk(root, "fig"))
    assert ("2 transcripts hold messages" if marked else line) in run(capsys, root, a, "send")[1]
    monkeypatch.setenv("CLAUDE_CODE_SESSION_ID", "u-empty")  # the session's own holds no message: no other one is named
    assert ("2 transcripts hold messages" if marked else line) in run(capsys, root, a, "send")[1]
    monkeypatch.setenv("CLAUDE_CODE_SESSION_ID", "u-2")
    assert line in run(capsys, root, a, "send")[1]
    assert not marked or git(url, "show", "forge-talks:cloud/%s" % sid.replace("cse_", "session_")) == "u-2"


def test_find_with_no_network_and_with_an_archive(tmp_path, monkeypatch, capsys, world):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url)
    session(a, "s-a", *talk(root, "walnut"))
    put(Path(root) / "forge" / "owner-words.yaml", {"schema": "words/2", "records": [
        {"id": "W-1", "kind": "word", "date": "2026-11-01", "words": "quince", "carrier": "chat"}]})
    args = ["find", "--root", root, "--ru", "none", "--en", "quince; walnut"]
    assert talk_share.main(args + ["--memory", str(a / "memory")]) == 0  # an archive here: memory.py's own search
    assert not (store(a) / "talks-read").exists() and "W-1 | " in capsys.readouterr().out
    put(store(a) / "setting.json", {"repository": url + "-gone"})
    assert talk_share.main(args) == 0
    got = capsys.readouterr()
    assert "talks: the branch was not read: " in got.err and url not in got.err
    assert "W-1 | " in got.out and "talks-read/text/s-a.txt" in got.out


def page(first, *rows, more=True):
    """An answer of list_events, in the shape measured 30.12.2026."""
    foot = "[%s pages \u00b7 first %s \u00b7 last z]" % ("more" if more else "no more", first)
    return "\n".join([talk_share.PAGE + " of another session.", "\n\n".join(rows or [talk_share.EMPTY]), "", foot])


def row(kind, *lines):
    return "\n".join(["[%s 2026-12-01 10:11 UTC]" % kind] + ["  " + line for line in lines])


def paged(at, name, *calls):
    """A transcript that made these calls of the tool: (before_id or an input's keys, the answer or None), the later one later."""
    lines = [{"message": None}, {"message": "s"}, {"message": {"content": ["list_events", None, {"type": "tool_use", "input": None}]}}]
    for n, (asked, answer) in enumerate(calls):
        asked = asked if isinstance(asked, dict) else {"before_id": asked} if asked else {}
        ident = "%s-%d" % (name.replace("/", "-"), n)
        use = {"type": "tool_use", "id": ident, "name": "mcp__claude-code-remote__list_events",
               "input": dict(asked, session_id="session_01Ab")}
        lines += [{"type": "assistant", "timestamp": "2026-12-02T10:%02d:00Z" % n, "message": {"content": [use]}},
                  {"type": "user", "message": {"content": [{"type": "tool_result", "tool_use_id": ident, "content": answer}]}}][:2 if answer else 1]
    session(at, name, *lines)


NEWER, OLDER = page("f2", row("Claude", "newer")), page("f9", row("message to Claude", "older"), more=False)


@pytest.mark.parametrize("calls,code,said,words", [
    ([(None, page("f1", row("Claude", "only"), more=False))], 0, "taken: 1 messages", ["only"]),
    # a chain over two pages; a page of another call that overlaps it, and a call with after_id, are not read
    ([("f2", OLDER), (None, NEWER), ("zz", page("f3", row("Claude", "stray"), more=False)),
      ({"after_id": "f2"}, page("f4", row("Claude", "stray"), more=False))], 0, "taken: 2 messages", ["older", "newer"]),
    ([(None, NEWER), ("f2", page("f5")), ("f5", OLDER)], 0, "taken: 2 messages", ["older", "newer"]),
    ([(None, NEWER), ("zz", OLDER)], 1, "with before_id f2, then", None),
    ([(None, "Permission for this action was denied by the user."), ("f2", OLDER)], 1, "with no before_id, then", None),
    # the session grew after its pages were read: the latest first page starts the chain
    ([(None, NEWER), ("f2", OLDER), (None, page("f7", row("Claude", "grown")))], 1, "with before_id f7, then", None),
    # the latest first page was refused or saved to a file: an earlier one does not stand for it
    ([(None, page("f1", row("Claude", "only"), more=False)), (None, "Output has been saved")], 1, "with no before_id, then", None),
    ([(None, page("f1", row("Claude", "only"), more=False)), (None, None)], 1, "with no before_id, then", None),  # not answered yet
    ([(None, page("f1", row("Claude", "x"), "a line at the margin", more=False))], 3,
     "no known form (line 5 of the latest page): nothing was written", None),
    ([(None, NEWER), ("f2", page("f1", row("Claude says", "x"), more=False))], 3,
     'no known form: "[Claude says 2026-12-01 10:11 UTC]" (line 2 of the page before_id f2): nothing was written', None),
    # a head with an address in it, and one with a secret of letters alone
    ([(None, page("f1", row("Claude at h.test/a/b"), more=False))], 3, "no known form (line 2", None),
    ([(None, page("f1", row("Claude s" + "k-" + "abcdefghij" * 2), more=False))], 3, "no known form (line 2", None),
    ([(None, page("f1", row("Claude", "x")))], 1, "with before_id f1, then", None),
    ([(None, page("f1", row("Claude", "x"))), ("f1", page("f1", row("Claude", "x")))], 3, "lead in a circle", None),
])
def test_take_reads_one_chain(tmp_path, monkeypatch, capsys, world, calls, code, said, words):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url)
    paged(a, "lead/subagents/agent-1", *calls)  # a subagent's transcript is read too
    got, out, err = run(capsys, root, a, "take", "session_01Ab")
    text = a / "memory" / "text" / "session_01Ab.txt"
    assert got == code and said in out, out + err
    assert text.exists() == (words is not None)
    if words:
        assert [body for *_, body in talk_share.memory.blocks_in(text.read_text(encoding="utf-8"))] == words


def raw(first, *events, more=True):
    """The raw answer of the same tool, in the shape measured 30.12.2026: a line break of a text cuts the JSON, the rest is indented."""
    data = ", ".join(json.dumps({"created_at": "2026-12-01T10:11:12.345678Z", who: {"uuid": "u", "internal_anthropic_catchall": held}}
                                if who else held, ensure_ascii=False) for who, held in events)
    ccr = '{"ccr":{"data":[%s], "has_more":%s, "first_id":%s, "last_id":"z"}}' % (data, json.dumps(more), json.dumps(first))
    shown = re.sub(r"<(?=/?[A-Za-z][\w-]+[\s/>])", r"<\\", ccr).replace("\u2028", "\n")
    lines = ['<\\other-session nonce="0" untrusted="true">', "A record (JSON).", *("    " + x for x in shown.split("\n")), '<\\/other-session nonce="0">']
    return "\n".join([talk_share.PAGE + " of another session."] + ["  " + x for x in lines])


def told(*parts):
    return {"message": {"content": list(parts)}}


SAY, USE, OUT = {"type": "text", "text": "raw said"}, {"type": "tool_use", "name": "Bash", "input": {}}, {"type": "tool_result", "content": "o"}


@pytest.mark.parametrize("calls,code,said,words", [
    # a raw page is a link; its texts keep a tag, a line break and a quote; two parts of one event are two rows
    ([(None, NEWER), ("f2", raw("f3", ("user", {"message": {"content": '<task-notification> "a"\n<\\w+> b\u2028c </task>'}}),
                                ("assistant", told(SAY, USE)), ("user", told(OUT)))), ("f3", OLDER)],
     0, "left out: calls 1, tool output 1", ["older", '<task-notification> "a"\n<\\w+> b\nc </task>', "raw said", "newer"]),
    # has_more false ends the chain, with no message too
    ([(None, NEWER), ("f2", raw("f3", ("assistant", told(SAY)), more=False))], 0, "taken: 2 messages", ["raw said", "newer"]),
    ([(None, NEWER), ("f2", raw(None, more=False))], 0, "taken: 1 messages", ["newer"]),
    # a cut text is kept as far as it stands, broken off at an escape too; a cut call, a part, an event of no known kind are counted
    ([(None, raw("f1", ("assistant", {"cut": '{"message":{"content":[{"text":"long <wake>\\nsaid\\u04'}),
                 ("user", {"cut": '{"isSynthetic":true, "message":{"content":"asked \\'}), more=False))],
     0, "left out: none", ["long <wake>\nsaid\n[start only]", "asked \n[start only]"]),
    # a line that ends in `<` is no tag, and `<<\EOF` keeps its own backslash, in a cut text too
    ([(None, raw("f1", ("user", {"message": {"content": "a <\nmost b <<\\EOF c"}}),
                 ("user", {"cut": '{"message":{"content":"a <\\nmost b <<\\\\EOF c'}), more=False))],
     0, "taken: 2 messages", ["a <\nmost b <<\\EOF c", "a <\nmost b <<\\EOF c\n[start only]"]),
    ([(None, raw("f1", ("assistant", {"cut": '{"message":{"content":[{"caller":{"type":"text'}), ("assistant", told({"type": "image"})),
                 ("assistant", told()), ("system", told(SAY)), ("user", {"message": {"content": "asked"}}), more=False))],
     0, "left out: raw events not read 4", ["asked"]),
    # below the latest page: the page form before a later raw one, a short raw one before a longer and later one
    ([(None, NEWER), ("f2", OLDER), ("f2", raw("f3", ("assistant", told(SAY))))], 0, "taken: 2 messages", ["older", "newer"]),
    ([(None, NEWER), ("f2", raw("f3", ("assistant", told(SAY)))), ("f2", raw("f4", ("assistant", told(SAY)), ("assistant", told(SAY)))),
      ("f3", OLDER)], 0, "taken: 3 messages", ["older", "raw said", "newer"]),
    ([(None, NEWER), ("f2", OLDER), ("f2", None)], 0, "taken: 2 messages", ["older", "newer"]),
    ([(None, page("f1", row("Claude", "x"), more=False)), (None, raw("f5", ("assistant", told(SAY))))], 1, "with before_id f5, then", None),
    # a raw page that cannot be read whole is a missing one
    ([(None, NEWER), ("f2", raw("f3", (None, {"assistant": told(SAY)})))], 1, "with before_id f2, then", None),
    ([(None, NEWER), ("f2", raw("f3", (None, {"created_at": "today", "assistant": told(SAY)})))], 1, "with before_id f2, then", None),
    ([(None, NEWER), ("f2", raw(None, ("assistant", told(SAY))))], 1, "with before_id f2, then", None),
    ([(None, NEWER), ("f2", raw("f3", more=None))], 1, "with before_id f2, then", None),
    ([(None, NEWER), ("f2", raw("f3", more=False).replace('"data":[', '"data":['+ "["))], 1, "with before_id f2, then", None),
])
def test_take_reads_a_raw_page(tmp_path, monkeypatch, capsys, world, calls, code, said, words):
    test_take_reads_one_chain(tmp_path, monkeypatch, capsys, world, calls, code, said, words)


def test_which_rows_are_kept(tmp_path, monkeypatch, capsys, world):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url)
    quoted = page("q", row("Claude", "quoted"))
    rows = [row("message to Claude", "see this:", *quoted.split("\n"), "### 7 2026-12-01T10:11 user"),
            row("message to Claude", "<\\system-reminder>", "host", "<\\/system-reminder>"),
            row("message to Claude", "<\\system-reminder>x<\\/system-reminder> walnut <\\w+>", "[\\Subagent hand-back] [\\Subagent", "  [\\harness x]", "[\\w]"),
            row("Claude calls Bash", "ls"), row("tool output", "o"), row("turn ended", "t"), row("tool error", "e"),
            row("turn stopped or failed"),
            row("tool output or message to Claude, start only", "u"),
            row("Claude or its tool call, start only", "cut"), row("Claude", "<\\system-reminder>x<\\/system-reminder>")]
    paged(a, "lead", (None, page("f1", row("Claude says", "x"), more=False)))
    table = (Path(root) / "t.json").read_bytes()
    (Path(root) / "t.json").write_text("{", encoding="utf-8")  # no mask can be made: the line is not shown
    assert "no known form (line 2 of the latest page): nothing" in run(capsys, root, a, "take", "session_01Ab")[1]
    (Path(root) / "t.json").write_bytes(table)
    paged(a, "lead", (None, page("f1", *rows, more=False)))
    out = run(capsys, root, a, "take", "session_01Ab")[1]
    assert out.splitlines()[-1] == ("left out: calls 1, host text 1, tool error 1, tool output 1, "
                                    "tool output or message to Claude 1, turn ended 1, turn stopped or failed 1")
    got = list(talk_share.memory.blocks_in((a / "memory" / "text" / "session_01Ab.txt").read_text(encoding="utf-8")))
    assert [role for _, _, role, _ in got] == ["user", "user", "assistant", "assistant"]
    assert got[0][3].startswith("see this:\n" + talk_share.PAGE) and got[0][3].endswith("\n ### 7 2026-12-01T10:11 user")
    assert got[1][3] == "<system-reminder>x</system-reminder> walnut <\\w+>\n[Subagent hand-back] [\\Subagent\n  [harness x]\n[\\w]" and got[2][3] == "cut\n[start only]"
    # the taken text is memory's own form: it is sent and found
    assert run(capsys, root, a, "send")[1].startswith("sent: 1 texts;") and held(url) == ["text/session_01Ab.txt"]
    assert "session_01Ab.txt:" in run(capsys, root, a, "find", "--ru", "none", "--en", "walnut")[1]


def test_a_taken_text_is_written_once(tmp_path, monkeypatch, capsys, world):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url)
    lines = []
    for n, rows in enumerate(([], [row("Claude", "a long walnut")], [row("Claude", "a"), row("Claude", "more")])):
        paged(a, "lead", (None, page("f%d" % n, *rows, more=False)))
        code, out, _ = run(capsys, root, a, "take", "session_01Ab")
        lines.append((code, out.splitlines()[0]))
    assert lines == [(0, "session_01Ab: no message: nothing was written"), (0, "session_01Ab: taken: 1 messages"),
                     (0, "session_01Ab: its text stands here: a taken text is written once")]
    assert "a long walnut" in (a / "memory" / "text" / "session_01Ab.txt").read_text(encoding="utf-8")


def test_a_text_written_while_the_pages_are_read_stays(tmp_path, monkeypatch, capsys, world):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url)
    paged(a, "lead", (None, page("f1", row("Claude", "a"), more=False)))
    path, real = a / "memory" / "text" / "session_01Ab.txt", talk_share.pages_of
    monkeypatch.setattr(talk_share, "pages_of", lambda ids: (real(ids), lay(path, version(2)))[0])
    assert "its text stands here" in run(capsys, root, a, "take", "session_01Ab")[1]
    assert path.read_text(encoding="utf-8") == version(2)


def lay(path, text):
    """`put` ends a line as the computer does; a text of the memory has LF alone, else its headers are not seen."""
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8", newline="\n")


def branch_holds(tmp_path, url, files):
    """The branch forge-talks made to hold exactly `files`."""
    work = tmp_path / ("work%d" % len(list(tmp_path.glob("work*"))))
    for name, text in files.items():
        lay(work / name, text)
    git(url, "--work-tree=%s" % work, "add", "-A")
    git(url, "--work-tree=%s" % work, "commit", "-q", "-m", "texts")
    git(url, "update-ref", "refs/heads/forge-talks", "HEAD")


def test_missing_and_what_take_refuses(tmp_path, monkeypatch, capsys, world):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url)
    assert run(capsys, root, a, "missing")[0] == 3  # no origin/main
    for ids in (["01Old", "01Sent"], ["01Here"], ["01New", "01Old", "01New"]):
        git(Path(root) / ".git", "commit", "-q", "--allow-empty", "-m",
            "\n".join("https://claude.ai/code/session_" + x for x in ids))
    git(Path(root) / ".git", "update-ref", "refs/remotes/origin/main", "HEAD")
    assert run(capsys, root, a, "missing")[1] == "session_01New\nsession_01Old\nsession_01Here\nsession_01Sent\n"
    branch_holds(tmp_path, url, {"cloud/session_01Sent": "u-1"})
    put(a / "memory" / "text" / "session_01Here.txt", "form 3")
    assert run(capsys, root, a, "missing") == (0, "session_01New\nsession_01Old\n", "")
    code, out, _ = run(capsys, root, a, "take", "session_01Sent", "session_01New")
    assert code == 3 and "session_01Sent: the branch holds its cloud/ file" in out
    assert "session_01New: a page is missing" in out
    assert run(capsys, root, a, "take", "session_01New", "cse_01Ab")[0] == 3
    put(store(a) / "setting.json", {"repository": url + "-gone"})
    for args in (["missing"], ["take", "session_01Ab"]):
        code, out, err = run(capsys, root, a, *args)
        assert code == 3 and out == "" and "git cannot open the repository" in err and url not in err


@pytest.mark.parametrize("branch,here,sent,left,kept", [
    ({}, "one", 1, "one", "one"),
    ({"session_01Ab": "one"}, None, 0, "one", "one"),  # another computer took it
    ({"session_01Ab": "one"}, "one two three", 0, "one", "one two three"),  # both took it: each keeps its own
    ({"session_01Ab": "one two three"}, "one", 0, "one two three", "one"),
    ({"session_01Ab": "one", "u-1": "one two"}, "one", 0, "one", "one"),  # the session has sent its own text since
])
def test_nothing_replaces_or_removes_a_taken_text(tmp_path, monkeypatch, capsys, world, branch, here, sent, left, kept):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url)
    texts = {sid: version(len(said.split())) for sid, said in branch.items()}
    if branch:
        branch_holds(tmp_path, url, dict({"text/%s.txt" % sid: text for sid, text in texts.items()}, **{"cloud/session_01Ab": "u-1"}))
    path = a / "memory" / "text" / "session_01Ab.txt"
    if here:
        lay(path, version(len(here.split())))
    for _ in range(2):
        out = run(capsys, root, a, "send")[1]
        assert out.startswith("sent: %d texts;" % sent)
        sent = 0
    count = lambda text: len(list(talk_share.memory.blocks_in(text)))
    assert count(shown(url, "session_01Ab") + "\n") == len(left.split())
    assert count(path.read_text(encoding="utf-8")) == len(kept.split())


def test_take_reads_no_page_of_a_text_in_the_branch(tmp_path, monkeypatch, capsys, world):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url)
    branch_holds(tmp_path, url, {"text/session_01Ab.txt": version(1)})
    paged(a, "lead", (None, page("f1", row("Claude", "x"), more=False)))
    assert "stands in the branch" in run(capsys, root, a, "take", "session_01Ab")[1]
    assert not (a / "memory" / "text" / "session_01Ab.txt").exists()


def test_missing_names_what_the_app_said_this_project_started(tmp_path, monkeypatch, capsys, world):
    root, url = world
    a = joins(tmp_path, monkeypatch, "a", url)
    git(Path(root) / ".git", "commit", "-q", "--allow-empty", "-m", "https://claude.ai/code/session_01Both")
    git(Path(root) / ".git", "update-ref", "refs/remotes/origin/main", "HEAD")
    note = lambda sid, turn="its first turn": (
        '<system-reminder>\nThe cloud session for task task_1 ("a (b)") ended %s. That does not mean '
        "the task is done. list_events takes session_id session_%s; if not.\n</system-reminder>" % (turn, sid))
    late = "2026-12-02T10:11:00Z"
    queued = {"type": "queued_command", "origin": {"kind": "human"}, "prompt": [{"type": "text", "text": note("01Queued")}]}
    session(a, "s-a", *talk(root, note("01Old") + "\n" + note("01Both") + "\nher words"),
            {"type": "attachment", "cwd": root, "timestamp": late, "attachment": queued},
            *talk(root, "she quotes " + note("01Quoted")), *talk(root, note("01Summary"), isCompactSummary=True),
            *talk(root, note("01Meta"), isMeta=True),
            *talk(root, [{"type": "tool_result", "content": note("01Tool")}]),
            {"type": "assistant", "message": {"role": "assistant", "content": note("01Said")}})
    session(a, "s-else", *talk(str(tmp_path.parent), note("01Else")))
    session(a, "s-b", *talk(root, note("01Wrote", "a turn after your message"), timestamp="2026-12-01T11:11:00Z"))  # its only note
    kept = a / "memory" / "claude-projects" / "p"  # the archive's copies of transcripts the host no longer has, one cut
    kept.mkdir(parents=True)
    packed = lzma.compress("\n".join(map(json.dumps, talk(root, note("01Archived"), timestamp="2026-11-30T10:11:00Z"))).encode())
    (kept / "s-gone.jsonl.xz").write_bytes(packed)
    (kept / "s-cut.jsonl.xz").write_bytes(packed[:20])
    put(a / "memory" / "manifest.jsonl", "\n".join(
        json.dumps({"store": "claude-projects", "rel": "p/%s.jsonl" % name, "size": 1, "mtime": 1}) for name in ("s-cut", "s-gone")))
    assert run(capsys, root, a, "missing") == (0, "session_01Both\nsession_01Queued\nsession_01Wrote\nsession_01Old\nsession_01Archived\n",
                                                "talks: a text is skipped: a transcript cannot be read\n")
