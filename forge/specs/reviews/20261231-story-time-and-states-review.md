# Review: the checkers' time and many states of one behaviour (t-11811CWD, L-767CWD)

Branch w/t-11810CWD at 7aded5d2d against origin/main 3d84f6317.

section 5, the checkers' time: fit_with_fixes -- 0 blocking, 1 fix (S5)
section 6, many states: blocker -- 1 blocking (S1), 4 fixes (S2, S3, S4, S6); failure_class: spec
whole diff: blocker -- 1 blocking finding of 7

## Findings

**S1. Blocks. `manual-pass.md`, bullet "One behaviour in many states".** It counts "each place that shows the same thing" as a state, so a place may never be opened. Input: a switch hides works in two tabs; tab 2 keeps an old list. The tester walks tab 1, and an API that returns `hidden` agrees with the screen there and answers otherwise with the switch off. For tab 2 the same API says "hidden": passed, though tab 2 still shows the work. Every condition of the bullet is met. It also goes against `automate.md`: "seen at the place itself ... not only the data behind it". Text: R1, R2.

**S2. Fix before merge, high. Same bullet: nothing asks whether the state was set.** Input: the tap on switch 3 misses, the expected outcome there is "all still shown", the read says so: passed. The page wants a completion proof elsewhere, but this bullet names the read's output as the evidence. Text: R1.

**S3. Fix before merge, medium. The bullet contradicts three neighbours that stay as they were.** "The page's text or code shows that a thing is present, never that a person gets it"; "for a UI ... change, images before and after"; How checked, "After each step ... not from the presence of an element". The critic's line "not by presence" sends back every state read as the new bullet allows. Text: R1, R3, R4.

**S4. Fix before merge, medium. E11 is in the spec and the commit, not on the page.** The page says the read "must say what the screen said", not what to do when it does not. An agent mends its script and loses a real bug (stored one way, shown another). A read that comes out unexpected also needs a look before it is called a failure. Text: R1.

**S5. Fix before merge, medium. `assignments.yaml`, `story_test`, `second_tester`, `critic`: "a target or a check" is narrower than the old "anything".** The critic's work is five questions: sources left unread or green tests left unbroken "for lack of time" are neither. The wording came from the two earlier reviews. In all three rows and the spec:
> Short of such a limit, lack of time is no reason to leave a target, a check or anything else this brief asks for undone.

**S6. Fix before merge, low. "Only the reading is made quick" forbids what E12 allows** (another road to the action), and a browser or device can be taken for a state, against `compatibility.md`, "once on each top-tier target". Text: R1.

**S7. Fix before merge, low. Records.** The branch is not pushed and has no pull request, so no CI run exists: open a draft. The minutes in section 6 name no command or file. The two commits of section 6 name no invariants of `factory/RULES.md`.

## Replacement texts

R1, the whole bullet (S1-S4, S6), also in the spec:
> - One behaviour in many states (each switch on and off, each value) is walked on the screen in one or two of them: the ordinary one and the one most likely to look different. In the other states a quick read may take the place of the look at the result. Do in each the action that is itself under check (the way to it may be another than the person's, said so as the bullet above asks), then read, by the quickest means that holds what the expected outcome speaks of (the page as it stands, a query of the data, an API), the result and that the state was really set: an action that missed can look like a pass. Keep the output of that read: for these states it stands in place of the images and of the look at what a person has. Try the means on a state you walked before you send it over all: it must say what the screen said there, and say otherwise when the state is another. When it disagrees with the screen, find out why: a product that stores one thing and shows another is an observation; with no means that agrees, walk the states. A read that comes out other than expected is looked at on the screen before it is called a failure. A place is no such state: each place that shows the behaviour is looked at on the screen in at least one state; a browser, a device or a language is walked as its own page says. How a thing looks (its colour, its place, whether it can be read) is still looked at wherever it can differ. The pass says which states were walked and which were only read, and by what.

R2, How checked, the new line:
> - Where one behaviour was checked in many states, was each place that shows it looked at, and is it said which states were walked on the screen and which were only read, by a means that agreed with the screen on a walked one?

R3, How checked, the line "After each step, did you say" begins:
> - After each step, save in a state that was only read, did you say

R4, the critic's new line, on the page and in `craft-pages.yaml`:
> a state that was only read is named so, by a means that agreed with the screen on a walked one, and is then no breach of the line on presence; each place was looked at in at least one state, and nothing about looks rests on such a read

## Edges asked

1. E10: decided ("still looked at wherever it can differ"). E11: not on the page (S4). E12: left to the bullet above, against "only" (S6). Missing: a place never opened (S1), a state not set (S2), an unexpected read (S4).
2. The way to the screen: agrees but for S6. Presence and evidence by kind: contradict (S3). A claim that nothing changed: the control is there ("say otherwise"); proof that the action completed is not (S2).
3. Yes: the look at a second place (S1). The action itself: no, "do the action ... in each of them" holds.
4. All four quoted texts equal the spec's. `%(minutes)d` is gone from the three rows only; seven keep it, the seven the Go comment names. The docs sentence is true: ceilings stop a request between steps. The wording itself: S5.
5. `compatibility.md` (S6), `automate.md` (S1). No conflict: `test-design.md` on flags says which states, not how; the plan's brief wants one look by hand; the critic's question 4 wants "each place it names", which R1 now meets.

## Verdict lines

- one road: fit -- the story and the free request read the same page
- factory node: fit_with_fixes -- `project differs:` promises "walked as today", which the page lacks (S4); `free agent:` and harness answered
- otherwise: fit_with_fixes -- tried: a means not listed (a device log: kept, "quickest means that holds"), no means (S4), means and screen disagree (S4), a limit set by the request (holds)
- VARIETY: fit -- nothing blocks or defaults in code
- Architecture: fit_with_fixes -- invariants not named (S7); producer of `minutes` keeps seven readers
- tests: fit -- texts and one comment, none owed; no golden row holds the changed sentence
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- S3; page and `craft-pages.yaml` lists agree
- CODE QUALITY: none found: one Go comment, read whole
- class completeness: axes walked: briefs, craft pages, index row, docs, Go comment; neighbours: places, unset state, disagreement, unexpected read, looks; leftovers: none
- builder's `similar:` and `friction:`: n/a holds, no code
- replacement texts: R1-R4 and S5 re-read by eye against S1-S6 with four inputs (tab 2 stale, tap missed, no quick means, stored but not shown); not re-read: none
- probe: none -- texts and a comment, no new behaviour in code

## Trail

- Read: the diff, spec sections 5 and 6, both plan reviews (the first by search), `manual-pass.md`, `automate.md`, `deep-look.md`, `story.md`, `RULES.md`, the three rows whole, the build report; `FACTORY.md` and the other pages by search only.
- Script: each quoted text counted: 3 rows, 1, 1, 1 on the page; `%(minutes)` in 7 rows.
- `go test -count=1 ./tools/pages_check`: ok, 1.863s; the tree was clean after it.
- `gh pr list --head w/t-11810CWD`: `[]`; no `origin/w/t-11810CWD`.
- Transcripts, own rough count: the story's longest worker waited on tools 157 of 169 minutes, the free agent 70 of 89. The direction holds; the spec's exact figures (189 of 228, 56 of 85) and the 25 states in 40 minutes were not reproduced. The free agent did read the open page by a script after each switch.
