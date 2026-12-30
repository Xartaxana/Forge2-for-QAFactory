# card: L-730SKE
"""The texts sent to a private repository: here a bare repository in tmp_path, each computer a home and a memory folder of its own.

expected from: forge/specs/20261230-talk-texts-share-spec.md (The mask, `send` 1-8, `find`, Edges); the mask's rows are the
findings of forge/specs/reviews/20261230-talk-texts-share-plan-review.md, F1 and F2."""
import json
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
                  "remote: see %s/security" % url[:-4], "git@github.com:%s: closed" % path):
        said = talk_share.unaddressed(talk_share.memory.Refuse("the push failed (%s)" % words), url, path)
        assert "someowner" not in said and "private-t" not in said and said.startswith("the push failed (")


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
    ("cse_01Ab", False, "the form cse_: do not take this session"),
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
    assert held(url) == ["cloud/%s" % sid] * marked + ["text/s-b.txt", "text/u-1.txt"]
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
    assert not marked or git(url, "show", "forge-talks:cloud/%s" % sid) == "u-2"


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
