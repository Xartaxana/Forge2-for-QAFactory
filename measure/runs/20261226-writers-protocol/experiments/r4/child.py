# card: L-677NVY
# The spec critic's (t-11124NVY) child of rp.py: one tool call, its names wrapped, held at the write.
import json,sys,time,os
sp=json.load(open(sys.argv[1])); sys.path[0]=sp["tools"]
import importlib
tool=importlib.import_module(sp["tool"]); import journal
mark=lambda k: open(sp["marks"],"a").write("%s %.6f\n"%(k,time.time()))
if sp["off"]=="lock": journal.take_lock=lambda p,wait_s=None: os.open(p,os.O_CREAT|os.O_RDWR)
if sp["off"]=="tag": journal.tag_of=lambda s:""
g=sp.get("gate"); first=[1]
def hold():
    if g and sp["how"]=="at_once" and first:
        first.clear(); open(g+"/at-%d"%sp["k"],"w").close(); end=time.time()+(20 if sp["off"]=="lock" else 1.0)
        while time.time()<end and sum(f.startswith("at-") for f in os.listdir(g))<2: time.sleep(.005)
def wrap(m,n,k):
    f=getattr(m,n)
    def w(*a,**q):
        mark(k)
        if k=="write": hold()
        return f(*a,**q)
    setattr(m,n,w)
(wrap(tool,"now_ts","reach"),wrap(tool,"save","write")) if sp["tool"]=="worklist" else (wrap(journal,"judge","reach"),wrap(journal,"append_bytes","write"))
sys.stdout.reconfigure(encoding="utf-8")
if g:
    open(g+"/ready-%d"%sp["k"],"w").close()
    while not os.path.exists(g+"/go-%d"%sp["k"]): time.sleep(.005)
sys.exit(tool.main(sp["args"]))
