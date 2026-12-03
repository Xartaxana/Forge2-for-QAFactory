# card: C2-6 (role-seeded sets; the LOSS review of the single exam of 02.12.2026, W-349, W-351, L-124; kept as run, not as a tool)
import json,glob,datetime,statistics,collections
S="C:/Users/i_mas/AppData/Local/Temp/claude/57a17d91168f4ad2/4a36c8e4-7014-410b-9d48-a3b36ca0cd1a/scratchpad/guide/own.txt"
den=set(l.strip() for l in open(S) if l.strip())
P=lambda s: datetime.datetime.strptime(s,"%Y-%m-%dT%H:%M:%SZ")
runs=[]
for f in glob.glob("*/*/out/run.json"):
    try: r=json.load(open(f,encoding="utf-8"))
    except Exception: continue
    if not r.get("start") or not r.get("end"): continue
    runs.append((r["run"],P(r["start"]),P(r["end"]),r["arm"],r["fingerprint"].get("model","?")))
def conc(t): return sum(1 for _,a,b,_,_ in runs if a<=t<=b)
d=[conc(a) for n,a,b,_,_ in runs if n in den]; o=[conc(a) for n,a,b,_,_ in runs if n not in den]
print("runs",len(runs),"denied",len(d))
print("concurrency at start: denied median %s mean %.1f | others median %s mean %.1f max %s"%(statistics.median(d),statistics.mean(d),statistics.median(o),statistics.mean(o),max(o)))
# denial rate by concurrency bucket
b=collections.defaultdict(lambda:[0,0])
for n,a,_,_,_ in runs:
    c=conc(a); k=min(c//5*5,40); b[k][1]+=1; b[k][0]+= n in den
for k in sorted(b): print("conc %2d-%2d: %d/%d"%(k,k+4,b[k][0],b[k][1]))
by=collections.Counter((arm,m) for n,_,_,arm,m in runs if n in den); tot=collections.Counter((arm,m) for n,_,_,arm,m in runs)
for k in sorted(tot): print(k, "%d/%d"%(by[k],tot[k]))
