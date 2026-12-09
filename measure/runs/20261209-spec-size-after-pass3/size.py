# card: C1-2 (spec volume, plan_spec: the size of the 18 spec parts after slimming pass 3, L-203HOU, 09.12.2026; kept as run, not as a tool)
import subprocess,re,sys
def files(c):
    out=subprocess.run(['git','ls-tree','--name-only',c,'forge/specs/'],capture_output=True,text=True).stdout.split()
    return [f for f in out if re.search(r'2026112[56]-forge2-light-factory-spec.*\.md$',f)]
def text(c,f): return subprocess.run(['git','show',c+':'+f],capture_output=True).stdout.decode('utf-8')
for c in sys.argv[1:]:
    fs=files(c); T={f:text(c,f) for f in fs}
    tot=sum(len(t.encode()) for t in T.values())
    ref=sum(len(re.findall(r'refus',t,re.I)) for t in T.values())
    amb=sum(len(re.findall(r'(?m)^- amended by:',t)) for t in T.values())
    body={}
    for t in T.values():
        cur=None
        for l in t.split('\n'):
            m=re.match(r'^(#{1,3}) ',l)
            if m:
                mm=re.match(r'^### (C\d+-\d+)\b',l); cur=mm.group(1) if mm else None; continue
            if cur: body[cur]=body.get(cur,0)+len((l+'\n').encode())
    c3=sum(v for k,v in body.items() if k.startswith('C3-')); c4=sum(v for k,v in body.items() if k.startswith('C4-'))
    print(c,len(fs),tot,ref,amb,c3,c4,body.get('C4-1'),body.get('C4-3'),body.get('C3-1'),body.get('C4-5'))
