# card: B11
"""A card's state from the facts; expected values: the rows of the table of judge in the node "the state is computed"
(row numbers below are its own) and its restated rules, an edge of the dispatch where a row says so, never a run of the code."""
import itertools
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
CRITIC = [P("t-3", role="critic"), D(4, "t-3", role="critic"), A(5, "t-3", head="")]
OPENED = [{"from": "held", "to": "open", "date": T % 6}]
ROWS = {  # name: (journal, commits, record fields, state, state fields, keys of `now`)
    "1": (SAID, [C()], {}, "done", {"commit": "aaa"}, []),
    "1a": (SAID, [C("bbb", 5, "review of t-1", BOOK)], {}, "in_work", {}, ["not_landed"]),
    "1b": ([P("t-0"), D(2, "t-0"), A(2, "t-0", done=(), head="zzz")] + SAID, [C()], {}, "in_work", {}, ["not_landed"]),
    "1c": (SAID + [D(5), A(6, done=(), head="ccc")], [C()], {}, "in_work", {}, ["accepted"]),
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
    # edge 2: a later `left` is a doubt on a `done:` line
    "left after line": (RUN + [A(5, done=(), left="more")], [C("bbb", 3, "done: L-70")], {}, "in_work", {}, ["left"]),
    # edge 1: a reject after the accept; the same card before and after it is settled; edge 2: an accept that found no branch
    "late reject": (SAID + [E(5, "t-1", "reject")], [C()], {}, "in_work", {}, ["rejected"]),
    "accepted again": (SAID + [E(5, "t-1", "reject"), A(6, done=(), head="ccc")], [C("ccc", 5)], {}, "in_work", {}, ["accepted"]),
    "rejected earlier task": ([P("t-0"), D(1, "t-0"), A(2, "t-0", done=(), head="zzz"), E(3, "t-0", "reject")] + SAID, [C()], {}, "done", {}, []),
    "settled": ([P("t-0"), D(1, "t-0"), A(4, "t-0", done=(), head="zzz"), P(), D(1), A(5)], [C()],
                {"state": "in_work", "history": [{"from": "held", "to": "open", "date": T % 2}, {"from": "open", "to": "in_work", "date": T % 5,
                                                  "note": "by the facts: t-1 accepted, not in main"}]}, "in_work", {}, ["not_landed"]),
    "no head": (SAID + [A(6, done=(), head="")], [C()], {}, "done", {"commit": "aaa"}, []),
    "round 2 no head": (SAID + [D(5), A(6, done=(), head="")], [C()], {}, "in_work", {}, ["accepted"]),
    "round 2 done, no head": (SAID + [D(5), A(6, head="")], [C()], {}, "in_work", {}, ["not_landed"]),
    "said again": (SAID + [E(5, "t-1", "reject"), A(7, done=(), head="ccc")], [C("ccc", 6)], {"history": OPENED}, "open", {}, ["accepted"]),
    "early commit": (RUN + [E(3, "t-1", "reject"), D(5), A(6, head="zzz")], [C("bbb", 4, "t-1", CODE)], {}, "in_work", {}, ["not_landed"]),
    "holder": (RUN, [], {"state": "in_work", "by": "sb"}, "in_work", {"by": None}, ["live"]),  # nothing to settle: a typed hold stands
    "held line": ([], [C("bbb", 3, "done: L-70")], {"state": "held", "history": [{"from": "open", "to": "held", "date": T % 6}]}, "held", {},
                  ["held_landed"]),
    "question": ([], [C("aaa", 3, "done: L-70")], {"kind": "question"}, "open", {}, []),
    "line then reject": (RUN + [E(5, "t-1", "reject")], [C("bbb", 3, "done: L-70")], {}, "in_work", {}, ["rejected"]),
    "held reopened": ([], [C("bbb", 3, "done: L-70")], {"state": "held", "history": [
        {"from": "done", "to": "open", "date": T % 5}, {"from": "open", "to": "held", "date": T % 6}]}, "held", {}, []),
    # the third review, M1 to M6; a critic's reject is no doubt; the plan review, F1 to F6
    "M1": (SAID + [E(5, "t-1", "reject"), P("t-2"), D(5, "t-2"), A(6, "t-2", done=(), left="more"), A(7, done=(), head="ccc")],
           [C("ccc", 6)], {}, "in_work", {}, ["left"]),
    "M2": (RUN + [E(5, "t-1", "reject"), D(6), A(7, head="zzz")], [C("bbb", 3, "done: L-70")], {}, "in_work", {}, ["not_landed"]),
    "M3": (SAID + [D(5, role="critic"), A(6, done=(), head="")], [C()], {}, "done", {"commit": "aaa"}, []),
    "M3 commit": (RUN + [D(4, role="critic"), A(5, head="")], [C("bbb", 3, "x (t-1)", CODE)], {}, "done", {"commit": "bbb"}, []),
    "M5": (SAID + [D(5), A(7, done=(), head="ccc")], [C("ccc", 6), C()], {}, "in_work", {}, ["accepted"]),
    "M6": (TWO + [E(6, "t-2", "reject")], [C()], {}, "in_work", {}, ["rejected"]),
    "M6 line": ([P(), D(5), A(7, head="zzz")], [C("bbb", 3, "done: L-70")], {}, "in_work", {}, ["not_landed"]),
    "critic rejected": ([P(role="critic"), D(role="critic"), E(5, "t-1", "reject")], [C("bbb", 3, "done: L-70")], {}, "done", {}, []),
    "F1": (RUN + [A(3, done=(), left="more", head="zzz")], [C("bbb", 5, "done: L-70")], {}, "in_work", {}, ["not_landed"]),
    "F2": (RUN + [E(4, "t-1", "reject"), A(5, head="")], [C("bbb", 3, "x (t-1)", CODE)], {}, "in_work", {}, ["not_landed"]),
    "F3": (RUN + [A(3, done=(), left="review")] + CRITIC, [C()], {}, "done", {"commit": "aaa"}, []),
    "F3 alone": (CRITIC, [C()], {}, "in_work", {"since": T % 5}, ["not_landed"]),
    "F3 rejected": (SAID + [E(4, "t-1", "reject")] + CRITIC, [C()], {}, "in_work", {}, ["not_landed"]),  # in the second of its accept
    "F4": (SAID + [P("t-2", role="designer"), D(3, "t-2", role="designer"), E(5, "t-2", "reject")], [C()], {}, "in_work", {}, ["rejected"]),
    "F5": (RUN + [A(3, done=(), left="more", head="zzz"), P("t-2"), D(7, "t-2"), A(9, "t-2")], [C(h=8)], {"history": OPENED}, "in_work", {},
           ["not_landed"]),
    "F6": (SAID + [A(5, done=())], [], {}, "in_work", {}, ["not_landed"]),
    # edge 2: one second; edge 3: a card another task named; edge 8: a line from before the word
    "one second": (SAID + [P("t-2"), D(3, "t-2"), E(4, "t-2", "reject")], [C()], {}, "in_work", {}, ["rejected"]),
    "taken back": ([P("t-9", "L-9"), D(2, "t-9"), A(4, "t-9", done=("L-9", "L-70")), E(5, "t-9", "reject")], [C()], {}, "in_work", {}, ["rejected"]),
    "bare": (RUN + [A(done=(), head="")], [C()], {}, "in_work", {}, ["accepted"]),
    # spec board-conditions B, edges 8 and 9; a record with no `for` is the lead's: every row above
    "for architect": ([], [], {"for": "architect"}, "open", {}, ["waits_for:architect"]),
    "for owner, unread": ([], None, {"for": "owner"}, "open", {}, ["waits_for:owner", "main_unread"]),
    "owner, live": (CRITIC[:2], [], {"for": "owner"}, "open", {}, ["live"]),
    "owner, a date": ([], [], {"for": "owner", "redecide": "2027-01-05"}, "open", {}, []),
    "owner, held": ([], [], {"for": "owner", "state": "held"}, "held", {}, []),
}


@pytest.mark.parametrize("journal_,commits,more,state,fields,keys", ROWS.values(), ids=list(ROWS))
def test_judge(journal_, commits, more, state, fields, keys):
    rec = dict({"id": "L-70", "kind": "task", "state": "open", "created": T % 0}, **more)
    closed = {"id": "L-9", "state": "done", "created": T % 0, "history": [{"from": "open", "to": "done", "date": T % 3}]}
    got, now = cardfacts.judge(rec, cardfacts.collect(journal_).get("L-70", []), commits, [rec, closed])
    assert (got.get("state", rec["state"]), [":".join(filter(None, (n["key"], n.get("who")))) for n in now]) == (state, keys)
    assert {k: got.get(k) for k in fields} == fields


def test_done_in_every_order():
    """Rule 2 over every order of up to four events of two builder tasks: event i is at hour 2i, the tip of an accept is an hour
    older; `tips` are the tasks whose newest accepted tip is in main, `old` puts there a commit of each task older than its accept."""
    kinds = [(what, t) for t in ("t-1", "t-2") for what in ("round", "reject", "done", "left")] + [("line", "")]
    for seq in (s for n in range(1, 5) for s in itertools.product(kinds, repeat=n)):
        last = {t: (what, i) for i, (what, t) in enumerate(seq, 1)}
        accepted = {t: i for t, (what, i) in last.items() if what in ("done", "left")}
        named = max([i for i, (what, _) in enumerate(seq, 1) if what in ("done", "line")], default=0)
        against = max([i for i, (what, _) in enumerate(seq, 1) if what not in ("done", "line")], default=0)
        lines = [P(), P("t-2")] + [
            D(2 * i, t) if what == "round" else E(2 * i, t, what) if what == "reject" else
            A(2 * i, t, head="%s@%d" % (t, i), **({} if what == "done" else {"done": (), "left": "more"}))
            for i, (what, t) in enumerate(seq, 1) if t]
        cards = cardfacts.collect(sorted(lines, key=lambda e: e[0])).get("L-70", [])
        for tips, old in itertools.product(([], ["t-1"], ["t-2"], ["t-1", "t-2"]), (False, True)):
            main = [C("line", 2 * i, "done: L-70") for i, (what, _) in enumerate(seq, 1) if what == "line"]
            main += [C("%s@%d" % (t, i), 2 * i - 1, "tip") for t, i in accepted.items() if t in tips]
            main += [C("old", 2 * i - 1, "work (%s)" % t, CODE) for t, i in accepted.items() if old]
            got = cardfacts.judge({"id": "L-70", "kind": "task", "state": "open", "created": T % 0}, cards, main, [])[0].get("state")
            want = named > against and set(accepted) <= set(tips) and "round" not in [what for what, _ in last.values()]
            assert (got == "done") == want, (seq, tips, old)


# expected from: the restated node (N3b): at most 1,000 commits a call, for the command line of Windows; a call that fails gives no paths
@pytest.mark.parametrize("count,calls,fails,why", [(1000, [1000], 0, ""), (1001, [1000, 1], 0, ""), (1001, [1000, 1], 2, "git exit 128")])
def test_paths_are_asked_in_calls(monkeypatch, count, calls, fails, why):
    seen = []

    def git_text(root, args, timeout=30):
        ids = args[args.index("--format=%x1e%H%x1f") + 1:]
        seen.append(len(ids))
        return (None, "git exit 128") if len(seen) == fails else ("".join("\x1e%s\x1f\n%s.py\0" % (i, i) for i in ids), "")
    monkeypatch.setattr(cardfacts.journal, "git_text", git_text)
    commits = [{"sha": "%020d" % n, "paths": None} for n in range(count)]
    assert (cardfacts.add_paths("r", commits), seen) == (why, calls)
    assert why or commits[-1]["paths"] == [commits[-1]["sha"] + ".py"]
