# Code review: L-458WAS (part B) and L-463WAS (part D) -- critic t-10347WAS

Reviewed: L-458WAS is w/t-10344WAS at 35e6451c over 3db2d1c4. L-463WAS is w/t-10345WAS at 05590a2f over 07621e27. The given .diff files equal `git diff <base> HEAD` in each worktree (cmp: SAME, SAME). Each node is judged against its accepted draft and its plan re-review's fixes.

verdict: L-458WAS: fit_with_fixes -- B1-B4 and re-review fixes 1 (held_by_other) and 2 (`is not None`) are built as written. 362 tests pass in the worktree and 645 on the merged tree. 0 blocking findings, 3 non-blocking (findings 1-3).
verdict: L-463WAS: fit -- N1-N4 are built byte for byte. F1 and F4 are applied and F2 is built as ruled. 283 tests pass. 2 of 2 valid mutants are killed. 0 findings.

## Per-axis lines

L-458WAS
- spec fit: fit. words.py matches B1 (1)-(6). worklist.py matches B2 (1)-(11), B3 (1)-(4) and B4. Fix 1: `held_by_other` is the one test, called by hold_refused, take_over and set_checks. Fix 2: owner_checks uses `is not None`. Nothing extra is in the diff (`--stat` shows the four owns).
- tests (Q5): fit_with_fixes (findings 1, 2). Probe B-m1 was killed and B-m3 was killed. B-m2 (R2) survived. Every new test names its `expected from:` source. W1-W5, T2+T11 and T5+T8 are merged into one world each. There is no duplicate row.
- duplication and consistency: fit. `refusal_text` is the one list form. worklist's `refuse_all` calls it. `judged` is deleted and `text_problems` is the one non-raising form. One `for_value` and one `place_target` serve both the form pass and the write path. Searched for a second list helper: `"  - " \+|problems in one call|def (refusal|refuse)_?\w*\(` over forge/tools and forge/hooks. It finds dispatch.py::refusal, carry.py::refusals and _io.py::refused_lines. All three are first-wins or another job, and none is re-implemented.
- code quality: fit_with_fixes (finding 2, test code). Own complexity on the merged tree (crap_ratchet.own): set_checks 13, add_checks 9, cmd_set.run 9, text_problems 10, common_problems 15, question_problems 14. Every touched function is under 20. The longest is words.add at 27 lines. Nesting is 3 or less.
- one road: fit. Two store writers use one text form, with no language, project or case branch.
- factory node: none. There is no `factory/` path.
- VARIETY: fit. An unknown kind or a list kind is named, never crashed on (W5 row). An empty owner flag is refused by name.
- architecture: fit_with_fixes (finding 3). The diff touches AR-27 and AR-28 (an unknown is reported by name, now every one) and AR-29 (shape, presence and xref only). The commit names none of them. No producer or reader is removed.
- class completeness: walked worklist add, set and owner-set, and words add (fixed in the round). The siblings in the dispatch's list are still first-wins. journal.py::vet_fields plus D's new dispatch_note: a role-less 301-character note is refused for its length, then for its role, in 2 calls (measured). dispatch.py::refusal returns its first problem (traced). Both are outside B's owns, so they are proposed as node PN-BD-1 (Seam notes).

L-463WAS
- spec fit: fit. journal.py equals N1 items 1-3. dispatch_line.py equals N4 items 1-2. test_token_tools.py equals N3. The new test is N2 with F1's list assert and F4's `expected from:`. `import retro` and the tally assert are dropped and the Q5 door is asserted in test_dispatch_line.py (F2 as ruled). Code is 24 nonblank lines and tests are 23 (20+2+1), so tests are at most code (TESTING item 5).
- tests (Q5): fit. D-m1 (no `in ROLES` on `role:`) was killed by assert 1, `[0,0,2,2,0]`. D-m2 (no BEYOND check) was killed by assert 1, `[0,0,2,0,2]`. D-m3 was invalid and nothing was written. The Q5 door is shown by trace instead: in test_unprepared_id_is_told_with_its_door the only carrier of `note="role:builder handle:ab12"` is that door, because the asserted cause ends `prepare it first`. A `>` to `>=` mutant survives, as the draft says (the AT row is not written, R1).
- duplication and consistency: fit. `journal.ROLES` is a second copy of dispatch.py::ROLES. It stays under Lead ruling Q2 and is pinned by test_journal_dispatch.py assert 1. ROLE_NOTE and AGENT_NOTE_RE are reused, not copied. HAND_DOOR and the no-session door spell one command; the re-review explained why they cannot converge.
- code quality: fit. dispatch_note is complexity 7 over 16 lines. judge is 14, body 10.
- one road: fit. Hook and hand writes both reach `judge`. N4 changes only door text.
- factory node: none. There is no `factory/` path.
- VARIETY: fit. An unknown note form is refused by name with its door and never defaulted. The hook still exits 0 (EDGES green).
- architecture: fit. The commit line names AR-13, AR-14, AR-15, AR-27, AR-28 and AR-29, the same as the draft's 1.2. The readers (scan, retro.ROLE) are unchanged.
- class completeness: walked dispatch_note's two forms and the hook's no-line doors (told rows, the Q5 door, the no-session door). For the first-wins sibling in vet_fields, see PN-BD-1.

Both nodes together: words.py imports journal for session_id, next_id, Refused and the lock. D adds symbols only. Both diffs apply in turn to `git archive 3db2d1c4`, and all five files give `645 passed` (362 + 283).

## Findings

1. L-458WAS, tests, non-blocking (the draft marked R2 "edge only"; adding the row is the Lead's choice). Location: forge/tools/worklist.py::set_checks, the line `if a.take_over and held_by_other(rec, session):  # R2`. Mutant B-m2 changes it to `if a.take_over:` and test_worklist.py stays green (survived). Failure traced: `set L-1 --take-over` with no reason, on a record nobody holds, prints `refused: reason is empty` instead of today's `refused: --take-over is for a record another session holds in_work`. That is the first review's finding 2 coming back unseen. No test pins the take-over text: Grep `take-over is for` over forge/tests finds 0, while the control `nothing to set` finds 2. Fix, one line added to test_set_names_every_form_problem in forge/tests/test_worklist.py:
   `    assert refused(box, "--session", "s", "set", a, "--take-over") == (2, ["refused: --take-over is for a record another session holds in_work"])  # expected from: draft R2`

2. L-458WAS, test code quality, non-blocking, fix before merge. Location: forge/tests/test_worklist.py::test_form_before_candidates, the line `assert box(*A, "--question", "-")[0] == 2 and "--question is for --kind question" in box(*A, "--question", "-")[1]`. It makes two calls for one fact, and the text checked comes from a different run than the exit code. Fix: `code, out = box(*A, "--question", "-")` and then `assert code == 2 and "--question is for --kind question" in out`. Note on T8: the NoStdin class was not written. B-m1 (reading stdin for any kind) is still killed, but only by pytest's capture guard (`OSError: pytest: reading from stdin while output is captured`). The row therefore depends on capture being on, and CI runs without `-s`.

3. L-458WAS, architecture, non-blocking. The touched invariants are named nowhere in commit 35e6451c. Fix: the merge commit or the hand-back carries `AR: AR-27 AR-28 AR-29`. If the builder's hand-back (not given) already names them, this finding is closed.

## Seam and class notes

- Proposed node PN-BD-1. Owner: the Lead opens it (journal.py belongs to D in this round and dispatch.py to C, so both are outside B's owns). Title: "journal.py::vet_fields with dispatch_note, and dispatch.py::refusal, name every form problem of one call", with the one text form wherever the Lead's settled seam puts it (B's re-review: refusal_text down to journal.py). Measured on the merged tree, with a prepared t-5: `--note=<301 z>` gives `the note is 301 characters, over 300` (exit 2); `--note="zz no role"` then gives `the dispatch note names no role ...` (exit 2). That is two calls where one would do.
- COORDINATOR's seventh text still reads `seventh: <why>` (Grep: `role:builder seventh` 0 hits). After D merges, N1 refuses that note with the door. The edit is already ruled (Q6 B) and the Lead does it after the merge, so this is not a finding.
- Seams: B touches only its four owns and D only its five. retro.py, dispatch.py and session_start.py are untouched.

## Spot-checks

1. The draft's code against the built code: B's B1-B4 blocks and D's N1 and N4 texts were compared with the diff hunks. The only differences are the ruled fixes.
2. Line counts (nonblank `+` lines from awk over the diffs). B: code 226 (worklist.py 183, words.py 43), tests 99 (73+26). D: code 24, tests 23.
3. No other caller writes a role-less dispatch line through the write path. Grep `"--event"|journal\.main\(|journal\.write\(` over forge/tests and measure/tools hits only test_journal_dispatch.py and test_token_tools.py (positive control: test_journal_dispatch.py is hit). The test_worklist `_ev` rows are fixture lines and are never judged (I2).
4. Neither diff adds Cyrillic: Grep -P `^\+.*[^\x00-\x7F]` gives 0 and 0 (control: test_worklist.py gives 9). Neither adds a `noqa` (0 and 0).
5. B's commit line `axes: not a mechanism (...)` is a form that dispatch.py::MECH_CLAUSE accepts. worklist.py and words.py are mechanism rows (dispatch.mechanism_paths).
6. CI: neither branch is on origin (`git ls-remote` is empty), so no CI run exists to read. The ratchets stay with the batch CI.

probe: B-m1 killed, B-m2 survived, B-m3 killed, D-m1 killed, D-m2 killed, D-m3 invalid (anchor not unique, nothing written). There is no runner with `--root` for Python: forge/tools/mutate_once.py takes Go only. Following the dispatch, each mutant ran on a cp -a copy (scratchpad/t-10347WAS-1 for B, -2 for D, with the .git pointer file removed) through the scratch script t-10347WAS-tools/mut.py. The script asserts a unique anchor, keeps a byte copy, restores it and compares sha256. No mutant printed `restore-mismatch`. Controls in the same copies were green: `362 passed` and `31 passed`.

## Trail

- Read: both drafts (L-458WAS whole; L-463WAS sections 0-2 and 5-9), both plan re-reviews (whole), both diffs (whole). Also worklist.py (take_over, session_of, need_session, discovery_problem, state rules, field_value, agent_fields, question_value, box fixture), journal.py vet_fields, dispatch_line.py body, dispatch.py refusal, MECH_CLAUSE and on_mechanism, words.render, and COORDINATOR's seventh sentence.
- Worktree controls: B `pytest test_worklist.py test_words.py -q -p no:cacheprovider` gave `362 passed in 12.49s`. D `pytest test_journal_dispatch.py test_dispatch_line.py test_token_tools.py` gave `283 passed in 33.79s`. Both trees printed an empty `git status --porcelain` afterwards.
- Merged tree: scratchpad/t-10347WAS-3 is `git archive 3db2d1c4` with both diffs `git apply`-ed (`APPLIED-BOTH`). The five files gave `645 passed in 43.80s`.
- Mutant tails: B-m1 `FAILED test_form_before_candidates - OSError`, `1 failed, 245 passed`. B-m2 `253 passed`. B-m3 `FAILED test_owner_set_names_every_form_problem`. D-m1 `assert ([0, 0, 2, 2, 0] == [0, 0, 2, 2, 2]`. D-m2 `assert ([0, 0, 2, 0, 2] == ...`. D-m3 `AssertionError: ('anchor count', 2)`.
- Complexity: crap_ratchet.own over the merged tree (numbers above).
- Worktree file sha256 values were taken before the probes and checked after them: worklist.py, journal.py and dispatch_line.py are all `OK`. In the main checkout this review wrote only this file.
