# Session accounting and one-call reads: one spec for both decisions

Draft of t-11467ZSB, 28.12.2026. Decisions: `forge/specs/reviews/20261228-architect-cloud-session-accounting.md` (Decision 1-4) and `forge/specs/reviews/20261228-architect-one-call-replies.md` (Decision 1-5). Names are of HEAD 3c854771.

variety: none -- the forge's own accounting; no project, language or product axis is touched.

**Rulings of the Lead, 28.12.2026, until the owner's word.** F1 (a), F2 (a), F4 (a). F3: neither (a) nor (b) but one step further: `session_model` and `session_spend` are written on a cloud host only. A local session leaves its transcript on the computer and in the archive, so a mark there answers nothing, and each one would hold a tool call for up to 7 s. This narrows Decisions 2 and 3: a record for the Architect stands in the work list. The text below is changed accordingly.

## 1. What is built

1. `session_end` carries the session's tokens by role and model. `band.py` counts them; `retro.py`'s request line is read from the same count.
2. On a cloud host the budget hook writes two new events: `session_model` (role and model, at the first call that knows the model) and `session_spend` (a mark at each step of spend). `journal.py`, not the hook, folds the tokens into a mark, by the same function as at the close. So the hook never learns kinds or roles by model.
3. A cloud Lead's track that runs on the Architect's model gets one line.
4. The same hook pass counts replies that carry one read-only call and prints one line per streak.
5. `dispatch.py new` prints a first step: read the given files in one message.

**The one reading rule** (docstring of `journal.py`, `forge/docs/journal.md`): `tokens` is cumulative over the whole session, so the LAST event of a journal that holds the field is the session's count; never add two of them. It answers edges 2 and 3 with no code: closed twice, closed and gone on, marks and then a close, two marks written at once.

Classes of the checks (P27). The one-call line and the cloud line are advice to a role (judgment). Nothing here refuses a tool call.

Direction of error. A count that fails: the event is written without the field, one stderr line, never a zero. The one-call detector errs to silence: what it cannot read as read-only breaks the streak. The cloud line errs to silence: any doubt prints nothing.

## 2. Nodes, in order, one builder

One branch, one commit per node. Estimates are net changed lines with docstrings and printed texts counted: `estimate, not verified`; the Lead's check is `git diff --numstat` per commit.

| node | files | code | test |
|---|---|---|---|
| N1 | the two measuring scripts, copied | 0 of ours (424 copied) | 0 |
| N2 | band.py, retro.py | 22 | 16 |
| N3 | journal.py, retro.py, session_start.py | 34 | 26 |
| N4 | budget.py, caps.json, CLOUD.md | 48 | 30 |
| N5 | budget.py, caps.json | 42 | 24 |
| N6 | dispatch.py | 3 | 3 |
| N7 | the pages forge/docs/journal.md, forge/docs/session.md | 6 of text | 0 |
| N8 | acceptance runs, the Lead | 0 | 0 |
| all | | about 149 | about 99 |

`test:` rows below stand strongest first; the builder writes them top-down until the branch's test lines reach its code lines.

**owns of the builder's dispatch:** `forge/tools/band.py`, `forge/tools/retro.py`, `forge/tools/journal.py`, `forge/tools/dispatch.py`, `forge/hooks/budget.py`, `forge/hooks/session_start.py`, `forge/caps.json`, `forge/CLOUD.md`, `forge/docs/journal.md`, `forge/docs/session.md`, `forge/docs/close.md`, `forge/tests/test_band.py`, `forge/tests/test_calibration.py`, `forge/tests/test_token_tools.py`, `forge/tests/test_start_tools.py`, `forge/tests/test_hooks.py`, one test file of `dispatch.py new`, and the N1 folder (F4).

The Lead adds `band.rows` and `budget.reads` to the Layer-3 list of `forge/TESTING.md` before N2.

**Release rule for every node** (seam e): new code, comments, printed texts and data hold no card id, record id, task id, model name or path of ours. Models are read from the transcript and from the host's bindings.

### N1. The two measuring scripts

- Files: `window.py` (105 lines) and `drill.py` (318 lines) of the folder `token-usage` in the owner's home, copied byte for byte to the folder F4 rules (recommended `measure/runs/20261228-token-usage/`), with a `README.md` of three lines: what each counts, the command that runs it, the two decisions that use it.
- `window.py` has no filter by session. One session is counted by giving it a home that holds only that session. The README gives the recipe: copy `<sid>.jsonl` and the folder `<sid>/` under `<tmp>/.claude/projects/p/`, run with `USERPROFILE=<tmp>` (and `HOME=<tmp>` on posix). No line of the script changes.
- Test: none. DoD: `cmp` of each copy with its source; `python -B forge/tools/ci.py --local` green.

### N2. One count of requests and tokens

**`forge/tools/band.py`, new function `rows(messages)`**, about 14 lines:
- Input: an iterable of `(role, message)`, the message being the `message` object of an assistant line.
- It calls `message_use({"type": "assistant", "message": m})`; `BAD` and `SKIP` are passed over. A message id already seen anywhere in the call is passed over; a message with no id is counted each time.
- It returns `{"<role>/<model>": {"requests": n, "in": .., "out": .., "cache_read": .., "cache_write_5m": .., "cache_write_1h": ..}}`: `dict(zero(), requests=0)` filled by `add(row, usage_tokens(u))`. Nothing counted: `{}`.
- `report`, `scan`, `fold` and the state file with its `VERSION` do not change.

**`forge/tools/retro.py`, new generator `asked(paths, win, handles)`**, about 4 lines: `(role, message)` of each assistant line inside the window, `role_messages` over every path, the first path as `coordinator`.

**`forge/tools/retro.py::session_counts_tx`**: the `models` dictionary and its two statements go. The request counters become `c.update({"txreq:" + clean(k): v["requests"] for k, v in band.rows(asked(paths, win, handles)).items()})`. The one-call and prose counters stay as they are. The price is one more pass over the files at a retro (band's own fold of the largest local session took 4.8 s, the brief's fact).

Behaviour that changes, named: a request is now a message with a sound usage object (before: any message with a model), and an id that stands in two transcripts of a session is counted once, for the first (before: once per role).

**Measuring step before the commit.** `retro.py check` compares stored blocks byte for byte. The builder runs it over every file of `logs/retro/` whose session has a transcript on this computer, before and after the change, and hands back both lists of verdicts. A file that turns red only after it: `rows` takes `(role, id)` as its seen key, one word, and the hand-back says so; still red: a question to the Lead.

test:
1. `test_band.py`, one table through `band.rows`: two roles and two models with all five kinds; an id repeated on three lines counted once; an id repeated under a second role counted for the first; a `<synthetic>` line, a line with no model and a damaged usage object not counted; no message gives `{}`.
2. `test_calibration.py`: the fixture `turn` gains a `usage` object (its messages have none, so the request line would vanish); the existing assertions on `requests by role and model` and on a worker named by its handle stay as they are and now guard the shared road.

DoD: `python -B -m pytest forge/tests/test_band.py forge/tests/test_calibration.py -q`; the two verdict lists.

### N3. The events in the journal

**`forge/tools/journal.py`**
- `MARKS = ("session_model", "session_spend")`, and `EVENTS` ends with `+ MARKS`. Neither is in `NEEDS_TASK` nor in `BY_HAND`: a hook writes them.
- A `session_model` note keeps `role:<role> model:<model>` in its text, as `cap_warning` keeps its role: no pattern, no fields of its own.
- New function `session_tokens(root, session)`, about 11 lines: late import of `band` and `retro` (as `trail_lines` does with trail.py, because retro.py imports this module); `band.rows(retro.asked(band.transcripts(session), ("", "9999"), retro.handle_roles(<the entries' objects of load(root, session)>)))`. Any exception: one stderr line `tokens not counted: <exception>` and `None`.
- `write`: for `session_end` and `session_spend` it calls `session_tokens` BEFORE the lock, like the witness, so a long count holds no one. `extra_fields` puts the result in as `tokens`, read by `getattr`, since the Namespace of `dispatch.py new` has none; its rule "only a true value is stored" keeps an empty count out of the line. That is "absent, never zero".
- New predicate `no_work(o)`: `git_refusal(o)` or an event of `MARKS`. `git_refusal` stays as it is: `retro.py::place` counts by it.
- The docstring gains the reading rule of section 1.

**`forge/hooks/session_start.py::nb_parts`** and **`forge/tools/retro.py::missing_list`**: `git_refusal` becomes `no_work`, one word each and the import. Why it is owed: after N4 every cloud session has a journal file that lands in main. Without this a short one would stand as a live neighbour and as a session that owes a retro, and a mark after `session_end` would bring a closed session back to life (edge 15).

test:
1. `test_token_tools.py`: a session with a main transcript and one worker under `CLAUDE_CONFIG_DIR`. `session_end` holds `tokens` equal to a hand count by role and model; a second `session_end` after one more message holds the larger cumulative count; a `session_spend` holds the same form; with no transcript the key is absent and nothing is said on stderr.
2. `test_start_tools.py::test_git_refusal_is_no_sign_of_life`: the loop also appends a `session_spend` line to both files; the expected `0 live` and `missing: 1 nb1` do not change.
3. Two rows in `test_journal_write`: a `session_model` and a `session_spend` with no task are written.

DoD: `python -B -m pytest forge/tests/test_token_tools.py forge/tests/test_start_tools.py forge/tests/test_journal_dispatch.py -q`.

### N4. The hook's two marks and the cloud line

**`forge/hooks/budget.py`**
- `line_use` returns a fourth value, the model (`use[1]`). `scan` keeps it in the state as `model`.
- State: `fresh` and `SHAPE` gain `model` (str or None) and `step` (int, 0).
- `shaped`: a state that lacks the key `step` is of the old shape: its `offset`, `ctx`, `spend` and `last_id` start again (0, None, 0, None), so the transcript is read once from its beginning; `t0`, `said`, the role and the levels stay. One condition.
- New function `model_mark(root, session, role, st, path)`: when `st["model"]` is known and `model:<model>` is not in `said`, it adds that mark, owes `session_model` with the note `role:<role> model:<model>` and the worker's task, and for `main` returns the lines of `astray`. One event per model seen, so a switch in the middle of a session is one more event (edge 5).
- New function `spend_mark(root, session, role, st, step)`: when `step` is set and `st["spend"] // step` is above `st["step"]`, it stores that number and owes `session_spend` with the note `role:<role> spend <n>`. Several steps passed at once give one mark.
- New function `cloud()`: `session_start.cloud_text(os.environ)[0]` is not empty, the one cloud test, imported late; an exception is False. `model_mark` asks it only when it meets a model not yet in `said` (the mark goes into `said` on any host, so a local session asks once a model), `spend_mark` only when a step is passed (`st["step"]` moves on any host). Not a cloud host: nothing is owed, nothing is printed.
- New function `asides(root, role, st, path, rows, info)`: one `try` around `model_mark`, `spend_mark` and the one-call judgment of N5. An owed mark is a pair (event, note) in the list it returns; the advice lines go into `info`; an exception is one stderr line `budget: marks not judged: <exception>`. `evaluate` calls it after the insertion of the caps line and before `tell`, and journals the returned pairs, with the worker's task, right after its `save(sp, st)` and before any return that follows. So an error here never skips a cap, and a hook stopped while it journals does not repeat the mark at the next call. A row of None returned earlier.
- New function `astray(root, model, path)`: `[line]` when all three hold, else `[]`; any exception is `[]`. `model_mark` calls it past its own cloud test.
  1. The `model:` value of `.claude/agents/architect.md` is a part of the session's model id.
  2. The `model` of `.claude/settings.json` (the Lead's binding) is another value: a project that binds both roles to one model is never told.
  3. The first user message holds a line `role: lead` (`first_user_text`, the same reader as a worker's dispatch; F1).
  The line: `model: this cloud session was started for a Lead's track (role: lead in its brief) and runs on <model>, the Architect's model: say so in your first message and go on; the starter restarts it or lets it run (forge/CLOUD.md)`.
- Both roles of names: `session_model` says `main` for the coordinator, as every note of this hook does; the keys of `tokens` say `coordinator`, as the retro's stored lines do. The docstring of `journal.py` says so in one clause.

**`forge/caps.json`**, the `main` row gains `"spend_step": 10000000`. It is read as `(rows.get("main") or {}).get("spend_step")`; absent, null or no positive integer: no mark. One value for the main session and its workers. It stands in a role row because `load_rows` refuses a row with no role and no caps. A project that keeps its own older `caps.json` has no marks and still has the close.

**`forge/CLOUD.md`, Before the start**: item (3) reads `writes that name, the record ids and a line "role: lead" or "role: architect" into the brief`; in the first bullet `(discipline; no detector)` becomes `(detector: budget.py says it at the session's first tool calls when the brief holds "role: lead")`.

test (`test_hooks.py`):
1. On a cloud host (the variable set by the test), a worker, spend over two steps: one `session_model` and one `session_spend`; the next call writes nothing more; a transcript grown past the third step writes one more mark; a second model writes one more `session_model`. The same calls with the variable absent: no event, no line.
2. `astray`, through the hook, rows added to test 1's parameters: cloud with `role: lead` on the Architect's model prints; each of these alone prints nothing: not a cloud host, `role: architect`, no role line, the Lead's model, both roles bound to one model.
3. A state of the old shape (no `step`, an `offset` at the file's end, a `spend`) is read again: the model is known, the spend is not doubled, `t0` and `said` stay.
4. No `spend_step` in the row, and no transcript: no mark, no error.

An autouse fixture of `test_hooks.py` deletes the cloud variable, so the file reads the same on a cloud host; a row about a mark sets it. `events(root)` stays as it is.

DoD: `python -B -m pytest forge/tests/test_hooks.py -q -k "budget or hung or form"`; the timing run of section 4.

### N5. The one-call detector

**`forge/hooks/budget.py`**
- `line_use` returns a fifth value: one True or False for each `tool_use` block of the line, from `reads(block)`. The line is parsed already; nothing is parsed twice.
- State: `calls` (list, the flags of the reply being read) and `chain` (int). In `scan`, at the first line of a new message id, the reply before it is closed: `chain` grows by one when `calls` is exactly `[True]`, else it is 0 and the mark `chain` leaves `said`; then `calls` starts empty. The flags of the line are added. The old-shape condition of N4 covers these two keys.
- New functions `reads(call)` and `reads_too(fw, c)`. True for `Read`, `Grep`, `Glob`. For a shell tool True when no segment of `foreign_write.events` writes to a file (a redirect to `/dev/null` passes), at least one segment has a head other than `cd` and `export`, and each segment is one of: only `NAME=value` words (`foreign_write.parse` gives None); a head of `cat cd cut echo export grep head ls printf pwd sort tail tr uniq wc`; `sed` with an option group that holds `n` (`-n`, `-ne`) and nothing for `foreign_write.writes` to name; `git` whose subcommand (by `foreign_write.git_target`) is `status`, `log`, `diff` or `show`. `foreign_write` is imported late, inside the same `try` as the reading: any exception, the import's too, is False, because an error here would let a worker past its cap. Residual: `sort -o`, `git diff --output`, a command inside `$(...)`.
- In `asides`, after the marks: when the main row's `read_chain` is a positive integer and `chain` has reached it, `once(st, "chain", <line>, info)`. The mark leaves `said` when the streak breaks, so the line comes once per streak.
- The line: `one-call reads: the last <n> replies each carried a single read-only call, and every reply pays for the whole context again: send the next independent reads in one message`. For `main` it ends `, or give the search to a scout`; a worker cannot launch one and does not see that half.

**`forge/caps.json`**, the `main` row gains `"read_chain": 3`.

**When the line appears.** A reply is closed by the first line of the next one, so the third one-call reply is known while the fourth or the fifth is under way. The hook cannot judge the reply it runs in: its own calls may not stand in the transcript yet (seen in this designer's session: the hook at the second call of the first message found no usage line). Counting the running reply would accuse a reply of several calls of being a single one.

test (`test_hooks.py`):
1. One table over a transcript of replies: three single reads and a fourth reply print once and not again at the next call; two reads in one message, a reply with no call and a write each break the streak, and a new streak of three prints again. The worker's text holds no `scout`, the main one does. One row more: a worker over its stop cap whose `foreign_write` cannot be imported is still refused.
2. One table through `reads`: True for `grep x f | head -3`, `cd d && git -C e log`, `sed -n 1,5p f 2>/dev/null`, `grep "a|b" f`, `S=/d; grep x $S/f | cut -c1-80`, `grep x f; echo --; cat g`, `sed -ne 5p f`; False for `S=1`, `export A=1`, `echo a > b`, `grep x f && rm f`, `cat a > b`, `sed -i s/a/b/ f`, `git push`, `python x.py`, an unknown tool, an input that is a list.
3. No `read_chain` in the row: silence.

DoD: as N4, with the timing run repeated.

### N6. The first step of a brief

**`forge/tools/dispatch.py::prepared`**: when `a.given` holds more than one entry, the first line printed after the header is `first step: read the files under given: in one message`. It names the list that stands a few lines above and does not repeat the paths. One entry or none: no line. The stored header, which `header <task>` prints again, does not hold it, as it does not hold the role rules. `parse` reads a line it has no name for as the end of a path block, so `check` over a pasted brief is not changed.

test: one assertion each way in an existing test of `new` with two given paths and with one. DoD: that test file.

### N7. The pages

`forge/docs/journal.md`, What the journal is: "On a cloud host a hook also writes which model the session and each worker ran on and, from time to time, the tokens used so far. The `session_end` line holds the tokens by role and model where the computer holds the conversation; the last line that holds them is the session's total up to that line." `forge/docs/session.md`, Limits: one sentence on the one-call line, with `forge/caps.json` as the home of its number. `forge/docs/close.md`: "Is the session's last journal line a session_end?" becomes "Is the session's last journal line, a hook's model and token marks aside, a session_end?" The pages ship: plain words, no ids. DoD: `python -B forge/tools/ci.py --local`.

### N8. Acceptance

See section 5. No code.

## 3. Edges

| edge | answer |
|---|---|
| 1 no transcript | `band.transcripts` gives `[]`, `rows` gives `{}`, the field is not stored; no error. The hook: no model known, no `session_model`; no spend, no mark |
| 2 closed twice, or closed and gone on | the count is cumulative, the last event with `tokens` holds; a later mark or close is larger |
| 3 never closed | on a local host its transcript stands. On a cloud host the last `session_spend` that was committed and pushed with the journal holds; a later one is lost with the container. Lost besides: what was spent after it, less than one step per transcript that ran since (F2). A session whose transcripts all stay under a step leaves only its `session_model` events |
| 4 half written, damaged, no model | the hook reads whole lines only (`rfind` of a newline); at the close `transcript_lines` passes over a torn line; a line with no model is `BAD` in `usage_line` and is counted by neither. `band.py`'s own `bad_lines` still shows damaged ones |
| 5 the model switched | one more `session_model`; two rows for the role in `tokens` |
| 6 role not read | the hook writes `unknown` (`map_role`); in `tokens` the role comes from the `role:` line, then from the journal's `handle:`, else `other` |
| 7 parallel calls on one state | a mark may be written twice: the same fact, and the last one holds. The one-call line may print twice in one batch, as a cap warning may today |
| 8 a state of the old shape | read again once from the start (N4); a worker's cut and clock stay |
| 9 Codex | `codex_use` gives no model: no `session_model`, no one-call count, no `tokens` at the close. On a local host no mark, as for every session there; on a cloud host a `session_spend` with its number in the note alone |
| 10 a cloud session on the Architect's model with an Architect's task | silent: only a brief with `role: lead` is told; a brief with no such line is silent too |
| 11 chains, pipes, two reads, a denied call | N5 `reads`; two reads in one message break the streak; a denied call counts, its reply paid for the context |
| 12 readers of the closed list | section 6 |
| 13 the line at main and at a worker | two texts, once per streak |
| 14 added time | section 4 |
| 15 a mark after `session_end` | `no_work` keeps marks out of `neighbours`; the last event of work stays `session_end` |

States of what is read. `caps.json` absent or malformed: `caps missing` as today, no mark and no one-call line. `.claude/agents/architect.md` or `.claude/settings.json` absent or cut: no cloud line. The journal busy for 10 s, or the count longer than the 30 s of `_io.py::journal`: the hook prints `journal not written`, the call passes, that mark is lost and the next step writes the whole count again; a lost `session_model` is not repeated, and the next `tokens` names the model anyway. A transcript gone between two calls: the last value stays, as today.

Named residuals. The replies after `session_end` (the last commit and push) are not in the close. A session that makes one tool call may end before its model is known. A session begun as a copy of another holds the copied messages in both counts. The one-call list is the decision's: `rg` and `find` are not in it.

## 4. The hook's time

Measured by the builder at N4 and again at N5, on a copy of a transcript of at least 20 MB with the state at its end: the median of 20 runs of `budget.py` before and after, for (a) a call with no new line, (b) a call after one new `Bash` line, (c) a first call after the update (the full read), (d) a call that writes a mark. The numbers go into the hand-back. (a) or (b) more than 50 ms above the old median: a question to the Lead before N5 is committed.

(d) is run with the cloud variable set. Expected: (a) no change; (b) one import of `foreign_write` and its neighbours; (d) one run of `journal.py`, plus the count for `session_spend`, up to the 4.8 s band.py takes on the largest local session (the brief's fact). How often: about 2.7 bn tokens in the measured cloud week over 10,000,000 is about 270 marks a week, on cloud hosts alone. `estimate, not verified`; command after a week: a count of `session_spend` lines per journal.

## 5. Acceptance: what a local run proves and what needs the cloud

**Local, before landing (the Lead):**
1. One finished local session of this week, its journal copied to a scratch root: `journal.py --root <scratch> --session <sid> --event session_end --by lead --note check`, against `window.py` on a home that holds only that session (N1), both over whole transcripts. Per model, each of input, output, cache write (5m plus 1h) and cache read within 5%. The two choose a message's usage differently (window.py the line with the largest output, band.py the first); in the lines read for this draft (section 8) the repeated lines were equal, so a gap in output alone points there.
2. The marks and `astray`: the hook run by hand in a scratch root with the cloud variable set, on a copied transcript; that the host sets it so is the cloud's half.

**The next cloud session that lands:**
1. Its journal on `main` holds a `session_model` for `main` and for each worker, and a `session_end` with `tokens`. That proves the transcript's place, the time limit of the hook and the model's name there.
2. Whether the first user message there is the brief: started with `role: lead` on the Architect's model, the session shows the line. A track on the right model proves only silence. One look at its events, and at a wrong-model start when one happens; none is staged.

**One working week after landing** (the one-call decision): `drill.py` over local transcripts of that week. The share of one-call replies must fall below 72% (main) and 82% (subagents). How often the line is followed by a reply of several calls is not counted by `drill.py`: the Lead counts it once with an inline script that finds `one-call reads:` in the transcripts and reads the next reply. The Architect judges by the second number first: with 30 firings or more, a reply of several calls after fewer than half of them takes N5 out; the shares are reported beside it. N5 is taken out by reverting its commit and the `read_chain` key; N4 stands without it.

## 6. Readers

The brief carried no readers list; the lines below come from Grep over `forge/tools`, `forge/hooks`, `forge/board`, `forge/tests`, `forge/project`, `forge/docs`, `forge/models`, `forge/mods`, `.claude`, `.github`, `.codex` for `git_refusal|missing_list|session_counts_tx|line_use|extra_fields|nb_parts|caps\.json|session_end`: 93 hits in 17 files. The Lead adds `dispatch.py context --all --owns <files>` to the builder's brief.

| reader | answer |
|---|---|
| `session_start.py::neighbours`, `nb_parts` | changes in N3 |
| `session_start.py::last_text` | unchanged: it may show a mark as the last event, with its time |
| `session_start.py::reset_coordinator_mark` (`clear_marks`) | unchanged: the names it clears do not match `model:` or `chain` |
| `retro.py::missing_list` | changes in N3 |
| `retro.py::own_event`, `place`, `tally` | unchanged: an event they do not name is not counted |
| `retro.py::window` | its text is unchanged; its result begins at the first `session_model`, so a retro counts from the session's first calls and not from its first dispatch. Stored files are recounted in their own window |
| `retro.py::stored_counts`, the retro files | unchanged; the retro gains no token line |
| `calibration.py` | unchanged code: `session_tx` reads the shared count; `Window.sessions` lists more sessions, the short ones too |
| `snapshot.py` | unchanged: its last 20 lines are printed raw, a line with `tokens` is about 1 KB (estimate) |
| `journal.py read`, `open`, `states`, `scan` | unchanged: `read` prints the field, which is how the repository answers the acceptance question |
| `worklist.py`, `trail.py`, `dispatch.py::collect` | unchanged: they pick events by name |
| `foreign_write.py` (imports `budget.SHELLS`) | unchanged |
| `codex_hook.py` (calls `budget.body`) | unchanged; edge 9 |
| `dispatch.py::caps_line` (reads `caps.json` through budget) | unchanged: it takes `FIELDS` by name |
| `forge/mechanisms.json` rows of `budget.py`, `caps.json`, `usage_line.py` | unchanged: they say why a file exists |
| skills session-handoff and session-retro | unchanged: the close is still one command and the journal's last line of work |
| the token spend page (another task) | the future reader of `tokens`; it follows the reading rule |

Blind spots. Transitive: `trail.py` and `calibration.py` through `retro.py`, answered above. Built path or name: none found. Pinned values: the exact event lists in `test_hooks.py` (N4), the exact keys in `test_journal_write` (N3), the request line in `test_calibration.py` (N2). Short stem: `rows` is a new name in `band.py`; no `band.rows` stands in `forge` today (Grep `band\.` over `forge/**/*.py`). Prose: `forge/docs/session.md` says other sessions are those whose journal does not end with a `session_end` line; it stays true for a person. Stale base: `estimate` that 3c854771 is `origin/main`; command: `git rev-parse origin/main`.

## 7. What can be left out, and the smallest form

| part | can it go | smallest form, taken here |
|---|---|---|
| N1 scripts | no, both acceptances rest on them | a byte copy and three lines of README |
| `band.rows` | no | one function; the hook has no count by kind |
| `tokens` at `session_end` | no, it is the record itself | written by `journal.py`, no new command |
| `session_spend` | yes, if the 9 of 45 sessions with no close are accepted as lost | one number in the state; the count is the close's |
| `session_model` | mostly: `tokens` names every role and model. It alone serves a session that neither closes nor passes a step | one note. Decided, so kept |
| the cloud line | yes: after landing, the journal shows the wrong model anyway; the line shows it while a restart is still cheap | one function, about 14 lines |
| `no_work` | no, once marks exist | one predicate, two words changed |
| the one-call detector | it is the decision's trial, with its own exit | counts in the pass that runs already |
| the first step in a brief | yes; it is one line | the line without the paths |
| `forge/docs` | no: the pages would describe the journal wrongly | three sentences |
| a new reader command | left out: `journal.py read` answers | none |

## 8. Forks, small choices, trail

### Forks

- **F1. How the hook knows that a brief is a Lead's track.** Nothing marks it today. (a) A line `role: lead` or `role: architect` in the brief, asked of the starter by `forge/CLOUD.md`, read as a worker's `role:` is; a brief without it is silent. (b) Words of the brief (`Lead`, `track`): no change for the starter, false accusations likely. (c) Every cloud session on the Architect's model is told, with "if your task is a Lead's": no change for the starter, one line of noise for each right one, and edge 10 is broken. **Recommended: (a).**
- **F2. Whose spend passes the step.** The decision says "the session's spend" and "at most one step". The hook knows one transcript at a time. (a) Each transcript passes its own steps, and each mark counts the whole session: the loss is less than one step per transcript that ran since the last mark. (b) One sum for the session: exactly one step, but a shared state file for all workers, a second lock and a write at every call. (c) Main alone writes marks: the fewest, and a long worker under a waiting main is lost. **Recommended: (a) with 10,000,000**, one data value; the mean cloud session of the measured week is about 60 M (2.7 bn over 45, an estimate over an estimate).
- **F3. Every session now leaves a journal file**, a one-question chat too: an untracked file in the main checkout that no close commits. (a) As decided: `session_model` at the first call that knows the model. (b) `session_model` for `main` on a cloud host only: local sessions have their transcripts, and no stray files; workers as in (a), their session has a journal already. **Recommended: (b)**, one condition more in `model_mark`. It narrows Decision 2, so it is the Architect's word. **Ruled: both marks on a cloud host only**, see the head; `no_work` stays needed, a cloud journal lands in main.
- **F4. Where the scripts go.** Your seam (f) says `measure/tools`. That folder is a `code` row with the words `ratchet`, `dead-code`, `refs` and `rule-code` in `forge/project/project.json`: copied as they are, the scripts have no `card` line (red on `refs`), and `drill.py` has functions over the complexity limit of 20, counted by reading (`crap` red, a baseline row each). (a) `measure/runs/20261228-token-usage/`: the place for "measured numbers, with the command that produced them" (`forge/project/carriers.json`), where some thirty scripts stand and only `suppress` reads. (b) `measure/tools` with card lines and baseline rows: no longer "as they are". **Recommended: (a).**

No node waits for F1 or F2 beyond its text; F4 is ruled before N1 and F3 before N4.

### Small choices, closed here

- The step and the chain length stand in the `main` row of `caps.json`, not in every row and not in `limits.json`: the hook reads that file already.
- The one-call line comes when the third reply is complete, not while it runs (N5).
- Damaged usage lines are not counted in the journal and not reported there; `band.py` shows them.
- The event names: `session_model` is the decision's; `session_spend` is chosen beside it. A reuse of `cap_warning` would raise the cap counts of retro and calibration.
- The one-call line is not journaled: the acceptance counts it from the transcripts.
- The hook writes the marks through `_io.py::journal`, the one road, though it costs a process.

### Contradictions of the brief

- `owns:` and the DoD put the draft at `forge/specs/20261228-session-accounting-spec.md`; `handoff:` names `forge/specs/reports/20261228-session-accounting-draft-report.md`. The designer writes one file: this one. The report path is not written.
- Seam (f) against the gates of `measure/tools`: F4.
- The fact "`shaped` accepts a state that lacks a key" is true and is why the old-shape condition is owed: accepted as it is, an old state would keep its offset and never learn its model until a new reply.

### Reading trail

Read whole: the two decisions, `budget.py`, `usage_line.py`, `band.py`, `caps.json`, `siblings.md`, `CLOUD.md`, `window.py`, `drill.py`, `forge/docs/journal.md`, `project.json`, `ci-jobs.json`. Read in part: `retro.py` (counts, window, transcript readers, `session_counts_tx`, `counts_block`, `missing_list`), `journal.py` (constants to `states`, `vet_b18` to the end), `dispatch.py` (`parse`, `joined` to `header`, `prepared` to `new`), `session_start.py` (`neighbours`, `nb_parts`; the rest by Grep), `foreign_write.py` (`norm` to `writes`, `parse`), `_io.py` (`tool_module`, `limits`, `journal`), `calibration.py` (`Window`, `journal_part`, `session_tx`), `crap_ratchet.py` (its rule), `session.md`, and the tests of these files by target.

Measured by this designer: usage repeated on the lines of one message id is equal on every line, Grep `"id":"msg_...|"output_tokens":` over the main transcript of session 3ddd721b (160 matches) and one worker's (60 matches). `crap_limit` is 20 (`forge/budgets.json`). No `test_*.py` for retro alone: its counts are tested in `test_token_tools.py`, `test_start_tools.py` and `test_calibration.py`.

Not measured, no shell: every line estimate; the complexity of `drill.py` (command: `python -B forge/tools/crap_ratchet.py --list` with the file in place); the added time (section 4); whether a cloud session's first user message is its brief (section 5).
