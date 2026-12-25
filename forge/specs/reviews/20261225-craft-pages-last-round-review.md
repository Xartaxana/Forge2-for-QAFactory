# Review: craft pages, the last wording round (t-11019CWD)

reviewed:828687e6
verdict: blocker -- 2 blocking findings (performance, security), 6 not blocking; each has its exact replacement text below
failure_class: spec -- both blocking sentences are ready texts of the re-reviews, applied word for word

Scope: the thirteen fixes of nine commits (9b65ca08..5f22b17c) and what each touches on its page. L = line of the page at 828687e6.

## Verdicts

- performance: blocker -- F1
- security: blocker -- F2
- accessibility: fit_with_fixes -- F3
- privacy: fit_with_fixes -- F4
- event-driven: fit_with_fixes -- F5
- command-line: fit_with_fixes -- F6
- data-migrations: fit_with_fixes -- F7, F8
- concurrency: fit
- no-environment: fit
- size and generated block: fit -- all nine pages were under 15,000 bytes before generation (largest: event-driven 14,991, accessibility 14,978); each generated block holds the index's six common criteria and the row's four, in order
- one road, factory node: fit -- no fix makes a tool, language or project a condition, except the dry run of F5
- variety: fit_with_fixes -- F5 asks for a thing some tools lack; no other fix stops a stage
- otherwise: fit_with_fixes -- cases tried: a limit every run must meet (F1), a token in parts (F2), a phone field left empty (F4), a broker tool with no dry run (F5), an old call that overwrites (F6), a table that already holds records (F8), a setting whose side is unknown (held, no-environment L19), a stale save stepped by hand (held, concurrency L72)
- duplication and consistency: fit_with_fixes -- F6 (L69 against L81 of the same page)
- code quality, tests: n/a -- text only
- probe: none -- text pages, no new code behaviour

## The thirteen fixes

| # | from | page, line | sentence now | answer |
|---|---|---|---|---|
| 1 | A-N1 | performance L39 | "that is neither held nor broken: write not measured, too few runs." | in but wrong: F1 |
| 2 | A-N2 | security L44, L119 | "change one character in the middle of your own token's signature or value"; "one middle character of B's token changed" | in but wrong: F2 |
| 3 | A-N3 | security L54 | "and, for a refusal by identity or role, "the refused account makes an allowed call with the same session"" | in as asked; agrees with L40 and L66 |
| 4 | A-N4 | privacy L39 | "The same holds for a phone number: one the project owns, or none; ..." | in as asked; gap F4 |
| 5 | B-N1 | accessibility L69 (room made at L27) | "Assert keyboard use and focus." | in as asked; too thin, F3. L27 without "Also" reads well |
| 6 | B-N2 | accessibility L95 | "Taking "the keyboard works" to mean the screen reader works." | in as asked; sourced (study t-10957SDF, line 95) |
| 7 | B-N3 | command-line L69 | "one that would delete or send outside it, or deploy, waits for the word." | in as asked; narrower than L81, F6 |
| 8 | B-N4 | command-line L19 | "Conventions on this page come from POSIX, the Command Line Interface Guidelines and no-color.org." | in as asked |
| 9 | B-N5 | no-environment L19 | "one that reaches a shared or production side, or whose side you cannot tell, waits for the word." | in as asked; only that run waits |
| 10 | C-N1 | event-driven L88 | "with a dry run's plan before moving an offset." | in as asked; drops a condition, F5 |
| 11 | C-N2 | event-driven L49 (room made at L13) | "up to that bound; show the last state seen." | in as asked |
| 12 | C-N3 | concurrency L72 | "For a stale save the order itself is the overlap: both read before either saved." | in as asked; agrees with L28, L120 and the generated criterion at L108 |
| 13 | C-N4 | data-migrations L46, L50 | "then read that record in both shapes: a new required column ..."; "on a second copy add a required column ..." | in as asked; F7, F8 |

## Findings

**F1. Blocking. performance L39.** "Where a handful of runs fall on both sides of the line, say so; that is neither held nor broken: write not measured, too few runs."
Scenario: the story says "the export finishes within 60 s at most". Five successful runs take 41, 44, 43, 45 and 95 s. The requirement is broken by the fifth run. The sentence covers any line, so the agent writes "not measured, too few runs" and no bug is filed. The rule is right only for a median or a percentile; the re-review's example was a median, the text it gave was not limited to one.
Replacement: end the bullet at "with how many it needs." and put this new bullet after it:
`- Say before the run whether the line is for the median, a percentile or every run; where the target does not say, ask, and meanwhile give the values as not judged. For a median or a percentile, a handful of runs on both sides of the line is neither held nor broken: give the count on each side and write not measured, too few runs. A limit every run must meet is broken by one successful run past it.`

**F2. Blocking. security L44 and the example at L119.** "change one character in the middle of your own token's signature or value and resend it"; "the same request with one middle character of B's token changed is refused with nothing of the order in the body".
Scenario: B's token is a signed one in three parts. Its middle character lies in the payload, not in the signature. The server never checks signatures. The changed payload no longer reads as valid data, so the server refuses it for that reason; the agent follows the example and writes "held", and a sign-in anyone can forge is missed. Measured on a sample token with a simulated server that skips the signature check: 627 of 693 changes around the middle of the whole token were refused, 0 of 693 around the middle of the signature. The unchanged token working again does not show the difference. The example is the worked model, and "or value" in L44 allows the same reading.
Replacement, L44: `change one character in the middle of your own token's signature (usually the last part of a token whose parts are joined by dots; the whole value only where it has no parts) and resend it;`
Replacement, L119: `the same request with one character in the middle of the signature of B's token changed is refused`

**F3. Not blocking. accessibility L69.** "Assert keyboard use and focus."
Scenario: the page's own breach (L126, a control Tab skips). An agent writes a test that sets focus on the control by script and asserts it is focused. That is green, though no Tab press reaches the control.
Replacement: `Press Tab and Enter too; assert focus and effect.` (page before generation: 14,997 bytes)

**F4. Not blocking. privacy L39.** "one the project owns, or none; where the form demands one and the project has none, ask."
Scenario: the phone field is optional and is left empty. No phone was followed through logs and exports, yet nothing tells the agent to say so; the Outcome wants each kind of data followed to its end. Where the form demands a number, the sentence stops at "ask".
Replacement: `one the project owns, or none, and then the phone is not measured; where the form demands one and the project has none, ask, and go on with what needs no account.`

**F5. Not blocking. event-driven L88.** "Name the broker, the environment and the queue when you ask, with a dry run's plan before moving an offset."
Scenario: the broker's tool has no dry run. The sentence cut in the first fix round began "Where a tool offers a dry run"; the condition is gone, so the agent either cannot ask or invents a plan. The study (lines 188-189) sources the dry run for one vendor's tool only.
Replacement, from the start of L88 to "for good;": `Name the broker, environment and queue when you ask; to move an offset, also the group and range, by a dry run if there is one. Why: a purge deletes messages for good;` (14,989 bytes)

**F6. Not blocking. command-line L69.** "one that would delete or send outside it, or deploy, waits for the word."
Scenario: a pipeline job calls `stockbed export -o` with a path on a shared disk. It neither deletes, sends nor deploys, so by this sentence it runs, and it overwrites the shared file. L81 holds back overwriting and real accounts or services, and the criterion at L113 repeats it for overwriting; so the page guards it elsewhere, but the sentence next to the step is the narrower one.
Replacement: `one that would delete, overwrite or send outside it, deploy, or reach a real account or service waits for the word.`

**F7. Not blocking. data-migrations L46.** "write through it, not only read, then read that record in both shapes: a new required column with no default breaks its inserts."
Scenario: the reason after the colon now explains the reading, which it does not fit, and no expected result is given. An agent sees the new column empty on a record the old version wrote and files a bug, though a later step of the same rollout fills it; or sees it and says nothing.
Replacement, for the whole quoted passage: `write through it, not only read: a new required column with no default breaks its inserts. Then read that record through the old version and the new one: each shows what was saved, or a later step of the rollout is named that will fill it.`

**F8. Not blocking. data-migrations L50.** "on a second copy add a required column with no default and see the old code's write reported as failing."
Scenario: L23 asks for a copy that already holds records. SQLite refuses this column (rerun here: "Cannot add a NOT NULL column with default value NULL"); PostgreSQL refuses it on a table with rows (general knowledge, not run here). The column is not there, the old write succeeds, and a sound check ends as "not measured". No false pass, so it does not block.
Replacement: `on a second copy add a column, fill it for the old records, make it required with no default (many databases refuse this in one step on a table with records), and see the old code's write reported as failing.`

My replacement texts were read once more against the brief before hand-back: one to four sentences a bullet, ASCII, no refused token, nothing newly sent, scanned or changed without the word, each unknown ending in a question or "not judged"/"not measured". That second reading changed two of them: F1 was split into its own bullet and given "meanwhile", F2 got "usually". Each quoted sentence occurs once on its page. With all of them in, every page stays at or under 14,997 bytes before generation. None touches a generated block or an index row.

## Seam and class notes

- Class of the first round (state changed on a shared stand without the word): walked over all thirteen; one place, F6. No-environment L19, privacy L39 and event-driven L88 make nothing run earlier than before.
- Class "a verdict that reads false": F1 and F2 (a real fault reported as none); F8 (a sound check lost).
- class completeness: for F1, the page's other lines on runs and lines (L25, L38, L87, L124) agree with the replacement. For F2, L66 and L95 hold. For F6, L82 and L97 hold.
- Analogs outside the last round's passages: none found on these nine pages; the other three pages were not read.

## Spot-checks

- The round is thirteen fixes: four, five and four new findings in the three re-reviews; every one has its text on the page.
- No page text changed after the round but the generated block: `git diff --stat 5f22b17c HEAD` gives 11 insertions and no deletion on each page. `git diff 828687e6 HEAD` on the pages and the index is empty.
- `test-code` still holds the waiting rule event-driven L13 now only points at.

## Trail

- Read whole: the brief, the three re-reviews, the nine commits' diff, the nine pages. By search only: the four studies named above, the first review of group C, `test-data`, `stand`, `test-doubles`; part of `test-code`.
- Not read: `factory/RULES.md`, web sources, the other three pages.
- Commands: `git log --grep ... -p`; `wc -c` on the pages before and after generation; a short Python comparison of each block with `factory/data/craft-pages.yaml` (equal, 10 of 10 criteria, nine times); non-ASCII count (0 on nine pages); the token simulation of F2; the SQLite statement of F8; the replacements applied in memory only.
- `check_page.sh` was not run: the script is not in the repository (the brief names a path on another machine). No go test was run, as ordered.
- Nothing but this file was written in a worktree.
