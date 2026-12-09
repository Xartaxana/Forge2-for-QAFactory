# Clean-spec clashes, K1 behaviour: items 1-6 and 8 (t-9964JGZ, designer draft r0, 09.12.2026)

source: forge/specs/20261209-clean-spec-clashes-brief.md (whole); digests forge/specs/reviews/20261209-clean-spec-digests.md (section 7 of all ten); live parts frame, part2, part3, part3b, part4, part4-2, part4-3, part6 (A26); model forge/specs/drafts/20261209-fold3-G6-draft.md; records D-54HOU, D-57HOU, D-58HOU, D-59HOU, W-419HOU, W-420HOU, W-421HOU (forge/owner-words.yaml, read whole); carriers forge/specs/20261209-slimming-pass-3-rulings.md (R3 3), forge/archive/20261209-slimming-pass-2-rulings.md (b), B4 (built card, carrier forge/archive/spec-history/20261125-forge2-light-factory-spec-part4b.md).
handoff: this file, whole. owns: this file only. The Lead applies P3K1-1..P3K1-34 (one full Old each) to frame, part2, part3, part3b, part4, part4-2, part4-3.
designer: forge/specs/drafts/20261209-clash-K1-draft.md (on the Lead's acceptance)
manifest-skip: readers list attached by the Lead -- none attached; readers named in section 4c from the Greps of the trail
manifest-skip: the scratch apply with apply2.py and `refs.py check` -- no shell in this role (environment check is outside this role's tools -- a tier with Bash is needed); the Lead runs both
No shell: Olds were copied from Read output (part2, part3b C4-1, part4-3 whole lines) or from Grep -o windows (frame, part3, part3b C4-3/C4-12/C4-14, part4, part4-2); per-Old uniqueness counts were NOT each measured (budget cut, see section 5): `estimate, not verified` -- apply2.py's count check is the measurement.

## 1. Scope and checks
- Text only, behaviour clashes of items 1-6 and 8. No amended-by line, no carry-table row, no `factory/` file, no stale-only edit (item 7 is K2's). K2's sentences (part headers, frame 6 seams, C2-1 K5, C4-9/10/11/15 archive paths, part3 section 4 "conductor" notes, A26 F74 status) are not touched; the part3 section 4 F7 gap line (P3K1-28) is another sentence of that section.
- variety: none -- no language, project, harness or case gains or loses a road; each passage makes one card say the rule another card or a decision already holds.
- factory/RULES.md headings touched: none.
- checks altered: none added. Item 5 adds a pointer row to C3-3's table for five gate rows already defined (A3, A6, A7, A8, A16): no new check, no meaning change. Item 8 folds B4's run-row fields into C0-4 (forge `measure/`, built card's text): K2 and the test row change wording to B4's; owner: data (code), class: presence -- B4's own, no new check.
- project differs / free agent: A36's two answers follow A26 K28 (P3K1-8, P3K1-9); no other card's answer changes.
- Per item (the brief's numbering):
  1. SETTLED by C4-13 (the card on this subject; its clause "written once in C4-1 edges": live launch error -> `probe --stale`, `stopped` with the profile step's door; comparison|night -> `no_move` `cause: host_launch`) and by D-54HOU's carrier, slimming pass 2 rulings (b): "A launch error stays as it is: `no_move` with the error text, never another launch" -- the decision changed nothing for launch errors. A `dead_end` question with `retry` (one more launch) cannot serve a launch error that is never followed by another launch. Passages P3K1-1..-4 (C4-1 dead end x2, frame 2a, A36 edge). Analog in C4-2: fork Q2.
  2. SETTLED in part, fork for the rest. `to_report` (fix_round) and `no_move` (after_critic) are two subjects: frame 2a's `fix_round` row is "open critic findings"; an unmet after_critic data rule is frame 2a's `refused` (C3-3 table rows G4.5, G6.3, G6.1/D1). P3K1-5 says so in C4-1. Left open, no text decides it: which counter bounds the after_critic relaunches -- C4-1 "counted in F8" vs frame 2a `refused` "after `refusal_relaunch_max`": fork Q1.
  3. RULED by the Architect (A26 wins). A36 passages P3K1-6..-14; the one other restatement of "explore after product" in the live parts: C3-2's example (P3K1-15). Already settled, no passage: C4-1 (`open`: "the explore launch at `reds`: A36"); part4-3 section 4 index (2b, 2c rows name the row field and the advisory rule only, no timing); part5 rows ("`--launch explore` only at `reds`", "C4-1 (no explore step after `product`)").
  4. SETTLED by frame 2g ("`.light-factory/knowledge.yaml` under the project root: the project marker, read before key `work_root`") and C4-15 (marker fixed whatever `work_root` says; its test "`work_root` `qa/lf` from the marker's `knowledge.yaml`"): a file holding `work_root` cannot live under `work_root`. P3K1-16 (C4-14 R8).
  5. SETTLED. (a) G3.5, G4.6, G5.4, G6.4, D4 are frame 3 rows by their cards (A8, A7, A16, A3, A6: "frame 3 new row"; part5 counts them in the 47; C3-3's predicate list already names them); C3-3 Delivers says one row per frame-3 id: P3K1-17 adds the pointer row. (b) C3-1: "`empty-outcomes.yaml` ... one row per required section (AR-23)"; `bugs` is a required leave of `reds` (part3 stage table); C4-3 names its kind `no_bugs`: P3K1-18 names the row in C3-1.
  6. SETTLED by D-57HOU (carrier: slimming pass 3 rulings R3 3: "an explicit answer to a factory question (an option, or the label alone) passes a gate (P13); free words never do (D-54HOU). `stops_waived` (C3-6) and A35's switch count only such an answer"). One wording, "her explicit answer ... never free words", in A5, A10 and the siblings C3-6, C4-1 `at_stop`, C4-3, C4-12: P3K1-19..-24. Frame 1 and 2a already say it (source `answer:<qid>` only, beside the explicit-answer sentence): untouched.
  8. SETTLED by B4 (built forge card, "Price is a forge metric": its `amends:` lines name part2 Common, C0-4 run row, K2, test row, C0-5, K3, part3 Common, part3 rates gap line, frame P18 and 2f; only C2-6, C2-7, C2-8, C4-6, C4-7 were applied) and D-59HOU ("D5 (no money in files): the carrier is P18, unchanged; a tariff row in measure/ is not a task's price; the factory side stands in the live unbuilt cards C4-6, C4-7" -- C4-7 writes price per run into `measure/runs/phase4/` with tariff date). The live part4b-2 readers line agrees ("`arm.py collect` (C0-4, changes: per-model tokens, `harness_cost`, calls `compute`), C0-5, C2-6..C2-8, C4-7 result writers"). The "one sentence" the Architect asks for is B4's split, applied at its ten unapplied sites: P3K1-25..-30 plus -31..-34 (see 4b for the P18 wording residual).
- nothing new: words that come from no card or decision are pointers only ("C4-13", "A26 K28", "frame 2g, C4-15", "D-57HOU", "B4", "D-59HOU", "the stage-5 line below").

## 2. Passages
Form: **P3K1-n** <part>, <card, section>. Old: «...» New: «...».

**P3K1-1** part3b, C4-1 THE DEAD END, the cause list (item 1; C4-13). Old: «(still refused after the last allowed relaunch, a state the data lacks, a launch error, a second cut on the same set,» New: «(still refused after the last allowed relaunch, a state the data lacks, a launch error in `mode: comparison|night` (in live: the edges' host launch error, C4-13), a second cut on the same set,»

**P3K1-2** part3b, C4-1 THE DEAD END, last sentence but one (item 1). Old: «A launch error stays `no_move` with its error text, never followed by another launch.» New: «A launch error is never followed by another launch: in `mode: comparison|night` it stays `no_move` with its error text, in live it takes the edges' road (C4-13).»

**P3K1-3** frame, 2a state table, the `no_move` row's causes (item 1; C4-13 via C4-1 edges). Old: «a state the data lacks, a launch error, a second cut on the same set» New: «a state the data lacks, a launch error in `mode: comparison|night` (in live: C4-1 edges, C4-13), a second cut on the same set»

**P3K1-4** part4-3, A36 edges, the launch-error edge (item 1 sibling). Old: «launch error -> `no_move` as any;» New: «launch error -> as any launch's (C4-1 edges, C4-13);»

**P3K1-5** part3b, C4-1 `fix_round`, rounds spent (item 2, the settled half; frame 2a rows). Old: «rounds spent (F8: 2, row `fix_rounds_max`, A13) -> `to_report`, go on.» New: «rounds spent (F8: 2, row `fix_rounds_max`, A13) -> the open critic findings `to_report`, go on (an unmet after_critic rule takes the after_critic road under `open`).»

**P3K1-6** part4-3, A36 Delivers, the launch (item 3; A26 K28). Old: «- Delivers: once per story, after `product` exits, `run_stage.py` launches `explore` (env `FACTORY_STAGE=product`, `FACTORY_GROUP=explore`, `FACTORY_KIND=explore`) with `context.py --stage product --group explore`:» New: «- Delivers: at `reds` only (no explore launch runs after `product`: A26 K28), when the reds performer has written its goal row (the stage-5 line below), `run_stage.py` launches `explore` (env `FACTORY_STAGE=reds`, `FACTORY_GROUP=explore`, `FACTORY_KIND=explore`) with `context.py --stage reds --group explore`:»

**P3K1-7** part4-3, A36 Delivers, the exit's stage (item 3; A26's C3-3 line: `--stage reds` only). Old: «Exit: `exit_check.py --launch explore --stage <product|reds>` judges» New: «Exit: `exit_check.py --launch explore --stage reds` (the only stage it takes: A26) judges»

**P3K1-8** part4-3, A36 project differs (item 3). Old: «the explore step and its places (after `product`; at `reds` on a named goal)» New: «the explore step and its place (at `reds` on a named goal; none after `product`, A26 K28)»

**P3K1-9** part4-3, A36 free agent, the cost (item 3). Old: «Cost: one launch per story, two with a stage-5 goal» New: «Cost: one launch per `reds` stage that names a goal, none without»

**P3K1-10** part4-3, A36 Delivers, the debtor's exit column (item 3). Old: «never the stage's own exit column (G2.x at `product`, G5.x at `reds`)» New: «never the stage's own exit column (G5.x at `reds`)»

**P3K1-11** part4-3, A36 Delivers, the stage state and the move after `met` (item 3; the stage-5 line: "before the stage's exit rules"). Old: «The stage's state is not touched (`product` stays `exited`, `reds` stays as it is)» New: «The stage's state is not touched (`reds` stays as it is)»

**P3K1-12** part4-3, A36 Delivers, last clause (item 3). Old: «met -> the route goes on; then `plan` launches and reads its rows (`findings`, `questions`).» New: «met -> the route goes on: the `reds` exit rules run (the stage-5 line below).»

**P3K1-13** part4-3, A36 edges, the product edge (item 3; A26: "A36 edges `product` exited with no environment -> explore still launched ... -> this card's keys and edges"). Old: «`product` exited with "no environment" (G2.1) -> explore still launched (it reads code and documents; a look needing the stand -> `outcome: not_done`, reason "stand unavailable" with attempt); » New: «»

**P3K1-14** part4-3, A36 keys K1, K2 (item 3; A26: K1, K2 moved, K28 holds). Old: «- keys: K1 after `product` exits, exactly one explore launch with its caps, tools and env, then `plan`; K2 explore cut at its time cap (600 s by default) -> no relaunch, `plan` launches, the facts item» New: «- keys: K1 no explore launch after `product` (A26 K28); K2 explore cut at its time cap (600 s by default) -> no relaunch, the `reds` exit rules run, the facts item»

**P3K1-15** part3, C3-2 edges, the `grouped: no` example (item 3 restatement). Old: «a `grouped: no` stage prints no list (`--group explore` at `product`)» New: «a `grouped: no` stage prints no list (`--group explore` at `reds`, A26)»

**P3K1-16** part3b, C4-14 refusal doors, R8 (item 4; frame 2g, C4-15). Old: «R8 -> "fix or remove `<work_root>/knowledge.yaml` (C3-6), then install again"» New: «R8 -> "fix or remove `.light-factory/knowledge.yaml` (C3-6), then install again" (the marker's file, read before `work_root`: frame 2g, C4-15)»

**P3K1-17** part3, C3-3 table, a pointer row for the five gate rows (item 5 (a)). Old: «| G3.C, G4.C, G6.C | critic (state `in_critic`) |» New: «| G3.5, G4.6, G5.4, G6.4, D4 | in each card's gate row (frame 3 new rows): G3.5 A8, G4.6 A7, G5.4 A16, G6.4 A3, D4 A6 | in the same card |
| G3.C, G4.C, G6.C | critic (state `in_critic`) |»

**P3K1-18** part3, C3-1 Delivers, the `no_bugs` row (item 5 (b); "one row per required section"; C4-3). Old: «`empty-outcomes.yaml` row `kind: no_cases`, section `cases`,» New: «`empty-outcomes.yaml` row `kind: no_bugs`, section `bugs` (the word C4-3 closes G5.P by when no bug is drafted); row `kind: no_cases`, section `cases`,»

**P3K1-19** part4, A5 project differs (item 6; D-57HOU R3 3). Old: «waivable by her standing word (S1)» New: «waivable only by her explicit answer (`stops_waived`, C3-6; never free words, D-57HOU; S1)»

**P3K1-20** part4-2, A10 Delivers, `stops_waived` (item 6). Old: «`stops_waived` (a stop is waived only by her answer, C4-3)» New: «`stops_waived` (a stop is waived only by her explicit answer, never free words: C4-3, D-57HOU)»

**P3K1-21** part3, C3-6 Delivers, stops she does not want to see (item 6 sibling). Old: «stops the person does not want to see: waived by the person's standing word, never G6.P (D-38).» New: «stops the person does not want to see: waived only by the person's explicit answer, never free words (D-57HOU), never G6.P (D-38).»

**P3K1-22** part3b, C4-1 `at_stop`, Waiver (item 6 sibling). Old: «Waiver (her word alone waives a stop, only an `answer:<qid>` source counting;» New: «Waiver (her word alone waives a stop, only an `answer:<qid>` source counting, an explicit answer, never free words (D-57HOU);»

**P3K1-23** part3b, C4-3 project differs, stops (item 6 sibling). Old: «stops -> waived by the person's word (decision 1), never G6.P or a `critical` question» New: «stops -> waived only by the person's explicit answer (decision 1; never free words, D-57HOU), never G6.P or a `critical` question»

**P3K1-24** part3b, C4-12 edges, a found README (item 6 sibling). Old: «(A10; a stop is waived only by her answer; the `stand` account is hers alone)» New: «(A10; a stop is waived only by her explicit answer, never free words, D-57HOU; the `stand` account is hers alone)»

**P3K1-25** part2, section 1 Common, money (item 8; B4 word for word, D-59HOU). Old: «no money figure in any file (F7);» New: «no money figure in a factory file (F7); forge measurement files carry price per B4 (D-59HOU);»

**P3K1-26** part2, C0-4 run row (item 8; B4's C0-4 line word for word). Old: «`tokens` (in, out, cache read, cache write), `human_count`, `passes`, `status` (`measured | unmeasured: <why>`). Keys matching `cost|usd|price` are dropped before any repo write;» New: «`tokens` per model (`<model>: {in, out, cache_read, cache_write}`), `human_count`, `passes`, `status` (`measured | unmeasured: <why>`); the harness-reported cost is kept as `harness_cost` (with its currency; a check field, never the price); the run row gains `price` (or `from`/`to` on disagreement), `currency`, `rate_rows` (model -> `tariff_date` of the row used), `agree` (`yes | no | one source | not comparable: <why>`) from `price.compute` (B4);»

**P3K1-27** part2, C0-4 keys K2 (item 8; B4). Old: «K2 no money key in a run row or collected file;» New: «K2 every run row carries price with tariff date, or `price: unmeasured: <why>`; `harness_cost` beside it or `harness_cost: unmeasured: <why>`;»

**P3K1-28** part3, section 4 gap notes, the F7 rate line (item 8; B4's part3 gap line). Old: «reading in C4-6 -- `--rates` at display, outside the repo.» New: «forge rates live in `measure/rates.yaml` (B4); the factory's `--rates` stays display-only (C4-6).»

**P3K1-29** part3, section 1 Common, money (item 8; B4 word for word). Old: «No money figure or rate value anywhere (F7).» New: «No money figure or rate value in a factory file or a project (F7); forge `measure/` per B4.»

**P3K1-30** part2, C0-4 test row (item 8; B4). Old: «money keys dropped | F7;» New: «price from tokens x rate row per model; harness figure kept and compared; range on disagreement; no rate -> unmeasured | B4;»

**P3K1-31** part2, C0-5 Delivers (item 8; B4 "money keys stripped" -> "price per run (B4)"). Old: «money keys stripped; raw logs in `copies_root`.» New: «price per run (B4); raw logs in `copies_root`.»

**P3K1-32** part2, C0-5 keys K3 (item 8; B4). Old: «K3 money grep (the dollar sign, `usd`, `руб`, `cost`; -i) over the run folder: 0 hits;» New: «K3 every run row has price with tariff date or `unmeasured: <why>`; prices in `result.md` cite `price.py` output;»

**P3K1-33** frame, 2f, the dashboard's money (item 8; B4 word for word). Old: «time per story and stage; money F7.» New: «time per story and stage; money: factory at display (F7); forge price by `measure/tools/price.py` (B4).»

**P3K1-34** frame, section 1 principle trace, P18 (item 8; B4's P18 line without its old line references, which `refs.py` refuses). Old: «- P18: tokens and time in files, money at display (F7); two-source equality phase 8 -> money in a file.» New: «- P18: the factory's files in a project carry tokens and time, money only at display (F7); forge measurement files under `measure/` carry price with its tariff date, tokens and time beside it (B4; a tariff row is no task's price, D-59HOU); two sources must agree -- the forge: tokens x dated rate row vs the harness's own cost figure (B4); the factory: two-source equality at display, phase 8 -> money in a factory file; a forge price with no tariff date or no tokens beside it; one figure shown as exact while the sources disagree.»

## 3. Forks (options, costs, a recommendation; none drafted as a passage)
- Q1 (item 2, the counter). What bounds the after_critic relaunches of an unmet data rule? (a) F8 (`fix_rounds_max`), as C4-1 `open` says ("counted in F8: rounds spent -> `no_move`") and as C3-3's G6.1/D1 row reads ("open after it -> a fix round"); frame 2a `refused` row gains "(an after_critic debt: within F8, C4-1)". Cost: one clause in the frame. (b) `refusal_relaunch_max`, as frame 2a `refused` says for "exit or `after_critic`"; C4-1's "counted in F8" -> "counted as any refusal", C3-3's D1 "a fix round" reworded. Cost: three sentences, and the critic's re-check round no longer shares F8. Both end in `no_move` and the `dead_end` question (D-54HOU (2)). Recommended: (a) -- two texts already say F8, one round counter per critic-seen document.
- Q2 (item 1 analog, another card). C4-2 edges "critic launch fails -> `no_move`": in live, is a failed critic launch C4-1's host launch error? (a) yes when the launch line fails: "critic launch fails -> as C4-1 edges' host launch error (C4-13)". Cost: one pointer in C4-2. (b) no: a critic launch failure stays `no_move` and the `dead_end` question in live too (it differs from the harness failing). Cost: none in text; the two roads then differ by launch kind. Recommended: (a) -- one road for a launch line that cannot start (`critic.py` starts its launch through the same `host_adapter.launch_line`, C4-1 Delivers "the same call before every launch it starts"; `estimate, not verified` that C4-2 says so).
- Q3 (item 8 residual). PRINCIPLES P18's live line reads "Money is never written into repository files (the report)". B4 scopes it to the factory and D-59HOU keeps "the carrier is P18, unchanged" while naming C4-7 (prices in `measure/runs/`). (a) leave P18 as is: "(the report)" read as its scope, B4 and D-59HOU decide the forge side (passages above stand). (b) ask the owner to word P18's sentence by side. Cost: one owner question. Recommended: (a) -- the decision record of 09.12 already read P18 so; the owner-words record at owner-words.yaml whose words are "пусть с расходами, это же скорее метрика чем реальные деньги. Я же на подписке" (id not read: budget cut) may be her word on this subject -- the Lead reads its id and scope before acceptance.

## 4. For the Lead
### 4a. Shared sentences and order
- part4-3 A36: P3K1-4, -6..-14 each cut their own clause; P3K1-13 ends with "attempt); " and P3K1-4 begins at "launch error": no overlap. No New holds a later Old.
- part3b C4-1: P3K1-1, -2, -5, -22 in four different bullets.
- frame: P3K1-3 (2a), -33 (2f), -34 (section 1). The 2a row's "(A1; W-419HOU, W-420HOU)" and its tail stay.
- No amended-by line is edited; C0-4 and C0-5 already name B4 on theirs.
### 4b. Analogs and residuals (not drafted)
- A36 Delivers still hands "the `exploration` craft page": A26 (on A36's amended-by line) sets the launch row's set to exploration, deep-look -- a recorded amendment, left for the fold.
- C0-3 Delivers "money-checked by the Lead" (B4 removed the F15 clause in its own place; harmless here): K2's call.
- frame 2a `no_move` row and C4-1 list "a launch error" before "a second cut"; after P3K1-1/-3 the live road is named in place; C4-13's own Delivers clause is unchanged.
### 4c. Readers of the touched files
- The touched parts are read by the builders of their cards; forge/board/check_coverage.py globs the parts and reads `^### ` keys (no heading changes); forge/board/plan.json and forge/refs.json list file names (unchanged). No `factory/` file is touched. A Grep of READER_ROOTS less RECORDS was not run this round (budget cut): `estimate, not verified`; the G6 draft's run of the same search (3f there) found these readers only.

## 5. Trail
- Read: CLAUDE.md (context); the dispatch; the brief whole; digests section 7 x10 and the A36/explore lines; G6 draft whole; part4-3 whole; part6 A26 head through K33 (amends, Delivers, keys, edges, third question, test); part3b C4-1 whole and C4-13 head through its run_stage clause; part2 lines 1-60; part3 C3-3 table; frame 2a rows `refused`, `in_critic`, `fix_round`; owner-words D-54HOU, D-57HOU, D-58HOU, D-59HOU, W-419HOU, W-420HOU, W-421HOU whole; slimming pass 3 rulings R3; slimming pass 2 rulings (b); archived B4 whole; apply2.py whole; refs.py check head.
- Greps (content, -o windows): explore/after product over the parts; launch error; rounds spent|to_report|F60; knowledge.yaml|.light-factory|marker; G3.5|G4.6|G5.4|G6.4|D4; no_bugs|empty-outcomes; standing word|waived only|stops_waived; money|price|tariff|F7|price.py|rates.yaml; group explore; `### C4-1x` headings.
- Budget: the token cap warning came before the per-Old count Greps and the readers Grep; both are listed above as not run. Done: every item of the scope answered (passages, forks Q1-Q3, or already settled). Not done: Old uniqueness counts; readers Grep; reading the owner record behind Q3.
