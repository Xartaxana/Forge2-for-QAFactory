# Critic verdict t-2123 part 2, round 3: card B15 carry.py / refs.py fix round (logic)

tier: claude-opus-5-5
diff: `git diff 1baf4ec a4eb275 -- forge/tools forge/tests` (commits f6b92d2, 4ea3f9e, a4eb275). This closes review t-2123-b15-carry-part2-r2 (finding 9, N1-N4) and the Lead's sibling items (k), (s), (c) (AR-27). It is the card's review after the closing round (D-22).

fix round (carry.py, refs.py): fit_with_fixes -- all eight items are fixed in code, and no live false green or false red was found. Three test findings are open (F1-F3, fix before merge); none blocks.
tests: fit_with_fixes -- 2 of my 4 mutants were killed on the round's own rows; 3 survived (F1: a row dropped into a comment; F2: the decider-only twice row is missing; F3: the `\b` guard has no row).
one road: fit -- no language, project or case branch. The new reds read data only (line counts per theme, status lines per card, tracked paths).
DUPLICATION AND CONSISTENCY: fit -- the `topic not judged` literal now stands once (TOPIC, carry.py). status_findings reuses card_index (an import, never a copy). I grepped `headings not judged` across tools, tests and specs: it is left only in the no-`--source-root` line, which is the card's text in CHECK KEYS (4), and that is another case.
CODE QUALITY: fit -- complexity by crap_ratchet.function_rows: theme_findings 15, theme_line 9, two_themes 6, same_findings 12, source_findings 12, carry check 12; refs check 15, PathJudge.word 10, card_index 13, words_of 5, status_findings 2. No new function is over 60 lines or 3 nesting levels. Observation, not a finding: refs check now reads every spec file twice (card_headings, then status_findings through card_index). No wrong output follows from that.
VARIETY: fit -- an unknown reading is now red (two decider/verdict lines, two status lines, a folder before a cut). A foreign root gets a printed line, and that is not green by silence.
architecture: fit -- f6b92d2, 4ea3f9e and a4eb275 each name AR-27. Producer and reader were walked: spec `- status:` -> card_index -> carry deferred/late (no live card changed, see Spot-checks); spec `- keys:` -> card_index -> carry proof_findings; themes file -> theme_line -> theme_findings (no view reads themes).
class completeness: walked the theme line names (decider, verdict: once, twice, both, malformed, absent), the `same as` lead forms (bare, colon, comma, semicolon, hyphen, a later position), the card lines (keys 1/2/3, status 1/2/3, status in two files) and the cut forms (folder `#`, `/#`, `::`; file `::`, `#`; a bare folder; a bare base; absolute inside; absolute outside; trailing punctuation). Leftovers: none in code.
probe: m1 survived, m2 survived, m3 survived, m4 killed (Trail)

## Items closed (input replayed by me)
9: fixed: carry.py TOPIC constant; the literal stands once under forge/tools (grep), and notes_of and dropped_view both print TOPIC.
N1: fixed: carry.py theme_line, two_themes, theme_findings. My probe gave these results. Two decider lines -> only `c1-themes.md: theme H3 has two decider lines`. Two verdict lines -> only `... two verdict lines`. One of each -> green. `architect 2026-11-26x` -> `l.md:15: theme H3 has no architect <date> decider`. `owner W-1` -> the same red. No decider line -> the same red. A trailing space -> green. A row citing a twice-lined theme gets no second red; `dropped`, `waiting`, `unplaced` and `late` exit 0 with no crash (none of them reads themes).
N2: fixed: carry.py same_findings. `same as`, `same as:` and `same as, ` -> `names no row id`. `same as: XX-1` and `same as XX-1` -> green, with XX-1 compared. `same as: XX-9` -> `no such row in carrier c1`. `kept, same as XX-9` (the words later) -> a plain row, green.
N3: fixed: carry.py source_findings. test_source_root asserts the `ghost` world under `C:/elsewhere`, which at the source root gives moved + frozen + heading reds. Under the foreign root it gives red == [] and `source not judged: forge/specs/recon/carry/l.md root C:/elsewhere is not the source root`. That row was green in my control run.
N4: fixed: test_carry.py expected-from line above test_source_root quotes `raise source commit, then freeze`.
(k): fixed: refs.py card_index. One line -> `- keys: K1 a`. Two lines -> `- keys: K1 a - keys: K2 b`. Three lines -> all three, in file order. Live: only C4-1 changes (K1-K5 now read).
(s): fixed: refs.py card_index + status_findings. Two status lines -> `forge/specs/t.md: card B5 has two status lines`, once. Three lines -> once. A heading in two files with one status line each -> once, naming the second file. One line -> green. Live: 0 of 93 cards have two status lines. base-vs-new card_index on the live tree: status diff [], so carry deferred/late/rows see no change.
(c): fixed: refs.py words_of + PathJudge.word. Live `refs.py check`: green, and of 1 live cut path-like word, 0 change their reading. `forge/specs#x`, `forge/specs/#x` and `forge/specs::f` -> red naming the uncut word. `forge/specs/s.md::f`, `forge/specs/s.md#a` and `forge/specs` -> green. `s.md::check` -> green; `gone.md::check` -> red `gone.md`. Absolute inside + folder `#x` -> red naming the uncut absolute word. `D:/Elsewhere/specs#x` keeps the note `not judged: outside the repository: D:/Elsewhere/specs`.

## Findings (new)
F1. fix before merge (tests) -- forge/tests/test_carry.py, the CELLS line that adds the B8 row. The row `(R(proof="none -- why"), "")` now stands inside the trailing comment `# B8: two keys lines (C4-1) (R(proof="none -- why"), ""),`, so it is no longer a row. Input: mutant m2 removes `|none -- \S.*` from proof_findings' form regex, and all 206 rows of test_carry.py pass. The live ledgers carry `none -- ` proofs (forge-hooks.1: 14 lines), so the CI `carry` row would go red on the mutant, but the test door no longer guards the form. Nothing in the spec removed the behaviour. Fix: move the row out of the comment.
F2. fix before merge (tests) -- test_carry.py test_theme_lines_twice tests only both names twice at once. Input: mutant m1 (theme_findings skips the row only when `seen["verdict"] > 1`) survives. Under m1, a theme with two decider lines (TH + `- decider: architect 2026-12-01`) judges its rows against the last date, against the Lead's decision ("rows citing that theme are then not judged against it"). The result is an extra red `is decided 2026-12-01: the row says 2026-11-26`. Fix: one row with the decider twice alone (expected: the one file red).
F3. fix before merge (tests) -- carry.py same_findings: the new `\b` after `same as` has no row. Input: mutant m3 drops `\b` and survives. Under m3, a note starting `same assessment ...` is read as `same as` + `sessment` -> red `same as names no row id`. That is a false red, which the old regex (`(?: |$)`) did not give. Live ledgers: 0 notes start `same as<letter>` (grep `same as[A-Za-z]` over forge/specs/recon/carry/: no hits; the positive control `same as` hits there), so it is not live. Fix: one green row, e.g. `same assessment`.

## Seam and class notes
- Limits: the complexity ceiling in forge/budgets.json is `crap_limit` 20 (crap_ratchet.limit_of). By complexity alone, refs check (15) and theme_findings (15) leave room for 5 more. The "AT 15" in the dispatch matches the forge's 15 line used in review r2, not the ratchet's complexity-alone row. The CRAP side depends on CI coverage, which I did not measure (estimate, not verified). Note: if 15 is the line the Lead keeps, the next branch in either function means splitting it first. theme_findings could move its seen/listing/verdict prelude into a helper.
- Per the Lead's decision, a row in an ambiguous theme that the theme does not list is silent until the theme is fixed. The file red keeps check red, so there is no false green.

## Spot-checks
- "refs: green" on the live tree: reproduced.
- "0 live backticked words cut after a folder": reproduced (1 cut path-like word, 0 change).
- "0 live cards carry two status lines": reproduced (0 of 93).
- Mutants t1-t6, c1 (builder's): not re-run. Mine are below.

## Trail
- Read: the diff (full), carry.py themes_of..theme_findings, proof_findings, Ctx, check notes, views registry; refs.py PathJudge, words_of, check, card_index; r2 verdict lines 9, N1-N4.
- Scratch tree: `git archive a4eb275` into scratchpad/t-2123-10/tree, then git init. Before probing, `git status --porcelain` -> 0 lines. Control: `python -B -m pytest forge/tests/test_carry.py forge/tests/test_refs.py -q` -> `269 passed in 35.71s`.
- Probes: scratchpad/t-2123-10/mut.py (byte copy, sha256 compare), one call each:
  - m1 carry.py `if max(seen.values(), default=0) > 1:` -> `if seen["verdict"] > 1:`: `206 passed`, outcome: survived.
  - m2 carry.py `|advice -- \S+|none -- \S.*", p)` -> `|advice -- \S+", p)`: `206 passed`, outcome: survived.
  - m3 carry.py `same as\b[:,]?` -> `same as[:,]?`: `206 passed`, outcome: survived.
  - m4 refs.py `(not cut, cut or w) if folder` -> `(not cut, w) if folder`: `1 failed, 56 passed`, AssertionError `tracked file: forge/specs#gone.md (door`, outcome: killed.
  - After the probes, `git status --porcelain` -> 0 lines.
- Edge scripts: scratchpad/t-2123-10/edges.py (N1, N2, views), cedges.py (c, s, k), live.py (live cut words, status, keys); base-vs-new card_index comparison against `git archive 1baf4ec forge/tools`.
- `python -B forge/tools/refs.py check` (worktree) -> `refs: green`.
