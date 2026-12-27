# card: L-677NVY
# written by critic t-11120NVY (the repeat plan gate), kept as the carrier of its findings; run from any folder:
#   python -B measure/runs/20261226-writers-protocol/experiments/r2/inner.py
import os as _os, sys as _sys, tempfile as _tmp
_HERE = _os.path.dirname(_os.path.abspath(__file__)); _sys.path.insert(0, _HERE); _sys.path.insert(0, _os.path.dirname(_HERE))
_REPO = _os.path.abspath(_os.path.join(_HERE, "..", "..", "..", "..", ".."))
_S = _os.environ.get("WP_SCRATCH") or _tmp.mkdtemp(prefix="writers-protocol-r2-")
_os.environ["WP_SCRATCH"] = _S
"""extended e4fix: scalars marked too; owner-source group; one side freed; config halves; old tools with new config"""
import sys
from exp import *
def patch(r,scalar=True):
    p=r+"/forge/tools/worklist.py"; s=open(p,encoding="utf-8").read()
    def rep(a,b):
        nonlocal s
        assert s.count(a)==1,a; s=s.replace(a,b)
    a='    if not ok:\n        return ["%s %s: changed on both sides" % (rid, name)]\n'
    rep(a,'    if not ok and INNER:\n        v, ok = ("bases disagree",) + (MISSING,) * (len(fs) - 1), True\n'+a)
    if scalar:
        a='            if not ok:\n                probs.append("%s %s: %s" % (rid, k, "changed'
        rep(a,'            if not ok and rule and INNER:\n                v, ok = "bases disagree", True\n'+a)
    rep('    try:\n        o, a, b, path = args\n','    global INNER\n    if args[:1] == ["--inner"]:\n        INNER, args = True, args[1:]\n    try:\n        o, a, b, path = args\n')
    s=s.replace("MISSING = object()\n","MISSING = object()\nINNER = False\n",1)
    open(p,"w",encoding="utf-8",newline="\n").write(s)
def cfg(r,rec=True,drv=True):
    if rec: sh(r,"config","merge.forge-store.recursive","forge-store-inner")
    if drv: sh(r,"config","merge.forge-store-inner.driver",words.driver_want().replace(" merge "," merge --inner "))
def lines(m): return [l[:170] for l in (m.stdout+m.stderr).splitlines() if l.startswith(("conflict","merged","driver"))]
def merge(dst,src,show):
    sh(dst,"fetch","-q",src,"main"); old=sh(dst,"rev-parse","HEAD").stdout.strip()
    nb=len(sh(dst,"merge-base","--all","HEAD","FETCH_HEAD").stdout.split())
    m=sh(dst,"merge","FETCH_HEAD",ok=False); print("   bases",nb,"exit",m.returncode,lines(m),show(st(dst)[0]) if not m.returncode else "")
    if m.returncode: sh(dst,"merge","--abort")
    sh(dst,"reset","-q","--hard",old)
def ow(r,*a):
    x=run("worklist.py",r,"--session","sx","owner-set",*a); assert x[0]==0,x
def setup(name,mode):
    w=world(name)
    if mode in("fixed","halfcfg"): patch(w); commit(w)
    c=cl(w,name+"c")
    for r in (w,c):
        if mode=="fixed" or mode=="oldtools": cfg(r)
        if mode=="halfcfg": cfg(r,drv=False)
    return w,c,st(w)[0]["id"]
def cross(w,c,i,A1,A2,B1,B2):
    A1(w); commit(w); a1=sh(w,"rev-parse","HEAD").stdout.strip(); A2(w); commit(w)
    B1(c); commit(c); b1=sh(c,"rev-parse","HEAD").stdout.strip(); B2(c); commit(c)
    sh(w,"fetch","-q",c,"main"); sh(c,"fetch","-q",w,"main")
    m1=sh(w,"merge","-q",b1,ok=False); m2=sh(c,"merge","-q",a1,ok=False); print("   cross",m1.returncode,m2.returncode,lines(m1),lines(m2))
def ok(x): assert x[0]==0,x
S_=lambda s,i,*a: (lambda r: ok(wset(r,s,i,*a)))
print("## hold: E4b in modes, then ONE side freed")
for mode in ("today","fixed","halfcfg","oldtools"):
    w,c,i=setup("h"+mode,mode); by=lambda r:r.get("by")
    print(mode); cross(w,c,i,S_("s1",i,"--state","in_work"),S_("s1",i,"--state","open"),S_("s2",i,"--state","in_work"),S_("s2",i,"--state","open")); merge(w,c,by)
    if mode=="fixed":
        ok(wset(w,"s1",i,"--take-over","--reason","ph")); ok(wset(w,"s1",i,"--state","open")); commit(w); print("  one side freed"); merge(w,c,by); merge(c,w,by)
print("## owner-set priority (owner_source at the ancestor)")
for mode in ("today","fixed"):
    w,c,i=setup("o"+mode,mode); print(mode); pr=lambda r:(r.get("priority"),r.get("owner_source"))
    ow(w,i,"--priority","P2","--by","pane"); commit(w); sh(c,"pull","-q",w,"main")
    P=lambda p:(lambda r: ow(r,i,"--priority",p,"--by","pane"))
    cross(w,c,i,P("P1"),P("P2"),P("P3"),P("P2")); merge(w,c,pr)
print("## owner-set, both cross to other values, base owner_source, A: P1 then back impossible by value (pane ts)")
print("## scalar title-ru")
for mode in ("today","fixed"):
    w,c,i=setup("t"+mode,mode); print(mode); T_=lambda t:(lambda r: ok(wset(r,"s1",i,"--title-ru",t)))
    ti=lambda r:r.get("title_ru"); print("   start",ti(st(w)[0]))
    cross(w,c,i,T_("один"),T_("имя"),T_("два"),T_("имя")); merge(w,c,ti)
