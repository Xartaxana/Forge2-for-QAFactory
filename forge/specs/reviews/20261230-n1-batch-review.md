# Review t-11718QAK: node N1 of the retro sweep of 30.12.2026 (F1 to F7) and the texts F11 to F13

Reviewed: commit 5708b266e, `git diff f27b504b9 5708b266e`, builder task t-11696QAK.

## Verdict

- whole diff: fit_with_fixes -- 8 findings, none blocks alone; findings 1 to 4 are fixed before merge because the printed or written words misdirect
- F1 words.py: fit_with_fixes -- one line, last, nothing written; finding 5
- F2 worklist.py: fit_with_fixes -- finding 1
- F3 session_start.py: fit -- both forms end with the words; they agree with forge/COORDINATOR.md (`old processes:` row)
- F4 budget.py: fit_with_fixes -- finding 2
- F5 journal.py: fit -- agrees with D-177EIN and with Acceptance (a `blocker` owes a re-review)
- F6 caps.json: fit -- only the designer's warn moved; stop 400000 stays; forge/budgets.json untouched
- F7 dispatch.py and its measurement: fit_with_fixes -- findings 4, 6, 7
- F11 CLOUD.md: fit_with_fixes -- finding 8
- F12 evidence skill: fit_with_fixes -- finding 3
- F13 project/COORDINATOR.md: fit -- nothing W-931ZSB asks is lost
- tests: fit_with_fixes -- finding 5

## Findings

1. **F2 sends the reader away from a red only they can settle.** forge/tools/worklist.py:1956 `LEFT_DOOR`. Surface: the red names two records, a card and a word, and the added sentence says "a record of another session" without saying which. Input: my new word W-9BBB names the older card L-5AAA. Output: `L-5AAA: named by W-9BBB of this change`, then "a record of another session is its own to settle". Read of the card, it says leave it, and my push stays red. This is the usual case: cards outlive sessions, and the open cards carry at least 14 different tags. The word's tag decides, not the card's.
   Fix (before merge): replace the added sentence with `the tag that ends the W- id is its writer's session: not yours -> that session settles it; yours -> look at the card, whatever its own tag`. The assertion in test_worklist.py:1693 follows, and so does the `fix` cell of row F2.

2. **F4 never stops when the page is read by a shell command, and Codex has no other road here.** forge/hooks/budget.py:401 `coordinator_line`. Only the tool name `Read` sets `coord_read`. `codex_hook.py::calls` turns Codex shell calls into Bash or PowerShell and produces no Read. Run: Codex payloads `Get-Content forge/COORDINATOR.md`, then two journal calls, gave a reminder each time; Claude Code with `cat forge/COORDINATOR.md` did the same. The old code said it once. Now every act carries the false statement "was not read". The builder's dispatch prescribed "by the Read tool", so this is a spec defect, not the builder's.
   Fix (before merge): beside `ACT` add
   `PAGE_READ = re.compile(r"(?:^|[\n;&|]\s*)(?:cat|head|tail|sed\s+-n|type|gc|get-content)\b[^\n;&|<>]*\bforge[\\/]+COORDINATOR\.md\b", re.I)`
   and, before the `ACT` test, a shell call whose string command matches it appends `coord_read` and returns `[]`. One test row: a shell read, then an act, no reminder. This adds a branch, so the fix round owes a re-review.

3. **F12 leaves out the step that failed.** .claude/skills/evidence/SKILL.md:109. The row's case is "left to finish and the critic rejected". In t-11169JHC the critic read the work before the late edges were in and returned a blocker (journal: "the Architect's edges reached the builder after its start (F2-F7)"). The text repeats "let it finish" and does not say the critic waits. "Its review" also has no clear owner.
   Fix (before merge), whole paragraph: `A worker already running on the old statement: decide at once, not when its work is reviewed. If the delta undoes what it is writing, tell it to stop and hand back done and not done. If the delta only adds, let it finish and send the delta as the next round; a critic reads the work only after that round.` The quoted text in the table follows.

4. **F7's clause misses reds it was written from.** forge/tools/dispatch.py:84 `CRAP_CLAUSE`. It names two ends: at the limit with an unreached line, and complexity 5 or more with no test. Two of the nine `crap` runs were red only on a half-covered function between them: 52370767404 (`install.py::hook_lines`, 9, 35.7%) and 52367750689 (`serve.py::chosen`, 16, 50%). A third, 52041413298, also held `replay.py::main` (19, 85.2%) and `row_problems` (17, 75%). "In its own process" can also be read as a separate process, the opposite of what is meant. The number 5 is true only while `crap_limit` is 20.
   Fix (before merge): after `none above crap_limit` put `; CI adds coverage: c * c * (1 - covered)^3 + c above crap_limit is red there (c the complexity), and only a test that calls the function inside the pytest process covers it`. The two assertions in test_dispatch_paths.py (418, 436) follow.

5. **F1: one named edge has no row, and a comment claims too much.** forge/tools/words.py:1149. The dispatch says exit 1 (registry busy) prints no form line. The mutant `if code == 2` -> `if code` survived `test_add_refusals`, and test_words.py holds no row with a busy registry. Also, `words.py add` with no file exits 2 through argparse with a usage text and no form line, while the comment says "every refusal of the CLI".
   Fix (before merge, small): one row with the lock held (or `add_file` returning 1) expecting no form line; the comment says "every refusal of add past argparse".

6. **F7's sibling in Go is left.** forge/tools/dispatch_go.py:11 `GO_CLAUSE` says go-crap "refuses the same functions" as the cyclomatic check. It does not: at least 4 failed runs (52143262824, 52178697909, 52383020756, 52530083736) are red on functions of complexity 6 or 7 with zero coverage. The table counts the Go row and draws no conclusion from it.
   Fix (before merge; the file is outside this builder's owns, so the Lead widens the round): replace the bracket with `(no test run; go-crap on CI adds coverage: c * c * (1 - covered)^3 + c above 20 is red)`.

7. **F7's numbers differ from the logs in three places.** forge/specs/20261230-retro-sweep-decisions.md, "F7, measured". `tests` is red in 9 runs, not 8. The row red 10 times is `go-crap`, inside the job `go-cover`. The range "complexity 5 to 17, coverage 0 to 50%" omits the 19 at 85.2% and the 17 at 75%. The conclusions on file mode and on Python paths stand.
   Fix (before merge): correct the three.

8. **F11 promises a line some retros lack.** forge/CLOUD.md:34. Of 41 retro files with a version 5 session id (taken here as cloud sessions: my reading, not verified) 8 have no such line; their windows start 08.12 to 19.12.2026.
   Fix (before merge, small): end the line with `of its retro file, where it has one`.

Notes, no fix asked. The reminder's text names dispatch, accept or reject and now also prints at a commit; harmless. D-177EIN's `open` field says the F5 words are not built: close it when this lands.

## The critic's questions

- Q1 fit to the spec: fit_with_fixes -- each row does what its `fix` cell says; F2 and F4 do it with the wrong result (1, 2)
- Q2 silent points: fit -- the first-other-call print after an act stays, the safe way
- Q3 seams: fit -- local, additive edits
- Q4 class: fit_with_fixes -- finding 6
- Q5 tests: fit_with_fixes -- finding 5; no duplicate rows, no new file, expected values cite the spec
- Q6 duplication and consistency: none found: no second reader or writer in the diff; `add_file` is the old body moved
- Q7 code quality: fit -- complexity: coordinator_line 10, old_text 10, duties 9, main 5, add_file 4
- Q8 hygiene: fit -- LF kept, `git diff --check` prints nothing
- Q9 ratchets: fit -- no row raised; `raised` in caps.json carries date, old, new and reason
- Q10 frame: n/a -- forge tools only; no unknown value blocks
- Q11 judgment in code: fit -- prints only, no refusal added
- Q12 one road: fit -- no second road
- docs: fit -- roles.md and session.md tell the new numbers and the reminder; the `docs: none` line names both pages
- reworded sentences against their bodies: fit_with_fixes -- findings 1, 2, 5, 6

class completeness: hosts (Claude Code, Codex: finding 2); languages (Python, Go: finding 6); exits of `add` (0, 1, 2, argparse: finding 5); forms of `old_text` (full, cut, zero, `?`: all right). Sibling refusals of worklist.py, journal.py and dispatch.py: not walked one by one; the table drops them with a reason.

F4, calls as asked. Acts not seen: `$J --event accept`, `git -c user.name='a&b' commit`, `git \` + newline + `commit`, `git merge`, `gh pr merge`, SendMessage. No act, yet a line: `git log --grep=commit`, `git commit-graph`, `pytest .../test_dispatch.py`, `grep x forge/tools/journal.py`. Both are the row's accepted error. The state that never stops is finding 2.

replacement texts: 1, 2, 3, 4, 6, 8 re-read; not re-read: none. The pattern of finding 2 was run alone on 11 commands: it matches `cat`, `cd && sed -n` and `Get-Content` of the page, and none of the project's page, grep, git add, git commit, `sed -i`, a spec named n9-coordinator.md, `ls`, a journal call. It was not run inside the hook.

## Probe

Scratch clone at 5708b266e, clean before each; control: `test_hooks.py -k "coordinator_reminder or old_processes or reset_survives"` 3 passed.
- budget.py, the Agent/Task branch dropped: `outcome: killed` (assertion at test_hooks.py:1713)
- words.py, `if code == 2` -> `if code`: `outcome: survived` (finding 5); the same row unmutated: 1 passed

## Trail

- Prints seen from scratch: F1 (missing file, broken JSON, no registry), F2, F3 full and cut, F4 (28 calls through budget.py and codex_hook.py). F5 and F7 were printed as constants, F6 through `caps_text`: `limits: tokens 330000/400000`.
- F7: `gh run list --status failure --limit 120`: 40 runs in 27 to 30.12, 37 of `ci`; `gh run view <id> --log-failed` for all 37, counted by `##[error]FAIL <row> (exit n)`: crap 16 (9 exit 1, 7 exit 3), go-crap 10, tests 9, go-dead 9, release-tree 6, vulture 3; `M mode` in one log (52289809796).
- F7 formula: crap_ratchet.py `needs_coverage`, `judge_coverage`; `crap_limit` 20 in forge/budgets.json.
- F13: W-931ZSB read whole; `journal_tokens` is false in forge/project/project.json, so the journal's token fields do not break the rule. The three coordinator pages hold 63,177 of 63,187 bytes.
- Rows run: the three above, `test_add_refusals`, and the 7 rows `-k blocker_says` selects: passed.
- Not checked: the context figures of the 29 designers (F6), taken from the table; the whole test files. `gh run list --branch w/t-11696QAK` is empty: no CI run of this branch exists yet, so the ratchets and the full files are unproven.
