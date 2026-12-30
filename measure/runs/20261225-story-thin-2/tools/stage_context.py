# card: A27
# The repeated thin pass, operator script (run from the repository root): per stage of a story run: context size at the first and last model call, and what filled it
# (bytes of tool results by tool, a Bash command told only by its first word, a factory command by its first three).
import sys, importlib, json, re, collections
sys.path.insert(0, "measure/tools"); sys.path.insert(0, "measure/mybooks/seeded")
arm = importlib.import_module("arm"); sc = importlib.import_module("stage_cost")
def label(name, inp):
    if name != "Bash": return name.replace("mcp__playwright__", "pw:")
    cmd = str(inp.get("command", "")).strip()
    cmd = re.sub(r"^(?:cd\s+\S+\s*(?:&&|;)\s*)+", "", cmd)
    cmd = re.sub(r"^(?:[A-Z_]+=\S+\s+)+", "", cmd)
    m = re.search(r"(?:^|[\s;&|/\\])factory(?:\.exe)?[\"']?\s+([a-z_]+)(?:\s+([a-z_]+))?", cmd)
    if m: return "factory " + " ".join(x for x in m.groups() if x)
    first = re.split(r"[\s;|&]", cmd.replace('"', ""))[0].split("/")[-1].split("\\")[-1]
    return "sh:" + first[:12]
for run in sys.argv[1:]:
    work = arm.prepared_record("C:/QAFactory/mybooks-runs/%s/free+factory" % run)["work"]
    print("=====", run)
    for f in arm.transcripts(work):
        if "subagents" not in f.parts: continue
        said = sc.user_text(f); st = sorted(set(sc.BRIEF.findall(said.replace("\\", "/"))))
        ctx, uses, sizes, seen = [], {}, collections.Counter(), set()
        first_user = None
        for line in f.read_text(encoding="utf-8", errors="replace").split("\n"):
            d = arm.doc_of(line) or {}; m = d.get("message")
            if not isinstance(m, dict): continue
            c = m.get("content")
            if m.get("role") == "assistant":
                u = m.get("usage") or {}; mid = m.get("id")
                if mid not in seen and u:
                    seen.add(mid); ctx.append(u.get("input_tokens", 0) + u.get("cache_read_input_tokens", 0) + u.get("cache_creation_input_tokens", 0))
                for b in c if isinstance(c, list) else []:
                    if isinstance(b, dict) and b.get("type") == "tool_use": uses[b.get("id")] = label(b.get("name", "?"), b.get("input") or {})
            elif m.get("role") == "user":
                if first_user is None: first_user = len(json.dumps(c, ensure_ascii=False))
                for b in c if isinstance(c, list) else []:
                    if isinstance(b, dict) and b.get("type") == "tool_result":
                        cc = b.get("content")
                        txt = cc if isinstance(cc, str) else "".join(x.get("text", "") for x in cc or [] if isinstance(x, dict) and x.get("type") == "text")
                        img = 0 if isinstance(cc, str) else sum(1 for x in cc or [] if isinstance(x, dict) and x.get("type") == "image")
                        sizes[uses.get(b.get("tool_use_id"), "?")] += len(txt); sizes["(images)"] += img * 1000
        if not ctx: continue
        top = ", ".join("%s %dK" % (k, v // 1000) for k, v in sizes.most_common(12))
        print("%-8s calls %3d | context first %4dK, mid %4dK, last %4dK | brief %3dK chars | results total %4dK chars: %s" % ("+".join(st) or "?", len(ctx), ctx[0] // 1000, ctx[len(ctx) // 2] // 1000, ctx[-1] // 1000, (first_user or 0) // 1000, sum(sizes.values()) // 1000, top))
