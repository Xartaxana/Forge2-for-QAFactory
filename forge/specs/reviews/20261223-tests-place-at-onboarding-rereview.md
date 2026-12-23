# Re-review: the tests' place is asked once, at onboarding (t-10861IMT)

Reviewed: the fix diff 41d83d32..96654da2 (`factory/` and the spec).

## Verdict

fix diff of F1-F9: blocker -- the F4 fix removes the limit of 10 onboarding questions for any repeated pattern (N1), and the new question asks about "test files" while the answer covers every file of the pattern (N2). Both fixes are small.
failure_class: capability

- F1 closed: fit -- `onboarding.md:25`: test files only, else a name pattern, never a folder with product code. Its sibling is N3
- F2 closed: fit -- `free.go:235`, `changes.go:152`: status and brief print the same rows, in order, through `testPlaces`
- F3 closed: fit_with_fixes -- request, page and performer row all take the permission out of the numbered list; N5 is left
- F4 not closed: blocker -- the dead end is gone, but see N1
- F5 closed: fit -- the allow line says "any part you refused before included"
- F6 closed: fit_with_fixes -- "on every branch", "on branch main" and the deny line are right; N2 and N4 are new
- F7 closed: fit -- both surviving mutants are now killed
- F8 closed: fit -- the line under "After you update" is enough: not asked from the start, asked at first need, holds for the current branch. It was already there at 0d7f7a84; my first review missed it
- F9 closed: fit -- `banLineDeny`
- tests: fit_with_fixes -- one row holds N1 in place
- one road: fit -- no language, project or harness name in code; the name patterns on the page are examples
- factory node: fit -- `project differs` and `free agent` stand in the spec; nothing reads a harness profile
- VARIETY: fit -- no unknown value stops a stage
- DUPLICATION AND CONSISTENCY: none found: `changes allowed`, `not allowed`, `branchWords`, `standing(` grepped over `factory/`; `testPlaces` replaced `places()` and the status loop
- CODE QUALITY: fit
- ratchet rows raised: none in the diff

## Findings

**N1. Blocks. `factory/tools/free/ask.go:232`: a pattern asked once can be asked again without limit.**
The condition looks only at the pattern, not at whether or how the person answered. My run, onboarding request, 9 numbered questions and one ban question asked (10 in all):
- four more asks of `tests/**` while the first is still open, each file holding "1. Which stand? 2. Which account? 3. Which browser?": all recorded;
- after a typed `deny`, three more asks of `tests/**`: all recorded, 17 in all.

So yes to both of your questions: more questions can pass, and a refused place can be asked again and again. The limit is the owner's word (W-651LOQ), made because a run went around it.
The other side is also wrong: `requestAsked` counts the repeat. Ban ask, answer in words, repeat, then 9 numbered -> "2 are asked so far and this ask holds 9", refused, though only 10 different questions exist.
Fix: free a repeat only when the last question with this pattern is answered and no reply of it starts with `option: `; count such a repeat as 0 in `requestAsked` too, by one shared helper.
`ask_test.go:381` must change with it: its comment says "words answered it", but nothing in the test answers. Answer in words first, then assert that a repeat of an open question and of a denied one is refused.

**N2. Blocks. `factory/data/assignments.yaml`, `ban_question` text: "the test files that match `%(glob)s`".**
With `src/**` and `src/login.ts` beside `src/login.test.ts`, a reader takes this as "only the tests in src". An `allow` covers `login.ts` too: code matches the pattern and does not know what a test is. The old text said "the files that match", as spec item 7 does.
Fix: "May the agents create and change the files that match ... ? The stage asks this to write tests."

**N3. Fix in this round, does not block alone. `assignments.yaml`, `part_ask`: the first-need road lacks F1's rule.**
It says only `--glob "<the test files to change, below the project root>"`. Projects known to 1.0.0 all take this road, and the `allow` lasts for later requests on that branch. Nothing there warns against `src/**`.
Fix: add "a pattern that covers test files only, never a folder with product code in it".

**N4. Does not block. The option lines still make a first-time reader stop.**
- "delete the lines whose pattern covers the files in `.light-factory/opened.jsonl`" reads as if the files were in that file. Say: "to take it back, open `.light-factory/opened.jsonl` and delete the lines whose pattern covers these files".
- "they may, now and in later requests, any part you refused before included" has no verb. Say: "they may create and change these files, now and in later requests, also where you refused before".
- "kept as a patch": say "kept as a patch (a file that holds the changes)".

The rest is plain: what is asked, that reading is free, how many files match, one word to answer.

**N5. Does not block. `assignments.yaml:207`, `part_onboard_request`: "the permission to change test files is one of the 10".**
It is said without a condition, while the page leaves it to first need when no pattern of tests is found. A weaker model may ask it in a project with no tests. Fix: "when the page has you ask it".

## Seam and class notes

Surface: the ban question asked again, and the words that describe its scope.
class completeness: walked state of the earlier question (open, answered in words, deny, allow), order (ban first, numbered first), another pattern (still refused by the limit), text with its own numbers, branch words (named, every, no repository), pattern kind (folder, name pattern, mixed folder), both roads (onboarding, first need). Not walked: a repeat from a second onboarding request; by reading it is counted, because only this request's questions are looked at.

An ordinary request never had a limit; there `part_ask` restrains a repeat after a refusal in words only. That is unchanged.
A ban question counts as one whatever numbers its text holds: spec item 3 decides so, and with N1 fixed it stays bounded.
Spec items 5 and 6 still carry the old words "open" and "kept closed"; item 7 says it wins over them, so nothing contradicts.

## Spot-checks

- "The two surviving mutants are now covered": true, both killed.
- "One text for brief and status": true; `testPlaces` has two callers, `run.go:301` and `free.go:235`.
- Line endings: LF in index and tree; `git diff --check` prints nothing.

## Trail

- Read: the whole fix diff, the first review, the spec, `ask.go` 26-95, 150-300, 339-446, 505-606, `onboard.go` 186-250, `changes.go` 60-172, `opened.go`, the ask, ban and onboarding rows of `assignments.yaml`, the release notes. `factory/RULES.md` only by grep for bans (line 15).
- Mutants: `mutate_once.py --root <own clone at 96654da2> --target factory/tools/free/ask.go --package tools/free --test TestOnboardingBanAskBesideTheNumberedOne`; the control passed before each one:
  1. words for `Any` replaced by "on branch :any" -> `outcome: killed`
  2. unreadable-HEAD refusal skipped at onboarding -> `outcome: killed`
  3. a repeat freed only when the earlier question is no longer open -> `outcome: killed`: today's test demands N1's behaviour
- Own probe for N1: a throwaway test in a second copy; its outputs are quoted above.
- CI: pull request 145 (draft), run 51308842592 on 96654da2: 12 jobs green, `crap` still running when read. Read its end before acceptance.
- Not run: the full `factory/tools/free` set, a live onboarding by a weaker model.

## Third look (96654da2..25b2ef81)

Verdict on fed44f20 and 25b2ef81 together: fit_with_fixes -- nothing blocks. N1-N5 are closed; the limit holds again (a repeat at 10 of 10 is refused).

Can anything but her option allow a place, or overrule an earlier one? No. Words alone allow nothing; the first option on a question stands, also with words after it. Code cannot tell who chose the word, as before.

Fixes, none blocks:
1. **F4's way out is open but named nowhere.** After "yes, go ahead" `said` prints only "recorded; the stage gets it when it ends" (`ask.go:366`), and at 10 of 10 the stage's repeat is refused. Print for a ban question: "words allow nothing; ask for one word, allow or deny, then: ... --option <the word>". It also keeps the agent from choosing for her.
2. **Two texts can be false.** That same line, when the words were already handed on: the option allows the place, but the stage never gets it. And `ask.go:602`, "the stage asks again": at 10 of 10 it cannot; name the lines in `opened.jsonl` too.
3. **`ask.go:236` also refuses "1. May I write the tests?"** and sends it to a numbered ask, the double question again. Add: "the permission itself needs no number".
4. **An ordinary request still takes numbered questions in the permission's file** (run: recorded), so one word loses them there too. Move the check to `banPart`.
5. **The keep/undo guard has no test.** Mutant `q.Changes != nil ||` removed, TestExitQuestionKeepAndUndo: survived. One assertion: words, then `keep`, is refused.

Other mutants: second option taken -> killed; numbered-file refusal dropped -> killed. Controls green.
CI on 25b2ef81: `ci` still running when read; 96654da2 is green.

## Last look (25b2ef81..01f59ec5)

Verdict: fit_with_fixes -- nothing blocks; third-look fixes 1-5 are in.

The limit of 10 holds: a new permission counts 1. Stored files count by their numbers, at least 1, as 1.0.0 did; a pre-change permission file with four numbered questions counts 4, which is what the person saw.

After an ended request the note is still true: the option made its row.

Fixes, all at `ask.go:366-376`, none blocks (own runs):
1. **A carried question** (nobody was asked): words print the note, then its `--option` command is refused as "answered already". Skip the note when `q.Carried != ""`.
2. **A failed `said`** (reply file missing) still prints "words allow no change": `cmp.Or` calls `wordsNote` before it looks at `err`. Return the error first.
3. **While waiting**, "continue: factory free next" comes before the note, so an agent may go on without the option. Print the note first.
4. **The number refusal in an ordinary request has no test**: mutant "onboarding only" survived TestBanRefusalsAndKeepClosed. Add one row to its table.

Other mutants: note after an option -> killed; keep/undo guard removed -> killed. Controls green.
Merge 044e11ea changes nothing in `factory/`. Its CI was still running; read its end.
