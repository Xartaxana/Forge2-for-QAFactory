# Clean-spec clashes, K1 behaviour: items 1-6 and 8 (t-9964JGZ, designer draft, attempt 2 = fix round r1, 09.12.2026)

## Revision r1
Full rewrite (section 1 changes: item 1 ruled the other way). Passage ids kept; new ones from P3K1-35.
- F1 -> P3K1-1, P3K1-4 withdrawn; P3K1-2, P3K1-3 redrafted to the Architect's (a); new P3K1-35 (C4-13 clause), P3K1-36, P3K1-37 (C4-1 edges), P3K1-38 (C4-13 K5) -> sections 1, 2
- F2 -> new P3K1-42..-45 (A36 Delivers goal sentence, test row, free agent, stage-5 line) -> section 2
- F3 -> P3K1-26, -27, -30 keep the money-key drop with its allow-list -> section 2
- F4 -> P3K1-18 gives the row its `words` from C4-3's own text -> section 2
- F5 -> new P3K1-46 (C3-5 project differs) -> section 2
- F6 -> Q3 closed (Lead ruling); P3K1-25, -34 cite W-432JGZ; P3K1-34 restores B4's "the price is one" and range clauses -> sections 2, 3
- F7 -> 4b names the forge/FACTORY.md lines as an Architect node -> section 4
- F8 -> 4b lists A26's X4 and C3-3 CLI amends of A36 -> section 4
- Ruling Q1 (a) -> P3K1-5 redrafted (two outcomes distinct); new P3K1-39 (frame 2a `refused`), P3K1-40 (C4-1 relaunch block) -> sections 1, 2
- Ruling Q2 (a) -> new P3K1-41 (C4-2 edges; C4-2 starts the critic by "fresh launch via `host_adapter`", not by name `launch_line`) -> sections 1, 2
- K2 review finding 7 -> P3K1-37 carries "(unscored by C0-4, HP-1c)" -> section 2
- new forks Q4, Q5 (met while drafting F1) -> section 3

source: forge/specs/20261209-clean-spec-clashes-brief.md (whole, Rulings verbatim); review forge/specs/reviews/20261209-clash-K1-review.md; K2 review finding 7 (forge/specs/reviews/20261209-clash-K2-review.md); digests forge/specs/reviews/20261209-clean-spec-digests.md (section 7 of all ten); live parts frame, part2, part3, part3b, part4, part4-2, part4-3, part6 (A26); records D-54HOU, D-57HOU, D-58HOU, D-59HOU, W-419HOU, W-420HOU, W-421HOU, W-432JGZ; carriers forge/specs/20261209-slimming-pass-3-rulings.md (R3 3), forge/archive/20261209-slimming-pass-2-rulings.md (b), B4 (forge/archive/spec-history/20261125-forge2-light-factory-spec-part4b.md); measure/tools/arm.py (`MONEY_KEEP`, `drop_money`).
handoff: this file, whole. owns: this file only. The Lead applies P3K1-2, -3, -5..-46 (P3K1-1, -4 withdrawn) to frame, part2, part3, part3b, part4, part4-2, part4-3.
designer: forge/specs/drafts/20261209-clash-K1-draft.md (on the Lead's acceptance)
manifest-skip: readers list attached by the Lead -- none attached; readers named in 4c from the Grep of the trail
manifest-skip: the scratch apply with apply2.py and `refs.py check` -- no shell in this role (environment check is outside this role's tools -- a tier with Bash is needed); the Lead runs both
No shell: every Old was copied from Read output of its line, or from a Grep -o window; the new Olds of this round were counted by Grep (section 5); apply2.py's count check is the measurement.

## 1. Scope and checks
- Text only, behaviour clashes of items 1-6 and 8. No amended-by line, no carry-table row, no `factory/` file, no stale-only edit (item 7 is K2's). K2's sentences are not touched; seams in 4a.
- variety: none -- no language, project, harness or case gains or loses a road; each passage makes one card say the rule a ruling, another card or a decision already holds. Q2 removes a second road (critic launch vs stage launch).
- factory/RULES.md headings touched: none.
- checks altered, each with its owner and class:
  - item 1 (F1, Architect 14:32): a live host launch error gains the `dead_end` question it lacked in C4-1 edges; owner intent (her explicit answer moves the stopped story), class safety (P13; "no stop without a question", D-57HOU R3 4). Direction of error: a question asked where none was due costs her one answer; a stop with no question leaves a stopped story silent -- the worse side, now closed. Adversarial inputs: her `retry` before the profile step -> the relaunch's `probe_state` read still not PROVED -> `stopped` with the door again (C4-1 edges), nothing loops: code never launches by itself; comparison|night -> no question, `no_move` `cause: host_launch`, unchanged.
  - item 2 (Q1, Architect 14:22): after_critic relaunches of an unmet data rule count in F8 `fix_rounds_max`, not in `refusal_relaunch_max`; owner data (code: one counter), class shape (a loop bound). Direction of error: a relaunch counted in the wrong counter ends early or late; both end in `no_move` and the `dead_end` question (D-54HOU (2)), never an endless loop.
  - item 8 (F3): C0-4's money-key drop stays, now with its allow-list in the text (as built: `arm.py` `MONEY_KEEP`, `drop_money`); owner data (code), class presence -- no new check; the spec regains the rule the code holds.
  - item 5: a pointer row and one empty-outcome row, no new check.
- project differs / free agent: A36's two answers follow A26 K28 (P3K1-8, -9, -44); no other card's answer changes.
- Per item (the brief's numbering):
  1. RULED by the Architect (F1 (a), 14:32): a live launch error is `stopped` plus one `dead_end` question whose text carries the error and the door "run the profile step"; D-54HOU (2) is the later ruling; C4-13's edge points at that question; no part8 A28 edit (A28 already says "the `dead_end` question at ... a host launch error"); code never relaunches by itself, her `retry` is the one relaunch, after the profile step; comparison and night stay `no_move`, `cause: host_launch`, stopped and named. Passages: P3K1-2 (THE DEAD END), P3K1-3 (frame 2a), P3K1-35 (C4-13 clause), P3K1-36, -37 (C4-1 edges), P3K1-38 (C4-13 K5). Withdrawn: P3K1-1 (the cause list already names "a launch error" in both modes), P3K1-4 (A36's "launch error -> `no_move` as any" is right under (a)). The critic launch: Q2 below. Met while drafting: Q4, Q5 (forks).
  2. RULED (Q1 (a), Architect 14:22). Two outcomes kept distinct: critic FINDINGS left when F8's rounds are spent -> `to_report`, work goes on (P3K1-5, C4-1 `fix_round`); an unmet DATA rule left when they are spent -> `no_move` and the `dead_end` question (C4-1 `open` already: "counted in F8: rounds spent -> `no_move`, the `dead_end` question"). Frame 2a `refused` gains the pointer (P3K1-39); the C4-1 relaunch block's round line names F8 for an after_critic refusal (P3K1-40). Unchanged, already agreeing: C4-1 `open`, C4-2 Delivers "counted in F8 (N5)", C3-3 G6.1/D1 "open after it -> a fix round"; `refusal_relaunch_max` stays the exit-refusal counter before the critic (frame 2a, C4-1 K2, part4 A1 invariant, part6 A26 K12: all exit refusals).
  Q2 (a), item 1's analog: C4-2 Delivers starts the critic by "fresh launch via `host_adapter` with the launch env marking a critic launch (N6)"; it does not name `launch_line` (C4-1 Delivers names `host_adapter.launch_line(profile, role, prompt, model)` for every launch `run_stage.py` starts). The pointer names what C4-2 has: P3K1-41.
  3. RULED by the Architect (A26 wins). A36 passages P3K1-6..-14 and, for the four sentences left in the old timing (F2), P3K1-42..-45; C3-2's example P3K1-15. Already settled, no passage: C4-1 `open`; part4-3 section 4 index; part5 rows.
  4. SETTLED by frame 2g and C4-15 (the marker's `knowledge.yaml` is read before `work_root`): P3K1-16 (C4-14 R8).
  5. SETTLED. (a) G3.5, G4.6, G5.4, G6.4, D4 are frame 3 rows by their cards: P3K1-17 adds the pointer row to C3-3. (b) `bugs` is a required leave of `reds`; C4-3 closes G5.P by `empty: no_bugs` "with no bug drafts": P3K1-18 names the row in C3-1 with those words.
  6. SETTLED by D-57HOU (R3 3: an explicit answer passes a gate, free words never). One wording in A5, A10, C3-6, C4-1 `at_stop`, C4-3, C4-12, C3-5: P3K1-19..-24, P3K1-46.
  8. SETTLED by B4 (built forge card) and D-59HOU, with W-432JGZ (her word, forge scope: spend figures are a metric in forge 2 and may stand in files; the Lead's Q3 ruling). B4's split at its unapplied sites: P3K1-25..-34; C0-4 keeps "keys matching `cost|usd|price` are dropped" for every key outside the one allow-list (F3; the Architect's "one sentence").
- nothing new: words that come from no card or decision are pointers only ("C4-13", "A26 K28", "frame 2g, C4-15", "D-57HOU", "B4", "D-59HOU", "W-432JGZ", "the stage-5 line below", "F8", "THE DEAD END").

## 2. Passages
Form: **P3K1-n** <part>, <card, section>. Old: «...» New: «...».

**P3K1-1** (withdrawn: F1 -- under the Architect's (a) the cause list's "a launch error" is right in both modes; the live text is carried by P3K1-2)

**P3K1-2** part3b, C4-1 THE DEAD END, last sentence but one (item 1; F1 (a)). Old: «A launch error stays `no_move` with its error text, never followed by another launch.» New: «A launch error, or in live a `launch` not PROVED at `next` or `resume`: the question's text also carries the error text (or `launch not proven: <why>`) and the door "run the profile step of START.md, then answer `retry`" (C4-1 edges, C4-13); its options are `retry` and `stop` only (no rule allows a pass over a launch that cannot start); code never launches again by itself, her `retry` being the one relaunch, after the profile step, and the session then runs `resume --story <id>`, its own move, never her door; in `mode: comparison|night` it stays `no_move` with its error text and `cause: host_launch`, `stopped` and named, nothing asked.»

**P3K1-3** frame, 2a state table, the `no_move` row's move (item 1; F1 (a)). Old: «a launch error is never another launch.» New: «after a launch error code never launches again by itself: in live the `dead_end` question carries the error and the door "run the profile step" and her `retry` is the one relaunch, after that step (C4-1 edges, C4-13).»

**P3K1-4** (withdrawn: F1 -- A36's "launch error -> `no_move` as any" holds under (a): a live explore launch error reaches the dead end as any launch's)

**P3K1-5** part3b, C4-1 `fix_round`, rounds spent (item 2; Q1 (a), the two outcomes). Old: «rounds spent (F8: 2, row `fix_rounds_max`, A13) -> `to_report`, go on.» New: «rounds spent (F8: 2, row `fix_rounds_max`, A13) -> the critic findings left go `to_report`, work goes on (an unmet data rule left when F8's rounds are spent -> `no_move` and the `dead_end` question, `open`).»

**P3K1-6** part4-3, A36 Delivers, the launch (item 3; A26 K28). Old: «- Delivers: once per story, after `product` exits, `run_stage.py` launches `explore` (env `FACTORY_STAGE=product`, `FACTORY_GROUP=explore`, `FACTORY_KIND=explore`) with `context.py --stage product --group explore`:» New: «- Delivers: at `reds` only (no explore launch runs after `product`: A26 K28), when the reds performer has written its goal row (the stage-5 line below), `run_stage.py` launches `explore` (env `FACTORY_STAGE=reds`, `FACTORY_GROUP=explore`, `FACTORY_KIND=explore`) with `context.py --stage reds --group explore`:»

**P3K1-7** part4-3, A36 Delivers, the exit's stage (item 3; A26's C3-3 line: `--stage reds` only). Old: «Exit: `exit_check.py --launch explore --stage <product|reds>` judges» New: «Exit: `exit_check.py --launch explore --stage reds` (the only stage it takes: A26) judges»

**P3K1-8** part4-3, A36 project differs (item 3). Old: «the explore step and its places (after `product`; at `reds` on a named goal)» New: «the explore step and its place (at `reds` on a named goal; none after `product`, A26 K28)»

**P3K1-9** part4-3, A36 free agent, the cost (item 3). Old: «Cost: one launch per story, two with a stage-5 goal» New: «Cost: one launch per `reds` stage that names a goal, none without»

**P3K1-10** part4-3, A36 Delivers, the debtor's exit column (item 3). Old: «never the stage's own exit column (G2.x at `product`, G5.x at `reds`)» New: «never the stage's own exit column (G5.x at `reds`)»

**P3K1-11** part4-3, A36 Delivers, the stage state (item 3). Old: «The stage's state is not touched (`product` stays `exited`, `reds` stays as it is)» New: «The stage's state is not touched (`reds` stays as it is)»

**P3K1-12** part4-3, A36 Delivers, last clause (item 3). Old: «met -> the route goes on; then `plan` launches and reads its rows (`findings`, `questions`).» New: «met -> the route goes on: the `reds` exit rules run (the stage-5 line below).»

**P3K1-13** part4-3, A36 edges, the product edge (item 3; A26 moves it). Old: «`product` exited with "no environment" (G2.1) -> explore still launched (it reads code and documents; a look needing the stand -> `outcome: not_done`, reason "stand unavailable" with attempt); » New: «»

**P3K1-14** part4-3, A36 keys K1, K2 (item 3; A26: K1, K2 moved, K28 holds). Old: «- keys: K1 after `product` exits, exactly one explore launch with its caps, tools and env, then `plan`; K2 explore cut at its time cap (600 s by default) -> no relaunch, `plan` launches, the facts item» New: «- keys: K1 no explore launch after `product` (A26 K28); K2 explore cut at its time cap (600 s by default) -> no relaunch, the `reds` exit rules run, the facts item»

**P3K1-15** part3, C3-2 edges, the `grouped: no` example (item 3 restatement). Old: «a `grouped: no` stage prints no list (`--group explore` at `product`)» New: «a `grouped: no` stage prints no list (`--group explore` at `reds`, A26)»

**P3K1-16** part3b, C4-14 refusal doors, R8 (item 4; frame 2g, C4-15). Old: «R8 -> "fix or remove `<work_root>/knowledge.yaml` (C3-6), then install again"» New: «R8 -> "fix or remove `.light-factory/knowledge.yaml` (C3-6), then install again" (the marker's file, read before `work_root`: frame 2g, C4-15)»

**P3K1-17** part3, C3-3 table, a pointer row for the five gate rows (item 5 (a)). Old: «| G3.C, G4.C, G6.C | critic (state `in_critic`) |» New: «| G3.5, G4.6, G5.4, G6.4, D4 | in each card's gate row (frame 3 new rows): G3.5 A8, G4.6 A7, G5.4 A16, G6.4 A3, D4 A6 | in the same card |
| G3.C, G4.C, G6.C | critic (state `in_critic`) |»

**P3K1-18** part3, C3-1 Delivers, the `no_bugs` row (item 5 (b); F4: words from C4-3's edge "`bug_or_not` with no bug drafts"). Old: «`empty-outcomes.yaml` row `kind: no_cases`, section `cases`,» New: «`empty-outcomes.yaml` row `kind: no_bugs`, section `bugs`, words "no bug drafts" (the row C4-3 closes G5.P by); row `kind: no_cases`, section `cases`,»

**P3K1-19** part4, A5 project differs (item 6; D-57HOU R3 3). Old: «waivable by her standing word (S1)» New: «waivable only by her explicit answer (`stops_waived`, C3-6; never free words, D-57HOU; S1)»

**P3K1-20** part4-2, A10 Delivers, `stops_waived` (item 6). Old: «`stops_waived` (a stop is waived only by her answer, C4-3)» New: «`stops_waived` (a stop is waived only by her explicit answer, never free words: C4-3, D-57HOU)»

**P3K1-21** part3, C3-6 Delivers, stops she does not want to see (item 6 sibling). Old: «stops the person does not want to see: waived by the person's standing word, never G6.P (D-38).» New: «stops the person does not want to see: waived only by the person's explicit answer, never free words (D-57HOU), never G6.P (D-38).»

**P3K1-22** part3b, C4-1 `at_stop`, Waiver (item 6 sibling). Old: «Waiver (her word alone waives a stop, only an `answer:<qid>` source counting;» New: «Waiver (her word alone waives a stop, only an `answer:<qid>` source counting, an explicit answer, never free words (D-57HOU);»

**P3K1-23** part3b, C4-3 project differs, stops (item 6 sibling). Old: «stops -> waived by the person's word (decision 1), never G6.P or a `critical` question» New: «stops -> waived only by the person's explicit answer (decision 1; never free words, D-57HOU), never G6.P or a `critical` question»

**P3K1-24** part3b, C4-12 edges, a found README (item 6 sibling). Old: «(A10; a stop is waived only by her answer; the `stand` account is hers alone)» New: «(A10; a stop is waived only by her explicit answer, never free words, D-57HOU; the `stand` account is hers alone)»

**P3K1-25** part2, section 1 Common, money (item 8; B4, D-59HOU, W-432JGZ). Old: «no money figure in any file (F7);» New: «no money figure in a factory file (F7); forge measurement files carry price per B4 (D-59HOU; spend is a metric there, W-432JGZ);»

**P3K1-26** part2, C0-4 run row (item 8; B4's C0-4 line, F3: the drop kept with its allow-list). Old: «`tokens` (in, out, cache read, cache write), `human_count`, `passes`, `status` (`measured | unmeasured: <why>`). Keys matching `cost|usd|price` are dropped before any repo write;» New: «`tokens` per model (`<model>: {in, out, cache_read, cache_write}`), `human_count`, `passes`, `status` (`measured | unmeasured: <why>`); the harness-reported cost is kept as `harness_cost` (with its currency; a check field, never the price); the run row gains `price` (or `from`/`to` on disagreement), `currency`, `rate_rows` (model -> `tariff_date` of the row used), `agree` (`yes | no | one source | not comparable: <why>`) from `price.compute` (B4); every other key matching `cost|usd|price` is dropped before any repo write, at any depth (one allow-list of those top-level fields; a key wrongly kept is worse than one wrongly dropped);»

**P3K1-27** part2, C0-4 keys K2 (item 8; B4, F3). Old: «K2 no money key in a run row or collected file;» New: «K2 every run row carries price with tariff date, or `price: unmeasured: <why>`; `harness_cost` beside it or `harness_cost: unmeasured: <why>`; no other key matching `cost|usd|price` at any depth;»

**P3K1-28** part3, section 4 gap notes, the F7 rate line (item 8; B4's part3 gap line). Old: «reading in C4-6 -- `--rates` at display, outside the repo.» New: «forge rates live in `measure/rates.yaml` (B4); the factory's `--rates` stays display-only (C4-6).»

**P3K1-29** part3, section 1 Common, money (item 8; B4). Old: «No money figure or rate value anywhere (F7).» New: «No money figure or rate value in a factory file or a project (F7); forge `measure/` per B4.»

**P3K1-30** part2, C0-4 test row (item 8; B4, F3). Old: «money keys dropped | F7;» New: «price from tokens x rate row per model; harness figure kept and compared; range on disagreement; no rate -> unmeasured; a money key outside the allow-list dropped at any depth | B4, F7;»

**P3K1-31** part2, C0-5 Delivers (item 8; B4). Old: «money keys stripped; raw logs in `copies_root`.» New: «price per run (B4); raw logs in `copies_root`.»

**P3K1-32** part2, C0-5 keys K3 (item 8; B4). Old: «K3 money grep (the dollar sign, `usd`, `руб`, `cost`; -i) over the run folder: 0 hits;» New: «K3 every run row has price with tariff date or `unmeasured: <why>`; prices in `result.md` cite `price.py` output;»

**P3K1-33** frame, 2f, the dashboard's money (item 8; B4). Old: «time per story and stage; money F7.» New: «time per story and stage; money: factory at display (F7); forge price by `measure/tools/price.py` (B4).»

**P3K1-34** frame, section 1 principle trace, P18 (item 8; B4's P18 line; F6: its "the price is one" and range clauses restored; dropped only its line references and its "B3 record" citation, which `refs.py` refuses). Old: «- P18: tokens and time in files, money at display (F7); two-source equality phase 8 -> money in a file.» New: «- P18: the price is one and equals the sum over agents; two independent sources must agree -- the forge: tokens x dated rate row vs the harness's own cost figure (B4); the factory: two-source equality at display, phase 8; while they disagree the price is printed as a range `from .. to ..` with a finding. The factory's files in a project carry tokens and time, money only at display (F7); forge measurement files under `measure/` carry price with its tariff date, tokens and time beside it (B4; a tariff row is no task's price, D-59HOU; spend is a metric there, W-432JGZ) -> money in a factory file; a forge price with no tariff date or no tokens beside it; one figure shown as exact while the sources disagree.»

**P3K1-35** part3b, C4-13 Delivers, the `run_stage.py` clause (item 1; F1 (a): C4-13 points at the question). Old: «a launch error -> `probe --stale`; comparison|night -> `no_move` `cause: host_launch`; never another launch.» New: «a launch error -> `probe --stale`, `stopped` and one `dead_end` question carrying the error and the door (C4-1 edges); comparison|night -> `no_move` `cause: host_launch`, stopped and named; code never launches again by itself, her `retry` being the one relaunch.»

**P3K1-36** part3b, C4-1 edges, the host launch error, live (item 1; F1 (a); D-54HOU (2)). Old: «then C4-13's rule: the story `stopped`, computed from `probe_state`'s `launch` verdict, door» New: «then C4-13's rule: the story `stopped`, computed from `probe_state`'s `launch` verdict, with one `dead_end` question (THE DEAD END; D-54HOU (2)) whose text carries the error and the door»

**P3K1-37** part3b, C4-1 edges, the host launch error, the relaunch and HP-1c (item 1; F1 (a); K2 review finding 7, the words of P3K2-22). Old: «(unscored by C0-4 once HP-1c lands); never another launch (C4-13);» New: «(unscored by C0-4, HP-1c); code never launches again by itself (C4-13): in live her `retry` answer is the one relaunch, after the profile step;»

**P3K1-38** part3b, C4-13 keys K5, the live launch error (item 1; F1 (a)). Old: «the story `stopped` with its door, no other launch, the next `start` agent-led» New: «the story `stopped` with one `dead_end` question carrying the error and its door (C4-1 edges), no launch by code, the next `start` agent-led»

**P3K1-39** frame, 2a state table, the `refused` row (item 2; Q1 (a)). Old: «after `refusal_relaunch_max` (2, a loop threshold) relaunches of the same set» New: «after `refusal_relaunch_max` (2, a loop threshold) relaunches of the same set at an exit (an `after_critic` debt's relaunches count in F8 `fix_rounds_max` instead: one counter for everything after the critic, C4-1 `open`)»

**P3K1-40** part3b, C4-1 relaunch block, the round line (item 2; Q1 (a)). Old: «round (for a refusal: `relaunch <n> of <refusal_relaunch_max>`;» New: «round (for a refusal at an exit: `relaunch <n> of <refusal_relaunch_max>`; for an `after_critic` refusal: `round <n> of <fix_rounds_max>`, F8, `open`;»

**P3K1-41** part3b, C4-2 edges, the critic launch (Q2 (a); C4-2 starts it by "fresh launch via `host_adapter`", Delivers). Old: «critic launch fails -> `no_move`;» New: «critic launch fails (its fresh launch via `host_adapter`, Delivers) -> C4-1 edges' host launch error, the same road and door (C4-13);»

**P3K1-42** part4-3, A36 Delivers, the goal row (F2 (i); the stage-5 line: the reds performer writes the goal). Old: «It writes first a one-line goal (`findings` row `kind: beyond`, `about: plan:exploration`), then each look as `findings`» New: «Under the reds performer's goal row it writes each look as `findings`»

**P3K1-43** part4-3, A36 test row (F2 (ii)). Old: «cut -> plan goes on» New: «cut -> the `reds` exit goes on»

**P3K1-44** part4-3, A36 free agent (F2 (iii)). Old: «and `plan` reads them» New: «and the facts item lists them (C3-5)»

**P3K1-45** part4-3, A36 stage-5 line (F2 (iv); A26 K28). Old: «the same launch kind runs a second time at `reds`» New: «the same launch kind runs at `reds` (its only run: A26 K28)»

**P3K1-46** part3, C3-5 project differs (F5; item 6 sibling). Old: «a stop waived by the person's word (`stops_waived`)» New: «a stop waived by the person's explicit answer (`stops_waived`)»

**P3K1-47** part3b, C4-1 relaunch block (R1 (i), the critic's Old/New verbatim; Q1). Old: «the `refusal_relaunch_max`-th relaunch for the same debts carries one more line» New: «the last relaunch its counter allows for the same debts (`refusal_relaunch_max`-th at an exit, `fix_rounds_max`-th after the critic, F8) carries one more line»

**P3K1-48** part3b, C4-1 K3 (R1 (ii), the critic's Old/New verbatim; Q1). Old: «and `relaunch <n> of <refusal_relaunch_max>`; a shortfall relaunch» New: «and its round line (`relaunch <n> of <refusal_relaunch_max>` at an exit, `round <n> of <fix_rounds_max>` after the critic); a shortfall relaunch»

**P3K1-49** (withdrawn: folded into P3K1-2's New in the closing round -- Q4, Q5 at THE DEAD END's launch-error sentence, the home of the launch stop's question)

**P3K1-50** part3b, C4-1 edges, host launch error (Q4, Q5). Old: «whose text carries the error and the door "run the profile step of START.md, then `resume --story <id>`; launch still not proven» New: «whose text carries the error and the door "run the profile step of START.md, then answer `retry`; launch still not proven»

**P3K1-51** part3b, C4-1 edges, the not-PROVED stop (Q4). Old: «at `next` and `resume` the same verdict not PROVED -> `stopped` with that door;» New: «at `next` and `resume` the same verdict not PROVED -> `stopped` and the same `dead_end` question with that door (THE DEAD END: one road for every live stop on the launch);»

**P3K1-52** part3b, C4-13 Delivers, `launch` read (Q4). Old: «at `next` and `resume` (not PROVED -> `stopped` with its door)» New: «at `next` and `resume` (not PROVED -> `stopped` and the `dead_end` question with its door, C4-1 edges)»

**P3K1-53** part3b, C4-13 K5 (Q4, Q5). Old: «the profile step re-runs `launch`: PROVED -> `resume` launches; red -> `resume` stopped,» New: «the profile step re-runs `launch`, then her `retry` answer: PROVED -> the session's `resume` launches; red -> `resume` stopped with the same `dead_end` question,»

**P3K1-54** part4, A1 invariant of the counters (Q1 class: every sentence that counts relaunches, the Architect's 14:48 word). Old: «after `refusal_relaunch_max` relaunches, the next refusal (C4-1: `no_move`)» New: «after `refusal_relaunch_max` relaunches at an exit (`fix_rounds_max` after the critic, F8), the next refusal (C4-1: `no_move`)»

**P3K1-55** part7, A27's copy of C4-1's states (R3 of re-review 2, the critic's Old/New verbatim; Q1 class, in the same round by the Architect's 14:48 word). Old: «`refused` (`refusal_relaunch_max` 2)» New: «`refused` (`refusal_relaunch_max` 2 at an exit, `fix_rounds_max` 2 after the critic, F8)»

## 3. Forks
Closed (rulings in the brief, verbatim there):
- Q1 -- (a), the Architect 09.12 14:22: drafted P3K1-5, -39, -40.
- Q2 -- (a), the Architect 09.12 14:22: drafted P3K1-41 (C4-2's start road: "fresh launch via `host_adapter`", named so).
- Q3 -- (a), the Lead: P18 unchanged; W-432JGZ (forge scope) with D-59HOU; cited in P3K1-25, -34.
- F1 fork of the review -- (a), the Architect 09.12 14:32: drafted (section 1, item 1).

Open (met while drafting F1; options, costs, a recommendation; not drafted):
- Q4. C4-1 edges and C4-13's clause: "at `next` and `resume` the same verdict not PROVED -> `stopped` with that door". After a launch error the open `dead_end` question covers it (one question per stop). Not covered: a story whose `launch` turns not PROVED with no launch error in it (harness version or profile changed while the story runs; `probe_state`). Today: `stopped`, the door printed, nothing asked. (a) leave as is: a refused `next`/`resume` printing its door to the session. Cost: none in text; a stop with no question stays (against "no stop without a question", D-57HOU R3 4). (b) the same `dead_end` question, its text `launch not proven: <why>` and the same door, unless one is open. Cost: one clause in C4-1 edges and in C4-13's clause, one test row. Recommended: (b) -- one road for every live stop on the launch, the road (a) of F1 already set.
- Q5. The door's second step. C4-13's door reads "run the profile step of START.md, then `resume --story <id>`"; the Architect's ruling: "`retry` in her answer is the one relaunch, after the profile step". Drafted as is (door verbatim, inside the question's text). (a) the door reads "run the profile step of START.md, then answer `retry`"; C4-13 K5 "PROVED -> `resume` launches; red -> `resume` stopped" -> `retry`; its test row "resume after a red re-probe" -> "retry after a red re-probe". Cost: three sentences. (b) keep `resume`: a `stopped` story's resume is the road of every stopped story, `retry` the question's option; both read `probe_state` again. Cost: none; two doors to the same relaunch named in one question. Recommended: (a) -- the ruling's words name `retry` as the one relaunch.

Small choices closed by the designer:
- P3K1-18's `words` "no bug drafts": C4-3 edges' own words ("`bug_or_not` with no bug drafts -> ... G5.P closed by `empty: no_bugs`").
- P3K1-26's allow-list is named by its rule, not by field list: the fields are those the same sentence names; `arm.py` `MONEY_KEEP` holds the same seven names (harness_cost, price, from, to, currency, rate_rows, agree).
- P3K1-40 prints F8's round as `round <n> of <fix_rounds_max>`: the counter's own row name.
- P3K1-41 points, it does not restate C4-1's road (one text, Q2's "one pointer").

## 4. For the Lead
### 4a. Shared sentences and order
- part4-3 A36: P3K1-6, -42 (Delivers, different clauses), -7, -10..-12, -13, -14, -43, -44 with -8, -9 (different clauses of their bullets), -45 (stage-5 line). No New holds a later Old.
- part3b C4-1: P3K1-2, -5, -22, -36, -37, -40 in different bullets or clauses; -36 and -37 are two clauses of the edges' first sentence, disjoint.
- part3b C4-13: P3K1-35 (Delivers clause), P3K1-38 (K5 live clause). Seam with K2: P3K2-22 rewrites K5's comparison clause ("`cause: host_launch` (unscored by C0-4 once HP-1c lands); the agent-led brief"); P3K1-38's Old is the earlier live clause of K5, disjoint bytes; P3K1-37 gives C4-1 edges the same words as P3K2-22.
- frame: P3K1-3 (2a `no_move` row), -39 (2a `refused` row), -33 (2f), -34 (section 1).
- part3: P3K1-15, -17, -18, -21, -28, -29, -46: different cards. P3K1-28 is disjoint from P3K2-11/-12.
- No amended-by line is edited; C0-4 and C0-5 already name B4 on theirs.
### 4b. Analogs and residuals (not drafted)
- Architect node (F7; D-57HOU (6); owner the Architect, forge/FACTORY.md is hers to word): "Остановку можно снять постоянным словом" -> her explicit answer (item 6); the open-clash list (items 1-8 settled by this round and K2's). "Тупик ... ошибка запуска" now agrees with item 1 (a): no change needed.
- A26's amends of A36 not folded (F8): frame 2c "X2, X4 and X6 are asked of them at no exit" -> X4 at the explore launch's own exit (A26); C3-3 CLI "`--launch explore --stage <s>`" -> `--stage reds` only (A26). A36 Delivers keeps "the `exploration` craft page" (A26 sets exploration, deep-look). All three are recorded amendments on A36's amended-by line, left for the fold.
- A36 K6 "`product` stays `exited` throughout": a product half A26 moved (review, not blocking); left for the fold with the three above.
- C0-3 Delivers "money-checked by the Lead": K2's call.
- C4-1 `no_move` journal line: "... a harness launch error or a launch not proven in `mode: comparison|night`" -- the live dead end writes its own question; whether the live launch error also writes the `no_move` journal line with `cause: host_launch` is read as before (unchanged by F1 (a)).
### 4c. Readers of the touched files
- The touched parts are read by the builders of their cards and by the critic. Grep `forge2-light-factory-spec` (-i) over READER_ROOTS less RECORDS (forge/specs, logs excluded; forge/archive counted apart): forge/FACTORY.md, forge/refs.json, forge/board/plan.json, forge/owner-words.yaml (RECORDS, listed only), README.md (outside the roots), measure/runs/20261209-spec-size-after-pass2/result.md, measure/runs/20261209-code-size/result.md (outside `measure/tools/`); forge/archive 128 files (history). Each: unchanged -- they name the files, no heading or key changes (forge/board/check_coverage.py reads `^### `; refs.py resolves keys: the Lead's run). Positive control: the same Grep found FACTORY.md.
- Readers of the restored rule (F3): measure/tools/arm.py (`drop_money`, `MONEY_KEEP`) and measure/tools/seeded.py (calls `drop_money(..., keep=MONEY_KEEP)`): unchanged -- the text now says what they do.
- No `factory/` file is touched.
### 4d. Fix round list (review t-9964JGZ, rulings of 09.12)
- F1 -> (a) drafted: P3K1-2, -3, -35..-38; P3K1-1, -4 withdrawn; no part8 A28 edit.
- F2 -> P3K1-42..-45, the review's Olds and News.
- F3 -> P3K1-26, -27, -30 as the review fixes.
- F4 -> P3K1-18 words "no bug drafts" (C4-3).
- F5 -> P3K1-46.
- F6 -> Q3 closed; W-432JGZ cited in P3K1-25, -34; P3K1-34 restores B4's two clauses.
- F7 -> 4b Architect node.
- F8 -> 4b.
- Q1 (a) -> P3K1-5, -39, -40. Q2 (a) -> P3K1-41.
- K2 review finding 7 -> P3K1-37.

## 5. Trail
- Read this round: the review whole; the brief's Rulings; K2 review findings 6-7 and its table; part3b C4-1 lines (states, relaunch block, THE DEAD END, edges), C4-13 Delivers clause, deps, K5, test, edges; part4-3 A36 whole (Delivers to third question, stage-5 line); frame 2a `refused` row and the `no_move` row's tail; archive B4's P18 line (Grep -o windows); measure/tools/arm.py `MONEY`, `MONEY_KEEP`, `drop_money`, its call; measure/tools/seeded.py's call; forge/tools/dispatch.py READER_ROOTS, RECORDS.
- Greps (content, -o windows): launch error | never another launch | host_launch over the live parts (part2 1, part3b 13 places, part4-3 3, frame 1, part8 1); `resume --story`; "launch failed"; counted in F8 | after `refusal_relaunch_max` | exit or `after_critic` | inside F8; C4-2 critic start ("fresh launch via `host_adapter`", line of Delivers); "critic launch fails"; no_bugs | kind: no_cases; `once HP-1c lands` (part3b 2: C4-1 edges, C4-13 K5).
- Uniqueness counts by Grep (count mode, live parts): P3K1-39 Old frame 1; P3K1-46 Old part3 1; P3K1-41 and P3K1-40 Olds part3b 1 each (2 lines, two patterns); P3K1-3 Old: "never another launch" frame 1 line; P3K1-37 Old: `once HP-1c lands` x2 in part3b, only one followed by "); never another launch"; P3K1-42..-45: the review's grep -c, 1 each.
- From attempt 1 (unchanged passages): the Olds the critic applied 34/34 on a scratch tree (review header).

## Revision r2 (the Lead's closing round, on the Architect's word 09.12 14:48)
- R1: P3K1-47, -48, the critic's Old/New verbatim. Class walk (every C4-1 sentence that counts relaunches, by Grep `refusal_relaunch_max` over the parts after attempt 2): C4-1 outward_unpermitted (exit refusals: stays), C4-1 Start keys (`refusal_relaunch_max` as a key: stays), part4-3 A36 and part6 A26 (explore and X4 exits: stay), frame 2a (P3K1-39: done), A1's counter invariant -> P3K1-54.
- Q4, Q5 (the Architect 14:42): P3K1-2's New (THE DEAD END, the home: options `retry` and `stop`, `resume --story` the session's move; -49 withdrawn into it), -50, -51 (C4-1 edges), -52 (C4-13 Delivers), -53 (C4-13 K5). Greps for the door over the parts: `resume --story <id>` left only in P3K1-49's session move and C4-1 Start's command list.
- R2: dropped as moot (the Architect: Q4 ruled).
- R3 (re-review 2): P3K1-55, the critic's Old/New verbatim (part7 A27's copy of the counter), added in the same round.
