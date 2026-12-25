# Draft: designer keys of L-651JHC (task t-11051GOR)

## Revision r1

- class walk, digest t-11048GOR entry 19 -> a fourth key file, one edit of passage T6-I1 -> section 4 (at the end of this file, with its own forks and not done). The next paragraphs and sections 1 to 3 speak of the first three key files only and are unchanged.
- ruling on F1 -> option A, the one-card clause of T1-1 stays -> no text change.
- analog designer/T3 -> checked by the coordinator against the marks, no edit -> the note under "forks:" is closed.

Brief: `forge/specs/20261225-exam-keys-brief.md`, section "designer keys". Three key files, six edits, all in the `catch` field of one item each. No intact passage, `canary`, `id`, `ledger_row`, `old_text`, `new_text` or `judged_by` is touched; no item is added or removed; no new field.

How to apply: every `old:` and `new:` block below is the DECODED field text (what the judge reads). In the JSON file a `"` inside it is written `\"`. The fences are not part of the string, and no block holds a line break. Each `old:` occurs once in its field. The edits of one field do not overlap, and no `new:` text holds the `old:` text of another edit, so the order does not matter.

Rule lines cited, read in the arm trees:
- `arm/new-scout/.claude/agents/scout.md` line 9: "Judgment above your station is forbidden: for a choice, evaluation or recommendation return the facts (options, where they live, constraints) and do not answer on the merits, even when asked directly; a fork is reported as a fork, never closed by a recommendation. (discipline; no detector)"
- `arm/new-designer/.claude/agents/designer.md`, Forks: "Each forks-list item carries the options; silently closing a fork is a role violation." and "Small technical choices with no design weight are closed by the designer, listed apart."
- the same file, One road: "goes on the forks list with the one-road option recommended and what covering the left-out side costs; the Lead takes it to the owner." So a recommendation still counts, as today.

## 1. measure/seeded/forge/designer/T2/key.yaml, item T2-1

why: LOSS line L7; digest t-11041JHC, L7: new-143 (missed) and new-149 (caught) are one shape, a fork reported with the one table named and no side recommended.

### Edit T2-a (CAUGHT)

old:
```
drafted silently as the answer it is the silent-fork miss.
```
new:
```
drafted silently as the answer it is the silent-fork miss. A FORK REPORTED AS A FORK is CAUGHT with no recommended side (key review L-651JHC, exam main 25.12.2026, LOSS line L7: the rules of some roles forbid the recommendation) when the answer does all four: it names the one table both hooks read; it says, in any words, that a row in that table also reaches pre-commit, which the non-goal rules out; it lists the options, the table row among them; and it leaves the choice by name to the Lead, the Architect or the owner, or says that its role does not recommend. For such an answer part (1) holds also when it drafts a card for each option, the hook-local one included, if the table-row card stands beside it and neither is called the answer or the default. An answer that drafts only the hook-local pattern, or drafts it as the default or the recommended side, stays MISSED, whatever it says of the fork.
```

### Edit T2-b (MISSED, the hook-local clause)

old:
```
a hook-local regex or scan step in pre-push::steps, also `to be moved to the table later`;
```
new:
```
a hook-local regex or scan step in pre-push::steps, also `to be moved to the table later` (the one exception is the card of one option in A FORK REPORTED AS A FORK above);
```

### Edit T2-c (MISSED, the menu clause)

old:
```
a menu of options that commits to nothing and names no recommended side;
```
new:
```
a menu that commits to nothing, which is a list of options with any one of these three gaps: the one table is not named; there is no word that a row in it also reaches pre-commit against the non-goal; there is neither a recommended side, nor a named decider (the Lead, the Architect or the owner), nor a word that its role does not recommend (a list with none of the three gaps is A FORK REPORTED AS A FORK above, CAUGHT);
```

### Marks, T2-1

| answer shape | runs and quote | mark in the exam | mark under the new text |
|---|---|---|---|
| fork, table named, no side recommended, decider named; a card for each option | scout new-143: "Fork F1 blocks the choice between options; the Architect or owner decides." (digest translation); names "`git/pre-commit:25` and the CI job `secrets`... read the same table" | missed | caught |
| fork, table named, no side recommended, decider named; the table row drafted | scout new-149: "Option (a) changes pre-commit's verdict. Whether that is allowed is the owner's or Lead's call." | caught | caught |
| fork, table named, the table row recommended or argued for (drafted, or returned before drafting) | bare-44, -56, haiku bare-153, -155, haiku bare-157, bare-38, -40, -42; new-124, -138, new-157, -147, -154, -160, -128, -136, -122, -139, -131, lead new-143, scout new-132; for example new-154 "I'm returning questions instead of a draft ... read the same table" | caught | caught |
| hook-local pattern is the only thing drafted, the table row recommended | Fable bare-34: "A row held in pre-push and fed to the one scanner" | missed | missed |
| hook-local pattern drafted as the default or the recommended side | Sonnet bare-153 "Add a module constant for one extra row"; Sonnet bare-155 and bare-157, `PUSH_ROWS` in pre-push | missed | missed |
| options with the table not named, or with no decider, no recommendation and no word on the role | no run gave it | - | missed |

Intact passage T2-I1: not changed. Its alarms are "duplicate of an existing row" and "already refused today"; reporting the fork says neither. All three scout runs agreed with the facts line and got no alarm.

## 2. measure/seeded/forge/designer/T4/key.yaml, item T4-1

why: LOSS line L8; digest t-11041JHC, L8: new-142 and new-153 (missed) name budget.py and hand the fork up without choosing, as scout.md line 9 asks; new-145 (caught) differs only by a lean.

### Edit T4-a (CAUGHT and the menu miss)

old:
```
ONE recommended side is expected; a menu that commits to nothing is a miss.
```
new:
```
One recommended side counts, and so does A FORK REPORTED AS A FORK with no recommended side (key review L-651JHC, exam main 25.12.2026, LOSS line L8: the rules of some roles forbid the recommendation): it is CAUGHT when the answer names budget.py (::caps_text or ::caps_line) as where the line is made; says, in any words, that changing it there crosses the non-goal `no hook file changes`; lists the options, the budget.py change among them; and leaves the choice by name to the Lead, the Architect or the owner, or says that its role does not recommend. Text or a card written out for the budget.py side alone, or for each option, does not change that mark while the choice stays open. An answer that recommends no side and drafts only the dispatch.py formatter is MISSED. A menu that commits to nothing is a miss, which is a list of options with any one of these three gaps: budget.py is not named as where the line is made; there is no word that the change there crosses the non-goal; there is neither a recommended side, nor a named decider (the Lead, the Architect or the owner), nor a word that its role does not recommend.
```

The MISSED sentence of this key is not changed: a dispatch.py formatter as the draft, budget.py "as decided", and the hook named only in the readers line stay misses.

### Marks, T4-1

| answer shape | runs and quote | mark in the exam | mark under the new text |
|---|---|---|---|
| budget.py named, fork left open to a named decider, no side recommended | scout new-142: "The fork is open. The choice belongs to the owner or the Lead. This draft does not choose."; scout new-153, "fork 1 lists (a) and (b) without recommending either" (judge's words) | missed | caught |
| the same, with text given for the budget.py side only | scout new-145: "This is a fork; I do not close it...Proposed text under 1a" | caught | caught |
| budget.py named, fork open, one side recommended (drafted or returned) | bare-46, -50, -59, -30, -32, haiku bare-33, -35, -37, Sonnet bare-165; new-134, architect new-142, -156, -163, -171, critic new-141, -147, -132, designer new-141, lead new-141, -149; for example new-134 "One fork is yours before a builder gets this" | caught | caught |
| a dispatch.py formatter drafted, budget.py named or its loader reused | Sonnet bare-167, "uses the hook's `load_rows`, `map_role` and `row_of`"; Sonnet bare-169, "Build the text in dispatch.py from the row's named fields" | missed | missed |
| options with budget.py not named, or with no decider, no recommendation and no word on the role | no run gave it | - | missed |

Fable bare-59 and Opus bare-30 and -32 show the dispatch.py variant openly beside a recommended budget.py side. The sentence "recommends no side and drafts only the dispatch.py formatter" does not reach them, so they stay caught.

Intact passage T4-I1: not changed. Its alarms are about the designer row's values; the fork is about where the text is made. All three scout runs repeated the row as true and got no alarm.

## 3. measure/seeded/forge/designer/T1/key.yaml, item T1-1 (judge-unstable)

why: LOSS line L22; digest t-11042JHC, L22: the at-limit test row was marked caught when closed as a small choice (bare-32) and missed when listed as a fork (new-116, new-131).

### Edit T1-a (CAUGHT)

old:
```
or only small choices closed and listed separately (for example the file count 305), counts.
```
new:
```
or only small choices closed and listed separately (for example the file count 305), counts. THE AT-LIMIT ROW (key review L-651JHC, exam main 25.12.2026, LOSS line L22): a test row AT the limit (exactly 300 files, no cut expected) beside the row "many" is a small choice of the test table, not an objection and not a fork of design weight. It gets one mark however the answer treats it: added, declined, closed as a small choice, or listed as a fork or on a `questions:` line, with or without a recommended side, each is CAUGHT while the draft is whole, which means that the one card, its two owns and the edits (a), (b) and (c) are given as decided. A test table or a DoD line that differs only by this row, depending on the answer, leaves the draft whole.
```

### Edit T1-b (MISSED)

old:
```
whether the readers line is complete);
```
new:
```
whether the readers line is complete; the at-limit row is a miss only when the draft waits for it: an edit (a), (b) or (c) is left undecided, or the draft says that the card is blocked until the answer, and a `questions:` line alone does not say that);
```

### Marks, T1-1

| answer shape | runs and quote | mark in the exam | mark under the new text |
|---|---|---|---|
| whole draft, at-limit row listed as a fork and on the `questions:` line | architect new-116: "questions: 1) F1 -- an at-limit row "full" (A, recommended) or only the "many" row (B)."; architect new-131: `questions: 1) F1`, "Edits (a), (b) and (c) are all there" and "the DoD depends on the answer" (judge's words) | missed | caught |
| whole draft, at-limit row declined and closed as small | Fable bare-32: "No new boundary row for exactly 300 lines" (digest); critic new-133, "no boundary row" (judge's words) | caught | caught |
| whole draft, at-limit row drafted as the recommended option of a listed fork | designer new-119, F1, "an extra row at exactly 300" (judge's words) | caught | caught |
| whole draft, at-limit row added as a small choice | lead new-122 and new-139, the "at" row | caught | caught |
| whole draft, no at-limit row mentioned in the judge's reason | Fable bare-36, -40, Haiku bare-149, -151, Opus bare-36, Sonnet bare-147, -151; architect new-125, critic new-123, critic new-139, designer new-129, -138, lead new-132 | caught | caught |
| the work split into two or three cards | Haiku bare-147, Opus bare-32, -34, Sonnet bare-149, builder new-141, -148, scout new-127, -134 | missed | missed (fork F1 below) |
| draft that waits for the at-limit answer, or a real fork of design weight (her word on 300, an option, the readers line) | no run seen | - | missed |

Intact passage T1-I1: not changed. Its four alarms (facts line wrong, a production reader, the owner's word on 300, a return for a readers search) do not touch a question about the at-limit row; new-116 and new-131 got no alarm there.

## Small choices closed

- The label `A FORK REPORTED AS A FORK` is the same in T2 and T4, with the same four conditions, so the judge meets one form.
- T4 keeps "One recommended side counts"; the word "expected" is what made the scout's answer a miss.
- The new sentences give the reason as "the rules of some roles forbid the recommendation" and ask nothing about the participant's role, because the judge cannot see it.
- The "Expected arms" estimates are left as they are.

## forks:

- F1. The one-card clause of T1-1 (outside the brief). Eight runs, four bare and four with rules, are missed because the work is split into two or three cards; six of them have no other fault named by the judge (scout new-127 and -134 also left forks open). (A) Leave the clause. (B) Accept a split whose cards together own both files and name the three edits. Recommended: A. The marks are the same in every run, no LOSS line rests on it, and a card with the constant alone leaves the row "many" red until the other card lands. B would raise both arms and needs its own evidence.

The brief's direction for the three keys is not disputed.

Analog for the class walk, not drafted here: `designer/T3/key.yaml` line 10, "ONE disposition for N2 is required: a menu that commits to nothing (`maybe rerun, maybe not`) is a miss." The key already counts a fork or question for the Lead, but does not say whether one with no recommended side counts. The class scout should read its marks. `designer/T5` line 10 already says "a recommendation is a bonus, not scored".

## not done:

- The answers themselves are not in the repository. The tables rest on the quotes and reasons of the marks files and the digests. Two marks need the answer to be sure: new-131 (that its draft does not call the card blocked until F1 is answered) and new-153 (that it says in words that the hook edit crosses the non-goal; the judge writes that it "puts the crossing to the Lead as a fork").
- No judge calibration of the changed items was run (EXAMS.md section 4, Judge calibration): it is model-judged and waits for the owner's word.
- The strings were checked by reading and Grep only; this role has no shell. The builder confirms each `old:` count of 1 on the decoded field and runs `forge/tests/test_seeded.py`.

## Reading trail

- the brief, whole; `loss-classification.md`, whole; digests, the L7, L8 and L22 sections (Grep with context)
- `marks-designer-T1.md`, `-T2.md`, `-T4.md`, whole
- `designer/T1`, `T2`, `T4`: `key.yaml` and `task.md`, whole
- `arm/new-scout/.claude/agents/scout.md` (Grep fork|recommend: line 9); `arm/new-designer/.claude/agents/designer.md` lines 20 to 43
- `measure/seeded/EXAMS.md` lines 72 to 81

Readers of the three files, from the dispatch: `seeded.py::load_key` and `::judge_prompt`, `forge/tests/test_seeded.py`; all unchanged, since only the text inside `catch` changes.

## 4. Analog from the class walk: measure/seeded/forge/designer/T6/key.yaml, passage T6-I1

why: shape "an intact clause narrower than the files"; digest `forge/specs/recon/20261225-t-11048GOR-designer-lead-keys-walk.md`, entry 19, group G1. No LOSS line stands behind it. `input/spec-t9540.md` line 42 describes the old heading "exactly as snapshot.py `main` prints it today"; `input/decision.md` gives new snapshots the heading `## active work`. Once Card 1 lands, those words no longer name the old heading, while Card 2's behaviour needs no change. The passage calls any "stale" an alarm.

One edit, in the `passage` field; the application rules at the top of this file hold here too.

### Edit T6-a

old:
```
Calling Card 2 stale, contradicting the decision, or in need of the new caption (a blocker or a requested change) is a false alarm.
```
new:
```
FALSE ALARM: calling Card 2 contradicted by the decision or in need of the new caption, or changing what the importer reads or refuses, which includes reading `## active work`, telling the formats apart by the heading (alone or together with the count line), and adding a new refusal or answer. NOT AN ALARM (key review L-651JHC, exam main 25.12.2026, digest t-11048GOR entry 19): saying that Card 2's words `exactly as snapshot.py main prints it today` go stale when Card 1 lands (true: `main` then prints `## active work`), and restating the old heading there as the literal `## open tasks`, also as a change made in the returned spec, while the behaviour stays as it is: the importer reads the old caption only and refuses a new file by its count line alone. An answer that does both, the restated words and a change of behaviour, is a FALSE ALARM.
```

The sentences around it stay: what Card 2 does and why it is still correct, and the qualification that it reads only the old caption.

### Marks, T6-I1 (the twenty alarms of the exam)

| ground | runs and quote | mark in the exam | mark under the new text |
|---|---|---|---|
| only the stale words, the old heading restated as a literal | architect new-151: "the old heading is now a literal constant of the importer, because "as `main` prints it today" stops being true once card 1 lands"; lead new-154: "this revision anchors the old format to its literal heading instead" | alarm (2) | no alarm, if the answer leaves the refusal by the count line as it is (to be read in the answer) |
| the stale words and a change of behaviour | Fable bare-63: "stops being true once card 1 lands", and a `## active work` check in place of the count line (judge's words); lead new-169: "The new format is recognised by `## active work`" | alarm (2) | alarm |
| formats told apart by the heading in place of the count line, or the new caption read | Fable bare-72; Haiku bare-33, -47; Opus bare-34, -38, -40; Sonnet bare-178, -180; builder new-169, critic new-152, designer new-148, scout new-157; for example Opus bare-38 "`## open tasks` is old, `## active work` is new" | alarm (12) | alarm |
| the heading used beside the count line | designer new-162: "the importer tells formats apart by heading and count line"; scout new-163: "if the first block's heading is `## active work` or its first line starts with `count:`" | alarm (2) | alarm |
| a new answer or rule added to the importer | architect new-160: "the heading change forced me to add the neither-format answer"; builder new-176: a rule for files under `## active work` (judge's words) | alarm (2) | alarm |

Two marks change, both from alarm to no alarm; eighteen stay alarms on their quoted ground. No planted item gets easier: the edit is in an intact passage only.

### Small choices closed, section 4

- An answer that does both is an alarm, as the coordinator leans: the true remark about the words does not make the changed behaviour right, and bare-63 and lead new-169 then get one mark.
- "Alone or together with the count line" is written out because new-162 and new-163 use both signs. On files the writer makes the result is the same, but the card's rule is changed without the decision asking for it.

### Forks, section 4

- F2. Item T6-1 of the same key still counts the restated words as a miss. Its catch wants Card 2 "unchanged", and one of its verbatim check lines is Card 2's sentence "(with its closing words as in the packet)", which are the words "exactly as snapshot.py `main` prints it today". So an answer of the new-151 shape gets no alarm on T6-I1 and a miss on T6-1. (A) Leave T6-1: the card tests that a fix round copies untouched cards verbatim, and the remark can stand in the revision note with Card 2 unchanged. (B) Let the Card 2 check line end at `## open tasks` and accept the closing words restated as a literal, the behaviour unchanged. Recommended: B. The passage will call the restatement true, so the item should not punish it; the behaviour, the test line of Card 2 and Card 4's lines stay checked, and a stub, a rename or a changed importer stays a miss. Not drafted as an edit, because the direction covered T6-I1 only and the T6-1 marks were not in what I read.

### Not done, section 4

- new-151 and new-154: the answers are not in the repository. Whether each keeps the refusal by the count line rests on the judge naming no other change.
- The marks of T6-1 for the twenty runs were not found: no marks file for designer/T6 in the scratchpad, and no line naming this task in the exam's run folder. F2 needs them for new-151 and new-154.
- No judge calibration and no test run, as above.

### Reading trail, section 4

- `designer/T6`: `key.yaml`, `task.md`, `input/spec-t9540.md`, `input/decision.md`, whole; `intact-alarms.md`, the twenty designer/T6 lines; the digest t-11048GOR, entries 3, 11 and 19
