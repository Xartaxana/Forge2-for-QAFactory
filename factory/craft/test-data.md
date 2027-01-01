# Test data: make it for the check, keep it apart, remove it, keep real data out

## Outcome

Every check runs on data it made, or that the project declared shared, made the project's way, named so no other run or worker can touch it, and removed afterwards by what its own setup created. No production id, environment constant, credential or real person's data sits in a test, a case or an artifact. The data policy followed is said: the project's, or the defaults on this page.

## Craft

Forms on this page (the naming pattern, whether cleanup is required, the allowed sources, how data is made and removed) are defaults: the person's word first, then the project's practice found by you, then the default here. A found practice is followed without a question and never widens your rights; it is asked about, with the reason, only where it contradicts testing logic.

### The project's data policy first

- Before making any data, find how the project makes, names and removes it: a written data policy or framework rules, seed scripts, fixtures, data builders, factories of test objects, the names its tests already give to records. Read it fresh at each use. Why: data made another way collides with the project's own cleanup and puzzles the people who read its tests. Its builders and fixtures are searched for before you write new ones, as the `test-code` page says.
- A data policy answers four things: the naming pattern of created records (for example `e2e-{run}-{random}`), whether cleanup is required, the allowed sources (the product's API, reference lists, seeds) and what is forbidden (production ids, personal data, environment constants). Where the project keeps none, the defaults on this page are that policy: say which defaults you took where the work keeps its results (on a flow, the story record), so a person can change them.
- What the project cannot show and the work needs (may checks create accounts on a shared stand, may they delete there) is one question to the person, asked as the `questions-to-person` page says; meanwhile go on with the data you may make and remove. Why: a right on a shared stand is the person's to give; a guess risks other people's data, and waiting idle wastes the run.
- Anything you add to the project for its data (a builder, a loader, a sweeper, a fixture file) reaches its repository only on the person's word. Why: the project's code is its team's to accept, and a change that lands unasked is one nobody reviewed.

### Each check owns its data

- A check creates and verifies its own deterministic data and cleans it up. Depending on an existing record, or on "the first available" one of a type, is a defect, unless the project declared that type shared seeded data: read the declaration, never recall the strategy. Why: a record someone else made changes or disappears, and the check then fails, or passes, for a reason that is not its own.
- No mystery guest: everything a check depends on is visible in the check, built in it or named in its setup, never hidden in a shared seed row or an outside file read far from it. Why: a reader cannot tell why it passes, and a change to the shared row breaks checks far away. The values an assertion reads are set in the test, as the `test-code` page says.
- Accounts and data come the project's way first: the account of the project's `stand` key (the person's alone) or the seeding practice you find. With neither, create an account with a generated name; never a global admin, but for the admin's own row in a check of what each role gets: that account is the project's or the person's to give. Why: an admin hides the permission bugs a real role meets, and what it changes reaches everyone on the stand.

### Making the data

- Make data through the product's own API, not its screens: sign in by a call, create the records by calls, then open the screen at the state the check starts from (where its person's way begins, the `manual-pass` page). Go through the screens only when making the data is the behaviour checked; where the product has no API, use the project's seed or command road, else the screens, and say which. Why: a screen step that is not under test is slow, and its failure breaks every check behind it.
- Choose the road by what the check proves. The API when creating the record is part of the behaviour, or when the record must be one a user could make. A direct write to the database only for a state the API cannot reach (old data, a migration, a corrupt or bulk state), through one named loader the project keeps or you propose; read each loaded record back through the API once, and say what the write skipped (validation, defaults, events, caches, search indexes). Never grant a permission by a direct write. Why: a direct write can make a record the product could never make, so what fails on it may be no bug, and a permission given that way proves nothing about who may do what.
- Builders: one base per type with the fewest fields that make a valid record, each state a named variant of it. Why: a base with many fields ties distant checks to its values, and a default can hide a bug that shows only under another value.
- Make parents first and link children by the ids their creation returned, never by a guessed or typed id. Why: a guessed id points at another run's record, or at none.

### States and roles

- Reach a state (a paid order, a locked account) by the product's own moves from a record you created, or by a named builder variant when the moves are too slow; only by moves the product allows, by the project's workflow rules where it keeps them (the states, the allowed moves, the role for each). Why: a record in a state the product cannot reach tests nothing.
- Sign in once per role in a setup step and reuse that signed-in state; two roles meeting in one check use two sessions. Why: signing in through the screen in every check is slow and checks the sign-in again each time.
- A saved signed-in state (cookies, tokens) is a secret: keep it out of the repository and delete it when it expires. Why: whoever reads it is signed in as that account, with no password. Credentials live where the `stand` page says.

### Names and isolation in parallel runs

- Whoever works at the same time as another, a test in a parallel run or a second agent, has its own user, records, browser profile or device named by its id (never the first in the list), port, folder and run file. A user is shared only while nobody changes anything on the server. With one user, device or stand to go round, the work goes in turn; what changes a thing all of them use (a setting, the build, a restart, bulk data) one does alone, while nobody else works. Why: two who write one thing see each other's changes, and finding that out costs more than the wait.
- A test red only beside another is run again alone before its cause is named, and both results are kept.
- Name each created record by the project's pattern; with none, from the run, the worker and the check (or a random part), so it is unique per run, recognisable as test data and traceable to its check. Why: a fixed name collides between runs and workers, and the check then passes or fails by the order they ran in.
- Rolling back the test's own transaction does not reach a browser or another service: the product runs in its own process and sees only committed data. Why: data you think you undid is still there for the next check.

### Removing the data

- Delete only what your own setup created, by the ids it returned, and register each delete as soon as its create succeeds. Why: a name prefix proves nothing about who made a record, and a delete by pattern removes another person's data.
- Delete children before parents; a repeated delete that answers "not found" is fine; go on after a failed delete and report every failure at the end. Never delete broadly (a whole table, "recent" rows) on a shared stand. Why: one failed delete must not leave the rest behind, and a broad delete on a shared stand is the very data loss you test for.
- Prepare at the start, clean at the end: set up the state a check needs when it starts instead of trusting the last run's cleanup, which a crash or a killed run skips. Keep the evidence of a red before cleanup, as the `stand` page says. Where nothing may delete (no delete call, no right to it), the run-unique names keep checks apart; say what was left, where the work keeps its results.
- For leftovers, a sweeper (the project's, or one you propose) removes only records with the test marker, older than a run, capped in count, with a dry run first. Running it on a shared stand is a write that needs the project's practice or the person's word. Why: a sweeper without those limits is a broad delete.

### What never goes into a test

- No production id, environment constant (a host, a tenant, a fixed record number), credential, saved session or real person's data in a test, a case or a fixture. A hard-coded id or environment value is a finding, not a style. Why: it ties the check to one stand and one day, and whatever sits in the repository is read by everyone who reads the code.

### Real, masked and generated data

- Data the project marked as real never reaches an artifact verbatim: screenshots, pasted output, case steps and bug repro steps carry masked or generated stand-ins. Why: an artifact outlives the run and is read by everyone the work's results are shown to.
- Prefer generated data. A copy of production data reaches a test stand only by the project's word. Why: the copy escapes the access rules of its source, a test stand is guarded less, and moving it across borders can break privacy law.
- Masked is not anonymous: data whose names were swapped but that a key or a mix of fields links back to a person is still personal data (privacy law in the European Union, for example, says so); treat it as real. A failure from production turned into a fixture is masked before it enters the repository, since the repository is read by everyone who reads the code.
- Masking that must keep links between tables maps the same input to the same output everywhere, with a secret salt; a subset keeps every reference whole. Why: otherwise joins break and the check fails on the data, not the product; without the salt the mapping can be reversed.

### Odd values and random data

- Which values to try is chosen on the `test-design` page. For people and text keep at hand: names beyond plain Latin letters, one letter, no family name, mixed case, very long, a name that changes; length in characters is not length in bytes. A list of known troublesome strings (zero-width characters, a null byte) is used only on the product under test and is no security test. Why: every assumption about names is wrong for someone.
- Random data: seed the generator before any data is made, print the seed in the run's output, rerun with it, and pin the generator's version. An expected value that depends on randomness goes through the project's seed hook, as the `test-code` page says. Why: a random failure without its seed cannot be repeated.

### Data for a manual pass

- Before a walk by hand, list the accounts, data and environment it needs, make them, and name what someone else must provide before the walk starts; the pass's stated start names them (the `manual-pass` page). Why: a walk that stops to find an account loses its thread, and nobody can repeat it.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Does each check run on data it made, or on a type the project declared shared, never on an existing record, the first of a type or a guessed id?
- Is any production id, environment constant, credential, saved session or real person's data in a test, case, fixture or artifact? Masked data a key still links to a person counts as real.
- Does cleanup delete only the ids the check's own setup returned, children first, and report each failed delete?
- Do created names follow the project's pattern, or are they unique per run and worker, and is the seed of random data in the run's output?
- Has each thing that runs at the same time its own user, records, browser or device, port and folder, or does it go in turn?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each check runs on data it made or on a type the project declared shared, made the project's way or by the page's defaults, said; a check leaning on an existing record, the first record of a type or a guessed id is a finding
- no production id, environment constant, credential, saved session or real person's data in a test, a case, a fixture or an artifact; masked data a key still links to a person counts as real
- cleanup deletes only the ids the check's own setup returned, children first, and reports each failed delete; a broad or by-pattern delete on a shared stand is a finding
- data made by a direct database write names the state the API cannot reach and what the write skipped; a permission granted by such a write is a finding
- created names follow the project's pattern, or with none are unique per run and worker; random data has its seed in the run's output

## Examples

A made-up library app: members borrow books; a loan is open, returned or overdue. The names and commands are examples only, a start and never a list.

- A record someone else made. Weak: "Open loan 10452 on the test stand and return it." Good: "Setup creates a member and a book through the API, opens a loan by a call and keeps the three ids from the answers; the check returns the loan on screen; teardown deletes the loan, then the book and the member, by those ids."
- Removing data. Weak: delete every member whose name starts with `test` on the shared stand. Good: delete the ids this run registered, children first; a second delete answering "not found" is fine; one failed delete is reported at the end, the rest still deleted.
- A name: `e2e-{run}-{worker}-{check}`, for example `e2e-r1211a-w3-return-overdue`: unique, recognisable, traceable.
- A state the API cannot reach: a loan written before fines existed, with no fine field. The API refuses to make one, so a named loader writes it; the check reads it back through the API once, and its setup says the loader skips the loan-opened event.
- No policy found: "Data policy: none found (searched the framework rules, the seed scripts and the fixtures folder). Defaults taken: names `e2e-{run}-{random}`, cleanup required, source the API; forbidden: production ids, personal data, environment constants."
- A masked copy. Weak: "Member names are replaced; member numbers kept so the loans still join." Good: "Member numbers are a key back to the person, so this is still personal data. Use generated members, or numbers mapped the same way in every table with a secret salt."
