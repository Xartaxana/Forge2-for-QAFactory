# card: L-705ZSB
"""The first meeting of two files and the data file's keys, as pure functions: phase 3 spec, section 5."""
import json
import os
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
import install_joins as joins
import page_merge
import start_project

MARK = b"\xef\xbb\xbf"
HEAD = b"*.tmp\n# project lines\n"
OWN = ("forge/**", ".claude/**", ".codex/**", "CLAUDE.md", "AGENTS.md", "logs/**")
TAIL = "".join("%s -text\n" % name for name in OWN).encode()


# expected from: section 5, the first table; every line of the project stands
@pytest.mark.parametrize("path,mine,theirs,after", [
    ("CLAUDE.md", b"a\nb\n", b"f\n", b"a\nb\n\nf\n"),
    ("AGENTS.md", MARK + b"a\r\nb", b"f\n", MARK + b"a\nb\n\nf\n"),
    ("CLAUDE.md", b"", b"f\n", b"f\n"),
    (".gitignore", MARK + b"!x.tmp\r\nown", HEAD, HEAD + b"!x.tmp\nown\n"),
    (".gitignore", b"", HEAD, HEAD),
    (".gitattributes", MARK + b"* text=auto\r\n", HEAD, HEAD + b"* !text\n* text=auto\n" + TAIL),
    (".gitattributes", None, HEAD, HEAD + b"* !text\n" + TAIL),
])
def test_join(path, mine, theirs, after):
    assert joins.KINDS[path](path, mine, theirs) == (after, [])


# expected from: section 5 (the marker, a JSON file that does not parse) and section 8 (a page that is no text)
@pytest.mark.parametrize("path,mine,said", [
    (".gitignore", MARK + b"# project lines\r\nkeep\n", "holds the line '# project lines' already"),
    (".gitattributes", b"a\n# project lines\n", "holds the line '# project lines' already"),
    (".claude/settings.json", b"{", "mine is no hook file"),
    (".codex/hooks.json", b"", "mine is no hook file"),
    ("CLAUDE.md", b"\xff\n", "CLAUDE.md: a text is not UTF-8"),
])
def test_join_refused(path, mine, said):
    with pytest.raises(page_merge.Cannot, match=said.replace("*", "[*]")):
        joins.KINDS[path](path, mine, b"f\n")


def test_join_hooks():  # expected from: section 5: the project's stays, the rest comes, a clash is named; disableAllHooks too
    path = ".claude/settings.json"
    mine = b'{"model": "a", "disableAllHooks": true, "hooks": {"Stop": [{"hooks": [{"command": "own.py"}]}]}}'
    theirs = b'{"model": "b", "hooks": {"PreCompact": [{"hooks": [{"command": "bake.py"}]}]}}'
    after, notes = joins.KINDS[path](path, MARK + mine.replace(b", ", b",\r\n"), theirs)
    doc = json.loads(after.decode())
    assert doc["model"] == "a" and doc["disableAllHooks"] is True
    assert sorted(doc["hooks"]) == ["PreCompact", "Stop"]
    for said in ('stays yours: %s: model: "a"', 'does not come: %s: model: "b"', "stays yours: %s: disableAllHooks: true"):
        assert said % path in notes
    again = theirs.replace(b", ", b",\r\n")
    assert joins.KINDS[path](path, again, theirs)[0] == again  # nothing comes: byte for byte


def test_rule_line_twice():  # expected from: a page that already holds a line of the forge keeps both, and it is said
    assert joins.KINDS["AGENTS.md"]("AGENTS.md", b"rule\n", b"rule\n") == (b"rule\n\nrule\n", ["stands twice: AGENTS.md: rule"])


def data(eol):
    """A data file without the keys `results` and `plan_page`, with one the release does not know."""
    text = start_project.data_text("Bread", "en").replace('  "results": [],\n', "").replace('  "plan_page": null,\n', "")
    return text.replace('  "rates": null,', '  "rates": "r.json",\n  "old_key": 1,').replace("\n", eol).encode()


# expected from: section 5, The data file, and the parts table: keys written or set, every other byte equal
@pytest.mark.parametrize("eol", ["\n", "\r\n"])
def test_parts_and_keys(eol):
    raw = data(eol)
    after, refused, notes = joins.data_file(raw, {"price_module": "forge/api.py", "plan_page": "p.md"}, {"r.json"}, set())
    want = raw.replace(b'"price_module": null', b'"price_module": "forge/api.py"').replace(b'"rates": "r.json"', b'"rates": null')
    at = want.rindex(b"}")
    added = ',%s  "plan_page": "p.md",%s  "results": []%s' % (eol, eol, eol)
    assert after == want[:at].rstrip() + added.encode() + want[at:] and not refused, after
    assert any("new in forge/project/project.json: results: []" in note for note in notes)
    kept, _, notes = joins.data_file(after, {}, set(), {"forge/api.py"})
    assert kept == after and "key price_module of forge/project/project.json names forge/api.py" in notes[0]


@pytest.mark.parametrize("old,new,set_keys,said", [
    ('  "chat_language": "en",\n', "", {}, 'lacks the key chat_language (the language'),
    ('"price_module"', '"price\\u005fmodule"', {"price_module": "a.py"}, 'put these lines in by hand: "price_module": "a.py"'),
])
def test_keys_refused(old, new, set_keys, said):  # expected from: section 5: a needed value, and a change that cannot be made
    raw = start_project.data_text("Bread", "en").replace(old, new).encode()
    refused = joins.data_file(raw, set_keys, set(), set())[1]
    assert any(said in line for line in refused), refused


def test_unknown_parts():  # expected from: section 5: a word that is no part, core and page among them
    said = joins.unknown_parts([{"id": "api"}], ["core", "api", "api", "page"])
    assert [line.split()[0] for line in said] == ["core", "page"] and "the parts: api;" in said[0]
