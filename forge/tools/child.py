# card: L-719ZSB
"""One program run to its end or to a cap, and at the cap ended with every child it started."""
import os
import signal
import subprocess


def run_child(argv, env, text, cap, err=subprocess.DEVNULL):
    """(exit code or None when it cannot start, stdout bytes, whether the cap ended it); the whole tree is ended.
    `err` is where stderr goes: subprocess.STDOUT joins it to the bytes returned."""
    try:
        child = subprocess.Popen(argv, env=env, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=err,
                                 start_new_session=os.name != "nt")
    except OSError:
        return None, b"", False
    out, capped = feed(child, text, cap)
    return child.returncode, out, capped


def feed(child, text, cap):
    try:
        out = child.communicate(text.encode("utf-8"), timeout=cap)[0]
        return out, False
    except subprocess.TimeoutExpired:
        return end(child), True


def end(child):
    """A child past its time ended with all it started; what its output still gives within 5 s. A grandchild that keeps a
    pipe open is waited for no longer. The child must have started in a session of its own, off Windows."""
    if os.name == "nt":
        subprocess.run(["taskkill", "/T", "/F", "/PID", str(child.pid)], capture_output=True)
    else:
        os.killpg(child.pid, signal.SIGKILL)
    try:
        return child.communicate(timeout=5)[0]
    except subprocess.TimeoutExpired:
        return b""
