# card: C1-5
"""Edge table of the dispatch_line hook. expected from: the dispatch's edges list; the agentId shapes are measured on a
real async Agent launch result of the harness (toolUseResult key and the text `agentId: <hex>`)."""
import importlib.util
import json
import os
import shutil
import subprocess
import sys
from unittest.mock import Mock

import pytest

FORGE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
HOOK = os.path.join(FORGE, "hooks", "dispatch_line.py")
TEXT = [{"type": "text", "text": "Async agent launched successfully.\nagentId: a8f05955ffdf6c1da (internal ID)"}]


def pay(desc, resp, **kw):
    p = {"session_id": "s-1", "tool_name": "Agent", "tool_input": {"description": desc}, "tool_response": resp}
    return {**p, **kw}


def launch(root, data, prepared=True, task="t-2109"):
    os.makedirs(root / "forge" / "tools", exist_ok=True)
    for tool in ("journal.py", "words.py"):  # journal.py late-imports words.py for its refusal text (L-464WAS)
        shutil.copy(os.path.join(FORGE, "tools", tool), root / "forge" / "tools")
    if prepared:  # a launch names a prepared id; laid down in the tool's line form, in a session file of its own
        os.makedirs(root / "logs" / "journal")
        (root / "logs" / "journal" / "prep.jsonl").write_text(json.dumps(
            {"ts": "2026-11-25T10:00:00Z", "task": task, "event": "prepare", "by": "lead", "note": "n"}) + "\n")
    return subprocess.run([sys.executable, "-B", HOOK, "--root", str(root)], input=data.encode(), capture_output=True)


def journal_lines(root):
    f = root / "logs" / "journal" / "s-1.jsonl"
    return [json.loads(x) for x in f.read_text().splitlines()] if f.exists() else []


def dispatch_roles():
    """The role table is dispatch.py's (F2: one copy); read by path so the test does not touch sys.path."""
    spec = importlib.util.spec_from_file_location("dispatch_for_test", os.path.join(FORGE, "tools", "dispatch.py"))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return tuple(mod.ROLES)


QUOTE = {"content": [{"type": "text", "text": "report quoting agentId: deadbeef of another"}]}
QUOTE2 = {"content": [{"type": "text", "text": "Completed report\nagentId: deadbeef (internal ID of another worker)"}]}
# (desc, resp, extra payload keys, outcome): ("line", journal note) | ("told", reason) | ("silent", None)
EDGES = [
    ("builder: wl-8 t-2109 hook", {"agentId": "ab12"}, {}, ("line", "role:builder handle:ab12")),
    ("critic: reviewed:abc1234 t-2109 node: wl-8 replaces:ab34", {"content": TEXT}, {},
     ("line", "role:critic handle:a8f05955ffdf6c1da node: wl-8 reviewed:abc1234 replaces:ab34")),
    # F2: one role of the single table shows the coupling to dispatch.py
    ("%s: t-2109 x" % dispatch_roles()[-1], {"agentId": "ab12"}, {}, ("line", "role:%s handle:ab12" % dispatch_roles()[-1])),
    # F6: a synchronous report quoting another id is no handle; the launch text has it anchored
    ("builder: t-2109 x", {"agentId": "", **QUOTE}, {}, ("told", "no agent id")),
    ("builder: t-2109 x", QUOTE2, {}, ("told", "no agent id")),
    # G2: a dict handle that is not all hex is no handle (a newline or a space would add a journal token)
    ("builder: t-2109 x", {"agentId": "a1\nevent"}, {}, ("told", "no agent id")),
    ("builder: t-2109 x", {"agentId": "x node: evil"}, {}, ("told", "no agent id")),
    ("builder: no id here", {"agentId": "ab12"}, {}, ("told", "no task id in description")),
    ("builder: run_t-2109 x", {"agentId": "ab12"}, {}, ("line", "role:builder handle:ab12")),  # t-2133 N6: the issuer's id boundary
    # F6 (the Lead's ruling): a letter after the id is no id (t-2109KQ is a typo, not t-2109; t-2109KQZW not t-2109KQZ)
    ("builder: t-2109KQ x", {"agentId": "ab12"}, {}, ("told", "no task id in description")),
    ("builder: t-2109KQZW x", {"agentId": "ab12"}, {}, ("told", "no task id in description")),
    ("critic re-review t-2105", {"agentId": "ab12"}, {}, ("told", "role None")),
    ("lead: t-2109 x", {"agentId": "ab12"}, {}, ("told", "role 'lead'")),
    ("scout: t-2109 x", {"status": "done"}, {}, ("told", "no agent id")),
    ("builder: t-2109 x", {"agentId": "ab12"}, {"tool_name": "SendMessage"}, ("silent", None)),
    ("builder: t-2109 x", {"agentId": "ab12"}, {"agent_id": "abcd"}, ("silent", None)),
]


@pytest.mark.parametrize("desc,resp,extra,outcome", EDGES)
def test_edge_table(tmp_path, desc, resp, extra, outcome):
    """F1: stderr is not seen by the model on exit 0; a no-line case is said as additionalContext JSON on stdout (as budget.py)."""
    kind, want = outcome
    r = launch(tmp_path, json.dumps(pay(desc, resp, **extra)))
    assert r.returncode == 0
    got = [(x["event"], x["task"], x["by"], x["note"]) for x in journal_lines(tmp_path)]
    assert got == ([("dispatch", "t-2109", "hook", want)] if kind == "line" else [])
    if kind == "told":
        out = json.loads(r.stdout)["hookSpecificOutput"]
        assert out["hookEventName"] == "PostToolUse"
        assert "dispatch line NOT written" in out["additionalContext"] and want in out["additionalContext"]
        assert '--by <lead or architect> --note="role:<role> ...' in out["additionalContext"]  # expected from: draft L-463WAS N4 (ruling R4)
        assert want in r.stderr.decode()
    elif kind == "silent":
        assert r.stdout == r.stderr == b""
    else:
        assert r.stdout == b""


def typed(desc, st):
    p = pay(desc, {"agentId": "ab12"})
    p["tool_input"]["subagent_type"] = st
    return json.dumps(p)


@pytest.mark.parametrize("st", ["web-fetch", "Explore", "general-purpose", "no-such-type"])
def test_non_forge_agent_type_is_silent(tmp_path, st):
    """L-75: a tool-like agent has no task id; the hook prints nothing and writes nothing."""
    r = launch(tmp_path, typed("fetch the page", st), prepared=False)
    assert r.returncode == 0 and r.stdout == r.stderr == b"" and not (tmp_path / "logs").exists()


@pytest.mark.parametrize("desc,prompt,n,told", [("scout: t-2109 x", "task: t-2109\nrole: scout", 1, False), ("scout: no id", "task: t-2109", 0, True),
                                                ("fetch: t-2109 x", "task: t-2109", 0, False), ("scout: spot check of t-2109 claim", "Fetch the page", 0, False)])
def test_role_word_makes_a_worker(tmp_path, desc, prompt, n, told):  # retro e2b4c431: a scout started as general-purpose left no line
    p = json.loads(typed(desc, "general-purpose"))
    p["tool_input"]["prompt"] = prompt
    r = launch(tmp_path, json.dumps(p))
    assert [x["note"] for x in journal_lines(tmp_path)] == ["role:scout handle:ab12"] * n
    assert (b"NOT written" in r.stdout) == told and (told or r.stdout == b"")


def test_forge_role_type_without_task_id_warns(tmp_path):
    r = launch(tmp_path, typed("builder: no id here", "builder"), prepared=False)
    assert "dispatch line NOT written" in json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]


def test_forge_role_type_with_task_id_writes(tmp_path):
    assert launch(tmp_path, typed("builder: t-2109 x", "builder")).returncode == 0
    assert [x["note"] for x in journal_lines(tmp_path)] == ["role:builder handle:ab12"]


def test_agents_folder_absent_falls_back_to_warn(tmp_path):
    """Hook copied under a root with no .claude/agents: the type cannot be judged, so today's warning stays."""
    shutil.copytree(os.path.join(FORGE, "hooks"), tmp_path / "forge" / "hooks", ignore=shutil.ignore_patterns("__pycache__"))
    r = subprocess.run([sys.executable, "-B", str(tmp_path / "forge" / "hooks" / "dispatch_line.py"), "--root", str(tmp_path)],
                       input=typed("fetch the page", "web-fetch").encode(), capture_output=True)
    assert r.returncode == 0 and "no task id" in json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]


def test_unloadable_role_table_is_said_not_raised(tmp_path):
    """G1: a broken dispatch.py (a SyntaxError mid-edit) must not kill the hook before its guard: exit 0, a note."""
    forge = tmp_path / "forge"
    shutil.copytree(os.path.join(FORGE, "hooks"), forge / "hooks", ignore=shutil.ignore_patterns("__pycache__"))
    (forge / "tools").mkdir()
    (forge / "tools" / "dispatch.py").write_text("def (")
    r = subprocess.run([sys.executable, "-B", str(forge / "hooks" / "dispatch_line.py"), "--root", str(tmp_path)],
                       input=json.dumps(pay("builder: t-2109 x", {"agentId": "ab12"})).encode(), capture_output=True)
    out = json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]
    assert r.returncode == 0 and "Traceback" not in r.stderr.decode()
    assert "dispatch line NOT written" in out and "role table" in out


def test_journal_refusal_is_said_to_the_lead(tmp_path):
    """F1: no journal.py under the root -> journal not written; the Lead is told."""
    r = subprocess.run([sys.executable, "-B", HOOK, "--root", str(tmp_path)],
                       input=json.dumps(pay("builder: t-2109 x", {"agentId": "ab12"})).encode(), capture_output=True)
    assert "journal.py refused" in json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]


def test_no_session_id_gives_no_line(tmp_path):
    r = launch(tmp_path, json.dumps(pay("builder: t-1 x", {"agentId": "ab"}, session_id=None)), prepared=False)
    assert r.returncode == 0 and "no session id" in r.stderr.decode() and not (tmp_path / "logs").exists()
    ctx = json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]  # t-2133 N5: told as itself, with its own door
    assert "no session id" in ctx and "journal.py --event dispatch --task t-1 --session" in ctx and "not prepared" not in ctx


def test_unreadable_input_is_said(tmp_path):
    r = launch(tmp_path, "not json", prepared=False)
    assert r.returncode == 0 and "not JSON" in r.stderr.decode() and not (tmp_path / "logs").exists()
    assert "NOT written" in json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]


def test_unprepared_id_is_told_with_its_door(tmp_path):
    """t-2133 F3: the Lead sees only additionalContext; a refused launch line names the cause and the door that works."""
    r = launch(tmp_path, json.dumps(pay("builder: t-2109 x", {"agentId": "ab12"})), prepared=False)
    ctx = json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]
    assert r.returncode == 0 and "dispatch.py new" in ctx and not journal_lines(tmp_path)
    assert "journal.py refused the line for t-2109: t-2109 is not prepared: prepare it first" in ctx and 'note="role:builder handle:ab12"' in ctx  # L-50: its own cause, no guess; L-463WAS Q5 door


def test_busy_journal_door_is_the_command(tmp_path, monkeypatch, capsys):  # expected from: fix round spec D
    spec = importlib.util.spec_from_file_location("dl_busy", HOOK)
    dl = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(dl)
    monkeypatch.setattr(dl.HIO, "journal", lambda *a: "journal busy: x held")
    dl.body(pay("builder: t-2109 x", {"agentId": "ab12"}), "", str(tmp_path))
    out = json.loads(capsys.readouterr().out)["hookSpecificOutput"]["additionalContext"]
    assert out.endswith('python -B forge/tools/journal.py --event dispatch --task t-2109 --session s-1 --by <lead or architect> --note="role:builder handle:ab12"')


def test_task_is_the_issuers_id_pattern():  # t-2133 N6, G1: a copy, not an import; pinned equal to journal.TID
    mods = []
    for name, path in (("dl_for_test", HOOK), ("journal_for_test", os.path.join(FORGE, "tools", "journal.py"))):
        spec = importlib.util.spec_from_file_location(name, path)
        mods.append(importlib.util.module_from_spec(spec))
        spec.loader.exec_module(mods[-1])
    assert mods[0].TASK.pattern == mods[1].TID.pattern


def test_a_tagged_id_launches(tmp_path):  # draft N5: the hook reads t-<n><tag> whole and writes the line with that task
    r = launch(tmp_path, json.dumps(pay("builder: t-2109KQZ x", {"agentId": "ab12"})), task="t-2109KQZ")
    assert r.returncode == 0 and [x["task"] for x in journal_lines(tmp_path)] == ["t-2109KQZ"]




# expected from: L-464WAS (dispatch.py new names every form problem of one call at once, one line each)
def test_new_refusal_and_missing_values_name_both(tmp_path, capsys):
    sys.path.insert(0, os.path.join(FORGE, "tools"))
    import dispatch
    from test_token_tools import keyed
    keyed(tmp_path)
    a = dict(role="nobody", task="a\nb", non_goals=None, handoff=None, edges=None, dod="x\ny", siblings=None, test=None, worktree_base=None, given=[], owns=[], session="s1", root=str(tmp_path))
    got = dispatch.refusal_text(dispatch.form_problems(type("A", (), a)))
    assert got.startswith("3 problems in one call") and [w in got for w in ("unknown role", "--task holds a newline", "--dod holds a newline")] == [True] * 3
    assert dispatch.check("task: t-1\nrole: builder\ngiven:\nowns:\nnon-goals: n\nhandoff: h\nedges: e\nDoD:\nsiblings: s\n", str(tmp_path), []) == 1
    out = capsys.readouterr().out
    assert "missing: owns" in out and "missing: DoD" in out
    # check: an unknown role is named beside the missing parts, exit 2
    assert dispatch.check("task: t-1\nrole: nobody\n", str(tmp_path), []) == 2 and "missing: owns" in capsys.readouterr().out


# expected from: L-634EVD; COORDINATOR.md, Journal: a repeat dispatch on an open task is legal
# only as a critic entry, a retry after a reject, or a replacement naming its handle
B, C = ("dispatch", "role:builder handle:a"), ("dispatch", "role:critic handle:c")


@pytest.mark.parametrize("prior,desc,hint", [
    ([B], "builder: t-2109 x", True), ([B, C], "builder: t-2109 x", True), ([("dispatch", "role:designer")], "builder: t-2109 x", True),
    ([], "builder: t-2109 x", False), ([C], "builder: t-2109 x", False), ([B], "critic: t-2109 x", False),
    ([B, ("reject", "n")], "builder: t-2109 x", False), ([B, ("escalated", "designer: n")], "builder: t-2109 x", False),
    ([B], "builder: t-2109 replaces:a", False), ([B, ("return", "n")], "builder: t-2109 x", True),
    ([("dispatch", "role:builder handle:ab12 node: x")], "builder: t-2109 x", False)])  # t-10925EVD G1: one launch written twice
def test_a_repeat_dispatch_is_written_and_hinted(tmp_path, prior, desc, hint):
    old = tmp_path / "logs" / "journal" / "o.jsonl"
    old.parent.mkdir(parents=True)
    rows = prior + [("prepare", "n")]
    old.write_text("".join(json.dumps({"ts": "2000-01-01T00:00:0%dZ" % i, "task": "t-2109", "event": e, "note": n}) + "\n" for i, (e, n) in enumerate(rows)))
    r = launch(tmp_path, json.dumps(pay(desc, {"agentId": "ab12"})), prepared=False)
    wrote = [x for x in journal_lines(tmp_path) if x["note"].startswith("role:%s handle:ab12" % desc[:desc.index(":")]) and "node" not in x["note"]]
    assert (r.returncode, len(wrote), b"repeat dispatch: t-2109" in r.stdout, b"NOT written" in r.stdout) == (0, 1, hint, False), r.stderr


def called(root, capsys, args):
    import dispatch
    return dispatch.main(["--root", str(root), *args]), capsys.readouterr().out  # left to right: the run, then what it printed


def issue(root, capsys, *more):
    from test_token_tools import BASE, seeded  # puts forge/tools on sys.path
    (root / "logs/journal/seed.jsonl").exists() or seeded(root)
    return called(root, capsys, BASE + ["--owns", "x (new)", *more])


# expected from: dispatch t-10996AQF edges A1, A4, A5, A8 and A7's limit (64 characters is still a task word)
def test_header_is_stored_and_reprinted(tmp_path, capsys, monkeypatch):
    shutil.copy(os.path.join(FORGE, os.pardir, ".gitignore"), tmp_path)
    subprocess.run(["git", "-C", str(tmp_path), "init", "-q"], check=True)
    more = ["--edges", "first"]
    for _ in range(2):
        code, out = issue(tmp_path, capsys, *more)
        head = out[:out.index("\n", out.index("\nduties: ") + 1) + 1]
        task = head.split()[1]
        assert code == 0 and (tmp_path / "logs/journal/headers" / (task + ".txt")).read_bytes() == head.encode()
        more = ["--edges", "second", "--task", task]
    import journal
    monkeypatch.setattr(journal, "LOCK_WAIT_S", 0)
    fd = journal.take_lock(str(tmp_path / "logs/journal/.lock"))
    before = {f: f.read_bytes() for f in tmp_path.rglob("*") if f.is_file() and f.name != ".lock"}
    assert called(tmp_path, capsys, ["header", task]) == (0, head) and "edges: e; second\n" in head
    assert before == {f: f.read_bytes() for f in tmp_path.rglob("*") if f.is_file() and f.name != ".lock"} and called(tmp_path, capsys, ["header", "a" * 64])[0] == 1
    journal.release_lock(fd)
    r = subprocess.run(["git", "-C", str(tmp_path), "status", "--porcelain", "-uall"], capture_output=True, text=True, check=True)
    assert "seed.jsonl" in r.stdout and "headers/" not in r.stdout


# expected from: edges A2 (the store never fails new), A3 (a refused new stores nothing), A6 (the door); review F4 (overwrite), F5 (path)
@pytest.mark.parametrize("broken,more,code,said,door", [
    ("folder", [], 0, "\nheader not stored: ", True), ("", ["--owns", "nope"], 1, "(not issued: refused)", True), ("replace", [], 0, "\nheader not stored: no\n", True),
    ("replace remove", [], 0, "\nheader not stored: no; an older header of {t} is still stored, do not reprint it\n", False)])
def test_header_store_edges(tmp_path, capsys, monkeypatch, broken, more, code, said, door):
    from test_token_tools import put
    folder, task = tmp_path / "logs/journal/headers", "t-99"
    broken == "folder" and put(tmp_path, "logs/journal/headers", b"x")
    if broken.startswith("replace"):
        more = ["--task", task := issue(tmp_path, capsys)[1].split()[1]]
        [monkeypatch.setattr(os, name, Mock(side_effect=PermissionError("no"))) for name in broken.split()]
    got, out = issue(tmp_path, capsys, *more)
    assert got == code and said.format(t=task) in out and (not door or not list(folder.glob("*.tmp"))) and (broken.startswith("replace") or not folder.is_dir())
    got, out = called(tmp_path, capsys, ["header", task])
    told = "no stored header for %s at %s (" % (task, folder / (task + ".txt")), "new --task %s with the same arguments (it writes one more prepare line)" % task
    assert got == int(door) and (not door or out.count("\n") == 1 and all(x in out for x in told))


# expected from: edge A7 and the cli-args battery (a flag given twice: the verb has none, so a second word; a wildcard: unexpanded or expanded)
@pytest.mark.parametrize("words", [["../s"], ["..\\s"], ["a.b"], [""], ["a" * 65], ['"t-1"'], ["t 1"], ["t-é"], ['{"task": "$x|y"}'], ["*"], ["t-1", "t-2"]])
def test_header_refuses_a_word_that_is_no_task_id(tmp_path, capsys, words):
    import dispatch
    (tmp_path / "logs/journal/headers").mkdir(parents=True), (tmp_path / "logs/journal/s.txt").write_bytes(b"SECRET")
    try:
        code = dispatch.main(["--root", str(tmp_path), "header", *words])
    except SystemExit as exc:  # argparse: a second word
        code = exc.code
    out, err = capsys.readouterr()
    assert code == 2 and "SECRET" not in out and ("is no task id" in out or len(words) == 2 and "unrecognized arguments" in err)
