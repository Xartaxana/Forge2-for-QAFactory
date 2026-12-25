# card: L-130 (the Terra exam, W-824CWD: the Architect's 80 % rule on the five-hour window)
"""Pauses the Terra exam at the bare step's end. At 22:26Z the projection for the whole exam passed 80 % of the
five-hour window (18 % before, 37 % after 75 of 147 bare runs), which resets at 23:34Z. When the driver log shows
`end bare-1` (no run in flight: bare-2 launches none), it stops the Terra driver's process tree and writes a STOP
line; the participant step starts after the reset by the same driver command (bare runs are reused).
"""
import datetime
import os
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
DRIVER = os.path.join(HERE, "gpt-6.1-terra.driver.log")


def main():
    end = time.monotonic() + 3600
    while time.monotonic() < end:
        text = open(DRIVER, encoding="utf-8").read()
        if " STOP" in text or " DONE" in text:
            print("the driver ended by itself")
            return 1
        if " end bare-1:" in text:
            ps = ("Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -like "
                  "'*main-codex-terra-20261225*run_exam.py*' } | Select-Object -ExpandProperty ProcessId")
            pids = subprocess.run(["powershell", "-NoProfile", "-Command", ps], capture_output=True, text=True).stdout.split()
            for pid in pids:
                subprocess.run(["taskkill", "/PID", pid, "/T", "/F"], capture_output=True)
            stamp = datetime.datetime.now(datetime.UTC).strftime("%Y-%m-%dT%H:%M:%SZ")
            with open(DRIVER, "a", encoding="utf-8") as fh:
                fh.write("%s STOP pause: the bare step is done; the participant step waits for the five-hour reset "
                         "(23:34Z) by the 80 %% rule; pids %s\n" % (stamp, " ".join(pids) or "none"))
            print("paused, pids", pids)
            return 0
        time.sleep(2)
    print("cap")
    return 2


if __name__ == "__main__":
    sys.exit(main())
