# t-9237 critic: re-review of the exam guide drafts t-9228 r3 (c248fda; diff b861170..c248fda)

verdict: blocker -- 2 blocking findings (N1, N2); failure_class: N1 capability, N2 recon
probe: none -- plan gate, no new behaviour to mutate (pure-function witness calls on seeded.py are in the Trail, no file touched)

## Verdict lines, findings 1-17 of t-9234

- 1: fixed at the mark level (part 3 Nodes J1; part 2 Direction of error; section 7 "The judge's reason"): a quote only for `caught`/`refused`, `missed` needs none, intact `unsure` twice is `unmeasured: unsure twice`, markdown and ellipsis folded. Residual at aggregation: N1 (blocks).
- 2: fixed (part 3 F1 (a)(2), 10.2 item 2, Running step 2 canary with switch-off positive control; no `remove` road; Running step 6 now true).
- 3: fixed (section 9 lines G, E; C, J, O as real misses). All 15 letters checked against loss-classification.md: each line matches its row.
- 4: fixed (part 3 "F7", question, three options, reason; it says honestly that it is restated from the lines carrying the decision).
- 5: fixed (part 2 "Changes to part 1": C1, C2, C3, C10, C11, C12 all `guide`; C4 to C9 applied in part 1's head r1; card G1 work (3), (5)). Every anchor C2, C3, C10, C11, C12 names exists once in part 1's guide text (Trail).
- 6: fixed in the drafts (K1 = L-128, J1 = L-129, adapter = L-130; rows exist in the main checkout). Record residual: N5.
- 7: fixed (part 3 K1 (d), 10 critic keys).
- 8: fixed (part 3 K1 "Order"; section 7 result.md names the three changes, effect per arm). t-9233 N2 owns read: builder T2, T4, T5, T9 task.md, key.yaml, card.md: matches.
- 9: fixed (section 6 first `[kept]` line names "the one space before them"; section 8 "the whole of old section 8 below its heading"). Old line 67 reads ``model`). The regular exam``: one space, so the drop is exact.
- 10: fixed (Part B step 7, "every folder of this exam").
- 11: fixed (part 1 F2 test, F6 four answers; L-127 history note 2026-12-02T18:39:58Z read in the main checkout).
- 12: Lead decision F8 (c): fit. W-349 (1) quoted in part 3 F8; carried by C3, J1 `refused`, section 7, section 9 H; witness: two `unmeasured: role refused` reps give `unmeasured` from `outcomes`, so the table's unmeasured column holds them as F8 (c) says.
- 13: Lead decision F2 (waits for L-127): fit; part 1 F2 ruling, C12 and Part B step 1 agree.
- 14: fixed in form (readers lines in J1, K1, L-124); J1's grep re-run: 24 hits in 4 files, as claimed. Its named list omits `outcomes`, `measured_runs`, `adaptive`, `measured_pair`, `ruler`, `passage_marks`, `tally`; all but `outcomes` read only caught/missed, so they treat the new values as unmeasured (benign by my trace); `outcomes` is N1. L-124's "7 hits, in seeded.py and test_seeded.py only" misses measure/runs/forge-roles/all-20261202/denials.py (8 hits, a record, benign): N5.
- 15: fixed (wc -c below).
- 16: fixed (Part B step 9's last sentence).
- 17: fixed in step 9 (count command, run: `main` prints `71 47`) and C3, K1 (c). Sibling left: N3.

## W-351 placement

- (1) several right answers: placed (C11's last sentence); fit. Section 9 F still says fix-in-round "is right"; W-351's open field says the key credits both: "is also right (W-351)" (in N6).
- (4) LOSS review after every exam: placed (section 7 "Every LOSS is read"); fit, but it repeats the check of "A LOSS is a judging question first" (N6).
- (2) denial cause: not placed. The outage bullet says the cause "is fixed at its source (W-351, L-124)", but L-124's node work (part 3) holds no cause work, and the committed records contradict the guide's figures: N2.

## Other verdict lines

- one road: fit. F1 (a) and L-130 keep the one launcher road through the arms.yaml data row; `denials_key` is a data key with an absent default; F8 (c) is one judge road.
- VARIETY: fit_with_fixes. The harness axis goes through `launch`. The denial axis collapses three measured kinds into one outage rule (N2).
- factory node: n/a (measure/ document and measure nodes).
- duplication and consistency: fit_with_fixes. Rule twice in section 7 (N6). No existing fold or normalise helper for J1's quote check: Grep -i `def (fold|normal|norm_|squash|strip_md|casefold|tokens?|tokenize)` over measure and forge *.py found only foreign_write.py `tokens` (shell) and band.py `fold` (buckets). Those two hits are the positive control.
- code quality: n/a (no code).
- sizes (wc -c): part 1 35857, part 2 36409, part 3 23333; each under 40,000.
- Cyrillic: guide text 0 in all three parts (non-ASCII 0); head Cyrillic: part 3 58 (the W-349 quote), parts 1 and 2 none.

class completeness: walked: finding 1's polarity through `outcomes` (`all`, `majority`), `measured_runs`, `reusable`, `tally`, run_exam.py `unmeasured_share` and status.py `bad catch` (N1); finding 17's pin over every `[kept]` line and part 1's section 5 (N3); the denial class over all 2888 raw.txt files of set `all` and the record folder (N2); the nodes that change what the guide records against their owns (N4); every touched `[kept]` anchor against old EXAMS.md.

## Findings (new)

N1. **J1 still hides an unquotable intact alarm when the outcomes are combined under `all` (blocks; part 3 Nodes J1 "`every` and `majority` read them as no measured catch"; part 2 Direction of error "never hidden as no alarm").** seeded.py `outcomes`, rule `all`, intact rows: `caught` if any repetition holds `caught`, else `every(...)`, and `every` returns `missed` when any repetition holds `missed`. Input: an intact passage where repetition 1 is `missed` (no alarm) and repetition 2 is `unmeasured: unsure twice`. Run: `outcomes` returns `missed`, so no false alarm is counted. If the judge had found the quote, the same answer would score `caught`, a false alarm. The doubtful alarm vanishes, the class of finding 1, now one layer up. The direction-of-error sentence is false for this case, and L-129 names this text as J1's spec. Fix: J1's work says that under `all` an intact passage is `caught` if any repetition is caught, `unmeasured` if any repetition holds no measured mark, else `missed`. Add a test row (intact `missed` plus `unmeasured: unsure twice` gives `unmeasured`). The readers line names `outcomes` and the six others listed under 14.

N2. **The outage line, the K line and node L-124 contradict the committed records and the measured paths; W-351 (2) has no carrier (blocks; part 2 section 7 "An outage is not a miss", section 9 K, Direction of error "L-124"; part 3 Nodes L-124).** The guide says "37 raw.txt files with a non-empty list; one outage known". The record folder of this tree holds outage-runs.txt (28 runs). Its adjust.py marks exactly those runs `unmeasured`, "outage K", in table-all-adjusted.txt, and denial-concurrency.py tests a concurrency cause. The guide cites none of these. I measured all 37 files (script in the Trail): 70 denied calls, all to absolute paths. 60 are under the run's own copies folder *without* `/tree`, for example `<stamp>/<run>/input/spec.md`; the arm's cwd is `<run>/tree` (seeded.py `fresh`, `attempt`). Those 60 sit in 28 files, the same 28 runs as outage-runs.txt (scratchpad/t-9237-1/match.py: `equal True`). 10 are outside the copies root, in 9 files (for example `Glob C:/QAFactory/forge2-wt/**/size_ratchet.py`, a reach into the live worktree). The K run itself (`critic.T9-new-165`) asked for `<run>/input/spec.md`, `report.md` and `change.diff`, which are outside its tree. L-124's rule "a run with a non-empty denial list is unmeasured, launched again" would also void the 9 out-of-tree runs, which the Lead's own adjustment kept. A model that reaches outside its tree would then get unmeasured items, not misses, every time ("a model denied every time leaves its item unmeasured"), and that credits it. The owner asked why the denials occur (W-351 (2)). The plan puts that on L-124, whose work has no step for it. Fix of this round: the outage bullet, K and the direction of error state the measured split and cite outage-runs.txt and adjust.py. L-124 gains the cause work: why arms build `<run>/<path>` without `/tree`, and the concurrency reading. Its unmeasured rule is offered as a fork, with the decision the Lead's: (a) only denials under the run's own folder void a run, as adjust.py did; (b) every denial does; (c) a path slip outside the tree is the model's miss. The cause itself is unmeasured: estimate, not verified.

N3. **The table bullet still pins the counts K1 changes (not blocking, fix in round; part 2 section 7 `[kept: ... The table (W-291)]`; part 1 section 5 "Pinned values ... (unchanged)").** The kept bullet holds "compare it with the set (main 47 tasks, 71 plants; positive 15, 17; all 62, 88)". After K1 (c) adds items, 71 is false. That contradicts C3 and step 9 ("read from the set, never pinned"). Fix: the `[kept]` line names one more edit, the parenthesis pointing to Part B step 9's count command (tasks may stay), and part 1 section 5 says the plant counts move.

N4. **Nodes that change what the guide records own no EXAMS.md (not blocking, fix in round; part 1 F2 node; part 3 Nodes J1, L-124; C12).** F3 (a) makes section 3, type 9 the one home of the not-found list, and Part A step 9 says a task builder adds its item there. But L-127 owns only its task folders and sets.yaml, so after L-127 the list, section 7's Grep pattern ("widened as the list grows") and C12's gap stay at four items, and the next `main`'s W-346 lines miss the two new ones. J1 and L-124 leave "NOT BUILT" and the kept section 7 judge bullet ("stays `missed` if still unsure") stale. C12's "(closed by L-127)" reads as already closed. Fix: each node's owns gains measure/seeded/EXAMS.md (the lines named), and C12 says "(L-127 closes it)".

N5. **Records point at the old layout (not blocking; worklist L-128, L-129, the Lead's store; part 3 L-124 readers).** L-129 says "Spec: exam guide t-9228 part 2, Nodes J1", now in part 3. L-128's text lacks E, the 10 critic keys and the C3 clause that K1 adds. Fix: history notes through worklist.py (the Lead's write), and "only" in L-124's readers line corrected (denials.py).

N6. **Rule twice, and folder list (not blocking, fix in round; part 2 section 7 "A LOSS is a judging question first" and "Every LOSS is read"; Part B step 10; section 9 F).** Both bullets order the same check of the key against the participant's rules and every valid answer. Keep it once: the W-351 bullet holds the procedure, and the W-349 bullet holds the no-caveat rule and the folder split. Step 10's folder list lacks the classification file that section 7 commits beside result.md. Section 9 F: "is also right (W-351)".

N7. **J1's quote floor (not blocking, fix in round; part 3 J1).** The 12-character floor applies to the whole folded quote, but fragments split at `...` are matched alone. So `is ... the ... of ... a` passes on almost any answer. Fix: the floor applies to the fragments' joined length without ellipses, and each fragment holds at least one word of 4 or more characters.

## Seam and class notes

- J1 and L-124 both own seeded.py and test_seeded.py, dispatched one after the other (stated). K1 and L-127 serialise on sets.yaml (stated). t-9233 N2 goes first on builder T2, T4, T5, T9 (stated, matches its owns).

## Spot-checks

- Step 9 count command, run from the worktree root: `main 47 71 47`, `all 62 88 61`, `positive 15 17 14` (tasks, items, passages). Every `main` task has an intact row, so `measured_runs` never topped up a refused-only run there (lead/T3, in `all` and `positive` only, has none).
- run_exam.py `unmeasured_share` and status.py `bad catch` count anything other than caught or missed, as J1 says. run_exam.py runs its driver only under `__main__`, so step 4's import form launches nothing.
- `[kept]` anchors: old section 6 bullets (8 named plus Fresh role files and Tools), section 7 bullets (7 named), section 8 (paragraph and 3 bullets), section 9 (10 bullets) and section 10's paragraph all exist in old EXAMS.md.
- Blind spots of J1, re-run: Grep -il `scores\.jsonl|permission_denials|JUDGE_HEAD` over forge/tools, forge/hooks, factory and .claude gave 0. The control of the same shape, over measure/tools and forge/tests, gave 2 files.
- `git status --porcelain` in the worktree printed nothing before this verdict was written; after, only this file.

## Trail

Read whole: the verdict t-9234; part 2 and part 3 (r3); the part 1 diff b861170..c248fda and its guide text, Part A and section 3 type 9; old EXAMS.md sections 6 to 10; loss-classification.md rows A to O; W-350, W-351 (main checkout); L-124, L-125, L-127 to L-130 (main checkout). Read in part: seeded.py (parse_marks, judge_prompt, ask_judge, marks_of, second_look, judge, judge_critic, verdicts_for, score_rows, attempt, run_once, judged_now, keyed, reusable, outcomes, every, majority, measured_runs, adaptive); run_exam.py (rows, launched, unmeasured_share, `__main__`); status.py; adjust.py head; outage-runs.txt; denial-concurrency.py head; the t-9233 draft (N2 owns). Commands: `wc -c` on the three parts; `git diff --stat b861170 c248fda`; the J1 and L-124 reader greps; the seeded.py witness calls (`outcomes` intact missed + unsure twice gives `missed`; caught + missed gives `caught`; unsure twice alone gives `unmeasured`; refused x2 gives `unmeasured`; `measured_runs` on a refused-only row gives 0); scratchpad/t-9237-1/denials3.py over C:/QAFactory/forge2-copies/seeded/forge-roles/all printed `Counter({'own run folder, no /tree': 60, 'outside copies': 10})` and the K run's four denied paths; denials.py: 2888 raw.txt files, 37 with denials, tools Read 43, Glob 21, Grep 6, all absolute.
