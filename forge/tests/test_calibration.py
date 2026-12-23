# card: L-585NRG
"""measure/tools/calibration.py on small journals and transcripts in a temporary folder: one invariant a case."""
import json
import os
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
sys.path.insert(0, os.path.join(ROOT, "measure", "tools"))
import calibration  # noqa: E402

SINCE = "2026-12-16T00:00:00Z"


def line(event, task="t-1", note="", ts="2026-12-16T10:00:00Z", **more):
    return dict({"ts": ts, "event": event, "task": task, "note": note, "by": "lead"}, **more)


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
                                ("t-4", "no", None)):
        rows += [line("dispatch", task, "role:builder"), line("reject", task, "first", cause="spec"),
                 line("dispatch", task, "role:designer"), line("reject", task, second, cause="capability")]
        rows += [line(after, task, "lead: x")] if after else []
    rows += [line("dispatch", "t-5", "role:builder"), line("reject", "t-5", "a", cause="spec"), line("reject", "t-5", "b", cause="tooling")]
    journals(tmp_path, s=rows)
    out = run(tmp_path, capsys, "rejects")
    assert "rejects: 4 | second reject in the window: 4 {'converging': 1, 'last round': 1, 'escalated after': 1, 'none': 1}" in out
    assert "spec rejects in the window: 5 {'builder': 5}" in out


def turn(i, tools, model="m-1", prompt=None):
    calls = [{"type": "tool_use", "id": "%s-%d" % (i, n), "name": "Agent" if prompt else "Read",
              "input": {"prompt": prompt} if prompt else {}} for n in range(tools)]
    return [{"type": "assistant", "timestamp": "2026-12-16T10:00:00.000Z", "message": {"id": i, "role": "assistant", "model": model,
             "content": [c]}} for c in calls]  # one transcript line a block, as the host writes them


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
    (tmp_path / "logs" / "retro" / "away.md").write_text(
        "<!-- retro:counts:begin -->\none-call turns: scout=1/4(25%)\n<!-- retro:counts:end -->\n")
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "cfg"))
    out = run(tmp_path, capsys, "transcripts")
    assert ("== here: transcript here, 1 subagents\n"
            "   requests by role and model: builder/m-2=1 coordinator/m-1=2\n"
            "   one-call turns: builder=1/1(100%) coordinator=1/2(50%)\n"
            "   dispatch prose lines after the header: median 3 of 1; 3=1\n") in out
    assert "== away: retro file (its own window)\n   one-call turns: scout=1/4(25%)\n" in out
    assert "== none: none: no transcript here, no stored line\n" in out
