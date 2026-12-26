# card: L-677NVY
# written by critic t-11120NVY (the repeat plan gate), kept as the carrier of its findings; run from any folder:
#   python -B measure/runs/20261226-writers-protocol/experiments/r2/owner.py
import os as _os, sys as _sys, tempfile as _tmp
_HERE = _os.path.dirname(_os.path.abspath(__file__)); _sys.path.insert(0, _HERE); _sys.path.insert(0, _os.path.dirname(_HERE))
_REPO = _os.path.abspath(_os.path.join(_HERE, "..", "..", "..", "..", ".."))
_S = _os.environ.get("WP_SCRATCH") or _tmp.mkdtemp(prefix="writers-protocol-r2-")
_os.environ["WP_SCRATCH"] = _S
import sys,time,io,contextlib
src=open(_HERE+"/inner.py").read(); exec(src[:src.index('print("## hold')])
pr=lambda r:(r.get("priority"),r.get("owner_source"))
def P(p,i): return lambda r:(time.sleep(1.1),ow(r,i,"--priority",p,"--by","pane"))
for mode in ("today","fixed"):
    w,c,i=setup("o"+mode,mode); print(mode); ow(w,i,"--priority","P2","--by","pane"); commit(w); sh(c,"pull","-q",w,"main")
    a0=sh(w,"rev-parse","HEAD").stdout.strip()
    # A1 then the ancestor's value back cannot be made by the tools (a new pane ts), so the crossing merges see equal values on both sides: each side sets P1 / P3, the other keeps the base
    P("P1",i)(w); commit(w); a1=sh(w,"rev-parse","HEAD").stdout.strip(); P("P3",i)(c); commit(c); b1=sh(c,"rev-parse","HEAD").stdout.strip()
    sh(w,"fetch","-q",c,"main"); sh(c,"fetch","-q",w,"main")
    m1=sh(w,"merge","-q",b1,ok=False); m2=sh(c,"merge","-q",a1,ok=False); print(" cross",m1.returncode,m2.returncode,lines(m1),lines(m2),pr(st(w)[0]) if not m1.returncode else "")
    if m1.returncode==0==m2.returncode: merge(w,c,pr); merge(c,w,pr)
# pure: the inner merge of two bases whose owner value differs, the ancestor holding an owner_source
sys.path.insert(0,S+"/modeltools/forge/tools")
for k in list(sys.modules):
    if k in("worklist","words","journal","board"): del sys.modules[k]
import worklist as W
print(W.__file__)
h=lambda n,**k:dict({"date":"d","from":"a","to":"b","note":n},**k)
R=lambda p,src,hs,**k:{"schema":W.SCHEMA,"records":[dict(id="L-1",kind="task",topic="g",text="t",source="s:1",created="c",state="open",priority=p,owner_source={"priority":src},history=hs,**k)],"reseals":[]}
o=R("P2","W-1",[h("0",field="priority")]); x=R("P1","W-2",[h("0",field="priority"),h("a",field="priority")]); y=R("P3","W-3",[h("0",field="priority"),h("b",field="priority")])
W.INNER=True; print("inner owner pair (same first field differs):",W.merge3(o,x,y)[1])
d=lambda q:dict(R("P2","W-1",[]),records=[dict(R("P2","W-1",[])["records"][0],discovered_from=q),dict(R("P2","W-1",[])["records"][0],id="L-2"),dict(R("P2","W-1",[])["records"][0],id="L-3")])
print("inner discovered_from:",W.merge3(R("P2","W-1",[]) | {"records":[dict(r) for r in d("L-2")["records"]] and [{k:v for k,v in r.items() if k!="discovered_from"} for r in d("L-2")["records"]]},d("L-2"),d("L-3"))[1])
# nested: the side already carries the mark, the base carries it too
b={"state":"bases disagree"}; v,_=W.pick(*[("M",)]*2,("X",)); print("pick(mark,mark,X) ->",v)
W.INNER=False
for name,e in (("note with no session",h("n")),("owner-set by one word",h("priority by W-1",field="priority"))):
    print("equal",name,"-> kept",len(W.merge3(R("P2","W-1",[]),R("P2","W-1",[e]),R("P2","W-1",[e]))[0]["records"][0]["history"]),"of 2")
q=[{"date":"d","source":"word:W-1"}]; m,p=W.merge3(R("P2","W-1",[]),R("P2","W-1",[],repeats=q),R("P2","W-1",[],repeats=q)); print("equal repeats -> kept",len(m["records"][0]["repeats"]),"of 2",p)
