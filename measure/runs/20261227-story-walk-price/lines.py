# card: L-698CWD
"""Product code lines the branch adds, and how many of them only moved (their text stands on the minus side too).
Run in the branch's worktree: python -B measure/runs/20261227-story-walk-price/lines.py origin/main
The Architect's ruling (part B of the story road): the tripwire of 2,500 lines is read on the net number (D-159CWD).
A line counts as moved by its text alone, a bare `return err` too, so the true net number may stand some ten lines higher (D-167CWD);
whoever changes this script next counts a line as moved only together with its neighbours."""
import subprocess,collections,sys
base=sys.argv[1]
d=subprocess.run(["git","diff","-U0",base+"...HEAD","--","factory/tools/*.go","factory/cmd/*.go",":!*_test.go"],capture_output=True).stdout.decode()
add=[];rem=collections.Counter()
for l in d.split("\n"):
    if l.startswith(("+++ ","--- ")): continue
    if l[:1]=="+" and l[1:].strip(): add.append(l[1:].strip())
    if l[:1]=="-" and l[1:].strip(): rem[l[1:].strip()]+=1
moved=0
for l in add:
    if rem[l]>0 and any(c.isalnum() for c in l): rem[l]-=1; moved+=1
print("added",len(add),"same text on the minus side",moved,"net",len(add)-moved)
