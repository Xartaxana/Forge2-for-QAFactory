verdict: blocker -- 1 blocking finding (N9: FK10's text in C4-10 cannot be built as written -- K6 contradicts the refusal rows it says stay green, `secret_scan.py`'s callers are unnamed, and K6 is missing from the DoD); 4 non-blocking (N10-N13); N1-N8 all closed; failure_class: recon (the walk of `secret_scan.py`'s readers in the Lead's FK10 insertion)

# Critic verdict t-2119, round 3: draft r3 (6da78d1)

Reviewed: `forge/specs/20261130-factory-problems-apart-draft.md` (39,114 B by `wc -c`) and `forge/specs/20261130-collector-card-draft.md` (38,476 B) at 6da78d1 on w/t-2119, against review 2 (51867db), `git diff 51867db..6da78d1`, `secret_scan.py`, `secret-patterns.yaml` and `factory/RULES.md`. Scope as dispatched (d-2119g): N1-N8, card C4-10, the FK10 decision. Nothing else is judged.

## N1-N8 of review 2

- N1: closed. R1 now has no bare `token`, its unquoted branch is narrowed, and AD1-AD17 give each code form a decision. The rows move to their own node, C4-10 (FK8 (a)). The hit list and its doors are in 5b, `test_hooks.py`'s two URLs are assembled at run time, and review 1 is reworded. I re-measured r3's R1 (counts in the Trail): 0 hits in 317 tracked files. Its "subset, estimate, not verified" is now measured. One residual is mis-stated: N11.
- N2: closed. C4-9 amends C4-1 `run_stage.py` to journal `no_move` once per entry into the state, adds the kind to `journal.py`'s list (C4-6 Delivers, part 3b: `launch` .. `stop_wait`), and adds K12 and the Readers line. The carrier for "first entry" is not named: N12.
- N3: closed. R21 (path_glob rows through `hits`, reason `secret_file_pattern`, path only per SC11) and K7.
- N4: closed. R1 names the residual (a value with a space or under 8 characters), and K3 pins it. Probe: a four-word passphrase and a 7-character value do not match.
- N5: closed. K10 names `collect-loops.yaml`.
- N6: closed. `collect.py words`, the edge, SC3/SC4 and K4.
- N7: closed. V15 says why the rate is superfluous (no count of accepted handoffs), and V18 is added.
- N8: closed. Review 1's F5 now describes its inputs in words. Measured: 0 hits under r3's rows, and the old R1 no longer hits it either.

## Card C4-10 as a card

- Delivers, `load` and `hits`: fit. The one contradiction is "`secret_scan.py` reads no project: unchanged (FK10)", which is the designer's r3 sentence and contradicts owns and K6 (`.next`, calls the loader). See N9.
- owns: fit_with_fixes. It lists `rows.py`, `stand.py` and `factory/hooks/secrets.py` "with a row in its own test", but none of their test files. It also leaves out `forge/hooks/git/pre-commit` and `pre-push`, which call `secret_scan.py`'s functions (N9).
- keys: blocker on K6 (N9). K1-K5 fit.
- edges: fit. The table or a row fails closed with its door; a project row fails closed with the `knowledge.py set` door; the error direction is stated.
- hit list: fit, and measured now (Trail): r3's R1 has 0 hits, and R4 hits only `forge/tests/test_hooks.py:256,259`, whose door is in C4-10's owns.
- deps: fit_with_fixes (N13).
- Readers: fit_with_fixes. The grep counts reproduce (`forge/hooks/` 11 in 4, `forge/tools/` 1 in 1, `factory/` 1 in 1, `.claude/` 0). `pre-commit` and `pre-push` are named only as callers of the table. Under FK10 they read `secret_scan.py`'s API (N9).

## FK8, FK9, FK10

- FK8 (a): holds. The node exists, C4-9 adds no row, and R12 reads through the loader.
- FK9 (a): holds (Q11, K11).
- FK10 (a): fit_with_fixes. One parser follows from RULES "One action, one way" and C1-5's "No second pattern list anywhere". Its build text fails, though (N9), and its stated reason is wrong (N10).

## Findings

N9 (blocking). C4-10's FK10 text cannot be built as written.

(a) K6 contradicts itself. K6 asks for "a case-insensitive grep for a second reader of `secret-patterns.yaml` in `forge/hooks/` finds none". The same key keeps "`test_hooks.py`'s refusal rows green through the loader". Those rows pin the string: `test_hooks.py` `test_table_refused` asserts that the refusal holds `ss.TABLE` and "restore secret-patterns.yaml (C1-5)". `forge/hooks/git/pre-commit` (the `DOORS` "found" text) and `secret_scan.py` (`TABLE`, `DOOR`, its docstring) hold the same file name. So the grep can never come back empty while those rows stay green. Its control, "the same grep finds the loader's import", also fails: the import names `secret_rows`, not the table file.

(b) The callers of `secret_scan.py`'s functions are unnamed and not owned:
- `pre-commit` calls `ss.toplevel`, `ss.load_table`, `ss.scan`, `ss.staged`, `ss.Cannot`, `ss.TABLE` and `ss.DOOR`.
- `pre-push` calls `ss.git`, `ss.walk`, `ss.load_table`, `ss.scan`, `ss.Cannot`, `ss.TABLE` and `ss.DOOR`.
- `test_hooks.py` calls `ss.load_table`, `ss.scan`, `ss.TABLE` and `ss.Cannot`, and monkeypatches `ss.git`.
- `pre-commit` picks its door by `ss.TABLE in str(exc)`.

Failure scenario: the builder reads "keeps no parser of its own" literally and drops `load_table`, or lets the loader raise its own exception type. After the Lead places `.next`, every forge commit and push crashes into a crash refusal, not the table door. `pre-commit` and `pre-push` are outside the owns, so the builder cannot adapt them.

(c) `test_hooks.py` `test_git_launches_hook_interpreter` copies only `forge/hooks` into a fixture repository and runs `pre-commit` there. With the loader in `factory/tools/`, the fixture holds no `secret_rows.py`, so the import fails and the row goes red (it expects `env-file` in the output).

(d) The DoD says "K1-K5 green on CI", so K6 is not in it.

Smallest fix, in C4-10:
- `secret_scan.py` keeps `load_table`, `scan`, `staged`, `walk`, `git`, `toplevel`, `Cannot`, `TABLE` and `DOOR` as its API. `load_table` wraps `secret_rows.load(root, None)` and re-raises the loader's refusal as `Cannot`, its text keeping the table path and the door.
- The loader is found from `secret_scan.py`'s own repository, never from `--root`.
- `test_git_launches_hook_interpreter`'s fixture copies `factory/tools/secret_rows.py` too.
- Readers name these three callers.
- K6 becomes: a grep of the parser's own marker, `secret-patterns/1`, over `forge/hooks/`, `factory/tools/` and `factory/hooks/` hits only `secret_rows.py`. The control is that the same grep at the base hits `secret_scan.py`.
- The DoD reads K1-K6.
- Delivers drops "unchanged".

N10 (non-blocking). FK10's reason "importing its loader adds no new direction" is not true.

Measured: `grep -rn "from factory\|factory.tools\|factory/tools" forge/hooks` gives 0 lines. Control: the same grep over `forge/tools` gives 5. No forge hook loads factory code today.

After FK10, the matching rule of the forge's live secret gate lives in `factory/tools/secret_rows.py`. That file is outside C1-5's edge "after placement a change comes as `<name>.next`, placed by the Lead (an unreviewed hook never gates work)". A later card that edits the loader changes the gate as soon as it merges. Examples are A25, or C4-9's callers if they widen `load`. If the loader also brings `stand.py` in at import time, the forge hook depends on factory run-time code.

Smallest fix:
- FK10's reason names the new direction.
- C4-10 amends C1-5's edge: `secret_rows.py`, once placed, changes only as `secret_rows.py.next`, placed by the Lead.
- Delivers: `load` imports `stand.py` and knowledge readers only when a project is given (`knowledge` not None).

N11 (non-blocking). R1's narrowing residual is stated as "an unquoted value holding `.`, `(`, `[` or `{`" (R1, AD13). The lookahead also drops a value directly followed by any of those characters or by `)`, `]` or `}`. Probe (inputs built at run time):
- a secret-named key, a colon and a 10-character value ending a sentence with a period: no match;
- the same inside parentheses: no match;
- a YAML flow map: no match.

The old r2 row matched all three. A period after a value is ordinary in her words, which the collector packs.

Smallest fix: let a single trailing period end the value, by adding `\.?` before the lookahead. That keeps AD4-AD7 unmatched, since a dotted attribute is not followed by a stop. Name the rest exactly in R1 and AD13 ("directly followed by `(`, `)`, `[`, `]`, `{` or `}`"), and add one AD row for it.

Also: AD8's "value then `)`" holds, but a keyword argument followed by a comma matches (probed). Name it in AD9's accepted false red.

N12 (non-blocking). C4-9's `no_move` line is written "when `next` first takes a story or group into `no_move`; a repeated `next` on the same state writes none". C4-1 computes the state from its inputs and stores none, and the card names no carrier for "first". A builder has to invent one, and a stored previous state would be a second store.

Smallest fix: name the dedupe read, for example "none written when the story's last journal line for this stage and group is already `no_move` with the same error text (read for dedupe only)". K12 adds the re-entry after a move.

N13 (non-blocking). C4-10's deps are C3-2, C3-6, C4-4 with A9, and C4-5, so it lands after the readers it switches. All four are unbuilt (`factory/` holds two files). Each would be built with its own read of the table (C1-5 names `rows.py` and C4-5 as readers), and C4-10 then rewrites them. Until then the factory has several parsers, which is the drift FK10 exists to prevent, and K6 as written checks only `forge/hooks/`.

Smallest fix, as the Lead decides: C4-10's deps become C1-5, plus C3-6 for the key row. The texts of C3-2, C4-4 A9 and C4-5 are amended at acceptance so that they call the loader, and their K2 rows join those cards' tests. K6 covers `factory/` (N9).

Size: the first file has 886 B left under the 40,000 cap. N9 and N10 add text to 5b. Room can come from section 9 (the r1/r2 read lists), or 5b moves to the collector file (1,524 B left).

## Seam and class notes

- N9's surface is "the callers of a file a card rewrites". I walked every `import secret_scan`: `pre-commit`, `pre-push` and `test_hooks.py` (3 files; the grep shape also hits nothing in `forge/tools`). The sibling surface "a fixture that copies `forge/hooks`" has one row, `test_git_launches_hook_interpreter`.
- N11's surface is "the stop set of R1's value". I walked each excluded character as content and as follower, plus CRLF (matched, since `\r` is in `\s`), a backtick (matched), a URL query (matched) and a keyword argument followed by a comma (matched).
- Order seam: review 1's old blob (d2cd77b) still matches R1, R2 and R4. w/t-2119 must merge before C4-10's rows land, or a later push of this branch is refused by `pre-push` `walk`. Acceptance before the build gives that order. The Lead should keep it.
- class completeness: the axes walked were the readers of the table, of `secret_scan.py`'s API and of fixtures copying the hooks, the stop characters of the R1 value, and the carriers of the journal line. N9-N13 are this round's fixes; no leftover.
- one road: fit. The project rows reach every factory reader through one loader, and the forge reads no project by data (the `knowledge` argument), not by a branch on a name.
- VARIETY: fit. An unknown project row or table fails closed with a door, and nothing defaults silently.
- DUPLICATION AND CONSISTENCY: N9 and N13 (a second parser until the switch). Grepped: `secret-patterns|secret_patterns|secret_scan` over `forge/`, `factory/` and `.claude/`.
- CODE QUALITY: n/a (a draft).
- Ratchets and exclusions: none added.
- probe: none -- draft gate, no new code behaviour. The regex trials below are measurements, not mutants.

## Spot-checks

- C3-6's row shape (`key`, `default`, `absent_means`, `asked_when`, `readers`, part 3) matches C4-10's `secret_patterns` row.
- `journal.py write --story --event <kind> --json <fields>` is in C4-6 Delivers (part 3b). C4-1's owns hold `run_stage.py`, `conductor.md` and `test_run_stage.py`, which matches C4-9's owns.
- The `work_root absent -> refused` edge is unchanged since r2 (`git show 51867db`), so it is out of scope.

## Trail

- Read: dispatch d-2119g; review 2 whole; both r3 drafts whole; `git diff 51867db..6da78d1` (review 1 hunk); `secret_scan.py` whole; `secret-patterns.yaml` (16 rows); `pre-commit` lines 1-30; `test_hooks.py` 85-99, 198-227, 955-977; C1-5 (part 2); C4-1 and C4-6 lines (part 3b); C3-6 Delivers (part 3); `protected-roots.json`; `ci-jobs.json` `secrets`.
- Probe `scratchpad/probe2119r3.py` (r3 rows, `\|` read as `|`; per line as `secret_scan.py` reads), run with `python -B -I` on the clean tree at 6da78d1 (`git status --porcelain` empty):
  - AD1-AD13: every decision as written, and CRLF matched.
  - AD14-AD17: as written.
  - The nine new rows as JSON table lines, against every row: 0 hits.
  - Tracked files: 317. R1 0; R2 0; R3 0; R4 2 (`forge/tests/test_hooks.py:256`, `:259`); R5, R6, R8, R9 and R10 0.
  - Both drafts and reviews 1 and 2: 0 hits.
  - N11 inputs: sentence end False, parentheses False, YAML flow False; URL query True, backtick True, keyword argument with a comma True.
- Old probe `probe2119.py`, same tree: R1 (with the bare `token`) 3 files (`forge/refs.json`, `forge/tests/test_refs.py`, `forge/tools/retro.py`), R4 1. Review 1 no longer hits.
- Greps: `ss\.[a-zA-Z_]*` in `pre-commit` and `pre-push` (lists above); `import secret_scan` gives 3 files; readers counts as above.
- This file was scanned by the r3 rows before commit (Trail of the hand-back); `python -B forge/tools/refs.py check` was run after the commit.
