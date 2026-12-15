# Plan re-review: L-463WAS draft fix round r1 (t-10330WAS), critic t-10341WAS

verdict: fit_with_fixes -- 0 blocking findings, 4 non-blocking (F1 is a fix before merge, given as exact text; F2 is the Lead's decision). The first blocker is answered as R1 prescribed. Reviewed head a10fe3fa. The checkout moved to 89c8e101 during the review, but no touched or read file changed (`git diff --stat a10fe3fa HEAD`: the L-458 draft and one journal).

## Verdict lines

- first finding 1 / R1 (N2): fit_with_fixes -- F1. The test has no table, builds one world, and every assert has `expected from:`. Measured on the applied diff: code 24 (journal.py 21, dispatch_line.py 3), test 24 (new file 22, test_token_tools.py 1, test_dispatch_line.py 1), so test = code (TESTING.md item 5). It runs in 0.05 s. It is green on the draft code and red on today's code.
- first finding 2 / R2: fit -- the ruled phrase occurs 7 times. Grep `until Q2|fork Q2|Q2 names`: 0 (control: the ruled phrase).
- first finding 3: fit -- no node here; the Lead routes it with part C.
- first finding 4 / R3: fit -- the `AR:` line (1.2) and the commit line name the same six keys. They match the frame spec lines (forge/specs/20261125-forge2-light-factory-spec.md).
- first finding 5 / R5: fit -- F11 is in section 8 and both forms are in 1.5. Reproduced: `seventh: red CI` gives exit 2 with the door; `role:critic ...` gives 0.
- first finding 6 / R4 (N4): fit_with_fixes -- F3 (text). The exact texts apply at unique anchors.
- Q5 (A): fit_with_fixes -- F2. The door works end to end. The note can hold no quote, since none of NODE_RE, REVIEWED, REPLACES or HEX admits one.
- Q6 (B): fit -- premise reproduced: `size_ratchet.py` prints `rules_coordinator: 62164 bytes (ceiling 62209)`, so 45 are left and +13 fits.
- edge "test lines at most code lines": fit -- 24 <= 24.
- edge "no table for an unlisted function": fit -- no `parametrize` in the new file.
- edge "the hook's own lines unchanged": fit -- the hook was run end to end with the patched journal.py copied ALONE. All 4 roles of dispatch.py::ROLES wrote `role:<r> handle:ab12 node: wl-8 reviewed:abc1234 replaces:ab34` with exit 0.
- edge "each refused form has its door": fit -- journal refusals print ROLE_DOOR or BEYOND. Each hook no-line case prints HAND_DOOR, the no-session door or the Q5 door.
- Tests (Q5): fit_with_fixes -- F1, F2.
- ONE ROAD: fit -- the hook and hand roads reach the one rule in `judge`. N4 is a door, not a branch.
- FACTORY NODE: fit -- n/a (no `factory/` path; answered in 1.1).
- VARIETY: fit -- an unknown form is refused by name with its door, never defaulted. The launch is not stopped.
- ARCHITECTURE: fit -- the keys are named. The reader twins (scan, retro.ROLE) are unchanged and read the stored `role:` (N2 asserts 4 and 5).
- DUPLICATION AND CONSISTENCY: fit -- HAND_DOOR and ROLE_DOOR both tell the form. They cannot converge, because the hook's door must stand when `load_tools` fails (section 6). Grep `write it with journal|write it yourself` (less logs, archive, specs) finds dispatch_line.py only, so no test pins the old door. `sys.path.insert` is the pattern of 10 test files; no helper is re-implemented.
- CODE QUALITY: fit_with_fixes -- F1. `dispatch_note` is 16 lines, nesting 1.
- readers (plan gate): fit -- Grep `dispatch_line` re-run: 9 source files (plus one .pyc), archive 38, as section 4 says.
- class completeness: walked every `and`-joined assert of N2 (F1 is the only one hiding its part), every no-line door of dispatch_line.py::body, the EDGES told rows (F3), the weakest written row against the unwritten Q5 row (F2), and the COORDINATOR sibling (Q6).
- probe: none -- plan gate, no builder diff. The draft was applied to a scratch copy to measure its claims, not to probe mutants.

## Findings

F1. Non-blocking for the dispatch, fix before merge (test code quality). In draft N2, assert 3 (test_journal_dispatch.py:23 once applied), `all(w in out[2][1] for w in (...))` hides which part failed. Measured in a scratch pytest: with any one word missing it prints only `assert (False)` / `where False = all(<generator object ...>)`, naming neither the word nor the refusal text. Asserts 1, 2, 4 and 5 each show their failing operand. The fix uses the same line count. Exact text:
`    assert [w for w in ("role:<role> ", "scout|builder|critic|designer", "nothing written") if w not in out[2][1]] == [] and "over 300" in out[3][1]  # expected from: N1 ROLE_DOOR; section 3 BEYOND`
A failure then prints `(['nothing written'] == []`. The new file with this line passes on the draft code.

F2. Non-blocking, the Lead's decision (a dropped row stronger than a written one). The Q5 code line (N4 item 2) has no row. If it is reverted, the DoD stays green: test_unprepared_id_is_told_with_its_door checks only `dispatch.py new` and the cause, and test_journal_refusal_is_said_to_the_lead checks only `journal.py refused`. This is reasoned from the assert texts, not probed. The weakest written row is assert 5 (retro tally): its values follow from assert 2's exact notes, the unchanged read-only retro.ROLE, and assert 1's bytes. An alternative at the same count: drop assert 5 and append `and 'note="role:builder handle:ab12"' in ctx` to that test's existing `journal.py refused the line for t-2109` assert. R1 and R4 set the current shape.

F3. Non-blocking, text. N4 item 3 says `no agent id x4`, but EDGES holds 5 such rows (Grep count `("told", "no agent id")`: 5), so 10 told rows. Fix: `x5`.

F4. Non-blocking, text (TESTING.md item 4). N2 assert 4's `expected from: I2; 1.6 Part B` covers t-4 `?` and `L-1`. It does not cover t-5 `designer`, which comes from N1 Behaviour (scan reads the stored `role:`). Fix: `expected from: N1 Behaviour; I2; 1.6 Part B`.

## Seam and class notes
- N4 changes only `tell`'s default and one string in `body`. `plan`, the grammar and the no-session door are unchanged.
- retro.py changed between 3de5cc6b and a10fe3fa (the L-457WAS merge: `recut`, CUT_FMT). `tally` is untouched, so assert 5 holds.

## Spot-checks
- Red on today's code is an assertion, not an import error: `assert ([0, 0, 0, 0, 0] == [0, 0, 2, 2, 2]`, `1 failed in 0.42s`.
- Q5 door followed: after a prepare, its note `role:builder handle:ab12 node: wl-8` is written with exit 0. HAND_DOOR with a role filled in: exit 0.
- Draft: 39720 bytes (`wc -c`). Non-ASCII Grep -cP: 0 (control: the same Grep on a Cyrillic byte string gives 1).

## Trail
- Read: the draft and the first review (whole), TESTING.md, dispatch_line.py 75-160, test_dispatch_line.py (whole), journal.py anchors, the retro.py diff and `tally`, the COORDINATOR `seventh` line, and the frame spec AR lines. `git diff 3de5cc6b a10fe3fa -- <draft> | cmp - l463-r1.diff`: SAME.
- Scratch /tmp/claude-0/s/474157687736/scratchpad: t-10341WAS-1 (cp -a, draft applied by t-10341WAS-3/apply.py with unique anchors), t-10341WAS-2 (today's code plus the new test), t-10341WAS-4 (assert messages), t-10341WAS-5 (hook roots).
- On t-10341WAS-1 the three DoD files gave `283 passed in 34.60s`; the DoD `-k` gave `198 passed, 85 deselected`.
- hook.py: 4 of 4 roles `(0, ['role:<r> handle:ab12 node: wl-8 reviewed:abc1234 replaces:ab34'])`; no role ends `write it yourself: python -B forge/tools/journal.py --event dispatch --task <id> --note="role:<role> ..."`; unprepared ends `--task <id> --note="role:builder handle:ab12 node: wl-8"`.
- No file of the main checkout was written except this verdict.
