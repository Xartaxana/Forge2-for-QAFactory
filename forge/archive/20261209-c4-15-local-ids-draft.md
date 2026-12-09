# C4-15 local ids: each draft-local finding id in C4-12..C4-15 replaced by its meaning (t-9860JGZ, designer draft r0, 09.12.2026)

source: forge/specs/20261209-rewalk2-fixes-draft.md section 3 Q6, ruled (a) by the Lead (09.12.2026, the owner may cancel): C4-15's draft-local ids replaced by their meaning, executor this designer.
handoff: this file, whole. owns: this file only. The Lead applies LI-1..LI-30 to forge/specs/20261125-forge2-light-factory-spec-part3b.md.
designer: forge/specs/20261209-c4-15-local-ids-draft.md (on the Lead's acceptance)
manifest-skip: readers list attached by the Lead -- none attached; derived by Grep (section 5)
manifest-skip: DoD run `python -B forge/tools/refs.py check` -- no shell in this role; the Lead runs it

## facts (claim | where read)
- C4-15 carries 31 occurrences of F1, F2, F5, F6, F7, F8, F10, N3, N5, Q11, R16 in 28 sites (part3b lines of the card only) | Grep `\b(F[0-9]+|N[0-9]+|Q[0-9]+|R[0-9]+|B[0-9]+)\b` -o over part3b (designer, this session)
- F1..F10 are the findings of forge/specs/reviews/20261209-pathres1-review.md (critic t-9841JGZ); N3, N5 of forge/specs/reviews/20261209-pathres1-rereview.md (critic t-9846JGZ); Q11 a row of forge/specs/20261130-collector-card-draft.md (`project_id` by `Within`), R16 its redaction row (absolute paths -> `<project>`) | Read
- frame F8 = finite fix rounds, frame F12 = "how checked" in page vs gate rows | frame, Grep `**F8**`, `**F12**`
- sibling hits in C4-12..C4-14 by the same Grep: C4-14 test `B1` (the INS-1 review's blocker "the swap and rollback can lose the copy in use"; `B1` is also the card id of part4b's Boot page) and `F12` (the INS-1 review's "release `.git` copied"; collides with frame F12); N9 at C4-12 K7, C4-12 edges, C4-13 edges is the frame r2 contract (part3 section 4: "N9 (no new roots in comparison/night)"), not draft-local; R1..R9 in C4-14 are the card's own refusals, defined in it | Grep -o as above; forge/specs/reviews/20261208-ins1-install-entry-review.md (Read)
- each Old below once in part3b at HEAD; the 30 Olds pairwise disjoint; none overlaps an RW2-28..RW2-53 Old (RW2-46..RW2-53 sit on the same C4-15 lines: disjoint ranges checked by reading each RW2 Old against its line) | Grep -o per Old (designer); RW2 Olds read in forge/specs/20261209-rewalk2-fixes-draft.md
- no other draft carries a part3b Old on C4-12..C4-15 | Grep `part3b, C4-1[2-5]` over forge/specs: 26 hits, all in the rewalk2 draft (positive control: its 26 passages RW2-28..RW2-53)

## 1. Scope, variety, invariants
- Changes citations only: every id becomes its meaning in a few words; no rule, key, test row or edge changes meaning. The draft path form (`forge/specs/20261209-pathres1-path-resolver-draft.md` plus id) is used nowhere: every meaning fits in 12 words.
- variety: none -- citation text only; no language, project, harness or case is read by anything changed.
- factory/ invariants: none touched (no `factory/` file, no RULES line); project differs / free agent: n/a -- not a factory node.
- checks added or altered: none (no owner/class line owed).
- One road: no road added; the ids' class is closed over C4-12..C4-15 (section 2b).

## 2. Passages (target part3b; form `Old: «...» New: «...»`)

### 2a. C4-15

LI-1 amends. Old: «collector card Q11, R16 (C4-9)» New: «C4-9 (its passport's `project_id` and the `<project>` path redaction)»

LI-2 Delivers head. Old: «one for records and every judge (F2):» New: «one for records and every judge (so a link retargeted later passes no judge):»

LI-3 Delivers head. Old: «plus `/`-segments (F1);» New: «plus `/`-segments (so a lease or a test file under her outside place opens);»

LI-4 Delivers head. Old: «in the disk's case (F6);» New: «in the disk's case (one stored form per Windows file);»

LI-5 Delivers head. Old: «no device id is read (F8).» New: «no device id is read (a mount inside the project stays inside).»

LI-6 Delivers 7. Old: «never in a record (F5);» New: «never in a record (no command depends on the working folder);»

LI-7 Delivers 7. Old: «(N5; which shell runs it» New: «(unescaped, the shell would expand it and the hook not start; which shell runs it»

LI-8 Delivers 8. Old: «`outside` (C4-9 Q11).» New: «`outside` (C4-9's `project_id` hashes the project path under the git top).»

LI-9 Delivers 9. Old: «in words (F5).» New: «in words (a reader in a subfolder still knows where paths start).»

LI-10 keys K3. Old: «K3 links (F2):» New: «K3 links (one resolved form):»

LI-11 keys K4. Old: «-> `a/b.md` (F6);» New: «-> `a/b.md` (the disk's case);»

LI-12 keys K4. Old: «-> inside (F8).» New: «-> inside (no device id read).»

LI-13 keys K10. Old: «K10 (F1) granted» New: «K10 (paths under outside granted roots) granted»

LI-14 keys K10. Old: «`/data/qa` (N3):» New: «`/data/qa` (an outside `work_root` is granted):»

LI-15 keys K11. Old: «K11 (F5) `Rel(» New: «K11 (from a subfolder, not the root) `Rel(»

LI-16 test. Old: «`permitted`, F1, F2, error direction;» New: «`permitted`, paths under outside roots, one resolved form, error direction;»

LI-17 test. Old: «AR-28, F5;» New: «AR-28, the working folder is not the root;»

LI-18 test. Old: «K4 | AR-4, F6, F8;» New: «K4 | AR-4, the disk's case, a volume is a drive letter or share;»

LI-19 test. Old: «K8 | F-PR3, F5, P8;» New: «K8 | F-PR3, a command free of the working folder, P8;»

LI-20 test. Old: «the path-call scan | F7, P31;» New: «the path-call scan | AR-4 (every path call, on every CI run), P31;»

LI-21 edges (symlinks). Old: «granted root | A2, F2.» New: «granted root | A2, one resolved form.»

LI-22 edges (not on disk). Old: «(errs refused) | F2.» New: «(errs refused) | one resolved form.»

LI-23 edges (outside path). Old: «| AR-4, 2e, X5, F1.» New: «| AR-4, 2e, X5, paths under outside roots.»

LI-24 edges (working folder). Old: «the root named once per block | F5.» New: «the root named once per block | the working folder is not the root.»

LI-25 edges (outside `work_root`). Old: «under the root | AR-4, N3.» New: «under the root | AR-4, `work_root` among the granted roots.»

LI-26 edges (closed list). Old: «| P8, F-PR3, N5.» New: «| P8, F-PR3, refused rather than escaped.»

LI-27 project differs. Old: «she moves `work_root` (F10);» New: «she moves `work_root` (the marker sits in her project, so not "n/a");»

LI-28 project differs. Old: «granted (F-PR2, F1);» New: «granted (F-PR2), every path under it too;»

### 2b. Siblings (Fix the class): C4-14; C4-12, C4-13 have no hit

LI-29 C4-14 test. Old: «K3 | B1, forge Release rule» New: «K3 | the copy in use never lost, forge Release rule»

LI-30 C4-14 test. Old: «K13 | P15, F12;» New: «K13 | P15, the release's `.git` never copied;»

Apply order: none against RW2 (disjoint Olds; no New here holds an RW2 Old or the reverse). Within this draft any order.

## 3. Forks
- **LQ1** prefixed draft fork ids standing in the same cards: F-OB1, F-OB2, F-OB8 (C4-12), F-HP1, F-HP4 (C4-13), F-INS2, F-INS3 (C4-14), F-PR1, F-PR2, F-PR3 (C4-15). (a) keep: each is unique in the repository (one draft defines it), names a Lead ruling, and after RW2-28/33/39/46 each card's amends line names its draft; cost: a reader greps once. (b) replace them too, about 12 sites, in this round; cost: the ruling carrier ("ruled (a)") is lost from the card text. Rec (a); not drafted, the brief's list holds unprefixed ids only.

## 4. Small choices closed
1. Meaning over draft path everywhere (Lead's preference; none needed more than 12 words).
2. N9 left: the frame r2 contract (part3), not draft-local.
3. Recon ids in C4-12 (a1..a29, b1..b16, c3..c7, d1, d3, e7, OH1-10) left: their carrier, recon t-1893 and the recon node files, is named in the card's table lead line; no collision with a frame id.
4. C4-14's R1..R9 left: defined in the card.

## 5. Readers of part3b (the one file changed)
- builders of C4-12..C4-15: text clearer, no meaning change -- unchanged in behaviour.
- `forge/tools/refs.py` (scan `forge/specs/*.md`: card ids, L-ids, plan keys, file:line): the News add no card id, L-id, plan key or file:line; removing `B1` removes one false card-id hit -- unchanged.
- rewalk2 draft RW2-28..RW2-53: disjoint Olds -- unchanged.
- forge/specs/20261209-x5-record-reader-draft.md: reads C4-15, edits no C4-15 text -- unchanged.
- READER_ROOTS Grep not run (no shell to read `dispatch.py` constants beyond Read): estimate, not verified; the Lead runs `dispatch.py context --all` if wanted.

## 6. Test (after apply)
- Grep `\b(F1|F2|F5|F6|F7|F8|F10|F12|N3|N5|Q11|R16|B1)\b` -o over part3b -> no hit at or below the `### C4-12` heading (line numbers do not move: no line added); control: the same Grep before apply gives 33 hits there (31 in C4-15, 2 in C4-14).
- DoD: `python -B forge/tools/refs.py check` green (the Lead).

## 7. Trail
Read: part3b C4-12..C4-15 whole, C4-9 head; frame F8, F12; pathres1 draft head and revision table; pathres1 review F1-F10, re-review N1-N9; collector card Q11, R16; rewalk2 draft Q6 and RW2-28..RW2-54; INS-1 review B1, F1-F12; forge/refs.json scan, path_scan, card_id; refs.py path judge.
Similar (not in scope): C4-9 cites collector-draft ids throughout (Q1..Q33, R1..R21, E3..E10, N2, N12); C4-1 and C4-8 cite R15, R16, R18 of the TC-1 seams; frame-wide r2 ids N1..N9 stand in many parts.
