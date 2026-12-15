# card: C1-7 (the journal reading of calibration 2, 15.12.2026; the window starts at W, a task is judged when it has a line in the window; kept as run, not as a tool)
import json, glob, collections, re, sys
rows = []
for p in sorted(glob.glob("logs/journal/*.jsonl")):
    for n, l in enumerate(open(p, encoding="utf-8"), 1):
        r = json.loads(l); r["_s"] = p.split("/")[-1][:8]; r["_n"] = n; rows.append(r)
rows.sort(key=lambda r: r["ts"])
W = sys.argv[1] if len(sys.argv) > 1 else "2026-12-08T07:30:00Z"
all_rows = rows
rows = [r for r in all_rows if r["ts"] >= W]
live = {r["task"] for r in rows}
print("window from", W, "| lines:", len(rows), "of", len(all_rows), "| sessions:", len({r["_s"] for r in rows}), "| tasks:", len(live))
by_task = collections.defaultdict(list)
for r in all_rows:
    if r["task"] in live:
        by_task[r["task"]].append(r)
def role_of(note):
    m = re.search(r"role:(\w+)", note or ""); return m.group(1) if m else "?"
# check 3: two rejects at one tier with no escalated between/after
c3 = []; esc_no_reject = []
for t, rs in by_task.items():
    rej = [r for r in rs if r["event"] == "reject" and "phantom" not in r["note"] and "dead session" not in r["note"] and "launch failed" not in r["note"]]
    esc = [r for r in rs if r["event"] == "escalated"]
    if esc and not rej:
        esc_no_reject.append(t)
    streak = 0; bad = False
    for r in rs:
        if r["event"] == "escalated": streak = 0
        elif r in rej:
            streak += 1
            conv = r["note"].startswith("converging")
            if (streak == 2 and not conv) or streak >= 3: bad = True
    if bad: c3.append((t, len(rej), len(esc)))
print("check3: tasks with rejects:", sum(1 for t, rs in by_task.items() if any(r["event"] == "reject" for r in rs)),
      "| two rejects in a row without escalated (non-converging 2nd, or a 3rd):", len(c3))
for x in c3: print("   ", x)
print("check3: escalated with no reject trail:", len(esc_no_reject), esc_no_reject[:12])
# check 6: dispatch with no accept/reject after it
open_ = []
acc_no_basis = []
for t, rs in by_task.items():
    last_d = max((i for i, r in enumerate(rs) if r["event"] == "dispatch"), default=None)
    if last_d is None: continue
    if not any(r["event"] in ("accept", "reject") for r in rs[last_d + 1:]):
        open_.append((t, rs[last_d]["ts"][:10], rs[last_d]["_s"], role_of(rs[last_d]["note"])))
print("check6: tasks whose last dispatch has no accept or reject:", len(open_))
for x in open_: print("   ", x)
acc = [r for r in rows if r["event"] == "accept"]
roles = {}
for t, rs in by_task.items():
    ds = [role_of(r["note"]) for r in rs if r["event"] == "dispatch"]
    roles[t] = ds
bacc = [r for r in acc if "builder" in roles.get(r["task"], [])]
no_wit = [r for r in bacc if not r.get("witness")]
no_crit = [r for r in bacc if "critic" not in roles.get(r["task"], []) and "critic" not in r["note"]]
print("check6/18: accepts:", len(acc), "| on tasks with a builder dispatch:", len(bacc), "| of them without a stored witness:", len(no_wit),
      "| with no critic dispatch on the task and no 'critic' in the note:", len(no_crit))
for r in no_wit[:40]: print("    no witness:", r["task"], r["ts"][:10], r["_s"], r["note"][:110])
for r in no_crit[:40]: print("    no critic:", r["task"], r["ts"][:10], r["_s"], r["note"][:110])
# K11 scout accepts with no spot check
sacc = [r for r in acc if roles.get(r["task"]) and set(roles[r["task"]]) == {"scout"}]
nospot = [r for r in sacc if not re.search(r"spot|check|verif|trail|control", r["note"], re.I)]
print("K11: scout-only accepts:", len(sacc), "| note names no spot check:", len(nospot))
for r in nospot[:10]: print("   ", r["task"], r["_s"], r["note"][:140])
# K6 critic dispatch lines without reviewed:
cd = [r for r in rows if r["event"] == "dispatch" and "role:critic" in r["note"]]
print("K6: critic dispatch lines:", len(cd), "| without reviewed:", sum(1 for r in cd if "reviewed:" not in r["note"]))
# K8 accepts with fixes checked by Lead
k8 = [r for r in acc if "fixes checked by Lead" in r["note"]]
print("K8: accepts with 'fixes checked by Lead':", len(k8), [(r["task"], r["_s"]) for r in k8][-8:])
# K5 cap_warning / cut by role
cw = collections.Counter((r["event"], (roles.get(r["task"]) or ["?"])[-1]) for r in rows if r["event"] in ("cap_warning", "cut"))
print("K5: cap lines by last dispatched role:", dict(cw))
# refuse lines
print("refuse lines by writer:", dict(collections.Counter(r["by"] for r in rows if r["event"] == "refuse")))
# defect_found
print("defect_found:", len([r for r in rows if r["event"] == "defect_found"]))
# reject causes
print("reject causes:", dict(collections.Counter(r.get("cause") or re.search(r"failure_class: (\w+)", r["note"] + " failure_class: none").group(1) for r in rows if r["event"] == "reject")))
print("builder rejects (cause capability|spec) / builder accepts:",
      sum(1 for r in rows if r["event"] == "reject" and "builder" in roles.get(r["task"], []) and (r.get("cause") in ("capability", "spec"))), "/", len(bacc))
# escalated to architect, ask_owner
print("escalated by target:", dict(collections.Counter(r["note"].split(":")[0] for r in rows if r["event"] == "escalated")))
print("dispatch_skipped by agent:", dict(collections.Counter(r["note"].split(":")[0] for r in rows if r["event"] == "dispatch_skipped")))
print("dispatches by role:", dict(collections.Counter(role_of(r["note"]) for r in rows if r["event"] == "dispatch")))
print("session_end lines:", [(r["_s"], r["ts"][:10]) for r in rows if r["event"] == "session_end"])
