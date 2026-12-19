# Plan review: whole-scope look (spec 20261217-whole-scope-look r1 + section 11, designer t-10425LOQ)

Critic t-10426LOQ, 17.12.2026. Plan gate. Base read: e3f53f94 (branch head).

## Verdict

- spec 20261217-whole-scope-look: blocker -- 2 blocking findings (F1, F2), both one-clause text fixes; failure_class: spec (F2), recon (F1: E7 rests on a premise the n7-14/15 records contradict)
- edges in both worlds (E1-E14, old record without the list, T2/T3 twins, end print): fit_with_fixes -- the old world traced on both roads (`TargetsSet` false -> slot "", T2/T3 nil, no not-looked print, `afterGate` does not re-run T1); E4 and E7 decided on false premises (F1, F2); E3 overclaims (F5)
- meaning of each changed field restated: fit_with_fixes -- plan `targets` = the request's scope parts, `{name, weight main|ordinary}`, exactly one main; work.json `targets` and the closing ```targets block = per-target `{target, looks (JSON number), not_looked}`, the last block counts; `scope` slot = part_scope plus part_account, "" with no list. 1.1 "today's briefs byte for byte" contradicts section 8 and E5 for the final's brief (F4)
- premises reproduced: fit -- anchors once each, stub counts 12 and 10, `view` reads save.json only, `afterGate` past the last gate row, checkers run in sequence (`stageGroups`): all reproduce (Spot-checks). One premise does not: E7's (F1)
- readers of every touched file: fit_with_fixes -- every brief line answered; status print has no parser (searched); gate-rules T2 `over` not updated (F9); stale base answered below
- forks consistent with evidence: fit_with_fixes -- F1-F5, F7 hold; F6 (A)'s row reads what the gate already holds, not the leak (F7)
- floor, not fence (W-632LOQ): fit -- every new sentence walked (line B, line E, part_scope, both part_account rows, part_unmade, (22)-(26), T2/T3 problems, debt and door); no sentence limits; code reads the plan's names only, an added target is never read
- W-598LOQ / W-586LOQ / universality: fit -- `not_looked` read for blankness only; my decode of the added texts finds none of the DoD (d) words and no `covered` (control: `password` in deep-look.md, 2 hits); target kinds open
- bookkeeping cost and extra turns: fit_with_fixes -- one list per plan, one account per tester, at most one return per stage on a miss; the misses the plan invites cost turns without guiding the fix (F6)
- N2 main measure readable from rows: fit_with_fixes -- checker rows name their target (part_scope); the executor's `done` rows are per action, not per look (F8)
- stage-text deltas minimal and spreading: fit_with_fixes -- deltas minimal (+9 B slot each, one home of 1287 B, my decode); part_scope does tell a checker to spread (breadth first, furthest behind its share), but the measured pull to one target (deep-look's mission) is left standing (F1), the checker cannot see the executor's account (F2), and multi-page checkers are not asked to keep the block current (F3)
- Q12 one road: fit -- run and next reach `runner.gate` -> `Gates[pred]` and `Slots`/`CheckSlots`; `view` serves `status`, `wait` and next's end; no language, project or case branch; routes from the table
- factory node (`project differs:` / `free agent:`): fit -- both answered in 1.4
- Q10 VARIETY: fit -- unknown target kind -> planner's words; unknown weight word -> T1 return (the factory's own form, AR-1 closed vocabulary); unreadable list or account -> a problem, then a debt; no new stop or person question. AR naming: F11
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- none found for the fence reader: `grep -rn '"```' --include=*.go factory/tools` 0 (no fenced-block reader in Go; control: `grep -rn fence -i` finds knowledge.go's printer only); leftNotes' work.json read is unnamed (F13)
- CODE QUALITY: fit -- targetProblems about 25 lines, nesting 2; gateWork, gateCheck, view grow by a few lines each
- tests (Q5): fit_with_fixes -- tests 1-4, 6, 7 kill; two duplicate rows, test 5 kills nothing test 1 does not, one source comment (F10)
- class completeness: the class "a pass-level focus or text that narrows a tester to one target" walked over the craft pages (`grep -n -i -w 'mission\|charter\|focus' factory/craft/*.md`: deep-look.md only carries a mission; the rest are input focus) and the checker's own texts (free_check, feed_first, feed_next): deep-look's mission (F1) and feed_next's "keep its end current" (F3) are in the round; the sibling of F9 (T3 `over` lacks plan.json today) is named there
- probe: none -- plan gate, no code yet

## Findings

F1 (blocks, recon). E7 and 1.3: "deep-look.md unchanged: its mission is one look's, the list is the scope's". The checkers read it as the whole pass's mission, and it was the measured narrowing. Input: n7-14 `checks/1.md` line 3 "Mission: break the reset flow the way the world does ..."; n7-15 `checks/1.md` line 3 "Mission: break the reset flow the way a user's world does ...". Both are deep-look checkers, and in both runs forgot-password was never opened (notes N2.2). Under r1 the same checker gets part_scope and still writes a one-target mission first, so the spread rule and the page pull opposite ways. Fix: part_scope gains one clause, e.g. "A mission you write before your looks covers the whole list, never one target"; E7 restated. This keeps the non-goal (no craft page edit) and the one home.

F2 (blocks, spec). E4 "targets earlier testers added reach it in their files" and part_scope "Where testers worked before you, start where their rows are thinnest". The checker brief never names `work.json`. free_check gives `%(results)s in this folder`, which `results()` fills with evidence top folders (`out/`) or the fallback; plan.json and work.json are absent from the free_check text (Grep `work\.json` over assignments.yaml: free_execute and free_final only). Input: the executor accounts `{"target":"the sign-up page","looks":0,"not_looked":"..."}` and adds a target. Checker 1 cannot weigh by those counts and never learns of the addition. n7-14/15 checkers read the first tester's `out/` (line 3 above), and `work.json` appears 0 times in their files (control: `evidence` 5). Fix: the free_check part_account row names `%(task)s/work.json` `targets` and the earlier checkers' blocks as where earlier accounts are. That row is the checker-only text, so the one home stays.

F3 (fix). Step 4, part_account (free_check) says "Write it last ... after what you left unlooked". feed_next (unchanged) asks, on every later page, "Add the rows ... and keep its end, what you left unlooked and why, current", and it does not name the block. Input: a 3-page checker writes the block after page 1 with X `not_looked`, then looks at X on page 2. The last block still says not looked, and T3 passes. The final and the F5 print then name X unchecked to the person. Fix: the free_check part_account row says "keep it current after each page".

F4 (fix). 1.1 says "A plan without the field gets today's briefs and gates byte for byte". Section 8 and E5 say part_unmade's clause is unconditional. An old record's free_final brief changes. Restate 1.1: "executor and checker briefs".

F5 (fix). 1.6 and E3 say "`targets` on route `answer` -> not read". `readPlan`'s `mustList` adds `"`targets` must be a list"` to `Malformed`, and `checkPlan` appends `p.Malformed` on every route. Input: `{"route":"answer","targets":"none",...}` -> a T1 problem and a return. This matches today's `actions`/`checks`, so say it ("a non-list is refused on every route, as `actions`"), or scope it.

F6 (fix). The plan's entry key is `name` and the account's is `target`. No problem text names the account's key or the number form. Input: work.json `"targets":[{"name":"the login page","looks":"1"}]` -> "target 'the login page' of the plan has no looks and no `not_looked` reason". The tester did look, the return does not say what is wrong, and a debt follows. Fix: the per-target problem names the form: "no entry with `target` 'X' and `looks` a number of 1 or more, or a `not_looked` reason".

F7 (fix; fork F6 is the Lead's). The proposed calibration row counts listed targets, account entries and debts, which the gate holds by construction. COORDINATOR (Cost of a mechanism) says a row counts only "when it reads that mechanism's own failure". The leak the gate cannot see is `looks` with no row naming the target (1.6) and a list short of the request's scope. Fix: the row counts targets whose `looks` >= 1 have no row naming them, and the calibrating agent judges each list against `request.md` (as K18 does). Section 6 names the row in `gate:T1`-`T3` `detector`.

F8 (fix). N2 item (2) says "looks per target per tester, counted from rows (`work.json` `done` with evidence ...)". free_execute's `done` is one entry per plan action, with a one-sentence `result`. Input: one `done` entry "tested sign-in and sign-out" with 2 evidence files gives an executor share N2 cannot compute. Fix: N2 states the executor's unit (an evidence file or a `done` entry naming the target) and how it counts an entry that names two targets or none.

F9 (fix). gate-rules.yaml T2 `over: ["work.json"]`: after step 1, T2 also reads plan.json, so add it (T1 lists `plan.json`). Sibling: T3 already reads plan.json and lists only `checks/<n>.md`; fix both in step 8. The 1.5 class "xref" for T2-b/T3-b against the rule's `class: presence` should be said in step 8: kept, or changed.

F10 (fix; tests, weakest first). (a) Test 5 (run_test debt rows) repeats `TestLeftoversAreDebtsAndDroppedRows` (run_test.go, nowork). With one `gateWork`, no mutant survives test 1 and dies there, at a subprocess world: cut. (b) Test 2 "one target, main" -> "" duplicates the row "valid" (gates_test.go TestCheckPlan) once `base()` gains one main target: cut. (c) Test 1 "T2 every target" duplicates "T2 valid, evidence with #x cut" (TestGates) after step 9: cut. (d) TestCheckPlan's source comment ("Expected texts are stages.py's at fd35e9c") gains this spec for (22)-(26). (e) Step 9: "T2 not_done only" needs the account in its work.json, not a plan field.

F11 (fix). Q10: 1.2 and DoD (g) name RULES headings, not frame ids. The commit names AR-2 (role judges targets; debt with a door at exit), AR-23 (the `targets` never-empty guard; `not_looked` as the per-target empty outcome) and AR-1. For AR-1, say why `main`/`ordinary` are Go consts beside the data text and not a row (precedent: `final message` in gateSave).

F12 (fix). part_scope names the `red-analysis` page. The checker brief gives no pages folder (free_check has none; only part_exec_pages names `%(task)s/pages/<page id>.md`). RULES Contracts: "A path a role needs is given to it". Fix: name `%(task)s/pages/red-analysis.md` (a `task` slot on part_scope).

F13 (fix). Step 3 leftNotes reads work.json and checks. Name the readers: `readObject` (as gateWork and save.go `workFacts`) and `readRecord` + `blockAccount`, so no third parse of work.json appears.

## Seam and class notes

- L-498LOQ (`afterGate` past a failing gate row) must keep E5: a T1 gate row is not re-run for an old plan.
- Stale base: `base e3f53f94 is origin/main: no` -- local `origin/main` 6037c68a is an ancestor, 687 commits behind; not fetched (estimate, not verified against the remote).
- Old-world end print: `not done:` lines now print for old `work` records with no save.json. This is deliberate (F5 A), not a regression.

## Spot-checks

- Old world, both roads: `next.go::gateHanded` and `run.go::stageGroups` -> `r.gate` -> `r.problems` -> `Gates[pred]`. Briefs go through `r.brief` -> `Slots`/`CheckSlots`, and a no-resume page launch gets brief + said + feed_next (`feed.go::pageText`), so part_scope reaches every page on both roads.
- `RenderBrief` is single-pass, so a target name holding `%(x)s` is not re-rendered. `FindAssignment(items, "part_scope", "")` falls back to the null-stage row.
- `view` prints only at done, dead_end and stopped, and reads save.json by `readObject`. Checker k+1 starts after group k's gate row (`stageGroups`), so "thinnest rows" is answerable for checkers, given F2.
- Anchors (scratch decode): line A, `` `checks` names the independent checkers ``, both `%(page)s` anchors and the part_unmade line are each found once in assignments.yaml. Decoded sizes: B 188, E 424, part_scope 1287, part_account 198/244 B.
- Stubs: `tests_product\": false, ` gives 12 (answer, ask, sleep 0); `gates/ok` gives 10 stubs and gates_test 2. Every free_check stub copies `checks/1.md` for every group.

## Trail

- Read: spec r1 + 11, brief, relay, RULES (Minimal code, Contracts, Writing code, Universality, One action, Continuity), frame spec AR-1..AR-3 list, COORDINATOR Cost of a mechanism, calibration K18. Code: gates.go whole; brief.go whole; run.go 141-200, 352-370, 560-680; next.go 24-60, 147-260; feed.go 1-80; state.go 330-445; rows FindAssignment, RenderBrief, walkFreeBriefs, TestPartRows, TestGoldenBriefs; free brief_test sealed, TestFragmentSlotsEqualGolden; gates_test TestCheckPlan base, TestGates rows. Data: assignments.yaml free rows and parts, gate-rules T1-T4, free-stages.yaml, mechanisms.json gate rows. Fixtures: ok/rec, stubs. Pages: deep-look.md.
- Rerun: `go test ./tools/free/ -run 'TestGates|TestCheckPlan|TestFragmentSlotsEqualGolden'` -> `ok factory/tools/free 0.368s`; `go test ./tools/rows/ -run 'TestGoldenBriefs|TestPartRows'` -> `ok factory/tools/rows 0.008s`.
- n7 records: `grep -n -i mission .../n7-1[45]/.../checks/[12].md` -> two "Mission: break the reset flow" lines (F1); `grep -c -i work\.json` over the n7-14..16 checks files -> 0 each (control `evidence` -> 5) (F2).
- Scratch: `/tmp/claude-0/s/381213511738/scratchpad/t-10426LOQ-1` (empty; the decode ran inline from the spec lines).
- Not run: walk, size_ratchet, full sets (CI's; plan gate).
