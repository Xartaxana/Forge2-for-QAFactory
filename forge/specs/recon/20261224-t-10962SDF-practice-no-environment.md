# t-10962SDF digest: testing one change with no running environment

Scope: a tester agent has the repository, the requirements and a shell, but no running product, for ONE change or story. Web reachable on 2026-12-24. Lines tagged `synthesis` are inference, not a source claim; `[Sn]` points to Sources; every `[Sn]` URL is listed under Trail as fetched.

## Sources

- S1 ISTQB CTFL syllabus v4.0.1 (2024). https://istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf Read: 1.2.3, 1.3, ch. 3, black-box/white-box, 4.3.3, 4.4.3.
- S2 ISTQB CTFL syllabus 2018 v3.1.1 (older, superseded), ASTQB copy. https://astqb.org/assets/documents/CTFL-2018-Syllabus.pdf Read: 3.2.4 review techniques.
- S3 ISTQB Advanced Test Analyst v3.1.2 (2021). https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CTAL-TA_Syllabus_v3.1.2.pdf Read: 5.2 checklists.
- S4 SWEBOK KA Software Testing (wiki copy). https://swebokwiki.org/Chapter_4:_Software_Testing Read: definition of testing, static vs dynamic.
- S5 SWEBOK KA Software Quality (wiki copy). https://swebokwiki.org/Chapter_10:_Software_Quality Read: reviews, desk checks, code reading.
- S6 NASA SWEHB SWE-087, peer reviews. https://swehb.nasa.gov/display/SWEHBVD/SWE-087+-+Software+Peer+Reviews+and+Inspections+for+Requirements%2C+Plans%2C+Design%2C+Code%2C+and+Test+Procedures Read: rationale, checklists.
- S7 Google eng-practices, what to look for in a review. https://google.github.io/eng-practices/review/reviewer/looking-for.html
- S8 SWE at Google ch. 20, static analysis. https://abseil.io/resources/swe-book/html/ch20.html
- S9 SWE at Google ch. 13, test doubles. https://abseil.io/resources/swe-book/html/ch13.html
- S10 SWE at Google ch. 14, larger testing. https://abseil.io/resources/swe-book/html/ch14.html
- S11 Google Testing Blog, Hermetic Servers (2012). https://testing.googleblog.com/2012/10/hermetic-servers.html
- S12 Fowler, The Practical Test Pyramid (by H. Vocke). https://martinfowler.com/articles/practical-test-pyramid.html Read: narrow integration tests.
- S13 Fowler, Contract Test. https://martinfowler.com/bliki/ContractTest.html
- S14 Pact docs, How Pact works. https://docs.pact.io/getting_started/how_pact_works
- S15 Testcontainers, Getting Started. https://testcontainers.com/getting-started/
- S16 WireMock, Record and Playback. https://wiremock.org/docs/record-playback/
- S17 Prism README (mock server, validation proxy for OpenAPI). https://raw.githubusercontent.com/stoplightio/prism/master/README.md
- S18 Spectral README (linter for API descriptions). https://raw.githubusercontent.com/stoplightio/spectral/develop/README.md
- S19 Semgrep, testing rules. https://semgrep.dev/docs/writing-rules/testing-rules
- S20 PIT mutation testing. https://pitest.org/
- S21 TypeScript handbook, The Basics. https://www.typescriptlang.org/docs/handbook/2/basic-types.html
- S22 mypy home page. https://mypy-lang.org/
- S23 GitLab review apps. https://docs.gitlab.com/ci/review_apps/
- S24 Vercel environments. https://vercel.com/docs/deployments/environments
- S25 GitHub Codespaces, about. https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces
- S26 Barr et al., The Oracle Problem in Software Testing: A Survey. https://web.eecs.umich.edu/~weimerw/2018-481/readings/testoracles.pdf Read: intro, oracle classes.
- S27 OWASP, Source Code Analysis Tools. https://owasp.org/www-community/Source_Code_Analysis_Tools

## The definitions (checked twice)

- [S1 3.1] "In contrast to dynamic testing, in static testing the software under test does not need to be executed." Work products are examined by hand (reviews) or by a tool (static analysis). Re-checked against a second source [S4]: "Dynamic: ... testing always implies executing the program on selected inputs"; static techniques are "different from and complementary to dynamic testing". Terminology note [S4]: some communities also call static techniques "testing".
- [S1 3.1.3] "Static testing finds defects directly, while dynamic testing causes failures from which the associated defects are determined through subsequent analysis".
- [S1 1.2.3] Errors (human) produce defects, "which in turn may result in failures"; a failure is what an EXECUTED system does wrong. Some defects only fail "in specific circumstances", some never.
- synthesis: so with nothing running a tester can report defects (and risks, questions) but cannot report an observed failure of the product.
- Disagreement: [S5] calls code reading static, yet notes experienced engineers "may execute the code as they read through it", and that simulation and model analysis "may be considered dynamic". [S1 4.3.3] counts dry runs of code as white-box technique used in static testing. synthesis: a mental dry run is static; never report it as execution.

## Practices worth carrying

1. Before accepting "no environment", look for one: a per-branch or per-merge-request review app may already exist or be configurable ("Eliminating the need for local setup"). [S23] Preview deployments, when the project has them, are made on push to a non-production branch. [S24] A cloud dev environment can be defined by config committed in the repository. [S25]
2. Ask what CAN run here: run external dependencies locally ("spin up a local MySQL database") or "build and run a fake version"; if a third-party service cannot run locally, use a dedicated test instance. "Avoid integrating with the real production system in your automated tests." [S12]
3. Where containers are available, run the real database or broker in a throwaway container: isolated, no shared-data pollution; in-memory stand-ins "may not have all the features" and behave differently. [S15]
4. Order of trust for a dependency: real implementation first; a double only where the real one cannot serve. A stub cannot guarantee it matches the real contract. A fake should be tested by the same contract tests against both sides. [S9]
5. A recorded answer (record and playback) is a source for a double, but it is a snapshot of one day; refresh and compare against the real side when it is reachable. [S16] [S13] [S10]
6. Contract checks: a consumer test proves the consumer builds the request and handles the expected answer against a mock; only provider verification replays it against the real provider. One half alone is not the contract. [S14]
7. With a published API description and no service: lint the description with a ruleset [S18]; serve a mock from it for the client side [S17]. Checking the real implementation against it needs the implementation running (validation proxy). [S17]
8. Review the requirement first: inconsistencies, ambiguities, contradictions, omissions are typical static finds; also "missing tests for an acceptance criterion". [S1 3.1.3] An untestable requirement ("very user friendly") is itself a defect. [S3 5.2.1]
9. Review by a named technique, not by drifting: checklist (questions from known defect types, still look outside it), scenario / dry run along expected usage (watch for missing features), perspective-based (read as user, tester, operations and PRODUCE the derived thing, e.g. draft acceptance tests from the requirement). [S2 3.2.4] CTFL v4 names checklist- and scenario-based reviewing as examples. [S1 3.2.2]
10. Review all the work products, not only the code: requirements, design, code, test cases, contracts, models [S1 3.1.1]; NASA asks peer review of requirements, plans, design, code and test procedures, with a checklist per product. [S6]
11. In code, read every line of the assigned change and the surrounding file and system; if a part cannot be understood or judged, say which parts were reviewed. [S7]
12. Think hard by reading where running is weak anyway: concurrency (races, deadlocks "very hard to detect by just running the code"), rarely executed or hard to reach paths, error handling. [S7] [S1 3.1.3] [S6]
13. Review in small chunks. [S1 3.2.5]
14. Run static analysis, type check, lint and build, and state what each proves: analysis finds classes of defects without executing [S8]; TypeScript types "never change the runtime behavior of your program" [S21]; mypy is an optional compile-time checker [S22]. synthesis: a clean build or type check says the code is consistent for that tool, not that the behaviour meets the requirement.
15. Know a tool's blind spots: SAST poorly finds authentication, access control, crypto misuse and configuration problems, has many false positives, often needs buildable code. [S27]
16. Treat configuration and launch scripts as part of the change; unit tests do not see them, and Google reports configuration changes as the top cause of its major outages. [S10]
17. Review the change's tests: will they fail when the code is broken; are assertions simple and useful. [S7]
18. Run the unit tests that exist: they are the fast layer with doubles at the edges [S12]; they cover code inside one binary, not how it is deployed and configured. [S10]
19. Prepare tests early: reviewing the basis lets testers "prepare those tests earlier". [S2 3.2.5] synthesis: for the moment an environment appears, keep cases with preconditions, data and expected results, scripts marked "not run", and the one command or credential each waits for.
20. synthesis: logs, traces, screenshots or a demo supplied by another person are evidence about THEIR build and moment; record who, when, which version. ([S7] suggests a developer demo for user-facing changes that are hard to judge from code.)

## The four depths, when nothing runs

A quick look:
- synthesis: read the requirement and the diff; name what the change touches, what could run here, what would be needed to run the rest; run the existing build or lint if one command does it.
- An informal review has no defined process and aims at detecting anomalies. [S1 3.2.4]

A manual check (a desk check, not a manual test):
- Desk checks and walkthroughs are recognised, the least or less formal review types. [S5]
- synthesis: for each requirement line, walk the code path that should satisfy it, with concrete values (dry run), including the error and empty branches; record requirement, path read, verdict "found / nothing found / cannot tell".
- Scenario / dry run over expected usage [S2 3.2.4]; checklist pass [S3 5.2]; perspective passes [S2 3.2.4].

Written test cases:
- Black-box cases are derived from the specification, not the internal structure [S1 4.2], synthesis: so they can be written with nothing running. Deriving draft acceptance tests from a requirement also tests the requirement. [S2 3.2.4]
- synthesis: each case is marked "not executed"; a UI locator, message text or data id never seen is marked as an assumption to confirm.

Autotests:
- Without the product: unit tests and narrow tests against local or faked dependencies can run [S12]; tests on a hermetic (single machine, no network) system are possible where the product was designed for it. [S11]
- synthesis, three honest states, never merged: (a) written and run against the real code or a real local dependency; (b) written and run against a double only; (c) written, not run (compiles / collects only, if checked).
- A record/replay setup still needs a real run to record; a test whose requests changed cannot pass on old recordings. [S10]

## Where the expected behaviour comes from

- From the requirement and other specifications. Black-box testing "is specification-based and derives tests from documentation not related to the internal structure of the test object". [S1]
- Reading the implementation cannot show what is missing: if software does not implement a requirement, white-box testing "may not detect the resulting defects of omission". [S1 4.3.3] It does help where the specification is vague or outdated. [S1 4.3.3]
- The "test oracle problem" is telling correct from incorrect behaviour [S26]; oracles may be specified, derived from other artefacts (e.g. a previous version), or implicit (e.g. crashes), else a human judges. [S26]
- synthesis: the code under review says what it does; an expected value copied from it can only agree with it. A silence or contradiction is a question, not a guess. (Shipped rule already: requirements.md, see Overlap.)

## Positive control: show the static method can fail

- A linter or analysis rule: keep a known-bad line it must report and a known-good line it must not (Semgrep annotations `ruleid:` against false negatives, `ok:` against false positives). [S19]
- Tests that could run: seed faults and see them fail; a surviving mutant means the tests did not notice. [S20] Also ask whether the tests fail when the code is broken. [S7]
- A fake or double: run the same contract tests against it and the real side. [S9] Without the real side this control is open: say so. synthesis
- synthesis: a contract or schema lint: break a copy of the description on purpose and see the check report it; a clean result from a check never seen failing (wrong path, empty rule set, zero files) proves nothing.
- synthesis: a review checklist: apply it to a known defect of this project (a past bug's diff) and see it caught; also print what was actually scanned (file list, count).
- Do the seeding on a copy, never on the change itself. synthesis

## Limits that need the person's word

- synthesis: starting the product or a dependency locally with real credentials; `vercel env pull` for instance writes project environment variables into a local file [S24].
- Pointing a local build or a test at a shared or production service. Sources: prefer a test instance; if production is unavoidable, tell the suppliers and be extra careful [S13]; avoid production in automated tests [S12]; shared environments let tests collide with other use, and production risks end-user impact. [S10]
- synthesis: installing tooling or pulling container images, adding a linter or a test dependency to the project, creating a cloud or preview environment that costs money or publishes code, pushing a branch to trigger a preview.
- synthesis: asking for access or an environment is allowed at any time and is the first move; waiting silently or routing around is not.

## False conclusions to avoid

Never provable with no environment:
- "Works", "tested", "passes", "no failures": a failure appears only in execution [S1 1.2.3]; code that was read was not run; a written test was not executed. synthesis
- "No defects": testing "shows the presence, not the absence of defects". [S1 1.3] The same applies to a review that found nothing. synthesis
- A green against a double is not a green against the real side: a double may differ from the real one [S9]; contract drift is found only by running against the real service [S13].
- A consumer contract test alone does not show the provider conforms. [S14]
- A clean analyser run is not "secure": tools find a relatively small share of security flaws. [S27]
- A type check or build is not runtime behaviour. [S21] synthesis
- Performance, load, deployment, configuration, how a screen is perceived: judged only on something running. [S1 3.1.3 for performance efficiency; S10 for load and config; rest synthesis]

Honest report lines (synthesis; words to be fitted to report.md):
- "Reviewed, found: <defect>, in <file/requirement>."
- "Reviewed, nothing found: read <list>, against <requirements>, with <technique>; not read <list>."
- "Not run: <check>, because <what is missing>; would run when <what>, by <whom>."
- "Run against a double only: <side> replaced by <double>, answers sourced from <source>; real side unchecked."
- "Written, not executed."

## Overlap with shipped pages (point at them, do not restate)

- stand.md: "A blocked area is stopped and reported with the concrete list of what is missing. It is never routed around and never skipped silently"; "a check run on another stand allowed for it ... is no routing around"; "A block names its owner and the change that ends it"; "Only the person's explicit word to defer turns a block into a tracked deferral". Its example of a block gives Owner, Remedy, Tried.
- test-doubles.md: "Keep at least one check without the double for each substituted side ... where no stand reaches it, that side is said unchecked and handed on"; "A request the double does not know never gets success"; "Every answer a double gives has a named source ... Nothing that stands on invention, common logic or the product's own code"; "A fake has its own checks ... run against both"; "Change one answer of the double: does its check go red?".
- manual-pass.md: "nothing reported as checked that did not run"; a hand check is "walked live by you as a user would" (so a desk check is NOT a manual pass; synthesis: the new page needs its own word for it); "A step impossible in the product is never worked around".
- automate.md: a check "written, run by a person on the stand that has the clock (this stand cannot run it)".
- report.md: "Keep three things apart: proven (a test green and shown to catch a failure), reviewed only (...), not proven (not run, not run to the end, or no oracle)"; "\"not run on this stand, and why\" says more than silence".
- requirements.md: "no expected value came from the code"; "Code and existing tests are observations and candidates only"; "did not run, and why" ("A skip is never your own call").
- impact-analysis.md: "Each place carries its evidence"; a green build is not the change's bound; unknown-to-search is named.
- levels.md: "A level comes from the execution boundary"; "a candidate test whose boundary you cannot establish is a named gap".
- test-code.md / test-case.md: probe by breaking; "You write and never run".
- Gap these pages leave (synthesis): review techniques as a depth of checking, the order "get an environment, run what can run, review, prepare", positive control for static tools, and the wording of review-only results.

## Trail

Queries (WebSearch): "Google testing blog static analysis hermetic test environments hermetic servers"; "perspective-based reading checklist-based scenario-based review techniques ISTQB Advanced Test Analyst syllabus reviews"; "test oracle do not derive expected results from the code under test; specification is the source of expected behaviour (SWEBOK OR test oracle problem survey)".

Fetched with curl and read (the parts named under Sources), S1..S27 in order:
- https://istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf
- https://astqb.org/assets/documents/CTFL-2018-Syllabus.pdf
- https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CTAL-TA_Syllabus_v3.1.2.pdf
- https://swebokwiki.org/Chapter_4:_Software_Testing
- https://swebokwiki.org/Chapter_10:_Software_Quality
- https://swehb.nasa.gov/display/SWEHBVD/SWE-087+-+Software+Peer+Reviews+and+Inspections+for+Requirements%2C+Plans%2C+Design%2C+Code%2C+and+Test+Procedures
- https://google.github.io/eng-practices/review/reviewer/looking-for.html
- https://abseil.io/resources/swe-book/html/ch20.html
- https://abseil.io/resources/swe-book/html/ch13.html
- https://abseil.io/resources/swe-book/html/ch14.html
- https://testing.googleblog.com/2012/10/hermetic-servers.html
- https://martinfowler.com/articles/practical-test-pyramid.html
- https://martinfowler.com/bliki/ContractTest.html
- https://docs.pact.io/getting_started/how_pact_works
- https://testcontainers.com/getting-started/
- https://wiremock.org/docs/record-playback/
- https://raw.githubusercontent.com/stoplightio/prism/master/README.md
- https://raw.githubusercontent.com/stoplightio/spectral/develop/README.md
- https://semgrep.dev/docs/writing-rules/testing-rules
- https://pitest.org/
- https://www.typescriptlang.org/docs/handbook/2/basic-types.html
- https://mypy-lang.org/
- https://docs.gitlab.com/ci/review_apps/
- https://vercel.com/docs/deployments/environments
- https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces
- https://web.eecs.umich.edu/~weimerw/2018-481/readings/testoracles.pdf
- https://owasp.org/www-community/Source_Code_Analysis_Tools

Fetched, gave nothing used: https://owasp.org/www-project-code-review-guide/ (landing page, no guidance text); https://docs.pact.io/ ; https://testcontainers.com/ ; https://wiremock.org/docs/ ; https://learn.openapis.org/ ; https://docs.gitlab.com/ci/environments/ ; https://sre.google/sre-book/testing-reliability/ ; https://martinfowler.com/bliki/SelfInitializingFake.html (only a fake's recorded data going stale, covered by S13/S16); https://mypy.readthedocs.io/en/stable/getting_started.html ; https://google.github.io/eng-practices/review/reviewer/standard.html

Refused or failed:
- https://github.com/stoplightio/spectral : 403; raw README used.
- https://github.com/OWASP/www-project-code-review-guide : 403; not replaced.
- https://www.istqb.org/wp-content/uploads/sdm-uploads/ISTQB-CTAL-TA-Syllabus-v4.0-EN-4.pdf : 403; v3.1.2 used.
- https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_2018_v3.1.1.pdf : 404; ASTQB copy used.
- https://docs.stoplight.io/docs/spectral/674b27b261c3c-overview and https://glossary.istqb.org/en_US/term/static-testing : JavaScript only, no text.

## Not done

- ISTQB glossary wording not read; syllabus text used instead.
- ISO/IEC 20246 and IEEE 1028 (review standards) not fetched; only what S1 and S5 say about them.
- OWASP Code Review Guide book (PDF) not read.
- No source found for how to use production logs supplied by others, or for honest report wording with no environment: practices 19-20 and the report lines are synthesis.
- Preview-environment sources are vendor docs for three vendors only.
