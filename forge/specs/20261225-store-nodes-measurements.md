# Store revert check, the nodes left (L-647AQF): measured on `main` before any build

Tools round 3, item 8 (25.12.2026, session 3b22f396). Every script was run from the repository root against
`origin/main` at 9c0ac01e (718 merge commits in its history). The verdicts drawn from the numbers stand in
`forge/specs/20261225-tools-round3-lead-decisions.md`, D16 and D17. The spec of the nodes:
`forge/specs/20261225-store-revert-check-spec.md`, sections Nodes left and Forks.

## Results

| node | question measured | result |
|---|---|---|
| N2, nine fields of `forge/worklist.yaml` | M2 of the spec: a field of a record back at an old value on main's own line | `state` 5, `milestones` 1, `repeats` 4; none in the other eight fields. The four `repeats` are `[]` against an absent key on L-641JEE and L-642JEE at merges 189, 201 and 219: `add` writes `[]`, 673 of 679 records hold no key. As specified ("a missing field reads as null") N2 would be red on them |
| N2, cost | the history call of the check | `forge/worklist.yaml`: 1.6 s, 27,048,134 bytes of patch text to parse; `forge/owner-words.yaml`: 0.8 s, 4,109,418 bytes. 121 of the last 200 landings on main change the work list |
| N3, the twin | a field one parent changed and the merge result holds at the base's value | `forge/owner-words.yaml`: 291 merges judged, 3 one-sided field changes, 0 lost. `forge/worklist.yaml`: 404 merges judged, 15,104 one-sided field changes, 2 flagged and both false: L-589NRG at 522e1b6d, where the other side had taken the record and closed it (`by`, `since` back to null by a later legal move). 2 merges unparsable |
| F1, the driver merges a record changed in place | merges where a base record changed on one side, which `words.py::merge3` refuses today | 3 of 291; in none did the result hold the base's value |
| F3, a record id gone from the registry | every `W-`/`D-` id ever written against the ids on main | 935 written, 903 on main, 32 gone. 30 left main at one landing, pull request 56 of 02.12.2026, whose commit d1a79cfa says "30 one-time records leave the registry" (a go-ahead for one act is no record; two reviews beside it): the brief's 30, deliberate. The other 2 (D-33, D-34) were written on a side branch and never stood on main's own line |
| `carry.py`, a hand-mixed ledger | merges where a ledger differs between the parents and the result equals neither | 23 ledgers, 249 such merges, 0 results equal to neither parent |

Controls: the same script that prints `{}` for the registry prints the ten returns of the work list; the twin
script flags two changes (read by hand above), so an empty answer is not a dead script.

Not measured: branches that never landed (their merges are not in main's history); a store changed by a rebase or
a squash outside main.

## Scripts

returns.py (M2, copied from the spec):

```python
import collections, json, subprocess
def git(*a): return subprocess.run(["git", *a], capture_output=True).stdout.decode("utf-8", "replace")
for path in ("forge/owner-words.yaml", "forge/worklist.yaml"):
    seen, last, back = collections.defaultdict(list), {}, collections.Counter()
    for c in git("log", "--first-parent", "--reverse", "--format=%H", "origin/main", "--", path).split():
        try: recs = json.loads(git("show", c + ":" + path))["records"]
        except Exception: continue
        for r in recs:
            old = last.get(r["id"], {})
            for f in set(r) | set(old):
                k, v = (r["id"], f), json.dumps(r.get(f), sort_keys=True)
                if seen[k] and v != seen[k][-1] and v in seen[k]: back[f] += 1; print(path, c[:8], *k)
                if not seen[k] or v != seen[k][-1]: seen[k].append(v)
            last[r["id"]] = r
    print(path, "returns by field:", dict(back))
```

seq.py (the value sequences behind M2's ten lines):

```python
import json, subprocess, sys
def git(*a): return subprocess.run(["git", *a], capture_output=True).stdout.decode("utf-8", "replace")
want = {("L-127","state"),("L-128","state"),("L-371JGZ","state"),("L-130","state"),("L-373JGZ","milestones"),("L-641JEE","repeats"),("L-642JEE","repeats")}
path = "forge/worklist.yaml"; last = {}
for c in git("log", "--first-parent", "--reverse", "--format=%H", "origin/main", "--", path).split():
    try: recs = {r["id"]: r for r in json.loads(git("show", c + ":" + path))["records"]}
    except Exception: continue
    for k in sorted(want):
        r = recs.get(k[0])
        if r is None: continue
        v = json.dumps(r.get(k[1]), sort_keys=True)
        if last.get(k) != v:
            subj = git("log", "-1", "--format=%s (%P)", c).strip()
            print(k[0], k[1], c[:8], v[:110], "|", subj[:70], "| parents", len(subj.split("(")[-1].split()))
            last[k] = v
```

f1.py (F1 and the registry half of N3):

```python
import json, subprocess, collections
def git(*a): return subprocess.run(["git", *a], capture_output=True).stdout.decode("utf-8", "replace")
P = "forge/owner-words.yaml"
def recs(c):
    try: return {str(r.get("id")): r for r in json.loads(git("show", c + ":" + P))["records"]}
    except Exception: return None
tot = collections.Counter(); rows = []
def blob(c): return git("rev-parse", c + ":" + P).strip()
merges = [l.split() for l in git("log", "--merges", "--format=%H %P", "origin/main").splitlines()]
tot["merges in history"] = len(merges)
for m in merges:
    if len(m) != 3: tot["octopus"] += 1; continue
    c, p1, p2 = m
    if blob(p1) == blob(p2): tot['same store on both parents'] += 1; continue
    mb = git("merge-base", p1, p2).split()
    if not mb: tot["no base"] += 1; continue
    b, o, t, r = recs(mb[0]), recs(p1), recs(p2), recs(c)
    if None in (b, o, t, r): tot["unparsable"] += 1; continue
    tot["merges judged"] += 1
    one = [i for i in b if i in o and i in t and (o[i] != b[i]) != (t[i] != b[i])]
    both = [i for i in b if i in o and i in t and o[i] != b[i] and t[i] != b[i] and o[i] != t[i]]
    if one or both: tot["merges the driver refuses today"] += 1
    if both: tot["merges with a record changed on both sides differently"] += 1
    lost = [i for i in one if i in r and r[i] == b[i]]            # result kept the unchanged side: the change is lost
    kept_other = [i for i in one if i in r and r[i] != b[i]]
    tot["records changed on one side"] += len(one); tot["of them: result holds the base value (lost)"] += len(lost)
    if lost: rows.append((c[:8], lost[:6]))
for k, v in tot.items(): print(k, v)
for r in rows[:12]: print("lost at", *r)
```

twin.py (N3 for both stores, and the ledgers; 3 min 3 s):

```python
import json, subprocess, collections
def git(*a): return subprocess.run(["git", *a], capture_output=True).stdout.decode("utf-8", "replace")
merges = [l.split() for l in git("log", "--merges", "--format=%H %P", "origin/main").splitlines()]
merges = [m for m in merges if len(m) == 3]
def blob(c, P): return git("rev-parse", "-q", "--verify", c + ":" + P).strip()
def recs(c, P):
    try: return {str(r.get("id")): r for r in json.loads(git("show", c + ":" + P))["records"]}
    except Exception: return None
for P in ("forge/owner-words.yaml", "forge/worklist.yaml"):
    tot, lost, rows = collections.Counter(), collections.Counter(), []
    for c, p1, p2 in merges:
        if blob(p1, P) == blob(p2, P): continue
        mb = git("merge-base", p1, p2).split()
        if not mb: continue
        b, o, t, r = recs(mb[0], P), recs(p1, P), recs(p2, P), recs(c, P)
        if None in (b, o, t, r): tot["unparsable"] += 1; continue
        tot["merges judged"] += 1
        for i in b:
            if i not in o or i not in t or i not in r: continue
            for f in set(b[i]) | set(o[i]) | set(t[i]):
                vb, vo, vt, vr = (x[i].get(f) or None for x in (b, o, t, r))
                if (vo != vb) != (vt != vb):
                    tot["field changed on one side"] += 1
                    if vr == vb: lost[f] += 1; rows.append((c[:8], i, f))
    print(P, dict(tot), "lost by field:", dict(lost))
    for x in rows[:15]: print("  lost", *x)
# carry ledgers: merges whose result equals neither parent
import re
led = [l for l in git("ls-tree", "-r", "--name-only", "origin/main", "forge/specs/recon/carry/").splitlines() if l.endswith(".md")]
mixed = collections.Counter(); differ = 0
for c, p1, p2 in merges:
    for P in led:
        a, b2, r = blob(p1, P), blob(p2, P), blob(c, P)
        if a and b2 and a != b2:
            differ += 1
            if r not in (a, b2): mixed[P] += 1
print("carry ledgers:", len(led), "files; merges where a ledger differed between parents:", differ, "; result equal to neither parent:", dict(mixed))
```

gone.py (F3):

```python
import json, subprocess, re, collections
def git(*a): return subprocess.run(["git", *a], capture_output=True).stdout.decode("utf-8", "replace")
P = "forge/owner-words.yaml"
out = git("log", "--full-history", "--topo-order", "--reverse", "--diff-merges=first-parent", "-p", "-U0", "--text", "--no-color", "--format=commit %H", "origin/main", "--", P)
first, last_rm, c = {}, {}, None
for line in out.split("\n"):
    if line.startswith("commit "): c = line.split()[1]; continue
    m = re.match(r'^([+-])  \{"id": "([WD]-[0-9A-Z]+)"', line)
    if not m: continue
    if m.group(1) == "+": first.setdefault(m.group(2), c)
    else: last_rm[m.group(2)] = c
now = {str(r["id"]) for r in json.loads(git("show", "origin/main:" + P))["records"]}
gone = sorted(set(first) - now)
print("ids ever written:", len(first), "at main now:", len(now), "gone:", len(gone))
by = collections.defaultdict(list)
for i in gone: by[last_rm.get(i)].append(i)
for c, ids in sorted(by.items(), key=lambda x: -len(x[1])):
    onmain = subprocess.run(["git", "merge-base", "--is-ancestor", c, "origin/main"]).returncode == 0 if c else None
    fp = c in git("rev-list", "--first-parent", "origin/main").split() if c else None
    print(len(ids), (c or "?")[:8], "first-parent of main:", fp, "|", git("log", "-1", "--format=%ad %s", "--date=short", c)[:90].strip() if c else "", "|", " ".join(ids)[:150])
```

The history cost: `git log --full-history --topo-order --diff-merges=first-parent -p -U0 --text --no-color
--format="commit %H" origin/main -- <store>`, timed and its bytes counted in Python.
