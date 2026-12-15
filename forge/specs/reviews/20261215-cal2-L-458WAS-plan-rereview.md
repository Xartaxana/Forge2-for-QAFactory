# Plan re-review: L-458WAS draft fix round r1 -- critic t-10342WAS

Reviewed: forge/specs/20261215-cal2-L-458WAS-draft.md at head 4d3839d5 against the first-reviewed head e50ec7b2 (scratchpad/l458-r1.diff equals `git diff e50ec7b2 4d3839d5` of the draft, cmp). First verdict t-10336WAS. Plan gate: the draft code applied on a scratch copy to measure it; no code judged.

verdict: overall: fit_with_fixes -- the blocker (S2) is answered and measured; R2-R6 answered as ruled; two non-blocking fixes for the build (findings 1, 2)
verdict: R1 (finding 1 of t-10336WAS, blocker): fit -- guard gone from add_checks; `box(*A, "--priority", "")` -> 2 `refused: --priority takes P1|P2|P3|none` on the draft, 0 on today's code; `--release ""` and `--milestones ""` -> 2 on the draft, 0 today (siblings walked, one fix covers them)
verdict: R2 (finding 2): fit_with_fixes -- take-over of an open record with no reason -> `refused: --take-over is for a record another session holds in_work`, byte-equal to today; the condition is a third copy of the held test (finding 1)
verdict: R3 (finding 3): fit -- one `for_value`; `--for takes` once in worklist.py on the draft copy (control: `--stage takes` once); add and set give today's text
verdict: R4 (finding 4): fit -- Edges B1 line and I4 name lock-busy exit 1 as the one exit-code change
verdict: R5 (finding 5): fit -- T12 cut, no T12 left in the draft (grep 0); T4[title] kept
verdict: R6 (finding 6): fit -- four reader lines present; `base d7ed7de is origin/main: yes` reproduces (`git fetch origin main`, rev-parse d7ed7de3)
verdict: D1 (designer, ruled by the Lead): fit -- premise reproduces: today's cmd_add judges plain_values before the candidates and need_session, agent_fields and new_record's discovered_from after them (worklist.py::cmd_add)
verdict: sections 2 and 6 cut: fit -- no ruling or option lost: F1 a/b, F2 a/b, F3 a/b, F4 a/b/c all present; section 9 unchanged but the D1 line; lost only reasoning prose (F4 (b)'s "new unknown state, git unreadable"; the retro's Q3 quote, cited by key instead)
verdict: tests (Q5): fit -- 23 rows; 19 red on today's code, 4 green-before as in the first review (T4[title], W3: I5 by design; T8, W5: direction-(b) guards); T13 red-before (exit 0 today); no duplicate added
verdict: duplication and consistency: fit_with_fixes -- `--for` judge single now; the held-in_work test now stands three times (finding 1)
verdict: code quality: fit -- own complexity on the draft copy (crap_ratchet::own): set_checks 14, add_checks 9, for_value 2, owner_checks 5; all under 20; set_checks 20 lines, add_checks 23
verdict: one road: fit -- unchanged from the first review; r1 adds no language, project or case branch
verdict: factory node: none -- forge only, no factory/ path
verdict: VARIETY: fit -- an empty owner value is now refused by name at add, never silently dropped (was written as absent)
verdict: architecture: fit -- r1 touches no invariant beyond I3 (now held for `--for`) and I4 (lock-busy named)
class completeness: walked the truthiness guard over OWNER_FIELDS in add (fixed), owner_checks (finding 2), cmd_set `owned` (empty flag: session optional, agent_fields refuses: one problem, fine), cmd_add write path (now reached only with non-empty values); the held-in_work test at hold_refused, take_over, set_checks (finding 1)
probe: none -- plan gate, and no runner with `--root` exists (tool: none yet); killing power read from the red-before run

## Findings

1. Non-blocking for the plan, fix before merge (code quality, copy), draft B3 (2) `set_checks`, the line `if a.take_over and rec["state"] == "in_work" and rec.get("by") != session:`. The test "held in_work by another session" now has three copies: worklist.py::hold_refused (`rec["state"] == "in_work" and rec.get("by") != session_of(a)`), worklist.py::take_over (its negation), and this one. If take_over's rule moves (e.g. a stale-hold exemption), set_checks keeps judging the reason for a take-over the write path refuses: R2's regression returns silently. Fix: one predicate `held_by_other(rec, session)` called by take_over and set_checks (and hold_refused); R2's meaning unchanged.

2. Non-blocking, draft B3 (4) `owner_checks`, the line `if not any(getattr(a, f, None) for f in OWNER_FIELDS + ("before", "after")):`. Same surface as R1 (truthiness over OWNER_FIELDS). Measured: `owner-set <id> --priority "" --by pane` -> draft `refused: 2 problems ...: owner-set needs one of --priority, ... / --priority takes P1|P2|P3|none` (the first item contradicts the call: --priority was given); today `refused: owner-set needs one of ...`. Nothing written either way. Fix: `is not None` in that test, so a lone empty flag gets one problem, `--priority takes`, as add and set now do.

## Seam and class notes

- Seams unchanged: manifest owns the four part-B files; retro.py is part A's (it moved since e50ec7b2: L-457WAS recut; STORE_REFUSAL untouched), its refusal-counter tests pass on the draft copy (50 passed).
- The first review's proposed node (refusal_text down to journal.py) stays the Lead's; r1 records it as settled at acceptance.

## Spot-checks

1. Draft (r1) applied on a copy of 4d3839d5: worklist and words tests 365 passed (342 existing selected + 23 new; `-k "not zz"` also deselects 2 existing rows whose ids hold `zz`).
2. Today's code with the same 23 rows: 19 failed, 346 passed. Pure rows (T7, T9, W6) fail by AttributeError at call, not at collection.
3. Edges of the dispatch: empty owner flag at add refused (R1 verdict line); take-over with no reason on an open record meets today's state refusal (R2 line); one `--for` judge (R3 line).
4. Volume (TESTING.md item 5): nonblank `+` code lines 225 (worklist.py 180, words.py 45; my rendering uses r0's longer docstrings, about 6 lines more than r1) against 135 nonblank test lines (worklist 91, words 44): fits. Read as net lines (225 - 126 deleted = 99) it would not; item 5 names no counting carrier, and the first review used added lines: the Lead's reading.
5. retro: `refusal_count("refused: " + refusal_text(["a","b","c"]))` = 1 on the draft copy.
6. Draft byte size: `wc -c` 39943, under 40,000.

## Trail

- Read: the draft (whole), the first review (whole), the r1 diff (old sections 2, 6, 7-9 and section 3 diffed), worklist.py::cmd_add, hold_refused, take_over, set_state; TESTING.md items 3-8; retro.py diff e50ec7b2..4d3839d5.
- `git archive 4d3839d5` into scratchpad/t-10342WAS-1 (draft) and -2 (today); apply scripts copied from t-10336WAS-1 into t-10342WAS-tools and patched for R1-R3 by patch_r1.py (anchors asserted, `patched 4`); rows from t-10336WAS-2 less T12, plus T13 and `zz_probe` rows.
- Copy 1: `pytest forge/tests/test_worklist.py forge/tests/test_words.py -q -p no:cacheprovider -k "not zz"` -> `365 passed, 5 deselected in 15.02s`.
- Copy 2: same -> `19 failed, 346 passed, 5 deselected in 13.98s` (T13 among the failed).
- Probes `-k zz_probe -s`: copy 1 `EMPTY --priority 2 refused: --priority takes P1|P2|P3|none`, `--release 2 refused: --release takes yes|no`, `--milestones 2 refused: --milestones takes keys ...`; `TAKEOVER 2 'refused: --take-over is for a record another session holds in_work\n'`; `FOR-ADD`/`FOR-SET` `(2, refused: --for takes lead|architect|owner)`; `OWNSET (2, 'refused: 2 problems ...')`. Copy 2: EMPTY x3 exit 0 (`L-1KTC`, `L-2KTC`, `L-3KTC`), TAKEOVER and FOR identical, `OWNSET (2, 'refused: owner-set needs one of ...')`.
- Copy 1: `pytest forge/tests/test_start_tools.py -k "retro or refus"` -> `50 passed, 14 deselected in 10.63s`.
- `git rev-parse origin/main` before and after `git fetch origin main` -> d7ed7de301daa229a7c687ac5bbfee72f9067275; `git log d7ed7de..origin/main` over the four owns: empty.
- Main checkout: no write by this review (`git status --porcelain` shows another session's draft only).
