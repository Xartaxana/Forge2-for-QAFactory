# Spec: whole-scope look -- the plan lists the scope's targets, testers cover them breadth first, accounts close by the list (L-500LOQ, W-631LOQ, W-632LOQ)

Designer draft r1, t-10425LOQ, 17.12.2026, for Lead acceptance. Brief: `forge/specs/20261217-whole-scope-look-brief.md`. Owner's words, verbatim carrier `forge/specs/recon/20261217-whole-scope-look-relay.md`: W-631LOQ (the problem), W-632LOQ (go-ahead; the plan is the minimum, deeper is no problem), the four approved rules. W-598LOQ: code judges no reason. W-586LOQ: not tuned to the seeded defects.

Manifest lines: `designer: forge/specs/20261217-whole-scope-look-spec.md` (once accepted). `manifest-skip: carry -- a design node; no old-forge card carries it`. The spec runs on each fork's recommendation (section 7).

## 1. Frame

### 1.1 What changes

The planner writes `targets` in `plan.json` (the parts of the request's scope in this product, each `main` or `ordinary`, exactly one `main`); T1 gains (22)-(26) on routes with later stages. The breadth/share/account rule has ONE home, data row `part_scope`, rendered by code into the executor's and every checker's brief with the plan's list and a per-stage `part_account` (work.json field `targets`; a closing ```targets block in `checks/<n>.md`). T2 and T3 gain one form check: each plan target has an account entry with looks >= 1 or a non-blank `not_looked`; leftovers go as today (one return, then a debt row) -- never a block. Code never reads an added target. A plan without the field gets today's briefs and gates byte for byte. Both roads use `Slots`/`CheckSlots` and `runner.gate`. With no final stage, the end print lists the not-looked entries (F5).

### 1.2 Invariants touched (factory/RULES.md; frame spec section 1)

| invariant (RULES heading: line) | where kept | change check (DoD) |
|---|---|---|
| Minimal code: the gate boundary (presence and links, never sufficiency) | (22)-(26), T2-b, T3-b check presence and name match; a reason's truth, the list's sufficiency, shares: not read | N1 tests 1-3; DoD (a) |
| Contracts: a required field has a producer in the role's permitted set | planner writes `plan.json`, executor `work.json`, checker `checks/<n>.md` (its own folder); the texts ask in the same commit | DoD (c) |
| Contracts: no phrase-list detector | code triggers on fields, a number and a fence line; `not_looked` text is never read for meaning | N1 test 1 row "any reason passes" |
| Refusals and doors | each problem names the target and the move ("look at it, or write why not") in the refused party's own file | N1 tests 1, 4 |
| Universality: open variety is a role's judgment | target kinds (screen, call, command, report section) are the planner's; code reads names only | 1.3 axis 2 |
| Universality: a story in flight is never refused for an earlier artifact lacking a new field | `TargetsSet` false -> no check, no part, no print | N1 test 1 row "plan before the update"; E5 |
| Universality: project differs / free agent | 1.4 | critic walks 1.4 |
| Continuity: field read has a producer, field produced has a reader | `targets`: planner -> T1, briefs, T2/T3, end print; account: executor/checkers -> T2/T3, final stage, end print | DoD (c) |
| Continuity: required list declares its empty outcome | `targets`: never empty on later routes, guard (22); per target the null outcome is `not_looked` with why | N1 tests 2, 1 |
| Continuity: a gate does not decide on an unknown | unreadable list or account -> a problem, never a pass | N1 test 1 |
| Identity and evidence: "covered" never written where "ran" is meant | the field is `looks` (a count the tester states), never `covered`; N2 reads rows | DoD (d) |
| One action, one way: one reader per fact | `readTargets`, `accountEntries`, `blockAccount` read for T2, T3 and the end print; one home `part_scope` | N1 tests 4-6 |
| One action, one way: a change finds its twins | T2/T3 twins, both roads, analogs in 10.4 | report |
| Writing code: stdlib, data in JSON syntax, function bound | helpers keep `checkPlan`, `gateWork`, `gateCheck`, `readPlan`, `view` under the bound | ci:go-crap, go-cognitive |
| Writing code: text read at every stage is added tersely | deltas in 4.1 step 4, byte sizes stated | DoD (e) |
| Changing the factory: invariants named; producer and readers in one commit | N1 is one commit | DoD (g) |

### 1.3 Variety walk (frame spec section 1)

axis 1: none -- no project command or language is read. axis 2: held by role -- a target is any part of a product (a screen, a server call, a CLI command, a role, a scenario, a report section); the planner names them, no code reads the kind; unknown kind -> the planner names it in words. axes 3, 4: none. axis 5: held by role -- the scope comes from her words and the product, read by the planner; her named priority is the weight. axis 6: none -- the list and accounts live in the package's free record, never a project document or place. axis 7: none -- a target the stand cannot reach is `not looked` with why. axis 8: none -- both roads use one brief maker and one gate. axis 9: none -- no stop or person question is added; T1's new problems join its one return and its existing dead end; T2/T3 leftovers stay debts. axis 10: held by key -- package text English; names in any language compared by `strings.EqualFold` (Unicode folding), no phrase list. axis 11: held by role -- groups stay the planner's; every checker accounts for the whole list. axis 12: none. axis 13: none.

### 1.4 `project differs:` and `free agent:`

- `project differs:` `targets`, the account field, the ```targets block, the problem texts: `n/a -- package-internal` (the free record's forms, read by the stages and the gates, never a project file). What the targets are is the project's product: the performer finds it (planner from the request and product; testers add what they meet); her named priority is read from her words.
- `free agent:` worse than a free agent? No: a free agent told "half on the main part, the rest shared, say what you skipped" does the same; the factory adds a list before the first action and an account code can see. Cost: a short list from the planner, one account per tester, at most one return turn per T1/T2/T3 stage on a miss. Outside a flow: the free request's own stages, on both roads (N1 tests 4, 5).

### 1.5 Owners and classes of the checks added or altered

| check | owner | class |
|---|---|---|
| (22) `targets` non-empty on a later route | intent (W-631LOQ, W-632LOQ) | presence |
| (23) each target has a non-blank `name` | data (code) | shape |
| (24) `weight` is `main` or `ordinary` | data (code) | shape |
| (25) no name twice (trim, case-fold) | data (code) | shape |
| (26) exactly one `main` | intent (W-631LOQ: one of them most important); which one: planner's judgment | shape |
| T2-a / T3-a the account readable as a list | data (code) | presence |
| T2-b / T3-b each plan target: looks >= 1 or non-blank `not_looked` | intent (W-632LOQ: the plan is the minimum) | xref |
| plan list unreadable at T2/T3 -> problem | data (code) | safety (never a pass) |
| a reason's truth, the list's sufficiency, shares, depth | judgment: the testers, the final stage (its item 1), the Lead in N2 (P27) | judgment, no code |

### 1.6 Direction of error and adversarial inputs (T2/T3 move from "file exists" to an account check)

- A name paraphrased in an account reads as missing: one return turn naming the target exactly, then a debt line; never a silent pass.
- A lazy `not_looked` reason passes code (W-598LOQ); the final stage judges each reason of a look left unmade (free_final item 1, unchanged) and N2 reads it.
- `looks: 5` with no rows passes code; N2's main measure is read from rows, never from `looks`.
- An unreadable list or account at T2/T3 -> a problem. An old plan (no field) -> no check, as today.
- Adversarial: `"looks": "2"`, `0.5`, `-1`, `null` -> not >= 1, needs a reason; `"not_looked": "  "` -> missing; `" The X "` vs plan `the x` -> matches; account `null`, `{}`, `"x"` -> T2-a/T3-a; two ```targets blocks -> the last counts; an unclosed block or invalid JSON -> T3-a; plan weight `"MAIN"` -> (24); `"Main"`/`"main "` names twice -> (25); a target only in the account -> ignored; `targets` on route `answer` -> not read.

## 2. Brief rules -> spec items

| rule | spec item |
|---|---|
| 1 | step 4 lines B, E; `part_scope` "added"; (22)-(26) |
| 2 | `part_scope` bullet 1 |
| 3 | `part_scope` bullet 2 |
| 4 | `part_scope` bullets 3-4; `part_account`; `part_unmade`; F5 |
| 5 | `part_scope` sentence 2; code ignores added targets; DoD (d) |
| 6 | T2-b, T3-b, (22)-(26); 1.5 |
| 7 | DoD (d); step 4 sizes; 1.3 axis 2 |
| 8 | `part_scope` (F1); the planner's list duty stays in free_plan |

## 3. Edges (each with its decision and invariant; both worlds: an old record without a list, a new record)

| # | edge | decision | invariant |
|---|---|---|---|
| E1 | one-target scope | a list of one; it is `main`; shares give it every look; the account has one entry | never-empty list with its guard |
| E2 | route without a checker (`work`) | T1 requires the list (F3); the executor holds it alone; T2 checks its account; not-looked reach the person by the end print (F5) and its last reply | one rule on every route with a tester (one road) |
| E3 | the answer route | `targets` not read ((22)-(26) on later routes only, as (6), (7)); no tester stage; the plan text already makes the planner say what the answer leaves unchecked | a mechanism one route needs limits its demands to that route |
| E4 | who holds the list for a checker | the same plan list: code checks each checker against the plan's targets; the text makes it start where earlier rows are thinnest against the shares; targets earlier testers added reach it in their files (text, not code) | one source of the list |
| E5 | a plan written before the update (no list) | new world: as specified. Old world: T1 not run again (`run.go::afterGate`, unchanged); `TargetsSet` false -> `scope` slot "" (executor and checker texts byte-equal to today's), T2/T3 add nothing, no `not looked` print; the `part_unmade` clause reads an absent field (no-op). A `retry` after a T1 dead end relaunches the planner on the new text, whose plan T1 gates | a story in flight is never refused for an earlier artifact lacking a new field |
| E6 | the led road (`free next`) | same: `next.go::next` -> `newRunner` -> `gateHanded` -> `runner.gate` -> `Gates[...]`; briefs via `Slots`/`CheckSlots`; N1 test 4 | one action, one way |
| E7 | tests_product; deep-look's mission and "left unwalked" | independent: (19)-(21) unchanged; the list is required whatever the answer (F3). deep-look.md unchanged: its mission is one look's, the list is the scope's; its "left unwalked" is written per target in the account and in its own prose | one home; non-goal (no craft page edit) |
| E8 | a checker's record is markdown | F2 (A): a closing ```targets block holding a JSON list, read by `blockAccount`; the rows stay prose | form only, no phrase list |
| E9 | an added target | never a problem: code reads only the plan's names; the text says it is added and looked at | floor, not fence (W-632LOQ) |
| E10 | a target named twice | in the plan: (25); in an account: no problem, any satisfying entry counts | gate holds only what depends on it |
| E11 | an empty list on a route that needs one | (22); `null` and absent the same; a non-list adds "`targets` must be a list" (readPlan's Malformed) | a gate does not decide on an unknown |
| E12 | a list too long for the stage | no cap and no time budget; an unreached target is `not_looked` with why; an omitted one is a T2/T3 problem, then a debt line: never silence | every required list declares its null outcome |
| E13 | the plan's list unreadable at T2/T3 | a problem naming plan.json, never a pass | a gate does not decide on an unknown |
| E14 | the person goes on without a checker or the final | that stage's gate does not run; part_without names its pages unchecked (unchanged); with no `save.json` the end print lists the accounts' not-looked entries (F5) | unknown never shown as passed |

## 4. Nodes

### 4.1 N1 builder: list, T1-T3, one home, briefs, end print (one commit)

owns: `factory/tools/free/gates.go`, `gates_test.go`, `brief.go`, `brief_test.go`, `state.go`, `state_test.go`, `run_test.go`, `next_test.go`, `save_test.go` (fixtures only), `factory/tools/free/testdata/gates/ok/rec/{plan.json,work.json,checks/1.md,checks/2.md}`, `factory/tools/free/testdata/stub/*.json`, `factory/data/assignments.yaml` (rows named in step 4), `factory/data/gate-rules.yaml` (T2, T3 `debt`/`door`), `factory/tools/rows/testdata/briefs/{golden.json,amend-rows.txt,record/plan.json}`, `factory/tools/rows/brief_test.go` (comment), `forge/mechanisms.json` (rows gate:T1, gate:T2, gate:T3).
given: `factory/RULES.md` whole, this spec, the brief. Edit JSON data with the Edit tool (texts below are decoded: write `"` as `\"`, a line break as `\n`); never a heredoc or sed.

Steps:

1. `free/gates.go`:
   - `type Target struct{ Name, Weight string }`; consts `weightMain = "main"`, `weightOrdinary = "ordinary"`. `Plan` gains `Targets []Target`, `TargetsSet bool` (comment: the request's scope in this product, W-631LOQ; Set false when absent or null: a plan written before the list existed).
   - `readPlan`: `mustList(hasTargets, m["targets"], "`targets`")`; `pl.Targets, pl.TargetsSet = readTargets(m["targets"])`; `readTargets(v any)`: set = `v != nil`; per element of `list(v)`, `Target{strings.TrimSpace(str(obj(e)["name"])), str(obj(e)["weight"])}` (a non-object: blank name). `sameTarget(a, b)` = `strings.EqualFold` of both trimmed.
   - `targetProblems(p Plan, onLater bool) []string`, comment `// (22)-(26): the plan's list of the request's scope, one main (W-631LOQ); what the targets are is the planner's (W-598LOQ).` Not `onLater` -> nil. No targets -> only (22) `route %s needs `targets`: the parts of the request's scope in this product, one of them main`. Else per target i (1-based): blank name -> (23) `target %d needs `name`: the part of the request's scope it is`; `sameTarget` an earlier one -> (25) `target %s is named twice`; weight not exactly main/ordinary -> (24) `target %s: `weight` is main or ordinary` (blank name: `#i`); then mains != 1 -> (26) ``` `targets` has %d main targets: exactly one is main```. Names via `pyq`. `checkPlan`: one line `out = append(out, targetProblems(p, known && later[p.Route])...)` after `testingProblems`; comment (1)-(17), (19)-(26).
   - One account reader for T2, T3 and the end print: `accountEntries(v any) ([]map[string]any, bool)` (ok when a list; non-objects skipped); `looked(e)` (`looks` a JSON number >= 1); `accounted(es, name)` (an entry `sameTarget` with `looked` or non-blank `not_looked`); `blockAccount(md []byte) any`: lines ("\r" trimmed), the LAST line whose `TrimSpace` is "```targets" up to the next "```" line, `json.Unmarshal` of the lines between; none, unclosed or invalid -> nil.
   - `accountProblems(p Plan, planName string, account any, file, missing string) []string`, comment `// T2-b/T3-b: each plan target has looks or a not_looked reason in the stage's account (W-632LOQ); the reason is never judged (W-598LOQ); a target only in the account is never read.` `!p.TargetsSet` -> nil. No targets -> ``` `%s` holds `targets` that are no list of targets, so no account can be read against it``` (plan). Not a list -> ``` `%s` has %s: the account of each target of the plan, with its looks or why it was not looked at``` (file, missing). Per non-blank plan name not `accounted` -> ``` target %s of the plan has no looks and no `not_looked` reason in `%s`: look at it, or write why not```.
   - `gateWork`: then `readPlan`; its problem appended, else `accountProblems(pl, shown(plan.json), doc["targets"], name, "no `targets` list")`. `gateCheck`: `b, p, _ := readRecord(...)`; p appended, else `accountProblems(pl, shown(plan.json), blockAccount(b), shown(checks/k.md), "no closing ```targets block holding a JSON list")`. Helpers where the function bound needs them.
2. `free/brief.go`: `executor()` and `checker(n)` set `f.out["scope"] = f.scope(acct)` with `acct` `{"task": f.rec.Rel}` (executor) or plus `"id": strconv.Itoa(n)` (checker; `RenderBrief` refuses an unused slot). `func (f *fill) scope(acct map[string]string) string`, comment `// the one home of the whole-scope rule (W-631LOQ, W-632LOQ); "" for a plan with no list.`: no `TargetsSet` or no targets -> ""; lines `"- " + t.Name + ": " + t.Weight` joined by "\n"; `f.part("part_scope", "", {"targets": lines, "account": f.part("part_account", f.id, acct)})`.
3. `free/state.go::view` (F5 A): after `endNotes`, when `doc == nil` (no save.json), `leftNotes(s, rec, p)`: per work.json `not_done` entry `not done: <what> -- <why>`; with `TargetsSet`, per account entry not `looked`: `not looked by the executor: <target> -- <not_looked>`, and per readable `checks/k.md` block `not looked by checker <k>: ...`. Nothing judged; an unreadable file prints nothing (its debt stands).
4. `factory/data/assignments.yaml` (sizes are decoded bytes, estimate; DoD (c) prints the exact ones):
   - performer `free_plan`: after line A ` "tests_product": <true or false: does the request ask to test or check a product>,` + `\n` insert line B (about 175 B):
     ` "targets": [{"name": "<a part of what the request covers in this product: a screen, a server call, a command, a role, a scenario, a report section>", "weight": "main | ordinary"}],` + `\n`
     and right before the bytes `` `checks` names the independent checkers `` insert E (about 440 B):
     `` `targets` is the scope the request names, part by part, as this product has it: every part the request covers, not only the first one met; a scope of one part is one target. Exactly one is `main`: the part the person named as mattering most, else the one the request leans on most; the rest are `ordinary`. Name each so a tester can find it. The list is the least the testers look at, never a limit: they add what they find. `` + `\n`
   - performer `free_execute`: `%(page)s\n\n## What this project already knows` -> `%(page)s\n\n%(scope)s## What this project already knows` (+9 B).
   - performer `free_check`: `%(page)s\n\n## What you do` -> `%(page)s\n\n%(scope)s## What you do` (+9 B).
   - `part_unmade` (free_final), first line: `The looks the checkers left unmade, with their reasons: the end of each checker's file.` -> `The looks the checkers left unmade, with their reasons: the end of each checker's file, and the executor's targets not looked, in `targets` of `work.json`.` (+58 B).
   - new row `{"kind": "part_scope", "stage": null, "text": ...}` after `part_exec_pages` (about 1,330 B), text:
     `## The request's targets\n\nThe plan lists the parts of the request's scope in this product, each with its weight:\n%(targets)s\n\nThe list is the least you look at, never a limit. A target you meet on the way is added and looked at; going deeper than the list asks is free once every target has had its first look. Each look you write down names its target.\n- Breadth first: every target gets its first look before any target gets a second. A finding you are in the middle of is finished first, narrowed down as the `red-analysis` page says; then you move on.\n- Count looks, not time: the `main` target gets about half of your looks and the others share the rest equally; your next look goes to the target furthest behind its share. Where testers worked before you, start where their rows are thinnest against these shares. Shares choose the next look; they cap nothing.\n- Your account closes by the list and the targets you added: each with the number of your looks at it, or not looked and why. A target you gave no look is not looked, even where you expect it to behave like another: "the same there" is no look. A target you did not reach is written not looked, with why; none is left out. %(account)s\n- When you finish, your last reply names each target you did not look at, with why.\n\n`
   - new row `part_account`, stage `free_execute` (about 230 B): `` Write it in `%(task)s/work.json` beside `done`: "targets": [{"target": "<the name as listed, or one you added>", "looks": <the number of your looks at it>, "not_looked": "<why, when it got none>"}]. ``
   - new row `part_account`, stage `free_check` (about 270 B): `` Write it last in `%(task)s/checks/%(id)s.md`, after what you left unlooked, as this block:\n```targets\n[{"target": "<the name as listed, or one you added>", "looks": <the number of your looks at it>, "not_looked": "<why, when it got none>"}]\n``` ``
   Nothing else changes. With a list, an executor or checker brief grows by about 1.6 KB; without one, by 0 B.
5. `rows/testdata/briefs/amend-rows.txt`: add lines `part_scope`, `part_account`.
6. `rows/testdata/briefs/golden.json`: the 3 free_plan `want`s change in exactly the two places of step 4; `unmade with said blocks`, `unmade without said blocks`, `FINAL` change in the one place; `EXECUTE` (3 cases) and `CHECK_K` (2) gain slot `"scope": [{"text": ""}]`, `want` byte-equal; new cases `scope, executor` (part_scope, slots `targets` "- sign-in: main\n- sign-out: ordinary", `account` = part `part_account`/`free_execute` with `task` ".task") and `scope, checker` (same with `part_account`/`free_check`, `task` ".task", `id` "1"). `rows/brief_test.go` comment over `TestGoldenBriefs` gains: free_execute, free_check, free_final and the scope cases carry spec 20261217-whole-scope-look's edits.
7. `rows/testdata/briefs/record/plan.json` gains `"targets": [{"name": "sign-in", "weight": "main"}, {"name": "sign-out", "weight": "ordinary"}]`.
8. `factory/data/gate-rules.yaml`: T2 `debt` -> `The record of the work must list what was done with evidence that exists, or what was not done and why, and account for each target of the plan: its looks, or why it was not looked at.`; T2 `door` gains `; add each missing target to targets with its looks or why it was not looked at`. T3 `debt` -> `Each checker must leave its findings file, not empty, ending with its account of each target of the plan: its looks, or why it was not looked at.`; T3 `door` gains `, and the closing targets block`.
9. Fixtures: `ok/rec/plan.json` gains `"targets":[{"name":"the login page","weight":"main"}]`; `ok/rec/work.json` gains `"targets":[{"target":"the login page","looks":1}]`; `ok/rec/checks/1.md` and `2.md` end with "```targets\n[{\"target\":\"the login page\",\"looks\":1}]\n```\n". The 12 stub plans (Grep `tests_product\\": false, ` -> 12): after those bytes insert `\"targets\": [{\"name\": \"the login page\", \"weight\": \"main\"}], `. Run `go test ./tools/free/ ./tools/rows/` and give the field to every other plan fixture on a later route that now fails with (22) or an account problem (inline plans in gates_test "T1 null lists ...", "T2 not_done only"; any in run_test, next_test, state_test, save_test); name each in the report.
10. `forge/mechanisms.json` as section 6.

test: (strongest first; the builder writes them top down until its test lines reach its code lines)
1. `gates_test.go::TestGates` new rows (ok fixture unless said; X = `the sign-up page`): "T2 every target" -> ""; "T2 target missing" (plan adds X, ordinary) -> `target 'the sign-up page' of the plan has no looks`; "T2 case and spaces" (`" The Login Page "`) -> ""; "T2 any reason passes" (looks 0, `not_looked` "x") -> ""; "T2 looks 0, no reason" and "T2 looks a string" (`"1"`) -> `has no looks`; "T2 added target only" (`[{"target":"other","looks":3}]`) -> names `'the login page'`, never `'other'`; "T2 no account" -> ``has no `targets` list``; "T2 plan before the update" (no `targets` in plan or work.json) -> ""; "T2 plan list not a list" (`"x"`) -> `no list of targets`; "T3 no block", "T3 unclosed block" -> `no closing`; "T3 last block counts" (a first block without the target, a last with it) -> ""; "T3 plan before the update" -> "".
2. `gates_test.go::TestCheckPlan`: `base()` gains `Targets: []Target{{"t", "main"}}, TargetsSet: true`; rows "22 empty, work_checked" and "22 empty, work" (`Checks=nil`) -> ``route <r> needs `targets` ``; "22 not read on answer" (answer "text") -> ""; "23 blank name" -> ``target 1 needs `name` ``; "24 MAIN" -> ``` `weight` is main or ordinary```; "25 twice" (`"T "` beside `"t"`) -> `is named twice`; "26 none main" -> `has 0 main`; "26 two main" -> `has 2 main`; "one target, main" -> "".
3. `TestGates`: "T1 targets a string" -> ``` `targets` must be a list```; "T1 targets null on work" -> ``needs `targets` ``.
4. `next_test.go` (led road): stub `happy` patched so the plan also names X: the T2 return is a second brief (`stage_start` `returned`) holding `'the sign-up page'`, then a `debt` row each for T2 and T3 naming it; no dead end.
5. `run_test.go` (launched road), same patch: debt rows naming X; `status` prints `debt: doing the work: target 'the sign-up page'`.
6. `state_test.go`: a done record without save.json, work.json `not_done` `{"what":"w","why":"y"}` and account `{"target":"t","looks":0,"not_looked":"r"}` -> prints `not done: w -- y` and `not looked by the executor: t -- r`; with save.json neither.
7. `free/brief_test.go::TestFragmentSlotsEqualGolden`: executor `scope` equals golden `scope, executor`, checker 1's `scope, checker`; with `TargetsSet=false` both "". `TestGoldenBriefs`, `TestPartRows` pass with steps 5-6.

### 4.2 N2 measurement (the Lead; after N1 merges)

owns: `measure/runs/20261218-whole-scope/notes.md`, `measure/runs/20261218-whole-scope/series.sh` (new; a copy of `measure/runs/20261217-plan-test-field/series.sh` with ids n7-17, n7-18, n7-19 and its scratch path under the task id). Behaviour is accepted only by these runs (BOOT). Before the start, the owner is told the expected price: about 6-7.5 USD for three runs (estimate, not verified; n7-14..n7-16 cost [private] USD each, notes N2.2).

Per run, each number with its carrier: (1) the list with weights; (2) looks per target per tester, counted from rows (`work.json` `done` with evidence, `checks/<n>.md` rows) beside its `looks`; (3) listed targets with no look and the reason; (4) targets added; (5) gate rows with problems (returns, debts); (6) U-D1, U-D3, U-D4 by `measure/free-path/U3/key.yaml`; (7) cost (per-session max of `stage_session` plus `harness_cost`) and time against five times the free run's price and 760 s. Main measure: the share of listed targets with at least one look with evidence, from rows; also each tester's main-target share. Say what three runs show and do not (no catch rate).

test: N2 notes hold the seven items for each of three runs and the main measure with its carrier; the Lead accepts or returns the change on them.

## 5. Readers of every touched file

The brief's lines, each answered, then the ones the search added.

| file | reader | answer |
|---|---|---|
| assignments.yaml | `factory/START.md` | unchanged: names the file only |
| | `cmd/factory/project.go` | unchanged: reads `part_grant` |
| | `free/free.go` | unchanged: reads the `free` row |
| | `rows/assignments.go`, `rows/package.go`, `rows/walk.go` | unchanged: generic row reading; walk checks performers and feed rows, untouched |
| | tests `collect_test.go`, `exit_check/check_test.go`, `rows/assignments_test.go`, `rows/rows_test.go`, `free/state_test.go` | unchanged (other rows, or generic) |
| | `free/brief_test.go`, `free/run_test.go` | change in N1 tests 7, 5 |
| | `rows/brief_test.go` + `golden.json` + `amend-rows.txt` | change in N1 steps 5, 6 |
| | `forge/archive/reviews/20261215-selfcheck-actions-plan-review.md` | a record, unchanged |
| | `forge/mechanisms.json` row `factory/data/assignments.yaml` | unchanged: protects the file as a whole |
| | `free/brief.go` (`Slots`), `free/run.go`, `free/feed.go`, `free/state.go`, `free/next.go` (render rows) | brief.go changes (step 2); the others render other rows, unchanged |
| gates.go | `free/brief.go` (`Plan`, `routeSets`) | changes for the slot (step 2) |
| | `free/record.go` (`fault`, `maxRecord`) | unchanged |
| | `free/run.go` (`Gates`, `readPlan`, `droppedKnowledge`), `next.go`, `save.go`, `feed.go` | unchanged: `Plan` gains two fields they do not read |
| | `free/state.go` | changes (step 3) |
| next.go | (0 outside) | not touched |
| deep-look.md | `craft-pages.yaml`, `forge/archive/pass3-drafts/20261209-fold2-M-draft.md` | not touched (E7) |
| golden.json | `free/brief_test.go`, `rows/brief_test.go` | change in N1 test 7 and step 6 |
| gate-rules.yaml (added) | `exit_check/check.go`, `pages_check/due.go` (`dueLine` for story rules), `free/run.go::predicate` (predicate only), `rows/package.go`, `rows/walk.go`; tests `exit_check/check_test.go`, `contract_test.go`, `rows/rows_test.go`, `walk_test.go`; `forge/budgets.json`, `forge/tests/test_budgets.py` (rule count), `forge/mechanisms.json` | unchanged: text of two fields, no rule added; Grep `The record of the work|Each checker must leave` -> gate-rules.yaml only |
| state.go (added) | `free.go::status`, `wait` (print `view`) | unchanged callers; prints more lines only with no save.json |
| ok fixtures (added) | `gates_test.go::project`; 10 stubs copy work.json/checks (Grep `gates/ok` -> gates_test 2, 10 stubs) | change in N1 step 9 |
| stubs (added) | stub host of `run_test`, `next_test`, `stub_test` | change in N1 step 9 |
| briefs/record/plan.json (added) | `free/brief_test.go::sealed` | change (step 7); its other tests read no `targets` |
| amend-rows.txt (added) | `rows/brief_test.go::TestPartRows` | change (step 5) |
| mechanisms.json | `forge/tools/size_ratchet.py` | reads the edited rows |
| measure notes (N2, new) | none (a record) | -- |

Blind spots (critic.md, Review form and plan gate), searched over `dispatch.py::READER_ROOTS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`) less `RECORDS` (`forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`), Grep, case-insensitive:
- Pattern `work\.json|checks/|not_looked|unlooked|part_scope` over `.claude/`: 0 (control: `|readers search` added -> critic.md 1); over `.github/`: 0 (control `|all-green` -> ci.yml 2). Over `measure/tools/` with `work\.json|checks/|targets`: seeded.py 2, a function `targets` of the seeded defects, another meaning: unchanged.
- Pattern `work\.json|checks/%d\.md|checks/<n>\.md|not_looked|"targets"` over `factory/`: 44 hits in 18 files, all in the table (save.go reads `learned` only: unchanged).
- Transitive: `Plan` consumers (run, next, state, save, feed, brief) unchanged but brief.go and state.go; `view` consumers `status`, `wait`.
- A pinned VALUE changed: the part_unmade first line (golden 2 cases + FINAL) and the free_plan sentence anchors (golden 3, assignments 1; `measure/free-path/road/stages.py`, the mock, outside READER_ROOTS, unchanged by design as in L-497LOQ).
- Short stem: none. Prose out of scope: `forge/specs/20261216-free-stages-plan.md` section 3 (T2, T3 lists) and `forge/FACTORY.md` sections 2-3 (gates check form): records or general, unchanged; this spec carries the new checks.
- Stale base: `base <sha8> is origin/main` -- environment check is outside this role's tools -- a tier with Bash is needed.

## 6. Mechanism rows (forge/mechanisms.json)

- `gate:T1`: `protects` gains "; a plan with later stages lists the request's scope as targets, one main (W-631LOQ)"; `detector` gains "TestCheckPlan (22)-(26)"; `cost` gains "one list per plan".
- `gate:T2`, `gate:T3`: `protects` gains "and each tester accounts for each plan target, looks or a reason (W-632LOQ; never judged, W-598LOQ)"; `cost` gains "at most one return turn, then a debt line"; `detector` gains "TestGates account rows; next_test, run_test debt cases".
- Commit axis block (forge/siblings.md): `axis 1: covered -- one road: run and next reach T1-T3 through runner.gate and the briefs through Slots/CheckSlots; one reader of accounts for T2, T3 and the end print`.

## 7. Forks (questions; the spec runs on each recommendation)

- F1 the one home. (A) data rows `part_scope` (stage null) + `part_account` per stage, rendered by code into the executor's and every checker's brief -- recommended: both receive it whatever pages the planner chose; no craft page or page cap touched; absent list -> nothing rendered. (B) a new craft page code hands every tester: a page outside the planner's choice, statements/criteria rows, counts against "about 3 pages a checker". (C) a section of deep-look.md: reaches only its holder (n7-14/15: one checker), not the executor on non-testing work.
- F2 the checker's machine-readable account. (A) a closing ```targets block in `checks/<n>.md` -- recommended: one file, the final stage already reads "the end of each checker's file", free_check unchanged but the slot. (B) a sidecar `checks/<n>.targets.json`: a second artifact the final text must name. (C) a target column per markdown row counted by code: parses prose tables.
- F3 where the list is required. (A) every route with later stages (`work`, `work_checked`) -- recommended: one rule for every tester (one road); cost a short list on non-testing work. (B) only with `tests_product` true: a branch on the planner's answer; a `false` testing request would skip the floor.
- F4 how many main. (A) exactly one -- recommended: her example and the brief's end state. (B) at least one, mains share half: no carrier asks it.
- F5 not-looked targets where no final stage answers (`work`; the person went on without the final). (A) the end print lists the accounts' not-looked entries and, the same class, work.json's `not_done` rows, only with no save.json -- recommended: today `not_done` on `work` reaches her only if the go-between reads the record (measured: `view` prints no `work.json` field, Read of `state.go::view`). (B) targets only, `not_done` left. (C) no code: the executor's last reply and the go-between (command text "what stayed unchecked").
- F6 the behaviour's detector. (A) one row in `forge/calibration.md` (the Lead's file, in the commit that lands N1): over the window's free records on later routes, listed targets, targets with an account entry with looks per tester, and debts naming a target -- recommended. (B) `detector: none` until N2 shows a leak.
- F7 N2's scope. (A) the three U3 runs the owner approved -- recommended. (B) plus the planner alone on `measure/free-path/route-set/` (about 1.2 USD, estimate from L-497LOQ N2.1) to see lists on non-web requests (universality); needs her word on the extra price.

## 8. Small choices closed by the designer

- Names `targets` (`name`, `weight`), entries `target`, `looks`, `not_looked`, fence word `targets`; `looks`, never `covered`.
- Match by name, trimmed and case-folded, not ids; a paraphrase costs one return turn. Code reads the plan's list only.
- T2/T3 leftovers: one return, then debts; T1's join its one return and dead end.
- `main`/`ordinary` are Go consts: the plan's own form words (as `final message` in `gateSave`).
- `red-analysis` named by id in `part_scope`, as deep-look.md does. The last ```targets block counts.
- `scope` lines: code adds only "- " and ": ". New text avoids "message"; `part_unmade`'s clause is unconditional (old record: no-op).

## 9. DoD

(a) from `factory/`: `go test ./tools/free/ ./tools/rows/` green (the narrow target; full sets on CI); go-test and go-windows green on the PR.
(b) the W1 walk (forge/ci-jobs.json row, run as it says) has no finding on the shipped tree.
(c) one commit, steps 1-10; a one-off script (output in the report) shows assignments.yaml is the base plus exactly step 4 (each anchor once, three new rows) with each changed row's bytes before/after; the same for golden.json's `want`s.
(d) the script also shows the added texts hold none of `\b(form|forms|message|messages|delay|delays|password|inbox)\b` (case-insensitive; positive control: the same pattern over deep-look.md finds `password`) and no `covered`; and Grep `only the listed|look only` over assignments.yaml -> 0 (control: `the first one met` -> 1).
(e) the report states the byte growth of each free brief with a list and without (0).
(f) `python -B forge/tools/size_ratchet.py` green with the edited rows.
(g) the commit names the invariants of 1.2 and how each is kept, the axis block of section 6, the fixtures changed (step 9), and no Cyrillic in `factory/` or the commit text.
(h) N2 notes as 4.2; the change is accepted on them.

## 10. Trail

### 10.1 Read

The brief; the relay; `factory/RULES.md` whole; `forge/specs/20261217-plan-test-field-spec.md` whole; `factory/tools/free/gates.go` whole; `free/brief.go` whole; `free/run.go` (runner, newRunner, problems, gate, planLeft, giveBack, render); `free/next.go::gateHanded`, `hand`, `handOut`, `sendBack`; `free/state.go::view`, `endNotes`, `handed`; `free/save.go::workFacts`; `free/record.go::Open`, `craftFiles`; `free/gates_test.go` (TestCheckPlan, project, TestGates); `free/next_test.go::TestNextReturnsOnceThenDeadEndsDebtsAndDrops`; `free/brief_test.go` (sealed, TestFragmentSlotsEqualGolden); `rows/brief.go::RenderBrief`; `rows/brief_test.go` (TestGoldenBriefs, TestPartRows); `rows/walk.go::walkFreeBriefs`; `pages_check/due.go::dueLine`; `factory/data/assignments.yaml` (free rows and parts); `free-stages.yaml`; `gate-rules.yaml` (T2, T3); `craft-pages.yaml`; `factory/craft/deep-look.md`, `red-analysis.md`; fixtures `testdata/gates/ok/rec/*`, `stub/happy.json`, `rows/testdata/briefs/record/plan.json`, `amend-rows.txt`; `forge/mechanisms.json` (gate rows, assignments row); `forge/FACTORY.md` sections 2-3; `forge/specs/20261216-free-stages-plan.md` (T2-T4 lines); frame spec variety walk; `forge/siblings.md`; `measure/runs/20261217-plan-test-field/notes.md` N2.2, `series.sh`; `forge/tools/dispatch.py::READER_ROOTS`.

### 10.2 Facts added by the designer (Grep or Read; no shell)

- Anchors: Grep `` `checks` names the independent checkers `` -> assignments.yaml 1, golden.json 3; the free_execute, free_check and part_unmade anchors -> 3 lines of assignments.yaml.
- Stub plans: Grep `tests_product\\": false, ` over `testdata/stub` -> 12 files; `gates/ok` -> gates_test 2 and 10 stubs.
- T2-T4 leftovers become debt rows, T1's a dead end: Read `run.go::gate`, `planLeft`; debts print as `debt: <label>: <problem>`: `state.go::endNotes`.
- `view` prints `answer:` from save.json and no work.json field: Read `state.go::view`; the work route has no save.json: comment in `save.go::workFacts`.
- Every craft page is in the record (`pages/<id>.md`): `record.go::craftFiles`.
- `RenderBrief` refuses unfilled or unused slots: `rows/brief.go`; so `part_account` gets `id` only on the checker.
- `wc -c` of this file: not measured (no shell) -- estimate under 40,000 bytes; the Lead runs `wc -c forge/specs/20261217-whole-scope-look-spec.md`.

### 10.3 Contradictions in the brief

- Rule 4 "not-looked targets reach the person in the final answer" against route `work`, which has no final stage: F5.
- Rule 1 "the executor and checkers add what they find" against rule 6 "every listed target": code's list is the plan's; additions are the agents' (small choice).
- Rule 7 "no word about ... a message" against the stage texts' own "final message" idiom: new text avoids the word; the idiom stays.
- The readers list lacks gate-rules.yaml, state.go, the ok fixtures, the stubs, amend-rows.txt and the golden record plan: added in section 5.

### 10.4 Similar (twins and analogs, not widened unless said)

- `not_done` on route `work` reaching the person: same class as E2's not-looked targets; inside N1 by F5 (A).
- Craft pages already asking for what was left unlooked (deep-look, exploration, manual-pass Outcome): kept; the account is per target, their lines per look.
- `part_checkers` (a planner rule nothing holds) and `run.go::afterGate` past a failing gate row (T1-T4): already work-list nodes from L-497LOQ.

## 11. Lead fork rulings (17.12.2026)

F1 (A), F2 (A), F3 (A), F4 (A), F5 (A: the same class as E2, fixed in the round), F6 (A: the Lead adds the calibration row in the commit that lands N1), F7 (A: the three runs she approved; no extra spend without her word). `wc -c` of r1: 39858 (Lead, `wc -c forge/specs/20261217-whole-scope-look-spec.md`).

## 12. Revision r2 (Lead, after plan review t-10426LOQ: forge/specs/reviews/20261217-t-whole-scope-look-plan-review.md)

Where r2 and r1 differ, r2 holds. No architecture change, so no re-review (COORDINATOR, Critic gate).

- F1 (blocking): `part_scope` gains, after "Each look you write down names its target.", the sentence `A mission you write before your looks covers the whole list, never one target.` E7 restated: the deep-look page's mission line is read by a checker as its whole pass's mission (n7-14, n7-15 `checks/1.md`); part_scope's sentence binds that mission to the list; deep-look.md stays unchanged (non-goal).
- F2 (blocking): the `part_account` row of `free_check` gains, before its block, `The accounts before yours are `targets` in `%(task)s/work.json` and the closing blocks of the earlier files in `%(task)s/checks/`; a target they added is on your list too.` (its `task` slot already exists). E4 restated: earlier accounts and added targets reach a checker by these paths (text, not code).
- F3: the same row says `Keep the block current after each page.`
- F4: 1.1 reads "A plan without the field gets today's executor and checker briefs and gates byte for byte; the free_final brief gains the part_unmade clause (a no-op on an old record)."
- F5: a `targets` that is not a list is refused on every route, as `actions` and `checks` are (readPlan's Malformed); (22)-(26) still run on later routes only. 1.6 and E3 read so.
- F6: the per-target problem text is ``target %s of the plan has no entry in `%s` with `target` %s and `looks` a number of 1 or more, or a `not_looked` reason: look at it, or write why not`` (plan name twice via `pyq`, the file between). Test rows of N1 test 1 match on `has no entry in`.
- F7: the calibration row (F6 A) counts, over the window's free records on later routes, (i) account entries with `looks` >= 1 whose target no row of that tester names (`work.json` `done` result or evidence, `checks/<n>.md` rows), and (ii) the calibrating agent's judgment of each plan list against `request.md` (parts of the asked scope missing from the list), as K18 does. The mechanism rows `gate:T1`-`gate:T3` name it in `detector`.
- F8: N2's executor unit: a `done` entry, or an evidence file, whose `result` or path names the target (the Lead reads and attributes); an entry naming two targets counts for each; an entry naming none is reported as unattributed, never spread. A checker's unit: a row of `checks/<n>.md` naming the target.
- F9: step 8 also sets T2 `over` to `["work.json", "plan.json"]` and T3 `over` to `["checks/<n>.md", "plan.json"]` (in the file's own form); both keep `class: presence` (T2-b/T3-b are cross-references of presence; the 1.5 label "xref" is descriptive only).
- F10: cut N1 test 5 (run_test debt rows: `TestLeftoversAreDebtsAndDroppedRows` covers the road), the TestCheckPlan row "one target, main" and the TestGates row "T2 every target"; TestCheckPlan's source comment gains this spec for (22)-(26); step 9's "T2 not_done only" fixture gains the account in its work.json, not a plan field.
- F11: the commit names AR-1 (one reader per fact; `main`/`ordinary` are Go consts as the plan form's own words, precedent `final message` in `gateSave`), AR-2 (the role judges the targets; a leftover is a debt with its door at stage exit) and AR-23 (`targets` never empty on later routes, `not_looked` as each target's empty outcome), beside the RULES headings of 1.2.
- F12: `part_scope` names the page by path: `narrowed down as `%(task)s/pages/red-analysis.md` says` (a `task` slot on part_scope, filled by brief.go like the others).
- F13: step 3 `leftNotes` reads work.json through `readObject` and checks through `readRecord` + `blockAccount`; no new parser.
- Seam: L-498LOQ (`afterGate` past a failing gate row) must keep E5: a T1 gate row is never re-run for an old plan.
