# Plan review of N11, the calibration page (L-705ZSB, t-11320ZSB)

critic. "Spec" and "texts" are the two drafts, at 52e56288e. Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11320ZSB-1`.

- Base f8dd41aac (N8 stood in, N9 landed). `r`, branch `draft`, 63e77e19a: the draft.
- `r`, branch `fixed`, **a35183ff0**: fixes 1 to 6.
- **`texts-fixed.md`: the texts file with every fix of 1 to 6.** Copy it over the draft.

verdict: blocker -- `rule_cuts.py` is red with the 24 lines (two cuts uncovered) and the page's head calls K18, K19 dropped; every cure is ready, and with them the card's DoD is green
failure_class: spec

## Findings

**1. `rule_cuts.py` exits 1 (blocks; texts 3).** `cuts: 48 fragments, 0 ids gone, 46 covered`. Row 6 ("old check 6") and K24 (the plan's date) stand too far from their row's own number. Add:

```
rule-reworded: "(old check 6) | an accept written" -- "relies on it | an accept written by"
rule-reworded: "numbers 3 to 5 of forge/specs/20261226-product-docs-plan.md" -- "docs_data is set, numbers 3 to 5"
```

The last line of texts 3 begins: "Twenty-six. The first covers 17 rows, the twelfth six,".

**2. The head says something false (fix before merge; texts 2).** "A number that is missing here was dropped": K16, K18, K19, K23, K25 are live. N9's `forge/project/COORDINATOR.md` sends an operator to "calibration rows K18 and K19"; he opens this page and reads that they were dropped. K7 and K9 are read in other rows. Also `<last reading>` has no value before the first reading, and "reads the journal by hand" misses the other sources (git, transcripts, work list). Replace:

> One row per check of the weekly calibration. A number that is missing here is a check of one project alone, on the project's page, or one dropped or read in another row.

> `<last reading>` is the time of the last one, before the first reading the day the forge came into the project.

> where it is `null`, the Architect counts by hand from what the row reads: the journal, the git log, the transcripts, the work list.

**3. A seventh mechanism place (fix before merge; texts 1, `MECH`).** The row `measure/tools/calibration.py` compares its numbers "with the last reading's (forge/calibration.md)". The Readings leave it. `MECH` gains:

```python
        ("the last reading's (%s)" % G, "the last reading's (%s)" % OWN, 1)]
```

**4. Three rows are wrong or weaker when read alone (fix before merge; texts 1, `PAIRS`).**
- K22. With `other_vendor_adapter: null` the skill leaves a `skipped` line at every step, so "two or more places all skipped" is a finding in every such reading.
- K20. The line's form is quoted with `<ru>` and a Russian word; N5 prints another form for another chat language.
- B9. The old text judged by a table. The docstring has only the principle; the row does not send to the project's page, which keeps the table.

```python
    # K20, K22
    ("puts `Память: <ru> / <en> -- <found or ничего>` in the brief's facts",
     "puts the line `Память: ...`, in the form that print gives, in the brief's facts"),
    ("weekly reading: list the window's places:",
     "weekly reading, where the project's `other_vendor_adapter` is set: list the window's places:"),
```

B9's new text: "discards what git cannot bring back (the docstring of `forge/tools/retro.py`; a table, where the project's page names one), is not".

**5. K24's first reading has no start elsewhere (fix before merge; texts 1).** With no project page nothing names the commit. The bracket becomes "(its commit: the project's page; none named there: the commit that brought the forge into the project)".

**6. "This file" turns false by the move (fix before merge; texts 1).** The class line "a merge with marker lines passed every gate (reading 3, this file)" means `forge/calibration.md` (`landing.py`'s docstring). `OURS_PAIR` becomes a list, applied to the history page after `expand`; the `rows["K23"]` line goes:

```python
OURS_PAIRS = [("a last reading with no K22 line is a finding", "a last reading with no K23 line is a finding"),
              ("(reading 3, this file)", "(reading 3, forge/calibration.md)")]
```
```python
for old, new in OURS_PAIRS:
    history = swap(history, old, new, OWN)
```

The last print counts `len(PAIRS) + len(OURS_PAIRS)`.

**7. The spec's own words (fix before merge).**
- 2, row 83: "K20 | R4 | the label stays; the form of the line is what the tool prints". Row 85: "R6, R2 | "none yet"; the key `other_vendor_adapter`". Row 93-114: add "one class line mended (section 9)".
- 4: "lines: 26". Expected: "exit 0, `cuts: 48 fragments, 0 ids gone, 48 covered`, one `unused:` line (L-463WAS: a class line keeps its words)".
- 5, mechanisms: "seven places", add "`measure/tools/calibration.py` (the last reading's numbers)".
- 5, new row: "`measure/seeded/forge/architect/{T1,T2,T5}`, `measure/mybooks/seeded/runbook.md` (K25) | unchanged: the head sends on; T2's plant cites row 14, and its key takes "no such detector" as caught".
- 6, citations: "a number missing in the table is the project's, dropped or read elsewhere, says the head". Bytes: 30,190 and 18,595.
- 6, `otherwise:`, new row: "`other_vendor_adapter: null` | K22 is not read".
- 7: "seven places", "the 26 lines".
- 9, item 1, add: "The class line on marker lines said "this file"; it names the page now."

replacement texts: 1 to 6 built, run and re-read in place; 7 re-read; not re-read: none. Script inputs traced: main as is, a new row, a new class line, a reading as its own line, a changed pair, a second run, no N8, no N9.

## Every edge of the dispatch

- Pairs side by side (word diff of the 38 rows): fit with 4, 5. No threshold, command or first catcher is lost; 33(h), 8, 34 keep their scope.
- Rows and class lines whole, one home: fit. 44 of 45 rows and 20 of 21 class lines are byte-identical; the two others are the mended ones. None stands twice.
- Class of each row: fit. K18, K19, K23, K25 are R1 by the frame; K16 by N9's F2 (`carry.py` is in `project_files`). K24 stays.
- Citations by id: fit with 2, 3. A script resolved the 141 it matched in rules, skills, roles, tools, mechanism tables and `measure/`: each is on one of the pages.
- A kept row alone in a new project: fit with 2, 4, 5. The four keys exist; every path ships or is a starter's.
- Names left: fit. "The old forge" in six events, the label `Память:`; no `L-`, `t-`, "forge 2", "factory", "she".
- Owed lines and checks: 1. On a35183ff0 `rule_cuts`, `carry`, `refs`, `words`, `ties`, `ci.py --only size,product-docs,project`: exit 0. On the draft only `rule_cuts` is 1.
- Who writes the next reading: fit. The Architect, on the project's page; `COORDINATOR.md` (the Architect takes the weekly calibration), `session-retro` and the foot agree.
- Readers: 3, 7. Mine: `git grep` over the tree but specs, logs, runs, `factory/`; control: it finds the known K18.
- Script: a new row, a reading as its own line, a changed pair, a second run, no N8, no N9: stops, nothing written. A new class line, or a reading inside the old paragraph: moved.
- Landing order: over N10b; over N9, N10a, N10b; over N12, N9, N10b: green, same page. N10b after N11: `rule_cuts`, `refs`, `ties`, `words` green; only the section order of `rule-origins.md` differs.

## Seam and class notes

- Q1 requirements and edges: fit_with_fixes -- 1 to 5.
- Q2 silent points: fit. Q3 seams: fit -- five files, one new section.
- class completeness: (Q4) null of each key (4), "this file" on both pages (6), pointers (all in their new homes), citations; neighbours N9, N10a, N10b, N12.
- Q6: none found: grepped "B9 classes", "Readings" over rules and skills.
- Q10: I3, I5 hold with 3. VARIETY: fit with 2, 4.
- Q9: no raise; five ties rows leave. Q11: fit.
- Q12: fit -- the project's part is reached by a key or its page, "where it exists".
- Node answers: fit.
- otherwise: fit_with_fixes. Tried: null adapter, another chat language (4), a first reading (2, 5), no exam, no project page, a row with no class: a door for each.
- Forks: none breaks anything; F2 (a) needs 5.
- Exclusions that stay: `ci.yml`, `gh` (R5); six "old forge" events.
- Mechanism gate: `forge/project/*.md` is a mechanism path only once N5 lands (its spec adds it).
- Volume: no `test:` table; 0 and 0.
- `base f8dd41aac is origin/main: no`: 91ce253f1, where `calibration.md` is the same.

probe: none -- rule texts and a one-off script, no new behaviour in code.

## Not run, and one red

- Actions; a real new project; `carry.py` with the old forge's root.
- `test_home.py` and `test_carry.py` on a35183ff0: 245 passed, 15 errors (`test_refused_only_from_a_foreign_cwd...`, a UnicodeDecodeError). The same 15 at f8dd41aac.

## Trail

Whole: both drafts, seams, `calibration.md`, N9's review, `project.json`. In part: facts, frame (classes, Q1), N9, N10b, N5, N7, N8 (Grep), `rule_cuts.py`, `retro.py`, exam T2, `retro-destructive`.
Commands: `dod.sh <base>` (outputs `dod_*.txt`), `wd.py`, `cites.py`, `edge.py`.
