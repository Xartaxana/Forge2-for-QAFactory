# card: C2-6 (role-seeded sets, S11-1; the driver of the judge calibration pass of 25.12.2026: one seeded.py judge call per answer file; kept as run, not as a tool)
# Judge calibration driver: one seeded.py judge call per answer file of a calibration folder.
# usage: python -B judge_cal.py <worktree root> <calibration folder name> [...]
# Writes <folder>/judged.txt (one line per answer: file | set/task | exit | item=mark; ...)
# and <scratch>/judge-full-<folder>.jsonl (the full lines with the judge's reasons). Resumes: a file already in judged.txt is skipped.
import json
import os
import re
import subprocess
import sys
import time

ROOT = sys.argv[1]
SCRATCH = os.path.dirname(os.path.abspath(__file__))
CAL = os.path.join(ROOT, "measure", "runs", "forge-roles", "judge-calibration")
NAME = re.compile(r"^([a-z]+)-(T\d+)-.*\.md$")
LINE = re.compile(r"^([A-Za-z0-9_.-]+): (\S.*?) \((.*?)\) -- (.*)$")


def done(path):
    if not os.path.exists(path):
        return set()
    with open(path, encoding="utf-8") as f:
        return {ln.split(" | ")[0] for ln in f if " | " in ln}


def one(folder):
    d = os.path.join(CAL, folder)
    out = os.path.join(d, "judged.txt")
    full = os.path.join(SCRATCH, "judge-full-%s.jsonl" % folder)
    seen = done(out)
    files = sorted(x for x in os.listdir(d) if NAME.match(x))
    for i, name in enumerate(files, 1):
        if name in seen:
            continue
        m = NAME.match(name)
        role, task = m.group(1), m.group(2)
        t0 = time.time()
        try:
            p = subprocess.run(
                [sys.executable, "-B", "measure/tools/seeded.py", "judge", "--set", role, "--task", task,
                 "--answer", os.path.join("measure", "runs", "forge-roles", "judge-calibration", folder, name).replace(os.sep, "/")],
                cwd=ROOT, capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=900)
            code, text, err = p.returncode, p.stdout, p.stderr
        except subprocess.TimeoutExpired:
            code, text, err = 124, "", "timeout 900 s"
        marks, rows = [], []
        for ln in text.splitlines():
            mm = LINE.match(ln.strip())
            if mm:
                marks.append("%s=%s" % (mm.group(1), mm.group(2)))
                rows.append({"item": mm.group(1), "mark": mm.group(2), "run": mm.group(3), "why": mm.group(4)})
        with open(out, "a", encoding="utf-8", newline="\n") as f:
            f.write("%s | %s/%s | exit %d | %s\n" % (name, role, task, code, "; ".join(marks) or "no item line"))
        with open(full, "a", encoding="utf-8", newline="\n") as f:
            f.write(json.dumps({"file": name, "exit": code, "wall_s": round(time.time() - t0, 1), "rows": rows,
                                "stdout": text if not rows else "", "stderr": err[-600:]}, ensure_ascii=False) + "\n")
        print("%s %d/%d %s exit %d %.0fs" % (folder, i, len(files), name, code, time.time() - t0), flush=True)


for folder in sys.argv[2:]:
    one(folder)
print("finished", " ".join(sys.argv[2:]), flush=True)
