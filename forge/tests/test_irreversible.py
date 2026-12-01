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


# expected from: card B19's B14 rule 3 clause and K9 rows: wrappers looked through, 8 heads pass, 9 refused with the door;
# READ_MAX (mutant b4): each `env --zz nice` doubles the readings, 8 pass, 9 refused (`--u` is --unset since N7)
@pytest.mark.parametrize("cmd,want", [("timeout 60 git clean -fd", "a"), ("env X=1 nice -n 5 git clean -fd", "a"), ("git status", 0),
                                      ("env " * 8 + "git status", 0), ("env " * 9 + "git status", "w"),
                                      ("env -S 'git clean -fd'", "a"), ("env --split-string='git clean -fd'", "a"),
                                      ("xargs --max-args 1 git clean -fd", "a"),
                                      # t-9123 F2 residual: an unknown option is read both ways, an attached value is its option's
                                      ("env --frob x git reset --hard", "a"), ("env --frob git reset --hard", "a"),
                                      ("env --frob x echo hi", 0), ("timeout --foreground 5 git status", 0),
                                      ("env -S'git reset --hard'", "a"), ("xargs -n1 git add -A", "c"),
                                      # t-9123 N1: a short cluster read as getopt does; N2: a line no reading of which runs
                                      # git is never refused, a refused git command behind two unknowns stays refused
                                      ("env -iS 'git clean -fd'", "a"), ("env -vS 'git clean -fd'", "a"), ("env -vS'git clean -fd'", "a"),
                                      ("env --block-signal --default-signal git status", 0), ("xargs -i -l echo {}", 0),
                                      ("timeout --frob1 --frob2 5 echo hi", 0), ("timeout --frob1 --frob2 5 git clean -fd", "a"),
                                      ("env --zz nice " * 4 + "echo hi", 0), ("env --frob", 0), ("env --", 0), ("env -S ''", 0),
                                      ("env -S=x", 0), ("env -S'a \"b'", 0), ("env -S'x\ny'", 0), ("timeout -k", 0),
                                      ("env --zz nice " * 3 + "git status", 0), ("env --zz git " + "env --zz nice " * 3 + "git status", "w"),
                                      # t-9123 N7: a long prefix as getopt_long reads it (one name: that option; several: each);
                                      # N8: a cluster with an unknown letter is an unknown option
                                      ("env --spl='git clean -fd'", "a"), ("env --split 'git clean -fd'", "a"),
                                      ("xargs --e git clean -fd", "a"), ("timeout -xs 5 git clean -fd", "a")])
def test_foreign_write_wrappers(dirty, cmd, want):
    got = fw.main_rule(pay("Bash", cwd=dirty, command=cmd))
    assert (got[1] if got else 0) == want and (want != "w" or got[2] == "run the git command without wrappers")


# expected from: F2 of the verdict: a wrapper may only ADD refusals; env -C moves the tree judged, as git -C does
def test_wrapper_chdir_and_protected_root(dirty, tmp_path):
    wt = str(tmp_path / "wt")
    MEMO.clear()  # this row changes its world (a worktree of dirty): answers recorded before it are dropped
    git(dirty, "worktree", "add", "-q", wt, "-b", "w")
    for opt in ("-C ", "--chdir=", "-C", "-iC ", "-vC", "--chd=", "--chdi "):  # N1: a cluster's value letter; N7: a prefix
        assert fw.main_rule(pay("Bash", cwd=wt, command="env %s%s git clean -fd" % (opt, dirty)))[1] == "a"
    assert fw.targets("timeout 60 rm C:/P/a", "", False) == fw.targets("rm C:/P/a", "", False) == fw.targets("nice --frob 1 rm C:/P/a", "", False) == ["c:/p/a"]
    # t-9123 N6: past WRAP_MAX or READ_MAX a line with no git still gives its writes to judge; a harmless one passes
    for cmd, want in (("nohup " * 9 + "rm -rf C:/P/x", "refuse"), ("env --zz nice " * 4 + "rm -rf C:/P/x", "refuse"),
                      ("nohup " * 8 + "rm -rf C:/P/x", "refuse"), ("nohup " * 9 + "echo hi", "pass"),
                      # the N7 sibling in long_opt: a shortened long name of the write rule is that option
                      ("cp --targ=C:/P/ x", "refuse"), ("cp --target-dir C:/P/ x", "refuse"), ("cp --targ=C:/Q/ x", "pass"),
                      ("git clone --separate-git=C:/P/x u d", "refuse"), ("git clone --separate-git C:/Q/x u d", "pass")):
        assert fw.judge(pay("Bash", command=cmd), ["c:/p"])[0] == want and fw.main_rule(pay("Bash", command=cmd)) is None
