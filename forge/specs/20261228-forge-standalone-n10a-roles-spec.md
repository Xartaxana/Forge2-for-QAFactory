# N10a: worker rules and roles, general and the project's own (L-705ZSB, t-11309ZSB)

designer: this file (first draft, for the Lead's acceptance)
second file: `forge/specs/20261228-forge-standalone-n10a-roles-texts.md` ("texts file"): the script with every pair, the new page whole, the lines the commit owes
seams: `forge/specs/20261228-forge-standalone-n10-seams.md`, with the Lead's two rulings given during the draft: "the frame spec" is worded "where the project has a frame spec"; the skills are walked by `rule_cuts.py` (N10b only)
Память: роли; скиллы; правила исполнителей проекта / roles split; project role rules; ROLES.md -- по теме узла ничего (a miss is no proof; the Lead's search, not repeated)
manifest-skip: a run of any command -- the designer has no shell; every output is `[unrun]`, read out of the code; every count marked `estimate` has its command

## 1. Scope

`CLAUDE.md` and the role pages stop naming this project. Twenty-one role lines and half of one worker line go to `forge/project/ROLES.md`; pointers go to `forge/rule-origins.md`. `AGENTS.md`, `scout.md`, `architect.md` and `.codex/agents/*` do not change. No rule is added, dropped or softened. Lands after N5, N8 and N9.

variety: none -- the factory's package does not change; "what if the project is built another way" is answered by its own page.
Frame invariants: I1 (no check is added), I3 (texts name keys), I5 (section 2, the script's comparison, `rule_cuts.py`). `factory/RULES.md`: none touched.
`project differs:` it writes its own lines under the role headings or none; section 6 says what a `null` key means. `free agent:` not applicable, the pages bind the forge's workers. Harness: any; every host's profile sends to `CLAUDE.md`, and it names the page.
Checks added or altered: none.

## 2. The class of each line

Numbers are those of the facts file (ea5cb01b2); 60fc950f2 changed one line since, critic 67, and moved none. "Case" is text inside `(case: ...)` or a `tool:` note, which `rule_cuts.py` does not compare. Old and new words stand side by side in `PAIRS`.

### `CLAUDE.md`

| Lines | Class | What happens |
| --- | --- | --- |
| 1 | R6 | "forge worker rules"; the title is a home in five ledger rows |
| 3 | R8, frame 2 | names `forge/project/ROLES.md` in the frame's words; the legend of `dev1.jsonl`, `FH-`, `fr:`, `fp:` goes to the head of `rule-origins.md`, where those ids now stand; `carry:` and `rows:` stay explained, since COORDINATOR sends here for them |
| 6 | R8 | pointers leave the case, with `D-0035` (fork F7) |
| 7, 15, 19, 24, 35 | R8, R11 | pointers leave, the event stays |
| 8 | split R1, R4, R8 | the half on `factory/` and the command of `universality.py` go to the page under Worker duties; the duty on release texts, commit messages and PR texts stays (fork F3) |
| 12 | left | "a spec part" is a false hit of the mark `plan` |
| 13, 17 | R11 | the card id leaves, the tool stays |
| 14 | R11, N12's wish | both principle files; `W-<n>`, `L-<n>`, `plan <h>` stay: they describe the form |
| 16 | R7 | the words of line 4 of COORDINATOR after N9, the key `product_design` |
| 25 | R7, R11 | "a product rule" |
| 26 | R8, R11 | "an exam"; W-347 stays |
| 30 (not marked) | N8 | "a CI job" in place of one half of the split job list |
| 33 | R4 | "the project's chat language (`chat_language`)" |

### `.claude/agents/builder.md`

| Lines | Class | What happens |
| --- | --- | --- |
| 8 | R2 | the path of the exam's result goes to `rule-origins.md`; W-256, W-258 and the numbers stay |
| 9, 13, 17 | R11, R8 | id leaves |
| 14 | R1 | moved whole, as N9 moved the line on carry verdicts (its F2): `carry.py` and the ledgers are the project's |
| 15 (not marked) | N8's wish | "or its twin in forge/project/" |
| 16 (not marked) | R2 | the key `docs_data`, N9's words |
| 32 | R8 | "(old forge docs/RUNBOOK.md 9.8)" leaves |
| 34 (not marked) | wording, R7 | "never into the product"; "a live project outside this repository": a worker of another project would read "a live project is read-only" as his own |
| 35 | R8 | "(FR-4, FR-57)" leaves |
| 37, 38, 39, 40 | R1 | moved whole |

### `.claude/agents/critic.md`

| Lines | Class | What happens |
| --- | --- | --- |
| 8, 18, 19, 28 | R8 | pointer leaves; K2 is a row of a page that ships |
| 9 (not marked) | follows 48 | the example names a line that is still on the page |
| 14 | R1 | moved whole; one short line stays, so Q12 has an answer everywhere (fork F1) |
| 16 (not marked) | R1 | moved whole: the same class (F1) |
| 15, 45, 64 | R1 | moved whole |
| 24 (not marked) | N2's build review, 6 | the `narrowed:` line of the row `size` |
| 26 (not marked) | the Lead's ruling | "where the project has a frame spec, which invariants of its section 1" |
| 27 | the ruling, R11, N12's wish, R2 | "the frame invariants, if any" (26 has just said when), "both PRINCIPLES.md", the key `product_rules`; `t-896` leaves |
| 42, 43 (not marked) | R7 | "the product" |
| 44, 46, 47 (not marked) | R1 | moved whole: the scanner `universality.py`, its allow file and its door marks are the project's (fork F2) |
| 48 (not marked) | R1 | moved whole; "Architecture, as above" becomes "Architecture (Q10)", because "above" is on another page (F2) |
| 65 (not marked) | seam 4 | two mentions of `ci.yml` lose their backticks |
| 67 | R1 name in a general line | "under the Go module's folder", N3's words. Main changed this line in 60fc950f2 (the Bash timeout); read again: it stays, and the pair's words still stand in it once |
| 84, 87, 88 (84, 88 not marked) | R11 | ids of retros and a task leave |

### `.claude/agents/designer.md`

| Lines | Class | What happens |
| --- | --- | --- |
| 14 (not marked) | the Lead's ruling | "Section 1 carries, where the project has a frame spec, the variety walk of that spec's section 1" |
| 16 | principles table | "safety" stays, P13 leaves; P27 ships |
| 17, 18, 19 | R1 | moved whole |
| 30 (not marked), 33 | R11, R8 | id leaves |
| 41 | R1, by the principles table | moved whole, with P31, W-317 and W-321 |
| 42, 43, 44 (not marked) | R1 | moved whole: they say how 41 is applied and make no sense without it (F1) |
| 45 | left | "Every PRODUCER ..." is general and keeps the heading |

Tied by meaning and left: "Q10's VARIETY sentence" (critic 86): it stands in 26, which stays; "orchestrator" (builder 35): the agent that leads; "story", "docker" (critic 66): examples that name nobody; "the old forge" in the event of `CLAUDE.md` 15 (N9's choice 4). `scout.md`, `architect.md`, `AGENTS.md`, `.codex/agents/*`: no tie.

## 3. The project's page

`forge/project/ROLES.md` has the headings `## Worker duties`, `## builder`, `## critic`, `## designer`. N5's `role_lines` looks for `## <role>` in lower case and prints its lines right after the dispatch's header.

- **A role with no line: `scout`.** No heading, so its dispatch prints nothing and is not refused (N5, 3.8). A heading with nothing under it prints nothing too.
- **Cap.** N5 prints at most 6,000 bytes of a section. The largest, `critic`, is 3,584.
- **Worker duties is printed by no dispatch** (N5: a heading that is no role stays for its reader). The page's second line names it, and `CLAUDE.md` sends every role to it by name. Its two lines: C1-2 holds the first, nothing holds the second.
- **No general heading is left empty.** One road keeps line 45 and a line that sends on; Q12 keeps the same line in the critic's page. The other sections keep general lines, and `CLAUDE.md` names the page once for all roles.
- **The owed line of the frame's notes** ("read the `boundary:` lines of the CI row `ties`") stands here: fork F4.

## 4. Pointers, ledgers, lines owed

**`forge/rule-origins.md`.** Each pointer that leaves stands under its rule's heading, in N9's form. Notes and `carry:` ids of moved lines stay under the general heading. The legend stands in the head. New paths there have no backticks (N9's review, 2). Two notes change with the first words of their rule: the product line of `CLAUDE.md` and Architecture of `critic.md`.

**Ledger rows that must change: 5** (FR-1, FR-94, FS-34, FS-41, FS-46): the title of `CLAUDE.md`, by the script. Every other home keeps its heading. `carry.py check`: exit 0.

**`rule-reworded:` lines: 10**, section 3 of the texts file. Why no other cut appears (read in `rule_cuts.py`):
- a line moved unchanged is not "removed": `forge/project/*.md` is in `files`;
- cases and `tool:` clauses are stripped first, and backticks too, so critic 65 is no change at all;
- the rest keeps its numbers and, by my reading, over 0.8 of its weight; `paired:` lines are expected. "command: builder.md" in the project's coordinator page is a fragment of three words, all found in one window of COORDINATOR's head;
- a line that covers nothing prints `unused:` and is not red.

Measured by the plan review: exit 0, `cuts: 4 fragments, 0 ids gone, 4 covered`, and six `unused:` lines, which are not red; all ten stay, since another line of main may tip them.

**Ties rows that leave: 13**: four of `builder.md`, three of `critic.md`, two of `designer.md`, four of `CLAUDE.md`; none enters.
**`refs.json`.** No `allow` row falls: `n/a`, `before/after` (builder 12) and `origin/main` (critic 94) stay. The reason of the `line_ok` row of `dev1.jsonl` named `CLAUDE.md`; it names `rule-origins.md` now.

## 5. Readers

Grep `CLAUDE\.md|agents/(builder|critic|designer|scout|architect)|\.claude/agents|\.codex/agents|AGENTS\.md` over `forge/**/*.{py,json,js,html,yml,sh,toml}` (181 hits), the pages of `forge/`, the skills, `factory/RULES.md`, `measure/` (control: it finds the known `other_vendor.py`).

| Reader | Answer |
| --- | --- |
| `dispatch.py::role_lines` (N5), `test_dispatch_paths.py` | unchanged; prints for the first time here |
| `dispatch.py` `MECHANISM`, `READER_ROOTS`, the text naming "CLAUDE.md Worker duties" | unchanged: the heading stands; the page is under `forge/` |
| `other_vendor.py`, `codex_arm.py` (body of `critic.md`) | unchanged: the task text is printed by `dispatch.py`, the page's lines included |
| `.codex/agents/*.toml`, `AGENTS.md` | unchanged: they send to `CLAUDE.md` and the role page; one road, no second pointer |
| `rule_cuts`, `carry`, `refs`, `ties`, `words`, `size_ratchet` | sections 4 and 6 |
| `budgets.json` | unchanged, N8 wrote it |
| `product-docs.json`, `texts.files` | changed: the new page joins, as in N9 |
| `mechanisms.json`, row of `dispatch.py` | changed: it named `critic.md` as the home of the walk of choices |
| `forge/project/refs.json` | changed, section 4 |
| `forge/project/COORDINATOR.md`, the estimate line | changed, one word (fork F5) |
| `TESTING.md` item 5, skill `product-docs`, `factory/RULES.md`, `EXAMS.md` | unchanged: the builder's count and the lines on product code stay in place |
| `calibration.md` (it names Worker duties) | unchanged; N11 |
| skills `boot-diet`, `session-handoff`, `idea-goal` | N10b; what they name stands |
| `owner-words.yaml`, old specs, `measure/runs/**` | history |
| `measure/seeded/arms.yaml` | unchanged: a pinned commit. The change that pins a later one adds `forge/project/ROLES.md` to the two `remove` lists and lets the arm `new` put it too, or its roles lose the moved lines (`estimate, not verified`) |
| tests naming `CLAUDE.md` (`test_carry`, `test_rule_cuts`, `test_words`, `test_refs`, `test_ties`, `test_budgets`) | unchanged: invented pages |

Blind spot, a name built from parts: `words.py` joins `".claude/agents/" + n` and takes the folder, not a line.

## 6. Edges

| Edge | Outcome | Shown by |
| --- | --- | --- |
| Every listed line has a class; unlisted ties named | section 2 | the facts table against it |
| A moved line is whole and found | the script compares each with the page's block; one carries a named change | script |
| A changed line keeps its duty | `PAIRS` | the critic |
| Ceiling `rules_worker`, 50,000 | before 49,999, after 49,993, 7 free (measured by the plan review). The script prints the general files, the page and the sum, and stops above the ceiling; on a stop, back to the Lead | `wc -c CLAUDE.md .claude/agents/*.md forge/project/ROLES.md` |
| Room for N7's starter of the page | the general files alone are 42,818, the starter 368 | `size_ratchet.py` in a scratch clone with the starter in place of the page |
| `AGENTS.md`, 1,024 | not touched | `ci.py --only size` |
| `W-`, `D-` ids | W-571PGG, W-662LOQ, W-317, W-321 move with their lines and leave the role pages; same verdict on the new page (`words.py::mismatch`). W-95, W-256, W-258, W-347 stay | `words.py check` |
| Principles | P31 moves, P13 goes to `rule-origins.md`, P27 stays; N12's `listed:` line on `designer.md` is gone; `words.py` walks the page only after N12, until then P31 there is judged by nothing (citations fall from 14 to 13; 31 after N12) | `words.py check` |
| `refs.py` `scan` | cards on the page: C1-2, B15; new in `rule-origins.md`: B5, B11, B13, B3 and `plan 3.11`; all cited and resolved today | `refs.py check --base B` |
| `path_scan` | each backticked path on the page exists here; `forge/project/PRINCIPLES.md` has no backticks in `CLAUDE.md`, so N12 may land before or after | the same |
| A new project reads the general pages alone | keys named: `product_design`, `chat_language`, `docs_data`, `product_rules`: all in `project.json` (read). Absent there: `rule-origins.md` ("where it exists"), `ci.yml`: no backticks. No frame spec: critic 26, 27 and designer 14 say when they bind | Grep of the four names |
| `forge/project/ROLES.md` absent in a project | no line printed, no refusal; `refs.py` would name the backticked path in `CLAUDE.md`. Not in a project N7 started | N5, N7 |
| Page empty, or a role heading empty | nothing printed | N5 |
| Owed notes | N3: critic 67. N5: the headings. N8: the twin (builder 15), the room for the starter. N9: `CLAUDE.md` 16. N12 and the principles table: `CLAUDE.md` 14, critic 27, designer 16, 41. Frame: `boundary:`. `other-vendor`, `idea-goal`, `session-retro`, `session-handoff`: N10b | section 2 |
| Main changed one of the files | the script stops, nothing written, and names the words. A changed **moved** line: the builder puts main's line into the block and reports it. A changed **pair**: back to the Lead | script |
| Main brings a new tied line | `ties.py --home` red after the merge; the Lead gives its class | CI row `ties` |
| N5, N8 or N9 has not landed | the script stops and names the node | script |
| A second run | the page exists: it stops, nothing written | script |
| N10b | adds to `PAGES.md` and its own sections of `rule-origins.md`; no shared line | seams |

otherwise:

| Choice | A case it does not name |
| --- | --- |
| Class of a line | to the Lead; the line stays |
| `product_design`, `product_rules`, `docs_data`: `null` | nothing to read or to check: "if set"; no product code in the sense of builder 16 |
| `chat_language` | any value; the owner's language |
| A project with no frame spec | the walk of its section 1 is not owed; the other clauses of critic 26 (a second reader or writer, an unknown value) bind |
| A role the page has no heading for | nothing printed |
| `rule_cuts.py` prints another cut | the builder stops, to the Lead |

## 7. The builder's card (one card)

test: none -- rule text has no tests (`TESTING.md` item 1); the standing guards are named below.

- goal: `CLAUDE.md` and the role pages name nothing of this project; the project's lines reach each role through its dispatch.
- given: this file, the texts file, the seams file; landed N5, N8, N9.
- owns: `CLAUDE.md`, `.claude/agents/builder.md`, `.claude/agents/critic.md`, `.claude/agents/designer.md`, `forge/project/ROLES.md` (new), `forge/project/COORDINATOR.md` (one word), `forge/rule-origins.md`, `forge/specs/recon/carry/*.md` (one title), `forge/product-docs.json`, `forge/mechanisms.json` (one path), `forge/project/refs.json` (one reason), `forge/baselines/ties.json`.
- one commit, whole: the script; `python -B forge/tools/ties.py --home --update` (13 rows removed, none added). The message carries the ten lines, the `axes:` block and `tier:`. Parts of it alone would be red in `ties`, `carry`, `refs` or `rule-cuts`.
- alone: no other branch that writes `rule-origins.md` or one of the role files lands before the merge; if one does, merge main and run the script again on main's files.
- DoD, each output in the hand-back, `B` the base:
  - the script: `bytes: ...` at most 50000, then `written: ... pairs, 21 lines moved, ... files`
  - `python -B forge/tools/rule_cuts.py --base B`: exit 0, 0 ids gone, every fragment covered; `unused:` lines are reported, not cured
  - `python -B forge/tools/carry.py check`; `python -B forge/tools/refs.py check --base B`; `python -B forge/tools/words.py check`; `python -B forge/tools/ties.py --home --base B`: green
  - `python -B forge/tools/ci.py --only size,product-docs,project --base B`: green
  - the printed sections: `python -B -c "import sys; sys.path.insert(0, 'forge/tools'); import dispatch; print([(r, sum(len(l.encode()) + 1 for l in dispatch.section('.', 'forge/project/ROLES.md', '## ' + r)[0])) for r in dispatch.ROLES])"`: `scout` 0, the others above 0 and at most 6000
  - in a scratch clone with N7's starter as the page, committed: `python -B forge/tools/size_ratchet.py --base B`: no line on `rules_worker`
  - `python -B -m pytest forge/tests/test_dispatch_paths.py -k "spec_quotes or role" -q -p no:cacheprovider`: green, at least one test selected
- stop: the script stops; another cut; a ledger row over 1,200 characters (each becomes two shorter); a red line in the new page.
- after the landing: the Lead looks once at a real dispatch of a critic: the lines under `role rules:` are whole, with no `[cut:` line.

## 8. Forks

- **F1. The one-road rule.** The principles table moves designer 41 by R1. It says nothing of its twin in the critic's page (14, 16) or of the three lines that apply it (42 to 44). (a) The whole group moves; one line stays in both general pages, "axis 1 of `forge/siblings.md` and the project's page", so Q12 is answered everywhere -- recommended and drafted: one class for one rule, and nothing changes here. Cost: another project gets the axis, not the three legal exits. (b) The group stays with "the product's code"; the Architect then corrects the principles table, and AR-1, AR-2, P31, W-317 and W-321 leave the text.
- **F2. Lines tied only by meaning** (critic 44, 46, 47, 48). (a) R1 -- recommended and drafted: the scanner, its allow file, `remains:` and the AR-n ids exist only for the factory; the general half of 48 stands in critic 26. (b) 48 stays with "the project's invariants": a second general line on Q10 with the words "package spec" and "stage".
- **F3. English for the product** (`CLAUDE.md` 8). (a) Split: release texts, commits and pull requests general, `factory/` on the page -- recommended and drafted: another project's product may be texts in its owner's language. (b) R7, "the product and every release text are English": a false order there.
- **F4. Home of the line on `boundary:`.** The frame's note says `critic.md`. After N8 the CI row `ties` is the project's and runs with `--home`. (a) The project's page -- recommended and drafted: in another project the row does not exist. (b) `critic.md`, "where the project runs it".
- **F5. One word in N9's page.** "command: builder.md" in `forge/project/COORDINATOR.md` would point to a line that left. (a) This node changes it to "ROLES.md" -- recommended and drafted, though that page is N9's by the brief. (b) N9 writes it before it lands: false until this node lands.
- **F6. N7's starter of the page.** Its hint says "a rule for every role belongs in CLAUDE.md", a shipped page, while the seams put it under `Worker duties`. (a) N7 changes the hint to "a rule for every role stands under Worker duties" and writes that heading first -- recommended; not drafted here: N7's card and its test S1 (headings equal `journal.ROLES`) change. (b) Left: a new project edits a general page for its own rule, which I1 allows and an update then meets.
- **F7. `D-0035`.** The seams keep `D-` ids because they ship with their records. This one has four digits, the old forge's numbering, and `words.py` reads no such id. (a) It goes with the pointer beside it -- recommended and drafted. (b) It stays: 8 bytes, a dead id in a shipped page.

Ruled by the Lead, 28.12.2026, until the owner's word: (a) in all seven. F6 is written into N7's draft in the same round (section 4 of it and test S1).
The script with the plan review's fixes: `general files 42818 + project page 7175 = 49993`, `80 pairs, 21 lines moved`.

Plan review t-11317ZSB (`forge/specs/reviews/20261228-forge-standalone-n10a-roles-review.md`), verdict `blocker`, eight findings: all applied by the Lead, 28.12.2026. The texts file is the reviewer's fixed copy, on which every DoD command of section 7 that runs without the real N5, N8 and N9 ended with exit 0 (its scratch commit 94b40c9fa).

## 9. Small choices closed

1. `forge/project/PRINCIPLES.md` and `rule-origins.md` stand without backticks in `CLAUDE.md` (seam 4).
2. The key's file is written once, in the product line; the chat line names the key alone; line 8 says "the project's chat language", as N9 does.
3. "the ids of the old rules it carries" explains `carry:` and `rows:` with no name of a forge.
4. The numbers of the exam in builder 8 stay with "in an exam"; their carrier stands in `rule-origins.md`.
5. Critic 27 says "if any" in place of the Lead's whole phrase, which stands one line above: 30 bytes of the ceiling.
6. Order on the page: that of the role page.

## 10. Reading trail

- Whole: the seams and facts files, N9's two files and its review, the principles table, `CLAUDE.md`, `AGENTS.md`, the role pages (`designer.md` from the launch text, its moved lines compared by Grep), `rule-origins.md`, `rule_cuts.py`, `rule-cuts.json`, `project.json`, frame part 2, `siblings.md`.
- In part: frame part 1 (sections 1, 2, 4), N5 (3.7, 3.8), N7 (starters), N12 (readers, edges), `refs.py` (to `check`), `refs.json`, `words.py` (`mismatch`), `dispatch.py` (`section`), `product-docs.json` (`texts`), three of the five `.codex` profiles.
- By Grep: N10 in all node drafts; N8 on `ROLES.md`, `ties`, `path_scan`; the five ledger rows; quotes of moved lines over pages, tools and tests; `AR-`, `remains:`, `D-0`.
- Not read: the bodies of tests, the other ledger rows, N3 beyond its lines on `critic.md`; `designer.toml` and `scout.toml`.
- `estimate, not verified`: the script (never run), every byte count but 49,979, the ten covers, every expected output.

similar: N10b meets the same ids, the same twin words and, by the corrected seam 6, owes its own `rule-reworded:` lines. `calibration.md` holds the same classes: N11.
friction: 21 free bytes in `rules_worker` decided the words of the pointers; the designer cannot count bytes or run the comparison.
