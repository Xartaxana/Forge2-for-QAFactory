# Critic verdict t-2123 part 2: card B15 carry.py (late, dropped, waiting, unplaced, themes, same as, deferred, --source-root)

tier: claude-opus-5-5
diff: `git diff 1f01f69 9606207 -- forge/tools/carry.py forge/tests/test_carry.py`; card: part6 `### B15` at 9606207.

carry.py part 2: blocker -- finding 1 (an unknown reads green in check (4)); failure_class: capability
tests: fit_with_fixes -- rows quote the card's texts, views assert whole output (no exit-0-only row); my mutant p4 survived (finding 7)
K9: fit -- test_views[dropped-True-...]: `gates:` / `topic not set:` groups, reason and decider
K15: fit -- test_late: `late: A1 -- XX-1`, `late since HEAD: A1 -- XX-4`, `none built`, `state not judged: A2`, `--since nope` exit 2
K17: fit_with_fixes -- test_ledgers K17 battery (theme absent, no verdict, two themes, changed, split one part); findings 2, 5
K19: fit_with_fixes -- test_ledgers same-as rows (one hop green, unequal, missing, chain of two); finding 6
K20: fit_with_fixes -- test_views `deferred card:  XX-3: A4 (carried)`; `withdrawn` unchecked (finding 7)
one road: fit -- no language, project or case branch; THEME_WORD is the card's THEMES table
DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 9; glob_files and ledgers_at are correct convergences (freeze/check (4), base/late)
CODE QUALITY: fit_with_fixes -- finding 1 (an unread result); no new function over 60 lines or 3 levels
VARIETY: blocker -- finding 1: an unknown (unreadable source file) silently passes
architecture: fit_with_fixes -- finding 10 (AR-27/AR-28, AR-9 touched, unnamed)
class completeness: walked the `git show`/`ls-tree` callers of the source root (glob_files, heading_findings, freeze_cmd), every red of themes_of/theme_findings against THEMES edges, same_findings' three reds, the four views' inputs; leftovers carry findings 3, 4, 11
probe: p1 killed, p2 killed, p3 killed, p4 survived (Trail)

## Findings

1. blocks merge -- carry.py heading_findings: the result of `git -C <src> show <sha>:<p>` is never read for its return code. With `--source-root` at a subfolder of the old repository (the card's HEAD form `root: <repo>/<folder>`, every package carrier `P/`), `ls-tree` lists subfolder-relative paths, `show <sha>:a.md` fails (`fatal: path ... exists, but not 'agents/qa-automator.md'`, reproduced in C:/QAFactory/forge-repo) and the file has no headings: green. Input (probe2): old repo `sub/a.md` = `# A / ## One / ## Two`, ledger glob `a.md`, one row section `A`, `--source-root old/sub` -> `[]`; the same file from the repo root -> both headings red. Fix: `<sha>:./<p>` plus a return-code check that raises Cannot (exit 2). Surface: the source-root path resolver; neighbours walked: glob_files (subfolder works), freeze_cmd (works), non-git root (exit 2, holds), path with spaces (holds). Also: check (4) never reads a ledger's own `root:`; one `--source-root` cannot serve ledgers with different roots. Name that in the fix (a silent point the builder did not list).
2. fix before merge -- theme_findings compares a `not-found` row strictly, so a legal row is red. The card says otherwise: DECIDER FORMS "`architect <date> <theme id>` (THEMES; legal on every verdict)", and THEMES keeps rows `not-found` with `note: theme <id> -> <future card>` or `note: theme <id>: fits neither part`. Input: verdict `not-found`, note `theme H3 -> C9`, decider `architect 2026-11-26 H3`, theme H3 `carry` -> red `theme H3 is now carry: re-migrate the row`. The test row (split, NF) -> "is now split" pins that behaviour. Fix: treat a not-found row noted `theme <id>` as waiting.
3. fix before merge -- source_findings writes `source moved since freeze` for files the globs do not take even at the source commit. Live: forge-skills.1.md gives 4 such reds, though `.claude/skills/boot-diet/SKILL.md` is blob b70eb56d9840 at both b01363a15 and HEAD acbfcfc3c. The cause is its single comma-joined `glob:` line (a migration matter). Fix: judge moved only for `p in at`; the file keeps its one true red, `frozen files differ`.
4. fix before merge -- SPLIT asks for "the parts' union equals the carrier", but the code checks each ledger alone (its globs against its own freeze). With `--source-root` it drops the note `parts not judged`, so a carrier file that no part takes passes in silence. Input: live forge-skills (`part: 1 of 1`, 4 globs; the seed table gives `.claude/skills/**` 7 files) -> no red, no note. Fix: keep a line `parts union not judged: no carrier glob`. Proposed node for the card's designer, opened by the Lead: put a carrier glob in data so the union can be judged.
5. fix before merge -- the THEMES row form is `decider: architect <theme's date> <theme id>`, but themes_of never reads the theme's `- decider:` line. Input: row decider `architect 1999-01-01 H3` -> green; a theme with no `- decider:` line -> green.
6. fix before merge -- same_findings: a note of only `same as` (no id) gives `m` None, so the row reads as a plain one -> green. K19 wants a missing id red.
7. fix before merge (tests) -- `- status: withdrawn` is read by no row: mutant p4 (`("deferred",)`) survived. FIDELITY names both statuses. Add a withdrawn row to test_views.
8. fix before merge -- `late --since c19d2ff` (a ref before forge/refs.json) prints `cannot judge: forge/refs.json: absent or unreadable`. It does not name the ref or say that the tree is the one at the ref, so a reader goes to the live file. `--since nope` prints `base nope: not a commit here` (ratchets.base_of's wording; it still names the ref, so the edge holds). Fix: wrap with `--since <ref>:`.
9. fix before merge -- rows_of is new, but notes_of still builds the same `dict(zip(COLS, c))` comprehension. dropped_view re-tests `worklist.ROWS` with isfile and repeats the `topic not judged` text instead of using Ctx.load_topics. Input: a worklist-rows.yaml that is present but unreadable -> `check` exits 2, while `dropped` prints topic groups as if judged.
10. fix before merge -- the commit names no AR-n. The diff touches AR-27/AR-28 (an unknown never passes: theme decider, headings) and AR-9 (a refusal's door; see 11).
11. fix before merge (spec class) -- the red `source moved since freeze: re-freeze` names a door that does not open: freeze_cmd re-reads the head's unchanged `source commit`, so it writes the same block and the red stays. The red text is the card's own. The door "raise `source commit`, then freeze" is proposed to the card's designer; the decision is the Lead's.

## Ten silent points
(1) holds -- refusing. (2) holds. (3) holds; the card decides "fewer than two parts -> red"; live T5 (prose) gets zero parts, and that red is true of the file. (4) the card says otherwise: DECIDER FORMS, THEMES (finding 2). (5) holds; the card's own texts are used where it gives them. (6) holds: WORLDS says "the old repository changed after freeze -> red with `--source-root`", so the compare is against HEAD; see findings 3, 11. (7) unsafe: a carrier file in no part (finding 4). (8) holds; LATE decides `none built`. (9) holds: no leftover (858 tmp entries in %TEMP% before and after), 3.8 s on this repo (6.7 MB archive); finding 8. (10) holds: `keep` -> `theme H3 is now keep` red.

## Three deviations
Part-1 LEDGERS row: legal. K17 "a theme with no verdict -> red" forces it, and the old input is kept as its own row (`theme H3 has no verdict`). glob_files/ledgers_at moves: behaviour unchanged (test_freeze, test_base green). Missing source commit -> exit 2: holds, the safe way.

## Seam and class notes
Owed rows (builder's list), still owed: the `(files)` group line, the parts union (it depends on finding 4), and a carried row whose card was unbuilt at `--since`. late_since takes `carried-differently` too, a superset of the card's `carried`; for a print this is safe. The brief's reading of the live red is wrong: `package-agents-themes.md: themes file names no carrier` (part 1, folder_findings) compares the file stem with ledgers' `carrier:` values. package-agents.md still holds the pilot head `carrier: ai-packages/qa-factory/agents`; a missing `carrier:` line in the themes file has nothing to do with it.

## Spot-checks
Invariant "a view never changes a ledger": dropped_view, waiting_view, unplaced_view and late_view only read; late_since writes only into TemporaryDirectory. After my live runs `git status --porcelain` in the worktree printed nothing. Live themes as read: forge-hooks 40 themes, no reds, 9 splits each with two parts; package-agents 30 themes, no reds. No ledger row cites a theme yet (grep `| architect [0-9-]+ \S+ |`: 0; the positive control `^glob:` returns lines). Probes: BOM -> exit 2; non-id range `XX-1..XX-3` -> red; a fenced `##` -> `headed twice` (red, safe); 10 MB -> 0.55 s, exit 0, no traceback; `same as` itself -> red; target in another carrier -> red; non-git root -> exit 2; a path with spaces -> works.

## Trail
Read: the code and test diffs; card B15 blocks ROW FORM, VERDICTS, FIDELITY, THEMES, NO-MECHANISM, TOOL, CHECK KEYS, OWNER VIEW, SPLIT, HEAD, keys K9/K15/K17/K19/K20, edges FINAL/LATE/EMPTY/WORLDS, test; ratchets.base_of; folder_findings; frame spec AR list.
Control: `python -B -m pytest forge/tests/test_carry.py -q` in a scratch copy of 9606207 (git archive, clean status) -> `189 passed in 22.67s`.
Live: `carry.py check` -> exit 1 `carry: red, 473 findings`; `check --source-root C:/QAFactory/forge-repo` -> `red, 484 findings` in 7.7 s; `late` / `late --since 1f01f69` exit 0; `late --since c19d2ff` -> exit 2 (finding 8).
Probes (scratch t-2123-7/mut.py: byte copy, run, restore, sha256 compare; the same copy as the control):
p1 `len(parts) < 2` -> `< 1`: killed `test_ledgers[files50-theme H3: split names one part]`
p2 same-as hop condition -> `False`: killed `test_ledgers[files60-same as XX-2.: it is itself]`
p3 moved compares `at` instead of `now`: killed `test_source_root`
p4 `("deferred", "withdrawn")` -> `("deferred",)`: survived, `189 passed`
sha256 834dde790f8c02cb before and after each probe.
