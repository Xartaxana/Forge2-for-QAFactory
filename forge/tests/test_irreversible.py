# card: B19
"""Rows of card B19 (irreversible pushes) on fixture repositories under tmp_path; no remote, no push. Helpers come from test_hooks."""
import json

import pytest
from test_hooks import Z, commit, fw, git, hook, mkrepo, pay, pp, put, ss

NONE, ABSENT = [], "e" * 40


@pytest.fixture(scope="module")
def fx(tmp_path_factory):
    """main c1-c2; local/old and refs/original hold local-only L; orphan root OR under `holds`; `pick` cherry-picks L onto main."""
    r, s = mkrepo(tmp_path_factory.mktemp("irr")), {}
    s["main"] = commit(r, "c1", {"a.txt": "1\n"}) and commit(r, "c2", {"a.txt": "2\n"})
    git(r, "checkout", "-q", "-b", "local/old")
    s["L"] = commit(r, "L", {"l.txt": "l\n"})
    git(r, "update-ref", "refs/original/refs/heads/main", s["L"])
    git(r, "checkout", "-q", "--orphan", "old")
    s["OR"] = commit(r, "old root", {"o.txt": "o\n"})
    git(r, "checkout", "-q", "-b", "holds")
    s["holds"] = commit(r, "h", {"h.txt": "h\n"})
    for b in ("pick", "w/t-1"):
        git(r, "checkout", "-q", "-b", b, "main")
    s["w"] = commit(r, "w", {"w.txt": "w\n"})
    git(r, "checkout", "-q", "pick")
    git(r, "cherry-pick", s["L"])
    s["pick"] = git(r, "rev-parse", "HEAD")[1].strip()
    git(r, "checkout", "-q", "main")
    clone = str(tmp_path_factory.mktemp("shallow")) + "/c"
    git(r, "clone", "-q", "--depth", "1", "file:///" + r.replace("\\", "/"), clone)
    return r, s, clone


def step(r, lines, cfg):
    put(r + "/forge/remote.json", json.dumps(dict({"origin": "o", "measure_cleared": None}, **cfg)))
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


@pytest.mark.parametrize("lines,cfg,code,text", ROWS)
def test_pre_push_irreversible(fx, lines, cfg, code, text):
    r, s, _ = fx
    cfg = {k: [s.get(x, x) for x in v] if isinstance(v, list) else v for k, v in cfg.items()}
    got = step(r, [(a, s.get(b, b), c, Z) for a, b, c in lines], cfg)
    assert got[0] == code and text.replace("{OR}", s["OR"][:12]) in got[1]
    assert lines != ROWS[0][0] or step(r, [], {})[0] == 0  # once: empty stdin passes even with no old_roots


def test_pre_push_shallow_and_unjudged(fx, monkeypatch):
    r, s, clone = fx
    assert "shallow clone" in step(clone, [(M, s["main"], M, Z)], OK)[1]  # K7
    monkeypatch.setattr(pp, "rungit", lambda *a: (128, "", "fatal: x"))  # an exit other than 0 and 1 is never a pass
    with pytest.raises(ss.Cannot, match="cannot judge: fatal"):
        pp.is_ancestor(r, s["OR"], s["holds"])


@pytest.fixture(scope="module")
def dirty(tmp_path_factory):
    r = mkrepo(tmp_path_factory.mktemp("dirty"))
    commit(r, "c1", {"a.txt": "1\n"})
    put(r + "/u.txt", "x\n")
    return r


# expected from: card B19's B14 rule 3 clause and K9 rows: wrappers looked through, 8 heads pass, 9 refused with the door
@pytest.mark.parametrize("cmd,want", [("timeout 60 git clean -fd", "a"), ("env X=1 nice -n 5 git clean -fd", "a"), ("git status", 0),
                                      ("env " * 8 + "git status", 0), ("env " * 9 + "git status", "w")])
def test_foreign_write_wrappers(dirty, cmd, want):
    got = fw.main_rule(pay("Bash", cwd=dirty, command=cmd))
    assert (got[1] if got else 0) == want and (want != "w" or got[2] == "run the git command without wrappers")
