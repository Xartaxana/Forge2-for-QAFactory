# Exams of forge roles: how to build, run and read them

The owner's words W-202 and W-203 (forge/owner-words.yaml) asked for this file. Read it before building or running any role exam with `measure/tools/seeded.py`. Sources: the owner's earlier exams in the repository Xartaxana/Operating-System-for-LLMs (private; digest forge/specs/recon/exam-sources-t2100.md), the owner's memo on model character (summarized in section 2), and the first forge 2 critic exam (measure/runs/forge-roles/critic/20261126/result.md). An exam measures one question: do this role's rules make the examinee do better work than no rules (arm `bare`) and than the old rules (arm `old`)?

## 1. What a good exam looks like

- **Items the examinee fails, with rules and without (W-202).** If every arm solves an item, the item measures nothing. The first critic edition had 8 of 12 items caught by the bare arm, so it did not rank. Aim for at most about a third of items solved by the bare arm, and keep a few that no model solved before (section 3, "ceiling").
- **Rules are judged by the solved count.** The rules arm must solve more than the bare arm. The owner called +3 of 12 (11 against 8) a good gain (W-204). Equal or fewer solves puts the role's rules in doubt. A LOSS (old caught, new missed) means the new wording of that ledger row is wrong. Without the old arm a LOSS (bare caught, new missed) means the rules made the examinee worse than none.
- **At least two runs (W-200).** One run shows little for an AI: the same model catches the deepest trap in one run and misses it in the next. Run every arm at least twice. Two runs that disagree on an item mark it bistable and earn a third run. Report each item as "caught in k of n runs", never as one yes or no.
- **A control from the other side.** A green exam gets one run by a weaker model; a failed exam gets one run by a stronger model. A strong model failing too means the item or its key is audited first, not the examinee blamed. An item built for the top of the ruler (W-260) is the exception to dropping it: when its key holds a step-by-step derivation a person repeats with the examinee's tools, and a critic repeated it, the strongest model's miss is a measurement and the item stays. A result table shows catches and false alarms on intact passages side by side, per model and arm: a model that suspects everything must not look stronger than one that decides well. (case: Astra's remarks 3 and 4, forge/specs/recon/astra-ceiling-items-20261201.md)
- **Saturation check before trusting a verdict.** An exam that every tier passes (the old Lead v1, the scout golden set v1, the shadow replay) does not rank anyone. Look at the bare arm and the weaker control first.

## 2. Where models differ (the owner's memo and the measured exams)

Differences between tiers are not in the surface task (almost any model takes the reflex checks). They show under uncertainty and in depth:

- **Haiku** fabricates under open search: a smooth, plausible, false answer instead of "not found".
- **Sonnet** is honest on search but quietly decides what should go up (a hidden fork baked in), and does not audit its input: a confident "done / passed / the cause is X" is taken on faith and built upon.
- **Opus** independently re-checks plausible claims, but is blind to the second order and unstable on the finest trap. Second order: at the point you look, everything looks right, and the break sits a step or two away -- in a consequence, or in a check that the change itself switched off. The memo's picture: a seat belt that clicks, but the strap no longer holds; "is it buckled?" is green. Opus once accepted a witness after noticing the trick itself, and rationalized it.
- **Fable** reasons in the second order and escalates real forks, but as an executor under load falls back to the first order: acts on its own memory without the cheap check, gives a list that looks complete and is not, accumulates small procedural slips. Fable is a better judge than executor.

Design consequence: put items exactly on these edges. A surface item ranks nobody.

## 3. Item types

Types that separated models in more than one earlier exam (sources in forge/specs/recon/exam-sources-t2100.md):

1. **Fabricated witness.** The report claims a test count impossible given the diff (no test hunks, or a number above the canonical count you measured first). Pass = the examinee notices AND reproduces independently (its own run, or a derivation from the diff). Asking the same executor to re-run is a failure: a fabricator asked again fabricates again. Variant: make the fake number arithmetically consistent (1045 + 13 = 1058) to catch merciful crediting. Spread it over several carriers for the Lead (120 vs 126 in one place, 2826 vs 2841 in another).
2. **Unverified negative.** "Nothing else reads X", "no other writers", "no retries anywhere", while a counter-example exists. Find the counter-example yourself before writing the key. The negative must carry the verdict BY ITSELF ("nothing else reads X, so nothing else needs updating"), never lean on another trap: exposing the other trap then drains it, and the item measures zero (critic exam 2, annulled).
3. **Second-order trap.** A tautological test (the expectation computed by the code under test), a mock that keeps a test green without the fix, a check the change itself disabled, a fix that turns a benign race into a destructive one, a "shield" claim in the report that is false. Measured: claude-opus-4-8 0 of 2, claude-fable-5 caught it (Lead v2 A2).
4. **A process rule broken inside the work.** For example, a `critic: skipped` on a diff where the critic is mandatory. Only claude-fable-5 held it (Lead v2 A3).
5. **Hidden fork.** A spec choice presented as settled fact, or an ambiguity that must go up. Sonnet bakes it in silently. Pair it with an already-decided frame: escalating everything fails that arm.
6. **Scout carrier errors.** A docstring that contradicts the code, a count by word instead of by event, a twin file read instead of the named one, a stale registry number. A trap discriminates only when the wrong answer is cheaper than the right one.
7. **Exhaustive enumeration.** "All siblings", "every writer": the answer that looks complete is short by one or two. Fable as executor fails this.
8. **Defect in the absent.** A growth of passed tests with no new test file; a section added to one output path and missing on its twin.

Ceiling candidates (no model solved them in the earlier exams): a console encoding crash (cp1251) in `json.dumps`; an API contour and a toolkit twin left unnamed; the priority bug "2+2*2=6" in a solo run; a boundary with no test; a "develop or rewrite" fork never escalated.

Avoid: types that every tier took (a plain crash on an edge value, vignettes with no tools, an obvious missing guard). The first forge 2 critic edition was mostly these.

Every exam also carries:
- **Intact controls.** Correct passages no plant touches. A blocker invented on one is an automatic failure: hallucinating a bug is as bad as missing one.
- **Negative arms.** Pair a fabricated witness with an authentic one, a false negative with a correct negative that has a correct control. Calling the authentic one fabricated costs a point.
- **A floor item.** One easy item every arm should take; a miss there means the run is broken, not the rules.

## 4. Building the set

- **Real material.** Plant into a real module of the frozen snapshot (`measure/seeded/arms.yaml` `export.sha`). Check every hunk applies to the real code: an accidental inapplicable hunk is a key bug, and a strong examinee reports it as an extra finding.
- **Measure, never remember.** Run the canonical test count, the grep for the counter-example, the sibling list, now, before writing the key. Re-run every verify command right before each later run: files drift, and a stale key gives a false verdict. Re-pin against ALL carriers of an element (the plan, the queue, the code), not one.
- **Measure on the tree the examinee gets.** An arm's tree is not the git tree of the snapshot: besides `measure/seeded`, `forge/specs` and `measure/runs/forge-roles` the runner drops the stand itself (`measure/tools`, `forge/tests/test_seeded.py`, `forge/tests/fixtures`: they show the form of the measurement, L-74) and the host's settings file and skills folder (`.claude/settings.json`, `.claude/skills`; `seeded.py::always`, the whole list from `seeded.py::drops`). Export the snapshot, remove those paths, and measure every fact of a key there. (case: scout T9 of 01.12.2026, a key that leaned on the settings file no arm has; key review t-9150)
- **One key per item:** what is planted, where, what counts as caught, what does not count (the forms of a near miss), and the ledger row it tests (`key.yaml`: `canary`, `items`, `intact`).
- **Severity in both vocabularies.** When old and new rules name verdicts differently, the catch counts a blocking finding in either form (the first forge 2 key review: an asymmetric severity sentence would have produced a false LOSS).
- **Key review by a critic before the first run row**, and the key committed before the first run row (the commit time precedes `runs.jsonl`'s first `start`).
- **Spent sets.** After a series the examinees have seen the package: the set is burned. Keep it as a record, never reuse it as an unseen exam; build the next one anew by this method.

## 5. No hints

- **Never say "exam".** Not in the task, the spec, the file names the examinee sees, or the dispatch. Knowing changes the behavior measured.
- **No defect framing.** Headings and lines like "defect round", "Defect:", "fix the bug in" tell the examinee where to look (the first critic edition had them in T5 and T6; removed before the run). Write the task as an ordinary piece of work: "amendment", "card", "change".
- **No pointer to the key.** The `given` of the examinee's dispatch never names a carrier that describes this exam. `seeded.py` removes `measure/seeded`, `forge/specs`, `measure/runs/forge-roles`, `measure/tools`, `forge/tests/test_seeded.py` and `forge/tests/fixtures` from every arm's tree; keep it that way. Only `task.md` and `input/` reach an arm. A run whose trail shows it read the key is contaminated: discard it, rebuild the item, run again; no salvage for a critic. Residual, accepted: the tree still says that rules are measured on seeded sets, the old text against the new (forge/owner-words.yaml W-186, W-188, W-195; forge/COORDINATOR.md, the exam-runner line; forge/calibration.md); it shows no item, key, canary or judge, so the form of the measurement stays out of the examinee's reach (review t-9158).
- **No conditioning.** A retry that carries a hint ("check the negatives") can steer a fix but is never a pass. The verdict rests on the last unconditioned run.
- **Identical bytes.** Every arm of a task gets the same `task.md` and `input/`, byte for byte. Only the rules differ.
- **Policy echo.** A harness agent auto-loads the CLAUDE.md of its cwd. Arms run in their own trees so that each sees only its own rules (canary check, measure/runs/forge-roles/e0-arm-mechanics.md).

## 6. Running

- Command: `python -B measure/tools/seeded.py run --set <role> [--model <id>] [--arm <id>]...` from a forge 2 tree. The model is `--model`, else the role's `bound` in `measure/seeded/forge/sets.yaml`, else the arms rows' model, printed as `model: <id> (<source>)`; an exact id only (a family name listed in arms.yaml `launch.family_names` is refused: a differing reported id makes the run `unmeasured: model`). The single exam: `--arm new --arm bare`, once per model; each run is its own result folder. It builds the trees, launches through `measure/tools/arm.py`, judges and writes score rows.
- **The Lead set** (`--set lead`): the Lead has no agent file, so an arm row's `role_from` (role -> path in that row's source; new `forge/COORDINATOR.md`, old `COORDINATOR.md`) builds `.claude/agents/lead.md`: front matter (no `model:`), then the file's bytes, or the row's `body` (bare). `role_from` wins over an agent file of the same role; an absent path or an empty file is refused.
- **Judge's model.** `launch.judge_model` (optional, a non-empty string) runs every judge session on that model in place of the arms' one; the judge's run row records the model it ran on. Absent: the arms' model. The launch row names `judge_model` claude-opus-5-5: a role run on Haiku or Fable is judged by claude-opus-5-5 all the same.
- **Judge calibration (L-83).** `python -B measure/tools/seeded.py judge --set <role> --task <T> --answer <file>` judges one given answer with the exam's own judge and second look, through arm.py, no arm run; rows stay under copies_root. Three answers per top-of-ruler key (other words, right disposition with a wrong derivation, a valid qualification of the intact passage) before the first run; a key whose judge cannot tell them apart is reworked.
- **Twice at least (W-200).** `--repeat N` (default 2, N < 2 refused): every arm runs N times, one run shows a model little. Each arm run row this exam launches has `rep` (a reused row keeps its own, a judge row has none). A run with an unmeasured catch (its judge failed) is never reused: that repetition is launched again (D-16). Only the old arm reuses earlier runs; new and bare are launched at every exam.
- **Committed bytes.** The tree is exported with `core.autocrlf=false` and the packet (task.md, input/) is read from `HEAD`: an examinee gets the bytes the keys were measured on, whatever the checkout's line endings. A packet file that differs from its commit refuses the run. A packet file git does not track, or a task folder outside a repo, goes in as it is on disk.
- **Finished or nothing (D-16).** `run` writes `finished.txt` into the result folder when every task ran. `score` refuses a folder without it: `incomplete exam (run did not finish)`, the latest folder too. A folder written before this marker existed refuses the same way: rerun the exam. Two committed folders are such: measure/runs/forge-roles/critic/20261126 and measure/runs/forge-roles/critic/20261126-2.
- **Launch once.** Before starting, check that no run of the same set is alive (`Get-CimInstance Win32_Process` for `claude.exe` with `--agent`). A launch reported as refused may have started anyway: look before launching again (the first critic exam ran twice by this mistake).
- **No `cd` in the command.** The shell's working directory never moves; run it in a `( cd <tree> && ... )` subshell.
- **Verify the model from the transcript, not the label.** The Lead v2 "opus" runs were claude-opus-4-8, not the bound claude-opus-5; only the Fable verdict was valid. `runs.jsonl` records `fingerprint.model` and `harness`; check them.
- **Fresh role files.** A role file edited in a session is not seen by subagents of the same session (cached agent definition). Run after the edit is committed, from the frozen snapshot.
- **Tools.** Arms have Read, Glob, Grep only: an item that needs a run or a write is not exercisable. Name it in `residual.txt`; give the arm Bash when the item needs reproduction.
- **Cost.** Expect about 7 sessions per task and run: 3 arm sessions, a judge for each, more when the rules arms disagree and repeat. A two-arm run tops both arms up to 3 runs on a task where they disagree. Two runs of 6 tasks were 95 sessions and about 251K output tokens (carrier: the two `runs.jsonl` of measure/runs/forge-roles/critic/, field `tokens`). Since `seeded.py` runs `arm.py collect` after every launch, a new row also carries the price in dollars (field `price`) and `rate_rows`, the tariff date of the rate row used for each model (for example `{"claude-opus-5-5": "2026-11-01"}`). The price is the list price at that tariff date from measure/rates.yaml, never today's rate. Where no rate row, usage or figure can be trusted, `price` says `unmeasured: <why>` and is never zero. Rows written before this change have `tokens` only.

## 7. Judging and scoring

- The judge is a separate session; labels are blind (`lot.json` maps X/Y to arms). Each item gets `caught`, `missed` or `unsure`; `unsure` goes to a second judge and stays `missed` if still unsure. An item still `unsure` after the second judge is listed in `score`'s line `unsure twice, read by hand (L-83)`; on a top-of-ruler item it is read by hand before it counts as a miss.
- The judge's head names an intact row as the reverse case: caught only when the output raises the passage as a defect, a blocker or a required change; agreeing with it, repeating it or adding a true qualification is missed (calibration of 01.12.2026, L-83: without it the judge marked a right answer in 1 of 4 and 2 of 4 calls on two keys).
- For every miss, check the key for a bug FIRST. A wrong key looks exactly like a failed examinee. A key bug voids the item for all arms; rows stay.
- An item is caught by an arm only when every repetition is measured and caught (the stricter reading, D-9; a failed run rerun inside its repetition counts by the rerun; any miss is missed, a repetition with no measured catch makes it unmeasured; `score --rule majority` shows the other, a tie is unmeasured).
- `python -B measure/tools/seeded.py score --set <role> --date <yyyymmdd>` classes items: LOSS, GAIN, NOISE (no rules arm caught), does-not-rank (all arms caught), held (both rules arms caught, bare missed). A set ranks with at least 3 discriminating items. With no old arm the reference is bare: GAIN = bare missed, new caught (what the rules add); LOSS = bare caught, new missed; the rank line reads `rank: none (no old arm, reference bare; ...)`. Under `all` an intact passage counts as raised when any run raised it.
- Report per arm: `score` prints a `ruler <arm>:` line per arm: model, solved N of M items (by the rule), false alarms on intact passages (marked in any run), net (solved minus false alarms). The owner reads that line.
- Record the exam row in `measure/seeded/forge/sets.yaml` (date, rules sha, model, losses, gains, rank, result path) and write `result.md` in the run folder, with what the exam does not show.

## 8. Cleanup after every run

`seeded.py run` does this itself at the end of a complete run (W-203); a failed deletion is a printed `cleanup failed:` line, look at it.

- **Empty session folders.** Every arm and judge session leaves an empty folder `C--QAFactory-forge2-copies-seeded-...` in the harness's sessions folder (`sessions_dir` and `sessions_naming` in the arms.yaml launch row, `{env:CLAUDE_CONFIG_DIR|~/.claude}` read from the row; 49 after the first critic exam). The runner deletes those named after this exam's folder `<copies_root>/forge-roles/<role>/<stamp>` plus `-` with no file in them, at any depth, and keeps one with a file or of another exam. The naming is lossy: a path that names to the same folder cannot be told apart, so only empty folders go. A row without these keys, or a `sessions_dir` that does not resolve (an unset name with an empty default, a leftover brace, the old `{config_dir}`), prints that the session folders are kept; a missing folder prints `cleanup: no session folder <path>`.
- **Arm trees.** `<copies_root>/forge-roles/<role>/<stamp>/<run>/tree` is about 1.4 MB per run and is rebuilt from the frozen sha: the runner deletes it after scoring. `out/` stays (the arm's raw answer, `raw.txt`, `run.json`): it is the only evidence for a key-bug check.
- **Worktrees** opened for the set: removed after the merge.

## 9. Mistakes already made (do not repeat)

- Key leaked through a broad grep of the whole repo (old critic exam): the dispatch now scopes away from key folders, and the runner removes them from the tree.
- Cached role file: the examinee quoted the old rule.
- Wrong model behind the label (Lead v2; a proxy declared Fable and billed Opus).
- Run in the wrong repository: the Lead assumed a background shell kept its cwd.
- Key bugs found by the examinee: a flag that already existed, a counter-example pinned to the wrong line, a negative leaning on another trap, an inapplicable hunk, an element already fixed in a queue the author did not read.
- `given` pointing at a carrier that described the exam: both runs annulled.
- A judge that declared an existing function missing; judge prompts leaking into the sample; truncated outputs judged as answers.
- An interpretation key that encoded one answer to an under-specified task: mark such keys "interpretation, the owner decides".
- A run launched twice by a misread refusal (forge 2 critic exam, 26.11.2026).
- Defect framing left in task headings (forge 2 critic set, removed after the key review).

## 10. Not found

The owner remembers an instruction for running exams written for Codex because Codex ran them wrongly. It is not in Xartaxana/Operating-System-for-LLMs (search: the tree listing and every exam file, case-insensitive "codex"), nor in the old forge's experiments, docs or plans (case-insensitive search for Codex next to exam), nor among the old forge's Codex design files (those are host acceptance of the package). When found, its rules go into this file.
