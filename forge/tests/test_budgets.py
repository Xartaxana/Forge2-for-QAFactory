# card: C1-2
"""Data-joint tests of C1-2: budgets.json read by size_ratchet.py (in-process on temp
trees). Git fixtures only for raises: one module-scoped repository. `expected from:` names each source."""
import contextlib
import io
import json
import os
import re
import subprocess
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
import ci
import size_ratchet as sz
from helpers import CODE, data_file
from test_project import manifest_of

REGF = "forge/owner-words.yaml"
B = {"rules_worker": {"unit": "bytes", "paths": ["CLAUDE.md"], "ceiling": 12288},
     "bakery_code": {"unit": "nonblank_lines", "paths": ["bakery/tools/**/*.py"], "ceiling": 3},
     "gate_rules": {"unit": "rows", "paths": ["bakery/data/gate-rules.yaml"], "ceiling": 45},
     "stage_start_load": None, "crap_limit": {"unit": "limit", "ceiling": 20}}


@pytest.fixture(autouse=True)
def clean_env(monkeypatch):
    for k in [k for k in os.environ if k.startswith("GIT_")] + ["FORGE_BASE"]:
        monkeypatch.delenv(k, raising=False)


def put(root, files):
    for rel, text in files.items():
        p = os.path.join(root, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        if text is None:  # a removal
            os.remove(p)
            continue
        with open(p, "wb") as fh:
            fh.write(text if isinstance(text, bytes) else text.encode("utf-8"))


def budg(rows):
    return {"forge/budgets.json": json.dumps({"schema": "budgets/1", "rows": rows}), **data_file()}


def run(mod, root, *args):
    buf = io.StringIO()
    with contextlib.redirect_stdout(buf):
        code = mod.main(["--root", str(root)] + list(args))
    return code, buf.getvalue()


def ceil(**kw):
    return {k: dict(v, ceiling=kw.get(k, v["ceiling"])) if v else v for k, v in B.items()}


def over(twin, text=None):
    return dict({"forge/project/budgets.json": twin}, **({"CLAUDE.md": text} if text else {}))


def world(tmp_path_factory, steps):
    """One repository for a module: steps are (message, files or None); (root, shas, checkout(i)). t-1992 N6."""
    g = str(tmp_path_factory.mktemp("g"))
    cmd = ["git", "-C", g, "-c", "user.name=t", "-c", "user.email=t@t"]
    sh = lambda *a: subprocess.run(cmd + list(a), capture_output=True).stdout.decode().strip()
    sh("init", "-q")
    tracked = set()
    for msg, files in steps:
        files = files if tracked else {k: v for k, v in (files or {}).items() if v is not None}
        put(g, files or {})
        if set(files or ()) - tracked:  # a new path is added once; later commits use -a (fewer processes)
            sh("add", "-A")
            tracked |= set(files)
        tracked -= {f for f, c in (files or {}).items() if c is None}  # a deleted path is untracked: a later re-creation needs `add` again
        sh("commit", "-q", "-a", "--allow-empty", "--no-verify", "-m", msg)
    shas = sh("rev-list", "--reverse", "HEAD").split()
    return g, shas, lambda i: sh("checkout", "-q", shas[i])


@pytest.fixture(scope="module")
def repo(tmp_path_factory):
    fc = B["bakery_code"]
    reg = lambda rows, text=None: {REGF: text or json.dumps({"schema": "words/2", "records": rows})}
    plain = reg([{"id": "W-1", "kind": "word"}, {"id": "D-1", "kind": "decision"}, {"id": "W-2", "kind": "word"},
                 {"id": "W-3", "kind": "word", "supersedes": "W-2"}])
    steps = [(msg, rows and dict(budg(rows), **extra)) for msg, rows, extra in (
        ("empty", None, {}), ("budgets", B, plain), ("raise", ceil(bakery_code=4), {}),
        ("ratchet-raise: budgets.json bakery_code -- W-1", ceil(bakery_code=4), {}),
        ("budget-raise: crap_limit -- x", ceil(bakery_code=2, crap_limit=21), {}),
        ("removed", {k: v for k, v in B.items() if k != "bakery_code"}, {}),
        ("unit", dict(B, bakery_code=dict(fc, unit="bytes")), {}),
        ("paths", dict(B, bakery_code=dict(fc, paths=["nothing/*.py"])), {}),
        ("quoted\n\n  > ratchet-raise: budgets.json bakery_code -- W-9", ceil(bakery_code=5), {}),
        ("ratchet-raise: budgets.json bakery_code -- D-1", ceil(bakery_code=6), {}),
        ("ratchet-raise: budgets.json bakery_code -- W-2", ceil(bakery_code=7), {}),
        ("ratchet-raise: budgets.json bakery_code -- W-1", ceil(bakery_code=8), reg(None, "{not json")),
        ("the ceiling dropped", ceil(bakery_code=None), plain),
        ("ratchet-raise: budgets.json bakery_code -- W-1", ceil(bakery_code=None), {}),
        ("over its ceiling", ceil(bakery_code=None, rules_worker=1), {"CLAUDE.md": "ab\n"}))]
    return world(tmp_path_factory, steps)


# expected from: B20 part9:127, 132, 139; C1-2 part2:100; F245; the owner's word 26.11 about 11:01 (crap_limit); t-1991 B2, F5, M1 (F8 rows: test_universality);
# rows (9,8), (10,9), (11,10): F252 and the t-2023 brief (red on a kind outside kinds, on a superseded record, on an absent or unreadable registry)
@pytest.mark.parametrize("head, base, env, code, has, hasnt", [
    (2, 1, 0, 1, "new: forge/budgets.json::bakery_code", None),
    (2, 1, 1, 1, "new: forge/budgets.json::bakery_code", None),
    (3, 1, 0, 0, "", "new:"),
    (9, 8, 0, 1, "cannot resolve D-1: kind decision, wants word", None),
    (10, 9, 0, 1, "cannot resolve W-2: superseded by W-3", None),
    (11, 10, 0, 1, "cannot resolve W-1: the registry cannot be read: forge/owner-words.yaml:1: broken syntax", None),
    (3, 0, 0, 0, "born", None),
    (4, 3, 0, 1, "new: forge/budgets.json::crap_limit", "::bakery_code"),
    (4, 0, 0, 0, "born", "new:"),
    (4, None, 0, 0, "raises not judged: no base", "new:"),
    (4, "nope", 0, 2, "not a commit", None),
    (3, 2, 0, 0, "ceiling 4", "new:"),
    (5, 4, 0, 1, "row removed", None),
    (6, 4, 0, 1, "scan narrowed", None),
    (7, 4, 0, 1, "scan narrowed", None),
    (8, 4, 0, 1, "cannot resolve W-9", "needs"),
    (12, 11, 0, 1, "new: forge/budgets.json::bakery_code", None),  # W-226: a dropped ceiling is a raise
    (13, 11, 0, 0, "", "new:"),  # the line with a live word covers it
    (13, 12, 0, 0, "", "new:"),
    (14, 13, 0, 1, "value 3 > ceiling 1", "door:"),  # red, but no base finding
])
def test_raises(repo, monkeypatch, head, base, env, code, has, hasnt):
    g, shas, checkout = repo
    checkout(head)
    ref = shas[base] if isinstance(base, int) else base
    if env:
        monkeypatch.setenv("FORGE_BASE", ref)
    c, o = run(sz, g, *(["--base", ref] if ref and not env else []))
    assert c == code and has in o and (hasnt is None or hasnt not in o) and ("\n" + o).count("\ndoor:") == (c == 1 and hasnt != "door:"), o


# expected from: C1-2 part2:100-105; B16 part8:105 and F180 (not set); B20 part9:134 (figure line); the brief section 4
@pytest.mark.parametrize("files, code, has", [
    ({}, 0, ["not set", "absent: 0", "tests: 0 lines, product: 0 lines"]),
    ({"bakery/tools/a.py": "a = 1\n\nb = 2\nc = 3\n"}, 0, ["3 nonblank_lines"]),
    ({"bakery/tools/a.py": "a\nb\nc\nd\n"}, 1, ["new: forge/budgets.json::bakery_code"]),
    ({"bakery/data/gate-rules.yaml": "{not json"}, 2, ["cannot judge"]),
    ({"bakery/data/gate-rules.yaml": '{"rows": []}', "forge/tools/t.py": "x\n", "forge/tests/t.py": "x\ny\n"}, 0,
     ["gate_rules: 0 rows", "tests: 2 lines, product: 1 lines (ratio 2.00)"]),
    ({"forge/budgets.json": "{not json"}, 2, ["cannot judge"]),
    ({"forge/budgets.json": json.dumps({"rows": {"x": {"unit": "bytes", "paths": ["a"], "ceiling": -1}}})}, 2, ["ceiling"]),
    ({"forge/budgets.json": json.dumps({"rows": {"crap_limit": None}})}, 2, ["unit"]),
    (budg({"go_coverage": {"unit": "limit", "floor": 85}}), 0, ["go_coverage: floor 85"]),
    (budg({"go_coverage": {"unit": "limit", "floor": 101}}), 2, ["go_coverage"]),
    (budg({"go_coverage": {"unit": "limit", "floor": True}}), 2, ["go_coverage"]),
    (budg({"go_other": {"unit": "limit", "floor": 80}}), 0, ["go_other: floor 80"]),  # verdict F9: a floor row is told by its shape, any key
    (budg({"go_other": {"unit": "limit", "floor": -1}}), 2, ["row go_other"]),
    (budg({"go_other": {"unit": "limit", "floor": 80, "ceiling": 90}}), 2, ["row go_other"]),
    ({"bakery/cmd/x/main.go": "package main\n", "bakery/cmd/x/main_test.go": "package main\n"}, 0,
     ["tests: 1 lines, product: 1 lines"]),
    ({"forge/budgets.json": json.dumps({"rows": {"x": {"unit": "bytes", "paths": ["a"], "ceiling": None}}}), "a": "12345"}, 0,
     ["x: 5 bytes (no ceiling: measured only)"]),  # W-226
    ({"forge/budgets.json": json.dumps({"rows": {"crap_limit": {"unit": "limit", "ceiling": None}}})}, 2, ["ceiling"]),
    ({"forge/budgets.json": json.dumps({"rows": {"stage_start_load": {"unit": "bytes"}}})}, 2, ["C4-6 not built"]),
    ({"forge/hooks/git/pre-push": "a\nb\n", "forge/tools/t.py": "x\n"}, 0, ["product: 3 lines"]),
    ({"forge/tests/old.py": b"# caf\xe9\n"}, 0, ["(ratio n/a: forge/tests/old.py: not UTF-8 at byte offset 5)"]),
    ({"forge/hooks/git/blob": b"\x00\xff"}, 0, ["(ratio n/a: forge/hooks/git/blob: not UTF-8 at byte offset 1)"]),
    ({"bakery/tools/a.py": b"a = '\xe9'\n"}, 2, ["bakery/tools/a.py: not UTF-8"]),
    (budg({"mechanisms": {"unit": "mechanisms", "ceiling": None}}), 2, ["HEAD: tree unreadable"]),  # AR-27, t-2128 G1: no repo
    # phase 3 spec, section 7: the ceilings of the project's twin; the dispatch t-11441ZSB edge 10 and its battery
    (over('{"ceilings": {"rules_worker": 5}}', "123456789"), 1, ["value 9 > ceiling 5"]),
    (over('{"ceilings": {}}'), 0, ["rules_worker: absent: 0 (ceiling 12288)"]),
    (over('{"ceilings": {"rules_worker": 0}}'), 0, ["ceiling 0"]),
    (over(""), 2, ["budgets.json: empty"]),
    (over('{"ceilings": null}'), 2, ["ceilings must be an object"]),
    (over('{"ceilings": [1]}'), 2, ["ceilings must be an object"]),
    (over('{"ceilings": {"oven": 1}}'), 2, ["ceilings: oven is no row of forge/budgets.json"]),
    (over('{"ceilings": {"stage_start_load": 1}}'), 2, ["ceilings: stage_start_load names a row that has no ceiling"]),
    (over('{"ceilings": {"rules_worker": -1}}'), 2, ["rules_worker must be a whole number from 0"]),
    (over('{"ceilings": {"rules_worker": 1.5}}'), 2, ["rules_worker must be a whole number from 0"]),
    (over('{"ceilings": {"rules_worker": "6"}}'), 2, ["rules_worker must be a whole number from 0"]),
    (over('{"ceilings": {"rules_worker": true}}'), 2, ["rules_worker must be a whole number from 0"]),
    (over('{"ceilings": {"rules_worker": 1, "rules_worker": 2}}'), 2, ["the key rules_worker stands twice"]),
    (over('{"ceiling": {}}'), 2, ["the key ceiling does not join"]),
])
def test_size(tmp_path, files, code, has):
    put(tmp_path, dict(budg(B), **files))
    c, o = run(sz, tmp_path)
    assert c == code and all(h in o for h in has), o


def test_files_absent(tmp_path):
    assert run(sz, tmp_path)[0] == 2


def test_coverage_ratchet():
    # expected from: C1-9, B20. A lower coverage requirement loosens the budget.
    before = {"go_coverage": {"unit": "limit", "floor": 85}}
    after = {"go_coverage": {"unit": "limit", "floor": 84}}
    assert "go_coverage" in sz.raised(before, after)
    assert not sz.raised(after, before)


# expected from: C1-9 K5: each Go package folder owes a mechanism row and tests do not count as product
def test_go_packages(tmp_path_factory):
    files = {"bakery/tools/a/a.go": "package a\n\nfunc a() {}\n", "bakery/cmd/b/main.go": "package main\n",
             "bakery/tools/a/a_test.go": "package a\n\nfunc TestA() {}\n", "bakery/other_test.go": "package bakery\n"}
    g, shas, _ = world(tmp_path_factory, [("base", budg(B)), ("go", files)])
    found = sz.items(g, "HEAD")
    assert {"bakery/tools/a", "bakery/cmd/b"} <= found
    output = io.StringIO()
    with contextlib.redirect_stdout(output):
        assert sz.owed(g, shas[0], print) == 1
    assert "bakery/tools/a" in output.getvalue() and "bakery/cmd/b" in output.getvalue()
    assert sz.figure(g, CODE) == "tests: 2 lines, product: 3 lines (ratio 0.67)"
    assert sz.measure(g, {"paths": ["bakery/**/*.go"], "unit": "nonblank_lines"}) == 3


# expected from: B16 (b) part8:104 and K2, the verdict t-2128 rows W1-W5: a new tool/hook/yaml/settings entry without a `mechanism:` line red, with it
# green, a `card <id>` part allowed, a blank part red, a covered id is a whole token, a removed tool green, a rename red, a line for no new item printed;
# review 2: G3 (a command id is built encoded, its line covers it), G6 (the Lead: a command-less entry printed, no item), G10 (the Lead: gate rows by
# id, a dashboard.yaml refused), G1/G5 (malformed settings and a ci row with no id: exit 2); review 3: H1 (a tool path with a space is covered by
# its printed id, N23), H2 (a gate row with a non-string id: exit 2)
FULL = {"protects": "p", "origin": "o", "cost": "c", "pays": "y", "detector": "d", "skip": "s"}
RJ = lambda ids, over={}: {sz.ROWS: json.dumps({"rows": [dict(FULL, id=i, **over.get(i, {})) for i in ids]})}  # a row per line is the file's form, not read here
S, Y, Z, T = sz.ROWS, "forge/tools/y.py", "forge/tools/z.py", "forge/tools/"
A, Y2 = T + "a.py", T + "y2.py"
PY ='python "$X/forge/hooks/%s"'
SET = lambda ev, *cmds: json.dumps({"hooks": {ev: [{"hooks": [{"type": "command", "command": c} if c else {"type": "prompt"} for c in cmds]}]}})


@pytest.fixture(scope="module")
def mech(tmp_path_factory):
    h, sh = PY % "h.py", "bash forge/hooks/guard.sh"
    steps = [("base", dict(budg({"mechanisms": {"unit": "mechanisms", "ceiling": None}}), **{"forge/tools/a.py": "a\n", "forge/hooks/check.py": "c\n", "forge/ci-jobs.json": '[{"id": "size"}]'})),
             ("tool", {"forge/tools/x.py": "x\n"}), ("y with a row", dict(RJ([S, Y]), **{Y: "y\n"})),
             ("z with a row lacking cost", dict(RJ([S, Y, Z], {Z: {"cost": ""}}), **{Z: "z\n"})), ("git hook", {"forge/hooks/git/pre-push": "p\n"}),
             ("yaml", {"forge/k.yaml": "k: 1\n"}), ("settings", {".claude/settings.json": SET("Stop", h)}),
             ("moved between events", {".claude/settings.json": SET("Start", h)}), ("note", {"README": "r\n"}),
             ("non-python and prompt entries", {".claude/settings.json": SET("Start", h, sh, None)}), ("bakery yaml", {"bakery/data/q.yaml": "q: 1\n"}),
             ("refs_scan with a row", dict(RJ([S, Y, Z, T + "refs_scan.py"], {Z: {"cost": ""}}), **{T + "refs_scan.py": "r\n", "forge/ci-jobs.json": '[{"id": "size"}, {"id": "refs"}]'})),
             ("precheck", {"forge/tools/precheck.py": "p\n", ".claude/settings.json": SET("Start", h, sh, None, PY % "check.py")}),
             ("x removed, a row naming no item", dict(RJ([S, Y, Z, T + "refs_scan.py", T + "q.py"], {Z: {"cost": ""}}), **{"forge/tools/x.py": None})),
             ("rename", {"forge/tools/y.py": None, "forge/tools/y2.py": "y\n"}), ("non-ascii name", {"forge/tools/\u0444.py": "f\n"}),
             ("echo hi and a b with rows", dict(RJ([S, Y, Z, T + "refs_scan.py", T + "q.py", "settings:echo%20hi", T + "a%20b.py"], {Z: {"cost": ""}}),
                  **{".claude/settings.json": SET("Stop", h, sh, None, PY % "check.py", "echo  hi"), "forge/tools/a b.py": "ab\n"})),
             ("gate", {"bakery/data/gate-rules.yaml": '{"rows": [{"id": "X1"}]}'}),
             ("ci row with no id", {"forge/ci-jobs.json": '[{"id": "size"}, {"name": "refs"}]'}),
             ("malformed settings", {"forge/ci-jobs.json": '[{"id": "size"}]', ".claude/settings.json": '{"hooks": {"Stop": {"hooks": []}}}'}),
             ("views", {".claude/settings.json": SET("Stop", h), "bakery/data/dashboard.yaml": '{"rows": []}'}),
             ("gate id not a string", {"bakery/data/dashboard.yaml": None, "bakery/data/gate-rules.yaml": '{"rows": [{"id": 5}]}'}),
             ("a, y2 answered", dict(RJ([S, A, Y2]), **{"bakery/data/gate-rules.yaml": '{"rows": []}'})), ("y2 partial", RJ([S, A, Y2], {Y2: {"detector": "none -- no check", "origin": "none -- prediction"}})), ("y2 loses protects", RJ([S, A, Y2], {Y2: {"detector": "", "protects": ""}})),
             ("repeated id", RJ([S, A, A])), ("rows a dict", {S: '{"rows": {"a": 1}}'}), ("file null", {S: "null"}), ("file deleted", {S: None}),
             ("nine view rows", dict(RJ([S, A, Y2]), **{"bakery/data/dashboard.yaml": json.dumps({"rows": [{"id": "V%d" % n} for n in range(1, 10)]})})),
             ("shell tool", {"forge/tools/x.sh": "x\n"})]
    return world(tmp_path_factory, steps)


@pytest.mark.parametrize("head, code, has", [(1, 1, "x.py no complete row in forge/mechanisms.json or its twin in forge/project: lacks protects, origin, cost, pays, detector, skip"), (2, 0, "mechanism rows:"), (3, 1, "z.py no complete row in forge/mechanisms.json or its twin in forge/project: lacks cost\n"),
                                             (4, 1, "mechanism::forge/hooks/git/pre-push"), (5, 1, "mechanism::forge/k.yaml"),
                                             (6, 1, "mechanism::settings:h.py"), (7, 0, "mechanisms:"), (8, 0, "mechanisms:"),
                                             (9, 1, "mechanism::settings:guard.sh"), (10, 1, "mechanism::bakery/data/q.yaml"),
                                             (11, 1, "mechanism::ci:refs"), (12, 1, "mechanism::settings:check.py"),
                                             (13, 0, "ignored: mechanism row `forge/tools/q.py`"), (14, 1, "mechanism::forge/tools/y2.py"),
                                             (15, 1, "mechanism::forge/tools/"),
                                             (16, 0, "not counted: Stop hook entry without a command (type prompt)"),
                                             (17, 1, "mechanism::gate:X1"), (18, 2, "forge/ci-jobs.json: each row needs"),
                                             (19, 2, "hooks must be"),
                                             (21, 2, "gate-rules.yaml: each row needs"),
                                             (30, 1, "mechanism::forge/tools/x.sh")])  # t-10997AQF review F14
def test_mechanism_lines(mech, head, code, has):
    g, shas, checkout = mech
    checkout(head)
    c, o = run(sz, g, "--base", shas[head - 1])
    assert c == code and has in o and ("new:" in o) == (code == 1), o
    assert head != 11 or "refs_scan" not in o  # the ci job `refs` is not answered by the row of the tool `refs_scan.py`
    assert head != 8 or "mechanism lines not judged" in run(sz, g)[1]  # no base: nothing owed, and it says so (F5)


# expected from: 2.4 of the spec 20261202-code-held-build.md and W-285: gaps only shrink against the base named, a null or deleted file is judged as such
@pytest.mark.parametrize("head, base, code, has", [(23, 22, 1, "y2.py no complete row in forge/mechanisms.json or its twin in forge/project: lacks detector\n"),
                                             (24, 23, 1, "y2.py no complete row in forge/mechanisms.json or its twin in forge/project: lacks protects\n"), (25, 22, 2, "a repeated id"),
                                             (26, 22, 2, 'must be {"rows"'), (27, 22, 2, 'null is no table'), (28, 22, 1, "mechanism::forge/mechanisms.json deleted"), (29, 22, 1, "mechanism::view:V9"), (0, 0, 0, "mechanism rows: 0 of")])
def test_mechanism_rows(mech, head, base, code, has):
    g, shas, checkout = mech
    checkout(head)
    c, o = run(sz, g, "--base", shas[base])
    assert c == code and has in o and ("new:" in o) == (code == 1), o


# expected from: B16 (a) part8:103 (layer3_kept counts the reason lines under the heading, shrink-only), K4, AGENTS 1024 B row; PARA is the real
# heading paragraph of forge/TESTING.md, which wraps, never its live lines (verdict t-2128 F1; review 2 G2, G4: K3 a later section, K4 a split list)
PARA = re.search(r"Kept outside the layers.*?\n[ \t\r]*\n", open(os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))),
                                                                             "TESTING.md"), "rb").read().decode(), re.S).group(0)
@pytest.mark.parametrize("text, code, has", [("Kept outside the layers\n- a\n- b\n", 1, "layer3_kept"), ("Kept outside the layers\n- a\n", 0, "1 kept"),
                                             ("no heading\n- a\n", 0, "0 kept"), (PARA + "none yet.\n", 0, "0 kept"),
                                             (PARA + "- a\n  wraps\n- b\n\n## Later\n- x\n", 1, "2 kept"),
                                             ("Kept outside the layers\n- t1\n- t2\n\n- t3\n", 1, "3 kept")])
def test_layer3_kept(tmp_path, text, code, has):
    put(tmp_path, dict(budg({"layer3_kept": {"unit": "kept", "paths": ["T.md"], "ceiling": 1}}), **{"T.md": text}))
    c, o = run(sz, tmp_path)
    assert c == code and has in o, o


def limits(ceiling, **more):
    return json.dumps({"rows": {"rules_worker": {"unit": "bytes", "paths": ["CLAUDE.md"], "ceiling": ceiling}, **more}})


def jobs(*ids):
    return json.dumps([{"id": i, "command": "c", "card": "X", "state": "built"} for i in ids])


GEN, CI_GEN, MF, TW, CI_TW = ("forge/budgets.json", "forge/ci-jobs.json", "forge/manifest.json", "forge/project/budgets.json",
                              "forge/project/ci-jobs.json")
MINE = {"mine": {"unit": "limit", "ceiling": 1}}


def release(version, budgets, ci_jobs):
    return {GEN: budgets, CI_GEN: ci_jobs, MF: manifest_of(version, {GEN: budgets, CI_GEN: ci_jobs})}


OLD = release("1.0.0", limits(100), jobs("size", "old"))
UP = release("2.0.0", limits(200), jobs("size"))
RAISE = "ratchet-raise: budgets.json rules_worker -- W-1"


# expected from: the phase 3 spec, section 7 and section 10; dispatch t-11441ZSB edges 4, 5, 6, 9 and 10
@pytest.mark.parametrize("base, head, message, size, listed, has", [
    ({}, UP, "m", 0, 0, "ceiling 200"),
    ({}, {**UP, TW: '{"ceilings": {"rules_worker": 300}}'}, "m", 1, 0, "needs `ratchet-raise: budgets.json rules_worker"),
    ({}, {**UP, TW: '{"ceilings": {"rules_worker": 300}}'}, RAISE, 0, 0, "ceiling 300"),
    ({}, {**UP, TW: '{"ceilings": {"rules_worker": 150}}'}, "m", 0, 0, "ceiling 150"),  # a lowering asks nothing
    ({}, {**UP, CI_TW: "[]"}, "m", 0, 1, "built row absent"),
    ({**release("1.0.0", limits(100, **MINE), jobs("size", "old")), TW: '{"ceilings": {"mine": 2}}'}, {**UP, TW: '{"rows": {}}'}, "m", 0, 0,
     "ceiling 200"),  # the release drops a row the project had given room, and raises another
    ({}, {GEN: limits(200), MF: manifest_of("1.0.0", {GEN: limits(200), CI_GEN: jobs("size", "old")})}, "m", 1, 0, "ceiling 100 -> 200"),
    ({}, {CI_GEN: jobs("size")}, "m", 0, 1, "built row absent"),
    ({MF: None}, release("1.0.0", limits(200), jobs("size", "old")), "m", 1, 0, "ceiling 100 -> 200"),
    ({TW: json.dumps({"rows": MINE})}, {**release("2.0.0", limits(100, **MINE), jobs("size", "old", "mine")), TW: '{"rows": {}}',
                                        CI_TW: "[]"}, "m", 0, 0, "mine: limit 1"),  # the release took the project's rows over
])
def test_the_checks_of_an_update(tmp_path_factory, monkeypatch, base, head, message, size, listed, has):
    start = {**data_file(), REGF: json.dumps({"schema": "words/2", "records": [{"id": "W-1", "kind": "word"}]}), "CLAUDE.md": "x",
             CI_TW: jobs("mine"), TW: '{"rows": {}}', **OLD, **base}
    g, shas, _ = world(tmp_path_factory, [("base", start), (message, head)])
    code, out = run(sz, g, "--base", shas[0])
    monkeypatch.setattr(ci, "ROOT", g)
    said = io.StringIO()
    with contextlib.redirect_stdout(said):
        codes = [ci.check(ci.jobs(g), shas[0], to) for to in (None, "HEAD")]
    assert code == size and codes == [listed, listed] and has in out + said.getvalue(), out + said.getvalue()
