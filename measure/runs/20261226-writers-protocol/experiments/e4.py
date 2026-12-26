# card: L-677NVY
from exp import *
w=world("y1"); c=cl(w,"y1c"); i=st(w)[0]["id"]
def side(r,s):
    assert wset(r,s,i,"--state","in_work","--note","take "+s)[0]==0; commit(r); h=sh(r,"rev-parse","HEAD").stdout.strip()
    assert wset(r,s,i,"--state","open","--note","release "+s)[0]==0; commit(r); return h
a1=side(w,"s1"); b1=side(c,"s2"); sh(w,"fetch","-q",c,"main"); sh(c,"fetch","-q",w,"main")
print(sh(w,"merge","-q",b1,ok=False).returncode,sh(c,"merge","-q",a1,ok=False).returncode,"w holder",st(w)[0].get("by"),"c holder",st(c)[0].get("by"))
for dst,src in ((w,c),(c,w)):
    sh(dst,"fetch","-q",src,"main"); old=sh(dst,"rev-parse","HEAD").stdout.strip()
    print("bases",len(sh(dst,"merge-base","--all","HEAD","FETCH_HEAD").stdout.split()))
    m=sh(dst,"merge","FETCH_HEAD",ok=False); print("exit",m.returncode,(m.stdout+m.stderr)[:500])
    if m.returncode==0: print("holder",st(dst)[0].get("by"),[h["note"] for h in st(dst)[0]["history"]][2:])
    else: sh(dst,"merge","--abort")
    sh(dst,"reset","-q","--hard",old)
