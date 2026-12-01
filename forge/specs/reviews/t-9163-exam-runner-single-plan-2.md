# Plan re-review t-9163: forge/specs/20261201-exam-runner-single.md, revision r1 (0ee001c)

critic: t-9163 · gate: plan, re-review · change read: `git diff fac5c93..0ee001c` (one file) · first verdict: forge/specs/reviews/t-9163-exam-runner-single-plan.md · spec size `wc -c` 39970 (under 40,000; 30 bytes left, so every fix below says what it replaces)

verdict: fit_with_fixes -- 0 blocking, 6 non-blocking findings (A to F), each fixed in this round in the exact words given

finding 1 (intact under `all`): closed -- item 2 outcomes bullet, section 3 road 6 and the re-score paragraph, TWO_ARM row 10, EXAMS section 7; one exact-word fix in D
finding 2 (bare reuse): closed -- item 2 reusable bullet and its test row, section 3 road 4; the EXAMS line it asks for has no target sentence (E)
finding 3 (L-84): closed -- item 8; its rule needs the decision order in exact words (A, B, C)
finding 4 (one run_model call): closed -- `model = run_model(a.root, role, a.model, rows, doc)`, then the comprehension
finding 5 (report's return): closed -- `[i[0] for i in items] + ruler(by_arm, info, out) + [unsure_line(rows), rank_line(items, ref), residual_line(rows, residual)]`; `ref` is bound in report's first bullet
finding 6 (copies_root): closed -- check_copies(doc), called by preflight and by judge after load_arms
finding 7 (two wordings): closed -- section 1 "the requested id", section 3 road 1 "marks ... `unmeasured: <field>`"
finding 8 (family names as data): closed -- launch.family_names, `model in doc["launch"].get("family_names", [])`, test rows 6 and 6b; same_model holds on all six item-4 rows (trace below)
finding 9 (F5 row): closed -- item 3 test, `false alarms 1 of 1 intact passages (1 of 2 passage runs marked)`
finding 10 (answer reaches the prompt): closed -- item 6 test asserts a task.md under copies_root holds `blocker: off by one`
finding 11 (receipt): closed -- item 5 test is the two loads only
finding 12 (judge sentence): closed -- "judged by claude-opus-5-5 all the same"
finding 13 (one failed judge road): closed -- section 3 road 5
finding 14 (t-9159 differences): closed -- section 2 siblings line

item 1: sound
item 2: fix: D
item 3: sound
item 4: fix: F
item 5: sound
item 6: sound
item 7: fix: E
item 8: fix: A, B, C

cut lines: none load-bearing -- each closed small choice still stands in its item (`--model` not stripped, item 1; ruler order, item 3; the `,unsure-twice` marker and the judge's rows and model, item 6; `due_run` keyword, item 4; `old 0/0`, item 2); the one leftover is the dangling key "contradiction 1" (F)
one road: sound -- the passage question has one reading under `all` in both class and ruler; one byte source (`packet`) for tree and digest
VARIETY: sound -- a family name is a launch-row list with an empty default; an unknown id stays the run's business
probe: none -- plan gate, no code

## Findings

A. item 8, `packet` (fix before merge). The rule names three outcomes but not how "tracked" is told, and the two git exits do not tell it. Measured in a scratch repo with core.autocrlf true (trail R1): a CRLF working copy of an LF blob gives `git diff --quiet HEAD -- task.md` exit 0 (equal, so the test row can pass); a changed word gives 1; an UNTRACKED input file gives 0 too, and its `git show HEAD:./<name>` exits 128; outside any repo `git diff` falls into `--no-index` mode and exits 1, the same code as "differs". Read diff-first, the rule refuses every test world (all run rows red) or, unchecked, hands an untracked input file over as empty bytes. Exact words, replacing the second bullet of item 8 from "Tracked by" to "(seeded.py::raw).": "`show = git(task_dir, "show", "HEAD:./" + name)`; a non-zero exit (not tracked, no HEAD, outside a repo) -> the file's own bytes (seeded.py::raw); else `git(task_dir, "diff", "--quiet", "HEAD", "--", name)` non-zero -> Refuse; else `show.stdout`."

B. item 8 (fix). `Refuse("%s/%s: differs from its commit; commit the task before a run")` has no arguments and prints `%s/%s`. Corrected: `Refuse("%s/%s: differs from its commit; commit the task before a run" % (task_dir, name))`.

C. item 8 test (fix). It can fail for a missing `-c core.autocrlf=false` (CLAUDE.md CRLF), a shutil copy (task.md CRLF) and a missing diff check (no refusal); it cannot fail for A's untracked road, and a packet that strips every `\r` passes its outside-repo row (that file is LF). Exact words, appended to the test: "Then an untracked `input/b.txt` written CRLF -> its own bytes, `\r` kept; the file outside any repo is written CRLF and keeps its `\r`."

D. item 2, outcomes (fix). REPS and test_a_run_with_an_unmeasured_catch_is_not_reused build score rows with no `kind` field and call outcomes: `s["kind"]` raises KeyError (trail R2), so two existing rows go red. Exact words: "(about 3 lines; the row's `kind` field read with `s.get("kind")`: rows without it are items)" in place of "(about 3 lines; the row's `kind` field)".

E. item 7 (fix). "the sentence that says which arms reuse earlier runs (Grep `reus`)" has no target: EXAMS.md has no such sentence; Grep `reus` hits the Spent sets bullet ("never reuse it as an unseen exam") and the Twice at least bullet. Exact words: "the Twice at least bullet gains: Only the old arm reuses earlier runs; new and bare are launched at every exam."

F. item 4 (fix). "its agent file exists: contradiction 1" cites a section r1 cut. Delete ": contradiction 1".

Room: A to F add about 330 bytes and F frees 18. Replace each of the 7 clauses "measured by the plan critic" (Grep count 7) with "plan review" (about 140 bytes) and drop section 3's sentence "The two critic/20261126 folders stay refused (no finished.txt, EXAMS.md section 6)." (behaviour today, pinned by test_three_exams_with_reuse; 91 bytes); the builder of the edit checks `wc -c` under 40,000.

## Checks

- Any-run reading (edge 3): on the scratch copy of the first review (its trail T5) the three-arm folders move in two lines only, scout/20261201 T6-I1 `same` -> LOSS and builder/20261201 T3-I1 `same` -> GAIN; the two new-only folders have no old rows, so every line stays `unmeasured` either way. TWO_ARM row 10 (trail R2): without the fix `T1 I1 intact same | ... new 1/2 caught; bare 0/2 caught`, with it `T1 I1 intact LOSS`: the row can fail.
- same_model, the six rows: `"claude-opus-5-5".split("-")[1:2] == ["opus"]`: (1) opus -> True, not due; (2) sonnet -> False; (3) equal ids -> True; (4) `opus-5` -> `["opus"] != ["opus-5"]`, changed; (5) `op` -> changed; (6) `""` -> changed. `model` is never None there (the branch guards it).
- check_copies is preflight's first statement moved as is (`os.path.isabs`, seeded.py::inside_repo); it needs no export repo.
- export through seeded.py::git: `git -C <repo> -c core.autocrlf=false archive ...` is valid (`-c` after `-C`); measured in the first review: 8086 bytes, the blob's size.
- Finding 2 and the story: exam 3 of test_three_exams_with_reuse launches bare fresh, 2 runs, not topped up (old/new only): `bare 0/2 caught` still holds.

## Trail

- Read: the dispatch d-re-runner-2.txt lines 1 to 13 (inline in the message); the spec at 0ee001c whole; seeded.py outcomes, every, reusable, export, copy_task, build, preflight, git; test_seeded.py REPS and the reuse row; EXAMS.md Grep `reus`.
- R1, scratchpad/t-9163-2/r (git init, core.autocrlf true, LF committed, CRLF on disk): `crlf clean diff: 0`, `crlf input diff: 0`, `untracked diff: 0`, `untracked show: 128`, `git show HEAD:./task.md` -> `a \n b \n`, `changed diff: 1`; scratchpad/t-9163-2/out (no repo): `error: Could not access 'HEAD'`, `outside repo diff: 1`, `outside show: 128`.
- R2, scratchpad/t-9163-2/row10.py: `row 10 without the fix: T1 I1 intact same | old 0/0 caught; new 1/2 caught; bare 0/2 caught`; `row 10 with the fix:    T1 I1 intact LOSS | ...`; `REPS row, .get: {('T1', 'D'): 'caught'}`; `REPS row, s['kind']: KeyError 'kind'`.
- `wc -c forge/specs/20261201-exam-runner-single.md` -> 39970; `grep -c "measured by the plan critic"` -> 7.
