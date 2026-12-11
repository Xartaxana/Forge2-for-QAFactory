# Digest: testing practice vs craft pages requirements, questions, report

Every source below is **from snippet** (search results only): cucumber.io, satisfice.com, developsense.com and cs.uwaterloo.ca did not resolve from this session. Each item is a pointer to check, not a paraphrase of a read source.

## GAPS

**G1. Quality criteria beyond function**
- Target: requirements (the register; the "norm nobody states" rule).
- Practice: the Heuristic Test Strategy Model lists quality criteria categories as both value dimensions and risk categories: capability, reliability, usability, security, scalability, performance, installability, compatibility, plus supportability, testability, maintainability, portability, localizability. Agile Testing quadrant Q4 (non-functional critique) is "often forgotten" when teams plan.
- Why it matters: story text is almost always functional. Our derived norms cover data loss, access, silent failure and translations, but not performance, compatibility (browser, device, OS) or usability/accessibility. A one-story agent then never asks whether a change slowed a page or broke on a second browser.
- Proposed rule: walk the change against a quality-criteria list and record, per criterion that the change could touch, a derived requirement, a question, or "does not apply" with the reason.
- Sources: https://www.satisfice.com/download/heuristic-test-strategy-model (practitioner, from snippet); https://tessl.io/registry/testland/crusspic-stmpl-heuristic (the list itself; a generated catalogue, weak, from snippet); https://scaledagileframework.com/agile-testing (practitioner, from snippet).

**G2. Oracles the story does not name: claims and statutes**
- Target: requirements (the oracle words: requirement, spec, precedent, person, unknown).
- Practice: the FEW HICCUPPS oracle heuristics take expectations from History, Image, Comparable products, Claims (documentation, help, marketing), Users' desires, Product consistency, Purpose, and Standards/statutes. "Spec" here covers only a document the story names.
- Why it matters: some expected values have a source the story never links, such as the product's help text, its public API docs, an accessibility standard or a data-protection law. Without a step to look for them, the agent marks the value "unknown" and asks a question the product's own documentation or a law already answers.
- Proposed rule: before marking an expected value unknown, look for it in what the product already claims (help, user and API docs) and in standards or laws the product must meet. Cite what you find as the source; ask only when nothing settles it.
- Sources: https://developsense.com/resource/Oracles.pdf and https://developsense.com/?p=1256 (practitioner, from snippet).

**G3. An acceptance criterion that is an example, not a rule**
- Target: requirements (register; "copy the task's fields as written").
- Practice: Example Mapping keeps rules (blue cards) apart from the examples that illustrate them (green cards). Questions (red cards) are written down for an owner, not solved on the spot. Specification by Example asks for key examples of each rule plus its edge and boundary cases, because examples expose ambiguity.
- Why it matters: criteria are often written as one instance ("cart of 3 items at 10 shows 30"). Copied verbatim, the instance becomes the whole requirement. The agent then checks that one value and never the rule or its boundaries.
- Proposed rule: when a criterion is a single example, state the rule it seems to illustrate as a reading to confirm, and derive the rule's branches and boundaries rather than checking only the example.
- Sources: https://event-driven.io/pl/intro_to_example_mapping/ (practitioner, from snippet); https://xebia.com/blog/heuristics-on-approaching-example-mapping/ (practitioner, from snippet); https://www.infoq.com/articles/specification-by-example-book (book summary, from snippet).

**G4. Exit criteria / Definition of Done in the verdict**
- Target: report (delivery word).
- Practice: ISTQB CTFL 5.3.2 and the ISO/IEC/IEEE 29119-3 test completion report include an evaluation against exit criteria (29119-3:2021: "test completion evaluation"), alongside deviations, blockers and residual risks.
- Why it matters: many teams keep a Definition of Done for each story, such as "tests merged", "accessibility checked" or "docs updated". A verdict that ignores it can say "ready" while the team's own bar is unmet, and the person has to check the gap by hand.
- Proposed rule: when the project keeps a Definition of Done or exit criteria, the verdict states each item as met, not met or not known, with its witness.
- Sources: https://open-exam-prep.com/study-guides/istqb-foundation/managing-test-activities/test-completion-and-retrospectives (standard, via study guide, from snippet); https://standards.iteh.ai/catalog/standards/iso/b4f42a41-dd8f-446c-9674-238ba5dc90f1/iso-iec-ieee-29119-3-2021 (standard, table of contents only, from snippet).

**G5. Referential ambiguity**
- Target: requirements (requirement smells).
- Practice: requirement-writing guides flag pronouns and indefinite references ("it", "this", "they", "that"), passive voice that hides the actor, and vague quantities ("some", "several", "many").
- Why it matters: our smells list covers vague adjectives, "and/or" and "should", and the user-story check covers a missing actor. It does not cover "it"/"this"/"the list" when the screen holds two candidates, which is a common source of two readings in comments and criteria.
- Proposed rule: for each pronoun or "the X" in a requirement sentence, name what it refers to; where two things fit, it is a fork.
- Sources: https://www.nasa.gov/seh/appendix-c-how-to-write-a-good-requirement (standard: agency handbook, from snippet); https://www.incose.org/docs/default-source/working-groups/requirements-wg/guidetowritingrequirements/incose_rwg_gtwr_v4_summary_sheet.pdf (standard: professional body guide, from snippet).

**G6. The metaquestion at the understanding stop**
- Target: questions (with requirements, the sources check).
- Practice: Gause and Weinberg pair context-free questions with metaquestions about the questioning itself, for example "Are you the right person to answer these questions?", and a chapter on getting the right people involved.
- Why it matters: the agent can only list sources it found. One closing question lets the person name a source, a decision or a person the agent could not have discovered, at the stop where it is cheapest.
- Proposed rule: at the sources stop, ask once whether there is a source, decision or person the list has not reached.
- Sources: https://ics.uci.edu/~alspaugh/cls/shr/quickStart.html (book, via course handout, from snippet); https://geraldmweinberg.com/Site/Exploring_Requirements.html (book, from snippet).

## CONTRADICTIONS

**C1. Who makes the ship decision**
- Ours (report.md): "A delivery word has three values: ready, ready once you finish the checks left with you, not ready."
- Practice: Bolton holds that release is a business decision. A tester owns the quality of the testing, not of the product, reports facts and lets the person with authority decide. "Don't be the quality gatekeeper" (STAR talk) makes the same point.
- Note: our outcome line ("one report a person ... can decide from") agrees. The tension is the delivery word reading as a release call; BOOT's yardstick requires the verdict, so wording (e.g. "ready from the testing side") likely resolves it.
- Sources: https://developsense.com/blog/2018/03/signing-off (from snippet); https://agileconnection.com/presentation/dont-be-quality-gatekeeper-just-hold-mirror (from snippet).

**C2. Closed answers for every question (partial)**
- Ours (questions.md): "with a closed set of answers she can give in a sentence".
- Practice: early elicitation uses open, context-free questions ("Who is the client for a solution to this problem?"). Example Mapping red cards are open questions.
- Note: our page softens this ("Her own wording stays open to her"). The clash matters only for intent questions where the agent cannot list the options honestly.
- Sources: https://ics.uci.edu/~alspaugh/cls/shr/quickStart.html (from snippet); https://xebia.com/blog/heuristics-on-approaching-example-mapping/ (from snippet).

## HELD

Each item gives the practice, then where our page already holds it.

- **H1.** Never claim absence of bugs; name the boundaries (testing shows presence, not absence; RST strand "how good the testing was"). Held: report.md, "What counts as proven", "Never report 'no bugs'...". Sources: https://medium.com/wehkamp-techblog/testers-are-not-gatekeepers-and-production-bugs-are-fine-3bec95bd4bb6 and https://pnsqc.org/archives/w3-test-framing-constructing-tests-and-telling-the-testing-story (from snippet).
- **H2.** Three-part testing story, strands 1-2: product status with oracles and coverage, and how it was tested, including what made testing harder. Held: report.md, "Name per area which techniques covered it" and "'not proven' then holds what could not run, each with what stopped it and the risk". Source: https://developsense.com/?p=7079 (from snippet).
- **H3.** Deviations from plan, impediments and residual risk in the completion report (ISTQB, 29119-3). Held: report.md default item "7. Departures from the approved plan", and "Skipped by plan" with "the risk it leaves". Source: https://open-exam-prep.com/study-guides/istqb-foundation/managing-test-activities/test-completion-and-retrospectives (from snippet).
- **H4.** Acceptance criteria are not the whole test basis (three amigos: "what might go wrong or be misunderstood"). Held: requirements.md, "The criteria are one source, not the boundary". Source: https://www.stickyminds.com/sites/default/files/magazine/file/2013/3971888.pdf (from snippet).
- **H5.** Vague terms and a missing actor (INCOSE vague-terms rule; active voice). Held: requirements.md, "Requirement smells: 'fast', 'user-friendly'..." and "Say it as a user story: who, what, why". Source: the INCOSE summary sheet above (from snippet).
- **H6.** Quantifier scope ("all", "any"). Held: requirements.md, "'All' and 'every': a word that promises every screen...". Source: https://cs.uwaterloo.ca/~dberry/FTP_SITE/students.theses/TjongThesis.pdf (from snippet).
- **H7.** Examples expose ambiguity (Specification by Example; feedback by worked example). Held: requirements.md, "Work an example by hand: ... where two readers get two answers, the text has two readings". Source: https://www.slideshare.net/ManuelPais/specification-by-example-by-example (from snippet).
- **H8.** HICCUPPS History and Product consistency. Held: requirements.md, oracle word "precedent (parity with older behaviour, named)" and "Two readers of one value". Source: https://developsense.com/?p=1256 (from snippet).
- **H9.** Questions are written down for an owner and do not stall the session (Example Mapping). Held: questions.md, "A question never stops the work. Write it at once and go on", and "An option is written only when you can say who acts on it". Source: https://xebia.com/blog/heuristics-on-approaching-example-mapping/ (from snippet).
- **H10.** A report tailored to its audience, contents varying by project (ISTQB 5.3.2). Held: report.md, "Write from the decision down, for a reader who does not know the factory's words". Source: https://magdalenaolak.gitbook.io/istqb-foundation-level/5-test-management/5.3-test-monitoring-and-control/5.3.2-purposes-contents-and-audiences-for-test-reports (from snippet).
