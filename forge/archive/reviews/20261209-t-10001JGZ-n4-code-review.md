# Code review t-10002JGZ: w/t-10001JGZ at bbf26c4, node N4 (check_coverage on the store, plan.json write guard)

Spec: node N4 of forge/specs/drafts/20261209-one-tracker-p1-3-draft.md minus The run, F5, F6 as ruled; builder dispatch hdr23. Diff 2d1b75a..bbf26c4, 3 files, +106/-29.

## Verdict lines

- check_coverage.py::verify: fit_with_fixes -- every spec edge is in the code, and on a scratch import it reproduces the builder's witness. Its owner-words reader duplicates words.read_registry (fix 1).
- serve.py::change guard: fit -- it sits right before `save(plan)`, only position, milestones and non-L priority reach it, it fires on any milestone record, and plan.json is not written on a refusal.
- tests (Q5): fit_with_fixes -- the two rows the spec asks for are written. Two load-bearing behaviours have no killing row: "the guard fires ONLY with a milestone record" and "a duplicate key outside the expected set is red" (fixes 2, 3).
- spec fit: fit -- every edge of the dispatch was checked (spot-checks below).
- deviation (open records without feature as an info line): fit -- it is not a deviation, see the opinion.
- one road: fit -- no language, project or case branch. check_coverage now reaches the store through the one reader.
- factory node: n/a -- not a factory node (spec s1: no factory/ path).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the owner-words reader is re-implemented (fix 1). The guard's raw store read repeats serve.py:61; convergence is node N5 (spec N5: "DELETE save, PLAN, N4's guard"). Grepped: `read_registry(`, `owner-words.yaml`, `STORE.read_bytes` over forge/*.py.
- CODE QUALITY: fit -- verify() is 46 lines with 2 nesting levels. No dead branch, and the one result is read (`return line`, read by the test). No lying name: "open records" means `state not in words.CLOSED`, the same as worklist.py check's `open records without title_ru` info line.
- architecture / VARIETY: fit -- the commit names I2, I7, I8. I2 producer/reader: check_coverage reads through worklist.read_store/load_rows/is_queued and no longer does `from serve import` (checked by grep). The guard blocks only a stage that has migrated, and its text names the road. VARIETY: spec s1 `variety: none`, and I agree (a forge tool).
- class completeness: siblings axis 1 (one store reader) walked. check_coverage is converted. serve.py::snapshot (serve.py:61) and the guard still read the store raw; both are N5's owns by name, so the convergence is already a node. The neighbour in the same file, the owner-words read, is fix 1.
- probe: none -- no mutation runner with `--root` exists in forge 2 (critic.md: "tool: none yet"). The two surviving mutants in fixes 2 and 3 were traced by hand, not run.
- hygiene: fit -- no CRLF in the 3 files, before or after (grep -c on `\r`: 0/0).

## Findings

1. forge/board/check_coverage.py:39-44 -- fix before merge, not a blocker. The diff rewrote this read (`serve.WORDS` became a built path `forge / "owner-words.yaml"`) and now imports `words`. Yet it parses the registry with raw `json.loads`, while words.py:105 `read_registry(root)` is the registry's one reader: it returns a named error and never a half-read registry, and answers.py:25 uses it. Failure scenario: a registry line that is not UTF-8 gives a bare UnicodeDecodeError traceback here, where read_registry names `forge/owner-words.yaml:<line>`. Fix: `wordbook, werr = words.read_registry(str(root)); assert wordbook is not None and not werr, werr`. Keep the superseded loop as it is: it also takes a list form; the registry today holds 75 str and 429 none.
2. forge/tests/test_serve.py:98-115 -- fix before merge. No row kills the mutant `if any(...)` -> `if True` at serve.py:214. Trace: all three refusals still raise, and the L priority and the answer both return before the guard. No other row of the file reaches `save(plan)`: the one L priority row returns at the owner-set branch. So the edge "fires only with a milestone record" is unguarded, and an always-on guard would freeze the board before the import. Fix, in the same test with no new world: first call `pane(...)` with `[rec("L-9KQZ")]` only, then `serve.change({"action": "position", "id": "T1", "position": 2, ...})` and assert that plan.json's bytes changed and that `tasks[1]["id"] == "T1"`. Then write the milestone store and run the existing table.
3. forge/tests/test_serve.py:150-151 -- fix before merge (the builder's own note confirms it). The "second A1" row fails at the first assert (`lookup["A1"] == 2` -> "Missing or duplicated source keys: ['A1']"), so check_coverage.py:37-38 (`Keys duplicated in the store`) can be deleted and the row stays green. This is the only door for a duplicate of a non-expected key: the 155 imported keys are old card ids like `B11` or `t-...`, and milestone keys like `phase-1` are outside `expected`. Line 23 (`Duplicate record ID`, an edge of the dispatch) has no row either. Fix: after the green world (line 153), `store(green + [make("L-1CC", key="X9"), make("L-1DD", key="X9")])` -> `match="Keys duplicated in the store"`; `store(green + [green[2]])` -> `match="Duplicate record ID"`. render does not refuse duplicates (worklist.py:94).
4. For the Lead, against the spec (not the builder): the F5 premise does not reproduce. C3 calls the 13 keys "spec cards absent from the board", but all 13 are DUPLICATED, not missing. 12 have their own card, e.g. A1 is L-342SGR keyed `A1`, and are also refs of L-317SGR (key `A26`). C3-2 sits in two records' refs. As a result, phase 1a's door `add --kind build --key A1` refuses: "key 'A1' is a record id or another record's key". Also, the DoD "red on the 13 keys only" holds only because verify() stops at its first assert. Past it, on the same scratch store, `Unlinked decision records` is red for 15 W ids (W-459HOU..W-475JGZ). The import did not cause this: plan.json ownerIds and store owner_ids are the same 323 ids, so it was red before too. Proposed node, owner the Lead's tier: rework phase 1a as "drop or keep the 13 refs on A26" plus "link the 15 W records", and restate The run's DoD as both reds. The decision is the Lead's.

## Deviation opinion

The builder calls "open records without feature is an info line, not a red" a deviation. It is not one. N4 asks for "a line of open records without feature (C4)", and C4 says the line *replaces* a tautological check. Spec s2 makes an absent `feature` legal ("pseudo-epic 'Без эпика'"). A red would fire on legal data, e.g. L-215HOU and L-219HOU (in_work, no card, E2), which is 2 on the scratch store. The info line is correct and needs no change.

## Seam and class notes

- serve.py: one hunk of 3 lines, additive, right before `save(plan)`. Nothing else is reordered. N5 must delete this guard together with `save` and `PLAN` (spec N5).
- check_coverage.py: `verify(root)` now returns its line and takes a root. README (by hand) still describes the old run; per spec s5 that is N5's.
- The guard reads `json.loads(STORE.read_bytes())`, the same raw form as serve.py:61. It adds no new reader form to serve, and N5 converges both.

## Spot-checks

- Witness re-run on a scratch clone at bbf26c4 (/tmp/claude-0/s/162320899550/scratchpad/t-10002JGZ-1/tree), never the real store. Before the import, red on every key (positive control). dry-run: `column parity 367/367`. Import done; `worklist.py check` printed info only. check_coverage: `Missing or duplicated source keys: ['C4-1', 'C4-3', 'C4-6', 'C4-7', 'A1', 'A3', 'A12', 'C3-1', 'C3-2', 'C3-3', 'C3-5', 'C3-8', 'A36']`. This matches the builder's claim.
- The rest of verify() on real data: a scratch-only copy (cc_scratch.py, in the clone) with the first two asserts turned into prints reached the end: `374 queue records, 86 canonical specs, 17 phases, 338 decision records with open fields, 2 open records without feature`. Features, milestone keys, phase-n and doc/ref files are all green on the imported store.
- `Фаза n` homes: 17 task refs in plan.json carry them, and milestones carry no refs (`[]`). Taking ref ids only from queue records therefore loses nothing.
- No `from serve` in check_coverage (diff line removed; grep in the tree: 0, control `import worklist`: 1).
- Guard order: each validation error is raised before the guard, the guard comes before `save`, and plan bytes are asserted equal in the test.

## Trail

Read: CLAUDE.md; .claude/agents/critic.md; hdr24, hdr23; n4.diff whole; the draft's r2, C3/C4, s1, s2, N3, N4, s4, s5, F5/F6, s7; serve.py:150-216 and imports; test_serve.py:1-95; worklist.py read_store, sealed_store, load_rows, milestone_order, queue_key, is_queued, render, check's no_title line; words.py:73, 96-125.
Commands (verbatim tails):
- `git status --porcelain` in /home/user/wt/t-10001JGZ: empty; HEAD bbf26c4.
- scratch: `git clone --no-checkout` of the tree, `checkout bbf26c4`; `import-board --dry-run` -> `cards 367: updated 212, created 155; records without card 7 (...); milestones 20; column parity 367/367`; the real import (same line); `worklist.py check` -> `open records without title_ru: 2`; check_coverage -> the 13-key line above.
- scratch `add --kind build --key A1 ...` -> `refused: key 'A1' is a record id or another record's key` (also A3, A12, A36).
- scratch store query: each of the 13 keys = an own key plus a ref in A26 (C3-2: two refs); plan ownerIds 323 = store owner_ids 323, difference `set()`.
- registry supersedes types: `Counter({'NoneType': 429, 'str': 75})`.
- control run, once: `python -B -m pytest forge/tests/test_serve.py -q` -> `7 passed in 0.49s`.
