# Review of the session accounting spec (t-11468ZSB, critic, plan gate, 28.12.2026)

forge/specs/20261228-session-accounting-spec.md: blocker -- the count is right; F1 lets a worker past its cap on an error in advice code, F2 leaves the detector almost silent in main sessions, F3 has pages and edges false after the ruling
failure_class: spec
The ready texts below close all findings; no redraft is needed.

Per node: N1 fit. N2 fit. N3 fit_with_fixes (F6). N4 blocker (F1, F3, F4). N5 blocker (F1, F2). N6 fit. N7 blocker (F3). N8 fit_with_fixes (F5).

"Prototype" below is the spec's N2 to N5 written into a scratch clone of f84c71e8. Transcripts were read only.

## Findings

**F1. Advice code can switch the caps off. Blocks N4 and N5.**
- `line_use` calls `reads` inside `scan`, and `evaluate` calls the marks before `tell`. An exception there reaches `budget.body`, which prints `own error` and exits 0. The state is not saved, so the next call fails the same way.
- Input: a worker at 400,001 of 400,000 tokens, `foreign_write.py` not importable. Result: exit 0, `hook_failed`; the same call with the file present: exit 2, `cut`.
- About 110,000 real tool calls and 60,000 random strings raised nothing: the import is the live risk.
- Second half: the marks run before `save(sp, st)`. A hook killed while it journals leaves the old state. Three killed calls and one whole one wrote `session_model` 4 times. With the ready text a killed call is not repeated; that mark is lost, which the spec already accepts.
- Fix: R1, R2.

**F2. `reads` misses the way commands are written here. Blocks N5.**
- `foreign_write.parse` gives None for a segment of `NAME=value`, and `export`, `echo`, `cut`, `sort` are not in the list. Each breaks the streak. In main sessions an assignment alone disqualified 10,490 single-call replies, `cut` 1,909, `export` 1,899.
- Firings over transcripts changed in the last 30 days:

| | main: 41,2xx replies, 28,013 with one call | subagents: 34,1xx replies |
|---|---|---|
| the spec's list | 55 | 629 |
| R2's list | 431 | 878 |
| both later calls name something first seen in the result before (a false line) | 6 of 55; R2: 48 of 431 | 51 of 629; R2: 92 of 878 |
| all three calls already bundle several reads | 6; R2: 137 | 112; R2: 216 |

- So about one line in ten is false under either list (a word heuristic, an estimate). 55 firings in a month cannot move a 72% share; the trial would end N5 for a reason that is not its idea.
- Fix: R2. The decision says "a shell command that only reads" and then lists; whether the list is closed is the Architect's word, the Lead confirms before N5.

**F3. The text below the head no longer says one thing. Blocks N4 and N7.**
- N7: "a hook also writes which model the session and each worker ran on" is false on a local host, and the page ships.
- Edge 9: "A `session_spend` is written with its number" is false for a local Codex session: no cloud, no mark.
- Edge 3: "On a cloud host the last `session_spend` holds" holds only for a mark that was committed and pushed. The line stands in the container's working tree until then. "At most one step" (Decision 3) is therefore not reached by this design; the real bound is the last push of the journal. Record for the Architect.
- `forge/docs/close.md` asks "Is the session's last journal line a session_end?"; after `no_work` a mark may follow it. The reader row says `unchanged`.
- Fix: R3.

**F4. The test helper hides what the tests are about. Fix before merge.**
After the ruling no local test sees a mark. The prototype passed 113 of 113 locally; with the cloud variable set 24 failed (base: 0). Filtering the marks out of `events(root)` would also hide a mark written where none is due. Fix: R4, run: 113 of 113 with the variable set.

**F5. The one-call acceptance has no usable threshold for main. Fix before merge.**
Even 431 firings a month are 1.5% of the single-call replies, so the shares will be read from noise. The decision's other half (a reply of several calls follows most firings) can answer. Which half decides is the Architect's; R5 proposes it.

**F6. Three tables against forge/TESTING.md item 2. Fix before merge.**
`band.rows` and `budget.reads` are pure, but the Layer-3 list names neither, and a reviewer must refuse a table for an unlisted function. `astray` reads three files: a table for it is refused outright. Fix: the Lead adds two lines to forge/TESTING.md; the `astray` rows go through the hook. R4.

**F7. `evaluate` passes the limit. Fix before merge.**
Written inline as N4 and N5 say, `crap_ratchet.py` prints `evaluate complexity 23 (limit 20)`; base is 19. In R1's shape it is 20 and the ratchet prints no `new:` line.

## The dispatch's questions

1. **Edges.** 1, 2, 4, 5, 6, 8, 10, 11, 12, 13 decided rightly. 3 and 9 wrong as written (F3). 7 right, with its price unsaid: four parallel calls gave four marks of each kind, each a whole count. 14 see below. 15 right in code, wrong in close.md (F3). Edge 2, small: the count is made before the lock, so of two marks written at once the later line may be the older count, by seconds.
2. **The count.** Three local sessions through `journal.py --event session_end` on a scratch root against `window.py` on a home of one session: 507, 975 and 8,720 requests, every figure of every model equal, difference 0. Exact under this condition: every line of one message id carries the same usage (0 differing of 66,966 ids in transcripts of the last 10 days), whole files, one session. The late import of band and retro works and costs about 110 ms; the count 0.3 to 3.4 s.
3. **The hook.** Median of 20, before and after: no new line 118 and 103 ms (191 MB); one new `Bash` line 117 and 132 ms (191 MB), 117 and 138 ms (18 MB). First call after the update, 191 MB: 1.04 s and 1.45 s. A cloud call with a mark: 1.1 s (18 MB), 3.8 to 7.4 s (191 MB), so "up to 5 s" is low; it stays under the 30 s of `_io.py::journal`. A new model or a step on a local host: one import, about 0.1 s. `.claude/settings.json` sets no `timeout`; the host's default was not measured. Nothing added refuses a call; an error could un-refuse one (F1).
4. **The rulings.** F3.
5. **The detector.** F2.
6. **Left out.** Readers: `forge/board/serve.py::calibration`, `measure/tools/seeded.py::live` and `forge/tools/replay.py` load the journal; the first two pick events by name, the third seeds its own: unchanged, no action. A door: `extra_fields` also serves `dispatch.py new`, whose Namespace has no `tokens`: read it by `getattr`, as `cause` is. A list-pinning test: F4.
7. **What can go.** (a) `MODEL_NOTE`, its refusal and the fields `role` and `model`, about 8 code lines and two test rows: the note already says `role:<role> model:<model>`, as `cap_warning` keeps its role. Both decisions still get everything; recommended (R6). (b) `session_model` whole: a first `session_spend` at the first known model would name role and model through `tokens`. Decision 2 names the event, so this is the Architect's. (c) The rest is needed.

## Ready texts

**R1**, N4. In the bullets `model_mark` and `spend_mark`, and in `cloud()`:
- old `journals `session_model` with the note` -> new `owes `session_model` with the note`; old `journals `session_spend` with the note` -> new `owes `session_spend` with the note`; old `nothing is journaled, nothing is printed` -> new `nothing is owed, nothing is printed`.
- old: "`evaluate` calls both after `measure` ... as every other judgment there."
- new: "New function `asides(root, role, st, path, rows, info)`: one `try` around `model_mark`, `spend_mark` and the one-call judgment of N5. An owed mark is a pair (event, note) in the list it returns; the advice lines go into `info`; an exception is one stderr line `budget: marks not judged: <exception>`. `evaluate` calls it after the insertion of the caps line and before `tell`, and journals the returned pairs, with the worker's task, right after its `save(sp, st)` and before any return that follows. So an error here never skips a cap, and a hook stopped while it journals does not repeat the mark at the next call. A row of None returned earlier."

N5, old "In `evaluate`, after the marks:" -> new "In `asides`, after the marks:".

**R2**, N5, the bullet `reads(call)`:
- new: "New functions `reads(call)` and `reads_too(fw, c)`. True for `Read`, `Grep`, `Glob`. For a shell tool True when no segment of `foreign_write.events` writes to a file (a redirect to `/dev/null` passes), at least one segment has a head other than `cd` and `export`, and each segment is one of: only `NAME=value` words (`foreign_write.parse` gives None); a head of `cat cd cut echo export grep head ls printf pwd sort tail tr uniq wc`; `sed` with an option group that holds `n` (`-n`, `-ne`) and nothing for `foreign_write.writes` to name; `git` whose subcommand (by `foreign_write.git_target`) is `status`, `log`, `diff` or `show`. `foreign_write` is imported late, inside the same `try` as the reading: any exception, the import's too, is False, because an error here would let a worker past its cap. Residual: `sort -o`, `git diff --output`, a command inside `$(...)`."
- Test 2, added True rows: `S=/d; grep x $S/f | cut -c1-80`, `grep x f; echo --; cat g`, `sed -ne 5p f`; added False rows: `S=1`, `export A=1`, `echo a > b`.
- One row more in test 1 of N5: a worker over its stop cap whose `foreign_write` cannot be imported is still refused.

**R3.**
- N7, new: "On a cloud host a hook also writes which model the session and each worker ran on and, from time to time, the tokens used so far. The `session_end` line holds the tokens by role and model where the computer holds the conversation; the last line that holds them is the session's total up to that line." N7 gains `forge/docs/close.md` (also in `owns`): old "Is the session's last journal line a session_end?" -> new "Is the session's last journal line, a hook's model and token marks aside, a session_end?"
- Edge 3, old "On a cloud host the last `session_spend` holds. Lost: what was spent after it" -> new "On a cloud host the last `session_spend` that was committed and pushed with the journal holds; a later one is lost with the container. Lost besides: what was spent after it".
- Edge 9, new: "`codex_use` gives no model: no `session_model`, no one-call count, no `tokens` at the close. On a local host no mark, as for every session there; on a cloud host a `session_spend` with its number in the note alone."

**R4**, N4 test, old "The helper `events(root)` ... read the file themselves." -> new: "An autouse fixture of `test_hooks.py` deletes the cloud variable, so the file reads the same on a cloud host; a row about a mark sets it. `events(root)` stays as it is." Test 2, old "`astray`, one table:" -> new "`astray`, through the hook, rows added to test 1's parameters:". Section 2, added: "The Lead adds `band.rows` and `budget.reads` to the Layer-3 list of `forge/TESTING.md` before N2."

**R5**, section 5, old "The shares do not move: N5 is taken out" -> new "The Architect judges by the second number first: with 30 firings or more, a reply of several calls after fewer than half of them takes N5 out; the shares are reported beside it. N5 is taken out".

**R6**, N3: the bullet `MODEL_NOTE` goes, with the first row of test 3 and its last sentence; section 1's "The form of a `session_model` note is data (shape)." and section 7's "one note, two fields" -> "one note" follow it.

replacement texts: R1 to R6 re-read; not re-read: none
R1, R2 and R4's fixture were run as code: cap reached, import missing, killed, parallel, 21 commands and 5 broken inputs, old-shape state, both marks; `-k "budget or hung or form"` 113 passed.

## Verdict lines

- Q1 spec fit: fixes -- F2, F3
- Q2 silent points: blocker -- F1 (an error inside `scan` and before `tell`)
- Q3 seams: fit -- additive; `line_use` has one caller
- Q4 class: fixes -- F1's sibling is every call before `tell`; `asides` and `reads` cover all of them
- Q5 tests: fixes -- F4, F6. Sums: 99 test lines on 149 code lines, the branch adds 0 and 0 (the plan's estimate; the prototype's code came to a like size). Weakest rows if it does not fit: N5 test 3, N4 test 4
- Q6 duplication: fit -- one count, one shell reader, one cloud test. None found: a second reader of the `model:` line or of `settings.json`'s model (grep over forge/tools and forge/hooks; control: `settings.json` itself, 5 hits)
- Q7 code quality: fixes -- F7
- Q8 line ends: n/a on a plan. Q9 ratchets: none raised, given F7
- Q10 variety: fit -- an unknown role, model or host is silent and blocks nothing, given F1
- Q11 judgment in code: fit -- two advice lines, no refusal
- Q12 one road: fit; nothing is in `factory/`: its lines (node answers, `otherwise:`, harness) do not apply

class completeness: surface = what runs before the cap verdict in the budget hook (exception, slow count, kill, parallel batch, old state, missing module) walked; siblings axis 1 walked: retro (12 stored files with a transcript here: 8 ok and 4 red, the same before and after; 373 finished sessions with equal request lines, the 374th was still growing), calibration (one test turns red without `usage` in its fixture, as the spec foresees), band.
probe: none -- a plan; no new behaviour stands in a tree.

## Trail

- Read whole: the spec, both decisions, budget.py, band.py, usage_line.py, caps.json, window.py; in part: the other readers named here, TESTING.md, CLOUD.md.
- Premises re-run: the old-shape state (spend after the re-read equals a fresh read on both transcripts, 110,174,805 and 1,013,301,991: no double spend; the state was written by the old hook); the rows of N5 (its 9 commands and 2 other inputs answer as it says).
- Tests, in the clone: test_band, test_calibration, test_token_tools, test_start_tools, test_journal_dispatch: 1 failed (the fixture above), 496 passed.
- `first step:` after a header: `dispatch.parse` gives the same result with and without it.
- Stale base: f84c71e8 is origin/main: no; origin/main b13541dc is its ancestor, and no file of forge/hooks, forge/tools, forge/tests or forge/docs differs.
- Not run: `no_work`, the cloud line through the hook, anything on a cloud host.

## Applied by the Lead

R1 to R6 stand in the spec as given; `up to 5 s` at its head became `up to 7 s` by the review's measurement. Lead's checks against the spec: R1 asides, owed marks (N4); R2 both functions, rows (N5); R3 three pages and edges 3, 9; R4 fixture, `astray` rows, the Layer-3 line; R5 section 5; R6 `MODEL_NOTE` out. The fixes change no architecture: no second critic pass. Until the Architect's word: the list of read-only commands is widened as R2 says, a cloud mark's bound is the last push of the journal, and R5's number judges the one-call trial (L-729ZSB).
