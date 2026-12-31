# card: C2-6 (role-seeded sets, S11-1; the run record of the single exam of 02.12.2026, L-102; kept as run, not as a tool)
"""Summary of the exam of 31.12.2026 (L-764EIN): price, runs and time per folder by its own launched runs, and the
exam rows (sets.yaml) per participant from each participant folder's score.txt. Read-only; prints JSON."""
import json, os, re, sys

BASE = "/root/exam/wt/measure/runs/forge-roles/main"
ROOT = os.path.abspath(os.path.join(BASE, "..", "..", "..", ".."))  # BASE is <root>/measure/runs/forge-roles/<set>
sys.path.insert(0, os.path.join(ROOT, "measure", "tools"))
import run_share, seeded  # a tracked row holds no price: it stands in the full rows under this computer's copies root
PRICES = run_share.prices(seeded.load_arms(ROOT)["copies_root"], os.path.basename(BASE))
PARTS = {"20261231-3": ("designer", "claude-opus-5-6"), "20261231-4": ("lead", "claude-opus-5-6")}
BARE = {"20261231": "claude-opus-5-6"}
SHA = "4c9d640da63ab05ac7769da69452d838ee1ecd2f"
LINE = re.compile(r"^(\w+)/(T\d+) (\S+) (.*) (LOSS|GAIN) \| ")


def rows(folder, name):
    p = os.path.join(BASE, folder, name)
    return [json.loads(l) for l in open(p, encoding="utf-8") if l.strip()] if os.path.isfile(p) else []


def own(folder):
    stamp = open(os.path.join(BASE, folder, "finished.txt"), encoding="utf-8").read().strip()
    return [r for r in rows(folder, "runs.jsonl") if str(r.get("run", "")).startswith(stamp)]


def money(rs):
    priced = [PRICES.get(r.get("run")) for r in rs]
    return {"runs": len([r for r in rs if r.get("arm") != "judge"]), "judge_runs": len([r for r in rs if r.get("arm") == "judge"]),
            "usd": round(sum(p for p in priced if p is not None), 2), "unpriced": sum(p is None for p in priced),
            "unpriced_arm": sum(r.get("run") not in PRICES for r in rs if r.get("arm") != "judge"),
            "wall_h": round(sum(float(r.get("wall_s") or 0) for r in rs) / 3600, 1),
            "first": min((r.get("start") or "~") for r in rs), "last": max((r.get("end") or "") for r in rs)}


out = {"bare": {m: money(own(f)) for f, m in BARE.items()}, "participants": {}, "exam_rows": {}}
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
        "date": "2026-12-31", "set": "main", "sha": SHA, "model": model, "losses": losses, "gains": gains,
        "rank": rank, "result": "measure/runs/forge-roles/main-20261231/result.md"})
json.dump(out, sys.stdout, ensure_ascii=False, indent=1)
