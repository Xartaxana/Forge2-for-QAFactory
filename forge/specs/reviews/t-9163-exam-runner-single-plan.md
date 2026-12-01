# Plan review t-9163: forge/specs/20261201-exam-runner-single.md (draft at 5e163be)

critic: t-9163 · gate: plan · base d9df7cb is main: yes (`git log` head 5e163be on d9df7cb) · draft size `wc -c` 38833 (under 40,000)

verdict: blocker -- failure_class: capability (findings 1, 2: roads to an unearned GAIN the draft does not guard) and spec (finding 3: L-84 assigns the committed-bytes fix to this node after the brief was written); 3 blocking findings, 11 non-blocking

item 1: fix: one `run_model` call, not one per row (finding 4); the family test reads data, not the Claude id shape (finding 8)
item 2: blocker: an intact passage under `all` gives an unearned GAIN, measured in the draft's own premise (finding 1); a reused bare run carries more repetitions and another judge's model (finding 2)
item 3: fix: `report` returns `[i[0] for i in items] + ruler(...)` (finding 5); F5 gets a test row (finding 9)
item 4: sound -- `due` after the change measured equal to the estimate (trail T4); same_model needs no is_family (finding 8)
item 5: fix: the data test keeps only the two loads (finding 11); the rows themselves are right (new and bare architect files differ only in the rules, both through lead_role)
item 6: fix: call `preflight(doc, [], role)` before the Exam (finding 6); the test asserts the answer reached the prompt (finding 10)
item 7: fix: the judge-model sentence names the model (finding 12)
F1 (rank none without old): sound -- d and u are 0 by construction when old equals bare (seeded.py::flags), so today's computation would print a false word
F2 (top both arms to 3): sound -- but its guard does not hold when bare arrives reused with 3 or more runs (finding 2)
F3 (refuse a family name): sound in intent -- arm.py::model_status compares `sorted(models) != [spec["model"]]`, so `opus` is `unmeasured: model` after payment; the test itself must be data (finding 8)
F4 (old row unchanged): sound -- `git ls-tree` of the old forge at b01363a lists builder, critic, designer, judge, scout: no architect.md, so seeded.py::overlay refuses a three-arm Architect run at preflight by name
F5 (false alarm in any run): sound -- and the same reading must reach the class column, else two answers to one question (finding 1)
F6 (judge subcommand through arm.py): sound -- by hand bypasses arm.py (I7); 13 function lines plus 2 parser lines, measured against seeded.py::main
contradiction 1 (architect has an agent file): holds -- `.claude/agents/architect.md:model: fable`
contradiction 2 (no judge_model): holds -- arms.yaml `launch` has none; scout/20261201-2 judges ran on claude-haiku-5-5 (14 judge rows), builder and scout 20261201 judges on claude-sonnet-5-5 (36, 38)
contradiction 3 (classify is not the cause): holds -- seeded.py::item_line feeds `got(out, REFERENCE, k)`, `unmeasured` for an arm with no rows
contradiction 4 (L-83 not in the worktree): holds -- `grep -c L-83`: worktree 0, main checkout 1

one road: blocker -- the passage question "did this arm raise a false alarm" is answered twice, by the class under `--rule` and by the ruler in any run (finding 1); otherwise one `reference` function for run and score
VARIETY: fix -- `is_family` refuses any id without a dash: a harness whose exact ids have none (an id like `o3`) cannot be run (finding 8); an unknown model id stays the run's business (arm.py marks it), no block, no silent default
tests: fix -- findings 9, 10, 11; the six lines can fail as listed below
DUPLICATION AND CONSISTENCY: none found -- grepped `def .*model|reference|ruler|unsure` in measure/tools: run_model, reference, ruler, same_model, unsure_line have no existing twin; judge reuses ask_judge/judge_critic, the copy road reuses blob() (finding 3)
CODE QUALITY: fix -- finding 4 (a lying "call once"), finding 5 (a snippet that cannot run); no function over 60 lines or 3 levels proposed
class completeness: walked the reference rule's neighbours (classify, flags, mismatch, rank_line, adaptive, reusable, outcomes/every, the judge's model); the intact polarity is the sibling axis of the GAIN direction and is fixed class-wide in finding 1 (it also hides a three-arm LOSS); reuse's judge-model gap in finding 2
probe: none -- plan gate, no code

## Findings

1. BLOCKING (item 2, direction of error). Under `all` an intact passage is "raised" only when every repetition raised it (seeded.py::every); for a false alarm that is the lenient reading. Input: scout/20261201 rows without old -> `T3 T3-I1 intact GAIN | new 1/2 caught; bare 2/2 caught` (trail T2): new raised the same false alarm once, and the GAIN counts in `LOSS 0, GAIN 2`. The same rule hides a LOSS today in a three-arm folder: `T6 T6-I1 intact same | old 0/2; new 1/2`. The ruler (F5) counts both as false alarms, so the class and the ruler disagree on one passage. Smallest fix (recommended, class-wide, ~3 lines in seeded.py::outcomes): under `all` a row of kind `intact` reads `caught` when any repetition holds a caught, else `every` as now. Measured (trail T5): two-arm scout becomes `T2-I1 GAIN, T6-I1 LOSS`, T3-I1 `same`, `LOSS 1, GAIN 2`; three-arm re-scores change in two lines only (scout T6-I1 same -> LOSS, builder T3-I1 same -> GAIN), both in the costly direction; no existing test row changes (CLASSES and the story use one run per passage or a judge that never marks I1). This crosses the brief's edge "an earlier result scores the same": the Lead's decision, stated in section 3; TWO_ARM gains a row (new `caught missed`, bare `missed missed`, intact -> LOSS). The in-node alternative (any-run only when the reference is bare) keeps two readings: not recommended.

2. BLOCKING (item 2, a road not listed). seeded.py::reusable reuses every earlier measured run of any arm but `new` whose fingerprint is equal, and the fingerprint has no judge. Committed bare runs of scout/20261201 carry tree ab6dc5f (the export pinned now) and harness 2.1.328 (trail T3); a next sonnet scout run with `--arm new --arm bare` reuses them if the harness version is unchanged (estimate, not verified: `claude --version` is a launch the dispatch forbids). Then (a) bare's rows were judged by claude-sonnet-5-5 while new is judged by claude-opus-5-5 after item 5; (b) reuse takes all matching runs of all earlier folders, so bare can hold more repetitions than new, and under `all` more runs make `missed` likelier: a GAIN by count; F2's top-up does not run when bare already has 3. Smallest fix: seeded.py::reusable `row["id"] != REFERENCE` in place of `row["id"] == CANDIDATE` (one token: only the frozen old arm is reused; bare is launched fresh); cost: 2 bare sessions and their judges per task in a three-arm exam. Test: one row `reusable(ex, "T1", {"id": "bare"}, fp) == []` beside test_a_run_with_an_unmeasured_catch_is_not_reused; test_three_exams_with_reuse stays green (bare 0/2 either way). Section 3 lists the road.

3. BLOCKING (the coordinator's question; spec). L-84 (main checkout forge/worklist.yaml, created 20:22, after the brief): "Decided by the Lead: the runner gives the committed bytes (runner node t-9163)". Measured here (core.autocrlf true, no .gitattributes): `git archive HEAD CLAUDE.md` gives 8122 bytes, the blob 8086, `git -c core.autocrlf=false archive` 8086; 43 of 44 task.md files are CRLF in the working tree; `git show HEAD:./task.md` in critic/T7 gives 991 against 1001 on disk. It must be in this node: same owns (seeded.py, test_seeded.py), the waiting sets' keys were measured on LF trees, and a second node would be a second writer of seeded.py. Smallest fix, item 8 (~8 code lines): (1) seeded.py::export `git(src["repo"], "-c", "core.autocrlf=false", "archive", ...)`; (2) one helper `packet(task_dir, name)`: `git -C task_dir show HEAD:./<name>` when git tracks it, refused when `git diff --quiet HEAD -- <name>` fails (edited after its commit, EXAMS section 4), the file's own bytes outside a repo (the test worlds); copy_task writes `packet()` for each of task_files, and build's `task` digest reads the same `packet()` (one byte source for tree and fingerprint); overlay already reads blobs (8086). Test: one row, a repo with `core.autocrlf true`, a committed LF task.md rewritten CRLF on disk and a CLAUDE.md: the built tree's task.md and CLAUDE.md equal the blobs and hold no `\r`. Consequence for section 3: the `task` digest of 43 tasks changes, so nothing committed is reused at the next exam (once); `score` of committed folders is untouched. The goal line and edge "no change to the tree build / what an examinee reads" are amended by the Lead (L-84 as carrier).

4. item 1 (fix before merge). `rows = [dict(r, model=run_model(a.root, role, a.model, rows)) for r in rows]` calls it per row and prints `model:` three times, against the text "call run_model once". Corrected: `model = run_model(a.root, role, a.model, rows)` then `rows = [dict(r, model=model) for r in rows]`.

5. item 3 (fix). `report` returns tuples in `items`; the line must read `[i[0] for i in items] + ruler(by_arm, info, out) + [unsure_line(rows), rank_line(items, ref), residual_line(rows, residual)]`.

6. item 6 (fix). The subcommand skips seeded.py::preflight, the only copies_root check (absolute, outside every repo); a relative or in-repo copies_root would put `judge/runs.jsonl` where `score` or git sees it. Add `preflight(doc, [], role)` after load_arms (one line, no arm rows checked).

7. section 1 and 3 wording (fix). "fingerprint.model, the reported id": arm.py::fingerprint writes `spec["model"]`, the requested id; model_status makes them equal for a measured run. Guard 1 "the I1 check refuses a bare/new pair": it marks the task's items `unmeasured: <field>`.

8. items 1, 4, VARIETY (fix). `"-" not in model` encodes the Claude id shape in code. Smallest fix: arms.yaml `launch` gains `"family_names": ["opus", "sonnet", "haiku", "fable"]` (LAUNCH optional, LAUNCH_TYPES list), run_model refuses `model in doc["launch"].get("family_names", [])` (default: none refused, arm.py backstops); same_model becomes `model == bound or (isinstance(bound, str) and bound.split("-")[1:2] == [model])` (all six item-4 rows still hold); is_family goes.

9. tests (fix). F5 has no row: no test has an arm mark a passage in 1 of 2 runs, so a ruler counting by class passes. Add to test_unsure_twice_listed's rows a new `caught missed` intact row and assert `false alarms 1 of 1 intact passages (1 of 2 passage runs marked)`.

10. tests (fix). The fixture judge prints fixed marks, so a `judge` that never puts the answer in the prompt passes. Assert one `task.md` under copies_root holds `blocker: off by one`.

11. tests (fix). test_data_rows_of_the_new_sets pins data values (a receipt). Keep `seeded.load_arms(ROOT)` and `seeded.load_sets(ROOT)` passing; drop the value asserts.

12. item 7 (fix). "a role run on Haiku or Fable is judged by the same model" reads as its own model; write "is judged by claude-opus-5-5 all the same".

13. section 3 (fix). Add the road: a judge that fails on one item in one bare repetition leaves one measured miss, `missed` under `all`; guard: the line's k/n and `--rule majority`.

14. siblings (fix). t-9159 section 3 expects "without old the adaptive repeat is skipped" and "no .claude/agents/architect.md"; F2 tops both up and role_from wins over the existing file. One line in section 2 siblings naming both.

Size: findings 1 to 3 add about 2,000 bytes; they replace the Reading trail prose (keep its commands) and the duplicate "Small choices closed" lines already stated in the items.

## Seam and class notes

- Waiting sets: t-9160 section 3 gets its sets row verbatim and needs no role_from: matches. t-9159 R2 rows match (role_from new and bare, old unchanged, sets row, run model order, `due: architect never examined`); differences in finding 14.
- Nothing an examinee reads changes in items 1 to 7 (the role file's `model:` carries the run id, as hand edits of the rows did); finding 3 changes it by the Lead's L-84.
- Tests able to fail: line 1 survives a class-based F5 (finding 9); line 2 kills a mismatch left on old/new (row 8) and swapped polarity (rows 1 to 4); line 3 kills a run_model reading the wrong root (row 2's source); line 4 survives an answer never sent (finding 10); line 5 kills `model in bound` (row 5) and a skipped model check (row 2); line 6 is a receipt (finding 11).
- Section 4 rows: each opened; test_classes reads `lines[0]`, test_rank_lines `[-2]`, the story `[-2:]`: the ruler lines in between break none. The judge-field marker breaks no LAUNCH row (they assert catches only).

## Spot-checks

- Grep counts of section 3: old 36, 24, 30, 36, 40; bare 36, 18, 18, 36, 36; `(old|bare)` 0 and `[a-z]+` 36 in both `-2` folders: all equal to the draft.
- `seeded.py score` on the five folders (trail T1): classes and rank as each result.md; scratch reference rule on the five whole folders: identical output under both rules (trail T2).
- Data premise (scratch copy, trail T2): critic `T8-1 GAIN`, `LOSS 0, GAIN 1`; scout `T3-I1 GAIN`, `T5-3 GAIN`, `LOSS 0, GAIN 2`; builder 6 NOISE, `LOSS 0, GAIN 0`; under majority all three GAIN 0. Today (unpatched) the same rows: 18 of 18 lines `unmeasured`. Ruler numbers by hand from the k/n columns: equal to the draft.
- `due` today: four lines as the brief; after items 4 and 5 (scratch, trail T4) equal to the draft's estimate.
- Estimate of item 5 (old forge agents): reproduced. Estimate of F2's cost (1 of 6 tasks): critic T8 only; scout would have 2 (T3, T5).

## Trail

- Read: the dispatch header; the brief d-runner-single.txt; the draft whole; seeded.py whole; arm.py fingerprint, compare, model_status; test_seeded.py whole; arms.yaml, sets.yaml; EXAMS.md headings and bullets; architect.md, designer.md; t-9160 and t-9159 section 3; L-83 and L-84 in the main checkout's worklist.
- T1 `python -B measure/tools/seeded.py due` -> `due: builder model changed / due: critic model changed / due: lead never examined / due: scout model changed`; `score --set <role> --date <d>` on critic 20261201 (`rank: does not rank (1 discriminating, 0 unmeasured; LOSS 0, GAIN 0)`), builder 20261201 (`(0 ...; LOSS 0, GAIN 0)`), scout 20261201 (`(0 ...; LOSS 0, GAIN 1)`), scout 20261201-2 and builder 20261201-2 (`rank: unmeasured (12)`), each exit 0.
- T2 scratchpad/t-9163-1/premise.py (the reference rule on a copy of seeded.py) and same.py: outputs quoted above.
- T3 scratchpad/t-9163-1/runs.py over runs.jsonl: judge models per folder; bare fingerprints `tree ab6dc5f...`, `harness 2.1.328 (Claude Code)` (24 rows).
- T4 scratchpad/t-9163-1/due_after.py -> `due: architect never examined / due: builder 6 edits since 2491407d... / not due: critic 2 / due: designer never examined / due: lead never examined / not due: scout 2`.
- T5 scratchpad/t-9163-1/intact_any.py (finding 1 fix (a) on top of T2): lines quoted in finding 1.
- Byte checks of finding 3: `git archive` 8122 / blob 8086 / `-c core.autocrlf=false` 8086; task.md CRLF 43 of 44; `git show HEAD:./task.md` 991 against 1001.
- `git status --porcelain` in the worktree: empty before this file.
