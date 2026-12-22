# Code review t-10790IMT: card N3, the exit check by git (w/t-10783IMT, ae495507)

## Verdict lines
- N3: blocker -- CI is red on this head (F1), a new file inside a submodule passes unseen (F2), one exit asks N/20 questions (F3), and the "changed again" keep rule has no test (F4); failure_class: capability (F1, F2, F4), spec (F3)
- 1 unseen or shown as nothing: blocker -- submodules (F2); every other walked case is shown, or is a limit to name (F9)
- 2 bothered wrongly: blocker -- 65 files at one exit gave 4 questions (F3); touched-only files under one git setting (F2); `keep` typed as words is asked again (F5)
- 3 repository content or config: blocker -- `.gitmodules` with `ignore = all`, which is repository content, hides a submodule's change (F2); no command runs except her own configured clean filter, as in any `git status`
- 4 both roads: fit_with_fixes -- question, park, keep, going on and a cut run work; the printed door misleads (F5); `without` writes no debt row (C1)
- 5 older assertions: fit -- run_test.go only gains lines (`tracked`, its call, one import); no other older test file is in the diff
- 6 size: fit_with_fixes -- about 18 Go lines and 12 test lines can leave; the rest stands on a ruling
- 7 words: fit_with_fixes -- five phrases are false in a case where they are printed (F6)
- 8 `status` after a stop: fit_with_fixes -- it does list her later files; fix by words only (F7)
- tests (Q5): blocker -- one mutant of load-bearing behaviour survived (F4); TestValid repeats TestBaselineTable (C4)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- `commitID` copies opened/branch.go:24; `changesRow` copies ask.go::banRow (C3, C5)
- CODE QUALITY: blocker -- exitChanges, cyclomatic 17 over 15 (F1)
- one road: fit -- no harness, language or profile is read; git-only stays by W-689IMT and ruling Q5
- factory node: fit -- the card carries `project differs:`, `free agent:` and the harness answer; the agent-led road ran
- VARIETY: fit -- no git, a torn baseline and a failing git each give a line or a question with a way on
- architecture: fit -- AR-4 and the gate invariant are named in 009e96d7; baseline.json has one writer and one reader

class completeness: surface = what git is told and what its answer means. Walked: environment, config, `.gitmodules`, attributes, index flags, ignore sources, nested trees, names, moved commits. For the question: count, repeat, words, `without`, stop, cut run.

## Findings

F1, blocks. CI run 50949296338 on ae495507: `go-crap ... tools/free/changes.go::exitChanges cyclomatic 17 > 15`; go-cover is the only red job (all-green follows it). Fix: move the baseline read (read, found, decode, Valid) into `readBaseline(s, rec) (changes.Base, bool)`. About +4 lines, no new logic.

F2, blocks. changes.go::list lets git's submodule settings decide. In a real repository:
- a new file written in submodule `sm`: Since gives `[]`, with default settings;
- `sm/a.txt` changed under `diff.ignoreSubmodules=all`: `[]`;
- a commit inside `sm` with `.gitmodules` `ignore = all`: `[]`.

Failure: a project keeps its tests in a submodule, the request adds a test file there, and nothing is shown. Fix: add `--ignore-submodules=none` to the diff call. With it all three gave `[sm=]`. Same surface: `diff.autoRefreshIndex=false` shows a file that was only touched; adding `-c diff.autoRefreshIndex=true` in `git()` gave `[]`. Two arguments, no logic. Add the three submodule rows to TestSinceTheBaseline, and to the git-child battery in forge/batteries.json: "a repository's .gitmodules or diff.ignoreSubmodules hides a submodule's change".

F3, blocks; the decision is the Lead's. changes.go::changes records only the first 20 paths, so keep covers 20.
- Attended: 65 generated files at one exit gave 4 questions, each with a stop, an answer and a restart. A pull or branch switch of 400 files gives 20. The dispatch's edge says one question per exit; the taken review item says "the next 20 at the next pass". Both cannot hold.
- Unattended: each stage carries 20 and writes "and 45 more, asked after these". Nobody is asked, and what remains after the last stage is never named.
- A stop prints the same "asked after these" (changesShown is shared).

Fix: `changes` holds every path left; the text shows 20 and " and %(n)s more, all listed in this question's file in the request's record"; one keep covers the list. `first` leaves changesShown. Guard: when the encoded map would pass maxRecord (the question could not be read back), use the existing cannot path with the reason "<n> files changed, too many to list". Adds about 3 lines of logic and removes about 3. Alternative: leave the code, correct the words, and accept N/20 questions.

F4, blocks. Mutant: in exitChanges `h == c.Hash` replaced by `h != "z"`, so a keep holds for any content. TestExitQuestionKeepAndUndo: `outcome: survived`. That test's comment says "a kept file changed again is asked again", but no line does it. Fix: after the keep, write new content to one kept file and expect it in the next question. About 3 test lines.

F5, not blocking, fix in this round. Both doors printed after the question say to pass "the person's words on stdin": data/assignments.yaml `part_ask_led` and ask.go::news (line 179). Probe: `keep` on stdin was "recorded; continue: factory free run", then the same question came back as number 2. Fix, words only, in both: "(the person's words on stdin; when the question names options, --option <name> instead)".

F6, not blocking, fix in this round; words only. Row changes_question:
- text, "Since this request began, this is what the factory found": does not say these are changes or that anyone may have made them. Write: "What changed in your repository since this request began, whoever changed it, outside the places you opened and outside the factory's folder (a folder listed here is a repository of its own; the factory cannot compare its files):"
- keep, "unless they change again": false for such a folder, whose keep holds while it stays unknown (plan review F6). Add "(a folder that is its own repository is not asked about again)".
- cannot, "and say what you found": her words do not pass; only keep or undo does. Drop it.
- nogit, "This project has no git that can be read": also printed when the baseline is too large, or a clean filter's command is missing. Write: "Nothing will be checked at the stage ends, because git gave no starting point (%(why)s)."
- more: see F3.

Her own untouched nested repository is asked about once per request (probe: `vend`); plan review F6 accepts this.

F7 (question 8), not blocking. After a stop I wrote src/hers-next-week.go; `free status` listed it under "changed since the request began ... keep or undo them yourself". True, but it reads as the request's work. Fix, words of the stop line only: "what differs now from when the request began, whoever changed it, outside the places you opened (nothing is undone for you):".

F8, not blocking, Linux only. A file name that is not UTF-8 is changed by JSON (`"caf\xe9.txt"` came back as `caf\ufffd.txt`), so no keep ever matches and every exit asks again; `without` or stop is the way out. Not run through the gate: Windows cannot make such a name. Fix: in list, when `!utf8.ValidString(diff+untracked)`, return the error "a file name is not UTF-8"; the cannot question and its keep then work. 3 lines, adds logic; or name it as a limit.

F9, not blocking. START.md's limits, written at the merge, must also name what the probes showed passing unseen: files git was told to ignore (including through `.git/info/exclude`), files marked assume-unchanged or skip-worktree, anything inside `.git`, her own unfinished file committed unchanged by the request, and later changes inside a submodule or nested repository she kept.

F10, not blocking. forge/mechanisms.json: a stage end makes three git calls, not four (list with a base: rev-parse, diff, ls-files). The opened row's detector sentence now ends in "and the exit check in factory/tools/free" with no verb.

## Question 6: size

Counted: 355 added Go lines (126 changes.go, 206 free/changes.go, 23 at the seams). What a person loses if a function goes:
- git, list, Take, Since, kept, exitChanges, openPlaces, changesShown, changes: the check and its question.
- hash: link targets (plan review F5); the rest is needed.
- Valid and takeBaseline's bound: a torn or oversized baseline would read as "nothing was dirty" or not at all.
- sayNoGit (12 lines): hearing at the start, not at the first stage's end, that nothing is checked. Card item 1.
- changeName: a file name with a newline could fake lines of the question.
- changesNote (16 lines): the list at a stop and a dead end. Ruling F13.
- the two "cannot" option texts: true words for that case. Ruling F2.

Cuts that lose nothing; none adds logic:
- C1, about 7 lines: in `changes`, everything after the question is written becomes `return r.asked(st, k)`. The carried question is already printed at the end with its paths and "not answered: nobody was asked" (askedText). On `resume --choice without` the debt row is never written, so today the two unattended ways differ. The card's row 6 asks for the row, so the Lead agrees first; the test then checks the end print. The `done` row's debt count drops by it.
- C2, 3 lines: in openPlaces drop the `unread`/`Unknown` branch. Read returns no rows with an error, and ask.go::banPart never stores an Unknown branch.
- C3, about 6 lines: one `linesRow(items, kind, n)` for changesRow and banRow.
- C4, about 12 test lines: TestValid leaves; TestBaselineTable has the null list and the flag-like commit. Move its missing-commit case there as one row.
- C5, about 2 lines: one commit-id pattern, exported from opened. Also use the existing `r.render` instead of a hand-made `maker` in `changes`.

After the cuts about 337 lines remain. Reaching 220 needs rulings withdrawn, not tidier code.

## Seam and class notes
- gate: the check follows giveBack and precedes the gate row, so left's count of debts "after the gate row" is unaffected.
- Cut run: with the `waiting` row removed, `run` wrote dead, stage_start, stage_session, waiting; still one question.
- Branch Unknown, detached HEAD: only the opened places are lost, so more is shown. Work root outside the project: refused by paths.WorkRel, and unreachable through Find.
- Universality scan: only four `default:` rows of record-schema.yaml, not from this diff. No ratchet row raised.

## Spot-checks
Real git 2.56, Take then Since:
- shown: case-only `git mv` (both names), submodule content change, new nested repository, commit on a new branch, name with a space, quote and Cyrillic, CRLF with autocrlf=false, mode in the index.
- error, so the cannot question: base commit gone, `.git` removed.
- nothing, rightly: touched only, CRLF with autocrlf=true, case-only rename outside git, commit on another branch and back.
- nothing, limits: see F9.
- Commands: fsmonitor (also a submodule's own), external diff, textconv, a diff driver and the post-index-change hook did not run; the clean filter did, which is the positive control.

## Trail
Read: h39.txt; card N3; rulings; plan review; both changes.go and their tests; the whole diff; ask.go 20-196, 330-660; run.go 275-440, 575-940; next.go 40-210; state.go 425-556, 630-680; free.go 140-200, 325-536; opened; paths; local/json.go.
Ran, outside the worktree: archive copy t-10790IMT-1 with TestProbe (27 worlds), TestProbeMany, TestProbeWithout, TestProbeWords, TestProbeNested, TestCut; TestProbe again with F2's two arguments. CI run 50949296338 read, not re-run.
Probe: `mutate_once.py --root` on a clean scratch clone, t-10790IMT-3, at ae495507. Control: `ok factory/tools/free 18.376s` (six exit-check patterns), `ok factory/tools/changes 6.877s`.
1. `h == c.Hash` to `h != "z"`, TestExitQuestionKeepAndUndo: `outcome: survived` (F4).
2. `o.Branch == branch` to `o.Branch != ""`, TestOpenedPlaceOfThisBranch: `outcome: killed` (`left [] <nil>`).

Status after both: empty.
Not run: symlink, FIFO, newline and non-UTF-8 names (Windows); a chmod of her own unfinished file (by reading, its hash is unchanged, so it is not shown).
