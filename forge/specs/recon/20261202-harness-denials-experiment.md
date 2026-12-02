# Recon t-9238: own-folder read denials of the 02.12.2026 exam -- experiment

Verdict: NOT REPRODUCED in 79 runs (claude-haiku-5-5, claude 2.1.322): 0 runs with a permission denial of any kind. No cause as measured, no fix with a k/n. Two facts from the exam's own files narrow the question (section 3).

## 1. Method
- Tree: `seeded.load_arms` + `seeded.build` (bare arm, role critic, task T11: git-archive of ab6dc5f, CLAUDE.md/.claude removed, `.claude/agents/critic.md` with body "Do the task you are given.", `input/`, task.md, fresh one-commit .git). Each run got a fresh copy of that tree.
- Command as in arms.yaml: `claude -p --model claude-haiku-5-5 --tools Read,Glob,Grep --output-format json [--no-session-persistence] [--agent critic] <task.md text>`, stdin empty, cwd = the run's folder, `subprocess.run` as arm.py's run_cmd. Timeout 300 s (none hit).
- Scratch: `.../scratchpad/t-9238-1/{mk.py,run.py,out-*.txt,w-<variant>-<i>.raw}`; transcripts in `~/.claude/projects/*t-9238-1-w-*` for the persisted variants.
- Tree path differs from the exam (Temp scratch, not `C:\QAFactory\forge2-copies\seeded\forge-roles\all\<stamp>\<run>`); the environment is this builder's session.

## 2. Variants, runs with a denial k / runs n
| variant | factor changed | k/n |
|---|---|---|
| exact | the exam form: backslash cwd, agent file, no persistence, 6 parallel | 0/12 |
| persistP | as exact + session persistence (transcript), 6 parallel | 0/18 (+ 0/1 single probe) |
| seq | persistence, one run at a time | 0/12 |
| fwd | persistence, cwd given with forward slashes (`C:/...`) | 0/12 |
| lowdrive | persistence, cwd with lower-case drive letter (`c:\...`) | 0/12 |
| noagent | no `.claude/` agent file and no `--agent`, no persistence, 6 parallel | 0/12 |
Total 79 of the 80 allowed. Pooled 0/79. Path form of the model's own calls (transcripts, counted with the transcript's duplicate lines): Read 694 absolute-backslash, 48 relative; Grep 278 / 26; Glob 64 / 2: both forms allowed, 0 denials.
Power: the exam rate for haiku was 9/186 (4.8%): P(0 in 79) = 2%; for all models 28/1432 (2.0%): P = 20%. So the 4.8% haiku rate is unlikely to exist under my conditions; a 2% rate is not excluded. Each row alone (n 12-18) excludes nothing below ~15-20%.
The factor "relative vs absolute path" is the model's choice, not settable in the command; not varied by design, only observed.

## 3. What the exam files show (read-only, `forge2-copies/seeded/forge-roles/all/*/*/out/raw.txt`)
- The 28 denied paths are exactly the own-folder path, backslash form, drive `C:`, same case as the folder (Read 40, Glob 15, Grep 5 denied calls); the shape is no different from an allowed call in my transcripts (`{"file_path": "C:\\...\\input\\spec.md"}`). No path defect is visible.
- Denial does not mean the content was withheld: `critic.T7-new-153` has 3 Read denials (spec, report, change.diff), `is_error` false, and its answer quotes `CLOSING = ("accept", "reject", "return", "withdrawn")`, a line present in `measure/seeded/forge/critic/T7/input/change.diff` and not in task.md. The content reached the model; how (a later allowed Read, or Grep) is not recoverable: the exam ran `--no-session-persistence`, raw.txt keeps no transcript.
- Denials come in repeated triples/pairs (critic.T11-137: spec, report, diff, spec, report, diff; T14-151 the same). My transcripts record every tool call twice (a use line, its result, then the same use again); a similar double listing would explain the repeats, but I saw no denial, so this is a pattern match, not a measured cause.
- No time cluster: the denied runs spread over 07:5x-16:0x in 10-minute buckets with 1-3 of 33-78 each (rate does not follow load, as `denial-concurrency.py` found).

## 4. Transcript lines
Allowed call (my seq-0 transcript): `USE {"file_path": "C:\\Users\\i_mas\\...\\w-seq-0\\input\\spec.md"}` -> `RES ... "1\t# Dispatch (card C1-2 amendment): judge_raises names every unresolved id"`.
Denied call: none exists in my runs, so no side-by-side pair; the exam's denied call is `{"file_path": "C:\\QAFactory\\forge2-copies\\seeded\\forge-roles\\all\\20261202T113138104430\\20261202T113138104430-critic.T7-new-153\\input\\spec.md"}` (raw.txt permission_denials), with no result text kept.

## 5. Not tried (not enough runs left)
Load far above 6 parallel (exam peak was ~40 concurrent claude processes, plus other sessions sharing `~/.claude.json`); long exam-path folder names (nesting 8 deep); the exam's other models (sonnet-5-5, fable-5-2, opus-5-5; new arm rules tree). Candidate for a next experiment: 40 parallel runs with `--output-format stream-json --verbose` (denial text and ordering in the stream, no persistence needed). I do not propose a fix: none is evidenced.

## 6. Scoring note for L-124
Since a recorded denial can coexist with a delivered file (T7-153), scoring an outage as a miss from `permission_denials` alone may misclassify runs whose answer shows the input was read.
