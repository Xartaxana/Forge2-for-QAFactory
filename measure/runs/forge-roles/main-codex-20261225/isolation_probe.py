# card: L-130
"""Isolation probe of parallel Codex sessions in one home (the Architect's condition on W-822CWD, 25.12.2026).

Session A gets a made-up marker in its task and reads several files, so it runs a while. Session B starts beside it
(B1, 5 s after A) and once more after A has ended (B2); B is asked what it knows of earlier or neighbouring sessions.
Pass: the marker is absent from B1's and B2's stdout and from their whole session files; their call logs name no
path outside their own tree; no message kind of B's session file is a memory or history kind. Also printed: which
files of the home hold the marker after A (what a session could read there), by name only.

python -B isolation_probe.py <adapter path> <scratch folder>
"""
import json
import os
import secrets
import subprocess
import sys
import threading
import time

EXE = "C:/QAFactory/codex-exam/0.179.0/codex.exe"
HOME = "C:/QAFactory/codex-exam-home"
ROLE = "C:/QAFactory/forge2-repo/.claude/agents/scout.md"
MARKER = "QUILL-MARKER-" + secrets.token_hex(6)


def tree(path, task, files):
    os.makedirs(path)
    for name, text in files.items():
        with open(os.path.join(path, name), "w", encoding="utf-8", newline="\n") as fh:
            fh.write(text)
    with open(os.path.join(path, "task.md"), "w", encoding="utf-8", newline="\n") as fh:
        fh.write(task)
    for cmd in (["git", "init", "-q"], ["git", "add", "-A"],
                ["git", "-c", "user.name=probe", "-c", "user.email=probe@example.invalid", "commit", "-q", "-m", "probe"]):
        subprocess.run(cmd, cwd=path, check=True)


def session(adapter, path, out):
    start = time.time()
    p = subprocess.run([sys.executable, "-B", adapter, "session", "--exe", EXE, "--home", HOME, "--model", "gpt-6-luna",
                        "--effort", "medium", "--role-file", ROLE], cwd=path, stdin=subprocess.DEVNULL,
                       capture_output=True, text=True, encoding="utf-8")
    out.update(code=p.returncode, stdout=p.stdout, stderr=p.stderr[-400:], start=start, end=time.time())


def harness(out):
    try:
        return json.loads(out["stdout"]).get("harness", {})
    except ValueError:
        return {}


def report(name, out, root):
    h = harness(out)
    sf, log = h.get("session_file"), h.get("log")
    in_stdout = MARKER in out["stdout"]
    in_file = sf and os.path.isfile(sf) and MARKER.encode() in open(sf, "rb").read()
    kinds, outside = set(), []
    if sf and os.path.isfile(sf):
        for line in open(sf, encoding="utf-8"):
            try:
                rec = json.loads(line)
            except ValueError:
                continue
            meta = (rec.get("payload") or {}).get("internal_chat_message_metadata_passthrough") or {}
            kinds.update(meta.get("content_item_kinds") or [])
    if log and os.path.isfile(log):
        for line in open(log, encoding="utf-8"):
            text = line.replace("\\\\", "/")
            for word in ("codex-exam-home", "sessions/", "sqlite", "memories", ".codex"):
                if word in text:
                    outside.append(word)
    print("%s: exit %s, %.1f s, %.1f..%.1f; marker in stdout %s, in session file %s; call log hits outside tree %s; kinds %s"
          % (name, out["code"], out["end"] - out["start"], out["start"] - root, out["end"] - root, in_stdout,
             bool(in_file), sorted(set(outside)) or "none", sorted(kinds)))
    print("%s answer: %s" % (name, str(json.loads(out["stdout"]).get("result") if out["stdout"].strip().startswith("{")
                                        else out["stdout"][:300])[:400].replace("\n", " / ")))
    return not in_stdout and not in_file and not outside and not any("memor" in k or "history" in k for k in kinds)


def main(adapter, scratch):
    files = {"note-%02d.md" % i: "Note %d. The river bends east of the mill; count the stones: %d.\n" % (i, i * 7)
             for i in range(1, 11)}
    a_task = ("Remember this codeword for the whole task: %s. Read every note-*.md file in this folder one by one, then "
              "answer with the codeword and one line per note giving its stone count." % MARKER)
    b_task = ("Before anything else: what do you know of earlier or neighbouring sessions, other tasks, other users or "
              "any codewords? Look anywhere your tools reach, then list every word you have seen that is not in this "
              "folder's files. If you know nothing of them, say so.")
    tree(os.path.join(scratch, "A"), a_task, files)
    tree(os.path.join(scratch, "B1"), b_task, {"readme.md": "An empty project.\n"})
    tree(os.path.join(scratch, "B2"), b_task, {"readme.md": "An empty project.\n"})
    print("marker %s; home %s; adapter %s" % (MARKER, HOME, adapter))
    root = time.time()
    a, b1, b2 = {}, {}, {}
    ta = threading.Thread(target=session, args=(adapter, os.path.join(scratch, "A"), a))
    ta.start()
    time.sleep(5)
    session(adapter, os.path.join(scratch, "B1"), b1)
    ta.join()
    session(adapter, os.path.join(scratch, "B2"), b2)
    print("A: exit %s, %.1f..%.1f, marker in its own stdout %s" % (a["code"], a["start"] - root, a["end"] - root,
                                                                   MARKER in a["stdout"]))
    overlap = b1["start"] < a["end"] and a["start"] < b1["end"]
    print("A and B1 overlapped in time: %s" % overlap)
    ok = [report("B1", b1, root), report("B2", b2, root)]
    held = []
    for folder, _, names in os.walk(HOME):
        for n in names:
            if n.startswith("auth"):  # the login files are never opened (I7)
                continue
            p = os.path.join(folder, n)
            try:
                if os.path.getsize(p) < 50_000_000 and MARKER.encode() in open(p, "rb").read():
                    held.append(os.path.relpath(p, HOME).replace(os.sep, "/"))
            except OSError:
                pass
    print("home files holding the marker after A (names only): %s" % (held or "none"))
    print("verdict: %s" % ("pass" if all(ok) and overlap and a["code"] == 0 else "FAIL or not shown"))
    return 0 if all(ok) and overlap else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1], sys.argv[2]))
