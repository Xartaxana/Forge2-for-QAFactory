# t-10098PKP verify: digest t-10091PKP (design, levels, automate) against sources

Digest: forge/specs/recon/20261211-t-10091PKP-practice-design-levels-automate.md. Proposal numbers: forge/specs/20261211-craft-practice-proposals.md.
Method: curl into dl/, text by a script outside dl/ (python3 -I), PDF by pdftotext. Pages re-read: factory/craft/check-selection.md, levels.md, automate.md, regression.md.
Refused by the proxy (curl CONNECT 403): top10.owasp.org (owasp.org/Top10 redirects there), magdalenaolak.gitbook.io, i.cs.hku.hk, informit.com, abseil.io; www.istqb.org refused on the first try, istqb.org served the same PDF. iso.org not tried (not on the allowed list).

## Gaps

G1 (proposal 9) object-level access -- CONFIRMED.
- Read: https://raw.githubusercontent.com/OWASP/Top10/master/2025/docs/en/A01_2025-Broken_Access_Control.md (source text of the refused owasp.org page) and https://raw.githubusercontent.com/OWASP/API-Security/master/editions/2023/en/0xa1-broken-object-level-authorization.md
- Quote: "Permitting viewing or editing someone else's account by providing its unique identifier (insecure direct object references)"; "Maintaining its position at #1 in the Top Ten". API1: "Every API endpoint that receives an ID of an object ... should implement object-level authorization checks."
- "At the API, not only the screen": A01 says "Access control is only effective when implemented in trusted server-side code". API1 also says "Write tests to evaluate the vulnerability of the authorization mechanism." The rule is a fair reading. Page: "Permissions and roles" checks per role. "The negative twin" keeps another user's data unchanged on write. Neither reads or writes another owner's record by id with the same role. Not held.

G2 (proposal 10) one invalid partition per check -- CONFIRMED, with a carrier note.
- Read: https://istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf (the gitbook guide the digest cited was refused).
- Quote (release notes of v4.0.1): "in 4.2.1 added that invalid equivalence partitions should be tested in isolation to avoid defect masking".
- Note: the 4.2.1 body of this PDF does not hold that sentence. The same principle is in the 4.2.4 body: "Testing only one invalid transition in a single test case helps to avoid defect masking". "All other inputs valid" goes one step past the syllabus wording. It is the standard way to test in isolation, so the reading is fair. Page: "One combined check may cover several outcomes when each is observable and its failure distinguishable." A distinguishable failure does not stop the first refusal from hiding a second check that is never reached. Not held.

G3 (proposal 11) metamorphic relations -- CONFIRMED through another source. The cited source was not reachable.
- Cited i.cs.hku.hk refused; iso.org not tried. Read instead: https://raw.githubusercontent.com/ssegura/MRG/master/README.md (research repository of a metamorphic-testing author, query-based systems).
- Quote: "Metamorphic testing (MT) alleviates the oracle problem by considering the relations among the input and output of two or more executions of the program under test".
- The rule ("a source fixes a relation, assert it across two runs, quote its source") is a fair reading. A kept relation does not prove correctness, and the rule claims no more than that. Page: "What the expected result may rest on" has no relation oracle. Idempotency appears only as a critical-depth item. Not held.

G4 (proposal 12) MC/DC idea for a changed compound condition -- CONFIRMED.
- Read: https://csrc.nist.gov/glossary/term/Modified_condition_decision_coverage
- Quote: "each condition has been shown to independently affect the decision outcome"; "required by the US Federal Aviation Administration for Level A (catastrophic failure consequence) software".
- The rule (one pair per condition, only that condition and the outcome flip) is unique-cause MC/DC applied to the diff's condition, so it is a fair reading. The digest's "cost grows linearly" is not in this glossary (unconfirmed, and not part of the rule). Page: "The changed branches of the diff" and "Think in mutations (a flipped condition ...)" cover branches only. Not held.

G5 (proposal 13) contract check at a service boundary -- CONFIRMED. Half of it is held already.
- Read: https://docs.pact.io/pact_nirvana/step_6 ; https://martinfowler.com/articles/practical-test-pyramid.html ; https://engineering.atspotify.com/2018/01/11/testing-of-microservices
- Quotes: Pact: "make sure your change is compatible with what your consumers and providers have currently checked into their main branch". Fowler: "If they break the interface their CDC tests will fail, preventing breaking changes to go live." Spotify: "even fewer Integrated Tests (ideally none)".
- Held already: "name the known consumers". regression.md: "API contracts and their consumers (other services, mobile clients)". check-selection.md: "Ground the blast radius in actual dependencies: callers, consumers, shared state and contracts". Not held: verifying against the kept contract at the boundary instead of a live integrated path. Proposal 13 should drop the consumer-naming half or point to regression.

G6 (part of proposal 1) the unasked non-functional quadrant -- CORRECTED (the motive; the rule stands).
- Cited informit.com refused. Read instead: the same ISTQB CTFL v4.0.1 PDF, 5.1.7 Testing Quadrants and 2.2.
- Quotes: "ensure that all appropriate test types and test levels are included in the SDLC"; "Quadrant Q4 ... non-functional tests (except usability tests)"; "The late discovery of non-functional defects can pose a serious threat to the success of a project."
- Correction: the source does not say Q4 is "the one teams forget" (unconfirmed). Corrected motive: the quadrants exist so that no appropriate test type is left out, and non-functional defects found late are costly. Usability and accessibility sit in Q3, not Q4. The asking rule stands as written. Page: the plan template holds only "Non-functional wishes", i.e. the stated ones. Not held.

## Contradictions

C1 (proposal 14) pairwise -- CONFIRMED.
- Read: https://csrc.nist.gov/projects/automated-combinatorial-testing-for-software/combinatorial-methods-in-testing/interactions-involved-in-software-failures
- Quotes: "it is not enough to test all pairs of values, because many failures are only revealed when more than two conditions are true"; "All or nearly all failures involve only 1 to 6 factors".
- Page: check-selection "Pairwise: ... cover every pair once and name the pairs left out; the full product is for the pairs marked risky." This still reads as stated in the digest. The fix (name the strength, 3-way and higher untested, raise the strength for risky factors) matches NIST's "testing all 4-way to 6-way combinations". Fair, not stronger than the source.

C2 (proposal 15) lowest level vs least coupling -- CORRECTED (the framing; the fix stands).
- Read: https://engineering.atspotify.com/2018/01/11/testing-of-microservices ; https://kentcdodds.com/blog/the-testing-trophy-and-testing-classifications ; https://martinfowler.com/articles/practical-test-pyramid.html
- Quotes: Spotify: "We save Implementation Detail Tests for parts of the code that are naturally isolated and have an internal complexity of their own." Dodds: "Write tests. Not too many. Mostly integration." He also writes: "I never considered whether it applied to microservices or even backend services at all." Fowler: unit tests "shouldn't be tied to your implementation too closely ... Test for observable behaviour instead."
- What the sources say: the honeycomb is scoped to microservices, and the trophy to the author's own front-end code. The pyramid source agrees with the fix. So this is a refinement every source shares, not practice against our rule. Corrected item: keep "lowest level", add "that observes the behaviour through a stable interface, never a test tied to internal structure". Cite Fowler as the main basis, not the honeycomb or trophy. Pages: levels "Check at the lowest rung where the behaviour shows". automate "(1) a unit or API-level test, if it can observe the behaviour". Neither names the interface. Not held.

## Held (spot-check two)

H-a boundary values -- CONFIRMED. Read the ISTQB PDF above: "3-value BVA is more rigorous than 2-value BVA as it may detect defects overlooked by 2-value BVA." Page: "just below, at and just above each edge" is the 3-value form.
H-b flakiness rate -- CONFIRMED. Read https://testing.googleblog.com/2016/05/flaky-tests-at-google-and-how-we.html : "we see a continual rate of about 1.5% of all test runs reporting a 'flaky' result".
Extra, from the same ISTQB read: "state transitions, partly held" stands. All-transitions coverage attempts invalid transitions "only one invalid transition in a single test case". Our page samples one forbidden move.

## Counts

confirmed 6 (G1, G2, G3, G4, G5, C1); corrected 2 (G6 motive, C2 framing; both rules stand); unconfirmed 0 items (one side claim: the "linear cost" in G4); held already 0 whole items, 1 half (G5 consumer naming). Spot-checks 2/2 confirmed.
