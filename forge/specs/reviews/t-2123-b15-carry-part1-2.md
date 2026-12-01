verdict: blocker -- fix round 1 (9eac4f5, 3f160a1) closes findings 1-21; each closing has a witness or a test row, and the earlier survivor was re-run. Two new blocking defects, both in the class of finding 9 (a row the tool cannot read). N1: a table line the parser does not take as a row is invisible to `check` and to the `rows` gate, so a `not-found` row naming the card passes. N2: an id cell `XX-2 a` crashes `check` with an uncaught AttributeError. failure_class: capability.

findings 1-21: all 21 closed as named; 9 and 20 leave open siblings (N1, N5).
F1: closed -- `rows XX-1 (c1); YY-1 (c2) without a verdict` (witness F1; test_rows row 2).
F2: closed -- `blocks: A1..A3`, card A2 -> `blocked: A2: carrier c1 not inventoried`, exit 1 (witness F2; test row; mutant Mb killed). The reversed-range sibling is N3.
F3: closed -- carried `where: -` -> `carried names no card or L-<n>`. CELLS also covers `gate g1` only.
F4: closed -- `cap: lifted -- one file a.md` with a.md and b.md frozen -> `split the carrier into parts`.
F5: closed -- `topic not set: 1 rows` (test_notes).
F6: closed -- not-found `where: A9` -> `card A9 gone`. `A9 part2` is also red, and `A1 part2` blocks A1.
F7: closed -- two parts that freeze a.md -> `frozen path a.md also frozen by` (the test row was rewritten to expect red).
F8: closed -- `blocks: A9` -> `no such card`; `XX-2` then `XX-1` -> `does not increase in file order`. The new int parse brings N2.
F9: closed for the 12-cell axis -- the 8-cell row -> `row XX-1 not in the card form`, exit 1 (mutant Mc killed). The row-recognition sibling is open (N1).
F10: closed on complexity -- `new` 5, `header_rows` 16, `newline_flag` 4 (`crap_ratchet.py --list`). The coverage part exits 3 here and is the CI job's.
F11: closed -- `refs: green`, exit 0.
F12: closed -- `no themes file for c1`; green with `c1-themes.md` present (test rows).
F13: closed -- the advice line is printed when an `advice --` proof is seen and craft-pages.yaml is absent (test_notes).
F14: closed -- card_headings returns card_index's files; card_index takes rels/forms. Same walk, same duplicate-in-file behaviour.
F15: closed -- worklist.ROWS / load_rows / ids_of are imported, and worklist.Refuse becomes Cannot.
F16: closed -- one `cards_of` tokenizer (the only `re.split(r"[;,]"` in forge/tools is carry.py:74). carry.read is gone and ratchets.text_file names the offset and the BOM. The scope of that change is N6.
F17: closed -- parse is for/elif with head_line split out: depth 2.
F18: closed -- `fit(1200)` green / 1201 red; 150000 bytes green / 150001 red.
F19: closed for 9eac4f5 -- it names AR-10, AR-14, AR-27, AR-28, AR-29. 3f160a1 names none (N6).
F20: closed for builder.md -- the marker reads `(tool: B15 carry.py rows --card X --handback <file>)`. The sibling in forge/COORDINATOR.md is open (N5).
F21: closed per the Lead's decision -- one sentence in B15 DISPATCH `(Lead 01.12.2026)`; `carry: skipped -- <reason>` is printed and passes check (rows in test_dispatch_new_carry and test_dispatch_check_carry_ids). The refusal text sibling is N8.
tests: fit_with_fixes -- Mb and Mc killed. Ma (the survivor of round 0) survived again; it is equivalent at the spec's door (why below). Expected values trace to the card. No duplicate rows. Test lines 254 <= code 423. The row `blocks="A1..A3, B7"` expects green with B7 headed twice (N7). N1-N4 need rows as part of their fixes.
DUPLICATION AND CONSISTENCY: N7 -- card resolution is written twice with different meanings: where_findings (carry.py:170) checks `files == 1`, blocks_findings (carry.py:237) checks `in ctx.cards`. Grepped `ctx.cards` in carry.py: 4 hits. Tokenizer: one. Strict reader: one, ratchets.utf8_of (grep `xbb|utf-8-sig` over forge: the only reader hit is ratchets.py:183). Refusal builder: refusals() only.
CODE QUALITY: N2 (blocks). Every new function is under 60 lines with nesting <= 3. CRLF kept: at 4a7333d and at 3f160a1 every line of the 7 code/test files is CRLF.
one road: fit -- forge-side; no branch on a language, project or case. The BOM refusal lives in the one shared reader. No exclusion stays.
VARIETY: blocker -- an unrecognised table line passes silently (N1), an unknown id cell crashes with no name and no exit 2 (N2), and a reversed range blocks only its ends (N3). Everything else goes red or exits 2.
AR-n: 9eac4f5 names AR-10/14/27/28/29 (checked). 3f160a1 touches AR-13/AR-14 (one reader) and AR-27 (the BOM refusal) and names none (N6). No reader starved.
class completeness: walked the row recognition (wrong prefix, `| XX-5|`), the id cell form, the blocks forms (reversed range, short form, `none` with no why, `-`, a twice-headed id), card resolution across where/blocks/proof, the refusal text forms after F21, stale `not built` markers over every tracked .md, and every caller of utf8_of/text_file (universality, size_ratchet, refs, carry).
probe: 3 mutants (Ma survived, Mb killed, Mc killed) on a byte copy of the 3f160a1 tree (git archive into the scratchpad), never on the worktree. Forge 2 has no runner with `--root` (tool: none yet), so this used the round-0 scratchpad runner mut2123.py: replace once, run, restore from the byte copy, compare sha256. Control in the copy was green: test_carry `110 passed`, test_token_tools -k dispatch_new_carry `7 passed`. `sha256sum -c` after the mutants: OK, OK. The worktree's `git status --porcelain` was empty before and after.

## Findings
N1. carry.py:67 (parse) and 319-331 (card_rows). A line counts as a row only if it matches `^\| ?<prefix>-\d+ `. Any other table line is dropped silently. Witnesses on a ledger with prefix XX: the 12-cell row `| YY-5 | ... | not-found | A1 | ...` gives `check` green and `rows --card A1` -> `carry: A1 -- XX-1`, exit 0. The same row with `| XX-5|` (no space) behaves the same. Control: as `XX-5` it is refused (W1c). This is the class of F9; the spec's error direction says `rows` as a gate errs toward refusing, and AR-27 says an unknown never passes. Fix: parse keeps every `|` line after the header that is neither the separator nor a prefix row as `strays`. ledger_findings reds `line <n>: table line is not a row | <prefix>-<n> |`, and card_rows puts a stray holding the card token into `bad`. Add two rows. Blocks merge.
N2. carry.py:257 (id_findings, new in 9eac4f5). `int(re.search(r"(\d+)$", cells[0]).group(1))` assumes the id cell ends in digits, but the row regex accepts `| XX-2 a |`. `check` then raises an uncaught `AttributeError: 'NoneType' object has no attribute 'group'` (W3; control `XX-2` is green). main catches only Cannot/OSError, so CI gets a traceback with no file named. Fix: cells_findings reds an id cell that does not fullmatch `<prefix>-\d+` (`id cell not <prefix>-<n>`), and id_findings skips such cells. Add one CELLS row. Blocks merge.
N3. carry.py:78-87 (blocked_ids) and 236-237. `blocks: A3..A1` falls back to its two ends: `rows --card A2` -> `carry: A2 -- none`, exit 0, and check is green (W4; control `A1..A3` refuses A2). A mixed-stem `C1-2..C2-5` does the same. The 8 ranges in spec part6 are all ascending in one series, so nothing breaks today. Fix: blocks_findings reds a `..` token that does not expand (`blocks <t>: range not ascending in one series`), plus a row. Not blocking; fix this round.
N4. carry.py:92-94 (head_findings). The spec's form is `blocks: <card ids> | none -- <why>`, but `blocks: none` with no why is green (W5). Fix: red `blocks none needs -- <why>`, plus a row. Not blocking; fix this round.
N5. forge/COORDINATOR.md (the "Carry-ledger verdicts" bullet) still says `(tool: B15 carry.py, not built)`. It is the sibling of F20 and the file is in the fix dispatch's owns. Grep `B15.{0,30}not built|carry.py.{0,10}not built` over tracked .md (reviews and recon excluded): 1 hit. Control `B11.{0,30}not built`: 1 hit. Fix: the marker becomes `(tool: B15 carry.py check)`. Not blocking; fix this round.
N6. 3f160a1 changes ratchets.utf8_of, the strict reader of universality (via parse_all), size_ratchet, refs and carry. A BOM file is now a `cannot parse` red in universality and exit 2 in size/refs, where before it was read as text. That is error-safe (AR-27), and HEAD and origin/main hold 0 BOM files (scan of `git cat-file` first bytes, 331 and 328 files; control: 142 files start `# `). But the commit names no AR-n, and ratchets.py/test_ratchets.py were not in the fix dispatch's owns. Fix: the merge record names AR-13/AR-14/AR-27 for 3f160a1; whether to accept the owns widening is the Lead's call. Not blocking.
N7. carry.py:237 (blocks_findings) resolves by presence, so `blocks: B7` with B7 headed twice is green, and the test row `blocks="A1..A3, B7"` expects that. The forge meaning of resolve is exactly once (part4b-4 B13 edges: "a key that does not find its target exactly once never counts"), as where_findings does at line 170. Fix: one helper `card_once(ctx, id)` used by both; flip that test row to red. Not blocking; fix this round.
N8. dispatch.py:96-98 (carry_problems). The refusal text still lists only `<card> -- <row ids> | none | skipped: <reason>`. `carry: skipped: x` (no card) is refused without the legal no-card form `skipped -- <reason>` that F21 added (AR-9: the refusal names its door). Fix: add `| skipped -- <reason>` to the text. Not blocking; fix this round.

## Seam and class notes
- Ma: dispatch.py new `if carry and not carry.startswith("carry:"):` -> `if False:` survived (`36 passed`). For `--role builder`, the role the spec names (K8), it is equivalent: the refusal goes into the header, check prints `missing: carry`, exit 1, and the refusal text is still printed. Traced difference: `--role critic --card <blocked>` would print a dispatch and exit 0. That input is outside the spec, so no row is owed.
- The base is 1ddad1f; origin/main 750ed8f is newer, so the branch needs a rebase before merge.

## Spot-checks
- crap coverage part: `not judged: coverage not importable`, exit 3 here (exit 1 would beat 3, so complexity is green). CI decides: `problems` (20, unchanged since fada098) needs 100% own-body coverage; header_rows (16) needs >= 75%.
- universality: `python -B forge/tools/universality.py` exit 0. BAD includes ValueError, so the BOM UnicodeDecodeError lands in `broken` as designed.

## Trail
- `git diff 4a7333d..3f160a1` (10 files); both commit messages; the fix dispatch d-2123f (owns lacks ratchets.py/test_ratchets.py); carry.py whole; dispatch.py 60-175; ratchets.py 170-240; refs.py card_index/card_headings; crap_ratchet.py 1-120, 120-250.
- `python -B -m pytest forge/tests/test_carry.py forge/tests/test_token_tools.py forge/tests/test_refs.py forge/tests/test_ratchets.py -q -p no:cacheprovider` -> `490 passed in 57.15s`.
- `python -B forge/tools/refs.py check` -> `refs: green`, exit 0.
- Witnesses: scratchpad wit2123b.py (test_carry's helpers, fresh temp roots): W1 `carry: green` / `carry: A1 -- XX-1`; W1c `blocked: A1: rows XX-5 (c1)`; W2 `carry: A1 -- XX-1`; W3 `uncaught AttributeError`; W4 `carry: A2 -- none`; W5 `carry: green`; F1-F12 as quoted above.
- Ma `outcome: survived`. Mb (blocked_ids range branch `if False:`) `FAILED test_rows[files5-A2-1-blocked: A2: carrier c1 not inventoried]`, `outcome: killed`. Mc (card_rows malformed-row branch `if False:`) `FAILED test_rows[files3-A1-1-blocked: A1: row XX-1 not in the card form; ...]`, `outcome: killed`.
