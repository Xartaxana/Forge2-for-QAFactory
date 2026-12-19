# N3 code review (t-10479LOQ): onboarding on the free road, marker, start door, cap

Critic, 19.12.2026. Diff `git -C /home/user/wt/t-10479LOQ diff e16f31dd c3f6141b` (aed652c3 builder, c3f6141b Lead). Spec part B N3 items 1-12, r1-r4; part A section 1; frame axis 13; W-640..W-647LOQ.

## Verdict lines
- N3 diff: blocker -- 4 blocking findings (F1, F2 CI reds; F3 the onboarding request text sends the planner into a T1 refusal; F4 T5 passes references that resolve to nothing); failure_class: capability (F1-F3), spec (F4: the spec's `#k within knowledge` line is silent on `KN-<n>` and `question`)
- tests (Q5): fit_with_fixes -- F7 (3 mutants survive by reading), F8 (a second world, data pins)
- one road: fit -- onboarding reaches the shared mechanisms only through data rows read by capability keys (`onboarding`, `questions_max`, `page` in free-stages.yaml; start row `onboard`); no route, stage or project name in code (`onboardRoute` reads `runs_on` of onboarding rows); every start, tests included, goes through `startRequest`; no bypass in non-test code (Grep below)
- factory node: fit -- spec N3 carries `project differs:` and `free agent:`; the refusal before the first request is the owner's word W-640LOQ, W-641LOQ ("the factory offers to run it": the door is printed)
- VARIETY: fit_with_fixes -- unknown topic ids and outcomes are the role's or a refusal with a door; unreadable store at start goes on (one `unavailable` line); F10: an unreadable rows file makes the T1 route check pass
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F9 (plan-steps loop copied; `saveFacts` doc lies), F3 (12 topic ids in two homes), F5 (two key lists in one brief)
- CODE QUALITY: blocker -- F1, F2 (go-errcheck, go-crap, go-cognitive red on c3f6141b)
- architecture: fit_with_fixes -- F12 (no AR-n named in either commit)
- class completeness: walked the references of onboard.json (`#k`, `KN-<n>`, `question`: only `#k` resolved -> F4), the key-row lists of every text in the onboarding brief (page, performer, r4 F2 -> F5), the refusal doors (start, cap, T5: each opened by a test), the start helpers of both test packages, the T1 route check's read errors (F10)
- ratchets: no ratchet row added or raised; gate rules 7 -> 8 under the unchanged ceiling 50 (`forge/budgets.json` `gate_rules`)
- probe: none -- no runner with `--root` in forge 2 (tool: none yet); the three mutants in F7 are by reading, not run

## Dispatch items
1. start door: answered -- refused before `journal.Start` (`startRequest` is `start`'s first call; `TestStartNeedsOnboarding` counts 0 folders); store error -> goes on silently, `prepare` printed once (`project_test` counts exactly 1); exactly one of the two flags (both rows tested)
2. T5: answered -- each outcome rule and `#k` bounds hold; rows go through `knowledgeRowProblems`; `KN-<n>` and `question` unresolved -> F4
3. marker: answered -- `saveOnboard` writes it after `r.knowledge`; `saveOnce`'s `mayWrite` keeps it off a stopped request; a repeat onboarding gets `ContextWithIDs` (every scope); key rows show no id -> F6
4. cap: answered -- counts `q.Stage == stage`; door text as spec item 5; the filter is untested -> F7a
5. page: answered -- 12 topics, no definition of done, variable names only, meaning of her answer, permission never passes a ban, at most 10 in one turn; key list conflict -> F5; missing exclusion -> F11
6. test worlds: answered -- `begin`, `TestStartRefusalsLedAndStubSteps`, entry `try`, `free_launch_test`, two `project_test` tests call the helper; `freeStart` itself does not (undeclared deviation, accepted: `TestPrefixFallsBackWhenKnowledgeFails` runs on a store that cannot take a marker)
7. duplicates and cuts: answered -- F8, F9

Deviations: `Page` string, `saveFacts` reuse (doc fix in F9), `startRequest` home, `part_exec_pages`/`part_account` rows (needed: `FindAssignment` falls back only to a null-stage row and both kinds have stage rows), direct `saver` call (`ran` -> `predicate` still exercises the `Gates` map line), `stageOf` in run_test, item 13: each accepted.

## Findings
F1 (blocks; CI go-errcheck). `onboard.go::doneProblems` `k, _ := strconv.Atoi(m[2])`; `free_test.go::TestStartNeedsOnboarding` `text, _, _ := rec.read(...)`. Fix: `k, err := strconv.Atoi(m[2]); if m[2] != "" && (err != nil || k > rowsInFile)` -- not `err == nil && k > ...`: Atoi returns ErrRange for `#99999999999999999999`, which today reads as maxInt and is refused, and the `err == nil` form would pass it; in the test, `text, found, err := rec.read(...)` with `t.Fatal` on `err != nil || !found`.

F2 (blocks; CI go-crap, go-cognitive). `rows/free_stages.go::freeRowProblem` cyclomatic 22; `brief.go::(*fill).knowledge` 16. Fix: move the three new cases (`questions_max`, `page`, onboarding place) into `newFieldProblem(row, first, last) string` called after the switch like `tiedPageRowProblem`; move the prefix build (`freeRow` + `proven`) of `knowledge` into `(f *fill) knowledgePrefix() (string, error)`.

F3 (blocks). `assignments.yaml` row `part_onboard_request`: "each with the page learn-project". `learn-project` is an action id of craft-pages.yaml; T1's index is page ids (`run.go` newRunner: `r.index = append(r.index, p.ID)` over `ix.Pages`), so a planner that follows the text writes `"pages":["learn-project"]` and `gates.go::pageProblems` returns "action ... names page \"learn-project\", which is not in the index" on every onboarding. The same sentence lists the 12 topic ids a second time beside `craft/onboarding.md`: a topic added to the page is missing from the planner's targets. Fix: "the targets are the topics of the craft page onboarding, one of them main, the rest ordinary; the actions are the places of the project to read, each with the page onboarding".

F4 (blocks; spec silent, builder chose the open side). `onboard.go::doneProblems` checks only the form of `KN-<n>`; `topicProblems` checks only `question >= 1`. Input on an empty store: `{"topics":[{"id":"about","outcome":"done","rows":["KN-1"]}],"knowledge":[]}` -> T5 passes, `saveOnboard` writes the marker with no row. Witness in tree: `TestGateOnboard` row `valid` cites `KN-3` on a root with no store and passes. `asked` with `question: 7` when one question exists passes the same way. RULES Continuity: an unknown never becomes a pass; code may judge a join. Fix: resolve both references -- `gateOnboard` refuses a `question` n with no `questions/<n>.json` in the record; `run.go::problems` for `OnboardForm` refuses a `KN-<n>` that is no live row of the store (read through the store's reader; an unreadable store -> no check, as T1's leftovers), each with the door "name a row of your brief, or write it in your knowledge list and name it #k".

F5 (fix before merge; spec r4 F2 against N3 item 9). One brief holds two key lists: the performer `free_onboard` allows "stand.name, commands.<name>, or a key of the rows above"; the page asks for `stand.variants.<v>.*` (stands topic), an `areas` key row, and "a key only she can give". First onboarding of a two-part project: following the performer text the stage writes the split as a fact row, no `areas` key exists, and every `area:<name>` row is refused by `Add` as an unknown area. Fix: one list, written the same in the page's Recording line and the performer's key placeholder: "stand.name, stand.variants.<v>.<field>, commands.<name>, areas, or a key a row of your brief carries; anything else, a permission included, is a fact row" (r4 F2, W-647LOQ).

F6 (non-blocking; spec, the Lead rules). `knowledge.ContextWithIDs` prints a key row as `<key>: <clause>` with no id, and its `ids` list skips key rows; the onboarding performer says a covered topic names "KN-n of a row above". A repeat onboarding whose `commands` topic is held by key rows cannot name them and re-writes them. Proposed: (a) the key line carries its id (`KN-<n> <key>: ...`; readers: CLI `applicable`, `host_adapter/testdata/knowledge-applicable.golden`, 3 knowledge_test rows), recommended; (b) the performer text says a topic held by key rows re-cites them as `#k`.

F7 (fix before merge; tests, killing power). By reading, three mutants survive every test: (a) `questionCap` without the `q.Stage != stage` filter (only onboarding questions exist in `TestOnboardCap`'s world); (b) `brief.go::executor` without the `page0` append (no test reads the onboarding brief's `page` slot: the stage would lose its whole craft page); (c) `k > rowsInFile` -> `k >= rowsInFile` (`valid` cites `#1` of 2 rows). Fix: (a) `TestOnboardCap` in one world: 11 asks at `free_execute` pass, then a `free_onboard` stage_start, 10 pass, the 11th is refused (also drops the second world); (b) `TestRepeatOnboardingSeesAll` asserts the `page` slot of the onboarding Slots holds "# Onboarding: getting to know a project once"; (c) row `valid` cites `#2`.

F8 (fix before merge; test budget). `free_test.go` builds a second world `other` only to start on a marked store; `openOthers` prints, never refuses, so `MarkOnboarded(s, ...)` and a plain start on `s` do it. `rows/free_stages_test.go::TestShippedFreeStages` gains pins on shipped values (`QuestionsMax != 10`, `Onboarding`, `Page`) whose behaviour `TestOnboardCap`, the walk row "onboarding page outside the index" and `TestRepeatOnboardingSeesAll` hold: cut them, keep `len 5` and `got[3].GroupsMax`. `TestRepeatOnboardingSeesAll` builds its other-scope rows with the legacy `area` field (both read as `area:`), while the spec row names `stand:local` and `area:admin`: write `"scope"`.

F9 (fix before merge; duplication, names). `save.go::saveOnboard` lines building `steps` from `r.plan.Actions` copy `workFacts`' first loop: one `(r *runner) planSteps()` for both. `saveFacts` now also reads onboard.json and its doc says "save.json's knowledge rows": rename `closingFacts` or fix the doc. `fill.page0` -> `stagePage`.

F10 (non-blocking; VARIETY). `onboard.go::onboardRoute` returns "" when `readRows` fails, so T1 passes route `work` on the onboarding request (or `onboard` on a plain one). Fix: return the error; `problems` already returns `err`.

F11 (non-blocking; item 9). `craft/onboarding.md` lacks "the old factory's mechanism facts (parallel windows, manual walkers, launch probe)" among what is not collected. Fix: add it to the "Never collect a definition of done" line.

F12 (non-blocking; architecture naming). Neither commit names the AR-n it touches. Fix-round commit names AR-9 (start and cap doors), AR-19 (T5 in gate-rules.yaml), AR-27 (store error goes on; F4, F10), AR-11 (onboarding page: one index line in every planner brief), AR-1 (route `onboard` a row).

## Seam and class notes
- `free.go::parse` rewrite keeps value-flag semantics (unknown, repeated, empty value -> usage); `ran` and `fill.knowledge` signatures each have one caller.
- Unreviewable from the dispatch: the builder's `similar:` and `friction:` lines (hand-back not attached whole).
- Mechanical layer requested, not run here: DoD `go run ./cmd/factory rows`, `go run ./cmd/factory pages_check`, `python -B forge/tools/size_ratchet.py`, and the universality job output for item 13.

## Spot-checks
- DoD Grep `knowledge\.(Add|Set|SetAnswer|MarkOnboarded|Onboarded)\(` non-test: `save.go` (MarkOnboarded, Set, Add), `onboard.go` (Onboarded); SetAnswer none; control `knowledge\.(Index)\(` -> 3 hits. Grep -i `knowledge (add|set)\b` over assignments.yaml and craft/ -> 0; control `knowledge applicable` over data -> 1.
- Cyrillic in the `factory/` diff: 0; control forge/FACTORY.md diff: 2; commit messages: 0. CRLF: 0 in new and touched files (repo is LF).
- Live free-start readers outside the owned worlds: `measure/free-path/road/stages.py` is a Python mock (no binary start); `planonly.py` history; host_adapter command text unchanged and the door is printed.
- FACTORY.md cost "5 rows, 10 nonblank lines": counted from free-stages.yaml (10).

## Trail
Read: spec part 2 r1-r4 and N3; RULES.md whole; owner-words 690-699; frame spec section 1 and the four superseded lines; the whole diff (golden.json by +/- lines only). Traced: `onboard.go` all; `free.go` parse/start/startLocked; `ask.go` ask, questionsOf, questionCap; `save.go` save, saveOnboard, saveFile, workFacts, knowledge; `brief.go` slots, roleOf, executor, knowledge; `run.go` newRunner index, problems; `gates.go` readPlan, checkPlan, pageProblems; `knowledge.go` where, ContextWithIDs, Prefix, MarkOnboarded, Onboarded; `keys.go` clause; `rows/assignments.go` FindAssignment; `cmd/factory/project.go` openStore, prepare.
Ran: `go test -count=1 -v -run 'TestGateOnboard|TestStartNeedsOnboarding|TestOnboardRouteSaves|TestRepeatOnboardingSeesAll|TestOnboardCap|TestOnboardRouteCheck' ./tools/free/` -> 6 PASS, `ok factory/tools/free 0.269s`; `git status --porcelain` empty before.
