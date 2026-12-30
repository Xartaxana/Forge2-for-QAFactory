# Review t-10719LOQ of t-10718LOQ (L-546LOQ, owner W-671LOQ): dashboard trim

Diff: `git -C /home/user/wt/t-10718LOQ diff 6f357524..daf76e24` (4 files, +65/-88). Critic: t-10719LOQ.

## Verdict

verdict: blocker -- 5 findings, all marked fix before merge; failure_class: capability (F1-F4), spec (F5)

- item 1, view removal: fit -- no orphan builder, view id, label or field is left (Trail T2). Every helper the view used is still read by the stage table or the summary: `agentKeys` at page.go:749, `launchKeys`/`keyOf`/`second`/`launchList` at page.go:777, 828-833 and the requestsCard.
- item 2, Tokens card: blocker -- F1, F2. The behaviour is right: the total is unchanged and the unknown words are kept.
- tests (Q5): blocker -- F3 (an invariant the stage table holds is no longer pinned), F4 (pin comments that do not match what they check)
- DoD 1, deleted pins: blocker -- F3. The other deleted pins are covered (Spot-checks S1).
- DoD 2, screenshot vs W-671LOQ: fit -- the By agent and launch section and its nav link are gone. The Tokens card shows `[private]` / `in [private], out [private]`, against `[private]` / the full five-kind list before. The cache figures are still in the Summary row, the Token composition view and the By ticket, By model and By day rows.
- DoD 3, RULES.md headings: Minimal code (fit, net -23 lines); Measurement and money (fit: "an unknown is never reported as a fact" holds on the card, and TestTokensInOut is the case that fails without the change); One action, one way, everywhere (blocker -- F1); Text shown to a person (fit: the packet does not contradict itself, the total still sums every kind); Universality across projects (blocker -- F5).
- DoD 4, `tokensInOut` nesting and complexity: fit -- page.go:548-566, 19 lines of body, depth 3 (for > switch > case). The copy-paste is F1.
- DUPLICATION AND CONSISTENCY: blocker -- F1
- CODE QUALITY: blocker -- F2, F4
- one road: fit -- no language, project or harness name in the diff. The view list stays a data row (dashboard.yaml), and Build refuses a row with no builder (page.go:211-213).
- factory node: blocker -- F5
- VARIETY: fit -- on an unknown kind or unit the card names it and the page builds. There is no block and no silent 0 (mutant 2).
- architecture: AR-27 (an unknown never a bare number) is touched by the new card cell and is not named in the commit (F5). Producer and reader: `tokensInOut` (page.go:548) writes `cardOf["tokens_inout"]` (page.go:764), which is read once at page.go:229. There is no second reader.
- edges: the card total is unchanged (same producer `tokenTotal`, page.go:229/764; `[private]` in both images); the unknown words are kept (TestTokensInOut, mutant 2); no orphan view id or builder (T2); `sum_by_agent` (page.go:749) and the agree card are untouched by the diff (`agree` in both images, pinned by TestPageCards).
- ratchet rows: one `view:` row removed from mechanisms.json, which size_ratchet.py:78 counts. That is a shrink, and nothing was raised.
- class completeness: the siblings are the helpers, labels, CSS and tests only the removed view used. Labels: the six removed keys have no reader left (T2). CSS: the template has no launch-only class (page.go:1227). Helpers: none is orphaned except the card's dead `tokens` cell (F2). Tests: F3 and F4. Neighbours walked: `tokens()` vs `tokensInOut()` (F1), `markPrice` for the price-class claim (F4, Seam note 2). `forge/siblings.md` has no dashboard axis: `grep -n -i "dashboard|token cell|tokenTotal"` returned 0 hits, and the positive control `grep -c -i "axis|reader"` returned 3.
- probe: 3 runs (1 invalid, 2 killed), recorded in the Trail.

## Findings

F1 (fix before merge; DUPLICATION). page.go:548-566 `tokensInOut` copies `tokens()` at page.go:527-544. The two share the same `SumTokens` call, the `unitsOnly` guard, both `tokens_unknown` appends and the Join. The diff should have extended `tokens()` rather than cloned it. A suggested shape is one `tokensOf(g group, ks []string)`:
- `missing` is `unknown` filtered to `ks` in its own order;
- `tokens(g)` is `tokensOf(g, kinds)`, so its output stays byte-identical;
- the card calls `tokensOf(g, []string{"in", "out"})`.

Two defects of the copy show what goes wrong:
- (a) `kinds[:2]` ties the card to the order of `kinds` (price.go:28): put a kind before `out` and the card silently shows it.
- (b) `missing` is in `kinds` order, but `tokens()` lists `unknown` in first-seen order (capture.go:660-667). With row 1 lacking `out` and row 2 lacking `in`, the Summary prints `unknown: out, in` and the card prints `unknown: in, out`. The words are the same, the order differs.

The dispatch said "tokens() is unchanged". The suggested shape keeps its output unchanged. Whether the source text may be touched is the Lead's call.

F2 (fix before merge; CODE QUALITY, an unread result). page.go:764 still writes `b.cardOf["tokens"] = b.tokens(all)`. Its only reader was the old card at page.go:229, which now reads `tokens_inout`. A grep of `cardOf` in package files finds only page.go:176, 193, 228-230 and 764. Every build now formats a string nobody reads, and the field comment at page.go:176 ("spend, tokens, wait, same") still lists it. Fix: drop the `tokens` key from line 764 and list the four keys that remain in the comment.

F3 (fix before merge; Q5, an invariant the stage table holds and nothing pins). page_test.go:499 removed `by_agent_launch` from TestPageUnread's view list and added no replacement. The stage table does carry the unread line. In a scratch copy (/tmp/claude-0/s/381213511738/scratchpad/t-10719LOQ-1) I set the list to `{"by_ticket", "by_model", "by_day", "by_request"}` and `go test -run '^TestPageUnread$'` printed `ok`. No other test checks the unread line in `by_request`: TestEveryViewMarksUnfound walks units, not unread lines. Fix: add `"by_request"` to the list. It is one token and adds no new world.

F4 (fix before merge; CODE QUALITY, comments that do not match the check):
- (a) page_test.go:649 says the amber pin is "the Sum row of by_request". `markPrice` (page.go:218) marks only `v.Tables`, and by_request renders `Tabs`, so no by_request cell carries `class="money"`. In the after image the stage-table prices are white and the By ticket prices are amber. The `$0.0000009` match is By ticket's QA-1 row. Fix: say so.
- (b) page_test.go:515 still documents "the launches `unknown` row".
- (c) page_test.go:531 claims "the stage table holds the untimed launch's request". `launchKeys` (page.go:470-471) sends a launch row with no stage to `unknownKey`, which `stageRows` returns as rest, so the request lands in the general chat row. The `<td>plan</td>` + `2s (unknown: …)` pin passes whether or not the request lands under plan, because the Sum carries the same cell. Fix: name the general chat row in the comment and pin that row.

F5 (fix before merge; factory node, failure_class spec). The node text (dispatch L-546LOQ, worklist.yaml) and commit daf76e24 carry no `project differs:`, no `free agent:` and no harness answer. They also do not name AR-27, which the new cell touches ("axes: not a mechanism" only). By factory/RULES.md Universality across projects, a node that writes `factory/` with these answers missing goes back. The proposed answers are taken from the stage-tabs spec, which has the same shape:
- `project differs: n/a -- package-internal report of the factory's spend`;
- `free agent: no`;
- harness: the card reads hostadapter token counts, so no harness is named;
- `AR-27: tokensInOut names an unmeasured kind or unit`.

Fix: the Lead adds these to the node, or the builder amends the commit message. The decision is the Lead's.

## Seam and class notes

1. `col_duration` ("Harness duration") was removed as orphaned, which is correct for this diff. L-547LOQ (W-672LOQ) will add it back for the stage-table column. That is not a finding here.
2. An analog outside this node's owns: `markPrice` (factory/tools/dashboard/page.go:218) never reaches tab tables, so the stage table's List price cells lack the amber money class that every other price column carries. The removed launch table was the only per-launch amber price. This predates the diff (it is white in the before image too). Proposed node: "stage-table price cells get the money class", for the Lead to open with its id and owner. No F-line here.
3. forge/specs/20261220-dashboard-stage-tabs.md, at its "The launch table (by_agent_launch)" line, still mentions the removed view. That is a landed spec's history: prose out of scope, owes nothing.

## Spot-checks

S1, deleted pins:
- The caller-figure pin (TestPageViews `by_agent_launch`): the agent names are no longer on the page. The summary's By agent row is still marked by TestEveryViewMarksUnfound (`sums["summary"]` includes `By agent`), and its agreement is pinned by TestPageCards `agree`. No invariant of the stage table was lost.
- TestEveryViewMarksUnfound rows `^subagent`, `^launch`, `^caller`, `^r-00000001 | build`, `| plan | L2x`: these moved to `^build`, `^plan` and `^agent 2` in by_request.
- TestPageStages per-launch split: the stage table merges launches by `group.with`. Dropping the At from `launchKey` still fails on `check|1|1|1|15`, because s5 would join check.
- Launch-table amber pin: replaced by a By ticket cell (F4a).
- TestPageUnread entry: F3.

S2: The builder's claims of moved stage-open, unit-under-every-launch and untimed checks are reproduced as moved. The unit-under-every-launch check kills (mutant 3). The untimed check is weak (F4c).

S3: Negative searches are each paired with a positive control. The removed identifiers grep to 0 non-test hits, and the same grep found the live `agentKeys`, `launchKeys` and `second` sites (T2).

## Trail

- T1 control: `go test ./tools/dashboard/ -count=1` printed `ok factory/tools/dashboard 2.446s`; `python -B forge/tools/go_checks.py errcheck` printed `errcheck: 0 findings`; `git status --porcelain` was empty before and after every run.
- T2: grep in tools/dashboard/*.go and data/dashboard.yaml (tests excluded) for `launchList|launchKeys|agentKeys|second|unknownKey|keyOf|col_session|col_agent|col_duration|tbl_agents|tbl_launches|by_agent_launch|byAgent|launched`: only live uses remain. A repo-wide grep (forge/specs, archive and logs excluded) for `by_agent_launch|agent and launch|Harness duration` found only page_test.go:649 and 668, plus unrelated archive and measure rows.
- T3: Read page.go:128-136, 205-230, 355-500, 515-600, 735-1000 and 1227; page_test.go:85-110, 170-240, 415-425, 490-535 and 592-700; capture.go:651-667; RULES.md headings; worklist L-546LOQ and L-547LOQ; owner-words W-671LOQ and W-672LOQ; both screenshots.
- Probe runs (runner `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10718LOQ --target factory/tools/dashboard/page.go`, control run beside each):
  - mutant 1: `--package factory/tools/dashboard` printed `No such file or directory: .../factory/factory` and `outcome: invalid`. My argument was wrong; nothing was mutated.
  - mutant 2: `case !g.unitsOnly():` changed to `default:` in tokensInOut, `--test TestTokensInOut`. Control PASS, then the mutant printed `units only: "in 0, out 0, unknown: D: session not found"` and `outcome: killed`.
  - mutant 3: `if m.unit.Stage == "" || m.unit.Stage == st.Stage {` changed to `if m.unit.Stage == "" {` in launchKeys, `--test TestPageUnitUnderEveryLaunch`. Control PASS, then the mutant printed `0 stage rows hold the killed unit, want 2` and `outcome: killed`.
- Scratch check for F3: a copy of factory/ in /tmp/claude-0/s/381213511738/scratchpad/t-10719LOQ-1, with by_request added to TestPageUnread's list, gave `ok factory/tools/dashboard 0.015s`. The review tree was not touched.
- CI ratchets: not read. The branch run is the batch canon's.
