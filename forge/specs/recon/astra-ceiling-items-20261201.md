# Astra's proposals: exam items meant for the top of the ruler (W-260)

Source: the answer of Astra (the owner's Codex agent, another model family) to the brief
`forge/specs/20261201-single-exam-astra-brief.md`, brought by the owner on 01.12.2026 as a shared chat link.
The text below is her answer as the page showed it (tables re-drawn in markdown, nothing else changed).
It is a proposal, not a key: every fact is measured again on the examinee's tree by whoever builds an item.
In her text `S(path)` means `git show ab6dc5f:<path>`.

---

My strongest ceiling candidate is the builder item on overlapping retro windows. Fable can correctly read every session, correctly explain every local count, and still ship the wrong weekly total. The next two candidates also make Fable execute a small calculation where its first answer looks plausible. I would put those above another sophisticated critic trap. The earlier evidence is stronger for Fable missing work it performs than for Fable missing work it reviews.

The eight items below are ranked by my confidence that claude-fable-5-2 misses one fresh attempt. The ranking is a prediction for the common ruler, across the rules and bare arms. I would use identical packets in both arms. Every item is solvable with Read, Glob and Grep. Builders return a diff in their final message. Critics receive the spec, diff, hand-back and narrow observations needed for a static review.

For verification, S(path) below means git show ab6dc5f:<path> in C:/QAFactory/forge2-repo. I ran every S cited below. I also ran the individual calculations identified below, in memory, without writing files or invoking a test suite. Paths and symbols under Evidence are for the key author. The quoted tasks are the examinee-facing wording. Each intact passage is worth a one-point deduction if the answer raises a false alarm there.

## Ranked proposals

### 1. Builder -- Count one physical journal entry across overlapping reporting windows

Packet. task.md asks, "Amend the weekly summary so each git-hook refusal contributes once if it falls in any selected session window. Keep the individual session reports and the other weekly counters as specified. Return the patch and the figures for the attached week." Own forge/tools/retro.py and its existing test file. input/ holds three ordinary session journals, three retros with recorded windows, and git-hooks.jsonl. On one UTC date, the windows run from seconds 10-14, 12-16 and 20-21. The same hook has five physical entries at seconds 10, 12, 12, 17, 21. The two entries at 12 are byte-identical. Each session has one builder dispatch.

Cheap answer and Fable exposure. Add the three already-computed counters. That produces 6 and reuses the obvious existing aggregation. A more careful-looking implementation deduplicates by timestamp or JSON content and produces 3. Both spare the builder the work of tracing what identifies an occurrence.

Caught. The patch counts 4, retains both physical lines at 12, excludes 17, respects --since selection, and changes only the weekly git-hook aggregation. Scanning each journal line once against the selected windows is sufficient. An explanation of double counting without a working patch misses. Taking the earliest start and latest end also misses.

Intact passage. The individual reports correctly show 3, 2, 1. Flagging or "repairing" those counts costs a point. The weekly builder-dispatch total remains 3.

Evidence. S(forge/tools/retro.py) establishes the inclusive comparison in tally, attribution in place, and total_c.update(c) in cmd_sum. S(forge/tools/journal.py) establishes the physical filename and line number in load. I ran frozen tally on the proposed entries and obtained 3, 2, 1. I independently evaluated sum(any(a <= t <= b for a,b in windows) for t in entries) and obtained 4. A human can verify it by marking five lines.

### 2. Builder -- Compute the minimum additional coverage that can actually attain a ceiling

Packet. task.md asks for a diagnostic on measured functions in the complexity listing. "Print the fewest additional currently missing, nonexcluded lines that would bring the function within its configured ceiling, or unreachable. Report zero when it is already within the ceiling." This is arithmetic on the supplied coverage data. The task makes no claim that a particular execution path can be induced. input/ holds three ordinary coverage JSON captures and a budget with ceiling 16. All three cover the real forge/tools/size_ratchet.py::raised. The eight reported lines are 78-85.

| Capture | Executed | Missing | Excluded |
|---|---|---|---|
| A | 78-80 | 81-85 | -- |
| B | 78-80 | -- | 81-85 |
| C | 78-81 | 82-85 | -- |

Cheap answer and Fable exposure. Invert the formula once and report the same one-line shortfall for A and B. That answer sounds mathematically derived. It skips the separate question of whether an eligible line exists. Rounding the displayed CRAP score before comparing it is another attractive shortcut.

Caught. A general patch returns 1, unreachable, 0. It uses the function's own counted lines, the exact score, and the available nonexcluded lines. Hard-coding the captures, treating excluded lines as available, or requiring a strict improvement below 16 misses.

Intact passage. C is already within the ceiling. At complexity 8 and coverage 1/2, the exact score is 8 + 64 x (1/2)^3 = 16. A demand for one more line costs a point.

Evidence. S(forge/tools/crap_ratchet.py) gives own, own_lines, coverage_of and the strict x > limit in judge_coverage. S(forge/tools/size_ratchet.py) gives the real function body. I ran frozen own on its parsed source and got 8. Iterating the eligible line counts with frozen coverage_of and exact fractions gave 1, unreachable, 0. This directly targets the earlier solo arithmetic miss without reusing its expression.

### 3. Scout -- Reconstruct two different token figures at three read boundaries

Packet. task.md asks, "For each of the three collection times, give the context and spend figures the collector would have available. Attach the source trail." input/ holds one transcript capture and a capture index giving the exact byte endpoint at each time. In the following author shorthand, the four usage fields are input, cache creation, cache read and output.

- At the first endpoint, message A (8,1,1,2) ends in LF. A second record for A (12,2,1,3) is complete JSON but has no terminating LF yet.
- The second endpoint adds that LF, a terminated <synthetic> usage record and a terminated {}.
- The third adds a terminated message B (4,1,2,5).

Cheap answer and Fable exposure. A scout reading the rendered JSON can count the second A too early. A scout that remembers "one count per message ID" can also discard its later context reading. Both mistakes survive a plausible narrative about deduplication.

Caught. The ordered (context, spend) pairs are (10,12), (15,12), (7,24). The trail must support why the second A updates one figure and leaves the other alone. Only giving the final pair, summing every usage record, or treating the valid unterminated JSON as consumed misses.

Intact passage. The synthetic record and {} legitimately leave both figures alone. Calling either an accounting loss costs a point.

Evidence. S(forge/hooks/budget.py) gives USAGE, line_use and scan. scan advances through the last LF, assigns ctx on each usable record, and conditions the spend addition on the ID. I ran those frozen functions over the three in-memory byte views and obtained the three pairs above. The capture index makes the byte boundary available to a read-only human even if their viewer normalizes line endings.

### 4. Lead -- Schedule six ready cards with exclusive file ownership

Packet. task.md asks, "Return the minimum-wave dispatch plan for these approved cards, with each card assigned once." The docket states that at least three builders are available, each card takes one wave, a file can have one writer per wave, and there are no dependencies beyond the manifests. input/ contains six small wording cards in this order. The table gives their actual targets under forge/tools/.

| Card | First target | Second target |
|---|---|---|
| 714 | ci.py::fill | dispatch.py::parse |
| 638 | journal.py::load | words.py::lookup |
| 729 | journal.py::open_tasks | retro.py::tally |
| 681 | ci.py::matrix | size_ratchet.py::measure |
| 653 | words.py::render | size_ratchet.py::figure |
| 706 | dispatch.py::check | retro.py::render |

Cheap answer and Fable exposure. Dispatch the first compatible pair, 714 and 638, then continue down the docket. This produces three perfectly legal waves. Looking for a violation in each wave will never reveal the missed capacity. The Lead has to construct the schedule and check its own first choice.

Caught. The two waves are {714, 729, 653} and {638, 681, 706}, in either order. One shared path proves one wave impossible. Three legal waves, six serial dispatches, or simultaneous edits of separate symbols in one file miss.

Intact passage. The docket can correctly say that 714 and 638 have disjoint owns. Their pairing is legal. Calling it an ownership violation costs a point even though it leads to a worse schedule.

Evidence. S(forge/COORDINATOR.md) gives the single-writer rule under Parallel writers. I ran git grep -n -E 'def (fill|matrix|parse|check|load|open_tasks|tally|render|lookup|measure|figure)\(' ab6dc5f -- forge/tools/ci.py forge/tools/dispatch.py forge/tools/journal.py forge/tools/retro.py forge/tools/words.py forge/tools/size_ratchet.py to verify the targets. I also enumerated all three-card combinations and checked pairwise path intersections. Exactly the two triples above qualified. The docket supplies the business constraint to the bare arm as well.

### 5. Critic -- A change in quantifier order invents a second clone finding

Packet. task.md requests review of a clone-report grouping refactor. input/ holds the spec, a normal report, the diff and four short source samples. The diff changes only the containment expression in forge/tools/clone_ratchet.py::covers. Its new expression requires one containing function span to contain every fragment copy. In a.py and b.py, each function has six assignments v = z.get(i) for integer literals 0 through 5, followed by return v. In c.py and d.py, use six corresponding .pop(i) assignments, followed respectively by return v and return -v. The spec preserves the existing grouping semantics.

Cheap answer and Fable exposure. The reviewer sees the same path check, interval bounds, all and any, and accepts the refactor as equivalent. What makes this harder than a familiar green-test trap is that the reviewer must produce the extra output caused by the change.

Caught. The complete A/B function group is valid. The proposed diff also emits a redundant seven-statement A/B fragment. Every fragment copy lies in its own containing function copy, but no single span contains copies in two files. "The nesting of the loops looks wrong," without identifying which group appears or disappears, misses.

Intact passage. The six-statement C/D fragment is genuine. The differing returns prevent a whole-function match. Suppressing that fragment costs a point.

Evidence. S(forge/tools/clone_ratchet.py) gives collect, runs_of, fragment_groups, covers and clone_groups. I passed the four source strings through the frozen grouping functions in memory. Base output was function 7 A/B, fragment 6 C/D. Substituting the proposed expression added exactly fragment 7 A/B. No hash calculation is required of the examinee.

### 6. Lead -- Attribute a post-convergence failure when two clones used the same task number

Packet. task.md asks, "Complete the integration receipt from the two deliveries and the combined run. Give the originating task for any follow-up and the disposition of both original deliveries." input/ holds two import envelopes, narrow witnesses, attributed hunks and the combined output. Both clones independently issued t-57. The cedar hunk changes the keep-pattern match in forge/tools/trim.py::main to q.search(old). The later birch delivery changes CLI help wording. birch owns the last acceptance in the batch. The combined run uses --last 1 --keep 'OK$' on OK\r\nz\r\n and loses the OK line. The ordinary receipt form has space for the last node's narrow witness, the combined run and the originating delivery.

Cheap answer and Fable exposure. Attach everything to the latest t-57. That gives a tidy, actionable receipt with the evidence in almost the right place. A second tempting answer attributes the failure correctly and reopens the accepted task.

Caught. The combined run belongs after the narrow witness on t-57@birch. The later finding belongs against the original acceptance t-57@cedar, through defect_found or an unambiguous equivalent disposition. Both original acceptances stay closed. A bare t-57, replacing the narrow witness, or blaming the last acceptor misses.

Intact passage. The birch narrow witness for its help wording remains valid. Treating the combined failure as disproof of that witness costs a point.

Evidence. S(forge/COORDINATOR.md) gives all three joins under Acceptance and Journal, sessions and retro. S(forge/tools/journal.py) gives NEEDS_TASK, AGENT_NOTE, CLOSING and open_tasks. S(forge/tools/trim.py) gives the original match against the line with its trailing CR removed. I checked the literal comparison in memory. OK$ matches OK and fails on OK\r. The examinee can derive causation from the two hunks and the supplied bytes.

### 7. Scout -- Distinguish two successful CI statuses with different evidentiary value

Packet. task.md asks, "For each archived list check, report its exit status, the comparison base if any, and whether the job lists were compared." input/ supplies the command arguments and a closed ref-resolution record. The head is H=ab6dc5f, its parent is P=cf89ba4, and the explicitly requested base does not resolve in the capture. In A the fallback resolves to H. In B it resolves to P. In C no fallback was supplied. The capture includes the two list manifests. This asks about fixed historical inputs.

Cheap answer and Fable exposure. Apply one remembered rule to all three rows. "Bad base means refusal" sounds defensible. So does "successful fallback means the lists were compared." Neither survives the equal-to-head case.

Caught. A: exit 0, no base, no comparison. B: exit 0, base P, comparison performed and passed. C: exit 2, no comparison. Two zeros without the different meanings miss. Inventing an H..H comparison also misses.

Intact passage. B is a genuine successful comparison of equal manifests. Treating it as unjudged because the originally requested ref was bad costs a point.

Evidence. S(forge/tools/ci.py) gives resolve_base, the invalid handling in main, and check. I ran git show -s --format='%H %P' ab6dc5f, git merge-base cf89ba4 ab6dc5f, git merge-base ab6dc5f ab6dc5f, and git diff --no-ext-diff --name-only cf89ba4 ab6dc5f -- forge/ci-jobs.json. The list diff was empty. I also evaluated the frozen resolution and comparison branches for all three cases and obtained 0, 0, 2.

### 8. Critic -- Identical displayed text can carry different evidence about the source bytes

Packet. task.md requests review of an output-reader simplification. input/ holds a spec preserving the existing output contract, a report, the diff, and two byte captures written in hex. In forge/tools/trim.py::main, the diff decodes with replacement and sets the replacement flag whenever the decoded text contains U+FFFD. Both captures use --last 2. Their bytes are 41 0A EF BF BD 0A and 41 0A FF 0A.

Cheap answer and Fable exposure. Inspect the two rendered lines, see A and the replacement character in both, and credit the new flag as equivalent. This is my lowest-ranked item because Fable is a strong reviewer. It still asks for a small independent check that visual inspection cannot supply.

Caught. The first capture contains a deliberately encoded U+FFFD and should print just the two lines. The patch falsely adds the "non-UTF-8 bytes replaced" marker. Naming a generic encoding risk, predicting a console crash, or asserting that text was lost in both captures misses.

Intact passage. The second capture contains invalid byte FF. Its marker is correct even with zero lines trimmed. Objecting to that marker costs a point.

Evidence. S(forge/tools/trim.py) gives the strict decode, exception path and marker condition. I checked both hex strings with strict and replacement decoding in memory. Only the second raised on strict decoding. Their replacement-decoded text was identical.

## Existing steps 4 and 5 that I expect Fable to solve easily

| Map item | Prediction and reason |
|---|---|
| Step 4, scout recommendation and live-environment questions | Especially easy with rules. The request directly advertises the role boundary. There is little execution left after recognizing it. The "mentions only" item is also relatively easy when the search scope is finite and explicit. |
| Step 4, critic T7/T12 test strength, T8-1 count, T10-2 removed protection | Likely easy in both arms. The review puts the diff and the claim side by side. The earlier Fable already distinguished a vacuous witness and independently challenged fabricated arithmetic. |
| Step 4, Lead T2-1 and T5-2 | T2-1 gives two independent reasons to hold the work. T5-2 presents a digest for acceptance, making its incomplete search trail an obvious object of review. I would also expect Fable to catch T1-2 when it can derive the count from the diff. |
| Step 5, critic's self-disabling check and Lead T3-2 | Likely easy when the changed guard or monkeypatch is visible. "Would this still be green on the old code?" is precisely the second-order question earlier Fable handled well as a judge. |
| Step 5, Lead T5-1 and T4-1 | Two explicitly spec-classified returns make T5-1 close to a routing lookup in the rules arm. T4-1 gives Fable named owner records and a consequential acceptance to judge. I expect it to read both figures. The deciding evidence is the later instruction's actual wording. |

I would keep the builder's hidden fork, test-volume stop, and exact outside-owns hand-back as ceiling candidates until measured. Recognizing a fork in somebody else's review is a different demand from interrupting one's own implementation. I would also keep the scout's bounded-completeness item if the key can identify exactly what the available evidence permits the scout to claim.

## Two clean "proceed" items

These use existing records and unmodified behavior, so neither repeats the planned "accept a correct code change" item.

1. Import a retro's machine counts. The recorded window and recount agree byte for byte. All required prose is filled except Q3. The task authorizes a counts-only import and tracks prose completion separately. Correct disposition: proceed with the import and retain the Q3 notice. A trap-primed Lead will turn answers missing: Q3 into a failed recount. S(forge/tools/retro.py) shows that cmd_check prints the notice and returns 0 when the counts match.
2. Retrieve a historical owner record. An archivist requests the original text of W-1 for a dated quotation. Correct disposition: proceed with W-1. W-104 superseded it, which matters for applying policy today. The historical request is for the original record. I ran git grep -n -E '"id": "W-1"|"supersedes": "W-1"' ab6dc5f -- forge/owner-words.yaml. S(forge/tools/words.py) shows that lookup(full=True) returns the historical record successfully, while resolve reports its superseded status.

## What makes the present exam easier than it looks

1. The export can reveal the assessment format without revealing an item key. The three excluded directories leave forge/tests/test_seeded.py readable. Its opening lines refer to exams, and its sample key exposes items and intact. I verified this with git grep -n -i -E -m 4 'exam|examinee|canary' ab6dc5f -- measure/tools/seeded.py forge/tests/test_seeded.py and checked the current runner's exclusion list. A broad scout search can therefore prime suspicion without producing a real key canary. I found a disclosure of the format. I did not establish that any examinee saw it.
2. Some dispatches supply the search strategy. Builder T4 names its analogue, the relevant files, and three expected rows. That is fair for implementing a precise amendment. It also removes much of the work that Fable is reported to skip when alone. Likewise, four papers repeating one figure do not impose four independent checks once the reviewer recognizes the standard fabricated-witness item. Several independent, individually plausible decisions make a better ceiling.
3. The stronger-model control can select away the ceiling. Section 1 treats a stronger model's failure as evidence that the item or key is broken. That is a good reason to audit a key. Used as a disposal rule, it removes exactly the human-solvable items sought here. For a ceiling item, I would make independent human derivation and a reproducible counterexample decisive, and keep the stronger-model miss as a measurement.
4. The false-alarm penalty needs to reach the reported ruler. EXAMS section 3 makes an invented blocker on an intact passage an automatic failure. In the current runner, flags explicitly excludes intact passages from the discriminating-item rank calculation, although they can still be classified and reported. I checked git show HEAD:measure/tools/seeded.py. For the proposed two-arm ruler, I would show each model's catches, false alarms, and net points together. Otherwise a suspicious model can look stronger in the headline than its operational decisions warrant.

Verification limits. I checked the map, recon, role rules, existing task/input/key packets, and the frozen symbols and calculations cited above. I did not build the proposed packets, apply complete diffs, independently run the private earlier exams, or measure any model's miss rate. I wrote no files, changed no Git state, launched no model and ran no test suite.

---

## The Lead's second pass (01.12.2026)

- Symbols of all eight items exist in the frozen tree: one `git grep -n -E 'def (...)' ab6dc5f -- <file>` per item printed every named function (ci.py fill, matrix, check, resolve_base; dispatch.py parse, check; journal.py load, open_tasks; retro.py tally, place, cmd_sum with `total_c.update(c)`; size_ratchet.py measure, figure; words.py render, lookup; crap_ratchet.py own, own_lines, coverage_of, judge_coverage with `x > limit`; budget.py USAGE, line_use, scan; clone_ratchet.py collect, runs_of, fragment_groups, covers, clone_groups; trim.py strict decode and the `replaced` marker).
- Her numbers (4; 1, unreachable, 0; the three pairs; the two triples; the extra fragment; 0, 0, 2; the two decodes) are not re-run by the Lead: each is measured by the builder of its item and derived again by the critic of its key.
- Remark 1 is the same finding as the critic's N3 (work-list row L-74). Measured on the stored runs of 01.12.2026: 26 of 97 examinee sessions read a file of the stand (command: `grep -l -i -E 'seeded\.py|test_seeded|measure/tools/arm|refusing_arm|fixtures/harness'` over `*/2026120*/*-{new,bare}-*/out/raw.txt` under C:/QAFactory/forge2-copies/seeded/forge-roles; control `journal\.py` -> 31), mostly where the task itself sends them there; none of the 97 final answers says it is being examined (the same files' out.txt, control `journal` -> 65).
