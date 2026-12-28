# card: L-642XKW
"""Replay the refused commands on the hook with literal variables read (and folders the command makes counted as there)."""
import os, re, sys
HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(os.path.dirname(HERE)))
src = open(os.path.join(HERE, "refusals.py"), encoding="utf-8").read().replace("print(ts,", "0 and print(ts,").replace("print(cls,", "0 and print(cls,")
g = {"sys": type("A", (), {"argv": ["", sys.argv[2]]})}
src = src.replace("import collections, glob, json, os, re, sys", "import collections, glob, json, os, re")
exec(compile(src, "fw2", "exec"), g)
rows = g["rows"]
sys.path.insert(0, os.path.join(ROOT, "forge", "hooks"))
import foreign_write as fw
def memo(o, n):
    f = getattr(o, n); d = {}
    def w(*a, **k):
        key = tuple(map(str, a))
        if key not in d:
            try: d[key] = (True, f(*a, **k))
            except Exception as e: d[key] = (False, e)
        ok, v = d[key]
        if ok: return v
        raise v
    setattr(o, n, w)
memo(fw.HIO, "is_main_checkout"); memo(fw.HIO, "main_checkout"); memo(fw.ss, "toplevel")
fw.HIO.dirty_paths = lambda *a: ["x"]
only = sys.argv[1]
USE = re.compile(r"\$(?:(\w+)|\{(\w+)\})")
real_isdir = os.path.isdir
created = {"dirs": set(), "all": False, "clones": set()}
MODE = {"vars": False, "mkdir": False, "clone": False}
def isdir(p):
    q = str(p).replace("\\", "/").lower().rstrip("/")
    if real_isdir(p): return True
    if any(q == d for d in created["dirs"]): return MODE["mkdir"] and q in created["seen"]
    if any(q == d or q.startswith(d + "/") for d in created["clones"]): return MODE["clone"] and any(q == d or q.startswith(d + "/") for d in created["seenc"])
    return "/scratchpad/" in q + "/" and not any(q.startswith(d + "/") for d in created["dirs"])
orig = fw.parse
state = {}
def parse(words, cwd, ps, env=None):
    v = state["v"]
    if MODE["vars"]:
        words = [USE.sub(lambda m: v.get(m.group(1) or m.group(2), m.group(0)), w) for w in words]
    c = orig(words, cwd, ps, env)
    if c is None or c.head == "export":
        for w in words:
            if fw.ASSIGN.match(w):
                k, _, val = w.partition("=")
                if "$" in val or "`" in val or val.startswith("~"): v.pop(k, None)
                else: v[k] = val
    elif c.head in ("for", "read"):
        for w in c.args[:1]: v.pop(w, None)
    elif c.head == "mkdir":
        for p in fw.positional(c.args):
            if fw.usable(p):
                q = fw.norm(p, cwd)
                created["dirs"].add(q); created["seen"].add(q)
    elif c.head == "git":
        t = fw.git_target(c.args, cwd, c.env)
        if t.i < len(c.args) and c.args[t.i] == "clone":
            for q in fw.clone_targets(c.args[t.i + 1:], t.tree, [], None):
                created["clones"].add(q); created["seenc"].add(q)
    return c
fw.parse = parse
fw.os.path.isdir = isdir
def verdict(cmd, cwd, tool="Bash"):
    state["v"] = {}; created.update(dirs=set(), seen=set(), clones=set(), seenc=set())
    real = fw.tracks
    def tr(*a, **k):
        state["v"] = {}
        return real(*a, **k)
    fw.tracks = tr
    try:
        r = fw.main_rule({"tool_name": tool, "tool_input": {"command": cmd}, "cwd": cwd}, ROOT)
    finally:
        fw.tracks = real
    return r
for name, m in (("today", {}), ("vars", {"vars": 1}), ("vars+mkdir", {"vars": 1, "mkdir": 1}), ("vars+mkdir+clone", {"vars": 1, "mkdir": 1, "clone": 1})):
    if name != only: continue
    MODE.update({"vars": False, "mkdir": False, "clone": False}); MODE.update(m)
    n, left = 0, []
    for ts, letter, cwd, cmd, f in rows:
        r = verdict(cmd, cwd or ROOT)
        if r: n += 1; left.append((ts, r[1], r[0][:70], str(r[2])[:40], str(r[-1])[-50:]))
    print(name, n, "of", len(rows))
for x in left: print(x)
