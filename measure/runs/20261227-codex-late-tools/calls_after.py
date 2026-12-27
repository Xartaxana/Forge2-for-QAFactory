# card: L-690YTF
"""For every session file with two additional_tools records: the calls of our tools and where the first stands."""
import glob, os, sys
home = sys.argv[1]
sys.path.insert(0, sys.argv[2])
import codex_arm as c
rows = []
for path in sorted(glob.glob(os.path.join(home, "sessions", "*", "*", "*", "rollout-*.jsonl"))):
    recs = c.records_of(path)
    at = [i for i, (k, p) in enumerate(recs) if k == "response_item" and p.get("type") == "additional_tools"]
    if len(at) != 2:
        continue
    ours = [i for i, (k, p) in enumerate(recs)
            if k == "response_item" and p.get("type") == "function_call" and p.get("namespace") == c.NAMESPACE]
    done = any(k == "event_msg" and p.get("type") == "task_complete" for k, p in recs)
    rows.append((os.path.basename(path)[8:27], len(recs), at[1], len(ours), ours[0] if ours else None, done))
print("(start, records, second tools record, calls of ours, first call of ours, task_complete)")
for r in rows:
    print(r)
after = [r for r in rows if r[3] and r[4] > r[2]]
print("with a call of ours after the second record: %d of %d; finished among them: %d" % (len(after), len(rows), sum(r[5] for r in after)))
