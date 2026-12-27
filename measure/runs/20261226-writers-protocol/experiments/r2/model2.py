# card: L-677NVY
# written by critic t-11120NVY (the repeat plan gate), kept as the carrier of its findings; run from any folder:
#   python -B measure/runs/20261226-writers-protocol/experiments/r2/model2.py
import os as _os, sys as _sys, tempfile as _tmp
_HERE = _os.path.dirname(_os.path.abspath(__file__)); _sys.path.insert(0, _HERE); _sys.path.insert(0, _os.path.dirname(_HERE))
_REPO = _os.path.abspath(_os.path.join(_HERE, "..", "..", "..", "..", ".."))
_S = _os.environ.get("WP_SCRATCH") or _tmp.mkdtemp(prefix="writers-protocol-r2-")
_os.environ["WP_SCRATCH"] = _S
"""random walks of the plan's Worklist module over the real merge functions (inner mode on): 2 roots, one session each, commits with ancestors, nested bases"""
import sys,os,random,copy,json,shutil,collections
S=_S; import inner_patch as ip
t=S+"/modeltools"; shutil.rmtree(t,ignore_errors=True); [shutil.copytree(_REPO+"/forge/"+x,t+"/forge/"+x,ignore=shutil.ignore_patterns("__pycache__")) for x in ("tools","board")]; ip.patch(t)
sys.path.insert(0,t+"/forge/tools"); import worklist as W
def run(seed,tick,fix,MAXW,MAXM):
    rnd=random.Random(seed); C=[({"state":"open","history":[]},frozenset([0]),frozenset(),frozenset())]  # rec, ancestors, entries (events), ended holds
    head=[0,0]; ev=[0]; clock=1; w=[0,0]; m=[0,0]; ends={}; ghost={}; log=[]; stat=collections.Counter()
    def bases(x,y):
        c=C[x][1]&C[y][1]; return sorted(z for z in c if not any(z!=q and z in C[q][1] for q in c))
    def vbase(bs):
        v=C[bs[0]][0]
        for b in bs[1:]:
            bb=bases(bs[0],b); stat["nested"]+=len(bb)>1; o=vbase(bb); W.INNER=fix; r,p=W.merge_record("L-1",o,v,C[b][0]); W.INNER=False
            v=v if p else r
        return v
    def commit(r,rec,par,ents,ended,note):
        C.append((rec,frozenset().union(*[C[p][1] for p in par])|{len(C)},ents,ended)); head[r]=len(C)-1; log.append((r,head[r],note))
    for _ in range(14):
        r=rnd.randrange(2); s="s%d"%(r+1); rec,anc,ents,ended=C[head[r]]; act=rnd.choice(["take","rel","note","over","merge","merge","tick"])
        if act=="tick": clock+=1; continue
        if act=="merge":
            cands=[i for i in C[head[1-r]][1] if i not in anc]
            if not cands or m[r]>=MAXM: continue
            c=rnd.choice(cands); m[r]+=1; bs=bases(head[r],c); 
            if set([head[r]])==set(bs): commit(r,C[c][0],[head[r],c],ents|C[c][2],ended|C[c][3],"ff%d"%c)
            else:
                stat["bases%d"%len(bs)]+=1; out,p=W.merge_record("L-1",vbase(bs),rec,C[c][0])
                if p: stat["refused"]+=1; log.append((r,"refused",c,p)); continue
                commit(r,out,[head[r],c],ents|C[c][2],ended|C[c][3],"merge%d"%c)
        else:
            if w[r]>=MAXW: continue
            n=copy.deepcopy(rec); held=n.get("by"); old=(held,n.get("since")); e=None; en=ended
            if tick: clock+=1
            if act in("take","over") and ends.get(s)==clock: continue
            if act in("take","over") and (act=="take")==(n["state"]=="open") and held!=s: ends[s]=clock
            if act=="take" and n["state"]=="open": n.update(state="in_work",by=s,since=clock); note="take"
            elif act=="rel" and held==s: n["state"]="open"; n.pop("by");n.pop("since"); note="rel"; en=ended|{old}
            elif act=="over" and held not in(None,s): n.update(by=s,since=clock); note="over"; en=ended|{old}
            elif act=="note" and held in(None,s): note="note"
            else: continue
            w[r]+=1; ev[0]+=1; e=json.dumps([clock,note,s]); n["history"].append({"date":clock,"note":note,"session":s}); commit(r,n,[head[r]],ents|{(ev[0],e)},en,note)
        rec,anc,ents,ended=C[head[r]]
        if (rec.get("by"),rec.get("since")) in ended and rec.get("by"): return "NoReturnedHold",log,stat
        have=collections.Counter(json.dumps([h["date"],h["note"],h["session"]]) for h in rec["history"]); need=collections.Counter(x for _,x in ents)
        if need-have: return "EntryKept",log,stat
    return None,log,stat
for tick,fix,W_,M_ in ((False,True,3,3),(False,False,3,3)):
    tot=collections.Counter(); bad=collections.Counter(); ex={}
    for sd in range(40000):
        v,log,stat=run(sd,tick,fix,W_,M_); tot+=stat
        if v:
            bad[v]+=1
            if v not in ex or len(log)<len(ex[v]): ex[v]=log
    print("every write its own second" if tick else "several writes in one second","fix" if fix else "today",W_,M_,dict(tot),dict(bad)); 
    for k,l in ex.items(): print("   ",k,l)
