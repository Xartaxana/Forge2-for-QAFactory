# card: L-130 (the Codex exam on gpt-6.2-sol, W-831JHC: the exam spans several five-hour windows; a run record, not a tool)
"""Driver of the short exam for ONE Codex model across limit cuts (W-831JHC), the protocol of measure/seeded/EXAMS.md
section 6 as the Luna and Terra drivers ran it, plus the wait at a cut:
1. the bare step `--arm bare --repeat 3`, rerun until a rerun launches no run; a bare step a limit cut (seeded.py exit 3)
   is rerun after the reset (bare runs are reused, G12);
2. the participant step `--arm new --arm bare`; a cut one goes on with `--resume <its cut folder>` after the reset.
At a cut it waits for the five-hour reset: the newest limit reading of this exam's raw.txt names it (harness.limits);
it tries again at that time or after WAIT_S, whichever is first (on 25.12.2026 the window reset 42 min before the time
the readings named), each try costing only refused sessions. Before a try it moves the adapter's paused.json (G12, a
mark only the Lead removes) from the home into this folder; a refused.json, or a weekly window at its limit, stops it.

usage: run_exam.py <model id> <role>
exit: 0 done; 2 a seeded.py run failed; 3 the bare step still launches runs after its reruns; 5 too many unmeasured bare
runs; 6 the weekly window is at its limit; 7 refused.json in the home; 8 more cuts than MAX_CUTS.
"""
import datetime
import glob
import json
import os
import re
import shutil
import subprocess
import sys
import time

ROOT = "C:/QAFactory/forge2-wt/codex-exam-1225b"
HOME = "C:/QAFactory/codex-exam-home"
COPIES = "C:/QAFactory/forge2-copies/seeded/forge-roles/main"
LOGS = os.path.dirname(os.path.abspath(__file__))
JOBS = int(os.environ.get("EXAM_JOBS", "5"))
UNMEASURED_STOP = 0.15
WAIT_S = 1800  # a try at least this often while waiting for a reset
MAX_CUTS = 12
START = float(os.environ.get("EXAM_SINCE") or time.time())  # a restart reads the limit readings of the runs before it


def now():
    return datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def note(model, text):
    with open(os.path.join(LOGS, "%s.driver.log" % model), "a", encoding="utf-8") as f:
        f.write("%s %s\n" % (now(), text))


def command(model, role, arms, repeat, resume=None):
    cmd = [sys.executable, "-B", "measure/tools/seeded.py", "run", "--set", "main", "--role", role, "--model", model]
    for arm in arms:
        cmd += ["--arm", arm]
    cmd += ["--jobs", str(JOBS)]
    cmd += ["--repeat", str(repeat)] if repeat else []
    return cmd + (["--resume", resume] if resume else [])


def run(model, cmd, tag):
    log_path = os.path.join(LOGS, "%s.%s.log" % (model, tag))
    note(model, "start %s: %s" % (tag, " ".join(cmd[2:])))
    with open(log_path, "w", encoding="utf-8") as f:
        code = subprocess.run(cmd, cwd=ROOT, stdout=f, stderr=subprocess.STDOUT).returncode
    text = open(log_path, encoding="utf-8", errors="replace").read()
    done = re.findall(r"(?m)^written: (\S+)", text)
    cut = re.findall(r"cut by a limit: (\S+) holds", text)
    folder = (cut or done or [None])[-1]
    note(model, "end %s: exit %d, %s %s" % (tag, code, "cut" if code == 3 else "folder", folder))
    return code, folder


def rows(folder, name):
    path = os.path.join(ROOT, folder, name)
    if not os.path.isfile(path):
        return []
    with open(path, encoding="utf-8") as f:
        return [json.loads(line) for line in f if line.strip()]


def launched(folder):
    name = "finished.txt" if os.path.isfile(os.path.join(ROOT, folder, "finished.txt")) else "cut.txt"
    with open(os.path.join(ROOT, folder, name), encoding="utf-8") as f:
        stamp = f.read().strip().splitlines()[0]
    return [r for r in rows(folder, "runs.jsonl") if str(r.get("run", "")).startswith(stamp) and r.get("arm") != "judge"]


def unmeasured_share(folder):
    marks = [s.get("catch") for s in rows(folder, "scores.jsonl")]
    return (len([m for m in marks if m not in ("caught", "missed")]) / len(marks)) if marks else 1.0


def last_limits():
    """(primary, secondary) of the newest raw.txt of this exam that holds a limit reading, or (None, None)."""
    paths = [p for p in glob.glob(os.path.join(COPIES, "*", "out", "*", "raw.txt")) if os.path.getmtime(p) >= START]
    for p in sorted(paths, key=os.path.getmtime, reverse=True)[:400]:
        try:
            lim = json.load(open(p, encoding="utf-8")).get("harness", {}).get("limits") or {}
        except (OSError, ValueError):
            continue
        if lim.get("primary") or lim.get("secondary"):
            return lim.get("primary") or {}, lim.get("secondary") or {}
    return None, None


def wait_reset(model, cuts):
    """Wait for the reset after a cut; returns an exit code to stop with, or None to try again."""
    if cuts > MAX_CUTS:
        note(model, "STOP 8: %d cuts" % cuts)
        return 8
    primary, secondary = last_limits()
    full = (primary or {}).get("used_percent") or 0
    refused = os.path.join(HOME, "refused.json")
    if os.path.exists(refused):
        paused = os.path.join(HOME, "paused.json")
        # 26.12.2026 09:15Z: the reading lags a burst (read below a full window, the limit message 6 s before the refusal), so a
        # refused.json written within 120 s after the adapter's paused.json counts as written at a full window
        after_limit = os.path.exists(paused) and 0 <= os.path.getmtime(refused) - os.path.getmtime(paused) <= 120
        if full < 99 and not after_limit:  # a refusal with the five-hour window not at its limit is the Lead's to look at
            note(model, "STOP 7: refused.json in the home, five-hour window at %s %%; the Lead looks" % full)
            return 7
        # 26.12.2026 00:08Z: at a full window Codex exits 1 (adapter exit 15) as well as with the limit message; two in a
        # row write refused.json; the Lead looked (the exits fell only at 100 %) and lets the driver move it with paused.json
        kept = os.path.join(LOGS, "refused-%s.json" % now().replace(":", "-"))
        shutil.move(refused, kept)
        note(model, "moved refused.json (written at a full window) to %s" % os.path.basename(kept))
    if secondary and (secondary.get("used_percent") or 0) >= 99:
        note(model, "STOP 6: weekly window at %s %%, resets at %s" % (secondary.get("used_percent"), secondary.get("resets_at")))
        return 6
    reset = (primary or {}).get("resets_at")
    # 26.12.2026: a try before the named reset, at a full window, ends in exit 15 and refused.json, so the driver waits
    # for the reset the readings name (plus 2 min); only an unknown reset is tried every WAIT_S
    target = reset + 120 if isinstance(reset, (int, float)) and reset > time.time() else time.time() + WAIT_S
    note(model, "wait %d: five-hour %s %% (reset at %s); next try at %s" % (
        cuts, (primary or {}).get("used_percent"), reset,
        datetime.datetime.fromtimestamp(target, datetime.timezone.utc).strftime("%H:%M:%SZ")))
    while time.time() < target:
        time.sleep(min(600, max(1, target - time.time())))
    mark = os.path.join(HOME, "paused.json")
    if os.path.exists(mark):
        kept = os.path.join(LOGS, "paused-%s.json" % now().replace(":", "-"))
        shutil.move(mark, kept)
        note(model, "moved the adapter's paused.json to %s" % os.path.basename(kept))
    return None


def main(model, role):
    note(model, "start; roles %s; jobs %d" % (role, JOBS))
    cuts = 0
    if os.environ.get("EXAM_AFTER_CUT"):  # a restart while the window is still full: wait for its reset first
        stop = wait_reset(model, 0)
        if stop:
            return stop
    reruns = 0
    first = True
    while True:  # the bare step
        code, folder = run(model, command(model, role, ["bare"], 3), "bare-%d" % (reruns + cuts + 1))
        if code == 3:
            cuts += 1
            stop = wait_reset(model, cuts)
            if stop:
                return stop
            continue
        if code or not folder:
            note(model, "STOP 2: the bare step failed")
            return 2
        count = len(launched(folder))
        if first:
            share = unmeasured_share(folder)
            note(model, "bare: %d arm runs launched, unmeasured share of score rows %.3f" % (count, share))
            if share > UNMEASURED_STOP:
                note(model, "STOP 5: unmeasured share above %.2f" % UNMEASURED_STOP)
                return 5
            first = False
        else:
            note(model, "bare rerun: %d arm runs launched" % count)
        if count == 0:
            break
        reruns += 1
        if reruns > 3:
            note(model, "STOP 3: the bare step still launches runs after its reruns")
            return 3
    resume = os.environ.get("EXAM_RESUME") or None  # a restart after a cut of the participant step names its cut folder
    part = int(os.environ.get("EXAM_PART") or 1)
    while True:  # the participant step
        code, folder = run(model, command(model, role, ["new", "bare"], None, resume), "new-%s-%d" % (role, part))
        if code == 3 and folder:
            cuts += 1
            stop = wait_reset(model, cuts)
            if stop:
                return stop
            resume, part = folder, part + 1
            continue
        if code or not folder:
            note(model, "STOP 2: the participant step failed")
            return 2
        bare_runs = [r for r in launched(folder) if r.get("arm") == "bare"]
        note(model, "participant done: folder %s, bare runs launched %d (expected 0)" % (folder, len(bare_runs)))
        break
    note(model, "DONE exit 0; %d cuts" % cuts)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1], sys.argv[2]))
