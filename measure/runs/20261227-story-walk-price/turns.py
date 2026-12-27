# card: L-698CWD
# Per hand-out of a measured run: the brief's bytes, turns, context at the first call and the largest, tokens written, read and out, price.
# Usage, from the repository root: python -B measure/runs/20261227-story-walk-price/turns.py thin3-story-1b thin3-story-2 thin3-request-1
import re,sys,os
from pathlib import Path
sys.path.insert(0,"measure/tools"); sys.path.insert(0,"measure/mybooks/seeded")
import arm, stage_cost as sc
ONE=re.compile(r"briefs/+(\d+-[^/\s]+?\.md)")
for name in sys.argv[1:]:
    d="C:/QAFactory/mybooks-runs/%s/free+factory"%name
    work=arm.prepared_record(d)["work"]
    at=str(arm.read_strict(d+"/run.json").get("start"))[:10]
    size={p.name:p.stat().st_size for p in Path(work).glob(".light-factory/free/*/briefs/*.md")} or {p.name:p.stat().st_size for p in Path(work).rglob("briefs/*.md")}
    print("==",name,"briefs",len(size))
    for f in arm.transcripts(work):
        sub="subagents" in Path(f).parts
        named=sorted(set(ONE.findall(sc.user_text(Path(f)).replace("\\","/")))) if sub else ["leading"]
        calls=sc.calls_of(Path(f)); 
        if not calls: continue
        c=[arm.counts_of(u) for m,u in calls.values()]
        ctx=[x["in"]+x["cache_read"]+x["cache_write"]+x["cache_write_1h"] for x in c]
        p,_=sc.price_of(name,calls,at)
        print("%-34s bytes %-14s turns %3d ctx %6d..%6d write %6d read %8d out %6d  %.3f"%("+".join(named)[:34],"+".join(str(size.get(n)) for n in named)[:14],len(c),ctx[0],max(ctx),sum(x["cache_write"]+x["cache_write_1h"]+x["in"] for x in c),sum(x["cache_read"] for x in c),sum(x["out"] for x in c),p))
