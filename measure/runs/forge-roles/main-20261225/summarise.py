# card: C2-6 (role-seeded sets, S11-1; the run record of the single exam of 02.12.2026, L-102; kept as run, not as a tool)
"""Summary of the main exam of 25.12.2026 (copied from all-20261202): price, runs and time per participant folder by
its own launched runs; per model the bare spend over every result folder of this exam (each run counted once by its
id, the stopped starts without finished.txt included); and the exam rows (sets.yaml) per participant from each
participant folder's score.txt. Read-only; prints JSON."""
import json, os, re, sys

BASE = "C:/QAFactory/forge2-wt/exam-1225/measure/runs/forge-roles/main"
PARTS = {"20261225-19": ("builder", "claude-sonnet-5-5"), "20261225-21": ("scout", "claude-haiku-5-5"),
         "20261225-23": ("critic", "claude-opus-5-5"), "20261225-24": ("designer", "claude-opus-5-5"),
         "20261225-25": ("lead", "claude-opus-5-5"), "20261225-27": ("architect", "claude-fable-5-2")}
DAY = "20261225"
SHA = "828687e6412406996172d419f0f0524e7b135436"
LINE = re.compile(r"^(\w+)/(T\d+) (\S+) (.*) (LOSS|GAIN) \| ")


def rows(folder, name):
    p = os.path.join(BASE, folder, name)
    return [json.loads(l) for l in open(p, encoding="utf-8") if l.strip()] if os.path.isfile(p) else []


def stamp(folder):
    return open(os.path.join(BASE, folder, "finished.txt"), encoding="utf-8").read().strip()


def own(folder):
    return [r for r in rows(folder, "runs.jsonl") if str(r.get("run", "")).startswith(stamp(folder))]


def model_of(r):
    return (r.get("fingerprint") or {}).get("model") or r.get("model")


def money(rs):
    num = lambda v: float(v) if isinstance(v, (int, float)) or (isinstance(v, str) and re.fullmatch(r"[0-9.]+", v)) else None
    priced = [num(r.get("price")) for r in rs]
    return {"runs": len([r for r in rs if r.get("arm") != "judge"]), "judge_runs": len([r for r in rs if r.get("arm") == "judge"]),
            "usd": round(sum(p for p in priced if p is not None), 2), "unpriced": sum(p is None for p in priced),
            "unpriced_arm": sum(num(r.get("price")) is None for r in rs if r.get("arm") != "judge"),
            "wall_h": round(sum(float(r.get("wall_s") or 0) for r in rs) / 3600, 1),
            "first": min((r.get("start") or "~") for r in rs), "last": max((r.get("end") or "") for r in rs)}


part_stamps = {stamp(f) for f in PARTS}
seen, bare = set(), {}
for f in sorted(os.listdir(BASE)):
    if not f.startswith(DAY):
        continue
    for r in rows(f, "runs.jsonl"):
        run = str(r.get("run", ""))
        if run in seen or run.split("-")[0] in part_stamps:
            continue
        seen.add(run)
        key = run.split("-")[0]
        bare.setdefault(key, []).append(r)
by_model = {}
for key, rs in bare.items():
    arm_models = {model_of(r) for r in rs if r.get("arm") != "judge"}
    by_model.setdefault("/".join(sorted(m for m in arm_models if m)) or "judges only", []).extend(rs)
out = {"bare": {m: money(rs) for m, rs in sorted(by_model.items())}, "participants": {}, "exam_rows": {}}
for f, (role, model) in PARTS.items():
    out["participants"]["%s %s" % (role, model)] = money(own(f))
    text = open(os.path.join(BASE, f, "score.txt"), encoding="utf-8").read().splitlines()
    losses, gains = [], []
    for line in text:
        m = LINE.match(line)
        if m:
            (losses if m.group(5) == "LOSS" else gains).append(
                {"item": "%s/%s/%s" % (m.group(1), m.group(2), m.group(3)), "ledger_row": m.group(4).strip()})
    rank = next(l for l in text if l.startswith("rank: "))[len("rank: "):]
    out["exam_rows"].setdefault(role, []).append({
        "date": "2026-12-25", "set": "main", "sha": SHA, "model": model, "losses": losses, "gains": gains,
        "rank": rank, "result": "measure/runs/forge-roles/main-20261225/result.md"})
json.dump(out, sys.stdout, ensure_ascii=False, indent=1)
