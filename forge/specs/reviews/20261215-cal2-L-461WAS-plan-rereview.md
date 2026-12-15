# Plan re-review: L-461WAS draft r1 (designer t-10329WAS), critic t-10340WAS

Reviewed: forge/specs/20261215-cal2-L-461WAS-draft.md at 8a82a554 (unchanged at HEAD 5da9069c: `git diff 8a82a554 HEAD -- <draft>` is empty), against the first verdict (t-10334WAS) and rulings R1-R8 and Q6. Measured on the draft code and tests applied to scratch copies (t-10340WAS-1: draft; t-10340WAS-3: today's code with the new tests).

verdict: fit_with_fixes -- 0 blocking findings; F1 and F2 are resolved and measured; four new findings (F11 fix before merge; F12-F14 non-blocking)

## Verdict lines

- draft L-461WAS r1: fit_with_fixes -- F11 to F14
- F1/R1 (unresolved default says why): fit -- measured. With origin/main deleted, the first line of `ci.py --local --head HEAD` is `base: none -- refs/remotes/origin/main does not resolve here (no such ref); pass --base <ref> or git fetch origin`. A direct `lint_ratchet.py` prints the same note, then `raises not judged: no base`, exit 0
- F2/R2 (one run, one base): fit -- measured. `ci.py --local --base-fallback refs/remotes/none/main --head HEAD` prints `base: d7ed7de3... (origin/main as last fetched; no --base given)` once. lint and clone then judge `born: d7ed7de301da ...` through FORGE_BASE, and no job prints a second base line
- F3/R3: fit -- the drift line printed in that run reads `py -3.12 -m pip install -r forge/ci-requirements.txt, then py -3.12 -B forge/tools/universality.py (Windows); python3.12 ... (elsewhere)`
- F4/R4: fit -- section 1 and the section 4 race row
- F5/R5: fit -- the N5.1 text matches the code. An exception other than ss.Cannot reaches `HIO.guard(..., "refuse", ...)` (pre-push, last line)
- F6/R6: fit -- named, and measured live: this checkout is diverged from origin/main (28 ahead, 2 behind). On that tree, carry and refs report 132 and 279 findings both against the default tip and against the merge-base, so the wrong-way case is real in shape but adds no red today
- F7/R7: fit -- the `--update` row asserts `"base:" not in stdout` with GITHUB_ACTIONS deleted, and it is green on the draft. By trace, the row is red without R7: tmp_path is not a repo, so base_of would print the `fatal:` note
- F8/R8: fit -- section 7 rows
- F9/R8: fit_with_fixes -- the cuts are made; the volume is over the cap (F11)
- F10/R8: fit_with_fixes -- keyed by variable; F13
- edges (brief): fit -- the default resolves or says why; one base per run; Actions as today, measured with GITHUB_ACTIONS=true (lint output is byte-equal to today's `raises not judged: no base`; the narrow set is 354 passed), except the named race
- tests (Q5): fit_with_fixes -- F11; the new rows are red on today's code and green on the draft (spot-checks)
- whole-output tests outside part C's owns that the base line breaks: none found. 14 files, 1997 tests, ran off Actions on the draft and on today's code with identical results (trail). There is nothing to flag `decomposable:`
- one road: fit -- one default (ci.DEFAULT_REF and default_base), with base_of and pre-push reading it. Proposed node, residual of the first verdict and not this draft's defect (owner: Lead; its id comes from `worklist.py add`): journal.py's owns check (part D) and session_start.py (part E) should read ci.DEFAULT_REF after D and E merge. forge/worklist.yaml has no row for it: Grep `DEFAULT_REF` gets 0 hits (positive control: the same grep with a second alternative hit L-3)
- factory node: n/a -- no factory/ path
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- runs_locally replaces the two copies (ci.py:140, dispatch.py:584). One drift printer covers judge and update_with_record. The one duplicate row is in F11. env_door's size_ratchet special case is now redundant for FORGE_BASE (F13). Grepped `get("local"`, `not judged here: python` and `origin/main` over forge/tools and forge/hooks
- CODE QUALITY: fit -- crap complexities from the measured run: base_for 4, default_base 4, base_of 7, drift_line 2, env_door 3, envs 6, run_all 16, main 10, update_with_record 16, all under 20. No new function over 60 lines or 3 levels deep; pyflakes is clean on the five files
- VARIETY: fit -- an unknown host (any GITHUB_ACTIONS value other than `true`) gets the default and its line. An unresolved ref gets the note. No silent default, no block, no hand-off
- Architecture: fit -- F245 is kept. FORGE_BASE has one writer (job_env). FORGE_CI_LOCAL has two writers (job_env, pre-push::run_ci), which section 1 names. TESTING rule 7 and item 5 are named
- readers: fit -- the new section 7 rows are answered
- hygiene: fit -- the nine owned files hold 0 CR (positive control: a scratch CRLF file counts 1)
- probe: none -- plan gate; no runner with `--root` (tool: none yet). Red and green on both trees stand in for kills (spot-checks)

class completeness: walked (a) every base_of job of the list in a real run, with the default resolved and unresolved, plus the {base} jobs; (b) both drift printers; (c) both env doors and the size_ratchet text; (d) the 14 test files outside the owns that run base_of callers; (e) the Actions side of every new row.

## Findings

F11 (fix before merge, tests; draft:308-309, 334-385). The count "test lines about 80" is unmeasured. Measured on a scratch writing of sections 5a and 5b with `git diff --numstat`: 152 test lines added (test_ratchets 125, test_quality_ratchets 14, test_dispatch_paths 13) against 103 code lines added (ci 61, ratchets 16, dispatch 16, crap 6, suppress 3, pre-push 1). The rule "stop at the last whole test" then drops T12 and T17. Those are the only rows on N6 (R7, and suppress's drift line) and on N4.5 (ENV_DOORS). Weaker rows above them get written:
- T1's `nope -> Refuse` row duplicates test_ratchets.py:314 (`--base nope` -> "base nope: not a commit"), and base_of's Refuse branch does not change.
- T9 tests an internal function (crap.tests_command), while T11 is the door row for crap `--local`.

Fix: cut T1's `nope` row and T9, weakest first. Move T12 and T17 above T4. Re-count against code lines, and report any row past the cap as `tests not written: <row> -- over budget`.

F12 (non-blocking, text; draft:453-454). Q6 says "up to 8" jobs. With origin/main deleted, one `ci.py --local --head HEAD` run measured 9 jobs printing the note (lint, clone, crap, size, universality, suppress, rule-cuts, carry, refs), plus ci.py's own line: 10 lines. The ruling does not change; correct the number.

F13 (non-blocking, quality; draft:241-248). env_door matches size_ratchet first. Input: `` `FORGE_CI_LOCAL=1 python -B forge/tools/size_ratchet.py` ``. Measured output: `use the tool's own flag (size_ratchet.py --base)`, which is the wrong door for that variable. Keyed by variable, `FORGE_BASE=x ... size_ratchet.py` would get `--base` anyway, so the special case only preserves today's bytes, and test_env_prefix_warning does not read them (the draft's own contradiction note). R8 ruled "keeping the size_ratchet text". Proposal for the Lead: drop the special case, or match it only when FORGE_BASE= is in the run.

F14 (non-blocking, text; draft:316, 320-322). 5a says its edits "break without them", but T10 does not. On the draft code without the test edits, 7 rows failed (test_ci_base[False-False], 4 x test_crap_clause, test_ci_jobs_line, test_ci_jobs_critic_with_owns_and_no_owns), and test_list_rules was not among them: its `has` "not judged here" still matches. T10 is the R3 row (red on today's code once edited), so it belongs in 5b, or the 5a sentence should be reworded. The 5a T13 edit (LINE) also fixes test_ci_jobs_critic_with_owns_and_no_owns; name it.

## Seam and class notes

- `refs.py check` reports 290 findings with no base on today's code and 279 with any base on the draft. That is a sibling's behaviour, named only; no edit.

## Spot-checks

- New rows red on today's code (t-10340WAS-3, today's code with the new tests): 34 failed. Rerun with only a `DEFAULT_REF` attribute added to ci.py (the AttributeError at monkeypatch setup is not a behavioural red): T1 rows note/none/fatal/zeros/empty/false/True, T2 rows 1, 4, 5 and 6, T3, T6 `--local`, and T4 are behaviourally red; T5's two rows, T9, T11, T12, T17's two variable rows and T10 are red without a shim. Rows green on today's behaviour are guards: T1 Actions/env @c2/arg @c2 (`nope` is F11) and T2 rows 2-3. ci.py was restored from a byte copy; its sha256 equals the main checkout's (f53b0582...).
- Draft tree: 354 passed off Actions and 354 passed with GITHUB_ACTIONS=true (control on today's code before edits: 324 passed).

## Trail

Read: the draft and the first review (whole); ci.py (whole); ratchets.py, suppress_ratchet.py, crap_ratchet.py, dispatch.py at the edit sites; pre-push grep; test_ratchets.py 1-62, 205-245, 340-530; test_quality_ratchets.py 1-44, 94-116; TESTING.md item 5.

Commands (python 3.13.18, unset GITHUB_ACTIONS, FORGE_BASE, FORGE_CI_LOCAL):
- `cp -a` to scratchpad/t-10340WAS-1 and -3; applied by t-10340WAS-2/apply.py (N1-N6) and tests.py (5a, 5b).
- `pytest test_ratchets.py test_quality_ratchets.py test_dispatch_paths.py -q`: today 324 passed; draft code only, 7 failed / 317 passed; draft code and tests, 354 passed; the same with GITHUB_ACTIONS=true, 354 passed; today's code with the new tests, 34 failed / 320 passed.
- `ci.py --local --base-fallback refs/remotes/none/main --head HEAD`: line 1 `base: d7ed7de301daa229a7c687ac5bbfee72f9067275 (origin/main as last fetched; no --base given)`; failed: carry, refs (pre-existing; today's code fails both too).
- `git update-ref -d refs/remotes/origin/main` (scratch), then `ci.py --local --head HEAD`: line 1 is the none note; the note appears 10 times; exit 1 (carry, refs). Then `lint_ratchet.py`: the note, `raises not judged: no base`, exit 0. With GITHUB_ACTIONS=true: `raises not judged: no base`, exit 0. The ref was restored to d7ed7de3.
- Outside the owns, off Actions, draft vs today: test_budgets, carry, refs, rule_cuts, score, seeded, go_checks, band, start_tools and irreversible gave 1167 passed vs 1175 passed (the copies differ in collected spec rows), with no failures on either side. test_worklist, token_tools, factory_build and hooks: 830 passed vs 830 passed.
