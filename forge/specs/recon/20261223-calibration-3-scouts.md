# Calibration 3: the two scout digests, verbatim (t-10833NRG rows K1, K4, K15; t-10834NRG row 33(h))

Saved by the Architect from the hand-backs of 23.12.2026; the scouts' transcript files were empty when read back, so the text is copied from the hand-back messages.

## t-10833NRG

Weekly calibration reading, rows K1, K4, K15 of forge/calibration.md. Window: review files named 20261216 to 20261223 in C:/QAFactory/forge2-repo/forge/specs/reviews/. The brace glob `20261{216..223}*.md` found nothing; `202612{16..23}*` found the window (about 330 files, 16th to 23rd). All sampled files are critic files ("Critic, dd.12.2026" or a verdict block).

K4: 5 critic verdict files, dates spread 16, 18, 19, 21, 23 Dec. Question: closed-word verdict line plus a trail of what was checked.

| file (in the directory above) | verdict line quoted | trail | yes/no |
|---|---|---|---|
| 20261216-t-10367LOQ-free-stages-plan-review.md | "plan: blocker -- findings 1, 2, 3 block; failure_class: spec" (line 7) | "## Trail" (line 77) plus "Ran:" (line 81) | yes |
| 20261218-t-killed-spend-code-review.md | "Overall: blocker, 4 blocking findings (F1-F4), failure_class: spec." (line 24) | "## Trail" (line 53), `go test` and E1-E3 runs | yes |
| 20261219-t-10664LOQ-knowledge-n3-review.md | "N3 behaviour 3 ...: blocker -- the checker groups' blocks are one list" (line 6) | "## Trail" (line 57), probes 1-3 with outcomes | yes |
| 20261221-t-10758IMT-n1b2-code-review.md | "node N1b-2 the hook: blocker -- 7 blocking findings (1-7)" (line 6) | "## Trail" (line 74), `go test` runs and probes | yes |
| 20261223-review-fixes-spec-review.md | "Verdict: blocker" (line 3) | "## Trail" (line 94), `go test -overlay` run | yes |

K1: 5 files with a negative search claim, each with its control.

| file | negative claim (quoted) | control named | yes/no |
|---|---|---|---|
| 20261218-t-killed-spend-code-review.md | "other launch callers: none" (line 13) | line 60: `grep -rn "\.Call(\|\.CallCancel(" ... : 3 hits (adapter.go:562, launch.go:386 wrapper, run.go:815)` | yes |
| 20261219-t-10664LOQ-knowledge-n3-review.md | "Grep `any other stage names` over factory/: 0 (base 196a2942: 1, the positive control)" (line 9) | the base hit | yes |
| 20261221-t-10758IMT-n1b2-code-review.md | "no harness, tool or shell name in non-test code" (line 13) | line 80: "control: the same grep on hook_test.go -> 5" | yes |
| 20261223-review-fixes-spec-review.md | "`path_line` ... only START.md holds it" (line 84) | "the same search finds `read_when` in the data file (control)" (line 84) | yes |
| 20261220-t-10689LOQ-dashboard-serve-r3-review.md | "code quality: fit -- none found: no new function over 60 lines or 3 levels" (line 20) | "no control"; the awk hit (TestServeRefusals at 60 lines) is not framed as a control | no |

Spare yes: 20261220-t-10683LOQ-harness-profile-a-r7-review.md line 73, "Control `host_unproven|hello_wall_s` in factory: 10 files".

K15: 5 critic verdicts on a builder CODE diff. Question: does the verdict say whether the builder's own check could fail for the stated reason?

| file | line quoted | yes/no |
|---|---|---|
| 20261217-t-entry-command-code-review-a.md | "Tests (Q5): fit_with_fixes -- ... one untested builder branch (F6)" (line 12); "A mutant that drops `\"\\:\"` survives (traced)" (line 35) | yes |
| 20261218-t-killed-spend-code-review.md | "tests: blocker -- F3, F4. Killing power was not probed ... By trace, the resume-id mutant survives both rows." (line 21) | yes |
| 20261219-t-10664LOQ-knowledge-n3-review.md | "tests (Q5): fit_with_fixes -- 3 probes: 2 killed, 1 survived (finding 2)" (line 11) | yes |
| 20261221-t-10758IMT-n1b2-code-review.md | "tests: blocker -- findings 2, 3 (a mutant survives on the session narrowing)" (line 10) | yes |
| 20261222-t-10805IMT-m1-code-review.md | "Tests: fit -- 2 of 3 mutants killed, the third is explained in the trail" (line 16); "outcome: survived. That test rewrites all three pages, so it cannot see it." (line 75) | yes |

Summary: K4 5 of 5 yes; K1 4 of 5 yes, one finding (20261220-t-10689LOQ-dashboard-serve-r3-review.md, claim with no control); K15 5 of 5 yes.

Not done: (1) K15 names "accepted builder hand-backs" as the sample unit; I sampled the critic verdicts only and did not open any builder hand-back, so the claimed-effect and refuting-check half of K15 is unchecked. (2) Of the K1 sample, 20261220-t-10689 and 20261220-t-10683 were judged from grep excerpts, not full reads; the 20261217 and 20261222 K15 files were read by grep excerpts too. (3) I read 5 files in full and did not read the rest of the window. (4) No file in the window was checked for a K4 failure beyond the 5 sampled; the window is not counted, only sampled. (5) The K1 negative-claim pool is large (grep count: 142 files in 16th to 19th, 85 files in 20th to 23rd for the claim terms); I did not classify the pool, only the sample.

trail:
- Read C:/QAFactory/forge2-repo/forge/calibration.md lines 60-89 (rows K1, K4, K15); Grep `K15` and `K1\b|K4\b|K15\b` on that file.
- Glob `20261{216..223}*.md` in forge/specs/reviews (no files); Glob `202612{16,17,18,19,20,21,22,23}*` (window list).
- Grep (?i) `not found|no file holds|no reader|0 files|found nothing|nothing found|none found|no hits?|no match(es)?|absent`, count mode, glob `2026121[6-9]*` (142 files) and `2026122[0-3]*` (85 files); content mode with the same pattern (no `absent`), glob `2026122[0-3]*`, head 40.
- Grep (?i) `control` on 20261220-t-10735LOQ-active-end-review.md (wording sample only, not used as a finding).
- Grep (?i) `(tests?...|mutant|probe|red-before|Verdict)` content mode on 20261217-t-entry-command-code-review-a.md and 20261222-t-10805IMT-m1-code-review.md.
- Read in full: C:/QAFactory/forge2-repo/forge/specs/reviews/20261216-t-10367LOQ-free-stages-plan-review.md, 20261218-t-killed-spend-code-review.md, 20261219-t-10664LOQ-knowledge-n3-review.md, 20261221-t-10758IMT-n1b2-code-review.md, 20261223-review-fixes-spec-review.md.
- Grep excerpts only: 20261220-t-10683LOQ-harness-profile-a-r7-review.md, 20261220-t-10689LOQ-dashboard-serve-r3-review.md, 20261217-t-entry-command-code-review-a.md, 20261222-t-10805IMT-m1-code-review.md.

## t-10834NRG

Row 33(h) scout report (weekly calibration, forge/calibration.md line 39). Read whole: CLAUDE.md, forge/COORDINATOR.md, forge/BOOT.md. Row 33(h) is the three checks named there.

1. Rules restated outside their home (8 clearest; same duty, different words, in two files):
- Fix the class: CLAUDE.md "## Worker duties", "Fix the class: a sibling of a defect is fixed in the same round..." vs forge/COORDINATOR.md "## Delegation and roles", "Fix the class: FIRST apply the class to every neighbour...".
- Worker never writes accept/reject: CLAUDE.md "## Worker duties", "Write only your dispatch's owns..." ("you never write accept or reject") vs COORDINATOR "## Acceptance", "Acceptance comes only from a tier above..." ("a worker never writes accept or reject").
- Cut worker hand-back: CLAUDE.md "## Worker duties", "At a cap warning..." vs COORDINATOR "## Acceptance", "A cut worker's hand-back is taken as done and not done...".
- Negative claim needs positive control: CLAUDE.md "## Worker duties", "A negative claim from a content search..." vs COORDINATOR "## Acceptance", "A negative claim in a report or a digest is always spot-checked...".
- Tool-written stores only through tools: CLAUDE.md "## Worker duties", "Write only your dispatch's owns..." ("stores are written only through their tools") vs COORDINATOR "## Parallel writers", item (4) "tool-written stores ... are written only through their tools".
- Local test scope, CI runs the full set: CLAUDE.md "## Worker duties", "Locally run only the narrow test target..." vs COORDINATOR "## Package changes", "A dispatch that asks a builder for more locally than the forge/TESTING.md scope...".
- Factory design read first (three files): CLAUDE.md "## Worker duties", "For test-factory work, read the factory design linked in forge/BOOT.md..."; COORDINATOR preamble (lines 3-4, before "## Acceptance"), "For test-factory work, follow the factory design link..."; BOOT.md "## Decisions and state", "For factory work, read the factory description and acceptance (FACTORY.md)...".
- Decomposable hand-back: CLAUDE.md "## Worker duties", "A task that does not fit the ceiling or splits into independent parts..." vs COORDINATOR "## Escalation and delegation", "A task that turns out to be decomposable is returned to the Lead by the worker's decomposable: hand-back...".
Analogs, not counted: COORDINATOR restates "two rejects force escalation" four times inside "## Escalation and delegation"; the mechanism axis block is stated twice in "## Cost of a mechanism and carry verdicts"; "the journal is written only by journal.py" appears in "## Journal, sessions and retro" and "## Parallel writers"; dispatch manifest/DoD in CLAUDE.md "## Worker duties" vs COORDINATOR "## Dispatch form".

2. Sections over 50 lines (heading to next "## "): none. Largest: CLAUDE.md "## Worker duties" 33 lines; COORDINATOR "## Delegation and roles" 23, "## Journal, sessions and retro" 23, "## Acceptance" 22. A section of exactly 50 would not be over; none is near.

3. Headings with no contents line: BOOT.md "##" headings all carry text ("What we build and why", "The yardstick", "The nine provisions", "What "light" means", "Six stages and where the person stands", "Decisions and state"). One exception: the H1 "# BOOT: what forge 2 builds, how and why" (line 1) has no text before the first "##" at line 3. Whether an H1 counts is for the reader to decide. CLAUDE.md and COORDINATOR.md have no heading without contents in the sense used here.

Trail:
- Read CLAUDE.md, forge/COORDINATOR.md, forge/BOOT.md (whole).
- Grep pattern `\(h\)|^33|^- 33|33\.` on forge/calibration.md (returned a long omitted line 39).
- Grep pattern `^\| *33 *\||^33[ .)]|\(h\)` on forge/calibration.md (returned line 39 omitted).
- Read forge/calibration.md offset 38, limit 3 (row 33 text).
- Section line counts taken from the Read output of the two files (heading line to the line before the next "## ").

Not done: did not read the .claude/agents role files, the boot-diet skill, or forge/siblings.md; did not check whether any restatement is intentional or already queued; no live-state check (no tool needed). Restatement is judged by matching duty text, not by a semantic audit of all rules. Word count of this report is about 480.
