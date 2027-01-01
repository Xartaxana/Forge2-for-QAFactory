# Concurrency: overlap two actions on one thing and read what is left

## Outcome

Each place where two actions can touch one thing at once is named, with the outcome the requirements or project rules allow. The actions run in turn, then in an overlap shown to have happened or reported as not seen. The verdict comes from the stored state, read back and counted, never from the answers alone, and says how many attempts ran and what they leave open. What could not be overlapped, shown or read is called not measured, with why and what would settle it.

## Craft

### What this page covers and where its neighbours begin

- Covered here: a change lost, a value used twice, a stale check, a read of an old or half-made state, two operations stuck on each other.
- The `test-design` page already says to run the requests one after another first, then at once, and count what is stored; do that. Added here: how to force the overlap and what a count of attempts says.
- Elsewhere: one call repeated later is `api-and-contract`; many users at speed and how long a lock lasts are `performance`; the order of messages is `event-driven`; two runs of one scheduled job are `background-processes`, and a migration that locks data is `data-migrations` (both use the ways here to force the overlap).
- Forms and tools named here are defaults and examples: the person's word first, then the project's practice found by you, then this page. A found practice never widens your rights, and it is asked about, with the reason, only where it contradicts testing logic. Without a tool named here the check is still done, by the project's own means or by hand; what no means reaches is said.
- A story that does not touch a system where two actions can reach one thing gets one line, "not applicable: <why>", and no more work.

### Before you check

- First list where the story can collide: what two requests, workers or threads can read or write at once. Different records usually cannot; two actors are usually enough to start. Look past one endpoint: pay while the cart changes, a record built in several steps, work done after the answer.
- Look for check-then-act: "is it unused? then use it, then mark it used" leaves a gap between the check and the mark. Limits, balances, stock, one-time codes and "is this name free?" have this shape.
- For each place, write the promise: who wins, what the loser is told, what must stay true (a limit, one of a kind, a sum). It comes from the requirement; where it is silent, ask by the `questions-to-person` page and go on. Only where the project promises it, expect the result of some one-after-another order. Why: without it you cannot tell a fault from a legal race.
- Find the defence the project claims and how to read the state it guards. For a database, find the engine, its version and the isolation level (how much one transaction sees of another's work), which may be set for all or for one transaction. By default PostgreSQL uses Read Committed and MySQL's InnoDB Repeatable Read (their manuals), and one level name differs across engines; check the documentation of that version.
- At a quick look, stop at the list: each shared thing, its expected defence or its absence, as risks and questions, never a verdict.

### One change overwrites the other

- How it looks: two saves both succeed and one effect is missing: an edit vanishes, a counter rises by less than the number of accepted actions.
- Make it: two sessions read the same record, A saves, B saves what it read before. A forced order at human speed is valid, since the order of events is what matters: two browser contexts (separate cookie stores) or two database connections stepped by hand on your own database. For a counter, send several increments at once.
- Read: the stored record. A counter ends at its start plus the accepted actions. Where the requirement or a version guard refuses a stale save, B is refused and A's value stays; where the last save is meant to win, that is no fault. The usual guard is a version sent with the save (the `If-Match` header with an `ETag` in HTTP, where a weak tag, marked `W/`, never matches), answered 412, or 409 where the project documents that.
- Hides it: two success answers. Do not trust the level: MySQL Repeatable Read does not prevent a lost update, nor does PostgreSQL Read Committed (Hermitage tests; Jepsen confirmed MySQL's). Nor a lock in the code: in PostgreSQL a writer blocked by `SELECT FOR UPDATE` goes on when the holder ends; at Read Committed it does so even after the row was changed.
- Control: in a disposable copy, switch the guard off or make the save ignore the version, run the same order, and see the value lost.

### A thing that may be used once is used twice

- How it looks: a code redeemed twice, a balance or stock below zero, a limit passed, two records where the rule says one. A rule over several rows can break too.
- Make it: send the same or the competing actions at once, at the API, against one record you own. Sending together does not mean processing together: a session lock on the server (PHP's default sessions) can run them in turn: give each its own session. More than two requests help against network jitter; say how many. To force it, add a short wait between the check and the act in a copy of the code, or, in that same copy, stop there with a debugger.
- Read: count records, charges, messages and stock afterwards. The defence to expect: a unique constraint in the database behind the "is it free?" check, an explicit row lock or one statement that decides and changes (complex conditions can still surprise; a plain read followed by a write in one MySQL transaction is not enough), or, for a rule over many rows, the serializable level or explicit locks.
- The loser's answer is part of the outcome: a documented refusal or a retry, not a server error. A database abort (SQLSTATE 40001, or unique violation 23505) must be handled; a retry repeats the whole transaction, the decision included.
- A retry with the same idempotency key while the first call runs is an overlap too: the product's contract says what it gets (an IETF draft, not yet a standard, expects 409).
- Hides it: a disabled button, or requests run one by one.
- Control: with the constraint or the check removed in a disposable copy, or the wait injected, your check must count two.

### A reader sees an old or half-made state

- How it looks: a value differs twice within one operation, a list gains or loses rows between two queries, or an object appears before all its parts are written.
- Make it: hold the writer at its middle step (on your own copy: a wait, a debugger, or two database connections stepped by hand; an open transaction holds locks) and read from the other side.
- Read: what the reader was given, against what the store holds at that moment. A level such as Read Committed allows values that change between reads; dirty data (never committed) does not occur in PostgreSQL. While the writer has not finished, the last committed value is normal; parts of old and new together, or the old value after the writer was told it is done, is the fault where the promise forbids it.
- Hides it: reading only after the end, or a gap too narrow to hit.
- Control: with the guard removed in a disposable copy, the same reader must return the half-made state; if you cannot get that, it is not measured.

### Two operations block each other

- How it looks: one of two crossing operations fails now and then, a request hangs until a timeout, or one caller keeps failing while others succeed.
- Make it: cross the order, a transfer from A to B at the same time as from B to A (any two actions taking the same records in opposite order). A lock held from a second database connection shows how the product waits (only on your own database or with the word).
- Read: the answer of each side, the stored sums, the server or database log. PostgreSQL and InnoDB detect a deadlock and abort one side, and which one is not predictable (PostgreSQL code 40P01): expect a retry or a clear refusal and no half-done write. Some waits are not detected: PostgreSQL waits for a lock indefinitely, and InnoDB leaves some to its lock wait timeout.
- Hides it: one side always starting first, or a client timeout that says "failed" while the server goes on.
- Control: make a wait on purpose by holding the lock yourself on a throwaway database and see that your check reports the hang; cross two hand-stepped connections to see it report the abort.

### Threads in one program share memory

- How it looks: from outside, a wrong value or a crash that comes and goes. A data race is two threads touching one variable at once, at least one writing.
- Make it: start the threads together with a barrier (all wait until the set number have arrived, as `threading.Barrier` in Python), repeat many times, and, where the project has one, run its race detector or a tool that controls the order (for example Go's `go test -race`, or ThreadSanitizer for C and C++).
- Read: the detector's report and the invariant. With ThreadSanitizer, read the suppressed reports too; uninstrumented code can give false ones.
- Hides it: a detector sees only the code paths that ran, so give it a realistic workload; it does not see a race between two transactions or two processes, or a lost update across separately locked steps.
- A lock shared by several machines can fail when its holder pauses longer than the lease: where it guards correctness, ask whether the protected store refuses a late holder by a token it checks (a fencing token).
- Control: a deliberately racy snippet built with the same flags must be reported.

### Proving the check can see the fault

- A clean answer counts only after the same means, used the same way, has shown this kind of fault where it is known to be: the positive control the `manual-pass` page asks of a claim that nothing changed or leaked. Where no such control can be made, the answer is not measured, and why.
- The known-bad case is this check going red with the guard removed or a wait in the gap; each fault above has its own.
- Show also that the attempts overlapped where it matters: the log says B was inside the code under test, past any session lock or queue, before A finished there; B waiting at the guard you are checking counts. A start time at the server's door is not enough. For a stale save the order itself is the overlap: both read before either saved. A run in which the requests only took turns before that code tested nothing: report it as not measured.

### What waits for the person's word

- These wait for the person's word, for the stand they name: more than a handful of parallel requests; holding a lock on a shared database; a debugger attached to a shared service; a changed code, setting, isolation level or injected delay in a deployed service; triggering rate limits to widen a gap; anything that reaches a real third party (money, mail). Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on. Load and active scanning are never run on production or against a side the project does not own, whatever the word.
- A race test can corrupt data (a negative balance, duplicate rows, oversold stock): use your own records, one shared on purpose inside one check, and only where the `stand` page lets you break things. With only shared records, ask.

### What the result says

- Each item gets one word with its reason: held, broken, not measured (why), or not applicable (why); a result none of these fits is written in plain words and kept. The project's own result words win when it has them.
- Say with it: what was raced, attempts, parallel requests, order forced or left to chance, what was read back, overlap seen or not, engine, level and stand.
- Limits: one green run proves little, since order is decided by things you do not control and the gap is often milliseconds. A check that fails and then passes is read as the `test-code` and `red-analysis` pages say, never as a pass.
- Never write "thread-safe", "no race" or "no deadlock". Write: "<n> attempts with <this overlap> gave no wrong outcome; a narrower window is not ruled out."
- A defence, engine or fault not named here: find what it promises, make the overlap, read what is left, report it under its own name.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- For each collision, did you write the shared thing, the two actions and the outcome that is allowed, from a requirement or a question?
- Did you show that the attempts overlapped, or say that you could not?
- Is each verdict read from the stored state and counted, not from the status codes alone?
- Does each result give the attempts, the order forced or left to chance, and what they leave open?
- Has your check once gone red on a known-bad case?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each overlap checked names the shared thing, the actions and the allowed outcome with its source; a verdict with no allowed outcome, or one guessed where the requirement is silent, is a finding
- the overlap is shown, inside the code under test by a log or a time stamp, or by a forced order, and the check has gone red on a known-bad case; a clean answer from attempts that may have run in turn, or with no such control and not said as not measured, is a finding
- the outcome is read from the stored state and counted (records, charges, messages, stock, sums); a verdict from status codes or a screen message alone is a finding
- each result gives the number of attempts and of parallel requests, the order forced or left to chance and what is not ruled out; a claim that the product is thread-safe or has no race or deadlock is a finding

## Examples

A made-up bakery with prepaid gift cards, at `crumb.example`. The examples are a start, never a list.

- One card, two tills. Weak: "Paid twice quickly, both answers fine, no race." Good: "Card with 10.00; two payments of 8.00 sent at once from two sessions. Allowed: one paid, one refused with 'not enough', balance 2.00. Read back: one charge, balance 2.00. The server log shows the second inside the payment step before the first left it."
- The control. Weak: "20 runs green." Good: "On a local copy with a 1-second wait between reading and writing the balance, the script took 16.00 from a 10.00 card; on the real code it did not."
- Stale edit. Weak: "Saved the order in two tabs, the last save shows." Good: "Staff A and B open order 14; A changes the pickup time and saves; B changes the cake and saves. The requirement says the second save is refused: B got 412, the order keeps A's time and the old cake."
- Crossing transfers. "Move 5.00 from card A to B while moving 3.00 from B to A, 10 pairs: each pair either both done or one refused with a retry; the two balances sum to the start; no 500 in the log."
- No forced order possible. "Stale save on the shared stand: held in the order A read, B read, A save, B save. Double pickup slot: not measured; the requests ran in turn (server log), and a wait in the gap needs a copy of the code."
- A result line. "Double spend of one card: held in 20 attempts of 2 parallel requests on the test stand, PostgreSQL Read Committed, overlap seen in the log, order left to chance; a narrower window is not ruled out."
