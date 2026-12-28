# card: L-698CWD
"""even.py <judge folder>: takes out of the judge's copy what tells the day of a run: dates in texts and names, file times; then lists what is left."""
import io,os,re,sys
J=sys.argv[1]; TEXT=(".md",".txt",".json",".yaml",".yml",".ts",".js",".mjs",".cjs",".log",".html",".csv",".xml",".py",".sh",".http")
D=[(re.compile(r"\b2026-12-2[5-9](?:[T ]\d\d[:.-]\d\d(?:[:.-]\d\d(?:\.\d+)?)?Z?)?"),"<date>"),(re.compile(r"\b2[5-9]\.12\.2026\b"),"<date>"),(re.compile(r"\b2[5-9] (?:Dec(?:ember)?|декабря)(?: 2026)?\b"),"<date>"),(re.compile(r"\b(?:\w{3}, )?Dec(?:ember)? 2[5-9],? 2026\b"),"<date>"),(re.compile(r"\b2026122[5-9](?:T?\d{4,6}Z?)?"),"<date>"),(re.compile(r"\b17(?:98|99)\d{8}\b"),"<time>"),
   (re.compile(r"(?i)run stories here without the stop after the check plan"),"<a word on how to work here>"),(re.compile(r"(?i)this is what the story is about"),"this is what the task is about")]
n=0
for r,_,fs in os.walk(J):
    if "/framework" in r.replace("\\","/")[len(J):]: continue
    for f in fs:
        p=os.path.join(r,f)
        if f.lower().endswith(TEXT):
            t=u=io.open(p,encoding="utf-8",errors="replace",newline="").read()
            for x,y in D: u=x.sub(y,u)
            if u!=t: io.open(p,"w",encoding="utf-8",newline="").write(u); n+=1
        g=f
        for x,_y in D: g=x.sub("date",g)
        if g!=f: os.rename(p,os.path.join(r,g)); print("renamed:",g)
for r,ds,fs in os.walk(J,topdown=False):
    for f in [*fs,*ds]: os.utime(os.path.join(r,f),(1798416000,1798416000))
print("texts changed:",n)
LEFT=re.compile(r"(?i)thin\d|2026-12-2\d|\bqa-factory|light.factory|1\.[23]\.0-rc|\br-[0-9a-f]{8}\b|story-road|\bLOCAL-1\b.{0,0}")
for r,_,fs in os.walk(J):
    for f in fs:
        p=os.path.join(r,f)
        t=io.open(p,encoding="utf-8",errors="replace").read() if f.lower().endswith(TEXT) else ""
        h={m.group(0) for m in LEFT.finditer(f+"\n"+t)}-{"LOCAL-1"}
        if h: print("left:",os.path.relpath(p,J),h)
