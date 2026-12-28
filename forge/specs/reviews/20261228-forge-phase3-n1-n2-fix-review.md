# Fix review: phase 3, N1 and N2 (t-11439ZSB)

Reviewed: `C:/QAFactory/forge2-wt/ph3` at 350cfb7dd (94e18148e, 350cfb7dd). 94e18148e is the first verdict's patch (`git patch-id` equal).

fix diff: blocker -- 1 and 2, both in the hook count
failure_class: spec (section 4, "holds each hook entry either side added, counted with ... matcher")
class completeness: lost, moved, doubled, blank lines; hooks by event, matcher, entry, clean and `--keep-mine`; index, disk, both hash forms

## Edges

1 count: fit_with_fixes -- no line lost in silence, no false stop; the blank-line guard has no row (3)
2 hook with its matcher: blocker -- 1, 2
3 staged bytes: fit -- clean sha1 and sha256 checkouts `A 0, D 0, M 0`; skip-worktree and `add -N`: `M staged`; an absent blob: its id decides
4 head keys: fit -- both builds (`--without` too) pass `read`; 14 malformed values refused
5 noted: fit -- each such line once, with the row's id
6 kept_name: fit -- the 15 names differ and turn back. `a/b` and `a~b` collide and `fault` passes them, but `chosen` refuses `~` and the build alone writes `by`: enough

## First verdict's findings

2 blocker -- its input stops now, but 1 and 2 below. 1, 3, 4, 5, 6, 7, 8, 9: fit -- 7: `twice` named no line falsely; 8: 172, 106, 417 counted; 9 did not recur
Tests (Q5): fit_with_fixes -- 2 mutants killed, 1 survived (3)
Q6, Q7: fit -- none found: grep of `kept_name|DELIVERED`, `hook_entries`
Q3, Q8, Q11, Q12: fit. No `factory/` file in the diff. The sentence cut from PAGES.md stands in the printed `next`, step 4
Ratchets (Q9): no CI run, the branch has no pull request

## Findings

**1. Blocks. `forge/tools/page_merge.py::json_fault`: a refusal whose door does not open.** A release-added hook must stand under the release's matcher, though the project chose another.
- Base `Bash [a]`, project `Edit [a]`, release `Bash [a, t]`: stops, rightly. The person follows the door, page `Edit [a, t]`: `hook entry gone: ... Bash ... t` at every run.
- Project `Edit [a]`, release `Agent [a]`, `--keep-mine`: stops. The same when the project deleted that hook.

These joined before 94e18148e. One case is older: both reworded one command, `--keep-mine`. Of 117 `--keep-mine` joins that were right (500 random hook pages), 81 are refused; with the patch none (1 of 58 in a second run, a safe stop).
Fix: the project's own move or removal of an entry is respected; `clashes` lets a settled one stay out (N3a passes `got.clashes`).

**2. Blocks. Same place: a hook nobody added is not looked at.** This repository's `settings.json`: the project adds an empty group `Mown` above `Agent|Task`; the release sets that matcher to `Edit` and empties the group of `budget.py`. With `--keep-mine`, `session_start.py` ends under `SessionStart`, matcher `Agent|Task`; `json_fault` is `""`. 5 of 2,300 random pages. With the patch 0 of 740.
Fix: an entry both pages hold must stand, and none may stand where neither page has it.

**3. Fix before merge. `forge/tests/test_page_merge.py::test_lost`:** without `line.strip()` in `lost` the test stays green, though a dropped blank line would then stop an update. One row, traced, no fourth mutant run.

Low, no fix: on a JSON page `lost` counts `"matcher"` lines, so a page made by hand after a stop may stop again (23 of 740 random pages, before and after my patch).

Spec sentence (the Lead's decision), for "holds each hook entry either side added, counted with ...": `and each hook entry, counted with its event and its group's matcher, stands where a page has it: one the project added, at its place; one both pages hold; one the release added, unless the project moved or removed that entry itself or a clash settled by --keep-mine holds it`.

## The count, by a random run

1,500 pages, alphabets of 5, 10 and 41 lines, seed 2. The new rule turned 18 of 639 clean joins into `Cannot`, and 6 with `--keep-mine`. In all 18 a line both pages hold had vanished: good joins lost, 0. Silent: lost 0; doubled 14, all `|---|`, left out on purpose. Exact only for whole-line equality; order is not judged.

## Spot-checks

- replacement texts: 1 to 3 and the spec sentence re-read; not re-read: none. Traced after the patch: 14 named hook cases, each as wanted.
- Residue: when both changed one matcher, `lost` may name nothing; the clash with its three texts shows it.

## Trail

- Clone at 350cfb7dd: `test_page_merge.py`, `test_start_project.py`: 103 passed in 258 s.
- `mutate_once.py`, control green: `max(z > 0` to `max(0` killed; `M staged` off killed; `line.strip()` off survived.
- Patch: `git apply --check` clean, LF; in the clone `test_page_merge.py` 31 passed; `test_forge_build.py -k "against or foreign_git or prove or tilde"` 15 passed in 129 s (stubs; no real `prove`).
- Short runs of mine overlapped the long random run. Read: both diffs, spec sections 4 to 6, the changed tools, `ci.py::run_all`.

## Patch against 350cfb7dd

```diff
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index e63ae5c60..a8bfcebf0 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -87,7 +87,7 @@
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
 {"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "256 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
 {"id": "forge/tools/release_manifest.py", "protects": "one form of the manifest for build, start and update", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "106 nonblank lines, no run of its own", "pays": "who changes the form", "detector": "`test_forge_build.py` and `test_start_project.py`", "skip": "its readers refuse without it"},
-{"id": "forge/tools/page_merge.py", "protects": "an update neither loses a project's rule nor drops a new one", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "172 nonblank lines, 15 git calls per update", "pays": "who updates", "detector": "`test_page_merge.py`; its count of lines on every run", "skip": "a page copied by hand: shown as edited"},
+{"id": "forge/tools/page_merge.py", "protects": "an update neither loses a project's rule nor drops a new one", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "196 nonblank lines, 15 git calls per update", "pays": "who updates", "detector": "`test_page_merge.py`; its count of lines on every run", "skip": "a page copied by hand: shown as edited"},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
 {"id": "forge/manifest.json", "protects": "a changed file is told from an unchanged one", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "1 line per file", "pays": "the update of a project", "detector": "`start_project.py` refuses a broken one", "skip": "no"},
 {"id": "forge/secret-patterns.yaml", "protects": "no secret is committed", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "read at each commit", "pays": "whoever commits", "detector": "the commit hook refuses when it is absent", "skip": "the key `secret_patterns` names another"}
diff --git a/forge/tests/test_page_merge.py b/forge/tests/test_page_merge.py
index a93588ced..efb448d88 100644
--- a/forge/tests/test_page_merge.py
+++ b/forge/tests/test_page_merge.py
@@ -1,6 +1,7 @@
 # card: L-705ZSB
 """Three texts of a page: the rows of the phase 3 spec, section 4, and its edges. Pages are written one word per line."""
 import concurrent.futures
+import json
 import os
 import random
 import subprocess
@@ -127,15 +128,39 @@ def test_lost():
     assert pm.lost(mine, base, theirs, page("a b c own")) == ((("new", 1),), (("b", 1),), ())
     assert pm.lost(page("a n"), page("a"), page("a n n"), page("a n")) == ((("n", 1),), (), ())  # both added: the larger count
     assert pm.lost(page("b c r"), page("r b c r"), page("r b c"), page("b c")) == ((("r", 1),), (), ())  # both pages hold it
+    assert pm.lost(b"b\n\n", b"\nb\n\n", b"\nb\n", b"b\n") == ((), (), ())  # the same of a blank line is formatting
     assert pm.lost(page("n a b"), page("a b"), page("a b n"), page("n a b n")) == ((), (), (("n", 1),))
     old, both = hooks("old"), hooks("old", "theirs")
     assert pm.json_fault(hooks("mine", "old"), old, both, hooks("mine", "old", "theirs")) == ""
     assert pm.json_fault(hooks("mine", "old"), old, both, hooks("old", "theirs")) == 'hook entry gone: Stop {"command": "mine"}'
     narrow, wide = (old.replace(b'{"hooks": [{', b'{"matcher": "%s", "hooks": [{' % word) for word in (b"Edit", b"Bash"))
     assert pm.json_fault(narrow, wide, wide, wide) == 'hook entry gone: Stop {"matcher": "Edit"} {"command": "old"}'
+    assert 'gone: Stop {"matcher": "Bash"}' in pm.json_fault(wide, wide, wide, narrow)  # nobody touched it
     assert "duplicate key" in pm.json_fault(old, old, old, b'{"hooks": {}, "hooks": {}}')
 
 
+def grouped(words):
+    matcher, *commands = words.split()
+    return json.dumps({"hooks": {"Stop": [{"matcher": matcher, "hooks": [{"command": c} for c in commands]}]}}, indent=1).encode()
+
+
+# expected from: section 4, the JSON files, and L4 with --keep-mine: a hook stands where a page has it, and a page the person has
+# settled is joined: a refusal there has no door. The first word is the group's matcher; fault: what the refusal says, "" none
+@pytest.mark.parametrize("mine,base,theirs,fault", [
+    pytest.param("Edit a", "Bash a", "Bash a t", 'no page has it: Stop {"matcher": "Edit"} {"command": "t"}', id="new-hook-under-my-matcher"),
+    pytest.param("Edit a t", "Bash a", "Bash a t", "", id="its-door"),
+    pytest.param("Edit a", "Bash a", "Agent a", "", id="both-matchers"),
+    pytest.param("Bash own", "Bash a", "Agent a", 'gone: Stop {"matcher": "Bash"} {"command": "own"}', id="my-hook-under-a-new-matcher"),
+    pytest.param("Agent own", "Bash a", "Agent a", "", id="its-door-too"),
+    pytest.param("Bash own", "Bash a", "Bash a2", "", id="both-reworded"),
+])
+def test_a_hook_and_its_matcher(mine, base, theirs, fault):
+    texts = [grouped(x) for x in (mine, base, theirs)]
+    got = pm.merge(*texts, True)
+    said = pm.json_fault(*texts, got.text, got.clashes)
+    assert fault in said and bool(fault) == bool(said), said
+
+
 # expected from: section 4 steps 1 to 3 and the dispatch's edges: endings and a UTF-8 mark, a marker-like line, an empty text,
 # and the person's git environment change nothing
 def test_edges(monkeypatch):
diff --git a/forge/tools/page_merge.py b/forge/tools/page_merge.py
index 0c5bacbf5..529326c7f 100644
--- a/forge/tools/page_merge.py
+++ b/forge/tools/page_merge.py
@@ -174,22 +174,43 @@ def counts(mine, base, theirs, clashes):
 
 
 def _hooks(raw):
-    """The hook entries of a page, each with its event and what its group says beside `hooks`: under another matcher a hook runs
-    for other tools."""
+    """The hook entries of a page as (event, what the group says beside `hooks`, entry): under another matcher a hook runs for
+    other tools."""
     doc = json.loads(raw.decode("utf-8-sig"), object_pairs_hook=ratchets.one_object)
     ratchets.hook_entries(doc)  # the one judge of the shape
     found = collections.Counter()
     for event, groups in (doc.get("hooks") or {}).items():
         for group in groups:
             rest = {key: value for key, value in group.items() if key != "hooks"}
-            place = "%s %s" % (event, json.dumps(rest, sort_keys=True)) if rest else event
-            found.update((place, json.dumps(entry, sort_keys=True)) for entry in group.get("hooks") or [])
+            place = json.dumps(rest, sort_keys=True) if rest else ""
+            found.update((event, place, json.dumps(entry, sort_keys=True)) for entry in group.get("hooks") or [])
     return found
 
 
-def json_fault(mine, base, theirs, text):
-    """"" when the result of a JSON_PAGES page parses with no key twice and holds each hook entry either side added, under
-    its own matcher, else what failed. A side that does not parse fails too: what it added cannot be told."""
+def _places(side, key):
+    """Where a page holds the entry of `key` in its event: {what the group says: how many times}."""
+    return {place: n for (event, place, entry), n in side.items() if (event, entry) == (key[0], key[2])}
+
+
+def _kept_out(clashes, text):
+    """A function: did this hook of the release stay out through a clash keep_mine settled, which the plan shows? One of its
+    lines, or its group's, then stands in some Clash.theirs and nowhere in the result."""
+    def bare(lines):
+        return {x.strip().rstrip(",") for x in lines}
+    said = bare(x for c in clashes for x in c.theirs) - bare(_lines(text))
+
+    def held(key):
+        items = {**json.loads(key[1] or "{}"), **json.loads(key[2])}.items()
+        return any("%s: %s" % (json.dumps(name), json.dumps(value, ensure_ascii=False)) in said for name, value in items)
+    return held
+
+
+def json_fault(mine, base, theirs, text, clashes=()):
+    """"" when the result of a JSON_PAGES page parses with no key twice, holds each hook entry it must hold, and holds none at a
+    place (event and matcher) where neither page has it; else what failed. An entry the project added stands at its place; one
+    both pages hold stands; one the release added stands in its event, and at the release's place unless the project has moved
+    or removed that entry itself. clashes: those keep_mine settled, a hook of the release may stay out through them. A side that
+    does not parse fails too: what it added cannot be told."""
     read = []
     for name, raw in zip(NAMES + ("result",), (mine, base, theirs, text)):
         try:
@@ -197,5 +218,13 @@ def json_fault(mine, base, theirs, text):
         except (ValueError, TypeError, AttributeError, RecursionError) as exc:  # AttributeError: the document is no object
             return "%s is no hook file: %s" % (name, exc)
     m, b, t, out = read
-    gone = sorted({pair for side in (m, t) for pair in side if side[pair] > b[pair] and out[pair] < side[pair]})
-    return "; ".join("hook entry gone: %s %s" % pair for pair in gone)
+    kept_out, faults = _kept_out(clashes, text), []
+    for key in sorted({*m, *t, *out}):
+        x, y, z, n = m[key], b[key], t[key], out[key]
+        in_m, in_b, in_t, in_out = (_places(side, key) for side in read)
+        come = z > y and n < z and (in_m == in_b or sum(in_out.values()) < sum(in_t.values()) > sum(in_b.values()))
+        if n and not x and not z:
+            faults.append("hook entry at a place no page has it: " + " ".join(filter(None, key)))
+        elif x > y and n < x or x and z and not n or come and not kept_out(key):
+            faults.append("hook entry gone: " + " ".join(filter(None, key)))
+    return "; ".join(faults)
```
