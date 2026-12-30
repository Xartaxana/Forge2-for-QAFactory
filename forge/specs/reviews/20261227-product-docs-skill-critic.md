# Review: the product-docs skill, row K24, the register, the mechanism rows, two COORDINATOR sections (t-11183ZSW)

Reviewed: `f72c2abb` against `b94ef4f4`. "SKILL" is `.claude/skills/product-docs/SKILL.md`.

## Verdict

- SKILL.md: blocker -- F1, F3, F4, F5: followed word for word, B ends in "cannot judge", D can lose a sweep, C misstates the counter
- idea-goal line: fit -- right moment, points to B, adds no second goal document
- calibration K24 and its paragraph: blocker -- F2, F3
- siblings.md register: fit_with_fixes -- F12
- mechanisms.json: fit_with_fixes -- F11; the three older rows are fit
- COORDINATOR Measuring runs: fit -- `factory/hooks` is gone, "first request" matches the led road
- COORDINATOR Release: fit_with_fixes -- F9; no refusal for a running step found in `factory/tools/install/*.go`, so "discipline; no detector" is right
- failure_class: capability
- Q1 fit to the task: blocker -- the four procedures are there; F1, F3, F5 break their letter
- Q2 silent points: fit_with_fixes -- F8, F9
- Q3 seams: fit -- additive
- Q4 class completeness: walked each command, key, exit and form of the skill against the tool; the `docs:` line in COORDINATOR, builder.md, critic.md; axis 1. The neighbours of F5 agree with the tool (builder.md already says `none` when no page is edited), so F5 is the skill alone
- Q5 tests: n/a -- text and data rows, no new behaviour
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- the default questions repeat the tool spec 3.3, ordered there; the `docs:` form stands in four texts, see Cuts
- Q7 CODE QUALITY: none found: no code in the reviewed paths
- Q8 hygiene: fit
- Q9 ratchet raises: none -- `forge/budgets.json` is not in the diff
- Q10 architecture and VARIETY: fit_with_fixes -- F7, F10
- Q11 role's judgment in code: fit -- truth stays with roles
- Q12 one road: fit_with_fixes -- "factory" occurs 0 times in the skill, but F7 keeps its shape
- otherwise: blocker -- see its section
- replacement texts: F1 to F12 re-read; not re-read: none. F1 and F5 were also run on a sample shop
- probe: none -- text and data only, no new behaviour

## Findings

**F1. Blocks. SKILL B.1, B.3, B.4 (lines 75-84): the first card never adds a kind, so the product goes to exit 2.** I followed B for a web shop. B.3 has the author add the page and the map row; B.4 has the Lead set `"built": true`. Result: `cannot judge: kinds: empty, and the product is marked built`, exit 2 from `inventory` and `complete`. With two kinds of which one is still unbuilt: exit 2 again. B.1 also does not say that the keys must stand: `{"built": false}` alone gives exit 2 from every command. Replacement:

> 1. The session that leads the product's first idea (the Architect or the Lead) creates the data file: `"built": false`, `pages`, the code folders in `code.roots`, and `kinds`, `blocks` and `code.map` empty. An absent key is "cannot judge"; an empty one is not. Only under this mark, or a kind's own `nothing_yet`, is a missing list quiet.
>
> 3. The first merged card that builds something creates the first capability page by its `docs:` line. Its author removes `(not built)` from the part built, adds the page and its code to `code.map`, and adds to `kinds` the kind of surface the part opens; a kind listed there with nothing built yet carries `"nothing_yet": true`. The critic checks that the marks left are only those the diff builds.
>
> 4. The Lead who accepts that card sets `"built": true`; until then `inventory` answers 1, take the mark off. From then on a kind with an empty or missing list and no `nothing_yet` is "cannot judge".
>
> 5. Every later `(not built)` is removed the same way, and a kind's `nothing_yet` with its first item, by the author of the card that builds it. The rest is procedure C.

**F2. Blocks. forge/calibration.md:87, K24 (a) and (e): the first reading reports 84 false findings and asks for the gate.** The last calibration is 23.12.2026. `changes --since 2026-12-23` prints `good 0 of 84` and 84 `miss:` lines: no page and no rule existed then. By (a) each is a finding; by (e) 0 % sends phase 4 to the Architect. The row also does not say what exit 2 means (`the clone is shallow`, reproduced; cloud clones can be shallow), nor `good 0 of 0`. Insert after the command in (a):

> ; the first reading takes `--since <the merge commit that brought the docs: line into main>`, and a missed commit written before that merge is named and is no finding; exit 2 (a shallow clone, say) and `good 0 of 0` give no number, and the reading says so

**F3. Blocks. SKILL D (lines 107-108) with K24 (c): a sweep can stop after its pairs and nobody sees it.** The recording session "writes the pairs"; "the Lead of the sweep" appears only in step 6 and nobody is named to it. K24 (c) looks for a change with no pairs file and for bad rows in lists; a pairs file with no list passes both. The trigger is also wider than the row: any decision cancelling an earlier one, where K24 says "about the product". Replacement for lines 107-108:

> It starts with whoever records the change: the session that writes an owner's word or a decision cancelling an earlier statement about the product, or a goal document that drops one, writes the pairs in the same move. That session leads the sweep, or opens a work-list record that names the pairs file for the Lead who will. Pairs found missing later are written by whoever finds the gap. One cancelled sentence takes the same steps in small: one pair, one list; a list with no place is written too. With no data file yet, its key `texts` is written first.

In K24 (c), after "has no pairs file": `, and a pairs file with no list of the same name,`

**F4. Blocks. SKILL D.1, D.4 (lines 110, 118): the file names hold only a date.** `20261227-docs-sweep-pairs.md` and `-list.md` already exist, so a second change recorded today overwrites or mixes with the first. Replacement: `<date>-<change>-docs-sweep-pairs.md` and `<date>-<change>-docs-sweep-list.md`. K24's glob `*-docs-sweep-list.md` still finds them.

**F5. Blocks (E2, E6). SKILL C.2, C.3, C.5 (lines 91-99) state the counter wrongly.** Runs on the sample shop:

| Commit on mapped code | Skill | Tool |
|---|---|---|
| edits the owed page, no `docs:` line | a miss | good |
| one of several, copies `docs: docs/cart.md -- ...`, page edited in another commit | as C.2 tells | miss |
| `docs: docs/cart.md --the total of the README` (space before the dash) | right form | miss: "names docs/README.md" |
| edits and names a page the map does not owe | right form | miss |
| only touches `api/`, outside `code.roots` | printed `not in the map` | nothing printed |

Replacement:

> 2. The author edits the page by "How a page is written" in the commit that changes the code, and copies the line into its message. Another commit of the same branch that edits no owed page says `docs: none -- <why>`, for example that the page is edited in a later commit. A Lead or an Architect who commits product code writes the line too.
>
> 3. `changes` counts commit by commit. `docs:` begins a line; a space stands on each side of the dash, or the words after it are read as page names. A miss is a commit on mapped code that names a page it does not edit, or that edits none of the pages the map names for it and has no `docs: none` with a reason. A commit that edits an owed page with no line counts as good: the critic sees that one.
>
> 5. A new page adds its row to `code.map`; a new kind or generated block adds its key; a new top folder of code is added to `code.roots`, since outside the roots nothing is printed. Code under the roots and outside the map is not judged: `changes` prints it as `not in the map`, and the weekly reading settles each such folder.

**F6. Fix before merge. SKILL A.3 (lines 29-30), E5: the map and the question have no place.** If the owner does not answer, a later session finds neither. Replacement:

> 3. **Map and page list** (the Lead; the Architect checks), in `forge/specs/recon/<date>-<product>-capability-map.md`: the capabilities, the pages proposed, what matters most. STOP: the owner confirms the list; the question also stands as a work-list record for her. Until she answers, the overview and one sample page go through the steps below and the other pages wait.

**F7. Fix before merge. SKILL A.1, A.2, A.6, A.10, D.1 keep the shape of a command-line product.** A web shop has no subcommand, no "scratch project", no check of command names, perhaps no package; a small product has no eight capabilities. Replacements:

- A.1: "An item is the smallest thing a person can call or open: a subcommand, an address, a screen."
- A.2: "Usually eight to ten capabilities, fewer for a small product, split by ..."
- A.6: "... runs the product in a scratch copy (a program in a scratch project, a service as a local instance). A sentence whose run is impossible there, a payment provider say, is cut and listed under `not established:`."
- A.10: "The pages enter what the product ships, where it has a package, and the check that reads command names in its texts, where it has one."
- D.1: "lists for what left: files, commands, screens, roles, stages, stops, records, and its words ..."

**F8. Fix before merge. SKILL A.8 (lines 37-38) loosens an approved number.** The goal's number 2 is 100 %; the skill allows a written reason and names no place for it. Replacement: "`complete` names every item on some page (the goal is 100 %); an item still unnamed stands with its reason in the map of step 3."

**F9. Fix before merge. SKILL C.7 (lines 102-103) and COORDINATOR Release: who builds the README, and which one.** No command builds it at this head, and "its README" right after "the package" reads as `factory/README.md`, which is the overview itself. Skill: "The Lead of the release builds the release's README from the overview, by the tool once its docstring has the command, by hand until then; ...". COORDINATOR: "its README" -> "the release's README"; F12 frees the bytes.

**F10. Fix before merge. Two choices with no otherwise.**
- SKILL lines 61-63: a table block cannot be filled as told. `blocks` prints `craft-pages (35 lines ready)` and not the lines, and marks inside a line are refused (exit 1). Add: "Each mark stands alone on its line. While the tool's docstring has no command that writes a block, the author puts the source's lines between the marks (a program's in a fence, a table's under the titles of its `blocks` key), and `blocks` names the first line that differs."
- SKILL lines 129-137: a text of none of the seven kinds (a shop's mail template or legal page) has no rule. Add under the table: "A text of another kind: the scout names the kind in its row and the critic judges it. When a pair is corrected, the places under it are judged again."

**F11. Fix before merge. forge/mechanisms.json, the new skill row.** `size_ratchet.py` prints `ignored: mechanism row .claude/skills/product-docs/SKILL.md names no item`, its only ignored row; no other skill has one. It says "about 170 lines"; the file has 145. Drop the row: the task named three rows, and the skill's State and K24 carry the same answers.

**F12. Fix before merge. forge/COORDINATOR.md, No extra documents, against the new register.** It sends the reader to "the axis of main-document owners"; the register says "not an axis". Replace the parenthesis `(the axis of main-document owners)` with `(its second table)`, 17 bytes shorter.

## otherwise: the case tried at each choice

- built or not: part of the kinds built -> exit 2 (F1)
- `docs: <page>` or `none`: one of many commits (F5); an owed page edited with no line (F5)
- in the map or not: outside the roots (F5)
- the owner's answer: silence (F6)
- verdict kinds: a corrected pair (F10); kinds of text: a mail template (F10)
- `changes` answers: exit 2 and 0 of 0 (F2)
- the release README: no command yet (F9)

## Edges

- E1: no data file: exit 2 from all commands, and A.1 or B.1 creates it, D does not (F3); `built` false: F1; built: fit
- E2: F5
- E3: K24 (c) catches it; the skill gives no repair (F3)
- E4: K24 (b) saves a zero: fit; an empty sweep list: F3
- E5: F6
- E6: commands, keys, exits and mark form agree with the tool, except F5 and F10

## Cold read

- **B, a web shop.** I stop at B.1 (which keys must stand) and at B.4 (exit 2). With F1's texts the same run gives exit 1 at the author's commit and exit 0 after the Lead's.
- **D, one cancelled sentence.** I stop at "the Lead of the sweep" (is it me?), at the file name already taken, and at the size: nothing says one sentence may go in small.

## Cuts that lose no step (weakest first)

1. State: "No gate refuses ... that row reads" (K24 (e) says it) and the `(case: ...)` lines (the head points to the same files).
2. D.4, "The counts at its head are made by a script": no such script is kept.
3. C.6, second half: it repeats lines 46-47.
4. A.7, "in the first pass no page passed its first review": it stands in the notes' Lessons.
5. C.1, the two forms: COORDINATOR Dispatch form holds them; keep "which page: `code.map`".

## Spot-checks

- Sweep numbers: 336 places in the list's head, as the skill says. [private] tokens: in the notes, as the row says.
- "K24 for code folders outside the map" in the data-file row holds only under `code.roots`; F5's text of C.5 closes it.
- `docs: none` with a reason on a code-only commit: good 1 of 1. Control, the same commit with the copied page line: good 0 of 1.
- No refusal in install: `grep -rn "running\|refus" factory/tools/install/*.go` finds refusals of arguments, links and digests, none for a running step.

## Trail

- Read whole: SKILL.md, the plan, the first-pass notes, `product_docs.py`, `product-docs.json`, `git show cbd5a922`, the diffs of the reviewed paths. In part: the sweep list and pairs, the tool spec (sections 1 to 3), calibration 3, `size_ratchet.py::gaps`, `items`.
- Run at the head: `inventory`, `blocks` (1 compared, 0 different), `complete` (31 of 35), `changes --since 2026-12-23` (0 of 84), `size_ratchet.py`, `test_calibration.py` (9 passed). The other layer results are the dispatcher's.
- Sample shop: scripts `dry.sh` and `dry2.sh` in the session scratchpad, folder `t-11183ZSW-1`; nothing in the reviewed tree was changed.
- Not read: the CI run of pull request 330; its head was `fd99f78b`, not the reviewed commit.
