# Second re-review: a look proves a requirement of its type (L-768MOB, t-11838MOB)

ed3a71e0d..5e05e3d98: blocker -- a look can still weaken a sourced requirement of its own type (N6)
failure_class: spec

AS = `factory/data/assignments.yaml`.

- N1: fixed across types; inside one type it stays: N6.
- N2: fixed: the row is gone from `factory`.
- N3: fixed; `report.md:44`, `:46` and AS:419 agree.
- N4: fixed.
- N5: fixed, both pages.

## New fault

**N6. Blocks. AS:392, AS:398, AS:403.** Where the sources state any requirement of a type, every look of that type falls on it.
- CHK-44 (accessibility): REQ-135 asks only for names a screen reader can read. The page also asks for contrast. Contrast unmade is `not run` and proves REQ-135, so `word` in `trace.go` prints "not proven" even with every name passed.
- CHK-29, not obeyed, large font unmade: the plan has REQ-124 (colours in light, dark, e-ink), so the tester may put the font on it.
- Fix, AS:392, from "What such a check proves" to "changes no other result.": "What a look of such a check proves is the requirement whose own words ask for it, of whatever type; where none does, one you add for what such looks of that type should show, by an assumption. No other requirement stands in `proves` for it, so that a look nobody made changes no other result."
- Fix, AS:398, for "is in a check, which proves a requirement of that type,": "is in a check, where it proves a requirement whose words ask for it or the one added for such looks of that type,".
- Fix, AS:403, from "It proves the requirement" to "do not ask for it.": "It proves the requirement whose words ask for it; where none does, the one added for such looks of that type, by an assumption (add it when the plan has none), and never another."

## Trace, with N6 fixed

- CHK-30, planner obeyed: unmade, only the added requirement is "not proven".
- CHK-30, not obeyed: the tester moves the look to an added requirement; `tied` makes them take REQ-139 and REQ-5 out of `requirements` too. Both keep CHK-14.3 and CHK-4.2.
- CHK-29: e-ink unmade stays on REQ-124, whose words ask for it, and counts for the delivery word. Font unmade leaves REQ-86 to CHK-4.2.

## Edges

- A look that is the whole check, or that a requirement asks for: right.
- A request for one type: an unmade look counts, `report.md:44`.
- A look only the second tester made: it goes back when it changes a result; else AS:419 counts it as made.

class completeness: all six roles walked; N6 stands in the first three.
Tests (Q5): fit, texts only. Duplication (Q6): none found: `Look not made` grepped. Code quality (Q7): no code.
probe: none -- texts only; the dispatch forbids runs.
replacement texts: N6 re-read, traced on CHK-29, CHK-30, CHK-44; no live run.
Trail: fix diff, briefs, three pages, `trace.go`, `fields.go`, schema, r-fbf57226. CI not read.
