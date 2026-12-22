# Review t-10813IMT: a732a4be, last walk texts

- texts: blocker -- (c) and (g) are closed in one text and still open in the next (F1 to F3); text fixes only. failure_class: capability
- Q1 true for every reader: fit_with_fixes -- (b), (d), (e), (f) hold, launched road and gateSave included; F5, F6
- Q2 a real answer dropped: blocker -- F1, F2; the topic's legal outcome is `asked` with the printed number, but no text says so
- Q3 siblings: blocker -- F2, F3; F4
- Q4 the new test: fit_with_fixes -- it can pass; F4
- one road, factory node, VARIETY: fit -- same texts on every road and harness, no gate added
- duplication, code quality: fit_with_fixes -- F7; no second test of shipped file names (grep `FindAllString` over the tests)

## Findings

Texts are in data/assignments.yaml unless named. None adds product logic.

**F1, blocks. part_answer (294).** Smoke-4's reply: "Anything not covered: decide yourself and tell me." The choice now goes only to a final message, which a launched onboarding or planner loses (run.go `call` keeps it in memory). "Write no row" can also drop the found fact behind a choice, or the lasting "you decide" (a correct row there). Replace `write no row for it, and say it in your final message.` with:
> no row gives it this answer as its source. Write it, with why, in the file your brief has you write (in onboard.json in the topic's `why`; a topic no row holds stays `asked` with question %(n)d) and say it in your final message. What they said in leaving it to you (that you decide such things, a limit) is their answer; what the project itself shows keeps its found:<place> row.

**F2, blocks. free_final (99).** It writes rows for each reply no `learned` row cites; after (c) a "decide yourself" reply is one, so the choice can return as "(their answer)". After `one rule, one row.` add:
> What a stage or you chose because a reply left it to the factory is no such row: name it in the answer as the factory's choice.

**F3, blocks. feed_next (109).** Checker 2 of smoke-3 and smoke-4 held test-code, bug, report. Bug and report arrive by feed_next, which still says "on the running product yourself". Replace `make the looks it asks for on the running product yourself, each one` with:
> make the looks it asks for yourself, on the running product or, for a page about writing (tests, cases, bugs, a report), on what the first tester wrote by it: each one

**F4, does not block. craft/levels.md:10, craft/exploration.md:14, pages_check_test.go:266.** From an installed project's root `factory/data/record-schema.yaml` does not exist (it is under `.light-factory/`); exploration names the bare file, for `seen` words it does not hold. The test is green on both: it looks in the repo and needs the `factory/` prefix.
- levels.md, up to `; you map`: `The default rungs are unit, api, integration, e2e_ui, manual and exploratory; you map`
- exploration.md: delete `The closed list of answers ... do not retell them.`
- test, before `if seen == 0`:

```go
	for _, file := range testpkg.Ok(filepath.Glob("../../craft/*.md"))(t) {
		if m := regexp.MustCompile(`[\w./-]+\.yaml`).Find(testpkg.Ok(os.ReadFile(file))(t)); m != nil {
			t.Errorf("%s sends its reader to %s: a page says it itself", file, m)
		}
	}
```

**F5, does not block. part_answer (294).** `evidence/` holds the first tester's evidence, not a checker's; tests written in the project are not named. After ``and in `evidence/` `` add ``(a checker's: `checks/evidence/`), and where the request has its results go``.

**F6, does not block. part_ask (284).** The bracket splits the command to copy: ``run (`factory` is the program under `.light-factory/factory/bin/`, in the folder of this system) factory free ask --task``.

**F7, does not block. gates.go:649.** `final message` still passes though no brief offers it. Code is outside this task: propose a node, owner the Lead.

class completeness: all free briefs, feed and part rows; craft pages and START.md for `.yaml` names; launched, led, solo.

## Trail

- Read: the diff; onboard, ask, brief, save, gates, run (`call`); smoke-1, 3, 4, 5 records. Smoke-5 had only its first brief.
- lead-pkg-7 craft and data equal the head.
- Control in the tree: pages_check (2 tests), rows: ok; status clean.
- Clone scratchpad/t-10813IMT-1 with F1 to F6: pages_check and free `Brief|Ask|Answer|Onboard|NextPages` ok; rows red only on the feed_next and FINAL golden pins, to be updated. With the old levels.md F4's row fails.
- probe: none -- mutate_once.py takes no `.md` target (`outcome: invalid`, twice); the diff has no product code.
- Batteries: not applicable, no argument parser changed.
