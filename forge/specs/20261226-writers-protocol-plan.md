# Plan: a TLA+ model of the parallel-writers protocol, checked by TLC on CI and tied to the code by tests

Record L-677NVY (built by the Architect's record 680YTF and the owner's word 846YTF of 26.12.2026: build it now; both
stand on the owner's computer, not on origin yet). The idea's source: `githubnext/pdd-kit` models a protocol between
several actors in TLA+ and ties the model to the implementation by tests, because a proof about a model alone proves
nothing about the code. Why here: the protocol of forge/COORDINATOR.md, Parallel writers, is the one place of the
forge where several sessions write at once, and a race in it is out of reach of example tests.

Third version. The first (commit a0215fa5) was stopped by its critic: review
`forge/specs/reviews/t-11119NVY-writers-protocol-plan.md`, verdict blocker, 20 findings; the rewrite (commit
581d733e) by the repeat pass: review `forge/specs/reviews/t-11120NVY-writers-protocol-plan-r2.md`, verdict blocker,
13 findings, each local, the architecture kept. This text applies all 33; section 8 says where each went. Carriers: the measurement, the spike, the critic's experiments
and the premises of the fixes, `measure/runs/20261226-writers-protocol/README.md` (below: the README; `E<n>` is an
experiment of its folder `experiments/`); the map of the protocol in the code,
`forge/specs/recon/20261226-writers-protocol-scout-code.md`; the forks taken,
`forge/specs/20261226-writers-protocol-decisions.md`.

## 1. What the measurement, the spike and the critic's experiments decide

- 25 recorded cases of the class, 15 in the protocol itself: 7 about the issue of an id across clones, 1 shared
  queue order number, 5 about a merge of a store (none a value the driver lost; 0 of 695 merges in the earlier
  measurement), 1 lost hook line from a linked worktree, 1 rightful refusal of a held record; no record held by two
  sessions, 10 rightful take-overs.
- The spike: TLC 2.19 (release v1.7.4, pinned by SHA-256) runs on the `ubuntu-latest` runner with no setup step; the
  `tlc` job took 17 s and 13 s (runs 52016198546, 52017823445), its command 6.4 s.
- The critic's experiments on the real tools found three defects no carrier records yet (the README's last
  section): lines of two sessions in one second are read in file-name order (E1); two history entries equal by value
  merge into one (E5, E8); a merge with two merge bases gives a released record back to a holder (E4b). 5 % of the
  repository's merges have two or more bases. So the model is no longer "as small as a property can be": it carries
  time to the second, a session with two processes, and merges of a commit that lags.
- The three defects lie in `journal.py` and `worklist.py`: they are fixed in this round (section 5), and each fix has
  a control in the model that switches it off.

## 2. The model

Two modules in one folder, run by one runner in one CI job: `Journal` (ids and the life of a task) and `Worklist`
(one record's hold, its history, the merge). They share no variable: the journal and the work list have different
locks and different files, and one module of both would multiply their states for no property that reads both. The
spike's `IdIssue` module is replaced by `Journal`.

A root is one checkout with its linked worktrees, or one clone. A process is one running tool call; a session has
one or two processes (the rules tell a session to send independent calls in one message). An action under its lock
is one atomic step; with the lock switched off the same action is two steps, read then write, so TLC can interleave
them.

### 2.1 Module `Journal`

| state | stands for | code |
|---|---|---|
| `lines[r]`: the lines of root r, each with its session, its number in the session's file, its second, its task id, its event, its path | `logs/journal/<session>.jsonl`, appended | `journal.py::write`, `::append_bytes` |
| `clock`: the second, the same in every root; an action `Tick` moves it | the whole-second `ts` a line is stamped with | `journal.py::write` |
| `lock[r]`, and per process its step and what it read | `logs/journal/.lock` | `journal.py::take_lock`, `dispatch.py::new` |
| history variables, read by no action: `issued` (every issue event: id, process), `wrote` (every line written at exit 0, with its root and its place in the root's write order), `broken` (the names of rules broken at a write) | | |

The tools read a root's lines sorted by (second, session, number): `journal.py::load`. The state of a task is the
replay of `journal.py::states` over that order: a prepare makes it prepared unless it is live; a dispatch makes it
open; an accept or reject closes it.

| action | code | in the model |
|---|---|---|
| Prepare (a new task) | `dispatch.py::new`, `::prepared`, `journal.py::issue`, `dispatch.py::clash_of` | under the lock: the id is 1 + the highest number of the root's lines, with the session's tag; refused, writing nothing, when a live task of the root's lines holds its path |
| PrepareAgain (a task of the root's lines) | `journal.py::vet_launch` | refused when the lines hold an accept of the id; else as Prepare with the id kept |
| Dispatch | `journal.py::judge`, `::vet_launch` | only on an id the lines read prepared or open, with no accept |
| Reject, Accept | `journal.py::judge` | always written on an id of the root's lines, a late one too |
| the stamp | `journal.py::write` | a line gets the clock's second; with the fix of section 5 on, a write waits for `Tick` while another session's line of the same task in the root holds that second |
| Merge(a, b) | git, one file per session | `lines[a]` becomes its union with `lines[b]` |

Simplifications, each named: a task holds one path, that of its newest prepare (the tools keep the newest list per
role since the last close, `dispatch.py::collect`); `return` and the state `pending` are folded into `open`; the
issue of a record id (`worklist.py::cmd_add` under the list lock, `words.py::add` under the journal lock) is the same
rule `journal.py::next_id` over another store and is checked once, on task ids; a merge takes b's lines as they are
now (a lagging merge is a subset of a later one, and every guard only reads).

### 2.2 Module `Worklist`

| state | stands for | code |
|---|---|---|
| `rec[r]`: the record in root r: its state (`open`, `in_work`), its hold (holder and the second of the take), its history entries | `forge/worklist.yaml`, written whole through a temporary file and a rename | `worklist.py::save`, `::in_work_fields`, `::hist` |
| `ids[r]`: the record ids of root r | the list's records | `worklist.py::cmd_add`, `::new_record` |
| `clock`, `lock[r]`, per process its step and what it read | the entry's `date` (seconds); the list's lock file in the temporary folder, keyed by the root's path | `worklist.py::now_ts`, `::lock_path`, `::locked` |
| `commit`: every commit a root made: its record, its ids, its ancestors; `head[r]` | git history; every write is committed at once | |
| history variables: `seen[r]` (every entry and record id written at exit 0 in r or in a commit r merged, each write its own event), `ended[r]` (every hold r has seen ended), `broken` | | |

| action | code | in the model |
|---|---|---|
| Take, Release, Note | `worklist.py::cmd_set`, `::hold_refused`, `::set_state` | under the lock, check and write in one hold: a take sets the hold and an entry; a write to a record another session holds is refused; with the fix of section 5 on, an entry carries its session |
| TakeOver | `worklist.py::take_over` | only on a record another session holds: the hold changes, the entry names both sessions |
| Add | `worklist.py::cmd_add` | a new id with the session's tag |
| Merge(a, c), c any commit of the other root | `worklist.py::merge_records`, `::merge_record`, `::merge_group`, `::merge_appended`, `::pick` | the bases are the newest common ancestors of `head[a]` and c. One base: three-way by `pick`: a side's change wins over an unchanged side; the state group (state and hold) changed differently on both sides refuses; history: ours, then theirs' entries ours lacks by value and count; ids: the union. Two bases: they are merged first (git's inner merge), their own base found by the same rule, so the inner merge may nest, and the result is the base. A refused merge changes nothing |
| the inner merge | git's call of the driver for two bases | today: a state group both bases changed differently leaves the first base's value; with the fix of section 5 on: a value equal to no side's, so the final merge refuses unless both sides agree |

Simplifications, each named: a session starts at most one hold (a take or a take-over) of the record in one second: a
release and a second take inside one second make a hold equal to the ended one (holder and second), which the merge
reads as unchanged; that is outside the model (section 4). History stands for `repeats` too: the same
`worklist.py::merge_appended` merges both, and the one measured loss of a field (the `repeats` of L-395JGZ under
`-X ours`) is the control `ours`. The model's entries always carry a session when the fix is on.

Bounds (the builder tunes them inside the time budget of section 7 and reports them): `Journal`: three sessions, two
in one root and one in a second root, one of them with two processes; two paths; four clock values; two or three
writes per process. `Worklist`: two roots, one session in each for the merge runs, two processes in one root for the
lock runs; at most three writes per session and three merges per root, which reaches two bases and never three.

### 2.3 Assumptions, each `discipline` unless a guard is named

- A1, tags are distinct. `journal.py::tag_of` takes 3 letters of a hash: 17,576 tags. The 48 sessions of
  `logs/journal` have 48 tags; the chance of a shared tag among 48 sessions is 6 %, among 100 sessions 25 %. A shared
  tag alone breaks nothing: the two sessions must also issue one number in two roots that do not hold each other's
  lines.
- A2, a session in a linked worktree writes through the main root: its own root is refused before any lock
  (`journal.py::main_root`, `worklist.py::locked`, `words.py::add`; tests
  `test_worklist.py::test_linked_worktree_root_refused`, `test_words.py::test_linked_worktree_refused`,
  `test_token_tools.py::test_journal_worktree_root_and_collision`).
- A3, a session stays in one root, and a root never loses its lines. One session in two clones issues one id twice
  (E3b); so does a checkout whose branch moves to one that lacks the session's lines (E2), and the later merge stops
  on a conflict in the session's own file. Guards that exist: the start print lists a switch of the branch among the main checkout's refusals;
  `journal.py open` prints a collision. No new guard is built.
- A4, the clocks of two clones agree to the second, a root's own clock is not set back, and two clones do not write
  lines of one task at once. Across
  clones the reading order is second, then file name, and no true order exists.

## 3. The properties, their controls and their tests on the real tools

A property is one or two invariants TLC checks in every reachable state of the module's main run (every protection
on; exit 0). A control is a run with one protection switched off in which TLC MUST violate the named invariant (exit
12 and the invariant's name in TLC's output); the runner is red when TLC finds nothing, or finds another one. A control's configuration lists only the invariant it
must violate, because one switch can break several (with the list lock off one overwrite ends a hold and drops its
entry); `HoldRule` judges a merge against the base in use. The main
runs prove what they reach: the runner is red unless TLC's coverage of a main run shows that each action of section 2
fired, among them a merge with two bases, a refused merge and a take-over.

| property | module: invariant | statement | controls (the invariant TLC must violate) |
|---|---|---|---|
| P1 UniqueIds | `Journal`: `UniqueIds` | no two issue events, in any roots and processes, carry one id (under A1, A3) | `notag`: ids with no tag, two roots issue one id (the seven recorded collisions); `ids-nolock`: the tag kept, no lock, two processes of one session (E6: 9 of 10 rounds) |
| P2 OneHolder | `Worklist`: `HoldRule` (`broken` is empty) and `NoReturnedHold` | a hold in force is ended only by its holder's own state change, by a take-over, or by a merge whose base holds it and whose other side ended it; two sides that changed the state group differently refuse; and no root's record is held by a hold that root has seen ended | `hold-nolock`: the second take overwrites the first -> `HoldRule`; `ours`: the merge rule "ours wins when both changed" (the `-X ours` merge of retro 339087cb) -> `HoldRule`; `nomark`: the inner merge as it is today (E4b) -> `NoReturnedHold` |
| P3 NoLostWrite | `Journal`: `LineKept`; `Worklist`: `EntryKept`, `RecordKept` | every journal line, record and history entry written by a call that exited 0 is in that root's files after any later step; an entry as many times as calls wrote it | `entry-nolock`: one process's whole-file write drops another's entry -> `EntryKept`; `add-nolock`: the same for a record -> `RecordKept`. `LineKept` has no control (the joint file holds `controls: none` with this reason): an append to the session's own file cannot be switched off, and the one way to lose a line, a branch that moves, is assumption A3; the real guard is the OS append (test `test_token_tools.py::test_journal_concurrent_writers`) |
| P4 MergeKeeps | `Worklist`: `EntryKept`, `RecordKept` over a merge | a merge at exit 0 holds every record of both sides, every history entry either side's calls wrote (two calls that wrote entries equal by value wrote two), and for a state group changed on one side that side's value; when both sides changed it differently the merge refuses and the list is unchanged | `nosession`: entries with no session, two roots write in one second (E5) -> `EntryKept`; `ours` (above) |
| P5 TaskLife | `Journal`: `GuardAtWrite` (`broken` is empty) and `ReadIsWriteOrder` | when a prepare is written no other live task of the root's lines holds its path; when a dispatch is written the root's lines read the id prepared or open; when either is written they hold no accept of that id; and the tools read a root's own lines of one task in the order they were written | `life-nolock`: two prepares take one path (E6: 10 of 10) -> `GuardAtWrite`; `nowait`: the stamp as it is today (E1) -> `ReadIsWriteOrder` |

Why P5 is two invariants: the guard is judged on the lines as the tools read them at the write (that is what the lock
protects), and the reading is judged against the write order of the root's own lines of one task (that is what E1 breaks; the
state of a task, its last close and its held path are each computed from that task's lines). Lines
of another root have no write order in this root: A4.

A violation TLC finds in a main run is a suspected defect of the protocol. It is replayed against the real tools
first (section 6); when the tools show it, it is fixed in the same round if it lies in `journal.py`, `worklist.py` or
`dispatch.py`, else it becomes a work-list record; when the tools do not show it, the model is wrong and is
corrected, the case kept as a trace.

### Tests on the real tools

Existing tests that already drive a property, credited and not written again:

| property | existing test | what it drives |
|---|---|---|
| P1 | `test_token_tools.py::test_issue_tagged_two_clones_same_number_different_tags`, `test_worklist.py::test_add_issues_tagged_id_and_needs_a_session` | the tag in two clones; the tag of a record id |
| P2 | `test_worklist.py::test_take_and_take_over`, `::test_takeover_edges_saved_whole_or_refused`, `::test_merge3_both_sides_and_rules`, `::test_merge_driver_states` (its row 4 is "both sides changed the state" through the real driver) | the hold, the take-over, the refusal of the state group |
| P4 | `test_worklist.py::test_merge_driver_host` (both sides add a record), `::test_merge_landing_three` (both sides append history) | the union of records and of entries through the real driver |
| P5 | `test_dispatch_paths.py::test_held_owns`, `test_token_tools.py::test_prepare_then_dispatch_flow`, `::test_prepare_never_demotes_a_live_task_and_reject_frees_the_area` | the refusals of the guard, one process |

Not credited, because they do not drive the race: `test_token_tools.py::test_concurrent_new_issues_distinct_ids`
(eight sessions, so eight tags: green with the lock gone), `::test_journal_concurrent_writers` for the lock,
`test_worklist.py::test_merge_loss_detector` (it tests `check --base`, not the driver).

New tests, each a trace replayed by the replayer of section 6. Two calls "at once" are held at the write: the first
process to reach `worklist.py::save` or `journal.py::append_bytes` pauses there until the second arrives or a short
wait ends, so a missing lock shows every time and a present lock never fails. A row that needs "the same second"
starts the tools' clock at the beginning of a second and lets it run, so an unfixed tool writes both lines in that
second and a fixed one moves to the next; every take and note of a row has its own text.

| property | trace | the real tools must |
|---|---|---|
| P1 | two calls of one session run `dispatch.py new` at once in one root | issue two different ids |
| P1 | the `notag` control: two clones each issue, then the journals are joined | hold two different ids; `journal.py open` prints no collision |
| P2 | two sessions take one record at once in one root | exit 0 exactly once; the other call is refused and names the holder |
| P2, P4 | E4b: each clone takes and releases, merges the other's take commit, then the final merge | refuse the final merge (exit 1), the list unchanged; exit 0 once each side has freed the record |
| P2 | a criss-cross whose bases do not disagree (E7) | merge as before, the take-over's holder kept |
| P3 | several calls run `worklist.py add` and `set --note` at once in one root | exit 0 at least twice, and every call that exited 0 left its record or its entry |
| P4 | one side takes, the other notes, then they merge | keep the hold and the note |
| P4 | E5: two sessions take one record in two clones in one second, one releases, they merge | keep both take entries |
| P5 | two sessions run `dispatch.py new` on one path at once | prepare exactly one; the other is refused and names the task |
| P5 | E1: a reject and a second prepare of one task by two sessions in one second, then a third session's prepare on the path, then the dispatch | read the task prepared: the third prepare is refused, the dispatch passes |

## 4. Left outside the model, named

| outside | why |
|---|---|
| 10 measured neighbour rows: git's own locks (2), a "lock failure" of a CI run with no detail (1), the factory binary's journal lock (1), the `foreign_write` hook taking a scratch clone for the main checkout (3), an ours merge that reverted 27 code files (1), a commit that never left the owner's computer (1), a main checkout 17 commits behind (1) | other tools' zones: git, the factory, the hook, `landing.py` |
| the queue order number: two clones each add a record and both get one `number` (1 measured row) | a number is an order, not an identity: `worklist.py::give_number` reads the root's records only and a tag has no place in an order; `worklist.py check` warns of the pair and it is renumbered by hand |
| a push judged against a base the branch does not hold (3 measured rows) | a rightful refusal of `worklist.py check --base`; the model's merge always has its true bases |
| a dirty store file that blocks a merge (1 measured row) | git's own refusal; the model commits every write at once |
| a git merge takes no lock of the tools: one that lands between a tool's read and its write of the list (one tool call, a fraction of a second) | git cannot take the list lock. In a shared tree only its holder merges (CLAUDE.md, Worker duties); a record that drops out this way is what `worklist.py check --base` refuses at a push (estimate, not verified: no run of this race). The journal is safe by A3: a merge never rewrites a session's own file |
| owns and the life of one task across clones: two clones each prepare a task on one path, or one closes a task the other dispatches (E4) | judged at the write, in one root; nothing sees it before the journals meet. The coordinator hands clones disjoint paths |
| during a stopped merge the other clone's journal files stand in the tree, and `dispatch.py new` is judged against them; after `--abort` they are gone (E5's second half) | the model's refused merge changes nothing at all; the real one keeps the list unchanged, which is what P4 states |
| `worklist.py repeat`, the owner's road `owner-set`, and the renumbering of a neighbour by `set_number` write a record another session holds (E9) | they change no state group and are written under the list lock; the hold guards `set`. Not judged here whether each is meant |
| a release and a second take of one record by one session inside one second | the new hold equals the ended one (holder and second), so a merge reads the record as unchanged; one session, two tool calls in one second |
| equal entries from calls with no session: two clones write `set --note` with one text in one second and the merge keeps one (`experiments/r2/nosess.py`: 1 of 2); the same for the owner's road when no session is set | `fix-entry` keys an entry by its session; a call with none has nothing to tell its entry by |
| the new config keys set while the tree holds the tools of an older branch | the inner call ends `driver fault` and git takes the first base, as today (`experiments/r2/inner.py`, `oldtools`) |
| time: the 10 s wait for a busy lock and its refusal; a clock that differs between clones or is set back (A4) | a refusal writes nothing; no liveness property is checked |
| a crash in the middle of a write; a process that dies holding a lock | the write is a rename of a whole temporary file and the OS frees the lock; no recorded case |
| a shared tag (A1); one session in two roots, a branch that moves (A3) | assumptions, section 2.3 |
| three or more roots; three or more merge bases (1 of the newest 400 merges) | the model stops at two bases; the fix of section 5 treats a nested inner merge the same way, and a test row with three bases is not written |
| inner-merge problems other than a group or scalar changed on both bases (a base entry gone, a clash, a file that does not parse) | they keep today's behaviour: git takes the first base's file. No recorded case |
| `forge/owner-words.yaml` | append-only; its ids come from the same `journal.py::next_id`; its merge is `words.py::merge3`, tested by `test_words.py::test_merge3_words`; a second store adds states and no new race |
| the seal, `reseal`, a hand edit of a store, a cherry-pick of a records commit, a rebase, Windows locks | written outside the tools, git history surgery, or not run here; `worklist.py check` and `landing.py` judge the first four |
| acceptance rules of a line (witness, `--by`, reject marks), header checks of `dispatch.py` | not about parallel writers |

## 5. The three fixes

Each changes what a write or a merge does, so each names its measured premise (the README's last table), the
direction of its error and its awkward inputs before any code.

| fix | where | rule after the fix | premise | error direction | awkward inputs |
|---|---|---|---|---|---|
| `fix-stamp` | `journal.py::write` (both roads: its own lock and the lock `dispatch.py new` holds) | no two lines of one task written in one root by different sessions share a second: under the lock, while another session's line of the same task carries the current second, the write waits for the next second (at most 1 s), then stamps; a line with no task never waits | 0 (task, second) pairs in 12,036 lines: no recorded write would have waited. Per task, because `journal.py::states`, `::scan`, `::last_close`, `::vet_launch` and the live set of `dispatch.py::collect` are each computed from one task's lines. A wait for any other session's line was measured and dropped: of 16 sessions writing at once 4 end `journal busy` and lose their line; per task 16 of 16 in 0.2 s (`experiments/r2/stamp.py`) | a wait of at most 1 s; when the second has not moved after it (a clock set back) the line is stamped as today; never a refusal | another file's line of the task in the future (a clone's clock): no wait, only an equal second waits (A4); an unparsable line; the session's own last line in this second (no wait: the number orders them); a line with no task; the accept road, which loads the journal before the lock |
| `fix-entry`, the entry's session | `worklist.py::hist` and its callers (`set_state`, the note road of `cmd_set`, `change_field`, `set_number`, `take_over`), and the `repeats` row of `cmd_repeat` | an entry or a `repeats` row written by a call that has a session carries it; a call with none writes today's form | 3,254 entries, 0 equal inside one record; 118 takes; keys today `date`, `from`, `to`, `note`, `field` | none for old entries: they keep their form and still merge by value; an old clone's entry and a new one never read equal, which keeps both | a call with no session (`set --note` and a release of a record nobody holds need none): today's form, the residual of section 4; two `owner-set` calls under one word in two clones (told apart by their sessions when they have one); readers of an entry's keys (the board, `memory.py`, `calibration.py`: the designer lists them with their command and count); one session writing two equal notes in one second in one root (two entries in one file: kept by count) |
| `fix-inner`, the inner merge | `worklist.py::driver`, `::merge3`, `::merge_group`, `::merge_record`; the git config written by `forge/hooks/session_start.py` and checked by `words.py::merge_block` | for two merge bases git calls an inner driver; where the bases changed a state group, another group or a scalar differently it writes a value equal to no side's (the mark), so the final merge takes a side only when both sides agree, and refuses otherwise. The inner driver returns its result before `merge3`'s post-checks (duplicate id, required field, `discovery_problem`, both sources, `base_problems`): they judge a store, and the inner result is only a base. In an inner merge a side that carries the mark gives the mark, whatever the base holds | 21 of the newest 400 merges have two or more bases; replayed by `git merge-tree` with today's driver and with the inner one they give the same tree, 21 of 21, so no past merge would have been refused (`experiments/r2/hist.py`); E4b before and after (`e4fix.py`); an owner's withdrawn value comes back today and with the first prototype, and is refused with the post-checks skipped (`experiments/r2/owner2.py`) | a refusal where today one side is picked silently. When the base carries the mark the refusal says: the two sides' merge bases disagree; bring this field to the same value on both sides (a hold: free the record on both), commit each, merge again | three bases and a nested inner merge (the mark is a side of the next inner merge); an owner field whose ancestor has an `owner_source`; `discovered_from`; the config: the inner driver's key is written first and `recursive` last (with `recursive` alone git falls back to its text merge and the final merge refuses on a conflict marker), and `driver_text` says `ok` only when all three values are right; a clone whose config lacks the new keys (the start hook sets them at every start; until then the merge behaves as today); the mark must never reach a real store: only git's virtual base holds it, and the check that refuses it looks for the mark in any field (today `worklist.py check` names a marked state, not a marked `title_ru`); `forge/owner-words.yaml` (append-only: nothing to mark, unchanged; not run through the inner driver); the tests' worlds that set the driver's config (`test_worklist.py`, `test_words.py`, `test_start_tools.py`, `test_landing_store.py`) |

Each fix has its tests in the tools' own test files (the awkward inputs as table rows), red on the tools before the
fix and green after: that is node C's witness. Node B replays the three traces of section 3 (E1, E5, E4b) against the
accepted tools and once against the commit before C, and shows both outputs.

## 6. How the model is tied to the code

1. The controls run in the same CI job as the main runs: they show that the checker and the model find each break
   they claim to exclude, and by which invariant.
2. A joint file beside the model names, for every action, the code symbols it abstracts (`path::symbol`); for every
   invariant its property, its controls and its tests on the real tools; for every trace its file and its test. One
   data-joint test (forge/TESTING.md, layer 2) reads it against the model's files, the run list and the code: every
   symbol exists, every test exists, every invariant of a configuration file has a row and every row an invariant,
   every control of the run list has a trace, or names the existing test that drives its break; an invariant with no
   control carries `controls: none` and the reason. A renamed or removed function, test or invariant turns it red, and the
   file is a reader `dispatch.py context` shows to a builder who touches those tools.
3. A replayer, `forge/tools/replay.py`: it takes a trace (a list of steps: root, session, action, arguments, the
   expected outcome; a pair of steps marked "at once"; a clock started at the beginning of a second) and drives the real `dispatch.py`,
   `journal.py`, `worklist.py` and git in temporary clones, then judges the outcome from its own log of the calls
   (exit codes, printed ids) and from the raw files (journal lines as written, the list's JSON), never through
   `journal.py::states` or another reader of the tools: read through them, E1 is invisible. It refuses a trace with
   an unknown action. It is tool code, not test code, for two reasons: when the `tlc` job goes red its counterexample
   is replayed by hand with this command; and the tests stay a table of traces inside the rule that test lines do
   not exceed code lines (forge/TESTING.md, item 5). The traces are data files beside the model: one per control
   (the real tools must NOT show the break; the control `ours` names `test_worklist.py::test_merge_driver_states`,
   whose row 4 drives it through the real driver, in a trace's place) and one per row of section 3's last table. The helpers `world`, `clone`,
   `on`, `stopped` of `test_worklist.py` stay where they are for that file's tests; the replayer builds its own
   clones (tool code imports no test code) and that overlap, about 15 lines, is accepted.

What no tie sees: a change of a tool's behaviour that keeps its names and passes every replayed trace. The mechanism
row says so.

## 7. The build

- Folder: the designer proposes it (the spike stands in `forge/models/writers/`).
- The runner `forge/tools/tlc.py`: the pinned jar, SHA-256 before java starts; per run the expected exit and, for a
  control, the invariant TLC must name; the coverage check of the main runs; exit 2 with a plain line, never a
  traceback, when the jar's hash differs, the download fails or java is absent (today a hash mismatch exits 1 and a
  failed download is a traceback).
- One CI row `tlc` in `forge/ci-jobs.json`, `"local": false`, a job of its own (it stands since the spike). Time
  budget: the whole job at most 120 s on the runner, each new test file at most 10 s; over it the bounds shrink and
  the report says by how much.
- Nodes, disjoint paths: (A) the two modules, their configurations, the run list, the runner and its test; (C) the
  three fixes with their tests in the tools' test files; (B) the joint file, the replayer, the traces, their tests,
  and every row of `forge/mechanisms.json` (the job, the runner, the replayer, the joint file: B is its one writer,
  with A's measured numbers). A and C run side by side; B starts after both are accepted, because its traces need
  A's names and C's behaviour; C needs no file of A or B. The seam is this plan's names: P1 to P5, the invariants, the controls, the actions.
- Readers of the touched files (`python -B forge/tools/dispatch.py context --all --owns forge/ci-jobs.json
  forge/mechanisms.json forge/tools/tlc.py forge/tests/test_ratchets.py`: 102, 54, 0, 29): the job row does not
  change, so its 102 readers and the 29 of the test file are `unchanged: the row stands since 8bfc5b80`; the
  mechanism rows' 54 readers read ids and field names, `unchanged: only texts of four rows change`. The readers of
  `journal.py`, `worklist.py`, `words.py` and `session_start.py` are listed with the changed names, each with its command and count: by a search
  per name in the designer's brief, and by `dispatch.py new --changes` at the builders' dispatch. Blind spots of that search: a path built at run time, a pinned
  value in a test, a clone on a stale base.
- Done when: the `tlc` job is green with every main run at exit 0 with its coverage and every control at exit 12
  with its invariant; the joint test, the fixes' tests and the replay tests are green in the `tests` job; a code
  critic has read the model, the runner, the fixes, the replayer and the tests; CI is green on the pull request.

## 8. Where the critic's findings went

| finding | where |
|---|---|
| 1, 14 (P5 over every state; what follows an accept) | P5 is judged at the write; section 2.1 states the real rules of `vet_launch` and `judge` |
| 2 (one second, two sessions) | the line's key in 2.1, `ReadIsWriteOrder`, control `nowait`, `fix-stamp`, trace E1 |
| 3, 5 (P3's holder; history variables) | P3 has no holder; `issued`, `wrote`, `seen`, `ended`, `broken` in section 2 |
| 4, 6 (controls that do not break their property) | every control names the invariant it must violate; the runner checks the name |
| 7 (equal entries) | `EntryKept`, control `nosession`, `fix-entry`, trace E5 |
| 8 (criss-cross) | Merge takes any commit of the other root, with one or two bases; `NoReturnedHold`, control `nomark`, `fix-inner`, traces E4b and E7 |
| 9 (one session, two processes) | processes in section 2; control `ids-nolock`; the first new trace of P1 |
| 10 (a session in two roots, a branch that moves) | assumption A3 |
| 11 (rows missing from model and table) | section 1 counts 7 and 1; section 4 names each row and the ten neighbours |
| 12, (d) (tests that pass with the lock gone) | both writers are held at the write; the P3 row requires successes |
| 13 (which invariant; coverage) | section 3, first paragraph; section 7, the runner |
| 15, 16, 17 | section 4 (the three writes past a hold; the stopped merge); section 2.1 (one path per task) |
| 18, 19, 20 | section 7: one writer of the mechanism rows and the order of the nodes; the readers' lines; the runner's exits |
| (e), Q6 | section 3, the credited and the not credited tests; section 6, the helpers |

The repeat pass (review t-11120NVY, its F1 to F13):

| finding | where |
|---|---|
| F1, F7, F12 (`fix-inner`: the post-checks, the door, the config) | section 5, row `fix-inner`; section 4, the older tools |
| F2, F3 (`fix-stamp` refuses in a burst; a pinned second) | the wait is per task: sections 2.1, 3 (P5), 5; the rows' clock runs: sections 3, 6 |
| F4 (a retake in one second) | section 2.2, simplifications; section 4 |
| F5 (equal entries still reachable) | `fix-entry` covers every writer of an entry and of a `repeats` row; calls with no session are named in section 4 |
| F6 (C's witness) | section 5, last paragraph |
| F8 (nested inner merge) | section 2.2, the Merge row |
| F9, F10, F11 (controls) | section 3, first paragraph and P3's row; section 6, items 2 and 3 |
| F13 (a clock set back; the `repeats` row) | A4; section 2.2, simplifications |

## 9. Risks

- State explosion in `Worklist`: commits with ancestors and two bases. The builder measures each run's states and
  time, keeps them in the run list, and shrinks the bounds before the budget of section 7 is passed; a bound that
  can no longer reach two bases is reported as a failure of the node, not shrunk past.
- A model that says what the author believes, not what the code does: the controls, the coverage check and the
  replayed traces are the guard; the joint file's honesty is the critic's to read.
- TLC's counterexample may differ between runs with several workers: the committed traces are written from this
  plan's scenarios and compared once with TLC's output, by the builder, in the report.
- `fix-inner` changes the stores' merge driver, a core: its code is read by the code critic whatever its tests show.
