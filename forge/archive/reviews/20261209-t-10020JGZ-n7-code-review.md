# Code review t-10022JGZ: N7 of the one-tracker phase 4 draft (builder t-10020JGZ)

Reviewed: head a950e2b on w/t-10020JGZ, base 483b8d7, worktree /home/user/wt/t-10020JGZ. Spec: forge/specs/drafts/20261209-one-tracker-p4-draft.md, N7, E17-E21, section 8, F9 (b).

## Verdict lines

- N7 diff (worklist.py, words.py, answers.py, test_worklist.py, rename): fit_with_fixes -- every spec bullet and edge is met; two fixes that do not block (F1 stale docstring, F3 commit-message axis/tier lines); F2 is a spec witness claim that does not reproduce
- byte check (E17, I11): fit -- `git show ba28d47ef877:forge/board/plan.json | sha256sum`, the archive file and `git show 483b8d7:forge/board/plan.json` all print 18f6fe5f6b925778749e8ca9ccfd8b724fc29e0167aa81ed4b9ba85950190ff2; `--name-status -M` prints `R100`
- `--doc` (K-k, I13, axis 1): fit -- add and set both go through plain_values -> doc_problem (worklist.py:721-727); the stored-record check uses the same doc_problem (worklist.py:1174); MERGE_RULES has `doc` (worklist.py:1353); `none` drops it through apply_plain like owner_ids
- import-board retirement (F11): fit -- every deleted name had callers only inside the import chain; `copy` and change_field's `note` were callerless after it
- words.py K-j: fit -- one-line change; words.py check at base vs head differs only by the 32 `forge/board/plan.json` listed lines and the citation count (E27)
- Tests (Q5): fit -- test_set_doc and test_carried_after_import_board are the spec's two rows at the door; no duplicate row; the file shrinks by 97 lines; both files ran in 12.45 s
- class completeness: axis 1 (one road for one action) walked: writers of `doc` are add and set through plain_values (one road), plus record_problems as the reader-side check; serve.py and owner-set write no doc (grep); neighbours in the same artifact: apply_plain's drop list, the usage docstring, the store_true tuple (`--dry-run` gone, 0 hits of `dry_run`), MERGE_RULES -- all follow
- DUPLICATION AND CONSISTENCY: none found: grepped `doc_problem|"doc"` and `"none"` over worklist.py; the new code reuses doc_problem (worklist.py:1129) and the owner_ids drop road (apply_plain); `== "none"` matches --milestones (worklist.py:535), not owner_ids' `.strip()` (worklist.py:692) -- either is in-tree, no finding
- CODE QUALITY: F1 (stale docstring, worklist.py:739); no new function; plain_values grows to 29 lines, nesting 2; no dead branch, no unread result
- ONE ROAD: fit -- no language, project or case branch; the change is forge-only
- factory node: n/a -- section 1 says not a factory node (no factory/ path)
- VARIETY: fit -- an unknown `--doc` shape is refused with a named text and store bytes unchanged (measured below); no stage blocks, no silent default
- Architecture (AR-n): none touched -- save, seal and the owner-value rules are unchanged in the diff; the spec's section 1 says `factory/ invariants touched: none`; the commit names none, consistent
- ratchets: no exclusion row, no ratchet row raised in the diff; CI not run (branch not on origin: `git ls-remote --heads origin w/t-10020JGZ` 0 lines; control `... origin main` 1 line)
- probe: none -- no mutation runner with `--root` in forge 2 (`ls forge/tools` 19 files, no mutat/probe name, no `outcome:` text; control `trim.py`, `worklist.py` listed); mutants reasoned in Spot-checks instead

## Findings

F1. worklist.py:739, apply_plain's docstring still says "an owner_ids of None (`none`) drops the field" while the body (worklist.py:740-743) now drops `doc` too. Scenario: a reader adding a third droppable field reads the docstring as the whole contract and misses `doc`. Fix: `"""Write the checked plain values; an owner_ids or doc of None (`none`) drops the field."""`. Severity: fix before merge, does not block (code quality, one line).

F2. The spec's DoD line "row 78 'only forge/worklist.yaml is skipped' witnesses K-j" (and the builder's deviation note) does not reproduce: test_words.py:78 judges `forge/COORDINATOR.md`; a mutant restoring `rel not in (WORKLIST, "forge/board/plan.json")` at words.py:259 leaves that row green (traced: COORDINATOR.md is in neither tuple). The mutant is equivalent in the live tree (no file at forge/board/plan.json; forge/archive is skipped), so no row is owed (Q5: an exemption on an unreachable path). Fix: none in code; the Lead's acceptance note reads `K-j: no row -- the exemption names a path no live file holds`. Class: spec. Does not block.

F3. Commit a950e2b carries `axis 1: n/a -- ... no new gate or tool` and `tier: builder`. K-k is a machine check (COORDINATOR, Cost of a mechanism: Recognition names a check); the dispatch's siblings line says axis 1 applies and is covered (add and set one road with doc_problem in record_problems), and the rule wants `tier: <model>` with a Lead-tier binding on a mechanism path. Fix: the merge (or squash) message the Lead writes carries `axis 1: covered -- --doc on add and set through plain_values/doc_problem, record_problems reads the same doc_problem` and `tier: <model>`. Does not block (tool: none yet, B16; the Lead commits).

## Seam and class notes

- Store set deviation: the spec's N7 bullet "Store, same PR: ... set L-394JGZ --doc specs/20261209-one-work-tracker-plan.md" is not in the diff; the dispatch makes it the Lead's after merge (E21). Measured on a scratch tree of a950e2b: the set prints `set L-394JGZ`, check_coverage then prints `376 queue records, ...` (no assertion), `worklist.py check` exits 0. Until then `check_coverage.py` asserts `('L-394JGZ', 'board/plan.json')` in the tree; no CI job runs it on the real repo (grep `check_coverage` over .github and forge/ci-jobs.json 0; control: forge/tests hits in test_serve.py and test_worklist.py). Executor: the Lead (dispatch).
- words.py: one line at words.py:259; N9 edits words.py next -- additive, nothing reordered. answers.py: one comment line above BOARD_ANSWER (spec text verbatim).
- forge/refs.json:183 names import-board in a historical reason: prose, unchanged (section 3: archive/prose unchanged).

## Spot-checks

- Edge: --doc refusals leave store bytes unchanged. Run on a scratch copy of a950e2b, store sha256 f3e2ef5b... before and after six `set L-394JGZ --doc` calls: `/x`, `forge/x`, `a/../x` -> `refused: doc '...' is not relative to forge/`; 201 chars, `a\b`, `` (empty) -> `refused: doc is not a path of 1-200 characters`. Then `--doc none` drops the field (read back: `'doc' in r` False).
- Edge: `import-board` -> `worklist.py: error: argument cmd: invalid choice: 'import-board'` (argparse exit 2).
- Edge: a done record carrying plan.json@sha passes check: test_carried_after_import_board through `check`; record_problems row test_worklist.py:1008 is the unit twin, the new row is the door (not a duplicate).
- Grep `(?i)plan\.json` over forge/ glob `*.py` at head: worklist.py 2 (:58 comment, :1183 text), answers.py 1 (:8), test_worklist.py 3 (:1007, :1009, :1056, all `carried` values -- :1009 holds one good and one bad-shape value), nothing else. Within the DoD's "at most 3". Control `(?i)BOOT\.md` same glob: 52 hits in 8 files.
- Deleted helpers callerless: base tree grep of the 13 names (PLAN_REL ... cmd_import_board) over *.py/*.js/*.json outside forge/archive: 27 hits, all forge/tools/worklist.py; control `queue_rank` finds serve.py and test_worklist.py. KEPT names live: column_of (serve.py:101, test_worklist.py:273), queue_rank (serve.py:91), git (9 calls), new_record (cmd_add). change_field: 3 callers at head, none passed `note` at base except the 4 import calls; `copy.` 0 at head, 2 at base, both in import code.
- Reasoned mutants on test_set_doc: dropping `doc` from apply_plain's pop loop -> `set --doc none` keeps the doc -> row 3 red; dropping the `..` split in doc_problem -> `a/../x` stored -> refusal row red; `len > 200` -> `>= 202` -> 201 row red. The add-path refusal asserts code and bytes only; add and set share plain_values, so no add-only mutant exists besides the parser row, which box.add with `--doc` (row 1, `assert code == 0`) kills.
- Builder deviations: change_field `note` and `import copy` callerless (confirmed above); test_words.py untouched (see F2); "assertion reworded": the refusal rows assert `out.startswith("refused: doc ")`, which both doc_problem texts satisfy -- acceptable.
- CRLF: worklist.py has none at base or head (`grep -c $'\r'` 0 and 0). Commit message Cyrillic: 0 characters (python count).

## Trail

Read: the p4 draft sections 0-5 (main checkout); `git diff -M 483b8d7 a950e2b` for worklist.py, words.py, answers.py, test_worklist.py; worklist.py:689-903, 1129-1135, 1174, 1353; test_worklist.py:49-97, 1000-1011, 1035-1059; test_words.py:78; forge/siblings.md axis 1; forge/COORDINATOR.md Cost of a mechanism.

Runs (verbatim tails):
- `git diff -M --name-status 483b8d7 a950e2b` -> `R100 forge/board/plan.json forge/archive/20261209-board-plan.json`, `M` x4.
- the three sha256 commands -> `18f6fe5f6b925778749e8ca9ccfd8b724fc29e0167aa81ed4b9ba85950190ff2` each (ba28d47 also from the main checkout).
- `python -B -m pytest forge/tests/test_worklist.py forge/tests/test_words.py -q` in the worktree (status clean before) -> `318 passed in 12.45s`.
- `python -B forge/tools/worklist.py check` -> exit 0, `No base: owner-value and history rules not judged`.
- `python -B forge/board/check_coverage.py` -> `AssertionError: ('L-394JGZ', 'board/plan.json')` (expected, E21); base tree: prints its line.
- `python -B forge/tools/words.py check` head exit 0, base exit 0; diff: citations 1478 -> 1050 and 32 `listed: forge/board/plan.json:...` lines gone.
- `python -B forge/tools/refs.py check` -> `refs: green`.
- scratch trees: scratchpad/t-10022JGZ-1/base and /head (`git archive`), the --doc scenario above.
