# card: B17
"""Tests of the start tools of cards B17 and B14: snapshot.py's shared git deadline and session_start.py block (6). Input comes from outside: --root and the clock."""
import datetime
import json
import os
import shutil
import pytest
import subprocess
import sys

TOOLS = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools")
sys.path.insert(0, TOOLS)
import snapshot  # noqa: E402


def test_snapshot_git_facts_share_one_deadline(tmp_path, monkeypatch, capsys):
    subprocess.run(["git", "-C", str(tmp_path), "init", "-q"], capture_output=True)
    snapshot.main(["--root", str(tmp_path)])  # inside the deadline: git answers
    text = open(capsys.readouterr().out.strip(), encoding="utf-8").read()
    assert "## git status --short\nclean" in text and "(not collected" not in text
    assert snapshot.status(str(tmp_path)) == "untracked: 1 files"  # t-11082RIL S2, S3: the snapshot just written
    subprocess.run(["git", "-C", str(tmp_path), "add", "logs"], capture_output=True)
    (tmp_path / "b").write_text("1")
    rows = snapshot.status(str(tmp_path)).split("\n")
    assert rows[0].startswith("A  logs/") and rows[1:] == ["untracked: 1 files"]  # S1
    monkeypatch.setattr(snapshot, "GIT_DEADLINE_S", -1)  # the deadline is gone before the first call: every git fact is `?`
    snapshot.main(["--root", str(tmp_path)])
    text = open(capsys.readouterr().out.strip(), encoding="utf-8").read()
    assert text.count("? (not collected: deadline)") == 2 and "## open tasks" in text  # status and branch; the file is still written


HOOKS = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "hooks")
sys.path.insert(0, HOOKS)
import session_start as sst  # noqa: E402


def block6(tmp_path, monkeypatch, files, carriers, sid="me", lists=None):
    """B14 block (6) on a fixture repo: journal files {name: [(ts, task, event)]}, carriers.json text, worklist.yaml text."""
    root = str(tmp_path)
    run = lambda *a: subprocess.run(["git", "-C", root, "-c", "user.name=t", "-c", "user.email=t@t"] + list(a), capture_output=True, check=True)
    run("init", "-q", "-b", "main")
    for rel, text in {"forge/BOOT.md": "boot", "forge/carriers.json": carriers, "forge/worklist.yaml": lists}.items():
        if text is not None:
            os.makedirs(os.path.dirname(os.path.join(root, rel)), exist_ok=True)
            open(os.path.join(root, rel), "w").write(text)
    run("add", "-A")
    run("commit", "-q", "-m", "x")
    os.makedirs(os.path.join(root, "logs", "journal"))
    for name, evs in files.items():
        open(os.path.join(root, "logs", "journal", name + ".jsonl"), "w").write(
            "".join(json.dumps({"ts": t, "task": k, "event": e}) + "\n" for t, k, e in evs))
    monkeypatch.setattr(sst, "process_list", lambda now: (None, 0, "off"))
    return root, lambda: sst.compose(root, "resume", sid=sid)


def test_block6_neighbours_worktrees_dirty_refusals(tmp_path, monkeypatch):  # card B14 K8, rule 5; t-1966 F3
    fresh = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    rec = lambda i, st, **k: dict(id=i, kind="k", topic="t", text="x", source="s", created="2026-01-01", state=st, **k)  # worklist.REQUIRED
    held = json.dumps({"schema": "worklist/1", "records": [rec("L-7", "in_work", by="nb1"), rec("L-8", "open")]})
    files = {"me": [(fresh, "t-1", "dispatch")], "nb1": [(fresh, "t-2", "dispatch")], "git-hooks": [(fresh, "", "hook")],
             "gone": [(fresh, "t-3", "dispatch"), (fresh, "", "session_end")], "old": [("2026-01-01T00:00:00Z", "t-4", "dispatch")]}
    root, out = block6(tmp_path, monkeypatch, files, '[{"carrier": "forge/BOOT.md", "writer": "hand"}]', lists=held)
    subprocess.run(["git", "-C", root, "worktree", "add", "-q", root + "-wt", "-b", "w/t-2"], check=True)
    open(os.path.join(root, "forge", "BOOT.md"), "w").write("changed")
    text = out()
    assert "session: me\n" in text and "- nb1 last %s: open t-2; takes L-7" % fresh in text  # a neighbour, with its open task and take
    assert "git-hooks last" not in text and "- gone" not in text and "- me last" not in text  # no hooks file, no ended, no own file
    assert "older sessions without session_end: 1" in text and "dirty hand files: forge/BOOT.md" in text
    assert "(w/t-2) -- task open@nb1" in text and text.count("worktrees:") == 1  # the one worktree list, with its task state
    assert text.count("refused here: ") == 1 and "(door: name your files)" in text
    assert "session: unknown -- no session id" in sst.compose(root, "resume")
    subprocess.run(["git", "-C", root, "worktree", "remove", "--force", root + "-wt"], check=True)


def test_block6_unknowns_and_cut(tmp_path, monkeypatch):  # card edges: no writer column / no carriers.json is `unknown`, never `none`; >5 -> 5 and N more
    fresh = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    root, out = block6(tmp_path, monkeypatch, {"n%d" % i: [(fresh, "", "x")] for i in range(7)}, '[{"carrier": "forge/BOOT.md"}]', lists="{broken")
    text = out()
    assert "unknown -- no writer column" in text and "- and 2 more" in text and "takes ?" in text and len([x for x in text.splitlines() if x.startswith("- n")]) == 5
    open(os.path.join(root, "forge", "carriers.json"), "w").write("{bad")
    assert "dirty hand files: unknown -- forge/carriers.json malformed" in out()  # t-2135 F3: malformed is not absent; N6: its own reason
    os.remove(os.path.join(root, "forge", "carriers.json"))
    assert "dirty hand files: unknown -- no carriers.json (B7)" in out()
    monkeypatch.setattr(snapshot, "carrier_rows", lambda r: ([{"carrier": "forge/BOOT.md", "writer": "hand"}], ""))
    assert "dirty hand files: none" in out()  # F3 (AR-13): dirty_text reads through the one reader, never the file itself
    subprocess.run(["git", "-C", root, "config", "status.showUntrackedFiles", "no"], check=True)  # R2: part5 B14 r1, untracked included
    open(os.path.join(root, "forge", "new.md"), "w").write("x")
    monkeypatch.setattr(snapshot, "carrier_rows", lambda r: ([{"carrier": "forge/new.md", "writer": "hand"}], ""))
    assert "dirty hand files: forge/new.md" in out()
    [open(os.path.join(root, "forge", n), "w").write("x") for n in ("new2.md", "new3.md")]
    monkeypatch.setattr(snapshot, "carrier_rows", lambda r: ([{"carrier": "forge/new%s.md" % n, "writer": "hand"} for n in ("", 2, 3)], ""))
    assert "dirty hand files: forge/new.md, forge/new2.md, and 1 more" in out()
    monkeypatch.setattr(snapshot, "carrier_rows", lambda r: ([{"carrier": "forge/specs", "writer": "hand"}], ""))
    assert "dirty hand files: unknown -- not there: forge/specs" in out()  # a new project has no such folder yet: never `none`
    monkeypatch.setattr(snapshot, "carrier_rows", lambda r: ([{"carrier": c, "writer": "hand"} for c in ("forge/BOOT.md", "forge/specs")], ""))
    os.remove(os.path.join(root, "forge", "BOOT.md"))
    assert "dirty hand files: forge/BOOT.md; unknown -- not there: forge/specs" in out()  # a tracked file that was deleted is git's to tell
    os.mkdir(os.path.join(root, "my plans"))
    names = ["forge/caf%s.md" % chr(233), "my plans/a.md"]  # git quotes both; for a name out of the project it refuses the whole list
    [open(os.path.join(root, n), "w").write("x") for n in names]
    subprocess.run(["git", "-C", root, "add", "--", *names], check=True)
    os.remove(os.path.join(root, names[0])), shutil.rmtree(os.path.join(root, "my plans"))
    monkeypatch.setattr(snapshot, "carrier_rows", lambda r: ([{"carrier": c, "writer": "hand"} for c in (names[0], "my plans/", "../away.md", "some prose")], ""))
    assert "dirty hand files: %s, %s; unknown -- carrier is no path: some prose; unknown -- not there: ../away.md" % tuple(names) in out()
    p = {"nb": ("neighbours: 0 dirty", "[cut: neighbours, dirty hand files]"), "sid": "s", "hooks": "h", "boot": "b", "git": "g", "field": "f",
         "check": "", "work": "", "now": "n", "last": "l", "snap": "s", "open": "o", "old": ("o", "o"), "wt": ("w", "w")}
    assert "refused here" in sst.render(p, 4) and "[cut: neighbours, dirty hand files]" in sst.render(p, 4)
    assert "neighbours: 0 dirty" in sst.render(p, 3)  # t-2135 F10: block (6) is cut after the checklist, not before


def test_block6_unknown_edges_linked_env_closed(tmp_path, monkeypatch):  # t-2135 F1-F5, F8: card B14 edges, rule 5, B2 SESSION ID
    now = datetime.datetime.now(datetime.timezone.utc)
    assert sst.neighbours(".", [], [], "me", now, "unknown", [])[0].startswith("neighbours: unknown -- no journal")  # F1: never `0 live`
    Bad = snapshot.journal.Bad  # journal.load's items: the facts, any wording (t-2135 N5)
    assert "neighbours: unknown -- unreadable file x.jsonl" in sst.neighbours(".", [], [], "me", now, "incomplete", [Bad("unreadable file x.jsonl", "x.jsonl")])[0]
    fresh = now.strftime("%Y-%m-%dT%H:%M:%SZ")
    bad, broken = [Bad("unparsable line 1 in nb.jsonl (reworded)", "nb.jsonl", 1)], ("", "nb.jsonl", 1, "x", None)
    for e in (broken, ("", "nb.jsonl", 1, "{}", {})):  # N1, N5: no parsed line (broken, or `{}` only) is unknown; beside parsed ones (incomplete)
        assert sst.neighbours(".", [e], [], "me", now, "incomplete", bad)[0] == "neighbours: unknown -- no readable line in nb.jsonl"
    ok = [broken, (fresh, "nb.jsonl", 2, "", {"ts": fresh, "event": "x"})]
    assert sst.neighbours(str(tmp_path), ok, [], "me", now, "incomplete", bad)[0].startswith("neighbours: 1 live in the last 24 h (incomplete)\n")
    sub = lambda n: os.makedirs(str(tmp_path / n)) or str(tmp_path / n)
    nb = {"nb1": [(fresh, "t-2", "dispatch")]}
    root, out = block6(sub("a"), monkeypatch, nb, '[{"carrier": "the plan files in forge/specs/", "writer": "hand"}]')
    assert "dirty hand files: unknown -- carrier is no path: the plan files" in out()  # F2: git says nothing for a prose pathspec
    store = json.dumps({"schema": "worklist/2", "records": []})
    root, out = block6(sub("b"), monkeypatch, nb, "[]", lists=store)
    assert "- nb1 last %s: open t-2; takes ?" % fresh in out()  # F3 (AR-13): read_store refuses the schema, takes() follows it
    files = {"me": [(fresh, "t-5", "dispatch"), (fresh, "t-5", "accept")]}
    root, out = block6(sub("c"), monkeypatch, files, "[]")
    subprocess.run(["git", "-C", root, "worktree", "add", "-q", root + "-wt", "-b", "w/t-5"], check=True)
    assert "(w/t-5) -- removable (not swept: resume); task closed" in out()  # F8
    assert "linked worktree: single-writer tools refuse here" in sst.compose(root + "-wt", "resume") and "linked worktree: single" not in out()  # F4
    subprocess.run(["git", "-C", root, "worktree", "remove", "--force", root + "-wt"], check=True)
    env, got = tmp_path / "env.sh", []
    monkeypatch.setattr(sst, "emit", lambda t: got.append(t) or True)
    monkeypatch.setenv("CLAUDE_ENV_FILE", str(env))
    sst.body({"source": "resume", "session_id": "s-1"}, "", root)  # F5, N3: through the door, body()
    assert env.read_text() == "export FORGE_SESSION=s-1\n" and "session: s-1\n" in got[0]
    monkeypatch.delenv("CLAUDE_ENV_FILE")
    sst.body({"source": "resume", "session_id": "s-1"}, "", root)
    assert "session: s-1 (FORGE_SESSION not written: no CLAUDE_ENV_FILE)" in got[1] and sst.write_session_env("a b").startswith(" (FORGE_SESSION not written")
    monkeypatch.setattr(sst, "tree_state", lambda r, b, v: v)  # N2: the re-read's state names the tag, written once
    b = {"worktree": "C:/x/wt", "branch": "refs/heads/w/t-5"}
    assert [sst.sweep_row(".", b, None, lambda: v, True, "startup", None) for v in ("task open@s2", "state unknown: journal incomplete")] == [
        "- C:/x/wt (w/t-5) -- changed since read: task open@s2", "- C:/x/wt (w/t-5) -- changed since read: state unknown: journal incomplete; task unknown"]
    monkeypatch.setattr(sst, "T0", 0.0)
    monkeypatch.setattr(sst, "CLOCK", lambda: 1e9)
    assert sst.linked_line(root) == "linked worktree: not judged: not collected: start budget"  # N4: no git call past the budget
    monkeypatch.setattr(sst, "T0", None)
    monkeypatch.setenv("PATH", "")  # S4, L-50: a git failure is told, never read as the main checkout
    assert sst.linked_line(root).startswith("linked worktree: not judged: ")


def cal_line(tmp_path, monkeypatch, ages, junk=False):
    """The calibration line of compose() on a journal whose `calibrated` lines are `ages` seconds old (negative: future)."""
    now = datetime.datetime.now(datetime.timezone.utc)
    ts = lambda s: (now - datetime.timedelta(seconds=s)).strftime("%Y-%m-%dT%H:%M:%SZ")
    root, out = block6(tmp_path, monkeypatch, {"me": [(ts(s), "", "calibrated") for s in ages] + [(ts(0), "t-1", "dispatch")]}, "[]")
    if junk:
        open(os.path.join(root, "logs", "journal", "me.jsonl"), "a").write("not json\n")
    return [x for x in out().split("\n") if x.startswith("calibration:")]


@pytest.mark.parametrize("ages, junk, want", [  # expected from: spec 20261202-code-held-build 2.2, rows 1-5
    ([], False, "calibration: none ever ran" + sst.OVERDUE),
    ([8 * 86400], False, ", 8 days ago" + sst.OVERDUE),
    ([3600], False, ", 0 days ago"),
    ([7 * 86400 - 60], False, ", 6 days ago"),
    ([-3600, 2 * 86400], False, ", 2 days ago (1 calibrated lines dated in the future or unreadable, ignored)"),
    ([3600], True, ", 0 days ago (journal incomplete)"),
])
def test_calibration_line(tmp_path, monkeypatch, ages, junk, want):
    got = cal_line(tmp_path, monkeypatch, ages, junk)
    assert len(got) == 1 and got[0].endswith(want)
    assert ("overdue" in got[0]) == (not ages or ages == [8 * 86400])


def test_calibration_no_journal_and_render_compose(tmp_path, monkeypatch):
    monkeypatch.setattr(sst, "process_list", lambda now: (None, 0, "off"))
    assert "\ncalibration: unknown -- no journal\n" in sst.compose(str(tmp_path), "resume")
    assert "; merge driver: " in sst.compose(str(tmp_path), "resume")  # N3 (2) finding 7: compose calls driver_text (here `?`, no repository)
    p = dict(boot="b", hooks="h", check="", now="n", last="l", snap="s", open="o", git="g", old=("a", "a"), work="", wt=("w", "w"), field="f",
             cal="calibration: x")
    assert "\ncalibration: x\n" in sst.render(p, 4)


DAY = "2026-12-16"  # on or after STORE_SINCE and EVIDENCE_SINCE: a file of this day holds both counter families


def retro_store_fixture(tmp_path, extra=(), uses=(), day=DAY):
    """Session s1 (journal window 10:00:00..10:00:19) and its transcript with Bash results of the store tools."""
    jl = "".join(json.dumps({"ts": day + "T10:00:%02dZ" % i, "task": "t-1", "event": "accept", "by": "lead", "note": "n"}) + "\n"
                 for i in (0, 19))
    (tmp_path / "logs" / "journal").mkdir(parents=True)
    (tmp_path / "logs" / "journal" / "s1.jsonl").write_text(jl)
    calls = [("a", "python -B forge/tools/worklist.py add --text x", "Exit code 2\nusage: worklist.py", "10:00:01.250Z"),
             ("b", "python -B forge/tools/journal.py --event note --note x", "refused: note over 300 characters", "10:00:02.500Z"),
             ("c", "python -B forge/tools/worklist.py list", "work list: 3 open", "10:00:03.000Z"),
             ("d", "grep refused forge/tools/journal.py", "refused: text in a source", "10:00:04.000Z"),
             ("e", "python -B forge/tools/worklist.py add --text y", "Exit code 2\nusage", "10:00:30.000Z")]  # after the window
    calls = list(extra) or calls
    rows = []
    for i, cmd, out, t in calls:
        stamp = day + "T" + t
        rows.append({"type": "assistant", "timestamp": stamp, "message": {"content": [
            {"type": "tool_use", "id": i, "name": "Bash", "input": {"command": cmd}}]}})
        rows.append({"type": "user", "timestamp": stamp, "message": {"content": [
            {"type": "tool_result", "tool_use_id": i, "content": out}]}})
    for name, inp, t in uses:  # (tool name, input, time of day): a tool_use row with no result
        rows.append({"type": "assistant", "timestamp": day + "T" + t, "message": {"role": "assistant", "content": [{"type": "tool_use", "id": "u", "name": name, "input": inp}]}})
    cfg = tmp_path / "cfg" / "projects" / "p"
    cfg.mkdir(parents=True)
    (cfg / "s1.jsonl").write_text("".join(json.dumps(r) + "\n" for r in rows))
    return {"CLAUDE_CONFIG_DIR": str(tmp_path / "cfg")}


def retro_run(tmp_path, env, *args):
    e = dict(os.environ, **env)
    r = subprocess.run([sys.executable, "-B", os.path.join(TOOLS, "retro.py"), "--root", str(tmp_path)] + list(args),
                       capture_output=True, text=True, env=e)
    return r.returncode, r.stdout


# expected from: L-88 (the block counts store-tool refusals: exit 2 or "refused" text) and the dispatch's edge rows: window
# 10:00:00..19 keeps a, b; c succeeded, d is a grep of a source (no tool run), e is dated after the window
def test_retro_counts_store_refusals(tmp_path):
    env = retro_store_fixture(tmp_path)
    code, out = retro_run(tmp_path, env, "write", "s1")
    assert code == 0 and "refuse (worklist.py): 1" in out and "refuse (journal.py): 1" in out
    assert "words.py" not in out and "dispatch.py" not in out  # zero lines are omitted
    path = str(tmp_path / "logs" / "retro" / "s1.md")
    assert retro_run(tmp_path, env, "check", path)[0] == 0  # the recount of the same transcript is the same block
    code, out = retro_run(tmp_path, env, "sum", "--since", "2026-11-01")
    assert "refuse (worklist.py): 1" in out and "refuse (journal.py): 1" in out


# expected from: t-9576 F5 (real session 339087cb: journal.py succeeded, worklist.py refused, the first named tool got the count;
# one result with two refusals counts two) and F6 (a host with no transcript is not judged, never red; the message says a recount)
def test_retro_compound_command_books_the_refusing_tool(tmp_path):
    cmd = 'python -B forge/tools/journal.py --event reject --note x 2>&1 | tail -3; python -B forge/tools/worklist.py add --source "Lead"'
    env = retro_store_fixture(tmp_path, [("a", cmd, "refused: source kind 'x' unknown; known: a\nrefused: source kind 'y' unknown", "10:00:01.000Z")])
    out = retro_run(tmp_path, env, "write", "s1")[1]
    assert "refuse (worklist.py): 2" in out and "journal.py" not in out


def test_retro_check_on_a_host_without_the_transcript_is_not_red(tmp_path):
    env = retro_store_fixture(tmp_path)
    retro_run(tmp_path, env, "write", "s1")
    path = str(tmp_path / "logs" / "retro" / "s1.md")
    (tmp_path / "empty").mkdir()
    code, out = retro_run(tmp_path, {"CLAUDE_CONFIG_DIR": str(tmp_path / "empty")}, "check", path)
    assert code == 0 and "not judged here: refuse (store tools) (no transcript on this host)" in out and "a recount" not in out
    # t-10314WAS: this file was written with a transcript, so sum on the empty host reads its stored lines instead of the absence line
    assert "from the retro file: store tools 1, evidence 1, git hooks 0 of 1 sessions" in retro_run(tmp_path, {"CLAUDE_CONFIG_DIR": str(tmp_path / "empty")}, "sum", "--since", "2026-11-01")[1]
    with open(path, encoding="utf-8") as fh:  # t-9578 tests note: a journal line still differs there, and the red names a recount
        text = fh.read().replace("accept: 2", "accept: 3")
    with open(path, "w", encoding="utf-8") as fh:
        fh.write(text)
    code, out = retro_run(tmp_path, {"CLAUDE_CONFIG_DIR": str(tmp_path / "empty")}, "check", path)
    assert code == 1 and "check red: the counts block of %s differs from a recount\n" % path in out  # the whole line


# expected from: t-9578 R1 and the dispatch's edge row: a text several tools print (worklist.py's and journal.py's session texts,
# journal.py's door naming dispatch.py) is booked on none of them
def test_retro_shared_refusal_text_books_compound(tmp_path):
    jw = "python -B forge/tools/journal.py --event note --note x; python -B forge/tools/worklist.py list"
    jd = "python -B forge/tools/dispatch.py new --role builder && python -B forge/tools/journal.py --event prepare --task t-1"
    env = retro_store_fixture(tmp_path, [("a", jw, "refused: no session id: pass --session <id> (B2 prints it at start)", "10:00:01.000Z"),
                                         ("b", jd, "Exit code 2\nprepare is written by dispatch.py new, which holds the id", "10:00:02.000Z"),
                                         ("c", jd, "Exit code 2\nroot /x is a linked worktree: run python -B <main>/forge/tools/journal.py", "10:00:03.000Z"),
                                         ("d", jd, "Exit code 2\nduties: one verification run; you never run journal.py with accept\nt-1 is accepted", "10:00:04.000Z")])
    out = retro_run(tmp_path, env, "write", "s1")[1]  # c: dispatch.py prints journal.main_root's text too; d: its duties header (Q1)
    assert "refuse (store tools, compound): 4" in out and "refuse (journal.py)" not in out and "refuse (dispatch.py)" not in out


# expected from: t-9578 R3: -W takes a value, and Python.exe is python (foreign_write.parse's head: .exe dropped, lowercase)
def test_retro_reads_python_options_and_exe(tmp_path):
    env = retro_store_fixture(tmp_path, [("a", "python -W ignore forge/tools/journal.py --event accept", "refused: the run exited 1", "10:00:01.000Z"),
                                         ("b", "C:/Python312/Python.exe -B forge/tools/worklist.py add", "Exit code 2\nusage: worklist.py", "10:00:02.000Z")])
    out = retro_run(tmp_path, env, "write", "s1")[1]
    assert "refuse (journal.py): 1" in out and "refuse (worklist.py): 1" in out


# expected from: t-9581 B2 (python at any word: a do head, a timeout 60 wrapper), R3-residual (-c runs code, no script) and T1
# (an own text beside a shared one with no refus line books compound: the Lead's Q1 on t-9574)
def test_retro_reads_python_past_heads_and_guards_shared(tmp_path):
    env = retro_store_fixture(tmp_path, [("a", "for L in L-1 L-2; do python -B forge/tools/worklist.py set $L; done", "refused: x", "10:00:01.000Z"),
                                         ("b", "timeout 60 python -B forge/tools/journal.py --event x", "refused: y", "10:00:02.000Z"),
                                         ("c", "python -c 'x' forge/tools/words.py", "Exit code 2\nrefused: z", "10:00:03.000Z"),
                                         ("d", "python journal.py; python worklist.py", "Exit code 2\nusage: journal.py\nroot /x is a linked worktree", "10:00:04.000Z"),
                                         # t-9583 N1: exit 20 and 255 are no exit 2; a bare Exit code 2 is one
                                         ("e", "python -B forge/tools/words.py check", "Exit code 20\nusage: words.py", "10:00:05.000Z"),
                                         ("f", "python -B forge/tools/words.py check", "Exit code 255\nusage: words.py", "10:00:06.000Z"),
                                         ("g", "python -B forge/tools/dispatch.py new", "Exit code 2", "10:00:07.000Z"),
                                         # t-9583 F1: a quoted python mention is no run, booked on no tool
                                         ("h", "echo 'python forge/tools/journal.py'", "refused: q", "10:00:08.000Z")])
    out = retro_run(tmp_path, env, "write", "s1")[1]
    assert all(w in out for w in ("refuse (worklist.py): 1", "refuse (journal.py): 1", "compound): 1")) and "words.py)" not in out
    assert "refuse (dispatch.py): 1" in out


# expected from: t-9578 R4: a sum where only some sessions have a transcript names the share (absent is not zero); a missing
# window is not a missing transcript
def test_retro_sum_names_sessions_without_transcript(tmp_path):
    env, jdir = retro_store_fixture(tmp_path), tmp_path / "logs" / "journal"
    (jdir / "s2.jsonl").write_text((jdir / "s1.jsonl").read_text())
    for s in ("s1", "s2"):
        retro_run(tmp_path, env, "write", s)
    out = retro_run(tmp_path, env, "sum", "--since", "2026-11-01")[1]
    assert "refuse (store tools): no transcript for 1 of 2 sessions" in out and "no transcript on this host" not in out
    (jdir / "s1.jsonl").write_text(json.dumps({"task": "t-1", "event": "accept"}) + "\n")
    out = retro_run(tmp_path, env, "write", "s1")[1]
    assert "no window" in out and "no transcript" not in out


def test_start_refused_store():  # card N4 (parallel-sessions-ids): both new clauses, printed once, never cut over the cap
    r = sst.REFUSED
    assert "a journal, take or id-issuing add (worklist.py, words.py) without a session id" in r and "an id given to words.py add" in r
    assert "a journal or take write" not in r and r.count("refused here: ") == 1
    p = {"nb": ("n", "[cut: n]"), "sid": "s", "hooks": "h", "boot": "b", "git": "g", "field": "f", "check": "", "work": "", "now": "n",
         "last": "l", "snap": "s", "open": "o", "old": ("o", "o"), "wt": ("w", "w")}
    assert sst.render(p, 4).count("refused here: ") == 1 and "words.py add" in sst.render(p, 4)


def driver_repo(tmp_path):
    subprocess.run(["git", "-C", str(tmp_path), "init", "-q", "-b", "main"], check=True, capture_output=True)
    return str(tmp_path)


def driver_cfg(root, key="merge.forge-store.driver"):
    return subprocess.run(["git", "-C", root, "config", "--get", key], capture_output=True, text=True).stdout.strip()


def test_driver_text_sets_then_reads(tmp_path):  # card N3: the start writes the value N2's gate wants; a second start only reads
    import words
    root = driver_repo(tmp_path)
    subprocess.run(["git", "-C", root, "config", "merge.forge-store.driver", words.driver_want()], check=True)
    for state in ("set", "ok"):  # fixes spec: a clone with only today's key is completed, then only read
        assert sst.driver_text(root) == "merge driver: " + state
        assert [driver_cfg(root, k) for k, _ in words.driver_keys()] == [v for _, v in words.driver_keys()]
    assert [words.driver_keys()[i][0] for i in (0, -1)] == ["merge.forge-store-inner.driver", "merge.forge-store.recursive"]


def test_driver_text_unknowns_and_refusal(tmp_path, monkeypatch):  # card N3 edges: `?` with its reason, never a guess; a failed config is said
    assert sst.driver_text(str(tmp_path)).startswith("merge driver: ? (")  # no repository
    root = driver_repo(tmp_path / "r") if (tmp_path / "r").mkdir() is None else None
    open(os.path.join(root, ".git", "config.lock"), "w").close()  # two starts at once: git's own lock refusal
    assert sst.driver_text(root).startswith("merge driver: not set (") and "lock" in sst.driver_text(root)
    monkeypatch.setattr(sst, "T0", 0)
    monkeypatch.setattr(sst, "CLOCK", lambda: sst.START_BUDGET_S + 1)
    assert sst.driver_text(root) == "merge driver: ? (not collected: start budget)"


def test_where_landing_line():  # card N3 (4): the landing pointer stands in the never-cut WHERE block, inside its pin
    assert "landing: git merge <ref>; on a stop: git merge --abort" in sst.WHERE and len(sst.WHERE.splitlines()) <= 10


def test_where_names_the_memory_search():  # L-97 R8 (a): one line names words.py and the two-language search; 10 lines, 1000 B
    line = [x for x in sst.WHERE.splitlines() if "memory.py find --ru --en" in x]
    assert len(line) == 1 and "words.py" in line[0] and "new idea" in line[0] and "spec" in line[0]


def git_repo_with_origin(tmp_path, names):
    """A repo whose origin/main holds `names` merged remote-tracking refs and one unmerged (refs made by hand: no network)."""
    root = str(tmp_path)
    g = lambda *a: subprocess.run(["git", "-C", root, "-c", "user.name=t", "-c", "user.email=t@t"] + list(a), capture_output=True, check=True)
    g("init", "-q", "-b", "main")
    g("commit", "-q", "--allow-empty", "-m", "a")
    g("update-ref", "refs/remotes/origin/main", "HEAD")
    for n in names:
        g("update-ref", "refs/remotes/origin/" + n, "HEAD")
    g("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
    g("commit", "-q", "--allow-empty", "-m", "b")
    g("update-ref", "refs/remotes/origin/w/unmerged", "HEAD")  # ahead of origin/main: not merged
    return root


def test_merged_branches_line(tmp_path, monkeypatch):  # expected from: card L-438PKP DoD (1) + review F3 F4 F9: names without origin/, counts kept in the cut form, ROWS_MAX
    root = git_repo_with_origin(tmp_path, ["w/m%d" % i for i in range(7)])
    full, cut = sst.merged_text(root)
    assert full == "merged branches on origin: 7 (last fetch): w/m0, w/m1, w/m2, w/m3, w/m4, and 2 more"
    assert cut == "merged branches on origin: 7 [cut: names; git branch -r --merged refs/remotes/origin/main]"
    monkeypatch.setattr(sst, "ROWS_MAX", 3)  # F4: the limits.json rows_max, as the neighbours' lists
    assert sst.merged_text(root)[0].endswith(": w/m0, w/m1, w/m2, and 4 more")
    bare = tmp_path / "n"
    bare.mkdir()
    subprocess.run(["git", "-C", str(bare), "init", "-q"], check=True)
    assert sst.merged_text(str(bare))[0].startswith("merged branches on origin: unknown -- ")  # no origin/main ref


def test_cards_line_and_cap(tmp_path, monkeypatch):  # expected from: card L-438PKP DoD (2), the 9500-byte cap, review F3 F9: cut FIRST, counts kept
    text = block6(tmp_path, monkeypatch, {"me": []}, "[]", lists=json.dumps({"schema": "worklist/1", "records": []}))[1]()
    assert text.index("merged branches") < text.index("cards to close") < text.index("neighbours:")  # after worktrees, before neighbours
    monkeypatch.setattr(sst, "T0", 0.0), monkeypatch.setattr(sst, "CLOCK", lambda: 1e9)  # edge: a spent budget is said
    assert sst.cards_text(str(tmp_path))[0] == "cards to close or note: not collected: start budget"
    monkeypatch.setattr(sst, "T0", None)
    p = {"boot": "", "bad": None, "check": "", "work": "", "now": "n", "last": "l", "snap": "s", "open": "OPENFULL", "git": "g",
         "old": ("", ""), "wt": ("", ""), "field": "f", "hooks": "h", "mb": ("M" * 400, "[cut: merged]"), "cc": ("C" * 400, "[cut: cards]")}
    base = sst.emitted(sst.render(p, -1))  # N2: boot sized from a measured render, so the full text overflows CAP by a fixed 200 B whatever REFUSED/WHERE weigh
    p["boot"] = "b" * (sst.CAP - base + 200 - 1)  # -1: the newline the join adds once boot is non-empty
    assert sst.emitted(sst.render(p, -1)) == sst.CAP + 200
    got = sst.fit(p)  # F9: the two lines go BEFORE the open list (cut 1), so the open list is whole here
    assert "[cut: merged]" in got and "[cut: cards]" in got and "MMMM" not in got and "OPENFULL" in got


# expected from: t-10313WAS (the block counts Read of the evidence page and Skill `evidence` inside the window; a counted zero prints `: 0`, t-10316WAS)
PAGE = ".claude/skills/evidence/SKILL.md"
IN = "10:00:05.000Z"
COUNTED = [("Read", {"file_path": "/abs/x/" + PAGE}, IN), ("Skill", {"skill": "evidence"}, IN)]
NOT_COUNTED = [("Read", {"file_path": "C:\\x\\.claude\\skills\\idea-goal\\SKILL.md"}, IN), ("Read", {"file_path": "x/evidence/SKILL.md.bak"}, IN),
               ("Skill", {"skill": "idea-goal"}, IN), ("Bash", {"command": "cat " + PAGE}, IN), ("Read", {"file_path": "/abs/" + PAGE}, "10:00:30.000Z"),
               ("Read", "not a dict", IN)]


@pytest.mark.parametrize("uses,n", [
    (COUNTED, 2), ([("Read", {"file_path": "C:\\x\\.claude\\skills\\evidence\\SKILL.md"}, IN), ("Skill", {"skill": "pl:evidence"}, IN)], 2),
    (NOT_COUNTED, 0), ([], 0),
])
def test_retro_counts_evidence_reads(tmp_path, uses, n):
    env = retro_store_fixture(tmp_path, uses=uses)
    code, out = retro_run(tmp_path, env, "write", "s1")
    assert code == 0 and "evidence page read: %d" % n in out
    assert retro_run(tmp_path, env, "check", str(tmp_path / "logs" / "retro" / "s1.md"))[0] == 0
    assert "evidence page read: %d" % n in retro_run(tmp_path, env, "sum", "--since", "2026-11-01")[1]


def test_retro_evidence_line_is_not_judged_without_the_transcript(tmp_path):
    env = retro_store_fixture(tmp_path, uses=COUNTED)
    retro_run(tmp_path, env, "write", "s1")
    (tmp_path / "empty").mkdir()
    code, out = retro_run(tmp_path, {"CLAUDE_CONFIG_DIR": str(tmp_path / "empty")}, "check", str(tmp_path / "logs" / "retro" / "s1.md"))
    assert code == 0 and "not judged here" in out


# expected from: the t-10314WAS dispatch edges (sum takes the stored transcript lines only when this host has no transcript and the
# file was written with one; a recount wins; a non-integer stored value is ignored; absence is counted per session)
def sum_out(tmp_path, env, since="2026-11-01"):
    return retro_run(tmp_path, env, "sum", "--since", since)[1]


def blind(tmp_path):
    (tmp_path / "empty").mkdir(exist_ok=True)
    return {"CLAUDE_CONFIG_DIR": str(tmp_path / "empty")}


def edit_file(tmp_path, old, new, name="s1"):
    p = tmp_path / "logs" / "retro" / (name + ".md")
    p.write_text(p.read_text(encoding="utf-8").replace(old, new), encoding="utf-8")


FROM = "from the retro file: "


def frm(store, evidence, git, of):
    return "%sstore tools %d, evidence %d, git hooks %d of %d sessions" % (FROM, store, evidence, git, of)


def test_retro_sum_takes_stored_counters_on_a_host_without_the_transcript(tmp_path):
    env = retro_store_fixture(tmp_path, uses=COUNTED)
    retro_run(tmp_path, env, "write", "s1")
    here = sum_out(tmp_path, env)
    assert "refuse (worklist.py): 1" in here and "evidence page read: 2" in here and FROM not in here
    edit_file(tmp_path, "evidence page read: 2", "evidence page read: 7")
    assert "evidence page read: 2" in sum_out(tmp_path, env)  # the recount wins
    out = sum_out(tmp_path, blind(tmp_path))
    assert "refuse (worklist.py): 1" in out and "refuse (journal.py): 1" in out and "evidence page read: 7" in out
    assert frm(1, 1, 0, 1) in out and "no transcript" not in out.replace(FROM, "").replace("(no transcript or git-hooks journal on this host;", "")
    edit_file(tmp_path, "evidence page read: 7", "evidence page read: many")
    out = sum_out(tmp_path, blind(tmp_path))
    assert "evidence page read: not counted for 1 of 1" in out and "evidence page read: 7" not in out and "refuse (worklist.py): 1" in out


def test_retro_sum_keeps_absence_for_a_file_written_without_the_transcript(tmp_path):
    retro_store_fixture(tmp_path)
    retro_run(tmp_path, blind(tmp_path), "write", "s1")
    out = sum_out(tmp_path, blind(tmp_path))
    assert "refuse (store tools): no transcript on this host" in out and FROM not in out


def test_retro_sum_mixes_stored_and_absent_sessions(tmp_path):
    env = retro_store_fixture(tmp_path)
    jl = (tmp_path / "logs" / "journal" / "s1.jsonl").read_text().replace(DAY, "2026-12-17")
    (tmp_path / "logs" / "journal" / "s2.jsonl").write_text(jl)
    retro_run(tmp_path, env, "write", "s1")
    retro_run(tmp_path, blind(tmp_path), "write", "s2")
    out = sum_out(tmp_path, blind(tmp_path))
    assert "refuse (worklist.py): 1" in out and "no transcript for 1 of 2 sessions" in out and frm(1, 1, 0, 2) in out


B, E = "<!-- retro:counts:begin -->", "<!-- retro:counts:end -->"
N = "refuse (store tools): no transcript on this host"
NEW, OLD = "2026-12-16", "2026-12-01"  # windows on and before the two *_SINCE days


@pytest.mark.parametrize("text,start,want", [
    ("no markers\n", NEW, {}), ("a\n%s\n%s\n%s\n" % (B, N, E), NEW, {}), ("a\n%s\naccept: 2\n%s\n" % (E, B), NEW, {}),  # END before BEGIN
    ("a\n%s\naccept: 2\n%s\n" % (B, E), NEW, {"store": 1}), ("a\n%s\naccept: 2\n%s\n" % (B, E), OLD, {"store": 0}),
    ("%s\nrefuse (journal.py): 3\nevidence page read: 0\n%s\n" % (B, E), NEW, {"store": 1, "journal": 3, "ev_counted": 1, "evidence": 0}),
    ("%s\nrefuse (journal.py): 3\nevidence page read: x\n%s\n" % (B, E), NEW, {"store": 1, "journal": 3}),
    ("%s\nrefuse (journal.py): 3\n%s\n" % (B, E), OLD, {"store": 0}),  # an old window never held a store line: not taken
])
def test_retro_stored_tx_rows(text, start, want):
    import retro  # a function-level import, so the module level takes no second suppression
    assert dict(retro.stored_tx(text, start)) == want


# expected from: the t-10316WAS rulings. A file witnesses the evidence counter by its line (zero included) and the store
# counters by a window on or after STORE_SINCE; what it does not witness stays absent, never zero
def write_file(tmp_path, uses=(), day=DAY, name="s1", env=None):
    env = env or retro_store_fixture(tmp_path, uses=uses, day=day)
    retro_run(tmp_path, env, "write", name)
    return env


def test_retro_sum_old_file_stays_absent_without_the_transcript(tmp_path):
    write_file(tmp_path, day=OLD)
    edit_file(tmp_path, B, B + "\nrefuse (worklist.py): 5")  # an old window holding a store line is not believed either
    out = sum_out(tmp_path, blind(tmp_path), "2026-11-01")
    assert N in out and FROM not in out and "refuse (worklist.py)" not in out
    assert [l for l in out.splitlines() if l.startswith("evidence page read")] == ["evidence page read: not counted for 1 of 1 sessions"]


def test_retro_old_file_recounts_with_no_evidence_line(tmp_path):
    env = write_file(tmp_path, uses=COUNTED, day=OLD)
    text = (tmp_path / "logs" / "retro" / "s1.md").read_text()
    assert "evidence page read" not in text  # a window before EVIDENCE_SINCE never held it
    assert retro_run(tmp_path, env, "check", str(tmp_path / "logs" / "retro" / "s1.md"))[0] == 0


@pytest.mark.parametrize("uses,n", [([], 0), (COUNTED, 2)])
def test_retro_new_file_stores_evidence_zero_included(tmp_path, uses, n):
    write_file(tmp_path, uses=uses)
    assert "evidence page read: %d" % n in (tmp_path / "logs" / "retro" / "s1.md").read_text()
    out = sum_out(tmp_path, blind(tmp_path))
    assert "evidence page read: %d" % n in out and "evidence page read: not counted" not in out and frm(1, 1, 0, 1) in out
    code, chk = retro_run(tmp_path, blind(tmp_path), "check", str(tmp_path / "logs" / "retro" / "s1.md"))
    assert code == 0 and "not judged here" in chk  # the label is host-local: no transcript, no red


def test_retro_new_file_without_an_evidence_line_counts_store_only(tmp_path):
    write_file(tmp_path, uses=COUNTED)
    edit_file(tmp_path, "evidence page read: 2\n", "")  # the shape the code wrote before the evidence counter
    out = sum_out(tmp_path, blind(tmp_path))
    assert "refuse (worklist.py): 1" in out and "no transcript" not in out.replace("(no transcript or git-hooks journal on this host;", "")
    assert "evidence page read: not counted for 1 of 1 sessions" in out and frm(1, 0, 0, 1) in out


def test_retro_sum_mixes_counted_and_uncounted_evidence(tmp_path):
    write_file(tmp_path, uses=COUNTED)
    jl = (tmp_path / "logs" / "journal" / "s1.jsonl").read_text().replace(DAY, OLD)
    (tmp_path / "logs" / "journal" / "s2.jsonl").write_text(jl)
    cfg = tmp_path / "cfg" / "projects" / "p"
    (cfg / "s2.jsonl").write_text((cfg / "s1.jsonl").read_text())  # s2 is an old file written WITH a transcript: no NO_TX line
    retro_run(tmp_path, {"CLAUDE_CONFIG_DIR": str(tmp_path / "cfg")}, "write", "s2")
    out = sum_out(tmp_path, blind(tmp_path))
    assert "evidence page read: 2\n" in out and "evidence page read: not counted for 1 of 2 sessions" in out
    assert "no transcript for 1 of 2 sessions" in out and frm(1, 1, 0, 2) in out


def test_retro_sum_with_no_session_counted_prints_no_evidence_zero(tmp_path):
    write_file(tmp_path, day=OLD)
    out = sum_out(tmp_path, blind(tmp_path), "2026-11-01")
    assert "evidence page read: 0" not in out


# expected from: the t-10316WAS ruling on the git-hooks line: a host with no git-hooks journal reads `k=n` pairs of the file
def git_file(tmp_path, line):
    write_file(tmp_path)
    edit_file(tmp_path, B, B + "\n" + line)
    return sum_out(tmp_path, blind(tmp_path))


def test_retro_sum_reads_the_stored_git_hooks_line(tmp_path):
    out = git_file(tmp_path, "refuse (git hooks): pre-push=4 commit-msg=1")
    assert "refuse (git hooks): commit-msg=1 pre-push=4" in out and frm(1, 1, 1, 1) in out


@pytest.mark.parametrize("line", ["refuse (git hooks): none journaled", "refuse (git hooks): 0", "refuse (git hooks): unknown",
                                  "refuse (git hooks): pre-push=x", "refuse (git hooks): pre-push=4 bad"])
def test_retro_sum_ignores_a_stored_git_hooks_line_that_is_no_pairs(tmp_path, line):
    assert "refuse (git hooks): none journaled" in git_file(tmp_path, line)


def test_retro_sum_with_a_git_hooks_journal_never_reads_the_stored_line(tmp_path):
    write_file(tmp_path)
    edit_file(tmp_path, B, B + "\nrefuse (git hooks): pre-push=4")
    hook = {"ts": DAY + "T10:00:05Z", "task": "", "event": "refuse", "by": "hook", "note": "commit-msg: x", "session": "s1"}
    (tmp_path / "logs" / "journal" / "git-hooks.jsonl").write_text(json.dumps(hook) + "\n")
    out = sum_out(tmp_path, blind(tmp_path))
    assert "pre-push" not in out and "refuse (git hooks): commit-msg=1" in out


# expected from: the t-10316WAS ruling, per family: a session is taken from its file or absent, never both; no family taken, no line
def test_retro_sum_old_git_only_file_is_taken_for_git_alone(tmp_path):
    write_file(tmp_path, day=OLD)
    edit_file(tmp_path, "refuse (git hooks): none journaled", "refuse (git hooks): pre-push=4")
    out = sum_out(tmp_path, blind(tmp_path), "2026-11-01")
    assert "refuse (git hooks): pre-push=4" in out and N in out and "evidence page read: not counted for 1 of 1 sessions" in out
    assert frm(0, 0, 1, 1) + " (no transcript or git-hooks journal on this host; a file is not recounted here)" in out


def test_retro_sum_no_family_taken_prints_no_from_file_line(tmp_path):
    write_file(tmp_path, day=OLD)
    assert FROM not in sum_out(tmp_path, blind(tmp_path), "2026-11-01")


# expected from: L-457WAS, the t-10318WAS re-review fixes 1-2 and the t-10332WAS plan review: a cut file is judged whole after a drop
EDIT_A, EDIT_B = ("  task t-9784JGZ: 2\n", ""), ("  [cut: 10 of 29", "  [cut: 3 of 99")  # the review's edits (a), (b) of the real cut file
LIST_ONLY = [("c", "python -B forge/tools/worklist.py list", "work list: 3 open", "10:00:03.000Z")]  # no refusal: no store line
GIT4 = ("refuse (git hooks): none journaled", "refuse (git hooks): pre-push=4")  # a git line no journal on the host backs
STORE, PAST = "not judged here: refuse (store tools)", "not judged here: 1 detail lines past the recount's cut"


def cut_file_check(tmp_path, day, calls, tx, edits, code, note):
    env, root = {}, os.path.dirname(os.path.dirname(TOOLS))
    src = os.path.join(root, "logs", "retro", "339087cb-547c-5ccd-9b78-35a53332a327.md")  # the one cut file under logs/retro
    if day:  # s1 written on a transcript host, 30 tasks rejected twice each in its window: the detail lines are cut
        root, src, env = tmp_path, tmp_path / "logs" / "retro" / "s1.md", retro_store_fixture(tmp_path, extra=calls, day=day)
        rows = [{"ts": day + "T10:00:%02dZ" % min(i, 19), "task": "t-%d" % (i % 30), "event": "reject", "by": "lead", "note": "n"} for i in range(60)]
        (tmp_path / "logs" / "journal" / "s1.jsonl").write_text("".join(json.dumps(r) + "\n" for r in rows))
        retro_run(tmp_path, env, "write", "s1")
    with open(src, encoding="utf-8") as fh:
        text = fh.read()
    for old, new in edits:
        assert old in text, old  # no vacuous edit
        text = text.replace(old, new, 1)
    (tmp_path / "copy.md").write_text(text, encoding="utf-8")
    got, out = retro_run(root, env if tx else blind(tmp_path), "check", str(tmp_path / "copy.md"))
    assert got == code and ("check red: the counts block of " in out) == (code == 1) and note in out


@pytest.mark.parametrize("day,calls,tx,edits,code,note", [  # day None: the real file, those rows are in test_home.py; tx: the checking host holds the transcript
    ("2026-12-10", LIST_ONLY, False, [], 0, PAST), ("2026-12-10", LIST_ONLY, False, [("  task t-3: 2\n", "")], 1, PAST),  # cut earlier
    (DAY, (), True, [GIT4, ("  [cut: 9 of 30", "  [cut: 3 of 99")], 1, "not judged here: refuse (git hooks)"),  # git-only drop
])
def test_retro_check_cut_file_after_a_host_local_drop(tmp_path, day, calls, tx, edits, code, note):
    cut_file_check(tmp_path, day, calls, tx, edits, code, note)


# expected from: calibration 3 finding 3 and the t-10846IMT dispatch item 2: the file keeps the session's transcript counts for
# a host with no transcript; a file written before these lines is never red for them
def test_retro_keeps_the_transcript_counts(tmp_path):
    env = retro_store_fixture(tmp_path, uses=COUNTED)
    out = retro_run(tmp_path, env, "write", "s1")[1]
    kept = next(line for line in out.splitlines() if line.startswith("one-call turns: "))
    path = str(tmp_path / "logs" / "retro" / "s1.md")
    code, out = retro_run(tmp_path, blind(tmp_path), "check", path)
    assert code == 0 and "not judged here" in out and kept in sum_out(tmp_path, blind(tmp_path))
    edit_file(tmp_path, kept + "\n", "")
    assert retro_run(tmp_path, env, "check", path)[0] == 0


# expected from: spec L-76 R5 (only the main checkout's session, never a made-up root; the start never fails because of it);
# the spend row and the two lines together: spec 20261229-spend-all-devices section 7, item 2 and edge 2
@pytest.mark.parametrize("tool,dot_git,want", [("archive", "dir", "archive: told"), ("archive", "file", ""), ("archive", None, ""),
                                               ("archive", "broken", "archive: not started: boom"), ("spend_share", "broken", "spend: not started: boom")])
def test_archive_note(tmp_path, monkeypatch, tool, dot_git, want):
    if dot_git == "file":
        (tmp_path / ".git").write_text("gitdir: elsewhere")
    elif dot_git:
        (tmp_path / ".git").mkdir()

    def call(root):
        if dot_git == "broken":
            raise OSError("boom")
        return "archive: told"

    monkeypatch.setattr(sst.HIO, "tool_module", lambda name: {tool: type("A", (), {"at_session_start": staticmethod(call)})}[name])
    assert sst.tool_note(str(tmp_path), tool, want.partition(":")[0]) == want


@pytest.mark.parametrize("argv,quiet,want", [([], "", "archive: archive\nspend: spend_share"), ([], "archive", "spend: spend_share"),
                                             (["--root", "made-up"], "", "")])
def test_archive_started_only_without_root(monkeypatch, argv, quiet, want):
    seen = []
    monkeypatch.setattr(sst, "tool_note", lambda root, tool, label: "" if tool == quiet else "%s: %s" % (label, tool))
    monkeypatch.setattr(sst, "body", lambda value, note, root, limits_note, arch: seen.append(arch))
    monkeypatch.setattr(sst.HIO, "guard", lambda call, *a: call({}, ""))
    monkeypatch.setattr(sst, "T0", None)  # L-662XHI: run() sets it; restored for the tests after this one
    sst.run(argv)
    assert seen == [want]


# expected from: spec 20261224-rules-round-statements Node A, item 5 and edge 3, and fix round 1, item 3 (F2); edge 5 (byte cap) is test_start_cloud's ceiling row on the real page
NAMED = 'lines 1-3, up to its last section "Dispatch form", which comes by itself at the first dispatch.py new (Lead, Architect)'
PLAIN = "forge/COORDINATOR.md (Lead, Architect)"


@pytest.mark.parametrize("page,want", [
    (b"# C\n## A\ny\n## Dispatch form\nx\n", NAMED), (b"## Dispatch form\nx\n## A\n", PLAIN), (b"## Dispatch form\n## Dispatch form\nx\n", PLAIN),
    (b"## A\n", PLAIN), (None, PLAIN), (b"\xff", PLAIN),
])
def test_start_names_the_boundary(tmp_path, page, want):
    (tmp_path / "forge").mkdir()
    page is None or (tmp_path / "forge" / "COORDINATOR.md").write_bytes(page)
    assert sst.rules_text(str(tmp_path)).endswith(want)


def test_start_mark_reset_and_a_broken_reader(tmp_path, monkeypatch):
    state = tmp_path / "logs" / "budget" / "main-s1.json"
    state.parent.mkdir(parents=True)
    state.write_text('{"t0": 1.0, "said": ["form_told"]}')
    sst.reset_coordinator_mark(str(tmp_path), {"session_id": "s1"}, "compact")
    assert json.loads(state.read_text())["said"] == []
    monkeypatch.setattr(sst.HIO, "tool_module", lambda name: 1 / 0)
    assert sst.rules_text(str(tmp_path)).endswith(PLAIN)


# expected from: L-650BVV draft E13, E14 (a git refusal is no sign of life and alone owes no retro)
def test_git_refusal_is_no_sign_of_life(tmp_path, monkeypatch):
    fresh = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    root, out = block6(tmp_path, monkeypatch, {"nb1": [(fresh, "t-1", "dispatch"), (fresh, "", "session_end")]}, "[]")
    line = json.dumps({"ts": fresh, "event": "refuse", "by": "pre-push", "note": "pre-push: d"}) + "\n"
    line += json.dumps({"ts": fresh, "event": "session_spend", "by": "budget", "note": "role:main spend 1"}) + "\n"  # nor a mark
    for name in ("nb1", "x-critic"):
        open(os.path.join(root, "logs", "journal", name + ".jsonl"), "a").write(line)
    assert "neighbours: 0 live" in out()
    r = subprocess.run([sys.executable, "-B", os.path.join(TOOLS, "retro.py"), "--root", root, "missing"], capture_output=True, text=True)
    assert r.stdout.split() == ["missing:", "1", "nb1"]


def test_retro_git_refusals_own_and_shared(tmp_path):  # expected from: the t-11082RIL edges G1, G2, G3, G5
    env, logs, path = retro_store_fixture(tmp_path), tmp_path / "logs" / "journal", tmp_path / "logs" / "retro" / "s1.md"
    rows = [json.dumps(dict(ts=DAY + "T10:00:05Z", task="", event="refuse", by=by, note=by + ": x", **key)) + "\n" for by, key in (
        ("pre-push", {}), ("pre-commit", {}), ("commit-msg", {"session": "s1"}), ("post-x", {"session": "s2"}))]
    (logs / "s1.jsonl").write_text((logs / "s1.jsonl").read_text() + rows[0])
    (logs / "git-hooks.jsonl").write_text("".join(rows[1:]))
    want, mine, old = "refuse (git hooks): commit-msg=1 pre-push=1; shared file, not split by session: pre-commit=1", "refuse (git hooks): commit-msg=1 pre-push=1", "refuse (git hooks): commit-msg=1 pre-commit=1 pre-push=1"
    assert want + "\n" in retro_run(tmp_path, env, "write", "s1")[1]
    left = "refuse (git hooks): shared-file lines not split by session, left out for 1 of 1 sessions"
    assert retro_run(tmp_path, env, "check", str(path))[0] == 0 and all(l + "\n" in sum_out(tmp_path, env) for l in (mine, left))
    edit_file(tmp_path, want, old)  # a file from before the split is not red
    assert retro_run(tmp_path, env, "check", str(path))[0] == 0
    edit_file(tmp_path, old, want)
    (logs / "git-hooks.jsonl").unlink()  # a host with no git-hooks journal reads the own part of the stored line
    assert all(l + "\n" in sum_out(tmp_path, blind(tmp_path)) for l in (mine, left))


def test_cards_line_counts_a_closed_milestone(tmp_path):  # expected from: spec 3.3 H3, the start line
    rec = lambda i, kind, state, **kw: dict(id=i, kind=kind, topic="t", text="x", source="s", created="2026-01-01", state=state, **kw)
    (tmp_path / "forge").mkdir()
    (tmp_path / "forge" / "worklist.yaml").write_text(json.dumps({"schema": "worklist/1", "records": [
        rec("L-1", "milestone", "open", key="m1"), rec("L-2", "task", "done", milestones=["m1"])]}))
    full, cut = sst.cards_text(str(tmp_path))
    assert full == "cards to close or note: 1: L-1 (all 1 cards closed)"
    assert cut == "cards to close or note: 1 [cut: names; python -B forge/tools/worklist.py unclosed]"
