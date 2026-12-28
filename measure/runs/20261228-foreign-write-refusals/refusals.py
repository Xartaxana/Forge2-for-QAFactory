# card: L-642XKW
"""Refusals of foreign_write since 2026-12-23 with the refused command, from local transcripts."""
import collections, glob, json, os, re, sys
root = os.path.expanduser("~/.claude/projects/")
files = [root + l.strip() for l in open(sys.argv[1])]  # grep -rlF --include=*.jsonl "in the main checkout, rule (" over the folder of this project
out = []
for f in files:
    cmds = {}
    try:
        for line in open(f, encoding="utf-8", errors="replace"):
            if '"tool_use"' not in line and "in the main checkout, rule (" not in line:
                continue
            try:
                r = json.loads(line)
            except ValueError:
                continue
            c = (r.get("message") or {}).get("content")
            if not isinstance(c, list):
                continue
            for p in c:
                if p.get("type") == "tool_use":
                    cmds[p["id"]] = (r.get("cwd"), (p.get("input") or {}).get("command", ""))
                elif p.get("type") == "tool_result":
                    t = json.dumps(p.get("content"), ensure_ascii=False)
                    m = re.search(r"hook error.{0,60}foreign_write: refused .{0,3000}?in the main checkout, rule \((\w)\)", t)
                    if m and r.get("timestamp", "") >= "2026-12-23":
                        cwd, cmd = cmds.get(p["tool_use_id"], ("?", "?"))
                        out.append((r["timestamp"][:16], m.group(1), cwd, cmd, os.path.basename(f)[:14]))
    except OSError:
        pass
seen, rows = set(), []
for o in sorted(out):
    if o[3][:300] + o[0] not in seen:
        seen.add(o[3][:300] + o[0]); rows.append(o)
cls = collections.Counter()
for ts, letter, cwd, cmd, f in rows:
    git = [x.strip()[:170] for x in re.split(r"[\n;]|&&", cmd) if re.search(r"\bgit\b", x)]
    var = bool(re.search(r"(cd|-C)\s+\"?\$", cmd)); asg = bool(re.search(r"(^|[\s;])\w+=(\"|')?(/|[A-Za-z]:)", cmd))
    k = "%s var=%s assigned=%s" % (letter, var, asg); cls[k] += 1
    cd = re.findall(r"(?:cd|-C)\s+\S+", cmd)[:3]
    print(ts, letter, "var" if var else "-", "asg" if asg else "-", "|", (cwd or "")[-28:], "|", cd, "|", git[:2])
print(cls, len(rows))
