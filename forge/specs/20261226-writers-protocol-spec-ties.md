# Build spec, node B (ties): the joint file, the replayer, the traces, their tests, the mechanism rows

Record L-677NVY, task t-11123NVY. The builder needs this file, `forge/specs/20261226-writers-protocol-seams.md` (the seams
file) and the accepted files of nodes A (model) and C (fixes), not the plan
(`forge/specs/20261226-writers-protocol-plan.md`). A `<SLOT: ...>` is filled by the builder from the named source.

## 1. Scope, frame

owns:

| path | what |
|---|---|
| `forge/models/writers/joint.json` (new) | section 2 |
| `forge/tools/replay.py` (new) | sections 3 and 4 |
| `forge/models/writers/traces/*.json` (new, 10 files) | section 5 |
| `forge/tests/test_writers_model.py` (new) | section 6 |
| `forge/mechanisms.json` | section 7: two rows rewritten, two new |
| `forge/tools/size_ratchet.py` | one pattern added to `MECH` (fork F2) |

Non-goals: no model text, no runner, no fix of a tool; no import of test code or of `measure/` into tool code; no judging
through `journal.py::load`, `::states`, `::collisions`, `dispatch.py::collect` or `worklist.py::read_store`; no trace with
three roots or three bases; no change of `forge/ci-jobs.json` (its `tests` row runs the new test file).

- variety: none -- a forge tool over two forge stores; no language, project, harness or stage reaches it.
- Invariants of `factory/RULES.md`: none touched.
- Direction of error: no existing function takes a more consequential role. The replayer is a new judge; its dangerous
  side is a false green (a race that did not happen, a tool that was not driven). Its guards: landing (4.3), the
  hold at the write, and T2, which demands red with a protection taken out. A false red costs one reading.
- Checks added, all data: trace shape (shape), joint file against model and code (xref), replayed outcome and mechanism
  pattern (presence). Whether the joint file tells the truth about an action is judgment: the code critic's.

Forks F1 and F2 (section 9) are ruled as recommended in S4 of the seams file.

## 2. The joint file `forge/models/writers/joint.json`

One JSON object, UTF-8, one row per line. All keys required, no other key:

| key | value |
|---|---|
| `schema` | `"joint/1"` |
| `modules` | `{"Journal": ["journal-main", "journal-life"], "Worklist": ["worklist-main", "worklist-lock"]}`: a module and its main runs, equal to the `kind: main` rows of `runs.json` both ways |
| `actions` | list of `{"module", "action", "code": [symbols], "says"}` |
| `invariants` | list of `{"module", "invariant", "properties": ["P1".."P5"], "controls": [runs] or "none -- <reason>", "tests": [test ids]}` |
| `controls` | list of `{"run", "trace": "<file>"}` or `{"run", "test": "<test id>"}`: exactly one of the two |
| `traces` | list of `{"file", "properties", "test"}` |

A symbol is `path::name`, a test id `path::test_name`; `name` is a top-level function, class or constant.

### 2.1 Rows copied as they stand

Shorthand of this section only (the file holds full paths): `TT` = `forge/tests/test_token_tools.py`, `TW` =
`forge/tests/test_worklist.py`, `TD` = `forge/tests/test_dispatch_paths.py`, `TR` =
`forge/tests/test_writers_model.py::test_traces`.

| module | invariant | properties | controls | tests |
|---|---|---|---|---|
| Journal | `UniqueIds` | P1 | `notag`, `ids-nolock` | `TT::test_issue_tagged_two_clones_same_number_different_tags`, `TW::test_add_issues_tagged_id_and_needs_a_session`, `TR` |
| Journal | `GuardAtWrite` | P5 | `life-nolock` | `TD::test_held_owns`, `TT::test_prepare_then_dispatch_flow`, `TT::test_prepare_never_demotes_a_live_task_and_reject_frees_the_area`, `TR` |
| Journal | `ReadIsWriteOrder` | P5 | `nowait` | `TR` |
| Journal | `LineKept` | P3 | `none -- an append to the session's own file cannot be switched off; the one way to lose a line, a branch that moves, is assumption A3 of the plan` | `TT::test_journal_concurrent_writers` |
| Worklist | `HoldRule` | P2 | `hold-nolock`, `ours` | `TW::test_take_and_take_over`, `TW::test_takeover_edges_saved_whole_or_refused`, `TW::test_merge3_both_sides_and_rules`, `TW::test_merge_driver_states`, `TR` |
| Worklist | `NoReturnedHold` | P2 | `nomark` | `TR` |
| Worklist | `EntryKept` | P3, P4 | `entry-nolock`, `nosession` | `TW::test_merge_landing_three`, `TR` |
| Worklist | `RecordKept` | P3, P4 | `add-nolock` | `TW::test_merge_driver_host`, `TR` |

One more invariant in A's main configuration (a type check, say) gets a row with `"properties": []`, `"controls":
"none -- <reason>"`, and may have `"tests": []`; no other row may.

`controls`: each run maps to the trace of its own name (`notag` to `notag.json`, and so on), except: `entry-nolock` and
`add-nolock` both to `adds-notes.json`; `ours` to the test `TW::test_merge_driver_states` (its row 4 drives the break
through the real driver).

`traces`: one row per file of section 5, `properties` from its table, `test` = `TR`.

### 2.2 `actions`: filled from A's modules

One row for each action TLC prints by name: every definition at the top level of `Next` in a module, those in `fires` of
`runs.json` included. `action` is A's name; `code` is taken by meaning from this table (several merge actions: each the
row of its kind), every symbol with its full path; `says` is one sentence on what the action leaves out.

| meaning | code |
|---|---|
| prepare a new task | `forge/tools/dispatch.py::new`, `::prepared`, `::clash_of`, `forge/tools/journal.py::issue` |
| prepare an existing task again | `forge/tools/dispatch.py::prepared`, `forge/tools/journal.py::vet_launch` |
| dispatch | `forge/tools/journal.py::judge`, `::vet_launch` |
| reject, accept | `forge/tools/journal.py::judge`, `::write` |
| the read step of a lock-off journal action (`ReadUnlocked`) | `forge/tools/journal.py::load`, `::take_lock` |
| the clock moves | `forge/tools/journal.py::write`, `forge/tools/worklist.py::now_ts` |
| journals merged | `forge/tools/journal.py::files` (a file per session; git joins them) |
| take, release, note | `forge/tools/worklist.py::cmd_set`, `::hold_refused`, `::set_state`, `::hist` |
| take-over | `forge/tools/worklist.py::take_over` |
| add | `forge/tools/worklist.py::cmd_add`, `::new_record` |
| the read step of a lock-off list action (`ReadUnlocked`) | `forge/tools/worklist.py::writable`, `::locked` |
| a fast-forward (`MergeForward`) | an empty list; `says` begins `git alone: ` |
| merge with one base | `forge/tools/worklist.py::driver`, `::merge_record`, `::merge_group`, `::merge_appended`, `::pick` |
| merge with two bases | the same and `forge/tools/words.py::driver_keys` |
| refused merge | `forge/tools/worklist.py::merge_group`, `::stop` |
| a merge refused by the mark | `forge/tools/worklist.py::merge_group`, `::marked`, `::both_changed` |

An action with no fitting row: read A's module, name the functions it abstracts, say so in the hand-back.

### 2.3 The check: `replay.py::joint_problems(joint, root)`

Returns a list of texts, empty when all hold; each names the row and the missing name. Python files are parsed with `ast`,
never imported; `.cfg` and `.tla` are read as text. An absent or broken file is a problem text, not a traceback.

1. Shape: the keys above, no unknown key, no repeated `(module, action)`, `(module, invariant)`, `run`, `file`.
2. Every symbol and every test id exists: the file is there and defines the name at its top level. An empty `code` is a
   problem unless `says` begins `git alone: `.
3. Every action is defined in `<module>.tla` (a line `Name ==` or `Name(<args>) ==`, leading blanks allowed); every name in
   `fires` of the module's main runs has an action row.
4. The invariants in each main run's `.cfg` equal the module's invariant rows, both ways.
5. The control runs of `runs.json` equal the `controls` rows, both ways. A control's `invariant` in `runs.json` is the one
   row whose `controls` holds that run, and the one invariant its `.cfg` lists.
6. `controls` of an invariant row is a non-empty list or a text `none -- <reason>`.
7. The files of `traces/` equal the `traces` rows, both ways; a control's `trace` is one of them; each loads with no
   problem (3.3).

Invariants of a `.cfg`: drop what follows `\*` on a line, split on blanks, take the words after `INVARIANT` or `INVARIANTS`
up to the next word of `SPECIFICATION INIT NEXT CONSTANT CONSTANTS CONSTRAINT CONSTRAINTS ACTION_CONSTRAINT
ACTION_CONSTRAINTS PROPERTY PROPERTIES SYMMETRY VIEW ALIAS POSTCONDITION CHECK_DEADLOCK INVARIANT INVARIANTS`.

## 3. A trace

A JSON file under `forge/models/writers/traces/`; one written by hand from a counterexample may live anywhere.

### 3.1 Top level: all keys required, no other

| key | value |
|---|---|
| `schema` | `"trace/1"` |
| `name` | the file name without `.json` |
| `says` | one sentence: the scenario and what the tools must do |
| `off` | the protection whose removal must turn the trace red: `lock` or `tag` (by `--off`), `tools` (by `--tree`, the commit before node C), `none` (no control) |
| `roots` | `["a"]` or `["a", "b"]`: clones of one template, each on its `main` |
| `steps` | non-empty list, run in order, numbered from 1 |

The template holds one open record (`$rec.id`), one closed task with an issued id, the tools, one commit.

### 3.2 Step kinds: the key `do`

**Calls.** Common keys: `root` (required); `exit` (required outside `together`, forbidden inside); optional `as`, `says`,
`lacks` (lists of texts the output must hold, must not hold). `?` = optional; `id` absent means `$rec.id`.

| `do` | further keys | the real call |
|---|---|---|
| `prepare` | `session`, `path`, `task`? | `dispatch.py new`, the fixed form of 4.4 |
| `dispatch` | `session`, `task` | `journal.py --event dispatch --task T --note "role:builder replay" --session S` |
| `reject` | `session`, `task`, `text` | `journal.py --event reject --task T --cause tooling --note "failure_class: tooling; <text>" --session S` |
| `open` | none | `journal.py open` |
| `take` | `session`, `text`?, `id`? | `worklist.py --session S set ID --state in_work [--note TEXT]` |
| `release` | `session`, `text`, `id`? | `... set ID --state open --note TEXT` |
| `note` | `session`, `text`, `id`? | `... set ID --note TEXT` |
| `take_over` | `session`, `text`, `id`? | `... set ID --take-over --reason TEXT` |
| `add` | `session`, `text` | `worklist.py add`, the fixed form of 4.4 |

**`merge`**: `root`, `from` (a root name: its newest commit; or `$x.commit`), `bases` (1 or 2), `exit` (0 or 1), `says`?,
`lacks`?. Judged: the number of merge bases, git's exit, the texts. With `exit` 1 the records of `root`'s list are also
equal before and after; then the merge is aborted.

**`together`**: `how`, `calls` (2 to 8 call steps with no `exit`), `ok` (exactly so many exit 0) or `ok_min` (at least so
many), `refused`? (`{"exit", "says"?}`, holds for every call that did not exit 0; required when `ok` is below the number of
calls), `as`? (names the one call that exited 0; legal only with `ok` 1; `refused` may use it, the count is judged
first). `how` is `at_once` (all start together and are held at the write) or `same_second` (one after another in the
listed order, inside one second); both in 4.3.

**Looks** at the raw files; no tool is called:

| `do` | keys | holds when |
|---|---|---|
| `distinct` | `of`: list of texts | all are different |
| `record` | `root`, `holds`: `{field: value}`, `id`? | each field of the record equals the value; `null`: the field is absent |
| `entries` | `root`, `match`: `{field: value}`, `count`, `id`? | exactly `count` history entries hold all of `match` |
| `kept` | `root`, `from`: list of roots | every call so far in a `from` root that exited 0 left what it wrote in the files of `root` (4.5) |
| `read_order` | `root`, `task` | the lines this trace's calls wrote for the task in `root`, sorted by (second, session file name, line number), stand in the order the calls wrote them |

References: `as: "x"` stores a result; a later text may hold `$x.id` (the task or record id), `$x.session`, `$x.commit` (the
commit that holds the write). Every text of a trace is its own, so entries can be told apart; the one exception is
`nosession.json` (section 5).

### 3.3 Load: `load_trace(path) -> (trace, problems)`, over the pure `trace_problems(trace, name) -> problems`

`load_trace` reads the file (not JSON or not UTF-8: one problem) and hands the parsed object and the file's name to
`trace_problems`, which reads no file, clock or process and holds every other check of this section.

All traces of a call are loaded before anything runs. One problem in one of them: every problem is printed with its file,
step number and word, exit 2, no repository is built. Problems: not JSON or not UTF-8; an unknown or missing key; an
unknown `do`, `how` or `off`; a value of the wrong JSON type (`true` is no number); a root not in `roots`; `exit` missing
or forbidden; both or none of `ok`, `ok_min`; a missing `refused`; `bases` other than 1 or 2; a reference no earlier step
stores; an `as` used twice or equal to `rec`; one session in two roots (assumption A3 of the plan); session `s0` (the
template's); `name` unequal to the file name. One table drives it: `STEPS = {do: (required keys, optional keys)}` and
`TYPES = {key: type}`; no branch per kind.

## 4. The replayer `forge/tools/replay.py`

First line `# card: L-677NVY`, then the docstring: usage, exits, residuals (4.6). Module level imports are the standard
library only: the tools under test are imported in the child, from `--tree`.

### 4.1 Command line and exits

```
replay.py [--tree D] [--off lock|tag] [--jobs N] [trace.json ...]   replay (default: every file of forge/models/writers/traces)
replay.py --joint                                                   check the joint file (2.3)
replay.py --child SPEC                                              internal: one call of a tool, held or timed
```

- `--tree D`: the checkout whose `forge/tools`, `forge/board`, `forge/hooks`, rows file, `.gitattributes`, `.gitignore`
  are driven; default: that of `replay.py`.
- `--off`: the protection is patched out in every call: `lock` makes `journal.take_lock` open the file and lock nothing;
  `tag` makes `journal.tag_of` return an empty text. Red is then the expected sight.
- `--jobs`: traces side by side, default `min(4, os.cpu_count() or 1)`.

One line per trace, in the order given; a red one is followed by the last 15 lines of that call's output, indented:

```
ok          hold-nolock  1.9 s
RED         nowait  step 3 (prepare): exit 0, expected 1
not judged  nosession  step 1 (together): the calls did not land in one second in 5 tries
```

Exit: 0 all as expected (`--joint`: no problem); 1 a trace is red or the joint file has a problem; 2 cannot judge: a
refused trace, `--tree` without the tools, no git, a tool that lacks a held name, a call over its cap, a group that never
landed, a temporary folder inside a repository. Red beats not judged. Never a traceback for these.

### 4.2 The worlds

1. One `tempfile.TemporaryDirectory(prefix="replay-")` per run holds everything and is removed at the end, on an exception
   too. Its real path inside `--tree` or the checkout of `replay.py`: exit 2, nothing built.
2. Environment of every child and git call: the caller's, less every `GIT_*`, `FORGE_SESSION`, `WORKLIST_TODAY`; `TMPDIR`,
   `TEMP`, `TMP` point into the run's folder (`worklist.py::lock_path` puts its lock file there).
3. The replayer's git calls carry `-c user.name=replay -c user.email=replay@example.invalid -c commit.gpgsign=false -c
   core.editor=true -c gc.auto=0 -c maintenance.auto=false` (detached maintenance would race the removal).
4. The template: `git init -q -b main`; copy the parts of `--tree` named in 4.1, no `__pycache__`; the empty word registry;
   `logs/journal/seed.jsonl` with two lines of task `t-8`, a `prepare` with `"issued": true` and an `accept`, both of
   25.11.2026; one `add` by session `s0`; commit all.
5. From the tools under test, by one child process that prints JSON: `words.REG`, `words.render([])`, `worklist.ROWS`, and
   `words.driver_keys()`, or `[["merge.forge-store.driver", words.driver_want()]]` when `driver_keys` is absent (the
   commit before node C).
6. Per trace and try, one `git clone -q -c <key>=<value> ... <template> <folder>` per root, the pairs in the order of
   `driver_keys()`, then `gc.auto=0`, `maintenance.auto=false`.
7. After each step that wrote (a call that exited 0; a whole `together`), `git add -A` and `git commit -q --allow-empty` in
   each root it touched: that is `$x.commit`.
8. A merge: fetch `main` of the other root's folder; count `git merge-base --all HEAD <commit>` (other than `bases`: red);
   `git merge -q --no-edit <commit>`.

### 4.3 One call, and calls held together

Every tool call is a child: `sys.executable -B replay.py --child <spec.json>`; the spec holds the tool, its arguments, the
tools folder, `off`, the marks file and, in a group, the gate folder. The child sets `sys.path[0]` to the tools folder of
`--tree` BEFORE it imports a tool (else it loads the tools beside `replay.py`), wraps the names below in their module, sets
stdout to UTF-8 and exits with the tool's `main(arguments)`.

| tool | the stamp is near (mark `reach`) | the write (mark `write`) |
|---|---|---|
| `dispatch`, `journal` | `journal.judge` | `journal.append_bytes` |
| `worklist` | `worklist.now_ts` | `worklist.save` |

A mark is a line `<kind> <time.time()>` appended to the call's marks file before the wrapped function runs. A name the
module lacks: the child prints `replay: <tool> has no <name>` and exits 70, which the parent reads as `not judged`.

Gate: each child of a group imports, wraps, writes `ready-<k>`, waits for `go-<k>` (poll 5 ms). The parent starts all and
waits for all `ready` files, then:

- `at_once`: writes every `go`. At its first `write` mark a child creates `at-<k>` and waits until two `at-` files stand or
  `HOLD_S = 1.0` s has passed, then writes. Lock present: the first writes after 1 s, the second, waiting at the lock (10 s,
  `journal.py::LOCK_WAIT_S`), then reads that write. Lock gone: both have read before either writes, so the break shows
  every time. Under `--off lock` the cap is 20 s, so a slow machine cannot hide the break.
- `same_second`: waits for the beginning of the next second (`time.sleep(1 - time.time() % 1)`), writes `go-1`, waits for
  child 1 to end, writes `go-2`, and so on. The clock is the machine's own, never patched. The group LANDED
  (`landed(marks)`) when the first `reach` of every call exists, all lie in one whole second, none in its last 0.05 s.
  Not landed: the whole trace starts again in new clones, `TRIES = 5` in all, then `not judged`. Landing is judged before
  the outcome.

The reach decides, not the stamp: with `fix-stamp` in, the second line is stamped one second LATER (fork F1).
`journal.judge` runs under the lock directly before the stamp, for `journal.py` and for `dispatch.py new`.

Cap: `CALL_S = 60` for a call, for `ready` and for `go`; over it the group's children are killed: `not judged`, the step
named.

### 4.4 The fixed forms

- `prepare`: `--root <root> new --role builder --session S --given a.md --non-goals n --handoff h --edges e --dod "python -B
  x.py" --siblings "none -- replay" --card A1 --carry-skip replay --otherwise "none -- replay" --test "none -- replay"
  --owns "<root>/<path> (new)"`, and `--task T` when given.
- `add`: `--root <root> --session S add --kind task --topic gates --text TEXT --source session:replay --new --priority P2
  --title-ru TEXT --feature queue`.
- Results: for `prepare`, `dispatch`, `reject` the last output line that begins `{"ts"` is the journal line as written, its
  `task` is `$x.id`; for `add` the last line is the record id.

### 4.5 Judging

1. The first step that does not hold ends the trace: red, the step's number and kind (a call in a group: `2.1`), what came,
   what was expected.
2. A call: the exit first, in both directions, then `says`, then `lacks`. `Traceback (most recent call last)` in an output
   is red whatever the exit.
3. A group: the count (`0 calls exited 0, at least 2 expected`), then `refused` for the others.
4. `kept`, from the replayer's own log and the raw files. A journal call: its printed line stands whole in
   `logs/journal/<session>.jsonl`. `add`: a record with that id. `take`, `release`: a history entry with `to` `in_work`,
   `open` and the text in its note. `note`, `take_over`: an entry with the text in its note. Calls equal by (record, kind,
   text) need as many entries. Every loss is named.
5. The list is read as JSON from `forge/worklist.yaml`, a journal by splitting lines. The order rule of `read_order` is
   written out on purpose: it is the statement under test.

### 4.6 Shape

`replay_all(jobs_of, jobs) -> [(name, verdict, text)]` over a `ThreadPoolExecutor`; `jobs_of` lists (trace, off), so one
run mixes them; `verdict` is `ok`, `RED`, `not judged`. Also by name, for the tests: `template`, `landed`, `load_trace`, `trace_problems`,
`joint_problems`, `main(argv)`, `TRIES`. No function above complexity 20. Estimate, not measured: 380 to 450 nonblank lines.

Residuals, in the docstring: no `accept` step (the real one runs the task's DoD command and the secret gate, absent here);
a counterexample of TLC is written into a trace by hand; no third root or base; Windows not run.

## 5. The traces

| file | properties | `off` | the real tools | without the protection |
|---|---|---|---|---|
| `ids-nolock` | P1 | lock | two calls of one session at once issue two ids | red, step 2 |
| `notag` | P1 | tag | two clones issue two ids; joined, `journal.py open` prints no collision | red, step 3 |
| `hold-nolock` | P2 | lock | one of two takes passes, the other is refused and names the holder | red, step 1 |
| `nomark` (E4b) | P2, P4 | tools | the final merge refuses both ways, the list unchanged; exit 0 once both sides freed the record | red, step 7: exit 0 |
| `crisscross` (E7) | P2 | none | bases that do not disagree merge as before, the take-over's holder kept | no control |
| `adds-notes` | P3 | lock | at least two calls pass, and each that did left its record or entry | red, step 2; or step 1 with a `FileNotFoundError` traceback, when two unlocked saves meet on the one temporary file |
| `take-note` | P4 | none | a take and a note of two clones both survive | no control |
| `nosession` (E5) | P4 | tools | both take entries of one second survive the merge | red, step 4: 1 entry |
| `life-nolock` | P5 | lock | one of two prepares of one path passes, the other names the task | red, step 1 |
| `nowait` (E1) | P5 | tools | the task reads prepared: a third prepare is refused, the dispatch passes | red, step 3: exit 0 |

The steps, in short form: `do root session`, then the other keys as `key=value`; `exit=0` is left out here and WRITTEN in
the file (not inside a group). The calls of a group are indented. Example: `take a s1 text="take s1" as=ta` is
`{"do": "take", "root": "a", "session": "s1", "text": "take s1", "exit": 0, "as": "ta"}`.

`ids-nolock`, roots a:
```
1 together how=at_once ok=2
    prepare a s1 path=p as=t1
    prepare a s1 path=q as=t2
2 distinct of=["$t1.id", "$t2.id"]
3 open a lacks=["collision:"]
4 kept a from=["a"]
```
`notag`, roots a, b:
```
1 prepare a s1 path=p as=t1
2 prepare b s2 path=q as=t2
3 distinct of=["$t1.id", "$t2.id"]
4 merge a from=b bases=1
5 open a lacks=["collision:"]
6 kept a from=["a", "b"]
```
`hold-nolock`, roots a:
```
1 together how=at_once ok=1 as=won refused={"exit": 2, "says": ["is held in_work by $won.session"]}
    take a s1 text="take s1"
    take a s2 text="take s2"
2 record a holds={"state": "in_work", "by": "$won.session"}
3 kept a from=["a"]
```
`nomark`, roots a, b (if the accepted refusal of a marked base does not hold `<id> state`, take its words from the code):
```
1 take a s1 text="take s1" as=ta
2 release a s1 text="release s1"
3 take b s2 text="take s2" as=tb
4 release b s2 text="release s2"
5 merge a from=$tb.commit bases=1
6 merge b from=$ta.commit bases=1
7 merge a from=b bases=2 exit=1 says=["conflict:", "$rec.id state"]
8 merge b from=a bases=2 exit=1 says=["conflict:", "$rec.id state"]
9 take_over a s1 text="free in a"
10 release a s1 text="freed s1"
11 take_over b s2 text="free in b"
12 release b s2 text="freed s2"
13 merge a from=b bases=2
14 record a holds={"state": "open", "by": null}
15 kept a from=["a", "b"]
```
`crisscross`, roots a, b:
```
1 note a s1 text="note one" as=na
2 take b s2 text="take s2" as=tb
3 merge a from=$tb.commit bases=1
4 merge b from=$na.commit bases=1
5 take_over a s1 text="over to s1"
6 note b s2 text="note two"
7 merge a from=b bases=2
8 record a holds={"state": "in_work", "by": "s1"}
9 kept a from=["a", "b"]
```
`adds-notes`, roots a:
```
1 together how=at_once ok_min=2
    add a s1 text="record one"
    add a s2 text="record two"
    note a s3 text="note three"
    note a s4 text="note four"
2 kept a from=["a"]
```
`take-note`, roots a, b:
```
1 take a s1 text="take s1"
2 note b s2 text="note s2"
3 merge a from=b bases=1
4 record a holds={"state": "in_work", "by": "s1"}
5 kept a from=["a", "b"]
```
`nosession`, roots a, b (the takes carry NO text: with texts of their own the entries differ by value and the trace is green
on the unfixed tools too):
```
1 together how=same_second ok=2
    take a s1
    take b s2
2 release a s1 text="release s1"
3 merge a from=b bases=1
4 entries a match={"to": "in_work"} count=2
5 record a holds={"state": "in_work", "by": "s2"}
```
`life-nolock`, roots a:
```
1 together how=at_once ok=1 as=won refused={"exit": 1, "says": ["held: p by $won.id"]}
    prepare a s1 path=p
    prepare a s2 path=p
2 kept a from=["a"]
```
`nowait`, roots a (`zz` writes first, `aa` second: the file name order is the reverse of the write order):
```
1 prepare a zz path=p as=t
2 together how=same_second ok=2
    reject a zz task=$t.id text="launch failed"
    prepare a aa path=p task=$t.id
3 prepare a bb path=p exit=1 says=["held: p by $t.id"]
4 dispatch a aa task=$t.id
5 read_order a task=$t.id
6 kept a from=["a"]
```

### 5.1 Once, by hand, for the report

```
git worktree add --detach <scratch>/before-c <the parent of node C's first commit>
cd forge/models/writers/traces
python -B ../../../tools/replay.py --tree <scratch>/before-c nowait.json nosession.json nomark.json
python -B ../../../tools/replay.py nowait.json nosession.json nomark.json
python -B ../../../tools/replay.py --off lock ids-nolock.json adds-notes.json
git worktree remove <scratch>/before-c
```
Expected: exit 1 with three `RED` lines at steps 3, 4 and 7; exit 0; exit 1 with two `RED` lines, `ids-nolock` at step 2,
`adds-notes` at step 2 or, by that traceback, at step 1. All three
outputs go into the hand-back whole. A trace green on the old tools: stop and report.

## 6. The tests `forge/tests/test_writers_model.py`

One module fixture calls `replay.replay_all` once, 4 jobs, over all runs of T1, T2 and T4 (T4's three small traces are
written to `tmp_path_factory`); the tests read its results. Each table carries its `# expected from:` line. By forge/TESTING.md item 2 (review t-11137NVY F3,
the same class): T1, T2 and T4 are stories over trace files, T3 is a data joint whose faults are its positive controls,
T5 is the only table and calls a pure function; nothing else is parameterised over an I/O function. Strongest
first; write them top-down.

| row | test | cases | must hold |
|---|---|---|---|
| T1 | `test_traces` (parameter: the file) | the ten files | `ok`; the text is the assert message |
| T2 | `test_a_missing_protection_shows` | `hold-nolock` and `life-nolock` with `lock` off (one per held write), `notag` with `tag` off | `RED`, the text names the step of section 5's last column |
| T3 | `test_joint_file` | the file as it stands; then copies of the object with one fault each: a symbol renamed, a test renamed, an invariant row removed, an invariant invented, a control row removed, `controls` set to `[]`, a trace row removed | no problem; each fault: a problem that holds the changed name |
| T4 | `test_red_names_the_step` | a take expected 0 of a record another session holds; a note expected 2 that passes; two notes at once on a record a third session holds, `ok_min` 2 | `RED` at steps 2, 1, 2; the third holds `0 calls exited 0, at least 2 expected` |
| T5 | `test_trace_problems`, the one table, over the pure `replay.trace_problems` (listed in forge/TESTING.md by the Lead) | a good trace; unknown `do`; unknown key; missing `exit`; `$x.id` never stored; one session in two roots; `bases` 3 | none; each other row: a problem that holds the wrong word |
| T5b | `test_refused_trace_runs_nothing`, plain | a good file and a file that is not JSON | `main([good, bad])` is 2, the output holds the file's name, `replay.template` (replaced by a function that fails the test) is not called |
| T6 | `test_never_one_second_is_not_judged_and_leaves_nothing` | `nosession.json`, `replay.TRIES` 1, `replay.landed` always false, `tempfile.tempdir` = `tmp_path` | `main` is 2, the output holds `not judged`, `tmp_path` is empty |

Volume, estimate: 110 to 140 lines. A row that would pass the branch's code lines is reported as not written.

Time: at most 10 s for the file; the builder reports `--durations=0` and the seconds `replay.py` prints per trace. Estimate,
not measured: about 30 s of work, 7 to 9 s with 4 jobs on 4 free cores. Over 10 s, in this order, each with its number in
the report: (1) `life-nolock` with the lock off leaves T2 and is run by hand; (2) step 8 leaves `nomark.json`; (3) still
over: stop, hand back the times as a question. Never a lower `HOLD_S`.

## 7. The rows of `forge/mechanisms.json`

`ci:tlc` and `forge/tools/tlc.py` stand since the spike: replace the fields given here, the others stay. The two new rows
follow them. One line of the file per row.

`ci:tlc`:
- protects: `the parallel-writers protocol (forge/COORDINATOR.md, Parallel writers) keeps five properties in every interleaving of a bounded model, not only in those a test happens to run: unique ids, one holder of a record, no lost write, a merge that keeps both sides, the life of a task (record L-677NVY).`
- origin: `the seven id collisions python -B forge/tools/journal.py open prints (t-9284 to t-9289 and t-9298), and three defects the plan's critic reproduced on the real tools: measure/runs/20261226-writers-protocol/README.md.`
- cost: `one CI job of its own on an ubuntu runner, no setup step, one download of the pinned jar (2,274,532 bytes); <SLOT: number of runs> runs, <SLOT: distinct states> distinct states in the largest, the job <SLOT: seconds> s (node A's report, Actions run <SLOT: id>).`
- detector: `the control runs of forge/models/writers/runs.json: in each one protection is off and TLC must violate the named invariant, and the main runs must show every listed action fired, so a checker or a model that finds nothing is red in this same job. A model that no longer describes the code: forge/tests/test_writers_model.py (names and replayed traces). None for a changed behaviour of a tool that keeps its names and passes every trace.`

`forge/tools/tlc.py`:
- protects: `a TLC run uses the pinned release of tla2tools.jar and nothing else (its SHA-256 is checked before java starts); every main run ends clean with its listed actions fired, and every control ends in the violation of the one invariant its row names.`
- cost: `<SLOT: count> nonblank lines (read: grep -c . forge/tools/tlc.py); one java process per row of runs.json, <SLOT: seconds> s for the whole command (node A's report).`
- detector: `forge/tests/test_tlc.py in the CI tests job; a hash mismatch, a failed download, a missing java or a malformed list is exit 2, a run that ends otherwise is exit 1: both are a red tlc job.`

`forge/tools/replay.py` (new):
- protects: `a claim of the writers model is checked against the real dispatch.py, journal.py, worklist.py and git, and a counterexample of TLC can be replayed on them by one command, judged from exit codes and raw files (record L-677NVY).`
- origin: `review t-11119NVY: its E1 is invisible when read through journal.py::states, and its finding 12 names three concurrent tests that pass with the lock gone.`
- cost: `<SLOT: count> nonblank lines; <SLOT: seconds> s of the CI tests job for the traces of forge/tests/test_writers_model.py, each in temporary clones.`
- pays: `CI time; whoever renames a wrapped function (journal.py::judge, ::append_bytes, ::take_lock, ::tag_of, worklist.py::now_ts, ::save) or changes an exit code of the three tools.`
- detector: `forge/tests/test_writers_model.py::test_a_missing_protection_shows replays traces with the lock or the tag taken out and demands red, so a replayer that sees nothing is red.`
- skip: `the CI tests job replays every trace of the folder; by hand on a red tlc job, on discipline: no code asks for it, no detector.`

`forge/models/writers/joint.json` (new):
- protects: `every action, invariant and control of the writers model names the code it abstracts and the test that drives it, so a renamed or removed function, test, invariant or trace is seen.`
- origin: `none -- prediction: a proof about a model alone says nothing about the code (record L-677NVY).`
- cost: `<SLOT: count> lines of data, read by one test and by replay.py --joint.`
- pays: `whoever renames a function of the protocol or changes the model edits its row; dispatch.py context lists the file as a reader of the three tools.`
- detector: `forge/tests/test_writers_model.py::test_joint_file in the CI tests job; none for a row whose names exist and whose meaning is wrong: the code critic reads it.`
- skip: `the CI tests job runs the test on every pull request and every push to main.`

`forge/tools/size_ratchet.py`: add `"forge/models/*/joint.json"` as the last member of `MECH` (`::glob` wants equal slash
counts, so the pattern has the file's depth). The commit carries the axis lines the builder's duties ask for.

## 8. Edges, invariants, readers

| edge | what happens |
|---|---|
| a trace with an unknown action or field | refused at load, exit 2, nothing built (T5) |
| two calls at once, the lock present | the first writes after 1 s, the second reads that write (T1) |
| two calls at once, the lock gone | both read, both write; the count or `kept` is red every time (T2) |
| a call that should be refused exits 0, or the reverse | red, the step named (T4) |
| every call of a group refused, `ok_min` given | red (T4) |
| the calls do not land in one second | new clones, 5 tries, then not judged, exit 2 (T6) |
| a tool call hangs | killed at 60 s, not judged |
| a wrapped name renamed in a tool | child exit 70, not judged, the name printed; T1 is red |
| a name in the joint file that does not exist | `joint_problems` names it (T3) |
| an invariant with no control | `none -- <reason>`; an empty list is a problem (T3) |
| a control with a test in a trace's place | its row holds `test` (`ours`) |
| the clones | removed after the run, on an exception too; never inside a repository (T6) |
| run from a git hook (`GIT_DIR` set) | every `GIT_*` is dropped |
| more test lines than code lines on the branch | reported as not written |

Invariants: I1 the replayer never judges through a reader of the tools. I2 the tools driven are those of `--tree`, in the
calls and in the merge driver alike. I3 nothing is green that was not driven (landing, base count, group count, wrapped
names). I4 this repository's stores, git state and configuration are not touched. I5 no second list: the merge
configuration comes from `words.driver_keys()`, the runs from `runs.json`.

otherwise:

| choice | a case it does not name |
|---|---|
| `do`, `how`, `off` | refused with the word and the known words, exit 2 |
| a tool's or git's exit code | any other than the expected: red with the code and the output's tail |
| an invariant of a `.cfg` with no row | a problem of the joint file; a row with a reason closes it |
| an action section 2.2 does not name | a row by reading the module, said in the hand-back |
| tools older than `driver_keys` | the one key of `driver_want`, as those tools set it |

Who else reads the touched files (Grep over `dispatch.py::READER_ROOTS`):

| file | readers | answer |
|---|---|---|
| `forge/mechanisms.json` | 54 by `dispatch.py context` (the plan's section 7); in code `size_ratchet.py`, `test_budgets.py` | unchanged: ids and field names stay, two rows are added in the same form |
| `size_ratchet.py::MECH` | `size_ratchet.py::items`, `dispatch.py::mechanism_paths`; tests `test_dispatch_paths.py`, `test_token_tools.py` | unchanged: a tuple gains a member; those tests pin other paths; the budget row `mechanisms` has no ceiling |
| `joint.json`, `traces/`, `replay.py`, `test_writers_model.py` | 0 for `joint\.json`, `replay\.py`, `forge/models`, the spike's rows of `mechanisms.json` aside (control: the same Grep finds `mechanisms.json` in `size_ratchet.py`, `builder.md`) | new; `dispatch.py context` will list the joint file for the owners of the three tools |

Blind spots: a path built at run time: `tlc.py` joins `forge`, `models`, `writers` and reads `runs.json` only; a pinned
value: none changes; a glob that would take the new files: `forge/*.json` does not (depth), `refs.py` does not scan
`forge/models`; a stale base: the builder starts from the head that holds A and C.

DoD of the builder:
- `python -B -m pytest forge/tests/test_writers_model.py -q -p no:cacheprovider --durations=0`: green, at most 10 s;
- `python -B forge/tools/replay.py`, and with `--joint`: exit 0; section 5.1 with its outputs;
- after the commit `size_ratchet.py`, `refs.py check`, `lint_ratchet.py`, `clone_ratchet.py` green; `crap_ratchet.py --local
  --list`: no function above 20;
- `git status --porcelain` empty after the runs; no `<SLOT` left in the owned files;
- one comparison in the report: for each control with a trace, TLC's counterexample and the trace tell one scenario, or
  the difference is said.

## 9. Forks

- **F1, ruled** (seams S4): "the same second" is judged by when each call REACHED its stamp (the wrapped
  `journal.py::judge` and `worklist.py::now_ts`), never by two equal stamps: with `fix-stamp` in, the second line of
  `nowait` is stamped one second later by design.
- **F2, ruled** (seams S4): `size_ratchet.py::MECH` gains one pattern, so the joint file's mechanism row is demanded.

Contradictions met, for the Lead:
- The plan (section 3, before its new-tests table) gives every take its own text; trace E5 needs two takes with none, or it
  is green on unfixed tools. The draft follows the experiment (`e3.py`).
- Of the brief's four mechanism rows two already stand and are rewritten.
- The plan wants one trace per control; its table has one row for the lost entry and the lost record: one trace serves both.
- `size_ratchet.py`, the DoD's check of this draft's size, has no ceiling for specs: check by `wc -c`.

## 10. Small choices closed

Every tool call goes through the child, held or not; a commit after each writing step, with no step kind for it; the pause
ends when two calls have arrived, not all; `joint_problems` lives in the tool, so a model editor runs one command; three
runs with a protection off in CI, the other two by hand; a refused merge compares parsed records, not bytes.

## 11. Trail

Read whole: every file of the brief's `given`, except, in part: `journal.py`, `dispatch.py`, `test_worklist.py` (the merge
tests), `test_token_tools.py` (names only), `mechanisms.json` (last 14 rows), review t-11119NVY (findings 1 to 20). Beyond
it: `worklist.py` whole, `size_ratchet.py`, `e4fix.py`, `r2/stamp.py`, `runs.json`, `budgets.json`, `conftest.py`,
`words.py` (driver constants), `refs.py` and `refs.json` (heads).

Load-bearing, read in the code: `judge` is called once in `journal.py::write`, after the lock and before the stamp, on both
roads; a `prepare` calls `append_bytes` once, `set` and `add` call `save` once, by module name, so a wrapper holds; all
three tools lock through `journal.take_lock`; a clash exits 1, a refused `set` 2. Every test named in 2.1 exists.

Not measured (no shell), estimates: the size of `replay.py` (`grep -c .`); the test file's time (`--durations=0`); landing
in one second on the CI runner (the run's verdicts). No trace was replayed: outcomes come from `out.txt` and the code.

## 12. Amended after the code reviews t-11141NVY, t-11142NVY, t-11143NVY and t-11144NVY (all blockers, cause: this spec)

The four reviews' fix blocks are the text of these rules; where a section above says otherwise, this section holds.

The Architect's judgment after the second reject (the task was judged before any further round): the builder
followed the text both times. The cause is section 4.5, which let `kept` name a write by its text. The tools name
a write otherwise: a history entry is its session, its state and its whole note. The first review's block narrowed
the texts at load and left that identity; the rule below replaces it, and the load check stays as a second guard.
After the third reject the task was judged again: the second rule said when an entry fits a write, and not that one
entry is one write. With that added the check is a matching of writes to places, and it is exact here: the places
that fit the writes of one session on one record are nested or disjoint sets (a take's and a release's lie apart and
both inside a note's with the same text; a take-over's are the entries that begin with its words), and for such sets
the count over each write's own set is the whole condition for giving every write a place of its own. The count
proves that nothing is lost only because every place names the session that made it, and a session writes in one
root; so the place of an add is judged by its session too (review t-11144NVY, J1; that review compared the count
with a real matching search on 1,299,480 cases and found no difference).

- **A step that would be green whatever the tools did is refused at load** (3.3, F3): `distinct` with fewer than two
  texts, `record` with empty `holds`, `entries` with an empty `match`, `together` with `ok_min` below 1, a `merge` with
  `exit` 1 and no `says` (a crash of the driver must not pass for a refusal). A traceback in a merge's output is red
  whatever its `says` (G2: git prints `CONFLICT` for a crashed driver too).
- **`kept` and the texts** (4.5, F2): `kept` finds a write by its text, so a trace with a `kept` step is refused at load
  when the text of a take, release, note or take-over is empty or stands inside another write's text.
- **The identity of a write** (4.5, G1, H1): at run time an entry fits a take, release or note when it holds its
  session, exactly its text and, for a take or release, its state; a take-over, when it holds its session and begins
  `take-over: <text> (`; an entry with a `field` key is the tool's own and fits none. A record fits an add when it
  holds its id, its text and the tool's own entry `number by <session>` (J1: two sessions can meet in one id). One entry, record or journal line is one write: writes that fit only the same places need
  as many places, else `kept` is red and names them all. A session is written out, never a reference (H2). On tools
  whose entries carry no session (before the fixes, 9721dfb3) `kept` is red for every such write (H3). Not seen, and
  left so knowingly: a merge that drops one of two entries of one session that fit the same write (the same text, or
  take-overs whose words begin alike) and doubles the other
  (two faults that cancel in one merge; closing it means comparing with the writer's own root, three more checks no
  real tool state can test).
- **Red at run time** (4.5, F3): a `merge` of a commit the root holds already; a `kept` over roots where no call wrote.
- **A protection taken out** (5, 6 row T2, F1): with the lock off two unlocked saves can meet on the one temporary file
  in ANY held write, not in `adds-notes` alone; the replay is red either way, as `step N (...)` or as `step N.M (...): a
  traceback`. T2 accepts both forms of its step.
- **Checks the tests hold** (6 row T4, F4): seven more small traces in the red table (a record that differs, a missing
  entry, a forbidden word, an absent word, one base where two are asked, a note never merged, no line to read), one
  line for `landed`, and the run's own `TMPDIR`; after the second review (G3) also: two sessions with one text, a text
  by reference, a merge of a commit held already, a `kept` with nothing to keep, the four idle steps, and `controls`
  of a wrong type; after the third (t-11143NVY): a take that hides a note, a tool's own entry that hides a note, two
  adds of one id and one text, and a session by reference. Two checks stay with no test, named in the reviews: the traceback check (no real tool state gives a
  crash; review t-11142NVY drove a crashing driver by hand) and "a refused merge changed the list".
- **The joint file** (2.2, 2.3, F5, F6): an invariant row's `controls` of a wrong type is a problem, not a traceback;
  `PrepareAgain` also names `dispatch.py::clash_of`; `MergeRefused` also names `worklist.py::merge_appended` and
  `::merge_records`; `UniqueIds` drops `test_worklist.py::test_add_issues_tagged_id_and_needs_a_session` (list ids, not
  task ids).
- **Size** (4.6): the estimate of 380 to 450 nonblank lines was wrong; the review audited the 801 and found nothing dead
  or doubled.
