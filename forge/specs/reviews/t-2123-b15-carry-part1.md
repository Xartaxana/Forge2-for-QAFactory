verdict: blocker -- the base of B15 part 1 is sound: parse, the 12-cell rows, deciders, limits, base ids, freeze and the dispatch wiring all work. But six claimed keys fail on a concrete input (K2, K3, K5, K18, K21, K22). The rows gate lets through three inputs the spec says it must refuse (findings 2, 6, 9). Two CI jobs go red on this branch (crap, refs; findings 10, 11). failure_class: capability (findings 1-10), spec (finding 11: forge/refs.json was not in the builder's owns).

K1: fit -- an uncovered frozen file is red, a covered one green (LEDGERS rows "frozen file b.md has no row" and the next row). Covered means by a row only; no-mechanism lines are declared not done.
K2: blocker -- the refusal leaves out `(<carrier>)` (finding 1).
K3: blocker -- covered/files is right, but a range in `blocks` blocks only its two ends (finding 2).
K4: fit -- the CELLS rows for dropped with no note, no decider, `spec F999` and `spec F5`/`spec A1`.
K5: blocker -- a gone card is red only on carried rows (finding 6).
K6: fit_with_fixes -- the code holds every AT and BEYOND (W12: a row at exactly 1200 chars is green). Rows are missing for the AT cases of 1200 chars and 150000 bytes (finding 18).
K7: fit -- test_main: `not UTF-8 at byte offset 2`, `BOM`, exit 2.
K8: fit -- test_dispatch_new_carry, 6 rows. The cost is finding 10.
K12: fit -- test_rows_critic_and_handback: a hand-back with no line names XX-1, exit 1.
K13: fit_with_fixes -- the forms, the card among `where`, `K<n>` on the keys line and a form outside the four all hold. The line for an absent craft-pages.yaml is not written (finding 13). `proof waived` goes with `dropped`, which is declared not done.
K14: fit -- `XX-1: <what> | A1 K1`.
K16: fit -- `--final` red on a not-found row, green without the flag, exit 2 with no ledgers.
K18: blocker -- two parts of one carrier that share a frozen file come out green (finding 7). Two carriers, the prefix, repeated ids and moved ids all hold.
K21: blocker -- `cap: lifted` is green on a ledger of two files (finding 4).
K22: blocker -- no line `topic not set: <n> rows` (finding 5).
K23: fit -- red with `spec F5`, green with `architect 2026-11-26`.
check keys (1), (2), (3) beyond the K-keys: blocker -- findings 3 and 8.
dispatch practice (dispatch question): `new --role builder` without `--card` now exits 1 with `missing: carry`. `dispatch.py check` of t-2123's own builder dispatch (d-2123.txt) also prints `missing: carry`, exit 1. The door: `--card <id>`, or `--card <id> --carry-skip "<reason>"`; COORDINATOR Dispatch form names it. Today `--card C1-4` (93 FH rows) and `--card C1-1` (48) are refused, so those dispatches need `--carry-skip`. The spec requires the line for builders ("required for role builder, as test"), so this is not the builder's defect. A builder dispatch with no card is a spec silence (finding 21).
builder.md: stale -- `(tool: B15 carry.py, not built)` (finding 20). refs.json holds the same claim (finding 11).
tests: fit_with_fixes -- M1 and M2 were killed. M3 survived as an equivalent mutant. The rows were written to match the code, not the spec: the K2 refusal text, `B7..B8` with no interior card, cap with one file only (findings 1, 2, 4). AT rows are missing (finding 18). No duplicate rows; one world per row.
DUPLICATION AND CONSISTENCY: findings 14, 15, 16.
CODE QUALITY: findings 10, 17. Every function is under 60 lines. CRLF: 0 at base and tip in all six files.
one road: fit -- forge-side only; no branch on a language, project or case; dispatch reaches carry by its CLI (`new`) and by import (`check`); no exclusion stays.
VARIETY: blocker -- an unknown value is passed silently in four places: a range interior (finding 2), a malformed row (finding 9), a carried row with no home (finding 3), a theme decider with no themes file (finding 12). The rest goes red or exit 2.
AR-n: the commit does not name AR-10, AR-14, AR-27/AR-28 and AR-29, the invariants spec part6 section 1 gives for B15 (finding 19). Findings 2 and 9 break AR-27/AR-28.
class completeness: walked the where tokenizer (`;` and `,`, the `C3-3 part3` suffix, gate only, `-`), the blocks tokenizer (ranges, prose, `none --`), cell counts 3/8/12/13, each limit AT and BEYOND, carrier against part (prefix, ids, freeze paths), the decider forms, the absent stores (topics, craft-pages, themes, work list, folder) and BOM/non-UTF-8.
probe: 3 mutants on a byte copy of the aca5dbb tree in the scratchpad (git archive), never on the worktree. No runner with `--root` exists (tool: none yet). sha256 of carry.py and dispatch.py matched before and after; the worktree stayed clean.

## Findings
1. carry.py:301 (refusals). The spec's DISPATCH line reads `blocked: X: rows <ids> (<carrier>) without a verdict`, and K2 says "naming row, carrier and door". The code prints `blocked: A1: rows XX-1, YY-1 without a verdict` with no carrier (W17, two carriers). Fix: group the ids by carrier, `rows XX-1 (c1); YY-1 (c2)`, and put `(c1)` in the test_rows word. Blocks merge.
2. carry.py:291-292 (card_rows). `C2-1..C2-5` gives the tokens C2-1 and C2-5 only, so with an open ledger holding `blocks: C2-1..C2-5`, `rows --card C2-3` exits 0 with `carry: C2-3 -- none` (W14; control W13: C2-1 is refused). The seed table writes ranges in five rows (PR, PC, FT). Fix: expand `X<d>-<a>..X<d>-<b>` and `X<a>..X<b>`; add a test row with an interior card (`A1..A3`, card A2). Blocks merge.
3. carry.py:153-155 (where_findings). For a carried row it skips `-`, `none` and `gate`, so a carried row with `where: -` and `proof: none -- x`, or with only `gate g1`, is green (W2, W3). Check key (2) says carried "name cards resolving exactly once or live `L-<n>`". Fix: red `carried names no card or L-<n>` when no token is a card or `L-` id. Blocks merge.
4. carry.py:105 (limit_findings). Only the head text is read. A ledger of 301 rows with `cap: lifted -- one file a.md` whose rows and freeze span a.md and b.md is green (W4). K21: "the same over two files ... -> red". Fix: lifted only when the freeze block holds exactly the named path. Blocks merge.
5. carry.py:284 (check). Notes only ever hold the topics line. K22's `topic not set: <n> rows` is never printed (W5). Fix: count `-` topics into that line, plus a test row. Blocks merge.
6. carry.py:206-207. where_findings runs only for carried verdicts. A not-found row with `where: A9` (a gone card) is green (W9), and it blocks no dispatch. So does a not-found row with `where: C2-4 part2b`: card_rows matches `C2-4 part2b` against `C2-4` and finds no match. Edge "a card id gone after a spec edit -> red naming row and id"; K5 is not limited by verdict. Fix: check the card tokens in `where` for every verdict. Blocks merge.
7. carry.py:242 (id_findings). `froze[path][0] != c` exempts parts of one carrier, so two parts that both freeze a.md are green (W8). Check key (3): "parts of one carrier never share a file either". Fix: compare by ledger file, not carrier; add a row. Blocks merge.
8. carry.py:80-101 (head_findings) and 229-245. The commit claims check key (1), but `blocks` ids are not resolved (`blocks: A9` green, W6) and ids are not checked to increase within a part (`XX-2` before `XX-1` green, W7). The spec's battery lists "ids repeated or decreasing". Fix: both checks, with rows. Blocks merge.
9. carry.py:289 (card_rows). Rows that are not 12 cells are dropped before matching. An 8-cell `| XX-1 | ... | not-found | A1 | words |` gives `carry: A1 -- none`, exit 0 (W15; control W16, the 12-cell row, is refused). The spec says "error direction: `rows` as a gate errs toward refusing". Fix: a row line that is not 12 cells and holds the card token refuses with `blocked: X: row <id> not in the card form; door: migrate (B15), or --carry-skip`. Blocks merge.
10. dispatch.py `new`: complexity goes from 19 at 1ddad1f to 22, over the limit of 20. The local crap_ratchet output is `new: forge/tools/dispatch.py::new complexity 22 (limit 20)`, exit 1, on complexity alone. `problems` goes from 19 to 20, which needs 100% own-body coverage. Fix: move the carry branch of `new` into one helper that prints and returns the exit code. Blocks merge (CI crap job).
11. forge/refs.json allow rows `.claude/agents/builder.md`/`carry.py` and `forge/COORDINATOR.md`/`carry.py` ("the row goes stale when the tool lands, then it is deleted"). On the branch `refs.py check` prints `stale: ... carry.py` twice, `refs: red, 2 findings`, exit 1; on the base it is green. The builder's DoD required it green. Fix: delete both rows; refs.json was not in the builder's owns, so the Lead widens the owns. Blocks merge (CI refs job).
12. carry.py:33/181-193. `architect 2026-11-26 H999` is green with no themes file (W10). The edge says "a themes file absent -> rows citing a theme are red `no themes file for <carrier>`". THEMES is declared not done, so the pass is a silent default. Fix this round: red when `<carrier>-themes.md` is absent; the rest comes in part 2. Not blocking (0 rows hold `| architect [0-9]` today).
13. carry.py:284. With no `f/data/craft-pages.yaml` the line `advice pages not judged: no craft-pages.yaml (C2-1)` is not printed (W11). The builder's dispatch said "take the card's absent path". Fix: print that line when any advice proof is seen. Not blocking.
14. refs.py card_index is a second loop over spec headings, beside refs.py card_headings, which does the same SPEC_FILE/`forms.heading` walk. Fix: extend one into the other (card_headings returns `{k: v["files"]}` of card_index). Not blocking.
15. carry.py:138-145 load_topics reimplements worklist.py load_rows plus ids_of(rows, "topics"). The spec says "importing ... worklist.py ids, never a copy". Fix: import them behind the existence test. Not blocking.
16. Tokenizers: `[t.strip() for t in re.split(r"[;,]", ...)]` appears three times (carry.py:153, 165, 290), and a fourth form parses `blocks` (291). Fix: one `cards_of(cell)`. Also, carry.read is a third strict UTF-8 reader next to ratchets.utf8_of/text_file. The BOM and offset are real needs, so extend ratchets rather than keep both. Not blocking.
17. carry.py:57-76 parse nests 4 levels (for, else, if, if glob), over the limit of 3. Fix: move the head-line branch into a helper. Not blocking.
18. test_carry.py CELLS/LEDGERS have no AT row for a 1200-char row or a 150000-byte ledger. K6 says "every limit AT green". Fix: two rows. Not blocking.
19. The commit names no AR-n. Fix: the fix-round commit names AR-10, AR-14, AR-27/AR-28, AR-29. Not blocking.
20. .claude/agents/builder.md (the hand-back carry bullet) still says `(tool: B15 carry.py, not built)`. The file is outside the builder's owns. Fix this round: the Lead adds it to the owns, and the marker becomes `(tool: B15 carry.py rows --card X --handback <file>)`. Not blocking.
21. Spec B15 DISPATCH says nothing about a builder dispatch that has no card (a Lead fix round, factory work). The code accepts any token (`--card none --carry-skip "no card"` prints `carry: none -- skipped: no card`, ok). Proposed node (the Lead gives it an id): one sentence in B15 DISPATCH; owner the Architect; the decision is the tier above's. Not blocking for part 1.

## Seam and class notes
- base_findings keys ids by carrier name. The pilot's carrier `ai-packages/qa-factory/agents` becomes `package-agents` in the seed table, so the migration commit will red every PA id against its base. That is the migration builder's concern (L-29), not part 1's.
- On the tree, `rows --card C2-4` prints `carry: C2-4 -- none` because the pilot has no `blocks` head yet. That is the migration (non-goal); the spec's invariant (no blocks line, no block) agrees.

## Spot-checks
- `| architect [0-9]` over forge/specs/recon/carry: 0 hits; control `| spec [A-Z]`: 111.
- AR-n: grep `\bAR-[0-9]+\b` over forge/specs and forge/*.md lists AR-1..AR-29. Part6 section 1 names AR-10, AR-14, AR-27/28 and AR-29 for B15.
- aca5dbb and HEAD fada098 have identical trees (`git diff aca5dbb fada098` is empty). Base 1ddad1f; origin/main 750ed8f is newer, so the branch needs a rebase before merge.

## Trail
- `python -B -m pytest forge/tests/test_carry.py forge/tests/test_token_tools.py forge/tests/test_refs.py -q -p no:cacheprovider` -> `318 passed in 29.15s`.
- `carry.py check` on the tree -> `carry: red, 2555 findings` (ledgers not migrated, declared).
- `refs.py check` -> `stale: .claude/agents/builder.md::carry.py` / `stale: forge/COORDINATOR.md::carry.py` / `refs: red, 2 findings`, exit 1; base archive -> `refs: green`. This verdict file is under forge/specs/reviews/, which refs.json does not scan, so my commit cannot change the result.
- `crap_ratchet.py` -> `new: forge/tools/dispatch.py::new complexity 22 (limit 20)`, exit 1 (coverage not importable here; the CI run decides); `--list` on base: `new complexity 19`, `problems complexity 19`.
- Control in the copy: test_carry `91 passed`; test_token_tools -k carry `12 passed, 158 deselected`.
- M1, carry.py refusals, waits-owner dropped from the refusing set -> killed, `FAILED test_rows[files2-A1-1-blocked: A1: rows XX-1]`.
- M2, dispatch.py problems, `or role == "builder"` dropped (carry never required) -> killed, `FAILED test_dispatch_check[<lambda>-1-missing: carry]`.
- M3, dispatch.py new, `if carry and not carry.startswith("carry:"):` -> `if False:` -> survived, `12 passed`. It is equivalent: the refusal text becomes a non-header line, check prints `missing: carry`, and new still exits 1. The early return only stops a half header being printed.
- After the mutants, `sha256sum -c`: `carry.py: OK`, `dispatch.py: OK`.
- Read: d-2123c/d-2123, card B15, carry.py, test_carry.py, the diff, refs.py card_headings/list_ids, worklist.py load_rows, crap_ratchet's coverage patch, refs.json. Witnesses W1-W17: scratchpad wit2123.py, fixture worlds on the copy.
