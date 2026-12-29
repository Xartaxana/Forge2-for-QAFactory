# card: B11
"""A card's state from the facts; expected values: the rows of the table of judge in the node "the state is computed"
(row numbers below are its own), an edge of the dispatch where a row says so, never a run of the code."""
import os
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "tools"))
cardfacts = __import__("cardfacts")

T = "2026-12-02T%02d:00:00Z"
CODE, BOOK = "forge/tools/a.py", "forge/specs/reviews/r.md"


def E(h, task, event, s="s1", **o):  # a journal.load entry
    return (T % h, s + ".jsonl", 1, "", dict(o, ts=T % h, task=task, event=event))


def P(task="t-1", card="L-70", role="builder", owns=CODE):
    return E(1, task, "prepare", role=role, work=card, owns=[owns])


def D(h=2, task="t-1", role="builder", **kw):
    return E(h, task, "dispatch", note="role:%s handle:x" % role, **kw)


def A(h=4, task="t-1", done=("L-70",), head="aaa", **kw):
    return E(h, task, "accept", done=list(done), head=head, **kw)


def C(sha="aaa", h=3, msg="work", *paths):
    return cardfacts.commit(sha, T % h, False, msg, list(paths))


RUN = [P(), D()]
SAID = RUN + [A()]
TWO = SAID + [P("t-2"), D(5, "t-2")]
OPENED = [{"from": "held", "to": "open", "date": T % 6}]
ROWS = {  # name: (journal, commits, record fields, state, state fields, keys of `now`)
    "1": (SAID, [C()], {}, "done", {"commit": "aaa"}, []),
    "1a": (SAID, [C("bbb", 5, "review of t-1", BOOK)], {}, "in_work", {}, ["not_landed"]),
    "1b": ([P("t-0"), D(2, "t-0"), A(2, "t-0", done=(), head="zzz")] + SAID, [C()], {}, "in_work", {}, ["not_landed"]),
    "1c": (SAID + [D(5), A(6, done=(), head="ccc")], [C()], {}, "in_work", {}, ["not_landed"]),
    "1d": ([P("t-9", "L-9"), D(2, "t-9"), A(task="t-9")], [C()], {}, "done", {"commit": "aaa"}, []),
    "2": (SAID, [], {}, "in_work", {"by": "s1", "since": T % 2}, ["not_landed"]),
    "3": (TWO, [C()], {}, "in_work", {}, ["live"]),
    "4": (SAID + [A(5, done=(), left="more")], [C()], {}, "in_work", {}, ["left"]),
    "5": (RUN, [], {"state": "held"}, "held", {}, ["live"]),
    "6": (SAID, [C()], {"history": OPENED}, "open", {}, []),
    "8": (SAID, None, {}, "in_work", {}, ["main_unread"]),
    "9": (RUN, [], {"probe": {"action": "x"}}, "in_work", {"by": "s1", "since": T % 2}, ["live"]),
    "10": ([P(role="critic"), D(role="critic")], [], {}, "open", {}, ["live"]),
    "12": (RUN + [E(3, "t-1", "reject")], [], {}, "in_work", {}, ["rejected"]),
    "13": ([], [C("aaa", 3, "done: L-701")], {}, "open", {}, []),
    "13 whole": ([], [C("aaa", 3, "x\ndone: L-7, L-70")], {}, "done", {"commit": "aaa"}, []),
    "14": ([], [C("aaa", 3, "L-70 step", CODE)], {}, "open", {}, ["named"]),
    "14 list": ([], [C("aaa", 3, "L-70 step", "forge/worklist.yaml")], {}, "open", {}, []),
    "15": (SAID, [C("bbb", 5, "again (t-1)", CODE)], {}, "done", {"commit": "bbb"}, []),
    "17": ([], [], {"probe": {"action": "after L-9"}}, "open", {}, ["waits_closed"]),
    # edge 2: a head made before the launch holds none of the task's work; a later `left` is a doubt on a `done:` line
    "old head": (SAID, [C(h=1)], {}, "in_work", {}, ["not_landed"]),
    "left after line": (RUN + [A(5, done=(), left="more")], [C("bbb", 3, "done: L-70")], {}, "in_work", {}, ["left"]),
    # edge 1: a reject after the accept; the same card before and after it is settled; edge 2: an accept that found no branch
    "late reject": (SAID + [E(5, "t-1", "reject")], [C()], {}, "in_work", {}, ["rejected"]),
    "accepted again": (SAID + [E(5, "t-1", "reject"), A(6, done=(), head="ccc")], [C("ccc", 5)], {}, "done", {"commit": "ccc"}, []),
    "rejected earlier task": ([P("t-0"), D(1, "t-0"), A(2, "t-0", done=(), head="zzz"), E(3, "t-0", "reject")] + SAID, [C()], {}, "done", {}, []),
    "settled": ([P("t-0"), D(1, "t-0"), A(4, "t-0", done=(), head="zzz"), P(), D(1), A(5)], [C()],
                {"state": "in_work", "history": [{"from": "held", "to": "open", "date": T % 2}, {"from": "open", "to": "in_work", "date": T % 5,
                                                  "note": "by the facts: t-1 accepted, not in main"}]}, "in_work", {}, ["not_landed"]),
    "no head": (SAID + [A(6, done=(), head="")], [C()], {}, "done", {"commit": "aaa"}, []),
    "round 2 no head": (SAID + [D(5), A(6, done=(), head="")], [C()], {}, "in_work", {}, ["not_landed"]),
    "said again": (SAID + [E(5, "t-1", "reject"), A(7, done=(), head="ccc")], [C("ccc", 6)], {"history": OPENED}, "done", {"commit": "ccc"}, []),
    "early commit": (RUN + [E(3, "t-1", "reject"), D(5), A(6, head="zzz")], [C("bbb", 4, "t-1", CODE)], {}, "in_work", {}, ["not_landed"]),
    "holder": (RUN, [], {"state": "in_work", "by": "sb"}, "in_work", {"by": None}, ["live"]),  # nothing to settle: a typed hold stands
    "held line": ([], [C("bbb", 3, "done: L-70")], {"state": "held"}, "held", {}, ["held_landed"]),
    "question": ([], [C("aaa", 3, "done: L-70")], {"kind": "question"}, "open", {}, []),
    "line then reject": (RUN + [E(5, "t-1", "reject")], [C("bbb", 3, "done: L-70")], {}, "in_work", {}, ["rejected"]),
    "held reopened": ([], [C("bbb", 3, "done: L-70")], {"state": "held", "history": [
        {"from": "done", "to": "open", "date": T % 5}, {"from": "open", "to": "held", "date": T % 6}]}, "held", {}, []),
}


@pytest.mark.parametrize("journal_,commits,more,state,fields,keys", ROWS.values(), ids=list(ROWS))
def test_judge(journal_, commits, more, state, fields, keys):
    rec = dict({"id": "L-70", "kind": "task", "state": "open", "created": T % 0}, **more)
    closed = {"id": "L-9", "state": "done", "created": T % 0, "history": [{"from": "open", "to": "done", "date": T % 3}]}
    got, now = cardfacts.judge(rec, cardfacts.collect(journal_).get("L-70", []), commits, [rec, closed])
    assert (got.get("state", rec["state"]), [n["key"] for n in now]) == (state, keys)
    assert {k: got.get(k) for k in fields} == fields
