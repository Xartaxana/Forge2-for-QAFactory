# Re-review t-10678LOQ (logic): N4 PAGE rounds 3 and 3b (w/t-10656LOQ, `git diff 4c343118..cd009986`)

This review checks the diff against ruling L-532LOQ items 1-5 (forge/specs/reviews/20261220-architect-queue-3.md) and against verdict t-10662LOQ R1-R5. Builder hand-back: scratchpad/t-10656LOQ-3/handback.md. The Lead's Q1 ruling (a killed launch's agent key is its stage) is taken as given.

## Verdict lines
- page.go / capture.go / price.go (N4 PAGE, rounds 3 + 3b): blocker -- 1 blocking finding plus 1 class sibling (F1, F2). failure_class: F1 is `spec`, because ruling item 1's agent key does not match the key the rows carry. F2 is `capability`.
- Ruling item 1 (one member set, one `groups`): done as written. The unit-key table it fixes regresses the agents view (F1).
- Ruling item 2 (joins/in/every/launch matcher gone; every table from `groups`; top tools note): fit. 0 hits for the old names. Positive control: 9 hits for `b.whole(` / `groups(b.members`.
- Ruling item 3 (`unknown` count and time for a units-only group): fit in `cells`, top tools and the summary (witness D). One sibling in the same file is open: composition (F2).
- Ruling item 4 (table-driven test over every view): done as written. The test checks a whole view, not each row, so F1 passes it (F4).
- Ruling item 5 / R2-R5: fit. R2: the overlap row gives 8s, never 12s (hand check below). R3: `promptKinds`/`promptTokens` has one home, and the grep finds no second sum. R4: the title is changed, and "Waiting between" has 0 hits in factory/. R5: sorted by parsed time, and the 2m1s/2m0s arithmetic checks out.
- R1 (t-10662LOQ): not closed. The caller, no-ticket, model, day and top-tools rows are now marked. The subagent and launch agent rows now read `complete` with a unit present, and the base marked them (F1).
- Tests (Q5): fit_with_fixes. 2 own mutants, both killed. M2 is killed only by the hand-named row list (F4). One duplicate row (F5).
- One road: fit. The diff adds no language, project or host branch. The `unknown` and `untimed` labels are data rows of dashboard.yaml.
- Factory node: fit. This round changes nothing in its `project differs:`, `free agent:` and harness answers (accepted in t-10662LOQ). The diff names no harness.
- VARIETY: blocker -- F1. With an unknown (unread) child or launch, the agents view says `complete` for the sum that unit belongs to.
- Architecture: blocker. The commits name AR-27 and AR-28, and those are the touched invariants. The producer `Unmeasured` and the reader `agentKeys` disagree with the rows' producer `capture.rows(u, agent, ...)` (capture.go:298, :350, :396) on the agent key. That is a second key form for the same sum.
- DUPLICATION AND CONSISTENCY: fit_with_fixes. R3 is closed. One rule has two forms in a single cell: `activeCell` names untimed requests beside a figure, while units beside a figure are not named (F3).
- CODE QUALITY: fit. Every new function is under 35 lines (groups 259-277, launches 628-655), and nesting is at most 3 (groups). gofmt and vet are clean. No dead branch was found. `Captured.By` is removed and has no production reader on any branch (Spot-checks).
- class completeness: surface "a figure over the member set": every view of Build was walked over 5 worlds: absent child, killed launch, unfound launch session, units only, no unit. Marked: summary, by ticket (ticket, request, tail, no ticket, unknown), caller row, launch table, model, day, top tools, warnings. Not marked: the subagent and launch agent rows (F1), and composition's per-kind `0` on a units-only page (F2). Bare figure beside a unit: count and active time of a mixed group (F3, a question for the Architect).
- probe: 3 runs on mutate_once.py (M1 twice, M2 once). All killed. Tree status was empty before and after.

## Findings
F1 (blocks merge; regression; failure_class spec; AR-27/28; R1 class). page.go:341 `agentKeys` gives a unit the key `caller` for any session that started requests, and the stage for a launch. Rows carry the chain kind instead: `caller`, `subagent` or `launch` (capture.go:298, :350, :396). Spec P18 (a) says the same: "sum by agent (each main chain + each child file + each launch)". So in these witnesses the sum the unit belongs to says `complete`:
- World A: caller C with a present child (tuA) and an absent child file (tuB). Tip: `subagent | 2 | 4s | in 2, ... | $0.0000003 | complete`. Base 4c343118: `subagent | ... unknown: r-00000001 C: child: unmeasured: file absent | ... | incomplete`.
- World B: measured launch L1x plus a killed launch. Tip: `launch | 1 | 0s | ... | $0.00000015 | complete`, next to its own `build | unknown | unknown | ... | incomplete`. Base: `launch | ... unknown: ... launch killed ... | incomplete`.
- World C: measured L1x plus launch L2x with no transcript. That unit has no stage, so it takes `stagesOf` -> `plan`. Tip: `launch | ... | complete` and `plan | unknown | ...`. Base: `launch` incomplete.

The ruling's table ("caller for a caller session, the stage for a launch") was built literally, and so was Q1. Neither matches the key the rows of the same sum carry. A child unit of a caller session is not a caller unit.

Proposed (the decision belongs to the Architect for item 1 and to the Lead for Q1): `Unmeasured` carries the agent its rows would carry, set at its producers. That is `caller` at capture.go:161, `subagent` in `children` (capture.go:317) and `launch` in `stageUnit` (capture.go:368, :373, :392). `agentKeys` then returns it. If Q1's own row stays, the unit also takes its stage: `groups` puts a member under every key, and `merged`/`with` keep one line. Test: add `subagent` (in an absent-child world) and `launch` (in the killed world) to `named` in TestEveryViewMarksUnfound (page_test.go:171).

F2 (blocks merge; class sibling of ruling item 3, same artifact; failure_class capability). page.go:695 `composition` prints `fmt.Sprint(sum[k])` for every kind. On a page whose members are all units (witness D: one started request, session not found), it prints `in | 0`, `out | 0` ... `cache_write_1h | 0`. For the same group, `tokens()` (page.go:404) prints no figure: "no row and an unmeasured part is not a known 0". The view note is present, but the cells are known zeros. The base shows the same, so this is not a regression; it is the item-3 sibling the round leaves open. Fix: when `all.unitsOnly()`, a kind prints `unknown`, by the rule `tokens` follows. Test row: the units-only world (battery "empty or absent input"). It also guards the summary `unknown` / `unknown` lines, which no row covers now.

F3 (does not block; question for the Architect). page.go:503-520 has two rules in one cell. A mixed group with untimed rows reads `2m1s (unknown: 1 requests with no time)` (3b). A mixed group with a unit reads a bare figure. Witness A summary: `Model requests | 5`, `Active time | 8s`, and these summary lines have no Complete cell. The launch table's count works the same way. Ruling item 3 limits `unknown` to units-only groups, so the builder followed it. Proposed: the Architect decides whether a unit beside a figure gets the 3b form (`<figure> (unknown: <line>)`) in `count` and `activeCell`.

F4 (does not block; Q5). The generic walk (page_test.go:179-181) tests a whole view: one marked row anywhere in a section passes it. M2 shows this. Making `activeCell` ignore units-only produces `QA-2 | unknown | 0s`, and only the hand-named row check (page_test.go:185) kills it. F1 passes the test for the same reason. Ruling item 4 is met as written: "a tenth view cannot forget the rule" holds for a whole view. A row inside a view rests on the `named` list, and F1 adds to that list.

F5 (does not block; Q5 duplicate). The D world's `QA-2 | unknown | unknown` row is asserted at page_test.go:93 (TestPageViews by_ticket) and again at page_test.go:171 (`named` by_ticket). Cut the weaker one, page_test.go:171's `QA-2` entry: the :93 row also pins the tokens, price and Complete cells.

## Seam and class notes
- capture.go: `Captured.By` is deleted, which is not an additive change. The Lead widened the owns to cover it. Readers on every local and remote branch: w/dash-int and w/t-10619LOQ hold only the definition and the capture_test row that this diff rewrites. There is no production reader. When w/dash-int lands, take this branch's capture_test row.
- `eventCounts` errcheck: behaviour unchanged. `readRegular`/`loadConfig` close through `errors.Join`, and not-exist still reads as absent.
- Out of class, not this round: rows labelled `stage open, until ...` have a launch key that no `Stages` row prints, so they appear in no launch row (base the same). A unit with that stage goes to the launch table's `unknown` row.

## Spot-checks
- No-unit control, equal to before: the same world was built at 4c343118 and at cd009986 (witness E, `diff` of all sections). The only difference is the R4 title line.
- R2 by hand: caller intervals [02,02], [02,06], [06,10] and child intervals [03,03], [03,07] have a union of 8s; summed separately they give 12s. R5: parsed order c1, c3, c2, c4 gives 120 (capped) + 0.5 + 0 = 120.5s, shown as 2m1s. Text order inverts c3 and gives 2m0s.
- Cyrillic: 0 in the 6 files and in the commit bodies (control "Вид" = 3). CRLF: 0. gofmt -l printed nothing, and go vet passed.

## Probe
Before the first mutant, `git status --porcelain` in scratchpad/t-10678LOQ-1 (a clone at cd009986) printed nothing. Control run: TestEveryViewMarksUnfound and TestPageTime PASS. The runner also ran its own control before each mutant.
- M1 page.go `if m.row == nil && len(keys) == 0 {` -> `if false && len(keys) == 0 {` (units with no key dropped), TestEveryViewMarksUnfound: killed (page_test.go:181, by_model/by_day "figure true, marker false"). I ran it twice; the first run's outcome line was cut by my filter.
- M2 page.go `activeCell` `if g.unitsOnly() {` -> `if false {`, TestEveryViewMarksUnfound: killed, by page_test.go:185 only (F4).
- After the probe, status printed nothing.

## Trail
- Read: brief t-10678LOQ; critic.md; CLAUDE.md; ruling L-532LOQ; verdict t-10662LOQ; hand-back t-10656LOQ-3; draft-b N4 and the P18 line of the 20261213 spec; the whole diff (6 files); page.go 386-490, 548-577, 690-770; capture.go 140-429.
- Witness: scratchpad/t-10678LOQ-2/factory/tools/dashboard/witness_test.go (TestWitness, worlds A-E), run at cd009986 and, copied, at 4c343118 in scratchpad/t-10678LOQ-3. Outputs quoted in F1 and F2.
- Greps: removed names (0 hits, control 9); `.By(` over refs; prompt-sum clone (0); "Waiting between" (0).
- DoD (`cd /home/user/wt/t-10656LOQ/factory && go test -count=1 ./tools/dashboard/ ./tools/knowledge/ ./tools/rows/ | tail -4`):
```
ok  	factory/tools/dashboard	0.383s
ok  	factory/tools/knowledge	0.370s
ok  	factory/tools/rows	0.486s
```
