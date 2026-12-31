# Code review of node N4 (A39), t-11816ZAK

Diff `a02eabf3..a3b14b5a`, worktree `/home/user/wt/t-11816ZAK`; texts only. Spec: `forge/specs/20261231-access-denials-spec-n4.md` (same branch).

## Verdict

- N4: fit -- every text is in word for word, 4h holds when walked on the real program, neither reported contradiction is real; no fix
- texts 4a to 4h and the docs of 4g: fit -- 23 edits applied by script to the files of a02eabf3 give today's nine files byte for byte
- 4h (`part_lasting`): fit -- walked below, the stop between included
- contradiction 1 (scope of "not production"): not real -- see Rulings
- contradiction 2 ("offer only ... or stop"): not real -- see Rulings
- rendered brief: fit -- nothing in it opens production by a yes
- Q1 fit to the spec: fit -- all items in; the three `forge/FACTORY.md` bullets (the Lead's) stand there
- Q2 silent points: fit -- the one silent edge (4h, "holds it already") was reported by the builder and closed in a3b14b5a, on the side that keeps the no
- Q3 seams: fit -- additive; the bullets "Asking goes through" and "Recording" untouched
- Q4 class completeness: fit -- no other page, doc or row opens production by a word
- Q5 tests: fit -- a text, `test: none`; 0 test and 0 code lines
- Q6 duplication and consistency: fit -- none found: the default stands once, in `part_safety`; pages and docs describe or point (grep `production|\bprod\b` over craft, docs, data)
- Q7 code quality: n/a -- no code
- Q8 hygiene: fit -- no CR and no Cyrillic in the nine files; `git diff --check` silent
- Q9 ratchets: fit -- no row touched
- Q10 architecture: fit -- AR-2 (the stage judges the signs), one home for a rule, a ban names its door: as spec section 1 names them; the row's producer (`part_answer`) and reader (`handedTo`, a `project` row of their answer) both stand
- VARIETY: fit -- an unknown stand is judged by the stage; one without a sign stays ordinary
- Q11 judgment in code: fit -- none moved
- Q12 one road: fit -- no language, harness or project named; the question form is taken by what it can do
- factory node: fit -- `project differs:`, `free agent:` and the harness answer are in the spec and agree with the built text
- otherwise: fit -- cases tried: a form that cuts the text (plain text); own words where options are offered (taken); a bare "yes" about production (opens nothing); a lift of one of two places; a taken name; a stop between store and end; nobody to ask (closed, named)
- docs lines: fit -- the two pages of f1ea4e56 are true of the whole diff; a3b14b5a `docs: none` is right: `docs/safety.md`, "When you lift it for good", stays true
- class completeness: axes walked: stand, sources, who answers, harness, state of the store; neighbours: `part_acts`, `part_acts_unread`, `part_acts_last`, `part_answer`, `part_answer_words`, `part_need`, `part_dead_end`, `part_ceiling_end`, every page and doc naming production. Left over: none
- probe: none -- no code and no new behaviour a test could kill
- replacement texts: none

## Findings

None blocking, none to fix. Two notes for the record:

1. The attached `ci.py --local` tail was written at 18:54:46, the last text commit a3b14b5a is of 18:55:09, so that run may not have read the last clause. I re-ran `./rows` and `./free` on a3b14b5a: green. The branch is not on the remote, so there is no CI run yet; the pull request's run settles the rest.
2. The builder's report gives `part_lasting` +26 words; with a3b14b5a it is +33 (475 to 508). `part_safety` 479 to 670 is right.

## 4h walked

Run on the installed package in a scratch project: a `denied` row for two addresses from answer 1, then "mail.example is fine from now on" as answer 2 to a question that named the no.

| Step | What happened |
|---|---|
| Rest stored under the old name | refused, the row stays; so "under a new name" is needed |
| Rest stored under a new name | `ok KN-3`; both rows live, nothing lost |
| Stop here, then status | shows the rest as "kept from your answer 2" and no "no longer kept" line. By the first rule of the row the rest is done and the end is not: the next stage does only the end |
| Rest stored again with the same name | refused, no second row |
| The old row ended | `ok KN-2`; status shows "no longer kept (your answer 2 ...)"; the next brief carries only the rest, as a binding row |

- **The clause against the bullet above it.** "though the old row still holds it" answers "or a live `denied` row holds it already" for this one case and leaves it standing for every other.
- **The count rule.** It counts by word. The rest's line names only what was left, so it does not count for the freed place. Tried: reply 1 frees mail, reply 2 of the same answer forbids it again. No line of that answer shows mail as kept, one reply says it: it is stored.
- **Order.** Ending first and stopping would lose the rest, since status would then call the lift done. The clause orders the store first.
- **The last stage** (`part_acts_last`) ends no row; after a stop it names the old row as still standing. Safe.
- **Neighbour, no finding:** a yes taken back in part ends the whole `allowed` row. The other places are asked about again; the error is on the closed side.

## Rulings on the two contradictions

**1. Scope of the "not production" row. Not real; no change.**
- The sentence "a fact about one stand is scoped to it" is not in the bullet "Recording: ..." but in the next one, "scope is `project`, ...". Pull request 207 leaves that line as it is (a context line in its diff), but changes the line right above it, so an edit there would probably conflict.
- 4d says "a fact row of scope `project`, not of the stand": it names the general rule's result and rejects it, for one named row. A stage that reads both has one instruction for this row.
- If a stage still scoped it to the stand, `handedTo` would hand the row only to requests that run in that scope; others would ask once more, with the stand closed. Nothing opens.

**2. "offer only "pass, the factory records the problem" or "stop"" beside "The last choice is always their own words". Not real; no change.**
- The new bullet settles it in words: "It stands beside whatever options this page allows, is not one of the two". "Only" bounds the options the asker words.
- The page's own example is this very case: (a) pass, (b) stop, (c) something else, in your words.
- Their words there cannot become a pass: the same page keeps "Their free words never become an acceptance, a pass or a waiver".

## The rendered brief

Read: the onboarding brief, and a planner's brief with a live `denied` row and two answers.

- Order: `part_safety`, then `part_acts`, then `part_ask`, then each answer with `part_lasting`. A stage meets "Nothing but "it is not" opens the stand, whatever this brief says of a yes" before "A yes to that question permits the act"; the first names the second and overrides it.
- `part_acts`, "do not ask about it. Only when the request itself asks for this act, ask once": the same one question as in `part_safety`, which adds what to ask.
- "Free: ... the steps and data of the testing asked for, on the stand it has": the closing stands right above and holds "whatever the word", so a request that names production is not freed by it.
- "Project knowledge ... grants no rights" beside "a row marked (their answer)": the row states a fact, that the stand is not production, and `part_safety` itself names it as valid. No clash.
- `part_ask`, own words last, beside the file for `--ban write` "with no options of your own": the later sentence is the special case; `part_answer_words` agrees.

Craft pages: after 4f, `no-environment`, `security`, `privacy` and `bug` agree with the row.

## Spot-checks

- Old texts absent from `golden.json`: "Offer the answers you can foresee" 0; control "You are the planner" 3.
- Not measured: how a model tells production by these words (rows 14 to 22 of the spec).

## Trail

- Whole: the spec, the builder's report, `factory/RULES.md`, `forge/project/ROLES.md`, `craft/onboarding.md`, `craft/questions-to-person.md`, the eight rows named in the dispatch or changed, plan review 2 up to its trail. The diff: the report whole, the `factory/` part by the script and the edited rows, pages and paragraphs in place.
- In part: `knowledge.go` (`handedTo`, `set`), `state.go` (`answerNotes`, `writtenNotes`, `endedNote`), `docs/safety.md`, `docs/free-request.md`, the diff of pull request 207 by grep.
- Run in `scratchpad/t-11816ZAK-2` (`cmp.py`, the built package, project `p`); the worktree's `git status --porcelain` is empty before and after.

```text
edits 23
data/assignments.yaml EQUAL CR 0 cyr 0      (the six craft pages and two docs pages: the same)
ok  	factory/tools/rows	0.133s
ok  	factory/tools/free	24.016s
```
