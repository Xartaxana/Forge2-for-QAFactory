# card: L-677NVY
"""Run TLC, the TLA+ model checker, over the runs of a model folder (spike of L-677NVY: the id issue only).

tlc.py [--models D] [--jar P]   every run of D/runs.json, one line per run; exit 0 when each run ends with its expected exit
The jar is the pinned release named in runs.json (version, url, sha256): --jar P or FORGE_TLA_JAR names a file already
here, else it is downloaded to a temporary folder; either way its SHA-256 is checked before java starts, and a mismatch is
exit 2. A run whose `expect` is 12 is a control: TLC must find the violation (12 is TLC's exit for a broken invariant).
Exit: 0 every run as expected, 1 a run ended otherwise, 2 cannot judge (no java, no jar, a hash mismatch, a malformed list).
"""
import argparse
import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.request

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
MODELS = os.path.join(ROOT, "forge", "models", "writers")
TAIL = 30  # lines of TLC's output shown for a run that ended otherwise


def sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for block in iter(lambda: fh.read(1 << 20), b""):
            h.update(block)
    return h.hexdigest()


def jar_path(pin, given, tmp):
    path = given or os.environ.get("FORGE_TLA_JAR")
    if not path:
        path = os.path.join(tmp, "tla2tools.jar")
        with urllib.request.urlopen(pin["url"], timeout=120) as r, open(path, "wb") as out:
            shutil.copyfileobj(r, out)
    got = sha256(path)
    if got != pin["sha256"]:
        raise SystemExit("tlc: cannot judge: %s has sha256 %s, the pin of %s is %s" % (path, got, pin["version"], pin["sha256"]))
    return path


def run_one(java, jar, models, run, tmp):
    cmd = [java, "-XX:+UseParallelGC", "-cp", jar, "tlc2.TLC", "-config", run["config"], "-workers", "auto",
           "-metadir", os.path.join(tmp, "states-" + run["config"]), run["module"]]
    t = time.time()
    p = subprocess.run(cmd, cwd=models, capture_output=True, text=True, timeout=1800)
    ok = p.returncode == run["expect"]
    print("%s %s %s: exit %d, expected %d, %.1f s -- %s" % ("ok" if ok else "RED", run["module"], run["config"], p.returncode,
                                                             run["expect"], time.time() - t, run["says"]))
    if not ok:
        print("\n".join((p.stdout + p.stderr).splitlines()[-TAIL:]))
    return ok


def main(argv):
    ap = argparse.ArgumentParser()
    ap.add_argument("--models", default=MODELS)
    ap.add_argument("--jar")
    a = ap.parse_args(argv)
    java = shutil.which("java")
    if not java:
        print("tlc: cannot judge: no java on PATH (TLC runs on CI)")
        return 2
    with open(os.path.join(a.models, "runs.json"), encoding="utf-8") as fh:
        spec = json.load(fh)
    with tempfile.TemporaryDirectory() as tmp:
        jar = jar_path(spec["jar"], a.jar, tmp)
        results = [run_one(java, jar, a.models, r, tmp) for r in spec["runs"]]
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
