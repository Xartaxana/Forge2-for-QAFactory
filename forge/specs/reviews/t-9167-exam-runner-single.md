# Code review t-9167 (L-81): the exam runner for the single exam

critic: t-9167 · gate: diff · change: `git diff a703bea..722c3bb` (5 files) · spec: forge/specs/20261201-exam-runner-single.md r2 with its plan reviews t-9163-exam-runner-single-plan.md and -plan-2.md · hand-back: scratchpad/handback-t-9167.txt · scratch: scratchpad/t-9167-2

verdict: fit_with_fixes -- 0 blocking, 6 non-blocking findings (1 to 6), each with its exact fix for this round

item 1 (model of a run): fix: finding 5 (a family name in another case passes)
item 2 (score without old): fix: findings 2 and 3 (a spec guard that does not hold; a docstring that still says old)
item 3 (ruler): sound
item 4 (due): sound
item 5 (data rows): sound
item 6 (judge): sound
item 7 (EXAMS.md): fix: finding 4 (two sentences claim more than the code does)
item 8 (committed bytes): fix: finding 1 (run's check_packets is pinned by no test: mutant D survives)
tests: fit_with_fixes -- 5 scratch mutants, 4 killed, 1 survived (finding 1); expected values come from the spec's items and section 7; no duplicate row; the section-4 rows are unchanged
duplication and consistency: none found: grepped `["judge"]|get("judge")` (one reader, seeded.py::unsure_line; positive control: the grep found it), the packet byte source (packet() is the one source; build digests copy_task's pairs), the copies_root check (moved into check_copies, one caller each for preflight and judge), the arm order (ruler's `order` uses the same (REFERENCE, CANDIDATE, CONTROL) tuple as shown)
code quality: none blocking: new functions run_model 11 lines, packet 8, check_packets 5, judge 14, reference 2, ruler 14, unsure_line 2, same_model 2; nesting at most 2; no dead parameter; one lying docstring (finding 3)
one road: no exclusion: family names are a data row (`launch.family_names`, default none); same_model reads the alias form of the one file it parses (role_model reads `.claude/agents/<role>.md`, the harness's own agent format), no branch on a project or language
variety: an unknown never becomes a pass: a run with neither old nor bare keeps old and reads unmeasured; an arm with no measured row prints `model unmeasured`; an unreadable sets.yaml refuses by name
class completeness: walked the surfaces of each finding: the family-name check (empty, blank, case, number, null, absent role, broken file); the packet bytes (8 file forms below plus no-HEAD and a blob added under autocrlf); the score reading (6 ways in, majority and all, a row with no kind, three arms); the EXAMS sentences of every changed line
probe: none -- no runner with `--root` in forge 2; the dispatch's edge 7 mutants ran on a byte copy of the tree in scratch (scratchpad/t-9167-2/m, from `git archive 722c3bb forge measure`), never in the worktree, with an unmutated control run beside them

## Findings

1. Item 8, tests (non-blocking). No test pins that `run` reads every packet before `Exam`. Mutant D (`check_packets(a.root, role, keys)` -> `pass`) survived 37 rows (refusals, run_model, two_arms, committed_bytes). Failure scenario: with that line gone, a task.md changed after its commit refuses inside build, after `residual.txt` made the result folder; a folder without finished.txt is left and `score` refuses the latest exam. That is the outcome item 8 meant to prevent. Fix: add after test_examinee_gets_committed_bytes in forge/tests/test_seeded.py:
   ```python
   def test_a_changed_packet_refuses_the_run(world, capsys):
       tmp, doc = world
       root = lay(tmp, doc, name="dirty")
       for args in (("init", "-q"), ("add", "-A"), ("commit", "-q", "--no-verify", "-m", "x")):
           git(root, *args)
       seeded.put_file(root, seeded.SETS_REL + "/critic/T1/task.md", b"changed\n")
       assert seeded.main(["run", "--set", "critic", "--root", root]) == 2
       assert "task.md: differs from its commit" in capsys.readouterr().out and not os.path.isdir(os.path.join(root, seeded.RUNS_REL))
   ```
   I ran it on the scratch copy: green on the unmutated code (`1 passed`) and it kills mutant D (`outcome: killed`, the result folder exists).
2. Item 2, the spec (non-blocking; the code shows the plan wrong). Section 3, way 5 names `--rule majority` as a guard. It is not one: bare `missed unmeasured` against new `caught caught` gives GAIN under `majority` as well as `all` (probe E2, `5 majority ... | GAIN | ... bare 0/1 caught`), because majority counts only measured catches (0 caught to 1 missed). Fix, spec section 3 way 5: replace "Guard: the line's `k/n` and `--rule majority`." with "Guard: the line's `k/n` (bare `0/1` beside new `2/2`) and the adaptive repeat, which runs bare a third time; `--rule majority` reads it `missed` too."
3. Item 2, code (non-blocking, a lying docstring). seeded.py::mismatch still reads "the measured old and new runs of a task must be equal". Since this diff it compares the reference (bare when old is absent) with new. Fix: replace "the measured old and new runs of a task" with "the measured reference (seeded.py::reference: old, else bare) and new runs of a task".
4. Item 7, EXAMS.md section 6 (non-blocking; a sentence claims more than the body checks). (a) "a family name is refused": the code refuses only names in `launch.family_names` (probe E4: `--model opus, no key -> 'opus'`). Fix: "a family name listed in arms.yaml `launch.family_names` is refused". (b) The Committed bytes bullet says the packet "is read from `HEAD` ... whatever the checkout's line endings". An untracked packet file, or a task folder outside a repo, goes in as it is on disk (probe E1: `input/untracked.txt packet=b'u\r\nv\r\n'`). Fix: append "A packet file git does not track, or a task folder outside a repo, goes in as it is on disk."
5. Item 1, code (non-blocking; the encoding/case neighbour of the family-name check). `--model Opus` passes while `opus` is refused (probe E4: `--model Opus (case), key -> 'Opus'`). The run is then launched and paid, and arm.py marks it `unmeasured: model` because the requested id differs from the reported one (estimate, not verified: whether the harness takes `Opus` as the alias). This is the error item 1 exists to prevent. Fix, seeded.py::run_model: replace `model in doc["launch"].get("family_names", [])` with `model.strip().lower() in [f.lower() for f in doc["launch"].get("family_names", [])]`. The isinstance test before it short-circuits a non-string. Add one RUN_MODEL row: `(["--model", "Opus"], None, {"family_names": ["opus"]}, 2, "not an exact model id", None)`.
6. Architecture naming (non-blocking). The diff touches AR-27/AR-28 (an unknown never passes): reference() never puts bare in place of an old arm that has rows, an unmeasured side stays `unmeasured`, and the ruler prints `model unmeasured`. The commit message names no AR-n. Fix: the fix-round commit message carries the line "AR-27/AR-28: an unmeasured side stays unmeasured; reference() keeps old when old has rows; the ruler prints `model unmeasured` for an arm with no measured row."

## Seam and class notes

- Touched additively: the REFUSALS row was appended, `due_run` gained a keyword whose default keeps every DUE row's value (`"opus"`), and the new tests sit at the end of the file. No section-4 row changed (diff read, hunks at @@ -395, -460, -478 and +719 only).
- The re-score moves exactly the two passage lines the spec names. The three-arm rank counts move with them (builder GAIN 0 -> 1; scout LOSS 0 -> 1).
- Hygiene: the blobs stay LF (`git diff | grep -c $'\r'` -> 0); seeded.py and EXAMS.md are ASCII (`file`), with no Cyrillic.
- The judge subcommand on a key with no critic-judged items prints nothing and exits 0. ask_judge returns `{}` on an empty list, so nothing is launched. The spec scopes this ("judge_critic judges critic items only"), so it is not a finding.

## Spot-checks (edges 1 to 9)

E1 committed bytes, scratch repo with core.autocrlf true (CRLF working copies):
```
input/bin.dat            packet=b'\x00\x01\r\n\x02\n'  equals_blob=True
input/clean.txt          packet=b'p\nq\n'  equals_blob=True
input/nofinal.txt        packet=b'n\nlast'  equals_blob=True
input/sub/deep.txt       packet=b'deep\nx\n'  equals_blob=True
input/untracked.txt      packet=b'u\r\nv\r\n'  equals_blob=untracked
input/with space.txt     packet=b's\nt\n'  equals_blob=True
task.md                  packet=b'task\n'  equals_blob=True
changed.txt: refused: d.txt: differs from its commit; commit the task before a run
copy_task pairs written == pairs digested: True | digest: 57fd417e822e7be1 | key.yaml absent: True
export CLAUDE.md: b'a\nb\n' crlfblob: b'k\nl\n'
outside a repo: b'o\r\n'
```
The fingerprint digests the same bytes the tree gets, because build digests the pairs copy_task wrote. A nested name works: task_files gives `/` names. The old source's .gitattributes pins only `eol=lf` and `merge=union`, so the export stays LF.

E2 the six ways in (ref bare; `class | counts`): 1a bare all void -> `unmeasured`; 1b bare model differs -> `unmeasured: model`; 2 all bare 1/2 -> `GAIN`, majority 1/2 -> `unmeasured`, majority 1/3 -> `GAIN`; 3 the rank line reads `rank: none (no old arm, reference bare; LOSS 0, GAIN 1)`; 4 see E3; 5 -> `GAIN` under both rules (finding 2); 6 intact new 1/2 -> `LOSS` under all, `unmeasured` under majority; intact bare 1/2, new 0/2 -> `GAIN`; three arms with old 1/2 on a passage -> `GAIN`. A row with no `kind` is read as an item by ledgers and by outcomes alike (new 1/2 -> NOISE, 2/2 -> GAIN).

E3 reusable: `old -> ['A-1']`, `new -> []`, `bare -> []`, `x2 -> []`.

E4 run_model: `''`, `'  '`, `opus` with the key, bound `opus`, bound `5` -> refused, naming the source; `opus` with no key -> passes; bound null, sets.yaml absent, role absent -> `claude-opus-5-5 (arms.yaml rows)`; sets.yaml broken -> `refused: measure/seeded/forge/sets.yaml: broken YAML ...`; every case `result folder exists: False`. In run(), run_model, load_key, preflight and check_packets all come before `Exam` (seeded.py::run).

E5 judge: a relative copies_root -> exit 2, `calls []`; one inside the worktree -> exit 2, `calls []`; an empty answer and an absent one -> exit 2 `absent or empty`; a good answer -> judge_critic with `ex.out = <copies>/forge-roles/critic/<stamp>/judge`; `measure/runs under root: False`.

E6 behaviour kept, old code (a703bea tools from `git archive`) against new, same `--root`:
```
== builder/20261201  < T3 T3-I1 intact same | old 1/2 ...  > T3 T3-I1 intact GAIN | old 1/2 ...  rank GAIN 0 -> 1
== builder/20261201-2  additions only (ruler new, unsure line)
== critic/20261201  additions only (3 ruler lines, unsure line)
== scout/20261201  < T6 T6-I1 intact same | ... new 1/2 ...  > T6 T6-I1 intact LOSS  rank LOSS 0 -> 1
== scout/20261201-2  additions only
```
This confirms the builder's comparison. Scout ruler: new 12, false alarms 2 of 6, net 10; bare 11, 2 of 6, net 9, as spec section 3 says.

E7 mutants (scratch copy; control: the 10 new selections `57 passed, 114 deselected`):
- A any-run dropped in outcomes -> `FAILED test_classes_without_old[caught missed-missed missed-intact-None-all-LOSS]`, outcome: killed
- B family_names test dropped -> `FAILED test_run_model[argv5-...]`, outcome: killed
- C export without `core.autocrlf=false` -> `FAILED test_examinee_gets_committed_bytes`, outcome: killed
- D check_packets call dropped -> `37 passed`, outcome: survived (finding 1)
- E reference() always old -> 8 TWO_ARM rows fail, outcome: killed
- One-line mutants named, not run: test_only_the_old_arm_is_reused: `!= REFERENCE` -> `== CANDIDATE`; test_two_arms_without_old: rank_line's `if ref == CONTROL` -> `if False`; test_judge_given_answer and test_unsure_twice_listed: drop `+ (",unsure-twice" ...)` in second_look / `.endswith` -> `==` in unsure_line; test_due_family_name: same_model -> `model == bound`; test_data_rows_of_the_new_sets: drop `"family_names"` from LAUNCH; the REFUSALS one_model row: drop `one_model(rows)` in load_arms.
- Every restore printed the same sha256 (no `restore-mismatch`). Six runs in all, the D' check included, against my role's cap of 3: the dispatch asked for at least four (friction).

E8 data rows: both files load; arms `['new', 'old', 'bare']`, judge_model `claude-opus-5-5`; sets roles add architect (`claude-fable-5-2`) and designer. The Architect role file is built through overlay + lead_role: `front matter equal: True`; the new body is COORDINATOR.md's bytes and bare's is `Do the task you are given.\n`. Old: `refused: ... row old: put source .claude/agents/architect.md missing at b01363a...` (fork F4). Designer passes overlay in all three arms.

E9 EXAMS.md, the changed sentences: section 1's LOSS-without-old sentence matches ITEM_CLASS with ref bare. The Command bullet's model order and printed line are true; its "family name" clause is over-broad (finding 4a). judge_model claude-opus-5-5 is true (arms.yaml). The calibration bullet's "through arm.py" is true (ask_judge -> call_arm). Only old reuses: true. Committed bytes: over-broad (finding 4b). Cost top-up: true (adaptive with ref). The unsure line, the score bullet and the ruler bullet are true to report().

## Trail

- Read: the diff (5 files), spec r2 in full, plan review 1 (line on way 5) and the head of plan review 2, the hand-back, and in seeded.py run, outcomes/every/majority, Exam, ask_judge head, judge_critic, score_rows/attempt, task_files, git, lead_role/shape_role, build, load_sets. In test_seeded.py: lay, world, rows, CLASSES, test_refusals.
- `python -B -m pytest forge/tests/test_seeded.py forge/tests/test_score.py -q -p no:cacheprovider` in the worktree -> `343 passed in 308.96s (0:05:08)`.
- Probes: scratchpad/t-9167-2/{e1_bytes.py, e2_gain.py, e4_model.py, e5_judge.py, e8_rows.py, mut.py}, outputs quoted above; old-vs-new score outputs in scratchpad/t-9167-2/{old,new}_<role>_<date>.txt.
- `git status --porcelain` in the worktree before the commit: empty.
