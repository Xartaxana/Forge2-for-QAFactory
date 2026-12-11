# Re-review: craft practice batches fix round (t-10108PKP)

Reviewed: fix diff 29ae3aa..a840b80 on w/merge-20261211-practice, worktree /home/user/wt/merge-20261211-practice (HEAD a840b80, `git status --porcelain` empty). Against: forge/specs/reviews/20261211-practice-batches-review.md (F1-F13 with replacement texts); witness /tmp/claude-0/s/677096537136/scratchpad/edits-1/witness.py (batch F added by the Lead). Fix report: forge/specs/reports/20261211-practice-fix-report.md.

overall: fit_with_fixes -- 0 blocking findings; F1-F6 and F8-F13 fixed verbatim, F7 changed (equivalent coverage); 2 non-blocking fixes for this round (R1 a data twin of F11, R2 vacuous witness keys)

## Verdict lines

- F1: fit -- fixed verbatim (stand.md:15, test-code.md:36)
- F2: fit -- fixed verbatim (red-analysis.md:54)
- F3: fit -- fixed verbatim (red-analysis.md:96)
- F4: fit -- fixed verbatim (red-analysis.md:106)
- F5: fit -- fixed verbatim, all four places (requirements.md:53, :54; check-selection.md:104; questions.md:44)
- F6: fit -- fixed verbatim (check-selection.md:35; test-code.md:26)
- F7: fit_with_fixes -- changed: "Three bugs would be fixed once and leave two open." sits in GONE["C"] and GONE["F"], not GONE["E"]; "Four isolated runs" added to GONE["C"]; the removal is still checked, just under batch C. The new batch F has vacuous REQ keys (R2)
- F8: fit -- fixed verbatim (questions.md:37, :68, :76; report.md:15)
- F9: fit -- sentence deleted (bug.md:47); the reason lives on red-analysis.md:69 ("Merge only on a confirmed cause") and in F3's text
- F10: fit -- fixed verbatim (check-selection.md:44)
- F11: fit_with_fixes -- fixed verbatim (levels.md:5); its critic-criterion twin in factory/data/craft-pages.yaml was not changed (R1)
- F12: fit -- inserted verbatim (bug.md:15)
- F13: fit -- fixed verbatim (red-analysis.md:56)

contradictions a fix creates on the pages: none found (walk under Seam and class notes)
new logic beyond the replacement texts: none -- every added line is a replacement text from the earlier verdict, word for word; F9 is a deletion only
one road: fit -- text only, no branch on a language, project or case
factory node: fit -- the fix report carries the RULES.md pass; no new node
duplication and consistency: none found beyond what the earlier verdict named. Checked with greps for flaky/rerun, ready, oracle/precedent/silent, lowest level/stable interface, share/attempt, build over factory/. bug.md:15 (list) and bug.md:32 (build rule with `build: unknown`) overlap by design of F12; that is not a contradiction
code quality: none found -- no code in the diff
tests: fit_with_fixes -- witness A, B, C, E, F all PASS on a840b80; negative control: batch F on the 29ae3aa pages FAILS with 16 lines; 6 REQ keys of batch F also hit the base pages (R2)
architecture / VARIETY: n/a -- no AR invariant, no code, no unknown-value handling
hygiene: 0 non-ASCII added lines, 0 CR in the 9 pages (controls: a CR file counts 1, a non-ASCII line counts 1)
class completeness: checked every changed sentence against its neighbours on the same page and its twins on the other pages and in factory/data/craft-pages.yaml (the critic criteria). One twin was left (R1). deep-look.md:11 "The oracle is a requirement, quoted" stays with batch D, as the earlier verdict said (executor: lead)
probe: none -- docs-only gate, craft page wording, no behaviour to mutate

## Findings

R1 (not blocking, fix this round) factory/data/craft-pages.yaml:109, levels row, critic_criteria: "a check above the lowest level that can observe the behaviour gives its reason". After F11 the page's Outcome (levels.md:5) puts a check at the lowest level that can observe the behaviour "through a stable interface". The criterion still has the critic ask for a reason whenever a check sits above any level that could observe the behaviour. Example: a check placed at API level because the only lower test would be tied to inner structure. The page needs no reason for it, but the criterion asks for one. Replace with: "a check above the lowest level that can observe the behaviour through a stable interface gives its reason". This file is outside the 14 pages and no batch owns it, so the Lead assigns it. This is my miss from the first round: F11 did not name this twin.

R2 (not blocking; witness, the Lead's script) Batch F has REQ keys that the base pages (29ae3aa) already contain, so they would PASS with no fix:
- bug.md "the build or version and the stand": 1 hit at base (bug.md:32)
- report.md "not ready from the testing side": 2 hits at base, case-folded (report.md:38, :57)
- test-code.md "distinguishable from a refusal": 1 hit
- red-analysis.md "original suite order": 1 hit
- requirements.md "standard or law": 1 hit
- stand.md and test-code.md "never a pass": 1 and 3 hits

The GONE rows do cover F1, F2 and the removal half of F4. Nothing in the witness shows F4's new text, F6 on test-code.md, F8 on report.md or F12. I checked those by fixed-string grep instead, so the verdict does not depend on R2. Replacement keys:
- bug.md "the repro; the build or version and the stand"
- report.md 'first reason for "not ready from the testing side"'
- test-code.md "each run of a relation"
- red-analysis.md "two alone and two in its original suite order" and "long enough for a one-in-four rate"

## Seam and class notes

- F1 and F2 together: stand.md and test-code.md hand a fail-then-pass on to red-analysis as a suspected flaky test. red-analysis.md:54 now limits only repeated or reordered runs, so a single stand rerun (stand.md, obstacle rule) and the Confirmed rerun (bug.md:55) are no longer forbidden. red-analysis.md:55 "Under the number in force it is not flaky yet" agrees.
- F4 against the rule: the example now follows red-analysis.md:54. It has 4 reruns, two alone and two in suite order, counted across stages, with the mechanism named. The red comes in suite order, which fits "a red only in order points to state shared". :57 "the report shows the mechanism and the reruns" fits "the four runs". The one-in-four arithmetic agrees with bug.md:55 and F13's "observed failure rate".
- F5: the oracle definition now agrees with exploration.md:11 ("the requirement or another named source ... quoted"). check-selection.md:33 ("an oracle grounded in the requirements") and RULES.md:99 ("an expectation comes from a requirement, never from the implementation") already stood beside the oracle words spec and precedent at base. Their contrast is with implementation, so the fix does not make them contradictory and there is no finding.
- F8: report.md:38 says "ready from the testing side once you finish the checks left with you", while questions.md:37 says "ready from the testing side after your checks". These are two wordings of one value, and both existed before the fix. RULES.md keeps the code words, as the earlier seam note said.
- F10: check-selection.md:44 "never share one attempt" agrees with :50 "such attempts may live in one case".

## Spot-checks

- Fix report "All replacements applied verbatim": reproduced. Every replacement text has one fixed-string hit on its page; "the story: not ready from the testing side." has 2 (questions.md:68, :76).
- Fix report "PASS x5": reproduced (A, B, C, E, F PASS).
- Fix report "siblings: none found ... did not run a wider page search": my walk found one twin outside the pages (R1). No sentence on the pages was made contradictory.

## Trail

- Read: the earlier verdict; the fix report; witness.py; `git diff -U1 29ae3aa..a840b80 -- factory/` (9 pages); bug.md:15, :32, :55; red-analysis.md:54-57, :69, :96, :104-106; check-selection.md:33, :44, :50, :104; report.md:38; RULES.md:99; levels.md:1-9; craft-pages.yaml:98-115.
- `witness.py /home/user/wt/merge-20261211-practice <A|B|C|E|F>` -> PASS x5.
- Negative control: base pages exported by `git show 29ae3aa:<path>` into /tmp/claude-0/s/677096537136/scratchpad/t-10108PKP-1/old. `witness.py <that> F` -> 16 failure lines (7 missing, 9 old text still there).
- Greps over factory/: flaky|rerun (14 hits), not ready|ready from (8), oracle|precedent|silent (30), lowest level|stable interface (6), share/attempt (3); over craft-pages.yaml, twins of the changed stems (only :109 is a twin). Base hit counts for the witness keys are listed in R2.
