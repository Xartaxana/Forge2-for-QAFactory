# card: L-677NVY
"""Helpers of the experiments of record L-677NVY (written by critic t-11119NVY, kept as the carrier of its findings).
Every experiment builds throwaway repositories under a temporary folder (WP_SCRATCH, else a new one) from this repository's
forge/tools and drives the real tools there. Run: python -B measure/runs/20261226-writers-protocol/experiments/<name>.py"""
import json,os,subprocess,sys,shutil,time,re,tempfile
HERE=os.path.dirname(os.path.abspath(__file__)); REPO=os.path.abspath(os.path.join(HERE,"..","..","..","..")); T=REPO+"/forge/tools/"
S=os.environ.get("WP_SCRATCH") or tempfile.mkdtemp(prefix="writers-protocol-")
sys.path.insert(0,T); import words
def sh(r,*a,ok=True):
    p=subprocess.run(["git","-C",r,"-c","user.name=n","-c","user.email=a@b"]+list(a),capture_output=True,text=True)
    if ok and p.returncode: raise SystemExit((a,p.stdout,p.stderr))
    return p
def run(t,r,*a,wrap=None):
    p=subprocess.run([sys.executable,"-B",wrap or T+t,"--root",r]+list(a),capture_output=True,text=True); return p.returncode,p.stdout+p.stderr
def newargs(own,s,extra=()):
    return ["new","--role","builder","--session",s,"--given","a.md","--non-goals","n","--handoff","h","--edges","e","--dod","python -B x.py","--siblings","none -- s","--card","A1","--carry-skip","s","--otherwise","none -- a","--test","none -- t","--owns",own]+list(extra)
def new(r,own,s,*extra): return run("dispatch.py",r,*newargs(r+"/"+own+" (new)",s,extra))
def tid(o):
    m=re.search(r'"task": "(t-\d+[A-Z]*)", "event": "prepare"',o); return m and m.group(1)
def world(name):
    r=os.path.join(S,name); shutil.rmtree(r,ignore_errors=True); os.makedirs(r+"/forge"); os.makedirs(r+"/logs/journal")
    sh(r,"init","-q","-b","main")
    import worklist
    for f in (worklist.ROWS,".gitattributes",".gitignore"):
        if os.path.exists(os.path.join(REPO,f)): os.makedirs(os.path.dirname(os.path.join(r,f)),exist_ok=True); shutil.copy(os.path.join(REPO,f),os.path.join(r,f))
    for d in ("tools","board"): shutil.copytree(REPO+"/forge/"+d,r+"/forge/"+d,ignore=shutil.ignore_patterns("__pycache__"))
    open(os.path.join(r,words.REG),"wb").write(words.render([]).encode())
    open(r+"/logs/journal/seed.jsonl","w").write('{"ts": "2026-11-25T10:00:00Z", "task": "t-8", "event": "prepare", "issued": true}\n{"ts": "2026-11-25T10:00:01Z", "task": "t-8", "event": "accept"}\n')
    print("add",add(r,"base","s0"))
    sh(r,"config","merge.forge-store.driver",words.driver_want())
    sh(r,"config","user.name","n"); sh(r,"config","user.email","a@b")
    sh(r,"add","-A"); sh(r,"commit","-qm","base"); return r
def add(r,t,s): return run("worklist.py",r,"--session",s,"add","--kind","task","--topic","gates","--text",t,"--source","session:s1","--new","--priority","P2","--title-ru","имя","--feature","queue")
def cl(r,name):
    c=os.path.join(S,name); shutil.rmtree(c,ignore_errors=True); sh(S,"clone","-q",r,c)
    sh(c,"config","merge.forge-store.driver",words.driver_want()); sh(c,"config","user.name","n"); sh(c,"config","user.email","a@b"); return c
def st(r): return json.load(open(r+"/forge/worklist.yaml"))["records"]
def commit(r): sh(r,"add","-A"); sh(r,"commit","-qm","w","--allow-empty")
def wset(r,s,*a): return run("worklist.py",r,"--session",s,"set",*a)
