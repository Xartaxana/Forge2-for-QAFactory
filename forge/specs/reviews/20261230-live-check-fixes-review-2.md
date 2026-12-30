# Second review of the live check's fixes (t-11690CWD)

sixteen texts, f327d8af2 to 9f78992a3: blocker -- all are in as written, but a requirement the person only takes back still counts and weighs in the verdict (G2). failure_class: spec (a hole in the first verdict's own R3)
a risk to accept, 9f78992a3 to 677dfa401: blocker -- the person is asked to accept a risk and a "no" has no outcome: the next report again says that accepting is what is left (G1). failure_class: capability

The coordinator replaced part (b) during the review: 9bf5d14ce is judged only through 677dfa401. Both blockers are mended by words, no code. Each fence is a fragment inside one line, not an applicable hunk: `-` stands exactly once in the file at 677dfa401.

## Findings

**G1. A refused risk, a grave bug and an agreed assumption fall outside the new kind. Blocks.** `craft/report.md`, Left with you and the third line of the word. Four inputs:
- The person answers "no, this must be fixed". The third line asks only that they "did not say that they accept it", so the word stays "once you finish what is left with you", with accepting the risk as what is left. That is untrue, and nobody is asked again. The page on questions wants a price under each answer, and none is given for this one.
- A critical bug breaks a requirement. The kind names no gravity, so the author asks them to accept it too, and "a yes takes them off the word" promises what the first line does not give.
- An assumption the person confirmed. "An expectation of your own, which nobody asked for" fits it and does not fit it, though the first stop tells them "Every check and the verdict are counted against this list". Two testers give two words.
- A page read as a source asks for something outside this request, which fails by a medium bug. The third line catches it; the point below calls it a fault beside the word.

The kind and the line also define the same thing twice, in different words. One definition is enough.
R17, `factory/craft/report.md`:
```diff
-a risk to accept (what was asked for and does not hold, in the requirement's words, with its bug; ask once, for all of these, among the open questions: a yes takes them off the word; a bug against an expectation of your own, which nobody asked for, is not one).
+a risk to accept (something the person asked for or agreed to, or a source of this request asks for, does not hold in what this request tests, whole or in part, by a bug no graver than medium: give the requirement's words and the bug, and ask once, for all of these not accepted yet, among the open questions; one they accept stays a bug and no longer moves the word, one they refuse makes it "not ready"; a bug against an expectation of your own that nobody confirmed is no such risk).
```
R18, `factory/craft/report.md`:
```diff
-or something the person, or a source of this request, asks for does not hold, its bug is no graver than medium, and they did not say that they accept it: then what is left is to accept that risk. Name each check and each risk;
+or a risk to accept, as described above, is not accepted yet. Name each check and each risk;
```
R19, `factory/craft/report.md`:
```diff
-whoever found it and whenever;
+whoever found it and whenever; or the person refused a risk to accept;
```
That a refusal gives "not ready" is my reading of the owner's word; the choice is the Lead's. Some outcome has to stand there.

**G2. A requirement taken back with nothing in its place has no order. Blocks.** `assignments.yaml`, story_report step 1. Input: while the report is written, "forget the sold-out rule, we dropped it". Nothing is added or changed, and "an older requirement that yours goes against" needs a new one. The author may not end the row, the print calls it broken, and step 3 binds the report to that print: the verdict rests on a requirement the person dropped. This is F1 of the first review by its other door; R3 there was mine and too narrow.
The same sentence leaves out the older requirement's green test. It guards the old behaviour, counts as passed, and turns red when the product is put right, and nobody says so.
R20, `factory/data/assignments.yaml`:
```diff
-An older requirement that yours goes against keeps its row, which you may not end: say in the report, and under the print of step 2, that the person's later word took its place, though that print still counts it; neither
+An older requirement that yours goes against, or that they take back with nothing in its place, keeps its row, which you may not end: say in the report, and under the print of step 2, that the person's later word stands against it, though that print still counts it, and name the tests that still guard it; neither
```
R21, `factory/data/assignments.yaml` (the tester who takes in the list's reply is the first who may end that row, and has no order to):
```diff
-revise the author's rows, do not write them twice.
+revise the author's rows, do not write them twice. An older requirement that a later word of theirs goes against or takes back is ended, with the checks on it alone; its tests are changed to that word or dropped.
```
R22, `factory/docs/story.md`:
```diff
-and one that goes against an older requirement is said to stand in its place; the list of open questions then offers to have it tested in full.
+and the list of open questions then offers to have it tested in full. An older requirement it goes against, or one you take back, is named as such and does not weigh in the verdict.
```

**G3. Step 6 undoes step 1.** Fix before merge. "Last of all" the author sees that "the verdict of the report and of save.json are those of this print", and the print still counts the older requirement.
R23, `factory/data/assignments.yaml`:
```diff
-the verdict of the report and of save.json are those of this print:
+the verdict of the report and of save.json are those of this print, but for what step 1 says of a later word:
```

**G4. An accepted bug can be ended as "right".** Fix before merge. Both briefs that take in the list's reply know two answers: a behaviour called wrong, and one called right, which "ends its bug" or makes it "no defect". "I accept it" is nearer to the second. Then the bug leaves `defects` and the report, and the requirement still fails.
R24, `factory/data/assignments.yaml`:
```diff
-one they call right ends its bug, with the answer as the reason;
+one they call right ends its bug, with the answer as the reason; a risk they accept or refuse ends nothing, its bug and failed result stay;
```
R25, `factory/data/assignments.yaml`:
```diff
-a defect it withdraws is marked withdrawn with their answer as the reason;
+a defect it withdraws is marked withdrawn with their answer as the reason; one whose risk they accept or refuse stays a defect, and only the verdict may change;
```

**G5. The evidence of a bug the author finds himself is forbidden.** Fix before merge. "These sections get no row from you" covers `evidence`, while step 5 lets him add a bug, whose `proof` may name evidence. My R4 did this.
R26, `factory/data/assignments.yaml`:
```diff
-these sections get no row from you, not even a `none`.
+these sections get no row from you, not even a `none`, but for the evidence of a bug you found yourself.
```

**G6. Project criteria that allow bugs.** Fix before merge. An item on "how many bugs are allowed" takes the place of "the line above on the same thing". Two lines now speak of bugs. Under "no critical or major bugs" one tester drops the risk and says ready, another keeps it; under "up to three low bugs" the same.
R27, `factory/craft/report.md`:
```diff
-(how many bugs are allowed, how much must be checked),
+(how many bugs are allowed, how much must be checked; a bug such an item allows in so many words is a risk already accepted, one it says nothing of is not),
```

**G7. One check for many alike places reads as all of them.** Fix before merge. The bound stands in the check alone; `--chain` and the report print the requirement's words. So "works as before on the pages that use it: holds" speaks for a hundred pages after three looks.
R28, `factory/data/assignments.yaml`:
```diff
-Many alike are one requirement and one check, which names one place of each kind to open and how many it stands for.
+Many alike are one requirement and one check; both name one place of each kind to open and how many it stands for.
```

**G8. The builder's report.** Fix before merge, no text for the package. Row 1 of its table still says "or a try that failed", which R9 took out. The invariants are described and not named by their AR-n. No `otherwise:` answer covers the risk refused, accepted in part, or left unanswered.

## The first verdict's findings

- F1: mended for a word that adds or changes (R1, R3 in place); a word that takes back: G2; the last look back at the print: G3
- F2: mended; "once", and "no other but your own of step 1" (R3, R5)
- F3: mended; the text asks for a `requirements` row (R1)
- F4: mended; the tester's order and the second report's part (R7, R8); an older requirement is still not ended there: R21
- F5: mended; planner and second reader (R9, R10)
- F6: mended for the cost (R9); what the report then says: G7
- F7: mended; the sentence begins "When the finished answer holds a verdict" (R11)
- F8: mended; "with no number of your own" (R6)
- F9: mended; "can and tells you when it ends" (R12)
- F10: mended; the sentence stands in `impact-analysis.md` (R15)
- F11: mended; `links` closed to the report step in text, schema and test (R2, R13, R14); the none-rows sentence is too wide: G5
- F12: mended (R16); R22 replaces it
- F13: in part; `otherwise:` is there, the AR-n names are not: G8

## Edges

- the author's own bug, no late requirement: does not hold: G5
- a late word against an older requirement with a green test: the older one is kept out of the verdict and still counted by the print, which the report says; of the test nothing is said: G2 (R20)
- a late word that only takes back: does not hold: G2
- the report made again after the tester revised the author's rows: holds; `Revise` puts a new row in place of the old, `addedLine` counts live rows only, so it is counted once; "in no `requirements` row yet" keeps step 1 from taking it again
- a go_on over places left out: holds; the text says such an agreement is no word on them, the planner writes the check and asks nothing, and the plan's own stop shows it
- one check for many alike, a fail at one: holds; the result fails, and `red-analysis.md` has the tester look at the neighbours for the same cause before the bug is written; a pass: G7
- a background run whose end is not told: holds; such a harness runs the step in the foreground (R12)
- an unmet requirement and checks left at once: holds; one line, "name each check and each risk"; after a yes the check alone keeps the word
- a critical bug and an unmet requirement: the word holds, "not ready" comes first; the question asked beside it does not: G1
- the person accepted already: holds, at a stop or in an answer; R17 asks only for those not accepted yet
- accepts a part: holds with R17, which speaks of each risk by itself
- refuses (not in your list): does not hold: G1
- does not answer: holds; the word stays, the question stays open and is not asked again
- nobody is asked: holds; the word stays and the question is carried in `questions_open`
- a small bug beside a requirement that holds: holds; it is counted beside the word
- a requirement that holds in part: the print says `broken`; the page did not say it for a free request: "whole or in part" in R17
- a free request whose bugs rest on common sense alone: holds; none is a risk to accept, medium and low ones stand beside "ready"
- an assumption the person confirmed: two readings: G1 (R17, "agreed to", "nobody confirmed")
- project criteria that allow low bugs: two readings: G6
- a form with only pass and fail: holds; never its best word, so `fail`, with this page's word beside it
- a second pass turns the word in the report and save.json alike: holds for the story (its second-report part and step 6) and the free request (its fourth step); what the tester or executor does with the bug: G4

## Seam and class notes

- fit to the spec (Q1): the owner's second word is in: no fifth word, no code; G1 is what it left open.
- silent points (Q2): refusal, gravity and agreed assumptions were silent and not answered: G1.
- seams (Q3): additive; `gates.go` and its test are again as at 9f78992a3.
- class completeness: walked the person's answer (accept, refuse, part, none, taken back), the moment of the word (report, closing list, second report), the story beside the free request; open ones are G1 to G7.
- tests (Q5): fit; no row added by (b); after R14 the add-only test still kills its mutant.
- DUPLICATION AND CONSISTENCY (Q6): the risk was defined twice in `report.md`; R18 leaves one. The third line's new name stands alike in `report.md` and `questions-to-person.md`; the recorded word is explained in both briefs and `free-request.md`. `factory/data/dashboard.yaml` and `forge/FACTORY.md` name no delivery word; the dashboard prints the recorded one with its reason.
- CODE QUALITY (Q7): none found: no code in either range but one test row shortened.
- hygiene (Q8): `diff --check` clean. Ratchets (Q9): no row in the diff.
- architecture (Q10): the record's schema and its readers as in the first review; naming: G8. VARIETY: no unknown value blocks or stops.
- roles and code (Q11): fit; judgement stays with the author.
- one road (Q12): fit; no project, language or harness is named; both roads read one page for the word.
- factory node: `project differs:` and `free agent:` answered, the first true only with G6; harness: fit.
- otherwise: tried: a risk refused (G1), a requirement taken back (G2), "accept" between right and wrong (G4), criteria silent on medium bugs (G6).
- what can go: the second definition in the third line (R18, 134 characters less); nothing else found that goes without loss. All twelve texts together add 233 characters to `report.md`, 507 to `assignments.yaml` over five briefs, 38 to `story.md`.

## Spot-checks

- R1 to R16: a script read the 16 fences of the first review: each `+` stands once at 9f78992a3 and at 677dfa401.
- "No code": `git diff --stat 9f78992a3 677dfa401` names six files, the only one under `factory/tools` being `golden.json`.
- probe: `mutate_once.py --root <own clone at 677dfa401>`, `factory/tools/record/edit.go`, the add-only refusal kept for `bugs` alone, `--test TestReportOnlyAdds`: control PASS, `outcome: killed` at `record_test.go:351`. A clone, because the Lead runs tests in the worktree.

replacement texts: R17 to R28 re-read in place; not re-read: none. Traced: a yes, a no and no answer to the risks, a yes to a part of them, a yes with a check still left, a critical bug beside a risk, an agreed and an unconfirmed assumption; a late requirement added, changed and taken back, and none. No text was tried on a live agent.

## Trail

- Read whole: the first verdict, the builder's report, `report.md`, `story.md`, `record-schema.yaml`; from `assignments.yaml` the briefs of the plan, the second reader, the critic, the report, `free_final`, both stops, the closing list, both answer lists, both second-report parts, midwork, the check's return, the counts part, the last words of the chat; the tester's first part. In part: `START.md` (Work on one request), `questions-to-person.md`, `impact-analysis.md`, `RULES.md`, `gates.go`, `back.go`, `edit.go`, `trace.go`, `testing.go`, `record_test.go`, `red-analysis.md`, `forge/project/ROLES.md` (critic).
- Not read: `forge/FACTORY.md` whole; searched for the delivery word in both languages, no hit on it (the same search finds the word in `factory/`).
- Own clone at 677dfa401: `ok factory/tools/record 7.299s`, `ok factory/tools/rows 3.064s`. With R17 to R28 put in by a script (each `-` found exactly once): `ok factory/tools/rows 2.771s`, `ok factory/tools/record (cached)`, `ok factory/tools/free 40.793s` (`-run 'Story|Report|Answer|List|Final|Verdict'`).
- Not done: the whole test set, a story run, CI and its ratchets.
