# Plan review t-10958HJZ: landing.py, a merge that kept one side (L-513LOQ), at 431c4d0e

plan as a whole: blocker -- the clearing rule (rule 3) turns real reverts green, shown on recorded merge 92dea137; failure_class: spec
premise, the numbers: fit -- both runs reproduce exactly (513/0/0; 783/36 in 3/0)
premise, the reading of a9273847: fit_with_fixes -- the one merge "invisible today" was a deliberate, correct keep, not a loss (F3)
rule 1, the automatic merge: fit_with_fixes -- unrelated histories have no way out; exit 1 can come without a tree id; local config moves the verdict (F4)
rule 2, the kept path: fit_with_fixes -- right on a9273847 by hand; mode-only drops and renamed conflicts are decided wrong or described wrong (F5, F6)
rule 3, clearing by a later commit: blocker -- F1, F2
rule 3, the driver skip: fit_with_fixes -- silent, names the wrong command, does not say whose attributes are read (F7)
rule 4 and 5, the texts: fit_with_fixes -- the count and the door leave guesses (F3, F9)
octopus: fit_with_fixes -- an unknown passes, though the pairwise judgment is cheap (F8)
test rows: fit_with_fixes -- no row would catch F1 or F2 (F10)
ONE ROAD: fit -- no language, project or host branch; the skip is keyed on a git attribute, not on store names
DUPLICATION AND CONSISTENCY: fit_with_fixes -- none found for the kept-side judgment (grep `merge-tree` and `landing.py` over forge/, measure/); measure.py is a one-off; the `forge/mechanisms.json` row is missed (F9)
CODE QUALITY: fit -- no code yet; `judge()` must not absorb the new body, see F9
VARIETY: fit_with_fixes -- unrelated histories stop every later run of the branch (F4)
otherwise: fit_with_fixes -- tried: main's later commit (F1), own unrelated commit (F2), unrelated histories (F4), renamed directory (F6), unknown driver (F7), octopus with `-s ours` (F8)

## Findings

**F1. Blocks. Rule 3, `X..head` includes main's own later commits: wrong green.** `X..head` means "reachable from head, not from X", so commits that arrive through a later merge of main count as "the person's own commit".
- Scratch repo: main edits line 5 of `k`; b merges with `-s ours` (X); main edits line 50 of `k`; b merges main normally (Y). At head, line 5's edit is gone and line 50's is there. `X..b` lists main's commit `m2` for `k`: cleared, green. `--ancestry-path X..b` lists nothing: red.
- History: with head `origin/ccr-31bbe3ed-ng613n`, 13 of the 17 paths of 92dea137 are cleared, all by commits that do not descend from it; 12 of the 13 still hold the kept blob at head. Over the branch the spec names 19 paths instead of 27. The 8 missed include `factory/cmd/factory/main.go` and `factory/tools/journal/tickets.go`.

**F2. Blocks. Rule 3, any later edit of the file clears it: wrong green.** Same scratch repo: a commit on b changes line 30 of `k` for another reason. The path is cleared and line 5's edit is still gone. In history, `adapter.go`, kept at a9273847, is cleared on `origin/w/dash-int` by 94fc6083, a review-fix commit that says nothing of the keep. It contradicts the spec's own "in doubt the check is red".

Alternatives weighed (the choice is the Lead's):
- (a) Descendants only: fixes F1, leaves F2.
- (b) Clear only when the dropped edits are back: exact, but leaves a deliberate keep no door.
- (c) Descendants, and either the content is back or the commit declares the path: closes both, and gives F3 a true one-commit door. Proposed.

Replacement for rule 3, first half: "A kept path is CLEARED when some non-merge commit C that descends from X (`git log --no-merges --ancestry-path X..head`) either (i) has at the path the same entry as A (absent equals absent): the edits are back; or (ii) has in its message a line `kept: <path>`, the whole path: the keep, or a restore mixed with newer edits, is declared. A commit that merely changes the path does not clear it, nor does a commit that came in through a later merge."

**F3. Fix before merge. The premise's reading and the stated cost.** a9273847 merged `fa0ae5b7`, main's "Park dashboard N1 on w/dash-int: revert merge 0b6e9497 until its first caller (N2) lands", into the very branch developing that dashboard. The preceding merge 4d89d9a5 took `fa0ae5b7^`, so the keep was deliberate and right: `shape.jsonl` in origin/main today is the kept blob adb65525. The measured yield is therefore:
- 0 merges that are green today and wrong;
- 1 merge that would become red and was right;
- 32 additional file names on two merges that are already red.

The check can still pay: restoring only the lost paths would turn today's check green with those 32 files reverted. The Lead decides on these numbers.
- Replace "one (a9273847, 4 files) loses none and is green today" with: "one (a9273847, 4 files) loses none, is green today, and was a deliberate keep (main's parking revert declined by the branch it parked): the measured false-red cost is 1 merge of 783. The gain is the 32 kept files that today's red on 514b3e85 and 92dea137 does not name." Correct the "Answer" of result.md the same way.
- "This is the cost: one commit" is false under the spec's rule. The wanted text is already in place, so a person makes a dummy edit or two commits. With F2 (ii) it is true: `git commit --allow-empty` with `kept:` lines.

**F4. Fix before merge. Rule 1, exits.**
- Unrelated histories: git exits 128, "refusing to merge unrelated histories" (reproduced). One such merge in the span gives exit 2 on every run, and no later commit helps. With `--allow-unrelated-histories` the same call exits 0.
- An object git cannot take as a commit gives **exit 1 with no tree id** (reproduced with a tree id as the argument), so "1 = conflicts" is not safe by itself.
- `merge.directoryRenames` changes the result (reproduced: conflict by default, clean with `false`), so a laptop and CI can disagree.

Replacement: "`git -c merge.renames=true -c merge.directoryRenames=conflict merge-tree --write-tree --allow-unrelated-histories --name-only -z --no-messages P1 P2`. Exit 0 or 1 counts only when the last line of the first field is a full object id; anything else is `cannot judge`, exit 2."

**F5. Fix before merge. Mode-only drops are declared "not this class".** Main runs `chmod +x tool.sh`; an ours merge keeps 100644. Main's edit vanishes silently, which is the named failure, and `ls-tree` already prints the mode. Replacement: "Entries are compared as (mode, object id); a dropped mode change is a kept side like any other."

**F6. Fix before merge (text). "A conflict resolved wholly to one side: green" is untrue under renames.** b renames directory `a/` to `z/`; main adds `a/new`. Git reports a conflict and lists only `z/new`; A has no `a/new`. A person who resolves by keeping `a/new` gets a red. The same happens when b renames `k` to `n` with a clashing edit: only `n` is listed, and keeping `k` is red. The side is acceptable; the claim is not. Add: "Exception: git lists a conflict under the new name of a renamed path; a resolution that keeps the old name is red and is declared by the door."

**F7. Fix before merge. The driver skip.** Skipping is reasonable (result.md's driver-on row: two false reds; read, not re-run). But:
- The claim "checked by `worklist.py check` and `words.py check`" is wrong. `words.py check` takes no base and sees no merge. The checks that do are in `worklist.py check --base`: `merge_losses` for both stores, but **ids only**, and `base_problems` for worklist history and owner values. A changed owner-words record reverted by an ours merge is seen by nothing.
- The attribute is read from the checked-out tree, not from head (reproduced: `unspecified` from the worktree, `mydriver` with `--source=b`).
- Any other driver name exempts a file with no tool behind it, silently.

Replacement: "Attributes are read at head: `git check-attr -z --stdin --source=<head> merge`; a failure is exit 2. Each skipped kept path prints `landing: note, <path> kept one side at merge <sha8>, not judged here: merge driver <name>`, exit unchanged. The two stores' own gate is `worklist.py check --base` (ids of both, history of the work-list); a reverted change inside an owner-words record is not covered." `--source` needs a git newer than `--write-tree` does (estimate, not verified: 2.40); state that floor.

**F8. Fix before merge. Octopus passes unjudged.** `git merge -s ours m1 m2` drops everything with exit 0 and a note, an unknown that passes. Rules 1-2 applied to every pair of parents need no new idea; on all 4 octopus merges in history they give 0 kept paths, so no noise. Replacement: "A merge with more than two parents is judged pair by pair with rules 1 and 2; the row names the kept parent by number." Test row 8 then expects exit 1 for an octopus with `-s ours`.

**F9. Fix before merge. What a weaker coder would guess.**
- A path kept at two merges: one row or two? Say: "one row per path, naming the oldest uncleared merge; n counts paths; a clearing commit must descend from every merge that kept the path."
- Where the code lives: `judge()` "keeps returning" two lists, yet the merge-base is computed inside it. Say: "a new function `kept(root, mb, head)`; `judge()` returns it as a third item (its only caller is `main()`)."
- "One file of code and its test" omits the `forge/mechanisms.json` row of landing.py, whose `protects` text lists the present two judgments, and the module docstring. Add both.
- Door text to match F2: "bring the dropped edits back and commit; if the keep was meant, or newer edits are mixed in, add a commit after the merge (it may be empty) with a line `kept: <path>` for each path."

**F10. Fix before merge. Test rows.** Row 2 as written pins the defect of F2. Replace it with: "2a. after X, main edits `k.txt` again and b merges main cleanly: exit 1. 2b. a later commit on b changes another line of `k.txt`: exit 1. 2c. an empty commit with `kept: k.txt`: exit 0. 2d. a commit restoring git's own result: exit 0." Row 5 must run with a branch other than `b` checked out, else it cannot tell head's attributes from the worktree's. Build all rows as branches of one module world. If the budget cuts, drop row 7 first, then row 4.

## Seam and class notes

class completeness: surface = "which commits and entries count as evidence about a kept path". Walked: commit origin (main's, sibling branch, descendant), commit intent, entry kind (blob, mode, absent), rename, driver, parent count, unrelated histories, repeated keep, git exit codes, git config. Not run: symlink and submodule entries (same id comparison), criss-cross. Siblings: `worklist.py merge` and `merge_losses` (F7); pre-push and CI share one command, so one verdict.

AR-9, AR-27 and AR-28 are rightly named; F2 breaks AR-9: an incidental edit is not a deliberate act.

Standing exclusions: the driver skip only (F7).

## Spot-checks

- a9273847 by hand (merge base 2bd80aee): `codex.yaml` base 719d69d6, P1 01ee923d, P2 48c1b02d, auto 7ce951c4, merge 01ee923d. `adapter.go` and `universality-names.json`: P1 = base = merge, auto = P2. `shape.jsonl`: deleted by P2 and by auto, kept from P1. All four fit rule 2.
- Today's landing.py on a9273847 against its first parent, and on the scratch X: exit green, so row 1's red-before holds.
- Negative "octopus gives no noise": the same function finds 15, 17 and 4 on the three known merges (positive control).

probe: none -- plan gate, no code exists

## Trail

- Read whole: the manifest files, .gitattributes, CLAUDE.md. In part: critic.md, worklist.py (`base_problems`, `store_loss`, `merge_losses`), words.py (`check`), ratchets.py, ci-jobs.json, mechanisms.json.
- `measure.py --driver-off origin/main`: `merges read: 513 (octopus skipped: 4)`, `kept-ours: 0 path(s) in 0 merge(s)`, 23 s.
- `measure.py --driver-off --remotes=origin`: `merges read: 783 (octopus skipped: 4)`, `kept-ours: 36 path(s) in 3 merge(s)`, `kept-theirs: 0`.
- Prototype of rules 2-3 in the session scratchpad, `t-10958HJZ-1/proto.py`: `92dea137 kept 17 red by spec 4 red by descendants 17`; `origin/ccr-31bbe3ed-ng613n paths red: spec 19 descendants 27`; `origin/w/dash-int paths red: spec 3 descendants 4`; octopus merges all zeros.
- Scratch repos c (F1, F2, F7), d and q (F6), in the same folder. `git merge-tree` against a parentless commit: exit 128, and exit 0 with the flag (F4); that probe left one dangling commit object in the clone, no ref.
