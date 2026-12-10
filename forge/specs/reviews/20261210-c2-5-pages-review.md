# Review t-10070PKP: C2-5 craft pages (red-analysis, bug) at ae92660, branch w/t-10069PKP

## Verdict lines

- factory/craft/bug.md: blocker -- one rule says the opposite of the card: bug.md:14 makes a found folder under a product root the place to write, where C2-5 Delivers (with A2) sends the bug to the story folder until the person says yes (F1); five fixes that do not block (F2, F4, F5, F6)
- factory/craft/red-analysis.md: fit_with_fixes -- every Delivers item and every amending-card rule is present; one rule appears twice across pages (F3), plus a typo, a wrong tag, one optional item made mandatory, two consequences lost and two opaque terms (F7-F11)
- overall: blocker -- 1 blocking finding, 11 that do not block; failure_class: capability (the card was right, the page misreads it)
- tests: fit -- `test: none -- review`; these are judgment pages and no row is owed; the builder's witness checks form only (headings, ids once, no Cyrillic), and it carries a negative control
- one road: fit -- the craft text names no tracker, runner or language. "pytest" appears only in bug.md Examples, under the line "an example, never a condition". Every form is stated as a default (template, place, severity scale, flaky policy, look-around depth, duplicate route)
- factory node: fit -- the C2-5 card carries `project differs:` and `free agent:`; the pages state each of those as the person's word, then the project's practice, then the default
- variety: fit -- an unknown value never blocks or passes silently. A severity word outside the scale is kept; a template with no slot is written in its own style; an unreachable tracker gives `duplicates: not searched: <why>`; a cause that fits nothing is `other`; summary `unknown` means read the raw output; an unidentified build is "not yet possible"; a policy that contradicts testing logic is asked about while the default holds
- architecture: fit_with_fixes -- the pages touch AR-1/AR-2 (example-only names), AR-27/AR-28 (the unknown is named, never a pass) and AR-29 (G6.C judges by the page). The builder report describes these by content and names no AR id (F12)
- duplication and consistency: fit_with_fixes -- F3, F4, F5, F6. Grepped across the sibling worktrees t-10065..68 for "both readings", "contradicts testing logic", "person's own words", "known to be there", "personal data", "in the same form"; positive control: the same grep hits questions.md:42
- code quality: fit -- no code; page quality is covered by F7
- class completeness: the surfaces walked were (a) every page rule against its source line, (b) every rule against the sibling pages (duplicates), (c) every tag against the map, (d) every quoted or backticked token for internal names. Neighbours fixed in this verdict: F3/F4 for the question-path rule on both pages, and F5/F6 for both shared-rule pairs inside C2-5
- probe: none -- docs-only craft pages with no new executable behaviour

## Findings

F1 (blocks), bug.md:14, rule "A folder you found under a product root is the default place until the person says yes." Source: C2-5 Delivers, "a found folder under a `product` root -> the default place until her yes at G6.P, A2". A2 Delivers: a write under a product root is allowed only for a test-form path or a project place sourced from the person. The page makes the found folder the place to write. Concrete case: the project keeps bugs in `<product>/docs/bugs/`, the performer finds it, and the person has not answered yet. The page sends the draft into the product root, and the G6.C critic, who judges by the same page, accepts it. Fix: "When the project's bug place is a folder under a product root, write the bug under the story folder until the person says yes to that folder."

F2 (does not block, fix in this round), bug.md:22, "With no requirement it is an observation or a question, not a bug." This narrows the oracle to a requirement. C3-8 also accepts `reference`, `confirmed_precedent` and `person_word` as expectation sources, A26 ANSWERS says "a bug's expectation source stays G5.3's (C3-8 kinds)", and the analyst source itself says "a person's own words ... are the expectation". Case: the person answered "round to 2 decimals" and the product rounds to 0; under this page that is not a bug. Fix: "A bug needs an oracle: the expectation it breaks and its source, quoted in their own words; with no source it is an observation or a question." The kinds stay uncopied.

F3 (does not block), red-analysis.md:79, "ask one question with both readings quoted, and go on. A person's own words ... are the expectation." The same rule stands at questions.md:42 (t-10065PKP). A33 L5 homes "PA-279's question and person's-words halves -> A31 L18 on `questions` (read at `reds`), its first sentence stays on `red-analysis`". Fix: drop both sentences. The red-analysis:25 rule ("a question for the person, never a bug") already reaches the questions page. Keep red-analysis:80.

F4 (does not block), bug.md:13, third sentence "A practice that contradicts testing logic is asked about with the reason, never refused and never adopted silently." The home is the questions page (C2-2 Delivers: "`questions`: a practice that contradicts testing logic is asked with the reason ..."), and that rule stands at questions.md:21. Fix: drop the sentence. The template sentence before it stays.

F5 (does not block), bug.md:23, second sentence "A contradicting code place with no requirement behind it is a suspicion." This duplicates red-analysis.md:23 ("A contradicting code place with no oracle is a suspicion, not a bug", analyst Techniques, last bullet). A33 L15 puts only the first half on `bug`: "a draft from reading code names the requirement (G5.3) and the code place: path, line, quote". Fix: drop the second sentence from bug.md.

F6 (does not block; the cards cause it, the Lead's call), bug.md:45, "A suspected shared cause is a link to the other bug with why, never a merge." This repeats red-analysis.md:69. Both A35 L8 (`bug`) and A26 STAGE 5 (`red-analysis`) name it. Recommended home: red-analysis, because grouping is decided there (A35 L8 itself sends PA-680 there, and bug.md:45 already points there). On bug.md, keep "lists each manifestation ..." and the links as content the bug carries (bug.md:15).

F7 (does not block), red-analysis.md:43, "never one a Then" (read with Read). The source is "never on a Then" (analyst Techniques, "Judge a manual check by its captures"). Fix: "never on a Then having passed".

F8 (does not block), red-analysis.md:29, tag `refs:A31`. The absence-control rule is A31 L10 (rows PA-400, 385). refs:A31 is R/vocabularies.md:84-104 and R/artifact-contract-run.md:62-124, and neither holds that rule. Fix: `(amend:A31)` alone.

F9 (does not block), red-analysis.md:16, '"nothing beyond" says what was tried'. A26 makes "what was tried" optional: the card title says "what was tried when given", and K1 says `--tried` is never refused for its absence (D-57HOU). The quoted token also reads like a record name. Fix: "When you found nothing, say why, and what you tried when you have it."

F10 (does not block), red-analysis.md:33 and :49. Two of the analyst's "Where bugs hide" lines lose their consequence. "Test data weaker than the case's Given ... its red or its green proves nothing" became red only, although A26 L1 has green manual checks judged too. "An expectation copied from the code. A test written to the implementation can only pass: its green is no evidence" is listed at :49 with no consequence. Fix: restore "or its green" at :33, and add "its green is no evidence" at :49.

F11 (does not block), red-analysis.md:54 "(an entry, ...)" and :67 "(an entry for reds)". These are bare internal terms (a knowledge entry, the stage id `reds`) with no gloss for an executor. Fix: "a project knowledge entry for red analysis".

F12 (does not block), builder report, "factory/RULES.md" paragraph. The invariants are described by content and no AR-n id is named. Fix: add "AR-1, AR-2, AR-27, AR-28, AR-29" to the report or the commit body.

## Answers to the builder's five questions

1. Mechanism list and confirmation levels. Mechanism: no page defect. C3-3's red-causes.yaml holds causes only (`flaky` needs "the mechanism" in words), so the closed list of refs:A31 has no home in any card. Recommendation, the Lead's decision: the C2-2 edge pattern ("a vocabulary no code reads -> the page is its one home") puts the seven words on red-analysis, closed with `unknown`; otherwise C2-1 lists the closed mechanism list as `not_carried`. A second list in red-causes.yaml would hand a C3-3 data change to a vocabulary no code reads. Confirmation levels: no data home. A35 L13 derives them (the person = the G5.P answer; reproduced = a linked red test), so the plain words on bug.md:21 stand. Reject the record-schema field.
2. Plain words instead of cause ids: agree, keep. red-analysis:9 points to the list, and C2-2 Delivers forbids field names.
3. Attribution: accept slices:A16 and slices:A15 as A26 L3-L5 assign them. No per-line id is needed. Fix the one wrong tag (F8).
4. The `test-case` pointer: keep it. A26 CASES says "read factory/craft/test-case.md before your first case row (named, not loaded)". The page is A32's new page (part10 A32 owns, TC-1a), not a C2 page. That is a note for the Lead's order, not a finding.
5. Origin "rests on a named run or record": keep it; it is not invented. It is the analyst's control experiment ("the effect is there without the change ... a product bug, not from this story", red-analysis:35) plus "Say how far you got" (red-analysis:27). With nothing to rest on, "cannot be established" errs the safe way. Recommendation: add a pointer, "(the control experiment, red-analysis page)", so the derivation is visible.

## Seam and class notes

- Proposed node N-1 (owner: the Lead; executor: the C2-1 builder): the tag form for rules that come from a card or an owner word and have no map id. This page uses "(card C2-5)", "(W-174)", "(W-28)"; siblings use "(no id: the owner's word W-402JGZ)" and "(P24)". The C2-1 edge "an id not in its digest -> red" could red them all once pages_check lands. One form is needed for all pages.
- Duplicates the cards themselves mandate, which are not findings: the absence control (A31 L10: `requirements` and `red-analysis`, "the same words"); personal-data masking (A35 L11: `bug`, `manual-pass`); a breach with no test (A28 (d): `bug`, `exploration`, `manual-pass`).
- A25 was rightly not written (part5 A25 STATUS, W-438JGZ).

## Spot-checks

- Analyst `## Where bugs hide`, 14 bullets: all present, two narrowed (F10). `## Techniques`, 15 bullets: all present; "no return to gate A" was rightly dropped as an old stage name. Tools lines PA-295 / field_absent / code-reading draft / NOT_EXECUTED land at red-analysis:33, :37, bug:23, red-analysis:17 (A33 L6, L15). When to ask: the budget line is at :80; the two-readings line goes to F3.
- Bug-reporter `## Where bugs hide`, 7 bullets, and `## Techniques`, 9 bullets (A35 L8 "whole"): all 16 present, at bug:13-36 and :45-46.
- C2-5 verify-a-fix: the five clauses are at bug:51-55, and they match. The title is verbatim. The default form items required by A35 (severity line, Impact, answer id, `no red test`) are at bug:70-84, with the severity words verbatim.
- slices:A11 at :61, A16 at :63, W-406JGZ (root cause, grouping, look around) at :47 and :67-69. W-174 matches the four origin words at bug:40.
- No Cyrillic: python count 0 on both pages (positive control: owner-words.yaml gives 73903). No CRLF in the pages or in RULES.md (consistent).

## Trail

- Read: dispatch r-c25.txt; both pages whole; the builder report; part2b C2-1, C2-5 (and C2-2..C2-4 Delivers); part4-2 A16; part5 A25 STATUS; part6 A26 STAGE 5, ANSWERS, OLD LIMITS, L1-L5 rows; part8 A28 amends and (d); part10 A31 (head, L10, L18), A33 (head, L5, L6, L10, L11, L15), A35 (head, L8-L13); part3 C3-3 red-causes.yaml, C3-8; part4 A2 Delivers; RULES.md "Delivery and reporting".
- Sources: agents/qa-failure-analyst.md whole; agents/qa-bug-reporter.md, Where bugs hide/Techniques/When to ask; R/vocabularies.md:84-104; R/artifact-contract-run.md:62-124; R/tester-manifesto.md:5-17; R/external-writes.md:38-72; slices qa-automator/handoff-keys-3, qa-failure-analyst/handoff-keys-2, qa-bug-reporter/handoff-keys, all § Not yet in rows; digest rows refs:A31-A32, slices:A11, A15-A17.
- Owner words read from forge/owner-words.yaml: W-28 (superseded by W-131, same words "да"), W-174, W-406JGZ, W-438JGZ, W-495PKP.
- Commands: `git -C /home/user/wt/t-10069PKP status --porcelain` printed nothing at HEAD ae92660. Greps for backticks and internal names on both pages (hits listed under F9 and F11). Sibling-page greps as above. The commit times of the sibling worktrees (18:08-18:12) bracket the builder's 18:09:04, so its "siblings absent" claim held when made.
