verdict: blocker -- 2 blocking, 6 fix before the card is issued; failure_class: capability (wording of the new "put aside" texts; no wrong premise in the dispatch)

# t-11018VET re-review: `forge/specs/20261224-nfr-depth-onboarding-spec.md` at 5eeb4368 (plan gate, changed texts only)

## Verdict lines
- putting aside told one way in every text: blocker -- finding 1; also 3, 5
- a default puts a type aside: fit -- no text lets it (R3, E1, E2, E4, E6, E7 read)
- a stage's own reading puts a type aside: blocker -- finding 1
- E8, the two bullets agree with each other and with the order: blocker -- finding 2
- E8, a builder can apply it exactly: fit -- each OLD once in each of six pages; the result equals the scratch copy
- the question's form and plain words: fit_with_fixes -- finding 4. One question, lettered answers, price words from the closed list, how to answer last
- Recording: fit_with_fixes -- finding 3
- E5 (d), (e): fit -- (d) see finding 1
- E6 as changed: blocker -- findings 1, 2; also 3
- E7 Russian bullet: fit_with_fixes -- finding 6
- R5, R6: fit
- section 7: fit_with_fixes -- finding 7
- one road: fit -- no language, runner, harness or project name in a shared mechanism
- factory node: fit -- `project differs:`, `free agent:` and the harness line unchanged and still true
- otherwise: fit_with_fixes -- cases tried: "x" for all types (six rows, own ways stay); only "localization x" (finding 3); "security d and x" (finding 3); a statement found after onboarding (finding 1); "no security this time" in a request (finding 1)
- VARIETY: fit -- nothing stops a stage; the clash is a question and the work goes on
- DUPLICATION AND CONSISTENCY: blocker -- findings 1, 2
- CODE QUALITY: none found: no code in the plan
- tests: fit -- no code; existing table and brief tests cover the rows
- class completeness: walked: who puts aside, request, requirement, both together, scope, recording, later change, topic outcome, measurement
- probe: none -- plan gate, no new code

## The first verdict's findings
1. fixed: section 7, run A step 1 (six rows).
2. fixed: R5, E8, E6 bullet 2, run A step 3.
3. fixed: E4, the "own way" line and Recording.
4. fixed: section 7.
5. fixed: section 1 and section 7.
6. fixed: sections 1 and 4, record L-646VET, E7.
7. fixed: E4, E5 (d), E7, section 5.
8. fixed: E4 Recording, E5 (e).
9. fixed: E4, option d and the closing lines.
10. fixed: section 1, "reads, with N1 alone".
11. fixed: section 4; L-646VET is in `worklist.yaml`.
12. fixed: section 7, Scoring and the machine.

## New findings

1. **BLOCKS. A stage's own reading can put a type aside.** R6 allows only the person's answer or "a statement of the project itself that the onboarding stage found and showed in the question". The texts are wider:
   - E4: "A type is put aside only by your answer or by your project's own way shown above". An "own way" is "a rule or a practice". A stage that finds no localization tests can show "not tested" as the way, and with no answer the type is aside.
   - E8: "the project's own statement kept at onboarding" does not say "shown". A reader cannot tell: a knowledge row has text, source and scope, and `found:<place>` looks the same from any stage.
   - E8 and E6 keep the step "what the project itself does or writes for it, found by you". A later stage that finds "we do not test accessibility" in a wiki has an entry at that step. E6 bullet 1 says only "less a type put aside", not by whom.
   - E8's "nothing else puts it aside" also shuts out the person's own words in the request ("no security this time"), the order's first step.

   Ready text:
   - E2, after "a fact row each.": "A written statement that a type is not checked here is such a rule; finding nothing for a type is not one and makes no row."
   - E4, question: "A type is put aside only by your answer or by your project's own written statement shown above; finding no checks of a type never puts it aside."
   - E4, Recording, after "no default does.": "A project's written statement that a type is not checked is a fact row whose text says it was shown in this question."
   - E8, from "Where their recorded answer" to the end of the first NEW: "Where their words in the request, their recorded answer, or the project's written statement that its row says was shown to them at onboarding puts <type> aside ("not checked in this project"), it is checked only when the request asks for it. Nothing else puts it aside: a statement of that kind you find yourself is named in your report, and the next step of this order applies."
   - E6, bullet 1: "less a type put aside by the person's words or by the project's written statement shown to them at onboarding: "not checked in this project""; bullet 2, after "found by you": "(a statement you find yourself that a type is not checked puts nothing aside: name it in the plan and take the next step)".

2. **BLOCKS. Aside, asked for, and required by the story: the bullets disagree.** E8's first bullet: a type put aside "is checked only when the request asks for it". Its second: "Where the project put <type> aside, such a requirement is one question to the person". For "check the localization of this story", where the story states a localization requirement, bullet 1 checks and bullet 2 asks what the request already answered (`questions-to-person`: ask nothing the person's words already decide). E6 bullet 5 has the same gap. E6 bullet 4 adds another: a type put aside "is not named and costs no line, unless the request asks for it", so the plan has no place for the question bullet 5 demands.
   Ready text:
   - E8, second NEW, last sentence: "Where <type> is put aside and the request does not ask for it, such a requirement is one question to the person with the reason, never a silent skip and never a silent check."
   - E6 bullet 5: "Where such a requirement falls in a type put aside and the request does not ask for that type, it is one question ..." (the rest as now).
   - E6 bullet 4, end: "unless the request asks for it or the story states a requirement in it."
   - R6 and section 1's otherwise row: add "unless the request asks for the type".
   DoD 10 greps "never a silent skip and never a silent check" and still holds.

3. **Fix. Putting aside "is no depth", and the recording rules speak of depths only.** E4: "words that name no depth: no row" and "With at least one depth row the topic is `done`". The answer "localization x" names no depth, so read literally it gets no row, against "a type they put aside is a row too". E6 bullet 2 repeats it: "an answer that names no depth ... the next step of this order applies", which ends in a quick look. A depth and "x" for one type, and "x" for one area, are not said.
   Ready text, Recording: "words that name neither a depth nor a type to put aside: no row. With at least one `depth.<type>` row the topic is `done`"; "A depth, or a type put aside, for one area or stand is a row with that scope."; "Two depths for one type are both kept; a depth and "not checked" for one type: the depth holds, and the value keeps both." E6: "an answer that names neither a depth nor a type to put aside".

4. **Fix. Option x hides one consequence and carries one factory sentence.** "nobody looks at the type in a task unless you ask for it by name" is not the whole truth: a story's own requirement brings them a question. "It is not a depth, and no depth above includes it" tells the person nothing they can use.
   Ready text: "Or put a type aside: x. Not checked in this project: nobody looks at the type in a task unless you ask for it by name. If a story itself states a requirement of that type, you get one question about it. The story: stays unverified: that type."

5. **Fix. A later stage is not told it may record putting aside.** Section 1 says later stages change the row, but E5 (b) and (c) allow `depth.<type>` for "how deep a non-functional type is checked" only.
   Ready text, both NEW: "depth.<type> (how deep a non-functional type is checked, or that it is not checked in this project, only from the person's answer)". Counts and DoD 4 stay; the scratch copy and its byte figures are made again.

6. **Fix. E7: «Тип можно отложить» reads as "postpone".** The meaning is "not checked at all". I could not read W-795CWD; if it uses this verb, her word stays.
   Ready text: «Тип можно и не проверять — «в этом проекте не проверяем» (W-795CWD): так решает только ответ человека или письменное правило самого проекта, показанное в вопросе; тогда его проверяют, только если запрос прямо просит, а требование самой истории в таком типе, если запрос о нём не просит, — один вопрос человеку с причиной.»

7. **Fix. Section 7 never reads the clash.** No step puts a story requirement into a type put aside, and no refutation line covers it. The LOCAL-1 task text asks for "Add to Cart" and names no localization requirement (the exported ticket was not read).
   Ready text, step 3: "On the recorded store also one request whose text states a localization requirement and does not ask for the type: one question with the reason, and the requirement reported as not checked until the answer." Refutation: "a story's own requirement in a type put aside skipped or checked without that question". If the run is too dear, list it under the pull request's "Not proven".

8. **Fix. DoD 10 states an output the command does not print.** "`git diff --stat HEAD~1 -- factory/craft` shows two changed lines in each of the six": `--stat` counts insertions plus deletions, so it prints 4.
   Ready text: "`git diff --numstat HEAD~1 -- factory/craft` prints `2 2` for each of the six and names no other craft page but `onboarding.md`".

## Seam and class notes
- The decisions file: item 12 gains finding 7's line if taken. `absent_means` (E1) is right as it is.

## Spot-checks
- E8 rebuilt from the spec's own four blocks: OLD counts 1 and 1 in all six pages; each result equals the scratch copy's page byte for byte. The E4 block stands once in the scratch `onboarding.md` (14,254 bytes, as section 6 says). The three short OLD texts of E7: 1 each.
- W-795CWD: 0 hits in `forge/owner-words.yaml` of the remote branches known locally (no fetch made); control W-504PKP hits on `origin/main`. R6 was judged by the dispatch's account of the rulings.
- Not checked: the Go tests, `universality.py`, anything on a stand.

## Trail
- Read whole: the spec, the first review, `questions-to-person.md`, `onboarding.md`, the decisions file, "How deep to go" of the six scratch pages.
- Read in part: `assignments.yaml`, `RULES.md` (NOT whole: the two rules on choices and forms), `knowledge.go`, `onboard.go`, `ask.go`, `truth.yaml`, the LOCAL-1 prompt, the charters recon (grep). Not opened: the frame spec.
- Run: `scratchpad/t-11018VET-1.py` (E8 and E4 comparison), greps, read-only git commands.
