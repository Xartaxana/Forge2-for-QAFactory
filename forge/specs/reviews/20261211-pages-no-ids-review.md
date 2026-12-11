# Review t-10087PKP: craft pages without forge ids (W-496PKP), diff c992947..0d92dac

overall: fit_with_fixes -- 0 blocking, 3 non-blocking fixes (exact text below); no rule lost by a tail removal, no broken sentence, no forge reference left, the G3.C rewording matches its source word for word.

## Verdict lines

- (1) rules kept: fit -- after the old text is stripped of id-only parentheses by one regex, 12 of 14 pages equal the new text line for line; the residual on the other pages is exactly the four intended edits; bullet counts are equal on all 14 pages (method in the Trail).
- (2) sentences and punctuation: fit -- no dangling punctuation, empty parentheses or double space in the new pages or the 61 criteria; the only scanner hits are 8 example-code lines that give the same 8 hits on c992947.
- (3a) "the plan critic's three assumption questions (...)": fit -- the bracket quotes the G3.C row's three questions verbatim (P20 removed); G3 is the plan gate (G3.P "test plan approved"); the G4.C row itself applies "G3.C's three questions", so the possessive form is the source's.
- (3b) "the runs the agent made itself and the runs recorded from elsewhere": fit_with_fixes -- see F1.
- (3c) "plan critic" / "tests critic" for G3 / G4 critic: fit.
- (4) no forge reference left: fit -- witness PASS; my wider search (forge, card, spec, ruling, axis, AR-, single-letter ids, F/C/B ids) finds only story ids (T-31), "test card", and the person called owner in story text.
- deep-look sentence (owner: "reword"): fit_with_fixes -- see F2.
- requirements practice line (owner: "one line"): fit_with_fixes -- see F3 (the cut is the owner's word; the fix is about where the dropped door now lives).
- Seeded tasks: fit -- each of the 14 removed sections held only `seeded_set: none yet -- C2-6 not built`, no rule; `seeded_set` stays in the index as the owner said; no code reads the heading.
- similar: (builder) verified -- the same grep finds nothing in factory/ and forge/tools at 0d92dac and 13 page files at c992947 (regression.md held only P24 tails), as the report says.
- friction: n/a -- accepted, no tool a role calls.
- DUPLICATION AND CONSISTENCY: none found: grep of "plan critic", "tests critic", "agent made itself", "recorded from elsewhere" over factory/ -- one wording per term.
- CODE QUALITY: n/a -- text only, no code in the diff.
- one road / factory node / VARIETY: n/a -- text edit by the owner's word; no shared mechanism, branch or node added.
- probe: none -- judgment text, no new behaviour, no runner with `--root`.
- mechanical layer: the builder DoD lists `words.py check` and `refs.py check`; the report carries no tail of either. Request to the coordinator: read them from the builder's hand-back. Not run by the critic. The JSON load is shown by the witness, which loads the index.

## Findings

F1 (non-blocking) factory/data/craft-pages.yaml:172 (test-code criteria). C4-4 tells the two roads apart by where the command comes from (`command_from: agent`, "the agent adapts by the command it passes") and a `record` run, which is for a place the tools cannot reach (CI, remote stand, device farm). "made itself" is not in the source, and every run, including a `--key test` run, is made by the agent through the runner. A critic reading the criterion can put a key-command run of its own making on the re-run list, though the first half excludes it. Replace
`except the runs the agent made itself and the runs recorded from elsewhere`
with
`except the runs on a command the agent chose itself and the runs recorded from elsewhere`

F2 (non-blocking; the wording is the Lead's text, so the decision is the Lead's) factory/craft/deep-look.md:16. Old: "the action that sends it" and the reason "not tried: the request was not sent". New: "press the button" and "reached the page", and the written status keeps no reason. The page also covers API probes ("A probe copies the client's call. When you imitate an SDK or API call by hand ..."). Scenario: in an API-only deep look the agent sets the dependency failure after the call has been sent. The new bullet talks about a button and a page, so its "not tried" duty is no longer plainly triggered, where the old bullet covered the case. Replace the bullet with
`- Set up the broken answer (for example, the server's 500) before the action that sends the request: the button you press or the call you make. If the broken answer never reached the product, write "not tried: the broken answer never reached it", never "the page coped".`
(The example lines deep-look.md:44 and :47 are UI examples and stay.)

F3 (non-blocking; the owner cut the bullet, and the carrier of the remainder is the Lead's decision) factory/craft/requirements.md:34 and factory/data/craft-pages.yaml:4. The removed sentences carried two things: the ban ("never a right") and its door ("a practice that names a right ... is a proposal in the plan or one question, never a permission"). The ban stands in common.rule ("A practice never widens rights.") and in manual-pass.md:9 and test-code.md:9. The door now stands nowhere in factory/: `git grep -i -E "never a permission|proposal in the plan"` finds 0 hits at 0d92dac; for a positive control, the practice-and-right grep finds 4 hits at c992947 and 3 at 0d92dac. Scenario: a found practice says "push to main". The ban stops the push, but nothing tells the stage to raise it as a proposal or a question, so the stage can drop it silently. Replace in common.rule
`A practice never widens rights.`
with
`A practice never widens rights: a right it names (a place for tests, a push, an account) is a proposal in the plan or one question, never a permission.`
The page keeps its one line. The rule goes to the index, a carrier the owner's cut left alone.

failure_class: n/a (no blocker).

## Seam and class notes

- Class: the four inline "A rule's ids close its line" and C4-12 sentences went with the tails (questions.md, report.md and requirements.md intros, the questions.md gap bullet), so the sentences that explained the ids left with them. The `card:` comments in deep-look and exploration went too. No sibling is left on the 14 pages or in the criteria.
- Index `statements` is kept as the trail (a non-goal); perturbations.yaml is untouched.
- Seam: nothing in factory/tests, factory/tools, forge/tools or forge/hooks reads "## Seeded tasks", "Generated by pages_check" or "Not generated yet". Positive control: the "## Seeded" grep finds 14 files and the "Generated by pages_check" grep finds 14 files at c992947.

## Spot-checks

- G3.C row (light-factory spec, section 3 table): "each live assumption (A26 ASSUME OR ASK): is it truly common logic, was the value read from the product's code (P20), or is it a business decision that had to be asked". The new bracket is the same text minus the ids. "frame 3" pointed to that section 3.
- G4.C row: "each assumption written at `tests` by G3.C's three questions". So "three" and the possessive both come from the source.
- C4-4 "Two roads for a result the agent brings": (a) `run` with `command_from: agent`, where the critic re-runs one test; (b) a `record` run, proven only by its evidence, with no re-run owed. "project differs: tests code cannot reach (CI, remote stand, device farm) -> `record`" supports "recorded from elsewhere".
- Owner W-496PKP (forge/owner-words.yaml, read in full; its words are Russian and are not quoted here, by the English-only dispatch): item 2 approves a rewording, item 3 drops the section, item 4 removes the ids entirely, item 5 keeps one line. The four edits match.
- Negative "no id left": the witness pattern plus my wider pattern find 0 hits. Positive control: the same wider pattern finds 1 hit on c992947 test-code.md ("owner W-221") and the F/C pattern finds 4 hits on c992947 check-selection.md.

## Witness

`python3 /tmp/claude-0/s/677096537136/scratchpad/ids-1/witness.py /home/user/wt/t-10086PKP`
```

PASS
```

## Trail

- Read: the dispatch header r-ids.txt lines 1-17; the builder dispatch d-ids.txt; forge/owner-words.yaml W-496PKP; the builder report; the witness source; the whole diff of levels, regression and exploration; the deep-look diff; the craft-pages.yaml diff; light-factory spec rows G3.C and G4.C; part3b C4-4 (card body) and the C4-2 re-run clause; factory/craft/deep-look.md lines 1-18.
- Method for (1): scratchpad/t-10087PKP-1/cmp2.py. For each page it takes `git show c992947:<page>` and drops the first-line `<!-- card: -->`, the `## Seeded tasks` section to the end of the file, and the old How-checked line (replaced by the new one). It then removes every parenthesis whose whole content is id tokens (`refs|slices|amend|card:<id>`, W-, P, C<n>-<n>, A, D, TC-, G, optional `owner `, optional backtick label), joined by , or ;. A unified diff against the new page follows, plus a count of `- ` bullets before and after. Output:
  automate 19->19 residual 0; bug 35->35 0; check-selection 75->75 0; deep-look 29->29 6 (the reworded bullet and two example lines); exploration 15->15 0; levels 10->10 0; manual-pass 18->18 0; questions 38->38 4 (intro ids sentence, ", C4-12"); red-analysis 47->47 0; regression 4->4 0; report 27->27 2 (intro ids sentence); requirements 88->88 4 (intro ids sentence, practice bullet); stand 20->20 0; test-code 30->30 0.
  A story id (R-, T-) removed by mistake would show as a residual, because the token list excludes those ids. None shows.
- Punctuation scan: `grep -E " [.,;:]( |$)|,\.|;\.|\.\.[^.]|\(\s*\)|[^ ]  +[^ ]| +$|[,;]$|\( | \)"` over the new pages gives 8 hits (bug.md:70 and test-code.md:50-67, example code). The same scan per page on c992947 gives bug 1 and test-code 7. The criteria scan by script gives 0 of 61.
- `git grep -l -E "\((refs|slices|amend|card):"` over factory and forge/tools: 0 files at 0d92dac, 13 at c992947.
- Path note: the header's owns line names /home/user/wt/t-10087PKP/...; no such worktree exists (ls /home/user/wt shows only t-10086PKP), so this file is written at the main-checkout path, as the Lead's message says.
