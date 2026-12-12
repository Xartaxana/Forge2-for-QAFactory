# Recon t-10144PKP: test data craft page, world practice (verbatim scout digest)

Dispatched by the Lead for plan L-415PKP (forge/specs/20261211-stage-task-and-pages-plan.md). Saved verbatim below.

Lead check (two-pass rule), 2026-12-11: the owner's bootstrap skill (ideal-test-factory qa-bootstrap-framework SKILL.md, step 4 item 11) holds the quoted line verbatim; the Cypress quote "There is no guarantee that this code runs" is in a WebFetch tool result of the scout transcript (trail check: docs.cypress.io best-practices fetched).

---

t-10144PKP scout digest: TEST DATA craft page (world practice)

Labels: **fetched** means I read the page through WebFetch. The quotes come from that extract, which is a small model's rendering of the page, so the wording is close to the page but not a raw copy. **by summary** means I saw the claim only in a search-result summary. **read** means a repo file I read directly.

## A. Practices

1. **Create the data a check needs through the product's own API, not the UI.** Log in programmatically and reach each test's starting point directly instead of replaying earlier UI steps.
   - Why: speed, and failures stay local to the step under test.
   - Pitfall it prevents: slow, brittle chains where a UI step that is not under test breaks every test.
   - Sources:
     - Cypress best practices, fetched: https://docs.cypress.io/app/core-concepts/best-practices — "Test specs in isolation, programmatically log into your application"
     - DORA TDM, fetched: tests "create their own state through application APIs". https://dora.dev/capabilities/test-data-management/

2. **API or direct database: choose by what the check proves.**
   - Use the API when creating the data is part of the behaviour under test, or when you need a black-box view.
   - Use a named, versioned database loader only for states the API cannot reach: legacy, migration, corrupt, or bulk.
   - Back each database-loaded fixture with a contract test: load it, read it back through the API, check its invariants.
   - Record which side effects each path skips: validation, defaults, events, cache or search updates, encryption.
   - Never grant authorisation through a privileged insert.
   - Pitfall it prevents: records the real application could never create.
   - Sources:
     - Oneuptime, fetched: https://oneuptime.com/blog/post/2026-08-23-api-test-fixtures-api-vs-database/view
     - Elixir forum, by summary (search result): "insert(:product) can potentially create a database-valid record that would be impossible to create through the real application". https://elixirforum.com/t/each-tests-should-own-its-setup/76103

3. **Builders and factories: minimal valid defaults; the test sets what it asserts on.**
   - A builder has safe defaults, and the test overrides only the fields that matter to it. One base factory per type holds "the simplest set of attributes necessary"; variants (states) inherit from it.
   - Pitfall it prevents: Object Mother coupling. Many tests depend on canned defaults, so changing one breaks distant tests. A related pitfall: a builder default silently hides a bug that only shows under a non-default status.
   - Remedy for both: set the default, then set the same value explicitly in any test that relies on it.
   - Sources:
     - Fowler ObjectMother, fetched: "Object Mother is just a catchy name for such a factory." https://martinfowler.com/bliki/ObjectMother.html
     - factory_bot best practices, fetched: https://thoughtbot.github.io/factory_bot/defining/best-practices.html
     - Nat Pryce's original article returned 503. Its three features (a field per parameter, safe defaults, fluent overrides) are by summary, via https://murex.github.io/mikado-testbuilders-kata/docs/references/Test_Data_Builders.html
     - The hidden-default warning is by summary: https://dev.to/code_with_kyryl/your-test-fixtures-are-lying-about-what-matters-i2k
     - Google TotT comments, fetched (body not rendered, comments only): "Set defaults, but make your test set those same values". https://testing.googleblog.com/2018/02/testing-on-toilet-cleanly-create-test.html

4. **No Mystery Guest.** A test must not depend on data it cannot show: an external fixture file, shared seed rows, or "the first record of a type". Inline the data or build it in the test.
   - Pitfall it prevents: tests that cannot be read as documentation, and erratic tests.
   - Sources: thoughtbot "Mystery Guest" and "Let's Not", and the Open Catalog of Test Smells, all by summary. https://thoughtbot.com/blog/mystery-guest ; https://test-smell-catalog.readthedocs.io/
   - Not reached: xunitpatterns.com (503).

5. **Data for states and roles.**
   - Make each state a named variant (factory_bot "traits", by summary from the table of contents only).
   - Use one signed-in state per role: log in once per role in a setup step and store separate state files (admin, user). For interactions between roles, use two contexts in one test.
   - When tests change server-side state, use one account per parallel worker; the docs call this "recommended".
   - Auth state files hold "sensitive cookies and headers": keep them out of the repository (gitignore) and delete them when they expire.
   - Source: Playwright auth, fetched. https://playwright.dev/docs/auth
   - Our owner's own material (read) adds a project file of workflow rules: entity states, allowed transitions, and the role for each, so nobody writes a test on an impossible transition.

6. **Isolation and naming for parallel runs.**
   - Derive unique names from run id + worker + test id (or a UUID). Give each worker its own user or data set through a worker-scoped fixture. Write output to a per-test path.
   - Pitfall it prevents: collisions, and order-dependent passes.
   - Sources:
     - Playwright parallel, fetched: tests in separate processes "cannot share any state or global variables". https://playwright.dev/docs/test-parallel
     - Rails gives each test process its own database: by summary only; the parallel section was cut off in my fetch. https://guides.rubyonrails.org/testing.html
     - Django: separate blank test databases, each TestCase in a transaction, fetched: "Separate, blank databases are created for the tests." https://docs.djangoproject.com/en/5.1/topics/testing/overview/
   - Caveat (my inference, not from these sources): transaction rollback does not reach an end-to-end browser test, because the product runs in another process and sees only committed data.

7. **Cleanup.**
   - **Ownership:** delete only the IDs your own setup returned. A name prefix alone proves nothing about who made a record. Register the delete as soon as the create succeeds.
   - **Order and failures:** delete in reverse order (children first). Accept a 404 on a repeated delete. Keep going after a failed delete and report all failures at the end. Never use a broad delete (TRUNCATE, "recent" rows) on a shared database.
   - **Backstop sweeper:** for leftovers, run a guarded sweeper that targets a test-only marker, skips fresh records, caps the count, and supports a dry run.
     - Oneuptime, fetched: "returned resource IDs are the cleanup authority". https://oneuptime.com/blog/post/2026-08-23-clean-api-test-data-parallel-runs/view
     - HashiCorp sweepers, fetched: a name-prefix filter (`test-acc`); run on demand, only in dev accounts. https://developer.hashicorp.com/terraform/plugin/testing/acceptance-tests/sweepers
   - **Timing (counterpoint):** Cypress puts cleanup before a test, not after it: "There is no guarantee that this code runs." It also says "Dangling state is your friend" for debugging (fetched, same Cypress URL).
     - Reconcile: reset or prepare before; delete owned IDs after, best effort; the sweeper is the safety net. Keep the evidence of a red before cleaning up; stand.md already says so.

8. **What never goes into a test.**
   - Hard-coded production ids, environment constants, credentials, and personal data.
   - The owner's bootstrap policy (read) already says: "Хардкод ID и окруженческих значений в тесте — находка критика" (hard-coded ids and environment values in a test are a critic's finding).
   - Credentials and auth state stay out of the repository (Playwright, above).
   - Do not rely on database reads at import time: Django warns "production data could pollute your tests" (fetched).

9. **Synthetic data versus a production copy.**
   - Prefer fake or synthetic data. A production copy is "Hold" on the Thoughtworks Radar, for three reasons:
     - access controls on the source are defeated;
     - test systems are less secure;
     - copying across borders can break privacy law.
   - Masking "tends to be applied only to specific fields". Exceptions such as reproducing a bug: "proceed with caution". Source, fetched (blip from 2021/2022, not on the current radar): https://www.thoughtworks.com/radar/techniques/production-data-in-test-environments
   - DORA pitfalls, fetched: full production copies, unmasked sensitive data, stale data. Remedies: small data slices, mask or hash.

10. **Masking and anonymisation: the legal line.**
    - Pseudonymised data is still personal data. Recital 26, fetched: pseudonymised data "should be considered to be information on an identifiable natural person". Only truly anonymous data falls outside the GDPR. https://gdpr-info.eu/recitals/no-26/
    - EDPB Guidelines 01/2025 (by summary): pseudonymised data stays personal data even when another party holds the key; the key and allocation tables are "pseudonymisation secrets". https://edpb.europa.eu/system/files/2025-02/edpb_summary_202501_pseudonymisation_en.pdf
    - ICO PETs guidance (by summary):
      - synthetic data made from personal data needs a lawful basis;
      - it inherits the source's biases;
      - not every PET anonymises.
      - https://ico.org.uk/media/for-organisations/uk-gdpr-guidance-and-resources/data-sharing/privacy-enhancing-technologies-1-0.pdf
      - The ICO anonymisation page was under maintenance.

11. **Referential integrity.**
    - Masking must be deterministic: the same input gives the same output across tables and databases, so joins hold.
    - Use a salt, or masked values can be reversed.
    - A subset must keep its key relationships; breaking them is "one of the main risks of subsetting".
    - Sources, by summary; vendor material (Redgate, Perforce); the Redgate page returned 404 on fetch: https://www.perforce.com/blog/pdx/deterministic-masking ; https://www.perforce.com/blog/pdx/database-subsetting
    - For data a test builds itself: create parents first and link by returned ids, never by guessed ids (my inference, consistent with the ownership rule in practice 7).

12. **Boundary and odd data.**
    - Names: don't assume ASCII, a fixed length, a first-plus-last split, a fixed case, or that names never change.
      - Falsehoods about names, fetched: "All of these assumptions are wrong." https://www.kalzumeus.com/2010/06/17/falsehoods-programmers-believe-about-names/
      - W3C, fetched: use UTF-8 throughout; character counts differ from byte counts; allow one-letter names; don't require a family name. "Don't require names to be entered all in upper case". https://www.w3.org/International/questions/qa-personal-names
    - Big List of Naughty Strings, fetched (zero-width spaces, U+0000, EICAR): "only on software you own"; not a substitute for security testing. https://github.com/minimaxir/big-list-of-naughty-strings

13. **Random data: seed it and log the seed.**
    - Seed the generator before any data is generated. Print the seed, rerun with it, and pin the generator's version.
    - Counterpoint: random values in fixtures make failures hard to read.
    - Sources, by summary: https://tessl.io/registry/testland/flake-pattern-reference/files/references/environment-and-randomness-fixes.md ; https://dev.to/jetthoughts/stop-using-faker-and-random-data-in-the-test-fixtures-4cg7

14. **Data for manual passes.**
    - The charter lists what the tester will use (test accounts, data, environments), and anything that needs preparation is flagged before the session.
    - A session report lists its data files. Personas serve as a source of test ideas.
    - Sources, by summary: https://www.virtuosoqa.com/post/test-charter ; https://smartbear.com/blog/personas-based-testing/
    - I found no single source that prescribes preparing accounts in given states.

15. **The project's data policy is the default to adopt.**
    - The owner's material (read: `/home/user/ideal-test-factory/.claude/skills/qa-bootstrap-framework/SKILL.md`):
      - step 4 item 11 is a machine contract: a naming pattern such as `e2e-{run}-{random}`, `cleanup_required`, allowed sources, and what is forbidden;
      - step 2 derives the needs of the `clients` and `data` layers from recurring preconditions (role accounts, records in a state X), "через API, минуя UI" (through the API, bypassing the UI).
    - DORA measures (fetched): time spent managing data, how many tests run without acquiring extra data, data freshness.

**giftsofprometheus.com (fetched)**
- The catalogue is AI-agent oriented. Searches: "тестовые данные" 66 hits, all loose matches; "test data" 153 hits, none on test data management; "анонимизация" 0 hits.
- One relevant item: "Как agents совершенствуются, пока вы спите" (How agents improve while you sleep) https://giftsofprometheus.com/talks/agents-that-self-improve-while-you-sleep. Its chapter at 18:51, "Наборы данных сбоев и живые фикстуры" (failure datasets and living fixtures): failed production cases become a regression dataset. Nothing on masking is visible; the transcript needs login.
- This links to practice 10: a production failure that becomes a fixture needs its personal data masked first. That link is my inference.

## B. Already on our pages (overlap; do not repeat; link instead)

- **stand.md, Craft:**
  - a check creates, verifies and cleans up its own deterministic data, and "the first available" record is a defect unless the type is declared shared seeded data;
  - accounts and data come the project's way first; otherwise a generated-name account, never a global admin;
  - data marked real is masked in every artifact;
  - credentials only where the project keeps them, never in a test;
  - a fixture the Then never asks for: build the minimum through the API;
  - checks sharing a mutable resource get one `check_group`; `parallel_max`;
  - error output is captured before cleanup;
  - a case states its stand needs before step 1;
  - the factory owns data seeding.
- **test-code.md:**
  - search for the project's existing data builders and fixtures before writing new ones;
  - date, time, locale or randomness goes through the project's clock or seed hook;
  - every value an assertion depends on is set in the test, and builders supply only what no assertion reads (this covers practice 3's core).
- **test-design.md:**
  - hidden edges (data type limits, stored length);
  - the data inside a state;
  - migrations and old data;
  - the second run and undo find cleanup bugs;
  - what the flow leaves behind.
- **manual-pass.md:**
  - the stated start of a pass (build, account, data, screen);
  - quoted personal data is masked in what you write.
- **First recon pass (`forge/specs/recon/20261211-t-10137PKP-tester-activities.md`):** A15 (DORA TDM) and candidate page 6 "test-data". Do not repeat.

**New relative to these pages:**
- the API-versus-database decision and the contract test;
- role and auth-state data;
- cleanup ownership, order and the sweeper;
- the pseudonymised-is-personal legal line and the production-copy "Hold";
- deterministic masking and referential integrity;
- names and Unicode corpora;
- logging the seed of random data;
- the charter's data line;
- the project's data policy contract as the default.

## C. Candidate section outline (test-data page)

1. The project's data policy first: naming pattern, `cleanup_required`, allowed sources, forbidden data. Absent a policy, the defaults below apply.
2. Creating data for a check: API over UI; the database only through a named loader for states the API cannot reach, plus a contract test; builders with minimal valid defaults (link test-code for the assertion-value rule).
3. States and roles: a named variant per state; one auth state per role; one account per worker when tests mutate server state; auth files are secrets.
4. Isolation and naming in parallel runs: the run/worker/test id pattern; no shared mutable data without a `check_group` (link stand).
5. Cleanup: delete owned ids in reverse order; tolerate 404; continue after a failure and report it; prepare before; guarded sweeper; keep the evidence of a red.
6. What never goes into a test: production ids, environment constants, credentials, auth state, personal data.
7. Synthetic versus masked production data: pseudonymised is still personal data; a production copy only by the project's word; deterministic, salted masking keeps references intact.
8. Odd and boundary data: names, scripts, encodings, byte versus character length, naughty-string corpora (only on our own product); seed and log any random data.
9. Data for manual passes: the charter's data and account line, prepared before the session, masked in notes (link manual-pass).

## D. Trail

- **Queries:**
  - giftsofprometheus.com site search ("тестовые данные", "test data", "фикстуры", "анонимизация") and its /agent page;
  - Nat Pryce test data builders;
  - production data in test environments (Thoughtworks Radar);
  - the Mystery Guest smell;
  - deterministic masking and referential integrity;
  - EDPB pseudonymisation;
  - e2e cleanup with unique prefixes and sweeps;
  - Faker seed reproducibility;
  - exploratory-testing charter data;
  - ICO synthetic data / PETs;
  - database insert versus API setup.
- **Fetched:** giftsofprometheus home, search results and one talk; Cypress best practices; Playwright parallel and auth; Fowler ObjectMother; factory_bot index and best practices; Google TotT (comments only); gdpr-info Recital 26; DORA TDM; Kalzumeus names; W3C names; BLNS; Thoughtworks Radar blip; Django testing; Rails testing (first 100k characters); HashiCorp sweepers; oneuptime (2 articles).
- **Not reached:**
  - natpryce.com (503); xunitpatterns.com (503); web.archive.org (blocked);
  - ICO anonymisation (maintenance); Redgate masking page (404); Medium/Gluck (403);
  - factory_bot sequences body (table of contents only);
  - giftsofprometheus transcripts (login) and its MCP/CLI (account; non-goal).
- **Beyond the manifest, read only:** stand.md, test-code.md, test-design.md, manual-pass.md, SKILL.md, and the first-pass recon.
- **Suggested check for the Lead:** the Cypress page's after/afterEach anti-pattern ("There is no guarantee that this code runs."), or the Thoughtworks blip "Fake data is a safer approach".

snag: the Playwright parallel extract also mentioned "named locks" for shared resources; I could not confirm it, so I left it out -> the designer should not cite it -> re-fetch the page if it is needed.
