# N5, `words.py promote` leaves, and the release step -- code review

task: t-11659ZSB, critic. Judged: `git diff 629ef4d96 2bce8aa93` (f4ffa1203 the builder's, 2bce8aa93 the Lead's), read whole against N5 and its ruling, and W-978ZSB.

## Verdict

promote leaves (f4ffa1203): fit_with_fixes -- the cut is clean and every door leads to green; one door breaks the file when taken literally on the last record (F1), one leftover parameter (F4).
release step (2bce8aa93): fit_with_fixes -- the push check takes the mark; the push check's own refusals and two shipped pages still ask for the person's words (F2); the sentence can be misread (F3).
overall: fit_with_fixes -- four fixes, none blocks the merge, all fix before merge.
failure_class: spec (F1 the door's text is the ruling's; F2 the places lie outside the commit's files; F3 the Lead's sentence), capability (F4)

## Findings

**F1. medium, `forge/tools/words.py:220` (`both_finding`). The door `remove the copy in forge/owner-words.yaml` breaks the registry when the record is the last one.** Surface: a hand edit of a file with one record per line, joined by commas. Run, in a clone of 2bce8aa93 with the real registries: W-975CWD, the last record, put in both files; its one line deleted; `words.py check` exit 2, `cannot judge: forge/owner-words.yaml:1036: broken syntax`. Until the comma before it goes, every reader of the registry refuses. `add` appends, so the last place is where a fresh record stands. The sibling door in the same module (`unseen_move`, the forge's file) already says `keeping the form of words.render`; with that form kept the same record ends green (exit 0, and exit 0 for `worklist.py check --base HEAD~1`). Neighbours walked: a superseded record (W-1) and one named in `rests_on` (W-188), both not last: the plain deletion is green. The ruling's text changes, so the Lead confirms it.

```diff
diff --git a/forge/tests/test_words.py b/forge/tests/test_words.py
index e07e978f7..f39729b4e 100644
--- a/forge/tests/test_words.py
+++ b/forge/tests/test_words.py
@@ -680,7 +680,7 @@ def test_merge3_of_a_moved_record(base, ours, theirs, others, more, ids, frag):
 def test_one_record_in_both_files_is_red_until_the_projects_copy_goes(tmp_path):  # expected from: the no-words-registry spec, N5 ruling
     root = two(tmp_path, [A, B], [A])
     code, out = run(root, "check")
-    both = "W-1 stands in both forge/owner-words.yaml and forge/forge-words.yaml (door: remove the copy in forge/owner-words.yaml)"
+    both = "W-1 stands in both forge/owner-words.yaml and forge/forge-words.yaml (door: remove the copy in forge/owner-words.yaml, keeping the form of words.render)"
     assert code == 1 and both in out, out
     assert words.id_cause(root, "W-1").startswith(words.both_text())
     assert words.id_cause(root, "W-9") == "not in forge/owner-words.yaml nor forge/forge-words.yaml"  # the file stands here
@@ -696,9 +696,9 @@ def shipped(i, **kw):
 
 
 BOTH_FILES = [  # (own, forge, home, files, exit, piece); expected from: N6 spec 4, row T5
-    ([A], [A], True, {}, 1, "(door: remove the copy in forge/owner-words.yaml)"),
+    ([A], [A], True, {}, 1, "(door: remove the copy in forge/owner-words.yaml, keeping the form of words.render)"),
     ([A2], [A], True, {}, 1, "two different records (door: the Lead decides"),
-    ([A], [A], False, {}, 1, "(door: remove the copy in forge/owner-words.yaml)"),
+    ([A], [A], False, {}, 1, "(door: remove the copy in forge/owner-words.yaml, keeping the form of words.render)"),
     ([], [], True, {"CLAUDE.md": "W-9"}, 1, "CLAUDE.md:1: W-9 no such record"),
     ([SUP2], [A], True, {}, 0, "0 citations"),
     ([dec(2)], [A], True, {}, 0, "0 citations"),
diff --git a/forge/tools/words.py b/forge/tools/words.py
index fc3a4b965..d4f75ea6a 100644
--- a/forge/tools/words.py
+++ b/forge/tools/words.py
@@ -217,7 +217,7 @@ def both_finding(rid, halves):
     """One id in both files: the text and its door."""
     if not same(by_id(halves.own)[rid], by_id(halves.forge)[rid]):
         return "%s %s, two different records (door: the Lead decides which record keeps the id)" % (rid, both_text())
-    return "%s %s (door: remove the copy in %s)" % (rid, both_text(), REG)
+    return "%s %s (door: remove the copy in %s, keeping the form of words.render)" % (rid, both_text(), REG)
 
 
 def id_cause(root, rid, kinds=("word",)):
```

**F2. medium, `forge/hooks/git/pre-push:38` and `:42`, `forge/docs/README.md:99`, `forge/docs/checks.md:36`. Other places still tell the coordinator to put the owner's words into a public commit (edge 6).** Input: a release commit pushed without the line, or with a malformed one. Output: `door: a push to a remote other than origin needs a line owner-word: «<words>» <YYYY-MM-DD> in the tip commit`, and for the tag `... a person's recorded word`. That is what a Lead reads at the moment of the push, and it says the opposite of step 3. The two pages say `«your words»` for the same commit, and they ship. `OWNER_LINE` stays as the form: `test_irreversible.py::test_pre_push_doors` holds it.

```diff
diff --git a/forge/docs/README.md b/forge/docs/README.md
index b0246ded1..cdef6f9f3 100644
--- a/forge/docs/README.md
+++ b/forge/docs/README.md
@@ -100,7 +100,8 @@ Code also asks for a line `owner-word: «your words» YYYY-MM-DD` in the pushed
 three cases: a tag whose name begins with `v`, with a digit or with `release`; a branch named `release` or one that
 begins with `release/` or `release-`; and anything pushed to another address than the `origin` in `forge/remote.json`. A release under
 another name, a tag `V1.0` for example, is not stopped, nor is the deletion of a tag or a branch. The check is that the
-line is there, not who typed it.
+line is there, not who typed it. Where the commit is public, a fixed mark may stand in place of your words:
+`owner-word: «go-ahead given» YYYY-MM-DD`.
 
 The token counts are apart from this: they go only to the private repository you name yourself
 ([token counts of several computers](spend-devices.md)).
diff --git a/forge/docs/checks.md b/forge/docs/checks.md
index c17e19e50..0e25a11be 100644
--- a/forge/docs/checks.md
+++ b/forge/docs/checks.md
@@ -33,7 +33,8 @@ The commit hook, the push hook and CI look for secrets by one table, the file th
 commit and the push. The push hook goes in this order and stops at the first refusal:
 
 1. `forge/remote.json` must be there; another remote than your `origin` needs a line
-   `owner-word: «your words» YYYY-MM-DD` in the pushed commit.
+   `owner-word: «your words» YYYY-MM-DD` in the pushed commit; where the commit is public, «go-ahead given» may stand
+   in place of your words.
 2. Branches and tags under `local/` stay on your machine, as does history reachable only from them or from
    `refs/original/`, where git keeps what a rewrite replaced. History with a root commit listed in `old_roots` of
    `forge/remote.json` is refused. A shallow clone,
diff --git a/forge/hooks/git/pre-push b/forge/hooks/git/pre-push
index a7c859d82..444ae6b4d 100755
--- a/forge/hooks/git/pre-push
+++ b/forge/hooks/git/pre-push
@@ -31,15 +31,16 @@ import secret_scan as ss  # noqa: E402
 from hio import io as HIO  # noqa: E402
 
 OWNER_LINE = "owner-word: «<words>» <YYYY-MM-DD>"  # the one form OWNER reads: every door and refusal shows it
+MARK = "; where the commit is public the words may be a fixed mark: «go-ahead given»"
 DOORS = {
     "line": "a pushed line is <local ref> <local sha> <remote ref> <remote sha>; a malformed line is refused whole",
     "remote": "forge/remote.json carries origin, measure_cleared (null until the owner answers) and old_roots ([] when none) (B8); "
               "the Lead writes it before the hooks are placed",
-    "other": "a push to a remote other than origin needs a line `%s` in the tip commit of each pushed ref" % OWNER_LINE,
+    "other": "a push to a remote other than origin needs a line `%s` in the tip commit of each pushed ref" % OWNER_LINE + MARK,
     "scan": "a secret in the pushed range leaves the history before the push; patterns change by a reviewed commit",
     **ss.KIND_DOORS,
     "clearance": "the folder of the key measure_root leaves the machine only after the owner clears it: measure_cleared in forge/remote.json is an owner-word line `" + OWNER_LINE + "` (F88), or a live W-<n> of kind word the Lead records in forge/owner-words.yaml",
-    "release": "a release push carries `%s` in the pushed commit, a person's recorded word" % OWNER_LINE,
+    "release": "a release push carries `%s` in the pushed commit, a person's recorded word" % OWNER_LINE + MARK,
     "ci": "ci.py is green before a push; fix the red job, then push",
     "history": "rebuild the reviewed commits on main without the local-only history (cherry-pick), then push that branch",
     "root": "rebuild the branch on main without that history (cherry-pick or export)",
```

**F3. low, `forge/forge-build.json:19`, step 3.** (a) `<YYYY-MM-DD>`, as it stands: taken literally the placeholder stays, and `owner_word` answers False for it (run). It stops with a door, so nothing wrong goes out. (b) The reason given, `the commit is public`, does not tell the two places apart: this repository is public too (`forge/remote.json` `visibility`; `gh repo view` printed PUBLIC). The difference the owner drew is releases.

```diff
diff --git a/forge/forge-build.json b/forge/forge-build.json
index 9925b1bcc..40f6a6c61 100644
--- a/forge/forge-build.json
+++ b/forge/forge-build.json
@@ -18,3 +18,3 @@
   "2. In a fresh clone of the release repository, its tags with it: build OUT --against CHECKOUT first, then in the clone `git rm -r -q .`, copy the content of the built folder in, `git add -A`, run the printed update-index line.",
-  "3. One commit: `forge <version>`, a line `owner-word: «go-ahead given» <YYYY-MM-DD>`, as it stands (the commit is public: the owner's own words stand in the release notes here and leave in no release), a line `digest: <64 hex>`. After the commit and before the tag, build OUT2 --against CHECKOUT from the same commit here: its three counts are 0 and no line says the checkout is dirty, else no tag and no push. Then the tag v<version>, then the push; each push to the release repository, and each tag, waits for the owner's word at that moment."]
+  "3. One commit: `forge <version>`, a line `owner-word: «go-ahead given» <YYYY-MM-DD>` with the day of the go-ahead and the mark unchanged (the owner's words go into no release: they stand in this repository's release notes), a line `digest: <64 hex>`. After the commit and before the tag, build OUT2 --against CHECKOUT from the same commit here: its three counts are 0 and no line says the checkout is dirty, else no tag and no push. Then the tag v<version>, then the push; each push to the release repository, and each tag, waits for the owner's word at that moment."]
 }
```

**F4. low, `forge/tools/words.py:995` (`write_registry`). The parameter `rel` has one value left.** Its second value was the removed command's (`write_move`); the one caller, line 1041, passes `REG`. The ruling: a parameter the command alone used goes with it. The report's edge 10 does not name it.

```diff
diff --git a/forge/tools/words.py b/forge/tools/words.py
index d4f75ea6a..4b8b376f0 100644
--- a/forge/tools/words.py
+++ b/forge/tools/words.py
@@ -992,9 +992,9 @@ def replace_file(path, raw):
             time.sleep(wait)
 
 
-def write_registry(root, rel, records):
-    """The one place a registry is rewritten."""
-    replace_file(os.path.join(root, rel), render(records).encode("utf-8"))
+def write_registry(root, records):
+    """The one write of `add`, into the project's registry."""
+    replace_file(os.path.join(root, REG), render(records).encode("utf-8"))
 
 
 def create_empty(root, rel=REG, text=None):
@@ -1038,7 +1038,7 @@ def append(root, rec, session, pre=()):
     if probs:
         print("refused: " + refusal_text(probs))
         return 2
-    write_registry(root, REG, records + [new])
+    write_registry(root, records + [new])
     print("added %s" % judged["id"])
     line = cards_line(root, judged)
     if line:
```

replacement texts: F1, F2, F3, F4 re-read; not re-read: none. Two of my first texts were wrong and are corrected: F3 said no release carries her words (three do, see Notes); F4's docstring said no code writes the forge's file (the merge driver does). Each patch alone passes `git apply --check` on 2bce8aa93; all four together: `test_words.py`, `test_pre_push_doors` and `test_forge_build.py::test_build`, 179 passed; with the first wording of F3 and F4 also `test_hooks.py -k "owner_word or door"`, 19 passed (it reads neither text), and `words.py check` exit clean of red lines. Inputs traced: F1 equal records at the home and in a project, two different records (unchanged); F2 `other`, `release`, `clearance` (unchanged); F4 `add` of a word and of a decision.

## Edges

1. Doors followable: yes, but for F1. Each was carried to its end in a scratch repository with the merge driver set; condition: one moved record, one added record, the driver keys of `driver_keys`:
   - a move replayed by rebase, and by cherry-pick: stops with the door; `git merge` instead exits 0, ids `[W-2] [W-1]`, no red line on a record, `worklist.py check --base` exit 0, `green`;
   - a broken forge file on their side: the merge stops, the file restored from git there, the merge exits 0, green;
   - a revert of a move after both files changed: stops; W-1 stands in the project's file, its line taken out of the forge's in form, both added, `revert --continue` exit 0, green;
   - `id_cause` sends to `resolve`, which prints the door (exit 1).
2. Nothing lost: `show` and `resolve` print the same before the double state and after the cut, for the superseded, the named and the last record. It holds by construction too: `joined` drops the project's equal copy before any reader sees it.
3. No reader of a removed name: `git grep -nw` over `*.py` and `*.json` prints 0 for `promote`, `write_move`, `move_problems`, `cited_ids`, `canonical_halves`, `named_ids`; `closure` 13 and `move` 83 are other words or functions, none reached through `words.` (control: `general_cites` 2, `refusal_text` 19). `promot`, any case, outside specs and archive: 5 lines: three history records in the registry and the work list, two lines of `COORDINATOR.md` with the word `promotion`. Pyflakes prints nothing on the three Python files.
4. Coverage: canonical form (`test_add_refusals`, `test_add_after_a_missing_line_feed`), linked worktree (`test_linked_worktree_refused`), merge in progress (`test_add_merge_gate`), an absent forge file (every `world` without one; BATTERY row 1 for `check`) are held for `add`. The closure, the named successor, the cut between two writes, `forge_home` false and the refusal on an absent forge file were the command's alone.
5. The moved tests: the old command and the hand move over one world (three records, one with Cyrillic, a backslash and quotes; one record in the forge's file) leave the same bytes in both files.
6. The mark: `owner_word` True for `«go-ahead given» 2026-12-29`; False for the bare placeholder, for no guillemets, for 2026-02-30. Other places: F2. Not faults: `COORDINATOR.md` (a go-ahead's commit text `names it`, no quote asked), `forge/remote.json` (in no release).

## Standing questions

- fit to the spec (Q1): every ruling line is carried out; F4 is the one remainder.
- silent points (Q2): none taken by the builder beyond the ruling.
- seams (Q3): cuts are local; `add`, `check`, `merge3` bodies untouched.
- class completeness: axes walked -- doors that name a command (`words.py <verb>` over code, hooks and pages: only `add`, `check`, `show`, `resolve` as commands), hand-edit doors (F1 and its sibling), places that ask for the owner-word line (F2: hook, two pages, the build data). `clearance` in the same hook also shows the form, for a value of `forge/remote.json`, no commit; it already offers a W-id.
- tests (Q5): fit -- both probes killed; three rows red before the code (the report); expected values trace to the ruling; no duplicate row; the branch's tests shrink. After its abort `test_replaying_a_move_stops_with_the_door` makes the move by hand, a way no door names now; it still judges equal moves on two sides, and `test_merge_of_a_move_with_an_add` holds the named way: no change asked.
- duplication and consistency (Q6): none found: grepped `both_text`, `keeping the form`, `owner-word: «`; the doubled form text in hook and pages existed before.
- code quality (Q7): F4; no new function, no nesting, no unread result.
- line ends (Q8): no added line carries a CR.
- ratchets (Q9): the diff touches no ratchet row.
- architecture and VARIETY (Q10): producer (`next`) and reader (`OWNER`) of the owner-word line agree, run both ways; an unknown value blocks nothing new. A broken data file no longer hides the finding: better than before.
- role judgment in code (Q11): none. One road (Q12): one door at the home and in a project now; no path under `factory/` is touched, so the factory's rows owe nothing.
- builder's `similar:` and `friction:`: hold against the diff. `docs: none`: holds for f4ffa1203; for 2bce8aa93 see F2.

## Notes for the Lead, no fix in this branch

- The three release commits already public (tags v1.0.0-alpha.1, v1.0.0, v1.1.0; read with `gh api`) carry the owner's words in their owner-word line. Taking them out means rewriting published history and moving tags: the owner's decision, not proposed here.
- The release built from 2bce8aa93 (191 files) was searched for guillemets, Cyrillic and `owner's word of`: no quotation of the owner found. Condition: a paraphrase or an English rendering is not seen by such a search.
- `forge/mechanisms.json`, row `forge/tools/words.py`, says `1042 nonblank lines of code now`; it was 1087 at 629ef4d96 and is 955 at 2bce8aa93. Stale before this diff.

## Probe

Runner `mutate_once.py --root <scratch clone of 2bce8aa93>`, status clean before; control: the same rows green in the worktree (28 passed of `test_words.py`, 14 passed of `test_worklist.py`).
- `lookup` returns 0 for an id in both files -> outcome: killed (`test_one_record_in_both_files_is_red_until_the_projects_copy_goes`, an assertion).
- the door names the forge's copy -> outcome: killed (`test_check_over_both_files`, 2 rows, assertions).

## Trail

- Read: the spec, sections 1, 5 to 8, 10, 11; the build report; `words.py` lines 100-250 and 780-1151; `worklist.py` `base_check`, `merge_losses`, `store_loss`, `driver`, `sides_of`; the changed tests with their neighbours; `pre-push` to line 165; `forge-build.json`, `remote.json`, `project.json`; both docs pages at the named lines; the Release sections; W-978ZSB.
- Runs: `forge_build.py build` into scratch, exit 0, 191 files, the new step printed; the by-hand door on the clone with the real registries (control before: `words.py check` exit 0, `worklist.py check --base HEAD~1` exit 0); the merge doors in a small world. Its first run was void: the board module was missing there, so the driver crashed; it was repeated with the module and only the second is used.
- `words.py promote W-3`: exit 2, `invalid choice: 'promote' (choose from check, show, resolve, add)`.
- Not run, by the dispatch: whole `test_worklist.py`, `test_forge_build.py`, `ci.py`. The CI run of a pull request was not read: none was named.
