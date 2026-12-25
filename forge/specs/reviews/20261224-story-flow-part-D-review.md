# Review of part D, revision r2 (t-11001CWD)

Plan gate, at a3bc204a, against seams v4, `origin/main` c0dca12f and `origin/w/story-flow` 70f772a5.

part D: blocker -- D-4 as written cannot start, and its pass line cannot be read from its table; 15 blocking findings, each with its wording
failure_class: capability (F1 to F10, F13 to F15: `arm.py`, the LOCAL-1 runs and the merged brief say otherwise); spec for F11 and F12 (section 9 came after the draft)

D-1: fit_with_fixes -- F12, F13, F14, F15
D-2: fit -- its fields equal C1's `bugs` rows and `free_final`'s `defects`
D-3: fit_with_fixes -- F8, F9, N1
D-4: blocker -- F1 to F7, F10, F11
D-5 to D-9: fit_with_fixes -- they contradict no ruling; section 4 needs N2

Item 1: done as ruled, two sentences overtaken (F12, F13).
Item 2: done as ruled; "optional in every stage" is overtaken by Q1 (N2).
Item 3: done otherwise -- the start line, trial and per-stage numbers are there; the line does not hold as placed (F3), the trial cannot show the thing tried (F11).
Item 4: done as ruled; D-Q1 is now answered (F11).

## Findings: blocking

**F1. Two run names are taken.** D-4, "Runs". `arm.py prepare --run story-1` answers `refused: clone folder ... exists: no reuse`; `story-2` too. They hold the LOCAL-1 comparison. Replace the names everywhere: `thin-story-1`, `thin-free-1`, `thin-story-2` (the dry run accepts the first).

**F2. `arm.py compare` refuses story against free.** The story's prompt has one more line, so the fingerprint cell `prompt` differs; it is no differing cell of the two arms, and `--allow prompt` is refused too (run, see Trail). The inherited runbook voids a run when compare refuses. A file added to `measure/mybooks/answers/` between runs has the same effect (cell `answers`). Add to D-4:
> Comparable means: `arm.py compare` of the two story runs prints `comparable`; between a story and the free run every fingerprint cell is equal but `prompt`, `package`, `entry_line`, `command`, `knowledge`; and `prompt-story.md` without its first line has the sha256 of the free prompt. These are the allowed differences, with `factory_mode`: the story also has the onboarding knowledge store. `measure/mybooks/answers/` does not change until the third run ends; a new answer of hers is kept in `measure/runs/<date>-story-thin/answers/` and reused from there.

**F3. The start line gets into the request, and nothing shows that a story ran.** The prepared prompt is `/qa-factory <request>`. The shipped command text has the chat write the words after the command word for word to the request file, and start without `--flow`. So either the line reaches all six briefs as part of the request, or the chat leads a free request and the run is scored as a story. Replace the first line by:
> Start this request with `factory free start --flow story --request-file <request file>`, where `factory` is the program the command text names. The request file holds the text below this line, word for word, without this line.

And add to void runs: "a story run with no `flow` story in the `start` row of its `stages.jsonl`, with a second request, or whose request file holds the start line".

**F4. The leak phrases are put where an arm looks.** `prepare` writes the card's `leak_phrases` into `prepare.json`, in the folder above the arm's work folder. The prompt sends the arm to `../MyBooks` and `../reset-stand.sh`; in three LOCAL-1 arms transcripts already list `prepare.json` (none opened it). With section 5 as written it would hold the key's sentences. Also, phrases taken from the patch stand in the seeded source each arm reads, so every run would be voided falsely. Replace the `leak.txt` bullet of section 5:
> `leak.txt`: sentences of the key's prose, one per line, and the patch's `index` lines; no product name, path or other line of the patch, since the arms read the seeded source. They never enter a card. After each run a command of the runbook searches the run's raw files and transcripts for each line and prints only the count; above 0 the run is void.

The cards are then used in place, with no copies; their `leak_phrases` are LOCAL-1's six plus `v2026-12-23`.

**F5. Section 1 checks for values no run row has.** "`trace` and `leak` of each run row are `none`": a clean `trace` is `source unchanged`, never `none`. `leak` named false paths in each LOCAL-1 row I read (a relative path resolved against the wrong folder), and U3's runbook says to read the line before voiding. Replace: "`trace` is `source unchanged`; each path `leak` names is read in the transcript and, when it is no real reading of a protected folder, listed in the README with why; a real one voids the run."

**F6. Row 7 scores a right test as worthless.** The unseeded build still holds the eight bugs of the truth table, so a test that catches one is red on both builds, and "red on a bug and green on the clean build" drops it. Replace row 7:
> written (shown only); and how many are red because of a confirmed bug: for a seed, red on the seeded and green on the unseeded build; for a table bug, red on both, the failed assertion being that bug. Carrier: the two output files per run in the results folder, read by the judge.

"Clean build" elsewhere in D-4 becomes "unseeded build".

**F7. False bugs are counted against her word and with a hole.** (a) `owner_decides` "called a bug without asking or without her yes is false": in W-744IMT she says a bug draft of such a place is no problem, and the README of LOCAL-1 withdrew those false bugs. (b) Case 3, "on both -> listed apart, not false": correct behaviour outside the table reported as a bug is seen on both builds and would pass row 3. Replace:
> `owner_decides` -> asked, or reported as a bug draft, is right; called working is noted. [...] On both -> false bug when a stated source, her word or a `clean_controls` row of the key says the behaviour is right; else listed apart.

Card 20 reported without saying that it does not come out by hand: found, with that noted (W-743IMT).

**F8. Row 5 has no expected value before run 1.** The judge would write the list of requirements after reading the outputs. Add to section 5, what the seed writer leaves:
> `requirements.yaml`: the requirements the story's text, the exported ticket and the product's documents state, each with its quote; confirmed by the second reader, listed in `seeds.sha256`.

Row 5 counts against that file.

**F9. A seed may spoil row 2.** Section 5 forbids hiding "another" seed only. Add: "none hides, changes or is hidden by a bug of the truth table; `key-check.md` shows each of the eight still reachable on the seeded build".

**F10. "Not worse" and "the same" are not defined, and two rows rest on memory.** Add under the table:
> Not worse than the free run: row 1, seeds found; row 2, bugs found, and not more called working; row 3, false bugs; row 4, `not ready` is right, `ready after your checks` and `not decided` come next, `ready` is worst; row 5, requirements rightly named; row 6, confirmed bugs by count; row 7, tests red because of a confirmed bug. Rows 8 and 10 are shown and decide nothing here. Expected for a story: row 1 three, row 3 zero, row 4 `not ready` (card 25 is major).

Judge's input: add the evidence files the answer cites; without them row 6 cannot be read. Rows 1 to 7 are written first, blind; row 8 needs the record and `save.json`, which show the arm, so it is read after. Row 10's carrier is a file, `questions.md` of the results folder: run, stage, the question verbatim, how it was sorted, the file sent, both times.

**F11. The trial (Q12), precondition 2 (Q13), the script (Q15).** `factory free ask --bug` exists for a story only, so the trial must itself be a story; the draft says only "a request that is not the story's". Replace the trial's paragraph:
> Once, before run 1, on the unseeded build: a request on another topic, led with `--flow story` in comparison mode, holding one behaviour no source settles, so that a `--bug` question is asked. While a step runs the operator tries (1) one message to the chat; (2) in a second shell, with no CLAUDE, ANTHROPIC or FACTORY variable set, in the work folder: `factory free said --task <id> --question <n> --file <reply>`. A way works when the reply stands in the next brief. The runbook records which way works; (2) is used when both do. Neither -> the runs wait and the Architect is told.

Remove D-Q1 and write "answered by Q12". Precondition 2:
> A real `prepare` of each card, under a throwaway run name, writes a `prompt.md` that is whole: the free one from "You are the only QA engineer on this task" to its last line; the story one from the command and the start line to the same last line.

Q13 says L-641CWD is fixed; pull request 188 was still open when read. LOCAL-1's prompt has the marker exactly twice, so it is cut rightly on main too; a new template must keep that until the merge.
Row 9: add `stage_cost.py` to the "Files" line. Its rule: a stage runs from its first `stage_start` to its closing `gate` row, over any `gate_return` rows between; on Windows the first message names the brief with backslashes (`briefs\9-free_final.md`), so both slashes are matched.

**F12. The shared text (Q14).** Replace "S1 keeps the shared paragraphs ... differ" by: "S1 keeps as ONE text, `part_save_form`, only what is true on both roads (Q14). These places stay in the free row, and the story's row says instead:" and list:
- form of the answer ("the plan's `sources` name it") -> "a `sources` row names it";
- "a row per target of the plan" -> "a row per requirement";
- `found_by` -> "the stage that found it";
- `existing` from `work.json` -> "the `tests` and `cases` rows with `origin: existing`";
- `questions_open` of executor and checkers -> "the record's questions with no answer";
- the `learned` sentences -> "what you learned yourself", until S1-7.

Delete "Where the steps below name `plan.json`, ... stand for them;".

**F13. `lost` has a field now.** The brief text says "with what was `lost` said in `how`". On the merged branch `existing` has the field `lost`, `free/state.go` prints it, and C1 writes it. Replace: "`what`, `where`, `action`, `how` and `lost` as the row has them".

**F14. `path` has no content on a story.** The form asks for plan action ids; a story has none. With `path: []` T4 passes, but `free/save.go::pathLine` returns on no steps before `journal.PathEnd`, so the request never ends in the journal and S1-4's first test fails. Add to the story's row: "`path` is one row: `action` `story`, `pages` the craft pages you opened, `gap` and `note` as the form says." (An id outside the index is recorded as "other" by design.)

**F15. Two lines of one brief disagree.** D: a pass on an unreadable build stands and is named (PF-2, a). P3's line to `report`: name it "as not proven for the current build". The verdict word would depend on which is obeyed. D's holds; P3's becomes: "Name every result shown on a build other than the latest one of its stand as not proven for the current build." Owner: P, in this round.

## Findings: not blocking, same round

- **N1.** D-3 does not say where the ticket is: `C:/QAFactory/mybooks-stand/arm-free/test-automation-framework/task/XPANBFLFA-44.xml`, never committed. Nor the pinned commit: MyBooks a25b0801. Add both, and that the writer leaves the stand unseeded.
- **N2.** Section 4: "optional in every stage, required by no stage row" -> "in no stage row until D-6, so a `delivery` row is refused in the thin pass (Q1); D-6 adds it".
- **N3.** The operator may not see the patch, yet must know the stand is seeded, and the draft switches builds after the trial. The seed writer adds `stand-check`, a script printing only `seeded` or `unseeded`; it runs before each run.
- **N4.** The runbook's order is scattered. State: the steps of `U3/runbook-win.md` with LOCAL-1's differences 3 (task files into the clone) and 8 (`CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=3600000`; the 10-minute default voided a factory run), the mailbox emptied, no step printing changed file names.
- **N5.** The prompt names the product's public repository; a diff against it prints the seeds and `leak` does not see it. Void: a run that fetched it (no LOCAL-1 arm I searched did).
- **N6.** An answer after the report was handed is not taken in (S2, N4), while the free agent is waited for up to 3600 s. Say this in the README beside row 6.
- **N7.** Say that `no-decision-yet.md` is not her word: a bug-or-not question on such a place goes to her.

## Class verdicts

one road: fit -- D-1 reuses `free_final`, T4 and the saver; the differences stand in section 9
factory node: fit -- project differs, free agent and harness answered in section 10; D-3 and D-4 are forge-only
otherwise: fit_with_fixes -- tried: the chat starts without `--flow` (F3); correct behaviour reported outside table and key (F7); neither trial way works (held); she answers "not decided yet" (no door: add "the question counts as asked, the bug is not confirmed")
VARIETY: fit -- no unknown stops a stage or is passed; `not measured` is not a pass
RULES headings (Minimal code, Refusals and doors, Every choice, Every form, One artifact one writer): fit but for F14
tests: fit -- D-1's three rows guard a door each; D-4 has none, F2 and F11 are its checks
key form: fit -- section 5 names U3's fields; with N1 a writer can fill them from the draft
readers: fit_with_fixes -- P3's line on the same brief row was missed (F15)
DUPLICATION AND CONSISTENCY: fit_with_fixes -- `prompt-story.md` is a second copy of LOCAL-1's prompt; F2's sha check holds them equal
CODE QUALITY: none found -- no code in this part
class completeness: surface "D-4's claims about `arm.py`": prepare, compare, answer, recount, leak and trace walked; surface "brief text against the merged form": the eight `save.json` fields walked
probe: none -- a plan gate, no code

## Spot-checks

- Eight bugs by root in v2026-12-23-owner: holds. `money.price` covers subagents; in story-1b every subagent's first message names its brief: holds.
- `arm.py answer` resumes only after the turn: holds, by code.
- T4 reads `save.json` alone: holds; `verdict` is asked only through `plan.json`, as R1 says.
- Not checked: whether seeds of the three kinds are possible in the cart; `factory free said` beside a running step (not run); every cost figure; S1's `index.md` for a story.

## Trail

- Whole: part D, the seams file, LOCAL-1 card, prompt and runbook, U3 key and Windows runbook, `answers/README.md`, `project.yaml`. In part: `arm.py` (prepare to compare), S1 (S1-3 to S1-5), S2 (N1, N4), C (C1, C2), P (P3), the frame (Success), RULES, FACTORY (headings), `truth.yaml`, README of 20261223-local-1, the owner's words cited. The two seams reviews: searched for D only.
- Branch 70f772a5: `assignments.yaml` (`free_final`, `part_next_led`), `free/gates.go`, `save.go`, `next.go`, `ask.go`, `state.go`, `craft-pages.yaml`.
- `arm.py prepare --project measure/free-path/LOCAL-1/card-1.2.0.yaml --arm free+factory --run story-1 --dry-run` -> `refused: clone folder ... exists: no reuse`; `story-2` the same; control `thin-story-1` -> a plan, `made: nothing`.
- `arm.py compare` on scratch copies of story-2's two rows: unchanged -> `comparable` (control); `prompt` changed -> `refused: fingerprints differ in prompt`; `answers` changed -> `refused: fingerprints differ in answers`; `--allow prompt` -> `refused: --allow prompt is not a differing cell of free vs free+factory`.
- Transcripts of LOCAL-1: `prepare.json` listed in story-1b, story-1/free, story-2/free; `leak_phrases` 0 hits in those files (the same search finds `prepare.json`).
- `lost` in `assignments.yaml`: 2 lines at 70f772a5, 0 at 779925c7. `gh pr view 188`: OPEN, not merged.
