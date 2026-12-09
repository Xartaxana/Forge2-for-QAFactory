# Gate journal readers draft r1 (L-192JGZ), re-review -- critic t-9870JGZ (09.12.2026)

Under review: `forge/specs/20261209-gate-journal-readers-draft.md` at ca91fe3 (37668 B), against the verdict `forge/specs/reviews/20261209-gate-journal-readers-review.md` (F1-F9) and S14 (GJR-43). Diff: `git diff 0f5557a ca91fe3`. Plan gate, no tree. Parts unchanged between ca91fe3 and HEAD 6012207 (`git diff --stat ca91fe3 HEAD` lists no spec part).

## Verdict lines

- draft r1 overall: blocker -- 2 blocking findings (1, 2), each a short Old/New; failure_class: capability
- F1 (X7 input): fixed -- GJR-5 and GJR-12 both read the latest worker-kind row through `record.launched`; the lightness follow-ons landed (GJR-2, GJR-27, GJR-29 drop the critic's `knowledge_given`; K17 names a performer launch)
- F2 (missing log): fixed -- GJR-17, GJR-20 K5 and GJR-21 drop "after a launch"; a missing snapshot keeps `unknown: no snapshot`
- F3 (attempt n): wrong at the seam -- GJR-37 is right in the frame, but GJR-6 names "the attempt count (C4-1)" as a caller of a reader that returns one id and cannot ask for every kind (finding 2)
- F4 (library call): fixed -- GJR-6, GJR-7 and the section 1 residual list name N6's residual
- F5 (Head premises): fixed -- disjointness now carries the script; GJR-1/XR1 named; f9 lists `data/secret-patterns.yaml`
- F6 (`observe` kind dropped): not fixed (incomplete) -- the negative claim holds (Spot-checks), but three sites XR landed at edeee64 still say `observe` journals the path (finding 1)
- F7 (`worker`, `ANY`): fixed -- GJR-6, GJR-8 K17 (group `None` vs `A` vs `ANY`), GJR-9, GJR-11, GJR-12, GJR-30
- F8 (section 4/5 gaps): fixed -- J5 and J7's second half in S7, J9 -> L-161JGZ (landed with XR: "the hook journaled" has 0 hits in part3 at HEAD); `launches` in part7/part2b answered
- F9 (gap mark unmade): fixed -- GJR-18, GJR-20, GJR-31 and the section 1 Direction of error name the residual
- S14 (GJR-43): fit -- the pass pairs come from the record at the pass question's `seq`, read by `record.load`; unreadable -> no match; test row in GJR-26. The question-time anchor is named as a residual and matches A28 (c)'s identity rule
- Q4 ruling check: not clean -- besides C4-15 edges (RW2-50's site), three more sites say observe journals (finding 1)
- Old-once (GJR-1..GJR-44 at HEAD): 44 of 44 one hit in their part and in all parts (trail t1)
- disjoint from SL r1 and RW2 r1: yes -- 141 Olds (44 GJR, 64 RW2 r1, 33 SL r1) pairwise disjoint at ca91fe3; 7 apply orders clean; the same with SL r2 (889c8c9) (t2)
- one road (Q12): fit -- one writer `note_launch`, one reader `launched`, one store of touched paths (`world.py note`); finding 2 is where the one-reader rule is at risk
- factory node (`project differs:` / `free agent:`): fit -- both kept in section 1
- VARIETY (Q10): fit_with_fixes -- unknown inputs take named roads (exit 2, snapshot, no match); finding 2 would leave n undefined for critic and conductor rows
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 1 (two texts of the observe path's carrier disagree); finding 2 (a second reader of `launches` invited). Grepped `observe` over the code roots: 0 code hits
- CODE QUALITY: fit -- none found beyond findings 1-2: GJR-37..GJR-44 read for lying names and dead text
- lightness: no new field lacks a reader; finding 3 is the one carrier the F6 drop leaves unnamed
- probe: none -- plan gate, no new behaviour in a tree
- class completeness: walked the F6 class (every "journal/event" sentence near `observe` in the applied tree of GJR+RW2+SL: 4 left, 1 covered by Q4, 3 in finding 1) and the F3 class (every `FACTORY_ATTEMPT`, "earlier `launch`", "author launches", "round count", "counted from the journal" in the parts: attempt n is the one count a gate or fact consumes; `case_returns_max` (RW2-13 keeps "journaled `cases` launches") and A28 `refusal_relaunch_max` feed the launcher only, S7; C4-2 round count reads the row, part4-2)

## Findings

1. **blocks merge: yes. F6 incomplete: three landed sites still say `observe` journals the path.** XR (edeee64) wrote the outward-write join against "the string `observe.py` journals". After GJR-4 ("no `observe` event is written") these name a string nothing writes. The worst is a test row: the C4-5 `test_hooks.py` row asserts that the `outward_writes` row equals "the string `observe` journals for that call". A builder cannot write it unless the journal event is kept, and that brings back the second store F6 removed. Each Old below has one hit at HEAD and overlaps no GJR, RW2 r1 or SL Old (t3). Fix, three passages:
   - frame 2a, `outward_writes` row `path`. Old: «the one `observe.py` journals». New: «the one `observe.py` writes to world's observe log (C3-4)».
   - part3 C3-1 `note_write`. Old: «the string `observe.py` journals». New: «the string `observe.py` writes to world's observe log».
   - part3b C4-5 test. Old: «the string `observe` journals for that call». New: «the string `observe` writes to world's observe log for that call».
   Add them to S16 and section 3 (`test_hooks.py` row).

2. **blocks merge: yes. F3: the reader GJR-6 names for the attempt count cannot count.** GJR-37: n = 1 + the earlier `launches` rows of the story, stage and group, which is every kind, as the journal counted every `launch` event. GJR-6 and section 1 PRODUCERS name "the attempt count (C4-1)" as a caller of `launched`. But `launched` returns "the id of the latest live row ... else `none`", and its `kind` takes only an A1 kind or `worker` (critic and conductor excluded). There is no any-kind token. Scenario: tests/A holds LCH-3 (performer) and LCH-5 (critic), and a third launch needs n = 3. `launched(story, None, "worker", "tests", "A")` returns `LCH-3`, one id, which gives no count and leaves the critic row out. The C4-1 builder then either writes a second reader of `launches` (a `record.load` filter, against GJR-6's "the one reader") or gets n = 2. With n = 2 a critic re-run's `attempt` and the next performer launch share an id, and A9's "latest measured row" of an attempt mixes two launches (G6.2). Fix (the Lead picks the form): in GJR-6, «whose `kind` is `kind` (an A1 kind, or `worker`» -> «whose `kind` is `kind` (`ANY`, an A1 kind, or `worker`», and «else `none`;» -> «else `none`; with `count=True` the number of such rows;». GJR-37 New adds «, through `record.launched(story, None, ANY, stage, group, count=True)`, C3-1». K17 adds «`count=True` over a performer and a critic row of tests/A -> 2». Alternative: count worker rows only. That changes the meaning of n, so it is a Lead decision, not a fix.

3. **blocks merge: no. f13's "no reader" leaves one candidate unnamed.** Frame 2f's `factory_tool_calls` (`record.py` apart) feeds C4-6's "factory tool share", and no part names its carrier. Before r1 the journal `observe` event was the journal's one per-tool-call stream (`host_adapter`'s neutral event carries `command`). World's observe log keeps no `command`. Frame 2f ("No carrier -> `unmeasured: <why>`, never 0") keeps the gap loud, so this does not block. Fix: f13 names that field's carrier (for example the child's usage output, C4-5 (c)), or says none is named and C4-6 prints `unmeasured`. The Lead's choice.

## Seam and class notes

- Q4: the ruling binds to RW2-50's text. RW2 r1 went back to the Architect as a blocker (af0c7e6), so a rewritten RW2 must carry the ruling. If RW2-50 never lands, C4-15 edges keep "`observe` journals it marked `outside`, PR-P16)". That is the Lead's apply, not a passage here.
- XR seam: GJR-18 keeps `outside:` byte for byte. That holds the join XR12 needs, once finding 1 renames the carrier in the three texts.
- A28 (c) cites "C4-1 `refused`" for input revisions. After GJR-43 the match reads the record and the C4-1 definition is unchanged, so A28 (c) holds as written.

## Spot-checks

- F6 negative, code: `grep -rniE 'observe' factory measure/tools forge/tools .claude .github` -> 0. Same flags `--include=*.py -l` over the repo -> 0. Positive control of the same shape: `journal_launches` -> `./measure/tools/price.py`. `price.py` keys on `event.get("event") != "launch"` only.
- F6 negative, specs: every `observe` hit read in all 19 spec parts. C4-6 dashboard figures (part3b): `launch` fields and `docs_given`, no observe. A1 drift (`drift_read_factor` = bytes read / context bytes) is measured by the usage fields (part4 A1: `run_stage.py` watches per profile `usage_stream`, `context_tokens`). An observe event carries no byte count. part7: hook-point wait lists only, and `launches` = journal `launch` events. part4 "`observe` verdict `note`" is the hook's verdict channel, not a journal event (it stays). part10 hits outside A35 (GJR-44) are `observed_red`. Control in the same shape: `launch` gives 26 in part7 and 26 in part4.
- f12 reproduced: frame 2a "`passes` only from `ask.py` (its `stop` names a question ...)"; frame 3 "`ask.py ask --form critical` naming the debt's rule, its rows in the question's `holds`".
- Draft size 37668 B (`wc -c`), under the 40,000 cap.
- refs on HEAD with GJR-1..GJR-44 applied: `refs: green` (t4).

## Trail

- Read: the diff (whole); the verdict F1-F9; frame 2a (`outward_writes`, `passes`), 2f, 3; part3 C3-1 `note_write`, C3-4; part3b C4-1 `refused`, `open`, C4-5, C4-6, C4-15 edges; part4 A1 drift; part4-2 A9; part8 A28 (c); RW2-12, RW2-13, RW2-50.
- t1 `scratchpad/t-9870JGZ-1/oldonce.py ca91fe3 gjr-r1.md`: `parsed 44`; `44 old_hits=1`, all `all_parts=1`.
- t2 `disjoint-pinned.py` (GJR r1 ca91fe3, RW2 r1 0b05b36, SL r1 e267e99, parts ca91fe3): `parsed 44 64 33`, `overlaps []`, `G,R,S` `S,R,G` `R,G,S` `rev` `rand0-2` all `bad []`. SL r2 (HEAD) gives the same. The applied tree's observe sites are listed above.
- t3 `newolds.py`: `N1 frame count 1 overlaps []`, `N2 part3 count 1 overlaps []`, `N3 part3b count 1 overlaps []`.
- t4 `git archive HEAD` -> `scratchpad/t-9870JGZ-1/tree`, GJR applied (`applied GJR 44 bad []`), `refs.py --root <tree> check` -> `refs: green`.
