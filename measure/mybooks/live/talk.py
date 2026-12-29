# card: L-329JGZ
"""A harness whose input stays open: each new *.md of the --say folder goes in as one stream-json user line.
talk.py --cwd <folder> --say <folder> --out <raw file> -- <harness argv>
The raw file holds the harness's output, each line after its UTC time and a tab. The input closes when a file `end`
appears in --say or after CAP seconds; the exit code is the harness's."""
import argparse
import datetime
import json
import subprocess
import sys
import threading
import time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "tools"))
from arm import resolve_exe  # a bare `claude` starts the same install as in the measured arms (t-10796IMT)

CAP = 1800


def feed(stdin, say):
    """One user line for each new say file, in name order; then the input closes."""
    sent, deadline = set(), time.monotonic() + CAP
    try:
        while True:
            # read before the folder is listed: a word that comes together with `end` still goes
            last = (say / "end").exists() or time.monotonic() > deadline
            for path in sorted(say.glob("*.md")):
                try:
                    text = "" if path.name in sent else path.read_text(encoding="utf-8-sig", errors="replace").strip()
                except OSError:  # held by the program writing it: the next round reads it
                    continue
                if text:  # an empty file is one still being written
                    line = {"type": "user", "message": {"role": "user", "content": text}}
                    stdin.write((json.dumps(line, ensure_ascii=False) + "\n").encode("utf-8"))
                    stdin.flush()
                    sent.add(path.name)
            if last:
                break
            time.sleep(0.5)
    except OSError:  # the harness ended and the pipe is closed
        pass
    finally:
        try:
            stdin.close()
        except OSError:
            pass


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    for flag in ("--cwd", "--say", "--out"):
        ap.add_argument(flag, required=True)
    ap.add_argument("harness", nargs="+")
    a = ap.parse_args(argv)
    with open(a.out, "wb") as raw:
        command = [resolve_exe(a.harness[0])] + a.harness[1:] + ["--input-format", "stream-json"]
        child = subprocess.Popen(command, cwd=a.cwd, stdin=subprocess.PIPE, stdout=subprocess.PIPE)
        threading.Thread(target=feed, args=(child.stdin, Path(a.say)), daemon=True).start()
        for line in child.stdout:
            stamp = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%S.%fZ")
            raw.write(stamp.encode("ascii") + b"\t" + line)
            raw.flush()  # a killed run keeps what it had
    return child.wait()


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
