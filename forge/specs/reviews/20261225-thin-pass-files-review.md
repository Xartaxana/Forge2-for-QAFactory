# Review of the thin-pass files (D-4) and the fill_prompt history check (L-641CWD)

Critic t-11028WZE, 25.12.2026. Tree: `/home/user/wt/int-b`, head aca911df, base origin/main 1d5c06ff.

**Verdict: blocker** (one blocking finding, F1; failure_class: `spec` -- D-4's "what is left is the leading agent" hides stage cost, the dispatch forbids that).

## Verdict lines

- measure/mybooks/seeded/stage_cost.py: blocker -- right on a clean split, but a stage's price can come out silently too small (F1, F2); F3 is the cut
- measure/mybooks/seeded/card-free.yaml: fit -- loads, fills whole, holds exactly D-4's changes
- measure/mybooks/seeded/card-story.yaml: fit -- the same; the diff against `card-1.2.0.yaml` shows only D-4's changes, `name` and comments
- measure/mybooks/seeded/prompt-story.md: fit -- one start line, then LOCAL-1's text byte for byte; the marker stands twice
- measure/mybooks/seeded/runbook.md: fit_with_fixes -- F4, F5, F6, F7
- forge/tests/test_thin_pass.py: fit_with_fixes -- the rows for F1 to F3
- forge/tests/test_prompt_templates.py: fit_with_fixes -- F8 (the known sibling, and its glob)
- measure/runs/20261225-fill-prompt-history/check.py: fit -- the verdict line follows from its table
- measure/runs/20261225-fill-prompt-history/README.md: fit_with_fixes -- F9
- tests: fit_with_fixes -- red on the broken function for one template of eight, which is right (see below)
- DUPLICATION AND CONSISTENCY: one, the usage mapping (F3, second part); nothing to change now
- CODE QUALITY: a needless whitelist (F3); no function over 60 lines or 3 nesting levels
- one road / factory node: n/a -- nothing under `factory/` changes
- otherwise: a subagent with no brief is bent into the leader's row (F1), a new row kind loses the split (F3); a launched stage, an unknown model and a shared message id end `unmeasured`
- VARIETY: no unknown stops a stage; stage_cost.py always exits 0 with a reason
- class completeness: walked owner of a transcript, second message, row kind, time precision, model rate, duplicated id, launch road

## Empirics: the price (run before the code was read)

Fixture: a harness home with the leader's session and three subagent transcripts, two of `sources` (the second after a gate return, its brief named with a backslash) and one of `report`. Rates of claude-sonnet-5-5 per million: in 2, out 10, cache read 0.10, 5-minute write 2.50, 1-hour write 4.

| row | tokens in / out / read / 5m / 1h | by hand, USD | script |
|---|---|---|---|
| sources, worker 1 (message written twice) | 10 / 5000 / 200000 / 0 / 50000 | 0.27002 | |
| sources, worker 2 | 500 / 1000 / 0 / 10000 / 0 | 0.03600 | |
| sources | | 0.30602 | 0.306020 |
| report | 0 / 10000 / 1000000 / 0 / 0 | 0.20000 | 0.200000 |
| the leading agent | 1000 / 2000 / 100000 / 40000 / 0 | 0.13200 | 0.132000 |
| total | | 0.63802 | 0.638020 |

`arm.session_money` on the same home: 0.63802. Times by hand 630 s and 240 s; script 630.0 and 240.0, also with nanosecond stamps as Go writes them.

The stages as sessions of their own (`stage_session` rows): `unmeasured: unknown row kind 'stage_session'`, the safe direction.

| broken world | output |
|---|---|
| worker 2's first message names no brief | sources **0.270020**, leader 0.168000, total 0.638020 -- wrong, no warning (F1) |
| a helper subagent that names no brief | its 0.20 USD is in the leader's row, no warning (F1) |
| a brief of `report` with no `stage_start` row | the stage is absent, its 0.20 USD is in the leader's row (F1) |
| a worker of `sources` later given the brief of `report` | sources **0.376020**, report 0.200000 instead of 0.306020 and 0.270000 (F2) |
| one message id in two transcripts | `unmeasured: the rows sum to 0.908040, recount says 0.638020` |
| a model with no rate; a stage with no tokens | `unmeasured: report: no rate for ...`; `unmeasured: report: no tokens` |
| a new, harmless row kind | `unmeasured: unknown row kind 'critic_note'` (F3) |

The sum check cannot see F1 or F2: money moved between rows keeps the sum.

## Findings

**F1. A stage's price can be silently too small.** `stage_cost.py:75`. BLOCKS. A subagent transcript that names no brief goes to "the leading agent". Realistic cases: the leader pastes the return's text instead of the brief's path; a stage's worker starts a helper. Exact behaviour: in `calls_by_owner`, a *subagent* transcript with calls and no named stage raises `Unmeasured("a subagent transcript names no brief of a stage")`. The chat session must be told apart from it: `measured` passes `None` instead of `""` for a file outside `subagents`. The bar of row 9 is read on the whole run, so this costs only the split. The U3 runbook says built-in subagents do occur; if the Lead wants the split kept then, the alternative is a separate printed row "subagents that name no brief", never the leader's row.

**F2. Only the first message is read.** `stage_cost.py:117-122`. Fix before merge, not blocking (the factory's door sends the same worker only within its stage). Exact behaviour: `first_message` joins the text of every user message, string content or `text` blocks, never `tool_result` blocks; the present check "one transcript names briefs of X and Y" then catches it. Not proven: the form in which the harness stores a message sent to a running subagent.

Tried on a scratch copy with F1, F2 and the cut of F3: the hand fixture prints the same numbers, the four wrong worlds print `unmeasured`, the harmless kind prints the split.

**F3. The length: 164 lines against "about 20".** Fix before merge, not blocking. Most of the surplus is the unmeasured cases the edges ask for, and it stays.
- Smallest cut: delete `ROW_KINDS` and its comment (lines 20-24); lines 46-47 become `if not isinstance(kind, str): raise Unmeasured("a row of stages.jsonl with no `kind`")`, so a torn line still stops the split. The list protects nothing: an unclosed stage, a stage with no transcript and a wrong sum are caught elsewhere (the launched variant still ends `unmeasured`). One new kind on `w/story-flow` would lose the split.
- Duplicate: lines 87-92 repeat the usage mapping of `arm.py::session_money`. D-4 says "no change of `arm.py`", so it stays; a drift from the original shows as a wrong sum. The convergence of these readers is already record L-641HJZ; name this third place there.

**F4. Lines that wait for code are not marked.** `runbook.md`, precondition 3, the trial, step 11. Fix before merge, not blocking. Confirmed: neither origin/main nor `w/story-flow` (315c64da; the branch exists) has the flag `flow`, a `flow` field in the start row, or `--bug` on `free ask`. Control: the same search finds `request-file`. The builder named the first two; `--bug`, which the trial needs, is a third. Replace precondition 3's bracket with: "WAITING on 25.12.2026: `free start --flow story`, the `flow` field of the `start` row and `free ask --bug` are on no branch yet. Check: `Select-String '"flow"','"bug"' C:/QAFactory/forge2-wt/story-thin/factory/tools/free/*.go` prints lines for both words."

**F5. The seed writer's files are used but not checked.** `runbook.md`, precondition 4. Fix before merge, not blocking. `stand-check`, `leak.txt`, `seed/patch.diff` and `seeds.sha256` do not exist in this tree; only the last has a check. Add: "`Test-Path $check, $seeds/leak.txt, $seeds/seed/patch.diff` prints True three times (names only, never the contents)."

**F6. The two scripts of steps 9 and 10 will not paste as they stand.** `runbook.md:78-85` and the block ending at line 93. Fix before merge, not blocking: it fails loudly, but the two void checks do not run. The closing `'@` is indented by seven spaces; PowerShell requires it at the start of a line, and the Python body would be indented too. Exact change: both blocks, from `@'` to `'@ | python -B - $d`, start at column 0 inside a fence. The Python bodies, dedented, work on my fixture: each found its planted line.

**F7. Two gaps in the runbook's text.** Fix before merge, not blocking.
- "After run 3", the list of tests: `git diff --name-only <head>` does not show a test the agent left untracked, so row 7 would count too few. Add: "and `git -C $w ls-files --others --exclude-standard`".
- D-4's edge "the harness starts no subagent" is missing. Add to step 8: "`no subagent transcript names a brief of stage ...` may mean the leader did the step itself: read its answer; if so, the README says this run measured another thing."

**F8. `test_prompt_templates.py:58` cannot see the new template.** Known sibling; not blocking. The row alone turns `test_every_template_has_a_row` red: the glob needs `"mybooks/seeded/prompt*.md"` as well. Row: `("mybooks/seeded/prompt-story.md", <the start line of test_thin_pass.py>, OUT_BESIDES)`. `test_thin_pass.py:47-49` (marker exactly twice) then duplicates `between_markers` and can go.

**F9. README of the history check: say what is outside the count.** Fix before merge, not blocking. The files `runs.jsonl` and `scores.jsonl` under `measure/runs/forge-roles` hold a `fingerprint` and no `prompt` sha. They are role exams; `seeded.py` never calls `fill_prompt`. Add to "Not proven here": "Rows of the role exams (`measure/runs/forge-roles`) carry no `prompt` sha and are not among the 29; their runner, `seeded.py`, does not call `fill_prompt`."

**Rows for `test_thin_pass.py`** (with F1 to F3): in `test_unmeasured`, a subagent `c` with no brief -> "names no brief"; a second user message naming the other stage's brief -> "names briefs of"; the row `kind="new_step"` becomes a row with no `kind`.

## Answers to the header's other questions

- Cards: both load through `arm.load_card`. Free fills 4204 characters, story 4431, both to the last line of LOCAL-1's prompt; no leak phrase of the cards is in either. The command of precondition 2 gives True on the two texts with the call `/qa-factory <request>` before the story's.
- No file holds anything a later node owns.
- check.py: 29 rows, all equal to a new reading, support the verdict line, which rightly says "no kept run row" and not "no past run". The sha control has the negative claim's form (the same 12-character search over the same files). The `load_card` control uses the same function and loaders (50 of 58 accepted against 0 of 34). My own search of the whole tree (6218 files) found no old sha outside the check's folder and no `prompt` row outside its two folders.
- Old reading: `fill_prompt` of 653aee09^ and `check.py::filled(old=True)` gave the same text on all nine templates; the new reading too.
- On the broken `fill_prompt` the test is red for one template, `mybooks/free-prompt.md` (1060 characters against 3681). The other seven read the same both ways, so they cannot be red.
- Cyrillic: only `prompt-story.md` lines 10-14, the owner's task text carried from LOCAL-1. No CRLF.

## Needed from neighbours

- The three known siblings: the `forge/mechanisms.json` row, F8's row, the edit of `answers/README.md` (it still lists card 20).
- From S1 and S2: F4's three items. From the seed writer: F5's files.
- CI: `gh run list --branch w/launcher-data-1225` printed no run; the ratchets are unread. The branch needs its pull request.

## Not proven without the owner's computer

- F6: paste the block of step 9 into PowerShell.
- The real prepare: `python -B measure/tools/arm.py prepare --project measure/mybooks/seeded/card-story.yaml --arm free+factory --run thin-check-story`, and the free twin.
- The stand: `powershell -ExecutionPolicy Bypass -File measure/mybooks/stand/stand.ps1 -Action status`.
- Old arm folders: the README's own `Get-ChildItem` line; each of its three patterns occurs in one old reading.

## Trail

- Read whole: the header, the nine files, `price.py`, both older runbooks, part D sections 2 (D-1, D-2) and 6; `arm.py` 740-906, 951-1042, 1133-1319, 1357-1500; `next.go` 180-245, `run.go` 505-625.
- DoD: pytest on the two test files, last run: `18 passed in 1.41s`; `check.py` printed `verdict: no kept run row carries a prompt of the old reading (29 rows checked, 3 template versions differ)`.
- probe: `mutate_once.py --root <clone> --target measure/tools/arm.py`, the marker regex put back to a bare `=====`, test `test_template_comes_back_whole` -> `outcome: killed` (1 failed, 7 passed; unmutated control 18 passed). Before it I had put the old lines back by hand in the same clone and restored them: same result.
- probe of stage_cost.py: none -- the runner refuses targets outside `forge/` and `measure/tools` (two tries, `outcome: invalid`).
- Scratch: `/tmp/claude-0/s/707928842598/scratchpad/t-critic-d4-1` (`fx.py`, `t1.py`, `t2.py`, `prop/`, `clone/`). `git status --porcelain` of `/home/user/wt/int-b` prints nothing.
