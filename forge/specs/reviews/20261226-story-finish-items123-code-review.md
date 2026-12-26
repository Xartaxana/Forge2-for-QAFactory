# Code review: story finish, items 1 to 3 (t-11115PEF)

Diff `1d61643c51..fa6ea701ef`, branch `w/t-11115PEF`. Role: critic. LD-7 to LD-17 and LD-26 are not reopened.

**Overall verdict: fit_with_fixes. 6 fixes, none blocks the merge.** The builder applied both specs exactly; every fix below is in a text the specs prescribe or in a sentence beside it.

## Verdict lines

- spec texts in place (Q1): fit -- a script compared every quoted text of both specs with base and head: each NEW is there once and absent at base, each OLD is gone. The two deletions given as prose (B2-3, B2-9) were read in the diff.
- rows both specs touch (Q1): fit -- `performer` of `plan` holds A1b and 4.2; `performer` of `report` holds 4.3a, A3 and B2-5.
- brief `sources`: fit_with_fixes -- F5 (night).
- brief `product`: fit_with_fixes -- F1, F2.
- brief `plan`: fit_with_fixes -- F6.
- brief `tests`: fit_with_fixes -- F1, F4.
- brief `reds`: fit_with_fixes -- F3, F5 (night).
- brief `report`: fit -- can be followed; a factory number inside a taken-over bug text is settled by the page ("put it in the number's place and change nothing else").
- modes: fit_with_fixes -- comparison lacks `part_ask` and keeps `--bug`; night names no ask command (0 hits in six briefs; live has them). F5 is the one gap.
- slots: fit -- no `%(`, `%s` or `%!` in the six golden briefs.
- free road: fit -- `shared-free.json`, the rows golden and `free-stages.yaml` have no diff, and their tests pass.
- golden: fit -- `TestStoryGolden` passes, so it equals the render; the changed inputs of the render are only the specs' sentences and the number.
- Go outside tests: fit -- one comment in `rows.go`.
- forge/FACTORY.md: fit -- only A5's two places.
- tests (Q5): fit -- 3 mutants killed; expected values come from the specs; no new test function; 12 test lines for data and text. No row to cut.
- silent points (Q2): fit -- none found decided by the builder.
- seams (Q3): fit -- edits are local, nothing reordered.
- class completeness (Q4): fit_with_fixes -- see its section.
- DUPLICATION AND CONSISTENCY (Q6): fit -- none found: no code; the rule on factory numbers stands on two pages by the spec's reason (`reds` is not handed `report.md`).
- CODE QUALITY (Q7): fit -- none found: one comment and two test blocks read.
- hygiene (Q8): fit -- no added CR; Cyrillic in the `factory/` diff 0 (control 1).
- ratchets (Q9): fit -- no row added or raised in the diff.
- architecture and VARIETY (Q10): fit -- frame axis 11, AR-1, AR-29 are named in the commit and kept; an unknown group word is led under itself; nothing blocks or defaults silently.
- judgment into code (Q11): fit -- none moved.
- one road (Q12): fit -- no language, project or case is named; the difference of roads is a data row.
- factory node: fit -- both specs carry `project differs:`, `free agent:` and the unknown-harness answer, and the texts agree with them.
- RULES.md pass: fit_with_fixes -- the builder's heading-by-heading pass was not in my dispatch, only the commits' invariant lists. My own walk is below; the Lead should check that the pass exists.
- CI: fit_with_fixes -- no remote branch holds `fa6ea701`, so no CI run exists for it. The ratchets wait for the pull request's run.

## Findings and fixes

**F1. The tester and the scout are told to ask the person what the next stage exists to find out.** `factory/data/assignments.yaml`, `part_ask_bug` (golden: six briefs). Not blocking.
Input: a test fails in `tests` and the tester does not know why. The brief says "a failure whose cause you cannot establish" is asked "at the stage that meets it, never kept for the end", so the person gets a question before the analyst has looked. In `product` it also contradicts "a suspicion you cannot settle goes to the red analysis", and the questions page says nothing the factory could settle reaches the person. `reds` still asks, as B3 wants.
OLD: `a failure whose cause you cannot establish, a silence of the sources`
NEW: `a failure whose cause you cannot establish and no later stage will look for, a silence of the sources`

**F2. The page `product` now reads sends every breach to the person.** `factory/craft/deep-look.md:31`. Not blocking; the file is outside `owns`, so the Lead widens the round.
Input: two orders at once are both saved, and a requirement forbids it. The brief makes it a `look` row and the plan gives it a check. The page says "a bug where your stage writes bugs, otherwise asked", and `product` writes no bugs, so the person is asked about a clear breach.
OLD: `a bug where your stage writes bugs, otherwise asked. It is never left in prose only`
NEW: `a bug where your stage writes bugs, otherwise handed on in its row, and asked too where no source says what must hold. It is never left in prose only`

**F3. The bug page forbids a path it also demands.** `factory/craft/bug.md:15`. Not blocking.
Input: the project allows no test files, so the red test stays under the request's work folder ("otherwise keep the patch under the work folder"). Line 37 wants the test's path and command in the bug; the new sentence allows "no path of its folder but that of the evidence".
OLD: `no path of its folder but that of the evidence; a bug keeps`
NEW: `no path of its folder but that of the evidence or of the red test; a bug keeps`

**F4. Two late checks for one other stand get two launches.** `factory/data/assignments.yaml`, `performer` of `tests` (golden: `tests`). Not blocking.
Input: the tester adds two checks that need the stand `mail`. The first takes the name `mail`; for the second that name is taken, so "a name no check has yet" forces another one. That is the launch this item removes, and the spec's E6 accepts one extra launch, not one per check.
OLD: `takes a name no check has yet, and gets its own launch.`
NEW: `takes a name no check has yet, one name for all you add for that stand, and gets its own launch.`

**F5. In night, "ask the person" has no door.** `factory/data/assignments.yaml`, `part_story` (golden: six briefs). Not blocking.
Input: night, `reds`, cause not established. The page now says "ask the person 'bug or not'"; the brief names no command, and its translation covers only "what it sends to `questions_open`". The same holds for "becomes a question to the person" in `sources`. The spec's edge wants a `findings` row of `kind` `question`.
OLD: ``what it sends to `questions_open` is, before the report stage,``
NEW: ``what it sends to `questions_open`, or has you ask the person, is, before the report stage,``

**F6. An odd look beyond the requirements cannot get "its requirement".** `factory/data/assignments.yaml`, `performer` of `plan` (golden: `plan`). Not blocking.
Input: a look shows an oddity no requirement speaks of. The brief orders a check for it and also "each with its requirement". The planner would invent a requirement or attach a wrong one, and the report would then count it. `record add` accepts a check with no `requirement` (run in the clone: no error).
OLD: `that shows a breach or something odd gets a check.`
NEW: `that shows a breach or something odd gets a check; one no requirement covers has no `requirement` and names the look in `why`.`

replacement texts: F1 to F6 re-read in place; not re-read: none. Applied together in my scratch clone, the golden changed by the same replacements: the four packages pass, `universality.py` rc 0. Inputs traced: F1 a red in `tests`, in `reds`, a suspicion in `product`; F2 a breach with a source, one without, a free executor who writes bugs; F3 a test in the repository, one in the work folder; F4 one late check, two for one stand, two for two stands; F5 live, comparison, night, report; F6 a look with a requirement, one without.

## Seam and class notes

class completeness: axes walked: stage (six), mode (three), road (free, story), page against brief, sample against rule.
- Free road: `part_road_free` carries the moved words; `free_final` and `part_unmade` order no critic line; `part_ask_list` and `part_build` are unchanged and right there. In the story, `part_build` still says the report's stage asks for the build; `product` overrides it ("not at the report"), and in `tests` and `reds` it orders nothing of the reader.
- Samples: `report.md` and `bug.md` hold no requirement, check, run or question number. `red-analysis.md` keeps "R-4" in samples of the analyst's own rows, ruled in the spec's section 4. `exploration.md:15` already allows "ask or hand it", so it needs no twin of F2.
- Left over: none beyond F1 to F6.

otherwise: cases tried at each choice --
- way to break a target: a command-line product; the page's "the call you make" carries it.
- outcome of a look: a breach a check can show; F2, F6.
- what may be asked: a red with a later stage ahead; F1.
- mode: night; F5.
- group word: a stand nobody named before is led under its own word; two late checks for one stand; F4.
- the number: 3, printed as 3.
- the project's form: a bug form that wants requirement ids; they stand.

RULES.md, my walk of its 12 headings: Minimal code, Identity and evidence: untouched (no code). Refusals and doors: F5. Text shown to a person: served by B2, no wording checked by code. Contracts: page paths are given, no detector. Delivery: an unrun check is now named. Measurement: the price of `product` waits for the third pass. Writing factory code: words added per brief are product 189, plan 170, tests 165, report 145, sources and reds 77 each. Universality: forms stay defaults. One action, one way: the page's name comes from one row. Continuity: `kind` `look` is read by `plan` and `report`. Changing the factory: all three commits name invariants.

Exclusions that stay: none new in this diff.

## Spot-checks

- "All four packages ok": reproduced.
- "The `groups_max` 3 case kills the mutant": reproduced with the builder's own mutant.
- "`no critic has read`: 0; `is named as not run`: 1; `asks for several launches there`: 1; `report.md` and `bug.md` 0 and 0": reproduced. The spec comparison finds the old texts at base, which is the control.
- "Free files: empty diff": reproduced.

Probes, `mutate_once.py --root <clone>`, target `factory/tools/free/story_brief.go`, clean tree and green control first, tree clean after:
1. `n = max(n, st.GroupsMax)` to `n = max(n, min(st.GroupsMax, 1))`, `TestStoryBriefs`: outcome: killed.
2. `return r.table[0].TestPage` to `return "deep-look"`, `TestStoryBriefParts`: outcome: killed. The rows for `plan` and `tests` may kill it alone, so it does not prove the new `product` assertion by itself.
3. `modeOf(rs) != "night"` to `== "live"`, `TestStoryBriefParts`: outcome: killed.

## Trail

- Read whole: both specs, the Lead's decisions, the golden briefs `product`, `plan`, `tests`, `report`, the pages `report`, `bug`, `red-analysis`, `exploration`, `deep-look`, the diff without the golden (word diff), `story_brief.go`.
- Read in part: briefs `sources` and `reds` (performer text and the shared parts), `questions-to-person.md` (lines 1 to 90), `RULES.md` (line starts), `trace.go`, `ask.go` and `FACTORY.md` by search.
- Comparison and night briefs were rendered by a throwaway test in the clone and compared with live.
- Run in the clone: `go test ./tools/free ./tools/rows ./tools/pages_check ./tools/record` (4 ok, before and after the fixes); `universality.py` (rc 0, twice); three probes.
- Not done: the two plan reviews, `TESTING.md` and the frame spec were not opened; no CI run read (none exists); no factory run on a project.
- The clone `/tmp/claude-0/s/673870711827/scratchpad/t-11115PEF-critic-1` now holds the six fixes uncommitted.
