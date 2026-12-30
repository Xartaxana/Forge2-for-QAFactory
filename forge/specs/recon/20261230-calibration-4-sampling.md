# Helper digest t-11694EIN, verbatim (calibration reading 4)

t-11694EIN, calibration reading 4. Window: from 2026-12-23T00:41:11Z to now. All five rows were read. I edited nothing and changed no git state. Scratch files (c.py, d.py, h.py, calls-*.txt) are in <scratchpad>\t-11694EIN-1.

Summary: K1 1 finding (soft), K2 0, K4 0, K5 0, K15 count 3. That is above 1, so by the row it opens a node.

## K1: negative claims and their controls
Sample: 5 newest with a negative claim. Found by a Python regex (not found|no match|no other|0 hits|nowhere|none found|absent|…) over forge/specs/recon/2026122[4-9]*, 2026123* and reviews/20261230-*. Only the matched lines and some trails were read, not the whole files.
1. recon/20261230-retro-sweep-a.md: "Absent in `forge\TESTING.md` and `forge\project\budgets.json` (Grep for crap: no matches)". Control: "TESTING.md with `(?i)pytest|ratchet|ci\.py|budget` gave 5 hits; project budgets.json with … gave hits". Named.
2. recon/20261230-retro-sweep-b.md: "forge/refs.json: 0 … 'No matches found'". Control: "same tool and file, pattern `forge/tools|forge/specs`". Named.
   - Borderline, not counted: under Q6, "forge/project/COORDINATOR.md: no match." has no control of its own. The sibling files in that list have controls with the same pattern.
3. reviews/20261230-live-check-judging.md: "the refusal's text has 0 hits in its 6 transcripts". Control: "`mode_why` stands in 5 of them". Named.
4. reviews/20261230-live-check-fixes-review-3.md: "Q6: none found: grep … over `factory/` finds one definition, in `report.md`". The one hit is the control. Named.
5. reviews/20261230-talk-share-n2-re-review-3.md: "No other road found: `Talks.send`, `take_back`, …" and "Q6: none found, by reading". `no control`. **Finding (t-11682ZSB, accepted).** It is labelled as reading, not as a content search, so you may set it aside.

## K2: reviewer writes
Newest dispatches with a later return or accept and a transcript present: 6 read, 0 passed over.
- Critics: t-11691CWD, t-11690CWD, t-11689CWD. The first wrote only its handoff file. The other two show no Write or Edit hit at all in the grep for any other path; t-11690 and t-11689 each show only their handoff path where printed.
- Designers: t-11638CWD and t-11635CWD wrote their answer file and questions.md, both in `owns:`. t-11636CWD wrote only its handoff spec.
- **0 findings.** A write through the shell is not seen.

## K4: verdict files
The five newest critic verdicts by git add time. Skipped: 20261230-architect-queue.md (the Architect's answers) and 20261230-live-check-judging.md (a judging file).

| File (20261230-…) | Closed word | Task, accepted |
|---|---|---|
| live-check-fixes-review-3 | fit_with_fixes | t-11691CWD, yes |
| live-check-fixes-review-2 | blocker | t-11690CWD, yes |
| live-check-fixes-review | blocker, fit_with_fixes, fit | t-11689CWD, yes |
| talk-share-n2-re-review-3 | blocker | t-11682ZSB, yes |
| talk-share-n2-re-review | blocker | t-11681ZSB, yes |

All five have a `## Trail` section. **0 findings.**

## K5: repeated verification runs
Cap events in the window by role: designer cap_warning 76, critic 53, main 49, builder 25 plus 1 cut, unknown 6, scout 4. The builder's 26 lines cover 24 tasks. The row's grep with no window filter prints 32.

The 3 newest capped builders, each transcript present:
- **t-11631CWD** (agent abccc4ea992be83b5): no DoD command ran twice after the last edit.
- **t-11592ZSB** (a7e844b45c6abfb9c): no repeat. After the last code edit there was one pytest run, one size_ratchet, one refs check and one ci.py.
- **t-11600CWD** (a0cd1c1f287be2652, the dispatch before the cap line, not the later aa599b7e…): `trap_scan.py sums --make` ran twice in one call, once on the set and once on its copy, to compare them. I did not count this as a repeat.
- **0 findings.**
- Seen on the side, not a K5 finding: t-11631CWD's transcript has no `ci.py` run, though its DoD asks for one (the same search finds it in t-11592ZSB's). Its test_ao3_run suite also did not run again after the last runbook.md write.

## K15: claimed effect, refuting check, unproven
Sample: 5 accepted builder dispatches that have a code verdict.

| Builder | Hand-back | Verdict (reviews/) and its answer |
|---|---|---|
| t-11676ZSB | all three present | 20261230-talk-share-n2-code-review.md: implied (F6, F7: the rows miss) |
| t-11671ZSB | present: "all 9 edges DONE", red before 11 failed, unproven listed | 20261230-exam-resume-gaps-code-review.md: implied (F5, surviving mutant) |
| t-11665ZSB | **lacks** a stated effect and a named refuting check: only "38 passed", plus "Unproven" | 20261230-talk-share-n1-code-review.md: implied (probes, red before) |
| t-11650CWD | all three present | 20261229-tests-by-runs-review.md: **no answer** ("Tests (Q5): none -- no test changed", "probe: none") |
| t-11616CWD | **lacks** what stays unproven (its report file has it) | 20261229-report-proves-code-review.md: implied ("red-before is an assertion, the kills below cover") |

- **Count: 3** (hand-backs t-11665ZSB and t-11616CWD; the verdict on t-11650CWD). Above 1.
- Stricter reading: none of the five verdicts says in words whether the builder's check would have shown the claimed effect failing. `grep -ciE "builder'?s? (check|witness)|claimed effect|effect claimed|effect failing"` gives 0 in each. Control: the same pattern matches 20 files under reviews/202612*. Read that way, all 5 verdicts are counted.
- The rule being checked is in .claude/agents/builder.md and .claude/agents/critic.md.

## Trail
- `grep -n "^| K<n> |" forge/calibration.md` for K1, K2, K4, K5 and K15. I did not open forge/project/calibration-history.md: no row needed it.
- K2: `grep -h '"event": "dispatch".*role:{critic,designer} handle:' logs/journal/*.jsonl | sort | tail -14`; a per-task grep for return, accept and reject; the row's two `grep -oh` patterns on the 6 transcripts; a Python read of each first message and its Write and Edit inputs.
- K4: `git log --since=2026-12-29 --diff-filter=A --name-only --format=@%cI -- forge/specs/reviews`; `grep -niE` for the closed words and headings; the journal events of the 5 tasks.
- K5: a Python count of journal `c*` events with `role:` after the window start; the row's `grep -oh` on 3 transcripts; a Python parse of their tool_use inputs for the DoD command patterns.
- K1: the Python regex above, then `sed -n` or a Python print of the matched lines and trails.
- K15: a Python join of builder dispatches, later accepts, transcripts and reviews that name the task; the last SubagentHandback message of each of the 5; `grep -niE` on the verdicts and build reports; `git log -S'leaves unproven'`.
- Two of my early commands ran past 120 s and went to the background (a per-file git log and a grep loop). Both finished; I used the faster replacements and nothing from their output.
