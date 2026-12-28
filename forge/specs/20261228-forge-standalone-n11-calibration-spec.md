# N11: the calibration page, general and the project's history (L-705ZSB, t-11315ZSB)

designer: this file (first draft, for the Lead's acceptance)
second file: `forge/specs/20261228-forge-standalone-n11-calibration-texts.md` ("texts file"): the script with every pair, the three blocks, the lines the commit owes
Память: калибровка; история калибровки / calibration rows; calibration history -- по теме узла ничего (a miss is no proof; the Lead's search, not repeated)
manifest-skip: a run of any command -- the designer has no shell; every output was read out of the code, every count marked `estimate` has its command

## 1. Scope

`forge/calibration.md` keeps the 38 rows any project reads. Five rows that serve only the product, 40 dropped or not-kept rows, both legends, the class lines of B9 and the Readings go to `forge/project/calibration-history.md`; pointers and the `carry:` line go to `forge/rule-origins.md`. No check is added, dropped or softened, no threshold changes. Lands after N8 and N9; the frame's order is after N10.

variety: none -- the factory's package does not change.
Frame invariants: I3 (texts name keys), I5 (sections 2 and 4). `factory/RULES.md`: none touched.
`project differs:` it writes its own page at its first reading; each key a row names may be `null`, section 6. `free agent:` not applicable: the page binds who reads the calibration. Harness: any.
Checks added or altered: none.

## 2. The class of each row and line

Numbers are main's page today. The script sorts by the first cell, not by number, and stops on a row that has no class.

| Lines | Rows | Class | What happens |
| --- | --- | --- | --- |
| 3, 91 | the two legends | R9 | whole to the history; the page gets a head of its own, and what is general in line 91 (a first catcher, the reading behind it) stands there |
| 7, 13, 15-18, 20-23, 25-29, 31-38, 41-45, 47, 49-55, 58 | 1, 7, 9-12, 14-17, 19-23, 25-32, 35-39, 41, 43-49, 52 | R9 | 37 dropped rows, whole to the history |
| 69, 71, 76 | K7, K9, K14 | R9 | not rows of their own: "covered by check 4", "covered by check 2", "not kept"; whole to the history |
| 78 | K16 | R1 | `carry.py` and the old forge's folder are the project's (as N9's F2); moved whole |
| 80, 81 | K18, K19 | R1 | free requests of the product in measuring runs; moved whole |
| 86 | K23 | R1 | packs of other projects about the product, a tool under `measure/`; moved whole, one wrong number mended (section 9) |
| 88 | K25 | R1 | a story against a request in measuring runs; moved whole |
| 8-12, 14, 40 | 2-6, 8, 34 | R6, R2, R8, R11 | "none yet", the key `calibration_tool`, pointers leave; baseline of row 3 to the project's page |
| 19, 30, 46, 48, 56, 57 | 13, 24, 40, 42, 50, 51 | R8 | "a caught case of the old forge" and its words stay, the journal line leaves |
| 24, 39 | 18, 33 | split R9 | the dropped halves 18(a)-(d), 33(a)-(g) to the history; 18(e) and 33(h) stay under their numbers |
| 59 | B1 | wording | the word's id alone: in a project the record ships in another file |
| 60 | B9 | R11 | the owner's word stays as an event; the list's new page; the table of commands is named by the tool, its spec on the project's page |
| 61, 62 | R1, R2 | R2, R3, R11 | the duty stays, the exam's commands go to the project's page (fork F5) |
| 63-68, 70, 72-75 | K1-K6, K8, K10-K13 | R6, R8, R11, R2 | as rows 2-8 |
| 77, 79, 84 | K15, K17, K21 | R11 | task and list ids leave |
| 82 | PR1 | R3, R2 | "the owner"; the key |
| 83 | K20 | R4 | the label stays; the form of the line is what the tool prints |
| 85 | K22 | R6, R2 | "none yet"; the key `other_vendor_adapter` |
| 87 | K24 | R2, R11 | stays: the detector of a skill that ships; its files, sha and first run leave (fork F2) |
| 89 | K26 | R11 | the spec of the five causes and the baseline to the project's page |
| 93-114, 116 | B9 classes, Readings | project history | whole to the project's page; one class line mended (section 9) |
| 118 | `carry:` | R9 | whole to `rule-origins.md` |

Candidates of the frame: K18, K19, K25 serve only the product; K24 does not. Beyond them K16 and K23 do.
Tied by meaning and left: `ci.yml` in K12 and `gh` in K3 (R5); "counted for windows from 2026-12-28" in B9, the date in the tool.

**Three places keep the scope of a check whole** although a word is added: 33(h) samples the two project pages too, since N9 and N10a moved lines there out of the pages it samples; row 8 counts a detector registered on the project's page; row 34 sends its number to the Readings there.

## 3. The two pages

General: title unchanged (it is the ledgers' home), a head of two paragraphs, the table, one paragraph at its foot that says where `B9 classes` and the Readings are. `session-retro` says the list stands "under the table of forge/calibration.md": the foot answers there, so N10b's text stays true.

Project's page: its own checks, what it adds to eight general rows (commands, baselines), classes, Readings, dropped rows. The live part comes first, so a weekly reader stops at the last heading.

**Who writes the next reading and where:** whoever does the reading (the Architect), by hand, on the project's page in the commit of that reading: a line of its own under Readings, the classes above it. The `calibrated` journal line stays the mark the start hook reads. Nobody else writes that page but a card that adds a product check.

## 4. Pointers, ledgers, lines owed

**`forge/rule-origins.md`:** one new section at its end, `## forge/calibration.md::Calibration carry list`, with the `carry:` line and 33 notes; the head names the page. No path there has backticks.

**Ledger rows that must change: none.** All homes are `forge/calibration.md::Calibration carry list`; the title stands once. FS-48 and FS-204 are found because `rule_cuts.walk` takes that heading of `rule-origins.md` as the place. The other three homes of the facts file stand in note cells, history.

**`rule-reworded:` lines: 26**, section 3 of the texts file. Why no other cut appears (read in `rule_cuts.py`):
- a row moved unchanged is not removed: `forge/project/*.md` is in `files`;
- "none yet in forge 2" loses the digit 2: 17 rows are cuts, one line covers all; rows 2, K2 and R2 keep a 2 of their own;
- "(old check N)" costs nothing where the row's own number is N; themes, dates and task ids do cost a number;
- a baseline or command copied word for word to the project's page is found there whole; `(tool: ...)` clauses are stripped first.

Expected: exit 0, `cuts: 48 fragments, 0 ids gone, 48 covered`, one `unused:` line (L-463WAS: a class line keeps its words), which is not red.

**Ties rows that leave: 5**, all of `forge/calibration.md`: `factory`, `measure`, `qafactory`, `forge-2`, `old-forge`. None enters.

**`refs.py`.** Both pages are in `scan` (the project's since N8), so every card, `L-` and plan key is judged as today. Neither is in `path_scan`. N8's exempt rows: none names this page; the one that quotes it is keyed by an old spec.

## 5. Readers

Grep `calibration` over the rules, skills, roles, `forge/*.json`, `forge/tools`, `forge/hooks`, `forge/board`, `forge/tests`, `measure/tools`, `EXAMS.md`; `K7|K9|K14|K16|K18|K19|K23|K25` over the same (control: it finds `COORDINATOR.md`'s K18).

| Reader | Answer |
| --- | --- |
| `measure/tools/calibration.py`, `retro.py`, `project.py`, `landing.py` | unchanged: they name the page or a row in a comment; none opens it |
| `session_start.py`, `board/serve.py` | unchanged: they read `calibrated` journal lines |
| `forge/project/mechanisms.json` (after N8) | changed, seven places: rows `ci:carry` (K16), `gate:T1`, `gate:T2`, `gate:T3` (K18, K19), `collect_rank.py` (K23, twice), `measure/tools/calibration.py` (the last reading's numbers) name the new page |
| `measure/seeded/forge/architect/{T1,T2,T5}`, `measure/mybooks/seeded/runbook.md` (K25) | unchanged: the head sends on; T2's plant cites row 14, and its key takes "no such detector" as caught |
| the other mechanism rows, general and project | unchanged: the rows they name stay; "searched: ... checks and K rows" is history |
| `COORDINATOR.md` (checks 2-6, 8, 18, K2, K6, K8, K11), `CLAUDE.md` (18(e)), `critic.md`, `designer.md` (K2) | unchanged: the rows stand |
| N9's `forge/project/COORDINATOR.md` (K18, K19), `PAGES.md` (K24) | unchanged: K18, K19 are found through the head of the page |
| skills `boot-diet` 33(h), `other-vendor` 2, K22, `product-docs` K24, `session-handoff` 2, 5, `session-retro` B9 | unchanged; `product-docs` needs no new words |
| `EXAMS.md` | unchanged: R1 still says when an exam is due |
| `rule_cuts`, `carry`, `refs`, `ties`, `words` | sections 4 and 6 |
| `budgets.json`, `product-docs.json` | unchanged: neither names the page |
| `test_carry.py`, `test_rule_cuts.py`, `test_serve.py`, `test_start_tools.py` | unchanged: invented pages |
| ledgers' notes ("rows 22 and 29 drop them"), old specs, reports | history |

Who else writes: `rule-origins.md` N9, N10a, N10b, N12, one landing at a time; `calibration.md` nobody else in this phase but a weekly reading.

## 6. Edges

| Edge | Outcome | Shown by |
| --- | --- | --- |
| Every row and line has a class | section 2; a line no block takes stops the script | script |
| A moved row is whole | taken from main's page itself, once | script |
| A general row alone is understood | "none yet", "a caught case of the old forge", `<calibration_tool>`; the script stops on a left-over name | script, `ties` |
| Citations by row id | section 5; a number missing in the table is the project's, dropped or read elsewhere, says the head | critic |
| Bytes | `calibration.md` 46,725 -> 30,190; the project's page 18,595; the script prints both. No ceiling counts either | `wc -c forge/calibration.md forge/project/calibration-history.md` |
| Words | five ids leave the general page for the project's: W-285, W-578MQX, W-843CWD, W-522PKP, W-793CWD; the rest stay and ship | `words.py check` |
| N12's walk over the project's page | no `P<n>` stands there; "P3->P1" is in PR1, on the general page, which is not walked | the same |
| The project's page absent | a new project: the head says "where it exists", the foot who makes it | text |
| It is empty or cut | git restores it; no tool reads it | -- |
| Busy, or gone between two calls | not applicable: a one-off script in the builder's own tree | -- |
| Main brings a new row, or a row changed its class | the script stops and names it; the Lead gives the class | script |
| Main brings a class line or a changed moved row | taken as main holds it | script |
| Main brings a reading 4 as a line of its own | the script stops and names the line; the Lead adds a `@@line` for it | script |
| A changed pair | the script stops; back to the Lead, the builder words nothing | script |
| N8 or N9 not landed | stop: no project mechanism table, or no `forge/siblings.md` in the head of `rule-origins.md` | script |
| N10a, N10b, N12 before or after | no shared words; a conflict at the end of `rule-origins.md` or in `ties.json`: main's files, the script again | script |
| A second run | the page exists: stop, nothing written | script |

otherwise:

| Choice | A case it does not name |
| --- | --- |
| Class of a row | to the Lead; it stays |
| `calibration_tool: null` | the Architect reads the journal by hand |
| `docs_data: null` | K24 is not read |
| `other_vendor_adapter: null` | K22 is not read |
| `measure_root: null` | the saved sentences stand under the Readings |
| No exam of the roles | R1 and R2 are not read ("where the project has") |
| No baseline | the first reading sets it |
| `rule_cuts.py` prints another cut | the builder stops, to the Lead |

## 7. The builder's card (one card, one builder)

test: none -- rule text has no tests (`TESTING.md` item 1); the standing guards are in the DoD.

- goal: the calibration page names nothing of this project; its own checks, readings and history stand on its page.
- given: this file, the texts file, main with N8, N9, N10a and N10b landed.
- owns: `forge/calibration.md`, `forge/project/calibration-history.md` (new), `forge/rule-origins.md`, `forge/project/mechanisms.json` (seven places), `forge/baselines/ties.json`.
- one commit, whole: the script, then `python -B forge/tools/ties.py --home --update` (5 rows removed, none added). The message carries the 26 lines, the `axes:` block and `tier:`. Parts of it alone would be red in `ties`, `carry` or `rule-cuts`.
- alone: no weekly reading and no other branch that writes `calibration.md` or `rule-origins.md` lands before the merge; if one does, merge main and run the script again on main's files.
- DoD, each output in the hand-back, `B` the base:
  - the script: `bytes: ...`, then `written: ... 38 rows kept, 45 moved, 21 class lines, 4 files`
  - `python -B forge/tools/rule_cuts.py --base B`: exit 0, 0 ids gone, all covered
  - `python -B forge/tools/carry.py check`; `python -B forge/tools/refs.py check --base B`; `python -B forge/tools/words.py check`; `python -B forge/tools/ties.py --home --base B`: green
  - `python -B forge/tools/ci.py --only size,product-docs,project --base B`: green
  - `git diff --stat B`: five files
- stop: the script stops; another cut; a red line in the new page.
- after the landing: `python -B forge/tools/words.py promote --dry-run --cited` (the frame, section 4), by the Lead.

## 8. Forks

Drafted to the recommended side in each.

- **F1. Home of the product's five live checks.** Q1 names the page for dropped rows only. (a) The same page, first heading -- recommended: the weekly reader opens one page beside the general one. Cost: its name says "history". (b) `PAGES.md`, with the other pages' lines: 6,700 bytes (`estimate`) read by nobody who opens that page for another reason, and it is N9's.
- **F2. K24.** (a) General, with this project's files and sha out -- recommended: the skill `product-docs` ships and names K24 as its detector; no word of N10b changes. (b) Moves by R1: the shipped skill then has no detector, and its two places are reworded.
- **F3. Baselines measured here** (rows 3, 18(e), K6, K26). (a) To the project's page, word for word -- recommended: elsewhere they are another project's numbers; no threshold changes. (b) They stay as examples: a new project would compare itself with them.
- **F4. Pointers with no id form** ("old check 4", "theme H20", "old wave.py"). (a) The same as R8 -- recommended: they lead nowhere elsewhere; no added cost but the notes. (b) They stay: `ties.py` does not see them.
- **F5. R1 and R2, the exam of the roles.** (a) General, "where the project has an exam", commands on the project's page -- recommended: re-measuring a reworded role is a duty of the forge. (b) Both move: the forge ships with no row on it.

Ruled by the Lead, 28.12.2026, until the owner's word: (a) in all five.
The script was run by the Lead in a scratch clone of f8dd41aac (N8 stood in, N9 landed): `bytes: forge/calibration.md 46725 -> 29800, forge/project/calibration-history.md 18584`, `written: 90 pairs, 38 rows kept, 45 moved, 21 class lines, 4 files`; no check was run after it.

Plan review t-11320ZSB (`forge/specs/reviews/20261228-forge-standalone-n11-calibration-review.md`), verdict `blocker`, seven findings: all applied by the Lead, 28.12.2026; the texts file is the reviewer's fixed copy, on which every command of section 7 ended with exit 0. The builder may start from the reviewer's scratch commit a35183ff0 once N8 and N9 have landed.

## 9. Small choices closed

1. K23 said "a last reading with no K22 line": the row was K22 when written (`reviews/t-11125ALQ-collect-rank.md`), and its mechanism row already says K23. Mended in the move, with its own line. The class line on marker lines said "this file"; it names the page now.
2. The title "Calibration carry list" stays: 16 ledger rows name it.
3. K7 and K9 go with the dropped rows: their checks live in rows 4 and 2.
4. The first cell keeps every number: tools, roles and skills cite rows by it.
5. `<calibration_tool>` stands in the commands, as N10b writes it.
6. The rows of the six acceptance questions keep "the old forge" (N9, choice 4).

## 10. Reading trail

- Whole: the page, the facts and seams files, N9's two files, N10a's and N10b's drafts, both frame parts, N8's draft, `project.json`, `rule_cuts.py`, `rule-cuts.json`, `calibration.py`.
- In part: `rule-origins.md` (head; the rest from the facts), N9's review (findings 1, 2), `session-retro` (Weekly reduction), `retro.py` (docstring), `ties.py::pattern_of`.
- By Grep: "N11" in all node drafts; `mechanisms.json` (ids and every mention), `refs.json`, `refs.py`, `carry.py` (functions), `words.py` (the walk), N12, the ledger homes, readers.
- Checked by Grep after writing: the old text of every pair stands in `calibration.md` once; 45 rows of the moved classes, 20 "none yet in forge 2", 13 names of the tool; no CR.
- Not read: `siblings.md`, the ledger rows whole, N10a's texts beyond its lines on `rule-origins.md`.
- `estimate, not verified`: the script (never run), bytes after, the 24 covers, every expected output.

similar: a row number that went stale after a renumbering (K23) can stand in other rows: no check compares a row's own id with the id its text names. A baseline measured here inside a general rule is a class R1 to R11 do not name (F3).
friction: the page's long rows and N9's texts cost about half of the budget; a digest of the 45 moved rows was not needed, since the script takes them by id.
