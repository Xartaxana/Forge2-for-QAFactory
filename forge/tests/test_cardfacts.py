# card: B11
"""A card's state from the facts; expected values: the rows of the table of judge in the node "the state is computed"
(row numbers below are its own), an edge of the dispatch where a row says so, never a run of the code."""
import subprocess

import pytest

import test_worklist as tw
from test_worklist import box, git_template  # noqa: F401 -- the fixtures
import cardfacts  # noqa: E402 -- test_worklist put forge/tools on the path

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
    "question": ([], [C("aaa", 3, "done: L-70")], {"kind": "question"}, "open", {}, []),
}


@pytest.mark.parametrize("journal_,commits,more,state,fields,keys", ROWS.values(), ids=list(ROWS))
def test_judge(journal_, commits, more, state, fields, keys):
    rec = dict({"id": "L-70", "kind": "task", "state": "open", "created": T % 0}, **more)
    closed = {"id": "L-9", "state": "done", "created": T % 0, "history": [{"from": "open", "to": "done", "date": T % 3}]}
    got, now = cardfacts.judge(rec, cardfacts.collect(journal_).get("L-70", []), commits, [rec, closed])
    assert (got.get("state", rec["state"]), [n["key"] for n in now]) == (state, keys)
    assert {k: got.get(k) for k in fields} == fields


def test_in_one_repository(box):  # noqa: F811
    live, idle = box.add("live"), box.add("idle", "--new")
    tw.repo(box)
    g = lambda *a, at=5: subprocess.run(["git", "-C", box.root, "-c", "user.name=t", "-c", "user.email=t@t"] + list(a), capture_output=True, check=True,
                                        text=True, env=dict(tw.os.environ, GIT_COMMITTER_DATE="2030-01-01T0%d:00:00Z" % at)).stdout.strip()
    trunk = g("branch", "--show-current")
    g("branch", "-m", trunk, "main")

    def commit(name):
        open(tw.os.path.join(box.root, name), "w").write(name)
        g("add", name)
        g("commit", "-q", "-m", name + " (t-1)")
        return g("rev-parse", "HEAD")

    def log(*rows):
        tw.os.makedirs(tw.os.path.join(box.root, "logs", "journal"), exist_ok=True)
        with open(tw.os.path.join(box.root, "logs", "journal", "s1.jsonl"), "a") as fh:
            fh.writelines(tw.json.dumps(dict(o, ts="2030-01-01T0%d:00:00Z" % n)) + "\n" for n, o in rows)

    def prepare(task, card):
        return (1, {"task": task, "event": "prepare", "role": "builder", "work": card, "owns": ["w.py"]})

    def launch(task):
        return (2, {"task": task, "event": "dispatch", "note": "role:builder handle:x"})

    log(prepare("t-2", idle), launch("t-2"), (3, {"task": "t-2", "event": "reject"}), prepare("t-3", live), launch("t-3"))
    assert box("--session", "other", "set", live, "--note", "x")[0] == 2
    assert box("--session", "other", "set", idle, "--note", "x")[0] == 0
    words = tw.WORDS["records"] + [{"id": "W-9", "kind": "word", "words": live}]
    tw.json.dump(dict(tw.WORDS, records=words), open(tw.os.path.join(box.root, "forge", "owner-words.yaml"), "w"))
    code, out = box("check", "--base", "HEAD")
    assert code == 0 and "%s: named by W-9 of this change, held by s1" % live in out, out
    card = box.add("the card", "--new")
    g("checkout", "-q", "-b", "w/t-1")
    head = commit("w.py")
    log(prepare("t-1", card), launch("t-1"), (3, {"task": "t-1", "event": "accept", "done": [card], "head": head}))
    g("commit", "-q", "--amend", "-m", "rebuilt (t-1)")
    g("checkout", "-q", "main")
    g("merge", "-q", "--no-ff", "-m", "m", "w/t-1", at=6)
    g("branch", "-q", "-D", "w/t-1")
    assert "%s done" % card in box("list", "--all")[1]
