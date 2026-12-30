# Verdict: plan 20261230-notes-into-rules-spec.md (row F32), t-11745QAK

Judged against origin/main e0f975e2; at a2a5fc95, where it moved during the review, `forge/hooks/` and `test_hooks.py` are the same and F29 has landed. The ruled texts and forks are not reopened. The plan's code and tests were built in a scratch clone.

plan (whole): blocker -- one finding blocks (N1: as carded, the `words` job is red); its cure is one step of the Lead's before the dispatch. failure_class: spec
(a) code, budget.py: fit_with_fixes -- N2, N3, N4, N5
(b) code, pre-commit: fit_with_fixes -- the code is right as written; N6 corrects sentences about it
(c), (d) texts and their places: fit -- both anchors exist on origin/main; no neighbour sentence contradicts them
(c2) held text: fit_with_fixes -- N7; not to be written as it stands, also after the owner's yes
tests: fit_with_fixes -- N2 adds one row; nothing to cut
card: blocker -- N1

## Findings

**N1. The card makes its own DoD unreachable. Blocks: yes.** Section 6 puts W-995EIN into `forge/rule-origins.md`; section 7 cuts the branch from origin/main, where that record does not stand (`git grep -c W-995EIN origin/main -- forge/owner-words.yaml`: nothing; control W-990EIN: 1; W-995EIN on the local `main`: 1). Built so in the clone, `words.py check` prints `red: forge/rule-origins.md:252: W-995EIN no such record`, and the same for line 469; the base has neither. So `ci.py --local --head HEAD` cannot exit 0. F29 carried its own record in its branch (61c26418).
Replace in section 7, line `role:`:
> - role: builder, one; branch cut from origin/main (F29 has landed). Before the dispatch the Lead commits `forge/owner-words.yaml` with W-995EIN to that branch, as F29's branch did (61c26418), unless `git grep W-995EIN origin/main -- forge/owner-words.yaml` already prints its line: without the record the `words` job is red.

**N2. `WAITS` reads quoted text as a wait, and one branch never earned its place. Blocks: no; before the build.** Measured on real coordinator commands (method in the Trail): 36 prints in 16,759 foreground shell calls, 27 transcripts, 26.11 to 30.12.2026. In vain (the call ended in under 60 s): 17, of them 13 in under 10 s. Little noise in number, about one print in two.
- Input -> wrong output: `cat > n <<E`, `sleep 90`, `E` -> told, though nothing waits.
- `to_main.py w/`: 29 calls, 27 already in the background, the other two ended in 5 and 14 s. No true hit: larger than the need.
- With the block under N3: 24 prints, 6 in vain; one true hit of 19 is lost.

Add to the table of test 2: `cat > n <<E\nsleep 90\nE`, not told.

**N3. A second reader of "is this a wait loop" in the same file. Blocks: no; before the build.** `budget.py::WAIT_LOOP`, read by `shape_of`, asks the same question, only within one line and case-exact; the plan writes the loop again beside it. Widen the one and build on it. Replace the code block of section 2 (N2 and N3 together):
```python
WAIT_LOOP = re.compile(r"(?i)\b(?:while|until)\b[\s\S]*\bsleep\b")  # read by shape_of and, inside WAITS, by wait_line

WAITS = re.compile(WAIT_LOOP.pattern + r"|\bsleep\s+(?:-s\w*\s+)?(?:(?:[6-9]\d|\d{3,})s?|\d+[mh])\b"
                   r"|\bgh\s[^\n|;&]*(?:\s--watch\b|\brun\s+watch\b)")

def wait_line(payload):
    """main only (row F32): WAIT_SAID beside a shell call that waits in the foreground, on a host that wakes the session at the
    end of a background command. Text after `<<` is not read: it is mostly a file being written. Not beside `dispatch.py new`:
    the form printed there fills the room. Never a refusal."""
    tool, ti = call_of(payload)
    cmd = ti.get("command")
    if tool not in SHELLS or not isinstance(cmd, str) or ti.get("run_in_background") is True or not host_row(payload).get("wakes"):
        return []
    return [WAIT_SAID] if WAITS.search(cmd[:READ_MAX].split("<<", 1)[0]) and not NEW_RUN.search(cmd) else []
```
The first line replaces the present `WAIT_LOOP`; `WAITS` stands below it. In section 7 the DoD's `-k` becomes `"names_the_next_check or foreground_wait or pre_commit or form or shape or hung"`, since `shape_of` now reads several lines. In "otherwise" of section 2, after "a loop past 4,000 characters", add: ", a wait that stands after a `<<`".

**N4. The plan's reason for the place claims more than the code does. Blocks: no; before the build.** Section 1 (a): "the only place that sees the wait itself (CI, push, exam, worker)". The place sees every call; the pattern does not. Of 900 foreground calls that held the chat 60 s or longer (1,997 minutes) it tells 19 (55 minutes, 3%): 2 of the 254 with a `git push`, none of the 204 with `ci.py`. It does catch the case behind W-993EIN (the loop on the exam log, 556 s) and today's six foreground sleeps, so it meets the need row F32 names: a wait on background work. Replace that sentence:
> Why there: the hook sees each shell call before it runs. It tells a wait on work that already runs elsewhere (a loop with `sleep`, a long `sleep`, `gh ... --watch`); a long check or push run in the foreground is not told, and "Background execution by default" of forge/COORDINATOR.md remains its rule. It speaks to main alone and costs nothing when nobody waits.

**N5. Two unmeasured points of the host. Blocks: no.**
(i) `run_in_background` in the hook's input is not proven. For it: it is a field of the shell tool's own input (1,104 calls carry `true`), the hook already reads `command` from that object, and the installed host (2.1.358) holds the words "names run_in_background ... If you did not set it, a hook of this session did". Indirect: `estimate, not verified`. Were the key absent, 213 background calls would have been told in vain, nine times the 24 prints of the foreground. Replace the last line of section 7:
> For the Lead to measure before the accept: the key `run_in_background` in a real hook input. In a scratch folder whose `.claude/settings.json` holds one PreToolUse hook that writes its input to a file, have a session run `sleep 1` in the background and read `tool_input` in that file. With no key there, (a) is not landed.

(ii) A one-shot run of the host with no person in it is also `main`, and "end the turn: its end wakes you" may end that run. None of the 27 transcripts is one (all `claude-desktop`). Add to the edges of section 2:
> - A main session with no person in it (a one-shot run of the host): told too; whether the end of a background command wakes it is not measured. The line is advice.

**N6. Sentences of sections 3 and 6. Blocks: no.** Measured (git 2.56.0.windows.2): a clean `git merge` ran no pre-commit; the plain commit after it did. But "what it brings was judged by CI" is false for a local branch no pull request carried. Replace the edge "Merge":
> - Merge: one finished by `git commit` prints it; a clean `git merge` runs no pre-commit (measured, git 2.56 on Windows) and prints nothing. A merge of origin/main brings what CI judged; a local branch merged so gets no line, and pre-push still judges it.

Both file headers list what the file does. Add to section 6, "Change here":
> the docstring heads of `budget.py` ("F32: a foreground wait of main gets one advice line.") and of `pre-commit` ("F32: a passed commit on `main` of the main checkout also prints the next check to run.").

**N7. (c2) contradicts the page it joins and leaves out parts of its source. Blocks: not this build (held); blocks its writing.** Its figures agree with the source (21 s, model, one measurement, no note). Against forge/CLOUD.md, Before the start, on origin/main:
- *Refusal.* The last bullet orders: a refused start -> records taken back, work to a running session or subagents. (c2) orders a scheduled task for the same event. A reader has two orders.
- *Double start.* The first bullet says to withdraw a left card first; (c2) does not. The card clicked in the morning and the task both start one brief.
- *Take.* "No start call and no card before ... `start: ready`" names no task, so (c2) reads as a road past the take: the session's clone would then lack the `cloud:` note.
- *Whose turn.* A start in a turn the owner did not write was refused. The probe did not measure creating a task in such a turn, and (c2) offers itself for "the owner is away" without saying so.
- *Left out.* The repository as the task's source (without it no checkout is promised); the host's stop hook, which asked the probe to commit files.

Its place is the last bullet, where cards, absence and refusals stand. There it replaces the sentence "When a start is refused, take its records back (above) and give the work to a session already running or to subagents.":
> When a start is refused or has left a card (withdraw the card first), or the work must begin while the owner is away, a session on the owner's computer starts the cloud Lead by a one-time scheduled task of the host: its remote trigger with `run_once_at`, the model field set to the Lead's model, this repository as its source, the default environment, no connectors, and the whole brief as its text. It needs no card; the take (above) comes before it as before a start call. Measured once, 30.12.2026: the session began 21 s after its due time, on the Lead's model. Not measured: creating the task over Remote Control or in a turn the owner did not write; a session of many turns, its subagents, a message sent to it, what a stop hook of the host does to it. It sends its starter no note: read the task's run log, the model first. When the task cannot be created, or shows no run after its due time, make sure it can no longer start, then take its records back (above) and give the work to a session already running or to subagents.

The sentences before and after it stay true. In the first bullet nothing changes: it sends a refused start to the last bullet. In section 1 replace "the same bullet, after (c)" by "the last bullet, in place of its sentence on a refused start", and in the r1 paragraph "The three texts below are the ruled ones" by "The texts (a), (c) and (d) below are the ruled ones; (c2) is not ruled and is held". Whether a session may do this unasked is the owner's answer (slug cloud-lead-by-scheduled-task); this verdict gives no go-ahead. If the build lands first, (c2) needs a record of its own, or it stays in the draft alone.

## Standing questions
- Q1 fit to the row: fit -- (a) to (d) are there; a worker, a lost state, a background call and Codex get nothing (run). Bytes: (a) 369, not about 325; (c) 200, not 121; (d) 336. No byte row is touched.
- Q2 silent decisions: fit -- repeat at each wait, 60 s, no post-commit hook: safe, and cheap at 24 prints in five weeks.
- Q3 seams: fit -- additive; `remind` keeps its order.
- Q4 class: N2 to N4, N7.
- Q5 tests: two behaviours, two tests, no duplicate row, values from the spec. My build has 28 test lines against 30 added code lines, and the branch adds none yet: fits TESTING item 5 (the plan's share is an estimate).
- Q6 duplication: N3. `.git/HEAD` beside `journal.linked_worktree` is ruled (F2). Else none found: grepped `WAIT_LOOP|SLEEP_HEADS|shape_of`, `gates: ok`, `foreground`.
- Q7 code quality: none found -- both functions under 12 lines, one nesting level.
- Q9 ratchets: none raised; `size_ratchet.py` exit 0 in the clone.
- Q10 variety: fit -- no frame spec. Unknown host: read as the default, named, advice only. Unknown HEAD: silence.
- Q11: fit -- a hint, nothing refused.
- Q12 one road: fit for the code (the host's difference is the data row `wakes` with a default); (c2) is a second road for a refused start until N7.
- Factory node: n/a -- writes nothing in `factory/`.
- otherwise: Codex -> silent (run); `wait $pid` -> silent, named; another branch or no HEAD -> silent; a trunk not named `main` -> silent, and pre-push already asks for `main`; a scheduled task that never runs -> no door in (c2), one in N7.
- Larger than the need? No, once `to_main` and the second loop pattern go. (b) is 14 lines, one file read, no process.
- Readers: anchors found; no test pins pre-commit's whole output.

class completeness: walked -- host (default, codex, unknown), caller (main, worker, one-shot), wait (loop, sleep, watch, quoted text, long check), checkout (main, linked, other branch), commit (passed, refused, merge), cloud start (begun, refused, card left, owner away, never run).
replacement texts: N1 to N7 re-read; not re-read: none. The N2/N3 block was run on a loop, a sleep, a watch, a heredoc, a background call, a worker, Codex, `dispatch.py new` and `to_main.py`, and replayed over the real calls.
probe: none -- a plan. In the clone instead: dropping the `run_in_background` test, telling on any branch, telling after a refusal each turned one planned test red; unmutated control 9 passed.

## Question to the Lead
The larger hold is long checks and pushes in the foreground (N4). The call's own `timeout` would show it without a word list: 494 foreground calls declared 590,000 ms or more; 322 held the chat 60 s or longer (909 minutes), 172 did not. Outside row F32; proposed as a node of its own, owner: the Architect.

## Trail
- Read: the dispatch header, spec (with c2), brief, row F32 and the rulings (local `main` 44ba95f1). At origin/main: budget.py, pre-commit, pre-push (head), `_io.py::run_steps`, codex_hook.py, settings.json, budgets.json, TESTING.md, CLOUD.md Before the start, and the places in the skill, mechanisms.json, checks.md, rule-origins.md, test_hooks.py. The cloud-Lead draft and its re-review, by grep.
- Replay: the 27 `*.jsonl` of this project's transcript folder, side chains left out, one row per call id, Bash and PowerShell only; hold = time of the result less time of the call, so a wait for an approval is inside it. 17,863 calls, 1,104 in the background. Plan's code: `fired 36 of fg 16759`, `>=60: 19 <60: 17 <10: 13`. Fixed code: `told 24 vain 6`; background calls told if the key were absent: 213.
- Narrow tests in the clone, fixed code: `60 passed, 404 deselected in 20.05s`. With the plan's own code the heredoc row fails, the others pass.
- `words.py check`: two red lines with W-995EIN in, none on the base. `refs: green`. Worst case of the pattern on 4,000 characters: 0.026 s.
- Not measured: the live hook input (N5), the wake on a cloud host, anything about scheduled tasks (N7 rests on the source paragraph).
