# card: L-705ZSB
"""Data-joint tests of the project data file reader, on an invented product in tmp_path.

expected from: the node draft forge/specs/20261227-forge-standalone-n1-data-file-spec.md, sections 2-5 and 8."""
import json
import os
import subprocess
import sys

import pytest
from helpers import symlink_to

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
import project
import release_manifest

GOOD = {
    "schema": "project/1", "forge_home": True,
    "names": [{"id": "crumb", "kind": "regex", "value": "(?i:crumb)"}, {"id": "bakery", "kind": "folder", "value": "bakery"}],
    "project_files": ["forge/project/**", "forge/baselines/**", "forge/specs/*.md"],
    "product_root": "bakery", "product_scope": "bread", "product_rules": "bakery/RULES.md", "product_design": "bakery/d.md", "plan_page": None,
    "docs_data": "bakery/docs.json", "code": [{"path": "bakery", "uses": ["ratchet", "refs"]}],
    "counted_rows": [{"path": "bakery/g.yaml", "prefix": "gate"}], "measure_root": "runs", "rates": None, "price_module": None,
    "calibration_tool": None, "other_vendor_adapter": None, "carry_ledgers": None, "secret_patterns": "bakery/s.yaml",
    "dispatch_module": None,
    "protected_roots": ["C:\\oven", "/srv/oven"], "other_repos": [{"repo": "a/b", "note": "n"}],
    "board_areas": [{"id": "a", "label": "A", "plan": "p", "epics": "e", "goal": "g", "aim": "m"}],
    "spend": {"groups": [{"name": "loaves", "folders": ["*loaf*"]}]},
    "chat_language": "en", "first_task": None, "journal_tokens": True,
    "results": [{"kind": "k", "path": "loaves", "page": "bakery/RULES.md"}],
}
TEXT = GOOD["results"][0]


@pytest.fixture(autouse=True)
def clean_env(monkeypatch):
    for k in [k for k in os.environ if k.startswith("GIT_")] + ["FORGE_BASE"]:
        monkeypatch.delenv(k, raising=False)


def put(root, rel, content):
    path = os.path.join(root, rel)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "wb") as fh:
        fh.write(content if isinstance(content, bytes) else json.dumps(content).encode("utf-8"))


def doc(**changes):
    return dict(GOOD, **changes)


def twice(key, value):  # the good file with one more `key` at its end
    return (json.dumps(GOOD)[:-1] + ', "%s": %s}' % (key, value)).encode()


def code(path="bakery", uses=("refs",), **extra):
    return doc(code=[dict(path=path, uses=list(uses), **extra)])


def sized(size):
    return json.dumps(GOOD).encode().ljust(size)


@pytest.mark.parametrize("content,keys,piece", [
    (None, {None}, "absent (door: restore it from git; start_project.py writes one only in a folder that has no project yet)"), (b"", {None}, "empty"), (b" \n", {None}, "empty"),
    (b"\xff{}", {None}, "not UTF-8"), (b"{", {None}, "not valid JSON"), (b'{"a": NaN}', {None}, "not valid JSON"),
    (b"[" * 100000, {None}, "not valid JSON"), (b"[]", {None}, "not one JSON object"),
    (sized(262144), set(), ""), (sized(262145), {None}, "over 262144 bytes"),
    (doc(names={}), {"names"}, "must be a list"), (doc(first_task="1"), {"first_task"}, "whole number"),
    (doc(first_task=True), {"first_task"}, "whole number"), (doc(first_task=0), {"first_task"}, "whole number"),
    (doc(code=["x"]), {"code"}, "row 1"), (twice("rates", "null"), {"rates"}, "stands twice"),
    (json.dumps(GOOD).replace('"uses"', '"path": "a", "uses"').encode(), {"code"}, "stands twice"),
    (doc(oven=1), {"oven"}, "unknown: remove it"), (doc(schema="project/2"), {"schema"}, "project/1"),
    (doc(forge_home=None), {"forge_home"}, "null is not legal"), (doc(secret_patterns=None), {"secret_patterns"}, "not legal"),
    (doc(names=None), {"names"}, "write [] for none"), (doc(rates=None), set(), ""),
    (doc(names=[{"id": "n", "kind": "regex", "value": "("}]), {"names"}, "does not compile"),
    (doc(names=[{"id": "n", "kind": "regex", "value": "x*"}]), {"names"}, "empty text"),
    (doc(names=[{"id": "n", "kind": "folder", "value": "a/b"}]), {"names"}, "one path part"),
    (doc(names=[{"id": "n", "kind": "word", "value": "a"}]), {"names"}, "folder or regex"),
    (doc(names=GOOD["names"] + GOOD["names"][:1]), {"names"}, "row 3"), (doc(product_scope="forge"), {"product_scope"}, "forge"),
    (doc(results=[dict(TEXT, page="../x")]), {"results"}, "leaves"), (doc(results=[dict(TEXT, path=".")]), {"results"}, "empty or . part"),
    (doc(product_root="a\\b"), {"product_root"}, "a/b"), (doc(product_root="/a"), {"product_root"}, "leaves the repository"),
    (doc(product_root="C:/a"), {"product_root"}, "leaves the repository"), (doc(product_root="a/../b"), {"product_root"}, "leaves"),
    (doc(product_root="a//b"), {"product_root"}, "empty"), (doc(product_root="a/"), {"product_root"}, "trailing"),
    (doc(product_root="a\tb"), {"product_root"}, "control"), (doc(product_root="a/*"), {"product_root"}, "one path"),
    (doc(product_root="пекарня a/b c", project_files=["a/**", "b?"]), set(), ""),
    (doc(protected_roots=["rel/x"]), {"protected_roots"}, "absolute"), (code(uses=["bake"]), {"code"}, "bake"),
    (code(uses=[]), {"code"}, "non-empty"), (code(note="x"), {"code"}, "extra field note"),
    (doc(code=code()["code"] * 2), {"code"}, "row 2"), (doc(chat_language="english"), {"chat_language"}, "lower-case"),
    (doc(spend={"groups": [{"name": "a"}]}), {"spend"}, "folders"),
    (doc(spend={"groups": GOOD["spend"]["groups"] * 2}), {"spend"}, "row 2"), (doc(spend=None), set(), ""),
])
def test_load_battery(tmp_path, content, keys, piece):
    if content is not None:
        put(tmp_path, project.REL, content)
    data, problems = project.load(str(tmp_path))
    assert {p.key for p in problems} == keys
    assert all(p.text.startswith(project.REL + ": ") and piece in p.text for p in problems)
    assert not keys & set(data) and (None not in keys or data == {})


def test_read_stops_only_on_its_key(tmp_path):
    with pytest.raises(project.Broken, match="absent"):
        project.read(str(tmp_path), ("schema",))
    put(tmp_path, project.REL, doc(first_task=0))
    said = []
    assert project.read(str(tmp_path), ("schema",), out=said.append) == {"schema": "project/1"}
    assert len(said) == 1 and "first_task" in said[0]
    with pytest.raises(project.Broken, match="first_task"):
        project.read(str(tmp_path), ("first_task",))


def test_every_key_is_named_when_missing_or_null(tmp_path):
    null_legal = {"product_root", "product_scope", "product_rules", "product_design", "plan_page", "docs_data", "measure_root", "rates",
                  "price_module", "dispatch_module", "calibration_tool", "other_vendor_adapter", "carry_ledgers", "first_task", "spend"}
    assert set(project.KEYS) == set(GOOD)
    for key, (_, _, means) in project.KEYS.items():
        put(tmp_path, project.REL, {k: v for k, v in GOOD.items() if k != key})
        assert [(p.key, means in p.text) for p in project.load(str(tmp_path))[1]] == [(key, True)]
        put(tmp_path, project.REL, doc(**{key: None}))
        assert bool(project.load(str(tmp_path))[1]) == (key not in null_legal), key


M, C, B, R = ("forge/mechanisms.json", "forge/ci-jobs.json", "forge/budgets.json", "forge/refs.json")


@pytest.mark.parametrize("table,general,twin,want", [
    (M, {"rows": [{"id": "a"}]}, None, {"rows": [{"id": "a"}]}),
    (M, {"rows": [{"id": "b"}]}, {"rows": [{"id": "a"}]}, {"rows": [{"id": "b"}, {"id": "a"}]}),
    (C, [{"id": "a"}], [{"id": "b"}], [{"id": "a"}, {"id": "b"}]),
    (B, {"rows": {"a": 1}, "schema": "s"}, {"rows": {"b": 2}}, {"rows": {"a": 1, "b": 2}, "schema": "s"}),
    (R, {"allow": [{"file": "f", "token": "t"}], "scan": ["x"]}, {"allow": [{"file": "f", "token": "u"}]},
     {"allow": [{"file": "f", "token": "t"}, {"file": "f", "token": "u"}], "scan": ["x"]}),
    (M, None, None, "forge/mechanisms.json: absent"), (M, b"{", None, "forge/mechanisms.json: not valid"),
    (M, b"null", None, "forge/mechanisms.json: null is no table"),
    (M, {"rows": []}, b"x", "forge/project/mechanisms.json: not valid"),
    (M, {"rows": []}, b'{"rows": [], "rows": []}', "stands twice"),
    (M, {"rows": []}, b" " * 1048577, "over 1048576"),
    (M, {"rows": [{"id": "a"}]}, {"rows": [{"id": "a"}]}, "mechanisms.json and forge/project/mechanisms.json.*row a"),
    (B, {"rows": {"a": 1}}, {"rows": {"a": 2}}, "row a"), (M, {"rows": []}, {"schema": "s"}, "schema does not join"),
    (M, {"rows": []}, {"rows": {}}, "forge/project/mechanisms.json: rows"), (C, [], {}, "forge/project/ci-jobs.json"),
    (R, {"scan": []}, {}, {"scan": []}), (R, {}, {"scan": []}, "forge/refs.json: no list scan"),
    (C, [], [{"id": "a"}, 7], "forge/project/ci-jobs.json: the file: row 2 must be an object with the text id"),
    (R, {"path_scan": []}, {"path_scan": [None]}, "forge/project/refs.json: path_scan: row 1 must be a text"),
    (R, {"allow": []}, {"allow": [{"file": "f"}]}, "forge/project/refs.json: allow: row 1 must be an object with the text file and token"),
    ("forge/caps.json", {}, None, "no split table"),
])
def test_rows_joins_a_split_table(tmp_path, table, general, twin, want):
    for rel, half in ((table, general), ("forge/project/" + table.split("/")[1], twin)):
        if half is not None:
            put(tmp_path, rel, half)
    if isinstance(want, str):
        with pytest.raises(project.Broken, match=want):
            project.rows(str(tmp_path), table)
    else:
        assert project.rows(str(tmp_path), table) == want


def test_a_twin_that_cannot_be_read_is_not_absent(tmp_path):
    put(tmp_path, M, {"rows": []})
    put(tmp_path, "forge/project/mechanisms.json/x", b"")  # a folder in the file's place
    with pytest.raises(project.Broken, match="forge/project/mechanisms.json: cannot be read"):
        project.rows(str(tmp_path), M)


def test_a_bracket_is_an_ordinary_character():
    assert project.covers(["docs/[id]/**"], "docs/[id]/p.md")


def git(root, *args):
    return subprocess.run(["git", "-C", str(root), "-c", "user.name=t", "-c", "user.email=t@t"] + list(args),
                          check=True, capture_output=True, text=True).stdout.strip()


def commit(root, message):
    git(root, "add", "-A")
    git(root, "commit", "-q", "--allow-empty", "-m", message)
    return git(root, "rev-parse", "HEAD")


def test_a_commit_is_read_by_its_revision(tmp_path, monkeypatch):
    git(tmp_path, "init", "-q")
    born = commit(tmp_path, "none")
    put(tmp_path, project.REL, doc(chat_language="de"))
    older = commit(tmp_path, "older")
    put(tmp_path, project.REL, GOOD)
    commit(tmp_path, "newer")
    for foreign in (None, str(tmp_path / "elsewhere")):
        if foreign:
            monkeypatch.setenv("GIT_DIR", foreign)
        assert project.load(str(tmp_path), born) == (None, []) and project.read(str(tmp_path), ("schema",), born) is None
        assert project.rows(str(tmp_path), M, born) is None
        assert project.read(str(tmp_path), ("chat_language",), older) == {"chat_language": "de"}
        data, problems = project.load(str(tmp_path), "0" * 40)
        assert data == {} and problems[0].key is None and problems[0].text.startswith("0" * 12 + ":" + project.REL)
        assert "door" not in problems[0].text


# expected from: dispatch t-11383ZSB, the invariant (no git reader of the forge sees an object `git replace` put in place)
@pytest.mark.parametrize("reader", ["project", "journal", "job_env", "vendor"])
def test_a_reader_gets_the_object_git_replace_hid(tmp_path, reader):
    import ci
    import journal
    import other_vendor
    root, args = str(tmp_path), ["cat-file", "blob"]
    git(root, "init", "-q")
    put(root, "real", b"real")
    put(root, "other", b"other")
    real, other = git(root, "hash-object", "-w", "real", "other").split()
    git(root, "replace", real, other)
    got = {"project": lambda: project._git(root, "HEAD", *args, real), "journal": lambda: journal.git_rc(root, [*args, real])[1].encode(),
           "vendor": lambda: other_vendor.run_adapter(["git", *args, real], root)[1],
           "job_env": lambda: subprocess.run(["git", "-C", root, *args, real], capture_output=True, env=ci.job_env("")).stdout}
    assert got[reader]() == b"real"


def test_check_lists_every_fault_and_lost_path(tmp_path, capsys):
    put(tmp_path, project.REL, doc(first_task=0, oven=1))
    assert project.main(["check", "--root", str(tmp_path)]) == 1
    out = capsys.readouterr().out
    assert "key first_task" in out and "key oven" in out and "key secret_patterns: not there: bakery/s.yaml" in out
    assert "key project_files: not there: forge/specs/*.md" in out
    put(tmp_path, project.REL, GOOD)
    assert project.check(str(tmp_path)) == 1  # at home a lost path alone is red
    put(tmp_path, project.REL, doc(forge_home=False))
    capsys.readouterr()
    assert project.check(str(tmp_path)) == 0
    out = capsys.readouterr().out
    assert "not there: bakery/s.yaml" in out and "project: green, 28 keys, " in out


def test_check_cannot_judge_a_link_loop(tmp_path, capsys):  # expected from: dispatch t-11785THK, exit 2, never a shortened list
    put(tmp_path, project.REL, doc(project_files=["s/**/no.x"]))
    (tmp_path / "s").mkdir()
    symlink_to(tmp_path / "s" / "l", "..", target_is_directory=True)
    assert project.check(str(tmp_path)) == 2
    assert "project: cannot judge, s/l: a link loop" in capsys.readouterr().out
    (tmp_path / "s" / "no.x").touch()  # found through no link: the loop beside it hides nothing
    assert project.check(str(tmp_path)) != 2 and "a link loop" not in capsys.readouterr().out
    put(tmp_path, project.REL, doc(project_files=["s/**/no.x/**"]))  # no.x is a file, so nothing is found under it
    assert project.check(str(tmp_path)) == 2


def manifest_of(version, files, by=()):
    """A manifest of the invented release that lists these {path: text}."""
    rows = [release_manifest.row_of(path, text.encode(), "core", by_lines=path in by) for path, text in files.items()]
    head = {"schema": release_manifest.SCHEMA, "version": version, "source": "a" * 40, "digest": "0" * 64, "parts": []}
    return release_manifest.rendered(head, rows).decode()


G1, G2, G3 = (json.dumps({"rows": {"a": n}}) for n in (1, 2, 3))
MF, TWIN_B = "forge/manifest.json", "forge/project/budgets.json"
V1, V2 = manifest_of("1.0.0", {B: G1}), manifest_of("2.0.0", {B: G2})
OWN = json.dumps({"rows": {"own": 5}})


# expected from: the phase 3 spec, section 7 (`delivered`, `rows`), section 8 (a broken manifest) and dispatch t-11441ZSB edges 1-3
@pytest.mark.parametrize("base, head, brought", [
    ({}, {}, True),
    ({MF: None}, {}, False), ({}, {MF: None}, False),  # absent
    ({}, {MF: manifest_of("1.0.0", {B: G2})}, False),  # one version
    ({MF: manifest_of("1.0.0", {M: G1})}, {}, False), ({}, {MF: manifest_of("2.0.0", {M: G2})}, False),  # no row of the table
    ({MF: manifest_of("1.0.0", {B: G2})}, {}, False),  # one digest in both rows
    ({}, {MF: manifest_of("2.0.0", {B: G3})}, False),  # the bytes are not the listed ones
    ({MF: ""}, {}, False), ({}, {MF: "{"}, False),
    ({}, {MF: V2.replace("forge-manifest/1", "forge-manifest/9")}, False),
    ({}, {MF: V2.replace('"version": "2.0.0", ', "")}, False),
    ({MF: V1.replace('"1.0.0"', "null")}, {}, False),
    ({}, {MF: V2.replace('"parts": []', '"parts": {}')}, False),
    ({}, {MF: V2.replace('"parts": []', '"parts": [], "parts": []')}, False),
    ({}, {MF: V2.replace('"parts": []', '"parts": [], "later": 1')}, True),  # a later release may add a key
    ({MF: V1.replace('"1.0.0"', '"1"')}, {}, False),
])
def test_a_release_brings_its_general_table(tmp_path, base, head, brought):
    git(tmp_path, "init", "-q")
    shas = []
    for files in ({B: G1, MF: V1, TWIN_B: OWN, **base}, {B: G2, MF: V2, TWIN_B: OWN.replace("5", "6"), **head}):
        for rel, text in files.items():
            if text is not None:
                put(tmp_path, rel, text.encode())
            elif os.path.exists(tmp_path / rel):
                os.remove(tmp_path / rel)
        shas.append(commit(tmp_path, "c"))
    root, before = str(tmp_path), shas[0]
    for to in (shas[1], project.TREE):
        assert project.delivered(root, before, to, B) is brought
    assert project.rows(root, B, before, project.TREE) == {"rows": {"a": 2 if brought else 1, "own": 5}}
    if base or head:
        return
    assert project.rows(root, B, before) == {"rows": {"a": 1, "own": 5}}
    assert project.rows(root, M, before, shas[1]) is None
    put(tmp_path, TWIN_B, {"rows": {"a": 9}})  # at the base the twin holds a row the release now has: the two do not join
    taken = commit(tmp_path, "taken over")
    put(tmp_path, B, G3.encode())
    put(tmp_path, TWIN_B, {"rows": {}})
    put(tmp_path, MF, manifest_of("3.0.0", {B: G3}).encode())
    with pytest.raises(project.Broken, match="both hold the row a"):
        project.rows(root, B, taken, project.TREE)  # G1 at that commit holds `a` too: as with no release
