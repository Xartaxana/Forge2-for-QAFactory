# card: C2-6 (role-seeded sets, S11-1; the run record of the single exam of 02.12.2026, L-102; kept as run, not as a tool; this copy: the bare rerun on the 5.6 models of 26.12.2026, W-838CWD)
"""Driver of the single exam for ONE model (L-102, W-299), the protocol of measure/seeded/EXAMS.md section 6:
1. the bare step: `seeded.py run --set main --role <role> --model <id> --arm bare --repeat 3`;
2. rerun it until a rerun launches no run (at most twice, else no participant runs);
3. one run per participant, `--arm new --arm bare`, the participants of the model in parallel.
It launches seeded.py only; it judges nothing and changes no file of the tree but the result folders seeded.py writes.

usage: run_exam.py <model id> <role[,role...]>     (the first role launches the bare step)
exit: 0 done; 2 a seeded.py run failed; 3 the bare step still launches runs after two reruns; 4 the harness version
changed; 5 too many unmeasured bare runs (an outage): nothing further is launched.
"""
import datetime
import json
import os
import subprocess
import sys

ROOT = "C:/QAFactory/forge2-wt/exam-1226"
LOGS = os.path.dirname(os.path.abspath(__file__))
BARE_REPEAT = int(os.environ.get("EXAM_BARE_REPEAT", "3"))  # bare repetitions per task; 3 in this exam (W-802CWD: the drivers restarted at 01:56:12Z ran with 3, every task ended with three bare runs); the variable stays for a later exam
JOBS = int(os.environ.get("EXAM_JOBS", "1"))  # 25.12.2026 01:56Z: seeded.py run --jobs N, tasks side by side (owner: tasks are independent)
BARE_ONLY = os.environ.get("EXAM_BARE_ONLY") == "1"  # 26.12.2026: the bare rerun on 5.6 (W-838CWD) runs no participant
UNMEASURED_STOP = 0.15  # share of unmeasured score rows of the first bare pass above which the driver stops


def note(model, text):
    stamp = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    with open(os.path.join(LOGS, "%s.driver.log" % model), "a", encoding="utf-8") as f:
        f.write("%s %s\n" % (stamp, text))


def version():
    """The harness version as the arm rows record it: arms.yaml launch.version_command through arm.py's own run_cmd,
    as harness_version runs it, so the driver and the arms read one executable (25.12.2026: `claude --version` through the
    shell found the npm shim claude.CMD, 2.1.322, while arm.py's argument list starts claude.exe, 2.1.357)."""
    sys.path.insert(0, os.path.join(ROOT, "measure", "tools"))
    import arm  # the exam worktree's own arm.py, read at call time
    with open(os.path.join(ROOT, "measure", "seeded", "arms.yaml"), encoding="utf-8") as f:
        argv = json.load(f)["launch"]["version_command"]  # no placeholders: arm.py's fill would ask a whole spec
    code, out = arm.run_cmd(argv, ROOT)
    return out.strip().splitlines()[0] if code == 0 and out.strip() else "unknown (%s)" % out.strip()


def command(model, role, arms, repeat):
    cmd = [sys.executable, "-B", "measure/tools/seeded.py", "run", "--set", "main", "--role", role, "--model", model]
    for arm in arms:
        cmd += ["--arm", arm]
    cmd += ["--jobs", str(JOBS)] if JOBS > 1 else []
    return cmd + (["--repeat", str(repeat)] if repeat else [])


def written(log_path):
    """The result folder the run names on its last `written:` line, or None."""
    folder = None
    with open(log_path, encoding="utf-8", errors="replace") as f:
        for line in f:
            if line.startswith("written: "):
                folder = line[len("written: "):].strip()
    return folder


def rows(folder, name):
    path = os.path.join(ROOT, folder, name)
    if not os.path.isfile(path):
        return []
    with open(path, encoding="utf-8") as f:
        return [json.loads(line) for line in f if line.strip()]


def launched(folder):
    """Arm runs this exam launched itself: their run id starts with the exam's own stamp (finished.txt)."""
    with open(os.path.join(ROOT, folder, "finished.txt"), encoding="utf-8") as f:
        stamp = f.read().strip()
    return [r for r in rows(folder, "runs.jsonl") if str(r.get("run", "")).startswith(stamp) and r.get("arm") != "judge"]


def unmeasured_share(folder):
    marks = [s.get("catch") for s in rows(folder, "scores.jsonl")]
    bad = [m for m in marks if m not in ("caught", "missed")]
    return (len(bad) / len(marks)) if marks else 1.0


def step(model, role, arms, repeat, tag):
    log_path = os.path.join(LOGS, "%s.%s.log" % (model, tag))
    cmd = command(model, role, arms, repeat)
    note(model, "start %s: %s" % (tag, " ".join(cmd[2:])))
    with open(log_path, "w", encoding="utf-8") as f:
        code = subprocess.run(cmd, cwd=ROOT, stdout=f, stderr=subprocess.STDOUT).returncode
    folder = written(log_path)
    note(model, "end %s: exit %d, folder %s" % (tag, code, folder))
    return code, folder


def main(model, roles):
    first = version()
    note(model, "harness %s; roles %s" % (first, ",".join(roles)))
    code, folder = step(model, roles[0], ["bare"], BARE_REPEAT, "bare-1")
    if code or not folder:
        note(model, "STOP 2: the bare step failed")
        return 2
    share = unmeasured_share(folder)
    note(model, "bare-1: %d arm runs launched, unmeasured share of score rows %.3f" % (len(launched(folder)), share))
    if share > UNMEASURED_STOP:
        note(model, "STOP 5: unmeasured share above %.2f" % UNMEASURED_STOP)
        return 5
    for n in (2, 3):
        code, folder = step(model, roles[0], ["bare"], BARE_REPEAT, "bare-%d" % n)
        if code or not folder:
            note(model, "STOP 2: a bare rerun failed")
            return 2
        count = len(launched(folder))
        note(model, "bare-%d: %d arm runs launched" % (n, count))
        if count == 0:
            break
    else:
        note(model, "STOP 3: the bare step still launches runs after two reruns")
        return 3
    if BARE_ONLY:  # W-838CWD point 2: the bare step only, no participant
        note(model, "DONE exit 0 (bare only); harness at end %s" % version())
        return 0
    now = version()
    if now != first:
        note(model, "STOP 4: harness changed %s -> %s" % (first, now))
        return 4
    running = []
    for role in roles:
        log_path = os.path.join(LOGS, "%s.new-%s.log" % (model, role))
        cmd = command(model, role, ["new", "bare"], None)
        note(model, "start new-%s: %s" % (role, " ".join(cmd[2:])))
        handle = open(log_path, "w", encoding="utf-8")
        running.append((role, log_path, handle, subprocess.Popen(cmd, cwd=ROOT, stdout=handle, stderr=subprocess.STDOUT)))
    worst = 0
    for role, log_path, handle, proc in running:
        code = proc.wait()
        handle.close()
        folder = written(log_path)
        bare_runs = [r for r in launched(folder) if r.get("arm") == "bare"] if folder else []
        note(model, "end new-%s: exit %d, folder %s, bare runs launched %d (expected 0)" % (role, code, folder, len(bare_runs)))
        worst = worst or (2 if code else 0)
    note(model, "DONE exit %d; harness at end %s" % (worst, version()))
    return worst


if __name__ == "__main__":
    sys.exit(main(sys.argv[1], sys.argv[2].split(",")))
