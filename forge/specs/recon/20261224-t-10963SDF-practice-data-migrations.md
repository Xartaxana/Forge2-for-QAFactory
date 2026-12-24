# t-10963SDF study: testing a change that carries a data migration (one story)

Scope: schema change, backfill/transform of existing rows, move between stores or formats. Backfill-as-job, locks under concurrency and performance have their own studies; only the seam is here.
Web was reachable on 2026-12-24. Every line not tagged `synthesis` rests on a page fetched that day (list in Trail). URLs are given once as keys in Sources.

## Sources

| key | title / what it is / what was read | URL |
|---|---|---|
| EVO | Fowler and Sadalage, Evolutionary Database Design (practitioner text); parts via fetch summary | https://martinfowler.com/articles/evodb.html |
| PAR | Fowler bliki, ParallelChange; phases | https://martinfowler.com/bliki/ParallelChange.html |
| STR | Stripe, online migrations at scale (large team); pattern, backfill, verification, via fetch summary | https://stripe.com/blog/online-migrations |
| GLS | GitLab migration style guide; testing, reversibility, transactions, timeouts | https://docs.gitlab.com/development/migration_style_guide/ |
| GLD | GitLab, avoiding downtime in migrations; drop and rename columns | https://docs.gitlab.com/development/database/avoiding_downtime_in_migrations/ |
| GLB | GitLab batched background migrations; idempotence, finalize | https://docs.gitlab.com/development/database/batched_background_migrations/ |
| GLT | GitLab, testing Rails migrations; when and how | https://docs.gitlab.com/development/testing_guide/testing_migrations_guide/ |
| GLM | GitLab multi-version compatibility; rolling-deploy failures | https://docs.gitlab.com/development/multi_version_compatibility/ |
| GLP | GitLab database migration pipeline (production-like clone) | https://docs.gitlab.com/development/database/database_migration_pipeline/ |
| SM | strong_migrations README (unsafe-operation checker) | https://raw.githubusercontent.com/ankane/strong_migrations/master/README.md |
| PGA | PostgreSQL docs, ALTER TABLE | https://www.postgresql.org/docs/current/sql-altertable.html |
| PGL | PostgreSQL explicit locking | https://www.postgresql.org/docs/current/explicit-locking.html |
| PGC | PostgreSQL client settings: lock_timeout, statement_timeout | https://www.postgresql.org/docs/current/runtime-config-client.html |
| PGD | PostgreSQL date/time types | https://www.postgresql.org/docs/current/datatype-datetime.html |
| PGB | PostgreSQL SQL dump and restore | https://www.postgresql.org/docs/current/backup-dump.html |
| MYO | MySQL 8.4 online DDL operations table | https://dev.mysql.com/doc/refman/8.4/en/innodb-online-ddl-operations.html |
| MYI | MySQL 8.4 implicit commit | https://dev.mysql.com/doc/refman/8.4/en/implicit-commit.html |
| MYA | MySQL 8.4 atomic DDL | https://dev.mysql.com/doc/refman/8.4/en/atomic-ddl.html |
| MYU | MySQL 8.4 utf8mb3 to utf8mb4 conversion | https://dev.mysql.com/doc/refman/8.4/en/charset-unicode-conversion.html |
| GHT | gh-ost, testing on replica | https://raw.githubusercontent.com/github/gh-ost/master/doc/testing-on-replica.md |
| PSH | PlanetScale, how schema reverts work | https://planetscale.com/blog/behind-the-scenes-how-schema-reverts-work |
| FLV | Flyway validate | https://documentation.red-gate.com/flyway/reference/commands/validate |
| FLH | Flyway schema history table | https://documentation.red-gate.com/flyway/flyway-concepts/migrations/flyway-schema-history-table |
| FLR | Flyway repair | https://documentation.red-gate.com/flyway/reference/commands/repair |
| FLD | Flyway dry runs (Teams edition) | https://documentation.red-gate.com/flyway/flyway-concepts/migrations/migration-command-dry-runs |
| FLU | Flyway undo (Teams edition) | https://documentation.red-gate.com/flyway/reference/commands/undo |
| LQT | Liquibase Secure, update-testing-rollback | https://docs.liquibase.com/secure/reference-guide-5-1/init-update-and-rollback-commands/update-testing-rollback |
| LQS | Liquibase Secure, update-sql | https://docs.liquibase.com/secure/reference-guide-5-1/init-update-and-rollback-commands/update-sql |
| DJ | Django 6.1 migrations | https://docs.djangoproject.com/en/6.1/topics/migrations/ |
| SRE | Google SRE book, data integrity | https://sre.google/sre-book/data-integrity/ |
| DMS | AWS DMS data validation | https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html |
| MSL | Microsoft Cloud Adoption Framework, execute and cut over | https://learn.microsoft.com/en-us/azure/cloud-adoption-framework/migration/execution-cutover |
| DBT | dbt data tests | https://docs.getdbt.com/docs/build/data-tests |

## Practices worth carrying

1. Read the migration and its SQL before running it; use the project's tool for that (dry run writes the statements without changing the DB; update-sql prints them but does not check them). Flyway dry run does not execute Java or script migrations. [FLD] https://documentation.red-gate.com/flyway/flyway-concepts/migrations/migration-command-dry-runs ; https://docs.liquibase.com/secure/reference-guide-5-1/init-update-and-rollback-commands/update-sql
2. Run it on a database that already holds rows: sample data forces the change to handle existing data. https://martinfowler.com/articles/evodb.html A CI up/down job that runs on an empty database does not cover a down step that depends on data: check that by hand. https://docs.gitlab.com/development/migration_style_guide/
3. Seed old-shape rows the mapping must survive: nulls, duplicates, orphans, boundary and over-long values, values the new constraint forbids, rows the migration must skip. `synthesis` (the null and foreign-key cases follow from [PGA] https://www.postgresql.org/docs/current/sql-altertable.html : adding CHECK/NOT NULL scans and verifies existing rows).
4. Reconcile before against after: row counts, checksums or hashes, metadata comparison https://learn.microsoft.com/en-us/azure/cloud-adoption-framework/migration/execution-cutover ; and row by row source against target, keyed, reporting mismatches https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html
5. Compare the rows that must NOT change as well (hash of the shared columns of untouched keys). `synthesis`; shared-column checksum before/after is in https://raw.githubusercontent.com/github/gh-ost/master/doc/testing-on-replica.md
6. Express invariants as queries that return the failing rows (unique, not null, accepted values, referential relationship), so a pass is "zero rows". https://docs.getdbt.com/docs/build/data-tests
7. Both directions of a rolling deploy: old code on the new schema, and new code before all schema/post-deploy steps have run; write through the OLD version too (a NOT NULL column without default broke inserts from the old version; NOT VALID still rejected old servers' new null rows). https://docs.gitlab.com/development/multi_version_compatibility/
8. Breaking shape changes go expand, migrate, contract: both forms live until every user of the old one has moved. https://martinfowler.com/bliki/ParallelChange.html Check which phase the story ships and the order deploy/migrate.
9. Column drop or rename: the running application must stop using (ignore) the column in an earlier step than the drop, or it fails on cached schema. https://docs.gitlab.com/development/database/avoiding_downtime_in_migrations/ ; https://raw.githubusercontent.com/ankane/strong_migrations/master/README.md
10. Dual write and compare reads of old and new store while both live; switch reads only when they match; rerun a "what is still missing" query after the backfill. https://stripe.com/blog/online-migrations
11. Run the down path, then check data, not only schema: before-checks, up, after-checks, down, before-checks again. https://docs.gitlab.com/development/testing_guide/testing_migrations_guide/ Where up loses information the down cannot restore it; say so. https://docs.gitlab.com/development/migration_style_guide/
12. Write a row in the NEW shape after up, then roll back, and see what happens to it: keeping such writes across a revert needs dedicated machinery. https://planetscale.com/blog/behind-the-scenes-how-schema-reverts-work (the test step is `synthesis`). Ask whether the project rolls back at all or rolls forward / restores backup (GitLab does both, by deployment). https://docs.gitlab.com/development/migration_style_guide/
13. Force a stop half-way and re-run. Know whether the tool wraps the migration in a transaction: Django does on PostgreSQL and SQLite; on MySQL a failed migration must be unpicked by hand. https://docs.djangoproject.com/en/6.1/topics/migrations/ MySQL DDL implicitly commits https://dev.mysql.com/doc/refman/8.4/en/implicit-commit.html ; "atomic DDL" is one statement, not a transaction https://dev.mysql.com/doc/refman/8.4/en/atomic-ddl.html
14. Batched backfill jobs must be idempotent so a retry keeps data intact; nothing may depend on them until finalized. https://docs.gitlab.com/development/database/batched_background_migrations/ (seam to the background-processes study).
15. Check the tool's own record: applied list, success flag, checksums; run its validate command (an edited already-applied migration fails it). https://documentation.red-gate.com/flyway/flyway-concepts/migrations/flyway-schema-history-table ; https://documentation.red-gate.com/flyway/reference/commands/validate "repair" rewrites that record and leaves failed objects for manual cleanup: not a way to make a red green. https://documentation.red-gate.com/flyway/reference/commands/repair
16. Look up which lock each statement takes. PostgreSQL ALTER TABLE takes ACCESS EXCLUSIVE unless noted (blocks plain SELECT); VALIDATE CONSTRAINT takes SHARE UPDATE EXCLUSIVE; ADD FOREIGN KEY takes SHARE ROW EXCLUSIVE on both tables. https://www.postgresql.org/docs/current/sql-altertable.html ; https://www.postgresql.org/docs/current/explicit-locking.html Re-verified: the ALTER TABLE page was fetched twice (curl, then WebFetch), same three statements.
17. Constraints on existing data: NOT VALID skips the scan of old rows, so old violations stay until VALIDATE CONSTRAINT runs; test that the validate step exists and passes on dirty-shaped data. https://www.postgresql.org/docs/current/sql-altertable.html
18. Rewrites and defaults: a non-volatile default is stored as metadata; a volatile default, stored generated or identity column, or most type changes rewrite table and indexes. https://www.postgresql.org/docs/current/sql-altertable.html MySQL: changing a column type rebuilds the table and permits no concurrent DML. https://dev.mysql.com/doc/refman/8.4/en/innodb-online-ddl-operations.html Read the new column on an OLD row and a new one.
19. Check the timeouts the migration runs under (lock_timeout aborts waiting for a lock, statement_timeout any long statement; both off by default) https://www.postgresql.org/docs/current/runtime-config-client.html ; do not backfill inside the schema-changing transaction (table stays locked); batch and throttle. https://raw.githubusercontent.com/ankane/strong_migrations/master/README.md
20. Time it on realistic volume and compare with the production limit: a clone pipeline with 120 s timeout passes statements that production's 15 s kills, and clones can underestimate times. https://docs.gitlab.com/development/database/database_migration_pipeline/ ; https://docs.gitlab.com/development/migration_style_guide/
21. Type changes: time zones are silently ignored when a value goes into a "without time zone" type, and zoneless input into timestamptz takes the session's TimeZone; check boundary rows under a non-UTC session. https://www.postgresql.org/docs/current/datatype-datetime.html Character-set widening lowers the maximum column and index length in characters (utf8mb3 to utf8mb4): test longest values and indexed columns. https://dev.mysql.com/doc/refman/8.4/en/charset-unicode-conversion.html Numeric precision and truncation: compare values, `synthesis`.
22. Consumers outside the application (reports, exports, other services on the same tables) break on shared-database changes: find them and run their checks. https://martinfowler.com/articles/evodb.html
23. After cutover confirm business functions and integrations, not only data equality. https://learn.microsoft.com/en-us/azure/cloud-adoption-framework/migration/execution-cutover
24. Before an irreversible step: a backup counts only once a recovery from it has worked ("backups don't matter; what matters is recovery"). https://sre.google/sre-book/data-integrity/ A SQL restore can end partly done unless run as a single transaction. https://www.postgresql.org/docs/current/backup-dump.html

## The four depths (one story)

A quick look (no run, or a dry run only)
- Read migration and SQL; name each statement as add, change type, drop, rename, constraint, data update. [FLD, LQS]
- Flag unsafe ones against the DB docs or a checker (drop/rename, type rewrite, constraint validating old rows, backfill in the DDL transaction). [SM, PGA, MYO]
- Is there a down or a stated reason there is none? [GLS] Which tables, how large, who else reads them? `synthesis`

A manual check (on a disposable copy or own stand)
- Start from the previous schema, seed old-shape rows, record counts and hashes, run up, compare, run the invariant queries. [EVO, MSL, DBT; sequence `synthesis`]
- Use the product (old and new code) on old and new rows. [GLM, MSL]
- Run down, compare again; re-run up. [GLT; re-run `synthesis`, tool command LQT does update, rollback, update: https://docs.liquibase.com/secure/reference-guide-5-1/init-update-and-rollback-commands/update-testing-rollback]

Written test cases
- One case per mapping rule row: given an old row of shape X, after migration it is Y; plus must-not-change, must-reject, rollback, re-run, old-version-writes cases, each naming the data volume and direction. `synthesis` (shapes from PGA, GLM, GLS).

Autotests
- A migration test in CI: bring the schema to the previous version, create rows without current application models or factories (they drift), migrate, assert, restore. [GLT] https://docs.gitlab.com/development/testing_guide/testing_migrations_guide/
- Reversible helper: before, up, after, down, before. [GLT]
- Write one when the result depends on runtime data (own SQL, reads data to decide, conditions, queued backfills); skip a call with fixed values that the test would only repeat. [GLT]
- An up/down job on an empty database checks schema only. [GLS]

## Where the expected behaviour comes from

- First the story's requirement: the mapping rule, what each old row must become, including null, invalid, duplicate and orphan rows. A missing rule is a question to the person, not a guess from what the migration does. `synthesis`
- Then the project's migration practice and tool (naming, safety checker, transaction default, rollback or roll-forward policy, timeouts, deploy order). Such policies differ per project and deployment: [GLS].
- Then the database's and the tool's documentation for that version (locks, rewrites, transactions). [PGA, MYO, DJ, FLH]
- The old data itself is evidence of which shapes exist, not of what they should become. `synthesis`

## Positive control

- Before trusting a clean reconciliation, break one row in a disposable copy (change one value, delete one row, add one row, alter one must-not-change row) and see each reported with its key; then restore. `synthesis`
- Give each invariant query one known violating row and see it returned (dbt tests are queries returning failing rows: https://docs.getdbt.com/docs/build/data-tests ; the seeded violation is `synthesis`).
- The opposite control: a no-op change must reconcile as identical; gh-ost verifies itself with a trivial alter and whole-table checksums. https://raw.githubusercontent.com/github/gh-ost/master/doc/testing-on-replica.md
- A compare over zero rows or a wrong filter also looks clean: report the number of rows compared. `synthesis`
- A validator that is too strict gets abandoned, too loose misses corruption: state which columns are excluded and why. https://sre.google/sre-book/data-integrity/

## Limits that need the person's word

All `synthesis` (factory safety stance), with the source of the hazard:
- Running any migration, up or down, against a shared or production database (locks, one-way data: PGL, GLS).
- Restoring over a shared database; a partial restore is possible (PGB).
- Taking a production copy: real personal data, masked first; the rule already stands in test-data.md, point to it.
- Repairing or editing the tool's history table, or forcing past a failed validate (FLR).
- Turning off timeouts or a safety checker (safety_assured) on anything shared (SM).
- A deliberately broken row or a destructive probe only in a disposable copy the tester made.

## False conclusions to avoid

| Do not write | Because | Write instead |
|---|---|---|
| "The migration is safe" | one story saw chosen rows and one run | held/broken per check, on N rows of shape S |
| "No data lost" | counts match while values are wrong; low-grade corruption surfaced weeks later (SRE) | "counts and hashes of columns A,B over N rows equal; columns C not compared because ..." |
| "Reversible" | down not run, or run only on an empty DB (GLS) | "down run on N seeded rows: held/broken; rows written after up: kept/lost/not measured" |
| "Tested" after green on a fresh DB | says nothing about old rows (EVO, GLS) | "run on empty database only: real shapes not measured" |
| "Fast enough / no lock problem" | small volume, clone underestimates (GLP, GLS) | "took T on N rows without concurrent load; under load not measured" |
| "Zero-downtime" | only the new version was run (GLM) | "versions run together: old app + new schema held; new app + old schema not applicable because ..." |
| "Constraint is enforced on all data" | NOT VALID skips old rows (PGA) | "validated / not yet validated" |

Honest report line: per item one of held / broken / not measured (why) / not applicable (why), with data volume and shape, direction run (up, down, re-run), and which versions ran together. `synthesis`

## Overlap with shipped pages (factory/craft, read 2026-12-24)

- test-data.md: "A direct write to the database only for a state the API cannot reach (old data, a migration, ...)", including "say what the write skipped": the road for seeding old-shape rows. "A copy of production data reaches a test stand only by the project's word"; "Masked is not anonymous"; "Masking that must keep links between tables maps the same input to the same output"; "Never delete broadly ... on a shared stand". Point, do not restate.
- impact-analysis.md: "A change of schema or format reaches existing data and older clients" ... "Check that backfilled data is complete and right, that the old version works on the new shape, and that a rollback stays possible until the old shape is removed"; "a migration acts on all data at once"; "A change that is hard to roll back (a database upgrade, ...) widens the radius"; "shared data (tables, migrations, ...)". The new page is the HOW for the first of these.
- api-and-contract.md: "name each change compatible or breaking", "who consumes the interface", "released app versions still in use", "For consumers, each difference is a change some consumer may feel". Covers interfaces, not tables read directly by reports.
- stand.md: blocks named with remedy, "Never a value"; "A stand in place of the one a check names ... equal on what the check depends on: ... the data". Data volume and shape are part of that equality.
- regression.md: read by keyword; no migration or data-copy rule of its own was found that the new page needs to restate.

## Trail

Queries: WebSearch "OWASP test data management masking production data copy personal data non-production environments cheat sheet" (vendor pages only, not used). All other pages fetched directly by URL.
Fetched and used: the URLs in Sources. EVO, PAR, STR read through WebFetch summaries (quotes as returned, not raw page text); PGA both ways; the rest by curl and text extraction, read by search and excerpt, not end to end.
Fetched, not cited: https://raw.githubusercontent.com/github/gh-ost/master/README.md ; https://guides.rubyonrails.org/active_record_migrations.html ; https://docs.djangoproject.com/en/6.1/topics/testing/tools/ ; https://planetscale.com/docs/vitess/schema-changes/how-online-schema-change-tools-work ; https://raw.githubusercontent.com/github/scientist/main/README.md

Refused or failed
- https://docs.liquibase.com/commands/rollback/update-testing-rollback.html : 404; replaced by the Liquibase Secure 5.1 page (LQT).
- https://docs.liquibase.com/reference-guide/sql-commands/update-sql : 404; replaced by LQS.
- learn.microsoft.com .../migrate/execute-migration : redirected to execution-cutover (MSL), which was used.
- OWASP page on test data masking: not found by search; gap covered by pointing at test-data.md.

## Not done

- No dedicated source for: seeding a list of dirty row shapes (item 3), the deliberately broken row control, numeric truncation on type change, migration between two different store kinds beyond STR/DMS, ORM squashing, MongoDB or other non-relational schema changes. These are `synthesis` or absent.
- Lock behaviour was checked for PostgreSQL only in detail; MySQL only the online DDL table for column type; other databases not read.
- Flyway dry run and undo are paid-edition features (FLD, FLU say Teams); free-tier equivalents not researched.
