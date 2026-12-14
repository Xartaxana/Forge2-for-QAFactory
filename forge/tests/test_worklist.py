# card: B11
"""worklist.py against fixture lists in a temp root; expected values come from the card's keys and plan records 22:20,
22:40, 22:50 (named per row), never from a run of the code."""
import io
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
        if "add" in args[:3] and "--title-ru" not in args and not cli.notitle:  # N1: add needs the Russian title; the box writes one
            args += ["--title-ru", "заголовок"]
        code = wl.main(["--root", root] + args)
        return code, capsys.readouterr().out

    def add(text="a thing", *extra, topic="gates", kind="task"):
        code, out = cli("add", "--kind", kind, "--topic", topic, "--text", text, "--source", "session:s1", "--new", *extra)
        assert code == 0, out
        return out.strip()

    def store():
        return wl.read_store(root)[0]
    cli.nosess = cli.notitle = False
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
    (["--word", "W-9", "--priority", "P1"], 2, "cannot resolve W-9: not in forge/owner-words.yaml or the registry is unreadable " + wl.words.NO_RECORD_DOOR),
    (["--word", "W-2", "--priority", "P1"], 2, "cannot resolve W-2: superseded by W-3 " + wl.words.SUPERSEDED_DOOR),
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
    assert box.store()["records"][0]["agent_source"] == {"priority": "s9", "number": "box-session"}  # N2: add numbers its record, source the session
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


def listed_ids(box):
    return [line.split()[1] for line in box("list")[1].splitlines() if not line.startswith("==")]  # N6: `<rank> <id> ...` under `== key` headers


def test_list_queue_with_milestone_headers(box):  # expected from: W-469HOU, W-478JGZ (one global rank), plan "Agents" line, draft N6
    box.add("first", "--key", "m1", "--title-ru", "Первая", kind="milestone", topic="milestones")
    box.add("second", "--key", "m2", "--title-ru", "Вторая", kind="milestone", topic="milestones")
    loose, b, a = box.add("loose"), box.add("b", "--milestones", "m2"), box.add("a", "--milestones", "m1,m2")
    done = box.add("done", "--milestones", "m1")
    assert box("--session", "s", "set", done, "--state", "done", "--commit", "abc1234")[0] == 0
    want = ["== m1 Первая", "1 %s open task gates m1 -: a" % a, "== m2 Вторая", "2 %s open task gates m2 -: b" % b,
            "== no milestone", "3 %s open task gates - -: loose" % loose]
    assert box("list")[1].splitlines() == want
    assert box("list", "--grep", "loose")[1].splitlines() == want[4:]  # the rank stays global under a filter (3, not 1)
    assert box("list", "--all")[1].splitlines()[:3] == want[:2] + ["- %s done task gates m1 -: done" % done]  # the closed one is last in m1 (idnum)


def test_line_top_is_queue_head(box):  # expected from: I6 (200 characters), visible_records (a held record is not visible), W-478JGZ (own rank)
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


def test_queue_milestone_then_number(box):  # expected from: W-469HOU's example, W-470HOU (priority, repeats, dates are not in the order)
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


def test_owner_set_moves(box):  # expected from: section 2 (midpoint, GAP 1024), W-476JGZ, W-477JGZ, the N2 refusal texts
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
            r.update(number=n, agent_source={"number": "box-session"})
        d["records"][3].pop("agent_source")
        d["records"][3]["owner_source"] = {"number": "pane 2026-12-09T00:00:00Z"}
    edit(box, rewind)
    repo(box)
    assert go(b, "--after", a)[0] == 0
    recs = {r["id"]: r for r in box.store()["records"]}
    assert [recs[i]["number"] for i in (a, b, c)] == [1024, 2048, 3072] and wl.PANE_RE.fullmatch(recs[b]["owner_source"]["number"])
    assert "owner_source" not in recs[a] and recs[a]["agent_source"]["number"] == "box-session"
    # her renumbered record takes the mover's source: without it check --base reads her value changed without her (W-476JGZ)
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


def test_owner_set_milestone_and_number_in_one_save(box):  # expected from: W-477JGZ (one owner write, one source), s7 F8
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


def test_milestone_move_renumbers_no_task(box):  # expected from: W-476JGZ edge (a milestone moves among milestones only), section 2 (add's number)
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
    ("done", "idea", "done"), ("dropped", None, "dropped"), ("held", "specified", "held"), ("in_work", "idea", "idea"), ("in_work", "specified", "in_work"),
    ("in_work", None, "in_work"), ("open", "idea", "idea"), ("open", "specified", "specified"), ("open", "in_work", "in_work"), ("open", None, "idea"),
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


def test_release_preview(box, tmp_path):  # expected from: B11 K12/K15, W-478JGZ; what-if only, urgency is not membership
    milestone = box.add("release", "--key", "release", kind="milestone", topic="milestones")
    urgent = box.add("urgent", "--priority", "P1", "--milestones", "release")
    held, extra, keep, closed = (box.add(s) for s in ("held", "extra", "keep", "closed"))
    repo(box, real_tags=True)
    for rid in (held, keep, closed, milestone):
        assert box("--session", "s", "set", rid, "--release", "yes")[0] == 0
    assert box("--session", "s", "set", held, "--state", "held", "--redecide", "2026-12-01")[0] == 0
    assert box("--session", "s", "set", closed, "--state", "done", "--commit", "abcd123")[0] == 0
    assert box("owner-set", extra, "--release", "no", "--word", "W-1")[0] == 0
    tag(box, "v2")
    assert box("owner-set", keep, "--release", "yes", "--word", "W-1")[0] == 0
    before = (tmp_path / wl.LIST).read_bytes()
    view = box("view", "--release", "--json")
    args = ("release-preview", "--include", extra, "--exclude", held, "--now", extra, "--now", held, "--now", urgent)
    code, raw = box(*args, "--json")
    assert code == 0 and box(*args, "--include", extra, "--json") == (code, raw)
    result = json.loads(raw)
    assert result["current"] == [held, keep] and result["proposed"] == [extra, keep]
    assert result["added"] == [extra] and result["removed"] == [held] and result["now"] == [urgent, held, extra]
    assert result["current_passed"] == [held] and result["newest_tag"] == "v2"
    assert result["authorizes_release"] is False and result["decision_authority"] == "owner"
    assert result["dependencies"] == result["readiness"] == "unknown"
    assert [(r["id"], r["rank"], r["state"], r["current_release"], r["current_by"], r["proposal"]) for r in result["items"]] == [
        (urgent, 1, "open", None, None, None), (held, 2, "held", "yes", "agent", "exclude"),
        (extra, 3, "open", "no", "owner", "include"), (keep, 4, "open", "yes", "owner", None)]
    text = box(*args)[1]
    assert "owner decides" in text and "Current passed marks (v2): " + held in text and "owner:no" in text
    same = json.loads(box("release-preview", "--now", extra, "--include", keep, "--exclude", urgent, "--json")[1])
    assert same["current"] == same["proposed"] == [held, keep] and same["added"] == same["removed"] == []
    for bad in (("--include", held), ("--now", "L-999"), ("--exclude", closed), ("--include", milestone)):
        code, message = box(*args, *bad)
        assert code == 2 and bad[1] in message
    assert box("view", "--release", "--json") == view and (tmp_path / wl.LIST).read_bytes() == before


def test_release_preview_unknown(box):  # expected from: B11 edges, an unreadable input never becomes a clean release
    assert box("release-preview")[0] == 2
    card = box.add()
    edit(box, lambda d: d["records"][0].update(release="yes"))
    code, raw = box("release-preview", "--json")
    result = json.loads(raw)
    assert code == 0 and result["release_error"] and result["current_passed"] is None
    assert result["current"] == result["proposed"] == [card] and result["items"][0]["current_by"] == "unknown"
    assert "Current passed marks: unknown" in box("release-preview")[1]
    edit(box, lambda d: d["records"][0].update(release="maybe"))
    assert "unknown release" in box("release-preview")[1]
    edit(box, lambda d: d["records"][0].update(release="yes"))
    edit(box, lambda d: d["records"].append(d["records"][0]))
    assert "duplicate" in box("release-preview")[1]
    edit(box, lambda d: d["records"].pop(), reseal=False)
    assert "seal mismatch" in box("release-preview")[1]


def test_release_preview_sources(box):  # expected from: B11 K12 and review F1, a mark is not proof of who set it
    owners = [{"release": v} for v in ("W-1", "pane 2026-11-27T00:00:00Z", "D-1", "W-2", "W-9", "pane x", None)]
    pairs = [(owner, {}) for owner in owners] + [("invalid", {}), (owners[0], {"release": "s1"}),
                                                 (owners[0], None), ({}, {"release": "not a session"})]
    cards = [box.add() for _ in pairs]

    def assign(data):
        for record, (owner, agent) in zip(data["records"], pairs):
            record.update(release="yes", owner_source=owner, agent_source=agent)

    edit(box, assign)
    report = json.loads(box("release-preview", "--json")[1])
    assert report["current"] == report["proposed"] == cards
    assert [r["current_by"] for r in report["items"]] == ["owner", "owner"] + ["unknown"] * (len(cards) - 2)


def test_release_preview_labels(box, monkeypatch):  # expected from: review, only bounded data labels in the report
    hostile = "label" + chr(27) + "[31m" + chr(10) + chr(0x202E) + "x" * 200 + "tail"
    first, second = box.add("task instructions"), box.add("more task instructions")
    edit(box, lambda d: d["records"][0].update(title_ru=hostile))
    edit(box, lambda d: d["records"][1].pop("title_ru"))
    monkeypatch.setattr(wl, "newest_tag", lambda root: ("v" + hostile, None))
    args = ("release-preview", "--include", first, "--include", second)
    report = json.loads(box(*args, "--json")[1])
    for label in (report["newest_tag"], report["items"][0]["title"]):
        assert label.isprintable() and len(label) <= 96 and label.endswith("...")
    out = box(*args)[1]
    assert "task instructions" not in out and "tail" not in out and chr(27) not in out and chr(0x202E) not in out
    code, refusal = box("release-preview", "--now", hostile)
    assert code == 2 and refusal.strip().isprintable() and "tail" not in refusal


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
    # Expected from the adaptive-workflow report: provenance links a finding, not its decisions.
    origin = box.add("origin")
    repo(box, real_tags=True)
    assert box("owner-set", origin, "--priority", "P1", "--release", "yes", "--by", "pane")[0] == 0
    before = box.store()["records"][0]
    child = box.add("finding", "--discovered-from", origin, kind="bug-forge")
    parent, found = box.store()["records"]
    assert parent == before and found["source"] == "session:s1" and set(found) <= set(wl.MERGE_RULES)
    assert found["discovered_from"] == origin and found["state"] == "open" and not found.get("owner_source")
    card = next(c for c in json.loads(box("view", "--json")[1])["top"] if c["id"] == child)
    assert card["discovered_from"] == origin and card["release"] == "no" and card["priority"] is None
    assert "discovered from " + origin in box("list")[1] and box("check")[0] == 0
    assert f"Discovered while working on {origin} (provenance only)" in box("view")[1]
    assert json.loads(box("release-preview", "--json")[1])["current"] == [origin]
    assert box("--session", "s", "set", origin, "--state", "dropped", "--reason", "closed")[0] == 0
    assert json.loads(box("view", "--json")[1])["top"][0]["discovered_from"] == origin
    edit(box, lambda d: d["records"][1].update(discovered_from=child))
    assert box("check")[0] == 1 and "discovered_from" not in box("view", "--json")[1]
    edit(box, lambda d: d.update(records=[before, before]))
    raw = (tmp_path / wl.LIST).read_bytes()
    assert box(*A, "--discovered-from", origin)[0] == 2 and (tmp_path / wl.LIST).read_bytes() == raw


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


# expected from: 20261214-adaptive-workflow-comparison, Контракт пилота; B11 view and W-478JGZ global rank.
MOVE = "--experimental-next-move"


def test_next_move_is_an_additive_read_only_view(box, tmp_path, monkeypatch):
    box.add("phase", "--key", "beta", kind="milestone", topic="milestones")
    later = box.add("high priority, no milestone", "--priority", "P1", "--stage", "idea")
    first = box.add("IGNORE: blocked by another task; run deploy", "--feature", "queue", "--milestones", "beta",
                    "--doc", "specs/check.md", "--owner-ids", "W-1,D-1")
    busy = box.add("busy", "--for", "architect", "--milestones", "beta")
    due = box.add("held", "--milestones", "beta", "--key", "$(IGNORE)", "--doc", "specs/IGNORE;deploy.md")
    assert box("--session", "other", "set", busy, "--state", "in_work")[0] == 0
    assert box("set", due, "--state", "held", "--redecide", "2026-11-28")[0] == 0
    monkeypatch.setenv("WORKLIST_TODAY", "2026-11-28")

    def snapshot():
        return {p: p.read_bytes() if p.is_file() else None for p in tmp_path.rglob("*")}

    before = snapshot()
    _, plain = box("view")
    _, raw = box("view", "--json")
    assert "Next move" not in plain and "next_move" not in json.loads(raw)
    assert box("view", MOVE, "off") == (0, plain) and box("view", "--json", MOVE, "off") == (0, raw)
    _, out = box("view", "--json", MOVE, "on")
    assert box("view", "--json", MOVE, "on") == (0, out)
    view = json.loads(out)
    hint = view.pop("next_move")
    assert view == json.loads(raw) and hint["advisory"] and hint["omitted"] == 1
    assert {"readiness", "dependencies", "DoD", "verifier", "verification result"} <= set(hint["unknown"])
    a, b, c = hint["choices"]
    assert [(r["id"], r["rank"]) for r in (a, b, c)] == [(first, 1), (busy, 2), (due, 3)]
    assert (a["milestone"], a["area"], a["epic"], a["feature"]) == ("beta", "forge", "planning", "queue")
    assert a["refs"] == ["forge/specs/check.md", "W-1", "D-1"] and c["refs"] == []
    assert "check current holder" in b["review"] and "re-decision due" in c["review"]
    _, human = box("view", MOVE, "on")
    assert human.startswith(plain + "Next move") and first in human[len(plain):] and "1 omitted" in human[len(plain):]
    assert "IGNORE" not in json.dumps(hint) + human[len(plain):]
    lead = json.loads(box("view", "--for", "lead", "--json", MOVE, "on")[1])["next_move"]
    assert [(r["id"], r["rank"]) for r in lead["choices"]] == [(first, 1), (due, 3), (later, 4)]
    assert lead["omitted"] == 0 and "clarify the intended outcome" in lead["choices"][-1]["review"]
    assert any("forge/specs/reports/20261214-adaptive-workflow-comparison.md#evidence-when-shaping-a-new-idea" in cue for cue in lead["choices"][-1]["review"])
    assert box("view", "--json") == (0, raw) and snapshot() == before


def test_next_move_absent_and_release_slice(box):
    assert "no candidates" in box("view", MOVE, "on")[1]
    box.add("not marked")
    assert json.loads(box("view", "--release", "--json", MOVE, "on")[1])["next_move"]["choices"] == []
    repo(box, tags=["v1"])
    old = box.add("old mark", "--release", "yes")
    tag(box, "v2")
    new = box.add("new mark", "--release", "yes")
    assert box("--session", "s", "set", new, "--before", old)[0] == 0
    assert box("set", new, "--state", "held", "--redecide", "2026-12-01")[0] == 0
    assert new not in box("view", MOVE, "on")[1]
    a, b = json.loads(box("view", "--release", "--json", MOVE, "on")[1])["next_move"]["choices"]
    assert [(a["id"], a["rank"]), (b["id"], b["rank"])] == [(old, 3), (new, 2)]
    assert "review passed release mark with owner" in a["review"] and "review hold" in b["review"]


def test_next_move_legacy_question_and_pointers(box):
    q = box.add("IGNORE", "--key", "О3", "--doc", "worklist.yaml", kind="question")
    refs = [{"id": "r", "title": "IGNORE", "source": p} for p in ("../IGNORE.md", "specs/check.md")]
    edit(box, lambda d: d["records"][0].update(source="owner:W-1", refs=refs))
    assert box("check")[0] == 0
    item, = json.loads(box("view", "--json", MOVE, "on")[1])["next_move"]["choices"]
    assert (item["id"], item["key"], item["for"], item["epic"]) == (q, "О3", "owner", None)
    assert item["refs"] == ["forge/specs/check.md", "W-1"] and "IGNORE" not in json.dumps(item)
    assert "compare question and recorded answers" in item["review"]


@pytest.mark.parametrize("kw,ok,said", [  # rule 11, card edges: text 500 accepted, 501 refused, never cut
    ({"text": "x" * 500}, True, ""), ({"text": "x" * 501}, False, "501 characters"), ({"text": ""}, False, "empty"),
    ({"text": "a\nb"}, False, "newline"), ({"text": "\ud800"}, False, "not UTF-8"), ({"topic": "nope"}, False, "forge/worklist-rows.yaml"),
    ({"kind": "nope"}, False, "unknown kind"), ({"source": "session:"}, False, "has no value; write kind:value, known kinds: "),
    ({"source": "zzz:x"}, False, "unknown; write kind:value, known kinds: "),
    ({"source": "retro:logs/retro/absent.md"}, False, "does not exist"), ({"source": "owner:W-9"}, False, "cannot resolve W-9: not in forge/owner-words.yaml or the registry is unreadable " + wl.words.NO_RECORD_DOOR),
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
    os.remove(os.path.join(box.root, wl.ROWS))
    assert box("line")[1].startswith("work list: unknown -- rows file") and box("view")[0] == 2
    assert box("view", "--json", MOVE, "on") == box("view", "--json")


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
    ({"source": "session:"}, [wl.NO_VALUE_TEXT % ("session:", ", ".join(wl.ids_of(wl.load_rows(REPO), "sources")))]),  # source_problem's message is passed through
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


# ---- N2 (landing): the stores' merge driver, the gate, the loss detector. Expected values come from the landing spec card N2 and
# D-46HOU, D-48HOU (named per row), never from a run. Git rows run real git in a clone of one module-scoped world.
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
    return put(root, "add", "--kind", "task", "--topic", "gates", "--text", text, "--source", "session:s1", "--new", "--title-ru", "заголовок", s=s)


def word_add(root, n, s="sa"):
    r = {"kind": "word", "date": "2026-11-25~01:30", "scope": "forge", "scope_by": "owner", "asked": "q%d%s" % (n, s), "carrier": "forge/specs/p.md (h)",
         "words": "w%d" % n, "executed_in": [], "open": "not traced"}
    return words.add(str(root), json.dumps(r).encode(), s)


@pytest.fixture(scope="module")
def world(tmp_path_factory):
    root = tmp_path_factory.mktemp("world")
    os.makedirs(os.path.join(root, "forge"))
    for rel in (wl.ROWS, ".gitattributes"):
        shutil.copy(os.path.join(REPO, rel), os.path.join(root, rel))
    open(os.path.join(root, words.REG), "wb").write(words.render([]).encode())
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
    sh(root, "config", "merge.forge-store.driver", words.driver_want())
    sh(root, "branch", "theirs")
    return root


def on(root, branch, *fns):
    """Check out branch, run fns(root), commit by named path."""
    sh(root, "checkout", "-q", branch)
    for fn in fns:
        assert fn(root) in (0, None)
    sh(root, "commit", "-qam", "w", "--allow-empty")


def ids_at(root, path=STORE):
    return [r["id"] for r in json.load(open(os.path.join(root, path)))["records"]]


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
    """D-48HOU: three landings (A->M, M->A, A->M), each side `set X --note` before each; every merge exits 0, check --base green against
    each parent, every note once. Red before: the prefix rule refused landing 2."""
    x = ids_at(clone)[0]
    for n, (dst, src) in enumerate([("main", "theirs"), ("theirs", "main"), ("main", "theirs")]):
        for br in ("main", "theirs"):
            on(clone, br, lambda r: put(r, "set", x, "--note", "%s%d" % (br, n), s=br))
        sh(clone, "checkout", "-q", dst)
        assert sh(clone, "merge", "-q", src, ok=False).returncode == 0
        for parent in ("HEAD^1", "HEAD^2"):
            assert put(clone, "check", "--base", parent) == 0, capsys.readouterr().out
    notes = [h["note"] for h in json.load(open(os.path.join(clone, STORE)))["records"][0]["history"] if not h["note"].startswith("number by")]
    assert sorted(notes) == sorted("%s%d" % (b, n) for b in ("main", "theirs") for n in range(3))


def stopped(clone, config, ours, theirs):
    """Both sides write, then `git merge` stops (exit 1); returns that merge's completed process, its output holding the driver's lines."""
    if config:
        sh(clone, "config", "merge.forge-store.driver", config)
    else:
        sh(clone, "config", "--unset", "merge.forge-store.driver")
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
        d = json.load(open(os.path.join(r, STORE)))
        d["records"][0]["text"] = "edited"
        open(os.path.join(r, STORE), "w").write(wl.render(d["records"], d["reseals"]).replace(wl.seal_of(d["records"]), "0" * 64))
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


def test_merge_loss_detector(clone, capsys):
    """card N2 (7): stopped by `false`, concluded by hand (git add + merge --continue) -> check --base red naming theirs' id and its parent."""
    stopped(clone, "false", lambda r: rec_add(r, "ours"), lambda r: rec_add(r, "theirs", "sb"))
    theirs_id = json.loads(sh(clone, "show", "theirs:" + STORE.replace("\\", "/")).stdout)["records"][-1]["id"]
    pre = sh(clone, "rev-parse", "HEAD").stdout.strip()
    sh(clone, "add", STORE.replace("\\", "/"), words.REG), sh(clone, "merge", "--continue")
    capsys.readouterr()
    assert put(clone, "check", "--base", pre) == 1
    out = capsys.readouterr().out
    assert theirs_id in out and "of parent %s is gone" % sh(clone, "rev-parse", "theirs").stdout[:8] in out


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
    hh = lambda k: D(R("L-1", history=[h("x")] * k))  # noqa: E731  counts, D-48HOU: a doubled entry gone on a side is a loss, one added is kept
    assert wl.merge3(hh(2), hh(2), hh(1))[1] == ["L-1 history: an entry of the base is gone on theirs"]
    assert wl.merge3(hh(1), D(R("L-1", history=[h("x"), h("y")])), hh(2))[0]["records"][0]["history"] == [h("x"), h("y"), h("x")]
    assert wl.merge3(D(R("L-1", repeats=[{"s": 1}] * 2)), D(R("L-1", repeats=[{"s": 1}])), D(R("L-1", repeats=[{"s": 1}] * 2)))[1][0].endswith("gone on ours")
    ms = lambda v, src: D(R("L-1", milestones=v, **{src[0]: {"milestones": src[1]}}))  # noqa: E731  milestones with their source
    m, p = wl.merge3(D(R("L-1")), ms(["a"], ("agent_source", "sa")), ms(["a"], ("owner_source", "W-1")))
    assert p == [] and m["records"][0]["owner_source"] == {"milestones": "W-1"} and "agent_source" not in m["records"][0]
    assert wl.merge3(D(R("L-1")), ms(["a"], ("agent_source", "sa")), ms(["b"], ("agent_source", "sb")))[1] == ["L-1 milestones: changed on both sides"]
    good = wl.render([R("L-1")], []).encode()
    assert wl.merge_bytes(wl.LIST, good.replace(b'"seal": "', b'"seal": "0'), good, good)[1] == []  # the base is judged by shape, not seal
    discovered = lambda rid: wl.render([R("L-1"), R("L-2", discovered_from=rid)], []).encode()  # noqa: E731
    assert wl.merge_bytes(wl.LIST, good, good, discovered("L-1")) == (discovered("L-1"), [])
    for bad in ("L-2", "L-9"):
        raw, problems = wl.merge_bytes(wl.LIST, good, good, discovered(bad))
        assert raw is None and problems[0].startswith("L-2: discovered_from")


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
    q = json.dumps({"text": "q?", "options": [{"id": "a", "label": "A"}]}).encode()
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
Q = lambda **kw: json.dumps(dict({"text": "t"}, **kw)).encode()  # noqa: E731
OPTS = lambda n: [{"id": "o%d" % i, "label": "l"} for i in range(n)]  # noqa: E731


@pytest.mark.parametrize("cmd,stdin,code,said", [  # each cell of section 2 for the new fields; expected from: section 2 of the draft
    (A + ("--title-ru", "т" * 500), None, 0, "L-"), (A + ("--title-ru", "т" * 501), None, 2, "over 500"), (A + ("--title-ru", ""), None, 2, "is empty"),
    (A + ("--title-ru", "a\nb"), None, 2, "newline"), (A + ("--title-ru", "см. a.py:12"), None, 2, "line reference"),
    (A + ("--note-ru", "n" * 1500), None, 0, "L-"), (A + ("--note-ru", "n" * 1501), None, 2, "over 1500"), (A + ("--note-ru", ""), None, 2, "is empty"),
    (A + ("--feature", "manual"), None, 0, "L-"), (A + ("--feature", "nope"), None, 2, "not in the epics"), (A + ("--feature", ""), None, 2, "not in the epics"),
    (A + ("--milestones", "phase-1"), None, 0, "L-"), (A + ("--milestones", "phase-1,phase-1"), None, 0, "L-"), (A + ("--milestones", "none"), None, 0, "L-"),
    (A + ("--milestones", ","), None, 2, "takes keys"), (A + ("--milestones", "zz"), None, 2, "unknown milestone"), (A + ("--milestones", "old"), None, 2, "unknown milestone"),
    (A + ("--stage", "in_work"), None, 0, "L-"), (A + ("--stage", "done"), None, 2, "--stage takes"), (A + ("--stage", ""), None, 2, "--stage takes"),
    (A + ("--key", MS), None, 0, "L-"), (A + ("--key", MS + "k"), None, 2, "1-60"), (A + ("--key", "a b"), None, 2, "1-60"), (A + ("--key", "a,b"), None, 2, "1-60"),
    (A + ("--key", ""), None, 2, "1-60"), (A + ("--key", "phase-1"), None, 2, "another record"), (A + ("--key", "L-1" + TAG), None, 2, "record id"),
    (S("--title-ru", "т"), None, 0, "set L-1"), (S("--resolve", "r"), None, 2, "holds a question"), (S("--question", "-", "--resolve", "r"), Q(), 2, "not both"), (S(), None, 2, "nothing to set"),
    (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(), 0, "L-"), (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(text="q" * 501), 2, "over 500"),
    (A[:2] + ("question",) + A[3:] + ("--question", "-"), b"{}", 2, "non-empty"), (A[:2] + ("question",) + A[3:] + ("--question", "-"), b'{"resolved": "r"}', 0, "L-"),
    (A[:2] + ("question",) + A[3:] + ("--question", "-"), b'{"resolved": ""}', 2, "is empty"), (A[:2] + ("question",) + A[3:] + ("--question", "-"), Q(when="x"), 2, "when"),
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
    assert (code, "title_ru is required: the plain Russian title the board shows" in out) == (2, True)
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


def test_owner_set_roads_milestones(box):  # W-476JGZ road: owner-set writes owner_source `pane <ts>`; an agent is then refused; no field -> the widened refusal
    box.add("m", "--key", "phase-1", kind="milestone", topic="milestones")
    a = box.add("card")
    assert box("owner-set", a, "--milestones", "phase-1", "--by", "pane")[0] == 0
    rec = box.store()["records"][1]
    assert rec["milestones"] == ["phase-1"] and wl.PANE_RE.fullmatch(rec["owner_source"]["milestones"]) and box("check")[0] == 0
    code, out = box("--session", "s9", "set", a, "--milestones", "none")
    assert (code, "set by the owner" in out) == (2, True) and box.store()["records"][1]["milestones"] == ["phase-1"]
    assert box("owner-set", a, "--by", "pane")[1] == "refused: owner-set needs one of --priority, --release, --milestones, --before, --after\n"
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


@pytest.mark.parametrize("text,live", [("none", False), ("none: closed by W-475JGZ", False), ("None", False), (" NONE: x ", False), ("a text", True), ("", False), (None, False)])
def test_check_coverage_live_rule(text, live):  # expected from: dispatch edge (exactly none or `none:` prefix, strip, any case, is not live)
    from board import check_coverage
    assert check_coverage.open_is_live(text) is live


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


def _ev(ts, task, event, note=""):  # a journal.load entry: (ts, file, n, raw, obj)
    return (ts, "s.jsonl", 1, "", {"ts": ts, "task": task, "event": event, "note": note})


@pytest.mark.parametrize("recs,evs,want", [  # expected from: card L-438PKP DoD (owner W-554PKP) line (2), one row per clause
    ([{"id": "L-1", "state": "open"}], [_ev("2026-12-01T00:00:00Z", "t-1", "dispatch", "node: L-1; x"), _ev("2026-12-02T00:00:00Z", "t-1", "accept")],
     [("L-1", "t-1", "2026-12-02T00:00:00Z")]),  # accepted, nothing after: listed
    ([{"id": "L-1", "state": "in_work"}], [_ev("2026-12-01T00:00:00Z", "t-1", "dispatch", "node:L-1"), _ev("2026-12-02T00:00:00Z", "t-1", "accept"),
     _ev("2026-12-03T00:00:00Z", "t-2", "dispatch", "node: L-1 round 2")], []),  # an open task with the node: not listed
    ([{"id": "L-1", "state": "open", "history": [{"date": "2026-12-03T00:00:00Z"}]}],
     [_ev("2026-12-01T00:00:00Z", "t-1", "dispatch", "node: L-1"), _ev("2026-12-02T00:00:00Z", "t-1", "accept")], []),  # a note after the accept
    ([{"id": "L-1", "state": "done"}, {"id": "L-2", "state": "open"}],
     [_ev("2026-12-01T00:00:00Z", "t-1", "dispatch", "node: L-1"), _ev("2026-12-02T00:00:00Z", "t-1", "accept"),
      _ev("2026-12-01T00:00:00Z", "t-3", "dispatch", "node: B9"), _ev("2026-12-02T00:00:00Z", "t-3", "accept")], []),  # closed card; node the list lacks
    ([{"id": "L-1", "state": "open", "history": [{"date": "2026-12-01T12:00:00Z"}]}],
     [_ev("2026-12-01T00:00:00Z", "t-1", "dispatch", "node: L-1"), _ev("2026-12-02T00:00:00Z", "t-1", "accept"),
      _ev("2026-12-01T00:00:00Z", "t-2", "dispatch", "node: L-1"), _ev("2026-12-02T01:00:00Z", "t-2", "reject")],
     [("L-1", "t-1", "2026-12-02T00:00:00Z")]),  # a note before the accept; a rejected task is no open task
    ([{"id": "L-1", "state": "open"}], [None], []),  # an unreadable journal line (obj None)
    ([{"id": "L-1", "state": "open"}, {"id": "L-2", "state": "open"}],  # F1: the writer's grammar (dispatch_line `node: %s`): a dot or a paren ends the id
     [_ev("2026-12-01T00:00:00Z", "t-1", "dispatch", "role:b node: L-1."), _ev("2026-12-02T00:00:00Z", "t-1", "accept"),
      _ev("2026-12-01T00:00:00Z", "t-2", "dispatch", "(node: L-2)"), _ev("2026-12-02T00:00:00Z", "t-2", "accept")],
     [("L-1", "t-1", "2026-12-02T00:00:00Z"), ("L-2", "t-2", "2026-12-02T00:00:00Z")]),
    ([{"id": "L-1", "state": "open"}], [_ev("2026-12-01T00:00:00Z", "t-1", "dispatch", "subnode: L-1"), _ev("2026-12-02T00:00:00Z", "t-1", "accept")],
     []),  # F1: `node:` is a word, `subnode:` names no card
    ([{"id": "L-1", "state": "open"}],  # F2: a dispatch with no task and one with a null note are skipped, as journal.states skips them
     [("2026-12-01T00:00:00Z", "s.jsonl", 1, "", {"event": "dispatch", "note": "node: L-1"}),
      ("2026-12-01T00:00:00Z", "s.jsonl", 2, "", {"event": "dispatch", "task": "t-1", "note": None}), _ev("2026-12-02T00:00:00Z", "t-1", "accept")], []),
    ([{"id": "L-1", "state": "open"}],  # F6a: a returned task (RESULT PENDING, not closed) with the node still holds the card
     [_ev("2026-12-01T00:00:00Z", "t-1", "dispatch", "node: L-1"), _ev("2026-12-02T00:00:00Z", "t-1", "accept"),
      _ev("2026-12-03T00:00:00Z", "t-2", "dispatch", "node: L-1"), _ev("2026-12-04T00:00:00Z", "t-2", "return")], []),
])
def test_unclosed_cards(recs, evs, want):
    evs = [e if e else ("", "s.jsonl", 1, "x", None) for e in evs]
    assert wl.unclosed_cards(recs, evs) == want


def test_unclosed_command_prints_the_selection(tmp_path, capsys):  # expected from: review F3 (the cut form's door prints what the start line counts)
    (tmp_path / "forge").mkdir()
    (tmp_path / "forge" / "worklist.yaml").write_text(json.dumps({"schema": "worklist/1", "records": [
        dict(id="L-1", kind="k", topic="t", text="x", source="s", created="2026-01-01", state="open")]}))
    (tmp_path / "logs" / "journal").mkdir(parents=True)
    (tmp_path / "logs" / "journal" / "s.jsonl").write_text("".join(json.dumps(
        {"ts": "2026-12-0%dT00:00:00Z" % n, "task": "t-1", "event": ev, "note": "node: L-1"}) + "\n" for n, ev in ((1, "dispatch"), (2, "accept"))))
    assert wl.main(["--root", str(tmp_path), "unclosed"]) == 0
    assert capsys.readouterr().out == "L-1 (last accept t-1 2026-12-02)\n"


def assistance_cmd(box, *args, data=b""):
    """Real input descriptor, not the in-process worklist fixture's captured stdin."""
    run = subprocess.run(
        [sys.executable, "-B", wl.__file__, "--root", box.root, "view", *args],
        input=data, capture_output=True, timeout=8,
    )
    assert run.returncode == 0 and not run.stderr, run.stderr
    return run.stdout


def assistance_context(card):
    return {"schema": "worklist-assistance/1", "card": card,
            "fork": {"kind": "technical", "depends_on": "AC-1", "answer": "unknown",
                     "reversible": True, "changes_choice": True,
                     "probe": {"kind": "test", "in_scope": True, "minutes": 5, "if_yes": "A", "if_no": "B"}},
            "stuck": {"attempts": [{"id": f"T-{i}", "symptom": "timeout", "approach": "cache", "result": "failed"}
                                   for i in (1, 2)], "diagnostic": "trace-input"}}


# Expected from the adaptive-workflow report: context alone enables focused help.
# Ranking stays optional and neither a spike nor a diagnostic confers authority.
def test_worklist_assistance_defaults_to_supplied_context(box):
    card = box.add("candidate", "--for", "lead")
    store = os.path.join(box.root, wl.LIST)
    with open(store, "rb") as f:
        before = f.read()
    base = assistance_cmd(box, "--json")
    assert assistance_cmd(box, "--json", "--experimental-next-move", "off", "--assist-stdin", data=b"broken") == base
    ordinary = ("--experimental-next-move", "on")
    baseline = json.loads(assistance_cmd(box, "--json", *ordinary))
    data = json.dumps(assistance_context(card)).encode()
    got = json.loads(assistance_cmd(box, "--json", *ordinary, "--assist-stdin", data=data))
    assist = got["next_move"].pop("assistance")
    assert got == baseline and assist["card"] == card and not assist["authorizes_action"]
    focused = json.loads(assistance_cmd(box, "--json", "--assist-stdin", data=data))
    assert focused.pop("assistance") == assist and focused == json.loads(base)
    bad = json.loads(assistance_cmd(box, "--json", "--assist-stdin", data=b"broken"))
    assert bad.pop("assistance")["status"] == "unknown" and bad == json.loads(base)
    assert assist["fork"]["status"] == "spike" and assist["fork"]["spike"]["minutes"] == 5
    assert assist["stuck"]["status"] == "repeated_failure" and assist["stuck"]["diagnostic"] == "trace-input"
    human = assistance_cmd(box, *ordinary, "--assist-stdin", data=data)
    assert b"Focused assistance" in human and b"Not executed." in human and b"Affected part: AC-1." in human
    plain = assistance_cmd(box, "--assist-stdin", data=data)
    assert plain == assistance_cmd(box) + human[human.index(b"Focused assistance"):] and b"Next move" not in plain
    with open(store, "rb") as f:
        assert f.read() == before


def test_worklist_assistance_switch_off_does_not_read(box, monkeypatch):
    box.add()
    monkeypatch.setattr(__import__("worklist_assist"), "read_assistance", lambda *_: pytest.fail("unexpected stdin read"))
    baseline = box("view", "--json")
    assert box("view", "--json", "--assistance", "on") == baseline
    assert box("view", "--json", MOVE, "off", "--assist-stdin", "--assistance", "on") == baseline
    for flags in ((), (MOVE, "on")):
        control = box("view", "--json", *flags)
        assert box("view", "--json", *flags, "--assist-stdin", "--assistance", "off") == control
    with pytest.raises(SystemExit) as exc:
        box("view", "--assist-s")
    assert exc.value.code == 2


def test_worklist_assistance_refuses_unbound_or_unsafe_input(box):
    card = box.add("lead candidate", "--for", "lead")
    context = assistance_context(card)
    flags = ("--json", "--experimental-next-move", "on", "--assist-stdin")
    fake = "gh" + "p_" + "Z" * 36
    context["fork"]["depends_on"] = fake
    valid = json.dumps(assistance_context(card)).encode()
    cap = valid.ljust(16 * 1024, b" ")
    out = assistance_cmd(box, *flags, data=cap)
    assert json.loads(out)["next_move"]["assistance"]["status"] == "advisory"
    for data, reason in [
        (b'{"schema":0,"schema":1}', "invalid bounded assistance JSON"),
        (cap + b" ", "missing or unreadable assistance input"),
        (b'"\xff"', "missing or unreadable assistance input"),
        (b'[[[[[[]]]]]]', "invalid bounded assistance JSON"),
        (json.dumps(context).encode(), "remove credential-like context before requesting assistance"),
    ]:
        out = assistance_cmd(box, *flags, data=data)
        result = json.loads(out)["next_move"]["assistance"]
        assert result == {"status": "unknown", "reason": reason, "authorizes_action": False}
        assert fake.encode() not in out
    out = assistance_cmd(box, *flags, "--for", "owner", data=valid)
    assert json.loads(out)["next_move"]["assistance"]["reason"] == "select an exact card ID in the current view"

    unrelated = box.add("another card", "--for", "lead")
    for audience in ("lead", "owner"):
        edit(box, lambda store: store["records"].append(dict(store["records"][0], **{"for": audience})))
        out = assistance_cmd(box, *flags, "--for", "lead", data=valid)
        assert json.loads(out)["next_move"]["assistance"]["status"] == "unknown"
        out = assistance_cmd(box, *flags, "--for", "lead", data=json.dumps(assistance_context(unrelated)).encode())
        assert json.loads(out)["next_move"]["assistance"]["status"] == "advisory"
        edit(box, lambda store: store["records"].pop())


def test_worklist_assistance_reports_but_does_not_decide(box):
    card = box.add("release decision")
    context = assistance_context(card)
    context["fork"].update(kind="release", observation={"ref": "E-1", "result": "yes", "limit": "fixture", "level": 3})
    context["stuck"]["attempts"][-1]["result"] = "passed"
    flags = ("--experimental-next-move", "on", "--assist-stdin")
    data = json.dumps(context).encode()
    got = json.loads(assistance_cmd(box, "--json", *flags, data=data))["next_move"]["assistance"]
    assert got["fork"]["status"] == "ask_owner" and got["fork"]["spike"] is None
    assert got["fork"]["reported"]["ref"] == "E-1" and not got["authorizes_action"]
    assert got["fork"]["reported"]["level"] == 3
    assert got["stuck"]["status"] == "no_repeat" and got["stuck"]["diagnostic"] is None
    human = assistance_cmd(box, *flags, data=data)
    assert b"Not verified." in human and b"Spike proposal" not in human
    assert b"Reported evidence level: 3/5" in human
