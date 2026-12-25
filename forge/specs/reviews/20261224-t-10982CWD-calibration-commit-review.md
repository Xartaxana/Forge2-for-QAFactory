# Review of the calibration rows commit (t-10982CWD; critic t-10984CWD)

Reviewed: e791cbf5 on `w/t-10982CWD`, base c6b645a1, against the draft t-10973CWD and the verdict t-10981CWD.

calibration rows commit: blocker -- 2 blocking (F1, F2), each closed by one exact text below; F3 is a test fix before merge. failure_class: F1 spec (the wording came from the verdict t-10981CWD), F2 capability (the draft's section 6 named the check)

## Verdict lines

- K2, K5, K8 rows: fit -- each equals the verdict's block, character for character
- K18, K19 rows: blocker -- equal to their source, but the source's boundary is a month (F1)
- PR1 row: fit -- equals the draft's block
- critic.md line, designer.md line: fit -- equal to the draft's section 3
- COORDINATOR.md bullet: fit -- equals the verdict's block, last in Measuring runs
- gate:T1 clause: fit -- equals the draft's section 5
- nothing else changed in the seven files: fit -- base plus the sources gives the committed bytes for the five text files; the two Python files were read as a diff
- the builder's own wording: fit -- both pieces harmless (Answer 2)
- PR1 reader: fit -- rules 1 to 5, value order, zero line and `unmeasured` as specified
- K8 count, both note forms: fit -- one condition, probe killed
- Tests: fit_with_fixes -- two reachable cases have no row (F3); expected values come from the draft's table and F6; no duplicate row; the budget is fine (one world per test, the file runs in 2 s)
- commit message: blocker -- axis block and `tier:` present, English, no Cyrillic; the `rule-reworded:` line is missing and the rule-cut check is red (F2)
- One road: fit -- the reader takes `worklist.read_store`, `WID_RE`, `PANE_RE`; no language, project or case name enters
- Factory node: n/a -- no `factory/` path in the diff
- VARIETY: fit -- no unknown value stops a stage; an unreadable list prints `unmeasured`, exit 0
- otherwise: fit -- tried: a source that is neither word nor pane (counted as an agent's, as rule 2 says), a priority removed (`to` empty: in the entries, not in the spread), no work list (zeros), a broken list (`unmeasured`), equal counts (the first value), a note with neither fix-check form (not counted)
- DUPLICATION AND CONSISTENCY: none found: grepped `accepts with 'fixes` over forge, measure and .claude; the one other hit is the kept script of reading 1 under `measure/runs/`, history
- CODE QUALITY: none found: `priority` is 25 lines, three nesting levels at its deepest, no dead branch; read whole
- Architecture: fit -- no AR-n touched; the K18/K19 line has its producer (the bullet) and its reader (the rows)
- class completeness: axes walked: month in place of a day (all added lines), repeated value, removed value, order, equal counts, absent and broken list; neighbours: the other four rows, the bullet, both role lines, gate:T1
- ratchet raises and exclusions: none in the diff
- probe: 3 runs through the runner, 2 killed, 1 survived (F3)

## Findings

**F1, `forge/calibration.md`, rows K18 and K19, blocks.** Surface: the boundary between "finding" and "only named". "12.2026" is a month: a run of 28.12.2026 with no line reads as a finding or as only named, as the reader likes. The commit is of 24.12.2026 at 22:58, so a run that ended earlier that day could not know the duty either; the day itself belongs to the named side. In both rows replace

```
(a run that ended before this row's commit of 12.2026 is only named)
```

with

```
(a run that ended on or before 24.12.2026, the day of this row's commit, is only named)
```

No other added text has the defect: the only "12.2026" without a day in the added lines are these two.

**F2, the commit message, blocks.** `python -B forge/tools/rule_cuts.py` exits 1 on the branch: `needs rule-cut` for K8's old "2 accepts of the window whose note holds ...". It is a CI row (`rule-cuts` in `forge/ci-jobs.json`), so the pull request would be red. The tool reads every message of the range, so the message of the fix commit may carry the line, at the start of a line:

```
rule-reworded: "2 accepts of the window whose note holds" -- "one accept of the window whose note holds"
```

Tried with the tool's own code and this line added to the log in memory: `1 covered`, exit 0. The reword itself is accepted text (D-91CWD, one sample in place of two).

**F3, `forge/tests/test_calibration.py::test_pr1_counts_her_moves_of_agents_priorities_and_their_spread`, fix before merge, does not block.** Two parts of the specification have no row:

- (a) Rule 5, her repeat of the same value: a row is owed. `worklist.py` writes a history entry also when the value does not change (`change_field` compares nothing), and today's list holds three such entries, by agents (L-371JGZ, L-373JGZ, L-376JGZ). If the comparison were lost, her confirming an agent's P1 would count as a move and push the share towards 1 in 5. No entry of the fixture has equal values, so the test cannot see it.
- (b) Rule 4, "whose `to` is a value": the probe that drops `h.get("to")` survived. `set --priority none` is a legal value and writes such an entry; none stands in the list today. Without the guard the spread would hold an empty value, and sorting it beside "P1" raises an error.

Both fit the same fixture, with no new test:

```
"L-1": [("16T10", None, "P1", "aaaa"), ("17T10", "P1", "P1", "W-9")]
"L-4": [("16T12", None, "P2", "bbbb"), ("17T12", "P2", None, "bbbb")]
```

and in the first expected line `priority entries in the window: 6` becomes `8`; everything else stays. Tried on a scratch copy: 9 passed. That each row kills its mutant is read from the code, not run: the probe limit was used.

## Answers

1. Texts: every applied text equals its source; nothing else changed.
2. The K8 label `accepts with 'fixes checked by Lead' or 'fixes checked by Architect'`: harmless; it says what the condition counts and matches the row's "either form". The docstring line of the `priority` part: harmless and true; the draft asked for one line and gave no words. The builder's function docstring, two code comments and two test comments are also its own, not listed by it; all true, no change.
3. Code: fit. Would each test fail? Dropping "her entry after an agent's": killed. Counting one note form only: killed. Read from the fixture, not run: no sort by date loses the L-2 move; a reader that does not know the pane form counts four agents' entries, not three; a wrong choice on equal counts fails the `P1 1 of 2` line. Two gaps: F3.
4. F1.
5. `axis 1: covered -- ...`: `forge/siblings.md` has one axis, so the block is complete, and its claim is true in the diff. `tier: claude-sonnet-5-6` is present and below the Lead's: main is reached only by the Lead's merge. No character outside ASCII. Missing: F2.

## Seam and class notes

- The builder's hand-back was not among my inputs, so its `similar:` and `friction:` lines are not checked.
- The branch is not on origin and has no pull request, so there is no CI run to read; the other ratchets are unjudged here.
- Sizes: `CLAUDE.md` with the role files 45,623 of 50,000 bytes; `forge/COORDINATOR.md` with `forge/BOOT.md` 61,630 of 63,187.

## Spot-checks

- Character equality: a script took the fenced blocks of both sources, replaced each old text in the base file (each found exactly once) and compared with the file at e791cbf5: `forge/calibration.md`, `critic.md`, `designer.md`, `forge/mechanisms.json` EQUAL; `forge/COORDINATOR.md` minus the bullet equals the base. No CR before or after. The rows, the sources and the tool were also read with Read; the role lines and the bullet in the diff; gate:T1 by the script only.
- Live control of the draft: two moves P1->P3, L-371JGZ and L-510LOQ, reproduced.
- Non-ASCII search of the message: no hit (exit 1); control, the same grep for ASCII characters: 9 lines; the message was also read whole.

## Trail

Read: the diff of e791cbf5; both sources whole; `measure/tools/calibration.py` whole; `forge/siblings.md`; `forge/calibration.md`, rows R2 to K21; `forge/COORDINATOR.md`, Cost of a mechanism; `forge/tools/worklist.py::read_store`, `change_field`, `cmd_owner_set`; `forge/tools/rule_cuts.py`, docstring and `run`.

Ran in `C:/QAFactory/forge2-wt/t-10982CWD`, `git status --porcelain` empty before and after:

```
python -B -m pytest forge/tests/test_calibration.py -q -p no:cacheprovider
.........                                                                [100%]
9 passed in 1.92s

python -B measure/tools/calibration.py --since 2026-12-15 priority
PR1: priority entries in the window: 350 | by agents: 348 {'P1': 93, 'P2': 146, 'P3': 109} | her moves of agents' priorities: 2 of 348 ['L-371JGZ P1->P3', 'L-510LOQ P1->P3'] | most on one value: P2 146 of 348

python -B measure/tools/calibration.py --since 2026-12-15 journal   (the K8 line, its list cut)
K8: accepts with 'fixes checked by Lead' or 'fixes checked by Architect': 65 [('t-10891VHO', '5666bce8'), ...]

python -B forge/tools/rule_cuts.py   (exit 1)
new: forge/calibration.md::Calibration%20carry%20list cut "weekly reading: 2 accepts of the window whose note holds fixes checked by Lead;" -- needs rule-cut: ...
cuts: 1 fragments, 0 ids gone, 0 covered
```

Probes, `forge/tools/mutate_once.py --root C:/QAFactory/forge2-wt/t-10982CWD --target measure/tools/calibration.py`, each with its own control run:

- `elif hers and after_agent and` to `elif hers and`, the PR1 test: `outcome: killed` (3 of 3 moves in place of 1)
- `(Lead|Architect)` to `(Lead)`, the K8 test: `outcome: killed`
- `if not hers and h.get("to"):` to `if not hers:`, the PR1 test: `outcome: survived`

Not done: a trial commit in a scratch clone, to run the rule-cut check on a real message; `foreign_write.py` refused the git commands twice, nothing was committed, and the check was run in memory instead.
