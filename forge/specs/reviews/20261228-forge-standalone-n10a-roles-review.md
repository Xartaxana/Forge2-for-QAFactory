# Plan review of N10a, worker rules and roles (L-705ZSB, t-11317ZSB)

critic. Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11317ZSB-1`.

- Base `base2` = e3139b222 in `r`: main at b0cb4990c, the N9 critic's f8dd41aac (N8 simulated), and `role_lines` of N5 3.8 as a stand-in. Main at f67f7125f changes none of the files.
- `x` **94b40c9fa**: every fix below.
- **`texts-fixed.md`: the texts file with every fix in it**, ready to copy over the draft.

verdict: blocker -- on today's main the script stops at line 8 of `CLAUDE.md`, and a project's rule for every role reaches no role; with the fixes every DoD command is green
failure_class: spec

## Findings

**1. Main has moved: line 8 of `CLAUDE.md` (blocks; texts, `PAIRS` and page).** `stop, nothing written: CLAUDE.md: 0 times, one expected: 'the same way as the package;'`. In place of that pair:

```python
    (K, "PR text: before a push run `python -B forge/tools/universality.py text` on both (PR text as a file);",
        "PR text: read both for it before a push;"),
```

The general half becomes "Every release text is English with no Cyrillic; no gate seeks it in a commit message or PR text: read both for it before a push". The duty stays where the tool does not ship (`project_files` lists it). On the page:

> - `factory/` is English with no Cyrillic (C1-2 checks it).
> - Before a push run `python -B forge/tools/universality.py text` on a commit message and, as a file, on PR text.

The owed line on `factory/` loses "too".

**2. Nobody is sent to Worker duties (blocks; texts, second pair).** N7's starter says of that heading: "which no dispatch prints and CLAUDE.md sends to". The draft's words are "the project's own rules for your role". A builder whose launch text printed `## builder` stops there; a rule for all roles is never read. Codex profiles reach the page by this line alone. The new half of the pair:

> in `forge/project/ROLES.md`, when it exists, read its Worker duties and, if no dispatch printed it, your role's section; the return

The page's second line becomes "Worker duties binds every role."

**3. Words a reader cannot resolve (fix before merge; texts).** "the project's page" stands in `critic.md` and `designer.md`, which name no page. "both files" (critic 27) names none.
- critic: `- One road: axis 1 of `forge/siblings.md` and the project's ROLES.md. (Q12)`
- designer, under the heading One road: `- Axis 1 of `forge/siblings.md` and the project's ROLES.md.`
- critic 27: `(P-n, both PRINCIPLES.md)`

**4. "the package" left in three general lines (fix before merge; texts).** Critic 42 orders a grep "over the package", critic 43 speaks of "a package diff"; section 2 names neither. By R7, at no byte: "over the product," / "Hygiene on a product diff:" / builder 34 "never into the product;". In section 2, "Tied by meaning", drop "the package" and builder 34.

**5. The `narrowed:` line, asked during the review (fix before merge; texts).** Best in the Q9 line, critic 24: a lost folder weakens a ratchet as a raise does. The full sentence is 111 bytes, this clause 64:

```python
    (R, "an unnamed raise is a blocker. (Q9)",
        "an unnamed raise is a blocker, an unexplained `narrowed:` line of the CI row `size` a finding. (Q9)"),
```

**6. Bytes (fix before merge; texts).** With 1 to 4 alone the sum was 50,067. Paid with words that hold no rule; every id and date stands in `rule-origins.md`:
- `(case: an exam:` (`CLAUDE.md` 26); `(case: 65 spec rejects --` (critic 27); `(case:` without its date (critic 87); `(case: Cyrillic found in a package)`; `(case: 113 line references in one spec)`; `(case: two critics deleted a sibling's clones,`;
- builder 15 without "(a project file's)", the spec's own first words to give up;
- the page: "CI row `ties`: read its `boundary:` lines."

Result: **49,993**, from 49,999. While main changes no paired or moved line, the sum falls by 6, so the ceiling holds.

**7. Five notes open no line of their section (fix before merge; texts, pair of the head of `rule-origins.md`).** Their lines are on the page now, and the head does not say so. After "no code checks that.":

> A line that moved to a page of `forge/project/` keeps its ids and notes here under the heading it left.

**8. The spec's numbers and claims (fix before merge).**
- Section 2, row 8: "split R1, R4, R8 | the half on `factory/` and the command of `universality.py` go to the page; the duty on release texts, commit messages and PR texts stays (fork F3)". Row 26: "an exam". Builder 15: "or its twin in forge/project/".
- Section 2, critic, add: `| 24 (not marked) | N2's build review, 6 | the narrowed: line of the row size |` and `| 42, 43 (not marked) | R7 | "the product" |`. Builder 34: add "never into the product".
- Section 3, Cap: "The largest, `critic`, is 3,584." Worker duties: "Its two lines: C1-2 holds the first, nothing holds the second."
- Section 4: "Measured by the plan review: exit 0, `cuts: 4 fragments, 0 ids gone, 4 covered`, and six `unused:` lines, which are not red; all ten stay, since another line of main may tip them."
- Section 6, ceiling: "before 49,999, after 49,993, 7 free; on a stop, back to the Lead". Room: "the general files alone are 42,818, the starter 368".
- Section 6, Principles: add "`words.py` walks the page only after N12; until then P31 there is judged by nothing" (citations fall from 14 to 13; 31 after N12).
- Section 5, `arms.yaml`: "adds `forge/project/ROLES.md` to the two `remove` lists and lets the arm `new` put it too, or its roles lose the moved lines" (`estimate, not verified`).
- Section 8, last paragraph: "`general files 42818 + project page 7175 = 49993`, `80 pairs, 21 lines moved`".

replacement texts: 1 to 7 built, run and re-read; 8 re-read; not re-read: none. Script inputs traced: today's main, a second run, a changed moved line or pair, a grown page, N5, N8 or N9 absent, N12 first.

## Every edge of the dispatch

- Pairs keep their duty: fit_with_fixes -- word diff of all files read; 1, 2.
- 21 moved lines whole, one home: fit -- the script compares them.
- A dispatch printed by no tool: fit with 2. `other_vendor.py` takes a task `dispatch.py` printed.
- Pointers in `rule-origins.md`: fit -- a script compared ids per section: none lost; 7 for the notes.
- General pages alone: fit_with_fixes (3, 4) -- the four keys exist. Paths a new project lacks: `rule-origins.md`, "where it exists"; `ci.yml`, without backticks; `forge/project/PRINCIPLES.md`, which the starter makes.
- Names left: fit with 4.
- `rule_cuts.py`: fit, no other cut.
- `carry`, `refs`, `words`, `ties`, `size`, `ci.py --only size,product-docs,project`: exit 0; 13 ties rows leave, none enters. A false path on the page: `refs` red.
- Ceiling with N7's starter: green; empty headings print nothing.
- Order: N12 first or after: same tree but `ties.json`, green. A branch cut earlier conflicts in three files, as N9's review found. N10b's accepted script runs after `x`: 66 pairs.
- Readers: fit -- own `git grep` of the names and `agents/` over tools, hooks, board, skills, measure, CI. Beyond the spec: `dispatch_line.py` (file stems), `arm.py`, `seeded.py` (a commit). None reads a changed text. Control: `other_vendor.py` found.
- Main changed a line, a second run, no N5: it stops, nothing written.

## Seam and class notes

- Q1: fit_with_fixes -- 1, 2. Q2, Q3: fit.
- Q4 class completeness: walked: each class over `CLAUDE.md`, five role pages, `AGENTS.md`, five Codex profiles; the moved legend's other users (`calibration.md` writes full paths).
- Q6: none found: no second pointer.
- Q7: fit. Q8: fit, LF kept. Q9: no raise.
- Q10: I3, I5 hold. VARIETY: fit -- a missing page, heading or key has a way.
- Q11: fit. Q12: fit -- one page, one print for every role. Node answers: fit.
- otherwise: fit_with_fixes. Tried: a rule for every role (2); no `universality.py` (1); `product_rules: null` (nothing to check); no frame spec (the lines say when they bind).
- Forks: F1 to F7 break nothing; F6 holds only with 2.
- Exclusions that stay: `W-` ids, "the old forge" in one event.
- Volume: no `test:` table, no code: 0 and 0.

probe: none -- rule texts and a one-off script, no new behaviour in code.

## Not run, and what is red

- The real N5, N8, N9; Actions.
- Nine test files that name these pages, before 5 and part of 6 were added: 81 failed, 15 errors, 874 passed, on base and fixed build alike, the same 96 names (`test_budgets`, `test_home`, `test_rule_cuts`): the simulated nodes, not N10a.

## Trail

Whole: both drafts, seams, N9's review, principles table, the rule files. In part: the facts, N5, N7, N9 to N12, frame, `words.py`, `dispatch.py`, N2's build review.
Runner `dod.sh`; outputs `o1` (draft), `o2` (fixed), `o3` (N12 first).
