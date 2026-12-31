# card: C2-6 (role-seeded sets, S11-1; the driver of the judge calibration of 31.12.2026, from 20261224-k1/judge_cal.py: two calls at a time, a role suffix, a stop on a usage limit; kept as run, not as a tool)
# Judge calibration driver: one seeded.py judge call per answer file of a calibration folder.
# usage: python -B judge_cal.py <repo root> <calibration folder> <scratch folder> [<file prefix> ...]
# A file `<folder>-<T>-<X>-as-<role>.md` is judged with --role <role>, every other with none. Writes <folder>/judged.txt (one line per answer:
# file | set/task | exit | item=mark; ...) and <scratch>/judge-full.jsonl (the judge's reasons). Resumes: a file in judged.txt is skipped.
# Stops launching when a call prints a usage limit or a mark `unmeasured` with no reason of the key (the judge did not run).
import concurrent.futures as cf
import json
import os
import re
import subprocess
import sys
import threading
import time

ROOT, FOLDER, SCRATCH, ONLY = sys.argv[1], sys.argv[2], sys.argv[3], tuple(sys.argv[4:])
NAME = re.compile(r"^([a-z]+)-(T\d+)-[A-Z]\d*(?:-as-([a-z]+))?\.md$")
LINE = re.compile(r"^([A-Za-z0-9_.-]+): (\S.*?) \((.*?)\) -- (.*)$")
LOCK, STOP = threading.Lock(), threading.Event()
OUT = os.path.join(FOLDER, "judged.txt")


def one(name):
    if STOP.is_set():
        return
    role, task, given = NAME.match(name).groups()
    t0 = time.time()
    cmd = [sys.executable, "-B", "measure/tools/seeded.py", "judge", "--set", role, "--task", task,
           "--answer", os.path.relpath(os.path.join(FOLDER, name), ROOT)] + (["--role", given] if given else [])
    try:
        p = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=900)
        code, text, err = p.returncode, p.stdout, p.stderr
    except subprocess.TimeoutExpired:
        code, text, err = 124, "", "timeout 900 s"
    rows = [m.groups() for m in (LINE.match(ln.strip()) for ln in text.splitlines()) if m]
    bad = code != 0 or not rows or any(r[1] == "unmeasured" for r in rows)
    with LOCK:
        with open(os.path.join(SCRATCH, "judge-full.jsonl"), "a", encoding="utf-8") as f:
            f.write(json.dumps({"file": name, "exit": code, "wall_s": round(time.time() - t0, 1), "rows": rows,
                                "stdout": text if bad else "", "stderr": err[-600:]}, ensure_ascii=False) + "\n")
        if bad:
            STOP.set()
        else:
            with open(OUT, "a", encoding="utf-8", newline="\n") as f:
                f.write("%s | %s/%s | exit %d | %s\n" % (name, role, task, code, "; ".join("%s=%s" % r[:2] for r in rows)))
        print("%s exit %d %.0fs%s" % (name, code, time.time() - t0, " STOP" if bad else ""), flush=True)


seen = {ln.split(" | ")[0] for ln in open(OUT, encoding="utf-8")} if os.path.exists(OUT) else set()
todo = [x for x in sorted(os.listdir(FOLDER)) if NAME.match(x) and x not in seen and (not ONLY or x.startswith(ONLY))]
with cf.ThreadPoolExecutor(2) as pool:
    list(pool.map(one, todo))
print("finished: %d asked, stopped %s" % (len(todo), STOP.is_set()), flush=True)
sys.exit(1 if STOP.is_set() else 0)
