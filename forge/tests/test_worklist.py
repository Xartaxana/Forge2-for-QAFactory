# card: B11
"""worklist.py against fixture lists in a temp root; expected values come from the card's keys and plan records 22:20,
22:40, 22:50 (named per row), never from a run of the code."""
import json
import os
import shutil
import subprocess
import sys

import pytest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "..", "tools"))
import journal  # noqa: E402
import worklist as wl  # noqa: E402

REPO = os.path.dirname(os.path.dirname(HERE))
WORDS = {"schema": "words/2", "records": [
    {"id": "W-1", "kind": "word"}, {"id": "W-2", "kind": "word"}, {"id": "W-3", "kind": "word", "supersedes": "W-2"},
    {"id": "D-1", "kind": "decision"}]}


_SHARED = {}  # module-level caches: the argparse parser, the base_red fixture tree


@pytest.fixture(scope="module")
def git_template(tmp_path_factory):
    """Perf (t-2103 15b): `git init` + `add` + `commit` cost three process starts per repo() row on Windows. One template .git,
    committed once with the rows file, the words file and a placeholder list, is copied into the box; repo() then needs one
    `commit -a` (modified, deleted and tracked files, as `add -A` gave: the box holds no other file)."""
    root = tmp_path_factory.mktemp("git_template")
    os.makedirs(os.path.join(root, "forge"))
    shutil.copy(os.path.join(REPO, wl.ROWS), os.path.join(root, wl.ROWS))
    for name in ("owner-words.yaml", "worklist.yaml"):
        with open(os.path.join(root, "forge", name), "w") as fh:
            json.dump(WORDS, fh)
    g = ["git", "-c", "user.name=t", "-c", "user.email=t@t", "-C", str(root)]
    subprocess.run(["git", "-C", str(root), "init", "-q", "--template="], check=True)
    subprocess.run(g + ["add", "-A"], check=True)
    subprocess.run(g + ["commit", "-q", "-m", "template"], check=True)
    return os.path.join(root, ".git")


TAG = wl.journal.tag_of("box-session")  # N1: the tag every id of the `box` session carries


@pytest.fixture
def box(tmp_path, monkeypatch, capsys, git_template):
    root = str(tmp_path)
    os.makedirs(os.path.join(root, "forge"))
    shutil.copy(os.path.join(REPO, wl.ROWS), os.path.join(root, wl.ROWS))
    with open(os.path.join(root, "forge", "owner-words.yaml"), "w") as fh:
        json.dump(WORDS, fh)
    monkeypatch.setenv("WORKLIST_TODAY", "2026-11-27")
    monkeypatch.delenv("FORGE_SESSION", raising=False)
    real = wl.journal.linked  # a git call per write: off for speed, one row below runs the real one
    monkeypatch.setattr(wl.journal, "linked", lambda r: False)
    # Perf (t-2103 15b): before repo() the root is no git repository, so the tag read is one git process that can only fail;
    # it answers that failure without the process. repo() puts the real reader back.
    # the parser is a pure value (no state between parse_args calls): built once per module, 185 builds cost 0.8 s
    _SHARED.setdefault("parser", wl.build_parser())
    monkeypatch.setattr(wl, "build_parser", lambda: _SHARED["parser"])
    real_tags = wl.newest_tag
    monkeypatch.setattr(wl, "newest_tag", lambda r: (None, "fatal: not a git repository (or any of the parent directories): .git"))

    def cli(*args):
        args = [str(a) for a in args]
        if args[:1] == ["add"] and "--session" not in args and not cli.nosess:  # N1: add issues a tagged id and needs a session
            args = ["--session", "box-session"] + args
        code = wl.main(["--root", root] + args)
        return code, capsys.readouterr().out

    def add(text="a thing", *extra, topic="gates", kind="task"):
        code, out = cli("add", "--kind", kind, "--topic", topic, "--text", text, "--source", "session:s1", "--new", *extra)
        assert code == 0, out
        return out.strip()

    def store():
        return wl.read_store(root)[0]
    cli.nosess = False
    cli.root, cli.add, cli.store, cli.real, cli.tpl = root, add, store, real, git_template
    cli.restore_tags = lambda: monkeypatch.setattr(wl, "newest_tag", real_tags)
    return cli


def edit(box, fn, reseal=True):
    """A hand edit of the list: fn changes the data; the seal is kept stale unless reseal."""
    data = box.store()
    fn(data)
    text = wl.render(data["records"], data["reseals"])
    if not reseal:
        text = text.replace(wl.seal_of(data["records"]), "0" * 64)
    with open(os.path.join(box.root, wl.LIST), "w", encoding="utf-8") as fh:
        fh.write(text)


def repo(box, tags=(), real_tags=False):  # real_tags: the row reads tags (a tag or the no-tag answer); else the stub stays
    g = ["git", "-c", "user.name=t", "-c", "user.email=t@t", "-C", box.root]
    if tags or real_tags:
        box.restore_tags()
    shutil.copytree(box.tpl, os.path.join(box.root, ".git"))
    subprocess.run(g + ["commit", "-q", "-a", "-m", "base"], check=True)
    for t in tags:
        subprocess.run(g + ["tag", t], check=True)


def tag(box, t):
    subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@t", "-C", box.root, "commit", "-q", "--allow-empty", "-m", t], check=True)
    subprocess.run(["git", "-C", box.root, "tag", t], check=True)


@pytest.mark.parametrize("args,code,said", [  # expected from: plan record 22:50 (r0b), card K12
    (["--word", "W-1", "--priority", "P1"], 0, "owner-set L-1" + TAG + " (W-1)"),
    (["--word", "D-1", "--priority", "P1"], 2, "not a word id"),
    (["--word", "W-9", "--priority", "P1"], 2, "cannot resolve W-9"),
    (["--word", "W-2", "--priority", "P1"], 2, "superseded by W-3"),
    (["--priority", "P1"], 2, "exactly one road"),
])
def test_owner_set_roads(box, args, code, said):
    box.add()
    got, out = box("owner-set", "L-1" + TAG, *args)
    assert (got, said in out) == (code, True)
    assert (box.store()["records"][0].get("priority") == "P1") == (code == 0)


def test_owner_value_closed_to_agents(box):  # K12: agent writes a free field, never her value (her `none` included); she overrides
    box.add()
    assert box("--session", "s9", "set", "L-1" + TAG, "--priority", "P2")[0] == 0
    assert box.store()["records"][0]["agent_source"] == {"priority": "s9"}
    assert box("owner-set", "L-1" + TAG, "--priority", "none", "--word", "W-1")[0] == 0
    code, out = box("--session", "s9", "set", "L-1" + TAG, "--priority", "P3")
    rec = box.store()["records"][0]
    assert (code, "set by the owner (W-1)" in out, rec.get("priority"), rec["owner_source"]) == (2, True, None, {"priority": "W-1"})
    assert box("set", "L-1" + TAG, "--priority", "P3")[1].startswith("refused: no session id: pass --session")  # K5 of B14


def test_check_sources_and_owner_change(box):  # K13
    box.add()
    box("owner-set", "L-1" + TAG, "--priority", "P1", "--by", "pane")
    repo(box)
    assert box("check", "--base", "HEAD")[0] == 0
    edit(box, lambda d: d["records"][0].update(priority="P3"))
    code, out = box("check", "--base", "HEAD")
    assert (code, "the owner's value changed without her" in out) == (1, True)
    edit(box, lambda d: d["records"][0]["owner_source"].clear())
    assert "field without a source" in box("check")[1]


def test_order_her_priority_over_repeats_and_dates(box):  # K15, plan record 22:40: nothing a counter or a date does outranks her word
    a, b = box.add("unset many repeats"), box.add("p3 quiet")
    box("--session", "s", "set", b, "--priority", "P3")
    for _ in range(9):
        box("repeat", a, "--source", "session:s2")
    box("set", a, "--state", "held", "--redecide", "2026-11-28")
    assert box("--session", "s", "set", a, "--state", "open")[0] == 0
    edit(box, lambda d: d["records"][0].update(state="held", redecide="2026-11-26"))
    top = json.loads(box("view", "--json")[1])["top"]
    assert [t["id"] for t in top] == [b, a] and top[1]["due"] == "2026-11-26"
    assert "top: L-2" + TAG + " P3" in box("line")[1]


def test_release_passed_by_newer_tag(box):  # K15, plan record 22:40: a v* tag is the release; only her answer clears the mark
    a = box.add()
    repo(box, ["v1.0"])
    assert box("--session", "s", "set", a, "--release", "yes")[0] == 0
    assert "release passed" not in box("view", "--release")[1]
    tag(box, "v1.1")
    out = box("view", "--release")[1]
    assert "release passed: v1.0" not in out and "release passed: v1.1" in out
    assert "release v1.1: 1 marked not done -- ask the owner" in box("line")[1]
    for flag in ("yes", "no"):
        code, said = box("--session", "s", "set", a, "--release", flag)
        assert (code, "release passed v1.1: ask the owner" in said) == (2, True)
    assert box("owner-set", a, "--release", "yes", "--word", "W-1")[0] == 0
    assert "release passed" not in box("view", "--release")[1]


def test_release_no_tag_and_unreadable(box):  # card edge: no v* tag -> none passed; tags unreadable -> unknown, never `0 passed`
    box.add()
    assert box("--session", "s", "set", "L-1" + TAG, "--release", "yes")[0] == 2  # git absent here: refused, unknown
    repo(box, real_tags=True)
    assert box("--session", "s", "set", "L-1" + TAG, "--release", "yes")[0] == 0
    assert box.store()["records"][0]["marked_after_tag"] == "none" and "release" not in box("line")[1]
    os.rename(os.path.join(box.root, ".git"), os.path.join(box.root, ".gone"))
    # t-2103 finding 7, the card: "only her answer moves the mark" -- an unknown tag read never lets an agent unmark
    code, out = box("--session", "s", "set", "L-1" + TAG, "--release", "no")
    assert (code, "release: unknown" in out, box.store()["records"][0]["release"]) == (2, True, "yes")
    assert "release: unknown" in box("line")[1] and "release: unknown" in box("view", "--release")[1]  # finding 8


def test_add_shows_candidates_then_writes(box):  # K1, plan record 22:20 item 3: code never compares wording
    first = box.add("open one")
    dropped, held, taken = box.add("dropped one"), box.add("held one"), box.add("taken one")
    box("set", dropped, "--state", "dropped", "--reason", "not worth it")
    box("set", held, "--state", "held", "--redecide", "2026-12-01")
    box("--session", "s1", "set", taken, "--state", "in_work")
    args = ["add", "--kind", "task", "--topic", "gates", "--text", "similar", "--source", "session:s1"]
    code, out = box(*args)
    assert code == 4 and "not worth it" in out and "candidates shown: rerun with --new" in out and len(box.store()["records"]) == 4
    assert "L-3" + TAG + " held" in out and "L-4" + TAG + " in_work" in out  # finding 15: the card's four states shown, done alone excluded
    assert box(*args, "--new")[0] == 0 and len(box.store()["records"]) == 5
    assert box("add", "--kind", "task", "--topic", "stages", "--text", "other", "--source", "session:s1")[1].strip() == "L-6" + TAG
    assert first == "L-1" + TAG


def test_repeat_reopens(box):  # K2 and plan record 22:20: a repeat moves a record up; dropped reopens with its reason kept
    a = box.add()
    box("set", a, "--state", "dropped", "--reason", "nope")
    box("repeat", a, "--source", "session:s2")
    rec = box.store()["records"][0]
    assert rec["state"] == "open" and "reason" not in rec and "nope" in rec["history"][-1]["note"] and len(rec["repeats"]) == 1


@pytest.mark.parametrize("args,said", [  # K3: required field per state; redecide bounds 366/367
    (["--state", "held"], "held needs"), (["--state", "done"], "--commit"), (["--state", "dropped"], "reason is empty"),
    (["--state", "held", "--redecide", "2026-11-27"], "after today"), (["--state", "held", "--redecide", "2027-11-29"], "366"),
    (["--state", "held", "--redecide", "2027-11-28"], None), (["--state", "done", "--commit", "abc1234"], None),
    (["--state", "held", "--probe-action", "measure", "--probe-who", "ci:tests"], None)])
def test_state_required_fields(box, args, said):
    a = box.add()
    code, out = box("set", a, *args)
    assert (code == 0) == (said is None) and (said is None or said in out)


def test_question_done_needs_answer(box):  # K3
    q = box.add("ask her", kind="question")
    assert box("set", q, "--state", "done", "--commit", "abc1234")[0] == 2
    assert box("set", q, "--state", "done", "--answer", "W-1")[0] == 0 and box.store()["records"][0]["for"] == "owner"


def test_line_reference_refused_at_every_write_point(box):  # L-54: 'ratchets.py:358' made refs.py red on push
    t, r = box.add("plain"), "see ratchets.py:358"
    for a in (("add", "--kind", "task", "--topic", "gates", "--text", r, "--source", "session:s1", "--new"), ("set", t, "--note", r),
              ("set", t, "--state", "dropped", "--reason", r), ("set", t, "--state", "held", "--probe-action", r, "--probe-who", "lead")):
        assert "cites a line reference ratchets.py:358: write path::symbol or a key, never a line number" in box(*a)[1]


def test_line_judge_raising_fails_closed(box, monkeypatch):  # E2
    t = box.add("x")
    monkeypatch.setattr(__import__("refs"), "line_ref_tokens", lambda text: 1 / 0)
    assert "text: cannot judge line references: division by zero" in box("set", t, "--note", "y")[1]


@pytest.mark.parametrize("ans, ok", [("D-1", True), ("D-9", False), ("D-0", False), ("L-5", False), ("", False)])
def test_question_done_by_decision(box, ans, ok):  # E4
    assert (box("set", box.add("ask", kind="question"), "--state", "done", "--answer", ans)[0] == 0) is ok


def test_due_date_on_top_and_check_reads_no_clock(box, monkeypatch):  # K4: a date passing never turns CI red
    box.add("later")
    h = box.add("held")
    box("set", h, "--state", "held", "--redecide", "2026-11-28")
    edit(box, lambda d: d["records"][1].update(redecide="2026-11-26"))
    assert "L-2" + TAG + " held - re-decide" in box("view")[1]
    for day in ("2026-12-31", "2026-01-01"):
        monkeypatch.setenv("WORKLIST_TODAY", day)
        assert box("check")[0] == 0


@pytest.mark.parametrize("case", ["removed", "history", "seal", "topic", "dup"])
def test_check_base_red(box, case, tmp_path_factory):  # K5, AR-14
    # Perf (t-2103 15b): the five cases share one committed fixture, built by the first and copied by the rest (read-only base)
    if "base_red" not in _SHARED:
        box.add("one")
        box("set", "L-1" + TAG, "--note", "a note")
        box.add("two")
        repo(box)
        _SHARED["base_red"] = shutil.copytree(box.root, str(tmp_path_factory.mktemp("base_red") / "t"))
    else:
        shutil.copytree(_SHARED["base_red"], box.root, dirs_exist_ok=True)
    cuts = {"removed": lambda d: d["records"].pop(), "history": lambda d: d["records"][0]["history"].pop(),
            "topic": lambda d: d["records"][0].update(topic="nowhere"), "dup": lambda d: d["records"].append(dict(d["records"][0])),
            "seal": lambda d: d["records"][0].update(text="changed")}
    edit(box, cuts[case], reseal=case != "seal")
    code, out = box("check", "--base", "HEAD")
    assert code == 1 and out.startswith("red:")
    assert {"seal": "written outside", "dup": "duplicate id L-1" + TAG, "topic": "nowhere", "removed": "L-2" + TAG}.get(case, "history") in out


def test_check_without_base_and_born(box):  # r1 F3: no base never a bare green
    box.add()
    assert "no base: owner-value and history rules not judged" in box("check")[1]
    repo(box)
    subprocess.run(["git", "-C", box.root, "rm", "-q", "--cached", wl.LIST], check=True)
    subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@t", "-C", box.root, "commit", "-q", "-m", "x"], check=True)
    assert box("check", "--base", "HEAD")[1].count("born") == 1


def test_default_view_hides_closed_list_all_finds(box):  # K6, RELATED_WORK section 8 item 3
    a, b = box.add("closed thing"), box.add("open thing")
    box("set", a, "--state", "done", "--commit", "abc1234")
    assert "closed thing" not in box("view")[1] + box("line")[1] and "open thing" in box("view")[1]
    assert "closed thing" in box("list", "--all")[1] and "closed thing" in box("list", "--grep", "CLOSED")[1]
    assert "closed thing" not in box("list")[1] and b == "L-2" + TAG


def test_for_groups_and_view_keys(box):  # K11, K7: architect group first, counted in the line
    box.add("topic one", "--for", "architect")
    box.add("topic two")
    view = json.loads(box("view", "--json")[1])
    assert view["schema"] == "worklist-view/1" and [g["key"] for g in view["groups"]] == ["architect", "topic:gates"]
    assert view["counts"]["for_architect"] == 1 and "architect: 1" in box("line")[1]
    assert set(view) >= {"counts", "top", "groups", "empty"} and view["groups"][0]["records"][0]["priority_by"] == "agent"
    assert [r["id"] for r in json.loads(box("view", "--json", "--for", "architect")[1])["top"]] == ["L-1" + TAG]


@pytest.mark.parametrize("kw,ok,said", [  # rule 11, card edges: text 500 accepted, 501 refused, never cut
    ({"text": "x" * 500}, True, ""), ({"text": "x" * 501}, False, "501 characters"), ({"text": ""}, False, "empty"),
    ({"text": "a\nb"}, False, "newline"), ({"text": "\ud800"}, False, "not UTF-8"), ({"topic": "nope"}, False, "forge/worklist-rows.yaml"),
    ({"kind": "nope"}, False, "unknown kind"), ({"source": "session:"}, False, "no value"),
    ({"source": "retro:logs/retro/absent.md"}, False, "does not exist"), ({"source": "owner:W-9"}, False, "cannot resolve W-9"),
    ({"source": "owner:W-1"}, True, "")])
def test_add_battery(box, kw, ok, said):
    args = {**dict(kind="task", topic="gates", text="fine", source="session:s1"), **kw}
    code, out = box("add", *[x for k, v in args.items() for x in ("--" + k, v)])
    assert (code == 0, said in out) == (ok, True) and len(box.store()["records"] if ok else [1]) == 1
    if not ok:
        assert box.store() is None


def test_absent_and_broken_inputs(box):  # card edges: first world is not `0 open`; unreadable store never overwritten
    assert box("view")[1].strip() == "no records yet" and box("line")[1].strip() == "work list: no records yet"
    assert box("check") == (0, "not created yet\n") and json.loads(box("view", "--json")[1])["empty"] == "no records yet"
    box.add()
    path = os.path.join(box.root, wl.LIST)
    good = open(path, "rb").read()
    open(path, "wb").write(good.replace(b'"state": "open"', b"<<<<<<< x\n"))
    for cmd in (["add", "--kind", "task", "--topic", "gates", "--text", "t", "--source", "session:s1", "--new"], ["line"]):
        code, out = box(*cmd)
        assert code == 2 and "forge/worklist.yaml:" in out
    assert open(path, "rb").read() != good and b"<<<<<<<" in open(path, "rb").read()
    os.remove(os.path.join(box.root, wl.ROWS))
    assert box("line")[1].startswith("work list: unknown -- rows file") and box("view")[0] == 2


@pytest.mark.parametrize("who,args,code,added", [  # t-9591 edges: an accepted note is never lost
    ("s1", ["--state", "in_work", "--note", "N"], 0, [("in_work", "in_work", "N")]),
    ("s2", ["--state", "in_work", "--note", "N"], 2, []),
    ("s1", ["--state", "in_work"], 0, []),
    ("s1", ["--state", "done", "--note", "N", "--commit", "abc1234"], 0, [("in_work", "done", "N")]),
    ("s1", ["--note", "N"], 0, [("in_work", "in_work", "N")]),
])
def test_set_in_work_note(box, who, args, code, added):
    a = box.add()
    box("--session", "s1", "set", a, "--state", "in_work")
    n = len(box.store()["records"][0]["history"])
    assert box("--session", who, "set", a, *args)[0] == code
    h = box.store()["records"][0]["history"][n:]
    assert [(e["from"], e["to"], e["note"]) for e in h] == added


def test_take_and_take_over(box):  # B14: one holder per record; a take-over needs its reason; the old holder is refused
    a = box.add()
    assert box("--session", "s1", "set", a, "--state", "in_work")[0] == 0
    code, out = box("--session", "s2", "set", a, "--state", "in_work")
    assert code == 2 and "s1" in out and box.store()["records"][0]["by"] == "s1"
    assert box("--session", "s2", "set", a, "--take-over")[0] == 2
    assert box("--session", "s2", "set", a, "--take-over", "--reason", "s1 died")[0] == 0
    code, out = box("--session", "s1", "set", a, "--note", "still mine")
    assert code == 2 and "s2" in out and "take-over: s1 died" in out and box.store()["records"][0]["by"] == "s2"
    assert box("set", a, "--state", "open")[0] == 2  # no session id: refused
    # D-1: a take-over lives in the record alone; a reason the text check passes is saved whole with its history, no journal line
    assert not os.path.exists(os.path.join(box.root, "logs", "journal"))
    rec = box.store()["records"][0]
    assert rec["history"][-1]["note"] == "take-over: s1 died (s1 -> s2)"


def test_takeover_edges_saved_whole_or_refused(box):  # edge: leading space, 301 characters, newline: never half
    for reason in (" s1 died", "y" * 301, "a\nb"):
        a = box.add()
        box("--session", "s1", "set", a, "--state", "in_work")
        before = box.store()["records"][-1]
        code, out = box("--session", "s2", "set", a, "--take-over", "--reason", reason)
        rec = box.store()["records"][-1]
        if code == 0:
            assert rec["by"] == "s2" and rec["history"][-1]["note"] == "take-over: %s (s1 -> s2)" % reason  # whole, never trimmed
        else:
            assert rec == before
        assert not os.path.exists(os.path.join(box.root, "logs", "journal"))  # no second store either way


def test_second_writer_waits_then_refuses(box, monkeypatch):  # card: lock, 10 s then `list busy`, nothing written
    box.add()
    monkeypatch.setattr(journal, "LOCK_WAIT_S", 0.2)
    fd = journal.take_lock(wl.lock_path(box.root))
    try:
        code, out = box("add", "--kind", "task", "--topic", "gates", "--text", "t", "--source", "session:s1", "--new")
    finally:
        journal.release_lock(fd)
    assert code == 2 and "list busy: another worklist.py write is running" in out and len(box.store()["records"]) == 1


def test_reseal_refuses_owner_fields_by_hand(box):  # r1 F1: a hand edit of her fields is not resealed
    box.add()
    box("owner-set", "L-1" + TAG, "--priority", "P1", "--by", "pane")
    repo(box)
    edit(box, lambda d: d["records"][0].update(priority="P2"), reseal=False)
    assert box("reseal", "--reason", "x")[0] == 2
    edit(box, lambda d: d["records"][0].update(priority="P1"), reseal=False)
    assert box("reseal", "--reason", "fixed by hand")[0] == 0 and box("check")[0] == 0


def test_linked_worktree_root_refused(box, monkeypatch):  # B14 K6: the single writer refuses a linked worktree, names the main script
    box.add()
    repo(box)
    wt = box.root + "-wt"
    subprocess.run(["git", "-C", box.root, "worktree", "add", "-q", wt, "-b", "w"], check=True)
    monkeypatch.setattr(wl.journal, "linked", box.real)
    try:
        code = wl.main(["--root", wt, "set", "L-1" + TAG, "--note", "n"])
        assert code == 2 and box.store()["records"][0]["history"] == []
    finally:
        subprocess.run(["git", "-C", box.root, "worktree", "remove", "--force", wt], check=True)


def test_git_error_is_unknown_never_absent(box, monkeypatch):  # t-2103 findings 1, 2: a git timeout is neither "no list" nor a reseal pass
    box.add()
    repo(box)
    real = wl.git
    monkeypatch.setattr(wl, "git", lambda r, *a: (None, "timed out") if "show" in a else real(r, *a))
    assert box("check", "--base", "HEAD")[0] == 2 and box("reseal", "--reason", "x")[0] == 2


def test_reseal_without_commit_is_no_list(box):  # card r1 F1: "no list at HEAD -> the line ..., the reseal done" (finding 6)
    box.add()
    subprocess.run(["git", "-C", box.root, "init", "-q"], check=True)
    edit(box, lambda d: d["records"][0].update(text="by hand"), reseal=False)
    code, out = box("reseal", "--reason", "x")
    assert (code, "no committed list: priority and release not judged" in out) == (0, True)


def test_pane_source_needs_full_form(box):  # t-2103 finding 3: `pane <ts>` is parsed, not a prefix
    box.add()
    box("owner-set", "L-1" + TAG, "--priority", "P1", "--by", "pane")
    assert box("check")[0] == 0
    edit(box, lambda d: d["records"][0]["owner_source"].update(priority="pane x"))
    assert "neither" in box("check")[1]


def test_add_candidates_newest_activity_first(box, monkeypatch):  # t-2103 findings 5, 13: the card's order, not hers first
    monkeypatch.setenv("WORKLIST_TODAY", "2026-11-20")  # days apart: the order never rests on the clock's second
    box.add("older")
    box("owner-set", "L-1" + TAG, "--priority", "P1", "--word", "W-1")  # her P1 on the OLDER record, its activity stays 11-20
    monkeypatch.setenv("WORKLIST_TODAY", "2026-11-25")
    box.add("newer")
    out = box("add", "--kind", "task", "--topic", "gates", "--text", "s", "--source", "session:s1")[1]
    assert out.index("L-2" + TAG + " ") < out.index("L-1" + TAG + " ")


def test_pane_door_text_is_one():  # finding 16: one door text in two files, held equal here (K14's rows: test_hooks.py)
    import importlib.util
    spec = importlib.util.spec_from_file_location("fw_live", os.path.join(REPO, "forge", "hooks", "foreign_write.py"))
    fw = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(fw)
    assert fw.PANE_DOOR == wl.BY_DOOR


PANE, H = "pane 2026-11-27T10:00:00Z", [{"field": "priority"}]  # the one legal `pane <ts>` form; a history entry for priority


@pytest.mark.parametrize("rec,want", [  # one malformed field per arm of field_problems (crap gate, t-2103 PR 15); arm -> row
    ({}, []),
    ({"priority": "P9", "owner_source": {"priority": PANE}, "history": H}, ["priority value 'P9' unknown"]),  # value not legal
    ({"release": "yes"}, ["release: field without a source"]),  # no source (and so no history demanded)
    ({"priority": "P1", "owner_source": {"priority": PANE}, "agent_source": {"priority": "s1"}, "history": H},
     ["priority: both owner_source and agent_source"]),
    ({"priority": "P1", "owner_source": {"priority": "D-1"}, "history": H},  # a decision id is not a word
     ["priority: owner_source 'D-1' is neither a live-kind word W-<n> nor `pane <ts>`"]),
    ({"priority": "P1", "owner_source": {"priority": "W-9"}, "history": H},  # unknown word
     ["priority: owner_source 'W-9' is neither a live-kind word W-<n> nor `pane <ts>`"]),
    ({"priority": "P1", "owner_source": {"priority": "pane x"}, "history": H},  # partial pane form
     ["priority: owner_source 'pane x' is neither a live-kind word W-<n> nor `pane <ts>`"]),
    ({"priority": "P1", "owner_source": {"priority": "W-1"}, "history": H}, []),  # live word passes
    ({"priority": "P1", "owner_source": {"priority": PANE}}, ["priority: no history entry"]),
    ({"release": "no", "agent_source": {"release": "s1"}, "history": [{"field": "priority"}]}, ["release: no history entry"]),
])
def test_field_problems_arms(box, rec, want):
    assert wl.field_problems(rec, box.root) == want


GOOD = {"id": "L-1", "kind": "task", "topic": "gates", "source": "session:s1", "state": "open"}


@pytest.mark.parametrize("upd,want", [  # one malformed record per arm of record_problems; arm -> row
    ({}, []),
    ({"id": "X-1"}, ["id 'X-1' is not L-<n>"]),
    ({"kind": "bogus"}, ["kind 'bogus' not in kinds"]),
    ({"topic": "nowhere"}, ["topic 'nowhere' not in topics"]),
    ({"source": "session:"}, ["source 'session:' has no value"]),  # source_problem's message is passed through
    ({"state": "weird"}, ["state 'weird' unknown"]),
    ({"state": "held"}, ["state held lacks its required field"]),
    ({"state": "held", "probe": {"action": "measure"}}, ["state held lacks its required field"]),  # probe needs who too
    ({"state": "held", "probe": {"action": "measure", "who": "lead"}}, []),
    ({"state": "held", "redecide": "2026-12-01"}, []),
    ({"state": "done"}, ["state done lacks its required field"]),  # task: commit
    ({"state": "done", "commit": "abc1234"}, []),
    ({"state": "done", "kind": "question", "commit": "abc1234"}, ["state done lacks its required field"]),  # question: answer
    ({"state": "done", "kind": "question", "answer": "W-1"}, []),
    ({"state": "dropped"}, ["state dropped lacks its required field"]),
    ({"state": "in_work"}, ["state in_work lacks its required field"]),
    ({"redecide": "not-a-date"}, ["redecide 'not-a-date' is not a date"]),
    ({"goal": "g"}, ["goal on a record that is not kind idea"]),
    ({"goal": "g", "kind": "idea"}, []),
    ({"for": "nobody"}, ["for 'nobody' unknown"]),
    ({"priority": "P1"}, ["priority: field without a source"]),  # the tail: field_problems is appended
])
def test_record_problems_arms(box, upd, want):
    assert wl.record_problems(dict(GOOD, **upd), wl.load_rows(box.root), box.root) == want


def test_cmd_check_unjudgeable_inputs(box):  # cmd_check arms: rows file gone, store unreadable, base ref bad, done commit unknown to git
    a = box.add()
    assert box("set", a, "--state", "done", "--commit", "abc1234")[0] == 0
    code, out = box("check")
    assert (code, "L-1" + TAG + ": commit not found locally" in out) == (0, True)
    assert box("check", "--base", "nope")[0] == 2
    with open(os.path.join(box.root, wl.LIST), "w") as fh:
        fh.write("not a list\n")
    assert box("check")[1].startswith("cannot judge: ") and box("check")[0] == 2
    os.remove(os.path.join(box.root, wl.ROWS))
    assert box("check")[1].startswith("rows file ") and box("check")[0] == 2


def test_cmd_set_for_note_and_nothing(box):  # cmd_set.run arms: --for legal, --for unknown, a bare note, no field at all
    a = box.add()
    assert box("set", a, "--for", "architect")[0] == 0 and box.store()["records"][0]["for"] == "architect"
    assert "--for takes lead|architect|owner" in box("set", a, "--for", "nobody")[1]
    assert box("set", a, "--note", "a remark")[0] == 0 and box.store()["records"][0]["history"][-1]["note"] == "a remark"
    assert "nothing to set" in box("set", a)[1]


def tagged_words(box):
    """The box's registry plus a tagged word and a tagged decision (N1: ids like W-401KQZ are valid and resolve)."""
    path = os.path.join(box.root, "forge", "owner-words.yaml")
    data = json.load(open(path))
    data["records"] += [{"id": "W-401KQZ", "kind": "word"}, {"id": "D-5KQZ", "kind": "decision"}]
    json.dump(data, open(path, "w"))


def test_add_issues_tagged_id_and_needs_a_session(box):
    """expected from: N1 item 4 + test rows: add issues L-<1+max><tag>; no session refuses; the number counts plain and tagged ids."""
    first = box.add()
    assert first == "L-1" + TAG and TAG.isalpha() and len(TAG) == 3
    edit(box, lambda d: d["records"][0].update(id="L-9"))  # a plain id from before the grammar still counts
    assert box.add("two") == "L-10" + TAG
    box.nosess = True
    before = box.store()
    code, out = box("add", "--kind", "task", "--topic", "gates", "--text", "x", "--source", "session:s1", "--new")
    assert code == 2 and out.startswith("refused: no session id") and box.store() == before


def test_tagged_ids_accepted_and_malformed_red(box):
    """expected from: N1 item 5 + test rows: tagged W/D ids resolve at owner-set, --answer and a source; a 2-letter tag L id is red."""
    tagged_words(box)
    a = box.add()
    assert box("owner-set", a, "--priority", "P1", "--word", "W-401KQZ")[0] == 0
    q = box.add("ask", kind="question")
    assert box("set", q, "--state", "done", "--answer", "D-5KQZ")[0] == 0
    code, out = box("add", "--kind", "task", "--topic", "gates", "--text", "s", "--source", "owner:W-401KQZ", "--new")
    assert code == 0, out
    assert box("check")[0] == 0
    edit(box, lambda d: d["records"][0].update(id="L-1KQ"))
    code, out = box("check")
    assert code == 1 and "L-1KQ" in out
    assert [wl.idnum({"id": i}) for i in ("L-2", "L-10KQZ", "L-1KQ")] == [2, 10, 0]
