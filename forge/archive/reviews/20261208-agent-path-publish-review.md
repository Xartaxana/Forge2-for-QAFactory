# PN-2 draft r0 -- plan review (critic t-9791JGZ, 08.12.2026)

reviewed: forge/specs/20261208-agent-path-publish-draft.md at 93d5e30 (draft and the four target parts unchanged at 98804fc)

## Verdict lines
- W-400JGZ (her request opens an outward write mid-story, agent-led path included; default one write at G6.P): fit_with_fixes -- `opens: story` on the `publish` row carries her word; F7, F8, F12
- W-403JGZ (agent-led path keeps stages, pages and critic by discipline): fit_with_fixes -- PN2q/PN2r/PN2t carry it; F7, F10
- W-405JGZ (no road per answer of the person): fit_with_fixes -- no passage builds a road per phrasing; F7 (one clause restated five times), F8 (two forms of one value)
- architecture gap 14 (ids into tests at delivery, id-only check): blocker -- F1, F2, F3
- every refusal names a usable door: blocker -- F3
- K rows open every door: fit_with_fixes -- F6
- Olds once each (PN-1 applied): fit -- 29 of 29 Olds found once, every New 0 times
- no Old overlaps OB-1, SF-1, HP-1, GK-1, RD-1, OB-2: blocker -- F4 (SF-1 SF15)
- D1-D4 as dependency notes: fit_with_fixes -- F10
- Lead's ruling Q1 (token on the line): fit
- Lead's ruling Q2 (no env, no story -> refused with a door): fit -- the claim judged in F9
- Lead's ruling Q3 (A12 clause): blocker -- F5, the passage is owed
- readers (plan.json, refs.json, no head form): fit -- refs green on the applied clone; plan.json's C4-8 row keeps id, title and state
- RULES headings touched: fit_with_fixes -- Refusals and doors bullet 1 via F3
- project differs / free agent per passage group: fit_with_fixes -- 1.4 answers the node; add the free-agent clause for the agent-led brief group (a free agent with pages does the same; the factory adds the stage list and one notice)
- one road: fit -- one hook rule for every launch kind and the session; no route id branched on
- factory node: fit_with_fixes -- answers present (1.4, PN2f, PN2g, PN2y); F9
- VARIETY: fit_with_fixes -- axis 3: a bracket form collides with code syntax (F1)
- tests: fit_with_fixes -- F6, F13
- DUPLICATION AND CONSISTENCY: blocker -- F2 (second snapshot beside C3-4 `world.py snapshot`)
- CODE QUALITY: none found -- plan gate, no code
- class completeness: walked C4-5 Delivers/K2/K6/test/project differs/free agent, C4-3 PERMISSIONS/keys, C3-1 `permitted`, C4-1 agent path/`at_stop`/K6, C4-8 Delivers/keys/test, frame 2a permission row and `at_stop`, 2e, axis 8, A12 Delivers/edges/keys, C3-4 (the existing snapshot), A28 `tool_error`; open neighbours: F12 (frame 2a `at_stop`, PN2c's "asked in that stop's message"), F6 (K2)
- probe: none -- plan gate, no code to mutate
- failure_class: capability (F1, F3), recon (F2, F4)

## Findings

F1 (blocking; PN2u, PN2w, S7, 1.5). The id-only rule as written refuses the card's own two passing examples and passes non-id changes. Form `[{id}]`, receipt ending `workitems/4711`, traced by a script that implements PN2u literally (trail):
- (a) `test('login works'` -> `test('[4711] login works'`: removing `[4711]` leaves `test(' login works'`. Making whitespace runs one space does not delete that space, so the line is not equal to the old one -> exit 1. K6 says exit 0.
- (b) the added line `// [4711]` leaves `// `, which is not whitespace only -> fail. K6 says it passes.
- (c) `assert a[0] == 1` -> `assert a[1] == 1`: `[0]` and `[1]` both fit `{id}` and are removed from both lines, so the lines are equal. The id `1` "occurs in" the receipt as a substring -> passes. An assertion change is accepted as an id line.
- (d) `    assert x == 1` -> `        assert x == 1`: both normalise to ` assert x == 1` -> passes. In Python or YAML that moves the assert into another block, so "inert in code" (1.5) is false.
Fix:
- remove from the new line only the matches the old line does not hold (the old line's matches stay byte-equal), plus at most one whitespace character next to each removed match; compare the rest byte for byte, with no normalisation;
- an added line passes only when it is one match of the form and nothing else. So the K row for a comment needs the form `// [{id}]`; or write the two K rows with two projects' forms;
- an id counts only as a whole token of the receipt (bounded by characters outside the id class);
- say how changed lines pair with old ones (for example: a replace block of equal length pairs line by line; any other shape fails).

F2 (blocking; PN2u, PN2s, PN2bb; DUPLICATION). The check reads only the files the story's live `tests` rows name. But PN2bb gives the delivery launch A12's `write`, which A12 Delivers defines as writes "also under `tests` roots and test-file-form paths". Scenario: the delivering performer edits `conftest.py`, or adds `tests/helpers/skip.py`, to skip a red. It commits and runs `git push`. No snapped file changed beyond its ids -> exit 0 -> the MR is allowed. A non-id change goes out past the critic, which is what the Lead's gap-14 ruling exists to stop.
The snap is also a second snapshot of the same world before the same launch. C3-4 `world.py snapshot` (part3, C3-4 Delivers) is taken by C4-1 at launch, and `world.py diff` gives the touched set (`created|changed|deleted`). The draft names neither.
Fix: `case_ids.check` reads `world.py diff` for the delivery launch and fails on any touched path in `repositories` outside the snapped files (`unknown` -> fail). The byte copies become an extension of `world.py snapshot` (one snapshot writer), or the draft says why a second writer is needed. PN2bb narrows the delivery `write` to the snapped files. Which of these is the Lead's choice.

F3 (blocking; PN2u, PN2w; RULES Refusals and doors bullet 1).
- "No snap -> exit 1" carries the door "restore it from the snap", but there is nothing to restore. The door is unusable, and no K row opens it.
- Spec-silent edge: for a story with no live `tests` rows (manual checks only, W-397JGZ), the spec does not say whether a snap of zero files is written. If it is not, "no snap" also refuses the case creation in that delivery launch.
Fix: `snap` always writes its manifest, zero files allowed. No snap gets the door "relaunch the delivery by `run_stage.py`, which takes the snap" (or A28 `tool_error`), with a K row.
Non-blocking part: "an existing snap is kept" should hold only while no `tests` row is newer than the snap (an older snap is retaken). Otherwise a test change the critic accepted after the snap reads as a non-id change, and the door asks to undo it.

F4 (blocking; PN2l vs SF-1 SF15). Both append to C4-3 keys after the same Old «comparison -> never raised.», and both name their new key K23 (C4-3 ends at K22 now). Whichever applies second still finds its Old once, so the DoD stays green while C4-3 gets two K23. PN2b, PN2l and section 1.2 cite "C4-3 K23". Fix: PN2l becomes K24, anchored after SF15's New (or a D-note fixes the order); its citations follow.

F5 (blocking; Q3). The Lead ruled Q3 (a), and the node already owns part4-2 (PN2bb). r1 owes the A12 clause (no launch env -> no scope row; the session's writes are judged by K2's roots and rows, PN2cc), with one K row and one test row.

F6 (non-blocking; PN2cc). K2's new no-env refusal "naming the token" has no K row or test row that refuses it and then opens it with the token. Add one of each.

F7 (non-blocking; PN2i, PN2b, PN2o, PN2p, PN2q). On the agent-led path the report-stop rows are `opens: story`. PN2i makes every such question say the write "goes out now ... where by default it waits for the end", which is false at the report stop, the end itself. Fix: that sentence applies before the end only. Also, the agent-led clause is restated in five passages: state it once (PN2q) and cite it.

F8 (non-blocking; PN2i, PN2o). `opens` "absent or `delivery`" are two forms of one meaning. Drop the value `delivery`: absent is the default.

F9 (non-blocking; Q2's unverified claim, judged as a read). C4-5 says `register --print` is "placed by the person". W-408JGZ (later than the draft) has the session write the registration into the harness settings file and name "a settings file inside a product repository" as such. By these texts the hooks can sit in the project's settings and reach her ordinary sessions there. This is a read claim, not live state. Q2 (a) narrows nothing, because the current door already refuses "no launch env", and it adds a usable door, so the ruling stands. The cost lands on her own non-factory pushes in such a project. Proposed: a D-note in PN-2 r1 for HP-1's fix round, so that W-408JGZ's registration question names this effect in plain words. Owner: the Lead.

F10 (non-blocking; D3). OB-1 r2 (HEAD) no longer has "no stages, gates or critic". Its start text already follows W-403JGZ and cites PN-2. D3's premise is stale: it should read "aligned in OB-1 r2".

F11 (non-blocking; section 8). PN2e is listed among the appends that keep their Old. But its Old ends `K6.` and its New `K6;`, so after the apply that Old occurs 0 times. Correct the list.

F12 (non-blocking; neighbours). PN2c's door keeps "a live `publish` row of the story asked in that stop's message", and frame 2a `at_stop` keeps "under the `publish` rows her G6.P message wrote". Under S3, an earlier `opens: story` row covers the target and G6.P does not ask for it again. Add "or her earlier `opens: story` row (C4-3)" to both.

F13 (non-blocking; tests). The `test_hooks.py` row "id-only edit allowed" duplicates the first row of `test_case_ids.py`. Keep only the hook's refused -> restored -> allowed row.

## Seam and class notes
- Sibling drafts, same span: only SF15 (F4). OB-1 (24 Olds), OB-2 (16), HP-1 (13), GK-1 (16), RD-1 (8, untracked WIP) have no overlapping span. HP-1 and W-408JGZ edit `register --print`, which PN-2 does not touch.
- A18 "no `FACTORY_STORY` -> allow" stays a reminder, as the draft says.

## Spot-checks (the dispatch's traces)
- A `tests` launch publishing under her word. Her words are quoted in an `outward_permission` question with `opens: story`; the session answers `allow`; `ask.py` writes the row (PN2k). `git push` runs in the `tests` launch: not the delivery launch, so `permitted(S, publish, opens="story")` (PN2n, any target) returns the row -> allowed and journaled. The performer writes the `delivery` row, and X5 at the `tests` exit finds a live row of that target. X5 runs at every exit (part4 A2: X rules on every stage row, `when: exit`). Holds.
- Route `none` with hooks, no launch env. `git push` -> no token -> refused, door 2. `run_stage.py start --route none` and `ask.py ask` are not publication rows, so they pass. `FACTORY_STORY=S-9 git push` -> allowed, journaled to S-9. No stage exits on this route, so no X5 runs: the residual is named in 1.5. Holds.
- A push outside any launch. Refused with door 2, as the current text already does ("and no launch env"). Its new road is usable.
- The id-only check refusing a non-id change. An assertion change on the id line is refused. But the card's own id-only edits are refused too, and index or indent changes pass (F1). A non-id change in an unsnapped file passes (F2).
- Q2: "does not narrow" was checked against the current C4-5 door text ("anywhere else (... and no launch env)").

## Trail
- Read: the draft whole; owner-words W-400JGZ, W-403JGZ, W-405JGZ, W-408JGZ, D-45HOU, D-49HOU; architecture section 11 item 14; part3b C4-5 whole, C4-1 agent path and free agent; part3 C3-1 `permitted` (applied), C3-4 whole, X5 mentions; frame 2b, 2e, the 2a `at_stop` line; part4-2 A12 whole; part8 A28 `tool_error`; RULES Refusals and doors; OB-1 HEAD F-OB5 text and the `case id form` row; SF-1 SF15; refs.json rows for the frame and part4-2; plan.json C4-8 row.
- `scratchpad/t-9791JGZ-1/olds.py`: 29 passages, `old 1 new 0` each (positive: every count is 1).
- `overlap.py` over the six sibling drafts: one overlap, `-part3b.md comparison -> never raised. || comparison -> never raised.`; the C4-3 key list runs K1..K22; SF-1 line 89 `K23 DISAGREEMENT`.
- `rule.py` (PN2u literal): `K6 title (False, ['4711'], True)`, `K6 added (False, ['4711'])`, `index chg (True, ['1'], True)`, `indent chg (True, [], True)`.
- Clone at 93d5e30: control `refs: green`; `apply.py` `applied 29`, diff stat part3 +1 line, the other three parts the same line counts; after the apply `refs: green`, exit 0.
- Cyrillic in the passages (lines 88-152): none; control: line 167 of the draft (the architecture quote) hit.
- Base: HEAD 98804fcd; `git diff 93d5e30 HEAD` on the draft and the four parts is empty; origin/main does not resolve in this clone (`fatal: Needed a single revision`).
