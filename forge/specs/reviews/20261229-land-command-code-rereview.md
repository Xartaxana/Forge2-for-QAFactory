# Re-review: the landing command after its fixes (L-709CWD)

Critic t-11615ZSB, 29.12.2026. Diff 3fbc1bf53..2382c16c1, read and run at 74221572a (the merge changed none of the code or test files of this diff).

forge/tools/journal.py (`nested_tree`): fit_with_fixes -- no unsaved work of another worktree is lost by either remover; it also holds a folder for a worktree that is no longer there (R1)
forge/tools/to_main.py: fit -- the review's patch as written, the nested question asked in `drop_tree`
forge/hooks/session_start.py: fit -- asks the same question before git is called, an unread list keeps the folder
forge/tests/test_to_main.py, forge/tests/test_hooks.py: fit_with_fixes -- two new behaviours have no row (R2)
forge/docs/session.md (not in the diff): fit_with_fixes -- the page of the start hook does not name the new reason to keep a folder (R3)
forge/docs/road.md, forge/COORDINATOR.md, forge/mechanisms.json: fit -- the sentences match the code; 425 lines counted
Blocks the merge: none. Fix before merge: R1, R2, R3; one ready diff below.

## The first review's findings

1. N1 closed: a worktree inside, also three folders deep, is kept with its file by both removers (run).
2. N2 closed: limit 1000, a full list is refused; row "a full list".
3. N3 closed: `other_drafts` is asked again in `merge`; my mutant without it is killed.
4. N4 closed: CLOSED after the merge call is told as such, never "nothing merged"; row in `test_the_state_decides`.
5. N5 closed: the branch's own task is named first; row "a commit after a join".
6. N6 closed: its own refusal; row "in main by another branch".
7. N7 closed in code: (a) with a row; (b) without one (R2).
8. N8 closed: the four rows are there, `landed-by:` included. The kills are the Lead's runs, not repeated.
9. N9 closed: three texts corrected.
10. N10 closed: my run of its five tests with ten of the hook: 54.67 s for all.

The start hook's removal asks the same question: yes, the same function, no second copy.

## Findings

**R1 (fix before merge, does not block). A worktree that is gone still holds the folder.** forge/tools/journal.py:350-358, `nested_tree`.
Input: a worktree was made inside, then its folder deleted by hand; git still lists it (`prunable`). Result: landing ends with exit 4 and "another worktree stands in it: <path>", though nothing stands there; the start hook prints the same at every start, and no door is named. Before this fix the folder was removed. The error is on the safe side. Fix: count only a worktree whose folder exists.

**R2 (fix before merge, does not block). Two new behaviours no row guards.** Both mutants survived (Probe).
- `nested_tree`: the list could not be read -> kept. Turned into "nothing inside", all rows stay green, and this is the answer that protects the work. No test names the sentence.
- `to_main.py:385`, `drop_remote`: the host removed the branch meanwhile (N7b). The neighbouring case, origin refuses the deletion, has no row either.

**R3 (fix before merge, does not block). `forge/docs/session.md`, "What the start changes on disk".** It lists what keeps a worktree: uncommitted or untracked files, or a lock. A worktree inside now keeps it too. The commit's `docs:` line names only road.md.

Note, no fix owed: the commit says to_main.py and session_start.py are "the two that remove a worktree". Two more do: `forge/hooks/git/pre-push:339` and `worklist.py:1474` (with force). Each removes only the temporary worktree it made itself, so N1 does not reach them.

## Standing questions

- Q1, Q2: fit; an unread list keeps the folder, the safe way. Q3: fit, local additions.
- Q4: see class completeness. Q5: R2; no duplicate row, the hook's "nested" and the landing's "inner" are two doors.
- Q6 DUPLICATION AND CONSISTENCY: none found: `nested_tree`, `worktree.*remove` over the repo; the helper reads through `worktree_blocks`, the one reader.
- Q7 CODE QUALITY: none found: read the changed functions; none over 60 lines.
- Q8: LF kept in to_main.py and journal.py. Q9: no ratchet row raised in the diff. Q10: n/a, forge tools; VARIETY: fit, unknown is kept and told.
- Q11: fit, code judges paths. Q12 one road: fit, no project name.
- otherwise: tried a list that cannot be read (kept, told) and a listed worktree with no folder (R1).
- Factory node lines: n/a, nothing under `factory/`.

class completeness: surface "is path B inside folder A". Walked, each on a real repository: plain, three deep, another letter case, 8.3 short name, through a junction, relative-path setting, a neighbour with the same beginning (`x` and `x-2`: not held), a gone folder (R1), list unread. In the case, short-name and junction worlds git itself lists the full real path. An ordinary clone in an ignored folder still goes: the first review's named residual, unchanged.

## Probe

`mutate_once.py`, three runs in my clone of 74221572a, controls green, tree clean after each:
- journal.py, the "worktrees were not read" return made `""`, test_sweep_keeps: `outcome: survived`
- to_main.py, `self.other_drafts()` taken out of `merge`, test_what_never_merges: `outcome: killed` (0 instead of 3, merged)
- to_main.py, the second look at origin after a failed deletion dropped, test_the_state_decides: `outcome: survived`; that no other row reaches it is by reading

replacement texts: R1, R2, R3 re-read; not re-read: none. Diff applied and run in a second clone: `11 passed`. R1 was run on every world of class completeness through `nested_tree`, and on nested, deep, relative, gone and only-ignored through both removers: only the gone folder changes its result. That the new rows kill the two survivors is traced, not run (three runs used).

## Trail

- Read: the first review, to_main.py whole; journal.py (git_rc to nested_tree); session_start.py (neighbours to take_sweep_lock); both test files in part; session.md in part; the diff without the archived report and review; ROLES.md, critic.
- The landed code against the review's two patches, line by line with a script: the test patch is identical; the code patch differs only in `inside` / `nested_tree`.
- Control: `15 passed, 445 deselected in 54.67s`.
- `grep -c .` of to_main.py: 425, as mechanisms.json says.
- Search for tests of "worktrees were not read" and `nested_tree`: none; positive control "another worktree stands": 2 hits.
- Not run: gh, push to a real host, ci.py, the ratchets. The worktree was not changed (`git status --porcelain` empty before and after).
- Scratch: `t-11615ZSB-1` in the shared scratchpad.

## The ready diff

`git apply --check` on 74221572a: applies.

```diff
diff --git a/forge/docs/session.md b/forge/docs/session.md
index 58819db48..d09955a51 100644
--- a/forge/docs/session.md
+++ b/forge/docs/session.md
@@ -51,3 +51,3 @@ The snapshot is named, and its contents are not printed. If no start text appear
 
-At a fresh start (not a resume, clear or compaction) in the main checkout, a linked worktree is removed, and its branch too unless git refuses to delete it, when its branch is `w/<task>`, the journal shows the task launched and then accepted or rejected, local `main` holds the branch's last commit, and git agrees to remove it without force. Uncommitted or untracked files, or a lock, keep it; ignored files are deleted with it. With a broken journal line it is kept. It can also stay until a later start, for example when this start runs out of its time.
+At a fresh start (not a resume, clear or compaction) in the main checkout, a linked worktree is removed, and its branch too unless git refuses to delete it, when its branch is `w/<task>`, the journal shows the task launched and then accepted or rejected, local `main` holds the branch's last commit, and git agrees to remove it without force. Uncommitted or untracked files, a lock, or another worktree in its folder keep it; ignored files are deleted with it. With a broken journal line it is kept. It can also stay until a later start, for example when this start runs out of its time.
 
diff --git a/forge/tests/test_hooks.py b/forge/tests/test_hooks.py
index 290bbe680..a5fca0a64 100644
--- a/forge/tests/test_hooks.py
+++ b/forge/tests/test_hooks.py
@@ -1547,3 +1547,4 @@ def test_sweep_removes_only_what_git_and_the_journal_agree_on(tmp_path):
     # L-50 (t-2134 N2 sibling): under status.showUntrackedFiles=no the ignored count still reads git's real list
-    root, wt, J, view = swtree(tmp_path, lambda r, w: (git(r, "config", "status.showUntrackedFiles", "no"), put(w + "/junk", "x")))
+    root, wt, J, view = swtree(tmp_path, lambda r, w: (git(r, "config", "status.showUntrackedFiles", "no"),
+        git(w, "worktree", "add", "-q", "--detach", "junk"), shutil.rmtree(w + "/junk"), put(w + "/junk", "x")))  # still in git's list, its folder gone
     out = sweep(root, view)
@@ -1574,2 +1575,5 @@ def test_sweep_edges(tmp_path, monkeypatch):
     put(root + "/logs/journal/s.jsonl", good)
+    with monkeypatch.context() as mp:
+        mp.setattr(J, "nested_tree", lambda r, p, t, real=J.nested_tree: real(r + "/absent", p, t))  # the second read of the list fails
+        assert "(w/done) -- the worktrees were not read: " in sweep(root, view) and os.path.isdir(wt)
     assert "-- changed since read: task open" in sweep(root, view, reread=lambda: ([], "ok", ["done"]))  # a dispatch in between
diff --git a/forge/tests/test_to_main.py b/forge/tests/test_to_main.py
index 1c09341e6..c5e05d48d 100644
--- a/forge/tests/test_to_main.py
+++ b/forge/tests/test_to_main.py
@@ -358 +358,13 @@ def test_what_is_left(w):
     assert (w.on_origin(w.branch) in ("", head), (w.tree / "inner" / "scratch.txt").exists()) == (False, True)
+
+    w.hooks.mkdir(exist_ok=True)
+    hook = w.hooks / "pre-push"
+    gone = "git --git-dir='%s' update-ref -d refs/heads/w/t-29;" % w.bare.as_posix()
+    for task, first, want in (("t-28", "", 4), ("t-29", gone, 0)):  # the deletion refused; the host was faster with it
+        w.story(task)
+        w.runs = [GREEN]
+        hook.write_text("#!/bin/sh\nread ref rest\n[ \"$ref\" != '(delete)' ] || { %s exit 1; }\n" % first, newline="\n")
+        hook.chmod(0o755)
+        code, out = w.run()
+        assert (code, "left: remote branch" in out, w.on_origin(w.branch) != "") == (want, want == 4, want == 4), out
+    hook.unlink()
diff --git a/forge/tools/journal.py b/forge/tools/journal.py
index 9c5805734..8c4748dd3 100644
--- a/forge/tools/journal.py
+++ b/forge/tools/journal.py
@@ -356,3 +356,4 @@ def nested_tree(root, path, timeout=30):
     top = os.path.join(os.path.normcase(path), "")
-    return next(("another worktree stands in it: " + b["worktree"] for b in blocks if os.path.normcase(b["worktree"]).startswith(top)), "")
+    return next(("another worktree stands in it: " + b["worktree"] for b in blocks
+                 if os.path.normcase(b["worktree"]).startswith(top) and os.path.isdir(b["worktree"])), "")
 
```
