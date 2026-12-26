# card: L-677NVY
# written by critic t-11120NVY (the repeat plan gate), kept as the carrier of its findings; run from any folder:
#   python -B measure/runs/20261226-writers-protocol/experiments/r2/stamp.py
import os as _os, sys as _sys, tempfile as _tmp
_HERE = _os.path.dirname(_os.path.abspath(__file__)); _sys.path.insert(0, _HERE); _sys.path.insert(0, _os.path.dirname(_HERE))
_REPO = _os.path.abspath(_os.path.join(_HERE, "..", "..", "..", "..", ".."))
_S = _os.environ.get("WP_SCRATCH") or _tmp.mkdtemp(prefix="writers-protocol-r2-")
_os.environ["WP_SCRATCH"] = _S
"""fix-stamp prototype: N sessions write one journal line at once. variant all = any other session's line in this second waits; task = only same task"""
import os,sys,shutil,subprocess,time,json,glob
REPO=_REPO; S=_S
def build(v):
    d="%s/tools-%s"%(S,v); shutil.rmtree(d,ignore_errors=True); shutil.copytree(REPO+"/forge",d+"/forge",ignore=shutil.ignore_patterns("__pycache__","archive","specs","board"))
    p=d+"/forge/tools/journal.py"; s=open(p,encoding="utf-8").read()
    a='        obj = {"ts": time.strftime('
    assert s.count(a)==1
    cond={"none":"False","all":"True","task":'(e[4] or {}).get("task")==task'}[v]
    s=s.replace(a,'        loaded_ = load(a.root)[0]\n        t0_=time.time()\n        while time.time()-t0_<1.5 and any(e[0]==time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()) and e[1]!=session+".jsonl" and ('+cond+') for e in loaded_):\n            time.sleep(0.02)\n'+a)
    open(p,"w",encoding="utf-8",newline="\n").write(s); return p
for v in ("none","all","task"):
    jp=build(v)
    for n in (8,16):
        r="%s/r-%s-%d"%(S,v,n); shutil.rmtree(r,ignore_errors=True); os.makedirs(r+"/logs/journal")
        t=time.time()
        ps=[subprocess.Popen([sys.executable,"-B",jp,"--root",r,"--event","defect_found","--task","t-%d"%(i+1),"--note","lead: x","--session","s%02d"%i],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True) for i in range(n)]
        out=[(p.communicate()[0],p.returncode) for p in ps]
        print(v,n,"exits",sorted(c for _,c in out),"wall %.1f"%(time.time()-t),"lines",sum(1 for f in glob.glob(r+"/logs/journal/*.jsonl") for _ in open(f)),[o.strip()[-80:] for o,c in out if c][:1])
