# Review of the build: `worklist.py take` (t-11500ZSB)

Reviewed: b601dafea24bb34777c0a0ba905b72cfb2c4d543, branch w/t-11496ZSB, against `origin/main...b601dafea`.

## Verdict lines

- `worklist.py take`: blocker -- the command it prints to open the pull request always fails (finding 1); failure_class: spec (section 3.2 and 3.3 order `--fill`)
- `forge/CLOUD.md`: fit_with_fixes -- nobody is told to merge the pull request (finding 9)
- `forge/tests/test_worklist.py`: fit_with_fixes -- one mutant survived, the printed command was checked by its first words only
- Q1 fit to the spec: fit_with_fixes -- all of 3.1 to 3.4 is built; I1 does not hold for a name used twice (finding 3), "one line for each" does not hold (finding 6)
- Q2 silent points: fit -- `git add` before the commit, `records: none` kept in the page, both streams of git: each goes the safe way
- Q3 seams: fit -- additive; only `git()` changes for its old callers, see Class notes
- Q4 class completeness: fit -- axis 1 walked, see `class completeness`
- Q5 tests: fit_with_fixes -- 5 rows, each a behaviour of its own; 2 mutants killed, 1 survived; volume 139 test lines to 195 of code
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped `worktree add` and `def (must|need|git_or|run_git|git_out|git)\(` in forge and factory; `need` in hooks/git/pre-push is the same shape but a hook's own, with another refusal type and no trimming; the merge, lock, judges and trimmer are reused
- Q7 CODE QUALITY: fit -- no function over 60 lines, nesting at most 3; one lying comment (finding 4) and one wrong door (finding 5)
- Q8 hygiene: fit -- LF as before, no CR added
- Q9 ratchets: fit -- no baseline row touched; no pull request yet, so CRAP with coverage is judged by nobody so far; the builder's local run is the only carrier
- Q10 architecture: fit -- no second store, state or writer; VARIETY: a road the code does not know ends in a named refusal with nothing pushed
- Q11 judgment in code: fit -- whether the card has started stays with the starter
- Q12 one road: fit -- no language, project or case is named; `gh` is printed, never called
- otherwise: an id that is no id -> left out; no origin, offline -> refused before any write; branch that cannot merge -> refused with a door that leads nowhere (finding 7)

class completeness: axis 1, every caller of `worklist.git` and every page naming the take; neighbours: held file (here, in the tree), stale branch, freed record, closing note, red push, conflicting branch

## Findings

All are mended by the one patch at the end. Only 1 blocks the merge on its own; the rest are fixed in the same round.

1. **BLOCKS. forge/tools/worklist.py::take_lines.** The line `gh pr create --head <branch> --base main --fill` fails every time. `--fill` makes gh run `git log origin/main...<branch>`, which needs a local branch of that name; the take pushes from a detached temporary worktree and leaves only `origin/<branch>`. Measured with the installed gh 2.103.3, dry run in a throwaway repository with a remote-only branch: `could not compute title or body defaults: failed to run git: fatal: ambiguous argument`. The same dry run with `--title` and `--body` printed `Would have created a Pull Request`. Patch: title and body are printed, the ids in the body (a title has a length limit).
2. **::cloud_mark.** A note is read before the entry's state. `set L-69 --state dropped --reason x --note "cloud: n3"`, then `take L-69 --name n3` -> `records: L-69`, exit 0, and the dropped record is pushed for the cloud session. Patch: the state is read first.
3. **::take_road, ::take_all.** The landing can hold records the call does not name (I1). (a) Take L-10, close the pull request, delete the branch, free L-10, take L-63 under the same name: the deleted branch is rebuilt from the stale local ref and L-10 goes out `in_work`, held by nobody here. (b) Two calls under one name before landing: the second prints `records:` with its own id only, so the brief misses the first. Patch: the fetch prunes `cloud-take/*` alone (no other ref of the checkout), and a `note:` line names what else the branch holds. This changes one cell of the spec's table ("deleted on origin: built on again"): the Lead's to confirm.
4. **::take_all, save order.** With the tree's list held, the text says `nothing written, run it again` while the local list already has the take. Patch: the tree is saved first, so the text is true for either file.
5. **::cmd_take, the leftover line.** It says `git worktree remove --force it`. Run on the path it printed: `fatal: ... is not a working tree` (git drops its own entry even when a file is in use). Patch: delete the folder by hand, then `git worktree prune`.
6. **::take_all, `left out:`.** A record with two faults prints four lines, headed `2 problems in one call`. Patch: one line.
7. **::take_road, the merge.** When origin/main changed a record of the waiting branch, every later call under that name is refused, for any record, with the door `git merge --abort` in a tree that is gone. Patch: the refusal names the record and the road out (close the pull request, delete the branch, run again).
8. **::must and the refused push.** The person reads `FAIL lint` but not the finding: 2,728 of 2,741 lines are cut and the finding stands above the FAIL line; nor is it said that the record is already taken here. Patch: the 8 lines above the first FAIL line are kept, and a last line says `written in the list here, not on origin: <ids>. Mend the cause, run this command again`. Seen on a red `lint`: the line `'zipfile' imported but unused` is now shown.
9. **forge/CLOUD.md, Before the start, second bullet.** Read as a starter with nothing else: run, open, "while the pull request waits, do other work", run again. The old text's `all-green` condition is gone and no step merges, so a starter who may land waits for ever. "The printed lines go into the brief" also covers the `open it once` and `start:` lines. Patch: one sentence on the merge, and the two lines named.
10. **Test gap.** The mutant that drops the `take-over` stop in `cloud_mark` survived. Patch: one record in `test_take_leaves_out`, taken over and then free for another name.

## The ten edges

1. Whole road, hooks on, own bare origin: take 2 min 37 s; again before landing 24 s, same tip; landed by hand, again: `start: ready`, 18 s; the list committed, origin/main merged with exit 0, one `cloud:` entry. The branch differs from main in the list alone, in the two named records alone.
2. Refused push: the remote step's refusal is shown whole with its door; a red CI row is not (finding 8). The repeat went on in both cases with no second note.
3. Linked worktree: refused, naming the main checkout, after 22 s; offline and no origin: `git fetch: fatal ...`, 1 s. In all three nothing is written and no worktree is left. No test is owed: the refusals are `locked`'s and git's.
4. Held here: refused, list and origin unchanged. Held in the tree: finding 4.
5. Written nowhere: holds, by bytes and by branch. One line for each: finding 6.
6. Two sessions, one name: one branch with both records, by design; see finding 3 (b). Two names, one record: left out, for the same session and for another.
7. Local list saved, push refused: the mark in the local list guards the record from other sessions here; the repeat finds it and pushes. Tree's save refused: finding 4.
8. `git()`: the callers that show or parse `why` are git_list, cmd_check (`splitlines()[0]` of `cat-file -e`), merge_losses, newest_tag, take. Their git commands write nothing to stdout when they fail, so the first line stays the same. landing.py reads `words_at`, which passes on the same text. Not tried: a `git show` that dies half way.
9. Finding 9. The repair for a forgotten merge was run as written, for a record on both sides and for a new one (`clash`): both end in `done`. The four `rule-to-code` lines are true of the code; that the ids are written into the brief by hand stays in the page.
10. What can go, weakest first: `unread_paths` with its note (9 lines; it informs, it refuses nothing); then `put`, if the two lists were kept as dicts. The other lines carry behaviour. In tests nothing goes: the row marked "cut first" (`test_take_after_main_moved`) is the only one that kills the mutant without the merge, and the branch is inside the volume rule. The estimate of 95 left out the help, docstrings and refusals.

## Probes

Through `mutate_once.py --root`, each in a clean scratch clone of the reviewed head; control run green in each.

- `take_problem`, the other session's hold ignored -> `test_take_leaves_out`: outcome: killed
- `cloud_mark`, the `take-over` stop dropped -> `test_take_back`: outcome: survived; no other take row holds a taken-over record (finding 10)
- `take_road`, the merge of origin/main dropped -> `test_take_after_main_moved`: outcome: killed

The patch's new rows were run green; no mutant was run against them (three runs are spent).

## Spot-checks

- Builder's `similar:` holds: `worktree add` in code stands in worklist.py and pre-push alone (the same grep hits both, the positive control).
- Builder's `friction:` is honest: "not measured"; measured now, edge 1.
- "No run against an origin with the hooks on": done here, with `forge/remote.json` of the scratch main pointed at the bare folder, since pre-push refuses another remote.
- Volume with the patch, by `git diff --numstat`: 151 test lines to 212 of code.

replacement texts: 1 to 10 re-read and run. Traced: a good record, a repeat, a landed one, a taken-over one, a dropped one, a freed one, a held file, a red push, a conflicting branch, `--back`. The first wording of the page's new sentence turned `rule-cuts` red; the one below leaves it at `4 fragments, 4 covered`. not re-read: none

## Not done

- The title and body form was tried as a dry run, not as a real pull request.
- The 1,800 s limit and a `git show` cut half way were not tried.
- CRAP with coverage: CI only.

## Trail

Read: the spec, the build report, the diff whole; worklist.py (stores, lock, set, take, check, merge), pre-push, ci.py::branch_base, words.py::replace_file, trim.py, CLOUD.md, COORDINATOR.md (Parallel writers), gh's `create.go` and `client.go` at v2.103.3.

Runs, all in scratch clones:

- take tests on the reviewed head: `6 passed, 351 deselected in 90.52s`
- take tests on the patch, after its last change of code, two parts side by side: `2 passed`, `3 passed`
- `ci.py` on the patch, FORGE_CI_LOCAL=1: `failed: rule-cuts` alone; the page was then reworded and `rule_cuts.py` run again: `cuts: 4 fragments, 0 ids gone, 4 covered`
- `git apply --check` of the patch in the reviewed worktree: applies; the worktree is unchanged

## The patch

Applies on b601dafea. Save the block between the fences as a file, then `git apply <file>`.

```diff
diff --git a/forge/CLOUD.md b/forge/CLOUD.md
index 2daf0dc66..c5b09d409 100644
--- a/forge/CLOUD.md
+++ b/forge/CLOUD.md
@@ -4,7 +4,7 @@ Read by the Lead or the Architect of a cloud session after `forge/BOOT.md`, when
 
 ## Before the start
 - For Lead-class work name the Lead's model in the start call. When the call answers that the model was ignored, tell the owner at once, in one line: start the card with the Lead's model picked. Whoever made the call reads the model from the session's first events before the track goes on; when that session has ended, the cloud session's own first message says it (Role and acceptance). (detector: `budget.py` says it at the session's first tool calls when the brief holds `role: lead` and the model is the Architect's; no other wrong model) (case: the decision lists of three pull requests each say their cloud session, started for a Lead's track, ran on the Architect's model)
-- A cloud session sees only the work list that stood on `origin/main` before its clone. So before the start call or the card, the starter runs `python -B forge/tools/worklist.py take <ids> --name "<name of the session or card>"` in the main checkout, and opens the pull request by the printed command. It holds the named records alone, on origin/main's own list (an exception to COORDINATOR, Parallel writers (4)). A record it leaves out leaves the brief. No start call and no card before its last line says `start: ready`: while the pull request waits, do other work, then run the same command again. A session that does not land `main` asks the session that does. The printed lines go into the brief as they are, with a line of its own, `role: lead` or `role: architect`; with no records, write `records: none` and the role line by hand. The call takes two to three minutes: run it in the background. At `start: ready`, commit the list and merge `origin/main` at once. Forgotten, and the cloud branch has landed (`changed on both sides`, or `clash`): with the list committed, `git merge --abort`, `git merge <the merge commit of the take's pull request>`, `git merge origin/main`. After the landing nobody on the owner's computer changes these records until the cloud branch has landed, and the starter does not free them: a state or a `note_ru` changed on both sides stops the stores' merge. (discipline; detector: the cloud session's check, First command; none for a brief with no name) (case: 27.12.2026: a card proposed at night for two records was started after a local Lead had taken both; the cloud Lead used about [private] tokens and its plan critic [private], by its retro, before the clash was seen; the same day: `state: changed on both sides`)
+- A cloud session sees only the work list that stood on `origin/main` before its clone. So before the start call or the card, the starter runs `python -B forge/tools/worklist.py take <ids> --name "<name of the session or card>"` in the main checkout, and opens the pull request by the printed command, there too. It holds the named records alone, on origin/main's own list (an exception to COORDINATOR, Parallel writers (4)). A record it leaves out leaves the brief. No start call and no card before its last line says `start: ready`: while the pull request waits, do other work, then run the same command again. A session that does not land `main` asks the session that does. The pull request is merged by a merge commit, once its `all-green` check has passed. The printed lines go into the brief as they are (`name:` and `records:`), with a line of its own, `role: lead` or `role: architect`; with no records, write `records: none` and the role line by hand. The call takes two to three minutes: run it in the background. At `start: ready`, commit the list and merge `origin/main` at once. Forgotten, and the cloud branch has landed (`changed on both sides`, or `clash`): with the list committed, `git merge --abort`, `git merge <the merge commit of the take's pull request>`, `git merge origin/main`. After the landing nobody on the owner's computer changes these records until the cloud branch has landed, and the starter does not free them: a state or a `note_ru` changed on both sides stops the stores' merge. (discipline; detector: the cloud session's check, First command; none for a brief with no name) (case: 27.12.2026: a card proposed at night for two records was started after a local Lead had taken both; the cloud Lead used about [private] tokens and its plan critic [private], by its retro, before the clash was seen; the same day: `state: changed on both sides`)
 - A record whose history holds a `cloud: <name>` note belongs to that cloud session, also when its starter has ended (Parallel writers (6) does not free it) and also for the starter itself, whom code does not refuse. The refusal does not print the note: read it with `worklist.py show <id>`. Take the record back only when the card is known not started, or the session has stopped: another session by `set <id> --take-over --reason "taken back from cloud: <name>"`, and it lands that before any work; the holder itself by `worklist.py take <id> --name "<name>" --back`, and once that has landed and is merged here it works on the record or frees it by `set <id> --state open` (freed before that merge, the landed `in_work` silently wins). Have the card withdrawn if its proposer still runs. Not known: ask the starter or the owner, and do other work meanwhile. A cloud session starts and proposes no other session: it names the work in its pull request. (discipline; no detector)
 - The app refused a cloud start while the owner worked over Remote Control (27.12.2026: it "can't be started that way yet"), and any start in a turn that another session's note or a background event began (25.12.2026). What the night's plan needs in the cloud is therefore started in a turn the owner wrote on the owner's computer, with its take (above) already on `origin/main`: a turn begun by the landing's own notification would be refused the same way. When a start is refused, take its records back (above) and give the work to a session already running or to subagents. A card is a start only when the owner is there to click it. (case: W-811CWD, a card left while the owner slept)
 
diff --git a/forge/tests/test_worklist.py b/forge/tests/test_worklist.py
index 322fb83a0..415ce6021 100644
--- a/forge/tests/test_worklist.py
+++ b/forge/tests/test_worklist.py
@@ -2020,7 +2020,8 @@ def test_take_story(taking, tmp_path, capsys):  # edges 1, 2, 4, 5, 8
     code, out = take(taking, capsys, both, new, name=name)
     branch = branch_of(far)
     assert code == 0 and out[:2] == ["name: " + name, "records: %s %s" % (both, new)]
-    assert out[-2].startswith("open it once: gh pr create --head cloud-take/") and out[-1].startswith("start: not yet -- ")
+    assert out[-2] == 'open it once: gh pr create --head %s --base main --title "Take records for a cloud session" --body "%s %s"' % (
+        branch[len("refs/heads/"):], both, new) and out[-1].startswith("start: not yet -- ")
     assert sh(far, "diff", "--name-only", "main", branch).stdout.split() == ["forge/worklist.yaml"]
     main, there = records_at(far, "main"), records_at(far, branch)
     assert {i for i in there if there[i] != main.get(i)} == {both, new} and neighbour not in there
@@ -2038,6 +2039,8 @@ def test_take_leaves_out(taking, tmp_path, capsys):  # edge 1 and the table of s
     held = added(taking, "held", "--state", "held", "--probe-action", "ждём", "--probe-who", "lead")
     theirs, cloudy, far_done = added(taking, "theirs"), added(taking, "cloudy", "--state", "in_work", "--note", "cloud: other"), added(taking)
     assert put(taking, "set", theirs, "--state", "in_work", "--note", "cloud: " + "n" * 100, s="sb") == 0  # one name, two sessions
+    over = added(taking, "taken over", "--state", "in_work", "--note", "cloud: other")  # a take-over ends the mark: free for another name
+    assert [put(taking, "set", over, "--take-over", "--reason", "r", s=s) for s in ("sb", "sa")] == [0, 0]
     sh(taking, "commit", "-qam", "states"), sh(taking, "push", "-q", "origin", "main")
     assert put(taking, "set", far_done, "--state", "done", "--commit", "abc1234") == 0
     sh(taking, "commit", "-qam", "done on origin only"), sh(taking, "push", "-q", "origin", "main"), sh(taking, "reset", "-q", "--hard", "HEAD~1")
@@ -2051,13 +2054,15 @@ def test_take_leaves_out(taking, tmp_path, capsys):  # edge 1 and the table of s
     wl.find(data, sourced)["source"] = "session:" + lacked
     wl.save(str(taking), data)
     bad[sourced] = "names %s, which is not on origin/main" % lacked
+    closed = added(taking, "a closing note that reads as the mark", "--state", "dropped", "--reason", "x", "--note", "cloud: " + "n" * 100)
+    bad[closed] = "state dropped"
     before = open(store, "rb").read()
     code, out = take(taking, capsys, *bad, name="n" * 100)
     assert (code, out[-1], open(store, "rb").read(), branch_of(far)) == (2, "nothing taken", before, "")
     assert [(rid, why in line) for (rid, why), line in zip(bad.items(), out)] == [(rid, True) for rid in bad], out
     assert [take(taking, capsys, good, name=name)[0] for name in ("", "n" * 101)] == [2, 2]
-    code, out = take(taking, capsys, good, *bad, name="n" * 100)
-    assert code == 0 and "records: " + good in out and sorted(records_at(far, branch_of(far))) == sorted(records_at(far, "main"))
+    code, out = take(taking, capsys, good, over, *bad, name="n" * 100)
+    assert code == 0 and "records: %s %s" % (good, over) in out and sorted(records_at(far, branch_of(far))) == sorted(records_at(far, "main"))
 
 
 def test_take_merges_back(taking, tmp_path, capsys):  # section 1: landed and merged here first, the cloud's later changes win
@@ -2087,6 +2092,13 @@ def test_take_after_main_moved(taking, tmp_path, capsys):  # edge 10: merged in,
     branch = branch_of(far)
     assert other in records_at(far, branch) and notes_of(records_at(far, branch)[x]) == ["cloud: night"]
     assert sh(far, "merge-base", "--is-ancestor", tip, branch, ok=False).returncode == 0
+    # the card withdrawn, the name used again: what the waiting branch still holds is named, a deleted branch is not built on
+    y = [added(taking), added(taking)][1]  # the first id is the one the other clone gave
+    assert put(taking, "set", x, "--state", "open") == 0
+    assert take(taking, capsys, y)[1][0].startswith("note: the branch also holds %s," % x)
+    sh(far, "update-ref", "-d", branch)
+    main = records_at(far, "main")
+    assert take(taking, capsys, y)[0] == 0 and [i for i, r in records_at(far, branch).items() if r != main.get(i)] == [y]
 
 
 def test_take_back(taking, tmp_path, capsys):  # edge 12
diff --git a/forge/tools/worklist.py b/forge/tools/worklist.py
index f1f3f9116..1b1a4a572 100644
--- a/forge/tools/worklist.py
+++ b/forge/tools/worklist.py
@@ -75,6 +75,7 @@ KEY_TEXT = "key %r: 1-60 characters, no space, comma or control character"
 # carried names bytes now at forge/archive/20261209-board-plan.json (git mv, phase 4; import L-219HOU)
 CARRIED_RE = re.compile(r"forge/board/plan\.json@[0-9a-f]{7,40}")
 CLOUD, BACK = "cloud: ", "taken back from cloud: "  # the notes `take` writes; a hand `set --note` reads the same
+TITLES = {CLOUD: "Take records for a cloud session", BACK: "Take back records from a cloud session"}  # of its commit and pull request
 RUSSIAN_RE = re.compile("[а-яё]", re.I)  # what the owner reads on the board holds some
 WHENS, OPT_STR, OPT_MAX = ("now", "later", "decision"), ("pro", "con", "recommendation", "commentPrompt"), 10
 Q_KEYS = ("text", "context", "when", "related", "options", "resolved")
@@ -1244,10 +1245,10 @@ def cloud_mark(rec):
         if "field" in h:
             continue
         note = h.get("note") or ""
+        if note.startswith("take-over") or h.get("to") != "in_work":  # a closing note that reads as the mark is no take
+            break
         if note.startswith((CLOUD, BACK)):
             return note
-        if note.startswith("take-over") or h.get("to") != "in_work":
-            break
     return ""
 
 
@@ -1336,22 +1337,27 @@ def take_all(root, tree, ids, want, name, session):
         local = writable(root)[1]
         rows, far = writable(tree)
         was, why = git_list(root, branch_base(DEFAULT_REF, root=root))
-        if why:
-            raise Refuse(why)
+        main, why2 = git_list(tree, DEFAULT_REF)
+        if why or why2:
+            raise Refuse(why or why2)
         ts, got = now_ts(), []
         for rid in dict.fromkeys(ids):
             try:
                 mine, landing = take_one(rid, local["records"], far["records"], (was or {}).get("records", []), rows, tree,
                                          want, name, session, ts)
             except Refuse as e:
-                print("left out: %s: %s" % (rid, e))
+                print("left out: %s: %s" % (rid, "; ".join(e.problems)))  # one line for each
                 continue
             put(local["records"], mine)
             put(far["records"], landing)
             got.append(rid)
         if got:
-            save(root, local)  # first: a held file then refuses with nothing written anywhere
-            save(tree, far)
+            save(tree, far)  # first: whichever file is held, nothing is written here
+            save(root, local)
+            landed = (main or {}).get("records", [])
+            more = [r["id"] for r in far["records"] if r["id"] not in got and r not in landed]
+            if more:
+                print("note: the branch also holds %s, taken under this name before: add them to the brief, or take them back" % " ".join(more))
         return got
     return locked(root, run)
 
@@ -1360,32 +1366,43 @@ def must(root, *args):
     """git's stripped output, or a refusal; the long limit is for a push, whose hooks run the checks."""
     out, why = git(root, *args, timeout=1800)
     if why:
-        raise Refuse("git %s: %s" % (args[0], "\n".join(trim.trim_lines(why.splitlines(), last=12, keep=("^red:", "^FAIL")))))
+        lines = why.splitlines()
+        red = next((i for i, line in enumerate(lines) if line.startswith("FAIL ")), 0)  # ci.py says a job's findings above it
+        raise Refuse("git %s: %s" % (args[0], "\n".join(
+            lines[max(0, red - 8):red] + trim.trim_lines(lines[red:], last=12, keep=("^red:", "^FAIL")))))
     return out.decode("utf-8", "replace").strip()
 
 
 def take_road(root, tree, branch, ids, want, name, session):
     """(taken ids, True while the branch waits to land); the tree is the temporary worktree this call makes."""
-    must(root, "fetch", "origin")
+    # --prune, over these two alone: a branch deleted on origin is not built on again
+    must(root, "fetch", "--prune", "origin", *("+refs/heads/%s:refs/remotes/origin/%s" % (b, b) for b in ("main", "cloud-take/*")))
     ref = "refs/remotes/origin/" + branch
     must(root, "worktree", "add", "--detach", tree, DEFAULT_REF if git(root, "rev-parse", "--verify", "-q", ref)[1] else ref)
-    must(tree, "merge", "--no-edit", DEFAULT_REF)
+    why = git(tree, "merge", "--no-edit", DEFAULT_REF, timeout=1800)[1]
+    if why:  # the driver's own door speaks of a tree that is gone by then
+        raise Refuse("%s does not merge with origin/main (%s); door: close its pull request, git push origin --delete %s, run "
+                     "this command again" % (branch, why.splitlines()[0], branch))
     got = take_all(root, tree, ids, want, name, session)
     if not got:
         return got, False
-    must(tree, "add", "--", LIST)  # a list origin never held is untracked there
-    if must(tree, "status", "--porcelain", "--", LIST):
-        title = "Take back records from a cloud session" if want.startswith(BACK) else "Take records for a cloud session"
-        must(tree, "commit", "-m", "%s: %s" % (title, " ".join(got)), "--", LIST)
-    waits = bool(must(tree, "diff", "--name-only", DEFAULT_REF, "HEAD"))
-    if waits:
-        must(tree, "push", "origin", "HEAD:refs/heads/" + branch)
+    try:
+        must(tree, "add", "--", LIST)  # a list origin never held is untracked there
+        if must(tree, "status", "--porcelain", "--", LIST):
+            must(tree, "commit", "-m", "%s: %s" % (TITLES[BACK if want.startswith(BACK) else CLOUD], " ".join(got)), "--", LIST)
+        waits = bool(must(tree, "diff", "--name-only", DEFAULT_REF, "HEAD"))
+        if waits:
+            must(tree, "push", "origin", "HEAD:refs/heads/" + branch)
+    except Refuse as e:
+        raise Refuse("%s\nwritten in the list here, not on origin: %s. Mend the cause, run this command again" % (e, " ".join(got)))
     return got, waits
 
 
 def take_lines(name, got, branch, waits, back):
     """What `take` prints at its end."""
-    opens = "open it once: gh pr create --head %s --base main --fill" % branch
+    # no --fill: gh reads the commits of a LOCAL branch of that name, and there is none
+    opens = 'open it once: gh pr create --head %s --base main --title "%s" --body "%s"' % (
+        branch, TITLES[BACK if back else CLOUD], " ".join(got))
     if back:
         return ["back: waits in %s" % branch, opens] if waits else ["back: on origin/main"]
     head = ["name: %s" % name, "records: %s" % " ".join(got)]
@@ -1408,7 +1425,7 @@ def cmd_take(root, a):
         finally:
             why = git(root, "worktree", "remove", "--force", tree, timeout=1800)[1]  # our own; a whole checkout is slow to remove
             if why and os.path.exists(tree):
-                print("the temporary worktree is left at %s: git worktree remove --force it" % tree)
+                print("a file in the temporary worktree %s is in use: delete that folder by hand, then git worktree prune" % tree)
     print("\n".join(take_lines(name, got, branch, waits, a.back) if got else ["nothing taken"]))
     return 0 if got else 2
 
```
