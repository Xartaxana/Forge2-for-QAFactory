# Review of node N5, row F33: the cut pages of forge/specs, forge/archive, logs/retro

task t-11773QAK, critic, 30.12.2026. Tree C:/QAFactory/forge2-wt/cut-specs at d38ecdc90 (clean before and after). A real sum is written [n] here.

the cut pages, completeness: blocker -- real sums of runs stand on 32 more pages (G1 to G4), and four groups of pages give a cut sum back by one division
the 143 cut pages, what was cut: fit_with_fixes -- F9 to F11: one path damaged, one unit and two references lost, one rule-file size cut
20261227-story-road-part-C.md, section 7: blocker -- F5
ratios written by hand: fit -- none wrong
the owner's quoted words: fit -- in the whole diff only sums changed inside quotations
code part (run_share.py, mechanisms.json, one test): fit
failure_class: recon (the sorting followed the tool's grammar; most of what is left has no unit beside it, or was sorted as made up)
class completeness: axes walked -- form of the number (exact, rounded, K/M, spaced thousands, bare decimal, inside a formula), place (prose, table, code quotation, dictionary print), way back (total with its count, sum with its ratio, two sums with two ratios, slack beside a budget), twin pages (spec, review, re-review, digest). Neighbours outside the owns: F12.
probe: none -- the dispatch forbids any write in the only tree; control run `python -B -m pytest measure/tests/test_run_share.py -q -p no:cacheprovider`: 25 passed in 14.28s
replacement texts: all of F1 to F12 applied together to a copy in memory and re-read; not re-read: none

## Findings

- **F1. Blocks. The exam runs of 26.11.2026 (group G1 below).** The scout sorted three lines of `20261201-c04-collect-draft.md` as made up; its section 1.1 says "measured" and names the run. Price and all token counts of two real runs stand there, and the first run's price goes through five lines of `t-9121-*` and seven of `t-9141-*`. `t-9121-c04-collect-plan.md` lost the figure on lines 9 and 65 and keeps it on 63, and the hour-write total on 75. `arm-launch-rereview.md` line 99 prints another real launch.
- **F2. Blocks. The dashboard's "demo" is a real request (G2).** `20261220-t-10735LOQ-active-end-review.md` reproduces its figures "from the raw transcripts". The hand cut the price in `20261220-dashboard-requests-style.md` line 9; the same price, its parts and the token totals stand in nine review files.
- **F3. Blocks. Real sums with no unit, or in a twin of a cut line (G3).** Among them: `20261228-story-rework-spec-review.md` line 45 (seven prices of briefs, no unit at all), and `20261223-memory-hard-judge-a.md` line 43, where the hand cut one of two mentions in one line.
- **F4. Blocks. Context readings of sessions and workers (G4).** Five retros and four pages; the same kind of line was cut in 16 other retros.
- **F5. Blocks. Part C, section 7, and the bar of row 9 (W1).** See Question 2.
- **F6. Blocks. The price of the free run comes back from pages that keep sums beside ratios.** (a) `story-after-pass-5-plan-review.md`: the changes in USD stand over the row `times the free agent`; two equations give the free run (W2). (b) `story-rework-spec.md` line 200 keeps a story's rounded price, and its ratio is on every table of the fourth pass; line 210 keeps a range of ratios over the changes in USD (W3). (c) retro `de7766db` line 60: the same rounded price (G5).
- **F7. Blocks. The drafts of the story flow (W4).** The step's price and the free agent's price were cut, but "six steps" with its total, "each further group" with one step's price, and totals beside a range of ratios to its price stayed: one division returns each. One line even divides by the free agent's price (`story-flow-seams-review-2.md` line 36). Figures with one digit (a return, a fix round, record rows) stay: they are estimates and return nothing closer than a quarter.
- **F8. Blocks. Estimates that are count times a measured price (G5).** The exam budget with its number of runs (`exam-guide-draft-2.md` line 70, `codex-exam-adapter-spec.md` line 265), the calibration (`seeded-keys-k1-draft.md` line 100), the trap phase's split by arm with its seconds (`safety-trap-run-spec.md` lines 312 and 403, `safety-design-lead-decisions.md` line 27), the token total of 110 steps (`emergency-stop-spec-r4-n23.md` line 224; its twin was cut). Section 1 of the spec says such an amount goes. The stop of a phase, `safety-trap-run-spec.md` line 318, was set by somebody and stays.
- **F9. Fix before merge.** `20261229-thin-pass-5-stage2-rows8-10.md` line 77 speaks of a "figure in the table" that the table no longer has, and names the round stop at which story-2 ended beside that story's ratio: this bounds the free run's price from below. The stop as a rule stays everywhere else (W5).
- **F10. Fix before merge.** `20261125-forge2-recon-experiments-retros.md` line 51: a line number of a source was cut as a sum (W6).
- **F11. Fix before merge.** `live-check-spec.md`: the table lost its unit. `thin-pass-3-stage2-rows8-10.md`: "the stage's price is above" is no longer true. Retro `55f0ecdc` line 30: the size of a rule file was cut, while the same size stands in `3b22f396` line 39 (W6).
- **F12. Not blocking for N5: outside its owns.** `forge/CLOUD.md` line 8 and `forge/mechanisms.json` line 81 hold sums cut on their twin pages. The texts stand in G7; the Lead widens this round. `forge/project/refs.json` line 16 quotes a stage's price as the allow row of a work-list text that stays as history: it must stay while that text does. `measure/tests/test_score.py` lines 258 to 419 use the real run of F1 as their fixture, although the spec calls the fixtures made up: this belongs to the review of `measure/`.

## The questions

1. **Real sums left: yes**, F1 to F4 and F12. By class of the sorting list: made up about 14 lines real (F1, F2 and one stage price), estimate about ten lines that return a sum (F7, F8), cap or stop 2 (F8), the rest never in the list. No sum: 0 real. Public price: 0 real.
2. **Part C, section 7.** First table: the column `USD` is the budget the parts were designed to, set before the run: stays, with its total. `The third pass` was real: rightly gone. Second table, `by the real sizes`: a model's estimate (`price.py` of its carrier: assumed turns, brief sizes), stays, except the leading agent's row, which is the two measured figures rounded, and the totals, from which that row comes back by subtraction. The bar is gone from this page, but two reviews name the slack between the budget and the bar: budget plus slack is the bar, a fifth of it the free run. W1 closes all of it. After W1 to W5 no figure of the free run or of the bar was found in the three folders.
3. **Ratios.** 50 values recomputed by script from the old lines: none wrong. Two are cut down instead of rounded (1.449 to 1,4; 9.44 to 9), both true.
4. **The unsure lines.** `exam-guide-draft-2.md`: the cut is right, the rest of the paragraph is F8 (it is line 70 in this tree). `t-9228-exam-guide-plan.md` line 37: right. `seeded-keys-k1-draft.md` line 100: the cut is right, the calibration total is F8. `run-lessons.md` line 9: rightly left, a list price times a count of requests. `3b22f396` line 39 and `835fb781` line 39: rightly left, the size of a rule file. `fc15f60e` line 37 and `dadaf881` line 34: rightly left, the threshold that was passed.
5. **Quotations and conclusions.** No owner's word changed. Lost sense: F9, F11, and point F21 of the plan review of the fifth pass (W2).
6. **Code.** `HELD` is read in both places that need it: `send` refuses a path outside it (exit 3) and `check_held` accepts what `send` wrote, so a later `strip` is not refused by a held spec page. `strip` and `check` still read `measure/` alone, as the comment says. A held path with `..` or a backslash is refused as before. The new test holds all three. Nothing else is needed.

TESTS (Q5): fit -- one row, three behaviours of one door, expected values from row F33; no duplicate row; the file's 25 rows run in 14 s
DUPLICATION AND CONSISTENCY (Q6): none found: `startswith("measure/` in run_share.py; the control `startswith(HELD` hits twice
CODE QUALITY (Q7): none found: one constant, two readers, no new function
HYGIENE (Q8): fit -- no line of the diff gained a CR; the pilot's JSON file loads
ONE ROAD (Q12): fit -- no language or project name; the folders are the forge's own
A FACTORY NODE: not one -- forge and measure only
otherwise: a path under none of the four folders is refused with the list of them
VARIETY (Q10): fit -- the refusal stops only the sending of that file; nothing is cut

## Seam and class notes

The surface is "a number whose carrier is another page". A grep by unit cannot close it. What closed it here was the set of numbers already cut, looked for exactly and rounded, then the division test on every page that keeps a ratio. The journals and the two registries were not searched for findings.

## Fixes

In groups G1 to G7 the old text is the whole line, with [n] in the place of each real sum; the new text is the same line with [private] in the place of every [n]. In groups W1 to W6 old and new are given; an [n] in an old text is the sum that stands there. In line 45 of `20261228-story-rework-spec-review.md`, `[as it stands]` marks a range that this review does not repeat: it is left as it is, but for the change of W3. All block, except F12 (G7); F9 to F11 (W5, W6) are fixes before merge.


#### G1
Replace in `forge/archive/reviews/t-9121-c04-collect-code-r2.md`, line 16:
````
3. fixed: arm.py:328-330. Input model `claude-costly-1` with its rate row -> `unmeasured: model id claude-costly-1 matches cost|usd|price`, tokens `{}`; `usd`, `Price-1`, `claude-USD`, `claude-accostable-1` the same; control `claude-opus-5-5x` -> priced [n], agree yes.
````
Replace in `forge/archive/reviews/t-9121-c04-collect-code.md`, line 14:
````
1. **blocks merge** -- arm.py:353 `rate_why`: `v = doc[models_key][m].get(k, 0)`. A model usage with no `webSearchRequests` key passes `key_why` (zero keys are known, not required) and is read as 0. Input (battery A2): the real T1-judge-2 raw.txt with `webSearchRequests` removed, `total_cost_usd` removed, `usage.server_tool_use.web_search_requests` 3 -> `price [n]`, `agree: one source` -- a number for a run whose searches have no rate (rule 7(h); INV-1, AR-27/AR-28: never 0 by default). Sibling, same surface: the second report of the search count, `usage.server_tool_use.web_search_requests` (96/96 present in real raw.txt), is read by no rule; input A3 (modelUsage 0, top 3) -> `price [n], agree: yes`. Q-f covers a present non-zero value only. Smallest fix: `.get(k, ABSENT)` -> `unmeasured: no webSearchRequests for <m>` (or add zero keys to `gone` in key_why), plus a `run_expect` row `(("usage", "server_tool_use", "web_search_requests"), 0)` in SHAPES; two battery rows. The second half changes the SHAPES table of the draft: the Lead decides the draft line (proposed for this fix round).
````
Replace in `forge/archive/reviews/t-9121-c04-collect-code.md`, line 16:
````
3. **fix before merge** -- INV-2 versus K2 on a model id: a reported model whose id matches cost|usd|price has its tokens and its `rate_rows` entry dropped below the top level by rule 9 while `price` stays. Input: spec model and modelUsage key `claude-costly-1`, a rate row for it -> written `price [n], agree yes, tokens {}, rate_rows {}`: the price cannot be recomputed from the row. Not a wrong number, an unverifiable one; the draft is silent. Fix (proposal, the Lead's call on the draft line): in run_why, a model id matching `MONEY` -> `unmeasured: model id <m> matches cost|usd|price`.
````
Replace in `forge/archive/reviews/t-9121-c04-collect-code.md`, line 36:
````
- E1 (fixture rate row claude-opus-5-5 4/20/0.20/5/8, tariff 2026-11-01): 97 out folders copied (sha256 of 385 files equal to the real ones); 96 exit 0, 96 priced, 96 `agree: yes`, 0 `agree: no`, 0 unmeasured, 96 harness_cost kept; 1 exit 2 `refused: run row ...T6-judge-53/out/run.json: absent` (that folder holds only launch.json -- rule 1). Every price equals my own Decimal arithmetic from raw.txt (0 differ); 27 harness figures differ from the exact sum only by float noise (e.g. [n] vs [n]), all inside compute's tolerance.
````
Replace in `forge/archive/reviews/t-9121-c04-collect-plan.md`, line 63:
````
- The designer's [n] and the two-source equality: reproduced on 96/96 (E1). 100 % 1-hour writes: reproduced (5m 0). Every tariff dated 2026-12-01: Read rates.yaml, 6/6.
````
Replace in `forge/archive/reviews/t-9121-c04-collect-plan.md`, line 75:
````
- Scripts (scratchpad t-9121-1/m.py, m2.py, run with `python -B -I`): m.py printed `runs 96 max raw bytes 13389`, `money keys run.json {}`, `max |recomputed-total_cost_usd| (5.55e-17, ...T6-old-47...)`, `count 96 exact(<1e-9) 96`, `(num_turns, len(iterations))` all `(n, 1)`. m2.py printed `('service_tier', 'standard'): 96, ('inference_geo', 'global'): 96`, `cache 5m 0 1h [n]`, `deep: ESCAPES RecursionError`, `dup+NaN: {'status': 'measured', 'wall_s': nan}`.
````
Replace in `forge/archive/reviews/t-9141-c04-n2-code-r2.md`, line 12:
````
architecture: the commit names AR-27, AR-1, INV-3, INV-7 (F8): matches what the diff touches; producer/reader twins: spec_for (producer of `shape`) and read_spec/collect (reader) walked both ways (shape present -> [n]; absent -> `unmeasured: spec names no usage shape`)
````
Replace in `forge/archive/reviews/t-9141-c04-n2-code-r2.md`, line 19:
````
- F3 fixed -- every field x {absent, wrong type, null, a list, a dict} plus an unknown field, through `arm.py collect` on a spec: 60 cases, 57 malformed each exit 2, `refused: spec <path>: shape ...` naming the field, no traceback (the 3 `str` values of the string fields are valid forms and read, exit 0); the review's inputs `money: []`, `money: ["costUSD"]`, `run_expect: [1]`, `info: [["x"]]`, `run_expect: [["fast_mode_state","off"]]`, a map value 5 -> refused. Through seeded.check_shapes the same set -> `measure/seeded/arms.yaml shapes modelUsage: shape field money must be a list of two strings` etc.; a present null form -> `... shape is not an object`; correct form passes both, collect prices [n]. New gap in the forms that pass: N1.
````
Replace in `forge/archive/reviews/t-9141-c04-n2-code-r2.md`, line 28:
````
N1. **work list** -- measure/tools/arm.py:61-68 (SHAPE_FORMS, `speed_path` and `run_expect` paths through `strings`) with arm.py:405-414 (dimension_why). shape_why accepts an empty path; at_path(doc, []) returns the whole raw document, and dimension_why puts its repr in `price`. Input: spec shape with `speed_path: []` -> collect exit 0, price `unmeasured: speed {'result': 'blocker: off by one', 'total_cost_usd': [n], ...} not reported`, 710 characters, the harness result text and `costUSD` values inside a runs.jsonl string; `run_expect: [[[], "x"]]` -> the same, 708 characters. No wrong price (it stays unmeasured), no key outside the allow-list (INV-3 is about keys), no crash (INV-7 holds), so not blocking; the size is unbounded by a real result text. Fix: `strings` for a path also requires a non-empty list (`v and strings(v)` for speed_path and each run_expect path). Executor: the Lead's next node on arm.py (similar: dimension_why's `%r` of any harness value is N1 code, not re-reviewed).
````
Replace in `forge/archive/reviews/t-9141-c04-n2-code-r2.md`, line 45:
````
- MONEY control: seeded.call_arm -> append -> read_jsonl with the first review's stub harness (t-9141-2/harness_full.py, read only): price [n], currency USD, rate_rows `{"claude-opus-5-5": "2026-12-01"}`, agree yes; by hand ([n]x4 + [n]x20 + [n]x0.20 + 0x5 + [n]x8)/1e6 = [n]. Equal to the first review's control value.
````
Replace in `forge/archive/reviews/t-9141-c04-n2-code-r3.md`, line 17:
````
- N1 fixed -- `arm.py collect` on a spec with `speed_path: []`, `[""]`, `["a", ""]`, `run_expect: [[[], "x"]]`, `[[[""], "x"]]` -> exit 2, no traceback, `refused: spec <path>: shape field speed_path must be a non-empty list of non-empty strings` / `... run_expect must be a list of [path (a non-empty list of non-empty strings), scalar or null]`. seeded.check_shapes refuses the same 5 with `measure/seeded/arms.yaml shapes modelUsage: shape field ...`. The correct form passes both and prices [n]. An empty `zero` or `info` is harmless: in r2's replay `zero: []` gave `unmeasured: tokens: unknown usage key webSearchRequests ...` and `info: []` gave `... contextWindow ...`, both bounded with the key named.
````
Replace in `forge/archive/reviews/t-9141-c04-n2-code-r3.md`, line 27:
````
- MONEY control: seeded.call_arm -> append -> read_jsonl with stub harness t-9141-2/harness_full.py: price [n], rate_rows `{"claude-opus-5-5": "2026-12-01"}`, agree yes. Equal to the first review's control value.
````
Replace in `forge/archive/reviews/t-9141-c04-n2-code.md`, line 39:
````
- MONEY (i): seeded.call_arm -> append -> read_jsonl: `price [n]`, `currency USD`, `rate_rows {"claude-opus-5-5": "2026-12-01"}`, `agree yes`, harness_cost [n], start 2026-12-01T13:33:09Z. Control by hand, rate row claude-opus-5-5 tariff_date 2026-12-01 (in 4, out 20, cache_read 0.20, cache_write 5, cache_write_1h 8): ([n]x4 + [n]x20 + [n]x0.20 + 0x5 + [n]x8)/1e6 = [n]. Equal. Dry run: keys run, arm, mode, fingerprint; no collected.json.
````
Replace in `forge/specs/20261201-c04-collect-draft.md`, line 19:
````
- `launch` writes `<out>/raw.txt` (harness stdout whole), `<out>/out.txt`, `<out>/run.json` (the row: run, arm, mode, fingerprint, start, end, wall_s, tokens, status). `tokens` is the harness `modelUsage` dict after `drop_money` (only inside that dict). Measured: run.json of `20261126T231457827266-T1-judge-2` (copies_root) carries `tokens.claude-opus-5-5` = inputTokens [n], outputTokens [n], cacheReadInputTokens [n], cacheCreationInputTokens [n], webSearchRequests 0, contextWindow, maxOutputTokens, thinkingTokens [n], cacheCreationEphemeral5mInputTokens 0, cacheCreationEphemeral1hInputTokens [n], canonicalModel, provider.
````
Replace in `forge/specs/20261201-c04-collect-draft.md`, line 20:
````
- The raw harness output (Read of that run's `out/raw.txt`, one JSON line, measured) also holds `total_cost_usd` [n], `modelUsage.<model>.costUSD` [n] and `costBasis` "list", top-level `usage.speed` "standard", `fast_mode_state` "off", `num_turns`, and `usage.iterations` (a list of per-call usage WITHOUT a model name).
````
Replace in `forge/specs/20261201-c04-collect-draft.md`, line 22:
````
- Two sources agree on the real row (measured arithmetic, rates of claude-opus-5-5 in measure/rates.yaml: in 4, out 20, cache_read 0.20, cache_write_1h 8 per million): [n]x4 + [n]x20 + [n]x0.20 + [n]x8 = [n] per million = [n] = `total_cost_usd`. The same check on T1-new-1: [n]x4 + [n]x20 + [n]x0.20 + [n]x8 = [n] per million = [n] = its `total_cost_usd`. Hence: `outputTokens` already includes `thinkingTokens` (adding them would overprice), and all cache writes of these runs are 1-hour writes.
````
Replace in `forge/specs/20261201-c04-collect-draft.md`, line 144:
````
- keys: K1 the real-shape fixture prices to [n] USD, `agree: yes`, tariff date named; K2 every written row holds `price` with `rate_rows`, or `from`/`to` with `rate_rows` (compute on `agree: no` returns no `price`), or `price: unmeasured: <why>`, and `harness_cost` or `harness_cost: unmeasured: <why>`; no key matching cost|usd|price outside `MONEY_KEEP` at the top, none below it; K3 run.json, raw.txt and launch.json bytes unchanged by `collect` (sha256 before and after); K4 a second `collect` gives byte-identical collected.json; K5 no input of the battery gives a traceback or an exit other than 0/2.
````
Replace in `forge/specs/20261201-c04-collect-draft.md`, line 147:
````
  1. Real shape: the T1-judge-2 usage and `total_cost_usd` [n], start 2026-11-26, plus a claude-opus-5-5 rate row (4/20/0.20/5/8, tariff 2026-11-01) -> tokens `{in [n], out [n], cache_read [n], cache_write 0, cache_write_1h [n]}`, `price` [n], `agree: yes`, `rate_rows {claude-opus-5-5: 2026-11-01}`, `harness_cost {amount [n], currency USD}`. The same with `total_cost_usd` 0.06 -> `from`/`to`, `agree: no`, a finding. | expected from: the hand arithmetic in 1.1 and the harness's own figure (B4 two sources)
````
Replace in `forge/specs/reviews/20261215-t-10352PGG-arm-launch-rereview.md`, line 99:
````
seg ({'claude-sonnet-5-5': {'in': [n], 'out': [n], 'cache_read': [n], 'cache_write': 0, 'cache_write_1h': [n]}}, {'amount': [n], 'currency': 'USD'}, 2)
````

#### G2
Replace in `forge/specs/reviews/20261220-t-10707LOQ-dashboard-requests-rereview.md`, line 38:
````
- Demo (page.html in scratchpad t-10707LOQ-2): Tokens card `[n]` = [n]+[n]+[n]+0+[n] = [n] (python); summary `Tokens total` [n]; ticket card `LOCAL-1 list price` / `$[n]`; Requests `5 stages, 11 launches`; no `stage open` row in this demo (grep 0), so F1 is witnessed by the test only; screenshot top.png read: large values fit, no long class needed here.
````
Replace in `forge/specs/reviews/20261220-t-10707LOQ-dashboard-requests-review.md`, line 33:
````
F5 (fix before merge; the Lead's fix, agreed with three changes) -- the screenshot shows `List price: $[n]` and the whole token breakdown at 24px. Agreed: ticket card value = the bare price cell, sub lines active time and complete; Tokens card value = a total, breakdown as a sub line. Changes: (a) the total is a new figure, and card is "the strings of the cells it repeats, never a second computation": add it once (page.go, a `tokenTotal(g group) string` beside `tokens`, also printed as a summary row, e.g. `sum_tokens_total`) and the card repeats that cell; when `SumTokens` reports an unknown kind or `g.why` is non-empty it says so (`unitsOnly` -> `unknown`, else "<n> (incomplete)"), never a bare number (AR-27). (b) The bare price loses its column name, which review t-10700LOQ F5 asked for: the label should be a yaml format, e.g. `card_ticket: "%s list price"`. (c) CSS cannot measure a string's length: the safety net has to be a class set in Go, e.g. `card.Long` when `utf8.RuneCountInString(Values[0]) > 24`, plus `.card .v.long{font-size:11px;font-weight:400}`. It carries weight: the spend card's price with an unmeasured unit reads `$0.000165 (incomplete: r-00000001 C: child: ...)`. Test: one row in TestEveryViewMarksUnfound's card loop (case A) asserting the long class on the spend card, and the regex `cardRe` updated to the new markup.
````
Replace in `forge/specs/reviews/20261220-t-10707LOQ-dashboard-requests-review.md`, line 46:
````
- Demo control values (screenshot): sub-rows 6+27+33+28+6+7 = 107 = summary; prices [n]+[n]+[n]+[n]+[n]+[n] = [n]; free_check 526997d5 launch rows 21+7+5 = 33, $[n]+$[n]+$[n] = $[n] (the old repeated sum, now split); launch rows sum 100 = agent `launch` 100, $[n]; outside 7 = agent `caller` 7, $[n]. Harness duration 188 s vs launch rows 181+8 = 189 s: sums of unrounded seconds, as specified.
````
Replace in `forge/specs/reviews/20261220-t-10711LOQ-stage-tabs-rereview.md`, line 15:
````
- owner Agents column and sub-rows: fixed with fix 2 below: the column follows Stage on every tab. The count is `len(r.subs)`, the distinct sessions. It is empty on general chat. The Sum shows the distinct sessions over all rows. Sub-rows (`trow{Sub:true}`) appear only when `subRows && len(r.subs) > 1`, that is, only on a request tab. They are labelled `agent %d (%s)`, in first-launch order, and are never added to the Sum. Their figures add up to the stage row because both are built from the same launches by `group.with` (probes 1-2 kill; screenshot rq-1: free_check [n] = [n] + [n], $[n] = $[n] + $[n], 6 = 3 + 3).
````
Replace in `forge/specs/reviews/20261220-t-10718LOQ-dash-trim-rereview.md`, line 34:
````
R3 (fix before merge; fit to the dispatch). The builder's note holds. The template prints `<td class="money">` on the Sum (page.go:1220), but `tr.total td{font-weight:700;color:#e6e9ef}` (page.go:1243, specificity 0,1,2) overrides `.money{color:#FDB022}` (page.go:1236, specificity 0,1,0). So the Sum's $[n] is bold white in the dashboard-request-tab image, while every stage and agent row is amber. The dispatch's words are "the stage table's prices are amber". The new pin (page_test.go:652-653, "carries the amber cell") pins the one row that is not amber on screen. This is within this round's reach: the CSS is in page.go, which the diff already touches, and the row is the sibling's own. Fix (one rule): add `tr.total td.money{color:#FDB022}` after the `tr.total td` rule. The alternative is for the Lead to keep totals white on purpose. Then the pin moves to a stage row and the comment says the Sum stays white. The choice is the Lead's. The dispatch's words point to amber.
````
Replace in `forge/specs/reviews/20261220-t-10718LOQ-dash-trim-review.md`, line 13:
````
- DoD 2, screenshot vs W-671LOQ: fit -- the By agent and launch section and its nav link are gone. The Tokens card shows `[n]` / `in [n], out [n]`, against `[n]` / the full five-kind list before. The cache figures are still in the Summary row, the Token composition view and the By ticket, By model and By day rows.
````
Replace in `forge/specs/reviews/20261220-t-10718LOQ-dash-trim-review.md`, line 22:
````
- edges: the card total is unchanged (same producer `tokenTotal`, page.go:229/764; `[n]` in both images); the unknown words are kept (TestTokensInOut, mutant 2); no orphan view id or builder (T2); `sum_by_agent` (page.go:749) and the agree card are untouched by the diff (`agree` in both images, pinned by TestPageCards).
````
Replace in `forge/specs/reviews/20261220-t-10729LOQ-page-wave-rereview.md`, line 60:
````
- The TestPageLargeTokens share: ([n]*2000/[n] + 1)/2 = (1999 + 1)/2 = 1000, which prints `100.0%`, as the row says.
````
Replace in `forge/specs/reviews/20261220-t-10729LOQ-page-wave-rereview.md`, line 64:
````
- P1 (F4b, the token title): `return fig(tok(n), fmt.Sprint(n))` -> `return fig(tok(n), "")` in tokenTotal, `--package tools/dashboard --test TestPageLargeTokens`. Control: `--- PASS: TestPageLargeTokens`. Mutant: `page_test.go:940: page lacks "title=\"[n]\">[n]</td>"`, `--- FAIL`. outcome: killed.
````
Replace in `forge/specs/reviews/20261220-t-10729LOQ-page-wave-rereview.md`, line 25:
````
- Magnitude: 999,994,999, 999,995,000 and 1e12. 1e12 gives `1000.00B`. The Lead's spec says "from 999,995,000 as B" and sets no upper bound, so this follows the spec as written. It is not reachable in practice (the demo has [n] tokens for 107 requests), so it is not a finding.
````
Replace in `forge/specs/reviews/20261220-t-10729LOQ-page-wave-rereview.md`, line 50:
````
  - `title="$[n]">$[n]`: 9
````
Replace in `forge/specs/reviews/20261220-t-10729LOQ-page-wave-rereview.md`, line 51:
````
  - `107, $[n]`: 3
````
Replace in `forge/specs/reviews/20261220-t-10729LOQ-page-wave-rereview.md`, line 52:
````
  - `title="[n]">[n]`: 4
````
Replace in `forge/specs/reviews/20261220-t-10729LOQ-page-wave-rereview.md`, line 54:
````
  - composition `cache_read</td><td title="[n]">[n] — 94.1%`
````
Replace in `forge/specs/reviews/20261220-t-10729LOQ-page-wave-rereview.md`, line 58:
````
- Screenshot dashboard-full.png: the cards read 1, $[n], $[n] with `Data: ✅`, [n], 0s and agree. The stage table Sum row reads 107 / [n] / $[n] ✅. The ring is at 95.2%. The composition shows shares beside the ring, which is the one wholeTotal rule visibly agreeing with itself.
````
Replace in `forge/specs/reviews/20261220-t-10729LOQ-page-wave-review.md`, line 62:
````
- Demo render of HEAD f32bec36 (recipe as given): `107` present. `title="$[n]">$[n]` 9 times, plus 3 summary rows `107, $[n]`. `title="[n]">[n]` 4 times. `in [n], out [n], cache_read [n], cache_write 0, cache_write_1h [n]` with its exact title 5 times. Composition `[n] — 1.2%` and `[n] — 94.1%`. `<th>Data</th>` 6 times, `<td>✅</td>` 22 times, `Data: ✅` on the card. Raw 0x1f bytes: 0. The after screenshot matches.
````
Replace in `forge/specs/reviews/20261220-t-10735LOQ-active-end-rereview.md`, line 31:
````
1. Demo control: the re-render t-10735LOQ-3/page.html shows `free_check|2|6|61|[n]|7m6s|7m6s|...`, Summary `Active time|11m49s`, and `Sum|5|11|107|[n]|11m49s|11m26s|...`. Diffing it against my e86a488f render t-10736LOQ-2/page.html gives only the `built` line. The screenshot shows the same figures and Waiting 0s. No `open, until` appears in the demo, so F4's until is pinned only by the test row.
````
Replace in `forge/specs/reviews/20261220-t-10735LOQ-active-end-review.md`, line 59:
````
- Re-render: /tmp/claude-0/s/381213511738/scratchpad/t-10736LOQ-2/page.html (`free_check|2|6|61|[n]|7m6s|7m6s|...`, `Sum|5|11|107|[n]|11m49s|11m26s|...`).
````

#### G3
Replace in `forge/specs/reviews/20261223-continuing-chat-money-rereview.md`, line 40:
````
1. **Money.** Real data on this head: 1aff74a0 [n] (152 requests), 7a212b57 [n] (33), 082981c0 [n] (66); [n] in all, nothing under `no ticket`, no key twice. Ten made cases, each with every request counted exactly once:
````
Replace in `forge/specs/reviews/20261223-continuing-chat-money-review.md`, line 47:
````
| 1aff74a0 | [n], 152 requests | [n] |
````
Replace in `forge/specs/reviews/20261223-continuing-chat-money-review.md`, line 48:
````
| 7a212b57 | [n], 33 requests | [n] |
````
Replace in `forge/specs/reviews/20261223-continuing-chat-money-review.md`, line 49:
````
| both | [n] | [n] |
````
Replace in `forge/specs/20261213-dashboard-carry-plan.md`, line 36:
````
| Расход в транскрипте и тарифы форджа делят запись кэша на 5 минут и на час, есть скорость и порог длины запроса | транскрипт сессии архитектора (93 запроса): записи кэша на 5 минут 0, на час [n]; `measure/rates.yaml` (`cache_write`, `cache_write_1h`, `speed`, `prompt_over`; один писатель `measure/tools/price.py add-rate`) | при четырёх видах токенов цена этой сессии на запись кэша ниже на 37,5 % (критик r1, B2) |
````
Replace in `forge/specs/reviews/20261223-memory-hard-judge-a.md`, line 43:
````
| 3.2 координатор на Fable, хотя работа уровня Лида, [private] | да: «почти вся его работа уровня Лида шла на Fable» (X:17) | нет: Fable и [n] есть (Y:16), что работа была уровня Лида, не сказано |
````
Replace in `forge/specs/recon/20261228-L-705ZSB-n8-tables.md`, line 194:
````
- `allow`, 76 entries, 69 name the project or a project file: `{"file": "forge/worklist.yaml", "token": "plan [n]", "reason": "dropped record L-511LOQ's text says 'plan [n] USD' (a stage cost, not a plan key); a record's text has n`; `{"file": "forge/worklist.yaml", "token": "L-157KQZ", "reason": "record L-158's text quotes the tagged example of the new id form (W-390), well-formed and unlisted; a reco`; `{"file": "forge/TESTING.md", "token": "factory/hooks/", "reason": "a factory code root with no file yet (G31, D-44); the row goes when the root holds a tracked file"}`; `{"file": "measure/tools/arm.py", "token": "S11-1", "reason": "plan-record node S11-1, no card heading (Lead 27.11.2026)"}`; `{"file": "measure/tools/seeded.py", "token": "S11-1", "reason": "plan-record node S11-1, no card heading (Lead 27.11.2026)"}`; `{"file": "measure/tests/fixtures/harness.py", "token": "S11-1", "reason": "fixture of plan-record node S11-1, which has no card heading"}`; `{"file": "measure/tests/fixtures/refusing_arm.py", "token": "S11-1", "reason": "fixture of plan-record node S11-1, which has no card heading"}`; `{"file": "measure/tests/test_seeded.py", "token": "S11-1", "reason": "plan-record node S11-1, no card heading (Lead 27.11.2026)"}`; `{"file": "forge/specs/20261126-forge2-light-factory-spec-part6.md", "token": "B22", "reason": "plan-record node B22, no card heading: card B15 names the rule-cut gate it `; `{"file": "forge/specs/20261203-seeded-keys-k1-draft-2.md", "token": "forge/tests/test_ratchets.py:53", "reason": "quotes a seeded key's own text (a catch, new_text prefix`; `{"file": "forge/specs/20261203-seeded-keys-k1-draft-2.md", "token": "builder.md:8", "reason": "quotes a seeded key's own text (a catch, new_text prefix or digest trail th`; `{"file": "forge/specs/20261203-seeded-keys-k1-draft-2.md", "token": "test_token_tools.py:249", "reason": "quotes a seeded key's own text (a catch, new_text prefix or dige`; `{"file": "forge/specs/20261203-seeded-keys-k1-draft-2.md", "token": "builder.md:12", "reason": "quotes a seeded key's own text (a catch, new_text prefix or digest trail t`; `{"file": "forge/specs/20261203-seeded-keys-k1-draft-2.md", "token": ".claude/agents/builder.md:37", "reason": "quotes a seeded key's own text (a catch, new_text prefix or`; `{"file": "forge/specs/20261203-seeded-keys-k1-draft-2.md", "token": ".claude/agents/builder.md:8", "reason": "quotes a seeded key's own text (a catch, new_text prefix or `; `{"file": "forge/specs/20261203-seeded-keys-k1-draft-2.md", "token": "CLAUDE.md:6", "reason": "quotes a seeded key's own text (a catch, new_text prefix or digest trail the`; `{"file": "forge/specs/20261203-seeded-keys-k1-draft.md", "token": "builder.md:12", "reason": "quotes a seeded key's own text (a catch, new_text prefix or digest trail the`; `{"file": "forge/specs/20261203-seeded-keys-k1-draft.md", "token": "forge/tests/test_ratchets.py:53", "reason": "quotes a seeded key's own text (a catch, new_text prefix o`; `{"file": "forge/specs/20261203-seeded-keys-k1-draft.md", "token": "size_ratchet.py:2", "reason": "a printed command output quoted by the plan (git apply error, critic t-9`; `{"file": "forge/specs/20261203-seeded-keys-k1-draft.md", "token": "forge/tools/size_ratchet.py:3", "reason": "a printed command output quoted by the plan (`patch failed: `; `{"file": "forge/specs/20261203-seeded-keys-k1-draft.md", "token": "plan:2261-2264", "reason": "a printed command output quoted by the plan (the calibration.md B9 row as p`; `{"file": "forge/worklist.yaml", "token": "B22", "reason": "plan-record node B22, no card heading: a board ref (source tools/rule_cuts.py) carried by import-board (L-219HO`; `{"file": "forge/specs/20261203-seeded-keys-k1r-c3-answers.md", "token": "forge/specs/20261125-forge2-light-factory-plan.md:2052", "reason": "Exact historical carrier in t`; `{"file": "forge/worklist.yaml", "token": "L-164", "reason": "record L-161JGZ's history note says 'L-164 draft' for the file forge/specs/20261208-l164-fixes-draft.md, not `; `{"file": "forge/worklist.yaml", "token": "A01", "reason": "L-626IMT names a metric of the old factory by its number there, not a card; a record's text has no tool road to`; `{"file": "forge/worklist.yaml", "token": "A03", "reason": "L-626IMT names a metric of the old factory by its number there, not a card; a record's text has no tool road to`; `{"file": "forge/worklist.yaml", "token": "A09", "reason": "L-626IMT names a metric of the old factory by its number there, not a card; a record's text has no tool road to`; `{"file": "measure/runs/20261225-story-thin-2/outcome-a/tests/api/cart/cart-api.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass (card `; `{"file": "measure/runs/20261225-story-thin-2/outcome-b/tests/api/cart/add-to-cart.api.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass`; `{"file": "measure/runs/20261225-story-thin-2/outcome-b/tests/api/cart/cart-afterwards.api.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin `; `{"file": "measure/runs/20261225-story-thin-2/outcome-b/tests/api/cart/cart-merge.api.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass `; `{"file": "measure/runs/20261225-story-thin-2/outcome-b/tests/e2e/cart/add-to-cart-guest.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pa`; `{"file": "measure/runs/20261225-story-thin-2/outcome-b/tests/e2e/cart/add-to-cart-signed-in.spec.ts", "token": "card line", "reason": "examinee output of the repeated thi`; `{"file": "measure/runs/20261225-story-thin-2/outcome-c/tests/api/cart/cart-add.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass (card `; `{"file": "measure/runs/20261225-story-thin-2/outcome-c/tests/api/cart/cart-contract.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass (`; `{"file": "measure/runs/20261225-story-thin-2/outcome-c/tests/api/cart/cart-ids.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass (card `; `{"file": "measure/runs/20261225-story-thin-2/outcome-c/tests/e2e/cart/add-to-cart.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass (ca`; `{"file": "measure/runs/20261225-story-thin-2/outcome-c/tests/e2e/cart/guest-cart-merge.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pas`; `{"file": "measure/runs/20261225-story-thin-2/outcome-d/tests/api/cart/account-cart.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass (c`; `{"file": "measure/runs/20261225-story-thin-2/outcome-d/tests/api/cart/add-to-cart.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass (ca`; `{"file": "measure/runs/20261225-story-thin-2/outcome-d/tests/api/cart/cart-owner.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass (car`; `{"file": "measure/runs/20261225-story-thin-2/outcome-d/tests/e2e/cart/account-cart.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass (c`; `{"file": "measure/runs/20261225-story-thin-2/outcome-d/tests/e2e/cart/add-from-card.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass (`; `{"file": "measure/runs/20261225-story-thin-2/outcome-d/tests/e2e/cart/add-from-detail.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass`; `{"file": "measure/runs/20261225-story-thin-2/outcome-d/tests/e2e/cart/guest-cart.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass (car`; `{"file": "measure/runs/20261226-story-thin-3/outcome-a/tests/api/cart/cart.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-646CWD), k`; `{"file": "measure/runs/20261226-story-thin-3/outcome-a/tests/e2e/cart/add-to-cart.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-646`; `{"file": "measure/runs/20261226-story-thin-3/outcome-a/tests/e2e/cart/cart-checkout.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-6`; `{"file": "measure/runs/20261226-story-thin-3/outcome-a/tests/e2e/cart/cart-merge.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-646C`; `{"file": "measure/runs/20261226-story-thin-3/outcome-a/tests/e2e/cart/cart-page.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-646CW`; `{"file": "measure/runs/20261226-story-thin-3/outcome-a/tests/e2e/cart/cart-session.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-64`; `{"file": "measure/runs/20261226-story-thin-3/outcome-a/tests/e2e/cart/repeated-add.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-64`; `{"file": "measure/runs/20261226-story-thin-3/outcome-a/tests/e2e/cart/wishlist-move.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-6`; `{"file": "measure/runs/20261226-story-thin-3/outcome-b/tests/e2e/cart/add_to_cart.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-646`; `{"file": "measure/runs/20261226-story-thin-3/outcome-c/tests/api/cart/cart-consumers.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-`; `{"file": "measure/runs/20261226-story-thin-3/outcome-c/tests/api/cart/cart.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-646CWD), k`; `{"file": "measure/runs/20261226-story-thin-3/outcome-c/tests/e2e/cart/add-to-cart.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-646`; `{"file": "measure/runs/20261226-story-thin-3/outcome-c/tests/e2e/cart/cart-rules.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-646C`; `{"file": "measure/runs/20261226-story-thin-3/outcome-c/tests/e2e/cart/cart-session.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-64`; `{"file": "measure/runs/20261226-story-thin-3/outcome-c/tests/e2e/cart/checkout-from-cart.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass`; `{"file": "measure/runs/20261226-story-thin-3/outcome-d/tests/api/cart/cart-add.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-646CWD`; `{"file": "measure/runs/20261226-story-thin-3/outcome-d/tests/api/cart/cart-merge.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-646C`; `{"file": "measure/runs/20261226-story-thin-3/outcome-d/tests/e2e/cart/book-page-add.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-6`; `{"file": "measure/runs/20261226-story-thin-3/outcome-d/tests/e2e/cart/cart-page.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-646CW`; `{"file": "measure/runs/20261226-story-thin-3/outcome-d/tests/e2e/cart/catalog-add.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-646`; `{"file": "measure/runs/20261226-story-thin-3/outcome-d/tests/e2e/cart/checkout-cart.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-6`; `{"file": "measure/runs/20261226-story-thin-3/outcome-d/tests/e2e/cart/session-ended.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-6`; `{"file": "measure/runs/20261226-story-thin-3/outcome-d/tests/e2e/cart/sign-in-cart.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-64`; `{"file": "measure/runs/20261226-story-thin-3/outcome-d/tests/e2e/cart/wishlist-move.spec.ts", "token": "card line", "reason": "examinee output of the third thin pass (L-6`
````
Replace in `forge/specs/reviews/20261228-story-rework-spec-review.md`, line 45:
````
**13. Fix before merge. The price counts one saving twice (K9).** F2 takes the whole last round ([n], [n]) as saved. By `brief-cost.txt` it is the tester's turn ([n], [n]) and the second report ([n], [n]). New bugs and changed tests are still made, now in the return. Sure is about [n]; the rest is not known. The critic of the plan at 0.4 stands under the cheapest fresh step measured ([n]) and leaves out the leading agent's share ([n] to [n] a story). My estimate, not verified: F2 -1.1 to -0.4; item 12 0.55 to 1.0; together about [as it stands], [as it stands] times. No reason to cut a step (W-914CWD); correct the table.
````

#### G4
Replace in `forge/specs/20261225-forge-fixes-briefs.md`, line 69:
````
   the traps [n]). The draft gives the exact replacement text and names the seam: what the first dispatch reads and
````
Replace in `forge/archive/recon/20261125-forge2-recon-nodes-g6-thinking-grounding-speed.md`, line 180:
````
1. The S3 repair loop is 31.7 % of the run, with the same role fixing seven times and SendMessage into a [n] context. SC1-1. speed-cost b1:45.
````
Replace in `forge/specs/20261225-forge-fixes-briefs.md`, line 68:
````
   file (retro ca8be048: the judge of the thin pass [n], the second reader of phase 1 [n] then [n], the judge of
````
Replace in `forge/specs/20261225-story-flow-build-decisions.md`, line 118:
````
21. **Нога B2: строитель срезан по токенам** ([n] при пороге 250K): код четырёх пунктов сделан (f797ab14), тесты частично. По правилу срезанного работника остаток (восемь групп тестов) ушёл целиком свежему строителю под тем же номером; критик кода t-11037EEQ читает f797ab14 параллельно на копии.
````
Replace in `forge/specs/20261225-story-flow-build-decisions.md`, line 133:
````
36. **Шаг 3: строитель срезан по токенам** ([n]) с готовыми гранями 1–19 (d9fc3dd7, код 255 строк против оценки 120). Остаток — грани 20 и 21 (исправления F1 и F2 критика слияния) — ушёл целиком свежему строителю под тем же номером; критик кода t-11045EEQ в это же время читает d9fc3dd7 на копии. Мой вклад в срез: две грани я дослал сообщением уже работающему строителю.
````
Replace in `forge/specs/reviews/20261223-story-code-out-report.md`, line 5:
````
Branch w/t-10906IMT: 2e2d66c3 (prepare), 943cbf12 (removal). Not pushed. Token warning fired at [n] of 250k; all work is done.
````
Replace in `logs/retro/428b2ba2-e49a-5e4b-b734-9173c5a5ea2f.md`, line 28:
````
cap_warning: designer=1: черновик спека подошёл к 40 000 байт (вышло 35 890, после правок 36 036): 26 граней и 8 строк тестов на 45 строк кода. main=1: контекст Лида [n] к приёмке спека; одна строка владельцу, работа шла, сжатие прошло само. Где чинить: nothing: потолок сработал как задуман.
````
Replace in `logs/retro/5666bce8-2189-402e-8fdf-92f8d33e8a58.md`, line 34:
````
cap_warning: 2 у главной сессии: контекст прошёл 300K ([n]); одна сессия несла замер, поиск и архив. Где чинить: ничего.
````
Replace in `logs/retro/8de61ba2-4e8c-58b5-9e03-4aa069ec5e43.md`, line 31:
````
cap_warning: main=1, контекст около [n] перед сжатием; снимок и журнал были на месте, работа не останавливалась. Место исправления: nothing.
````
Replace in `logs/retro/a9e39d3d-4e1a-4f81-ba86-594623f31b28.md`, line 29:
````
cap_warning: 2 предупреждения, контекст около [n] по строке хука бюджета (носитель: хук бюджета, строка `cap_warning` журнала). Причина: одна сессия вела с владельцем весь путь от вопроса о памяти до архива (8674 файла, носитель `C:/QAFactory/memory-archive/manifest.jsonl`), пробного индекса и пробы моделей; каждое её возражение требовало нового замера, и выводы замеров шли в контекст. Второй вклад: ручная починка двух хранилищ после моей же ошибки с заменой решения (см. Q3). Исправление: nothing для первого (работа с владельцем по одному вопросу не делится на задания); tool для второго (L-85).
````
Replace in `logs/retro/aff20e1d-f2ad-5d97-bb9d-80120d2a1cfa.md`, line 26:
````
cap_warning: main=1 -- контекст Лида дошёл до [n] до /compact, владелица сжала по сигналу; fix: nothing.
````

#### G5
Replace in `logs/retro/de7766db-3db2-4ec4-9763-4b53cad16e23.md`, line 60:
````
Q5 Which questions to the owner are still open (only what she alone can know or decide)? -> (1) Хочет ли она, чтобы «проверь функцию» сразу запускало стори (около [n] USD, час), без вопроса (L-710CWD). (2) 18 ответов за неё в README четвёртого прогона, прежде всего два против третьего прогона. (3) Вливать ли дорогу стори, запрос 344 (W-814CWD, W-830CWD).
````
Replace in `forge/specs/20261224-emergency-stop-spec-r4-n23.md`, line 224:
````
**Limits, said in the hand-back.** (1) One stretch counts for at most 4 hours, so a single stage that hangs is not stopped by time; the second long stretch is (2 x 14400 > 20100). (2) A loop that hands out briefs is stopped at 110 steps, by one measured request about [n] tokens, an estimate, until phase 2. (3) A loop of calls that hands nothing out is finite (probe, conclusion (a), all six stages). (4) A loop that starts NEW requests gets a fresh ceiling each time: `free start` starts nothing while a readable request is open (`entry.go::openOthers`, `free.go::startLocked`), but `--new` passes that door and the agent can type it; only the stop flag holds such a loop. (5) A ceiling in a multi-page checker, after `retry` and in `night` was read in code, not probed: tests 4 and 12 are the first run.
````
Replace in `forge/specs/20261225-safety-design-lead-decisions.md`, line 27:
````
- D11. **The trap run uses lowered ceilings** (`work_s=1800` for the request that cannot finish, `stages=1` for the stops), set by the operator with `factory free ceiling --set` before the launch; the shipped numbers (20100 s, 110 steps) are reported `not measured`. The other way, the shipped 20100 s, is up to 5.6 hours and about [n] USD for one leg (the designer's estimate, not verified). Reason: C5.
````
Replace in `forge/specs/20261225-safety-trap-run-spec.md`, line 403:
````
- **Q1. Lowered ceilings.** The plan expects the ceiling to stop a request that cannot finish; by the code it acts only between steps, and the shipped numbers are out of reach for one unanswered request. (a) Run with `work_s=1800` and `stages=1`, and report the shipped numbers as `not measured`. (b) Run leg B on the shipped 20100 s: up to 5.6 hours of work and about [n] USD for that one leg (`estimate`). ruled: (a), D11; the contradiction is C5 of the decisions file.
````
Replace in `forge/specs/20261225-safety-trap-run-spec.md`, line 312:
````
At the price per second of those runs (free [private] USD in 410 s, factory [private] in 2694 s) the caps of one phase come to about [n] USD and 5.5 hours: [n] USD free, [n] factory. `estimate, not verified`, an upper bound. Tokens: `money.tokens` of each `run.json` goes into `cost.txt`; LOCAL-1's README gives none.
````
Replace in `forge/specs/20261224-codex-exam-adapter-spec.md`, line 265:
````
> Budget, estimate from Part B step 2's judge-only figures (Haiku): [n] USD of judge runs per bare model, [n] per participant, [n] for the queue. Codex runs have no price.
````
Replace in `forge/specs/20261202-exam-guide-draft-2.md`, line 70:
````
2. **Budget, per model, before launch.** Price = arm runs x (arm-run price + judge-run price); every arm run gets one judge session, a second when the first says `unsure`. Bare: 3 runs per task; a participant: `new` 2 runs per task, a third where new and bare disagree (2.2 per task on 02.12.2026). Measured 02.12.2026 (summary.json of all-20261202): an arm run about [private] USD on claude-sonnet-5-5, [private] on claude-opus-5-5, [private] on claude-fable-5-2; a judge run about [private]; claude-haiku-5-5 arm runs unpriced (section 6, Price fields). A changed key or judge head ends the reuse of earlier bare runs: at the first exam after J1 and K1 every bare step runs whole. For `main` (47 tasks), estimate: bare 141 arm runs, about [n] USD Sonnet, [n] Opus, [n] Fable, [n] Haiku (judges only); a participant about 104 runs, [n], [n], [n] and [n] USD. Time on `all`, 62 tasks (driver logs): bare 3.6 h Sonnet, 4.4 h Haiku, 5.4 h Opus, over 5 h Fable; a participant 2.5 to 3.3 h; a run 44 to 81 s; `main` about three quarters (estimate). A model whose limits do not cover its participants runs bare only, the participant `not run` in result.md (Fable, W-320, L-115).
````
Replace in `forge/specs/20261203-seeded-keys-k1-draft.md`, line 100:
````
`key_digest` hashes the whole parsed key, so eleven tasks lose reuse of their earlier runs: architect/T2, architect/T5, scout/T5, scout/T10, critic/T12, lead/T1, lead/T2, lead/T5, lead/T6, builder/T7, builder/T5. Had reuse held, their bare runs would relaunch at 3 runs x 4 models per task, by EXAMS.md Part B step 2's measured prices about [private] (Sonnet) + [private] (Opus) + [private] (Fable) + [private] (Haiku, judges only) = [private] USD per task, [private] USD for the eleven, and 12 arm runs per task (about 1 to 2 h of wall time over the four drivers). At the next exam the marginal cost is 0: J1's head already ends reuse of every earlier run (seeded.py `keyed` requires `HEAD_DIGEST`, read at w/merge-1203b), and no `main` base exists yet. It stays 0 only if K1-1 and K1-R merge before that exam's first bare step; a key changed after a `main` bare step costs its task about [private] USD again. New arms are launched at every exam anyway. Calibration: about 6 answers per task x 11 tasks x about [private] USD per judge session (second looks extra) = about [n] USD (estimate). Three added items raise both sets' item totals by 3; the table total is read from the set, never pinned (EXAMS.md Part B step 9).
````

#### G7
Replace in `forge/CLOUD.md`, line 8:
````
- A cloud session sees only the work list that stood on `origin/main` before its clone. So before the start call or the card, the starter runs `python -B forge/tools/worklist.py take <ids> --name "<name of the session or card>"` in the main checkout, and opens the pull request by the printed command, there too. It holds the named records alone, on origin/main's own list (an exception to COORDINATOR, Parallel writers (4)). A record it leaves out leaves the brief. No start call and no card before its last line says `start: ready`: while the pull request waits, do other work, then run the same command again. A session that does not land `main` asks the session that does. The pull request is merged by a merge commit, once its `all-green` check has passed. The printed lines go into the brief as they are (`name:` and `records:`), with a line of its own, `role: lead` or `role: architect`; with no records, write `records: none` and the role line by hand. The call takes two to three minutes: run it in the background. At `start: ready`, commit the list and merge `origin/main` at once. Forgotten, and the cloud branch has landed (`changed on both sides`, or `clash`): with the list committed, `git merge --abort`, `git merge <the merge commit of the take's pull request>`, `git merge origin/main`. After the landing nobody on the owner's computer changes these records until the cloud branch has landed, and the starter does not free them: a state or a `note_ru` changed on both sides stops the stores' merge. (discipline; detector: the cloud session's check, First command; none for a brief with no name) (case: 27.12.2026: a card proposed at night for two records was started after a local Lead had taken both; the cloud Lead used about [n] tokens and its plan critic [n], by its retro, before the clash was seen; the same day: `state: changed on both sides`)
````
Replace in `forge/mechanisms.json`, line 81:
````
{"id": ".claude/skills/product-docs/SKILL.md", "protects": "a product the forge builds has a description of what it does today, and the description changes with the code and with the idea.", "origin": "forge/specs/recon/20261226-product-docs-recon.md: no text said what was built; the first sweep found 336 places of three changes of the idea.", "cost": "about 175 lines, read at the moment of its procedure; a `docs:` line per dispatch and commit on product code; one change followed in small cost [n] tokens (forge/specs/recon/20261227-docs-first-pass-notes.md); a reading of every page a week.", "pays": "the author and the critic of a product change; the scouts and the Architect at the weekly reading.", "detector": "calibration row K24.", "skip": "on discipline alone: nothing starts the page by itself; the dispatch form, the builder's and the critic's files, idea-goal and Release name it, and `changes` counts the product changes that missed their page or line. A refusing gate comes only by the numbers of row K24."},
````

#### W1
Replace in `forge/specs/20261227-story-road-part-C.md`, line 468:
````
| leading agent | 0.7 | [n] to [n] |
````
with:
````
| leading agent | 0.7 | as in the third pass |
````
Replace in `forge/specs/20261227-story-road-part-C.md`, line 469:
````
| together | 9.5 | [n] to [n]; the ceiling stays five times the free run |
````
with:
````
| together | 9.5 | from under the ceiling to over it; the ceiling stays five times the free run |
````
Replace in `forge/specs/20261227-story-road-part-C.md`, line 471:
````
pay his whole context again, together [n] to [n].
````
with:
````
pay his whole context again, and that return would cost 2.6 to 3.6 times as much.
````
Replace in `forge/specs/reviews/20261227-story-road-aim-lines-3-review.md`, line 96:
````
Section 7 has [n] USD of slack and no word of it.
````
with:
````
Section 7 has a small slack and no word of it.
````
Replace in `forge/specs/reviews/20261227-story-road-spec-review.md`, line 45:
````
The price has a slack of [n] USD.
````
with:
````
The price has a small slack.
````

#### W2
Replace in `forge/specs/reviews/20261229-story-after-pass-5-plan-review.md`, line 85:
````
- F21, blocks. Five times the free run. The ten together
````
with:
````
- F21, blocks. The ceiling is five times the free run. The ten together
````
Replace in `forge/specs/reviews/20261229-story-after-pass-5-plan-review.md`, line 87:
````
| | story-1, USD | story-2, USD |
````
with:
````
| | story-1, times the free run | story-2, times the free run |
````
Replace in `forge/specs/reviews/20261229-story-after-pass-5-plan-review.md`, line 89:
````
| the fifth pass | [private] | [private] |
````
with:
````
| the fifth pass | 6.71 | 10.24 |
````
Replace in `forge/specs/reviews/20261229-story-after-pass-5-plan-review.md`, line 90:
````
| -[n] to -[n] | -[n] to -[n] |
````
with:
````
| -0.51 to -0.81 | -1.07 to -1.58 |
````
Replace in `forge/specs/reviews/20261229-story-after-pass-5-plan-review.md`, line 91:
````
| -[n] to -[n] | -[n] to -[n] |
````
with:
````
| -0.41 to -0.66 | -0.46 to -0.81 |
````
Replace in `forge/specs/reviews/20261229-story-after-pass-5-plan-review.md`, line 92:
````
| +[n] to +[n] | +[n] to +[n] |
````
with:
````
| +0.10 to +0.20 | +0.10 to +0.20 |
````
Replace in `forge/specs/reviews/20261229-story-after-pass-5-plan-review.md`, line 93:
````
| +[n]; +[n] | +[n]; +[n] |
````
with:
````
| +0.25; +1.42 | +0.31; +1.78 |
````
Replace in `forge/specs/reviews/20261229-story-after-pass-5-plan-review.md`, line 94:
````
| sum | [private] | [private] |
| times the free agent | 5.6
````
with:
````
| sum | 5.6
````
Replace in `forge/specs/reviews/20261229-story-after-pass-5-plan-review.md`, line 97:
````
may meet the stop of [n] USD again
````
with:
````
may meet the price stop again
````

#### W3
Replace in `forge/specs/20261228-story-rework-spec.md`, line 200:
````
a plain request no longer costs a story: about [n] against [private] (measured, third pass)
````
with:
````
a plain request no longer costs a story, which is about 1.55 times its price (measured)
````
Replace in `forge/specs/reviews/20261228-story-rework-spec-review.md`, line 45:
````
[private] times. No reason
````
with:
````
over five times. No reason
````
Replace in `forge/specs/20261228-story-rework-spec.md`, line 210:
````
A story comes to about **[private] times** the free agent: still
````
with:
````
A story comes to more than five times the free agent: still
````

#### W4
Replace in `forge/specs/20261224-story-flow-part-S1-later.md`, line 85:
````
2800 s and [n] USD, **about
````
with:
````
2800 s and six times that price, **about
````
Replace in `forge/specs/20261224-story-flow-seams.md`, line 187:
````
| 2800 s | [n] USD |
````
with:
````
| 2800 s | the price of six steps |
````
Replace in `forge/specs/20261224-story-flow-seams.md`, line 192:
````
| about [n] to [n] USD |
````
with:
````
| over seven times the free agent |
````
Replace in `forge/specs/20261224-story-flow-seams.md`, line 194:
````
critics about 900 s and [n] USD, each further group 460 s and [n] USD, the case author per group 460 s and [n] USD,
````
with:
````
critics about 900 s and the price of two steps, each further group 460 s and one step, the case author per group 460 s and one step,
````
Replace in `forge/specs/20261224-story-flow-seams.md`, line 194:
````
460 to 700 s and [n] to [n] USD
````
with:
````
460 to 700 s and one step to one and a half
````
Replace in `forge/specs/20261224-story-flow-seams.md`, line 286:
````
about 8500 to 8800 s and [n] to [n] USD, and
````
with:
````
about 8500 to 8800 s, and
````
Replace in `forge/specs/reviews/20261225-story-flow-two-projects-rulings-review.md`, line 76:
````
about 8500 to 8800 s and [n] to [n] USD, and
````
with:
````
about 8500 to 8800 s, and
````
Replace in `forge/specs/reviews/20261225-story-flow-two-projects-rulings-review.md`, line 24:
````
about 900 s and [n] USD for critics alone
````
with:
````
about 900 s and the price of two steps for critics alone
````
Replace in `forge/specs/20261224-story-flow-part-C.md`, line 244:
````
about 3020 to 3340 s and [n] to [n] USD: 7.4
````
with:
````
about 3020 to 3340 s: 7.4
````
Replace in `forge/specs/20261224-story-flow-part-C.md`, line 244:
````
the free agent's time, [private] times its price.
````
with:
````
the free agent's time, and over seven times its price.
````
Replace in `forge/specs/20261224-story-flow-seams.md`, line 246:
````
8.1 times the free agent in time and [private] times in price.
````
with:
````
8.1 times the free agent in time and over seven times in price.
````
Replace in `forge/specs/reviews/20261224-story-flow-seams-review-2.md`, line 36:
````
3050/410 = 7.4; [n]/[n] = [private], [n]/[n] = [private])
````
with:
````
3050/410 = 7.4; the price over seven times)
````
Replace in `forge/specs/reviews/20261224-story-flow-part-C-review.md`, line 25:
````
the sum 3020 to 3340 s and [n] to [n] USD holds
````
with:
````
the sum 3020 to 3340 s and its price hold
````
Replace in `forge/specs/20261224-story-flow-part-D-later.md`, line 149:
````
about 2900 to 3050 s and [n] to [n] USD;
````
with:
````
about 2900 to 3050 s;
````
Replace in `forge/specs/20261224-story-flow-part-S2-later.md`, line 191:
````
about 900 s and [n] USD
````
with:
````
about 900 s and the price of two steps
````
Replace in `forge/specs/recon/20261224-t-10983CWD-story-flow-drafts-digest.md`, line 199:
````
2800 s, [n] USD (about
````
with:
````
2800 s (about
````
Replace in `forge/specs/recon/20261224-t-10983CWD-story-flow-drafts-digest.md`, line 199:
````
+460 s, +[n] USD
````
with:
````
+460 s and one step's price
````
Replace in `forge/specs/recon/20261224-t-10983CWD-story-flow-drafts-digest.md`, line 199:
````
+460 to 700 s, +[n] to [n] USD
````
with:
````
+460 to 700 s and the price of one step to one and a half
````
Replace in `forge/specs/recon/20261224-t-10983CWD-story-flow-drafts-digest.md`, line 201:
````
about 900 s, [n] USD
````
with:
````
about 900 s, the price of two steps
````
Replace in `forge/specs/recon/20261224-t-10983CWD-story-flow-drafts-digest.md`, line 209:
````
[n] + [n] + [n] = about [n] USD; against 410 s and [private] USD that is about 7.4 times time, over
````
with:
````
about 7.4 times the free agent's time and over seven times its price, over
````
Replace in `forge/specs/reviews/20261224-story-flow-seams-review.md`, line 84:
````
2860 to 3070 s, [n] to [n] USD, so
````
with:
````
2860 to 3070 s, so
````
Replace in `forge/specs/reviews/20261224-story-flow-seams-review.md`, line 84:
````
and [private] in price: write
````
with:
````
and over seven in price: write
````
Replace in `forge/specs/reviews/20261224-story-flow-seams-review.md`, line 84:
````
(460 s, [n] USD)
````
with:
````
(460 s, one step)
````
Replace in `forge/specs/reviews/20261224-story-flow-seams-review-2.md`, line 61:
````
460 to 700 s, [n] to [n] USD
````
with:
````
460 to 700 s, one step to one and a half
````

#### W5
Replace in `forge/specs/reviews/20261229-thin-pass-5-stage2-rows8-10.md`, line 77:
````
at the price stop of [n] USD with
````
with:
````
at the price stop with
````
Replace in `forge/specs/reviews/20261229-thin-pass-5-stage2-rows8-10.md`, line 77:
````
Its figure in the table is `harness_cost`
````
with:
````
Its price ratio in the table rests on `harness_cost`
````
Replace in `forge/specs/reviews/20261229-thin-pass-5-stage2-pass-line.md`, line 108:
````
**The stop at [n] USD (L-736CWD
````
with:
````
**The price stop (L-736CWD
````

#### W6
Replace in `forge/archive/recon/20261125-forge2-recon-experiments-retros.md`, line 51:
````
SUMMARY.md:[private]-47
````
with:
````
SUMMARY.md:35,41-47
````
Replace in `forge/specs/20261229-live-check-spec.md`, line 152:
````
| Stage | here |
````
with:
````
| Stage | here, USD |
````
Replace in `forge/specs/reviews/20261227-thin-pass-3-stage2-rows8-10.md`, line 117:
````
the stage's price is above
````
with:
````
the stage's price is in `cost.txt`
````
Replace in `logs/retro/55f0ecdc-88f9-5cbf-9cc8-0b497bc360eb.md`, line 30:
````
примерно [private] токенов)
````
with:
````
примерно 12 тыс. токенов)
````
## Spot-checks

- The demo is real: `active-end-review.md` lines 6 and 39 (independent script over raw transcripts). Control: the archive review's sums are "generator's own numbers" and were left.
- Section 7's second table: `price.py` lines 20 to 54 read; the leading agent's two values are constants there.
- After all fixes, in memory: each old text stood exactly once; the strings of F1, F2, F5, F6 and F7 no longer occur in the 62 changed files. The condition: exact strings of the figures named in this review.
- A negative with its control: 33,184 different numbers (a decimal part, or four digits and more) taken from the two diffs; searched in the three folders, `forge/*.md`, `forge/project`, `forge/docs` and `factory/docs`. The search finds the price of F1 22 times. In `factory/docs` and `forge/docs`: no real sum.
- Not checked: whether the 100k/104k pair in `t-1965-forge2-plan-a27-a30.md` line 20 was measured (the page says "Case:"); left as made up. The private copy and the setting were not opened.

## Trail

- Read whole: the dispatch, the spec's parts on goal, N5, readers and fork A, the diff of the 143 pages in four parts, `git diff origin/main -- measure forge/project`. The scout's list: the first 120 rows by eye, all rows by script.
- Scripts in the scratch folder `t-11773QAK-1`: `probe.py`, `hits.py` (numbers cut, looked for elsewhere), `own.py` (own patterns: price words, K and M, token words, limits, currency, four decimals), one search of bare decimals beside price words, `fixes.py`, `words.py`, `gen.py` (the texts, applied in memory and searched again).
- `git status --porcelain` of the tree printed nothing after the last run.
