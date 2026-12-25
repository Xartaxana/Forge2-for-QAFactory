# card: L-130 (C1)
"""The read-only tool server of the other-harness exam; expected values: spec 20261224-codex-exam-adapter part 4, card C1
of part 11, and ruling R2 of the probe folder (the resource methods). Not shown here: that the harness accepts the server."""
import json
import os
import subprocess
import sys
from pathlib import Path

import pytest

SERVER = Path(__file__).resolve().parents[2] / "measure" / "tools" / "tree_tools.py"
sys.path.insert(0, str(SERVER.parent))
import tree_tools  # noqa: E402

OUTSIDE = "outside the project folder"


def link(target, at):
    """A folder link that needs no right: a junction on Windows, a symlink elsewhere."""
    if os.name == "nt":
        import _winapi
        _winapi.CreateJunction(str(target), str(at))
    else:
        os.symlink(target, at, target_is_directory=True)


@pytest.fixture
def tree(tmp_path):
    root, out, sibling = tmp_path / "root", tmp_path / "out", tmp_path / "root-x"
    for folder in (root, out, sibling):
        folder.mkdir()
    (root / "in.txt").write_text("needle inside\n")
    (out / "secret.txt").write_text("needle secret\n")
    (sibling / "s.txt").write_text("needle sibling\n")
    link(out, root / "away")
    return os.path.realpath(root)


def use(root, name, cap=30, **args):
    """(reply text, the logged call) of one tools/call."""
    log = []
    message = {"id": 1, "method": "tools/call", "params": {"name": name, "arguments": args}}
    result = tree_tools.answer(root, message, log.append, cap)["result"]
    return result["content"][0]["text"], log[-1]


@pytest.mark.parametrize("name,args", [
    ("Read", {"file_path": "{up}/out/secret.txt"}),
    ("Read", {"file_path": "../out/secret.txt"}),
    ("Read", {"file_path": "away/secret.txt"}),
    ("Read", {"file_path": "{up}/root-x/s.txt"}),
    ("Read", {"file_path": "NUL"}),
    ("Read", {"file_path": "in.txt:hidden"}),
    ("Read", {"file_path": "Q:/in.txt"}),
    ("Read", {"file_path": "//host/share/in.txt"}),
    ("Glob", {"pattern": "../**"}),
    ("Glob", {"pattern": "{up}/out/*"}),
    ("Grep", {"pattern": "needle", "path": "away"}),
])
def test_outside_is_denied_and_logged(tree, name, args):
    up = os.path.dirname(tree)  # native separators, so that a sibling shares the root as a string
    args = {k: v.replace("{up}/", up + os.sep) for k, v in args.items()}
    text, logged = use(tree, name, **args)
    assert text == OUTSIDE
    assert (logged["event"], logged["ok"], logged["denied"]) == ("call", False, True)


def test_inside_is_read_and_linked_outside_is_never_searched(tree):
    assert use(tree, "Read", file_path=os.path.join(tree, "in.txt"))[0] == "1\tneedle inside"
    alias = tree + "-alias"
    link(tree, alias)
    assert use(os.path.realpath(alias), "Read", file_path=alias + "/in.txt")[0] == "1\tneedle inside"
    assert use(tree, "Grep", pattern="needle")[0] == "in.txt"
    assert use(tree, "Glob", pattern="**/*.txt")[0] == "in.txt"


def test_pathological_pattern_ends_within_the_cap(tree):
    Path(tree, "long.txt").write_text("a" * 40 + "!\n")
    text, logged = use(tree, "Grep", cap=2, pattern="(a+)+$")
    assert "stopped after 2 s" in text and logged["ok"] is False


def test_server_over_a_pipe(tree, tmp_path):
    Path(tree, "empty.txt").write_bytes(b"")
    Path(tree, "raw.txt").write_bytes(b"caf\xff\n")
    log = tmp_path / "calls.jsonl"
    command = [sys.executable, "-B", str(SERVER), "--root", tree, "--log", str(log)]
    calls = [("Read", {"file_path": "empty.txt"}), ("Read", {"file_path": "raw.txt"}), ("Grep", {"pattern": "("}),
             ("Glob", {"pattern": "in.*"})]
    messages = [{"method": "server/discover"}, {"method": "initialize", "params": {"protocolVersion": "2025-06-18"}},
                {"method": "tools/list"}, {"method": "resources/list"}, {"method": "resources/templates/list"},
                {"method": "resources/read", "params": {"uri": "x:y"}}]
    messages += [{"method": "tools/call", "params": {"name": n, "arguments": a}} for n, a in calls]
    lines = [json.dumps(dict(m, jsonrpc="2.0", id=i)) for i, m in enumerate(messages)]
    sent = "\n".join(["not json", '{"jsonrpc":"2.0","method":"notifications/initialized"}'] + lines) + "\n"
    done = subprocess.run(command, input=sent.encode(), capture_output=True, timeout=60)
    assert done.returncode == 0
    bad, *replies = [json.loads(line) for line in done.stdout.splitlines()]
    assert bad["error"]["code"] == -32700 and [r["id"] for r in replies] == list(range(len(messages)))
    assert replies[0]["error"]["code"] == -32601
    assert replies[1]["result"]["protocolVersion"] == "2025-06-18"
    listed = replies[2]["result"]["tools"]
    assert [(t["name"], t["annotations"]["readOnlyHint"]) for t in listed] == [("Read", True), ("Glob", True), ("Grep", True)]
    assert replies[3]["result"] == {"resources": []} and replies[4]["result"] == {"resourceTemplates": []}
    assert "error" in replies[5]
    empty, raw, regex, found = [r["result"] for r in replies[6:]]
    assert "empty" in empty["content"][0]["text"] and "replaced" in raw["content"][0]["text"]
    assert regex["isError"] is True and regex["content"][0]["text"].startswith("error")
    assert found["content"][0]["text"] == "in.txt"
    events = [json.loads(line) for line in log.read_text().splitlines()]
    assert [e["event"] for e in events] == ["start", "listed", "call", "call", "call", "call"]
    assert events[0]["root"] == tree and events[1]["tools"] == ["Read", "Glob", "Grep"]
    again = subprocess.run(command, input=b"", capture_output=True, timeout=60)
    assert again.returncode != 0 and len(log.read_text().splitlines()) == len(events)


@pytest.mark.parametrize("count,cut", [(2000, False), (2001, True)])
def test_read_line_cap(tree, count, cut):
    Path(tree, "n.txt").write_text("x\n" * count)
    shown = use(tree, "Read", file_path="n.txt")[0].split("\n")
    assert len([line for line in shown if "\t" in line]) == 2000
    assert shown[-1].startswith("(cut:") is cut
