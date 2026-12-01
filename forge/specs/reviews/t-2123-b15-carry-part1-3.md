verdict: blocker -- commit 1 (8c0f3fb) brings D-5.1..D-5.7, D-6 and K33 to the card. Every live red class I re-derived without carry.py matches its count exactly, and all six mutants are killed. One finding blocks, F1: a CRLF ledger (forge-rules.3.md is CRLF in the index and `-text`, so CI checks it out the same way) counts the CR in the row length, so a row of exactly 1200 chars is red at AT. The dispatch's edge makes a false red on a form the card allows blocking. Three more findings must be fixed before merge but do not block (F2-F4). failure_class: capability.

D-5.1: fit_with_fixes -- homes_of splits on ` + ` and takes a `::` part whole; the set is rule_cuts.in_set over `files`; resolution checks set, then tracked, then exactly one heading; the three red texts are as written. F2 (a second form of the heading text) and F4 (exit 2 on B22's other keys) are fixes.
D-5.2: fit -- proof `rule` is legal only on an all-home where; line to row reds both texts and the token and above-first-heading reds; row to line is counted (403, re-derived); a fenced `carry:` line is no carry line (walk).
D-5.3: fit -- every cell except section and searched; a note has its `"..."` spans removed left to right; unpaired and angle quotes are rows in the test file.
D-5.4: fit -- searched 0..400 (400 green, 401 red, rows).
D-5.5: fit -- refs.line_ref_tokens on every cell, aliases read once in Ctx; `SKILL.md::1. Git` green (row).
D-5.6: fit -- code unchanged; the `owner W-1` green and decider `-` red rows were added.
D-5.7: fit -- NOT_LEDGERS is the closed list of two; the `-assessment.md` suffix is gone; the red texts for a foreign entry and for a themes file with no carrier are as written; a subdirectory reds (isfile).
D-6: fit -- header, separator, rows, several tables; header with no separator, table line not a row, and table line outside the table are each red; strays block `rows --card`; `guarded` raises Cannot or returns the result: it cannot return green (m5 killed).
K33: fit -- `ids` only outside a fence; walk keeps every place; parse rebuilt on it; the existing test_rule_cuts.py rows are byte for byte unchanged (the diff is additions only); parity re-run equal.
N1: closed -- a YY-5 row naming A1 -> `blocked: A1: line 16 ... is not a row and names A1` (test row; m3 killed).
N2: closed -- `XX-2 a` is a stray, so id_findings sees only rows matching `<prefix>-\d+` in full; witness W5 shows `rows` exits 1 with no traceback.
N3: closed -- `A3..A1` -> `range not ascending in one series` (row).
N4: closed, sibling open -- `blocks: none` is red, but `none --`, `none -- ` and `none why` stay green (F3).
N7: closed -- card_once serves where and blocks; the B7 row is flipped to red.
deviations: (1) `five forms` -- fit: K13 itself says "a form outside the five". (2) `no such card or headed twice` -- fit: after N7 the old text would lie for a card headed twice. (3) base_findings filters by is_ledger -- fit: base and head now read the same set, so a NOT_LEDGERS file at base can no longer make a row "gone". (4) ledger() has no blank after the separator -- fit: under D-6 a blank ends the table; live `outside the table` count is 0, so no live ledger has that form (W6 shows the old form reds, never greens).
tests: fit_with_fixes -- expected values trace to K24-K33 and N1-N4/N7. No duplicate row was found (grep of the new expected words). The card's parser and rule-homes lists are fully rowed. Missing: a CRLF 1200 row (F1) and `blocks: none --` (F3). The six mutants: m1-m4 killed, m5 and m6 killed (mine).
one road: fit -- carry.py names no rule file and holds no heading regex; the set comes from `forge/rule-cuts.json`; no branch on a language, project or case; no exclusion stays.
VARIETY: fit_with_fixes -- unknown forms are red, exceptions are exit 2 naming the file (W4: a non-UTF-8 rule file -> `cannot judge: CLAUDE.md: not UTF-8 at byte offset 33`). F3 passes a missing why.
AR-n: 8c0f3fb names AR-27 (error direction, checked). Producer and reader: rule_cuts.walk feeds parse (CI row `rule-cuts`, parity equal) and carry.py, and no reader is starved. AR-13/AR-14 are record.py's store and are not touched.
DUPLICATION AND CONSISTENCY: F2 -- carry.py:225 re-derives `raw.strip().lstrip("#").strip()`, a copy of rule_cuts.py:122 without its `or "(top)"`. It should have reused walk's `place`. Tokenizer: one (`re.split(r"[;,]"` once in forge/tools, carry.py:113 cards_of, wrapped by homes_of). Refusal builder: refusals() only. Path resolver: refs.tracked. Config reader: rule_cuts.config_of (F4 is about its scope).
CODE QUALITY: F1 (blocks), F2, F3. New functions are all under 60 lines with nesting <= 3 (parse carry.py:80-107 is the deepest at 3). CRLF kept: the index holds LF for all four files at 3f160a1 and at 8c0f3fb, and the work tree has CRLF.
ratchets: not judged -- the branch is not pushed, so no CI run exists to read.
class completeness: walked the line-terminator surface across every reader in carry.py (head values, freeze lines, separator, cells, row length, bytes, walk headings, walk ids) -- only the row length is hit (F1). Walked the heading-text derivations (walk, miss) -- F2. Walked the blocks forms (`none`, `none --`, `none -- `, `none why`, `none -- why`) -- F3. Walked the config keys (files, keep) -- F4. Also: indented `carry:` lines (0 live, control 73), bare `#` headings (0 live, control 105), and the pipe-line forms (no separator, blank after the separator, outside, stray, `XX-2 a`).
probe: 6 mutants (m1-m4 the builder's, m5 and m6 mine), all killed, run by a replace-once / run / restore-from-byte-copy runner on a git clone of 8c0f3fb in scratchpad t-2123-4/tree, never on the worktree. Control in the clone: `227 passed`. `sha256sum -c` after the runs: OK, OK. The clone's `git status --porcelain` printed nothing before and after. Forge 2 has no runner with `--root` (tool: none yet).

## Findings

F1 (blocks merge). carry.py:189 `if len(line) > ROW_MAX` measures a line from `text.split("\n")` (carry.py:85) that still ends in `\r` in a CRLF ledger. Witness W1: the same 1200-char row is green in an LF ledger (`carry: green`) and red in a CRLF ledger (`l.md:15: row over 1200 chars`). `forge/specs/recon/carry/forge-rules.3.md` is `i/crlf ... attr/-text` (git ls-files --eol), so the migration's longer where cells can reach this. Surface: line terminators. Neighbours: all other readers strip (head values, freeze lines, separator, cells; walk strips headings and splits ids on `\s`). Smallest fix: `line = line.rstrip("\r")` at carry.py:85, plus one row: a CRLF ledger with a 1200-char row is green.

F2 (fix before merge, not blocking). carry.py:225 (Rules.miss) computes heading text itself instead of reading walk's `place`, which is a second form of the one reader's output (D-5.1: "imported, never copied"). Witness W3, rule file `#\ncarry: XX-1\n`: where `CLAUDE.md::` resolves in miss, but line to row asks for `CLAUDE.md::(top)` (red `has no carried row naming this section`), and where `CLAUDE.md::(top)` is red `stands 0 times`. No where can satisfy that carry id. Live bare `#` headings: 0 (control `^ {0,3}#{1,6}\s`: 105). Fix: `k = sum(w.kind == "heading" and w.place == "%s::%s" % (f, h) for w in self.walk(f))`.

F3 (fix before merge, not blocking). carry.py:356, the N4 fix, compares `b.split(" -- ")[0].strip() == "none"`. Witness W8: `blocks: none --`, `none -- ` (stripped to `none --` by head_line) and `none why` are green, because cards_of reduces each to `none` and the guard misses them. The card's form is `none -- <why>`. Fix: red when `"none" in cards_of(b.split(" -- ")[0])` and `b` does not fullmatch `none -- \S.*`, plus a row for `none --`.

F4 (fix before merge, not blocking). carry.py:206 takes `rule_cuts.config_of(...)["files"]`, and config_of checks every B22 key. Witness W2: good `files` with `keep: 5` -> carry exit 2 `cannot judge: forge/rule-cuts.json: keep absent or malformed`. The card limits exit 2 to `files` absent or malformed and keeps the other keys "B22's alone". The error direction is safe (no green), but the `carry` row then fails on a key it does not read. Fix: `json.loads`, then `rule_cuts.CHECKS["files"]` on `files` only (one check, reused), with the same Cannot text.

## Seam and class notes

rule_cuts.py: kind_of gains one condition; parse is rebuilt on walk with a `blank` sentinel equal to the old `+ [""]`; nothing is reordered. The CI row `rule-cuts` is held by the parity witness (re-run below). The merge with main (dispatch.py, test_token_tools.py) and N5/N6/N8 are the later seam round's, by the dispatch.

## Spot-checks

- DoD: `284 passed in 57.22s` (mine, worktree).
- Live: exit 1, `carry: red, 2098 findings`, `rows not on a carry: line: 403`, Traceback count 0 -- all as reported.
- Re-derived by my own script (t-2123-4/derive.py: its own ledger parse, its own fence/heading/carry reader, fnmatch over `files`; refs.line_ref_tokens as D-5.5 mandates), each against the live grep:
  - line references 758 = 758
  - proof outside the five forms 469 = 469
  - pilot rows != 12 cells 447 = 447
  - where part no rule file 39 = 39 (12 `forge/calibration.md::B*` + 1 `forge/siblings.md`, i.e. 13 parts with `::`; the card's other 3 are bare paths, red as `card forge/calibration.md gone or twice` (3 in live), so 16 in total, as the card says)
  - heading k times 66 = 66
  - not tracked 1 = 1
  - dropped decider `-` 79 = 79
  - carry id with no carried row 10 = 10 (the card's 12 less FS-48 and FS-204, which stand on calibration.md and are not read until her word)
  - in no ledger 0 = 0
  - rows not on a carry line 403 = 403
- Plan count comparison: 758 line refs, 16 two-file parts and 164 pipe lines agree (live `outside the table` 0, so the four skills tables are read). "Rule-only rows with a card proof 70" does not compare: my shape (every proof but rule, `-` and `none -- text only`) counts 101, which includes gate and none forms. It is not a carry.py class.
- K33 parity (my copy of the builder's parity.py on my clone): `files: 15 lines: 668 668 blocks: 563 563 ids: 565 565 sents: 1430 1430 / parity: equal`.
- Hard-coding: grep for rule-file names, `HEADING`, `#{1,6}` and `lstrip("#")` in carry.py gives 1 hit (carry.py:225 = F2). Control: rule_cuts.py:122 hits the same `lstrip("#")`.

## Trail

- Read: dispatch d-2123l, builder dispatch d-2123k (DoD, mutants), spec part6 B15 lines (RULE HOMES D-5.1..D-5.8, D-6, BOTH WORLDS, CHECK KEYS, keys K24-K33, edges, test), review 2 (verdict, N1-N8), `git diff 3f160a1..8c0f3fb` of the four files, carry.py at 8c0f3fb (head_line, parse, cells_findings, Rules, proof/decider/row/blocks/id findings, rule_findings, off_line, guarded, main), rule_cuts.py (REL, regexes, CHECKS, config_of, in_set, kind_of, walk, parse), ratchets.utf8_of/text_file, test_carry.py (helpers, new tables), test_rule_cuts.py diff, commit message 8c0f3fb.
- Run: `python -B -m pytest forge/tests/test_carry.py forge/tests/test_rule_cuts.py forge/tests/test_refs.py -q` -> `284 passed in 57.22s`; `python -B forge/tools/carry.py check` -> exit 1, `carry: red, 2098 findings`; derive.py (counts above); mutants6.py -> `m1 killed (1 failed)`, `m2 killed (2 failed, 17 passed)`, `m3 killed (3 failed, 49 passed)`, `m4 killed (2 failed, 16 passed)`, `m5 killed (1 failed, 151 passed)`, `m6 killed (1 failed, 17 passed)`, `restored, hashes equal`; probe.py W1-W7 and probe2.py W8 (outputs quoted in the findings); parity.py (above); `git ls-files --eol` over the carry folder and the four files; `python -B forge/tools/refs.py check` -> `refs: green`.
