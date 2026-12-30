# Review t-11095JHC (critic) of t-11094JHC: Codex shared home, thread locks and first-line reads

Diff: ea1d3933 on w/t-11094JHC against origin/main bdbc1636 (measure/tools/codex_arm.py, forge/tests/test_codex_arm.py).

## Verdict lines

- codex_arm.py home_why (thread lock admitted while empty): fit_with_fixes -- one rule for both locks is right; a lock gone between the walk and the size read is exit 12 (F1)
- codex_arm.py sub_agent / first_record: fit_with_fixes -- the first-line read and one wait are right; a first record that is not session_meta passes, before and after the diff (F3)
- codex_arm.py keep_marks / paused (parallel marks): blocker -- refused.json removed by a neighbour first is exit 1 (F2); paused.json removed between exists() and read is exit 10 (F4); a half-written paused.json is exit 10 (F5)
- tests (Q5): fit_with_fixes -- 2 of 3 probes killed; the bad-name rows run on a NON-EMPTY file, so the non-empty check refuses them and a widened name rule survives (F6, probe 1)
- edge (1) isolation: answered -- see Seam notes; the probe log of 21:44 shows no hand-over; one residual is named with an owner
- edge (2) first-record hole: not fit -- a sub-agent file of ours and a non-JSON first line are refused (rows `subagent`, `broken-new`, parallel row 3; witness W1); a first record that is not session_meta is NOT refused (W1, F3)
- edge (3) races: both fixes missing (F1, F2, witness W2, W3); two more in the same class: F4 (paused), F5 (write_pause); limits_seen: none (skip on a read error, see Siblings)
- edge (4) builder header edges: (a) decided right except the row's strength (F6); (b) decided right as the header wrote it; the header's "as now" carried the F3 gap over
- duplication and consistency (Q6): none found: grepped `time.sleep(SETTLE)` (settled() and first_record(), different contracts), `records_of`/`records_in` (records_of now delegates, no copy), `EMPTY_ONLY` (one pattern in HOME_FILES and the size check)
- code quality (Q7): none found: first_record 11 lines, nesting 2; home_why grows by 3 lines; no dead branch, no unread result
- hygiene (Q8): fine -- both files `i/lf w/lf`, the base held 0 CRLF; no line ending changed
- ratchets (Q9): none -- no ratchet file in the diff; CI not read: the branch has no PR (F7)
- architecture (Q10): the adapter spec names no AR-n; its variety line says "unknown value -> non-zero exit": F3 is a silent pass on an unknown value against that line. VARIETY: fit_with_fixes (F3)
- role judgment in code (Q11): none -- measurement code judging data shape only
- one road (Q12): n/a -- measure/ adapter of one harness; no branch on a project, language or case outside its data rows
- factory node: n/a -- not a factory/ node
- otherwise: lock state empty / one byte / unreadable / GONE (F1); lock name upper / short / .bak / other (exit 12, row weak F6); neighbour first line complete / completes in the wait / stays partial / empty / blank lines first / not JSON / JSON without payload / NOT session_meta (F3); marks: refused.json gone first (F2), paused.json gone first (F4), paused.json half-written (F5), two refusals at once and a fresh pause removed (dropped, Siblings)
- class completeness: surface = a file of the shared home a neighbour session changes between our check and our use. Walked: home_why walk->stat (F1), os.walk into a vanished folder (onerror=None skips it: fine), sub_agent new files (fixed by the diff; F3 is shape, not race), paused exists->read (F4), paused read during write_pause (F5), keep_marks remove paused (already suppressed), remove refused (F2), create refused (dropped), limits_seen whole reads (skips), read_session own file only (no neighbour), calls/<uuid4> log (unique). Neighbours in the same artifact: all four functions of edge (3) walked
- probe: 3 runs via forge/tools/mutate_once.py --root C:/QAFactory/forge2-wt/t-11094JHC, control green beside each: 1 survived, 2 killed (trail)
- replacement texts: F1, F2, F3, F4/F5, F6 re-read; not re-read: none
- verdict: blocker -- 5 blocking (F1, F2, F3, F4, F7); failure_class: spec (the header named neither race nor the F3 gap; the builder reported the two races itself), capability for F6

## Findings

F1 (blocks) codex_arm.py:168-173 `empty()`. Input: a running neighbour ends between os.walk listing thread-writer-locks/ and the stat; os.stat raises FileNotFoundError; empty() returns False; output exit 12 "the home holds a non-empty thread-writer-locks/<id>.lock" (W2). Fix: `except FileNotFoundError: return not os.path.lexists(path)  # gone since the walk: a session ended beside us` before `except OSError: return False`. Not a bare `return True`: on Windows the existing row "a size nobody can read" (test_leftovers_..., the path-under-a-file stat) raises FileNotFoundError too (measured: `FileNotFoundError 2 3`), and lexists (lstat, not the patched os.stat) keeps that row at exit 12. Row: in test_only_an_empty_thread_lock_..., patch os.stat to remove the lock before the real stat; run exits 0. Traced: gone -> admitted; Windows path-under-file -> 12; POSIX NotADirectoryError -> 12; empty -> 0; one byte -> 12.

F2 (blocks) codex_arm.py:621 `os.remove(refused)`. Input: two sessions that both ran see refused.json (line 618); the first removes it; the second raises FileNotFoundError; main (line 639) gives exit 1 "cannot keep the home's marks" (W3). Fix: `with contextlib.suppress(FileNotFoundError):  # a neighbour's run removed it first` around line 621, as line 610 does for paused.json. Row: refused.json present, os.remove patched to remove it and raise FileNotFoundError; run "plain" exits 0. Traced on test_limit_pauses_and_two_refusals_pause's sequence: unchanged.

F3 (blocks) codex_arm.py:440. Input: a new file in sessions/ whose first line is `{"type": "x", "payload": {}}` -> sub_agent returns None, the run passes (W1). The same file passed on main when its tail parsed; the diff widens it to any tail. Premise that costs nothing to refuse: forge/specs/20261224-codex-price-spec.md "The first record of all 46 files is session_meta"; spec variety line: unknown value -> non-zero exit. Fix, replacing line 440-441:
```
        if first and first[0][0] != "session_meta":
            return "a new session file does not start with session_meta: %s" % os.path.basename(path)
        if first and first[0][1].get("session_id") == thread:
            return "a sub-agent session file"
```
Row: one more line in the parallel table, `('{"type": "x", "payload": {}}\n', "", (17, 0))`. Traced: our sub-agent -> 17; a neighbour's session_meta -> pass; empty -> pass; killed leftover (in `old`) -> skipped; not session_meta -> 17.

F4 (blocks) codex_arm.py:210-217 `paused()`. Input: a passed pause; session A's exists() at line 211 is True; neighbour B (had_pause, ran) removes it at line 611; A's read_bytes raises FileNotFoundError, caught as OSError -> exit 10 "paused.json cannot be read". Same surface as F1/F2. Fix: drop the exists() check; `except FileNotFoundError: return False` before the OSError clause (see F5's text).

F5 (fix before merge, not blocking) codex_arm.py:598-603 `write_pause` opens "w" (truncate) then writes; a neighbour's paused() between the two reads 0 bytes -> ValueError -> exit 10. Fix in the reader, F4 and F5 in one text:
```
    path = os.path.join(home, "paused.json")
    for again in (True, False):  # a neighbour may be writing it (W-822CWD): read once more after SETTLE
        try:
            reset = arm.strict_loads(Path(path).read_bytes().decode("utf-8"))["reset"]
            holds = reset == "unknown" or reset > time.time()
            break
        except FileNotFoundError:  # none, or a neighbour removed a passed one since
            return False
        except (OSError, ValueError, TypeError, KeyError):
            if not again:
                raise Exit(10, "paused.json cannot be read")
            time.sleep(SETTLE)
```
then the existing `if holds:` lines. Traced: none -> False; `{` (row at test line 146) -> 10 after one SETTLE; passed -> True; future -> 23; empty then whole -> read. Nesting 3, not over.

F6 (fix before merge, not blocking; Q5) forge/tests/test_codex_arm.py:214-224. The loop renames the lock that still holds "x", so an admitted bad name is refused by the non-empty check: probe 1 (EMPTY_ONLY admits `.lock.bak`) SURVIVED. Fix: `lock.write_text("")` before the loop, and assert `{"exit": 12, "why": "the home holds thread-writer-locks/" + name}` per name. Traced against probe 1: `.lock.bak` empty would exit 0 -> killed; the three names give that why (HOME_FILES check runs before the size check).

F7 (blocks, request) The builder's mechanical layer (red-before per row, size_ratchet, lint_ratchet, `ci.py --local`, crap list) is not attached to this dispatch and not in the journal (only the dispatch event of t-11094JHC); w/t-11094JHC is not on origin, so no PR and no CI run to read. Coordinator: attach the layer; push and open a draft PR so CI runs. Not done here (dispatch: write only the verdict).

## Seam and class notes

Edge (1), isolation. What a session's Codex process can read in the shared home (admitted names in HOME_FILES): every session's rollout (sessions/**), the sqlite stores logs_2, queue_1, state_5, thread_history_1, turn_metadata_1, goals_1, memories_1, models_cache.json, auth.json, installation_id, skills/.system/*, other sessions' calls/*.jsonl and thread locks. The MODEL reads none of it by a tool: sent_why admits only our three tools plus the three resource tools, tool_records refuses any other call (17), shell and every other feature are off (OFF, SWITCHES), the tree server is rooted at the arm tree. Handed over unasked: only through a message, which kinds_why bounds to developer {model.base_instructions, permissions.instructions}, user {user.text, environments.environment_context}, assistant {unknown} (20), and record types to RECORD_TYPES (17). Probe log (isolation_probe.log, 21:44): marker written by A into state_5.sqlite(-wal), thread_history_1.sqlite and A's rollout; B1 (overlapping A) and B2 (after A) exit 0, marker in neither stdout nor session file, kinds only the admitted ones, no call outside the tree. So no hand-over measured (one session each, `n=1`). Residual: content injected under an ADMITTED kind (e.g. memories inside base_instructions) is seen only by the marker probe, not by a per-run check; memories_1 did not hold the marker after A, and whether Codex fills it later (consolidation) is not measured. Proposed node, owner the Lead of L-130: repeat the marker probe after a later session of the batch, or add a per-run check that a developer/user message carries no text of an earlier rollout; the Lead's call.

Seam: the diff touches only codex_arm.py functions this node owns and adds two test rows; read_session, the other home names and the other checks are untouched (header non-goal held).

## Siblings (exam-time races, side by side)

- F1, F2, F4, F5: fix in this round (above).
- Two exits 15 at once: both see no refused.json (line 615), both write it, neither pauses; the next exit 15 pauses. Dropped: costs one more refused session, no wrong score; an `open(refused, "x")` branch would add code for that one session.
- A had_pause session removes (line 611) a FRESH pause a neighbour wrote during its run. Dropped: the next session launched meets the limit, exits 23 and writes the pause again; launches lost, no wrong score.
- limits_seen reads neighbours' files whole; a file still being written raises ValueError and is skipped (line 395); a neighbour's limits are the same subscription's. Dropped: no exit, no wrong reset.

## Spot-checks

- W1 (sub_agent on a scratch home): first record `{"type": "x", ...}` -> `None`; first line `not json` -> `a new session file cannot be read: rollout-1-x.jsonl`.
- W2 (home_why, os.stat removing the empty lock first) -> `the home holds a non-empty thread-writer-locks/01a2aeec-4419-7670-8a31-ccd82402cb9f.lock`.
- W3 (keep_marks twice, refused.json gone after the exists check) -> `FileNotFoundError`.
- Windows stat of a path under a file -> `FileNotFoundError 2 3` (errno, winerror): the reason F1 cannot be a bare `return True`.
- Header edges re-read against code: regex 8-4-4-4-12 lowercase (line 56); one rule (EMPTY_ONLY in HOME_FILES and line 185); the maintenance lock only at the root (fullmatch on base+name, base "" at the root); not-a-JSON-object first line refused (records_in raises ValueError).

## Trail

- `python -B forge/tools/dispatch.py header t-11094JHC` (forge2-repo): builder edges (a), (b), DoD, siblings.
- `git diff bdbc1636..ea1d3933`, `git log -1 ea1d3933`; codex_arm.py read 1-240, 290-649; test_codex_arm.py 40-110, 140-170, 195-240, 290-315; fixtures/fake_codex.py 60-110; adapter spec line 33 (variety), 111 (sub-agent); price spec line 13.
- `gh pr list --head w/t-11094JHC` -> `[]`; `git ls-remote origin w/t-11094JHC` -> empty.
- isolation_probe.log read whole (names-only lines; the home itself not opened).
- `git status --porcelain` before the run and each probe: empty.
- `python -B -m pytest forge/tests/test_codex_arm.py -q -p no:cacheprovider` (worktree): `61 passed in 60.10s (0:01:00)`.
- `git ls-files --eol`: both files `i/lf w/lf attr/-text`; base codex_arm.py CRLF count 0.
- Probe 1: target codex_arm.py, `-[0-9a-f]{12}\.lock"` -> `-[0-9a-f]{12}\.lock(\.bak)?"`, test ::test_only_an_empty_thread_lock_of_a_running_session_passes: control `1 passed in 4.10s`, mutant `1 passed in 4.11s`, `outcome: survived`.
- Probe 2: `        if again:` -> `        if False:`, test ::test_a_parallel_sessions_file_is_read_to_its_first_line: control green, mutant `2 failed, 1 passed`, FAIL line an AssertionError (not import), `outcome: killed`.
- Probe 3: `            return records_in(line)` -> `            return records_of(path)`, same test: `1 failed, 2 passed` (row 0, `17 != 0`), `outcome: killed`.
- Witness script: C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11095JHC-1/w.py (scratch home, imports the worktree's codex_arm).
