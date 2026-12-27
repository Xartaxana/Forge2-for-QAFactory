# card: L-677NVY
from exp import *
w=world("w1")
# E4 owns across clones after merge
c=cl(w,"w1c")
a=new(w,"p","s1"); b=new(c,"p","s2"); print("E4",a[0],b[0],tid(a[1]),tid(b[1])); commit(w); commit(c)
sh(w,"pull","-q","--no-rebase",c,"main"); print("E4 open after merge:",run("journal.py",w,"open")[1])
# E9 repeat on a held record
i=st(w)[0]["id"]; print("take",wset(w,"s1",i,"--state","in_work")); print("E9 repeat by s2:",run("worklist.py",w,"--session","s2","repeat",i,"--source","session:s2"))
print("E9 take history entry:",[h for h in st(w)[0]["history"] if h["to"]=="in_work"])
# E2 branch switch, same session
w=world("w2"); sh(w,"checkout","-qb","x"); a=new(w,"p","s1"); commit(w); sh(w,"checkout","-q","main"); sh(w,"checkout","-qb","y"); b=new(w,"q","s1"); print("E2",tid(a[1]),tid(b[1])); commit(w)
m=sh(w,"merge","-q","x",ok=False); print("E2 merge",m.returncode,m.stdout[-300:])
# E3b one session, two clones
w=world("w3"); c=cl(w,"w3c"); print("E3b",tid(new(w,"p","s1")[1]),tid(new(c,"q","s1")[1]))
# E1 same second, session names order differently from write order
w=world("w4"); a=tid(new(w,"p","zz")[1])
def same():
    for k in range(60):
        while time.time()%1>0.03: time.sleep(0.003)
        r1=run("journal.py",w,"--event","reject","--task",a,"--cause","tooling","--note","failure_class: tooling; launch failed: x","--session","zz")
        r2=new(w,"p","aa","--task",a)
        L=[json.loads(x) for f in ("aa","zz") for x in open(w+"/logs/journal/%s.jsonl"%f)]
        t=[max(x["ts"] for x in L if x["event"]==e) for e in ("reject","prepare")]
        if r2[0]==0 and t[0]==t[1]: return k,r1[0],r2[0],t
    return None
print("E1",same()); print("E1 open:",run("journal.py",w,"open")[1]); r=new(w,"p","bb"); print("E1 other task on p:",r[0],tid(r[1])); print(run("journal.py",w,"--event","dispatch","--task",a,"--note","role:builder h","--session","aa"))
