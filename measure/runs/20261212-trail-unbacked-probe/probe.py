# card: C1-4 (the trail_unbacked probe of L-4 / L-437PKP, 12.12.2026; kept as run, not as a tool)
import json, re, os, sys
J="logs/journal/a7f77d62-7536-5efd-93d4-7863fc0c95a3.jsonl"
SUB="/root/.claude/projects/-home-user-Forge2-for-QAFactory/a7f77d62-7536-5efd-93d4-7863fc0c95a3/subagents"
owns={}; handles={}
for l in open(J):
    e=json.loads(l)
    if e["event"]=="prepare": owns[e["task"]]=e.get("owns") or e["note"]
    if e["event"]=="dispatch":
        m=re.search(r"role:(critic|scout) handle:(a[0-9a-f]+)", e["note"])
        if m: handles[e["task"]]=(m.group(1),m.group(2))
PAT=r"[\w./-]+\.(?:py|md|json|yaml|jsonl|txt|go|sh)\b"
tot=unb=reports=0
for t,(role,h) in handles.items():
    tp=os.path.join(SUB,"agent-%s.jsonl"%h)
    if not os.path.exists(tp): continue
    calls=[]; final=""
    for line in open(tp,encoding="utf-8"):
        try: ev=json.loads(line)
        except: continue
        c=(ev.get("message") or {}).get("content")
        if not isinstance(c,list): continue
        for x in c:
            if x.get("type")=="tool_use": calls.append(json.dumps(x.get("input"),ensure_ascii=False))
            elif x.get("type")=="tool_result": calls.append(json.dumps(x.get("content"),ensure_ascii=False))
            elif x.get("type")=="text" and ev.get("type")=="assistant": final=x.get("text","")
    blob="\n".join(calls)
    # trail source: the review file named in owns, else the final message
    o=json.dumps(owns.get(t,""))
    m=re.search(r"forge/specs/[\w./-]+\.md",o)
    text=open(m.group(0),encoding="utf-8").read() if m and os.path.exists(m.group(0)) else final
    trail=text.split("## Trail",1)[1] if "## Trail" in text else (text.split("trail",1)[1] if "trail" in text.lower() and "trail" in text else text)
    paths=sorted(set(re.findall(PAT,trail)))
    bad=[p for p in paths if os.path.basename(p) not in blob]
    reports+=1; tot+=len(paths); unb+=len(bad)
    if bad: print(t,role,len(paths),"unbacked:",bad[:6])
print("reports",reports,"trail paths",tot,"unbacked",unb)
