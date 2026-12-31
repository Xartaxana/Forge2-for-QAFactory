# card: C1-5
"""Tool tests of card C1-5 (hooks, the one secret table). Pure functions run in-process; a real git fixture only where git
itself is the thing judged. Every git subprocess runs with all GIT_* variables removed (GIT_DIR, GIT_INDEX_FILE: an
inherited one would aim a fixture at the real repository). Tokens are built at run time, never written here."""
import ctypes
import datetime
import glob
import importlib.machinery
import importlib.util
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time

import helpers
import pytest

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
HOOKS = os.path.join(ROOT, "forge", "hooks")
sys.path.insert(0, HOOKS)
import foreign_write as fw  # noqa: E402
import hio  # noqa: E402
import pre_compact as pcm  # noqa: E402
import secret_scan as ss  # noqa: E402


def load(name):
    path = os.path.join(HOOKS, "git", name)
    spec = importlib.util.spec_from_loader(name, importlib.machinery.SourceFileLoader(name, path))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


pp, pc = load("pre-push"), load("pre-commit")
Z = "0" * 40
TABLE = "bakery/s.yaml"  # the key secret_patterns of the invented data file (helpers.data_file)
OW = "owner-word: \u00abyes, go\u00bb 2026-11-26"
FIX = [{"id": "env-file", "kind": "path_glob", "pattern": ".env*", "what": "env file"},
       {"id": "fixture-key", "kind": "token_regex", "pattern": "ZQXK[0-9]{12}", "what": "fixture key"}]
CI = ("import os,sys\nd=os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))\n"
      "open(os.environ.get('CI_MARK',d+'/ci-ran'),'w').close()\ne=d+'/ci-exit'\nsys.exit(int(open(e).read()) if os.path.exists(e) else 0)\n")


@pytest.fixture(autouse=True)
def no_harness_env_file(monkeypatch):
    """A row that runs session_start's body() must never append to the harness's real CLAUDE_ENV_FILE (t-2135 adds that write)."""
    monkeypatch.delenv("CLAUDE_ENV_FILE", raising=False)
    monkeypatch.delenv("CLAUDE_CODE_REMOTE", raising=False)  # a row about a mark sets it: the file reads the same on a cloud host


@pytest.fixture(autouse=True)
def cwd_in_tmp_no_git_env(tmp_path, monkeypatch):
    """L-53: a row that journals (hio.io.journal, a hook body) runs at tmp_path with GIT_* cleared, so an empty or bad root can
    never reach the checkout of the process cwd (two stray lines landed in the live s1.jsonl from a linked worktree)."""
    monkeypatch.chdir(tmp_path)
    for k in [k for k in os.environ if k.startswith("GIT_")]:
        monkeypatch.delenv(k)
    monkeypatch.delenv("FORGE_SESSION", raising=False)  # a host inside a session and CI give the same result


def tok():
    return "ZQX" + "K" + "123456789012"


def table(rows, schema="secret-patterns/2"):
    return json.dumps({"schema": schema, "rows": rows})


def put(p, text):
    os.makedirs(os.path.dirname(p), exist_ok=True)
    with open(p, "w", encoding="utf-8", newline="\n") as fh:
        fh.write(text)


def run(args, cwd, stdin=b"", **env):
    e = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
    e.update(env)
    r = subprocess.run(args, cwd=str(cwd), input=stdin, capture_output=True, env=e, timeout=120)
    return r.returncode, (r.stdout + r.stderr).decode("utf-8", "replace")


def git(r, *a):
    return run(["git", "-C", str(r)] + list(a), r)


def hook(name, args, cwd, stdin=b"", **env):
    return run([sys.executable, "-B", os.path.join(HOOKS, name)] + args, cwd, stdin, **env)


def put_data(root, **changes):
    for rel, text in helpers.data_file(**changes).items():
        put(root + "/" + rel, text)


def mkroot(p, remote=None, ci=True):
    """A fixture repository root with the data file, the table, the ci stub, remote.json and journal.py."""
    p = str(p)
    put_data(p)
    put(p + "/" + TABLE, table(FIX))
    if ci:
        put(p + "/forge/tools/ci.py", CI)
    put(p + "/forge/remote.json", json.dumps(remote if remote is not None else {"origin": "o", "measure_cleared": None}))
    os.makedirs(p + "/forge/tools", exist_ok=True)
    for tool in ("journal.py", "words.py"):  # journal.py late-imports words.py for its refusal text (L-464WAS)
        shutil.copy(os.path.join(ROOT, "forge", "tools", tool), p + "/forge/tools/" + tool)
    return p


def mkrepo(p):
    # old_roots (card B19, K5: absent -> refused): one id absent from the fixture, as the forge's own remote.json lists roots it lacks
    p = mkroot(p, {"origin": "o", "measure_cleared": None, "old_roots": ["e" * 40]})
    git(p, "init", "-q", "-b", "main")  # one git call, the config appended (t-1984 N5: the file runs under 10 s)
    with open(p + "/.git/config", "a", encoding="utf-8") as fh:
        fh.write("[user]\n\tname = t\n\temail = t@t\n[core]\n\tautocrlf = false\n")
    return p


def commit(r, msg, files=None, rm=()):
    for rel, text in (files or {}).items():
        put(r + "/" + rel, text)
        git(r, "add", "--", rel)
    for rel in rm:
        git(r, "rm", "-q", "--", rel)
    put(r + ".msg", msg + "\n")
    git(r, "commit", "-q", "--allow-empty", "--no-verify", "-F", r + ".msg")
    return git(r, "rev-parse", "HEAD")[1].strip()


@pytest.fixture(scope="module")
def leaky(tmp_path_factory):
    """c1 clean, c2 adds a token, c3 removes it: the token is gone from c3 and alive in the range. c4 is an evil merge."""
    r = mkrepo(tmp_path_factory.mktemp("leaky"))
    c1 = commit(r, "base", {"s/x.txt": "clean\n", "forge/tools/ci.py": CI})
    c2 = commit(r, "leak", {"s/k.txt": "key " + tok() + "\n"})
    c3 = commit(r, "unleak", rm=["s/k.txt"])
    git(r, "checkout", "-q", "-b", "side", c1)
    commit(r, "side", {"side.txt": "clean\n"})
    git(r, "checkout", "-q", "main")
    git(r, "merge", "-q", "--no-ff", "--no-commit", "side")
    return r, c1, c2, c3, commit(r, "evil merge", {"s/e.txt": "key " + tok() + "\n"})


def push(r, lines, url="o"):
    # CI_MARK: a dirty tree is judged in a temporary worktree (B14), so the stub reports to a fixed path
    out = hook("git/pre-push", ["origin", url], r, "".join("%s %s %s %s\n" % x for x in lines).encode(), CI_MARK=r + "/ci-ran")
    ran = os.path.exists(r + "/ci-ran") and not os.remove(r + "/ci-ran")
    return out[0], out[1], ran


# expected from: card C1-5 (part2:127-133, staged paths and key-shaped tokens, one table); B8 (part4b-2:15, 20-22: the
# range scan, K3); the brief's section 3 Scan edges (staged deletion passes; the value is never printed)
@pytest.mark.parametrize("files,rm,code,seen", [
    ({"y.txt": "key " + tok() + "\n"}, [], 1, "fixture-key"),
    ({"z.txt": "clean\n"}, [], 0, ""),
    ({".env.local": "B=2\n"}, [], 1, "env-file"),
    ({}, ["s/x.txt"], 0, "")])
def test_scan_staged(leaky, files, rm, code, seen):
    r = leaky[0]
    for rel, text in files.items():
        put(r + "/" + rel, text)
        git(r, "add", "--", rel)
    for rel in rm:
        git(r, "rm", "-q", "--", rel)
    out = hook("secret_scan.py", ["--staged"], r)
    git(r, "reset", "-q")
    assert out[0] == code and seen in out[1] and tok() not in out[1]


def test_scan_range(leaky):
    r, c1, c2, c3, c4 = leaky
    got = [hook("secret_scan.py", ["--range", a], r) for a in (c1 + ".." + c3, c1, c3, c3 + ".." + c4)]
    assert [g[0] for g in got] == [1, 0, 1, 1] and c2[:12] in got[0][1] and tok() not in got[0][1] and c4[:12] in got[3][1]


# expected from: dispatch t-10843IMT item 1 (one process per kind of question; finding lines and order as before: newest commit
# first, paths in git's byte order, a blob read once; a missing object and a failing git are "cannot judge"; no entry, no process)
def test_scan_one_process_for_odd_blobs(tmp_path, monkeypatch):
    r = mkrepo(tmp_path / "b")
    odd = {"a.txt": b"", "b.txt": b"x\n" + tok().encode(), "c.txt": b"\xff\xfe\n" + tok().encode() + b"\n",
           "d.txt": b"0" * 40 + b" blob 999\n" + tok().encode() + b"\n", "e \u0444 f.txt": tok().encode() + b" 2\n"}
    for name, data in odd.items():
        with open(os.path.join(r, name), "wb") as fh:
            fh.write(data)
    git(r, "add", "--", *odd)
    head = commit(r, "root")[:12]
    calls, real = [], subprocess.Popen  # run() starts its child through Popen too
    monkeypatch.setattr(subprocess, "Popen", lambda a, *x, **k: calls.append(a[3]) or real(a, *x, **k))
    ents = [(c[:12], p, s) for c, p, s in ss.walk(r, ["HEAD"])[1]]
    found = ss.scan(r, ss.load_table(r), ents)
    assert found == ["secret: %s %s:%d row fixture-key (fixture key)" % (head, p, n)
                     for p, n in (("b.txt", 2), ("c.txt", 2), ("d.txt", 2), ("e \u0444 f.txt", 1))]
    assert calls == ["rev-list", "diff-tree", "cat-file"]
    del calls[:]
    assert ss.scan(r, [], []) == [] and calls == []
    for root, said in ((r, "missing"), (str(tmp_path), "not a git repository")):
        with pytest.raises(ss.Cannot, match=said):
            ss.scan(root, ss.load_table(r), [("x", "f", "1" * 40)])
    # expected from: review t-10849IMT F2, F3 (a commit git passes over in silence and a blob cut short are never clean)
    listed = ss.git
    monkeypatch.setattr(ss, "git", lambda d, *a, **k: listed(d, *a, **k) + (b"1" * 40 + b"\n" if a[0] == "rev-list" else b""))
    with pytest.raises(ss.Cannot, match="diff-tree"):
        ss.walk(r, ["HEAD"])
    cut = [sys.executable, "-c", "import sys; sys.stdin.readline(); sys.stdout.write('1 blob 10\\nabc')"]
    monkeypatch.setattr(subprocess, "Popen", lambda a, *x, **k: real(cut, *x, **k))
    with pytest.raises(ss.Cannot, match="cat-file failed"):
        ss.scan(r, [], [("x", "f", "1" * 40)])
    # expected from: spec 20261225-ci-speed statement 3b (git ended before the id is written: its words, not the broken pipe)
    gone = [sys.executable, "-c", "import sys; sys.exit('fatal: gone early')"]
    monkeypatch.setattr(subprocess, "Popen", lambda a, *x, **k: (p := real(gone, *x, **k), p.wait(), p)[2])
    with pytest.raises(ss.Cannot, match="cat-file failed: fatal: gone early"):
        ss.scan(r, [], [("x", "f", "1" * 40)])


# expected from: B8 part4b-2:15 (pre-push scans the whole pushed range before ci.py; a new branch = every commit on no
# remote ref; the first push = all history; a delete has nothing to scan) and B9 (every refusal journaled, no value)
def test_pre_push_range(leaky, monkeypatch):
    monkeypatch.setenv("FORGE_SESSION", "s1")
    r, c1, c2, c3, _ = leaky
    line = lambda new, old=Z, ref="refs/heads/main": [(ref, new, ref, old)]  # noqa: E731
    got = {n: push(r, ls) for n, ls in (("twin", line(c1)), ("k3", line(c3, c1)), ("new", line(c3, Z, "refs/heads/b")),
                                        ("first", line(c3)), ("delete", [("(delete)", Z, "refs/heads/b", c3)]))}
    assert [got[n][0] == 0 for n in got] == [True, False, False, False, True]
    assert [got[n][2] for n in got] == [True, False, False, False, False]
    assert all(c2[:7] in got[n][1] and "fixture-key" in got[n][1] and "\ndoor: " + pp.DOORS["scan"] in got[n][1] and tok() not in got[n][1] for n in ("k3", "new", "first"))
    log = open(r + "/logs/journal/s1.jsonl", encoding="utf-8").read()
    assert '"event": "refuse"' in log and "pre-push:" in log and tok() not in log and not os.path.exists(r + "/logs/journal/git-hooks.jsonl")  # L-650BVV: no shared file


# expected from: dispatch t-11383ZSB edges 1, 2 (`git push` sends the real object, never a `git replace` stand-in)
@pytest.mark.parametrize("what", ["blob", "commit"])
def test_pre_push_reads_past_git_replace(tmp_path, what):
    r = mkrepo(tmp_path / "g")
    base = commit(r, "base", {"a.txt": "clean\n"})
    head = commit(r, "leak", {"k.txt": "key " + tok() + "\n"})
    ids = (head, base) if what == "commit" else (head + ":k.txt", base + ":a.txt")
    assert git(r, "replace", *ids)[0] == 0
    code, out = hook("git/pre-push", ["origin", "o"], r, ("refs/heads/main %s refs/heads/main %s\n" % (head, Z)).encode())
    assert code and "row fixture-key" in out and tok() not in out, out


# expected from: t-1983 F1, F6, M2 and the brief's section 8 A1 (pre-commit judges the index GIT_INDEX_FILE names, as git sets
# it for `commit -a` and `commit <path>`; the hook is called directly, never through core.hooksPath); the root commit holds
# the token, so `--range HEAD` finds it only with --root
def test_pre_commit_judges_git_index_file(tmp_path, monkeypatch):
    monkeypatch.setenv("FORGE_SESSION", "s1")
    r = mkrepo(tmp_path / "g")
    commit(r, "root", {"k.txt": "key " + tok() + "\n"})
    assert hook("secret_scan.py", ["--range", "HEAD"], r)[0] == 1
    idx = str(tmp_path / "idx")
    put(r + "/n.txt", "key " + tok() + "\n")
    for a in (["read-tree", "HEAD"], ["add", "--", "n.txt"]):
        run(["git", "-C", r] + a, r, GIT_INDEX_FILE=idx)
    code, out = hook("git/pre-commit", [], r, GIT_INDEX_FILE=idx)
    assert code == 1 and "fixture-key" in out and "\ndoor: " + pc.DOORS["found"] in out and tok() not in out and hook("git/pre-commit", [], r)[0] == 0
    assert "pre-commit:" in open(r + "/logs/journal/s1.jsonl", encoding="utf-8").read()


# expected from: the brief's section 3 Crash edge (git absent -> pre-push and pre-commit refuse; irreversible acts fail closed);
# t-1983 F7: inside a repository, so only git's absence can refuse
@pytest.mark.parametrize("name,stdin", [("git/pre-push", ("refs/heads/m %s refs/heads/m %s\n" % ("a" * 40, Z)).encode()),
                                        ("git/pre-commit", b"")])
def test_crash_git_absent(leaky, tmp_path, name, stdin):  # t-1984 N5: the module repo; git is absent anyway
    code, out = hook(name, ["origin", "o"], leaky[0], stdin, PATH=str(tmp_path))
    assert code == 1 and "refused" in out and "git failed" in out and "\ndoor: git must run to judge the " in out


# expected from: card B19 "door form" (a git-hook refusal ends with `door: <door>`, AR-9); AR-27: no door named is said, never silent
@pytest.mark.parametrize("door,want", [("d1", "d1"), ("", "? (none named)"), (None, "? (none named)")])
def test_refuse_git_door_line(capsys, door, want):
    assert hio.io.refuse_git(None, "h", "t", door) == 1 and capsys.readouterr().err.splitlines() == ["h: refused: t", "door: " + want]


# expected from: card C1-5 (the one table, AR-15) and the brief's section 3 Table edge (every malformed shape -> exit 2
# naming file, row id and the door); the draft of node N4, section 3.2 (the path and the key in the text, kind `table`); AR-28
def _row(**kw):
    return dict(FIX[1], **kw)


@pytest.mark.parametrize("text,rid", [
    (None, ""), ("{not json", ""), ("schema: secret-patterns/2\nrows:\n- id: a\n", ""), ("[]", ""),
    (table([]), ""), (table(FIX, "other/1"), ""), (table(FIX, "secret-patterns/1"), ""), (table(FIX + [_row(id="r", ref="(")]), "r"),
    (table(FIX + [{"id": "g", "kind": "path_glob", "pattern": "a", "what": "w", "ref": "x"}]), "g"),
    (table(FIX + [_row(id="e", ref="")]), "e"), (table(FIX + [_row(id="s", pattern="(?P<secret>a)", ref="x")]), "s"),(table(FIX + [_row(kind="word", id="k")]), "k"),
    (table(FIX + [dict(_row(id="x"), extra="1")]), "x"), (table(FIX + [{"id": "m", "kind": "path_glob"}]), "m"),
    (table(FIX + [_row(id="b", pattern="(")]), "b"), (table(FIX + [_row()]), "fixture-key"),
    # expected from: secret_rows_test.go TestLoad, whose Go reader refuses each of these (t-10490LOQ F2, F9, F12): one answer
    (table(FIX + [_row(id="n", ref=None)]), "n"), (table(FIX + [_row(id="w", what="")]), "w"), (table(FIX + [_row(id="z", pattern="z*")]), "z"),
    # expected from: KINDS; the Go reader accepts block_regex (C4-11), the hook refuses it until the OB-2 switch (C4-10)
    (table(FIX + [_row(id="bk", kind="block_regex")]), "bk"),
    (table(FIX)[:-1] + ', "extra": 1}', ""), (table(FIX)[:-1] + ', "decode": {"percent_rounds": 4}}', ""),
    (table(FIX + [_row(id="d")]).replace('"id": "d"', '"id": "d", "id": "o"'), "")])
def test_table_refused(tmp_path, text, rid):
    put_data(str(tmp_path))
    if text is not None:
        put(str(tmp_path) + "/" + TABLE, text)
    with pytest.raises(ss.Cannot) as e:
        ss.load_table(str(tmp_path))
    assert TABLE in str(e.value) and "correct the key secret_patterns" in str(e.value) and rid in str(e.value) and e.value.kind == "table"


# expected from: secret_rows_test.go TestLoad "decode disabled", a table the Go reader loads (t-10490LOQ F12): one answer
def test_table_decode_as_go(tmp_path):
    put_data(str(tmp_path))
    put(str(tmp_path) + "/" + TABLE, table(FIX)[:-1] + ', "decode": {"percent_rounds": 0, "unescape_rounds": 0}}')
    assert [r["id"] for r in ss.load_table(str(tmp_path))] == ["env-file", "fixture-key"]


# expected from: the brief's section 3 Pre-push steps and Owner-word edges (fixed order, first refusal stops, ci.py exit
# 0 passes, anything else refuses); B8 part4b-2:15, 21 (remote.json, other remote, measure_cleared, W-id refused: F237)
def steps(tmp_path, monkeypatch, remote, url="o", ents=(), msg="m", ref="refs/heads/main", ci=0, blob="clean", walk=None, reg=None, data=None):
    root = mkroot(tmp_path, remote if remote != "absent" else None, ci is not None)
    put_data(root, **data or {})
    if reg is not None:
        put(root + "/forge/owner-words.yaml", json.dumps({"schema": "words/2", "records": reg}))
    if remote == "absent":
        os.remove(root + "/forge/remote.json")
    if ci:
        put(root + "/ci-exit", str(ci))
    monkeypatch.setattr(pp, "dirty_here", lambda r: 0)  # B14: the fixture root is no repository; its own rows are below
    monkeypatch.setitem(pp.STEP, "irreversible", (lambda *a: None, 120))  # B19 reads real git: its rows are test_irreversible.py
    msgs = [msg] if isinstance(msg, str) else msg  # one message per commit, the tip (the pushed sha) first
    ids = [c * 40 for c in "ad"][:len(msgs)]
    monkeypatch.setattr(ss, "git", lambda r, *a: msgs[ids.index(a[-1])].encode() if a[0] == "log" else (b"a" * 40 + b"\n")
                        if a[0] == "rev-parse" else b"")
    monkeypatch.setattr(ss, "blobs", lambda r, shas: (blob.encode() for _ in shas))
    monkeypatch.setattr(ss, "walk", lambda r, revs: (ids if walk is None else walk, [("c" * 40, p, "s" + p) for p in ents]))
    act = [[ref, "a" * 40, ref, "b" * 40]]
    res = next(filter(None, (f(root, "origin", url, act) for f, _ in pp.STEP.values())), None)  # the hook's order, first refusal
    return res, os.path.exists(root + "/ci-ran")


def ok(c):
    return {"origin": "o", "measure_cleared": c}


@pytest.mark.parametrize("kw,door,ci_ran", [
    (dict(remote="absent"), "remote", False), (dict(remote="x"), "remote", False), (dict(remote={"origin": "o"}), "remote", False),
    (dict(remote={"measure_cleared": None}), "remote", False), (dict(remote=ok(None), url="o/", msg=OW), None, True),
    (dict(remote=ok(None), url="other"), "other", False), (dict(remote=ok(None), url="other", msg=OW), None, True),
    (dict(remote=ok(None), url="other", msg=[OW, "m"]), None, True), (dict(remote=ok(None), url="other", msg=["m", OW]), "other", False),
    (dict(remote=ok(None), url="https://u:PW123@h/a.git"), "other", False),
    (dict(remote=ok(None), url="https://h/m.git?access_token=PW123"), "other", False),  # t-1984 N4: a query token
    (dict(remote=ok(None), url="other", walk=[]), "other", False),  # t-1984 N3, A2: an empty range still judges the tip
    (dict(remote={"origin": "https://h/a", "measure_cleared": None}, url="https://u:PW123@h/a.git"), None, True),
    (dict(remote=ok(None), ents=["runs/r.txt"]), "clearance", False),
    (dict(remote=ok(OW), ents=["runs/r.txt"]), None, True), (dict(remote=ok("W-1"), ents=["runs/r.txt"]), "registry", False),
    (dict(remote=ok("yes"), ents=["runs/r.txt"]), "clearance", False), (dict(remote=ok(5), ents=["runs/r.txt"]), "clearance", False),
    (dict(remote=ok(None), ents=["x/runs/r.txt"]), None, True),
    (dict(remote=ok(None), ref="refs/tags/v1"), "release", False), (dict(remote=ok(None), ref="refs/tags/v1", msg=OW), None, True),
    (dict(remote=ok(None), ref="refs/tags/x1"), None, True),
    (dict(remote=ok(None), ci=1), "ci", True), (dict(remote=ok(None), ci=2), "ci", True), (dict(remote=ok(None), ci=7), "ci", True),
    (dict(remote=ok(None), ci=None), "ci", False),
    (dict(remote="absent", blob=tok(), ents=["f"]), "remote", False),
    (dict(remote=ok(None), blob=tok(), ents=["f"], ci=1), "scan", False),
    (dict(remote=ok(None), blob=tok(), ents=["runs/a"], ref="refs/tags/v1", ci=1), "scan", False),
    (dict(remote=ok(None), ents=["runs/a"], ref="refs/tags/v1", ci=1), "clearance", False),
    *[(dict(remote=ok(None), ref="refs/" + r, msg=m), None if m == OW else "release", m == OW) for r in ("heads/release", "tags/1.0", "tags/release-1.0", "heads/release/1.0", "heads/release-1.0") for m in ("m", OW)], (dict(remote=ok(None), ref="refs/heads/released"), None, True),  # phase 2 spec N1
    (dict(remote=ok(None), ref="refs/tags/v1", ci=1), "release", False)])
def test_pre_push_steps(tmp_path, monkeypatch, kw, door, ci_ran):
    res, ran = steps(tmp_path, monkeypatch, **kw)
    assert (res[1] if res else None) == door and ran == ci_ran and "PW123" not in str(res)
    assert door != "clearance" or ("F88" in res[0]) == (kw["remote"]["measure_cleared"] is None)


REG = [{"id": "W-401KQZ", "kind": "word"}, {"id": "W-5", "kind": "word"}, {"id": "W-6", "kind": "word", "supersedes": "W-5"},
       {"id": "D-7", "kind": "decision"}]


@pytest.mark.parametrize("cid,reg,want", [
    ("W-401KQZ", REG, None), ("W-9", REG, "not in forge/owner-words.yaml"),
    ("W-401KQZ", None, "the registry cannot be read: forge/owner-words.yaml: No such file or directory"),
    ("W-5", REG, "superseded by W-6"), ("D-7", REG, "kind decision, wants word"), ("W-401KQ", REG, "malformed")])
def test_pre_push_measure_id(tmp_path, monkeypatch, cid, reg, want):
    """expected from: F237 (a) and part4b-2 carriers row: a live kind-word id clears; absent, unreadable, superseded (newer id
    named) are refused; a decision is never the owner's word; a two-letter tag is malformed. B19 door form: no inline door, the
    text is the cause and the door is the one DOORS line, which names both clearing forms."""
    res, _ = steps(tmp_path, monkeypatch, remote=ok(cid), ents=["runs/r.txt"], reg=reg)
    if want is None:
        assert res is None
        return
    gone = want.startswith("the registry cannot")
    assert res[1] == ("registry" if gone else "clearance") and "door:" not in res[0]
    assert res[0] == ("runs/ in the pushed range and measure_cleared is malformed" if want == "malformed"
                      else "runs/ in the pushed range: cannot resolve %s: %s" % (cid, want))
    assert ("words.py check" if gone else "W-<n> of kind word") in pp.door_of(res[1])


def spoil(root, key, fault):
    """Writes one fault of the data file: a state of the whole file, or what is wrong with `key` or beside it."""
    path = root + "/forge/project/project.json"
    good = json.loads(helpers.data_file()["forge/project/project.json"])
    values = {"null": None, "number": 5, "list": [], "leaves": "../s.yaml", "backslash": "bakery\\s.yaml"}
    if fault == "no file":
        return os.path.exists(path) and os.remove(path)
    if fault in values:
        good[key] = values[fault]
    elif fault == "absent":
        del good[key]
    elif fault in ("unknown key", "old schema"):
        good.update({"oven": 1} if fault == "unknown key" else {"schema": "project/2"})
    text = json.dumps(good)
    if fault == "twice":
        text = text[:-1] + ', "%s": "x"}' % key
    put(path, {"empty": "", "large": text.ljust(262145)}.get(fault, text))


# expected from: the draft of node N4, sections 6 (every cell of the scan and clearance steps) and 7.3 row A1
@pytest.mark.parametrize("fault", ["no file", "empty", "large", "absent", "null", "number", "list", "twice", "leaves", "backslash",
                                   "unknown key", "old schema"])
def test_data_file_faults_in_git_hooks(tmp_path, monkeypatch, capsys, fault):
    root, act = mkroot(tmp_path), [["refs/heads/m", "a" * 40, "refs/heads/m", Z]]
    monkeypatch.setattr(pp, "ents_of", lambda *a: [])
    whole, beside = fault in ("no file", "empty", "large"), fault in ("unknown key", "old schema")
    for key in ("secret_patterns", "measure_root"):
        spoil(root, key, fault)
        refused = whole or not beside and key == "secret_patterns"
        held = whole or not beside and key == "measure_root" and fault != "null"
        notes = []
        capsys.readouterr()
        if refused:
            with pytest.raises(ss.Cannot):
                ss.load_table(root, notes.append)
            assert ss.main(["--root", root, "--staged"]) == 2 and not notes
            seen = capsys.readouterr().err[:300]
            assert "secret_patterns" in seen and "forge/project/project.json" in seen  # the key the scanner reads
        else:
            ss.load_table(root, notes.append)
            assert len(notes) == (0 if key == "measure_root" and fault == "null" else 1)
        got = pp.step_scan(root, "origin", "o", act)
        assert (got[1] if got else None) == ("key" if refused else None)
        capsys.readouterr()
        got = pp.step_clearance(root, "origin", "o", act)
        assert (got[1] if got else None) == ("key" if held else None) and capsys.readouterr().out == ""
        assert not held or "measure_root" in got[0][:300] and "forge/project/project.json" in got[0][:300]


# expected from: the draft of node N4, section 4 (nothing pushed reads no key; null: none) and 7.3 row A2
@pytest.mark.parametrize("folder,path,door", [
    (None, "runs/a", None), ("за меры/x", "за меры/x/a", "clearance"), ("за меры/x", "за меры/xy", None)])
def test_clearance_folder_by_key(tmp_path, monkeypatch, folder, path, door):
    res, _ = steps(tmp_path, monkeypatch, remote=ok(None), ents=[path], data={"measure_root": folder})
    assert (res[1] if res else None) == door
    put(str(tmp_path) + "/forge/project/project.json", "{")
    assert pp.step_clearance(str(tmp_path), "origin", "o", []) is None and pp.step_scan(str(tmp_path), "origin", "o", []) is None


# expected from: the draft of node N4, section 7.3 row A4: through the process, the door follows the kind of the fault
@pytest.mark.parametrize("fault,door", [("unknown key", None), ("no table", "table"), ("no file", "key")])
def test_pre_commit_data_file_door(tmp_path, fault, door):
    r = mkrepo(tmp_path / "g")
    os.remove(r + "/" + TABLE) if fault == "no table" else spoil(r, "secret_patterns", fault)
    put(r + "/n.txt", "clean\n")
    git(r, "add", "n.txt")
    code, out = hook("git/pre-commit", [], r)
    if door:
        assert code == 1 and out.strip().splitlines()[-1] == "door: " + pc.DOORS[door]
    else:
        assert code == 0 and sum(x.startswith("WARN: project data:") for x in out.splitlines()) == 1


def test_pre_push_lines(monkeypatch, tmp_path):
    calls = []
    monkeypatch.setattr(ss, "toplevel", lambda *a: str(tmp_path))
    monkeypatch.setattr(pp.HIO, "run_steps", lambda plan, text, argv, **kw: calls.append((plan, text)) or (0, []))
    good = "refs/heads/m %s refs/heads/m %s" % ("a" * 40, Z)
    assert pp.body([], "") == 0 and pp.body(None, "no input") == 1 and not calls
    names = lambda: [s[0] for s in calls[-1][0]]  # noqa: E731
    assert pp.body([good], "") == 0 and names() == ["remote", "irreversible", "scan", "clearance", "release", "ci"] and calls[-1][1] == good + "\n"
    assert pp.body(["a b c", None, "r " + "g" * 40 + " r " + Z, good], "") == 1 and "ci" not in names() and good in calls[-1][1]


# expected from: the Lead's door form for a refusal the hook did not judge (t-9123 follow-up; card B19 door form, AR-9)
HOOK_DOOR = "door: the hook itself failed, not your change -- stop and tell the owner"


def test_guard_policies(tmp_path, monkeypatch, capsys):  # B17 (a): warn = line + exit 0 + hook_failed with a session id; refuse = the code
    root, boom = mkroot(tmp_path), lambda v, n: 1 / 0
    monkeypatch.setattr(sys, "argv", ["x/demo.py"])
    monkeypatch.setattr(hio.io, "read_input", lambda form: ({"session_id": "s1"}, ""))
    assert hio.io.guard(boom, "warn", "json", root) == 0 and hio.io.guard(boom, "warn", "json") == 0  # no root: no line
    assert [e["event"] for e in events(root)] == ["hook_failed"] and events(root)[0]["note"].startswith("demo: own error: Zero")
    assert "door:" not in capsys.readouterr().err  # warn refuses nothing, so it names no door
    # t-2127 F1: only `warn` passes on an own error; a mistyped policy fails closed like `refuse`; each refusal ends with its door
    assert [hio.io.guard(boom, p, "none", code=2) for p in ("refuse", "Refuse", "")] == [2, 2, 2]
    assert capsys.readouterr().err.splitlines()[1::2] == [HOOK_DOOR] * 3  # t-2127 N2: the guard's root is the body's --root; N3: a bad one gives the default with no argparse text
    assert [hio.io.arg_root("d", a) for a in (["--root", "D"], ["--root=D"], [], ["--root"])] == ["D", "D", "d", "d"] and capsys.readouterr() == ("", "")


@pytest.mark.parametrize("text,want", [
    (OW, True), ("x\n" + OW + "\ny", True), ('owner-word: "yes" 2026-11-26', False), ("owner-word: \u00ab \u00bb 2026-11-26", False),
    ("owner-word: \u00abyes\u00bb 2026-13-40", False), ("owner-word: \u00abyes\u00bb 26.11.2026", False),
    ("owner-word: \u00abyes\u00bb", False), ("owner-word: \u00aba \u00abb\u00bb c\u00bb 2026-11-26", True), ("> " + OW, False),
    ((b"junk \xff\n" + OW.encode()).decode("utf-8", "replace"), True), ("x\n" * 500000 + OW, True), (OW + "\r\n", True)])
def test_owner_word(text, want):
    assert pp.owner_word(text) is want


# expected from: the brief's section 3 Payload edge (F230 (c): json form returns None + a note; AT max_bytes read, one
# byte beyond refused; the deadline) and part 1 section 6 (outside input)
def feed(data, form="json", **kw):
    r, w = os.pipe()
    os.write(w, data)
    os.close(w)
    try:
        return hio.io.read_input(form, fd=r, **kw)
    finally:
        os.close(r)


@pytest.mark.parametrize("data,note", [(b"", "empty"), (b"x", "JSON"), (b"[]", "object"), (b"\xff\xfe{", "UTF-8"),
                                       (b'{"a": "' + b"x" * 1015 + b'"}', ""), (b'{"a": "' + b"x" * 1016 + b'"}', "over")])
def test_read_input_json(data, note):
    val, why = feed(data, max_bytes=1024)
    assert (val is None) == bool(note) and note in why


def test_read_input_lines_and_deadline():
    assert feed(b"") == (None, "empty input") and feed(b"", "lines") == ([], "") and feed(b"a b\n\xff\nz", "lines") == (["a b", None, "z"], "")
    r, w = os.pipe()
    try:
        assert hio.io.read_input("json", deadline_s=0.2, fd=r)[0] is None
    finally:
        os.close(w)
        os.close(r)


# expected from: the brief's section 3 foreign_write, Paths and Bash edges (whole components, normalisation, only literal
# paths in a write position count, a variable errs green); card C1-5 (Write/Edit/Bash) with F234 (NotebookEdit, PowerShell)
RT = ["c:/prot/root"]
P = "C:/Prot/Root"


def pay(tool, cwd="C:/work", **ti):
    return {"session_id": "s", "tool_name": tool, "tool_input": ti, "cwd": cwd}


FILES = [("Write", {"file_path": P + "/a"}, 1), ("Edit", {"file_path": P + "/a"}, 1), ("MultiEdit", {"file_path": P + "/a"}, 1),
         ("NotebookEdit", {"notebook_path": P + "/n.ipynb"}, 1), ("Write", {"file_path": P}, 1),
         ("Write", {"file_path": "C:/Prot/Root2/a"}, 0), ("Write", {"file_path": "C:/Prot/Roo/a"}, 0),
         ("Write", {"file_path": "C:/Other/a"}, 0), ("Write", {"file_path": "C:\\Prot\\Root\\a"}, 1),
         ("Write", {"file_path": "c:/PROT/root/a"}, 1), ("Write", {"file_path": "/c/Prot/Root/a"}, 1),
         ("Write", {"file_path": "C:/work/../Prot/Root/a"}, 1), ("Write", {"file_path": P + "/sp ace/\u0434/a"}, 1),
         ("Read", {"file_path": P + "/a"}, 0), ("Write", {"file_path": "x" * 100000}, 0),
         ("Write", {"file_path": P + "/" + "d/" * 40000 + "a"}, 1), ("Write", {"file_path": "//?/C:/Prot/Root/a"}, 1),
         ("Write", {"file_path": "\\\\.\\C:\\Prot\\Root\\a"}, 1), ("Write", {"file_path": "C:/Prot/Root./a"}, 1),
         ("Write", {"file_path": "C:/Prot/Root /a"}, 1), ("Write", {"file_path": "C:/Prot/Root/../a"}, 0)]
SHELL = [("echo x > \"%s/a\"" % P, 1), ("# don't\nrm -rf %s/d" % P, 1), ("rm C:/work/a # %s/d" % P, 1),
         # U2 above is refused for nothing, as at d1848f6e (the named cost); then finding 1 of rereview3
         ("[[ a =~ (a| #b) ]]; rm -rf %s/d" % P, 1),
         ("X=\"$(echo \"a # b\")\"; rm -rf %s/d" % P, 1), ("echo x >> /c/Prot/Root/a", 1), ("echo x 2>&1 | tee %s/a" % P, 1),
         ("cp C:/work/b %s/a" % P, 1), ("cp %s/a C:/work/b" % P, 0), ("cp -t %s C:/work/b" % P, 1),
         ("mv %s/a C:/work/b" % P, 1), ("rm -rf %s/d" % P, 1), ("sed -i 's/a/b/' %s/f" % P, 1), ("sed 's/a/b/' %s/f" % P, 0),
         ("git -C %s commit -m x" % P, 1), ("git -C %s log -1" % P, 0), ("( cd %s && git commit -m x )" % P, 1),
         ("cd %s; touch a" % P, 1), ("(cd %s && ls); touch a" % P, 0), ("echo x > $HOME/a", 0), ("cat %s/a" % P, 0),
         ("ls > /dev/null; echo hi 2>&1", 0), ("git clone https://x/y.git %s/y" % P, 1), ("dd if=a of=%s/f" % P, 1),
         ("cat > C:/work/a <<EOF\necho x > %s/zz\nEOF" % P, 0), ("echo a\ntouch %s/a" % P, 1), ("x=1 git -C C:\\Prot\\Root add .", 1),
         ("chmod 755 %s/a" % P, 1), ("chmod 755 C:/work/a", 0), ("cp a.txt \\\n  %s/x.txt" % P, 1), ("rm -rf \\\r\n  %s/d" % P, 1),
         ("rm %s/d \\\n" % P, 1), ("git -C C:/ -C Prot/Root commit -m x", 1), ("git -C %s -C C:/work commit -m x" % P, 0),
         ("git --git-dir=%s/.git --work-tree=%s commit" % (P, P), 1), ("git --git-dir %s/.git commit" % P, 1),
         ("GIT_DIR=%s/.git git commit" % P, 1), ("GIT_WORK_TREE=%s git add ." % P, 1),
         ("echo done \\\\\nrm -rf %s/d" % P, 1), ("GIT_DIR=.git GIT_WORK_TREE=. git -C %s commit -m x" % P, 1),  # t-1984 N1, N2
         ("GIT_DIR=C:/work/.git git -C %s checkout -- ." % P, 1), ("git -C %s --work-tree=C:/work commit -m x" % P, 1),
         ("echo \"x \\\\\" it\\'s; rm -rf %s/d" % P, 1), ("GIT_WORK_TREE=%s/new git clone https://x/y.git C:/work/y" % P, 1),  # t-1985
         ("git init %s/new" % P, 1), ("git worktree add %s/wt" % P, 1), ("git clone --separate-git-dir=%s/g u C:/work/y" % P, 1),
         ("cp --target-directory %s C:/work/b" % P, 1),  # t-1986 D1 (residual R4)
         ("R=%s; rm $R/x" % P, 1), ("R=%s; echo x > $R/y" % P, 1)]  # variable spec section 6 row 7
POWER = [("Set-Content -Path \"%s/a\" -Value x" % P, 1), ("set-content C:\\Prot\\Root\\a x", 1), ("Remove-Item %s/a -Force" % P, 1),
         ("Copy-Item %s/a C:/work/b" % P, 0), ("Copy-Item C:/work/a -Destination %s/b" % P, 1), ("\"x\" | Out-File %s/a" % P, 1),
         ("echo x > %s/a" % P, 1), ("Get-Content %s/a" % P, 0), ("Move-Item %s/a C:/work/b" % P, 1),
         ("Set-Content `\n  -Path %s/a -Value 1" % P, 1), ("Get-ChildItem \"C:\\work\\\"; Remove-Item %s/x" % P, 1),  # t-1985 N7
         ("Write-Output \"a`\"b\"; Remove-Item %s/x" % P, 1)]  # t-1986 M3


@pytest.mark.parametrize("tool,ti,bad", FILES)
def test_foreign_write_files(tool, ti, bad):
    assert (fw.judge(pay(tool, **ti), RT)[0] == "refuse") == bool(bad)


@pytest.mark.parametrize("tool,cmds", [("Bash", SHELL), ("PowerShell", POWER)])
def test_foreign_write_shell(tool, cmds):
    assert [fw.judge(pay(tool, command=c), RT)[0] == "refuse" for c, _ in cmds] == [bool(b) for _, b in cmds]
    assert fw.judge(pay("Bash", cwd=P, command="git commit -m x"), RT)[0] == "refuse"
    assert fw.judge(pay("Bash", cwd=P, command="git status"), RT)[0] == "pass"


def test_foreign_write_pane_road(tmp_path):  # B11 K14: an agent's shell never takes the pane's road; the --word twin passes
    cmd = "python -B forge/tools/worklist.py owner-set L-1 --priority P1 "
    for tail, code in (("--by pane", 2), ("--by=pane", 2), ("--word W-1", 0)):
        assert fw.body({"tool_name": "Bash", "tool_input": {"command": cmd + tail}}, "", str(tmp_path)) == code, tail


def test_foreign_write_bad_argv():
    code, out = hook("foreign_write.py", ["--root"], ROOT, b"{}")  # t-1983 F10: exit 2 would block every tool call
    assert code == 0 and "not checked" in out


@pytest.mark.parametrize("payload", [None, {}, {"tool_name": "Write"}, pay("Write", file_path=""), pay("Bash", command="  "),
                                     {"tool_name": "Write", "tool_input": []}])
def test_foreign_write_cannot_judge(payload):
    assert fw.judge(payload, RT)[0] == "skip"


# expected from: the draft of node N4, sections 5.1 and 6 (the foreign_write.py row) and 7.3 row B1
@pytest.mark.parametrize("fault,roots,code,said", [
    ("no file", None, 0, "not checked"), ("absent", None, 0, "not checked"), ("null", None, 0, "not checked"),
    ("number", None, 0, "not checked"), (None, ["rel/x"], 0, "not checked"), ("twice", None, 0, "not checked"), (None, [], 0, ""),
    (None, ["C:\\Prot\\Root"], 2, "refused"), (None, ["C:/Prot/Root/"], 2, "refused"), ("unknown key", [P], 2, "project data:")])
def test_roots_file(tmp_path, capsys, monkeypatch, fault, roots, code, said):
    root = mkrepo(tmp_path / "g")  # a main checkout
    if roots is not None:  # the unknown key stands beside a sound list
        put_data(root, protected_roots=roots, **({"oven": 1} if fault else {}))
    elif fault:
        spoil(root, "protected_roots", fault)
    assert fw.body(pay("Write", file_path=P + "/a"), "", root) == code
    err = capsys.readouterr().err
    assert said in err and (said or not err) and err.count("foreign_write not checked:") == (said == "not checked")
    assert err.count("foreign_write: project data:") == (fault == "unknown key")
    # section 6, repair is never locked: the data file may be written, and the main-checkout rule does not wait for it
    assert fw.body(pay("Write", cwd=root, file_path="forge/project/project.json"), "", root) == 0
    assert fw.body(pay("Bash", cwd=root, command="git commit -m x"), "", root) == 2
    monkeypatch.setattr(fw.HIO, "project_keys", lambda *a: 1 / 0)  # project.py itself fails: said, never raised to codex_hook.py
    assert fw.body(pay("Write", file_path=P + "/a"), "", root) == 0 and "not checked: forge/tools/project.py" in capsys.readouterr().err


# expected from: B9 part4b-2:27 (a refusal journals one `refuse` line under the hook input's session; a failed write never
# changes a verdict) and the brief's section 3 Journal edge (no valid session: no line, one stderr line; the note <= 300)
@pytest.mark.parametrize("sid,jrnl", [("s1", True), (None, True), ("bad id!", True), ("s1", False)])
def test_journal_refuse(tmp_path, capsys, sid, jrnl):
    root = mkroot(tmp_path, ci=False)
    put_data(root, protected_roots=[root + "/prot"])
    if not jrnl:
        os.remove(root + "/forge/tools/journal.py")
    p = pay("Write", file_path=root + "/prot/a")
    p.pop("session_id")
    p.update({"session_id": sid} if sid else {})
    assert fw.body(p, "", root) == 2
    err, path = capsys.readouterr().err, root + "/logs/journal/s1.jsonl"
    assert os.path.exists(path) == (sid == "s1" and jrnl) and ("journal not written" in err) == (not (sid == "s1" and jrnl))
    assert not os.path.exists(root + "/logs/journal/bad id!.jsonl")
    if os.path.exists(path):
        assert '"event": "refuse"' in open(path, encoding="utf-8").read()


# expected from: spec 20261230-notes-into-rules section 3 (row F32): only a passed commit on `main` of the main checkout is told
def test_commit_on_main_names_the_next_check(tmp_path):
    r = mkrepo(tmp_path / "g")
    git(r, "add", "-A")
    commit(r, "root")

    def said(d):
        code, out = hook("git/pre-commit", [], d)
        return code, out.splitlines()

    assert said(r) == (0, ["gates: ok (1 checks)", pc.NOTE])
    put(r + "/n.txt", "key " + tok() + "\n")
    git(r, "add", "n.txt")
    code, out = said(r)
    assert code == 1 and pc.NOTE not in out
    git(r, "rm", "-q", "--cached", "n.txt")
    git(r, "switch", "-q", "-c", "side")
    assert said(r) == (0, ["gates: ok (1 checks)"])
    git(r, "worktree", "add", "-q", r + "-wt", "main")
    assert said(r + "-wt") == (0, ["gates: ok (1 checks)"])
    assert pc.after_commit() == []  # the cwd holds no .git: silence, not a fault


# expected from: t-2140 edges and review F1/F2/F5 (a line for a linked worktree lands in main's journal and nowhere else; a
# --separate-git-dir main checkout keeps its line, now test_main_checkout_path[3]; git absent: journal.py's `worktree not judged:` is told, AR-27)
@pytest.mark.parametrize("where,nogit,line_in,told", [("wt", False, "main", False), ("wt", True, "wt", True),
                                                      ("main", False, "main", False)])
def test_journal_from_linked_worktree(tmp_path, monkeypatch, capsys, where, nogit, line_in, told):
    main = mkrepo(tmp_path / "m")
    commit(main, "c", dict({"x": "x"}, **tools_of(main)))
    git(main, "worktree", "add", "-q", main + "-wt", "-b", "b")
    places = {"main": main, "wt": main + "-wt"}
    monkeypatch.setenv("PATH", "") if nogit else None
    hio.io.journal(places[where], "refuse", "t", "s1", "n")
    assert [k for k, p in places.items() if os.path.exists(p + "/logs/journal/s1.jsonl")] == [line_in]
    assert ("journal: worktree not judged:" in capsys.readouterr().err) == told


# expected from: spec t-2140 main-checkout-path section 2 step 1 and row 13: `git -C ""` would judge the process cwd (F-e);
# a NUL str and a bytes PathLike are not a root (t-2141 N1: they raised ValueError and TypeError)
@pytest.mark.parametrize("bad", [None, 5, "", "a\x00b", type("BytesPath", (), {"__fspath__": lambda s: b"."})()])
def test_journal_root_not_a_path(bad):  # review F6: a root of no path type is a why, never a raise
    assert hio.io.journal(bad, "refuse", "t", "s1", "n") == "no root" and hio.io.main_checkout(bad) == (None, "no root")


def tools_of(root):  # the journal tools a fixture commits: journal.py and the words.py it late-imports
    return {"forge/tools/" + n: open(root + "/forge/tools/" + n, encoding="utf-8").read() for n in ("journal.py", "words.py")}


def mkmain(m, gd=None, wt=None):
    """A forge checkout m with one commit holding journal.py; gd: its --separate-git-dir; wt: a linked worktree added there."""
    run(["git", "-C", mkroot(m, ci=False), "init", "-q", "-b", "main"] + (["--separate-git-dir", str(gd)] if gd else []), m)
    with open(str(gd or m + "/.git") + "/config", "a", encoding="utf-8") as fh:
        fh.write("[user]\n\tname = t\n\temail = t@t\n[core]\n\tautocrlf = false\n")
    commit(m, "c", tools_of(m))
    git(m, "worktree", "add", "-q", str(wt), "-b", "b") if wt else None
    return m


def hooked(m):  # core.hooksPath forge/hooks/git and one untracked hook there
    put(m + "/forge/hooks/git/pre-push", "#!/bin/sh\n")
    return git(m, "config", "core.hooksPath", "forge/hooks/git") and m


def world(row, t, mp):
    """Spec section 3 row -> (places, cases); a case: (root, main or None, why regex, line places, journal why part, hooks prefix)."""
    NF, LD = "main checkout not found: .*sg\\.git", "is a linked worktree"  # step 5's linked why; journal.py's linked door
    if row == 6:  # AR-14: the separate git dir lies inside another forge checkout
        p = {"host": mkrepo(t + "/host"), "m": mkmain(t + "/m", t + "/host/sg.git", t + "/wt"), "wt": t + "/wt"}
        return p, [("wt", None, NF + " is not under a checkout$", [], LD, "? (main checkout not found: ")]
    if row == 8:  # E3: no repository, holds forge/hooks/git
        p = {"r": mkroot(t + "/r", ci=False)}
        put(p["r"] + "/forge/hooks/git/pre-push", "#!/bin/sh\n")
        return p, [("r", None, "fatal: not a git repository", ["r"], None, "? (fatal: not a git repository")]
    if row == 5:  # E1: the git dir's parent e is in no repository (e holds journal.py: the old dirname form wrote there)
        p = {"e": mkroot(t + "/e", ci=False), "m": mkmain(t + "/m", t + "/e/sg.git", t + "/wt"), "wt": t + "/wt"}
        return p, [("wt", None, NF + ": fatal: not a git repository", [], LD, "? (main checkout not found: ")]
    if row == 3:  # G2: h holds journal.py and is in no repository
        p = {"h": mkroot(t + "/h", ci=False), "m": hooked(mkmain(t + "/m", t + "/h/sg.git"))}
        return p, [("m", "m", "", ["m"], None, "hooksPath ok, ")]
    if row == 4:  # the row's own parenthesis: git dir m/sg.git, the proof passes through the gitfile
        p = {"m": hooked(mkmain(t + "/m", t + "/m/sg.git", t + "/wt")), "wt": t + "/wt"}
        return p, [("wt", "m", "", ["m"], None, "hooksPath wrong: forge/hooks/git, 0 of 1 tracked executable (1 untracked)")]
    if row == 2:  # E4
        p = {"m": hooked(mkmain(t + "/m")), "sub": t + "/m/sub"}
        os.makedirs(p["sub"])
        return p, [("sub", "m", "", ["m"], None, "hooksPath ok, ")]
    if row == 7:  # F1 (b): the journal the folder's own forge tree, the hooks git's top
        p = {"host": hooked(mkrepo(t + "/host")), "f": mkroot(t + "/host/f", ci=False)}
        return p, [("f", "host", "", ["f"], None, "hooksPath ok, ")]
    if row == 12:
        p = {"sup": mkrepo(t + "/sup"), "mod": t + "/sup/mod"}
        git(p["sup"], "-c", "protocol.file.allow=always", "submodule", "--quiet", "add", mkmain(t + "/src"), "mod")
        hooked(p["mod"])
        return p, [("mod", "mod", "", ["mod"], None, "hooksPath ok, ")]
    if row == 11:
        p = {"b": t + "/b.git", "bw": t + "/bw"}
        run(["git", "clone", "-q", "--bare", mkmain(t + "/src"), p["b"]], t)
        git(p["b"], "worktree", "add", "-q", p["bw"])
        return p, [("b", None, "fatal: this operation must be run in a work tree", [], "journal.py absent", "? ("),
                   ("bw", None, "main checkout not found: .*b\\.git: fatal: not a git repository", [], LD, "? (")]
    p = {"r": mkroot(t + "/r", ci=False)}  # row 10, G4: both injections
    put(p["r"] + "/forge/tools/journal.py", "raise SystemExit('journal.py broken')\n")
    mp.setattr(hio.io, "tool_module", lambda name: 1 / 0)
    pytest.raises(ZeroDivisionError, hio.io.is_main_checkout, p["r"])  # G1: its raise kept
    return p, [("r", None, "main checkout not judged: ", [], "journal.py broken", "? (main checkout not judged: ")]


# expected from: spec 20261201-t2140-main-checkout-path section 3 (each row's three columns; AR-14, AR-27, AR-28), section 2 step 5 (whys)
@pytest.mark.parametrize("row", [6, 8, 5, 3, 4, 2, 7, 12, 11, 10])
def test_main_checkout_path(tmp_path, monkeypatch, row):
    places, cases = world(row, str(tmp_path), monkeypatch)
    real = lambda p: os.path.normcase(os.path.realpath(p))  # noqa: E731
    for root, main, why, line_in, told, hooks in cases:
        got = hio.io.main_checkout(places[root])
        assert (got[0] and real(got[0]), got[1]) == (real(places[main]), "") if main else got[0] is None and re.match(why, got[1]), got
        said = hio.io.journal(places[root], "refuse", "t", "s1", "n")
        assert [k for k, p in places.items() if os.path.exists(p + "/logs/journal/s1.jsonl")] == line_in
        assert told in said if told else said is None, said
        assert sst.git_hooks_text(places[root]).startswith(hooks), sst.git_hooks_text(places[root])


def test_doors_fit_the_journal_note():
    doors = [("foreign_write", fw.DOOR)] + [("pre-push", d) for d in pp.DOORS.values()] + [("pre-commit", d) for d in pc.DOORS.values()]
    assert all(len("%s: %s" % x) <= 300 for x in doors)


# expected from: card C1-5 (pre_compact calls snapshot.py, writes only, never refuses; F18 (a)) and the brief's section 3
# Pre-compaction edge (any payload; AT the timeout completes, BEYOND it is killed; a failure -> hook_failed, exit 0)
SLEEP = "import time\ntime.sleep(%s)\n"


@pytest.mark.parametrize("stub,timeout,why", [
    (None, 45, "absent"), ("import sys\nsys.exit(3)\n", 45, "exit 3"), (SLEEP % 0.1, 5, None), (SLEEP % 5, 0.5, "killed")])
def test_pre_compact_failures(tmp_path, stub, timeout, why):
    root = mkroot(tmp_path, ci=False)
    if stub:
        put(root + "/forge/tools/snapshot.py", stub)
    assert pcm.body({"session_id": "s1"}, "", root, timeout) == 0
    path = root + "/logs/journal/s1.jsonl"
    log = open(path, encoding="utf-8").read() if os.path.exists(path) else ""
    assert (why in log and '"event": "hook_failed"' in log and "pre_compact:" in log) if why else not log


@pytest.mark.parametrize("n", [250, 251])  # t-1983 F15: the why is cut at 250, a why AT it is kept whole
def test_pre_compact_cut(monkeypatch, n):
    got = []
    monkeypatch.setattr(pcm, "snapshot", lambda *a: "w" * n)
    monkeypatch.setattr(hio.io, "journal", lambda *a: got.append(a[-1]))
    pcm.body({"session_id": "s"}, "", "r", 1)
    assert got == ["pre_compact: " + "w" * 250]


def test_pre_compact_bad_argv():
    code, out = hook("pre_compact.py", ["--timeout-s", "x"], ROOT, b"{}")  # a bad argv must not exit 2
    assert code == 0 and "not run" in out


def test_pre_compact_writes(tmp_path):
    root = mkroot(tmp_path, ci=False)
    shutil.copy(os.path.join(ROOT, "forge", "tools", "snapshot.py"), root + "/forge/tools/snapshot.py")
    got = [pcm.body(p, "", root, 45) for p in ({"session_id": "s1"}, None)]
    assert got == [0, 0] and len(os.listdir(root + "/logs/journal/snapshots")) == 2


# expected from: card B2 (part4b:66-71) -- SessionStart prints blocks per `source`, open ids, the cap, never fails (plan 3.10)
import session_start as sst  # noqa: E402


def jl(root, *evs):
    put(root + "/logs/journal/s.jsonl", "".join(json.dumps(dict(ts="2026-11-26T10:%02d" % i, by="t", note="n", task=t, event=e))
                                                + "\n" for i, (t, e) in enumerate(evs)))


# expected from: review t-2141 N2 (a direct call with forge/tools not on sys.path works) and card B2 (an id that is not
# journal.SESSION_RE is never written: the `FORGE_SESSION not written` note)
def test_session_start_tools_import_needs_no_earlier_call(monkeypatch):
    tools = os.path.normcase(os.path.join(ROOT, "forge", "tools"))
    monkeypatch.setattr(sys, "path", [p for p in sys.path if os.path.normcase(os.path.abspath(p)) != tools])
    monkeypatch.delitem(sys.modules, "journal", raising=False)
    assert sst.write_session_env(None).startswith(" (FORGE_SESSION not written")


def start(root, source):
    return hook("session_start.py", ["--root", root], ROOT, json.dumps({"source": source}).encode() if source else b"")


RN = "re-read now, whole, before the first dispatch, accept or commit: forge/BOOT.md"  # wl-21 (2): read whole, before the first dispatch, accept or commit


# B17 (c): resume prints the same BOOT as the other sources (no eval arm: that measurement was too expensive).
@pytest.mark.parametrize("source,carr", [("startup", 0), ("resume", 0), ("clear", 0), ("compact", 1), (None, 0), ("bogus", 0)])
def test_session_start_blocks(tmp_path, source, carr):
    root = mkroot(tmp_path, ci=False)
    put(root + "/logs/journal/snapshots/a.md", "x")
    jl(root, ("t1", "dispatch"), ("", "session_end"))
    code, out = start(root, source)
    assert code == 0 and "not written yet (B1)" in out and "re-read now, whole, before the first dispatch, accept or commit: forge/BOOT.md (not written yet, B1)" in out  # B2-1
    assert "snapshot: logs/journal/snapshots/a.md (~0m old) | open: t1" in out  # B17 (c): no stamp in the name -> file time, `~`
    # B14 rule 5 (t-2135 F7): the neighbours replace block (4)'s previous-session line on every source
    assert ("forge/carriers.json absent (B7)" in out) == bool(carr) and "previous session" not in out
    assert "; a push of a local/ ref or of local-only history, or of a history holding an old forge root (door: the pre-push line names it)" in out  # card B19 Delivers
    put(root + "/forge/BOOT.md", "BOOTTEXT")
    out = start(root, source)[1]
    assert "BOOTTEXT" in out and (RN in out)


@pytest.mark.parametrize("evs,want", [
    # B14 rule 5: block (2)'s open list prints <task>@<session> (t-2135 F6); jl writes the session file s.jsonl
    ([("a", "dispatch"), ("b", "dispatch"), ("a", "accept")], "open: b@s\n"), ([("a", "dispatch"), ("a", "reject")], "open: none"),
    ([("a", "dispatch"), ("a", "return"), ("a", "dispatch")], "open: a@s\n"),
    ([("a", "dispatch"), ("a", "return")], "open: a@s RESULT PENDING"), ([("t%d" % i, "dispatch") for i in range(12)], "t9@s and 2 more"),
    ([], "open: none"), (None, "open: unknown -- no journal"), ([], "snapshot: none yet")])
def test_session_start_open(tmp_path, want, evs):
    root = mkroot(tmp_path, ci=False)
    if evs is not None:
        jl(root, *evs)
    assert want in start(root, "startup")[1]
    if evs:
        put(root + "/logs/journal/s.jsonl", open(root + "/logs/journal/s.jsonl").read() + "{bad\n")
        assert "(incomplete: 1 unreadable journal lines)" in start(root, "startup")[1]


# expected from: plan S6 (the re-read line names the Lead's rules file) and S10 (ahead/behind of main, never a fetch, exit 0)
@pytest.mark.parametrize("mode,want", [
    ("ahead", "main: ahead 1, behind 0 of origin/main (no fetch)"), ("behind", "main: ahead 0, behind 1 of origin/main (no fetch)"),
    ("noorigin", "main: ahead/behind unknown (origin/main missing)"), ("nomain", "main: ahead/behind unknown (main missing)"),
    ("norepo", "main: ahead/behind unknown (git exit "), ("nogit", "main: ahead/behind unknown (git not found)")])
def test_session_start_rules_file_and_main_sync(tmp_path, mode, want):
    root = mkrepo(tmp_path) if mode not in ("norepo", "nogit") else mkroot(tmp_path, ci=False)
    if mode not in ("norepo", "nogit"):
        a = commit(root, "a")
        b = commit(root, "b")
        if mode not in ("nomain", "noorigin"):
            git(root, "update-ref", "refs/remotes/origin/main", a if mode == "ahead" else b)
        if mode == "behind":
            git(root, "update-ref", "refs/heads/main", a)
        if mode == "nomain":
            git(root, "branch", "-m", "other")
    for source in ("startup", "resume", "clear", "compact"):  # the Lead's ruling: every source prints the line
        code, out = hook("session_start.py", ["--root", root], ROOT, json.dumps({"source": source}).encode(),
                         **({"PATH": ""} if mode == "nogit" else {}))
        assert code == 0 and want in out and RN in out and "forge/COORDINATOR.md (Lead, Architect)" in out


def test_session_start_crash_and_cap(tmp_path, monkeypatch, capsys):
    root = mkroot(tmp_path, ci=False)
    put(root + "/forge/BOOT.md", "B" * 4096)
    put(root + "/forge/carriers.json", json.dumps([{"what goes there": "w" * 100, "carrier": "c"}] * 30))
    jl(root, *[("t" * 120 + str(i), "dispatch") for i in range(10)])
    out = start(root, "compact")[1]
    assert len(out.encode()) <= 9500 and "[cut: open list: 10 open, 0 RESULT PENDING; python -B forge/tools/journal.py open]" in out and "[cut: checklist, 30 rows; " in out and "B" * 4096 in out
    resumed = start(root, "resume")[1]
    assert len(resumed.encode()) <= 9500 and resumed.startswith("B" * 4096)
    assert "open:" in resumed and "previous session:" not in resumed
    put(root + "/forge/carriers.json", "nope")
    assert "carriers checklist: forge/carriers.json malformed:" in start(root, "compact")[1]
    for n in ("x.md", "x-2.md", "x-10.md"):  # B2-3: by (stamp, suffix number), not by name
        put(root + "/logs/journal/snapshots/" + n, "")
    assert "snapshot: logs/journal/snapshots/x-10.md (~" in start(root, "resume")[1]
    with open(root + "/forge/BOOT.md", "wb") as fh:
        fh.write(b"\xff" * 4096)
    code, out = start(root, "clear")
    assert code == 0 and len(out.encode()) <= 9500 and out.rstrip("\n").count("\n") >= 1  # B2-6, edges line
    m = re.search(r"cut after file byte (\d+) of 4096, fix the file", out)  # k = file bytes whose text was printed
    assert m and int(m.group(1)) == out.count("�") < 4096 and out.rstrip().split("\n")[0].startswith("�")
    with open(root + "/forge/BOOT.md", "wb") as fh:
        fh.write(b"ab\xe2\x82cd")  # a bad multi-byte run: one U+FFFD (t-2018 M1)
    out = start(root, "clear")[1]
    assert "ab�cd\nforge/BOOT.md not UTF-8: shown with replacement characters, fix the file" in out and "cut" not in out
    put(root + "/forge/BOOT.md", "B")
    jl(root, ("t1", "dispatch"))
    pad = 9500 - len(start(root, "clear")[1])  # B2-5: a text AT the cap is emitted whole, one byte more cuts the list
    put(root + "/forge/BOOT.md", "B" * (1 + pad))  # t-2106 F1: ids are clipped now, so a valid BOOT carries the padding
    at = start(root, "clear")[1]
    put(root + "/forge/BOOT.md", "B" * (2 + pad))
    assert len(at.encode()) == 9500 and "[cut" not in at and "[cut: open list" in start(root, "clear")[1]
    monkeypatch.setattr(sst, "compose", lambda *a: 1 / 0)
    assert sst.body({}, "", root) == 0 and "session_start not checked: division by zero; read forge/BOOT.md and forge/COORDINATOR.md by hand" in capsys.readouterr().out


# expected from: card B17 (c) (d) start facts; stable lines first, so the start text keeps the
# longest byte-equal prefix between sessions (prompt cache) -- BOOT, re-read, hooks, checklist, then the volatile lines
def test_session_start_order_stable_first(tmp_path):
    root = mkroot(tmp_path, ci=False)
    put(root + "/forge/BOOT.md", "BOOTTEXT")
    out = start(root, "compact")[1]
    at = [out.index(k) for k in ("BOOTTEXT", "hooks:", "carriers checklist", "now:", "main:", "old processes:",
                                 "worktrees:", "re-read now, whole")]  # wl-21: the imperative line is last
    assert at == sorted(at) and re.search(r"now: \d{4}-\d\d-\d\d [A-Z][a-z]{2} \d\d:\d\d [+-]\d\d:\d\d \| last: ", out)


CMD_A, CMD_B = 'python "$CLAUDE_PROJECT_DIR/forge/hooks/a.py"', 'python -B "$CLAUDE_PROJECT_DIR/forge/hooks/b.py"'


@pytest.mark.parametrize("settings,want", [  # K5: wired, not wired, broken, unparsed
    (None, "harness 0 of 2 wired (no settings.json)"), ("nope", "harness ? (JSONDecodeError: Expecting value: line 1 column 1 (char 0))"),
    ({"hooks": []}, "harness ? (TypeError: hooks is not an object)"),
    ({"hooks": {"SessionStart": [{"hooks": [{"command": CMD_A}]}], "PreToolUse": [{"hooks": [{"command": CMD_B}]}]}},
     "harness 2 of 2 wired"),
    ({"hooks": {"PreToolUse": [{"hooks": [{"command": CMD_A}, {"command": CMD_A.replace("a.py", "gone.py")},
                                          {"command": "bash x.sh"}]}]}},
     "harness 0 of 2 wired (not wired: a.py@SessionStart, b.py@PreToolUse) (1 broken) (1 unparsed)")])
def test_session_start_hooks_line(tmp_path, settings, want):
    root = str(tmp_path)
    put(root + "/forge/hooks/a.py", "# card: X\n# hook: SessionStart\n")
    put(root + "/forge/hooks/b.py", "# card: Y\n# hook: PreToolUse\n")
    put(root + "/forge/hooks/_io.py", "# card: Z\n")  # no `hook:` mark: not a harness hook
    if settings is not None:
        put(root + "/.claude/settings.json", settings if isinstance(settings, str) else json.dumps(settings))
    assert sst.harness_text(root, sst.harness_hooks(root)) == want


@pytest.mark.parametrize("path,want", [(None, "hooksPath set, "), ("forge/hooks/git", "hooksPath ok, "),
                                       ("elsewhere", "hooksPath wrong: elsewhere (no such folder; door: git config --unset core.hooksPath, with --global where it is set there, then a new session), "),
                                       ("forge/hooks", "hooksPath wrong: forge/hooks, "), ("~", "hooksPath wrong: {home}, ")])
def test_session_start_git_hooks(tmp_path, monkeypatch, path, want):
    monkeypatch.setenv("HOME", tmp_path.as_posix())
    root = mkrepo(tmp_path)
    put(root + "/forge/hooks/git/pre-push", "#!/bin/sh\n")
    put(root + "/forge/hooks/git/pre-commit", "#!/bin/sh\n")  # untracked
    put(root + "/forge/hooks/git/notes.md", "x")  # an extension: not a git hook
    git(root, "add", "--", "forge/hooks/git/pre-push")
    git(root, "update-index", "--chmod=+x", "forge/hooks/git/pre-push")
    if path:
        git(root, "config", "core.hooksPath", path)
    assert sst.git_hooks_text(root) == want.replace("{home}", sst.clip(tmp_path.as_posix())) + "1 of 2 tracked executable (1 untracked)"


def test_a_hooks_folder_that_main_alone_has_is_not_gone(tmp_path):  # untracked in main, so no linked worktree holds it
    root = mkrepo(tmp_path)
    os.mkdir(root + "/own")
    git(root, "config", "core.hooksPath", "own")
    git(root, "worktree", "add", "-q", str(tmp_path / "side"))
    assert sst.git_hooks_text(str(tmp_path / "side")).startswith("hooksPath wrong: own, ")


# expected from: phase 3 spec, section 5, "The project's own git hooks": a hook in .git/hooks leaves the setting unset and is
# named, from a linked worktree too; samples alone: set as before
@pytest.mark.parametrize("own,linked", [(True, False), (True, True), (False, False)])
def test_own_hooks_are_not_silenced(tmp_path, own, linked):
    root = mkrepo(tmp_path / "m")
    put(root + "/forge/hooks/git/pre-push", "#!/bin/sh\n")
    commit(root, "a")
    put(root + "/.git/hooks/pre-push.sample", "#!/bin/sh\n")
    if own:
        put(root + "/.git/hooks/pre-commit", "#!/bin/sh\n")
    at = root
    if linked:
        at = str(tmp_path / "wt")
        git(root, "worktree", "add", "-q", at, "-b", "b")
    said = sst.git_hooks_text(at)
    assert said.startswith("hooksPath unset (your own hooks stand in .git/hooks: pre-commit), " if own else "hooksPath set, "), said
    assert (git(root, "config", "--get", "core.hooksPath")[0] == 0) != own


def test_session_start_sets_unset_hooks_path_once(tmp_path):  # S1: unset + hooks folder -> absolute main path; then ok
    root = mkrepo(tmp_path)
    put(root + "/forge/hooks/git/pre-push", "#!/bin/sh\n")
    assert sst.git_hooks_text(root).startswith("hooksPath set, ")
    code, val = git(root, "config", "--get", "core.hooksPath")
    assert val.strip() == os.path.abspath(root + "/forge/hooks/git") and os.path.isabs(val.strip())
    assert sst.git_hooks_text(root).startswith("hooksPath ok, ")


def test_session_start_wrong_hooks_path_is_not_overwritten(tmp_path):  # S2
    root = mkrepo(tmp_path)
    put(root + "/forge/hooks/git/pre-push", "#!/bin/sh\n")
    git(root, "config", "core.hooksPath", "elsewhere")
    assert sst.git_hooks_text(root).startswith("hooksPath wrong: elsewhere (no such folder; ")
    assert git(root, "config", "--get", "core.hooksPath")[1].strip() == "elsewhere"


def test_session_start_hooks_path_set_and_failed_warning(tmp_path, monkeypatch):  # S3
    root = mkrepo(tmp_path)
    put(root + "/forge/hooks/a.py", "# card: X\n# hook: SessionStart\n")
    put(root + "/forge/hooks/git/pre-push", "#!/bin/sh\n")
    real = sst.git_run
    monkeypatch.setattr(sst, "git_run", lambda r, *a: (None, "git slower than 5 s") if a[:1] == ("config",) and a[1] != "--get" else real(r, *a))
    out = sst.hooks_text(root)
    assert "hooksPath unset (not set: git slower than 5 s), " in out and "do not run here" in out
    monkeypatch.setattr(sst, "git_run", real)
    assert "hooksPath set, " in sst.hooks_text(root) and "do not run here" not in sst.hooks_text(root)


@pytest.mark.parametrize("path,warned", [(None, True), ("elsewhere", True), ("forge/hooks/git", False)])
def test_session_start_hooks_text_warns(tmp_path, path, warned):
    root = mkrepo(tmp_path)
    put(root + "/forge/hooks/a.py", "# card: X\n# hook: SessionStart\n")
    if path:
        git(root, "config", "core.hooksPath", path)
    out = sst.hooks_text(root)
    assert ("do not run" in out and "CI" in out) is warned, out


def test_session_start_last_and_snapshot_age(tmp_path):
    e = lambda o: ("ts", "f", 1, "", o)  # noqa: E731 -- journal.load's entry shape
    assert sst.last_text([], False) == "? -- no journal" and sst.last_text([], True) == "no journal lines"
    long = {"ts": "T", "event": "accept", "task": "x\ny" + "z" * 200, "by": "lead"}
    assert sst.last_text([e(long)], True) == "T accept x\\u000ay" + "z" * 56 + " by lead"  # escaped, cut at 64
    assert sst.last_text([e(long), e(None)], True).endswith(" by lead (incomplete)")
    put(str(tmp_path) + "/logs/journal/snapshots/20261127T100000Z.md", "")
    now = datetime.datetime(2026, 11, 27, 12, 30, tzinfo=datetime.timezone.utc)
    assert sst.newest_snapshot(str(tmp_path), now) == "logs/journal/snapshots/20261127T100000Z.md (2h30m old)"
    assert sst.newest_snapshot(str(tmp_path), now + datetime.timedelta(days=3)).endswith("(3d02h old)")


def test_session_start_old_processes(tmp_path, monkeypatch):  # K6
    root, now, me = str(tmp_path / "bakery-repo"), 100000.0, os.getpid()
    rows = [(me, 2, now - 10, "python hook"), (2, 3, now - 9000, "claude " + root),  # this hook's ancestors: excluded
            (3, 1, now - 99999, "explorer"),
            (10, 3, now - 7200, "python " + root + "/x.py"),  # AT the limit: not listed
            (11, 99, now - 7201, 'python "%s/forge/tools/a.py" --x' % root),  # parent absent -> gone
            (12, 13, now - 8000, "C:\\" + "p" * 60 + "\\python.exe forge/tools/b.py --root " + root.replace("/", "\\")),
            (13, 3, now - 100, "sh"),  # created after 12: a reused pid -> 12's parent is gone
            (15, 3, now - 7300, root + "/run.cmd"),  # a live, older parent
            (16, 3, now - 9000, "node " + root + "-old/y.js"),  # a sibling prefix: not this tree
            (17, 3, now - 9100, "node D:\\wt\\other\\z.js")]  # a linked worktree outside the root: listed
    monkeypatch.setattr(sst, "process_list", lambda now_s: (rows, 1, ""))
    wt = ([{"worktree": root}, {"worktree": "D:/wt/other"}], None)
    full, short = sst.old_text(root, now, wt)
    assert full.startswith("old processes: 4 started from this tree, older than 7200 s: 17 2h31m parent 3 node D:\\wt\\other\\z.js; ")
    assert "; 12 2h13m parent gone python.exe forge/tools/b.py --root " in full and "; 15 2h01m parent 3 " in full
    do = " -- parent gone: read its command, then stop it by pid or name it to the owner; a live parent: leave it"  # spec F3
    assert "; 11 2h00m parent gone python " in full and full.endswith(" (1 rows unreadable)" + do)
    assert all(" %d " % p not in full for p in (me, 2, 10, 16))
    assert short == "old processes: 4 started from this tree, older than 7200 s [cut: 4 rows; ps -eo pid,ppid,etime,args] (1 rows unreadable)" + do
    monkeypatch.setattr(sst, "process_list", lambda now_s: ([], 0, ""))
    assert sst.old_text(root, now, wt)[0].endswith(" older than 7200 s")
    for n, more in ((5, False), (6, True)):
        monkeypatch.setattr(sst, "process_list", lambda now_s: ([(100 + i, 1, now - 7300 - i, "x " + root) for i in range(n)], 0, ""))
        assert (" and 1 more" + do in sst.old_text(root, now, wt)[0]) == more
    monkeypatch.setattr(sst, "process_list", lambda now_s: (None, 0, "process list slower than 5 s"))
    assert sst.old_text(root, now, wt)[0] == "old processes: ? (process list slower than 5 s)"


def test_session_start_process_parsers_and_budget(tmp_path, monkeypatch):
    nt = '[{"ProcessId":5,"ParentProcessId":1,"CreationDate":"/Date(1000)/","CommandLine":null},{"ProcessId":6}]'
    assert sst.parse_nt(nt) == [(5, 1, 1.0, ""), None] and sst.parse_ps(" 5 1 30 python x\nbad\n", 100) == [(5, 1, 70, "python x"), None]
    monkeypatch.setattr(sst, "T0", time.monotonic())  # the hook started now ...
    monkeypatch.setattr(sst, "START_BUDGET_S", 0)  # ... and its budget is spent: a call past it never starts
    assert sst.main_sync(str(tmp_path)) == "main: ahead/behind unknown (not collected: start budget)"
    assert sst.old_text(str(tmp_path), 0, (None, "x"))[0] == "old processes: ? (not collected: start budget)"
    assert sst.worktrees_text(str(tmp_path), "startup", sst.worktree_blocks(str(tmp_path)), ([], "ok", []), None)[0] == \
        "worktrees: ? -- not collected: start budget"


# expected from: t-2106 verdict F1-F7 and card B17 (c) (d) edges; each row names its finding
def test_session_start_f1_outside_values(tmp_path):  # F1: a newline id and a lone surrogate never forge a line or kill the print
    root = mkroot(tmp_path, ci=False)
    jl(root, ("a\nb: injected", "dispatch"), ("x\ud800", "dispatch"))
    code, out = start(root, "startup")
    assert code == 0 and "\nb: injected" not in out and "open: a\\u000ab: injected@s, x" in out and "reminder failed" not in out
    assert sst.emitted("x\ud800") == 3


def test_session_start_f2_git_failure_is_unknown(tmp_path, monkeypatch):  # F2: AR-27/AR-28, a failed call is `?`, never `0 of n`
    root = mkrepo(tmp_path)
    put(root + "/forge/hooks/git/pre-push", "#!/bin/sh\n")
    real = sst.git_out
    monkeypatch.setattr(sst, "git_out", lambda r, *a: (None, "git exit 128") if "ls-files" in a else real(r, *a))
    assert sst.git_hooks_text(root) == "hooksPath set, 1 files, tracked ? (git exit 128)"
    monkeypatch.setattr(sst, "START_BUDGET_S", 0)
    monkeypatch.setattr(sst, "T0", time.monotonic())
    monkeypatch.setattr(sst, "git_out", real)
    assert sst.git_hooks_text(root) == "? (not collected: start budget)"


def test_session_start_f3_f4_f6(tmp_path, monkeypatch):
    seen = []  # F3: T0 is taken in run() before guard reads stdin
    monkeypatch.setattr(sst, "T0", None)
    monkeypatch.setattr(sst.HIO, "guard", lambda *a: seen.append(sst.T0))
    sst.run(["--root", str(tmp_path)])
    assert seen[0] is not None
    root = mkrepo(tmp_path / "r")  # F4: one `git worktree list` per run; F6: a linked worktree reads the main checkout's hooks
    commit(root, "a")
    put(root + "/forge/hooks/git/pre-push", "#!/bin/sh\n")
    git(root, "config", "core.hooksPath", "forge/hooks/git")
    git(root, "worktree", "add", "-q", str(tmp_path / "wt"), "-b", "w/t1")
    sys.path.insert(0, os.path.join(ROOT, "forge", "tools"))
    import journal as J  # L-50: the one reader of the list is journal.worktree_blocks
    calls, real = [], J.git_text
    monkeypatch.setattr(J, "git_text", lambda r, a, *k: calls.append(tuple(a)) or real(r, a, *k))
    monkeypatch.setattr(sst, "T0", None)
    sst.compose(str(tmp_path / "wt"), "resume")
    assert sum(a[:2] == ("worktree", "list") for a in calls) == 1
    # N1: git resolves a relative hooksPath in the worktree it runs in; the linked one has no such folder -> wrong
    assert sst.git_hooks_text(str(tmp_path / "wt")) == "hooksPath wrong: forge/hooks/git, 0 of 1 tracked executable (1 untracked)"
    assert sst.git_hooks_text(root).startswith("hooksPath ok")


class Run:
    def __init__(self, out=b"", code=0, boom=None):
        self.stdout, self.returncode, self.boom = out, code, boom

    def __call__(self, *a, **k):
        if self.boom:
            raise self.boom
        return self


@pytest.mark.parametrize("res,why", [  # F7: the process_list battery of card B17 (d)
    (Run(boom=subprocess.TimeoutExpired("ps", 5)), "process list slower than 5 s"), (Run(b""), "process list exit 0, 0 bytes"),
    (Run(b"nope"), "process list unreadable: Expecting value"), (Run(b"\xff"), "process list unreadable: 'utf-8' codec"),
    (Run(b"[1]", 0), "all rows unreadable"), (Run(b"[]", 1), "process list exit 1, 2 bytes"),
    (Run(boom=OSError("denied")), "process list unreadable: denied")])
def test_session_start_f7_process_list(monkeypatch, res, why):
    monkeypatch.setattr(sst.subprocess, "run", res)
    monkeypatch.setattr(sst.os, "name", "nt")
    rows, _, got = sst.process_list(0)
    assert rows is None and got.startswith(why)


def test_session_start_f7_rows_and_long_command(monkeypatch):
    big = [{"ProcessId": i, "ParentProcessId": 1, "CreationDate": "/Date(1000)/", "CommandLine": "x" * 65536 if i == 0 else "p"}
           for i in range(10000)]
    monkeypatch.setattr(sst.subprocess, "run", Run(json.dumps(big).encode()))
    monkeypatch.setattr(sst.os, "name", "nt")
    rows, bad, _ = sst.process_list(0)
    assert len(rows) == 10000 and bad == 0 and len(sst.head(rows[0][3])) <= 64 
    # N2: past the CMD_MAX cut a path is not found, inside it is
    assert not sst.from_tree("x" * 65536 + " /zz/a", ["/zz"]) and sst.from_tree("x" * 100 + " /zz/a", ["/zz"])


def test_session_start_worktrees(tmp_path):
    root = mkrepo(tmp_path / "r")
    commit(root, "a")
    for br in ("w/t1", "w/t2", "w/t3", "other"):
        git(root, "worktree", "add", "-q", str(tmp_path / br.replace("/", "-")), "-b", br)
    jl(root, ("t1", "dispatch"), ("t2", "dispatch"), ("t2", "accept"))
    out = start(root, "startup")[1]
    assert "worktrees: 4 linked\n" in out and "(w/t1) -- task open" in out and "- removed: " in out and "(w/t2)" in out
    assert not os.path.exists(str(tmp_path / "w-t2"))  # closed, merged (a branch with no commit of its own), clean: swept
    assert "(w/t3) -- state unknown: task never dispatched" in out and "(other) -- state unknown: no task in branch name" in out
    p, rows = "/" + "д" * 59, lambda *w: [sst.sweep_row(".", {"worktree": x}, None, None, False, "resume", "x").split(" (detached)")[0] for x in w]  # phase 2 spec N1: the last 60 characters
    assert rows(p, "q" + p, p + "/a", p + "/b") == ["- " + p, "- ..." + p, "- ..." + p[2:] + "/a", "- ..." + p[2:] + "/b"]


def fx(tmp_path, ctx=None, role="builder", out=1000, handoff=True, caps=True, lines_n=1):
    """B5 fixture: a root with caps.json, a worker transcript (dispatch lines, then one usage line of ctx tokens)."""
    root = mkroot(tmp_path / "r", ci=False)
    if caps:
        shutil.copy(os.path.join(ROOT, "forge", "caps.json"), root + "/forge/caps.json")
    tp = str(tmp_path / "t" / "sess.jsonl")
    disp = ("role: %s\n" % role if role else "") + ("handoff: %s\n" % (tmp_path / "rep.md") if handoff else "")
    lines = [{"type": "user", "message": {"role": "user", "content": [{"type": "text", "text": disp}]}}]
    if ctx is not None:
        h = min(50, ctx // 2)  # every count natural at a small ctx too: a negative one is a damaged line (L-30)
        u = {"input_tokens": ctx - 2 * h, "cache_creation_input_tokens": h, "cache_read_input_tokens": h, "output_tokens": out}
        lines += [{"type": "assistant", "message": {"id": "m1", "model": "claude-x", "usage": u}}] * lines_n
    put(tp.replace(".jsonl", "") + "/subagents/agent-a1.jsonl", "".join(json.dumps(x) + "\n" for x in lines))
    return root, tp


def call(root, tp, tool="Read", agent="a1", **ti):
    p = {"session_id": "s1", "transcript_path": tp, "agent_id": agent, "tool_name": tool, "tool_input": ti, "cwd": root}
    return hook("budget.py", ["--root", root], root, json.dumps(p).encode())


def call_wall(root, tp, mp, age=None, seed=None, tool="Read", **ti):
    """F2 (review t-9117): the wall rows run in-process with the clock frozen at one T, so no spawn time moves the verdict; the sidecar
    says the worker's first call was `age` s ago. A seed dict (t0, last_at, said, handoff) is the sidecar's own fields (t-9569)."""
    import budget
    mp.setattr(budget.time, "time", lambda: 1e9)
    mp.chdir(root)
    for k in [k for k in os.environ if k.startswith("GIT_")]:
        mp.delenv(k)
    if age is not None or seed:
        put(root + "/logs/budget/a1.json", json.dumps({**({"t0": 1e9 - age} if age is not None else {}), "role": "builder", "task": "t-1", **(seed or {})}))
    code, err, info = budget.evaluate({"session_id": "s1", "transcript_path": tp, "agent_id": "a1", "tool_name": tool, "tool_input": ti}, root)
    return code, err + "\n".join(info)


def events(root):
    return [json.loads(x) for x in open(root + "/logs/journal/s1.jsonl")] if os.path.exists(root + "/logs/journal/s1.jsonl") else []


@pytest.mark.parametrize("tool,ti,code", [
    ("SubagentHandback", {"message": "x"}, 0), ("Write", {"file_path": "REP"}, 0), ("Edit", {"file_path": "REP"}, 0),
    ("Write", {"file_path": "other.md"}, 2), ("Read", {"file_path": "x"}, 2), ("Bash", {"command": "git commit -m x"}, 0),
    ("Bash", {"command": "git diff --stat"}, 0), ("Bash", {"command": "git status && rm -r ."}, 2),
    ("PowerShell", {"command": "git add -A; git push"}, 2), ("Bash", {"command": "git push"}, 2), ("Bash", {"command": "ls"}, 2),
    ("Bash", {"command": "git add logs/budget/a1.json"}, 2)])  # t-2045 M1: a cut worker's plain git naming the state stays refused
def test_budget_cut_passes_only_three_moves(tmp_path, tool, ti, code):
    root, tp = fx(tmp_path, 400000)
    ti = {k: str(tmp_path / "rep.md") if v == "REP" else v for k, v in ti.items()}
    got = call(root, tp, tool, **ti)
    assert got[0] == code and (code == 0 or "budget cut: role:builder tokens 400000 of 400000" in got[1])
    assert [e["event"] for e in events(root)] == ["cut"] and events(root)[0]["note"].startswith("role:builder tokens 400000 of 400000")


@pytest.mark.parametrize("ctx,age,want", [
    (249999, None, ""), (250000, None, "role:builder tokens 250000 of 250000 spend 251000"),
    (399999, None, "tokens 399999 of 250000"), (None, 2879, ""), (None, 2880, "role:builder wall 2880 of 2880 s"),
    (None, 3599, "wall 3599 of 2880 s")])
def test_budget_warn_once_at_and_beyond(tmp_path, monkeypatch, ctx, age, want):
    root, tp = fx(tmp_path, ctx)
    got = call_wall(root, tp, monkeypatch, age) if age is not None else call(root, tp)
    again = call_wall(root, tp, monkeypatch) if age is not None else call(root, tp)
    ev = [e for e in events(root) if e["event"] == "cap_warning"]
    assert got[0] == again[0] == 0 and (want in got[1]) and "write what is done" not in again[1] and len(ev) == bool(want)
    assert not want or ev[0]["note"].startswith("role:builder ")


def test_budget_warn_on_refused_shell_call_shown_and_journaled_once(tmp_path):  # expected from: t-2045 F1
    root, tp = fx(tmp_path, 300000)
    got = call(root, tp, "Bash", command="grep x logs/budget/a1.json")
    again = call(root, tp, "Bash", command="grep x logs/budget/a1.json")
    assert got[0] == again[0] == 2 and "tokens 300000 of 250000" in got[1] and "write what is done" not in again[1]
    assert [e["event"] for e in events(root)] == ["cap_warning", "refuse"]


@pytest.mark.parametrize("age,ctx", [(3599, None), (3600, None), (3601, 10)])
def test_budget_wall_cut_and_unreadable_transcript(tmp_path, monkeypatch, age, ctx):
    root, tp = fx(tmp_path, ctx)
    got = call_wall(root, tp.replace("sess", "gone") if ctx is None else tp, monkeypatch, age)
    assert got[0] == (2 if age > 3599 else 0) and ("tokens unmeasured" in got[1]) == (ctx is None) and got[1].count("tokens unmeasured") == (ctx is None)
    assert (call_wall(root, tp.replace("sess", "gone"), monkeypatch)[0] == 2 or age < 3600) and ("cut" in str(events(root))) == (age > 3599)
    assert ctx is not None or age < 3600 or "wall 3600 of 3600 s spend unmeasured" in events(root)[0]["note"]  # F2


@pytest.mark.parametrize("role", [None, "wizard", "main"])
def test_budget_unknown_role_is_strictest_row(tmp_path, role):
    root, tp = fx(tmp_path, 260000, role)
    got = call(root, tp)
    assert got[0] == 0 and got[1].count("strictest row") == 1 and "role:unknown tokens 260000 of 250000" in str(events(root))
    assert "strictest" not in call(root, tp)[1]


@pytest.mark.parametrize("ctx,had,levels", [(299999, 0, 0), (300000, 0, 1), (349999, 1, 0), (350000, 1, 1), (400000, 2, 1)])
def test_budget_main_warned_never_cut(tmp_path, ctx, had, levels):
    root, tp = fx(tmp_path, ctx)
    put(tp, json.dumps({"type": "assistant", "message": {"model": "claude-x", "usage": {"input_tokens": ctx}}}) + "\n")
    put(root + "/logs/budget/main-s1.json", json.dumps({"t0": 1, "level_tokens": had}))
    got = call(root, tp, agent=None)
    assert got[0] == 0 and len(events(root)) == levels and (levels == 0 or "spend %d" % ctx in got[1])


def test_budget_main_warn_text_keeps_work_going_worker_text_unchanged(tmp_path):  # t-9620
    root, tp = fx(tmp_path, 300000)
    put(tp, json.dumps({"type": "assistant", "message": {"model": "claude-x", "usage": {"input_tokens": 300000}}}) + "\n")
    main = call(root, tp, agent=None)[1]
    assert "work goes on" in main and "hand back" not in main and "context ~300K" in main
    root, tp = fx(tmp_path / "w", 250000)
    assert "spend 251000; write what is done, hand back the rest" in call(root, tp)[1]


CAPS = json.load(open(os.path.join(ROOT, "forge", "caps.json"), encoding="utf-8"))
WORKERS, MAIN = json.dumps([r for r in CAPS if r["role"] != "main"]), json.dumps([r for r in CAPS if r["role"] == "main"])


# F6: absent, unparsable, malformed by type or by field; t-2032 N3 (Lead ruling): a role's caps are usable only when its own
# row is -- P3 (worker rows, no main) cuts a worker and is missing for main, P3b (main row only) is missing for a worker
@pytest.mark.parametrize("caps,agent,code", [
    (None, "a1", 0), ("nope", "a1", 0), ('[{"role": "main", "tokens_warn": "x"}]', "a1", 0), ('[{"role": "builder"}]', "a1", 0),
    (WORKERS, None, 0), (MAIN, "a1", 0), (WORKERS, "a1", 2)])
def test_budget_caps_usable_per_role(tmp_path, caps, agent, code):
    root, tp = fx(tmp_path, 900000, caps=False)
    if caps:
        put(root + "/forge/caps.json", caps)
    got = [call(root, tp, "Bash", agent=agent, command="rm -rf /") for _ in range(2)]
    assert [g[0] for g in got] == [code] * 2 and all(("caps missing" in g[1]) == (not code) for g in got)
    assert len(events(root)) == (code == 2)


@pytest.mark.parametrize("agent,had,role", [("a1", "builder", "builder"), ("a1", "main", "unknown"), (None, "builder", "main")])
def test_budget_crash_passes_and_journals_role(tmp_path, monkeypatch, agent, had, role):  # F3; t-2032 N2: cap notes' mapping
    import budget as bd
    root, tp = fx(tmp_path, 10)
    put(root + "/logs/budget/a1.json", json.dumps({"t0": 1, "role": had}))
    monkeypatch.setattr(bd, "evaluate", lambda *a: 1 / 0)
    assert bd.body({"session_id": "s1", "agent_id": agent}, "", root) == 0
    assert [e["event"] for e in events(root)] == ["hook_failed"] and events(root)[0]["note"].startswith("role:%s budget: Zero" % role)


def test_budget_spend_counts_a_message_once_and_main_has_no_stop(tmp_path):  # F1, F5
    root, tp = fx(tmp_path, 260000, lines_n=3)
    assert "tokens 260000 of 250000 spend 261000" in call(root, tp)[1]
    root, tp = fx(tmp_path / "m", 360000)
    put(root + "/forge/caps.json", open(root + "/forge/caps.json").read().replace('"tokens_stop": null', '"tokens_stop": 350000'))
    put(tp, json.dumps({"type": "assistant", "message": {"model": "claude-x", "usage": {"input_tokens": 360000}}}) + "\n")
    assert call(root, tp, agent=None)[0] == 0


def test_budget_cut_edges(tmp_path):  # F7: no handoff line; t-2032 N1: a torn sidecar after a cut stays a cut; F9; F12
    root, tp = fx(tmp_path, 400000, handoff=False)
    assert call(root, tp, "Write", file_path=str(tmp_path / "rep.md"))[0] == 2 and call(root, tp, "SubagentHandback")[0] == 0
    side = root + "/logs/budget/a1.json"
    put(side, "{torn")
    got = [call(root, tp, t)[0] for t in ("Read", "SubagentHandback", "Read")]
    lost = [e["event"] for e in events(root) if "budget state unreadable" in e["note"]]
    assert got == [2, 0, 2] and lost == ["cut"] and "cut" in json.load(open(side, encoding="utf-8"))["said"]
    root, tp = fx(tmp_path / "b", 10)
    assert call(root, tp.replace("sess", "gone"))[0] == 0 and call(root, tp)[0] == 0  # dispatch unreadable at call 1, read at call 2
    got = json.load(open(root + "/logs/budget/a1.json", encoding="utf-8"))
    assert (got["role"], got["handoff"]) == ("builder", str(tmp_path / "b" / "rep.md"))
    put(tp[:-6] + "/subagents/agent-a2.jsonl", json.dumps({"type": "user", "message": {"content": "x"}}) + "\n")
    assert ["no usage line" in call(root, tp, agent="a2")[1] for _ in range(3)] == [False, True, False]


# t-2032 N1 (Lead ruling, card B5 invariant "no call after the cap passes except the three moves"): a state that cannot be
# proved is a cut, journaled once; a Write naming logs/budget/ is a cut; t-2036 T1 (Lead ruling): a shell command naming it,
# a plain git move included, is refused for that call only, journaled once as `refuse`, and the next call passes
@pytest.mark.parametrize("side,ctx,tool,ti,cause,after,event", [
    ("{}", 900000, "Read", {}, "budget state unreadable", 2, "cut"),
    ('{"t0": 1, "said": 5}', 10, "Read", {}, "budget state unreadable", 2, "cut"),
    (None, 10, "Write", {"file_path": "SIDE"}, "tampering", 2, "cut"),
    (None, 10, "Bash", {"command": "git add logs\\budget\\a1.json"}, "Grep tool", 0, "refuse"),
    (None, 10, "PowerShell", {"command": "Select-String x logs/Budget/a1.json"}, "Grep tool", 0, "refuse")])
def test_budget_state_fail_closed(tmp_path, side, ctx, tool, ti, cause, after, event):
    root, tp = fx(tmp_path, ctx)
    if side:
        put(root + "/logs/budget/a1.json", side)
    ti = {k: v.replace("SIDE", root + "/logs/budget/a1.json") for k, v in ti.items()}
    got = [call(root, tp, tool, **ti) for _ in range(2)] + [call(root, tp)]
    evs = events(root)
    assert [g[0] for g in got] == [2, 2, after] and cause in got[0][1]
    assert [e["event"] for e in evs] == [event] and (event == "refuse" or cause in evs[0]["note"])
    assert ("cut_forced" in json.load(open(root + "/logs/budget/a1.json", encoding="utf-8"))["said"]) == (event == "cut")  # F1 producer: evaluate() marks a forced cut


@pytest.mark.parametrize("side", ["{torn", '{"t0": 1, "said": 5}'])
def test_budget_main_lost_state_line_only(tmp_path, side):  # t-2036 R1: main is never cut, its unreadable sidecar a line
    root, tp = fx(tmp_path, 900000)
    put(root + "/logs/budget/main-s1.json", side)
    got = [call(root, tp, agent=None) for _ in range(2)]
    assert [g[0] for g in got] == [0, 0] and all("main is never cut" in g[1] for g in got) and not events(root)
    assert open(root + "/logs/budget/main-s1.json").read() == side


@pytest.mark.parametrize("fails,written", [(6, False), (2, True)])
def test_budget_save_retries_then_cleans(tmp_path, monkeypatch, capsys, fails, written):  # t-2032 N4 (edges line)
    import budget as bd
    real, tries = os.replace, []

    def flaky(a, b):
        tries.append(a)
        if len(tries) <= fails:
            raise PermissionError(13, "held by a reader")
        real(a, b)
    monkeypatch.setattr(bd.os, "replace", flaky)
    monkeypatch.setattr(bd.time, "sleep", lambda s: None)
    bd.save(str(tmp_path / "b" / "a1.json"), bd.fresh())
    assert len(tries) == min(fails + 1, 6) and os.listdir(tmp_path / "b") == (["a1.json"] if written else [])
    assert ("budget: state not written" in capsys.readouterr().err) != written


def test_budget_newest_line_without_usage_keeps_last_value(tmp_path):
    root, tp = fx(tmp_path, 260000)
    with open(tp.replace(".jsonl", "") + "/subagents/agent-a1.jsonl", "a") as fh:
        fh.write(json.dumps({"type": "user", "message": {"content": "r" * 80000}}) + "\n")
    assert "tokens 260000 of 250000 spend 261000" in call(root, tp)[1]


def add_line(tp, *lines):
    with open(tp.replace(".jsonl", "") + "/subagents/agent-a1.jsonl", "a") as fh:
        fh.write("".join((x if isinstance(x, str) else json.dumps(x)) + "\n" for x in lines))


# L-30, one reader: expected from band.py's reading (the reviewed one): a damaged line is not counted; row 1 is the control
@pytest.mark.parametrize("row,msg,usage,want", [
    ({}, {}, {}, "tokens 300000 of 250000 spend 561000"),
    ({}, {}, {"input_tokens": True}, None), ({}, {}, {"output_tokens": -1}, None), ({}, {}, {"output_tokens": None}, None),
    ({}, {"model": None}, {}, None), ({}, {"model": ""}, {}, None), ({"type": "user"}, {}, {}, None),
    ({}, {}, {"cache_creation": 5}, None),
    ('[{"usage": 1}]', {}, {}, None), ('{"usage": ', {}, {}, None)])  # a str row is a whole raw line: no object, torn
def test_budget_damaged_usage_line_is_skipped(tmp_path, row, msg, usage, want):
    root, tp = fx(tmp_path, 260000)
    message = {"id": "m2", "model": "claude-x", "usage": {"input_tokens": 300000, **usage}, **msg}
    add_line(tp, row if isinstance(row, str) else {"type": "assistant", "message": message, **row})
    assert (want or "tokens 260000 of 250000 spend 261000") in call(root, tp)[1]


# L-30: context = input + both cache writes + cache read, spend = context + output; the split is read, top-level or not
@pytest.mark.parametrize("top", [{"cache_creation_input_tokens": 70000}, {}])
def test_budget_ttl_split_line(tmp_path, top):
    root, tp = fx(tmp_path)
    split = {"ephemeral_5m_input_tokens": 30000, "ephemeral_1h_input_tokens": 40000}
    u = {"input_tokens": 200000, "cache_read_input_tokens": 10000, "output_tokens": 1000, "cache_creation": split, **top}
    add_line(tp, {"type": "assistant", "message": {"id": "m1", "model": "claude-x", "usage": u}})
    assert "tokens 280000 of 250000 spend 281000" in call(root, tp)[1]


def test_budget_request_id_dedups_without_message_id(tmp_path):  # L-30: usage_line.py::dedup_key's second key
    root, tp = fx(tmp_path)
    u = {"input_tokens": 260000, "output_tokens": 1000}
    add_line(tp, *[{"type": "assistant", "requestId": "r1", "message": {"model": "claude-x", "usage": u}}] * 2)
    assert "spend 261000" in call(root, tp)[1]


def test_codex_budget_reads_dispatch_and_cumulative_usage(tmp_path):
    import budget

    path = tmp_path / "rollout.jsonl"
    dispatch = {"type": "event_msg", "payload": {"type": "user_message", "message": "role: builder\ntask: fixture"}}
    event = {"type": "event_msg", "payload": {"type": "token_count", "info": {
        "last_token_usage": {"input_tokens": 300}, "total_token_usage": {"total_tokens": 700}}}}
    path.write_text("\n".join(map(json.dumps, [dispatch, event, event])) + "\n", encoding="utf-8")
    worker, key, transcript = budget.keys({"forge_host": "codex", "agent_id": "fixture-worker", "transcript_path": str(path)})
    assert (worker, key, transcript) == (True, "fixture-worker", str(path))
    state = budget.fresh()
    budget.read_dispatch(state, transcript)
    assert state["role"] == "builder" and state["task"] == "fixture"
    assert budget.scan(transcript, state, codex=True)
    assert (state["ctx"], state["spend"]) == (300, 700)


@pytest.mark.parametrize("name,stdin,args,seen", [
    ("pre-commit", b"", [], "env-file"),
    ("pre-push", b"invalid ref line\n", ["origin", "o"], "cannot judge pushed line"),
])
def test_git_launches_hook_interpreter(tmp_path, name, stdin, args, seen):
    root = mkrepo(tmp_path / "g")
    hook_dir = tmp_path / "g" / "forge" / "hooks"
    shutil.copytree(HOOKS, hook_dir, ignore=shutil.ignore_patterns("__pycache__"))
    shutil.copy(os.path.join(ROOT, "forge", "tools", "project.py"), root + "/forge/tools/project.py")
    put(root + "/.env", "FIXTURE=1\n")
    git(root, "add", "-f", "--", ".env")
    input_file = tmp_path / "hook-stdin"
    input_file.write_bytes(stdin)
    code, out = git(root, "-c", "core.hooksPath=forge/hooks/git", "hook", "run", f"--to-stdin={input_file}", name, "--", *args)
    assert code == 1 and f"{name}: refused" in out and seen in out


# expected from: C1-5 foreign-write refusal and B5 edit-path budget checks.
@pytest.mark.parametrize("name,inputs,code", [
    (None, None, 0),
    ("other", None, 0),
    ("Bash", {"command": "Get-Location", "shell": "pwsh", "workdir": "{root}"}, 0),
    ("apply_patch", {"command": "*** Begin Patch\n*** End Patch"}, 0),
    ("apply_patch", {"command": "*** Add File: safe.txt\n*** Update File: also-safe.txt"}, 0),
    ("apply_patch", {"command": "*** Update File: safe.txt\n*** Move to: {root}/outside/new.txt"}, 2),
])
def test_codex_hook_event_dispatch(tmp_path, monkeypatch, capsys, name, inputs, code):
    import codex_hook

    root = tmp_path.as_posix()
    monkeypatch.setattr(codex_hook, "ROOT", root)
    put_data(root, protected_roots=[root + "/outside"])
    shutil.copyfile(os.path.join(ROOT, "forge", "caps.json"), root + "/forge/caps.json")
    tool_input = {k: v.replace("{root}", root) for k, v in inputs.items()} if inputs else inputs
    payload = {"tool_name": name, "tool_input": tool_input, "session_id": "fixture", "cwd": root}
    assert codex_hook.body(payload if name else None, "empty input") == code
    if code:
        assert "foreign_write: refused" in capsys.readouterr().err


# expected from: card B11 (B2 Delivers, block (5)): one line from worklist.py `line` on every source, absent with no tool;
# a failing tool is a line, never a crash; past the start budget the line says so
@pytest.mark.parametrize("stub,want", [
    ("print('work list: 2 open, architect: 1')", "work list: 2 open, architect: 1"),
    ("import sys; sys.stderr.write('boom'); sys.exit(3)", "work list: unknown -- boom"),
    ("print('other words')", "work list: unknown -- other words"), (None, None)])
def test_session_start_work_list_line(tmp_path, monkeypatch, stub, want):
    root = mkroot(tmp_path, ci=False)
    if stub:
        put(root + "/forge/tools/worklist.py", stub + chr(10))
    outs = [start(root, s)[1] for s in ("startup", "resume", "compact")]
    assert all((want in o) if want else ("work list" not in o) for o in outs)
    monkeypatch.setattr(sst, "spent", lambda: True)
    assert sst.work_text(root) == "work list: not collected: start budget"


def test_session_start_cut_order_work_list_before_checklist():  # card B11 block (5): open list, work list line, checklist, rows
    p = {"boot": "", "field": "", "hooks": "", "check": "CHECKLIST", "now": "n", "last": "l", "snap": "s", "open": "o",
         "work": "work list: 1", "git": "", "old": ("a", "a"), "wt": ("w", "w")}
    two, three = sst.render(p, 2), sst.render(p, 3)
    assert "[cut: work list: 1; python -B forge/tools/worklist.py list]" in two and "CHECKLIST" in two
    assert "[cut: checklist, 0 rows;" in three and "[cut: work list" in three


# t-9651: a cut marker keeps the count of what it cut and the one command that prints it whole; zero rows -> no marker
def test_cut_markers_count_and_command():
    p = {"boot": "", "field": "", "hooks": "", "check": "", "now": "n", "last": "l", "snap": "s", "open": "o", "open_n": (5, 3),
         "work": "work list: 7 open, architect: 2", "git": "", "old": ("a", "a"), "wt": ("w", "w")}
    out = sst.render(p, 2)
    assert "3 RESULT PENDING" in out and "5 open" in out and "journal.py open" in out
    assert "7 open" in out and "worklist.py list" in out
    assert all(len(x.encode()) <= 120 for x in out.splitlines() if "[cut" in x)
    assert "[cut" not in sst.render(dict(p, work=""), 0)  # nothing cut, and no work list: no marker
    assert "[cut: work" not in sst.render(dict(p, work=""), 2)
    door = "board answers on 2 cards (L-4, L-9): worklist.py view --for owner"  # t-11404ZSB D3
    out = sst.render(dict(p, work=p["work"] + "; " + door), 2)
    assert "on 2 cards" in out and "view --for owner" in out and all(len(x) <= 120 for x in out.splitlines() if "[cut" in x)


# t-9658: the `where to look` block stands on every source, never cut, <= 10 lines and 1000 B; the emitted text stays
# under CAP 9500 (margin under the harness's 10,000-character stdout cap); a cut list keeps its count-and-command marker
def test_where_to_look_block_never_cut(tmp_path):
    root = mkroot(tmp_path, ci=False)
    put(root + "/forge/BOOT.md", "B" * 4096)
    put(root + "/forge/carriers.json", json.dumps([{"what goes there": "w" * 100, "carrier": "c"}] * 30))
    jl(root, *[("t" * 120 + str(i), "dispatch") for i in range(10)])
    assert sst.CAP == 9500 and 0 < len(sst.WHERE.encode()) <= 1000 and len(sst.WHERE.splitlines()) <= 10
    for source in ("startup", "resume", "clear", "compact"):
        assert sst.WHERE in start(root, source)[1]
    p = {"boot": "", "field": "re-read now", "hooks": "", "check": "C", "now": "n", "last": "l", "snap": "s", "open": "o" * 9600,
         "open_n": (4, 1), "work": "work list: 3", "git": "", "old": ("a", "a"), "wt": ("w", "w")}
    out = sst.fit(p)
    assert sst.WHERE in out and "[cut: open list: 4 open, 1 RESULT PENDING; python -B forge/tools/journal.py open]" in out
    assert sst.emitted(out) <= 9500 and out.endswith("re-read now")


# expected from: card B17 (e) and K7 (light sweep), t-1973 F2-F5, F12; each row names its edge
def swtree(tmp_path, mutate=None):
    """A repository whose worktree `done` is closed in the journal and merged; mutate(root, wt) breaks one condition."""
    root = mkrepo(tmp_path / "r")
    commit(root, "a", {".gitignore": "junk\n"})
    wt = str(tmp_path / "done")
    git(root, "worktree", "add", "-q", wt, "-b", "w/done")
    jl(root, ("done", "dispatch"), ("done", "accept"))
    if mutate:
        mutate(root, wt)
    sys.path.insert(0, os.path.join(ROOT, "forge", "tools"))
    import journal as J
    sst.compose  # noqa: B018 -- the hook module is loaded; compose imports journal the same way
    return root, wt, J, lambda: sst.view_of(J, root)


def sweep(root, view, source="startup", reread=None):
    return sst.worktrees_text(root, source, sst.worktree_blocks(root), view(), reread or view)[0]


def test_sweep_removes_only_what_git_and_the_journal_agree_on(tmp_path):
    # L-50 (t-2134 N2 sibling): under status.showUntrackedFiles=no the ignored count still reads git's real list
    root, wt, J, view = swtree(tmp_path, lambda r, w: (git(r, "config", "status.showUntrackedFiles", "no"),
        git(w, "worktree", "add", "-q", "--detach", "junk"), shutil.rmtree(w + "/junk"), put(w + "/junk", "x")))  # still in git's list, its folder gone
    out = sweep(root, view)
    assert "(w/done) (1 ignored paths deleted)" in out and "- removed: " in out
    assert not os.path.exists(wt) and "w/done" not in git(root, "branch", "--list")[1]


@pytest.mark.parametrize("name,mutate,want", [
    ("open", lambda r, w: jl(r, ("done", "dispatch")), "task open"),
    ("ahead", lambda r, w: commit(w, "b"), "branch not in main"),
    ("dirty", lambda r, w: put(w + "/u.txt", "x"), "uncommitted paths or locked (git refused:"),
    ("dirty-uno", lambda r, w: (git(r, "config", "status.showUntrackedFiles", "no"), put(w + "/u.txt", "x")),
     "uncommitted paths or locked (git refused:"),  # L-50: the config never turns an untracked path into a silent removal
    ("locked", lambda r, w: git(r, "worktree", "lock", w), "uncommitted paths or locked (git refused:"),
    ("nested", lambda r, w: git(w, "worktree", "add", "-q", "--detach", "junk"), "another worktree stands in it: "),  # t-11605ZSB N1
    ("gone", lambda r, w: shutil.rmtree(w), "folder gone -- run git worktree prune by hand")])
def test_sweep_keeps(tmp_path, name, mutate, want):
    root, wt, J, view = swtree(tmp_path, mutate)
    assert "(w/done) -- " + want in sweep(root, view) and "[w/done]" in git(root, "worktree", "list")[1]


def test_sweep_edges(tmp_path, monkeypatch):
    root, wt, J, view = swtree(tmp_path)
    assert "(w/done) -- state unknown: no journal" in sweep(root, lambda: ([], "unknown", []))  # unreadable journal: kept
    good = open(root + "/logs/journal/s.jsonl", encoding="utf-8").read()
    put(root + "/logs/journal/s.jsonl", good + "{bad\n")  # K7, t-2124 F2: one broken line = incomplete, every worktree kept
    assert "(w/done) -- state unknown: journal incomplete" in sweep(root, view) and os.path.isdir(wt)
    put(root + "/logs/journal/s.jsonl", good)
    with monkeypatch.context() as mp:
        mp.setattr(J, "nested_tree", lambda r, p, t, real=J.nested_tree: real(r + "/absent", p, t))  # the second read of the list fails
        assert "(w/done) -- the worktrees were not read: " in sweep(root, view) and os.path.isdir(wt)
    assert "-- changed since read: task open" in sweep(root, view, reread=lambda: ([], "ok", ["done"]))  # a dispatch in between
    assert "-- removable (not swept: resume)" in sweep(root, view, "resume") and os.path.isdir(wt)
    assert "worktrees: not swept -- this session runs in a linked worktree" in sst.worktrees_text(
        wt, "startup", sst.worktree_blocks(root), view(), view)[0] and os.path.isdir(wt)
    common = git(root, "rev-parse", "--path-format=absolute", "--git-common-dir")[1].strip()
    held = J.take_lock(common + "/forge-sweep.lock")  # a second session sweeping now
    asked, real_take = [], J.take_lock
    monkeypatch.setattr(J, "take_lock", lambda p, wait_s=None: asked.append(wait_s) or real_take(p, wait_s))  # spy
    assert held is not None and "worktrees: swept by another session now" in sweep(root, view) and os.path.isdir(wt)
    # t-2127 F6 / L-48: a lock held by another session is not waited for: the call asks wait_s=0 (the default waits LOCK_WAIT_S, 10 s); no wall-clock bound
    assert asked == [0]
    monkeypatch.setattr(J, "take_lock", real_take)
    J.release_lock(held)
    blocks, real = sst.worktree_blocks(root), sst.git_out
    monkeypatch.setattr(sst, "git_out", lambda r, *a: (None, "git exit 128") if a[0] == "rev-parse" else real(r, *a))
    assert "worktrees: not swept -- git exit 128" in sst.worktrees_text(root, "startup", blocks, view(), view)[0]  # F6: not "another session"
    monkeypatch.setattr(sst, "git_out", real)
    clock = [1.001]
    monkeypatch.setattr(sst, "CLOCK", lambda: clock[0])
    monkeypatch.setattr(sst, "T0", 0.0)
    monkeypatch.setattr(sst, "START_BUDGET_S", 2)
    monkeypatch.setattr(sst, "GIT_WAIT_S", 1)
    out = sweep(root, view)  # BEYOND: 1.001 + 1 > 2
    assert "worktrees: 1 not swept -- start budget" in out and "removable (not swept: start budget)" in out and os.path.isdir(wt)
    clock[0] = 1.0
    assert "- removed: " in sweep(root, view) and not os.path.exists(wt)  # AT: 1.0 + 1 <= 2
    # t-2135 R3: git's multi-line stderr keeps block 8 one line, its first line
    assert sst.worktrees_text(root, "startup", (None, "fatal: one\nhint: two"), None, None) == ("worktrees: ? -- fatal: one",) * 2
    # t-2135 R5 (L-50): the sweep asks the one rule; the main repo under its 8.3 name is swept, an unknown is told, never swept
    buf = ctypes.create_unicode_buffer(600)
    short = buf.value if os.name == "nt" and ctypes.windll.kernel32.GetShortPathNameW(root, buf, 600) else ""
    if os.path.normcase(os.path.normpath(short)) in ("", os.path.normcase(os.path.normpath(root))):  # 8.3 names off here
        short = root + "-alias"
        monkeypatch.setattr(J, "linked_worktree", lambda r, t=30: ("main", ""))
    assert sst.can_sweep(short, "startup") == (True, "")
    monkeypatch.setattr(J, "linked_worktree", lambda r, t=30: ("unknown", "fatal: boom"))
    assert sst.can_sweep(root, "startup") == (False, "worktrees: not swept -- not judged: fatal: boom")


# expected from: card B17 (a) limits and (b) run_steps, K1-K3; wl-21 reminder
def test_limits_defaults_and_note(tmp_path):
    good = {k: 3 for k in hio.io.DEFAULTS}
    put(str(tmp_path / "g.json"), json.dumps(good))
    assert hio.io.limits(str(tmp_path / "g.json")) == (good, "")
    put(str(tmp_path / "b.json"), json.dumps({"rows_max": 0, "stdin_max_bytes": "x", "start_budget_s": 9}))
    got, note = hio.io.limits(str(tmp_path / "b.json"))
    assert note == "limits.json missing: defaults" and got == {**hio.io.DEFAULTS, "start_budget_s": 9}
    assert hio.io.limits(str(tmp_path / "none.json")) == (hio.io.DEFAULTS, "limits.json missing: defaults")
    assert hio.io.limits() == (hio.io.DEFAULTS, "") and len(hio.io.DEFAULTS) == 8  # the shipped file holds the eight defaults
    put(str(tmp_path / "o.json"), json.dumps({k: 3 for k in hio.io.DEFAULTS if not k.startswith("hung")}))  # K10: an old file lacks the two keys
    got, note = hio.io.limits(str(tmp_path / "o.json"))
    assert note == "limits.json missing: defaults" and (got["hung_after_s"], got["hung_check_period_s"]) == (3600, 420)


def test_write_output_deadline():
    class Stuck:
        buffer = type("B", (), {"write": lambda self, d: time.sleep(5), "flush": lambda self: None})()
        flush = lambda self: None  # noqa: E731
    assert hio.io.write_output("x", 0.2, Stuck()) is False


def test_stuck_stdout_ends_the_hook_at_once(tmp_path):
    """Card B17 (a): a stdout nobody reads ends session_start with exit 0 within the deadline, not at a hang."""
    child = ("import sys;sys.path.insert(0,%r);import session_start as s\n"
             "w=s.HIO.write_output;s.HIO.write_output=lambda t:w(t,deadline_s=1)\n"
             "s.compose=lambda *a:'x'*1000000;sys.exit(s.body({'source':'startup'},'',%r))" % (HOOKS, str(tmp_path)))
    r = subprocess.Popen([sys.executable, "-B", "-c", child], stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)  # never read
    try:
        assert r.wait(timeout=60) == 0  # a hang guard, not a speed bound (L-48): a hang is forever
    finally:
        r.kill()
        r.stdout.close()


def py(code):
    return [sys.executable, "-B", "-c", code]


def test_run_steps_order_code_and_names():
    ok, echo = py("pass"), py("import sys;print(sys.stdin.read().strip(), sys.argv[1:]);sys.exit(3)")
    code, lines = hio.io.run_steps([("a", ok, "refuse", 20), ("b", echo, "refuse", 20),
                                    ("c", py("print('c ran')"), "refuse", 20)], "L1", ["origin", "u"])
    assert code == 3 and lines[0] == "L1 ['origin', 'u']" and not any("c ran" in x for x in lines)  # stdin + argv; stop at first
    assert hio.io.run_steps([("a", ok, "refuse", 20), ("w", py("print('WARN: x')"), "warn", 20)], "", []) == \
        (0, ["WARN: x", "gates: ok (2 checks)"])
    assert hio.io.run_steps([("a", ok, "refuse", 20), ("w", ["no-such-exe-zz"], "warn", 20)], "", [])[1][-1] == \
        "gates: ok (1 checks, w did not run)"
    rs = [hio.io.run_steps([("r", a, "refuse", t)], "", []) for a, t in ((["no-such-exe-zz"], 20), (py("import time;time.sleep(5)"), 0.3),
          (py("import sys;sys.exit(3)"), 20), (py("import sys;print('x');print('door: own');sys.exit(1)"), 20),
          (py("raise SystemExit('Traceback: boom')"), 20), (py("import sys;print('door: mid');print('after');sys.exit(1)"), 20),
          (py("import sys;print('t');print('  door: d');sys.exit(1)"), 20))]
    # crash, timeout, silent, own door last (unchanged), a traceback with no door, a door in the middle (the last line decides),
    # an indented door (t-9123 N5: no line starts `door:`, so the hook's door line is added)
    assert [(c, ls[-1], "\n".join(ls).count("door:")) for c, ls in rs] == [(1, HOOK_DOOR, 1), (1, HOOK_DOOR, 1), (3, HOOK_DOOR, 1),
                                                                          (1, "x\ndoor: own", 1), (1, HOOK_DOOR, 1), (1, HOOK_DOOR, 2),
                                                                          (1, HOOK_DOOR, 2)]
    assert hio.io.run_steps([("w", py("import sys;sys.exit(9)"), "warn", 20)], "", [])[0] == 0  # a warn never changes the code
    assert hio.io.run_steps([("w", py("print('WARN: ok')"), "warn", 20)], "", []) == (0, ["gates: ok (1 checks)"])  # F7 i
    assert hio.io.run_steps([("w", py("import sys;print('Traceback');sys.exit(1)"), "warn", 20)], "", []) == \
        (0, ["Traceback", "gates: ok (0 checks, w did not run)"])  # F7 ii: a failing warn step with no WARN line is named, never a pass
    assert hio.io.run_steps([("w", py("import sys;sys.exit(1)"), "warn", 20)], "", [])[1] == \
        ["w exited 1", "gates: ok (0 checks, w did not run)"]  # N2: no blank line for a silent failure
    assert [hio.io.run_steps([("r", py("import sys;sys.exit(3)"), k, 20)], "", [])[0] for k in ("Refuse", "")] == [3, 3]  # t-2127 N1


def test_reset_survives_a_reader_holding_the_file(tmp_path, monkeypatch):
    """t-2032 N4: on Windows os.replace loses to a reader; the mark is still cleared and no temporary file stays (F3: one writer)."""
    root, tp = fx(tmp_path)
    call(root, tp, "Bash", agent=None, command="ls")
    real, fails = os.replace, [1, 2]

    def flaky(a, b):
        if fails:
            fails.pop()
            raise PermissionError("held")
        return real(a, b)
    monkeypatch.setattr(os, "replace", flaky)
    sst.reset_coordinator_mark(root, {"session_id": "s1"}, "compact")
    assert "coord_told" not in open(root + "/logs/budget/main-s1.json").read() and os.listdir(root + "/logs/budget") == ["main-s1.json"]


def test_coordinator_reminder_once_and_reset(tmp_path):
    root, tp = fx(tmp_path)
    jr = "python -B forge/tools/journal.py --event dispatch --task t-1"
    seen = lambda c: "reminder: forge/COORDINATOR.md" in c  # noqa: E731
    assert not seen("".join(call(root, tp, "Read", agent=None, file_path=p)[1] for p in ("x/forge/BOOT.md", "x/forge/project/COORDINATOR.md", "x/forge/specs/n9-coordinator.md")))
    assert not seen(call(root, tp, "Grep", agent=None)[1])
    def ask(c):
        return seen(call(root, tp, "Bash", agent=None, command=c)[1])
    # expected from: spec 30.12.2026 F4: the first other shell call once, every act each time, until the Read
    assert [ask(c) for c in ("$J x", "ls", 7, jr, jr, "git -C x commit", "cd y && git commit -m z")] == [True, False, False] + [True] * 4
    assert seen(call(root, tp, "Agent", agent=None)[1])
    sst.reset_coordinator_mark(root, {"session_id": "s1"}, "resume")  # only compact and clear forget
    assert not ask("ls")
    sst.reset_coordinator_mark(root, {"session_id": "s1"}, "compact")
    assert "COORDINATOR.md" not in call(root, tp, "Read", agent=None, file_path="x/forge/COORDINATOR.md")[1]  # read first: never reminded
    assert not seen(call(root, tp, "Bash", agent=None, command=jr)[1])
    sst.reset_coordinator_mark(root, {"session_id": "s1"}, "clear")
    assert seen(call(root, tp, "Agent", agent=None, prompt="x")[1])  # a dispatch with no shell call
    sst.reset_coordinator_mark(root, {"session_id": "s1"}, "compact")
    assert seen(call(root, tp, "Task", agent=None)[1])
    assert not seen(call(root, tp, "Bash", agent="a1", command=jr)[1])  # a worker is never reminded
    # expected from: verdict 20261230-n1-batch-review.md finding 2: a mention or a write is no read, a shell print of the page is
    assert ask("grep -n x forge/COORDINATOR.md; " + jr) and ask("cat a > forge/COORDINATOR.md; " + jr)
    for c in ("cat forge/COORDINATOR.md | wc -c", "cat forge/COORDINATOR.md > x", "sed -n 27p forge/COORDINATOR.md",
              "git commit -m 'a; type of forge/COORDINATOR.md'", "cat > f <<E\ncat forge/COORDINATOR.md\nE"):
        ask(c)
        assert ask(jr), c
    # expected from: verdict 20261230-n1-batch-rereview-2.md finding E: the host may cut the print, so it is said once
    out = call(root, tp, "Bash", agent=None, command="cd x && sed -n 1,149p forge/COORDINATOR.md")[1]
    assert "can be cut by the host" in out and not seen(out) and not ask(jr)


# expected from: spec 20261224-rules-round-statements "Node A, fix round 1", its edges paragraph
NEW_CMD = "python -B forge/tools/dispatch.py new --role x > f 2>&1; grep ^task f"
RULE_HEAD = "rule of this move -- forge/COORDINATOR.md, Dispatch form:"


@pytest.mark.parametrize("cmd,agent,told", [
    (NEW_CMD, None, True), ("python -B forge/tools/dispatch.py --root . new", None, True), (NEW_CMD, "a1", False),
    ('D="python -B forge/tools/dispatch.py new --dod \'x\'"\nfor r in a b; do $D --role $r > f; done', None, True),  # t-10923EVD N1
    ("D=forge/tools/dispatch.py; python ${D} new", None, True), ("py -3 forge/tools/dispatch.py new", None, True),
    ('D="forge/tools/dispatch.py"; grep new $D', None, False),
    ('T=forge/tools/dispatch.py; D="python -B $T new"; $D --role x', None, True),  # t-10924EVD F1
    ('D="$D$D dispatch.py new"\n' * 24 + "$D", None, False),
    ("python -B forge/tools/dispatch.py check f", None, False), ("python -B forge/tools/dispatch.py context --owns new", None, False),
    ("python -B forge/tools/dispatch.py form", None, False), ("cat forge/tools/dispatch.py", None, False),
    ('grep "dispatch.py new" forge/BOOT.md', None, False)])
def test_form_comes_with_dispatch_new(tmp_path, cmd, agent, told):
    root, tp = fx(tmp_path)
    put(root + "/forge/COORDINATOR.md", "## A\n## Dispatch form\n- rule one\n")
    out = call(root, tp, "Bash", agent=agent, command=cmd)[1]
    assert (RULE_HEAD in out, "- rule one" in out) == (told, told)


# expected from: spec 20261230-notes-into-rules section 2 (row F32) and its edges: main alone, a wait that holds the chat
@pytest.mark.parametrize("tool,cmd,more,told", [  # `more`: payload keys; they stand in tool_input too, where only run_in_background is read
    ("Bash", "while true\ndo sleep 30\ndone", {}, True), ("Bash", "while true\ndo sleep 30\ndone", {"agent_id": "a1"}, False),
    ("Bash", "gh pr checks 4 --watch", {}, True), ("Bash", "gh pr checks 4 --watch", {"run_in_background": True}, False),
    ("PowerShell", "Start-Sleep -Seconds 120", {}, True), ("Bash", "sleep 60", {}, True), ("Bash", "sleep 59", {}, False),
    ("Bash", "sleep 90", {"forge_host": "codex"}, False), ("Bash", NEW_CMD + "; sleep 90", {}, False),
    ("Bash", "cat > n <<E\nsleep 90\nE", {}, False),
    # expected from: L-759EIN's edges: told "long" from a declared 590000 ms in the foreground, never beside the wait line
    ("Bash", "ls", {"timeout": 590000}, "long"), ("PowerShell", "ls", {"timeout": 589999}, False),
    ("Bash", "ls", {"timeout": 600000, "run_in_background": True}, False), ("Bash", "ls", {"timeout": "600000"}, False),
    ("Bash", "ls", {"timeout": 600000, "forge_host": "codex"}, False), ("Bash", "ls", {"timeout": 600000, "agent_id": "a1"}, False),
    ("Bash", NEW_CMD, {"timeout": 600000}, False), ("Bash", "sleep 90", {"timeout": 600000}, True)])
def test_a_foreground_wait_is_told(tmp_path, tool, cmd, more, told):
    root, tp = fx(tmp_path)
    p = {"session_id": "s1", "transcript_path": tp, "cwd": root, "tool_name": tool, "tool_input": {"command": cmd, **more}, **more}
    out = hook("budget.py", ["--root", root], root, json.dumps(p).encode())[1]
    assert ("foreground wait: the owner cannot talk to you" in out, "long foreground call" in out) == (told is True, told == "long")
    if told == "long":  # expected from: verdict 20261231-hook-signature-and-long-call F1: the hint comes after the call
        import budget
        assert "Next time" in out and budget.LONG_SAID in out and len(budget.LONG_SAID) <= 200


def test_a_foreground_hint_fault_keeps_the_other_lines(tmp_path, monkeypatch):  # expected from: L-759EIN's edges, a fault
    import budget
    root, tp = fx(tmp_path)
    monkeypatch.setattr(budget, "WAITS", None)
    p = {"session_id": "s1", "transcript_path": tp, "cwd": root, "tool_name": "Bash", "tool_input": {"command": "ls", "timeout": 600000}}
    code, err, info = budget.evaluate(p, root)
    assert (code, err, budget.REMIND in info) == (0, "", True)
    assert "coord_told" in budget.state_of(budget.sidecar(root, "main-s1"))["said"]


def test_form_survives_an_exit_while_dispatch_loads(tmp_path, monkeypatch):  # expected from: t-10924EVD F2
    import budget
    monkeypatch.setattr(budget.HIO, "tool_module", lambda name: sys.exit(2))
    st = {"said": []}
    assert (budget.form_line(st, {"tool_name": "Bash", "tool_input": {"command": NEW_CMD}}, str(tmp_path)), st["said"]) == ([], [])


def test_form_comes_without_caps_or_state(tmp_path):  # expected from: t-10923EVD N3
    root, tp = fx(tmp_path)
    put(root + "/forge/COORDINATOR.md", "## Dispatch form\n- rule one\n")
    put(root + "/logs/budget/main-s1.json", "{broken")
    assert "- rule one" in call(root, tp, "Bash", agent=None, command=NEW_CMD)[1]
    os.remove(root + "/logs/budget/main-s1.json")
    os.remove(root + "/forge/caps.json")
    assert "- rule one" in call(root, tp, "Bash", agent=None, command=NEW_CMD)[1]
    assert "- rule one" not in call(root, tp, "Bash", agent="a1", command=NEW_CMD)[1]


def test_form_once_a_session_beside_a_cap_warning(tmp_path):
    root, tp = fx(tmp_path)
    get = lambda: call(root, tp, "Bash", agent=None, command=NEW_CMD)[1]
    assert "rule not printed: forge/COORDINATOR.md absent" in get()  # no mark: the page that comes later is still shown
    shutil.copy(os.path.join(ROOT, "forge", "COORDINATOR.md"), root + "/forge/COORDINATOR.md")
    put(tp, json.dumps({"type": "assistant", "message": {"id": "m", "model": "claude-x", "usage": {"input_tokens": 300000}}}) + "\n")
    out = get()
    context = json.loads(out[out.index("{"):])["hookSpecificOutput"]["additionalContext"]
    assert RULE_HEAD in context and "tokens 300000 of 300000" in context and len(context.encode()) < 9500
    assert RULE_HEAD not in get()
    sst.reset_coordinator_mark(root, {"session_id": "s1"}, "compact")
    assert RULE_HEAD in get()


# expected from: card B17 (f) keys K1-K11 of forge/specs/20261201-w211-hung-process-draft.md and its N0 amendment: the forms
# are the two measured call forms of Claude Code on Windows, redacted; time and the process list are patched, os.name is nt.
NOW = 1_000_000.0
SESS = r"C:\Users\u\AppData\Local\Claude-Data\claude-code\2.1\x\claude.exe --output-format stream-json"
BASH = r'"C:\Program Files\Git\bin\bash.exe" -c "source /c/Users/u/.claude/s.sh 2>/dev/null || true && export FORGE_SESSION=x' + "\n" + r'export A=1 && eval ' + "'%s'" + \
    r' < /dev/null && pwd -P >| /c/Users/u/cwd"'
CMDF = r'C:\Windows\System32\cmd.exe /d /s /c ""C:\Windows\System32\chcp.com" 65001 >nul & "C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -Command "x"'


CODEX_CALL = r'"C:\Program Files\WindowsApps\OpenAI.CodexPrimaryRuntime\native\powershell\pwsh.exe" -Command "try { [Console]::OutputEncoding=[System.Text' + \
    ".Encoding]::UTF8 } catch {}\n# a note\n& {\n    if ($a) { return }\n    if ($b) {\n        $c = 1\n    }\n}\n%s\""


def wrap(pid, ppid, age, inner="x"):
    return (pid, ppid, NOW - age, BASH % inner)


def hung_world(*extra, skip=(), sess=SESS):
    base = [(90, 1, NOW - 90000, "explorer.exe"), (100, 90, NOW - 20000, sess), (400, 100, NOW - 1, BASH % "hook"),
            (500, 400, NOW - 1, "python.exe C:/r/forge/hooks/budget.py")]
    return [r for r in base if r[0] not in skip] + list(extra)


def hung(tmp_path, monkeypatch, rows, seed=None, payload=None, caps=True, os_name="nt", pl=None, agent=None, raw=None):
    import budget
    root = str(tmp_path)
    sp = root + "/logs/budget/%s.json" % (agent or "main-s1")
    if caps:
        os.makedirs(root + "/forge", exist_ok=True)
        shutil.copy(os.path.join(ROOT, "forge", "caps.json"), root + "/forge/caps.json")
    elif os.path.exists(root + "/forge/caps.json"):
        os.remove(root + "/forge/caps.json")
    put(sp, raw or json.dumps({**budget.fresh(), "t0": NOW - 5, "hung_at": NOW - 1000, **({"role": "builder"} if agent else {}), **(seed or {})}))
    calls = []
    monkeypatch.setattr(budget.time, "time", lambda: NOW)
    monkeypatch.setattr(budget.os, "name", os_name)
    monkeypatch.setattr(budget.os, "getpid", lambda: 500)
    monkeypatch.setattr(budget.HIO, "process_list", pl or (lambda n, t: calls.append(1) or (rows, 0, "")))
    out = budget.evaluate({"session_id": "s1", **({"agent_id": agent} if agent else {}), **(payload or {})}, root)
    return "\n".join(out[2]), json.load(open(sp, encoding="utf-8")) if not raw else None, calls


def orphan_line(text):
    return ([x for x in text.splitlines() if x.startswith("orphan calls")] or [""])[0]


def test_hung_the_case_and_its_edge(tmp_path, monkeypatch):  # K1, K2: the case; AT hung_after_s is not listed, +1 s is
    rows = hung_world(wrap(201, 100, 3601, "python feed.py | cat"), (202, 201, NOW - 3600, "cat"), wrap(221, 100, 5000, "python -m pytest forge/tests"),
                 (222, 221, NOW - 4999, "python -m pytest forge/tests"))
    text = hung(tmp_path, monkeypatch, rows)[0]
    assert "hung?: 2 tool calls of session 100 older than 3600 s: 221@" in text
    assert " 1h23m - python -m pytest forge/tests > 222 python -m pytest forge/tests; 201@" in text
    assert " 1h00m stdin python feed.py | cat > 202 cat -- check pid, start and command, then stop by pid or leave it (the Lead)" in text
    assert "hung?" not in hung(tmp_path, monkeypatch, hung_world(wrap(201, 100, 3600)))[0]


def test_hung_ownership_and_orphans(tmp_path, monkeypatch):  # K3: only this session's children are listed
    rows = hung_world(wrap(201, 100, 3601), wrap(221, 100, 5000), wrap(270, 100, 4000), (231, 100, NOW - 19000, "node mcp-server.js"),
                 (700, 90, NOW - 30000, SESS), wrap(241, 700, 4000), wrap(251, 100, 25000), wrap(261, 999, 8000))
    text, st, _ = hung(tmp_path, monkeypatch, rows)
    line = orphan_line(text)
    assert "hung?: 3 tool calls" in text and line.index("251@") < line.index("261@") and "241@" not in text and "231@" not in text
    assert "hung_orphans:100@980000" in st["said"] and not orphan_line(hung(tmp_path, monkeypatch, rows, seed={"said": st["said"]})[0])
    new = hung_world(skip=(100, 400)) + [(101, 90, NOW - 50, SESS), (400, 101, NOW - 1, BASH % "hook")] + rows[4:]  # RESTART: new session process
    five = hung(tmp_path, monkeypatch, new, seed={"said": []})[0]
    line = orphan_line(five)
    assert "hung?" not in five and " more" not in line and [line.index("%d@" % p) for p in (251, 261, 221, 270, 201)] == sorted(
        line.index("%d@" % p) for p in (251, 261, 221, 270, 201))
    line = orphan_line(hung(tmp_path, monkeypatch, new + [wrap(299, 100, 3700)], seed={"said": []})[0])
    assert " and 1 more -- as" in line and "201@" not in line


def test_hung_period_claim_and_no_lost_update(tmp_path, monkeypatch):  # K8: brief "a sampling period"; the claim rides the one save
    rows = hung_world(wrap(201, 100, 3601))
    for at, listed in ((None, 0), (NOW - 419.999, 0), (NOW - 420, 1), (NOW + 5, 1)):
        text, st, calls = hung(tmp_path, monkeypatch, rows, seed={"hung_at": at})
        assert (len(calls), "hung?" in text) == (listed, bool(listed)) and st["hung_at"] == (at if at and not listed else NOW)
    sp = str(tmp_path) + "/logs/budget/main-s1.json"

    def pl(n, t):  # another call saved meanwhile: the claim is already on disk, and its field must survive the mark
        mine = json.load(open(sp, encoding="utf-8"))
        assert mine["hung_at"] == NOW
        put(sp, json.dumps({**mine, "level_tokens": 7}))
        return rows, 0, ""
    st = hung(tmp_path, monkeypatch, rows, pl=pl)[1]
    assert st["level_tokens"] == 7 and any(x.startswith("hung_orphans:100@") for x in st["said"])


def boom(n, t):
    raise AssertionError("listed")


def test_hung_unknown_is_a_line_at_every_due_check(tmp_path, monkeypatch):  # K5, K7: AR-27/AR-28, no host row is `?`, no listing
    for _ in range(2):
        assert "hung check: ? (process list slower than 5 s)" in hung(tmp_path, monkeypatch, [], pl=lambda n, t: (None, 0, "process list slower than 5 s"))[0]
    assert "? (no session process among the hook's ancestors)" in hung(tmp_path, monkeypatch, hung_world(skip=(100,)))[0]
    for kw, why in (({"payload": {"forge_host": "other"}}, "no process row for other on nt"), ({"os_name": "posix", "payload": {"forge_host": "codex"}}, "no process row for codex on posix"),
                    ({"payload": {"forge_host": ["x"]}}, "forge_host not a string: list")):
        text = hung(tmp_path, monkeypatch, [], pl=boom, **kw)[0]
        assert "hung check: ? (%s)" % why in text and "tokens unmeasured" in text and "budget not checked" not in text
    text = hung(tmp_path, monkeypatch, [], pl=lambda n, t: 1 / 0)[0]
    assert "hung check: ? (own error: ZeroDivisionError(" in text and "tokens unmeasured" in text


PSX = "/bin/bash -c source /root/.claude/shell-snapshots/s.sh 2>/dev/null || true && eval '%s' < /dev/null && pwd -P >| /tmp/cwd"


def test_hung_posix_row(tmp_path, monkeypatch):  # t-9713 (c): a ps listing of a Linux host: a stuck stdin cat found, a fresh one and a stranger not
    rows = [(1, 0, NOW - 90000, "/init"), (136, 1, NOW - 20000, "/opt/claude-code/bin/claude --preload x.sock"),
            (400, 136, NOW - 1, PSX % "hook"), (500, 400, NOW - 1, "python budget.py"),
            (201, 136, NOW - 4000, PSX % "python feed.py | cat"), (202, 201, NOW - 4000, "cat"),
            (203, 136, NOW - 10, PSX % "fresh"), (300, 1, NOW - 9000, "/usr/bin/python3 -m http.server")]
    text = hung(tmp_path, monkeypatch, rows, os_name="posix")[0]
    assert "hung?: 1 tool calls of session 136" in text and "201@" in text and "stdin python feed.py | cat > 202 cat" in text
    assert "203@" not in text and "http.server" not in text and "hung check: ?" not in text


def test_hung_compaction_forgets_the_marks(tmp_path):  # K11: F2; `<name>:` is the only prefix that matches
    import budget
    sp = str(tmp_path) + "/logs/budget/main-s1.json"
    said = ["unmeasured", "nousage", "hung_orphans:100@9", "coord_read", "hung_orphansX", "other"]
    put(sp, json.dumps({**budget.fresh(), "t0": 1, "said": said}))
    sst.reset_coordinator_mark(str(tmp_path), {"session_id": "s1"}, "resume")
    assert json.load(open(sp, encoding="utf-8"))["said"] == said
    sst.reset_coordinator_mark(str(tmp_path), {"session_id": "s1"}, "clear")
    assert json.load(open(sp, encoding="utf-8"))["said"] == ["hung_orphansX", "other"]
    os.remove(sp)
    budget.said_edit(sp, lambda s: s + ["x"])  # a vanished sidecar is never recreated
    assert not os.path.exists(sp)


@pytest.mark.parametrize("inner,kid,shape", [("cat", None, "stdin"), ("cat notes.txt", None, "-"), ("sleep 900", None, "sleep"),
                                             ("while true; do sleep 5; done", None, "wait-loop"), ("Start-Sleep 5", None, "sleep"),
                                             ("x", "sleep 900", "sleep"), ("x", "sort", "stdin")])
def test_hung_shape_hint(tmp_path, monkeypatch, inner, kid, shape):  # K4, N0 amendment 2: a hint read from kids and inner command
    text = hung(tmp_path, monkeypatch, hung_world(wrap(201, 100, 3601, inner), *([(202, 201, NOW - 3000, kid)] if kid else [])))[0]
    assert " 1h00m %s " % shape in text


def test_hung_hook_wrapper_never_and_powershell_form(tmp_path, monkeypatch):  # K4 + N0 amendment 1: the cmd.exe form is the PowerShell call's wrapper
    rows = hung_world(skip=(400,)) + [(400, 100, NOW - 4000, BASH % "hook"), (281, 100, NOW - 4000, CMDF), (282, 281, NOW - 3999, "powershell.exe -NoProfile")]
    text = hung(tmp_path, monkeypatch, rows)[0]
    assert "hung?: 1 tool calls" in text and "281@" in text and " - cmd.exe > 282 powershell.exe" in text and "> 282 powershell.exe -NoProfile" in text
    assert "400@" not in text and "500@" not in text


def test_hung_worker_lost_state_and_caps_missing(tmp_path, monkeypatch):  # K9: the card's scope
    assert hung(tmp_path, monkeypatch, [], pl=boom, agent="a1")[1]["hung_at"] == NOW - 1000  # a worker never lists nor claims
    assert "budget state unreadable" in hung(tmp_path, monkeypatch, [], pl=boom, raw="{")[0]
    text, st, calls = hung(tmp_path, monkeypatch, hung_world(wrap(201, 100, 3601)), caps=False)
    assert "caps missing" in text and "hung?" in text and st["hung_at"] == NOW and len(calls) == 1


def test_hung_caps_kids_and_long_command(tmp_path, monkeypatch):  # edges: a long command
    for n, more in ((5, False), (6, True)):
        assert (" and 1 more -- check" in hung(tmp_path, monkeypatch, hung_world(*[wrap(300 + i, 100, 3700 + i) for i in range(n)]))[0]) == more
        kids = [(600 + i, 201, NOW - 3000 + i, "k%d" % i) for i in range(n)]
        assert ("> +1 -- check" in hung(tmp_path, monkeypatch, hung_world(wrap(201, 100, 3601), *kids))[0]) == more
    text = hung(tmp_path, monkeypatch, hung_world(wrap(201, 100, 3601, "x" * 70000), wrap(202, 100, 3602, "a\x07b")))[0]
    assert "202@" in text and "a\\u0007b" in text and "bash.exe -c" in text and "x" * 65 not in text
    for ppid in (100, 999):  # F3: a matched inner is cut at 64 (64 whole, 65 and 200 cut), in the hung? line and the orphan line
        for n in (64, 65, 200):
            got = hung(tmp_path, monkeypatch, hung_world(wrap(201, ppid, 3601, "y" * n)))[0]
            assert "y" * 64 + " --" in got and "y" * 65 not in got
    assert " 1h00m - echo a\\u000aecho b -- check" in hung(tmp_path, monkeypatch, hung_world(wrap(203, 100, 3601, "echo a\necho b")))[0]  # F1
    bare = (204, 100, NOW - 3601, BASH.replace('bash.exe"', "bash.exe").replace('"C:', "C:", 1) % "echo c")  # r2 F7: the unquoted path of BASH_FORM
    assert " 1h00m - echo c -- check" in hung(tmp_path, monkeypatch, hung_world(bare))[0]


def test_hung_host_by_key(tmp_path, monkeypatch):  # K7: one road; the codex row keeps its own session pattern and transcript reader
    import budget
    app = r'"C:\Program Files\WindowsApps\OpenAI.Codex_1\app\resources\codex.exe"'
    cx = app + " -c features.code_mode_host=true app-server"
    get = lambda *rows, **kw: hung(tmp_path, monkeypatch, hung_world(*rows, sess=cx, **kw), payload={"forge_host": "codex"})[0]
    call = lambda pid, up, age, inner: (pid, up, NOW - age, CODEX_CALL % inner)
    mxc = lambda pid, up, age: (pid, up, NOW - age, app + r" --__codex-windows-mxc C:\Users\u\.codex")
    # expected from: L-63, the listing of 29.12.2026 (paths redacted): call <- launcher <- app-server; the hook's own pwsh is no call
    text = get(mxc(150, 100, 3602), call(201, 150, 3601, "Start-Sleep 900"), call(202, 100, 3700, "if (1) {\n}\necho b"),
               (203, 100, NOW - 9000, r'"C:\p\pwsh.exe" -NoProfile -Command "& python -B x.py"'))
    assert "hung?: 2 tool calls of any chat of the app process 100" in text and " 1h00m sleep Start-Sleep 900 -- check" in text and "echo b" in text
    assert "hung?" not in get(mxc(150, 100, 3602), call(201, 150, 3600, "x")) and "orphan calls" not in text
    gone = get(mxc(150, 999, 3602), call(201, 150, 3601, "Start-Sleep 900"))  # its app is gone, the launcher lives
    assert "hung?" not in gone and "201@" in orphan_line(gone)
    assert "hung?" not in hung(tmp_path, monkeypatch, hung_world(wrap(201, 100, 3601), sess=cx))[0]  # the claude row does not take codex.exe
    ev = {"type": "event_msg", "payload": {"type": "token_count", "info": {"last_token_usage": {"input_tokens": 300}, "total_token_usage": {"total_tokens": 700}}}}
    put(str(tmp_path / "r.jsonl"), json.dumps(ev) + "\n")
    text, st, _ = hung(tmp_path, monkeypatch, [], payload={"forge_host": "codex", "transcript_path": str(tmp_path / "r.jsonl")})
    assert st["ctx"] == 300 and "unmeasured" not in text
    assert open(budget.__file__, encoding="utf-8").read().count('"codex"') == 1


def test_process_list_takes_its_timeout(monkeypatch):  # K6: B17 (d) K6
    def slow(*a, **k):
        raise subprocess.TimeoutExpired("ps", 7)
    monkeypatch.setattr(hio.io.subprocess, "run", slow)
    assert hio.io.process_list(0, 7) == (None, 0, "process list slower than 7 s")


# expected from: card B14 rule 3 and keys K9, K12-K15 (t-1966 F1, F2): (a) dirty-tree refusals, (b) branch moves, (c) add/commit
# without paths; a linked worktree passes all; the target tree is the last -C, a cd subshell, else the input cwd
ROWS = [("git stash", "a"), ("git reset --hard", "a"), ("git checkout -- .", "a"), ("git checkout HEAD -- .", "a"), ("git restore forge/", "a"),
        ("git clean -fd", "a"), ("git stash list", 0), ("git stash show", 0), ("git restore --staged .", 0), ("git restore --staged --worktree .", "a"),
        ("git restore --staged -W .", "a"), ("git clean -nfd", 0),
        ("git clean --dry-run", 0), ("git restore -s HEAD -- a.py", 0), ("git checkout -- a.py", 0), ("git checkout a.py", 0),
        ("git switch side", "b"), ("git checkout side", "b"), ("git checkout -b y", "b"), ("git checkout --detach", "b"),
        ("git add -A", "c"), ("git add forge/", "c"), ("git add *.py", "c"), ("git add -u", "c"), ("git commit -m x", "c"),
        ("git commit -m x -- .", "c"), ("git commit -a -m x", "c"), ("git add a.py", 0), ("git commit -m x -- a.py", 0),
        ("git status", 0), ("echo hi", 0)]


@pytest.fixture(scope="module")
def mr(tmp_path_factory):
    r = mkrepo(tmp_path_factory.mktemp("main"))
    put(r + "/a.py", "x\n")
    put(r + "/forge/x.py", "x\n")
    git(r, "add", "-A")
    git(r, "commit", "-q", "-m", "base")
    git(r, "branch", "side")
    wt = str(tmp_path_factory.mktemp("wt")) + "/w"
    git(r, "worktree", "add", "-q", "-b", "w/t-1", wt)
    return r, wt


def verdict(cwd, cmd, tool="Bash"):
    got = fw.main_rule(pay(tool, cwd=cwd, command=cmd))
    return got[1] if got else 0


def test_main_checkout_rule(mr):
    r, wt = mr
    clean = [verdict(r, c) for c, _ in ROWS]
    assert clean == [0 if want == "a" else want for _, want in ROWS]  # a clean tree is never hindered by (a)
    for cwd in (r, wt):
        put(cwd + "/u.txt", "x\n")  # an untracked path makes a tree dirty
    assert [verdict(r, c) for c, _ in ROWS] == [want for _, want in ROWS]
    assert not any(verdict(wt, c) for c, _ in ROWS)  # the worktree is its builder's own: every form passes, dirty or not
    assert verdict(r, "git add -A", "PowerShell") == "c" and fw.main_rule(pay("Write", file_path="x")) is None
    # target tree: the last -C and a cd subshell beat the input cwd (K14)
    assert verdict(wt, "git -C %s stash" % r) == "a" and verdict(wt, "( cd %s && git clean -fd )" % r) == "a"
    assert verdict(r, "git -C %s stash" % wt) == 0 and verdict(wt, "git -C %s -C %s stash" % (r, wt)) == 0
    assert verdict(r, "(cd %s && ls); git add -A" % wt) == "c" and verdict(r, "cd %s; git stash" % wt) == 0
    git(r, "config", "status.showUntrackedFiles", "no")  # F1: a config value never turns the untracked u.txt into "clean"
    assert verdict(r, "git clean -fd") == "a"
    git(r, "config", "--unset", "status.showUntrackedFiles")
    os.remove(r + "/u.txt")


def scratch_clone(tmp_path, r):
    """A separate repository (its own toplevel) cloned from r, as a builder's clone under the session scratchpad."""
    c = str(tmp_path / "scratch-clone")
    run(["git", "clone", "-q", r, c], tmp_path)
    return c


def test_main_checkout_rule_scratch_clone(mr, tmp_path):  # L-78: git checkout / git -C in a clone that is not the main checkout
    r, wt = mr
    c = scratch_clone(tmp_path, r)
    got = lambda cwd, cmd: fw.main_rule(pay("Bash", cwd=cwd, command=cmd), r)  # noqa: E731 -- the hook passes its root
    assert got(c, "git checkout -b y") is None and got(r, "git -C %s checkout -b y2" % c) is None  # a clone: allowed, plain and by -C
    assert got(c, "git -C %s checkout side" % r)[1] == "b" and got(r, "git checkout side")[1] == "b"  # main: still refused
    assert got(wt, "git checkout side") is None and got(wt, "git -C %s checkout side" % r)[1] == "b"  # linked worktree: today's rules
    # expected from: forge/specs/20261228-hook-reads-a-variable-spec.md section 6, rows 1-6 and 8-10 (row 1: red before)
    s, sha, x = str(tmp_path), git(r, "rev-parse", "HEAD")[1].strip(), "git commit -qam x"
    os.makedirs(s + "/a b")
    for cwd, cmd, want in (
            (r, "S=%s; cd $S; git checkout -q %s" % (c, sha), 0), (c, "S=%s; cd $S && git checkout -b x" % r, "b"),
            (r, "S=%s; D=${S}/c; git -C $D commit -qam x" % s, 0), (r, "S=%s; S=$(pwd); cd $S; git switch x" % s, "b"),
            (r, "S=%s\nfor S in a b; do\ngit -C $S commit -qam x\ndone" % s, "c"),
            (r, "(S=%s); cd $S; git switch x" % s, "b"), (r, "S=%s git -C $S commit -qam x" % s, "c"),
            (r, "S=%s; git -C $SX commit -qam x" % s, "c"), (r, "S=%s; git -C ${S:-y} commit -qam x" % s, "c"),
            (r, "S=%s; if true; then S=%s; fi; cd $S; %s" % (s, r, x), "c"), (r, "S=%s; S=%s D=$S; cd $D; %s" % (s, r, x), "c"),
            (r, "S=%s; S=%s | cat; cd $S; %s" % (r, s, x), "c"), (r, "S=%s; S=`git rev-parse --show-toplevel`; cd $S; %s" % (s, x), "c"),
            (r, "S=%s; S=%s & cd $S; %s" % (r, s, x), "c"), (r, "S=%s; printf -vS %%s %s; cd $S; %s" % (s, r, x), "c"),
            (r, "S=%s; S=%s GIT_DIR=$S/.git GIT_WORK_TREE=$S %s" % (c, r, x), "c"),
            (r, "E=; git commit -qm x -- a.py $E", 0), (r, "S=%s; git --git-dir=$S/.git --work-tree=$S status; cd $S; %s" % (c, x), 0),
            (r, "S='%s/a b'; cd $S; %s" % (s, x), "c"), (r, "O='-C %s'; git $O commit -qam x" % c, 0)):
        assert (got(cwd, cmd) or (0, 0))[1] == want, cmd
    # expected from: dispatch t-9570 edges R1, R2, N1, N2, N3, T1 (bugs-1208b F2): the NAMED tree is judged, its branch and its dirt
    put(r + "/u.txt", "x\n")  # main dirty, the clone clean: a letter that reads the tree must read the named one
    m, n = "--git-dir=%s/.git --work-tree=%s" % (r, r), "--git-dir=%s/.git --work-tree=%s" % (c, c)
    out = str(tmp_path / "out")  # N3: a plain directory, no repository's checkout
    os.makedirs(out)
    put(str(tmp_path / "bad" / ".git"), "junk")
    try:
        for cwd, cmd, want in (
                (c, "git %s checkout -b q" % m, "b"), (c, "GIT_DIR=%s/.git GIT_WORK_TREE=%s git checkout -b q" % (r, r), "b"),
                (c, "git --git-dir %s/.git -C %s checkout -b q" % (r, c), "b"), (c, "git %s checkout side" % m, "b"),
                (c, "git %s stash" % m, "a"), (c, "git --git-dir %s/.git --work-tree %s reset --hard" % (r, r), "a"),
                (c, "cd %s && git %s clean -fd" % (c, m), "a"), (c, "git %s checkout -b z" % n, 0),
                (c, "GIT_WORK_TREE=%s git stash" % r, "a"), (c, "git --work-tree=%s clean -fd" % r, "a"),
                (wt, "git %s checkout -b q" % m, "b"), (c, "export GIT_DIR=%s/.git; git checkout -b q" % r, "b"),
                (wt, "git --work-tree=%s checkout HEAD -- ." % out, 0), (wt, "git --work-tree=%s add -A" % out, 0),
                (c, "git --work-tree=%s checkout HEAD -- ." % out, 0), (c, "git --git-dir=%s --work-tree=%s checkout -b x" % (out, out), 0),
                (c, "(export GIT_DIR=%s/.git); git checkout -b q" % r, 0),
                # N6: a work tree git cannot read, a letter that needs it: judged as main (a failure is not "no repository")
                (wt, "git --work-tree=%s add -A" % (tmp_path / "bad"), "c")):
            assert (got(cwd, cmd) or (0, 0))[1] == want, cmd
    finally:
        os.remove(r + "/u.txt")


# expected from: dispatch t-10994AQF E1-E5 (L-642XKW): an absent tree is judged by its nearest existing directory
def test_main_checkout_rule_tree_not_there(mr, tmp_path):
    r, c, p, ci = mr[0], scratch_clone(tmp_path, mr[0]), str(tmp_path / "plain"), "git commit --allow-empty -m x"
    put(p + "/bad/.git", "junk")
    for cwd, cmd, want in (
            (p, "git init -q r1 && cd r1 && " + ci, 0), (p, "git clone -q --no-checkout %s c1 && cd c1 && git checkout -b y" % r, 0),
            (p, "mkdir r && cd r && git init -q && " + ci, 0), (p, ci, 0), (p, "git -C %s/gone checkout -b x" % p, 0),
            (c, "git -C %s commit -m x" % r, "c"), (p, "cd %s && git checkout -b side" % r, "b"),
            (r, "mkdir newsub && cd newsub && " + ci, "c"), (p, "git --git-dir=%s/.git commit -m x" % r, "c"),
            (p + "/bad", ci, "c"),
            # expected from: forge/specs/reviews/20261225-t-10994AQF-foreign-write-review.md, "The fix": a failed cd never opens main
            (r, "cd /nonexistent; " + ci, "c"), (r, "cd /nonexistent && " + ci, 0),  # R6, P9
            (r + "/forge", "cd %s/gone; cd ..; %s" % (p, ci), "c"),  # R9
            (os.path.dirname(r), "cd /nonexistent; git -C %s commit -m x" % os.path.basename(r), "c"),  # R10
            (r, "cd %s && cd - && %s" % (p, ci), "c"), (r, "pushd %s && popd && %s" % (p, ci), "c"),  # R13, R14
            (r, "git clone -q %s %s/n && cd %s/n && git checkout -b y" % (r, p, p), 0),  # P10
            (r, "cd /nonexistent; git -C %s/r2 commit -m x" % p, 0),  # P11
            (r, "mkdir newsub && cd newsub && git checkout side", "b"),  # R8
            (r, "cd /nonexistent && git init -q; " + ci, "c"), (r, "true || cd /nonexistent && " + ci, "c"),  # R11, R12
            (r, "cd /nonexistent && cd %s; %s" % (p, ci), "c"),  # R16
            (r, "mkdir newsub && cd newsub && git reset --hard", 0),  # P12
            (r, "mkdir -p %s/n && cd %s/n && git init -q && %s" % (p, p, ci), 0), (r, "cd %s | cat; %s" % (p, ci), "c"),  # P6, R15
            (r, "git init -q %s/n && cd %s/n && %s" % (p, p, ci), 0),  # P7
            (r, "git worktree add -q -b w2 %s/n && cd %s/n && %s" % (p, p, ci), 0),  # P8
            # the same rule B, "preceded by" seen across a ")": bash skips this cd, so the commit lands in main
            (r, "(true) || cd /nonexistent && " + ci, "c"), (r, "(true) | cd %s; %s" % (p, ci), "c"),
            # expected from: forge/specs/reviews/20261225-t-10994AQF-foreign-write-rereview.md, "The fix", rows S1-S14
            (r, "mkdir -p %s/n && cd %s/n && cd - && %s" % (p, p, ci), "c"),  # S1
            (r, "cd %s && true & %s" % (p, ci), "c"), (p, "cd %s # text\n%s" % (r, ci), "c"),  # S3, S5
            (r, "# don't\n" + ci, "c"), (p, "cd %s* && %s" % (r[:-1], ci), "c"),  # S6, S9
            (r, "mkdir -p %s/n && cd %s/n && git init -q && X=$(date) && %s" % (p, p, ci), 0),  # S11
            (r, "cd /nonexistent && X=$(date); " + ci, "c"), (r, "cd /nonexistent && true # x &&\n" + ci, "c"),  # S13, S7
            (r, "mkdir -p %s/n && pushd %s/n && popd && %s" % (p, p, ci), "c"), (r, "cd %s & %s" % (p, ci), "c"),  # S2, S4
            (r, "pushd %s; pushd; %s" % (p, ci), "c"),  # S10
            (r, "mkdir -p %s/n && cd %s/n && (git init -q; %s)" % (p, p, ci), 0),  # S12
            (r, "cd /nonexistent && (true) || " + ci, "c"), (r, "true # ; cd %s\n%s" % (p, ci), "c"),  # S14, S8
            # expected from: forge/specs/reviews/20261225-t-10994AQF-foreign-write-rereview2.md, rows T1-T10
            (r, 'X="$(echo "a # b")"; ' + ci, "c"),  # T1
            (r, "# don't\necho a\\ #b; " + ci, "c"), (r, "# don't\necho `true # x`; " + ci, "c"),  # T3, T4
            (r, "pushd -n %s; cd %s; popd; %s" % (r, p, ci), "c"),  # T5
            (r, "pushd %s; pushd %s; popd -n; popd; %s" % (p, mr[1], ci), "c"),  # T6
            (r, "pushd %s; pushd -; popd; %s" % (p, ci), 0),  # T7
            (r, "# don't\necho ${V:- #}; " + ci, "c"), (r, "pushd %s; popd -n; %s" % (p, ci), 0),  # T8, T9
            (r, "pushd -n %s; %s" % (p, ci), "c"),  # T10
            # expected from: forge/specs/reviews/20261225-t-10994AQF-foreign-write-rereview3.md, finding 1, T11-T14
            (r, "[[ a =~ (a| #b) ]]; " + ci, "c"), (r, "declare -A A; A[x #1]=1; " + ci, "c"),  # T11, T12
            (r, "(( 1 #2 )); " + ci, "c"), (r, "echo `echo \\`echo a # b\\``; " + ci, "c"),  # T13, T14
            (r, "cd %s # note\n%s" % (p, ci), "c")):  # the named cost: a real comment after a cd from main errs red
        got = fw.main_rule(pay("Bash", cwd=cwd, command=cmd), r)
        assert (got[1] if got else 0) == want and (not cwd.endswith("bad") or "gitfile" in got[3]), cmd
        assert cmd != "cd /nonexistent; " + ci or got[2] == fw.CD_DOOR  # R6: the door names the failed cd
    assert fw.main_rule(pay("Bash", cwd=p, command="git commit -m x"))[1] == "c"  # R17: no root, the main checkout unknown


def test_journal_rows_leave_the_live_journal_alone(tmp_path):  # L-53: byte compare of the live logs/journal listing and sizes
    live = (hio.io.main_checkout(ROOT)[0] or ROOT) + "/logs/journal"
    seen = lambda: sorted((n, os.path.getsize(os.path.join(live, n))) for n in os.listdir(live)) if os.path.isdir(live) else None  # noqa: E731
    before = seen()
    for bad in ("", str(tmp_path), str(tmp_path / "nope")):
        hio.io.journal(bad, "refuse", "t", "s1", "n")
    assert os.getcwd() == str(tmp_path) and not any(k.startswith("GIT_") for k in os.environ) and seen() == before


def test_main_checkout_dirty_submodule(tmp_path):  # t-2134 N1: diff.ignoreSubmodules=all never turns an edited submodule into "clean"
    r, s = mkrepo(tmp_path / "m"), mkrepo(tmp_path / "m" / "sub")
    for p in (s, r):
        put(p + "/f.txt", "x\n")
        git(p, "add", "-A")
        git(p, "commit", "-q", "-m", "base")
    git(r, "config", "diff.ignoreSubmodules", "all")
    put(s + "/f.txt", "y\n")
    assert git(r, "status", "--porcelain")[1].strip() == "" and verdict(r, "git stash") == "a"


def test_main_checkout_path_case_reaches_git(tmp_path_factory):  # F5: a base after `cd` keeps its case, a folded one names no directory
    up = mkrepo(tmp_path_factory.mktemp("MainUP"))
    put(up + "/forge/x.py", "x\n")
    assert [b for *_, b in fw.walk("cd /Home/Main && git stash", "/x", False)][-1] == "/Home/Main"
    assert verdict("/x", "cd %s && git add forge/" % up) == "c"


def test_main_checkout_status_unreadable_and_no_tree(mr):  # K15: (a) refuses naming git's error, (b), (c) are judged as usual
    r, _ = mr
    idx = r + "/.git/index"
    keep = open(idx, "rb").read()
    open(idx, "wb").write(b"junk")
    try:
        stash = fw.main_rule(pay("Bash", cwd=r, command="git stash"))
        assert stash[1:3] == ("a", fw.STATUS_DOOR) and stash[3] and verdict(r, "git switch x") == "b" and verdict(r, "git add -A") == "c"
    finally:
        open(idx, "wb").write(keep)
    gone = fw.main_rule(pay("Bash", cwd=r + "/nope", command="git add -A"))  # a tree git cannot read: judged as main, error named
    assert gone[1] == "c" and gone[3]


def test_main_checkout_refusal_text(mr, capsys):  # every refusal prints the command, its letter and its door
    r, _ = mr
    assert fw.body(pay("Bash", cwd=r, command="git add -A"), "", r) == 2
    err = capsys.readouterr().err
    assert "`git add -A`" in err and "rule (c)" in err and fw.MAIN_DOORS["c"] in err


# expected from: forge/specs/reviews/20261225-forge-fixes-hook-plan-review.md F2-F6 (rows T2, T3, the NUL)
def test_foreign_write_caller(tmp_path):
    r = mkrepo(tmp_path)
    ids = [(None, "main"), ("", "main"), (7, "?"), ("a" * 64, "a" * 36), ("b\n'\0c", "b???c")]
    for i, (agent, want) in enumerate(ids):
        p = dict(pay("Bash", cwd=r, command="git add -A"), session_id="s%d" % i, agent_id=agent)
        assert fw.body(p, "", r) == 2
        notes = [e[4]["note"] for e in hio.io.tool_module("journal").load(r, "s%d" % i)[0]]
        assert len(notes) == 1 and notes[0].endswith("; caller: " + want), notes
    doors = [fw.DOOR, fw.PANE_DOOR, fw.STATUS_DOOR, fw.CD_DOOR] + list(fw.MAIN_DOORS.values())
    assert all(len("foreign_write: main checkout (c): %s; caller: %s" % (d, "a" * 36)) <= 300 for d in doors)


def test_foreign_write_unread_value(mr, capsys):
    r, _ = mr
    for cmd, want in [('git -C "$WT" commit -m x', "-C value $WT ("), ('git --git-dir="$G" commit -m x', "$G of --git-dir"),
                      ('cd "$D" && git commit -m x', "$D of cd"), ("git commit -C HEAD", None),
                      ("git -C `x` commit -m x", "-C value `x` ("), ('git -C "~/a\n$B" commit -m x', "-C value ~/a $B ("),
                      ('GIT_DIR="$G" git commit -m x', "$G of --git-dir"), ('cd "$D"; cd .; git commit -m x', None),
                      ("git -C ~/a commit -m x", "-C value ~/a ("),  # ~ alone: the row above also holds $B
                      ("S=~/a; git -C $S commit -qam x", "-C value $S ("),
                      ("D=$(mktemp -d); git -C $D commit -qam x", "-C value $D ("),  # variable spec section 6 row 3
                      ('cd "$D"; git -C "%s" commit -m x' % r, None),  # an absolute -C: the cd did not matter
                      ('cd "$D"; git -C "../%s" commit -m x' % os.path.basename(r), "$D of cd")]:  # a relative -C: it did
        assert fw.body(pay("Bash", cwd=r, command=cmd), "", r) == 2
        err = capsys.readouterr().err
        assert want in err if want else "does not read" not in err, err


def test_foreign_write_nul_session(mr, capsys):
    r, _ = mr
    assert fw.body(dict(pay("Bash", cwd=r, command="git add -A"), session_id="a\0b"), "", mkroot(r + "-root")) == 2
    assert "journal not written" in capsys.readouterr().err


# expected from: statement 20261224 Node B, the rewrite: (files made dirty; the refused command; the names after "not only yours: ")
CHANGED = [
    (["a.py", "d/n n.py", "ы"], "git add -A", " M a.py | ?? \"d/n n.py\" | ?? ы"),
    (["a.py"], "git commit --amend -am x", " M a.py"),
    (["n%02d" % i for i in range(12)], "git add .", " | ".join("?? n%02d" % i for i in range(12))),
    (["n%02d" % i for i in range(13)], "git add .", " | ".join("?? n%02d" % i for i in range(12)) + " | and 1 more"),
    (["u"], "git add -A 'a\0b'", "?? u"),  # t-10919EVD F1: an odd argument never opens the guard
    (["d/u"], "git -C d add -A", "?? u"),  # t-10922EVD F3: the refused tree is listed, not the cwd
    ([], "git add -A", None),
    (["a.py"], "git checkout -b x", None),  # rule (b): nothing to name
]


@pytest.mark.parametrize("dirt,cmd,want", CHANGED)
def test_main_checkout_refusal_names_the_changes(tmp_path, monkeypatch, capsys, dirt, cmd, want):
    r = mkrepo(tmp_path / "m")
    put(r + "/a.py", "x\n")
    git(r, "add", "-A")
    git(r, "commit", "-q", "-m", "base")
    git(r, "config", "status.branch", "true")  # t-10922EVD F2: a person's settings change no row
    git(r, "config", "color.status", "always")
    for p in dirt:
        put(r + "/" + p, "y\n")
    monkeypatch.setenv("GIT_DIR", str(tmp_path / "nope"))  # battery git-child: a hook's GIT_DIR never reaches the status call
    assert fw.body(pay("Bash", cwd=r, command=cmd), "", r) == 2
    err = capsys.readouterr().err
    assert "not only yours: %s\n" % want in err if want else "changed in" not in err
    for broken in (lambda *a, **k: (None, "slow"), lambda *a, **k: 1 / 0):  # git failing or slow, an error of our own: no line
        monkeypatch.setattr(hio.io.tool_module("journal"), "git_text", broken)
        assert fw.changed_line(r) == ""
    seen = []
    monkeypatch.setattr(hio.io.tool_module("journal"), "git_text", lambda root, args, *a: seen.append(args) or ("", ""))
    fw.changed_line(r)
    assert seen[0][0] == "--no-optional-locks"  # t-10922EVD F1: a killed status leaves no index.lock


# expected from: card B14 rule 3 PRE-PUSH and K18 (t-1966 F8; F155): a dirty main checkout judges ci.py in a detached temporary
# worktree of the pushed head, removed after, with the `judged:` line; a clean tree judges in place; no worktree -> door "worktree"
CI14 = ("import os,sys\nd=os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))\n"
        "open(os.environ['MARK'],'w').write(d)\nif os.environ.get('LEAVE'): open(d+'/left.txt','w').close()\nprint('job line')\nsys.exit(1 if os.path.exists(d+'/bad.txt') else 0)\n")


# expected from: dispatch t-9173: run_ci hands ci.py FORGE_CI_LOCAL=1 in the child's environment only
def test_pre_push_run_ci_sets_local_flag(tmp_path, monkeypatch):
    monkeypatch.delenv("FORGE_CI_LOCAL", raising=False)
    put(str(tmp_path) + "/forge/tools/ci.py", "import os,sys\nsys.exit(0 if os.environ.get('FORGE_CI_LOCAL') == '1' else 1)\n")
    assert pp.run_ci(str(tmp_path)) is None and "FORGE_CI_LOCAL" not in os.environ


def test_pre_push_dirty_main_judges_a_clean_head(tmp_path, monkeypatch, capsys):
    r = mkrepo(tmp_path / "m")
    put(r + "/forge/tools/ci.py", CI14)
    git(r, "add", "-A")
    git(r, "commit", "-q", "-m", "base")
    mark = str(tmp_path / "mark")

    def go(**env):
        sha = git(r, "rev-parse", "HEAD")[1].strip()
        code, out = hook("git/pre-push", ["origin", "o"], r, ("refs/heads/main %s refs/heads/main %s\n" % (sha, Z)).encode(), MARK=mark, **env)
        return code, out, sha, os.path.normcase(os.path.normpath(open(mark, encoding="utf-8").read()))

    code, out, sha, ran = go(LEAVE="1")  # F2: ci writes into the tree it judges (another session writing): the line is from the first read
    assert code == 0 and "judged: pushed" not in out and ran == os.path.normcase(os.path.normpath(r)) and os.path.exists(r + "/left.txt")
    os.remove(r + "/left.txt")
    git(r, "config", "status.showUntrackedFiles", "no")  # F1: the config must not make the dirty tree read clean
    put(r + "/bad.txt", "x\n")  # an untracked red: the dirty path is not judged
    code, out, sha, ran = go()
    assert code == 0 and "judged: pushed head %s in a clean checkout (1 dirty paths here not judged)" % sha in out
    assert "job line" not in out  # N3: a green ci's own transcript is not printed
    assert "forge-prepush-" in ran and not os.path.exists(ran) and len(git(r, "worktree", "list")[1].splitlines()) == 1
    code, out, sha, ran = go(LEAVE="1")  # F3, N2: a file ci left keeps the worktree under showUntrackedFiles=no too
    assert code == 0 and "temporary worktree left at" in out and len(git(r, "worktree", "list")[1].splitlines()) == 2
    git(r, "config", "--unset", "status.showUntrackedFiles")
    git(r, "worktree", "remove", "--force", ran)
    git(r, "add", "bad.txt")
    git(r, "commit", "-q", "-m", "red")
    code, out = go()[:2]
    assert code == 1 and "job line" in out  # clean again: in place, the tracked red is seen, with ci's text
    def no_temp(**kw):
        raise OSError("no temp")
    monkeypatch.setattr(pp.tempfile, "mkdtemp", no_temp)
    put(r + "/u.txt", "x\n")
    got = pp.step_ci(r, "origin", "o", [("refs/heads/main", "a" * 40, "refs/heads/main", Z)])
    assert got[1] == "worktree" and "no temp" in got[0] and "judged:" not in capsys.readouterr().out  # N4: no line on a refusal
    monkeypatch.undo()
    before = len(glob.glob(os.path.join(tempfile.gettempdir(), "forge-prepush-*")))
    assert pp.ci_clean(r, "1" * 40)[1] == "worktree" and len(glob.glob(os.path.join(tempfile.gettempdir(), "forge-prepush-*"))) == before


# expected from: record L-68 (the pre-push passes origin/main as the base, as the CI road does) and the dispatch t-9287 edges:
# base = origin/main's sha when it resolves; none when it does not, and the push goes on; FORGE_BASE in a job equals that base
JOBS68 = '[{"id": "probe", "command": "python -c \\"import os;open(os.environ[\'MARK\'],\'a\').write(os.environ.get(\'FORGE_BASE\', \'unset\'))\\"", "card": "X", "state": "built"}]\n'


def _push68(tmp_path, with_origin, dirty=False):
    r = mkrepo(tmp_path / "m")
    for f in ("ci.py", "project.py"): put(r + "/forge/tools/" + f, open(os.path.join(HOOKS, "..", "tools", f), encoding="utf-8").read())
    put(r + "/forge/ci-jobs.json", JOBS68)
    git(r, "add", "-A")
    git(r, "commit", "-q", "-m", "base")
    parent = git(r, "rev-parse", "HEAD")[1].strip()
    if with_origin:
        git(r, "update-ref", "refs/remotes/origin/main", parent)
    put(r + "/n.txt", "x\n")
    git(r, "add", "n.txt")
    git(r, "commit", "-q", "-m", "next")
    if dirty:
        put(r + "/u.txt", "x\n")
    sha = git(r, "rev-parse", "HEAD")[1].strip()
    mark = str(tmp_path / "mark")
    code, out = hook("git/pre-push", ["origin", "o"], r, ("refs/heads/main %s refs/heads/main %s\n" % (sha, Z)).encode(), MARK=mark)
    return code, out, parent, open(mark, encoding="utf-8").read() if os.path.exists(mark) else None


@pytest.mark.parametrize("dirty", [False, True])  # in place, and in the temporary worktree of a dirty main
def test_pre_push_ci_gets_origin_main_as_base(tmp_path, dirty):
    code, out, parent, seen = _push68(tmp_path, True, dirty)
    assert code == 0 and seen == parent


def test_pre_push_ci_without_origin_main_runs_with_no_base(tmp_path):
    code, out, parent, seen = _push68(tmp_path, False)
    assert code == 0 and seen == "unset"


def test_pre_push_ci_base_is_each_heads_merge_base(tmp_path):  # expected from: L-654BVV spec T3 (E10, E11)
    r, m1, pushed = str(tmp_path / "m"), _push68(tmp_path, True)[2], {}
    m2 = commit(r, "m2")
    git(r, "update-ref", "refs/remotes/origin/main", commit(r, "m3"))
    for base in (m2, m1):  # two branches behind the tip, the one cut at m1 stays checked out
        git(r, "checkout", "-q", "--detach", base)
        pushed[commit(r, "own " + base)] = base
    for name, shas in (("clean", [list(pushed)[-1]]), ("dirty", sorted(pushed))):
        lines = "".join("refs/heads/b %s refs/heads/b %s\n" % (s, Z) for s in shas).encode()
        code, out = hook("git/pre-push", ["origin", "o"], r, lines, MARK=str(tmp_path / name))
        assert code == 0 and (tmp_path / name).read_text() == "".join(pushed[s] for s in shas), out
        put(r + "/u.txt", "x\n")


# expected from: variable spec section 7 (F19) and the dispatch t-11286CWD edges; the stubs stand for ci.py and product_docs.py
CI19 = "import os,sys\nsys.exit(int(os.environ.get('CI_RC', 0)))\n"
DOCS19 = ("import os,sys\nopen(os.environ['RAN'],'w').write(' '.join(sys.argv[1:6]))\n"
          "print(os.environ['SAY'].replace('E', chr(233)))\nsys.exit(int(os.environ.get('RC', 0)))\n")


def test_pre_push_docs_warning(tmp_path):
    r, ran = mkrepo(tmp_path / "m"), tmp_path / "ran"
    base = commit(r, "base", {"forge/tools/ci.py": CI19, "forge/tools/product_docs.py": DOCS19})
    git(r, "update-ref", "refs/remotes/origin/main", base)
    sha = commit(r, "next")
    miss = 'miss: abc E: no page edited: p.md\n  no "docs: none -- why": abc E'
    for say, ref, env, code, want in (
            (miss + "\nno page owed: x/\nchanges: good 0 of 1", "heads/b", {}, 0, miss.replace("E", chr(233)) + "\n" + pp.DOCS_WARNING),
            ("changes: good 1 of 1", "heads/b", {}, 0, ""),  # from here the tree is clean: ci.py is judged in place
            ("cannot judge: why\nmore", "heads/b", {"RC": "2"}, 0, "WARN: docs: not judged: cannot judge: why\n"),
            (miss, "heads/b", {"CI_RC": "1"}, 1, None), (miss, "tags/t", {}, 0, None)):
        got, out = hook("git/pre-push", ["origin", "o"], r, ("refs/%s %s refs/%s %s\n" % (ref, sha, ref, Z)).encode(),
                        SAY=say, RAN=str(ran), PYTHONIOENCODING="ascii", **env)
        out = out.replace(os.linesep, "\n")
        assert got == code and ran.exists() == (want is not None), out
        assert (want in out if want else "docs:" not in out) and "no page owed" not in out and "\nmore" not in out, out
        if want is not None:
            assert ran.read_text() == "changes --since %s --ref %s" % (base, sha)
            ran.unlink()
        git(r, "add", "-A")  # the first row ran in a dirty tree (a temporary worktree of the head)
        git(r, "commit", "-q", "--allow-empty", "-m", "clean")


def test_pre_push_docs_limit(tmp_path, monkeypatch, capsys):  # section 7: a time limit, and no base: told, never refused
    put(str(tmp_path) + "/forge/tools/product_docs.py", "import time\ntime.sleep(60)\n")
    monkeypatch.setattr(pp, "DOCS_S", 1)
    pp.warn_docs(str(tmp_path), [("a" * 40, "b" * 40), (None, "b" * 40)])
    out = capsys.readouterr().out
    assert "not judged: " in out and "timed out" in out and "WARN: docs: not judged: no base" in out


# --- budget.py edges of t-9569 (L-142 a, b; L-104). expected from: the Lead's edges lines of the dispatch and the verdict bugs-1208b F1 F4 F7.
# The printed forms of a `handoff:` value are dispatch.py's header (`handoff: %s`): backticks, ` (new)`, backslashes, a drive letter's case.
@pytest.mark.parametrize("gap,said,code", [(3601, ["wall", "cut"], 0), (3600, ["wall", "cut"], 2), (100, ["wall", "cut"], 2),
                                           (3601, ["cut", "cut_forced"], 2)])  # only a gap OVER wall_stop_s resumes; a forced cut survives it (F1)
def test_resume_restarts_clock(tmp_path, monkeypatch, gap, said, code):
    root, tp = fx(tmp_path)
    got = call_wall(root, tp, monkeypatch, seed={"t0": 1e9 - 7259, "last_at": 1e9 - gap, "said": said})
    st = json.load(open(root + "/logs/budget/a1.json", encoding="utf-8"))
    assert got[0] == code and (st["t0"] == 1e9) == (gap == 3601) and ("wall clock restarted" in got[1]) == (gap == 3601)


@pytest.mark.parametrize("form", ["`%s`", "%s", "%s (new)", "`%s` (new)", "BS"])  # L-142 (b)
def test_handoff_forms_pass_after_cut(tmp_path, monkeypatch, form):
    root, tp = fx(tmp_path)
    rep = str(tmp_path / "rep.md")
    raw = rep.replace("/", "\\") if form == "BS" else form % rep
    seed = {"t0": 1e9 - 7000, "last_at": 1e9 - 5, "said": ["cut"], "handoff": raw}
    assert call_wall(root, tp, monkeypatch, seed=seed, tool="Write", file_path=rep)[0] == 0


@pytest.mark.parametrize("handoff,sent,nt,same", [("C:/r/rep.md", "c:\\r\\rep.md", False, True), ("c:\\r\\rep.md", "C:/r/rep.md", False, True),
                                                  ("rep.md", "REP.md", False, False), ("rep.md", "REP.md", True, True)])
def test_handoff_drive_case_and_relative(monkeypatch, handoff, sent, nt, same):  # F4: on nt the whole path folds (old normcase), posix is case-exact
    import budget
    monkeypatch.setattr(budget.os, "name", "nt" if nt else os.name)
    assert (budget.norm(handoff, "C:/r") == budget.norm(sent, "C:/r")) == same


def test_dispatch_header_form_read(tmp_path):
    import budget
    st = budget.fresh()
    tp = tmp_path / "t.jsonl"
    tp.write_text(json.dumps({"type": "user", "message": {"role": "user", "content": [{"type": "text", "text": "role: builder\nhandoff: `x/rep.md` (new)\n"}]}}))
    budget.read_dispatch(st, str(tp))
    assert st["handoff"] == "x/rep.md"


@pytest.mark.parametrize("cmd,age,want,hasnt", [  # L-104: AT 4 x hung_after_s the run is still declared, +1 s it is hung; F7: the hung? line names the door
    ("python exam # forge-long-run", 5000, "long run: pid 201, 5000 s: python exam # forge-long-run", "hung?"),
    ("python exam # forge-long-run", 14400, "long run: pid 201", "hung?"),
    ("python exam # forge-long-run", 14401, "hung?: 1 tool calls", "long run: pid"),
    ("python exam", 5000, "hung?: 1 tool calls", "long run: pid"),
    ("python exam", 5000, "ends its command with '# forge-long-run' and shows as long run: until 14400 s", "long run: pid")])
def test_long_run_declared(tmp_path, monkeypatch, cmd, age, want, hasnt):
    text = hung(tmp_path, monkeypatch, hung_world(wrap(201, 100, age, cmd)))[0]
    assert want in text and hasnt not in text


# expected from: L-650BVV draft E15 (a git hook added later turns this red until journal.GIT_HOOKS names it)
def test_git_hooks_tuple_is_the_folder():
    assert tuple(sorted(e.name for e in os.scandir(os.path.join(HOOKS, "git")) if e.is_file())) == hio.io.tool_module("journal").GIT_HOOKS


def said_by(root, tp, ident, model, spend):
    """One more usage line of `spend` tokens in the worker's transcript."""
    line = {"type": "assistant", "message": {"id": ident, "model": model, "usage": {"output_tokens": spend}}}
    with open(tp[:-6] + "/subagents/agent-a1.jsonl", "a") as fh:
        fh.write(json.dumps(line) + "\n")
    return call(root, tp)


def step_of(root, key, value):
    caps = json.load(open(root + "/forge/caps.json"))
    put(root + "/forge/caps.json", json.dumps([{**r, key: value} if r["role"] == "main" else r for r in caps]))


# expected from: the accounting spec, N4 test 1 and test 4: on a cloud host one session_model per model and one session_spend per
# step passed, several passed at once give one; elsewhere and with no step value no mark
@pytest.mark.parametrize("cloud,step,spends", [("true", 1000, [2100, 3100]), ("", 1000, []), ("true", None, []), ("true", 0, []),
                                               ("true", "1", [])])
def test_budget_marks(tmp_path, monkeypatch, cloud, step, spends):
    monkeypatch.setenv("CLAUDE_CODE_REMOTE", cloud)
    root, tp = fx(tmp_path, 2000, out=100)
    step_of(root, "spend_step", step)
    call(root, tp), call(root, tp)
    said_by(root, tp, "m2", "claude-x", 1000)
    out = said_by(root, tp, "m3", "claude-y", 1)
    notes = [e["note"] for e in events(root) if e["event"].startswith("session_")]
    assert [n for n in notes if "spend" in n] == ["role:builder spend %d" % n for n in spends] and "not judged" not in out[1]
    assert [n for n in notes if "model:" in n] == (["role:builder model:claude-x", "role:builder model:claude-y"] if cloud else [])


# expected from: the accounting spec, N4 test 2: the line for a brief with `role: lead` on the Architect's model, each else silent
@pytest.mark.parametrize("cloud,brief,model,lead,told", [
    ("true", "role: lead", "m-arch-1", "m-lead", True), ("", "role: lead", "m-arch-1", "m-lead", False),
    ("true", "role: architect", "m-arch-1", "m-lead", False), ("true", "go", "m-arch-1", "m-lead", False),
    ("true", "role: lead", "m-lead-1", "m-lead", False), ("true", "role: lead", "m-arch-1", "arch", False),
    ("true", "role: lead", "m-arch-1", "arch[1m]", False), ("true", "role: lead", "m-arch-1", "m-arch-1", False)])
def test_budget_astray_line(tmp_path, monkeypatch, cloud, brief, model, lead, told):
    monkeypatch.setenv("CLAUDE_CODE_REMOTE", cloud)
    root, tp = fx(tmp_path)
    put(root + "/.claude/agents/architect.md", "---\nmodel: arch\n---\n")
    put(root + "/.claude/settings.json", json.dumps({"model": lead}))
    rows = [{"type": "user", "message": {"role": "user", "content": brief}},
            {"type": "assistant", "message": {"id": "a", "model": model, "usage": {"output_tokens": 1}}}]
    put(tp, "".join(json.dumps(r) + "\n" for r in rows))
    assert ("the Architect's model" in call(root, tp, agent=None)[1]) == told


# expected from: the accounting spec, N4 test 3: a state of the old shape is read again once, its clock and marks stay
def test_budget_old_state_is_read_again(tmp_path):
    root, tp = fx(tmp_path, 2000, out=100)
    t0, size = time.time(), os.path.getsize(tp[:-6] + "/subagents/agent-a1.jsonl")
    put(root + "/logs/budget/a1.json", json.dumps({"t0": t0, "offset": size, "spend": 5, "role": "builder", "said": ["x"]}))
    call(root, tp)
    st = json.load(open(root + "/logs/budget/a1.json"))
    assert (st["model"], st["spend"], st["t0"]) == ("claude-x", 2100, t0) and "x" in st["said"]


def replies(path, start, shapes):
    """Append one reply per shape to a transcript, one line a tool call: r one Read, rr two, n none, w a Write."""
    with open(path, "a") as fh:
        for i, shape in enumerate(shapes.split(), start):
            for name in {"r": ["Read"], "rr": ["Read", "Read"], "n": [None], "w": ["Write"]}[shape]:
                blocks = [{"type": "tool_use", "name": name, "input": {}}] if name else []
                fh.write(json.dumps({"type": "assistant", "message": {"id": "q%d" % i, "model": "claude-x", "content": blocks,
                                                                      "usage": {"output_tokens": 1}}}) + "\n")


# expected from: the accounting spec, N5 test 1: the third single read, once a streak; two reads, no call and a write break it
@pytest.mark.parametrize("breaker", ["rr", "n", "w"])
def test_budget_one_call_line(tmp_path, breaker):
    root, tp = fx(tmp_path)
    sub = tp[:-6] + "/subagents/agent-a1.jsonl"
    replies(sub, 0, "r r r r")
    first, again = call(root, tp)[1], call(root, tp)[1]
    assert "last 3 replies" in first and "scout" not in first and "one-call" not in again
    replies(sub, 4, breaker + " r r r")
    assert "one-call" not in call(root, tp)[1]
    replies(sub, 8, "r")
    assert "one-call" in call(root, tp)[1]
    replies(tp, 0, "r r r r")
    assert "scout" in call(root, tp, agent=None)[1]
    step_of(root, "read_chain", None)  # test 3: no value in the row, silence
    replies(sub, 9, "w r r r r")
    assert "one-call" not in call(root, tp)[1]


# expected from: the accounting spec, N5 test 2 (the decision's read-only list)
@pytest.mark.parametrize("want,calls", [
    (True, ["grep x f | head -3", "cd d && git -C e log", "sed -n 1,5p f 2>/dev/null", 'grep "a|b" f',
            "S=/d; grep x $S/f | cut -c1-80", "grep x f; echo --; cat g", "sed -ne 5p f"]),
    (False, ["S=1", "export A=1", "echo a > b", "grep x f && rm f", "cat a > b", "sed -i s/a/b/ f", "git push", "python x.py", "cat " + "a" * 4000])])
def test_budget_reads(want, calls):
    import budget
    assert [c for c in calls if budget.reads({"name": "Bash", "input": {"command": c}}) != want] == []
    assert not budget.reads({"name": "Unknown", "input": {}}) and not budget.reads({"name": "Bash", "input": []})


# expected from: N5 test 1, last row, and N4 (one try around the marks): a fault of the shell reader or of the marks never lets a worker past its cap
def test_budget_cut_stands_without_the_shell_reader(tmp_path, monkeypatch):
    root, tp = fx(tmp_path, 400000)
    line = {"type": "assistant", "message": {"id": "z", "model": "claude-x", "usage": {"input_tokens": 400000},
                                             "content": [{"type": "tool_use", "name": "Bash", "input": {"command": "ls"}}]}}
    put(tp[:-6] + "/subagents/agent-a1.jsonl", json.dumps(line) + "\n")
    import budget
    monkeypatch.setitem(sys.modules, "foreign_write", None)
    monkeypatch.setattr(budget, "positive", None)  # the marks raise
    assert call_wall(root, tp, monkeypatch)[0] == 2
