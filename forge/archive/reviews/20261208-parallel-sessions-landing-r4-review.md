# Critic plan review t-9752JGZ: parallel-sessions landing draft r4 (designer t-9747, D-46HOU, node L-89)

Reviewed: forge/specs/20261208-parallel-sessions-landing-draft.md at 14aa3ca (branch ccr-8f3f01ea-yyf9dt), read whole against D-46HOU (forge/owner-words.yaml, status read: decision, scope forge, decided_by architect) and verdict t-9744 (G1-G8). Q9 (b) and Q10 (a) judged as taken by the Lead; Q8 judged for (a) and (b).

## Verdict lines

- overall: blocker -- 2 blocking findings (B1, B2), both one-clause text fixes the Lead can make at acceptance. failure_class: spec for B1 (the carried Q3 door does not remove its cause), capability for B2.
- B1 clash door: blocker -- Q3's door ("retire the record on one side with its tool, add it again under a fresh id") leaves the id on that side, so the merge clashes again; `test_merge_driver_states` row 6 cannot go green.
- B2 landing row: blocker -- `test_merge_landing_twice` grows `repeats` only (`repeat` on an open record writes no `history`), so the `base_problems` change D-46HOU (5) names has no killing row and the row's "Red before" is false.
- D-46HOU (1): fit_with_fixes -- `DOOR` (N1 (3)), N2 edges, WHERE (N3 (4)); config cause by C4, true conflict by `set`, seal by reseal / Q10 (a); clash fails (B1); the in_work hand-edit door is the designer's addition (F4).
- D-46HOU (2): fit -- `--stages`, `--base-read`, Q6, `words.stages`, marker writing and N4 are gone; the draft names `--stages` only as history (section 3) and `parse_store`'s existing marker error (SC4). A refusing driver exits non-zero, writes nothing and prints the door (N2 (4)).
- D-46HOU (3): fit_with_fixes -- one gate `words.merge_block`, called in `worklist.locked` (5 writes, reseal included) and `words.add` (the one caller of `append`). The Q9 (b) row has no test card (F2). Three measured operations leave no `*_HEAD` (F2), and I8 claims more than the gate checks (F7).
- D-46HOU (4): fit for Q8 (a) -- base by shape (N2 (3)), several bases from git's inner call. Under (b) a criss-cross of two ping-pong landings is refused (F3).
- D-46HOU (5): fit_with_fixes -- `contained` in `merge3` and `base_problems`; the row is weak (B2); C1 is reproduced by my own trace.
- D-46HOU (6): fit -- `merge_losses` under `check --base`; pre-push reaches it through ci.py's `worklist` row (one detector, two callers).
- D-46HOU (7): fit_with_fixes -- the states rows read "git stops, abort, cause removed, merge exits 0"; row 6 fails (B1), and the config-line row count is off (F5).
- G4: fit_with_fixes (F7). G5: fit. G6: fit_with_fixes (F2). G7: fit -- the line is written as outside the designer's tools; measured below. G8: fit -- `test_add_merge_gate` and `test_merge_loss_detector` rows.
- Q8 (a): fit. Q8 (b): N2 is not implementable under (b) -- the third landing stops with no door. The draft reports this as C1, and only the Architect's answer supplies the row's expected values; F3 adds criss-cross to the cost of (b).
- Q9 (b): fit_with_fixes (F2). Q10 (a): fit -- `DOOR` names `append`'s existing door; no new road.
- N1: fit_with_fixes (B1 in `DOOR`, F2, F5). N2: blocker (B1, B2). N3: fit. N5: fit.
- siblings (axis 1): fit -- worklist 5 writes through `locked` (grep `locked(root`: 6 = 5 calls + def), words 1 (`add` -> `append`, the only caller: grep `words\.append|\.append\(root` over forge *.py, 1 hit, a local list in foreign_write.py; control: `words\.render|words\.read_registry`, same shape, 8 hits). Pre-push holds no store loss detector of its own.
- tests (Q5): blocker (B2, B1 row 6); non-blocking: F2 (missing row), F5, F9.
- readers: fit -- every line answered; stale base measured (Spot-checks).
- one road: fit_with_fixes -- squash, stash pop and am -3 reach the stores' driver outside the gate with no named residual (F2).
- factory node: n/a -- forge only (manifest-skip factory/).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- one git runner for the gate (`journal.git_rc`), one `DOOR`, one `driver_want`, one parse road per store; `git_list`'s `parse` arity is inconsistent with `Store.parse` (F6). none other found: grep of the new names over forge *.py, 0 hits (control: `def (read_store|writable|locked)`, 3).
- CODE QUALITY: fit -- `merge3` split, each part under 60 lines and 3 nesting levels as declared.
- architecture: fit_with_fixes -- I1-I6 and I8 named; AR-13/AR-14 (one reader, one writer per store) touched and not named (F8).
- VARIETY: fit -- an unknown git state lets the write go on with a told line, CI behind it; `merge_losses` -> `cannot judge`, exit 2 (the existing `check` convention); the driver's unknown -> stop with the door.
- plan premises: re-ran 6, all reproduce (Spot-checks).
- class completeness: walked the operations that run the driver (merge, squash, cherry-pick, revert, rebase, stash pop, am -3: measured), the write roads of both stores, the door per cause against the tools that exist (`set`, `reseal`, no delete or retire road), the append-only lists against the rows (`repeats`, `history`, `reseals`), and the criss-cross under each Q8 option. Leftovers: B1, B2, F2, F3.
- probe: none -- plan gate, no new behaviour built (one scratch measurement of git, Trail).

## Findings

B1 (blocks N2, N1's `DOOR`; failure_class spec). Card N2 (1) "new on both: equal -> one copy, different -> clash"; `DOOR` "A clash: retire the record on one side with its tool, add it again under a fresh id"; states row 6 "retire and re-add on ours, commit; `git merge` exits 0". Neither store has a retire or delete road. worklist.py retires only by `set --state dropped`, which keeps the id (grep `retire` in worklist.py: only `rows` entries; words records are immutable, and supersession adds a record). Input: id X is new on both sides with different bodies. Ours runs `set X --state dropped` and adds X' under a fresh id, then merges again. X is still new on both and different, so it clashes again: exit 1, and the row stays red. The fix is the Lead's (Q3 is a Lead ruling). Either the door removes the record on one side by hand, with `reseal --reason` for worklist and a re-render for words, named as a by-hand store edit (`cmd_reseal` does not judge removed records). Or the clash is ruled unreachable under the ids grammar: row 6 is dropped, and the stop's door is "the Lead's word", as a named residual.

B2 (blocks N2's test; Q5). Card `test_merge_landing_twice`: "both sides `repeat` one record before each landing ... Red before: the prefix rule refuses the second". worklist.py `cmd_repeat` writes `history` only when it reopens a closed record. `base_problems` at HEAD reads `history` only (`r.get("history", [])[:len(b...)]`). On an open record, every landing changes `repeats` alone. A mutant that keeps the prefix rule in `base_problems` (N2 (2)) survives the row and `test_merge3_both_sides` ("history union" is also undefined for an open record). Fix: each side runs `set <id> --note <n>` before each landing, which writes `history` through `hist`. Then the row walks C1's own lists and kills a prefix or order mutant in both places.

F1 (non-blocking; stale base, G7). Measured: `base 14aa3cae is origin/main: no`. d19be45e is an ancestor, 109 commits back. Touched files differ between them: words.py, worklist.py, journal.py, both tests, COORDINATOR.md and mechanisms.json, all from ids N1/N5 and the Lead's commits. The draft reads HEAD's code. Since 5cb2fa39, `git_rc`, `NO_REPO` and `linked` are unchanged.

F2 (fix before N1; Q9 (b), one road, G6 class). Measured on git 2.43.0 (Trail). Stops leave REVERT_HEAD and REBASE_HEAD, so the draft's two estimates become measured. But `git merge --squash`, `git stash pop` and `git am -3` each run the driver and stop with 3 unmerged entries and none of the four refs. The gate passes their writes, and the loss detector is blind to squash (one parent). No card carries the Q9 (b) test row ("one test row (cherry-pick)" in section 5 only). Fix: add a cherry-pick row to `test_add_merge_gate`. Name squash, stash pop and am -3 in the operation axis and I8 as a residual, with node and owner `lead`. A presence test of unmerged entries would read the index, so it is the Architect's word against D-46HOU (2), not the designer's.

F3 (non-blocking; Q8 cost, variety). A criss-cross arises when A lands M while M lands A: A1 = [h0, ha, hm] and M1' = [h0, hm, ha], ours first each. git's inner call merges them (base [h0], clean under every option) into one order. The outer call's base then holds that order, and the other side holds the reverse. Ordered containment (b) refuses with no door; (a) and (c) land. This is a trace, not a run: the probe's criss-cross added records only (result.md, "two branches each merged the other's earlier tip, then each added a record"). Fix: add it to Q8 (b)'s cost, and qualify the variety line "several bases -> git's inner driver call builds the base" as holding under (a) or (c).

F4 (non-blocking; D-46HOU (1)). N2 edge: "for a time-stamped tuple ... a hand edit of ours' state group to equal theirs', then `reseal --reason`". This is a door D-46HOU does not name. `in_work` and take-over write `by` and `since` = now, so `set` can never agree them. Fix: move it to section 0 as a reported contradiction for the Lead. The states row 4 world names states `set` can agree (done or dropped or held, not in_work), or a builder may pick a red world.

F5 (non-blocking; N1 (3), states rows). The config line prints when the config differs from `driver_want()`. The `false` row's config also differs, so rows 1-3 print it, not "the first two". `git config --get` of an unset key exits 1 (measured). Name `ok=(0, 1)` with rc 1 read as "differs", or a literal builder prints `driver config not read` on row 1.

F6 (non-blocking; consistency). N2 (6) `git_list(..., parse=parse_store)` takes `(raw, name)`, while `Store.parse` takes `(raw, name, strict|canonical)` (N2 (3), N1 (1)). Name the one call form, e.g. `parse(raw, name, False)` with `sealed_store` as the default, so (7) passes `STORES[path].parse` without a wrapper.

F7 (non-blocking; I8 sentence, G4 class). "No store write lands while a merge is in progress in the tree". The gate sees only operations stopped with one of its refs. A running merge shares no lock with the store tools, and F2's three operations leave no ref. Fix: "while an operation is stopped with a `*_HEAD` row of `IN_PROGRESS`", plus the residuals.

F8 (non-blocking; architecture). AR-13/AR-14 (one reader, one writer of a store; session_start.py's `read_store` docstring cites AR-13) are touched. The driver writes store bytes through git, and `sealed_store`/`parse_bytes` become the readers. Name them in the invariants, with how each is kept: one parser per store, and every writer renders through the store's `render`.

F9 (non-blocking; Q5 duplicates, weakest first). `test_merge_seal_sides` "ours likewise" duplicates states row 5's stop. `test_merge_true_conflict` duplicates states row 4, apart from its message assertion. Cut the first. Move the id-and-field assertion into row 4 and cut the second. Also name how `DOOR` takes the row's abort command (a `%s` slot): the text is fixed on `git merge --abort`.

## Seam and class notes

1. `.gitattributes` seam with Go card C1-8 stands. mechanisms.json is edited by N2 then N3 (disjoint rows), in order.
2. B1 and F4 share one root: a door must use a road the tools have; the other doors in `DOOR` were walked against `set`, `reseal`, `words.render` and the config command, and hold.

## Spot-checks

- `cmd_reseal` passes `locked` (read), so the gate there covers G2. `MERGE_HEAD` over forge *.py: 0 files (control `locked(root`: 6). `git merge` -i over forge less specs: 2 files, the two stores.
- WHERE: 725 B, 9 lines (import of session_start); the new line is 118 B by `wc -c`, so 844 B and 10 lines, within the test_hooks pin (10 lines, 1000 B).
- COORDINATOR clause: 104 B at HEAD (grep -o, 1 hit); the replacement is 100 B.
- `journal.git_rc(..., ok=...)`, `NO_REPO`, `HIO.tool_module`, `HIO.main_checkout(root, wait)`, `git_hooks_text`, `compose` exist (read). `rev-parse -q --verify MERGE_HEAD`: absent -> 1, non-repo -> 128 with "not a git repository" (measured).
- `case history` row: pops the last history entry, which still fails under containment, and asserts "history" (read).
- C1 walk: reproduced by trace; merge-base of A2 and M3 is A1 alone (A1 is a parent of M3).

## Trail

Read: the draft, t-9744 and D-46HOU whole; worklist.py `seal_of`..`save`, `hist`..`agent_fields`, `new_record`..`cmd_owner_set`, `base_problems`..`main`; words.py `read_registry`, `render`, `registry_findings`, `append`, `add`; journal.py `git_rc`, `NO_REPO`, `linked`, `clone_ids`; pre-push docstring, `rungit`, `peel`; ci-jobs.json rows; probe result.md criss-cross rows; architect queue L-160JGZ.
Commands (scratch /tmp/claude-0/s/162320899550/scratchpad/t-9752JGZ-1/ops.sh, a driver logging and exiting 1):
```
merge rc=1 MERGE_HEAD=0 CHERRY_PICK_HEAD=1 REVERT_HEAD=1 REBASE_HEAD=1 | unmerged: 3 | driver calls: 1
merge --squash rc=1 MERGE_HEAD=1 CHERRY_PICK_HEAD=1 REVERT_HEAD=1 REBASE_HEAD=1 | unmerged: 3 | driver calls: 1
cherry-pick rc=1 MERGE_HEAD=1 CHERRY_PICK_HEAD=0 REVERT_HEAD=1 REBASE_HEAD=1 | unmerged: 3 | driver calls: 1
revert rc=1 MERGE_HEAD=1 CHERRY_PICK_HEAD=1 REVERT_HEAD=0 REBASE_HEAD=1 | unmerged: 3 | driver calls: 1
rebase rc=1 MERGE_HEAD=1 CHERRY_PICK_HEAD=1 REVERT_HEAD=1 REBASE_HEAD=0 | unmerged: 3 | driver calls: 1
stash pop rc=1 MERGE_HEAD=1 CHERRY_PICK_HEAD=1 REVERT_HEAD=1 REBASE_HEAD=1 | unmerged: 3 | driver calls: 1
am -3 rc=128 MERGE_HEAD=1 CHERRY_PICK_HEAD=1 REVERT_HEAD=1 REBASE_HEAD=1 | unmerged: 3 | rebase-apply: y | driver calls: 1
rev-parse MERGE_HEAD absent rc=1 | config --get unset rc=1 | rev-parse in a non-repo rc=128 | git version 2.43.0
git rev-parse --short=8 origin/main -> d19be45e; merge-base --is-ancestor origin/main 14aa3ca -> yes; rev-list --count -> 109
git diff --stat origin/main 14aa3ca -- <touched files> -> 7 files changed (COORDINATOR.md, mechanisms.json, test_words.py, test_worklist.py, journal.py, words.py, worklist.py)
grep -rnE "def (merge3|merge_block|parse_bytes|merge_losses|contained|driver|driver_want|sealed_store|merge_bytes)\b|\b(MERGE_RULES|STORES|IN_PROGRESS|DRIVER_NAME)\b" forge *.py -> 0 (control def (read_store|writable|locked) -> 3)
```
