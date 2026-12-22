# Re-review t-10814IMT: a732a4be..ce082077

- texts: fit_with_fixes -- F1 to F6 applied as written; the added clause needs one wording fix (R1), not blocking
- Q1 F1 to F6: fit -- replayed on a732a4be they give the same assignments.yaml; both golden pins follow; the clause is the only extra
- Q2 the clause: fit_with_fixes -- R1
- Q3 contradictions: fit -- the gate takes `asked` with a `why`; feed_next agrees with free_check step 1
- tests: fit -- the new row fails on a bare `record-schema.yaml`
- one road, factory node, VARIETY: fit -- same texts on every road, no gate
- duplication, code quality: fit -- none found: grep `form for one question`, `yaml`

## Findings

**R1, does not block, adds no logic. craft/onboarding.md:25.** The clause names no page, and read literally repeats the opening and "how to answer" in all ten questions. The brief says no other page is needed, so the agent still hunts for the form. Both live agents shared one opening and one ending. Replace `in one ask, each in the form for one question and numbered at a line start (1. 2. ...), at most 10` with:
> in one ask, in one shared `questions-to-person` form: one opening (what you settled from the project and why the rest needs them), each question numbered at a line start (1. 2. ...) with its answers by letter and the price of each, and how to answer once, at the end; at most 10

class completeness: part_ask, free_onboard, part_onboard_request, questionCap agree with R1.

## Trail

- Read: diff, both pages, ask.go, onboard.go, smoke-4 and smoke-5 records.
- Tree, clean: pages_check, rows, free `Brief|Ask|Answer|Onboard|NextPages` ok. Clone scratchpad/t-10814IMT-1 with R1: the same ok (free: `Onboard|Brief`).
- probe: none -- mutate_once.py takes no `.md`; the red row was a hand edit in the clone.
- Batteries: not applicable, no parser changed.

## The Lead's walk of the fix diff

R1 fixed: factory/craft/onboarding.md, the replacement word for word, nothing else in the diff. Border 0: one sentence. Standing questions: no code, no pin holds the sentence, nothing duplicated, the cap of ten and the numbering unchanged.
