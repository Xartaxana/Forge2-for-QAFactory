# Re-review 2 t-10388LOQ: NA fix round 2 (68da4563..a1942084, w/t-10388LOQ)

Critic, 17.12.2026. Under re-review: `forge/specs/reviews/20261217-t-10388LOQ-free-na-rereview.md` R1-R4 and the contract.go note (F9 is node NX, a non-goal). Tree: my own clone of /home/user/wt/t-10388LOQ at a1942084 in /tmp/claude-0/s/381213511738/scratchpad/t-10388LOQ-r3. Rules: factory/RULES.md, read whole.

## Earlier findings

- R1: fixed: record_cli_test.go:116-122 (TestRecordFreeSession). `record start --story QA-1 --route bogus --mode live` must exit 1, the text must hold `is not a route of routes.yaml` and `one of story`, and `.light-factory/stories/QA-1/record.yaml` must not exist. The cwd is the project (project_test.go:55 `t.Chdir(project)`), and the path matches storage.go:56. Probe M1 killed it.
- R2: fixed: paths.go:87-101 `WorkRel` is the old collect projectRel moved over. Both collect.go callers (Path :172, Doubt :228) and storage.go:84 (Q7) call it and return its error, so neither gives an empty name. Row: paths_test.go TestWorkRel. Probe M3 killed it. collect_test.go TestWorkRootOutsideProject still passes through collect's own door.
- R3: fixed: storage.go:197-198. `d.rules = f.rules`, then `if !d.Routed()`. `initialize` has one caller (Init, storage.go:187), and `d` is local to it, so setting rules before the refusal leaks nothing.
- R4: fixed: the commit message of a1942084 names Refusals and doors, Delivery and reporting, Continuity between stages, and One action, one way, and says how each is kept. The NX squash half belongs to F9 and is out of scope.
- contract.go note: fixed: contract.go:8-10. The comment now matches the body (ReadSchema for schema, Routes for routes and stages). `grep -rni "free route|free_route|route none"` over record and cmd non-test returns only contract.go:10 (its own positive control) and the Q7 comment at storage.go:81, which is correct there.

## Verdict lines

- overall: fit_with_fixes -- 0 blocking findings; 1 non-blocking fix (D1)
- edge `record start --route bogus` exits 1, names the route ids, writes no record: fit. The row asserts all three. M1 killed it.
- edge WorkRel refuses a work root outside the project at both callers: fit. collect.go:172, :228 and storage.go:84-87 return the WorkRel error. M3 showed the dropped check gives `"", <nil>` (an empty name), and the row catches that.
- edge: the read path's earlier-build text is unchanged: fit. The diff touches only the folder line (storage.go:83-84). The Errorf text is byte-identical.
- edge: Init tests `!d.Routed()`: fit (storage.go:198).
- tests (Q5): fit. M1 and M3 killed, M2 invalid (compile). No new world: 7 lines added to the existing TestRecordFreeSession world and one function in the existing paths_test.go. Every expected value has its source: `one of story` comes from data/routes.yaml (comment at :116), and `.light-factory/stories/QA-1` comes from Marker and storage.go:56. No duplicate row. The outside half of TestWorkRel checks the same refusal text as collect_test.go:186 TestWorkRootOutsideProject, but at a different door (the paths API, which also covers storage.go's caller, unreachable through approvedStore). The collect row also checks that nothing is printed. If budget presses, cut the TestWorkRel outside half first. The commit's red-before claim ("without the Init check the row fails") is confirmed by M1.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- D1 (free/state.go:52-58 is a fourth work-root name builder, not wired to WorkRel). projectRel is gone (grep `projectRel` over factory Go: 0 hits; the same grep finds the name in a review .md, which is the positive control). Routed restatements: grep `routes\[|\.Routed\(\)|rows\.Routes\(` over factory non-test Go turned up the following. story.go:129 is Routed itself. story.go:137 is IsFinal, already behind Routed at :134. story.go:144 (onRoute) is a different predicate: the stage is on the route. free/gates.go:240 checks the free plan's own route list. There are no others. Refusal-text builder: none added. Tokenizer: not touched.
- CODE QUALITY: fit. No function over 60 lines or over 3 nesting levels. No dead branch. No unread result: the `_` that R2 named is gone. gofmt -l and go vet on paths, record and collect are empty. One lying-claim edge is in D1 (the WorkRel doc says "the one printed name").
- one road: fit. The route check reads routes.yaml rows through the contract. No language, project or case is named in code.
- factory node: fit. NA's `project differs: n/a -- package-internal` holds: WorkRel names package paths under the Marker. `free agent:` is unchanged by the fix.
- VARIETY: fit. An unknown route is refused with a door (`--route` and the listed ids). An unknown layout (work root outside the project) is refused with a text and is unreachable through approvedStore. There is no silent default and nothing is handed to a person.
- architecture: fit. Touched: Refusals and doors, Delivery and reporting (one resolver for printed paths), Continuity (the projectRel producer was removed, and both callers were moved to WorkRel in the same commit), One action, one way. All are named in the commit, and twins were walked (collect Path/Doubt, storage Q7, free place: D1).
- seams: fit. paths.go is additive (a new function, nothing reordered). collect.go has a local helper replaced and no exported change.
- ratchets: none touched. CI: no run named, not read.
- hygiene: fit. 0 CR in the 6 files. Cyrillic: 0 in the diff and 0 in the commit message (control: 1 on a Cyrillic word, LC_ALL=C.UTF-8).
- class completeness: walked every `paths.Rel(` site in factory non-test Go (14 hits with tests, 12 call sites non-test). The work-root name builders are collect.go x2, storage.go:84 and free/state.go:52 (D1). Others name other roots: project.go:70 the safe copy, adapter.go:618 the package, grant.go:199 the tool config, install.go:163/168, knowledge.go:63 (Work == Marker check), gates.go:87/337 and ask.go:205 (request folder), collect.go:369 (package file compare). Also walked: every Routed restatement (above) and every initialize caller.
- probe: 3 runs. M1 killed. M2 invalid (unused variable, no mutant ran). M3 killed.

## Findings

D1 (not blocking; DUPLICATION AND CONSISTENCY). paths.go:87-90 documents WorkRel as "the one printed name of a file under the work root". free/state.go:51-58 `place`, however, still builds the same name by hand: `paths.Rel(s.Project, rec.Dir)` with `rec.Dir = filepath.Join(s.Work, "free", id)` and `rec.name = "free/" + id`. That is `WorkRel(s.Project, s.Work, rec.name)` written out, with its own `!in` refusal.

On the builder's claim. "Already fail-closed" is true: state.go:55-57 refuses on `!in`. "Differs" holds only for the refusal text, not for the computation. The text difference also produces two doors for one condition (a work root outside the project): WorkRel says `reinstall with factory install`, and place says `run factory free start from the project whose .light-factory/ holds the record`.

RULES One action, one way: "a helper wired into three of four sites is not adopted". Scenario: a later hole fixed in WorkRel (for example a case-fold or volume edge in how it joins `name`) is fixed for record and collect, and free/state.go keeps the old form.

Fix: export a sentinel from paths (for example `ErrWorkOutside`, returned by WorkRel). place then calls `paths.WorkRel(s.Project, s.Work, rec.name)` and keeps its own door with `errors.Is`. Alternatively, choose one door for both. free/state.go is outside NA owns, so the Lead either widens this round to free/state.go or opens a node (owner: the Lead of t-10388LOQ, free package) with an executor. Not blocking, because both states are unreachable through approvedStore and both fail closed.

## Seam and class notes

- A correction to the earlier verdict's R1 scenario: "then writes" did not hold. M1's output shows that without the Init check, `f.write` -> `validate` -> checkHeader refuses with the Q7 text (`.light-factory/stories/QA-1 names no route of routes.yaml ... factory free start`), so no record is written. The defect R1 named was the wrong refusal class and door (state-class, earlier-build text) on a request-class error. The row catches that through its text check at :117. Its stat check guards a write-before-validate regression that no mutant here could reach. It is cheap and in the same world, so this is not a finding.
- Not in the fix diff: WorkRel's outside refusal door `reinstall with factory install` is inherited from collect (F-b). Its fit as a door the refused role can take was not re-judged here.

## Spot-checks

- Builder's free/state.go:52 claim: read state.go:40-60 (above). Fail-closed is confirmed. "Differs" is partial (D1).
- cwd of the stat row: project_test.go:55 `t.Chdir(project)` inside `installed`, called by `fixture` (project_test.go:75-77).
- collect.go still needs `errors` and `filepath` (the build is green, and the imports are used at :71, :90 and elsewhere).
- Negative greps with their controls: `projectRel` 0 in Go and 1 in .md (control). `free route` hit contract.go:10, so it controls itself. The Cyrillic grep control gave 1.

## Trail

- Read: re-review 1 whole; fix diff whole and commit message; factory/RULES.md whole; record_cli_test.go 95-140; project_test.go 40-80; storage.go 40-57, 60-100, 152-165, 170-206; story.go 120-146; contract.go 1-35; paths.go 84-101; free/state.go 40-70; adapter.go 612-625; grant.go 190-205; project.go 64-76; collect_test.go 178-195.
- `git -C <clone> status --porcelain | wc -l` printed 0 at clone, before M1, after M1, after M2 and after M3.
- Probes (forge/tools/mutate_once.py --root <clone>; each with the runner's own green control):
  - M1: storage.go `return fmt.Errorf("route %q is not a route of routes.yaml` -> `_ = fmt.Errorf(...`, cmd/factory TestRecordFreeSession. FAIL record_cli_test.go:118 with the Q7 text. outcome: killed.
  - M2: paths.go `if !inside {` -> `if false {`, tools/paths TestWorkRel. Build failed with `declared and not used: inside`. outcome: invalid.
  - M3: paths.go `if !inside {` -> `if !inside && false {`, TestWorkRel. FAIL paths_test.go:89 `outside: "", <nil>`. outcome: killed.
- gofmt -l on tools/paths, tools/record, tools/collect and cmd/factory printed nothing. go vet on the three tools packages printed nothing.
- DoD run, clone at a1942084: `cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/record/... ./tools/paths/... ./tools/collect/... ./cmd/factory/`:

```
ok  	factory/tools/record	1.048s
ok  	factory/tools/paths	0.010s
ok  	factory/tools/collect	0.133s
ok  	factory/cmd/factory	0.719s
```
