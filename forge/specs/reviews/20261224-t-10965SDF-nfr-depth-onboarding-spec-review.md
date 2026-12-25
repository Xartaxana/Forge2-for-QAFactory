verdict: blocker -- 5 blocking, 6 fix before the card is issued; failure_class: capability (the draft, and one ruling of section 8)

# t-10965SDF review: the spec `forge/specs/20261224-nfr-depth-onboarding-spec.md` at 6bfb5195 (plan gate)

E1-E6 applied to a scratch copy as written, and every factory test was green. What blocks is the meaning of the texts.

## Verdict lines
- quoted current forms: fit -- every OLD text of E1-E6 stands the stated number of times (1, or 3 and 4 in E5 b/c)
- edges "no answer", "do not know", "some types only": blocker -- finding 1
- edge "the project's own depth word": fit -- kept, followed, never bent
- edge "a type beyond the six": fit -- run: `depth.data residency` is stored as a key, `depth.a.b` as a text row, both still "(their answer)"
- edge "changed answer": fit -- `answerRule` accepts an answer of the current request; per key and scope
- edges "onboarded before the key", "ten questions" (`numbersIn` counts one), "load or active scanning in the answer": fit
- producers and readers: blocker -- findings 2, 6 and 7
- question form: blocker -- findings 3 and 4
- one road: blocker -- finding 2 (two orders of precedence); no language, runner or project name enters a shared mechanism
- factory node: fit_with_fixes -- `project differs:` and harness answers are real; `free agent:` leaves out the cost (finding 8)
- otherwise: fit_with_fixes -- cases tried: depth "smoke audit" (kept); type "data residency" (kept); "do not know" with a written rule (two results, finding 1); "whatever you think" (finding 5); depth for one area (finding 7)
- VARIETY: fit -- an unknown word, type or answer blocks nothing
- invariants: fit_with_fixes -- AR-1, AR-2, AR-3 named; "removes as much" is honestly "not met" (finding 11)
- DUPLICATION AND CONSISTENCY: blocker -- finding 2; no second reader, writer or key found (grep `"depth"` over `factory/`)
- CODE QUALITY: none found: no code in the plan
- tests: fit -- existing tests cross the new key row; no new file is right
- readers of touched files: fit -- see Spot-checks
- section 8 leaves contradictions: yes -- findings 1 and 9
- class completeness: axes walked: precedence of the default (key row, question, recording, check-selection, FACTORY.md, sibling pages), scope (project, area, stand), source (answer, found, left to the stage), the four stages that write the key.
- probe: none -- plan gate, no new code; replaced by applying the edits to a scratch copy

## Findings

1. **BLOCKS. The default is told two ways when a written rule exists.** Section 8: "A written rule of the project for a type is followed when the person gave no answer ... The spec text already reads so." It does not:
   - E4, shown to the person: "A type you do not name, "do not know" or no answer means a quick look."
   - E4, Recording: "its `why` says a quick look for every type".
   - E1 `absent_means`, R3, "What it gives" and the E7 bullet say the same.
   - E6 bullet 2 contradicts itself: the order puts "a written rule of the project" before the quick look, then "No such row, an answer of "do not know" ... all mean a quick look".

   Input: the contributing guide demands accessibility autotests, and the person says "do not know". One sentence gives autotests, the next a quick look; and the person was told a quick look. This breaks RULES, Text shown to a person ("does not contradict itself").
   Fix: say in every one of these places "a written rule of the project where it has one, else a quick look", and state separately what "do not know" does. Note for the Lead: (a) departs from the plain wording of W-504PKP ("do not know" or no answer: a quick look); RULES, Every form is a default, supports it for a form the project keeps. The alternative is F1 (b). Whichever stands, put the departure to the owner in one line.

2. **BLOCKS. The twelve pages carry another order.** E6 has four steps, with "a written rule of the project" third. The brief `forge/specs/20261224-craft-pages-brief.md`, S1, gives the six pages a sentence with three: "the person's words in the request, else the project's recorded answer for this type, else a quick look." Planner and executor then take different depths for one project. The spec does not name this twin (RULES, A change finds its twins). N1 waits for those pages but does not own them.
   Fix: change S1 before the pages land, or add the six pages to N1's owns with the replacement sentence.

3. **BLOCKS. The first answer cannot be placed.** E4: "that rule, with where it stands, is the first answer offered", but the ready text fixes a-d as the four depths and the reply form as "a; security d; privacy b". A rule belongs to one type; the letters serve all types. A weaker model must guess: make it letter a and shift the rest (then "a" for all types means one type's rule), or drop it.
   Fix: give the exact line and its place, for example before the options: "Your project already states: accessibility -- autotests (CONTRIBUTING.md); it stands unless you say otherwise".

4. **BLOCKS. The options break the price form and hide what differs.** `questions-to-person`: a line that would "only repeat the option's own words, is left out". Options b, c and d each carry "one more pass by the factory (...)" that restates the option ("Autotests ... (autotests written and run for the type)"). What the person needs is missing: the brief says "Each depth includes the ones before it", and neither E4 nor E6 does.
   Fix: say once that each depth includes the ones before it; drop the repeating lines; keep "stays unverified" where it differs.

5. **BLOCKS. A factory's choice is stored as the person's answer, with their words quoted.** E4: "Words that name no depth: a fact row that quotes them and says a quick look is taken until they name one."
   - `part_answer` in `assignments.yaml`: "What you chose yourself because they left it to you is not their answer: no row gives it this answer as its source." E4 names no source for the row; the natural one is `answer:`. The row is then marked "(their answer)", is handed to every later stage, and only a new answer can replace it.
   - `questions-to-person`: project knowledge is "in a sentence of your own, never their words"; the Recording bullet and `part_answer` say the same. Section 6 item 5 calls this solved; it is not.

   Fix: no row for such words; the topic stays `asked` with its `why`, as `part_answer` already says for a choice left to the stage. The otherwise row "Names no depth" changes with it.

6. **Fix before the card. The planner has no place to write what E6 demands.** The spec's table: "reads | the planner". `free_plan`'s `plan.json` has no field for types or depths, its `checks` are the independent checkers, and its brief says of pages "you need not read them all". check-selection is offered only under the action `choose-checks`, so a planner that does not pick it never meets the default. The executor, given only the plan and the rows, sees no default when there is no row.
   Fix: name the carrier (for example the `what` of the plan's `choose-checks` action) and say honestly in the table that the rule acts only when that page is opened.

7. **Fix before the card. An area's depth is invisible to the planner.** E6: "the row of the area or stand you work on before the project's". Run on the applied copy, the planner's index printed only "other scope area:web: 1 rows, not shown; name it in plan.json `scope`". The planner writes the project's depth; the executor is then handed the area's row and holds two depths.
   Fix: in E6, a plan that runs in an area or stand names that scope, and the scoped row wins over the depth the plan wrote.

8. **Fix before the card. Cost to every plan is not named.** E6 makes every plan name at least six types. The brief's F2 says such a rule "changes every story's cost and is accepted only by a measured run". N1's DoD has no such condition, and `free agent:` answers "no worse" without it.
   Fix: carry the condition into N1 (the run itself is the owner's to order), and let types the story does not touch share one line.

9. **Fix before the card. Stale pointers after section 8.** Section 4 is still headed "Forks (questions, not decided)" and gives the edit for (b); E7's heading says the Russian sentences "are in the designer's final message", and they are in section 8; section 6 item 4 says they are absent from the file.
   Fix: point each to section 8.

10. **Fix before the card. E7 is not ready text.** It gives no Russian OLD text, only an English description, unlike E1-E6. It also leaves a stale neighbour in the same paragraph of `forge/FACTORY.md`: after the tools sentence is replaced, the paragraph still ends by saying that everything below except pages and data is only what the spec says.
    Fix: quote each OLD verbatim and add tools to that last sentence.

11. **Fix before the card. The load grows and nothing is removed.** Measured on the applied copy: `onboarding.md` 9838 -> 12321 bytes (the spec estimated about 3 KB), `check-selection.md` 18982 -> 21015 (not mentioned). The onboarding page is injected whole.
    Fix: name both figures; cut E4's second listing of the six keys, which the topic line in E2 already gives as `depth.<type>`.

## Seam and class notes
- E5 is needed and complete: four briefs list writable keys, and all four are covered. `part_answer` serves the planner and the checkers too.
- The hand probe's expected refusal text appears word for word; it follows `absent_means`, so finding 1 changes it too.
- `source_must_be: person` agrees with E5 (d): a found rule is a fact row, handed on only when the plan names its id. Worth one clause in E6.

## Spot-checks
- "No code reads the depth's meaning", key name free: grep `"depth"` over `factory/`: `transcript_test.go` and `capture_test.go` only, as section 5 says.
- "0 hits in `.claude/`, `.github/`, `measure/tools/`, `AGENTS.md`": repeated for `knowledge-keys.yaml`, `assignments.yaml`, `golden.json`, `check-selection`: 0 each. Positive control `factory` over the same places: 10 files.
- Live readers of four of the touched files, by file name: the same lists as section 3.
- DoD 4 prints 4 and 4. DoD 5's control prints 2 on the current tree.
- Not checked: DoD 8. `universality.py` needs a git base and Python 3.12; CI judges it.

## Trail
- Read whole: the spec, `factory/RULES.md`, `onboarding.md`, `check-selection.md`, `questions-to-person.md`, `knowledge-keys.yaml`, `free-stages.yaml`, `knowledge/keys.go`. The plan: from "What is established" on, long lines cut.
- Read in part: `assignments.yaml` (free_onboard, free_plan, part_answer whole; the key passages of free_execute and free_final), `knowledge.go` (Set, keyRefusal, answerRule, Index, handedTo), `knowledge_test.go` (key table and write tests), `free/onboard.go`, `free/gates.go::knowledgeRowProblems`, `free/ask.go` (cap), `craft-pages.yaml`, `forge/FACTORY.md` (state paragraph, sections 7 and 12), W-504PKP, the craft-pages brief (by grep, and S1).
- Run in a scratch copy, not in the worktree: `go -C factory test ./tools/knowledge ./tools/rows ./tools/free ./tools/pages_check` before the edits: ok, 4 packages. After E1-E6: `go -C factory test ./...`: ok, all 15 packages with tests.
- Run there: a throwaway test that stored `depth.*` rows and printed the index and the hand-out.
- No git command was run.
