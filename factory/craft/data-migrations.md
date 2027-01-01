# Data migrations: account for every record before, during and after the move

## Outcome

A change that moves or reshapes stored data is run on a copy that holds old-shape and odd records, and the records before and after are compared by means other than the migration's own report: counts, values by key, and what had to stay unchanged. The old program on the new shape, a stop half-way, a second run and the way back are each tried or left with why. The result names the size and age of the data, and what was not seen is said as not measured.

## Craft

### What this page covers and where its neighbours begin

- This page covers a schema change, a backfill of existing records and a move between stores or formats, with the locks the move takes while the product runs.
- Make records as the `test-data` page says. A backfill's life as a job is the `background-processes` page's (add the counts after a resume), speed the `performance` page's, forcing an overlap the `concurrency` page's, the old version as the source of expected answers the `test-design` page's.
- Find the places the change reaches as the `impact-analysis` page says, and run the checks of what reads the tables directly (reports, exports, other services).
- Forms and tools named here are defaults and examples: the person's word first, then the project's practice found by you, then this page. A found practice never widens your rights, and it is asked about, with the reason, only where it contradicts testing logic. Without a tool named here the check is still done, by the project's own means or by hand; what no means reaches is said.
- A story that does not touch the place or shape of stored data gets one line, "not applicable: <why>", and no more work.

### Before you check

- First read the migration and the statements it will run, using the project's dry run or print-the-SQL command where it has one. A printed script is not a checked one, and some dry runs skip migrations written as program code: read those yourself.
- Take what each old record must become from the story's mapping rule, then the project's migration practice (tool, transactions, timeouts, deploy order), then the database's documentation for that version. A record the rule does not cover (empty, invalid, duplicate, orphaned) is a question, never a guess from what the migration does.
- Write down where the state can be read: both sides, the key that ties an old record to its new one, the migration tool's record of what was applied.
- A quick look stops at reading: unsafe statements (drop, rename, a table rewrite, a backfill inside the schema change), table sizes, a way back or a reason for none. What only a run can show is not measured.
- A run needs a throwaway copy at the previous schema that already holds records. A green run on an empty database shows the schema step only.

### A record comes out wrong, lost or doubled

- A person sees a changed total, a missing order, a name in the wrong field. Equal counts hide this.
- Before the run record the count per table and group, a checksum or hash of the values by key, and the records that must not change. After it compare record by record, the untouched records and columns too.
- State the rules that must hold as queries returning the records that break them (unique, not empty, a link that resolves), so a pass is zero rows. The tool's success flag says only that the statements ran.
- What hides it: columns left out, a filter that matches nothing. Report the number of rows compared and each column left out, with why.
- Control: on the target copy change one value, delete one record, add one and alter one that must not change, then run the same compare: each is reported with its key. Give each rule query one record that breaks it. A move that changes nothing must compare as identical. Do this on a second copy, or restore the copy before you go on.

### Old and odd records break the move

- A person sees the migration fail on the real store after passing everywhere else, or an old account that no longer opens.
- Before the run put into the old schema: empty values, duplicates, orphans, longest and boundary values, values a new constraint forbids, records the move must skip, records as an earlier version of the product wrote them. Say what a direct write skipped.
- A constraint added without checking old records (PostgreSQL calls it NOT VALID) leaves old violations until a validate step runs: check that the step exists and passes.
- Changes of type cut or shift values. In PostgreSQL a time zone is silently ignored when a value goes into a type without one, and a value with no zone takes the session's zone: try boundary times under a session not in UTC. In MySQL widening utf8mb3 to utf8mb4 lowers how many characters a column or index may hold: try the longest values.
- After the run read the new field on an old record and on a new one through the product.
- What hides it: fresh seed data, and records built with the current application's models.
- Control: add one record the rule forbids, or must change, and see the failure or the change. If nothing shows, the record did not reach the step: not measured.

### The old program and the new shape live together

- During a rollout a person on the old version cannot save or gets errors, or a new version started before the last step fails.
- Find which versions run together and the order of deploy and migration. Run the old code against the new schema and write through it, not only read: a new required column with no default breaks its inserts. Then read that record through the old version and the new one: each shows what was saved, or a later step of the rollout is named that will fill it. Try new code before the last step where that can happen.
- A breaking change is usually shipped in steps: add the new form, move the data, remove the old form when nothing uses it. Check which step this story ships. A column to be dropped or renamed must be ignored by the application in an earlier step, or it can fail on a cached schema.
- Where both stores are written for a while, compare them before reads switch, and after the backfill ask again which records are missing.
- What hides it: running only the new version.
- Control: on a second copy add a column, fill it for the old records, make it required with no default (many databases refuse this in one step on a table with records), and see the old code's write reported as failing. Without the old build, this is not measured.

### The move stops half-way, or runs twice

- A person sees half the records in the new shape, doubled values, or a migration that will neither run nor undo.
- On the copy stop the run part-way (end the process, or plant a record that fails in the middle), then run again; also run a finished migration a second time. The result equals a clean run: same counts and values, nothing applied twice.
- Find whether the tool wraps the migration in one transaction. Django does on PostgreSQL and SQLite; in MySQL a schema statement commits by itself, so a failed migration may need undoing by hand.
- Then read the tool's record: what it lists as applied, and whether its own validation passes. Rewriting that record, for example by a repair command, can leave failed objects in place and is no way to turn a red green.
- What hides it: a stop before the first change or after the last one.
- Control: the counts at the stop show some records moved and some not; or, where one transaction wraps the move, the log shows the stop came after the first change and the counts are back at the start. Otherwise the resume is not measured.

### There is no way back

- A person finds that rolling back loses what was entered since, or that the old version cannot start.
- Ask whether the project rolls back, rolls forward or restores a backup, and try that one. For a down step compare before, run up, check, run down, compare with the first reading, run up again. What the up step discarded cannot come back: say so.
- After up write a record in the new shape, go back, and read what happened to it: kept, lost or changed.
- Where the step cannot be undone, the backup counts only once a recovery from it has worked on a copy. A restore of an SQL dump can end partly done unless it runs as one transaction, so count after it.
- What hides it: a down step never run, or run on an empty database.
- Control: change a value between up and down and see it in your compare.

### It works on the small copy and blocks or times out on the real one

- A person sees pages that hang or saves that fail while the migration runs, or a deploy cut off by a timeout.
- Look up which lock each statement takes. In PostgreSQL ALTER TABLE takes the strongest lock, which blocks plain reads, unless its documentation notes otherwise. A volatile default, an identity column or most changes of type rewrite the whole table; in MySQL changing a column's type rebuilds it and allows no writes meanwhile.
- Check the timeouts the migration runs under against production's (PostgreSQL's lock and statement timeouts are off by default), and that a backfill runs in batches outside the schema change.
- Time it on a copy of realistic size, and on your own copy read and write the table while it runs.
- What hides it: a few hundred rows, no other sessions, a copy kinder than production.
- Control, on your own copy: hold the table's strongest lock from a second session and see your reads and writes reported as hanging; then release it. The migration started meanwhile waits or times out, which shows its timeout.

### Proving the check can see the fault

- A clean answer counts only after the same means, used the same way, has shown this kind of fault where it is known to be: the positive control the `manual-pass` page asks of a claim that nothing changed or leaked. Where no such control can be made, the answer is not measured, and why.
- Here the first control is a record changed on purpose in the target copy that the compare reports by its key; each fault above has its own.
- Where the result depends on the data (own SQL, conditions, a queued backfill), keep the check as a test that builds the previous schema, adds records without the current application's models, migrates and asserts. What earns code is the `automate` page's rule.

### What waits for the person's word

- These wait for the person's word, for the stand they name: a migration or its way back anywhere but on a throwaway copy; a copy of production data (masked, as the `test-data` page says); restoring over a shared database; editing the tool's record or forcing past a failed validation; turning off timeouts or a safety checker on anything shared. Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on. Load and active scanning are never run on production or against a side the project does not own, whatever the word.

### What the result says

- Each item gets one word with its reason: held, broken, not measured (why), or not applicable (why); a result none of these fits is written in plain words and kept. The project's own result words win when it has them.
- Beside each result give the rows compared and their shapes, the size and age of the copy, the direction run (up, down, again) and which versions ran together.
- One story saw chosen records and one run; a copy says little about timing or load on production.
- Never write "the migration is safe". Write: "On this copy, of this size and age, counts and compared values match; the way back was or was not tried." The same for "no data lost", "reversible" and "zero-downtime": name what was compared, run down and run side by side.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Were the records compared by key, by means other than the migration's own report, and did that compare show a change you made on purpose?
- Did the copy hold old-shape, empty and odd records before the run, and do you say its size and age?
- Were a stop half-way, a second run, the way back and the old program on the new shape each tried, or left with why?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- records are compared by key with counts, values and what must stay unchanged, by means other than the migration's own report, and that compare is shown to report a change made on purpose; a count alone or a success flag taken as proof is a finding
- old-shape, empty and odd records are in the data before the run, and the size and age of the copy are said; a run on an empty or freshly seeded database reported as a check of existing data is a finding
- a stop half-way, a second run and the way back are each tried or left with why, and what was written after the move is followed through the way back; a way back claimed but not run on data is a finding
- the old program is run against the new shape, writing as well as reading, or left with why; a zero-downtime or compatible claim from the new version alone is a finding

## Examples

An invented product: the back office of a tool-rental shop, where a price kept as a decimal number moves to whole cents. The examples are a start, never a list.

- Comparing. Weak: "The migration ran without errors and the row count is the same." Good: "By rental id: 1,204 rows compared, price times 100 equals the new cents on each, other columns hash the same; one value changed by hand in the target was reported with its id."
- Old records. Weak: ten rentals made by today's screens. Good: rentals with no price, a price with three decimals, a deleted customer. The three-decimal one has no rule, so: "Round, cut or refuse? The migration now rounds."
- Old and new together. "The old version on the new schema fails to save a rental: the new column is required and has no default. Broken."
- The way back. "Down run after adding a rental in the new shape: the rental is lost. Broken; the team rolls forward, asked whether this is accepted."
- A result line: "Prices converted: held, on a copy of 1,204 records, the oldest from 2019, up and again, new version only; the way back was not tried; real size and lock time: not measured (no large copy); production not touched."
