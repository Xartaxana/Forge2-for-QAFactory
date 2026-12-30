# card: L-97
"""forge/tools/memory.py through main() over a made-up home, archive and repository; every expected value is a line of
forge/specs/20261223-memory-find-spec.md (R1-R7, E1-E8). No real home is read."""
import functools
import json
import lzma
import os
import shutil
import subprocess
import sys

import pytest
from helpers import data_file

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
memory = __import__("memory")
journal = __import__("journal")

LIVE, OLD, CODEX, GONE = "aaaaaaaa-1111", "bbbbbbbb-2222", "aaaaaaaa-9999", "cccccccc-3333"
REMINDER = "<system-reminder>\nhost words reminder\n</system-reminder>"


def put(path, text, packed=False):
    path.parent.mkdir(parents=True, exist_ok=True)
    (lzma.open if packed else open)(path, "wt", encoding="utf-8", newline="\n").write(text)


def lines(*rows):
    return "".join(json.dumps(r, ensure_ascii=False) + "\n" for r in rows)


def said(cwd, role, content, day="2026-12-01", **more):
    return dict({"type": role, "cwd": str(cwd), "entrypoint": "claude-desktop", "timestamp": day + "T10:11:12Z",
                 "message": {"role": role, "content": content}}, **more)


def queued(text, kind):
    return {"type": "attachment", "timestamp": "2026-12-02T09:00:00Z",
            "attachment": {"type": "queued_command", "origin": {"kind": kind}, "prompt": text}}


def word(rid, date, words, carrier, supersedes=None):
    return {"id": rid, "kind": "word", "date": date, "words": words, "carrier": carrier, "supersedes": supersedes}


def call(capsys, repo, *args):
    try:
        code = memory.main(["--root", str(repo), *args])
    except SystemExit as exc:
        code = exc.code
    got = capsys.readouterr()
    return code, got.out, got.err


def build(tmp_path, monkeypatch):
    """(repo, memory folder, Claude project folder) of the made-up world; the home is env only."""
    top, home, mem = tmp_path / "P", tmp_path / "home", tmp_path / "P" / "memory-archive"
    repo, arm = top / "repo", top / "bakery" / "arm"
    subprocess.run(["git", "init", "-q", str(repo)], check=True)
    mem.mkdir()
    monkeypatch.setenv("HOME", str(home))
    monkeypatch.setenv("USERPROFILE", str(home))
    monkeypatch.delenv("FORGE_MEMORY", raising=False)
    monkeypatch.delenv("CLAUDE_CONFIG_DIR", raising=False)
    live = home / ".claude" / "projects" / "p"
    put(live / (LIVE + ".jsonl"), '{"type":"api-request","x":\n' + lines(
        said(repo, "user", [{"type": "text", "text": REMINDER}, {"type": "text", "text": "Манифест тестировщика, L-97 и W-1, L-97.\nещё"}]),
        said(repo, "assistant", [{"type": "text", "text": "The manifesto of C++ is ready"}, {"type": "tool_use", "input": "secretcall"}]),
        said(repo, "user", [{"type": "tool_result", "content": "secretoutput"}]),
        said(repo, "user", "metawords", isMeta=True), said(repo, "user", "summarywords", isCompactSummary=True),
        said(repo, "user", "<task-notification>\nnotewords\n</task-notification>"),
        queued("typed while busy", "human"), queued("peerwords", "peer"), said(repo, "user", "typed while busy", "2026-12-02"),
        {"type": "custom-title", "customTitle": "first name"}, {"type": "custom-title", "customTitle": "Last | name"}) + '{"type":"user","cut')
    put(live / "arm.jsonl", lines(said(arm, "user", "armwords манифест")))
    put(live / "sdk.jsonl", lines(said(repo, "user", "sdkwords", entrypoint="sdk-cli")))
    put(live / "nocwd.jsonl", lines({"type": "user", "message": {"role": "user", "content": "lostwords"}}))
    put(live / "empty.jsonl", lines(said(repo, "user", REMINDER)))
    rollout = home / ".codex" / "sessions" / "2026"
    for name, sid, source, text in (("rollout-a", CODEX, "exec", "codex says манифесты"), ("rollout-b", "sub", {"subagent": 1}, "subwords")):
        host = {"timestamp": "2026-11-05T01:00:00Z", "payload": {"role": "user", "content": [
            {"type": "input_text", "text": "# AGENTS.md instructions for x\nhostrules"}]}}
        put(rollout / (name + ".jsonl"), lines(
            {"timestamp": "2026-11-05T01:00:00Z", "payload": {"cwd": str(top), "source": source, "id": sid}}, host,
            {"timestamp": "2026-11-05T01:00:00Z", "payload": {"role": "user", "content": [{"type": "input_text", "text": text}]}}))
    put(mem / "claude-projects" / "p" / (GONE + ".jsonl.xz"), lines(said(repo, "user", "archived only words", "2026-10-01")), packed=True)
    put(mem / "manifest.jsonl", "broken\n" + lines(*[{"store": "claude-projects", "rel": "p/%s.jsonl" % s, "size": 1, "mtime": 1}
                                                     for s in (GONE, LIVE)]))
    put(repo / "forge" / "owner-words.yaml", json.dumps({"schema": "words/2", "records": [
        word("W-1", "2026-11-01", "манифест старый", "chat, session bbbbbbbb, 01.11.2026"),
        word("W-2", "2026-11-02", "манифест новый", "chat with the Lead, session aaaaaaaa-1111, 20261102", "W-1")]}))
    put(repo / "forge" / "worklist.yaml", json.dumps({"schema": "worklist/1", "records": [
        dict(id="L-5", kind="k", topic="t", text="manifesto card", source="session:" + CODEX, created="2026-11-03", state="open",
             history=[{"to": "open", "note": "decided over a quince"}])]}, indent=None))
    return repo, mem, live


@pytest.fixture
def world(tmp_path, monkeypatch, capsys):
    repo, mem, live = build(tmp_path, monkeypatch)
    run = functools.partial(call, capsys, repo)
    run.mem, run.repo, run.live = mem, repo, live
    return run


@pytest.fixture(scope="module")
def still(tmp_path_factory):  # one world for the rows that change nothing
    with pytest.MonkeyPatch.context() as patch:
        yield build(tmp_path_factory.mktemp("still"), patch)[0]


def test_story(world):  # R2, R3, R4, R5, E1, E2, E8
    code, out, _ = world("refresh")
    assert code == 0 and out.startswith("3 conversations")
    assert all(x in out for x in ("outside 1", "sdk-cli 1", "no cwd 1", "empty 1", "subagent 1"))
    text = (world.mem / "text" / (LIVE + ".txt")).read_text(encoding="utf-8")
    assert text.split("\n", 1)[1].startswith("### 2 2026-12-01T10:11 user\nМанифест тестировщика")  # n is the line of the source
    assert "### 8 2026-12-02T09:00 user\ntyped while busy" in text and text.count("typed while busy") == 2  # both are her words
    assert not any(x in text for x in ("reminder", "secretcall", "secretoutput", "metawords", "summarywords", "notewords", "peerwords"))
    code, out, _ = world("contents")
    assert out.splitlines() == [
        "2026-12-01..2026-12-02 | aaaaaaaa-1 | claude | Last / name | 4 | L-97, W-1",
        "2026-11-05..2026-11-05 | aaaaaaaa-9 | codex | codex says манифесты | 1 | ",  # R4, R5: never the host's block
        "2026-10-01..2026-10-01 | cccccccc | claude | archived only words | 1 | "]
    assert (world.mem / "text" / "contents.md").read_text(encoding="utf-8") == out
    assert world("contents", "--since", "2026-11-05")[1].count("\n") == 2
    assert "sources read now: 0" in world("refresh")[1]  # unchanged size and mtime: nothing read, the excluded ones too
    state = world.mem / "text" / "state.json"
    (world.mem / "text" / (LIVE + ".txt")).write_text("old form", encoding="utf-8")
    put(state, json.dumps(dict(json.loads(state.read_text(encoding="utf-8")), form=1)))
    world("refresh")  # R4: another form number, so the texts are built again
    assert (world.mem / "text" / (LIVE + ".txt")).read_text(encoding="utf-8") == text
    put(world.mem / "claude-projects" / "p" / (LIVE + ".jsonl.xz"), lines(said(world.repo, "user", "older")), packed=True)
    (world.live / (LIVE + ".jsonl")).unlink()  # a gone source keeps its text; the older archive copy does not replace it
    assert "3 conversations" in world("refresh")[1] and (world.mem / "text" / (LIVE + ".txt")).read_text(encoding="utf-8") == text
    put(world.mem / "text" / "state.json", "{broken")
    code, out, err = world("refresh")  # E7
    assert code == 0 and "full rebuild" in err and out.startswith("3 conversations")  # the shorter archive copy
    assert (world.mem / "text" / (LIVE + ".txt")).read_text(encoding="utf-8") == text
    (world.mem / "claude-projects" / "p" / (LIVE + ".jsonl.xz")).unlink()
    put(state, "{broken")
    assert world("refresh")[1].startswith("3 conversations")  # E7: no source at all, taken from the text file
    assert "| 4 | L-97, W-1" in world("contents")[1]
    put(world.mem / "claude-projects" / "p" / "dddd.jsonl.xz", "not packed")
    put(world.mem / "manifest.jsonl", lines({"store": "claude-projects", "rel": "p/dddd.jsonl", "size": 1, "mtime": 1}))
    code, _, err = world("refresh")
    assert code == 0 and "not read:" in err and "dddd" in err


def test_find_answer(world):  # R6, R7
    code, out, _ = world("find", "--ru", "манифест; небывальщина", "--en", "manifesto")
    records, talks = out.split("== conversations\n")
    rows = records.splitlines()[1:]
    assert [r.split(" | ")[0] for r in rows] == ["L-5", "W-2", "W-1"]  # live ones first
    assert rows[1].startswith("W-2 | 2026-11-02 | word | манифест новый") and rows[1].endswith("/text/%s.txt" % LIVE)
    assert "replaced by W-2" in rows[2] and rows[2].endswith("conversation not on this machine")
    head = talks.splitlines()
    assert head[0] == "2026-12-01..2026-12-02 | aaaaaaaa-1 | Last | name | 4 messages, terms: манифест; manifesto"
    # up to 2 best messages, the rarer term first (R7); line = the line in the text file
    assert "/text/%s.txt:7 2026-12-01 assistant: The manifesto of C++ is ready" % LIVE in head[1]
    assert "%s.txt:3 2026-12-01 user: Манифест тестировщика" % LIVE in head[2]
    assert "== nothing found for: небывальщина\n" in out and code == 0
    out = world("find", "--ru", "манифест", "--en", "manifesto", "--limit", "1", "--since", "2026-11-03")[1]
    assert "cut: 0 records, 1 conversations (--limit N)" in out and "W-2" not in out
    code, out, _ = world("find", "--ru", "небывальщина", "--en", "none")
    assert code == 0 and "nothing found: try other words; a miss is not a proof that it was never discussed" in out


@pytest.mark.parametrize("term,found", [  # R6, E4: against the unit "The manifesto of C++ is ready" / "Манифест ... ещё"
    ("манифеста", True), ("ЕЩЕ", True), ("тестировщика манифест", True), ("C++", True), ("manif", True),
    ('"manif"', False), ('"manifesto"', True), ("anifesto", False), ("L-9", False), ("l-97", True), ("c.+", False), ("(x)", False),
    ("«манифест»", True), ("„manif“", False), ("(манифест, тестировщика)?!", True), ("«C++»", True),
    ("quince", True), ("open", False)])  # a record's history notes are searched, its one-word state is not
def test_matching(still, capsys, term, found):
    out = call(capsys, still, "find", "--ru", term, "--en", "none")[1]
    assert ("== nothing found for" not in out) == found


def talk(world, sid, *texts, **more):
    put(world.live / (sid + ".jsonl"), lines(*[said(world.repo, "user", t, **more) for t in texts]))


def test_ranking(world):  # R7: idf * (1 + ln messages), idf = ln(1 + N / holding); here N = 8
    talk(world, "a-two", "apple", "apple")  # ln(1 + 8/4) * (1 + ln 2) = 1.86
    talk(world, "b-rare", "zebra")  # ln(1 + 8/1) = 2.20
    for sid in ("c", "d", "e"):
        talk(world, sid, "apple", day="2026-11-01")
    put(world.repo / "forge" / "owner-words.yaml", json.dumps({"schema": "words/2", "records": [
        word("W-3", "2026-11-01", "zebra", ""), word("W-4", "2026-11-02", "apple", ""), word("W-5", "2026-11-04", "apple", "")]}))
    records, talks = world("find", "--ru", "apple", "--en", "zebra")[1].split("== conversations\n")
    assert [r.split(" | ")[0] for r in records.splitlines()[1:]] == ["W-3", "W-5", "W-4"]  # rarity, then newest
    assert [x.split(" | ")[1] for x in talks.splitlines() if x[:2] != "  "][:2] == ["b-rare", "a-two"]


def test_near_and_card(world):  # R6 one line and 200 characters, R7 excerpt, R4 card answers
    filler = "abcdefghij " * 30
    body = "kiwi early\n" + filler + "plum\n" + filler + "kiwi quick plum " + filler
    card = {"questions": [{"question": "Which fruit?"}], "answers": {"Which fruit?": "the mango one"}}
    talk(world, "near", body, "lime\nfig", "date " + filler + "guava")
    with open(world.live / "near.jsonl", "a", encoding="utf-8") as fh:
        fh.write(lines(said(world.repo, "user", [{"type": "tool_result", "content": "secretoutput"}], toolUseResult=card)))
    out = world("find", "--ru", "plum kiwi; lime fig; date guava", "--en", "fruit mango")[1]
    assert "== nothing found for: lime fig; date guava\n" in out
    assert "### 4 2026-12-01T10:11 user\nWhich fruit? -> the mango one\n" in (world.mem / "text" / "near.txt").read_text(encoding="utf-8")
    shown = [x for x in out.splitlines() if "near.txt:" in x and "kiwi" in x][0].split("user: ")[1]
    assert "kiwi quick plum" in shown and shown.startswith("abcdefghij ")  # the tight window, from a word's start


def test_old_form_of_an_archived_source(world):  # R4: a new form reaches a text that is longer and only in the archive
    world("refresh")
    old = world.mem / "text" / (GONE + ".txt")
    old.write_text("form 2\n### 1 2026-10-01T10:11 user\narchived only words\n# AGENTS.md instructions hostrules\n", encoding="utf-8")
    state = world.mem / "text" / "state.json"
    put(state, json.dumps(dict(json.loads(state.read_text(encoding="utf-8")), form=2)))
    world("refresh")
    assert "hostrules" not in old.read_text(encoding="utf-8")


def test_two_folders_of_one_session(world):  # R3: a change of the smaller source does not replace the larger's text
    talk(world, "twice", "walnut one", "walnut two " * 20)
    with open(world.live / "twice.jsonl", "a", encoding="utf-8") as fh:
        fh.write(lines({"type": "custom-title", "customTitle": "Real name"}))
    other = world.live.parent / "q" / "twice.jsonl"
    put(other, lines(said(world.repo, "user", "short")))
    world("refresh")
    with open(other, "a", encoding="utf-8") as fh:
        fh.write(lines(said(world.repo, "user", "more")))
    world("refresh")
    text = world.mem / "text" / "twice.txt"
    assert "walnut two" in text.read_text(encoding="utf-8")
    (world.live / "twice.jsonl").unlink()
    with open(other, "a", encoding="utf-8") as fh:
        fh.write(lines(said(world.repo, "user", "still more")))
    assert "| twice | claude | Real name | 2 |" in world("contents")[1]  # the kept text keeps its name
    # E7: the larger is gone and the state no longer says that it was there
    put(world.mem / "text" / "state.json", "{broken")
    world("refresh")
    assert "walnut two" in text.read_text(encoding="utf-8")
    assert "| twice | claude | walnut one | 2 |" in world("contents")[1]
    put(world.live / "twice.jsonl", lines(said(world.repo, "user", REMINDER * 40)))  # the largest file, no message in it
    text.unlink()
    assert "| twice | claude | short | 3 |" in world("contents")[1]


def test_repository_gone(world):  # R3: a conversation that has a text stays in when its repository leaves the disk
    gone = world.repo.parent / "deleted"
    (gone / ".git").mkdir(parents=True)
    put(world.live / "left.jsonl", lines(said(gone, "user", "hazel")))
    world("refresh")
    shutil.rmtree(gone / ".git")
    with open(world.live / "left.jsonl", "a", encoding="utf-8") as fh:
        fh.write(lines(said(gone, "user", "and more")))
    assert "| left | claude | hazel | 2 |" in world("contents")[1]


def test_held_files(world, monkeypatch):  # R3: another run's lock, and a state another program holds, end no command
    world("refresh")
    talk(world, "late", "pecan")
    monkeypatch.setattr(memory, "LOCK_WAIT", 0, raising=False)
    lock = journal.take_lock(str(world.mem / "text" / "refresh.lock"), 0)
    try:
        code, out, err = world("find", "--ru", "манифест; pecan", "--en", "none")
    finally:
        journal.release_lock(lock)
    assert code == 0 and "not refreshed" in err and "== nothing found for: pecan\n" in out and "terms: манифест" in out
    real = os.replace

    def held(src, dst):
        if str(dst).endswith("state.json"):
            raise PermissionError("held")
        real(src, dst)

    monkeypatch.setattr(os, "replace", held)
    monkeypatch.setattr(memory.time, "sleep", lambda _: None)
    code, out, err = world("find", "--ru", "pecan", "--en", "none")
    assert code == 0 and "late.txt:" in out and "state.json" in err and not list((world.mem / "text").glob("*.tmp"))


def test_unopenable_files(world):  # R3: a text or a lock that does not open ends no command
    world("refresh")
    (world.mem / "text" / "stuck.txt").mkdir()
    talk(world, "stuck", "cashew")
    code, out, err = world("find", "--ru", "манифест", "--en", "none")
    assert code == 0 and "terms: манифест" in out and "stuck.txt" in err
    held = world.mem / "text" / (GONE + ".txt")  # its source is unchanged, so only the search opens it
    held.unlink()
    held.mkdir()
    code, out, err = world("find", "--ru", "манифест", "--en", "none")
    assert code == 0 and "terms: манифест" in out and GONE in err
    (world.mem / "text" / "refresh.lock").unlink()
    (world.mem / "text" / "refresh.lock").mkdir()
    code, out, err = world("find", "--ru", "манифест", "--en", "none")
    assert code == 0 and "terms: манифест" in out and "not refreshed" in err


@pytest.mark.parametrize("args,why", [
    (["find", "--en", "x"], "missing --ru"), (["find", "--ru", "x"], "missing --en"),
    (["find", "--ru", " ; ", "--en", "x"], "missing --ru"), (["find", "--ru", "none", "--en", "none"], "both languages"),  # E3
    (["contents", "--since", "1.12.2026"], "YYYY-MM-DD"), (["find", "--ru", "x", "--en", "x", "--since", "2026-13-01"], "YYYY-MM-DD"),  # E5
    (["find", "--ru", "x", "--en", "x", "--limit", "0"], "from 1"),
    (["refresh", "--memory", "{repo}/nowhere"], "--memory D, env FORGE_MEMORY"), (["refresh", "--memory", "{repo}/forge"], "git work tree")])
def test_refusals(world, args, why):
    code, out, err = world(*[a.replace("{repo}", str(world.repo)) for a in args])
    assert code == 2 and why in out + err and not os.path.exists(world.mem / "text")


FIND = ["find", "--ru", "манифест", "--en", "none"]


# expected from: forge/specs/20261228-forge-standalone-n5-dispatch-spec.md, sections 4 and 7 (T7); made: the data file's
# changes or text, None for no file; there: what stands at the default path
@pytest.mark.parametrize("made,there,args,code,why", [
    ({"forge_home": False}, None, FIND, 0, "W-2 | "),
    ({"forge_home": False}, None, ["find", "--ru", "небывальщина", "--en", "none"], 0, "a miss is not a proof"),
    ({"forge_home": True}, None, FIND, 2, "memory folder"),
    ("{}", None, FIND, 2, "key forge_home: missing"),
    ({"forge_home": "no"}, None, FIND, 2, "key forge_home: must be true or false"),
    (None, None, FIND, 2, "project.json: absent"),
    ({"forge_home": False}, "file", FIND, 2, "memory folder"),
    ({"forge_home": False}, "env", FIND, 2, "memory folder"),
    ({"forge_home": False}, None, ["contents"], 2, "memory folder"),
])
def test_no_archive(world, monkeypatch, made, there, args, code, why):
    shutil.rmtree(world.mem)
    if made is not None:
        for rel, text in ({"forge/project/project.json": made} if isinstance(made, str) else data_file(**made)).items():
            put(world.repo / rel, text)
    if there == "file":
        put(world.mem, "not a folder")
    if there == "env":
        monkeypatch.setenv("FORGE_MEMORY", str(world.mem / "gone"))
    got, out, err = world(*args)
    assert got == code and why in out, out + err
    assert code or "== conversations\nno conversations kept: " in out and "memory-archive is absent\n" in out
    assert not world.mem.is_dir()


def test_env_folder_and_broken_registry(world, tmp_path, monkeypatch):  # R1, E6
    other = tmp_path / "other"
    other.mkdir()
    monkeypatch.setenv("FORGE_MEMORY", str(other))
    put(world.repo / "forge" / "owner-words.yaml", "{broken")
    code, out, _ = world("find", "--ru", "манифест", "--en", "manifesto")
    assert code == 0 and "== records\nnot judged: forge/owner-words.yaml" in out and "L-5" in out
    assert "terms: манифест; manifesto" in out and (other / "text" / "contents.md").is_file()


def test_a_foreign_text_that_grew(world, monkeypatch):  # forge/specs/20261230-talk-texts-share-spec.md, the changes: orphans
    text, row = world.mem / "text" / "far.txt", "### 1 2026-%s-01T10:11 user\nfig\n\n"
    put(text, "form 3\n" + row % "10")
    world("refresh")
    real, opened = memory.kept, []
    monkeypatch.setattr(memory, "kept", lambda path: opened.append(os.path.basename(path)) or real(path))
    world("refresh")
    assert "far.txt" not in opened  # unchanged: not read again
    put(text, "form 3\n" + row % "10" + row % "12")
    assert "2026-10-01..2026-12-01 | far |" in world("contents", "--since", "2026-11-30")[1]
    monkeypatch.setattr(memory, "kept", real)
    os.remove(text)
    assert "| far |" not in world("contents")[1] and "| far |" not in (world.mem / "text" / "contents.md").read_text("utf-8")


@pytest.mark.parametrize("sid,every,said", [
    ("0b1c2d3e-0b1c", [], "0b1c2d3e"), ("0b1c2d3e-0b1c", ["0b1c2d3e-0b2c"], "0b1c2d3e-0b1"),
    ("far_01AbCdEfGh", [], "far_01AbCdEf"), ("far_01AbCdEfGh", ["far_01AbCdEfXy"], "far_01AbCdEfG")])
def test_a_name_is_cut_after_its_prefix(sid, every, said):
    assert memory.short(sid, [sid] + every) == said
