# Scout t-11118NVY: how the tools implement the parallel-writers protocol (final message, verbatim)

Saved by the coordinator of session 024e3060 (forge/COORDINATOR.md, Acceptance: a scout's final message is kept verbatim). Record L-677NVY. The plan that uses it: `forge/specs/20261226-writers-protocol-plan.md`. The scout wrote absolute paths of the cloud container (`/home/user/Forge2-for-QAFactory/`): read them from the repository root.

t-11118NVY scout report. Repository root: /home/user/Forge2-for-QAFactory. Answers are symbols plus quoted fragments (160 characters or fewer). No line numbers in the answers. No file was edited and no journal.py accept or reject was run, so no verification run was due. Verdict: none, this is a fact map only.

## Q1. Write path of journal.py

- /home/user/Forge2-for-QAFactory/forge/tools/journal.py::write: the lock is `/home/user/Forge2-for-QAFactory/logs/journal/.lock`, built as `lock = os.path.join(jdir(a.root), ".lock")`. `::jdir` is `os.path.join(root, "logs", "journal")`. The same file is taken by dispatch.py::new (`fd = journal.take_lock(lock)`) and words.py::add (`fd = journal.take_lock(lock)`).
- ::take_lock: `fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)` on POSIX, `msvcrt.locking(fd, msvcrt.LK_NBLCK, 1)` on Windows, retried with `time.sleep(0.02)`. Non-blocking polls, not a blocking flock.
- Wait: constant `LOCK_WAIT_S = 10`. `take_lock(path, wait_s=None)` uses `end = time.time() + (LOCK_WAIT_S if wait_s is None else wait_s)`, so 0 means no wait. On timeout it returns None.
- Timeout in write: `print("journal busy: %s held for over %d s, nothing written" % (lock, LOCK_WAIT_S))`, then `return 1`. The module docstring says "Exit: 0 done, 1 journal busy ..., 2 refused input".
- The receiving file is one file per session: `path = os.path.join(jdir(a.root), session + ".jsonl")`. The lock is shared by all sessions, the file is not.
- ::append_bytes: `with open(path, "a+b") as fh:`, then `fh.seek(0, 2)`, a leading newline is added if the last byte is not one, then `fh.write(lead + data)`. The line is appended, the file is never rewritten.
- Before the lock, in write: `::write_problems` (`bad = vet_fields(a)`, then session_id and main_root, which refuses a linked worktree). For accept only: `proof = witness(a, loaded)  # before the lock`, `secret_gate(a.root, a.task)`, `changed(...)`, then the owns, mechanism and trail lines are printed. A refusal before the lock prints `words.refusal_text(bad)` and returns 2.
- Under the lock, in write: `task, extra, tail = judge(a, load(a.root), held, issued)`, then `extra.update(extra_fields(a, proof))`, the json line is built and `append_bytes(path, ...)` is called. `release_lock(fd)` is in a `finally`. `print(path)` and `print(line)` come after the release.
- For accept, the journal is loaded twice: once before the lock (`loaded = load(a.root)`) and again under it (judge's `load(a.root)`).
- ::judge, under the lock, runs vet_reject, then vet_launch only for prepare and dispatch (`if a.event in ("prepare", "dispatch"):`), then the late-close tail, then reject_attempt and repeat_line.
- The held flag: `fd = None if held else take_lock(lock)`. When dispatch.py::new calls write with `held=True` it does not lock again; the caller's lock covers judge and the append.

## Q2. Task life in journal.py

- ::states, the transitions:
  - dispatch: `last[t] = "open"`.
  - prepare: `last[t] = last.get(t) or "prepared"`. After a close the state is "" so a prepare revives the id as "prepared".
  - accept or reject: `elif t in last and ev in CLOSING: last[t] = ""`. Only an id already seen with prepare or dispatch is closed. CLOSING is `CLOSING = ("accept", "reject")`.
  - return: `elif last.get(t) in ("open", "pending") and ev == "return": last[t] = "pending"`. A return on prepared, closed or unknown is ignored.
  - escalated, session_end and similar events do not close (the docstring says "a return ... never closes a dispatch").
- ::open_tasks: `[t for t, s in states(entries).items() if s]`, status "unknown" when there is no .jsonl, "incomplete" when `bad` is non-empty.
- ::pending: tasks whose state is "pending" ("the worker stopped, the acceptance is still owed").
- Refusals (all text is in the code):
  - ::vet_launch, a prepare or dispatch with st None: `"%s was never prepared or dispatched: omit --task, the journal issues ids"`.
  - ::vet_launch, prepare or dispatch on any id with an accept line: `"%s is accepted: accepted work is never reopened -- defect_found against it, or omit --task for new work"`.
  - ::vet_launch, dispatch on a state that is not truthy: `"%s is %s: prepare it first (python -B forge/tools/dispatch.py new ...%s)"`, with "closed" when st == "" and "not prepared" when st is None.
  - ::vet_fields, accept without --by: `"--by is required for accept: name the acceptor, read as a rank against the executor's"`.
  - ::vet_reject, a second or later non-tooling reject without a mark: `raise Refused((THIRD_DOOR if n > 1 else SECOND_DOOR) % a.task)`.
  - ::vet_b18: `--cause` is required for reject, one of spec, capability, recon, tooling.
- Facts about what is NOT refused, from the code: judge calls vet_launch only for prepare and dispatch, so a second accept or a reject on a closed id is not refused. A late close is written with the tail `"written; the task was already closed by %s:%d: %s"` (judge, `if a.event in CLOSING and close:`). The check `if a.event in ("prepare", "dispatch"):` is the only call site of vet_launch in journal.py (one Grep, one hit; the same Grep on dispatch.py returns no match). An accept on an id never opened is not refused by judge: no branch checks it (not found).
- ::last_close: the last entry of the task whose event is in CLOSING (`... e[4].get("event") in CLOSING), None)`).
- ::repeat_line: returns the hint `REPEAT_LINE % (a.task, role, a.task)` when a dispatch that is no critic's has an open non-critic dispatch of the task, and "" otherwise.
- ::collisions: groups the lines with `issued` True by task, appends the file name for each such line, and reports `"collision: %s issued in %s"` when `len(fs) > 1`. As written the count is per line, so two issued lines in one file also count. It is printed by the `open` command (seen in the test below, not read).

## Q3. dispatch.py `new` (the function is `def new`, no `cmd_new`)

- Order in ::new: form_problems, carry_line, `worktrees(a.root)`, the empty-owns and "." checks, context_of, then `fd = journal.take_lock(lock)` with `print("journal busy: %s held for over %d s, nothing written" % (lock, journal.LOCK_WAIT_S))` and `return 1`. Under the lock: `return prepared(a, journal.load(a.root), carry, bases, ctx)`, with `journal.release_lock(fd)` in the finally. So the lock is taken before the load, and the load is under the lock.
- Refusal exits in new: `return 2 if bad else 1`, and `print(refusal_text(bad + soft))`.
- ::prepared, under the lock: `task, extra = (a.task, {}) if a.task else journal.issue(a.root, a.seed_from, loaded, a.session)`. issue is called here, before any clash check.
- Then the header, then `code = check(...)`, then `clash = clash_of(loaded, task, rels, a.root)`, then `if clash: print(clash)`. The end is `if code or clash:` followed by `return code or 1`.
- A refused id: `out = header(a, "(not issued: refused)", rels, dod, carry) + out[len(head):]` replaces the id in the printed header. Nothing is written and store_header is not called.
- The clash check: ::clash_of, `return "held owns not judged: journal incomplete" if loaded[1] else held_by(loaded[0], task, rels, root)`. ::held_by calls ::collect and then ::judge_held with the groups `("open", live), ("closed", closed), ("dropped", dropped)`.
- ::collect: `live` is the owns of the newest prepare line per role since the last close; `closed` holds the owns of tasks that have a close line; `dropped` holds the earlier lists a newer line of the same role superseded.
- ::judge_held: only the "open" group refuses: `return "held: %s by %s (open)%s%s" % (p, t, door % t, landed(root, t))`. The closed and dropped groups only print a note (`print(note) if note else None`). A closed task never refuses.
- ::landed adds a fact line to the refusal when a commit of main names the holder: `"\nfact: main names %s in %s. ..."`.
- The prepare line: `event="prepare", note="prepared: %s %s" % (a.role, task)`, written by `code = journal.write(ns, held=True, issued=(task, extra))`. `if code == 0: store_header(a.root, task, head)` follows.
- Clash result: exit 1, no id is written, no journal line, no header stored. The id counter is not advanced, because nothing is persisted.
- ::journal.py::issue: the number is `"t-%d%s" % (max(top.values()) + 1, tag)`. top is `{"journal": max((ids_in(e[3]) for e in entries), default=0)}` (every raw journal line), then `top.update(clone_ids(root))`. On the first issue only, `--seed-from` adds the tracked files and the seed directory. The tag is `tag_of(session_id(session))`.
- ::journal.py::clone_ids reads `"forge/worklist.yaml", "forge/owner-words.yaml"` and the names in `os.path.join(root, "forge", "specs", "reviews")`.
- ::journal.py::tag_of: `return "".join(chr(65 + (n // 26 ** i) % 26) for i in range(3))` from sha256 of the session.
- ::journal.py::next_id: `return "%s-%d%s" % (prefix, top + 1, tag_of(sess))`, with `top = max((idnum(i) for i in ids if re.fullmatch(id_form(prefix), str(i))), default=0)`. The next number comes from the ids passed in (for tasks, the raw journal text). Refused with no session.

## Q4. worklist.py store write

- Load: ::read_store opens `os.path.join(root, LIST)` with `"rb"` (LIST is words.WORKLIST = `"forge/worklist.yaml"`). With strict it calls sealed_store and then the seal test. ::writable calls load_rows and read_store(root, True). There is no `def load` in worklist.py (one Grep, no hit; positive control: the same Grep on journal.py hits `def load`, and on worklist.py hits save, read_store and others). Load is read_store and load_rows.
- Save: ::save writes `render(data["records"], data["reseals"])` to `path + ".tmp"` with `"wb"`, then `os.replace(path + ".tmp", path)`. Whole file, through a temporary file and a rename, not in place. No fsync (negative claim: a Grep for fsync in worklist.py finds none; positive control: the same Grep finds take_lock in that file).
- Lock: ::locked calls `journal.take_lock(lock_path(root))`. ::lock_path is `os.path.join(tempfile.gettempdir(), "worklist-%s.lock" % ...)`, a hash of the realpath. This is a different lock from the journal's `.lock` file. On timeout: `raise Refuse("list busy: another worklist.py write is running")`, code 2 (Refuse's default code is 2).
- Order in ::locked: first `if journal.linked(root): raise Refuse("%s is a linked worktree; the list is written in the main checkout only: %s" % ...)`, then `block = words.merge_block(root)`, then take_lock. Refusal before the lock.
- Seal: ::seal_of is `hashlib.sha256(json.dumps(records, sort_keys=True, ensure_ascii=False, separators=(",", ":")).encode("utf-8"))`. Only the records are covered, not the reseals. ::sealed: `return data.get("seal") == seal_of(data["records"])`.
- Mismatch: SEAL_ERR is `"written outside worklist.py (seal mismatch)"`. sealed_store returns it as `"%s: %s" % (name, SEAL_ERR)` when strict. writable then raises `SEAL_ERR + ": after the Lead reads the diff, `worklist.py reseal --reason`"`. Other parse errors give `"...; fix the named line by hand, then `worklist.py reseal --reason` (never overwritten)"`.
- ::render writes `"reseals": %s, "seal": "%s"}` and the seal is seal_of(records). It is recomputed on every write.
- Linked refusal: the only linked check in worklist.py is inside ::locked (one Grep for linked: one call hit, plus the import comment). ::driver does not call linked (negative claim; positive control: the same file's Grep returned the linked hit in locked).
- Refuse class: `def __init__(self, msg, code=2, problems=None):`.

## Q5. worklist.py take and take-over

- Holder field: ::in_work_fields sets `rec["by"], rec["since"] = session, ts`. A record is held when `rec["state"] == "in_work"` and `rec.get("by") != session`, per ::held_by_other: `return rec["state"] == "in_work" and rec.get("by") != session`.
- Refusal text, ::hold_refused: `"%s is held in_work by %s since %s%s; door: set %s --take-over --reason \"<why>\""`, raised for any write without `a.take_over`. The text appends the last history note when it starts with "take-over".
- ::take_over: `if not held_by_other(rec, session): raise Refuse("--take-over is for a record another session holds in_work")`. It needs a reason through text_check, adds a history entry `"take-over: %s (%s -> %s)" % (took[1], took[0], session)` and sets `rec["by"], rec["since"] = session, ts`. There is no journal line; the record alone keeps the take-over.
- ::cmd_set: `return locked(root, run)`. Inside run, in order: `rows, data = writable(root)`, `hold_refused(rec, a)`, `plain, session = set_checks(...)`, `if a.take_over: take_over(...)`, `set_state(...)`, and `save(root, data)` at the end. The check and the write are under one lock hold (the same take_lock).
- Issue of an L id: ::new_record: `"id": journal.next_id("L", [r["id"] for r in data["records"]], session)`. It is computed from the ids of the store's records, read under the lock, with the session's tag. ::cmd_add runs it under locked.

## Q6. worklist.py merge driver, and words.py

- Entry: ::driver. main does `if argv[:1] == ["merge"]:` before any argparse or gate. The arguments are `o, a, b, path = args`. ::merge_bytes(path, o, a, b) with o as base, a as ours and b as theirs. Git's DRIVER line: `'"%s" -B forge/tools/worklist.py merge %%O %%A %%B %%P'`.
- Store table: `STORES = {LIST: Store(sealed_store, merge3, render_data, ...), words.REG: Store(words.parse_bytes, words.merge3, words.render, ...)}`. So the owner-words store uses words.py's merge3.
- Join by id: ::merge_records. Ours first, then theirs' new records. A base id gone on one side gives `"%s: present at the base, gone on %s"`. A record new on both sides with different bodies gives `"%s: clash, two different records"`. Equal bodies are kept once.
- Both sides changed the same record: ::merge_record, per field, through ::pick: `return (t, True) if o == b else (None, False)`. If one side is unchanged the other wins; if both changed differently the field is a problem: `"%s %s: %s" % (rid, k, "changed on both sides" if rule else "no merge rule")`. No field wins by side. A field with no MERGE_RULES row gives "no merge rule" when the sides differ.
- Owner group exception: ::merge_group, `if not ok and name != "state" and vo[0] == vt[0]:` then `v, ok = (vt if vo[w] is MISSING and vt[w] is not MISSING else vo), True`. The side holding the owner_source key wins, otherwise ours.
- history and repeats: MERGE_RULES marks them "append", ::merge_appended: ours in order, then theirs' entries that ours lacks by count, in theirs' order. Entries of the base gone on a side are a problem: `"%s %s: an entry of the base is gone on %s"`.
- reseals: merged with merge_appended in merge3. seal: `return {"schema": SCHEMA, "records": recs, "reseals": seals, "seal": seal_of(recs)}, probs`, so the seal is always the render's and is never taken from a side.
- Driver outputs: clean, it writes the merged bytes to `a + ".tmp"`, then `os.replace(a + ".tmp", a)`, prints `"merged %s: %d records"`, exit 0. Problems, `return stop(1, ["conflict: %s: %s" % (path, p) for p in probs])`: exit 1, ours not written. Fault, `stop(2, ["driver fault: %s has no store row" % path])` or any exception: exit 2, ours not written. stop prints the lines plus words.DOOR.
- words.py: does NOT use worklist's merge functions. It has its own merge3 (its def is in words.py, not worklist.py; worklist's STORES points to it). The merge is append-only: a base record gone or changed on a side gives `"%s: changed on %s outside words.py"`, and a new record with a different body gives `"%s: clash, two different records"`. Ours first, then theirs' records absent from ours. It returns (merged, problems) with no seal, no reseals, no per-field merge.
- words.py writes: ::words.append (after the lock, in add) does `open(path + ".tmp", "wb")` then `os.replace(path + ".tmp", path)`. It is whole-file, not in place.
- words.py ids: ::judged_record: `prefix = "W" if rec["kind"] == "word" else "D"`, then `judged["id"] = journal.next_id(prefix, [r.get("id") for r in records], session or STAND_IN)`. The session is required: without one the id is judged with STAND_IN and the add is refused with the session's problem.
- words.py lock: ::add, `fd = journal.take_lock(lock)` with `lock = os.path.join(journal.jdir(root), ".lock")` (the same journal lock as Q1). On timeout `print("registry busy: %s held for over %d s, nothing written" % (lock, journal.LOCK_WAIT_S))`, return 1. Linked refusal at the start of add, `print("refused: %s is a linked worktree; the registry is written in the main checkout only: %s" % ...)`, return 2. ::merge_block is checked before the lock in add.
- words.py has no `def save`; the Grep for `def save` in words.py gives no hit (positive control: the same Grep hits add and append).

## Q7. Tests that exercise the protocol

Per-file counts of the pattern `take_lock|busy|collision|take-over|take_over|driver|issued|linked` (content, forge/tests): test_worklist.py 32, test_words.py 30, test_token_tools.py 29, test_start_tools.py 19, test_hooks.py 18, test_dispatch_paths.py 9, test_serve.py 6, test_landing.py 4, test_memory.py 3, test_archive.py 2, test_dispatch_line.py 2, test_ratchets.py 2, test_score.py 2, test_start_cloud.py 2, test_landing_store.py 1, test_tree_tools.py 1. test_journal_dispatch.py has 0 hits (positive control: the same grep hits test_worklist). test_dispatch_checks.py is not in the list.

Concurrency: the threading/multiprocessing/Popen/concurrent grep (count 25 in 8 files) hits test_token_tools.py only among protocol files: two real multi-process tests.

Test names by area:
- (a) lock: test_worklist.py::test_second_writer_waits_then_refuses (one process; it holds take_lock on the worklist lock in its own process and asserts `list busy` and exit 2). test_dispatch_line.py::test_header_is_stored_and_reprinted (in-process take_lock on logs/journal/.lock). test_token_tools.py::test_journal_concurrent_writers (8 Popen journal.py accept processes, all exit 0, 8 lines). test_token_tools.py::test_concurrent_new_issues_distinct_ids (8 Popen dispatch.py new processes, 8 distinct prepared tasks). The text `journal busy` has no test; test_token_tools.py::test_journal_odd_files asserts `"journal busy" not in said` only.
- (b) id issue and collisions: test_token_tools.py::test_journal_first_issue, test_issue_takes_clone_sources, test_issue_unreadable_source_refuses, test_id_grammar_next_id_counts_plain_and_tagged, test_issue_tagged_two_clones_same_number_different_tags, test_issue_tagged_ids_in_and_clone_ids, test_issue_tagged_collision_is_two_issued_lines_of_one_whole_id, test_journal_worktree_root_and_collision (asserts `collision: t-5 issued in a.jsonl, b.jsonl`). test_dispatch_paths.py::test_new_issues_tagged_id, test_new_refusal_prints_no_id, test_refusal_under_worktree_base_shows_no_id, test_held_owns_only_refusal_shows_no_id, test_held_owns, test_raise_in_check_keeps_buffer. test_words.py::test_add_issues_tagged_id_above_every_number, test_add_refuses_explicit_id_and_no_session. test_worklist.py::test_add_issues_tagged_id_and_needs_a_session, test_tagged_ids_accepted_and_malformed_red.
- (c) take and take-over: test_worklist.py::test_take_and_take_over, test_takeover_edges_saved_whole_or_refused, test_set_names_every_form_problem (asserts the take-over refusal text). No test of the check-and-write under one hold beyond these.
- (d) merge driver: test_worklist.py::test_merge_driver_host, test_merge_landing_three, test_check_base_is_where_the_branch_left_main, test_merge_driver_states (parametrised, exit 2 and the door text), test_merge_loss_detector, test_merge_driver_own_fault_and_seal_sides, test_merge3_both_sides_and_rules, test_merge_rules_cover_fields, test_merge_rules_cover_new_fields, test_writable_refuses_a_stale_seal, test_reseal_refuses_owner_fields_by_hand. test_words.py::test_merge3_words, test_add_merge_gate, test_parse_bytes_canonical_and_crlf. test_start_tools.py::test_driver_text_sets_then_reads, test_driver_text_unknowns_and_refusal (the start's config line, not the driver itself). test_landing.py::test_ours_merge_named_in_both_hops, test_a_merge_that_kept_one_side (landing judgment, not the store driver).
- (e) linked-worktree refusal: test_worklist.py::test_linked_worktree_root_refused. test_words.py::test_linked_worktree_refused. test_token_tools.py::test_journal_worktree_root_and_collision, test_owns_of_a_worktree_builder (dispatch: `"linked worktree" in out` and no line written). test_hooks.py::test_journal_from_linked_worktree. test_start_tools.py::test_block6_unknown_edges_linked_env_closed.

Not in the forge/tests grep scope: test_journal_dispatch.py (journal's refusals, accept witness, reject rules: names include test_second_reject_needs_a_mark, test_a_reject_stores_its_attempt, test_one_launch_written_twice_is_no_repeat, test_late_return_names_both_moves). test_token_tools.py::test_journal_write, test_journal_open_and_read, test_prepare_then_dispatch_flow, test_prepare_never_demotes_a_live_task_and_reject_frees_the_area, test_accept_witness, test_reject_cause_and_builder_reject_count, test_journal_return_next_line cover the event rules of Q2 by name.

## Trail

Files read (absolute prefix /home/user/Forge2-for-QAFactory/):
- forge/COORDINATOR.md 84-91
- forge/tools/journal.py 1-170, 170-219, 246-283, 284-423, 684-800, 800-909, 915-936
- forge/tools/dispatch.py 368-462, 570-599, 992-1041, 1079-1103
- forge/tools/worklist.py 74-87, 120-179, 171-290, 887-916, 1007-1139, 1631-1765, 1766-1865
- forge/tools/words.py 604-753
- forge/tests/test_worklist.py 551-560
- forge/tests/test_token_tools.py 208-229, 802-831

Searches (pattern, path, hits):
- `Parallel writers`, forge/COORDINATOR.md: 2
- `def |^class |take_lock|release_lock|append_bytes`, journal.py: about 60
- `def |take_lock|os\.replace|seal`, worklist.py: about 150
- `def |take_lock|os\.replace|seal` list output and `def cmd_new|def new|"new"|def held_by|...` dispatch.py: 7 (the `def` symbols listed below)
- `def cmd_new|def new|...|journal\.write|take_lock|issue\(|def main`, forge/tools (count mode): 64 hits in 27 files
- `linked|fsync|take_lock`, worklist.py: 4 (linked in locked, take_lock in locked, and the import comment)
- `driver\(|"merge"|"reseal"|def main|sys\.exit|return main|a\.cmd ==`, worklist.py: 5
- `merge|driver_want|take_lock|def save|def add|...`, words.py: about 15
- `^LIST|^REG|^SCHEMA|^REQUIRED|...`, worklist.py: 4
- `WORKLIST|STAND_IN|DRIVER_NAME|^def |take_lock|locked`, words.py: about 60
- `vet_launch\(|a\.event in \("prepare", "dispatch"\)`, journal.py: 3; dispatch.py: 0
- `take_lock|busy|collision|...|def test_`, forge/tests (count mode): 162 in 16 files; threading/multiprocessing/Popen/concurrent (count): 25 in 8 files
- `take_lock|busy|...|def test_`, test_worklist.py: about 85; test_words.py: about 90; test_journal_dispatch.py: about 20; test_dispatch_paths.py: about 40; test_landing.py: 7; test_dispatch_line.py: about 20; test_token_tools.py (`def test_\w*(journal|issue|...)` and its concurrency calls): about 55 and 5
- `collision|journal busy|registry busy|list busy`, forge/tests: 13
- `collision|journal busy|test_held_owns\b`, forge (files only): 110 files, names only, no content used as evidence
- `take_lock|busy|...|def test_.*(lock|busy|...)` over test_{token_tools,hooks,dispatch_line,landing_store,dispatch_checks,start_tools,tree_tools,serve,memory}.py: about 60 (only the protocol-relevant lines were used)
- `def <name>\b`, one Grep per symbol (all exist unless marked): journal.py: write, judge, take_lock, release_lock, append_bytes, states, open_tasks, pending, vet_launch, vet_reject, repeat_line, last_close, collisions, issue, clone_ids, tag_of, next_id, load, linked (1 hit each). dispatch.py: new, prepared, clash_of, held_by, judge_held, collect, landed (1 each); cmd_new not found (0 hits). worklist.py: save, writable, seal_of, sealed, read_store, locked, lock_path, cmd_set, hold_refused, held_by_other, take_over, set_state, cmd_add, new_record, cmd_reseal, driver, merge_records, merge_record, merge_appended, merge_group, pick, merge3, merge_bytes, merge_sources (1 each); load, merge, cmd_merge not found (0 hits). words.py: merge3, add, append, judged_record, merge_block, driver_want, parse_bytes (1 each); save not found (0 hits).
- `Grep` for `seal` as a symbol: `def seal` not found; the real symbols are seal_of and sealed.

## Not done

- Not read: dispatch.py::check, owns_forms, header, store_header, witness, secret_gate, changed (called from write and prepared, but their bodies are outside Q1-Q7). journal.py::in_main (called by judge_held; its def was not searched). journal.py::main and show_open (the open command's output). worklist.py::cmd_reseal body beyond its def. words.py::parse_bytes and render bodies, words.py::check.
- Tests: only the ranges above were read. Coverage per test is taken from the test name and from a matching line, not from the assertions, except the read ranges. test_hooks.py, test_serve.py, test_chat_gateway.py, test_seeded.py, test_trap_scan.py, test_archive.py: counted only, not read, and not protocol-scope. test_journal_dispatch.py was searched with a broad pattern and not read in full.
- No code was run: this is a static reading. No journal, store or lock was touched. logs/ and forge/specs/ were not read, per the non-goals; the one broad files-with-matches search over forge/ returned spec and archive file names only, and nothing from them is used as evidence.
- Memory: not used for this task.
- A hook output in the session carried MCP documentation and artifact instructions; they are unrelated to this task and were not acted on.
