# Re-review: craft pages, group C (t-10985SDF), fix round 1dd2bcbd..aaf37273

event-driven: fit_with_fixes -- F1 to F5 closed; the size cuts removed one safety step and one evidence rule (N1, N2)
concurrency: fit_with_fixes -- F6 to F10a closed; the new proof of overlap cannot be met by the stale save the page calls valid (N3)
background-processes: fit -- F11 to F16 closed, nothing new
data-migrations: fit_with_fixes -- F17 to F22 closed; the new control pushed one check off the page and can spoil the copy (N4)
group C: fit_with_fixes -- no blocking finding left; four new findings, each one clause, all fixed before merge
blocking: 0

L = line of the page at aaf37273.

## Findings of the first review

- F1 (blocking): closed. L24 looks "by the count, the logs or a view that takes nothing"; receiving waits for the word.
- F2: closed. L67 judges by the project's rule, has the no-parked-place and held-order case, and "Where the sender signs its calls".
- F3: closed. L57 compares id by id for each receiver; the self-check question (L105) follows it.
- F4: closed. Both controls are in (L51, L61); the removal is limited to "a broker of your own".
- F5: closed. L13, L49 and the result line (L122) changed as asked.
- F6 (blocking): closed. L72 asks for B inside the code under test; the row says the same. Side effect: N3.
- F7 (blocking): closed. L28, L36, L46 and L76 all changed.
- F8: closed (L29).
- F9: closed (L47).
- F10: closed (L30); agrees with the PostgreSQL isolation page the first review quoted.
- F10a: closed (L105).
- F11: closed (L32); it quotes the shipped `test-design` L99 rightly and asks where the two differ.
- F12: closed. The rule is pointed to `api-and-contract` L25, not taught.
- F13: closed (L48).
- F14: closed (L22), placed before the line that starts a run.
- F15: closed (L71).
- F16: closed (L59). The dropped "a final failure never stays 'in progress'" is still covered by L48 (no status left at "running") and by the section's control.
- F17 (blocking): closed (L59). A one-transaction rollback can now be "held".
- F18: closed (L77), on the tester's own copy.
- F19: closed (L31).
- F20: closed as asked (L50). Side effect: N4.
- F21: closed (L116).
- F22: closed (L87); `test-data` L57-59 carries the masking rule.

No deviation from the ready texts is stated (the fix commits have no body); the differences are in wording only.

## New findings

None blocks; all are fixed before merge.

N1. event-driven, cut: "Where a tool offers a dry run for moving a receiver's position, run that first and show the plan." The study has it from the vendor (lines 188-189, "Dry run first"), and no other line of the page says it. Case: the person allows an offset reset; the agent executes at once, and a wrong group or range is replayed to receivers. The word still guards the step, so it does not block. Fix, L88: "Name the broker, the environment and the queue when you ask, with a dry run's plan before moving an offset."

N2. event-driven, cut: "show the last state seen on timeout" (study lines 87-88). L49 now sends the reader to `test-code` for waiting, but that page (L30) says nothing of it, so the rule has no home. Case: a wait times out and the report cannot tell "late" from "wrong state". Fix, L49: "Wait as the `test-code` page says, up to that bound; show the last state seen."

Room for N1 and N2 (the page is at 14,989 of 15,000 bytes): in L13 cut ": wait for an observable event, never sleep" (`test-code` L30 has it); in L88 shorten to "even reading a queue can count toward a message's retry limit" (L24 now says the hiding). Measured result: 14,991 bytes.

N3. concurrency L72: "the log says B was inside the code under test ... before A finished there ... A run in which the requests only took turns before that code tested nothing". L28 calls a stale save stepped at human speed valid, and L109 reports it "held in the order A read, B read, A save, B save". There B's save starts after A's has finished, so read literally the correct check becomes "not measured", and the row's first half ("shown inside the code under test") lets the critic say so. The page says the opposite in two places and the error never makes a false pass, so it does not block. The gap is in the first review's ready text. Fix, L72, after "is not enough.": "For a stale save the order itself is the overlap: both read before either saved." (page: 14,729 bytes). Row: "the overlap is shown, inside the code under test by a log or a time stamp, or by a forced order, and the check ...".

N4. data-migrations L50. The old control held the page's only mention of reading an old-code record "in both shapes"; L46 says only "write through it, not only read". Case: the old version saves a rental after the backfill, filling only the old column; the save succeeds and the new code shows no price. The new control also leaves the copy with a column that makes every old-code write fail, the harm F19 closed in L31. Fix, L46: "write through it, not only read, then read that record in both shapes:"; L50: "Control: on a second copy add a required column ...".

## Size cuts on event-driven, one by one

- Lost: N1, N2.
- Covered elsewhere: "waiting by polling with a deadline" (L48, L49); "It says nothing about repeats, order or failure" (L94); "Say which repeat you made" (L93, L94); "a generous wait turns a slow flow green" (the bound's source in L48, the lateness control in L51); "you saw one retry and took exhaustion for checked" (L68, L94).
- Reason or example only: why the path is drawn; the 24-hour bus; two of the reasons in L88; "how many attempts, how far apart, what happens at the end" (the end is judged in L67, the count is shown in the L121 example).
- No cut removed a fault's control.

## Seam and class notes

- DUPLICATION AND CONSISTENCY: the ruled seam holds as brief section 6 has it. A job's retries, giving up and backlog are taught on background-processes (L58, L61), and event-driven L13 points there. A message's retries and parking are on event-driven (L67, L68), and background-processes L58 points there. "One effect when handled twice" lives on event-driven; background-processes L39 points.
- One road and factory node: fit -- no fix makes a vendor or project name a condition; the node's answers in the brief are untouched.
- VARIETY: fit -- each unknown the fixes touch ends in a question or "not measured".
- otherwise: tried a project that holds a key's messages (L67, asks), last save meant to win (L29), a scheduler that doubles the hour (L32), a one-transaction tool (L59), a stale save by hand (fails: N3).
- CODE QUALITY: none found, no code in the diff. Tests: none owed (text).
- class completeness: axes walked over every added line -- harm before the word, expected result without its condition, control that shows its fault, contradiction with untouched lines, rule lost by a cut or replacement.
- probe: none -- text pages, no new code behaviour.

## Trail

- Read whole: the dispatch header, the first review, the fix diff, event-driven.
- Read in part: the Craft sections of the other three pages; the brief by grep for the four page ids (sections 3, 4, 6, 7) and size; the four studies by grep or line range; `test-code` L30, `test-design` L99, `api-and-contract` L25, `test-data` L52-59.
- Not read: `factory/RULES.md` again; the other two groups' pages; the studies' web sources.
- `git diff -U0 1dd2bcbd aaf37273 -- <the eight files>`: seven files changed; of the rows, only concurrency.json.
- `grep -niE 'dry run'` over event-driven, data-migrations and stand: one hit, data-migrations L19 (the positive control), none in event-driven.
- `grep -niE 'both shapes'` in data-migrations: a hit at 1dd2bcbd L50, none at aaf37273.
- `check_page.sh /home/user/wt/merge-20261224 <id>` for the four ids: `page check: ok` each.
- Sizes with the proposed fixes: measured in memory, no page written.
- `git status --porcelain` before this file was written: empty.
