# card: L-677NVY
# written by critic t-11120NVY (the repeat plan gate), kept as the carrier of its findings; run from any folder:
#   python -B measure/runs/20261226-writers-protocol/experiments/r2/owner2.py
import os as _os, sys as _sys, tempfile as _tmp
_HERE = _os.path.dirname(_os.path.abspath(__file__)); _sys.path.insert(0, _HERE); _sys.path.insert(0, _os.path.dirname(_HERE))
_REPO = _os.path.abspath(_os.path.join(_HERE, "..", "..", "..", "..", ".."))
_S = _os.environ.get("WP_SCRATCH") or _tmp.mkdtemp(prefix="writers-protocol-r2-")
_os.environ["WP_SCRATCH"] = _S
import time,json
src=open(_HERE+"/inner.py").read(); exec(src[:src.index('print("## hold')])
base_patch=patch
MODE=None
def patch(r):
    base_patch(r)
    if MODE=="fixed2":
        p=r+"/forge/tools/worklist.py"; s=open(p,encoding="utf-8").read()
        a='    ids = [r["id"] for r in recs]\n    probs += ["duplicate id'; assert s.count(a)==1
        s=s.replace(a,'    if INNER:\n        return {"schema": SCHEMA, "records": recs, "reseals": seals, "seal": seal_of(recs)}, []\n'+a)
        a='    if o == t or t == b:\n        return o, True\n'; assert s.count(a)==1
        s=s.replace(a,'    if INNER and any(v == MARK or (isinstance(v, tuple) and v[:1] == (MARK,)) for v in (o, t)):\n        return None, False\n'+a)
        s=s.replace("INNER = False\n",'INNER = False\nMARK = "bases disagree"\n',1)
        open(p,"w",encoding="utf-8",newline="\n").write(s)
pr=lambda r:(r.get("priority"),r.get("owner_source"))
def word(r,n):
    f=S+"/word.json"; json.dump({"kind":"word","date":"2026-12-26","scope":"forge","scope_by":"lead","asked":"q","carrier":"c","executed_in":[],"open":"x","words":"w%d"%n},open(f,"w"))
    x=run("words.py",r,"add",f,"--session","s1"); assert x[0]==0,x; return x[1].split()[-1]
for MODE in ("today","fixed","fixed2"):
    w=world("p"+MODE)
    if MODE!="today": patch(w)
    i=st(w)[0]["id"]; W1,W2,W3=[word(w,n) for n in (1,2,3)]
    P=lambda p,q:(lambda r: ow(r,i,"--priority",p,"--word",q))
    P("P2",W1)(w); commit(w); c=cl(w,"p"+MODE+"c")
    if MODE!="today": cfg(w); cfg(c)
    print(MODE); cross(w,c,i,P("P1",W2),P("P2",W1),P("P3",W3),P("P2",W1)); print("   values",pr(st(w)[0]),pr(st(c)[0])); merge(w,c,pr); merge(c,w,pr)
    if MODE=="fixed2":
        w,c,j=setup("q2","fixed"); by=lambda r:r.get("by"); cross(w,c,j,S_("s1",j,"--state","in_work"),S_("s1",j,"--state","open"),S_("s2",j,"--state","in_work"),S_("s2",j,"--state","open")); merge(w,c,by)
