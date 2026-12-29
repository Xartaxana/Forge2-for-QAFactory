"""What exactly sits in the context and is paid for with every reply: files read, commands, harness inserts, by scope.

Usage: python drill.py <out.json> <from day YYYY-MM-DD> [max files]
Reads only ~/.claude/projects. An item's cost is its estimated size times the number of replies made while it lay in
the context (until a compaction or the end of the transcript): an estimate of the input-side tokens it took.
"""
import collections
import datetime
import glob
import json
import os
import re
import statistics
import sys

OUT, FROM = sys.argv[1], sys.argv[2]
LIMIT = int(sys.argv[3]) if len(sys.argv) > 3 else 0
HOME = os.path.expanduser("~")
IMG = 1500.0


def weight(s):
    if not s:
        return 0.0
    n = len(s)
    wide = min(n, len(s.encode("utf-8", "replace")) - n)
    return (n - wide) / 3.6 + wide / 1.7


def result_weight(content):
    if isinstance(content, str):
        return weight(content)
    w = 0.0
    if isinstance(content, list):
        for b in content:
            if isinstance(b, dict):
                t = b.get("type")
                w += weight(b.get("text") or "") if t == "text" else IMG if t == "image" else 400.0 if t == "tool_reference" else weight(json.dumps(b, ensure_ascii=False))
    return w


def local_date(ts):
    try:
        return datetime.datetime.fromisoformat(ts.replace("Z", "+00:00")).astimezone().strftime("%Y-%m-%d")
    except Exception:
        return None


TOP = re.compile(r"/(forge|\.claude|logs|measure|tests|docs|qa-factory|src|ai-packages)/")


def path_key(p):
    p = str(p or "").replace("\\", "/")
    if "/tool-results/" in p or "/tasks/" in p and ".output" in p:
        return "(saved tool outputs)"
    if "/scratchpad/" in p or "/Temp/" in p or p.startswith("/tmp/"):
        return "(scratch files)"
    p = re.sub(r".*/worktrees/[^/]+/", "/", p)
    m = TOP.search(p)
    if m:
        return p[m.start() + 1:]
    return "/".join(p.split("/")[-2:])


def bash_key(cmd):
    c = str(cmd or "").strip()
    c = re.sub(r"""^(cd\s+("[^"]*"|'[^']*'|\S+)\s*(&&|;)\s*)+""", "", c)
    c = re.sub(r"^(\w+=\S+\s+)+", "", c)
    m = re.search(r"forge[/\\]+(tools|hooks)[/\\]+(\w+\.py)\s*(--?\w[\w-]*|\w[\w-]*)?", c)
    if m:
        return "forge/%s/%s %s" % (m.group(1), m.group(2), (m.group(3) or "").strip())
    low = c.lower()
    if re.match(r"python\S*\s+(-\w+\s+)*-\s*<<|python\S*\s+(-\w+\s+)*-c\b|node\s+-e\b", low):
        return "inline script (python - <<, node -e)"
    if "pytest" in low[:80] or "unittest" in low[:80]:
        return "pytest / unittest"
    w = c.split()
    if not w:
        return "(empty)"
    if w[0] in ("git", "gh") and len(w) > 1:
        return "%s %s" % (w[0], w[1] if not w[1].startswith("-") else (w[2] if len(w) > 2 else ""))
    if w[0].startswith("python"):
        return "python <script>"
    return w[0][:24]


def text_kind(text, r, first_in_agent):
    o = r.get("origin")
    kind = o.get("kind") if isinstance(o, dict) else None
    head = text[:60].lstrip()
    if kind == "task-notification" or head.startswith("<task-notification"):
        return "text: background task notifications"
    if head.startswith("Another Claude session sent") or (kind and kind not in ("human", "task-notification")):
        return "text: messages of other sessions"
    if head.startswith("Base directory for this skill"):
        return "text: skill body"
    if head.startswith("This session is being continued"):
        return "compaction summary"
    if head.startswith("<system-reminder") or head.startswith("<local-command") or head.startswith("<command-") or r.get("isMeta"):
        return "text: system reminders in messages"
    if first_in_agent:
        return "text: brief from the main session"
    return "text: the owner's messages"


SKIP_ATT = {"prompt_snapshot", "deferred_tools_record", "credential_org", "remote_session_change", "command_permissions"}
cost = collections.defaultdict(lambda: collections.defaultdict(float))     # scope -> key -> estimated tokens paid
count = collections.defaultdict(lambda: collections.Counter())            # scope -> key -> how many items
calls = collections.defaultdict(lambda: collections.Counter())            # scope -> tool calls in one reply (0, 1, 2+)
single = collections.defaultdict(lambda: collections.Counter())           # scope -> tool of a one-call reply
small = collections.Counter()                                             # scope -> replies with under 300 output tokens at 200K+ context
replies = collections.Counter()
paid = collections.Counter()                                              # scope -> real input-side tokens
launches = collections.defaultdict(list)                                  # agent -> (replies, tokens, first context, last context)
big_results = collections.defaultdict(lambda: [0, 0.0])                   # (scope, kind) -> results over 5K tokens: count, weight
seen = set()
files = glob.glob(os.path.join(HOME, ".claude", "projects", "**", "*.jsonl"), recursive=True)
start_ts = datetime.datetime.fromisoformat(FROM).timestamp()
files = [f for f in files if os.path.getmtime(f) >= start_ts]
files.sort(key=lambda f: (os.path.basename(f).startswith("agent-"), os.path.getmtime(f)))
if LIMIT:
    files = files[:LIMIT // 2] + files[-LIMIT // 2:]
WANT = ('"user"', '"assistant"', '"attachment"', '"system"')

for n_file, f in enumerate(files):
    base = os.path.basename(f)
    is_agent = base.startswith("agent-")
    scope = "main"
    if is_agent:
        try:
            scope = json.load(open(f[:-6] + ".meta.json", encoding="utf-8")).get("agentType") or "subagent"
        except Exception:
            scope = "subagent"
    items = []          # [key, weight, replies counted when it entered]
    tools = {}
    st = {"n": 0, "overhead": None, "cur": None, "first": True, "tokens": 0, "first_real": 0, "last_real": 0}

    def add(key, w):
        if w > 0:
            items.append((key, w, st["n"]))
            count[scope][key] += 1

    def settle():
        for key, w, n0 in items:
            if st["n"] > n0:
                cost[scope][key] += w * (st["n"] - n0)
        items.clear()

    def close():
        c = st["cur"]
        st["cur"] = None
        if c is None:
            return
        u = c["usage"]
        real = int(u.get("input_tokens") or 0) + int(u.get("cache_creation_input_tokens") or 0) + int(u.get("cache_read_input_tokens") or 0)
        o = int(u.get("output_tokens") or 0)
        if st["overhead"] is None and real:
            vis = sum(w for _, w, _ in items)
            st["overhead"] = min(80_000.0, max(0.0, real - vis))
            extra = max(0.0, real - vis) - st["overhead"]
            if extra > 0:
                add("inherited context of a fork", extra)
        new = c["id"] not in seen and c["day"] is not None and c["day"] >= FROM and (real + o) > 0
        if new:
            seen.add(c["id"])
            st["n"] += 1
            replies[scope] += 1
            paid[scope] += real
            cost[scope]["system prompt and tool schemas"] += min(real, st["overhead"] or 0.0)
            calls[scope][min(c["calls"], 2)] += 1
            if c["calls"] == 1:
                single[scope][c["tool"]] += 1
            if real >= 200_000 and o < 300:
                small[scope] += 1
            st["tokens"] += real + o
            st["first_real"] = st["first_real"] or real
            st["last_real"] = real
        think = min(o, int(((u.get("output_tokens_details") or {}).get("thinking_tokens")) or 0))
        own = c["own"]
        tt = sum(own.values())
        add("own: thinking of earlier steps", think)
        for k, v in own.items():
            add(k, (o - think) * v / tt if tt else 0.0)

    try:
        fh = open(f, encoding="utf-8", errors="replace")
    except OSError:
        continue
    with fh:
        for line in fh:
            head = line[:300]
            if head.startswith('{"type":"') and head[8:].split(",", 1)[0] not in WANT:
                continue
            try:
                r = json.loads(line)
            except Exception:
                continue
            t = r.get("type")
            if t == "assistant":
                m = r.get("message")
                if not isinstance(m, dict) or not isinstance(m.get("usage"), dict):
                    continue
                mid = m.get("id") or r.get("uuid")
                cur = st["cur"]
                if cur is None or cur["id"] != mid:
                    close()
                    cur = st["cur"] = {"id": mid, "usage": m["usage"], "own": collections.Counter(), "day": local_date(r.get("timestamp") or ""), "calls": 0, "tool": ""}
                elif int(m["usage"].get("output_tokens") or 0) >= int(cur["usage"].get("output_tokens") or 0):
                    cur["usage"] = m["usage"]
                for b in m.get("content") or []:
                    if not isinstance(b, dict):
                        continue
                    bt = b.get("type")
                    if bt == "text":
                        cur["own"]["own: earlier answers in text"] += weight(b.get("text") or "")
                    elif bt == "tool_use":
                        name = b.get("name") or "?"
                        inp = b.get("input") if isinstance(b.get("input"), dict) else {}
                        cur["calls"] += 1
                        cur["tool"] = name
                        if name in ("Bash", "PowerShell"):
                            k = bash_key(inp.get("command"))
                            tools[b.get("id")] = "output: " + k
                            cur["own"]["own call text: " + ("inline script (python - <<, node -e)" if k.startswith("inline") else "shell commands")] += weight(json.dumps(inp, ensure_ascii=False))
                        elif name == "Read":
                            tools[b.get("id")] = "read: " + path_key(inp.get("file_path"))
                            cur["own"]["own call text: other tools"] += weight(json.dumps(inp, ensure_ascii=False))
                        else:
                            tools[b.get("id")] = "result: " + (name if not name.startswith("mcp__") else "mcp " + name.split("__")[1])
                            cur["own"]["own call text: " + (name if name in ("Edit", "Write", "Agent", "Task", "SendMessage") else "other tools")] += weight(json.dumps(inp, ensure_ascii=False))
                continue
            if t == "user":
                close()
                c = (r.get("message") or {}).get("content")
                if r.get("isCompactSummary"):
                    settle()
                    add("compaction summary", weight(c) if isinstance(c, str) else result_weight(c))
                    st["first"] = False
                    continue
                blocks = [{"type": "text", "text": c}] if isinstance(c, str) else (c or [])
                for b in blocks:
                    if not isinstance(b, dict):
                        continue
                    bt = b.get("type")
                    if bt == "text":
                        add(text_kind(b.get("text") or "", r, is_agent and st["first"]), weight(b.get("text") or ""))
                    elif bt == "tool_result":
                        k = tools.get(b.get("tool_use_id"), "result: ?")
                        w = result_weight(b.get("content"))
                        add(k, w)
                        if w >= 5000:
                            g = big_results[("main" if scope == "main" else "sub", k.split(":")[0])]
                            g[0] += 1
                            g[1] += w
                    elif bt == "image":
                        add("images in messages", IMG)
                st["first"] = False
                continue
            if t == "attachment":
                a = r.get("attachment") or {}
                at = a.get("type")
                if at in SKIP_ATT:
                    continue
                if at == "queued_command":
                    add(text_kind(str(a.get("prompt") or ""), {"origin": a.get("origin")}, False), weight(str(a.get("prompt") or "")))
                elif at in ("hook_success", "hook_additional_context", "hook_blocking_error", "hook_non_blocking_error"):
                    body = a.get("content") or a.get("stdout") or a.get("stderr") or ""
                    add("hook: %s" % (a.get("hookEvent") or a.get("hookName") or at), weight(body if isinstance(body, str) else json.dumps(body, ensure_ascii=False)))
                else:
                    add("insert: %s" % at, weight(json.dumps(a, ensure_ascii=False)))
        close()
        settle()
    if is_agent and st["n"]:
        launches[scope].append((st["n"], st["tokens"], st["first_real"], st["last_real"]))
    if n_file % 400 == 0:
        print("file", n_file, "of", len(files), flush=True)

result = {"from": FROM, "replies": dict(replies), "paid": dict(paid), "cost": {s: dict(v) for s, v in cost.items()}, "count": {s: dict(v) for s, v in count.items()},
          "calls": {s: dict(v) for s, v in calls.items()}, "single": {s: dict(v) for s, v in single.items()}, "small": dict(small),
          "launches": {a: v for a, v in launches.items()}, "big_results": {"%s|%s" % k: v for k, v in big_results.items()}}
json.dump(result, open(OUT, "w", encoding="utf-8"), ensure_ascii=False)


def show(title, scopes, top=26):
    agg = collections.defaultdict(float)
    cnt = collections.Counter()
    for s in scopes:
        for k, v in cost[s].items():
            agg[k] += v
        cnt.update(count[s])
    total = sum(agg.values()) or 1
    real = sum(paid[s] for s in scopes)
    n = sum(replies[s] for s in scopes)
    print("\n== %s: replies %d, input side paid %.2f bn, explained by size %.2f bn (%.0f%%)" % (title, n, real / 1e9, total / 1e9, 100 * total / (real or 1)))
    for k, v in sorted(agg.items(), key=lambda kv: -kv[1])[:top]:
        print("  %5.1f%%  %8.1fM  x%-6d %s" % (100 * v / total, v / 1e6, cnt[k], k[:70]))
    c = collections.Counter()
    for s in scopes:
        c.update(calls[s])
    allc = sum(c.values()) or 1
    one = collections.Counter()
    for s in scopes:
        one.update(single[s])
    print("  tool calls in one reply: none %.0f%%, one %.0f%%, two or more %.0f%%; one-call replies by tool: %s" % (100 * c[0] / allc, 100 * c[1] / allc, 100 * c[2] / allc, ", ".join("%s %d" % kv for kv in one.most_common(6))))
    print("  replies under 300 output tokens at a context of 200K or more: %d" % sum(small[s] for s in scopes))


subs = [s for s in cost if s != "main"]
show("main sessions", ["main"])
show("subagents, all", subs)
print("\n== launches by agent: count, replies per launch (median, p90), tokens per launch (median, p90, M), first context (median, K), last context (median, K)")
for a, v in sorted(launches.items(), key=lambda kv: -sum(x[1] for x in kv[1])):
    if len(v) < 3:
        continue
    r = sorted(x[0] for x in v); tk = sorted(x[1] for x in v)
    p90 = lambda xs: xs[min(len(xs) - 1, int(len(xs) * 0.9))]
    print("  %-16s %5d  replies %4d / %4d  tokens %5.1f / %5.1f  first %5.0f  last %5.0f" % (a, len(v), statistics.median(r), p90(r), statistics.median(tk) / 1e6, p90(tk) / 1e6, statistics.median(x[2] for x in v) / 1e3, statistics.median(x[3] for x in v) / 1e3))
print("\n== results over 5K estimated tokens (scope|kind: count, total M):", {k: (v[0], round(v[1] / 1e6, 1)) for k, v in sorted(result["big_results"].items())})
