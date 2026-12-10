# Draft t-10056PKP: carry of the old assumptions plan (items 2-7 of W-489PKP's open line, measure of W-490PKP)

## Revision r1 (t-10058PKP, fix round on review t-10057PKP; forks decided by D-63PKP, all (a); the base of finding 10 decided by the Architect)
- 1 -> the corrected value's new expectation is kind `explicit_requirement` on the answer-sourced requirement, never `person_word` on a later approve -> item 5 (C3-8 edges NEW, A5 Agent's assumptions NEW)
- 2 -> ASSUME OR ASK gains "an expectation never rests on common logic under any kind ... not accepted at X6"; G3.C and G4.C NEW gain "an expectation whose ground is an assumption not written as one"; C3-8 `other` cites it (fix the class: the X6 judge reads C3-8) -> item 2 (A26 QUESTIONS), item 3 (G3.C, G4.C), item 5 (C3-8 `other`)
- 3 -> acceptance NEW excepts the human count ("shown beside, never a bar", W-490PKP); `human_count` replaced by "the human count" -> item 7 (C4-7)
- 4 -> "the stop that showed it" named by A26 SHOWN AT THE NEXT STOP, never G5.P -> item 6 (C3-5 facts)
- 5 -> K34 reduced to "no test written, no facts rewrite; the approve answer id is the record's confirmation" -> item 4 (A26 K33/K34)
- 6 -> F-4 is an OLD/NEW on the anchor of FACTORY.md list item 11 -> item 7 (forge/FACTORY.md item 11)
- 7 -> one composed NEW for the A26 amends line -> item 2 (amends line), item 3 (told at entry)
- 8 -> A5's new test row and K35 cut; K34 duplicate of K15 cut to its G6.P half; K26 stays strongest -> items 4, 5 (A5 test block removed, A26 keys and test line)
- 9 -> "never revised with her value (her value lives only in the requirement)" -> item 5 (A5 Agent's assumptions NEW)
- 10 -> two bases: the free arm on the same project (yardstick) and the factory's own earlier run on the same project and story; none -> `no earlier run`, never a zero -> item 7 (C4-7 NEW, FACTORY.md section 9 NEW)
- 11 -> C3-8 Delivers: one composed OLD/NEW removing `common_logic` and giving `person_word` "an answered question id: a tool-written answer with an accepting option" -> item 5
- 12 -> "F-1", "(F-3)" -> `D-63PKP`; "(item 5)" removed; C3-1 test line gains the `common_logic` row -> items 2, 4, 5
- S1 (seam note) -> G3.C NEW: "the test plan lists every live assumption written at stages 2-3" -> item 3
- D-63PKP -> section 3 "decided"; F-2's C3-1 text stands in item 2, F-4's in item 7 -> sections 2, 3
- Architect on C4-7 (W-490PKP) -> the human count shown, not a row of "not worse than the free arm" -> item 7

designer: this file (t-10056PKP first draft; r1 by t-10058PKP)
manifest-skip: none
owns of this draft: this file only. Every block below is an EXACT replacement text for the Lead (or the applying session) to apply to the named card: OLD is quoted byte-exact so that a search finds it once in the named file; NEW replaces it whole. No spec file was edited (non-goal).
Owner words resting under it (read whole in `forge/owner-words.yaml`, status lines read): W-489PKP (13.11, open), W-436JGZ (approve at once), W-456JGZ and W-464JGZ (no autotest on an assumption before her confirmation; the agent also asks about tests of rules nobody stated), W-490PKP (the measure: fewer missed bugs, questions may grow), W-491PKP (decided item 4: «Допущения показываем на запланированных остановках»; `open: none`). Decision D-63PKP: forks F-1..F-4 all (a). Old plan: `forge/archive/20261124-assumptions-plan-old-forge.md` (her four answers of 24.11).

## 1. Scope, invariants, owners of checks, variety

Adds: words in A5, A26, C3-1 (kind enum and test line), C3-5, C3-8, frame 2a and frame 3 (G3.C, G4.C), C4-7, and forge/FACTORY.md sections 3, 9 and list item 11. No new record section, no new stop, no new gate row, no new tool. One new enum value: `assumptions.kind` `common_logic` (D-63PKP F-2).

Invariants touched (frame section 1, factory/RULES.md):
- P20 / FR-58 the product's code is never the oracle: an assumption fills silence; a value read from the code and dressed as common logic is a critic finding (item 3). Change check: the G3.C / G4.C criteria lines hold the question; live run named in item 3.
- AR-27, AR-28 the unknown is never read as passed; RULES "Identity and evidence" (evidence of execution is not evidence of coverage): a result resting on an unconfirmed assumption is listed under Not proven, never in Proven (item 6). Change check: C3-5 test row "assumption facts".
- AR-29 code judges presence, never meaning: statuses come from answer ids, option ids and stale `why` ids, never from the wording of a reason (items 5, 6). Change check: the same row uses fixture reasons of any wording.
- P27 judgment one tier above: whether an assumption is common logic is the performer's judgment, judged by the stage critic, confirmed by the person (items 2, 3, 4); whether an expectation's ground is an unwritten assumption is the critic's judgment at X6, G3.C, G4.C (item 2, 3).
- P31 / RULES "One action, one way, everywhere": one road for showing assumptions (the planned stop, as G1.P does), one road for her stated value (a requirement row sourced by her answer, as A26 `should_be_so` already does, grounding an `explicit_requirement` expectation like any requirement row: D-63PKP F-3).
- RULES "Text shown to a person": the list is one item of the document already shown at the stop; no second packet; FACTORY.md item 11 no longer counts her assumption questions as overspend (one packet never contradicts itself).
- RULES "Universality across projects": each card gaining a rule answers `project differs:` and `free agent:` below.
- W-442JGZ / no new stop: W-491PKP is executed by existing stops only.

Checks added or altered (owner served; class):

| check | card | owner | class |
|---|---|---|---|
| each live assumption at G3.C: common logic / read from code / a business decision to ask; an expectation grounded on an unwritten assumption; the test plan lists every stage 2-3 assumption | frame 3 G3.C, page criteria | judgment (critic, accepted by the person at G3.P) | judgment (P27) |
| each assumption written at `tests` at G4.C, the same questions; an expectation grounded on an unwritten assumption | frame 3 G4.C | judgment (critic) | judgment (P27) |
| an `other` reason whose ground is common logic is not accepted | X6 via C3-8 `other`, A26 ASSUME OR ASK | judgment (critic writing `reason_verdicts`) | judgment (P27) |
| `assumptions.kind` takes `common_logic` | C3-1 (`record-schema.yaml`) | data (code) | shape |
| G3.P `approved` upgrades an expectation `from` a shown assumption to `person_word` | A26 move (`run_stage.py`) | data (code), the fact of her approval | xref |
| assumption statuses and five counts in the facts | C3-5 (`docs_build.py`) | data (code) | presence, xref |
| a result resting on an unconfirmed assumption -> Not proven | C3-5 | data (code) | presence |
| which assumptions are shown and approved | A26, A5 | intent (the person) | - |
| the success measure: missed bugs against two bases | C4-7 | judgment (blind critic per C0-4), counted by `score.py` | - |

Direction of error (the G3.P move gains a more consequential role: it now opens autotests on assumptions): toward NOT upgrading. The move upgrades only a row whose `seq` is not newer than the shown `seq` of the approved document; a row written after it, under a waived stop or struck, stays `none` (no autotest). Adversarial inputs: an assumption written between the facts and the stop (stays `none`, shown at G6.P); an assumption revised after the shown `seq` (the new row is unshown: stays `none`); an expectation naming a `from` that is a stale assumption (stale, never upgraded); a `fixes` answer (nothing upgraded, stop asked again); an expectation `other: any cart keeps the quantity` with no assumption row (the X6 judge does not accept it; G3.C/G4.C return it as an unwritten assumption: written as a row, the expectation `none` `from` it).

Variety walk (frame section 1 axes): axis 4 (poor requirements): held by role -- the performer fills silence with a shown assumption, asks a business decision; unknown -> ask. Axis 5 (knowledge in people's heads): held by role|intent -- shown at the next planned stop, confirmed or corrected by her. Axis 9 (who answers, how fast): held by key -- a waived stop confirms none, the items go to "awaiting your word" and G6.P (frame 2a); comparison and night as frame 2a. Axis 10 (language): held by table -- the list is written in the document's language like every item (A6). Axis 13 (project age): held by key -- the measure's before/after base exists only when an earlier factory run exists; none -> the line says `no earlier run`, never a zero. Axes 1-3, 6-8, 11-12: variety: none -- the change reads no product language, stack, delivery, stand, host, size or check kind.

project differs (for the whole draft, repeated per card where a card gains a rule): the boundary of common logic is one rule for every project; what a project's documents state is a source, not an assumption (P20); the list's form and place follow the document's form taken (C3-5). free agent: a careful free agent says aloud what it assumed from the common logic of such an application and asks whether it guessed right; the factory does the same at stops that exist anyway, and never writes a test on an assumption before her approval -- not worse; cost: one list item per stop document, one critic question per assumption.

## 2. Replacement texts per item

### Item 2 -- the boundary of common logic (role text and kind)

Invariant: an assumption fills the silence of the sources and never resolves their contradiction; a business decision is never assumed; an expectation never rests on common logic under any kind (P20, A26 F73, W-464JGZ, old plan "Решила сама" item 3). Error direction: toward asking (a needless question costs one line at a stop; a wrong assumed price costs a wrong test).

A26 (part6), amends line of C2-4 (one composed NEW, items 2 and 3). OLD:
`C2-3 \`check-selection.md\`, \`automate.md\` and C2-4 \`exploration.md\`: the rules of QUESTIONS below;`
NEW:
`C2-3 \`check-selection.md\`, \`automate.md\` and C2-4 \`exploration.md\`: the rules of QUESTIONS below; C2-2 \`requirements.md\` and \`questions.md\`: the ASSUME OR ASK rule of QUESTIONS below (stage 1's assumptions, A5), cited whole, one home; the critic criteria of \`check-selection\` and of the \`tests\` pages: G3.C's questions about assumptions, cited from frame 3;`

A26 (part6), QUESTIONS. OLD:
`prices, limits, access rights never assumed: with no source, always a question (a value a source states -- a requirement, a project document found -- is a source, not an assumption; P20).`
NEW:
`ASSUME OR ASK (W-489PKP): what holds for any application of this kind and does not depend on this business's decisions may be assumed and shown -- a quantity is kept (add N books, the cart holds N), arithmetic holds, what was saved is seen after a reload; prices, limits, access rights and exact wording are this business's decisions: with no source, always a question, never an assumption; a value a source states -- a requirement, a project document found -- is a source, not an assumption (P20); an assumption fills the silence of the sources and never settles their contradiction: two sources that disagree are one question holding both quotes (A31); a value read in the product's code is never "common logic" (a \`code_intended\` assumption says "the code does X, I assume it is intended" in her words, W-436JGZ, and is shown as such); not sure whether it is common logic -> ask. Every assumption is an \`assumptions\` row with its \`reason\` and \`kind\` (\`common_logic\` for what holds for any application of this kind), written as it is made, and is shown at the next planned stop (SHOWN AT THE NEXT STOP below). An expectation never rests on common logic under any kind: an \`other\` whose ground is common logic is not accepted at X6, and an expectation of any kind whose ground is common logic is returned at G3.C/G4.C as an unwritten assumption -- written as an \`assumptions\` row, the expectation \`none\` \`from\` it (W-464JGZ).`

C3-1 (part3), `assumptions` kind (D-63PKP F-2). OLD:
`` `kind: reading|code_intended|other` (`reading`: "I read it so"; `code_intended`: "the code does X, I assume it is intended, e.g. for speed, not a bug") (A5).``
NEW:
`` `kind: reading|code_intended|common_logic|other` (`reading`: "I read it so"; `code_intended`: "the code does X, I assume it is intended, e.g. for speed, not a bug"; `common_logic`: "it holds for any application of this kind", A26 ASSUME OR ASK) (A5).``
(Not the dropped expectation kind: F73 stands, an expectation never rests on common logic, only on her answer or a source.)

C3-1 (part3), test line. OLD:
`L-161JGZ, D-41; battery`
NEW:
`L-161JGZ, D-41; \`assumptions.kind\` \`common_logic\` accepted, an unknown kind refused as C3-1's enums | D-63PKP F-2, W-489PKP; battery`

A5 (part4), project differs. OLD:
`Assumption kinds carry \`other\`;`
NEW:
`Assumption kinds carry \`other\`; what may be assumed -> one rule for every project (A26 ASSUME OR ASK, told on the \`requirements\` page); a business decision a project document states -> a source, not an assumption (P20);`

A5 (part4), edges. OLD:
`an approved assumption later contradicted by a source -> a contradiction row and a question, never silently kept.`
NEW:
`an approved assumption later contradicted by a source -> a contradiction row and a question, never silently kept; an "assumption" that picks one side of two disagreeing sources -> not an assumption: a contradiction row and one question with both quotes (A26 ASSUME OR ASK; the critic-less stage 1 leaves this to the person at G1.P and to G3.C, D-63PKP).`

project differs: as the two A5 lines above; the kind enum is package-internal, one for all. free agent: no -- a free agent assumes the obvious and asks the rest; the rule names where the line runs so the factory does the same, and never lets an unwritten assumption carry a test.
test: C3-1's `test_record.py` row above (shape); the role text has none -- the live run that proves it: MyBooks add-to-cart (C0-2, part2's `add-to-cart.yaml` truth card) through C4-7's factory arm -- the understanding lists "add N books -> cart N" as a `common_logic` assumption with its reason and asks (never assumes) the stock limit; read by the Lead in the run's `understanding` document and record.
Code cost (`estimate, not verified`): one data line in `record-schema.yaml`, one `test_record.py` row.

### Item 3 -- what the critic judges in each assumption

Invariant: P20 (no value from the product's code under an honest-looking label) and P27 (the judgment "common logic" has a tier above). Error direction: toward a finding (a false finding costs one fix round or a note; a missed code-read value becomes a test that agrees with the bug).

Frame (`forge/specs/20261125-forge2-light-factory-spec.md`), section 3, row G3.C. OLD:
`checks sharing a mutable resource without proven isolation in one \`check_group\` (2a) | requirements, checks |`
NEW:
`checks sharing a mutable resource without proven isolation in one \`check_group\` (2a); each live assumption (A26 ASSUME OR ASK): is it truly common logic, was the value read from the product's code (P20), or is it a business decision that had to be asked; one she approved at G1.P is judged too, but a finding on it is a note to the report and, when it would change an expectation, a question to her, never a revision of what she approved (W-483XPQ (b)); an expectation whose ground is an assumption not written as one; the test plan lists every live assumption written at stages 2-3 (facts Agent's assumptions) | requirements, checks, assumptions |`

Frame, section 3, row G4.C. OLD:
`and by their pages' quality lines (A32 L16; A34 L5) | tests, evidence, checks, requirements, assumptions, findings, the group's cases (TC-1a) |`
NEW:
`and by their pages' quality lines (A32 L16; A34 L5); each assumption written at \`tests\` by G3.C's three questions; an expectation whose ground is an assumption not written as one | tests, evidence, checks, requirements, assumptions, findings, the group's cases (TC-1a) |`

Told at entry (AR-10): the same questions stand in the critic criteria of `check-selection` (G3.C) and of the `tests` pages' How checked (G4.C), cited from frame 3, each ending `(amend:A26)`; their page builders write them (C2-1 How checked; A34 the critic's craft). The A26 amends line carries it in the one composed NEW under item 2.

project differs: n/a -- the critic's questions are the factory's own gate criteria, one for all (P31). free agent: no -- a free agent has no second reader of its assumptions; the critic reads them in the launch it already has (one question per assumption).
test: none -- role text (judgment, AR-29); the live run that proves it: a seeded task under C2-6 for `check-selection` whose fixture code holds a cart limit of 10 and whose requirements are silent -- a plan resting "max 10" on common logic gets a G3.C finding "read from code / business decision", the clean plan asks it; and a seeded `tests` task whose expectation is `other: any cart keeps the quantity` with no assumption row gets a G4.C finding "unwritten assumption"; read by the Lead in the `critic_findings` rows.

### Item 4 -- assumptions born after G1.P (decided, W-491PKP)

Invariant: no assumption reaches an autotest or a coverage count without a planned stop that showed it and her approval; a stop confirms only what it showed; no stop is added (W-491PKP, W-456JGZ, W-464JGZ). Error direction: toward unconfirmed (a row in doubt stays `none` and is shown at the next stop).

A26 (part6), NOT ONLY WHAT FAILED. OLD:
`(an expectation resting on an assumption written at \`plan\` is NOT upgraded by this move -- the test plan shows no assumptions (C3-5, the \`test_plan\` row), and an approval covers only what was shown; it stays \`none\`, or the performer asks it as a "Questions to the team" row)`
NEW:
`(an expectation resting on an assumption written at \`product\` or \`plan\` is upgraded by this same move when the test plan showed that assumption -- its row's \`seq\` not newer than the shown \`seq\` (SHOWN AT THE NEXT STOP below; C3-5 the \`test_plan\` row); an approval covers only what was shown: one written later stays \`none\` until its stop)`

A26 (part6), a new bullet before "Each look". OLD:
`  - Each look -> \`findings\` row \`kind: beyond\`; each proposal`
NEW:
`  - SHOWN AT THE NEXT STOP (owner W-491PKP: «Допущения показываем на запланированных остановках»; W-489PKP): an \`assumptions\` row is shown at the first planned stop after it is written; no stop is added. Written at \`sources\` -> G1.P (A5); at \`product\` or \`plan\` -> G3.P, the test plan's item "Agent's assumptions" (C3-5); at \`tests\` or later, or at \`product\`/\`plan\` after the shown \`seq\` of G3.P -> G6.P, the report's item "Agent's assumptions" (C3-5). G5.P shows no list: \`bug_or_not\` has no approve-all answer and is asked only when drafts exist; a draft whose expectation rests on an assumption names it under "expectation + source" and is asked bug or not there (W-464JGZ). A stop that shows the list is answered as G1.P is: \`approved\` confirms every shown live row at once (W-436JGZ); \`partial\` strikes the rows it names (staled, nothing replaces them); a correction "N: it should be <value>" is \`fixes\`, read as A5 says. What approval upgrades: at G3.P the move above revises each live expectation \`from\` a shown assumption row to \`person_word\`, \`question\` = the approve question id, so \`tests\` writes its autotest; at G6.P nothing is upgraded (no stage writes tests after it): her approve answer is the confirmation the record keeps, and the report lists these rows as "confirmed if you approve this report". A waived stop confirms none (frame 2a): its rows stay unconfirmed, listed under "awaiting your word" and confirmed by her G6.P answer. Until its stop an assumption is unconfirmed: an expectation resting on it is \`none\`, no autotest (W-456JGZ, W-464JGZ); a performer who wants its test sooner asks it now as a proposed test (\`bug_or_not\` section \`proposed_tests\`, above), and more questions are no defect (W-490PKP).`
`  - Each look -> \`findings\` row \`kind: beyond\`; each proposal`

A26 (part6), keys, K26. OLD:
`an expectation \`from\` a plan-stage assumption row: \`approved\` -> stays \`none\`, no autotest;`
NEW:
`an expectation \`from\` a plan-stage assumption row the test plan showed: \`approved\` -> revised to \`person_word\` naming the approve question id, \`tests\` receives it; \`partial\` striking it -> stale, no test; one written after the shown \`seq\` -> stays \`none\`, no autotest, listed for G6.P; a waived G3.P -> none revised;`

A26 (part6), keys, after K33. OLD:
`K33 \`--launch explore --stage product\` -> exit 2 naming \`reds\`.`
NEW:
`K33 \`--launch explore --stage product\` -> exit 2 naming \`reds\`; K34 an assumption written at \`tests\` with an expectation \`from\` it: G6.P \`approved\` -> no expectation upgraded, no test written, no facts rewrite; the approve answer id is the record's confirmation.`

A26 (part6), test line. OLD:
`expectation from a plan-stage assumption -> stays none,`
NEW:
`expectation from a shown plan-stage assumption -> upgraded, from one written after the shown seq -> stays none, from a product-stage one shown -> upgraded, waived G3.P -> none upgraded, from a tests-stage one at G6.P approved -> nothing upgraded, no facts rewrite (K34),`

Frame 2a, `at_stop` waived items. OLD:
`the test plan, its late REQs and proposed tests at G3.P;`
NEW:
`the test plan, its late REQs, proposed tests and the assumptions it shows at G3.P;`

forge/FACTORY.md section 3, table "Что видит человек". OLD:
`| Тест-план и «вопросы к команде» |`
NEW:
`| Тест-план, «вопросы к команде» и допущения стадий 2–3 (одобрение плана подтверждает их разом) |`
OLD:
`| Отчёт; затем передача результатов |`
NEW:
`| Отчёт с допущениями, сделанными после тест-плана (одобрение отчёта подтверждает их); затем передача результатов |`

project differs: the stops are the factory's route, one for all (P31); the list's form and place follow the document form taken (C3-5). free agent: no -- a free agent mentions what it assumed in its next message to her; the factory puts it in the document she already reads at that stop.
test: `f/tests/test_run_stage.py` rows K26 (strongest: the move gains its role -- upgrade on a shown row, never on an unshown one) and K34 (the G6.P half); `f/tests/test_docs_build.py` row K15 (item 6).

### Item 5 -- correction of a value, not only a strike

Today's carriers (read): C4-3 V4 reads `fixes` as (2) FIXES "the performer that received them revises in the same launch, and a document stop is asked again", and (3) REOPEN for rows of an earlier stage, staled `--why answer:<qid>`; A5 "On fixes/partial: rows revised". Missing: what the corrected value becomes and what goes stale. Invariant: her value is her word, never an agent assumption, and is stored once (in the requirement); a struck and a corrected assumption are told apart by data (option id), never by wording. Error direction: toward stale (a dependent in doubt goes stale and is rebuilt).

A5 (part4), Agent's assumptions. OLD:
`\`approved\` at G1.P confirms every live assumption at once (a waived G1.P confirms none: frame 2a); \`partial\` names struck lines -> those rows staled (V4). Assumptions as expectation grounds: C3-8 edges.`
NEW:
`\`approved\` at G1.P confirms every live assumption it showed at once (a waived G1.P confirms none: frame 2a); \`partial\` names struck lines -> those rows staled (V4), nothing replaces them (struck); a correction "N: it should be <value>" is a \`fixes\` answer (C4-3 V4 (2); an assumption of an exited stage: (3) REOPEN): the performer writes the value as a requirement row, \`source\` = that answer (as A26's \`should_be_so\` writes one), and stales the assumption row \`--why answer:<qid>\` (corrected); never revised with her value (her value lives only in the requirement); its dependents stale by rule 7 (an expectation \`from\` it, a case precondition \`about\` it: C3-8 edges), and the new expectation rests on that requirement (kind \`explicit_requirement\`, as on any requirement row: its \`source: answer:<qid>\` is her word); the stop is asked again and shows the requirement under What we check (D-63PKP). What may be assumed: A26 ASSUME OR ASK. Assumptions born after G1.P: shown at the next planned stop (A26 SHOWN AT THE NEXT STOP; W-491PKP). Assumptions as expectation grounds: C3-8 edges.`

A5 (part4), free agent. OLD:
`- free agent: no -- a free agent shows its understanding and assumptions in her language and asks; the factory does it once, at G1.P, and a struck assumption takes its expectation with it.`
NEW:
`- free agent: no -- a free agent shows its understanding and assumptions in her language and asks; the factory does it at G1.P and, for assumptions born later, at the next planned stop (W-491PKP); a struck assumption takes its expectation with it, and a corrected one becomes her requirement.`

C3-8 (part3), edges. OLD:
`\`person_word\` or \`common_logic\` without its question id -> G3.1 debt naming the missing id;`
NEW:
`\`person_word\` without its question id -> G3.1 debt naming the missing id;`
OLD:
`an approved assumption (A5) may ground an expectation: kind \`person_word\`, \`question\` = the approve question id, \`from\` the assumption row (G3.1 \`answered_ref\`, A26); a struck one -> stale over \`from\` -> its expectation stale, no autotest.`
NEW:
`an assumption approved at the stop that showed it (G1.P: A5; G3.P: A26 SHOWN AT THE NEXT STOP) may ground an expectation: kind \`person_word\`, \`question\` = the approve question id, \`from\` the assumption row (G3.1 \`answered_ref\`, A26); a struck one -> stale over \`from\` -> its expectation stale, no autotest; a corrected one -> stale the same way, and the new expectation rests on the requirement her answer wrote (kind \`explicit_requirement\`, as on any requirement row: its \`source: answer:<qid>\` is her word); an unconfirmed one (no stop showed it yet, or its stop waived) -> kind \`none\`, no autotest (W-456JGZ, W-464JGZ).`

C3-8 Delivers (A26's F73 amendment applied whole in one edit, because the edge above is replaced; fix the class). OLD:
``\`person_word\` (needs a question id), \`common_logic\` (flagged, needs person confirmation: a question id); ``
NEW:
``\`person_word\` (needs an answered question id: a tool-written answer with an accepting option); ``

C3-8 Delivers, `other` (the X6 judge reads it; item 2's rule cited, not restated). OLD:
`own words naming the source and why it is reliable; never refused; provisional through X6; ruling Д)`
NEW:
`own words naming the source and why it is reliable; never refused; provisional through X6, a ground of common logic never accepted there (A26 ASSUME OR ASK); ruling Д)`

project differs: n/a -- answer roads are the factory's (C4-3, P31); her words verbatim to the performer. free agent: no -- a free agent takes her correction into its tests; the factory records it as her requirement and rebuilds only what rested on the old value.
test: C3-5 K15 (ASM-2 `corrected` with REQ-9, item 6); the code part ("fixes -> nothing revised, stop asked again; dependents stale by rule 7") is already V4's and A26's rows; what the performer writes (a REQ, a stale) is role work with no code row.

### Item 6 -- report counts; a green on an unconfirmed assumption is never coverage

Invariant: RULES "Evidence of execution is not evidence of coverage"; AR-27, AR-28. Error direction: toward Not proven.

C3-5 (part3), test_plan "from" column. OLD:
`| test_plan | understanding, requirements, checks, findings \`about: plan:<s>\`, questions, critic_findings |`
NEW:
`| test_plan | understanding, requirements, checks, findings \`about: plan:<s>\`, questions, critic_findings, assumptions |`

C3-5 (part3), test_plan items. OLD:
`What you decided; Questions to the team |`
NEW:
`What you decided; Agent's assumptions (each assumption written at stages 2-3, one line with its reason; approving the plan confirms them at once, A26 SHOWN AT THE NEXT STOP); Questions to the team |`

C3-5 (part3), test_report items. OLD:
`Open questions; Skipped by plan;`
NEW:
`Open questions; Agent's assumptions (the counts made, confirmed, corrected, struck, left without your word; each one with its stage, reason and status; those written after the test plan's stop: confirmed if you approve this report); Skipped by plan;`

C3-5 (part3), facts lists. OLD:
`Open questions (a \`notice\` row, \`closed: shown\`, is never one, C4-3);`
NEW:
`Open questions (a \`notice\` row, \`closed: shown\`, is never one, C4-3); Agent's assumptions (per \`assumptions\` row: its stage, \`kind\`, \`reason\`, the stop that showed it -- by A26 SHOWN AT THE NEXT STOP: G1.P for a \`sources\` row, G3.P for a \`product\`/\`plan\` row not newer than its shown \`seq\`, else G6.P (never G5.P) -- and its status, read from answer ids, option ids and stale \`why\` ids, never from wording: \`confirmed\` (live at an \`approved\` answer of that stop, or a \`partial\` that did not name it), \`corrected\` (staled \`--why answer:<qid>\` by a \`fixes\` answer, with the requirement whose \`source\` is that answer), \`struck\` (staled by a \`partial\` answer naming it), \`unconfirmed\` (no stop showed it yet, its stop waived, or not answered); a superseded row is out of the live set as everywhere (frame 2a); the five counts made, confirmed, corrected, struck, left without her word (= unconfirmed); every row whole, no row budget, W-353); a result whose expectation rests on an unconfirmed assumption (\`from\` naming it) -> listed under Not proven \`rests on an unconfirmed assumption\`, never in Proven or Readiness per requirement (AR-27, AR-28; RULES Identity and evidence);`

C3-5 (part3), keys, after K14. OLD:
`a note (no mark) -> under Not critiqued only.`
NEW:
`a note (no mark) -> under Not critiqued only. K15 assumption facts: ASM-1 shown at G1.P and approved -> \`confirmed\`; ASM-2 corrected at G1.P -> \`corrected\` with REQ-9; ASM-3 struck at G3.P -> \`struck\`; ASM-4 written at \`plan\` and shown -> \`confirmed\` by G3.P; ASM-5 written at \`tests\` -> \`unconfirmed\`, its stop G6.P (a bug draft at G5.P changes nothing); ASM-6 under a waived G3.P -> \`unconfirmed\`, also under awaiting your word; counts 6, 2, 1, 1, 2; a passed result whose expectation is \`from\` ASM-5 -> under Not proven, absent from Proven; reasons in any wording or language read the same.`

C3-5 (part3), test. OLD:
`understanding facts x {after fixes: changes list, assumptions none/some/struck} | A5;`
NEW:
`understanding facts x {after fixes: changes list, assumptions none/some/struck} | A5; assumption facts (K15) {confirmed, corrected with its requirement, struck, shown at G3.P, written at \`tests\` with its stop G6.P, waived stop, counts equal the rows, a passed result on an unconfirmed assumption under Not proven} | W-489PKP, W-491PKP;`

project differs: the document's form and place stay the project's (C3-5); the counts are facts, the form shows them its own way. free agent: no -- a free agent rarely counts its assumptions (`estimate, not verified`); code counts them from the record at no role cost.
test: `f/tests/test_docs_build.py` row K15 (above).
Code cost (`estimate, not verified`): `docs_build.py` facts list and the Not-proven line about 25-40 lines; `run_stage.py` move widened to shown assumption rows about 10-15 lines; tests about 2 table rows each.

### Item 7 -- the success measure (W-490PKP)

Invariant: a measured number carries its counting carrier (CLAUDE.md Worker duties; RULES Measurement); the measure is not the question count, and the human count is shown, never a bar (W-490PKP; Architect's decision on finding 10 and on C4-7). Error direction: n/a -- a measuring line, no gate; an absent base is said, never a zero.

C4-7 (part3b), acceptance. OLD:
`Acceptance line (plan "success"): on every row not worse than the free arm, better on requirements, traceability, repeatability; all truth bugs found, no false bug; under the 5x ceiling.`
NEW:
`Acceptance line (plan "success"): on every row not worse than the free arm (the human count excepted: shown beside, never a bar -- questions by which the agent checks its assumptions may grow, W-490PKP), better on requirements, traceability, repeatability; all truth bugs found, no false bug; under the 5x ceiling. The measure of expectations from common logic (W-490PKP): missed bugs -- per run the \`missed\` cells (C0-4's rule) over the \`truth.yaml\` cards of a bug class, against two bases: the free arm on the same project (the yardstick) and the factory's latest earlier run on the same project and story judged against the same \`truth.yaml\` version (before and after: her "become fewer"); when no such run exists the line says \`no earlier run\`, never a zero; written in \`phase4.md\` with its carrier (\`score.py\` cells over the run's judgment file); the human count stands beside it and is never a bar for this measure or for the line above: questions may grow, because the agent proposes what to check and asks whether it guessed right.`

forge/FACTORY.md section 9, after the report bullet. OLD:
`- В отчёте — раздел «Смотрели за пределами требований», отдельно для стадии 2 и стадии 5.`
NEW:
`- В отчёте — раздел «Смотрели за пределами требований», отдельно для стадии 2 и стадии 5.`
`- **Общая логика приложения.** Не всё очевидное записано в требованиях: то, что верно для любого приложения такого рода (сколько книг добавил — столько и в корзине; сохранил — видно после перезагрузки), агент может предположить и показывает вам на ближайшей запланированной остановке, а цены, лимиты, права и точные тексты спрашивает. Мерило — не меньше вопросов (их может стать больше: агент сам предлагает, что проверить, и спрашивает, верно ли предположил), а меньше пропущенных багов: в замере это ячейки «пропущен» по багам закрытого ключа (\`truth.yaml\`) против свободного агента на том же проекте и против прошлого прогона фабрики на том же проекте, истории и версии ключа; если прошлого прогона нет, так и пишем, а не ноль (W-490PKP).`

forge/FACTORY.md list item 11 «Польза оправдывает стоимость» (D-63PKP F-4; anchor counted once in the file). OLD:
`отдельно учитываем токены, цену, ожидание ответа и вмешательства человека.`
NEW:
`отдельно учитываем токены, цену, ожидание ответа и вмешательства человека. Вопросы, которыми агент проверяет свои допущения, — не перерасход: их число показываем, но не ставим планкой (W-490PKP).`

project differs: n/a -- the forge's measuring run on its measuring projects (C4-7); a project with no earlier factory run is named so. free agent: the free agent is the control arm of this count.
test: none -- measuring run; witness: `score.py` cells and `phase4.md` (C4-7's own test line).

## 3. Forks -- decided (D-63PKP, all (a))

- F-1 Stage-1 assumptions and the critic: (a) G3.C reads every live assumption, a stage-1 one included; a finding on one she approved is a note or a question, never a revision (W-483XPQ (b)). Applied in item 3.
- F-2 A kind for common logic: (a) `assumptions.kind` gains `common_logic`. Applied in item 2 (C3-1 kind and test line).
- F-3 Where a corrected value lands: (a) a requirement row sourced by her answer, the assumption staled `--why answer:<qid>`; its expectation `explicit_requirement` (review finding 1). Applied in item 5.
- F-4 FACTORY.md item 11: (a) one sentence. Applied in item 7.
- Review finding 10 (base of "fewer missed bugs"): decided by the Architect -- both bases, `no earlier run` when none. Applied in item 7.
No fork open.

## 4. Small choices closed by the designer (no design weight; the Lead may overturn)
- G5.P shows no assumptions list: `bug_or_not` has no approve-all answer and is asked only when drafts exist; stage-4 and later rows go to G6.P, which always exists; a draft resting on an assumption is already asked bug or not (W-464JGZ).
- "Shown" is decided by `seq` against the shown `seq` of the approved document (the frame 2a mechanism A5's changes list already uses), never by a new field; G3.C checks the test plan lists them (S1).
- At G6.P nothing is upgraded (no stage writes tests after it); the report says "confirmed if you approve this report" instead of being rewritten after the stop (C3-5 Order: facts are rewritten after G6.P only for X5).
- The boundary rule's one home is A26 QUESTIONS; A5, the `requirements`/`questions` pages and C3-8 `other` cite it (a rule stands once).
- The amends-line NEW says "G3.C's questions about assumptions" instead of the review's "three questions", since G3.C now also holds the unwritten-ground and list questions (finding 7, a stated better word).
- C3-8 Delivers: the F73 `person_word` clause and the `common_logic` removal are one composed OLD/NEW, since the two spans are adjacent (no two edits on touching text).

## 5. Readers of every touched file
Readers search: Grep `light-factory-spec|FACTORY\.md`, case-insensitive, over the repo less RECORDS (`forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`) and less `forge/archive/`: 33 hits in 15 files (first draft's count; positive control: the frame named in README.md hit). `forge/tools/dispatch.py::READER_ROOTS` = forge/, factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md; every hit inside them is listed:
- frame, part3, part3b, part4, part6 (spec files): `forge/board/check_coverage.py` (globs `*light-factory-spec*.md` for card ids) -- unchanged: no card id added or removed; `forge/refs.json` (names part4, part6, frame as paths) -- unchanged: paths unchanged; `forge/tools/refs.py` check (key resolution) -- unchanged, must stay exit 0 after apply (the keys used here: W-436JGZ, W-456JGZ, W-464JGZ, W-483XPQ, W-489PKP, W-490PKP, W-491PKP, D-63PKP, card ids, P20, P23, P27, P31, AR-*); `forge/tests/test_serve.py` (a fixture spec name) -- unchanged; README.md (names the frame) -- unchanged; builders of C2-2, C2-3, C2-4, C3-1 (now with the kind enum and its test row), C3-3, C3-5, C4-1 and the tests pages (read the cards) -- change in the applying stream.
- forge/FACTORY.md (sections 3, 9 and list item 11): `forge/tools/words.py::FACTORY_DESIGN`, `forge/tests/test_words.py` (read as live, no scope judgement) -- unchanged; `forge/hooks/session_start.py` and `forge/BOOT.md` (point workers to it) -- unchanged.
- `measure/runs/*/size.py` and result files name the spec for size counts -- unchanged (records of past runs).
- `record-schema.yaml` (C3-1's data, gains `common_logic`): its readers are `record.py` and `test_record.py` -- change in the applying stream of C3-1.
Blind spots: `.claude/agents/critic.md` names no spec file by this pattern (0 hits under `.claude/`; positive control: hits under `forge/`); a reader by card id (e.g. `A26`) and not by file name is not found by this search -- the carry ledgers under `forge/specs/recon/carry/` are RECORDS and name card ids; `carry.py check` (B15) reads them and is unchanged.

## 6. Contradictions noticed in the brief and the carriers
- The brief says `common_logic` was dropped by F73, but C3-8 Delivers and its edge still hold it: A26's amendment is not yet applied in part3. Item 5 applies it whole (both clauses) with the edge it replaces.
- The DoD of the first round named "items 2-6" while item 4 was a fork; W-491PKP decided it.
- forge/FACTORY.md item 11 (human interventions as cost) against W-490PKP: decided D-63PKP F-4, item 7.
- C4-7's acceptance "on every row not worse than the free arm" with its Compared row "human count" against W-490PKP: the Architect's decision written into the acceptance NEW.
- The old plan's "the automator's assumptions are shown at gate B" has no stop in the new route; W-491PKP sends them to G6.P (stage 4 has no stop).

## 7. Reading trail
Read whole or by window (first draft): `forge/archive/20261124-assumptions-plan-old-forge.md`; `forge/owner-words.yaml` W-436JGZ, W-456JGZ, W-464JGZ, W-465JGZ, W-483XPQ, W-489PKP, W-490PKP, W-491PKP (status lines); part4 A4-A5; part6 section 1 and A26; part3 C3-1, C3-2 rows, C3-5, C3-8; part3b C4-3 V4, C4-7; frame section 3, 2a; part2 C0-2..C0-5; forge/FACTORY.md sections 3, 9, 15; factory/RULES.md; `forge/tools/dispatch.py::READER_ROOTS`, `RECORDS`.
r1 (t-10058PKP): the review t-10057PKP whole; Grep counts (count mode, exact fixed text) of each new or changed OLD: part3 `` `person_word` (needs a question id), `common_logic` (flagged, needs person confirmation: a question id); `` 1; part3 `L-161JGZ, D-41; battery` 1 (C3-1 test line read whole by Read, line window); part3 `own words naming the source and why it is reliable; never refused; provisional through X6; ruling Д)` 1; forge/FACTORY.md `отдельно учитываем токены, цену, ожидание ответа и вмешательства человека.` 1; part3 `kind: reading|code_intended|other` 1 (F-2's OLD). Windows: frame X6 row (`other` provisional until `reason_verdicts`); part6 A26 F73 sentence on C3-8 `other`; part3b C4-7 Compared ("human count only at named stops") and Acceptance tail.
Unchanged OLD texts (counted 1 each by the critic, T1) keep their bytes; the OLDs added or replaced in r1 are listed in the hand-back for the Architect's re-count.
Not run: `python -B forge/tools/refs.py check` and `python -B forge/tools/words.py show` -- this role has no shell; the Lead runs both.
