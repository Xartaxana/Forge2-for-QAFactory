# Build review of N9, N10a, N10b, N11: the texts read together (L-705ZSB, t-11353ZSB)

critic. Head fc63e7f8a, base e4bef3b69, both read by `git show`; the worktree was not changed. Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11353ZSB-1`; its clone `r`, branch `fix`, holds the fixes 1 to 5 as one commit, `np` is a new project made of the general half.

verdict: fit_with_fixes -- no rule is lost and none stands twice; two moved lines miss the reader they bind, the weekly exam list does not see the project's pages, and four pointers name the page a line left
failure_class: spec
blocking: 0; fix before merge: 1 to 5

## Findings

**1. The weekly list of roles due an exam no longer sees a moved rule (fix before merge; `measure/seeded/forge/sets.yaml`, `units` at lines 5, 184, 500, 624, 783, 922).** Calibration row R1 reads `seeded.py due`, which counts commits on each role's `units`. Those still name only `CLAUDE.md`, the role page and `forge/COORDINATOR.md`. Shown in the clone by `edits_since`:

| one edited line | units today | units fixed |
|---|---|---|
| the One road line in `ROLES.md` | critic 0 | critic 1 |
| a Measuring runs line in the project's `COORDINATOR.md` | lead 0, architect 0 | 1, 1 |
| control: the One road line in `critic.md` | critic 1 | critic 1 |

Before the move the first two counted. Add to `units`:
- critic, builder, designer: `"forge/project/ROLES.md#Worker duties"` and `"forge/project/ROLES.md#<role>"`;
- scout: `"forge/project/ROLES.md#Worker duties"`;
- lead, architect: `"forge/project/COORDINATOR.md"`.

The same surface, for later: `arms.yaml` pins an older commit, and `seeded.py:173` lets `put` hold only `instructions` and `role`. At the next pin the roles would be examined without their moved lines. Today only N10a's spec says so, and nobody opens it at that moment. Proposed work-list row, executor the Lead: "Before the exam's next pin: the arm `new` also puts forge/project/ROLES.md and, for lead and architect, forge/project/COORDINATOR.md."

**2. The push command left the text of the one who pushes (fix before merge; `CLAUDE.md:3`, `forge/project/ROLES.md:7`).** `universality.py text` before a push stood in `CLAUDE.md`, which the Lead's session loads. It now stands under Worker duties of `ROLES.md`. The start print does not send the Lead there, `CLAUDE.md` sends "every worker", and a builder does not push. The Lead is left with "read both for it", by eye, and no gate stands behind it. `rules_coordinator` has 39 bytes free, so the line cannot move there. Instead:
- `CLAUDE.md`: "read its Worker duties (the Lead too) and, if no dispatch printed it, your role's section"
- `ROLES.md`: "- Before a push: `python -B forge/tools/universality.py text` on commit messages and PR text (a file)."

`rules_worker` is then 49,998 of 50,000.

**3. `-count=1` has no pointer, and its one print names the wrong page (fix before merge; `forge/TESTING.md:29-32`, `forge/tools/dispatch_go.py:12`).** Item 7 lost the line, and the only pointer to `PAGES.md` on that page is about Layer-3 functions. Only a builder whose dispatch prints the Go duty learns of it. The Go duty a builder gets ends "(forge/TESTING.md)", where the line no longer is.
- `dispatch_go.py`: `run go test always with -count=1 (forge/project/PAGES.md)`
- `TESTING.md`, the end of item 7: "and Actions runs it. A local run of the project's own test tools: forge/project/PAGES.md, where it exists."

**4. `session-retro` says a false thing about the class list (fix before merge; `.claude/skills/session-retro/SKILL.md:50`; seam N10b/N11).** "The class lines persist in the `B9 classes` list under the table of forge/calibration.md". The list left that page; row B9 and the foot say "the project's page". N11's spec kept the sentence because the foot answers there. Whoever follows the skill as written puts the project's classes on the shared page. New end: "The class lines persist in the `B9 classes` list of the project's page that forge/calibration.md names (row B9)."

**5. `factory/RULES.md` sends to a heading that is now only a pointer (fix before merge; lines 3 and 105).** Both name "`forge/COORDINATOR.md`, Package changes" as the home of the pass form; that heading holds "See the project's page." Write `forge/project/COORDINATOR.md` in both.

replacement texts: 1 to 5 built in the clone, read in place, corrected and read again; not re-read: none. The row text of finding 1 was read, not built. In the clone: `rule_cuts.py --base fc63e7f8a` 0 fragments, so no `rule-reworded:` line is owed; `refs` and `carry` green; `ties --home` exit 0; `ci.py --only size,product-docs,project,lint` ok; `test_dispatch_go.py` 16 passed; `test_seeded.py -k "due or units or sets"` 80 passed; every new unit resolves at HEAD.

## What was compared, per node

- N9: word diff of `COORDINATOR.md`, `CLOUD.md`, `TESTING.md`, `siblings.md`; by script, each base line is unchanged, moved or paired with a reworded one: 14 moved verbatim, the split ones (carry verdicts, estimate, Release) read by eye. Duties whole; 3, 5.
- N10a: the same over `CLAUDE.md` and the role pages: 20 moved verbatim, the Architecture line with its first words changed. Duties whole; 2.
- N10b: word diff of all seven skills; five sentences went to `PAGES.md`, `carry:` lines to `rule-origins.md`. Duties whole; 4.
- N11: a cell diff of every row, keyed by its number: 83 old rows, 38 on the general page, the rest on the project's; none missing. Every moved row is byte-identical except K23, whose "no K22 line" is rightly mended. No threshold, command or first catcher is lost; 1, 4.

## Lines a role of this repository no longer sees at its moment

1. Lead and Architect, at a push: `universality.py text` (finding 2).
2. Lead, critic, or a builder with no printed Go duty, at a local `go test`: `-count=1` (finding 3).
3. Architect, at the weekly reading: no line is lost, but the R1 list is blind to edits of the project's pages (finding 1), and the reduction is sent to the wrong page for the class list (finding 4).

At the start: none. The print names both coordinator pages. At a dispatch: none. The sections print whole, none cut: critic 3.6 KB, designer 2.1, builder 1.2 of 6.0; scout has none; the Dispatch form section holds the two lines moved into it.

## Seam and class notes

- requirements and edges (Q1): fit_with_fixes -- 1 to 5.
- seams (Q3): fit_with_fixes -- 4. The design link, the frame-spec clause, `product_rules` and the chat language are worded alike across the nodes.
- class completeness: axis 1 walked over rule pages, skills, tools, hooks, mechanism tables, exam data and `factory/RULES.md`; the neighbours are the findings.
- DUPLICATION AND CONSISTENCY (Q6): none found: no line over 60 characters stands on two of the pages compared (script over 19 pages).
- CODE QUALITY (Q7): fit -- the code changes are refusal texts only, and they match their checks.
- ratchets (Q9): no raise; only rows of `ties.json` leave.
- silent points (Q2), VARIETY (Q10): fit. Judgment moved into code (Q11): none.
- One road (Q12): fit -- the project's part is reached by a key or by its own page.
- general page in a new project: fit -- `np` started; the role sections print nothing, the form prints, the start line names a page that exists. A script found no unconditional path that a new project lacks, except folders made at first use.
- otherwise: tried: no project page (the "where it exists" clauses hold), an empty role section, no `PAGES.md`, chat language `en`, a role launched with no printed dispatch: each has a way.
- Tests (Q5): fit -- two expected texts and one row follow the changed refusals.
- Outside this review (hook code): `budget.py::COORD` matches `COORDINATOR.md` in any folder, so reading only `forge/project/COORDINATOR.md` silences the reminder to read `forge/COORDINATOR.md`. Tried on four paths: `(?<!project[\\/])COORDINATOR\.md$` tells them apart. Proposed node, executor the Lead; its id comes from the work list.

probe: none -- rule texts; finding 1 is shown by a run with a control instead.

## Trail

- Whole: the seams file, `calibration.md`, the project's three pages, `siblings.md`, `TESTING.md`; every other changed page and table by diff. In part: the four plan reviews, the N10a and N11 specs, the tools named above. The N9 and N10b specs and the principles table: by search only.
- Scripts in the scratch folder: `prov.py` (line origins), `rows.py` (calibration rows), `newproj.py` (dead paths), `due.py` (finding 1), `fix.py` (the fixes; the "Before a push:" wording was applied after it).
- `seeded.py due` ran on the head (all six roles due already); on the fixed clone it had not finished in 180 s, its result is not used.
- Not run: Actions, a real exam, `carry.py` with the old forge's root.
