# Review: pre-start gaps draft part 1 (critic t-9694, plan gate, 08.12.2026)

Draft `forge/specs/20261208-spec-walk-prestart-gaps-draft.md` (designer t-9688), reviewed at 47266e6. Passages are named by their key (PGn) and cards by their id.

## Verdict lines

- olds: fit -- 38/38 Olds found exactly once in their target at HEAD (35 in spec parts, PG20-PG22 in the five-projects draft); no PG Old overlaps another PG, five-projects or L-14 Old (PG18 ends 1 char before P26: disjoint).
- five-projects seam (PG20-PG22): fit -- each says "applies after" P38/P39/P41, targets part3b; nothing edits that draft (note 18).
- R1 one home (A9): blocker -- findings 3, 4.
- R2 variant: blocker -- findings 2, 5.
- R3 pass revisions: fit_with_fixes -- finding 10.
- R4 G4.2: fit_with_fixes -- finding 13 (no test row).
- R5 manual obligation: blocker -- finding 1.
- evidence context (R1 tail): blocker -- findings 6, 7.
- one road: blocker -- finding 8 ("screens" a fixed form).
- factory node (`project differs:` / `free agent:`): fit_with_fixes -- C4-2 not updated (finding 8); C4-1 `free agent:` "unchanged" not argued against PG26 (finding 9).
- variety: blocker -- finding 5 (a gate passes on an unknown variant value).
- architecture: fit_with_fixes -- AR-27/AR-28 named; AR-7 touched by PG23, not named (finding 7).
- tests: fit_with_fixes -- every card's test line is named (section 3); rows missing (finding 13).
- readers: fit -- plan.json, refs.json unchanged (no heading or id change); amended-by and deps readers missed (finding 11).
- class completeness: walked A9 edges and keys, A30 (c) and its K5, C3-5 Not proven, C3-2 supplied, C4-4 run/record/capture/attach, `stand.py probe`, C4-1 resume/refused/K8, C4-2, frame 2a/2f/G4.2, A25 actions-only. Leftovers: findings 2, 11, 12, 15.
- part 2 seam: fit -- no part 1 passage blocks Q3-Q11 (note 17).
- probe: none -- plan gate, no code.
- closing: unfit -- 7 blockers, failure_class: capability (finding 1 may need the Lead's word). The fixes are local to passages; no rewrite.

## Findings

1. **blocker -- R5 narrowed (PG20, PG21, PG16 K13, section 1 axis 3).** R5 moves A25's actions-only rule earlier, and A25 (part5) reads: "Neither a matching runner form nor exit code supplies the obligation's verdict". PG20 changes only P38's `summary: unknown` clause. Axis 3 says "A form match still follows the summary". Input: a codegen replay with no assertions, run by the project's runner on a `mode: manual` obligation, prints "1 passed". A `runner-forms.yaml` row matches it, so the result is `green`. R5 says this is never green. Section 0 item 3 ("R5 applies it earlier") and "narrows: none" are both untrue. Fix: no exit code and no summary gives a manual obligation `green` (`pending`), or the narrowing is declared and the Lead rules on it.

2. **blocker -- variant road incomplete (PG3, PG26, PG2, PG11).** `--variant` exists on `run`, `capture` and `attach` only. `stand.py probe` has none (A9 Delivers `probe --story`), `run_tests.py record` has none, and a supplied row has no `variant` field. PG3 counts probe rows in "a variant's current build", and PG26 identifies the build at resume by `probe`. Input: variants `defective` (41) and `clean` (42), saved greens on both, then a resume. The probe measures key `stand`'s own command and lands as `default`, so one variant's greens are "another build" at every resume. With per-variant commands only, the probe is `unmeasured` and a question follows at every resume. A supplied green is compared with `default`, which is not a named variant. Fix: give `probe` and `record` a variant and give supplied rows one, or say how each row of these three kinds maps to a variant.

3. **blocker -- second home for the build rule (PG1 against PG3).** PG1 counts a supplied green "only when its stated build equals the build measured in this attempt". PG3 compares with "the current measured build" (the variant's latest row). Input: this attempt measured 42, then another group's later run measured 43, and the supplied row states 42. PG1 counts it; PG3 does not. Inside PG3 itself, "counts as green only on the measured build of the attempt it belongs to" disagrees with the G6.2 comparison against the current build. Also, C3-2's "stays in the row as its applicability" is untouched, so the stated build has two carriers (words and `stated_build`). Fix: PG1 points to A9 only ("judged at use by A9's build rule, field `stated_build`"), and PG3 states one comparator.

4. **blocker -- story-wide against per-variant scope (PG4, PG7, PG8, PG9, PG5 K9, PG6, PG35, axis 13).** "No build measured anywhere in the story" is story-wide, while PG3's exception is "beside a measured row of its variant". Input: variant A measured, variant B with no build command. B's green fits neither clause, and PG3's absolute first sentence then makes it not green. Section 0 item 1's own reading (unknown only when its variant has a measured row) is per variant. Fix: say "for its variant" in every listed passage. Edge on the same surface: an `evidence` row with no `product_build` (a performer's `record.py add`; C3-1 accepts a missing typed field) has no stated reading. Proposed: read it as `unmeasured: not recorded`.

5. **blocker -- an unknown variant value passes (PG11, PG3; variety).** "A name the key lacks is kept as said and named" forms its own (build, variant) bucket, where a green always equals its own current build. Input: `clean` is now 43, and a run with `--variant clen` (or with `--variant` left out while variants are named, so `default`) is green on 42. It is counted. RULES Universality: "the gate never passes on such a shape"; frame AR-27. Fix: a green under a variant the key lacks is not counted until the role or the person maps it.

6. **blocker -- `attempt` has no producer (PG14, PG16 K12).** Frame 2f event fields carry no id. C4-6 delivers only `journal.py write`, frame 2f names `dashboard.py` as the reader, and `exit_check.py` also reads launch events, so "read through `journal.py`'s reader, C4-6" names a function nobody delivers (RULES One action; Continuity producer). A relaunch of the same story, stage, group and agent writes a second `launch` event (C4-6 "By agent": several launches per agent), so the match finds two events. Fix: name the reader (a C4-6 passage) and the event's id, and pick "the latest launch event by start before the capture" (or a launch id in the env).

7. **blocker -- the critic's `results` row (PG23, PG24, PG25).** C4-2 Delivers and the frame 2a writer list let the critic write `critic_findings`, `probes` and `reason_verdicts` only. PG23 names no command for a `results` row (RULES Contracts: a required field comes from a command in the role's permitted set). "Screens the run showed": a fresh critic cannot see what was shown during the run. Saved screens outside the run's kept output or its `--report` files are not tool-recorded (frame AR-7, P26), so a green could rest on mutable, unhashed files. Fix: `record.py revise <pending id>` from a `critic.py` launch, over the run's `--report` files or `evidence` rows only; name AR-7.

8. **fix (blocks apply) -- "screens" is a fixed form (PG20, PG23, PG24, PG37).** A manual obligation on a CLI or API product leaves text, not screens, so the passages fail the one-road check. C4-2's `project differs:` gains no line. Fix: "the output and artifacts the run kept (any kind)", plus a C4-2 `project differs:` clause.

9. **fix (blocks apply; R1's half against RULES, the decision is the Lead's) -- PG26 asks before other sources.** RULES Continuity asks the person "when other sources cannot establish freshness". Its safe default where nobody answers is "run again". RULES Universality sends work to the role first. PG26 goes straight from a failed identification to `ask.py`, and it has no move in a mode without a person (comparison, night) or when the answer is deferred. Axis 9's "only she can say" overlooks the relaunch, which PG26 already uses for "another build". Fix: the performer's other authorized route or a relaunch of the saved checks comes first, the question carries what was tried, and a no-answer mode relaunches.

10. **fix -- PG27, PG28 singular build.** "The current build and stand variant of those rows" is singular, but the rows may have runs on two variants. An `unmeasured` build at the refusal or at the match is not covered (RULES Continuity: "void once they move"). Fix: a set of (variant, build) pairs, and unmeasured at either end voids the pass.

11. **fix -- card readers.** PG2 makes A9 amend C4-1, but C4-1's `amended by:` line lacks A9. C4-4's `deps:` lacks C4-6 (PG14's journal read). Fix: two passages.

12. **fix -- A30 (c) against PG3 (sibling: the K5 class).** A30 (c) gives a fix green on an unmeasured build G6.2 `not proven: build not identified`. PG3 gives the same green, beside a measured row, "build not confirmed". That is two names for one G6.2 state, and PG9 does not reconcile them. Fix: one string, with A30 (c) pointing to it.

13. **fix -- test rows.** These rows are missing: G4.2 per obligation (walk item 2: evidence on CHK-1 does not close CHK-1.2), with no card line carrying it; `stand_state: unknown` (PG14) in PG17; an unknown variant name in PG6 and PG17; resume with no build source in PG36 and PG30; relaunch `attempt` in PG17.

14. **fix -- key `stand` `variants`.** `since`, `source_must_be` (and that of a per-variant build command, A10) and the finding road are unstated (RULES Every config key has a default).

15. **fix -- C3-5 reader unverified.** The draft labels `estimate, not verified` the claim that `docs_build.py facts` Not proven lists the new reasons. C3-5 names "Not proven" without its sources (Grep, trail). RULES Continuity wants the reader named before apply. `pending` placed in both Not proven and Left to you needs one reading (RULES Text: one packet).

16. **note** -- PG16 K13 repeats PG21's K1 clause (keep one); PG26's class "the current build's identity" is no row of a person-class table (name it: C4-3 "confirmation of ... current input" or the L-14 table); C4-1 K8 "G4.2 debts on CHK-7 and CHK-8" stays check-level after R4 (PG29 could use obligation ids).

17. **note -- part 2 seam.** PG31 (C4-1 `project differs:` "supplied material"), PG30 (C4-1 keys) and PG35 (C3-3 test) sit where Q3's passages may land: part 2 keys to these News. A25's "its manual verdict stays the performer's" against PG23's critic closer is a twin for part 2's Q10 A25 passage. Both are closable.

18. **note -- PG20-PG22.** Section 1's "change its P38, P39 and P41 New text" reads as an edit of that draft; better "apply to part3b after them". The five-projects draft changed between 00dcf4c and HEAD (161 lines), and L-153 may change it again; then PG20-PG22 are re-keyed.

19. **note -- R6/Q1 (a)** is the existing A9 edge ("an unknown build cannot prove a difference", named), not a new break of AR-27.

## Seam and class notes

Surfaces walked: variant (run, record, capture, attach, probe, supplied, pass match, resume: 2, 5, 10); attempt (launch, relaunch, outside a launch, parallel groups: 6); build-name class ("build not identified" / "not confirmed" / "on another build" / "supplied build": 12).

## Spot-checks

- Base: `git diff --stat 00dcf4c HEAD -- forge/specs/2026112*-spec*.md` prints nothing (the spec parts are unchanged). The five-projects draft differs from 00dcf4c, and nothing differs from 5e5b4b8.
- Readers premise: `grep -c -i forge2-light-factory-spec` -> plan.json 97 lines (102 hits), refs.json 14. The draft's "97" counts lines.
- `stand.py status` (PG14): A29 amends A9 with "`stand.py` + `lease`, `release`, `status`" -- it exists. A Grep for the literal "stand.py status" missed it; the A29 read is the positive control.
- No journal reader: Grep `journal(\.py)?('s)? (reader|load|read)` over the spec parts -> only part9's forge `journal.load` (the positive control of the same shape).
- `setup_stopped` homes: C4-4 and A25 only, so `pending` needs no second enum passage.

## Trail

Read: the draft whole; factory/RULES.md whole; frame section 1 (invariants, variety walk), 2a (incl. `refused`), 2f, 3 G4 rows; part3 C3-1 (writer, edges), C3-2 supplied, C3-3 predicates and test, C3-5 lists; part3b C4-1, C4-2, C4-4, C4-6, C4-3 (mode lines); part4-2 A9; part5 A25 actions-only; part8 A29 amends, A30 (c), keys; the pre-start walk items 1, 2, 7, 11, 12; the five-projects draft P15, P26, P38-P41, P55; the L-14 draft passage list; refs.json head. factory-design.md was not reread: no finding rests on it.

Commands: a Python counter over each `Old: «...»` in its target (38 x 1); a span-overlap scan over PG, the five-projects (37 spans) and L-14 (18 spans) Olds; a scan of the News for draft pointers (none); the git diffs and the Greps above; `python -B forge/tools/refs.py check` (hand-back).
