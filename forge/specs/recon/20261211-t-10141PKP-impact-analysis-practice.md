# Recon t-10141PKP: impact analysis craft page, world practice (verbatim scout digest)

Dispatched by the Lead for plan L-415PKP (forge/specs/20261211-stage-task-and-pages-plan.md). Saved verbatim below.

Lead check (two-pass rule), 2026-12-11: the scout's pdftotext copy of the Google TAP paper (scratchpad t-10141PKP-1/tap.txt) reads "test targets that are more than a distance of 10 (in terms of number of dependency edges) from the changed code hardly ever break", matching A14.

---

t-10141PKP: digest for an IMPACT ANALYSIS craft page (scout, read-only; I wrote only scratch files in /tmp/claude-0/s/677096537136/scratchpad/t-10141PKP-1/)

Labels: **read** means I read the primary text myself (full page markdown, or a PDF turned into text with pdftotext). **fetched** means a WebFetch summary of the page plus its quote. **by summary** means only a search-result summary. Each source has at most one quote of 15 words or fewer.

## A. Practices

**A1. Impact analysis sets the scope of regression, and can come before the change.** Impact analysis decides how wide re-checking goes. ISTQB says it "shows which parts of the software could be affected". It may also be done before a change, to decide whether to make it. The scope depends on the risk of the change, the size of the system and the size of the change. *Prevents:* rerunning everything or rerunning nothing. Source: ISTQB CTFL v4.0.1, sections 2.2.3 and 2.3, https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf (**read**). The ISTQB glossary term page returned no text. Third-party copies of the glossary definition disagree with each other (**by summary**).

**A2. Three impact sets, and two errors to name.** The starting set is what the diff or ticket names. The estimated set is what analysis adds. The actual set is what really changed. False positives over-estimate; false negatives are missed impacts. Change impact analysis literature (Bohner and Arnold 1996) splits the methods into:
- traceability (requirement to design to test),
- dependency (static or dynamic),
- experiential (people's judgement, review meetings).

*Why:* the vocabulary lets a report say what it could miss. *Prevents:* treating a grep result as the whole impact. Sources:
- https://en.wikipedia.org/wiki/Change_impact_analysis (**fetched**): "Dependency IA occurs at a more detailed level than traceability IA."
- the impact-set terms via https://ar5iv.labs.arxiv.org/html/1812.06286 (**by summary**)

**A3. Read the diff as a list of behaviour changes, not files.**
- List each behaviour change in the diff first, before reading tests or writing any.
- Say what the change "is actually supposed to prove", then look for the failure points, boundaries and state changes it touches.
- Keep the reasoning (diff, then behaviour, then risk, then scenario) separate from any test draft.

*Prevents:* obvious, low-value checks generated straight from the diff ("click, see success"). Source: H. Kwon, DEV, https://dev.to/ivory-code/the-hard-part-of-pr-testing-often-comes-before-the-test-ofe (**fetched**): "In practice, a lot of the output was obvious". A community skill file adds "presence is not coverage": a test touching the changed module does not prove the new branches run (**by summary**).

**A4. Trace callers and consumers on a map backed by evidence, and keep it current.** Postman built a graph linking services, endpoints, code, consumers, databases and caches. A link goes in only when a line of code or a production trace backs it. The graph must also follow deletions. Their pitfall: new consumers appeared between building the map and using it, and the impact list came back incomplete, which quickly cost developers' trust. Source: K. Nandagopal (Postman), AI Engineer, 8 Oct 2026, https://giftsofprometheus.com/talks/we-mapped-115-microservices-for-our-coding-agents (**fetched**; only the start of the transcript is public; the quote is from the intro): "how API context might be the answer for that". Tricentis gives the same pitfall: "Outdated architecture docs produce false confidence." Source: https://www.tricentis.com/learn/change-impact-assessment (**fetched**).

**A5. Green CI does not bound effects across repositories.** In Qodo's example, a one-line change reached web, mobile, the MCP server and the CLI while the build and tests stayed green. The fix was a graph of how components depend on each other across repositories. Source: C. Gannaway (Qodo), https://giftsofprometheus.com/talks/why-a-one-line-change-can-break-your-whole-stack (**fetched**). The quote is the page's own summary, not the speaker: "Зелёные проверки пропускают межрепозиторные последствия одной строки".

**A6. Some behaviour is not in the diff at all; look at traces.** A prompt or config change alters tool calls and execution paths that the diff does not show. Production traces show what the system actually does. Each failure becomes a regression case. Source: S. Jakovcevic (Arize), https://giftsofprometheus.com/talks/your-agent-fix-just-broke-something-else (**fetched**): "Observability helps you understand what your systems are actually doing."

**A7. Config, infrastructure and flags are changes with a wide radius.**
- Google SRE says "roughly 70% of outages are due to changes in a live system". Source: https://sre.google/sre-book/introduction/ (**fetched**).
- Atlassian lists the "known risks": changes to fundamental config that skip progressive rollout, and changes that are hard to roll back (database upgrades, DNS aliases, multi-region DB config). A structured diff of service-descriptor files flags them on the PR. Source: https://www.atlassian.com/blog/how-we-build/pull-request-intervention-for-infrastructure-as-code-risks-with-bitbucket-custom-merge-checks (**fetched**).
- For feature flags, test the configuration expected to go live and the fall-back one; many teams also test all flags on. Source: Fowler/Hodgson, https://martinfowler.com/articles/feature-toggles.html (**fetched**): "It's also wise to test the fall-back configuration".

**A8. Data and schema: old code and old data are in the radius.** Renaming or dropping a column, or changing its type, breaks old code and old clients. The safe sequence is expand, migrate, contract. What to check: backfilled data is accurate and complete; the old application still works on the new schema; rollback stays possible until the contract step. Source: T. Barnett, PlanetScale, 9 May 2023, https://planetscale.com/blog/backward-compatible-databases-changes (**fetched**). A traffic canary does not bound shared side effects: a background job can rewrite records globally. Radius dimensions: traffic, users, geography, data, dependencies, time, privilege. Source: N. Dhandala, 6 Aug 2026, https://oneuptime.com/blog/post/2026-08-06-progressive-delivery-canaries-abort-criteria/view (**fetched**): "A traffic canary does not bound shared side effects."

**A9. API consumers: check against what is actually deployed.** Pact's can-i-deploy asks whether this version is compatible with the versions already running in the target environment. Without records of what is deployed, it cannot answer. Source: https://docs.pact.io/can_i_deploy (**by summary**, not fetched).

**A10. Compare what the ticket says with what the code does.** Testora generates tests for the changed code, runs the old and new versions, and finds where behaviour differs. Each difference is matched to the PR's stated intent. A difference the intent does not explain is a suspected regression; an unintended fix also counts. It found 19 regressions; 11 of the 13 reported were confirmed. Source: M. Pradel 2025, https://arxiv.org/abs/2503.18597 (**fetched**): "most code changes are intended to change the behavior in some way."

**A11. Ask people: the developer's own estimate, channels and partners.**
- Capital One QA asks: "Does it impact users across all channels and products?" and which external partners are affected. Source: M. Chandrasekaran, 26 Apr 2021, https://www.capitalone.com/tech/software-engineering/best-practices-for-impact-analysis-and-effective-backlog-refinement/ (**fetched**).
- A tester asks the developer what they think the impact is, and records it in the ticket. Source: https://club.ministryoftesting.com/t/regression-test/86894 (**by summary**).
- The Ministry of Testing article https://www.ministryoftesting.com/articles/how-to-do-good-regression-testing returned 403 (**by summary**).

**A12. Map impact to user-facing areas and tests.** Tricentis uses a matrix: changed component, then features or business processes, then teams, then tests. Example: login service maps to login, SSO and MFA; payment maps to checkout and subscriptions. Calibrate the depth to the risk of the change. Static-only analysis misses runtime dependencies. Mocks that do not reflect the change give false passes. Each escaped regression should feed back into the map. Source: J. Reyes, Tricentis, 21 Apr 2026 (**fetched**, URL as in A4).

**A13. Choosing tests by change: the selector's mechanics.**
- Microsoft TIA selects the impacted tests plus previously failing ones plus new ones. For file types it cannot reason about (HTML, CSS), it falls back to running everything. Configure a full run at a set interval. To validate the selection, run the selected tests and then all tests, and compare the failures. Source: https://learn.microsoft.com/en-us/azure/devops/pipelines/test/test-impact-analysis (**read**): "it falls back to running all tests."
- Fowler/Hammant: the map comes from per-test coverage. A test's link to a resource file has to be declared, because the tool cannot see it. A widely used method makes nearly everything run. A full run still happens nightly. Source: https://martinfowler.com/articles/rise-test-impact-analysis.html (**fetched**).

**A14. Selecting by risk and history.**
- Google TAP: tests more than 10 dependency edges from the changed code "hardly ever break". Files modified often break more. Files changed by 3 or more developers in a short span break more often. Certain file types break more. More than 99% of tests run in CI pass or flake. Source: Memon et al., ICSE-SEIP 2017, https://web.eecs.umich.edu/~xwangsd/courses/w23/readings/googletest.pdf (**read**, via pdftotext).
- Facebook: selecting by build dependencies says "yes, this test is impacted" more often than needed. A learned selector catches over 99.9% of faulty changes while running about a third of the transitively dependent tests. Flaky failures are separated out by aggressive retries. Source: https://engineering.fb.com/2018/11/21/developer-tools/predictive-test-selection/ (**fetched**).
- Launchable: the model favours tests that fail, so rarely failing tests are pushed down. Selected tests may look unrelated to the change. An observation mode runs everything and records what a subset would have caught. Source: https://help.launchableinc.com/features/predictive-test-selection/how-launchable-selects-tests/ (**fetched**): "the model aims to prioritize tests that fail."
- Hotspots (change frequency times complexity) get extra testing (Tornhill, **by summary**).

**A15. Score PR risk on structure, not authorship.** eBay's ReviewDebt gives each PR a deterministic 0-100 score from five signals: diff size and cohesion, test-coverage gap, ownership spread, AI signs, and missing justification. From 50 up, the author must justify the change. The high bands were driven by migrations, SDK rewrites and multi-team refactors. Source: S. Gupta (eBay), AI Engineer World's Fair 2026, https://giftsofprometheus.com/talks/reviewdebt-a-practical-framework-for-scoring-every-pull-request-sachin-gupta-ebay (**fetched**): "they're creating a kind of debt that nobody is measuring".

**A16. Output a person can use.** Tricentis's report holds:
- a change summary,
- an inventory of affected components,
- High/Medium/Low risk ratings,
- coverage status and test gaps,
- recommended test actions and who to notify,
- open questions.

It should scan in about 5 minutes (A12). The session's `qa-verify-change` skill description adds a related form: impact framed as prod apps, user-facing interfaces and observability tools, "never internal function/class names". That is a skill listing, not a web source.

## B. Already on our pages

- **check-selection, "Ground the change":**
  - ground the radius in callers, consumers, shared state and contracts;
  - compare implemented scope with requested scope, refactoring versus a changed outcome;
  - a file beyond the ticket (shared helper, migration, config default) widens the story.
  - Its "Where bugs hide" lays the changed branches of the diff beside the checks.
  - Covers A3 in part, the A10 gist and the A4 principle.
- **regression:**
  - read code then requirements, name the places with how each may suffer, find coverage, list what is uncovered;
  - look beyond the code search (shared data, config and flags, API consumers, UI components, jobs, roles);
  - rank by defect history; key flows always weighed; disabled or flaky tests are not coverage;
  - schema changes name existing data and old clients;
  - state what the search could not see; "no regression" needs a reason.
  - Covers A7, A8, A9 in principle, part of A12/A16, and A2's false-negative idea in prose.
- **requirements:** "Requirements in disguise" (feature switches, config defaults in the diff), "Configuration and environment" (the flag default is a requirement), "Neighbouring changes", "Two readers of one value", "All and every" (the diff reaches one screen).
- **levels:** check a changed interface against consumer pacts or schema at that boundary.
- **test-design:** "Seams between features" (a new field the old consumer ignores).
- **First-pass recon t-10137PKP:** A19 (Fowler TIA) and candidate page 7, "impact-analysis (blast radius)". I did not repeat its ISTQB activity list.

**Not on our pages (new material):**
- the impact-set vocabulary and its two errors (A2);
- keeping the map current and evidence-backed (A4);
- trace or runtime evidence for behaviour the diff does not show (A6);
- what a selector cannot see, with full-run fallback and validation by a full run (A13);
- distance, churn and history signals (A14);
- impact before the change and its scope factors (A1);
- matching ticket intent to observed differences (A10);
- the developer's own estimate, channels and partners (A11);
- mapping changes to user-facing areas (A12);
- radius dimensions and what a canary leaves unbounded (A8).

## C. Candidate section outline

1. **Outcome:** a scannable impact statement from the diff, the ticket or both. It lists affected user-facing areas by risk, each with its evidence (code, config, trace, person), coverage or gap, and what the search could not see.
2. **Read the change:**
   - behaviour changes listed from the diff;
   - ticket intent compared with what the code does; unexplained differences become questions;
   - an unintended fix counts as well.
3. **Trace outward:**
   - callers and consumers;
   - shared components;
   - config, infrastructure and flags (live and fall-back configurations);
   - data and schema (old code, old data, backfill);
   - API consumers against what is deployed;
   - runtime-only paths.
4. **Evidence and limits:** starting, estimated and actual impact sets; the map must be current; static versus dynamic; blind spots named.
5. **Map to the user:** component, then feature or flow, then channel or partner; ask the developer for their estimate.
6. **Choose what to re-check:** risk (consequence, likelihood, churn, ownership spread, distance) and test selection by change. A selector's unknowns mean run everything; a full run still happens periodically.
7. **Output form:** the default, which the project's practice replaces.
8. **Hand-offs:** to the regression and check-selection pages (one home per rule).

## D. Trail

**Queries:**
- giftsofprometheus `/?q=` with: regression, регресс, impact, импакт, blast radius, test selection, dependency graph, code review, QA, тестировщик, радиус, зависимост, flaky, feature flag. The `/talks?q=` route returns 404; the working one is `/?q=`. Positive control: "regression" returned 24 talks.
- Web search:
  - Google TAP Memon
  - FB predictive test selection
  - ISTQB impact analysis
  - CTFL maintenance wording
  - tester reading a PR diff
  - Launchable
  - SRE blast radius canary
  - Bohner impact sets
  - expand-contract
  - Pact can-i-deploy
  - Ministry of Testing impact questions
  - Tornhill hotspots

**Read or fetched:**
- giftsofprometheus: home page, /agent, and 6 talks (why-a-one-line-change, we-mapped-115-microservices, your-agent-fix-just-broke, reviewdebt-ebay, rebuilding-ci, catch-the-bugs). rebuilding-ci and catch-the-bugs added nothing on topic. Most talk transcripts stop after about one minute without sign-in.
- Other sources: MS Learn TIA, ISTQB CTFL 4.0.1 PDF, TAP PDF, FB blog, Launchable, DEV Kwon, Fowler feature toggles, Fowler TIA, oneuptime, Wikipedia CIA, Atlassian, Capital One, Testora, PlanetScale, Tricentis, Google SRE intro.

**Not reached:**
- ISTQB glossary term page (empty), Ministry of Testing article (403), devgenius post (403).
- Pact docs, the Bohner book, Tornhill (search summary only).
- fixing-the-pr-bottleneck (not opened).
- Talk transcripts behind sign-in.

**Lead check suggestion:** the TAP "distance of 10" line, in the umich PDF, Introduction findings list.
