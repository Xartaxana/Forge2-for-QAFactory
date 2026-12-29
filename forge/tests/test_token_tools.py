# card: C1-4
"""Tool tests of card C1-4 (journal, dispatch, trim, snapshot). Every run goes through --root <tmp_path>."""
import argparse
import calendar
import json
import os
import pathlib
import re
import subprocess
import sys
import time

import helpers
import test_hooks
import pytest

T = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools")
NAMES = ("task", "role", "caps", "given", "owns", "non-goals", "handoff", "edges", "DoD", "siblings", "test", "carry",
         "duties")  # B15 carry, B18 (f) duties
sys.path.insert(0, T)
from dispatch import DUTIES  # noqa: E402 -- the card's exact duties text, not retyped


def run(tool, args, root, stdin=b"", env=None, cwd=None):
    e = {k: v for k, v in os.environ.items() if k != "FORGE_SESSION"}
    e.update(env or {})
    r = subprocess.run([sys.executable, "-B", os.path.join(T, tool), "--root", str(root)] + args, input=stdin,
                       capture_output=True, env=e, timeout=60, cwd=cwd)
    return r.returncode, (r.stdout + r.stderr).decode("utf-8", "replace").replace("\r\n", "\n")


def gitted(root):
    """L-526LOQ: accept runs the secret scan, fail-closed outside a git repository; a repository with no branch w/<task> is 'no scan'."""
    if os.path.isdir(str(root)) and not os.path.exists(os.path.join(str(root), ".git")):
        subprocess.run(["git", "init", "-q", str(root)], check=True, capture_output=True)
    # a root that has a branch w/<task> gets the scanner run, which reads the pattern table under the root (absent: 'cannot judge')
    if os.path.isdir(str(root)):
        for rel, text in [*helpers.data_file().items(), ("bakery/s.yaml", helpers.SECRET_TABLE)]:
            path = pathlib.Path(str(root), rel)
            if not path.exists():
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text(text, encoding="utf-8")


def jw(root, event, note, task="t-1", session="s1", by="lead", more=()):
    if event == "accept":
        gitted(root)
    return run("journal.py", ["--event", event, "--note", note, "--session", session] + (["--task", task] if task else [])
               + (["--by", by] if by else []) + list(more), root)


# expected from: the accounting spec, N3 test 1 and the reading rule: a session_end and a session_spend hold the cumulative count
# by role and model (hand count); with no transcript the key is absent and nothing is said
def test_journal_session_tokens(tmp_path):
    cfg, logs = tmp_path / "cfg" / "projects" / "p", tmp_path / "logs" / "journal" / "s1.jsonl"

    def turn(ident, **more):
        return json.dumps({"timestamp": "2026-12-16T10:00:00Z", "type": "assistant", "message": {
            "role": "assistant", "id": ident, "model": "m-1", "content": [], "usage": {"output_tokens": 7}}, **more}) + "\n"

    def close(event):
        code, out = run("journal.py", ["--event", event, "--note", "n", "--by", "lead", "--session", "s1"], tmp_path,
                        env={"CLAUDE_CONFIG_DIR": str(tmp_path / "cfg")})
        assert code == 0 and "tokens not counted" not in out
        return json.loads(logs.read_text().splitlines()[-1]).get("tokens")

    def count(n):
        return {"requests": n, "in": 0, "out": 7 * n, "cache_read": 0, "cache_write_5m": 0, "cache_write_1h": 0}

    keyed(tmp_path)
    assert close("session_end") is None
    put(cfg, "s1.jsonl", turn("a").encode())
    brief = {"timestamp": "2026-12-16T10:00:00Z", "type": "user", "message": {"role": "user", "content": "role: scout"}}
    put(cfg, "s1/subagents/agent-x.jsonl", (json.dumps(brief) + "\n" + turn("b")).encode())
    assert close("session_end") == {"coordinator/m-1": count(1), "scout/m-1": count(1)}
    put(cfg, "s1.jsonl", (turn("a") + turn("c")).encode())
    assert close("session_spend") == close("session_end") == {"coordinator/m-1": count(2), "scout/m-1": count(1)}


# expected from: dispatch t-11481ZSB, edges 1-5: only a true key lets a token count into a journal line; the line stands without
# it, a key that cannot be read is said once, and the screen keeps the spend
@pytest.mark.parametrize("data,kept,said", [({"journal_tokens": True}, True, False), ({"journal_tokens": False}, False, False),
                                            ({}, False, True), ({"journal_tokens": "yes"}, False, True), ("{", False, True)])
def test_journal_tokens_key(tmp_path, monkeypatch, data, kept, said):
    def lay(root):
        doc = json.loads(helpers.data_file()["forge/project/project.json"])
        del doc["journal_tokens"]
        text = data if isinstance(data, str) else json.dumps({**doc, **data})
        put(pathlib.Path(root), "forge/project/project.json", text.encode())

    lay(tmp_path)
    turn = {"timestamp": "2026-12-16T10:00:00Z", "type": "assistant", "message": {"role": "assistant", "id": "a", "model": "m-1", "content": [], "usage": {"output_tokens": 7}}}
    put(tmp_path, "cfg/projects/p/s1.jsonl", json.dumps(turn).encode())
    for event in ("session_end", "session_spend"):
        code, out = run("journal.py", ["--event", event, "--note", "n", "--by", "lead", "--session", "s1"], tmp_path,
                        env={"CLAUDE_CONFIG_DIR": str(tmp_path / "cfg")})
        line = json.loads((tmp_path / "logs" / "journal" / "s1.jsonl").read_text().splitlines()[-1])
        assert code == 0 and line["event"] == event and ("tokens" in line) == kept and ("key journal_tokens not read" in out) == said
    monkeypatch.setenv("CLAUDE_CODE_REMOTE", "true")
    for ctx, event, stop in ((260000, "cap_warning", 250000), (400000, "cut", 400000)):
        root, tp = test_hooks.fx(tmp_path / event, ctx)
        test_hooks.step_of(root, "spend_step", 1000)
        lay(root)
        out = test_hooks.call(root, tp)
        notes = {e["event"]: e["note"] for e in test_hooks.events(root)}
        note = "role:builder tokens %d of %d" % (ctx, stop)
        assert notes[event] == note + (" spend %d" % (ctx + 1000) if kept else "") and "spend %d" % (ctx + 1000) in str(out)
        assert ("session_spend" in notes) == kept and "session_model" in notes and ("key journal_tokens not read" in str(out)) == said


def _tag(session):
    import journal
    return journal.tag_of(session)


TAG1, TAGK = _tag("s1"), _tag("k")  # BASE's session is s1; the odd-files rows issue as k


# the invented project's keys as the dispatch tests need them; the rest is helpers.data_file's
BAKERY = {"code": [*({"path": p, "uses": ["ratchet", "mechanism"]} for p in ("forge/tools", "forge/hooks")), *({"path": p, "uses": ["ratchet"]} for p in ("bakery", "runs/tools")),
                   {"path": "runs/tests", "uses": ["tests"]}, {"path": "runs", "uses": ["suppress"]}],
          "carry_ledgers": "forge/specs/recon/carry", "chat_language": "ru"}


def keyed(root, **changes):
    """Lay the project data file dispatch.py reads its names from."""
    for rel, text in helpers.data_file(**{**BAKERY, **changes}).items():
        put(pathlib.Path(str(root)), rel, text.encode())


def seeded(root):
    """A journal that holds an issued line, so the next issue is no first issue (t-8 is the largest id)."""
    put(root, "logs/journal/seed.jsonl", b'{"ts": "2026-11-25T10:00:00Z", "task": "t-8", "event": "reject", "note": "n", "issued": true}\n')
    keyed(root)


def put(root, rel, data):
    """Write bytes to root/rel; data None makes a folder of that name."""
    p = root / rel
    if data is None:
        p.mkdir(parents=True)
    else:
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_bytes(data)


# expected from: card C1-4 and card B2 (the note cap, the closed event list, the session id) and B7, B9 (session_end,
# refuse, ask_owner); an ASCII-only session id is B2's pattern; a note with a newline is one line in the file
@pytest.mark.parametrize("event,note,task,session,code,word", [
    ("dispatch", "ok", "t-1", "s1", 2, "not prepared"),  # B14 D-4: a launch names a prepared id (the flow test writes it)
    ("accept", "x" * 300, "t-1", "s1", 0, ""),
    ("accept", "x" * 301, "t-1", "s1", 2, "301"),
    ("accept", "  ", "t-1", "s1", 2, "empty"),
    ("invented", "n", "t-1", "s1", 2, "ask_owner"),
    ("refuse", "n", None, "s1", 0, ""),
    ("ask_owner", "n", None, "s1", 0, ""),
    ("session_end", "n", None, "s1", 0, ""),
    ("session_end", "n", None, "s1", 2, "--by"),  # t-9713 (d): no closer named, refused (the message names the event)
    ("decomposable", "split: a, b", None, "s1", 0, ""),  # plan S9
    ("decomposable", " ", None, "s1", 2, "empty"),
    ("dispatch_skipped", "designer: a narrow node", None, "s1", 0, ""),  # t-2059 B4
    ("dispatch_skipped", " ", None, "s1", 2, "empty"),
    ("dispatch_skipped", "a narrow node", None, "s1", 2, "<agent>: <reason>"),  # t-2061: the note form
    ("dispatch_skipped", "designer:  ", None, "s1", 2, "<agent>: <reason>"),
    ("dispatch_skipped", "Designer: x", None, "s1", 2, "<agent>: <reason>"),
    ("escalated", "architect: beyond my level", "t-1", "s1", 0, ""),  # old rule 1047
    ("escalated", "beyond my level", "t-1", "s1", 2, "<agent>: <reason>"),
    ("escalated", "lead tier: beyond my level", "t-1", "s1", 2, "<agent>: <reason>"),
    ("escalated", " ", "t-1", "s1", 2, "empty"),
    ("escalated", "n", None, "s1", 2, "task"),
    ("lead_degraded", "builder: lead model refused", None, "s1", 0, ""),  # old rules 1141-1145 (t-2066)
    ("lead_degraded", "lead model refused", None, "s1", 2, "<agent>: <reason>"),
    ("lead_restored", "lead: window accepted", None, "s1", 0, ""),
    ("lead_restored", "window accepted", None, "s1", 2, "<agent>: <reason>"),
    ("cut", "n", None, "s1", 2, "task"),
    ("accept", "a\nb", "t-1", "s1", 0, ""),
    ("accept", "n", "t-1", "y" * 128, 0, ""),
    ("accept", "n", "t-1", "y" * 129, 2, "session"),
    ("accept", "n", "t-1", "../evil", 2, "session"),
    ("accept", "n", "t-1", "a/b", 2, "session"),
    ("accept", "n", "t-1", "s\u00e9", 2, "session"),
    ("accept", "n", "t-1", "", 2, "no session id"),  # B14: no session id refused, never guessed
    ("defect_found", "builder: the witness missed a branch", "t-1", "s1", 0, ""),  # t-2071 F3, dispatch t-2077 E3
    ("defect_found", "builder: x", None, "s1", 2, "task"),
    ("defect_found", "x", "t-1", "s1", 2, "<agent>: <reason>"),  # t-2081 F9: the note form is refused for defect_found
    ("calibrated", "weekly reading through 2026-11-26", None, "s1", 0, ""),
    ("session_model", "role:main model:m-1", None, "s1", 0, ""),  # the accounting spec, N3 test 3: a mark needs no task
    ("session_spend", "role:main spend 1", None, "s1", 0, ""),
    ("prepare", "n", None, "s1", 2, "dispatch.py new"),  # t-2133 F5: one road to an id and its owns
    ("takeover", "L-1 from s1: s1 died", "L-1", "s2", 2, "event"),  # D-1: the event is unknown again, one store for a take-over
    ("accept", "n", "t-1", "s1", 2, "--by"),  # t-2071 F4: an accept naming no acceptor is refused, never read as lead
])
def test_journal_write(tmp_path, event, note, task, session, code, word):
    if code == 0 and task:  # an accept, escalated or defect_found line needs an issued task (t-11411ZSB)
        put(tmp_path, "logs/journal/issued.jsonl", b'{"ts": "x", "task": "%s", "event": "prepare"}\n' % task.encode())
    got, out = jw(tmp_path, event, note, task, session, by=None if word == "--by" else "lead")
    assert got == code and word in out
    assert bool(list((tmp_path / "logs" / "journal").glob("*.jsonl"))) == (code == 0)
    if code == 0:
        lines = (tmp_path / "logs" / "journal" / (session + ".jsonl")).read_text().splitlines()
        obj = json.loads(lines[0])
        assert len(lines) == 1 and list(obj) == ["ts", "task", "event", "by", "note"]
        assert obj["ts"].endswith("Z") and obj["by"] == "lead" and obj["note"] == note


def test_journal_session_end_names_its_closer(tmp_path):  # t-9713 (d): `by: architect` is written as given, not read as lead
    assert jw(tmp_path, "session_end", "n", None, "s1", by="architect")[0] == 0
    assert json.loads((tmp_path / "logs" / "journal" / "s1.jsonl").read_text())["by"] == "architect"
    assert "required for session_end" in jw(tmp_path, "session_end", "n", None, "s2", by=None)[1]


@pytest.mark.parametrize("event,note,more", [("accept", "n", []), ("reject", "n", ["--cause", "tooling"]), ("return", "n", []), ("escalated", "a: n", []), ("defect_found", "a: n", [])])
def test_journal_refuses_a_task_never_issued(tmp_path, event, note, more):  # expected from: dispatch t-11411ZSB item 1; t-1 never launched
    put(tmp_path, "logs/journal/o.jsonl", b'{"ts": "x", "task": "t-1", "event": "prepare"}\n{cut\n')
    for task in ("t-2", "t-1\r", "t-1 "):
        got, out = jw(tmp_path, event, note, task, more=more)
        assert got == 2 and "%s of %a refused" % (event, task) in out and "pull its journal" in out and "not read: unparsable line 2" in out
    assert not (f := tmp_path / "logs/journal/s1.jsonl").exists() and "never prepared" not in jw(tmp_path, event, note, more=more)[1] and f.exists() == (event != "accept")  # an issued accept on a cut journal asks for --run


# expected from: card C1-4 (the open list, the unparsable line, no journal is unknown)
@pytest.mark.parametrize("rows,tail,code,words", [
    ([], "", 0, ["unknown -- no journal"]),
    ([("dispatch", "t-1")], "", 0, ["t-1@o"]),
    ([("dispatch", "t-1"), ("accept", "t-1")], "", 0, ["none"]),
    ([("dispatch", "t-1"), ("dispatch", "t-2"), ("return", "t-1")], "", 0, ["t-1@o RESULT PENDING", "t-2@o"]),
    # the Lead's decision t-2101 (a return never closes a dispatch); "!" = must not appear
    ([("dispatch", "t-1"), ("return", "t-1"), ("accept", "t-1")], "", 0, ["none", "!PENDING"]),
    ([("dispatch", "t-1"), ("return", "t-1"), ("reject", "t-1")], "", 0, ["none", "!PENDING"]),
    ([("dispatch", "t-1"), ("return", "t-1"), ("dispatch", "t-1")], "", 0, ["t-1", "!PENDING"]),
    ([("dispatch", "t-1"), ("return", "t-1"), ("return", "t-1")], "", 0, ["t-1@o RESULT PENDING"]),
    ([("return", "t-1")], "", 0, ["none"]),  # an orphan return opens nothing
    ([("dispatch", "t-1"), ("accept", "t-1"), ("return", "t-1")], "", 0, ["none", "!PENDING"]),  # a late return: still closed
    ([("prepare", "t-1"), ("return", "t-1")], "", 0, ["t-1@o PREPARED", "!PENDING"]),  # walk t-9681 item 4: a return never moves a prepared task
    ([("dispatch", "t-1"), ("defect_found", "t-1")], "", 0, ["t-1"]),  # t-2081 M3: defect_found never closes a task
    ([("dispatch", "t-1")], "{broken\n", 1, ["unparsable line 2 in o.jsonl", "incomplete"]),
    ([("dispatch", "t-1"), ("return", "t-1")], "{broken\n", 1, ["t-1@o RESULT PENDING", "incomplete"]),
])
def test_journal_open_and_read(tmp_path, rows, tail, code, words):
    if rows:  # laid down as bytes in the tool's own line form; the write road has its own test
        put(tmp_path, "logs/journal/o.jsonl", "".join(
            json.dumps({"ts": "2026-11-25T10:00:0%dZ" % i, "task": t, "event": ev, "by": "lead", "note": "n"}) + "\n"
            for i, (ev, t) in enumerate(rows)).encode("utf-8"))
    if tail:
        with open(tmp_path / "logs" / "journal" / "o.jsonl", "a") as fh:
            fh.write(tail)
    got, out = run("journal.py", ["open"], tmp_path)
    assert got == code and all((w[1:] not in out) if w[0] == "!" else (w in out) for w in words)
    if tail:
        assert run("journal.py", ["read"], tmp_path)[0] == 1


# expected from: the verdict t-1944 F1, F3 (a killed writer's tail, odd content and an unopenable file are named, never
# a traceback) and the dispatch's lock edge (a lock FILE nobody holds neither blocks nor waits)
@pytest.mark.parametrize("files,write,code,words", [
    ({"k.jsonl": b'{"ts": "2026-11-25T10:00:00Z", "task": "t-1", "ev'}, True, 1,
     ["unparsable line 1 in k.jsonl", "incomplete"]),  # B18 (e): `new` refuses on it and writes nothing, so no t-9@k
    ({"o.jsonl": b'{"ts": "x", "task": ["t"], "event": "dispatch"}\n'}, False, 1,
     ["unparsable line 1 in o.jsonl", "incomplete"]),
    ({"o.jsonl": b'[1]\n'}, False, 1, ["unparsable line 1 in o.jsonl"]),
    ({"x.jsonl": None, "o.jsonl": b""}, False, 1, ["unreadable file x.jsonl", "incomplete"]),
    ({".lock": b"left by a killed writer"}, True, 0, ["t-9" + TAGK + "@k"]),
    ({"o.jsonl": b'{"ts": "x", "task": "t-1"}\n{"ts": "x", "event": "prepare"}\n'}, True, 0, ["t-9" + TAGK + "@k"]),  # t-2133 F6: no event, no task
])
def test_journal_odd_files(tmp_path, files, write, code, words):
    for rel, data in files.items():
        put(tmp_path, "logs/journal/" + rel, data)
    if write:
        seeded(tmp_path)
        before = sorted((p.name, p.read_bytes()) for p in (tmp_path / "logs" / "journal").glob("*.jsonl") if p.is_file())
        got, said = new(tmp_path, ["a (new)"], "k")
        assert got == code and "journal busy" not in said and ("judged on an incomplete journal" in said) == (code == 1)
        assert ("held owns not judged: journal incomplete" in said) == (code == 1)  # B18 (e): exit 1, nothing written
        assert code == 0 or before == sorted((p.name, p.read_bytes()) for p in (tmp_path / "logs" / "journal").glob("*.jsonl") if p.is_file())
    got, out = run("journal.py", ["open"], tmp_path)
    assert got == code and "Traceback" not in out and all(w in out for w in words)
    assert run("journal.py", ["read"], tmp_path)[0] == code


# expected from: card C1-4 (read prints in ts order across files; --last N keeps the last N)
@pytest.mark.parametrize("args,want", [([], ["y", "x"]), (["--last", "1"], ["x"]), (["--session", "a"], ["x"])])
def test_journal_read_order(tmp_path, args, want):
    for f, ts, note in (("a", "2026-11-25T10:00:02Z", "x"), ("b", "2026-11-25T10:00:01Z", "y")):
        put(tmp_path, "logs/journal/%s.jsonl" % f, json.dumps({"ts": ts, "task": "", "event": "refuse", "note": note})
            .encode() + b"\n")
    got, out = run("journal.py", ["read"] + args, tmp_path)
    assert got == 0 and [json.loads(x)["note"] for x in out.splitlines()] == want


# expected from: card B7 (FORGE_SESSION names the file) and B14 (no id at all is refused, the newest-file guess is withdrawn)
@pytest.mark.parametrize("env,code,word", [({"FORGE_SESSION": "envs"}, 0, "envs.jsonl"), ({}, 2, "no session id")])
def test_journal_session_pick(tmp_path, env, code, word):
    put(tmp_path, "logs/journal/mine.jsonl", b"")
    got, out = run("journal.py", ["--event", "refuse", "--note", "n"], tmp_path, env=env)
    assert got == code and word in out and (tmp_path / "logs" / "journal" / "mine.jsonl").read_bytes() == b""


# expected from: card C1-4 (a lock serialises writers: every line lands whole)
def test_journal_concurrent_writers(tmp_path):
    gitted(tmp_path)  # the accept-time secret scan needs a repository (L-526LOQ)
    put(tmp_path, "logs/journal/issued.jsonl", b'{"ts": "x", "task": "t", "event": "prepare"}\n')
    ps = [subprocess.Popen([sys.executable, "-B", os.path.join(T, "journal.py"), "--root", str(tmp_path), "--event",
                            "accept", "--task", "t", "--by", "lead", "--note", "w%d" % i, "--session", "r"],
                           stdout=subprocess.DEVNULL) for i in range(8)]
    assert [p.wait(timeout=60) for p in ps] == [0] * 8
    lines = (tmp_path / "logs" / "journal" / "r.jsonl").read_text().splitlines()
    assert sorted(json.loads(x)["note"] for x in lines) == sorted("w%d" % i for i in range(8))


BASE = ["new", "--role", "builder", "--session", "s1", "--given", "a.md", "--non-goals", "n", "--handoff", "h", "--edges",
        "e", "--dod", "python -B x.py", "--siblings", "none -- s", "--card", "A1", "--carry-skip", "s", "--otherwise", "none -- a test", "--test", "none -- t"]


# expected from: card C1-4 and card B5 (the caps line in both worlds, the header lines, the owns rule) and R11-f (an
# owns path with a space is written in backticks)
@pytest.mark.parametrize("caps,owns,code,words", [
    (None, "ok", 0, ["caps: missing -- forge/caps.json (B5)", "DoD: `python -B x.py`"]),
    ([{"role": "builder", "tokens_warn": 1, "tokens_stop": 2, "wall_warn_s": 3, "wall_stop_s": 4}], "ok", 0,
     ["caps: limits tokens 1/2, wall 3/4 s (used now: tokens unmeasured, wall 0 s) -- at a limit: hand back done and not done"]),
    ("{bad", "ok", 0, ["caps: missing"]),
    ([{"role": "scout"}], "ok", 0, ["caps: missing"]),
    ([{"role": "scout", "tokens_warn": 5, "tokens_stop": 9, "wall_warn_s": None, "wall_stop_s": None}], "ok", 0,
     ["caps: limits tokens 5/9, wall none/none s (used now: tokens unmeasured, wall 0 s) -- at a limit: hand back done and not "
      "done; role unknown -- strictest row"]),
    ([{"role": "main", "tokens_warn": 5, "tokens_stop": None, "wall_warn_s": None, "wall_stop_s": None}], "ok", 0,
     ["caps: missing -- forge/caps.json (B5)"]),  # t-2032 N3 P3b: no worker row, as the hook (P3: the builder row above)
    (None, "rel", 0, ['"owns": ["forge/tools/x.py"]']),  # t-2133 F1: stored repo-relative
    (None, "outside", 1, ["owns path not inside the root or a linked worktree of it"]),
    (None, "up", 1, ["owns path not inside the root or a linked worktree of it: ../x.py"]),
    (None, "spaced", 0, ["`forge/a b/c.py`"]),
    (None, "none", 1, ["missing: owns"]),
])
def test_dispatch_new(tmp_path, caps, owns, code, words):
    seeded(tmp_path)
    if caps is not None:
        (tmp_path / "forge").mkdir(exist_ok=True)
        (tmp_path / "forge" / "caps.json").write_text(caps if isinstance(caps, str) else json.dumps(caps))
    root = str(tmp_path).replace("\\", "/")
    own = {"ok": [root + "/forge/tools/x.py"], "rel": ["forge/tools/x.py"], "none": [],
           "outside": [root + "/../x.py"], "up": ["../x.py"], "spaced": [root + "/forge/a b/c.py"]}[owns]
    for f in ("forge/tools/x.py", "forge/a b/c.py"):  # B18 (d): an owns path must exist (these rows test the header, not (new))
        put(tmp_path, f, b"")
    got, out = run("dispatch.py", BASE + ["--owns"] + own, tmp_path)
    assert got == code and all((w % root if "%s" in w else w) in out for w in words)
    heads = [ln.split(":")[0] for ln in out.splitlines() if ln.split(":")[0] in NAMES]
    assert heads == list(NAMES) and "first step:" not in out  # the accounting spec, N6: one given entry, no line
    if owns == "rel":  # two entries: the line
        assert "first step: read the files under given: in one message\n" in run("dispatch.py", BASE[:7] + ["b.md"] + BASE[7:]
                                                                              + ["--owns"] + own, tmp_path)[1]


@pytest.mark.parametrize("src", [None, "def (:\n"])
def test_dispatch_caps_hook_not_loadable(tmp_path, monkeypatch, src):  # t-2032 N6: absent or a SyntaxError, the cause named
    monkeypatch.syspath_prepend(T)
    import dispatch
    if src:
        (tmp_path / "budget.py").write_text(src)
    monkeypatch.setattr(dispatch, "BUDGET", str(tmp_path / "budget.py"))
    assert dispatch.caps_line(str(tmp_path), "builder") == "caps: missing -- forge/hooks/budget.py not loadable (B5)"


@pytest.mark.parametrize("age,used", [(None, "wall 0 s"), (500, "wall 500 s")])
def test_hook_limits_line_states_use(tmp_path, monkeypatch, age, used):  # t-2110: critics read `wall 2880/3600 s` as time used
    monkeypatch.syspath_prepend(os.path.join(os.path.dirname(T), "hooks"))
    import budget
    (tmp_path / "forge").mkdir()
    (tmp_path / "forge" / "caps.json").write_text(json.dumps(
        [{"role": "builder", "tokens_warn": 1, "tokens_stop": 2, "wall_warn_s": 3000, "wall_stop_s": 4000}]))
    if age:  # a later call carries a state; a first call has no sidecar (the hook stamps t0), and only it prints the line
        (tmp_path / "logs" / "budget").mkdir(parents=True)
        (tmp_path / "logs" / "budget" / "a1.json").write_text(json.dumps(budget.fresh() | {"role": "builder", "t0": time.time() - age}))
    _, _, info = budget.evaluate({"session_id": "s", "agent_id": "a1", "tool_name": "Read", "tool_input": {}}, str(tmp_path))
    text = "\n".join(info)
    if age is None:
        assert "limits: tokens 1/2, wall 3000/4000 s (used now: tokens unmeasured, %s) -- at a limit" % used in text
    else:
        assert "limits:" not in text


def full(tmp_path):
    for f in ("a.py", "a b/c.py"):  # B18 (d): owns paths exist
        put(tmp_path, f, b"")
    keyed(tmp_path)
    return ("task: t\nrole: builder\ncaps: x\ngiven:\na.md\nowns:\n%s/a.py\nnon-goals: n\nhandoff: h\nedges: e\n"
            "DoD: `c`\nsiblings: s\ntest: t\ncarry: A1 -- skipped: s\nduties: %s\n" % (str(tmp_path).replace("\\", "/"), DUTIES))


def root_of(f):
    return f.split("owns:\n")[1].split("/a.py")[0]


def more(f, n):
    return f.replace("/a.py\nnon-goals", "/a.py\n" + "".join("a%d (new)\n" % i for i in range(n)) + "non-goals")


# expected from: card C1-4 and R11-f (check names each absent line; roles; one-line values; header lines are outside
# fences and quotes; a key-shaped line ends a path block; a path with spaces is in backticks)
@pytest.mark.parametrize("edit,code,word", [
    (lambda f: f, 0, "ok"),
    (lambda f: f.replace("`c`", "c"), 1, "missing: DoD"),
    (lambda f: f.replace("role: builder", "role: wizard"), 2, "designer"),
    (lambda f: f.replace("DoD: `c`\n", "") + "\n```\nDoD: `example`\n```\n", 1, "missing: DoD"),
    (lambda f: f.replace("DoD: `c`\n", "") + "\n~~~\nDoD: `example`\n~~~\n", 1, "missing: DoD"),
    (lambda f: f + "\n```\nowns:\nforge/x.py\n```\n", 0, "ok"),
    (lambda f: f + "\n> owns:\n", 0, "ok"),
    (lambda f: f + "\nrole: critic\n", 1, "repeated: role"),
    (lambda f: f.replace("a.py\n", "a.py\nfeature: F19\n"), 0, "ok"),
    (lambda f: f.replace("/a.py", "/../x.py"), 1, "not inside"),
    (lambda f: f.replace("/a.py", "/a b/c.py").replace("\nowns:\n", "\nowns:\n`").replace("c.py\n", "c.py`\n"), 0, "ok"),
    # t-9118 F10, from card B18 (d) edges and K4 (first-word rule, URLs, the doors, 200 checked / 201 refused); no git
    (lambda f: f.replace("\na.md\n", "\n%s/no/spec.md\n" % root_of(f)), 1, "/no/spec.md -- a file that stands only on another branch or worktree: its absolute path there; else prose without a slash"),
    (lambda f: f.replace("\na.md\n", "\n%s/a.py -- the frame\n" % root_of(f)), 0, "ok"),
    (lambda f: f.replace("a.md", "https://github.com/o/r/pull/3"), 0, "not a path, not checked: https://github.com/o/r/pull/3"),
    (lambda f: f.replace("/a.py", "/x.py"), 1, "/x.py (mark it (new))"),
    (lambda f: f.replace("/a.py", "/x.py (new)"), 0, "ok"),
    (lambda f: more(f, 198), 0, "ok"),  # 1 given + 1 owns + 198 = 200 entries
    (lambda f: more(f, 199), 1, "paths not checked: 201 over 200 -- own the directory, or split the dispatch"),
] + [(lambda f, n=n: re.sub(r"(?m)^%s:.*\n" % n, "", f), 1, "missing: " + n) for n in NAMES if n not in ("owns", "given")]
  + [(lambda f, n=n: f.replace("\n%s:\n" % n, "\n"), 1, "missing: " + n) for n in ("owns", "given")])
def test_dispatch_check(tmp_path, edit, code, word):
    got, out = run("dispatch.py", ["check", "-"], tmp_path, edit(full(tmp_path)).encode())
    assert got == code and word in out


# expected from: card C1-4 (new refuses a newline and an unknown role; check of an unreadable file is no header defect)
# and the verdict t-1944 F7 (an empty --test prints no line for a non-builder, stays missing for a builder)
@pytest.mark.parametrize("args,code,word,absent", [
    (["new", "--role", "wizard"], 2, "scout", ""),
    (BASE[:-2] + ["--dod", "a\nb"], 2, "--dod", ""),
    (["check", "NO-SUCH-FILE"], 2, "cannot read", "Traceback"),
    (["new", "--role", "critic", "--test", "", "--given", "a", "--non-goals", "n", "--handoff", "h",
      "--edges", "e", "--dod", "c", "--siblings", "s", "--session", "s1"], 0, "role: critic", "test:"),
    (BASE[:-2] + ["--test", ""], 1, "missing: test", ""),
])
def test_dispatch_other(tmp_path, args, code, word, absent):
    seeded(tmp_path)
    got, out = run("dispatch.py", args, tmp_path)
    assert got == code and word in out and not (absent and absent in out)


CRLF = "".join("line %d\r\n" % i for i in range(1, 72)).replace("line 41\r\n", "FAILED x\r\n").encode()


# expected from: card C1-4 (trim: at N whole, over N the marker and the last N, keep, replaced bytes, bad N and pattern)
# and the verdict t-1944 F8 (a $-anchored pattern matches a CRLF line)
@pytest.mark.parametrize("n,args,stdin,code,first,count,lastline", [
    (1000, [], None, 0, "[trimmed 970 of 1000 lines]", 31, "line 1000"),
    (30, [], None, 0, "line 1", 30, "line 30"),
    (31, [], None, 0, "[trimmed 1 of 31 lines]", 31, "line 31"),
    (1000, ["--keep", "line 17$"], None, 0, "[trimmed 969 of 1000 lines]", 32, "line 1000"),
    (71, ["--keep", "FAILED x$"], CRLF, 0, "[trimmed 40 of 71 lines]", 32, "line 71"),
    (3, ["--last", "2"], b"a\n\xff\xfe\nc\n", 0, "[trimmed 1 of 3 lines; non-UTF-8 bytes replaced]", 3, "c"),
    (2, ["--last", "2"], b"a\nb\xff\n", 0, "[trimmed 0 of 2 lines; non-UTF-8 bytes replaced]", 3, "b\ufffd"),
    (1, ["--last", "0"], None, 2, "--last must be at least 1, got 0", 1, ""),
    (1, ["--keep", "("], None, 2, "--keep", 1, ""),
])
def test_trim(tmp_path, n, args, stdin, code, first, count, lastline):
    data = stdin or "".join("line %d\n" % i for i in range(1, n + 1)).encode()
    got, out = run("trim.py", args, tmp_path, data)
    ls = out.splitlines()
    assert got == code and ls[0].startswith(first) and (code == 2 or (len(ls) == count and ls[-1] == lastline))


CARRIER = '[{"carrier": "%(c)s", "what goes there": "at %(c)s"}]'


# expected from: card C1-4 and card B7 (snapshot sections, never refuses, --close prints the carriers rows) and the
# verdict t-1944 F10 (a journal it cannot read is named, the snapshot is still written), C1-4 (200 lines cut with a marker)
@pytest.mark.parametrize("git,carriers,close,extra,words", [
    (False, None, False, None, ["open tasks: ? -- no journal", "git failed"]),
    (True, None, True, "journal", ["forge/carriers.json absent (B7)", "t-2 (result pending)", "git status"]),
    (True, [{"carrier": "BOOT.md", "what goes there": "state"}], True, None, ["state -> BOOT.md"]),
    (True, "{bad", True, None, ["carriers.json malformed"]),
    # N5 T10: a tuple is (general table, the project's twin): joined in order; a broken twin is named
    (True, (CARRIER % {"c": "A"}, CARRIER % {"c": "B"}), True, None, ["at A -> A\nat B -> B"]),
    (True, ("[]", "{bad"), True, None, ["carriers.json malformed: forge/project/carriers.json"]),
    (True, None, False, "many", ["open tasks: ? -- no journal", "[cut: 200 of 205 lines shown]"]),
    (False, None, False, "odd", ["unreadable file x.jsonl", "incomplete", "## open tasks\nno journal lines"]),
])
def test_snapshot(tmp_path, git, carriers, close, extra, words):
    if git:
        subprocess.run(["git", "-C", str(tmp_path), "init", "-q"], capture_output=True)
    if extra == "journal":
        put(tmp_path, "logs/journal/o1.jsonl", b"".join(  # laid down: a dispatch now needs a prepared id
            json.dumps({"ts": "2026-11-25T10:00:0%dZ" % i, "task": "t-2", "event": ev, "note": "n"}).encode() + b"\n"
            for i, ev in enumerate(("dispatch", "return"))))
    for i in range(205 if extra == "many" else 0):
        put(tmp_path, "%d.txt" % i, b"")  # top-level: one status line each in every untracked mode
    if extra == "many":  # tracked, so the row still tests the 200-line cut: untracked files are one count line
        subprocess.run(["git", "-C", str(tmp_path), "add", "-A"], capture_output=True)
    if extra == "odd":
        put(tmp_path, "logs/journal/x.jsonl", None)
    if isinstance(carriers, tuple):
        put(tmp_path, "forge/project/carriers.json", carriers[1].encode())
        carriers = carriers[0]
    if carriers is not None:
        (tmp_path / "forge").mkdir(exist_ok=True)
        (tmp_path / "forge" / "carriers.json").write_text(carriers if isinstance(carriers, str) else json.dumps(carriers))
    got, out = run("snapshot.py", ["--close"] if close else [], tmp_path,
                   env={"GIT_CEILING_DIRECTORIES": str(tmp_path.parent)})
    snaps = list((tmp_path / "logs" / "journal" / "snapshots").glob("*.md"))
    assert got == 0 and len(snaps) == 1 and "Traceback" not in out
    assert all(w in out + snaps[0].read_text() for w in words)


def jl(**kw):
    return json.dumps(dict({"task": "", "by": "lead", "note": "n"}, **kw)) + "\n"


def retro_fixture(root, git=True):
    """s1 is the session under test (window 10:00:00..10:00:19); s0 is an earlier file; ts are the hand-set minute marks."""
    rows = [("dispatch", "t-1", "role:builder go"), ("dispatch", "t-2", "role:builder go"), ("dispatch", "t-3", "role:lead go"),
            ("reject", "t-1", ""), ("reject", "t-1", ""), ("return", "t-2", ""), ("accept", "t-3", ""),
            ("cut", "t-1", "role:builder cut"), ("cut", "t-1", "role:builder cut"), ("cap_warning", "t-1", "role:lead cap"),
            ("hook_failed", "", ""), ("refuse", "", "foreign_write: a"), ("refuse", "", "foreign_write: b"),
            ("refuse", "", "budget: c"), ("ask_owner", "", "q:alpha one"), ("ask_owner", "", "q:beta two"),
            ("ask_owner", "", "q:alpha again"), ("session_end", "", "unseen: nothing"),
            ("dispatch", "t-4", "no token"), ("dispatch", "t-5", "role: spaced")]  # by is the Lead on every line: the role is the note's
    body = "".join(jl(ts="2026-11-20T10:00:%02dZ" % i, event=e, task=t, note=n or "n") for i, (e, t, n) in enumerate(rows))
    put(root, "logs/journal/s1.jsonl", body.encode())
    put(root, "logs/journal/s0.jsonl", (jl(ts="2026-11-19T09:00:00Z", event="ask_owner", note="q:beta old") +
                                        jl(ts="2026-11-19T09:00:01Z", event="dispatch", task="t-0")).encode())
    if git:
        put(root, "logs/journal/git-hooks.jsonl", (
            jl(ts="2026-11-20T09:59:59Z", event="refuse", note="pre-commit: before") +
            jl(ts="2026-11-20T10:00:05Z", event="refuse", note="pre-commit: x", session="s1") +
            jl(ts="2026-11-20T10:00:09Z", event="refuse", note="pre-commit: y", session="s1") +
            jl(ts="2026-11-21T10:00:00Z", event="refuse", note="pre-push: z")).encode())


HAND = ["counts: ok", "dispatch: ?=2 builder=2 lead=1", "accept: 1", "reject: 2", "return: 1", "retried tasks: 1",
        "cut: builder=2", "cap_warning: lead=1", "hook_failed: 1", "refuse: budget=1 foreign_write=2",
        "refuse (git hooks): pre-commit=2", "ask_owner: 3", "ask_owner repeats: 2",
        "refuse (store tools): no transcript on this host", "  task t-1: 2"]  # t-9576 F6: absent, not zero (t-9581 B1)


def block_of(root, session="s1"):
    lines = (root / "logs" / "retro" / (session + ".md")).read_text().split("\n")
    return lines[lines.index("<!-- retro:counts:begin -->") + 1:lines.index("<!-- retro:counts:end -->")]


# expected from: the verdict t-2101 F2 (a return is the worker's stop, never an attempt end: dispatch, return, reject is one
# attempt, not a retried task); control: two rejects are retried
@pytest.mark.parametrize("evs,want", [(["dispatch", "return", "reject"], "retried tasks: 0"),
                                      (["dispatch", "reject", "dispatch", "reject"], "retried tasks: 1")])
def test_retro_return_not_attempt(tmp_path, evs, want):
    put(tmp_path, "logs/journal/s1.jsonl", "".join(
        jl(ts="2026-11-20T10:00:%02dZ" % i, event=e, task="t-1") for i, e in enumerate(evs)).encode())
    assert run("retro.py", ["write", "s1"], tmp_path)[0] == 0 and want in block_of(tmp_path)


# expected from: card B9 K1, K5, K6 and the edge list; HAND is counted by hand from retro_fixture's rows (the first and
# third git-hooks lines are outside the window; the beta slug repeats an earlier file's, the alpha slug its own)
@pytest.mark.parametrize("mode", ["base", "stray", "twice"])
def test_retro_counts(tmp_path, mode, monkeypatch):
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "empty"))  # no transcript on any host: the block is host-independent
    retro_fixture(tmp_path)
    if mode == "stray":
        put(tmp_path, "logs/stray.jsonl", jl(ts="2026-11-20T10:00:03Z", event="refuse", note="x: y").encode())
        put(tmp_path, "logs/journal/notes.txt", jl(ts="2026-11-20T10:00:03Z", event="accept", task="t-9").encode())
    got, out = run("retro.py", ["write", "s1"], tmp_path)
    assert got == 0 and block_of(tmp_path) == HAND and "missing: s0" in out
    text = (tmp_path / "logs" / "retro" / "s1.md").read_text()
    assert [text.count("\nQ%d " % i) for i in range(1, 6)] == [1] * 5 and "refuse: \n" in text
    if mode == "twice":
        (tmp_path / "logs" / "retro" / "s1.md").write_bytes(text.replace("refuse: \n", "refuse: right, hook x\n").encode())
        with open(tmp_path / "logs" / "journal" / "s1.jsonl", "a") as fh:
            fh.write(jl(ts="2026-11-20T10:00:30Z", event="accept", task="t-4"))
        got, _ = run("retro.py", ["write", "s1"], tmp_path)
        again = (tmp_path / "logs" / "retro" / "s1.md").read_text()
        assert got == 0 and "accept: 2" in block_of(tmp_path) and "refuse: right, hook x\n" in again
        assert again.count("\nQ1 ") == 1
        labels = [l.split(":")[0] for l in again.split("## REASONS\n")[1].split("## QUESTIONS")[0].splitlines()]
        assert len(labels) == len(set(labels))  # a refresh adds a label only when it has no reason line yet


# expected from: card B9 edges: unknown, incomplete, none journaled, zero session, cut with totals kept, refused input
@pytest.mark.parametrize("mode,session,code,words", [
    ("none", "s1", 0, ["counts: unknown -- no journal"]),
    ("bad", "s1", 0, ["counts: incomplete", "unparsable line 2 in s1.jsonl", "accept: 2"]),
    ("nogit", "s1", 0, ["refuse (git hooks): none journaled", "refuse: budget=1 foreign_write=2"]),
    ("zero", "s1", 0, ["nothing: <why>", "dispatch: 0"]),
    ("many", "s1", 0, ["retried tasks: 30", "  [cut: %d of 30 detail lines]" % (30 - (38 - 14) + 1), "accept: 0"]),  # 14: + NO_TX (t-9581 B1)
    ("nowin", "s1", 0, ["counts: incomplete", "  no window: no own line parsable", "missing: unknown"]),  # t-2024 N3, t-2031
    ("base", "s2", 2, ["no journal lines of session s2"]),
    ("base", "../x", 2, ["refused"]),
    ("base", "git-hooks", 2, ["refused"]),
    ("owndir", "s1", 2, ["refused: unreadable file s1.jsonl"]),  # t-2029 F2: unreadable, not "no journal lines"
])
def test_retro_edges(tmp_path, mode, session, code, words, monkeypatch):
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "empty"))
    if mode in ("base", "nogit"):
        retro_fixture(tmp_path, git=mode == "base")
    if mode == "owndir":
        put(tmp_path, "logs/journal/s1.jsonl", None)  # a folder: open() fails on every OS, load names it
    if mode == "bad":
        put(tmp_path, "logs/journal/s1.jsonl", (jl(ts="2026-11-20T10:00:00Z", event="accept", task="t-1") + "{oops\n" +
                                                jl(ts="2026-11-20T10:00:01Z", event="accept", task="t-2")).encode())  # dated
    if mode == "zero":
        put(tmp_path, "logs/journal/s1.jsonl", jl(ts="2026-11-20T10:00:00Z", event="session_end").encode())
    if mode == "nowin":
        retro_fixture(tmp_path)
        put(tmp_path, "logs/journal/s1.jsonl", b"{oops\n")
    if mode == "many":
        put(tmp_path, "logs/journal/s1.jsonl", "".join(jl(ts="2026-11-20T10:%02d:00Z" % (i % 30), event="reject", task="t-%d" % (i % 30))
                                                      for i in range(60)).encode())
    got, out = run("retro.py", ["write", session], tmp_path)
    f = tmp_path / "logs" / "retro" / (session + ".md")
    assert got == code and all(w in out + (f.read_text() if f.exists() else "") for w in words)
    assert len(out.splitlines()) <= 40 and (code == 2) == (not f.exists())


# expected from: card B9 K2, K3 and the weekly reading; sums are the hand counts of retro_fixture's s0 plus s1
def test_retro_check_sum_missing(tmp_path):
    retro_fixture(tmp_path)
    f = tmp_path / "logs" / "retro" / "s1.md"
    assert run("retro.py", ["missing"], tmp_path)[1].split() == ["missing:", "2", "s0", "s1"]
    run("retro.py", ["write", "s1"], tmp_path)
    assert run("retro.py", ["missing"], tmp_path)[1].split() == ["missing:", "1", "s0"]
    got, out = run("retro.py", ["check", str(f)], tmp_path)
    assert got == 0 and "reasons missing: dispatch" in out and "answers missing: Q1, Q2, Q3, Q4, Q5" in out
    f.write_bytes(f.read_bytes().replace(b"accept: 1", b"accept: 9"))
    assert run("retro.py", ["check", str(f)], tmp_path)[0] == 1
    f.write_bytes(f.read_bytes().replace(b"accept: 9", b"accept: 1").replace(b"\n", b"\r\n"))  # autocrlf checkout
    assert run("retro.py", ["check", str(f)], tmp_path)[0] == 0
    f.write_bytes(f.read_bytes().replace(b"accept: 1", b"accept: 9"))
    assert run("retro.py", ["check", str(f)], tmp_path)[0] == 1
    f.write_bytes(f.read_bytes().replace(b"accept: 9", b"accept: 1"))
    run("retro.py", ["write", "s0"], tmp_path)  # sum recounts retro files only (t-2031)
    got, out = run("retro.py", ["sum", "--since", "2026-11-01"], tmp_path)
    assert got == 0 and "(s0, s1)" in out and "ask_owner: 4" in out
    assert "dispatch: ?=3 builder=2 lead=1" in out
    got, out = run("retro.py", ["sum", "--since", "2026-11-20"], tmp_path)
    assert "(s1)" in out and "ask_owner: 3" in out
    assert run("retro.py", ["sum", "--since", "yesterday"], tmp_path)[0] == 2


# expected from: t-2021 B2 and the card's edge list: a retro nobody edited stays green whatever the journals gain later;
# a value with a newline, space or "=" is one token; t-2024 N1 G, S, T: a line killed mid-write after the window end,
# in a file whose last earlier line is inside the window, is dated by the next valid line (or none) and stays outside;
# t-2029 N5 (the Lead's ruling): check recounts in the file's window line, so B7's session_end journaled after write
# moves nothing (gitgap, badgap); a window line edited or missing is red, and write restores a missing one (t-2031 F6);
# t-2031: own lines after the end (the chat step) never enter (ownafter), sum recounts in the same window (N6), and a
# windowless line with its trailing space trimmed still parses (trimmed); t-2035 M1: an own line killed last at write is
# undated (never named), then dated past the end like one killed after write (ownafter); F9: an undated slug is no
# earlier slug (undatedslug)
@pytest.mark.parametrize("mode,code", [("gitline", 0), ("gitbad", 0), ("later", 0), ("values", 0), ("G", 0), ("S", 0),
                                       ("T", 0), ("gitgap", 0), ("badgap", 0), ("winedit", 1), ("nowinline", 1),
                                       ("ownafter", 0), ("trimmed", 0), ("undatedslug", 0)])
def test_retro_untouched(tmp_path, mode, code):
    retro_fixture(tmp_path, git=False)
    if mode == "values":
        put(tmp_path, "logs/journal/s1.jsonl", "".join(jl(ts="2026-11-20T10:00:0%dZ" % i, event=e, task=t, note=n) for i, (e, t, n) in enumerate([
            ("reject", "t 1\nZ=1", ""), ("reject", "t 1\nZ=1", ""), ("refuse", "", "fw\nx: door"), ("dispatch", "", "role:a=b")])).encode())
    if mode == "trimmed":
        put(tmp_path, "logs/journal/s1.jsonl", b"{oops\n")
    late, killed = jl(ts="2026-11-21T10:00:00Z", event="refuse", note="pre-push: z"), '{"ts": "2026-11-21T09:00:00Z", "ev'
    gap = jl(ts="2026-11-20T10:00:30Z", event="refuse", note="pre-commit: retro")  # after s1's last line, 10:00:19
    par = ("p0", jl(ts="2026-11-20T10:00:03Z", event="accept", task="t-7"))  # a parallel session, inside s1's window
    p0, p1 = {"G": ("git-hooks", jl(ts="2026-11-20T10:00:05Z", event="refuse", note="pre-commit: x")), "S": par,
              "T": par}.get(mode, ("", ""))
    if p0:
        put(tmp_path, "logs/journal/%s.jsonl" % p0, p1.encode())
    if mode == "ownafter":
        with open(tmp_path / "logs" / "journal" / "s1.jsonl", "a") as fh:
            fh.write(killed + "\n")  # the own file's last line at write, killed mid-write: undated
    f = tmp_path / "logs" / "retro" / "s1.md"
    got, out = run("retro.py", ["write", "s1"], tmp_path)
    assert got == 0 and "unparsable" not in out
    rel, data = {"gitline": ("git-hooks", late), "gitbad": ("git-hooks", "{oops\n" + late), "later": ("s9", "{oops\n"),
                 "G": (p0, p1 + killed + "\n" + late), "S": (p0, p1 + killed + "\n" + late), "T": (p0, p1 + killed),
                 "gitgap": ("git-hooks", gap), "badgap": ("p0", killed + "\n" + gap), "winedit": ("git-hooks", late),
                 "nowinline": ("git-hooks", late),
                 "undatedslug": ("p0", '{"task": "", "event": "ask_owner", "note": "q:alpha later"}\n')}.get(mode, ("", ""))
    if rel:
        put(tmp_path, "logs/journal/%s.jsonl" % rel, data.encode())
    chat = jl(ts="2026-11-20T10:00:40Z", event="ask_owner", note="q:alpha said in chat") + jl(
        ts="2026-11-20T10:00:41Z", event="refuse", note="foreign_write: chat") + killed + "\n" if mode == "ownafter" else ""
    if mode in ("gitgap", "badgap", "ownafter"):  # B7: the chat step and session_end come after write
        with open(tmp_path / "logs" / "journal" / "s1.jsonl", "a") as fh:
            fh.write(chat + jl(ts="2026-11-20T10:01:00Z", event="session_end"))
    edit = {"winedit": (" .. 2026-11-20T10:00:19Z", " .. 2026-11-22T00:00:00Z"), "nowinline": ("\nwindow: ", "\nspan: "),
            "trimmed": ("\nwindow:  .. \n", "\nwindow:  ..\n")}
    if mode in edit:
        assert edit[mode][0].encode() in f.read_bytes()
        f.write_bytes(f.read_bytes().replace(*[s.encode() for s in edit[mode]]))
    got, out = run("retro.py", ["check", str(f)], tmp_path)
    assert got == code and (mode != "nowinline" or "no window line" in out)
    if mode == "nowinline":
        assert run("retro.py", ["write", "s1"], tmp_path)[0] == 0 and run("retro.py", ["check", str(f)], tmp_path)[0] == 0
    if mode in ("gitgap", "badgap", "ownafter"):
        out = run("retro.py", ["sum", "--since", "2026-11-01"], tmp_path)[1]
        assert "incomplete" not in out and {"gitgap": "refuse (git hooks): 0", "badgap": "sessions since 2026-11-01: 1 (s1)",
                                            "ownafter": "ask_owner: 3"}[mode] in out
    if mode == "values":
        assert {"refuse: fw_x=1", "dispatch: a_b=1", "  task t_1_Z_1: 2"} <= set(block_of(tmp_path))


# expected from: t-2021 F1 (a bad line is pinned to its own file; one in an earlier file marks the block) and the card's
# "earlier sessions" for missing
@pytest.mark.parametrize("mode,words", [
    ("as1", ["counts: incomplete", "unparsable line 2 in as1.jsonl"]),
    ("s0", ["counts: incomplete", "unparsable line 1 in s0.jsonl", "ask_owner repeats: 1"]),
    ("later", ["missing: s0"]),
    ("gitdir", ["counts: incomplete", "  unreadable file git-hooks.jsonl", "refuse (git hooks): unknown"]),  # t-2024 N2, t-2029 F3
    ("p5dir", ["counts: incomplete", "  unreadable file p5.jsonl", "missing: p5, s0"]),  # t-2029 F1: lines unknown, not none
    ("gitpre", ["counts: ok", "refuse (git hooks): pre-commit=2"]),  # t-2029 M2: a git bad line dated before the window
])
def test_retro_bad_scope(tmp_path, mode, words):
    retro_fixture(tmp_path, git=mode != "gitdir")
    if mode in ("gitdir", "p5dir"):
        put(tmp_path, "logs/journal/%s.jsonl" % {"gitdir": "git-hooks", "p5dir": "p5"}[mode], None)  # a folder: open() fails
    if mode == "gitpre":
        put(tmp_path, "logs/journal/git-hooks.jsonl", b"{x\n" + (tmp_path / "logs" / "journal" / "git-hooks.jsonl").read_bytes())
    if mode == "as1":  # the bad line is dated by the next valid line, before s1's window end (t-2024 N1)
        put(tmp_path, "logs/journal/as1.jsonl", (jl(ts="2026-11-19T08:00:00Z", event="accept") + "{x\n" +
                                                 jl(ts="2026-11-19T08:00:01Z", event="accept")).encode())
    if mode == "s0":
        put(tmp_path, "logs/journal/s0.jsonl", ('{"ts":"2026-11-19T09:00:00Z","event":"ask_owner","note":"q:beta old"\n' +
                                               jl(ts="2026-11-19T09:00:01Z", event="accept")).encode())
    if mode == "later":
        put(tmp_path, "logs/journal/s2.jsonl", jl(ts="2026-11-22T10:00:00Z", event="accept").encode())
    got, out = run("retro.py", ["write", "s1"], tmp_path)
    assert got == 0 and all(w in out for w in words) and "in s1.jsonl" not in out
    assert mode != "later" or "missing: s0" in out.splitlines()  # the later s2 is not an earlier session
    if mode in ("gitdir", "p5dir"):  # t-2031 F7: the sum and missing doors meet the unreadable file too
        s_out, m_out = (run("retro.py", a, tmp_path)[1] for a in (["sum", "--since", "2026-11-01"], ["missing"]))
        assert "incomplete: s1" in s_out and ("p5" in m_out.split()) == (mode == "p5dir")
        assert {"gitdir": "refuse (git hooks): unknown", "p5dir": "missing: p5, s0"}[mode] in s_out


# expected from: t-2135 R1 (journal.Bad's file and n are the interface): an unreadable file is unknown in any wording, never absent
def test_retro_reads_bad_facts_not_wording(tmp_path, monkeypatch, capsys):
    sys.path.insert(0, T)
    import journal
    import retro
    bad = [journal.Bad("cannot open git-hooks.jsonl", "git-hooks.jsonl"), journal.Bad("cannot open s1.jsonl", "s1.jsonl")]
    loaded = ([], bad, True)
    assert retro.git_word(loaded) == "unknown" and retro.sessions([], bad) == ["s1"]
    assert retro.problems(loaded, "s1.jsonl", ("", "9")) == sorted(bad)
    monkeypatch.setattr(retro, "load", lambda root: loaded)
    assert retro.cmd_write(str(tmp_path), "s1") == 2 and "refused: cannot open s1.jsonl" in capsys.readouterr().out


# expected from: t-2021 F3 (a session with no window is named), the card's refusals and the weekly sum's lists
def test_retro_refusals_sum(tmp_path):
    retro_fixture(tmp_path)
    put(tmp_path, "logs/journal/sx.jsonl", b"{oops\n")
    f = tmp_path / "logs" / "retro" / "s1.md"
    assert run("retro.py", ["check", str(f)], tmp_path)[0] == 2
    put(tmp_path, "logs/retro/s1.md", b"junk\n")
    assert run("retro.py", ["check", str(f)], tmp_path)[0] == 2
    got, out = run("retro.py", ["write", "s1"], tmp_path)
    assert got == 2 and "not overwritten" in out and f.read_bytes() == b"junk\n"
    f.unlink()
    assert "missing: s0, sx" in run("retro.py", ["write", "s1"], tmp_path)[1]  # t-2031 F5: an undated sx is never dropped
    got, out = run("retro.py", ["sum", "--since", "2026-11-20"], tmp_path)  # t-2031: no retro file -> only missing
    assert "missing: s0, sx" in out and "reasons missing: s1(" in out and "answers missing: s1(Q1" in out
    assert "incomplete" not in out and "(s1)" in out
    for data in (f.read_bytes().replace(b"\nwindow: ", b"\nspan: "), b""):  # t-2031 N6, t-2035 N8: named, never recounted
        f.write_bytes(data)
        out = run("retro.py", ["sum", "--since", "2026-11-20"], tmp_path)[1]
        assert "incomplete: s1" in out and "sessions since 2026-11-20: 0 (none)" in out


# expected from: L-650BVV draft T4 (own and legacy refusals summed, each line once; a neighbour's is not this session's)
def test_retro_counts_git_refusals_of_both_places(tmp_path):
    retro_fixture(tmp_path)
    own = jl(ts="2026-11-20T10:00:06Z", event="refuse", by="pre-push", note="pre-push: d")
    for name, more in (("s1", own + jl(ts="2026-11-20T10:00:06Z", event="refuse", by="pre-commit", note="pre-commit: d")), ("s0", own)):
        with open(tmp_path / "logs" / "journal" / (name + ".jsonl"), "a") as fh:
            fh.write(more)
    assert run("retro.py", ["write", "s1"], tmp_path)[0] == 0
    assert {"refuse (git hooks): pre-commit=3 pre-push=1", "refuse: budget=1 foreign_write=2"} <= set(block_of(tmp_path))
    assert run("retro.py", ["check", str(tmp_path / "logs" / "retro" / "s1.md")], tmp_path)[0] == 0
    assert "refuse (git hooks): pre-commit=3 pre-push=1" in run("retro.py", ["sum", "--since", "2026-11-20"], tmp_path)[1]


# expected from: card B4 N4 beyond B4 (D-3 item 3): a last line lacking its line feed stays its own row; the next append is a second row
def test_journal_append_after_a_missing_line_feed(tmp_path):
    put(tmp_path, "logs/journal/s1.jsonl", b'{"ts": "2026-11-25T10:00:00Z", "task": "", "event": "refuse", "note": "a"}')
    assert jw(tmp_path, "refuse", "b", task=None)[0] == 0
    lines = (tmp_path / "logs" / "journal" / "s1.jsonl").read_text().splitlines()
    assert [json.loads(x)["note"] for x in lines] == ["a", "b"]


NOCARD = BASE[:BASE.index("--card")] + BASE[BASE.index("--test"):]

# expected from: card B15 DISPATCH and K8 (a builder dispatch without `carry:` is `missing: carry`; --carry-skip prints the
# skipped line) and C1-4 check; the rows that call carry.py stand in the project's test_carry.py
@pytest.mark.parametrize("args,code,word", [
    (BASE, 0, "carry: A1 -- skipped: s"),
    (NOCARD, 1, "missing: carry"),
    (NOCARD + ["--carry-skip", "class fix"], 0, "carry: skipped -- class fix"),
])
def test_dispatch_new_carry(tmp_path, args, code, word):
    seeded(tmp_path)  # B14/B18 merge seam: `new` issues the id and judges the owns path, so both stand before the call
    put(tmp_path, "a.py", b"")
    got, out = run("dispatch.py", args + ["--owns", str(tmp_path).replace("\\", "/") + "/a.py"], tmp_path)
    assert got == code and word in out
    assert any(x["event"] == "prepare" for x in jlines(tmp_path)) == (code == 0)  # D-4: a carry refusal writes nothing


@pytest.mark.parametrize("line,word", [
    ("skipped -- class fix", "ok"), ("A1 -- none", "ok"), ("A1 -- XX-1", "ledgers unreadable"), ("typed by hand", "not `<card> --")])
def test_dispatch_check_carry_ids(tmp_path, line, word):
    text = full(tmp_path).replace("carry: A1 -- skipped: s", "carry: " + line)
    assert word in run("dispatch.py", ["check", "-"], tmp_path, text.encode())[1]


def new(root, owns, session="s1", extra=(), role="builder"):
    r = str(root).replace("\\", "/")
    for o in owns:  # B18 (d): an owns path exists unless the row marks it (new)
        if not o.endswith(" (new)"):
            os.makedirs(r + "/" + o, exist_ok=True)
    args = BASE + ["--owns"] + [r + "/" + o for o in owns] + list(extra)
    args[args.index("--session") + 1], args[2] = session, role  # a repeated single-value flag is refused
    return run("dispatch.py", args, root)


def jlines(root):
    return [json.loads(x) for f in sorted((root / "logs" / "journal").glob("*.jsonl")) for x in f.read_text().splitlines()]


# expected from: card B14 as amended by D-4 (the id comes from `dispatch.py new` and its `prepare` line; a refusal writes nothing;
# the launch line names a prepared, not closed id; the open list shows <task>@<session>, PREPARED with its age; K1, K2, K17)
def test_prepare_then_dispatch_flow(tmp_path):
    seeded(tmp_path)
    t9 = re.match(r"task: (t-9[A-Z]{3})\n", new(tmp_path, ["a"])[1]).group(1)  # K1, N5: the number as before, a tag after it
    assert re.match(r"task: t-10[A-Z]{3}\n", new(tmp_path, ["b"], "s2")[1])
    got, out = new(tmp_path, ["a/sub"], "s3")  # inside the area t-9 holds: refused naming the holder, nothing written
    assert got == 1 and ("held: a/sub by %s (open)" % t9) in out and len(jlines(tmp_path)) == 3
    assert new(tmp_path, ["c"], "s3")[0] == 0 and len(jlines(tmp_path)) == 4  # the refused request left no line behind
    p = jlines(tmp_path)[0]
    assert (p["event"], p["issued"], p["role"], p["dod"]) == ("prepare", True, "builder", "`python -B x.py`")
    assert p["owns"] == ["a"] and (t9 + "@s1 PREPARED 0 min") in run("journal.py", ["open"], tmp_path)[1]
    assert jw(tmp_path, "dispatch", "h", "t-99", "s4")[0] == 2
    assert jw(tmp_path, "dispatch", "role:critic h", t9, "s4")[0] == 0 and "issued" not in [x for x in jlines(tmp_path) if x["event"] == "dispatch"][0]
    assert jw(tmp_path, "dispatch", "role:critic h", t9, "s4")[0] == 0  # a next attempt of a dispatched id (a critic's: no --run owed)
    assert t9 + "@s4\n" in run("journal.py", ["open"], tmp_path)[1]
    assert "already closed" not in jw(tmp_path, "accept", "first", t9, "s4")[1]
    assert "written; the task was already closed by s4.jsonl:3: first" in jw(tmp_path, "accept", "second", t9, "s4")[1]  # K17: written, shown, exit 0
    for late in ("", "reject"):  # t-2133 F4: never reopened; N2: a late reject after the accept reopens nothing either
        assert not late or jw(tmp_path, late, "late", t9, "s4", more=["--cause", "spec"])[0] == 0
        for door in (jw(tmp_path, "dispatch", "h", t9, "s4"), new(tmp_path, ["a"], "s4", ["--task", t9])):
            assert door[0] == 2 and "accepted work is never reopened" in door[1]
    assert new(tmp_path, ["z"], extra=["--task", "t-99"])[0] == 2 and len(jlines(tmp_path)) == 9


# expected from: card B14 D-4 items 4 and 6 (a prepare holds an id, runs nothing; a closed task frees its area; a reject
# reopens the id for a retry) and COORDINATOR Acceptance (accepted work is never reopened)
def test_prepare_never_demotes_a_live_task_and_reject_frees_the_area(tmp_path):
    seeded(tmp_path)
    got, out = new(tmp_path, ["a"])
    t9 = re.match(r"task: (t-9[A-Z]{3})\n", out).group(1)
    assert got == 0 and jw(tmp_path, "dispatch", "role:builder h", t9)[0] == 0 and jw(tmp_path, "return", "r", t9)[0] == 0
    assert new(tmp_path, ["r.md"], extra=["--task", t9], role="critic")[0] == 0 and (t9 + "@s1 RESULT PENDING") in run("journal.py", ["open"], tmp_path)[1]
    got, out = new(tmp_path, ["a"], "s2")  # t-2133 N1: the critic's re-prepare (r.md) keeps the builder's a held
    assert got == 1 and ("held: a by %s (open)" % t9) in out
    assert jw(tmp_path, "reject", "failure_class: tooling; launch failed: x", t9, more=["--cause", "tooling"])[0] == 0
    assert new(tmp_path, ["c"], "s2", ["--task", t9])[0] == 0 and new(tmp_path, ["a"], "s2")[0] == 0  # the retry id; a stays free (N1)


def test_journal_incomplete_no_note_no_git_no_session(tmp_path):
    put(tmp_path, "logs/journal/o.jsonl", b'{"ts": "x", "task": "t-1", "event": "dispatch"}\n{"ts": "y", "task": "t-1", "event": "accept"}\n{broken\n')
    got, out = jw(tmp_path, "accept", "x", "t-1")
    assert got == 2 and "--run is required: journal incomplete: unparsable line 3" in out  # t-9118 F2 i: was a late accept written; an unread line may hold the builder
    assert "judged on an incomplete journal: unparsable line 3 in o.jsonl" in jw(tmp_path, "dispatch", "h", "t-1")[1]
    got, out = run("journal.py", ["--event", "refuse", "--note", "n", "--session", "s"], tmp_path, env={"PATH": ""})  # no git at all
    assert got == 0 and "worktree not judged" in out
    got, out = run("dispatch.py", BASE[:3] + BASE[5:] + ["--owns", str(tmp_path).replace("\\", "/") + "/a"], tmp_path)
    assert got == 2 and "no session id" in out


def test_new_says_unread_worktrees_once(tmp_path):  # t-2133 N4: no git -> said, never a silent root; one worktree list per new
    seeded(tmp_path)
    got, out = run("dispatch.py", BASE + ["--owns", "a (new)"], tmp_path, env={"PATH": ""})
    assert got == 0 and out.count("worktrees not read: ") == 1


def test_concurrent_new_issues_distinct_ids(tmp_path):
    seeded(tmp_path)
    ps = [subprocess.Popen([sys.executable, "-B", os.path.join(T, "dispatch.py"), "--root", str(tmp_path)] + BASE[:4] + ["s%d" % i]
                           + BASE[5:] + ["--owns", "a%d (new)" % i], stdout=subprocess.DEVNULL) for i in range(8)]
    assert [p.wait(timeout=90) for p in ps] == [0] * 8 and len({x["task"] for x in jlines(tmp_path) if x["event"] == "prepare"}) == 8


# expected from: t-2133 F1 and the Lead's decision (owns stored repo-relative; a worktree path is accepted from the main root;
# --worktree-base prints <dir>/<issued id>/<path>; a worktree root is refused before an id is issued); t-2133 N3: a worktree
# nested in the root (.claude/worktrees) is its own base
@pytest.mark.parametrize("wt", ["w", "m/.claude/worktrees/w1"])
def test_owns_of_a_worktree_builder(tmp_path, wt):
    repo(tmp_path / "m")
    subprocess.run(["git", "-C", str(tmp_path / "m"), "worktree", "add", "-q", str(tmp_path / wt), "-b", "w/x"], check=True, capture_output=True)
    seeded(tmp_path / "m")
    put(tmp_path / "m", "forge/x.py", b"")  # B18 (d): the owns path exists in the main root (a worktree is cut from it)
    own =["--owns", str(tmp_path / wt / "forge" / "x.py").replace("\\", "/")]
    got, out = run("dispatch.py", BASE + own + ["--worktree-base", "C:/wt"], tmp_path / "m")
    assert got == 0 and re.search(r"C:/wt/t-9[A-Z]{3}/forge/x.py", out) and [x for x in jlines(tmp_path / "m") if x["event"] == "prepare"][0]["owns"] == ["forge/x.py"]
    got, out = new(tmp_path / "m", ["forge"], "s2")  # held by t-9 across worktrees: the paths compare repo-relative
    assert got == 1 and re.search(r"held: forge by t-9[A-Z]{3} \(open\)", out)
    got, out = run("dispatch.py", BASE + own, tmp_path / wt)
    assert got == 2 and "linked worktree" in out and "task:" not in out and len(jlines(tmp_path / "m")) == 2


def repo(root):
    root.mkdir()
    for c in (["init", "-q"], ["-c", "user.email=a@b", "-c", "user.name=n", "commit", "-q", "--allow-empty", "-m", "x"]):
        subprocess.run(["git", "-C", str(root)] + c, check=True, capture_output=True)


# expected from: card B14 rule 1 and K16 (the first issue is seeded from the journal, the tracked files and --seed-from; the
# refusals name their door; a seed passed after the first issue is ignored with a line) and t-1966 F7
@pytest.mark.parametrize("tracked,jour,seed,code,words", [
    (70, 30, 50, 0, ['"task": "t-71%s"' % TAG1, "largest t-70 from tracked files"]),
    (10, 30, 90, 0, ['"task": "t-91%s"' % TAG1, "largest t-90 from "]),
    # the largest id sits on a broken line: B18 (e) a broken journal is incomplete, `new` exits 1 and writes nothing (no note to read)
    (10, 80, 50, 1, ["task: (not issued: refused)", "held owns not judged: journal incomplete"]),  # L-90: no id on a refusal
    (10, 81, 50, 0, ['"task": "t-82%s"' % TAG1, "largest t-81 from journal"]),  # t-9118 F11: the label of a complete line (jour != 80)
    (70, 30, None, 2, ["first issue: pass --seed-from"]),
    (70, 30, "absent", 2, ["wrong path?"]),
    (70, 30, "empty", 2, ["holds no t-<digits>"]),
    (None, 30, 50, 2, ["git cannot list the tracked files"]),
])
def test_journal_first_issue(tmp_path, tracked, jour, seed, code, words):
    root = tmp_path / "r"
    repo(root) if tracked else root.mkdir()
    keyed(root)
    if tracked:
        put(root, "forge/spec.md", b"(t-%d) /t-3/ xt-999 backlog-audit-20261101" % tracked)  # t-2133 F2: only the first two are ids
        subprocess.run(["git", "-C", str(root), "add", "."], check=True, capture_output=True)
    # a complete journal line holds t-30 (rows 0, 1: B18 (e) judges a broken one incomplete); row 2 keeps its broken line
    put(root, "logs/journal/j.jsonl", b"{broken t-%d\n" % jour if jour == 80 else
        b'{"ts": "2026-11-25T10:00:00Z", "task": "t-%d", "event": "refuse", "note": "n"}\n' % jour)
    put(tmp_path, "seed/old.jsonl", b"{}" if seed == "empty" else b"t-%d" % (seed if isinstance(seed, int) else 5))
    args = BASE + ["--owns", str(root).replace("\\", "/") + "/x (new)"] + (
        [] if seed is None else ["--seed-from", str(tmp_path / ("no" if seed == "absent" else "seed"))])
    got, out = run("dispatch.py", args, root)
    assert got == code and all(w in out for w in words)
    if not code:  # the second issue: one higher, and the seed passed again is ignored with its line
        again = run("dispatch.py", [a.replace("/x (new)", "/y (new)") for a in args], root)[1]  # other owns: a repeated --owns extends (t-9753JGZ); the note holds `largest t-N`, N the first id - 1
        assert 'task": "t-%d%s"' % (int(re.search(r'"task": "t-(\d+)', out).group(1)) + 1, TAG1) in again and "seeded already: s1.jsonl:1" in again


# expected from: card B14 rule 4 and K6 (a root that is a linked worktree is refused; the main checkout's script run
# from a worktree cwd writes) and K10 (two `issued` lines of one id print a collision)
def test_journal_worktree_root_and_collision(tmp_path):
    repo(tmp_path / "m")
    subprocess.run(["git", "-C", str(tmp_path / "m"), "worktree", "add", "-q", str(tmp_path / "w"), "-b", "w/x"], check=True,
                   capture_output=True)
    got, out = run("journal.py", ["--event", "refuse", "--note", "n", "--session", "s"], tmp_path / "w")
    assert got == 2 and "linked worktree" in out and not (tmp_path / "w" / "logs").exists()
    assert run("journal.py", ["--event", "refuse", "--note", "n", "--session", "s"], tmp_path / "m", cwd=tmp_path / "w")[0] == 0
    for f in "ab":
        put(tmp_path, "logs/journal/%s.jsonl" % f, b'{"ts": "x", "task": "t-5", "event": "prepare", "issued": true}\n')
    assert "collision: t-5 issued in a.jsonl, b.jsonl" in run("journal.py", ["open"], tmp_path)[1]


PY = '"%s"' % sys.executable
B, C = "role:builder h", "role:critic h"


def rows(root, *evs):
    """Journal lines in the tool's form: (event, note) or (event, note, extra fields), all of task t-5."""
    put(root, "logs/journal/o.jsonl", "".join(e[1] + "\n" if e[0] == "!" else  # ("!", text): a raw, maybe broken, line
                                              json.dumps({"ts": "2026-11-25T10:00:%02dZ" % i, "task": "t-5", "event": e[0], "by": "lead",
                                                          "note": e[1], **(e[2] if len(e) > 2 else {})}) + "\n" for i, e in enumerate(evs)).encode())


# expected from: card B18 WITNESS, K1, F198 and t-1974 F1, F5, F7 (the window since the last accept; a red run is no witness; unread
# role needs the run; the tail merges stderr, replaces bad bytes, stays under 5 KB; the DoD line is printed, the accept written)
@pytest.mark.parametrize("evs,run_,code,words", [
    ([("dispatch", B)], "echo ok", 0, ['"exit": 0', '"tree"', '"head"', "ok"]),
    ([("dispatch", B)], "echo x && exit 1", 2, ["the run exited 1; a red run is no witness"]),
    ([("dispatch", B)], None, 2, ["--run is required"]),
    ([("dispatch", B), ("dispatch", C)], None, 2, ["--run is required"]),
    ([("dispatch", B), ("return", "r"), ("dispatch", C), ("reject", "x", {"cause": "spec"}), ("return", "r")], None, 2, ["--run is required"]),
    ([("dispatch", C)], None, 0, ['"accept"']),
    ([("dispatch", "h")], None, 2, ["--run is required"]),  # unread role: errs toward the witness
    ([("dispatch", B)], PY + " -c \"import sys; sys.stderr.buffer.write(b'E\\xff')\"", 0, ["E\ufffd", "non-UTF-8 bytes replaced"]),
    ([("dispatch", B)], PY + " -c \"import sys; sys.stdout.write('x\\n' * 10**6 + 'y' * 10**7 + '\\n')\"", 0, ["[trimmed 999981 of 1000001 lines]"]),
    ([("prepare", "p", {"role": "builder", "dod": "`echo a`"}), ("dispatch", B)], "echo b", 0, ["run differs from the dispatched DoD: echo a"]),
    ([("prepare", "p", {"role": "builder", "dod": "`echo  a`"}), ("dispatch", B)], "echo   a", 0, ["!differs", '"exit": 0']),
    ([("dispatch", B)], "echo b", 0, ["no dispatched DoD to compare"]),
    # t-9118 F2: an unknown never reads as `no builder` -- (i) a broken line, (ii) a builder prepare with no dispatch line, (iii) a
    # dispatch note with no role takes the latest prepare AT OR BEFORE it, so a later critic prepare relabels nothing
    ([("prepare", "p"), ("!", "{broken t-5")], None, 2, ["--run is required: journal incomplete"]),
    ([("prepare", "p", {"role": "builder"})], None, 2, ["--run is required"]),
    ([("prepare", "p", {"role": "builder"}), ("dispatch", "h"), ("return", "r"), ("prepare", "p2", {"role": "critic"})], None, 2, ["--run is required"]),
    # F4: the run itself takes the journal lock (a refuse of another task): the witness run holds no lock; F5: the DoD's first span
    ([("dispatch", B)], PY + " -c \"import subprocess as p, sys; sys.exit(p.run([sys.executable, '-B', '{J}', '--root', '{R}', '--event', "
                             "'refuse', '--note', 'n', '--task', 't-9', '--session', 's2'], timeout=20).returncode)\"", 0, ['"exit": 0']),
    ([("prepare", "p", {"role": "builder", "dod": "tests green: `echo x`"}), ("dispatch", B)], "echo x", 0, ["!differs"]),
    ([("dispatch", B)], PY + " -c \"print('a\\r'); print('b')\"", 0, ['"tail": "a\\nb"']),  # F12: no CR stored (a Windows run prints it)
])
def test_accept_witness(tmp_path, evs, run_, code, words):
    root = tmp_path / "r"
    repo(root)
    rows(root, *evs)
    run_ = run_ and run_.replace("{J}", os.path.join(T, "journal.py").replace("\\", "/")).replace("{R}", str(root).replace("\\", "/"))
    got, out = jw(root, "accept", "n", "t-5", by="lead", more=["--run", run_] if run_ else [])
    assert got == code and all((w[1:] not in out) if w[0] == "!" else (w in out) for w in words)
    f = root / "logs" / "journal" / "s1.jsonl"
    assert f.exists() == (code == 0)  # a refusal writes nothing
    if code == 0 and run_:
        w = json.loads(f.read_text().splitlines()[0])["witness"]
        assert w["exit"] == 0 and w["cmd"] == run_ and len(w["tail"]) < 5000 and re.fullmatch("[0-9a-f]{40}", w["head"])
        assert os.path.samefile(w["tree"], root)  # no worktree of w/t-5: --root


def test_an_accept_stores_no_secret(tmp_path):  # expected from: dispatch t-11421ZSB edge 2 (pre-commit refuses the journal that holds one)
    root, key = tmp_path / "r", "AKIA" + "Q" * 16
    repo(root)
    rows(root, ("dispatch", B))
    for note, run_ in (("see " + key, "echo x > ran"), ("n", "echo x > ran && echo " + key)):
        got, out = jw(root, "accept", note, "t-5", more=["--run", run_])
        assert got == 2 and "row fixture-key" in out and key not in out and not (root / "ran").exists()
    for event in ("defect_found", "session_end", "ask_owner"):  # finding F6: the other events typed by hand
        got, out = jw(root, event, "builder: " + key, "t-5")
        assert got == 2 and event + " refused" in out and key not in out
    show = PY + " -c \"print('AKIA' + 'Q' * 16); print('body' + chr(10) * 30)\""  # its line has left the last 20
    got, out = jw(root, "accept", "n", "t-5", more=["--run", show])
    assert got == 0 and "its output is not stored" in out and key not in out and "body" not in json.loads(
        (root / "logs/journal/s1.jsonl").read_text())["witness"]["tail"]
    (root / "bakery/s.yaml").write_text(json.dumps({"schema": "secret-patterns/2", "rows": [{
        "id": "header", "kind": "token_regex", "pattern": "(?m)^Authorization: .+", "what": "w", "ref": "^Bearer [$][A-Z]+$"}]}))
    for value, want in (("$TOKEN", 0), ("Qq", 2)):  # a reference is spared as the scan spares it, a value in one line is not
        got, out = jw(root, "return", "a\nAuthorization: Bearer %s\nb" % value, "t-5")
        assert got == want, out
    (root / "bakery/s.yaml").write_text("{")
    got, out = jw(root, "accept", "n", "t-5", more=["--run", "echo a"])
    assert got == 0 and "not judged for a secret" in out and "[withheld: the secret table cannot be read]" in out


def owns_repo(tmp_path, owns, branch, base=None, ahead=None, prep=True):
    root = tmp_path / "r"  # main and origin/main at `base`; w/t-1 with `branch` files (None deletes); origin/main moved on by `ahead`
    repo(root)

    def git(*a):
        subprocess.run(["git", "-C", str(root), "-c", "user.email=a@b", "-c", "user.name=n"] + list(a), check=True, capture_output=True)

    def commit(files):
        for p, c in files.items():
            (root / p).unlink() if c is None else put(root, p, c.encode())
        git("add", "-A", ".")
        git("commit", "-q", "-m", "c")
    commit(base or {"x": "1"})
    git("update-ref", "refs/remotes/origin/main", "HEAD")
    git("checkout", "-q", "-b", "w/t-1")
    commit(branch)
    git("checkout", "-q", "-")
    if ahead:
        commit(ahead)
        git("update-ref", "refs/remotes/origin/main", "HEAD")
        git("reset", "-q", "--hard", "HEAD~1")
    line = {"ts": "2026-11-25T10:00:00Z", "task": "t-1", "event": "prepare", "note": "p", "role": "critic", "owns": owns}
    put(root, "logs/journal/o.jsonl", (json.dumps(line) + "\n").encode() if prep else b"")
    return root


# expected from: forge/specs/20261202-code-held-build.md 2.3 (paths beyond the owns listed, a warning, the accept goes on; the base is
# origin/main; an owned directory and ` (new)` are inside; a rename into the owns lists the old path; no prepare line is said)
def test_accept_prints_owns_line(tmp_path):
    root = owns_repo(tmp_path, ["a.py"], {"a.py": "2", "n.py": "1"}, {"a.py": "1"}, {"o.txt": "1"})
    got, out = jw(root, "accept", "n", "t-1", more=["--run", "echo ok"])
    assert got == 0 and '"event": "accept"' in (root / "logs" / "journal" / "s1.jsonl").read_text()
    assert "owns check against origin/main: beyond the owns of t-1 (a warning; the accept goes on): n.py\n" in out
    assert "mechanism paths changed against origin/main: none\n" in out  # t-9233 R10: a fact after the owns line; n.py is no mechanism path


@pytest.mark.parametrize("kw,line", [
    (dict(owns=["d", "x.md (new)"], branch={"d/e/f.py": "1", "x.md": "2"}), "owns check against origin/main: nothing beyond the owns"),
    (dict(owns=["b/new.py"], base={"a/old.py": "1"}, branch={"a/old.py": None, "b/new.py": "1"}),
     "owns check against origin/main: beyond the owns of t-1 (a warning; the accept goes on): a/old.py"),
    (dict(owns=None, prep=False, branch={"a.py": "1"}), "owns check against origin/main: beyond the owns of t-1 (no prepare line) (a warning; the accept goes on): a.py"),
])
def test_owns_line(tmp_path, kw, line):
    import journal
    assert journal.owns_line(str(owns_repo(tmp_path, **kw)), "t-1") == line


def test_owns_line_git_failure_is_not_judged(tmp_path, monkeypatch):
    import journal
    monkeypatch.setattr(journal, "git_text", lambda *a, **k: (None, "git not found"))
    assert journal.owns_line(str(tmp_path), "t-1") == "owns check not judged: git not found"
    assert journal.mechanism_line(str(tmp_path), "t-1").startswith("mechanism paths changed: not listed (")


# expected from: forge/specs/20261202-dispatch-context-draft.md (plan t-9233) 3.2.8 and R9: the branch diff by the one list; records out
def test_mechanism_line_lists_the_branch_paths(tmp_path):
    import journal
    root = owns_repo(tmp_path, ["a.py"], {"forge/hooks/p.py": "1", "n.md": "1", "forge/worklist.yaml": "1"})
    keyed(root)  # untracked: the branch diff does not list it
    assert journal.mechanism_line(str(root), "t-1") == "mechanism paths changed against origin/main: forge/hooks/p.py (MECHANISM, MECH)"


# expected from: t-9118 F12, N5 (the --run child reads no stdin of the caller: an open pipe here, so a read would wait forever)
def test_accept_run_reads_no_stdin(tmp_path):
    repo(tmp_path / "r")
    rows(tmp_path / "r", ("dispatch", B))
    p = subprocess.Popen([sys.executable, "-B", os.path.join(T, "journal.py"), "--root", str(tmp_path / "r"), "--event", "accept", "--note",
                          "n", "--session", "s1", "--task", "t-5", "--by", "lead", "--run", PY + " -c \"import sys; sys.stdin.read()\""],
                         stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    try:
        assert p.wait(timeout=60) == 0, p.stdout.read()  # a hang guard (L-48): a stdin read would hang forever
    finally:
        p.kill()
        p.stdin.close()
        p.stdout.close()


# expected from: card B18 K7 and t-1974 F2 (the run's cwd is the linked worktree of w/<task>, head its HEAD; a prunable one is refused)
@pytest.mark.parametrize("gone", [False, True])
def test_accept_witness_in_the_tasks_worktree(tmp_path, gone):
    repo(tmp_path / "m")
    wt = tmp_path / "wt"
    git = lambda *a: subprocess.run(["git", "-C", str(tmp_path / "m")] + list(a), check=True, capture_output=True, text=True).stdout  # noqa: E731
    git("update-ref", "refs/heads/main", "HEAD")  # the scan's base with no origin/main is refs/heads/main; the init branch may be named otherwise
    git("worktree", "add", "-q", "-b", "w/t-5", str(wt))
    subprocess.run(["git", "-C", str(wt), "-c", "user.email=a@b", "-c", "user.name=n", "commit", "-q", "--allow-empty", "-m", "y"], check=True)
    if gone:
        __import__("shutil").rmtree(wt)
    rows(tmp_path / "m", ("dispatch", B))
    got, out = jw(tmp_path / "m", "accept", "n", "t-5", more=["--run", PY + " -c \"import os; print(os.getcwd())\""])
    if gone:
        assert got == 2 and "the task's tree is gone" in out
        return
    w = json.loads((tmp_path / "m" / "logs" / "journal" / "s1.jsonl").read_text().splitlines()[0])["witness"]
    assert got == 0 and os.path.samefile(w["tree"], wt) and os.path.samefile(w["tail"].splitlines()[-1], wt)
    assert w["head"] == subprocess.run(["git", "-C", str(wt), "rev-parse", "HEAD"], capture_output=True, text=True).stdout.strip()


# expected from: card B18 CAUSE and K2, K3 (a reject names one of four causes; --cause and --run only on their events; open prints the
# builder rejects of a task, a critic's not counted, an unread role counted and marked; `rejects` lists cause and role)
def test_reject_cause_and_builder_reject_count(tmp_path):
    for cause in (None, "bug"):
        got, out = jw(tmp_path, "reject", "x", "t-3", more=["--cause", cause] if cause else [])
        assert got == 2 and "spec, capability, recon, tooling" in out
    assert jw(tmp_path, "dispatch", "x", "t-3", more=["--cause", "spec"])[0] == 2 and jw(tmp_path, "dispatch", "x", "t-3", more=["--run", "x"])[0] == 2
    assert not list((tmp_path / "logs" / "journal").glob("*.jsonl")) if (tmp_path / "logs").exists() else True
    ev = lambda t, e, n, **x: {"ts": "2026-11-25T10:00:00Z", "task": t, "event": e, "note": n, **x}  # noqa: E731
    put(tmp_path, "logs/journal/o.jsonl", "".join(json.dumps(x) + "\n" for x in [
        ev("t-3", "dispatch", B), ev("t-3", "reject", "n", cause="spec"), ev("t-3", "dispatch", B), ev("t-3", "reject", "n", cause="tooling"),
        ev("t-3", "dispatch", B), ev("t-4", "dispatch", C), ev("t-4", "reject", "n", cause="recon"), ev("t-4", "dispatch", B),
        ev("t-6", "dispatch", "h"), ev("t-6", "reject", "n", cause="spec"), ev("t-6", "dispatch", C),
        # t-9118 F2 iii: a builder dispatch with no role, a reject, then a critic prepare: the reject stays a builder's
        ev("t-7", "prepare", "p", role="builder"), ev("t-7", "dispatch", "h"), ev("t-7", "reject", "n", cause="spec"),
        ev("t-7", "prepare", "p", role="critic")]).encode())
    out = run("journal.py", ["open"], tmp_path)[1]
    assert "t-3 rejects:2\n" in out and "t-4 rejects" not in out and "t-6 rejects:1?\n" in out and "t-7 rejects:1\n" in out
    assert run("journal.py", ["rejects", "t-3"], tmp_path)[1].splitlines() == ["o.jsonl:2 cause:spec role:builder", "o.jsonl:4 cause:tooling role:builder"]


# expected from: card B18 amends line (trim_lines and read_lines, one trimmer; width cut with `...`) and the unchanged CLI
def test_trim_lines_and_read_lines_width():
    import io
    sys.path.insert(0, T)
    import trim
    data = b"x" * 1000 + b"\n" + "\u00e9".encode() * 900 + b"\nok\nlast"
    cut5 = ["x" * 5 + "...", "é" * 5 + "..."]
    assert trim.trim_lines(trim.read_lines(io.BytesIO(data), 5), 3) == ["[trimmed 1 of 4 lines]", cut5[1], "ok", "last"]
    assert trim.trim_lines(trim.read_lines(io.BytesIO(data), 5), 3, ["^x"]) == ["[trimmed 0 of 4 lines]", cut5[0], cut5[1], "ok", "last"]


# expected from: record L-143 and the Lead's note of 08.12.2026 (every issue takes 1 + max of the journal, the work list, the
# owner words and the review file names; an absent source is 0, an unreadable one refuses; a measuring folder is no source)
@pytest.mark.parametrize("files,journal,want", [
    ({"forge/worklist.yaml": b"L-1 t-500 t-3"}, 10, "t-501"),
    ({"forge/specs/reviews/t-700-x.md": b"", "forge/worklist.yaml": b"t-600"}, 10, "t-701"),
    ({"forge/owner-words.yaml": b"see t-650", "forge/worklist.yaml": b"t-600"}, 10, "t-651"),
    ({"forge/worklist.yaml": b"t-5"}, 40, "t-41"),
    ({}, 10, "t-11"),  # absent sources are skipped
    ({"bakery/runs/x.md": b"t-9999", "forge/specs/reviews/20261113-t-9998.md": b""}, 10, "t-11"),
])
def test_issue_takes_clone_sources(tmp_path, files, journal, want):
    import journal as J
    keyed(tmp_path)
    for rel, data in files.items():
        put(tmp_path, rel, data)
    loaded = ([(None, "a.jsonl", 1, 't-%d' % journal, {"issued": True})], [], None)
    assert J.issue(str(tmp_path), None, loaded, "s1") == (want + J.tag_of("s1"), {"issued": True})


def test_issue_unreadable_source_refuses(tmp_path):
    import journal as J
    keyed(tmp_path)
    put(tmp_path, "forge/worklist.yaml", None)  # a folder where the file is read: present, not readable
    with pytest.raises(J.Refused, match="unreadable"):
        J.issue(str(tmp_path), None, ([(None, "a.jsonl", 1, "t-10", {"issued": True})], [], None), "s1")


# expected from: dispatch t-9638 edges (a return prints the next line; one on a closed task prints none; exit 0 both) and
# dispatch t-9692 F3 with the t-9696 F9 text (a return on a prepared task: the note in the merged output, no next line, exit 0)
@pytest.mark.parametrize("evs,want", [(["dispatch"], ["next"]), (["dispatch", "accept"], []), (["prepare"], ["note"])])
def test_journal_return_next_line(tmp_path, evs, want):
    put(tmp_path, "logs/journal/o.jsonl", "".join(json.dumps({"ts": "2026-11-25T10:00:00Z", "task": "t-1", "event": e, "note": "n"})
                                                 + "\n" for e in evs).encode())
    code, out = jw(tmp_path, "return", "r", task="t-1")
    texts = {"next": "next: accept or reject t-1, or it stays RESULT PENDING in journal.py open",
             "note": "return on prepared t-1: no dispatch line after its last prepare; the line is stored and changes no state. A return "
                     "of the round before is written before the next header of the task; a launch that was not recorded: record the "
                     "dispatch, then write this return again"}
    assert code == 0 and [k for k, v in texts.items() if v in out] == want


# expected from: L-61 (one `branch is in main` test) and git's merge-base --is-ancestor: exit 0 ancestor or equal, 1 not, else unknown
def test_branch_in_main_table(tmp_path):
    import journal
    root = str(tmp_path / "r")
    g = lambda *a: subprocess.run(["git", "-C", root, "-c", "user.email=a@b", "-c", "user.name=n"] + list(a), check=True, capture_output=True)
    os.mkdir(root)
    g("init", "-q", "-b", "other")
    g("commit", "-q", "--allow-empty", "-m", "a")
    assert journal.branch_in_main(root, "refs/heads/other")[0] is None  # no main yet
    g("branch", "main")
    g("branch", "old")
    g("commit", "-q", "--allow-empty", "-m", "b")
    g("branch", "ahead")
    assert journal.branch_in_main(root, "refs/heads/old") == (True, "") and journal.branch_in_main(root, "refs/heads/main") == (True, "")
    assert journal.branch_in_main(root, "refs/heads/ahead") == (False, "")
    got, why = journal.branch_in_main(root, "refs/heads/nope")
    assert got is None and why


@pytest.mark.parametrize("answer", [(True, ""), (False, ""), (None, "boom\nx")])
def test_callers_use_branch_in_main(tmp_path, monkeypatch, answer):  # L-61: both callers read the one helper
    import dispatch
    import journal
    sys.path.insert(0, os.path.join(os.path.dirname(T), "hooks"))
    import session_start as sst
    root = str(tmp_path)
    subprocess.run(["git", "-C", root, "init", "-q"], check=True, capture_output=True)
    subprocess.run(["git", "-C", root, "-c", "user.email=a@b", "-c", "user.name=n", "commit", "-q", "--allow-empty", "-m", "a"], check=True, capture_output=True)
    subprocess.run(["git", "-C", root, "branch", "w/t-1"], check=True, capture_output=True)
    monkeypatch.setattr(journal, "branch_in_main", lambda *a, **k: answer)
    monkeypatch.setattr(sst, "spent", lambda: False)
    view = ([("", "s-1.jsonl", "", "", {"event": "dispatch", "task": "t-1"})], "ok", {})
    state = sst.tree_state(root, {"branch": "refs/heads/w/t-1"}, view)
    want = {True: (False, None), False: (True, "branch not in main"), None: ("held owns not judged: git failed: boom", "state unknown: git failed: boom")}[answer[0]]
    assert (dispatch.in_main(root, "t-1"), state) == want


# expected from: N1 item 1 (the grammar) and test row: W-1, W-401KQZ valid; W-401KQ, W-401kqz, W-0KQZ malformed; tag_of is 3 A-Z, stable
def test_id_grammar_accepts_and_refuses():
    import journal
    ok = lambda p, t: re.fullmatch(journal.id_form(p), t) is not None  # noqa: E731
    assert [ok("W", t) for t in ("W-1", "W-401KQZ", "W-401KQ", "W-401kqz", "W-0KQZ", "W-401KQZA")] == [True, True, False, False, False, False]
    assert [ok("L", t) for t in ("L-12", "L-12ABC", "L-0", "L-12AB")] == [True, True, False, False]
    assert journal.tag_of("s1") == journal.tag_of("s1") and journal.tag_of("s1") != journal.tag_of("s2")
    assert re.fullmatch("[A-Z]{3}", journal.tag_of("a" * 128))


def test_id_grammar_next_id_counts_plain_and_tagged(monkeypatch):
    """expected from: N1 item 1: next_id = 1 + the largest number over ids of that prefix, plain or tagged; no session refuses."""
    import journal
    ids = ["W-3", "W-40KQZ", "D-99", "W-0X", "L-500"]
    assert journal.next_id("W", ids, "s1") == "W-41" + journal.tag_of("s1")
    monkeypatch.delenv("FORGE_SESSION", raising=False)
    with pytest.raises(journal.Refused):
        journal.next_id("W", ids, None)


# expected from: N1 item 2 + edge: the door names the main checkout of a linked worktree; a hio load that fails gives the literal
def test_door_names_main_checkout_and_falls_back(tmp_path, monkeypatch):
    import importlib.util
    import journal
    repo(tmp_path / "m")
    subprocess.run(["git", "-C", str(tmp_path / "m"), "worktree", "add", "-q", str(tmp_path / "w"), "-b", "w/d"], check=True, capture_output=True)
    got, out = run("journal.py", ["--event", "refuse", "--note", "n", "--session", "s"], tmp_path / "w")
    main = os.path.realpath(tmp_path / "m").replace(os.sep, "/")
    assert got == 2 and 'is a linked worktree: run python -B "%s/forge/tools/journal.py"' % main in out.replace(os.sep, "/")
    def boom(*a, **k):
        raise OSError("hio unreadable")
    monkeypatch.setattr(importlib.util, "spec_from_file_location", boom)
    assert journal.door(str(tmp_path / "w"), "words") == 'run python -B "<main checkout>/forge/tools/words.py" with the same arguments and no --root'


# expected from: draft N5 (t- ids across clones, Q4 (a)): `issue` returns t-<n><tag_of(session)>, n as before; ids_in reads tagged
# numbers; clone_ids reads t-<n><tag>-* review names; two issued lines of one tagged id are one collision line; plain ids stay valid
def test_issue_tagged_two_clones_same_number_different_tags(tmp_path, monkeypatch):
    import journal as J
    for c in ("c1", "c2"):  # two copies of one journal dir
        keyed(tmp_path / c)
        put(tmp_path / c, "logs/journal/a.jsonl", b'{"ts": "2026-11-25T10:00:00Z", "task": "t-7", "event": "prepare", "issued": true}\n')
    got = []
    for c, sess in (("c1", "s-one"), ("c2", "s-two")):
        loaded = J.load(str(tmp_path / c))
        got.append(J.issue(str(tmp_path / c), None, loaded, sess)[0])
    assert [re.fullmatch(r"t-8([A-Z]{3})", g).group(1) for g in got] == [J.tag_of("s-one"), J.tag_of("s-two")] and got[0] != got[1]
    monkeypatch.delenv("FORGE_SESSION", raising=False)
    with pytest.raises(J.Refused, match="session"):
        J.issue(str(tmp_path / "c1"), None, J.load(str(tmp_path / "c1")), None)  # no session: never an untagged id


def test_issue_tagged_ids_in_and_clone_ids(tmp_path):
    import journal as J
    assert J.ids_in("t-5 and t-12ABC, w/t-9XYZ-x, xt-99ABC, t-3") == 12 and J.ids_in("t-77abc") == 0  # a tag is capitals only; F6: a letter right after the number is a typo, not t-77
    put(tmp_path, "forge/specs/reviews/t-700KQZ-plan.md", b"")
    put(tmp_path, "forge/specs/reviews/t-650-old.md", b"")
    put(tmp_path, "forge/worklist.yaml", b"t-600ABC")
    assert J.clone_ids(str(tmp_path), False) == {"forge/worklist.yaml": 600, "forge/owner-words.yaml": 0, "forge/specs/reviews": 700}


# expected from: the Lead's ruling F6 (t-9741): a letter or digit right after the id is no id; t-9KQZ-plan and t-9KQZ@k are
def test_tid_has_a_right_hand_guard():
    import journal as J
    assert [J.TID.findall(x) for x in ("t-9KQ", "t-9KQZW", "t-9KQZ-plan", "t-9KQZ@k", "t-9 x", "t-9.", "t-9Ж")] == [[], [], ["9"], ["9"], ["9"], ["9"], []]  # F9: a non-ASCII letter ends no id either


def test_issue_tagged_collision_is_two_issued_lines_of_one_whole_id(tmp_path):
    import journal as J
    row = lambda f, t: (None, f, 1, "", {"issued": True, "task": t})
    assert J.collisions([row("a.jsonl", "t-9KQZ"), row("b.jsonl", "t-9KQZ")]) == ["collision: t-9KQZ issued in a.jsonl, b.jsonl"]
    assert J.collisions([row("a.jsonl", "t-9KQZ"), row("b.jsonl", "t-9ABC"), row("c.jsonl", "t-9")]) == []  # same number, other tag: no clash


T0 = 1_800_000_000  # the start second of the fake clock; a row's `ts` is read as an offset from it


class Clock:
    """journal's `time`, replaced: a sleep moves the counter and, unless stuck, the wall clock. No row really waits."""
    strftime = staticmethod(time.strftime)

    def __init__(self, stuck):
        self.now, self.ticks, self.stuck = T0 + 0.25, 0.0, stuck

    def gmtime(self):
        return time.gmtime(self.now)

    def monotonic(self):
        return self.ticks
    time = monotonic

    def sleep(self, d):
        self.ticks, self.now = self.ticks + d, self.now + (0 if self.stuck else d)
        assert self.ticks < 5, "the wait has no cap"  # a runaway loop fails its row, it never hangs the file


def at(off, event, task="t-1"):
    return (json.dumps({"ts": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(T0 + off)), "task": task, "event": event, "note": "n"})
            + "\n").encode()


# expected from: forge/specs/20261226-writers-protocol-spec-fixes.md section 2 (card C1, fix-stamp), its table of rows
@pytest.mark.parametrize("seed,act,stuck,want", [
    ({"zz": at(-2, "prepare") + at(-1, "dispatch") + at(0, "reject")}, "prepare", False, 1),
    ({}, "accept", False, 1),
    ({"zz": at(0, "prepare")}, "defect_found", True, 0),
    ({"zz": b"{broken\n" + at(0, "prepare")}, "defect_found", False, 1),
    ({"aa": at(0, "prepare")}, "defect_found", False, 0),
    ({"zz": at(0, "prepare", "t-2")}, "defect_found", False, 0),
    ({"zz": at(0, "refuse", "")}, "refuse", False, 0),
    ({"zz": at(5, "prepare")}, "defect_found", False, 0),
])
def test_stamp_never_shares_a_second(tmp_path, monkeypatch, seed, act, stuck, want):
    import journal as J
    put(tmp_path, "logs/journal/aa.jsonl", at(-5, "prepare"))  # t-1 is issued (t-11411ZSB); a seed of aa replaces it
    for session, data in seed.items():
        put(tmp_path, "logs/journal/%s.jsonl" % session, data)
    clock = Clock(stuck)
    monkeypatch.setattr(J, "time", clock)
    if act == "prepare":  # the road of dispatch.py::prepared: its namespace, held, the id it issued
        ns = argparse.Namespace(root=str(tmp_path), event=act, note="prepared: builder t-1", task="t-1", by="lead",
                                session="aa", role="builder", owns=["a"], dod="`x`")
        code = J.write(ns, held=True, issued=("t-1", {}))
    else:
        if act == "accept":  # another session writes while the accept is still judging, before the lock
            monkeypatch.setattr(J, "secret_gate", lambda root, task: put(tmp_path, "logs/journal/zz.jsonl", at(0, "prepare")))
        code = J.main(["--root", str(tmp_path), "--event", act, "--note", "builder: x", "--by", "lead", "--session", "aa"]
                      + ([] if act == "refuse" else ["--task", "t-1"]))
    line = json.loads((tmp_path / "logs" / "journal" / "aa.jsonl").read_text().splitlines()[-1])
    assert code == 0 and calendar.timegm(time.strptime(line["ts"], "%Y-%m-%dT%H:%M:%SZ")) - T0 == want
    assert clock.ticks <= 1.02 + 1e-9  # the wait is capped at 1 s (one 0.02 step over at most)
    if act == "prepare":
        assert J.states(J.load(str(tmp_path))[0])["t-1"] == "prepared"
