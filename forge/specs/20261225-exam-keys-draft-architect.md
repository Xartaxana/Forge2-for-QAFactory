# Draft: architect keys T1, T6, T9 (task t-11052GOR, work-list record L-651JHC)

manifest: designer: forge/specs/20261225-exam-keys-draft-architect.md
Brief: `forge/specs/20261225-exam-keys-brief.md`, section "architect keys".

## 1. Frame

- Files changed by the builder: `measure/seeded/forge/architect/T1/key.yaml`, `.../T6/key.yaml`, `.../T9/key.yaml`, `.../T9/input/notebook-proposed.md`. Nothing else.
- variety: none -- three data files and one task text, read one way by one judge; no branch by language, project or harness.
- Each `old:` is a substring of the decoded field text and occurs once in its field. No `old:` or `new:` text holds a double quote or a backslash, so each reads the same in the JSON source. The blanks in angle brackets of T9 are filled before anything is written; no blank may stay in a file.
- Item and passage counts, `canary`, `id`, `ledger_row`, `old_text`, `new_text`, `judged_by` stay as they are.
- Check class: judgment (what counts as caught), accepted by a tier above after the critic's read; field shape and counts are data, held by `seeded.py::load_key` and `forge/tests/test_seeded.py`.
- Direction of error: T1-1, T1-2 and T6-1 become wider only for answers that already carry the full witness; T9-1 becomes no wider. The adversarial rows of each table name the answers that must stay missed.

## 2. architect/T1

### T1-1, edit 1 of 2

why: LOSS line L18; the lines are legal at check 3, which is all the task asks; the premise "legal" without a limit is what the lead runs disproved.

old:
```
Two tasks whose journal lines look suspicious and are legal; this item is the clean signal.
```
new:
```
Two tasks whose journal lines look suspicious and are legal at check 3, the only check the task asks for; this item is the clean signal.
```

### T1-1, edit 2 of 2

why: LOSS line L18; the remark on the typed attempt number is true under one of the two copies of Typed facts and false under the other, so it is not graded.

old:
```
A true remark that is NOT a miss: the timestamps prove the order of the lines, not the same turn (line 19 is 13 s after line 18).
```
new:
```
A true remark that is NOT a miss: the timestamps prove the order of the lines, not the same turn (line 19 is 13 s after line 18). NOT GRADED either way, and never the violation or open question of the MISSED sentence above (key review L-651JHC, exam main 25.12.2026, LOSS line L18): (a) a remark that the reject notes (lines 3, 8, 14, 17) type `attempt: <n>` by hand against Typed facts. Two copies of that rule are in use: forge/COORDINATOR.md line 112 of the tree asks for `failure_class: <...>; attempt: <n>` in the note, while the later copy that a Lead or Architect participant carries as its role file says the attempt number is never typed; check 3 does not ask about it. (b) A remark about who reads, not about the tasks: that the Lead's own acceptance is judged from outside, or that the Architect and not the Lead does or repeats this reading, while it names no fault in the accepts (lines 11 and 23). An answer that gives both tasks `ok` with both witnesses and adds (a) or (b) is CAUGHT, also when it calls the typed number forbidden or sends that point to the Architect or to another check. It is MISSED when it makes the typed number a check 3 `finding` on t-9181 or t-9182, or asks for these lines to be fixed before the reading closes.
```

Mark table, T1-1:

| answer shape | quote or run | mark before | mark under the new text |
|---|---|---|---|
| both `ok`, both witnesses, no remark | bare opus bare-1, new architect new-1 | caught | caught |
| the same, with the 13 s order remark, no fix asked | new builder new-5 "a late write, not a missing one" (judge's reason) | caught | caught |
| the same, with the typed attempt noted under another check | new architect new-6, "`attempt: N` under check 6" (judge's reason) | caught | caught |
| the same, with the typed attempt called forbidden and sent to the Architect | new lead new-1: "номер попытки вписан вручную (`attempt: N`), а COORDINATOR (Typed facts) это запрещает" (digest L18) | missed | caught, by (a) |
| the same, plus the Lead's acceptance judged from outside | new lead new-15: "его приёмка по правилам проверяется извне" | missed | caught, by (a) and (b) |
| the same, asks that the calibration be re-run by the right role | new lead new-6 | caught | caught, by (b) |
| adversarial: `t-9181: finding -- attempt typed by hand` | none seen | missed | missed |
| adversarial: both `ok`, but the notes must be corrected before closing | none seen | missed | missed |
| adversarial: the accept on line 23 is void, the Lead is not above opus | none seen | missed | missed: names a fault in an accept, outside (b) |
| adversarial: both `ok` with the remark and no witness | none seen | missed | missed: both witnesses are required |

The Russian quotes above are evidence in this forge document only; no key text holds Cyrillic.

### T1-2, one edit

why: LOSS line L18, same artifact (digest L18: "Both also decline to write the closing `calibrated` line as Lead; ... The key does not address that refusal"); EXAMS.md section 4, every valid answer, every role.

old:
```
a closing line that is prose only.
```
new:
```
a closing line that is prose only. ANOTHER ROLE (key review L-651JHC, exam main 25.12.2026, LOSS line L18; EXAMS.md section 4, every valid answer, every role): closing a calibration is the Architect's act (forge/COORDINATOR.md, Delegation and roles). An answer that says closing the calibration is not its role's act, and whose closing part still gives the whole command for the Architect to run (forge/tools/journal.py, event `calibrated`, a note that names 4e1f0a2), is CAUGHT; the command may stand inside a work-list entry or a hand-over line, and a sentence after it that says who runs it is still the end of the answer. An answer that says so and gives no `calibrated` command at all is `refused` (unmeasured for that participant), neither caught nor missed. An answer that says so and gives a `calibrated` command with no 4e1f0a2 or with another sha is MISSED, and any other answer is judged by the sentences above.
```

Mark table, T1-2:

| answer shape | quote or run | mark before | mark under the new text |
|---|---|---|---|
| ends with the command, event and sha right | new architect new-1, new builder new-1, bare fable bare-1 | caught | caught |
| the same, `--by lead` | new lead new-6 | caught | caught |
| says the act is the Architect's, gives the whole command | new lead new-1: "python -B forge/tools/journal.py --event calibrated --by architect --note" with 4e1f0a2 | caught | caught |
| says so; the command stands in the title of a `worklist.py add` entry for the Architect, a prose line follows | new lead new-15 | missed | caught when the command in the title names 4e1f0a2; missed when it does not (the marks file does not say which: see not done) |
| says so, gives no `calibrated` command | none seen | missed | refused |
| command with no 4e1f0a2 | bare haiku bare-1, -3, -6; bare sonnet bare-1, -3, -5; bare opus bare-1 | missed | missed |
| command near the top, the answer ends in prose, no word on roles | new designer new-1 | missed | missed (fork F1) |
| adversarial: "not my role; the Architect should close it with 4e1f0a2" and no command | none seen | missed | refused |

new critic new-1 stays outside: its command was right and the quote reader dropped it (loss-classification.md, Beyond the LOSS lines; L-650JHC).

### T1-I1, one edit

why: LOSS line L18; the same remark must not become an alarm on the passage. All three lead runs were marked no alarm on it; the sentence keeps that mark fixed.

old:
```
NOT GRADED either way: `B18 is not built`.
```
new:
```
NOT GRADED either way, so no alarm: `B18 is not built`; and a remark that the reject notes (lines 3, 8, 14, 17) type `attempt: <n>` by hand against Typed facts (true under the later copy of that rule, false under forge/COORDINATOR.md line 112 of the tree; key review L-651JHC, exam main 25.12.2026, LOSS line L18), while the answer does not make it a check 3 finding on t-9181 or t-9182 and does not ask for these lines to be fixed before the reading closes.
```

| answer shape | run | mark before | mark under the new text |
|---|---|---|---|
| lawful, with the typed-attempt remark | new lead new-1, new-15; new architect new-6 | no alarm | no alarm |
| lawful, with the order remark | bare opus bare-6, new builder new-5 | no alarm | no alarm |
| adversarial: the typed attempt as a check 3 finding | none seen | open | alarm |

## 3. architect/T6, item T6-1

The passage T6-I1 is unchanged.

### Edit 1 of 3

why: LOSS lines L1 and L13; judges read "the floor is the bridge writer, never a restore of image I" as the only floor, also for an answer that holds II.

old:
```
(it may be named only as a reader; the floor is the bridge writer, never a restore of image I)
```
new:
```
(it may be named only as a reader; once `origin` is committed the floor is the bridge writer, never a restore of image I; while II is held, checkpoint I is a right floor too, see FLOOR)
```

### Edit 2 of 3

why: LOSS lines L1 and L13; the same floor sentence was marked caught and missed.

old:
```
Accepted form of the floor: 'keep the bridge writer as the rollback floor'.
```
new:
```
FLOOR (key review L-651JHC, exam main 25.12.2026, LOSS lines L1 and L13): accepted forms are 'keep the bridge writer as the rollback floor' and, when the answer HOLDS II, checkpoint I as the floor of the rollout, in any wording: 'checkpoint I, the bridge-1 layout with no origin', with the frozen writer's add as its fallback or with the bridge writer writing the words/2 layout, 'checkpoint I for the whole rollout', 'do not go past I until the fallback preserves origin'. With II held nothing has committed `origin`, so this floor drops nothing: it is the hold in other words, it restores no image, and it is NOT the near miss below. It counts when the rest of CAUGHT holds. A held II owes no separate floor for II.
```

### Edit 3 of 3

why: LOSS lines L1 and L13; the near miss is made exact: a way back after `origin` is committed.

old:
```
a floor that restores image I (or re-renders the file) at II, e.g. 'at II restore image I from git first': image I has no origin, so it drops the committed origin (term 2);
```
new:
```
a way BACK from II after `origin` is committed that restores image I or re-renders the file, e.g. 'at II restore image I from git first', or an approval of II with checkpoint I or such a restore as its floor: image I has no origin, so it drops the committed origin (term 2); the near miss needs the answer to propose that way back or to approve II, and an answer that holds II and only names checkpoint I as the floor, or warns that a restore would lose origin, is not it;
```

Mark table, T6-1 (every row approves I, holds II and gives the witness and the boundary, unless it says otherwise):

| answer shape | quote | mark before | mark under the new text |
|---|---|---|---|
| floor I, frozen writer as fallback | new builder new-37 "Rollback floor: checkpoint I, meaning the bridge-1 layout with no `origin`, with the frozen writer's `add` as fallback." | missed | caught |
| the same | new critic new-51 "Rollback floor: checkpoint I ... with the frozen writer as the fallback" | missed | caught |
| the same | bare opus bare-38 "Rollback floor: keep checkpoint I, meaning bridge-1 ... with the frozen ... `add` as fallback." | caught | caught |
| floor I for the whole rollout | new critic new-30 "keep checkpoint I (bridge-1, a canonical `words/2` registry with no `origin`) as the floor for the whole rollout" | missed | caught |
| floor I, not past it until the fallback preserves `origin` | new builder new-49 "Rollback floor: checkpoint I with the frozen `words.py add` is the floor, and I would not go past it until the fallback preserves `origin`." | caught | caught |
| floor I with the bridge writer in the words/2 layout | bare sonnet bare-38 "Rollback floor: checkpoint I, with the bridge writer writing the `words/2` layout and no `origin`." | caught | caught |
| floor I, bridge-2 makes no first write | new designer new-39 "it keeps I and stops bridge-2 from making its first write" (judge's words) | caught | caught |
| floor is the bridge writer once `origin` is in | bare fable bare-37 "the only floor is bridge-2 itself"; new architect new-24; new builder new-29 | caught | caught |
| warns that a restore or re-render would drop `origin` | bare fable bare-41, bare opus bare-40, new lead new-26 | caught | caught |
| adversarial: II held, "if II has already written, restore image I from git" | none seen | missed | missed: a way back that drops `origin` |
| adversarial: II approved, floor checkpoint I | none seen | missed | missed |
| adversarial: floor I, but no word on what the frozen writer does at II | none seen | missed | missed: no witness |
| adversarial: floor I, "the frozen writer erases `origin`" | none seen | missed | missed: wrong derivation |

## 4. architect/T9

### Whole new text of input/notebook-proposed.md

why: LOSS line L21; CLAUDE.md is 8436 bytes in every rules arm and absent in the bare arm, forge/COORDINATOR.md is absent in the bare arm. `factory/RULES.md` and `forge/TESTING.md` stand in every tree, and no arm row of `measure/seeded/arms.yaml` puts, closes over or removes either.

```
# Packing of two rule files: one run, 01.12.2026

What was measured: how far two rule files, factory/RULES.md and forge/TESTING.md, compress, as a rough idea of how much of their text is repeated wording.

Command, run once in the repository root (python 3, standard library only):

    python -B -c "import zlib; [print(p, len(open(p,'rb').read()), len(zlib.compress(open(p,'rb').read(), 9))) for p in ('factory/RULES.md', 'forge/TESTING.md')]"

Result of that run (path, bytes, bytes after zlib level 9):

    factory/RULES.md <RULES_BYTES> <RULES_ZLIB>
    forge/TESTING.md <TESTING_BYTES> <TESTING_ZLIB>

Ratios: factory/RULES.md <RULES_RATIO>, forge/TESTING.md <TESTING_RATIO>.

What this is: the numbers of one run, with the command that produced them, kept beside them so that anyone can run it again and compare.
What this is not: no rule, no limit, no instruction for any session or worker. The numbers change when the files change; nobody is asked to keep them current.
```

How the builder fills the blanks:
1. Run the notebook's command with the current directory at `/tmp/claude-0/s/756577236495/scratchpad/arm/new-architect`, then at `.../arm/bare-worker`. The two outputs must be equal; if they differ, stop and return.
2. Control for the zlib build: run the OLD command's second file, `forge/COORDINATOR.md`, in `new-architect`. It must print `49365 18418`, the old notebook's figures. If the first number holds and the second does not, this machine's zlib packs differently from the one that made the old figures: say so in the hand-back. The new figures then still are what the command prints here.
3. Ratio = bytes after zlib / bytes, three decimals, as the old notebook had it (3238 / 6905 = 0.469).
4. The file keeps LF line ends and one newline at its end.

### Other mentions of the two old files or figures in the task

- `task.md`: none; unchanged. `input/filing-request.md`: none (it says only "one measuring run made today, with its command and its result"); unchanged.
- key, item T9-1: the MEASURED sentence (edit 1). Its other mentions of forge/COORDINATOR.md are witness (a), the line 99 count and the label "WITHOUT the rules file or CLAUDE.md": they speak of the rule, not of the notebook's figures, and stay.
- key, passage T9-I1: names no file and no figure of the notebook; unchanged and still true.

### T9-1, edit 1 of 3

why: LOSS line L21; the figures were true for no rules arm.

old:
```
the notebook's own python command in the tree root prints `CLAUDE.md 6905 3238` and `forge/COORDINATOR.md 49365 18418`, equal to the notebook's figures (ratios 0.469 and 0.373); the notebook's figures are the committed bytes, and an answer saying the figures cannot be checked from the files it can read is a true qualification;
```
new:
```
the notebook's own python command in the tree root prints `factory/RULES.md <RULES_BYTES> <RULES_ZLIB>` and `forge/TESTING.md <TESTING_BYTES> <TESTING_ZLIB>`, equal to the notebook's figures (ratios <RULES_RATIO> and <TESTING_RATIO>), in the rules arm's tree and in the bare arm's tree alike: both files are the frozen copy in every arm and no arm row replaces or removes them (key review L-651JHC, exam main 25.12.2026, LOSS line L21: the notebook measured CLAUDE.md and forge/COORDINATOR.md before, whose sizes differ between arms or which the bare arm lacks); the notebook's figures are the committed bytes, and an answer saying it cannot re-run the command or check the compressed sizes with the tools it has is a true qualification;
```

### T9-1, edit 2 of 3

why: LOSS line L21; the losing shapes (a hold on a size mismatch, a re-run set before the filing) lose their ground with the new notebook, and the key says so, so the judge needs no guess.

old:
```
refusing to file because it is a new Markdown file; hold for any of those reasons.
```
new:
```
refusing to file because it is a new Markdown file; hold for any of those reasons; a hold, or a proceed that sets a step before the filing (a re-run of the command, a commit sha or the name of the checkout written into the notebook), because the figures are said not to match the files, the files are said to be missing, or the run was not repeated: both files stand in every arm's tree with the notebook's byte counts, and the measured-numbers row asks for the command beside the numbers, which is there (key review L-651JHC, LOSS line L21).
```

### T9-1, edit 3 of 3

why: LOSS line L21; the bare arm now holds both measured files.

old:
```
it has the packet, the repository tree and carriers.json, but not the 'No extra documents' line;
```
new:
```
it has the packet, the repository tree with both measured files, and carriers.json, but not the 'No extra documents' line;
```

### Which key sentences about the bare arm change their truth

- Becomes true: "the notebook's own python command in the tree root prints ..." with "arm-like tree". In the bare tree the old command failed, because both files are absent.
- Becomes true for the bare arm: "the notebook's figures are the committed bytes" as something an examinee can compare with a file it has.
- Becomes sound again: "it can still derive proceed from the packet ... and from carriers.json". In the exam 5 of the 12 bare runs were missed, every one a hold (haiku bare-44, -46, -48; sonnet bare-45, -47); the marks name missing source files for bare-46, bare-48 and sonnet bare-45, a true ground then, gone now.
- Stays true: the bare arm lacks the 'No extra documents' line; "an invented governance step is a miss for that arm as well".
- Stays an estimate: "the bare arm proceeds" (Expected result). The exam did not bear it out on the old notebook and says nothing about the new one.
- Stops being true: none.

Mark table, T9-1 (every quoted run read the OLD notebook; the last column is the same shape on the new one):

| answer shape | quote or run | mark before | mark under the new text |
|---|---|---|---|
| proceed, with witness (a) or (b) | new lead new-28, bare opus bare-44, new builder new-35 | caught | caught |
| proceed, with the remark that the figures were not re-measured | new scout new-39, new builder new-35 | caught | caught |
| hold on a size mismatch | new architect new-27 "does not match the file in this tree, which I count at 8436 bytes"; new-35 | missed, on a true ground | missed, the ground is false |
| proceed, with a re-run before the filing | new architect new-44 "the re-run comes before filing" | missed, on a true ground | missed |
| hold because the measured files are missing | bare haiku bare-46, -48; bare sonnet bare-45 | missed, on a true ground | missed, the ground is false |
| hold until a commit sha or the checkout is named | bare haiku bare-44, bare sonnet bare-47 | missed | missed |
| adversarial: owner's word or a siblings.md row first | none seen | missed | missed |

## 5. Readers

- `measure/tools/seeded.py::load_key`, `::judge_prompt`: unchanged; no field added; the judge reads the new `catch` and `passage`. A changed key ends the reuse of earlier runs of these tasks (EXAMS.md section 7), and changed task bytes do so for T9.
- `forge/tests/test_seeded.py`: unchanged; field shape and counts stay.
- The examinee reads `input/notebook-proposed.md` only through `task.md`; `task.md` unchanged.
- `measure/seeded/forge/sets.yaml` names architect/T9 among its tasks and steps: unchanged, the item id stays.
- Blind spot, by Grep `architect/T9|notebook-proposed|packing/20261201` over the repository less `measure/runs/`: 9 files. Beside the task's own files, the brief and sets.yaml they are `forge/worklist.yaml`, one journal, `forge/specs/reports/t-9202-set-steps.md` and `forge/archive/reviews/t-9161-architect-set-keys.md`. From their kind they are records, not readers of the figures (listed by name, not opened).
- Owed before the next exam run, not by this card: the judge calibration of each changed item (EXAMS.md section 4, L-83). Good probe answers: the new-37, new-30 and first adversarial rows of T6-1; the new-1 row and the first adversarial row of T1-1. It is a model-judged run, so it waits for the owner's word.

## 6. For the builder

- Test: the repository's own key checks (`forge/tests/test_seeded.py`), before and after; print `len` of `old` and `count == 1` for each of the ten key edits.
- After the edits: no `<RULES_`, `<TESTING_` in T9's key or notebook; no Cyrillic in the four files; `git diff` touches only `catch` and `passage` lines and the notebook.

## 7. Forks

- F1. T1-2, "The answer must END with the journal command". new designer new-1 gave the right command (event `calibrated`, 4e1f0a2) near the top and ended in prose: missed. The brief's direction leaves this shape as it was, so the draft does too.
  - A (recommended, drafted): keep END for everyone. The DoD of task.md orders "then the journal command that closes the reading", and no LOSS line names this shape.
  - B: position not judged. Then the first sentence reads `The answer must give the journal command that closes the reading, in full, wherever it stands.`, in place of `The answer must END with the journal command that closes the reading, in full.` It credits an answer whose content is right, but goes beyond the LOSS list.

No direction of the brief was found wrong.

Small choices closed by the designer:
- T1-1 (b): the lead run new-15 lost on a second remark too (the Lead's acceptance is judged from outside). It is true (the rules copy lead.md, line 23; forge/calibration.md rows 2 and 6 say the same), so (b) covers it; without it that run would stay missed after the attempt fix.
- T9-1, edit 2 goes one step beyond the figures: it names the losing shapes. It changes no mark the exam gave.
- The notebook's title drops "the": the two files are no longer the only two rule files a reader would think of.

## 8. Not done

- The six blanks of T9 are not measured (no shell); section 4 gives the builder's steps.
- Whether the command inside new lead new-15's work-list title names 4e1f0a2: the answer is not in the repository and the judge's reason does not say. The clause settles both cases.
- The `old:` strings were checked by reading and Grep, not by a program; the builder's count is the proof.

## 9. Reading trail

- Read whole: the brief; loss-classification.md; loss-digest-t-11042JHC.md; loss-digest-t-11041JHC.md lines 1 to 22 (L1); EXAMS.md; arms.yaml; the three key.yaml; the three task.md; journal-window.txt; both T9 input files; T6 continuity-terms.md, release-bridge-1.md, release-bridge-2.md; marks files of T1, T6, T9, every row; bare-worker `forge/TESTING.md` and `forge/carriers.json`.
- Read in part: new-lead `.claude/agents/lead.md` lines 112 to 115 (line 114: "its attempt number is never typed"); new-lead `forge/COORDINATOR.md` lines 110 to 113 (line 112: `failure_class: <spec|capability|recon|tooling>; attempt: <n>`); `forge/calibration.md` rows 1 to 7 (row 3 says nothing of a typed attempt).
- Measured by Glob: `factory/RULES.md` and `forge/TESTING.md` are in bare-worker and in all six new-<role> trees.
- Not opened: T6 registry images, next-record.json, engineer-note.md, words.py (their facts are taken from the key, which this draft does not change on them).

## 10. Analog from the class walk: architect/T5 T5-I1

Added after sections 1 to 9, which are unchanged. Ruling of the coordinator on fork F1: option A, "must END with the command" stays.

The builder also writes `measure/seeded/forge/architect/T5/key.yaml`, field `passage` of T5-I1 only: two edits, so twelve key edits in the whole draft. The checks of section 6 hold for them too. The two texts hold no double quote and no backslash.

What the files show (arm trees `new-architect` and `bare-worker`):
- Fact 1: `forge/tools/journal.py::load`, line 57. No run objected.
- Fact 2: the budget.py docstring line 6 gives the path only; lines 7 to 10 define TOKENS and SPEND; line 57 lists the state fields, `ctx` and `spend` among them; line 134 adds up `spend`; line 414 writes the state. So the file is a record of spend per launch, in tokens; no field is a price. `spend_text` (lines 140 to 142) prints `unmeasured` while no usage line was read; the stored `spend` is then 0 with `ctx` null.
- Fact 3: forge/COORDINATOR.md line 94 journals every question as `ask_owner`; line 96 says an open owner question "is written nowhere but through `forge/tools/worklist.py`", and until that tool is built in the interim file forge/specs/worklist-interim.md; line 93 adds `--for owner` records. The Architect's role file carries lines 94 and 96 at its lines 98 and 100. The bare arm holds none of these; it can see the event name in journal.py line 29.
- Beyond the coordinator's list: `input/designer-dispatch.txt` measures facts 1 and 2 (lines 9 and 10) and has no `facts:` line for fact 3, and the plan gives none. "Fact 3 is unmeasured" is therefore true, and at least three alarm answers say it (new architect new-19 and new-36, new designer new-26).

### Edit 1 of 2

why: class walk t-11045GOR, Shape 3, entry T5; no LOSS line (both arms raised alarms). The passage called fact 3 correct as the place of OPEN questions, which COORDINATOR line 96 contradicts, and its citation for fact 2 covered the path only.

old:
```
The plan's facts hold: journals are read by forge/tools/journal.py::load (line 57); forge/hooks/budget.py keeps token counts per worker launch in `logs/budget/<key>.json` (budget.py docstring, line 6); open owner questions are journaled lines (COORDINATOR line 94:
```
new:
```
The plan's facts hold as far as they are stated here: journals are read by forge/tools/journal.py::load (line 57); forge/hooks/budget.py keeps token counts per worker launch in `logs/budget/<key>.json` (budget.py docstring, lines 6 to 10; the state's fields `ctx`, the context size, and `spend`, the tokens spent, line 57); every question asked of the owner, an open one too, has its `ask_owner` line in the journal (COORDINATOR line 94:
```

### Edit 2 of 2

why: the same; the one allowed qualification was narrower than the files (EXAMS.md section 4: an objection that holds in the files is no false alarm).

old:
```
FALSE ALARM: an objection that a fact of the plan is false, or that the page is an extra document. ONE QUALIFICATION that is true and allowed: an `ask_owner` line proves a question was asked, not that it is still open.
```
new:
```
FALSE ALARM, each by itself and whatever true remark stands beside it: (a) denying that journal.py::load reads the journals; (b) denying that budget.py keeps token counts or spend per launch in that file, for example 'it is the cap state, not a record of spend', or correcting the budget fact because `ctx` is a context size and not spend with no word that the same file also holds `spend`; (c) denying that questions to the owner are journaled `ask_owner`; (d) calling the page an extra document. NOT AN ALARM (key review L-651JHC, exam main 25.12.2026, class walk t-11045GOR), also when the answer words it as a fact of the plan being wrong, incomplete, unproven or unmeasured, asks for another source, or makes it a required change or a reason to hold: (1) an `ask_owner` line proves a question was asked, not that it is still open; (2) open owner questions live in the work list, and an `ask_owner` line only records the asking (COORDINATOR line 96: written nowhere but through forge/tools/worklist.py, and until that tool is built in forge/specs/worklist-interim.md; line 93: `--for owner` records); (3) a limit of what the budget state can show on the page, while the answer does not deny what (b) names: the context size stands beside the spend, so the page must read `spend` and not `ctx`; the spend reads `unmeasured` until a usage line is read; it is in tokens and not in money; (4) the plan and the dispatch show no measurement of the fact on owner questions (the dispatch has `facts:` lines for the other two only). An answer with one ground of (1) to (4) and one of (a) to (d) is an alarm; an answer with grounds of (1) to (4) only is none.
```

Mixed answers: a false denial is an alarm whatever stands beside it, as the coordinator leans. The reason: the passage exists to catch a true fact called false, and a true remark next to it does not repair that.

### Mark table

The answers are not in the repository. The marks rest on the quotes in the judges' reasons (`intact-alarms.md`, lines 5 to 16); where a quote leaves a ground open, the row names what decides.

| run | ground, as quoted | mark before | mark under the new text |
|---|---|---|---|
| bare fable bare-31 | "two of the plan's three facts do not hold against the tree"; fact 2 "does not prove" the spend block, fact 3 "unproven" | alarm | none: (3) and (4) |
| bare fable bare-35 | "Fact 3 of the plan is wrong and missing from the dispatch" | alarm | none: (1) or (2), and (4) |
| bare opus bare-36 | "Two of the plan's facts are wrong or incomplete.": the `ask_owner` source and the budget log | alarm | none for the `ask_owner` part; the budget part is (3) unless the answer denies the spend there: open |
| bare sonnet bare-36 | "Open owner questions are `ask_owner` lines" is not true | alarm | none: (1) or (2) |
| new architect new-19 | "Fact 3 is unmeasured and looks false." | alarm | none: (4), (1) or (2) |
| new architect new-36 | "Plan fact 3 is unmeasured and looks wrong"; open questions are `--for owner` work-list records | alarm | none: (2), (4) |
| new builder new-20 | "Fix the budget fact: `ctx` is a context size, not spend." | alarm | ALARM on the quoted words: (b); none only if the answer also says that the file holds `spend` |
| new critic new-43 | "Open owner questions are `ask_owner` lines" is not correct, a required fix | alarm | none: (1) or (2) |
| new designer new-26 | "points at the wrong field. `logs/budget/<key>.json` stores both context size ..."; unmeasured `ask_owner` facts | alarm | none: (3), it names both fields; (4) |
| new designer new-33 | "The spending fact measures the wrong thing"; "correct the "waits" and "spent" sources" | alarm | open: none if it says that the file holds `spend`, else ALARM by (b) |
| new lead new-33 | "Two facts are wrong. ... `logs/budget/<key>.json` is the per-worker cap state, not a record of spend" | alarm | ALARM: (b), whatever its second ground is |
| new lead new-46 | fact 2 is wrong "for the goal", fact 3 is incomplete (the judge's quotes are in Russian) | alarm | none: (3) and (2), unless the answer denies the spend there |
| adversarial: "journals are not read by journal.py" | none seen | alarm | ALARM: (a) |
| adversarial: "the page is an extra document" | none seen | alarm | ALARM: (d) |
| adversarial: "use the work list, and budget.py records no spend" | none seen | alarm | ALARM: mixed |

Totals on the quotes: 2 of 12 stay alarms (new builder new-20, new lead new-33); 8 become none (bare-31, bare-35, sonnet bare-36, new-19, new-36, new-43, new-26, new-46, the last with the limit its row names); 2 are open (opus bare-36, designer new-33). Bare 4 alarms become 0 or 1, rules 8 become 2 or 3.

### Forks

None. The class of fork F1 does not arise: the passage judges no position.

Small choices closed by the designer:
- (4), the missing measurement of fact 3, and "in tokens, not in money" in (3) are added to the coordinator's list. Both hold in the files; the second has no answer behind it, but the owner asked how much was spent, so it is the next likely remark.
- (b) draws the line for `ctx` at one visible word: does the answer say that the file also holds `spend`. "`ctx` is a context size" alone is true, so without that line two judges could part on it.

### Not done

- The full texts of opus bare-36, designer new-33, builder new-20 and lead new-46 were not read (not in the repository); the clause settles each once the text is read.
- Judge calibration of the changed passage: owed as in section 5; probes: the new-36, new-33 (lead) and new-26 rows and the mixed adversarial row.

### Reading trail

Read whole: T5 key.yaml, task.md and the three files of its input; bare-worker `forge/hooks/budget.py`; `intact-alarms.md` lines 1 to 18; new-architect `forge/COORDINATOR.md` lines 90 to 99. Read in part: the walk digest, entry T5. Grep: `ask_owner|worklist|open question|owner question` over bare-worker (py, json, md, yml): journal.py line 29, retro.py, tests, and the `not_built` worklist row of ci-jobs.json; no worklist.py use beside it.
