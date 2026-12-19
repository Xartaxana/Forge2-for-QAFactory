#!/usr/bin/env python3
# card: L-473LOQ (N7e: the agent-led road of the free-request stages, measured before card N4c)
"""The mock `next` of the agent-led road. Copied into the record as `.task/next.py`; the leading agent runs it.

First call: prints the first stage's brief. Each later call: says the stage printed last is done, waits for the
code behind it (stages.py --driver agent) to gate that stage's record, then prints what to fix or the next brief.
Prints `done` when every stage has passed. Talks to stages.py only through files in `.task/next/`.
"""
import json
import os
import sys
import time

BOX = os.path.join(os.path.dirname(os.path.abspath(__file__)), "next")
WAIT_S = 600


def state():
    try:
        return json.load(open(os.path.join(BOX, "state.json"), encoding="utf-8"))
    except (OSError, ValueError):
        return {}


def main():
    given_path = os.path.join(BOX, "given")
    given = int(open(given_path).read().strip()) if os.path.exists(given_path) else 0
    st = state()
    if given and st.get("k") == given and not st.get("end"):
        open(os.path.join(BOX, "%d.done" % given), "w").close()
    t0 = time.time()
    while True:
        st = state()
        if st.get("gone"):
            print("stopped: the code behind the stages has stopped (%s)." % st.get("gone"))
            return 1
        if st.get("end") and st.get("k", 0) <= given:
            print("done: every stage has passed its gate; the request is finished. Stop here.")
            return 0
        if st.get("k", 0) > given:
            break
        if time.time() - t0 > WAIT_S:
            print("waiting: the code has not answered in %d s; run this command again." % WAIT_S)
            return 2
        time.sleep(1)
    k = st["k"]
    with open(given_path, "w") as fh:
        fh.write(str(k))
    sys.stdout.write(open(os.path.join(BOX, "%d.md" % k), encoding="utf-8").read())
    sys.stdout.write("\n\n---\nThis brief is in `.task/next/%d.md`. When this is done, run `python3 .task/next.py` again.\n" % k)
    return 0


if __name__ == "__main__":
    sys.exit(main())
