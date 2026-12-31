# card: C1-5
"""The ask_line hook by one table of payloads. expected from: the edges of dispatch t-11704QAK (retro sweep 30.12.2026, F9)."""
import json
import os
import shutil
import subprocess
import sys

import pytest

FORGE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
HOOK = os.path.join(FORGE, "hooks", "ask_line.py")
WRAP, ASK = "mcp__ccd_turn__wrap_up", "AskUserQuestion"
LONG = "a" * 39 + " " + "b" * 40  # joined: exactly 80 characters


def scratch(root):
    """A scratch repository with its own journal.py, never the real journal."""
    for part in ("tools", "hooks"):
        shutil.copytree(os.path.join(FORGE, part), root / "forge" / part, ignore=shutil.ignore_patterns("__pycache__"))


def two(first, second):
    return {"questions": [{"question": first}, {"question": second}]}


# (tool, tool_input, extra payload keys, slugs written, told substring or None for silence)
ROWS = [
    (WRAP, {"ask": "Оплатить счёт на 5000р от подрядчика сегодня или завтра?"}, {}, ["оплатить-счёт-на-от-подрядчика-сегодня"],
     "ask_owner written: q:оплатить"),
    (ASK, two("Is the well-known branch - ready?", "5000?"), {}, ["is-the-well-known-branch-ready", "question"], "written: q:question"),
    (WRAP, {"ask": "Merge it?"}, {"agent_id": "ab12"}, [], None),
    (WRAP, {}, {}, [], None),
    (WRAP, {"ask": "Merge it?"}, {}, [], '--event ask_owner --session s-1 --by <lead or architect> --note="q:merge-it"'),
    (WRAP, {"ask": " \n" + chr(0x200B)}, {}, [], None),
    (ASK, two("Merge it?", None), {}, [], "form not known"),
    (ASK, two(LONG, LONG + "b"), {}, [LONG.replace(" ", "-"), "a" * 39], "written"),
    (WRAP, {"ask": "Merge it?"}, {"session_id": None}, [], "--session <your session id>"),
    ("Bash", {"ask": "Merge it?"}, {}, [], None),
    (WRAP, {"ask": "Merge it?"}, {"session_id": ["s-1"]}, [], "--session <your session id>"),  # not judged: not "closed"
    # expected from: verdict 20261230-n3-ask-line-review.md F1: no address, path, key=value or file name in a public slug
    (WRAP, {"ask": "Write ivan.petrov@example.com about C:\\Users\\ivan\\plan, a/b, key=word, key:word, .env, my_file or notes.md now."}, {},
     ["write-about-or-now"], "written"),
]


@pytest.mark.parametrize("tool,ti,extra,slugs,told", ROWS)
def test_payload_table(tmp_path, tool, ti, extra, slugs, told):
    if slugs:
        scratch(tmp_path)
    payload = {"session_id": "s-1", "tool_name": tool, "tool_input": ti, **extra}
    r = subprocess.run([sys.executable, "-B", HOOK, "--root", str(tmp_path)], input=json.dumps(payload).encode(), capture_output=True)
    f = tmp_path / "logs" / "journal" / "s-1.jsonl"
    got = [json.loads(x) for x in f.read_text(encoding="utf-8").splitlines()] if f.exists() else []
    assert r.returncode == 0
    assert [(x["event"], x["by"], x["note"]) for x in got] == [("ask_owner", "hook", "q:%s written by the hook, tool %s" % (s, tool)) for s in slugs]
    if told is None:
        assert r.stdout == b""
    else:
        assert told in json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]


@pytest.mark.parametrize("last,lines", [("session_spend", 0), ("decision", 1)])
def test_a_closed_session_stays_closed(tmp_path, last, lines):
    """expected from: verdict 20261230-n3-ask-line-review.md F2; a budget hook's mark after session_end is no work, a later line is."""
    scratch(tmp_path)
    f = tmp_path / "logs" / "journal" / "s-1.jsonl"
    f.parent.mkdir(parents=True)
    f.write_text("".join(json.dumps({"ts": "2026-12-30T10:00:0%dZ" % n, "event": e, "by": "lead", "note": "x", "task": ""}) + "\n"
                         for n, e in enumerate(("session_end", last))), encoding="utf-8")
    payload = {"session_id": "s-1", "tool_name": WRAP, "tool_input": {"ask": "Merge it?"}}
    r = subprocess.run([sys.executable, "-B", HOOK, "--root", str(tmp_path)], input=json.dumps(payload).encode(), capture_output=True)
    told = json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]
    assert len(f.read_text(encoding="utf-8").splitlines()) == 2 + lines
    assert told.startswith("ask_owner written: q:merge-it" if lines else "ask_owner line NOT written: the session is closed")
    assert lines or "if it goes on with new work, write it yourself" in told and "--session s-1" in told


def test_a_broken_neighbour_hook_ends_no_call(tmp_path):  # expected from: the same verdict, F6: exit 0 always
    shutil.copytree(os.path.join(FORGE, "hooks"), tmp_path / "hooks", ignore=shutil.ignore_patterns("__pycache__"))
    (tmp_path / "hooks" / "dispatch_line.py").write_text("def (", encoding="utf-8")
    payload = {"session_id": "s-1", "tool_name": WRAP, "tool_input": {"ask": "Merge it?"}}
    r = subprocess.run([sys.executable, "-B", str(tmp_path / "hooks" / "ask_line.py"), "--root", str(tmp_path)],
                       input=json.dumps(payload).encode(), capture_output=True)
    assert r.returncode == 0 and b"own error" in r.stderr


def test_unreadable_input_is_told():
    r = subprocess.run([sys.executable, "-B", HOOK], input=b"not json", capture_output=True)
    assert r.returncode == 0 and "not JSON" in json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]
