# Review: the chat of the live check, talk.py and the revised passages (t-11649CWD, L-329JGZ)

live-check chat: blocker -- both price gates read a field that holds no number at a stop; failure_class: spec
talk.py and its test: fit_with_fixes -- no fault found that voids the run; finding 6
spec, revised passages: blocker -- finding 1; findings 2 to 5 before the run

## Findings

1. **Blocks. Steps 7 and 8, "The chat": `money.price` is not a price at a stop.** `arm.py::session_money` gives a price only when the request is `done` or `stopped`. Run on thin6-story-1 and thin6-story-2 with their rows cut at the second stop, it returns `unmeasured: the request has not ended` for both; uncut, [private] and [private]. In PowerShell `"unmeasured: ..." -gt 4.0` is `True`: a script would stop the run at gate 1 with 2 to 3 USD spent, and a reader has no number. The earlier plan review proposed this field (its finding 2) and was wrong. `harness_cost.amount` of the same file is a number after every segment of both stories (second stop: [private] and [private]) and ended 0.6 % above `money.price`.
   - Step 7, in place of the command: "`(Get-Content $d/run.json -Raw | ConvertFrom-Json).harness_cost.amount` (the harness's own sum; `money.price` is `unmeasured` until the request has ended). When it is not a number, the run waits and the Lead is told"
   - Step 8, in place of "and the price is read from `run.json`": "and when `segments.json` has its new row the price is read as at gate 1"
   - The chat, in place of "`run.json` the price of all so far": "`run.json` the price of all so far in `harness_cost`"

2. **Before the run. Step 8: a ceiling stop before the tester's own next turn has no instruction.** Reproduced on a scratch copy of a finished record: with a word passed on during part 4, the stop reads `stopped before the step "testing"`, not "checking" (a gate's return is handed out by the same function). The step says only when the gate row may be added. The old number is also wrong afterwards: the count restarts at `go_on`. Add after "not before a return of the tester":
   "(the question names the step: "checking"). When it names "testing": `stages=default`, the next chat with `factory-go-on.md`, and when that hand-out is out, `--set stages=<number of stage_start rows after the last resumed row>`; the next stop is gate 2."
   Walked on the copy: default, go_on, `next` hands testing, `stages=1`, `next` stops before "checking".

3. **Before the run. Steps 8 and 9 name `say-1` and `say-2` as constants.** A question between gate 1 and word 1 (tests, changes) closes `say-1`; the word is then moved into a closed chat, nobody hears it, nothing complains, and thing 1 reads "lost". No such question came during testing in either story of the pass; it stays possible. Add to "The chat":
   "`say-1` and `say-2` in the steps stand for the folder of the chat that is open now; each reply between them takes the next number. Before a word is moved in, the `talk.py` of that folder is seen still running, and afterwards a line stamped later than the word is seen in its `stamped-<k>.txt`."

4. **Before the run. The closing rule leaves the state word to the reader and lets a queued word be cut.** `free status` prints `state: running | waiting | dead_end | done | stopped`. Gate 2 is `dead_end`, not "waits". `waiting` also stands when the answers are in and nobody waits. And a word that arrives as a turn ends starts a turn of its own: for a moment the last line is a `result`, the state is `waiting`, and the word is unheard (by reading, not seen; in N1 a word began its turn 0.15 s after it was put in). In place of "and only when both hold: ... has ended.":
   "and only when all hold: the last line of `stamped-<k>.txt` is a `result`, stamped later than the last word, and no line has come for 30 s; then `& $f free status --task $id` in `$w` prints `state: waiting` with a line `open:`, or `state: dead_end`, `done` or `stopped`. At `state: running` the input stays open, whatever the last line is."

5. **Before the run. Word 2 can meet a chat that cannot hear.** N1 measured a subagent in the background. thin6-story-2 started its report writer in the foreground (`run_in_background: false`, 19:14:24, result 19:18:24): the chat's agent sits in that call for the writer's whole 240 s. thin6-story-1 started its first writer in the background. Testing was in the background in both, so word 1 is safe by this evidence. Without a row the README would blame the agent for silence. Add to section 8:
   "| a word is said while the subagent runs in the foreground (its `Agent` call has no result yet in the chat's transcript) | the chat's agent can hear it only after the subagent ends: the README says "heard after the step's end", with both times; it is not counted as "not passed on"; not said again |"

6. **Before merge, does not block the run. talk.py and its test.**
   - The environment handed to the harness is held by no test: the mutant that drops `kw["env"]` survived. The code is right today (`FACTORY_MODE` seen as `live` in the child). Weight: a slip here would run the paid story in another mode. Fix: the test's record gets `"env_set": ["FACTORY_MODE"], "factory_mode": "live"`, its fake harness prints the variable, the row asserts `live`.
   - `feed`, talk.py:25-52, nests five levels (try, while, for, try or if); the bound is three. Fix: the folder read becomes a generator `unsaid(say, sent)`.
   - Both are ready and green as one diff: `C:/Users/i_mas/AppData/Local/Temp/claude/s/836300341564/scratchpad/t-11649CWD-1/fix.diff`.

7. **Before the run, small.**
   - Step 9: "Close it without answers." has no file and no road once `end` has closed `say-2`. Add: "written to `$res/close.md` and sent by the next chat (`say-3`); that chat is closed at `state: done`."
   - Nothing says when `$res` may be committed; `stop-2.md`, `plan-2.txt`, `record.txt` and `out/` will name the planted places. Add to "The chat": "`stamped-<k>.txt` and `harness/` stay in `$d`. Of `$res`, nothing is committed before the run has ended."

## The edges

- T1: **holds.** `answer()` calls `arm.main`; only `segment` passes `input=`, every other `subprocess.run` of arm.py goes to the real one (seen: a git source re-read, `trace: source unchanged`). Child seen with the work folder, `FACTORY_MODE=live`, `--effort`, `--model`, `--resume S`, then `--input-format stream-json`. Raw file without stamps, `segments.json`, run row and exit code are arm.py's. `--resume` together with an open input was not in N1: unmeasured on the paid harness.
- T2: **holds.** Closes by `end`; by the cap (seen with CAP 2: 2.0 s) and not while lines come (7.0 s); when the harness dies (0.1 s, a 300 KB word pending). A word lying there with `end` goes. A folder with files is refused before anything starts. The cap will not cut a working subagent by the pass's evidence: the longest silence inside any subagent was 594 s.
- T3: **holds.** Empty, BOM, CRLF, non-ASCII, unreadable: the test. A 6 MB line: whole. Harness exit 7 at once, and a missing executable: segment written with 7 and 127. A half-written file with text in it would be sent as it is; the spec's move from beside prevents that.
- T4: **partly.** Killed: the refusal of a used folder; the memory of sent files. Survived: the environment (finding 6). Unheld, by reading and not by a mutant: the cap (medium: only a forgotten chat needs it; seen working); the closed-pipe handlers (low; seen); the order "end is read before the folder" (low: the operator writes `end` only at rest); the pass-through of other calls (low; seen).
- T5: **does not hold.** Cannot be carried out as written: the price at gates 1 and 2 (finding 1); gate 2 when the stop is before "testing" (2); the closing reply of step 9 (7). Can: the reply, word 1, `end`, both ceiling commands. The ceiling is accepted while the chat is open and the tester works, the next hand-out stops, status says `dead_end`; `stages=default` is accepted there. The hand-made gate row was not proven: my copy already held a checker's findings, so `next` returned them to testing. The spec's own trial before use stands and is needed.
- T6: **holds in substance, wording to fix (4).** In N1 the last line was a `result` for 48 s while the subagent worked (21:19:13 to 21:20:01), so the first condition alone would mislead. On a record cut at testing part 2 status prints `state: running` and names the step; at the second stop `state: waiting` with `open: 5`. After N1's last `result` no line followed, so the condition can be met.
- T7: **holds.** The words are plain requirements; `differences.md` tells nothing the factory did not name; a word not passed on is lost, not repeated. Finding 5 keeps that honest for a chat that could not hear.
- T8: **holds for the diff**: no planted place, no transcript; key.sha256 is a digest only. For the run: finding 7.

## Verdict lines

- Q1 fit to spec: talk.py yes. Q2 silent points: the used-folder refusal is the safe way. Q3 seams: arm.py untouched, replaced in this process only.
- class completeness: axes walked: every place that reads a price in the revised text (three, all in finding 1), every stop between gate 1 and the end, both start modes of a subagent, every state word. Outside the revised text: section 6 names `stage_cost.py --briefs`, which does not need the whole price.
- Q5 tests: two rows, no duplicate, one world each, red-before n/a (new tool); finding 6.
- DUPLICATION AND CONSISTENCY (Q6): none found: `input-format` over py, go, md: talk.py alone; control `output-format`: 31 files.
- CODE QUALITY (Q7): finding 6; no function over 60 lines.
- Q8: CRLF in all ten files; no Cyrillic. Q9, Q10, Q11, Q12: n/a, nothing of `factory/` or a ratchet row changes.
- replacement texts: 1 to 7 re-read; the diff of 6 run: 2 passed, and the T2 and T3 inputs again with the same results. The surviving mutant was not run again on it (three-run limit).

## Spot-checks

- N1's times (say-measure.md) against its raw file: 21:18:30, 21:19:13, 21:21:35 `result`; [private] USD: agree.
- "`run.json` the price of all so far": false (finding 1).

## Trail

Read whole: talk.py, test_talk.py, card.yaml, the spec and its working diff, say-measure.md, arm.py, START.md, the runbook, stage_cost.py, the plan review. In part: free.go, state.go, ceiling.go, next.go, ask.go, run.go, back.go. Not opened: the key folder, the planted copy or its diff.

`python -B -m pytest -q measure/tests/test_talk.py` in the worktree at 2ae186316:
```
..                                                                       [100%]
2 passed in 5.17s
```
Probe: `mutate_once.py --root <scratch clone of 2ae186316>`, control green (2 passed), status clean before and after:
- refusal of a used folder made to pass: `outcome: killed` (test_talk.py:72)
- sent files not remembered: `outcome: killed` (test_talk.py:33, `assert 4 == 1`)
- `kw["env"]` dropped: `outcome: survived`

Status, ceiling and resume were run with the package of thin6-story-2 on a copy of its `.light-factory` in the scratch folder; the package of the live run will be newer. No pull request was found for the branch, so there is no CI run to read.
