# Re-review: pre-start gaps part 1 r2 and part 1b (critic t-9708, plan gate, 08.12.2026)

Reviewed at 209c6bd: `forge/specs/20261208-spec-walk-prestart-gaps-draft.md` (part 1) and `forge/specs/20261208-spec-walk-prestart-gaps-part1b-draft.md` (part 1b, new). They answer verdict t-9694 (`forge/specs/reviews/20261208-spec-walk-prestart-gaps-review.md`) under rulings R7-R13 (`forge/specs/20261208-spec-walk-prestart-gaps-seams.md`). Passages are named by key. A line `<file>:<n>` is the passage's line in the draft at 209c6bd.

## Verdict lines

1. olds: fit -- 46/46 Olds found once at 209c6bd (19 in part 1, 27 in part 1b; occurrence count over the target text). Simulation: with all 46 PG News applied, the count of every part 2 Old (38), five-projects Old (64) and L-14 Old (17) is unchanged. With part 2 or the five-projects draft applied first, every PG Old is still found once. No span overlaps.
2. split: fit -- r1 had 38 keys. r2 has 19 + 27 = 46 = 38 - PG21 - PG22 + 10 new (PG3b, PG38-PG46). Each key appears once across both files. PG13, PG15, PG19 and PG32 are byte-equal to r1. Nothing is lost or doubled. Sizes: 38,994 and 15,857 B (`wc -c`).
3. PG21/PG22 withdrawal against R12: fit -- PG20 now keys to the HEAD C4-4 edges and covers any form and any exit code ("stands over the summary and exit-code edges here"). PG16 K13 and PG17 carry the key and the test rows. P38, P39 and P41 still apply (simulation).
4. finding 1 (R12): fit.
5. finding 2 (R9, variant road): blocker -- finding 1.
6. finding 3 (R7, one home): blocker -- finding 3. fit_with_fixes on finding 4.
7. finding 4 (R8, per variant): fit_with_fixes -- finding 6.
8. finding 5 (undeclared variant): fit -- PG3a, PG3, PG5 K10, PG6, PG17.
9. finding 6 (R10, attempt): fit -- PG39, PG44, PG11, PG14, PG16 K12.
10. finding 7 (R13, critic row): blocker -- findings 2 and 3. Note 9 covers the reader.
11. finding 8 ("screens"): fit -- PG20, PG23, PG24, PG37, PG42. Similar class outside the owns: see the seam notes.
12. finding 9 (R11, resume): fit -- PG26, PG30, PG31, PG36, axis 9.
13. finding 10 (pairs): fit -- PG27-PG29, PG33, PG34.
14. finding 11 (readers): fit -- PG43, PG41.
15. finding 12 (one name): fit -- "build not confirmed" survives only in the Revision line, as history.
16. finding 13 (test rows): fit_with_fixes -- finding 7.
17. finding 14 (key `variants`): fit -- PG2 matches the sibling fields in A9's amends (`source_must_be: any`, `since: 1`).
18. finding 15 (C3-5): fit -- PG38, PG46.
19. notes 16-19: fit -- PG45 uses the frame's obligation id form; PG26 cites C4-3's existing scope "confirmation of ... current input".
20. diff beyond the fixes: fit -- every new or changed passage maps to a Revision line. The one-line frame change in 209c6bd (the 2e pointer) touches no PG Old.
21. one road: fit_with_fixes -- finding 5 (the `record` road has no build). "screens" is fixed inside the owns.
22. factory node: fit -- the changed answers are PG7, PG8, PG18, PG19, PG31 and PG42. C4-1 and C4-2 `free agent:` are argued in section 1.
23. variety: fit -- an undeclared variant is refused through a door, with the declared list; `attempt` outside a launch is named; a row of an undeclared variant is not counted.
24. architecture: fit -- AR-7, AR-27 and AR-28 are named. The 2f `attempt` field has one producer (launch code) and named readers.
25. tests: fit_with_fixes -- finding 7 (duplicate rows), finding 4 (a missing row).
26. class completeness: walked variant carriers (run, record, probe, capture, attach, supplied, resume, pass match), the build placement of each row kind (run, record, probe, evidence capture/attach/add, supplied, critic revise), attempt (launch, relaunch, outside, parallel groups), the A9 siblings of PG3 and the "screens" class. Leftovers: findings 5, 6 and 8, plus the A20/C3-5 node in the seam notes.
27. probe: none -- plan gate, no code.
28. closing: unfit -- 3 blocking findings (1-3). failure_class: capability. Each is a one-clause fix local to its passage. No rewrite is needed.

## Findings

1. **blocker -- the variant's carrier is stated two ways (part1b:20 PG14, part1b:26 PG16 K12, against part1:93 PG3a, part1b:14 PG11, part1b:16 PG40, part1b:18 PG13, part1b:22 PG15).**
   - PG14 lists `variant` among the context fields "filled by the tool, never typed by the role".
   - K12 says those rows carry `variant` "from the run context, none an option the role types into the row".
   - Every Delivers passage gives `--variant <name>`, which is an option the role types.
   - Input: K12's test row asserts that `capture` takes no variant option, while PG17's row calls `capture --variant clean`. Whatever is built, one of the two rows fails.
   - R9 points both ways: "filled from the run context", yet "a run with no variant is refused" (that is an argument).
   - Fix (the reading of R9 is the Lead's): recommended, the tool's validated `--variant` argument (small choice 3). Take `variant` out of PG14's never-typed list and out of K12, or have K12 say "`variant` from `--variant`, refused when undeclared". Blocks apply.

2. **blocker -- PG23 claims a hash nobody writes (part1b:62).**
   - PG23 says the critic reads "the run's kept output and `--report` files ... each with its sha256".
   - C4-4 Delivers keeps `output.txt` with its exit code, command, cwd, start and end. Only `--report` files get a sha256 (K6).
   - No spec part writes a sha256 of the raw output. Grep `output\.txt` over the spec parts gives 1 hit (C4-4), with no sha256. Grep `raw output.{0,40}sha256` gives 0 hits; the same tool finds C4-4's `--report ... sha256`.
   - So the critic reads a field with no producer (RULES Continuity: "Every field read has a producer"). The unhashed raw output is exactly the mutable file named in finding 7 of t-9694.
   - Fix: a C4-4 passage that writes the sha256 of `output.txt` on the `runs` row, or PG23 drops "each with its sha256" for the raw output. Blocks apply.

3. **blocker -- the critic's `revise` row has no build (part1b:62 PG23, against part1:97 PG3).**
   - r1 wrote "the run named". r2 writes "the evidence ids read".
   - The build rule places the build of a run, probe, evidence or supplied row. A `results` row takes its run's build, and the superseding row now names no run.
   - Input: a pending result on run R (variant `clean`, build 42); a later run measures 43; the critic revises to green, naming capture E1 (build 42).
   - G6.2 has no stated build for that row, and each guess goes wrong:
     - read as E1's build (42) -> "green on another build", as it should be;
     - read as unmeasured -> "build not identified" beside a measured row, so every critic green is lost;
     - read as having no build -> counted on 43, against R7.
   - Fix: PG23 adds "the run named; its build that run's, by A9's build rule" (or the evidence's; one of the two, stated). Blocks apply.

4. **fix (before apply, non-blocking) -- PG3 names no reason for a measured green unequal to its attempt's build (part1:97).**
   - Input: in attempt `tests/g1/1`, R1 is green on 41, the stand is redeployed, and R2 is green on 42. The attempt's build and the current build are both 42.
   - R1 is not counted (by "only when"), but none of the named clauses fits it.
   - PG38 lists each obligation "with the reason G6.2 names", so the builder has to invent a reason.
   - Fix: "unequal to its attempt's or the current -> 'green on another build: <b>, current <c>'", plus a row in PG35.

5. **fix (non-blocking) -- the `record` road carries no build (part1:93 PG3a, part1b:16 PG40).**
   - Builds are measured on `run`, capture and attach only. `record` (C4-4 road (b): CI, a remote stand) gets `--variant` but neither a measured nor a stated build.
   - So on any variant with a measured row, every recorded green is "build not identified" and not counted. The only door is her word; a rerun here is impossible by the definition of the road.
   - Neither the "narrows" line nor the error direction (section 1) names this.
   - Fix (the Lead's choice): `record --build <as the CI run states>`, read as a stated build like a supplied one; or declare the narrowing with its cost.

6. **fix (non-blocking) -- A9 siblings not walked (part4-2 A9, the same artifact as PG3-PG8).**
   - The gate row G6.2 still says "(reads `product_build`)", while the build rule also reads `stated_build`, `variant` and `attempt`.
   - The edge "no build-identity command -> `unmeasured`, greens count ..." stays story-wide, against R8's "read per stand variant".
   - Fix: "(reads each row's build by the build rule)" in the gate row, and "on a variant with no build measured" in the edge.

7. **fix (non-blocking) -- duplicate test rows (part1:103 PG6 against part1:113 PG35).**
   - Both hold the G6.2 counting rows: unmeasured beside measured, older than the variant's latest, supplied equal/other, two variants, a variant with none measured.
   - Counting is the door of C3-3's predicate. `run_tests.py` measures and never counts.
   - Cut from PG6, weakest first: two variants; supplied {equal, other, none, confirmed}; unmeasured beside measured; older than latest; a variant with no build counted.
   - Keep in PG6 only the measuring rows: build per run and per evidence row, probe per variant, variant rule.

8. **fix (non-blocking) -- two lists of the critic's writes in C4-2 (part1b:62).** C4-2 Delivers keeps "the critic writes `critic_findings` ..., `probes` and `reason_verdicts` ... via `record.py`", and PG23 adds a fourth write later in the same paragraph. Fix: add "a `results` revise of a `pending` result" to that list.

9. **note -- the reader under R13.** R13 says "`run_tests.py` reading or `evidence.py` listing, whichever the card names". PG23 names `context.py` instead (C4-2's existing road), because neither of the two exists. My re-run: 0 hits; the same Grep with `record.py load` added gives 1 hit. Reusing the existing reader beats inventing a listing. The Lead confirms this reading of R13.

10. **note -- size.** Part 1 is 1,006 B under the 40,000 cap. Fixes 3, 4 and 6 may need part 1b, or a trimmed Revision block.

## Seam and class notes

- similar: the fixed form "screens" stays outside part 1's owns:
  - A20 (part4-2): "screenshots inline or linked in the project's way";
  - C3-5 `manual_pass_report` (part3): "screenshots inline (relative paths, before/after)";
  - frame 2d `bug_or_not` reads the same report ("manual fails attach `manual_pass_report`").
  Proposed node (id to be opened by the Lead, owner the Lead): one passage per site in R13's form.
- Part 2 seam: R9/R10 field names (`variant`, `attempt`, `FACTORY_ATTEMPT`) are cited, not defined. The A25 twin ("its manual verdict stays the performer's" against PG23) is named for part 2's Q10. No PG span meets a PQ span (simulation).
- Surfaces: variant carrier (finding 1); build placement per row kind (findings 3 and 5); G6.2 reason strings (finding 4); A9 siblings (finding 6).

## Spot-checks

- Both drafts in the worktree are byte-equal to 209c6bd (`cmp`). CR count is 0 in both, so LF is kept.
- Premise re-run 1, "no listing": Grep `evidence\.py (list|show|read)|run_tests\.py (show|list|read)` over the spec parts gives 0 hits; with `record\.py load` added, part3 gives 1 hit.
- Premise re-run 2, "no writer gate on `results`": "only from" occurs 3 times in part3. The frame 2a writer line gates `passes`, `probes`, `reason_verdicts` and `critic_findings`, never `results`.
- A25's actions-only sentence and K3 (an assertion-bearing replay) exist as PG20 cites them.
- C4-3's scope "confirmation of an expectation or current input" exists (PG26).
- A9 amends: build command `source_must_be: any`, `since: 1`; account person-only. PG2 matches.
- `git diff --stat 47266e6 209c6bd -- forge/specs/2026112*` shows only the frame changed, 1 line (the 2e pointer).
- HEAD moved during the review (91104b1 applies the five-projects fix r5; bc941c1 holds part 2 r2 and R21). `olds.py bc941c1` gives 46/46 PG Olds once, "PG bad: 0", and no overlap: part 1 stays applicable on the moved base. R21 touches part 2 only.

## Trail

Read: the verdict t-9694 and the seams file whole; part 1 and part 1b at 209c6bd whole; r1 passages PG3, PG6, PG11, PG12, PG14, PG16-PG18, PG20-PG23, PG25, PG26, PG35 (`git show 47266e6:`); part3b C4-2 and C4-4 whole; part4-2 A9 whole; part5 A25 actions-only and K3; frame 2a writer line and fields; part 2 passage list; five-projects and L-14 passage lists.

Commands (scratchpad `/tmp/claude-0/s/162320899550/scratchpad/t-9708-1/`):
- `olds.py 209c6bd`: each PG Old counted in its target via `git show 209c6bd:` -> 46 lines, each 1, "PG bad: 0 PG total: 46"; span overlap against PQ and five-projects -> none.
- `l14.py`: 17 L-14 Olds, no overlap -> "done".
- `sim.py`: applies the PG News, then recounts the PQ/P5/L14 Olds; applies P5 or PQ first, then recounts the PG Olds -> no line printed but "done".
- `cmp.py`: per-key r1 against r2 -> DROPPED PG21, PG22; NEW PG3b, PG38-PG46; SAME PG13, PG15, PG19, PG32.
- The Greps above; `wc -c`; `python -B forge/tools/refs.py check` (hand-back).
