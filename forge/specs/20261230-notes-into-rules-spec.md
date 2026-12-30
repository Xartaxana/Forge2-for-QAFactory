# Draft: what stood only in the app's notes (row F32; t-11741QAK)

designer: forge/specs/20261230-notes-into-rules-spec.md

**r1 (the Lead, 30.12.2026), the Architect's rulings** (forge/specs/20261230-retro-sweep-decisions.md, Rulings on the Lead's forks of rows F31 and F32): F1 budget.py; F2 `.git/HEAD`, silent on any error and in a linked worktree; F3 is no contradiction, the bullet's next sentence stands. The texts (a), (c) and (d) below are the ruled ones, word for word; (c2) is not ruled and is held; the byte counts beside them are the draft's.

**r2 (the Lead, 30.12.2026)**: `forge/specs/reviews/20261230-notes-into-rules-plan-review.md` (blocker, N1), all seven findings taken with their texts.

Память: from the brief: W-993EIN, W-994EIN, W-995EIN; `memory.py find --ru "заметки"`: nothing more on these four points.

## 1. Texts for the Architect
Byte counts are by hand (estimate; the builder prints `len(text.encode())`).

**(a)** `forge/hooks/budget.py`, a new constant `WAIT_SAID`, printed to a coordinator beside each shell call that waits in the foreground:

> foreground wait: the owner cannot talk to you until this command ends. Next time start it in the background, tell the owner in one line what runs, then do other work or end the turn: its end wakes you. Only a wait under a minute that the next step needs may hold the chat (the 3600 s cap of CLAUDE.md limits a wait's length; it does not let a coordinator hold the chat)

About 325 bytes of code; `rules_worker`, `rules_coordinator`, `boot_page`: 0. Why there: the hook sees each shell call before it runs. It tells a wait on work that already runs elsewhere (a loop with `sleep`, a long `sleep`, `gh ... --watch`); a long check or push run in the foreground is not told, and "Background execution by default" of forge/COORDINATOR.md remains its rule. It speaks to main alone and costs nothing when nobody waits.

**(c)** `forge/CLOUD.md`, Before the start, the bullet "For Lead-class work name the", after "start the card with the Lead's model picked.":

> After the start no other session can switch it: the app's session tools find no session by a cloud session's id (27.12 and 30.12.2026); its events are still read by the tool that reads cloud sessions.

About 121 bytes with its leading space; CLOUD.md stands in no byte row. Why there: it is the reason the model must be right in the start call.

**(c2), HELD: written into the file only after the owner says that a session may create such a task with no question each time; the builder leaves it out until the Lead says otherwise.** `forge/CLOUD.md`, Before the start, the last bullet, in place of its sentence on a refused start:

> When a start is refused or has left a card (withdraw the card first), or the work must begin while the owner is away, a session on the owner's computer starts the cloud Lead by a one-time scheduled task of the host: its remote trigger with `run_once_at`, the model field set to the Lead's model, this repository as its source, the default environment, no connectors, and the whole brief as its text. It needs no card; the take (above) comes before it as before a start call. Measured once, 30.12.2026: the session began 21 s after its due time, on the Lead's model. Not measured: creating the task over Remote Control or in a turn the owner did not write; a session of many turns, its subagents, a message sent to it, what a stop hook of the host does to it. It sends its starter no note: read the task's run log, the model first. When the task cannot be created, or shows no run after its due time, make sure it can no longer start, then take its records back (above) and give the work to a session already running or to subagents.

**(d)** `.claude/skills/session-handoff/SKILL.md`, `## 3. What only this chat knows`, a second bullet:

> - Every note this session saved in the app's own memory names its carrier in the repository (a record id or a file), or holds only machine paths and local processes; a note with neither gets its carrier now. (discipline; no detector) (partner: forge/COORDINATOR.md, Journal, sessions and retro, the "Knowledge lives in repo files" line)

About 345 bytes; the skill stands in no byte row. Why there: this step already asks what is in no file. 

variety: none -- the forge has no frame spec; hosts are answered in section 2.

## 2. Code of (a), `forge/hooks/budget.py`
In `HOSTS`, the row of `DEFAULT_HOST` gets `"wakes": True` (the end of a background command begins a turn). The codex row gets none: not measured there.
The first line replaces the present `WAIT_LOOP`; `WAITS` stands below it.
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
In `evaluate`: `remind = [] if worker or lost else coordinator_line(...) + form_line(...) + wait_line(payload)`. No mark, no state.

Edges:
- A worker: nothing. `sleep` under 60 s outside a loop: nothing.
- otherwise: a wait in another form (a blocking tool, a script that sleeps, a loop past 4,000 characters, a wait that stands after a `<<`) prints nothing; a quoted text with `while ... sleep` prints it in vain. Both harmless: it is advice.
- A main session with no person in it (a one-shot run of the host): told too; whether the end of a background command wakes it is not measured. The line is advice.
- A lost state or no caps row: nothing. An unknown host name is read as the default host, as `host_row` does.
- The hook speaks before the call, the model reads it with the result (estimate): the first wait is not prevented, hence "Next time".
- The dispatch form's 9,477 bytes do not grow.

## 3. Code of (b), `forge/hooks/git/pre-commit`
```python
NOTE = ("main checkout: when this commit, or the last of a series, stands, run `python -B forge/tools/ci.py --local --head HEAD` in the "
        "background and read its exit: the next push of any session carries it, and a red commit holds that push")

def after_commit():
    """[NOTE] for a commit on `main` of the main checkout, else [] (row F32). One small file is read, no process runs: no commit
    is slowed. A linked worktree's `.git` is a file; that, another branch, a loose head and any fault print nothing."""
    try:
        with open(os.path.join(".git", "HEAD"), encoding="utf-8") as fh:
            return [NOTE] if fh.read().strip() == "ref: refs/heads/main" else []
    except Exception:  # noqa: BLE001 -- a hint never stops a commit
        return []
```
In `body`, before the print: `out += [] if code else after_commit()`. Printed after `gates: ok (1 checks)`; the exit code is untouched.

Edges:
- Linked worktree, refused commit, another branch, `.git/HEAD` absent, empty, cut or gone: nothing.
- Merge: one finished by `git commit` prints it; a clean `git merge` runs no pre-commit (measured, git 2.56 on Windows) and prints nothing. A merge of origin/main brings what CI judged; a local branch merged so gets no line, and pre-push still judges it.
- Cloud host: its checkout stands on the session's own branch: nothing. On `main` there the line is true.
- otherwise: a checkout whose `.git` is a file (submodule, separate git dir): nothing.
- Residual: ci.py reads the working tree, so another session's uncommitted file can redden the run; pre-push judges a clean copy.

Both lines are hints to a coordinator: they judge and refuse nothing.

## 4. Forks
- **F1, place of (a).** A: budget.py (recommended). B: the answer of `dispatch.py new`: the worker reads it too, and CI, push and exam waits are not met. C: reword COORDINATOR's "Background execution by default": 3 bytes are free, so a rule would be cut.
- **F2, how (b) knows the main checkout.** A: read `.git/HEAD` (recommended: "never slowed" holds literally). B: `journal.linked_worktree`, the one rule (L-50): a git process on every commit, up to its time limit. A is a second reading of that question, but its error is only silence.
- **F3, a contradiction met.** The bullet of (c) goes on "reads the model from the session's first events"; if the app finds no session by that id, that reading may fail too. Recommended: leave the sentence, measure it at the next cloud start.

Closed by the designer: the line of (a) repeats at every wait (no mark to store or clear); 60 s as "under a minute"; (b) stays in pre-commit, no post-commit hook (it would change `journal.GIT_HOOKS` and the installer).

## 5. Tests, `forge/tests/test_hooks.py`
expected from: this spec, sections 2 and 3. Strongest first.
1. `test_commit_on_main_names_the_next_check`: `mkrepo`, `git add -A`, commit. Hook on main: exit 0, lines `gates: ok (1 checks)`, `NOTE`. A staged token: exit 1, no NOTE. Branch `side`: none. A linked worktree on `main` (the main checkout on `side`): exit 0, none. `chdir` to an empty folder: `after_commit() == []`.
2. `test_a_foreground_wait_is_told`, a table through `call`: a loop with `sleep 30` over three lines, told; the same by agent `a1`, not; `gh pr checks 4 --watch`, told; the same with `run_in_background=True`, not; `Start-Sleep -Seconds 120` in PowerShell, told; `sleep 5`, not; `NEW_CMD + "; sleep 90"`, not; `cat > n <<E\nsleep 90\nE`, not told.

## 6. Readers
Of the Lead's ctx32.txt, less archive and records:
- Change here: `forge/mechanisms.json` (rows budget.py and pre-commit: the line counts in `cost`; pre-commit also "and one read of .git/HEAD"); `forge/rule-origins.md` (W-995EIN at the CLOUD.md bullet; a new heading for the skill's step 3); `forge/docs/checks.md` (after the `gates: ok` sentence: "A commit on `main` of your main checkout also prints which check to run next."); the docstring heads of `budget.py` ("F32: a foreground wait of main gets one advice line.") and of `pre-commit` ("F32: a passed commit on `main` of the main checkout also prints the next check to run.").
- Unchanged: `forge/docs/close.md` (step 3 still true); `session_start.py`, `install_joins.py`, `journal.py` (they read the hooks' names or `said` marks); `codex_hook.py` (passes the input on); `rule-cuts.json` (nothing is cut); the other listed files (mentions only).
- Who else orders the same: COORDINATOR, "Background execution by default" (worker launches) and "Knowledge lives in repo files"; `dispatch.py` names the same ci.py command to a builder. None contradicts.

## 7. Card
- role: builder, one; branch cut from origin/main (F29 has landed). Before the dispatch the Lead commits `forge/owner-words.yaml` with W-995EIN to that branch, as F29's branch did (61c26418), unless `git grep W-995EIN origin/main -- forge/owner-words.yaml` already prints its line: without the record the `words` job is red.
- owns: `forge/hooks/budget.py`, `forge/hooks/git/pre-commit`, `forge/CLOUD.md`, `.claude/skills/session-handoff/SKILL.md`, `forge/rule-origins.md`, `forge/mechanisms.json`, `forge/docs/checks.md`, `forge/tests/test_hooks.py`
- non-goals: no refusal, no ceiling raised, no byte in CLAUDE.md, COORDINATOR.md or BOOT.md.
- DoD: `python -B -m pytest forge/tests/test_hooks.py -q -k "names_the_next_check or foreground_wait or pre_commit or form or shape or hung"` green; `python -B forge/tools/ci.py --local --head HEAD` exit 0; texts (a), (c), (d) equal to the Architect's accepted ones.
- estimate: 30 code lines, at most 30 test lines, 5 lines of text and data.

For the Lead to measure before the accept: the key `run_in_background` in a real hook input. In a scratch folder whose `.claude/settings.json` holds one PreToolUse hook that writes its input to a file, have a session run `sleep 1` in the background and read `tool_input` in that file. With no key there, (a) is not landed.

## 8. Reading trail
Main checkout (origin/main's newer bytes not read): `budget.py` (evaluate, form_line, coordinator_line, host_row, HOSTS), `pre-commit`, `pre-push`, `_io.py`, `journal.py` (git_rc, linked_worktree), `to_main.py`, `ci.py` (head), `test_hooks.py` (fixtures), `budgets.json`, `mechanisms.json`, `docs/checks.md`, `docs/close.md`, the cloud-Lead draft (T1 to T3), four of the app's notes.
