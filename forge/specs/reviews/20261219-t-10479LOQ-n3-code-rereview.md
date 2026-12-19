# N3 code re-review (t-10479LOQ): fix round F1-F12, rulings r5

Critic, 19.12.2026. Fix diff `git -C /home/user/wt/t-10479LOQ diff c3f6141b dce0249f` (12 files, +166 -84), commit dce0249f. Against: review `20261219-t-10479LOQ-n3-code-review.md` F1-F12; spec part 2 "Revision r5" (F4, F6 rulings); factory/RULES.md.

## Verdict lines
- N3 fix round: fit_with_fixes -- 0 blocking findings; all twelve F-lines fixed; R1 is non-blocking, R2 must be fixed before merge
- tests (Q5): fit -- all three F7 mutants were run through `forge/tools/mutate_once.py --root` and all three were killed; the new F4 rows ("KN absent", "question absent", `valid` citing a live KN-1 and question 2) catch both a "never refuse" and an "always refuse" version of each check, by reading; F8 cuts done; one world per test
- one road: fit -- no route, stage, project or language name added. The F4 check is reached through `problems` by the predicate `OnboardForm` (data: gate-rules.yaml T5 `checks`), not by a stage name
- factory node: fit -- unchanged since the first review. The node's `project differs:` and `free agent:` answers stand; the fix round adds no node
- VARIETY: fit -- an unreadable store skips the KN check (the r5 ruling, same as T1's leftovers); an unreadable rows file is now an error (F10); a missing store reads as empty (`knowledge.go::read`), so a KN on a first onboarding is refused, not passed
- DUPLICATION AND CONSISTENCY: fit -- `planSteps` is now one helper; the KN check reuses `onboardRef`, `readObject` and `knowledge.Line`; the question-presence check reuses `readRecord`, the gates' one reader of record files, under the same `maxRecord` bound `ask` writes to (ask.go writeQuestion). New readers: none found (grepped `questions/` in tools/free: ask.go has the only writer and `questionsOf`)
- CODE QUALITY: fit_with_fixes -- R2 (`onboardRefs` nests 4 levels)
- architecture: fit -- the commit names AR-1, AR-9, AR-11, AR-19 and AR-27. The F6 producer `ContextWithIDs` was walked against every reader (Spot-checks); no reader is starved
- class completeness: walked the three kinds of reference in onboard.json (`#k`, `KN-<n>`, `question`), all of which now resolve; every reader of the key-line shape (CLI `applicable`, golden, arm.py, `Selected`, `Context`, briefs); the T5 data row that describes the check (R1)
- ratchets: no row added or raised. The branch is not pushed (`git ls-remote origin refs/heads/w/t-10479LOQ` is empty), so no CI run exists to read. CI depends on the builder's ci.py witness until acceptance runs the Go jobs (r2)
- probe: 3 runs through mutate_once.py, each with its control green: (a) killed, (b) killed, (c) killed (Trail)

## F-lines
- F1: fixed -- `onboard.go::doneProblems` now uses `k, err := strconv.Atoi`, so ErrRange is refused; new row "#k beyond int"; `free_test.go::TestStartNeedsOnboarding` checks `found, err`
- F2: fixed -- `rows/free_stages.go::newFieldProblem`, `brief.go::(*fill).knowledgePrefix`; the builder's ci.py reports go-crap 0 (no CI run exists to read)
- F3: fixed -- `assignments.yaml` `part_onboard_request` names the page `onboarding`, which is a page id in craft-pages.yaml and so in T1's `r.index`; the topic list is gone
- F4: fixed -- `gateOnboard` passes an `asked` closure (`questions/<n>.json` present); `run.go::problems` adds `onboardRefs` for `OnboardForm` (`knowledge.Line`, live rows of every scope); both refusals carry the ruling's door; test rows as the ruling asks
- F5: fixed -- craft/onboarding.md "Recording" and the `free_onboard` key placeholder hold the same list. `areas`, `stand` and `commands` are rows of knowledge-keys.yaml
- F6: fixed -- `ContextWithIDs` key line `KN-<n> <key>: <clause>`, `ids` unchanged; readers in Spot-checks
- F7: fixed -- all three mutants killed by a run (Trail)
- F8: fixed -- second world cut; `TestShippedFreeStages` pins cut down to `len 5` and `GroupsMax`; scope `area:admin` and `stand:local`
- F9: fixed -- `closingFacts`, `(r *runner) planSteps` shared by `saveOnboard` and `workFacts`, `stagePage`
- F10: fixed -- `onboardRoute` returns `(string, error)`; `problems` returns the error, and both callers (run.go) return it
- F11: fixed -- craft/onboarding.md "Never collect" line
- F12: fixed -- the commit message names AR-1, AR-9, AR-11, AR-19 and AR-27

## Findings
R1 (non-blocking; data row understates its check). `factory/data/gate-rules.yaml` row T5: `"class": "presence, shape"` and `debt` "Each topic its outcome and each fact its source and scope." After F4, T5 also checks that references resolve: a KN must be a live row of the store and a question number must have its `questions/<n>.json`. T1 checks cross-references the same way and its row says `"presence, xref"`. Failure scenario: a reader of the rule table (due.go joins `Class`; a person or an audit choosing between rules) learns that T5 checks no references. The commit also says "AR-19 (T5 in gate-rules.yaml now resolves ...)", but the fix diff does not touch gate-rules.yaml. Fix: T5 `"class": "presence, shape, xref"`, and append "; each cited row a live row of the store or of the file, each asked question one of this request" to `debt`.

R2 (fix before merge; code quality, nesting). `tools/free/onboard.go::onboardRefs` (lines 154-163 at dce0249f) nests 4 levels: for topics, for refs, `if m := ...`, `if _, err := knowledge.Line`. The rule allows 3. Fix: at the top of the topic loop, `if str(obj(t)["outcome"]) != "done" { continue }`, which also stops re-reading the outcome for every ref; in the ref loop, `if m := onboardRef.FindStringSubmatch(ref); m == nil || m[2] != "" { continue }`, then the `Line` check. That leaves 3 levels and the same behaviour.

## Seam and class notes
- `problems` for `OnboardForm` returns `form + onboardRefs` and no leftovers, as before the fix (the old branch `pred != PlanForm` returned `form, nil, nil`). The F10 error path is reached only on `PlanForm`.
- The `knowledge.Texts` call in `onboardRefs` discards its result and is used only for its error. This is accepted, not a finding: `Line` returns the same error text for "unreadable store" and "not live", so without the probe an unreadable store would be refused on every KN, which goes against the r5 ruling.
- The KN refusal names "`onboard.json`" with no path, while the gate's own lines name the full path (`shown`). This is cosmetic; the performer writes `<task>/onboard.json`.

## Spot-checks
- F6 readers: `Context` and `ContextWithIDs` are reached by the onboarding brief (brief.go knowledge, `onboarding` branch), by the ordinary brief only when `Index` is "", and by `Selected` only when there are no live rows. `index` lists every live row or counts it per scope, so `Index` is "" only on an empty store, and an empty store has no key line. Ordinary briefs therefore keep their shape: `wholeRows` already printed `- KN-n: key: value`. Other readers: CLI `applicable` is pinned by knowledge_test.go `TestRetireStaleValue` (updated). `host_adapter/testdata/knowledge-applicable.golden` has no key row (Read: only `rank: found {"id":"KN-1",...}`), so it needed no change. `measure/tools/arm.py::cut_block` cuts from the fence to the `COMMON` line and does not depend on the line shape. Key-row ids exist (`knowledge.go` set events: `ID: fmt.Sprintf("KN-%d", e.Seq)`). Search for key-line pins in Go tests: `(stand|commands|areas)[^ "]*: [^ ]` over tools and cmd tests gave 3 hits. Positive control: knowledge_test.go `TestRetireStaleValue` is among them; the other two are `areaLine` and an index-count check, not key lines.
- F4: `read` returns `document{Version: 1}` on ErrNotExist, so `Line` on a store that does not exist refuses "KN-1 is not a live row". `Line` walks `live(d)`, so retired rows are refused. `ask` limits a question record to `maxRecord`, the same bound `readRecord` reads with.
- F3: craft-pages.yaml has a row `"id": "onboarding"`; `newRunner` builds `r.index` from `pagescheck.ReadIndex` pages.
- Cyrillic in the fix diff: 0 (`grep -cP '[\x{0400}-\x{04FF}]'` under C.UTF-8; control `printf 'тест'` -> 1); commit message 0. CRLF: 0 lines.

## Trail
Read: the review F1-F12; spec part 2 r5 (and r4, r2 for context); the whole fix diff; onboard.go (gateOnboard, onboardRefs), gates.go readRecord, readObject, droppedKnowledge; run.go newRunner index, problems with both callers; ask.go questionCap and writeQuestion bound; knowledge.go read, Line, Texts, Context, ContextWithIDs, fenced, index, wholeRows, Selected, selected; gate-rules.yaml T5 and all `class` values; craft-pages.yaml row onboarding; knowledge-keys.yaml key list; arm.py FENCE, COMMON, cut_block; forge/tools/mutate_once.py.
Ran (tree /home/user/wt/t-10479LOQ at dce0249f, `git status --porcelain --untracked-files=all` -> 0 lines before and after):
- `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10479LOQ --target factory/tools/free/ask.go --old "return q.Stage != stage" --new "return false" --package tools/free --test TestOnboardCap` -> control PASS; mutant `onboard_test.go:85: free_onboard: question 1 refused: ... has asked 11`; `outcome: killed`
- same with `--target factory/tools/free/brief.go --old 'f.stagePage != "" && ' --new 'false && ' --test TestRepeatOnboardingSeesAll` -> control PASS; mutant `onboard_test.go:57: the onboarding stage lost its own page`; `outcome: killed`
- same with `--target factory/tools/free/onboard.go --old 'k > rowsInFile' --new 'k >= rowsInFile' --test TestGateOnboard` -> control PASS; mutant `valid: [topic 1 ...: row '#2' is outside your knowledge list of 2 rows]`; `outcome: killed`
- `go test -count=1 -run 'TestGateOnboard|TestStartNeedsOnboarding|TestRepeatOnboardingSeesAll|TestOnboardCap|TestOnboardRouteSaves|TestOnboardRouteCheck' ./tools/free/` -> `ok factory/tools/free 0.230s`; `-run TestRetireStaleValue ./tools/knowledge/` -> ok; `-run TestShippedFreeStages ./tools/rows/` -> ok
- `git ls-remote origin refs/heads/w/t-10479LOQ` -> empty; `gh run list --branch w/t-10479LOQ` -> empty
