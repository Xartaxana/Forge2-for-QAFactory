# card: L-677NVY
# written by critic t-11120NVY (the repeat plan gate), kept as the carrier of its findings; run from any folder:
#   python -B measure/runs/20261226-writers-protocol/experiments/r2/pure.py
import os as _os, sys as _sys, tempfile as _tmp
_HERE = _os.path.dirname(_os.path.abspath(__file__)); _sys.path.insert(0, _HERE); _sys.path.insert(0, _os.path.dirname(_HERE))
_REPO = _os.path.abspath(_os.path.join(_HERE, "..", "..", "..", "..", ".."))
_S = _os.environ.get("WP_SCRATCH") or _tmp.mkdtemp(prefix="writers-protocol-r2-")
_os.environ["WP_SCRATCH"] = _S
import sys
S=_S
sys.path.insert(0,S+"/modeltools/forge/tools")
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
W.INNER=True
r=lambda **k: dict(id="L-1",kind="task",state="open",**k)
def H(s): return dict(r(by=s,since=1),state="in_work")
def m(b,o,t): x,p=W.merge_record("L-1",b,o,t); return x
ba=r(); V=m(ba,H("s1"),H("s2")); print("2 bases",V["state"]); print("3rd base unchanged",m(ba,V,ba)["state"],"| changed",m(ba,V,H("s3"))["state"],"| base marked too, third changed",m(V,V,H("s3"))["state"])
for c in ("state","title_ru"): print("check names a marked",c,":",[p for p in W.record_problems(dict(id="L-1",kind="task",topic="gates",text="t",source="session:s",created="c",state="bases disagree" if c=="state" else "open",**({} if c=="state" else {c:"bases disagree"})),W.load_rows(_REPO),_REPO) if "disagree" in p])
