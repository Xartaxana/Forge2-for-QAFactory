# t-10960SDF study: testing CONCURRENCY for one change or story

Fetched 2026-12-24. Web reachable. Untagged claims rest on the page at the URL; `synthesis` = my inference.
Out of scope except at the seam: duplicate/out-of-order messages, overlapping job runs, load.

## Sources

S1 https://www.postgresql.org/docs/current/transaction-iso.html -- PostgreSQL 19 manual, isolation levels; read whole.
S2 https://www.postgresql.org/docs/current/explicit-locking.html -- locks; read row locks, deadlocks.
S3 https://www.postgresql.org/docs/current/applevel-consistency.html -- integrity checks in the app; read 13.4.
S4 https://www.postgresql.org/docs/current/mvcc-serialization-failure-handling.html -- retry rules; read whole.
S5 https://dev.mysql.com/doc/refman/8.4/en/innodb-transaction-isolation-levels.html -- MySQL 8.4 levels; read defaults, each level.
S6 https://dev.mysql.com/doc/refman/8.4/en/innodb-locking-reads.html -- FOR SHARE / FOR UPDATE; read the opening.
S7 https://dev.mysql.com/doc/refman/8.4/en/innodb-deadlock-detection.html -- detection, lock wait timeout; read whole.
S8 https://raw.githubusercontent.com/ept/hermitage/master/README.md -- tests of what isolation levels really prevent; read whole.
S9 https://jepsen.io/analyses/mysql-8.0.34 -- Jepsen analysis; read summary, repeatable read, limits.
S10 https://jepsen.io/analyses/postgresql-12.3 -- Jepsen analysis; read summary, results, limits.
S11 https://www.cs.columbia.edu/~junfeng/10fa-e6998/papers/concurrency-bugs.pdf -- Lu et al., ASPLOS 2008, 105 bugs in MySQL, Apache, Mozilla, OpenOffice (course copy); read abstract, findings.
S12 https://www.usenix.org/system/files/conference/osdi14/osdi14-paper-yuan.pdf -- Yuan et al., OSDI 2014, distributed system failures; read findings, timing.
S13 https://portswigger.net/web-security/race-conditions -- Web Security Academy, race conditions; read whole.
S14 https://go.dev/doc/articles/race_detector and https://go.dev/blog/race-detector -- Go race detector docs and blog.
S15 https://clang.llvm.org/docs/ThreadSanitizer.html -- TSan docs; read intro, options, adaptive delay.
S16 https://raw.githubusercontent.com/openjdk/jcstress/master/README.md -- Java concurrency stress harness; read whole.
S17 https://microsoft.github.io/coyote/ -- systematic concurrency testing for .NET; read front page.
S18 https://apple.github.io/foundationdb/testing.html -- deterministic simulation; read the simulation part.
S19 https://www.microsoft.com/en-us/research/wp-content/uploads/2016/02/asplos277-pct.pdf -- Burckhardt et al., ASPLOS 2010, randomized scheduler; read abstract, intro.
S20 https://www.microsoft.com/en-us/research/publication/iterative-context-bounding-for-systematic-testing-of-multithreaded-programs/ -- Musuvathi, Qadeer, abstract only.
S21 https://mir.cs.illinois.edu/marinov/publications/LuoETAL14FlakyTestsAnalysis.pdf -- Luo et al., FSE 2014, flaky tests; read findings.
S22 https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/ETag , .../Headers/If-Match , .../Status/409 , .../Status/412 -- MDN.
S23 https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/ -- IETF draft (dated November 2026, not a standard); read behaviour, errors.
S24 https://docs.stripe.com/api/idempotent_requests -- vendor contract; read the idempotency section.
S25 https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html -- practitioner text on distributed locks.
S26 https://playwright.dev/docs/browser-contexts -- isolated browser contexts.
S27 https://docs.python.org/3/library/threading.html -- Barrier object.

## Practices worth carrying

P1 Find where the story can collide: ask whether two or more requests can operate on the same record; different records usually cannot collide. Skip endpoints with no critical effect. S13 https://portswigger.net/web-security/race-conditions
P2 Look for check-then-act: "not used yet? apply, then mark used" leaves a race window; typical harm: a code or gift card redeemed twice, spend over balance, rating twice, rate limit bypassed. S13 https://portswigger.net/web-security/race-conditions
P3 Look past one endpoint: two endpoints touching the same data (pay while adding to cart), hidden sub-states inside one request, an object built in several steps, work done after the response (email). S13 https://portswigger.net/web-security/race-conditions
P4 Read-then-write in code: a plain SELECT followed by insert/update in one transaction "does not give enough protection"; expect FOR UPDATE / FOR SHARE or another guard. S6 https://dev.mysql.com/doc/refman/8.4/en/innodb-locking-reads.html
P5 A single-statement change (balance = balance + 100) applies to the updated row version under PostgreSQL Read Committed; complex search conditions can still give surprising results, so the shape of the query matters. S1 https://www.postgresql.org/docs/current/transaction-iso.html
P6 Find the actual isolation level. Defaults: PostgreSQL Read Committed (S1), MySQL InnoDB Repeatable Read (S5). The same level name means different things across databases; PostgreSQL Repeatable Read is snapshot isolation. S9 https://jepsen.io/analyses/mysql-8.0.34 ; S8 https://raw.githubusercontent.com/ept/hermitage/master/README.md
P7 Do not expect Repeatable Read to stop a lost update in MySQL: Hermitage marks it not prevented and Jepsen confirmed lost update, G2-item, G-single. PostgreSQL Read Committed (default) does not prevent lost update either; its Repeatable Read does. S8 https://raw.githubusercontent.com/ept/hermitage/master/README.md ; S9 https://jepsen.io/analyses/mysql-8.0.34
P8 Write skew (two transactions each read what the other then changes, both commit, a rule over both rows breaks) is possible under snapshot-type levels; only serializable stops it, and business rules under Repeatable Read need explicit locks. S8 https://raw.githubusercontent.com/ept/hermitage/master/README.md ; S3 https://www.postgresql.org/docs/current/applevel-consistency.html
P9 Where the product uses Repeatable Read or Serializable, a conflicting transaction is aborted (SQLSTATE 40001) and must be retried whole, including the deciding logic; check the user sees a retry or a clear refusal, not a server error. S4 https://www.postgresql.org/docs/current/mvcc-serialization-failure-handling.html
P10 A check-first "is the key free?" is not the defence; a unique constraint is. Concurrent inserts can still raise unique violations (23505), which the product must turn into a proper answer. S4 https://www.postgresql.org/docs/current/mvcc-serialization-failure-handling.html ; S13
P11 Edit of a record another user holds open: the save carries the version it read (If-Match with ETag); a stale one gets 412 and overwrites nothing. A weak ETag (W/) never matches under If-Match. S22 https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/If-Match
P12 409 means conflict with the current state of the resource (MDN shows it for a second concurrent job); use the code the project documents. S22 https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/409
P13 Idempotency key, check three cases: retry after completion (same result), retry while the first still runs (draft: 409), same key with another payload (draft: 422). The draft is not a standard. S23 https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/
P14 Sources differ on a replayed failure: Stripe API v1 returns the saved first result "including 500 errors" and does not save one when the request conflicts with a concurrent execution; v2 retries failed work. The draft says a retry gets a response consistent with the user's intent. Read the product's own contract. S24 https://docs.stripe.com/api/idempotent_requests ; S23
P15 A distributed lock that guards correctness can fail when its holder pauses past the lease; the protected store should check a fencing token. A lock used only to save work has a much milder failure; know which one this is. S25 https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html
P16 Provoke, do not wait: first send the requests in sequence to learn normal behaviour, then the same group at once; any deviation is a clue, including second-order effects (extra email, later state). S13 https://portswigger.net/web-security/race-conditions
P17 Simultaneous send is not simultaneous processing. Over HTTP/2 a single packet can carry 20-30 requests, HTTP/1 uses last-byte sync; more than two requests helps against server jitter. A session lock (PHP native sessions) can serialize everything and hide the bug: use separate sessions. S13 https://portswigger.net/web-security/race-conditions
P18 In code, release threads together with a barrier (all block until the set number have arrived). S27 https://docs.python.org/3/library/threading.html
P19 Force the interleaving: a short wait at the suspect spot (in a copy of the code or test) turns a rare failure into a constant one and names the race; async-order flaky tests are often shown by changing delays. `synthesis` for a debugger breakpoint between check and act or a slowed dependency. S21 https://mir.cs.illinois.edu/marinov/publications/LuoETAL14FlakyTestsAnalysis.pdf
P20 Two actors are usually enough to start: 101 of 105 examined bugs (96%) involve no more than two threads (S11 finding 3); 97% of deadlock bugs are two threads over at most two resources; 92% trigger with an order among at most 4 memory accesses. But 34% of non-deadlock bugs involve more than one variable. Thread-level study of C/C++ servers and clients, not web requests. S11 https://www.cs.columbia.edu/~junfeng/10fa-e6998/papers/concurrency-bugs.pdf

### Anomalies as seen from outside (names and levels: S1, S8; "outside" column is `synthesis`)

| name | what a tester sees | per the docs it can occur at |
|---|---|---|
| dirty read | data shown that was never committed | Read Uncommitted (MySQL); never in PostgreSQL (S1) |
| non-repeatable read | the same value differs twice in one operation | Read Committed and below (S1) |
| phantom | a re-run query returns new or fewer rows | PG: Read Committed (not its Repeatable Read, S1); MySQL Read Committed (S5) |
| lost update | two saves succeed, one effect is missing | PG Read Committed; MySQL Repeatable Read and below (S8) |
| write skew | a rule over several rows is broken though each write looked legal | any level below serializable (S8) |
| double spend / limit overrun | limit, balance or one-time code used twice | application check-then-act (S13) |
| duplicate creation | two records where the rule says one | no unique constraint behind the check (S4, S13; `synthesis`) |

Note: the SQL standard names which anomalies must not occur; a database may be stricter (S1). Documentation can also be wrong: Jepsen found PostgreSQL 12.3 "serializable" allowed G2-item, a bug (S10).

### Defences and the outside check (check column is `synthesis` unless cited)

| defence | outside check |
|---|---|
| optimistic lock (version/ETag, 412 or 409; S22) | read twice, save A, save stale B: refused; stored state holds A |
| pessimistic lock (FOR UPDATE; S2, S6) | second writer waits then proceeds on the new value, or gets a clear timeout |
| unique constraint (S4, S13) | parallel creates: one row, others a documented refusal, no 500 |
| idempotency key (S23, S24) | P13; count records and charges, not only answers |
| atomic operation / one transaction (S13) | N parallel increments: final value = start + accepted ones |
| serializable + retry (S1, S4) | parallel conflict: no rule broken, no raw serialization error to the user |

SELECT FOR UPDATE in PostgreSQL blocks others only until the holder ends; a blocked writer then proceeds unless the row was actually updated (S3 https://www.postgresql.org/docs/current/applevel-consistency.html): a lock existing in code is not yet a guarantee.

### Tools for races in code

- Go: `go test -race`; "only finds races that happen at runtime", so run realistic workloads; blog: "will not issue false positives"; cost memory 5-10x, time 2-20x. S14 https://go.dev/doc/articles/race_detector ; https://go.dev/blog/race-detector
- TSan (C/C++): compiler instrumentation; 5x-15x slowdown; uninstrumented code can give false positives; suppression lists can hide reports, so read them; optional delay injection explores more interleavings. S15 https://clang.llvm.org/docs/ThreadSanitizer.html
- What a data race detector does not report (`synthesis`): a race between database transactions or two processes, a lost update through correctly locked but separate steps, deadlock-free logic errors. A data race is two concurrent accesses to one variable, at least one a write (S14).
- jcstress (JVM): counts observed outcomes over many samples; "most of the tests are probabilistic"; run longer; a failure may be a test or grading bug. S16 https://raw.githubusercontent.com/openjdk/jcstress/master/README.md
- Coyote (.NET): takes control of scheduling and explores interleavings; differs from stress testing; "not a verification system". S17 https://microsoft.github.io/coyote/
- FoundationDB: whole cluster simulated in one thread, seeded, replayable. S18 https://apple.github.io/foundationdb/testing.html
- Randomized schedulers: PCT finds a bug of depth d with probability at least 1/(n*k^(d-1)) per run (n threads, k steps); repeated runs raise it. S19 https://www.microsoft.com/en-us/research/wp-content/uploads/2016/02/asplos277-pct.pdf
- In CHESS's benchmarks each of 7 new bugs needed at most two context switches. S20 https://www.microsoft.com/en-us/research/publication/iterative-context-bounding-for-systematic-testing-of-multithreaded-programs/

### Deadlock and starvation signs

- Deadlock: PostgreSQL and InnoDB detect it and abort one transaction; which one is unpredictable. Outside: an occasional error on one of two crossing operations (PG 40P01). Cause: opposite lock order; defence: consistent order, retry. S2 https://www.postgresql.org/docs/current/explicit-locking.html ; S4
- Undetected lock wait: PostgreSQL waits indefinitely; InnoDB cannot detect some (LOCK TABLES, other engines) and relies on innodb_lock_wait_timeout. Outside: a request that hangs, then times out. S2; S7 https://dev.mysql.com/doc/refman/8.4/en/innodb-deadlock-detection.html
- Starvation: under very high contention a retried transaction may take many attempts (S4). One request that keeps failing or waiting while others succeed is the outside sign (`synthesis`).
- Test crossing orders: transfer A->B at the same time as B->A (`synthesis` from the S2 example).

## The four depths (one story)

All actions `synthesis` unless a source is named; the split into four is not from any source.

1. Quick look: read the story and the changed code or API. List shared things written, check-then-act steps, counters, uniqueness rules, one-time actions, records two people edit (P1-P3). For each name the expected defence or its absence, and whether the requirement says who wins. Result: a list of risks and questions, never a verdict.
2. Manual check: one baseline in sequence, then at once (S13). Double submit (click twice, or replay the request); same record in two tabs, then two isolated sessions (two browser contexts give two separate cookie stores, S26); save the stale one second. Then two or more truly parallel API requests, several repeats. Read the stored state back and count. A human-speed forced order is valid for a lost update: Hermitage shows anomalies by stepping two database connections by hand; "it's the ordering of events" (S8).
3. Written test cases: each states the two actors, the shared thing and its start value, the interleaving (A reads, B reads, A writes, B writes) or "at once, N requests", the allowed outcomes (all of them: either may win), the invariant read back (count, sum, stock), the attempts, and cleanup. Cover: same-object writes, stale edit, limit of one, retry while in flight, crossing order.
4. Autotests: parallel clients released together (barrier, S27) or a controlled order through a hook or two database sessions; assert the invariant and the set of allowed responses, not which request won; repeat the run and report the count; in code, the race detector or a systematic tool where the project has one (S14, S15, S17). A flaky red is evidence, not noise: concurrency is one of the top three causes of flaky tests (S21).

Why one green run proves little: order is decided by uncontrollable factors even with simultaneous send (S13); race windows are often milliseconds (S13); tools' tests are probabilistic (S16, S19).
Counter-view, both true: Yuan found 74% of distributed-system failures deterministic given the right input sequence, 98% need no more than 3 nodes, 77% reproducible by a unit test; thread interleavings are the harder kind (S12 https://www.usenix.org/system/files/conference/osdi14/osdi14-paper-yuan.pdf). Those are failures of all kinds, not only concurrency.

## Where the expected behaviour comes from

1. The requirement: who wins, what the loser is told, what must stay true (limit, uniqueness, sum). Silence is a question to the person, not a guess (`synthesis`; already in test-design).
2. The project's own choices: isolation level (which may be set per transaction or globally, S5), locking approach, constraints, idempotency contract, documented status codes (`synthesis`).
3. The database's documentation for that level and version (S1, S5), checked against observed behaviour where it matters, since names differ across vendors (S8, S9).
4. Invariants hold under any order even when the winner is open: the result equals some one-at-a-time order (serializability as defined, S1). Use this only if the project promises it; weaker levels do not (`synthesis`).

## Positive control

- Show the harness overlaps: log or time stamp that request B started before A finished; a run where all requests complete one after another tested nothing (`synthesis`; S13 warns of session locking doing exactly this).
- Show it can catch: run it against a known-racy example (unguarded read-then-write, or the defence switched off in a disposable copy, or a wait injected between check and act) and see it fail; then against the real code (`synthesis`; delay injection: S21).
- For a race detector: a deliberately racy snippet (the S14 map example) must be reported under the same build flags (`synthesis`).
- For database behaviour: a Hermitage script for the engine and level in use shows the anomaly or its absence by hand (S8).

## Limits that need the person's word

All `synthesis` unless cited.
- Parallel bursts against a shared or production-like stand, or anything with a real third party (money, mail): ask first; say the count.
- Tests that can leave shared data corrupted (negative balance, duplicate rows, oversold stock): own records only; where only shared records exist, ask.
- Changing code, config or isolation level to force a race, or injecting delays in a deployed service: only in a disposable copy or with permission.
- Holding locks from a database session on a shared database blocks others (S2: waiters wait indefinitely): ask.
- Deliberately triggering rate limits to widen a window (S13 technique) disturbs other users: ask.
- Large volumes are load testing, not this page.

## False conclusions to avoid

- "No race", "thread-safe", "no deadlock": not provable by a story's runs. "We can prove the presence of bugs, but not their absence" (S9, S10).
- Not reproduced is not absent: say how many attempts and whether overlap happened (`synthesis`).
- A clean race detector run covers only executed paths (S14) and only memory data races, not database or business races (`synthesis`).
- A disabled button does not show the server refuses the second request (test-design, shipped).
- Status codes alone prove nothing: two "success" answers may hide a lost update; a refusal may still have written (`synthesis`: read state back).
- A passing rerun does not clear a failure (test-code, shipped).
- "The database isolates it" without the level named and verified (P6, P7).
- "The lock is there" without what it protects (S3, S25).

Honest report line (`synthesis`), one per risk: held / broken / not measured (why) / not applicable (why), plus: what was raced, N attempts of M parallel requests, interleaving forced (which) or left to chance, what was read back, overlap seen or not.
Example: "Stale save: held; order forced A-read, B-read, A-save, B-save; B got 412; 1 run. Double booking: held in 20 attempts of 2 parallel requests, overlap seen in logs, order left to chance; this does not show there is no race."

## Overlap with shipped pages (point, do not repeat)

- factory/craft/test-design.md "Concurrent and repeated actions": "send the requests one after another first to learn the normal result, then the same requests at once"; "Two people saving one record: the requirements say who wins; silence is a question"; "Misses: a race window narrower than the stand lets you hit"; "a disabled button taken as proof". Largest overlap: the new page should start where this block ends (forced order, anomalies, defences, positive control, report line).
- test-design.md places: "Shared mutable state: caches, singletons, counters"; "double submit, two tabs, a retry after a timeout, a background job racing the request"; example "two requests for the last seat at once, at the API".
- factory/craft/red-analysis.md: "A timeout called flaky may be a race"; "Test a suspected race by moving the timing on purpose"; "rerun the suspected test both alone and in its original suite order, at least three times"; "The repair targets the mechanism, never a retry annotation".
- factory/craft/test-code.md: "A check that fails and then passes on a rerun is never a pass"; own data "safe in parallel".
- factory/craft/test-data.md: "Checks that change server-side state and run in parallel each get their own account or data set"; "Names and isolation in parallel runs". Note: a race test shares one record on purpose, within one check (`synthesis`).
- factory/craft/api-and-contract.md: "A repeated call: a call repeated after a timeout must not do its work twice"; idempotency key same/other body; messages delivered twice or out of order.

## Trail

Queries (WebSearch): "Learning from Mistakes: A Comprehensive Study on Real World Concurrency Bug Characteristics" Lu pdf. Other pages were fetched directly by URL with curl.
Fetched (HTTP 200): every URL in S1-S27; also https://owasp.org/www-project-web-security-testing-guide/latest/4-Web_Application_Security_Testing/10-Business_Logic_Testing/05-Test_Number_of_Times_a_Function_Can_Be_Used_Limits (returned the site's generic text, not used), https://jepsen.io/consistency (index page, not used).
Verified twice: S11 "no more than two threads" (findings summary 96% and section "101 out of 105"); MySQL Repeatable Read lost update (S8 table and S9); PostgreSQL default Read Committed (S1 prose).
Refused or failed:
- https://people.cs.uchicago.edu/~shanlu/paper/asplos122-lu.pdf -- TLS certificate not verifiable; replaced by the Columbia copy (S11).
- https://raw.githubusercontent.com/llvm/llvm-project/main/clang/docs/ThreadSanitizer.rst -- 404; the rendered clang page was then fetched.
- https://github.com/google/sanitizers/wiki/ThreadSanitizerCppManual -- 403; not used.
- https://www.microsoft.com/en-us/research/wp-content/uploads/2016/02/fp072-musuvathi.pdf and https://www.cs.cornell.edu/courses/cs6410/2016fa/slides/chess.pdf -- 404; abstract only (S20).
- OWASP WSTG raw file on GitHub (05-Test_Number_of_Times...md) -- 404.

## Not done

- No source found or read for starvation beyond S4, or for forcing a race by debugger breakpoint: tagged `synthesis`.
- Oracle and SQL Server documentation not read (their rows exist in S8 only). Non-SQL stores not covered.
- PortSwigger whitepaper, CHESS and Kleppmann's book not read in full.
- No source defines the four depths.
