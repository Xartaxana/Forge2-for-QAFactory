# card: L-690YTF
"""Run the adapter's own pure proofs over the session files with two additional_tools records (read only)."""
import glob, json, os, sys, collections
sys.path.insert(0, sys.argv[2])
import codex_arm as c
home = sys.argv[1]
out = collections.Counter()
for path in sorted(glob.glob(os.path.join(home, "sessions", "*", "*", "*", "rollout-*.jsonl"))):
    try:
        records = c.records_of(path)
    except Exception as e:
        out["unreadable"] += 1; continue
    at = [i for i, (k, p) in enumerate(records) if k == "response_item" and p.get("type") == "additional_tools"]
    if len(at) != 2:
        continue
    k, p = records[at[1] - 1]
    meta = p.get("internal_chat_message_metadata_passthrough")
    kinds = meta.get("content_item_kinds") if isinstance(meta, dict) else None
    ours, why = c.tool_records(records)
    efforts = sorted({str(q.get("effort")) for kk, q in records if kk == "turn_context"})
    row = ("before 2nd: %s %s %s kinds=%s" % (k, p.get("type"), p.get("role"), kinds), "sent_why: %s" % c.sent_why(records),
           "tool_records: %s" % why, "kinds_why: %s" % c.kinds_why(records), "efforts=%s" % efforts)
    out[row] += 1
for row, n in out.most_common():
    print(n, row)
