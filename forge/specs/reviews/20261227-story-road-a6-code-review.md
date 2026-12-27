# Code review: story road, landing node: A6, C1, and N4 again (t-11243JHC)

Under review: `git diff 37f3c27db 65161cfa4`, branch w/t-11241JHC. "Run" means run on a clone; the worktree was not changed. Brief numbers are those of the 22 files.

node A6: fit_with_fixes -- F3, F4, F5; the road, both stops, the return and the final list go as part A says
node C1: blocker -- F1 and F2: the report's brief does not load what its verdict rests on; every story brief sends facts to a "record file" that a story does not have
node N4, again: fit -- F1 to F7 of the first review are closed, below
the 22 briefs: blocker -- F1 (18, 19, 21), F2 (all but 18, 19, 21); F3 in three gate returns
fit to the spec (Q1): fit_with_fixes -- F5: "no slot left empty" is not what the walk checks
silent points (Q2): fit -- the heading line of the `moment` rows and the two stop texts written whole follow part C
seams (Q3): fit -- `flow_test.go` swaps the shipped story for its tale; nothing reordered
class completeness: axes walked: slot unfilled or empty, path, command, field name, section a step may write, section a step must read, two texts at odds, both stops, words and `go_on`, return, final list, place outside the project; neighbours: the craft pages of every moment, part_answer, part_ask, part_safety, part_build, gate texts, START, install.md; left over: none (Q4)
tests (Q5): fit_with_fixes -- F5; no row to cut; branch net Go lines over main: code 2,489, tests 1,902
duplication and consistency (Q6): fit -- none found: `grep "%(aim)s\|part_aim"` over `factory/tools` gives one filler; the `save.json` twin is part C's known one
code quality (Q7): fit -- no function over 60 lines but the walk test, one road in one test as part A asks; no dead branch
hygiene (Q8): fit -- line ends kept, gofmt clean
ratchets (Q9): fit -- no baseline or budget row in the diff; go-crap and go-dead are CI's
architecture (Q10): fit -- a field read has its producer (the test of C1); F1 is the one starved reader
VARIETY: fit -- mode, level, cause, weight and place take the project's own word; no unknown value stops a step
judgment in code (Q11): fit -- none
one road (Q12): fit -- the aim has one home and one filler for both roads; `st.Flow != ""` reads the data, no flow is named in code; no language or project is named
factory node: fit -- `project differs:` and `free agent:` stand in part C section 9; no harness is named, `qa-story` is data for every profile
otherwise: fit -- cases tried: a request that is neither a story nor plainly not one (the agent asks); `mode` `person`; a delivery place that is a tracker, a web address, another repository (all accepted, run); a question asked in part 1 of the testing (waits for the last part, run)
product pages: fit_with_fixes -- F4
failure_class: capability (F3, F5), spec (F1, F2, F4: the built brief shows what the texts alone did not)
replacement texts: F1 to F5 re-read in their place, and run; not re-read: none

## N4, first review

- F1 closed: `load` counts what was given; run: `checks 2 (CHK-1..CHK-2)`.
- F2 closed: values are masked one by one.
- F3 closed: a replaced row is printed with `replaced_by`.
- F4 closed: `revise` and `add` refuse a file with no rows.
- F5 closed: `step` and `checker` of a finding have their row.
- F6 closed: one reader, `local.Verb`.
- F7 closed: 66bf80468 names AR-15, AR-21, AR-9.

By script: the added and removed lines of `git diff 429944698 66bf80468` equal those of the patch. Part B section 6 holds the three sentences.

## Findings

**F1. Blocks. `assignments.yaml`, performer `story_report`, step 1: the report does not load `targets` or `checks`.** Briefs 18, 19, 21.
Input, run: `CHK-2 {requirements: REQ-2, not_checked: "no load tool is allowed"}`. `load --trace` prints `REQ-1 CHK-1.1 auto - - - - -` and nothing for REQ-2: the trace is a line per expected result, and this check has none.
Result: step 3 orders "each requirement left `not_checked` is named with its reason", and the reason stands only in `checks`, which the brief never names.
The same for `targets`: the page `report`, in the same brief, chooses the verdict's word by "the plan's targets", those weighed `main` ("no main part was checked" is "not decided"). The writer sees `TGT-3` in a finding, with no name and no weight. He may not print the number either.
Fix: load both. Cost: `checks` is a few thousand tokens on a big story (estimate).

```
`requirements,sources,targets,checks,tests,results,runs,bugs,reds,findings,assumptions,delivery`
```

**F2. Blocks. The Lead's suspicion holds, for `part_safety` above all.** Briefs 00 to 17 and 20. "Leave it undone and name it in your record file"; "Your record file and last message say what you left behind (an instance still running, data in a stand, a stopped process)".
Input: a tester leaves a server running. He has no record file, may not write `work.json`, and may not edit the record by hand. He says it in his last message, which no later step gets.
Result: the report cannot repeat it, and the person is not told.
`part_ask` (`questions_open` of your record file) and `part_answer` (`learned` of `work.json`, `plan.json`) are already answered by the text's own sentence. `part_build` is harmless: `runs` and `evidence` have the field `build`.
Fix, in the five rows that hold the sentence (three performers, two checkers). The free request's rows do not move:

```
You write no `plan.json`, `work.json` or checks file, whatever a text on questions or answers names; what you left undone, left behind or left running, which a text below sends to "your record file", is a `findings` row.
```

**F3. Fix before merge. `tools/free/story_gate.go`, `askAccount`: a refusal names a field the record does not have.** Briefs 10 and 13, and `load --open`.
Printed: "target 'the cancel' of the plan has no entry in `record.yaml` with `target` 'the cancel' and `looks` a number of 1 or more". `findings` has no field `target`; `record add` refuses one; "entry in `record.yaml`" invites the hand edit the brief forbids. The right words come only at the end.
Fix: the patch below; no line more.

**F4. Fix before merge. Pages and texts at odds with what is built.**

| where | now | why wrong | new |
|---|---|---|---|
| `START.md`, "Check the local setup", 2 | names `qa-collect` as the second command, then nothing | the agent that installs is never told to place `qa-story` | after "is for its developers only.": ``A third command, `qa-story`, starts a story (a story, a task or a feature tested as a whole): print and place it the same way, with `--command qa-story`.`` |
| `docs/story.md`, "The record and its links" | "a link unless a person checks it, and a cause when it failed;" | the gate asks no link of `manual` either, and asks cases and accounts | `a link to a test unless it is checked by hand, and a cause when it failed, every check a case or a reason, and every target an account;` |
| `docs/story.md`, last section | "It does not judge whether what was tested is right; that is the person's, with the report's words on how good it is." | the page itself promises one verdict | `The verdict speaks for the testing alone: whether to deliver is your decision.` |
| `craft/test-data.md:16` | "only after the person approves: at the delivery stop on a flow, by their word on a free request." | a story has no delivery stop: the tester waits for one that never comes | `only on the person's word.` |
| `craft/test-case.md:15` | "(on a flow, the story's cases folder)" | the default is `results/cases.md`, or the plan's place | `(in a story, the file or folder its plan names)` |
| `craft/bug.md:5`, `:14` | "(on a flow, the story record)" | the bug's text is never in the record | `(in a story, the place its plan names)` |
| `craft/stand.md:16` | "in the order of its check list" | "its" was the group, which this diff removed; part C keeps "the" | `in the order of the check list` |
| `craft/stand.md:59` | "run one after another, the order of its check list as written" | the same | `run one after another, in the order of the check list` |

**F5. Fix before merge. `story_walk_test.go:37`: an empty aim passes the walk.** Probe 1: `f.part("part_aim", "", nil)` -> `""` survives, so every brief of both roads could go out with no aim. No other test of `./tools/free` names the aim. Fix: one more branch in the pattern, in the patch.

```diff
--- a/factory/tools/free/story_gate.go
+++ b/factory/tools/free/story_gate.go
@@ -12,6 +12,7 @@ import (
 	"slices"
 	"strings"
 
+	"factory/tools/journal"
 	"factory/tools/local"
 	"factory/tools/paths"
 	story "factory/tools/record" // the tests of this package have a `record` of their own
@@ -104,18 +105,17 @@ func askTargets(in askIn) (out []string) {
 }
 
 func askAccount(in askIn) (out []string) {
-	plan, door := in.plan(), "; add a findings row whose about names the target, with looks or not_looked"
-	switch {
-	case len(plan.Targets) > 0:
-	case in.k > 0: // a checker writes no targets: no row of his could put it right, and the two steps before him were asked
-		return nil
-	default:
-		door = "; add the targets rows first"
+	targets := storyTargets(in.d)
+	if len(targets) == 0 && in.k == 0 { // a checker writes no targets: no row of his could put it right, and the two steps before him were asked
+		return []string{"no targets are recorded; add the targets rows first"}
 	}
-	for _, why := range accountProblems(plan, "record.yaml", in.d.Account(in.st.ID, in.k), "record.yaml", "no account") {
-		out = append(out, why+door)
+	entries, _ := journal.AccountEntries(in.d.Account(in.st.ID, in.k))
+	for _, t := range targets {
+		if !accounted(entries, t.Name) {
+			out = append(out, pyq(t.Name))
+		}
 	}
-	return out
+	return line("no account of ", out, ": look, or write why not; add a findings row whose about names the target, with looks or not_looked")
 }
 
 // named is the rows that the live rows of section name in field, followed to where they stand now.
--- a/factory/tools/free/story_gate_test.go
+++ b/factory/tools/free/story_gate_test.go
@@ -146,7 +146,7 @@ func TestStoryAsks(t *testing.T) {
 			}},
 		{"account", "story_test", 0, func(t *testing.T, r *runner) {
 			tell(t, r, planner, draft("targets", rec{"name": "cart", "weight": "main"}))
-		}, []string{"target 'cart' of the plan has no entry", "; add a findings row whose about names the target, with looks or not_looked"},
+		}, []string{"no account of 'cart'", "; add a findings row whose about names the target, with looks or not_looked"},
 			func(t *testing.T, r *runner) {
 				tell(t, r, teller, draft("findings", rec{"about": "TGT-1", "looks": 1.0}))
 			}},
--- a/factory/tools/free/story_walk_test.go
+++ b/factory/tools/free/story_walk_test.go
@@ -34,7 +34,7 @@ func (w *walker) add(batch ...story.Draft) {
 }
 
 // a slot nobody filled, or a piece of the spec nobody replaced.
-var leftOver = regexp.MustCompile(`%\(\w*\)|\{[A-Z]+\}`)
+var leftOver = regexp.MustCompile(`%\(\w*\)|\{[A-Z]+\}|(?m)^ The aim of a story`)
 
 // next runs `next`, checks every brief it has handed, and returns its print and the last of them.
 func (w *walker) next() (out, brief string) {
```

All of F1 to F5 put into one clone: gofmt and vet clean; `./tools/rows`, `./tools/pages_check`, `./tools/host_adapter` ok; `./tools/free -run "Story|Account|Stop|CheckReturn|Said"` ok. Inputs traced: a target with no account, with one, no targets for the tester and for a checker. The new branch of F5 was not mutated again: the three runs were spent.

## The briefs, one by one

| brief | verdict |
|---|---|
| 00 sources; 01 its gate return; 02 answer and words at the stop | F2 |
| 03 plan; 04 gate return; 05 words at the stop | F2 |
| 06 first look; 07 cases and tests; 08 runs; 09 bugs | F2; 07 also `test-case`, `test-data`, 06 `stand`, 09 `bug` of F4 |
| 10 the tester's gate return | F2, F3 |
| 11 second look; 12 second walk | F2 |
| 13 the second tester's gate return | F2, F3 |
| 14 critic; 15 his gate return | F2 |
| 16 the check's return; 17 its gate return | F2 |
| 18 report; 19 gate return; 21 after the final list | F1 |
| 20 the tester after the final list | F2 |

No slot is left, every path named is made by `start` or by the step itself, every command named is accepted for that step, and every section a text orders is one its step may write.

## The biggest two briefs: what their reader does not need, least useful first

A worker that lives on is told to read only the end of the file he has not seen, so the head of `first_case` (19 KB) costs only a fresh one.

| `first_case`, 89,854 bytes | bytes |
|---|---|
| the list "Where your work has a critic" of its four pages: written for a critic, who has his own copy | 7,942 |
| `automate`, "What to automate": the planner has already chosen `auto` or `manual` | 2,322 |
| `test-code`, lines 13, 34, 38: the critic's probing, "what stage 2 saw", "another group of this stage" | 1,664 |
| `test-case`, "Supplied cases" and "Keeping cases current": only where the project has cases | 4,130 |
| `test-data`, "Real, masked and generated data": only where real data is near | 1,175 |
| "The build under test", second paragraph: speaks to the report's writer | 349 |

| `story_plan`, 71,541 bytes | bytes |
|---|---|
| the same critic lists: the plan has no critic at all | 6,045 |
| `automate`, "How many tests": the brief itself says this is the tester's to decide | 2,852 |
| `automate`, "Mocks" | 286 |
| `test-design`, "An older version as the oracle": only where there is one | 985 |

The critic lists stand in every maker's brief: 26,801 bytes over all their parts; the two checkers may keep theirs. One cut where the pages are put into a brief takes them all. The Architect decides.

## Seam and class notes

- Part C against the shipped rows, by script: 11 texts byte for byte; the other 6 differ only as part C orders (the first line of the four `moment` rows; the two stops written whole).
- The free request: `golden.json` changes in nine cases, each by one inserted paragraph, the rest of each equal; only five performer rows changed.
- `asksRecord` cut: probe 2 shows a checker with no asks turns the walk red; `owes` stands at every step and checker.
- `qa-factory`'s choice and START.md say it in the same words; `qa-story` has its package path filled, for each profile.
- A question asked in an early part of the testing reaches the person after the last part. The text says "and go on", so nothing contradicts it and nothing is lost.
- "### Reply 0 after test_start": the number says nothing to the tester; harmless, part C's wording.

## Probes

`mutate_once.py --package tools/free --test TestShippedStoryWalk`, clean clone, control green, status empty after. Three runs in all.

1. `brief.go`: `f.part("part_aim", "", nil)` -> `""`. `outcome: survived` (F5).
2. `story_gate.go`: `st.Checkers[k-1].Asks` -> `st.Asks`. `outcome: killed`, story_walk_test.go:142, the walk went past the second tester's gate.
3. `free-stages.yaml`, the critic's asks taken out: `outcome: invalid`, the runner takes no data file with `--package`.

## Trail

- Read: the diff; part C whole; part A section 10; the 22 briefs, a repeated piece once, craft pages by section and by `grep` for the words of the old route; `flow.go`, `feed.go`, `next.go:1-330`, `trace.go`, `story_gate.go:38-120, 240-265`, `record-schema.yaml`; START.md, story.md; of install.md and free-request.md the parts on commands and stages.
- One scratch test on a clone: start, both stops, a question beside the first, a `not_checked` row, a question in part 1, five delivery places; the prints were compared with story.md.
- Taken from the dispatch: vet, cognitive, errcheck, staticcheck, clone, product_docs, the full suites. Not run: they again, and cognitive, errcheck, clone on the patch.
