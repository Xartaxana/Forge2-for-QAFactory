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
import tree_tools

OUTSIDE = "outside the project folder"


def link(target, at):
    """A folder link that needs no right: a junction on Windows, a symlink elsewhere."""
    if os.name == "nt":
        import _winapi
        _winapi.CreateJunction(str(target), str(at))
    else:
        os.symlink(target, at, target_is_directory=True)


@pytest.fixture(scope="module")
def tree(tmp_path_factory):
    """One world for the module: a test writes files under its own names and no `needle` of its own."""
    base = tmp_path_factory.mktemp("w")
    root, out, sibling = base / "root", base / "out", base / "root-x"
    for folder in (root, out, sibling):
        folder.mkdir()
    (root / "in.txt").write_text("needle inside\n")
    (out / "secret.txt").write_text("needle secret\n")
    (sibling / "s.txt").write_text("needle sibling\n")
    link(out, root / "away")
    return os.path.realpath(root)


def use(root, name, cap=30, child=False, **args):
    """(reply text, the logged call) of one tools/call; the tool runs in this process unless `child`: a start costs time."""
    log = []
    message = {"id": 1, "method": "tools/call", "params": {"name": name, "arguments": args}}
    with pytest.MonkeyPatch.context() as patch:
        if not child:
            patch.setattr(tree_tools, "call", lambda root, name, args, cap: tree_tools.run_tool(root, name, args))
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
    assert use(tree, "Glob", pattern="**/in.*")[0] == "in.txt"


def test_a_file_link_to_outside_is_neither_read_nor_searched(tree):
    try:
        os.symlink(os.path.join(os.path.dirname(tree), "out", "secret.txt"), os.path.join(tree, "leak.txt"))
    except OSError as exc:
        if getattr(exc, "winerror", None) != 1314:
            raise
        pytest.skip("no right to make a file link: %s" % exc)
    assert use(tree, "Read", file_path="leak.txt")[0] == OUTSIDE
    assert use(tree, "Grep", pattern="needle")[0] == "in.txt"  # an error reply does not name the link either
    listed = use(tree, "Glob", pattern="**")[0].split("\n")
    assert "in.txt" in listed and "leak.txt" not in listed


def test_pathological_pattern_ends_within_the_cap(tree):
    Path(tree, "long.txt").write_text("a" * 40 + "!\n")
    text, logged = use(tree, "Grep", cap=1, child=True, pattern="(a+)+$")
    assert "stopped after 1 s" in text and logged["ok"] is False
    assert "stopped after" in use(tree, "Read", cap=0.001, child=True, file_path="in.txt")[0]  # Read is under the same cap


def test_server_over_a_pipe(tree, tmp_path):
    Path(tree, "empty.txt").write_bytes(b"")
    Path(tree, "raw.txt").write_bytes(b"caf\xff\n")
    log = tmp_path / "calls.jsonl"
    alias = tree + "-root-link"
    link(tree, alias)
    command = [sys.executable, "-B", str(SERVER), "--root", alias, "--log", str(log)]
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
    assert replies[0]["result"] == {}
    assert replies[1]["result"]["protocolVersion"] == "2025-06-18"
    listed = replies[2]["result"]["tools"]
    assert [(t["name"], t["annotations"]["readOnlyHint"]) for t in listed] == [("Read", True), ("Glob", True), ("Grep", True)]
    assert listed[2]["inputSchema"]["properties"]["output_mode"]["enum"] == ["files_with_matches", "content", "count"]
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


def put(tree, name, text):
    path = Path(tree, name)
    path.parent.mkdir(exist_ok=True)
    path.write_text(text, encoding="utf-8", newline="")


def wide(total):
    """A line of exactly `total` UTF-8 bytes, mostly two-byte characters."""
    return "\u00e9" * (total // 2) + "a" * (total % 2)


def test_count_caps_at_and_beyond(tree):
    for count, cut in ((2000, False), (2001, True)):
        put(tree, "n.txt", "x\n" * count)
        shown = use(tree, "Read", file_path="n.txt")[0].split("\n")
        assert (len([line for line in shown if "\t" in line]), shown[-1].startswith("(cut:")) == (2000, cut)
    for number in range(1000):
        put(tree, "many/%04d" % number, "")
    assert len(use(tree, "Glob", pattern="*", path="many")[0].split("\n")) == 1000
    put(tree, "many/1000", "")
    shown = use(tree, "Glob", pattern="*", path="many")[0].split("\n")
    assert (len(shown), shown[-1]) == (1001, "(cut: 1000 of 1001 shown, 100000 bytes at most)")
    for count, note in ((250, []), (251, ["(cut: 250 of 251 shown, 100000 bytes at most)"])):
        put(tree, "g250.txt", "hay\n" * count)
        shown = use(tree, "Grep", pattern="hay", path="g250.txt", output_mode="content")[0].split("\n")
        assert shown[250:] == note and len(shown[:250]) == 250


def test_byte_cap_at_and_beyond(tree):
    """100,000 bytes a reply, newlines counted: two rows of 50,000 each fit, one byte more drops the second."""
    for extra, cut in ((0, False), (1, True)):
        line = 50000 - 1 - len("1\t")
        put(tree, "bytes/r.txt", wide(line) + "\n" + wide(line + extra) + "\n")
        text = use(tree, "Read", file_path="bytes/r.txt")[0]
        assert text.split("\n")[2 - cut:] == (["(cut: lines 1-1 of 2 shown)"] if cut else [])
        line = 50000 - 1 - len("bytes/g.txt:1:")
        put(tree, "bytes/g.txt", wide(line) + "\n" + wide(line + extra) + "\n")
        text = use(tree, "Grep", pattern=".", path="bytes/g.txt", output_mode="content")[0]
        assert text.split("\n")[2 - cut:] == (["(cut: 1 of 2 shown, 100000 bytes at most)"] if cut else [])
    names = ["%03d" % number + "x" * 116 for number in range(800)]  # "wide/" + name + newline: 125 bytes, 100,000 in all
    for name in names:
        put(tree, "wide/" + name, "")
    assert use(tree, "Glob", pattern="*", path="wide")[0].split("\n") == ["wide/" + name for name in names]
    os.rename(os.path.join(tree, "wide", names[-1]), os.path.join(tree, "wide", names[-1] + "x"))
    shown = use(tree, "Glob", pattern="*", path="wide")[0].split("\n")
    assert (len(shown), shown[-1]) == (800, "(cut: 799 of 800 shown, 100000 bytes at most)")
    put(tree, "bytes/long.txt", "z" * 200_000 + "\n")
    text = use(tree, "Grep", pattern="z", path="bytes/long.txt", output_mode="content")[0]
    row, note = text.split("\n")
    assert (len(row), note) == (100_000, "(cut: 1 of 1 shown, 100000 bytes at most)")


def test_head_limit_and_context_at_zero_and_below(tree):
    put(tree, "ctx.txt", "a\nhit\nb\n" + "hit\n" * 250)
    for flag in ("-A", "-B", "-C"):
        shown = use(tree, "Grep", pattern="^hit", path="ctx.txt", output_mode="content", head_limit=1, **{flag: 0})[0]
        assert shown.split("\n")[0] == "ctx.txt:2:hit"
    shown = use(tree, "Grep", pattern="hit", path="ctx.txt", output_mode="content", head_limit=0)[0]
    assert len(shown.split("\n")) == 251
    text, logged = use(tree, "Grep", pattern="hit", path="ctx.txt", head_limit=-1)
    refused = ("error: head_limit, -A, -B and -C must be 0 or more", False)
    assert (text, logged["ok"]) == refused
    for flag in ("-A", "-B", "-C"):
        text, logged = use(tree, "Grep", pattern="hit", path="ctx.txt", output_mode="content", **{flag: -1})
        assert (text, logged["ok"]) == refused, flag
