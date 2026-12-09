# Re-review t-9600: p1c draft r2 (levels, frame, pages) -- critic, 08.12.2026

Object: `forge/specs/20261208-spec-walk-p1c-levels-frame-pages-draft.md` r2 at 8dd7168 (38891 bytes), fix diff `a9598ad..8dd7168`; first verdict t-9597; seams S1-S12 as refined (S11 option a = U+F780..U+F7FF).

## Verdict lines
- p1c draft r2: blocker -- 3 blocking findings: N1, N2, N3. failure_class: spec for N1 and N2 (S11 was refined after the draft; S4 and S5 disagree), capability for N3 (a designer's own small choice).
- first-verdict findings: fit_with_fixes -- 13 of 13 addressed. F4 and F7 land with a new defect each (N1, N2).
- seams naming p1c (S1, S2, S3, S5, S6, S7, S11, S12): blocker -- S11 is written differently (N1), and S5 against p1a's D1 is written differently (N2). S1, S3, S6, S7 and S12 agree. S2 agrees with the seams file, but p1b's rows differ from it (N6).
- new refusal, fixed template, size limit, right from found text, waivable stop: blocker -- C33 adds a refusal with no door (N3). Nothing else is new: C3's refusal is the old one with a door added, K8's `rung` refusal was in r0, K11's enum refusal is the C3-1 "enum outside its set" class. No stop is waivable against decision 1 (F3, F7, F15, C9, K6, K7).
- old quotes: fit -- 51 of 51 quoted olds and anchors found once in their file (script below). The positional inserts (F4, F10, F26, the `edges` lines) carry no quote.
- one road: fit -- the waiver has one writer (`ask.py`) and one mover (`run_stage.py`). The context's knowledge block is one block for every stage.
- VARIETY: fit_with_fixes -- an unknown encoding is never refused, but on one edge a value is silently changed (N4).
- class completeness: S11 walked across C4, F13, section 0 item 1 and section 7 Q1. D1 walked across C15, C16 K12, C35 and p1a's D1 and G6.1. Refusals walked across every `refus` hit of r2 against r0. Stale notes walked across section 0 items 1-3.
- probe: none -- a spec-draft gate, no code, no runner.

## First verdict, one line each
- F1: fixed -- F3, F7, F15, C9 and axis 9 say "never G6.P in a story with an outward write; stop and X5 asked as before". r0's Q1 is gone.
- F2: fixed -- `critical` appears in F3, F7, F15, C9, C10 (K7) and C12. Grep finds 7 hits; r0 had 0.
- F3: fixed -- key `stops_waived`, source `answer:<qid>` only, a `found:` entry waives nothing, mover `run_stage.py` (F3, F15, C9).
- F4: fixed in direction (C4, F13: decode with surrogateescape, `.bin` per scalar, only a structural error refuses). The mechanism differs from refined S11 (N1, N4). F4b: fixed (F21 door).
- F5: fixed (F24 adds G3.3 `rung`).
- F6: fixed by another road. F25 widens X6's `over` to `reds.cause`, `expectations.kind` and `checks.rung: other:*`, and F19 routes `rung: other` through X6. This is equivalent to the asked G3.C sentence.
- F7: fixed (C15, C34, C35). C15's `doc_seen` text, however, departs from D1 (N2).
- F8: fixed (F26 is byte-equal to p1b r0's X7 row; C33, C38, C36 and C15 carry `knowledge_outcome`; K ids are numbered after the existing ones: C3-1 K8-K11, C3-2 K5-K8, C3-3 K9-K12).
- F9: fixed (F1, F11, F17, C9, C28 and C32 name `docs_place`, `evidence_place`, `parallel_max` and `test_timeout_s` with S2's readers).
- F10: fixed (F21, section 5 S12 line).
- F11: fixed (section 3: 7 and 5).
- F12: fixed (C37).
- F13: fixed (F22 keeps "fact, ... repro present"; p1a now says "G5.3 (p1c)").

## Findings
N1 (blocks; C4, F13, section 0 item 1, section 7 Q1; seam S11).
- S11 says each escaped byte U+DC80..U+DCFF is mapped to U+F780..U+F7FF, and only in a batch that fails strict UTF-8.
- C4 says "escaped bytes pass the YAML reader ... as private-use code points, restored per scalar (fork Q1)". It names no range and decodes every batch with surrogateescape.
- Section 7 Q1 (a), the fork C4 points to, says "plane-16 private-use code points (U+10FC00 + byte)".
- Section 0 item 1 still says S11 "alone fails".
- So two texts give two ranges, and the applier gets an open fork for a decided seam. Grep -c -i `F780` on the draft finds 0 (control, same grep: `10FC00` 1, `surrogateescape` 2).
- Smallest fix: C4 reads "a batch that fails strict UTF-8 decoding is decoded with `surrogateescape`, each escaped byte (U+DC80..U+DCFF) mapped to U+F780..U+F7FF before the YAML reader and restored per scalar after it (S11); a batch that decodes is read as is". Drop "(fork Q1)", section 7 Q1 and section 0 item 1.

N2 (blocks; C15 and C16 K12; seam S4/S5 with p1a frame 3 D1).
- p1a's D1: "the sha256 of the file at the check equals the `doc_sha256` of the critic's last round". p1a also says "Refused: an edit after the last critic round, with or without a new row (D1 hashes the file)".
- C15's `doc_seen`: "the `delivery` row's `sha256` equals the `doc_sha256` ...". That is a second text, which S4 forbids ("no second text"), and it checks a different thing.
- Input: the critic reads version v1 (doc_sha256 = h1, delivery.sha256 = h1). The performer then edits the file to v2 and writes no new row. C15 sees h1 = h1 and the predicate is met, so the person sees v2, which no critic read. This breaks the 2c invariant. p1a's D1 hashes the file and flags a debt.
- C16 K12 ("a document changed after the critic's last read -> D1 debt") cannot pass against C15 as written.
- Root: S5 says `doc_seen` "reads S3's two fields", while S4 says "the file at the check".
- Smallest fix: C15 reads "`doc_seen` (frame 3 D1, one text; S4)". The S5 wording is aligned to S4 this round (owner: the Lead, seams file).

N3 (blocks per the edge "a fix that brought a new refusal"; C33, section 8; AR-9).
- r2 adds "`delivery` ... (no file -> refused as a dangling reference)". r0 had no `delivery` row (its 3 `delivery` hits are axis 6 and the RULES heading), so this is new. S3 is silent on a missing file.
- The refusal names no door, against the draft's own AR-9 line ("every refusal names a door").
- It also goes against the consumer: p1a's D1 direction is "no live `delivery` row, no file at `path` ... debt, never `met`". C3-1's edges say "a missing typed field is accepted, its debt is the gate's at exit".
- Smallest fix: "no file at `path` -> the row lands with `sha256: none`, D1 is a debt at the gate (p1a), never refused". If the Lead keeps the refusal instead, it needs a door ("write the document, then the row") and the Lead's word. That decision is the Lead's.

N4 (fix this round, owner the Lead in S11, then C4; ruling Л, VARIETY).
- In a batch that fails strict UTF-8, a scalar that legitimately holds U+F780..U+F7FF is restored as a raw byte. Its content changes silently.
- Measured with python3 and PyYAML on the batch `b'- a: caf\xe9\n  b: x\xef\x9f\xa9y\n'`: after mapping, `[{'a': 'caf', 'b': 'xy'}]`; restored, `b'caf\xe9' b'x\xe9y'`. Field b was `x\xef\x9f\xa9y`, so it is not kept byte for byte. Control: `yaml.safe_load('- a: ok\n')` gives `[{'a': 'ok'}]`.
- S11 is silent on this edge. r2 lost its own collision clause from r0's Q1 (a).
- Smallest fix (in S11, carried by C4): "a failing batch that already holds a code point in U+F780..U+F7FF is kept whole as one `.bin`, each of its scalars linking it; never refused".

N5 (non-blocking; section 0 item 2). The item says "p1b's C3-6 refuses `set stops_waived G6.P`". p1b r2 now says "any stop id accepted, G6.P included, no refusal on `set`" (p1b C3-6 note). Smallest fix: drop the item.

N6 (non-blocking for p1c; the fix belongs to p1b, `forge/specs/20261208-spec-walk-p1b-knowledge-adoption-draft.md`, C3-6 table rows `docs_place` and `evidence_place` and its "found folder is offered by one question" line).
- p1c F11 follows refined S2: inside granted roots `any`, and a found folder is followed without a question. p1b's rows still read "person (S2)" and "a project folder ... found -> one question".
- Fix of this round: p1b's rows follow S2 (p1b's own node, t-9593; the Lead dispatches its fix round).

## Seam notes
- S1: F15 and C9 match S1 (a) and (b), and match p1b's C3-6 note and C4-1/C4-3 lines. C9's stop list (G1.P, G3.P, G5.P, G6.P) leaves out frame G2.P ("only a critical question"), which is consistent with (b).
- S3: C33's fields equal S3 and p1a's cite. S6: F26 is byte-equal to p1b r0 section 4's X7 row, and `docs_given` is the C4-1 journal event (p1b). S7: C38. S12: F21 and section 5 match p1b's "every field read has a producer" line.
- Applier: F15 (the `at_stop` Move cell) and p1a's `at_stop` When cell are disjoint, as p1a states.

## Spot-checks
- Draft DoD premises: `grep -c -E '^### C[23]-[0-9] '` gives part3 8 and part2b 8; `^| X6 ` 1; `^| X7 ` 0 (the row is not applied yet, as expected).
- Existing K ids, read per card: C3-1 K1-K7, C3-2 K1-K5, C3-3 K1-K8. None collides.
- Frame stop rows: G1.P, G2.P, G3.P, G5.P, G6.P.

## Trail
- Read whole: the first verdict, the seams file, the draft r2. Read the r0 refusal lines by grep on `git show a9598ad:<draft>`. Read p1a and p1b at 8dd7168 by grep (`doc_seen|doc_sha256|D1|knowledge_outcome|docs_place|evidence_place|C3-3`; `stops_waived|docs_place|...|X7|outcome`), and p1b r0's X7 lines.
- Ran: the quote script `scratchpad/t-9600-1/q.py` (every quoted old and anchor: count 1 in frame, part 3, part 2b, RULES); the PyYAML collision probe (N4); greps for frame `G[0-9].P` rows, C3-2 `critical`, part 3 K ids and `dangling`.
