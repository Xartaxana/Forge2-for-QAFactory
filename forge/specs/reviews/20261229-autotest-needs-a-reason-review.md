# Review: an autotest needs a reason (plan gate, t-11660CWD, 29.12.2026)

Base read: b345d4e6c. Nothing run on a stand, no test set run.

20261229-autotest-needs-a-reason-spec: blocker -- turned the right way round, but the plan's reason "the bug expected" is one every check has, B3 breaks the sentence it goes into, and nothing catches a check wrongly left by hand
failure_class: spec

**The question.** Does a test get written only where a reason earns it? Not yet (F1, F3). Does nothing that needs a test lose it? Not yet (F2, F4).

## Findings

Blocking:

- **F1. B1 "the bug expected" empties the rule.** The planner's page `check-selection` says "Each check rests on a defect you expect". So every check has this reason, and an `auto` can never lack one. W-964CWD says bugs, not expected ones. P2 says it rightly ("the bug it holds"); B1 and P2 differ. B2's bare "a bug" has the same hole.
- **F2. A check wrongly left by hand is caught by nobody.** The spec leans on "the second reader's own reading, as today". Today's brief lists `auto` to `manual`, to `person`, and `person` to `manual`; never `manual` to `auto`. That was bearable while a walk had to defend itself. Now "by hand" is enough, so the likelier mistake is the unlisted one.
- **F3. B2 lets a test through with no reason written.** An `auto` saying "Access rule." stays when the reader can think of a reason; nobody writes it down. P1 asks that it be "said for each test". B2 also fires only when `mode_why` "only says what is checked": any other empty reason passes, which the old text caught.
- **F4. B3 breaks its sentence.** The base goes on ", and so does the whole list when the plan has none." With B3 it reads "without it the check is walked by hand, and so does the whole list". The duty to record a list the plan lacks is lost. "There" also points at the `findings` row, not at the page.
- **F5. The critic still asks a walk to defend itself.** Question 2: "an expected result that no test holds, though a test could, and no row says why", against P1 "walked by hand, which needs no reason". The spec leaves this question untouched.
- **F6. The page keeps two lists of reasons.** Its next line also earns a test by a main path, a contract boundary, a risk signal or the project's definition of "tested"; P2 names none of the first three. The first paragraph, the first question and the criterion say only "many times, red, cheaper": a test the person or the project asked for is a finding by the critic's own criterion, and `project differs:` rests on exactly that reason.

Fix before merge, not blocking alone:

- **F7. `levels`** says "A check at the user-path level or walked by hand says whether a lower level is possible", and counts `manual` as a rung where "a level with no reason is a finding". The old rule again.
- **F8. The person approves tests without seeing their reasons.** `mode_why` has no `shown`, and the stop print takes only shown fields (`record/story.go`, `shown`). The Lead decides; I propose to show it.
- **F9.** The page's example "automated (runs on every build; observable)" names no reason P2 accepts. `docs/story.md` and `test-doubles` say the old rule.
- **F10.** P2 hands to a person only "what only they can judge"; the plan's brief also has quicker, and a stand you lack (W-964CWD: another environment).
- **F11.** The spec has no harness answer. Add: `harness: any -- texts and data only, none named`.

## Replacement texts

Applied to the base in place of the spec's own. P3 and B4 of the spec stand, but for P3's first words (R3). Inside the `.yaml` files a quote mark is written `\"`.

**R1**, `automate.md`, first paragraph (with P1 as the spec has it):
```
Test code is written only for what will run many times, is red or is cheaper as code even once, and only where
-> Test code is written only for what will run many times, is red, is cheaper as code even once or was asked for as code, and only where
```
**R2**, in place of P2:
```
- Every check has one disposition: walked by the agent, which needs no reason, unless it is one of these: automated, with its reason, also for a test added on the way; handed whole to a person, with what only they can judge, judge quicker or see on a stand you lack; not tested on purpose, with the reason; or unverifiable (no observable check exists, which goes back as a defect of the requirement, or the check waits for a question). The reason for a test stands beside it in the list of tests and names the later work likely to break it and what that work would touch (a main path, a contract or a risk signal of the next line says why it is likely), the bug it holds, what it saves against a walk, or who asked for it, the story or the project's definition of "tested" among them. What the check is about ("access rule", "this page has its own code") is no reason, nor is the defect it looks for.
```
**R3**, the page's How checked (the spec calls it by another name), first and second question:
```
Will each test run many times, guard a red or be cheaper as code even once, with a check
-> Will each test run many times, guard a red, be cheaper as code even once or answer a request for code, with a check
Is that reason said for each test, one added on the way among them,
-> Is the reason said for each test, one added on the way among them,
```
**R4**, the criterion and its twin in `craft-pages.yaml` (with P4 as the spec has it):
```
test code only for a check that runs many times, is red or is cheaper as code even once, observable
-> test code only for a check that runs many times, is red, is cheaper as code even once or was asked for as code, observable
```
**R5**, the page's example:
```
automated (runs on every build; observable)
-> automated (the fee table changes every year, and that change can break it; observable)
```
**R6**, in place of B1:
```
Give each check its `mode` by What to automate of your page on automation: `manual`, unless a test is earned or the check is the person's. In `mode_why` stands, for `auto`, the later work likely to break it and what that work would touch, the fault you already see in the code or an answer, why code is cheaper, or who asked for it, the project's rules among them; what the check is about is no reason, nor is the defect it looks for. For `manual`, "by hand" is enough; for `person`,
```
**R7**, in place of B2, and one clause after `a `person` check the tester could judge as cheaply becomes `manual``:
```
An `auto` needs a reason that page accepts, written in `mode_why`: the later work likely to break it, a fault already seen, a saving, or who asked for it. Where none is written and you can name one, write it (one `Plan changed:` row names all of these); where you cannot, the check becomes `manual`
```
```
; a `manual` check for which you can name such a reason becomes `auto`, with its tests in `planned_tests`
```
**R8**, in place of B3, after `, and so does the whole list when the plan has none.`:
```
 For each test you add, and each of a list you make yourself, the why is what earns a test by What to automate of the page on automation; a check you add with no such reason gets the mode `manual` and is walked by hand. An assumption neither earns a test nor bars one.
```
**R9**, `story_check`, critic, question 2, after `or an expected result that no test holds, though a test could, and no row says why.`:
```
 For a check walked by hand its mode says why, unless What to automate of the page on automation earns it a test: then name what earns it.
```
**R10**, `levels.md`:
```
A check at the user-path level or walked by hand says whether a lower level is possible: "lower level: impossible, <why>" or "lower level: <level>, <why>".
-> A check automated at the user-path level says whether a lower level is possible: "lower level: impossible, <why>" or "lower level: <level>, <why>". One walked by hand owes no reason for its level.
```
**R11**, `docs/story.md`:
```
A check that does not say why it is automated, walked by hand or left to a person is refused when it is written.
-> A check that leaves out why it is done this way is refused when it is written; for one walked by hand, "by hand" is enough.
```
**R12**, `test-doubles.md`:
```
stays a check walked by hand or by a person, with the reason.
-> stays a check walked by hand, or handed to a person with the reason.
```
**R13** (F8, the Lead's decision), `record-schema.yaml`: `"shown": true` on `mode_why`; and the stop's text:
```
what becomes an autotest and by which tests,
-> what becomes an autotest, why and by which tests,
```

replacement texts: R1 to R13 re-read in place; not re-read: none. Inputs traced: "Access rule." (CHK-44), "by hand" on a check that earns a test (CHK-6), a tester's added check with a bug (CHK-48) and without (CHK-53), a requirement on an assumption, a plan with no list.

## Edges

Each line: the spec as written -> with the fixes.

- texts read alone, W-964CWD: all four reasons stand in P2 -> kept; the main path and risk signals too (F6).
- a check with no reason: walked, never left out (P1, P2; the tester owes every expected result a result) -> same.
- a requirement on an assumption: B1 and B2 leave "gets its check like any other" -> same; R8 says it plainly, since the tester's "and its test too when nobody can be asked" would meet B3's "without it the check is walked by hand".
- the project asks for code: B1 and P2 yes, the page's first paragraph and criterion no (F6) -> yes.
- a test added on the way: B3 says so but breaks the sentence (F4) -> R8.
- the free request: its executor must read `automate` whole before the first autotest; the reason had no place to stand -> R2 puts it in the list of tests, which the page already sends to the report.
- contradictions: F1, F5, F6, F7, quoted there.
- the planner writes "by hand" to save itself: nothing named it (F2) -> R7, then R9; a bug found on that walk still gets its test by the tester's brief ("shown by a red check ... or why no test can show it").
- the 34 checks: next section.

## The 34 checks of thin6-story-2

Judged by `mode_why` alone; one reader's judgement, not a measurement.

| | checks | count |
|---|---|---|
| names a reason | 2, 7, 10, 12, 19, 24, 26, 27, 30, 31, 33, 36, 39, 40, 41, 42, 43, 45, 54 (barely: 7, 26, 36, 43, 45) | 19 |
| says what it is about, or where it comes from | 4, 8, 11, 13, 14, 15, 22, 32, 35, 44 | 10 |
| nothing written | 48, 49, 51, 52, 55 | 5 |

- The spec's text: **34 stay**. Each has an expected bug (F1).
- With the fixes: **about 24 stay as they are** once the last five say what they hold. The tests-needed review ties 48, 49, 51 and 52 to reds; 55 I infer from the same check of story-1. The other 10 stay only with a written reason. For 4, 11, 13, 35 and 44 one is easy to name; 8, 14, 15, 22 and 32 are the real candidates for a walk. So 24 to 34, likeliest near 29 (estimate).
- The spec says "about 7" say no reason; I count 10. The gain is a reason on every test, not many fewer tests. The live check should not expect a sharp fall.

## Standing lines

- Fit to the ground (Q1): W-981CWD is met in P1 to P4, not in B1 and B2. Silent points (Q2): F2, F8.
- Seams (Q3): sentences edited in place; the spec touches four files (its header says three), the fixes seven.
- class completeness (Q4): walked: page, twin criterion, planner, second reader, tester, critic, stop, schema, free briefs, docs. Left on purpose: `test-case` (a case for each check of any mode) and `test-code` ("Whatever could not be automated is said": a check nobody meant to automate is another thing). `manual-pass`, `report`, `check-selection`: nothing asks a walk for a reason.
- Tests (Q5): none planned, 0 code lines; no test pins a changed sentence. R13 changes the stop's print: run `./tools/free` too.
- DUPLICATION AND CONSISTENCY (Q6): F6. CODE QUALITY (Q7): none found: no code. Judgment in code (Q11): none.
- project differs: answered, but the page contradicts it until R1, R3 and R4.
- free agent: answered; not worse than one, which names no reason at all.
- harness: missing (F11).
- one road: fit -- no language, project or runner named; both flows read one page.
- otherwise: a reason of no listed kind ("the client's audit wants it") is "who asked"; an odd empty reason passed B2 (F3), with R7 it does not.
- variety: fit -- nothing blocks on an unknown value; the default to a walk is said on the page.
- probe: none -- a plan gate, texts only

## Spot-checks

- Every base sentence of the spec, and every anchor of R1 to R13, stands exactly once in its file at b345d4e6c. All were applied together to copies in memory: both `.yaml` files still parse, and the changed passages were read in place.
- 37 live checks, 34 `auto`, 3 `manual`, 5 with no `mode_why`, all five from `story_test`: reproduced. Live = named in no `replaces`.

## Trail

- Whole: the spec, `automate.md`, `RULES.md`, `FACTORY.md`, the tests-needed review, both words, the briefs of planner, second reader and tester, the critic's questions, the second reading, the stop. By search: other briefs and pages, `levels.md`, `free-stages.yaml`, `record-schema.yaml` (`checks`), `stop.go`, `story.go`.
- Sibling search: `git grep -n -i -E`, "by hand|manual|automated|walked by" within 160 characters of "reason|why", both orders, over `factory/craft`, `docs`, `data`, `START.md`; the old sentence of `automate.md` came back as the control. A rule told in other words would be missed.
- Of the run folder only the CHK rows of `record.yaml` were printed. No test run.
