# Digest: test design, levels, automation -- practice vs our craft pages

Pages read in full: check-selection, levels, automate. Web: WebSearch only. WebFetch could not reach any host (martinfowler.com, testing.googleblog.com, arxiv.org, engineering.atspotify.com: name not resolved in this session), so EVERY source below is "from snippet". No paywalled text paraphrased as read. A grep of the factory folder for "secur" returned nothing; the same grep found "contract" (positive control).

## GAPS

1. Object-level access (another owner's record, same role)
- Page: check-selection, "Where bugs hide".
- Why: the page checks access per role and keeps another user's data unchanged on write. It never tries to READ or WRITE another owner's record by its id with an account of the same role. Practice ranks this the top web risk. A story that adds a "view by id" endpoint is exactly where it appears, and a UI that hides the record proves nothing.
- Rule: for each new or changed read or write of a record by id, repeat the call as a second account of the same role with the first account's id, at the API and not only the screen; expect refusal and the record unchanged.
- Source: https://owasp.org/Top10/2025/A01_2025-Broken_Access_Control/ (standard: community list, from snippet). Same flaw as BOLA in the OWASP API list; UI-only protection example from snippet at https://www.invicti.com/blog/web-security/broken-access-control (vendor).

2. Invalid partitions one per check (fault masking)
- Page: check-selection, Techniques.
- Why: "One combined check may cover several outcomes when each is observable and its failure distinguishable" lets an agent put two invalid values in one input. The first refusal can hide the missing check for the second, and that check is then never reached.
- Rule: combine valid partitions freely; give each invalid partition its own check, all other inputs valid.
- Source: https://magdalenaolak.gitbook.io/istqb-foundation-level/4-test-techniques/4.2-black-box-test-techniques/4.2.1-equivalence-partitioning (practitioner study guide of the ISTQB syllabus, from snippet; not checked against the syllabus PDF https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf).

3. Metamorphic relations as an oracle
- Page: check-selection, "What the expected result may rest on".
- Why: the page offers a requirement, a person or a reference. Search, ranking, reports and other computed outputs often have no exact expected value. A requirement can still fix a relation between two runs, and today the agent's only exit is "unresolved".
- Rule: when a source fixes no exact value but does fix a relation (a narrower filter never returns more rows, a repeat changes nothing, reordering the inputs keeps the total), assert that relation across two runs and quote its source.
- Source: Chen et al., "Metamorphic Testing: A Review of Challenges and Opportunities", ACM CSUR 51(1) 2018, https://i.cs.hku.hk/~tse/Papers/2010s/hlmtCSUR.html (academic, from snippet). ISO/IEC/IEEE 29119-4:2021 lists metamorphic testing as a specification-based technique with its own coverage measure, from a table-of-contents snippet: https://www.iso.org/standard/79430.html (standard).

4. Each condition of a changed compound condition shown to matter (MC/DC idea)
- Page: check-selection, Techniques (beside decision tables and "the changed branches of the diff").
- Why: a diff often changes `a and b or c`. Covering the branch outcomes lets one condition mask another, so a dropped or flipped condition stays green. The cost grows linearly with the number of conditions, not exponentially.
- Rule: for a changed condition joined by and/or, choose pairs of examples where only one condition flips and the outcome flips, one pair per condition.
- Source: https://csrc.nist.gov/glossary/term/Modified_condition_decision_coverage (standard glossary; required for the highest-criticality avionics software, from snippet). Chilenski and Miller 1994, https://doi.org/10.1049/sej.1994.0025 (academic, from snippet).

5. Contract check at a service boundary instead of an integrated path
- Page: levels.
- Why: the levels page picks the lowest rung but says nothing of interfaces between services. An agent without this either runs both live services (slow, flaky, fails for another team's reasons) or mocks the other side and never learns that its change breaks a consumer outside the repo.
- Rule: where the change alters an interface other services use and the project keeps contracts (consumer pacts, a schema, a broker), verify the change against them at that boundary, and name the known consumers a changed response could break.
- Sources: https://docs.pact.io/pact_nirvana/step_6 (vendor or tool docs, from snippet). https://engineering.atspotify.com/2018/01/11/testing-of-microservices: few "integrated tests" (pass or fail on another system's correctness), ideally none (practitioner, from snippet). https://martinfowler.com/articles/practical-test-pyramid.html (practitioner, from snippet).

6. The unasked non-functional quadrant
- Page: check-selection (the plan has only "Non-functional wishes", i.e. stated ones).
- Why: the quadrant model's technology-facing critique (performance, security, load) is the one teams forget. A story can add a list with no paging or a new free-text field that nobody calls non-functional.
- Rule: per story, ask once whether the change touches load, response time, security or accessibility; if it does, plan a check or a named hand-off, otherwise write "none touched" with the reason.
- Source: Crispin and Gregory, Agile Testing, quadrants after Marick, excerpt at https://informit.com/articles/article.aspx?p=2253544 (book, from snippet).

## CONTRADICTIONS

1. Pairwise
- Ours: "Pairwise: for options that combine (role, state, setting) cover every pair once and name the pairs left out; the full product is for the pairs marked risky."
- Practice: pairwise covers ALL value pairs, so no pair is left out by definition. What it leaves out is interactions of three or more factors, and NIST data show some failures need up to 6. The sentence contradicts itself and hides the real residue.
- Fix in words: name the strength (pairs), say that 3-way and higher stay untested, and raise the strength (not "the full product") for the factors marked risky.
- Source: https://csrc.nist.gov/projects/automated-combinatorial-testing-for-software/combinatorial-methods-in-testing/interactions-involved-in-software-failures (standard body research, from snippet).

2. Lowest level vs least coupling (partial)
- Ours (levels): "Check at the lowest rung where the behaviour shows, higher only when nothing lower sees it". Ours (automate): "(1) a unit or API-level test, if it can observe the behaviour".
- Practice: the honeycomb puts the bulk at integration tests through a service's own interface. It keeps implementation-detail tests for naturally isolated code with internal complexity, and ideally no integrated tests. The trophy likewise puts confidence per cost at the integration layer.
- Where it matters: "lowest" can pick a unit test coupled to internal structure, which breaks on a refactor and misses the seam. Our page softens this by "the project's own pyramid shape decides how much sits at each level". The tension is in the choice of rung, not the count.
- Fix in words: the lowest level that observes the behaviour through a stable interface.
- Sources: https://engineering.atspotify.com/2018/01/11/testing-of-microservices (practitioner, from snippet). https://kentcdodds.com/blog/the-testing-trophy-and-testing-classifications (practitioner, from snippet).

## HELD

- Risk as likelihood times impact sets depth and order. Ours: "Rank by impact times likelihood." / "an unknown consequence stays unknown, never low". ISTQB glossary: risk level from impact and likelihood sets the intensity of testing; low likelihood can still be high risk. Source: https://open-exam-prep.com/study-guides/istqb-foundation/managing-test-activities/risk-based-testing (practitioner study guide, from snippet).
- Boundary values. Ours: "just below, at and just above each edge" (the 3-value form, stronger than the 2-value minimum). Same study-guide family, from snippet.
- Equivalence partitioning by consequence. Ours: "two inputs share a partition only if the same Then holds for both". Source: https://en.wikipedia.org/wiki/Equivalence_partitioning (from snippet).
- State transitions, partly held. Ours: "each allowed move, the forbidden move, and a move from the end state". Practice ("all transitions" coverage) attempts every invalid transition, one per test. Ours samples one. Source: https://magdalenaolak.gitbook.io/istqb-foundation-level/4-test-techniques/4.2-black-box-test-techniques/4.2.4-state-transition-testing (from snippet).
- Decision tables, use-case flows, error guessing, and timeboxed exploration with a goal. Ours: "When a risk is real but the result unknown, plan an exploration ... with a goal, its box". Matches ISTQB experience-based techniques (study guides above, from snippet).
- Mutation thinking as a test-quality check. Ours: "Think in mutations ... a check no such change turns red is weak" and the self-check "Seed the defect". Google runs mutants on changed lines in code review: https://web.eecs.umich.edu/~weimerw/2022-481W/readings/mutation-google.pdf (practitioner and academic, from snippet). Not stated: using a mutation tool when the project already runs one (low value; left out).
- Level by execution boundary, not by folder. Ours: "A level comes from the execution boundary, not from a directory". Google separates test size (resources) from scope: https://abseil.io/resources/swe-book/html/ch14.html (book, from snippet).
- Automation ROI. Ours: "Automate what runs many times ... A one-off check ... is walked by hand". Marick: automate when the value of reruns (future bugs found) exceeds the cost; automating and running once costs more than one manual run: https://www.stickyminds.com/sites/default/files/article/file/2014/When%20Should%20a%20Test%20Be%20Automated.pdf (practitioner, from snippet).
- Determinism and flakiness. Ours: "automated only when it is observable and deterministic". The handling of a flaky red is on the red-analysis page (rerun in isolation, name the mechanism). Google reports about 1.5% of runs flaky: https://testing.googleblog.com/2016/05/flaky-tests-at-google-and-how-we.html (practitioner, from snippet).
- Substitute only what is outside the product, and report "checked only on a mock". Consistent with the Spotify warning on integrated tests (above, from snippet).
