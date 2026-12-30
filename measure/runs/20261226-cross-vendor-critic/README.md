# A critic of another vendor on one accepted plan and one accepted diff (L-681YTF, 26.12.2026)

Asked by the owner (W-842YTF, W-846YTF): both external kits demand that work is checked by a model of another vendor than
its author's. Before any rule, one measurement (CLAUDE.md, One experiment before machinery): the critic role run through
Codex on the given our own critic had, and the two verdicts compared. Run by the session bdf741ed on this computer, one
Codex session at a time. Not a role exam: no `seeded.py` set ran.

**Answer: yes.** The Codex critic (gpt-6.2-sol) found one defect on a money path that our critic missed and that stands in
main today, reproduced here by a run, and seven smaller real points ours did not name. It also missed the most serious
finding of our plan review and every finding of our code review. Each critic saw what the other did not; neither covers
the other. One plan and one diff: the direction is measured, the rate is not.

**The control changes how to read it.** A blind second pass of our own critic on the same given named four of those
eight (one only as a residue, with no fix asked), missed one of our first pass's three blocking findings (F1), and named
about nine points nobody else did: much of what a second critic adds, any second critic adds. Four points only the other
vendor named: a folder resumed twice (the money-path defect), a doubled key, a display word compared as data, a test
fake that hides the real branch. They are no class of the other vendor's own (our passes named other cases of unplanned
input), and one sample cannot say whether a third pass of ours would have found them. (Corrected after the plan review
of the rule draft, t-11128VTL, finding F1: the first text said three and five, and "one kind of thing".)

## What was reviewed, and why these two

| | subject | our critic's verdict (stored) | our critic's task |
|---|---|---|---|
| plan | `forge/specs/20261226-exam-model-family-spec.md` at eaf574d1 (36,360 bytes) | `forge/specs/reviews/20261226-exam-model-family-spec-review.md`, blocker, F1-F12 | t-11114JHC, accepted 26.12.2026 16:54Z |
| diff | f8127365..042f4969 (`git diff --stat`: 5 files, 230 insertions, 44 deletions) | `forge/specs/reviews/20261226-exam-model-family-code-review.md`, fit_with_fixes, F1-F5 | t-11115JHC, accepted 26.12.2026 17:33Z |

Why these: the newest accepted pair of ordinary size whose critic transcripts are on this computer
(`~/.claude/projects/C--QAFactory-forge2-repo/de7766db-.../subagents/agent-a054cd7bb9c1501a6.jsonl` and
`agent-af3c0d9dafb24dd5d.jsonl`), so the dispatch text each critic got is the transcript's first message, not a
reconstruction, and our critic's price is read from the same files. Both carry a `reviewed:<sha>` token in the journal, so
the reviewed bytes are known. The change is one of the classes a rule would name: a field-meaning change on the road to
paid launches. The other candidate (the re-prepare draft and its code, t-11084RIL and t-11089RIL) was reviewed in a cloud
session: its transcripts are not here.

## How the Codex critic was run

Road: the exam's adapter `measure/tools/codex_arm.py` (record L-130), pinned program `C:/QAFactory/codex-exam/0.179.0/codex.exe`
(`codex-cli 0.179.0`), home `C:/QAFactory/codex-exam-home`. Measured first, by harmless commands: `codex.exe --version` of
the desktop app prints `codex-cli 0.180.0-alpha.5.1`; `codex.exe login status` prints `Logged in using ChatGPT` for the
default home and for the exam home; a smoke session on gpt-6-luna (folder `smoke-luna`) answered in 7.6 s with no window.
Why the adapter and not a plain `codex exec` with a shell: the exam home runs with `Windows sandbox selection: disabled`
(its `.sandbox` log), so a shell there would be unconfined, and the home with a working sandbox is the owner's own desktop
home (`[windows] sandbox = "elevated"`), whose settings and history are hers. The adapter passes its own `-s read-only` and
no approval flag: the session gets Read, Glob and Grep over one tree and nothing else, AGENTS.md is kept out, and the exam home held
nothing foreign after the runs (`codex_arm.home_why(...)` printed `None`).

The given, per run: a folder holding `git archive <reviewed sha>` (so `CLAUDE.md`, `.claude/agents/critic.md` and every file
our critic could read, as of that commit; our critic's verdict of the same task is not in it), `task.md`, and `input/`. The
adapter sends `CLAUDE.md`, the body of the critic role file and `task.md`, as our critic got them. `task.md` is our
critic's dispatch text with four changes, each forced by the tools: the worktree path became "this folder"; "write and
commit the review file" became "your final answer is the review"; the diff command became its verbatim output
`input/change.diff`, with the two code files at the base commit under `input/before/`; the commands of the given were run
by the Lead and attached (`input/dod-run.txt`: `113 passed, 299 deselected in 81.25s`; `input/words-D-143CWD.txt`; a byte
copy of the canary `runs.jsonl` the dispatch names). The two task texts and the trees are in the session's scratch folder
and are not kept; what each session read is in its `calls.jsonl`.

Commands (from the repository root; `<S>` is the scratch folder):

- `python -B measure/runs/20261226-cross-vendor-critic/run_codex_critic.py <S>/plan-tree gpt-6-luna measure/runs/20261226-cross-vendor-critic/plan-luna`
- the same with `<S>/code-tree` and `code-luna`; then both trees with `gpt-6.2-sol` into `plan-sol` and `code-sol`.

Order: the cheapest model first, then the model the Codex host binds to the critic (`.codex/agents/critic.toml`:
gpt-6.2-sol), one session at a time (W-798CWD). Each folder holds `review.md` (the verdict), `price.json`, `calls.jsonl`.
`adapter.json` and the empty `stderr.txt` the runner writes were removed after reading: they repeat these files.

Differences from our critic that the numbers must be read with: file tools only (ours made 43 and 38 shell calls: test
runs, mutants, greps over git), effort `medium` (the one level the adapter has proved), the served model is the requested
one, not reported (W-797CWD). The Sol reviews are written in Russian: the session read `CLAUDE.md`'s line on the chat
language as covering its answer.

## Findings, each reread at its source

Marks: **real** (holds at the source; the check is named), **false**, **taste** (wording, form or severity only).
"Stands in main": `resume_why`, `served_model` and `family_of` are byte-equal at 042f4969 and at main (sha1 of each
function body compared, 26.12.2026).

### Only the Codex critic (gpt-6.2-sol)

| id | where | the finding | mark | the check |
|---|---|---|---|---|
| S-C4 | diff, `seeded.py::resume_why` | The judge-version check reads only the judge rows of the cut folder. A folder that itself resumed an earlier one and was cut before any judge row of its own carries the runs but not their judge rows; a second `--resume` after the judge's served version changed passes, `judged_now` drops every carried run, and all are launched again with no word: the silent repeat E6 exists to stop | **real**, a money path, stands in main | run: `probe_second_resume.py.txt`: exit 0, not refused, 4 `new` launches, a third folder written |
| S-P7 | plan, part 8 | The probe fake defaults to status `measured`, which a real probe never returns (a family against a full id always reads `unmeasured: model (`): the positive tests would not exercise the one branch every real probe takes | **real**; fixed on the way by the builder (the fake at 042f4969 defaults to `unmeasured: model (...)`), named by no review | read: plan part 8 `probed(reported, status="measured", ...)`; `test_seeded.py::probed` at 042f4969 |
| S-P1 | plan, part 2 steps 3-4 | `PROBE_TASK` is a `str` handed to `put_file` (opens `wb`) and to `digest` (hashes bytes): a `TypeError` before `arm.py` is reached | **real**, shows itself at the first test; the builder wrote `.encode("utf-8")` | run in the plan tree: `digest([("task.md", "...")])` -> `TypeError: Strings must be encoded before hashing` |
| S-P2a, S-C1 | plan part 2 step 6; diff, `seeded.py::served_model` | A reported id with no version or of another shape whose second dash token is the family (`claude-opus`, `claude-opus-`, `other-opus-1`) is taken as the exact id and launched. The spec and the docstring say an id of another grammar "never" matches; our plan review says the same ("No false pass") | **real**, low reach (the harness would have to report such an id), stands in main | run at 042f4969: `family_of` gives `opus` for all four, `family_name(launch, id)` gives `None`, so line "is a family name" does not refuse |
| S-P2b, S-C2 | plan part 2 step 5; diff, `seeded.py::probe_models` | An answer with `modelUsage` twice is refused by the strict reader at collect, but the launch status stays `unmeasured: model (`, and the probe reads `raw.txt` again with the permissive reader, which keeps the last key | **real**, low reach, stands in main; our plan review's F10 advised that permissive reader | run at 042f4969: `arm.from_json` returns `claude-opus-5-6`; `arm.strict_loads` raises `duplicate key modelUsage` |
| S-P4 | plan, part 5 | "The way back: `--model <the folder's id>`" works for the arm side only: the judge's name comes from `launch.judge_model`, which `--model` does not touch, so a judge-side refusal has no stated door | **real**; the sentence stands in spec r1 (part 5) | read: spec r1 "way back"; the probe's output line `judge model: claude-opus-5-6 (arms.yaml launch judge_model opus)` |
| S-P3 | plan, part 3 steps 5 and 8 | With an endpoint arm model and a family judge, the judge probe is paid before `endpoint_check`, a free check that can refuse | **real**, small: one probe, [private] USD by the accept note of t-11115JHC | read: `seeded.py::run` order at 042f4969 (`step_models`, then `endpoint_check`) |
| S-C3 | diff, `seeded.py::fingerprint_ids` | The word `none`, put in for a missing id for display, takes part in the comparison: an arm row with no id matches `--model none`; a non-text id reaches `join` and raises | **real**, far-fetched input | read: `fingerprint_ids` returns `... or "none"`, `resume_why` compares its output |
| S-P6 | plan, part 7.2 | A driver copy's `summarise.py` takes the model from its constant `PARTS` | **false**: the guide's Part B step 11 already says to edit `PARTS` on the copy, and part 7.2 adds that `model` is the exact id that ran | read: `measure/seeded/EXAMS.md` step 11 |
| S-P8 | plan, parts 2 and 11 | No command output of the data premise inside the spec; the readers list lacks a command and a count per name | **taste** (form: the premise was measured and its carrier named in the dispatch) | read: plan part 2, part 11 |
| S-C5 | diff, `EXAMS.md` Part B step 6 | "a driver waits for the reset" is not what the copied driver of 02.12.2026 does (`STOP 2` on any non-zero exit of the bare step) | **taste** (wording; the sentence names two kinds of driver) | read: `all-20261202/run_exam.py` |

Counted: 11 findings only Codex made against our first pass; 8 real (1 on a money path and reproduced, 3 with low or
far-fetched reach, 2 the builder met and fixed unreviewed, 2 small), 1 false, 2 taste. Severity is another matter: the Sol reviews call
12 findings blocking (8 in the plan, 4 in the diff); by this reading two of the eleven would have held a dispatch or a
merge (S-C4, S-P7).

### Shared (both critics)

Plan: the test table over the code volume (ours F3, Sol 7); row 5 with no red-before (ours F12, Sol 7); the missing `due`
sentence and what `status.py` prints (ours F8 (a) and (c), Sol 5); the judge row with no fingerprint (ours F5, Sol 4).
Diff: none.

### Only our critic

Plan, 8 of 12: **F1** (blocking: `name, source = run_model(...)` rebinds the set's `name`, read after it by five calls:
the wrong set's keys or a refusal); **F2** (blocking: a false price sentence bound for the guide); F4 (the label of
`--model Opus`); F6 (a probe at a limit must cut with exit 3, not refuse with 2); F7 (the variety line: the grammar is in
code); F9 (a refusal text that would claim a check no longer made); F10 (one reader, one helper); F11 (the judge
source label). Diff, 5 of 5: F1 and F2 (two mutants that survive, found by runs the Codex session could not make), F3 (the
probe repeats `ask_judge`'s launch block), F4 (a comment and a docstring now false), F5 (AR-1 unnamed).

### The cheapest model (gpt-6-luna)

Plan: 2 findings, one shared (the test volume), one Codex-only and real with low reach (the same class as S-P2a, rated
blocking). Diff: 1 finding, the same class (`foo-opus`). It missed everything else on both sides, ours and Sol's. One
finding a review does not pay for a gate.

## Control: a blind second pass of our own critic

The question the comparison above cannot answer alone: is it the other vendor, or any second pass? Two critic dispatches
(t-11126VTL the plan, t-11127VTL the diff), the same trees and the same `task.md`, with the critic's usual tools, told not
to open the stored verdicts, this folder or the main checkout's history. Blindness checked in their transcripts: no tool
input names a forbidden path (the same search finds 55 and 42 inputs naming the trees). Verdicts:
`forge/specs/reviews/20261226-cross-vendor-control-plan-review.md` (blocker, 3 blocking, 8 not),
`forge/specs/reviews/20261226-cross-vendor-control-code-review.md` (fit_with_fixes, 0 blocking, 8). They ran on
claude-opus-5-6 (the first pass on claude-opus-5-5: the family's served version moved that day).

| the eight real findings only Codex made against the first pass | found by our second pass |
|---|---|
| S-C4 second resume after a judge version change (money path, reproduced) | no |
| S-P7 the fake's default status hides the real branch | no |
| S-P2a, S-C1 an id of an odd shape taken as exact | named as a residue, no fix asked (plan, The questions asked: a versionless `claude-opus`); the foreign prefix not named |
| S-P2b, S-C2 a doubled `modelUsage` key passes | no |
| S-C3 the display word `none` takes part in the comparison | no |
| S-P1 `str` where bytes are hashed | yes (plan 11) |
| S-P4 `--model` is no way back on the judge side | yes (plan 1, rated blocking) |
| S-P3 a probe paid before a free check | yes (plan 7, diff F3) |

Beside that, the second pass repeated eight points of the first (plan: the driver command on the old id, the `due`
sentence, the price sentence, the judge row with no fingerprint, the source label, the test volume; diff: the repeated
launch block, the judge row with no fingerprint as a surviving mutant), did NOT repeat the first pass's blocking F1
(the set's `name` rebound), and named about nine points nobody else did (plan: a side id of another family beside the
right one leaves paid runs unmeasured, `ex.served` per instance, an unused parameter; diff: the endpoints exemption
covers the judge and is case-sensitive, `judge` with no `judge_model` untested, exit 3 promised where `arms.yaml`
names no `limit_exit`, a kept driver's `judge` mode that bypasses `served_model`, two wording points). Those nine were
not reread at their source: counted as claimed, not as real.

Read together: two passes of one vendor overlap by about half and each adds its own; the pass of the other vendor
overlapped with the first by 4 findings of the plan and none of the diff, and four real points are its alone.
One sample of each: no rate.

## Price

| run | wall | model requests | tokens in (cached) | tokens out | Codex windows after the run (5 h, weekly) |
|---|---|---|---|---|---|
| our critic, plan (claude-opus-5-5) | 9 min 20 s | 45 | [private] ([private]) | [private] | -- |
| our critic, diff (claude-opus-5-5) | 9 min 41 s | 43 | [private] ([private]) | [private] | -- |
| our second pass, plan (claude-opus-5-6) | 4 min 10 s | -- | [private] ([private]) | [private] | -- |
| our second pass, diff (claude-opus-5-6) | 5 min 11 s | -- | [private] ([private]) | [private] | -- |
| smoke, gpt-6-luna | 7.6 s | 2 | [private] ([private]) | [private] | [private] %, [private] % |
| Codex, plan, gpt-6-luna | 129.6 s | 15 | [private] ([private]) | [private] | [private] %, [private] % |
| Codex, diff, gpt-6-luna | 52.2 s | 6 | [private] ([private]) | [private] | [private] %, [private] % |
| Codex, plan, gpt-6.2-sol | 171.2 s | 45 | [private] ([private]) | [private] | [private] %, [private] % |
| Codex, diff, gpt-6.2-sol | 171.7 s | 36 | [private] ([private]) | [private] | [private] %, [private] % |

Carriers: our second pass: the transcripts `agent-aad7266e89df9ff49.jsonl` and `agent-af9788f52ed617757.jsonl` of this
session, counted the same way, wall from the harness's completion notes; our critic: the two transcript files named above (the `usage` of each distinct message id summed; wall from the
journal's `dispatch` and `return` lines of de7766db); Codex: `price.json` of each folder (the adapter's `harness.usage`
and `harness.limits`). Codex reports tokens and the share of the subscription windows, no money; our transcripts hold no
price either, so no figure in money is written. Per use, on Sol: about 3 minutes, 5 to 7 points of one five-hour Codex
window, under 1 point of the weekly window (two runs moved it from 59 to 60, read in whole percent). The five-hour
window resets [private], the weekly 22:56Z 01.01.2027.

Beside the session itself, a use costs the Lead the tree and the task text (here by hand, about ten minutes; a script
would make it one command) and the reading of the verdict: every Codex-only finding has to be reread at its source,
because 3 of 11 were false or taste and the severity labels run high.

## What follows

- The defect S-C4 is a `defect_found` line on t-11115JHC and, with S-P2a, S-P2b and S-P4, the work-list record L-687VTL
  (the fix is the exam tool's, another node's zone).
- The rule draft, shaped by these numbers: `forge/archive/20261226-cross-vendor-critic-rule-draft.md`, a plan for the
  Architect.
- The rule landed as the skill page `.claude/skills/other-vendor/SKILL.md` (the Architect, 75e1a244), and the hand
  work of "How the Codex critic was run" became one command, `forge/tools/other_vendor.py` (merge a46d8484; spec
  `forge/specs/20261227-other-vendor-command-spec.md`). `run_codex_critic.py` here stays as the record of how these
  runs were made.

## The command's smoke (27.12.2026)

One live session through the new command, on the cheapest model, reviewing the command's own diff (W-798CWD: one at a
time, the cheaper first; no exam ran, checked by a process listing before the launch).

`python -B <worktree of w/t-11134VTL>/forge/tools/other_vendor.py --root C:/QAFactory/forge2-repo --commit f59d0afa
--spec forge/specs/20261227-other-vendor-command-spec.md --task <scratch>/smoke-cmd/task.md --slug
other-vendor-command-smoke --scratch <scratch>/smoke-tree-2 --exe C:/QAFactory/codex-exam/0.179.0/codex.exe --home
C:/QAFactory/codex-exam-home --input <scratch>/smoke-cmd/diff.txt --input <scratch>/smoke-cmd/spec-now.md --model
gpt-6-luna --out measure/runs/20261226-cross-vendor-critic/smoke-command`

- Exit 0, nothing on stderr. The tree of 10,372 files was built, found clean and committed; the adapter accepted it.
- `smoke-command/price.json`: the session 34.5 s, 9 responses, 8 tool calls, 0 denials, [private] input tokens ([private]
  cached), [private] output tokens; windows after it 62 % (five hours) and 68 % (week), the same whole numbers a neighbour
  session's last run had left.
- `smoke-command/review.md`: the verdict as the tool wrote it (first line: model, the full reviewed sha, `sessions: 1`,
  `parts not read: none`), with the Lead's marks under it: 3 findings, 1 real (two refusal rows missing in the test),
  1 false as written, 1 taste. `smoke-command/calls.jsonl`: what the session read (7 Read, 1 Glob).
- After it `codex_arm.home_why` of the home answers `None` and the home holds no `paused.json`.
- Not shown by one smoke: a later part, a failed session and exit 5 on the live program (the stand-in rows hold them).

Not measured: the rate over more than one plan and one diff; a Codex critic with a shell (its own test runs and mutants);
a higher effort level; whether the nine points only our second pass named are real.
