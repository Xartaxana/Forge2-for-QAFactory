# card: L-677NVY
# written by critic t-11120NVY (the repeat plan gate), kept as the carrier of its findings; run from any folder:
#   python -B measure/runs/20261226-writers-protocol/experiments/r2/inner_patch.py
import os as _os, sys as _sys, tempfile as _tmp
_HERE = _os.path.dirname(_os.path.abspath(__file__)); _sys.path.insert(0, _HERE); _sys.path.insert(0, _os.path.dirname(_HERE))
_REPO = _os.path.abspath(_os.path.join(_HERE, "..", "..", "..", "..", ".."))
_S = _os.environ.get("WP_SCRATCH") or _tmp.mkdtemp(prefix="writers-protocol-r2-")
_os.environ["WP_SCRATCH"] = _S
def patch(r,scalar=True):
    p=r+"/forge/tools/worklist.py"; s=open(p,encoding="utf-8").read()
    def rep(a,b):
        nonlocal s
        assert s.count(a)==1,a; s=s.replace(a,b)
    a='    if not ok:\n        return ["%s %s: changed on both sides" % (rid, name)]\n'
    rep(a,'    if not ok and INNER:\n        v, ok = ("bases disagree",) + (MISSING,) * (len(fs) - 1), True\n'+a)
    if scalar:
        a='            if not ok:\n                probs.append("%s %s: %s" % (rid, k, "changed'
        rep(a,'            if not ok and rule and INNER:\n                v, ok = "bases disagree", True\n'+a)
    rep('    try:\n        o, a, b, path = args\n','    global INNER\n    if args[:1] == ["--inner"]:\n        INNER, args = True, args[1:]\n    try:\n        o, a, b, path = args\n')
    s=s.replace("MISSING = object()\n","MISSING = object()\nINNER = False\n",1)
    open(p,"w",encoding="utf-8",newline="\n").write(s)
