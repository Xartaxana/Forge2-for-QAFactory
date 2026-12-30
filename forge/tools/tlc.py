# card: L-677NVY
"""Run TLC, the TLA+ model checker, over the runs of a model folder (L-677NVY: the parallel-writers protocol).

tlc.py [--models D] [--jar P] [--run NAME]   every run of D/runs.json (or the one named), one line per run
A row of runs.json is of one of two kinds. A `main` run must end with exit 0, TLC naming no invariant, its search at the
end (TLC's closing line with 0 states left on queue) and each action of its `fires` list made at least one step. A
`control` run must end with exit 12 (TLC's exit for a broken invariant) and TLC naming the row's `invariant` and no other.
The jar is the pinned release named in runs.json (version, url, sha256): --jar P or FORGE_TLA_JAR names a file already
here, else it is downloaded to a temporary folder; either way its SHA-256 is checked before java starts.
Exit: 0 every run as its row says, 1 a run ended otherwise, 2 cannot judge (no java, no jar, a hash mismatch, a malformed
list, an unknown run name, a run that did not start or ran over its cap).
"""
import argparse
import hashlib
import http.client
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.request

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
MODELS = os.path.join(ROOT, "forge", "models", "writers")
TAIL, SHOW, CAP_S = 30, 300, 600  # lines shown with no error, lines of a counterexample, seconds of one run
NEED = {"main": (0, "fires"), "control": (12, "invariant")}  # kind -> its expected exit and the key it must carry
BROKEN = re.compile(r"^Error: Invariant (\w+) is violated", re.M)
FIRED = re.compile(r"^<(\w+) line \d+.*>: \d+:(\d+)\s*$", re.M)  # <Name line ...>: distinct:generated
STATES = re.compile(r"^([\d,]+) states generated, ([\d,]+) distinct states found, ([\d,]+) states left on queue", re.M)  # the last match counts


class CannotJudge(Exception):
    pass


def sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for block in iter(lambda: fh.read(1 << 20), b""):
            h.update(block)
    return h.hexdigest()


def malformed(spec):
    """What makes the list unusable, or None. A row that could be judged green by a key it lacks must not be run."""
    if not all(isinstance(spec["jar"].get(k), str) for k in ("version", "url", "sha256")):
        return "a key of `jar` is missing"
    if not spec["runs"]:
        return "`runs` is empty"
    for row in spec["runs"]:
        need = NEED.get(row.get("kind"))
        if not need or row.get("expect") != need[0]:
            return "a row's `kind` or `expect`: %s" % row.get("run")
        names = row.get(need[1]) if need[1] == "fires" else [row.get(need[1])]
        texts = [row.get(k) for k in ("run", "module", "config", "says")]
        if not names or not isinstance(names, list) or not all(isinstance(x, str) and x for x in texts + names):
            return "a row lacks `run`, `module`, `config`, `says` or `%s`: %s" % (need[1], row.get("run"))
    return None


def load(models):
    try:
        with open(os.path.join(models, "runs.json"), encoding="utf-8") as fh:
            spec = json.load(fh)
        bad = malformed(spec)
    except (OSError, ValueError, KeyError, TypeError, AttributeError) as exc:
        bad = "%s: %s" % (type(exc).__name__, exc)
    if bad:
        raise CannotJudge("runs.json: %s" % bad)
    return spec


def jar_path(pin, given, tmp):
    path = given or os.environ.get("FORGE_TLA_JAR")
    try:
        if not path:
            path = os.path.join(tmp, "tla2tools.jar")
            with urllib.request.urlopen(pin["url"], timeout=120) as r, open(path, "wb") as out:
                shutil.copyfileobj(r, out)
        got = sha256(path)
    except (OSError, ValueError, http.client.HTTPException) as exc:
        raise CannotJudge("no jar: %s" % exc)
    if got != pin["sha256"]:
        raise CannotJudge("%s has sha256 %s, the pin of %s is %s" % (path, got, pin["version"], pin["sha256"]))
    return os.path.abspath(path)  # TLC runs in the model's folder


def problems(run, code, out):
    """What is wrong with one finished run, [] when it ended as its row says."""
    bad = [] if code == run["expect"] else ["exit %d, expected %d" % (code, run["expect"])]
    want, got = {run["invariant"]} if run["kind"] == "control" else set(), set(BROKEN.findall(out))
    if got != want:
        bad.append("TLC names %s, expected %s" % (", ".join(sorted(got)) or "none", ", ".join(want) or "none"))
    left = (STATES.findall(out) or [("", "", "an unknown number of")])[-1][2]
    if run["kind"] == "main" and left != "0":  # TLC ends 0 when stopped early too (review t-11137NVY F1)
        bad.append("not searched to the end: %s states left on queue" % left)
    fired = {name for name, made in FIRED.findall(out) if int(made)}
    idle = [a for a in run.get("fires", ()) if a not in fired]
    return bad + (["never fired: %s" % ", ".join(idle)] if idle else [])


def evidence(out):
    """The counterexample (TLC's first error to its coverage), or the last lines when TLC printed no error."""
    lines = out.splitlines()
    at = next((i for i, x in enumerate(lines) if x.startswith("Error:")), None)
    if at is None:
        return lines[-TAIL:]
    end = next((i for i in range(at, len(lines)) if lines[i].startswith("The coverage statistics")), len(lines))
    return lines[at:end][:SHOW]


def run_one(java, jar, models, run, tmp):
    # -deadlock turns TLC's deadlock check OFF: a run that used up its bounds has no next step.
    cmd = [java, "-XX:+UseParallelGC", "-cp", jar, "tlc2.TLC", "-deadlock", "-coverage", "1", "-config", run["config"],
           "-workers", "auto", "-metadir", os.path.join(tmp, "states-" + run["run"]), run["module"]]
    t = time.time()
    try:
        p = subprocess.run(cmd, cwd=models, capture_output=True, text=True, errors="replace", timeout=CAP_S)
    except (OSError, subprocess.TimeoutExpired) as exc:
        raise CannotJudge("%s: %s" % (run["run"], type(exc).__name__))
    out = p.stdout + p.stderr
    bad = problems(run, p.returncode, out)
    states = STATES.findall(out)
    print("%s %s: %s distinct states, %.1f s -- %s" % ("RED" if bad else "ok", run["run"], states[-1][1] if states else "unknown",
                                                       time.time() - t, "; ".join(bad) or run["says"]), flush=True)
    if bad:
        print("\n".join(evidence(out)), flush=True)
    return not bad


def main(argv):
    ap = argparse.ArgumentParser()
    ap.add_argument("--models", default=MODELS)
    ap.add_argument("--jar")
    ap.add_argument("--run")
    a = ap.parse_args(argv)
    try:
        java = shutil.which("java")
        if not java:
            raise CannotJudge("no java on PATH (TLC runs on CI)")
        spec = load(a.models)
        runs = [r for r in spec["runs"] if a.run is None or r["run"] == a.run]
        if not runs:
            raise CannotJudge("no run %s in runs.json" % a.run)
        with tempfile.TemporaryDirectory() as tmp:
            jar = jar_path(spec["jar"], a.jar, tmp)
            results = [run_one(java, jar, a.models, r, tmp) for r in runs]
    except CannotJudge as exc:
        print("tlc: cannot judge: %s" % " ".join(str(exc).split()))
        return 2
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
