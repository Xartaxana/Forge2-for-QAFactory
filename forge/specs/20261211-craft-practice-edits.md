# Craft page edits from world practice (owner's word W-503PKP)

Source: forge/specs/20261211-craft-practice-proposals.md (items by number), checked against the sources in forge/specs/recon/20261211-t-10097PKP..t-10101PKP-verify-*.md; the owner took the [+] items and 23, 27, 39 with her changes, and left 4, 5, 6, 24, 25, 35, 37, 38.
Held for the ideal-test-factory look: item 1 (quality criteria beyond function), item 22 (mission and usage scenarios), item 28 (accessibility: a separate non-functional page, not manual-pass).
Batch D (deep-look, manual-pass: items 2 deep-look part, 23, 26, 27, 30, 31) follows the ideal-test-factory look.

Each edit is written as the rule's meaning; the builder fits the page's voice, places it under the right heading, replaces the named old sentence where one is named, and adds no rule not listed. No ids, no forge references, no source names on a page (W-496PKP). Examples stay examples, never a list owed on every field (W-498PKP).

## Batch A: requirements.md, report.md, exploration.md

- A1 (item 2), requirements: before you mark an expected value unknown, look for it in what the product itself claims (help text, user or API docs), in its other screens, in an earlier version, and in a standard or law it must meet. Quote what you find as the source; where it disagrees with the story, ask, quoting both: such sources can be wrong too.
- A2 (item 2), exploration: replace "The oracle is the requirement, never what the product does." with: the oracle is the requirement or another named source (the product elsewhere, an earlier version, its docs, a standard), quoted; never what the changed screen does now.
- A3 (item 3), requirements: a criterion written as one example ("3 items at 10 show 30") illustrates a rule: write the rule as a reading to confirm, and check its branches and boundaries, not only the example's value.
- A4 (item 7), report: where the project keeps a Definition of Done or exit criteria, the verdict lists each of its items as met, not met or not known, with the witness.
- A5 (item 8), report: the delivery word speaks for the testing only ("ready from the testing side"); the release decision stays with the person. Keep the three values; reword them so none reads as a release call.
- A6 (item 29), exploration: if the first look finds the product will not start or the story's core path is gone, say at once that this blocks further testing; it is never one row among others.

## Batch B: check-selection.md, levels.md, automate.md

- B1 (item 9), check-selection, where bugs hide: for each new or changed read or write of a record by its id, repeat the call as a second account of the same role with the first account's id, at the API and not only on screen; expect a refusal and the record unchanged.
- B2 (item 10, owner: one assertion, not one case), check-selection, techniques: valid partitions may share one check. Each invalid value is sent on its own, every other input valid, with its own assertion, so a first refusal never hides a missing second one; such attempts may live in one case. Fit or replace "One combined check may cover several outcomes when each is observable and its failure distinguishable" so the two do not contradict.
- B3 (item 11), check-selection, what the expected result may rest on: when the source fixes no exact value but does fix a relation between two runs (a narrower filter never returns more rows, a repeat changes nothing, reordering the inputs keeps the total), assert that relation and quote its source.
- B4 (item 12, owner: all states of a toggle), check-selection, techniques: for a changed condition joined by and/or, choose a pair of examples per condition where only that condition flips and the outcome flips. A changed toggle, switch or other setting with a few states is checked in every state it can take.
- B5 (item 13), levels: where the change alters an interface other services use and the project keeps contracts (consumer pacts, a schema), check the change against them at that boundary. (Naming the consumers is already on regression and check-selection: do not repeat it.)
- B6 (item 14), check-selection: replace the pairwise sentence with: for options that combine (role, state, setting) cover every pair of values; say that combinations of three or more stay unchecked; for the factors marked risky raise the strength (triples and up), not "the full product" unless it is small.
- B7 (item 15), levels and automate: the lowest rung is the lowest that sees the behaviour through a stable interface, never one tied to the code's inner structure. Fit "Check at the lowest rung where the behaviour shows" (levels) and "(1) a unit or API-level test, if it can observe the behaviour" (automate).

## Batch C: test-code.md, stand.md, red-analysis.md

- C1 (item 16), test-code and stand: a check that fails and then passes on a rerun is flaky: report both outcomes with their evidence, never a pass. A rerun after a visible stand obstacle was found and cleared is not this case (stand keeps its own rule for it).
- C2 (item 17, owner: repeated runs only for a suspected flaky test), red-analysis: replace "rerun the one failing test in isolation at least three times" with: rerun a suspected flaky test both alone and in its original suite order; a red only in order points to state shared between tests. Only a suspected test is rerun; a test with no sign of flakiness is never run several times in a row.
- C3 (item 18), test-code: an expected value that depends on the current date or time, the time zone, the locale or randomness uses the project's clock or seed hook, or is computed from the same input the product used; never a literal that holds only on the day it was written.
- C4 (item 19), test-code: each value an assertion depends on is set or named in the test itself; builders and fixtures supply only what no assertion reads.
- C5 (item 20), test-code, mocks: assert the returned value or the changed state. Assert a call when the call is the requirement (a message sent, a cache hit), or, as weaker proof said as such, when neither the real collaborator nor a fake can be used. Use the real collaborator or a fake before a stub or mock.
- C6 (item 21), test-code: replace "Find an element by what it is (role, label, test id), never by position, styling or its text." with: find an element by what a person perceives: its role with its name, then its label, then its visible text; use a test id where those cannot single it out, the text changes, or the project keeps test ids as its contract; never by position, styling or DOM path.
- C7 (item 33), stand: on a red, keep the product's own error output (the error text, a stack trace; a request id and the matching server log lines where the product gives them) beside the screenshot, captured before cleanup.
- C8 (item 39), red-analysis, root cause: a red may have more than one cause (a weak test and a real defect at once); ruling one in does not rule the other out: name each that holds.

## Batch E: bug.md

- E1 (item 32): every bug names the build or version and the stand it was seen on; without them, "build: unknown" and why.
- E2 (item 33): when the product showed its own error (error text, stack trace, request id, server log line), the bug quotes it with the evidence.
- E3 (item 34), verify a filed bug's fix: when the original failure was intermittent, confirm the fix only after a series of green runs long enough for the observed failure rate (a bug failing one run in four passes three runs in four unfixed); state the count.
- E4 (item 36), steps and evidence: shrink the failing input the same way as the steps (a large payload, a file): drop parts while the failure holds, and keep the smallest input that still fails.
- E5 (item 40): the title is the symptom and where it shows; no blame and no guess at who erred.
- E6 (item 41): replace the default severity words with: blocker -- further work or testing is blocked; critical -- a crash, data or money lost, or access lost; major -- a main function lost or a flow blocked with no workaround; minor -- a loss with an easy workaround, or cosmetic. The project's own scale still replaces them.
- E7 (item 42, owner: all reproduction paths in the merged bug): different failures are different bugs until one cause is confirmed; a merged bug lists every manifestation and every reproduction path found (several field values, several step sequences that show the same cause), so a fix of one never closes the rest unseen. Rewrite the reason "Three bugs would be fixed once and leave two open." to match.

## Batch D: deep-look.md, manual-pass.md (owner's words W-503PKP and W-504PKP)

- D1 (item 2), deep-look: replace "The oracle is a requirement, quoted." with: the oracle is a requirement or another named source (the product elsewhere, an earlier version, its docs, a standard; the requirements page says where to look), quoted. Keep the rest of that bullet.
- D2 (item 22, W-504PKP item 4), deep-look Craft: before the look, write its mission in one sentence: what you explore and what you want to find out. Besides the mission, a usage scenario may lead the look: a long route a person takes through several features, crossing their seams, where state built in one feature meets another. Invent the scenarios from this product's features; the examples are a start, never a list. Examples section gains the scenarios: a first visit; a forgetful person (forgot the password, forgot the email, forgot they changed the password); does something, changes the settings, goes on with something else; as a guest adds to the cart and marks items as interesting, only then registers, changes the settings and goes on buying and adding to the cart. Each example says what must hold (nothing built earlier is lost, doubled or shown under the old settings).
- D3 (item 23), manual-pass Craft: before you hand a breach on, cut its steps to the fewest that still show it, repeat it once from a clean start, and say the worst effect on a person you saw. Deep-look gains one clause pointing to this rule (one home: manual-pass).
- D4 (item 26), deep-look, where bugs hide: follow a value you entered to the places that later show or use it (a list, an export, a message, another role's view) and compare.
- D5 (item 27 and the owner's general rule), manual-pass: widen the first sentence of the perception bullet to every part of the product meant for people (a screen, a message, an email, a document, a notification): it is checked as a person perceives it. Deep-look: bring up each error message the requirements name (never every message the world could produce) and read it as a person would, by the manual-pass rule.
- D6 (item 30), manual-pass Outcome: the pass ends with what slowed or blocked the testing (the stand, the data, the tools) and what was left unwalked. Deep-look Outcome: the same for the look, pointing to the manual-pass sentence.
- D7 (item 31), the boundary bullet, on both deep-look and manual-pass (the same bullet stands on both pages): replace with: boundary values come from the field's ordered range in the requirements: one value inside, one at the limit, one beyond. Empty, long, pasted, zero and negative values are other classes: take those that fit the field's type. Where the requirements give no limit, ask, and try the values the field's type suggests. Keep the bullet's last sentence (a silent clamp and a refusal in words are different behaviours ...). Keep the bullet once per page as it is now; if the critic of this batch finds it should have one home, that is its finding.
- D7 amended by the Lead after the builder's check: the boundary bullet stands on deep-look only; manual-pass has none and gains none. D2: the scenarios stand in Examples, after the four ways to break a flow (the builder's report said Craft; corrected by critic t-10110PKP F7); the rule (mission, a scenario may lead) is in Craft. Batch D fix round: critic F1-F6 applied in attempt 2; F2 is the check-selection sibling of D7.

### Batch D re-spec after two spec rejects (t-10109PKP attempt 3)
Source: re-review forge/specs/reviews/20261211-practice-batch-D-rereview.md. Class: a sentence that names the requirements as the only source of an expectation, where the oracle is the requirements or another named source. Each replacement is verbatim from the re-review:
- S1 questions.md: the clause "what a requirement means when the requirements are silent or contradict each other or the code" -> the re-review's S1 text.
- S2 exploration.md: the second sentence after the oracle line -> the S2 text.
- S3 exploration.md: the last clause of the Good row -> the S3 text.
- S4 red-analysis.md: the sentence "Then say which it is: ... never a bug." -> the S4 text; the next sentence stays.
- S5 manual-pass.md: "Where the requirements are silent, record the question and go on." -> the S5 text.
- S6 manual-pass.md (class analog, the Lead widens the round): "is confirmed by holding the requirement it breaks," -> "is confirmed by holding the requirement or other named source it breaks, quoted,".
- S7 bug.md Outcome (class analog): "it names the requirement it breaks" -> "it names the expectation it breaks and its source".
Close: witness H, G and D PASS and 0 hits of "requirements are silent" over factory/craft.
