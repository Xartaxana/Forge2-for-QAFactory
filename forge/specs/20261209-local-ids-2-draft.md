# Local ids 2: each draft-local id in C4-1, C4-8 and C4-9 replaced by its meaning (t-9884JGZ, designer draft r0, 09.12.2026)

source: L-196JGZ at d1f6f1eeeab4 (the brief: C4-9 cites the collector draft's ids, C4-1 and C4-8 the TC-1 seams' rulings); model: forge/specs/20261209-c4-15-local-ids-draft.md (LI-1..LI-30) and its review forge/specs/reviews/20261209-c4-15-local-ids-review.md.
handoff: this file, whole. owns: this file only. The Lead applies LI2-1..LI2-58 to forge/specs/20261125-forge2-light-factory-spec-part3b.md.
designer: forge/specs/20261209-local-ids-2-draft.md (on the Lead's acceptance)
manifest-skip: readers list attached by the Lead -- none attached; derived by Grep (section 5)
manifest-skip: DoD run `python -B forge/tools/refs.py check` -- no shell in this role; the Lead runs it

## facts (claim | where read)
- f1 C4-1 spans part3b `### C4-1` to `### C4-2`, C4-9 `### C4-9` to `### C4-10`, C4-8 `### C4-8` to `### C4-12` (the file orders C4-9..C4-11 before C4-8) | Grep `^#{2,3} ` over part3b (designer)
- f2 Grep `\b(Q[0-9]+|R[0-9]+|E[0-9]+|N(2|3|6|12)|S[12])\b` -o over the three cards at the working tree: C4-1 12 (R5, R14, R18 x3, R2, R15 x2, Q2, S2, S1 x2), C4-8 2 (R15 x2), C4-9 84 (Q 45 over 23 ids, R 26, E 6, N 7); total 98. Plus, read by eye, `V1-V18` and `AD1-AD17` in C4-9's tables line | Grep -o `\b[QRENV][0-9]+\b` and `\bS[0-9]+\b` over part3b, tokens tallied per card line (designer)
- f3 The Lead's lists differ from the cards: C4-1's R1, R4 stand in C4-3 (lines of `### C4-3`), R11 in C4-2; C4-9's R3-R6, R8 stand in C4-10 (its amends and hit list). Counted as siblings, section 2d | same Grep (designer)
- f4 Q1..Q33, R1..R21, V1..V18, AD1..AD17 are sections 4 and 5 of forge/specs/20261130-collector-card-draft.md (r7); E1..E11 the events table of forge/specs/20261130-factory-problems-apart-draft.md; N2, N3, N6 are review 2 of t-2119 (forge/specs/reviews/t-2119-factory-problems-apart-2.md), N12 its review 3 | Read; Grep `^N(2|3|6)` in the reviews
- f5 C4-9's Readers `N3` is another N3: forge/specs/reviews/20261208-spec-walk-p2cf-review.md ("the readers lists are incomplete ... `host-probe.json` gains the reader `run_stage.py start`; no Readers line names it") | Read
- f6 C4-1's and C4-8's R2, R5, R14, R15, R18 are Lead rulings of forge/specs/20261208-tc1-seams.md (R18 transcribes the Architect's D-51HOU); C4-1's `Q2` is fork Q2 of forge/specs/20261209-x5-record-reader-draft.md, ruled (a) | Read
- f7 C4-1's S1, S2 are seams of forge/specs/20261208-spec-walk-p1-seams.md: S1 the stop waiver (`stops_waived`, only `answer:<qid>` counts, never G6.P, never a `critical` question), S2 the policy key rows (`parallel_max` default the C3-2 value, `source_must_be: any`, ruling К) | Read
- f8 kept, not draft-local: N1, N4, N5, N9 (frame r2 contract, part3 section 4 lists N1..N9); V3, V4 (plan questions В3, В4, read in the plan); F7, F8, F42, F43 (frame forks, frame `**F7**`); F-GK1, OB-2, D-..HOU, W-.., L-.. (prefixed) | Grep, Read
- f9 each Old below counts 1 in part3b (Grep, count mode, escaped text; positive control: `never dropped` counts 8 lines in the same file and mode); the 58 Olds are pairwise disjoint (read per line) | Grep per Old (designer)
- f10 the in-flight drafts that name part3b C4-1/C4-8/C4-9 passages (rewalk2, group-join, gate-journal-readers, tc2-analyst-cases, x5-record-reader, tests-row-gaps): the News sampled (RW2-20, XR20, the tc2 C4-8 passage, the group-join `waiting` passage) stand in part3b already, so none waits on these lines; full status by the Lead's apply script, estimate, not verified | Grep `part3b,? C4-(1|8|9)\b` over forge/specs, News read against part3b

## 1. Scope, variety, invariants
- Changes citations only: each id becomes its meaning in a few words, taken from its source row; no rule, key, test row or edge changes meaning; no line is added or removed (every passage is inside one line).
- variety: none -- citation text only; no language, project, harness or case is read by anything changed.
- factory/ invariants: none touched (no `factory/` file, no RULES line); project differs / free agent: n/a -- not a factory node.
- checks added or altered: none (no owner/class line owed).
- One road: no road added; the class (unprefixed ids of a draft, a seams brief or a review) is closed over the three cards; the prefixed families and list-numbered items are forks LQ2-1, LQ2-2.

## 2. Passages (target part3b; form `Old: «...» New: «...»`)

### 2a. C4-9

LI2-1 amends. Old: «the `person_words` row E10, written» New: «the `person_words` row (her request to change the factory, verbatim), written»

LI2-2 amends. Old: «the `no_move` line N2, N12)» New: «the `no_move` line (the producer the view's `no_move` count lacked, deduped by the story's last journal line for its stage and group))»

LI2-3 amends. Old: «A1 (E3), A6» New: «A1 (its cuts per stage: "frequent cuts of a stage", an event with no producer before), A6»

LI2-4 amends. Old: «No secret row: R1-R10, R21 are C4-10's, R12 C4-11's, read through C4-11's parser.» New: «No secret row: the old collector's secret classes (secret-named values, auth headers, bearer tokens, URL passwords, private keys, GitLab, GitHub, Slack, AWS, `sk-` and Google keys) and its secret file-name patterns are C4-10's, the project's own secret patterns and values C4-11's, read through C4-11's parser.»

LI2-5 amends. Old: «kind `unknown_key` (E4);» New: «kind `unknown_key` (the finding "`knowledge.py set` of an unknown key", which had no producer);»

LI2-6 Delivers (1). Old: «shows the two questions of Q1 with Q2's price and how to answer,» New: «shows the two free questions in one message (problems since install or the last packing; what to do differently; either, both or neither answered) with the price line and how to answer,»

LI2-7 Delivers (2). Old: «and `-suggestions.txt` (Q3, Q4; no person -> `--not-asked`, Q5);» New: «and `-suggestions.txt` (word for word, a new file per run, never overwritten, deleted, shortened or judged; one text that does not split -> whole as the problems answer, flag `answers_not_split`; no person -> `--not-asked`, recorded `not_asked`, never blank);»

LI2-8 Delivers (3). Old: «2 usage (Q31);» New: «2 usage (the old exit codes kept, its `--json` dropped);»

LI2-9 Delivers (4). Old: «its summary shown as printed (Q27);» New: «its summary shown as printed (the real path, parts named, every gap line, no line cap; "delete it if you do not want to send it");»

LI2-10 Delivers (5). Old: «called by the session (N6; C4-1 HER FREE WORDS)» New: «called by the session (a request she makes with no story open has no record row to go in; C4-1 HER FREE WORDS)»

LI2-11 Delivers, sets. Old: «the packer's own output `skip`, Q21)» New: «the packer's own output `skip`, the old never-content rule, so a second `pack` never packs the first archive)»

LI2-12 Delivers, tables loaded. Old: «`collect-loops.yaml` (Q20), `collect-redaction.yaml` (R13-R17) and the secret rows through C4-11's `load` (R1-R10, R12, R21, and R18's decode limits, the table's `decode` key)» New: «`collect-loops.yaml` (the old loop table and stall signals, as data rows), `collect-redaction.yaml` (the old e-mail, token, host, path and machine-identity classes) and the secret rows through C4-11's `load` (the old secret classes, the project's own secret patterns and values, the secret file-name patterns, and the decode limits of 8 unescape and 3 percent-decode rounds, the table's `decode` key)»

LI2-13 Delivers, redaction. Old: «uses; R13-R17 read decoded views with the same limits; the read-back's secret half (Q23) is» New: «uses; the e-mail, token, host, path and identity classes read decoded views with the same limits; the read-back's secret half (the residue check over the archive read back) is»

LI2-14 Delivers, refusal. Old: «any of them unreadable refuses (Q33);» New: «any of them unreadable refuses the whole collect (packing without its redaction rules would send unredacted data);»

LI2-15 Delivers, skip. Old: «reason `secret_file_pattern` (R21); writes» New: «reason `secret_file_pattern` (the old collector's file-name skip, on the secret table's present `path_glob` rows); writes»

LI2-16 Delivers, archive. Old: «with `manifest.json` first (Q25, Q26), the passport (Q12), the dashboard file of ONE `dashboard.py --all --out` run (Q18), her words files;» New: «with `manifest.json` first (parts with hashes, a part cap of 25,000,000 B and a file cap of 16,777,216 B as data rows; a file no entry names -> a manifest row "skipped, unknown file"), the passport (`factory_version`, host profile id, os, python, `project_id`, `modified`), the dashboard file of ONE `dashboard.py --all --out` run (no money column, nothing recounted in `collect.py`), her words files;»

LI2-17 Delivers, journals. Old: «packs `*.jsonl` to its last newline (Q10);» New: «packs `*.jsonl` to its last newline (a line still being written is never taken; the rest waits for the next packing);»

LI2-18 Delivers, read-back. Old: «reads the archive back over the decoded views (Q23, R18);» New: «reads the archive back over the decoded views (every member hashing as the manifest says and the residue check finding nothing, over the text and its unescaped and percent-decoded views);»

LI2-19 Delivers, mark. Old: «only after a clean read-back (Q9);» New: «only after a clean read-back (the window: what is new since the last packing, by a sha256 per file in the mark);»

LI2-20 Delivers, place. Old: «reason in the summary (Q24). Sends nothing (Q28).» New: «reason in the summary (no trace in the product repository). Sends nothing (she sends the file herself).»

LI2-21 keys K3. Old: «one input of each class R1-R10, one JSON-escaped» New: «one input of each old secret class (a secret-named value, an auth header, a bearer token, a URL password, a private key, a GitLab, GitHub, Slack, AWS, `sk-` and Google key), one JSON-escaped»

LI2-22 keys K3. Old: «left as they are (R1's residual, pinned» New: «left as they are (the secret-named-value row's residual: a value with a space or under 8 characters, pinned»

LI2-23 keys K4. Old: «packed by the next `pack` (N6);» New: «packed by the next `pack` (her words with no story open get a home);»

LI2-24 keys K5. Old: «the first archive not packed (Q21);» New: «the first archive not packed (the packer's own output is never packed);»

LI2-25 keys K5. Old: «the next `pack` takes the rest (Q10);» New: «the next `pack` takes the rest (a line still being written is never taken);»

LI2-26 keys K7. Old: «its path only (R21);» New: «its path only (the old collector's file-name skip);»

LI2-27 keys K10. Old: «refusal naming the file, nothing written (Q33);» New: «refusal naming the file, nothing written (a broken table refuses the whole collect);»

LI2-28 keys K11. Old: «`unknown` with no remote (Q11);» New: «`unknown` with no remote (the hash of the remote URL plus the project root relative to the git top);»

LI2-29 keys K13. Old: «packed with her words, no set row (Q21).» New: «packed with her words, no set row (the never-content list keeps `collect/words/*` taken).»

LI2-30 edges. Old: «never dropped (N6);» New: «never dropped (with no story open there is no record row for them);»

LI2-31 edges. Old: «would send unredacted data" (Q33);» New: «would send unredacted data" (the old collector's whole-collect refusal, its tail kept);»

LI2-32 edges. Old: «index row `over_cap` (Q32);» New: «index row `over_cap` (path, bytes, sha256; the old excerpt dropped);»

LI2-33 edges. Old: «(a half-written line is never packed, Q10)» New: «(a half-written line is never packed, left for the next packing)»

LI2-34 test. Old: «read-back residue -> delete and refuse | Q23;» New: «read-back residue -> delete and refuse | the archive read back, the mark unmoved;»

LI2-35 test. Old: «planted classes R1-R18 and R1's residual | Q22, AR-15;» New: «planted classes (each old redaction class: secrets, the project's own patterns, e-mails, tokens, hosts, paths, identities, encoded views) and the secret-named-value residual | every byte through the redactor, AR-15;»

LI2-36 test. Old: «broken table refused | Q33;» New: «broken table refused | the old whole-collect refusal;»

LI2-37 test. Old: «| Q3-Q5, N6, ruling Л;» New: «| answers word for word, the unsplit flag, `not_asked` never blank, words with no story open, ruling Л;»

LI2-38 test. Old: «own output skipped | Q9, Q10, Q21;» New: «own output skipped | the old window, last-newline boundary and never-content rows;»

LI2-39 test. Old: «stall or loop signals | Q19, Q20;» New: «stall or loop signals | the old transcripts in their own file, loop and stall signals as data;»

LI2-40 test. Old: «unknown file | Q21, R21, Q26;» New: «unknown file | the old never-content list, file-name skip and "skipped, unknown file" row;»

LI2-41 Readers. Old: «(new reader, N3);» New: «(new reader, which no Readers line named before);»

LI2-42 Readers. Old: «`knowledge.py` nowhere (E4).» New: «`knowledge.py` nowhere (the unknown-key finding is dropped).»

LI2-43 tables. Old: «- tables: V1-V18, Q1-Q33, R1-R21 and AD1-AD17 are sections 4 and 5 of `forge/specs/20261130-collector-card-draft.md` (accepted 01.12), with Q27 read as "summary» New: «- tables: the old dashboard's displays, the old collector's rows, its redaction classes and the secret rows' adversarial inputs are sections 4 and 5 of `forge/specs/20261130-collector-card-draft.md` (accepted 01.12), with the summary row read as "summary»

LI2-44 tables. Old: «and R18 read as landing in the secret table's `decode` key,» New: «and the decode-limits row (8 unescape, 3 percent-decode rounds) read as landing in the secret table's `decode` key,»

LI2-45 tables. Old: «(OB-2); E1-E11, PL1-PL24, FK1-FK10 are in» New: «(OB-2); the factory-problem events, PL1-PL24, FK1-FK10 are in»

LI2-46 project differs. Old: «before sending it herself (Q27, Q28);» New: «before sending it herself (the summary's "delete it if you do not want to send it"; nothing is sent from here);»

### 2b. C4-1

LI2-47 `waiting`. Old: «the stage row's value is its default; S2, ruling К)» New: «the stage row's value is its default, a policy key any source may set, ruling К)»

LI2-48 `waiting`. Old: «which counts groups (R5, R14).» New: «which counts groups (the case author changes no parallelism: its launches inside a group never count, by the owner's re-ruling W-417JGZ).»

LI2-49 `open`. Old: «(data, 2; ruling К, R18) journaled» New: «(data, 2; ruling К; author launches counted, not `returns: case` rows) journaled»

LI2-50 `open`. Old: «both sides' rows kept (R2).» New: «both sides' rows kept (the return loop's data bound: past it the critic judges the case with both sides' `findings` rows).»

LI2-51 `fix_round`. Old: «both launched in the round, W-417JGZ, R18;» New: «both launched in the round, W-417JGZ, the G4.C fix round concurrent;»

LI2-52 `at_stop`. Old: «in a story she starts for it; R15, L-194JGZ)» New: «in a story she starts for it; a hash mismatch refuses that case's upload, L-194JGZ)»

LI2-53 `at_stop`. Old: «Waiver (S1; the C3-6 `stops_waived` note):» New: «Waiver (her word alone waives a stop, only an `answer:<qid>` source counting; the C3-6 `stops_waived` note):»

LI2-54 keys K14. Old: «(L-161JGZ, fork Q2 of its draft).» New: «(L-161JGZ, as its draft ruled: a path write's debt is cured by a permission asked then, D-49HOU's road staying the `delivery` rows' own).»

LI2-55 test. Old: «waiver, G6.P, `critical` | S1, D-38;» New: «waiver, G6.P, `critical` | the stop waiver by her word, D-38;»

LI2-56 test. Old: «| W-415JGZ, W-417JGZ, R15, R18; refusal» New: «| W-415JGZ, W-417JGZ, a case hash mismatch refused at delivery, author launches counted and the fix round concurrent (D-51HOU); refusal»

### 2c. C4-8

LI2-57 Delivers. Old: «(C4-1 `at_stop`, R15))» New: «(C4-1 `at_stop`; a hash mismatch refuses that case's upload))»

LI2-59 Delivers (critic t-9885JGZ, taken as written). Old: «through `collect.py words` (SC3),» New: «through `collect.py words` (one words file per run, not a record row: the collect is not a story),»
LI2-58 keys K3. Old: «(C4-1 K15, R15), named» New: «(C4-1 K15; a hash mismatch refuses that case's upload), named»

Apply order: none (Olds disjoint; no New holds another Old; f10). Within this draft any order.

### 2d. Siblings, counted, not fixed (the brief: count, do not fix)
Same Grep shape as f2 (`\b[QREN][0-9]+\b`, `\bS[0-9]+\b`, `gap 14`), card ranges by `### `:
- C4-2: R11 x3, R15 x1 (TC-1 seams rulings: case file `sha256`; hash line at G4.C); S3 x3 (spec-walk p1 seams S3, the shown document's version, read by the heading only). 7.
- C4-3: R2, R4 x2, R1 (collector redaction classes; `R4 url-userinfo...`, "C4-10 R1"); S1 x2, S10 x1. 7.
- C4-4: S2 x1; N3 x1 (test cell "| N3;", carrier not resolved: frame N3 is "merged into N1"). 2.
- C4-5: S10 x1; `gap 14` x1. 2.
- C4-7: S12 x1. 1.
- C4-10: R ids 17 tokens (R1-R6, R8-R10, R18 in amends, hit list and K1); N8 x1 (a review's, "review 1 reworded in r3 (N8)"); SC7 x1; B8 x1; `AD1-AD17` in its tables line. 21 + 1 range.
- C4-11: N17 x1 (a review's, "applied by the Lead at acceptance (N17)"); SC10, SC12, FK8, FK10 in its tables line. 1 + prefixed.
- C4-12: S1 x3, S10 x2 (the spec-walk seams). 5.
- C4-14: R1-R9, R6b -- defined in the card (its refusals), not draft-local.
- part10 (forge/specs/20261126-forge2-light-factory-spec-part10.md): 33 hits of `\b[QREN][0-9]+\b`, all defined in part10 itself (E1-E5 its section 1 "EDGES, common", R1-R16 A37's table) or frame N6: 0 draft-local.
Total part3b siblings: 46 unprefixed tokens in 8 cards, plus prefixed families. A node for them is the Lead's (fork LQ2-3).

## 3. Forks
- **LQ2-1** two-letter draft ids in C4-9: PL9-PL11, PL24, PL16-PL19, PL6-PL8, PL1-PL5, PL22, PL21, FK2 (a) (x2), SC3. (a) keep: prefixed ids, the Lead's note; PL and FK have their carrier in the tables line (forge/specs/20261130-factory-problems-apart-draft.md), SC3 is that file's small choice "words files per run under `<work_root>/collect/words/`, not record rows"; cost: SC3's carrier is not named in the card (one grep). (b) replace them too: about 10 sites; the PL ids are passage keys of the RULES, frame and plan texts already applied, so their meaning is a sentence each. Rec (a); not drafted.
- **LQ2-2** list-numbered items in C4-1, C4-8, C4-9: `decision 1` (C4-1 x2), `decision 2` (C4-9 tables line), `decision 3` (C4-8 x2, once as "plan spec-walk decision 3"), `gap 14` (C4-8 x3: forge/specs/reports/20261208-factory-architecture.md section 11 item 14, "ids into tests at delivery, id-only check"). (a) keep: items of a forge plan (the spec-walk plan's phase-1 forks, per forge/specs/20261208-spec-walk-p1-seams.md head) and of a report, as "plan V4" stays; cost: the bare `decision 1` names no list. (b) replace by meaning in an r1 of this draft (about 8 passages; the decision texts must be read in forge/specs/20261208-spec-walk-light-plan.md, not done here). Rec (a), with (b) for the bare `decision n` if the Lead holds the edge "no draft-local id left" to cover plan-list items. Not drafted.
- **LQ2-3** the 46 sibling tokens (2d): (a) one more node of this kind over C4-2..C4-5, C4-7, C4-10..C4-12, executor a designer; (b) leave them. Rec (a); the brief's non-goal "no other card" keeps them out of this draft.

## 4. Small choices closed
1. Meaning over draft path everywhere (no meaning needed more than about 30 words; the longest, LI2-4, LI2-12, LI2-16, list classes or caps the builder needs).
2. C4-9's tables line kept as the pointer to the collector draft's sections 4 and 5 (the builder still needs the regex cells and caps there), its id ranges replaced by what the sections hold.
3. The old collector's set letters (`sets A, B, D, E, G, H`) kept: names of the old `collect-sets.json` sets the data rows carry, not a draft's id.
4. Ranges (R1-R10, R13-R17, R1-R18, Q3-Q5) rendered as the classes or rows they span; R7 (GitHub, Slack rows present in the table) included in R1-R10's list, R11 (superfluous) in no list (it lands nowhere).
5. Ids defined in the cards stay: C4-1 K1-K16 and its example fixture ids (Z-14, Z-15, CHK-7.1, CHK-8.1, REQ-3, I1, I2, Q-1, Q-5, Q-7, CASE-1, CASE-2, TEST-7, defined in its keys); C4-8 K1-K7; C4-9 K1-K13.

## 5. Readers of part3b (the one file changed)
- builders of C4-1, C4-8, C4-9: text clearer, no meaning change -- unchanged in behaviour.
- `forge/tools/refs.py` (scans `forge/specs/*.md`): the News add no card id, L-id, plan key or file:line (D-51HOU, W-417JGZ, L-161JGZ, L-194JGZ already stand in C4-1) -- unchanged.
- `forge/refs.json`: 7 legacy `part3b:<line>` rows -- unchanged (no line added or removed).
- `forge/board/plan.json` (13 mentions of the file name), `forge/owner-words.yaml` (2, a record) -- unchanged.
- forge/specs/20261130-collector-card-draft.md section 5a ("Sections 4 and 5 stay here, cited by part 3b"): still cited by the tables line -- unchanged.
- forge/specs/SOURCES.md (sha256 pin of part3b, a record): as at every apply, the Lead's.
- READER_ROOTS Grep (`forge/tools/dispatch.py::READER_ROOTS` = forge/, factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md, less RECORDS forge/specs/, owner-words, worklist, logs/journal/), pattern `part3b`, case-insensitive: 22 hits in 3 files under forge/ (plan.json 13, refs.json 7, owner-words.yaml 2, a record), 0 in factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md; control: the same pattern over forge/specs hits (f9's Olds). Blind spots: transitive -- none (no code reads the card text); built name -- none; pinned value -- SOURCES.md's sha256 (above); short stem -- `R1`, `Q2` are common tokens, owe nothing outside part3b; prose -- the collector and factory-problems drafts keep the ids as their own keys (records, unchanged); stale base -- HEAD not measured (no shell): the working tree as read, estimate, not verified.

## 6. Test (each id found -> source meaning -> passage, or kept with where)
| id (card) | source meaning | passage |
|---|---|---|
| E10 (C4-9) | a person's request to change the factory; no producer (events table) | LI2-1 |
| N2 (C4-9) | review 2: the view's `no_move` figure has no producer | LI2-2 |
| N12 (C4-9) | review 3: no carrier for "first entry"; closed by the last journal line | LI2-2 |
| E3 (C4-9) | frequent cuts of a stage; no producer | LI2-3 |
| R1-R10 (C4-9) | old secret classes: key-named value, auth header, bearer, URL password, private key, GitLab, GitHub/Slack, AWS temp, `sk-`, Google | LI2-4, LI2-12, LI2-21 |
| R12 (C4-9) | the project's own secret patterns and values (C4-11, C3-6 key row) | LI2-4, LI2-12 |
| R21 (C4-9) | old `secret_file_patterns` skip on present `path_glob` rows | LI2-4, LI2-12, LI2-15, LI2-26, LI2-40, LI2-43 |
| E4 (C4-9) | `knowledge.py set` of an unknown key; no producer | LI2-5, LI2-42 |
| Q1, Q2 | two free questions in one message; the price line and how to answer | LI2-6 |
| Q3, Q4, Q5 | answers verbatim per run; unsplit text -> problems, flag; nobody -> `not_asked` | LI2-7, LI2-37 |
| Q31 | exit codes 0/1/2 kept, `--json` dropped | LI2-8 |
| Q27 | summary with the real path, parts named ... "delete it if you do not want to send it" (as the tables line reads it) | LI2-9, LI2-43, LI2-46 |
| N6 (C4-9) | review 2: W-242 has no home outside a story | LI2-10, LI2-23, LI2-30, LI2-37 |
| Q21 | never-content list; the packer's own output skipped; `collect/words/*` taken | LI2-11, LI2-24, LI2-29, LI2-38, LI2-40 |
| Q20 | loop table and stall signals as data | LI2-12, LI2-39 |
| R13-R17 | e-mail, token, host, path, machine-identity classes in `collect-redaction.yaml` | LI2-12, LI2-13 |
| R18 | decode limits: 8 unescape, 3 percent rounds; views read by redactor and read-back | LI2-12, LI2-18, LI2-35, LI2-44 |
| Q23 | read the archive back: hashes and residue check, else delete and refuse, mark unmoved | LI2-13, LI2-18, LI2-34 |
| Q33 | a broken table refuses the whole collect (old refusal tail) | LI2-14, LI2-27, LI2-31, LI2-36 |
| Q25, Q26 | manifest first, parts, caps 25,000,000 / 16,777,216 B; unknown file row | LI2-16, LI2-40 |
| Q12 | passport: version, profile, os, python, `project_id`, `modified` | LI2-16 |
| Q18 | one `dashboard.py --all --out` run, no money, nothing recounted | LI2-16 |
| Q10 | last-newline boundary; a line being written never taken | LI2-17, LI2-25, LI2-33, LI2-38 |
| Q9 | window since the last packing, sha256 per file in the mark | LI2-19, LI2-38 |
| Q24, Q28 | archive out of git's sight; nothing sent | LI2-20, LI2-46 |
| R1 residual | a value with a space or under 8 characters | LI2-22, LI2-35 |
| Q11 | `project_id`: hash of remote plus root relative to the git top | LI2-28 |
| Q32 | over the file cap -> index row; excerpt dropped | LI2-32 |
| R1-R18, Q22 | every redaction class; every byte through the redactor | LI2-35 |
| Q19 | transcripts of a stalled or looping story in their own file | LI2-39 |
| N3 (C4-9) | p2cf review: `host-probe.json`'s reader named by no Readers line | LI2-41 |
| V1-V18, AD1-AD17, Q1-Q33, R1-R21 | the tables' ranges | LI2-43 |
| E1-E11 | the factory-problem events table | LI2-45 |
| S2 (C4-1) | p1 seams: policy key rows, `parallel_max`, any source, ruling К | LI2-47 |
| R5, R14 (C4-1) | parallelism unchanged; the author's launch counts against no `parallel_max` (W-417JGZ) | LI2-48 |
| R18 (C4-1) | D-51HOU: author launches counted; the G4.C fix round concurrent | LI2-49, LI2-51, LI2-56 |
| R2 (C4-1) | the return loop bounded by data; past it to the critic with both sides' rows | LI2-50 |
| R15 (C4-1, C4-8) | a case file differing from its `sha256` refuses that case's upload | LI2-52, LI2-56, LI2-57, LI2-58 |
| S1 (C4-1) | p1 seams: the stop waiver, only `answer:<qid>` counts | LI2-53, LI2-55 |
| Q2 (C4-1) | x5 draft fork Q2 ruled (a): permission asked then; D-49HOU's road the `delivery` rows' own | LI2-54 |
| N1, N4, N5, N9 (C4-1) | frame r2 contract | kept: part3 section 4 |
| V3, V4 (C4-1) | plan questions В3, В4 | kept: the plan |
| K-keys, fixture ids | the cards' own | kept: defined in each card's keys |
| PL*, FK2, SC3; decision n, gap 14 | prefixed / list items | forks LQ2-1, LQ2-2 |

After apply: Grep `\b(Q[0-9]+|R[0-9]+|E[0-9]+|N(2|3|6|12)|S[12])\b` -o over part3b -> no hit in C4-1, C4-8, C4-9 (line numbers unchanged); control: the same Grep before apply gives 98 there (f2). Also `V1-V18` and `AD1-AD17` absent from C4-9 (they stay in C4-10's tables line). DoD: `python -B forge/tools/refs.py check` green (the Lead).

## 7. Trail
Read: part3b C4-1, C4-8, C4-9 whole; C4-2..C4-14 by Grep -o; the model draft and its review; collector draft r7 whole; factory-problems draft head, events table rows E1-E11, SC3, SC4; t-2119 reviews 2-4 (N2, N3, N6, N12); spec-walk p2cf review N3; tc1-seams whole; x5 record reader draft Q2 and XR20; spec-walk p1 seams S1-S5; part3 section 4 (N1-N9); frame F7; plan В3, В4; part10 headings and its id hits; `dispatch.py` READER_ROOTS, RECORDS; `forge/refs.json` part3b rows.
