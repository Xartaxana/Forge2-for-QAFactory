overall: blocker -- 2 blocking findings (R1, R2); F1, F3, F4, F5, F7, F9 fixed; F2 fixed in the code but its text change turns two reader rows red (R1); F10 fixed, one door has no row (R2); failure_class: capability

# Re-review t-9769JGZ: L-162JGZ doors fix round (branch w/t-9764JGZ, diff 61e6d45..3f4c3b7)

critic: t-9769JGZ. Bounded by Architect L-166JGZ: findings F1-F5, F7, F9, F10 of t-9766JGZ (forge/specs/reviews/20261208-l162-doors-review.md), plus F8's disposition. Commit 3f4c3b7, 8 files, +49/-48. Tree: /home/user/wt/t-9764JGZ. `git status --porcelain` printed nothing before and after every run.

## Verdict lines

- F1 (door form, pre-push measure): fit -- fixed. MEASURE_ID_DOOR is gone. measure_refusal (pre-push:118) returns the bare cause with key "measure". DOORS["measure"] (pre-push:36) now names both clearing forms: "an owner-word line (F88), or a live W-<n> of kind word the Lead records in forge/owner-words.yaml". main prints and journals it through `refuse_git(root, "pre-push", r[0], door_of(r[1]))` (pre-push:405). The text holds no inline door. The null text ("F88's question is not answered") and the malformed text share the key, and the door is true for both: either form clears them.
- F2 (one cause function): fit_with_fixes -- the code is fixed: words.id_cause (words.py:132) is the one cause. ratchets.resolve (ratchets.py:188) and the hook (pre-push:124, through HIO.tool_module) both call it, and each adds its own door. But the unified text "or the registry is unreadable" replaced ratchets' "or registry unreadable", and two reader rows that pin the old text are now red: R1, blocking.
- F3 (exist-path malformed id row): fit -- fixed. New REC_ROWS row test_words.py:283 (`executed_in=["W-401KQ"]`) expects `"W-3: executed_in: W-401KQ malformed id; " + words.id_door("W")`, through exist_findings (words.py:470 to :283).
- F4 (RESOLVE_DOOR row and separator): fit -- fixed. NO_D1 (test_ratchets.py:308) carries `ratchets.RESOLVE_DOOR % "word or decision"`, used in rows :313 and :322. The cause and the door now both join kinds with " or " (words.py:139, ratchets.py:189).
- F5 (lying cell): fit -- fixed. `("D-7", REG, "kind decision, wants word")`. The D-7 branch is gone, and the body now compares exact text for every refused row.
- F7 (row to cut): fit -- fixed. The `import refs` / `refs.L_DOOR` lines are gone from test_words.py. The behaviour is still checked by test_refs.py's check-output rows (t-9766JGZ F7).
- F9 (AR-n naming): fit -- 3f4c3b7 names AR-9 and the B19 door form, and names the F6 widening ("W or D ids ... against B8's text").
- F10 (class leftovers): fit_with_fixes -- each of the five sites now has a door: words.py:252 and :285 NO_RECORD_DOOR, words.py:254 and :287 SUPERSEDED_DOOR, carry.py:403 DECIDER_DOOR. Rows extended: test_words.py:81, :82, :282, and test_carry.py:79. The exist-path superseded door (words.py:287) has no row: R2, blocking, by the same rule t-9766JGZ F3 applied.
- F8 (not in owns: drop or owed): may be dropped -- the fragment "an allow row in forge/refs.json" (refs.py:35, :38, :39) is true for every kind. judged_reds (refs.py:459) skips any finding whose (rel, tok) is not open, and that key does not depend on kind. It is three string literals naming one road, with no logic copied, so no wrong refusal can come of it. It owes no node.
- tests: blocker -- R1 (two rows red outside the builder's DoD files), R2 (a door with no killing row). No subprocess per check, no duplicate row, no pin added.
- duplication and consistency: fit_with_fixes -- the F2 second implementation is removed. `grep -rn "id_cause"` gives 3 hits (words.py:132 def, ratchets.py:188, pre-push:124). The positive control `grep -rn "resolve_id("` gives 9 hits. The other resolve_id callers (worklist.py:240, :423, :523, :687, carry.py:406) need existence or kind only, or are worklist (N2), so they are outside this bound. worklist.py:525 and :527 are id refusals with no door, in worklist (non-goal N2): work list, not this round. Tokenizer and path resolver: not touched. Refusal-text builder: door_of is now used (F1).
- code quality: fit -- id_cause is 11 lines at nesting depth 1. No dead branch, no lying name. resolve dropped from 9 lines to 2.
- one road: fit -- no branch on a language, project or case.
- factory node: fit -- not a factory node: no factory/ path.
- VARIETY: fit -- an absent or unreadable registry is still a cause, never a pass (words.py:136-137). Both callers refuse on it.
- architecture: fit -- AR-9 is touched and named. words.resolve_id stays the one reader of forge/owner-words.yaml, and id_cause reads only through it.
- ratchet rows: none added or raised.
- class completeness: the F2 surface is the resolve refusal text. I walked its readers: `grep -rn "registry unreadable"` over forge and factory gives test_rule_cuts.py:99, test_budgets.py:115 (R1), and words.py:12 (a docstring about exit 2, a different sentence). The positive control, the same grep for "the registry is unreadable", gives 4 hits. The "/"-to-" or " change: `grep "kind word/"` gives 0 readers. The positive control "of kind word" gives 3 hits. The F10 surface is a door on an id refusal. Its neighbours are the cite and exist paths of no-such-record and superseded, all doored. The remaining row gap is R2.
- probe: none -- no runner with `--root` in forge 2 (L-116; Architect L-166JGZ). Killing power traced under Spot-checks 3.

## Findings

R1. BLOCKS (readers of the F2 text, red). words.id_cause (words.py:137) returns "not in forge/owner-words.yaml or the registry is unreadable". Before the change, ratchets.resolve said "or registry unreadable" (`git show 61e6d45:forge/tools/ratchets.py`, line 190). Two rows that read ratchets.resolve's output pin the old text:
- test_budgets.py:115 `(11, 10, 0, 1, "cannot resolve W-1: not in forge/owner-words.yaml or registry unreadable", None)` gives FAILED test_raises[11-10-...]. The output holds "... or the registry is unreadable (door: ...)".
- test_rule_cuts.py:99 `([CUT], GL % "W-1", 1, 1, ["registry unreadable"])` gives FAILED test_cut[subs5-...]. rule_cuts.py:409 reaches ratchets.resolve, and "registry unreadable" is not a substring of "registry is unreadable".
The builder's DoD files (test_words, test_carry, test_ratchets, test_hooks -k) do not include these two, so they stayed green. The CI tests job would go red. Fix (the choice is the Lead's): either (a) update test_budgets.py:115 and test_rule_cuts.py:99 to the unified text (the Lead widens owns, since both files are outside the manifest), or (b) set words.py:137 back to "or registry unreadable" and update test_hooks.py:315-316 and test_ratchets.py:308, which are in owns. In both cases one text stays.

R2. BLOCKS (owed row, the t-9766JGZ F3 rule). words.py:287 `"%s: %s superseded by %s %s" % (where, rid, sup[rid], SUPERSEDED_DOOR)` is the exist path, for the factory design, open records and closed records. Its rows test_words.py:260, :264, :266, :270 and :284 expect `"... W-1 superseded by W-2"`, a substring, so they match with or without the door. Traced mutant: drop ` %s` / SUPERSEDED_DOOR at :287, and every row stays green. Row :82 catches only the cite path (words.py:254). Fix: extend the expected string of row test_words.py:264 (or :270) with `+ " " + words.SUPERSEDED_DOOR`. No new row.

## Seam and class notes

- Touched additively: words.py constants sit next to id_door, carry.DECIDER_DOOR sits next to L_HOME_DOOR, nothing reordered. The diff has 0 CR.
- No Cyrillic in the diff or in the 3f4c3b7 body: python scan gives 0 hits, control string 8.
- DECIDER_DOOR's forms match DECIDER (carry.py:52): -, owner?, spec, architect <date>, owner <W-id>. The optional architect suffix is a valid form the door does not list, so the door claims less than the body accepts, never more.
- CI: the branch is not pushed (t-9766JGZ trail), so there is no run to read. R1 was measured locally in the narrow files.

## Spot-checks

1. F1 trace: measure_refusal returns (text, "measure"). main (pre-push:405) builds door_of("measure"), which is DOORS["measure"] (pre-push:224-226). refuse_git prints and journals that line, so the printed door and the journaled door are one.
2. F2 trace: id_cause(root, "D-1", ("word","decision")) on a tree with no registry. read_raw fails, resolve_id gives None, and the result is "not in forge/owner-words.yaml or the registry is unreadable". resolve appends RESOLVE_DOOR % "word or decision", which equals NO_D1, and row :313 passes. On the hook path, D-7 gives ("decision", None). With kinds ("word",) the result is "kind decision, wants word", which matches row D-7.
3. Killing power, traced on head:
   - M1: inline door back in measure_refusal makes `"door:" not in res[0]` and the exact-text assert fail: killed.
   - M2: DOORS["measure"] reverted makes `"W-<n> of kind word" in door_of` fail: killed.
   - M3: id_cause returns None on a kind miss makes row D-7 give res None, and `res[1]` raises TypeError, an assertion-time failure, not a collection error: killed.
   - M4: RESOLVE_DOOR tail dropped means NO_D1 is no longer in the output: killed.
   - M5: `; %s` dropped at words.py:283 fails row test_words.py:283: killed.
   - M6: DECIDER_DOOR dropped fails test_carry.py:79: killed.
   - M7: NO_RECORD_DOOR dropped at words.py:252 fails row :81, and at :285 fails row :282: killed.
   - M8: SUPERSEDED_DOOR dropped at :254 fails row :82: killed.
   - M9: SUPERSEDED_DOOR dropped at :287: survived (R2).
4. F7 and F5 lines read in the diff: both cuts are whole, and no other row reads pp.MEASURE_ID_DOOR. `grep MEASURE_ID_DOOR` gives 0 hits. The positive control `grep id_cause` gives 3 hits.

## Trail

- Read: t-9766JGZ review; `git log -5`; `git diff 61e6d45..3f4c3b7` and the 3f4c3b7 body; pre-push door_of and main refusal call sites; test_rule_cuts.py:95-102; test_budgets.py:105-137; words.py exist_findings callers, CITE rows and EDGES rows; carry.py DECIDER; refs.py:35-39 and judged_reds; ratchets.update kinds.
- Greps (each with its positive control, above): MEASURE_ID_DOOR or id_cause; "registry unreadable" against "the registry is unreadable"; resolve_id( callers; RESOLVE_DOOR, "of kind word" and "kind word/"; "no such record" and "superseded by" in tests; "allow row in forge/refs.json".
- In /home/user/wt/t-9764JGZ with FORGE_SESSION=t-9769JGZ-critic:
  - `python -B -m pytest forge/tests/test_words.py forge/tests/test_carry.py forge/tests/test_ratchets.py -q -p no:cacheprovider` -> `483 passed in 4.75s`
  - `python -B -m pytest forge/tests/test_hooks.py -q -k "pre_push or measure" -p no:cacheprovider` -> `45 passed, 289 deselected in 6.08s`
  - `python -B -m pytest forge/tests/test_budgets.py forge/tests/test_rule_cuts.py -q -p no:cacheprovider -x -k "raises or unreadable or cut"` -> `FAILED forge/tests/test_budgets.py::test_raises[11-10-0-1-cannot resolve W-1: not in forge/owner-words.yaml or registry unreadable-None]` / `1 failed, 5 passed, 79 deselected in 2.53s`
  - `python -B -m pytest forge/tests/test_rule_cuts.py -q -p no:cacheprovider` -> `FAILED forge/tests/test_rule_cuts.py::test_cut[subs5-rule-cut: "Lantern quokka rules every" -- W-1-1-1-has5]` / `1 failed, 76 passed in 2.60s`
  - Hygiene: CR in diff 0, Cyrillic 0 (control 8).
  - DoD `python -B forge/tools/refs.py check`: the result is in the hand-back.
