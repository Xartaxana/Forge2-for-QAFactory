# Recon t-10145PKP: sections for regression, bug and test-design, world practice (verbatim scout digest)

Dispatched by the Lead for plan L-415PKP (forge/specs/20261211-stage-task-and-pages-plan.md). Saved verbatim below.

Lead check (two-pass rule), 2026-12-11: the scout's raw fetch of docs.stripe.com/api/idempotent_requests (a tool result in its transcript) reads "For API v1, Stripe automatically removes keys after they're at least 24 hours old", as quoted. The hand-back is first; the full digest it names (scratchpad t-10145PKP-1/digest.md) follows verbatim.

---

t-10145PKP scout hand-back. The full digest is at /tmp/claude-0/s/677096537136/scratchpad/t-10145PKP-1/digest.md (about 3,800 words with about 70 URLs, 27 KB). That is over the 3,000-word target; I cut it from 4,100 words. I wrote nothing to the repo, and nothing else except that file.

**Labels:** read = raw page text (Stripe docs only); fetched = WebFetch paraphrase; by summary = WebSearch synthesis only. One quote at most per source. Where a fetch tool's paraphrase had been put in quotes, I removed the quotes.

**What each section adds beyond t-10138PKP:**

**(a) regression.md, running a regression on request** — practices A1–A9:
- **Before the run:** a gate on build, stand and data.
- **Choosing scope:** test impact analysis selects tests by change, and its blind spots are resource and configuration files (Fowler).
- **Sorting the reds against a baseline:**
  - BrowserStack sorts a run against a named baseline into six categories: newly failed, failed with different reason, now passing, additional, dropped, unchanged.
  - Fixed baseline vs previous run: Linaro and the Microsoft predecessor rule, both by summary.
  - Chromium's known-failure file needs a bug id per line.
  - Flaky tests and quarantine: Google by summary; Fowler caps quarantine by count or age.
- **Report:** tied to the exact commit, per area rather than an average, which hides trade-offs.
- **Growing the set:** add failures from the field.
- **Missing from our pages:** the run itself — the gate, sorting by baseline, the known-failure list, the report form.

**(b) bug.md, outside reports and stale bugs** — practices B1–B9:
- **Intake:** Tatham's list of conditions to collect, with facts kept apart from guesses.
- **Asking the reporter:** Mozilla's needinfo limits (fetched); Chromium closes after 30 days (by summary).
- **Trying it:** Testlio's attempt matrix (fetched).
- **"Not reproduced":** Chromium wants your own version and OS, and a retry on a newer build if yours is older than the reporter's.
- **Narrowing it down:**
  - ddmin minimisation (by summary);
  - correlation with releases and flags (Uber talk);
  - record-and-replay (Microsoft talk);
  - regression ranges.
- **Stale bugs:** Chromium "Won't Fix (Obsolete)" and Mozilla "stalled".
- **Missing from our pages:** intake, the matrix as a product, the "not reproduced under X" verdict, and the stale-bug re-check with its verdict words.

**(c) test-design.md, six techniques:**
- **C1 time:** falsehoods about time, Skeet on storing UTC, Fowler's clock wrapper, Playwright's clock.
- **C2 concurrency:** PortSwigger's predict-probe-prove method; Stripe idempotency rules (read).
- **C3 flags:** Fowler, LaunchDarkly, NIST (by summary).
- **C4 permissions:** OWASP Authorization Cheat Sheet.
- **C5 money:** Stripe minor and zero-decimal units (read), GOBL rounding, Fowler's Money pattern.
- **C6 old version as oracle:** HICCUPPS History, characterization tests, GitHub Scientist, an old-vs-new store comparison talk.
- **Missing from our pages:** test-design.md names all six only as hints; none has a section in the page's form (Pays / Rule / Misses / Mistake).

**Outlines.** Each section ends with an "Already on our pages" note (page and gist) and a candidate outline:
- a new section "Run a regression on request";
- two subsections in bug.md: an outside report, and stale bugs;
- six technique sections in test-design.md, flags extending "Settings with a few states", permissions cross-referencing check-selection.md.

**Trail:** the queries and pages are listed in the file. Not reached:
- wiki.mozilla.org (bot guard);
- the OWASP WSTG page (404);
- the Linaro post (404);
- the Google flaky post body (only comments came back);
- Ministry of Testing (not tried).

**Line for the Lead to verify:** https://docs.stripe.com/api/idempotent_requests reads "For API v1, Stripe automatically removes keys after they're at least 24 hours old" (read; the apostrophe is curly on the page).

Beyond the owns I read factory/craft/{check-selection,requirements,stand,test-code,automate,report}.md, only to check what our pages already cover.

snag: t-10138PKP found no hits on giftsofprometheus.com through WebSearch `site:` -> the site's own search at https://giftsofprometheus.com/?q=<term> works (53 results for "regression") -> name that URL form in the scout brief.

---

## Full digest (scratchpad t-10145PKP-1/digest.md, verbatim)

# t-10145PKP scout digest: world practice for three sections (regression on request, outside bug reports and stale bugs, six test-design techniques)

I wrote nothing to the repo. This file is the only thing written, and it is a copy of the hand-back.

Labels:
- **read**: the tool returned the page text unchanged. This applies to the Stripe docs only.
- **fetched**: WebFetch gave a paraphrase of the page I asked for.
- **by summary**: the claim comes only from the WebSearch synthesis.

Each source has at most one quote. Practices from the t-10138PKP digest (R1, R2, R4, R6, R7, R16, R17, R18, F7, F13) are not repeated here; this digest adds to them.

## (a) regression.md: running a regression on request

- **A1. Check the build, the stand and the data before the run.** The usual entry criteria are three: the build has passed a smoke or build-verification test, the stand runs that new build and mirrors prod, and the test data is ready, often refreshed from a sanitised snapshot. *Why:* a regression run on a broken build or stand produces reds that are not regressions. *Pitfall it prevents:* a whole run lost to the stand. Sources: [Tricentis BVT](https://www.tricentis.com/learn/build-verification-testing), [BrowserStack entry/exit](https://www.browserstack.com/guide/entry-and-exit-criteria-in-software-testing), [testRigor](https://testrigor.com/blog/entry-and-exit-criteria-the-gatekeepers-of-successful-regression-testing/) (by summary).
- **A2. Choose scope by the change: test impact analysis (TIA) and its blind spots.** TIA maps each test to the source files it exercises (from coverage) and runs only the tests mapped to the changed files, compared against a reference point such as a commit or the last release. It misses dependencies on resource files, which must be declared by hand, or all tests run. The map goes stale. A change to a widely used method selects nearly everything. Teams often pair small per-commit runs with a nightly run of everything. *Pitfall:* a change to configuration or a resource looks as if it selects nothing. Quote: "not all tests exercise every production source file". Source: [Fowler, TIA](https://martinfowler.com/articles/rise-test-impact-analysis.html) (fetched).
- **A3. Choose scope by risk.** Weigh the cost of a fault against how likely it is. Sources: [patent US7506312](https://patents.google.com/patent/US7506312) (by summary). This adds nothing beyond our page.
- **A4. Compare with a named baseline run, by category.** BrowserStack sorts tests into six categories:
  - *newly failed* (passed in the baseline, failed or unknown now): a new regression;
  - *failed with different reason*;
  - *now passing*;
  - *additional*;
  - *dropped* (missing, skipped or not run);
  - *unchanged*.

  The suggested baseline is "your last stable release". *Pitfalls it prevents:* a new failure hidden under a test that was already red, and tests that silently stop running. Source: [BrowserStack build comparison](https://www.browserstack.com/docs/test-reporting-and-analytics/reports/build-comparison-reports) (fetched).
- **A5. Compare with a fixed baseline, not only with the previous run.** One Linaro post argues for showing the delta against a fixed, clean baseline; otherwise an issue not fixed at once gets hidden in the reporting (by summary; the page returned 404). Microsoft's Failure Analysis report uses the predecessor rule instead: a failure is a *Regression* if the previous result passed, a *Known Issue* if it failed, and a *New Issue* if there is no previous result (by summary). Sources: [Linaro lts-dev](https://lists.linaro.org/archives/list/lts-dev@lists.linaro.org/message/AAWRB7KUUAFNSHVMQDJLZQKEYWK34XHX), [MS Failure Analysis](https://learn.microsoft.com/sv-se/previous-versions/visualstudio/visual-studio-2013/ee461520(v=vs.120)). *Pitfall:* a red becomes "known" after one run and never comes back.
- **A6. Keep a list of known failures, each line with its bug.** Every line of Chromium's TestExpectations needs a bug id. A line with several expected results marks a flaky test. Chromium prefers rebaselining or reverting the cause to adding a line. Lines that have stood for months are moved out for review. Quote: "Bugs ... should track fixing incorrect behavior, not lines in TestExpectations." *Pitfall:* the file becomes a graveyard where real defects stay unowned. Source: [Chromium web_test_expectations](https://chromium.googlesource.com/chromium/src/+/HEAD/docs/testing/web_test_expectations.md) (fetched).
- **A7. Handle flaky tests and quarantine.**
  - Google: about 16% of tests show some flakiness. Failed tests are rerun up to 3 times. Tests below a consistency level leave gating and go to a reliability suite. Source: [Google Testing Blog 2016](https://testing.googleblog.com/2016/05/flaky-tests-at-google-and-how-we.html) (by summary; the fetch returned only the comments).
  - Fowler: keep quarantined tests and do not delete them. Cap the quarantine by count (e.g. eight) or by age (e.g. a week), because tests left there for good lose the regression coverage they gave. Source: [Fowler, Eradicating Non-Determinism](https://martinfowler.com/articles/nonDeterminism.html) (fetched).
- **A8. Write a report that can be traced and does not average.**
  - Tie the test reports and exceptions to the exact commit tested, because CI artifacts expire. Source: talk by G. Korlam (Sonar), [rebuilding-ci-for-ai-scale-commit-volume](https://giftsofprometheus.com/talks/rebuilding-ci-for-ai-scale-commit-volume) (fetched).
  - An average score hides trade-offs: in that talk's example, one change gave +17 on action safety and −17 on task completion, so the average showed no change. Source: S. Jakovcevic (Arize), [your-agent-fix-just-broke-something-else](https://giftsofprometheus.com/talks/your-agent-fix-just-broke-something-else) (fetched).
  - *Pitfall:* a report nobody can match to a build, and an overall pass rate that hides a regression in one area.
- **A9. Grow the regression set from field failures.** Each new failing production trace becomes a regression case. The set holds typical paths, known failures, edge cases and successes worth protecting. Source: the same Arize talk (fetched).

**Already on our pages:** regression.md, Craft: the story route finds regression and never runs it, while a direct request is done as an agent; configuration and flags are among the places beyond the code search (the A2 blind spot); defect history raises rank; a disabled, skipped or flaky test is not coverage; a red that comes and goes is not a regression defect; one command for the existing tests, each with what it needs of a stand. red-analysis.md, Flaky: at least 3 reruns, alone and in order; runs sized to the rate; "Quarantine is the person's call." requirements.md: "As before" needs a baseline.

**Missing:** the run itself: the gate before it (build id, smoke, data), sorting reds against a named baseline by category, a known-failure list with a bug per item, and the run report's form.

**Candidate outline: new section "Run a regression on request" in regression.md.** (1) Scope: this page's place list, plus tests selected by the change, plus key flows; say what selection by change cannot see (configuration, resources, data) and what was left out. (2) Gate: record the build or commit and the stand; a short smoke check, stop when red; the data the scope needs is present. (3) Run: one command for the automated part, case ids for the manual part, run ids recorded. (4) Sort every red against a named baseline run (never "last time"): new; known with its bug id (a known red with no bug id is new); same test with a different failure, counted as new; flaky suspect, to red-analysis; now passing; dropped or not run, with the reason. (5) Report: build, scope and what was left out, counts per category, each new red with its triage, known reds with ids, what did not run and why; per area, not one pass rate. (6) Example: a short run sorted against the last release's run.

## (b) bug.md: reproducing an outside report; re-checking stale open bugs

- **B1. Collect the conditions and separate facts from guesses.** Collect:
  - the exact steps, including the control used (click or shortcut);
  - the input files;
  - the versions of the program, the OS and any other software involved;
  - the hardware and setup;
  - the exact error text, "numbers ... are often important clues";
  - the expected and the actual result.

  Keep the reporter's diagnosis apart from the symptoms. When asked to try something, report what actually happened. Quote: "enable the programmer to see the program failing". Intermittent faults: record how often it fails, any trend, load, memory, large files, long runtimes, and whether another machine shows it. Source: [Tatham, How to Report Bugs Effectively](https://www.chiark.greenend.org.uk/~sgtatham/bugs.html) (fetched).
- **B2. Ask the reporter, with a time limit.** With no steps, ask the reporter for them (a "needinfo"). Quote: "You are not obligated to wait forever for a response." Unanswered requests can be closed as INCOMPLETE. Do not leave a request open for more than about two weeks. Source: [Firefox triage docs](https://source.firefox.dev/docs/bug-mgmt/policies/triage-bugzilla.html) (fetched; redirected from firefox-source-docs.mozilla.org). Chromium teams use 30 days and then Won't Fix (by summary, Chromium Mac triage).
- **B3. Try a matrix and cut the steps.** Rows are device type, browser and platform, user type (end user, moderator, administrator) and the stand (prod or staging). Find the shortest sequence that still fails, test whether particular preconditions or data are needed, and group reports that share a precondition. When it does not reproduce, post a "not reproducible" note that records what was tried. Source: [Testlio](https://testlio.com/blog/issue-reproduction-why-reproducing-bugs-matter) (fetched; R1 had this only by summary).
- **B4. Write "not reproduced" with your own conditions, and mind the version.** Chromium: "Leave a comment saying that you couldn't reproduce it, including your Chromium version and OS." If your version is older than the reporter's, post this only after trying a newer one, since the bug may be a regression. *Pitfall:* "cannot reproduce" on an older build closes a real regression. Source: [Chromium bug triage](https://www.chromium.org/getting-involved/bug-triage/) (fetched).
- **B5. Minimise by delta debugging.** Hildebrandt and Zeller cut an 896-line HTML page that crashed Mozilla down to `<SELECT>`. The ddmin algorithm reaches a 1-minimal input but needs many automated runs. Source: [Zeller TSE 2002](https://www.st.cs.uni-saarland.de/papers/tse2002/tse2002.pdf) (by summary).
- **B6. Correlate a production failure with releases and flags.** Uber's DebugAssist:
  - collects trimmed logs and session metadata deterministically;
  - checks whether the crash correlates with a feature flag, and if so rolls back the flag first;
  - scopes the search by version range;
  - moves from unit tests to component tests to emulator tests with weak networks, to reproduce the user's conditions;
  - caps the exploration (past about 20 turns, the agent usually goes in the wrong direction; the page gives this in Russian, my translation).

  Source: K. Dangi, [mcp-powered-crash-investigation](https://giftsofprometheus.com/talks/mcp-powered-crash-investigation-how-11-mcp-servers-help-an-ai-agent-debug-produc) (fetched).
- **B7. Record at step boundaries and replay.** Microsoft: record the inputs and outputs of each tool call and model call, with the model and code versions. Replay offline from the recordings, with only the changed part live. A first live rerun cannot reproduce a one-off failure. Temperature 0 does not make a run deterministic. The parts that carry over to any product: capture the inputs of the failing request with its versions, and replay rather than re-run live. Source: S. Koul and T. Chawla, [your-agent-failed-in-prod-good-luck-reproducing-it](https://giftsofprometheus.com/talks/your-agent-failed-in-prod-good-luck-reproducing-it) (fetched).
- **B8. Find the regression range.** mozregression fetches nightly builds over a date range to find the first bad one (by summary). Mozilla reviews `regression` bugs without a range weekly (fetched, Firefox triage docs).
- **B9. Re-check stale bugs.**
  - Old bugs: when you cannot reproduce one, ask the reporter whether it still happens on the current version; a feature that has changed enough is closed as "Won't Fix (Obsolete)". Among duplicates, keep the one with the most information (Chromium, fetched).
  - Mozilla marks a bug `stalled` when all information is in and no strategies remain. A bug stalled for long is reviewed and closed if needed (fetched).
  - Old Mozilla guide: when others agree the bug cannot be reproduced, close it as WORKSFORME or INVALID, and the reporter may reopen it with steps for a current build (by summary, [archive](https://www-archive.mozilla.org/quality/help/unconfirmed)).

**Already on our pages:** bug.md, Steps and evidence: steps from a stated start, the fewest steps, build and stand or `build: unknown`, the product's own error text and request id, how many times it reproduced, "seen once in a dirty state may be the stand"; Origin rests on a named run on an older build; the duplicate search is named; Verify a filed bug's fix has four words and a series of greens for an intermittent failure. red-analysis.md: vary the start and the surroundings (settings, loaded data, browser, device, locale, time zone, stand), cut by halves, bisect over versions, `not established: <why>`. stand.md: a request id and the matching server log lines go with the evidence.

**Missing:** intake of an outside report (the reporter's facts vs guesses, questions routed through the person); the attempt matrix as a product; the "not reproduced under X" verdict with the version caveat; correlation with releases, flags and logs; the stale-bug re-check and its verdict words.

**Candidate outline: two subsections in bug.md.** (1) "Reproduce a report from outside": the report's text is the state before; split facts from guesses; list conditions known and unknown (version, platform, account and role, data, time, flags), the unknown ones as questions the person relays; try first under the reporter's exact conditions, then vary one at a time (red-analysis); correlate prod signals (release, flags, log lines by request id); cut the steps. Verdicts: reproduced (to a bug draft); not reproduced under <conditions tried, build>, with what stays untried; cannot try (missing access, data or version). Product: the attempt matrix (condition x attempt x result). On a build older than the reporter's, the verdict waits for a newer one. (2) "Re-check stale open bugs": per bug the build checked and the original steps replayed; verdict still there (evidence), gone on build X (a proposal to close, not a fix confirmation), duplicate of, obsolete (feature changed), cannot check (why); any tracker change waits for the person. (3) Example: a support ticket about a checkout failure on a mobile browser, a 4-row matrix, verdict "not reproduced under ...".

## (c) test-design.md: six techniques

- **C1. Time zones, DST and the clock.**
  - Falsehoods to test against:
    - every day has 24 h: DST makes 23 h and 25 h days;
    - DST shifts by exactly 1 h, on a Sunday;
    - offsets are whole hours: some are :30 or :45;
    - time moves forward: the fall-back hour repeats;
    - timestamps created back-to-back increase;
    - client and server clocks agree;
    - zone rules are fixed.

    Quote: "Time zones are always whole hours away from UTC." Source: [falsehoods about time, gist](https://gist.github.com/timvisee/fcda9bbdff88d45cc9061606b4b923ca) (fetched).
  - Future local events stored as UTC go wrong when zone rules change. Store the local time and the zone id, and derive UTC from them. Test a skipped local time (spring gap), an ambiguous one (autumn overlap) and recurring events. Source: [Skeet, Storing UTC is not a silver bullet](https://codeblog.jonskeet.uk/2019/03/27/storing-utc-is-not-a-silver-bullet/) (fetched).
  - "Always wrap the system clock, so it can be easily substituted for testing." Reinitialise clock stubs in each test. Source: [Fowler](https://martinfowler.com/articles/nonDeterminism.html) (fetched).
  - Playwright's `clock.fastForward` fires due timers at once, so a test can check a 5-minute idle logout without waiting. Source: [Playwright clock](https://playwright.dev/docs/clock) (fetched).
  - *Pitfalls:* a test green only in the tester's zone and date, and a scheduled job that runs zero or two times on a DST night.
- **C2. Concurrency and double submit.**
  - Limit-overrun races: two requests both pass the "already used" check within a window of milliseconds; it affects discount codes, gift cards, withdrawals and rate limits.
  - Method: send the requests sequentially to get normal behaviour, then in parallel (single-packet attack), and look for any deviation. Quote: "Anything at all can be a clue." Second-order effects count, such as a changed email.
  - Multi-endpoint races: e.g. adding to the basket between payment and confirmation.
  - Source: [PortSwigger race conditions](https://portswigger.net/web-security/race-conditions) (fetched).
  - Stripe's idempotency rules:
    - a retry with the same key returns the saved first response, a 500 included;
    - a retry with different parameters is an error;
    - a key in flight concurrently is not saved;
    - keys expire after 24 h.

    Source: [Stripe idempotent requests](https://docs.stripe.com/api/idempotent_requests) (read).
  - *Pitfall:* a double-click test only shows that the button was disabled, not that the server refuses the second request.
- **C3. Feature flags and configuration combinations.**
  - Fowler: test the expected prod configuration with the planned toggles On, then the fallback with the planned toggles Off. Optionally test all On, which only makes sense if Off means legacy behaviour. A runtime override endpoint is "a very sharp tool", for tests only. Source: [Fowler, Feature Toggles](https://martinfowler.com/articles/feature-toggles.html) (fetched).
  - LaunchDarkly: test the current prod states, the upcoming states, the fallback values used when the SDK cannot reach the service, and the states that caused errors before. Not every combination is needed. Unit tests isolate flags; e2e tests read flags from a file. In prod, target only test contexts and filter out test events. Source: [LaunchDarkly testing code](https://launchdarkly.com/docs/guides/flags/testing-code) (fetched).
  - NIST: most failures are triggered by one or two factors; none involving more than six factors has been seen. Source: [NIST ACTS](https://csrc.nist.gov/projects/automated-combinatorial-testing-for-software/combinatorial-methods-in-testing/interactions-involved-in-software-failures) (by summary).
  - *Pitfalls:* the fallback state, and the off path nobody runs.
- **C4. Permission and role matrix.**
  - Deny by default.
  - Check every request, AJAX and server-side calls included. Quote: "Validating permissions correctly on just the majority of requests is insufficient."
  - Decide on the server.
  - Check each object id, since a guessed id must not grant access (IDOR).
  - Put static files and cloud assets under the same policy.
  - Unit tests of denials catch the easy cases only.

  Source: [OWASP Authorization Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html) (fetched). *Pitfalls:* only the allowed cells tested, and a UI that hides a button taken as proof.
- **C5. Calculations, money and rounding.**
  - Stripe takes amounts in the minor unit (1099 = 10.99 USD).
  - Zero-decimal currencies: JPY is sent as 500 for 500.
  - ISK and UGX are sent as two-decimal values with "00".
  - HUF and TWD payouts must be divisible by 100.
  - Minimum charges differ per currency (0.30 GBP, 50 JPY), and the maximum is limited by the number of digits.

  Source: [Stripe currencies](https://docs.stripe.com/currencies) (read).
  - Tax per item, per line or on the total gives different totals. Keep extra decimals in intermediate steps; 10.00 / 1.21 × 1.21 loses a cent at two decimals. Source: [GOBL rounding](https://docs.gobl.org/overview/rounding) (fetched).
  - A GNOME bug: two 11.50 items with 5% tax give 1.16 when taxed per line and 1.15 when taxed on the total. Source: [GNOME 502853](https://bugzilla.gnome.org/show_bug.cgi?id=502853) (by summary).
  - "it's easy to lose pennies". Source: [Fowler, Money](https://martinfowler.com/eaaCatalog/money.html) (fetched).
  - *Pitfalls:* an expected value computed with the product's own rounding, and only a two-decimal currency tested.
- **C6. An older version as the oracle.**
  - HICCUPPS "History": the present version is inconsistent with past versions; "Comparable products" is its pair. A mismatch is a reason to investigate, not proof; the "old may share the bug" caveat may be the fetch tool's paraphrase. Source: [Bolton, FEW HICCUPPS](https://developsense.com/blog/2012/07/few-hiccupps) (fetched).
  - Characterization tests are "essentially, change detectors". Mask nondeterministic values such as timestamps. A human decides whether a difference was intended. They preserve bugs too. Source: [Wikipedia](https://en.wikipedia.org/wiki/Characterization_test) (fetched).
  - GitHub Scientist runs the control and the candidate, returns the control, compares them, `ignore`s known mismatches and publishes the rest. It is "only safe for wrapping methods that aren't changing data". Source: [Scientist README](https://github.com/github/scientist) (fetched).
  - Old and new stores read the same data; the mismatch rate is a metric. Each mismatch is triaged as either normal eventual consistency or a reproducible bug. Source: A. Morgunov, [problemy-s-doveriem…](https://giftsofprometheus.com/talks/problemy-s-doveriem-kak-nauchitsya-doveryat-ai-agentam-i-pozvolit-migrirovat-kri) (fetched).
  - *Pitfalls:* an old bug kept as expected, diffs full of timestamp noise, known differences not listed so new ones hide among them, and a write executed twice.

**Already on our pages:** test-design.md: hidden edges of Boundary values (leap day, month end, DST, far date); Where bugs hide: Time, Concurrency and order (double submit, two tabs, retry after timeout, job racing the request), Flags and configuration (the off path), Permissions and roles (the refusal path is the test), Counts computed twice, Shared mutable state; the sections Settings with a few states, Combinations of options (pairs, stronger for risky factors), State transitions (two writers). check-selection.md, Permissions and roles: a refusal is two Thens; a second account of the same role tries the first one's id at the API. test-code.md: a date, zone or locale dependent expected value uses the project's clock. requirements.md: units, time zones, currencies; configuration, tenant, locale; "As before" needs a baseline. regression.md Example: fee rounding. None gives these six a section in the page's form (Pays / Rule / Misses / Mistake).

**Candidate outline: test-design.md, six sections in the page's form.** (1) Time and the clock: pays for dates, deadlines, schedules, timers, more than one zone; rule: control the clock, take midnight and 23:59, a UTC date unlike the local one, both DST transitions (gap and repeated hour), a :30 or :45 zone, client clock skew, a future local event kept at its local time when zone rules change; misses zone-rule updates in prod; mistake: green only in the tester's zone. (2) Concurrent and repeated actions: pays for a one-time action, a limit, a balance, a submit; rule: sequential then parallel at the API, the same idempotency key with the same and with different parameters, the stored state read back, records and side effects counted; mistake: the disabled button taken as proof. (3) Flags and configuration states, extending Settings with a few states: prod now, the planned release, fallback or all-off (flag service unreachable), states that broke before; pairs only across flags that interact. (4) Permission matrix: roles x actions x object ownership is the oracle; assert deny cells and default-deny at the API; after a mid-session downgrade; background jobs outside the request; cross-reference check-selection.md, not a repeat. (5) Calculations and money: the expected value from the requirement's rounding rule (where and which mode); halves, per line vs total, a zero- or three-decimal currency, minimum and maximum amounts, prorations and refunds that must sum back; mistake: the oracle copied from the code. (6) An older version as the oracle: pays for a refactor, migration or replacement with no requirement change; rule: the same inputs to old and new, nondeterminism masked, a written list of intended differences, each mismatch triaged, writes never run twice; misses bugs both versions share.

## Trail

**Queries (giftsofprometheus.com):**
- The site search works with `/?q=<term>`. The first pass said there were no hits; that was a WebSearch `site:` query.
- `/?q=regression` gave 53 results; `flaky` gave 4; `QA` gave 25; `feature flags` gave 18. I also read `/topics/quality-operations`, page 1.
- Talks read: your-agent-failed-in-prod; your-agent-fix-just-broke-something-else; rebuilding-ci-for-ai-scale-commit-volume; mcp-powered-crash-investigation; problemy-s-doveriem (migration). All talks there are AI-agent themed; only the parts that carry over to any product are used.

**Queries (open web):** site:giftsofprometheus regression; Google flaky figures; new vs known failures and baselines; risk and change selection, smoke and entry criteria; Mozilla unconfirmed and mozregression; Chromium cannot-reproduce; Zeller ddmin; prices rounding; NIST combinatorial.

**Pages read/fetched:** every page cited above as read or fetched, plus the Google flaky post (comments only).

**Not reached:**
- wiki.mozilla.org: blocked by a bot guard (Anubis), both QA/Bug_Triage_Guidelines and Bugdays/Bug-verification.
- OWASP WSTG authorization-schema page: 404 and redirect; I used the cheat sheet instead.
- Linaro post: 404.
- GitHub blog on Scientist: redirect, not followed.
- Google flaky post body: only the comments came back.
- No source for a regression-report form, or for re-checking stale bugs beyond Chromium and Mozilla.
- Ministry of Testing: not tried.

**One observation to verify:** [Stripe idempotent requests](https://docs.stripe.com/api/idempotent_requests) says "For API v1, Stripe automatically removes keys after they’re at least 24 hours old" (read; the apostrophe is curly on the page).

**snag:** the first pass reported no hits on giftsofprometheus.com -> its site search, `https://giftsofprometheus.com/?q=<term>`, returns results (e.g. 53 for "regression") -> name this URL form in the scout brief.
