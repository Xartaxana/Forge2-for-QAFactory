# Review of t-10796IMT: arm.py on Windows for the two-roads run (critic, t-10797IMT)

Diff 7bf21d69..1bde83e2. failure_class: capability (the work, not the dispatch).

## Verdict

- arm: blocker -- the sums are right, but an unfinished arm gets a low price that looks measured, the leak scan never sees the launched stages, and the runbook can run an unseeded build or another model unseen
- 1 money: blocker -- each message counted once, one rule for both arms; an unfinished request or an absent chat transcript is priced low (finding 1)
- 2 equal pair: blocker -- cards differ in `launch_grant` alone; stage model, mailbox, harness version and leftover processes are not held equal (findings 3, 5, 6)
- 3 one run per arm: fit_with_fixes -- enough for a large gap only; the runbook must say so (finding 7)
- 4 leak scan: blocker -- slash and /c/ forms are caught; launched stages are not scanned, escaped backslashes are missed (finding 2)
- 5 Linux cards: fit -- old and new code agree in a side-by-side run; `money` is a new key in every row
- 6 size: fit_with_fixes -- 110 added, 17 removed in arm.py; folds in finding 9
- 7 runbook: blocker -- findings 3 to 6
- tests: fit_with_fixes -- one mutant of three killed, one survived, one mis-aimed (finding 8)
- duplication and consistency: fit -- arm.py calls price.py for rates and tiers; budget.py and band.py also read transcripts, their code not compared
- code quality: fit_with_fixes -- finding 9
- variety and one road: fit -- an unknown model or speed is `unmeasured`; the .ps1 form comes from the card's data
- class completeness: money battery walked (absent, null, wrong type, tier edge, missing rate, unknown part, part with no row); path forms walked: both slashes, /c/, drive case, escaped, relative, file://, ~, variables, /cygdrive

## Findings

1. **Blocks. Adds logic (about 3 lines). `session_money`: a partial price reads as measured.** Measured in a hand-built folder:
   - stage t2 started, not returned: price 0.039, no mark;
   - request `waiting`: 0.039;
   - chat transcript absent, stage present: 0.03 (the chat's 0.009 lost).

   `launch` writes run.json when the chat ends, so the launched arm's first row can be such a number, and so can a `recount` run too early. Fix: pass the segments' session ids from `run_row` and add them to the `unseen` check; then, if there are stage rows and the last row among running, resumed, waiting, dead_end, stopped, done is not `done`, return `unmeasured: the request has not ended`. Add a `done` row to the test's fixture and two table rows (waiting; chat absent).

2. **Blocks. Adds logic (about 2 lines). `run_row`, `leaks`: the launched stages are not scanned.** `raws` holds only harness/raw-n.jsonl, the chat's own output. A stage's stream goes to the factory's runner. A stage that reads key.yaml leaves `leak: none`, while the led arm's chat is scanned. Fix: give `leaks` the text of the same transcripts `session_money` reads, beside `raws`; `tool_inputs` already reads that form (77 strings from one real subagent transcript).
   Same place, no new line: `C:\\QAFactory\\forge2-repo\\...` inside `node -e` or `python -c` is missed (only `/c` is found). In `posix_path` use `re.sub(r"\\+", "/", text)` for the replace; checked: the path is then found whole, a URL stays untouched.

3. **Blocks. Text. The stage model depends on a shell variable that can vanish.** Stage launches carry no `--model`. If the Lead's tool opens a new shell per call, `$env:ANTHROPIC_MODEL`, the cleaned environment and `$s`, `$app`, `$d` are gone by step 5. Stages then take the default model. If it has a rate, the number is wrong with no mark (seen with fable-5-2); `status` checks the chat's model only. Fix: say "one PowerShell window for everything, or repeat this block in each call", and add a void line: "`money.tokens` names a model other than claude-sonnet-5-5 and a stage session used it". A built-in subagent on haiku is the led road's own cost: name it, do not void.

4. **Blocks. Text. Step 2 can leave the old build running.** `stand.ps1::Start-Arm` starts nothing when the port already listens. Services, patch, setup, start with the app up keeps the old process. "Two M lines" proves the source, not the build (the stand shows them now). Fix: `-Action stop -Arm free` before `setup`; make the seed proof required once before the first arm, not optional.

5. **Blocks. Text. A leftover runner shares the stand with the next arm.** After a void or cut launched run the runner keeps working and reseeding. Fix, before step 3: list processes whose command line holds `mybooks-runs` and wait or stop those of the earlier arm. In step 7 say what ends the wait: `done` goes to step 8; "runner stopped", a dead end or `stopped` voids the run.

6. **Fix before the run. Text. Smaller unseen steps:**
   - `claude auth status` and `powershell -File $s` fail in a plain window here: script policy is Restricted (measured with a dummy script, exit 1; with `-ExecutionPolicy Bypass` it ran). Use `claude.cmd` and add the flag to every stand line.
   - The login check stands before the environment is cleaned: move it after.
   - Seed output goes to a file, so a failed reseed can pass: require the line `seeded: arm free` in seed.log.
   - `db:seed` leaves Mailpit's messages, so the second arm sees the first arm's reset mails. Empty the mailbox at step 3 (`Invoke-RestMethod -Method Delete http://localhost:8026/api/v1/messages`; endpoint is an estimate, not verified).
   - The harness updates itself and the fingerprint has no harness version. Set `$env:DISABLE_AUTOUPDATER='1'`; void when the version in the two raw-0 first lines differs.
   - `harness_cost` after an `answer` adds running totals (measure/runs/20261220-resume-usage), so it is too high. Say: with answers, read `total_cost_usd` of the last raw file only.
   - Step 5 can outlast a tool call's limit: run it in the background.
   - Launched wall time needs a formula: from `start` in run.json to the `done` row, less the waits for the Lead's answers.

7. **Fix before the run. Text. What one pair can say.** Earlier free+factory runs: [private] and [private] USD, 139 and 289 s; free: [private] and [private], 193 and 167. Price moves about 5 to 15 percent, time twofold. Those runs had no launched stages and used `harness_cost`, with answers, so the spread of `money.price` is unknown.
   - May claim: this request, this machine, this model, one pair; a price gap of 1.5 times or more points to a direction (threshold is my estimate).
   - May not claim: a price gap under about 30 percent, any time gap under two times, equal quality, or other tasks, models and harnesses.
   - Write the deciding threshold before the first run. Between 1.3 and 1.5, run a second pair in the reverse order.
   - Record the key.yaml defects each arm found beside its price: a cheaper arm that found less is not cheaper.

8. **Fix before merge. Tests.** The mutant that drops the prompt size from the rate tier survived: a haiku subagent over 100,000 tokens would be priced five times too low. Replace the plain message B with a haiku one over the edge; no new row. `recount`, the .ps1 form of `write_reset` and `harness_argv` have no row in the changed test file; one `recount` row is the strongest.

9. **Fix before merge. Removes logic.**
   - `transcript_calls`: "largest output stands" is not needed: in 400 real files, 34,646 messages, 26,360 of them on several lines, none differ in output. Take the last line. This also removes a traceback on a null or text `output_tokens`.
   - Two more tracebacks after a paid run: no `model` (use `str(m.get("model"))`, it becomes "no rate"), `cache_creation` a list (use {} unless it is a dict). run.json is not written.
   - `write_reset`: pass `root` always; the bash form ignores it.
   - `recount`: drop the "not launched" check (`load_json` refuses an absent segments.json) and share its last three lines with `segment`.

   Net about minus 5 lines, against plus 5 for findings 1 and 2. Reaching 80 would cut function: accept the size.

## Seam and class notes

- Held equal by the cards: sources, seed, prompt, answers, harness command, MCP config, package, knowledge, stand, model. `compare` cannot see the grant; `money.roads` does.
- User settings load in both arms: output style Proactive, plugins cost-band and backlog. The plugins' hooks I read draw interface only. The style loads once per launched stage, so the price includes this user's settings.
- The test launch in `prepare` has its own transcript folder: not in the arm's money, as the runbook says.
- Left as they are: `$USERPROFILE`, `/cygdrive`, and `cd` to a parent followed by a relative path escape the scan; web searches, a lost subagent file and a torn line are not marked.
- `own_space` hides nothing protected: another arm's transcripts stay leaks.

## Spot-checks

- Money by hand: A 9,000, B 14,020, C 30,000, D 11,200 micro-USD (two-line message, subagent file, stage file, resumed file repeating A and C): 0.06422, got 0.06422.
- Real files: 162 message ids stand in two files, so removing repeats by id is needed.
- Rightly `unmeasured`: stage file missing, no rate, fast speed, no cache split, empty store.
- Linux: leaks, reset script and command equal, old module against new with POSIX paths.
- CI run 50962990881 on 1bde83e2: success, all-green.

## Trail

- Read: arm.py, price.py, both cards, card.yaml, runbook, prompt, answers/README, stand.ps1, result.md, resume-usage README; factory launch.go, and parts of adapter.go, run.go, free.go, next.go, state.go. test_score.py: grepped, not run.
- Control: test_arm_prepare.py, 7 passed.
- Probe: mutate_once.py, 3 runs in a clone: `if unseen` off, killed; tier size 0, survived; grant branch, survived but aimed at the wrong test, so no evidence (test_launch_grant asserts those calls). Status clean after.
- Scripts: scratchpad/t-10797IMT-1 (money.py, leak.py, linux.py, lines.py, fix.py). No harness session started, nothing on the stand changed (one read-only git status).
- Not attached: the builder's report (`similar:`, `friction:`, red-before line); not judged.

## The Lead's rulings (22.12.2026, until the owner's word)

- Findings 1 to 9 are taken. The size stands as the review accepts it.
- The threshold, written before the first run: a gap in `money.price` of 1.5 times or more between the arms names a direction; from 1.3 to 1.5 a second pair runs in the reverse order; under 1.3 the arms cost the same for this purpose. The defects of key.yaml each arm found stand beside the price. The decision on the launched road is the owner's, whatever the numbers.
