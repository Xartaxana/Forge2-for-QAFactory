# Local ids 3: the draft-local ids of part3b C4-2..C4-5, C4-7, C4-10..C4-12 replaced by their meaning (t-9886JGZ, designer draft r0, 09.12.2026)

source: L-196JGZ siblings at 9fbccaf34dc7: the 46 unprefixed draft-local tokens counted by t-9884JGZ (forge/specs/20261209-local-ids-2-draft.md section 2d); model: that draft (LI2-1..LI2-58) and forge/specs/20261209-c4-15-local-ids-draft.md (LI-1..LI-30).
handoff: this file, whole. owns: this file only. The Lead applies LI3-1..LI3-29 to forge/specs/20261125-forge2-light-factory-spec-part3b.md.
designer: forge/specs/20261209-local-ids-3-draft.md (on the Lead's acceptance)
manifest-skip: readers list attached by the Lead -- none attached; derived by Grep (section 5)
manifest-skip: DoD run `python -B forge/tools/refs.py check` -- no shell in this role; the Lead runs it

## facts (claim | where read)
- f1 card spans by `### ` headings of part3b: C4-2 `### C4-2`..`### C4-3`, C4-3 ..`### C4-4`, C4-4 ..`### C4-5`, C4-5 ..`### C4-6`, C4-7 ..`### C4-9`, C4-10 ..`### C4-11`, C4-11 ..`### C4-8`, C4-12 ..`### C4-13` | Grep `^#{2,3} ` over part3b (designer)
- f2 tokens of the t-9884JGZ shape (`\b[QREN][0-9]+\b`, `\bS[0-9]+\b`, `gap 14`) per card, read by eye in each card read whole: C4-2 7 (R11 x3, R15, S3 x3); C4-3 7 (S1 x2, S10, R2, R4 x2, R1); C4-4 2 (S2, N3); C4-5 2 (S10, `gap 14`); C4-7 1 (S12); C4-10 19 (R 17: R1, R4, R6, R8, R10, R5 x3, R18 in amends, R1, R3, R5, R6, R8, R10, R4 in the hit list, R5 in K1; N8) plus B8, SC7 and the range `AD1-AD17`; C4-11 1 (N17); C4-12 5 (S1 x3, S10 x2). Total 45 tokens plus 1 range = the brief's 46 | Grep -o `\b[QRENSB][0-9]+\b` over part3b, tokens tallied per card line (designer)
- f3 of the 46: 42 are replaced (LI3-1..LI3-29); kept: `gap 14` (C4-5, plan-list item: Lead's ruling LQ2-2), SC7 and `AD1-AD17` (C4-10, two-letter ids: Lead's ruling LQ2-1; fork LQ3-1), B8 (C4-10 edges: the card id B8 of part4b, "every pushed commit secret-scanned", not draft-local) | brief non-goals; Grep `B8` over forge/specs (part4b row "push only to a named remote; every pushed commit secret-scanned ... | B8")
- f4 R11, R15 in C4-2 are Lead rulings of forge/specs/20261208-tc1-seams.md: R11 "a `cases` row carries `sha256` of its file, written by `record.py` at add and revise, compared by code at G4.C's context and at delivery"; R15 "at G4.C a mismatch gives the context line ... which the critic judges as a finding to the case author (revise through `record.py`); no refusal of the context, no new gate row; at delivery a mismatch refuses that case's upload" | Grep `\bR(11|15)\b` there, Read
- f5 S1, S2, S3, S10, S12 are seams of forge/specs/20261208-spec-walk-p1-seams.md: S1 the stop waiver (`stops_waived`, only `answer:<qid>` counts; (a) G6.P never waived, (b) a `critical` question never waived); S2 result places and policy numbers (`evidence_place` default `<story>/evidence/`, `source_must_be: any` for a place inside the roots she granted, a place outside them person-only); S3 the shown document and its version (`delivery` row `path`, `form`, `sha256`; the critic's read version `doc_sha256` on its round row; no `form:` line imposed on a document); S10 `stand` rights (`account` and `secret names` `source_must_be: person`); S12 the comparison knowledge producer (C0-4 `arm.py prepare` writes the knowledge for both arms before launch; roots from the measuring card, not from findings) | Read, lines `| S1 |`..`| S12 |`
- f6 R1..R10, R18 are table R of forge/specs/20261130-collector-card-draft.md section 5: R1 new row `key-named-value`, R2 `auth-header`, R3 `bearer`, R4 `url-userinfo-password`, R5 `private-key-header` widened, R6 `gitlab-pat`, R8 `aws-temp-key-id`, R9 `sk-key`, R10 `google-api-key` (R7 rows present, unchanged), R18 the decode limits (`unescape_rounds` 8, `percent_rounds` 3) | Grep `^\| ?R[0-9]+` there, Read
- f7 C4-4's `N3` (test cell "busy record -> `unrecorded/`, exit 3; content refusal -> gap row, exit 5 | N3") is N3 of forge/specs/reviews/20261208-spec-walk-p2ab-review.md (critic t-9621, on the p2b draft of C4-4): "a refusal of the batch's content (a field the schema refuses, a writer gate) comes back at every `bind` ... a door that never opens ... Smallest fix: exit 3 with `bind.yaml` only when the record is busy or unreadable. Any other refusal takes P10's gap road: one `findings` row". Frame N3 ("merged into N1", part3 section 4) does not fit the cell | Grep `^\**N3\b` over forge/specs/reviews with `refus|gap|busy`, Read
- f8 C4-10's `N8` is N8 of forge/specs/reviews/t-2119-factory-problems-apart-2.md: "Review 1 holds three probe strings that the new rows match ... the Lead has review 1 reworded"; C4-11's `N17` is N17 of forge/specs/reviews/t-2119-factory-problems-apart-4.md: the accepted deps lines, node table and amended-by map named no C4-11 edge | Grep `^\**(N8|N17)\b` over forge/specs/reviews, Read
- f9 kept, not draft-local, in the target cards: N4, N5, N6, N7, N8 (C4-4 "executed by agent, no evidence"), N9 (frame r2 contract, part3 section 4 lists N1..N9); F1, F2, F8, F10, F12, F13 and the other F ids (frame forks); W1 (C4-12: frame 3 / C3-2 `rows.py walk`); L23 (C4-2 "A32 L23": a line of A32, part10); V4, V8, V11, V19, V25 (plan); D1, D3, X1-X7 (frame); K-keys and fixture ids (Q-1, Q-5, S-5, S-7, S-9, TS-1, TS-2: the cards' own keys); recon ids a1.., b1.., OH1-10 (C4-12, carrier named in the card, as LI small choice 3); prefixed ids (OB-2, SD-1, GK-1, F-OB*, F-PR2, GQ6, GQ11, FK*, SC10, SC12, PL20, PL24, PRM-1, D-..HOU, W-.., L-..) | Grep, Read
- f10 each Old below counts 1 in part3b: one Grep -o over all 29 Olds as escaped alternations lists each Old exactly once, each on its own card line (lines 37..222); positive control: `never dropped` -i counts 8 lines in the same file. The 29 Olds are pairwise disjoint (four on one C4-3 line, four on one C4-10 amends line, two each on C4-2 Delivers, K5/K10, test, the C4-10 hit list and C4-12 edges: ranges read apart). Measured in this checkout's working tree; `.git/HEAD` names branch `ccr-8f3f01ea-yyf9dt` at 2582c948, not 9fbccaf: working tree vs HEAD not measured, estimate, not verified | Grep -o (designer); Read `.git/HEAD` and its ref file
- f11 disjoint from every LI2 Old: LI2 targets C4-1, C4-8, C4-9 only, every LI3 Old stands on a line of another card (f1); no LI3 New holds an LI2 Old or the reverse (no LI2 New holds a Q/R/E/N/S id) | f1, LI2 read
- f12 other drafts whose News wrote these lines (onboarding-card, onboarding-extras, p1b, p2a2, p2b, p2c, p2e, tc1b, gate-rules-knowledge) carry the same fragments; the fragments stand in part3b, so those News are applied; whether any such draft still waits to apply over these lines: the Lead's apply script, estimate, not verified | Grep of the 29 fragments over forge/specs, count mode

## 1. Scope, variety, invariants
- Changes citations only: each id becomes its meaning in a few words, taken from its source row (f4..f8); no rule, key, test row or edge changes meaning; no line is added or removed (every passage is inside one line).
- variety: none -- citation text only; no language, project, harness or case is read by anything changed.
- factory/ invariants: none touched (no `factory/` file, no RULES line); project differs / free agent: n/a -- not a factory node.
- checks added or altered: none (no owner/class line owed).
- One road: no road added; the class (unprefixed ids of a seams brief, a draft table or a review) is closed over the eight cards; the kept families are the Lead's rulings (f3) and fork LQ3-1.

## 2. Passages (target part3b; form `**LI3-n** part3b, <card>. Old: «...» New: «...»`)

### 2a. C4-2

**LI3-1** part3b, C4-2. Old: «(R11; data, equality;» New: «(the `cases` row's `sha256`, written by `record.py` at add and revise; data, equality;»

**LI3-2** part3b, C4-2. Old: «a finding to the case author, R15)» New: «a finding to the case author, who revises it through `record.py`; no refusal of the context, no new gate row)»

**LI3-3** part3b, C4-2. Old: «a new round row (S3);» New: «a new round row (the document's version as the critic read it);»

**LI3-4** part3b, C4-2. Old: «compared to its row's `sha256` (R11)» New: «compared to its row's `sha256` (written by `record.py` at add and revise)»

**LI3-5** part3b, C4-2. Old: «against its row's `sha256` (R11)» New: «against its row's `sha256` (written at add and revise)»

**LI3-6** part3b, C4-2. Old: «plan V25, S3,» New: «plan V25, the critic's read version per document,»

**LI3-7** part3b, C4-2. Old: «at its `delivery` path, S3)» New: «at its `delivery` path; no `form:` line imposed on a document)»

### 2b. C4-3

**LI3-8** part3b, C4-3. Old: «(decision 1, S1): offered» New: «(decision 1; the waiver's only source is her `answer:<qid>`): offered»

**LI3-9** part3b, C4-3. Old: «never applied (S1).» New: «never applied (G6.P is never waived).»

**LI3-10** part3b, C4-3. Old: «holding it (S10), never by value» New: «holding it (the `stand` row names its secrets, a field hers alone), never by value»

**LI3-11** part3b, C4-3. Old: «for a table row (R2, R4 can span a `<secret>`)» New: «for a table row (the `auth-header` and `url-userinfo-password` rows can span a `<secret>`)»

**LI3-12** part3b, C4-3. Old: «the rescan finds R4 `url-userinfo-password`» New: «the rescan finds the URL-password row `url-userinfo-password`»

**LI3-13** part3b, C4-3. Old: «(residuals of C4-10 R1, C4-11 K2)» New: «(residuals of C4-10's `key-named-value` row, C4-11 K2)»

### 2c. C4-4

**LI3-14** part3b, C4-4. Old: «default `<story>/evidence/`; S2)» New: «default `<story>/evidence/`; a found place inside the granted roots followed, one outside them hers alone)»

**LI3-15** part3b, C4-4. Old: «exit 5 | N3;» New: «exit 5 | a door that opens (a content refusal comes back unchanged at every retry);»

### 2d. C4-5

**LI3-16** part3b, C4-5. Old: «never written (S10);» New: «never written (as the `stand` row holds secret names, never values);»

### 2e. C4-7

**LI3-17** part3b, C4-7. Old: «(decision 10, S12)» New: «(decision 10; roots from the measuring card, not from findings)»

### 2f. C4-10

**LI3-18** part3b, C4-10. Old: «R1-R4, R6, R8-R10 new, R5 widened» New: «rows `key-named-value`, `auth-header`, `bearer`, `url-userinfo-password`, `gitlab-pat`, `aws-temp-key-id`, `sk-key` and `google-api-key` new, `private-key-header` widened»

**LI3-19** part3b, C4-10. Old: «its pattern R5's header» New: «its pattern that widened header»

**LI3-20** part3b, C4-10. Old: «(R18's limits, their one home» New: «(the old collector's decode limits, their one home»

**LI3-21** part3b, C4-10. Old: «so the R5 kind change» New: «so the `private-key-header` kind change»

**LI3-22** part3b, C4-10. Old: «R1-R3, R5, R6, R8-R10 0 hits; R4 2,» New: «`key-named-value`, `auth-header`, `bearer`, `private-key-header`, `gitlab-pat`, `aws-temp-key-id`, `sk-key`, `google-api-key` 0 hits; `url-userinfo-password` 2,»

**LI3-23** part3b, C4-10. Old: «reworded in r3 (N8).» New: «reworded in r3 (it held probe strings the new rows match).»

**LI3-24** part3b, C4-10. Old: «R5's block over a key block» New: «the `private-key-header` block over a key block»

### 2g. C4-11

**LI3-25** part3b, C4-11. Old: «at acceptance (N17):» New: «at acceptance (no accepted deps line, node-table row or amended-by row named C4-11):»

### 2h. C4-12

**LI3-26** part3b, C4-12. Old: «`stops_waived` (S1),» New: «`stops_waived` (only her `answer:<qid>` counts),»

**LI3-27** part3b, C4-12. Old: «stop waivers (S1);» New: «stop waivers (a key from her answer alone, `stops_waived`);»

**LI3-28** part3b, C4-12. Old: «(A10, S1, S10)» New: «(A10; a stop is waived only by her answer; the `stand` account is hers alone)»

**LI3-29** part3b, C4-12. Old: «names only (S10),» New: «names only (the `stand` row holds secret names, set by her alone),»

Apply order: none (Olds disjoint, f10; no New holds another Old; disjoint from LI2, f11). Within this draft any order; LI3-18 and LI3-19 read together after apply ("... `private-key-header` widened, as table R writes them, then made a block (OB-2): kind `block_regex` (id kept), its pattern that widened header, ...").

### 2i. Siblings, counted, not fixed (the brief: part10 and other parts: count, do not fix)
Grep, count mode (matching lines), glob `2026112*-forge2-*spec*.md` over forge/specs, shape `\b[QREN][0-9]+\b`: part2 14, part3 45, part4 21, part4-2 12, part4-3 17, part4b 1, part4b-2 2, part5 3, frame spec 5, part6 13, part7 3, part8 1, part9 10, part10 33 (part3b 49, control: its known lines). Shape `\bS([1-9]|1[0-2])\b`: part3 26, part4 4, part4-2 9, part4-3 1, part5 6, frame spec 4, part6 4, part7 10, part8 20, part10 4 (part3b 13).
- These are raw line counts, carriers not resolved, except part10 (t-9884JGZ: its 33 `[QREN]` lines are defined in part10 itself, E1-E5 and A37's R1-R16, or frame N6: 0 draft-local). Many hits elsewhere are frame N1..N9, card-defined refusals or keys. The seams-brief S ids (S1..S12 of the p1 seams) are draft-local wherever cited; part3, part4-2 and part8 hold the most (estimate, not verified: carriers not read).
- part3b outside this draft: C4-1, C4-8, C4-9 still hold their 98 tokens in this tree (LI2 pending); C4-13 N9 (frame); C4-14 R1-R9, R6b (card-defined); C4-6 B4, B16 (card ids), N7 (frame); C4-15 none of this shape.
- A node for the other parts is the Lead's (fork LQ3-2).

## 3. Forks
- **LQ3-1** C4-10's two-letter and table names: SC7 (amends), `AD1-AD17` (tables line), "AD item(s)" (amends, K1, test), "table R" (amends, tables line, test `| R, AD`). (a) keep: two-letter ids under the Lead's ruling on LQ2-1; the tables line ("table R and AD1-AD17 are in `forge/specs/20261130-collector-card-draft.md` section 5") names their carrier, and a builder needs the regex cells there; cost: LI2-43 replaced `AD1-AD17` in C4-9's tables line, so C4-9 and C4-10 read differently. (b) replace: C4-10's tables line "the old collector's redaction table and the secret rows' adversarial inputs are in ...", SC7 by its meaning (t-2119 draft small choice), about 5 sites; cost: an r1 of this draft. Rec (a); not drafted.
- **LQ3-2** the sibling hits in other parts (2i): (a) one designer node per part (part3, part4-2, part8 first), each resolving carriers before replacing; (b) leave them. Rec (a) for the parts whose hits resolve to a seams brief or a review; this draft's brief is "count, do not fix".

## 4. Small choices closed
1. Meaning over draft path everywhere; the longest New (LI3-18, LI3-22) lists the secret table's row ids, which `secret-patterns.yaml` carries and a builder greps.
2. Table R rows rendered by their row ids (f6), not by class words, so C4-10's amends and hit list name what the table file holds; C4-3's R1/R2/R4 likewise (LI3-11..LI3-13).
3. C4-4's `N3` resolved to review t-9621 N3 (f7): the only N3 among the reviews of the drafts that wrote C4-4 whose words match the cell (content refusal -> gap row, never a retry door).
4. `decision 1`, `decision 10`, `gap 14` kept (Lead's ruling on LQ2-2); B8 kept (card id, f3); frame and plan ids kept (f9).
5. Where the sentence already states what the id stood for (C4-7 "written before launch for both arms by C0-4"; C4-2 K5), the New gives the part of the seam the sentence lacks (roots from the measuring card; the read version), never a restatement.

## 5. Readers of part3b (the one file changed)
- builders of C4-2..C4-5, C4-7, C4-10..C4-12: text clearer, no meaning change -- unchanged in behaviour.
- `forge/tools/refs.py` (scans `forge/specs/*.md`): the News add no card id beyond those standing (C4-10, C4-11), no L-id, plan key, W-id or file:line -- unchanged.
- `forge/refs.json`: 7 legacy `part3b:<line>` rows -- unchanged (no line added or removed).
- `forge/board/plan.json` (13 lines naming the file), `forge/owner-words.yaml` (2, a record) -- unchanged.
- forge/specs/20261130-collector-card-draft.md section 5 (table R, AD): still cited by C4-10's tables line -- unchanged.
- forge/specs/SOURCES.md (sha256 pin of part3b, a record): as at every apply, the Lead's.
- forge/specs/20261209-local-ids-2-draft.md (LI2): disjoint Olds (f11) -- unchanged.
- READER_ROOTS Grep (`forge/tools/dispatch.py::READER_ROOTS` = forge/, factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md, less RECORDS forge/specs/, forge/owner-words.yaml, forge/worklist.yaml, logs/journal/), pattern `part3b`, -i: forge/ less specs 22 lines in 3 files (plan.json 13, refs.json 7, owner-words.yaml 2, a record); factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md: 0 (control, same glob: `worker` -i 21 lines in 8 files). Blind spots: transitive -- none (no code reads card text); built name -- none; pinned value -- SOURCES.md's sha256 (above); short stem -- `R1`, `S1`, `N3` are common tokens owing nothing outside part3b; prose -- the seams brief, the collector draft and the reviews keep the ids as their own keys (records, unchanged); stale base -- f10 (HEAD 2582c948, not 9fbccaf).

## 6. Test (each id -> source meaning -> passage, or kept with where)
| id (card) | source meaning | passage |
|---|---|---|
| R11 (C4-2) | tc1-seams: a `cases` row's `sha256`, written by `record.py` at add and revise, compared by code at G4.C and delivery | LI3-1, LI3-4, LI3-5 |
| R15 (C4-2) | tc1-seams: a mismatch at G4.C is a context line judged as a finding to the case author; no refusal, no gate row | LI3-2 |
| S3 (C4-2) x3 | p1 seams: the shown document and its version; `doc_sha256` the critic's read version; no `form:` line imposed | LI3-3, LI3-6, LI3-7 |
| S1 (C4-3) x2 | p1 seams: stop waiver, only `answer:<qid>` counts; G6.P never waived | LI3-8, LI3-9 |
| S10 (C4-3) | p1 seams: `stand` `account` and secret names person-only | LI3-10 |
| R2, R4 (C4-3) | collector table R: `auth-header`, `url-userinfo-password` | LI3-11, LI3-12 |
| R1 (C4-3) | collector table R: `key-named-value` (residual: a value with a space or under 8 characters) | LI3-13 |
| S2 (C4-4) | p1 seams: result places; `evidence_place` default; inside granted roots `any`, outside person-only | LI3-14 |
| N3 (C4-4) | review t-9621 N3: a content refusal comes back at every `bind`; gap row, not a retry door | LI3-15 |
| S10 (C4-5) | p1 seams: `stand` secret names person-only | LI3-16 |
| `gap 14` (C4-5) | architecture report section 11 item 14 | kept: Lead's ruling LQ2-2 |
| S12 (C4-7) | p1 seams: C0-4 writes the knowledge for both arms; roots from the measuring card | LI3-17 |
| R1, R4, R6, R8, R10, R5 (C4-10 amends) | table R new rows and the widened `private-key-header` | LI3-18 |
| R5 x2 (C4-10 amends) | `private-key-header`, made a block | LI3-19, LI3-21 |
| R18 (C4-10) | table R: decode limits 8 / 3 | LI3-20 |
| R1, R3, R5, R6, R8, R10, R4 (C4-10 hit list) | the same rows by id | LI3-22 |
| N8 (C4-10) | t-2119 review 2 N8: review 1 held probe strings the new rows match | LI3-23 |
| R5 (C4-10 K1) | the `private-key-header` block row | LI3-24 |
| B8 (C4-10) | card B8 of part4b (pushed commits secret-scanned) | kept: card id |
| SC7, `AD1-AD17` (C4-10) | t-2119 small choice; collector draft AD list | kept: two-letter (LQ2-1), fork LQ3-1 |
| N17 (C4-11) | t-2119 review 4 N17: no deps line, node-table row or amended-by row named C4-11 | LI3-25 |
| S1 (C4-12) x3 | p1 seams: stop waiver from her answer alone | LI3-26, LI3-27, LI3-28 |
| S10 (C4-12) x2 | p1 seams: `stand` account and secret names person-only | LI3-28, LI3-29 |
| N4..N9, F ids, W1, L23, V/D/X ids, K keys, fixture ids, recon ids | frame, plan, spec or card-defined | kept: f9 |

After apply: Grep -o `\b(R[0-9]+|S(1|2|3|10|12)|N(3|17))\b` over part3b -> no hit on the lines of C4-2..C4-5, C4-7, C4-10..C4-12 (line numbers unchanged); `\bN8\b` -> only C4-4's frame N8 there; control: the same two Greps before apply list the 42 tokens of f3 (41 and C4-10's N8) there. DoD: `python -B forge/tools/refs.py check` green (the Lead).

## 7. Trail
Read: part3b C4-2, C4-3, C4-4, C4-5, C4-7, C4-10, C4-11, C4-12 whole; part3b headings and id hits by Grep -o; LI2 draft whole; LI draft whole; tc1-seams R11, R15; spec-walk p1 seams S1..S12; p1b draft S10 lines; collector draft section 5 intro and rows R1..R21; review t-9621 (p2ab) head and N1..N4; t-2119 review 2 N8, review 4 N17; part3 section 4 (N1..N9); part4b B8 row; W1 and L23 by Grep; `dispatch.py` READER_ROOTS, RECORDS; `.git/HEAD` and its ref.
