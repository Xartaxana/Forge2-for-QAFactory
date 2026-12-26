# card: L-677NVY
from exp import *
def note(r,s,i,t): x=wset(r,s,i,"--note",t); assert x[0]==0,x
# E5 refused merge: theirs' journal lines are in the tree, dispatch new works
w=world("m1"); c=cl(w,"m1c"); i=st(w)[0]["id"]
wset(w,"s1",i,"--state","in_work"); wset(c,"s2",i,"--state","in_work"); new(c,"cp","s2"); commit(w); commit(c)
m=sh(w,"pull","-q","--no-rebase",c,"main",ok=False); print("E5",m.returncode,[l for l in (m.stdout+m.stderr).splitlines() if "conflict:" in l]," holder",st(w)[0]["by"],"s2 journal in tree:",os.path.exists(w+"/logs/journal/s2.jsonl"))
r=new(w,"cp","s1"); print("E5 new during the stopped merge",r[0],[l for l in r[1].splitlines() if l.startswith("held")]); r=new(w,"zz","s1"); print("E5 other path",r[0],tid(r[1]))
sh(w,"merge","--abort"); print("after abort s2 journal:",os.path.exists(w+"/logs/journal/s2.jsonl"),"s1 line kept:",os.path.exists(w+"/logs/journal/s1.jsonl")); commit(w)
r=new(w,"cp","s1"); print("E5 cp after abort",r[0])
# after refusal: release on ours, merge again, then the other way
commit(w); wset(w,"s1",i,"--state","open"); commit(w); m=sh(w,"pull","-q","--no-rebase",c,"main",ok=False); print("E5 release then merge",m.returncode,st(w)[0].get("by"),[(h["from"],h["to"],h["note"]) for h in st(w)[0]["history"]][-4:])
m=sh(c,"pull","-q","--no-rebase",w,"main",ok=False); print("back",m.returncode)
# E7 criss-cross of two roots
w=world("x1"); c=cl(w,"x1c"); i=st(w)[0]["id"]
note(w,"s1",i,"a1"); commit(w); wset(c,"s2",i,"--state","in_work"); commit(c)
a1=sh(w,"rev-parse","HEAD").stdout.strip(); b1=sh(c,"rev-parse","HEAD").stdout.strip()
sh(w,"fetch","-q",c,"main"); sh(c,"fetch","-q",w,"main")
print("E7",sh(w,"merge","-q",b1,ok=False).returncode,sh(c,"merge","-q",a1,ok=False).returncode)
note(w,"s1x",i,"x") if False else None
print("take-over in w",wset(w,"s1",i,"--take-over","--reason","r")[0]); note(c,"s2",i,"n2"); commit(w); commit(c)
sh(w,"fetch","-q",c,"main"); print("merge bases",sh(w,"merge-base","--all","HEAD","FETCH_HEAD").stdout.split())
m=sh(w,"merge","-q","FETCH_HEAD",ok=False); print("E7 merge",m.returncode,(m.stdout+m.stderr)[-300:],st(w)[0]["by"],[h["note"] for h in st(w)[0]["history"]])
# E7b criss-cross, state changed on both, each side resolves
# E8 equal entries
import worklist as wl
h=lambda n:{"date":"d","from":"open","to":"open","note":n}
R=lambda hs:{"schema":wl.SCHEMA,"records":[dict(id="L-1",kind="task",topic="g",text="t",source="s:1",created="c",state="open",history=hs)],"reseals":[]}
m,p=wl.merge3(R([]),R([h("n")]),R([h("n")])); print("E8 equal new entries on both sides kept:",len(m["records"][0]["history"]),p)
