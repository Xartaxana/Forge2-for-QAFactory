# Critic t-9247: review of t-9246 (card G1 of t-9228), measure/seeded/EXAMS.md at 7967ecd

Reviewed: `git -C C:/QAFactory/forge2-wt/t-9246 diff origin/main w/t-9246` (7967ecd, parent 8db8861 = origin/main; one file, +133 -26) against the accepted drafts forge/specs/20261202-exam-guide-draft.md, -2.md, -3.md (t-9228 tree, last commit d95a5e7, `git status --porcelain forge/specs` empty) and card G1 (draft part 1, section 8).

## Verdict lines

- measure/seeded/EXAMS.md at 7967ecd: fit -- equals the three drafts' guide text with C1 C2 C3 C10 C11 C12 applied and all 12 `[kept` lines resolved to the old text with exactly their named edits; every card DoD check holds; no finding.
- G1 work (1) byte copy of the old file outside the tree: fit -- scratchpad t-9246-1/EXAMS.md.old equals `git show origin/main:measure/seeded/EXAMS.md` after CR strip (cmp silent); it is the CRLF working-tree form.
- G1 work (2) part 1, then part 2, then part 3 guide text: fit -- a line diff (difflib, my own script) of BEGIN..END of the three drafts against the file shows equal hunks everywhere except the C edits and the `[kept` lines; each junction is one blank line (file lines 91, 183), one trailing newline.
- G1 work (3) C1 C2 C3 C10 C11 C12, exactly as written: fit -- the quoted new text of C1, C2, C3, C10, C11 each occurs once, as a whole line, at file lines 18, 80, 77, 79, 78; C3 sits right after "One key per item" (line 76); C10, C11, C2 replace their bullets in place (order Severity, Key review, Judge calibration kept); C12's sentence replacement and " (L-127 closes it)" before the full stop are on lines 56, 57.
- G1 work (4) every `[kept` line byte-identical but for its named edits: fit -- 12 lines, 26 old lines; per line below (Spot-checks).
- G1 work (5) nothing of the drafts' heads enters the file: fit -- no non-equal diff hunk outside (3) and (4), so every other line is draft guide text; no "Revision", "Trail", BEGIN/END or `(guide)` line in the file.
- G1 fork clause (forks answered other than recommended edit only their lines): fit -- F2 as (c) is carried by C12 (applied); F8 (c), F1 (a), F7 (a) are already in the part 2 and part 3 text; the builder added no edit of its own.
- G1 order (J1, L-124, L-127 after G1 merges): fit -- the anchors those nodes edit exist in the merged text: L-127 lines 56, 57 and the not-found Grep on line 142; J1 line 130 (NOT BUILT); L-124 line 133 (NOT BUILT).
- DoD: no Cyrillic character: fit -- 0 bytes over 127 in the file (python count over the decoded text).
- DoD: no `[kept:` left: fit -- 0 lines contain `[kept`.
- DoD: every `seeded.py` command uses a subcommand and flags of seeded.py `main`: fit -- 13 command occurrences (lines 18, 98, 100, 101, 104 x2, 113, 133 x2, 136, 139, 147, 80) checked per subcommand against `main` (run: --set --role --model --arm --repeat --root; score: --set --date --table --rule --root; judge: --set --task --answer --root; due: --root); the only foreign flag is `--outages`, on line 133 only, both times inside the outage bullet and marked "node L-124, NOT BUILT"; the other 10 `seeded.py` hits are prose or the file name (lines 3, 16, 75, 96, 103 x2, 105, 125, 133, 219: `claim_dir`, `days_of`, "seeded.py step", "refuses", "cannot tell").
- DoD: sections 1 to 10 in order: fit -- headings: Part A, ### 1 .. ### 5, Part B, ### 6 .. ### 9, Part C, ### 10, 10.1, 10.2, 10.3 (lines 9 to 221).
- DoD: section 2's Opus bullet byte-identical: fit -- old line 19 occurs verbatim at new line 38.
- DoD: every L- key cited exists in forge/worklist.yaml: fit -- 12 keys (L-74, L-83, L-102, L-107, L-115, L-122, L-124, L-125, L-127, L-128, L-129, L-130), each 1 `"id"` hit in w/t-9246:forge/worklist.yaml; positive control L-122 found at its row; the 19 W- keys cited each 1 hit in owner-words.yaml; `refs.py check` green.
- Lead's witness: fit -- 60170 bytes (wc -c of the working-tree file), 0 non-ASCII, 0 `[kept`, `--outages` only on line 133, `refs: green` reproduced, owns diff = EXAMS.md only (diff --stat).
- Tests: fit -- `test: none` is the card's own line (a document); no new behaviour, no row owed.
- probe: none -- docs-only diff, no new behaviour; the control is the rebuild below.
- DUPLICATION AND CONSISTENCY: none found: grepped the file for duplicate lines against the old file (every carried old line occurs once) and the drafts' C texts (one hit each); a rule twice outside this file (forge/calibration.md repeating section 6) is the plan's named analog in the Lead's zone, not this diff's.
- CODE QUALITY: none found: no code in the diff (one Markdown file); the builder's scratch script is not product.
- One road: fit -- no language, project or case reaches a shared mechanism; a measure/ document.
- Factory node: fit -- not a factory node (draft section 1: `project differs: n/a, free agent: n/a`).
- VARIETY: fit -- the draft's own walk (`variety: none`, the harness axis is F1, Part C) stands; the diff adds nothing past the drafts.
- Architecture: fit -- no AR-n invariant touched (document under measure/); the commit message names none, none owed; readers forge/calibration.md (cites section 6, kept as Running, line 111 points to Part B steps 3 to 5) and critic/T14/key.yaml (cites section 2's Opus line, line 38) are fed.
- Hygiene: fit -- index LF, working tree CRLF (`git ls-files --eol`: i/lf w/crlf), the same form as the base blob (0 CRLF in both blobs); commit message ASCII.
- class completeness: walked every `[kept` line of parts 2 and 3 (12), every C change (6), the three junctions and the file end, the heads of the three drafts, encoding and line endings, the six old lines the drafts move or replace (71, 77, 80, 91 to sections 4, 6, Part B; old 52, 53 replaced by C11, C10); no defect, no sibling.

## Findings

None.

## Seam and class notes

- Observation, no finding: draft part 1 section 5 says "section 2 and its Opus line stay verbatim", while part 1's own accepted guide text adds " (section 3, type 9 measures it)" to the Haiku bullet (new line 36 against old line 17). The builder applied the accepted text, which is right; the only prescriptive reader, critic/T14/key.yaml, cites "section 2 names this the opus blind spot", which the verbatim Opus line still carries. The plan is not re-opened here.
- Seam for J1, L-124, L-127: each edits merged lines named above; G1 reordered nothing else in the old file (old sections 8, 9, 10 carried whole and in order).

## Spot-checks

- Rebuild: a copy of the builder's build.py, run in scratchpad t-9247-1 on `git show origin/main:...` (LF), output written CRLF: cmp against the t-9246 working-tree file silent; against the 7967ecd blob after CR strip silent. The script is the builder's, so the rebuild proves reproducibility only; the independent checks are the difflib diff and the per-line checks below.
- `[kept` lines (old line -> new line), checked by `assert old == new`: section 6: 68, 69, 70, 72, 73, 74, 75, 76 -> 114 to 121 in the named order; 78, 79 -> 123, 124; section 7: 84 -> 129; 85, 86 -> 131, 132; 87 -> 134; 89 -> 138; section 8: 95 to 99 (paragraph, blank, three bullets) -> 147 to 151; section 9: 103 to 112 -> 155 to 164; section 10: 116 -> 223.
- Edited `[kept` lines, rebuilt by me from the old line with only the named edits and compared whole: Command (old 67 -> 113): the span from " The regular exam, set `main`," to "on disagreement." with its one leading space dropped, "- Command:" -> "- **Command.**"; char diff shows those two hunks only. score (old 88 -> 136): `--set <role>` (1 occurrence) -> `--set <set>`, equal. Table (old 90 -> 139): the two replacements (each counted once in the old line) and " (a table across two harnesses: section 10)" before the last full stop: equal.
- Negative "no head text": positive control of the same diff shape: the C1 and `[kept` hunks do appear as non-equal, so the diff would show any inserted head line.

## Trail

- Read: card G1 and draft part 1 lines 1 to 152; draft part 2 lines 1 to 30 and 84 to 115 (C list, `[kept` lines); draft part 3 headings and marker lines; build.py whole; seeded.py `main` (t-9246, from line 1629); old file line map (116 lines).
- Commands (scratchpad t-9247-1): `git show origin/main:measure/seeded/EXAMS.md > old.md`; `git show 7967ecd:... > new.md`; `python -B build.py old.md rebuilt.md`; `cmp rebuilt.md <t-9246 file>` -> silent; `wc -c` -> 60170 both; `cmp <(tr -d '\r' < rebuilt.md) new.md` -> silent; `git ls-files --eol` -> `i/lf w/crlf`; blob counts: origin/main 23626 bytes 0 CRLF, 7967ecd 59947 bytes 0 CRLF; check.py (difflib, drafts' guide text vs new.md) -> hunks only at lines 18, 56-57, 77-80, the 12 `[kept` lines, junctions; `nonascii 0`; flag check -> `outages lines [133]`, `kept []`; L-/W- key greps -> each 1; `python -B forge/tools/refs.py --root <t-9246> check` -> `refs: green`; `grep -o EXAMS.md` over T14 key and calibration.md -> section 2 and section 6.
