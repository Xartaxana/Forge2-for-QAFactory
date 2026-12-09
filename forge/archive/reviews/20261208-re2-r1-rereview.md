# Re-review: collector card draft r6, RE2-R1 (critic t-9834JGZ, plan gate)

Reviewed: `forge/specs/20261130-collector-card-draft.md` at da07cbf (r6), the fix diff `git diff 1b549c3..da07cbf` on that file, against the prior verdict `forge/specs/reviews/20261208-re2-r1-review.md` (critic t-9827JGZ, unfit). The Lead's rulings RF1 (a) to RF5 (a) are taken as given. RF5 is not re-opened; its premise and its row list are measured below.

## Verdict lines

- draft r6 (RE2-R1, table R): fit_with_fixes -- B1 and F1-F6 are closed, measured in both engines. Three new fixes on r6 text: F7, F8, F9. None of them blocks.
- B1 (R1 cell, Go against Python `\s`): closed -- 40,000 random lines with no fold characters: Go r6 and Python r6 give the same spans, all groups (19,108 lines with a hit). Go r6's group `secret` equals Python r4's whole match on every line. All 24 literals x 6 engine rows pass in both engines.
- F1 (R2, R3, `key-assignment`, R4): closed -- R2, R3 and `key-assignment` show 0 differences between Go r6 and Python r4/live. For R4, Go keeps no Python-replaced character in clear. Go hits 605 more lines (wider, the safe side).
- F2 (delimiter kept, RF3): closed -- R1 qualifies the claim on lines `key-assignment` also matches. RF3 gains the row. KR1's quoted value is 10, under `key-assignment`'s 16.
- F3 (OB2-P14 K5): closed -- now a fixture row.
- F4 (RF2): closed -- K1's row positives and AD1-AD17 move into one Go test with KR1. `test_hooks.py` loses those rows (part 3b C4-10 amends holds the quoted words).
- F5 (manifest, head): closed -- part 3b's cards are the designer text. The parser file goes to no builder. L-183JGZ is in `forge/worklist.yaml` and `forge/board/plan.json`, and the parser draft carries its Superseded lines.
- F6 (one replacing site): closed -- the R intro and section 6 name `redact`. No other text has `collect.py` replace (grep below).
- N1-N6: closed. N4's facts hold (16 rows, 9 `token_regex`). N5: see the factory-node line.
- KR1 (tests): fit_with_fixes -- rows: R1 P1 (env line and comma; `DB_` prefix), P2 (line end), P3 (JSON, quoted 10, quote kept); N1 (`(`), N2 (7 characters); engine rows E1 (each side of `=`), E2 (after the value, then `(`), E3 (inside a quoted value, after 4 characters), E4 (R2 colon), E5 (R3 bearer), E6 (`key-assignment`); the control (r4's end, an RE2-only refusal). 150 samples gave the expected hit counts and kept tails in both engines. N7 applies.
- class completeness: walked the engine axes `\s` (R1-R4, `key-assignment`), `(?i)` folding over a-z for every code point, and leading and trailing `\b` (R3, R4, R9, R10), plus refusals of `\L`, `\u`, `\x{}`, `\pZ` and `\z`. Open: F7 (R4 under RF5 is missing from RF5's list).
- one road: fit -- no language, project or host branch. `\L` is data, expanded in the row's JSON. If it is left unexpanded or written as a regex `\u`, Go's `load` refuses (measured), so it fails closed.
- factory node: fit_with_fixes -- `free agent: no` with a reason. `project differs:` names the dialect road (role first, her confirmation, AR-9). It misses one form her rows meet (F9).
- VARIETY: fit_with_fixes -- whitespace now reads alike in both engines (measured). The sentence names only that shape. The draft's own RF5 and R10 name two more shapes on which RE2 misses (F8). Neither stops a stage.
- DUPLICATION AND CONSISTENCY: none found: grepped `collect.py` with `replac|redact` over the draft (one hit, section 6, "replace only through it").
- CODE QUALITY: n/a -- plan gate, no code.
- probe: none -- plan gate, no code. The engine runs are experiments on synthetic lines, not mutants.

## Findings

F7 (fix, not blocking; R4 cell, RF5, small choices). RF5's premise is now measured. Go `(?i)` folds k to U+212A and s to U+017F, as Python does. Only Python also folds i to U+0130 and U+0131. RF5 lists R1, R2 and `key-assignment`. R4's `(?i)\b[a-z][a-z0-9+.-]*://` belongs in the same class. Input `ı://user:passw0rd@host` (U+0131 as the scheme): Python 1 hit, Go 0 hits, so the password stays in clear under RE2. The same holds for any scheme ending in U+0130 or U+0131. Also, the small-choices sentence "leading `\b` (R3, R4, R9, R10) before an ASCII letter only widens under RE2" is false for R4. Under `(?i)`, `[a-z]` also matches U+017F and U+212A in both engines. Go's span then starts one character later: in 765 spans Python replaces a leading U+017F and Go leaves it. The password is still covered there. Fix: R4's cell gains the RF5 residual "under RE2 a scheme ending in U+0130 or U+0131". RF5's list gains R4. The sentence is qualified for R4.

F8 (fix, not blocking; section 6 Invariants, the variety sentence). "variety: one shape met -- a project text's whitespace ... no silent default" leaves out two shapes the draft itself names: a key cased with U+0130 or U+0131 (RF5 (a), R1, R2, `key-assignment`, and R4 per F7), and an R10 key ending in `-` glued to a non-ASCII word character. Measured: 611 Python spans that Go lacks, every one of that form. On both shapes RE2 misses where today's engine hits. Fix: the sentence names them as named residuals (RF5 (a), R10), so the variety walk matches the table.

F9 (fix, not blocking; section 6 Invariants, `project differs:`). RULES (Universality: Every factory node) asks for the road for each form the node fixes that a project can hold another way. The group rule (RF1, applied in `redact`) also binds her `secret_patterns` rows. Take a project row whose group named `secret` captures the key, for example a pattern with that group around an upper-case name, then `_KEY=` and the value. `redact` replaces only the name, and the value stays in clear. Fix: `project differs:` names the rule as a form her rows meet. Road: the conductor's priced option shows which span gets replaced, and her confirmation is the source (AR-9, the same road the answer already names for the dialect).

N7 (note; KR1 engine rows). "beside `key-assignment`'s `=`" lets a builder test one side only. Then a mutant that drops `\L` from the other `[\s\L]*` survives. Write "on each side of", as R1's row does.

N8 (note; the head's r6 measurement). The r6 line says 39495 B. `wc -c` at da07cbf gives 39,975 B. The difference is the ruling line itself (479 B with its newline), so the figure was taken before that line went in. The file is 25 B under the 40,000-byte cap, so F7-F9 must be byte-neutral (for example by trimming the r6 fix list or trail r6), or the file splits (RF4 (b)'s road).

N9 (note; estimates now verified). These labels can drop "estimate":
- RF5's folding premise (F7).
- R10's `\b` residual (F8's count).
- "Python's 29 = the `str.isspace` set": equal sets over all code points.
- "Go refuses `\u`": refused, while Python accepts `\u00a0`.
- "both engines refuse an unexpanded `\L`": refused in a class and bare.
- "Python refuses `\x{...}`, `\pZ`, `\z`": refused on 3.13, and Go accepts all three.

## Seam and class notes

- Part 3b C4-10 amends holds «R5 widened», the anchor for the `key-assignment` amend. It also holds «`test_hooks.py`: a row per new pattern and per AD item», the text RF2 (a) removes. Both anchors exist at HEAD.
- `secret_scan.py` splits lines on `\n` and compiles rows with Python `re` after `json.loads`. The `\u` escapes decode to characters, so the stand-in reads r6 rows the way Go does (whitespace axis 0 differences). A CRLF line ends in `\r`, which is in both `\s` sets.

## Spot-checks

- Compile, go1.24.7 and Python 3.13.18: R1-R6, R8-R10 and `key-assignment`, with `\L` expanded and `\|` read as `|`, all ok. Positive controls: r4's R1 is refused by Go (`(?=`), and raw `\L` cells are refused by both engines.
- Live `key-assignment` with `\s*` read as `[\s\L]*` equals the draft's line byte for byte (extract.py: True).
- Fold set (30,000 lines with U+0130, U+0131, U+017F, U+212A and non-ASCII letters): R1 has 708 lines where Python hits and Go does not, all on U+0130/U+0131 keys (RF5, named). R2 and R3: 0. `key-assignment`: 60, all on U+0130.

## Trail

Read: the prior verdict; the fix diff; the live table; `secret_scan.py` (`check_row`, `scan`); `factory/RULES.md` Universality; part 3b C4-10 amends; L-183JGZ in worklist and plan; the AD list.
Ran in `scratchpad/t-9834JGZ-1`:
- `extract.py`: cells of r6 at da07cbf and r4 at 04ede00 into rows.json. Output: "L count 24", "live_KA == r6_KA ...: True".
- `gen.py 11 30000` and `gen.py 23 40000` with `asciify.py`. Output: "python \s count 29 isspace count 29 equal sets True".
- `main.go`: Go spans.
- `cmp.py` and `dir.py`. Whitespace axis: "R1 go r6 group secret vs python r4 whole: lines 40000 with a hit 19108 differ 0"; "R4: python-hit go-miss lines 0; go-hit python-miss lines 605". Fold set: as in the spot-checks.
- `fold/main.go` and `fold.py`. Output: "go fold k [U+212A]", "go fold s [U+017F]", "py fold i ['U+0130', 'U+0131']", "R10 python spans go lacks, by kind: {'dash+nonascii-word': 611}", "R4 chars python replaces and go leaves: {"'\\u017f'": 765}".
- `ues/main.go`: "invalid escape sequence: `\u`".
- `kr1.py`: "cases 152 failing 1". The one failure is the F7 R4 sample, which I added as an RF5 probe; it is not a KR1 row.
- `wc -c`: 39975.
