# card: C1-9 (the timing probe of the go-windows and go-race jobs, work-list record L-669CWD, 25.12.2026; kept as run, not as a tool)
"""Measuring probe of L-669CWD: where the time of the go-windows and go-race jobs goes.

probe.py go-windows | go-race      run on a CI runner (or locally for go-race), prints the numbers to the job log
probe.py split <go-test-json file> split a saved `go test -json` stream the same way

It builds and runs the factory's tests several times and never judges them: a measuring step, no gate. Each arm uses a
fresh build cache folder, so "cold" means what a CI runner starts with.
"""
import collections
import json
import os
import shutil
import subprocess
import sys
import tempfile
import time

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
FACTORY = os.path.join(ROOT, "factory")


def go(args, **env):
    full = dict(os.environ, GOFLAGS="", GOENV="off", GOWORK="off", **env)
    start = time.time()
    proc = subprocess.run(["go"] + args, cwd=FACTORY, capture_output=True, text=True, errors="replace", env=full)
    return time.time() - start, proc


def size_of(folder):
    files = total = 0
    for top, _, names in os.walk(folder):
        for name in names:
            files += 1
            total += os.path.getsize(os.path.join(top, name))
    return "%d files, %.0f MiB" % (files, total / 2 ** 20)


def split(lines, top=12):
    packages, tests, first, last = {}, [], {}, {}
    for line in lines:
        try:
            event = json.loads(line)
        except ValueError:
            continue
        name = event.get("Package", "").replace("factory/", "")
        if event.get("Time") and name:
            first.setdefault(name, event["Time"][11:19])
            last[name] = event["Time"][11:19]
        if event.get("Action") in ("pass", "fail", "skip") and "Elapsed" in event:
            if "Test" not in event:
                packages[name] = (event["Elapsed"], event["Action"])
            elif "/" not in event["Test"]:
                tests.append((event["Elapsed"], name, event["Test"], event["Action"]))
    for name, (secs, action) in sorted(packages.items(), key=lambda item: -item[1][0])[:8]:
        print("    package %7.1f s %s %s (%s..%s)" % (secs, action, name, first[name], last[name]))
    sums = collections.Counter()
    for secs, name, _, _ in tests:
        sums[name] += secs
    print("    %d top-level tests, %d not passed, sum of their time by package: %s" % (
        len(tests), sum(t[3] != "pass" for t in tests), ", ".join("%s %.0f" % kv for kv in sums.most_common(5))))
    for secs, name, test, action in sorted(tests, reverse=True)[:top]:
        print("    test %7.2f s %s %s %s" % (secs, action, name, test))


def build(label, flags, cache, **env):
    secs, proc = go(["test"] + flags + ["-count=1", "-run", "^$", "./..."], GOCACHE=cache, **env)
    print("%s: build and link only %.1f s, exit %d, cache %s" % (label, secs, proc.returncode, size_of(cache)), flush=True)


def tests(label, flags, cache, **env):
    secs, proc = go(["test"] + flags + ["-count=1", "-json", "./..."], GOCACHE=cache, **env)
    print("%s: tests on a warm build cache %.1f s, exit %d" % (label, secs, proc.returncode))
    split(proc.stdout.splitlines())
    sys.stdout.flush()


def race():
    with tempfile.TemporaryDirectory() as cache:
        build("race cold", ["-race"], cache)
        tests("race as today", ["-race"], cache)
        tests("race with GORACE=atexit_sleep_ms=0", ["-race"], cache, GORACE="atexit_sleep_ms=0")


def whole(label, flags, cache, **env):
    secs, proc = go(["test"] + flags + ["./..."], GOCACHE=cache, **env)
    slowest = sorted((float(line.split()[-1].rstrip("s")), line.split()[1]) for line in proc.stdout.splitlines() if line.startswith("ok "))[-3:]
    print("%s: %.1f s, exit %d, slowest packages %s, cache %s" % (label, secs, proc.returncode, slowest, size_of(cache)), flush=True)


def windows():
    """Second arm set (the first, of commit 17cef5cd, is in README.md): the whole command on a fresh cache each time."""
    slow = tempfile.gettempdir()  # the system drive
    fast = os.environ.get("RUNNER_TEMP", slow)  # the runner's work drive
    start = time.time()
    default = go(["env", "GOCACHE"])[1].stdout.strip()
    print("probe start %s, first go call %.1f s, system temp %s, runner temp %s" % (time.strftime("%H:%M:%S", time.gmtime(start)), time.time() - start, slow, fast), flush=True)
    folders = [tempfile.mkdtemp(dir=d) for d in (slow, slow, fast, fast)]
    try:
        whole("windows as today (go test ./...), cold", [], default)
        whole("windows with -count=1, cold, cache on the system drive", ["-count=1"], folders[0])
        whole("windows with -count=1, cold, cache and every temp folder on the work drive", ["-count=1"], folders[2], GOTMPDIR=folders[3], TMP=folders[3], TEMP=folders[3])
        whole("windows as today again, cold, cache on the system drive", [], folders[1])
    finally:
        for folder in folders:
            shutil.rmtree(folder, ignore_errors=True)


def main(argv):
    if argv[:1] == ["split"] and len(argv) == 2:
        with open(argv[1], encoding="utf-8", errors="replace") as handle:
            split(handle, top=25)
    elif argv == ["go-race"]:
        race()
    elif argv == ["go-windows"]:
        windows()
    else:
        print(__doc__)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
