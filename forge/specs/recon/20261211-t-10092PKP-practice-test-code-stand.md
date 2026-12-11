# Digest: test-code and stand pages against established practice

Scope: the craft pages test-code and stand, compared with practice on test smells, doubles, flakiness, isolation, locators, contracts and failure evidence.

Reading limit: WebFetch could not resolve testing-library.com, playwright.dev or martinfowler.com from this session, so no full page was read. **Every external claim below is from snippet**, meaning search-result text, sometimes a secondary summary. Treat the wording as unconfirmed until the page itself is read.

## GAPS

1. **A pass after a retry is flaky, not green**
   - Page: test-code (the rule "rerun it alone"); stand (the rule "fails twice ... inconclusive").
   - Why it matters: an agent that reruns a failing check and then sees green will report a pass. That hides a race in the product or in the test. Google measured about 1.5% of all test runs as flaky, and about 84% of pass-to-fail transitions involved a flaky test. Playwright labels a fail-then-pass test "flaky", not "passed".
   - Rule: "A check that fails and then passes on a rerun is reported as flaky, with both outcomes and their evidence. It is never reported as a pass."
   - Sources: https://testing.googleblog.com/2016/05/flaky-tests-at-google-and-how-we.html (practitioner); https://playwright.dev/docs/trace-viewer (vendor). From snippet.

2. **Run a new test more than once, and alone, before handing it over**
   - Page: test-code. The anti-pattern list names order-dependent tests and shared state, but no step checks for them.
   - Why it matters: one green run of a new test can be luck. Shared data on the stand, or the order tests run in, can make it pass by accident. Running it repeatedly, and in a shuffled order, is the cheap check for this. Research on flaky-test detection prefers many different orders over many repeats of one order.
   - Rule: "Before handover, run each new or changed test several times, once alone and once among its neighbours in another order (the project's runner flags, if it has them), and report any mixed result."
   - Sources: https://pypi.org/project/pytest-flake-detection (vendor/tool); https://cs.gmu.edu/~winglam/publications/2020/LamETAL20ISSRE.pdf (practitioner, research paper); https://mergify.com/learn/flaky-tests/pytest (vendor). From snippet.

3. **Control "now" and other hidden inputs**
   - Page: test-code. The waits rule covers time passing, but nothing covers the current date, time zone, locale or random values.
   - Why it matters: a Then about deadlines, ages, "today" or sort order can pass today and go red tomorrow, or go red on a stand set to another zone. The failure then looks like a product red. Fowler lists time as one of the main sources of non-determinism and advises a clock wrapper that tests can set.
   - Rule: "An expected value that depends on the current date or time, the time zone, the locale or randomness uses the project's clock or seed hook, or is computed from the same input the product used. It is never a literal that holds only on the day it was written."
   - Sources: https://martinfowler.com/articles/nonDeterminism.html (practitioner); https://martinfowler.com/bliki/ClockWrapper.html (practitioner). From snippet.

4. **Values the Then depends on are visible in the test**
   - Page: test-code. Its catalogue recommends data builders, ready-made instances and fixtures, but never says they must not hide values the assertion depends on.
   - Why it matters: the critic's probe and the red analysis both read the test. An expected value that comes from a builder's default ("Mystery Guest", Meszaros's most common cause of an Obscure Test) cannot be traced back to the requirement. Google's guidance is that a test's body should hold all the information needed to understand it ("DAMP" alongside DRY).
   - Rule: "Each value an assertion depends on is set or named in the test itself. Builders and fixtures supply only what no Then reads."
   - Sources: https://testing.googleblog.com/2019/12/testing-on-toilet-tests-too-dry-make.html (practitioner); https://thoughtbot.com/blog/mystery-guest (practitioner); https://www.oreilly.com/library/view/xunit-test-patterns/9780131495050/ch15.html (book). From snippet.

5. **Check the outcome, not the calls; prefer a real collaborator or a fake to a mock**
   - Page: test-code (the mocks rule). It requires a source for each mocked answer, but it is silent on checking state versus checking interactions.
   - Why it matters: an agent can write `assert_called_with` checks that stay green while the product's result is wrong, and that break on harmless refactors. Google's order of preference is the real implementation, then a fake, then a stub, and a mock only when the interaction is itself what must be proved. Fowler separates state verification from behaviour verification, and uses behaviour verification where state cannot be seen (a cache hit).
   - Rule: "Assert the returned value or the changed state. Assert a call only when the call is the requirement (a message sent, a cache hit). Use the real collaborator or a fake before a mock."
   - Sources: https://abseil.io/resources/swe-book/html/ch13.html (book); https://martinfowler.com/articles/mocksArentStubs.html (practitioner). From snippet.

6. **A failing check keeps the product-side evidence**
   - Page: stand ("both attempts' captures"); test-code (a screenshot decorator on failure).
   - Why it matters: red analysis has to decide between product, stand and test. A screenshot shows the symptom, not the cause. Common practice is to tag each test attempt with a correlation or request id, read that id back from the response, and save the matching server logs or trace before teardown deletes them.
   - Rule: "On a red, keep the request or correlation id the product returned and the matching log lines or trace beside the screenshot, captured before cleanup. Where the product offers no id, say so."
   - Sources: https://dzone.com/articles/ci-cd-test-failure-diagnostics (practitioner); https://docs.gitlab.com/administration/logs/tracing_correlation_id (vendor); https://playwright.dev/docs/trace-viewer (vendor). From snippet.

## CONTRADICTIONS

1. **Locators by text, and test ids as a peer of role and label**
   - Our sentence (test-code): "Find an element by what it is (role, label, test id), never by position, styling or its text."
   - Practice: Testing Library's order of preference is role, label, placeholder, then text, with a test id last ("use a testid if you have to"). Playwright prefers role, text and label, and treats test ids, CSS and XPath as fallbacks. So the page bans text, which practice ranks above test ids, and lists test ids as equal to role and label, where practice puts them last.
   - Text can be a fair thing to avoid where copy is localised or changes often. Practice uses a test id for exactly that case, but it does not ban text in general.
   - Sources: https://testing-library.com/docs/queries/about/ (vendor); https://deploy-preview-520--testing-library.netlify.app/docs/guide-which-query (vendor, mirror); https://playwright.dev/docs/best-practices (vendor); https://kentcdodds.com/blog/common-mistakes-with-react-testing-library (practitioner). From snippet.

## HELD

- **Fresh fixture: each test makes its own data.**
  - Stand: "A check creates and verifies its own deterministic data and cleans it up. Depending on an existing record, or on 'the first available' one of a type, is a defect".
  - Test-code: "own data, unique per run ... safe in parallel".
  - Practice: Playwright runs each test in an isolated clean-slate context; shared fixtures are criticised as a source of Mystery Guests. Sources: https://playwright.dev/docs/browser-contexts (vendor); https://thoughtbot.com/blog/mystery-guest (practitioner). From snippet.
- **No shared mutable state between tests, and no dependence on order.**
  - Test-code anti-patterns: "shared state (module-level fixtures mutated in place, order-dependent tests)".
  - Stand: one `check_group` for checks that share a mutable resource.
  - Source: https://playwright.dev/docs/browser-contexts (vendor). From snippet.
- **Waiting on asynchronous behaviour.**
  - Test-code: "Wait for an observable event, never for time: no sleep".
  - Practice: asynchronous behaviour is one of Fowler's named causes of non-determinism. Source: https://martinfowler.com/articles/nonDeterminism.html (practitioner). From snippet.
- **Test behaviours, not methods; one behaviour per test.**
  - Test-code: "Split by the failure you would diagnose, never by the count of Thens" and "Several asserts of one behavioural outcome stay together".
  - Source: https://testing.googleblog.com/2014/04/testing-on-toilet-test-behaviors-not.html (practitioner). From snippet.
- **Lowest test size that sees the behaviour.**
  - Test-code: "a new test at the lowest level that observes the behaviour" and "end-to-end where a lower test sees the same" (named as a ritual).
  - Practice: Google's small, medium and large sizes; small tests are fast and deterministic. Source: https://testing.googleblog.com/2010/12/test-sizes.html (practitioner). From snippet.
- **A mocked answer needs a source** (partly held).
  - Test-code: "every mocked answer has a source (a requirement, a document, a recorded call)".
  - Pact goes further: the consumer's expectations are replayed against the real provider, so the mock cannot drift from it. Where the project has contract tests, the "project's practice first" rule already sends the agent to them. Source: https://docs.pact.io/getting_started/how_pact_works (vendor). From snippet.
- **The unit under test is never the thing substituted.**
  - Test-code: "the product itself is never the thing substituted" and "A mock of the unit under test proves only the mock".
  - Source: https://abseil.io/resources/swe-book/html/ch13.html (book; prefer the real implementation). From snippet.
- **Each case is named apart.**
  - Test-code: "a parametrised test whose parameter id names the case" and "Case identifiers are recognisable".
  - Practice: name tests after the behaviour they check. Source: https://testing.googleblog.com/2014/04/testing-on-toilet-test-behaviors-not.html (practitioner). From snippet.
