# card: C2-6 (role-seeded sets; the LOSS review of the single exam of 02.12.2026, W-349, W-351, L-124; kept as run, not as a tool)
import json,glob,re,collections,os,sys
base=os.path.abspath(".").replace("/", os.sep)
cls=collections.Counter(); rows=[]
for f in sorted(glob.glob("*/*/out/raw.txt")):
    t=open(f,encoding="utf-8",errors="replace").read()
    m=re.search(r'"permission_denials":(\[\{.*?\])\s*,\s*"',t)
    if not m: continue
    parts=f.replace("\\","/").split("/"); stamp,run=parts[0],parts[1]
    own=os.path.join(base,stamp,run).lower().replace("/", "\\")
    d=json.loads(m.group(1)); kinds=set()
    for x in d:
        i=x.get("tool_input",{}); p=str(i.get("file_path") or i.get("path") or i.get("pattern") or "")
        pn=p.replace("/","\\").lower()
        kinds.add("own" if pn.startswith(own) else ("relative" if not re.match(r"^[a-z]:",pn) else "outside"))
    k="+".join(sorted(kinds)); cls[k]+=1
    rows.append((run,k,len(d)))
print(base); print(cls)
for r in rows:
    if r[1]!="outside": print(*r)
