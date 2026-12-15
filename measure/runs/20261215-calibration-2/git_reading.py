# card: C1-7 (the git reading of calibration 2, 15.12.2026; kept as run, not as a tool)
"""Rows 2 and 8 from git: non-merge commits of origin/main since SINCE. Row 8: commits touching a mechanism path
(dispatch.MECHANISM, less RECORDS) with no `axis <n>:` and no `axes: not a mechanism` line, and with no `tier:` line.
Row 2: commits changing over 100 non-test lines under the code roots, with whether the message names a task, card or review."""
import re, subprocess, sys
sys.path.insert(0, "forge/tools")
import dispatch
SINCE = sys.argv[1] if len(sys.argv) > 1 else "2026-12-08T07:30:00Z"
out = subprocess.run(["git", "log", "origin/main", "--since=" + SINCE, "--no-merges", "--numstat", "--format=%x01%h%x02%ad%x02%B%x03", "--date=short"],
                     capture_output=True, text=True, encoding="utf-8").stdout
ROOTS = ("forge/tools/", "forge/hooks/", "factory/", "measure/tools/")
n = mech = no_axis = no_tier = big = big_named = 0
rows8, rows2 = [], []
for chunk in out.split("\x01")[1:]:
    head, rest = chunk.split("\x03", 1)
    h, d, body = head.split("\x02", 2)
    files = [l.split("\t") for l in rest.strip().split("\n") if l.count("\t") == 2]
    n += 1
    paths = [f[2] for f in files]
    on = dispatch.mechanism_paths(paths, ".") if paths else "none"
    if not on.startswith("none"):
        mech += 1
        a = bool(re.search(r"^axis \d+:|^axes: not a mechanism", body, re.M))
        t = bool(re.search(r"^tier:", body, re.M))
        no_axis += not a; no_tier += not t
        if not a or not t:
            rows8.append("%s %s axis:%s tier:%s %s" % (h, d, "y" if a else "-", "y" if t else "-", body.split("\n")[0][:80]))
    code = sum(int(f[0]) + int(f[1]) for f in files if f[0].isdigit() and f[2].startswith(ROOTS) and "/tests/" not in f[2] and "_test." not in f[2])
    if code > 100:
        big += 1
        named = bool(re.search(r"\bt-\d+|\b[LWD]-\d+|\b[A-Z]\d+-\d+|review|critic|#\d+", body))
        big_named += named
        rows2.append("%s %s %d lines named:%s %s" % (h, d, code, "y" if named else "-", body.split("\n")[0][:80]))
print("non-merge commits on origin/main since %s: %d" % (SINCE, n))
print("row 8: on mechanism paths: %d | no axis line: %d | no tier line: %d" % (mech, no_axis, no_tier))
print("\n".join("   " + r for r in rows8[:60]))
print("row 2: over 100 non-test code lines: %d | message names a task, card, review or PR: %d" % (big, big_named))
print("\n".join("   " + r for r in rows2[:40]))
