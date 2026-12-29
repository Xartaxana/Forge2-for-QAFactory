# card: L-705ZSB
"""Three texts of a page: the rows of the phase 3 spec, section 4, and its edges. Pages are written one word per line."""
import collections
import concurrent.futures
import json
import os
import random
import re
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


# expected from: section 4, The guard (U2): a line that the result lacks is named, and so is one that stands though a side
# took it out
def test_lost():
    base, mine, theirs = page("a b c"), page("a b c own"), page("a c new")
    assert pm.lost(mine, base, theirs, page("a c own new")) == ((), (), ())
    assert pm.lost(mine, base, theirs, page("a b c own")) == ((("new", 1),), (("b", 1),), ())
    assert pm.lost(page("a n"), page("a"), page("a n n"), page("a n")) == ((("n", 1),), (), ())  # both added: the larger count
    assert pm.lost(page("b c r"), page("r b c r"), page("r b c"), page("b c")) == ((("r", 1),), (), ())  # both pages hold it
    assert pm.lost(b"b\n\n", b"\nb\n\n", b"\nb\n", b"b\n") == ((), (), ())  # the same of a blank line is formatting
    assert pm.lost(page("n a b"), page("a b"), page("a b n"), page("n a b n")) == ((), (), (("n", 1),))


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


# ---- the two JSON pages: "Bash[a b] Edit[a]" is one event with a group per matcher and a hook per word
def doc(spec):
    if not isinstance(spec, str):
        return spec
    groups = [{"matcher": matcher, "hooks": [{"command": c} for c in words.split()]}
              for matcher, words in re.findall(r"(\w+)\[([^\]]*)\]", spec)]
    return {"hooks": {"PreToolUse": groups}} if groups else {}


def raw(spec):
    return (json.dumps(doc(spec), indent=2) + "\n").encode()


def allow(*items):
    return {"permissions": {"allow": list(items)}}


def noted(note, *words):
    group = {"matcher": "Bash", "note": note, "hooks": [{"command": c} for c in words]}
    return {"hooks": {"PreToolUse": [group]}}


# expected from: phase 3 spec, section 4, the decision table: (base, project, release) -> the page under --keep-mine, whether it
# stops without it, and what the clashes name of the release
TABLE_ROWS = {
    "H1": ("Bash[a]", "Bash[a own]", "Bash[a2 t]", "Bash[own a2 t]"),
    "H2": ("Bash[a]", "Edit[a]", "Bash[a t]", "Edit[a] Bash[t]"),
    "H3-reworded": ("Bash[a]", "Edit[a]", "Bash[a2]", "Edit[a]", "a2"),
    "H3-gone": ("Bash[a]", "Edit[a]", "", "Edit[a]", ""),
    "H4": ("Bash[a]", "Edit[a]", "Agent[a]", "Edit[a]", "a"),
    "H5": ("Bash[a]", "Edit[a]", "Edit[a]", "Edit[a]"),
    "H6": ("Bash[a]", "Bash[a own]", "Agent[a]", "Bash[own] Agent[a]"),
    "H7-reworded": ("Bash[a]", "", "Bash[a2]", "", "a2"),
    "H7-moved": ("Bash[a]", "", "Agent[a]", "", "a"),
    "H8": ("Bash[a]", "", "Bash[a t]", "Bash[t]"),
    "H9": ("Bash[a]", "", "", ""),
    "H10-reworded": ("Bash[a]", "Bash[a1]", "Bash[a2]", "Bash[a1]", "a2"),
    "H10-gone": ("Bash[a]", "Bash[a1]", "", "Bash[a1]", ""),
    "H11": ("Bash[a b]", "Bash[b]", "Bash[a2 b2]", "Bash[b]", "a2 b2"),
    "H12": ("", "Bash[t]", "Bash[t]", "Bash[t]"),
    "H13": ("", "Edit[t]", "Bash[t]", "Edit[t]", "t"),
    "H14": ("Bash[a]", "Bash[a2 own]", "Bash[a2]", "Bash[a2 own]"),
    "H15": ("Bash[a]", "", "Bash[t]", "", "t"),
    "H16": ("Bash[a]", "Bash[a a]", "Bash[a t]", "Bash[a a t]"),
    "H17": ("Bash[a]", "Bash[a a]", "", "Bash[a a]", ""),
    "H18": ("Bash[a b]", "Bash[a b own]", "Bash[a]", "Bash[a own]"),
    "H19": ("Bash[a] Edit[a]", "Bash[a]", "Bash[a] Edit[a2]", "Bash[a]", "a2"),
    "H20": ("Bash[a]", "Edit[a]", "Agent[a] Bash[t]", "Edit[a] Bash[t]", "a"),
    "H21": ("Bash[a b]", "Bash[b own]", "Bash[b]", "Bash[b own]", ""),
    "removal-alone": ("Bash[a] Edit[b]", "Bash[a] Edit[b]", "Bash[a]", "Bash[a]"),
    "place-kept": ("Bash[a] Edit[b]", "Bash[a] Edit[b own]", "Bash[a2] Edit[b]", "Bash[a2] Edit[b own]"),  # step 5
    "G3-moved": (noted(1, "a"), doc("Edit[a]"), noted(2, "a"), doc("Edit[a]"), "a"),
    "K1": ({"model": "a"}, {"model": "b"}, {"model": "c"}, {"model": "b"}, "c"),
    "K2": (allow("x"), allow("x", "own"), allow("x2"), allow("own", "x2")),
    "K2a": (allow("x"), allow("x1"), allow("x2"), allow("x1"), "x2"),
    "K2-by-hand": (allow("x"), allow("x2"), allow("x2"), allow("x2")),
    "K2b": (allow("x"), allow(), allow("x", "y"), allow("y")),
    "K2c": ({"permissions": {}}, allow("p"), allow("r", "p"), allow("p", "r")),
    "K2d": (allow("x"), allow(), allow("x2"), allow(), "x2"),
    "K2e": (allow("x"), allow("x1"), allow(), allow("x1")),
    "K3-deleted": ({"k": 1}, {}, {"k": 2}, {}, "2"),
    "K3-reverse": ({"k": 1}, {"k": 2}, {}, {"k": 2}, ""),
    "K4": ({"a": 1}, {"a": 1, "z": 1}, {"new": 1, "a": 1}, {"a": 1, "z": 1, "new": 1}),
    "K5": ({"e": {"a": 1}}, {"e": {"a": 2}}, {"e": 3}, {"e": {"a": 2}}, "3"),
}


@pytest.mark.parametrize("row", TABLE_ROWS)
def test_json(row):
    base, mine, theirs, want, *named = TABLE_ROWS[row]
    texts = raw(mine), raw(base), raw(theirs)
    dry = pm.merge_json(*texts, False)
    got = pm.merge_json(*texts, True)
    assert json.dumps(json.loads(got.text)) == json.dumps(doc(want))  # the order counts, so as texts
    assert dry == (pm.Merged(None, got.clashes) if named else got)
    assert len(got.clashes) == len(named)
    if named:
        said = " ".join(got.clashes[0].theirs)
        assert all(word in said for word in named[0].split()) and bool(said) == bool(named[0]), said
    if doc(want) == doc(mine):
        assert got.text == texts[0]


# expected from: section 4 rows G1, G2, W1, W2, M1 and step 5, byte for byte
def test_json_bytes():
    empty = {"hooks": {"PreToolUse": [{"matcher": "Edit", "hooks": []}], "Stop": []}}
    got = pm.merge_json(raw(empty), raw({}), raw("Bash[t]"), False)  # G1: the project's empty group and event stay
    both = empty["hooks"]["PreToolUse"] + doc("Bash[t]")["hooks"]["PreToolUse"]
    assert json.loads(got.text)["hooks"] == {"PreToolUse": both, "Stop": []}
    same = raw("Bash[a b]")
    assert pm.merge_json(same, same, raw("Bash[b a]"), False) == (same, ())  # G2
    assert pm.merge_json(same, same, raw(empty), False).text != same  # the control: here the hooks do go
    mine = b'\xef\xbb\xbf{\r\n\t"z": "\xd0\xb6",\r\n\t"l": [1, 2]\r\n}\r\n'
    assert pm.merge_json(mine, raw({}), raw({}), False) == (mine, ())  # W2
    got = pm.merge_json(mine, raw({}), raw({"new": 1}), True)  # W1, and M1: the first meeting's base is {}
    assert got.text == '{\n\t"z": "\u0436",\n\t"l": [\n\t\t1,\n\t\t2\n\t],\n\t"new": 1\n}\n'.encode()


# expected from: section 4, "Shown", one line for each right: what the three pages do not all say
def test_json_rights_shown():
    clash, = pm.merge_json(raw(allow("w", "x1")), raw(allow("w", "x")), raw(allow("w", "x2", "y")), False).clashes
    said = [[line.split(": ")[1] for line in side] for side in clash[1:]]
    assert clash.line == 0 and said == [['"x1"'], ['"x"'], ['"x2"', '"y"']]


GOOD = raw("Bash[a]")
BAD = {"twice": b'{"a": 1, "a": 2}', "no-json": b"{", "empty": b"", "not-utf8": b'{"a": "\xff"}', "nan": b'{"a": NaN}',
       "surrogate": b'{"a": "\\ud800"}', "list": b"[]", "shape": b'{"hooks": {"Stop": [{"hooks": ["x"]}]}}'}


# expected from: section 4, rows B1 to B3 and step 6
@pytest.mark.parametrize("bad", BAD)
def test_json_refused(bad):
    for at, door in enumerate(("door: mend it", "door: put the release's file in whole", "door: take another release")):
        texts = [GOOD] * 3
        texts[at] = BAD[bad]
        with pytest.raises(pm.Cannot, match="p.json, %s is no hook file: .*%s" % (pm.NAMES[at], door)):
            pm.merge_json(*texts, True, "p.json")


def test_json_read_back():  # 1e400 reads as infinity, which no page may be written with
    with pytest.raises(pm.Cannot, match="does not read back.*door: "):
        pm.merge_json(b'{"a": 1e400}', b"{}", b'{"b": 1}', False)


PLACES = [(event, matcher) for event in ("Pre", "Post") for matcher in ("Bash", "Edit", "Agent")]


def invented(rng, groups, rights, tag):
    """One side's few changes of the base: hooks added, deleted, moved, reworded or copied; a right added or taken out."""
    groups, rights = {place: list(words) for place, words in groups.items()}, list(rights)
    for _ in range(rng.randint(1, 3)):
        act, to = rng.choice("add del move word copy right".split()), rng.choice(PLACES)
        full = [place for place in groups if groups[place]]
        if act == "right":
            if rights and rng.random() < .5:
                rights.pop(rng.randrange(len(rights)))
            else:
                rights.append(tag)
        elif act == "add" or not full:
            groups.setdefault(to, []).append(rng.choice("xyz") + rng.choice(["", tag]))
        else:
            place = rng.choice(full)
            word = groups[place].pop(rng.randrange(len(groups[place])))
            if act in ("move", "copy"):
                groups.setdefault(to, []).append(word)
            if act in ("word", "copy"):
                groups[place].append(word + tag if act == "word" else word)
    return groups, rights


def page_of(groups, rights):
    events = {}
    for (event, matcher), words in groups.items():
        if words:
            events.setdefault(event, []).append({"matcher": matcher, "hooks": [{"command": w} for w in words]})
    return raw({"permissions": {"allow": rights}, "hooks": events})


def stands(text):
    """({(hook, event, matcher): how many}, the rights) of a page, read without the tool."""
    page = json.loads(text)
    found = collections.Counter((h["command"], event, group["matcher"]) for event, groups in page.get("hooks", {}).items()
                                for group in groups for h in group["hooks"])
    return found, set(page["permissions"]["allow"])


# expected from: section 10, the properties of 300 seeded pages with keep_mine (U1, U2)
def test_json_random():
    rng, stops = random.Random(11), 0
    for trial in range(300):
        base = {}
        for word in "abcd":
            base.setdefault(rng.choice(PLACES), []).append(word)
        rights = ["p", "q", "r"]
        sides = [invented(rng, base, rights, "1"), (base, rights), invented(rng, base, rights, "2")]
        mine, old, theirs = (page_of(*side) for side in sides)
        got = pm.merge_json(mine, old, theirs, True)
        (m, mr), (b, br), (t, tr), (o, out) = (stands(x) for x in (mine, old, theirs, got.text))
        stops += bool(got.clashes)
        named = " ".join(line for clash in got.clashes for line in clash.theirs)
        for hook in {key[0] for key in m | b | t | o}:
            of = lambda side: {key: n for key, n in side.items() if key[0] == hook}
            if of(m) != of(b):
                assert of(o) == of(m), (trial, hook)
        for key in t - b:
            assert o[key] or '"command": "%s"' % key[0] in named, (trial, key)
        assert not set(o) - set(m) - set(t), trial
        assert mr - br <= out and not (br - mr) & out and out <= mr | tr, trial
        assert all(x in out or '"%s"' % x in named for x in tr - br - (br - mr)), trial
        assert pm.merge_json(got.text, theirs, theirs, True) == (got.text, ()), trial
    assert 50 < stops < 250  # the generator reaches both outcomes
