# card: L-737ZSB
"""Tests of models.py, strongest first: the rows of section 3.5 of the draft 20261229-models-one-file.
expected from: its sections 2 (the file's rules) and 3.1 (the bytes, the lines, the exits); expected bytes are written by hand."""
import json
import os
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
import models
import project

BOM = b"\xef\xbb\xbf"
SET, TOML, PAGE = ".claude/settings.json", ".codex/config.toml", ".claude/agents/scout.md"
HOOK = BOM + b'{\r\n  "hooks": [{"model": "a"}],\r\n  "model": %s\r\n}\r\n'
TABLE = b's = """\nmodel = "a"\n"""\nmodel = %s\n[t]\nmodel = "a"\n'
CLOSES = b's = """x\nmodel = """\nmodel = %s\n'
HEAD = b"---\r\nname: scout\r\nmodel: %s # why\r\n---\r\nmodel: x\r\n"


@pytest.mark.parametrize("path, raw, old, value, new", [
    (SET, HOOK, b'"a"', "a/b/c:free", b'"a/b/c:free"'),
    (TOML, TABLE, b'"a"', "opus[1m]", b'"opus[1m]"'),
    (TOML, BOM + b"model = %s\n", b"'a'", "b", b'"b"'),
    (TOML, b"  model = %s # c\n", b'"a"', "b", b'"b"'),
    (TOML, CLOSES, b'"a"', "b", b'"b"'),
    (PAGE, HEAD, b"opus", "@x/y", b'"@x/y"'),
    (PAGE, HEAD, b'"opus"', "a/b/c:free", b"a/b/c:free"),
    (PAGE, HEAD, b"opus", "Null", b'"Null"'),  # YAML would read a null and a number
    (PAGE, HEAD, b"opus", "123", b'"123"'),
    (PAGE, b"---\nname: scout\n---\n%s\n", b"model: x", "b", None),  # no model in the head: no line is added
    (TOML, b'm = { model = "a" }\n%s', b"", "b", None),
    (TOML, b'"model" = %s\n', b'"a"', "b", None),  # a model that no form finds: refused, not guessed
])
def test_swapped(path, raw, old, value, new):
    if new is None:
        with pytest.raises(project.Broken):
            models.swapped(path, raw % old, value)
    else:
        assert models.swapped(path, raw % old, value) == raw % new


def good():
    return {"schema": "models/1", "in_use": "claude",
            "claude": dict.fromkeys(models.ROLES, "opus"), "codex": dict.fromkeys(models.ROLES, "gpt"),
            "api": dict.fromkeys(models.ROLES, "first/big-1"),
            "services": {"first": {"upstream": "https://api.first.example/v1", "key_env": "FIRST_KEY"},
                         "second": {"upstream": "http://127.0.0.1:8080/v1", "key_env": "SECOND_KEY"}}}


def put(*path, value):
    def change(doc):
        for name in path[:-1]:
            doc = doc[name]
        doc[path[-1]] = value
    return change


RUN = "0123456789abcdef" * 2
SK = "sk-planted"


@pytest.mark.parametrize("change, word, planted", [
    (b"", "empty", None),
    (b"{", "not valid JSON", None),
    (b"[]", "must be an object", None),
    (b'{"api": 1, "api": 2}', "the key api stands twice", None),
    (lambda d: d["claude"].pop("scout"), "claude: lacks the field scout", None),
    (put("codex", "cook", value="a"), "holds the extra field cook", None),
    (put("extra", value=1), "holds the extra field extra", None),
    (put("a-planted-name-1", value=1), "holds the extra field (a long name, not printed)", "planted"),
    (put("services", "first", "a-planted-name-1", value=1), "first: holds the extra field (a long", "planted"),
    (b'{"a-planted-name-1": 1, "a-planted-name-1": 2}', "the key (a long name, not printed) stands twice", "planted"),
    (put("services", "a-planted-name-1", value={}), "a service name must be", "planted"),
    (put("schema", value="models/2"), "must be the text models/1", None),
    (put("in_use", value=5), "must be claude or api", None),
    (put("claude", value=None), "claude: must be an object", None),
    (put("claude", "lead", value=""), "must be a model id or null", None),
    (put("claude", "lead", value=" "), "must be a model id or null", None),
    (put("claude", "lead", value="a:"), "must be a model id or null", None),
    (put("claude", "lead", value=SK), "claude: lead: looks like a key", SK),
    (put("codex", "lead", value=RUN), "looks like a key", RUN),
    (put("services", SK, value={}), "looks like a key", SK),
    (put("claude", RUN, value="a"), "a long name, not printed", RUN),
    (put("services", "first", "key_env", value="abc-planted"), "first: key_env: must be a variable name", "abc-planted"),
    (put("services", "first", "key_env", value="A" + RUN.upper()), "first: key_env: must be a variable name", RUN.upper()),
    (put("services", "Up", value={}), "a service name must be", None),
    (put("services", "first", "upstream", value="http://planted.example/v1"), "first: upstream must be https", "planted"),
    (put("services", "first", "upstream", value="https://u:planted@h/"), "first: upstream must be https", "planted"),
    (put("services", "second", "key_env", value="FIRST_KEY"), "two services name one key_env", None),
    (put("api", "lead", value="third/m"), "lead: its service does not stand in services", "third/m"),
    (put("api", "lead", value="first/"), "lead: nothing after the slash", None),
    (put("claude", "scout", value=None), "scout: null in one of claude and api", None),
    (put("api", "scout", value=None), "scout: null in one of claude and api", None),
    (lambda d: d.update(api={}, in_use="api"), "in_use is api and the table api is empty", None),
])
def test_parse_refuses(change, word, planted):
    doc = good()
    if not isinstance(change, bytes):
        change(doc)
    found, fault = models.parse(change if isinstance(change, bytes) else json.dumps(doc).encode())
    assert found is None and word in fault
    assert planted is None or planted not in fault


def test_parse_takes_a_sound_file():
    assert models.parse(json.dumps(good()).encode())[1] == ""
    assert models.parse(b"\xef\xbb\xbf" + json.dumps(good()).encode())[1] == ""  # as Notepad saves it


FORMS = {".json": '{"model": "%s"}\n', ".md": "---\nmodel: %s\n---\nbody\n", ".toml": 'model = "%s"\n'}


def write(root, path, text):
    name = root / path
    name.parent.mkdir(parents=True, exist_ok=True)
    name.write_bytes(text.encode())


def place(root, path, model):
    write(root, path, FORMS[os.path.splitext(path)[1]] % model)


@pytest.fixture
def tree(tmp_path):
    """Twelve places that all name `old`, and a file that wants `new` in each."""
    doc = good()
    doc.update(claude=dict.fromkeys(models.ROLES, "new"), codex=dict.fromkeys(models.ROLES, "new"), api={})
    for path in models.PLACES:
        place(tmp_path, path, "old")
    write(tmp_path, models.REL, json.dumps(doc))
    return tmp_path


def run(root, command, capsys):
    code = models.main([command, "--root", str(root)])
    return code, capsys.readouterr().out


def held(root):
    return {str(p.relative_to(root)): p.read_bytes() for p in root.rglob("*") if p.is_file()}


def test_apply_writes_nothing_when_one_place_is_cut(tree, capsys):
    write(tree, ".codex/agents/scout.toml", 'model = "old')
    before = held(tree)
    code, out = run(tree, "apply", capsys)
    assert code == 1 and ".codex/agents/scout.toml: not valid TOML; door: mend it" in out
    assert held(tree) == before


@pytest.mark.skipif(os.name == "nt", reason="Windows keeps no such mode")
def test_apply_keeps_the_mode_and_a_file_beside(tree, capsys):
    os.chmod(tree / SET, 0o600)
    write(tree, SET + ".forge-new", "own")
    assert run(tree, "apply", capsys)[0] == 0
    assert os.stat(tree / SET).st_mode & 0o777 == 0o600 and (tree / (SET + ".forge-new")).read_text() == "own"


def test_check_apply_check(tree, capsys):
    doc = good()
    doc["claude"] = dict.fromkeys(models.ROLES, "new")
    doc["claude"]["scout"] = doc["api"]["scout"] = None
    doc["codex"] = dict.fromkeys(models.ROLES, "cx")
    write(tree, models.REL, json.dumps(doc))
    code, out = run(tree, "check", capsys)
    assert code == 1 and "door: python -B forge/tools/models.py apply writes new; to keep old" in out
    assert run(tree, "apply", capsys)[0] == 0
    assert run(tree, "check", capsys) == (0, "models: green, 12 places, 1 left as they are\n")
    assert (tree / PAGE).read_text() == FORMS[".md"] % "old"
    doc["in_use"] = "api"
    write(tree, models.REL, json.dumps(doc))
    codex = {p: (tree / p).read_bytes() for p in models.CODEX.values()}
    assert run(tree, "apply", capsys)[0] == 0
    assert (tree / SET).read_text() == FORMS[".json"] % "first/big-1"
    assert {p: (tree / p).read_bytes() for p in models.CODEX.values()} == codex
    assert "HAIKU" not in run(tree, "show", capsys)[1]  # the scout is null


def test_apply_stopped_half_way_ends_on_a_second_run(tree, capsys, monkeypatch):
    real, calls = os.replace, []

    def second_fails(src, dst):
        calls.append(dst)
        if len(calls) == 2:
            raise PermissionError(13, "denied")
        real(src, dst)

    monkeypatch.setattr(os, "replace", second_fails)
    code, out = run(tree, "apply", capsys)
    assert code == 1 and "stopped at .claude/agents/architect.md: denied; written: .claude/settings.json; door: run" in out
    monkeypatch.setattr(os, "replace", real)
    assert run(tree, "apply", capsys)[0] == 0
    assert run(tree, "check", capsys)[0] == 0


def test_made_of_what_stands():
    files = {path: (FORMS[os.path.splitext(path)[1]] % "a").encode() for path in models.PLACES}
    files[models.CLAUDE["scout"]] = None
    files[models.CLAUDE["critic"]] = b"no head\n"
    files[models.CODEX["builder"]] = b'model = "'
    files[models.CODEX["scout"]] = b'model = "sk-planted"\n'
    doc, fault = models.parse(models.made(files))
    assert fault == ""
    assert doc["claude"] == {**dict.fromkeys(models.ROLES, "a"), "scout": None, "critic": None}
    assert doc["codex"] == {**dict.fromkeys(models.ROLES, "a"), "builder": None, "scout": None}


def test_files_of_reads_the_disk(tree):
    os.remove(tree / PAGE)
    files = models.files_of(str(tree))
    assert json.loads(models.made(files))["claude"] == {**dict.fromkeys(models.ROLES, "old"), "scout": None}
    assert models.nulls(files) == []  # a file that is not there needs no word
    write(tree, PAGE, " " * (project.LIMIT + 1))
    assert len(models.nulls(models.files_of(str(tree)))) == 1


@pytest.mark.parametrize("path, text, word", [
    (models.REL, None, "absent; door: restore it from git"),
    (models.REL, " " * (project.LIMIT + 1), "over %d bytes; door: mend that line" % project.LIMIT),
    (PAGE, None, "scout.md: is not there; door: bring it back from git, or write null for scout in the table claude"),
    (PAGE, "---\nname: s\n---\n", "scout.md: holds no model; door: write a model into it by hand, or write null for scout"),
    (PAGE, "---\nmodel: null # why\n---\n", "scout.md: holds no model"),  # YAML's null
    (PAGE, "---\nmodel: a\nmodel: b\n---\n", "holds two model lines"),
    (PAGE, FORMS[".md"] % "sk-planted", "has (looks like a key, not printed)"),
])
def test_check_names_what_it_cannot_judge(tree, capsys, path, text, word):
    os.remove(tree / path)
    if text is not None:
        write(tree, path, text)
    code, out = run(tree, "check", capsys)
    assert code == 1 and word in out and "planted" not in out
