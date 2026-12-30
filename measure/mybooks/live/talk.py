# card: L-329JGZ
"""A harness whose input stays open: each new *.md of the --say folder goes in as one stream-json user line.
talk.py --cwd <folder> --say <folder> --out <raw file> -- <harness argv>
talk.py --prepared <arm folder> --answer-file <file> --say <folder> --out <raw file>
The raw file holds the harness's output, each line after its UTC time and a tab. The input closes when a file `end`
appears in --say or after CAP seconds with no line out and no word in; the exit code is the harness's.
The second form is `arm.py answer` with that open input: the answer goes first, as 0.md of --say; arm.py keeps the
segment and the run row as it does for its own."""
import argparse
import datetime
import json
import subprocess
import sys
import threading
import time
from pathlib import Path
from types import SimpleNamespace

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "tools"))
import arm  # resolve_exe: a bare `claude` starts the same install as in the measured arms (t-10796IMT)

CAP = 1800


def unsaid(say, sent):
    """(name, text) of each say file not sent yet, in name order; one that is empty or held by its writer waits for the next round."""
    for path in sorted(say.glob("*.md")):
        try:
            text = "" if path.name in sent else path.read_text(encoding="utf-8-sig", errors="replace").strip()
        except OSError:
            continue
        if text:
            yield path.name, text


def feed(stdin, say, heard):
    """One user line for each new say file; then the input closes."""
    sent, last = set(), False
    try:
        while not last:
            # read before the folder is listed: a word that comes together with `end` still goes
            last = (say / "end").exists() or time.monotonic() > heard[0] + CAP
            for name, text in unsaid(say, sent):
                line = {"type": "user", "message": {"role": "user", "content": text}}
                stdin.write((json.dumps(line, ensure_ascii=False) + "\n").encode("utf-8"))
                stdin.flush()
                sent.add(name)
                heard[0] = time.monotonic()
            time.sleep(0 if last else 0.5)
    except OSError:  # the harness ended and the pipe is closed
        pass
    finally:
        try:
            stdin.close()
        except OSError:
            pass


def talk(command, cwd, say, out, env=None):
    """The harness once, its lines stamped into `out` as they come; its exit code."""
    with open(out, "wb") as raw:
        child = subprocess.Popen(command + ["--input-format", "stream-json"], cwd=cwd, env=env, stdin=subprocess.PIPE, stdout=subprocess.PIPE)
        heard = [time.monotonic()]
        threading.Thread(target=feed, args=(child.stdin, Path(say), heard), daemon=True).start()
        for line in child.stdout:
            if b'"subtype":"ui_invalidate"' not in line[:200]:  # a screen tick, one a second even when nothing is at work
                heard[0] = time.monotonic()
            stamp = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%S.%fZ")
            raw.write(stamp.encode("ascii") + b"\t" + line)
            raw.flush()  # a killed run keeps what it had
    return child.wait()


def answer(a):
    """`arm.py answer`, its one harness call (the only one with input=) made by talk()."""
    def run(argv, **kw):
        if "input" not in kw:
            return subprocess.run(argv, **kw)
        (Path(a.say) / "0.md").write_bytes(kw["input"])
        code = talk(argv, kw["cwd"], a.say, a.out, kw["env"])
        return subprocess.CompletedProcess(argv, code, b"".join(x.split(b"\t", 1)[1] for x in open(a.out, "rb")))
    arm.subprocess = SimpleNamespace(**{**vars(subprocess), "run": run})
    return arm.main(["answer", "--prepared", a.prepared, "--answer-file", a.answer_file])


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    for flag in ("--say", "--out"):
        ap.add_argument(flag, required=True)
    for flag in ("--cwd", "--prepared", "--answer-file"):
        ap.add_argument(flag)
    ap.add_argument("harness", nargs="*")
    a = ap.parse_args(argv)
    if bool(a.prepared) == bool(a.harness) or bool(a.prepared) != bool(a.answer_file) or bool(a.harness) != bool(a.cwd):
        ap.error("either --cwd and a harness, or --prepared and --answer-file")
    if a.prepared and any(Path(a.say).iterdir()):
        ap.error("--say holds files of an earlier segment")
    return answer(a) if a.prepared else talk([arm.resolve_exe(a.harness[0])] + a.harness[1:], a.cwd, a.say, a.out)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
