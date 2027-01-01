verdict: fit -- 0 blocking, 0 to fix; all five findings of t-11020VET fixed

# t-11021VET: fix round of node N1, `git diff 7f6dbe12 01e2c624 -- factory forge/FACTORY.md` (diff gate, text only)

## The five findings
1. A shown statement beat the person's answer: **fixed**. All six pages read "or, when they gave no answer for <type>, the project's written statement whose row says it was shown to them at onboarding does". Spec section 4, E6 bullet 1, has the same condition.
2. The shown statement did not reach its reader: **fixed**. All six pages send the reader to "the whole list of project knowledge", after "Beyond their own words", as the Lead ordered.
3. "Do not know" against the need-row rule: **fixed**. `factory/craft/onboarding.md`, Recording the depths: "no row, and no need row for this question at any time".
4. The Russian bullet: **fixed**. `forge/FACTORY.md:261` names the answer, the words in one request, and the statement only when the person did not answer about the type.
5. Trade words in the question: **fixed**. The type list is the verdict's ready text.

## New findings
None.

The topic line the builder noted is not a defect. It is written to the role, and its bare names are the ones the `depth.<type>` keys take; plain words there would invite a key such as `depth.performance (speed)`. The person sees only the question.

## Verdict lines
- six type pages: fit -- one text in all six (one sha256 after replacing the type word)
- `factory/craft/onboarding.md`: fit -- still one numbered question; options and answer line untouched
- `forge/FACTORY.md`: fit -- says what the pages say
- no new rule: fit -- beyond the ready texts only the ordered place of the last sentence and its opening, "The shown statement's row" for "That row"
- one road: fit -- no language, runner, harness or project name added
- factory node: fit -- `project differs:` and `free agent:` answers unaffected; no harness named
- otherwise: fit -- cases tried beside a shown "not checked" statement:
  - "localization b": manual check
  - "do not know", no answer, a letter for all types: no row, the statement holds
  - a depth for one area only: the person named the type, so the statement no longer holds, as the question says
  - statement row not handed over: found in the whole list
- VARIETY: fit -- nothing blocks a stage or adds a question
- tests: fit -- no code; no new test owed
- DUPLICATION AND CONSISTENCY: none found: grep over `factory` for "gave no answer for", "whole list of project knowledge", "puts .* aside" hits only the six pages
- CODE QUALITY: none found: no code in the diff (word diff read)
- architecture: fit -- no invariant changed; the statement's row now has a sure way to its reader
- ratchets, exclusions: none in the diff
- class completeness: walked: page against page, English against Russian, question against topic line and recording, page against brief, who answers, scope
- probe: none -- text only, no code behaviour

## Spot-checks
- `knowledge.go::handedTo` hands an unnamed project row only when it cites the person's answer, so finding 2's sentence is needed; `free/brief.go` adds `part_pointer` to the list even when no row was selected, so the list is reachable.
- `part_need` and the topic rule in `onboarding.md` both ask for a need row; the new sentence names this question as the exception.
- Builder's claims reproduced: each OLD once in its file, numstat, the three Go packages, 0 non-ASCII lines in the seven pages (control `forge/FACTORY.md`: 291).

## Not checked
- The CI run; behaviour on a stand; node N2; text the fix did not touch.
- The Lead's own copy and the fourth Go package; byte-equality was derived again from the spec instead.

## Trail
- Read: verdict t-11020VET; the fix diff; spec R5, R6, section 9; `onboarding.md` to "How checked"; the brief parts named above; `forge/FACTORY.md:261`. `factory/RULES.md` by grep, long lines cut. The frame spec was not read: the architecture line rests on the diff and the earlier verdict.
- `git diff --numstat 7f6dbe12 01e2c624 -- factory forge/FACTORY.md`: eight files, 1 1 each, `onboarding.md` 2 2
- `git diff --stat 01e2c624 -- factory forge/FACTORY.md`: empty, so the tests ran on the judged text
- script applying the spec's four replacements to 7f6dbe12: OLD count 1 each, result equal for all eight files
- `go -C factory test ./tools/pages_check ./tools/rows ./tools/free`: `ok` 0.184s, `ok` 0.069s, `ok` 15.343s
