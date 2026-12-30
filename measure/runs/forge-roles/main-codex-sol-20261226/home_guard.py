# card: L-130
"""Guard of the parallel Luna exam (W-822CWD): the first minutes of the run are the measurement whether parallel
Codex sessions can share one exam home. Every 30 s it groups the adapter errors of this run's arm runs (raw.txt
`error`, exit and why only) into home_guard.log; at the first error whose why names a session file, the home or a
lock, it stops the driver's process tree (taskkill /T /F by the pid found by its command line) and writes STOP.
Stops by itself when the driver log ends with DONE or STOP, or after CAP_S seconds.

python -B home_guard.py <copies folder stamp prefix, e.g. 20261225T21>
"""
import datetime
import glob
import json
import os
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
COPIES = "C:/QAFactory/forge2-copies/seeded/forge-roles/main"
DRIVER = os.path.join(HERE, "gpt-6.2-sol.driver.log")
LOG = os.path.join(HERE, "home_guard.log")
CAP_S = 14 * 3600  # the Sol exam spans several five-hour windows (the owner's word of 26.12.2026)
SHARED = ("session file", "home", "lock")


def now():
    return datetime.datetime.now(datetime.UTC).strftime("%Y-%m-%dT%H:%M:%SZ")


SINCE = (datetime.datetime.now(datetime.timezone.utc) - datetime.timedelta(seconds=60)).strftime("%Y%m%dT%H%M%S")  # copies folders older than this guard are not this run's


def say(line):
    with open(LOG, "a", encoding="utf-8") as fh:
        fh.write("%s | %s\n" % (now(), line))


def errors(prefix):
    found = {}
    for raw in glob.glob(os.path.join(COPIES, prefix + "*", "out", "*", "raw.txt")):
        if os.path.basename(os.path.dirname(os.path.dirname(os.path.dirname(raw)))) < SINCE:
            continue  # 26.12.2026: a wide prefix read the Luna attempt-1 refusals of 25.12 and stopped the Sol driver falsely
        try:
            doc = json.load(open(raw, encoding="utf-8"))
        except (OSError, ValueError):
            continue
        err = doc.get("error") if isinstance(doc, dict) else None
        if isinstance(err, dict):
            key = "exit %s: %s" % (err.get("exit"), str(err.get("why"))[:160])
            found.setdefault(key, []).append(os.path.basename(os.path.dirname(raw)))
    return found


def driver_ended():
    try:
        last = open(DRIVER, encoding="utf-8").read().strip().splitlines()[-1]
    except (OSError, IndexError):
        return False
    return " DONE" in last or " STOP" in last


def stop_driver(why):
    ps = ("Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -like '*main-codex-sol-20261226*run_exam.py*' -and "
          "$_.CommandLine -notlike '*home_guard*' } | Select-Object -ExpandProperty ProcessId")
    pids = subprocess.run(["powershell", "-NoProfile", "-Command", ps], capture_output=True, text=True).stdout.split()
    for pid in pids:
        subprocess.run(["taskkill", "/PID", pid, "/T", "/F"], capture_output=True)
    say("STOP: %s; driver pids stopped: %s" % (why, " ".join(pids) or "none found"))
    with open(DRIVER, "a", encoding="utf-8") as fh:
        fh.write("%s STOP home_guard: %s\n" % (now(), why))


def main(prefix):
    say("start, copies %s*" % prefix)
    end = time.monotonic() + CAP_S
    shown = {}
    while time.monotonic() < end:
        found = errors(prefix)
        for key, runs in found.items():
            if shown.get(key) != len(runs):
                shown[key] = len(runs)
                say("%d x %s (first %s)" % (len(runs), key, runs[0]))
        bad = [k for k in found if any(word in k.split(": ", 1)[-1] for word in SHARED)]
        if bad:
            stop_driver(bad[0])
            return 1
        if driver_ended():
            say("end: the driver log ended")
            return 0
        time.sleep(30)
    say("end: cap")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1]))
