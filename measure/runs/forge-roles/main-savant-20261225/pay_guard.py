# card: C2-6 (role-seeded sets; the pay guard of the Savant exam of 25.12.2026, W-823CWD; kept as run, not as a tool)
"""Guard of the Savant exam (W-823CWD): stops the driver at the first payment or quota refusal of the upstream.

Every 20 s it reads gateway.jsonl from where it stopped; a line with status 402, or 429 (after the gateway's own
handling), is the refusal: it stops the driver's process tree (taskkill /T /F by the pid found by its command line,
run_exam.py of this folder) and writes STOP into the driver log and pay_guard.log. It also logs, every 15 minutes,
the status counts and the token sums (prompt, completion, requests) per served model. Stops by itself when the driver
log ends with DONE or STOP, or after CAP_S seconds.

python -B pay_guard.py <model>
"""
import collections
import datetime
import json
import os
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
GATEWAY = os.path.join(HERE, "gateway.jsonl")
LOG = os.path.join(HERE, "pay_guard.log")
CAP_S = 8 * 3600
REFUSED = (402, 429)


def now():
    return datetime.datetime.now(datetime.UTC).strftime("%Y-%m-%dT%H:%M:%SZ")


def say(line):
    with open(LOG, "a", encoding="utf-8") as fh:
        fh.write("%s | %s\n" % (now(), line))


def driver_ended(driver):
    try:
        last = open(driver, encoding="utf-8").read().strip().splitlines()[-1]
    except (OSError, IndexError):
        return False
    return " DONE" in last or " STOP" in last


def stop_driver(driver, why):
    ps = ("Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -like '*main-savant-20261225*run_exam.py*' } "
          "| Select-Object -ExpandProperty ProcessId")
    pids = subprocess.run(["powershell", "-NoProfile", "-Command", ps], capture_output=True, text=True).stdout.split()
    for pid in pids:
        subprocess.run(["taskkill", "/PID", pid, "/T", "/F"], capture_output=True)
    say("STOP: %s; driver pids stopped: %s" % (why, " ".join(pids) or "none found"))
    with open(driver, "a", encoding="utf-8") as fh:
        fh.write("%s STOP pay_guard: %s\n" % (now(), why))


def main(model):
    driver = os.path.join(HERE, "%s.driver.log" % model)
    say("start, model %s" % model)
    end, offset, last_sum = time.monotonic() + CAP_S, 0, 0.0
    status = collections.Counter()
    sums = collections.defaultdict(lambda: [0, 0, 0])
    while time.monotonic() < end:
        with open(GATEWAY, encoding="utf-8") as fh:
            fh.seek(offset)
            chunk = fh.read()
        whole = chunk[:chunk.rfind("\n") + 1]
        offset += len(whole.encode("utf-8"))
        for line in whole.splitlines():
            try:
                d = json.loads(line)
            except ValueError:
                continue
            if "status" not in d:
                continue
            status[d["status"]] += 1
            if d.get("served"):
                u = d.get("usage") or {}
                s = sums[d["served"]]
                s[0] += u.get("prompt", 0) or 0
                s[1] += u.get("completion", 0) or 0
                s[2] += 1
            if d["status"] in REFUSED:
                stop_driver(driver, "upstream status %s on %s (%s)" % (d["status"], d.get("path"), str(d.get("error"))[:160]))
                say("sums at stop: %s; statuses %s" % (dict(sums), dict(status)))
                return 1
        if time.monotonic() - last_sum > 900:
            last_sum = time.monotonic()
            say("statuses %s; per served model [prompt, completion, requests] %s" % (dict(status), dict(sums)))
        if driver_ended(driver):
            say("end: the driver log ended; statuses %s; sums %s" % (dict(status), dict(sums)))
            return 0
        time.sleep(20)
    say("end: cap; statuses %s; sums %s" % (dict(status), dict(sums)))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1]))
