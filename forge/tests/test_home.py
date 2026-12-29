# card: L-705ZSB
"""Tests that read this project's real files or run its own tools; each test names its file. They came from the general files
named in their imports, with the same expected values."""
import json
import os
import re
import shutil
import subprocess
import sys
import time
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "forge" / "tools"))
sys.path.insert(1, str(ROOT / "forge"))  # board
import band
import ci
import crap_ratchet as crap
import other_vendor as ov
import product_docs
import project
import ratchets
import test_band
import test_hooks
import test_other_vendor
import test_ratchets_root
from helpers import symlink_to
sys.path.insert(2, str(ROOT / "forge" / "tests" / "fixtures"))
from codex_stand import FAKE, wrap
from test_hooks import FIX, git, hook, put, ss, table, tok
from test_product_docs import release
from test_ratchets import put as put_files
from test_ratchets_root import judge
from test_start_cloud import FORGE, sst
from test_start_cloud import world as start_world
from test_start_tools import EDIT_A, EDIT_B, STORE, cut_file_check

# the fixtures of other files, by assignment: the two autouse ones run every test here in tmp_path, without GIT_*, FORGE_SESSION and CLAUDE_ENV_FILE
no_harness_env_file, cwd_in_tmp_no_git_env = test_hooks.no_harness_env_file, test_hooks.cwd_in_tmp_no_git_env
leaky, world, root_link = test_hooks.leaky, test_ratchets_root.world, test_ratchets_root.root_link
PRICE = "measure/tools/price.py check --base HEAD"
# rows of the project's own tools, in the form of test_ratchets_root.py's table
TOOLS = ["forge/tools/universality.py %s", "forge/tools/go_checks.py %s fmt"]
REFUSED = [u % "" for u in TOOLS] + ["forge/tools/install_smoke.py", "forge/tools/factory_build.py check", PRICE]
PASS = [(u % "--root={other}", "{other}", {}) for u in TOOLS] + [
    (PRICE, "measure", {}), ("{out}/link/" + PRICE, "{out}/link/forge", {}), (PRICE, "{out}", {}), ("forge/tools/install_smoke.py", "forge", {"PATH": "{out}"}),
    ("forge/tools/install_smoke.py", "forge", {"PATH": "{own}/forge"}), ("forge/tools/factory_build.py check", "forge", {"PATH": "{own}/forge"})]


# a fixture per link: a refused link skips the rows that walk it, not the module
@pytest.fixture(scope="module")
def git_link(world):
    symlink_to(Path(world["own"], "forge", "git"), shutil.which("git"))  # a PATH with git and no Go


@pytest.mark.parametrize("row, cwd, env, refused", [(r, "{other}", {}, True) for r in REFUSED] + [
    ("forge/tools/factory_build.py " + m, "{other}", {"PATH": "{own}/forge"}, True) for m in ("host", "build")] + [p + (False,) for p in PASS])  # re-review t-10698LOQ N2: git, no Go, so a broken refusal cannot build
def test_refused_only_from_a_foreign_cwd_naming_both_roots(world, request, row, cwd, env, refused):
    if env.get("PATH") == "{own}/forge":
        request.getfixturevalue("git_link")
    judge(world, request, row, cwd, env, refused)


# expected from: card C1-5 (the value is never printed; the project's own table is no finding of its own scan); reads
# forge/project/project.json and the table its key secret_patterns names
def test_real_secret_table_passes_itself(leaky):
    r = leaky[0]
    real = project.read(str(ROOT), ("secret_patterns",))["secret_patterns"]
    for rel in (test_hooks.TABLE, real):  # read at the fixture's path, and staged at its own name, which is judged too
        put(r + "/" + rel, (ROOT / real).read_text(encoding="utf-8"))
    git(r, "add", "--", real)
    out = hook("secret_scan.py", ["--staged"], r)
    git(r, "reset", "-q")
    put(r + "/" + test_hooks.TABLE, table(FIX))
    assert out[0] == 0 and tok() not in out[1]


# expected from: L-457WAS, the t-10318WAS re-review fixes 1-2 and the t-10332WAS plan review; the five rows read the real logs/retro/ file and logs/journal/
@pytest.mark.parametrize("day,calls,tx,edits,code,note", [
    (None, (), False, [], 0, STORE), (None, (), False, [EDIT_A], 1, STORE), (None, (), False, [EDIT_B], 1, STORE),  # untouched, (a), (b)
    (None, (), False, [EDIT_A, EDIT_B], 1, STORE), (None, (), False, [("refuse (words.py): 31\n", "")], 1, STORE),  # (c); a store line gone
])
def test_retro_check_cut_file_after_a_host_local_drop(tmp_path, day, calls, tx, edits, code, note):
    cut_file_check(tmp_path, day, calls, tx, edits, code, note)


# expected from: the N1 card of 20261220-ci-groups-draft.md (T1); reads forge/ci-jobs.json
def test_real_list_every_built_row_in_one_entry():
    rows = ci.jobs()
    ran = [i for e in ci.entries(rows) for i in ci.expand(rows, e["id"])[0]]
    assert sorted(ran) == sorted(r["id"] for r in rows if r["state"] == "built"), ran


# reads .github/workflows/board-data.yml
def test_workflow_publishes_from_main_only():
    """expected from: spec 20261223-board-queue-digest item 2 (data joint: the workflow read as text)."""
    text = (ROOT / ".github/workflows/board-data.yml").read_text(encoding="utf-8")
    assert "pull_request" not in text
    assert re.findall(r"branches.*", text) == ["branches: [main]"]
    assert re.findall(r"(?m)^ *permissions:.*(?:\n  .+)*", text) == ["permissions:\n  contents: write"]
    assert "\n    if: github.ref == 'refs/heads/main'\n" in text
    assert "queue.json" in text and ":refs/heads/board-data" in text
    assert re.search(r"actions/checkout@v4\n +with:\n +ref: main\n", text)  # review F1: the newest main, not the event's commit
    assert re.search(r"(?m)^concurrency:\n  group: .*github\.ref", text)  # review F1: another ref never cancels main
    assert "fetch-depth: 0\n" in text.replace("\r", "") and "paths:" not in text  # a landing that left the list alone publishes too


# expected from: the N1 card of 20261220-ci-groups-draft.md (T6, T7); the two tests read forge/ci-jobs.json, the second .github/workflows/ci.yml too
def test_ci_real_list_setup():
    rows = ci.jobs()
    for r in (r for r in rows if r["state"] == "built"):
        need_go = any(w in r["command"] for w in ("go_checks.py", "go -C", "factory_build.py", "install_smoke.py", "product_docs.py"))
        need_pip = any(w in r["command"] for w in ("pytest", "crap_ratchet", "lint_ratchet", "vulture_ratchet"))
        assert "go" in r.get("setup", ci.SETUP) or not need_go, r["id"]
        assert "pip" in r.get("setup", ci.SETUP) or not need_pip, r["id"]
    assert {(r.get("group"), r.get("runner", "ubuntu-latest")) for r in rows if "group" in r} == {
        ("quick-a", "ubuntu-latest"), ("quick-b", "ubuntu-latest"), ("quick-c", "ubuntu-latest"), ("go-cover", "ubuntu-latest"), ("suite", "ubuntu-latest")}


# expected from: the phase 2 spec, section 7, "One text for two workflows"
def test_the_shipped_workflow_is_ours_without_the_project_lines():
    ours, kept, inside = (ROOT / ".github/workflows/ci.yml").read_bytes(), [], False
    for line in ours.split(b"\n"):
        if line.strip() in (b"# project lines", b"# end of project lines"):
            inside = line.strip() == b"# project lines"
        elif not inside:
            kept.append(line)
    assert b"\n".join(kept) == (ROOT / "forge/start/ci.yml").read_bytes()


def test_ci_setup_steps_in_workflow():
    text = open(os.path.join(ci.ROOT, ".github", "workflows", "ci.yml"), encoding="utf-8").read()
    ifs = "\n".join(l for l in text.splitlines() if l.strip().startswith(("if:", "- if:")))
    assert all(re.search(r"matrix\.%s\b" % item, ifs) for item in ci.SETUP)
    text = re.sub(r"(?m)^ *# (end of )?project lines$", "", text)  # the markers of section 7 of the phase 2 spec name no job
    listed = ci.jobs()
    names = {r["id"] for r in listed} | {r["group"] for r in listed if "group" in r}
    assert not [n for n in names if re.search(r"(?<![\w-])%s(?![\w-])" % re.escape(n), text)]


# expected from: C1-8, C1-9, TESTING rule 7, L-677NVY (tlc needs java: Actions only). These jobs run on Actions even when skipped at pre-push.
def test_ci_real_list_local_false_set():
    rows = ci.jobs()
    assert {r["id"] for r in rows if r.get("local", True) is False} == {
        "tests", "factory-build", "vulture", "go-mod", "go-fmt", "go-test", "go-vet", "go-dead",
        "go-crap", "go-crap4go", "go-cognitive", "go-staticcheck", "go-errcheck", "go-clone", "go-race", "go-fuzz", "go-windows", "install-smoke",
        "install-smoke-windows", "product-docs", "tlc", "release-tree", "release-tree-core", "release-tree-windows"}
    assert [(r["id"], r["runner"]) for r in rows if "runner" in r] == [
        ("go-windows", "windows-latest"), ("install-smoke-windows", "windows-latest"), ("release-tree-windows", "windows-latest")]


# expected from: forge/specs/20261227-release-readme-spec.md, section 8, test 2; reads factory/, forge/product-docs.json and the 1.3.0 notes in forge/specs/
def test_readme_of_the_real_overview_and_data_is_written(tmp_path, capsys):
    root = product_docs.ratchets.ROOT
    shutil.copytree(os.path.join(root, "factory", "docs"), tmp_path / "rel" / "package" / "docs")
    for name in ("README.md", "START.md"):
        shutil.copy(os.path.join(root, "factory", name), tmp_path / "rel" / "package" / name)
    (tmp_path / "rel" / "package" / "bin" / "x-1").mkdir(parents=True)
    (tmp_path / "rel" / "package" / "bin" / "x-1" / "p").write_bytes(b"")
    with open(os.path.join(root, "forge", "specs", "20261225-1.3.0-release-notes.md"), encoding="utf-8") as handle:
        files = {"n.md": handle.read()}
    code, out, made = release(tmp_path, capsys, files, os.path.join(root, "forge", "product-docs.json"), "--version", "1.3.0")
    assert code == 0 and made, out


# expected from: forge/specs/20261227-product-docs-tool-spec.md, section 5.5; reads forge/product-docs.json and the folders its kinds name
def test_real_file_kinds_list_from_the_real_tree():
    root = product_docs.ratchets.ROOT
    kinds = product_docs.ratchets.read_json(os.path.join(root, "forge", "product-docs.json"), "data")["kinds"]
    listed = [product_docs.items_of(root, kind, name)[0] for name, kind in kinds.items() if kind["from"] == "files"]
    assert listed and all(listed)


# expected from: L-462WAS (the cloud block inside CAP); reads the real hooks, .claude/settings.json and project.json, copied into a checkout of its own, and forge/budgets.json
def test_cap_at_the_boot_page_ceiling_on_the_cloud_host(tmp_path, monkeypatch):
    ceiling = json.load(open(os.path.join(FORGE, "budgets.json"), encoding="utf-8"))["rows"]["boot_page"]["ceiling"]
    root = Path(start_world(tmp_path, monkeypatch))  # its own checkout: no neighbour or worktree of the running one
    shutil.copytree(ROOT / "forge" / "hooks", root / "forge" / "hooks", ignore=shutil.ignore_patterns("__pycache__"))
    (root / ".claude").mkdir()
    for rel in ("forge/project/project.json", ".claude/settings.json"):
        shutil.copy(ROOT / rel, root / rel)
    (root / "forge/project/COORDINATOR.md").write_text("role lines", encoding="utf-8")
    now = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    for n in range(7):  # the neighbours part at its longest cut form
        (root / ("logs/journal/n%d.jsonl" % n)).write_text(json.dumps({"ts": now, "task": "t-%d" % n, "event": "dispatch"}) + "\n", encoding="utf-8")
    monkeypatch.setenv("CLAUDE_CODE_REMOTE", "true")
    monkeypatch.setattr(sst, "boot_block", lambda root: ("B" * ceiling, True, None))
    out = sst.compose(str(root), "resume")
    assert sst.emitted(out) <= sst.CAP and "\nother repos: Xartaxana/QAFactory (qa-factory/)" in out and "\ncloud host (CLAUDE_CODE_REMOTE=true)" in out and out.rsplit("\n", 1)[-1].startswith("re-read now, whole") and out.endswith(", forge/project/COORDINATOR.md") and out.startswith("B" * ceiling + "\n")


# expected from: card B7 (K2), --close prints every carriers row; reads forge/carriers.json and its twin forge/project/carriers.json
def test_carriers_table_prints_every_row(tmp_path):
    rows = project.rows(str(ROOT), "forge/carriers.json")
    assert "forge/specs" in [r["carrier"] for r in rows] and all(set(r) == {"carrier", "what goes there", "writer"} and r["writer"] in ("hand", "tool") for r in rows)
    for rel in ("forge/carriers.json", "forge/project/carriers.json"):
        if (ROOT / rel).is_file():
            (tmp_path / rel).parent.mkdir(parents=True, exist_ok=True)
            shutil.copy(ROOT / rel, tmp_path / rel)
    done = subprocess.run([sys.executable, "-B", str(ROOT / "forge" / "tools" / "snapshot.py"), "--root", str(tmp_path), "--close"],
                          capture_output=True, encoding="utf-8", env=dict(os.environ, PYTHONIOENCODING="utf-8"), timeout=60)
    out = done.stdout.replace("\r\n", "\n")
    assert done.returncode == 0 and "\n".join("%s -> %s" % (r["what goes there"], r["carrier"]) for r in rows) + "\n" in out, out


# expected from: card C1-5; reads the table through forge/project/project.json
def test_table_real_seed_rows():
    rows = ss.load_table(str(ROOT))
    blob = {"aws": "AKIA" + "ABCDEFGHIJ012345", "gh": "gh" + "p_" + "a1" * 18, "pat": "github" + "_pat_" + "a" * 22,
            "ant": "sk-" + "ant-" + "a" * 24, "slack": "xo" + "xb-" + "1234567890ab", "pem": "-----BEGIN " + "PRIVATE KEY-----",
            "jwt": "ey" + "J" + "a" * 12 + ".ey" + "J" + "b" * 12 + ".", "name": "aws_secret_" + "access_key",
            "assign": 'api_' + 'key = "' + "a" * 20 + '"'}
    paths = {".env.example": 1, "d/id_rsa": 1, "credentials.json": 1, "credentials.conf": 1, "k.pem": 1, "secrets.py": 0, "x/envelope.txt": 0}
    for text in blob.values():
        ss.blobs, old = (lambda *a, t=text: iter([t.encode()])), ss.blobs
        try:
            assert len(ss.scan(str(ROOT), rows, [("x", "f.txt", "sha" + text)])) == 1, text
        finally:
            ss.blobs = old
    ss.blobs, old = (lambda *a: iter([b"clean"])), ss.blobs
    try:
        assert {p: len(ss.scan(str(ROOT), rows, [("x", p, "s" + p)])) for p in paths} == paths
    finally:
        ss.blobs = old


# expected from: L-449PGG (the header, bearer and JWT rules moved from secret_rows.go to the table; the Go side proves the same
# samples in secret_rows_test.go TestRedact, rows "authorization", "bearer", "JWT overlap", "ref header"); reads the table through forge/project/project.json
def test_secret_moved_rules_python():
    rows, v = ss.load_table(str(ROOT)), "z" * 20
    head = "Author" + "ization"
    hit = ["%s: Basic %s" % (head, v), "Cookie" + ": a=1; b=" + v, "saw Bear" + "er " + v, "ey" + "J" + "a" * 12 + ".ey" + "J" + "b" * 12 + "." + v]
    # F5: doc placeholders the old scanner passed; F3: \s and \b are ASCII as in RE2 (a no-break space does not split a header value)
    hit += ["%s: Basic %s\u00a0%s" % (head, "z" * 10, "z" * 10), "\u00e9bearer " + v, "%s: Bearer <token>%s" % (head, v)]
    # F8: a token in brackets is no placeholder word; F10: \v does not split a value, as in RE2; F13: Go's TrimSpace keeps \x1f
    hit += ["%s: Bearer <%s>" % (head, "a1b2" * 6), "%s: Bearer {%s}" % (head, "a1b2" * 6), "%s: Basic %s\x0b%s" % (head, "z" * 10, "z" * 10), "%s: $TOKEN\x1f" % head]
    spared = ["%s: Bearer <token>" % head, "%s: Bearer {token}" % head, "Cookie" + ": session=<value>", "%s: Bearer ${TOKEN}" % head, "%s: $TOKEN" % head, "%s: only admins may delete users" % head, "Cookie" + ": consent banner shows twice"]
    for text, n in [(t, 1) for t in hit] + [(t, 0) for t in spared]:
        ss.blobs, old = (lambda *a, t=text: iter([t.encode()])), ss.blobs
        try:
            assert len(ss.scan(str(ROOT), rows, [("x", "f.txt", "sha" + text)])) == n, text
        finally:
            ss.blobs = old


@pytest.mark.parametrize("text,live", [("none", False), ("none: closed by W-475JGZ", False), ("None", False), (" NONE: x ", False), ("a text", True), ("", False), (None, False)])
def test_check_coverage_live_rule(text, live):  # expected from: dispatch edge (exactly none or `none:` prefix, strip, any case, is not live)
    from board import check_coverage
    assert check_coverage.open_is_live(text) is live


def test_coverage_on_store(tmp_path):
    """expected from: check_coverage's regexes (`### A1 `, `### C4-1 `, `Фаза n` rows): red names the spec key with no home only;
    a second record keyed A1 is 'duplicated'; the same key as a ref id is a home."""
    import pytest
    sys.path.insert(0, os.path.join(FORGE, "board"))
    import check_coverage
    from worklist import render
    forge = tmp_path / "forge"
    for d in ("archive", "specs"):
        (forge / d).mkdir(parents=True)
    (forge / "archive/x-light-factory-plan.md").write_text("#### Порядок фаз\n| 1. a |\n\nДля фаз\n", encoding="utf-8")
    (forge / "specs/x-light-factory-spec.md").write_text("### A1 a\n### C4-1 b\n")
    (forge / "owner-words.yaml").write_text(__import__("words").render([]))
    (forge / "worklist-rows.yaml").write_text(json.dumps({
        "kinds": [{"id": "build", "label": "b", "color": "c"}, {"id": "milestone", "label": "m", "color": "c", "queue": False}],
        "topics": [{"id": "build", "label": "b"}], "sources": [{"id": "session", "check": "path"}],
        "epics": [{"id": "E", "area": "forge", "label": "l", "title": "t", "goal": "g", "features": [{"id": "F", "title": "t"}]}]}))

    def make(i, **kw):
        return dict({"id": i, "kind": "build", "topic": "build", "text": "t", "source": "session:S", "created": "2026-12-09",
                     "state": "open", "feature": "F"}, **kw)
    ms = make("L-1MS", kind="milestone", key="phase-1", feature=None)
    del ms["feature"]
    recs = [ms, make("L-1AA", key="A1", milestones=["phase-1"], refs=[{"id": "Фаза 1", "source": "x", "title": "t"}]),
            make("L-1BB", feature=None)]
    del recs[2]["feature"]
    (forge / "x").write_text("x")

    def store(rs):
        (forge / "worklist.yaml").write_text(render(rs, []), encoding="utf-8")
    store(recs)
    with pytest.raises(AssertionError, match=r"\['C4-1'\]"):
        check_coverage.verify(tmp_path)
    store(recs + [make("L-1CC", key="A1")])
    with pytest.raises(AssertionError, match=r"source keys: \['A1'"):
        check_coverage.verify(tmp_path)
    green = [recs[0], dict(recs[1], refs=recs[1]["refs"] + [{"id": "C4-1", "source": "x", "title": "t"}]), recs[2]]
    store(green)
    assert "1 open records without feature" in check_coverage.verify(tmp_path)
    # finding 4: A1 is a card and also another record's ref -> still green (a ref mention is never a duplicate)
    store(green + [make("L-1DD", key="B7", refs=[{"id": "A1", "source": "x", "title": "t"}])])
    check_coverage.verify(tmp_path)
    # fix 3: each guard red alone, on keys outside the expected set
    store(green + [make("L-1EE", key="X9"), make("L-1FF", key="X9")])
    with pytest.raises(AssertionError, match="Keys duplicated in the store"):
        check_coverage.verify(tmp_path)
    store(green + [green[2]])
    with pytest.raises(AssertionError, match="Duplicate record ID"):
        check_coverage.verify(tmp_path)


# expected from: T3 of the same draft (section 6, plan review R1): the real list's strings do what crap's own coverage run does
@pytest.mark.skipif(os.name == "nt", reason="the fed run sets a variable the POSIX way")
def test_ci_real_feed(tmp_path, monkeypatch):
    pytest.importorskip("coverage")
    for k in [k for k in os.environ if k.startswith("COVERAGE")]:  # an outer crap run does not measure this one
        monkeypatch.delenv(k)
    real = {r["id"]: r for r in ci.jobs()}["crap"]
    feed, ok, red = real["feed"], tmp_path / "ok", tmp_path / "red"
    assert feed["command"].startswith(real["command"]) and "--tests-exit={exit}" in feed["command"]
    put_files(tmp_path, {"ok/test_c.py": "import subprocess, sys\ndef test_c():\n    subprocess.run([sys.executable, %r, 'matrix'], check=True)\n"
                         % os.path.join(ci.ROOT, "forge", "tools", "ci.py"), "red/test_r.py": "def test_r():\n    assert 0\n", "plain/keep": ""})

    def step(name, share, test):
        cmd = ci.put(feed[name], str(share), module="pytest %s -q -p no:cacheprovider" % test)
        return subprocess.run(cmd, shell=True, cwd=ci.ROOT).returncode

    assert [step(n, ok, ok / "test_c.py") for n in ("before", "run", "after")] == [0, 0, 0]
    plain = crap.run_coverage(ci.ROOT, "%s -q -p no:cacheprovider" % (ok / "test_c.py"), str(tmp_path / "plain"))
    got = crap.read_cov(str(ok / "cov.json"), ci.ROOT)
    assert got == crap.read_cov(plain, ci.ROOT) and got["forge/tools/ci.py"][0]
    assert [step(n, red, red / "test_r.py") for n in ("before", "run")] == [0, 1]


def real_paths(word):
    return project.paths(project.read(str(ROOT), ("code",))["code"], word)


# expected from: L-444PGG (forge/board is a C1-3 root: crap, clone and lint read the word ratchet, so its Python must be in the walked scope)
def test_roots_hold_board_and_scope_walks_it():
    assert "forge/board" in real_paths("ratchet")
    assert "forge/board/serve.py" in ratchets.scope(ratchets.ROOT, real_paths("ratchet"))


# expected from: the key code, word ratchet (the C1-3 roots; the product stands in these lists by its subfolders), L-622IQC
def test_code_root_lists():
    forge = ["forge/tools", "forge/hooks", "forge/board", "measure/tools"]
    assert real_paths("refs") == forge + ["forge/mods", "factory/tools", "factory/cmd"]
    assert real_paths("rule-code") == forge + ["factory/tools", "factory/cmd"]
    product = project.read(str(ROOT), ("product_root",))["product_root"]
    miss = [(r, w) for r in real_paths("ratchet") if r != product for w in ("refs", "rule-code", "product-lines") if r not in real_paths(w)]
    assert not miss, "root missing from a list: %s" % miss


# expected from: the node draft of N5, sections 3.2, 3.3 and 8.3; reads forge/project/project.json and forge/ci-jobs.json
def test_dispatch_reads_this_projects_keys():
    import dispatch
    own = project.read(str(ROOT), dispatch.KEYS_OF["new"])
    assert {n: dispatch.is_reader(n, own) for n in ("factory/x", "measure/tools/x", "measure/tests/x", "measure/runs/x")} == {
        "factory/x": True, "measure/tools/x": True, "measure/tests/x": True, "measure/runs/x": False}
    assert dispatch.mechanism_paths(["factory/RULES.md"], str(ROOT), own).startswith("factory/RULES.md (MECHANISM")
    assert {r["id"] for r in ci.jobs() if r.get("in_dod")} == {"go-crap", "go-cognitive", "go-errcheck", "go-dead", "go-staticcheck", "go-clone"}


# expected from: W-376, calibration.md and siblings.md joined the rule set; reads the joined forge/rule-cuts.json
def test_rule_cuts_root_table():
    import rule_cuts as rc
    files = rc.config_of(ratchets.table(str(ROOT), rc.REL))["files"]
    assert rc.in_set("forge/calibration.md", files) and rc.in_set("forge/siblings.md", files)


def real_run(tmp_path, rates_path):
    """test_band.run with this project's own price module; reads forge/project/project.json."""
    return test_band.run(tmp_path, rates_path, module=band.prices(str(ROOT)).module)


def test_prefix_is_never_a_rate(tmp_path):
    put, msg, row, rates, run = test_band.put, test_band.msg, test_band.row, test_band.rates, real_run
    # expected from: card B12 K2 and B4 (i): exact equality of the model id; `model-a-2026` is not `model-a`; r1 F8: a subagent on another model.
    r = rates(tmp_path, row())
    put(tmp_path, [msg("1", "model-a-2026", input_tokens=7)])
    out = run(tmp_path, r)
    assert out["unknown_rate"] == ["model-a-2026"] and "price" not in out and out["main"]["in"] == 7
    put(tmp_path, [msg("1", input_tokens=7)])
    put(tmp_path, [msg("2", "model-b", input_tokens=1)], sub="a")
    out = run(tmp_path, r)
    assert out["unknown_rate"] == ["model-b"] and "price" not in out and out["sub"]["in"] == 1


def test_price_is_the_one_source(tmp_path):
    put, msg, row, rates, run = test_band.put, test_band.msg, test_band.row, test_band.rates, real_run
    # expected from: card B12 Delivers: price = compute's, dates oldest..newest; a 1h write on a row without cache_write_1h and a long prompt with no row are unknown.
    put(tmp_path, [msg("1", input_tokens=10**6, output_tokens=10**6)])
    put(tmp_path, [msg("2", "model-b", input_tokens=10**6)], sub="a")
    out = run(tmp_path, rates(tmp_path, row(), row("model-b", "2026-03-01")))
    assert (out["price"], out["currency"], out["tariff_from"], out["tariff_to"]) == (4.0, "USD", "2026-01-01", "2026-03-01")
    put(tmp_path, [msg("1", cache_creation={"ephemeral_1h_input_tokens": 10**6})])
    put(tmp_path, [msg("2")], sub="a")  # a 1h write is priced by the row's cache_write_1h, not cache_write
    assert run(tmp_path, rates(tmp_path, row(w1h=', "cache_write_1h": 2')))["price"] == 2.0
    put(tmp_path, [msg("1", cache_creation={"ephemeral_1h_input_tokens": 5})])
    put(tmp_path, [msg("2", input_tokens=1)], sub="a")
    assert run(tmp_path, rates(tmp_path, row()))["unknown_rate"] == ["model-a"]
    put(tmp_path, [msg("1", input_tokens=300)])
    put(tmp_path, [msg("2", "model-b", cache_read_input_tokens=300)], sub="a")
    long = rates(tmp_path, row(extra=', "prompt_over": 200'), row("model-a", "2026-01-02", extra=', "prompt_over": 200').replace("1.25", "1.5"))
    assert run(tmp_path, long)["unknown_rate"] == ["model-b"]  # model-a>200 has a row; model-b has none
    put(tmp_path, [msg("1", input_tokens=300, speed="fast")])
    put(tmp_path, [msg("2", input_tokens=1)], sub="a")
    assert run(tmp_path, rates(tmp_path, row()))["unknown_rate"] == ["model-a@fast"]


def test_band_bad_rate_row_and_mixed_currency(tmp_path):
    # expected from: card B12 K3 and edges: rates.yaml malformed or of two currencies -> `no_rates` with its why, tokens present.
    put, msg, row, rates, run = test_band.put, test_band.msg, test_band.row, test_band.rates, real_run
    put(tmp_path, [msg("1", input_tokens=7)])
    bad = run(tmp_path, rates(tmp_path, "- {not json}\n"))
    assert "not a rate row" in bad["no_rates"] and bad["main"]["in"] == 7
    put(tmp_path, [msg("2", "model-b", input_tokens=1)], sub="a")
    mixed = run(tmp_path, rates(tmp_path, row(), row("model-b").replace("USD", "EUR")))
    assert mixed["no_rates"].startswith("refused, mixed currency") and mixed["main"]["in"] == 7 and mixed["sub"]["in"] == 1


vendor, template = test_other_vendor.world, test_other_vendor.template
WRAP = wrap(Path(ov.adapter(ov.ROOT)[2]).parent)


def test_real_sessions(vendor, capfd):
    """One success and one failure through the adapter as a real process."""
    world, git, head = vendor, test_other_vendor.git, test_other_vendor.head
    PRICE, HARNESS = test_other_vendor.PRICE, test_other_vendor.HARNESS
    world.patch.setenv("FAKE_LOG", str(world.base / "fake.log"))
    world.patch.setenv("GIT_DIR", str(world.root / ".git"))  # the adapter's own git must not see it
    world.patch.setattr(ov, "adapter", lambda root: [sys.executable, "-B", "-c", WRAP.replace("sys.exit", "codex_arm.SETTLE = 0.02; sys.exit")])
    exe = ["--exe", FAKE, "--exe", "ok"]
    assert world.run(*exe, input=world.input, out=world.out) == 0, capfd.readouterr().err
    price = json.loads(capfd.readouterr().out)
    [verdict] = world.verdicts()
    assert verdict.read_bytes() == head(world, 1, "none") + b"## Part whole\n\nOK\n"
    assert set(price) == PRICE | HARNESS and price["exit"] == 0 and price["verdict"] == verdict.relative_to(world.root).as_posix()
    assert json.loads((world.out / "price.json").read_bytes()) == price
    [log] = (world.home / "calls").iterdir()
    assert (world.out / "calls.jsonl").read_bytes() == log.read_bytes()
    assert git(world.root, "status", "--porcelain", "-uall") == "?? " + price["verdict"]  # nothing else under the root
    world.fresh()
    old = set(world.home.rglob("rollout-*"))
    assert world.run("--exe", FAKE, "--exe", "exit1", part="two") == 4
    said = capfd.readouterr()
    adapter, tool, *files = said.err.splitlines()  # the adapter's own stderr comes through
    assert adapter.startswith("codex_arm: exit 15: ") and tool.startswith("other-vendor: session failed: exit 15: ")
    [left] = set(world.home.rglob("rollout-*")) - old
    assert files == ["other-vendor: the session's file, if it ran: %s" % left]
    failed = json.loads(said.out)
    assert failed["error"] and failed["verdict"] is None and failed["exit"] == 15
    assert failed["session_files"] == [str(left)]
    assert verdict.read_bytes() == head(world, 2, "none") + b"## Part whole\n\nOK\n"


# expected from: draft n3 8.1; reads forge/project/project.json and the two programs it names
def test_band_and_adapter_of_this_project():
    assert band.prices(str(ROOT)).module and ov.adapter(ov.ROOT)[2].endswith("codex_arm.py")


# expected from: node N7 draft, row H1: this project is the forge's home and seeds no first number
def test_journal_home_keys():  # reads forge/project/project.json
    import journal
    assert journal.own_key(str(ROOT), "forge_home") is True and journal.own_key(str(ROOT), "first_task") is None


# expected from: N8 draft section 6, T2: the six general halves alone, as a project with no twin and no data file has them
def test_the_general_halves_stand_alone(tmp_path):
    import refs
    import rule_cuts
    import size_ratchet
    import snapshot
    (tmp_path / "forge").mkdir()
    for rel in project.TABLES:
        shutil.copy(ROOT / rel, tmp_path / rel)
    root = str(tmp_path)
    assert ci.jobs(root) and ratchets.table(root, "forge/mechanisms.json")["rows"]
    assert size_ratchet.check_rows(ratchets.table(root, size_ratchet.REL)) and refs.load_cfg(root)["allow"]
    cuts = ratchets.table(root, rule_cuts.REL)
    assert not [key for key, fits in rule_cuts.CHECKS.items() if not fits(cuts.get(key))]
    assert snapshot.carrier_rows(root)[0]


# expected from: N8 draft section 6, T3 (rule 2.1): the real twins hold the project's rows only; reads forge/project/mechanisms.json,
# forge/project/ci-jobs.json and the joined forge/carriers.json
def test_each_half_holds_its_own_rows():
    def twin(name):
        return json.loads((ROOT / "forge" / "project" / name).read_text(encoding="utf-8"))
    ids = [row["id"] for row in twin("mechanisms.json")["rows"]]
    own = project.read(str(ROOT), ("project_files",))["project_files"]
    shipped = ["forge/worklist.yaml", "forge/worklist-rows.yaml", "forge/owner-words.yaml", "forge/remote.json", "forge/project/*.json"]
    paths = [i for i in ids if ":" not in i]
    assert paths and not [i for i in paths if not project.covers(own, i) or project.covers(shipped, i)]
    assert sorted(i for i in ids if i.startswith("ci:")) == sorted("ci:" + row["id"] for row in twin("ci-jobs.json"))
    assert any(row["carrier"].startswith("measure/runs") for row in ratchets.table(str(ROOT), "forge/carriers.json"))
