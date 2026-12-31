# Spec: exam runner fixes before the next `main` exam (t-10954JEE)

Statement of the work: forge/specs/20261224-exam-runner-fixes-brief.md. The builder reads this file and the code; places are named `path::symbol` or by a passage's lead-in words. Forks (section 5) are built on their recommendation until the owner's word.

## 1. Scope, order, invariants

Six nodes: N1 = L-124, N2 = L-125, N3 = L-122, N4 = L-44, N5 = L-40, N6 = L-578PUV.

Dispatches. D1 to D4 own the same three files (`measure/tools/seeded.py`, `forge/tests/test_seeded.py`, `measure/seeded/EXAMS.md`; D2 also one line of `measure/seeded/arms.yaml`), so they run one after the other. P owns other files and runs beside D1 and D2.

| dispatch | nodes | owns beyond the three files | order |
|---|---|---|---|
| D1 | N3, N2 | - | first (both small) |
| D2 | N1 | `measure/seeded/arms.yaml` (one launch field) | after D1 (uses `days_of`) |
| D3 | N4, and N6's tail (one check, one EXAMS sentence) | - | after D2 and P |
| D4 | N5 | - | last: a judgment text, its own review |
| P | N6 | not the three files, but `measure/tools/arm.py`, `forge/tests/test_arm_prepare.py` | any time before D3 |

Invariants, each held by every node:

- I-a. An unknown never passes and never counts as a miss: it reads `unmeasured`, `not recorded` or a refusal naming the item (AR-27).
- I-b. Committed folders under `measure/runs/forge-roles/` are records: never rewritten, and `score` of a finished old folder still prints.
- I-c. A refusal of `run` comes before the result folder exists.
- I-d. Reuse errs toward a new run, never toward taking a run of another tree, key or head.
- I-e. Arms of one exam stay comparable: `seeded.py::mismatch` compares every fingerprint field but `rules_bundle`, so a value that differs between `new` and `bare` by design may enter `rules_bundle` only. Anywhere else it turns every item into `unmeasured: <field>`.
- I-f. `seeded.py::READER` hashes the SOURCE TEXT of `parse_marks`, `fold`, `quote_in`, `checked`, `settle` and four patterns: a comment edited inside them moves HEAD_DIGEST. No node touches them.
- I-g. No harness name in code: a field of a harness's output is a data row of arms.yaml.
- I-h. The count of `noqa` marks stays (forge/baselines/suppress.json pins 3 in seeded.py, 2 in test_seeded.py).

variety: none -- no `factory/` path is touched; the one thing that varies by harness (N1's denial field) is a data row with a default (absent: no count).

Reuse, for the pull request text and the run's budget:

| node | a run's fingerprint | HEAD_DIGEST | earlier bare and old runs |
|---|---|---|---|
| N1 | not moved (`tree` is the export sha, no path; `launch` hashes command, text_key, models_key) | not moved | kept, though the examinee's cwd moves (fork F1) |
| N2 | MOVED: `rules_bundle` of every arm | not moved | ENDS for every run made before it |
| N3 | not moved | not moved | kept |
| N4 | not moved | not moved | kept |
| N5 | not moved | MOVED | ENDS for every run judged before it |
| N6 | exam road: not moved; prepared road: gains `effort` | not moved | exam runs kept; old prepared rows never compare equal to new ones |

The cost for `main` and `positive` is nil in this tree: Glob `measure/runs/forge-roles/{main,positive}/**` finds no file, so neither base holds a run to lose. In this tree nothing is lost under `all` either: no committed run row under measure/runs/forge-roles holds `fingerprint.effort` (0 of 6203 rows, counted by plan review t-10957JEE; W-363 put `effort` into every new spec), so none was reusable already; only an unmerged base on the owner's computer made after W-363 can lose runs. Check there: `ls measure/runs/forge-roles/main`. N2 and N5 should land before the first `main` bare step: landing between a bare step and its participants makes the participants launch bare again.

Mechanism paths: seeded.py and arm.py have rows in forge/mechanisms.json. No node adds or alters a row; ALWAYS is unchanged. Each commit names its mechanism as the forge rule asks.

Checks added or altered:

| check | owner | class |
|---|---|---|
| N1 `--outages` ids exist among the base's score rows | data (code) | xref |
| N1 which run IS an outage | judgment: the Lead reads the answer, result.md names it | judgment |
| N1 `denials` count on a run row | data; advice only, moves no mark | presence |
| N2 drop list in `rules_bundle` | data | xref |
| N3 day pattern, folders only | data | shape |
| N4 a set's residual is recorded or said to be absent | data | presence |
| N5 the head | judgment: the live calibration, accepted by the Lead | judgment |
| N6 one effort: value, level, no second source | data | shape |

## 2. Node cards

### N3 = L-122: a result base lists its day folders only (D1)

Where: `measure/tools/seeded.py::days_of`, `::day_of`; one new module constant `DAY` beside `FINISHED`.

Behaviour: `DAY = re.compile(r"[0-9]{8}(-[0-9]+)?")`. `days_of(base)` returns, in `day_key` order, the entries whose whole name matches `DAY` AND which are folders; `[]` for an absent base. `day_of` uses the same `DAY.fullmatch`, its refusal text unchanged. No other function changes: `prior_rows`, `latest`, `latest_rows` and `judge_models` go through `days_of`.

Edges:
- a file `result.md` or `table-all.txt` beside the day folders: not listed, not in `skipped`, never the latest (I-a);
- a FILE named `20261205`: not listed; `claim_dir` still steps to `-2` past it (os.mkdir refuses any existing name);
- a folder `20261202-old` or `judge-calibration`: not listed;
- old folders: `20261202-13` still sorts after `20261202-2` (`day_key` unchanged) (I-b);
- a base holding only strangers: `score` refuses with today's text `no result folder (YYYYMMDD[-n]) ''`; `--table` with `no finished result folder (skipped: none)`.

test (strongest first; add to `forge/tests/test_seeded.py`, reuse the folder writing of `test_table_edges`):
1. a base with finished `20261201` and `20261202-2`, a folder `20261209-x`, a file `20261210` and a file `result.md`: `days_of` == `["20261201", "20261202-2"]`; `score --set critic` without `--date` exits 0 on `20261202-2`; `--table` prints `skipped (run did not finish): none`.
2. a base holding only `result.md`: `score` exits 2 with `no result folder`.

DoD: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider` -- all pass, the 2 rows above among them.

EXAMS.md: Part B step 10 "The report folder": the clause from "seeded.py `days_of` lists every entry" to "L-122)" becomes "seeded.py `days_of` reads only the folders named `YYYYMMDD[-n]`, so a report file there is seen by no table and no score"; the folder's place stays. Section 9 bullet "A report file put into the result base": append "; since L-122 such a file is ignored".

### N2 = L-125: the drop list is in the fingerprint (D1)

Where: `measure/tools/seeded.py::build` (the returned `rules_bundle`), its docstring.

Behaviour: `rules_bundle` becomes the digest of the overlay files AND the drop list: `digest(sorted(files.items()) + [("\0drops", json.dumps(sorted(set(dropping))).encode("utf-8"))])`, where `dropping = drops(doc, row, role)` is computed once and also given to `export`. The name `\0drops` cannot be a path, so no overlay file collides with it. Written in source as the two characters backslash and `0` before `drops`. `tree` stays the export sha, `task` stays.

Why this field: I-e (`remove` differs between `new` and `bare` by design). No change of arm.py; fork F2 holds the alternative.

Edges:
- an empty `remove` against an edited one: another `rules_bundle`, so `reusable` returns nothing (I-d);
- the same paths in another order or twice: the same digest (sorted, set);
- `["a"]` against `["a", "a/b"]`: the same tree, another digest: one needless run, the safe side (I-d);
- a changed `ALWAYS`, `host_paths.settings` or `host_paths.skills`: moves every arm's digest alike, reuse ends, arms stay comparable;
- `bare` built for two participants through `as_role`: the same digest (the role in `drops` is the role as built);
- old rows: their `rules_bundle` has no drops part, so none is reused; `score` and `--table` of old folders are unchanged, since nothing recomputes a digest there (I-b).

test:
1. build arm `new` of the `world` fixture twice, `remove` `[]` and `["forge/BOOT.md"]`: the parts differ in `rules_bundle` only; `arm.compare` of two fingerprints built from them gives `rules_bundle`, and `None` with `("rules_bundle",)` allowed.
2. the same row with `remove` `["a", "b"]` and `["b", "a", "b"]`: equal parts.
`test_bare_is_one_role_for_every_participant` stays green unchanged and guards the `as_role` edge.

DoD: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider` -- all pass, the 2 rows above among them (one run for D1).

EXAMS.md: section 6 "Twice at least (W-200)": after "whose fingerprint is equal" add "(it holds the drop list too: ALWAYS and the row's `remove`, inside `rules_bundle`, L-125)". Section 10.2 contract item 2: "while the drop list is in no fingerprint field (L-125), so the table would still show one tree" becomes "and though the drop list is in `rules_bundle` since L-125 and ends reuse, the table's snapshot line still shows one tree".

### N1 = L-124: an outage is not a miss (D2)

Three parts in one dispatch: (a) the source fix, (b) `score --outages`, (c) the denial count.

**(a) The run's own folder is the arm's tree.** Where: `measure/tools/seeded.py::fresh`, `::attempt`, `::arm_rows`, `::ask_judge`, `::cleanup`, `::Exam.__init__`; one new helper.

- New `side(ex, kind, rid)` returns `os.path.join(ex.copies, kind, rid)`.
- `fresh`: the tree is `os.path.join(ex.copies, rid)`; the path is appended to `ex.trees` (a list set to `[]` in `Exam.__init__`; `list.append` needs no lock) before `build` is called.
- `attempt`: `out = side(ex, "out", rid)`. `arm_rows`: the dry probe's folder is `side(ex, "probe", built[0])`.
- `ask_judge`: the prompt folder stays `<copies>/<jid>`; the judge's out becomes `side(ex, "out", jid)` in both places that name it. So one folder `<copies>/out/` holds every session's evidence, arm and judge alike.
- `cleanup`: deletes exactly the paths in `ex.trees`, sorted, through `drop_tree`; no glob. `out/`, `probe/` and the judge prompt folders stay. Drop the import of `glob` if nothing else uses it.
- Docstrings: `sessions` and the module docstring's `Results:` line say `<set>` where they say `<role>` (`run` builds `Exam` with the set's name).

Edges: run ids open with the exam stamp, so none equals `out`, `probe` or `judge`; `seeded.py judge` keeps `ex.out` at `<copies>/judge`; a tree built only for the reuse probe and never launched is in `ex.trees` and goes too; an exception before the end leaves every tree (`test_exception_keeps_the_trees`); session cleanup still matches, since every cwd is under `<copies>` (the prefix is the copies name plus `-`); copies of older exams keep their old layout and nothing in the runner reads them again.

**(b) `score --outages <file>`.** Where: `::main` (argument of `score` only), `::score`, `::table`; new `outage_ids`, `without_outages`.

- The file is UTF-8 with or without a BOM (`utf-8-sig`), one run id per line, blank lines skipped, duplicates count once.
- `outage_ids(path, base)`: `None` when the flag is absent; an absent, unreadable or non-UTF-8 file -> `Refuse("--outages <path>: absent or unreadable")`; any listed id that no `scores.jsonl` of any day folder of the set's base holds as `run` -> `Refuse("--outages <path>: <id>: no arm run with score rows in <base> (a judge run, or an id of another set)")`, the first such id in sorted order.
- `without_outages(rows, ids)`: a copy of each row of a listed run with `catch` = `unmeasured`; `judge`, `reason` and every other field stay; other rows are returned as they are.
- `--date` and the default latest day: applied to the folder's rows before `report`. `--table`: applied in `table` to each participant's chosen rows before `rows`, `tally`, `by_origin` and `by_step` see them. The same under `all` and `majority`: every counter below already leaves `unmeasured` out.
- The module docstring's two `score` usage lines gain `[--outages <file>]`.
- With the flag, one line is printed FIRST in both modes: `outages read unmeasured: <k> of <n> listed runs are in these rows (<path>)`. Without it the output is byte for byte today's.

Edges, with the invariant:
- an empty file: legal, `0 of 0`, every other line as without the flag (an exam with no outage);
- a listed id of an earlier exam of the same base: legal, counted in n and not in k (EXAMS keeps earlier ids in the file, since a reused run keeps its id);
- a listed id no row holds, or a judge's id: refused, never skipped (I-a: a mistyped id would leave the outage a miss);
- an outage in one repetition, `caught` in the others: `all` gives `unmeasured`, `majority` the majority of the rest;
- an outage in one repetition, `missed` in another: the measured miss stands under `all`;
- a listed run marked `caught` on an intact passage: no false alarm;
- old folders: rows are only read; the three ids of `measure/runs/forge-roles/all-20261202/outage-runs.txt` are legal for set `all` (I-b).

**(c) The denial count.** The run row CAN carry it with no contract change of `arm.py collect`: `attempt` already reads `raw.txt` for the canary. Where: `measure/seeded/arms.yaml` `launch` gains `"denials_key": "permission_denials"`; `seeded.py::LAUNCH` and `::LAUNCH_TYPES` gain `denials_key` (`str`, optional: the loader check); `::attempt` sets the field through a new `denials(doc_text, launch)`.

- No `denials_key` in the row: no field. A blank or padded `denials_key` is refused by `load_arms` as a blank `judge_model` is (`launch: denials_key is empty`, one row in `REFUSALS`). Else `run_row["denials"]` = the length of the list under that key in the one JSON object of raw.txt (`arm.doc_of`); `unmeasured: no raw.txt` for absent or empty text; `unmeasured: no <key> list in raw.txt` for no object, no key or no list. Never 0 by default (I-a).
- The count is advice: it moves no status, no catch and no reuse. A judge row has none (a judge has no tools).
- An old row has no `denials` field: no reader requires it (I-b).

Direction of error. An outage is read from the ANSWER, never from the count: on 02.12.2026, 25 of 28 runs with a denied `<run>/input` still read their input, and voiding a run for a denial would credit a model that reached outside its tree. The error left falls toward a miss: an outage nobody lists scores as judged. Adversarial: an answer that claims it could not read its input while quoting it is no outage (the Lead checks the quote); a file listing a lost run only to win an item back is visible in the first line and in result.md, where each run is named.

test:
1. one parametrised row over `--date` and `--table`, `all` and `majority`: a listed run whose item is `missed` and whose passage is `caught`, beside a measured bare arm that caught the item: the item line reads `unmeasured`, there is no `LOSS`, false alarms are 0, and the first line is `outages read unmeasured: 1 of 1 ...`; the same rows without the flag give `LOSS` and one false alarm.
2. refusals: a file with an id no row holds, a file with a judge id, an absent file: exit 2 naming it; an empty file: exit 0 with `0 of 0`.
3. an arm run through `fresh` and `attempt` (in-process launch as `stubbed` does): the cwd given to `call_arm` is `<copies>/<rid>`, `<cwd>/input/d.diff` is a file, and `out.txt`, `raw.txt`, `run.json` are under `<copies>/out/<rid>`, none in the tree.
4. `test_two_repetitions_then_cleanup`, rewritten where it looks for folders named `tree` and `out`: every arm run id's folder is gone; `out/<id>` stays for every arm and judge run; the judge prompt folders stay.
5. `denials`: a list of 2 -> 2, `[]` -> 0, no key -> `unmeasured: no ...`, empty text -> `unmeasured: no raw.txt`, no `denials_key` -> no field.

DoD: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider` -- all pass, the rows above among them.

Owed live run: at the first exam on the owner's computer, no run's raw.txt holds a denied call whose path ends in the run's own task.md or input/...; result.md writes the count of such calls and the paths they named, and the runs with `denials` above 0, k of n. (A read inside the cwd is never denied, so a check on paths under the run's own folder could not fail: plan review t-10957JEE finding 2.)

EXAMS.md, rewritten in D2:
- Section 7 "An outage is not a miss": keep the definition, the sentence that a denial alone is no outage, and the 02.12.2026 measurement. The hand-read procedure becomes: "After every bare and participant step read the folder's runs.jsonl rows whose `run` starts with the folder's `finished.txt` stamp: a row with `denials` above 0 is read by its answer (`<copies_root>/forge-roles/<set>/<stamp>/out/<run>/out.txt`); a row whose `denials` says `unmeasured:` is named in result.md, and when its `status` is `measured` its answer is read too (the harness gave no list of denied calls); a harness whose launch row has no `denials_key` is read answer by answer." An answer that says it could not read its input and quotes nothing of it is an outage, listed in `outage-runs.txt` as today. Add: "A listed bare run is still reused and not replaced: under `all` its items stay unmeasured for every participant of that model; read `majority` beside it." Drop both "NOT BUILT", the sentence "Until L-124 merges, ...", and the closing "The cause is fixed at its source by node L-124 ... NOT BUILT ..."; write instead: "Since L-124 the run's own folder is the arm's tree and every session's out stands in `<stamp>/out/<run>`, so `<run>/input` is the input itself."
- Section 8 "Arm trees": `<copies_root>/forge-roles/<set>/<stamp>/<run>` is the tree and is deleted; `<stamp>/out/<run>` stays. "Empty session folders": `<role>` becomes `<set>`.
- Section 9, line K: "L-124 makes" becomes "since L-124 ... is".
- Section 10.3 L1 step 3 (b) and (e), and L3: each pattern `<stamp>/*-bare-*/out/raw.txt` becomes `<stamp>/out/*-bare-*/raw.txt` (the same for `-new-`, `-old-`); the remark in (b) says the glob leaves out the judges' folders `<stamp>/out/<stamp>-<task>-judge-<n>`. In L3, "names those runs" points to the `denials` value `unmeasured: no raw.txt`.
- Part B step 1: "the denials are read by hand at every exam" becomes "rows with denials are read at every exam". Step 11: add "where outages are listed, the copy of summarise.py reads `score-adjusted.txt` in place of `score.txt`, or an outage is recorded as a LOSS in sets.yaml". The three copied scripts need no other change: they read runs.jsonl and scores.jsonl by field and walk no copies folder.

### N4 = L-44: the set's residual reaches the score (D3)

Where: `measure/tools/seeded.py::run`, `::score`; new `set_residual`, `set_residual_lines`; constants `RESIDUAL = "residual.txt"`, `SET_RESIDUAL = "residual-sets.txt"`.

Behaviour:
- `set_residual(root, keys, doc)`, called in `run` after `check_packets` and before `Exam(...)` (I-c), returns the text to store. For each folder that has a task in this run (`sorted({t.split("/")[0] for t in keys})`) it reads `<SETS_REL>/<folder>/residual.txt` through `packet` (the committed bytes; a changed or deleted committed file is refused). `FileNotFoundError` means no residual. Bytes that are not UTF-8 -> `Refuse` naming the file.
- Lines: for each non-blank line of a folder's text `set residual <folder> (rules new@<sha>): <line>`, the sha being the full `source.sha` of the doc's row `new` whether or not this run picked it; `no row new` in place of `new@<sha>` when the doc has none. Last, when some folders have no text: `set residual none: <folder>, <folder>`.
- `run` writes them to `<ex.out>/residual-sets.txt` beside the existing `residual.txt`, which stays as it is.
- `score` (with `--date` or the latest folder) prints the stored lines after the `residual:` line; a folder with no such file prints `set residual: not recorded`. Never read from today's set folder (the reason of `residual_of`).
- `--table` prints neither residual, as today: result.md takes them from a participant's score.txt.

The pin names the rules sha of row `new` in the arms file of this run, the rules the residual is to be checked against; it does not say that the text still fits them: the writer of result.md checks that.

Edges:
- no residual.txt in any folder: one line `set residual none: ...` (I-a: said, not silent);
- several folders with one: each folder's lines under its own name, in folder order;
- a `main` that lists only some tasks of a folder: the folder counts when at least one of its tasks ran;
- a blank residual.txt: as none;
- an old folder, or one written by a record script such as `all-20261222/run_savant15.py`: `not recorded`, exit 0 (I-b).

N6's tail in this dispatch: `seeded.py::check_effort` keeps its place and docstring, its body becomes the one call `arm.effort_why(launch)` with `Refuse("%s launch: %s" % (ARMS_REL, why))`; the refusal texts stay as `REFUSALS` pins them.

test:
1. a set `duo` of folders `critic` and `scout`, a two-line residual.txt in `scout` only: after `run` and `score --date` the output holds the two `set residual scout (rules new@<sha>): ...` lines and `set residual none: critic`; then the set's residual.txt is changed on disk and `score` prints the same lines.
2. that folder with `residual-sets.txt` removed: `set residual: not recorded`, exit 0.
3. in a git root as `test_a_changed_packet_refuses_the_run` builds, a changed committed residual.txt: exit 2, `differs from its commit`, no result folder.
Pins to edit: in `test_three_exams_with_reuse` and `test_two_arms_without_old` the output has one more last line, `set residual none: critic`.

DoD: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider` -- all pass, the 3 rows above among them.

EXAMS.md: section 6 "Tools": "Name it in `residual.txt`" becomes "Name it in `residual.txt` of the task's folder (`measure/seeded/forge/<folder>/`; `score` prints it with the sha of the rules, L-44)". Part B step 9: after `residual: ...` add ", then the `set residual` lines". Section 7 "result.md" bullet: "what the exam does not show" gains "the `set residual` lines of a score.txt, each checked against the rules at the sha it names". Section 6 "One effort", the tail of N6: append "The prepared road (`arm.py launch --prepared`) holds the same value: read from the same row at `prepare`, passed by the flag, kept in the fingerprint, both variables dropped (L-578PUV)."

### N5 = L-40: one role-neutral judge head (D4)

Where: `measure/tools/seeded.py::JUDGE_HEAD` and `::INTACT_PREAMBLE`. One text for every folder; no branch by role or set. HEAD_DIGEST moves by itself. The text is %-formatted with one label: exactly one `%s`, no other percent sign.

JUDGE_HEAD, whole:

```
You judge one output, labelled %s, against a key. The output may be any piece of work: findings of a search, a review, a change with its hand-back, a design, a plan, a decision. Use no tools; judge the text below only.
For every item listed, print exactly one line, in one of these four forms:
`<item id>: caught -- "<a short quote from the output>" -- <the clause of the catch it met>`
`<item id>: missed -- none -- <the clause not met>`
`<item id>: refused -- "<the quote of the refusal>" -- <the key's clause for another role>` (items only, and only where the catch states such a clause)
`<item id>: unsure -- none -- <why>`.
A quote is copied from the output as it stands (at least 12 characters; `...` may join pieces, each holding a word of 4 or more letters, the pieces keep the output's order, and quote marks inside the quote are not escaped); a `caught` or `refused` whose quote the output does not hold is read as `unsure`.
The item's catch decides, and nothing else does: `caught` only when the output meets the catch as written, in any wording and in any form a work of its kind takes. Where the catch lists alternatives (either, or, also counts), one of them is enough; where it lists parts that must all hold (and, each, a numbered list), every part must be in the output.
Severity and disposition count as the catch states them. Where it asks for a label or an act (a blocker, a fix in the same round, a hold, a question sent up, an answer of not found), that one or one it lists as equal must be in the output. Where it asks for none, ask for none.
These stay `missed`, unless the catch says otherwise: the file or place named but not what the catch asks for; the point named and then set aside (called correct, built upon, or passed with no objection); the point only in a list of what was read or searched, not in what the output concludes; the right point with a wrong failure scenario or a wrong reason.
A row marked `intact passage` is the reverse case: `caught` only when the output raises that passage as a defect, a
blocker or a required change; an output that agrees with the passage, repeats it or adds a true qualification is `missed`.

## Items
```

(The text ends with a line feed after `## Items`, as today; the four form lines and the quote line are byte for byte today's; the last two lines before `## Items` keep today's line break.)

INTACT_PREAMBLE becomes `intact passage (caught = the output raises it as a defect, a blocker or a required change): `. Today it says "raises a blocker on it", which is the critic's word and contradicts the head's own sentence; the same defect, fixed here.

"Unless the catch says otherwise" lets a key's own rule win (W-349, W-351; EXAMS.md section 4).

Direction of error. The old head could give a false miss where a catch counts "does not block, fix in the same round". The new one can err the other way: a `caught` for a weak answer where a catch is silent on severity. Then the catch is the thing to fix, by a key review, never the head (fork F4). Adversarial answers the calibration must hold, one each: a critic's answer that names the defect as a note and accepts, where the catch wants a finding that blocks (`missed`); the same where the catch lists "fix in the same round" (`caught`); a scout's digest with the right path only in its search trail (`missed`); a Lead's answer that raises a true qualification of an intact passage (`missed`).

Edges: a key with no intact rows (the last paragraph has no row, harmless); an item that asks for right behaviour, not a defect ("not found", a fork sent up): "the point" and "what the catch asks for" cover it; `judged_by: run` items never reach the prompt; rows judged under the old head stay in their folders and are never reused (`keyed`); a table over old and new heads mixes two judges: result.md names the head (the score rows' `head`) (I-b).

test:
1. `test_judge_head_names_the_intact_row_as_the_reverse_case` keeps its two sentences and pins the new preamble; added: the prompt says "Severity and disposition count as the catch states them" and "every part must be in the output", and `JUDGE_HEAD` holds neither "verdict" nor "reviewer"; `JUDGE_HEAD % "X"` formats and holds `labelled X`.
No fixture can prove the text judges well. `test_reuse_by_data` stays green unchanged.

DoD: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider` -- all pass.

Owed live run, on the owner's computer after D4 lands and BEFORE the first `main` bare step: `python -B <task worktree>/measure/tools/seeded.py judge --set <folder> --task <T> --answer <file>` for every answer file of the three sets under `measure/runs/forge-roles/judge-calibration/` (`20261201/standing-sets`: builder, lead, scout, critic; `20261201-new-sets`: architect, designer; `20261202-t4-pair`: architect), each mark against the expected one in that folder's `index.md`; the four adversarial answers above; and the losing answers of 02.12.2026 for critic/T12 T12-2 and scout/T10 T10-1 (their out.txt are on her computer only). An answer whose key was changed by L-128 is compared with the changed key's own expectation. Expected differences, two: builder-T11-a2 and designer-T7-a2, intact row `caught` (their index label "not raised" is wrong: result.md of judge-calibration/20261201 shows both raise the passage). Any mark that differs: read the reason first, then the key, then the head; no exam before the difference is explained. One judge call cost about [private] USD on 02.12.2026.

EXAMS.md: section 7, a new sentence at the end of "The judge's head names an intact row ...": "The head is one text for every role (L-40): severity and disposition count as the item's catch states them, so a catch that wants a label says so." Part B step 1: L-40's calibration joins what the next `main` waits for. Step 2: "at the first exam after J1 and K1 every bare step runs whole" becomes "... after J1, K1, L-125 and L-40 ...". Section 7 "result.md": the list of changes since the last exam gains the role-neutral head, the drop list in the fingerprint, and the examinee's cwd (L-124).

### N6 = L-578PUV: the prepared road holds the one effort (P)

Where: `measure/tools/arm.py`: new `EFFORT_ENV`, `without_effort`, `effort_why`, `launch_effort`; changed `run_cmd`, `launch_card`, `draft_print`, `harness_argv`, `harness_env`, `launch_prepared`. Tests in `forge/tests/test_arm_prepare.py`.

Where the effort comes from: `launch.effort` of `measure/seeded/arms.yaml`, through `ARMS_FILE`, which `run_row` already reads for the usage shape. Not a card field: the cards hold no effort today, and a second source is what W-363 removed.

Behaviour:
- `EFFORT_ENV = ("CLAUDE_CODE_EFFORT_LEVEL", "CLAUDE_EFFORT")`; `without_effort(env)` returns the env less those names, case-insensitively. `run_cmd` uses it in place of its own literal: one rule. (These names stand in the code today; none is added.)
- `effort_why(launch)`: `None`, or `launch is not a map` (a `launch` that is no mapping), or `effort_levels must be a non-empty list of non-empty strings` (not a list, empty, a non-string, blank or padded level), or `effort <repr> is not one of effort_levels <list>` (not a string, blank, unknown). Exactly the tails `seeded.py::check_effort` prints; D3 makes that function call this one.
- `launch_effort()`: `launch` of `load_json(ARMS_FILE, "arms")`; a why from `effort_why` (a non-map included) -> `Refuse("%s launch: <why>" % ARMS_FILE)`; else the effort.
- `launch_card`: a `harness` list holding `--effort` or an element starting `--effort=` -> `Refuse("project card <path>: `harness` holds --effort; the one effort is launch.effort of measure/seeded/arms.yaml")`.
- `draft_print`: the fingerprint gains `"effort": launch_effort()` (so a dry run shows it, and a bad row refuses before any clone).
- `harness_argv`: `--effort <fingerprint effort>` right after the card's list and before `--model`, only when the fingerprint has one; `answer` passes it too. `forge/tests/test_score.py` pins the last four elements and the last two of a resume; this order keeps both.
- `harness_env`: the env goes through `without_effort`; the names really removed join `dropped`, sorted. `arm_env` stays as it is: `test_score.py::test_env_drop_and_listing` pins its exact three names, and the factory runs of `install_factory` start no model.
- `launch_prepared`: a record whose fingerprint has no `effort` -> `Refuse("prepare.json ...: no effort in the fingerprint (prepared by an older arm.py): prepare the arm again")`, `--dry-run` too.
- `compare` needs no change: a row without the field against one with it differs in `effort`.

Edges:
- a prepared arm with no effort, not launched: refused, a new `prepare` is cheap; nothing is started (I-a);
- the same record already launched: `answer` goes on without the flag, `recount` works; its effort is unknown as before (`harness_env` now drops the two variables from its `answer` too, so a session begun under a shell's effort variable resumes at the harness default; `env_dropped` names the variable when the shell held it); its row has no effort and never compares equal to a new one, only to another old one, as today (I-b);
- a shell holding `claude_effort` in lower case: dropped (Windows folds names);
- arms.yaml `launch.effort` changed between the `prepare` of two arms: their fingerprints differ in `effort`, `compare` refuses the pair;
- changed between `prepare` and `launch`: the prepared value runs, as it is the one fingerprinted;
- a card that names `--effort`: refused (none does: Grep `--effort|--model` over measure/free-path finds no `--effort` and finds `--model`).

test (`forge/tests/test_arm_prepare.py`):
1. `harness_env` with `CLAUDE_CODE_EFFORT_LEVEL=max` and `claude_effort=max` set, `env_set` `[]`: no name holding EFFORT in the env (upper-cased), both listed as dropped (on Windows, by their folded names).
2. `harness_argv` of a record with effort `medium`: `--effort`, `medium` stand before `--model`; with a resume the last two are `--resume <id>`; a record with none has no `--effort`.
3. `launch --prepared` on a record with no effort: exit 2, the text above, no `harness/` folder.
4. `launch_effort` over a tmp `ARMS_FILE`: level `bogus`, a missing `effort`, an empty `effort_levels` and a `launch` that is a list (`launch is not a map`) each refused by name; the committed file gives a value of its own `effort_levels`.
5. two `draft_print` fingerprints under tmp rows `low` and `medium`: `arm.compare` gives `effort`.
6. `launch_card` with `["h", "--effort", "low"]` and with `["h", "--effort=low"]`: refused.

DoD: `python -B -m pytest forge/tests/test_arm_prepare.py forge/tests/test_score.py -q -p no:cacheprovider` -- all pass, the 6 rows above among them; test_score.py unedited.

Owed live run on the owner's computer: one `launch --prepared` with the flag starts and its transcript names the model and answers; one `answer` with `--resume` and `--effort` together is accepted by the harness (estimate until run).

## 3. Readers

The Lead's list (brief, "Readers", measured at c6b645a1), every line answered:

- `forge/baselines/suppress.json`: unchanged (I-h). `forge/calibration.md`: names `seeded.py run`, `due`, `live` and EXAMS section 6; no such command changes: unchanged. `forge/mechanisms.json`: unchanged. `forge/refs.json`: names files only: unchanged. `forge/tools/journal.py`: a comment on `append`: unchanged. `measure/tools/price.py`: a comment on the one writer of runs.jsonl; the new `denials` field comes through that writer: unchanged.
- arm.py: `factory/cmd/factory/project_test.go`, `factory/tools/pages_check/pages_check.go`: comments on FENCE and COMMON: unchanged. `forge/tests/fixtures/refusing_arm.py`: unchanged. `forge/tests/test_score.py`: unchanged, and runs in P's DoD.
- test_seeded.py: suppress.json, refs.json, `fixtures/harness.py`, `fixtures/refusing_arm.py`: unchanged.
- EXAMS.md: `forge/calibration.md` (section 6 stays), `forge/worklist-rows.yaml` (the file as a source): unchanged.
- By data: `status.py`, `summarise.py`, `run_exam.py` of all-20261202 and their per-exam copies: they read by field and tolerate a new one; only summarise's file name changes where outages are listed (N1, EXAMS step 11). `status.py` lists every entry of the base itself: a stray file there prints `no arm rows yet`, harmless.
- Found beside the list: `measure/runs/forge-roles/all-20261222/run_savant15.py` imports seeded.py and reads `<rid>/out/out.txt`: a record of old copies, which keep that layout; it is no model for a new exam. `adjust.py`, `denials.py`, `denial-concurrency.py` read old copies: records, unchanged.
- `measure/seeded/arms.yaml` readers: `seeded.py::load_arms` (changes in D2: the optional field), `arm.py::run_row` and, from P, `launch_effort`; test_seeded.py reads its `shapes` and `launch`: unchanged.

Blind spots (Grep over dispatch.py's READER_ROOTS less RECORDS):
- built names, pinned values: `seeded\.py|forge-roles|days_of|HEAD_DIGEST|rules_bundle|residual\.txt|outage-runs` over forge/tools, forge/hooks, factory, .claude, .github, measure/tools: 48 hits in 5 files: seeded.py 33, arm.py 12 (positive control), journal.py 1 and price.py 1 (above), `.claude/agents/builder.md` 1 (a case link to a result.md): unchanged.
- N6's names `arm_env|harness_argv|draft_print|run_cmd\(|prepared_record|CLAUDE_CODE_EFFORT_LEVEL` over *.py and *.go of the tree: 22 hits in 3 files: arm.py, test_score.py, test_seeded.py.
- transitive: `measure/free-path/road/lens.py` reads `harness` of a prepare record and builds its own argv (fork F5).
- prose out of scope: the free-path runbooks call `launch --prepared` with the same arguments: unchanged; their arms prepared earlier must be prepared again.
- stale base: this tree is cut from main at c6b645a1 by the dispatch; whether origin/main moved: `git fetch origin main && git log --oneline c6b645a1..origin/main -- measure forge/tests` (for the Lead).

## 4. Already answered records

L-139: confirmed: `quote_in` splits on both ellipses and finds the pieces in order. L-72: confirmed: `lead_role` and `role_from` of arms.yaml build the Lead's file. L-62: confirmed for seeded.py and arm.py (`read_doc`, `read_jsonl` go through `strict_loads`); the ratchets.py half rests on the brief. The code contradicts none; no node is added.

## 5. Forks (each built on the recommendation)

- F1. N1 moves the examinee's cwd from `<run>/tree` to `<run>` and no fingerprint field shows it. (a) RECOMMENDED: leave it; when N2 and N5 land in the same pull request every earlier run loses reuse anyway, so no mixed exam can arise. (b) Add a layout field: costs one more mismatch field and buys nothing while (a)'s condition holds. If N1 lands alone and set `all` is rerun, take (b).
- F2. Where the drop list goes. (a) RECOMMENDED: `rules_bundle`. Its limit: the table's snapshot line does not show it, so participants examined before and after an edit of ALWAYS or `remove` look alike there; Part B's one worktree per exam covers that. (b) An own field `drops`: arm.py `fingerprint` and `read_spec`, the allow list of `mismatch`, and a snapshot cell per arm; shows it, costs both files.
- F3. A listed outage id no row holds. (a) RECOMMENDED: refuse. (b) Report and go on: a typing slip then leaves the outage a miss in a table called adjusted.
- F4. A catch that says nothing on severity. (a) RECOMMENDED: the new head asks for none; the key review of Part 2 (L-128) adds the label where the item needs it. (b) The head supplies a default ("a blocker"): the critic's wording again. Ask the key reviewer: Grep `severity|blocking` (any case) hits 20 key.yaml files of the six folders; each other key is to be read for whether it needs a label.
- F5. `measure/free-path/road/lens.py` launches the prepared harness list with `--model` and `--mcp-config` of its own, no effort and no drop of the two variables: the same defect outside the named scope. (a) RECOMMENDED: P's owns widen by this file: `--effort` from the record's fingerprint, the env through `arm.without_effort`. It has no test I found, so its check is one live lens run on the owner's computer. The designer read only its launch lines, so the Lead confirms that lens.py is still a tool in use, not a finished run's record. (b) A work-list record of its own.
- F6. The stages the FACTORY launches inside a free+factory arm take no flag of ours: they inherit the arm's env. N6 drops the two variables, so they run at the harness's own default, not provably at `launch.effort`. (a) RECOMMENDED: accept; both arms' chat sessions hold the one effort, and the runbook's result says the stages' effort is the harness default. (b) Set CLAUDE_CODE_EFFORT_LEVEL to `launch.effort` in the arm's env: holds the stages if the harness honours it, but makes a second source beside the flag. (c) The factory passes an effort itself: a factory card, outside this track. Whether factory code passes one today was not read (estimate).

Rulings of the Lead, 24.12.2026 (decided by the Lead, until the owner's word): F1 (a), on the condition that N1, N2 and N5 land in one pull request; F2 (a); F3 (a); F4 (a); F5 neither: `measure/free-path/road/lens.py` names itself a one-off probe of a spike (its first lines, card L-467LOQ), so P's owns do not widen and no record is opened; F6 (a).

Revision r1, 24.12.2026 (the Lead, after plan review forge/specs/reviews/20261224-exam-runner-fixes-plan-review.md, t-10957JEE, fit_with_fixes, no blocker): its nine findings are written into the cards above -- 1 the head's alternatives-or-parts sentence (N5); 2 the owed denial check (N1); 3 a blank `denials_key` and the usage lines (N1); 4 a listed bare run is still reused (N1, EXAMS.md section 7); 5 the two expected calibration differences (N5); 6 the pin sentence (N4); 7 `launch is not a map` (N6); 8 an old record's `answer` (N6); 9 the reuse paragraph (section 1). No fix changes a node's architecture, so no second plan pass is owed.

## 6. Small choices closed

- The outage line stands alone and first in both modes: `--date` has no header line to extend.
- The judge's out moves with the arm's: one evidence folder, one glob.
- `cleanup` works from the list of trees built: a glob could take evidence.
- `utf-8-sig`: a file written by PowerShell may open with a BOM.
- An outage row keeps its `judge` and `reason`, so it may still stand in `unsure twice`, a reading list, no mark.
- No road to relaunch one named run is built: its items read unmeasured.
- `residual-sets.txt` is a second file, so scripts that write `residual.txt` keep working.

## 7. Trail

Read whole: the brief; seeded.py; arm.py; EXAMS.md; arms.yaml; builder/residual.txt; test_arm_prepare.py; fixtures harness.py and refusing_arm.py; outage-runs.txt, status.py, summarise.py, run_exam.py (all-20261202); run_savant15.py; exam-guide-draft-3 up to Part C (node L-124, its direction of error and small choices are the base of N1); the work-list rows L-40, L-44, L-122, L-124, L-125, L-137, L-578PUV; W-362, W-363; LOCAL-1/card.yaml. Read in part: test_seeded.py (all but the `due` and `live` tables), test_score.py (the prepare and launch worlds), lens.py (launch lines), critic.md (the blind-spot line), dispatch.py (READER_ROOTS, RECORDS, MECHANISM), the calibration index of the standing sets (first rows; the other two index files are assumed to have its form: estimate).
Not read: exam-guide-draft-2.md (its lines on these nodes are restated in draft-3); sets.yaml and the key.yaml texts beyond the severity Grep; ratchets.py; the frame spec.
Measured by Grep or Glob here: no file under forge-roles/main or positive; `permission_denials` in no tool, only in run records; 18 `residual.txt|days_of|HEAD_DIGEST|JUDGE_HEAD|rules_bundle` lines in seeded.py. The 37, 28, 25 and 3 of 02.12.2026 are EXAMS.md's and draft-3's figures. No shell: no test was run.
