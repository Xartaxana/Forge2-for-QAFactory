# card: L-677NVY
from exp import *
def par(t,r,argl,wrap):
    ps=[subprocess.Popen([sys.executable,"-B",wrap or T+t,"--root",r]+a,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True) for a in argl]
    return [(p.communicate()[0],p.returncode)[::-1] for p in ps]
A=lambda s,t:["--session",s,"add","--kind","task","--topic","gates","--text",t,"--source","session:s1","--new","--priority","P2","--title-ru","имя","--feature","queue"]
for nolock in (False,True):
    bad=dict(take=0,add8=0,path=0,sameid=0,ids8=0,jl=0); N=10; walls=[]
    for k in range(N):
        w=world("p") if k==0 else w
        i=st(w)[0]["id"]; wset(w,st(w)[0].get("by") or "s1",i,"--state","open")
        r=par("worklist.py",w,[["--session",s,"set",i,"--state","in_work"] for s in ("s1","s2")],nolock and HERE+"/nl_worklist.py"); bad["take"]+=[x[0] for x in r].count(0)!=1
        t=time.time(); r=par("worklist.py",w,[A("u%d"%j,"k%d-%d"%(k,j)) for j in range(8)],nolock and HERE+"/nl_worklist.py"); walls.append(time.time()-t)
        have={x["text"] for x in st(w)}; bad["add8"]+=any(c==0 and "k%d-%d"%(k,j) not in have for j,(c,_) in enumerate(r))
        own="d%d"%k; r=par("dispatch.py",w,[newargs(w+"/"+own+" (new)",s) for s in ("a","b")],nolock and HERE+"/nl_dispatch.py"); bad["path"]+=[x[0] for x in r].count(0)!=1
        r=par("dispatch.py",w,[newargs(w+"/e%d%d (new)"%(k,j),"a") for j in range(2)],nolock and HERE+"/nl_dispatch.py"); ids=[tid(x[1]) for x in r]; bad["sameid"]+=ids[0]==ids[1]
        r=par("dispatch.py",w,[newargs(w+"/f%d%d (new)"%(k,j),"q%d"%j) for j in range(8)],nolock and HERE+"/nl_dispatch.py"); ids=[tid(x[1]) for x in r]; bad["ids8"]+=len(set(ids))!=8 or [x[0] for x in r]!=[0]*8
        L=lambda:sum(1 for _ in open(w+"/logs/journal/r.jsonl")) if os.path.exists(w+"/logs/journal/r.jsonl") else 0
        n=L(); par("journal.py",w,[["--event","refuse","--note","w%d"%j,"--session","r"] for j in range(8)],nolock and HERE+"/nl_journal.py"); bad["jl"]+=L()-n!=8
    print("NOLOCK" if nolock else "lock",N,"rounds, violations seen:",bad,"add8 wall max %.2f"%max(walls))
