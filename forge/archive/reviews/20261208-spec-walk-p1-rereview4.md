# Re-review 4 t-9603: spec walk phase 1, S1 after D-38 (critic, 08.12.2026)

Object: the fix diff `e781d7f..d588d97` on the seams file and the three drafts (fix round 6, after D-38, plus the N5 fix). I read it against re-review t-9602 (N1-N5), ruling L-149 / D-38, W-374, and frame rows G6.P, X5, 2e OUTWARD and 2c ORDER. HEAD is d588d97.

## Verdict lines

- phase 1 drafts (S1 after D-38): fit_with_fixes -- 0 blocking findings. P1 and P2 below are not blocking.
- N1-N5 of t-9602: all 5 fixed (see below).
- S1 texts, one rule: fit. Every text says G6.P is never waived. None asks whether a story writes outward. None changes X5.
- trace against W-374, G6.P, X5 and 2e OUTWARD: fit. No reading skips the report stop in any story.
- new refusal with no door / fixed template / size limit / right from found text: fit. The fix adds no refusal: "no refusal on `set`" is kept. It adds no limit. A found entry still waives nothing. The one fixed text is the mover's report line "G6.P is never waived (W-374); your word <answer id> waived <ids>". That is D-38's own wording, a forge message, not a result form of a project.
- one road: fit. There is no outward test in S1 any more. In p1a 3.4 the target `outward` field is the only outward test, and its readers no longer include `run_stage.py`.
- VARIETY: fit. An unknown publication path can no longer get past a stop: G6.P is asked in every story, and X5 is asked per write.
- factory node: not in the fix diff.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- P1. I grepped: `comes back at the first outward write`, `in a story with an outward write`, `writes outward`, `is skipped at the report`, `still asked`, `predicate`, `never G6.P`, `D-38`, and the report-line string.
- CODE QUALITY: none found -- spec text only.
- tests: fit_with_fixes -- P2 (the K6 G6.P clause sits at C3-2's door, but the behaviour belongs to C4-1).
- old quotes: fit. The fix changed no `Old:` quote: its -/+ lines contain the word "old" only in "old kept", an unchanged edge. The quotes it relies on occur once each: part 3 "K5 over-window exit 3 writes no cut file." 1 and "window over/at | 2b, F9;" 1. In the frame, "| G6.P | before MR and any outward write ..." 1, "nothing outward (2e) without a person's permission row" 1, and "plus any publication (tracker, case manager, MR, push)" 1.
- sizes: fit -- p1a 39632, p1b 39380, p1c 39576, seams 7925 bytes (`wc -c`).
- class completeness: I walked every waiver text the dispatch lists, in all four files together (axis 1 of the siblings). Neighbours walked: p1b C4-3 (stop card), the p1b K8 `set stops_waived --value G6.P`, p1c 2.6 section-3 rows, and the round logs.
- probe: none -- this is a spec-draft gate with no code and no runner with `--root`.

## t-9602 findings N1-N5

- N1: fixed. The hook is gone from S1. Seams S1 (a) now reads: G6.P is "never waived ... no predicate asks whether a story writes outward". This is D-38's ruling, not options A or B. `outward_write` appears in S1 only in the history clause.
- N2: fixed. The hook has no new duty. p1c K6 now reads "a `stops_waived` list holding G6.P -> the report stop is still asked, its line names W-374 and the ids the word did waive". There is no hook row and no MR row. The door residue is P2.
- N3: fixed. p1b P13 reads "it never waives G6.P ... -> ... a skipped G6.P". p1c axis 9, F7 and F3 read "never G6.P". p1a 1.3 reads "(counted outward: X5)": the "a waived G6.P still asked" clause is gone. C9's error direction no longer has "an outward `delivery` row added after the waiver". "in a story with an outward write" has 0 hits in all four files. Control, same `str.count` over the same files: "never g6.p" 0/0/2/3.
- N4: fixed. S1 has no outward test, and p1a 3.4 Readers lists `docs_build.py`, `exit_check.py`, `context.py` and `accept_target`, without `run_stage.py`. Both "the one outward test" and its unknown-target rule now stand alone.
- N5: fixed. In the p1b 2.3 edges line, "kept as `.bin`" occurs 1 time and "links it" 0. The 2 remaining "(S11)" are the `.bin` edge and "nothing to record".

## Waiver texts, each against D-38

All fit. None conditions G6.P on outward writes, and none says X5 changes.
- seams S1 (a)(b): fit. This is the full rule: any id accepted on `set`, the word kept verbatim, the report line, X5 unchanged, `critical` never waived, ORDER kept.
- p1a 1.3: fit. p1a 3.3 Order ("G6.P is never waived, D-38; S1"): fit. p1a 3.4 readers: fit. The p1a G6.P ruling line: fit, but it sits in section 2, not section 4 (P1).
- p1b P13: fit. 2.3 `stops_waived` note: fit (it quotes the report line and says "X5 permission per write unchanged"). The stops line: fit, but it sits in 2.3, not section 3 (P1). Error direction ("G6.P is never skipped"): fit. C4-1: fit.
- p1c axis 9 (section 1) and F7: fit. F3: fit. F15: fit (report line quoted, X5 unchanged). C9 text and error direction: fit. K6: fit. Test row ("G6.P listed | decision 1, D-38, S1"): fit. G6.P ruling row ("kept, never waived, D-38 (F15, C9)"): fit, but it sits in section 3, not section 4 (P1).
- Stale round-5 texts ("comes back at the first outward write"), 1 in each draft. Each sits under "## Fix round 5" as an R1 log line, so none is a second text.

## Trace: W-374, G6.P, X5, 2e

Setting: `stops_waived` = [G1.P, G3.P, G5.P, G6.P] from `answer:Q-3`. `run_stage.py` skips G1.P, G3.P and G5.P with a journal line and a report line each. At G6.P (frame row "before MR and any outward write | waits") it waits and prints "G6.P is never waived (W-374); your word answer:Q-3 waived G1.P, G3.P, G5.P".
- MR: the report stop is asked first. Opening the MR still needs X5's permission row (2e counts MR as publication). Nothing is skipped.
- push: the same. 2e counts a push as publication.
- tracker: the same. A found tracker CLI changes nothing, because no predicate reads it.
- md preview only: G6.P is still asked, which is D-38's stated cost of one wait. The preview is under `work_root`, so it is not OUTWARD and X5 needs no row.
Under W-374, "any stop but the one before an outward write" means G6.P, and G6.P is never skipped. ORDER (2c) is kept: p1a 3.3 and S1 put the critic-seen document before the stop.

## New findings

P1. Not blocking (round-6 log locators). The fix-round-6 log lines point to the wrong sections:
- p1a says "section 4 G6.P line". Section 4 has 0 `G6.P` hits; the line is in section 2 (1 hit).
- p1c says "the section 4 G6.P line". Section 4 has 0 hits; the line is in section 3 (1 hit).
- p1b says "the stops line of section 3". Section 3 has 0 `stop` hits; the line is in 2.3 (1 hit).
The dispatch's edge list copies these locators. Failure: anyone who checks a round against its log looks in the wrong section. Smallest fix: change the three locators to "section 2", "2.3" and "section 3".

P2. Fix before apply; the Lead decides, since the K row's place is in the seams S1 writes column. p1c K6 is a key of C3-2 (`test_rows.py`). Its new G6.P clause tests what the mover prints at the report stop, and C9 names that mover as "`run_stage.py` (C4-1, p1b's line)". The frame table has C4-1 = `run_stage.py`, `test_run_stage.py`, built after phases 2 and 3. Failure: when C3-2 is built, the clause has no code under test. Smallest fix: add "(run at C4-1, `test_run_stage.py`)" to the clause, or move the clause into p1b's C4-1 line. That costs about 40 bytes; p1c has 424 bytes left.

## Seam and class notes

- p1b C4-3 offers "approve, and do not stop here again" on the stop card, G6.P included. D-38 accepts any id on `set` and explains the result in the report line. This is outside the diff, and no finding.
- D-38 is not re-judged here.

## Spot-checks

- I counted "G6.P is never waived (W-374); your word <answer id> waived <ids>" with `str.count`: seams 1, p1a 0, p1b 1, p1c 1. p1b C4-1 and p1c C9 and K6 paraphrase it and cite S1.
- Every `predicate` hit outside S1 is about D1/`doc_seen` or the 3.5 check, not the waiver.
- I read the D-38 record (`words.py show D-38`), W-374, and L-149 in the architect queue.

## Trail

- Commands: `git log -3` -> d588d97. `git diff --stat` and `git diff -U0 e781d7f..d588d97` on the four files. `wc -c`. `python3 -I` `str.count` checks on the four files, part 3 and the frame. `grep -c` section ranges with `sed -n '/^## 4\./,/^## 5\./p'` and controls. `words.py show D-38`, `words.py show W-374`.
