# Re-review: spec walk phase 1b draft r1 -- knowledge and adoption (t-9599, critic, 08.12.2026)

Object: `forge/specs/20261208-spec-walk-p1b-knowledge-adoption-draft.md` r1 at 8dd7168 (38553 bytes). First verdict: `forge/specs/reviews/20261208-spec-walk-p1b-review.md` (F1-F10). Seams: `forge/specs/20261208-spec-walk-p1-seams.md`, with the refined S1, S2 and S11. Siblings were read only at the seams.

## Verdict lines

- p1b draft r1: blocker -- 2 blocking findings (N1 S1 outward test, N2 S2 places refusal); failure_class: spec. The draft followed the S1/S2 text that held before the Lead refined them, and it asked about both points (forks Q2, Q1).
- tests (C3-6 `test:` and K rows): fit_with_fixes -- K8-K10 and the battery were added. No K row covers a place found inside or outside the granted roots (N2), and the battery has no stated outcome for `--source` (N3).
- one road: blocker -- `run_stage.py` decides "outward" with a test of its own ("target is not `person`"). The refined S1 uses X5's field `outward: true` (N1).
- factory node: fit_with_fixes -- the `project differs:` line for the places is stale (N2).
- VARIETY: fit_with_fixes -- axis 6 is unchanged in r1. The rights list in 2.1 widens "result places" past S2 (N2).
- duplication and consistency: N1, N2 and N3 each put one seam in two forms across the drafts. Nothing else found. Grepped: `outward: true`, `F780|private-use`, `inside (the )?roots|granted roots`, `export_md`, readers clauses.
- code quality: n/a -- a spec draft.
- class completeness: for each refined seam I walked every place in p1b that restates it: section 1 lines, 2.1, 2.3 rows/notes/project differs/edges/K/test, section 5 C4-1/A10 (3), forks, and Fix round 2. All the places are listed under N1-N3.
- probe: none -- a docs-only gate on a spec draft; no code.

## First verdict, one line each

- F1: partly fixed -- 2.3 has four rows with S2's defaults and readers, 2.1 has the key list, and the section 7 row is there. The places' `source_must_be`/`asked_when` do not follow refined S2 -> N2.
- F2: partly fixed -- the G6.P refusal is gone (2.3 `stops_waived` note: "any stop id accepted, G6.P included, no refusal on `set`"; K8), and only `answer:<qid>` counts. Exception (a) still uses the old outward test -> N1.
- F3: fixed -- 2.3 `stand` row (`account`, `secret_names`: person), K10, the edge, section 5 A9 and A10 (3).
- F4: fixed -- the readers of `accept_target`/`doc_language` match S8 and p1a C3-7. `export_md` occurs at lines 159, 185, 194, 202, 211, none of them in 2.3. Control: `docs_build` occurs at 87 and 95, inside 2.3.
- F5: fixed -- section 5 A8 is S9 verbatim, and the 2.3 note names reader `world.py hunks`.
- F6: fixed -- the `asked_when` cells of `work_root` and `who_answers`.
- F7: fixed -- 2.1 RECORD, 2.3 Entries and the edges.
- F8: fixed -- edges, K9 and the battery row. A residue on non-value scalars -> N3.
- F9: fixed -- (a) the `since` column: 15 rows x 7 columns, which matches the DoD. (b) Through S6: the DoD owns only the section-2 passages, and p1c carries X7 (F26), the C3-1 `outcome` with `asked`, C38 and the C3-3 `knowledge_outcome`.
- F10: fixed -- the section 5 A10 (2) text; the RULES producer line names C0-4 `arm.py prepare`.

## Seams that name this draft

- S1: written differently -> N1. The other parts match: person-only, `answer:<qid>` only, any stop id, the report line, exception (b), ORDER.
- S2: written differently -> N2. The numbers, readers and `since` match.
- S3, S4, S5, S7: these seams do not name p1b; n/a.
- S6: matches -- section 4 is one pointer, and p1c F26/C3-1/C38/C3-3 carry the text.
- S8: matches -- the readers in the 2.3 table are the same as p1a C3-7 ("readers `docs_build.py`, `exit_check.py`, `context.py`").
- S9: matches verbatim.
- S10: matches -- the `stand` row and the A10 (3) amend.
- S11: the value edge matches (65536 bytes, `.bin`, empty value refused). The decode line differs -> N3.
- S12: matches -- the RULES producer line, and p1c section 5 carries the S12 sentence verbatim.

## New findings

N1 (blocking; 2.3 `stops_waived` note, section 5 C4-1; seam S1; one road). Draft: "G6.P in a story with an outward write (any `delivery` row whose target is not `person`; fork Q2)". Refined S1: "any `delivery` row whose target has `outward: true` in C3-7's `delivery-targets.yaml`; the default `md` preview is not outward". p1c F15 and C9 say the same as S1. p1c K6 says "G6.P with an `outward: true` delivery target is asked, with only `md` skipped". p1a C3-7 names `run_stage.py` as a reader of `outward` and cites "C4-1 amend by p1b", but p1b's C4-1 line does not carry that read. Input: a story whose only delivery is a `md` row, with `stops_waived: [G6.P]` from an `ask.py` answer. p1b says ask G6.P; S1 and p1c K6 say skip. This breaks decision 1 ("стори без записи наружу не ждёт зря"), and the one mover has two contradicting specs. Smallest fix:
- In the 2.3 note, replace the clause with S1's text.
- Section 5 C4-1: "never G6.P in a story with a `delivery` row whose target has `outward: true` (C3-7)".
- p1b's error direction ("any doubt ... keeps G6.P") already covers a target with no row (p1a: counts as outward).
- Drop fork Q2 and "the outward test: fork Q2" from Fix round 2.

N2 (blocking: the F1 fix brought a new refusal; 2.3 rows `docs_place` and `evidence_place`, the note line under the table, project differs; seam S2). Draft cells: `asked_when` "a project folder ... found -> one question", `source_must_be` "person (S2)"; note: "a found folder is proposed through `ask.py ask --about knowledge:<key>`, never set from `found:`". Refined S2 instead: "`source_must_be: any` for a place inside roots the person already granted (`repositories`, `work_root`): a found project folder there is the project's way and is followed without a question ...; a place outside those roots is person-only". p1a C3-5 "Where" and p1c F11 follow S2. Input: `knowledge.py set docs_place --value qa/reports --source found:<how>`, with `qa/` under a `repositories` root. p1b refuses it (A10 door, one question); S2, p1a and p1c follow it without a question. The same class is in five more places: the 2.1 rights list ("result places"), the section 1 A10 line ("result places: S2, fork Q1"), the `project differs:` line for places, the section 5 A10 (3) list, and fork Q1 plus the Fix round 2 F1 line. Smallest fix:
- Both rows: `source_must_be` "any inside `repositories`/`work_root` roots; person outside (S2, decision 8)"; `asked_when` "a place outside the granted roots -> one question".
- The column definition `(any | person, A10)` gains this place rule.
- The note: a found folder inside the granted roots is set `found:<how>`; one outside is proposed through `ask.py`.
- 2.1 and A10 (3): "result places outside the granted roots".
- Split the project differs line.
- Add a K row (found inside -> stored; found outside -> refused with its door) and an edge.
- Drop Q1.

N3 (fix before merge; 2.3 CLI bullet "Same lock and atomic write as C3-1; bytes decoded with `surrogateescape` (S11)", the edges, the `test:` row; seam S11). Refined S11 adds the step "each escaped byte (U+DC80..U+DCFF) is mapped to U+F780..U+F7FF before the YAML reader, restored per scalar". p1b drops that step; p1c C3-1 carries it. S11 sends "a scalar holding escaped bytes" to a `.bin`, but the p1b edge covers only "a key value or entry text". Input: `add --text ok --source "<words with byte 0xE9>"`. No outcome is stated, and the test row's "kept as `.bin` or refused" leaves the expected value with no source. Smallest fix:
- The CLI bullet: "bytes read as C3-1 reads them (S11: `surrogateescape`, escaped bytes mapped around the YAML reader)".
- The edge: "any scalar (value, text, verbatim source words, link) holding escaped bytes or over 65536 bytes -> `.bin`".
- The battery row: `--source` non-UTF-8 -> `.bin`.

Edge checks: the fixes bring no new fixed template. The size limit (65536) and the empty-value refusal are S11's. The empty `--text` refusal was already in r0 (r0 edges: "an empty `--text` -> refused"). The `stand` and `stops_waived` refusals are S10's and S1's. The only unseamed refusal is N2. No right is taken from found text. No stop can be waived against decision 1; N1 errs the other way and breaks decision 1 by over-asking.

## Spot-checks

- Old quotes, `grep -cF` at 8dd7168:
  - Frame: "- Key: `key`, `default`, `absent_means`, `asked_when`. Value:" 1; "how results are accepted (target id, C3-7), doc language, `marathon_minutes`." 1; "- axis 2: held by key|role -- surface kind;" 1; `reason "no tool for this surface".` 1.
  - Part 3: "- Delivers: `knowledge-keys.yaml` rows `key`, `default`," 1; "battery on `--value`/`--source` (10 KB, newline, non-UTF-8, empty) | rule 11." 1.
  - Control of the same shape: "amended by:" 7 in part 3, which shows the count is not capped at 1.
- "(F4)" in the `doc_language` absent_means cell is the old row's own text (part 3 `doc_language | \`en\` | English, printed (F4) |`), not a review id.
- Negatives with controls (same `grep -n -i`):
  - `outward: true`: p1b only line 207 (fork Q2); p1c lines 81, 154, 157; seams line 10.
  - `F780|private-use`: p1b none; p1c 135, 296; seams 20.
  - `inside (the )?roots|granted roots|roots the person (already )?granted`: p1b none; p1c 71; seams 11.
- Size: 38553 bytes, under the 40,000 cap.

## Trail

- Read in full: the first verdict, the draft r1 and the seams file.
- Plan: decision 1 (line read with sed, the plan's own number 1).
- p1c: grep of the seam terms, then lines 81, 135 and 154 in full.
- p1a: grep of `C3-6|accept_target|doc_language|export_md|docs_place|evidence_place|stops_waived`, then the line 140 readers clause.
- r0: `git show a9598ad:<draft>` into scratchpad, then a grep of `refus|empty|65536|nothing to record|waiv`; line 114 has "an empty `--text` -> refused".
- Commands: `git rev-parse --short HEAD` -> 8dd7168; `git diff --stat a9598ad 8dd7168` -> p1b 221 lines changed; the old-quote counts and negatives as above.
