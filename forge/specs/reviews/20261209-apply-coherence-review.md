# Apply coherence review: b7e6165 + a5ab29f + 44af5cb (t-9854JGZ, critic)

Scope: text applied from the 17 drafts named in b7e6165, plus HP-P16 and HP-P22 (a5ab29f) and the 44af5cb passages (SF2, SF6, SF9a, SF11b, INS-P11, INS-P13). Base of every Old below: the tree at 44af5cb. Each Old was counted once in its part (script `olds.py`, trail).

## Verdict lines

- applied text, cross-draft coherence: blocker -- 3 blocking findings (F1-F3), 4 non-blocking (F4-F7); failure_class: tooling (F1, the apply script) and capability (F2, F3, a seam no single-draft critic could see)
- seam merge HP-P12 on GK-P23 (A19 K1): fit -- both insertions kept, the stray space gone, K1 reads "... the profile step's commands (...; C4-13), every start C4-1 names and the Live decisions duties (DOC-DISPATCH ..."; the neighbour defect in K1 is F5
- seam merge TA24 after J13's L23 (A32): fit -- L24 follows L23's tail; L6 (TA23), L16 (J12), owns (TA25) and project differs (TA26 after J10) name the same page; "the case author's page (TC-1a)" (TC-1b) and `test-case` (TC-1a2) are one page in two names, each resolvable (owns names `test-case.md` with TC-1a): no finding
- 44af5cb passages: fit -- C0-4 prepare (INS-P13 after HP-P16): the byte copy of `hosts/` first, then the install, coherent; one name defect, F7
- class completeness: walked the add-a-row form across every draft (OB-1 `<br>`, HP-1a/INS-1 "the same row, then", PR "placed by the Lead": F1); key numbers per card for C3-1, C3-2, C3-3, C3-5, C3-6, C3-7, C4-1, C4-2, C4-3, C4-5, C4-8..C4-11 (no collision: C3-1 K15/K16, C3-2 K10-K12, C3-5 K10/K11, C4-1 K15/K16 each defined once); every passage id left in spec text (F6); the `check_group` join's homes (F4); the option-count rule against every one-option question (F3)
- one road: fit_with_fixes -- F2 leaves the project-scope answer with no road; F4 is a second home of the group join
- probe: none -- spec text gate, no new behaviour in code

## Findings

**F1 (blocking; HP-1a HP-P3, INS-1 INS-P2, INS-P3, PR, OB-1 OB-P5, OB-1 C3-2 row).** Three accepted passages are absent from the tree: their New has the form `the same row, then «...»` and the apply script did not take that form. The frame 4 card index has no row for C4-13 or C4-14, and frame 6 has no `installed package` row. Yet C4-13 and C4-14 are cited across C4-1, C4-3, C4-5, A10, A19 and frame 1/8. PATHRES-1 left its C4-15 row to the Lead "after C4-11, as INS-P2", and it is not placed either. OB-1's own add-a-row form puts `<br>` inside one line, so the C4-12 row renders inside C4-8's last cell, and the `onboard` row renders inside `report`'s last cell. The commit message's check ("every New missing from the tree is edited by a later passage") is false for these three passages.
- spec.md:261 Old: «| `f/data/hook-points.yaml`, `f/data/hosts/`, `f/tools/host_adapter.py`, `f/hooks/`, `f/tests/test_hooks.py` | P3b |» New: the same text, then a line break and HP-P3's row «| C4-13 | Unknown harness: ... | placed by the Lead |» verbatim
- spec.md:266 Old: «| 3 | `f/tools/secret_rows.py`, `f/tests/test_secret_rows.py` | P3b |» New: the same text, then a line break and INS-P2's C4-14 row verbatim, then a line break and a C4-15 row from PATHRES-1's card head and owns (`f/tools/paths/`; rows in the C4-5 profile file and the six test files)
- spec.md:329 Old: «| `secret-patterns.yaml` | C1-5 | both secret hooks fail closed |» New: the same text, then a line break and INS-P3's row verbatim
- spec.md:267 Old: «| P3b |<br>| C4-12 |» New: «| P3b |», a line break, «| C4-12 |»
- part3.md:48 Old: «decide next steps. |<br>| onboard |» New: «decide next steps. |», a line break, «| onboard |»

**F2 (blocking; HP-1b HP-P23 joined to the C4-3 free-words clause, which SF-1's DISAGREEMENT reads).** At part3b.md:51, HP-P23 put the project-scope `critical` answer directly before "a free-words answer with no option -> classed by the conductor (C4-1) as DISAGREEMENT ... says". The registration question is asked before any story, and the conductor is a story launch, so free words there go to a mover that does not exist. HP-1b's own edge ("a free-words answer with no option -> no value, refused, door "choose `write` or `leave`"", draft section 1 and K3) never became a passage. Input: before any story, she answers `ask.py answer --scope project --question <qid> --words "only for the main repo"`. Output at HEAD: no road -- not refused and not classed. Old: «`<work_root>/project-answers/<qid>.json` (C4-13); a free-words answer» New: «`<work_root>/project-answers/<qid>.json` (C4-13), where a free-words answer with no option is refused, door "choose one of the offered options" (no story, no conductor); in a story a free-words answer»

**F3 (blocking; GK-1 GK-P21 vs the C4-3 option rule that HP-1b's K1 cites).** GK-P21 adds the Live decisions `noted` question, `ask.py ask --form critical` with one session-written option `noted`. The same card refuses "a question left with fewer than two role-written options" (K10: "one option left -> refused"), and HP-1b leans on that row ("fewer than two options: C4-3's own row"). Input: she says "the stand is at https://stg" between launches, and the session runs `ask --form critical` with the one option `noted`. Output: `refused: fewer than two moves`, so GK-1's own keys (the C4-1 test "the same for a `noted` answer between launches") cannot pass. part3b.md:51 Old: «options a form or cause row fixes stand as written» New: «options a form or cause row fixes, and the session's one `noted` option (Live decisions), stand as written»

**F4 (non-blocking; TC-1b J4 vs group-join TR29, TR27).** C4-2 K10 restates the join in its own words: "(their requirement's live expectation naming the group in `check_group`; none -> the one group)". GJ moved C4-2 Delivers to `record.group_checks` and states that "none derives a group". The two homes already differ: K10 does not say that `check_group: none`, an empty value or a check with no live expectation falls in the one group, and C3-1 K16 says it does. part3b.md:42 Old: «(their requirement's live expectation naming the group in `check_group`; none -> the one group)» New: «(`record.group_checks(story, g)`, C3-1; the one group `None` with no `--group`)»

**F5 (non-blocking; INS-1 INS-P6 vs HP-1a HP-P12 / GK-P23 in A19 K1).** INS-P6 made the exception plural: "The exceptions to AR-16. (1) ... (2) ...". K1 still checks that START.md names "the AR-16 exception", so the key run does not say which one. part4-2.md:134 Old: «the AR-16 exception, the profile step's commands» New: «the AR-16 exceptions, the profile step's commands»

**F6 (non-blocking; class: draft passage ids left in spec text, defined nowhere at HEAD).** Cross-draft cases: GJ cites TC-1a's TA9 and K15; RD-1 cites SF-1's SF9a. Same-draft cases: GK-1, PN-2, TC-1a, HP-1b, RD-1. Each passage id lives in a draft file that the spec does not name. Fixes (all part3b unless marked):
- part3.md:23 «(a check of the group with no live case, TC-1a TA9)» -> «(a check of the group with no live case, C4-1 `waiting`)»
- :9 «K16 (after TC-1a's K15) `stage_groups`» -> «K16 `stage_groups`»
- :7 «from its one `context.py` constant (GK-P5; P31)» -> «from its one `context.py` constant (P31)»
- :7 «`follows` written by `record.py init`, PN2nn, PN2oo;» -> «`follows` written by `record.py init` (C3-1);»
- part3.md:29 «refused with its door (PN2oo)» -> «refused with its door»
- :11 «(its relaunch file's cause naming that rule, GK-P14)» -> «(its relaunch file's cause naming that rule)»
- :11 «(TA9) launches the group's performer» -> «(`waiting`) launches the group's performer»
- :28 «its upload refused (TA29)» -> «its upload refused»
- :29 «| GK-P20, GK-P21, W-405JGZ;» -> «| `stopped`, C4-3 Live decisions, W-405JGZ;»
- :29 «to the `context.py` constant (GK-P22)» -> «to the `context.py` constant»
- :51 «named outside any launch (HP-P21))» -> «named outside any launch)»
- :60 «as C4-13's registration question (HP-P19)» -> «as C4-13's registration question (Delivers)»
- part6.md:44 «(the C3-5 table row stays as it is: SF-1's SF9a anchors on it)» -> «(C3-5's table row)»
- part8.md:55 «(A26, RD23)» -> «(A26)»
Fork ids (F-GK1, F-PR2, F-OB2-9) stay: they are rulings that the drafts name, not passage ids.

**F7 (non-blocking; INS-1 INS-P13 at 44af5cb vs A19 / C1-8).** The tree names the executable's path segment `bin/<goos>-<goarch>` 5 times and `bin/<host>` once (C0-4). `<host>` reads as the harness (the `hosts/` profiles in the same sentence). part2.md, C0-4 Delivers, Old: «`<source>/<work_root>/factory/bin/<host>/factory`» New: «`<source>/<work_root>/factory/bin/<goos>-<goarch>/factory`»

## Seam and class notes

- PR-P36 and PR-P37 (C4-9) are also absent. PATHRES-1 assigns them to the collector card's applier ("executor its applier, after it"), so they are a placed node, not a finding.
- GK-P23's second New is absent by design: it was rebased into HP-P12, see the verdict line above.
- Key-number check: every K number counted per card at HEAD. The repeats are references (a test row's `(K12)`, "-> K1 red") and cross-card citations ("C4-5 K3"), not second definitions. C4-3's "after a K3 refusal" (OB-2) means C4-5 K3; it comes from a single draft and is outside this gate's scope.

## Spot-checks

- Lead's claim "every New missing from the tree is edited by a later passage": not reproduced. A presence scan of every New (50-character pieces) found 8 wholly absent. 5 of them have a later passage or a placement: GK-P23 (rebased), PN2k (later C4-3 edits), TA18 (AC9), PR-P36 and PR-P37 (collector applier). 3 have none: HP-P3, INS-P2, INS-P3. Positive control: the same scan finds GK-P23's first New and TR27 present.
- `decode.unescape_rounds` and `decode.percent_rounds` (OB-2 and SD-1): one home, C4-11, and readers in C4-10/C4-3 by the same names. Coherent.
- `case_returns_max` (TC-1a TA3, frame 8) and A32 L6 (TC-1a2): the same unit, author launches per chain. Coherent.

## Trail

- Diff: `git diff c3c2eaa a5ab29f` (845023 bytes) and `git diff a5ab29f 44af5cb` (6 spec files, 9+/5-). HEAD now 44af5cb; working tree clean apart from foreign files.
- Drafts parsed: 18 files (HP-1c from `git show 6b4566f`), 453 `**id**` passage lines (incl. fork and note lines), grouped by card; most-shared cards (C4-3 11 drafts, C4-1 10, C3-2 9, C4-5 7, C3-1 7, C3-6 7, frame 2a 8, A19 4).
- Read whole at HEAD: A19 (part4-2), the C4-1 `open` line, C4-3 Delivers on project scope and options, the A32 head and L6/L16/L20-L24 rows, the C0-4 prepare clause, the frame 4 index and the frame 6 worlds table.
- Greps (counts): `check_group` contexts at HEAD 13, of which 1 is a second home (C4-2 K10); `fewer than two role-written options` at base 1; `choose \`write\` or \`leave\`` in spec 0, in the HP-1b draft 1; passage-id citations at HEAD 15 (pattern GK-P/HP-P/PN2/TA/TR/AC/RD/SF/J), positive control `TA9` 2; `bin/<goos>` 5, `bin/<host>` 1; `| C4-13 |`, `| C4-14 |`, `| C4-15 |` in spec.md 0, `| C4-12 |` 1; `<br>` in part3 1 (base 0).
- Old uniqueness: `olds.py` over 23 Olds, each count 1 at 44af5cb (scratchpad t-9854JGZ-1).
