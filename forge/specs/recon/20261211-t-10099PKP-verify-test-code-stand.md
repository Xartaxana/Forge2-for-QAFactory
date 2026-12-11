# verify: t-10092PKP digest (test-code, stand) -- t-10099PKP

Digest: forge/specs/recon/20261211-t-10092PKP-practice-test-code-stand.md (proposal items 16-21, 33 of forge/specs/20261211-craft-practice-proposals.md).
Method: curl to scratch dl/, text extracted by a script outside dl/ (python3 -I); quotes copied from the extracted text. Blogspot post bodies sit in a script template; extracted separately.
Refused by the proxy (HTTP 403 connect_rejected): mergify.com, thoughtbot.com, abseil.io, dzone.com, docs.gitlab.com.
Moved: cs.gmu.edu/~winglam/publications/2020/LamETAL20ISSRE.pdf redirects to the cs.gmu.edu home page (the paper is no longer at that path; ~winglam/ redirects too).

## Gaps

G1 (item 16) pass after retry is flaky -- CONFIRMED; page: HELD ALREADY on red-analysis, gap on stand and test-code.
- Read: https://testing.googleblog.com/2016/05/flaky-tests-at-google-and-how-we.html -- "about 1.5% of all test runs reporting a "flaky" result. We define a "flaky" test result as a test that exhibits both a passing and a failing result with the same code." Also "about 84% of the transitions we observe from pass to fail involve a flaky test". Both figures match.
- Read: https://playwright.dev/docs/test-retries -- ""flaky" - tests that failed on the first run, but passed when retried". The digest cited trace-viewer; that page only says traces are recorded "on-first-retry"; the label lives on test-retries.
- Page: red-analysis already says a policy of "one green after a red called flaky" contradicts testing logic and "An unfixed flake is not verified ... a later green included". stand ("fails twice ... inconclusive") is silent on fail-then-pass; test-code "rerun it alone" is about a probe failure that cannot be placed, not a report. Fair reading, with one limit to keep: stand lets a step rerun after a shown obstacle is cleared; that green is not flaky.

G2 (item 17) run a new test repeatedly, alone and in another order -- CONFIRMED (rule); research claim UNCONFIRMED.
- Read: https://pypi.org/pypi/pytest-randomly/json (PyPI page itself is a JS challenge) -- "Randomly shuffles the order of test items ... can be passed in to repeat a failure caused by test ordering or random data."
- Read: https://testing.googleblog.com/2010/12/test-sizes.html -- "a requirement that tests can be run in any order (they frequently are!) which in turn means that tests need high isolation".
- Read: https://pypi.org/pypi/pytest-flake-detection/json -- repeats runs ("default to a maximum of 99 runs"); its "Randomised order" is listed under TODO, not as a feature. The digest overstates this source.
- Unconfirmed: "research prefers many orders over many repeats" -- the Lam 2020 PDF is gone from cs.gmu.edu; mergify.com refused. Tried https://raw.githubusercontent.com/iDFlakies/iDFlakies/master/README.md: tool description only, silent on the claim. So proposal 17's figure "half of flaky tests (order-dependent)" is not verified.
- Page: test-code names "order-dependent tests" as an anti-pattern but has no step to detect them; not held.

G3 (item 18) control now, zone, locale, randomness -- CONFIRMED for time and random seed; zone and locale are an extension.
- Read: https://martinfowler.com/articles/nonDeterminism.html -- "always wrap the system clock with routines that can be replaced with a seeded value for testing." Time is one of five named causes.
- Read: https://martinfowler.com/bliki/ClockWrapper.html -- "Put some form of wrapper around it that allows you to override it by setting the current date/time".
- Seed: pytest-randomly (above) controls random.seed and prints it for reproduction.
- Neither Fowler page names time zone or locale; the rule widens the source by the same class. Keep it, but it rests on reasoning, not on these sources.
- Page: test-code "no hard-coded time" is about waiting, not the clock; not held.

G4 (item 19) values the Then reads are visible in the test -- CONFIRMED (rule); one cited wording CORRECTED; Mystery Guest UNCONFIRMED.
- Read: https://testing.googleblog.com/2019/12/testing-on-toilet-tests-too-dry-make.html -- "Create the users in the test instead of relying on users created in setUp." and "a helper function for creating value objects can increase clarity by removing redundant details".
- Correction: the post does not say "a test's body should hold all the information needed to understand it"; it says lean toward DAMP and keep helpers for redundant detail. The rule "builders supply only what no Then reads" is a fair reading of that.
- Unconfirmed: Meszaros "Mystery Guest ... most common cause of Obscure Test" -- thoughtbot.com refused; the O'Reilly book is behind a login, not read.
- Page: test-code catalog recommends builders and ready-made instances with no such limit; not held.

G5 (item 20) state over interaction; real or fake before mock -- CORRECTED (rule slightly stronger than source).
- Read: https://raw.githubusercontent.com/abseil/abseil.github.io/master/resources/swe-book/html/ch13.html (the same chapter as the refused abseil.io page) -- "our first choice for tests is to use the real implementations"; "Prefer State Testing Over Interaction Testing"; "real implementations or fakes are still preferred".
- Read: https://martinfowler.com/articles/mocksArentStubs.html -- cache: "you can't tell from its state whether the cache hit or missed - this is a case where behavior verification would be the wise choice".
- What the book actually allows: interaction testing is warranted when call number or order is the behaviour, OR "You cannot perform state testing because you are unable to use a real implementation or a fake ... As a fallback". The digest rule drops the fallback.
- Corrected rule: "Assert the returned value or the changed state. Assert a call when the call is the requirement (a message sent, a cache hit), or, said as the weaker proof, when no real collaborator or fake can be used. Use the real collaborator or a fake before a stub or mock."
- Page: test-code mocks rule covers sourcing of answers only; not held.

G6 (item 33) keep the product-side evidence (request id, logs, trace) -- UNCONFIRMED.
- Refused: dzone.com, docs.gitlab.com (both cited sources).
- Read instead: https://playwright.dev/docs/trace-viewer -- "The Network tab shows you all the network requests that were made during your test", with request and response headers; console logs "from the browser as well as from your test". Client-side only; nothing on server logs or on capturing before teardown.
- Read: https://www.w3.org/TR/trace-context/ -- "a distributed trace ... requires it to be uniquely identifiable across all participating systems". Defines the id, not the testing practice.
- The rule is a plausible synthesis; no reachable source states it as test practice.
- Page: stand "both attempts' captures" and test-code's screenshot decorator; no product id or server log; not held.

## Contradictions

C1 (item 21) locators by text; test id as a peer -- CORRECTED (the text ban is confirmed; the Playwright half and the localisation remedy are wrong).
- Read: https://testing-library.com/docs/queries/about/ -- getByText: "Outside of forms, text content is the main way users find elements." getByTestId: "only recommended for cases where you can't match by role or text or it doesn't make sense (e.g. the text is dynamic)."
- Read: https://playwright.dev/docs/locators -- "Testing by test ids is the most resilient way of testing ... However testing by test ids is not user facing." Test ids may be used "when you choose to use the test id methodology or when you can't locate by role or text". CSS and XPath only "If you absolutely must". Read https://playwright.dev/docs/best-practices: generator "prioritizing role, text and test id locators".
- Read: https://kentcdodds.com/blog/common-mistakes-with-react-testing-library -- "query by the actual text (in the case of localization, I recommend the default locale), rather than using test IDs".
- Correction: Playwright does not rank test ids with CSS/XPath as fallbacks; it treats them as an explicit contract. Localised copy is not, in these sources, the reason to use a test id (KCD says use the default locale); dynamic text is.
- Corrected rule: "Find an element by what a person perceives: role with its name, then label, then visible text. Use a test id where those cannot single it out, the text is dynamic, or the project keeps test ids as its contract. Never by position, styling or DOM path."

## Held (spot-check two)

H1 fresh fixture -- CONFIRMED, narrower than stated. https://playwright.dev/docs/browser-contexts -- "Tests written with Playwright execute in isolated clean-slate environments called browser contexts." Browser state only (cookies, storage), not server data; the page's own-data rule stands on its own.
H5 lowest test size -- CONFIRMED. https://testing.googleblog.com/2010/12/test-sizes.html -- small tests have no network, database, file system, threads or sleep. The post does not use the word "deterministic"; the property is implied by those limits.

## Counts

Confirmed 4 (G1-G4, two with a wording note), corrected 2 (G5, C1), unconfirmed 1 (G6), held already 1 partial (G1 on red-analysis). Held spot-checks: 2 confirmed.
