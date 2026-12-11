# t-10097PKP verify: digest t-10090PKP (requirements, questions, report)

Scope: every gap and contradiction of forge/specs/recon/20261211-t-10090PKP-practice-requirements-questions-report.md, two held items spot-checked. Proposal numbers are those of forge/specs/20261211-craft-practice-proposals.md. Downloads in dl/, text extracted by bin/txt.py and pdftotext; quotes are from those texts.

Counts: confirmed 5 (G1, G2, G3, G4, C1); corrected 1 (C2); unconfirmed 2 (G5, G6); held already 0. Held spot-checks: H2 confirmed with a label fix, H8 confirmed.

## Gaps

**G1 (proposal 1) -- confirmed.**
- Read: https://www.satisfice.com/download/heuristic-test-strategy-model (landing page, HTSM v6.3). The PDF link returned HTTP 406 from the site; I did not retry it with a browser user agent, because the auto-mode check refused that. Also read the HTSM transcription https://raw.githubusercontent.com/ckenst/testing-guides/master/htsm.md (secondary).
- Quote (landing page): "four focus areas: test techniques, project elements, product factors, and quality criteria categories".
- Quote (transcription): "Each of the items on this list can be thought of as a potential risk area."
- The list in the transcription: Capability, Reliability, Usability (accessibility is under it), Charisma, Security, Scalability, Compatibility, Performance, Installability, Development (supportability ... localizability). The digest leaves out Charisma; that does not matter for the rule.
- Unconfirmed: the Q4 "often forgotten" point. scaledagileframework.com was refused. https://istqb.org/?sdm_process_download=1&download_id=3345 (CTFL v4.0.1, 5.1.7) puts Q4 as "technology facing, critique the product ... non-functional tests (except usability tests)" and says nothing about it being forgotten.
- Fair reading: yes. Per criterion, "touched / derived requirement / question / does not apply" matches "determine if it" applies.
- Page: not held. requirements.md "A norm nobody states" lists data loss, access, silent failure and a failed call shown as success; it has no performance, compatibility or usability.

**G2 (proposal 2, requirements part) -- confirmed, with a caveat.**
- Read: https://developsense.com/resource/Oracles.pdf and https://developsense.com/?p=1256 (redirects to /blog/2012/07/few-hiccupps).
- Quote: "Claims. We expect the system to be consistent with things important people say about it, whether in writing (references specifications, design documents, manuals..."
- Quote: "Statutes. We expect a system to be consistent with laws or regulations that are relevant to the product or its use."
- History and Product consistency are also there, so the proposal's "other screens, earlier version" is supported.
- Caveat: Oracles.pdf says "The claim may be incomplete or in error, in which case testing may reveal a problem with the claim". These are fallible consistency heuristics, not authorities.
- Fairer rule: cite what you find as the source, and a conflict between that claim and the story is a question.
- The exploration-page contradiction folded into proposal 2 comes from another digest and is not verified here.
- Page: not held. requirements.md oracle words: "spec (a document the story names)".

**G3 (proposal 3) -- confirmed.**
- Read: https://raw.githubusercontent.com/cucumber/docs/main/content/docs/bdd/example-mapping.md (the Cucumber docs source; cucumber.io itself was not tried, it is not on the allowed list).
- Quote: "Each of the acceptance criteria, or rules, is written on a blue card ... Examples to illustrate these rules are written on a green card".
- Also read https://martinfowler.com/bliki/SpecificationByExample.html. Quote: "Examples only highlight a few points, you have to infer the generalizations yourself."
- event-driven.io and xebia.com were refused; infoq.com was not tried.
- Fair reading: yes. Inferring the rule "as a reading to confirm" matches Fowler's "infer".
- Page: not held. requirements.md "Copy the task's fields as written" copies the example. "Work an example by hand" goes the other way (rule to example).

**G4 (proposal 7) -- confirmed.**
- Read: https://istqb.org/?sdm_process_download=1&download_id=3345 (served as ISTQB_CTFL_Syllabus_v4.0.1.pdf), 5.3.2 and 5.1.3.
- Quote: "Testing and product quality evaluation based on the original test plan (i.e., test objectives and exit criteria)".
- Quote: "In Agile software development, exit criteria are often called Definition of Done".
- open-exam-prep.com and www.istqb.org were refused (bare istqb.org works); standards.iteh.ai was not tried.
- Fair reading: mostly. ISTQB asks for an evaluation against exit criteria. "Each item met / not met / not known with its witness" is a stricter format, consistent with the source but not taken from it.
- Page: not held. report.md has no Definition of Done or exit criteria.

**G5 (proposal 4) -- unconfirmed.**
- www.nasa.gov and www.incose.org were refused.
- Another source tried: https://raw.githubusercontent.com/duonghvu/automotive-syseng/main/references/incose-quality-rules.md (a third-party summary of the INCOSE rules, weak). Quote: "R24 | Pronouns | Avoid personal and indefinite pronouns | Completeness".
- The primary text is not read. The digest's "passive voice" and "vague quantities" claims are not checked.
- Page: not held. requirements.md "Requirement smells" has no pronouns. A grep for refer|pronoun|ambigu found nothing; the same grep matched "smell", which is the positive control.

**G6 (proposal 5) -- unconfirmed.**
- ics.uci.edu and geraldmweinberg.com were refused. No allowed host carries Gause and Weinberg. GitHub search hits are AI-written skill or wiki files, not used as evidence.
- Page: not held. A grep of factory/craft for "who else|another source|not reached" found nothing at the sources stop (the grep did match lines elsewhere).

## Contradictions

**C1 (proposal 8) -- confirmed.**
- Read: https://developsense.com/blog/2018/03/signing-off.
- Quote: "The decision to release a product is a business decision, not a technical one."
- Quote: "I'll sign off on my report, but not on a shipping decision."
- agileconnection.com was refused.
- Fair reading: yes, and Bolton goes further: "I'm not willing to sign--or even make--a go/no-go decision". When asked, he gives problems and risks, not a word. "Ready from the testing side" is therefore a softened form; the person keeps the decision.
- Page: the tension is real. report.md: "A delivery word has three values: ready, ready once you finish the checks left with you, not ready."

**C2 (proposal 6) -- corrected.**
- Read: the Cucumber Example Mapping doc above. Quote: "Questions that cannot be answered during the session are captured on a red card so we can move on".
- Red cards are questions left unanswered for later. Nothing says they are open-ended, so the Example Mapping half of C2 does not hold.
- The Gause and Weinberg half (open, context-free questions) is unconfirmed: ics.uci.edu was refused.
- Corrected rule: keep the closed answer set for questions to the person. What the read source supports, writing an unanswerable question down and moving on, is already held (H9, questions.md "A question never stops the work"). Proposal 6 rests only on an unread source.
- Page: questions.md already softens it: "Her own wording stays open to her and is never written down as a third reading."

## Held (spot-check two)

**H2 -- confirmed, with a label fix.**
- Read: https://developsense.com/?p=7079 (redirects to /blog/2018/02/how-is-the-testing-going).
- Quote: "A key element in this third strand of the testing story is testability . Anything that makes testing harder, slower, or weaker".
- Fix: "what made testing harder" is strand 3, not strands 1-2.
- Page: holds the point. report.md "Name per area which techniques covered it" and "what stopped it" are present.

**H8 -- confirmed.**
- Read: https://developsense.com/?p=1256.
- Quote: "History. We expect the present version of the system to be consistent with past versions of it." Also "Product. We expect each element of the system ... to be consistent with comparable elements".
- Page: holds the point. requirements.md has "precedent (parity with older behaviour, named)" and "Two readers of one value".

Seen in passing (not counted): CTFL 5.3.2 lists "Deviations from the test plan", "Unmitigated risks", and audience-dependent reports, which supports H3 and H10.

## Hosts

- Refused by the proxy (403): event-driven.io, xebia.com, ics.uci.edu, www.nasa.gov, www.incose.org, open-exam-prep.com, geraldmweinberg.com, scaledagileframework.com, agileconnection.com, magdalenaolak.gitbook.io, www.istqb.org, informit.com.
- Answered HTTP 406 from the site itself: the satisfice HTSM PDF and rapid-software-testing.com.
- GitHub API access to cucumber/docs is not enabled for this session; the raw file was read instead.
