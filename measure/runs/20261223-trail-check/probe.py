# card: L-437PKP (the trail check re-measured on today's transcripts, 23.12.2026; kept as run, not as a tool)
"""Real trails of every critic and scout dispatch on this host whose transcript is readable, plus three planted names each."""
import glob, json, os, re, sys, collections
sys.stdout.reconfigure(encoding="utf-8")
PROJ = os.path.expanduser("~/.claude/projects")
NAME = re.compile(r"(?<![\w*])[\w./\\:-]*[\w-]\.(?:py|md|json|jsonl|yaml|yml|txt|go|sh|toml|html)\b", re.I)
HEAD = re.compile(r"^[\s#*\d.()-]*trail\b", re.I)
STOP = re.compile(r"^(?:#{1,6}\s|[\s#*\d.()-]*not done\b)", re.I)
DISP = re.compile(r"role:(critic|scout)\b.*?handle:(a[0-9a-f]+)")
def trail(text):
    ls = text.split("\n"); at = [i for i, l in enumerate(ls) if HEAD.match(l)]
    if not at: return None
    i = at[-1]; out = [ls[i]]
    for l in ls[i+1:]:
        if STOP.match(l): break
        out.append(l)
    return "\n".join(out)
base = lambda p: re.split(r"[\\/]", p)[-1].lower()
def read(path, report):
    use, seen, last, skip, own = {}, [], "", set(), None
    for l in open(path, encoding="utf-8"):
        try: o = json.loads(l)
        except ValueError: continue
        if o.get("type") not in ("assistant", "user"): continue
        c = (o.get("message") or {}).get("content")
        if not isinstance(c, list): continue
        for b in c:
            if not isinstance(b, dict): continue
            if b.get("type") == "tool_use":
                s = json.dumps(b.get("input"), ensure_ascii=False)
                if b.get("name") == "SubagentHandback":
                    last = str((b.get("input") or {}).get("message", "")); skip.add(b["id"])
                elif report and base(report) in s.lower():
                    skip.add(b["id"])
                    if b.get("name") == "Write": own = b["input"].get("content")
                else: seen.append(s)
            elif b.get("type") == "tool_result" and b.get("tool_use_id") not in skip:
                seen.append(json.dumps(b.get("content"), ensure_ascii=False))
            elif b.get("type") == "text" and o["type"] == "assistant": last = last if last and not b["text"].strip() else b["text"]
    return "\n".join(seen).lower(), last, own
n = collections.Counter()
for j in glob.glob("logs/journal/*.jsonl"):
    owns = {}
    sid = os.path.basename(j)[:-6]
    for l in open(j, encoding="utf-8"):
        try: e = json.loads(l)
        except ValueError: continue
        if e.get("event") == "prepare": owns[e["task"]] = json.dumps(e.get("owns") or "")
        m = DISP.search(e.get("note") or "") if e.get("event") == "dispatch" else None
        if not m: continue
        role = m.group(1); n[role + " dispatches"] += 1
        f = glob.glob(os.path.join(PROJ, "*", sid, "subagents", "agent-%s.jsonl" % m.group(2)))
        if not f: n[role + " no transcript"] += 1; continue
        r = re.search(r"forge/specs/[\w./-]+\.md", owns.get(e["task"], "")) if role == "critic" else None
        blob, last, own = read(f[0], r and r.group(0))
        if role == "critic" and r is None:
            q = re.search(r"report:\s*(\S+\.md)", last); r = q
            if q: blob, last, own = read(f[0], q.group(1))
        path = r and r.group(r.lastindex or 0)
        text = open(path, encoding="utf-8").read() if path and os.path.exists(path) else (own or last)
        t = trail(text)
        if t is None: n[role + " no trail"] += 1; print("NOTRAIL", role, sid[:8], e["task"], repr(text[:80])); continue
        names = sorted({base(x) for x in NAME.findall(t) if ".." not in x} - {base(path or "")})
        bad = [x for x in names if x not in blob]
        n[role + " trails"] += 1; n[role + " names"] += len(names); n[role + " flagged"] += len(bad)
        n[role + " empty"] += not names
        if bad: n[role + " trails flagged"] += 1; print("FLAG", role, sid[:8], e["task"], len(names), bad[:8])
        for p in ("no_such_file_zz.py", "retro.py", "rules.md"): n["planted %s caught" % p] += p not in blob
for k in sorted(n): print(k, n[k])
