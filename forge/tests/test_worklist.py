# card: B11
"""worklist.py against fixture lists in a temp root; expected values come from the card's keys and plan records 22:20,
22:40, 22:50 (named per row), never from a run of the code."""
import io
import json
import os
import re
import shutil
import string
import subprocess
import sys
import types

import pytest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "..", "tools"))
import journal  # noqa: E402
import worklist as wl  # noqa: E402

REPO = os.path.dirname(os.path.dirname(HERE))
WORDS = {"schema": "words/2", "records": [
    {"id": "W-1", "kind": "word"}, {"id": "W-2", "kind": "word"}, {"id": "W-3", "kind": "word", "supersedes": "W-2"},
    {"id": "D-1", "kind": "decision"}]}


project_doc = __import__("test_project").doc


def named(*ids, **extra):
    return [dict({"id": i, "label": i, "color": "#000000"}, **extra) for i in ids]


ROWS_DOC = {  # invented: a general test never copies the project's own rows
    "schema": "worklist-rows/1",
    "kinds": named("bug-product", "bug-forge", "idea", "task", "question", "build") + named("milestone", queue=False),
    "topics": named("stages", "gates", "hooks-ci", "build", "milestones"),
    "sources": [{"id": i, "check": c, "form": "f"} for i, c in (("retro", "path"), ("run", "path"), ("critic", "path"),
                                                                 ("owner", "registry"), ("snag", "stem"), ("session", "stem"))],
    "epics": [{"area": "a", "id": e, "label": e, "title": e, "goal": "g", "features": [{"id": f, "title": f}]}
              for e, f in (("planning", "queue"), ("accept", "manual"))],
}


def write_rows(root):
    with open(os.path.join(root, wl.ROWS), "w", encoding="utf-8") as fh:
        json.dump(ROWS_DOC, fh)


def write_data(root, **changes):
    os.makedirs(os.path.join(root, "forge", "project"), exist_ok=True)
    with open(os.path.join(root, "forge", "project", "project.json"), "w") as fh:
        json.dump(project_doc(**dict({"forge_home": True, "chat_language": "ru"}, **changes)), fh)


_SHARED = {}  # module-level caches: the argparse parser, the base_red fixture tree


@pytest.fixture(scope="module")
def git_template(tmp_path_factory):
    """Perf (t-2103 15b): `git init` + `add` + `commit` cost three process starts per repo() row on Windows. One template .git,
    committed once with the rows file, the words file and a placeholder list, is copied into the box; repo() then needs one
    `commit -a` (modified, deleted and tracked files, as `add -A` gave: the box holds no other file)."""
    root = tmp_path_factory.mktemp("git_template")
    os.makedirs(os.path.join(root, "forge"))
    write_rows(root)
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
    write_rows(root)
    write_data(root)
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
        if "add" in args[:3] and "--title-ru" not in args and not cli.notitle:  # N1: add needs the Russian title; the box writes one
            args += ["--title-ru", "заголовок"]
        if "add" in args[:3] and "--priority" not in args and not cli.noprio:  # a queue kind needs one; milestones stay without
            off = {k["id"] for k in json.load(open(os.path.join(root, wl.ROWS), encoding="utf-8"))["kinds"] if k.get("queue") is False}
            if "--kind" in args and args[args.index("--kind") + 1] not in off:
                args += ["--priority", "P2"]
        if "add" in args[:3] and "--feature" not in args and not cli.nofeature:  # a queue kind names its epic; milestones stay without
            off = {k["id"] for k in json.load(open(os.path.join(root, wl.ROWS), encoding="utf-8"))["kinds"] if k.get("queue") is False}
            if "--kind" in args and args[args.index("--kind") + 1] not in off:
                args += ["--feature", "queue"]
        code = wl.main(["--root", root] + args)
        out, cli.err = capsys.readouterr()
        return code, out

    def add(text="a thing", *extra, topic="gates", kind="task"):
        code, out = cli("add", "--kind", kind, "--topic", topic, "--text", text, "--source", "session:s1", "--new", *extra)
        assert code == 0, out
        return out.strip()

    def store():
        return wl.read_store(root)[0]
    cli.nosess = cli.notitle = cli.noprio = cli.nofeature = False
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
    (["--word", "W-9", "--priority", "P1"], 2, "cannot resolve W-9: not in forge/owner-words.yaml " + wl.words.NO_RECORD_DOOR),
    (["--word", "W-2", "--priority", "P1"], 2, "cannot resolve W-2: superseded by W-3 " + wl.words.SUPERSEDED_DOOR),
    (["--priority", "P1"], 2, "exactly one road"),
])
def test_owner_set_roads(box, args, code, said):
    box.add()
    got, out = box("owner-set", "L-1" + TAG, *args)
    assert (got, said in out) == (code, True)
    assert (box.store()["records"][0].get("priority") == "P1") == (code == 0)


HELD = ("--state", "held", "--probe-action", "ждём релиз")
CARD = {"open": (), "held": HELD + ("--probe-who", "owner"), "dropped": ("--state", "dropped", "--reason", "r"), "in_work": ("--state", "in_work"),
        "done": ("--state", "done", "--commit", "abc1234"), "unranked": ("--state", "dropped", "--reason", "r", "--priority", "none")}


@pytest.mark.parametrize("was,args,want", [  # want: the fields the card then holds, or a piece of the refusal
    ("open", HELD, {"state": "held", "probe": {"action": "ждём релиз", "who": "owner"}}),
    ("open", ("--state", "held", "--redecide", "2027-01-05"), {"state": "held", "redecide": "2027-01-05"}),
    ("open", ("--state", "dropped", "--reason=-r", "--priority", "P1"), {"state": "dropped", "reason": "-r", "priority": "P1"}),
    ("held", ("--state", "held", "--redecide", "2027-01-05"), {"state": "held", "redecide": "2027-01-05", "probe": None}),
    ("held", ("--state", "open"), {"state": "open", "probe": None}),
    ("held", ("--state", "dropped", "--reason", "r"), {"state": "dropped", "probe": None}),
    ("dropped", ("--state", "open"), {"state": "open", "reason": None}),
    ("held", HELD, "nothing to set"), ("open", ("--state", "open"), "is open"), ("dropped", HELD, "is dropped"),
    ("in_work", HELD, "is in work by session s1 since 2026-11-27T"), ("done", ("--state", "open"), "is done: a session reopens it"),
    ("open", ("--state", "done"), "--state takes held|open|dropped"), ("open", ("--state", "held"), "held needs"),
    ("open", HELD + ("--redecide", "2027-01-05"), "not both"), ("open", HELD + ("--reason", "r"), "--reason does not go"),
    ("open", ("--priority", "P1", "--probe-action", "ждём"), "--probe-action is read only with --state"),
    ("open", ("--state", "held", "--redecide", "2026-11-27"), "after today"),
    ("open", ("--state", "held", "--probe-action", "later"), "no Russian"),
    ("open", ("--state", "held", "--probe-action", "ж" * 501), "over 500"), ("open", ("--state", "dropped"), "reason is empty"),
    ("unranked", ("--state", "open"), "needs a priority"),
])
def test_owner_set_state(box, was, args, want):
    """expected from: t-11484ZSB part 1 (the table of moves, her as the one asked, the note is the source) and edges 1-7, 10."""
    a = box.add()
    if CARD[was]:
        assert box("--session", "s1", "set", a, *CARD[was])[0] == 0
    before = box.store()
    code, out = box("owner-set", a, *args, "--by", "pane")
    rec = box.store()["records"][0]
    if isinstance(want, str):
        assert (code, want in out, box.store()) == (2, True, before), out
        return
    assert code == 0 and {k: rec.get(k) for k in want} == want, out
    last = [h for h in rec["history"] if "field" not in h][-1]
    assert (last["from"], last["to"], bool(wl.PANE_RE.fullmatch(last["note"]))) == (before["records"][0]["state"], want["state"], True)


@pytest.mark.parametrize("allowed", [False, True])
def test_refs_hint(box, monkeypatch, allowed):
    """expected from: L-756EIN dispatch edges: a stored `plan 87` is hinted on stderr unless an allow row covers it."""
    for d in ("tools", "board"):  # refs asks the root's worklist.py for the ids
        shutil.copytree(os.path.join(REPO, "forge", d), os.path.join(box.root, "forge", d))
    os.makedirs(os.path.join(box.root, "forge", "specs"))
    for rel, text in (("specs/s.md", "### A1 one\n"), ("refs.json", json.dumps({"card_id": "A<n>", "scan": [{"glob": wl.LIST}], "allow": [
            {"file": wl.LIST, "token": "plan 87", "reason": "r"}] if allowed else []}))):
        with open(os.path.join(box.root, "forge", rel), "w") as fh:
            fh.write(text)
    write_data(box.root, plan_page="forge/specs/s.md")

    def hinted(rid):
        said = box.err.splitlines()
        return not said if allowed else len(said) == 1 and said[0].startswith("hint: %s: " % rid) and "`plan 87`" in said[0] \
            and "number does not follow the word plan" in said[0]
    a = box.add("plan 87 s")
    assert hinted(a), box.err
    assert box("repeat", a, "--source", "session:s2")[0] == 0 and hinted(a), box.err  # a sibling writer
    b = box.add("clean")
    assert not box.err
    assert box("set", b, "--note", "plan 87 s") == (0, "set %s\n" % b) and hinted(b), box.err
    assert box("owner-set", b, "--priority", "P1", "--by", "pane")[0] == 0 and hinted(b), box.err
    assert box("set", b, "--note", " ")[0] == 2 and not box.err
    monkeypatch.setattr(__import__("refs"), "record_hints", lambda *_: 1 / 0)
    assert box("set", b, "--note", "n")[0] == 0 and box.err == "hint: refs not checked: division by zero\n"
    monkeypatch.setattr(sys, "stderr", open(os.devnull))  # nobody reads the hint, here a write that fails: the exit stays the write's
    assert box("set", b, "--note", "n")[0] == 0
    monkeypatch.setattr(sys, "stderr", None)  # closed: the hint goes nowhere, never into stdout
    assert box("set", b, "--note", "n") == (0, "set %s\n" % b)


def test_owner_value_closed_to_agents(box):  # K12: agent writes a free field, never her value (her `none` included); she overrides
    box.add()
    assert box("--session", "s9", "set", "L-1" + TAG, "--priority", "P2")[0] == 0
    assert box.store()["records"][0]["agent_source"] == {"priority": "s9", "number": "box-session"}  # N2: add numbers its record, source the session
    assert box("owner-set", "L-1" + TAG, "--priority", "P1", "--word", "W-1")[0] == 0  # E7: her `none` on a live queue card is refused now
    code, out = box("--session", "s9", "set", "L-1" + TAG, "--priority", "P3")
    rec = box.store()["records"][0]
    assert (code, "set by the owner (W-1)" in out, rec.get("priority"), rec["owner_source"]) == (2, True, "P1", {"priority": "W-1"})
    assert box("set", "L-1" + TAG, "--priority", "P3")[1].startswith("refused: no session id: pass --session")  # K5 of B14


def test_check_sources_and_owner_change(box):  # K13
    box.add()
    box("owner-set", "L-1" + TAG, "--priority", "P1", "--by", "pane")
    repo(box)
    assert (got := box("check", "--base", "HEAD"))[0] == 0 and "door:" not in got[1]  # E2
    edit(box, lambda d: d["records"][0].update(priority="P3"))
    code, out = box("check", "--base", "HEAD")
    assert (code, "the owner's value changed without her" in out) == (1, True)
    edit(box, lambda d: d["records"][0]["owner_source"].clear())
    assert "field without a source" in box("check")[1]


def listed_ids(box):
    return [line.split()[1] for line in box("list")[1].splitlines() if not line.startswith("==")]  # N6: `<rank> <id> ...` under `== key` headers


def test_list_queue_with_milestone_headers(box):  # expected from: the queue order, milestone then number; one global rank, plan "Agents" line, draft N6
    box.add("first", "--key", "m1", "--title-ru", "Первая", kind="milestone", topic="milestones")
    box.add("second", "--key", "m2", "--title-ru", "Вторая", kind="milestone", topic="milestones")
    loose, b, a = box.add("loose"), box.add("b", "--milestones", "m2"), box.add("a", "--milestones", "m1,m2")
    done = box.add("done", "--milestones", "m1")
    assert box("--session", "s", "set", done, "--state", "done", "--commit", "abc1234")[0] == 0
    want = ["== m1 Первая", "1 %s open task gates m1 P2: a" % a, "== m2 Вторая", "2 %s open task gates m2 P2: b" % b,
            "== no milestone", "3 %s open task gates - P2: loose" % loose]
    assert box("list")[1].splitlines() == want
    assert box("list", "--grep", "loose")[1].splitlines() == want[4:]  # the rank stays global under a filter (3, not 1)
    assert box("list", "--all")[1].splitlines()[:3] == want[:2] + ["- %s done task gates m1 P2: done" % done]  # the closed one is last in m1 (idnum)


def test_line_top_is_queue_head(box):  # expected from: I6 (200 characters), visible_records (a held record is not visible), its own rank
    repo(box, tags=("v1",))  # a real tag read: the stub's long git error would eat the line's room
    box.add("m", "--key", "k" * 60, kind="milestone", topic="milestones")
    held, top = box.add("held", "--milestones", "k" * 60), box.add("t" * 500, "--milestones", "k" * 60, "--priority", "P1")
    assert box("--session", "s", "set", held, "--state", "held", "--redecide", "2027-01-01")[0] == 0
    line = box("line")[1].strip()
    assert "; top: %s %s #2 P1" % (top, "k" * 60) in line and len(line) == 200 and line.endswith("...")


def test_list_card_owner_flags(box):  # expected from: OWNER_FIELDS (the owner's source marks a field), the old priority_by / release_by values
    box.add("m", "--key", "m1", kind="milestone", topic="milestones")
    box.add("m2", "--key", "m2", kind="milestone", topic="milestones")
    a = box.add("a", "--milestones", "m1")
    card = lambda: json.loads(box("view", "--json")[1])["groups"][0]["records"][0]  # noqa: E731
    assert (card()["milestones_by"], card()["milestone"]) == ("agent", "m1")
    assert box("owner-set", a, "--milestones", "m2", "--by", "pane")[0] == 0
    assert (card()["milestones_by"], card()["milestone"], card()["rank"], card()["priority_by"]) == ("owner", "m2", 1, "agent")


def test_queue_milestone_then_number(box):  # expected from: the owner's example of the order, milestone then number (priority, repeats, dates are not in it)
    box.add("precode", "--key", "precode", kind="milestone", topic="milestones")
    box.add("phase", "--key", "phase-1", kind="milestone", topic="milestones")
    t1, t2, t3 = (box.add(n, "--milestones", m, "--priority", "P1") for n, m in (("one", "precode"), ("two", "precode"), ("three", "phase-1")))
    assert listed_ids(box) == [t1, t2, t3]
    assert box("owner-set", t2, "--before", t1, "--by", "pane")[0] == 0 and listed_ids(box) == [t2, t1, t3]
    box("owner-set", t2, "--priority", "P3", "--by", "pane")
    for _ in range(9):
        box("repeat", t3, "--source", "session:s2")
    t4 = box.add("loose")  # no milestone: after every milestone, though its number is the lowest
    assert listed_ids(box) == [t2, t1, t3, t4] and list(wl.queue_rank(box.store()["records"], wl.load_rows(box.root))) == [t2, t1, t3, t4]


def test_owner_set_moves(box):  # expected from: section 2 (midpoint, GAP 1024), agents may move cards, one drop is one write, the N2 refusal texts
    box.add("m1", "--key", "m1", kind="milestone", topic="milestones")
    a, b, c = (box.add(n) for n in "abc")  # numbers 1024, 2048, 3072
    num = lambda i: wl.find(box.store(), i)["number"]  # noqa: E731
    go = lambda *x: box("owner-set", *x, "--by", "pane")  # noqa: E731
    assert go(c, "--before", b)[0] == 0 and num(c) == 1536 and listed_ids(box) == [a, c, b]
    assert go(b, "--before", a)[0] == 0 and num(b) == 512
    assert go(b, "--after", c)[0] == 0 and num(b) == 2560 and listed_ids(box) == [a, c, b]
    # a 10, b 20, c 11: a gap of 0 after a; a, b on the agent's road, c still holds her word (an owner_source, no agent_source)
    def rewind(d):
        for r, n in zip(d["records"][1:], (10, 20, 11)):
            r.pop("owner_source", None)
            r.update(number=n, agent_source={"number": "box-session", "priority": "box-session"})  # the box's default priority keeps its source
        d["records"][3].pop("agent_source")
        d["records"][3]["owner_source"] = {"number": "pane 2026-12-09T00:00:00Z", "priority": "pane 2026-12-09T00:00:00Z"}
    edit(box, rewind)
    repo(box)
    assert go(b, "--after", a)[0] == 0
    recs = {r["id"]: r for r in box.store()["records"]}
    assert [recs[i]["number"] for i in (a, b, c)] == [1024, 2048, 3072] and wl.PANE_RE.fullmatch(recs[b]["owner_source"]["number"])
    assert "owner_source" not in recs[a] and recs[a]["agent_source"]["number"] == "box-session"
    # her renumbered record takes the mover's source: without it check --base reads her value changed without her
    assert recs[c]["owner_source"]["number"] == recs[b]["owner_source"]["number"] != "pane 2026-12-09T00:00:00Z"
    assert box("check", "--base", "HEAD")[0] == 0
    edit(box, lambda d: [r.update(number=n) for r, n in zip(d["records"][1:], (10, 11, 12))])  # no gap between b and c
    before = open(os.path.join(box.root, wl.LIST), "rb").read()
    code, out = box("--session", "s", "set", a, "--after", b)  # an agent renumber would move her b and c
    assert (code, "a renumber would move it" in out, open(os.path.join(box.root, wl.LIST), "rb").read() == before) == (2, True, True), out
    assert box("--session", "s", "set", a, "--after", c)[0] == 0 and listed_ids(box) == [b, c, a]  # an agent moves an agent's number
    code, out = box("--session", "s", "set", b, "--after", a)
    assert (code, "set by the owner" in out) == (2, True)
    for what, argv, said in (("unknown", (a, "--after", "L-99"), "no such record"), ("self", (a, "--before", a), "itself"),
                             ("kind", (a, "--after", "L-1" + TAG), "L-1%s is a milestone, %s is not: a milestone moves among milestones" % (TAG, a)),
                             ("kind2", ("L-1" + TAG, "--after", a), "refused: L-1%s is a milestone, %s is not" % (TAG, a)),
                             ("group", (a, "--after", b, "--milestones", "m1"), "pass --milestones none too"), ("closed", (a, "--after", c), "no place")):
        if what == "closed":
            box("--session", "s", "set", c, "--state", "dropped", "--reason", "r")
        before = open(os.path.join(box.root, wl.LIST), "rb").read()
        code, out = go(*argv)
        assert (code, said in out, open(os.path.join(box.root, wl.LIST), "rb").read() == before) == (2, True, True), (what, out)


def test_owner_set_milestone_and_number_in_one_save(box):  # expected from: one owner write, one source; s7 F8
    for k in ("m1", "m2"):
        box.add(k, "--key", k, kind="milestone", topic="milestones")
    x, y, z = box.add("x", "--milestones", "m1"), box.add("y", "--milestones", "m2"), box.add("z")
    assert box("owner-set", x, "--milestones", "m2", "--after", y, "--by", "pane")[0] == 0
    r = box.store()["records"]
    rx, ry = r[2], r[3]
    assert (rx["milestones"], rx["number"] > ry["number"], rx["owner_source"]["milestones"] == rx["owner_source"]["number"]) == (["m2"], True, True)
    assert box("owner-set", x, "--milestones", "none", "--before", z, "--by", "pane")[0] == 0
    rx = box.store()["records"][2]
    assert "milestones" not in rx and rx["number"] < box.store()["records"][4]["number"] and box("check")[0] == 0


def test_milestone_move_renumbers_no_task(box):  # expected from: the edge (a milestone moves among milestones only), section 2 (add's number)
    for k in ("m1", "m2", "m3"):
        box.add(k, "--key", k, kind="milestone", topic="milestones")
    task = box.add("t")
    edit(box, lambda d: [r.update(number=n) for r, n in zip(d["records"], (1024, 1025, 2048, 1024))])
    assert box("owner-set", "L-3" + TAG, "--after", "L-1" + TAG, "--by", "pane")[0] == 0
    r = box.store()["records"]
    assert [x["number"] for x in r[:3]] == [1024, 3072, 2048] and r[3]["number"] == 1024 and r[3]["id"] == task
    assert wl.milestone_order(r) == ["m1", "m3", "m2"] and "owner_source" not in r[3]
    box.add("m4", "--key", "m4", kind="milestone", topic="milestones")
    assert box.store()["records"][-1]["number"] == 4096


@pytest.mark.parametrize("raw,stage,col", [  # expected from: board.js::install as read 09.12 (raw state, stage -> column)
    ("done", "idea", "done"), ("dropped", None, "dropped"), ("held", "specified", "held"), ("in_work", "idea", "in_work"), ("in_work", "specified", "in_work"),
    ("in_work", None, "in_work"), ("open", "idea", "idea"), ("open", "specified", "specified"), ("open", "in_work", "specified"), ("open", None, "idea"),
    ("specified", None, "specified"), ("specified", "idea", "idea"), (None, None, "idea")])
def test_column_of(raw, stage, col):
    assert wl.column_of({k: v for k, v in (("state", raw), ("stage", stage)) if v}) == col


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


@pytest.mark.parametrize("refusals,code,waits", __import__("test_words").HELD)
def test_add_replace_refused(box, monkeypatch, refusals, code, waits):
    box.add()
    call = ("add", "--kind", "task", "--topic", "gates", "--text", "b", "--source", "session:s1", "--new")
    __import__("test_words").refused_write(monkeypatch, os.path.join(box.root, wl.LIST), lambda: box(*call), refusals, code, waits)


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


def test_discovery_is_not_a_blocker_or_a_release_mark(box, tmp_path):
    # expected from: --discovered-from kept from PR 102; its edges: 20261214-adaptive-workflow-comparison, "Откуда взялась находка".
    origin = box.add("origin")
    repo(box, real_tags=True)
    assert box("owner-set", origin, "--priority", "P1", "--release", "yes", "--by", "pane")[0] == 0
    before = box.store()["records"][0]
    child = box.add("finding", "--discovered-from", origin, kind="bug-forge")
    parent, found = box.store()["records"]
    assert parent == before and found["source"] == "session:s1" and set(found) <= set(wl.MERGE_RULES)
    assert found["discovered_from"] == origin and found["state"] == "open" and not found.get("owner_source")
    card = next(c for c in json.loads(box("view", "--json")[1])["top"] if c["id"] == child)
    assert card["discovered_from"] == origin and card["release"] == "no" and card["priority"] == "P2"  # E5: the child's own value, never the origin's P1
    assert "discovered from " + origin in box("list")[1] and box("check")[0] == 0
    assert f"Discovered while working on {origin} (provenance only)" in box("view")[1]
    assert [c["id"] for c in json.loads(box("view", "--release", "--json")[1])["top"]] == [origin]
    assert box("--session", "s", "set", origin, "--state", "dropped", "--reason", "closed")[0] == 0
    assert json.loads(box("view", "--json")[1])["top"][0]["discovered_from"] == origin
    edit(box, lambda d: d["records"][1].update(discovered_from=child))
    assert box("check")[0] == 1 and "discovered_from" not in box("view", "--json")[1] and "discovered from" not in box("list")[1]
    edit(box, lambda d: d.update(records=[before, before]))
    raw = (tmp_path / wl.LIST).read_bytes()
    assert box(*A, "--discovered-from", origin)[0] == 2 and (tmp_path / wl.LIST).read_bytes() == raw


def test_every_entry_names_its_session(box):  # expected from: fixes spec section 3 and fork K1
    a, b = (box("--session", "s%d" % n, "add", "--kind", "task", "--topic", "gates", "--text", "t%d" % n, "--source", "session:s1", "--new")[1].strip()
            for n in (1, 2))
    for s, *argv in (("s3", "set", a, "--note", "n"), ("s4", "set", a, "--state", "held", "--redecide", "2026-12-01"),
                     ("s5", "set", a, "--probe-action", "ждём " + b, "--probe-who", "lead"), ("s6", "set", a, "--priority", "P1"),
                     ("s7", "set", a, "--state", "in_work"), ("s7", "set", a, "--state", "in_work", "--note", "again"),
                     ("s8", "set", a, "--take-over", "--reason", "r"), ("s8", "set", a, "--state", "dropped", "--reason", "r"),
                     ("s9", "repeat", a, "--source", "session:s1"), ("s10", "owner-set", a, "--priority", "P3", "--by", "pane")):
        code, out = box("--session", s, *argv)
        assert code == 0, (argv, out)
    edit(box, lambda d: [r.update(number=n) for r, n in zip(d["records"], (1, 2))])
    assert box("--session", "s11", "owner-set", b, "--before", a, "--by", "pane")[0] == 0
    rows = [h for r in box.store()["records"] for h in r["history"] + r.get("repeats", [])]
    assert {h.get("session") for h in rows} == {"s%d" % n for n in range(1, 12)}, rows
    today = {"date", "from", "to", "note"}
    for argv, key, want in ((("set", a, "--note", "q"), "history", today), (("repeat", a, "--source", "session:s1"), "repeats", {"date", "source"}),
                            (("owner-set", a, "--priority", "P2", "--by", "pane"), "history", today | {"field"})):
        assert box(*argv)[0] == 0 and set(wl.find(box.store(), a)[key][-1]) == want, argv
    path = os.path.join(box.root, wl.LIST)
    before = open(path, "rb").read()
    for argv in (("repeat", a, "--source", "session:s1"), ("owner-set", a, "--priority", "P1", "--by", "pane")):
        assert box("--session", "a b", *argv)[0] == 2 and open(path, "rb").read() == before, argv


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
    (["--state", "held", "--probe-action", "замер готов", "--probe-who", "ci:tests"], None),
    (["--state", "held", "--probe-action", "look", "--probe-who", "lead"], "no Russian"),
    (["--commit", "abc1234"], "--commit is read only"), (["--answer", "W-1"], "--answer is read only"),  # t-11052BVJ E1-E3
    (["--reason", "r"], "--reason is read only"), (["--state", "open", "--redecide", "2027-01-05"], "--redecide is read only"),
    (["--redecide", "2027-01-05", "--probe-action", "ждём", "--probe-who", "lead"], "not both"),
    (["--state", "held", "--redecide", "2027-01-05", "--reason", "r"], "--reason is read only"),
    (["--redecide", "2027-01-05", "--probe-who", "lead"], "not both"), (["--probe-action", "", "--note", "снято"], "held needs")])
def test_state_required_fields(box, args, said):
    a = box.add()
    before = box.store()
    code, out = box("set", a, *args)
    assert (code == 0) == (said is None) and (said is None or said in out and code == 2 and box.store() == before)


@pytest.mark.parametrize("state", [(), ("--state", "held")])
@pytest.mark.parametrize("text,who,said", [  # spec board-conditions A, edges 1 to 7; {me} the card itself, {shut} a closed one
    ("look", "lead", "name the card"), ("{me}, t-12ABC", "lead", "name the card"), ("L-999ABC", "lead", "L-999ABC"),
    ("{shut}", "lead", "met already"), ("{shut}, {near}", "lead", None), ("look", "ci:tests", None)])
def test_a_leads_condition_names_a_card(box, state, text, who, said):
    me, near, shut = box.add(), box.add("n", "--new"), box.add("s", "--new")
    assert box("set", shut, "--state", "dropped", "--reason", "r")[0] == 0
    when = "ждёт " + text.format(me=me, near=near, shut=shut)
    code, out = box("set", me, *state, "--probe-action", when, "--probe-who", who)
    assert code == (2 if said else 0) and (said or "set") in out, out


def test_condition_of_a_card(box):
    """expected from: the condition of a start or a return stands on the card; a state change drops it, a closed card has none"""
    a, near = box.add(), box.add("near", "--new")
    when = ("--probe-action", "выйдет " + near, "--probe-who", "lead")
    assert wl.condition_of(box.store()["records"][0]) is None
    assert box("set", a, *when)[0] == 0
    rec = box.store()["records"][0]
    assert rec["state"] == "open" and wl.condition_of(rec) == when[1] and rec["history"][-1]["note"] == "condition: " + when[1]
    assert box("set", a, "--state", "held", *when)[0] == 0 and box("set", a, "--redecide", "2027-01-05")[0] == 0
    rec = box.store()["records"][0]
    assert (rec["state"], wl.condition_of(rec)) == ("held", "2027-01-05") and "probe" not in rec
    assert box("--session", "s1", "set", a, "--state", "in_work")[0] == 0 and wl.condition_of(box.store()["records"][0]) is None
    assert "open or held" in box("--session", "s1", "set", a, *when)[1]
    edit(box, lambda d: d["records"][1].update(probe={"action": "ждём", "who": "lead"}))  # stored before the rule
    assert box("set", near, "--note", "n")[0] == 0 and wl.condition_of(box.store()["records"][1]) == "ждём"


def test_question_done_needs_answer(box):  # K3
    q = box.add("ask her", kind="question")
    assert "record a decision" in box("set", q, "--state", "done", "--commit", "abc1234")[1]
    assert box("set", q, "--state", "done", "--answer", "W-1")[0] == 0 and box.store()["records"][0]["for"] == "owner"


def test_set_prints_the_replaced_text(box):  # expected from: spec N3 section 2, row 3
    a = box.add("x")
    edit(box, lambda d: d["records"][0].update(note_ru='два "три"\nчетыре'))
    note = lambda *more: box("--session", "s", "set", a, "--note-ru", "новый", *more)[1]
    assert "replaced" not in note("--for", "zz")
    assert note() == 'set %s\nreplaced note_ru: два "три"\\nчетыре\n' % a and note() == "set %s\n" % a
    assert box("--session", "s", "set", box.add("y"), "--title-ru", "другой", "--note-ru", "новый")[1].split("\n", 1)[1] == "replaced title_ru: заголовок\n"


def test_set_prints_the_replaced_question(box, monkeypatch):  # expected from: spec N3 section 2, build review finding 7
    def ask(q, *head):
        monkeypatch.setattr(sys, "stdin", io.TextIOWrapper(io.BytesIO(q)))
        return box(*head, "--question", "-")
    rid = ask(Q(), "add", "--kind", "question", "--topic", "gates", "--text", "x", "--source", "session:s1", "--new")[1].strip()
    assert 'replaced question: {"text": "т"}' in ask(Q(text="другой"), "--session", "s", "set", rid)[1]
    assert "replaced" not in ask(Q(text="другой"), "--session", "s", "set", rid)[1]


def test_help_ends_with_the_lists_of_the_rows(box, capsys):  # expected from: spec N3 section 2, row 5
    def told(cmd):
        with pytest.raises(SystemExit) as done:
            box(cmd, "--help")
        assert done.value.code == 0
        return capsys.readouterr().out
    box.noprio = box.nofeature = True  # the box reads the rows file to fill add; a help call needs neither
    gone = {"id": "gone", "title": "gone", "retired": True}
    epics = [dict(ROWS_DOC["epics"][0], features=ROWS_DOC["epics"][0]["features"] + [gone])] + ROWS_DOC["epics"][1:]
    with open(os.path.join(box.root, wl.ROWS), "w", encoding="utf-8") as fh:
        json.dump(dict(ROWS_DOC, kinds=ROWS_DOC["kinds"] + named("gone", retired=True), epics=epics,
                       sources=ROWS_DOC["sources"] + [dict(ROWS_DOC["sources"][-1], id="gone", retired=True)]), fh)
    out = told("add")
    assert all(x in out for x in ("kinds: bug-product", "topics: stages", "sources: retro", "features: planning: queue; accept: manual"))
    assert "gone" not in out and not any(x in told("set") for x in ("kinds:", "topics:", "sources:"))
    add = ("add", "--kind", "task", "--topic", "gates", "--text", "x", "--new")
    assert box(*add, "--source", "session:s1", "--feature", "gone")[0] == 2
    code, said = box(*add, "--source", "nope:1", "--feature", "queue")
    assert code == 2 and "known kinds: retro" in said and "gone" not in said
    with open(os.path.join(box.root, wl.ROWS), "w") as fh:
        fh.write("{")
    assert "lists: not read: " in told("add")


def test_line_reference_refused_at_every_write_point(box):  # L-54: 'ratchets.py:358' made refs.py red on push
    t, r = box.add("plain"), "see ratchets.py:358"
    for a in (("add", "--kind", "task", "--topic", "gates", "--text", r, "--source", "session:s1", "--new"), ("set", t, "--note", r),
              ("set", t, "--state", "dropped", "--reason", r), ("set", t, "--state", "held", "--probe-action", r, "--probe-who", "lead")):
        assert "cites a line reference ratchets.py:358: write path::symbol or a key, never a line number" in box(*a)[1]


def test_line_judge_raising_fails_closed(box, monkeypatch):  # E2
    t = box.add("x")
    monkeypatch.setattr(__import__("refs"), "line_ref_tokens", lambda text: 1 / 0)
    assert "text: cannot judge line references: division by zero" in box("set", t, "--note", "y")[1]


@pytest.mark.parametrize("ans, ok", [("D-1", True), ("W-2", False), ("W-3", True), ("D-9", False), ("D-0", False), ("L-5", False), ("", False)])
def test_question_done_by_decision(box, ans, ok):  # E4
    assert (box("set", box.add("ask", kind="question"), "--state", "done", "--answer", ans)[0] == 0) is ok


def test_due_date_on_top_and_check_reads_no_clock(box, monkeypatch):  # K4: a date passing never turns CI red
    box.add("later")
    h = box.add("held")
    box("set", h, "--state", "held", "--redecide", "2026-11-28")
    edit(box, lambda d: d["records"][1].update(redecide="2026-11-26"))
    assert "L-2" + TAG + " held P2 re-decide" in box("view")[1]
    for day in ("2026-12-31", "2026-01-01"):
        monkeypatch.setenv("WORKLIST_TODAY", day)
        assert box("check")[0] == 0


@pytest.mark.parametrize("case", ["removed", "history", "seal", "topic", "dup", "two"])
def test_check_base_red(box, case, tmp_path_factory):  # K5, AR-14
    # Perf (t-2103 15b): the cases share one committed fixture, built by the first and copied by the rest (read-only base)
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
            "seal": lambda d: d["records"][0].update(text="changed"), "two": lambda d: (d["records"].pop(), d["records"][0]["history"].pop())}
    edit(box, cuts[case], reseal=case != "seal")
    code, out = box("check", "--base", "HEAD")
    assert code == 1 and out.startswith("red:")
    assert {"seal": "written outside", "dup": "duplicate id L-1" + TAG, "topic": "nowhere", "removed": "L-2" + TAG}.get(case, "history") in out
    assert [" the base" in a and "git fetch origin" in b and "git merge origin/main" in b and b.isascii() for a, b in zip(out.splitlines(), out.splitlines()[1:]) if b.startswith("door:")] == [True] * (case in ("removed", "history", "two"))  # E1, E3, E4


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
    ({"kind": "nope"}, False, "unknown kind"), ({"source": "session:"}, False, "has no value; write kind:value, known kinds: "),
    ({"source": "zzz:x"}, False, "unknown; write kind:value, known kinds: "),
    ({"source": "retro:logs/retro/absent.md"}, False, "does not exist"), ({"source": "owner:W-9"}, False, "cannot resolve W-9: not in forge/owner-words.yaml " + wl.words.NO_RECORD_DOOR),
    ({"source": "owner:W-2"}, False, "cannot resolve W-2: superseded by W-3 " + wl.words.SUPERSEDED_DOOR),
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
    open(path, "wb").write(good), open(os.path.join(box.root, wl.words.REG), "wb").write(b"{")
    said = box("owner-set", "L-1" + TAG, "--word", "W-1", "--priority", "P1")[1]
    assert "the registry cannot be read: forge/owner-words.yaml:1: " in said and "(door: repair the file the text names" in said
    with pytest.raises(wl.Refuse, match="the registry cannot be read"):
        wl.done_fields({"kind": "question"}, types.SimpleNamespace(answer="W-1"), "s", "t", box.root)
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
    # a take-over lives in the record alone; a reason the text check passes is saved whole with its history, no journal line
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
        assert code == 2 and [h for h in box.store()["records"][0]["history"] if h["note"] == "n"] == []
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
    assert (code, "no committed list: owner fields not judged" in out) == (0, True)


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
    ({"source": "session:"}, [wl.NO_VALUE_TEXT % ("session:", ", ".join(wl.ids_of(ROWS_DOC, "sources")))]),  # source_problem's message is passed through
    ({"state": "weird"}, ["state 'weird' unknown"]),
    ({"state": "held"}, ["state held lacks its required field"]),
    ({"state": "held", "probe": {"action": "look"}}, ["state held lacks its required field"]),  # probe needs who too
    ({"state": "held", "probe": {"action": "look", "who": "lead"}}, []),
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


def test_mark_is_red_in_any_field(box):  # expected from: fixes spec section 4: the mark in ANY field is red
    rows = wl.load_rows(box.root)
    for field in [f for f, rule in wl.MERGE_RULES.items() if rule == "scalar"] + list(wl.GROUPS):
        probs = wl.record_problems(dict(GOOD, **{field: wl.MARK}), rows, box.root)
        assert any(p.startswith(field + " holds the mark") for p in probs), (field, probs)
    box.add()
    edit(box, lambda d: d["records"][0].update(text=wl.MARK))
    assert box("check")[0] == 1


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
    data = json.load(open(path, encoding="utf-8"))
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


# ---- N2 (landing): the stores' merge driver, the gate, the loss detector. Expected values come from the landing spec card N2 and
# the decisions it carries, never from a run. Git rows run real git in a clone of one module-scoped world.
import words  # noqa: E402

STORE = os.path.join("forge", "worklist.yaml")


def sh(root, *a, ok=True):
    r = subprocess.run(["git", "-C", str(root), "-c", "user.name=t", "-c", "user.email=t@t", "-c", "core.editor=true"] + list(a),
                       capture_output=True, text=True)
    assert not ok or r.returncode == 0, r.stderr
    return r


def put(root, *a, s="sa"):
    return wl.main(["--root", str(root), "--session", s] + [str(x) for x in a])


def rec_add(root, text, s="sa"):
    return put(root, "add", "--kind", "task", "--topic", "gates", "--text", text, "--source", "session:s1", "--new", "--title-ru", "заголовок", "--feature", "queue", "--priority", "P2", s=s)


def word_add(root, n, s="sa"):
    r = {"kind": "word", "date": "2026-11-25~01:30", "scope": "forge", "scope_by": "owner", "asked": "q%d%s" % (n, s), "carrier": "forge/specs/p.md (h)",
         "words": "w%d" % n, "executed_in": [], "open": "not traced"}
    return words.add(str(root), json.dumps(r).encode(), s)


@pytest.fixture(scope="module")
def world(tmp_path_factory):
    root = tmp_path_factory.mktemp("world")
    os.makedirs(os.path.join(root, "forge"))
    write_rows(root)
    write_data(root)
    shutil.copy(os.path.join(REPO, ".gitattributes"), os.path.join(root, ".gitattributes"))
    assert words.create_empty(str(root)) is None and words.create_empty(str(root), words.FORGE_REG) is None
    sh(root, "init", "-q", "-b", "main")
    assert rec_add(root, "base one") == 0
    sh(root, "add", "-A"), sh(root, "commit", "-qm", "base")
    return root


@pytest.fixture
def clone(world, tmp_path, capsys):
    root = tmp_path / "c"
    sh(world, "clone", "-q", str(world), str(root))
    for d in ("tools", "board"):  # the driver resolves forge/tools/worklist.py at the work-tree top (M4)
        shutil.copytree(os.path.join(REPO, "forge", d), os.path.join(root, "forge", d), ignore=shutil.ignore_patterns("__pycache__"))
    for key, value in words.driver_keys():
        sh(root, "config", key, value)
    sh(root, "branch", "theirs")
    return root


def on(root, branch, *fns):
    """Check out branch, run fns(root), commit by named path."""
    sh(root, "checkout", "-q", branch)
    for fn in fns:
        assert fn(root) in (0, None)
    sh(root, "commit", "-qam", "w", "--allow-empty")


def ids_at(root, path=STORE):
    return [r["id"] for r in json.load(open(os.path.join(root, path), encoding="utf-8"))["records"]]


def test_merge_driver_host(clone):
    """card N2 first row: config = words.driver_want(), both sides ran worklist.py add and words.py add; git merge exits 0, both stores hold
    both sides' records, two parents, check --base green; again by `git -C forge merge`."""
    for k, cwd in enumerate((clone, os.path.join(clone, "forge"))):
        on(clone, "theirs", lambda r: rec_add(r, "theirs %d" % k, "sb"), lambda r: word_add(r, 1, "sb"))
        on(clone, "main", lambda r: rec_add(r, "ours %d" % k), lambda r: word_add(r, 1))
        pre = sh(clone, "rev-parse", "HEAD").stdout.strip()
        assert sh(cwd, "merge", "-q", "theirs", ok=False).returncode == 0
        assert len(sh(clone, "rev-list", "--parents", "-n", "1", "HEAD").stdout.split()) == 3
        assert put(clone, "check", "--base", pre) == 0
    assert len(ids_at(clone)) == 5 and len(ids_at(clone, words.REG)) == 4
    recs, err = words.parse_bytes(open(os.path.join(clone, words.REG), "rb").read(), "r", True)
    assert err is None and words.registry_findings(recs)[0] == []


def test_merge_landing_three(clone, capsys):
    """Three landings (A->M, M->A, A->M), each side `set X --note` before each; every merge exits 0, check --base green against
    each parent, every note once. Red before: the prefix rule refused landing 2."""
    x = ids_at(clone)[0]
    for n, (dst, src) in enumerate([("main", "theirs"), ("theirs", "main"), ("main", "theirs")]):
        for br in ("main", "theirs"):
            on(clone, br, lambda r: put(r, "set", x, "--note", "%s%d" % (br, n), s=br))
        sh(clone, "checkout", "-q", dst)
        assert sh(clone, "merge", "-q", src, ok=False).returncode == 0
        for parent in ("HEAD^1", "HEAD^2"):
            assert put(clone, "check", "--base", parent) == 0, capsys.readouterr().out
    notes = [h["note"] for h in json.load(open(os.path.join(clone, STORE), encoding="utf-8"))["records"][0]["history"] if not h["note"].startswith(("number by", "priority by"))]
    assert sorted(notes) == sorted("%s%d" % (b, n) for b in ("main", "theirs") for n in range(3))


def test_check_base_is_where_the_branch_left_main(clone, capsys):  # expected from: edge E4 (a story-flow push of 25.12.2026, L-654BVV)
    import ci
    on(clone, "main", lambda r: put(r, "set", ids_at(r)[0], "--note", "on main only"))
    on(clone, "theirs")
    assert put(clone, "check", "--base", "main") == 1, capsys.readouterr().out
    assert put(clone, "check", "--base", ci.branch_base("main", root=str(clone))) == 0, capsys.readouterr().out


def stopped(clone, config, ours, theirs):
    """Both sides write, then `git merge` stops (exit 1); returns that merge's completed process, its output holding the driver's lines."""
    if config:
        sh(clone, "config", "merge.forge-store.driver", config)
    else:
        sh(clone, "config", "--unset", "merge.forge-store.driver")
        sh(clone, "config", "--unset", "merge.forge-store.recursive")  # a clone no start hook set: recursive alone ends git 128
    on(clone, "theirs", theirs)
    on(clone, "main", ours)
    r = sh(clone, "merge", "-q", "theirs", ok=False)
    assert r.returncode == 1
    return r


@pytest.mark.parametrize("n,config", [(1, None), (2, '"/no/such/python" -B forge/tools/worklist.py merge %O %A %B %P'), (3, "false"), (4, words.driver_want()), (5, words.driver_want())])
def test_merge_driver_states(clone, capsys, n, config):
    """card N2 states rows 1-5 (unset, missing python, `false`, a true conflict, ours hand-edited): git exit 1; add, reseal, words add exit 2
    naming the door; store bytes unchanged; abort, cause removed, merge exit 0, check --base green. Red before: reseal exited 0 mid-merge."""
    x = ids_at(clone)[0]
    def hand(r):
        d = json.load(open(os.path.join(r, STORE), encoding="utf-8"))
        d["records"][0]["text"] = "edited"
        open(os.path.join(r, STORE), "w", encoding="utf-8").write(wl.render(d["records"], d["reseals"]).replace(wl.seal_of(d["records"]), "0" * 64))
    ours = {4: lambda r: put(r, "set", x, "--state", "dropped", "--reason", "a"), 5: hand}.get(n, lambda r: rec_add(r, "ours"))
    theirs = (lambda r: put(r, "set", x, "--state", "dropped", "--reason", "b", s="sb")) if n == 4 else (lambda r: rec_add(r, "theirs", "sb"))
    merged = stopped(clone, config, ours, theirs)
    if n == 4:  # states row 4: the driver's conflict line names the id and the field
        assert any(l.startswith("conflict:") and x in l and "state" in l for l in (merged.stdout + merged.stderr).splitlines())
    path, before = os.path.join(clone, STORE), open(os.path.join(clone, STORE), "rb").read()
    capsys.readouterr()
    for call in (lambda: rec_add(clone, "z"), lambda: put(clone, "reseal", "--reason", "x"), lambda: word_add(clone, 9)):
        got, out = call(), capsys.readouterr().out
        assert got == 2 and "door: git merge --abort;" in out and ("driver is not set" in out) == (n < 4), out
    assert open(path, "rb").read() == before
    sh(clone, "merge", "--abort")
    fix = {4: lambda r: put(r, "set", x, "--state", "dropped", "--reason", "b"), 5: lambda r: put(r, "reseal", "--reason", "x")}
    if n < 4:
        sh(clone, "config", "merge.forge-store.driver", words.driver_want())
    on(clone, "main", fix.get(n, lambda r: 0))
    pre = sh(clone, "rev-parse", "HEAD").stdout.strip()
    assert sh(clone, "merge", "-q", "theirs", ok=False).returncode == 0
    assert put(clone, "check", "--base", pre) == 0, capsys.readouterr().out


@pytest.mark.parametrize("n", ["hold", "owner", "scalar"])
def test_merge_two_bases_refuses_until_both_agree(clone, n):  # expected from: fixes spec section 4, a refusal where one side was picked
    x = ids_at(clone)[0]

    def does(br, s, *calls):
        on(clone, br, *[lambda r, c=c: put(r, c[0], x, *c[1:], s=s) for c in calls])
        return sh(clone, "rev-parse", "HEAD").stdout.strip()

    if n == "owner":
        for k in (1, 2, 3):
            assert word_add(clone, k) == 0
        w1, w2, w3 = ids_at(clone, words.REG)

        def word(p, w):
            return ("owner-set", "--priority", p, "--word", w)
        does("main", "sa", word("P2", w1))
        sh(clone, "branch", "-f", "theirs", "main")
        a1, a2, b1, b2, door = word("P1", w2), word("P2", w1), word("P3", w3), word("P2", w1), [word("P2", w1)]
    elif n == "hold":
        a1, a2 = b1, b2 = ("set", "--state", "in_work"), ("set", "--state", "open")
        door = [("set", "--take-over", "--reason", "r"), a2]
    else:

        def title(t):
            return ("set", "--title-ru", t)
        a1, a2, b1, b2, door = title("раз"), title("заголовок"), title("два"), title("заголовок"), [title("заголовок")]
    first_a, _ = does("main", "sa", a1), does("main", "sa", a2)
    first_b, _ = does("theirs", "sb", b1), does("theirs", "sb", b2)
    for br, commit in (("main", first_b), ("theirs", first_a)):
        sh(clone, "checkout", "-q", br), sh(clone, "merge", "-q", commit)
    assert len(sh(clone, "merge-base", "--all", "main", "theirs").stdout.split()) == 2
    sh(clone, "checkout", "-q", "main")
    before = open(os.path.join(clone, STORE), "rb").read()
    r = sh(clone, "merge", "-q", "theirs", ok=False)
    assert r.returncode == 1 and "merge bases disagree" in r.stdout + r.stderr, r.stdout + r.stderr
    sh(clone, "merge", "--abort")
    assert open(os.path.join(clone, STORE), "rb").read() == before
    does("main", "sa", *door), does("theirs", "sb", *door)
    sh(clone, "checkout", "-q", "main")
    assert sh(clone, "merge", "-q", "theirs", ok=False).returncode == 0 and put(clone, "check") == 0


def test_equal_entries_of_two_sessions_both_stay(clone, monkeypatch):  # expected from: fixes spec section 3: one entry per call, none lost
    monkeypatch.setattr(wl, "now_ts", lambda: "2026-11-27T10:00:00Z")
    x = ids_at(clone)[0]
    was = len(json.load(open(os.path.join(clone, STORE), encoding="utf-8"))["records"][0]["history"])
    calls = [("set", x, "--state", "in_work"), ("set", x, "--state", "open"), ("set", x, "--note", "same"),
             ("repeat", x, "--source", "session:s1"), ("owner-set", x, "--priority", "P1", "--by", "pane")]
    for br, s in (("theirs", "sb"), ("main", "sa")):
        on(clone, br, *[lambda r, c=c, s=s: put(r, *c, s=s) for c in calls])
    assert sh(clone, "merge", "-q", "theirs", ok=False).returncode == 0
    rec = json.load(open(os.path.join(clone, STORE), encoding="utf-8"))["records"][0]
    kinds = [(h["from"], h["to"], h["note"]) for h in rec["history"][was:]]
    assert sorted(kinds.count(k) for k in set(kinds)) == [2, 2, 2, 2] and len(rec["repeats"]) == 2, rec


def test_merge_loss_detector(clone, capsys):
    """card N2 (7): stopped by `false`, concluded by hand (git add + merge --continue) -> check --base red naming theirs' id and its parent."""
    stopped(clone, "false", lambda r: rec_add(r, "ours"), lambda r: rec_add(r, "theirs", "sb"))
    theirs_id = json.loads(sh(clone, "show", "theirs:" + STORE.replace("\\", "/")).stdout)["records"][-1]["id"]
    pre = sh(clone, "rev-parse", "HEAD").stdout.strip()
    sh(clone, "add", STORE.replace("\\", "/"), words.REG), sh(clone, "merge", "--continue")
    capsys.readouterr()
    assert put(clone, "check", "--base", pre) == 1
    out = capsys.readouterr().out
    assert theirs_id in out and "of parent %s is gone" % sh(clone, "rev-parse", "theirs").stdout[:8] in out and "door:" not in out  # E3


def test_merge_driver_own_fault_and_seal_sides(tmp_path, capsys):
    """card N2 (4): a missing B or a path with no store row -> exit 2, A byte-identical, the door with ABORT_ANY; a hand-edited theirs or a
    non-canonical words side -> exit 1 naming the side."""
    a = tmp_path / "a"
    a.write_bytes(b"keep")
    (tmp_path / "o").write_bytes(b"")
    for args in (["merge", tmp_path / "o", a, tmp_path / "nob", wl.LIST], ["merge", tmp_path / "o", a, a, "forge/nope.yaml"]):
        assert wl.main([str(x) for x in args]) == 2
        assert words.ABORT_ANY in capsys.readouterr().out and a.read_bytes() == b"keep"
    good = wl.render([R("L-1")], []).encode()
    code = wl.merge_bytes(wl.LIST, b"", good, good.replace(b'"seal": "', b'"seal": "0'))
    assert code[0] is None and code[1][0].startswith("theirs: ")
    assert wl.merge_bytes(words.REG, b"", words.render([]).encode(), b'{"schema":"words/2","records":[]}')[1][0].startswith("theirs: ")


def test_inner_driver_command(tmp_path):  # expected from: seams S2 (the command), fixes spec section 4
    def inner(path, *sides):
        files = [tmp_path / n for n in "oab"]
        for f, raw in zip(files, sides):
            f.write_bytes(raw.encode())
        return wl.main(["merge", "--inner"] + [str(f) for f in files] + [path]), files[1].read_bytes()

    one, two = ({"id": "W-%d" % n, "kind": "word"} for n in (1, 2))
    code, a = inner(words.REG, words.render([]), words.render([one]), words.render([two]))
    assert code == 0 and [r["id"] for r in json.loads(a)["records"]] == ["W-1", "W-2"]
    held = wl.render([R("L-1", history=[{"note": "h"}])], [])
    assert inner(wl.LIST, held, held, wl.render([R("L-1")], [])) == (1, held.encode())


def R(i, **kw):
    r = {"id": i, "kind": "task", "topic": "gates", "text": "t", "source": "session:s1", "created": "2026-11-27", "state": "open"}
    return dict(r, **kw)


def D(*recs, reseals=()):
    return {"schema": wl.SCHEMA, "records": list(recs), "reseals": list(reseals)}


def test_merge3_both_sides_and_rules():
    """card N2 (1) rows: both repeat -> both entries, history untouched; both set --note -> union ours first, base_problems empty; --priority
    P2 against --release yes -> agent_source holds both; owner against agent, equal value -> owner's source; unruled field -> refused."""
    h = lambda n: {"date": "d", "from": "open", "to": "open", "note": n}  # noqa: E731
    base = D(R("L-1", history=[h("h0")]))
    ref = lambda o, t: wl.merge3(base, D(o), D(t))  # noqa: E731
    m, p = ref(R("L-1", history=[h("h0")], repeats=[{"source": "a"}]), R("L-1", history=[h("h0")], repeats=[{"source": "b"}]))
    assert p == [] and m["records"][0]["repeats"] == [{"source": "a"}, {"source": "b"}] and m["records"][0]["history"] == [h("h0")]
    m, p = ref(R("L-1", history=[h("h0"), h("a")]), R("L-1", history=[h("h0"), h("b")]))
    assert p == [] and [x["note"] for x in m["records"][0]["history"]] == ["h0", "a", "b"] and m["seal"] == wl.seal_of(m["records"])
    m, p = ref(R("L-1", history=[h("h0")], priority="P2", agent_source={"priority": "sa"}),
               R("L-1", history=[h("h0")], release="yes", marked_after_tag="none", agent_source={"release": "sb"}))
    assert p == [] and m["records"][0]["agent_source"] == {"priority": "sa", "release": "sb"} and m["records"][0]["priority"] == "P2"
    m, p = ref(R("L-1", history=[h("h0")], priority="P2", agent_source={"priority": "sa"}), R("L-1", history=[h("h0")], priority="P2", owner_source={"priority": "W-1"}))
    assert p == [] and m["records"][0]["owner_source"] == {"priority": "W-1"} and "agent_source" not in m["records"][0]
    assert ref(R("L-1", history=[h("h0")], zzz=1), R("L-1", history=[h("h0")]))[1] == ["L-1 zzz: no merge rule"]
    z = D(R("L-1", history=[h("h0")], zzz=1))
    assert wl.merge3(z, z, z)[1] == []
    assert ref(R("L-1", history=[h("h0")], state="dropped", reason="a"), R("L-1", history=[h("h0")], state="dropped", reason="b"))[1] == ["L-1 state: changed on both sides"]
    assert wl.merge3(base, D(R("L-1", history=[h("h0")])), D())[1][0] == "L-1: present at the base, gone on theirs"
    assert wl.merge3(D(), D(R("L-1")), D(R("L-1", text="x")))[1] == ["L-1: clash, two different records"]
    rel = lambda **kw: D(R("L-1", release="yes", marked_after_tag="none", **kw))  # noqa: E731
    m, p = wl.merge3(D(R("L-1")), rel(agent_source={"release": "sa"}), rel(owner_source={"release": "W-1"}))
    assert p == [] and m["records"][0]["owner_source"] == {"release": "W-1"} and "agent_source" not in m["records"][0]
    hh = lambda k: D(R("L-1", history=[h("x")] * k))  # noqa: E731  counts: a doubled entry gone on a side is a loss, one added is kept
    assert wl.merge3(hh(2), hh(2), hh(1))[1] == ["L-1 history: an entry of the base is gone on theirs"]
    assert wl.merge3(hh(1), D(R("L-1", history=[h("x"), h("y")])), hh(2))[0]["records"][0]["history"] == [h("x"), h("y"), h("x")]
    assert wl.merge3(D(R("L-1", repeats=[{"s": 1}] * 2)), D(R("L-1", repeats=[{"s": 1}])), D(R("L-1", repeats=[{"s": 1}] * 2)))[1][0].endswith("gone on ours")
    ms = lambda v, src: D(R("L-1", milestones=v, **{src[0]: {"milestones": src[1]}}))  # noqa: E731  milestones with their source
    m, p = wl.merge3(D(R("L-1")), ms(["a"], ("agent_source", "sa")), ms(["a"], ("owner_source", "W-1")))
    assert p == [] and m["records"][0]["owner_source"] == {"milestones": "W-1"} and "agent_source" not in m["records"][0]
    assert wl.merge3(D(R("L-1")), ms(["a"], ("agent_source", "sa")), ms(["b"], ("agent_source", "sb")))[1] == ["L-1 milestones: changed on both sides"]
    good = wl.render([R("L-1")], []).encode()
    assert wl.merge_bytes(wl.LIST, good.replace(b'"seal": "', b'"seal": "0'), good, good)[1] == []  # the base is judged by shape, not seal

    def discovered(rid):
        return wl.render([R("L-1"), R("L-2", discovered_from=rid)], []).encode()

    assert wl.merge_bytes(wl.LIST, good, good, discovered("L-1")) == (discovered("L-1"), [])
    for bad in ("L-2", "L-9"):
        raw, problems = wl.merge_bytes(wl.LIST, good, good, discovered(bad))
        assert raw is None and problems[0].startswith("L-2: discovered_from")


def test_merge3_inner_marks():  # expected from: the table of T3, fixes spec section 5
    def merged(b, o, t, inner=True):
        data, probs = wl.merge3(*(D(R("L-1", **side)) for side in (b, o, t)), inner=inner)
        return data and data["records"][0], probs

    mark = {"title_ru": wl.MARK}

    def hold(s):
        return {"state": "in_work", "by": s, "since": s}

    def pr(p, src, w):
        return {"priority": p, src: {"priority": w}}

    a, b = {"title_ru": "a"}, {"title_ru": "b"}
    for base, ours, theirs, want, absent in (
            ({}, hold("sa"), hold("sb"), {"state": wl.MARK}, ("by", "since")),
            (pr("P2", "owner_source", "W-1"), pr("P1", "owner_source", "W-2"), pr("P3", "owner_source", "W-3"), {"priority": wl.MARK}, ("owner_source",)),
            ({}, {"discovered_from": "L-2"}, {"discovered_from": "L-3"}, {"discovered_from": wl.MARK}, ()),
            (a, mark, a, mark, ()),
            (mark, mark, b, mark, ()),
            ({"state": wl.MARK}, {"state": wl.MARK}, {"state": "dropped", "reason": "b"}, {"state": wl.MARK}, ("reason",)),
            ({}, pr("P2", "agent_source", "sa"), pr("P2", "owner_source", "W-1"), pr("P2", "owner_source", "W-1"), ("agent_source",)),
            (a, b, a, b, ())):
        rec, probs = merged(base, ours, theirs)
        assert probs == [] and {k: rec.get(k) for k in want} == want and not set(absent) & set(rec), (base, ours, theirs, rec, probs)
    assert merged({}, {"zzz": 1}, {})[1] == ["L-1 zzz: no merge rule"]
    gone = {"history": [{"note": "h"}]}
    assert merged(gone, gone, {})[1] == ["L-1 history: an entry of the base is gone on theirs"]
    assert merged(mark, b, {"title_ru": "c"}, inner=False)[1] == ["L-1 title_ru: " + wl.DISAGREE]
    rec, probs = merged(mark, b, b, inner=False)
    assert probs == [] and rec["title_ru"] == "b"


def test_check_base_cannot_judge(box, monkeypatch):
    """card N2 states: a git failure on the merge walk -> `cannot judge`, exit 2, never green (G8)."""
    box.add("one")
    repo(box)
    real = wl.git
    monkeypatch.setattr(wl, "git", lambda root, *a: (None, "boom") if "rev-list" in a else real(root, *a))
    code, out = box("check", "--base", "HEAD")
    assert code == 2 and "cannot judge: boom" in out


def test_merge_rules_cover_fields(box):
    """card N2 test row: a record through add, repeat, every set state, --take-over, --priority, --release, owner-set carries only keys
    MERGE_RULES names (an unnamed field would refuse every merge: I2)."""
    repo(box, real_tags=True)
    a = box.add("one", "--priority", "P2", "--release", "yes")
    box("repeat", a, "--source", "session:s2")
    for st, extra in (("held", ["--redecide", "2026-12-01"]), ("in_work", []), ("dropped", ["--reason", "r"]), ("open", [])):
        box("--session", "s", "set", a, "--state", st, *extra)
        assert set(box.store()["records"][0]) <= set(wl.MERGE_RULES)
    box("--session", "s", "set", a, "--state", "in_work")
    box("--session", "t", "set", a, "--take-over", "--reason", "x")
    box("owner-set", a, "--priority", "P1", "--by", "pane 2026-11-27T00:00:00Z")
    assert set(box.store()["records"][0]) <= set(wl.MERGE_RULES)


def test_merge_rules_cover_new_fields(box, monkeypatch):  # I5: every field the new flags write has a MERGE_RULES row
    box.add("m", "--key", "phase-1", kind="milestone", topic="milestones")
    q = json.dumps({"text": "в?", "options": [{"id": "a", "label": "A"}]}).encode()
    monkeypatch.setattr(sys, "stdin", io.TextIOWrapper(io.BytesIO(q)))
    box.add("a", "--note-ru", "n", "--feature", "manual", "--milestones", "phase-1", "--stage", "idea", "--key", "k1", "--question", "-", kind="question")
    rec = box.store()["records"][1]
    assert box("--session", "s", "set", rec["id"], "--resolve", "done it")[0] == 0
    assert box("owner-set", rec["id"], "--milestones", "none", "--by", "pane")[0] == 0
    rec = box.store()["records"][1]
    assert {"title_ru", "note_ru", "feature", "stage", "key", "question"} <= set(rec) <= set(wl.MERGE_RULES) and rec["question"]["resolved"] == "done it"


def test_git_list_path(box):
    """card N2 (6): owner-words.yaml read at a ref by the words parser; a path absent at the ref -> (None, None)."""
    repo(box)
    recs, err = wl.git_list(box.root, "HEAD", words.REG, words.parse_bytes)
    assert err is None and [r["id"] for r in recs] == ["W-1", "W-2", "W-3", "D-1"]
    assert wl.git_list(box.root, "HEAD", "forge/none.yaml") == (None, None)


def test_writable_refuses_a_stale_seal(box):
    """finding 4: a store edited by hand (stale seal) takes no write; the reseal text is named, the bytes stay."""
    box.add("one")
    edit(box, lambda d: d["records"][0].update(text="by hand"), reseal=False)
    path = os.path.join(box.root, wl.LIST)
    before = open(path, "rb").read()
    code, out = box("add", "--kind", "task", "--topic", "gates", "--text", "z", "--source", "session:s1", "--new")
    assert code == 2 and "seal mismatch): after the Lead reads the diff, `worklist.py reseal" in out
    assert open(path, "rb").read() == before


MS = "k" * 60  # one 60-character key, the limit
A = ("add", "--kind", "task", "--topic", "gates", "--text", "x", "--source", "session:s1", "--new")
S = lambda *x: ("--session", "s", "set", "L-1" + TAG, *x)  # noqa: E731  `set` of the first record the box made
Q = lambda **kw: json.dumps(dict({"text": "т"}, **kw)).encode()  # noqa: E731
OPTS = lambda n: [{"id": "o%d" % i, "label": "l"} for i in range(n)]  # noqa: E731


@pytest.mark.parametrize("cmd,stdin,code,said", [  # each cell of section 2 for the new fields; expected from: section 2 of the draft
    (A + ("--title-ru", "т" * 500), None, 0, "L-"), (A + ("--title-ru", "т" * 501), None, 2, "over 500"), (A + ("--title-ru", ""), None, 2, "is empty"),
    (A + ("--title-ru", "a\nb"), None, 2, "newline"), (A + ("--title-ru", "см. a.py:12"), None, 2, "line reference"),
    (A + ("--note-ru", "n" * 1500), None, 0, "L-"), (A + ("--note-ru", "n" * 1501), None, 2, "over 1500"), (A + ("--note-ru", ""), None, 2, "is empty"),
    (A + ("--feature", "manual"), None, 0, "L-"), (A + ("--feature", "nope"), None, 2, "not in the epics of forge/worklist-rows.yaml; known (<epic>: <its features>): planning: queue; accept: manual"), (A + ("--feature", ""), None, 2, "not in the epics"),
    (A + ("--milestones", "phase-1"), None, 0, "L-"), (A + ("--milestones", "phase-1,phase-1"), None, 0, "L-"), (A + ("--milestones", "none"), None, 0, "L-"),
    (A + ("--milestones", ","), None, 2, "takes keys"), (A + ("--milestones", "zz"), None, 2, "unknown milestone"), (A + ("--milestones", "old"), None, 2, "unknown milestone"),
    (A + ("--stage", "in_work"), None, 0, "L-"), (A + ("--stage", "done"), None, 2, "--stage takes"), (A + ("--stage", ""), None, 2, "--stage takes"),
    (A + ("--key", MS), None, 0, "L-"), (A + ("--key", MS + "k"), None, 2, "1-60"), (A + ("--key", "a b"), None, 2, "1-60"), (A + ("--key", "a,b"), None, 2, "1-60"),
    (A + ("--key", ""), None, 2, "1-60"), (A + ("--key", "phase-1"), None, 2, "another record"), (A + ("--key", "L-1" + TAG), None, 2, "record id"),
    (S("--title-ru", "т"), None, 0, "set L-1"), (S("--resolve", "r"), None, 2, "holds a question"), (S("--question", "-", "--resolve", "r"), Q(), 2, "not both"), (S(), None, 2, "nothing to set"),
    (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(), 0, "L-"), (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(text="q" * 501), 2, "over 500"),
    (A[:2] + ("question",) + A[3:] + ("--question", "-"), b"{}", 2, "non-empty"), (A[:2] + ("question",) + A[3:] + ("--question", "-"), b'{"resolved": "r"}', 0, "L-"),
    (A[:2] + ("question",) + A[3:] + ("--question", "-"), b'{"resolved": ""}', 2, "is empty"), (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(when="x"), 2, "when"),
    (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(text="ask"), 2, "text holds no Russian"), (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(context="why"), 2, "context holds no Russian"),
    (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(zz=1), 2, "key 'zz'"), (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(options=[dict(OPTS(1)[0], zz=1)]), 2, "key 'zz'"),
    (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(options=OPTS(10)), 0, "L-"), (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(options=OPTS(11)), 2, "at most 10"),
    (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(options=OPTS(1) * 2), 2, "twice"), (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(related="L-9"), 2, "not a record"),
    (A[:2] + ("question",) + A[3:] + ("--question", "-"), b"{", 2, "not JSON"), (A[:2] + ("question",) + A[3:] + ("--question", "-"), b"\xff", 2, "not UTF-8"),
    (A + ("--question", "-"), Q(), 2, "for --kind question"),
    (A + ("--discovered-from", "W-1"), None, 2, "discovered_from"),
    (A + ("--discovered-from", "L-9"), None, 2, "discovered_from"),
    (A + ("--discovered-from", "L-3" + TAG, "--discovered-from", "L-3" + TAG), None, 2, "only once"),
])
def test_new_field_battery(box, monkeypatch, cmd, stdin, code, said):
    box.add("first", "--key", "phase-1", kind="milestone", topic="milestones")  # L-1: the live milestone `phase-1`
    box.add("gone", "--key", "old", kind="milestone", topic="milestones")
    assert box("--session", "s", "set", "L-2" + TAG, "--state", "dropped", "--reason", "r")[0] == 0
    box.add("t")
    if stdin is not None:
        monkeypatch.setattr(sys, "stdin", io.TextIOWrapper(io.BytesIO(stdin)))
    got, out = box(*cmd)
    assert (got, said in out) == (code, True), out
    if code == 0 and "--milestones" in cmd and cmd[-2] == "--milestones":  # deduped; `none` leaves no field
        assert box.store()["records"][-1].get("milestones") == {"phase-1": ["phase-1"], "phase-1,phase-1": ["phase-1"], "none": None}[cmd[-1]]


def test_title_required_and_carried_and_stored_shapes(box):  # section 2: add needs title_ru; carried; stored [] and numbers red
    box.notitle = True
    code, out = box(*A)
    assert (code, "title_ru is required: the plain title the board shows, in the project's chat language" in out) == (2, True)
    box.notitle = False
    rows, a = wl.load_rows(box.root), box.add("one")
    good = dict(GOOD, owner_source={"number": PANE, "milestones": PANE}, history=[{"field": "number"}, {"field": "milestones"}])
    probs = lambda **kw: wl.record_problems(dict(good, **kw), rows, box.root)  # noqa: E731
    for n in (0, -1, 1.5, True, "1", 2**31):
        assert probs(number=n) == ["number value %r unknown" % (n,)], n
    assert probs(number=2**31 - 1) == [] and probs(number=1) == []
    for ms in ([], ["a", "a"]):
        assert probs(milestones=ms) == ["milestones value %r unknown" % (ms,)], ms
    assert probs(milestones=["a"]) == []
    for f in ("refs", "owner_ids"):
        assert probs(**{f: []}) != [], f
    assert probs(owner_ids=["W-1", "W-1"]) != [] and probs(refs=[{"id": "a"}]) != [] and probs(refs=[{"id": "i", "source": "s", "title": "t"}] * 61) != []
    sha = "forge/board/plan.json@abc1234"
    assert probs(state="done", carried=sha) == [] and probs(state="held", carried=sha) == []  # carried stands for commit / probe
    assert probs(carried=sha) != [] and probs(state="done", carried="plan.json@abc1234") != []
    assert probs(kind="question", state="done", carried=sha) == ["state done lacks its required field"]  # carried is no question's answer
    recs = [dict(good, id="L-1", kind="milestone", state="dropped", key="old"), dict(good, id="L-2", kind="milestone", key="k"), dict(good, id="L-3", kind="milestone", key="k")]
    xp = lambda rec: wl.record_problems(dict(good, **rec), rows, box.root, recs)  # noqa: E731
    assert "milestone 'old' is not a live milestone key" in xp(dict(milestones=["old"])) and "milestone 'zz' is not a live milestone key" in xp(dict(milestones=["zz"]))
    assert "key 'k' is not unique" in xp(dict(key="k")) and "key 'L-1' is a record id" in xp(dict(key="L-1"))
    assert "a milestone record carries no milestones" in xp(dict(kind="milestone", milestones=["k"]))
    for doc, said in (("/x", "is not relative to forge/"), ("forge/x", "is not relative to forge/"), ("x" * 201, "doc is not a path of 1-200")):
        assert any(said in p for p in probs(doc=doc)), doc
    box("--session", "s", "set", a, "--state", "done", "--commit", "abc1234")
    edit(box, lambda d: d["records"][0].update(carried=sha))
    assert box("check")[0] == 0 and box("repeat", a, "--source", "session:s2")[0] == 0 and "carried" not in box.store()["records"][0]


def test_owner_set_roads_milestones(box):  # road: owner-set writes owner_source `pane <ts>`; an agent is then refused; no field -> the widened refusal
    box.add("m", "--key", "phase-1", kind="milestone", topic="milestones")
    a = box.add("card")
    assert box("owner-set", a, "--milestones", "phase-1", "--by", "pane")[0] == 0
    rec = box.store()["records"][1]
    assert rec["milestones"] == ["phase-1"] and wl.PANE_RE.fullmatch(rec["owner_source"]["milestones"]) and box("check")[0] == 0
    code, out = box("--session", "s9", "set", a, "--milestones", "none")
    assert (code, "set by the owner" in out) == (2, True) and box.store()["records"][1]["milestones"] == ["phase-1"]
    assert box("owner-set", a, "--by", "pane")[1] == "refused: owner-set needs one of --state, --priority, --release, --milestones, --before, --after\n"
    assert box("owner-set", "L-1" + TAG, "--milestones", "phase-1", "--by", "pane")[0] == 2  # a milestone record carries none


# One-tracker N7: `--doc` (K-k) and the retired import-board.
def test_set_doc(box):  # expected from: doc_problem, K-k (relative to forge/, 1-200 characters), s4 (`none` drops)
    a = box.add("one", "--doc", "specs/x.md")
    assert box.store()["records"][0]["doc"] == "specs/x.md"
    assert box("--session", "s", "set", a, "--doc", "specs/y.md")[0] == 0 and box.store()["records"][0]["doc"] == "specs/y.md"
    assert box("--session", "s", "set", a, "--doc", "none")[0] == 0 and "doc" not in box.store()["records"][0]
    box("--session", "s", "set", a, "--doc", "specs/y.md")
    path = os.path.join(box.root, wl.LIST)
    before = open(path, "rb").read()
    for bad in ("/x", "forge/x", "a/../x", "x" * 201, "a" + chr(92) + "b"):
        code, out = box("--session", "s", "set", a, "--doc", bad)
        assert (code, out.startswith("refused: doc "), open(path, "rb").read() == before) == (2, True, True), (bad, out)
    code, out = box("--session", "s", "add", "--kind", "task", "--topic", "gates", "--text", "t", "--source", "session:s1", "--new", "--doc", "/x")
    assert (code, open(path, "rb").read() == before) == (2, True), out


def test_carried_after_import_board(box):  # expected from: I11 (a carried value is judged by shape), F11 (the command is gone)
    with pytest.raises(SystemExit) as e:
        wl.main(["--root", box.root, "import-board"])
    assert e.value.code == 2
    box.add("one")
    edit(box, lambda d: d["records"][0].update(state="done", carried="forge/board/plan.json@abc1234"))
    code, out = box("check")
    assert code == 0 and "carried" not in out, out


@pytest.mark.parametrize("val,code,said,want", [  # L-219HOU edges: W-/D- live ids, `none` drops, repeats collapse in order; expected from the dispatch edges
    ("W-1", 0, "L-", ["W-1"]), ("D-1,W-1", 0, "L-", ["D-1", "W-1"]), ("W-1,D-1,W-1", 0, "L-", ["W-1", "D-1"]), ("none", 0, "L-", None),
    ("W-9", 2, "cannot link W-9: not in", None), ("W-2", 2, "cannot link W-2: superseded by W-3", None),
    ("W-1,", 2, "an item is empty", None), ("   ", 2, "an item is empty", None), (",", 2, "an item is empty", None),
    (",".join("W-1%d" % i for i in range(31)), 2, "at most 30", None),
])
@pytest.mark.parametrize("cmd", ["add", "set"])
def test_owner_ids_flag(box, cmd, val, code, said, want):
    box.add("t", "--owner-ids", "W-3")  # L-1 holds a link already: set none must drop it
    before = box.store()["records"]
    got, out = box(*(A if cmd == "add" else ("--session", "s", "set", "L-1" + TAG)), "--owner-ids", val)
    assert (got, said in out) == (code, True), out
    recs = box.store()["records"]
    if code:
        assert recs == before  # store unchanged
    else:
        assert recs[-1 if cmd == "add" else 0].get("owner_ids") == want


ORDER = ["p1", "p2", "p3", "p4", "p5"]


@pytest.mark.parametrize("keys, target, want", [  # expected from: draft s7 read by hand (earliest and earlier-than-target go, target comes, non-live stay)
    (["p3"], "p1", ["p1"]), (["p1"], "p3", ["p3"]), (["p3"], "p3", ["p3"]), (["p1", "p3"], "p5", ["p5"]),
    (["p3", "p5"], "p1", ["p1", "p5"]), (["p2", "p4"], "p3", ["p3", "p4"]), (["p1", "p3"], "p3", ["p3"]),
    (["p1", "p2"], None, []), (["p1", "done0"], None, ["done0"]), (["p1", "done0"], "p2", ["p2", "done0"])])
def test_moved_keys_s7(keys, target, want):
    assert wl.moved_keys(keys, target, ORDER) == want


def test_moved_keys_refuses_a_target_outside_order():  # a done key is no group
    with pytest.raises(ValueError):
        wl.moved_keys(["p1"], "done0", ORDER)


def test_rows_of_bytes_is_load_rows_on_the_same_bytes(box):  # expected from: review t-10014JGZ B(i): one parser, load_rows reads then calls it
    raw = open(os.path.join(box.root, wl.ROWS), "rb").read()
    assert wl.rows_of_bytes(raw) == wl.load_rows(box.root)
    with pytest.raises(wl.Refuse, match="rows file"):
        wl.rows_of_bytes(b"{")


def refused(box, *args):
    """(code, lines) of a call; the store bytes must equal before and after (I1)."""
    path = os.path.join(box.root, wl.LIST)
    before = open(path, "rb").read() if os.path.exists(path) else None
    code, out = box(*args)
    assert (open(path, "rb").read() if os.path.exists(path) else None) == before, out
    return code, out.splitlines()


def test_add_names_every_form_problem(box):  # expected from: L-458WAS draft B2 T1 (five problems, one counted refusal)
    box.notitle = True
    rows = wl.load_rows(box.root)

    def live(key):
        return ", ".join(r["id"] for r in rows[key] if not r.get("retired"))
    code, lines = refused(box, "add", "--kind", "bug", "--topic", "nope", "--text", "x" * 501, "--source", "retro:logs/retro/absent.md")
    assert code == 2 and lines == [
        "refused: 5 problems in one call, each named below:", "  - unknown kind 'bug'; known: " + live("kinds"),
        "  - unknown topic 'nope'; known: " + live("topics") + "; add a row to forge/worklist-rows.yaml in the same commit",
        "  - text is 501 characters, over 500: write the detail in the source and cite it, it is never cut",
        "  - title_ru is required: the plain title the board shows, in the project's chat language", "  - source path logs/retro/absent.md does not exist"]
    assert box.store() is None


def test_set_names_every_form_problem(box):  # expected from: draft B3 T2, T11
    a = box.add()
    code, lines = refused(box, "--session", "s", "set", a, "--state", "done", "--note", "a\nb", "--for", "nobody", "--stage", "done", "--priority", "P9")
    assert code == 2 and lines == [
        "refused: 5 problems in one call, each named below:", "  - --stage takes idea|specified|in_work", "  - " + wl.DONE_DOOR,
        "  - text holds a newline or a control character (3 characters)", "  - --for takes lead|architect|owner", "  - --priority takes P1|P2|P3|none"]
    code, lines = refused(box, "--session", "s", "set", a, "--before", "L-99", "--stage", "x")
    assert code == 2 and lines[1:] == ["  - --stage takes idea|specified|in_work", "  - no such record L-99"]
    assert refused(box, "--session", "s", "set", a, "--take-over") == (2, ["refused: --take-over is for a record another session holds in_work"])  # expected from: draft R2


def test_owner_set_names_every_form_problem(box):  # expected from: draft B3 T3, finding 2 of the re-review
    a = box.add()
    code, lines = refused(box, "owner-set", a, "--priority", "P9", "--release", "maybe", "--by", "robot")
    assert code == 2 and lines[1:] == ["  - --by takes `pane` only", "  - --priority takes P1|P2|P3|none", "  - --release takes yes|no"]
    assert refused(box, "owner-set", a, "--priority", "", "--by", "pane") == (2, ["refused: --priority takes P1|P2|P3|none"])


@pytest.mark.parametrize("extra, frag", [((), "title_ru is required: the plain title the board shows, in the project's chat language"), (("--state", "done"), wl.DONE_DOOR),
                                          (("--state", "done", "--commit", "HEAD"), wl.DONE_DOOR)])
def test_one_problem_text_unchanged(box, extra, frag):  # expected from: draft I5, B4 T4: one problem prints as before
    a = box.add()
    box.notitle = not extra
    assert box(*(("set", a) + extra if extra else A)) == (2, "refused: " + frag + "\n")


def test_form_before_candidates(box):  # expected from: draft B2 T5, T8 (F3: the gate stays after a clean form)
    box.add("one")
    args = ("add", "--kind", "task", "--topic", "gates", "--text", "two", "--source", "session:s1")
    code, out = box(*args, "--stage", "x")
    assert code == 2 and "--stage takes" in out and "candidates shown" not in out
    assert box(*args)[0] == 4
    code, out = box(*A, "--question", "-")
    assert code == 2 and "--question is for --kind question" in out
    box.nosess = True
    code, out = box(*args)
    assert code == 2 and out.startswith("refused: no session id")


def test_bare_add_refuses_never_crashes(box):  # expected from: draft B2 T6 (direction b)
    box.notitle = True
    code, out = box("add")
    # the 6th and 7th: the priority rule and the epic rule judge the unknown kind too
    assert code == 2 and out.startswith("refused: 7 problems in one call") and "source kind 'None' unknown" in out


def test_a_card_names_its_epic(box):  # expected from: a new card of a queue kind names its epic
    box.nofeature = True
    args = ("add", "--kind", "task", "--topic", "gates", "--text", "t", "--source", "session:s1", "--new")
    code, out = box(*args)
    assert code == 2 and "--feature is required" in out and "planning: queue" in out and box.store() is None
    code, out = box(*args, "--feature", "nope")
    assert code == 2 and "is not in the epics" in out and "is required" not in out
    assert box(*args, "--feature", "queue")[0] == 0
    code, out = box("add", "--kind", "milestone", "--topic", "gates", "--text", "m", "--source", "session:s1", "--new", "--key", "phase-90")
    assert code == 0, out  # a milestone is no card of an epic


def test_text_problems_together():  # expected from: draft B2 T7
    assert wl.text_problems("y" * 501 + "\n") == ["text is 502 characters, over 500: write the detail in the source and cite it, it is never cut",
                                                   "text holds a newline or a control character (502 characters)"]
    assert (wl.text_problems(""), wl.text_problems("\ud800"), wl.text_problems("y" * 500)) == (["text is empty"], ["text is not UTF-8"], [])


@pytest.mark.parametrize("flag", ["--priority", "--release", "--milestones"])
def test_add_empty_owner_flag_refused(box, flag):  # expected from: draft R1: an empty owner flag is refused as set refuses it
    code, lines = refused(box, *A, flag, "")
    assert code == 2 and flag + " takes" in lines[0]


def test_attempt_and_refuse_all():  # expected from: draft B2 T9
    bad = []
    assert wl.attempt(bad, wl.text_check, "") is None and bad == ["text is empty"]
    with pytest.raises(wl.Refuse):
        wl.attempt(bad, lambda: (_ for _ in ()).throw(wl.Refuse("c", 4)))
    assert bad == ["text is empty"] and wl.refuse_all([]) is None
    with pytest.raises(wl.Refuse) as e:
        wl.refuse_all(["a", "a"])
    assert str(e.value) == "a" and e.value.problems == ["a"]


def test_owner_ids_names_every_bad_id(box):  # expected from: draft B2 T10
    code, lines = refused(box, *A, "--owner-ids", "W-9,W-2")
    assert code == 2 and lines[1:] == ["  - cannot link W-9: not in forge/owner-words.yaml",
                                       "  - cannot link W-2: superseded by W-3"]


FLAG = wl.PRIORITY_FLAG
ADD = "add --kind task --topic gates --text x --source session:s1 --new"


def rule(door):
    return wl.PRIORITY_RULE % ("task", door)


@pytest.mark.parametrize("setup,args,code,said,stored", [  # expected from: spec section 2 (E1-E10), a live queue card needs a priority; rows T1, T2, T4, T5, T7, T9 of its B2 table
    ("none", ADD, 2, rule(FLAG), "-"),  # T1
    ("bare", "check", 1, "red: {id}: " + rule("worklist.py set {id} " + FLAG), None),  # T2
    ("done+ms", "check", 0, "", None),  # T3: a closed card and a milestone, neither in the rule (I6)
    ("live", "set {id} --priority none", 2, rule(FLAG), "P1"),  # T4
    ("live", "owner-set {id} --priority none --by pane", 2, rule(FLAG), "P1"),  # T5
    ("done", "set {id} --state open", 2, rule(FLAG), None),  # T7
    ("done", "repeat {id} --source session:s2", 2, rule("worklist.py set {id} " + FLAG + ", then the repeat"), None),  # T9
    ("held", "check", 1, "red: {id}: " + rule("worklist.py set {id} " + FLAG), None),  # T10b: a live state beyond `open` (F3)
    ("none", ADD + " --priority none", 2, rule(FLAG), "-"),  # T11 (E2)
    ("bare", "set {id} --note x", 0, "set {id}", None),  # T17: no creation, no refusal (I4)
])
def test_priority_required(box, setup, args, code, said, stored):
    box.noprio = True
    i = box.add("x", "--priority", "P1") if setup != "none" else "-"
    if setup == "done+ms":
        box.add("m", "--key", "m1", kind="milestone", topic="milestones")
    if setup in ("bare", "done", "done+ms", "held"):  # a hand edit: the priority and its source gone; `done` also closed, `held` held by a dead session
        shut = {"commit": "abc1234", "state": "done"} if setup.startswith("done") else {"state": "in_work", "by": "dead-1", "since": "2026-11-26T00:00:00Z"} if setup == "held" else {}
        edit(box, lambda d: (d["records"][0].pop("priority"), d["records"][0]["agent_source"].pop("priority"), d["records"][0].update(shut)))
    before = open(os.path.join(box.root, wl.LIST), "rb").read() if setup != "none" else b""
    got, out = box(*(["--session", "s"] if setup != "none" else []), *args.format(id=i).split())
    assert (got, said.format(id=i) in out, out.count("red:")) == (code, True, int(code == 1)), out
    asked = "an idea the owner asked to look for is rated by what she asked it for, not by its size"  # expected from: spec 20261230 F15
    assert out.count(asked) == int("needs a priority" in said), out
    assert setup == "none" or box.store()["records"][0].get("priority") == stored  # a refused add leaves no record to read
    assert code != 2 or setup == "none" or open(os.path.join(box.root, wl.LIST), "rb").read() == before  # I2


@pytest.mark.parametrize("flag,given,read", [  # expected from: statement 20261224 Node B item 2 (L-625EVD); None: refused as before, "": taken as given
    ("--source", "W-1", "owner:W-1"), ("--source", "D-1", None), ("--doc", "forge/f.md", "f.md"), ("--doc", "forge/no.md", None),
    ("--goal", "f.md", "forge/f.md"), ("--goal", "no.md", None), ("--goal", "both.md", "")])
def test_read_forms(box, flag, given, read):
    for p in ("forge/f.md", "forge/both.md", "both.md"):
        open(os.path.join(box.root, p), "w").close()
    code, out = box("add", "--kind", "idea", "--topic", "gates", "--text", "t", "--source", "session:s1", "--new", flag, given)
    assert (code == 0, "read as: %s\n" % read in out) == (read is not None, bool(read)), out
    assert code or box.store()["records"][0][flag[2:]] == (read or given)


def test_done_refusal_names_the_commit(box):  # expected from: statement item 3: the newest commit naming the id as a whole word
    a = box.add()
    assert "newest commit" not in box("set", a, "--state", "done")[1]  # no repository: git failing, the old text alone
    repo(box)
    g = ["git", "-c", "user.name=t", "-c", "user.email=t@t", "-C", box.root]
    for m in ("L-62: old", "L-625EVD: other", a + ": work", a + "X: longer"):
        subprocess.run(g + ["commit", "-q", "--allow-empty", "-m", m], check=True)
    assert " L-62: old; if it holds" in wl.newest_naming(box.root, "L-62") and wl.newest_naming(box.root, "L-6") == ""
    code, out = box("set", a, "--state", "done")
    sha = subprocess.run(g + ["log", "-1", "--format=%h", "--abbrev=7", "HEAD~1"], capture_output=True, text=True).stdout.strip()
    assert code == 2 and wl.DONE_DOOR in out and "%s: work; if it holds the work: worklist.py set %s --state done --commit %s" % (a, a, sha) in out


def test_help_names_each_limit_from_its_constant(monkeypatch):  # expected from: dispatch t-11041BVV item B, L-651BVV
    monkeypatch.setattr(wl, "TEXT_MAX", 4111)
    monkeypatch.setattr(wl, "NOTE_MAX", 9222)
    told = {(c, o): a.help or "" for g in wl.build_parser()._actions if isinstance(g.choices, dict) for c, s in g.choices.items() for a in s._actions for o in a.option_strings}
    assert all("4111 characters, refused over it, never cut" in told[k] for k in [("add", "--text"), ("add", "--title-ru"), ("set", "--probe-action"), ("set", "--reason"), ("set", "--note"), ("set", "--resolve"), ("reseal", "--reason")])
    assert "at most 9222" in told["add", "--note-ru"] and "context at most 9222" in told["set", "--question"] and told["add", "--title-ru"].startswith("required;") and told["add", "--feature"] == told["add", "--priority"] == "required for a queue kind: every kind whose row in forge/worklist-rows.yaml lacks queue: false (a question too)" and told["add", "--new"] == "write the record although records of the topic were shown (without it: exit 4, nothing written)" and told["add", "--kind"] == told["add", "--topic"] == "required" and "sources: below" in told["add", "--source"] and told["add", "--text"].startswith("required;") and not told["add", "--goal"]
    assert all(s in told[c, "--state"] for c in ("set", "list") for s in wl.STATES)


def test_show_one_record(box, capsys):  # expected from: dispatch t-11081RIL edges W1, W2, W3
    box.add("закрытая вещь")
    rid = box.store()["records"][0]["id"]
    assert box("--session", "box-session", "set", rid, "--state", "dropped", "--reason", "r")[0] == 0
    path = os.path.join(box.root, wl.LIST)
    before = open(path, "rb").read()
    code, out = box("show", rid)
    assert code == 0 and json.loads(out) == box.store()["records"][0] and "закрытая вещь" in out and open(path, "rb").read() == before
    assert all(box("show", bad)[0] == 2 and bad in box("show", bad)[1] for bad in ("L-99", "nonsense"))
    for args in (["view", rid], ["list", rid], ["--help"]):
        with pytest.raises(SystemExit):
            box(*args)
        got = capsys.readouterr()
        assert ("show L-n" if args == ["--help"] else "worklist.py show " + rid) in got.out + got.err


def C(i, text="x", state="open", **kw):
    return dict(id=i, state=state, text=text, **kw)


NAMED = "L-1: named by W-9 of this change"
ONE, SEEN = [C("L-1")], [C("L-1", history=[{"note": "seen"}])]


@pytest.mark.parametrize("base,head,word,computed,red,info", [  # expected from: the word gate (G2) alone stays, judged on the computed state
    (ONE, ONE, "a\nL-1", None, [NAMED], []),  # an id opening a line
    (ONE, ONE, "L-10 t-L-1 a/L-1/b", None, [], []),
    (ONE, SEEN, "L-1", None, [], []),
    (ONE, [C("L-1", priority="P1", history=[{"note": "n", "field": "priority"}])], "L-1", None, [NAMED], []),
    (ONE, ONE, "L-1", "in_work", [], [NAMED + ", held by sb"]),  # in work by a live launch: never a red nobody may lift
    (ONE, ONE, "L-1", "done", [], []),
    ([], ONE, "L-1", None, [], []),  # a card new in this change
])
def test_named_and_left(base, head, word, computed, red, info):
    now = {"L-1": C("L-1", state=computed, by="sb")} if computed else None
    assert wl.named_and_left(head, base, [{"id": "W-9", "words": word}], now) == (red, info)


def test_named_and_left_in_a_repo(box):  # expected from: the base_check rows of the word gate
    ids = ["L-%d%s" % (n, TAG) for n in (1, 2, 3)]
    for text in ("target", "after " + ids[0], "other"):
        box.add(text)
    repo(box)
    g = ["git", "-c", "user.name=t", "-c", "user.email=t@t", "-C", box.root]

    def words_file(*recs):
        with open(os.path.join(box.root, "forge", "owner-words.yaml"), "w") as fh:
            json.dump(dict(WORDS, records=list(recs)), fh)

    edited = [dict(WORDS["records"][0], words=ids[2])] + WORDS["records"][1:]
    words_file(*edited)  # a record of the base, edited to name a card: only an added one counts
    g2 = "red: %s: named by W-9 of this change" % ids[2]
    assert box("check", "--base", "HEAD")[0] == 0
    words_file(*edited, {"id": "W-9", "kind": "word", "words": ids[2]})  # uncommitted, as the untouched card is
    code, out = box("check", "--base", "HEAD")
    assert (code, g2 in out, out.count(wl.LEFT_DOOR)) == (1, True, 1), out
    assert "the tag that ends the W- id is its writer's session: not yours" in out  # expected from: spec 30.12.2026 F2
    subprocess.run(g + ["rm", "-q", "--cached", "forge/owner-words.yaml"], check=True)
    subprocess.run(g + ["commit", "-q", "-m", "no words"], check=True)
    code, out = box("check", "--base", "HEAD")
    assert (code, "named by" in out, "no owner-words at the base, G2 not judged" in out) == (0, False, True), out
    with open(os.path.join(box.root, "forge", "owner-words.yaml"), "w") as fh:
        fh.write("{")
    code, out = box("check", "--base", "HEAD")
    assert (code, out.startswith("cannot judge: ")) == (2, True), out
    subprocess.run(g + ["add", "forge/owner-words.yaml"], check=True)
    subprocess.run(g + ["commit", "-q", "-m", "broken words"], check=True)
    words_file(*edited)  # the base is the broken side now
    code, out = box("check", "--base", "HEAD")
    assert (code, out.startswith("cannot judge: ")) == (2, True), out


def test_unclosed_prints_a_closed_milestone(tmp_path, capsys):  # expected from: spec 3.3 H3
    rec = lambda i, kind, state="open", **kw: dict(id=i, kind=kind, topic="t", text="x", source="s", created="2026-01-01", state=state, **kw)
    recs = [rec("L-1", "milestone", key="m1"), rec("L-2", "task", "done", milestones=["m1"]), rec("L-3", "task", "dropped", milestones=["m1"]),
            rec("L-4", "milestone", key="m2"), rec("L-5", "task", "done", milestones=["m2"]), rec("L-6", "task", "held", milestones=["m2"]),
            rec("L-7", "milestone", key="m3")]  # m2 has a card not closed, m3 has no card
    (tmp_path / "forge").mkdir()
    (tmp_path / "forge" / "worklist.yaml").write_text(json.dumps({"schema": "worklist/1", "records": recs}))
    assert wl.main(["--root", str(tmp_path), "unclosed"]) == 0
    assert capsys.readouterr().out == "L-1 (all 2 cards closed)\n"


def test_facts_in_one_repository(box):  # expected from: the node's one real repository: a rebuilt branch, two writers, the word gate
    live, idle = box.add("live"), box.add("idle", "--new")
    repo(box)
    g = lambda *a, at=5: subprocess.run(["git", "-C", box.root, "-c", "user.name=t", "-c", "user.email=t@t"] + list(a), capture_output=True, check=True,
                                        text=True, env=dict(os.environ, GIT_COMMITTER_DATE="2030-01-01T0%d:00:00Z" % at)).stdout.strip()
    trunk = g("branch", "--show-current")
    g("branch", "-m", trunk, "main")

    def commit(name):
        open(os.path.join(box.root, name), "w").write(name)
        g("add", name)
        g("commit", "-q", "-m", name + " (t-1)")
        return g("rev-parse", "HEAD")

    def log(*rows):
        os.makedirs(os.path.join(box.root, "logs", "journal"), exist_ok=True)
        with open(os.path.join(box.root, "logs", "journal", "s1.jsonl"), "a") as fh:
            fh.writelines(json.dumps(dict(o, ts="2030-01-01T0%d:00:00Z" % n)) + "\n" for n, o in rows)

    def prepare(task, card):
        return (1, {"task": task, "event": "prepare", "role": "builder", "work": card, "owns": ["w.py"]})

    def launch(task):
        return (2, {"task": task, "event": "dispatch", "note": "role:builder handle:x"})

    log(prepare("t-2", idle), launch("t-2"), (3, {"task": "t-2", "event": "reject"}), prepare("t-3", live), launch("t-3"))
    assert box("--session", "other", "set", live, "--note", "x")[0] == 2
    assert box("--session", "other", "set", idle, "--note", "x")[0] == 0
    # a write that says nothing of the state takes no card, so two clones' notes merge; a typed --state does
    base = wl.read_store(box.root)[0]
    sides = []
    for who in ("s4", "s5"):
        assert box("--session", who, "set", idle, "--note", who)[0] == 0
        sides.append(wl.read_store(box.root)[0])
        wl.save(box.root, base)
    assert wl.merge3(base, *sides)[1] == []
    assert box("--session", "s4", "owner-set", idle, "--priority", "P1", "--by", "pane")[0] == 0
    assert box("--session", "s4", "repeat", idle, "--source", "owner:W-1")[0] == 0
    assert box("--session", "s5", "set", idle, "--state", "in_work")[0] == 0
    assert box("--session", "s4", "set", idle, "--note", "x")[0] == 2
    waits = box.add("waits", "--new")
    assert box("set", waits, "--probe-action", "после " + live, "--probe-who", "lead")[0] == 0
    words = WORDS["records"] + [{"id": "W-9", "kind": "word", "words": live}]
    json.dump(dict(WORDS, records=words), open(os.path.join(box.root, "forge", "owner-words.yaml"), "w"))
    code, out = box("check", "--base", "HEAD")
    assert code == 0 and "%s: named by W-9 of this change, held by s1" % live in out, out
    card = box.add("the card", "--new")
    g("checkout", "-q", "-b", "w/t-1")
    head = commit("w.py")
    log(prepare("t-1", card), launch("t-1"), (3, {"task": "t-1", "event": "accept", "done": [card], "head": head}))
    g("commit", "-q", "--amend", "-m", "rebuilt (t-1)\n\ndone: %s\n\x1e" % live)
    log((4, {"task": "t-3", "event": "reject"}))
    g("checkout", "-q", "main")
    g("merge", "-q", "--no-ff", "-m", "m", "w/t-1", at=6)
    g("branch", "-q", "-D", "w/t-1")
    assert "%s done" % card in box("list", "--all")[1]
    assert wl.read_now(box.root)[1][waits] == [{"key": "waits_closed", "id": live}]  # the store does not say that it is done
    assert "met already: " + live in box("set", waits, "--probe-action", "после " + live, "--probe-who", "lead")[1]  # nor to a write
    with open(os.path.join(box.root, ".git", "shallow"), "w") as fh:
        fh.write(g("rev-parse", "HEAD") + "\n")
    assert {"key": "main_unread"} in wl.read_now(box.root)[1][waits]


# N6: a record moved between the two registries; expected from: forge/specs/20261227-forge-standalone-n6-two-registries-spec.md
W1, W3 = "W-1" + journal.tag_of("sa"), "W-3" + journal.tag_of("sc")


def move_w(root, rid=W1):  # both files by hand: a record leaves the project's file for the forge's
    own, forge = words.read_halves(str(root))[0]
    by_hand(root, [r for r in own if r["id"] != rid], forge + [r for r in own if r["id"] == rid])


def add_w(root):
    assert word_add(root, 2, "sb") == 0


def seeded(root):
    """main and theirs both hold one word record of the project."""
    on(root, "main", lambda r: word_add(r, 1))
    sh(root, "branch", "-f", "theirs")


def ids_of_both(root):
    return [[i.rstrip(string.ascii_uppercase) for i in ids_at(root, rel)] for rel in words.REGS]


MOVED = [["W-2"], ["W-1"]]  # the project's file, the forge's: the moved record stands once


@pytest.mark.parametrize("mine, other", [(move_w, add_w), (add_w, move_w)])
def test_merge_of_a_move_with_an_add(clone, capsys, mine, other):  # row G1
    seeded(clone)
    (clone / words.PRINCIPLES).write_text("")
    on(clone, "theirs", other)
    on(clone, "main", mine)
    got = sh(clone, "merge", "-q", "theirs", ok=False)
    assert got.returncode == 0 and ids_of_both(clone) == MOVED, got.stdout + got.stderr
    assert words.check(str(clone)) == 0, capsys.readouterr().out
    for parent in ("HEAD^1", "HEAD^2"):
        assert put(clone, "check", "--base", parent) == 0, parent


@pytest.mark.parametrize("how", ["rebase", "cherry-pick"])
def test_replaying_an_add_onto_a_move(clone, how):  # row G2
    seeded(clone)
    on(clone, "theirs", add_w)
    on(clone, "main", move_w)
    if how == "rebase":
        sh(clone, "checkout", "-q", "theirs")
    got = sh(clone, how, "main" if how == "rebase" else "theirs", ok=False)
    assert got.returncode == 0 and ids_of_both(clone) == MOVED, got.stdout + got.stderr


@pytest.mark.parametrize("how, ends", [("rebase", 0), ("cherry-pick", 1)])
def test_replaying_a_move_stops_with_the_door(clone, how, ends):  # row G2: the other side's commit is unknown
    seeded(clone)
    on(clone, "theirs", move_w)
    on(clone, "main", add_w)
    pick = ("rebase", "main", "theirs") if how == "rebase" else ("cherry-pick", "theirs")
    got = sh(clone, *pick, ok=False)
    assert got.returncode != 0 and W1 + ": present at the base" in got.stdout and "use git merge in place of a rebase" in got.stdout, got.stdout
    sh(clone, how, "--abort")
    sh(clone, "checkout", "-q", "main")
    move_w(clone)
    sh(clone, "commit", "-qam", "move here")
    # the same records on both sides now: a rebase drops the commit, a cherry-pick stops as empty
    assert (sh(clone, *pick, ok=False).returncode != 0) == bool(ends)


def test_reverting_a_move_after_both_files_changed(clone):  # row G2
    seeded(clone)
    on(clone, "main", move_w)
    moved = sh(clone, "rev-parse", "HEAD").stdout.strip()
    on(clone, "main", lambda r: word_add(r, 2, "sb"), lambda r: word_add(r, 3, "sc"),
       lambda r: move_w(r, W3))
    got = sh(clone, "revert", "--no-edit", moved, ok=False)
    assert got.returncode != 0 and "(door: a revert of a move" in got.stdout, got.stdout


def by_hand(root, own, forge):
    for rel, records in zip(words.REGS, (own, forge)):
        with open(os.path.join(root, rel), "wb") as fh:
            fh.write(records if isinstance(records, bytes) else words.render(records).encode())


REC = {"id": "W-1", "kind": "word", "words": "w"}


@pytest.mark.parametrize("own, forge, code, said", [  # row G3: a merge commit concluded by hand
    ([], [], 1, "W-1 of parent"),
    ([], [dict(REC, words="x")], 1, "W-1 of parent"),
    ([], [REC], 0, ""),
    ([], b"{", 2, "forge/forge-words.yaml@"),
])
def test_check_base_over_a_merge_that_lost_a_record(clone, capsys, own, forge, code, said):
    by_hand(clone, [REC], [])
    sh(clone, "commit", "-qam", "seed")
    base = sh(clone, "rev-parse", "HEAD").stdout.strip()
    sh(clone, "checkout", "-qb", "side")
    sh(clone, "commit", "-qm", "s", "--allow-empty")
    sh(clone, "checkout", "-q", "main")
    sh(clone, "merge", "-q", "--no-ff", "--no-commit", "side")
    by_hand(clone, own, forge)
    sh(clone, "add", *words.REGS), sh(clone, "commit", "-qm", "merge")
    capsys.readouterr()
    assert put(clone, "check", "--base", base) == code
    assert said in capsys.readouterr().out


@pytest.mark.parametrize("named", [("theirs~0", "main~1"), ("main",)])
def test_a_wrong_commit_offered_as_theirs_is_unknown(clone, capsys, monkeypatch, named):  # row G4
    seeded(clone)
    on(clone, "theirs", move_w)
    for name, rev in zip(("o", "a", "b"), ("main", "main", "theirs")):
        (clone.parent / name).write_bytes(sh(clone, "show", "%s:%s" % (rev, words.REG)).stdout.encode())
    for rev in named:
        monkeypatch.setenv("GITHEAD_" + sh(clone, "rev-parse", rev).stdout.strip().upper(), rev)
    monkeypatch.chdir(clone)
    was = (clone.parent / "a").read_bytes()
    capsys.readouterr()
    assert wl.main(["merge"] + [str(clone.parent / n) for n in "oab"] + [words.REG]) == 1
    assert "git names no commit of that side here" in capsys.readouterr().out and (clone.parent / "a").read_bytes() == was


def test_a_moved_record_is_no_new_word(box):  # row G5
    t = box.add()
    card = box.store()["records"][0]
    held = [{"id": "W-1", "kind": "word", "words": "about %s" % t}]
    by_hand(box.root, held, [])
    repo(box)
    store = {"records": [card]}
    by_hand(box.root, [], held)
    assert wl.left_behind(box.root, "HEAD", store, store) == ([], [], None)
    by_hand(box.root, held + [{"id": "W-5", "kind": "word", "words": "about %s" % t}], [])
    assert t in wl.left_behind(box.root, "HEAD", store, store)[0][0]


@pytest.mark.parametrize("language, code, said", [  # row G6
    ("en", 0, ""), ("ru", 2, "holds no Russian"), (None, 2, "key chat_language"),
])
def test_chat_language_decides_the_russian_checks(box, monkeypatch, language, code, said):
    t = box.add()
    write_data(box.root, chat_language=language)
    near = box.add("near", "--new")
    got, out = box("set", t, "--probe-action", "wait for " + near, "--probe-who", "lead")
    assert got == code and said in out, out
    monkeypatch.setattr(sys, "stdin", io.TextIOWrapper(io.BytesIO(b'{"text": "why?"}')))
    got, out = box("add", "--kind", "question", "--topic", "gates", "--text", "q", "--source", "session:s1", "--new", "--question", "-")
    assert got == code and said in out, out
    assert box("set", t, "--probe-action", "жду " + near, "--probe-who", "lead")[0] == 0


def test_line_leads_to_board_answers(box):
    """expected from: t-11404ZSB D3: unclosed cards (held too) with a live board answer, the door kept inside 200 characters."""
    repo(box, tags=("v1",))  # a real tag read: the long git error would eat the room of the ids
    ids = [box.add("x" * 150 + str(i), "--for", "lead") for i in range(3)]
    assert box("--session", "s", "set", ids[0], "--state", "held", "--redecide", "2027-01-01")[0] == 0
    assert box("--session", "s", "set", ids[2], "--state", "dropped", "--reason", "r")[0] == 0
    plain, registry = box("line")[1], os.path.join(box.root, "forge", "owner-words.yaml")
    answers = [{"id": "W-%d" % n, "kind": "word", "words": "said %d" % n, "asked": "q", "date": "2026-11-27", "scope": "forge",
                "carrier": wl.board_answers.BOARD_ANSWER + "task=%s&question=k&mode=answer" % i} for n, i in enumerate(ids, 7)]
    with open(registry, "w") as fh:
        json.dump(dict(WORDS, records=WORDS["records"] + answers), fh)
    line = box("line")[1].strip()
    assert line.endswith("; board answers on 2 cards (%s, %s): worklist.py view --for owner" % (ids[0], ids[1])) and len(line) <= 200
    rows, data, _ = wl.store_or_none(box.root)
    view, tails = wl.build_view(box.root, rows, data), wl.answers_tail(box.root, rows, data)
    view.update(release_error=None, newest_tag="v2.0.0", counts=dict(view["counts"], release_passed=12))
    short = wl.line_of(view, tails)  # the owner's release notice stays whole, no id is cut in half
    assert "12 marked not done -- ask the owner; " in short and short.endswith(tails[1]) and len(short) <= 200
    view["top"] = [dict(view["top"][0], text="after L-669CWD " * 9)]
    seen = [wl.line_of(dict(view, release_error="e" * room), t) for room in range(61) for t in (tails, ("",))]
    assert not [x for x in seen if len(x) > 200 or re.search(r"L-\d*[A-Z]*\.\.\.", x)]  # no id is cut: L-6 names another card
    assert any("; top: " in x and x.endswith(tails[1]) for x in seen)  # the answered ids give way before the top card
    shown = box("view", "--for", "owner")[1]
    assert "said 7" in shown and "said 8" in shown and "said 9" not in shown
    with open(registry, "w") as fh:  # her later word replaces the answer: nothing is left to read
        json.dump(dict(WORDS, records=WORDS["records"] + answers + [{"id": "W-1000", "kind": "word", "words": "other", "supersedes": "W-7"}]), fh)
    assert "; board answers on 1 card (%s): " % ids[1] in box("line")[1]
    with open(registry, "w") as fh:
        fh.write("{")
    assert "; board answers unknown: " in box("line")[1]
    os.replace(registry, registry.replace("owner-words", "forge-words"))  # the forge's own half alone: the project has no registry
    assert box("line")[1] == plain


@pytest.mark.parametrize("language,labels", [("ru", ("Архитектору", "Владельцу")), (5, ("Архитектору", "Владельцу")), ("de", ("For the architect", "For the owner"))])
def test_view_labels_and_owner_set_words(box, language, labels):
    """expected from: t-11404ZSB D2 (labels by chat_language) and D4 (first line of the cited words, 120 at most, no controls)."""
    write_data(box.root, chat_language=language)
    a = box.add("a", "--for", "architect")
    box.add("o", "--for", "owner")
    out = box("view")[1]
    assert all("== " + label in out for label in labels)
    with open(os.path.join(box.root, "forge", "owner-words.yaml"), "w") as fh:
        json.dump(dict(WORDS, records=[{"id": "W-1", "kind": "word", "words": "\nLater\x1b" + "y" * 200 + "\nsecond"}]), fh)
    said = box("owner-set", a, "--priority", "P1", "--word", "W-1")[1]
    assert said.splitlines()[1] == "  W-1 says: Later" + "y" * 115


# ---- the take for a cloud session: real git with a bare folder as origin. Expected values come from the take spec: the lines of its
# section 3.3, the table of 3.2 (who is left out), section 1 (the merge back) and its edges, named per test.
@pytest.fixture
def taking(clone, tmp_path, monkeypatch):
    for key, value in (("user.name", "t"), ("user.email", "t@t")):
        sh(clone, "config", key, value)
    sh(tmp_path, "init", "-q", "--bare", "-b", "main", "far")
    sh(clone, "remote", "set-url", "origin", str(tmp_path / "far"))
    sh(clone, "add", "forge/tools", "forge/board")  # the driver of a merge in the temporary tree is the tree's own
    sh(clone, "commit", "-qm", "tools")
    sh(clone, "push", "-q", "origin", "main")
    monkeypatch.delenv("FORGE_SESSION", raising=False)
    return clone


def take(root, capsys, *args, name="night", s="sa"):
    capsys.readouterr()
    code = put(root, "take", *args, "--name", name, s=s)
    out, take.err = capsys.readouterr()
    return code, out.splitlines()


def records_at(root, ref="HEAD"):
    return {r["id"]: r for r in json.loads(sh(root, "show", ref + ":forge/worklist.yaml").stdout)["records"]}


def notes_of(rec):
    return [h["note"] for h in rec["history"] if h["note"].startswith((wl.CLOUD, wl.BACK))]


def local_records(root):
    return {r["id"]: r for r in wl.read_store(str(root))[0]["records"]}


def branch_of(far):
    return sh(far, "for-each-ref", "--format=%(refname)", "refs/heads/cloud-take").stdout.strip()


def land(far):
    sh(far, "update-ref", "refs/heads/main", branch_of(far))


def added(root, text="t", *then):
    before = set(local_records(root))
    assert rec_add(root, text) == 0
    rid = (set(local_records(root)) - before).pop()
    if then:
        assert put(root, "set", rid, *then) == 0
    return rid


def test_take_story(taking, tmp_path, capsys):  # edges 1, 2, 4, 5, 8
    far, both = tmp_path / "far", ids_at(taking)[0]
    (taking / "other.txt").write_text("x")
    sh(taking, "add", "other.txt"), sh(taking, "commit", "-qm", "local only")
    new, neighbour = added(taking, "new here"), added(taking, "a neighbour's")
    head, name = sh(taking, "rev-parse", "HEAD").stdout, 'ночь "два" x'
    code, out = take(taking, capsys, both, new, name=name)
    branch = branch_of(far)
    assert code == 0 and out[:2] == ["name: " + name, "records: %s %s" % (both, new)]
    assert take.err.startswith("hint: ") and len(take.err.splitlines()) == 1  # refs is asked of the taken records; this world has no refs.json
    assert out[-2] == 'open it once: gh pr create --head %s --base main --title "Take records for a cloud session" --body "%s %s"' % (
        branch[len("refs/heads/"):], both, new) and out[-1].startswith("start: not yet -- ")
    assert sh(far, "diff", "--name-only", "main", branch).stdout.split() == ["forge/worklist.yaml"]
    main, there = records_at(far, "main"), records_at(far, branch)
    assert {i for i in there if there[i] != main.get(i)} == {both, new} and neighbour not in there
    assert sh(taking, "rev-parse", "HEAD").stdout == head and len(sh(taking, "worktree", "list").stdout.splitlines()) == 1
    tip = sh(far, "rev-parse", branch).stdout
    assert take(taking, capsys, both, new, name=name)[0] == 0 and sh(far, "rev-parse", branch).stdout == tip
    assert [notes_of(local_records(taking)[i]) for i in (both, new)] == [["cloud: " + name]] * 2
    land(far)
    assert take(taking, capsys, both, new, name=name)[1][-1].startswith("start: ready -- now: commit forge/worklist.yaml here")


def test_take_leaves_out(taking, tmp_path, capsys):  # edge 1 and the table of section 3.2
    far, good = tmp_path / "far", ids_at(taking)[0]
    done = added(taking, "done", "--state", "done", "--commit", "abc1234")
    held = added(taking, "held", "--state", "held", "--probe-action", "ждём " + done, "--probe-who", "ci:tests")
    theirs, cloudy, far_done = added(taking, "theirs"), added(taking, "cloudy", "--state", "in_work", "--note", "cloud: other"), added(taking)
    assert put(taking, "set", theirs, "--state", "in_work", "--note", "cloud: " + "n" * 100, s="sb") == 0  # one name, two sessions
    over = added(taking, "taken over", "--state", "in_work", "--note", "cloud: other")  # a take-over ends the mark: free for another name
    assert [put(taking, "set", over, "--take-over", "--reason", "r", s=s) for s in ("sb", "sa")] == [0, 0]
    sh(taking, "commit", "-qam", "states"), sh(taking, "push", "-q", "origin", "main")
    assert put(taking, "set", far_done, "--state", "done", "--commit", "abc1234") == 0
    sh(taking, "commit", "-qam", "done on origin only"), sh(taking, "push", "-q", "origin", "main"), sh(taking, "reset", "-q", "--hard", "HEAD~1")
    lacked = added(taking, "only here")
    bad = {"L-99": "no such record", done: "state done", held: "state held", theirs: "by sb", cloudy: "'cloud: other'", far_done: "state done"}
    for rid in (added(taking, "see " + lacked), added(taking, "noted", "--note", "after " + lacked)):
        bad[rid] = "names %s, which is not on origin/main" % lacked
    sourced = added(taking, "sourced")
    store = str(taking / "forge" / "worklist.yaml")
    data = wl.read_store(str(taking))[0]
    wl.find(data, sourced)["source"] = "session:" + lacked
    wl.save(str(taking), data)
    bad[sourced] = "names %s, which is not on origin/main" % lacked
    closed = added(taking, "a closing note that reads as the mark", "--state", "dropped", "--reason", "x", "--note", "cloud: " + "n" * 100)
    bad[closed] = "state dropped"
    busy = added(taking, "a neighbour's builder is at it, the store does not say so")
    line = {"ts": "2099-01-01T00:00:00Z", "task": "t-9", "by": "lead"}
    os.makedirs(taking / "logs" / "journal", exist_ok=True)
    (taking / "logs" / "journal" / "sb.jsonl").write_text("".join(json.dumps({**line, **more}) + "\n" for more in (
        {"event": "prepare", "role": "builder", "work": busy, "note": ""}, {"event": "dispatch", "note": "role:builder handle:x"})), encoding="utf-8")
    bad[busy] = "in work, by the facts: t-9 launched by sb"
    before = open(store, "rb").read()
    code, out = take(taking, capsys, *bad, name="n" * 100)
    assert (code, out[-1], open(store, "rb").read(), branch_of(far)) == (2, "nothing taken", before, "")
    assert [(rid, why in line) for (rid, why), line in zip(bad.items(), out)] == [(rid, True) for rid in bad], out
    assert [take(taking, capsys, good, name=name)[0] for name in ("", "n" * 101)] == [2, 2]
    code, out = take(taking, capsys, good, over, *bad, name="n" * 100)
    assert code == 0 and "records: %s %s" % (good, over) in out and sorted(records_at(far, branch_of(far))) == sorted(records_at(far, "main"))


def test_take_merges_back(taking, tmp_path, capsys):  # section 1: landed and merged here first, the cloud's later changes win
    far, x = tmp_path / "far", ids_at(taking)[0]
    assert take(taking, capsys, x)[0] == 0
    land(far)
    sh(taking, "commit", "-qam", "stores"), sh(taking, "fetch", "-q", "origin"), sh(taking, "merge", "-q", "origin/main")
    assert notes_of(local_records(taking)[x]) == ["cloud: night"]
    cloud = tmp_path / "cloud"
    sh(tmp_path, "clone", "-q", str(far), str(cloud))
    assert put(cloud, "set", x, "--take-over", "--reason", "cloud start: night", s="m2") == 0
    assert put(cloud, "set", x, "--state", "done", "--commit", "abc1234", s="m2") == 0
    sh(cloud, "commit", "-qam", "done"), sh(cloud, "push", "-q", "origin", "main")
    sh(taking, "fetch", "-q", "origin"), sh(taking, "merge", "-q", "origin/main")
    assert local_records(taking)[x]["state"] == "done"


def test_take_after_main_moved(taking, tmp_path, capsys, monkeypatch):  # edge 10: merged in, never forced
    far, x = tmp_path / "far", ids_at(taking)[0]
    assert take(taking, capsys, x)[0] == 0
    tip = sh(far, "rev-parse", branch_of(far)).stdout.strip()
    cloud = tmp_path / "cloud"
    sh(tmp_path, "clone", "-q", str(far), str(cloud))
    other = added(cloud, "landed meanwhile")
    sh(cloud, "commit", "-qam", "other"), sh(cloud, "push", "-q", "origin", "main")
    assert take(taking, capsys, x)[0] == 0
    branch = branch_of(far)
    assert other in records_at(far, branch) and notes_of(records_at(far, branch)[x]) == ["cloud: night"]
    assert sh(far, "merge-base", "--is-ancestor", tip, branch, ok=False).returncode == 0
    # the card withdrawn, the name used again: what the waiting branch still holds is named, a deleted branch is not built on
    y = [added(taking), added(taking)][1]  # the first id is the one the other clone gave
    assert put(taking, "set", x, "--state", "open") == 0
    note = take(taking, capsys, y)[1][0]
    assert note.startswith("note: the branch also holds %s," % x) and "git push origin --delete cloud-take/" in note
    sh(taking, *note.split("session, git ")[1].split(" and ")[0].split())  # the road the note prints
    main, store, real = records_at(far, "main"), taking / "forge" / "worklist.yaml", os.replace
    fresh, before = added(taking), store.read_bytes()

    def held(src, dst):
        if str(dst).endswith("worklist.yaml") and os.path.realpath(dst) != os.path.realpath(store):
            raise PermissionError(dst)
        real(src, dst)
    with monkeypatch.context() as m:  # the temporary tree's list is held: nothing is written here, nothing pushed
        m.setattr(os, "replace", held)
        assert take(taking, capsys, fresh)[0] == 2 and store.read_bytes() == before and not branch_of(far)
    assert take(taking, capsys, y)[0] == 0 and [i for i, r in records_at(far, branch).items() if r != main.get(i)] == [y]


def test_take_back(taking, tmp_path, capsys):  # edge 12
    far, x = tmp_path / "far", ids_at(taking)[0]
    assert take(taking, capsys, x)[0] == 0
    land(far)
    for _ in range(2):
        code, out = take(taking, capsys, x, "--back")
        assert code == 0 and out[0].startswith("back: waits in cloud-take/")
    for rec in (local_records(taking)[x], records_at(far, branch_of(far))[x]):
        assert (rec["state"], rec["by"], notes_of(rec)) == ("in_work", "sa", ["cloud: night", "taken back from cloud: night"])
