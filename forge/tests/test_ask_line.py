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


def two(first, second):
    return {"questions": [{"question": first}, {"question": second}]}


# (tool, tool_input, extra payload keys, slugs written, told substring or None for silence)
ROWS = [
    (WRAP, {"ask": "Оплатить счёт на 5000р от подрядчика сегодня или завтра?"}, {}, ["оплатить-счёт-на-от-подрядчика-сегодня"],
     "ask_owner written: q:оплатить"),
    (ASK, two("Is the well-known branch - ready?", "5000?"), {}, ["is-the-well-known-branch-ready", "question"], "written: q:question"),
    (WRAP, {"ask": "Merge it?"}, {"agent_id": "ab12"}, [], None),
    (WRAP, {}, {}, [], None),
    (WRAP, {"ask": "Merge it?"}, {"journal": False}, [], '--event ask_owner --session s-1 --by lead --note="q:merge-it"'),
    (WRAP, {"ask": " \n" + chr(0x200B)}, {}, [], None),
    (ASK, {"questions": []}, {}, [], "form not known"),
    (ASK, two("Merge it?", None), {}, [], "form not known"),
    (ASK, two(LONG, LONG + "b"), {}, [LONG.replace(" ", "-"), "a" * 39], "written"),
    (WRAP, {"ask": "Merge it?"}, {"session_id": None}, [], "--session <your session id>"),
    ("Bash", {"ask": "Merge it?"}, {}, [], None),
]


@pytest.mark.parametrize("tool,ti,extra,slugs,told", ROWS)
def test_payload_table(tmp_path, tool, ti, extra, slugs, told):
    if extra.get("journal", True):  # a scratch repository with its own journal.py, never the real journal
        for part in ("tools", "hooks"):
            shutil.copytree(os.path.join(FORGE, part), tmp_path / "forge" / part, ignore=shutil.ignore_patterns("__pycache__"))
    payload = {"session_id": "s-1", "tool_name": tool, "tool_input": ti, **extra}
    r = subprocess.run([sys.executable, "-B", HOOK, "--root", str(tmp_path)], input=json.dumps(payload).encode(), capture_output=True)
    f = tmp_path / "logs" / "journal" / "s-1.jsonl"
    got = [json.loads(x) for x in f.read_text(encoding="utf-8").splitlines()] if f.exists() else []
    assert r.returncode == 0
    assert [(x["event"], x["note"]) for x in got] == [("ask_owner", "q:%s written by the hook, tool %s" % (s, tool)) for s in slugs]
    if told is None:
        assert r.stdout == b""
    else:
        assert told in json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]


def test_unreadable_input_is_told():
    r = subprocess.run([sys.executable, "-B", HOOK], input=b"not json", capture_output=True)
    assert r.returncode == 0 and "not JSON" in json.loads(r.stdout)["hookSpecificOutput"]["additionalContext"]
