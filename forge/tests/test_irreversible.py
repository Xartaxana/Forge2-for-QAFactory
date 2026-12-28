# card: B19
"""Rows of card B19 (irreversible pushes) on fixture repositories under tmp_path; no remote, no push. Helpers come from test_hooks."""
import json
import os
import subprocess

import pytest
from test_hooks import Z, commit, fw, git, hook, mkrepo, pay, pp, put, run, ss

NONE, ABSENT = [], "e" * 40
READS, MEMO = {"rev-parse", "rev-list", "merge-base", "status", "cat-file", "log"}, {}


@pytest.fixture(scope="module", autouse=True)
def replay():
    """Record and replay of git reads (t-9123 F4: about 0.1 s a git spawn, the worlds are read-only): the first call of a key
    (argv, cwd, stdin, GIT_* env) is real git, a repeat gets a fresh object of that answer. An injected failure patches
    subprocess.run above this one, so it never reaches MEMO; a row that changes its world clears MEMO."""
    real = subprocess.run

    def run(cmd, *a, **k):
        if not (isinstance(cmd, list) and cmd[:2] == ["git", "-C"] and cmd[3:4] and cmd[3] in READS):
            return real(cmd, *a, **k)
        env = sorted(x for x in (k.get("env") or os.environ).items() if x[0].startswith("GIT_"))
        key = (tuple(cmd), str(k.get("cwd")), k.get("input"), tuple(env))
        if key not in MEMO:
            got = real(cmd, *a, **k)
            MEMO[key] = got.returncode, got.stdout, got.stderr
        return subprocess.CompletedProcess(list(cmd), *MEMO[key])
    with pytest.MonkeyPatch.context() as mp:
        mp.setattr(subprocess, "run", run)
        yield
    MEMO.clear()
# (ref, mark, parent mark, files): main c1-c2; local/old L (also refs/original) is local-only; orphan root OR under `holds`;
# `pick` is L's content on main (a cherry-pick has another sha, nothing more)
WORLD = [("main", 1, 0, {"a.txt": "1\n"}), ("main", 2, 1, {"a.txt": "2\n"}), ("local/old", 3, 2, {"l.txt": "l\n"}),
         ("old", 4, 0, {"o.txt": "o\n"}), ("holds", 5, 4, {"h.txt": "h\n"}), ("w/t-1", 6, 2, {"w.txt": "w\n"}),
         ("pick", 7, 2, {"l.txt": "l\n"})]


@pytest.fixture(scope="module")
def fx(tmp_path_factory):
    """The WORLD in one `git fast-import` stream (F4: a git spawn per commit made the file 25 s)."""
    r, s = mkrepo(tmp_path_factory.mktemp("irr")), {}
    stream = "".join("commit refs/heads/%s\nmark :%d\ncommitter t <t@t> %d +0000\ndata 2\nc\n%s%s" % (
        ref, m, 1700000000 + m, "from :%d\n" % p if p else "", "".join("M 100644 inline %s\ndata 2\n%s" % kv for kv in f.items()))
        for ref, m, p, f in WORLD) + "reset refs/original/refs/heads/main\nfrom :3\n"
    run(["git", "-C", r, "fast-import", "--quiet"], r, stream.encode())
    for k, ref in (("main", "main"), ("L", "local/old"), ("OR", "old"), ("holds", "holds"), ("w", "w/t-1"), ("pick", "pick")):
        s[k] = git(r, "rev-parse", "refs/heads/" + ref)[1].strip()
    clone = str(tmp_path_factory.mktemp("shallow")) + "/c"
    git(r, "clone", "-q", "--depth", "1", "file:///" + r.replace("\\", "/"), clone)
    return r, s, clone


def cfgput(r, cfg):
    put(r + "/forge/remote.json", json.dumps(dict({"origin": "o", "measure_cleared": None}, **cfg)))


def step(r, lines, cfg):
    """The step through the hook process (K7 only: a python start and 5-7 git spawns per call)."""
    cfgput(r, cfg)
    return hook("git/pre-push", ["--step", "irreversible", "origin", "o"], r, "".join("%s %s %s %s\n" % x for x in lines).encode())


M, ORIG, B = "refs/heads/main", "refs/original/refs/heads/main", "refs/heads/"
OK = {"old_roots": ["OR"]}
# expected from: card B19 keys K1, K2, K4-K6 and Delivers (invariants, name rule, content rule, old roots, B8 edge form for the key)
ROWS = [
    ([(M, "main", M)], OK, 0, ""), ([(B + "w/t-1", "w", B + "w/t-1")], OK, 0, ""), ([(B + "pick", "pick", B + "pick")], OK, 0, ""),
    ([(ORIG, "L", B + "x")], OK, 1, "local-only history: 1 commits of " + ORIG), ([("L", "L", M)], OK, 1, "local-only history"),
    ([(B + "local/x", "main", B + "local/x")], OK, 1, "local/ refs stay on this machine: refs/heads/local/x"),
    ([("(delete)", Z, B + "local/x")], OK, 0, ""), ([("refs/tags/local/v1", "main", "refs/tags/local/v1")], OK, 1, "refs/tags/local/v1"),
    ([(M, "main", B + "local/y")], OK, 1, "refs/heads/local/y"),
    ([(M, "main", M), (B + "holds", "holds", B + "holds")], OK, 1, "old forge's root {OR} (refs/heads/holds)"),
    ([(B + "holds", "holds", B + "holds")], {"old_roots": [ABSENT]}, 0, ""),
    ([(B + "holds", "holds", B + "holds")], {"old_roots": NONE}, 0, "old roots: none listed"),
    ([(M, "main", M)], {}, 1, "old_roots missing or malformed (B19)"), ([(M, "main", M)], {"old_roots": ["abc"]}, 1, "malformed"),
    ([(M, "main", M)] * 10000, OK, 0, "")]


def ids(fx, cfg):
    """cfg with the names of its lists replaced by the shas of the world."""
    return {k: [fx[1].get(x, x) for x in v] if isinstance(v, list) else v for k, v in cfg.items()}


@pytest.mark.parametrize("lines,cfg,code,text", ROWS)
def test_pre_push_irreversible(fx, capsys, lines, cfg, code, text):
    """In-process: the --step entry's own function (the hook's one process is the K7 row)."""
    r, s, _ = fx
    cfgput(r, ids(fx, cfg))
    got = pp.step_irreversible(r, "origin", "o", pp.parse(["%s %s %s %s" % (a, s.get(b, b), c, Z) for a, b, c in lines])[2])
    assert int(bool(got)) == code and text.replace("{OR}", s["OR"][:12]) in (got[0] if got else "") + capsys.readouterr().out
    assert lines != ROWS[0][0] or pp.step_irreversible(r, "origin", "o", []) is None  # once: empty input passes


def test_pre_push_doors(tmp_path):  # expected from: fix round spec I, J
    assert all(w in pp.DOORS["remote"] for w in ("origin", "measure_cleared", "null", "old_roots", "[]"))
    line = "owner-word: " + chr(171) + "<words>" + chr(187) + " <YYYY-MM-DD>"
    assert all(line in pp.DOORS[k] for k in ("other", "clearance", "release"))
    subprocess.run(["git", "init", "-q", "-b", "trunk", str(tmp_path)], check=True)
    cfgput(str(tmp_path), {"old_roots": []})
    got = pp.step_irreversible(str(tmp_path), "origin", "o", [[M, "a" * 40, M, Z]])
    assert got[0] == "no branch main here" and "git branch -m <your trunk> main" in pp.door_of(got[1])


def test_pre_push_shallow_and_unjudged(fx, monkeypatch):
    r, s, clone = fx
    out = step(clone, [(M, s["main"], M, Z)], OK)[1]  # K7, through the hook process; the card's door form: a last door line
    assert "pre-push: refused: cannot judge: shallow clone" in out and out.rstrip().endswith("\ndoor: git fetch --unshallow, then push")
    monkeypatch.setattr(pp, "rungit", lambda *a: (128, "", "fatal: x"))  # an exit other than 0 and 1 is never a pass
    with pytest.raises(ss.Cannot, match="cannot judge: fatal"):
        pp.is_ancestor(r, s["OR"], s["holds"])


# expected from: card B19 edge "git failing for rev-list or rev-parse" and AR-27: a failed read is never a pass nor an absent
@pytest.mark.parametrize("fail", ["--is-shallow-repository", "--verify", "rev-list"])
def test_pre_push_git_failure_cannot_judge(fx, monkeypatch, fail):
    r, s, _ = fx
    cfgput(r, ids(fx, OK))
    real = subprocess.run  # ss.git and pp.rungit both call subprocess.run
    monkeypatch.setattr(subprocess, "run", lambda cmd, *a, **k: subprocess.CompletedProcess(cmd, 128, b"", b"fatal: x\nUse '--' to")
                        if fail in cmd else real(cmd, *a, **k))
    with pytest.raises(ss.Cannot, match="cannot judge") as got:  # git's first stderr line only, as at e244baa (t-9123 N3)
        pp.step_irreversible(r, "origin", "o", [[M, s["main"], M, Z]])
    assert str(got.value).endswith("fatal: x")


# expected from: card B19 "every refusal named" and F5 of the verdict: one line per distinct pushed sha, all its refs, no cap
def test_pre_push_one_line_per_sha(fx, monkeypatch):
    r, s, _ = fx
    cfgput(r, ids(fx, OK))
    three = pp.step_irreversible(r, "origin", "o", [[B + x, s["holds"], B + x, Z] for x in "abc"])[0].split("\n")
    assert len(three) == 1 and all(B + x in three[0] for x in "abc")
    monkeypatch.setattr(pp, "history", lambda root, remote, sha, only, present: (1, sha[:12], []))
    many = pp.step_irreversible(r, "origin", "o", [["r%d" % i, "%040x" % i, M, Z] for i in range(25)])[0].split("\n")
    assert len(many) == 25 and "r24" in many[-1]


# expected from: card B19 "door form" (no text carries an inline door) and the doors of (1)/(1b) (F17) and (2), each once, ` | `
def test_pre_push_two_doors_once_each(fx):
    cfgput(fx[0], ids(fx, OK))
    got = pp.step_irreversible(fx[0], "origin", "o", [[B + x, fx[1][k], B + x, Z] for x, k in (("local/x", "main"), ("holds", "holds"), ("local/y", "main"))])
    assert "door:" not in got[0] and pp.door_of(got[1]) == ("rebuild the reviewed commits on main without the local-only history (cherry-pick), "
                                                            "then push that branch | rebuild the branch on main without that history (cherry-pick or export)")


@pytest.fixture(scope="module")
def dirty(tmp_path_factory):
    r = mkrepo(tmp_path_factory.mktemp("dirty"))
    commit(r, "c1", {"a.txt": "1\n"})
    put(r + "/u.txt", "x\n")
    return r


# expected from: owner's word W-253 and D-31: the wrapper clause is cut; a destructive git command is refused in its plain form only,
# a command behind timeout, env, nohup, xargs is not read and passes
@pytest.mark.parametrize("cmd,refused", [("timeout 60 git clean -fd", False), ("git clean -fd", True)])
def test_foreign_write_wrapper_scope(dirty, cmd, refused):
    assert bool(fw.main_rule(pay("Bash", cwd=dirty, command=cmd))) == refused
