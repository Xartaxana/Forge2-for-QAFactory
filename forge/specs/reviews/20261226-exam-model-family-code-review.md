# Code review: the exam names model families (D-143CWD (b)), w/t-11115JHC 042f4969 against spec r1

Critic, t-11115JHC. Diff f8127365..042f4969 (seeded.py +116/-19, test_seeded.py +92/-3, EXAMS.md 12, arms.yaml 4, sets.yaml 6). Spec: forge/specs/20261226-exam-model-family-spec.md r1.

## Verdict lines

- code (measure/tools/seeded.py): fit_with_fixes -- every road from a family name to a paid launch passes `served_model` before `claim_dir`; refusals, the limit exit, the judge pin and the resume texts match spec r1; fixes F3, F4 are code quality, none blocks
- data (arms.yaml, sets.yaml): fit -- 4 + 6 values moved to families, no `exams` row touched; the DoD data check prints `[]`, exit 0
- guide (measure/seeded/EXAMS.md): fit -- the 12 sentences of part 7.2 rewritten as asked; dated 5.5 records kept
- fit to the spec (Q1): fit -- E1-E6, I-1..I-4, the limit exit 3 and `due` walked below; no unknown passes
- silent points (Q2): fit -- four helpers beyond the spec (`probe_models`, `pin_judge`, `step_models`, `fingerprint_ids`) split the spec's steps without changing order or outcome; `judge` leaves its probe folder (no cleanup in `judge`, as before for its judge folders): no money, no result folder
- seams (Q3): fit -- arm.py untouched; drivers' `cut by a limit: (\S+) holds` does not match the new `cut by a limit before any launch:` line
- class completeness (Q4): fit -- `class completeness:` the four launch sites (`::arm_rows` dry fingerprint, `::run_once`, `::ask_judge`, the probe) read the exact id; neighbours `::reusable`/`::judged_now` (judge id), `::limit_exit`, `::endpoint_check`, `::same_model`, `::judge` (no `judge_model`: `arms.yaml rows`) walked; siblings: none named by the dispatch
- tests (Q5): fit_with_fixes -- 3 probes: 1 killed, 2 survived (F1, F2); red-before 16 consistent with the rows; volume 92 test lines vs 116 code lines
- duplication and consistency (Q6): fit_with_fixes -- F3: the probe repeats `::ask_judge`'s neutral-folder launch block
- code quality (Q7): fit_with_fixes -- F3 (copy-paste), F4 (a comment and a docstring now false); no function over 60 lines or 3 levels (`probe_models` 21, `served_model` 21 lines)
- hygiene (Q8): fit -- all five files LF in index and tree, as at the base (seeded.py: 0 CRLF before and after)
- ratchets (Q9): fit -- no baseline, suppress or ratchet row in the diff; CI not read: no PR and no remote branch (dispatch: no push); the Lead opens the draft PR (spec DoD)
- architecture (Q10): fit_with_fixes -- AR-1 (data decides what is probed) touched and kept; F5: commit 042f4969 names no AR-n
- VARIETY: fit -- no project, surface or stand; an unknown id grammar refuses before money with the exact-id road open (no block without a door, no silent default)
- role judgment (Q11): fit -- code judges data shape (ids, statuses); EXAMS.md text is craft for the Lead
- one road (Q12): fit -- every harness reaches `served_model` alike; a non-Claude grammar fails closed with the exact id as its road; measure/tools is forge code, not `factory/`
- factory node: n/a -- measure/tools is the forge's exam tool (spec manifest-skip)
- otherwise: fit -- tried: harness exit 1 with ids in raw.txt (refused, F1 tests it not); arm.py absent/refused (no raw.txt -> `the probe failed`); collect refused (launch status kept, `::collected`); a non-dict `models_key` (`{}` -> refused); `claude-3-opus-20240229` (family `3` -> no id of family, refused); a sub-agent id of another family (ignored, test 3); `--model Opus` with an endpoints key `opus` (probed: endpoint keys match by exact case everywhere, `::endpoint_check`; no endpoints key is a family today); `judge` with no `judge_model` and a family arms row (probed, source `arms.yaml rows`); none lost work or ended without a door
- exclusions that stay: (1) `family_of` reads Claude Code's `<vendor>-<family>-<version>` only -- code, carrier: spec r1 fork F5 ruled (a) by the Lead, road the exact id; (2) the arm family asked of `judge_command`'s harness -- code, same carrier and road
- probes: M1 killed, M2 survived, M3 survived (Spot-checks 3)
- replacement texts: none

## Findings

F1 (Q5; test_seeded.py:1764; fix before merge, not blocking). Mutant M2 `read = True` at seeded.py:993 (read the probe's raw.txt whatever the status) survives `test_family_probe_refuses`. The row `harness exit 1` reports `{}`, so the reading gate is never exercised: a probe that exits 1 but whose raw.txt lists `claude-opus-5-6` would resolve and launch under the mutant. Fix: that row's `reported` becomes `{"opus": ["claude-opus-5-6"]}`. Traced: present code -> status not read -> `the probe failed (unmeasured: harness exit 1)`, exit 2 (green); mutant -> resolves, `run_task` called, exit 0 (killed). No line added.

F2 (Q5; test_seeded.py:1784-1796; fix before merge, not blocking). Mutant M3 (judge rows counted with no fingerprint, seeded.py:675) survives `test_resume_refuses_a_folder_of_another_version`; spec part 5 / F5 holds that such a row is not counted, and no row checks it. Fix: in row (b), drop `fingerprint` from one judge row of the cut folder's runs.jsonl before the resume (the shape `::keep_judge` writes for `unmeasured: arm.py refused`); the expected text stays `its judges ran on claude-opus-5-5, this step's judge: claude-opus-5-6`. The mutant prints `claude-opus-5-5, none, ...` there and is killed; about 3 lines, inside the volume headroom (24).

F3 (Q6/Q7; seeded.py:981-988 against seeded.py:926-932; fix before merge, not blocking). `probe_models` re-writes `::ask_judge`'s neutral-folder `judge_command` launch: the `os.path.join(ex.copies, id)` / `side(ex, "out", id)` pair, `put_file(folder, "task.md", prompt)`, the `{"tree": "none", "task": digest(...), "rules_bundle": "none"}` parts, `call_arm(spec_for(..., "judge_command"), folder, out)`. Two copies of how a no-tools session is laid out will drift (a parts key added to one). Fix: one helper (prompt bytes, id, arm, model -> spec, row, out) called by both; `ask_judge` keeps its label and lot, the probe its `ex.trees` append. The clone ratchet's output is not read (no CI run).

F4 (Q7; seeded.py:623 and :1353; fix before merge, not blocking). `self.trees` "every arm tree built" and `cleanup`'s "the arm trees go" are now false: model-probe folders join `ex.trees` (seeded.py:985) and are deleted by `cleanup`. Fix: name the probe folders in both texts.

F5 (Q10; commit 042f4969; not blocking). The commit text names no AR-n; the diff touches AR-1 (spec I-3: data alone decides what is probed, `launch.family_names` and `endpoints`). No reader starved. Fix: the builder's hand-back or the merge text names AR-1.

## Seam and class notes

- Order in `run` (seeded.py:1458-1469): free checks, `Exam`, `step_models` (arm probe, then judge pin), `resume_runs` on the exact ids and the pinned doc, `limit_exit`, `endpoint_check`, `claim_dir`. A `Refuse` or `Limit` at the probe, the judge probe or the resume leaves no result folder (test 1 rows, test 2).
- Launch sites (grep `call_arm(`, 4 hits incl. the new one at :988): `::arm_rows` dry fingerprint and `::run_once` read `row["model"]`, exact after `rows = [dict(r, model=model)]`; `::ask_judge` reads `ex.doc` `judge_model`, pinned by `pin_judge`, else the run row's exact fingerprint; `judge` pins before `judge_critic`. No path reaches `call_arm` with a family except the probe itself.
- `same_model`: old `bound.split("-")[1:2] == [model]` and new `family_of(bound) == model` agree on every input: with a dash both take token 1; without, the new form reduces to `model == bound`, already the first clause.
- Exact-id runs (today's): changed only as spec'd -- the `model:` line prints after the free checks; the arm-side resume text gains ids (prefix kept); the judge-side resume refusal is new (E6); `judge` with no `judge_model` pins the arms row's id, the model it ran on before.
- `judge` leaves `<copies>/<stamp>-model-<fam>` and its harness session folder; `judge` never ran `cleanup`; under copies_root only.
- Base 9111f9a4 is not origin/main (5f90202e, last fetch); `git diff 9111f9a4 origin/main` on the owns and arm.py prints nothing.

## Spot-checks

1. DoD re-run (worktree): 113 passed, 299 deselected -- builder's count reproduced.
2. DoD data check: `[]`, exit 0; `refs.py check`: green; commit text Cyrillic 0 of 670 chars (control: a Cyrillic word counts 3, same decoder).
3. Probes (`mutate_once.py --root`, tree clean before each, the runner's control run green before each mutant):
   - M1 `if fam in ex.served:` -> `if False and fam in ex.served:` (seeded.py:1007), test `test_family_resolves_once_for_the_whole_run`: killed (`[opus-reported0-1]`, 2 probes where 1).
   - M2 `read = status == "measured" or status.startswith("unmeasured: model (")` -> `read = True`, test `test_family_probe_refuses`: survived, 7 passed (F1).
   - M3 `r["arm"] == "judge" and r.get("fingerprint", {}).get("model"))` -> `r["arm"] == "judge")`, test `test_resume_refuses_a_folder_of_another_version`: survived, 2 passed (F2).
4. Red-before 16 (builder): consistent with the rows that differ on unchanged code -- test 1: 7, test 2: 2, test 3: 2, `test_run_model` 4 (`""`, `opus`, `Opus`, endpoint; the exact-id row is a control), test 5: 1. Not re-run (needs the base code).
5. Complexity at or below 13 (builder): not re-run -- estimate, not verified.
6. arm.py: no family refusal on a launch spec (`family_names` read only in `::card_values_why`, :818, project cards; grep `family` in arm.py, 1 hit); `::model_status` gives `unmeasured: model (` for `opus` vs `claude-opus-5-6`, which the gate reads.
7. Duplicate fingerprint readers: `::judge_models` (:1731) and `::participant` (:1670) map a missing model to `unmeasured` over score parts; `fingerprint_ids` maps it to `none` over run rows as spec part 5 asks: no reuse owed.

## Trail

- Read: CLAUDE.md, .claude/agents/critic.md; spec r1 whole; forge/TESTING.md items 1-8; seeded.py :200-230, :576-630, :650-700, :763-870, :915-975, :978-1060, :1133-1140, :1352-1400, :1450-1500, :2009, :2075-2090, :2135-2145; arm.py :456-499, :511-527, :692-730, :805-835; test_seeded.py :983-1012, :1600-1700, :1704-1826; mutate_once.py :133-162; EXAMS.md changed sentences (word diff and full lines).
- `git -C <wt> status --porcelain` -> (empty) before each probe and after.
- `python -B -m pytest forge/tests/test_seeded.py -q -k "family or run_model or resume or judge or due or data_rows"` -> `113 passed, 299 deselected in 92.63s (0:01:32)`
- DoD data check -> `[]`, `exit=0`
- `python -B forge/tools/refs.py check` -> `refs: green`
- `git ls-files --eol` (5 files) -> `i/lf w/lf attr/-text` each; seeded.py base `crlf 0 lf 2051`, head `crlf 0 lf 2148`
- `git diff --numstat f8127365 042f4969` -> `92 3 test_seeded.py`, `12 12 EXAMS.md`, `4 4 arms.yaml`, `6 6 sets.yaml`, `116 19 seeded.py`
- `gh pr list --head w/t-11115JHC --state all` -> (empty); `git ls-remote origin w/t-11115JHC` -> (empty)
- `git merge-base --is-ancestor origin/main 042f4969` -> `base-not-ancestor`; drift on owns -> (empty)
- M1 -> `FAILED ...test_family_resolves_once_for_the_whole_run[opus-reported0-1]`, `1 failed, 1 passed in 11.34s`, `outcome: killed`
- M2 -> `7 passed in 11.35s`, `outcome: survived`
- M3 -> `2 passed in 4.20s`, `outcome: survived`
