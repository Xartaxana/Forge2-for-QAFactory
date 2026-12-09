# Critic plan pass t-9736: parallel-sessions landing draft r2 (designer t-9732, D-43, node L-89)

Reviewed: forge/specs/20261208-parallel-sessions-landing-draft.md at de1873a52a4f3005293fb6a01d4c13a477be6843. Against: D-43 (forge/specs/reviews/20261208-architect-queue.md, section L-89), the probe measure/runs/20261208-merge-driver-probe/result.md, re-review t-9729 R2 and R5 (a), (c), (d), and the ids draft r3 seam (its Q9 (a)). Git claims were measured on scratch clones (git 2.43.0, Trail).

## Verdict lines

- N1 words.py: fit_with_fixes -- F4 (N1 takes the words half of N2 item 6) and F8 (one home for the marker test).
- N2 worklist.py: blocker -- F1 (a stale or failing driver leaves ours' sealed bytes, so theirs' records are lost with every check green), F2 (the base-seal door loops), F3 (N2's first test row needs N3's function).
- N3 session_start.py: fit -- WHERE measured at 10 lines and 875 B (cap 10 lines, 1000 B). The driver line follows the `?` form of git_hooks_text.
- N4 door pin: fit_with_fixes -- F7 (a duplicate row and a new world where two junction rows would do).
- N5 rule clause: fit_with_fixes -- F6 (the control count does not reproduce). The clause bytes reproduce: 104 to 100.
- readers: fit_with_fixes -- F5. worklist.py has 18 readers, words.py 10, session_start.py 7, mechanisms.json 4: all answered (`dispatch.py context --all`). COORDINATOR.md has 24 readers; 5 are answered.
- one road: fit -- both stores go through one `STORES` data row keyed by path, one driver name, one CLI and one door. No project, language or case reaches the mechanism another way. No exclusion stays.
- factory node: n/a -- every node is forge-only (manifest-skip factory/), so the project differs / free agent answers are not owed.
- VARIETY: blocker -- F1 (the state named "stale | refusing" does not end in markers) and F2 (an ordinary but rare base input has no door that settles it). Host and git version are held by data. The Windows row is labelled an estimate.
- tests (Q5): fit_with_fixes -- F3, F7. F1 needs a row for a driver that fails to start. The N2 git rows should share one module world (note 3).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F8. R5 (a) holds: one blob reader inside `git_list`, `ratchets.base_doc` untouched, `sealed_store` shared by `writable` and the driver. Grepped `git_list|parse_store` outside specs/logs/measure: worklist.py only (control: the same grep finds worklist.py).
- CODE QUALITY: fit_with_fixes -- N2 (2): `STORES` rows have different arity (3 against 4), and `render_store` is a name defined nowhere (worklist's `render` takes `(records, reseals)`). N2's `merge3` with groups (estimate 150-200 lines with tests) must split under 60 lines and 3 nesting levels per function. Fix before build, non-blocking.
- architecture: fit_with_fixes -- I1-I7 are named. `driver_text` touches AR-27/AR-28 (`?` with its reason, never a zero), which session_start.py cites at git_hooks_text but the draft does not name. Name them in N3. I1's change check (`base_problems(merged, base)`) cannot see a lost theirs record (F1).
- plan premises: re-ran 6. 5 reproduce (no-driver conflict, driver cwd, empty %O, absent stage 1, WHERE size). 1 does not (F6).
- class completeness: walked worklist.py and words.py `merge3` forms (one shell, both refusal texts), the three driver states (absent, refusing, failing), the four seal doors (ours, theirs, base, words canonical), the session_start driver line against the stable-head rule, the COORDINATOR Parallel writers line, and the ids draft seam. Leftovers: F1 and F2 cover both stores; the ids-draft seam sentence is fix S1 below.
- probe: none -- plan gate, no new behaviour built.
- overall: blocker -- 4 blocking findings (F1-F4). failure_class: recon for F1 (git's handling of a driver that writes nothing was not measured; the draft says "no shell"), capability for F2-F4.

## Findings

F1 (blocks N2; I1, I7, VARIETY). Carrier: section 1 variety line "driver state (configured | absent | stale | refusing): every state that is not a clean merge ends in stages 1-3 with markers"; I7 ("unreadable to its own tools ... a `git add` of it is red at the next `check`"); the N2 edge "Driver failing to start (stale python: sh 127; an old branch without `merge`: argparse 2) -> the same state and door". Input (M2): a configured driver whose python does not exist; both sides add a record. Measured output: git exits 1 with CONFLICT and stages 1-3, but the working file is **ours' bytes exactly** (`cmp` equal) with 0 markers. `worklist.read_store` reads it with no error, the seal is ok, and the ids are `['L-1', 'L-3']`; theirs' L-2 is missing. M3: a driver that exits 1 without writing %A gives the same result. The draft's own exit-2 path ("a path not in STORES"), an argparse error, or an uncaught exception in `merge3` all leave this state too. Expected: markers, or a refusal. Actual: `worklist.py add` builds on the file, and `git add` + `git merge --continue` commits the merge without theirs' records. `worklist.py check` and `words.py check` stay green, and `base_problems(merged, base)` is green too, because L-2 is not a base id. Fix (the form is the designer's; the choice is the Lead's):
- (a) the driver writes markers on every non-zero exit of its own (try/finally, the unknown path included);
- (b) for the states where no forge code runs, a check that sees the loss. Either a store read refuses while `git ls-files -u -- <store>` lists it, or `worklist.py check` on a merge commit judges `base_problems(merged, <parent>)` for each parent. The second checks I1 as I1 is written ("every id of base, ours and theirs").
Plus a row: a configured driver that fails to start -> the loss is refused or red. Correct the variety line, I7 and the edge. Side note: D-43 says "Dropped: ... invariant I7", and the draft reuses the label I7 for a new invariant. Renumber it.

F2 (blocks N2; R5 (c), Q1, VARIETY). Carrier: N2 (2) "A base failing its seal -> `...; door: the Lead reads the diff, reseals one side to carry the base's records whole, then merge --stages`". Trace: `merge --stages` calls `merge_bytes`, which judges stage 1, the merge-base blob, again. Resealing a side does not change that blob. Measured (M6): after a new commit on ours, `git merge-base HEAD nb` is unchanged (89373478). Input: the merge-base commit holds a hand-edited store, resealed in a later commit. Output: refused again, every time. The door cannot settle the case (the class R2 blocked). Sibling seal doors: "Ours: the Lead reads the diff, `worklist.py reseal`, merge again" omits `git merge --abort` and the commit of the reseal. Mid-merge, `reseal` fails on the marker file (`parse_store` marker error), and `cmd_reseal` compares against HEAD, so it refuses theirs' priority or release changes. Fix: a door that settles a base seal failure without re-judging the same blob, for example a by-hand flag for the Lead that names the base as read. The form is the Lead's call, since Q1 is his ruling. Write the ours door as abort, reseal, named-path commit, merge again.

F3 (blocks N2; order). Carrier: N2 test `test_merge_driver_host`, "the config set by `session_start.driver_text`", against the section 2 order "then N2 ...; then N3". `driver_text` is N3's (N3 (1)), so N2's DoD cannot go green when N2 lands. Fix: N2's row sets `merge.forge-store.driver` from `worklist.DRIVER % sys.executable` (N2 owns DRIVER). N3's `test_driver_text_*` already pins that the start writes the same value.

F4 (blocks N2; seam, owns). Carrier: N2 (6) "`writable` and `words.append` read a marker error as ...". N2's owns are worklist.py, test_worklist.py, .gitattributes and mechanisms.json rows; words.py is N1's. A builder of N2 either writes outside its owns or skips the item. Fix: move the `words.append` half into N1 (1), which already adds the marker test to `parse_raw`, with a row in N1's `test_parse_raw_*`.

F5 (non-blocking, fix before build; readers, D-43 "R4's readers are answered"). Carrier: section 3, COORDINATOR.md line (5 answered). `dispatch.py context --all` lists 24 readers: agents architect/builder/critic/designer, skills boot-diet/idea-goal/session-handoff/session-retro, AGENTS.md, CLAUDE.md, factory/RULES.md, PRINCIPLES.md, plan.json, budgets.json, calibration.md, budget.py, refs.json, rule-cuts.json, test_dispatch_paths, test_hooks, test_rule_cuts, test_seeded, test_words, journal.py. I grepped the replaced clause (`straight to origin/main|by its own road|its records through a`) outside specs/logs/measure: COORDINATOR.md only (control: `not on the Lead's behalf` -> COORDINATOR.md). So every answer is expected to be "unchanged". The draft must write them.

F6 (non-blocking; N5 test premise). Carrier: N5 "Control: Grep `git merge` -i over forge less specs hits 10 files". Measured: `grep -rIil "git merge" forge --exclude-dir=specs` returns 2 files (forge/worklist.yaml, forge/owner-words.yaml). Fix the count, or name the command that gives 10.

F7 (non-blocking; Q5 duplicate row, new world). Carrier: N4 `test_main_rule_merge_continue_passes`. "A pathless `git commit -m x` ... refused with letter (c)" duplicates the row `("git commit -m x", "c")` in forge/tests/test_hooks.py `ROWS`, fixture `mr`. `main_rule` does not read MERGE_HEAD, so the stopped-merge world adds nothing. Fix: two junction rows in that table, `("git merge --continue", 0)` and `("git merge --abort", 0)`.

F8 (non-blocking; A22 duplication). Carrier: N1 (1) "a conflict-marker test with `parse_store`'s regex and message form". worklist.py imports words, so words.py cannot import worklist, and the regex would exist twice. Fix: one home in words.py (for example `words.marker_problem(text, name)`), called by `parse_store`.

F9 (non-blocking; R2 class, the true-conflict door). Carrier: N2 edge "`set` the record on one side to agree (or the Lead reseals, for a field no command writes)". The `state` tuple carries `since`, which `in_work_fields` and `take_over` stamp with the current time. Input: the base holds L-5 in_work by s0, and both sides `--take-over`. No `set` can make the two tuples equal or restore the base tuple. The door that works is a hand edit of one side's tuple plus `reseal` after an abort (`cmd_reseal` judges only priority and release keys). Fix: the edge names it.

## Seam and class notes

1. Ids draft seam (S1, fix this round, Lead, non-blocking): forge/specs/20261208-parallel-sessions-ids-draft.md, seam line, still says the landing draft writes "foreign_write rule (c)"; Q2 withdrew that. The order otherwise holds: landing N1 and N2 after ids N1 (words.py, worklist.py, their tests), and N3 after ids N4 (session_start.py REFUSED, test_start_tools.py). The second-superseder check is reached through `registry_findings`, with no copy.
2. `.gitattributes`: Go C1-8 adds `factory/bin/** binary` and this draft adds the two store lines. The line sets are disjoint, and "first to land creates it" is consistent in both drafts.
3. N2 rows `test_merge_true_conflict`, `_dirty_store`, `_seal_failure`, `_stages_door` and `_markers_block_tools` each need a repo with base, ours and theirs. Name one module-scoped world. The pure `merge3` cases (R2 cases 1 and 2) are table rows over parsed dicts, not git runs.

## Spot-checks

- Probe conformance: D-43's shape, door, drops, R2 and R5 (a), (c), (d) are each carried. N4 pins that no hook guards `git merge`.
- MERGE_RULES coverage: walked the writers (`new_record`, `cmd_repeat`, `change_field`, `agent_fields`, `state_fields` and its four field writers, `take_over`, `cmd_owner_set`). Every key is in a row: id, kind, topic, text, source, created, goal, for, state group, priority and release groups, repeats, history, and top level schema, records, reseals, seal. R2's two cases resolve as written: groups key by key, `agent_source` gets both keys.
- M1 (no driver): both stores conflict, stages 1-3, markers in both -- the N2 first edge holds.
- M4: the driver's cwd is the work-tree top, also for `git -C forge/sub merge`. The relative `forge/tools/...` resolves (Linux; the SC2 estimate holds here).
- M5: on add/add, %O exists with size 0. Without a driver, stage 1 is absent and stages 2 and 3 are present. The N1 edge and the N2 (4) door hold.
- `git add <named path>` passes rule (c) (`add_letter`), and `git merge --continue/--abort` is in no `LETTERS` row (read). The Q2 door is open.
- Base: `base de1873a5 is origin/main: no`. origin/main (d19be45) is an ancestor, 60 commits back. `git diff --stat` of the touched tools, hooks, tests, COORDINATOR and mechanisms.json between them, and from de1873a to HEAD: empty.

## Trail

Read: the draft whole; architect queue L-89; re-review t-9729 R1-R5; probe result.md; ids draft heads, N1 item 8, the seam, Q8, Q9, 5b; worklist.py 70-200, 276-540, 677-830; words.py 56-163, 405-544; session_start.py 1-30, 205-257, 580-640, 710-735; foreign_write.py LETTERS, add_letter, commit_letter, MAIN_DOORS; test_hooks.py ROWS, WHERE pins; settings.json and .codex/hooks.json commands.
Commands (scratch t-9736-1/exp.sh, toy driver drv.py, stores rendered by the repo's own `render`):
```
M1 exit 1; stages 1,2,3 both stores; markers 1 each
M2 exit 1; CONFLICT both; markers in work file: 0; work file == ours bytes; read_store error: None | seal ok: True | ids: ['L-1', 'L-3']
M3 exit 1; markers: 0; work file == ours bytes
M4 exit 0; cwd=.../m4 (top) for git -C forge/sub merge; 2 parents
M5 exit 0; O_size=0 O_exists=True; no driver: exit 1, stages 2 x.yaml, 3 x.yaml
M6 merge-base unchanged: 89373478
```
`python -B -c` WHERE: `9 725` now; new line 149 B -> 875 B, 10 lines. Clause `wc -c`: 104, 100. `dispatch.py context --all --owns <6 files>`: readers 18/10/7/4/24/0.
