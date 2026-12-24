# Review: craft pages, group C (t-10982SDF), first drafts at c1b71fdd

event-driven: blocker -- the first step of every run reads shared queues, which the page itself says disturbs their owner (F1); four fixes
concurrency: blocker -- the proof of overlap passes when the requests ran in turn (F6); a debugger or an open transaction is offered with no "own copy" (F7); four fixes
background-processes: fit_with_fixes -- no unguarded harm; six fixes, among them a missing expected result after a crash
data-migrations: blocker -- the stop control turns a correct rollback into "not measured" (F17); five fixes
group C: blocker -- 4 blocking findings (F1, F6, F7, F17), each closed by one or two sentences; the contested seams hold except F5, F11, F12
failure_class: capability

All findings are fixed in this round; A finding not marked "blocks: yes" does not block; it is still fixed before merge. L = line of the page at c1b71fdd.

## Findings

### event-driven

F1. L24: "do the action once, see the event sent (queue or topic, id, payload) and the receiver's effect ... then glance at the parked messages". This comes before any word is asked. L88 says "even reading a queue can hide the message from its owner and count toward its retry limit" (study lines 190-192), and L87 puts "taking messages off a queue others consume" behind the word. A weaker agent receives from the shared queue on its first look. Breaks brief section 3. Fix, after "the receiver's errors.": "Look by the count, the logs or a view that takes nothing: receiving from a queue others use can hide the message from them, and waits for the person's word." **blocks: yes**

F2. L67: "after the set attempts it sits in the parked place, findable by its own id; the good message behind it was processed". Case: a project with no parked place, or one that must stop a key's later messages to keep their order. The page yields "broken" with no norm. The shipped `api-and-contract` L62 says "where the project parks such messages". Breaks Every choice has an otherwise. Fix: "Judge by the project's rule: usually, after the set attempts, it sits in the parked place, findable by its own id, and the good message behind it was processed. Where the project parks nothing, or holds later messages to keep order, say what happened to both and ask." Same line: "Both bad webhook calls are refused" assumes a signature and a time stamp (the study has them from one vendor, lines 72-74); add "where the sender signs its calls".

F3. L57: "the counts agree: sent equals processed plus parked plus still waiting, for your own ids". One message lost and another handled twice give equal totals; a message taken and not yet acknowledged is in no group. Fix: "compare id by id, for each receiver, not totals alone (one lost and one repeated cancel out), and count a message taken but not yet acknowledged as waiting".

F4. Two controls do not show their fault (brief section 4, item 3).
- L51 covers order only, though the heading is "late or out of order". Add: "For lateness, hold one message longer than the bound and see your wait report it late."
- L61, "show the backlog grew while the receiver was stopped, then drained", proves the stop, not that a loss would be noticed. Add: "On a broker of your own, remove one of your waiting messages and see the compare name its id."

F5. Seams and example.
- L13 sends "a retried job" to `background-processes`, whose L38 sends it back: "a retried job goes by the same rule as a message handled twice on the `event-driven` page". Home: event-driven (brief section 6, contested rules). Fix L13: "The life of the handling program, and a job's own retries and backlog: `background-processes`."
- L49, "Poll until the state is right or the deadline passes, and show the last state seen on timeout", teaches how to wait; home `test-code` L30. Fix: "Wait as the `test-code` page says, up to that bound."
- L123, the result line: "window 30 seconds" has no source and no limit, which L95 and the row's third criterion ask. Fix: "window 30 seconds, the project's delivery bound; the repeat came after the first finished, two at once not tried".

### concurrency

F6. L72: "Show also that the attempts overlapped: a log or time stamp says B started before A ended." L36 names the case that defeats it: a session lock on the server. B is accepted, waits at the lock and runs after A; the stamps still say "B started before A ended", so a check that ran in turn is reported "held" with proof. Row criterion 2 accepts the same stamp. Study line 53 (P17): simultaneous send is not simultaneous processing. Fix: "Show also that the attempts overlapped where it matters: the log says B was inside the code under test, past any session lock or queue, before A finished there; B waiting at the guard you are checking counts. A start time at the server's door is not enough." Row: "the overlap is shown inside the code under test by a log, a time stamp or a forced order". **blocks: yes**

F7. L36: "add a short wait between the check and the act in a copy of the code, or stop there with a debugger"; L46: "(a wait in a copy, a debugger, or two database connections stepped by hand)"; L28: "two database connections stepped by hand". A debugger halted in a shared server stops everyone; a transaction left open between steps holds its row locks. L76 names "holding a lock" and "injected delay", never a debugger, nor that stepping is holding a lock. Study line 135: "only in a disposable copy or with permission". Fix L36: "or, in that same copy, stop there with a debugger"; L46: "(on your own copy: a wait, a debugger, or two database connections stepped by hand; an open transaction holds locks)"; L28, after "stepped by hand": "on your own database"; L76: add "a debugger attached to a shared service". **blocks: yes**

F8. L29: "A stale save is refused and A's value stays". The study ties this to one defence, the optimistic lock (line 77). A product whose requirement says the last save wins would be called broken. Fix: "Where the requirement or a version guard refuses a stale save, B is refused and A's value stays; where the last save is meant to win, that is no fault."

F9. L47: "what the reader was given, against what the store holds at that moment" gives no line between fault and normal. With the writer held before its commit, the old value is the correct read. Fix, add: "While the writer has not finished, the last committed value is normal; parts of old and new together, or the old value after the writer was told it is done, is the fault where the promise forbids it."

F10. L30: "a writer blocked by `SELECT FOR UPDATE` goes on when the holder ends, unless the row was actually changed". Study line 84 has this from one manual page, but the PostgreSQL isolation page (study S1, line 42; opened again today) says that at Read Committed, the default L22 names, the second writer goes on also after a change, on the updated row. Read with L22, the tail promises a protection that is not there. Fix: "goes on when the holder ends; at Read Committed it does so even after the row was changed".

F10a. L105, "Good: ... two payments of 8.00 sent at once from two sessions ... Read back: one charge": the good example shows no overlap, which L72 calls "tested nothing". Fix, add: "The server log shows the second inside the payment step before the first left it."

### background-processes

F11. L31: "take the nights from the `test-design` page and read what this scheduler does". Judged as asked: the shipped L99, "A scheduled job on a changeover night runs once, never zero or two times", is an expected outcome, not a claim about schedulers, and suits a job tied to one local time. It is not true of schedulers (study line 40: skipped, doubled or caught up, by build), nor meant for an hourly job. Together the pages give two verdicts when the requirement is silent: "broken" there, "report and ask" by L20 here. Fix here, no edit of the shipped page needed: "That page's 'runs once' is the usual expectation for a job set to one local time; where no requirement says it and the scheduler documents otherwise, ask, with what you saw."

F12. L38: "Where the caller gives a request id, also send it with other parameters." Already taught by `api-and-contract` L25: "the same key with another body is refused"; here it has no expected result. Fix: cut it, or "A request id given by the caller goes by the `api-and-contract` page's repeated call."

F13. L47: "Stop the run at a point you choose, restart the worker, read the state then and after the job finishes." No expected result, on the page that is the home of "a job resumes after a crash". The study has one (line 35: no half state, no repeated side effect). Fix, add: "Expect every item done, none twice and no status left at 'running', unless the requirement says otherwise."

F14. L22: "use the project's own trigger ... on your own data". A job takes everything that matches, not only your records, so "own data" reassures falsely. The guard stands at L81, sixty lines later, and the page never points to `stand`. Fix, add: "First see on the `stand` page's terms that you may, and read what else its selection would catch: a job takes every record that matches. On a shared stand the start waits for the person's word."

F15. L70, control: "one run takes the item it must and leaves the one it must not" is the check itself, not a fault shown to be seen (brief section 4, item 3). Fix: "On your own data move the left-out item across the rule and see the same query now show it taken; and see the bad item reported by its id."

F16. L58: "The waiting person's screen tells pending, running, succeeded, failed and canceled apart ... a final failure never stays 'in progress'". The first half is one vendor's pattern, the second is tagged synthesis (study line 46); both stand as the expected result, against L20. Fix: "See whether the waiting person's screen tells ... apart; a state it lacks is a question unless the requirement asks for it."

### data-migrations

F17. L59: "the counts at the stop show some records moved and some not. Otherwise the resume is not measured." L56 says tools may wrap the migration in one transaction (Django on PostgreSQL and SQLite). There a stop correctly leaves nothing moved, so the best outcome can never be "held": the page forces a wrong word on a common setup. Fix: "Control: the counts at the stop show some records moved and some not; or, where one transaction wraps the move, the log shows the stop came after the first change and the counts are back at the start. Otherwise the resume is not measured." **blocks: yes**

F18. L77: "hold a lock on the table from a second session and see the migration wait or time out". Judged as asked: missing a source is acceptable, since this is a method and its parts are sourced (lock and statement timeouts, study line 64; locks, line 61). It aims the wrong way: the fault is a migration that blocks people, and this shows a migration blocked by someone. It also names no copy, and L87 does not list holding a lock. Fix: "Control, on your own copy: hold the table's strongest lock from a second session and see your reads and writes reported as hanging; then release it. The migration started meanwhile waits or times out, which shows its timeout."

F19. L31: "on the target copy change one value, delete one record, add one and alter one that must not change, then run the same compare". The study ends with "then restore" (line 101); the page drops it, so later checks run on damaged data. Fix, add: "Do this on a second copy, or restore the copy before you go on."

F20. L50, control: "write one record with the old code, show that it reached the store, and read it in both shapes" is the check, not its control. Fix: "Control: on the copy add a required column with no default and see the old code's write reported as failing."

F21. L116, the result line, omits the copy's age, which versions ran together and the way back, all asked by L92 and L94. Fix: "held, on a copy of 1,204 records, the oldest from 2019, up and again, new version only; the way back was not tried; real size and lock time: not measured (no large copy)".

F22. L87 lists "a copy of production data" and never says what holds once the word comes. Study line 112: masked first. Fix: "a copy of production data (masked, as the `test-data` page says)".

## Seam and class notes

- DUPLICATION AND CONSISTENCY: F5, F11, F12. The other contested rules have one home each: overlap of runs, rolled-back transaction, old and new program, migration locks, "in sequence, then at once", dead items.
- Controls, all faults walked: missing or misdirected in F4 (two), F15, F18, F20; the rest show their fault or, for a repeat, the trace the brief accepts.
- Row criteria: on the brief's subjects, findable in a work's output, none repeats a common criterion. One change, in F6.
- Usefulness: all four say what comes first, where state is read, what hides the fault, what with no tool.
- otherwise: cases tried -- broker with no parked place (F2); project where the last save wins (F8); scheduler that doubles the hour (F11); product with three statuses (F16); tool with one transaction (F17). An unnamed scheduler, broker or engine keeps its own name on every page.
- One road: fit -- vendor names are examples or sourced defaults, never a condition.
- Factory node: fit -- `project differs:`, `free agent:` and the harness answer stand in brief section 8 for all twelve.
- VARIETY: fit once F2, F8 and F17 are fixed. RULES.md headings touched: Minimal code, Universality across projects, Continuity between stages (an unknown never becomes a pass: F6 breaks it).
- CODE QUALITY: none found, no code in the diff. Tests: none owed (text; the form is held by shipped tests).
- class completeness: axes walked on all four pages -- harm before the word, expected result without its condition, control per fault, proof defeated by the page's own "hides it", result line against the page's own rule.
- probe: none -- text pages, no new code behaviour.

## Spot-checks (page line against study line)

- event-driven, hold: L59 bus drops after 24 hours (65-66); L41 queue drops repeats (110-111); L38 new id for a parked message (59-60).
- concurrency, hold: L22 default levels (43); L30 lost update at both defaults (44); L55 deadlock, 40P01 (99-100). Fails: L30 lock tail (F10). L64 "does not see a race between two transactions" is synthesis (90); accepted, it follows from the sourced definition.
- background-processes, hold: L30 CronJob and systemd catch-up (39); L39 overlap by default, lock expires (38); L68 skip limit (41).
- data-migrations, hold: L73 locks and rewrites (61, 63); L38 time zones, utf8mb4 (66); L56 transactions (58).

## Trail

- Read whole: the dispatch header, the brief, the four pages, their four row files, the four studies.
- Read in part: `factory/RULES.md` (Minimal code to Contracts, Delivery, Universality to Changing the factory, long lines cut at 900 characters); `factory/data/craft-pages.yaml` (`common`); by grep `test-design`, `api-and-contract`, `test-doubles`, `impact-analysis`, `test-data`, `stand`, `test-code`, `manual-pass`.
- Not read: the other two groups' pages; the studies' own sources, except the two PostgreSQL pages below.
- Fetched with curl: postgresql.org current `transaction-iso.html` ("it will attempt to apply its operation to the updated version of the row") and `applevel-consistency.html` ("unless an actual UPDATE of the row was performed while the lock was held").
- `grep -nE '`stand`'` over the four pages: hits in event-driven L24 and concurrency L77 (the positive control), none in the other two.
- `check_page.sh /home/user/wt/merge-20261224 <id>` for the four ids: `page check: ok` each.
- `git status --porcelain` before the review: empty.
