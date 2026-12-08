# Re-review t-9640: fix round of p2c and p2f (0a0e410 -> d727e90) (critic, 08.12.2026)

Object: `git diff 0a0e410 d727e90` of `forge/specs/20261208-spec-walk-p2c-draft.md` (r1, t-9628) and `forge/specs/20261208-spec-walk-p2f-draft.md` (r1, t-9630). Checked against verdict t-9622 (`20261208-spec-walk-p2cf-review.md`), rulings U1-U19 (`20261208-spec-walk-p2-4-seams.md`, U1 as corrected by W-383), the brief, and the base cd2b6e0 (worktree `/home/user/wt/merge-20261208`; the L-15 files are byte-equal at cd2b6e0 and d727e90, `git diff --stat` empty).

## Verdict lines

- p2c: fit_with_fixes -- 0 blocking findings. All nine findings N1-N9 are fixed. New findings: R1, R2, R3, R5 and R7 are fix before apply; R4, R6 and R8 do not block.
- p2f: fit -- the A27-6 clause is U2 verbatim, U7/U13 are applied in A36-11 to A36-14, K8 and A27-43, and the fix brought in no new defect.
- Old quotes: fit -- all 13 new or changed Olds and span anchors of the diff occur once each at cd2b6e0, in the file of their section. `test_collect.py` occurs 2 times in the collector file but once in the owns line it cuts (Spot-checks).
- line references: fit -- 0 `<file>:<n>` in either draft (DoD run below).
- sizes: fit -- p2c 39388 and p2f 39903 bytes (`wc -c`). Headroom is 612 and 97 bytes, so the p2c fixes below must stay compact or trim old prose. p2f has no fix asked.
- headings: fit -- 0 headings start with a card id in either draft.
- gate rows / ratchets: fit -- no row added. Explore's X7 uses the existing frame row X7, and no ratchet row is raised.
- factory node (project differs / free agent / third question): fit -- C4-7 now has its third-question line (N7). C4-5's `project differs:` names `publish_commands`. A27's third-question answer sits in A27-37 and A36's in A36-9, so p2f section 6 can point at them.
- one road: fit -- project secret formats reach every caller through C4-11 `load`, with the F5 fallback `load(root, None)` (a real signature: parser card K4). A project publish command reaches the hook through one key.
- VARIETY: fit_with_fixes -- R2: an absent `host-probe.json` gives no row, so an unknown reaches the person as silence.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R4 (a second project-commands key beside C3-6 `commands`) and R1 (C4-9 K1 and K2 left behind for keys now carried by C4-6 and C3-5). Grepped: `publish_commands` and `commands` over part 3 and every sibling draft; `no_move`, `conductor_fallback`, `person_words`, `collect`, `template_missing` over p2a1 and p2a2; `empty-outcomes|factory-problem-kinds` over all drafts.
- CODE QUALITY: none found: spec text only.
- tests: fit_with_fixes -- R1, R5, R7.
- U rulings naming these drafts: U2 applied; U3 applied; U7 applied; U9 applied; U12 applied; U13 applied; U18 applied in substance, but the fork line is not marked ruled (R6). U1 names neither draft: n/a. U11's cost row lands in p2c's C4-9 and is missing (R7).
- class completeness: I walked the following axes.
  - The kinds-file owner: the C3-1 passage, the C3-1 owns line, the section-4 C3-1 row, C4-9's amends, owns and section-4 row, its Readers, and p2f A27-6, section 5 and A27-41.
  - Each moved carrier to its sibling text: p2a1 C4-1 (`no_move` line and dedupe, K10, the conductor rows), p2a2 C4-3 (form `collect`, `template_missing`, P2A-4), p2d A1-p4 (E3), and p2e's A21 X1-X7.
  - Each key or test row the span replacements cut: K1, K2 and K12, and the test span.
  - Each new key reader to its deps line: `secret_patterns` and `publish_commands`.
- probe: none -- plan re-review of spec text, no new code, no runner with `--root`.

## Per-finding table (verdict t-9622)

| finding | status | where |
|---|---|---|
| N1 kinds file, C4-9 landing | fixed | C3-1 passage ("owned here"), new C3-1 owns passage, new section-4 C3-1 row; C4-9 amends (one revision), owns (less the file), section-4 row; p2f A27-6 |
| N2 `left_incomplete` writer | fixed | C3-1 kinds list (report performer, U3); F2 ruled; section 4 light walk |
| N3 readers | fixed | C3-1 readers (`docs_build.py facts`; kinds-file readers); C4-9 Readers replaced whole with `host-probe.json` -- `run_stage.py start` |
| N4 C4-5 K4 order | fixed | C4-5 K4 keeps the mark in `host-probe.json`; the row is C4-9 K12. K12's new edge is R2 |
| N5 unread project row scope | fixed | C4-5 F21, C4-11 edge, F5 (a). R5 and R6 follow |
| N6 F1 readers | fixed | F1 (b) lands with p2c's apply; (c) `stand.py`; (e) A9, A25; (d) amended-by lines gain A9, A25. A sibling of N6 is R3 |
| N7 C4-7 third question | fixed | C4-7 passage |
| N8 T4 | fixed | section 5 |
| N9 F3/F4 asymmetry | fixed | F4 |
| p2f via N1 | fixed | A27-6 "through C3-1's typed fields (T1)"; section 5 PL12 note cut |

## Findings

**R1 (fix before apply; p2c C4-9 keys, C4-6 K5).** The test span from `` `test_dashboard.py` row view `factory_problems` new`` through `C3-5 K6 | W-235.` is replaced, and its rows now point at C4-6 K5 and C3-5 K8. Keys K1 and K2, however, stay in C4-9's keys line, and the kept DoD text still reads "the keys K1-K12 green on CI". C4-9 now owns neither `dashboard.*` nor `docs_build.py`.

C4-6 K5 carries only two parts of K1: the two figures, and the referenced figures appearing once. Two other parts of K1 have no carrier key: "her words verbatim under their rows (never cut)" and "an unreadable record 'Unavailable: <file>'". C4-6's own keys (base K1-K4) hold neither.

Failure scenario: a C4-6 builder whose view truncates long `words` meets K5, and no key goes red. A C4-9 builder cannot meet K1 from `test_collect.py`.

Fix:
- C4-9 K1 reads "the view: C4-6 K5" and K2 reads "C3-5 K8".
- C4-6 K5 gains "`words` verbatim, never cut; an unreadable record -> `Unavailable: <file>`".

**R2 (fix before apply; p2c C4-9 K12).** The new K12 says "no file -> a gap line, no row". This is a value the draft picked on an edge the spec leaves silent: part 3b names only `PROVED|UNPROVEN` written by `probe`.

An absent `host-probe.json` means that no point's floor is proven. With no `floor_unproven` row, C3-5 shows no "Checked less", so the person's report stays silent about a check that was never proven. An unknown becomes a pass (AR-27), against the error direction the same card writes in F21 ("a false red over a miss").

Fix, the Lead's choice in one clause:
- (a) no file -> one `floor_unproven` row naming `host-probe.json absent` (every point), plus the gap line;
- (b) keep it, and state why silence is safe.

**R3 (fix before apply; p2c C4-5 deps, F3).** F3 (a) is now written into C4-5 Delivers, the test line and `project differs:`, and `outward_write.py` reads key `publish_commands`. But C4-5's deps passage still reads "C3-6 (`repositories`, `secret_patterns`)". This is the same gap N6 named for `secret_patterns`.

F3 also leaves the C3-6 row to "the Lead at apply" with no row text and no "with p2c's apply". F1 (b), by contrast, gives its row whole.

Fix:
- deps: "C3-6 (`repositories`, `secret_patterns`, `publish_commands`)";
- F3 gives "| publish_commands | none | the factory rows alone | never | any | 1 | `outward_write.py` |", landing with p2c's apply.

**R4 (does not block; DUPLICATION).** `publish_commands` is a second key for project commands. Part 3 C3-6 already has the row `| commands (build, run, test, screenshot) | none | performer finds, records `found:<how>` | not found after an attempt | any | 1 |`.

The alternative is a `publish` entry of `commands`, which the performer could find. A reason to keep a separate key is also possible: `commands` lists what the factory runs, `publish_commands` what the hook refuses. Either way F3 should state which, in one clause. The choice is the Lead's, since U12 agreed F3 (a) and not its key name.

**R5 (fix before apply; tests, p2c C4-5 test line).** The F5 (a) behaviour (U18) has no test row: a malformed or unread project row -> C4-11 refusal, then the table alone gates, inside-roots writes allowed, outward writes refused with the door. The C4-5 test line gained the `.bin` row and the project-row match row, but not this one. Parser K3 tests only the refusal itself.

Fix: add the row "a malformed project row -> refusal named, an inside-roots write allowed, an outward write refused with its door | F5, Л". C4-9 `collect.py pack` needs no text of its own: section 5 makes the archive an outward exit, so pack is refused under F5.

**R6 (does not block; p2c Forks F5).** F5 still says "Recommended (a)" although U18 ruled it. Fix: "Ruled (a) (U18)".

**R7 (fix before apply; seam U11, p2c C4-9).** p2a2 P2A-4 (b), agreed by U11 at p2ab's lower cost, books "one K row in C4-9 (p2c)" for the story-less `<work_root>/collect/words/<stamp>-template_missing.txt` that `collect.py pack` takes. p2c holds 0 hits of `template_missing.txt` or `<stamp>` (control: p2a2 holds the path).

In addition, the rewritten C4-9 Readers line names the writers of `collect/words/` as `ask.py answer` and `collect.py words` only. `ask.py ask` also writes the line file.

Fix:
- C4-9 K13: "a `<stamp>-template_missing.txt` under `collect/words/` -> packed with her words, no set row (Q21)", with its `test_collect.py` row;
- Readers adds `ask.py ask` (the `template_missing` line).

**R8 (does not block; p2c section 4).** The section-4 C4-9 row lists `run_stage.py` (one row, U2), but not the `test_run_stage.py` row that the owns line names. Fix: add `f/tests/test_run_stage.py` (one row).

## Seam and class notes

- The writer of `no_move` moved from C4-9 to C4-1 (p2c C4-6 kind). p2a1 C4-1.11 holds the line with its dedupe, K10 holds its key, and the test row "`no_move` line dedupe | C4-9" is there. K12's old content is carried there.
- The conductor rows E5 and E10 are in p2a1 (C4-1 row `conductor_fallback`, `person_words`). Form `collect`, `--scope project` and `template_missing` are in p2a2 C4-3. A1 E3 is in p2d A1-p4.
- C4-9 now amends only C4-1. C4-6, which reads the row, stays in C4-9's deps line (collector file), so the DoD clause "readers built before it" holds through deps, and the Order line needs no change.
- A27-43 quotes A21's r2 N5 key. p2e changes that key itself to X1-X7, so the quote and the key stay equal.

## Spot-checks

- At cd2b6e0 each Old gives count 1 (`str.count` on `git show cd2b6e0:<file>`):
  - part 3: `/empty-outcomes.yaml,` (C3-1 owns line).
  - frame: `{record-schema,empty-outcomes}.yaml` (section-4 C3-1 row).
  - part 3b: ``rows for `outward_write` (data).``.
  - collector file: `K12 the third identical refusal`; `a second line (N2, N12).`; `` `test_dashboard.py` row view `factory_problems` new``; `C3-5 K6 | W-235.`; `- Readers (no readers list`; the factory-problem-kinds owns path; the amends and owns line starts.
  - parser file: the C4-11 Old with "(fails closed, never an empty list)".
  - part 4-3: the A36-11, A36-12, A36-13 and A36-14 Olds.
  - part 7: the A27-43 Old with its double quotes.
- `test_collect.py`: 2 in the collector file, once in the owns line and once in the test line. "Everything after `test_collect.py`" is bounded by the line, so the owns cut is unambiguous.
- Part 4-3 `X1-X6`: 2 hits, both under "Fix round r1" and "Fix round r3" (N5, M3 notes). They are dated records, as p2f choice 7 says. Part 7: 1 hit, which A27-43 changes.
- No sibling draft edits the C3-1 owns line or the section-4 C3-1 row. `empty-outcomes|factory-problem-kinds` hits p1a (an applied phase-1 line, not this Old), the seams file and p2c only.

## Trail

- Read: verdict t-9622 whole; the seams file whole; W-383; both fix diffs whole; collector card C4-9 owns, keys, test and DoD lines at cd2b6e0; parser card Delivers, keys and edges; part 3b C4-5 Delivers, K4, test, `host-probe` and C4-6 keys; part 3 C3-1 owns and C3-6 `commands`; part 4-3 A36 lines and the fix-round notes; part 4-2 A21's r2 N5 key; part 7 A21 item; the p2a1/p2a2/p2d/p2e/p3b lines named above (Grep).
- Commands:
  - `python -B scratchpad/t-9640-1/olds.py` -> every new Old 1; `test_collect.py` 2; `X1-X6` part 4-3 2, part 7 1.
  - `grep -o -E "<file>\.(md|py|yaml|json|jsonl):[0-9]+"` over both drafts -> 0 (control: 45 bare file names of the same shape without `:n`).
  - `wc -c` -> 39388 and 39903.
  - `grep -c -E "^#+ +(C[0-9]|A[0-9]|B[0-9])"` -> 0 and 0.
  - DoD run in the hand-back.
