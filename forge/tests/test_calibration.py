# card: L-585NRG
"""forge/tools/calibration.py on small journals and transcripts in a temporary folder: one invariant a case."""
import json
import os
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
sys.path.insert(0, os.path.join(ROOT, "forge", "tools"))
import calibration

SINCE = "2026-12-16T00:00:00Z"


def line(event, task="t-1", note="", ts="2026-12-16T10:00:00Z", **more):
    return dict({"ts": ts, "event": event, "task": task, "note": note, "by": "lead"}, **more)


def data_file(root, path, word):
    os.makedirs(os.path.join(root, "forge", "project"), exist_ok=True)
    with open(os.path.join(root, "forge", "project", "project.json"), "w") as fh:
        json.dump({"code": [{"path": path, "uses": [word]}]}, fh)


def journals(tmp_path, **files):
    """{session: rows}; a str row is written as it is (a line that is no JSON)."""
    d = tmp_path / "logs" / "journal"
    d.mkdir(parents=True)
    for name, rows in files.items():
        (d / (name + ".jsonl")).write_text("".join((r if isinstance(r, str) else json.dumps(r)) + "\n" for r in rows), encoding="utf-8")


def run(tmp_path, capsys, part, since=SINCE):
    assert calibration.main(["--root", str(tmp_path), "--since", since, part]) == 0
    return capsys.readouterr().out


def test_journals_are_counted_as_sessions_and_a_bad_line_is_named(tmp_path, capsys):
    # expected from: report 20261223-calibration-3 finding 4 (the session count is repaired); dispatch edge "a line that is not JSON"
    journals(tmp_path, aaaa=[line("accept"), "{torn"], bbbb=[line("accept", "t-2")], **{"git-hooks": [line("refuse", "")]})
    assert "journals: 3 (sessions: 2) | tasks: 2 | unreadable lines or files: 1" in run(tmp_path, capsys, "journal")


def test_empty_journal_folder_and_window_with_no_line(tmp_path, capsys):
    # expected from: dispatch edges "an empty journal folder", "a window with no line": zeros, no crash
    journals(tmp_path)
    assert "lines: 0 of 0 | journals: 0 (sessions: 0) | tasks: 0" in run(tmp_path, capsys, "journal")
    (tmp_path / "logs" / "journal" / "s.jsonl").write_text(json.dumps(line("reject", ts="2026-12-01T00:00:00Z")) + "\n")
    out = run(tmp_path, capsys, "rejects")
    assert "lines: 0 of 1" in run(tmp_path, capsys, "journal") and "non-tooling rejects: 0 |" in out


def test_second_reject_marks_and_spec_rejects_by_role(tmp_path, capsys):
    # expected from: finding 2 (the marks converging, last round, escalated after, none); calibration.md row 3 (a tooling
    # reject is no attempt; a spec reject counts for the role of the dispatch it closed)
    rows = []
    for task, second, after in (("t-1", "converging: x", None), ("t-2", "last round", None), ("t-3", "no", "escalated"),
                                ("t-4", "no", None), ("t-6", "no", "dispatch"), ("t-7", " Escalating: after the last round", None)):
        rows += [line("dispatch", task, "role:builder"), line("reject", task, "first", cause="spec"),
                 line("dispatch", task, "role:designer"), line("reject", task, second, cause="capability")]
        rows += [line("reject", task, "x", cause="tooling")] if after == "escalated" else []
        rows += [line(after, task, "role:builder" if after == "dispatch" else "lead: x")] if after else []
        rows += [line("escalated", task, "lead: x")] if after == "dispatch" else []
    old = "2026-12-01T00:00:00Z"  # t-8: only its third reject is in the window, its second is not
    rows += [line("reject", "t-8", n, old, cause="capability") for n in ("a", "converging")] + [line("reject", "t-8", "c", cause="capability")]
    rows += [line("dispatch", "t-5", "role:builder"), line("reject", "t-5", "a", cause="spec"), line("reject", "t-5", "b", cause="tooling")]
    journals(tmp_path, s=rows)
    out = run(tmp_path, capsys, "rejects")
    assert ("rejects: 7 | second reject in the window: 6 {'converging': 1, 'last round': 1, 'escalated after': 2, "
            "'none': 1, 'escalating:': 1}") in out
    assert "spec rejects in the window: 7 {'builder': 7}" in out
    # expected from: review 20261223 F2 and F6, re-review N1 and N2: an `escalated` after the redispatch (a tooling reject between is no
    # move) and `last round` are no miss; t-4 (second reject, nothing after), t-7 (a promise not kept) and t-8 (a third one) are; row 6 names a dispatch with no close
    assert "with no `escalated` next: 3\n   t-4 " in out and "\n   t-7 " in out and "\n   t-8 " in out
    with open(str(tmp_path / "logs" / "journal" / "s.jsonl"), "a") as fh:
        fh.write(json.dumps(line("dispatch", "t-9", "role:builder")) + "\n")
    assert "row 6: tasks whose last dispatch has no accept or reject: 2\n   t-6 " in run(tmp_path, capsys, "journal")


def test_k8_takes_both_forms_of_the_fix_check(tmp_path, capsys):
    # expected from: review t-10981CWD answer 3c
    journals(tmp_path, s=[line("accept", note="fixes checked by Lead"), line("accept", "t-2", "fixes checked by Architect"), line("accept", "t-3")])
    assert "'fixes checked by Architect': 2 [('t-1', 's'), ('t-2', 's')]" in run(tmp_path, capsys, "journal")


def test_pr1_counts_her_moves_of_agents_priorities_and_their_spread(tmp_path, capsys):
    # expected from: draft t-10973CWD section 4 (its table, counted by hand) with L-3's second entry and the value order (review F6);
    # review t-10982CWD F3: L-1, her repeat of the same value, is no move (rule 5); L-4, a removed priority, is in no spread (rule 4)
    table = {"L-1": [("16T10", None, "P1", "aaaa"), ("17T10", "P1", "P1", "W-9")], "L-2": [("17T10", "P1", "P3", "W-9"), ("10T10", None, "P1", "aaaa")],
             "L-3": [("16T11", None, "P2", "pane 2026-12-16T11:00:00Z"), ("17T11", "P2", "P1", "W-9")],
             "L-4": [("16T12", None, "P2", "bbbb"), ("17T12", "P2", None, "bbbb")], "L-5": [("16T13", None, "P1", "bbbb")]}
    records = [dict(dict.fromkeys(("kind", "topic", "text", "source", "created", "state"), "x"), id=i, history=[
        {"date": "2026-12-%s:00:00Z" % d, "from": f, "to": t, "note": "priority by " + s, "field": "priority"} for d, f, t, s in es])
        for i, es in table.items()]
    records[-1]["history"].append({"date": "2026-12-16T14:00:00Z", "from": "open", "to": "done", "note": "x"})
    zero = "PR1: priority entries in the window: 0 | by agents: 0 {} | her moves of agents' priorities: 0 of 0 [] | most on one value: none\n"
    assert run(tmp_path, capsys, "priority") == zero  # no work list at all
    (tmp_path / "forge").mkdir()
    (tmp_path / "forge" / "worklist.yaml").write_text(json.dumps({"schema": "worklist/1", "records": records}))
    assert run(tmp_path, capsys, "priority") == ("PR1: priority entries in the window: 8 | by agents: 3 {'P1': 2, 'P2': 1} | "
                                                 "her moves of agents' priorities: 1 of 3 ['L-2 P1->P3'] | most on one value: P1 2 of 3\n")
    assert ("{'P1': 1, 'P2': 1} | her moves of agents' priorities: 1 of 2 ['L-2 P1->P3'] | most on one value: P1 1 of 2"
            in run(tmp_path, capsys, "priority", "2026-12-16T12:00:00Z"))
    assert run(tmp_path, capsys, "priority", "2027-01-01") == zero
    (tmp_path / "forge" / "worklist.yaml").write_text("{")
    assert run(tmp_path, capsys, "priority").startswith("PR1: unmeasured: forge/worklist.yaml:")


def turn(i, tools, model="m-1", prompt=None):
    calls = [{"type": "tool_use", "id": "%s-%d" % (i, n), "name": "Agent" if prompt else "Read",
              "input": {"prompt": prompt} if prompt else {}} for n in range(tools)]
    return [{"type": "assistant", "timestamp": "2026-12-16T10:00:00.000Z", "message": {"id": i, "role": "assistant", "model": model,
             "usage": {"output_tokens": 1}, "content": [c]}} for c in calls]  # one transcript line a block, as the host writes them


def test_transcript_counts_here_and_the_stored_line_elsewhere(tmp_path, capsys, monkeypatch):
    # expected from: the dispatch's item 2 (requests by role and model, one-call share by role, median prose lines; a session
    # with no transcript here takes its retro file's line and says so) and its edge "a transcript cut mid-line"
    journals(tmp_path, here=[line("accept")], away=[line("accept", "t-2")], none=[line("accept", "t-3")])
    d = tmp_path / "cfg" / "projects" / "p"
    (d / "here" / "subagents").mkdir(parents=True)
    brief = "task: t-9\nrole: builder\n\none\ntwo\nthree"
    main = turn("a", 1, prompt=brief) + turn("b", 2)
    sub = [{"type": "user", "timestamp": "2026-12-16T10:00:00.000Z", "message": {"role": "user", "content": brief}}] + turn("c", 1, "m-2")
    (d / "here.jsonl").write_text("".join(json.dumps(r) + "\n" for r in main) + '{"type": "assist')
    (d / "here" / "subagents" / "agent-1.jsonl").write_text("".join(json.dumps(r) + "\n" for r in sub))
    (tmp_path / "logs" / "retro").mkdir()
    retro_lines = calibration.retro.TX_PROSE + "2 of 2; 1=1 3=1\n" + calibration.retro.TX_BARE + "4\n"  # re-review N4: read back too
    (tmp_path / "logs" / "retro" / "away.md").write_text(
        "<!-- retro:counts:begin -->\none-call turns: scout=1/4(25%)\n" + retro_lines + "<!-- retro:counts:end -->\n")
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "cfg"))
    out = run(tmp_path, capsys, "transcripts")
    assert ("== here: transcript here, 1 subagents\n"
            "   requests by role and model: builder/m-2=1 coordinator/m-1=2\n"
            "   one-call turns: builder=1/1(100%) coordinator=1/2(50%)\n"
            "   dispatch prose lines after the header: median 3 of 1; 3=1\n") in out
    assert "== away: retro file (its own window)\n   one-call turns: scout=1/4(25%)\n   " + retro_lines.replace("\n", "\n   ", 1) in out
    assert "== none: none: no transcript here, no stored line\n" in out and "nothing counted" not in out  # N5: unmeasured is no zero


def test_a_subagent_with_no_header_takes_the_role_of_its_handle(tmp_path, capsys, monkeypatch):
    # expected from: review F3: "Your dispatch header is the file <path>" has no role line; the journal's handle: names the agent
    journals(tmp_path, here=[line("dispatch", note="role:builder handle:ab12 node: x"), line("accept", ts="2026-12-16T12:00:00Z")])
    d = tmp_path / "cfg" / "projects" / "p"
    (d / "here" / "subagents").mkdir(parents=True)
    brief = "Your dispatch header is the file /x"
    sub = [{"type": "user", "timestamp": "2026-12-16T10:00:00.000Z", "message": {"role": "user", "content": brief}}] + turn("c", 1)
    (d / "here.jsonl").write_text("".join(json.dumps(r) + "\n" for r in turn("a", 1, prompt=brief)))
    (d / "here" / "subagents" / "agent-ab12.jsonl").write_text("".join(json.dumps(r) + "\n" for r in sub))
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "cfg"))
    out = run(tmp_path, capsys, "transcripts")
    assert "one-call turns: builder=1/1(100%) coordinator=1/1(100%)\n   Agent calls with no header: 1\n" in out
    block = calibration.retro.counts_block(calibration.journal.load(str(tmp_path)), "here")[0]
    assert "one-call turns: builder=1/1(100%) coordinator=1/1(100%)" in block
    assert "nothing counted in the window" in run(tmp_path, capsys, "transcripts", "2026-12-16T11:00:00Z")


def commit(repo, path, lines, message, stamp="2026-12-16T00:00:01Z"):
    (repo / path).parent.mkdir(parents=True, exist_ok=True)
    (repo / path).write_text("x = 1\n" * lines)
    env = dict(os.environ, GIT_AUTHOR_DATE=stamp, GIT_COMMITTER_DATE=stamp)
    for args in (["add", "-A"], ["commit", "-q", "--no-verify", "-m", message]):
        subprocess.run(["git", "-C", str(repo), "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false",
                        "-c", "core.hooksPath=none"] + args, check=True, capture_output=True, env=env)


def origin_main(repo):
    for args in (["init", "-q"], ["update-ref", "refs/remotes/origin/main", "HEAD"]):
        subprocess.run(["git", "-C", str(repo)] + args, check=True, capture_output=True)


def test_git_part_names_the_mechanism_and_the_large_commits(tmp_path, capsys):
    # expected from: calibration.md rows 2 and 8 (a mechanism commit with no axis or tier line; over 100 non-test code lines) and
    # review F1; with no origin/main the part says unmeasured
    subprocess.run(["git", "-C", str(tmp_path), "init", "-q"], check=True)
    assert "rows 2, 8: unmeasured, git log failed" in run(tmp_path, capsys, "git")
    commit(tmp_path, "forge/hooks/a.py", 1, "bare mechanism")
    commit(tmp_path, "kitchen/big.py", 101, "big, review t-7")
    commit(tmp_path, "kitchenette/big.py", 102, "a neighbour whose name only starts the same")
    data_file(tmp_path, "kitchen", "ratchet")  # the phase 2 spec, node N4: the folders are the code rows with the word ratchet
    origin_main(tmp_path)
    out = run(tmp_path, capsys, "git")
    assert "on mechanism paths: 1 | no axis line: 1 | no tier line: 1" in out and "bare mechanism" in out
    assert "over 100 non-test code lines: 1 | message names a task, card, review or PR: 1" in out
    subprocess.run(["git", "-C", str(tmp_path), "config", "diff.renames", "false"], check=True)  # a move is one whatever this says
    commit(tmp_path, "shelf/pot.py", 300, "a base")
    os.rename(tmp_path / "shelf" / "pot.py", tmp_path / "kitchen" / "кот {1}.py")  # dispatch edge 5: into a counted folder
    commit(tmp_path, "kitchen/кот {1}.py", 401, "moved, t-8")
    os.rename(tmp_path / "forge" / "hooks" / "a.py", tmp_path / "attic.py")  # out of a mechanism path; the message holds the marks
    commit(tmp_path, "attic.py", 1, "moved out \x01 \x03")
    origin_main(tmp_path)
    out = run(tmp_path, capsys, "git")
    assert "101 lines named:y moved, t-8" in out and "axis:- tier:- moved out" in out
    data_file(tmp_path, "kitchenette/big.py", "ratchet")  # a row that names one file
    assert "over 100 non-test code lines: 1 |" in run(tmp_path, capsys, "git")
    data_file(tmp_path, "kitchen", "tests")
    assert "row 2: unmeasured: no code row with the word ratchet\n" in run(tmp_path, capsys, "git")
    os.remove(tmp_path / "forge" / "project" / "project.json")
    out = run(tmp_path, capsys, "git")
    assert "no tier line: 3 (project keys not read)\n" in out and "row 2: unmeasured: forge/project/project.json: absent" in out


def test_a_date_only_since_starts_at_midnight(tmp_path, capsys):
    assert calibration.main(["--root", str(tmp_path), "--since", "2026-12-16T00:00:00", "git"]) == 2  # N3: git reads it as local time
    # expected from: review F5: git reads a bare date as that day at the current time of day, the journal parts from 00:00Z
    subprocess.run(["git", "-C", str(tmp_path), "init", "-q"], check=True)
    commit(tmp_path, "a.py", 1, "just after midnight")
    origin_main(tmp_path)
    assert "since 2026-12-16T00:00:00Z: 1\n" in run(tmp_path, capsys, "git", "2026-12-16")


def test_an_accept_naming_a_verdict_file_has_a_critic(tmp_path, capsys):
    # expected from: spec 20261230 F17: a path or a bare name of a file standing in a reviews folder counts
    notes = ["see forge/specs/reviews/a.md.", "verdict (b-review.md)", "old-review.md", "made-up-review.md", "forge/specs/reviews/gone.md is owed"]
    for folder, name in (("specs", "a.md"), ("specs", "b-review.md"), ("archive", "old-review.md")):
        (tmp_path / "forge" / folder / "reviews").mkdir(parents=True, exist_ok=True)
        (tmp_path / "forge" / folder / "reviews" / name).write_text("v")
    journals(tmp_path, s=[line(e, "t-%d" % i, "role:builder" if e == "dispatch" else n)
                          for i, n in enumerate(notes) for e in ("dispatch", "accept")])
    out = run(tmp_path, capsys, "journal")
    assert "(a critic that ran under its own task id: name it in the accept note): 2\n" in out and "no critic: t-3 " in out and "no critic: t-4 " in out
