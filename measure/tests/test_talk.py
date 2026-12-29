# card: L-329JGZ
"""talk.py against a fake harness that echoes its input.
expected from: the live check's node N1 test row and the dispatch's edges B1, B3, B5, B6."""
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
