# Recon t-10140PKP: writing and keeping test cases craft page, world practice (verbatim scout digest)

Dispatched by the Lead for plan L-415PKP (forge/specs/20261211-stage-task-and-pages-plan.md). Saved verbatim below.

Lead check (two-pass rule), 2026-12-11: the scout's pdftotext copies hold "Tests should be designed to be understandable by other testers, not just the author" (CTAL-TA v3.1.2, scratchpad t-10140PKP-1/ta/ta.txt) and "a test case is a question that you ask of the program" (Kaner 2003, t-10140PKP-1/kaner/good.txt), as quoted.

---

t-10140PKP scout digest: writing and keeping test cases (world practice), mapped to our pages

I wrote nothing to the repo. A copy of this digest is in /tmp/claude-0/s/677096537136/scratchpad/t-10140PKP-1/digest.md, and the source texts are under the same folder (kaner/, ta/, haupt/, smells/, bach/, iso/, web/). The digest is about 2,900 words counted by `wc -w` (URLs included), so it runs over the 2,500 target.

Labels: **read** = I read the full text myself (pdftotext or curl). **fetched** = a WebFetch model's summary of the page. **by summary** = seen only in a search-result summary. Each source has at most one quote of 15 words or fewer.

## 1. Practices (what is done -> why -> the pitfall it prevents -> source)

**What a case is**
- **P1. A case is a question put to the product, and it must be able to reveal something.**
  - Why: its value is the information it gives.
  - Prevents: cases that can only pass, such as a stale regression case run again as ritual.
  - How good a case is depends on the test objective: power, credibility, how easily the result is judged, troubleshooting value, maintainability.
  - "a test case is a question that you ask of the program" [Kaner 2003, read](https://kaner.com/pdfs/GoodTest.pdf)
- **P2. The default parts are preconditions, inputs, actions, expected results and postconditions.**
  - "A set of preconditions, inputs, actions (where applicable), expected results and postconditions" [ISTQB glossary v3.4 via imbus, fetched by curl](https://www.imbus.de/en/glossar/term/test-case)
  - ISO 29119-3:2021 §8.3.3 has identifier, objective, priority, traceability, preconditions, inputs and expected results, with no postconditions. [AS/NZS TOC, by summary](https://store.standards.org.au/product/as-nzs-iso-iec-ieee-29119-3-2022); [ASAM, by summary](https://report.asam.net/test-case)
  - The 29119-3 test procedure (§8.4) holds the start-up, the ordered cases and the stop and wrap-up. [29119-3 preview TOC, read](https://www.vde-verlag.de/iec-normen/preview-pdf/info_isoiecieee29119-3{ed2.0}en.pdf)
  - IEEE 829 (superseded) also had environmental needs, special procedural requirements and inter-case dependencies. [Otago, by summary](https://www.cs.otago.ac.nz/cosc345/lecs/lec22/testplan.htm)
- **P3. An expected result is a predicted, observable behaviour with its source.**
  - 29119-3 defines it as "observable predicted behaviour of the test item under specified conditions". [29119-3 §3.2, read]
  - CTAL-TA adds:
    - explicit pass/fail criteria;
    - the expected result covers data and environment postconditions, not only the screen;
    - a case with no way to judge its result gives "false confidence". [CTAL-TA v3.1.2 §1.4.2, read](https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CTAL-TA_Syllabus_v3.1.2.pdf)

**Level of detail**
- **P4. Choose between a high-level and a low-level case area by area.** [CTAL-TA §1.4.1, read]
  - A low-level case gives the same result when another tester reruns it. It can be audited and it speeds up automation. It costs more to write and maintain, limits the tester's ingenuity and needs a well-defined test basis.
  - A high-level case varies from run to run, which can give better risk coverage, and it can be written early. It is less reproducible and needs a skilled executor.
  - Automating from a high-level case risks "validating the wrong actual results".
  - The glossary says a low-level case has "concrete values" and a high-level case has "abstract" ones. [imbus, fetched by curl]
- **P5. Documentation depth follows risk, regulation, the value it adds and the traceability required.** Some items get test conditions only, as a guide for unscripted testing. [CTAL-TA §1.4.2, read]

**Readable and runnable by someone who did not write it**
- **P6. Write so others can run and review it.** "Tests should be designed to be understandable by other testers, not just the author." Reviewers and auditors must understand them too. [CTAL-TA §1.4, read]
- **P7. Use the domain's words the same way throughout and explain every term.** This prevents two smells:
  - Inconsistent Wording (several names for one concept). [Hauptmann ICSE 2013, read](https://wwwbroy.in.tum.de/publ/papers/ICSE13Hauptmann.pdf)
  - Tacit Knowledge (unexplained terms and abbreviations). [Soares ESEM 2023, read](https://arxiv.org/pdf/2308.01386)

**Structure: start, preconditions, steps, expected results, data**
- **P8. A precondition is a state, never a step.**
  - Soares names the smell "Preconditions as action steps" (Misplaced Precondition). It is detected as a first step that declares the system's state. [Soares, read]
  - Xray keeps preconditions as separate reusable issues, typed like their test. [Atlassian community, by summary](https://community.atlassian.com/t5/Questions/automating-test-case-in-JIRA-Xray/qaq-p/587246)
- **P9. Pair actions with checks.** Each action step has its own check, a step holds one action, and actions and checks stay in their own fields. This prevents four smells. [Soares Table IV, read]
  - Unverified Action: an action with no check.
  - Eager Action: one step holding several actions.
  - Misplaced Action: an action written as a check.
  - Misplaced Verification: a check written as an action.
- **P10. Keep steps short and do not branch.** [Hauptmann, read]
  - Prevents Long Test Steps: "a step's intention is difficult to grasp".
  - Prevents Conditional Tests: if/then logic written in prose is harder to follow and more error-prone.
- **P11. Keep data out of the prose.**
  - Prevents Hard-Coded Values: magic numbers and UI names spread through the text, so one change has no single place to edit. [Hauptmann, read]
  - Test management tools write a case once with parameters and run one instance per combination. Qase allows at most 1,024 combinations per case and uses parameter groups to keep only meaningful sets. [Qase docs, by summary](https://docs.qase.io/general/get-started-with-the-qase-platform/test-cases/test-case-parameters)
  - Azure DevOps has shared parameters. [MS Learn, fetched](https://learn.microsoft.com/en-us/azure/devops/test/share-steps-between-test-cases)
- **P12. State the postconditions and the cleanup:** affected data, the system state and any follow-on triggers. A test procedure ends with a wrap-up that resets the system. [CTAL-TA, read; glossary "test procedure", fetched by curl]

**One purpose per case, and its size**
- **P13. One clear objective per case.**
  - Prevents Ambiguous Tests: "The test is underspecified and leaves room for interpretation." Runs of such a case cannot be compared. [Hauptmann, read]
  - Cucumber recommends 3-5 steps per example; too many steps weaken it as a specification. [Cucumber reference, read](https://cucumber.io/docs/gherkin/reference/)
  - Counterweight: on a stable feature, a combined case may be needed to stay informative. [Kaner, read]

**Independence**
- **P14. Each case runs alone, in any order, with its own setup.**
  - Fold the other case's steps into this case's setup: "use that action as a setup step". [Mendix ATS, fetched](https://docs.mendix.com/appstore/partner-solutions/ats/bp-two-test-case-dependencies)
  - Shuffle the run order to expose hidden dependencies. Otherwise "it's not possible to run just the failing test case in isolation". [Qt/Squish blog, fetched](https://www.qt.io/quality-assurance/blog/finding-fixing-dependencies-between-test-cases)
  - A dependency that cannot be avoided is named at both ends (IEEE 829 [by summary]) or the cases are ordered in a procedure (29119-3 §8.4.6 [read]).

**Naming**
- **P15. The title states the purpose and the condition: object, behaviour, condition.**
  - Example: "Login using an invalid password", not "Failed login".
  - "Each TestCase needs a unique name that explains the purpose of the TestCase." [Tosca best practices, fetched](https://docs.tricentis.com/tosca-2024.1/en-us/content/best_practices/testcases_names.htm)
  - Also [Medium titles, by summary](https://medium.com/practical-software-testing/write-better-test-cases-titles-e2989d614b5b) and [TestMonitor, by summary](https://www.testmonitor.com/blog/how-to-write-effective-test-case-names-with-examples).
  - Prevents titles that force the reader to open the case, and near-duplicates nobody can tell apart.

**Traceability**
- **P16. Link each case to its requirement in both directions.**
  - Why: it shows coverage and the impact of a change, and it supports audits.
  - "Traceability of test cases to requirements can verify that the requirements are covered" [CTFL v4.0.1 §1.4.4, read](https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf)
  - Cases should be "repeatable, verifiable and traceable back to the test basis". [CTAL-TA §1.4.2, read]
  - Arrange the suite like the product. This prevents Badly Structured Test Suite, where it is hard to tell which function a test checks. [Hauptmann, read]

**Case vs checklist vs session charter vs Gherkin**
- **P17. Checklist.** [CTFL §4.4.3, read]
  - Items are questions: "It should be possible to check each item separately and directly."
  - Leave out items a tool can check and items that are really entry or exit criteria.
  - Update the list from defect analysis and keep it short.
  - High-level items give more coverage but less repeatability.
- **P18. Session charter.**
  - A session is "an uninterrupted block of reviewable, chartered test effort". The charter holds a mission and the areas to test; the session sheet records notes, bugs and issues, followed by a debrief. [Bach SBTM 2000, read](https://www.satisfice.com/download/session-based-test-management)
  - Hendrickson's template: "Explore <target> with <resources> to discover <information>". [Medium, by summary](https://medium.com/product-labs/charters-exploratory-testing-and-beyond-87315184f256)
- **P19. When to write a case step by step.** A case is not testing; it is one way of writing testing down. Writing it step by step pays for:
  - a cleanly modelled space of a few variables;
  - an intricate test;
  - several testers who must coordinate;
  - "a set of simple fact checks that must be performed periodically". [Bach & Hodder 2014, read](https://www.satisfice.com/download/test-cases-are-not-testing)
- **P20. Gherkin is one form among several.**
  - Given is the state before, When is the behaviour, Then is the expected change. Then-steps "should be free of side-effects". [Fowler, fetched](https://martinfowler.com/bliki/GivenWhenThen.html)
  - Prefer the declarative style: "Declarative scenarios read better as "living documentation"". The imperative style still suits some contexts. Test each line by asking whether it would change if the implementation changed. [Cucumber better-gherkin, read](https://cucumber.io/docs/bdd/better-gherkin/)
  - Keep the Background short: over 4 lines, move details into higher-level steps. [Cucumber reference, read]

**Upkeep**
- **P21. When a story changes a workflow, update the existing case instead of writing a second one beside it.** [TestLodge, fetched](https://blog.testlodge.com/agile-test-case-management/)
  - "Remember to update the existing test case before pulling it into the sprint"
  - Do not dump every case into one regression bucket.
  - Delete the cases of a removed feature, and schedule upkeep in every sprint.
  - Opposite view: archive retired cases rather than delete them. [TechTarget, by summary](https://www.techtarget.com/it-infrastructure/tip/A-few-simple-strategies-to-reduce-software-test-redundancy)
- **P22. Remove duplicates.**
  - Prevents Test Clones: copy-paste parts blur the intent and multiply upkeep. [Hauptmann, read]
  - One definition of redundant: removing the case leaves fault detection unchanged. [by summary]
  - Coverage analysis also finds duplication. [CTAL-TAE v2.0, read]
- **P23. Reuse instead of copying: shared steps and shared preconditions are edited once.**
  - "Any changes you make appear in every test case where you use the shared steps." [MS Learn, fetched]
  - Qase does the same [by summary]. Xray has no shared steps, so it reuses precondition issues [by summary].
  - Pitfall: a precondition copied into step 1 of every case drifts. [tessl Xray guide, by summary]
- **P24. A regression case loses information value while it keeps passing.** It should be built for reuse, "adequately documented and maintainable", and likely to fail when a change breaks its area. [Kaner, read]

**Smells, usable as a self-check catalogue**
- Hauptmann's 7: Hard-Coded Values, Long Test Steps, Conditional Tests, Badly Structured Test Suite, Test Clones, Ambiguous Tests, Inconsistent Wording.
- Soares' 8 (two of them Hauptmann's): Ambiguous Test, Conditional Test, Eager Action, Misplaced Action, Misplaced Precondition, Misplaced Verification, Tacit Knowledge, Unverified Action.
  - An NLP tool found 13,169 smell occurrences in 2,007 tests.
  - 24 professionals agreed with the catalogue on average 80.7%. [Soares, read]
- Aranda 2024 gives transformations that remove 7 of the smells. [arXiv 2404.16992, by summary]

**giftsofprometheus.com**
- I searched with the site's own `?q=` parameter for "тест-кейс", "test case", "чек-лист", "Gherkin", "BDD" and "тестирование".
- The catalogue is about AI, and no talk is on writing test cases. Two talks are close to the topic. For both, only the summary and the first minute are visible; the rest needs a login.
  - Cichra's BDD talk: "Сценарии Cucumber описывают поведение продукта на человеческом языке и выполняются как код." [fetched](https://giftsofprometheus.com/talks/bdd-adr-prd-wtf-capturing-decisions-for-humans-and-ai-alike-michal-cichra-safe-intelligence)
  - The Playwright talk: test the end result and the public contract; agents write self-confirming tests that keep coverage green. [fetched](https://giftsofprometheus.com/talks/beyond-code-coverage-functionality-testing-with-playwright)

## 2. Already on our pages

- **manual-pass**:
  - the start is stated (build, account, data, screen);
  - steps are written as performed, each observation tied to its step;
  - a step that is impossible is never worked around;
  - personal data is masked;
  - it has the start/step/seen example.
  - It covers the walking side of P6 and P8, not the writing side.
- **check-selection**:
  - a precondition names who gives it;
  - a Then is an observation, not an action, with an oracle from the requirements;
  - an effect is read back over an independent channel;
  - search first, and extend or parametrise before adding;
  - a manual check that changes a shared record says whether it must run alone (part of P14);
  - the self-check "cases one branch apart merged";
  - exploration is planned with a goal, a box and what counts as a finding (close to P18).
- **test-design**:
  - one invalid value per attempt;
  - the same steps with other values are one check with a table of values (P11);
  - the project's own checklist is followed, kept short and grown from the bugs it missed (part of P17).
- **test-code**: the parameter id names the case; independent observations stay visible; each value an assertion reads is set in the test; case identifiers are recognisable. These are the code twins of P11, P14 and P15.
- **regression**: existing test cases are listed by case id as the coverage of a place (the reading side of P16 and P21).
- **exploration**: the first wide look; it has no charter form.
- **Spec part 10, card A32**:
  - L23 is the self-check the case page must carry. A case someone else can follow has:
    - a stated start;
    - each precondition with its giver;
    - each step reachable from the state the step before leaves;
    - an expected result per step;
    - every Then observed, and the requirement observed, not only linked;
    - departures declared;
    - no invented expected result.
  - L24: one full case per check in the form taken; supplied cases kept word for word; a case revised when its check is superseded; written, never run.
  - L6: a `case defect:` return and `case kept:`.
  - L15: `deviation:`.

**New to the factory (no page holds it):** P4/P5 level of detail; P12 postconditions; P13 one purpose and step budget; P14 independence as a rule for cases; P15 naming; P7 domain words; P9/P10 action-check pairing and no branching; P17-P20 choosing a form; P21-P24 upkeep; the smell catalogue.

**Tensions for the designer**
- (a) Cucumber says an outcome should be an observable output, not a database record. Our check-selection page requires reading stored state back. Our rule holds; a Gherkin Then would name the user-visible or API read-back.
- (b) TestLodge says delete retired cases; TechTarget (by summary) says archive them. The project's practice decides.
- (c) Kaner allows a combined case on a stable area, against one purpose per case. Card A32 already allows a combined check when each outcome is observable and each failure can be told apart.

## 3. Candidate outline for `test-case.md`

1. Outcome: every check has a case someone else can follow, in the form taken, kept current.
2. Form and place first: the project's case form, test management tool and location win. The default parts are those of P2: id, title, objective, requirement, level and mode, start, preconditions with giver, data, steps with expected results, postconditions and cleanup.
3. Level of detail: high-level or low-level by risk, executor and automation (P4, P5).
4. Start state and preconditions: a state with its giver; shared ones are referenced, not copied (P8, P23).
5. Steps and expected results: one action per step, each with an observable check; no branching; short steps; every obligation's Then observed (P9, P10, P3; L23).
6. Data: parameters or a table, invalid values one at a time (P11; link to test-design).
7. One purpose and size: a step budget, and when combining is allowed (P13).
8. Independence: runs alone and in any order; a forced order named at both ends (P14).
9. Title and words: object, behaviour, condition; domain words used the same way; no tacit terms (P15, P7).
10. Traceability: requirement and check ids, the requirement observed and not only linked; the suite arranged like the product (P16).
11. Case, checklist, charter or Gherkin: when each serves; Gherkin declarative with a short Background (P17-P20).
12. Upkeep: update rather than add; revise on a superseded check; merge duplicates; retire as the project does; shared steps (P21-P24; L24, L6).
13. How checked: L23 plus the smells, asked as questions.
14. Examples: a weak and a good low-level case on the seat-booking form; a misplaced precondition; an eager action; an ambiguous title.

## 4. Trail

**Queries:**
- giftsofprometheus `?q=` with ten terms;
- the 29119-3 test case fields;
- the ISTQB glossary test case definition;
- CTAL-TA high-level and low-level cases;
- "Manual tests do smell" and Hauptmann "Hunting for smells";
- Xray Pre-Condition;
- Hendrickson's charter;
- TestRail effective test cases;
- Qase shared steps and parameters;
- Bach and Bolton/Hodder on test cases;
- IEEE 829 test case specification;
- test case maintenance, independence and title naming.

**Read (sections used):**
- Kaner 2003;
- CTFL 4.0.1 §1.4 and §4.4;
- CTAL-TA v3.1.2 §1.4;
- the CTAL-TAE v2.0 passage on duplication;
- Hauptmann 2013 and Soares 2023;
- Bach & Hodder 2014 and Bach's SBTM;
- the 29119-3 preview (TOC and §3);
- the Cucumber reference and better-gherkin pages;
- imbus glossary entries (5 terms).

**Fetched:** the giftsofprometheus home page and 2 talks; MS Learn; Fowler; Mendix; Qt; TestLodge; Tosca.

**Not reached:**
- TestRail: bot check, then 403;
- Xray docs: empty page;
- the Atlassian preconditions article: title only;
- Ministry of Testing and O'Reilly *Explore It!*: 403;
- the Google Testing on the Toilet naming post: body not visible;
- CTAL-TA v4.0: the download was HTML, so I used v3.1.2, which covers the same topic;
- the body of 29119-3: paywalled;
- IEEE 829, Qase and Aranda: by summary only.

**Line to verify:** in /tmp/claude-0/s/677096537136/scratchpad/t-10140PKP-1/ta/ta.txt (CTAL-TA v3.1.2 §1.4), "Tests should be designed to be understandable by other testers, not just the author." I checked it there by grep: 1 match.

snag: TestRail and Xray docs block automated fetching -> the vendor practice rests on MS Learn, Qase (by summary) and community posts -> accept that, or fetch them through a tier with a browser.
