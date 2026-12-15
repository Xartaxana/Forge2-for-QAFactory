# card: C1-7 (check 3 trails of calibration 2, 15.12.2026; kept as run, not as a tool)
"""Per task flagged by journal_reading.py check 3: the event trail, so a second reject followed by `escalated` before the
next dispatch reads as compliant. Letters: D dispatch(role), R reject(cause, c = converging), E escalated(target), A accept."""
import collections, glob, json, re, sys
W = sys.argv[1] if len(sys.argv) > 1 else "2026-12-08T07:30:00Z"
rows = []
for p in sorted(glob.glob("logs/journal/*.jsonl")):
    for l in open(p, encoding="utf-8"):
        r = json.loads(l); r["_s"] = p.split("/")[-1][:8]; rows.append(r)
rows.sort(key=lambda r: r["ts"])
by = collections.defaultdict(list)
for r in rows:
    by[r["task"]].append(r)
SKIP = ("phantom", "dead session", "launch failed")
verdicts = collections.Counter()
for t, rs in by.items():
    if not t or not any(r["ts"] >= W for r in rs):
        continue
    trail, streak, miss = [], 0, False
    for i, r in enumerate(rs):
        ev, note = r["event"], r.get("note") or ""
        if ev == "dispatch":
            m = re.search(r"role:(\w+)", note); trail.append("D" + (m.group(1)[0] if m else "?"))
        elif ev == "accept":
            trail.append("A"); streak = 0
        elif ev == "escalated":
            trail.append("E" + note.split(":")[0][:1]); streak = 0
        elif ev == "reject" and not any(s in note for s in SKIP):
            conv = note.startswith("converging")
            streak += 1
            trail.append("R%s%s" % ((r.get("cause") or "?")[:1], "c" if conv else ""))
            if (streak == 2 and not conv) or streak >= 3:
                nxt = [x["event"] for x in rs[i + 1:] if x["event"] in ("dispatch", "escalated", "accept", "reject")]
                if not nxt or nxt[0] != "escalated":
                    miss = True
    if any(x.startswith("R") for x in trail) and sum(x.startswith("R") for x in trail) >= 2:
        kind = "miss" if miss else "ok"
        verdicts[kind] += 1
        if miss:
            print(t, rs[-1]["_s"], rs[-1]["ts"][:10], " ".join(trail))
print("tasks with two or more counted rejects:", sum(verdicts.values()), dict(verdicts))
