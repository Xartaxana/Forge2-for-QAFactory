# card: C1-4
import json
import os
import pathlib
import sys
from types import SimpleNamespace

import helpers
import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))


def test_dispatch_note_names_a_role_every_reader_counts(tmp_path, capsys):
    import dispatch
    import journal
    f = tmp_path / "logs" / "journal" / "s1.jsonl"
    f.parent.mkdir(parents=True)
    f.write_text('{"ts": "2000-01-01T00:00:00Z", "task": "t-4", "event": "dispatch", "by": "lead", "note": "designer: old"}\n'
                 '{"ts": "2000-01-01T00:00:00Z", "task": "t-5", "event": "prepare", "by": "lead", "note": "n", "role": "builder"}\n')
    old = f.read_bytes()
    notes = ["role:builder handle:ab12 node: wl-8", "designer: draft X node: L-1", "node: OB-2; designer fix round r1", "builder: " + "x" * 288, "role:lead x"]
    out = [(journal.main(["--root", str(tmp_path), "--event", "dispatch", "--task", "t-5", "--session", "s1", "--note=" + n]), capsys.readouterr().out) for n in notes]
    entries = journal.load(str(tmp_path))[0]
    got, s = [e[4] for e in entries[2:]], journal.scan(entries)
    assert [r for r, _ in out] == [0, 0, 2, 2, 2] and f.read_bytes().startswith(old) and journal.ROLES == dispatch.ROLES  # expected from: N1 Behaviour, I5; I2; ruling Q2
    assert [o["note"] for o in got] == [notes[0], "role:designer draft X node: L-1"] and list(got[1]) == ["ts", "task", "event", "by", "note"]  # expected from: N1 Behaviour, item 3; I4
    assert [w for w in ("role:<role> ", "scout|builder|critic|designer", "nothing written") if w not in out[2][1]] == [] and "over 300" in out[3][1]  # expected from: N1 ROLE_DOOR; section 3 BEYOND
    assert (s["t-5"]["cur"], s["t-4"]["cur"], journal.NODE_RE.search(got[1]["note"]).group(1)) == ("designer", "?", "L-1")  # expected from: N1 Behaviour; I2; 1.6 Part B


def cut_repo(tmp_path):
    """main with x; piece branch w/t-A adds piece.py; w/t-1 is cut from w/t-A (git's own reflog entry) and adds fix.py."""
    import subprocess
    r = tmp_path / "r"
    r.mkdir()

    def git(*a):
        return subprocess.run(["git", "-C", str(r), "-c", "user.email=a@b", "-c", "user.name=n"] + list(a), check=True, capture_output=True, text=True).stdout.strip()
    git("init", "-q", "-b", "main")
    for br, f in (("main", "x"), ("w/t-A", "piece.py"), ("w/t-1", "fix.py")):
        br == "main" or git("checkout", "-q", "-b", br)
        (r / f).write_text("1")
        git("add", "-A", ".")
        git("commit", "-q", "-m", f)
    git("update-ref", "refs/remotes/origin/main", "main")
    (r / "logs" / "journal").mkdir(parents=True)
    line = {"ts": "2026-11-25T10:00:00Z", "task": "t-1", "event": "prepare", "note": "p", "role": "builder", "owns": ["fix.py"]}
    (r / "logs" / "journal" / "o.jsonl").write_text(json.dumps(line) + "\n")
    return str(r), git("rev-parse", "w/t-A"), git


# expected from: L-445PGG as re-specified (accept diffs the branch against the commit it was cut from, read from its own reflog)
def test_fix_round_cut_from_a_piece_branch_lists_none_of_the_piece(tmp_path):
    import journal
    root, piece, _ = cut_repo(tmp_path)
    assert journal.owns_line(root, "t-1") == "owns check against its cut point %s: nothing beyond the owns" % piece[:9]
    assert "piece.py" not in journal.mechanism_line(root, "t-1")


NOT_CUT, OWN_TIP = "no creation entry in the reflog of w/t-1", "w/t-1 was created from its own tip refs/remotes/origin/w/t-1, not cut"


# expected from: brief t-10486LOQ r3 edge N1 (the cut point only from a `branch: Created from` entry, else origin/main naming why)
@pytest.mark.parametrize("shape, why", [
    ("expired", NOT_CUT),  # the whole reflog is gone
    ("pruned", NOT_CUT),  # W7: the creation line is gone, `commit: fix.py` stays
    ("skipped", NOT_CUT),  # W8: the creation line names a missing object; git skips it with exit 0
    ("own tip", OWN_TIP),  # W5: a fetched task branch
    ("own tip via HEAD", OWN_TIP)])  # re-review t-10512LOQ F1: `Created from HEAD`, the detached HEAD on the own tip; brief r4 edge F1
def test_no_cut_in_the_reflog_falls_back_to_origin_main_in_one_line(tmp_path, shape, why):
    import journal
    root, _, git = cut_repo(tmp_path)
    log = os.path.join(root, ".git", "logs", "refs", "heads", "w", "t-1")
    first, *rest = open(log).read().splitlines(True)
    if shape.startswith("own tip"):
        for args in (("update-ref", "refs/remotes/origin/w/t-1", "w/t-1"), ("checkout", "-q", "--detach"), ("branch", "-D", "w/t-1"),
                     ("checkout", "-q", "-b", "w/t-1") if "HEAD" in shape else ("branch", "w/t-1", "refs/remotes/origin/w/t-1")):
            git(*args)
    else:
        open(log, "w").write({"expired": "", "pruned": "", "skipped": first.replace(first.split()[1], "1" * 40)}[shape] + "".join(rest) * (shape != "expired"))
    got = journal.owns_line(root, "t-1")
    assert got.startswith("owns check against origin/main (%s): beyond the owns of t-1" % why) and "piece.py" in got and "\n" not in got


# expected from: L-464WAS (every form problem of one call, one line each under the count head of words.refusal_text)
def test_note_vet_names_every_problem_at_once(tmp_path, capsys, monkeypatch):
    import journal
    monkeypatch.delenv("FORGE_SESSION", raising=False)
    base = ["--root", str(tmp_path), "--event", "dispatch"]
    runs = [(["--session", "s1", "--task", "t-5", "--note=" + "x" * 301], 2, "over 300"),
            (["--session", "s1", "--note=do the thing"], 2, "--task is required"),
            (["--task", "t-5", "--note=" + "x" * 301], 3, "over 300")]  # the last: no session beside the note's two
    for args, n, first in runs:
        code = journal.main(base + args)
        out = capsys.readouterr().out
        assert code == 2 and out.startswith("%d problems in one call" % n) and first in out and "role:<role>" in out, out


def test_help_names_the_note_limit(capsys):  # J1, retro aff20e1d: -h hid the limit a refusal later named
    import journal
    try:
        journal.main(["-h"])
    except SystemExit:
        pass
    out = " ".join(capsys.readouterr().out.split())
    assert "at most %d characters" % journal.NOTE_MAX in out and "one of: " + ", ".join(journal.EVENTS) in out and "one of: " + ", ".join(journal.CAUSES) in out  # t-11080RIL E1, --cause too


@pytest.mark.parametrize("owns, said", [((["a"], ...), "goes on): b"), ((["a"], None), "of paths"), ((["a"], "b"), "of paths"), ((..., ...), "of paths")])
def test_owns_check_skips_a_prepare_with_no_owns(owns, said):  # expected from: dispatch t-11080RIL E3-E5 (retro a9acf148); ... = no owns key
    import journal
    rows = [("", "", 0, "", {"task": "t-1", "event": "prepare", **({} if q is ... else {"owns": q})}) for q in owns]
    assert journal.beyond(rows, "t-1", ("main", "a\nb\n")).endswith(said)


# expected from: L-526LOQ (accept scans w/<task> from the owns-check base: found -> refused, no line, no value; exit 2 -> refused; no branch -> no scan)
@pytest.mark.parametrize("shape, code, said", [
    ("key", 2, "leaves its history before the accept"), ("clean", 0, ""), ("pushed key", 0, ""), ("table absent", 2, "restore bakery/s.yaml"), ("no branch", 0, ""),
    ("key null", 2, "repair the key secret_patterns"), ("other key", 0, ""), ("Cyrillic table absent", 2, "restore Иван/s.yaml")])
def test_accept_scans_the_task_branch_for_secrets(tmp_path, capsys, shape, code, said):
    import journal
    root, _, git = cut_repo(tmp_path)
    changes = {"key null": {"secret_patterns": None}, "other key": {"oven": 1}, "table absent": {"oven" * 40: 1, "mill": 1},  # a long note
               "Cyrillic table absent": {"secret_patterns": "Иван/s.yaml"}}.get(shape, {})
    table = os.path.join(root, "bakery", "s.yaml")
    for rel, text in [*helpers.data_file(**changes).items(), ("bakery/s.yaml", helpers.SECRET_TABLE)]:
        os.makedirs(os.path.dirname(os.path.join(root, rel)), exist_ok=True)
        pathlib.Path(root, rel).write_text(text, encoding="utf-8")
    key = "AKIA" + "Q" * 16  # built from parts: no secret-shaped literal in the repo
    git("checkout", "-q", "w/t-1")
    if shape in ("key", "pushed key"):
        open(os.path.join(root, "k.txt"), "w").write("id = %s\n" % key)
        git("add", "k.txt")
        git("commit", "-q", "-m", "k")
    if shape == "pushed key":  # pre-push judged it: a remote ref holds it; a clean task commit follows
        git("update-ref", "refs/remotes/origin/w/t-1", "HEAD")
        git("commit", "-q", "--allow-empty", "-m", "own")
    if shape == "table absent":
        os.remove(table)
    if shape == "no branch":
        git("checkout", "-q", "main")
        git("branch", "-D", "w/t-1")
    got = journal.main(["--root", root, "--event", "accept", "--task", "t-1", "--by", "lead", "--session", "s9", "--note", "ok", "--run", "true"])
    out = capsys.readouterr().out
    wrote = os.path.exists(os.path.join(root, "logs", "journal", "s9.jsonl"))
    assert (got, wrote, said in out, key in out) == (code, code == 0, True, False), out
    if shape == "key":
        assert "k.txt" in out
    elif code:
        assert "secret_patterns" in out and "not judged" in out


SPEC, TOOL = ("reject", "spec"), ("reject", "tooling")


# expected from: dispatch t-10843IMT item 3a (a second non-tooling reject since the last accept or escalated line needs a mark,
# letter case ignored; priors stand in another session's journal; a critic's task counts the same); review t-10849IMT F1 and
# the Lead's rulings (a), (b) on it (the note begins with the mark; from the third only `escalating:` is open)
@pytest.mark.parametrize("prior, cause, note, code", [
    ([SPEC], "spec", "again", 2), ([SPEC, TOOL], "recon", "again", 2), ([], "spec", "first", 0), ([TOOL], "spec", "n", 0),
    ([SPEC], "tooling", "n", 0), ([SPEC, ("escalated", None)], "spec", "n", 0), ([SPEC, ("accept", None)], "spec", "n", 0),
    ([SPEC], "spec", "Converging: two rows", 0), ([SPEC], "spec", "LAST ROUND", 0), ([SPEC], "spec", "escalating: to opus", 0),
    ([SPEC], "spec", "  converging: x", 0), ([SPEC], "spec", "a branch, not converging", 2), ([SPEC], "spec", "converging void: x", 2),
    ([SPEC, SPEC], "spec", "converging: x", 2), ([SPEC, SPEC, SPEC], "spec", "last round", 2), ([SPEC, SPEC], "spec", "Escalating: x", 0), ([], "tooling", "  escalating: x", 0)])
def test_second_reject_needs_a_mark(tmp_path, capsys, prior, cause, note, code):
    import journal
    f = tmp_path / "logs" / "journal" / "o.jsonl"
    f.parent.mkdir(parents=True)
    lines = [("dispatch", None)] + prior
    f.write_text("".join(json.dumps({"ts": "2000-01-01T00:00:00Z", "task": "t-1", "event": e, "note": "role:critic n", "cause": c}) + "\n"
                         for e, c in lines))
    got = journal.main(["--root", str(tmp_path), "--session", "s1", "--event", "reject", "--task", "t-1", "--cause", cause, "--note", note])
    out = capsys.readouterr().out
    assert (got, (f.parent / "s1.jsonl").exists()) == (code, code == 0), out
    both = ("converging", "last round", "acceptance border", "test rows", "Lead's tier")  # open to the second reject only
    assert code == 0 or all(m in out for m in ("begin the note with", "escalating:", "tier up"))
    owed = 'owed: python -B forge/tools/journal.py --session s1 --event escalated --task t-1 --by <lead or architect> --note "<role>: <reason>"'  # expected from: spec 20261230 F14
    escalates = note.lstrip().lower().startswith("escalating:")
    assert (out.count(owed), out.rstrip().endswith(owed)) == (int(escalates), escalates), out
    assert code == 0 or [m in out for m in both] == [len(prior) < 2 or prior[1] == TOOL] * len(both)


# expected from: L-634EVD, the journal counts the attempt; tooling rejects are no attempt, and the
# ceiling of COORDINATOR.md, Escalation, counts a task's rejects over an accept or an escalation too
@pytest.mark.parametrize("prior, cause, want", [([], "spec", 1), ([SPEC], "capability", 2), ([TOOL], "spec", 1), ([SPEC], "tooling", None),
                                                ([SPEC, ("escalated", None), SPEC], "spec", 3)])
def test_a_reject_stores_its_attempt(tmp_path, prior, cause, want):
    import journal
    f = tmp_path / "logs" / "journal" / "o.jsonl"
    f.parent.mkdir(parents=True)
    f.write_text("".join(json.dumps({"ts": "2000-01-01T00:00:00Z", "task": t, "event": e, "note": "role:builder n", "cause": c}) + "\n"
                         for t, e, c in [("t-1", "dispatch", None), ("t-2", "reject", "spec")] + [("t-1", *x) for x in prior]))
    assert journal.main(["--root", str(tmp_path), "--session", "s1", "--event", "reject", "--task", "t-1", "--cause", cause, "--note", "escalating: n"]) == 0
    assert json.loads((f.parent / "s1.jsonl").read_text()).get("attempt") == want


@pytest.mark.parametrize("prior, code", [([], 0), ([SPEC], 2)])
def test_a_reject_on_a_cut_journal_says_so(tmp_path, capsys, prior, code):  # expected from: t-10925EVD G2, t-10926EVD H2 (a refusal too)
    import journal
    f = tmp_path / "logs" / "journal" / "o.jsonl"
    f.parent.mkdir(parents=True)
    f.write_text("".join(json.dumps({"ts": "2000-01-01T00:00:00Z", "task": "t-1", "event": e, "note": "role:builder n", "cause": c}) + "\n"
                         for e, c in [("dispatch", None)] + prior) + '{"ts": "2000\n')
    assert journal.main(["--root", str(tmp_path), "--session", "s1", "--event", "reject", "--task", "t-1", "--cause", "spec", "--note", "n"]) == code
    assert "judged on an incomplete journal" in capsys.readouterr().out


# expected from: the edge table of review t-10926EVD (B builder, D designer, C critic; a letter after the colon is the handle)
@pytest.mark.parametrize("prior, new, hint", [
    (["B:a"], "B:a", False), (["B:a"], "B", False), (["B"], "B:a", True), (["B"], "B", True), (["B:ab"], "B:a", True), (["B:a"], "B:ab", True),
    (["B:a", "B:b"], "B:a", False), (["B:a", "C:c"], "B:a", False), (["D:a"], "B", True), (["B:a", None, "B"], "B", True)])
def test_one_launch_written_twice_is_no_repeat(prior, new, hint):
    import journal
    roles = {"B": "builder", "D": "designer", "C": "critic"}
    told = [("role:%s%s n" % (roles[x[0]], " handle:" + x[2:] if x[1:] else "")) if x else None for x in prior + [new]]
    rows = [("", "", 0, "", {"task": "t-1", "event": "dispatch" if x else "reject", "note": x or "n"}) for x in told[:-1]]
    assert journal.repeat_line(SimpleNamespace(event="dispatch", task="t-1", note=told[-1]), rows).startswith("repeat dispatch: t-1") == hint


# expected from: dispatch t-10843IMT item 3b (a failed --run holding the /c/... form says the shell is cmd.exe, on Windows only)
@pytest.mark.parametrize("cmd, posix_path", [("exit 1 /c/x", True), ("exit 1 /s /b", False)])
def test_failed_run_hints_at_the_cmd_path_form(tmp_path, capsys, cmd, posix_path):
    import journal
    root = cut_repo(tmp_path)[0]
    got = journal.main(["--root", root, "--event", "accept", "--task", "t-1", "--by", "lead", "--session", "s9", "--note", "ok", "--run", cmd])
    out = capsys.readouterr().out
    assert got == 2 and ["cmd.exe" in out, "if a path is the cause" in out] == [posix_path and os.name == "nt"] * 2


def use(i, name, args):
    return {"type": "tool_use", "id": i, "name": name, "input": args}


def res(i, text):
    return {"type": "tool_result", "tool_use_id": i, "content": [{"type": "text", "text": text}]}


def rec(role, *blocks, **mark):
    return json.dumps({"timestamp": "2026-12-23T00:00:00.000Z", "isSidechain": True, "message": {"role": role, "usage": None, "content": list(blocks)}, **mark})


def transcript(final, *calls):
    """Every record that must not back `ghost.py`: a compact summary, a draft's Write, the hand-back itself; beside them broken shapes."""
    return "\n".join(['{"cut', '{"timestamp": null, "message": null}', rec("assistant", None, use("n", "Read", None), use("s", "Read", "C:\\q\\retro.py")),
                      rec("user", res("g", "x.md\nForge/Tools/size_check.py"), {"type": "tool_result", "tool_use_id": "n", "content": None}),
                      rec("user", {"type": "text", "text": "ghost.py"}, isCompactSummary=True, isMeta=True), *calls,
                      rec("assistant", use("w", "Write", {"file_path": "C:/t/draft.md", "content": "ghost.py"}), res("w", "ghost.py")),
                      rec("assistant", use("h", "SubagentHandback", {"message": final}), res("h", "ghost.py"), {"type": "text", "text": "report: z.md"})])


OK, BAD = "trail check t-1 critic: %d file names, each met in its transcript", "trail_unbacked t-1 critic: %s -- named in the trail, met in no"
NOPE = "trail_unchecked t-1 critic: %s; check one trail line by hand"
MINE = "C:/my reports/r.md"
WROTE = (rec("assistant", use("r", "Write", {"file_path": MINE, "content": "## Trail\nr.md ghost.py"})),
         rec("assistant", use("p", "Grep", {"path": MINE}), res("p", "ghost.py")))


# expected from: forge/specs/20261223-trail-check-spec.md, items 1-3, Edges and Tests K1-K13
@pytest.mark.parametrize("shape, final, calls, want", [
    ("K1", "## Trail\n- retro.py, **x.md**, SIZE_CHECK.PY, .env.py, -a.py", (), [OK % 3]),
    ("K2 K3", "3) Trail: x.md ghost.py", (), [BAD % "ghost.py"]),
    ("K3 report", 'report: "%s"' % MINE, WROTE, [BAD % "ghost.py"]),
    ("disk wins", "report: out/r.md", (), [BAD % "disk.py"]),
    ("K4", "Trail: x.md", (), [NOPE % "no transcript on this host"]),
    ("no handle", "Trail: x.md", (), [NOPE % "no handle in its dispatch line"]),
    ("K5", "done, no list", (), [NOPE % "no Trail section"]),
    ("no name", "Trail: nothing opened", (), [NOPE % "no file name in the Trail"]),
    ("K6", "Trail: x.md *.py a/../ghost.py", (), [OK % 1]),
    ("K7", "Trail\nx.md\n- Not done: ghost.py", (), [OK % 1]),
    ("heading", "## Trail\nx.md\n## Next\nghost.py", (), [OK % 1]),
    ("K8", "Trail: ghost.py", (), [BAD % "ghost.py"]),
    ("K9", "Trail: ghost.py", (), []),
    ("K10", "Trail: " + " ".join("g%d.py" % n for n in range(10)), (), [BAD % (", ".join("g%d.py" % n for n in range(8)) + " +2 more")]),
    ("K11 import", "Trail: x.md", (), ["trail_unchecked t-1 -: not judged: "]),
    ("K11 one raises", "Trail: x.md", (), [NOPE.split("%")[0] + "not judged: ", OK % 1]),
    ("K12", "report: gone.md", (), [NOPE % "report file not readable"]),
    ("K13", "Trail: check.py", (), [BAD % "check.py"]),
    ("two sessions", "Trail: x.md", (), [OK % 1]),
    ("own name", "Trail\n- **ghost.py, x.md**\n- trail.py", (), [BAD % "ghost.py, trail.py"]),
    ("scout again", "Trail: x.md", (), [(OK % 1).replace("critic", "scout")])])
def test_trail_lines_of_an_accept_and_a_return(tmp_path, capsys, monkeypatch, shape, final, calls, want):
    import subprocess
    import journal
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "cfg"))
    root, project = tmp_path / "root", tmp_path / "cfg" / "projects" / "p"
    for d in (root / "logs" / "journal", root / "out", project / "s1" / "subagents"):
        d.mkdir(parents=True)
    for args in (["init", "-q"], ["-c", "user.email=a@b", "-c", "user.name=n", "commit", "-q", "--allow-empty", "-m", "x"]):
        subprocess.run(["git", "-C", str(root)] + args, check=True)
    (root / "out" / "r.md").write_text("Trail: x.md disk.py")
    (project / "s1.jsonl").write_text("")
    body = transcript(final, *calls)
    if shape == "scout again":  # no hand-back call: the last assistant text is the final message
        body = transcript(final).rsplit("\n", 1)[0] + "\n" + rec("assistant", {"type": "text", "text": final})
    (project / "s1" / "subagents" / "agent-a1.jsonl").write_bytes(body.encode() + b'\n{"cut \xd0\n')
    (project / "s1" / "subagents" / "agent-bad.jsonl").mkdir()
    role = {"K9": "builder", "scout again": "scout"}.get(shape, "critic")
    if shape == "scout again":  # a round already accepted is not judged again
        old = [{"event": "dispatch", "note": "role:scout handle:a0"}, {"event": "accept", "note": "ok"}]
        (root / "logs" / "journal" / "s1.jsonl").write_text("".join(json.dumps({"ts": "2000-01-01T00:00:00Z", "task": "t-1", **o}) + "\n" for o in old))
    handles = {"K4": [("s1", "a9")], "no handle": [("s1", "")], "K11 one raises": [("s1", "bad"), ("s1", "a1")], "two sessions": [("s0", "a1"), ("s1", "a1")]}
    for sid, h in handles.get(shape, [("s1", "a1")]):
        with open(root / "logs" / "journal" / (sid + ".jsonl"), "a") as fh:
            fh.write(json.dumps({"ts": "2000-01-01T00:00:00Z", "task": "t-1", "event": "dispatch", "note": "role:%s %s" % (role, h and "handle:" + h)}) + "\n")
    if shape == "K11 import":
        monkeypatch.setitem(sys.modules, "trail", None)
    event = "return" if shape == "K8" else "accept"
    args = ["--root", str(root), "--event", event, "--task", "t-1", "--by", "lead", "--session", "s2", "--note", "ok"] + (["--run", "exit 0"] if shape == "K9" else [])
    if shape == "K1":  # once as a command, where journal is __main__
        done = subprocess.run([sys.executable, "-B", journal.__file__] + args, capture_output=True, text=True, encoding="utf-8")
        code, out = done.returncode, done.stdout
    else:
        code, out = journal.main(args), capsys.readouterr().out
    got = [x for x in out.splitlines() if x.startswith("trail")]
    assert (code, len(got), (root / "logs" / "journal" / "s2.jsonl").exists()) == (0, len(want), True), out
    assert all(g.startswith(w) for g, w in zip(got, want)) and (event != "return" or "(--note at most %d characters)" % journal.NOTE_MAX in out), out  # t-11080RIL E2


def test_late_return_names_both_moves(tmp_path, capsys):  # expected from: dispatch t-11041BVV edge (2), L-652BVV; the other cases: test_token_tools.py::test_journal_return_next_line
    import journal
    (tmp_path / "logs" / "journal").mkdir(parents=True)
    (tmp_path / "logs" / "journal" / "o.jsonl").write_text("".join(
        json.dumps({"ts": "2000-01-01T00:00:00Z", "task": "t-1", "event": e, "note": "n"}) + "\n" for e in ("dispatch", "reject", "prepare")))
    assert journal.main(["--root", str(tmp_path), "--session", "s1", "--event", "return", "--task", "t-1", "--note", "r"]) == 0
    assert capsys.readouterr().err.splitlines() == [
        "return on prepared t-1: the line is stored and changes no state. If it reports a round a reject or accept already closed, "
        "nothing more to write (next time: the return, the closing line, then the new header); if it reports the new round, record its dispatch and write this return again"]


# expected from: the text-and-complexity-commands spec, section 5 F21; dispatch t-11299CWD: another session's prepare, no line
@pytest.mark.parametrize("role, sid, note, hit", [
    ("critic", "s1", "verdict: Blocker, 2 of 9", 1),
    ("critic", "s1", "unfit, 10 blockers", 1),
    ("critic", "s1", "no blocker, 0 blockers, 2 blocking, non-blocker, blocker: none, blockers: 0", 0),
    ("builder", "s1", "blocker found", 0),
    ("critic", "s1", "blocker: none -- all fit, blockers: 0  -- clean", 0),  # fix round spec F
    ("critic", "s1", "blocker: none of the fixes hold", 1),
    ("critic", "s0", "blocker", 0)])
def test_return_of_a_critic_with_a_blocker_says_what_follows(tmp_path, capsys, role, sid, note, hit):
    import journal
    (tmp_path / "logs" / "journal").mkdir(parents=True)
    lines = [{"event": "prepare", "role": role}, {"event": "dispatch", "note": "role:%s x" % role}]
    (tmp_path / "logs" / "journal" / (sid + ".jsonl")).write_text(
        "".join(json.dumps({"ts": "2000-01-01T00:00:00Z", "task": "t-1", **o}) + "\n" for o in lines))
    assert journal.main(["--root", str(tmp_path), "--session", "s1", "--event", "return", "--task", "t-1", "--note", note]) == 0
    assert capsys.readouterr().out.count("its fix round owes a critic re-review; a patch from the critic is a fix too: another critic reads it") == hit


def data_root(root, text, ids=b""):
    """A root with this data file (None: absent) and one journal file of these lines."""
    for rel, data in (("forge/project/project.json", text), ("logs/journal/o.jsonl", ids), ("forge/forge-words.yaml", b"t-900")):
        if data is not None:
            (root / rel).parent.mkdir(parents=True, exist_ok=True)
            (root / rel).write_bytes(data.encode() if isinstance(data, str) else data)
    return str(root)


def data_text(drop=None, **changes):
    doc = json.loads(helpers.data_file(**{"forge_home": False, "first_task": 1, **changes})["forge/project/project.json"])
    doc.pop(drop, None)
    return json.dumps(doc)


# expected from: node N7 draft 4.2 (the table of first_task and --seed-from) and section 6 (battery `record-file`); t-900 stands in forge-words.yaml
@pytest.mark.parametrize("text, issued, seed, want", [
    (data_text(), None, None, 1), (data_text(), False, None, 41), (data_text(first_task=500), False, None, 500),
    (data_text(forge_home=True), False, None, 901), (data_text(oven=1), False, None, 41),
    (data_text(), False, "seed", "keep one"), (data_text(first_task=None), False, None, "set first_task in"),
    (None, False, None, "start_project.py"), ("", False, None, "empty"), (" " * 262145, False, None, "over 262144 bytes"),
    (data_text("forge_home"), True, None, "key forge_home: missing"), (data_text(forge_home=None), True, None, "key forge_home: null"),
    (data_text("first_task"), False, None, "key first_task: missing"), (data_text("first_task"), True, None, 41),
    (data_text(first_task="1"), False, None, "key first_task: must be"), (data_text(first_task=0), False, None, "key first_task: must be"),
    (data_text(first_task="1"), True, None, 41)])
def test_first_number_of_a_new_project(tmp_path, capsys, text, issued, seed, want):
    import journal
    line = None if issued is None else '{"task": "t-40", "event": "prepare", "issued": %s}' % json.dumps(issued)
    root = data_root(tmp_path, text, line)
    try:
        got = journal.issue(root, seed, journal.load(root), "s1")[0]
    except journal.Refused as exc:
        got = str(exc)
    assert got == "t-%d%s" % (want, journal.tag_of("s1")) if isinstance(want, int) else want in got, got
    assert capsys.readouterr().out == ""


# expected from: node N7 draft 4.4 and frame I7: a broken data file locks nobody in
def test_a_broken_data_file_still_writes_every_event(tmp_path):
    import subprocess
    import journal
    prep = '{"ts": "2000-01-01T00:00:00Z", "task": "t-1", "event": "prepare", "note": "p", "role": "critic"}\n'
    events = [("dispatch", "role:critic x"), ("return", "r"), ("reject", "n"), ("refuse", "n"), ("session_end", "n"), ("accept", "ok")]
    seen = []
    for name, text in (("sound", data_text()), ("absent", None), ("cut", "{")):
        root = data_root(tmp_path / name, text, prep)
        subprocess.run(["git", "init", "-q", root], check=True)
        codes = [journal.main(["--root", root, "--session", "s1", "--event", e, "--note", n, "--task", "t-1", "--by", "lead"]
                              + (["--cause", "spec"] if e == "reject" else [])) for e, n in events]
        lines = [json.loads(x) for x in (tmp_path / name / "logs" / "journal" / "s1.jsonl").read_text().splitlines()]
        seen.append((codes, [{k: v for k, v in x.items() if k != "ts"} for x in lines]))
    assert seen[0] == seen[1] == seen[2] and seen[0][0] == [0] * 6 and len(seen[0][1]) == 6


# expected from: frame section 5: two fresh clones with equal session tags issue one id twice; `open` names the collision
def test_two_new_clones_with_one_tag_collide_in_sight(tmp_path, capsys):
    import journal
    by_tag = {}
    one, two = next((by_tag[t], s) for s in ("s%d" % n for n in range(20000)) for t in [journal.tag_of(s)] if by_tag.setdefault(t, s) != s)
    lines = []
    for session in (one, two):
        task, extra = journal.issue(data_root(tmp_path / session, data_text()), None, ([], [], None), session)
        lines.append((session, json.dumps({"task": task, "event": "prepare", **extra})))
    for session, line in lines:
        data_root(tmp_path / "both", None)
        (tmp_path / "both" / "logs" / "journal" / (session + ".jsonl")).write_text(line)
    journal.main(["--root", str(tmp_path / "both"), "open"])
    assert lines[0][1] == lines[1][1] and "collision: %s issued in" % task in capsys.readouterr().out


# expected from: forge-standalone phase 4 spec, section 6 (test 2) and its otherwise line: a fault of reading is one line, never a refusal
@pytest.mark.parametrize("owns,text,want", [
    ("notes/rye.md (new)", None, ["text result: k (notes) is judged by R.md", "  a-rule"]),
    ("x.py", None, []),
    ("notes/rye.md", "{", ["text result: not judged: forge/project/project.json: not valid JSON"])])
def test_a_return_on_a_text_says_how_to_accept_it(tmp_path, capsys, owns, text, want):
    import journal
    prep = json.dumps({"ts": "2000-01-01T00:00:00Z", "task": "t-1", "event": "prepare", "role": "builder", "owns": [owns]}) + "\n"
    root = data_root(tmp_path, text or data_text(results=[{"kind": "k", "path": "notes", "page": "R.md"}]), prep)
    (tmp_path / "R.md").write_text("r")
    (tmp_path / ".claude" / "skills" / "text-result").mkdir(parents=True)
    (tmp_path / ".claude" / "skills" / "text-result" / "SKILL.md").write_text("## acceptance\na-rule\n")
    assert journal.main(["--root", root, "--session", "s1", "--event", "return", "--task", "t-1", "--note", "n"]) == 0
    got = [x for x in capsys.readouterr().out.splitlines() if x.startswith("text result:") or x == "  a-rule"]
    assert len(got) == len(want) and all(g.startswith(w) for g, w in zip(got, want)), got
    assert '"event": "return"' in (tmp_path / "logs" / "journal" / "s1.jsonl").read_text()


# expected from: spec 20261229 board-true-by-itself, section 7: a wrong `done` hides work, so an unknown gives no head
@pytest.mark.parametrize("fails", ["merge-base", "reflog"])
def test_no_head_when_git_cannot_say(tmp_path, monkeypatch, fails):
    import journal
    root, _, git = cut_repo(tmp_path)
    real = journal.git_rc
    assert journal.own_tip(root, "t-1") == git("rev-parse", "w/t-1")
    monkeypatch.setattr(journal, "git_rc", lambda r, args, *a, **k: (None, None, "slow") if args[0] == fails else real(r, args, *a, **k))
    assert journal.own_tip(root, "t-1") == ""


LEFT = "ы" * 200  # the list's chat language is Russian; 200 is the spec's limit
WORD = ("accept", {"note": "first", "done": ["L-1", "L-2"]})
BEFORE = {  # shape: what the journal holds of t-1 after its prepare, an hour apart
    "accepted": [WORD],
    "old accept": [("accept", {"note": "first"})],
    "reviewed": [WORD, ("dispatch", {"note": "role:critic handle:y"})],
    "relaunched": [WORD, ("dispatch", {"note": "role:builder handle:y"})],
    "rejected": [WORD, ("reject", {"note": "n", "cause": "spec"})]}


# expected from: spec 20261229 board-true-by-itself, section 2 and N2's table of `accept`; the secret row: journal.py's rule for typed text
@pytest.mark.parametrize("shape, flags, code, said", [
    ("", [], 2, "the merge is not something left"),
    ("", ["--done", "L-1,L-2"], 0, ""),
    ("", ["--done", "L-2"], 2, "needs --done L-1"),
    ("", ["--done", "L-2", "--left", LEFT], 0, ""),
    ("", ["--left", LEFT + "ы"], 2, "201 characters"),
    ("", ["--left", "the glaze"], 2, "not in the chat language"),
    ("", ["--left", " "], 2, "--left is empty"),
    ("", ["--left", "ы AKIA" + "Q" * 16], 2, "secret table"),
    ("", ["--done", "L-1", "--left", "ы"], 2, "drop one"),
    ("", ["--done", "L-9"], 2, "no such card"),
    ("", ["--done", "L-3"], 2, "the card is done"),
    ("", ["--done", "L-4"], 2, "a question card"),
    ("", ["--done", ","], 2, "names no card"),
    ("", ["--done", "L-1,L-5"], 2, "--done L-5: the card is done"),  # finished by the facts, open in the store
    ("no branch", ["--done", "L-1"], 0, ""),
    ("empty: branch w/t-1 w/t-A", ["--done", "L-1"], 0, ""),  # nothing of its own committed: no head
    ("moved: reset -q --hard main", ["--done", "L-1"], 0, ""),
    ("pushed: update-ref refs/remotes/origin/w/t-1 main", ["--done", "L-1"], 0, ""),
    ("landed: update-ref refs/remotes/origin/main w/t-1", ["--done", "L-1"], 0, ""),  # its commit is in main: the second test finds it
    ("no reflog: reflog expire --expire=all refs/heads/w/t-1", ["--done", "L-1"], 0, ""),
    ("scout", [], 0, ""),
    ("none -- x", [], 0, ""),
    ("before this node", [], 0, ""),
    ("closed card", [], 0, ""),
    ("closed card", ["--done", "L-3"], 2, "leave it out"),
    ("closed card", ["--left", "ы"], 2, "the card is done"),
    ("critic after", [], 2, "needs --done L-1"),
    ("scout", ["--done", "L-1", "--left", "ы"], 2, "drop one"),
    ("none -- x", ["--left", "ы"], 2, "t-1 has none"),
    ("card done by the facts", [], 0, ""),
    ("old accept", [], 2, "needs --done L-1"),
    ("reviewed", [], 0, ""),
    ("relaunched", [], 2, "since the dispatch of 2026-11-25T12:00:00Z"),
    ("rejected", [], 2, "since the reject of 2026-11-25T12:00:00Z"),
    ("rejected", ["--done", "L-1"], 0, "took back that L-2 is finished"),
    ("accepted", [], 0, "already closed")])
def test_accept_of_a_builders_card_says_what_is_left(tmp_path, capsys, shape, flags, code, said):
    import journal
    root, _, git = cut_repo(tmp_path)
    cards = [("L-1", "task", "open"), ("L-2", "task", "in_work"), ("L-3", "task", "done"), ("L-4", "question", "open"), ("L-5", "task", "open")]
    records = [{"id": i, "kind": k, "topic": "t", "text": "x", "source": "s", "created": "2026-11-01", "state": s} for i, k, s in cards]
    prep = {"ts": "2026-11-25T10:00:00Z", "task": "t-1", "event": "prepare", "note": "p", "role": "scout" if shape == "scout" else "builder",
            "owns": ["fix.py"], **({} if shape == "before this node" else {"work": shape if shape.startswith("none") else {"closed card": "L-3", "card done by the facts": "L-5"}.get(shape, "L-1")})}
    old = [prep] + [{**prep, "ts": "2026-11-25T10:30:00Z", "role": "critic", "work": "none -- a review"}] * (shape == "critic after")
    old += [{"ts": "2026-11-25T%d:00:00Z" % h, "task": "t-1", "event": e, **more} for h, (e, more) in enumerate(BEFORE.get(shape, []), 11)]
    old += [{**prep, "task": "t-5", "work": "L-5"}, {"ts": "2026-11-25T10:01:00Z", "task": "t-5", "event": "dispatch", "note": "role:builder handle:x"},
            {"ts": "2026-11-25T10:02:00Z", "task": "t-5", "event": "accept", "done": ["L-5"], "head": git("rev-parse", "main")}]
    for rel, text in [*helpers.data_file(chat_language="ru").items(), ("bakery/s.yaml", helpers.SECRET_TABLE),
                      ("forge/worklist.yaml", json.dumps({"schema": "worklist/1", "records": records})),
                      ("logs/journal/o.jsonl", "".join(json.dumps(x) + "\n" for x in old))]:
        os.makedirs(os.path.dirname(os.path.join(root, rel)), exist_ok=True)
        pathlib.Path(root, rel).write_text(text, encoding="utf-8")
    tip = "" if shape == "no branch" else git("rev-parse", "w/t-1")
    if shape == "no branch":
        git("checkout", "-q", "main"), git("branch", "-D", "w/t-1")
    how, _, move = shape.partition(": ")
    if how in ("empty", "pushed"):
        git("checkout", "-q", "main"), git("branch", "-D", "w/t-1"), how == "pushed" and git("branch", "w/t-1", "main")
    if move:
        git(*move.split())
        tip = tip if how == "no reflog" else ""
    got = journal.main(["--root", root, "--event", "accept", "--task", "t-1", "--by", "lead", "--session", "s9", "--note", "ok",
                        "--run", "echo ran> ran.txt", *flags])
    out = capsys.readouterr().out
    log = pathlib.Path(root, "logs", "journal", "s9.jsonl")
    assert (got, log.exists(), os.path.exists(os.path.join(root, "ran.txt"))) == (code, not code, not code) and said in out, out
    if not code:
        line = json.loads(log.read_text(encoding="utf-8"))
        done = [c for c in flags[1].split(",")] if "--done" in flags else None
        assert (line.get("done"), line.get("left"), line.get("head")) == (done, LEFT if "--left" in flags else None, tip or None), line


# expected from: spec 20261230 F23; the dispatch's edges: the owns, else the handoff of the header; present, absent, unreadable
@pytest.mark.parametrize("role, owns, draft, said", [
    ("designer", ["d.md (new)"], "x\nПамять: a\n", "memory line: present"),
    ("designer", ["d.md"], "x Память: a\n", "memory line: absent in d.md"),
    ("designer", None, "Память: a\n", "memory line: present"),
    ("designer", ["t.md"], "x\n", "memory line: present"),  # in the worktree of the task
    ("designer", ["gone.md"], "Память: a\n", "memory line: not judged: unread: gone.md"),
    ("builder", ["d.md"], "x\n", "")])
def test_return_of_a_designer_says_the_memory_line(tmp_path, capsys, monkeypatch, role, owns, draft, said):
    import journal
    heads = tmp_path / "logs" / "journal" / "headers"
    heads.mkdir(parents=True)
    (heads / "t-1.txt").write_text("handoff: d.md (new)\n", encoding="utf-8")
    (tmp_path / "d.md").write_text(draft, encoding="utf-8")
    (tmp_path / "tree").mkdir()
    (tmp_path / "tree" / "t.md").write_text("Память: a\n", encoding="utf-8")
    monkeypatch.setattr(journal, "task_tree", lambda root, task: str(tmp_path / "tree"))
    lines = [{"event": "prepare", "role": role, "owns": owns}, {"event": "dispatch", "note": "role:%s x" % role}]
    (heads.parent / "s1.jsonl").write_text("".join(json.dumps({"ts": "2000-01-01T00:00:00Z", "task": "t-1", **o}) + "\n" for o in lines))
    assert journal.main(["--root", str(tmp_path), "--session", "s1", "--event", "return", "--task", "t-1", "--note", "n"]) == 0
    got = [x for x in capsys.readouterr().out.splitlines() if x.startswith("memory line:")]
    assert len(got) == bool(said) and all(x.startswith(said) for x in got), got
