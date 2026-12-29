# Build report: N1 of the shared spend page (t-11573ZSB)

Branch `w/t-11573ZSB`, worktree C:/QAFactory/forge2-wt/t-11573ZSB, commits `e3eda3988` (code and tests) and `2fefb43f1` (one test file, lint fix).

## dispatch check: clean

1. Claims: no claim about the code found false (`memory.memory_dir`, `journal.take_lock`, `write_atomic` are as named).
2. Fit: the test rows and `test_spend.py` fit. One silent edge, settled by the simplest choice: section 3 item 7 against item 6 (choice 2 below).
3. Outside owns: none. No `readers:` line. Search `spend.(Reader|group_of|collect|Totals|cloud|priced|build|shape|read_codex)` and `import spend` over forge and .claude `*.py`: only `forge/tests/test_spend.py`.
4. `mechanism:` line: not printed. Mechanism paths touched (`dispatch.mechanism_paths`), all in `e3eda3988`: forge/tools/spend_counts.py, forge/tools/spend.py, forge/mechanisms.json, forge/TESTING.md.

## Plan

| Item of section 3 | State | Files |
|---|---|---|
| 1, 2 store and folder check | DONE | spend_counts.py |
| 3-8 per conversation, only what changed, lost transcripts | DONE | spend.py |
| 9-12 merge, groups, journal, prices | DONE | both |
| 13-15 locks, titles, `count`, `page_file`, `main`, output lines | DONE | spend.py |
| page data contract (`rows[i][11]`, `top[i][8]`, `devices`) | DONE | spend.py |
| test rows | DONE | test_spend_counts.py, test_spend.py |
| mechanisms row, two Layer-3 lines | DONE | mechanisms.json, TESTING.md |

## Effect claimed and its witness

- `python -B -m pytest forge/tests/test_spend.py forge/tests/test_spend_counts.py -q`: `48 passed in 8.79s`, after the last edit.
- `python -B forge/tools/ci.py --local --head HEAD` on `2fefb43f1`: exit 0, `not built: 0`, no `failed:` line. The first run on `e3eda3988` said `failed: lint, suppress` (a `noqa` in the new test file); fixed by the second commit. Go rows and others marked `local: false` are not run here.
- Old tool against new with an empty store, scratch transcripts in a temp home (12 conversations, workers, a fork, cut lines, one Codex file): 77 rows equal; 41 (day, model) sums equal; files, replies, damaged `(20, 123, 12)` both; facts of 13 sessions equal. Differs: the sum of `cats` 6435731 old, 6435734 new (rounding per conversation); `outs` equal.
- Red-before probes on a copy of forge/ in temp: 8 mutations, each made `test_spend_counts.py` red (no ids filled; no keep-old rule; no `short` flag; everything reread; model not cleaned; `choose` reversed; no after-tomorrow rule; `shared/` read with no setting).

Not proven: nothing ran on the real `~/.forge` or real transcripts (the Lead's acceptance); run time and size of a counts file not measured; Linux not run; two processes at once only by a held lock in one process; the page's template ignores the new fields until N2.

## Size

Added lines: spend_counts.py 253, spend.py 276 (59 removed), tests 229. Branch test lines are below code lines. The estimate was 240 code and 170 test lines. Why over: the form checks of counts and state files, the reading of `shared/`, building a record and pouring it back, the sibling Codex road and docstrings; part of the spend.py count is moved blocks (`sid_of`, `add_record`). Tests are over by the edge rows for limits (name lengths, reserved device name, setting).

Complexity (`crap_ratchet.py --local --list`), highest: `pour` 16, `read_own` 16, `add_record` 15, `sound` 15; limit 20.

## Choices made where the spec is open, and deviations

1. A state entry carries `empty`, so a conversation with no counted reply is not read again every run.
2. A state entry carries `short` once old counts were kept over a smaller new count. Without it a later change of the rates table rereads the conversation with the same files and shrinks it (item 6 against item 7). With new content in the files the new count is taken, as item 7 says.
3. `setting.json` is unsound for `spend.py` when it is no JSON object or `device` is not `[\w-]{1,40}`; `repository` is not judged here (N3).
4. `choose`, last tie: the smallest device name.
5. An unsound file in the copy of this device's own folder counts as unread for this device.
6. Line 2 `files` counts the transcripts noted in the state, kept conversations included; line 3 `kept` includes empty ones; line 4 lists this computer too.
7. `cloud()` compares the store's name of a journal session, so a session id over 80 characters is not counted twice.
8. `spend.count` collides with the imported `usage_line.count`, now imported as `whole`.
9. `page_file(root)` only names the path; it builds nothing.

## Residuals

- A transcript that cannot be opened while its conversation is reread gives a smaller or empty count (an empty one removes the own counts file); it stays until the file changes. The old tool recovered on the next run.
- A worker file kept beside its session by an old host has its first line opened on every run, to learn its conversation.
- A change of a worker's `.meta.json` alone does not make its conversation read again (the signature is over transcripts, as the spec says).

## Duties

- edges: 1-15 as section 3; 16 needs no code (one home folder). Tests touch 1-4, 7-9, 12, 13, 15; 5, 6, 10, 11, 14, 16 have no test of their own.
- carry: L-739ZSB -- none
- docs: none -- N2 writes forge/docs/spend.md
- siblings: the Codex reader takes the same road (sig, record, cleaned model); journal cloud rows get device null.
- similar: `Grep "def (read_json|read_state|load|choose|sound|lock|save)\b|hashlib.sha256\(|platform.node"` over forge `*.py` (positive control: it finds the new functions) -> `spend.read_json`, `memory.read_state`, `band.load_state`, `product_docs.sound`, other sha256 users; each: differs (other forms or contracts: `spend_counts.load` retries and returns None; the state forms are not shared). Locks and atomic writes reused (`journal.take_lock`, `memory.write_atomic`, `memory.memory_dir`).
- friction: n/a -- no tool a role calls
- new config keys: none in project.json. The per-computer `~/.forge/spend/setting.json` key `device` (default: the computer's name) is read; `repository` is N3's.
- Needed from integration: none.
- Read beyond `given`: forge/project/ROLES.md, forge/mechanisms.json, forge/ci-jobs.json, forge/budgets.json, `dispatch.mechanism_paths`.
- Loops left running: none started that is unbounded; my two wait loops had caps.
- snag: `ci.py --local` runs longer than the 180 s a foreground call holds here -> a wait per commit -> run it in the background from the start.
