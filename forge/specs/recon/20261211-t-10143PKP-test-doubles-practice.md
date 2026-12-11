# Recon t-10143PKP: test doubles and mock systems craft page, world practice (verbatim scout digest)

Dispatched by the Lead for plan L-415PKP (forge/specs/20261211-stage-task-and-pages-plan.md). Saved verbatim below.

Lead check (two-pass rule), 2026-12-11: the scout's saved copy of the Google Testing Blog 2013/06 post (scratchpad t-10143PKP-1/g.html) holds "created and maintained by the person or team that owns the real implementation", as quoted in practice 6.

---

t-10143PKP scout digest: TEST DOUBLES AND MOCK SYSTEMS

Labels used below. **read**: I extracted the page body with curl and read it myself. **fetched**: WebFetch, so a small model summarised the page and the quote is as it returned it. **by summary**: seen only in a search-result summary. giftsofprometheus.com talk pages are the site's own Russian summaries of the talks, so the talk content itself counts as by summary even where I read the page.

## A. Practices

**1. Kinds of double, and what each one is for.**
- What: there are five kinds. A dummy only fills a parameter. A stub returns canned answers and is a control point for the code's indirect inputs. A spy is a stub that also records the calls it got. A mock carries expectations about calls and fails the test when they are not met. A fake is a working but shortcut implementation, such as an in-memory database.
- Why: each kind answers a different need. A stub or fake drives the code into a state. A spy or mock observes an output that no state shows.
- Pitfall it prevents: calling everything a "mock" and then picking the wrong tool.
- Sources:
  - https://martinfowler.com/bliki/TestDouble.html (fetched): "Spies are stubs that also record some information based on how they were called."
  - http://xunitpatterns.com/Test%20Double.html (read). The three reasons to use a double are an untested requirement (no observation point), untested code (no control point) and slow tests.
  - https://testing.googleblog.com/2013/07/testing-on-toilet-know-your-test-doubles.html (read): "Mocks are used to test interactions between objects". That post limits mocks to cases with "no other visible state changes or return results" to check.

**2. Use the real dependency first. Then a fake. A stub or mock comes last.**
- What: use the real implementation when it is fast, deterministic and cheap to build. When it is not, use a fake. Stub only to force a specific state, such as an error. Verify an interaction only when no real implementation or fake exists, or when the count or order of calls is the requirement (for example, a cache hit means no read from the database). Limit interaction checks to calls that change state (save, send), never reads.
- Why: a real failure is the signal you want, and tests that check state survive refactoring.
- Pitfall it prevents: tests coupled to the code's internals, and over-specified tests that break on harmless changes.
- Sources:
  - https://abseil.io/resources/swe-book/html/ch13.html (fetched; Software Engineering at Google, chapter 13): "Overuse of stubbing leads to tests that are unclear and brittle." The chapter also reports that overuse of mocking frameworks at Google produced costly tests that rarely caught bugs.
  - https://martinfowler.com/articles/mocksArentStubs.html (fetched). Classicists use the real object and a double only for awkward collaborators such as a mail service. Mockist tests are tightly coupled to the implementation. No verbatim quote was returned.

**3. The real thing in a throwaway environment.**
- What: run the real database or broker in a disposable container, or start a hermetic server on the test's own machine, instead of a lookalike (H2 standing in for Postgres).
- Why: a lookalike lacks features, so a query can pass on it and fail in production. Teams also stop using production features they cannot reproduce in tests.
- Sources:
  - https://testcontainers.com/guides/introducing-testcontainers/ (fetched): "In-memory services may not have all the features of your production service."
  - https://testing.googleblog.com/2018/11/testing-on-toilet-exercise-service-call.html (read). When the code relies on a service's contract, exercise the call through a fake or a hermetic server rather than mocking it. The cost of a hermetic server is slower tests.
  - Talk "From local to remote" (Ben Vinegar, AI Engineer Miami 2026), https://giftsofprometheus.com/talks/from-local-to-remote-working-with-coding-agents-over-ssh (page read, talk by summary): "агенты охотно пишут моки, а команда ... от них отказалась". Their tests go to a real database.

**4. At least one path without the double.**
- What: keep at least one test of the configuration as it runs in production, without the double. Never replace the part you are verifying.
- Pitfall it prevents: testing a different configuration from production, and "tests that test the wrong software".
- Source: xunitpatterns (read): "at least one test that verifies it works without a Test Double".

**5. Don't mock what you don't own. Put your own adapter in front.**
- What: wrap a third-party API in a thin adapter you own, written in your domain's terms. Mock or fake the adapter. Test the adapter itself against the real API, or against a local in-process server.
- Why: expectations hard-coded into a mock of someone else's API drift when that library is upgraded.
- Exception: hard-to-produce errors such as timeouts.
- Sources:
  - https://testing.googleblog.com/2020/07/testing-on-toilet-dont-mock-types-you.html (read): "resulting in tests that pass even when the code under test has a bug".
  - https://hynek.me/articles/what-to-mock-in-5-mins/ (fetched): "less of a rule and more of a heuristic".
  - GOOS (Freeman and Pryce) original wording: by summary only. The book was not reached.

**6. Keeping a double honest (fidelity, verified fakes, contract checks).**
- What:
  - The fake is owned by whoever owns the real implementation.
  - The fake gets its own tests, written against the public interface and run against both the real implementation and the fake. The same input should give the same exception in both.
  - Build the fake at the lowest level (fake the database, not every class that talks to it).
  - The fake fails fast on paths it does not support.
  - Don't write your own fake unless you can keep it in sync.
- Sources:
  - https://testing.googleblog.com/2013/06/testing-on-toilet-fake-your-way-to.html (read): "Fakes should have their own tests to ensure that they behave like the real implementation".
  - Exercise-service-call post (read): "don't create your own fake unless you can ensure its behavior will stay in sync".
  - SWE book chapter 13 (fetched) adds "fail fast on unsupported paths" and fidelity that only needs to cover what the tests depend on.

**7. Detecting drift between a double and the real service.**
- What: run contract tests against the real service on the service's change cadence (often daily), outside the normal pipeline. A failure opens a task to bring the double back in line, not a red build. Other tools for the same job:
  - Hoverfly's Diff mode sends each request to the live service, returns the live answer and records how it differs from the stored simulation.
  - Pact (consumer contracts) checks the consumer's doubles against the provider.
- Pitfall it prevents: a double that slowly stops resembling the real service while every test stays green.
- Sources:
  - https://martinfowler.com/bliki/ContractTest.html (fetched): "trigger a task to get things consistent again".
  - https://docs.hoverfly.io/en/latest/pages/keyconcepts/modes/diff.html (fetched; no quote taken).
  - https://docs.pact.io/ (fetched): doubles should "return the same results as a call to the real application would". The link to "mock provider" is my inference from that page.

**8. Simulated external services (service virtualization): one place, reused everywhere.**
- What: a network-level stand-in for a whole dependency. WireMock, mountebank and Hoverfly each run as a separate server. MSW intercepts requests inside the application process, browser or Node. Over the wire, the product needs no code change. The same handlers serve tests, local development and debugging.
- Main features:
  - Stateful scenarios: the same GET returns a different answer after a POST. WireMock calls these scenarios, states and transitions.
  - Request matching.
  - Mountebank handles many protocols (HTTP, TCP, SMTP, gRPC and others).
- Sources:
  - https://wiremock.org/docs/stateful-behaviour/ (fetched).
  - https://mswjs.io/docs/philosophy (fetched): "API mocking deserves a layer of its own in your application". The page did not cover reuse across tools.
  - https://github.com/mountebank-testing/mountebank (fetched): "Over the wire test doubles". Warning: mbtest.org now serves gambling spam. The README names the docs as mbtest.dev, which I did not fetch.
  - Talk "From AI-assisted to AI-native" (Clare Liguori, AWS, AI Engineer World's Fair 2026), https://giftsofprometheus.com/talks/from-ai-assisted-to-ai-native-building-a-frontier-development-team (page read, talk by summary): fast agent feedback includes "локальные mock-сервисы с детерминированными ответами".
  - Talk "Does code quality still matter?" (Max Kanat-Alexander, Capital One), https://giftsofprometheus.com/talks/does-code-quality-still-matter-it-depends-on-this (page read, talk by summary): in-memory fakes of services, which agents can write, should be made available to every team.

**9. Recorded answers versus hand-written answers.**
- What: recording proxies traffic to the real API and saves the request and response pairs. In WireMock the mappings are created only when recording stops. Matching by request body depends on the content type. Identical requests that got different responses become a replayed sequence. A snapshot can turn received requests into stubs that are then edited by hand.
- Trade-off: a recording is realistic but goes stale, can carry secrets or personal data (my inference, not in the source), and replays the order it saw. A hand-written answer covers states the real service will not produce on demand (errors, edge cases) but has to be sourced.
- Sources:
  - https://wiremock.org/docs/record-playback/ (fetched): "Stub mappings will only be created at the point that the recording is stopped."
  - Hoverfly modes page (fetched) lists capture, simulate, spy, synthesize, modify and diff: "It can only run in one mode at any one time."
  - Talk "Why AI didn't actually make you ship faster" (Gabriel Spencer-Harper, Meticulous), https://giftsofprometheus.com/talks/why-ai-didn-t-actually-make-you-ship-faster (page read, talk by summary). Network requests are recorded and replayed so runs repeat and stay isolated, and the browser's timers are made deterministic.

**10. Simulating failures.**
- What, at the transport level:
  - Fixed and random delays.
  - Chunked "dribble" for slow networks and timeouts.
  - An empty response.
  - Garbage data after a 200.
  - A connection reset.
  - At the TCP level: latency, the dependency down, a bandwidth cap, a timeout, a reset, sliced data, a byte limit.
- What, for message flows:
  - Deliver the same message twice and assert one business outcome.
  - Force reordering, for example "shipped" before "paid".
  - Crash between the write and the acknowledgement.
  - Assert outcomes, not handler call counts.
- Why: a real payment provider cannot be made to time out for an hour on demand.
- Sources:
  - https://wiremock.org/docs/simulating-faults/ (fetched): "This allows simulation of more specific downstream latencies."
  - https://github.com/Shopify/toxiproxy (fetched): "prove with tests that your application doesn't have single points of failure".
  - Duplicates and ordering: by summary (helpmetest.com, oneuptime.com, conduktor.io).
  - Talk on Effect TS (Michael Fester, AI Engineer World's Fair 2025), https://giftsofprometheus.com/talks/building-reliable-support-agents-using-the-effect-typescript-library-michael-fester (page read, talk by summary): LLM providers are replaced by mocks through dependency injection to simulate failures without changing internal logic.

**11. Clock and randomness.**
- What:
  - Inject a clock, or pass time in as a value, instead of reading the wall clock.
  - Pick the clock kind on purpose. A fixed clock can hang code that waits for time to move. An offset clock keeps ticking. A manual clock moves only when the test says so.
  - Restore a patched clock in teardown.
  - Assert in UTC or in an explicitly set time zone.
  - Measure durations with a monotonic clock.
  - Don't mix real sleeps with fake time.
  - Randomness: seed it, log the seed on every run, and replay a failure with the same seed. A fixed seed can also hide a problem.
- Sources:
  - https://blog.ploeh.dk/2022/06/27/test-double-clocks/ (fetched): "it's not a good idea to try to change time". Seemann prefers pure logic with dates passed in, and the real clock in tests at the facade level.
  - Clock pitfalls: by summary (tessl.io fake-clock-testing).
  - Seed logging: by summary (GitLab unhealthy-tests guide, a Cornell ICST'22 paper on seeds).

**12. Over-mocking, and tests that cannot fail.**
- Signals of over-mocking:
  - Mocking the unit under test.
  - Asserting a call nobody needs.
  - Stubbing a whole contract without checking it.
  - Green CI with tests that repeat a constant from the code, or mocks that cannot go red.
- Sources:
  - Talk "Fixing the PR bottleneck" (Matt Pocock, AI Engineer Code 2025), https://giftsofprometheus.com/talks/fixing-the-pr-bottleneck (page read, talk by summary): "используют моки AudioContext, которые не могут упасть". His remedy is deep modules with narrow interfaces, so tests check behaviour.
  - Talk by Hrishi Olickel (Southbridge AI, AI Engineer Singapore 2026), https://giftsofprometheus.com/talks/high-context-agent-runtimes-declarative-budgets-and-legacy-system-reliability (page read, talk by summary): watcher LLM calls catch agents quietly replacing checks with mocks.

**13. Doubles in manual testing.**
- What: a tester uses a debugging proxy (Charles Map Local and Rewrite) or a mock server to swap one response, inject an error code or a slow answer, or show a state the stand cannot reach. Afterwards the tester says which side was substituted.
- Sources:
  - https://www.charlesproxy.com/documentation/tools/map-local/ (fetched): "can greatly speed development and testing".
  - Beeceptor and Parasoft on error simulation, and on manual QA defining virtual services: by summary.
  - No source found on doubles in exploratory sessions as a discipline. This is a gap.

## B. Already on our pages (by page and rule)

- **automate.md, "Mocks" section.** These rules are already covered:
  - The project's own mock base comes first. With none, ask once and propose one.
  - Every mocked answer has a named source.
  - An unknown request never gets success. This matches item 6's "fail fast".
  - Only what is outside the product is substituted.
  - The report says "checked only on a mock".
  - The Examples give a payment mock whose answers are recorded from the provider's sandbox and taken from its documentation.
- **test-code.md:**
  - The "cannot fail is a ritual" rule names "an assert on the mock".
  - Critic probe step (2): changing the mock's answer must turn the test red.
  - The Mocks rule: say for each test which side is real, substituted or absent; a mock of the unit under test proves only the mock.
  - The clock and seed rule: use the project's clock or seed hook.
  - "Use the real collaborator or a fake before a stub or mock", and assert a call only when the call is the requirement. This is item 2.
- **manual-pass.md:** the manual pass uses the same mocks as the tests and names the real and substituted sides. Item 13 is partly here.
- **check-selection.md, "Seed the defect" rule:** "the defect must not be mocked away".
- **red-analysis.md:** the clock is in the list of things a run does not control.
- **report.md, example:** a stand with no clock control.
- **levels.md:** contracts (pacts, a schema) are checked at the boundary. This touches item 7 but not doubles.
- **First pass, t-10137PKP:** A17 covers doubles and WireMock. Its coverage table says "building a mock server is not covered".

**Not on our pages yet:**
- Choosing between the kinds.
- The real-dependency-in-a-container option (item 3).
- Keeping one path without the double (item 4).
- The adapter rule (item 5).
- Fake tests and drift detection (items 6 and 7).
- Recorded versus hand-written answers (item 9).
- A catalogue of faults (item 10).
- Clock kinds and pitfalls, and seed logging (item 11).
- Network-level reuse in one place (item 8).

## C. Candidate section outline (page "doubles")

1. **Outcome.** A double only where the real thing cannot serve. Each answer is sourced and checked against the real service. Each result says which side was substituted.
2. **Choose:** the real thing, then a throwaway real environment, then a fake, then a stub, then a mock or spy. Keep at least one path without the double. Never substitute the product.
3. **Kinds:** one line each on what it is for.
4. **The project's mock system:** one place, reused by tests, development and manual work. The adapter in front of third parties. Stateful scenarios. Recorded versus written answers, and when to re-record.
5. **Keeping it honest:** the fake's own tests run against real and fake, the drift check and its cadence, fail-fast on unknown requests. Cross-link to automate's source rule; don't repeat it.
6. **Failures:** errors, delays and timeouts, resets and garbage, duplicates, reordering, a crash before the acknowledgement.
7. **Time and randomness:** clock kinds, time zone, monotonic durations, restoring after the test, seed logging. Cross-link to the test-code rule.
8. **Over-mocking signals.** Cross-link to test-code's "cannot fail" and probe rules.
9. **Manual use:** proxy rewrites, saying which side was substituted. Cross-link to manual-pass.
10. **Examples:** the parking-permit portal with a payment provider.

## D. Trail

- **Queries:**
  - Site searches on giftsofprometheus.com via `/?q=`: mock, моки, заглушки, stub, sandbox environment, simulated, fake data, test doubles, integration test, контрактные тесты, эмулятор, replay, fault injection, детерминированн, интеграционные тесты, "тесты, которые не могут упасть", contract testing, chaos.
  - Web searches: the Google TotT doubles posts; "don't mock what you don't own" GOOS; fake clock injection; service virtualization in manual testing; idempotent consumers with duplicates and reordering; flaky tests and seeds.
- **Pages read:** 9 talk pages on giftsofprometheus.com; Google Testing Blog posts from 2013/06, 2013/07, 2018/11 and 2020/07; the xunitpatterns Test Double page.
- **Pages fetched:** Fowler's TestDouble, Mocks Aren't Stubs and ContractTest; SWE book chapter 13; the WireMock faults, record-playback and stateful pages; the Hoverfly modes and diff pages; Testcontainers; Toxiproxy; the mountebank GitHub README; ploeh on clocks; Hynek; MSW philosophy; Pact; Charles Map Local.
- **Not reached:**
  - The xUnit Test Patterns book itself (only the website draft).
  - The GOOS original text.
  - Hoverfly's per-mode pages other than diff.
  - The mountebank docs: mbtest.org returned 404 or spam, and mbtest.dev was not tried.
  - Google's hermetic-server post.
  - giftsofprometheus transcripts, which need a sign-in to the site's agent connector (MCP); signing in is a non-goal.
- **Scratch:** /tmp/claude-0/s/677096537136/scratchpad/t-10143PKP-1/
- **Beyond the manifest:** I read factory/craft/manual-pass.md, check-selection.md, red-analysis.md and report.md through a grep. The grep was positive-controlled: it hit automate.md and test-code.md.

**Observation for the Lead's check:** the Google 2013/06 post (read) says "each fake should be created and maintained by the person or team that owns the real implementation".
