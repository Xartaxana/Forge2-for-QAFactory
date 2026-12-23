verdict: fit_with_fixes

# t-10899IMT: code review of cut requests B2 (N2, N3), w/t-10897IMT at 9f1ed945

The main road works in the real binary. A start with anything unfinished gives no number, `--new` starts, and the reminder comes once a term, by name, with the three ways. Nothing blocks. Five fixes belong in this round; four are one clause of text each.

- N2, continuation or new: fit_with_fixes -- F1, F2
- N3, the reminder: fit_with_fixes -- F3, F4, F5
- tests: fit_with_fixes -- F6
- one road: fit -- no stage, project, language or harness name in the new code; `1.0.0` in a row's text repeats `part_old_runner`
- factory node: fit -- `project differs:` and `free agent:` stand per node in the draft; no harness is named; the prints work with no command text, except F5
- VARIETY: fit -- an unreadable record is named and holds nothing; a bad `remind` line falls back to the earlier valid one or to 7; nothing stops a stage
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- S1
- CODE QUALITY: fit_with_fixes -- S1, S2; every new function is under 60 lines and 3 levels
- class completeness: walked the states no row, in flight, resumed, open question, answered, list, list in part, dead end, 1.0.0, unreadable rows, unreadable question, done, stopped; onboarding cut, with `--new`, not onboarded; modes live, night, comparison (by the test); every caller of `Requests`, `openOthers`, `holdsPrinted`
- probe: two valid mutants, one killed, one survived (F6); one invalid call

## Findings

### Blocking

None.

### Should fix

**F1. `entry.go::openOthers` (line 60) -- the list is not "newest first", and the cap hides the request that moved last.** Blocks: no.
- Run: seven open; the oldest one gets `free next` a minute after the others stopped. The held start shows five requests, all "last moved 15:23", then "2 more, older". One of those two is the only one "last moved 15:24".
- Cause: `journal.Requests` sorts by journal events (start, refile, end). A step, a question or a wait writes none. Spec 3.2 says "newest activity first".
- The reminder's cap of three has the same order, and unreadable records take places among the five.
- Fix: collect the entries with the time of their last row, sort them by it, then fill `lines` and `waiting`. An unreadable record has no time and goes last. About 6 lines, paid for by S1. One test row.

**F2. `assignments.yaml` `part_open_list` (line 304) -- "answer its questions" cannot be judged from what is printed.** Blocks: no.
- Run: an open question "Which price list?" in the request "Cart totals"; a new chat brings "The price list is B". The entry says only `it waits for the person's answer` and `first words: Cart totals`. The question is nowhere in the print.
- A weak model sees no common subject, reads "clearly a new request" and adds `--new`: a second request for the answer to the first, the defect this node exists to prevent.
- Fix, one sentence after "Compare the person's words with them.": "Of each that waits for their answer, first run the `go on` command: it prints the questions."

**F3. `part_remind_waiting` (line 317) -- "Now" names a door a dead end does not have.** Blocks: no.
- Run: a real dead end (`planbad`), then `--new`. The reminder says "pass their words by the `said` command its status prints". That status prints no `said`, only "Answer with one word: retry or stop" and `free resume --choice <the word>`. `said --question 1` is refused: "no question 1 was asked".
- The sentence to the person ("waits for their answer on <each question>") does not fit either: what waits is a choice.
- Fix: "- Now: do with their words what its status says (a `said` command, or at a dead end the command for the one offered word)." In the sentence: "on <each question or choice in a few words ...>".

**F4. `craft-pages.yaml` `command_text` (lines 15, 16) -- a reply to the reminder can go to the wrong request.** Blocks: no.
- The new clause "words that answer or close another request you told them about go to that request" stands only in the item "Their message while no question is open". The reminder is to be said "with your next message", and at the start of a request that is often the planner's question.
- Then the item above rules: "Their next message is their reply ... write their reply word for word ... give it to the `free said` command the print names, whatever it says." The answer for the old request goes to the new one's stage, and the old one stays waiting. Shown by reading the two items; no live chat was run.
- Fix: put the clause into the item "When a print shows a question" too: "words in it that answer or close another request you told them about go to that request, not into this reply;". Regenerate the golden.

**F5. `part_remind` (line 309) -- two clauses are missing.** Blocks: no.
- (a) The same request twice in one turn. A readable open request always holds the start first, so a due reminder nearly always follows a list the agent has just read, often after asking "is it this one?". It then names the same request again, and nothing says to join the two. Fix: "If you have just asked them about one of these, do not explain it again: ask only the three ways."
- (b) "they can ask for it more often, more rarely or never" names no command. Only `command_text` holds it. An agent led by prints alone cannot carry out the wish, and `START.md` does not name it either. Fix: append `: factory journal remind --days <n or never> --file <their words>`.

**F6. Tests: two holes, both in behaviour the spec names.** Blocks: no.
- Survived mutant: `standsAt`, `err != nil || len(nums) > 0` -> `err == nil && len(nums) > 0`. An unreadable question then reads "the person's answers are in and nobody went on", an unknown taken as a fact. No row has a broken `questions/1.json`. Add one to `TestStartIsHeldByOpenRequests`.
- `entry_test.go:85`: the `status` check asks only for the id or `state: `, which every status prints. Spec 3.6 test 2 asks that status names the next move, and section 1 that every command a text prints is run in its state. The `said` of the reminder never is, so F3 passed. For the dead end, assert `free resume` and its choice.

### Small

**S1. `others.readable` and `unfinished` are one fact twice.** `readable` always equals `len(waiting) + unfinished`, and `free.go:170` adds them up again. Keep `readable`; the count is `readable - len(waiting)`; the `else` goes. About 4 lines.

**S2. `onboard.go:192-201`** rebuilds a list of ids from `[]Request` in 8 lines. Prepending `journal.Request{ID: rec.ID}` and using `slices.DeleteFunc` as before needs 3. About 4 lines.

**S3. "1 more are not finished"** with nothing named before it: more than what? "Other requests not finished, cut or led in another chat: %(n)s; ..." is right for every number. `at most once in 1 days` in `runRemind` has the same fault.

**S4. The report and the commit name no AR invariant touched.** The draft's section 1 lists them; carry one line. The report's `forge/mechanisms.json` row belongs to this round.

## Size

+344 confirmed by the report's command: free 244, journal 95, `host_adapter` 5. 304 without comment lines. The estimate was wrong more than the code is loose: every new function serves a scene of the dispatch.

| What goes | Lines |
|---|---|
| S1, the double count | 4 |
| S2, the id list | 4 |
| `runRemind`, the separate UTF-8 check: `safeRemind` refuses the same words at the write, with a vaguer text | 3 |
| Total with nothing lost | about 11 |
| **For the Lead:** the kept `words` and `--file` of `journal remind` | about 18, tests about 6 |

On the last row: nothing in the factory reads `words` back. Grep `\.Words` and `"words"` over `factory` without tests: only `journal.go`'s own check and unrelated data rows. Without it the agent runs one command and writes no file first. Lost: seeing in the journal a wrong reading of "every other week"; the command already prints the term it recorded. Spec 4.2 closed this, so the decision is the Lead's.

Tests: no row is empty; the weakest are `-1`, `x` and `+5` in `TestRemind` (same branch as `1.5` and `07`).

## Checked and right

- An unreadable question makes `status --task` end with exit 1 but names the file, and `stop` works. A bad journal line is reported twice at a start (two reads), on stderr only. No change asked.
- Each state's line, with a real `ask`, a real dead end and a real list. A list answered in part still reads as waiting and is named in the reminder; `stop` on it ends as `done`.
- 1.0.0: listed, can only be ended, and its status says to start it again.
- Unreadable rows: listed with the folder to move, hold nothing.
- Onboarding: a cut one holds the next, with its own first words; `--new` starts a second. A project not onboarded is refused with the onboarding door, with and without `--new`.
- Reminder: night silent and unmarked; the next live start said it; the second live start in the term silent; `never` silent, also with two broken `remind` lines after it. A mark ahead, a held start and comparison: the builder's rows, green in the control run.
- `--new` twice, `--task` with no value, an unknown flag: refused with the usage. This closes the report's "not tested".
- `journal remind` with no session variable works; `0` and a missing file are refused, nothing written.
- `holdsPrinted`: `part_ticket` still prints `request <id> started`; no other shipped text does.
- `arm.py::parse_register` keys on the closing mark, once, outside the block: both hold in the new golden. `test_score.py` hashes its own `LINE`. Neither breaks.
- With no command text: the held print names `--new`, the `go on` and the end command; `START.md` agrees. Whether free words reach the factory at all is the harness's property (spec section 8, live chat).
- `similar:` holds: `journal.Requests` has two callers, both changed; `otherState` and `maxOpenLines` are gone. `friction:` honest.

## Seam notes

- F1 and S1 touch the same struct: one edit. F4 changes the golden.
- The branch is on no remote: no CI run exists, so the clone ratchet was not read. It needs its PR run before the merge.

## Trail

- Read: the diff whole; `entry.go`, `entry_test.go`, `stub_test.go`; `state.go` 300-673; `ask.go` 45-335 and 380-680; `free.go` 80-145 and 309-384; `journal/commands.go` 60-235; `journal.go` 60-205 and 267-319; `arm.py` 798-810; spec sections 1, 3 to 10; plan review; build report.
- Binary built from a clone of 9f1ed945, installed into throwaway projects `proj`, `p2` to `p5` under `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10899IMT-1`. The onboarding mark was set by a helper. 1.0.0's rows, one plain dead end and the broken files were written by hand; the list and the real dead end came from the package's stub agent (`go test -run TestZZ`, clone only).
- Control in a clean second clone (`mut`): `go test ./tools/free/ -run 'TestStartIsHeldByOpenRequests|TestOpenList|TestCutOnboarding|TestReminder'` -> `ok 12.778s`.
- `mutate_once.py --root <mut> --target factory/tools/free/entry.go --package tools/free`: (1) two tests in one call: `outcome: invalid`; (2) `answerGiven` no longer waits, `TestReminderNamesTheWaiting`: `outcome: killed`; (3) the mutant of F6, `TestStartIsHeldByOpenRequests`: `outcome: survived`. Status empty after each.
- The worktree t-10897IMT was not changed: `git status --porcelain` prints nothing.
