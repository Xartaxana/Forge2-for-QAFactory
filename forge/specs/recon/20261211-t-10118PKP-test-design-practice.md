# t-10118PKP scout digest: test design techniques, world practice

Date 2026-12-11. Scope: W-505PKP (one craft page of techniques for every stage that needs them). Read-only; nothing written in the repo.

## (1) Techniques world practice lists, and when each pays

ISTQB CTFL v4.0.1 splits techniques into black-box, white-box and experience-based, plus collaboration-based approaches (user stories, acceptance criteria, ATDD) [ISTQB]. Techniques serve both test analysis (what to test) and test design (how) [ISTQB].

Black-box (ISTQB 4.2):
- Equivalence partitioning: pays whenever inputs or outputs fall into classes the product treats alike; invalid partitions count as coverage items too; "Each Choice" covers each partition once and ignores combinations [ISTQB]. Kaner adds output variables and a risk-based meaning of "equivalent" (equivalent relative to a possible error) [KP].
- Boundary value analysis: pays only for ordered partitions; 2-value (boundary plus nearest neighbour) or 3-value (both neighbours, catches more) [ISTQB].
- Decision tables: pay when combinations of conditions give different outcomes; also expose gaps and contradictions in the requirement; minimise or pick by risk when columns explode [ISTQB].
- State transition: pays for anything with a status or mode; valid-transitions (0-switch) coverage is the common criterion; all-transitions adds invalid moves, one invalid per test to avoid masking [ISTQB]. Kaner: much bug-finding happens while building the model, before any automation [Kaner-GT].
- Use case testing: removed from CTFL v4.0, kept in Advanced Test Analyst [ISTQB, release notes]; scenario testing (credible, motivating, complex story) covers the same ground in Kaner's list [Kaner-GT].
- Pairwise / combinatorial: pays when many independent options combine and an oracle can tell a failure; it does not pay when variables are few, dependencies are known, or results cannot be judged [Bach-PW].
- Classification tree method: black-box; classifications of inputs and outputs from requirements or use cases, then combinatorial selection; pays for multi-parameter inputs; tree building is ad hoc [CTM].

White-box (ISTQB 4.3): statement and branch testing give an objective coverage measure and work with vague specifications, but miss defects of omission (an unimplemented requirement) [ISTQB].

Experience-based (ISTQB 4.4):
- Error guessing and fault attacks: a list of likely errors (input, output, logic, computation, interface, data) drives tests [ISTQB]; a test-ideas catalogue of cliched faults lets one idea find several faults [RUP].
- Exploratory testing: pays with thin specs or time pressure and as a complement; can embed other techniques such as EP; session-based with a charter and debrief [ISTQB].
- Checklist-based: questions; items lose force as developers learn, so update from defect analysis and keep short [ISTQB].

Other families (Bach HTSM v6.3, nine general techniques): function, domain, stress, flow (do one thing after another, no reset), scenario, claims (challenge every claim in reference material), user, risk (imagine a problem, then look for it), tool-supported [HTSM]. Kaner's eleven styles add regression, high-volume automated, state-model and exploratory [Kaner-GT].

Heuristic families: CRUD; some/none/all; boundaries (before, at, beyond); violate constraints; follow the data [MoT-club]. Hendrickson's cheat sheet covers data-type attacks and boundaries [search snippet only; page not fetched, see trail]. Quick attacks pay for a first look but "are not sufficient in depth" [TestRail].

Property-based testing and fuzzing (from the catalogue, by summary): requirements written as invariants checked by property-based tests [Kiro]; fuzzing inputs with automatic judges finds failures a static golden set misses [Fuzz].

## (2) One reference for several activities, without a fixed checklist

- HTSM states its purpose: "to remind testers of what to think about" [HTSM]. It is guidewords, not steps; choosing a technique "requires an analysis of project environment, product elements, and quality criteria"; testers customise it [HTSM]. One model serves strategy, design and the test report (the "testing story") [HTSM].
- Technique is orthogonal to approach: "virtually any test technique can be performed in either a scripted or exploratory fashion" [ETD]. Bach and Bolton say treating ET itself as a technique was a mistake; it is an approach [ET3]. ISTQB agrees ET can incorporate EP [ISTQB].
- Kaner frames the list as paradigms: for each style ask what it would miss, since one or two styles dominate a tester's thinking [Kaner-GT]. A reference then names, per technique, its strength and its blind spot.
- Coverage is relative: a test's value changes as the product stabilises; a standalone max-value test that passed several builds is barely a test; combine boundaries or put them in a scenario [Kaner-GT].
- Heuristics are fallible and selective: "not every heuristic is applicable to every app"; cherry-pick [Infinum]. Checklists must stay short and updated [ISTQB]. Pairwise as a "best practice" is debunked: no best practices to follow mechanically [Bach-PW].
- Catalogue of test ideas: reusable across projects because faults are cliched; organised by data structure or operation type, not by field [RUP].
- Automation: HTSM tool-supported testing (partial oracles, data generators) [HTSM]; Kaner's high-volume automated testing and state-model tests [Kaner-GT].

[inference] The shared pattern: one page lists each technique with its trigger (what in the story calls for it), its coverage rule, its blind spot and its typical mistake; activities pick by trigger, and the page states that coverage of the technique list is never a goal.

## (3) Fit for an agent tester of one story

[inference] unless a source is given.
- Pays most: EP with ranges and classes read from the requirement [ISTQB]; BVA on ordered partitions the story names [ISTQB]; state transition wherever the story touches a status, retry or resume [ISTQB]; decision tables for the story's combined rules, which also expose requirement gaps [ISTQB]; claims testing (challenge every claim in the story and help text) [HTSM]; risk-based error guessing tied to the change [Kaner-GT]; scenario and flow tests across the story's goal [HTSM].
- Pays when the story sets acceptance criteria: ATDD-style cases that cover the story and "should not go beyond" it [ISTQB]. The catalogue shows QA agents checking ticket acceptance criteria on staging [Standups] and business rules as separate checkable assertions [SDT].
- Pays conditionally: pairwise only with three or more independent factors and a working oracle [Bach-PW]; classification tree for multi-parameter inputs [CTM].
- Rarely pays for one story: statement or branch coverage as a target (needs code, misses omissions) [ISTQB]; full all-transitions over a large state space [Kaner-GT]; high-volume random testing without a partial oracle [Kaner-GT]; mechanically generated combinatorial suites [Bach-PW].
- Guard: LLM test generation depends on precise requirements and needs supervision [arXiv-EP]; LLMs catch common boundary issues but struggle with complex or less common inputs [arXiv-BVA]. A Sber-scale agent can produce 100 green autotests that do not test the product (by summary) [QA-talk].

## (4) Common mistakes

- Boundaries copied from a number in the description (plus or minus one) instead of learning the product: "A junior-school child could do that" [Bolton-BU]. Hidden boundaries live in data types, storage length, time (2038, leap years, DST), upstream and downstream processing, and front-end versus back-end validation [Bolton-BU; Bolton-MoD].
- BVA on unordered partitions [ISTQB]; per-field fixed value lists instead of the field's own range [inference, consistent with ISTQB "ordered partitions" and Bolton-BU].
- Skipping invalid partitions; people "often skip cases that are expected to lead to error messages" [Kaner-GT]; ignoring output domains and secondary dimensions such as length, time, sequence [KP].
- Combining several invalid values in one test, masking defects [ISTQB].
- Testing all states but not all transitions (weaker criterion) [ISTQB].
- Treating pairwise as complete: it may be no better than same-size random sets; seven factors decide value, including your ability to detect a problem [Bach-PW].
- Over-simplified models: failures hard to troubleshoot [Kaner-GT].
- Long, stale checklists [ISTQB]; one or two styles dominating thinking [Kaner-GT].
- Relying on white-box coverage, blind to omissions [ISTQB].

## Sources

- [ISTQB] https://istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf (chapter 4 and release notes, full text extracted)
- [HTSM] https://www.satisfice.com/download/heuristic-test-strategy-model (v6.3 PDF, full)
- [Bach-PW] https://www.satisfice.com/download/pairwise-testing-a-best-practice-that-isnt (full)
- [Kaner-GT] https://kaner.com/pdfs/GoodTest.pdf (full)
- [KP] https://kaner.com/pdfs/kanerPadmanabhanVISTACONDomainTesting.pdf (part)
- [Bolton-BU] https://developsense.com/?p=10966 ("Boundaries Unbounded", full)
- [Bolton-MoD] https://www.developsense.com/articles/2006-10-MasterOfYourDomain.pdf (part)
- [ETD] https://www.developsense.com/resource/et-dynamics3.pdf (part)
- [ET3] https://www.satisfice.com/blog/archives/1509 (part)
- [MoT-club] https://club.ministryoftesting.com/t/five-essential-heuristics-every-tester-should-know/68493 (full)
- [TestRail] https://www.testrail.com/blog/beyond-quick-attacks/ (part)
- [Infinum] https://infinum.com/handbook/qa/testing/heuristics-in-testing (part)
- [RUP] https://home.iscte-iul.pt/~hro/RUPSmallProjects/core.base_rup/guidances/concepts/test-ideas_catalog_D99926DE.html (part)
- [CTM] https://en.wikipedia.org/wiki/Classification_Tree_Method (part)
- [arXiv-EP] https://arxiv.org/abs/2505.09830v1 (abstract)
- [arXiv-BVA] https://arxiv.org/abs/2501.14465v1 (abstract)
- [Kiro] https://giftsofprometheus.com/talks/spec-driven-development-agentic-coding-at-faang-scale-and-quality-al-harris-amazon-kiro (by summary)
- [Fuzz] https://giftsofprometheus.com/talks/fuzzing-in-the-genai-era (by summary)
- [QA-talk] https://giftsofprometheus.com/talks/vyzhivut-li-qa-quality-builder-kto-budet-otvechat-za-kachestvo (by summary)
- [Standups] https://giftsofprometheus.com/talks/agents-don-t-do-standups-building-the-post-engineer-engineering-org (by summary)
- [SDT] https://giftsofprometheus.com/talks/spec-driven-testing-for-agents-with-a-brain-the-size-of-a-planet-steven-willmott-safe-intelligen (by summary)

## Trail

Catalogue queries (giftsofprometheus.com/?q=, hit counts from the page's count line): test design techniques 2; boundary value 1; exploratory testing 2; test design 54; QA agent 21; property-based testing 3; test case generation 24; pairwise 2; testing heuristics 1; AI tester 312; test-dizain (Cyrillic) 19; testirovanie (Cyrillic) 509; test oracle 3; state machine testing 5; fuzzing 9; edge cases 20; test plan 47; test-keisy (Cyrillic) 28; mutation testing 1; equivalence partitioning 0; granichnye znacheniya (Cyrillic) 0. Zero results are valid against positive controls: same request shape returned counts above, and the zero page reads "0 dokladov". The catalogue is AI-engineering; no talk teaches classic test design; five talks opened, read by summary.

Web searches (8): Hendrickson cheat sheet; Bolton hidden boundaries; classification tree method; Exploratory Testing 3.0; Kaner domain testing workbook; LLM BVA/EP studies; Marick test-idea catalogue; Copeland book.

Hosts refused: testobsessed.com (TLS certificate name mismatch); www.ministryoftesting.com (curl 403 Cloudflare; WebFetch DNS not resolved, outside allowed network); web.archive.org (connection closed, no response); agileconnection.com and cmcrossroads.com (403 Cloudflare, so Copeland's book was not read; ISTQB cites Copeland 2004); kiwix.lema.org (401); kaner.com/?p=410 (404).
