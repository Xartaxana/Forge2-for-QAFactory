# Re-review t-10791IMT: card N3, the fix round (w/t-10783IMT, ae495507..52bd6269)

## Verdict lines
- N3 fix round: blocker -- every ruled finding is fixed, but CI is red on this head: a new test expects git to need over 1 ms (finding 1); failure_class: capability. The other findings are words and one three-line cut
- 1 the ruled findings: fit -- F1 to F7, F10, C1 to C5 all done
- 2 the too-large guard: fit -- a way on on both roads and unattended; a "cannot" keep hides no file later
- 3 words: fit_with_fixes -- two lines are false in one case each (2, 3), three are not plain (4, 5)
- 4 the unattended end print: fit -- all three cases say it
- 5 beyond the request: fit -- three small things, named below
- 6 the snag: fit_with_fixes -- the guard is equal, only the error text differs (6)
- tests (Q5): blocker -- finding 1
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- free.go::freeRow (6); no other second reader of a row's lines or commit-id pattern in the diff
- CODE QUALITY: fit -- go-cover, quick-a, b, c and staticcheck are green
- one road, factory node, VARIETY, architecture: fit -- no name of a harness or language; an unlistable state is a question, never a pass

class completeness: surface = what is printed and when. Walked: ordinary, over 20, too large, git failing, no git, no baseline, stop, dead end, `without`, next group, next stage, nested repository.

## 1. The findings
- F1 fixed: free/changes.go::readBaseline. F2 fixed: changes.go::git, ::list, four rows in TestSinceTheBaseline.
- F3 fixed: free/changes.go::changes, ::byPath, ::tooMany, ::changesShown.
- F4 fixed: TestExitQuestionKeepAndUndo changes src/0064.go after the keep and expects exactly it; under the mutant that question cannot appear, so not re-run.
- F5 fixed as worded: `part_ask_led`, ask.go::news (but see 3). F6, F7 fixed: `changes_question` (see 2, 4, 5). F10 fixed: forge/mechanisms.json.
- C1 fixed: ::changes ends in `return r.asked(st, k)`. C2: ::openPlaces. C3: ask.go::linesRow. C4: TestValid gone, its row in TestBaselineTable. C5: opened.CommitID, r.render.

## 2. The guard
Probed at the bound: 1500 long names gave one readable question (1,030,225 of 1,048,576 bytes); 1505 took the cannot road. A "cannot" keep passed its own stage, its later groups included, only while git still failed; the next stage asked, and once git answered the file was asked about. Unattended: one carried question per stage, and the run goes on.

## 4. Unattended
Seen in the print after `resume --choice without`, for a list of 25 and for "cannot": the question with its paths or reason, then "reply used: not answered: nobody was asked: unattended". Mode night: TestExitUnattended reads the same at `done`.

## 5. Not asked for, all harmless
- changesNote prints the stop line before the cannot line too; it reads better.
- lineStopMore is new; needed, since a stop writes no question file.
- run_test.go::tracked and test helpers use testpkg.Must; a failing git there no longer shows its message.

## Findings
1. Blocks; no logic. free/changes_test.go:116, TestExitCannotList. CI run 50953964490, job go-crap4go: `--- FAIL: TestExitCannotList ... git did not answer in 1ms`; git answered in time and the ordinary question came. Other Linux jobs passed by luck. Fix: `{time.Millisecond, 1, "git did not answer in 1ms"}` becomes `{0, 1, "git did not answer in 0s"}`: the time is over before git starts. Ran 8 times in a copy: ok.

2. Not blocking, this round; words. The stop line is false for her own untouched nested repository: probe, stop with `vend` untouched, printed "what differs now ...: vend". Only the question's text has the folder caveat. New line: "what differs now from when the request began, whoever changed it, outside the places where you allowed the agents to write (a folder that is its own repository, or a file that cannot be read, may be listed without a change; a change you kept, or that nobody was asked about, is in a question above; nothing is undone for you):"

3. Not blocking, this round; words, in `part_ask_led` and ask.go::news. "when the question names options" is also true of a stage's own question: the onboarding brief asks for answers by letter (a. b. c.). `--option a` is then refused. Write: "(the person's words on stdin; a question that itself prints a command with --option is answered with that command)".

4. Not blocking, this round; words. "are not checked" reads as if the work itself were untested, and "baseline" means nothing to her. Both lines are also printed as debts at the end.
   - lineNoGit: "The factory cannot show you which files this request changed, because there is no starting point to compare them with (%(why)s)."
   - lineNoBase: "the factory cannot show you which files this request changed, because its note of how your repository looked at the start is missing or cannot be read"

5. Not blocking, this round; words.
   - lineMore: "the request's record" is a place she cannot find. Write: " and %(n)s more, all listed in this question's file, .light-factory/free/<task>/questions/<n>.json (<task> is the request's id, <n> this question's number)".
   - text: "outside the places you opened" means nothing to a person who was never asked to open one. Write: "outside the places where you allowed the agents to write".

6. Not blocking, this round; removes logic. free.go::freeRow: `len <= 2` and `len < 3` are the same guard, and the row returned is the same. Only the error differs: "its three lines (no-flow, refile, untrusted)" becomes "its 3 lines"; no test or text reads it. Take `return linesRow(items, "free", rows.FreeLineUntrusted+1)`.

True and plain where printed: keep, undo, both "cannot" options, lineCannot, lineStopMore, the folder note in the question's text.

All replacements of 2 to 6 were applied in the copy: `go vet` clean; rows, pages_check and the exit, ask, wait, print and start tests of free: ok.

## Battery
git-child: the submodule row is in TestSinceTheBaseline; the others are unchanged. record-file: no new key; `changes` only grows, and the very large file is TestExitCannotList. No row to add.

## Trail
Read: h42.txt; first review; rulings; the whole fix diff; both changes.go, old and new; ask.go 1-560; state.go 425-690; run.go, next.go, free.go at the callers; the ban, ask and onboarding rows of assignments.yaml.
Ran, in the archive copy t-10791IMT-1 only: `ok factory/tools/changes 12.884s`, `ok factory/tools/opened 4.365s`, `ok factory/tools/free 15.640s` (exit-check tests, unmodified); five probe tests (without, nested stop, cannot then later, the size bound, freeRow), since removed; then the replacements: `ok factory/tools/free 42.298s`.
CI run 50953964490 on 52bd6269, read, not re-run: go-crap4go and all-green failed, the other jobs succeeded.
probe: none -- no mutant run; F4 settled by reading, as the dispatch allows. Worktree status empty.

## The Lead's walk of the last round (22.12.2026, 52bd6269..eefe5183 less the merge of main)

- fixed 1: free/changes_test.go::TestExitCannotList, the row `{0, 1, "git did not answer in 0s"}`.
- fixed 2, 3, 5: the words as given, in changes_question, part_ask_led and ask.go::news.
- fixed 4, with other words: a row line that begins "the factory cannot" reads as a command name in TestNamedVerbsAreShipped, so both lines begin "It cannot be shown which files this request changed".
- fixed 6: free.go::freeRow returns linesRow.
- F8, F9 and F12 of the earlier rulings: factory/START.md, the first paragraph.
- No function, branch, state or write path added. Border 0.
