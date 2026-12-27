# Build spec, node C: three fixes of the parallel-writers protocol (L-677NVY)

Designer's draft, task t-11122NVY. Plan: `forge/specs/20261226-writers-protocol-plan.md` (sections 5 and 7); shared names:
`forge/specs/20261226-writers-protocol-seams.md` (S1, S2). A builder needs neither: everything to build stands here.

Two cards with disjoint files, buildable at the same time by two builders. Each card reads alone.

| card | fix | files |
|---|---|---|
| C1 | `fix-stamp` | `forge/tools/journal.py`, `forge/tests/test_token_tools.py` |
| C2 | `fix-entry`, `fix-inner` | `forge/tools/worklist.py`, `forge/tools/words.py`, `forge/hooks/session_start.py`, `forge/tests/test_worklist.py`, `forge/tests/test_words.py`, `forge/tests/test_start_tools.py` |

## 1. Frame

- variety: none -- forge tools only; no project, language or harness is read or named, every session and both stores take one road.
- factory invariants: none touched (nothing under `factory/`).
- Kept invariants of the forge: one writer per store; every store write under its lock; a refused call writes nothing;
  history and `repeats` are append-only.
- Checks added or altered, with owner and class:

| check | owner | class |
|---|---|---|
| `record_problems` names a field that holds the mark | data (code) | shape |
| a final merge refuses on a marked base with its own text | data (code); which value is right is the sessions' | shape |
| `merge_block` and `driver_text` judge three config values, today one | data (code) | presence |

- Names that must not change (node B's replayer wraps or reads them): `worklist.py::save`, `journal.py::append_bytes`
  and their place inside the lock; the key `session`; `words.driver_keys()`; the command
  `worklist.py merge --inner %O %A %B %P`.

## 2. Card C1: `fix-stamp`

### Premise (measured)

- Defect: session `zz` rejects a task and session `aa` prepares it again in the same second. `journal.py::load` sorts by
  (second, file name, line number), so the lines are read in the wrong order: the task reads closed, a third session takes
  its path, the dispatch is refused (`measure/runs/20261226-writers-protocol/experiments/e1.py`, lines `E1` of `out.txt`).
- 0 (task, second) pairs in two or more files among 12,036 lines (`experiments/count.py`): no recorded write would have waited.
- 16 sessions writing at once about 16 tasks: with a wait per task 16 of 16 written in 0.2 s; with a wait for any other
  session's line 4 of 16 end `journal busy` (`experiments/r2/stamp.py`, variants `task`, `all`). So the wait is per task.

### Behaviour

No two lines of one task, written in one root by different sessions, share a second. Under the journal lock, while another
session's line of the same task carries the current second, the write waits, at most 1 s, and then stamps.

Direction of error: a wait of at most 1 s, never a refusal of this write. When the second has not moved after 1 s (a clock
set back) the line is stamped as today. Side cost, named: the wait holds the lock, so more than ten sessions writing about ONE
task in one second would push the last past the 10 s lock wait (`LOCK_WAIT_S`); no recorded second has even two.

### Code

New constant beside `LOCK_WAIT_S`: `STAMP_WAIT_S = 1`. New function placed right before `write`:

```python
def stamp(entries, task, session):
    """The ts of a line written now. The caller holds the journal lock and passes the entries loaded under it."""
    mine = session + ".jsonl"
    taken = {e[0] for e in entries if e[4] and e[4].get("task") == task and e[1] != mine} if task else set()
    end = time.monotonic() + STAMP_WAIT_S
    while True:
        late = time.monotonic() >= end  # read BEFORE the second: a wait that ends on the edge stamps the new second
        ts = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
        if late or ts not in taken:
            return ts
        time.sleep(0.02)
```

In `write`, inside the locked `try`, two edits:

1. `judge(a, load(a.root), held, issued)` becomes `fresh = load(a.root)` and `judge(a, fresh, held, issued)`.
2. The `"ts"` value of `obj` becomes `stamp(fresh[0], task, session)`, where `task` is the one `judge` returned.

What this position keeps:

- It stands after `judge`: a refused line returns before any wait and still writes nothing.
- It stands before `append_bytes` and inside the lock: no other writer can add a line between the stamp and the append.
- It uses `fresh`, never the accept road's earlier `loaded`: that one was read before the lock and before a long witness
  run, so another session's line may be missing from it. `loaded` keeps its other uses.
- Both roads pass here: `write` with its own lock, and `write(held=True)` under the lock of `dispatch.py::new`. No edit of
  `dispatch.py`.

### Awkward inputs

| input | result | why |
|---|---|---|
| another session's line of the task in the current second | wait, next second | the fix |
| the clock does not move | stamped as today after 1 s | `late` |
| the session's own last line in this second | no wait | the line number orders them |
| another session's line of another task | no wait | states are computed per task |
| a line with no task | never waits | `taken` is empty |
| another file's line of the task in the future | no wait; only an equal second waits | a clone's clock; assumption A4 of the plan |
| the current and the next second both taken (only a clone's future line can do this) | stamped as today after 1 s | the cap |
| an unparsable line | ignored by the stamp (its object is `None`) | its task cannot be known |
| accept, with another session's line written during its witness run | wait, next second | `fresh` |

### Tests: `forge/tests/test_token_tools.py`

One story table `test_stamp_never_shares_a_second` drives the real `journal.main` or `journal.write` in process on a temporary
root, with the module's `time` replaced (`monkeypatch.setattr(J, "time", clock)`). The clock object, about 10 lines: `now`
starts at a fixed whole second plus 0.25; `gmtime()` returns `time.gmtime(self.now)`; `monotonic()` and `time()` return a
second counter; `sleep(d)` adds `d` to the counter and, unless `stuck`, to `now`; `strftime` is the real one. No row really
waits. Each row seeds lines as bytes through `put` and asserts the written `ts` as an offset from the start second, and that
the clock's counter moved by no more than 1.02.

Expected values come from section 2 of this spec. `red` = red on today's tool.

| # | seeded | written | want | today |
|---|---|---|---|---|
| 1 | `zz`: reject of `t-1`, offset 0 | `aa`, `write(held=True)`, a prepare of `t-1` (a namespace as `dispatch.py::prepared` builds, `issued=("t-1", {})`) | +1; `J.states` reads `t-1` prepared | red |
| 2 | nothing; `J.secret_gate` replaced by a function that appends `zz`'s line of `t-1`, offset 0 | `aa`, accept of `t-1` | +1 | red |
| 3 | `zz`: line of `t-1`, offset 0, clock stuck | `aa`, `defect_found` of `t-1` | 0, exit 0 | green |
| 4 | `zz`: an unparsable line, then a line of `t-1`, offset 0 | `aa`, `defect_found` of `t-1` | +1 | red |
| 5 | `aa`: line of `t-1`, offset 0 | `aa`, `defect_found` of `t-1` | 0 | green |
| 6 | `zz`: line of `t-2`, offset 0 | `aa`, `defect_found` of `t-1` | 0 | green |
| 7 | `zz`: line with no task, offset 0 | `aa`, `refuse` with no task | 0 | green |
| 8 | `zz`: line of `t-1`, offset +5 | `aa`, `defect_found` of `t-1` | 0 | green |

The green rows guard the limits: each turns red if the wait is made wider. For row 1 the seed also holds a prepare and a
dispatch of `t-1` at earlier offsets, so the reject closes a real task.

Existing tests: two sessions that write about one task in a real second now take up to 1 s more
(`test_prepare_then_dispatch_flow`, `test_prepare_never_demotes_a_live_task_and_reject_frees_the_area` and rows like them).
No assertion changes. Report the file's run time before and after.

### Readers of the changed names

| name | readers | answer |
|---|---|---|
| `journal.write` | `dispatch.py::prepared` (search `journal\.write\(` over `forge/**/*.py`: 1 hit) and `journal.main` | unchanged: signature, exit codes and printed lines stay |
| the field `ts` | every caller of `journal.load`; `session_start.py`, `worklist.py::unclosed_cards`, `retro.py`, `calibration.py` | unchanged: same form, at most 1 s later |
| `append_bytes` | `measure/tools/price.py`, `measure/tools/seeded.py` (search `append_bytes`: 2 callers beside `write`) | unchanged: not touched |
| hooks that write a line | `forge/hooks/_io.py::journal`, a subprocess with a 30 s timeout | unchanged: 10 s lock wait and 1 s fit |

### Manifest

- owns: forge/tools/journal.py, forge/tests/test_token_tools.py
- designer: forge/specs/20261226-writers-protocol-spec-fixes.md (Card C1)
- edges: the table above
- non-goals: no change of the journal's schema, of `dispatch.py`, of the lock wait
- otherwise: a case no row names is written with the current second, as today
- DoD: rows 1, 2, 4 shown red on the unchanged tool, then `python -B -m pytest -q forge/tests/test_token_tools.py` green
- test: rows 1 to 8, in this order
- siblings: `words.py::add` and `worklist.py` write other stores; their order is the file's order, no second is sorted there

## 3. Card C2, part 1: `fix-entry`

### Premise (measured)

- Defect: two sessions in two clones write entries equal by value in one second; `worklist.py::merge_appended` keeps one
  (`experiments/e3.py`, lines `E5`, `E8`; `experiments/r2/pure.py`: 1 of 2 kept for `owner-set` under one word and for `repeats`).
- 3,254 history entries, 0 equal inside one record; keys today `date`, `from`, `to`, `note`, and `field` on 1,726 (`count.py`).

### Behaviour

A history entry or a `repeats` row written by a call that has a session carries the key `session` with that id. A call with none
writes today's form, without the key.

Direction of error: old entries keep their form and still merge by value. An old-form and a new-form entry never read equal,
which keeps both. The error is therefore one entry too many, never one lost. Residual, named: equal entries of two clones in one
second from calls with no session still merge into one (`experiments/r2/nosess.py`).

### Code, `forge/tools/worklist.py`

The session is a required argument of `hist`, so a forgotten caller fails at once instead of writing an unkeyed entry.

```python
def hist(rec, ts, session, frm, to, note="", **extra):
    entry = dict({"date": ts, "from": frm, "to": to, "note": note}, **extra)
    if session:
        entry["session"] = session
    rec.setdefault("history", []).append(entry)
```

Every caller (search `\bhist\(` in `forge` and `measure/tools`: 8 calls, all in this file):

| caller | where its session comes from |
|---|---|
| `set_state` (3 calls), `take_over`, the note road of `cmd_set` | the `session` it already holds |
| `change_field` | new last parameter `session` |
| `set_number` | new last parameter `session`; passed to its own `hist` (the renumbered neighbour) and to `change_field` |
| `cmd_repeat` (the reopening) | see below |

Callers of the two changed signatures: `agent_fields` passes `session`; `give_number` passes `session`; `place` passes
`session_of(a)` (it holds `a`; its own signature stays); `cmd_owner_set` passes its session. `src` does not serve instead: on
the owner's road it is a word or a pane time.

`cmd_repeat`: before `refuse_all(bad)` add `session = attempt(bad, session_of, a)`; the row becomes
`dict({"date": ts, "source": a.source}, **({"session": session} if session else {}))`; pass `session` to `hist`.

`cmd_owner_set`: `owner_checks` stays as it is and its result `src` too; inside `owner_checks`, before its `refuse_all(bad)`, add
`attempt(bad, session_of, a)`, so a bad id is named with the call's other problems; then `cmd_owner_set` reads
`session = session_of(a)`.

What these positions keep: all checks stand before the first change of the record, so a refused call still writes nothing;
`repeat` and `owner-set` still need no session; the hold still does not guard them.

New refusal, a consequence: `repeat` and `owner-set` with a malformed id (`--session "a b"`, or such a `FORGE_SESSION`) exit 2,
as `set` does today; they wrote before. See fork K1.

### Readers of an entry's keys

Searches: `history|repeats` over `{forge/board,forge/tools,forge/hooks,measure/tools}/**/*.{js,py,html}` (67 lines in 17 files, read);
`history` without case over `forge/board` (5 lines, all in `board.js`). Positive control: the same first search hits
`calibration.py::priority`.

| reader | what it reads | answer |
|---|---|---|
| `forge/board/board.js` | its `history` is a local list of the owner's responses, its `showHistory` a flag; no work-list entry | unchanged |
| `forge/board/digest.py`, `serve.py` | 0 hits for `history`; `card_of` gives the count of `repeats` | unchanged |
| `memory.py::record_text` | the `note` of an entry; every string of a `repeats` row through `words.judged_texts` | unchanged code; a session id of a `repeats` row becomes findable text |
| `calibration.py::priority` | `field`, `date`, `note`, `from`, `to` | unchanged |
| `worklist.py::activity`, `unclosed_cards`, `hold_refused`, `field_problems` | `date`; `date`; `note`; `field` | unchanged |
| `worklist.py::counts`, `contained`, `merge_appended`, `base_problems` | the whole entry by value | unchanged code; this is where the key acts |
| `worklist.py::cmd_list --grep`, `cmd_show` | the whole record as text | unchanged; a session id now also matches |
| `words.py::worklist_record_findings`, `judged_texts` | every string value, for W- and D- ids | unchanged: a host's session id is lower-case hex; notes such as `priority by <session>` already pass there |
| tests that build entries by hand (`test_worklist.py`, `test_calibration.py`, `test_words.py`) | named keys | unchanged |

## 4. Card C2, part 2: `fix-inner`

### Premise (measured)

- Defect: with two merge bases git first merges the bases by the same driver. Where the bases changed a hold differently that
  call refuses, git takes the first base's file as the base, and the final merge gives a released record back to a holder with
  exit 0 (`experiments/e4fix.py`, part `fixed False`). An owner's withdrawn value and a `title_ru` come back the same way
  (`experiments/r2/owner2.py`, `inner.py`).
- git 2.43 honours `merge.<driver>.recursive`, the name of the driver for that inner merge. With one that writes a value equal
  to no side's, the final merge refuses, and passes once both sides agree (`e4fix.py`, part `fixed True`).
- The store's post-checks must not run in the inner call: with them an owner's value still comes back (`owner2.py`, `fixed`
  against `fixed2`).
- The 21 merges with two or more bases among the newest 400 give the same tree with the inner driver, 21 of 21 (`hist.py`).

### Behaviour

- The inner driver is the same script with one more word: `worklist.py merge --inner %O %A %B %P`.
- Where the two bases changed a scalar or a group differently, the inner result holds the MARK, a reserved value no side can hold.
- In an inner merge a side that already carries the mark gives the mark, whatever its base holds (a nested inner merge).
- The final merge takes a value over a marked base only when both sides agree on it; otherwise it refuses with its own text.
- An inner merge with a problem of another kind (a record or an entry gone, a clash, an unruled field, a file that does not parse, a
  stale seal) behaves as today: exit 1, git takes the first base.

Direction of error: a refusal where today one side was picked in silence. No past merge would have been refused.

### Code, `forge/tools/worklist.py`

Beside `MISSING`:

```python
MARK = chr(1) + "bases disagree"  # git's virtual base only: every text a flag writes refuses a control character
DISAGREE = ("the two sides' merge bases disagree; bring this field to the same value on both sides (a hold: free the record "
            "on both), commit each, merge again")


def marked(v):
    return (v[0] if isinstance(v, tuple) else v) == MARK  # a group is a tuple; its first member carries the mark


def both_changed(rid, name, b):
    return "%s %s: %s" % (rid, name, DISAGREE if marked(b) else "changed on both sides")
```

| function | change | what the position keeps |
|---|---|---|
| `pick(b, o, t, inner=False)` | first line: `if inner and (marked(o) or marked(t)): return None, False` | it stands BEFORE the equality tests: `pick(mark, mark, X)` gives X today (`pure.py`) |
| `merge_group(..., out, inner=False)` | pass `inner` to `pick`. AFTER the branch "both sides changed to one owner field" and BEFORE the refusal add `if not ok and inner: v, ok = (MARK,) + (MISSING,) * (len(fs) - 1), True`. The refusal returns `[both_changed(rid, name, vb)]` | two bases with one owner value under two sources still give that value, as today; the refusal is unreachable in an inner merge and is the only way out in a final one |
| `merge_record(rid, b, o, t, inner=False)` | scalars: pass `inner` to `pick`; before `if not ok` add `if not ok and rule and inner: v, ok = MARK, True`; the ruled text becomes `both_changed(rid, k, vs[0])`. Pass `inner` to `merge_group` | a field with no rule still gives `no merge rule` in both kinds of merge; `append` fields and `merge_sources` do not change |
| `merge_records(base, ours, theirs, inner=False)` | pass it on | a gone record and a clash are still refused |
| `merge3(base, ours, theirs, inner=False)` | right after `if probs: return None, probs` add an early return of the data with `[]` when `inner` | problems found so far still refuse; the post-checks (duplicate id, required field, `discovery_problem`, both sources, `base_problems`) judge a store and always run in a final merge |
| `Store` | new last field `inner`: the list's is `lambda b, o, t: merge3(b, o, t, inner=True)`, the registry's is `words.merge3` itself | `forge/owner-words.yaml` merges in an inner call exactly as today; one road, a data row per store |
| `merge_bytes(path, o, a, b, inner=False)` | calls `(st.inner if inner else st.merge3)(...)` | parsing and the seal test of the sides stay |
| `driver(args)` | inside the `try`, before the unpacking: `inner = args[:1] == ["--inner"]`, `o, a, b, path = args[inner:]`; pass `inner` to `merge_bytes` | a wrong call is still `driver fault`, exit 2, A untouched |
| `record_problems` | first lines: for every field whose value equals `MARK` add `"%s holds the mark of two merge bases that disagree: set the field to its value" % field` | it looks in ANY field, so `check` is red and `reseal` refuses; the other problems still print beside it |

Build the return of `merge3` once (a local `data`) and return it from both places. Pass `inner` as a parameter everywhere; no
module-level switch.

### Code, `forge/tools/words.py`

```python
DRIVER = '"%s" -B forge/tools/worklist.py merge %s%%O %%A %%B %%P'
DRIVER_READ = ("config", "--get-regexp", "^merge[.]" + DRIVER_NAME)  # one git call for the three keys


def driver_want(inner=""):
    return DRIVER % (sys.executable.replace("\\", "/"), inner)


def driver_keys():
    """(key, value) in the order they are written: with `recursive` alone git falls back to its text merge, so it is last."""
    name = DRIVER_NAME + "-inner"
    return [("merge.%s.driver" % name, driver_want("--inner ")), ("merge.%s.driver" % DRIVER_NAME, driver_want()),
            ("merge.%s.recursive" % DRIVER_NAME, name)]


def driver_gaps(text):
    """The pairs of driver_keys that the output of DRIVER_READ does not hold, in writing order: the one judge of the config."""
    have = dict(line.partition(" ")[::2] for line in text.splitlines())
    return [(k, v) for k, v in driver_keys() if have.get(k, "").strip() != v]
```

`driver_want()` with no argument returns today's bytes. `merge_block`: the read becomes
`journal.git_rc(root, list(DRIVER_READ), ok=(0, 1))`; a failed read keeps today's `driver config not read` line; then for each pair
of `driver_gaps(out)` one line in today's wording,
`the stores' merge driver is not set here: git config <key> '<value>'`. The lines stand in writing order, so pasting them from
the top is right. It stays after the test for a stopped operation: with none there is no config read.

### Code, `forge/hooks/session_start.py::driver_text`

Keep the budget test, the import guard and the main-checkout lookup. Then: read once by `git_out(main, *words.DRIVER_READ)`; `None`
with a reason other than `git exit 1` gives `?` with the reason, as today. For each pair of `words.driver_gaps(got or "")` run
`git config <key> <value>` in order and stop at the first failure (`?` when git did not run, `not set (<why>)` when it
refused, both in today's wording). Return `set` when something was written, `ok` only when nothing was missing. A failure midway leaves
the earlier keys written, never `recursive` alone. Correct the docstring: the one source is `words.driver_keys`.

Cost: a start with the right config runs one read, as today; a clone's first start writes three values instead of one.

### Awkward inputs of the configuration

| input | result |
|---|---|
| a clone whose config holds only today's key | the start hook writes the two others; until then merges behave as today |
| `recursive` without `merge.forge-store.driver` (hand edit) | git stops the merge with exit 128, `custom merge driver forge-store lacks command line`; the next start repairs it |
| `recursive` without the inner driver (hand edit) | the final merge refuses on a conflict marker in the base (`inner.py`, `halfcfg`); the next start repairs it |
| the new keys, an older branch's tools in the tree | the inner call ends `driver fault` and git takes the first base, as today (`inner.py`, `oldtools`); named residual |
| the inner key names a python that is gone, the main key a live one (python moved, then an older branch's start hook rewrote only its own key) | the inner call does not run, git takes the first base in silence and the final merge can exit 0, as before this fix; the next start with the new tools repairs it; named residual (review t-11138NVY F1) |

### Readers of the changed names

Scope: the repository less `logs`, `forge/archive`, `forge/specs`, `measure/runs`; one search for
`driver_want|forge-store|DRIVER_NAME|merge_block|driver_text|driver_keys|merge driver` (60 lines in 15 files; the two stores' 4 are
records).

| reader | answer |
|---|---|
| `words.py`, `session_start.py`, `worklist.py::locked` (calls `merge_block`) | the first two change here; `locked` unchanged |
| `test_worklist.py`: fixture `clone`, `stopped`, `test_merge_driver_states` | the fixture sets every pair of `words.driver_keys()`; `stopped` with no config also unsets `merge.forge-store.recursive` (the state of a clone no start hook has set): with `recursive` left and the driver gone git ends 128 where the row asserts 1 (review t-11124NVY, F1); `test_merge_driver_states` is unchanged |
| `test_words.py::test_add_merge_gate` | changes: sets every pair before it asserts that no line is left |
| `test_start_tools.py`: `driver_cfg` and two tests | the reading test changes (below); the refusal test is unchanged |
| `test_landing_store.py` | unchanged: it writes a `.gitattributes` line and pins a note, and sets no driver config |
| `test_landing.py`, `landing.py` | unchanged: `git merge-tree` runs whatever driver the clone has; a store is named in a note, not judged there |
| `.gitattributes` (a comment), `forge/CLOUD.md`, `forge/COORDINATOR.md` | unchanged: they name the driver, not its values |
| `forge/mechanisms.json` (two rows) | unchanged here; node B is its one writer |
| `merge3`, `merge_record`, `pick` of `worklist.py` | callers only in `worklist.py` and `test_worklist.py`; the new parameter has a default |
| `experiments/e4fix.py`, `r2/inner.py`, `r2/inner_patch.py`, `r2/owner2.py` | they patch the old text of the tools and stop on their own assertion after this fix: records of the commit before it, not repaired |

Blind spots of the search: a transitive reader, `locked`, is listed; a key built at run time: only `merge.%s.driver`, in the two
changed files; a pinned value: `merge.forge-store.driver` in three test files, listed; stale base: not checked, no shell.

## 5. Card C2: tests

Expected values come from sections 3 and 4 of this spec, never from a run. The order below is the order to write.

### `forge/tests/test_worklist.py`

**T1 `test_merge_two_bases_refuses_until_both_agree(clone, n)`**, real git, three rows, all red today (the final merge exits 0).
Set-up on the two branches of `clone`: `main` commits A1 then A2, `theirs` commits B1 then B2; `main` merges the commit of B1,
`theirs` merges the commit of A1 (both exit 0); `git merge-base --all main theirs` prints 2 lines; then `main` merges `theirs`.

| n | A1, A2 (session `sa`) | B1, B2 (session `sb`) | the door, on each side by its own session |
|---|---|---|---|
| hold | `set x --state in_work`; `--state open` | the same | `--take-over --reason r`, then `--state open` |
| owner | `owner-set x --priority P1 --word W2`; `P2 --word W1` | `P3 --word W3`; `P2 --word W1` | `P2 --word W1` |
| scalar | `--title-ru` T1; the first title again | `--title-ru` T2; the first title again | the first title |

For `owner` the common ancestor already holds P2 by word W1: write three words by `word_add` and that value on `main`, commit,
and reset `theirs` to it before the rows. Assert: exit 1; the output holds `merge bases disagree`; after `git merge --abort` the
store's bytes are as before; with the door done and committed on both sides the same merge exits 0 and `check` exits 0.

**T2 `test_equal_entries_of_two_sessions_both_stay(clone, monkeypatch)`**, red today. `wl.now_ts` is pinned to one legal second.
On each side the same calls, by `sa` and by `sb`: `set x --state in_work`, `set x --state open`, `set x --note same`,
`repeat x --source session:s1`, `owner-set x --priority P1 --by pane`. The merge exits 0; the record holds two entries of each
kind (told by `from`, `to`, `note`) and two `repeats` rows. Today one of each.

**T3 `test_merge3_inner_marks()`**, a plain function like `test_merge3_both_sides_and_rules`, with its helpers `R` and `D`; red
today (no such parameter). With `inner=True`, no problems and the mark in the field:

| base, ours, theirs | want |
|---|---|
| `state` changed differently (`in_work` by two sessions) | `state` is the mark; `by` and `since` absent |
| `priority` P2 by `owner_source` W-1; P1 by W-2; P3 by W-3 | the mark; no `priority` key in a source |
| `discovered_from` absent; L-2; L-3 | the mark |
| `title_ru` a; mark; a (a third base, unchanged) | the mark |
| `title_ru` mark; mark; b, and the same for `state` | the mark |
| `priority` absent; P2 by `agent_source`; P2 by `owner_source` | P2 with the owner's source, as in a final merge |
| `title_ru` a; b; a (no disagreement) | b |
| a field with no rule changed on one side; an entry of the base gone on one side | refused with today's texts |

Then without `inner`: base `title_ru` mark and sides b, c -> exactly one problem, `L-1 title_ru: ` + `wl.DISAGREE`; sides b, b -> b
and no problem.

**T4 `test_mark_is_red_in_any_field(box)`**, red today for the fields that say nothing. For every field that `MERGE_RULES` calls
`scalar` and every name of `GROUPS`: `record_problems(dict(GOOD, **{field: wl.MARK}), ...)` holds a line that starts with
`<field> holds the mark`. Then a store with a marked `text` written by `edit`: `check` exits 1.

**T5 `test_every_entry_names_its_session(box)`**, red today. One script of calls, each by a given session: `add` twice, `set` with
`--note`, with `--state held --redecide`, with a new condition, with `--priority`, with `--state in_work`, a second `--state in_work
--note`, `--take-over`, `--state dropped`, `repeat` (reopens), `owner-set --priority`, and an `owner-set --before` that renumbers a
neighbour (first put the numbers side by side with `edit`). Assert: no entry and no `repeats` row is without `session`, and the set of
sessions found equals the set used. Then with no session: `set --note`, `repeat` and `owner-set` exit 0 and their rows hold exactly
today's keys (green today). Then `--session "a b"` with `repeat` and with `owner-set`: exit 2, store unchanged (red today).

**T6 `test_inner_driver_command(tmp_path)`**, red today (exit 2). `wl.main(["merge", "--inner", o, a, b, words.REG])` with one new
word on each side: exit 0, both in A. The same command for the list with an entry of the base gone on one side: exit 1, A's bytes
unchanged.

### `forge/tests/test_words.py` and `forge/tests/test_start_tools.py`

- `test_add_merge_gate`: with only today's key set, the refusal names the inner driver and then `recursive`, in this order (red
  today); after every pair is set, no line (the existing assertion).
- `test_driver_text_sets_then_reads`: begins from a config that holds only today's key: first call `set` (red today: `ok`), all
  three values equal `words.driver_keys()`, second call `ok`. Read the values by `git config --get` per key.
- One line there: `words.driver_keys()[0]` is the inner driver's key and `[-1]` is `recursive`.

Three merge bases through real git: not written (the plan's decision); T3 holds the nested case.

### Volume

Estimates, not measured. Code: C1 about 20 lines, C2 about 75 (worklist 45, words 20, hook 10). Tests: C1 about 45, C2 about 115.
The rule (forge/TESTING.md, item 5) counts the whole branch, which also carries node A's runner; see fork K2. T3 to T6 are the first
to be shortened, from the bottom; T1 and T2 are never cut. A row left out is reported as not written.

### Manifest of card C2

- owns: forge/tools/worklist.py, forge/tools/words.py, forge/hooks/session_start.py, forge/tests/test_worklist.py,
  forge/tests/test_words.py, forge/tests/test_start_tools.py
- designer: forge/specs/20261226-writers-protocol-spec-fixes.md (Card C2)
- edges: sections 3 and 4: calls with no session, a malformed session, a nested inner merge, an owner field with a source at the
  ancestor, `discovered_from`, a problem of another kind, half a configuration
- non-goals: no change of `forge/owner-words.yaml`'s merge, of the hold's rule, of `forge/mechanisms.json`; no repair of the
  experiment scripts; no rename of `save`
- otherwise: section 6
- DoD: T1 to T6 and the two changed tests shown red on the unchanged tools where marked, then
  `python -B -m pytest -q forge/tests/test_worklist.py forge/tests/test_words.py forge/tests/test_start_tools.py` green, and
  `python -B forge/tools/worklist.py check` with the same verdict on the live list as before
- test: T1, T2, T3, T4, T5, T6, then the two changed tests
- siblings: writers of an entry: the 8 calls of `hist`; writers of a `repeats` row: `cmd_repeat` only; setters and checkers of the
  config: `driver_text`, `merge_block`, the fixture `clone`, two tests
- This card changes a merge driver, a core: a code critic reads it whatever the tests show.

## 6. Otherwise

| choice | a case not named here |
|---|---|
| the current second (C1) | stamped with the current second, as today |
| who wrote an entry | no session: today's form, kept |
| a field changed differently on two bases | no merge rule: refused as today; every ruled field is marked |
| a problem in an inner merge | exit 1, printed; git goes on with the first base, as today |
| a store path with no row | `driver fault`, exit 2, as today |
| a config value read | any other value is a gap: rewritten at the start, named by `merge_block`; an unreadable config is `?` or `not read` |
| a mark in a real store | red at `check`, refused by `reseal`, shown with its field; the record is kept |

## 7. Forks

Both are ruled as recommended in S4 of the seams file.

- **K1. A malformed session id on `repeat` and `owner-set`.** (a) refuse, exit 2, as `set` does; (b) write today's form without the
  key. Recommended (a): one rule for a session id, and a silent drop would hide a broken `FORGE_SESSION`.
- **K2. Test lines against code lines.** C alone brings more test lines than code lines (about 160 to 95). (a) count the branch as a
  whole, as the rule reads, and let the builder stop where it is full; (b) cut T5 and T6 now. Recommended (a): measure the branch's
  count when A and C stand together.

## 8. Small choices closed by the designer

- The mark is a string with a leading control character, not the prototypes' plain text: `text_problems`, `KEY_RE` and `doc_problem`
  refuse a control character, so no flag can write it.
- `inner` is a parameter, not a module variable as in the prototypes: tests and the final merge share one process.
- `session` is a required argument of `hist`, optional in the entry.
- One read of the config with one judge, `driver_gaps`, for the hook and for `merge_block`.
- The general door text (`words.DOOR`) stays; the new refusal's own text stands before it.
- Two bases that hold one owner value under two sources keep today's rule (the owner's source, else the first base's). The choice can
  depend on git's order of the bases, but the value is the one both bases held, so no withdrawn value returns.

## 9. Trail

- Unknowns of the dispatch: `board.js` does not read work-list entries (read; table of section 3), so no reader breaks on the key.
  git's order of the two bases: not needed, the mark is symmetric.
- Reported against the brief: `test_landing_store.py` is listed among the worlds that set the driver's config; it sets none.
- Read whole: the plan, the seams file, the README, the second review, forge/TESTING.md, `journal.py`, `worklist.py`, `words.py`,
  `session_start.py`, both `out.txt`, the prototypes and `r2/inner.py`, `r2/stamp.py`, `r2/owner2.py`, `r2/pure.py`, `exp.py`, `e1.py`.
  In part: `dispatch.py` (`prepared`, `new`), `_io.py::journal`, `memory.py::record_text`, `calibration.py::priority`, `landing.py`,
  `board.js`, the five test files. Not opened: the first review (t-11119NVY); its findings were taken from the plan's section 8.
- Designer's facts by Grep: 8 callers of `hist` outside its definition; `journal.write` has 1 outside caller; `append_bytes` 2.
- Estimate, not verified (no shell): one `git config --get-regexp` answers for all three keys, prints `key value` lines and exits 1
  with no match. Check: `git config --get-regexp '^merge[.]forge-store'; echo $?` in a clone the start hook has set.
- Not run by the designer: `python -B forge/tools/size_ratchet.py`.
