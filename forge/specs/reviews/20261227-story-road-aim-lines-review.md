# Review: the aim lines of the story's performers (t-11231JHC)

Under review: `forge/specs/20261227-story-road-part-C.md` at c2c4986a9, `{AIM}` and the sentence after it in 2.1 to 2.6.

aim: blocker -- R1: it claims the whole story whatever was asked, and opens every silence of the text
2.1 analyst: fit_with_fixes -- R3: "nobody after you will look for" is false in this same flow
2.2 planner: fit -- agrees with steps 2 and 5 of its row
2.3 tester: fit_with_fixes -- R4: "every later word ... rests on what you saw" is false, and proof is not named
2.4 second tester: fit_with_fixes -- R5: "the person's users" may not exist
2.5 critic: blocker -- R2: it asks for a return its own row forbids
2.6 report: fit_with_fixes -- R6: `unknown` has no place among the three
failure_class: spec
class completeness: axes walked: asked for less, limits and bans, work of another step, no users, no requirement, later parts, said twice; neighbours: the return, the answer turn, the five free rows (S1)
one road: fit -- one shared piece for every row, no language, project or case named
factory node: fit -- section 9 answers `project differs:` and `free agent:` for these rows; plain text, so any harness; R1 gives the person's word its road
otherwise: blocker -- R1; cases tried: "only the cases, run nothing"; a feature long delivered; a library; no requirement found; a check nobody made, met by the report's author
VARIETY: fit_with_fixes -- R5; nothing stops a stage
duplication and consistency: fit -- see "Said twice"
code quality: none found: no code in the diff
tests: fit -- none owed for role text; C1's walk already refuses a piece left unreplaced
probe: none -- texts of a spec, no behaviour to break
replacement texts: R1-R7 re-read; not re-read: none

## Findings

**R1. Blocks. `{AIM}`, line 26.** Two faults.

(a) "That takes every requirement collected and checked" against the head of the same brief, "where its results go and what they hold is as it says", and against 2.2, "Every requirement gets a check, or a `not_checked` with why". Input: "write only the cases, run nothing". The tester reads one sentence that demands every check and one that limits him; nothing says which wins. The likely wrong result: a run nobody asked for, or a report that calls the story unfinished.

(b) "Where the text below is silent, choose what serves this aim" has no bound. Input: the report's author meets a requirement with `not_checked`. His row says "you do not repeat them on the product"; a check never made is no repeat, so the text is silent, and the aim sends him to test, with no checker after him. The same sentence reads as leave for a harmful action on a shared stand that no line happens to forbid.

Text:

```
The aim of the whole story: the person can decide from its report whether what was tested may be delivered. For that, every requirement in the scope they gave is collected, and checked or named as unchecked with why; every pass and every failure has its proof; real bugs are found and none is invented. The person's words and every limit or ban come before this aim. Where the text below leaves a choice within your step, choose what serves the aim. The aim gives you no new permission and no other step's work.
```

"What was tested" also covers a feature with no change in it: the command `qa-story` takes "a story, a task or a feature".

**R2. Blocks. 2.5, line 184.** "no test stays in their project that is not worth keeping" against "Give it `send_back` only when a result, a bug, what a test proves or the verdict would change: there is one return, and taste is not worth it". An extra test changes none of the four. Input: two new tests that prove the same. To reach his stated purpose the critic must send one back, and the one return (about 0.5 USD) goes on it: the danger section 1 names. "No test" also takes in the project's old tests, which question 2 does not judge.

```
Your step is there so that the report can be trusted: a claim its proof does not carry, or a new test that adds nothing, is named before the report is written.
```

**R3. Before merge. 2.1, line 80.** "what you miss, nobody after you will look for" against 2.5, question 4, "Does a source say something no requirement holds?", and 2.3, "What the plan lacks becomes a new check". It also pushes the analyst to write doubtful rows and to ask more than step 4 allows.

```
Your step is there so that the story is judged by what was meant, not by what happens to be built: every later step starts from your list.
```

**R4. Before merge. 2.3, line 125.** "every later word about it, the verdict too, rests on what you saw" against 2.4, where the second tester makes "your own looks first", and 2.6, which loads his `findings`. It names seeing only, while the row's list asks for runs, evidence and links.

```
Your step is there to show how the product really behaves, with proof another can open: the verdict rests on it before anything else.
```

**R5. Before merge. 2.4, line 159.** "by the person's users": a library, an inner tool or a customer's product has none that are the person's.

```
Your step is there so that a missed bug or a false pass is found here and not after delivery.
```

**R6. Before merge. 2.6, line 211.** "what nobody checked" against step 3, "`not run`, `unknown` or `not_checked` is named with its reason". An `unknown` was checked and not settled; by the three words it is either lost or told as never checked. Step 2 has the right word, "not proven with why".

```
Your step is there so that the person sees at once what is proven, what is broken and what is left unproven.
```

**R7. Before merge. Section 9, the edge table.** The edge behind R1 has no row:

```
| the person asks for less than a whole story (cases only, one kind of test) | their words come before the aim; what they left out is `not_checked` or no `delivery`, with why |
```

## Seam and class notes

- **Later parts keep the aim.** Part A, "Text of a portion": a later portion is "the brief, the replies so far, then the row `moment`"; the return is "the step's brief" plus its row. So the head is never lost. At the return, the old aim pulls against "What was not sent back is finished"; R1's "every limit" settles it.
- **A stop.** Stops are the factory's, between steps; no sentence invites a role past one.
- **Writing outside one's step.** A second tester who writes a bug and a critic who tests are barred by the first lines of their rows; the aim meets no silence there. The report's author is the open one (R1 b).
- **No requirement found.** Section 9 has the row; "named as unchecked with why" agrees with it, the old "every requirement collected and checked" did not.
- **Said twice.** "A person can decide from" stands in the first line of 2.6 and in the aim. Harmless: one is the form of the report, the other the reason. No cut asked.
- **S1. Siblings, the free request.** None of the five rows says the aim of the whole request. What the stage is for: `free_check` says it; `free_final` half (final form, and what must outlive the request); `free_plan` says who reads the plan, not what it is for; `free_execute` and `free_onboard` do not say it. W-514PKP is still open with the Lead as executor and covers every stage: proposed as a node under it, owner the Lead, who gives the id. Not this round: the free texts are held by `golden.json`.

## Bytes

Added to one brief: the aim, a space, the sentence, two line ends. Hand-outs from section 7.

| row | row before, about | adds now | adds with the texts above | hand-outs |
|---|---|---|---|---|
| 2.1 | 3,231 | 412 | 652 | 1 |
| 2.2 | 4,563 | 409 | 623 | 1 |
| 2.3 | 4,263 | 426 | 647 | 4, 5 with a return |
| 2.4 | 3,216 | 400 | 607 | 2 |
| 2.5 | 4,403 | 447 | 673 | 1 |
| 2.6 | 5,774 | 406 | 622 | 1 |
| a story, no return | | 4,178 | 6,372 | 10 |

"Row before" is the row with its shared pieces put in and its slots empty.

## Spot-checks

- Aim 297 bytes, sentences 112, 109, 126, 100, 147, 106: counted by script from the commit, not from the working copy.
- "None of the five free rows says the aim": a search for `so that|aim|goal|purpose` in the five, and the heads read; positive control: the same search finds "the goal, the sources found" in `free_execute`.
- The delivery word is always given for a tested product, and the release stays with the person: `factory/craft/report.md`, "Left with you". The aim's "can decide" agrees.

## Trail

Read: part C whole; part A, sections on portions, the return and part C's needs; part B by search; `factory/RULES.md` by search; `factory/craft/report.md`, proven and left with you; `free_onboard` whole, the other free rows in part; W-514PKP. Not opened: `forge/FACTORY.md`, the frame spec. Commands: `git show c2c4986a9`, `git log -3` on part C (c2c4986a9 is the latest), a byte count in Python. Nothing in the package was run.
