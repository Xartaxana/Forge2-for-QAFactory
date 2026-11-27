# card: wl-8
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


@pytest.mark.parametrize("desc,resp,note,err", [
    ("builder: wl-8 t-2109 hook", {"agentId": "ab12"}, "role:builder handle:ab12", ""),
    ("critic: t-2109 reviewed:abc1234 node: wl-8", {"content": TEXT},
     "role:critic handle:a8f05955ffdf6c1da node: wl-8 reviewed:abc1234", ""),
    ("builder: no id here", {"agentId": "ab12"}, None, "no task id in description"),
    ("lead: t-2109 x", {"agentId": "ab12"}, None, "role 'lead'"),
    ("scout: t-2109 x", {"status": "done"}, None, "no agent id"),
])
def test_edges(tmp_path, desc, resp, note, err):
    os.makedirs(tmp_path / "forge" / "tools")
    shutil.copy(os.path.join(FORGE, "tools", "journal.py"), tmp_path / "forge" / "tools")
    r = subprocess.run([sys.executable, "-B", HOOK, "--root", str(tmp_path)], input=json.dumps(pay(desc, resp)).encode(),
                       capture_output=True)
    assert r.returncode == 0 and err in r.stderr.decode()
    f = tmp_path / "logs" / "journal" / "s-1.jsonl"
    lines = [json.loads(x) for x in f.read_text().splitlines()] if f.exists() else []
    if note is None:
        assert lines == []
    else:
        assert [(x["event"], x["task"], x["by"], x["note"]) for x in lines] == [("dispatch", "t-2109", "lead", note)]


def test_no_session_and_bad_input(tmp_path):
    for data, want in ((json.dumps(pay("builder: t-1 x", {"agentId": "ab"}, session_id=None)), "no session id"), ("not json", "not JSON")):
        r = subprocess.run([sys.executable, "-B", HOOK, "--root", str(tmp_path)], input=data.encode(), capture_output=True)
        assert r.returncode == 0 and want in r.stderr.decode() and not (tmp_path / "logs").exists()
