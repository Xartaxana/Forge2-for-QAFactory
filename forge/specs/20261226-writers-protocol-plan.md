# Plan: one TLA+ model of the parallel-writers protocol, checked by TLC on CI and tied to the code by tests

Record L-677NVY (built by the Architect's record 680YTF and the owner's word 846YTF of 26.12.2026: build it now; both
stand on the owner's computer, not on origin yet). The idea's source: `githubnext/pdd-kit` models a protocol between
several actors in TLA+ and ties the model to the implementation by tests, because a proof about a model alone proves
nothing about the code. Why here: the protocol of forge/COORDINATOR.md, Parallel writers, is the one place of the
forge where several sessions write at once, and a race in it is out of reach of example tests.

Carriers this plan rests on: the measurement and the spike, `measure/runs/20261226-writers-protocol/README.md`; the
map of the protocol in the code, `forge/specs/recon/20261226-writers-protocol-scout-code.md` (symbols and quoted
fragments; the coordinator's second pass read the lock, the take and the merge functions); the forks taken,
`forge/specs/20261226-writers-protocol-decisions.md`.

## 1. What the measurement and the spike decide

- 25 recorded cases of the class, 15 in the protocol itself: 8 about the issue of an id across clones, 5 about a
  merge of a store (none a value the driver lost; 0 of 695 merges in the earlier measurement), 1 lost hook line from a
  linked worktree, 1 rightful refusal of a held record; no record held by two sessions, 10 rightful take-overs.
- So the model is small and its first property is the id issue; the merge is the second; one holder and no lost write
  enter with no recorded defect, as small as a property can be.
- The spike: TLC 2.19 (release v1.7.4, pinned by SHA-256) runs on the `ubuntu-latest` runner with no setup step; the
  `tlc` job took 17 s (run 52016198546), its command 6.4 s; the untagged model reproduces the recorded collision.

## 2. The model

One module, `Writers`, with one small module beside it that binds the constants; several configuration files, each
switching on the actions and the invariants one property needs. The spike's `IdIssue` module is replaced by it.

State, per journal root (a root is one checkout with its linked worktrees, or one clone):

| variable | stands for | code |
|---|---|---|
| journal lines of the root: session, event (`prepare`, `dispatch`, `reject`, `accept`), task id, owns | `logs/journal/<session>.jsonl`, one file per session, appended | `journal.py::write`, `::append_bytes` |
| the work list of the root: per record its state (`open`, `in_work`, `done`), its holder, its history entries | `forge/worklist.yaml`, written whole through a temporary file and a rename | `worklist.py::save`, `::in_work_fields` |
| the journal lock and the list lock of the root | `logs/journal/.lock`; the list's lock file in the temporary folder, keyed by the root's path | `journal.py::take_lock`, `worklist.py::lock_path` |
| the common base of the two roots' work lists | the merge base git hands the driver | `worklist.py::driver`, `::merge3` |

Actions (each names the code it abstracts; an action under its lock is one atomic step, and the same action with the
lock switched off is two steps, read then write, so that TLC can interleave them):

| action | code | what it does in the model |
|---|---|---|
| Prepare | `dispatch.py::new`, `::prepared`, `journal.py::issue`, `dispatch.py::held_by` | under the journal lock: the id is 1 + the highest number of the root's lines, with the session's tag; refused, writing nothing, when an open task of the root holds one of its paths |
| Dispatch, Reject, Accept | `journal.py::judge`, `::vet_launch`, `::states` | a dispatch only on a prepared, not closed id; reject and accept close; a prepare may follow a reject, nothing follows an accept |
| Add | `worklist.py::cmd_add`, `::new_record`, `journal.py::next_id` | under the list lock: a new record, its id 1 + the highest number of the root's records, with the session's tag |
| Take, TakeOver, Close, Note | `worklist.py::cmd_set`, `::hold_refused`, `::take_over`, `::set_state` | under the list lock, check and write in one hold: a take sets the holder and a history entry; a write to a record another session holds is refused; a take-over changes the holder and writes its entry |
| Merge(a, b) | `worklist.py::merge_records`, `::merge_record`, `::merge_group`, `::merge_appended`, `::pick` | root a receives root b: journal lines are joined as sets; the work list three-way by id against the base: a side's change wins over an unchanged side, the state group (state, holder) changed on both sides refuses, history is appended, a base record or base entry gone on a side refuses; a refusal changes nothing |

Bounds (the builder tunes them inside the time budget of section 6): three sessions, two of them in one root and the
third in a second root; two roots; two paths; one record at the base and at most one added per session; two or three
steps per session.

Assumptions, each held by code and by a test that exists:

- A1, tags are distinct. `journal.py::tag_of` takes 3 letters of a hash: 17,576 tags. The 48 sessions of
  `logs/journal` have 48 tags (counted by `tag_of` over the file stems); the chance of a shared tag among 48 sessions
  is 6 %, among 100 sessions 25 % (the birthday bound). A shared tag alone breaks nothing: the two sessions must also
  issue one number in two roots that do not hold each other's lines. Left as an assumption, named in section 4.
- A2, a session in a linked worktree writes through the main root: its own root is refused before any lock
  (`journal.py::main_root`, `worklist.py::locked`, `words.py::add`; tests `test_worklist.py::test_linked_worktree_root_refused`,
  `test_words.py::test_linked_worktree_refused`, `test_token_tools.py::test_journal_worktree_root_and_collision`). In the model
  two sessions of one checkout simply share a root.

## 3. The properties, their controls and their tests on the real tools

Every property is an invariant TLC checks in every reachable state. Every property has a control: a configuration
with one protection switched off, in which TLC MUST find the violation (exit 12); a checker or a model that finds
nothing there is red. Every property has a test on the real tool: an existing test, named, and where none drives the
race itself, a new one.

| property | statement | control (TLC must find it) | real tool: existing tests | real tool: new |
|---|---|---|---|---|
| P1 UniqueIds | no two issue events, of task ids or of record ids, in any roots, carry one id | ids with no tag: two roots issue one id (the seven collisions of `journal.py open`) | `test_token_tools.py::test_concurrent_new_issues_distinct_ids`, `::test_issue_tagged_two_clones_same_number_different_tags`, `test_worklist.py::test_add_issues_tagged_id_and_needs_a_session` | the control's trace replayed on two real clones: two different ids, no `collision:` line after the journals are joined |
| P2 OneHolder | in every root's list a record `in_work` has one holder, and no take is silently replaced: a take that is not the holder's is followed in that list's history by a take-over or a state change | (a) no list lock: the second take overwrites the first; (b) a merge rule "one side wins" for the state group: two takes merge silently | `test_worklist.py::test_take_and_take_over`, `::test_takeover_edges_saved_whole_or_refused`, `::test_merge3_both_sides_and_rules` | two processes take one record at once in one root: every exit 0 is the holder's, the other is refused naming the holder; two clones each take it, then merge: the driver refuses (exit 1) and ours is unchanged |
| P3 NoLostWrite | inside a root every write that succeeded (a journal line, a record, a history entry, a holder) is still in the root's files after any later step of any session | no list lock: a history entry of one session is dropped by another's whole-file write | `test_token_tools.py::test_journal_concurrent_writers` (8 processes, 8 lines), `test_worklist.py::test_second_writer_waits_then_refuses` | several processes run `worklist.py add` and `set --note` at once in one root: every call that exited 0 left its record or its entry |
| P4 MergeKeeps | a merge that succeeds keeps every record and every history entry of both sides and every journal line; a merge that cannot refuses and changes nothing | the merge rule "ours wins when both sides changed" (the `-X ours` merge of retro 339087cb): an entry or a field of theirs is gone silently | `test_worklist.py::test_merge3_both_sides_and_rules`, `::test_merge_loss_detector`, `::test_merge_driver_states`, `::test_merge_driver_host` | the model's merge scenarios (both sides add a record; both sides append history; one side takes, the other notes) replayed through the real driver on stores the real tools wrote in two clones |
| P5 TaskLife | inside a root: no two prepared, not closed tasks hold one path; a dispatch stands only on a prepared, not closed id; no prepare or dispatch follows an accept of that id | no journal lock: two prepares hold one path | `test_dispatch_paths.py::test_held_owns`, `test_token_tools.py::test_prepare_then_dispatch_flow`, `::test_prepare_never_demotes_a_live_task_and_reject_frees_the_area` | two processes run `dispatch.py new` on one path at once: exactly one is prepared |

A counterexample TLC finds in a configuration that is NOT a control is a suspected defect of the protocol. It is
replayed against the real tools first (the replayer below); when the tools show it, it is fixed in the same round if
it lies in `journal.py`, `worklist.py` or `dispatch.py`, else it becomes a work-list record; when the tools do not
show it, the model is wrong and is corrected, the case kept as a trace.

## 4. Left outside the model, named

| outside | why |
|---|---|
| git's own locks (`index.lock`, `maintenance.lock`), the factory binary's journal lock, the `foreign_write` hook taking a scratch clone for the main checkout, a checkout that lags origin | 10 of the 25 measured rows; other tools' zones, not this protocol |
| time: the 10 s wait for a busy lock and its refusal (`journal busy`, `list busy`, `registry busy`), `ts` order | a refusal writes nothing, so safety does not depend on it; no liveness property is checked |
| a crash in the middle of a write; a process that dies holding a lock | the write is a rename of a whole temporary file and the OS frees the lock (`journal.py::take_lock`); no recorded case |
| a shared tag (assumption A1) | a 3-letter tag; `worklist.py::merge_records` names the clash a residual |
| three or more roots merging criss-cross (several merge bases) | two roots only; the landing review of 08.12.2026 (t-9744, G1) treated it; the driver gets one base from git |
| `forge/owner-words.yaml` | append-only; its ids come from the same `journal.py::next_id` as the list's (P1 covers the rule), its merge is `words.py::merge3`, tested by `test_words.py::test_merge3_words`; a second store adds states and no new race |
| the seal, `reseal`, a hand edit of a store, a cherry-pick of a records commit | written outside the tools, or git history surgery; `worklist.py check` and `landing.py` judge them |
| owns across clones | the owns of prepared tasks are compared inside one root only; two clones can each prepare a task on one path, and nothing in the protocol sees it before the code is merged. Stated, not checked: the coordinator hands clones disjoint paths |
| acceptance rules of a line (witness, `--by`, reject marks), header checks of `dispatch.py` | not about parallel writers |

## 5. How the model is tied to the code

Three ties, cheapest first.

1. The controls (section 3) run in the same CI job as the model: they show that the checker and the model can find
   each break they claim to exclude.
2. A joint file beside the model names, for every action, the code symbols it abstracts (`path::symbol`) and, for
   every property, its invariant, its control run and its tests on the real tools. One data-joint test
   (forge/TESTING.md, layer 2) reads it against the model's files and the code: every symbol exists, every test
   exists, every invariant of a configuration file has a row and every row an invariant. A renamed or removed
   function, test or invariant turns it red, and the file is a reader `dispatch.py context` shows to a builder who
   touches those tools.
3. A replayer: tool code that takes a trace (a list of model actions with their session and root) and drives the
   real `dispatch.py`, `journal.py` and `worklist.py` in temporary clones and one linked worktree, then judges the
   same invariants on the real files. The traces are data files beside the model: each control's counterexample
   (the real tools must NOT show the break: they refuse, or keep both writes), and the good-path scenarios of P4. The
   story tests of section 3's last column are rows of traces, plus the three tests that start processes at once.
   The replayer is tool code, not test code: the tests stay a table of traces, inside the rule that test lines do not
   exceed code lines (forge/TESTING.md, item 5).

What no tie sees: a change of a tool's behaviour that keeps its names and passes the replayed traces. The mechanism
row says so.

## 6. The build

- The model beside the code it describes: the designer proposes the folder (the spike stands in
  `forge/models/writers/`); the runner `forge/tools/tlc.py` (the pinned jar, SHA-256 before java starts, one line per
  run, each run's expected exit).
- One CI row `tlc` in `forge/ci-jobs.json`, `"local": false`, a job of its own; its rows in `forge/mechanisms.json`
  (`ci:tlc`, the runner, the replayer, the joint file) rewritten from the spike's with the measured numbers.
- Time budget: the whole `tlc` job at most 120 s on the runner, the new test files at most 10 s each
  (forge/TESTING.md, item 5); over it the bounds shrink and the report says by how much.
- Readers found for the touched files (`python -B forge/tools/dispatch.py context --all --owns forge/ci-jobs.json
  forge/mechanisms.json forge/tools/tlc.py forge/tests/test_ratchets.py`: 102 readers of the job list, 54 of the
  mechanism rows, 0 of the runner, 29 of the test file): one must change with the row,
  `forge/tests/test_ratchets.py::test_ci_real_list_local_false_set`, which holds the set of rows with `local: false`
  (red on the spike's head, run 52016198546).
- Two build nodes with disjoint paths: (A) the model, its configurations, the runner and its test; (B) the joint
  file, the replayer, the traces and the tests on the real tools. The seam is this plan's names: P1 to P5, the
  action names of section 2, the control names.
- Done when: the `tlc` job is green with every property run at exit 0 and every control at exit 12; the joint test
  and the replay tests are green in the `tests` job; a code critic has read model, runner, replayer and tests as
  one topic; CI is green on the pull request.

## 7. Risks

- State explosion: the spike had 5,795 distinct states; the full model has two stores and a merge. The builder
  measures each configuration's states and time and keeps them in the run list; one configuration per property
  keeps each small.
- A model that says what the author believes, not what the code does: the controls and the replayed traces are the
  guard; the joint file's honesty is the critic's to read.
- TLC's counterexample may differ between runs with several workers: the committed traces are written from this
  plan's scenarios and compared with TLC's output once, by the builder, in the report.
