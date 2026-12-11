# Recon t-10137PKP: tester activities in world practice, mapped to our craft pages

Scout digest saved verbatim by the Lead. Lead's check under the digest.

---

t-10137PKP scout digest: tester activities in world practice, mapped to our pages

Nothing was written to the repo. Downloaded PDFs (about 6 MB) and their text are in /tmp/claude-0/s/677096537136/scratchpad/t-10137PKP-1. LO = learning objective; LO ids are quoted from the syllabus PDFs I converted with pdftotext.

## 1. Catalogue of activities (activity, what it produces, goal; project kind; source)

**General (all project kinds)**
- A1 Static review of requirements, stories and acceptance criteria (FL-3.2.x, FL-4.5.x) -> review findings and agreed acceptance criteria -> catch defects before code exists. [CTFL v4.0.1](https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf)
- A2 Risk-based test planning, estimation, entry/exit criteria, prioritization (FL-5.1.3-5.1.5, FL-5.2.x; TM-1.3.x, TM-2.2.x) -> test plan, risk register, estimate -> spend effort where loss is largest. CTFL; [CTAL-TM v3](https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CTAL-TM_Syllabus_v3.0_zKjKsaN.pdf)
- A3 Test strategy and approach selection (TM-1.4.2; "Use the S.M.A.R.T. goal methodology to define measurable test objectives", TM-1.4.3) -> strategy document -> one agreed approach per context. CTAL-TM
- A4 Monitoring, control and metrics, test progress reports (TM-2.1.x; TAE-6.1.3) -> status report and dashboard -> a decision on whether to continue or release. CTAL-TM; [CTAL-TAE v2](https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CTAL-TAE_Syllabus_v2.0.pdf)
- A5 Test completion and release readiness (TM-1.1.3) -> completion report and go/no-go input -> a release decision. CTAL-TM
- A6 Defect-process design, defect classification and statistics (TM-2.3.1, TM-2.3.5, TM-2.3.6) -> defect workflow and trend analysis -> process improvement. CTAL-TM
- A7 Retrospectives and test-process improvement (TM-1.5.4; FL-2.1.6) -> improvement actions. CTAL-TM
- A8 Tool evaluation and selection (TM-1.6.3; TAE-2.2.1, TAE-2.2.2) -> evaluation report and pilot -> the right tool for the system under test. CTAL-TAE
- A9 Test-automation architecture and framework design: layering, patterns, keyword or data-driven (TAE-3.1.x; TTA-6.1.2, TTA-6.1.4) -> a framework (TAS/TAF) -> maintainable automation. CTAL-TAE; [CTAL-TTA v4](https://www.istqb.org/wp-content/uploads/2024/11/ISTQB-CTAL-TTA_Syllabus_v4.0.pdf)
- A10 Automation pilot, deployment and maintenance, restructuring testware after product changes (TAE-4.1.1, TAE-4.3.1, TAE-8.1.3) -> deployed suite. CTAL-TAE
- A11 Tests in CI/CD pipelines and testware configuration management ("Apply test automation at different test levels within pipelines", TAE-5.1.1; TAE-5.1.2; FL-5.4.1) -> pipeline stages and gates -> fast feedback. CTAL-TAE; [Fowler, Practical Test Pyramid](https://martinfowler.com/articles/practical-test-pyramid.html)
- A12 Verifying the automation itself: environment set-up, "Identify where test automation produces unexpected results" (TAE-7.1.1-7.1.4), static analysis of test code -> a trusted suite. CTAL-TAE
- A13 Flaky-test triage: rerun policy for tests marked flaky -> a flaky list and quarantine. The Google blog page showed only its comments, which say "rerun mechanism is only used for tests that are marked as flaky"; the article body was not visible, and I have no Google number on flakiness. [Google Testing Blog](https://testing.googleblog.com/2016/05/flaky-tests-at-google-and-how-we.html)
- A14 Analysis of automation result data to improve the suite (TAE-6.1.2, TAE-8.1.1) -> trends and candidates for deletion or fixing. CTAL-TAE
- A15 Test data management: small isolated data sets, each test creates its own state, masking, no full prod copies ("Unit tests should not depend on external data.") -> data sets and generators -> repeatable, lawful tests. [DORA TDM](https://dora.dev/capabilities/test-data-management/). ISO 29119-2:2021 has a "Test environment and data management process" (by summary).
- A16 Test environment set-up and maintenance (29119-2 ES1/ES2 and ED1, by summary; HTSM "Equipment & Tools", by summary) -> a working stand. [29119-2 preview](https://standards.iteh.ai/catalog/standards/iso/73fff262-e1d4-40f7-8011-c733c462a3b6/iso-iec-ieee-29119-2-2021)
- A17 Test doubles, fakes and service virtualization (WireMock for third parties) -> stubs and a mock server -> tests independent of external availability. Fowler; [AT*SQA API syllabus](https://atsqa.org/assets/documents/API-Testing-Syllabus.pdf) names "API mock"
- A18 Contract testing, consumer-driven ("a technique for testing an integration point"; a pact file verified by the provider) -> contracts and provider verification -> deploy without breaking consumers. [Pact docs](https://docs.pact.io/); Fowler
- A19 Test impact analysis and regression test selection ("analyzing the call-graph of the source code to work out which tests should be run") -> a test-to-code map and a selected subset. [Fowler TIA](https://martinfowler.com/articles/rise-test-impact-analysis.html)
- A20 White-box coverage: statement, decision, MC/DC (TTA-2.2-2.5) -> coverage report. MC/DC is the norm in safety-critical work. CTAL-TTA
- A21 Static and dynamic code analysis: control/data flow, memory leaks (TTA-3.2.x, TTA-3.3.1) -> anomaly list. CTAL-TTA
- A22 Mutation testing / fault seeding (TTA-6.2.1; "The higher the percentage of mutants killed, the more effective your tests are.") -> mutation score and surviving mutants. [Stryker](https://stryker-mutator.io/docs/)
- A23 NFR testing besides the planned six: reliability (TTA-4.4), maintainability (TTA-4.6), portability and installability (TTA-4.7; MAT-3.1.1), coexistence (TTA-4.8), usability (MAT-3.1.5). CTAL-TTA; [CT-MAT](https://www.istqb.org/wp-content/uploads/2024/11/ISTQB-CT-MAT_Syllabus_v1.0_2019.pdf)
- A24 Model-based testing (TTA-6.2.4) -> a model and generated tests. CTAL-TTA
- A25 Chaos / resilience experiments: baseline, hypothesis, injected failures, falsification ("the discipline of experimenting on a system") -> a verdict on resilience. Backend/distributed systems. [principlesofchaos.org](https://principlesofchaos.org/)
- A26 Testing in production: synthetic monitoring, canaries, telemetry as oracle (by summary) -> probes and canary criteria. SaaS/web. [Honeycomb](https://www.honeycomb.io/blog/testing-in-production) (by summary)
- A27 Visual regression: baseline screenshots, threshold, baselines tied to the platform -> baseline images and diff reports. Web/mobile UI. [Playwright snapshots](https://playwright.dev/docs/test-snapshots)
- A28 Maintenance testing and its triggers: migration, retirement, environment change (FL-2.3.1) -> a maintenance test scope. CTFL

**Web / mobile**
- A29 Mobile device features: interrupts ("Prepare tests for an app using typical mobile device interrupts", MAT-2.1.7), permissions, power, notifications, connectivity, screen sizes (MAT-2.x). CT-MAT
- A30 App-store approval readiness (MAT-3.2.2), field testing (MAT-3.2.1), device lab, emulator vs real device (MAT-4.3, MAT-4.4) -> lab plan and store checklist. CT-MAT
- A31 Using mobile analytics as test input (MAT-1.1.1) -> usage-weighted priorities. CT-MAT

**API / backend**
- A32 API functional testing (TTA-2.7.1), plus A17, A18 and A25; API dependencies inside automation infrastructure (TAE-5.1.3). CTAL-TTA, CTAL-TAE
- A33 Database / data migration testing: counts, then hashes and aggregates, schema and rule checks, rehearsed rollback, risk-tiered sampling (by summary) -> reconciliation report and go/no-go. [Airbyte](https://airbyte.com/learn/validate-data-integrity-after-migration) (by summary). The Ministry of Testing migration article returned 403.

**Data and ML**
- A34 Data-pipeline tests: unique, not_null, accepted_values, relationships ("Data tests return a set of failing records.") -> data assertions in CI. [dbt](https://docs.getdbt.com/docs/build/data-tests)
- A35 ML: dataset quality and labelling (CT-AI ch. 4), choosing metrics/confusion matrix (ch. 5), bias testing (8.3), concept drift (7.6), test oracles, metamorphic, back-to-back and A/B (8.7, 9.3-9.5), adversarial/poisoning (9.1) -> evaluation report and drift monitors. [CT-AI v1.0](https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CT-AI_Syllabus_v1.0_mghocmT.pdf)
- A36 Production-readiness rubric: 28 tests on data, model, infrastructure and monitoring (by summary). [ML Test Score](https://research.google/pubs/pub46555/)
- A37 Agents write tests from a coverage report; an LLM judge rejects PRs that touch prod code or disable tests -> generated tests and rejected PRs. [Duolingo talk, giftsofprometheus.com](https://giftsofprometheus.com/talks/225-000-lines-of-tests-written-and-merged-by-agents). A second talk warns "агент может сгенерировать 100 зелёных автотестов, которые не проверяют продукт". [talk](https://giftsofprometheus.com/talks/vyzhivut-li-qa-quality-builder-kto-budet-otvechat-za-kachestvo)

**Embedded**
- A38 MIL/SIL/HIL benches, fault insertion on signals and buses, timing on the real controller (by summary) -> bench test results. [NI HIL](https://www.ni.com/en/solutions/transportation/hardware-in-the-loop/what-is-hardware-in-the-loop-.html) (by summary)

**Games**
- A39 Testing game mechanics (client vs server), state after resume (GaMe 2.1, 2.2.4), graphics, sound, level design, controllers, game localization. [CT-GaMe](https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CT_GaMe_Syllabus_v1.0.1_LtrKuyi.pdf)
- A40 Platform certification compliance (XR/TRC/Lotcheck): a compliance matrix mapping requirements to cases (by summary). [Xbox cert](https://learn.microsoft.com/en-us/gaming/gdk/_content/gc/policies/xr/xr003) (by summary)

**Regulated (medical, automotive, avionics)**
- A41 A traceability matrix of requirement, hazard/risk control and test; re-verification evidence on change; documentation depth by safety class (IEC 62304 5.1.1, by summary) -> matrix and verification records -> audit and approval. [Jama 62304](https://www.jamasoftware.com/requirements-management-guide/medical-devices/iec-62304/) (by summary). ISO 26262 recommends fault injection (by summary).

## 2. Mapping to our 15 pages and the 6 planned NFR pages

| Activity | Status |
|---|---|
| A1 | covered by requirements (plus questions-to-person) |
| A2 | partly: check-selection grounds the change, but there is no test plan, estimate or exit criteria |
| A3, A6, A7, A8, A14, A24, A36 | not covered |
| A4 | partly: report |
| A5 | partly: report (no go/no-go readiness) |
| A9, A10 | partly: test-code and automate (use the project's framework; building one is not covered) |
| A11 | not covered (stand is about where checks run, not the CI pipeline) |
| A12 | partly: test-code ("tests that can fail") |
| A13 | partly: red-analysis (no flaky policy or quarantine) |
| A15 | partly: stand ("own data, clean up") |
| A16 | partly: stand |
| A17 | partly: automate ("each substituted side names a mock"); building a mock server is not covered |
| A18 | not covered |
| A19 | partly: check-selection and regression (impact from the change, no TIA map) |
| A20, A21 | partly: levels and test-design; MC/DC and static analysis are not covered |
| A22 | partly: test-code probes a mutated line; no mutation runs or score |
| A23 | the planned six cover perf, security, a11y, privacy, l10n, compat; reliability, usability, installability, maintainability are not covered |
| A25 | not covered |
| A26 | not covered |
| A27 | partly: compatibility (planned) |
| A28 | partly: regression |
| A29 | partly: compatibility, performance and manual-pass; interrupts, permissions and battery are not covered |
| A30 | not covered |
| A31 | not covered |
| A32 | partly: levels and test-code |
| A33, A34, A35, A38, A39, A40 | not covered |
| A37 | partly: test-code critic criteria |
| A41 | partly: requirements (each sentence has a home); no regulated trace matrix |

## 3. Not covered: candidate craft pages

1. **contract-and-integration**: contracts, provider verification, versioning. This is an owner example (A18), and many API projects depend on it.
2. **test-doubles / service virtualization**: building a mock server or fakes and checking them against the real service (A17). Owner example: a mocking system.
3. **framework-building**: architecture, layers, patterns, pilot, maintenance (A9, A10, A12). Owner example; our pages assume the framework exists.
4. **ci-pipeline-for-tests**: stages, gates, selection by test impact, testware configuration management (A11, A19).
5. **suite-health**: flaky triage and quarantine, result-trend analysis, deletion, mutation score (A13, A14, A22).
6. **test-data**: generation, masking, subsetting, isolation (A15). Today stand holds only one line on it.
7. **impact-analysis (blast radius)**: a call-graph or dependency map from the change to risks and tests (A19, A28). Owner example; check-selection is only partial.
8. **test-planning-and-readiness**: strategy, risk register, estimate, exit criteria, go/no-go (A2, A3, A5).
9. **data-and-migration**: reconciliation, schema and rule checks, rollback rehearsal, pipeline data tests (A33, A34).
10. **ml-and-llm-systems**: data quality, metrics, bias, drift, metamorphic/back-to-back testing, oracles (A35, A36). The factory itself tests LLM features.
11. **resilience-and-production**: chaos, failover, backup/restore, synthetic monitoring, canaries, telemetry/log analysis as oracle (A25, A26, reliability in A23).
12. **mobile-platform specifics**: interrupts, permissions, power, store approval, device lab (A29-A31). This may be a section of compatibility instead of its own page.
13. **NFR gaps beside the six**: usability and installability/upgrade (A23).
14. **domain packs, only on demand**: regulated traceability (A41), games and certification (A39, A40), embedded HIL (A38). These are rare for a web-first factory: estimate, not verified.
15. **defect-process and metrics** (A6, A7): mostly a test manager's work; low priority for the agent.

## 4. Trail

**Queries:** "ISTQB CTAL-TAE v2.0 syllabus pdf"; "ISTQB CT-API ... contract testing service virtualization" (no ISTQB API syllabus exists); "CT-GaMe syllabus"; "ISO 29119-2 ... environment ... incident"; "CT-AI / CT-MAT pdf"; "CTAL-TTA v4 pdf"; "CTAL-TM v3 pdf"; "CT-AI ... bias"; "ML Test Score"; "SWEBOK v4 testing"; "HTSM pdf Project Environment"; "giftsofprometheus.com talk testing" (no hits); "Ministry of Testing test data management"; "IEC 62304 traceability"; "HIL fault injection"; "TRC XR lotcheck"; "test impact analysis Fowler"; "database migration testing reconciliation"; "testing in production synthetic canary"; "CT-GenAI" (about using GenAI for testing, so not used).

**Read in full** (pdftotext, LO lines grepped): CTFL v4.0.1, CTAL-TAE v2.0, CTAL-TTA v4.0, CTAL-TM v3.0, CT-MAT v1.0, CT-GaMe v1.0.1 (TOC), CT-AI v1.0 (TOC; its LO grep found nothing, so I used the TOC), AT*SQA API syllabus.

**Fetched:** docs.pact.io; the Google flaky blog (comments only); principlesofchaos.org; satisfice HTSM page (no PDF link); giftsofprometheus.com home page and 2 talks; dora.dev TDM; dbt data tests; Playwright snapshots; Fowler test pyramid and TIA; stryker docs.

**Failed:** SWEBOK wikiworks (503); the Ministry of Testing articles (403, twice); the CTAL-TA v4 PDF URL returned HTML.

**Not done:** the SWEBOK v4 text (outline only, by summary); HTSM sub-items (by summary); a Ministry of Testing page (blocked); CT-AcT, CT-MBT, CT-UT, CT-STE syllabi were not opened.

**One line to verify:** MAT-2.1.7 in the CT-MAT PDF reads "Prepare tests for an app using typical mobile device interrupts."

snag: the Ministry of Testing site returns 403 to WebFetch -> its articles cannot be cited -> use another source or a browser tier.

---

## Lead's check (11.12.2026)

- MAT-2.1.7 verified in the scout's pdftotext output of the CT-MAT v1.0 PDF: "(K3) Prepare tests for an app using typical mobile device interrupts." -- holds.
- snag (Ministry of Testing 403): dropped -- the survey stands on ISTQB, Fowler, Pact, DORA and others; no fix in the round.
