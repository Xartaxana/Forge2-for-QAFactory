# Review: craft practice batch D (t-10110PKP)

Reviewed: w/t-10109PKP at 2bed4f1 (worktree /home/user/wt/t-10109PKP), diff 58c368c..2bed4f1; spec forge/specs/20261211-craft-practice-edits.md batch D plus the Lead's amendment line (main de44754).

overall: blocker -- 2 blocking findings (F1, F2), 6 non-blocking (F3-F8); failure_class: spec (F1 comes from D1's own "Keep the rest of that bullet"; F2 is a sibling the spec did not list). The builder did D as written and named F2's page himself.

## Verdict lines

- D1: blocker -- oracle sentence replaced as written; the kept second sentence of the same bullet ("Where the requirements are silent ...") now skips the named sources D1 adds (F1); the clamp sentence of the boundary bullet has the same narrow word (F4)
- D2: fit_with_fixes -- mission and scenario rule in Craft, the four scenarios in Examples; one shared "what must hold" line instead of one per example, and the owner's "or" became "and" (F3)
- D3: fit_with_fixes -- bullet on manual-pass and a pointer on deep-look; the "fewest steps" part already has a home on bug.md (F5); the deep-look pointer names two of the three parts (F6)
- D4: fit -- in deep-look "Where bugs hide", as written
- D5: fit -- manual-pass perception bullet's first sentence widened as written; deep-look error-message bullet as written, pointing to manual-pass
- D6: fit -- both Outcomes; deep-look restates the subject in one clause and points to manual-pass, the examples (stand, data, tools) live once, on manual-pass
- D7: fit -- deep-look bullet replaced as written, last sentence kept; manual-pass had no boundary bullet on base 58c368c and gains none (amendment). One home: no finding -- requirements.md (Techniques, Boundary values: a question), check-selection.md (Boundary value analysis: the plan) and deep-look (the live probe) are three stage forms of one consistent core (inside / at / beyond an edge of an ordered range); the inconsistent sibling is the class list, F2
- owner W-503PKP item 27, part 1 (critic's rendering: "only the messages the requirements name, not every one possible in the world"): fit -- "each error message the requirements name (never every message the world could produce)"
- owner W-503PKP item 27, part 2 ("look as a person" is a general rule for the parts of the application meant for interaction with people): fit -- manual-pass "Every part of the product meant for people (...) is checked as a person perceives it"; one home there, reached by check-selection.md ("What a person must read is judged on the manual-pass page") and deep-look's error-message bullet
- owner W-503PKP item 22 (besides the mission, a "scenario" of how I use the product: "first visit", "forgetful": forgot password, email, that they changed the password, etc.): fit -- "Besides the mission, a usage scenario may lead the look"; examples verbatim in meaning; "etc." carried by "a start, not a list"
- owner W-504PKP item 4 (any long scenarios through the seams of several features; did something, changed settings, went on; did things on the site, cart, marked as interesting, only then registered, changed settings, went on buying or adding to the cart): fit_with_fixes -- "any" carried by "Invent the scenarios from this product's features"; "buying or adding" written "buying and adding" (F3)
- place of the scenarios: fit -- they stand in Examples (deep-look.md, the block after "Four ways to break a flow", under the Examples heading), not in Craft as the builder's report and the amendment line say (F7). Examples is the right place: the rule (mission, a scenario may lead, invent from the product) is in Craft, the instances in Examples -- the page's own pattern for the ways to break a flow, and W-498PKP
- one road: fit -- text only; no language, project or case reaches a shared mechanism
- factory node: fit_with_fixes -- report gives `project differs:`; `free agent: n/a` is not an answer (F8). Critic's answer: project differs -- the mission sentence and the Outcome's end lines are defaults, a project's own charter or report form wins by factory/RULES.md (Every form of the factory is a default); free agent -- no, a free agent with the same tools does not do better without a mission and the seam routes
- variety: fit -- on an unknown limit the page asks and goes on ("ask, and try the values the field's type suggests"); no block, no silent default
- duplication and consistency: blocker -- F1, F2 (contradictions D makes); F5 (second home). Grepped: oracle/silent words, boundary/class lists, fewest/clean start/worst/impact, slowed/blocked/unwalked/could not reach, mission/scenario, as a person, over factory/craft
- code quality: none found: no code in the diff
- tests: fit -- witness reran PASS; it checks key phrases present and old sentences gone, so it cannot show F1-F3 (wording contradictions are this review's layer)
- class completeness: walked the 14 pages on the axes oracle source, boundary values and input classes, cut/repeat/impact of a breach, end-of-pass gaps, perception, scenarios and mission; leftovers are F2 (check-selection.md, executor: lead, outside batch D owns) and F4
- probe: none -- docs-only gate, craft page wording, no behaviour to mutate

## Findings

F1 (blocks) deep-look.md:12 -- D1 made the oracle "a requirement or another named source", but the kept clause reads "Where the requirements are silent, the 'what must hold' of the closest example tells you what to expect, and the silence is a question". Input: story silent, the product's docs say "more than 4 seats is refused with a message", the page clamps to 4. First sentence: docs quoted, a breach. Second: requirements silent, ask. Same class as the previous review's F5 (questions.md, already fixed to "requirements and the other named sources"). Replace the second sentence with:
"Where the requirements and those sources are silent, the "what must hold" of the closest example tells you what to expect, and the silence is a question for the person."

F2 (blocks, same round, executor: lead -- outside batch D owns) check-selection.md:63 -- "Edges of input: empty, one character, the maximum, one past it, spaces only, a value with a separator, a pasted value, a multi-digit value typed one key at a time." under "look for each while planning" is the fixed per-field set item 31 removed from deep-look. After D7, deep-look says "take those that fit the field's type". Input: a date picker. The plan owes spaces only and a separator value; the deep look skips them. Replace with:
"- Edges of input: the field's limits (the maximum, one past it) and the classes that fit its type: empty, one character, spaces only, a value with a separator, a pasted value, a multi-digit value typed one key at a time."

F3 (not blocking) deep-look.md:58-62 -- the spec asks "Each example says what must hold". The page has one shared line, and "shown under the old settings" means nothing for a first visit or a forgotten password. W-504PKP says "buying or adding". Replace lines 58-62 with:
"Usage scenarios, each a long route across features with what must hold (a start, not a list):
- A first visit: find the way to a first done thing and sign up on the way. Nothing chosen before the sign-up is lost or doubled.
- A forgetful person: forgot the password, forgot the email, forgot they changed the password. Each way back works and says in words what happened, and nothing the account held is lost.
- Does something, changes the settings, goes on with something else. What was done before the change is neither lost nor doubled, and what follows is shown under the new settings.
- As a guest adds to the cart and marks items as interesting, only then registers, changes the settings and goes on buying or adding to the cart. Every cart item and every mark survive the registration, none doubled, all shown under the new settings."

F4 (not blocking; D7 said keep it, so failure_class spec) deep-look.md:14 -- "the requirement decides, never what the code happens to do" is narrower than D1's oracle. Replace with "the oracle decides, never what the code happens to do".

F5 (not blocking; spec said "one home: manual-pass" without seeing bug.md) manual-pass.md:25 -- bug.md:31 already says "Keep the fewest steps that still show it" (proposal item 23: "partly already on the bug page"). Replace with:
"- Before you hand a breach on, while the stand is at hand, cut its steps as the bug page says (the fewest that still show it), repeat it once from a clean start, and say the worst effect on a person you saw."

F6 (not blocking) deep-look.md:38 -- "cut and repeat it by the manual-pass rule" drops the worst effect. Replace the last sentence with: "Before you hand a breach on, cut it, repeat it and say its worst effect, by the manual-pass rule."

F7 (not blocking; record only) builder's report, D2 note: "placed in Craft" is false. The block follows "Four ways to break a flow" under the Examples heading. The spec's amendment line repeats this ("D2: the builder placed the scenarios in Craft"). Proposal for the Lead: correct that line to Examples. The report's `similar:` line is also false. `grep -ri "clean start|fewest" factory/craft` is basic grep with a literal `|`, which gives 0 hits. With -E the same search hits manual-pass (positive control) and bug.md:31. That is where F5 comes from.

F8 (not blocking) report's factory node line: `free agent: n/a, wording only` does not answer factory/RULES.md (Every factory node). Use the critic's answer above.

## Seam and class notes

- manual-pass "Never send the same steps again unchanged ... a second stop on that step is a result, not a reason to retry" vs D3 "repeat it once from a clean start": no contradiction. The first is about the verdict of a stopped step. D3 confirms a breach already found, with cut steps from a new start. A repeat that fails becomes "not repeatable: <why>" (manual-pass breach bullet, exploration).
- deep-look "Each request the flow makes can fail: what does the person see?" vs D5 "never every message the world could produce": no contradiction. The owner limited the hunt for messages, not the failure technique, and a message met on the way falls under the general manual-pass rule.
- deep-look Examples "try 0 and -1" on the quantity field 12: those values fit that field's type, and the block says "a start, not a list". No contradiction with D7.
- requirements.md "Boundaries nobody wrote: empty, ... zero, negative, duplicate, twice, another order" and check-selection.md "A boundary the text is silent on (empty, maximum, the second time)": "boundary" means an edge case there (twice, another order). They are prompts read against the story, not a value set per field. No contradiction, no fix.
- exploration "say what was tried (each look made, and what you could not reach)" is the narrower first-look form of D6. It agrees with D6, and no pointer is owed.
- Mission placed on deep-look only (recon t-10102PKP F3 offered exploration too): exploration is "wide and shallow ... one short path per requirement" and sends techniques to deep-look, so long seam routes belong on deep-look.
- Seams: both pages were touched additively. Two sentences were replaced in place, nothing was reordered, files are LF as on base.

## Spot-checks

- Witness on the worktree, D: `PASS` (exit 0); keys witness.py:22-25 (after the amendment, "ordered range" is on deep-look only).
- Base manual-pass has no boundary bullet: the boundary/class grep over factory/craft hits no manual-pass Craft line (positive control: deep-look.md:14).
- Scenarios' place, by Read: Examples heading deep-look.md:43, "Four ways" :52, scenarios :58-62.
- bug.md:31 "Keep the fewest steps": grep -riE "clean start|fewest" gives 2 hits. The builder's grep without -E gives 0.
- questions.md:44 already reads "requirements and the other named sources" (the F1 form).
- W-503PKP, W-504PKP read in forge/owner-words.yaml. Worktree git status --porcelain: empty.

## Trail

- Read: spec batch D plus main's amendment (de44754); diff 58c368c..2bed4f1; deep-look.md and manual-pass.md whole; check-selection.md Techniques and Where bugs hide; requirements.md Where bugs hide and Techniques; exploration.md; proposals items 2, 22, 23, 26, 27, 30, 31; recon t-10102PKP F1-F7; factory/RULES.md Universality; previous review's verdict lines and F5.
- Greps over factory/craft: the axes in the class completeness line. Ran: the witness and a CR count on both pages and on base (0 each).
