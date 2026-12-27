# card: L-690YTF
"""For every session file with two additional_tools records: the record kinds between them (names only)."""
import glob, json, os, sys
home = sys.argv[1]
n_split = 0
for path in sorted(glob.glob(os.path.join(home, "sessions", "*", "*", "*", "rollout-*.jsonl"))):
    recs = []
    for line in open(path, encoding="utf-8"):
        try:
            d = json.loads(line)
        except ValueError:
            recs.append(("unreadable", {})); continue
        recs.append((d.get("type"), d.get("payload") if isinstance(d.get("payload"), dict) else {}))
    at = [i for i, (k, p) in enumerate(recs) if k == "response_item" and p.get("type") == "additional_tools"]
    if len(at) < 2:
        continue
    n_split += 1
    def tag(k, p):
        t = p.get("type")
        if k == "response_item" and t == "message":
            return "msg:" + str(p.get("role"))
        if k == "response_item" and t in ("function_call", "custom_tool_call", "mcp_tool_call"):
            return "call:" + str(p.get("namespace") or "") + "/" + str(p.get("name"))
        if k == "response_item":
            return "ri:" + str(t)
        if k == "event_msg":
            return "ev:" + str(t)
        return str(k)
    calls = [(i, tag(k, p)) for i, (k, p) in enumerate(recs) if tag(k, p).startswith("call:")]
    turns = [i for i, (k, p) in enumerate(recs) if k == "turn_context"]
    started = [i for i, (k, p) in enumerate(recs) if k == "event_msg" and p.get("type") == "task_started"]
    done = any(k == "event_msg" and p.get("type") == "task_complete" for k, p in recs)
    tokens = [i for i, (k, p) in enumerate(recs) if k == "event_msg" and p.get("type") == "token_count"]
    print(os.path.basename(path)[8:27], "records", len(recs), "tools at", at, "turn_context", turns[:3], "task_started", started[:2],
          "first token_count", tokens[:1], "first call", calls[:1], "calls before 2nd", sum(i < at[1] for i, _ in calls), "done", done)
    if n_split in (1, 16):
        print("   ", [tag(k, p) for k, p in recs[:at[1] + 3]])
print("split files:", n_split)
