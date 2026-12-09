OB-2 draft r1 (t-9785JGZ fix round, plan gate): fit_with_fixes -- F1-F12, F-OB2-5 and F-OB2-6 fixed; 5 new findings, none blocking (F13-F17)

# Re-review of the OB-2 onboarding extras draft r1 (t-9805JGZ, critic, 08.12.2026; base da6ab52, head 24c09a15519a)

## Verdict lines
- F1 PEM body: fixed -- R5 becomes a `block_regex` row, header to END or to the end of the text (OB2-P21). `hits` and `redact` read it (P12), and the K3 door names the whole block (P8). Block rows are added to C4-11 K5, C4-3 K1b, C4-9 K3, C4-10 K1 and C4-5 test (P14, P5, P18, P22, P23). `check_row` `KINDS` is named and the change rides the switch (P21). The residual is dropped from P4.
- F2 decoded views: fixed by (b) -- the table gets a `decode` key (P20, P21), `redact` reads word views and maps a view match back to raw words (P12), C4-9 and its read-back go through `redact` (P9), and K5 and K1b gain encoded rows. P4's "net" premise is corrected.
- F3: fixed -- A9's two sentences are reworded (P17, each Old counted 1 in part 4-2); A25 is a `hits` refuser, unchanged (P12, P13).
- F4: fixed -- an empty-matching row is malformed (P12, P25, K5) and a zero-length match is no match; the residue takes the C4-5/C4-9 door (P3). The "always a project row" claim is false (F15).
- F5: fixed (P3, P5). F6: fixed (P19, P23, P24). F7: fixed (P2 anchored on keys). F8: fixed (P26, P1, edges passage cut). F9: fixed (section 5). F10: fixed (P12, sections 7, 8). F11: fixed ("when present", ORDER note). F12: fixed (P6).
- F-OB2-5 (b): fixed (see F1). F-OB2-6 (b): fixed (see F2).
- Lead's rulings: held -- SD-1 is `L-175JGZ` in `forge/board/plan.json` and `forge/worklist.yaml`, and its residual is named in P4 and section 5. F-OB2-9 (a) is named in P4, and the K3 door says header to END.
- Literal key header: fit -- `BEGIN` occurs once, in words; no header line.
- Size: fit -- 36,392 bytes (`wc -c`); the draft's trail still says "about 38,500" (stale).
- Every Old once: fit -- 28 Olds, each counted 1 (part 2b 3, part 3b 22, part 4 1, part 4-2 2).
- No overlap: fit -- one overlap, go-followups G41 on P12's Old, and G41 has landed (New counted 1). The stops-free-words hits are its `Old: «x»` form line.
- Usable doors: fit_with_fixes -- they hold for a project-row residue, the unreadable table, the empty-matching row and K3. A table-row residue gets a misleading door (F15).
- W-405JGZ: fit -- P4 lists edges, not roads; A2 carries the general road.
- tests (Q5): fit_with_fixes -- F17; no page-wording pin (AR-29).
- readers: fit -- section 7's grep reproduced (`secret_scan.py` 5, `pre-commit` 1, `mechanisms.json` 2, `test_hooks.py` 8, `words.py` 1). The stale-base check the draft did not measure: base da6ab52 contains origin/main d19be45e: yes.
- one road (Q12): fit -- no language, runner or project branch.
- factory node: fit -- `project differs:` and `free agent: no` are answered (section 2, P27).
- VARIETY: fit -- unknown runner gives `summary: unknown`; a waived G3.P gives the 2e question; an absent `decode` falls back to named internal values.
- architecture: fit_with_fixes -- AR-1, AR-2, AR-9, AR-15, AR-16, P13, P15, P31, N9 and C1-5 placement are named; AR-15's "one file" is broken by the draft's own default (F13).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F13, F14 (grepped the draft for `8 and 3`, `keep their shape`, `also returns`).
- CODE QUALITY: none found -- plan gate, no code; grepped for nested backticks in door texts: none.
- class completeness: siblings walked -- C4-9, C4-10 R5, C4-11, A9, A25, X5 and the OB-1 secret edge hold. Two axes stay open: encoding x block kind (F16) and value class x residue (F15). Neighbours: C4-9 K4 holds (conservative); C4-10 owns "(rows)" (F13). An analog outside OB-2 is seam note 1.
- probe: none -- plan gate, no new behaviour in a tree.

## Findings
F13 (fix before merge, OB2-P12, P21, section 6 item 9, section 8 DoD). R18's limits get two homes. "absent -> R18's 8 and 3" puts the constants in the parser, and the table's `decode` holds them too. Section 8 says "decode limits in one file", so the check fails, or its grep misses the parser. A neighbour has the same gap: C4-10 owns the table "(rows)", and `decode` is a top-level key outside that. Fix: one home. Either the real table must carry `decode` and an absent key is refused (`FIX` in `forge/tests/test_hooks.py` gains it, in C4-10's owns), or the DoD names the parser default as the home and the key as its override. Either way one passage widens C4-10's owns to "(rows, `decode`)". The choice is the Lead's.

F14 (fix before merge, OB2-P12 vs section 7). `load`'s shape is stated two ways. P12 says "`load` also returns the table's `decode`", while section 7 says the callers keep the shape ("`load`, `hits` keep their shape"). C4-11 K4 requires parity with `load_table`, and the subcommand `load` prints rows. Returning (rows, decode) breaks five callers and K4. Keeping the shape leaves `decode` with no carrier, and `redact(table, text)` never defines `table`. Fix: name the carrier in P12, for example a table value whose rows read as today plus `decode`. Section 7 then follows it.

F15 (fix before merge, OB2-P3, P12). A residue can come from a table row. P3 says it is "always a project row, the table's value classes excluding `<`". That is false for R2 (`[^\r\n]+`) and R4 (`[^/\s@]+`). Input: a `stand` value `ab/cdefgh`, and her answer `the db is postgres://admin:ab/cdefgh@db:5432`. On the raw line R4 finds no match (the `/` stops it). The literal row replaces the value, and the rescan finds R4 `url-userinfo-password` over `postgres://admin:<secret>@` (measured, Python `re`). The answer is refused, and its door asks about `knowledge:secret_patterns`, where no answer changes a table row. Only "send it again without that part" works. A value with a space takes the same path. K5's own residue row shows that "outside the tokens" means "not wholly inside one". Fix: replace a table-row residue's span too (merged, toward over-redacting) and keep the refusal for project rows. Correct the sentence and add a K5 row.

F16 (fix before merge, OB2-P12, P4). A percent-encoded key block passes. P12 reads `block_regex` "on the raw text" only, while R18, landed by P20, says the redactor scans the decoded views too. Input: a key block encoded as one word (`%20`, `%0A`). The raw header form does not match, and R1 needs `private[_-]?key` with no space between. So it is stored, and the C4-9 read-back passes it. Fix: block rows also read word views (an encoded block is one word, mapped back by small choice 13), with a K5 row, or name the gap in P4's residuals.

F17 (fix before merge, tests, OB2-P5, P6). The `test_ask.py` set repeats parser rows that `ask.py` has no branch for. "The block without its END line" and the JSON-escaped twin duplicate `test_secret_rows.py` redact {key block with and without END, encoded views} (P15, K5). Keep one block row and one encoded row at the `ask.py` door; cut those two (weakest).

## Seam and class notes
1. An analog outside OB-2 (C4-10's zone, table R in `forge/specs/20261130-collector-card-draft.md` section 5). R1 `key-named-value` ends in the lookahead `(?=[\s"',;<]|$)`. GQ11 (a) makes the parser RE2, and Go 1.24.7 refuses it (`invalid or unsupported Perl syntax: (?=`, measured). Once R1 lands as written, `load` refuses the table and every gate fails closed. GQ11's "no row changes" was measured on today's table. Proposed node RE2-R1 (rewrite R1 without lookahead; a K1 row compiling table R under RE2), owner: the Lead's tier (C4-10 / go-followups). OB-2's R1 traces hold once that node lands.
2. P21's block row works in RE2. I measured it in Go with `(?s)`, a lazy run and `\z`: it stops at END and reaches the end with no END. "The same header form" reads as a regex form, not a backreference.
3. Order: neither the parser nor the switch is built (`KINDS` is unchanged, there is no `factory/tools/`). The parser precedes the switch, so the cards landing first breaks nothing.

## Spot-checks
- Pasted token. `ask.py answer` runs `load(root, knowledge)` and `redact`: `<secret>` is stored with an empty residue and one `notice` row `secret_removed` in `chat_language` (P3). Hooked: K3 refuses; its door leads to `<secret>` plus `--secret-removed`, which is allowed (P23) and told once. Holds.
- Pasted key block (a header line naming an OpenSSH private key, three body lines, an END line). The raw `block_regex` match gives one `<secret>` header to END, the rescan is clean, the answer is stored and she is told once. Without an END line the rest of the text is replaced. Hooked: the block is reported at the header line, and the door says header to END. Holds for the raw form; the encoded form fails (F16).
- Project row `[0-9]*`. `load` refuses it, naming the row (P12, P25). The answer is redacted by the table alone and stored, and a gap line names the door `ask.py ask --form critical --about knowledge:secret_patterns`. Her answer to that question is redacted by the table alone, so there is no deadlock. Holds.
- Premises re-run: `load_table` reads only `schema` and `rows`, so `decode` is accepted today; `check_row` refuses a third kind; G41 has landed; the parser is Go (D-40, GQ11 (a)), so `\z` is valid (Python 3.13 would refuse it).

## Trail
- Read: review t-9793JGZ; the r1 draft whole; `git diff --stat da6ab52 24c09a15519a`. Part 3b: C4-3; C4-5 keys, edges, test; C4-9 Delivers, K3, K4, test; C4-10 and C4-11 whole. A9 masking (part 4-2); A25 refusals (part 5); C1-5 edge and C1-8 (part 2). Table R. GQ11 and G33-G41. `secret_scan.py` `KINDS`, `check_row`, `load_table`. `test_hooks.py` `FIX`. The live table. W-126, W-408JGZ..W-410JGZ. L-175JGZ.
- Commands (scratchpad `t-9805JGZ-1/`):
  - `olds.py`: 28 Olds, each counted 1.
  - `overlap.py`: 33 spans; one overlap, G41, landed.
  - Python R4 check: raw `None`, after replacement `postgres://admin:<secret>@`.
  - `go run main.go` (go1.24.7): lookahead refused; block leaves `"\ntail"`; no END reaches the end `true`.
  - `git merge-base --is-ancestor origin/main da6ab52`: yes.
  - `grep -c BEGIN` on the draft: 1.
  - `wc -c` on the draft: 36,392.
  - `python -B forge/tools/refs.py check`: `refs: green` (hand-back).
