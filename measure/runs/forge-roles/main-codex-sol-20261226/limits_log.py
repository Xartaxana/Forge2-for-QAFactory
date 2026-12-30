# card: L-130 (the Codex exam on gpt-6-luna, W-819CWD: does one exam fit a 5-hour window; a run record, not a tool)
"""Reads the Codex used share while the exam runs and appends lines to limits.log beside it.

A line: UTC time, local time, why (start | quarter of a step | every 15 min | end), arm runs done of the step's
expected count, the 5-hour and weekly used percent and their reset times, from `harness.limits` of the newest raw.txt
(each arm run's adapter document, the rate_limits of its session's last token_count). It runs no session itself.
Stops when the driver log ends with DONE or STOP, or after CAP_S seconds.

usage: limits_log.py <before 5h %> <before weekly %> <before clock>   (the last reading before the start)
"""
import datetime
import glob
import json
import os
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
COPIES = "C:/QAFactory/forge2-copies/seeded/forge-roles/main"
DRIVER = os.path.join(HERE, "gpt-6.2-sol.driver.log")
CAP_S = 14 * 3600  # the Sol exam spans several five-hour windows (the owner's word of 26.12.2026)
POLL_S = 60
EXPECTED = {"bare": 147, "new": 108}  # EXAMS.md Part B step 2 for main: bare 49 x 3; a participant about 108


def now():
    t = datetime.datetime.now(datetime.timezone.utc)
    return "%s | local %s" % (t.strftime("%Y-%m-%dT%H:%M:%SZ"), t.astimezone().strftime("%H:%M:%S"))


def write(text):
    with open(os.path.join(HERE, "limits.log"), "a", encoding="utf-8") as f:
        f.write("%s | %s\n" % (now(), text))


def reset(ts):
    return datetime.datetime.fromtimestamp(ts, datetime.timezone.utc).strftime("%H:%MZ %d.%m") if ts else "?"


def reading(paths):
    for p in sorted(paths, key=os.path.getmtime, reverse=True):
        try:
            lim = json.load(open(p, encoding="utf-8")).get("harness", {}).get("limits") or {}
        except (OSError, ValueError):
            continue
        a, b = lim.get("primary") or {}, lim.get("secondary") or {}
        if a:
            return "5h %s %% (resets %s), weekly %s %% (resets %s) [from %s]" % (
                a.get("used_percent"), reset(a.get("resets_at")), b.get("used_percent"), reset(b.get("resets_at")),
                os.path.basename(os.path.dirname(p)))
    return "no reading yet"


def runs(since):
    """raw.txt of arm runs (not judges) written after the logger started, by arm."""
    out = {"bare": [], "new": []}
    for p in glob.glob(COPIES + "/*/out/*/raw.txt"):
        if os.path.getmtime(p) < since:
            continue
        name = os.path.basename(os.path.dirname(p))
        for arm in out:
            if "-%s-" % arm in name:
                out[arm].append(p)
    return out


def ended():
    try:
        last = open(DRIVER, encoding="utf-8").read().strip().splitlines()[-1]
    except (OSError, IndexError):
        return False
    return " DONE " in last or " STOP " in last


def main(before):
    start = time.time()
    write("before the start: %s" % before)
    marks = {arm: set() for arm in EXPECTED}
    last_beat = start
    while time.time() - start < CAP_S:
        done = runs(start)
        for arm, paths in done.items():
            q = len(paths) * 4 // EXPECTED[arm]
            for k in range(1, min(q, 4) + 1):
                if k not in marks[arm]:
                    marks[arm].add(k)
                    write("%s quarter %d: %d of %d arm runs; %s" % (arm, k, len(paths), EXPECTED[arm], reading(paths)))
        if time.time() - last_beat >= 900:
            last_beat = time.time()
            write("15 min: bare %d, new %d arm runs; %s" % (len(done["bare"]), len(done["new"]), reading(done["bare"] + done["new"])))
        if ended():
            done = runs(start)
            write("end: bare %d, new %d arm runs; %s" % (len(done["bare"]), len(done["new"]), reading(done["bare"] + done["new"])))
            return 0
        time.sleep(POLL_S)
    write("cap of %d s reached; the exam may still run" % CAP_S)
    return 1


if __name__ == "__main__":
    sys.exit(main("5h %s %%, weekly %s %% at %s (the last session before the start)" % tuple(sys.argv[1:4])))
