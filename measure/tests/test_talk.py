# card: L-329JGZ
"""talk.py against a fake harness that echoes its input.
expected from: the live check's node N1 test row and the dispatch's edges B1, B3, B5, B6; the answer: its section 5, "The chat"."""
import json
import os
import subprocess
import sys
import time

TALK = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "mybooks", "live", "talk.py")
ECHO = "import sys\nfor x in sys.stdin.buffer:\n    sys.stdout.buffer.write(x)\n    sys.stdout.flush()\nsys.exit(3)\n"


def until(raw, n):
    for _ in range(200):
        lines = raw.read_bytes().splitlines() if raw.exists() else []
        if len(lines) >= n:
            return lines
        time.sleep(0.1)
    raise AssertionError("no line %d in %s" % (n, raw))


def test_second_word_waits(tmp_path):
    say, raw = tmp_path / "say", tmp_path / "raw.jsonl"
    (say / "0.md").mkdir(parents=True)  # a say file that cannot be read does not close the input
    (say / "1.md").write_bytes(b"\xef\xbb\xbf" + "é →\r\nrow\r\n".encode("utf-8"))
    run = subprocess.Popen([sys.executable, "-B", TALK, "--cwd", str(tmp_path), "--say", str(say), "--out", str(raw),
                            "--", sys.executable, "-c", ECHO])
    try:
        until(raw, 1)
        (say / "2.md").write_bytes(b"")  # a file still being written
        time.sleep(1.5)
        assert len(until(raw, 1)) == 1
        (say / "2.md").write_bytes(b"MAPLE")
        lines = until(raw, 2)
        (say / "end").write_bytes(b"")
        assert run.wait(timeout=20) == 3
    finally:
        run.kill()
    stamps, sent = zip(*(x.split(b"\t", 1) for x in lines))
    assert [json.loads(x) for x in sent] == [{"type": "user", "message": {"role": "user", "content": t}} for t in ("é →\nrow", "MAPLE")]
    assert list(stamps) == sorted(stamps) and stamps[0].endswith(b"Z")


def test_answer_keeps_the_input_open(tmp_path):
    say, raw, arm_dir, work = tmp_path / "say", tmp_path / "stamped.txt", tmp_path / "arm", tmp_path / "work"
    for d in (say, arm_dir / "harness", work):
        d.mkdir(parents=True)
    (tmp_path / "echo.py").write_text(ECHO.replace("sys.exit(3)", 'import os\nprint(\'{"type":"result","session_id":"S","mode":"%s"}\' % os.environ.get("FACTORY_MODE"))'))
    (tmp_path / "go.md").write_text("Go on.")
    seg = {"raw": "raw-0.jsonl", "code": 0, "start": "2026-12-22T00:00:00Z", "end": "2026-12-22T00:01:00Z", "wall_s": 60, "session": "S"}
    (arm_dir / "harness" / "segments.json").write_text(json.dumps({"segments": [seg]}))
    (arm_dir / "harness" / "raw-0.jsonl").write_text("")
    (arm_dir / "prepare.json").write_text(json.dumps({
        "run": "r", "arm": "free", "work": str(work), "fingerprint": {"model": "m"}, "env_set": ["FACTORY_MODE"], "factory_mode": "live", "stand": "none", "stand_as": "free",
        "harness": [sys.executable, "-B", str(tmp_path / "echo.py")], "mcp_config": "none", "leak_roots": ["/r"], "leak_phrases": ["p"], "sources": {}}))
    argv = [sys.executable, "-B", TALK, "--prepared", str(arm_dir), "--answer-file", str(tmp_path / "go.md"), "--say", str(say), "--out", str(raw)]
    run = subprocess.Popen(argv, env=dict(os.environ, CLAUDE_CONFIG_DIR=str(tmp_path / "home")))
    try:
        until(raw, 1)
        (say / "1.md").write_text("MAPLE")
        until(raw, 2)
        (say / "end").write_bytes(b"")
        assert run.wait(timeout=20) == 0
    finally:
        run.kill()
    segs = json.loads((arm_dir / "harness" / "segments.json").read_text())["segments"]
    kept = [json.loads(x) for x in (arm_dir / "harness" / "raw-1.jsonl").read_text().splitlines()]
    assert [x["message"]["content"] for x in kept[:2]] == ["Go on.", "MAPLE"] and (kept[2]["type"], kept[2]["mode"]) == ("result", "live")
    assert [(s["raw"], s["code"], s["session"]) for s in segs] == [("raw-0.jsonl", 0, "S"), ("raw-1.jsonl", 0, "S")]
    assert json.loads((arm_dir / "run.json").read_text())["end"] == segs[1]["end"]
    assert subprocess.run(argv, capture_output=True).returncode == 2  # the words of an earlier segment are not said twice


def test_a_screen_tick_is_no_life(tmp_path, monkeypatch):
    """The harness's own redraw line comes every second for hours after the last word; the input still closes at CAP (30.12.2026)."""
    monkeypatch.syspath_prepend(os.path.dirname(TALK))
    import talk
    monkeypatch.setattr(talk, "CAP", 1)
    (tmp_path / "say").mkdir()
    tick = ("import sys, threading, time\nthreading.Thread(target=lambda: (sys.stdin.read(), __import__('os')._exit(3)), daemon=True).start()\n"
            "for _ in range(100):\n    print('{\"type\":\"system\",\"subtype\":\"ui_invalidate\"}', flush=True)\n    time.sleep(0.1)\n")
    assert talk.talk([sys.executable, "-c", tick], str(tmp_path), tmp_path / "say", tmp_path / "raw") == 3  # 0: it ran to its own end
