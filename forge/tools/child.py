# card: L-719ZSB
"""One program run to its end or to a cap, and at the cap ended with every child it started."""
import os
import signal
import subprocess


def run_child(argv, env, text, cap):
    """(exit code or None when it cannot start, stdout bytes, whether the cap ended it); the whole tree is ended."""
    group = {} if os.name == "nt" else {"start_new_session": True}
    try:
        child = subprocess.Popen(argv, env=env, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, **group)
    except OSError:
        return None, b"", False
    out, capped = feed(child, text, cap)
    return child.returncode, out, capped


def feed(child, text, cap):
    try:
        out = child.communicate(text.encode("utf-8"), timeout=cap)[0]
        return out, False
    except subprocess.TimeoutExpired:
        if os.name == "nt":
            subprocess.run(["taskkill", "/T", "/F", "/PID", str(child.pid)], capture_output=True)
        else:
            os.killpg(child.pid, signal.SIGKILL)
    try:
        return child.communicate(timeout=5)[0], True
    except subprocess.TimeoutExpired:
        return b"", True
