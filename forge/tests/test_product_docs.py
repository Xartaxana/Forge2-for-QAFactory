# card: L-686DJU
"""The product documentation tool over its own small product in a temporary folder.
expected from: forge/specs/20261227-product-docs-tool-spec.md, sections 5.1 to 5.5, 6.1 to 6.5, 6A.2, 7 and 10; for `readme`, forge/specs/20261227-release-readme-spec.md, sections 2, 3, 7 and 8."""
import json
import os
import subprocess
import sys

import pytest
from helpers import data_file as project_file, symlink_to

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
import product_docs

PROG = r"""import sys
sys.stderr.write("noise\nusage: tool orders add <x> | list2 [--by <a|b>] | orders up-all\nusage: tool stop\n")
sys.exit(2)
"""
CLI = {"from": "command", "command": [sys.executable, "prog.py"], "cwd": ".",
       "line": r"^usage: tool (\S+) ?(.*)$", "sub": r"(?:^|\| )(?:{name} )?([A-Za-z_][\w-]*)"}
ROLE = {"from": "role", "list": "screens.md", "line": "^- (.+)$"}
BLOCK = "<!-- generated: cli -->\n```text\nusage: tool orders add <x> | list2 [--by <a|b>] | orders up-all\nusage: tool stop\n```\n<!-- /generated -->\n"
LOOSE = "<!-- /generated -->\n" + BLOCK.replace("cli", "ghost") + "<!-- generated: cli -->\n<!-- generated: other -->\n<!--generated:x-->\n"


def data(kind=CLI, built=True, page=None, **kinds):
    block = {"kind": "cli", **({"page": page} if page else {})}
    return {"built": built, "pages": {"files": ["docs/**/*.md"]}, "kinds": kinds or {"cli": kind},
            "blocks": {} if kinds else {"cli": block}}


DRY = data(built=False, screens={**ROLE, "list": "docs/screens.md"})
ORDERS = {"docs/screens.md": "- Orders\n"}
TABLED = {**data(), "blocks": {"t": {"table": "t.json", "rows": "rows", "columns": {"a": "A", "b": "B"}}}}
FAULTY = {**data(), "blocks": {"gone": {"table": "t.json", "rows": "rows", "columns": {"c": "C"}},
                               "bad": {"table": "prog.py", "rows": "rows", "columns": {"a": "A"}}, "both": {"kind": "cli", "table": "t.json"}}}
CELLS = {"t.json": json.dumps({"rows": [{"a": "x|y\n z", "b": ["p", "q"]}, {"a": 2, "b": None}, {"a": "v.*.b, v.*.c_d `~$", "b": r"_x_ <n> [l](u) &lt; \|"}]}),
         "docs/a.md": "<!-- generated: t -->\n\n| A | B |\n| --- | --- |\n| x\\|y z | p, q |\n| 2 |  |\n"
                      r"| v.\*.b, v.\*.c_d \`\~\$ | \_x\_ \<n> \[l](u) \&lt; \\\| |" "\n\n<!-- /generated -->\n"}
RELEASE = {**data(), "release": {"overview": "README.md", "title": r"^# P (\d+\.\d+)$", "systems": "bin",
                                 "start": ["## Get {version}\r\n", "Systems: {systems}. [Go](package/docs/a.md)."]}}
README = "readme --package rel/package --notes n.md --out rel/README.md --version 2.0"
SHIP = {"rel/package/README.md": "# Overview\n\nSee [page](docs/a.md#t).\n", "rel/package/docs/a.md": "a",
        "rel/package/bin/x-1/p": "", "rel/package/bin/y-2/p": "", "n.md": "# P 2.0\n\nNew.\n\n---\n"}
# (id, data, files, command, exit code, texts that must stand, texts that must not)
ROWS = [
    ("prose over a line break", data(screens=ROLE), {"screens.md": "- Order view\n- Refunds\n- Stock\n", "docs/a.md": "Order\nview Stock-take\n<!-- generated: x -->\nRefunds\n<!-- /generated -->\n"},
     "complete", 0, ["named 1 of 3", "unnamed: Refunds", "unnamed: Stock"], []),
    ("prose unknown", data(screens=ROLE), {"screens.md": "- x\n", "docs/a.md": "<!-- /generated -->\n"}, "complete", 2, ["a.md line 1: closed with no open block; run blocks first"], ["complete:"]),
    ("every item would count", data({**ROLE, "named": "x"}), {"screens.md": "- x\n"}, "complete", 2, ["no {item}", "kinds not judged: cli"], []),
    ("dry S2", data(screens={**ROLE, "list": "docs/screens.md"}), ORDERS | {"docs/orders.md": "The Orders screen\n"}, "complete", 0, ["screens: named 1 of 1"], []),
    ("table cells", TABLED, CELLS, "blocks", 0, ["same: docs/a.md t"], []),
    ("table faults", FAULTY, CELLS, "blocks", 2, ["t.json: column c", "prog.py: not valid UTF-8 JSON", "block both: "], []),
    ("a table row under a mark", {**TABLED, "built": False, "kinds": {"cli": {**CLI, "line": "(["}},
      "blocks": {"t": {"table": "t.json"}, "u": {"table": "t.json", "rows": "rows", "columns": {"a": 1}}, "v": {"kind": "cli"}}},
     {}, "blocks", 2, ["blocks.t: key rows", "blocks.u.columns: key a", "kinds.cli.line"], ["not placed yet"]),
    ("lists that are there and unreadable", data(built=False, a={**ROLE, "list": "docs"}, b={"from": "files", "files": ["prog.py/*.md"], "item": "^(x)$"}),
     {"docs/a.md": "x\n"}, "inventory", 2, ["kind a: docs: ", "kind b: prog.py: "], ["nothing yet"]),
    ("live texts", {**data(ROLE), "texts": {"files": ["docs/*.md", "nothing/*.md"], "except": "skip", "elsewhere": ["the site"],
                                           "records": [{"file": "w.json", "list": "r", "id": "id", "state": "s", "live": ["open"], "doc": "doc", "prefix": "docs/", "match": "docs/*.md"}]}},
     {"screens.md": "- x\n", "docs/a.md": "t", "docs/skip.md": "t", "w.json": json.dumps({"r": [
         {"id": i, "s": s, "doc": d} for i, s, d in (("A", "open", "a.md"), (7, "open", "a.md"), ("C", "open", None), ("D", "open", "sub/d.md"), (None, "open", "gone.md"), ("G", "open", "dir.md"), ("F", "done", "f.md"))]}), "docs/dir.md/x": ""},
     "inventory", 0, ["text: docs/*.md: yes, 1 files", "text: nothing/*.md: no, 0 files", "texts: 1 files\n  docs/a.md\n", "a role reads: the site",
                      "records of w.json: 6 live of 7, 3 documents, 2 live name none that fits docs/*.md", "docs/a.md: yes (A, 7)", "docs/gone.md: no (no id)", "docs/dir.md: no (G)"], []),
    ("no records file", {**data(ROLE), "texts": {"files": [], "elsewhere": ["the site"], "records": [{"file": "w.json", "list": "r", "id": "id", "state": "s", "live": [], "doc": "d", "match": "*"}]}},
     {"screens.md": "- x\n"}, "inventory", 2, ["cannot judge: texts.records: w.json: absent", "a role reads: the site"], []),
    ("one snapshot for two blocks", {**data({**CLI, "command": [sys.executable, "count.py"]}), "blocks": {"cli": {"kind": "cli"}, "two": {"kind": "cli"}}},
     {"count.py": "open('n', 'a').write('.'); print('usage: tool go' + str(len(open('n').read())))\n",
      "docs/a.md": "".join("<!-- generated: %s -->\n```\nusage: tool go1\n```\n<!-- /generated -->\n" % name for name in ("cli", "two"))},
     "blocks", 0, ["2 compared, 0 different"], []),
    ("one refusal for two blocks", {**data({**CLI, "command": [sys.executable, "count.py"]}), "blocks": {"cli": {"kind": "cli"}, "two": {"kind": "cli"}}},
     {"count.py": "open('n', 'a').write('.'); print('start' + str(len(open('n').read())))\n"}, "blocks", 2, ["block cli: ", "block two: ", "start1"], ["start2"]),
    ("absent program", data({**CLI, "command": ["no-such-program"]}, built=False), {"docs/a.md": BLOCK}, "blocks", 2, ["block cli: no-such-program"], ["same:"]),
    ("faults under marks", data(built=False, a={"from": "comand"}, b={**ROLE, "line": "(["}, c={"from": "files", "files": ["*.md"], "item": "^(x)$"}), ORDERS | {"screens.md": "- x\n"},
     "inventory", 2, ["from comand", "kinds.b.line", "kinds.c.item"], ["nothing yet"]),
    ("no known line", data({**CLI, "line": "^nothing (x) (y)$"}), {}, "blocks", 2, ["no known line: noise"], []),
    ("command and role", data(cli=CLI, screens=ROLE), {"screens.md": "- Orders\n* Refunds\n1. Stock\n"}, "inventory", 0,
     ["  orders add\n  orders list2\n  orders up-all\n  stop\n", "screens: 1 items, 2 lines not read", "not read: * Refunds", "not read: 1. Stock", "not read: noise"], []),
    ("one list empty", data(cli=CLI, screens=ROLE), {"screens.md": "none\n"}, "inventory", 2, ["cli: 4 items", "kind screens: the list is empty"], []),
    ("bad marks", data(), {"docs/a.md": LOOSE}, "blocks", 1,
     ["no such block", "opened inside block cli", "not a mark in the one form", "opened and never closed", "closed with no open block"], []),
    ("changed line", data(), {"docs/a.md": BLOCK.replace("tool stop", "tool halt"), "docs/b.md": BLOCK.replace("```text", "````text")}, "blocks", 1, ['"usage: tool halt", source has "usage: tool stop"; door: product_docs.py blocks --write', "docs/b.md::cli differs"], []),
    ("placed page lacks it", data(page="docs/a.md"), {"docs/a.md": "text\n"}, "blocks", 1, ["docs/a.md::cli missing"], []),
    ("not built yet", data(page="docs/a.md", built=False), {"docs/a.md": "text\n"}, "blocks", 0, ["not placed yet: cli"], ["missing"]),
    ("fenced and foreign", data(), {"docs/a.md": "~~~~\n" + BLOCK + "~~~~\n<!-- generated by a tool -->\n"}, "blocks", 0,
     ["not placed yet: cli (2 lines ready)", "0 compared"], ["new:"]),
    ("after a fence on a list marker's line", data(), {"docs/a.md": "- ```sh\n  run\n  ```\n" + BLOCK}, "blocks", 0,
     ["same: docs/a.md cli"], []),
    ("what is ignored", data(), {"docs/a.md": BLOCK.replace("```text", "\n```sh").replace("\n", "  \r\n")}, "blocks", 0, ["same: docs/a.md cli"], []),
    ("timeout is no limit", data(a={**CLI, "timeout_s": "300"}, b={**CLI, "timeout_s": 0}, built=False), {}, "inventory", 2, ["kinds.a: key timeout_s", "kinds.b: command"], []),
    ("source breaks a block", data(ROLE), {"screens.md": "-  ```\n"}, "blocks", 2, ["would break the block"], []),
    ("dry S0", DRY, {}, "inventory", 0, ["screens: nothing yet (", "not built yet"], []),
    ("dry S1", DRY, ORDERS, "inventory", 1, ["new: kind::screens holds 1 items, but the product is marked not built: take the mark off"], []),
    ("out elsewhere", RELEASE, SHIP, README.replace("rel/README.md", "out.md"), 2, ["name a file beside the package folder"], []),
    ("unknown placeholder", {**RELEASE, "release": {**RELEASE["release"], "start": ["{verison}"]}}, SHIP, README, 2, ["{verison} has no value"], []),
    ("overview with no title", RELEASE, {**SHIP, "rel/package/README.md": "text"}, README, 2, ["README.md: its first line is no title"], []),
    ("systems in a nested folder", {**RELEASE, "release": {**RELEASE["release"], "systems": "dist/bin", "start": ["[s]({systems}.md)"]}},  # the refusal shows the value
     {**SHIP, "rel/package/dist/bin/z-1/p": ""}, README, 2, ["the package holds no z-1.md"], []),
    ("overview in a folder no link can name", {**RELEASE, "release": {**RELEASE["release"], "overview": "a b/README.md"}},
     {**SHIP, "rel/package/a b/README.md": "# O\n\n[a](a.md)\n", "rel/package/a b/a.md": "a"}, README, 2, ["package/a b/a.md cannot be written as a link"], []),
    ("no release key", data(), SHIP, README, 2, ["key release is missing"], []),
    ("notes of another version", RELEASE, SHIP, README + " --version 2.1", 2, ["n.md: the notes are of version 2.0, --version is 2.1"], []),
    ("overview outside the package", {**RELEASE, "release": {**RELEASE["release"], "overview": "../overview.md"}}, {**SHIP, "rel/overview.md": "# O\n\nText.\n"}, README, 2, ["../overview.md: release.overview is no file of the package"], []),
    ("overview of another case", {**RELEASE, "release": {**RELEASE["release"], "overview": "readme.md"}}, SHIP, README, 2, ["readme.md: release.overview is no file of the package"], []),
    ("overview of a title only", RELEASE, {**SHIP, "rel/package/README.md": "# O\n\n"}, README, 2, ["README.md: nothing stands under its title"], []),
    ("overview with a fence not closed", RELEASE, {**SHIP, "rel/package/README.md": "# O\n\n~~~\nText.\n"}, README, 2, ["README.md: an odd number of code fence lines"], []),
]


@pytest.mark.parametrize("name,made,files,command,code,texts,absent", ROWS, ids=[row[0] for row in ROWS])
def test_table(tmp_path, capsys, name, made, files, command, code, texts, absent):
    for rel, text in {**files, "prog.py": PROG, "d.json": json.dumps(made)}.items():
        (tmp_path / rel).parent.mkdir(parents=True, exist_ok=True)
        (tmp_path / rel).write_bytes(text.encode("utf-8"))
    got = product_docs.main([*command.split(), "--root", str(tmp_path), "--data", "d.json"])
    out = capsys.readouterr().out
    assert got == code, out
    assert [t for t in texts if t not in out] + [t for t in absent if t in out] == [], out
    assert not (tmp_path / "rel" / "README.md").exists() and not (tmp_path / "out.md").exists(), out


# expected from: forge/specs/20261228-forge-standalone-n5-dispatch-spec.md, sections 4 and 7 (T9); made: the data file's text,
# or the value of its key docs_data
@pytest.mark.parametrize("made,command,code,why", [
    ("d.json", "complete", 0, "complete: named 0 of 1"),
    (None, "blocks", 0, "this project keeps no documentation map (key docs_data is null)"),
    (None, README, 0, "not judged, nothing written"),
    ("{}", "complete", 2, "key docs_data: missing"),
    ("gone.json", "complete", 2, "gone.json: absent"),
    ("{", "complete --data d.json", 0, "complete: named 0 of 1"),
])
def test_map_by_key(tmp_path, capsys, made, command, code, why):
    files = {"d.json": json.dumps(data(screens=ROLE)), "screens.md": "- x\n", **project_file(docs_data=made)}
    if made and made.startswith("{"):
        files["forge/project/project.json"] = made
    for rel, text in files.items():
        (tmp_path / rel).parent.mkdir(parents=True, exist_ok=True)
        (tmp_path / rel).write_text(text, encoding="utf-8")
    got = product_docs.main([*command.split(), "--root", str(tmp_path)])
    out = capsys.readouterr().out
    assert got == code and why in out and not (tmp_path / "rel").exists(), out


def release(tmp_path, capsys, files, data_file="d.json", *more):
    """(exit code, output, the README's bytes or None) of `readme` over the files put under tmp_path."""
    for rel, text in {**files, "d.json": json.dumps(RELEASE)}.items():
        (tmp_path / rel).parent.mkdir(parents=True, exist_ok=True)
        (tmp_path / rel).write_bytes(text.encode("utf-8"))
    code = product_docs.main([*README.split(), "--root", str(tmp_path), "--data", data_file, *more])
    out = tmp_path / "rel" / "README.md"
    return code, capsys.readouterr().out, out.read_bytes() if out.exists() else None


def test_readme_is_the_overview_of_the_package_the_start_and_the_notes(tmp_path, capsys):
    page = ("# Overview\n\nSee [page](docs/a.md#t).\n\n```\n[page](docs/a.md#t)\n```\n\n"
            "[up](#t) [w](https://x.y/?a=1&b)\n<!-- generated: cli -->\n").replace("\n", "\r\n")
    notes = "above [z](nowhere.md)\n\n---\n\n# P 2.0\n\nSee [a](docs/a.md).\n\n---\n\nstate [z](nowhere.md)\n"
    files = {**SHIP, "rel/package/README.md": page, "n.md": notes}
    code, out, made = release(tmp_path, capsys, files)
    assert code == 2 and made is None and "n.md: the package holds no docs/a.md: See [a](docs/a.md)." in out, out
    files["n.md"] = notes.replace("[a](docs", "[a](package/docs")
    want = (b"# P 2.0\n\nSee [page](package/docs/a.md#t).\n\n```\n[page](package/docs/a.md#t)\n```\n\n"
            b"[up](#t) [w](https://x.y/?a=1&b)\n<!-- generated: cli -->\n\n## Get 2.0\n\n"
            b"Systems: x-1, y-2. [Go](package/docs/a.md).\n\nSee [a](package/docs/a.md).\n")
    code, out, made = release(tmp_path, capsys, files)
    assert code == 0 and made == want and "(version 2.0)" in out, out
    code, out, made = release(tmp_path, capsys, files)
    assert code == 2 and made == want and "exists; door: " in out, out


UNKNOWN, ONE_RULE = "a link form the tool does not know", "the notes run from the title"
# (id, the notes, what the refusal holds)
NOTES = [(line, "# P 2.0\n\n%s\n\n---\n" % line, why) for line, why in (
    ("[a](package/Docs/a.md)", "holds no package/Docs/a.md"), ("[a](<docs/a.md>)", UNKNOWN), ('[a](package/docs/a.md "t")', UNKNOWN),
    ("[a]: docs/a.md", UNKNOWN), ('<a href="docs/a.md">a</a>', UNKNOWN), ("[a](\ndocs/a.md)", UNKNOWN), ('<img src\n= "x.png">', UNKNOWN),
    ("[a](docs/a.md?x)", UNKNOWN), ('```mermaid\nclick A "docs/a.md"\n```', UNKNOWN),
    ('```mermaid\nlink A "docs/a.md"\n```', UNKNOWN), ("```mermaid\nlinks A: {}\n```", UNKNOWN), ("```mermaid\nlink A: P @ docs/a.md\n```", UNKNOWN))] + [
    ("no title", "New.\n\n---\n", "0 title lines"), ("two titles", "# P 2.0\n\n# P 2.1\n\n---\n", "2 title lines"),
    ("no rule", "# P 2.0\n\nNew.\n", ONE_RULE), ("two rules", "# P 2.0\n\nNew.\n\n---\n\nstate\n\n***\n", ONE_RULE),
    ("rule under text", "# P 2.0\n\nNew.\n---\n", ONE_RULE), ("text above", "state\n\n# P 2.0\n\nNew.\n\n---\n", ONE_RULE),
    ("nothing between", "# P 2.0\n\n---\n", ONE_RULE)]


@pytest.mark.parametrize("name,notes,why", NOTES, ids=[row[0] for row in NOTES])
def test_readme_refuses_the_notes_and_writes_nothing(tmp_path, capsys, name, notes, why):
    code, out, made = release(tmp_path, capsys, {**SHIP, "n.md": notes})
    assert code == 2 and made is None and why in out, out


def test_blocks_write_changes_the_stale_copies_and_no_other_byte(tmp_path, capsys, monkeypatch):
    kept = BLOCK.replace("```text", "```sh")
    old = BLOCK.replace("usage: tool stop\n", "")
    pages = {"a": "x  \n" + old.replace("\n", "\r\n") + "y\t\n" + old + "end", "b": old + "<!--generated:z-->\n", "c": kept, "d": "no marks \n"}
    made = {**data(), "blocks": {"cli": {"kind": "cli"}, "gone": {"kind": "gone"}}}
    made["kinds"]["gone"] = {**CLI, "command": ["no-such-program"]}
    (tmp_path / "docs").mkdir()
    (tmp_path / "prog.py").write_text(PROG)

    def run(*more):
        (tmp_path / "d.json").write_text(json.dumps(made))
        code = product_docs.main(["blocks", *more, "--root", str(tmp_path), "--data", "d.json"])
        return code, capsys.readouterr().out, {name: (tmp_path / "docs" / (name + ".md")).read_bytes() for name in pages}

    for name, text in pages.items():
        (tmp_path / "docs" / (name + ".md")).write_bytes(text.encode())
    standing = {name: text.encode() for name, text in pages.items()}
    (tmp_path / "docs" / "e.md").write_text("<!-- generated: gone -->\n<!-- /generated -->\n")
    code, out, after = run("--write")
    assert code == 2 and after == standing and "written" not in out, out
    (tmp_path / "docs" / "e.md").unlink()
    del made["blocks"]["gone"], made["kinds"]["gone"]
    code, out, after = run("--write")
    fixed = "x  \n" + BLOCK.replace("\n", "\r\n") + "y\t\n" + BLOCK + "end"
    assert code == 1 and after == {**standing, "a": fixed.encode()}, out
    assert out.count("written: docs/a.md cli") == 2 and "1 different, 2 written" in out and "door:" not in out, out
    (tmp_path / "docs" / "b.md").unlink()
    del pages["b"]
    assert run()[0] == 0
    (tmp_path / "docs" / "a.md").write_bytes(pages["a"].encode())
    real = open

    def refuse(path, mode="r", *args, **kwargs):
        if mode == "wb":
            raise PermissionError(13, "Permission denied")
        return real(path, mode, *args, **kwargs)

    monkeypatch.setattr(product_docs, "open", refuse, raising=False)
    code, out, after = run("--write")
    assert code == 2 and "docs/a.md: not written (PermissionError" in out and after["a"] == pages["a"].encode(), out


def test_a_page_that_cannot_be_read_is_named(tmp_path, capsys, monkeypatch):
    (tmp_path / "docs").mkdir()
    (tmp_path / "docs" / "a.md").write_bytes(b"x")
    (tmp_path / "d.json").write_text(json.dumps(data()))

    def refuse(root, rel):
        raise PermissionError(13, "Permission denied")

    monkeypatch.setattr(product_docs.ratchets, "text_file", refuse)
    assert product_docs.main(["blocks", "--root", str(tmp_path), "--data", "d.json"]) == 2
    assert "cannot judge: docs/a.md: PermissionError" in capsys.readouterr().out
    monkeypatch.undo()
    if symlink_to(tmp_path / "docs" / "b.md", "gone", skip=None):
        assert product_docs.main(["blocks", "--root", str(tmp_path), "--data", "d.json"]) == 2
        assert "cannot judge: docs/b.md: FileNotFoundError" in capsys.readouterr().out
    shut = tmp_path / "docs" / "shut"
    shut.mkdir()
    (shut / "a.md").write_bytes(b"x")
    (tmp_path / "d.json").write_text(json.dumps({**data(), "pages": {"files": ["docs/*/a.md"]}}))
    shut.chmod(0o444)
    if not os.access(shut, os.X_OK):  # root and Windows enter it all the same
        assert product_docs.main(["blocks", "--root", str(tmp_path), "--data", "d.json"]) == 2
        assert "cannot judge: docs/shut/.: PermissionError" in capsys.readouterr().out
    shut.chmod(0o755)


CHANGES = {**data(), "code": {"roots": ["src/"], "except": "_test\\.go$", "map": [{"paths": ["src/a/"], "pages": ["docs/p.md"]}, {"paths": ["src/b/b.go"], "pages": ["docs/q.md"]}]}}
ONE = [("edited\n\ndocs: none", "src/a/x", "docs/p.md"), ("why\n\ndocs: none -- a rename, p.md stays", "src/a/x"), ("named\n\ndocs: p.md", "src/a/x"), ("bare", "src/a/x"),
       ("quoted\n\n> docs: none -- x", "src/a/x"), ("empty\n\nDocs: none", "src/a/x"), ("tests", "src/a/x_test.go"), ("stray", "src/c/c.go")]
TWO = [("two\n\ndocs: p.md, `q.md` -- both", "src/a/x", "src/b/b.go", "docs/p.md"), ("both\n\ndocs: p.md -- x\ndocs: none -- tests only", "src/a/x")]


def test_a_document_that_cannot_be_asked_is_refused(tmp_path, capsys, monkeypatch):
    real, row = os.stat, {"file": "w.json", "list": "r", "id": "id", "state": "s", "live": ["open"], "doc": "doc", "match": "docs/*.md"}
    def refuse(path, *args, **kwargs):
        if str(path).endswith("far.md"):
            raise PermissionError(13, "no", str(path))
        return real(path, *args, **kwargs)
    (tmp_path / "docs").mkdir()
    for rel, text in {"docs/far.md": "x", "screens.md": "- x\n", "w.json": json.dumps({"r": [{"id": "A", "s": "open", "doc": "docs/far.md"}]}),
                      "d.json": json.dumps({**data(ROLE), "texts": {"files": [], "records": [row]}})}.items():
        (tmp_path / rel).write_text(text)
    monkeypatch.setattr(product_docs.os, "stat", refuse)
    assert product_docs.main(["inventory", "--root", str(tmp_path), "--data", "d.json"]) == 2
    assert "cannot judge: texts.records: docs/far.md: PermissionError" in capsys.readouterr().out


def git(root, *args, date="2026-03-01T12:00:00Z"):
    env = dict(os.environ, GIT_AUTHOR_DATE=date, GIT_COMMITTER_DATE=date)
    quiet = ["-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=" + os.devnull]
    subprocess.run(["git", "-C", str(root), *quiet, *args], env=env, check=True, capture_output=True)


def commit(root, message, *paths, **when):
    for rel in paths:
        (root / rel).parent.mkdir(parents=True, exist_ok=True)
        with open(root / rel, "a") as handle:
            handle.write(message)
        git(root, "add", rel)
    git(root, "commit", "-q", "--allow-empty", "-m", message, **when)


@pytest.fixture(scope="module")
def repo(tmp_path_factory):
    with pytest.MonkeyPatch.context() as patch:  # the tool drops GIT_* from its process; this puts the run's own back
        for key in [key for key in os.environ if key.startswith("GIT_")]:
            patch.delenv(key)
        root = tmp_path_factory.mktemp("repo")
        git(root, "init", "-q", "-b", "main")
        (root / "d.json").write_text(json.dumps(CHANGES))
        for tag, made in (("base", [("root", "src/a/x"), ("base", "docs/p.md", "docs/q.md")]), ("one", ONE), ("two", TWO)):
            for message, *paths in made:
                commit(root, message, *paths, date="2026-01-01T12:00:00Z" if tag == "base" else "2026-03-01T12:00:00Z")
            git(root, "tag", tag)
        git(root, "checkout", "-q", "-b", "late")
        commit(root, "old", "src/a/old", date="2026-03-15T12:00:00Z")  # written before the date, merged after it
        git(root, "checkout", "-q", "main")
        git(root, "merge", "-q", "--no-ff", "-m", "merge", "late", date="2026-05-01T12:00:00Z")
        git(root, "tag", "merged")
        git(root, "update-index", "--add", "--cacheinfo", "160000,%s,src/a/vendor" % ("1" * 40))
        git(root, "commit", "-q", "-m", "submodule", date="2026-05-01T12:00:00Z")
        landed_branches(root)
        commit(root, "whole\n\ndocs: docs/p.md", "src/a/x", "docs/p.md")
        git(root, "tag", "whole")
        two_of_a_name = {**CHANGES, "code": {**CHANGES["code"], "unpaged": [{"paths": ["src/c/", "src/a/"], "why": "made by a tool"}],
                                             "map": [{"paths": ["src/a/"], "pages": ["docs/p.md", "docs/sub/p.md"]}]}}
        (root / "d2.json").write_text(json.dumps(two_of_a_name))
        (root / "d3.json").write_text(json.dumps({**CHANGES, "code": {**CHANGES["code"], "map": [{"paths": ["src/a/"], "pages": []}]}}))
        (root / "src/b").mkdir(exist_ok=True)
        (root / "src/b/b.go").write_text("changed")
        git(root, "rm", "-q", "docs/q.md")
        git(root, "add", "src/b/b.go")
        git(root, "commit", "-q", "-m", "page deleted")
        git(root, "tag", "deleted")
        yield root


def merge(root, branch, message, *args):
    git(root, "merge", "-q", "--no-ff", *args, "-m", message, branch, date="2026-06-01T12:00:00Z")


def branch(root, name, start, *commits):
    git(root, "checkout", "-q", "-b", name, start)
    for message, *paths in commits:
        commit(root, message, *paths, date="2026-06-01T12:00:00Z")
    git(root, "checkout", "-q", "main")


def landed_branches(root):
    """Four landings above the tag `before`. The first and the third are cut from one commit and change different lines of
    one mapped file, so the third is a three-way merge and a merge driver would be reached."""
    (root / "src/a/f").write_text("1\n2\n3\n4\n5\n")
    (root / ".gitattributes").write_text("src/** merge=noisy\n")
    git(root, "add", "src/a/f", ".gitattributes")
    commit(root, "setup\n\ndocs: none -- a fixture")
    git(root, "tag", "before")
    git(root, "checkout", "-q", "-b", "one-b", "before")
    (root / "src/a/f").write_text("one\n2\n3\n4\n5\n")
    git(root, "commit", "-q", "-a", "-m", "code first", date="2026-06-01T12:00:00Z")
    commit(root, "page second", "docs/p.md", date="2026-06-01T12:00:00Z")
    git(root, "checkout", "-q", "-b", "third-b", "before")
    (root / "src/a/f").write_text("1\n2\n3\n4\nfive\n")
    git(root, "commit", "-q", "-a", "-m", "third\n\ndocs: none -- tidy", date="2026-06-01T12:00:00Z")
    git(root, "checkout", "-q", "main")
    merge(root, "one-b", "good by page")
    branch(root, "two-b", "main", ("with why\n\ndocs: none -- a rename", "src/a/x"), ("bare one", "src/a/y"))
    merge(root, "two-b", "one bare")
    merge(root, "third-b", "all say why")
    branch(root, "four-b", "main", ("free", "other/z"))
    git(root, "merge", "-q", "--no-ff", "--no-commit", "four-b")
    commit(root, "merge edits", "src/a/own", date="2026-06-01T12:00:00Z")
    branch(root, "five-b", "main", ("try", "src/a/gone"), ("undo", "other/undo"))
    git(root, "checkout", "-q", "five-b")
    git(root, "rm", "-q", "src/a/gone")
    git(root, "commit", "-q", "-m", "revert", date="2026-06-01T12:00:00Z")
    git(root, "checkout", "-q", "main")
    merge(root, "five-b", "undone")
    for name in ("six-b", "seven-b"):
        branch(root, name, "main", (name, "other/" + name))
    git(root, "merge", "-q", "--no-ff", "--no-commit", "six-b", "seven-b")
    commit(root, "three parents", "src/a/three", date="2026-06-01T12:00:00Z")
    git(root, "tag", "landed")
    git(root, "config", "merge.noisy.driver", "echo driver ran; exit 1")
    (root / ".git/person").write_text("src/** merge=noisy\n")
    git(root, "config", "core.attributesFile", str(root / ".git/person"))


# (id, since, ref, exit code, texts that must stand)
SINCE = [
    ("first that holds decides", "base", "one", 0, ["good 2 of 6 (", "named: docs: names docs/p.md, not edited", "bare: no page edited: docs/p.md",
                                                    "quoted: no page edited", "empty: no page edited: docs/p.md", '"docs: none" gives no reason: ', "not in the map: src/c/ (1 landings)"]),
    ("every named page", "one", "two", 0, ["two: docs: names docs/q.md, not edited", "both: docs: names docs/p.md, not edited", "good 0 of 2"]),
    ("merged since the date", "2026-04-01", "merged", 0, ["merge: no page edited: docs/p.md\n  no \"docs: none -- why\": ", " old\n", "good 0 of 1"]),
    ("a landing is one merge", "before", "landed", 0, ["one bare: no page edited: docs/p.md\n  no \"docs: none -- why\": ", " bare one\nmiss: ",
                                                       " merge edits: no page edited: docs/p.md", " three parents: no page edited: docs/p.md", "good 2 of 5 ("]),
    ("no commit before the date", "2000-01-01", "one", 0, ["good 2 of 7"]),
    ("no ref", "base", "nosuch", 2, ["ref nosuch is no commit"]),
    ("no since", "nosuch", "one", 2, ["since nosuch is neither a date nor a commit"]),
]


@pytest.mark.parametrize("name,since,ref,code,texts", SINCE, ids=[row[0] for row in SINCE])
def test_changes(repo, capsys, name, since, ref, code, texts):
    got = product_docs.main(["changes", "--root", str(repo), "--data", "d.json", "--since", since, "--ref", ref])
    out = capsys.readouterr().out
    assert got == code and [text for text in texts if text not in out] == [] and " with why" not in out, out


@pytest.mark.parametrize("made,since,ref,code,texts", [
    ("d2.json", "base", "two", 0, ["two: docs: p.md fits docs/p.md, docs/sub/p.md; write the path", "named: docs: p.md fits docs/p.md, docs/sub/p.md; write the path", "no page owed: src/c/ (1 landings): made by a tool"]),
    ("d2.json", "landed", "whole", 0, ["good 1 of 1"]), ("d.json", "whole", "deleted", 0, ["page deleted: no page edited: docs/q.md", "good 0 of 1"]),
    ("d3.json", "base", "one", 2, ["a row names no page"])], ids=["a bare name of two pages", "the whole path", "a deleted page", "a row with no page"])
def test_changes_of_other_states(repo, capsys, made, since, ref, code, texts):
    assert product_docs.main(["changes", "--root", str(repo), "--data", made, "--since", since, "--ref", ref]) == code
    out = capsys.readouterr().out
    assert [text for text in texts if text not in out] == [], out


def test_changes_reads_the_same_under_a_hooks_environment_and_a_hiding_config(repo, capsys, monkeypatch):
    git(repo, "config", "diff.ignoreSubmodules", "all")
    git(repo, "config", "log.showRoot", "false")
    monkeypatch.chdir(repo / "docs")
    monkeypatch.setenv("GIT_DIR", "nowhere")
    monkeypatch.setenv("GIT_WORK_TREE", "nowhere")
    assert product_docs.main(["changes", "--root", str(repo), "--data", "d.json", "--since", "2000-01-01", "--ref", "main"]) == 0
    out = capsys.readouterr().out
    assert "submodule: no page edited" in out and "root: no page edited" in out, out


def test_changes_refuses_a_shallow_clone(repo, capsys, tmp_path):
    git(repo, "clone", "-q", "--depth", "1", "--branch", "one", repo.as_uri(), str(tmp_path / "s"))
    (tmp_path / "s" / "d.json").write_text(json.dumps(CHANGES))
    assert product_docs.main(["changes", "--root", str(tmp_path / "s"), "--data", "d.json", "--since", "2000-01-01", "--ref", "one"]) == 2
    assert "the clone is shallow" in capsys.readouterr().out
