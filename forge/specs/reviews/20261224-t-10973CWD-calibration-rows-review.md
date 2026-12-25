# Review of the draft of six calibration rows (t-10973CWD; critic t-10981CWD)

Reviewed: `forge/specs/20261224-calibration-rows-draft.md` at db1ac19b, against D-91CWD. Read as a plan and as wording. Every new command was run once on this repository's real data, read-only.

calibration rows draft: blocker -- 5 blocking (F1 to F5), failure_class: capability (the designer had no shell); the exact texts below close all five

## Verdict lines

- K2: blocker -- the greps work; the choice of transcripts takes running workers and cloud ones, and "neither the handoff" makes false findings (F1)
- K5: blocker -- the row opens the wrong builder's transcript in 5 of 7 real cases, and its "last edit" misses edits made through the shell (F2)
- K8: blocker -- on the two newest accepts that have both shas the command compares two unrelated states (F3)
- K18: blocker -- the weekly grep cannot see a run that has no README or no line (F4)
- K19: blocker -- as K18 (F4)
- PR1 row text: fit
- PR1 reader specification: fit_with_fixes -- buildable, the expected output reproduces; one branch untested, two orders unnamed, the fixture form not said (F6)
- critic.md line: fit
- designer.md line: fit
- section 5, COORDINATOR.md bullet: fit_with_fixes -- follows F4's wording (F5)
- section 5, gate:T1 edit: fit
- old texts equal their carriers: fit -- 8 of 8 found exactly once
- names, precedent cells, cited words, ceilings: fit
- readers (section 6): fit -- searched again, no reader missing
- One road: fit -- forge texts only; no language, project or case enters a shared mechanism
- Factory node: n/a -- no `factory/` path is touched, so no `project differs:` or `free agent:` answer is owed
- VARIETY: fit -- the draft carries `variety: none` with its reason; no unknown value stops a stage
- otherwise: blocker -- tried: builder redispatched after its cap (K5, wrong file); edit through the shell (K5, no last edit); witness taken in another tree (K8, false diff); run folder with only `notes.md` (K18, K19, unseen); header kept in a file (K2, false finding); unreadable work list (PR1, `unmeasured`, fine)
- DUPLICATION AND CONSISTENCY: none found: the reader goes through `worklist.read_store`, `WID_RE`, `PANE_RE`; `grep -n "priority by" forge/tools/worklist.py` shows no existing counter
- CODE QUALITY: none found: no code in the draft; my trial of the specification is 21 nonblank lines with no deep nesting
- Tests: fit_with_fixes -- the case kills "no sort by date" and "previous entry only inside the window"; it does not test her entry after her own (F6)
- Architecture: fit -- no AR-n touched; the K18/K19 line gains a producer (the operator) and a reader (the weekly grep), both named
- class completeness: axes walked: which transcript or sha is chosen, absent file, other host, shell in place of a tool, folder with no file, empty window; neighbours: all six rows plus the rows of section 9
- probe: none -- a plan gate, no new behaviour in code

## Findings

**F1, K2, blocks.** Surface: how the transcripts are chosen and what is allowed.
(a) "The newest dispatch lines" are workers still running: at my first run the three newest designers (t-10974CWD, t-10975CWD, t-10978CWD) had written nothing, which reads as clean. (b) Since 2026-12-15, 337 of 466 critic and 75 of 96 designer handles have no file here (cloud sessions), so the newest three can all be absent while others are readable. (c) 18 critics have no `handoff:` in the transcript's brief, because it only names a header file; 16 of them wrote their own review and the row would call each a finding. Designer t-10945IMT had a `handoff:` line naming no file. The grep itself is right: on 150 transcripts it missed no Write or Edit path and added none.

**F2, K5, blocks.** Surface: which file, and what an edit is.
(a) "The last `role:builder` dispatch line of the cap line's task" is often the next worker. Since 2026-12-23, 5 of 7 builder cap lines (t-10829IMT, t-10897IMT, t-10913IMT, t-10957IMT, t-10956IMT) lead to a different transcript than the capped one. (b) Builders edit through the shell. The capped builder of t-10956IMT has no Edit or Write call at all, so "the calls below the last edit" is undefined; the one of t-10957IMT has its last Write at call 17 of 44 and several heredoc edits after it, so runs between edits would count as repeats. (c) A DoD holds several commands; the row does not say whether the count is per command. (d) The tool prints counts by role with no task, so the row needs a command that prints the task.

**F3, K8, blocks.** Surface: the accepted sha.
The witness `head` is the head of the tree where the command ran. For t-10932IMT and t-10928IMT that is the main checkout; the head is not a descendant of the reviewed sha (`git merge-base --is-ancestor` exits 1). The t-10932IMT diff then shows 7 files, +36 -760: the branch's work as deletions. The Lead would read a false diff as the fix. Also, "the task's owns" fails three ways: two accepts since 2026-12-20 have no owns on a `prepare` line; entries carry ` (new)`, which as a path matches nothing; and a fix beyond the owns (t-10900IMT names three such files) is hidden, though it is what the row looks for. The branch's own commits give the paths without the owns.

**F4, K18 and K19, blocks.** Surface: the list of the window's runs.
`grep -H '^K18:' measure/runs/*/README.md` runs (exit 1, no line yet) but shows only READMEs with a line. Of 21 run folders since 2026-12-15, 4 have a README; the rest hold `notes.md`, another file or none. The row says "a run with no such line is named", but no step lists the runs, nor separates runs of the factory from others (`20261223-calibration-3`, `20261223-memory-rule`). Also K18's line gives counts with no request ids, so a finding cannot be opened, and one README covers several projects (release-1.2.0: cut-3, story-3, cut-4).

**F5, COORDINATOR.md bullet, blocks with F4.** It must say that the README is made when absent and that the line is written also with zeros; otherwise the detector has no input.

**F6, PR1 reader, fix before merge, does not block.** (a) Rule 5 excludes her entry after her own; no row of the case tests it, so a reader that ignores it passes. (b) The order inside `{...}` and the choice on equal counts are not said. (c) `read_store` refuses a list without `"schema": "worklist/1"` and records without `kind, topic, text, source, created, state`; a weaker model would lose a round on this.

## Exact wording

K2, new last cell:

```
first catcher: `journal.py --event accept` prints the paths beyond the owns (L-95 item 3); weekly reading: the Write and Edit paths in three critic and three designer transcripts of the window: `grep -h '"event": "dispatch".*role:critic handle:' logs/journal/*.jsonl` piped to `sort`, then the same with `role:designer`; from the newest line up, the first three whose task has a later `return`, `accept` or `reject` line and whose file `~/.claude/projects/*/*/subagents/agent-<handle>.jsonl` is on this computer; on each file `grep -oh -e '"name":"Write","input":{.\{0,40\}"file_path":"[^"]*"' -e '"name":"Edit","input":{.\{0,40\}"file_path":"[^"]*"' <file>` (one call can print twice); a path that is neither named by the `handoff:` or `owns:` line of that worker's brief (its first message, or the header file that message names) nor inside a scratchpad folder is a finding; a transcript whose header file is gone is named and the next one is taken; the read ones and those passed over for no file are counted; no critic or designer transcript in the window is said in one line and is no finding; a write through the shell is not seen (tool: none, the greps above)
```

K5, new last cell:

```
first catcher: the worker's cap (`cap_warning` and `cut` lines of budget.py); weekly reading: those lines of the window by role; only when they name a builder (`grep -h '"event": "c[a-z_]*".*role:builder' logs/journal/*.jsonl` prints them with their tasks), also the count of DoD runs after the last edit in the transcripts of up to 3 such builders, the newest first: the file as in K2, by the `handle:` of the newest `role:builder` dispatch line of that task that is not later than the cap line; `grep -oh '"id":"toolu_[^"]*","name":"[BEPW][A-Za-z]*","input":{.\{0,1500\}' <file>` prints the calls in order, one id counted once; the last edit is the last Edit or Write call or the last shell call that writes a file of the work (a heredoc, a script, `sed -i`), whichever is later; one command of the brief's DoD run more than once below it is a finding; a file absent or unreadable is named and the read ones are counted; no builder line in the window is said in one line and is no finding (tool: `python -B measure/tools/calibration.py --since <last reading> journal` prints the cap lines by role; the DoD runs in transcripts have no tool but the grep above)
```

K8, new last cell (both forms, question c):

```
first catcher: the Lead by hand, the Q1-Q12 walk; weekly reading: one accept of the window whose note holds `fixes checked by Lead` or `fixes checked by Architect`, the newest one with both shas in this clone and `git merge-base --is-ancestor <reviewed> <accepted>` exit 0: `git diff <reviewed> <accepted> -- $(git log --first-parent --no-merges --name-only --format= <reviewed>..<accepted>)`, run at the root of the repository, where `<reviewed>` is the `reviewed:` sha of the critic dispatch behind the verdict file the note names (the file's head names the critic's task or the commit; that task's `dispatch` line holds the token) and `<accepted>` is the `head` in the accept line's stored witness, or, with no witness or a head that is no descendant (a witness run in another tree), the sha its note names; an empty path list is no fix diff and the next accept is taken; the fix diff adds no function, branch, state or write path; one that does is a `defect_found` against that accept; no accept with a fix round in the window, or none with both shas, is said in one line and is no finding (tool: `python -B measure/tools/calibration.py --since <last reading> journal` prints the accepts with either form; the fix diff is read by hand)
```

K18: in the draft's new cell replace everything from `the run's `measure/runs/` to the end with:

```
the run's `measure/runs/<date>-<run>/README.md` (made when absent) gets one line `K18: <plans read>; <the six counts in this order>`, over all projects of the run, each non-zero count with its request ids, an unreadable plan named, zeros when no plan took the route; weekly reading: `ls -d measure/runs/*/` for the folders dated in the window and `grep -H '^K18:' measure/runs/*/README.md` for their lines: the lines are cited and their findings taken; a folder whose notes tell of a free request done by the factory and which has no such line is a finding (a run that ended before this row's commit of 12.2026 is only named); no measuring run of the factory in the window is said in one line and is no finding
```

K19: the same replacement, with the line form and grep of K19:

```
the run's `measure/runs/<date>-<run>/README.md` (made when absent) gets one line `K19: <records read>; <entries with no row>; <short lists>`, over all projects of the run, each entry and short list with its request id and what it lacks, an unreadable record named, zeros when no record took the routes; weekly reading: `ls -d measure/runs/*/` for the folders dated in the window and `grep -H '^K19:' measure/runs/*/README.md` for their lines: the lines are cited and their findings taken; a folder whose notes tell of a free request done by the factory and which has no such line is a finding (a run that ended before this row's commit of 12.2026 is only named); no measuring run of the factory in the window is said in one line and is no finding
```

COORDINATOR.md, Measuring runs, the last bullet:

```
- When a measuring run of the factory ends, its operator reads calibration rows K18 and K19 over the free records of all its projects and writes one line `K18: ...` and one line `K19: ...` into the run's `measure/runs/<date>-<run>/README.md`, made when absent, zeros included. (discipline; detector: the weekly reading of those rows)
```

PR1 specification, section 4: add to L-3 a second entry, `2026-12-17T11:00:00Z, P2 to P1, by W-9`; the expected line then begins `PR1: priority entries in the window: 6` and is otherwise unchanged. Add to the rules: "values print in the order P1, P2, P3; on equal counts the first of them is `most on one value`". Add to the test: "the list has `\"schema\": \"worklist/1\"` and each record the fields kind, topic, text, source, created, state".

## The four questions (recommendations; the decision is the Lead's or the Architect's)

1. (a) Add the bullet, in the wording above. Without it the operator never meets the duty.
2. (b) A finding for runs that end after this commit, only named before it; written into K18 and K19 above. D-91CWD asks to cite the READMEs or say that no run stood, so a silent third case must cost something.
3. (c) Take both forms, in the row and in `calibration.py`: `re.search("fixes checked by (Lead|Architect)", note(r))`, and the printed label. 5 accept lines hold the Architect's form. Add one Architect accept to the test of the `journal` part.
4. (d) Make the edit in the same commit: the old clause stands exactly once in `forge/mechanisms.json`, and after D-91CWD it is untrue.

## Is the PR1 reader buildable by a weaker model

Yes, with F6. Input, rules, output line and the failure line are complete. I built it from the specification alone in 21 nonblank lines (estimate 25: right). On the draft's table it printed the draft's expected line character for character, and the zero line with `--since 2027-01-01`. The live control holds: since 2026-12-15 it names two moves, L-371JGZ and L-510LOQ, both P1->P3. With no work list it prints zeros; with a broken one, `unmeasured`.

## Seam and class notes

- Section 9 of the draft (not reworded): the claim holds for row 51, B1 and K20's second half. For rows 6 and 18(e) it holds as "no tool"; "no way to read it by hand" is too strong, since `by` stands on the accept line and the calls stand in the transcripts. These five need a node with an owner, opened by the coordinator; the draft only reports them.
- Bytes with the draft's texts: `forge/calibration.md` 35,049 to 37,811 (no ceiling); `CLAUDE.md` with the role files 45,599 to 45,623 of 50,000; `forge/COORDINATOR.md` with `forge/BOOT.md` 61,296 before the bullet, of 63,187. With the texts above: `forge/calibration.md` 39,329; COORDINATOR.md with BOOT.md 61,630.
- The commit owes the rule-cut check: `python -B forge/tools/rule_cuts.py`, not run by me (there is no diff yet).

## Spot-checks

- Old texts: byte count of each old block in its carrier, main checkout and arch-1224: 1 each; for the six rows it is the whole last cell. No `|` in any new cell.
- Cited words: every row of `forge/mechanisms.json` naming K2, K5, K8, K18, K19 or PR1 was printed and compared; the words stay, except gate:T1's clause on K19 (question 4).
- The designer's claims: 5 Architect accepts, reproduced; K8 example t-10788IMT, diff c7e815f1..f7ec3dd4 runs, 24 files, +124 -208, a descendant; five READMEs, reproduced; priority entries all match the form (439 today).
- K2 control: true paths parsed from the JSON against the grep, 150 transcripts, 0 missed, 0 extra.

## Trail

Read: the draft whole; D-91CWD; `forge/calibration.md` whole; `measure/tools/calibration.py` whole; `forge/tests/test_calibration.py` to the git part; `forge/tools/worklist.py::read_store`; `forge/tools/band.py::transcripts`; `forge/budgets.json`; `forge/rule-cuts.json`; `forge/COORDINATOR.md`, Measuring runs to Package changes; the READMEs and notes of two runs.

Ran, each once as written unless said:

- K2 grep on t-10971CWD, t-10979CWD, t-10970IMT: ran; one path each, the handoff, printed twice. On the three newest designers: no output. With my selection: three critics and three designers, each only its handoff file.
- K5 grep on t-10932IMT: ran, 85 lines (78 with the limit of 1500, the same unique ids: a second print of one call is swallowed); after the last edit `go vet` with `go test` once, `ci.py --local` twice: a finding under the per-command wording. On t-10957IMT and t-10956IMT the row's own choice opened a later builder, with no Edit or Write call.
- `python -B measure/tools/calibration.py --since 2026-12-23T00:00:00Z journal`: `K8: accepts with 'fixes checked by Lead': 9`; `K5: ... ('cap_warning', 'builder'): 6 ... '?': 10`.
- K8 as written: newest t-10958IMT names no file and has no witness; t-10932IMT 7a03bce0..2fe21a14: 7 files, +36 -760, not a descendant; t-10928IMT 80046593..1b08a0f1: not a descendant (its note's 40538061 is one: 4 files, +11 -11). With my wording, t-10914IMT 278ee452..e9601175 is also a descendant: 8 files, +35 -30.
- K18 on the plans of cut-3 and story-3: `work_checked`, both flags true, `deep-look` and `manual-pass` in `executor_pages`: counts 0. All 50 `work_checked` plans under mybooks-runs with `tests_product` true have `deep-look` in `executor_pages`; one has it false. K19: `targets` with `looks` stand in `work.json`, rows in `checks/<n>.md`; readable, the match is a judgment; I did not count it over a whole run.
- `grep -H '^K18:' measure/runs/*/README.md` and the K19 one: exit 1, no line.
- PR1: my trial reader in the scratchpad, never in the tree.
- CI: none, no branch diff to judge.
