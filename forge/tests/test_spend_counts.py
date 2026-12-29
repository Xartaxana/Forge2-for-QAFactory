# card: L-739ZSB
"""The token counts per conversation and the sum of several computers, each a home folder of its own in tmp_path.

expected from: forge/specs/20261229-spend-all-devices-draft.md, sections 2 and 3 (items and edges); figures are hand counts."""
import builtins
import collections
import json
import os
import shutil

import pytest

import test_spend
from test_spend import put, repo, reply, run, session, totals, user
import band
import journal
import spend
import spend_counts

DAY = "2026-02-10"
home = test_spend.home  # its autouse fixture: no test sees the real home folder


def computer(tmp_path, monkeypatch, name):
    for key in ("HOME", "USERPROFILE"):
        monkeypatch.setenv(key, str(tmp_path / name / "home"))
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / name / "claude"))
    return tmp_path / name


def store(at):
    return at / "home" / ".forge" / "spend"


def by_model(rows):
    got = collections.Counter()
    for row in rows:
        got[row[0], row[1]] += row[4]
    return dict(got)


def test_two_computers_add_up_with_one_conversation_counted_once(tmp_path, monkeypatch, capsys):
    root = repo(tmp_path)
    b = computer(tmp_path, monkeypatch, "b")
    session(b, "s-both", reply("m1", input_tokens=10), reply("m2", input_tokens=20))
    session(b, "s-b", reply("m3", model="model-b", input_tokens=7))
    spend.count(root)
    a = computer(tmp_path, monkeypatch, "a")
    session(a, "s-both", reply("m1", input_tokens=10))
    session(a, "s-a", reply("m4", input_tokens=5))
    spend.count(root)
    shutil.copytree(store(b) / "own", store(a) / "shared" / "b")
    put(store(a) / "shared" / "b" / "device.json", {"at": "2026-02-11T12:00:00Z"})
    put(store(a) / "shared" / "README", "a plain file")
    put(store(a) / "shared" / ".git" / "objects" / "x.json", "not a device")
    put(os.path.join(root, "logs", "journal", "s-b.jsonl"),
        {"event": "session_end", "task": "", "ts": DAY + "T12:00:00Z", "tokens": {"coordinator/model-b": {"requests": 1, "in": 7}}})
    assert by_model(totals(tmp_path, root)[1][0]) == {(DAY, "model-a"): 15}  # no setting: no shared/ is read
    put(store(a) / "setting.json", {"device": "PC-A"})
    (tmp_path / "private").mkdir()
    capsys.readouterr()
    assert run(root, tmp_path / "private") == 0
    assert capsys.readouterr().out.splitlines()[2:] == ["read now: 0 files; kept: 2 conversations", "devices: pc-a 1, b 2"]
    data = json.loads((tmp_path / "private" / "spend.html").read_text(encoding="utf-8"))
    named = [(data["days"][r[0]], data["models"][r[1]], r[4], r[11]) for r in data["rows"]]
    assert sorted(named) == [(DAY, "model-a", 5, 0), (DAY, "model-a", 30, 1), (DAY, "model-b", 7, 1)]  # no cloud row for s-b
    assert [(d["name"], d["own"], d["unread"]) for d in data["devices"]] == [("pc-a", True, 0), ("b", False, 0)]
    assert data["devices"][0]["at"] == data["generated"] and data["devices"][1]["at"].startswith("2026-02-1")
    assert sorted((t[3], t[8]) for t in data["top"]) == [(5, 0), (7, 1), (30, 1)]
    put(store(a) / "setting.json", "cut {")
    total = totals(tmp_path, root)[0]  # an unreadable setting: shared files are still read
    assert [d["name"] for d in total.devices][1:] == ["b"] and "cannot be read as a setting" in capsys.readouterr().err
    put(store(a) / "setting.json", {"device": "d" * 41})
    assert totals(tmp_path, root)[0] and "cannot be read as a setting" in capsys.readouterr().err
    put(store(a) / "setting.json", {"device": "COM1"})  # a name Windows reserves
    assert totals(tmp_path, root)[0].devices[0]["name"] == "com1-pc"
    assert spend_counts.DEVICE.fullmatch(spend_counts.device_name(chr(0x130) + "stanbul"))  # its lower case is two characters


def test_no_word_of_a_conversation_stands_in_a_counts_file(tmp_path, monkeypatch):
    at, mark = computer(tmp_path, monkeypatch, "a"), "ZEBRAWORD"
    ask = {"type": "tool_use", "id": "t1", "name": "Read", "input": {"file_path": "/x/%s.md" % mark}}
    session(at, "s-1", {"type": "custom-title", "customTitle": mark}, user("please " + mark),
            reply("m1", content=[ask, {"type": "text", "text": mark}], input_tokens=9),
            user([{"type": "tool_result", "tool_use_id": "t1", "content": mark}]),
            reply("m2", model="two " + mark, input_tokens=1),
            dict(reply("m3", input_tokens=1), isSidechain=True, attributionAgent="agent " + mark))
    session(at, "n" * 80, reply("m4", input_tokens=1), reply("m6", model="k" * 100, input_tokens=1),
            reply("m7", model="j" * 101, input_tokens=1),
            dict(reply("m8", input_tokens=1), isSidechain=True, attributionAgent="g" * 64),
            dict(reply("m9", input_tokens=1), isSidechain=True, attributionAgent="h" * 65))
    session(at, "n" * 81, reply("m5", input_tokens=1))
    spend.count(repo(tmp_path))
    files = list((store(at) / "own").rglob("*.json"))
    text = "".join(f.read_text(encoding="utf-8") for f in files)
    assert mark not in text and '"unknown"' in text and '"subagent"' in text
    assert "k" * 100 in text and "g" * 64 in text and "j" * 101 not in text and "h" * 65 not in text
    assert sorted(len(f.stem) for f in files) == [3, 18, 80]  # a longer name goes as x- and 16 hex digits
    assert mark in (store(at) / "state.json").read_text(encoding="utf-8")  # the title stays on this computer


def test_only_what_changed_is_read_and_the_page_is_that_of_a_full_pass(tmp_path, monkeypatch, capsys):
    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
    session(at, "s-1", reply("m1", input_tokens=900, output_tokens=7))
    session(at, "s-2", user("hello"), reply("m2", input_tokens=500))
    (tmp_path / "private").mkdir()
    opened, real = [], band.objects
    monkeypatch.setattr(band, "objects", lambda path, kinds: opened.append(os.path.basename(path)) or real(path, kinds))

    def page():
        del opened[:]
        assert run(root, tmp_path / "private") == 0
        data = json.loads((tmp_path / "private" / "spend.html").read_text(encoding="utf-8"))
        return {k: v for k, v in data.items() if k not in ("generated", "devices")}

    page()
    page()
    assert opened == [] and "read now: 0 files; kept: 2 conversations" in capsys.readouterr().out
    session(at, "s-2", user("hello"), reply("m2", input_tokens=500), reply("m3", input_tokens=40, output_tokens=3))
    changed = page()
    assert opened == ["s-2.jsonl"]
    put(store(at) / "state.json", "cut {")
    assert page() == changed and sorted(opened) == ["s-1.jsonl", "s-2.jsonl"]
    assert capsys.readouterr().err.count("state.json cannot be read") == 1
    shutil.rmtree(store(at))
    assert page() == changed


def test_a_fork_read_again_after_its_original_adds_no_reply_twice(tmp_path, monkeypatch):
    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
    first = [reply("m1", input_tokens=10), reply("m2", input_tokens=20)]
    session(at, "s-1", *first)
    spend.count(root)
    for more in (reply("m3", input_tokens=4), reply("m4", input_tokens=1)):
        first.append(more)
        session(at, "s-fork", *first)
        assert by_model(totals(tmp_path, root)[1][0]) == {(DAY, "model-a"): sum(r["message"]["usage"]["input_tokens"] for r in first)}


def test_a_lost_transcript_does_not_shrink_the_counts(tmp_path, monkeypatch):
    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
    session(at, "s-1", reply("m1", input_tokens=10))
    worker = at / "claude" / "projects" / "c--bakery" / "s-1" / "subagents" / "agent-1.jsonl"
    put(worker, reply("w1", input_tokens=20))
    spend.count(root)
    os.remove(worker)
    for rates in ("", "new rates"):  # the second pass reads the rest again for the rates
        put(os.path.join(root, "p", "r"), rates)
        assert by_model(totals(tmp_path, root)[1][0]) == {(DAY, "model-a"): 30}
    shutil.rmtree(at / "claude")
    assert by_model(totals(tmp_path, root)[1][0]) == {(DAY, "model-a"): 30}


def test_a_counted_reply_stays_with_its_conversation(tmp_path, monkeypatch):
    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
    first, workers = [reply("m1", input_tokens=10), reply("m2", input_tokens=20)], at / "claude" / "projects" / "c--bakery"

    def total():
        return sum(by_model(totals(tmp_path, root)[1][0]).values())

    session(at, "s-1", *first)
    put(workers / "s-1" / "subagents" / "agent-1.jsonl", reply("w1", input_tokens=100))
    assert total() == 130
    session(at, "s-fork", *first, reply("m3", input_tokens=4))
    put(workers / "s-fork" / "subagents" / "agent-2.jsonl", reply("w2", input_tokens=5))
    assert total() == 139
    for name in ("s-1", "s-fork"):
        shutil.rmtree(workers / name)
    put(os.path.join(root, "p", "r"), "new rates")  # both are read again, each with a worker lost
    assert total() == 139
    session(at, "s-1", *first, reply("m4", input_tokens=1))  # goes on, by less than was lost, then by more
    assert total() == 140
    session(at, "s-1", *first, reply("m4", input_tokens=1), reply("m5", input_tokens=500))
    assert total() == 640


def test_after_a_loss_a_growth_is_added_once(tmp_path, monkeypatch):
    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
    workers, grown = at / "claude" / "projects" / "c--bakery" / "s-1" / "subagents", [reply("w1", input_tokens=1)]
    session(at, "s-1", reply("m1", input_tokens=10))
    put(workers / "agent-1.jsonl", reply(None, input_tokens=20))  # a reply with no id
    put(workers / "agent-2.jsonl", *grown)

    def seen():
        total, (rows, _) = totals(tmp_path, root)
        return sum(row[4] for row in rows), sum(total.launches.values())

    assert seen() == (31, 2)
    os.remove(workers / "agent-1.jsonl")
    grown.append(reply("w2", input_tokens=2))
    put(workers / "agent-2.jsonl", *grown)
    for refused in ("write_state", "save"):  # a full disk, a file another program holds
        with monkeypatch.context() as m:
            m.setattr(spend_counts, refused, lambda *a: False)
            assert [seen(), seen()] == [(33, 2)] * 2
    with monkeypatch.context() as m:
        real, calls = spend_counts.write_state, []
        m.setattr(spend_counts, "write_state", lambda *a: calls.append(a) or len(calls) % 2 == 1 and real(*a))  # refused after the counts
        assert [seen(), seen()] == [(33, 2)] * 2
    assert seen() == (33, 2)
    file = store(at) / "own" / "2026-02" / "s-1.json"
    older = file.read_text(encoding="utf-8")
    grown.append(reply(None, input_tokens=4))
    put(workers / "agent-2.jsonl", *grown)
    assert seen() == (37, 2) and len(json.loads(file.read_text(encoding="utf-8"))["rows"]) == 2
    put(workers / "agent-1.jsonl", reply(None, input_tokens=20))
    put(file, older)  # behind the state: read again
    assert seen() == (37, 2)


def test_replies_with_no_id_in_two_project_folders(tmp_path, monkeypatch):
    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
    session(at, "s-1", reply(None, input_tokens=10), reply(None, input_tokens=10))
    session(at, "s-1", reply(None, input_tokens=10), reply(None, input_tokens=7), folder="c--other")  # one copied, one its own
    assert sum(by_model(totals(tmp_path, root)[1][0]).values()) == 27


def test_a_codex_file_in_both_stores_counts_once(tmp_path, monkeypatch):
    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
    for name, sums in (("sessions", (100,)), ("archived_sessions", (100, 130))):
        put(at / "home" / ".codex" / name / "rollout-1.jsonl", *(
            {"type": "event_msg", "timestamp": "2026-02-10T12:00:0%dZ" % i, "payload": {"info": {"total_token_usage": {"input_tokens": n}}}}
            for i, n in enumerate(sums)))
        assert sum(by_model(totals(tmp_path, root)[1][0]).values()) == sums[-1]


def test_a_transcript_that_cannot_be_opened_keeps_its_counts_and_is_tried_again(tmp_path, monkeypatch):
    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
    session(at, "s-1", reply("m1", input_tokens=10))
    spend.count(root)
    session(at, "s-1", reply("m1", input_tokens=10), reply("m2", input_tokens=5))
    real, looks = builtins.open, []

    def held(path, *a, **k):
        if str(path).endswith("s-1.jsonl"):
            looks.append(path)
            if len(looks) > free:
                raise PermissionError(13, "held")
        return real(path, *a, **k)

    for free in (0, 1):  # shut for the whole run, or just after the first look
        looks.clear()
        with monkeypatch.context() as m:
            m.setattr(builtins, "open", held)
            assert by_model(totals(tmp_path, root)[1][0]) == {(DAY, "model-a"): 10}
    assert by_model(totals(tmp_path, root)[1][0]) == {(DAY, "model-a"): 15}


def test_a_run_without_a_price_module_leaves_the_buckets_and_a_changed_table_reads_again(tmp_path, monkeypatch):
    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
    session(at, "s-1", reply("m1", input_tokens=200))
    spend.count(root)
    opened, real = [], band.objects
    monkeypatch.setattr(band, "objects", lambda path, kinds: opened.append(path) or real(path, kinds))
    settings = os.path.join(root, "forge", "project", "project.json")
    with open(settings, encoding="utf-8") as fh:
        kept = json.load(fh)
    put(settings, dict(kept, price_module=None))
    spend.count(root)
    counts = (store(at) / "own" / "2026-02" / "s-1.json").read_text(encoding="utf-8")
    assert opened == [] and '"model-a>100"' in counts
    put(settings, kept)
    spend.count(root)
    assert opened == []
    put(os.path.join(root, "p", "r"), "new rates")
    spend.count(root)
    assert len(opened) == 1


def test_no_store_or_a_held_lock_still_gives_a_page(tmp_path, monkeypatch, capsys):
    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
    session(at, "s-1", reply("m1", input_tokens=10))
    spend.count(root)
    session(at, "s-1", reply("m1", input_tokens=10), reply("m2", input_tokens=20))
    monkeypatch.setattr(spend, "RUN_WAIT", 0)
    held = journal.take_lock(str(store(at) / "run.lock"), 0)
    try:
        total = totals(tmp_path, root)[0]
    finally:
        journal.release_lock(held)
    assert total.replies == 1 and "another run is counting" in capsys.readouterr().err
    (at / "home" / ".git").mkdir()
    shutil.rmtree(at / "home" / ".forge")
    assert totals(tmp_path, root)[0].replies == 2
    assert "spend: counts not kept: %s cannot be used (" % store(at) in capsys.readouterr().err
    assert not (store(at) / "state.json").exists() and not (store(at) / "own").exists()


GOOD = {"form": 1, "host": "claude", "session": "s-1", "rows": [["2026-12-30", "m", "main", "f" * 260, None, 1, 0, 0, 0, 0, 1]],
        "cats": [], "outs": [], "buckets": [], "misses": [], "launches": [], "peak": 0, "compactions": 0}


def changed_row(at, value):
    row = list(GOOD["rows"][0])
    row[at] = value
    return dict(GOOD, rows=[row])


UNSOUND = ["cut {", dict(GOOD, form=0), dict(GOOD, form=2), dict(GOOD, session="other"), dict(GOOD, host="other"), changed_row(5, -1),
           changed_row(5, True), changed_row(0, "2026-12-31"), changed_row(0, "2026-02-30"), changed_row(3, "f" * 261),
           dict(GOOD, rows=[GOOD["rows"][0][:-1]]), [1], dict(GOOD, rows=[]), changed_row(5, 10**400), changed_row(0, "0001-01-01"),
           dict(GOOD, misses=[["2026-12-29", 0, 5, 1]]), dict(GOOD, buckets=[["2026-12-30", 0, 5, 5, 1]]), dict(GOOD, peak=-1)]


def test_a_sound_counts_file():
    assert spend_counts.sound(GOOD, "s-1", "2026-12-30")


@pytest.mark.parametrize("data", UNSOUND)
def test_an_unsound_counts_file_is_unread_and_not_counted(tmp_path, data):
    put(tmp_path / "shared" / "b" / "2026-12" / "s-1.json", data)
    found, unread, _ = spend_counts.shared(str(tmp_path), "a", {}, "2026-12-30")
    assert (found, unread) == ({}, {"b": 1})


def copy_of(n, own, hour, name):
    at = hour and spend_counts.datetime.datetime(2026, 2, 10, hour)
    return {"rows": [[DAY, "m", "main", "", "m", n, 0, 0, 0, 0, 1]]}, own, at, name


@pytest.mark.parametrize("copies,name", [
    ([copy_of(1, True, None, "a"), copy_of(2, False, 1, "b")], "b"),
    ([copy_of(2, False, 9, "b"), copy_of(2, True, None, "a")], "a"),
    ([copy_of(2, False, 1, "b"), copy_of(2, False, 2, "c"), copy_of(2, False, None, "d")], "c"),
    ([copy_of(2, False, 1, "c"), copy_of(2, False, 1, "b")], "b")])
def test_the_copy_that_is_counted(copies, name):
    assert spend_counts.choose(copies)[3] == name
