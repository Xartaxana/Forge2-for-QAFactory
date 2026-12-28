# card: L-705ZSB
"""Three texts of a page: the rows of the phase 3 spec, section 4, and its edges. Pages are written one word per line."""
import concurrent.futures
import os
import random
import subprocess
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
import journal
import page_merge as pm


def page(words):
    return "".join(w + "\n" for w in words.split()).encode()


def sides(*words):
    return tuple(tuple(w.split()) for w in words)


# expected from: phase 3 spec, section 4, rows L1 to L11 and L8a; want: the joined page, or each clash as (mine, base, theirs)
@pytest.mark.parametrize("base,mine,theirs,want", [
    pytest.param("a b c d e f", "a b c d e f", "a C d x f1 f2", "a C d x f1 f2", id="L1"),
    pytest.param("a b c d e f", "a C d x f1 f2", "a b c d e f", "a C d x f1 f2", id="L2"),
    pytest.param("a b c", "a B c", "a B c", "a B c", id="L3"),
    pytest.param("a b c", "a M c", "a T c", [sides("M", "b", "T")], id="L4"),
    pytest.param("a b c", "a M c", "a c", [sides("M", "b", "")], id="L5"),
    pytest.param("a b c d e", "a M c d e", "a c d b e", [sides("M", "b", "")], id="L6"),
    pytest.param("a b c", "a c", "a T c", [sides("", "b", "T")], id="L7"),
    pytest.param("a b c", "a c", "a c", "a c", id="L8"),
    pytest.param("a b c d e", "a c d e", "a c d b e", "a c d b e", id="L8a"),
    pytest.param("a b", "a b M", "a b T", [sides("M", "", "T")], id="L9"),
    pytest.param("a b c d", "a c d", "a b C d", [sides("c", "b c", "b C")], id="L10-deleted-above"),
    pytest.param("a b c", "a M b c", "a B c", [sides("M b", "b", "B")], id="L10-own-above"),
    pytest.param("x y x y", "x y x M", "x y x y", "x y x M", id="L11"),
    pytest.param("a b c d", "a M c d", "a b T d", "a M T d", id="neighbours"),
])
def test_lines(base, mine, theirs, want):
    got = pm.merge(page(mine), page(base), page(theirs), False)
    if isinstance(want, str):
        assert (got.text, got.clashes) == (page(want), ())
    else:
        assert got.text is None and [c[1:] for c in got.clashes] == want


# expected from: the spec's section 10 (the clashes are the places both sides changed, else the wanted text) and section 4 step 5
# (keep_mine equals `git merge-file --ours`); the changes stand on every other line, so no two places are neighbours
def test_random(tmp_path):
    rng = random.Random(7)
    base = ["line %d" % i for i in range(40)]

    def change(at, side):
        return rng.choice([[base[at] + " " + side], [], [base[at], "new %d %s" % (at, side)], [base[at] + " alike"]])

    def joined(edits):
        return "".join(x + "\n" for i, line in enumerate(base) for x in edits.get(i, [line])).encode()

    end = pm.SEPARATOR.encode() + b"\n"  # git's own --ours on the pages as measured: the separator after every line

    def run(trial, mine, theirs):
        """1 where keep_mine stops because git's own answer lacks a line that all three pages hold, else 0."""
        texts = joined(mine), joined({}), joined(theirs)
        both = {}  # a reworded line and a line added under it are two places: the separator between them stays
        for at in set(mine) & set(theirs):
            for one, other in ((mine[at], theirs[at]), (theirs[at], mine[at])):
                if len(one) == 2 and len(other) == 1:
                    both[at] = [other[0], one[1]]
        clashed = sorted(at for at in set(mine) & set(theirs) if mine[at] != theirs[at] and at not in both)
        got = pm.merge(*texts, False)
        assert len(got.clashes) == len(clashed), trial
        for at, clash in zip(clashed, got.clashes):
            for edits, held in ((mine, clash.mine), (theirs, clash.theirs)):
                assert set(edits[at]) - {base[at]} <= set(held), trial
            assert texts[0].decode().split("\n")[clash.line - 1:][:len(clash.mine)] == list(clash.mine), trial
        if not clashed:
            assert got.text == joined({**mine, **theirs, **both}), trial
        (tmp_path / str(trial)).mkdir()
        for name, raw in zip(pm.NAMES, texts):
            (tmp_path / str(trial) / name).write_bytes(raw.replace(b"\n", b"\n" + end))
        ours = subprocess.run(["git", "merge-file", "-p", "--ours", *pm.NAMES], cwd=tmp_path / str(trial), capture_output=True)
        want = ours.stdout.replace(b"\r\n", b"\n").replace(end, b"")
        try:
            assert pm.merge(*texts, True).text == want, trial
        except pm.Cannot:
            kept = set.intersection(*(set(x.split(b"\n")) for x in texts))
            assert kept - set(want.split(b"\n")), trial
            return 1
        return 0

    edits = [tuple({at: change(at, side) for at in rng.sample(range(0, 40, 2), 6)} for side in ("mine", "theirs"))
             for _ in range(60)]
    with concurrent.futures.ThreadPoolExecutor(8) as pool:  # a git call each: one after another is past the file's 10 s
        astray = list(pool.map(run, range(60), *zip(*edits)))
    assert sum(astray) == 1  # trial 13: the release deleted line 14, git lays that over line 13


# expected from: the dispatch: a case the spec does not name stops; no side removed or repeated the named line. A blank line
# is formatting, so its loss does not stop
@pytest.mark.parametrize("base,mine,theirs,line", [
    pytest.param("a b c d", "a b c2 d", "a n b d", "b", id="neighbour-lost"),
    pytest.param("c i h", "c m h", "i h t c", "c", id="moved-line-twice"),
    pytest.param("r b c r", "b c r", "r b c", "r", id="each-side-took-out-another-copy"),
    pytest.param("a . c d", "a . c2 d", "a n . d", None, id="blank-lost"),
])
def test_astray(base, mine, theirs, line):
    texts = [page(x).replace(b".", b"") for x in (mine, base, theirs)]
    if line is None:
        assert b"\n\n" not in pm.merge(*texts, True).text
    else:
        with pytest.raises(pm.Cannot, match="no side did: %s;" % line):
            pm.merge(*texts, True)


def hooks(*commands):
    entries = ", ".join('{"command": "%s"}' % c for c in commands)
    return ('{"hooks": {"Stop": [{"hooks": [%s]}]}}' % entries).encode()


# expected from: section 4, The guard (U2): a line or an added hook entry that the result lacks is named, and so is a line that
# stands though a side took it out; a JSON result has no key twice
def test_lost():
    base, mine, theirs = page("a b c"), page("a b c own"), page("a c new")
    assert pm.lost(mine, base, theirs, page("a c own new")) == ((), (), ())
    assert pm.lost(mine, base, theirs, page("a b c own")) == ((("new", 1),), (("b", 1),), ())
    assert pm.lost(page("a n"), page("a"), page("a n n"), page("a n")) == ((("n", 1),), (), ())  # both added: the larger count
    assert pm.lost(page("b c r"), page("r b c r"), page("r b c"), page("b c")) == ((("r", 1),), (), ())  # both pages hold it
    assert pm.lost(b"b\n\n", b"\nb\n\n", b"\nb\n", b"b\n") == ((), (), ())  # the same of a blank line is formatting
    assert pm.lost(page("n a b"), page("a b"), page("a b n"), page("n a b n")) == ((), (), (("n", 1),))
    old, both = hooks("old"), hooks("old", "theirs")
    assert pm.json_fault(hooks("mine", "old"), old, both, hooks("mine", "old", "theirs")) == ""
    assert pm.json_fault(hooks("mine", "old"), old, both, hooks("old", "theirs")) == 'hook entry gone: Stop {"command": "mine"}'
    narrow, wide = (old.replace(b'{"hooks": [{', b'{"matcher": "%s", "hooks": [{' % word) for word in (b"Edit", b"Bash"))
    assert pm.json_fault(narrow, wide, wide, wide) == 'hook entry gone: Stop {"matcher": "Edit"} {"command": "old"}'
    assert "duplicate key" in pm.json_fault(old, old, old, b'{"hooks": {}, "hooks": {}}')


# expected from: section 4 steps 1 to 3 and the dispatch's edges: endings and a UTF-8 mark, a marker-like line, an empty text,
# and the person's git environment change nothing
def test_edges(monkeypatch):
    monkeypatch.setenv("GIT_DIR", "no-such-folder")
    bar = "=" * 60
    got = pm.merge(b"\xef\xbb\xbfa\r\nb\r\n" + bar.encode(), page("a b " + bar), page("a T " + bar), False)
    assert got == (b"\xef\xbb\xbfa\nT\n" + bar.encode() + b"\n", ())
    got = pm.merge(page("a M c"), page("a %s c" % bar), page("a T c"), True)  # the marker-like line inside a clash
    assert got == (page("a M c"), ((2, ("M",), (bar,), ("T",)),))
    assert pm.merge(b"", b"", b"", False) == (b"", ())
    texts = page("a M c own"), page("a b c"), page("a T C")
    assert pm.counts(*texts, pm.merge(*texts, True).clashes) == (1, 1, 1)  # C comes, own is yours, the line b waits


@pytest.mark.parametrize("bad", [b"\xff", b"a\0", pm.SEPARATOR.encode()])
def test_cannot_text(bad):
    with pytest.raises(pm.Cannot, match="p.md, theirs"):
        pm.merge(b"a\n", b"a\n", bad, False, "p.md")


# expected from: the dispatch's edge "git absent, or a git without --diff3 or --marker-size: Cannot, with its version"
def test_cannot_git(monkeypatch):
    def old(root, args, timeout=30, ok=(0,)):
        return (0, "git version 1.6.0\n", "") if args == ["--version"] else (None, None, "unknown option `diff3'")

    monkeypatch.setattr(journal, "git_rc", old)
    with pytest.raises(pm.Cannot, match="git version 1.6.0.*diff3"):
        pm.merge(b"a\n", b"a\n", b"a\n", False)
