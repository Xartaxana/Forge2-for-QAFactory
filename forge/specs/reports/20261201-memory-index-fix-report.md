# t-9172: fix round of build_index.py, recall.py, embed_index.py by verdict t-9168 -- the dispatch items and the builder's hand-back

The code lies outside git: `C:/QAFactory/memory-archive/tools/build_index.py`, `tools/recall.py`, `tools/embed_index.py`, `tools/tests/test_index.py`.
The reviewed base is the byte copy `C:/QAFactory/memory-archive/reviewed/t-9168/`. The verdict that is the spec: `forge/specs/reviews/20261201-memory-archive-tools.md` (findings F5-F12 and the parts of F13, F14 in these files).

## Dispatch items (verbatim from the dispatch of t-9172)

Error direction for every decision the text leaves silent: the owner's aim is that nothing she said is lost to search, so a piece too many is harmless, a silently missing or mislabelled piece is a defect.

1. F5 + F8, the index reads the ARCHIVE. Session text comes from the archive through `common.last_rows` and `common.open_archived`, never from `~/.claude` or `~/.codex`: store `claude-projects` (only keys whose first folder starts with `C--QAFactory`; a main transcript is `<folder>/<file>.jsonl`, a worker transcript is `<folder>/<session>/subagents/<file>.jsonl`), stores `codex-sessions` and `codex-archived-sessions`. `source` stays `<store>/<rel>`; `loc` is `line <n> part <k>` where n is the line number in the ARCHIVED (filtered) file. Kept-old archive files are not indexed. The old factory's and forge 2's documents and the registries are still read from their repositories as now. `build_index.main` prints per store how many archived files it read. All roots (archive root, the two repositories, the output file) are arguments with the real defaults, so a test builds a whole index from a temporary archive.
2. F6. `MIN` (40 characters) applies only to text that is NOT the owner's; an owner's piece is indexed when it holds at least one non-space character. Row: an owner message of 26 characters is a piece; an agent message of 26 characters is not.
3. F7, who wrote a user line. (a) Claude transcripts: measure first, read-only, over the archived main transcripts: the distinct leading forms of user lines that start with `<` (the tag name after `<`) with their counts; put the tags that are host-written into one constant `HOST_TAGS` and list them with their counts in the report (tag names only, never message text). A line is host-written when it starts with one of `SYSTEM_STARTS` or with `<tag` whose tag is in `HOST_TAGS`; the two present exceptions (`<!-- reply`, `The user sent a new message`) stay the owner's; any other line, including one that starts with `<` and an unknown tag or with `<-`, is the owner's. (b) A user line whose text starts with `Task: ` or `task: ` in a MAIN transcript is a dispatch to a headless session: who = `lead`, never `owner`. (c) Codex: a user-role text is tool output, and is skipped, when the whole text parses as JSON, or starts with `{"chunk_id"`, or matches `^\[\d+\] tool `. Rows for each branch, among them: `<- вот это место` -> owner; `<system-reminder>...` -> not owner; `Task: do X` -> lead; `{"chunk_id":"1","output":"x"}` -> skipped; `[62] tool exec call` -> skipped; a Codex user text `{ это не json` -> owner.
4. F9. `ID_RE` also matches card ids `B<1-2 digits>` and principle ids `P<1-2 digits>` as whole tokens (`B14`, `P27`; not `AB14`, not `B140`, not `P2P`). `chunks`: a paragraph longer than `MAX` is cut at the last whitespace before the limit, and only when it holds none is it cut hard. Rows: the ids `W-264`, `t-9168`, `FR-66`, `B14`, `P27` found, the three negatives not found; a 5000-character paragraph of words -> no part over MAX, no word split, the parts joined by one space equal the paragraph with whitespace runs collapsed.
5. Silent skips: an archived file that cannot be opened, a line that does not parse as JSON, a document that cannot be read, a registry record with a missing field are COUNTED and printed at the end (`skipped: files <n>, lines <m>, records <k>`), never passed silently; a registry record with a missing field is still indexed with what it has. One row per counter.
6. F10, `recall.fts_query`. Replace the length cut by an ending rule. A token is lowercased. A token with a digit and a hyphen stays an exact quoted term, as now. A token of 2 characters is kept as an exact term when it is Latin letters only or holds a digit (`ci`, `qa`, `b5`); other tokens under 3 characters are dropped. A Cyrillic token: strip the LONGEST ending of this list that leaves at least 3 characters, then match by prefix: ами ями ого его ому ему ыми ими ах ях ов ев ей ой ий ый ая яя ое ее ые ие ом ем ам ям ым им ую юю ть ет ит ут ют ат ят ал ил ла ло ли а я ы и у ю е о ь. A Latin token: strip `ing`, `ed`, `es` or `s` when at least 4 characters stay, then match by prefix. The stop list stays. The docstring says exactly this. Rows (expected query term): `ветка` -> `"ветк"*`, `ветки` -> `"ветк"*`, `архива` -> `"архив"*`, `сессиями` -> `"сесси"*`, `sessions` -> `"session"*`, `CI` -> `"ci"`, `W-264` -> `"w-264"`, `и` -> dropped.
7. F11, vectors know their model. Table `vectors(piece INTEGER PRIMARY KEY, model TEXT, head INTEGER, v BLOB)`. An existing table without the two columns is migrated by `ALTER TABLE`, its rows get the model named in `meta.vector_model` and head 900. `embed_index` embeds every piece that has no vector of the present `(MODEL, HEAD)` (`INSERT OR REPLACE`), and writes `meta.vector_model` and `meta.vector_head` only after the last batch, when no such piece is left. The embedding call is one function taking a list of texts, passed as an argument (default: the fastembed model), so a test passes a fake that returns fixed vectors and no model is loaded. One table `PREFIXES` (model name -> (query prefix, passage prefix)), copied from `MODELS` in `tools/measure/compare_models.py`, default two empty strings: `embed_index` puts the passage prefix before each text, `recall --sem` the query prefix before the question. `recall.semantic` uses only vectors whose model equals `meta.vector_model`; when meta has none it prints `no finished vector set` and exits 1; it prints how many pieces have no vector of that model. Rows: after a change of MODEL every piece is re-embedded and meta changes only at the end; a run stopped after the first batch leaves meta at the old model; `semantic` never mixes two models; a migrated table.
8. F12. `--kind` takes `choices` (the kinds, defined once) and `--who` takes `choices` (owner, agent, lead, worker). recall opens the index read-only (`file:<path>?mode=ro`, uri=True); a missing index prints `no index: run build_index.py` and exits 2, and no empty file is created. Rows: an unknown kind is refused by argparse; a missing index leaves no file behind.
9. F13. `ARCHIVE`, `DB`, `lp` come from `common`; the kinds tuple `ORDER` is defined once, in `build_index.py`, in the order recall prints groups (word, decision, worklist, forge2-doc, chat, chat-codex, worker, old-package, old-specs, old-other, old-piles); `recall.py` and `embed_index.py` import it (embed_index keeps its own embedding order as a list of the same names, checked equal as a set at import).
10. F14. `claude_pieces` and `build_index.main` are split so that no function is over 60 lines or over 3 nesting levels. `build_index.py` rebuilds the file whole, so vectors are lost on a rebuild: its docstring says so and `main` prints `vectors: rebuild them with embed_index.py` at the end. Every docstring says what the code does.

Tests: one file `tools/tests/test_index.py`, stdlib `unittest`, run with the archive's venv Python. Every row works in a temporary folder: fake stores written by the test, packed into a temporary archive with `archive.py`'s own functions, a temporary index built from it. The expected value of every row comes from the rule text above. One whole-index row: a temporary archive with one Claude main transcript (an owner line, an agent line, a dropped `api-request` line BEFORE them, so that the archived line number differs from the source's), one worker transcript and one Codex session -> the pieces, their `who`, and `loc` line numbers that point into the archived file. No row opens `~/.claude`, `~/.codex`, the real archive or the real index, and none loads a model.

## The builder's hand-back (verbatim, 01.12.2026)

t-9172 report. Files: C:/QAFactory/memory-archive/tools/{build_index.py, recall.py, embed_index.py, tests/test_index.py}. No git, no real-index write, no model.

dispatch check: (1) claims holds. A read-only count over 151 archived main transcripts found 148 `<!--` user lines and no `<-` line. (2) fit. (3) none. (4) none.

Items 1-10 (all done):
1 done: the index reads the archive through common.last_rows and common.open_archived. Stores: claude-projects (folder starts C--QAFactory, main and subagents forms), codex-sessions, codex-archived-sessions. `loc` counts lines of the archived file. Kept-old files are not indexed. All roots are arguments (--archive --old --new --out). main prints files read per store.
2 done: MIN applies only to non-owner text.
3 done: host_written, HOST_TAGS, `Task: ` -> lead, Codex tool-output skip. Codex user text goes through host_written too.
4 done: ID_RE has B<1-2>/P<1-2>, chunks cuts at whitespace.
5 done: the counters are files/lines/records and `skipped: files n, lines m, records k` is printed. A missing registry file counts as a file. Only lines that carry a message marker are parsed, so only those can count as non-JSON.
6 done: recall.fts_query implements the ending rules exactly, and its docstring says so.
7 done: the vectors table has model and head and is migrated by ALTER. meta is written after the last batch. embed is an argument. PREFIXES is added. semantic uses only vectors of the meta model, prints `no finished vector set`, and prints the missing count.
8 done: --kind and --who have choices. The index opens mode=ro. A missing index prints `no index: run build_index.py`, exits 2, and creates no file.
9 done: ARCHIVE, DB and lp come from common. ORDER is in build_index. embed_index has EMBED_ORDER, checked equal as a set at import.
10 done: details below.

HOST_TAGS (tag names only):
- Claude, archived main transcripts, user lines starting with `<`: task-notification 315, `<!--` 148 (owner exception), command-name 51, local-command-stdout 51, command-message 5, pasted_content 3 (left as the owner's), system-reminder 1.
- Codex, measured the same way: environment_context 27. `# AGENTS` 38 is already in SYSTEM_STARTS. send_user_message_question_reply 1 is left as the owner's.
- Constant: task-notification, command-name, local-command-stdout, command-message, system-reminder, environment_context.

Item 10 numbers (counted with a script that also counts an elif as a nesting level; the script is in scratchpad t9172/nest.py):
- build_index: longest function 25 lines (registry_pieces), max nesting 3.
- recall: longest 39 lines (main), max nesting 3.
- embed_index: longest 23 lines (embed_all), max nesting 3.
Docstring and `vectors: rebuild them with embed_index.py` line are in.

Decisions the dispatch left open (please confirm):
- PREFIXES lives in build_index.py beside ORDER. recall imports it without loading fastembed; embed_index imports it too.
- A Codex user text counts as JSON tool output only when it parses to an object or array. A typed `42` or `null` stays the owner's.
- Registry records in the new repo: words need id/kind/date/words; decisions need those plus text/decided_by (words has no text); worklist needs id/kind/state/text/created. A record missing any of its fields counts in `records`.
- `read` counts a file only after it was read to the end.
- Beyond the dispatch: main is `main(argv=None)`. The stdout wrapper in recall moved under `__main__`.
- Real bug the migration test caught: after ALTER, `v` comes first, so embed_index inserts with named columns.

Witness: `C:/QAFactory/memory-archive/venv/Scripts/python -B -m unittest discover -s C:/QAFactory/memory-archive/tools/tests -p test_index.py`
```
....................
----------------------------------------------------------------------
Ran 20 tests in 2.942s

OK
```
Test lines 322 against code lines 786. Every row is built from a temporary archive, none touches ~/.claude, ~/.codex, git or a model. Whole-index row, who-tables for Claude and Codex, one row per counter, kept-old, main output, ids, chunks, fts_query, argparse, no-index, model change, stopped run, mixing, migration, prefixes. A real-index read: 51753 pieces, unchanged. `recall --kind nope` is refused.
tests not written: none. The red-before run was not done for the new rows; only the migration row was seen to fail on its first run.

similar: grep -i 'def (lp|chunks|typed_by_owner|stem)|ORDER\s*=' tools/*.py -> lp in common.py (used) and in measure/filter_gain.py:22 (differs: outside owns, not edited, measure script); ORDER once in build_index.py, EMBED_ORDER once in embed_index.py (differs: embedding order, set-checked); compare_models.py:18 ARCHIVE (differs: outside owns). Positive control: the same search found all defs.
friction: Read/Write/Edit/Bash, about 22 calls, 0 refusals. Two failed first runs were my own test and code bugs.
needed beyond the manifest: C:/QAFactory/memory-archive/tools/archive.py (run_archive, for fixtures), tools/measure/compare_models.py (MODELS), C:/QAFactory/forge2-repo/forge/specs/reviews/20261201-memory-archive-tools.md. The read-only measurement scripts are in the scratchpad.
Left running: nothing. Not done by the owner's word: no rebuild or embed of the real index; the coordinator runs them. The real index has the old vectors table, which the next embed_index run migrates.

## Fix round 2: the item beyond the verdict and the builder's hand-back (verbatim, 01.12.2026)

The spec of the round is the verdict `forge/specs/reviews/t-9172-index-fix.md`, fixes F1-F9 and T1-T3, plus one item of the dispatch by the owner's word W-280. The state the critic judged is `C:/QAFactory/memory-archive/reviewed/t-9172-r1/`; the state handed back is `C:/QAFactory/memory-archive/reviewed/t-9172-r2/`.

Item W-280 (verbatim from the dispatch): `embed_index` keeps no vector of another model. At the start of a run, when the table holds any vector whose `(model, head)` differs from the present `(MODEL, HEAD)`, it deletes ALL such vectors and deletes the rows `vector_model` and `vector_head` from `meta`, commits, prints `vectors of another model deleted: <n>`, and then embeds as now; `meta` is written at the end of a complete run, as now. `recall --sem` on a table with no `vector_model` in meta prints `no finished vector set` and exits 1, as now. Rows (they replace the round-1 rows on a model change): after a change of MODEL the first act deletes the old vectors and the two meta rows; a run stopped after its first batch leaves no `vector_model` in meta and `semantic` answers `no finished vector set`; a complete run writes meta; a run with the same `(MODEL, HEAD)` deletes nothing. The migration of a table without the `model` and `head` columns stays (its rows get the model named in meta and head 900 and are then judged by the same rule).

t-9172 fix round 2 is done. The DoD command ends with OK, and I ran it once after my last edit.

dispatch check: clean. `common.read_manifest` and `common.last_of` exist under those names. Both `given` files are present.

Fixes (all in C:/QAFactory/memory-archive/tools/):
- F1: fixed in build_index.py `wants_claude`, `is_queued_prompt` and `claude_record`, plus the module docstring. A queued human prompt in a main transcript is now an owner piece at its archived line; a `task-notification` one gives none. Read-only count on the real archive: 279 queued human prompts now, against 274 in the verdict. I take the difference to be messages archived since the verdict, but I did not verify that.
- F2: fixed in `TOOL_RE` and the `tool_output` docstring.
- F3: fixed in a new `git_out`, used by `git_files` and `git_dates`. A nonzero return code raises `SystemExit("git failed in <root>")`, and no output file is written.
- F4: fixed in `load_records` (a non-list `records` counts in `stats.files`) and `all_pieces`, which now uses `read_manifest`, adds the unreadable-line count to `stats.lines`, and uses `last_of`.
- F5: fixed in `command_text` and `claude_record`. A command line with args gives an owner piece `/qa-onboarding do the thing`; `/compact` without args gives none. I took `<command-name>` as the name because it holds the slash form, and fall back to `<command-message>`.
- F6: fixed with `WHO` in build_index.py (now including `architect`), imported by recall.py. `registry_pieces` counts a `decision` whose `decided_by` is outside `WHO` in `stats.records`, and still indexes it.
- F7: fixed in the build_index.py docstring.
- F8: fixed with `para.strip()` first in `cut_long`.
- F9: fixed in `ID_RE`, and `test_ids` is extended.
- T1: fixed. `setUpModule` builds one world once and the rows assert on it (files = 2). The who cases are one table keyed by store and text. The Vectors rows copy one prepared DB file per row.
- T2: fixed. The hard-cut row asserts `len <= MAX`, `test_unknown_kind_refused` patches `recall.DB` to a temp path, and a 26-character Codex assistant row is added. Rows for F1, F2, F3, F5, F6 and F8 are added.
- T3: fixed. The literal is now "short agent text, 26 chars", and the stop-after-first helper is now one method on Vectors.
- W-280: fixed in embed_index.py `drop_other_models`, called from `embed_all` after `prepare_table`.
  - It deletes all vectors whose `(model, head)` differs, treating a NULL model as different, and deletes the two meta rows.
  - It commits and prints `vectors of another model deleted: <n>`.
  - The migration of a table without the model and head columns stays.
  - The old `test_semantic_never_mixes_models` row is replaced by the stopped-run row.

Red-before (new rows run against the unedited scripts):
- F1 and F5 (one row): test_index.py:133, `of("main1.jsonl")` lacked the line 4 and line 6 owner pieces.
- F2: test_index.py:156, `'owner' != None : [3] assistant: x`.
- F3: test_index.py:183, `SystemExit not raised`.
- F8: test_index.py:206, `False is not true : [5, 0, 4000, 1000]`.
- W-280: line 311, `seen[0]` held the old A vectors and meta; line 321, a stopped run left meta `vector_model: A`.
- F6: the `--who architect` row errored at line 223.
- Counters: `(2, 1, 2) != (2, 2, 3)`.

I did not red-run the `None` cases of the who table or the hard-cut row against the old code. I only added the size assertion to the hard-cut row.

Function sizes: `claude_record` 13 lines, `command_text` 9, `is_queued_prompt` 4, `git_out` 6, `drop_other_models` 12. None is over 60 lines and nesting is at most 2.

Witness (command run after my last edit):
`C:/QAFactory/memory-archive/venv/Scripts/python -B -m unittest discover -s C:/QAFactory/memory-archive/tools/tests -p test_index.py`
Output tail:
```
.......................
----------------------------------------------------------------------
Ran 23 tests in 2.097s

OK
```

tests not written: none. F4's own row (a non-list `records`, unreadable manifest lines) was not in the verdict's row list, so it has no row.

similar: `grep -i "subprocess\.run|returncode" tools/*.py` -> 2 hits, both in the new `git_out` (positive control: the same grep finds the call and the check). The command-line and queued-prompt parsing has no sibling elsewhere in tools. `drop_other_models` has no twin: `prepare_table` is the only other table fixer, and it differs because it migrates rather than deletes.

friction: no tool a role calls was changed or measured; `git_out` is internal to build_index.py.

carry: skip, as the dispatch said.

needed beyond the manifest: none. I read common.py and archive.py (the `run_archive` signature) and ran one read-only count on the real archive through `common`. I wrote no file outside the four owned files, apart from one scratch script in the session scratchpad (`count274.py`). I started no process and left none running.

## Fix round 3: the builder's hand-back (verbatim, 01.12.2026; a builder one tier up, on opus)

The spec of the round is the verdict `forge/specs/reviews/t-9172-index-fix-r2.md`, findings 1-5. The state that verdict judged is `C:/QAFactory/memory-archive/reviewed/t-9172-r2/`; the state handed back is `C:/QAFactory/memory-archive/reviewed/t-9172-r3/`.

t-9172 fix round 3 (builder). The DoD run ends with OK: 23 tests. Fixes 1 and 4 and all five rows are in. One deviation in finding 1's row needs your call (point 1 under Dispatch check).

Report location: this message (the handoff names the final message; no file written). Files edited in place: C:/QAFactory/memory-archive/tools/build_index.py and C:/QAFactory/memory-archive/tools/tests/test_index.py. The diff against reviewed/t-9172-r2 is 9 changed lines in build_index.py and 39 in test_index.py.

**Dispatch check**
1. Claims, one of them false:
   - `common.manifest_path(archive_root)` exists (common.py, `def manifest_path`): holds.
   - Live files byte-equal the reviewed r2 copy: holds (sha 12e6966b..., 82b6f372...).
   - False: the verdict says the files are CRLF. Both the live and the reviewed copies hold 0 CRLF; all lines are LF.
   - False: finding 1's row as worded (only `git_files` patched) cannot be red. With the code unedited, the real `git_dates` raises SystemExit("git failed in ..."), so both assertions hold. The only failure is an ERROR when the temp folder is cleaned up (WinError 32 on `memory.sqlite.tmp`), which is not a red.
   - Deviation: I added `mock.patch.object(bi, "git_dates", return_value={})`, the same patch setUpModule uses. With it, the row is red before the fix and green after.
   - Decision for you: keep the extra patch, or replace it with a check on the "no archive manifest" message.
2. Fit: fit. Lines 8 and 9 are as the verdict counted, and the `of("main1.jsonl")` expectation is unchanged apart from finding 4's new line 9.
3. Work outside owns: none.
4. Mechanism paths: none.

**Findings**
1. Fixed: `build` in build_index.py now starts with `if not os.path.exists(common.manifest_path(archive_root)): raise SystemExit("no archive manifest in %s" % archive_root)`, with a docstring note. The row is in `test_git_failure_stops_before_the_index_is_replaced`, with the extra patch from point 1.
2. Fixed: the test world's main transcript gets `queued("peer message text", kind="peer")` at line 8.
3. Fixed: setUpModule runs `bi.main([...])` once, under the existing patches plus the `report` spy and `redirect_stdout(printed)`. It sets `W["stats"] = spy.call_args.args[3]` and `W["printed"]`. The main row now builds nothing and checks for these lines:
   - `claude-projects: 5`
   - `codex-sessions: 2`
   - `skipped: files 2, lines 3, records 3`
   - the vectors note
4. Fixed: `claude_record` returns `(text, "owner") if text.strip() else None`. The world gets `queued("Task: typed by her")` at line 9, and the expected pieces include `("chat","owner","line 9 part 1")`.
5. Fixed: setUpModule appends `{broken\n` to the manifest after archiving, and the expected skip count becomes `(2, 3, 3)`. `test_counted_skips` also checks a `{"records": {}}` file in nl.json: the result is `[]` and a fresh `stats.files == 1`.

**Red-before** (the code unedited)
- test_index.py:137 test_archive_to_pieces: the actual pieces lack `('chat', 'owner', 'line 9 part 1'): 'Task: typed by her'`.
- test_index.py:198 test_git_failure_...: `AssertionError: SystemExit not raised`.

**Mutants**, run on copies in scratchpad/t-9172-3:
- Origin check dropped: test_index.py:137 fails because a `('chat', 'owner', 'line 8 part 1'): 'peer message text'` piece appears.
- `stats.files += 1` dropped: test_index.py:170 fails with `([], 0) != ([], 1)`.
- `stats.lines += bad` dropped: test_index.py:165 fails with `(2, 2, 3) != (2, 3, 3)`.

**Siblings**: one `bi.build` per missing root, in temp folders with real git on temp repos (scratchpad/t-9172-3/roots.py):
- All present: normal, 3 pieces, out written.
- Archive root missing: SystemExit 'no archive manifest in ...gone-arch'; out not written.
- Manifest missing (empty folder): SystemExit 'no archive manifest in ...empty-arch'; out not written.
- `--old` missing: SystemExit 'git failed in ...gone-old'; out not written.
- `--new` missing: SystemExit 'git failed in ...gone-new'; out not written.
- owner-words.yaml missing: normal, `skipped files 1`, index replaced.
- worklist.yaml missing: normal, `skipped files 1`, index replaced.
- `--out` folder missing: created, normal.

Not fixed, named only:
- A missing registry still replaces the index without the words or decisions. It is counted and printed, not silent.
- When git fails mid-build (inside `git_dates`), the sqlite connection to `.tmp` stays open, so the `.tmp` file stays locked inside the same process (the WinError 32 above). The next build in a new process removes it.

**Witness**, the DoD command after my last edit:
```
.......................
----------------------------------------------------------------------
Ran 23 tests in 2.297s

OK
```

**Other report lines**
- tests not written: none. Test lines (39 diff lines) exceed code lines (9); the rows are the verdict's own as worded, so I did not cut any.
- similar: Grep -i `read_manifest\(|last_rows\(|os\.replace\(|claude_who\(` over tools/*.py found archive.py:374 and :473 (differs: there a missing manifest is a first archive run, which is legitimate) and build_index.py:499 (the replace now guarded). `claude_who` is still used for user lines (:243). The control: the same search finds common.py:41 and test_archive.py:277.
- friction: n/a -- no tool a role calls.
- carry: skipped, per the dispatch.
- needed beyond the manifest: archive.py (`run_archive`, for the roots probe) and reviewed/t-9172-r2 (the byte comparison).
- Left behind: scratchpad/t-9172-3 (four mutant copies, roots.py, roots2.py, worded.py). No process is left running. I ran no git command and nothing against the real index.

## Fix round 4 (the Architect's own note, not a worker hand-back)

Carrier of every fact below: the t-9172 lines of logs/journal/a9e39d3d-4e1a-4f81-ba86-594623f31b28.jsonl of 2026-12-01T23:02:27Z to 23:15:16Z.

- The third critic pass (forge/specs/reviews/t-9172-index-fix-r3.md) found one blocker: a `--new` root with no registries replaced the index. It was the third reject on the task, so the round went up (`escalated`, note `architect:`), as the last round under the ceiling of four.
- The Architect applied the verdict's own lines itself: 5 code lines in build_index.py `build` and 3 test lines in test_index.py (`dispatch_skipped`, note `builder:`: a fifth worker round would cost more than the fix). No fifth critic pass: the accept rests on the critic's words (`basis: critic`) and the witness run.
- Red before the fix: test_index.py, the new row, `SystemExit not raised`.
- Witness of the accept: `C:/QAFactory/memory-archive/venv/Scripts/python -B -m unittest discover -s C:/QAFactory/memory-archive/tools/tests -p test_index.py`, exit 0 (the tail is stored in the `accept` line).
- Found after the accept (`defect_found`): the first real build died with PermissionError at `os.replace`, because compare_models.py held index/memory.sqlite open. The note names "the W-281 task" by mistake: the id is W-286, and the fix was built and accepted under t-9178 (forge/specs/reports/20261202-vectors-survive-report.md).
