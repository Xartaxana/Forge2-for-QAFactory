# card: C1-5
"""Edge table of the dispatch_line hook (W-210). expected from: the dispatch's edges list; the agentId shapes are measured on a
real async Agent launch result of the harness (toolUseResult key and the text `agentId: <hex>`)."""
import json
import os
import shutil
import subprocess
import sys

import pytest

FORGE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
HOOK = os.path.join(FORGE, "hooks", "dispatch_line.py")
TEXT = [{"type": "text", "text": "Async agent launched successfully.\nagentId: a8f05955ffdf6c1da (internal ID)"}]


def pay(desc, resp, **kw):
    p = {"session_id": "s-1", "tool_name": "Agent", "tool_input": {"description": desc}, "tool_response": resp}
    return {**p, **kw}


def launch(root, data):
    os.makedirs(root / "forge" / "tools", exist_ok=True)
    shutil.copy(os.path.join(FORGE, "tools", "journal.py"), root / "forge" / "tools")
    return subprocess.run([sys.executable, "-B", HOOK, "--root", str(root)], input=data.encode(), capture_output=True)


def journal_lines(root):
    f = root / "logs" / "journal" / "s-1.jsonl"
    return [json.loads(x) for x in f.read_text().splitlines()] if f.exists() else []


@pytest.mark.parametrize("desc,resp,note", [
    ("builder: wl-8 t-2109 hook", {"agentId": "ab12"}, "role:builder handle:ab12"),
    ("critic: reviewed:abc1234 t-2109 node: wl-8 replaces:ab34", {"content": TEXT},
     "role:critic handle:a8f05955ffdf6c1da node: wl-8 reviewed:abc1234 replaces:ab34"),
    # F6: a synchronous report quoting another id mid-text is no handle; the launch text has it at a line start
    ("builder: t-2109 x", {"agentId": "", "content": [{"type": "text", "text": "report quoting agentId: deadbeef of another"}]}, None),
    ("builder: t-2109 x", {"content": [{"type": "text", "text": "Completed report\nagentId: deadbeef (internal ID of another worker)"}]}, None),
])
def test_line_written_or_not(tmp_path, desc, resp, note):
    r = launch(tmp_path, json.dumps(pay(desc, resp)))
    assert r.returncode == 0
    got = [(x["event"], x["task"], x["by"], x["note"]) for x in journal_lines(tmp_path)]
    assert got == ([("dispatch", "t-2109", "lead", note)] if note else [])


@pytest.mark.parametrize("desc,resp,why", [
    ("builder: no id here", {"agentId": "ab12"}, "no task id in description"),
    ("critic re-review t-2105", {"agentId": "ab12"}, "role None"),
    ("lead: t-2109 x", {"agentId": "ab12"}, "role 'lead'"),
    ("scout: t-2109 x", {"status": "done"}, "no agent id"),
])
def test_no_line_is_said_to_the_lead(tmp_path, desc, resp, why):
    """F1: stderr is not seen by the model on exit 0; the additionalContext JSON on stdout is (as budget.py)."""
    r = launch(tmp_path, json.dumps(pay(desc, resp)))
    out = json.loads(r.stdout)["hookSpecificOutput"]
    assert r.returncode == 0 and out["hookEventName"] == "PostToolUse"
    assert "dispatch line NOT written" in out["additionalContext"] and why in out["additionalContext"]
    assert why in r.stderr.decode() and journal_lines(tmp_path) == []


@pytest.mark.parametrize("extra", [{"tool_name": "SendMessage"}, {"agent_id": "abcd"}])
def test_calls_outside_the_leads_launch_are_ignored(tmp_path, extra):
    result = launch(tmp_path, json.dumps(pay("builder: t-2109 x", {"agentId": "ab12"}, **extra)))
    assert result.returncode == 0
    assert result.stdout == result.stderr == b""
    assert journal_lines(tmp_path) == []


def test_journal_refusal_is_said_to_the_lead(tmp_path):
    """F1: no journal.py under the root -> journal not written; the Lead is told."""
    r = subprocess.run([sys.executable, "-B", HOOK, "--root", str(tmp_path)],
                       input=json.dumps(pay("builder: t-2109 x", {"agentId": "ab12"})).encode(), capture_output=True)
    assert "journal.py refused" in json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]


def test_a_role_of_dispatch_py_is_accepted(tmp_path):
    """F2: the role table is dispatch.py's; every role of it gets a line (no second copy to drift)."""
    sys.path.insert(0, os.path.join(FORGE, "tools"))
    import dispatch
    for role in dispatch.ROLES:
        tmp = tmp_path / role
        launch(tmp, json.dumps(pay("%s: t-2109 x" % role, {"agentId": "ab12"})))
        assert [x["note"] for x in journal_lines(tmp)] == ["role:%s handle:ab12" % role]


def test_no_session_id_gives_no_line(tmp_path):
    r = launch(tmp_path, json.dumps(pay("builder: t-1 x", {"agentId": "ab"}, session_id=None)))
    assert r.returncode == 0 and "no session id" in r.stderr.decode() and not (tmp_path / "logs").exists()


def test_unreadable_input_is_said(tmp_path):
    r = launch(tmp_path, "not json")
    assert r.returncode == 0 and "not JSON" in r.stderr.decode() and not (tmp_path / "logs").exists()
    assert "NOT written" in json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]
