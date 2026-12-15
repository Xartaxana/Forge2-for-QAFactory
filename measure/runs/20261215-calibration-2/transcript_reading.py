# card: C1-7 (the transcript reading of calibration 2, 15.12.2026; kept as run, not as a tool)
"""Rows 4, 18(e), 34 on the transcripts this host holds (one session: the reader's). Per role: assistant messages with tools
(grouped by message id), the share carrying one tool call, the models that ran. Row 34: prose lines after the last header
line of each Agent prompt that holds a `task:` header."""
import collections, glob, json, os, re, statistics, sys
base = os.path.expanduser("~/.claude/projects")
main = glob.glob(os.path.join(base, "*", sys.argv[1] + ".jsonl"))[0]
subs = sorted(glob.glob(os.path.join(os.path.dirname(main), sys.argv[1], "subagents", "*.jsonl")))
HEAD = re.compile(r"^(task|role|caps|given|owns|non-goals|handoff|edges|DoD|siblings|test|carry|duties|retry):")
def rows(p):
    for l in open(p, encoding="utf-8"):
        try:
            yield json.loads(l)
        except ValueError:
            continue
tools, models, prose = collections.defaultdict(dict), collections.defaultdict(collections.Counter), []
for p in [main] + subs:
    role = "coordinator" if p == main else None
    for o in rows(p):
        m = o.get("message") or {}
        c = m.get("content")
        if role is None and m.get("role") == "user":
            text = c if isinstance(c, str) else " ".join(b.get("text", "") for b in c if isinstance(b, dict))
            g = re.search(r"^role: (\w+)", text, re.M)
            role = g.group(1) if g else "other"
        if m.get("role") != "assistant" or not isinstance(c, list):
            continue
        n = sum(1 for b in c if isinstance(b, dict) and b.get("type") == "tool_use")
        mid = m.get("id") or o.get("uuid")
        tools[role or "other"][mid] = tools[role or "other"].get(mid, 0) + n
        if n:
            models[role or "other"][m.get("model", "?")] += 0
        models[role or "other"][m.get("model", "?")] += 1 if mid else 0
        if p == main:
            for b in c:
                if isinstance(b, dict) and b.get("type") == "tool_use" and b.get("name") == "Agent":
                    lines = str((b.get("input") or {}).get("prompt", "")).split("\n")
                    hs = [i for i, l in enumerate(lines) if HEAD.match(l)]
                    if hs and any(l.startswith("task:") for l in lines):
                        prose.append(sum(1 for l in lines[hs[-1] + 1:] if l.strip() and not l.startswith("  ")))
print("transcripts: 1 main + %d subagents of session %s" % (len(subs), sys.argv[1][:8]))
for role, d in sorted(tools.items()):
    w = [n for n in d.values() if n]
    one = sum(1 for n in w if n == 1)
    print("18(e) %-12s messages with tools %4d | one call %4d (%d %%) | models %s" % (role, len(w), one, round(100 * one / len(w)) if w else 0, dict(models[role])))
print("34: dispatches with a header: %d | prose lines after the header: median %s, max %s" % (len(prose), statistics.median(prose) if prose else "-", max(prose) if prose else "-"))
