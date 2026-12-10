# Review t-10074PKP: C2-2 craft pages (requirements, questions, report) at b845336, branch w/t-10065PKP

## Verdict lines

- factory/craft/requirements.md: fit_with_fixes -- all 10 mapped ids present, A31/A37/A10/A21 carried. Fixes: rules stated twice, one source line missing, the vocabulary copied while the page says it is not (F6, F10-F13, F15)
- factory/craft/questions.md: blocker -- a factory-owned unreadable source gets pass/stop where A28 (b) gives the three access answers (F1); the "Good" example breaks the page's own rules on price and on factory-owned gaps (F4)
- factory/craft/report.md: blocker -- the delivery-word sentence inverts the RULES rule (F2); the Left-with-you bullet drops the kind-1 item it lists (F3)
- overall: blocker -- 4 blocking, 12 fix-in-round; failure_class: capability (the work, not the dispatch)
- tests (Q5): none -- C2-2 test line is "none -- judgment text"; no test file in the diff
- probe: none -- docs-only gate, no new behaviour; `pages_check.py` is not built (C2-1), so K1 cannot run
- duplication and consistency: findings F6 (inside requirements) and F5, F12 (across pages). Cross-page twins the cards require: the positive-control rule (A31 L10, also on red-analysis C2-5); ASSUME OR ASK has one home, questions (A26)
- code quality: none found -- the diff is 3 .md pages plus the builder report (`git show --stat ff84766 b845336`)
- one road: fit -- forms are stated as defaults ("a project's own form wins") on requirements and report; the question form is the factory's own stop language (C2-2 project differs); no branch on a tracker, runner or language
- factory node: fit -- C2-2 has its `project differs:` and `free agent:` lines; the pages add nothing that needs a new answer
- VARIETY / architecture (AR-1, AR-2): fit -- an unknown stays "unclear", "unknown" or a question on every page. Nothing blocks, defaults silently or hands a role's judgment to the person
- class completeness: I walked the price-line axis over all four priced options in the questions Examples; the factory-owned-option axis over L16, L18, L19 and the Examples; the duplicate axis over every requirements bullet against the A31 carried sections; the delivery-word axis over report L15, L23, L38 and the verdict example; the unreachable-source axis over requirements L25 against questions L18

## Findings

Line numbers below are positions in the reviewed commit, given so each line can be found. They are not used as references.

**F1 (blocks)** questions.md:18 "A problem the factory owns (a source it cannot read, a tool error, ...) ... offer only "pass, the factory records the problem" or "stop". In an unattended run only "stop" is offered." Source: A28 (b) says `source_unreadable` gets FR-50's three answers (not needed / here is how to reach it / here it is as text), and in comparison and night it "keeps FR-50's three, none a pass". Only the other factory causes get pass/stop. The page contradicts questions.md:19. Input -> wrong output: a source that 404s in an unattended run -> the executor offers only "stop" instead of the three answers. Fix: take "a source it cannot read" out of L18's list and say L19's three answers hold in every mode.

**F2 (blocks)** report.md:38 "A delivery word has three values: ready, ready once you finish the checks left with you, not ready. A product gap or a failure is never reached by the third." Source: factory/RULES.md, Delivery and reporting: "the third verdict `after_checks` (ready once the person finishes the checks ...) is never reached while a failure or a product gap stands". The page lists the values in a different order, so "the third" now means "not ready" and the rule is inverted. Fix: "'Ready once you finish the checks left with you' is never given while a failure or a product gap stands."

**F3 (blocks)** report.md:37 "A test written in this run, a path that does not exist, a command that needs your machine is not an item." Source: qa-doc-scribe.md, Where bugs hide: "A regression item that cannot run elsewhere: a test written in this run, ..." (PA-651, home C3-5). It is a defect of the regression list, not something to exclude from Left with you. The same bullet lists kind 1 "a check not executable here" (A35 L15). A test written in this run that cannot run here is exactly that kind, and this sentence drops it, so K8's "whole" fails. Fix: "In the regression list, an item that cannot run elsewhere (a test written in this run, a path that does not exist, a command that needs your machine) is a defect: name it."

**F4 (blocks)** questions.md Examples. (a) The "Good" whose-gap example (L65) is about a factory-owned tooling gap, yet it offers "hold until the proof rule is decided" and "send it back for rework", which are a choice between our fixes (L18, rule (7), A28 (b), RULES Refusals and doors). It also has no price lines (rule (8)). (b) In the stand example, option (a) has "the story: waits until the stand answers; delivery waits": words outside the closed W-233 list. (c) In the stop example, option (c) has no "you:" line. (d) Rule (9) asks for weak/good pairs for options-with-price and for an answer that was not approval; only the whose-gap example has a weak form. Fix: rewrite the whose-gap good form with pass / stop plus price lines (or choose a product-owned gap), keep every price line to closed words only, and add a weak form to the other two examples.

**F5 (fix in round)** questions.md:18 "What the factory's own probe proved unreachable is a gap in the report, not a question." vs requirements.md:25 "a 404 ... never recorded as 'unreachable by probe'" (A37 L5, invariant "only what the person cannot open is a gap unasked"). The source qualifier is missing: human-questions.md, item 4 says "for something unreachable that the person can open, the three standing answers". Fix: "What nobody can open, as the factory established, is a gap in the report; anything the person might open, a 404 included, is asked."

**F6 (fix in round)** requirements.md says the same rule twice: L39's last sentence = L82 (no criteria); L64 = L73 (boundary list); L41 ~ L79 (norms nobody states); L55 ~ L69 (compound); L65 ~ L72 (failure); L16's comments-and-attachments clause ~ L19. The A31 sections must stay whole (A31 L2, L3). Fix: cut L64 and L65 back to the card's words ("boundaries named", "error behaviour named", A21). Delete L39's last sentence and L16's clause. Merge L41 with L79 and L55 with L69 into one bullet each that carries both ids.

**F7 (fix in round)** questions.md:22 misses half of card rule (6): "a gap known since onboarding (its entry applies sources and the gap's first-need stage, C4-12)" (TQ-71). Fix: add it next to the first-look gap.

**F8 (fix in round)** questions.md:3 "The question rules are written in the language the person chats in". C2-2 project differs (A6): the asker writes the question in `chat_language`, while the page and documents stay English. Fix: "A question is written in the language the person chats in; documents stay in the repository's language."

**F9 (fix in round)** questions.md:27 says "in this order ... how to answer, last ...; and the price of each option", which puts the price after "last". L33 makes "three lines" mandatory, but card rule (8) says "for example in three lines", a default form (C2-1). Fix: put each option's price under that option, keep how-to-answer last, and say "for example in three lines".

**F10 (fix in round; builder Q1)** requirements.md:7 lists the outcome words and then says "(not built yet; no copy here)". C2-1: "a closed vocabulary cited from its data file, never copied". Fix: cite `factory/data/source-outcomes.yaml` and drop the inline list. The behaviour of each outcome already stands in the Craft rules, and the Examples' sources line shows the words as a default form.

**F11 (fix in round)** requirements.md:21 drops part of A37 L4: "else controlled at first use and recorded" (in the project's knowledge). Fix: add it.

**F12 (fix in round)** requirements.md:41 "they hold by default, one may be marked 'does not apply'" (requirements-register.md:62, "silence or 'yes' keeps it") vs questions.md:44 "never carries a proposed default and silence adopts nothing" (the home of refs:D2). Fix: show derived norms as A26 shows assumptions, confirmed by her answer at the stop, or limit L44 to readings of a requirement and name the norm case.

**F13 (fix in round)** A refs:A6 source line is missing: coverage-design.md, Discovery handoff: "Do not enumerate a parent portfolio, all siblings, or all children without an explicit relation." Fix: add it to requirements.md:16.

**F14 (fix in round)** The C2-2 edge says "sources disagree -> the commit names the dropped reading". Commits ff84766 and b845336 name none. The four dropped readings (refs:D2 silence adopts, refs:D3 asks exactly twice, A31 L12 matrix form, the "Factory defects" section) stand only in the Lead's note. Fix: name them in the landing commit message.

**F15 (fix in round; builder Q4)** requirements.md:28 and :47 say "critical question", which is a form id (C4-3 `critical`, A28 (a) "blocking question"). C2-2 Delivers says no field names. Fix: "one blocking question, asked at once" (or explain the word once on questions).

**F16 (fix in round)** RULES Text shown to a person: "the asker reads its outgoing text for form-field names, plugin paths, dispatch ids, and internal row ids not explained at first mention, before it sends (the `questions` page)". The page lists what is banned (L29) but does not tell the asker to read the text before sending. Fix: one sentence in How to ask.

## Answers to the builder's questions

- Q1 (outcome words): see F10. Cite the file and do not copy the words. Recommendation: fix.
- Q2 (ids fully qualified): fit. This matches C2-1's form `(refs:A17, slices:A14)` and K5's `amend:A21`. Keep as is.
- Q3 (free-words classes homed on questions): fit. Card rule (10) puts them under `questions`, and D-54HOU says "classes her words by the questions page". The tag `refs:A26` is the nearest legal id. The owner-word carriers W-401JGZ and D-54HOU stand in the card.
- Q4 (critical form not explained): see F15. Recommendation: use plain words.
- A28 conflict: the rules belong on questions with `amend:A28`. A28 (b) says "'try before asking' is the `questions` page's rule" and (c) says "page guidance (the questions craft page)"; `pages_check` accepts A28 (C2-1 edge A1-A35). The gap is in the spec texts, not in the work: A28's `amends:` does not name C2-2, and C2-2's `amended by:` lacks A28, A26 and A21, although A26's amends and A21's Delivers name C2-2. Proposed node N-C22-AMENDS, owner: Lead (amended-by pass): add C2-2 `questions` to A28's amends, and A28, A26, A21 to C2-2's `amended by`. This is the Lead's decision to take. The A28 content has its own defect (F1).

## Seam and class notes

- The freeze commit 01226fb (MyBooks, C0-2) is not an ancestor of ff84766 (`git merge-base --is-ancestor` -> NOT-ancestor). It was made earlier: 18:06:59 against 18:11:59 on 10.12, on the Lead's branch. The time order that D-67PKP needs holds. Land the freeze on main before or with these pages so main's history shows the order.
- How checked and Seeded tasks are placeholders (Lead's ruling, not findings). `factory/data/craft-pages.yaml` and `pages_check.py` are absent, so K1 waits for C2-1.
- Siblings: the positive-control twin goes on red-analysis (C2-5, A31 L10). The ASSUME OR ASK home is questions, and requirements may carry a pointer line only (A26 "cited whole, one home").

## Spot-checks

- Mapped ids: all 21, each on its own page only. I counted them with a grep of `(refs|slices|amend):` over the three pages; refs:A26 = 5, all on questions.
- Card rules (1)-(10): present at questions L28, L31, L29, L30, L30, L22 (part, F7), L16+L32, L33-36, Examples (part, F4), L54. The W-233 price words are verbatim at L34-36.
- A31 carried sections match source counts: RT Where-bugs 14/14, RT Techniques 10/10 (13 minus PA-325/326/327), scout Where-bugs 15/15 (16 minus PA-393), scout Techniques 8/8 (Relevance at L18, Triangulate at L52, the rest at L117-122). A37 L1-L9 are present (L4 partly, F11).
- Owner words: W-232 at L22, W-490PKP at L20 ("asking more is no defect"), W-493PKP at L20, W-491PKP at L49.
- English only: `file` reports ASCII text for all three pages. No tracker, runner or language names: a grep for jira|gitlab|github|pytest|python|... returned nothing; control: "tracker" matches 1 line in requirements.md.

## Trail

- Read whole: the dispatch; C2-1 and C2-2 (part2b, lines 5-49); the three pages; the builder report. Read in part: A10 and A21 (part4-2), A6 (part4), A26 (part6, through a saved output plus greps), A28 (part8), A31, A35 and A37 with their L tables (part10); RULES.md (Refusals and doors, Text shown to a person, plus a grep of Delivery and reporting); topic-person-questions.md TQ-1..74; owner-words.yaml rows W-231..234, W-401JGZ, D-54HOU, W-490/491/493/495PKP, D-67PKP.
- Sources: human-questions.md (whole), person-owned.json, questions-for-owner.md:1-50, common-rules.md:59-67, conductor.md:65-79, coverage-design.md:7-34 and 89-97, scout-recovery.md:41-56, ticket-snapshot.md:20-31, adapters-read.md:81-109, test-report.md:1-170, requirements-register.md (grep), tester-manifesto.md:41-63, agents qa-scout.md and qa-requirements-tester.md:30-64, qa-doc-scribe.md:13-60, package-agents.4.md PA-239..256 and 528-531, 651-663.
- Commands: `git log origin/main..HEAD` (104 commits; the pages are ff84766, 99e7c2c, b845336); `git merge-base --is-ancestor 01226fb ff84766` -> NOT-ancestor; `git log -1 --format='%h %ci'` on both; `file *.md` -> ASCII text; the heading grep -> 5 headings in order on each page.
- Not verified: the Examples' default-form items one by one against C3-5's lists.
