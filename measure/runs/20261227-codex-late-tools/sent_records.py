# card: L-690YTF
"""Count the additional_tools records of every session file of a Codex home (names only, no message text)."""
import glob, json, os, sys, collections
home = sys.argv[1]
shapes = collections.Counter()
rows = []
for path in sorted(glob.glob(os.path.join(home, "sessions", "*", "*", "*", "rollout-*.jsonl"))):
    recs = []
    with open(path, encoding="utf-8") as f:
        for n, line in enumerate(f):
            try:
                d = json.loads(line)
            except ValueError:
                recs.append((n, "unreadable", None)); continue
            p = d.get("payload") if isinstance(d.get("payload"), dict) else {}
            recs.append((n, d.get("type"), p))
    sent = [(n, p) for n, kind, p in recs if kind == "response_item" and p.get("type") == "additional_tools"]
    first_model = next((n for n, kind, p in recs if kind == "response_item" and p.get("type") in ("function_call", "reasoning") or (kind == "response_item" and p.get("type") == "message" and p.get("role") == "assistant")), None)
    done = any(kind == "event_msg" and p.get("type") == "task_complete" for n, kind, p in recs)
    shape = []
    for n, p in sent:
        try:
            shape.append((n, tuple(sorted((s["name"], tuple(sorted(t["name"] for t in s["tools"]))) for s in p.get("tools")))))
        except (TypeError, KeyError):
            shape.append((n, "odd"))
    key = tuple(s for _, s in shape)
    shapes[key] += 1
    keys = sorted(set().union(*[set(p.keys()) for _, p in sent])) if sent else []
    rows.append((os.path.relpath(path, home).replace(os.sep, "/")[-62:], len(recs), [n for n, _ in shape], first_model, done, keys))
for r in rows:
    print(r)
print("--- shapes (count: per-record namespaces)")
for key, c in shapes.most_common():
    print(c, [[(ns, list(names)) for ns, names in rec] if rec != "odd" else "odd" for rec in key])
