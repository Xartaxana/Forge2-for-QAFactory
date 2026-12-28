# N10b: the seven skills, general and the project's own (L-705ZSB, t-11310ZSB)

designer: this file (first draft, for the Lead's acceptance)
second file: `forge/specs/20261228-forge-standalone-n10b-skills-texts.md` ("texts file"): the script with every pair, both added blocks whole, the lines the commit owes
Память: роли; скиллы; правила исполнителей проекта / roles split; project role rules; ROLES.md -- по теме узла ничего (a miss is no proof; the Lead's search, not repeated)
manifest-skip: a run of any command -- the designer has no shell; every output below was read out of the code (`estimate, not verified`)

## 0. Contradictions of the brief, read these first

1. **`rule_cuts.py` does walk the skills.** The brief and seam 6 say it does not. `forge/rule-cuts.json::files` holds `.claude/skills/*/SKILL.md`, and `carry.py` takes the same set. So the commit owes `rule-reworded:` lines: fourteen, section 3 of the texts file. Without them the CI job `rule-cuts` is red. Seam 6 should be corrected for N10a's reader.
2. **"A line of a skill stays under 200 bytes" does not hold today:** 40 lines are over 200 characters (Grep `^.{201,}$`: boot-diet 11, evidence 1, idea-goal 3, other-vendor 1, product-docs 1, session-handoff 14, session-retro 9). Rewrapping them is not asked. Read here as: no skill gets more such lines; the script counts them and stops.

## 1. Scope

The seven pages `.claude/skills/*/SKILL.md` stop naming this project. Five lines go to `forge/project/PAGES.md`, pointers and all 17 `carry:` lines to `forge/rule-origins.md`. No rule is added, dropped or softened. Lands after N9 (which needs N8) and N10a, by seam 1; its texts also rest on N3 and N5, and the script stops without them.

variety: none -- the factory's package does not change.
Frame invariants: I3 (texts name keys), I5 (sections 2 and 4). `factory/RULES.md`: none touched.
`project differs:` it writes its own page or none; each key a skill names may be `null`, and section 6 says what is read then. `free agent:` not applicable: the pages bind agents of the forge, on any harness, with no hook needed.
Checks added or altered: none.

## 2. The class of each line

Numbers are those of the facts file, checked against the pages as they stand today. A line in *italics* is not in the facts file: tied by meaning, found by reading.

| Skill, lines | Class | What happens |
| --- | --- | --- |
| boot-diet 17, 40, 58 | R11 | card ids B11, B13 leave |
| boot-diet 19, 31, 41, 50, 59 | R9 | `carry:` lines move whole |
| *boot-diet 8, 18, 27, 29, 40* | N8's wish | the project's two counted pages; "or its twin in forge/project/" where a table is split |
| *evidence 8, 10* | R11 | the pull request's number and the report's path leave; the sentence on the record stays true |
| *evidence 63 to 65* | R4 | the lead-in now says the Russian question in English too; the question stays letter for letter |
| evidence 9, 34 | left | `W-` ids ship with their records |
| evidence 127, 131 | R3 | "the owner's" |
| idea-goal 8, 46, 104, 105, 180 | R4 | "the project's chat language", the key named once with its file |
| idea-goal 9, 30, 63, 64, 79, 80, 98 | R3 | "the owner" |
| idea-goal *28*, 29, 32 | R7, R3, N12's wish | "other products"; the key `product_rules`; both principle files |
| *idea-goal 29, 84* | fork F3 | "the frame" is a spec this project has: "where the project has a frame spec" |
| *idea-goal 14, 76* | R8 | "CLAUDE.md hygiene pt. 6" points at a numbering that is gone; now the heading Worker duties; 14 named the wrong page for the dispatch form |
| idea-goal 11, 114, 171 | left | a `D-` id; the label `Память:` is the literal the tool prints (F6) |
| other-vendor 3 | left | a `W-` id only |
| other-vendor 8, 52, 53, 54 | R3 | "the owner"; the exam becomes "the project's exam of its roles, where it has one" |
| *other-vendor 54* | R7 | "the last release's diff" is this project's: "one release's diff" |
| other-vendor 9, *49* | R2, R11 | the README of the measurement goes to the project's page; the numbers stay |
| other-vendor 11, 102, 103 | R11 | `L-` and `t-` ids leave, the events stay |
| other-vendor 55 | left | a `W-` id |
| other-vendor 69, *70* | R2 | the key `other_vendor_adapter`; "the exam home" is explained once |
| *other-vendor 74 to 76* | R1 | which program and which home: moved, the duty stays |
| other-vendor, new line under "When it is not run" | N3's wish | a project with no adapter (fork F1) |
| other-vendor 101 | left | K22 is a row of a page that ships |
| product-docs 8, *9, 10* | R1 | the plan and the Lessons are this project's files: moved whole; the skill sends there "before procedure A" |
| *product-docs 12* | R2 | the key `docs_data` in place of the file |
| *product-docs 15, 16* | R1 | the spec of the data file's keys moves (fork F2); one sentence says who fills `docs_data` |
| product-docs 34, 58 | R3 | "the owner" |
| product-docs 47 | R2 | the runs folder of `measure_root`; with none, the map of step 3 |
| *product-docs 106, 161* | R11 | "success number 4 of the plan" and a retro id leave |
| product-docs 124, 182 | left | K24; if N11 moves that row, N11 rewords these two places |
| session-handoff 13 | R6, split | "this repository", N9's word; the half about the measured project moves (it exists only for the product) |
| session-handoff 16, 22, 28, 33, 51, 58, 65 | R9 | `carry:` lines move whole |
| session-handoff 32 | R2 | the key `calibration_tool`; none: by hand |
| *session-handoff 37* | N8's wish | the twin of `forge/carriers.json` |
| session-handoff 42 | R11 | B13 leaves |
| session-handoff 46 | R8 | the old runbook's pointer leaves |
| session-handoff 50 | R3 | "the owner" |
| session-retro 3, 8, 53 | R7 | "the forge or the product"; 3 is the description the host reads |
| session-retro 25, 29 | R11, principles table | `L-106` and `P18` leave; "no money figures" stays |
| session-retro 30 | R4 | "the project's `chat_language` or English": at home the same two languages |
| session-retro 31, 38, 44, 49, 57 | R9 | `carry:` lines move whole |
| session-retro 54, 61 | left | B9 is a row of a page that ships |
| session-retro 56 | R3 | "the owner" |

Read and left: evidence 95 (a public talk), idea-goal 49 (a public catalogue), other-vendor 93 ("signed in on the owner's computer only", R5), session-handoff 47 to 50 (host ties, R5), `forge/specs/<date>-...` paths (forms, not files). All file names of tools the skills call are general tools of the frame.

Old and new words of every changed line stand side by side in `PAIRS`.

## 3. The project's page

Three headings in seam form, `## <skill>, <its heading>`: other-vendor (How one use goes), product-docs (A), session-handoff (1). Each skill sends there with "forge/project/PAGES.md, where it exists", at the place the line left.

## 4. Pointers, ledgers, lines owed

**`forge/rule-origins.md`.** 25 sections at its end, in N9's form, and the skills in its head. `carry:` ids and `(case: ...)` notes stand under the heading of their rule. File paths in the notes have no backticks: this page is in `path_scan`.

**Ledger rows that must change: none.** No heading of a skill changes. The 33 rows `FS-` that these lines name (Grep: 33 rows, all in `forge-skills.1.md`) are found because `rule_cuts.walk` takes a heading `<file>::<heading>` of this page as the place.

**`rule-reworded:` lines: 15.** Why no other cut appears (read in `rule_cuts.py`):
- moved sentences are in the head set: `forge/project/*.md` is in `files`;
- `(case: ...)` and `tool:` spans are stripped, line by line. The second line of a case that spans two is not: hence the line on "a run reproduced it";
- all else keeps its numbers and, by my reading, over 0.6 of its weight.

Measured by the plan review: exit 0, `0 ids gone`, every fragment covered. On N9 alone 12 fragments and three `unused:` lines ("measured now, not remembered", "One session through the exam's adapter", "started detached"); on N10a's draft 13 and two, since N10a takes away the sentence of `builder.md` that "started detached" was paired with. All 15 lines stay.

**Ties rows that leave: 9**, all rows of `.claude/skills/` in `forge/baselines/ties.json`: boot-diet `old-forge`; idea-goal `factory`; other-vendor `measure`; product-docs `measure`; session-handoff `measure`, `forge-2`, `old-forge`; session-retro `factory`, `old-forge`. None enters.

**What guards a skill's text**

| Guard | Sees | Does not see |
| --- | --- | --- |
| `rule_cuts.py` | a cut sentence, a lost carry id | a changed meaning with the same words |
| `carry.py check` | a heading a ledger names | -- |
| `ties.py --home` | a name of the project | "she", retro ids, dead paths: the critic |
| `refs.py check`, `scan` | card, `L-` and `plan` keys, line references | dead paths: skills are not in `path_scan` |
| `words.py check` | only counts the project's records that general files cite | a superseded or missing `W-` id, a `P<n>` in a skill |

## 5. Readers

Grep of the seven names over `forge/*.md`, `forge/*.json`, `forge/tools`, `forge/hooks`, `forge/tests`, `.claude`, `.codex`, `CLAUDE.md`, `AGENTS.md` (positive control: the known `dispatch.py::EVIDENCE`).

| Reader | Answer |
| --- | --- |
| The host (each skill's `name` and `description`) | only session-retro's description changes, by one word |
| `dispatch.py::retry_rule`, `test_dispatch_paths.py` (read "After a second failure of the same kind" of evidence) | unchanged: that section is not touched |
| `retro.py`, `test_start_tools.py` (count openings of the evidence page by its path) | unchanged |
| `COORDINATOR.md` (idea-goal, other-vendor, session-handoff step 7, boot-diet), `CLAUDE.md` (evidence), `rule-origins.md` | unchanged: paths, steps and headings stand |
| `calibration.md` (33(h), K17, K22, K24, two class lines), `mechanisms.json` (rows of product-docs, archive, memory) | unchanged: they name the pages |
| `other_vendor.py`, `test_other_vendor.py`, `test_rule_cuts.py`, `test_words.py`, `test_carry.py` | unchanged: a name in a string, or invented pages |
| `product-docs.json::texts` | unchanged: N9 has added `PAGES.md` |
| README.md (names the evidence page), `forge/refs.json` (scan row of the skills) | unchanged: path and glob stand |
| `rule_cuts`, `carry`, `refs`, `ties`, `words` as walkers | section 4 |
| `owner-words.yaml`, `forge/specs/recon/carry` | unchanged: history; the headings stand |
| `forge/project/PAGES.md`: `refs.py` (scan, N8), `ties.py`, `rule_cuts.py`, `words.py` | no `W-`, `P<n>` or `L-` id stands in the added block; no byte ceiling counts it |

Who else writes these files: `PAGES.md` only N9; `rule-origins.md` N9, N10a, N11, N12, one landing at a time; the skills nobody else in this phase.

**Owed by other drafts, each answered**

| Draft | Asked | Answer |
| --- | --- | --- |
| N3 | other-vendor says what a project without an adapter does | the new line; F1 |
| N5 | texts on `docs_data`, `memory.py`, `calibration_tool` | product-docs 12 to 16; idea-goal names `--ru` beside the chat language; session-handoff 32 |
| N8 | which half takes a new row, in boot-diet and session-handoff | the twins are named; the rule itself (a row about a project file goes to `forge/project/`) stands in N9's text and is not repeated |
| N8 | `ROLES.md` and the ceiling `rules_worker` | N10a's: no skill is counted |
| N9 | session-handoff quotes a sentence that moved | the quote moved to `PAGES.md` and names `forge/project/COORDINATOR.md` |
| N12 | idea-goal row 3: both principle files | done, with the literal `forge/project/PRINCIPLES.md` its builder greps for |
| Principles table | session-retro loses P18 | done |
| Frame part 2 | a line on `boundary:` in `critic.md` | N10a's |

## 6. Edges

| Edge | Outcome | Shown by |
| --- | --- | --- |
| Every listed line has a class; unlisted ones named | section 2 | the facts table against it |
| A moved line is whole, under a heading the reader finds | `carry:` lines: the script compares. The five sentences: by eye, and `rule_cuts.py` is red on a lost one | script; critic |
| A changed line keeps its duty | `PAIRS` | critic |
| Citations in moved or reworded lines | every `W-` and `D-` id stays where it was; `P18` goes to `rule-origins.md`, where it resolves in either principle file (N12) | `words.py check` |
| `path_scan` and `scan` over the pages | no backticked path in the notes but `forge/tools/other_vendor.py`, which exists; ids are those cited today | `refs.py check --base B` |
| A new project reads a skill alone | six keys named, all in `project.json`: `chat_language`, `product_rules`, `other_vendor_adapter`, `docs_data`, `measure_root`, `calibration_tool` (read) | Grep of the six |
| Main brings a new line into a skill | a changed pair or `carry:` line: the script stops, nothing written; the builder returns it to the Lead and words nothing. A new tied line: `ties` is red after the merge | script; CI row `ties` |
| `PAGES.md` absent; empty or cut (no line end); blocks already there | stop, nothing written | script |
| Busy, or gone between two calls | not applicable: a one-off script in the builder's own worktree, one process | -- |
| N10a or N12 before or after | no text in common but the head of `rule-origins.md`; if they changed the words the pair looks for, the script stops | script |
| A line over 200 bytes | none added | script |
| Byte ceilings | none counts a skill; none rises | `forge/budgets.json` |

**Bytes** (the plan review's build): the skills 65,411 to 66,130; `PAGES.md` +1,115; `rule-origins.md` +3,023. The script prints the skills per file and in all.

otherwise:

| Choice | A case it does not name |
| --- | --- |
| Class of a line | to the Lead; the line stays |
| `chat_language` other than `ru` | the document's section names are translated, the label `Память:` stays; `en`: `--ru none`, as N5's tool prints |
| `product_rules: null` | the product has no rule file: nothing to read or name |
| `other_vendor_adapter: null` | the new line, F1 |
| `docs_data: null` | the tool judges nothing until the path is written there |
| `measure_root: null` | the score stands in the map of step 3 |
| `calibration_tool: null` | by hand |
| No `PAGES.md` | nothing to read: "where it exists" |
| `rule_cuts.py` prints another cut | the builder stops, to the Lead |

## 7. The builder's card (one card, one builder)

test: none -- rule text has no tests (`TESTING.md` item 1); the standing guards are in section 4.

- goal: the seven skills name nothing of this project; its lines stand on its own page.
- given: this file, the texts file, main with N9 and N10a landed.
- owns: `.claude/skills/{boot-diet,evidence,idea-goal,other-vendor,product-docs,session-handoff,session-retro}/SKILL.md`, `forge/project/PAGES.md`, `forge/rule-origins.md`, `forge/baselines/ties.json`.
- one commit, whole: the script, then `python -B forge/tools/ties.py --home --update` (9 rows removed, none added). The message carries the 15 lines, the `axes:` block and `tier:`.
- alone: no other branch that writes `rule-origins.md`, `PAGES.md` or a skill lands before the merge; if one does, merge main and run the script again on main's files.
- DoD, each output in the hand-back, `B` the base:
  - the script: seven byte lines, `skills: bytes 65411 -> 66130`, `written: 66 pairs, 17 carry lines moved, 9 files`
  - `python -B forge/tools/rule_cuts.py --base B`: as section 4 says
  - `python -B forge/tools/carry.py check`; `python -B forge/tools/refs.py check --base B`; `python -B forge/tools/words.py check`; `python -B forge/tools/ties.py --home --base B`: exit 0
  - `python -B forge/tools/ci.py --only size,product-docs,project --base B`: green
  - `python -B -m pytest forge/tests/test_dispatch_paths.py -k retry -q -p no:cacheprovider`: green, at least one test selected
  - `git diff --stat B`: ten files
- stop: the script stops; another cut; a red line in an added block.

## 8. Forks

Drafted to the recommended side in each.

- **F1. A step owed in a project with no adapter.** (a) The skip line with that reason -- recommended: nobody there can run the session, and "a step not run leaves the line, whatever the reason" already covers it. (b) A work-list record, as for a Lead whose machine lacks the harness: a release would then wait for a review nobody can make.
- **F2. The shape of the product's data file.** Its keys are described only in a spec of this repository, which does not ship. The skill's B.1 names the keys to create, not their form; the tool names a missing or malformed key. The skill sends to that docstring. (a) The pointer moves to the project's page now, and a node before the first release puts the keys into the docstring of `product_docs.py` -- recommended: no code in N10; the Lead opens that row, since no node of the frame holds it. (b) A table of the keys in the skill now: new text of some 1,500 bytes in a node that adds none.
- **F3. "The frame" in idea-goal (lines 29, 84).** It is the frame spec of this project's design. (a) The duty stays, "where the project has a frame spec" -- recommended. N10a meets the same word in `designer.md` (line 14) and `critic.md` (26, 27) and should take the same words. (b) Move by R1: the plan of any new project would lose its axis walk even where it has axes.

Ruled by the Lead, 28.12.2026, until the owner's word: (a) in all three. 2: the keys go into the docstring of `product_docs.py` with node N5, which owns that file and is not built yet; no new record. 3: N10a has the same words (seam 7).
The script was run by the Lead in a scratch clone of the N9 critic's commit f8dd41aac: `skills: bytes 65411 -> 65979`, `written: 65 pairs, 17 carry lines moved, 9 files`; no check was run after it.

Plan review t-11314ZSB (`forge/specs/reviews/20261228-forge-standalone-n10b-skills-review.md`), verdict `blocker`, seven findings: all applied by the Lead, 28.12.2026; the texts file is the reviewer's fixed copy, on which every command of section 7 ended with exit 0. The scratch commit 7b11c5ffd holds the result; its parent stands in for N5 and is never landed.

## 9. Small choices closed

1. The Russian spike question stays and its meaning stands beside it in English. Replacing it needs `rule-reworded:` lines with Cyrillic in a commit message.
2. The sentence that `docs_data` must be filled is no new duty: N5's tool judges nothing while the key is `null`, so procedure B would silently do nothing without it.
3. The Lessons of the first documentation pass go to the project's page: they tell of this product. The skill still sends there before procedure A.
4. The template's `Память: <запрос ru> / <запрос en>` stays: F6 of the frame.
5. `forge/specs/` keeps its backticks in idea-goal: skills are not in `path_scan`, and the folder is one every project gets.

## 10. Reading trail

- Whole: the seams, the facts file, the seven skills, N9's two files and its review, the frame's first part, `project.json`, `rule_cuts.py`, `rule-cuts.json`.
- In part: frame part 2 (3.4, 3.5, 5, 6, 8, notes), `refs.py` (scan and paths), `refs.json` (end), `words.py` (rule files, scope, `general_cites`), `dispatch.py` (`section`, `retry_rule`), `test_dispatch_paths.py` (retry), `rule-origins.md` (head, role sections), N8 (2 to 5), N12 (section 4), N3 (6.2), docstrings of `other_vendor.py` and `product_docs.py`.
- By Grep: "N10" and "skill" in all node drafts; keys in N1, N3, N5, N7; `carry.py` (homes); readers (section 5); the 33 ledger rows; the principles table (its lines on N10).
- Not read: `calibration.md` and `mechanisms.json` beyond their hits; N10a's draft, absent at the time.
- Checked by Grep after writing: 55 one-line and 9 multi-line old texts of the skills stand once each; the 65th, in the head of `rule-origins.md`, was read. The pages have no CR.
- `estimate, not verified`: the script (never run), bytes after, the 14 covers, every expected output.

similar: "the frame" and the axis walk stand in `designer.md` and `critic.md` too (F3); a superseded `W-` id or a `P<n>` in a skill is seen by no check, before and after this node.
friction: the brief and seam 6 held a false premise (`rule_cuts.py` and skills), found only by opening `forge/rule-cuts.json`; one Grep of `files` in the facts would have shown it.
