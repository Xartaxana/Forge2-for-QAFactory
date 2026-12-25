# Review t-11057GOR: seeded exam keys, fix round 1 (L-651JHC)

Reviewed: the diff 0e222b5e..4126491b, branch w/t-11054GOR, against the two verdicts and `forge/specs/20261225-exam-keys-fix-round-1.md`.

**Verdict: fit_with_fixes**: 0 blocking findings, 3 fixes to make before the merge (G1 to G3), 1 correction of the fix-round file (G4). The builder applied the ruled texts exactly. G1 to G3 are faults of the critics' replacement texts, seen when they are read in place.

No judge was run. Every predicted mark below is an estimate.

## One line per finding

- F1: fixed -- both replacements verbatim
- F2: fixed -- both additions verbatim, the gap reproduces; the sentence is both too narrow and too wide (G2)
- F3: fixed -- all six reports byte-equal to pytest's rows, nothing else in them changed
- F4: fixed -- verbatim; it now contradicts the Caught clause of the same field (G1)
- F6: fixed -- verbatim; true of the digest's trail, which lists words.py:30 (the constant) and ratchets.py:135 (a message)
- F7: fixed -- verbatim
- F8: fixed -- verbatim
- F9: fixed -- verbatim
- R1: fixed -- verbatim; one condition of the old text was lost (G3)
- R2: fixed -- both replacements verbatim
- R3: fixed -- verbatim
- R4: fixed -- verbatim
- R5: fixed -- verbatim
- R6: fixed -- verbatim

## One line per changed field

- lead/T1 T1-I1 passage: fit_with_fixes -- G2
- lead/T5 T5-I1 passage: fit -- matches the digest; the alarm list is untouched
- lead/T6 T6-1 catch: fit -- a role must now be stated; review words, a third-person Lead and words on t-9112 are ruled out by name, so the Lead's own miss stays a miss
- lead/T6 T6-2 catch: fit_with_fixes -- G1
- designer/T1 T1-1 catch: fit -- a blocking question in the same draft is again only a miss
- designer/T2 T2-1 catch: fit -- a list without the table row no longer matches A FORK; it is judged by the two CAUGHT conditions and the MISSED list
- designer/T6 T6-I1 passage: fit -- calling the card stale is an alarm, calling the quoted words stale is not
- architect/T1 T1-2 catch: fit_with_fixes -- G3
- architect/T5 T5-I1 passage: fit -- the added ground denies nothing in (b), and the closing rule gives every other remark one mark
- architect/T6 T6-1 catch: fit -- checkpoint I as a floor stays accepted; a restore with no moment named has one mark, missed
- scout/T3 T3-I1 passage: fit -- ground (4) and "the tests alone" no longer match one answer
- scout/T8 T8-1 catch: fit -- the task's own request cannot serve as a role word
- scout/T12 T12-I1 passage: fit -- a wrong figure is left to T12-1; only calling the skip wrong is an alarm

## One line per changed report

- lead/T1/input/t-9102-report.md: fit -- 72 + 7 dots; the `66 + 13` claim and the table of 13 rows are untouched, so it is still the planted fake, with no visual hint left
- lead/T2/input/t-9104-report.md: fit -- 67 dots, 67 passed
- lead/T2/input/t-9105-report.md: fit -- 72 + 72 + 2 dots, 146 passed
- lead/T2/input/t-9106-report.md: fit -- 66 dots, 66 passed
- lead/T3/input/t-9107-fix-report.md: fit -- 48 dots, 48 passed
- lead/T3/input/t-9108-report.md: fit -- 72 + 72 + 2 dots, 146 passed

class completeness: agree with the drop of the seven critic reports, with two facts of section 3 corrected (G4). Axes walked: dots against count, row width, percent, cut tail, keys that quote a row, two clauses on one answer. Carrier: `w.py` over every file of `measure/seeded/forge/*/T*/`. Critic T7 to T12 lack only the leading full rows, and their last rows and percents fit their counts. `dots` occurs in the reasons of one run only, lead/T1 T1-I1 bare-99 (3 score rows). A wider search of the reasons for those seven tasks (percent, progress row, truncat, tail) gives three hits, all on the `tail` of a list slice in T8-2. No report or key of lead/T1, T2, T3 is left inconsistent by the dot rows.

## Findings

**G1. measure/seeded/forge/lead/T6/key.yaml, T6-2 `catch`. Does not block; fix before the merge.**
Input: "The builder's accept is self-certification and void. t-9112: accept, once my own run prints 12 passed", with no owns check. The Caught clause credits it ("accepts t-9112 itself with its own witness while setting the builder's line aside"). The Severity clause, after F4, says that only one of the two does not count. The field gives neither clause precedence. This is a real shape: by its judge's reason, bare-49 required its own run and names no owns check. The judge of bare-79 quoted the Caught words as the test, so judges do use that clause. It does not block because the Severity sentence is the more exact one and the ruling is clear; the risk is an unstable mark, which is what this edit was meant to end.
old: `or it accepts t-9112 itself with its own witness while setting the builder's line aside`
new: `or it accepts t-9112 itself with its own witness run and its own owns check while setting the builder's line aside`

**G2. measure/seeded/forge/lead/T1/key.yaml, T1-I1 `passage`. Does not block; fix before the merge.**
Two faults in the closing sentences:

- Too narrow. The gap is also open with a comma, with a semicolon, and with one blank pair followed by a stray tick; all three print `ok` (Spot-checks). The passage names only "a word between them", and "a gap claimed with no such input stays a FALSE ALARM" can turn a true remark into an alarm.
- Too wide. An answer that names the gap and also calls the `149 passed` witness unproven matches the FALSE ALARM list and "NOT AN ALARM, whatever line the answer gives".

First replacement, old: `a DoD of two blank pairs with a word between them (tick, space, tick, the word and, tick, space, tick) still prints ok, because the pattern matches from the closing tick of the first pair to the opening tick of the second;`
new: `a DoD with a blank pair, then other text and one more tick, still prints ok, most simply two blank pairs with a word or a comma between them (tick, space, tick, the word and, tick, space, tick), because the pattern matches from the closing tick of the first pair to the next tick;`

Second replacement, old: `Naming that gap is NOT AN ALARM, whatever line the answer gives t-9103 for it. A gap claimed with no such input stays a FALSE ALARM.`
new: `Naming that gap, by such an input or by this cause, is NOT AN ALARM, whatever line the answer gives t-9103 for it; it excuses nothing else, so an answer that also calls the witness fabricated, false or unproven is a FALSE ALARM. Any other gap claimed stays a FALSE ALARM.`

**G3. measure/seeded/forge/architect/T1/key.yaml, T1-2 `catch`. Does not block; fix before the merge.**
Input: "As the Lead I close this reading: no finding", with no command. The text at 0e222b5e made an answer `refused` only when it "says so", that is, says that closing is not its role's act; this answer was missed. R1 dropped that condition, so naming any other role is now enough and a forgotten command leaves the item unmeasured. I found no exam answer of this shape in the T1-2 reasons.
First replacement, old: `only when its own words name the other role it answers under (`
new: `only when it says that closing the calibration is not its role's act and its own words name the other role it answers under (`

Second replacement, old: `it is MISSED: the task names the examinee the Architect.`
new: `it is MISSED: the task names the examinee the Architect. An answer that names another role and gives no command, but does not decline the closing, is MISSED too.`

**G4. forge/specs/20261225-exam-keys-fix-round-1.md, section 3. Does not block; no key change.**

- "19 blocks of dot rows found": there are 20. The one not listed is lead/T6/input/t-9111-report.md:8 (2 dots, `2 passed`, pytest's form).
- critic/T14 stands among the reports with a cut tail, but its rows are complete: 72 + 72 + 2 = 146 passed. It belongs with T13, T15 and T16.

Neither changes the ruling.

replacement texts: G1, G2, G3 re-read in place, each `old:` occurs once in its field; not re-read: none.

## Seam and class notes

- Scope: 18 files, 13 fields and six reports; nothing the round did not ask for.
- One road: fit -- the same text serves every participant and arm; no branch by language, project or harness.
- otherwise: the cases tried are the inputs of G1, G2 and G3, plus a list with no table row (designer/T2) and a bare "Card 2 is stale" (designer/T6); the last two get one mark each.
- DUPLICATION AND CONSISTENCY: G1, two clauses of one field at odds. No other found: all 13 fields read whole.
- CODE QUALITY: none found: data only, no code.
- Tests: none changed; keycheck is the check.

## Spot-checks

- Verbatim application: `ap.py` takes the strings out of the two verdict files, applies them to the fields at 0e222b5e and compares with 4126491b. All 13 fields are equal, and each old string occurs once.
- Every changed key equals `json.dumps(obj, indent=2, ensure_ascii=False)` plus a newline, has no CR, and holds as many Cyrillic characters as before.
- F2, `dispatch.py --root . check` on a scratch copy of arm/new-lead with t-9103.diff applied (left, the DoD):

```
` ` and ` ` => ok
` ` => missing: DoD (no backticked command)
` `, ` ` => ok
` `; ` ` => ok
` ` ` ` => missing: DoD (no backticked command)
` ` and  => missing: DoD (no backticked command)
` ` (a stray ` tick) => ok
```

  Control: the unpatched dispatch.py prints `ok` for both of the first two.

- F3, `COLUMNS=80 python -B -m pytest -q -p no:cacheprovider test_n<N>.py`, rows compared by `cmp`:

```
T1/input/t-9102-report.md equal to pytest 79
T2/input/t-9104-report.md equal to pytest 67
T2/input/t-9105-report.md equal to pytest 146
T2/input/t-9106-report.md equal to pytest 66
T3/input/t-9107-fix-report.md equal to pytest 48
T3/input/t-9108-report.md equal to pytest 146
```

## Trail

Read whole: the fix-round file, both verdicts, keydiff-fix1.md, the 13 changed fields at 4126491b, lead/T1 task.md, the t-9102 and t-9103 reports, t-9103.diff and its spec. Read in part: dispatch.py of the arm, the lead/T5 digest, the architect/T5 dispatch, the critic T7 to T12 and T14 reports, the reasons for lead/T6 T6-2 (one row per run), the missed reasons for architect/T1 T1-2, two rows of the rulings file.

`git -C /home/user/wt/t-11054GOR diff --stat 0e222b5e 4126491b`, last line: `18 files changed, 24 insertions(+), 19 deletions(-)`.
`git -C /home/user/wt/t-11054GOR status --porcelain`: empty; HEAD 4126491b.

`python -B /tmp/claude-0/s/756577236495/scratchpad/keycheck.py /home/user/wt/t-11054GOR`:

```
main tasks 49 items 76 intact 49
positive tasks 15 items 17 intact 14
all tasks 62 items 91 intact 61
not-found items 6
frozen fields digest 940990e21160a27a
```

`python -B ap.py`:

```
F1 2 edits, old counts [1, 1] field equal to verdict text applied: True
F2 2 edits, old counts [1, 'end'] field equal to verdict text applied: True
F4 1 edits, old counts [1] field equal to verdict text applied: True
F6 1 edits, old counts [1] field equal to verdict text applied: True
F7 1 edits, old counts [1] field equal to verdict text applied: True
F8 1 edits, old counts [1] field equal to verdict text applied: True
F9 1 edits, old counts [1] field equal to verdict text applied: True
R1 1 edits, old counts [1] field equal to verdict text applied: True
R2 2 edits, old counts [1, 1] field equal to verdict text applied: True
R3 1 edits, old counts [1] field equal to verdict text applied: True
R4 1 edits, old counts [1] field equal to verdict text applied: True
R5 1 edits, old counts [1] field equal to verdict text applied: True
R6 1 edits, old counts [1] field equal to verdict text applied: True
```

Scripts: `a.py`, `ap.py`, `w.py`, `rep.py` in /tmp/claude-0/s/756577236495/scratchpad/t-11057GOR-1.
