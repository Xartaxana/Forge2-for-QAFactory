# Recon t-10138PKP: second world-practice pass on tester work (verbatim scout digest)

Dispatched by the Lead for plan L-415PKP (forge/specs/20261211-stage-task-and-pages-plan.md). Saved verbatim below.

Lead check (two-pass rule), 2026-12-11: scratchpad t-10138PKP-1/dl/htsm.txt line 221 reads "Concurrency: more than one thing happening at once (multi-user, time-sharing, threads, and semaphores, shared data)." -- matches the digest; line 45 holds "Challenge every claim" -- matches R15.
Trail check: the scout transcript holds developsense.com/htsm (9 hits) and the talk fixing-the-pr-bottleneck (7 hits), as the trail says.

---

t-10138PKP scout digest: second pass on tester work. These are items not in rows 1-37 of the index, not in the first pass, and not on the owner's "later" list (coverage assessment, faster runs, case upkeep, integration/release testing, risk-based testing, regression on request).

I wrote nothing to the repo. The HTSM PDF and its text are in /tmp/claude-0/s/677096537136/scratchpad/t-10138PKP-1/dl/ (htsm.pdf, htsm.txt).

Labels used below:
- "by summary": the claim comes from the WebSearch synthesis, not from a page I read.
- "read": I read the text directly (pdftotext).
- "fetched": the WebFetch tool returned a paraphrase of the page.

## (a) By kind of request

- **R1. Reproduce a customer or support report.** Collect version, device or browser, account state, data and logs. Make several recorded attempts and cut the case down to the smallest one. Close as "not reproduced under conditions X", never as a bare "cannot reproduce". Product: repro steps plus a matrix of conditions tried. Postings say "Reproduce and validate customer-reported issues" (by summary). Sources: [Workable QA JD](https://resources.workable.com/qa-engineer-job-description), [Testlio](https://testlio.com/blog/issue-reproduction-why-reproducing-bugs-matter) (by summary).
- **R2. Help with a live production problem.** Read application logs, correlate the incident with releases and flags, then copy the failing conditions to a test stand. Product: a narrowed cause and a regression test. Postings ask for the ability to "analyse application logs and troubleshoot production issues" (by summary). Source: the same job-board search.
- **R3. Check analytics events against the tracking plan.** Check event names, required parameters and their types, duplicates and missing events. Check that web, iOS and Android send the same events, that test events stay out of prod, and that nothing fires before consent (the consent part is practice, no source found). Product: a plan-vs-actual table. Sources: [Mixpanel data QA](https://docs.mixpanel.com/guides/guides-by-workflow/ensure-data-quality.md), [HackerNoon](https://hackernoon.com/testing-analytics-events-a-guide-for-qa-engineers) (by summary).
- **R4. Test feature flags.** Cover the flag states prod has now, the states planned for the release, and an all-off baseline (as if the flag service were down). Use pairwise only for flags that interact, force states for manual QA, and run a smoke check after each flag change. LaunchDarkly: "never test all combinations of all possible feature flags" (by summary). Sources: [LaunchDarkly](https://launchdarkly.com/docs/guides/flags/testing-code), [Optimizely](https://docs.developers.optimizely.com/full-stack-experimentation/docs/choose-qa-tests) (by summary).
- **R5. Check an A/B experiment before and after launch.** Variants should differ only in the change under test. Check that assignment and bucketing work, and run a sample-ratio-mismatch check in the first 24-48 h. Product: a go/no-go note on whether the experiment is valid. Sources: [Spotify SRM](https://confidence.spotify.com/glossary/sample-ratio-mismatch), [Microsoft ExP](https://www.microsoft.com/en-us/research/articles/diagnosing-sample-ratio-mismatch-in-a-b-testing/) (by summary).
- **R6. Test concurrency and double actions.** Send parallel identical requests, double-click submit, open the same form in two tabs, then check the action ran once. Product: race-condition findings. HTSM: "Concurrency: more than one thing happening at once" (read). Sources: [OWASP race conditions](https://wiki.owasp.org/index.php/Testing_for_Race_Conditions), [PortSwigger](https://portswigger.net/web-security/race-conditions) (by summary).
- **R7. Test time zones, DST and the clock.** Cover midnight and 23:59, cases where the UTC date differs from the local date, DST start and end in both hemispheres, and +05:45 or −03:30 zones. Remember that a calendar day is not always 24 h. Use a fake clock. HTSM Function: "time-out settings; periodic events; time zones; business holidays" (read). Sources: [NashTech](https://blog.nashtechglobal.com/date-and-time-testing-finding-hidden-time-zone-bugs/) (by summary). The [Google TotT "Time is Random"](https://testing.googleblog.com/2008/04/tott-time-is-random.html) body was not visible; its comments propose injecting a clock.
- **R8. Verify a deploy in prod.** Confirm the live build is the expected commit, run a short read-only smoke suite, check error rates, and report PASS/FAIL with the commit SHA. Overlaps first-pass A26 and the owner's release testing; what is new here is the deploy check itself. Sources: [smoke test standards](https://tydukes.github.io/coding-style-guide/05_ci_cd/smoke_test_standards), [New Relic](https://newrelic.com/blog/apm/smoke-testing-with-synthetic-monitors) (by summary).
- **R9. Verify a rollback.** Roll back to version N-1 and check that data written by version N still reads, that schema and flags fit, and that the old version serves. First-pass A33 has rollback only for data migration. Source: [deploy checklist](https://www.deployhq.com/blog/the-ultimate-deployment-checklist-ensuring-smooth-and-successful-releases.md) (by summary); the detail is practice.
- **R10. Support UAT.** Draft or review UAT scripts from business flows, prepare data, support the business testers, log and retest defects. Sign-off is the business's decision. One source: "the decision is never that of the QA team" (by summary). Sources: [Stanford UIT UAT](https://uit.stanford.edu/pmo/UAT), [Edinburgh UAT plan](https://www.projects.ed.ac.uk/project/res032/user-acceptance-test-plan/user-acceptance-test) (by summary).
- **R11. Run a beta, dogfood or bug bash.** Admit testers in stages, take feedback through one intake, remove duplicates, triage against exit criteria. Sources: [Centercode beta glossary](https://www.centercode.com/glossary/beta-testing), [Joel, beta tips](https://www.joelonsoftware.com/2004/03/02/top-twelve-tips-for-running-a-beta-test/) (by summary). I found no source for running a bug bash.
- **R12. Review someone else's test code or PR as a tester.** Look for tests that repeat constants from the code, mocks that cannot fail, and source-order checks; put a blast-radius summary on the PR. First-pass A37 covers only agent-made tests. The talk (fetched; the fetch tool returned it in Russian, its translation): "Ревьюер по умолчанию коммитит исправления, а не оставляет комментарии" ("by default the reviewer commits fixes rather than leaving comments"). Sources: [talk](https://giftsofprometheus.com/talks/fixing-the-pr-bottleneck); SDET postings, e.g. [Betterteam](https://www.betterteam.com/sdet-job-description) (by summary).
- **R13. Review a design or change for testability.** Ask for logs, test ids, hooks, ways to force states, and a seam for the clock. Postings: "improving application testability through collaboration with developers" (by summary). HTSM Function "Testability" (read); ISO 25010 Maintainability→Testability (fetched).
- **R14. Test a dependency, SDK or OS upgrade.** Read the changelog, rebuild, rerun on the new OS beta and on real devices. Apple: "test your app on every released beta" (by summary). Source: [Apple, testing a beta OS](https://developer.apple.com/documentation/xcode/testing-a-beta-os.md).
- **R15. Test the product's claims and docs.** Test every claim in the help, release notes, SLA, API docs and error texts, and run the docs' examples. HTSM Claims Testing: "Challenge every claim" (read). Source: [Deno doc tests](https://docs.deno.com/runtime/test/doc_tests.md) (by summary).
- **R16. Compare old and new side by side (parallel, shadow or comparison run).** Run the old and new system on the same inputs and diff the outputs; the old version is the oracle. Guru99 "Parallel Testing" and "Comparison Testing" (fetched). Source: [Guru99](https://www.guru99.com/types-of-software-testing.html).
- **R17. Re-check stale open bugs on the current build.** Mark each as still there, fixed or duplicate. Practice, no source found.
- **R18. Test settings and configuration combinations.** Find the minimal and the optimal configuration. Guru99 "Configuration Testing" (fetched).

## (b) By product feature area

- **F1. Payments.** Use provider test cards for success, decline, insufficient funds and dispute. 3DS needs its own test card. Cover refunds, a delayed answer marked pending rather than failed, duplicate webhooks, and rounding per subtotal, tax line and total. Stripe: "only the 3DS-specific cards effectively test your 3D Secure integration" (by summary). Sources: [Stripe testing](https://docs.stripe.com/testing), [Testlio](https://testlio.com/blog/ultimate-guide-to-payments-testing).
- **F2. Search.** Keep a fixed judgment list of queries with graded relevance and track nDCG and precision to catch ranking regressions. Add the functional cases: empty query, typos, special characters, filters, sort and pagination (practice). Source: [Elastic judgment lists](https://www.elastic.co/search-labs/blog/judgment-lists) (by summary).
- **F3. File upload.** Test size limits just under, at and over the limit, separately on frontend and backend. Check type by content, not by Content-Type. Try double extensions, the EICAR file, a zip bomb and zip path traversal, and check virus scanning. Resumable uploads: no source found. Sources: [OWASP File Upload Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html), [WSTG-BUSL-09](https://owasp.org/www-project-web-security-testing-guide/stable/4-Web_Application_Security_Testing/10-Business_Logic_Testing/09-Test_Upload_of_Malicious_Files) (by summary).
- **F4. Email.** Capture mail in a sandbox inbox. Check rendering in Gmail, Outlook, mobile and dark mode; links that point to the right environment; personalisation fallbacks; unsubscribe (marketing only); spam placement. Sources: [MailSlurp checklist](https://www.mailslurp.com/guides/email-rendering-qa-checklist/), [Litmus](https://www.litmus.com/blog/email-testing-and-qa) (by summary).
- **F5. Push notifications and deep links.** Cover foreground, background and killed app; cold vs warm start; logged-in vs logged-out landing; deleted target content; null payload fields. First-pass A29 named notifications; deep links are new. Sources: [QAwerk](https://qawerk.com/blog/push-notification-testing/), [Courier](https://www.courier.com/guides/mobile-notification-test-cases) (by summary).
- **F6. Auth and sessions (functional side).** Check that timeout and logout end the session on the server, concurrent sessions and "log out everywhere", reset-token expiry and reuse, MFA, lockout after failed logins, cookie attributes. Source: [OWASP WSTG 4.4/4.6](https://owasp.org/www-project-web-security-testing-guide/latest/4-Web_Application_Security_Testing/06-Session_Management_Testing/) (by summary).
- **F7. Roles and tenants.** Use the permission matrix as the oracle and assert the deny cells and default-deny. Try CRUD with another tenant's credentials, background jobs outside the request context, and a user downgraded mid-session. One guide: "Every cell is a test case" (by summary). Source: [helpmetest multi-tenant](https://helpmetest.com/blog/multi-tenant-saas-testing-guide/).
- **F8. Offline and sync.** State the conflict rule first. Then: the same record edited offline on two devices; delete on one device vs edit on another; app killed mid-sync; server applied the change but the acknowledgment was lost; offline for 24 h+ with an expired token; resend without duplicates. Source: [qaskills offline sync](https://qaskills.sh/blog/mobile-offline-mode-testing-sync) (by summary).
- **F9. Reports, dashboards, import and export.** Dashboard numbers must equal the source data; check totals and rounding; check CSV encoding (UTF-8, BOM, Windows-1252), delimiters, multi-line cells, a round trip (export then reimport) and large files. HTSM Interfaces "Import/export" (read). Sources: [Qase CSV](https://docs.qase.io/en/articles/9855721-working-with-the-qase-csv-format) (by summary).
- **F10. Scheduled jobs (cron).** Shorten the schedule for testing. Check runs that overlap, DST windows (a job may run zero or two times), idempotency and recovery after failure. Sources: [Keploy cron](https://dev.to/keploy/how-to-test-cron-jobs-a-complete-guide-34di) (by summary); HTSM "periodic events" (read).
- **F11. Webhooks and queues.** A mock endpoint returns 500; check retries with backoff, the dead-letter queue and replay, duplicate delivery (process each event ID once), malformed payloads, out-of-order delivery. Source: [Hookdeck](https://hookdeck.com/webhooks/guides/complete-guide-webhook-testing.md) (by summary).
- **F12. Caching and CDN.** Fresh window, 304 revalidation, purge propagation (poll the cache-status header, do not sleep), Vary, the browser's own cache. Source: [DEV cache headers](https://dev.to/jeff_pdc/testing-cache-invalidation-headers-5bk1) (by summary). Rate limiting and 429 behaviour: practice, no source found.
- **F13. Calculations and money.** Check rounding, currency, tax and pro-ration. HTSM Function "Calculation" (read).
- **F14. Data lifecycle.** Check create, read, update and delete on one entity; soft delete; retention; what is left behind after deletion. HTSM Data "Lifecycle" (read).
- **F15. Public web pages.** Titles and meta, canonical, robots, sitemap, 404 and 301. Practice, no source found.

## (c) ISO/IEC 25010 (2023, per [iso25000.com](https://iso25000.com/index.php/en/iso-25000-standards/iso-25010), fetched) and [HTSM 6.0](https://developsense.com/htsm) (read): characteristics not yet named

- **Q1. Safety** (ISO; HTSM Reliability "Safety"). Operational constraint, fail safe, hazard warning, safe integration. The tester forces failures and checks that a safe state and warnings follow. Row 36 is only a pack on demand.
- **Q2. User error protection** (ISO Interaction capability). Confirmations, undo, guards against destructive input.
- **Q3. Self-descriptiveness and appropriateness recognizability** (ISO). The UI shows what it can do without docs.
- **Q4. User engagement / Charisma** (ISO; HTSM "Aesthetics, Uniqueness, Entrancement, Image"). A polish and brand-consistency review.
- **Q5. Inclusivity** (ISO, separate from accessibility). Varied circumstances: slow network, old devices, unusual names and scripts.
- **Q6. Accountability and non-repudiation** (ISO Security). Audit-log tests: every action is traced to one actor and the log cannot be changed.
- **Q7. Resistance** (ISO Security). The system keeps serving under attack load (rate limits, abuse).
- **Q8. Supportability** (HTSM Development). Useful logs, error ids shown to the user, admin tools, alerts that really fire and reach the right destination, runbook links that open, secrets redacted from logs. Row 32 uses logs as an oracle; testing the alerts themselves is new. Source: [DEV alert testing](https://dev.to/137foundry/how-to-test-whether-your-alerts-actually-fire-before-you-need-them-336p) (by summary).
- **Q9. Data integrity** (HTSM Reliability). Checks after crashes and concurrent writes.
- **Q10. Scalability, both directions** (ISO Flexibility; HTSM). Growing and shrinking workloads.
- **Q11. Replaceability** (ISO). The product takes over from an older or competing product: data import and the same tasks (pairs with R16).
- **Q12. Administration and uninstallation** (HTSM Installability) and **Startup/Shutdown** (HTSM Function).
- **Q13. Manual-support testing** (Guru99). Testing the human procedures around the system, such as back-office steps.

## Candidate pages or sections, one line why each

1. **reproduce-and-triage** (new; R1, R2, R17): the most common inbound request in postings; row 16 covers only our own red tests.
2. **release-and-deploy** (new, merge with the owner's integration/release testing; R8, R9, R14, smoke after a flag change): deploy, rollback and platform-upgrade checks have no home now.
3. **analytics-and-experiments** (new; R3, R5): event and A/B checks need a tracking-plan oracle that no page has.
4. **acceptance-and-beta** (new; R10, R11): working with outside testers and sign-off is a different role from executing checks.
5. **review** (sections in test-code and requirements; R12, R13, R15): reviewing others' tests, testability and claims.
6. **test-design new sections**: time and scheduling (R7, F10); concurrency and multi-user (R6); flags and configuration combinations (R4, R18); permission matrix (F7); calculations (F13); data lifecycle (F14); comparison oracle (R16). Each is a technique that recurs across features.
7. **Feature-area packs on demand**: payments, search, files and import-export-reports, messaging (email, push, deep links), offline-sync, async (webhooks, queues). Each has its own checklist and test tools.
8. **Additions to the L-409PKP NFR plan**: audit/accountability and resistance in security (Q6, Q7); session functions F6 in security; inclusivity in a11y (Q5); user error protection, self-descriptiveness and charisma in usability (Q2-Q4); supportability and alert tests in resilience (Q8); scale-down in performance (Q10); safety in the regulated pack (Q1).

## Trail

**Queries:** QA JD (customer repro, UAT); feature flags; analytics events; time zones and DST; payments (3DS, webhooks); offline sync; email; file upload; search relevance; HTSM criteria; concurrency; post-deploy smoke and rollback; SDET JD; Google TotT time; auth and sessions; beta and dogfood; A/B SRM; RBAC and tenants; CSV import/export; giftsofprometheus site search (no hits); push and cron; upgrade and back-compat; test lead JD; alert testing; webhooks and queues; customer repro; dependency and OS beta; UAT support; docs testing; CDN caching.

**Fetched:**
- iso25000.com 25010 pages: ?start=4 and ?start=6 (page 1 showed only four characteristics).
- developsense.com/htsm PDF (HTSM v6.0, 2/8/2024). The satisfice.com download returned HTML twice, gated.
- Guru99 list of types.
- giftsofprometheus.com home and the talk fixing-the-pr-bottleneck.
- Google TotT (comments only).

**Excluded as already covered:** API and contract, mocks, test data, flaky tests, chaos, ML, migration, mobile interrupts, install/upgrade (row 34), and back-compat of API versions (row 24).

**Not done:**
- Ministry of Testing: not tried (it gave 403 in the first pass).
- The BrowserStack and Software Testing Help catalogues were not opened.
- The test-lead search found nothing on estimation or triage meetings.
- Resumable-upload and rate-limit sources: none found.

**One line to verify:** in /tmp/claude-0/s/677096537136/scratchpad/t-10138PKP-1/dl/htsm.txt, the Time section reads "Concurrency: more than one thing happening at once (multi-user, time-sharing, threads, and semaphores, shared data)."

**snag:** satisfice.com serves the HTSM PDF only through a JS download -> a curl/WebFetch scout gets HTML -> use the developsense.com/htsm copy (v6.0, 2024).
