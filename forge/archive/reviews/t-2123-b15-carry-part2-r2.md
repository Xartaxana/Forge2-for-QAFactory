# Critic verdict t-2123 part 2, round 2: card B15 carry.py fix round

tier: claude-opus-5-5
diff: `git diff 2aa6fdd 3ddaa56 -- forge/tools/carry.py forge/tests/test_carry.py`; closes review t-2123-b15-carry-part2 (findings 1-11, three owed rows); card part6 `### B15` at 3ddaa56 (card wording of finding 11: d927d8c).

carry.py fix round: fit_with_fixes -- findings 1-8, 10, 11 fixed, 9 partly fixed; new findings N1-N4 (fix before merge, none blocks)
tests: fit_with_fixes -- the three owed rows are written; my 4 mutants were all killed; N4 (a stale expected-from line)
K17: fit_with_fixes -- the waiting note and the theme date are judged (findings 2, 5); N1 (two decider lines, the last wins)
K19: fit_with_fixes -- a missing id is red (finding 6); N2 (`same as:` with a colon is still read as a plain row)
K20: fit -- `withdrawn` has a row (XX-5 / A5 in test_views)
one road: fit -- no language, project or case branch; own_root compares data (the head `root:`) with the flag
DUPLICATION AND CONSISTENCY: fit_with_fixes -- the `topic not judged: no worklist-rows.yaml (B11)` literal still stands twice (carry.py notes_of, dropped_view); the rest is none found (grepped `dict(zip(COLS` -- the remaining sites in rule_findings, off_line and card_rows keep short rows on purpose, which is another shape; `re-freeze`, `parts not judged`)
CODE QUALITY: fit_with_fixes -- N3 (a note that claims less than is skipped); complexity re-measured with crap_ratchet.function_rows: theme_findings 14, same_findings 13, source_findings 12, late_since 11, heading_findings 10, theme_line 9, own_root 2, Ctx.load_topics 3; none over 15 in the diff (head_findings 16 is outside the diff and untouched); no function over 60 lines or 3 nesting levels
VARIETY: fit -- an unread source file now gives exit 2 (finding 1); a foreign root prints a line, never green silence
architecture: fit -- commit 3ddaa56 names AR-27, AR-28, AR-9; the touched producer/reader pairs were walked: theme file -> theme_findings, head `root:` -> source_findings, worklist rows -> check and dropped
class completeness: walked the reds of themes_of/theme_line (verdict and decider lines, each given once, twice, or absent), the `same as` note forms (bare, words, colon, comma, two ids, other carrier), the root rule (equal, trailing slash, letter case, other, missing), the git show failure modes (absent, directory, gitlink), and the `--since` refusals; leftovers are N1 and N2
probe: m-a killed, m-b killed, m-c killed, m-d killed (Trail)

## Closing the round-1 findings (input replayed in the scratch copy of 3ddaa56)
1. fixed: carry.py heading_findings reads `<sha>:./<p>` and turns a non-zero return code into Cannot. test_source_subfolder: `sub/a.md` with root `sub` -> reds `One`, `Two`; a gitlink `g.md` -> exit 2 naming `g.md`. A path absent at the sha never reaches show, because heading_findings takes only `p in at` (it gets the `frozen files differ` red instead). A directory is never listed by `ls-tree -r`. Root rule (my probe, own_root): equal True; trailing slash True; `c:\qafactory\FORGE-REPO` True; `C:/QAFactory/forge-rep` False; a relative flag is made absolute against the cwd, the same cwd `git -C` uses; no `root:` line -> False plus the red `head line root: missing`. Live: 19 of 19 ledgers have `root: C:/QAFactory/forge-repo`, and no `headings not judged` line prints.
2. fixed: a not-found row whose note is `theme H3 -> C9` or `theme H3: fits neither` -> green. The decision for each edge (probe): `theme H3->C9`, `theme H3 ->`, `theme H3 -> ` (the cell strips the trailing space, so the tail is empty), `theme H3: `, `theme H30 -> C9`, `theme H4 -> C9` and `Theme H3 -> C9` are all red `is now split`. A waiting row that the theme does not list -> red `row XX-1 is not listed in theme H3`, because the listing check comes first. The wrong date stays red too.
3. fixed: moved is judged only for `p in at`. test_source_root row `ghost.md` -> one red (`frozen files differ`). Live forge-skills.1: no `source moved` line.
4. fixed: `parts union not judged: no carrier glob` prints with and without `--source-root` (test_source_root, test_main row; live line 4).
5. fixed: the theme's `- decider: architect <date>` is read. Row 1999-01-01 -> red `is decided 2026-11-26`; no decider line -> red `has no decider`; the equal date -> green. Residuals are in N1.
6. fixed for `same as` alone and `same as the old one` (both red `names no row id`). `same as YY-1` (another carrier) -> red `no such row in carrier c1`. `same as XX-1, XX-9` judges XX-1 only. That is legal: ROW FORM reads a note that STARTS `same as <id>`. `same as XX-9, XX-1` -> red. The residual is N2.
7. fixed: XX-5 cites A5 `- status: withdrawn` and is listed in `dropped` and `waiting` (test_views). Narrowing the tuple to `("deferred",)` drops that line, so the row fails (builder's m6).
8. fixed: `late --since HEAD~2` (a tree with no refs.json) -> `cannot judge: --since HEAD~2: forge/refs.json ...` (test_late; my m-d killed it). `--since nope` -> `--since nope: not a commit here`.
9. partly fixed: notes_of uses rows_of, and dropped_view goes through `Ctx.load_topics`. An unreadable worklist-rows.yaml -> exit 2 in both `check` and `dropped` (test_unreadable_topics_are_exit_2_in_every_command). Not fixed: the literal `topic not judged: no worklist-rows.yaml (B11)` is still written twice, in carry.py notes_of and in dropped_view. That was the third clause of the round-1 finding. Fix before merge: one module constant, like `UNION`.
10. fixed: commit 3ddaa56 names AR-27, AR-28 and AR-9.
11. fixed: the red is `source moved since freeze: raise source commit, then freeze`, the card's wording at d927d8c (CHECK KEYS (4)).

Owed rows:
- fixed: the `(files)` group line `- *.md :: (files) -- why` -> green (test_source_root).
- fixed: the parts-union line, with and without a source root (test_source_root, test_main).
- fixed: a carried row whose card was not built at `--since` (`late --since HEAD~1`: x.py comes only in the last commit -> no `late since` line). The `c in built` filter is what holds it.

## The deviation and the three ledgers
Deviation (a foreign `root:` skips all of source_findings): correct. If it were not skipped, glob_files(src, sha) with a sha from another repository returns None and source_findings raises Cannot, so one foreign ledger would turn the whole check into exit 2. Moved, compared with the HEAD of a repository the ledger does not name, means nothing. The note under-states the skip, though: see N3.
The three `source moved` lines are real. They are not a residue of finding 3, since each path is in `at`. Input, `git -C C:/QAFactory/forge-repo rev-parse <sha>:<p>` against `HEAD:<p>` (HEAD acbfcfc3c):
- forge-hooks.1 `tools/journal_keys.py`: freeze 88ffd10e066f = blob at cf14bbe86; HEAD 03f79634c2dd; changed by b7bc5d9d0.
- forge-hooks.3 `tools/journal_echo.py`: freeze e2b86604b22f = blob at cf14bbe86; HEAD 471cb4b91472; changed by b7bc5d9d0.
- forge-rules.1 `CURRENT_CONTEXT.md`: freeze f4e7f9862f4b = blob at b01363a15; HEAD 55af826a408f; changed by 501a653a7.

## Findings (new)
N1. fix before merge -- carry.py theme_line: a theme holding two `- decider:` lines keeps the last one in silence. Input: TH plus `- decider: architect 2026-12-01`; a row citing `architect 2026-12-01 H3` -> green; a row citing 2026-11-26 -> red `is decided 2026-12-01`. The theme's date is unknown, and one reading passes (AR-27). The sibling in the same function: two `- verdict:` lines also keep the last. Neighbours: `- decider: architect 2026-11-26x` -> date 2026-11-26, green (the regex has no end anchor). `- decider: owner W-1` and `- decider: architect` -> red `has no decider`, though the line is present: the text lies, while the direction is safe. Fix: when a line repeats, red it as `headed twice` is handled; anchor the date; word the red as `has no architect <date> decider`.
N2. fix before merge -- carry.py same_findings: the regex needs a space or the end of the note after `same as`. A note that starts `same as:` or `same as, ` is therefore read as a plain row. Input: XX-2 noted `same as: XX-1` -> green, with nothing compared. `same as:` alone -> green, where K19 wants a missing id red. This is the residual of finding 6 in its own class. Fix: match `same as` up to a word boundary, then apply the existing ROW_ID check.
N3. fix before merge -- carry.py source_findings: for a foreign root the note says `headings not judged: <ledger> root <root> is not the source root`, but moved and frozen files are skipped as well. Input: test_source_root's `C:/elsewhere` row runs no moved check and no frozen-files check, so a reader takes those two as judged. A proposed text: `source not judged: ...`. The wording is the Lead's decision.
N4. fix before merge (tests) -- test_carry.py: the expected-from line above test_source_root still quotes `source moved since freeze: re-freeze`, while the asserted text is the card's new one. The source of the expected value is stale.

## Seam and class notes
glob_files reads `ls-tree` without `-z`, so a path with non-ASCII bytes is quoted and missed by every glob. This is outside the diff and latent: the old repository has 0 quoted paths among 7081 (`git ls-tree -r --name-only HEAD | grep -c '^"'`; control count 7081). The builder's live count was 290; on a git archive of 3ddaa56 I get 163. The not-judged lines and the moved set agree with the builder, so the gap is the ledger merges between the two states (estimate, not verified).

## Spot-checks
Live `check --source-root C:/QAFactory/forge-repo` on the archive: exit 1, `carry: red, 163 findings`, 14.4 s. Not-judged lines: `advice pages not judged` and the union line only. Moved: the three ledgers above. CRLF: the blobs are LF at both commits (`grep -c $'\r'` 0 / 0 for each file), unchanged.

## Trail
Read: round-1 verdict; the code and test diffs whole; carry.py glob_files, freeze_cmd, main; card B15 ROW FORM, DECIDER FORMS, THEMES, FIDELITY, SPLIT, CHECK KEYS, keys K17/K19/K20, WORLDS.
Control: scratch t-2123-8/tree = git archive 3ddaa56, git init, status clean; `python -B -m pytest forge/tests/test_carry.py -q` -> `199 passed in 27.62s`.
Probes: scratch t-2123-8/probe.py (edges 1, 2, 5, 6, outputs as quoted above).
Mutants: scratch t-2123-8/mut.py (byte copy, one replace, the narrow file, restore, sha256 a0c7f4812b3d2296 before and after each run, status clean after):
- m-a: waits regex `re.escape(tid)` -> `\S+`: killed `test_ledgers[files52-theme H3 is now split]`.
- m-b: own_root without normcase: killed `test_source_root`.
- m-c: `not ROW_ID.fullmatch(tok)` -> `not tok`: killed `test_ledgers[files68-same as names no row id]`.
- m-d: the `--since` wrap -> bare `raise`: killed `test_late`.
