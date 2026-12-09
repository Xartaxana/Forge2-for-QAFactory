# Review: clash draft K1 (t-9964JGZ, critic), 09.12.2026

reviewed: forge/specs/drafts/20261209-clash-K1-draft.md at a7f1586; brief forge/specs/20261209-clean-spec-clashes-brief.md; digests section 7 x10; W-432JGZ, D-54HOU, D-57HOU, D-59HOU (words.py show/resolve: all live).
scratch tree: the dispatch's `scratchpad/t-9964JGZ-lead-1` did not exist (ls: No such file or directory). I built my own from `git archive a7f1586` at `/tmp/claude-0/s/162320899550/scratchpad/t-9964JGZ-crit-1` and applied the draft with `apply-7/apply2.py --write`: `passages 34 applied 34 bad []`, `New not present after all: []`. K1+K2 applied together in `.../t-9964JGZ-crit-1/both`: `passages 69 applied 69 bad []`.

verdict: blocker -- 3 blocking findings (F1 item 1, F2 item 3 residuals, F3 item 8 C0-4); failure_class: recon (F1, F3), capability (F2)

P3K1-1..P3K1-4 (item 1): blocker -- the cited decision says the opposite on its face (F1); this should be a fork
P3K1-5 (item 2, settled half): fit -- frame 2a `fix_round` is "open critic findings"; an unmet after_critic rule goes the `refused` way (C4-1 `open`); the clause only points
P3K1-6..P3K1-14 (item 3, A36): fit_with_fixes -- they follow A26 K28 as the Architect read it, but four sentences of the same card keep the old timing (F2, blocking)
P3K1-15 (item 3, C3-2 example): fit -- `reds` is a `grouped: no` stage (only `tests` is grouped, C3-2)
P3K1-16 (item 4): fit -- frame 2g and C4-15 (marker fixed, read before `work_root`); `<work_root>/knowledge.yaml` 1 -> 0
P3K1-17 (item 5a): fit -- A8, A7, A16, A3, A6 each carry "gate row ...: `when: exit`"; a pointer row, no new meaning
P3K1-18 (item 5b): fit_with_fixes -- the row has no `words` (F4, does not block)
P3K1-19..P3K1-24 (item 6): fit -- slimming pass 3 rulings R3 3 (D-57HOU) word for word; one sibling left (F5, does not block)
P3K1-25, -28, -29, -31..-34 (item 8): fit -- B4's unapplied amends; agree with D-59HOU and W-432JGZ (forge scope: spend is a metric and may stand in files); citation and wording notes (F6, does not block)
P3K1-26, -27, -30 (item 8, C0-4): blocker -- they delete the money-key drop that the built C0-4 holds (F3)
forks Q1, Q2: fit -- each is stated with options, costs and a recommendation, and neither is drafted. Q3 is now settled by the Lead (W-432JGZ with D-59HOU; P18 unchanged), so mark it closed (F6)
seams with K2: fit -- 69/69 applied together; P3K1-28 (the part3 section 4 F7 line) is disjoint from P3K2-11/-12; no K1 passage touches a sentence item 7 owns
class completeness: walked for each item. 1: "launch error" across the parts, part8 A28, FACTORY.md. 3: A36 whole after the apply, plus C3-3 CLI and part5/part6. 4: `knowledge.yaml` everywhere. 5: the gate table and `empty-outcomes`. 6: "standing word", "waived by", "waivable", "explicit answer" in the parts, RULES and FACTORY.md. 8: money, price, `harness_cost`, "keys matching", "money grep" in the parts and in `measure/tools/arm.py`. Left over: F1 (part8 A28), F2 (A36 x4), F5 (C3-5), F7 (FACTORY.md, the Architect's)
one road: none found -- no language, project or harness is given a road of its own; every passage is text in a shared card
variety: unchanged -- the draft's "variety: none" holds; no axis changes
duplication and consistency: F3 (the C0-4 spec text would lose the rule that `arm.py drop_money`/`MONEY_KEEP` enforces); otherwise none found (I grepped the changed phrases in forge/, factory/, measure/ and logs/ outside specs/archive: 0 hits; positive control, the same grep without the exclusion: 3 hits)
probe: none -- docs-only spec draft gate, no new code behaviour, no runner with `--root`

## Findings

**F1 (blocks; item 1; P3K1-1..-4).** The draft says item 1 is settled by C4-13 and by slimming pass 2 rulings (b), "A launch error stays as it is: `no_move` with the error text, never another launch -- the decision changed nothing for launch errors". But the bullet just before it in the same ruling (b) (forge/archive/20261209-slimming-pass-2-rulings.md, D-54HOU's carrier) reads: "Still refused after it, or any other `no_move` (a state the data lacks, **a launch error**, a second cut ...): `run_stage.py` moves to `stopped` and puts one question of form `dead_end`". D-54HOU (2) says the same ("at any other no_move ... one question of form dead_end"). D-54HOU is dated 09.12; C4-13's live road comes from W-403JGZ and the profile draft of 08.12. So the later decision names the same subject the other way, and the Architect's own description, forge/FACTORY.md "Тупик", also counts "ошибка запуска" as a dead end with one question. Concrete case: live mode, the harness launch exits non-zero before its first event. With the passages applied, the story is `stopped` with the profile door and nothing is asked. Read D-54HOU (2) literally, and the `dead_end` question is asked. That is a behaviour fork, not a reading.
Fix: withdraw P3K1-1..-4 and add a fork for the Architect. (a) Live: C4-13's `stopped` with the profile door, no `dead_end` question (the draft's passages). (b) Live: a `no_move` whose `dead_end` question carries C4-13's door in its text, `retry` only after the profile step. Q2 folds into this fork. If (a) is taken, the same round must also change part8 A28 WHO WRITES `tried`. Old: «the `dead_end` question at a 2nd cut, a host launch error or any other `no_move`» New: «the `dead_end` question at a 2nd cut or any other `no_move` (a live host launch error stops with C4-13's door, C4-1 edges)». It must also hand FACTORY.md's "Тупик" line to the Architect (F7).

**F2 (blocks; item 3; A36 after the apply).** Four sentences of the card being rewritten still read the explore launch as running before `plan`:
- (i) Delivers: "It writes first a one-line goal (`findings` row `kind: beyond`, `about: plan:exploration`), then each look". At `reds` the launch now starts *because* the reds performer wrote the goal row (P3K1-6; the stage-5 line). A goal row written by the launch itself is a second goal row in that stage, and the stage-5 edge makes it "listed `not_done: one look per stage`". Result: every explored story's facts carry a false `not_done`. Old: «It writes first a one-line goal (`findings` row `kind: beyond`, `about: plan:exploration`), then each look as `findings`» New: «Under the reds performer's goal row it writes each look as `findings`».
- (ii) test row. Old: «cut -> plan goes on» New: «cut -> the `reds` exit goes on».
- (iii) free agent. Old: «and `plan` reads them» New: «and the facts item lists them (C3-5)».
- (iv) stage-5 line. Old: «the same launch kind runs a second time at `reds`» New: «the same launch kind runs at `reds` (its only run: A26 K28)». A26 keeps that line "whole" as a rule; the word "second" restates the launch A26 withdrew.
Not blocking: K6 "`product` stays `exited` throughout" is a product half that A26 moved.
Each Old above counts 1 in its part (grep -c).

**F3 (blocks; item 8; P3K1-26, -27, -30).** The draft copies B4's C0-4 text word for word, and that text deletes "Keys matching `cost|usd|price` are dropped before any repo write". C0-4 was built later, as "C0-4 as B4 amends it" (forge/specs/20261201-c04-collect-draft.md, t-9121; INV-3 "money keys reach a written row only through the one allow-list"). The built code keeps both rules: measure/tools/arm.py has `MONEY_KEEP = ("harness_cost", "price", "from", "to", "currency", "rate_rows", "agree")` and `drop_money`, which drops every other matching key at any depth ("a key wrongly kept is worse than one wrongly dropped"). Concrete case: a harness JSON with a top-level `total_cost_usd`. The code drops it. The applied C0-4 text and K2 no longer say so, so the spec's test row for it is gone, and a builder may drop the drop. The Architect's "one sentence" is exactly this allow-list.
Fix: P3K1-26 New: after «from `price.compute` (B4);» add «every other key matching `cost|usd|price` is dropped before any repo write, at any depth (one allow-list of those top-level fields; a key wrongly kept is worse than one wrongly dropped);». P3K1-27 New: add «no other key matching `cost|usd|price` at any depth;». P3K1-30 New: add «a money key outside the allow-list dropped at any depth;».

**F4 (does not block; item 5b; P3K1-18).** C3-1 says `empty-outcomes.yaml` rows carry `kind`, `section`, `words`. The new `no_bugs` row has no `words`, so a builder would have to pick them. Fix: give the words from an existing text, or name them as open in section 4.

**F5 (does not block; item 6 sibling).** part3 C3-5 project differs. Old: «a stop waived by the person's word (`stops_waived`)» New: «a stop waived by the person's explicit answer (`stops_waived`)». (After the apply, "waived by the person's word" counts 3 -> 1, and this is the one left.)

**F6 (does not block; item 8).** Q3: mark it settled by the Lead (W-432JGZ, forge scope, "spend figures are a metric in forge 2 and may stand in files", with D-59HOU). P3K1-25 and P3K1-34 may cite W-432JGZ beside D-59HOU. P3K1-34 says it gives "B4's P18 line without its old line references", but it also drops B4's "the price is one and equals the sum over agents" and the range clause. Restore them, or say they were dropped.

**F7 (does not block; residual, owner: architect, D-57HOU (6)).** forge/FACTORY.md still has: "Тупик ... ошибка запуска", "Остановку можно снять постоянным словом", and the open-clash list. Section 4 should name them as an Architect node.

**F8 (does not block; analogs not folded).** A26's amends to A36, "X2, X4 and X6 ... at no exit" -> X4 at the launch's own exit, and the C3-3 CLI "`--launch explore --stage <s>`" -> "`--stage reds` only", are not folded. Yet A36 now says "the only stage it takes". Add both to 4b beside the craft page.

## Seam and class notes
- Per item: 1 -> P3K1-1..-4 (should be a fork, F1). 2 -> P3K1-5 + Q1. 3 -> P3K1-6..-15; already settled: C4-1 `open`, part5 rows, part6 (residuals F2, F8). 4 -> P3K1-16. 5 -> P3K1-17, -18. 6 -> P3K1-19..-24 (sibling F5). 8 -> P3K1-25..-34 + Q3 (F3, F6).
- Key phrases over the live parts (2026112*-spec*.md), base -> applied: `<work_root>/knowledge.yaml` 1->0; `--stage <product|reds>` 1->0; `--group explore at product` 1->0; "writes first a one-line goal" 1->1; "plan goes on" 1->1; "`plan` reads them" 1->1; "second time at `reds`" 1->1; "standing word" 4->2 (frame P13 unedited by R3 3; part3b "standing word about a point", another subject); "waived by the person's word" 3->1; "money figure in any file" 1->0; "money keys dropped|stripped" 2->0; "keys matching cost|usd|price" 2->1 (C4-7 K3, the factory side); "money grep" 3->2 (C4-9, the factory side); "host launch error ... dead_end" 1->1 (part8 A28).

## Spot-checks
- R3 3 (slimming pass 3 rulings, line "3. The person's word and gates"): it says what the draft quotes. Positive.
- B4's amends (archive part4b `### B4`): P3K1-25..-33 match its text. B4 also amends F7 status, F15, F21 and C1-6: no live F7 status line (grep F7 over the frame: only P18 and 2f). C0-3 "money-checked by the Lead" is still live (the draft's 4b, a residual).
- `measure/rates.yaml` and `measure/tools/price.py` exist (ls).
- No code or test pins a changed phrase (grep above, with its control).

## Trail
- Read: the brief; the draft whole; digests section 7 x10; words.py show D-54HOU, D-57HOU, D-59HOU, W-432JGZ, W-403JGZ (resolve: live); slimming pass 2 rulings (b) lines 15-32; slimming pass 3 rulings R3 3; archive B4; arm.py lines 8-20 and 100-112; c04 collect draft greps (INV-3, MONEY_KEEP); A36 applied whole; A26 amends lines 37-39 and K28/K33; the C3-3 table; C3-1 empty-outcomes; FACTORY.md lines 82, 111, 248-256; RULES "Measurement and money".
- Commands: `git archive a7f1586 ... | tar -x`; `apply2.py <K1> --write` -> 34/34; `apply2.py <K1> <K2>` -> 69/69; `t-9964JGZ-crit-1.count.py` (the counts above); grep -c of every proposed Old -> 1 each.

## Re-review (attempt 2, c5ad8ee; 09.12.2026)

reviewed: the draft at c5ad8ee (fix diff a7f1586..c5ad8ee); the brief's Rulings (Q1, Q2 14:22; F1 14:32). Own tree `scratchpad/t-9964JGZ-crit-2` (`git archive c5ad8ee`, apply2 `--write`): `NO OLD P3K1-1`, `NO OLD P3K1-4`, `passages 44 applied 44 bad []`. It is byte-equal to the Lead's `t-9964JGZ-lead-2` on all 2026112*-spec parts (cmp, 0 differ). K2 on top (`t-9964JGZ-crit-2b`): `passages 37 applied 37 bad []`.

verdict: blocker -- 1 blocking finding (R1, the Q1 class: two restatements of the relaunch counter left in C4-1); failure_class: capability
F1: fixed -- per the Architect's (a), not the review's options. P3K1-2, -3, -35..-38 say one thing: live is `stopped` + one `dead_end` question carrying the error and the door; code never relaunches by itself; `retry` is the one relaunch; comparison|night is `no_move` `cause: host_launch`. No A28 edit (A28 already lists "a host launch error")
F2: fixed -- P3K1-42..-45 carry the review's Olds and News byte for byte; the four old-timing phrases go 1 -> 0
F3: fixed -- P3K1-26, -27, -30 as prescribed; the text matches `arm.py` `drop_money` (any depth, `keep` top level only) and the seven `MONEY_KEEP` names
F4: fixed -- "no bug drafts" is C4-3's edge word for word (part3b, "`bug_or_not` with no bug drafts")
F5: fixed -- P3K1-46; "waived by the person's word" 2 -> 0
F6: fixed -- Q3 closed; W-432JGZ cited (words.py show: scope forge); P3K1-34 equals B4's P18 line less its "B3 record" citation, plus the D-59HOU/W-432JGZ cites
F7: fixed -- 4b names the Architect node. FACTORY.md "Тупик ... ошибка запуска" (one question) now agrees with (a)
F8: fixed -- 4b lists X4 and the C3-3 CLI beside the craft page and K6
Q1 ruling: traced -- two outcomes distinct (P3K1-5: findings -> `to_report`; data rule -> `no_move` + `dead_end`); frame 2a `refused` pointer (P3K1-39); C4-1 relaunch block (P3K1-40); `refusal_relaunch_max` stays the exit counter. Residual R1
Q2 ruling: traced -- P3K1-41 names C4-2's own start ("fresh launch via `host_adapter`", Delivers, the one line in draft section 1); one pointer, no second road
P3K1-35..-41: fit -- each settled by a ruling; each Old is unique (apply2 counts every Old, 1 required)
P3K1-42..-46: fit -- F2/F5 as prescribed
withdrawn P3K1-1, -4: fit -- under (a), the THE DEAD END cause list ("a launch error") and A36's "launch error -> `no_move` as any" are right as they stand; the frame `no_move` row gives the live question
forks Q4, Q5: fit -- stated with options, costs and a recommendation; not drafted (C4-1 edges and C4-13 K5 keep `resume --story` verbatim). One cost note: R2
seam with K2: fit -- P3K1-38 (K5 live clause) and P3K2-22 (K5 comparison clause) are disjoint; with both applied, K5 reads whole; "once HP-1c lands" 2 -> 1 (K1) -> 0 (K1+K2); P3K1-37 uses P3K2-22's words
class completeness: re-walked with key phrases (counts below): "never another launch" / "no other launch" / "stopped` with its door" across the parts; C4-13 Delivers, K5, edges, test; A36 whole; `refusal_relaunch_max` x13 and "relaunch <n> of" x2; "critic launch"; `to_report`. Left over: R1
one road: none found -- Q2 removes a second road; no language, project or harness gains one
variety: unchanged
duplication and consistency: R1 (C4-1 keeps a second reading of the relaunch counter); otherwise none found (the key phrases below, over the parts)
probe: none -- docs-only spec draft gate, no new code behaviour

### Findings
**R1 (blocks; Q1 class; part3b C4-1).** P3K1-40 splits the relaunch block's round line, but two restatements in the same card still read every refusal relaunch against the exit counter:
- (i) relaunch block, same parenthesis: "the `refusal_relaunch_max`-th relaunch for the same debts carries one more line: "this is the last relaunch..."". Concrete case: `fix_rounds_max: 3`, `refusal_relaunch_max: 2` (two data rows). Round 2 of an after_critic relaunch prints "this is the last relaunch" and then round 3 runs. With the counters swapped, the line never prints. Old: «the `refusal_relaunch_max`-th relaunch for the same debts carries one more line» New: «the last relaunch its counter allows for the same debts (`refusal_relaunch_max`-th at an exit, `fix_rounds_max`-th after the critic, F8) carries one more line»
- (ii) K3: "a refusal relaunch holds every open debt's `what` and doors ... and `relaunch <n> of <refusal_relaunch_max>`". An after_critic relaunch is a refusal relaunch (C4-1 `open`: "`refused` -> relaunch -> back to after_critic"), so a test row written from K3 asserts the line that P3K1-40 replaced. Old: «and `relaunch <n> of <refusal_relaunch_max>`; a shortfall relaunch» New: «and its round line (`relaunch <n> of <refusal_relaunch_max>` at an exit, `round <n> of <fix_rounds_max>` after the critic); a shortfall relaunch»
Each Old counts 1 over the parts in the K1+K2 tree (grep -o -F | wc -l). K2 touches neither (0 hits in the K2 draft).

**R2 (does not block; Q4's statement).** Q4 says that after a launch error "the open `dead_end` question covers it". That stops being true once she answers `retry` before the profile step: the question is closed, `resume` reads not PROVED, and the story is `stopped` with the door and nothing asked. Add that case to option (a)'s cost line. Option (b) ("unless one is open") already covers it.

### Spot-checks and key phrases (base c5ad8ee -> K1 applied, live parts)
never another launch 4->1 (part4-3: "never another launch's rows", A16, other subject); no other launch 1->0; critic launch fails -> `no_move` 1->0; stopped` with its door 2->1 (C4-13 `next`/`resume`: Q4); writes first a one-line goal, plan goes on, `plan` reads them, second time at `reds` 1->0 each; then `plan` 3->1 (part6, A26 itself); waived by the person's word 2->0; money keys dropped|stripped 1->0 each; `<work_root>/knowledge.yaml` 1->0; old `to_report` clause 1->0; relaunch <n> of <refusal_relaunch_max> 2->2 (R1). Positive control: each base count >= 1 comes from the same script on c5ad8ee.
- THE DEAD END options include `retry` (part3b), so "her `retry` being the one relaunch" names an existing option.
- C4-2 Delivers: "fresh launch via `host_adapter` with the launch env marking a critic launch (N6)"; C4-1 Delivers names `launch_line` for "every launch it starts". The designer's line is accurate.

### Trail
- Read: the brief's Rulings; the draft whole; the fix diff (stat, sections); THE DEAD END, C4-1 edges, relaunch block, K2/K3 and `open` (grep -o windows); C4-13 lines 230-256 (filtered); A36 lines 4-14 (filtered); frame 2a `no_move`/`refused`; C3-1 empty-outcomes row; C3-3 pointer row; arm.py `drop_money`; B4 P18 (archive part4b); words.py show W-432JGZ; FACTORY.md "ошибка запуска"; K2 draft P3K2-22.
- Commands: `git archive c5ad8ee forge measure factory | tar -x`; `apply2.py <K1> --write` -> 44/44; cmp vs lead-2 -> 0 differ; `apply2.py <K2> --write` on a copy -> 37/37; `scratchpad/t-9964JGZ-crit-2.count.py` (the counts above); grep -c of R1's Olds -> 1 each. `refs.py check`: the Lead's run (green), not re-run.
