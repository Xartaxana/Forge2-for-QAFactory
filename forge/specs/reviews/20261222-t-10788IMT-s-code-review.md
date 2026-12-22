# Code review of node S (critic t-10789IMT): a06b4f57..c7e815f1 of w/t-10788IMT

- S: fit_with_fixes -- the verbs are gone, no check was lost, the rule and its detector work; 10 findings, none blocks the merge, most delete code or correct text
- Q1 checks moved: fit -- every moved body equals the old one but for names, receivers and two ruled texts; each of the five groups has a killed mutant; four older gaps stay (finding 6)
- Q2 deleted collect tests: fit_with_fixes -- the end build is held; the busy journal's reason and the path line's ticket are held by no test (finding 3)
- Q3 detector: fit_with_fixes -- a verb no text names is red; two holes: `record` (finding 1), `version` (finding 2)
- Q4 RULES.md wording: fit_with_fixes -- R1 to R3 taken, no old line changed; two words are untrue (finding 5)
- Q5 mechanism rows: fit_with_fixes -- 10 of 12 say what the code does; two need a correction (finding 4)
- Q6 leftovers: fit_with_fixes -- the three named comments, one more comment and one printed refusal (findings 7, 8)
- Q7 what more can leave: fit_with_fixes -- findings 6, 8, 9, 10
- tests: fit_with_fixes -- moved tests kill in every group; a duplicate row and a dead fixture (finding 10)
- duplication and consistency: fit -- one walk, one renderer, one source reader (verbs_test.go::verbSources); the due-line renderer renders for nobody (finding 6)
- code quality: fit -- no new function over 60 lines or 3 levels
- one road: fit -- no language, project or harness branch
- factory node: fit -- the draft's section 3 carries the three answers
- variety: fit -- no request-time answer to an unknown value changed
- class completeness: walked the due, walk, index, render and gate-table groups, both directions of the verb test, printed ids (runner, journal, cost page), all exported names of the seven touched packages

## Findings

None blocks. "Logic" says whether the fix adds logic.

1. verbs_test.go::unnamedVerbs: `record` passes only through texts of an idle verb. Its only namer is exit_check/trace.go, imported by cmd/factory/exit_cli.go alone, and `exit_check` itself stands on the allow row. D-88IMT (3) names record as idle beside exit_check, so by the new rule it needs a row. Failure: a verb named only by idle code stays unseen. Fix, line 124: skip a text under `tools/<v>/` when `allow[v] != ""`; add the allow row `"record": "W-691IMT item 3: ..."`. Proven in the copy: red without the row, green with it. Logic: one condition.
2. The same function: a one-word usage is named by any prose. With START.md no longer naming `factory version`, the test stays green, because craft/onboarding.md says "a new factory version asks for it" (mutant survived). Ruling R2 allows this form, so the change is the Architect's. Fix: `!strings.Contains(usage, " ") && m[2] == ""`. Proven: green today, red on that mutant. Logic: one condition.
3. Coverage that left with the collect tests while the behaviour stays on the runner's road:
   - free/save.go::pathEndFailed without `err.Error()` survives the whole free package. The deleted TestBusyJournalKeepsPath held the reason with its door ("delete <lock>"). Fix: a held journal.lock case in save_test.go::TestSaverNamesWhatItCouldNotDo asking for `delete `.
   - free/save.go::pathLine with `story := ""` survives six save and run tests, and no free test contains `"story"`. Fix: start the request with a ticket in TestPathLine and ask for `"story":"<ticket>"` in the file and the journal.
   Logic: none, two assertions.
4. Mechanism rows:
   - `factory/data/craft-pages.yaml`, skip: "The pointer ends with the path instruction" is false: no program reads `path_line` (finding 9). Delete the sentence. Its cost still says 617 lines, 30806 bytes; the file has 616 and 30708.
   - `factory/cmd/factory`, cost: "parses ... once per go-test run"; verbSources runs in two tests. Write "twice".
   The removal of `ci:pages`, `ci:w1` and `gate:W1` is right. Logic: none.
5. RULES.md, the new line:
   - "stays ... until trial operation": her word is that it is judged again by the results of trial operation. Write "stays by W-691IMT item 3 and is judged again by the results of trial operation".
   - "the one standing exception" is untrue: free/run.go:86 calls rows.TiedPagesProblem, a check of one package table against another, at every request. Fix: delete that call with run_test.go::TestStartRefusesATestPageOutsideTheIndex; the package walk holds the same check (three rows and TestWalkRealTree). free/run.go is outside this node's owns: the Architect adds it to the fix round, or names it in the sentence. Logic: removes some.
6. Checks that can no longer say anything:
   - rows/walk_check_test.go::dueRuleLines and dueLine (374-414) with TestDueRuleLines: the walk throws the lines away and nothing else prints them. With the call removed, every rows test still passes; bindRules and Stage.validateExit already report a missing, implied or repeated rule. Delete them; dueExit stays for walkCraft.
   - Since the (ci, rows_walk) pair left, every pair in due.go::gatePairs is at `exit`. gatePhases (82), its check and the `Implied && When != "exit"` check only repeat the refusal "no code checks"; so does `rule.When != "ci" &&` in walk_check_test.go:155 (mutant survived). Delete them with the row "implied on a ci rule".
   - Older gaps, unchanged by the move: walk_check_test.go::checkLinks "no later stage or reader tool", walkFree "is not a free form", run_test.go::validateFiles "has no index row". One row each. All three mutants survive in the old tree too.
   Logic: removes about 60 lines, adds three rows.
7. Texts that still name the removed verb:
   - collect.go:72, printed to a person: "send a shorter path or words" -> "send shorter words".
   - free/save.go:514 -> "pathLine writes the request's one path line, from the raw steps of either route."
   - free/save.go:541 (not named by the builder), "collect's own CLI closes the request with path_end; the runner is the only writer of this line now (F6)" -> "The runner closes the request with path_end: the only writer of this line (F6)."
   - free/run.go:220, "a second collect path line" -> "a second path line".
   - journal.go:482, delete "; empty, the session's open request is ended (collect's CLI)".
   - Open work-list records L-464PGG (`collect path` in a launch) and L-7 (the `w1` row) wait for things that no longer exist: close them with the work-list tool.
   Logic: none.
8. journal.go::PathEnd, the empty request: all three callers (free/save.go) pass the record's id. Fix: `target := request`, then `if strings.HasPrefix(sess, "printed:") { target = "unknown: no session id" }`; delete requestOpenUnder (555). An empty request is then refused by the writer's own check. The reader keeps accepting `"none"` for old journals. The ten journal_test.go calls that pass "" get an id or leave. Logic: removes a branch and a function.
9. Data and names nothing in the program reads:
   - craft-pages.yaml `path_line`, `rule`, `manifesto_goal`, `critic_read_when`, `read_when_head`: read only by run_test.go::validateIndex, which asks that they are not empty (control: the same grep finds EntryLine in adapter.go). Delete the keys, the Common fields and the checks. Older than this node.
   - rows/package.go::bindings, column `reader`: read only by the walk test. Move it there as a map (ruling S4).
   - rows.WalkResult: only package rows reads it now. Lower the name (`findings`, since the test holds `walkResult`). rows.Launchable, pagescheck.CommandMarks and pagescheck.NotCarried have no outside reader either.
   - rows/package.go::walkOtherTables, parameter `r`: never used.
   Logic: none.
10. host_adapter: transcript.go::printedCommands is a map with one key: make it `printedCommand = []string{"free", "start"}` and drop the lookup by `id[:2]`. transcript_test.go:159, the s3.jsonl lines with `factory collect path`, and the row "printed e- id" (240) go: the id's form is refused before any file is read, as the row "printed id with a space" already shows. Logic: removes a lookup.

## Seam and class notes

- Q2, each behaviour. Stdin decoding: left with the verb; save.json is read by free/record.go::readObject, held by gates_test.go T4 rows (missing, not JSON, empty). It is looser on key case and unknown keys; pathSteps turns foreign text into fixed words. Input limit: 1 MiB on save.json, row "T4 oversized"; for words, collect_test.go::TestInputLimit. Ticket: local/caller_test.go::TestSessionTicket and cmd project_test.go:330; its way into the path line is finding 3. Busy journal: journal_test.go and local/store_test.go hold the lock, save_test.go the kept file and the note; the reason is finding 3. End build: free/save_test.go::TestEndedRequestStartsOneBuild holds all three sites; dropping the call in pathLine is killed.
- Flags: reading `--digest` as `digest` is sound: the word must be in that verb's usage. A placeholder word (`folder`) would count too; no verb rests on one. Go comments are not read; `factory collect path` no longer counts.
- The exit_check allow row is right: no text outside its package names it.
- TestWalkRealTree ignores the not-built list, as SQ1 rules. The knowledge node that removes the pending readers should also ask for an empty list.
- The cost page never asks for a printed path-end id: dashboard/capture.go::isCaller drops those units, so the builder's claim holds.
- Exclusions that stay: universality-names.json, token `claude`, moved from selfcheck.go to run_test.go with the same reason (`ratchet-raise` in b96d9470); `retire-job: pages` in 113a4370; `w1` shrinks the not-built list. AR-22 is named, carrier go-test.

## Trail

- Read: header, draft sections 3 to 6, both rulings, W-691IMT, D-88IMT, the whole diff (moved bodies by a script: 38 declarations; differences are lowered names, `pagescheck.` prefixes, the stale-page text, the removed `path_collect_suffix` check), the path parts of save.go, journal.go, capture.go, transcript.go.
- Control: `go test ./tools/rows ./tools/pages_check ./cmd/factory ./tools/collect ./tools/free` ok.
- Mutants, by a script in the copy with byte restore and sha256 (mutate_once.py takes no test-file target). Killed: orphan rule; built pending reader; table with no reader (TestWalkRealTree); leaves tail of the due line; multiple homes; page criteria; own-package text; usage word; flag; verb `rows` put back; no end build. Survived: those in findings 2, 3 and 6, and one equivalent (checkLinks unknown section: ReadSchema refuses it first).
- Regeneration in the copy: criterion changed -> TestShippedIndex red with the command; the command run -> blocks rewritten; then green.
- Built program: `rows walk`, `pages_check`, `collect path` -> exit 2 with the usage.
- Worktree, read-only: `rule_cuts.py --base a06b4f57` 0 cuts; `ci.py check` ok, `retired: pages`; `universality.py` no new name. The worktree is clean at c7e815f1.
- Not checked: the CI run of the branch, the fuzz and dead-code jobs, Linux.

## The Lead's walk of the fix round (22.12.2026, c7e815f1..62c73b30 and the commit after it)

- fixed 1 and 2: cmd/factory/verbs_test.go::unnamedVerbs, the two conditions word for word as proven in the critic's copy; both red under their mutants.
- fixed 3: free/save_test.go, the held lock's `delete ` and the ticket `QA-1` in the path line; both mutants red.
- 4: taken at the merge, forge/mechanisms.json.
- fixed 5, first half: factory/RULES.md; the second half waits for node K1 (free/run.go).
- fixed 6: dueRuleLines, dueLine, gatePhases, the implied check left; three rows for the older gaps, each red under its mutant.
- fixed 7: collect.go, save.go, journal.go; free/run.go near line 220 waits for node K1.
- fixed 8: journal.go::PathEnd; requestOpenUnder left; the writer refuses an empty request.
- fixed 9: five index keys left (the fifth, `rule`, by the Lead: one of its five lines stood outside the builder's owns), the reader column, the lowered names, the unused parameter.
- fixed 10: transcript.go::printedCommand.
- The program diff read whole: no new function, branch, state or write path; 46 lines in (renames, 11 comments), 71 out. Border 0.
