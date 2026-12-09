# t-9211: project-varying things fixed by the design -- frame and cards C0-C3

Scout's final message, verbatim (copied by script from the worker's transcript), 02.12.2026.
Acceptor's note (not the scout's text): see the acceptance line of t-9211 in the session journal

---

SUMMARY (t-9211, scout, read-only; all four files read whole, in order)
The design fixes four kinds of project-varying thing.
1) Output shape. These are fixed: the person documents and their sections (C3-5, 2d), the bug draft fields (G5.3), the trace outcomes, the budgets in lines and bytes, and the delivery target `md` and its folder (C3-7).
2) Process. These are fixed: the stage list and its order (C3-2 routes), the stops and approvals per stage, the gate set with refuse/debt behaviour, and the pyramid levels list (C3-1 `levels`).
3) Closed lists with no project door. These are fixed: red causes, reasons, expectation kinds, question forms, record enums and the knowledge key list (C3-6). The key list has no key for tracker, case manager, branch/MR, login, naming, evidence or report folder, or test case id format.
4) Mixed fixed items. Under `<work_root>` the record, docs, evidence and runs have fixed names. The default `.light-factory` has `asked_when: never`. Test code lands only under `repositories` roots. `add` refuses an absolute path.
Several reading and outward items do have a door: commands are found by the performer, unknown targets and routes fall back to agent-led, and roots are asked once. These are listed after the table.
Debts are mostly class (b) or (a): a gate debt, always with a `passes` door, and the person's word passes any gate.
Not covered: part 3b (C4-1..C4-8 bodies) was not given. C4 content appears only where parts 1 and 3 mention it.

TABLE (card / field | quote | class | on difference | key or door)
Frame = part 1.
- Frame 1 layout | "In a project the factory writes under `<work_root>/` (2a, 2f, 2g) and test code under the roots of key `repositories` (2e)." | O | (d) roots from the key | `repositories` (root, product/tests)
- Frame 2a record path | "`<work_root>/stories/<id>/record.yaml`, beside `docs/`, `evidence/`, `runs/`" | I (the evidence folder is O/I) | (c) the factory's evidence sits beside the project's own | `work_root` (asked_when never)
- Frame 8 / C3-6 `work_root` | "`work_root` default `.light-factory`, out of X3" | I | (e) | `work_root` key; table cell asked_when = never
- Frame 2a header `mode` | "set at init by the launcher" (enum live, comparison, night) | I | (e) closed enum | none
- Frame 2a check `mode` and `level` | "`requirement`, `level`, `mode`" (mode is auto, manual, person or none) | P | (e) | `levels` list in record-schema, no project row
- Frame 2a row ids | "`id` (`<PREFIX>-<n>`)"; obligations `<CHK-n>.<k>` | O | (d) for supplied cases (see C3-2) | none for the factory's own ids
- Frame 2a / F10 format | "(a) Python 3 + pure-Python PyYAML"; axis 8: "offer installation once and keep an agent-led path" | I | (d) agent-led fallback, F31(a) recommends refusal | install Python 3
- Frame 2a stages and states | "same set refused `refusal_relaunch_max` (2) times -> conductor" | I | (b) | data row
- Frame 2a closed row enums | "`failed`" (probes: failed, survived, impossible); shortfall open or closed | I | (e) | none
- Frame 2b route | "only `story` now" | P | (d) "A request outside a configured route uses the needed craft, available inputs and permitted tools." | agent-led door
- Frame 2c ORDER | "Invariant: the person never sees a document the critic has not seen." | P | (a)/(b): a failure there is a fix round, "never a silent rewrite" | none
- Frame 2c reasons | "A named row closes the debt; `other` is never refused" | P | (d) `other` is provisional and routed up | `reasons.yaml`, `other`
- Frame 2c debts | "all debts at once, each with its door" | P | (a)/(b) | always a `passes` row
- Frame 2d documents | "Documents, closed: `understanding`, `test_plan`, `manual_pass_report`, `test_report`, `retro` (F3)" | O | (e) | none
- Frame 2d templates | "`template` (`factory/templates/<id>.md`)" | O | (e) English fallback (see C3-5) | `language`
- Frame 2d budgets | "`budgets` (40 lines; 15 plan rows then "and N more"; 6144 bytes; brief 2 KB, 5 items)" | O | (b) D1 debt, built whole, door `revise` | none
- Frame 2d forms | "Question forms, not documents: `critical`, `approve`, `bug_or_not`, `conductor`" | P | (e) | none
- Frame 2e outward | "OUTWARD = a write outside the roots of key `repositories`" and "plus any publication (tracker, case manager, MR, push)" | P/O | (a) X5 refuses without a person's row; (d) unknown root is asked once | `repositories`; permission row
- Frame 2e `mode` comparison or night | "write refused, named in the report, other work goes on" | P | (a) | none (launch-time roots only)
- Frame 2e hook points | "`outward_write` (closed, floor X5)" and `secrets` (closed) | P | (b) the floor runs at stage exit | `hook-points.yaml`
- Frame 2f journal | "`<work_root>/stories/<id>/runs/journal.jsonl`" | I | (e) | `work_root`
- Frame 2g knowledge | "Keys (C3-6): `work_root`, commands, `linter`, `repositories`, surface kind, stand" | R | (d) unknown key refused with a door (see C3-6) | `knowledge-keys.yaml` row
- Frame 3 X3 | "each project file the group's agent made/changed (VCS-ignored out)" | R | (b) "no VCS: `unknowns` row" | `repositories`
- Frame 3 X5 | "nothing outward (2e) without a person's permission row" | P | (a) refuse | permission row
- Frame 3 G4.2 | "applicable run or tool evidence for the case, build and conditions, or reason (C4-4)" | P/R | (b) debt | reason, `passes`
- Frame 3 G4.4 | "linter passes on the stage's test files, if key `linter`" | R | (d) `n/a` row | `linter`
- Frame 3 G5.1 | "each red: cause from `red-causes.yaml`, evidence, actor" | P | (b) | none
- Frame 3 G5.3 | "bug draft: steps, expectation + source, fact, evidence, repro" | O | (b) debt | reason, `passes`
- Frame 3 G6.1 / G6.P | "report built by `docs_build.py` after the last fix round"; "before MR and any outward write" | O/P | (b)/(a) | `passes`
- Frame 3 G3.C | "pyramid; not one-to-one (advice: link ratio)" | P | (b) finding | none
- Frame 3 D3 | "stop message cites only document/form ids (`ask.py` field)" | P | (a) refuse | none
- Frame 1 P24 | "hand over the affected existing regression with its commands and stand requirements" | P | (e) | none
- Frame 1 axis 6 | "delivery targets by result kind (C3-7, bundled `md` first)" | O | (d) "keep the preview and use any authorized project tool" | `accept_target`
- C0-1..C0-5, C1-1..C1-7, C2-6..C2-8 | nothing fixed that varies | - | - | - (forge-side or measuring, no customer project; see the lines below)
- C1-5 secret table | "No second pattern list anywhere." (the factory `secrets` hook point reads it) | R | (a) table absent: both hooks fail closed | rows of `secret-patterns.yaml`
- C2-1 page form | "page `factory/craft/<id>.md`, English: `## Outcome`" | I | (d) "a language, runner or tracker only as an example, never a branch" | `## Examples`
- C2-1 `manifesto_goal` | "Keep the manifesto's one-line testing goal in the craft index as `manifesto_goal`, shared by every C3-2 launch." | I/P | (e) | none
- C2-2 requirements/questions/report pages | "a rule naming a tracker or route -> example row or performer judgment" | I | (d) | example row
- C2-3 levels | "`levels.md` holds no level list of its own" (cites the schema list) | P | (e) | none
- C2-4 stand page | "stage 2 product, smoke, stands and test data" | P | (e) | none
- C2-4 runner | "a runner named -> example only" | I | (d) | none
- C2-5 red analysis / bug | "the cause list stays in `red-causes.yaml`" | P | (e) | none
- C3-1 `levels` | "`levels: [unit, api, integration, e2e_ui, manual, exploratory]` (the one level list" | P | (e) | none
- C3-1 `add` | "dangling reference, absolute path, mode-barred row" (refused) | R/I | (a) | `repositories` root (check allows a root)
- C3-1 `check` | "paths relative (AR-4) and under the story folder or a `repositories` root" | R | (a) exit 1 | `repositories`
- C3-1 batch size | "batch over 500 rows -> refused naming the count" | I | (a) | none
- C3-1 mode | "`refused: <section> rows are not written in mode <mode>; door: stop named in the report; the gate stays`" | P | (a) | none
- C3-2 routes | "`routes.yaml`: `story: [sources, product, plan, tests, reds, report]`" | P | (d) unknown route: "hands the agent the request, available sources, relevant craft and usable tools" | none
- C3-2 stage table | "understanding + `approve`"; "test_plan + `approve`"; "`bug_or_not`"; "test_report + `approve`" (stops) | P | (a) stage refused or held | `who_answers`
- C3-2 stages | "`parallel_max` 2 for `tests`" | P | (e) | none
- C3-2 `context.py` | "`<story>/runs/context-<stage>-<group>-<n>.md`" (over the window: exit 3 "over window") | I | (a) conductor, never cut | `context_window_bytes` profile
- C3-2 supplied inputs | "keep the original case ID and source" | R | (d) | supplied inputs
- C3-3 predicates | "predicates (closed list): `row_or_empty`, `exit_answers`, `world_unreferenced`" | P | (a) unknown predicate: CI red | none
- C3-3 red causes | "`product_bug`, `test_error`, `case_or_expectation_error`, `expectation_stricter_than_requirement`, `environment`, `wrong_version`, `flaky`, `no_defect`" | P | (e) | none
- C3-3 reasons | "the seven rows of frame 2c plus `executed by agent, no evidence`" | P | (d) `other` | `other`
- C3-3 exit output | "One output (AR-18), YAML on stdout" | I | (e) | none
- C3-4 `world.py` | "minus VCS-ignored files (`check-ignore` of the root's VCS), minus `work_root`" | R | (b) "`unknown: no VCS`" | `repositories`
- C3-4 grouping | "over 50 unreferenced files under one directory with none referenced -> one entry per that directory with the count" | R/I | (c) | none
- C3-5 templates | "`docs_build.py --story --doc <id> | --form bug_or_not` writes `<story>/docs/<id>.md`" (fixed sections per doc) | O | (e) | `doc_language` only
- C3-5 manual_pass_report | "screenshots inline (relative paths, before/after)" | O | (e) | none
- C3-5 trace outcomes | "`passed, bug, waiting, blocked, not_run, unreachable, deferred, not_planned`" | O | (e) | none
- C3-5 bug form | "what broke, expectation + source, fact, evidence path, repro, origin" | O | (e) | none
- C3-5 budgets | "author text over 6144 bytes or brief over 2048 bytes / 5 items -> built whole, D1 debt" | O | (b) | `revise`
- C3-5 language | "English template, line "template in English: no <lang> template"" | O | (d) | `doc_language`; `templates/<lang>/`
- C3-5 export | "Export templates `export-cases.md`, `export-bugs.md` for C4-8." | O | (e) | none
- C3-6 keys | cells: `work_root` / `linter` / `surface_kind` / `who_answers` / `doc_language` / `marathon_minutes`, asked_when "never" | R/I | (e) | `knowledge.py set` with a source
- C3-6 `repositories` | default "project root, product" | R | (d) asked once; comparison and night refuse | `repositories`
- C3-6 `accept_target` | default `md`, absent means "`md` + preview" | O | (d) | `accept_target`
- C3-6 closed list | "unknown key -> refused naming the keys file, door "add a key row (factory finding)"" | P | (d) factory change | a new key row
- C3-6 absent keys | no key for tracker, case manager, branch/MR, CI, login, naming, evidence folder, report folder or test case id format | R | (e) | none
- C3-7 `md` target | "`where: <work_root>/stories/<id>/delivery/md/`"; `writes: [cases, bugs, report]` | O | (d) "an unbundled target can be reached by the project's authorized tool ... with a local `md` preview" | `delivery-targets.yaml`, `accept_target`
- C3-8 kinds | "`explicit_requirement`, `keep_as_before`, `confirmed_precedent`, `person_word`, `common_logic`" | R | (e) `none` is the fallback | a row in `expectation-sources.yaml` (factory change)
- C3-2 / small choices | "`test_timeout_s` 1800, run summary 20 lines" | P/I | (e) | data row, no project override named
- C4-1..C4-8 | bodies not in my files (part 3b) | - | - | -

PLACES THAT DO IT THE OTHER WAY
- C3-6 commands: "performer finds, records `found:<how>`".
- C3-6 stand: absent means "no environment" with attempt.
- Frame axis 3: "raw output kept, summary `unknown`".
- Frame 2e: "An unknown root is asked once at first need and stored".
- C3-7 edges: the project's authorized tool, with an `md` preview kept.
- C3-2 edges: an unknown route gets the request, the sources and the usable tools.
- C3-2: supplied cases keep "the original case ID and source".
- C3-5: language falls back to the English template.
- Frame axis 5: unknown source route, "attempt recorded".
- Frame 2c: `other` is never refused.

TRAIL
Read whole: the four files you listed (the frame plus parts 2, 2b and 3), all read in full with Read.
No searches run, so no negative claims rest on a search.
Not read: part 3b, the bodies of C4-1..C4-8, which were not given. The `amends:` cards A and B, which were out of scope. The data files the cards describe, because they do not exist yet.
Rows classed "forge-side": the C0 and C1 cards and C2-6..C2-8. Their fixed paths are forge-internal or measuring-only and no customer project sees them.
The pointers for C1-5 `protected-roots.json` and the C1-2 names list were read but not tabulated.
