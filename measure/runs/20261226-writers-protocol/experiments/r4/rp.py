# card: L-677NVY
# The spec critic's (t-11124NVY) small replayer of the ten traces; usage: RPDIR=<scratch> python -B rp.py <tree> <none|lock|tag> [trace names]
import json,os,sys,subprocess,shutil,tempfile,time,re,shlex
HERE=os.path.dirname(os.path.abspath(__file__)); TREE,off=sys.argv[1],sys.argv[2]; names=sys.argv[3:]
TMP=tempfile.mkdtemp(prefix="rp-",dir=os.environ["RPDIR"]); env={k:v for k,v in os.environ.items() if not k.startswith("GIT_") and k not in("FORGE_SESSION","WORKLIST_TODAY")}; env["TMPDIR"]=TMP
G=["-c","user.name=r","-c","user.email=r@e.invalid","-c","commit.gpgsign=false","-c","core.editor=true","-c","gc.auto=0","-c","maintenance.auto=false"]
def git(r,*a,ok=True):
    p=subprocess.run(["git","-C",r]+G+list(a),capture_output=True,text=True,env=env)
    if ok and p.returncode: raise SystemExit((a,p.stdout,p.stderr))
    return p
tdir=TREE+"/forge/tools"
info=json.loads(subprocess.run([sys.executable,"-B","-c","import sys,json;sys.path.insert(0,%r);import words,worklist;print(json.dumps([words.REG,words.render([]),worklist.ROWS,words.driver_keys() if hasattr(words,'driver_keys') else [['merge.forge-store.driver',words.driver_want()]]]))"%tdir],capture_output=True,text=True,env=env).stdout)
n=[0]
def spec(tool,args,**k):
    n[0]+=1; p=TMP+"/spec%d.json"%n[0]; s=dict(tool=tool,args=args,tools=tdir,off=off,marks=p+".marks",**k); json.dump(s,open(p,"w")); return p
def start(p): return subprocess.Popen([sys.executable,"-B",HERE+"/child.py",p],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=env)
def newa(root,s,path,task=None): return ["--root",root,"new","--role","builder","--session",s,"--given","a.md","--non-goals","n","--handoff","h","--edges","e","--dod","python -B x.py","--siblings","none -- replay","--card","A1","--carry-skip","replay","--otherwise","none -- replay","--test","none -- replay","--owns",root+"/"+path+" (new)"]+(["--task",task] if task else [])
def adda(root,s,t): return ["--root",root,"--session",s,"add","--kind","task","--topic","gates","--text",t,"--source","session:replay","--new","--priority","P2","--title-ru",t,"--feature","queue"]
T=TMP+"/template"; os.makedirs(T+"/logs/journal"); git(T,"init","-q","-b","main")
for d in("tools","board","hooks"): shutil.copytree(TREE+"/forge/"+d,T+"/forge/"+d,ignore=shutil.ignore_patterns("__pycache__"))
for f in(info[2],".gitattributes",".gitignore"): shutil.copy(TREE+"/"+f,T+"/"+f)
open(T+"/"+info[0],"w").write(info[1])
open(T+"/logs/journal/seed.jsonl","w").write('{"ts": "2026-11-25T10:00:00Z", "task": "t-8", "event": "prepare", "issued": true}\n{"ts": "2026-11-25T10:00:01Z", "task": "t-8", "event": "accept"}\n')
o0,x0=off,None; off="none"; q=start(spec("worklist",adda(T,"s0","base"))); x0=q.communicate()[0]; REC=x0.strip().splitlines()[-1]; off=o0; git(T,"add","-A"); git(T,"commit","-qm","t")
def W(r): return json.load(open(r+"/forge/worklist.yaml"))["records"]
def rec(r,i): return next(x for x in W(r) if x["id"]==i)
class Red(Exception): pass
def play(name,text):
    roots={}; refs={"rec.id":REC}; log=[]
    top,steps=text.split("\n",1); 
    for r in top.split(","):
        d=TMP+"/%s-%d-%s"%(name,n[0],r); subprocess.run(["git","clone","-q"]+sum([["-c",k+"="+v] for k,v in info[3]],[])+["-c","gc.auto=0","-c","maintenance.auto=false",T,d],check=True,env=env); roots[r]=d
    sub=lambda v: re.sub(r"\$(\w+\.\w+)",lambda m:refs[m.group(1)],v) if isinstance(v,str) else [sub(x) for x in v] if isinstance(v,list) else {k:sub(x) for k,x in v.items()} if isinstance(v,dict) else v
    parsed=[]
    for ln in steps.strip("\n").split("\n"):
        ind=ln.startswith("    "); w=re.findall(r'\w+=(?:\[[^\]]*\]|\{[^}]*\}|"[^"]*"|\S+)|\S+',ln); w=w if ind else w[1:]
        kv={}; pos=[]
        for x in w:
            m=re.match(r"(\w+)=(.*)$",x,re.S)
            if m:
                try: kv[m[1]]=json.loads(m[2])
                except ValueError: kv[m[1]]=m[2]
            else: pos.append(x)
        st=dict(kv,do=pos[0]); 
        if len(pos)>1: st["root"]=pos[1]
        if len(pos)>2: st["session"]=pos[2]
        (parsed[-1].setdefault("calls",[]) if ind else parsed).append(st)
    def cmd(c):
        r=roots[c["root"]]; s=c.get("session"); i=c.get("id",REC); d=c["do"]; ws=["--root",r,"--session",s,"set",i]; J=["--root",r,"--session",s]
        t=c.get("text")
        return {"prepare":lambda:("dispatch",newa(r,s,c["path"],c.get("task"))),"dispatch":lambda:("journal",J+["--event","dispatch","--task",c["task"],"--note","role:builder replay"]),
         "reject":lambda:("journal",J+["--event","reject","--task",c["task"],"--cause","tooling","--note","failure_class: tooling; "+t]),"open":lambda:("journal",["--root",r,"open"]),
         "take":lambda:("worklist",ws+["--state","in_work"]+(["--note",t] if t else [])),"release":lambda:("worklist",ws+["--state","open","--note",t]),"note":lambda:("worklist",ws+["--note",t]),
         "take_over":lambda:("worklist",ws+["--take-over","--reason",t]),"add":lambda:("worklist",adda(r,s,t))}[d]()
    def done(c,code,out,why):
        if "Traceback" in out: raise Red(why+": traceback "+out.strip().splitlines()[-1])
        if code==0:
            if c["do"] in("prepare","dispatch","reject"): c["line"]=[l for l in out.splitlines() if l.startswith('{"ts"')][-1]; c["rid"]=json.loads(c["line"])["task"]
            elif c["do"]=="add": c["rid"]=out.strip().splitlines()[-1]
            else: c["rid"]=c.get("id",REC)
            if c["do"]!="open": log.append(c)
            if "as" in c: refs[c["as"]+".id"]=c["rid"]; refs[c["as"]+".session"]=c.get("session")
    def says(c,out,why):
        for x in sub(c.get("says",[])):
            if x not in out: raise Red(why+": lacks text %r in %s"%(x,out[-400:]))
        for x in c.get("lacks",[]):
            if x in out: raise Red(why+": has %r"%x)
    def commit(r,c): 
        git(roots[r],"add","-A"); git(roots[r],"commit","-q","--allow-empty","-m","w")
        for k in c:
            if "as" in k: refs[k["as"]+".commit"]=git(roots[r],"rev-parse","HEAD").stdout.strip()
    for k,s in enumerate(parsed,1):
        d=s["do"]; why="step %d (%s)"%(k,d); s={a:b if a in("says","calls","refused") else sub(b) for a,b in s.items()}; r=roots.get(s.get("root"))
        if d=="together":
            g=TMP+"/g%d"%n[0]; os.makedirs(g); cs=[{a:sub(b) for a,b in c.items()} for c in s["calls"]]; ps=[]; sp=[]
            for q,c in enumerate(cs,1): p=spec(*cmd(c),gate=g,how=s["how"],k=q); sp.append(p); ps.append(start(p))
            while sum(f.startswith("ready") for f in os.listdir(g))<len(cs): time.sleep(.005)
            res=[None]*len(cs)
            if s["how"]=="at_once":
                for q in range(len(cs)): open(g+"/go-%d"%(q+1),"w").close()
                for q,p in enumerate(ps): o=p.communicate()[0]; res[q]=(p.returncode,o)
            else:
                time.sleep(1-time.time()%1)
                for q,p in enumerate(ps): open(g+"/go-%d"%(q+1),"w").close(); o=p.communicate()[0]; res[q]=(p.returncode,o)
                m=[float(next(l for l in open(x+".marks") if l.startswith("reach")).split()[1]) for x in sp]; land=len({int(x) for x in m})==1 and all(x%1<.95 for x in m); print("   ",name,"reach",["%.3f"%(x%1) for x in m],"landed",land)
                if not land: raise Red("NOT LANDED")
            for q,c in enumerate(cs): done(c,*res[q],why+" %d.%d"%(k,q+1))
            good=sum(x[0]==0 for x in res)
            if "ok" in s and good!=s["ok"] or good<s.get("ok_min",0): raise Red(why+": %d calls exited 0"%good+" "+str([x[1][-150:] for x in res if x[0]]))
            if "as" in s: w=next(c for q,c in enumerate(cs) if res[q][0]==0); refs[s["as"]+".id"]=w["rid"]; refs[s["as"]+".session"]=w["session"]
            if "refused" in s:
                for x in res:
                    if x[0]:
                        if x[0]!=s["refused"]["exit"]: raise Red(why+": refused exit %d"%x[0])
                        says(s["refused"],x[1],why)
            for rr in {c["root"] for c in cs}: commit(rr,[c for c in cs if c["root"]==rr])
        elif d=="merge":
            other=roots.get(s["from"]); src=other or next(roots[z] for z in roots if roots[z]!=r); git(r,"fetch","-q",src,"main"); c=git(r,"rev-parse","FETCH_HEAD").stdout.strip() if other else s["from"]
            nb=len(git(r,"merge-base","--all","HEAD",c).stdout.split())
            if nb!=s["bases"]: raise Red(why+": bases %d"%nb)
            was=W(r); m=git(r,"merge","-q","--no-edit",c,ok=False); out=m.stdout+m.stderr
            if m.returncode!=s.get("exit",0): raise Red(why+": exit %d %s"%(m.returncode,out[-300:]))
            says(s,out,why)
            if m.returncode:
                try: now=W(r)==was
                except Exception as e: now=repr(e)
                git(r,"merge","--abort")
                if now is not True: raise Red(why+": list differs %s"%now)
        elif d=="distinct":
            if len(set(s["of"]))!=len(s["of"]): raise Red(why)
        elif d=="record":
            x=rec(r,REC)
            for f,v in s["holds"].items():
                if x.get(f)!=v: raise Red(why+": %s=%r"%(f,x.get(f)))
        elif d=="entries":
            c=sum(all(h.get(f)==v for f,v in s["match"].items()) for h in rec(r,REC)["history"])
            if c!=s["count"]: raise Red(why+": %d entries"%c)
        elif d=="kept":
            lost=[]
            for c in log:
                if c["root"] not in s["from"]: continue
                if "line" in c: ok=c["line"] in open(r+"/logs/journal/%s.jsonl"%c["session"]).read().split("\n")
                elif c["do"]=="add": ok=any(x["id"]==c["rid"] for x in W(r))
                else: ok=any((c.get("text") or "") in h["note"] and (c["do"] not in("take","release") or h["to"]=={"take":"in_work","release":"open"}[c["do"]]) for h in rec(r,c["rid"])["history"])
                if not ok: lost.append((c["do"],c.get("text")))
            if lost: raise Red(why+": lost %s"%lost)
        elif d=="read_order":
            t=s["task"]; rows=[]
            for f in sorted(os.listdir(r+"/logs/journal")):
                if f.endswith(".jsonl"):
                    for q,l in enumerate(open(r+"/logs/journal/"+f)): 
                        if json.loads(l).get("task")==t: rows.append((json.loads(l)["ts"],f,q,l.rstrip("\n")))
            if [x[3] for x in sorted(rows)]!=[c["line"] for c in log if c["rid"]==t]: raise Red(why)
        else:
            p=start(spec(*cmd(s))); o=p.communicate()[0]; done(s,p.returncode,o,why)
            if p.returncode!=s.get("exit",0): raise Red(why+": exit %d, expected %d %s"%(p.returncode,s.get("exit",0),o[-250:]))
            says(s,o,why)
            if p.returncode==0 and d!="open": commit(s["root"],[s])
md=open(os.environ["TIES"],encoding="utf-8").read()
tr={m[1]:(m[2].replace(" ",""),m[3]) for m in re.finditer(r"(?m)^`([\w-]+)`, roots (a(?:, b)?)\b[^`]*?```\n(.*?)```".replace("[^`]*?","(?:(?!```).)*?"),md,re.S)}
for nm in names or tr:
    t=time.time()
    try: play(nm,tr[nm][0].strip(",")+"\n"+tr[nm][1]); v="ok"
    except Red as e: v="RED "+str(e)
    print("%-12s %.1f s %s"%(nm,time.time()-t,v[:420]),flush=True)
shutil.rmtree(TMP)
