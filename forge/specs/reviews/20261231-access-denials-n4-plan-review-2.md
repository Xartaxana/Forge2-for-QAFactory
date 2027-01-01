# Plan review 2 of node N4 (A39), t-11813ZAK

Spec: `forge/specs/20261231-access-denials-spec-n4.md` at 5a555b9b, against 053c1fe1 and review 1 (`20261231-access-denials-n4-plan-review.md`). N1 read as merged at HEAD.

## Verdict

- N4: fit_with_fixes -- N4 may be built. F1 to F5 are closed; nothing blocks. Two leftover lines of the spec (X1, X2) disagree with the fixes; neither is a package text, so the builder's work is the same with or without them
- F1 (4a beside N1's rows): fit -- closed, walked below
- F2 (where words choose nothing): fit_with_fixes -- closed in 4e, 4g and section 4; one line of section 6 still says the opposite of the ceiling (X1)
- F3 (the page's example): fit -- closed; read in place on the edited page
- F4 (a pick in a form): fit -- closed
- F5 (off limits): fit -- closed in 2.1, 2.2 and 4d alike
- Q1 fit to the brief: fit -- both misses of review 1 (a stand freed for later requests; the page's examples) are met
- Q2 silent points: fit -- "off limits" names both the agent's sending and the product's calls
- Q3 seams: fit -- as review 1; N3's new sentences on the same two pages were read beside 4d and 4e, see Seam notes
- Q4 class completeness: fit_with_fixes -- X1
- Q5 tests: fit -- a text, no row owed; volume 0 test and 0 code lines for the plan; X2 for the row numbers
- Q6 duplication: as review 1
- Q7 code quality: n/a -- no code
- Q8 hygiene: fit -- the new texts for `factory/` hold no Cyrillic
- Q9 ratchets: as review 1
- Q10 architecture: fit -- "prod-like" and a documentation page are no longer closed
- VARIETY: fit -- an unknown stand is judged by the stage; no code blocks, and a stand without a sign costs no question
- Q11 judgment in code: as review 1
- Q12 one road: fit -- as review 1; the fixes add no harness, language or project case
- factory node: fit -- `project differs:`, `free agent:` and the harness answer stand unchanged and still agree with 4a
- otherwise: fit -- cases tried: "yes" beside a `denied` row; "it is not" in a middle step of a story; a request saying "our production X" while a `denied` row holds; a form's pick at `allow` / `deny`; words alone at the ceiling; an address list answered in part
- class completeness: axes walked: stand, sources, harness, who answers, existing project; neighbours: `part_acts`, `part_answer`, `part_lasting`, `part_need`, `part_acts_unread`, `part_acts_last`, `part_dead_end`, `part_ceiling_end`, `part_stop`, `part_answer_words`, every craft page and doc that names production. Left over: X1, and the partial lift (Wishes, 1), which lies in N1's row
- plan-gate questions: edges in both worlds: fit; field meanings: fit; premises: reproduced; readers: as review 1; forks: F13 agrees with F11 (a)
- probe: none -- a plan gate

## Findings

**X1 (fix before merge, does not block).** Surface: spec section 6, the list of siblings. It names `part_ceiling_end` among the rows that "take words already". The row says "Words alone choose nothing", and K2.1 and K2.3 now say the same. Input: a reader checks 4e against section 6 and finds the ceiling both open and closed. No package text comes from this line. Neighbours walked: the other rows of that list (`part_dead_end`, `part_stop`) do take words; the closed list (`ban_question`, `changes_question`, `part_answer_words`) is right.

**X2 (fix before merge, does not block).** K1.7 added row 21; the `test:` line of section 3 still says "rows 14 to 20". A measuring run planned from it leaves out the row that shows F1 closed.

## Fixes

Each old text stands once in the spec (counted by script).

**X1** (section 6; `forge/specs/20261231-access-denials-spec-n4.md:209`; does not block)

Old:

````text
- Unchanged, they take words already: `part_dead_end`, `part_ceiling_end`, `part_stop`.
````

New:

````text
- Unchanged, they take words already: `part_dead_end`, `part_stop`. Unchanged too: `part_ceiling_end`, which takes words beside go_on, while words alone choose nothing there.
````

**X2** (section 3, `test:`; `forge/specs/20261231-access-denials-spec-n4.md:166`; does not block)

Old:

````text
rows 14 to 20 below say
````

New:

````text
rows 14 to 21 below say
````

replacement texts: X1, X2 re-read; not re-read: none.

## Seam and class notes

How a stage meets 4a beside N1's rows:

- **A bare "yes".** `part_acts`: "A yes to that question permits the act". 4a in the same brief: "Nothing but "it is not" opens the stand, whatever this brief says of a yes". The stand stays closed. Should a stage still end the `denied` row by `part_acts`, the default holds without it.
- **"It is not".** `part_lasting` lets a no be lifted when the question named it, and 4a has the question name it. The text row goes by `part_answer`; its rule to ask for the scope does not fire, since 4a fixes `project`. `handedTo` hands a `project` row with an answer as source to every stage, marked "(their answer)", the mark 4a names. So no second question.
- **"It is not" in a middle step of a story.** `part_answer` sends the fact to the last step; until then the answer itself frees the stand. If the story is stopped first, the next need asks again, as 4g says.
- **"Our production X" with a `denied` row.** `part_acts` would ask, 4a does not; if a stage asks all the same, a yes opens nothing. Both ways safe.
- **Two contrary rows.** 4a goes by the latest word; a live `denied` row still binds by `part_acts`. Safe side.
- **Never answered, or nobody to ask.** Closed and named; the rest goes on.

Address off limits: 2.1 a, 2.2 row 3 and 4d all name both closings, so the `denied` value ("the act and the place they refused, nothing wider") carries both to stages that never open the onboarding page.

Own words: 4e closes three questions. `ban_question` and `changes_question` settle nothing by words (`ask.go::wordsOnly`), the ceiling row says so itself, and dead end and stops take words. The sentence of the page that free words never become an acceptance, a pass or a waiver stays, and 4e sends the reader to that table.

N3 on the same page (Recording) says that an act allowed for good is never a row of the list; 4d makes "none" a fact row. 4d is the specific rule and speaks of what the product does. Taken the other way, an `allowed` row, nothing opens: that row never covers sending outside, and the product's calls are not banned by default.

Other pages: after 4f, no craft page opens production by a word. `security.md` ("or at all where no word can allow it"), `performance.md` and FACTORY section 8 agree with 4a.

## Wishes, blocking nothing

1. One `denied` row holds several addresses. When the person later frees one of them, `part_lasting` ends the whole row and says nothing of keeping the others. The row is N1's, outside this round. Proposed to the Lead: a node of A39 for one clause in `part_lasting` (what the lift leaves standing is stored again); the id and owner are the Lead's.
2. 4a does not say that "yes, it is production" is kept as a `denied` row; `part_lasting` leads there only if the stage reads that yes as a no. If it is not kept, a later request that needs the stand asks once more; the stand stays closed.

## Spot-checks

- K1 to K10 word for word: all 26 pairs of review 1 applied by script to the spec at 053c1fe1, each old text found once. The result differs from today's spec in two places only: the header sentence, and the F13 paragraph with the line "F9 to F13: (a) in each ...".
- Old texts of 4a to 4f and the anchors of 4d, 4e and 4g: each found once at HEAD.
- 4a's new text: 191 words by whitespace count, as section 1 says.
- 4a to 4f applied by script to a scratch copy of HEAD's `factory/`: `assignments.yaml` still parses, and `go test ./rows ./free` is green. The bullets for the two How checked lines and 4g were not applied there.
- Production by a word: grep `production|\bprod\b|off limits`, case-insensitive, over `factory` `*.md` and `*.yaml`; control: it finds the four pages of 4f.

## Trail

- Whole: the spec, its fix diff, review 1, the brief, `factory/RULES.md`, `craft/onboarding.md`, `craft/questions-to-person.md`, the critic's section of `forge/project/ROLES.md`.
- In part: `assignments.yaml` (the rows named above), `knowledge.go::wholeRows`, `handedTo`, `ask.go::offeredWord`, `wordsOnly`, the N2 and N3 spec (texts of N3), `forge/FACTORY.md` by grep, N1's change since 41152325.
- Not read: `forge/specs/20261231-access-denials-spec.md` (listed under given; N1 was read as built instead), PR 207, the frame spec. Not measured: how a model acts on these texts.
- Run in `scratchpad/t-11813ZAK-2`, `v.py` then `apply.py`:

```text
26 fixes applied; equal: False   (the two places named above)
ok  	factory/tools/rows	0.258s
ok  	factory/tools/free	39.399s
```
