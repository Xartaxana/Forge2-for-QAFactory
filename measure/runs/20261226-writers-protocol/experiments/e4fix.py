# card: L-677NVY
from exp import *
def patch(r):
    p=r+"/forge/tools/worklist.py"; s=open(p,encoding="utf-8").read()
    a='    if not ok:\n        return ["%s %s: changed on both sides" % (rid, name)]\n'
    b='    if not ok and INNER:\n        v, ok = ("bases disagree",) + (MISSING,) * (len(fs) - 1), True\n'+a
    assert s.count(a)==1; s=s.replace(a,b)
    a='    try:\n        o, a, b, path = args\n'
    b='    global INNER\n    if args[:1] == ["--inner"]:\n        INNER, args = True, args[1:]\n'+a
    assert s.count(a)==1; s=s.replace(a,b)
    s=s.replace("MISSING = object()\n","MISSING = object()\nINNER = False\n",1)
    open(p,"w",encoding="utf-8",newline="\n").write(s)
def cfg(r):
    sh(r,"config","merge.forge-store.recursive","forge-store-inner")
    sh(r,"config","merge.forge-store-inner.driver",words.driver_want().replace(" merge "," merge --inner "))
def final(w,c,i):
    for dst,src in ((w,c),(c,w)):
        sh(dst,"fetch","-q",src,"main"); old=sh(dst,"rev-parse","HEAD").stdout.strip()
        nb=len(sh(dst,"merge-base","--all","HEAD","FETCH_HEAD").stdout.split())
        m=sh(dst,"merge","FETCH_HEAD",ok=False); out=[l for l in (m.stdout+m.stderr).splitlines() if l.startswith(("conflict","merged"))]
        print(" bases",nb,"exit",m.returncode,out, "holder",st(dst)[0].get("by") if m.returncode==0 else "-")
        if m.returncode: sh(dst,"merge","--abort")
        sh(dst,"reset","-q","--hard",old)
for fixed in (False,True):
    print("== fixed",fixed)
    w=world("y1")
    if fixed: patch(w); commit(w)
    c=cl(w,"y1c"); i=st(w)[0]["id"]
    if fixed: cfg(w); cfg(c)
    def side(r,s):
        assert wset(r,s,i,"--state","in_work","--note","take "+s)[0]==0; commit(r); h=sh(r,"rev-parse","HEAD").stdout.strip()
        assert wset(r,s,i,"--state","open","--note","release "+s)[0]==0; commit(r); return h
    a1=side(w,"s1"); b1=side(c,"s2"); sh(w,"fetch","-q",c,"main"); sh(c,"fetch","-q",w,"main")
    print("E4b cross",sh(w,"merge","-q",b1,ok=False).returncode,sh(c,"merge","-q",a1,ok=False).returncode,"w holder",st(w)[0].get("by"),"c holder",st(c)[0].get("by"))
    final(w,c,i)
    # the door: each side sets the record open (take-over then release), then the merge
    for r,s in ((w,"s1"),(c,"s2")):
        print(" door",wset(r,s,i,"--take-over","--reason","phantom hold")[0],wset(r,s,i,"--state","open","--note","freed "+s)[0]); commit(r)
    final(w,c,i)
    # E7: no disagreement between the bases: must still merge
    w=world("x1")
    if fixed: patch(w); commit(w)
    c=cl(w,"x1c"); i=st(w)[0]["id"]
    if fixed: cfg(w); cfg(c)
    assert wset(w,"s1",i,"--note","a1")[0]==0; commit(w); wset(c,"s2",i,"--state","in_work"); commit(c)
    a1=sh(w,"rev-parse","HEAD").stdout.strip(); b1=sh(c,"rev-parse","HEAD").stdout.strip()
    sh(w,"fetch","-q",c,"main"); sh(c,"fetch","-q",w,"main")
    print("E7 cross",sh(w,"merge","-q",b1,ok=False).returncode,sh(c,"merge","-q",a1,ok=False).returncode)
    print(" take-over in w",wset(w,"s1",i,"--take-over","--reason","r")[0]); assert wset(c,"s2",i,"--note","n2")[0]==0; commit(w); commit(c)
    final(w,c,i)
