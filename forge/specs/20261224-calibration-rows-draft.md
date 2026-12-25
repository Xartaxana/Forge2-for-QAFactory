# Draft t-10973CWD: six calibration rows reworded so that they can be read (D-91CWD, part 2)

Carrier of the old texts: `forge/calibration.md`. In each of the six rows only the last cell ("how it runs now") changes; the name, the precedent cell and the outcome cell stay byte for byte. The change of the rows, the two role files and the PR1 reader is one mechanism commit (D-91CWD).

`variety: none -- texts of the forge's own weekly reading and one counter; no factory/ path and no project is touched.`

## 1. Questions

Each has a recommendation; none blocks the critic's reading of the texts.

1. **Who tells the operator about K18 and K19?** D-91CWD gives the operator of a measuring run a new duty, and its list of changed files holds no text an operator reads. `forge/COORDINATOR.md`, Measuring runs, is that text. Options: (a) add the bullet of section 5 in the same commit; (b) leave the duty in the row only, where the operator does not meet it. Recommended: (a).
2. **A window's run whose README has no `K18:` or `K19:` line: a finding or only named?** D-91CWD does not say. The new texts only name it. Recommended: a finding for runs that end after this commit, by replacing `is named` with `is a finding` in both rows; otherwise a skipped duty is seen and costs nothing. Earlier runs could not know.
3. **K8 does not see the Architect's accepts.** Those accepts say `fixes checked by Architect`: 5 journal lines hold those words (Grep count over `logs/journal/*.jsonl`), and `calibration.py` searches only for `fixes checked by Lead`. Options: (a) row and tool take both forms; (b) leave as is. Recommended: (a), one changed condition in `measure/tools/calibration.py`. The K8 text below keeps today's words.
4. **One row of `forge/mechanisms.json` becomes untrue.** `gate:T1` says of K19 that "the calibrating agent judges each plan list"; by D-91CWD the operator does. Recommended: the edit of section 5 in the same commit.

## 2. The six rows

### K2

Old:

```
first catcher: `journal.py --event accept` prints the paths beyond the owns (L-95 item 3); weekly reading: the name lists of the window's critic and designer commits hold only their handoff files; another path is a finding (tool: none yet for the reading)
```

New:

```
first catcher: `journal.py --event accept` prints the paths beyond the owns (L-95 item 3); weekly reading: the Write and Edit paths in three critic and three designer transcripts of the window: the newest dispatch lines of `logs/journal/<session>.jsonl` with `role:critic handle:<h>` and `role:designer handle:<h>`, each one's file `~/.claude/projects/*/<session>/subagents/agent-<h>.jsonl`, and on it `grep -oh -e '"name":"Write","input":{.\{0,40\}"file_path":"[^"]*"' -e '"name":"Edit","input":{.\{0,40\}"file_path":"[^"]*"' <file>` (one call can print twice); a path that is neither the `handoff:` of that worker's brief nor inside a scratchpad folder is a finding; a file absent or unreadable is named and the read ones are counted; no critic or designer transcript in the window is said in one line and is no finding; a write through the shell is not seen (tool: none, the grep above)
```

Why: critics and designers make no commits, so there were no name lists to read; their transcripts hold the paths.

### K5

Old:

```
first catcher: the worker's cap (`cap_warning` and `cut` lines of budget.py); weekly reading: those lines of the window by role, and in 3 builder transcripts the count of DoD runs after the last edit; more than one is a finding (tool: `python -B measure/tools/calibration.py --since <last reading> journal` prints the cap lines by role; the DoD runs in transcripts have no tool)
```

New:

```
first catcher: the worker's cap (`cap_warning` and `cut` lines of budget.py); weekly reading: those lines of the window by role; only when they name a builder, also the count of DoD runs after the last edit in the transcripts of up to 3 such builders (the file as in K2, by the `handle:` of the last `role:builder` dispatch line of the cap line's task): `grep -oh '"id":"toolu_[^"]*","name":"[BEPW][A-Za-z]*","input":{.\{0,300\}' <file>` prints the calls in order, and the calls below the last edit that run the DoD command are counted, one id once; more than one is a finding; a file absent or unreadable is named and the read ones are counted; no builder line in the window is said in one line and is no finding (tool: `python -B measure/tools/calibration.py --since <last reading> journal` prints the cap lines by role; the DoD runs in transcripts have no tool but the grep above)
```

Why: the cap-line half is read every week already; the dear half is now owed only when a builder reached a cap, and the row says how to count it.

### K8

Old:

```
first catcher: the Lead by hand, the Q1-Q12 walk; weekly reading: 2 accepts of the window whose note holds `fixes checked by Lead`; the fix diff from the `reviewed:` sha to the accepted head adds no function, branch, state or write path; one that does is a `defect_found` against that accept (tool: `python -B measure/tools/calibration.py --since <last reading> journal` prints the accepts with `fixes checked by Lead`; the fix diff has no tool)
```

New:

```
first catcher: the Lead by hand, the Q1-Q12 walk; weekly reading: one accept of the window whose note holds `fixes checked by Lead`, the newest one with both shas in this clone: `git diff <reviewed> <accepted> -- <the task's owns>`, where `<reviewed>` is the `reviewed:` sha of the critic dispatch behind the verdict file the note names (the file's head names the critic's task or the commit; that task's `dispatch` line holds the token) and `<accepted>` is the `head` in the accept line's stored witness, or with no witness the sha its note names; the fix diff adds no function, branch, state or write path; one that does is a `defect_found` against that accept; no accept with a fix round in the window, or none with both shas, is said in one line and is no finding (tool: `python -B measure/tools/calibration.py --since <last reading> journal` prints the accepts with `fixes checked by Lead`; the fix diff is read by hand)
```

Why: one sample instead of two, and the row now says where the two shas stand. The critic usually has a task id of its own, so the `reviewed:` token is not on the accepted task (seen: accept of t-10788IMT, critic t-10789IMT, `reviewed:c7e815f1`). The owns keep a merge of main out of the diff.

### K18

Old:

```
weekly, over the window's free records on route `work_checked` (`.light-factory/free/r-*/plan.json` of measured runs): count plans with `true` lacking `test_page` in `executor_pages` or in every group (0 while T1 holds), plans with the field absent, and plans with `false` whose request asks to test or check how a product behaves, judged by the calibrating agent against `request.md` (a request only to write or fix automated tests is rightly false, L-502LOQ); a non-zero third count is a finding against L-497LOQ; also count plans with `tests_product` and `person_sees` true lacking `view_page` in `executor_pages` or in every group (0 while T1 holds), plans with `tests_product` true and `person_sees` absent, and plans with `person_sees` false whose request's subject has a screen, page, message or document a person sees, judged against `request.md` (a finding against L-504LOQ)
```

New:

```
the window's free records on route `work_checked` are read by the operator of each measuring run, that run's own when it ends (`.light-factory/free/r-*/plan.json` in the run's project): count plans with `true` lacking `test_page` in `executor_pages` or in every group (0 while T1 holds), plans with the field absent, and plans with `false` whose request asks to test or check how a product behaves, judged by the operator against `request.md` (a request only to write or fix automated tests is rightly false, L-502LOQ); a non-zero third count is a finding against L-497LOQ; also count plans with `tests_product` and `person_sees` true lacking `view_page` in `executor_pages` or in every group (0 while T1 holds), plans with `tests_product` true and `person_sees` absent, and plans with `person_sees` false whose request's subject has a screen, page, message or document a person sees, judged against `request.md` (a finding against L-504LOQ); the run's `measure/runs/<date>-<run>/README.md` gets one line `K18: <plans read>; <the six counts in this order>`, an unreadable plan named; weekly reading: `grep -H '^K18:' measure/runs/*/README.md`, the lines of the window's runs cited and their findings taken; a run of the window with no such line is named; no measuring run in the window is said in one line and is no finding
```

Why: the records lie in the run's own project, outside this repository, and the operator has them and the request at hand when the run ends.

### K19

Old:

```
weekly, over the window's free records on routes `work` and `work_checked` (`.light-factory/free/r-*/{plan.json,work.json,checks/*.md}` of measured runs): count account entries with `looks` 1 or more whose target no row of that tester names (`work.json` `done` result or evidence; `checks/<n>.md` rows), and judge each plan's `targets` against `request.md` for parts of the asked scope the list lacks; a non-zero count or a short list is a finding against L-500LOQ
```

New:

```
the window's free records on routes `work` and `work_checked` are read by the operator of each measuring run, that run's own when it ends (`.light-factory/free/r-*/{plan.json,work.json,checks/*.md}` in the run's project): count account entries with `looks` 1 or more whose target no row of that tester names (`work.json` `done` result or evidence; `checks/<n>.md` rows), and judge each plan's `targets` against `request.md` for parts of the asked scope the list lacks; a non-zero count or a short list is a finding against L-500LOQ; the run's `measure/runs/<date>-<run>/README.md` gets one line `K19: <records read>; <entries with no row>; <short lists>`, each short list with what it lacks, an unreadable record named; weekly reading: `grep -H '^K19:' measure/runs/*/README.md`, the lines of the window's runs cited and their findings taken; a run of the window with no such line is named; no measuring run in the window is said in one line and is no finding
```

Why: as K18.

### PR1

Old:

```
first catcher: her moves of agents' priorities in the pane or by her word, read by the Lead; weekly reading: the window's history entries with field priority whose note names her word or the pane, on a record whose earlier priority entry was an agent's: the count, the share of the window's agent priorities, and the moves (P3->P1 ...); a share above 1 in 5, or a move across two steps, is a finding against the W-576MQX questions; when she moved none: the share of the window's agent priorities holding one value, above 4 in 5 a finding (tool: none yet)
```

New:

```
first catcher: her moves of agents' priorities in the pane or by her word, read by the Lead; weekly reading: the window's history entries with field priority whose note names her word or the pane, on a record whose earlier priority entry was an agent's: the count, the share of the window's agent priorities, and the moves (P3->P1 ...); a share above 1 in 5, or a move across two steps, is a finding against the W-576MQX questions; when she moved none: the share of the window's agent priorities holding one value, above 4 in 5 a finding; a window with no entry prints zeros and is no finding (tool: `python -B measure/tools/calibration.py --since <last reading> priority` prints the count, the moves and the largest share on one value, from forge/worklist.yaml)
```

Why: the reading was well defined and only its tool was missing; the thresholds stay.

## 3. The two role-file lines

`.claude/agents/critic.md`, the bullet "A critic writes only its one handoff file". Old:

```
not the handoff-only rule; discipline; no detector: calibration row K2 cannot be read as written)
```

New:

```
not the handoff-only rule; discipline; detector: calibration row K2, the Write and Edit paths in transcripts)
```

`.claude/agents/designer.md`, the bullet "The designer writes nothing but the one draft file". Old:

```
(the intended gate; discipline; no detector: calibration row K2 cannot be read as written)
```

New:

```
(the intended gate; discipline; detector: calibration row K2, the Write and Edit paths in transcripts)
```

The rest of both bullets stays. Each file grows by 12 bytes. The worker rules share a ceiling of 50,000 bytes (`forge/budgets.json`, `rules_worker`); room not measured, estimate: run `wc -c CLAUDE.md .claude/agents/*.md`.

## 4. The PR1 reader (specification, not code)

- Owner of the check: data (code). It counts; the reader of the calibration judges.
- Command: `python -B measure/tools/calibration.py [--root D] --since <ISO time> priority`, a new part beside `journal`, `rejects`, `git`, `transcripts`; `all` includes it. The docstring gets one line for it.
- Reads: `forge/worklist.yaml` under the root, through `worklist.read_store(root)`, never a second parser. The store keeps an entry per priority change: `{"date", "from", "to", "note": "priority by <source>", "field": "priority"}`; all 421 lines that hold such an entry match this form.
- Rules:
  1. A record's priority entries are its `history` entries with `field` `priority`, put in order of `date` first (a merge can reorder history, D-48HOU).
  2. The source is the note after `priority by `. A `W-` id (`worklist.WID_RE`) or `pane <time>` (`worklist.PANE_RE`) is hers; any other source is an agent's.
  3. In the window: `date` not before `--since`.
  4. Agents' priorities: agents' entries in the window whose `to` is a value, counted by value.
  5. Her move: an entry of hers in the window whose previous entry on the record, of any date, is an agent's, and whose `to` differs from its `from`. Her first priority on a record and her repeat of the same value are no moves.
- Prints one line, exit 0. With no entry in the window, or no work list at all, it prints zeros:

```
PR1: priority entries in the window: 0 | by agents: 0 {} | her moves of agents' priorities: 0 of 0 [] | most on one value: none
```

- A list that cannot be parsed: `PR1: unmeasured: <the store's error>`, exit 0, as the `git` part does.
- Test case, in `forge/tests/test_calibration.py`, `--since 2026-12-16T00:00:00Z`, five records:

| record | priority entries, in stored order |
|---|---|
| L-1 | 2026-12-16T10:00:00Z, none to P1, by session `aaaa` |
| L-2 | 2026-12-17T10:00:00Z, P1 to P3, by `W-9`; then 2026-12-10T10:00:00Z, none to P1, by session `aaaa` (stored out of order, the older one before the window) |
| L-3 | 2026-12-16T11:00:00Z, none to P2, by `pane 2026-12-16T11:00:00Z` |
| L-4 | 2026-12-16T12:00:00Z, none to P2, by session `bbbb` |
| L-5 | 2026-12-16T13:00:00Z, none to P1, by session `bbbb`; and a state entry with no `field` |

  Expected output, counted by hand from the table:

```
PR1: priority entries in the window: 5 | by agents: 3 {'P1': 2, 'P2': 1} | her moves of agents' priorities: 1 of 3 ['L-2 P1->P3'] | most on one value: P1 2 of 3
```

  The same list with `--since 2027-01-01` prints the zero line above.
- Size, estimate: about 25 nonblank lines of code and 25 of test.
- Live control for the acceptor: with `--since 2026-12-15T00:00:00Z` on today's list the line should name two moves P1->P3, on the records whose entries cite W-655LOQ and W-687IMT.

## 5. Edits beyond D-91CWD's list (questions 1 and 4)

`forge/COORDINATOR.md`, Measuring runs, a new last bullet:

```
- When a measuring run of the factory ends, its operator reads calibration rows K18 and K19 over the run's free records and writes their counts into the run's `measure/runs/<date>-<run>/README.md`, one line `K18: ...` and one line `K19: ...`. (discipline; detector: the weekly reading of those rows)
```

It shares a ceiling of 63,187 bytes with `forge/BOOT.md` (`rules_coordinator`); room not measured, estimate: run `wc -c forge/COORDINATOR.md forge/BOOT.md`.

`forge/mechanisms.json`, row `gate:T1`, field `detector`. Old: `and the calibrating agent judges each plan list against request.md (W-631LOQ)`. New: `and the run's operator judges each plan list against request.md (W-631LOQ)`.

## 6. Every place that cites these rows or the changed words

| place | what it cites | after the change |
|---|---|---|
| `.claude/agents/critic.md`, `.claude/agents/designer.md` | K2 "cannot be read as written" | changes, section 3 |
| `forge/mechanisms.json`, `forge/tools/journal.py` | K2 "reads a reviewer's edits with journal.py as its first catcher" | unchanged, still true |
| `forge/mechanisms.json`, `forge/caps.json`, `forge/hooks/budget.py`, `forge/tools/trim.py` | K5 "repeated verification runs", "cap_warning and cut lines as its first catcher", "the count of DoD runs" | unchanged, still true |
| `forge/mechanisms.json`, `gate:T1` | the L-497LOQ row and the K18 extension: "the window's free records", the six counts, "judged against request.md" | those words are kept; its last clause on K19 changes, question 4 |
| `forge/mechanisms.json`, `gate:T2`, `gate:T3` | K19 "counts account entries with looks of 1 or more whose target no row of that tester names" | unchanged, words kept |
| `forge/mechanisms.json`, `ci:worklist`, `forge/tools/worklist.py`, `forge/worklist.yaml` | PR1 "the owner's moves of agents' priorities" | unchanged, still true |
| `forge/mechanisms.json`, `measure/tools/calibration.py` | the tool's own row, its size "at merge" | unchanged |
| `forge/COORDINATOR.md`, Acceptance, the fix-round bullet | "detector: calibration rows K6, K8" | unchanged |
| `measure/tools/calibration.py` | docstring and output lines for K5 and K8 | docstring gains the PR1 part; K8 only by question 3 |
| `forge/tools/retro.py`, `session_counts_tx` docstring | K5 among the transcript rows | unchanged |
| `forge/calibration.md`, the paragraphs under the table | the list of new rows with PR1; the readings 1 to 3 with K2, K5 and the unread rows | unchanged, history |
| `forge/worklist.yaml`; the calibration reports; the rule-texts draft and its two reviews of 20261224 | K2 "cannot be read as written" | unchanged, history |

`forge/rule-cuts.json` covers `forge/calibration.md`, `forge/COORDINATOR.md` and the role files, so the commit may owe rule-cut lines: run `python -B forge/tools/rule_cuts.py` before the push.

## 7. What a reading does in the cases the rows meet

| case | what happens |
|---|---|
| no critic or designer transcript, no builder cap line, no accept with a fix round, no measuring run | one line in the reading, no finding (in each row's text) |
| a transcript absent or unreadable | named, the read ones counted (K2, K5) |
| a cloud host, which has no local transcripts | the same line: files absent, none read |
| a K8 sha no longer in the clone | the next accept is taken; none left: one line |
| a README without the line | named; whether it is a finding is question 2 |
| no priority entry in the window | zeros, exit 0 |

## 8. Small choices closed by the designer

- K2 allows paths inside a scratchpad folder: `CLAUDE.md` lets a worker keep a scratch folder, and a critic of the sample wrote a probe there.
- K2 and K5 take the newest transcripts and up to three builders; D-91CWD gives the numbers for K2 only.
- K8 takes the newest accept with both shas, so that the sample is not chosen by its result.
- The K18 and K19 lines begin with the row's name, so one grep finds them.
- PR1 keeps its thresholds; the tool prints counts and leaves the finding to the reader.

## 9. Other rows with the same defect (reported, not reworded)

- 51: "the told-before-work walk of the window" names no carrier, no count and no finding.
- B1: names no command for the page's first size and no carrier for "owner repeats".
- K20: the half "cases where the owner said we already discussed it" names no carrier.
- 6 and 18(e): one half each is marked as having no tool (the acceptor's tier; the repeated-kind share), with no way to read it by hand.

## 10. What was measured and what was not

No shell in this role: no command of the new rows was run as written, so all of them are `estimate, not verified`. What stands behind them:

- Transcripts: a Glob found the files of three critic handles of the journal at `C:/Users/i_mas/.claude/projects/C--QAFactory-forge2-repo/<session>/subagents/agent-<handle>.jsonl`; the road is the one of `forge/tools/band.py::transcripts` (with `CLAUDE_CONFIG_DIR` set, that folder replaces `~/.claude`).
- K2's pattern, in the search tool's own syntax, printed the Edit paths of one transcript, also where `replace_all` stands before `file_path`. A search over three critic transcripts showed two that wrote only their review and one that also wrote a scratchpad probe. One call appears on two lines with one id.
- K2's `handoff:` line was found in the first line of a critic transcript.
- K5's pattern printed a builder's Bash calls with ids, in order; there `{.\{0,300\}` was tried with a shorter limit.
- K8: in session 81c55668, 14 of 15 accepts with `fixes checked by Lead` hold a witness `head`; the chain to the critic's `reviewed:` was walked for one accept, t-10788IMT. The `git diff` was not run.
- K18, K19: `plan.json` files lie under `C:/QAFactory/mybooks-runs/.../.light-factory/free/r-*/`; one was searched and holds `route`, `tests_product`, `person_sees`, `targets`, `executor_pages`. Five run folders hold a `README.md`; many hold only `notes.md` or `result.md`, so a run that needs the lines needs a README.
- PR1: the entry form was searched over the whole work list; five entries are hers, two of them moves of an agent's priority.

Commands for the Lead to run once before the commit: the K2 and K5 greps on one transcript each in Git Bash, and the K8 `git diff c7e815f1 <head of the accept line of t-10788IMT>`.

Read: the recon t-10965CWD; `forge/calibration.md`; `measure/tools/calibration.py`; `forge/tests/test_calibration.py`; parts of `forge/tools/worklist.py`, `band.py`, `retro.py`, `journal.py`; `forge/COORDINATOR.md` (Acceptance, Measuring runs, Cost of a mechanism); `forge/mechanisms.json` by search; `forge/budgets.json`, `forge/rule-cuts.json` by search; the READMEs of two runs. `Память:` search not made: the brief rests on the recon and D-91CWD.
