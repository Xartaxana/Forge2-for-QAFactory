# Plan gate: the story's critic (t-11114PEF, head 8c6b4c6a39)

Verdict: blocker (8 blocking fixes; failure_class: capability). The design stands: the step inside the gate ran on a prototype and lost no state. No fork is reopened, but LD-22 leaves a rule unmet that text can meet (F6).

## Findings

**F1. Three gate rows owe three rows in `forge/mechanisms.json` (blocks; spec sections 4 and 10).** Section 10 says "unchanged: counts the file". It is read row by row (`gate:G1` to `G5`, `T1` to `T5` stand there). Run on the prototype commit: `size_ratchet.py` prints `new: mechanism::gate:G3.C no complete row in forge/mechanisms.json: lacks protects, origin, cost, pays, detector, skip`, the same for G4.C and T4.C; CI goes red.
Fix: add the file to the owns, three rows with those six answers, and `python -B forge/tools/size_ratchet.py --base <base>` to the DoD.

**F2. Work rewritten after the critic is recorded as read (blocks; 4.4, `readingOf`; E4).** Only a `fix` row sets `owed`. Run: the report's critic breaks `save.json` and notes `independent`; the gate returns the report; its performer rewrites it; the gate row says `independent 0`, though nobody read the new file. That is the error 1.2 forbids.
Fix: a performer's row with `returned` sets `owed` too, and `rounds` keeps its value:
```go
case num(row, "fix") > 0 || row["returned"] == true:
	rd.rounds, rd.owed = max(rd.rounds, num(row, "fix")), true
```
Run with it: `report+critic1 <gate_return> report+returned report+critic1 [GATE independent 0]`; the other walks are the same. A critic that breaks the file at each reading is bounded only by the step ceiling; say so in E4. The sibling, an answer turn that rewrites the report after the list, is accepted and named in E8.

**F3. The critic is told to repair (blocks; 4.5, 5.5).** `part_travels` goes to "every story stage, performer or critic" and says "Put right what is yours to put right in this step". The rendered round 2 brief holds that beside "You change nothing", and names the same id in `critic_again`.
Fix: `part_travels` goes to performers alone. The critic loses nothing: `findings` is in its commands, and 5.4 says what to do with an earlier finding.

**F4. The tests critic cannot obey both texts (blocks; 5.2, 5.4).** 5.4 forbids changing any "file of the project"; 5.2 orders a probe in place. 5.2 orders "invert the check" and then "Never change ... the matcher"; an inversion changes it. (N9 carries the second one already.)
Fix, 5.2, from "Break the test, never the product" to "and never a product file.":
> Riskiest first; a test you did not get to goes into your note. Break the test, never a product file, in this order: put the value a broken product would give in place of the product's answer; for a test on a double, change the double's answer; in these two the expected value, the matcher and the message stay as written; with neither, invert the check and say why.

and "Write one row per test:" becomes "Write one row per test you took:".
Fix, 5.4, the first three sentences of "What you leave":
> You leave `findings` rows and change nothing else: no row of another, no file of the project, the story or the product, but for a probe your task names, whose bytes you put back. You ask nobody.

**F5. The form offers what the writer refuses (blocks; 4.1, 4.2).** `SectionForm` prints a known list with "or your own word". Rendered critic brief: `- mark: text, open, fixed, travels, note, or your own word`, under a line that says the marks are these four; `MayWrite` refuses the fifth.
Fix: in `SectionForm`, for a field whose writer is `critic`, print the known words as `, one of: ...`. Correct the comment on `Field.Known` ("never compared").

**F6. The person's word on the critic has no road (blocks; F4, LD-22; factory/RULES.md, "Every form of the factory is a default").** "No second reader here" is followed by no step, and the free agent would follow it. A key is not needed: the critic already reads the request and the project knowledge.
Fix, a line in 5.4 after "Always leave one ...":
> - Where the person's words, in the request or in what this project already knows, want no second reader: read nothing, leave one `note` that quotes them, with no `method`, and end. Where they want no repair, or fewer rounds of it, mark `travels` what they do not want sent back.

It costs one short launch and no code; the word becomes `not_independent`, which F8 words rightly. The key with N10 stays as LD-22 has it. The decision is the Lead's.

**F7. Two rules for independence (blocks; 1.2 against the `otherwise:` table).** The table reads "a `method` that is not `independent`" as not independent. The tests critic writes `note` rows with `method` `value` or `double`, one per good probe, so by that rule every tests critic is `not_independent`; by 1.2 it is not.
Fix, the table's row: "kept; the word is `independent` when a marked row of this reading has the `method` `independent` and none has `not_independent`; any other method word counts for neither". T3 gets a probe row beside the note.

**F8. The report would name a wrong reader (fix; not blocking; 5.7).** `not_independent` is also what code says when a critic forgot the word, so "the one who led the work" can be false. And the texts spec now has its own sentence (B2-5, "Say in one line what of this work nobody but its maker has checked ..."); adding 5.7 beside it gives two orders for one line.
Fix: replace B2-5's sentence with
> The `critic` of each `exits` row says who read that stage's work: `independent`, a second reader; `not_independent`, nobody shown to be apart from its making; `silent` or `none`, nobody. Say in one line, in the story's words, what of this work nobody but its maker has checked: all of it, when no row says `independent`. A finding of a second reader still open stands among what is not proven, with its ground.

The cost spec's sentence on checks with no result stands apart from it and joins.

**F9. A later reading has no word for two outcomes (fix; not blocking; 5.5).** 5.6 lets the performer answer "you are wrong" or "I cannot"; `critic_again` allows only `fixed` or `open`. A finding this stage cannot settle then burns the second round. Also, once the performer revised the row a finding names, a revise with the old `about` is refused with only `about: expected about` (run).
Fix, the sentence "Revise each of these findings ...":
> Revise each of these findings, its `about` the row that is live now: `fixed` when it is settled, or when the performer's answer shows it was no defect (`text` says which); `travels` when that answer shows this stage cannot put it right; else `open` again with what is still wrong.

**F10. A finding can vanish through the performer (blocks; 4.3, 1.2).** A draft may carry `from`. Run: a finding with `from: [CHK-1]`; the performer revises CHK-1; the cascade stales the finding, and it is no longer open or named. No brief asks for `from`, but nothing refuses it.
Fix: the critic's third refusal also fires on a draft with a nonempty `from`.

**F11. 5.1 does not know the stand (fix; not blocking; join with the cost spec).** LD-8 left a split stand to text alone; the plan critic is the one reader who could see it.
Fix, the sentence "Checks that share an account or data ...":
> Checks of one stand, and checks that share an account or data, belong in one group, unless the person or project knowledge asks for several launches there; a check that needs no stand fits any group.

**F12. A pin and a ratchet the plan does not name (fix; not blocking; 4.4, 4.6).** `pages_check_test.go:346` requires `len(rules) == 10` and `OnboardForm` last: seen red. Written as 4.4 says, `gate` reaches cognitive complexity 19 and `gateHanded` 16, over the limit of 15 of `forge/budgets.json`; my `readingOf` 25, `criticStep` 16 cyclomatic. Plan the split: a helper around `criticStep` that also returns the gate row, and `readingOf` cut into rows, word and open findings.

**F13. A cut fix performer is not named (fix; not blocking; section 3).** `handCut` asks `stepWorked`, which is true for any earlier row of the stage (and for `save.json`), so a cut fix is never handed again: the critic reads half a repair and the round is spent. Safe direction, but section 3 speaks only of the critic's cut. Add the row to its table.

**F14. The price of a read is not supported (fix; not blocking; 5.4, section 7).** "answer those" sends the plan critic through 12 pages, 181 kB, and 5.2 runs each automated test at least twice; 225 s was the part file's figure for a read without that. After the cost spec one stand may also take two `tests` launches, so two reads.
Fix, the sentence under "The pages the work was done by":
> Each ends with "How checked" and with what a critic reads for. Open the pages the riskiest work rests on and read by those lines; name in your note the pages you did not open.

Section 7 says that the `tests` read grows with the tests and is measured by the third pass.

**F15. Format (fix; not blocking).** In 4.4 the bullet on `story_rows.go::exit` is glued to the end of the bullet on `door`.

## Size: 220 lines
My prototype has 138 nonblank lines in `story_critic.go` and 59 added elsewhere, without `MayWrite`, `StepOf`, `ask`, status and the cell checks (about 55, estimate). So 220 is low by about 30. What can go without losing an edge:
- `judged`: `Reads` becomes `["*"]`, which prints every section that has rows; the merge loop goes (6 lines), and a finding on an earlier stage's row is easier;
- `MayWrite`: the critic's three refusals become one, "a critic changes nothing: write findings rows with no `from` and a mark of <list>; a word of your own goes into text; revise only a row that has a mark" (about 10 lines, F10 included);
- F3 needs one condition and removes one text from a brief; F6 adds no code.
Nothing else is idle: the `ask` refusal, the `door` test and the status line each hold an edge.

## Verdict lines
the step inside the gate (LD-18): fit_with_fixes -- run: clean, open at round 1, silent, file broken; F2
direction of error (1.2): blocker -- F2, F7, F10
retry, ceiling, wait roads: fit -- by reading: the dead end's gate row closes the window; `pastCeilings` leads back to the gate; a list's answer turn leaves `owed` false
cut road: fit_with_fixes -- F13
fix round at `tests` and at `report`: fit -- by reading; the group's name and number repeat, `groupsOf` adds none
MayWrite: blocker -- F10; a performer's answer row (`about` the finding) is accepted
story in flight (E7): fit -- an absent field reads `none`; the window starts at the first critic
one cell removes a critic: fit -- `criticStep` returns at once
text 5.1: fit_with_fixes -- F11
text 5.2: blocker -- F4
text 5.3: fit -- can be followed
text 5.4: blocker -- F4, F5, F6, F14
text 5.5: blocker -- F3, F9
text 5.6: fit -- can be followed
text 5.7: fit_with_fixes -- F8
F1 / LD-19 (2 rounds): fit -- a datum per row, as FACTORY.md section 11
F2 / LD-20 (debt line): fit -- seen in the end print
F3 / LD-21 (broken test file): fit -- gap named in E4
F4 / LD-22 (person's word): blocker -- F6
F5 / LD-23 (all three on): fit -- cells only
CI gates and pins: blocker -- F1, F12
tests (Q5): fit_with_fixes -- F7 and F2 each need a case; volume: branch adds 4807 test and 4984 code lines, the plan about 180 (estimate) and 250, so the table fits
readers (section 10): fit_with_fixes -- F1; `pages_check_test.go` missing; base 21c8247a
fit to the brief (Q1, Q2): fit_with_fixes -- all nine items answered; F2, F7
seams (Q3): fit -- additive; LD-4 order holds
no second implementation (Q6): fit -- none found: one brief maker, one gate, `Family`, `linesRow` and debts reused
code quality (Q7): fit_with_fixes -- F12
ratchets (Q9): fit_with_fixes -- gate_rules 10 to 13 of 50, mechanism items +3 (F1)
judgment in code (Q11): fit -- code reads marks; the critic judges
architecture (Q10): fit -- the `exits` fields get their producer
VARIETY: fit -- no unknown mark or method stops a stage
one road (Q12): fit -- no language or project name; `st.Story == nil` never enters
factory node: blocker -- `project differs:` answered but its road missing (F6); `free agent:` and harness answers hold
W-834CWD: fit -- every text sends the reader to the record; it is not in this branch, cited by id

class completeness: walked who writes after a reading (fix, return, answer turn, cut), who may end a finding (revise, stale, cascade), and the free sibling: `free_check` and `part_checkers` untouched. Other writers of `findings`: none by a tool. Other readers of `stage_start` and `gate`: dashboard windows, `groupsOf`, `groupNames` take the new rows.

otherwise: mark -- a fifth word: refused, F5; method -- a probe's word: F7; outcome of a finding -- no defect after all: F9; the person's wish -- none wanted: F6; critic silent -- run, named; no subagent -- `part_next_led`; file broken -- F2; a stage with no critic row -- package defect.

replacement texts: F4, F6, F8, F9, F11, F14 and the merged refusal re-read in place, not rendered; F2's code run on five walks (clean, open, silent, broken file, silent after a fix); not re-read: none.

## Trail
Read whole: the critic spec, brief, decisions; `run.go`, `next.go`, `story*.go`, `lead.go`, `record/edit.go`, `record_cli.go`, `due.go`, `schema.go`, `stages.yaml`, `gate-rules.yaml`; in part: `ask.go`, `state.go`, `ceiling.go`, `record/fields.go`, `history.go`, `rows.go`, the S2-later file, `RULES.md`, the cost and texts specs, assignments. Not opened: the frame spec, `FACTORY.md`, the readers file.
Run in a scratch clone with a prototype of 4.1, 4.2, 4.4, 4.5 and the texts, without `MayWrite`. The clone's HEAD was 1d61643c: against 8c6b4c6a39 it differs only in documents and the journal.
- Throwaway walks: `plan+critic1 plan+fix1 plan+critic2 plan+fix2 plan+critic3 [GATE independent 2]`, then `tests`; silent: `plan+critic1 plan+critic1+cut [GATE silent 0]`; all five ended `done`.
- `size_ratchet.py --base HEAD~1`: three new mechanism lines (F1). `golangci-lint`, gocyclo and gocognit at 15 (F12).
- `go test` of `free`, `rows`, `pages_check`, `exit_check`, `record`: red in the story tests, `TestGateRules`, `TestRedsSeesBothGroups`, and the `SectionForm` call of `schema_test.go`; the spec names all but `TestGateRules`. `TestStageOffTheRoute` red only from my reformatting of `stages.yaml`.

probe: none -- plan gate, no new behaviour in the tree
