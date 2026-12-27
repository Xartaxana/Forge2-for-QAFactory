# Review 3: the aims after the owner's words W-882JHC (t-11234JHC)

Under review: `git show 6793a50c4 -- forge/specs/20261227-story-road-part-C.md`, with the line of `free_check` as 7b0d0c74a leaves it, and the owner's edge "go through our tests and make them twice as fast".

verdict: blocker -- F1, F2, F3, F4 (4 blocking, 6 to fix before the build)
the common aim: blocker -- F1: its guards no longer stand above the story's aim; F5: two of its words are wrong in a row that reads it; F10: it ranks a wish above the quality the wish would cost
the story's aim: fit -- carries "how good it is"; safe for a person who asked for less once F1 stands
the critic's line: fit -- names undone work beside the two old things; no pull to a return for taste
the critic's question 4: blocker -- F2: work found missing may not go back; F3: he cannot see what was taken out of the plan
the report's line: fit_with_fixes -- F6: speaks of the product, not of what was tested
the report's step 3: blocker -- F4: a judgement with no bound beside the verdict; F7: "however many" against a form's limit
free_final's line: fit -- agrees with "At most 10 entries" of its row, since the answer's file holds the rest
free_check's line (7b0d0c74a): fit_with_fixes -- F10: "changed" is right; a test taken out is neither written nor changed, and "missed on the product" has no bound
tests twice as fast: fit_with_fixes -- F10; stage by stage below
the sections the critic loads: fit -- all twelve are in the schema built on `w/story-road`; F8: two texts still name the old list
failure_class: spec
class completeness: axes walked: work that tests nothing, tests made faster, asked for less, a tracker as a place, places not filled yet, a check done by another means, a row ended by the tester, an eleventh question, a form with a limit, nothing tested, the onboarding; neighbours: `report.md`, the other lines of 2.8, the return, the answer turns
one road: fit_with_fixes -- F4: what a report holds stood in the story's row alone; it goes to the page both roads read
factory node: fit -- plain text, any harness; `project differs:` and `free agent:` stand in section 9 and 2.8
otherwise: blocker -- F2; cases tried: `send_back`: planned cases missing; ten questions: the eleventh (F7); "by hand": a browser tool; six places: a tracker; "the person's words come first": a wish that costs checks (F10)
VARIETY: fit -- nothing stops a stage; F10 asks the person only about a price to quality
duplication and consistency: fit_with_fixes -- F4; `{STORY}` in six rows is the way `{HEAD}` goes
code quality: none found: no code in the diff
tests: fit -- none owed for role text; C1's walk refuses a piece left unreplaced
probe: none -- texts of a spec, no behaviour to break
replacement texts: F1-F10 re-read; not re-read: none

## Findings

**F1. Blocks. The common aim's guards.** "they and every limit or ban come before **this aim**" against the next piece, "The aim of a story: ... every requirement in the scope they gave is collected, and checked ...; real bugs are found". Before this commit these were one text and the guard stood over it; now it stands over the quality sentence alone. Input: a story, "write the cases, run nothing". This is the fault R1 of the first review blocked. F1, F5 and F10, one text:

```
The aim of the whole work is the quality of the product that gets delivered: QA answers for it. The request and the person's answers say what is asked this time; they and every limit or ban come before every aim in this brief. Where what they ask can be had only at a price to that quality which they do not name (a check lost, a failure hidden), do what can be done without paying it and ask the person about the rest. Where the text below leaves a choice within your step, choose what serves the aim. No aim widens what was asked or what you may do, or gives you another step's work.
```

**F2. Blocks. Question 4 against the bar.** "does each place in `delivery` hold what it was to hold" against "Give it `send_back` only when a result, a bug, what a test proves or the verdict would change". Input: the plan the person approved puts the cases in `docs/cases`; the tester left them elsewhere, or wrote why there are none. None of the four changes, so the critic may only remark. The report's author is told "name them, do not write them again", and his gate lets him revise the row to no place. The person gets no cases, and nobody was allowed to make them.

```
Give it `send_back` only when a result, a bug, what a test proves or the verdict would change, or when something the plan or a requirement asked for is missing and the tester can still make it: there is one return, and taste is not worth it.
```

A check done another way whose result still stands is a remark by this bar.

**F3. Blocks. Question 4, "Was every check done as the plan says".** Part B: `checks`, `targets` and `delivery` are written by `story_test` too, and "`load` shows live rows only". Input: the tester ends CHK-9; its requirement keeps CHK-3. The gate passes, the trace says nothing (it prints only settled fails), and the critic reads the tester's plan as the plan. Ids are never reused, so a gap shows it. Three more things in the same text:
- "Has every target its account" is already asked by the gate (`account`); the reason of a `not_looked` is the critic's.
- "by hand" needs its meaning: `manual-pass.md` calls an API call or a script in place of the screens a road the person does not take. A browser tool walked step by step is a hand walk.
- A tracker is never filled ("Send nothing out"); a copy stands for it. As written, each such story gives a false finding.

```
4. Is the work whole against the plan and the requirements? Was every check done as the plan says, at each place it names, one marked `manual` by a person's steps, whatever tool makes them? A number missing among `checks`, `targets` or `delivery` (`load` alone prints the last one given) is a row changed or ended: open it with `load --id`; does what stands now still ask for as much, and if not, who asked for less? Does each place in `delivery` hold what there was to put there, or a copy when the place is a tracker or outside (the requirements, the questions and the report come after you)? Has every requirement a check that covers it, and a result? A `-` in the trace, a `not_checked`, a `not_looked`, a `none`, a `not run`: does the reason hold? "The story was too big" holds only when the person said what comes first (above, or a `sources` row that names the question). Does a source say something no requirement holds? For results reached by hand and a pass on a run that did not finish, open the evidence (`load --id` of the result, then of what it names): does it show what the row says?
```

Part B section 6, the row `load`, gains: "the range runs to the last number given, ended rows too" (N4 is not built). Without it an ended last row is not seen.

**F4. Blocks. Step 3, "Say in a few plain words how good what was tested is: where it holds, where it is weak and what that risks".** Against `report.md`: "Keep three things apart: proven ..., reviewed only ..., not proven", and one rule that gives the verdict's word. Input: 8 of 12 requirements proven, 4 not run. "Good quality overall" beside "ready once you finish the checks" is a second verdict, by no rule, over what nobody tested. And what a report holds has one home, the page: a free request that tests a product reports by it and would not say how good the product is, though quality is its aim too. Take the sentence out of step 3. In `factory/craft/report.md`, the point "Whatever the form", after `the three outcomes and "left to you";`:

```
in a testing request, beside the verdict and in a few plain words, how good what was tested is: what holds (only what is proven), what is weak and what that risks, each from the facts this report gives; it explains the verdict's word and is never a second verdict, and where too little was tested to say, it says so;
```

In its sample, a paragraph after "Verdict", since performers follow the sample:

```
**How good it is.** The cancel itself holds: in time, twice in a row, from two tabs, and against another member's booking. What people see afterwards is weak: a member may come to a slot they no longer have. The reminder email is not known.
```

The page joins the owns of C1. The fourth pass measures it on both roads.

**F5. Before the build. The common aim, two places** (text in F1).
- "The person's words say what is asked this time": `free_onboard` reads this aim, and its request is "(the factory's own)".
- "The aim adds no work nobody asked for" against 2.3, "The list is the least, not a limit", and `free_check`, which exists to look where nobody did. A tester who weighs one more look reads that nobody asked for it: the dangerous way, a missed bug. What must not grow is the request, not the looks within it. "Rename these tests" stays guarded: no test run of the product is added.

**F6. Before the build. The report's line.** "how good the product is" against the story's aim, "what was tested", and the page, "Name the boundaries". Input: a story of one screen.

```
Your step is there so that the person sees at once how good what was tested is, what is proven, broken or left unproven, and every question and unclear point still open.
```

**F7. Before the build. Open questions, two limits.**
- "stands in the report, however many there are" against the page, "The form the request or the project sets wins, its limits too (three sentences stay three)". In step 3, in place of the sentence:

```
Every open question and unclear point is in it, however many, a line each with what it means for the verdict; where the form's own limit leaves no room, the report says how many there are and where all of them stand: in the place `delivery` names for questions, or, with none, in your last message.
```

- "`questions_open`: at most 10" against "each `findings` row that begins `Open question:` ... is one". With the eleventh both cannot hold, and the closing list does not say that more are open. `free_final` has the way out; the story's text gets it:

```
`questions_open`: at most 10, first the one whose answer changes most; each `findings` row that begins `Open question:` and is still unsettled is one; none that a source or a reply settles. When more are left, the last entry says how many and names the file that holds them all, in this order and with these numbers.
```

**F8. Before the build. Two texts name the critic's old list.**
- Part C section 11, B section 13: "the critic (`requirements`, `sources`, `reds`, `findings`)" becomes "the critic (`requirements`, `sources`, `targets`, `results`, `delivery`, `reds`, `findings`)".
- Part B section 3, "read by": C is absent at `targets` (`name`, `weight`), `checks.mode`, `delivery.path`.

**F9. Before the build. The price.** The critic now loads `checks` and `results`: about 51 KB by the estimate of part B section 10 (36 and 15), some 13,000 tokens in his context to the end. Section 7 has 0.3 USD of slack and no word of it. After the paragraph "**The weak line is testing**" add: "The critic loads `checks` and `results` whole since W-882JHC, about 13,000 tokens (estimate): M2 shows his hand-out apart."

**F10. Before the build. "Go through our tests and make them twice as fast".**
- The common aim says the person's words come before quality. They say "twice". Where shared setup and parallel runs give 1.6, the executor who takes three slow tests out has followed the order of the brief. Behind him stand `test-code.md` (a test gone from the run names where its asserts live now) and the field `lost`, but both speak after the loss, and the page accepts "its reason in its own words": "too slow" is one. The new sentence in F1 turns the order round for a price the person did not name. "Delete these three tests" names it, so nothing is asked.
- `free_check`: "wrote or changed" does not name what is gone, the very loss to look for here: no file is left to open. And "missed ... on the product" can be read as everything on the product, since nobody was asked to test it.

```
Your step is there so that what the first tester missed or got wrong in doing what was asked, on the product or in what they wrote, changed or removed, is found here and not by the person later.
```

| stage | read for this request | fits |
|---|---|---|
| `free_plan` | care goes to the speed, "nothing the person asked for is lost"; his row makes `tests_product` false here | yes, with the common aim of F1 |
| `free_execute` | done, with proof: times before and after, the same checks still run; "where a product is tested" does not hold | yes |
| `free_check` | a lost or weakened check, a time that is not shown | with the text above |
| `free_final` | the speed reached or not, what was given up, the open question about the rest | yes |
| `free_onboard` | not on this road | yes |

No line sends a stage to test the product. The row of the plan does send the checker there a little: `test-code` is "added to the pages about the product and in place of none". That is the row as measured, not the lines; 2.8 changes nothing else in it, and the line above holds the checker to what was asked.

## Seam and class notes

- **What the second review guarded.** The common aim no longer binds a small request to requirements and checks: its F2 is held better than before. Gone from the free request: "done, or named as not done with why". The rows hold it (`not_done` of `work.json`, `free_final`'s line), and "none is invented" too ("said to be unconfirmed").
- **Requests that test nothing.** Rename, cases, a question: quality adds no work once F5 stands. "In doubt between two routes take the heavier" is the planner's own rule and stays as strong as it was.
- **`report.md`, Outcome and How checked.** Read against the change: open questions, observations and assumptions stand there already, and "the answer first" takes F4 in. No edit there.
- **The answer turn.** `part_final_again` brings "the report, both lists" in line: with F7 the numbers agree.

## Bytes

Counted by script against the texts before 6793a50c4.

| brief | as committed | with the texts above |
|---|---|---|
| story, steps 1 to 3 and the second tester, each | +20 | +246 |
| critic | +407 | +1,051 |
| report | +319 | +733 |
| `free_plan`, `free_execute`, `free_onboard`, each | -322 | -96 |
| `free_check` | -311 | -52 |
| `free_final` | -277 | -51 |

The aim: 681 before, 359 as committed, 585 here; the story's piece 341. The page `report.md` gains 559, read by the last step of both roads.

## Spot-checks

- The twelve names against `record-schema.yaml` of `w/story-road` by script: none unknown; not loaded: `understanding`, `assumptions`, `added_pages`, `runs`, `evidence` (the last two are opened by id). `story_test` may write `checks`, `targets`, `delivery`: read from the same file.
- Ids not reused: the comment of `nextID` in `tools/record/story.go`, "counts every row of the section, replaced and ended ones too".
- That `load --id` shows an ended row with its reason is part B's text; the verb is not built.

## Trail

Read: both commits; part C whole; part B, all but a few lines of section 8; both earlier reviews; `report.md` whole; the five free rows and their parts; `manual-pass.md` in part; `ask.go` 395-475; W-882JHC, D-161CWD. By search: `test-code.md`, `automate.md`, `factory/RULES.md`, part A, `questions-to-person.md`, `trace.go`, `story.go`. Of the frame spec only the headings. Not opened: `forge/FACTORY.md`. Nothing in the package was run; nothing but this file was written in the repository.
