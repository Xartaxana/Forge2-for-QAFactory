fit_with_fixes -- failure_class: capability. Nothing blocks alone; fixes 1 to 5 go in before the merge, by the one patch at the end.

# Re-review of the take's fix round (t-11509ZSB)

Reviewed: 0d131da4c and 6ec605bf3 on w/t-11496ZSB, against the verdict t-11500ZSB.

## Verdict lines

- `worklist.py take`: fit_with_fixes -- fixes 1 to 3
- `forge/CLOUD.md`: fit_with_fixes -- fix 5
- `forge/tests/test_worklist.py`: fit_with_fixes -- fix 4
- the two spec cells: fit -- both say what the code does
- Q1: fit_with_fixes -- the ten findings below
- Q2: fit_with_fixes -- an unknown merge failure gets the conflict's door (fix 2)
- Q3: fit -- local edits only
- Q4: fit -- see class completeness
- Q5: fit_with_fixes -- 2 mutants killed, 1 survived
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped `git(` and `def git` over forge/tools; no new helper
- Q7 CODE QUALITY: fit -- no function over 60 lines, nesting at most 3
- Q8: fit -- no CR in the patch; the diff check is clean
- Q9: n/a -- no baseline touched; the branch is not on origin and has no pull request, so no CI run was read
- Q10, Q11: n/a -- no new store, reader or form; no judgment moved
- Q12: fit -- no project or language named

class completeness: axis 1, the callers of `worklist.git`: only take's own calls changed. Neighbours walked: the kinds under replacement texts, and either list held.

## The ten findings

1. mended -- `gh` arguments arrive whole in bash and PowerShell (a stub `gh`); no real pull request
2. mended -- the state is read first
3. mended in part -- prune right, note wrong in two cases (fix 1)
4. mended -- either file held: list here byte for byte as before, no branch, no worktree left; no test holds it (fix 4)
5. mended by reading; a locked folder was not tried
6. mended -- one line for each
7. mended in part -- right for a conflict, wrong for any other stop (fix 2)
8. mended -- the finding above `FAIL` is shown; the last line can be untrue (fix 3)
9. mended
10. mended -- that mutant is now killed

## Findings numbered

1. **worklist.py:1358, `take_all`, the note.** Fix before merge.
   - Take L-10, free it with `set --state open`, take L-87 under the same name. The note says to take L-10 back. `take L-10 --back` -> `left out: ... state: changed on both sides; door: git merge origin/main here`, and origin/main holds nothing to merge. A plain take of it is refused the same way; a record new here gives `clash`.
   - A record already taken back on the waiting branch is still named: "add them to the brief".
   - Patch: only records with the live mark are named, the road is the branch's deletion, and the note also prints when nothing was taken.
2. **worklist.py:1383, `take_road`, the merge.** Fix before merge. Any failure is told as a conflict, by its first line. With no git identity: `does not merge with origin/main (Committer identity unknown); door: close its pull request, git push origin --delete ...`. With a driver that cannot start: `(Auto-merging forge/worklist.yaml)`, the cause hidden. b601dafea showed git's text. Patch: the door only on the driver's `conflict: ` line, else git's text.
3. **worklist.py:1397.** Fix before merge. A repeat after main moved, push refused: `not on origin: L-1`, while the waiting branch on origin holds it. Patch: `nothing pushed by this call`.
4. **test_worklist.py:2083.** Fix before merge. The mutant with the old save order survived; no take row holds a file. Patch: the temporary tree's list is held for a fresh record. The row also runs the deletion the note prints.
5. **CLOUD.md:16.** Fix before merge. The host keeps the result only when the script ends within roughly five minutes (its documentation). The page leaves it out, and one step here may take 600 s. Patch: one clause.

## Seam and class notes

- Prune, with `fetch.pruneTags` on: it removed `origin/cloud-take/gone` alone. Kept: `origin/feature-x`, `origin/cloud-takeother`, a local branch `cloud-take/localbr`, a local tag. It can remove only `refs/remotes/origin/main` and `refs/remotes/origin/cloud-take/*`, when origin lacks them.
- Note: absent after a landing; a repeat names only records outside the call.
- Name `it's "n" $HOME`: the printed `gh` line holds a hash and ids only.
- Setup script: exit 0 with no forge, with a failing start script, and copied with its indent; a space in the folder is fine. A clone under HOME runs twice: harmless, and a repeat of the real script took 3 s here, with no Python 3.12 named. Its install was not run.
- The deletion passes the forge's own pre-push: `gates: ok (5 checks)`.

## Probes

Through `mutate_once.py --root` in a clean scratch clone; control: `6 passed, 351 deselected in 174.34s`.

- `take-over` stop dropped -> `test_take_leaves_out`: outcome: killed
- `--prune` dropped -> `test_take_after_main_moved`: outcome: killed
- save order swapped -> `test_take_after_main_moved`: outcome: survived (fix 4)

Three runs are spent: the new row's kill of the third mutant is traced, not run.

replacement texts: 1 to 5 re-read. Run on the patch: freed, new, taken-back and landed records, a conflict and its door, no identity, broken driver, refused push. not re-read: none

## Trail

- Read: the given files; worklist.py (take, merge, save), words.py::replace_file, pre-push::parse, cloud_start.sh, CLOUD.md, the take tests, the host's public pages.
- Patch: all take tests `6 passed, 351 deselected in 221.49s`. The test row alone was then changed: `2 passed, 355 deselected in 61.04s` (story, after_main_moved). pyflakes: silent. `git apply --check` in the worktree: applies.
- Volume with the patch, by numstat against 01f139289: 161 test lines to 216 of code.
- Not done: a real cloud session or pull request, `ci.py`, ratchets.

## The patch

Applies on 6ec605bf3.

```diff
diff --git a/forge/CLOUD.md b/forge/CLOUD.md
index e374867aa..998c69aef 100644
--- a/forge/CLOUD.md
+++ b/forge/CLOUD.md
@@ -13,7 +13,7 @@ Read by the Lead or the Architect of a cloud session after `forge/BOOT.md`, when
 - Before any work read each record of the brief with `worklist.py show <id>`. It is yours when it is `in_work` and no `take-over:` or `taken back` entry follows the note `cloud: <the name in your brief>`: take it with `set <id> --take-over --reason "cloud start: <name>"`; the refusal of a plain take is expected here. A brief with record ids and no name: take the records that are `open` and say so in your first message. Any other record is not yours: do not work on it, name it in your first message and go on with the rest.
 - The clone is shallow and pre-push refuses a shallow clone: the script fetches the history (`git fetch --unshallow origin`).
 - The local gates need Python 3.12 with `forge/ci-requirements.txt`. The container's `python` is 3.13 without pyflakes: `lint` fails there, so pre-push refuses, and `suppress` and `crap` print `not judged here`; python3.12's own pip refuses a system install (measured). The script builds the environment (default `$HOME/.forge-venv312`) and prints the prefix `PATH=<environment>/bin:$PATH`. `crap` was not judged locally with it either: read CI.
-- The owner can have that environment built once and kept: this text goes into the setup script of the cloud environment. The host runs it after the clone, as root and before the session's variables are set, and keeps the result for about two days (its documentation; not tried here yet). The first command above stays, and then takes seconds.
+- The owner can have that environment built once and kept: this text goes into the setup script of the cloud environment. The host runs it after the clone, as root and before the session's variables are set, and keeps the result for about two days, if the run took less than about five minutes (its documentation; not tried here yet). The first command above stays, and then takes seconds.
   ```bash
   #!/bin/bash
   for f in "$PWD" "$PWD"/* "$HOME"/* /home/*/* /workspace/*; do
diff --git a/forge/tests/test_worklist.py b/forge/tests/test_worklist.py
index 415ce6021..ff9ff8e4b 100644
--- a/forge/tests/test_worklist.py
+++ b/forge/tests/test_worklist.py
@@ -2080,7 +2080,7 @@ def test_take_merges_back(taking, tmp_path, capsys):  # section 1: landed and me
     assert local_records(taking)[x]["state"] == "done"
 
 
-def test_take_after_main_moved(taking, tmp_path, capsys):  # edge 10: merged in, never forced
+def test_take_after_main_moved(taking, tmp_path, capsys, monkeypatch):  # edge 10: merged in, never forced
     far, x = tmp_path / "far", ids_at(taking)[0]
     assert take(taking, capsys, x)[0] == 0
     tip = sh(far, "rev-parse", branch_of(far)).stdout.strip()
@@ -2095,9 +2095,19 @@ def test_take_after_main_moved(taking, tmp_path, capsys):  # edge 10: merged in,
     # the card withdrawn, the name used again: what the waiting branch still holds is named, a deleted branch is not built on
     y = [added(taking), added(taking)][1]  # the first id is the one the other clone gave
     assert put(taking, "set", x, "--state", "open") == 0
-    assert take(taking, capsys, y)[1][0].startswith("note: the branch also holds %s," % x)
-    sh(far, "update-ref", "-d", branch)
-    main = records_at(far, "main")
+    note = take(taking, capsys, y)[1][0]
+    assert note.startswith("note: the branch also holds %s," % x) and "git push origin --delete cloud-take/" in note
+    sh(taking, *note.split("session, git ")[1].split(" and ")[0].split())  # the road the note prints
+    main, store, real = records_at(far, "main"), taking / "forge" / "worklist.yaml", os.replace
+    fresh, before = added(taking), store.read_bytes()
+
+    def held(src, dst):
+        if str(dst).endswith("worklist.yaml") and os.path.realpath(dst) != os.path.realpath(store):
+            raise PermissionError(dst)
+        real(src, dst)
+    with monkeypatch.context() as m:  # the temporary tree's list is held: nothing is written here, nothing pushed
+        m.setattr(os, "replace", held)
+        assert take(taking, capsys, fresh)[0] == 2 and store.read_bytes() == before and not branch_of(far)
     assert take(taking, capsys, y)[0] == 0 and [i for i, r in records_at(far, branch).items() if r != main.get(i)] == [y]
 
 
diff --git a/forge/tools/worklist.py b/forge/tools/worklist.py
index 1b1a4a572..ee67a735d 100644
--- a/forge/tools/worklist.py
+++ b/forge/tools/worklist.py
@@ -1331,7 +1331,7 @@ def take_one(rid, here, there, was, rows, tree, want, name, session, ts):
     return mine, landing
 
 
-def take_all(root, tree, ids, want, name, session):
+def take_all(root, tree, branch, ids, want, name, session):
     """The ids that could be taken, written under the one lock to the local list and to the list of the tree."""
     def run():
         local = writable(root)[1]
@@ -1354,10 +1354,11 @@ def take_all(root, tree, ids, want, name, session):
         if got:
             save(tree, far)  # first: whichever file is held, nothing is written here
             save(root, local)
-            landed = (main or {}).get("records", [])
-            more = [r["id"] for r in far["records"] if r["id"] not in got and r not in landed]
-            if more:
-                print("note: the branch also holds %s, taken under this name before: add them to the brief, or take them back" % " ".join(more))
+        landed = (main or {}).get("records", [])
+        more = [r["id"] for r in far["records"] if r["id"] not in got and r not in landed and cloud_mark(r) == CLOUD + name]
+        if more:  # one freed here since cannot be merged with the branch's copy, so --back is no road for it
+            print("note: the branch also holds %s, taken under this name before: add them to the brief, or, if one is not for this "
+                  "session, git push origin --delete %s and run this command again" % (" ".join(more), branch))
         return got
     return locked(root, run)
 
@@ -1379,11 +1380,14 @@ def take_road(root, tree, branch, ids, want, name, session):
     must(root, "fetch", "--prune", "origin", *("+refs/heads/%s:refs/remotes/origin/%s" % (b, b) for b in ("main", "cloud-take/*")))
     ref = "refs/remotes/origin/" + branch
     must(root, "worktree", "add", "--detach", tree, DEFAULT_REF if git(root, "rev-parse", "--verify", "-q", ref)[1] else ref)
-    why = git(tree, "merge", "--no-edit", DEFAULT_REF, timeout=1800)[1]
-    if why:  # the driver's own door speaks of a tree that is gone by then
+    why = git(tree, "merge", "--no-edit", DEFAULT_REF, timeout=1800)[1] or ""
+    clash = next((line for line in why.splitlines() if line.startswith("conflict: ")), "")  # the merge driver's line
+    if clash:  # the driver's own door speaks of a tree that is gone by then
         raise Refuse("%s does not merge with origin/main (%s); door: close its pull request, git push origin --delete %s, run "
-                     "this command again" % (branch, why.splitlines()[0], branch))
-    got = take_all(root, tree, ids, want, name, session)
+                     "this command again" % (branch, clash, branch))
+    if why:  # no fault of the branch: it stays
+        raise Refuse("git merge: %s" % why)
+    got = take_all(root, tree, branch, ids, want, name, session)
     if not got:
         return got, False
     try:
@@ -1394,7 +1398,7 @@ def take_road(root, tree, branch, ids, want, name, session):
         if waits:
             must(tree, "push", "origin", "HEAD:refs/heads/" + branch)
     except Refuse as e:
-        raise Refuse("%s\nwritten in the list here, not on origin: %s. Mend the cause, run this command again" % (e, " ".join(got)))
+        raise Refuse("%s\nwritten in the list here, nothing pushed by this call: %s. Mend the cause, run this command again" % (e, " ".join(got)))
     return got, waits
 
 
```
