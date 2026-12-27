# card: L-677NVY
# written by critic t-11120NVY (the repeat plan gate), kept as the carrier of its findings; run from any folder:
#   python -B measure/runs/20261226-writers-protocol/experiments/r2/hist.py
import os as _os, sys as _sys, tempfile as _tmp
_HERE = _os.path.dirname(_os.path.abspath(__file__)); _sys.path.insert(0, _HERE); _sys.path.insert(0, _os.path.dirname(_HERE))
_REPO = _os.path.abspath(_os.path.join(_HERE, "..", "..", "..", "..", ".."))
_S = _os.environ.get("WP_SCRATCH") or _tmp.mkdtemp(prefix="writers-protocol-r2-")
_os.environ["WP_SCRATCH"] = _S
"""replay this repository's criss-cross merges with today's driver and with the inner driver"""
import subprocess,sys,os,shutil
sys.path.insert(0,os.path.dirname(os.path.abspath(__file__)))
REPO=_REPO; S=_S
import inner_patch as ip
def g(r,*a): return subprocess.run(["git","-C",r]+list(a),capture_output=True,text=True)
t=S+"/histtools"; shutil.rmtree(t,ignore_errors=True); [shutil.copytree(REPO+"/forge/"+x,t+"/forge/"+x,ignore=shutil.ignore_patterns("__pycache__")) for x in ("tools","board")]; ip.patch(t)
c=S+"/hist.git"; shutil.rmtree(c,ignore_errors=True); subprocess.run(["git","clone","-q","--bare","--shared",REPO,c],check=True)
open(c+"/info/attributes","w").write("forge/worklist.yaml merge=forge-store\nforge/owner-words.yaml merge=forge-store\n")
d='"%s" -B %s/forge/tools/worklist.py merge %%O %%A %%B %%P'%(sys.executable,t)
ms=[m.split() for m in g(REPO,"log","--merges","--format=%H %P","-n","400","HEAD").stdout.splitlines()]
n=0;diff=0
for m,p,q in [x for x in ms if len(x)==3]:
    b=g(REPO,"merge-base","--all",p,q).stdout.split()
    if len(b)<2: continue
    n+=1; res=[]
    for inner in (False,True):
        cf=["-c","merge.forge-store.driver="+d]+(["-c","merge.forge-store.recursive=fsi","-c","merge.fsi.driver="+d.replace(" merge "," merge --inner ")] if inner else [])
        x=subprocess.run(["git","-C",c]+cf+["merge-tree","--write-tree","--messages",p,q],capture_output=True,text=True)
        tree=x.stdout.split("\n",1)[0]; blob=[g(c,"rev-parse",tree+":"+f).stdout.strip()[:8] for f in("forge/worklist.yaml","forge/owner-words.yaml")]
        res.append((x.returncode,[l[:150] for l in (x.stdout+x.stderr).splitlines() if "onflict" in l or "driver" in l or "fault" in l],blob))
    print(m[:8],"bases",len(b),"SAME" if res[0][0::2]==res[1][0::2] else "DIFF",res[0][0],res[1][0]); 
    for r in res:
        for l in r[1][:6]: print("     ",l)
print("criss-cross",n)
