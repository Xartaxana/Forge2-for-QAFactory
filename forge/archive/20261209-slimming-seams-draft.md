# Slimming pass, section 5 seams as exact passages (t-9871JGZ) -- designer draft, 09.12.2026

source: `forge/specs/20261209-slimming-pass-draft.md` section 5 (r2; D-52HOU, D-53HOU); re-review notes N2-N7 (`forge/specs/reviews/20261209-slimming-pass-rereview.md`). The SL-1..SL-33 passages are applied. The gate-readers passages are applied too (Lead note: commit 1ebfce4), so every Old below is counted against the working tree at that HEAD, not against the GJR draft.
handoff: this file, whole. Apply: the Lead, by script. Each Old is exact (no ellipsis) and occurs once in the file named on its passage. Within a file, no two Olds overlap, and no New recreates another Old, so the passages can be applied in any order.
DoD: `python -B forge/tools/refs.py check` (the Lead runs it: this role has no shell).
scope: no new design. A New uses only words from section 5. Beyond that it only expands an ellipsis to the carrier's real text, fixes punctuation at a cut, or applies a same-way rule section 5 states to a site it names. Where section 5 gives no text, the item is a question in section 3 below. No New adds to any conductor text (W-419HOU, Lead note); conductor text the Olds pass by is left as it stands.
node lines: `project differs:` and `free agent:` are carried by the slimming draft's head. This draft adds no mechanism. variety: none -- this applies a reviewed draft's seams. Invariant touched: factory/RULES.md "Text shown to a person", last clause only (SM-46). Change check: every other clause of that bullet stays byte-identical, so the apply diff of RULES.md is that one span.

Files: frame = `forge/specs/20261125-forge2-light-factory-spec.md`; part3 = `forge/specs/20261125-forge2-light-factory-spec-part3.md`; part3b = `forge/specs/20261125-forge2-light-factory-spec-part3b.md`; part5 = `forge/specs/20261125-forge2-light-factory-spec-part5.md`; part6 = `forge/specs/20261126-forge2-light-factory-spec-part6.md`; part7 = `forge/specs/20261126-forge2-light-factory-spec-part7.md`; part8 = `forge/specs/20261126-forge2-light-factory-spec-part8.md`; RULES = `factory/RULES.md`.

## 1. Passages

### cut 1 (case changed after its row)

**SM-1** part3b, C4-8 Delivers. Old: «its door reached by code: the case author relaunched for that case, one G4.C round, one delivery `retry` for that item (C4-1 `at_stop`, R16), no `delivery` row for it meanwhile; changed again at the retry -> its `delivery` row `not_sent`, R15» New: «its `delivery` row `not_sent`, `why` `changed after its row` (C4-1 `at_stop`, R15)»

**SM-2** part3b, C4-8 keys, K3 ("the same"). Old: «a case file changed after its row -> its upload refused, the case author relaunched for it, one G4.C round, one delivery `retry` (C4-1 K15, R16); changed again at the retry -> `not_sent`, named in the report;» New: «a case file changed after its row -> its upload refused, its `delivery` row `not_sent`, `why` `changed after its row` (C4-1 K15, R15), named in the report;»

### cut 2 (her answer on a write made without permission)

**SM-3** frame, 2a `refused` row. Old: «at the G6.P delivery launch's return the report is revised after her answer and given to her, naming it; C4-1, D-49HOU» New: «at the G6.P delivery launch's return one `notice` names it with her answer; C4-1, D-52HOU»

**SM-4** part3, C3-5 (the G6.P paragraph). Old: «After G6.P, when an X5 debt on a `delivery` row was put to her at the delivery launch's return: the performer revises the report with her answers, facts are rewritten, the critic re-reads, D1, then one `notice` gives her the report; G6.P is not asked again (C4-1 `at_stop`)» New: «After G6.P, when an X5 debt on a `delivery` row was put to her at the delivery launch's return: facts are rewritten with the `unpermitted` item and one `notice` names it; the report is not revised and G6.P is not asked again (C4-1 `at_stop`)»

**SM-5** part3, C3-7 (the written-without-permission paragraph; N6: the real text). Old: «After her answers the report is revised and given to her by one `notice` (C4-1 `at_stop`)» New: «After her answers one `notice` names it (C4-1 `at_stop`); the report is not revised»

**SM-6** part3b, C4-3 Delivers, WRITTEN WITHOUT PERMISSION, `accept`. Old: «then for both: "the report names it» New: «then for both: "the delivery message names it»

**SM-7** part3b, C4-3 Delivers, WRITTEN WITHOUT PERMISSION, `leave_open`. Old: «nothing more is done to it; the report names it» New: «nothing more is done to it; the delivery message names it»

### cut 4 (SHAPE ADVICE)

**SM-8** frame, F13 (a). Old: «wording by G6.C with code advice;» New: «wording by G6.C;»

**SM-9** frame, section 3, G6.C row. Old: «author wording (F13; advice: factory ids)» New: «author wording (F13)»

**SM-10** part3b, C4-6 Delivers, `dashboard.py` figures. Old: «docs given (count, bytes; for `ask.py` messages the share whose `shape_breaks` is not empty, by form)» New: «docs given (count, bytes)»

(The RULES passage of cut 4 is SM-46, at the end, so the one file outside `forge/specs/` stands alone.)

### cut 5 (content that is not UTF-8; one form for every holder)

**SM-11** frame, section 1 (D-40), the Go reading of card mechanisms. Old: «; S11's `surrogateescape` reads: each byte that is not UTF-8 maps to U+F700 plus the byte before the JSON reader and back per scalar.» New: «.»

**SM-12** frame, 2a ONE writer paragraph (N3: ruling Л). Old: «Content is never refused for size or encoding (ruling Л, S11): a scalar that is not UTF-8, or is over 65536 bytes, is kept byte for byte in a `.bin` beside the record with its sha256, the row holding the link; only a structural YAML error refuses a batch.» New: «Content is never refused for size and is stored whole; a batch that is not UTF-8 is refused with its door (the bytes saved as the performer's file, named by path), as a structural error is (D-52HOU; ruling Л narrowed).»

**SM-13** frame, 2e OUTWARD. Old: «Content the code could not read (a `.bin` of 2a)» New: «A file that is not UTF-8»

**SM-14** part3b, C4-5 edges (N4: its own Old). Old: «content the code could not read (a `.bin`, frame 2a)» New: «a file that is not UTF-8»

**SM-15** part3b, C4-5 test, first span. Old: «a `.bin` write inside the roots allowed» New: «a non-UTF-8 file write inside the roots allowed»

**SM-16** part3b, C4-5 test, comparison set. Old: «a `.bin` outward» New: «a non-UTF-8 file outward»

**SM-17** part3, C3-6 `knowledge.py` CLI, the lock line. Old: «bytes read as C3-1 reads them (S11: `surrogateescape` for a batch that fails strict UTF-8, escaped bytes mapped to U+F780..U+F7FF around the YAML reader and restored per scalar).» New: «a batch read as C3-1 reads it; a `--value`, an entry or a key that is not UTF-8 is refused with the door "save the bytes as a file and give its path as the entry's `link`"; any size is stored whole.»

**SM-18** part3, C3-6 project differs (see Q1). Old: «any scalar (key value, entry text, verbatim source words, link) of any size or encoding: never refused; over 65536 bytes or escaped (non-UTF-8) bytes -> kept byte-exact as a `.bin` with `sha256`, the row holds the link (ruling Л, S11);» New: «any scalar (key value, entry text, verbatim source words, link) of any size: stored whole; not UTF-8 -> refused with the door "save the bytes as a file and give its path as the entry's `link`";»

**SM-19** part3, C3-6 keys, K7. Old: «K7 an entry over 65536 bytes or non-UTF-8 -> a file whose sha256 matches the input;» New: «K7 a non-UTF-8 entry refused with the door; a 70,000-byte entry stored whole;»

**SM-20** part3, C3-6 keys, K9. Old: «K9 a key value over 65536 bytes or non-UTF-8 -> a `.bin` whose sha256 matches, an empty `--value` -> refused;» New: «K9 a non-UTF-8 key value refused with the door; a 70,000-byte key value stored whole; an empty `--value` -> refused;»

**SM-21** part3, C3-6 keys, K12. Old: «K12 `add --text ok --source` holding byte 0xE9 -> the source words kept as `.bin`, the row links it.» New: «K12 `add --text ok --source` holding byte 0xE9 -> refused with the door.»

**SM-22** part3, C3-6 edges. Old: «any scalar (key value, entry text, verbatim source words, link) over 65536 bytes or not UTF-8 -> kept as `.bin` (S11);» New: «any scalar (key value, entry text, verbatim source words, link) not UTF-8 -> refused with the door; of any size -> stored whole;»

**SM-23** part3, C3-6 test. Old: «(70 KB, newline, non-UTF-8, empty): kept as `.bin`; empty refused» New: «(70 KB, newline, non-UTF-8, empty): a non-UTF-8 value refused with the door, a 70,000-byte value stored whole; empty refused»

**SM-24** part3b, C4-3 edges (the person's words; `ask.py` takes the door itself). Old: «non-UTF-8 words -> bytes outside the replaced spans kept» New: «non-UTF-8 words -> kept whole as a file under the story folder, the row naming its path and sha256, the bytes outside the replaced spans kept, never refused»

**SM-25** part3b, C4-3 test, `--words` battery. Old: «battery on `--words` (empty, 64 KB/65 KB, non-UTF-8, quotes and newlines)» New: «battery on `--words` (empty, 64 KB/65 KB, non-UTF-8 kept as a file, quotes and newlines)»

**SM-26** part3b, C4-9 test (the quote section 5 names under C4-3 sits in C4-9's test line; see Q3). Old: «non-UTF-8 words kept and indexed» New: «non-UTF-8 kept as a file»

**SM-27** part8, A28 edges. Old: «kept byte for byte by C3-1's foreign-bytes rule (S11), the message line `not UTF-8 at byte <offset>: kept as is`» New: «kept whole as a file by `ask.py` (C4-3), the message line `not UTF-8 at byte <offset>: kept as a file <path>`»

**SM-28** part8, A28 test, battery on her words. Old: «non-UTF-8 kept byte for byte}» New: «non-UTF-8 kept as a file}»

**SM-29** part7, A27 RECORD WORDS. Old: «a story file or answer of any size or encoding -> kept byte for byte (ruling Л, S11)» New: «a story file of any size or encoding -> kept byte for byte; an answer of any size -> stored whole, one that is not UTF-8 kept as a file by `ask.py` (C4-3)»

**SM-30** part7, A27, the C3-1 keys list. Old: «foreign bytes kept as `.bin`» New: «a non-UTF-8 batch refused with its door»

**SM-31** part3b, C4-11 (the project-row clause goes: no such row can exist; N3: ruling Л). Old: «; a project row kept as a `.bin` (S11) is not compiled and refused the same way, its bytes kept (ruling Л)» New: «»

**SM-32** part5, A25 Delivers, the not-UTF-8 script (N7: both "escaped" spans named). Old: «the secret scan reads the whole script as phase-1 seam S11 decodes it (`surrogateescape`, escaped bytes mapped to U+F780..U+F7FF): every byte but the escaped ones, never only the part before `undecoded_at`; the escaped bytes count as unread content» New: «the secret scan reads the whole script over its bytes: every byte but those not UTF-8, never only the part before `undecoded_at`; the bytes that are not UTF-8 count as unread content»

**SM-33** part5, A25 edges (the A25 row's replacements applied to the same card's edge; see Q4). Old: «scanned whole as S11 decodes (past `undecoded_at` too), the escaped bytes unread content» New: «scanned whole over its bytes (past `undecoded_at` too), the bytes that are not UTF-8 unread content»

**SM-34** part6, A26 edges, a project axis entry. Old: «(over 65536 bytes or non-UTF-8: a `.bin` the entry links; ruling Л, S11)» New: «(whole; non-UTF-8: the performer's file by its `link`)»

### cut 8 (`bind` and `bind.yaml`)

**SM-35** part3b, C4-4 Delivers, path options. Old: «paths stored (`runs`, `evidence`, `bind.yaml`)» New: «paths stored (`runs`, `evidence`)»

**SM-36** part3b, C4-4 Artifact saved, row refused: busy or unreadable (N5: either tool's artifact). Old: «Record busy past `record_lock_wait_s` or unreadable -> the artifact stays and the tool writes `<story>/runs/<artifact-id>/bind.yaml`: the batch tried, artifact path and sha256, inputs (story, stage, group, check and obligation ids, command, build identity when A9 recorded one, capture time, refusal text); exit 3 `unbound: <artifact-id>; refused: <reason>; door: record.py bind <artifact-id>` (C3-1).» New: «Record busy past `record_lock_wait_s` or unreadable -> the tool moves the kept artifact (either tool's: a run's output or an `evidence.py` file) to `<story>/unrecorded/<artifact-id>/`, writes no `bind.yaml`, exit 3 `unrecorded: <path>; refused: <reason>; door: run the same command again, or run_tests.py record --output <path>`.»

**SM-37** part3b, C4-4 Artifact saved, row refused: the gap row untaken. Old: «that row untaken too -> `bind.yaml`, exit 3.» New: «the gap `findings` row untaken too -> the same.»

**SM-38** part3b, C4-4 Artifact saved, row refused: X3 (N5: the debt "as for any obligation without a run"). Old: «An unbound artifact is an unreferenced run for X3 (C3-4 `runs_unreferenced`): a stage never exits over it; with no stage exit (the agent path, route `none`) `record.py bind --all`, that path's last step, lands or names it.» New: «Output under `unrecorded/` is no run: X3 (C3-4) reads `runs/` only and nothing else reads that folder; the obligation's G4.2 debt stays as for any obligation without a run, until a new run, evidence or reason (`record --output` lands it as `proof: agent_word`, W-383); on the agent path the closing print names what is there.»

**SM-39** part3b, C4-4 deps (`bind` goes; N5: X3). Old: «C3-1 (`record.py add`, `bind`, `load`), C3-3 (G4.5, the predicate line), C3-4 (X3 sees an unbound artifact)» New: «C3-1 (`record.py add`, `load`), C3-3 (G4.5, the predicate line), C3-4 (X3 reads `runs/` only)»

**SM-40** part3b, C4-4 keys, K7. Old: «K7 the record busy or unreadable -> artifact kept, `bind.yaml`, exit 3 with the door, a later `record.py bind` lands the row once;» New: «K7 the record busy or unreadable -> output under `unrecorded/`, exit 3 with the door, no row;»

**SM-41** part3b, C4-4 keys, K11. Old: «no result row, no `bind.yaml`, exit 5» New: «no result row, exit 5»

**SM-42** part3b, C4-4 edges, a second `bind.yaml`. Old: «a second `bind.yaml` for one artifact -> the later kept, both named; » New: «»

**SM-43** part3b, C4-4 edges, busy at `bind` and the modes (N5: ruling Ж). Old: «the record busy again at `bind` -> nothing changes, exit 3 again with the door; comparison and night -> the same roads, the re-run and `bind` included (ruling Ж).» New: «comparison and night -> the same roads, the re-run included (ruling Ж).»

**SM-44** part3b, C4-4 project differs. Old: «`runs/<run-id>/`, `bind.yaml`, result states» New: «`runs/<run-id>/`, `unrecorded/`, result states»

**SM-45** part3b, C4-4 test. Old: «busy record -> `bind.yaml`, exit 3;» New: «busy record -> `unrecorded/`, exit 3;»

### cut 4, the factory rule

**SM-46** factory/RULES.md, Text shown to a person (the bullet's last clause; N2's wording). Old: «code checks outgoing text for form-field names, plugin paths, dispatch ids and internal row ids in its body (a presence check). (tool: none yet)» New: «the asker reads its outgoing text for form-field names, plugin paths, dispatch ids, and internal row ids not explained at first mention, before it sends (the `questions` page); code checks no wording (D-53HOU).»

## 2. Section 5 items -> passages

| section 5 item | SM |
|---|---|
| cut 1: C4-8 Delivers | SM-1 |
| cut 1: C4-8 K3 "the same" | SM-2 |
| cut 1: C3-7 stands; TC-1a2 passages rebased by their applier; the seams file's R16 superseded by D-52HOU | none: section 5 gives no text. The parts hold R16 only at SM-1 and SM-2 (Grep `\bR16\b` over the frame and the parts: 2 hits in C4-8; positive control: 2 unrelated hits in part10, the requirement list R1-R16) |
| cut 2: frame 2a `refused` row | SM-3 |
| cut 2: C3-5 sentence (ellipsis expanded) | SM-4 |
| cut 2: C3-7 (N6) | SM-5 |
| cut 2: C4-3 `accept` and `leave_open` | SM-6, SM-7 |
| cut 2: D-49HOU's clause amended by D-52HOU; C3-5 keeps `unpermitted` | none: a record note, no text in the parts |
| cut 3: A9 keeps `person_confirmed` and `found:` | none: no edit |
| cut 4: RULES clause (N2) | SM-46 |
| cut 4: frame F13 (a) "with code advice" | SM-8 |
| cut 4: frame section 3 G6.C row | SM-9 |
| cut 4: C3-5 K3 stands | none: no edit |
| cut 4: C4-6 `shape_breaks` and its count | SM-10 |
| cut 4: the L-14 draft's SHAPE lines rebased by their applier | none: another draft |
| cut 5: frame section 1 (D-40) | SM-11 |
| cut 5: frame 2a (N3) | SM-12 |
| cut 5: frame 2e; C4-5 edges (N4) | SM-13; SM-14 |
| cut 5: C4-5 test line | SM-15, SM-16 |
| cut 5: C3-6 anchor, door, any size | SM-17 |
| cut 5: C3-6 Delivers, K7, K9, K12, edges, test line | Delivers holds no `.bin` (Q1): SM-18 (project differs), SM-19, SM-20, SM-21, SM-22, SM-23 |
| cut 5: `ask.py` words; C4-3 edges and `--words` battery | SM-24, SM-25, SM-26 (C4-9, Q3) |
| cut 5: part 8 A28 edges and battery | SM-27, SM-28 |
| cut 5: part 7 A27 | SM-29 |
| cut 5: C4-11 (N3) | SM-31 |
| cut 5: part 5 A25 (N7) | SM-32; SM-33 (Q4) |
| cut 5: part 6; part 7 | SM-34; SM-30 |
| cut 7: C4-1 `open` citation stands; C3-3 no edit | none: no edit |
| cut 8: C4-4 Artifact saved (N5) | SM-36, SM-37, SM-38 |
| cut 8: C4-4 deps; stored paths; ruling Ж; K7; K11; edges; project differs; test line | SM-39; SM-35; SM-43; SM-40; SM-41; SM-42, SM-43; SM-44; SM-45 |
| cut 8: C3-4 no edit; p2a1, p2b, PATHRES-1 rebased by their appliers | none |
| closing line (each seam the same ruling) | all |

## 3. Questions for the Architect (not drafted, or drafted with a flag)

- Q1 (SM-18): section 5 says C3-6's "Delivers" loses `.bin`, but C3-6 Delivers (the key table and its notes) holds no `.bin`. The only `.bin` the row leaves unnamed is C3-6 project differs. I drafted SM-18 under the row's own words, "C3-6 takes C3-1's form, it keeps no `.bin` of its own". Options: (a) keep SM-18 (recommended: one form in the card); (b) strike it, which leaves a `.bin` in C3-6 that contradicts SM-17.
- Q2 (SM-46): N2 asks for "dispatch ids, and internal row ids", and r2 says it takes N2-N7 "as the critic wrote them". The section 5 text has no comma. I took the critic's comma, so "not explained at first mention" binds only to row ids (topic-person-questions TQ-18, TQ-19). Options: (a) the comma (taken); (b) the section 5 text without it.
- Q3 (SM-26): the quote "non-UTF-8 words kept and indexed" sits in C4-9's test line (`collect.py words`: files under `collect/words/`, no record row), not in C4-3. Applied as given, it drops "indexed", while C4-9 K4 still asks for the index row. Options: (a) as given (drafted); (b) New «non-UTF-8 kept as a file and indexed»; (c) strike SM-26, since C4-9's words are files already and "a file is never refused for its bytes".
- Q4 (SM-33): section 5 names A25's Delivers sentence. A25 edges states the same S11 reading in other words. I applied the row's replacements there so that "escaped" keeps no undefined use. Options: (a) keep (recommended); (b) strike, which leaves S11 and "escaped" in A25 edges.
- Q5 (not drafted): part5 section 1, the owners-of-checks table, the `evidence.py` row: "(read whole, S11)". Section 5 gives no text. A proposal from the A25 row's words: «(read whole over its bytes)».
- Q6 (not drafted; an analog with no cut term): C4-4 error direction lists "a busy record holding the stage through X3", which is false after SM-38 (X3 reads `runs/` only). Section 5 gives no text. A proposal is to drop "; a busy record holding the stage through X3" from that list.

## 4. Small choices closed

- SM-11: the clause opens after "; ", so the Old takes the "; " and the New is ".". This leaves "read JSON. A Python mechanism ...".
- SM-15, SM-16: section 5's "read 'a non-UTF-8 file'" is applied to the `.bin` token inside each span, not to the whole span.
- SM-5: the carrier's following clause (": each such row is named in plain words ...") is kept. It now describes what the `notice` names.
- SM-19, SM-20: each key keeps its own subject (entry, key value) with the row's predicate. SM-21 has no size half, because its Old has none.
- SM-22, SM-23: "(S11)" on the empty refusal and "ruling Л, S11" in the test line are kept, because S11's own text holds "an empty key value is refused 'nothing to record'" (`forge/specs/20261208-spec-walk-p1-seams.md`, row S11).
- SM-36: "(C3-1)" goes with the `record.py bind` door it cited.
- SM-46: a closing period is added, as the bullet's other sentences end with one.

## 5. Siblings after the seams (cut terms over the frame and every part; case-sensitive)

Grep `(\.bin\b|surrogateescape|S11\b|bind\.yaml|record\.py bind|shape_breaks|SHAPE)` over `forge/specs/2026112*-forge2-light-factory-spec*.md` before the apply. Every hit and what happens to it:
- frame, section 1 / 2a / 2e: seamed (SM-11, SM-12, SM-13). No hit is left.
- part3 C3-6: the lock line, project differs, K9, K12 and the edges `.bin`: seamed (SM-17, SM-18, SM-20, SM-21, SM-22). Left: edges "(S11)" on the empty refusal, and the test "ruling Л, S11". Why: S11's empty-value clause is not cut (section 4 above).
- part3b C4-4: stored paths, three Artifact-saved spans, deps, K7, K11, two edges, project differs, test: seamed (SM-35..SM-45). Left: "writes no `bind.yaml`" in SM-36's New. Why: section 5's own words, a negation that tells the builder the file is gone.
- part3b C4-5 edges and test (`.bin` x3): seamed (SM-14, SM-15, SM-16). C4-6 `shape_breaks`: seamed (SM-10). C4-11 `.bin (S11)`: seamed (SM-31).
- part5 A25 Delivers and edges: seamed (SM-32, SM-33). Left: section 1 table "(read whole, S11)" (Q5). Left: "SHAPES" in the trail's source list (old forge COORDINATOR section names, a dated history record, not this mechanism).
- part6 A26: seamed (SM-34). part7 A27 x2: seamed (SM-29, SM-30). part8 A28 edges: seamed (SM-27). Left: part8 "KEY SHAPE" x2 (B16's `budgets.json` key shape and its fix-round line; not SHAPE ADVICE).
- `record.py bind`: both hits seamed (SM-36, SM-40). `surrogateescape`: all three hits seamed (SM-11, SM-17, SM-32).
- positive control, same tool and filters: the pattern returned the C3-6 lock line (`surrogateescape`, `S11`), the C3-6 K9 `.bin` and the C4-4 `bind.yaml` spans, so it fires on each term class. With `-i` it fires on "shape" in part2 too, so the search is case-sensitive.
- test after the apply: run the same Grep. Expected hits: part3 C3-6 edges "(S11)" and test "S11"; part3b C4-4 "writes no `bind.yaml`"; part5 "(read whole, S11)" (until Q5) and "SHAPES"; part8 "KEY SHAPE" x2. Anything else is an apply miss.

## 6. Readers

The changed files are spec parts and factory/RULES.md. Their readers are the builders and critics of the named cards and `forge/tools/refs.py` (ids; the DoD). No code parses a passage's text. RULES.md is read by every factory role at entry: unchanged but for the one clause (SM-46). The readers list and the READER_ROOTS Grep in the designer rules: not attached to this brief. The Lead attaches them if the apply needs them.

## 7. Trail

- t1 Read: the slimming draft whole, the re-review whole, D-52HOU and D-53HOU (forge/owner-words.yaml, status `open` read), RULES "Text shown to a person", C3-6 whole, C4-3, C4-4, C4-5, C4-6 Delivers, C4-8, A25 Delivers/keys/edges/test, S11's row in the p1 seams file.
- t2 Grep, each Old as an escaped regex in its file, `-o` (one output line per occurrence): frame 6 of 6 once; part3 9 of 9 once; part3b 23 of 23 once (two calls); part5 2 of 2 once (plus Q5's span once); part6 1; part7 2; part8 2; RULES 1. Total 46 Olds, each exactly once. Positive control: the same calls return each Ж/Л-bearing Old with its Cyrillic letter (SM-12, SM-31, SM-43), so a Cyrillic literal does match.
- t3 Lead note (1ebfce4): GJR is in the parts. C4-6's journal kinds already read "`launch` (frame 2f event fields), `refusal`" (GJR-40 applied), so the counts above are post-GJR.
- t4 Conductor (W-419HOU): no New mentions the conductor. SM-3's and SM-46's Olds sit beside conductor text that is left untouched.
- similar: N3-N6 recur here: the section 5 quotes were paraphrases or had the wrong card (SM-26 sits in C4-9, not C4-3; "Delivers" in the C3-6 row has no `.bin`). Only a byte count of the quote against the carrier catches this.
- friction: no shell, so refs.py check and a scripted Old count are the Lead's. SM-34's given New makes "stored by C3-6 whole (whole; ...)", which repeats a word but is as given.
