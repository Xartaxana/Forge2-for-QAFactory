# card: L-677NVY
# written by critic t-11120NVY (the repeat plan gate), kept as the carrier of its findings; run from any folder:
#   python -B measure/runs/20261226-writers-protocol/experiments/r2/nosess.py
import os as _os, sys as _sys, tempfile as _tmp
_HERE = _os.path.dirname(_os.path.abspath(__file__)); _sys.path.insert(0, _HERE); _sys.path.insert(0, _os.path.dirname(_HERE))
_REPO = _os.path.abspath(_os.path.join(_HERE, "..", "..", "..", "..", ".."))
_S = _os.environ.get("WP_SCRATCH") or _tmp.mkdtemp(prefix="writers-protocol-r2-")
_os.environ["WP_SCRATCH"] = _S
from exp import *
w=world("n1"); c=cl(w,"n1c"); i=st(w)[0]["id"]
import datetime
while True:
    a=run("worklist.py",w,"set",i,"--note","same"); b=run("worklist.py",c,"set",i,"--note","same")
    x,y=[st(r)[0]["history"][-1] for r in (w,c)]
    if x==y: break
print(a,b,x); commit(w); commit(c); n=[sum(h==x for h in st(r)[0]["history"]) for r in (w,c)]
m=sh(w,"pull","-q","--no-rebase",c,"main",ok=False); print("exit",m.returncode,"written",n,"kept",sum(h==x for h in st(w)[0]["history"]))
