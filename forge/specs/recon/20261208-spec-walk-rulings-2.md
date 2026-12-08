# Spec walk phase 5, reconciliation 2: t-9212 fixed things (C4, A1-A23, A36) against the applied text at d860a4a

Task t-9663, builder, 08.12.2026. Inventory: `forge/specs/recon/20261202-t-9212-fixed-things-c4-a1-a23.md`. Applied text read at d860a4a (worktree HEAD 52b895e, spec files unchanged since). Rulings by the classes A-L and the kept-hard table of `forge/specs/20261208-spec-walk-light-plan.md`; where each class landed by the drafts `20261208-spec-walk-p2*-draft.md` and `20261208-spec-walk-p2-4-seams.md` (U1-U33). No spec or factory file edited.

## Header counts

- rows: 142 (inventory table rows; header line excluded). Row count line: inventory table lines 143 minus its header 1 = 142; this file's per-row table has 142 rows.
- quote present: 115; quote gone: 27 (mechanical layer, below). Gone does not mean lost: every gone row was found again under new words, or was a scout paraphrase that never stood verbatim; each is ruled on its replacement.
- verdicts: changed 47, default-with-door 12, kept-hard 79, not-applicable 3, open 1 (sum 142).

## Mechanical layer

Script `/tmp/claude-0/s/162320899550/scratchpad/t-9663-1/chk.py`: for every inventory table row it takes the Quote cell, strips the outer backticks, splits at `...`, normalises whitespace and checks each fragment as a substring of the joined text of `forge/specs/20261125-forge2-light-factory-spec*.md`, `forge/specs/20261126-forge2-light-factory-spec-part*.md` and `factory/RULES.md` (HEAD). A fragment with backticks falls back to the text without them, then to each backtick span alone. Fragments may sit in different cards, so present = every fragment found somewhere in those files, not one sentence.

Control: row 1 (`<story>/runs/conductor-<n>-in.yaml`, known present in part 3b) reports present; a deliberately corrupted copy of that quote reports gone (run below). Every New-words snippet in the table was checked by the same normalised substring test and is at most 15 words.

## Per-row table

Columns: # | inventory card / field | quote (P present, G gone) | verdict | where it landed: target card, New words (<= 15 words quoted), or door, class, reason. Class letters follow the plan (A-L; Zh = Ж, kept-hard rows named by their plan words).

| # | card / field | quote | verdict | landing |
|---|---|---|---|---|
| 1 | C4-1 Delivers (conductor seam) | P | kept-hard | C4-1: class I: internal seam file, no person reads it |
| 2 | C4-1 edges | P | kept-hard | C4-1: class Zh: comparison/night keep no pass; door named -- "door "stop named in the report; the gate stays"" |
| 3 | C4-1 edges | P | kept-hard | C4-1: kept-hard row 1 (route in one order, P31); a request no route fits is not refused -- "a request no route fits -> `--route none` (the agent-led path), never a refusal" |
| 4 | C4-1 `no_move` | G | default-with-door | C4-1: door: the agent-led path, a verifiable entry with output kept -- "`start --story <id> --route none --mode <m>`: the agent-led path" |
| 5 | C4-2 Probe | P | kept-hard | C4-2: class I: probe folder is internal; restore by hash protects the product |
| 6 | C4-2 Probe | P | changed | C4-2: project command through `run_tests.py`, any runner; the form only helps -- "a `runner-forms.yaml` summary helps, never decides; ruling Е, P27" |
| 7 | C4-2 edges | P | kept-hard | C4-2: kept-hard row "unknown named, never passed" (AR-27); door: `impossible` with why, "not proven" in the report -- "probe needs a command the project lacks -> `impossible` with why" |
| 8 | C4-2 Delivers | P | kept-hard | C4-2: kept-hard row "gates and critic-sees rule" (positions 4, 5); third question: a gate, stays |
| 9 | C4-3 Delivers | P | changed | C4-3: forms stay closed ids with free words to the conductor; `collect` added -- "`collect` (the collector's two questions, C4-9" |
| 10 | C4-3 `approve` | P | changed | C4-3: V4 options kept (class Д, stop language); one closed choice added -- "`approve` gains the closed choice "approve, and do not stop here again"" |
| 11 | C4-3 Modes | P | kept-hard | C4-3: class I: comparison/night message file read by the launching model |
| 12 | C4-3 Modes | P | kept-hard | C4-3: class Zh: no pass or outward option in comparison/night; the stop is named in the report -- "options never include a pass or outward permission" |
| 13 | C4-3 `bug_or_not` | G | changed | C4-3: body written by the performer, default form; facts by `docs_build.py facts` -- "body written by the `reds` performer from the bug-draft rows" |
| 14 | C4-3 K2 | P | default-with-door | C4-3: door is the quote itself (AR-9); ids stay ids whatever the project form -- "cite a document id; put the content in the record" |
| 15 | C4-4 Delivers (run) | P | changed | C4-4: a run by the project tool counts; the agent adapts by its command -- "the agent adapts by the command it passes, never by editing factory code" |
| 16 | C4-4 raw output | P | kept-hard | C4-4: class I: package-internal run folder, read by search (advice, L-114) |
| 17 | C4-4 summary | P | changed | C4-4: the table is a helper, no longer a condition of the run -- "never a condition of writing or counting the run" |
| 18 | C4-4 summary | G | changed | C4-4: report files of any form kept byte for byte, never parsed -- "each `--report` file the project's tool writes (any form) copied byte for byte" |
| 19 | C4-4 `record` | P | changed | C4-4: `record` run proven only by evidence the critic opens, else marked -- "proven only by evidence (C3-3)" |
| 20 | C4-4 results | P | kept-hard | C4-4: class I: result states of the record (V19) |
| 21 | C4-4 prints | P | kept-hard | C4-4: class I: 20-line print is advice for the agent context, never a refusal -- "advice, never a refusal; L-114" |
| 22 | C4-4 `executable_where` | G | changed | C4-4: not run here stays; a door added: the run made at that place enters by `record` -- "door: a run made at that place enters by `record`" |
| 23 | C4-4 edges | G | changed | C4-4: content never cut; the bound limits only the helper parse (class Л) -- "kept whole on disk, summary from the last 1 MB, line says so" |
| 24 | C4-4 edges | P | kept-hard | C4-4: kept-hard row "unknown named, never passed" (AR-28) -- "output 0 bytes -> summary `unknown: empty output`, never `passed`" |
| 25 | C4-4 edges | P | kept-hard | C4-4: kept-hard row "unknown named, never passed" (AR-28) -- "exit non-zero with no parse -> `red: unknown cause`, never green" |
| 26 | C4-4 edges | P | changed | C4-4: results follow the summary, the critic judges the raw output at G4 -- "results follow the summary, discrepancy named, the critic judges against the raw output" |
| 27 | C4-4 edges | P | default-with-door | C4-4: door: key `test_timeout_s` (practice or word) and `--timeout`; class K -- "timeout default key `test_timeout_s` (1800)" |
| 28 | C4-4 evidence | P | changed | C4-4: kind open to a free word; `--phase` words stay internal (class I) -- "a kind word outside the closed words is kept as said, never refused (ruling Д)" |
| 29 | C4-4 evidence | G | default-with-door | C4-4: door: key `commands.screenshot` (any capture tool) or the named file -- "runs the project's own capture command (key `commands.screenshot`" |
| 30 | C4-4 evidence | G | changed | C4-4: evidence place is a key; default stays the story folder -- "key `evidence_place` read through `knowledge.load` (C3-6, default `<story>/evidence/`; S2)" |
| 31 | C4-4 attach | P | kept-hard | C4-4: kept-hard row "manual-pass proof recorded by the tool, not the agent" (P26); door: named reason -- "`evidence.py attach --file --why` (agent-supplied) -> row `obtained_by: agent`" |
| 32 | C4-4 K4 | P | kept-hard | C4-4: kept-hard row P26: honest reason when nothing can capture -- "no capture command: executed by agent, no evidence" |
| 33 | C4-5 profile | P | kept-hard | C4-5: class I: host profile is the harness contract; door: Portability key, a second profile, or the agent-led path -- "without this first host's profile, use C4-1's agent-led path" |
| 34 | C4-5 profile | P | kept-hard | C4-5: class I: the host's verdict channel, a profile field |
| 35 | C4-5 point enums | P | kept-hard | C4-5: class I: internal enum of hook points |
| 36 | C4-5 K2 | P | kept-hard | C4-5: kept-hard row "nothing outside project roots without the person"; roots found by the plan performer are confirmed in the test plan; none in comparison/night -- "a write outside `repositories` + `work_root` refused with door "permission row from the person"" |
| 37 | C4-5 edges | G | kept-hard | C4-5: kept-hard row "nothing outside roots without permission"; door: one root question, other work goes on -- "unknown root (no `repositories` row) -> that write refused" |
| 38 | C4-5 edges | P | kept-hard | C4-5: class Zh: comparison/night take launch-time roots only; night rows wait for the night card |
| 39 | C4-5 outward | P | default-with-door | C4-5: door: key `publish_commands` beside the factory rows -- "the project's `publish_commands` (C3-6 key; absent -> the factory rows alone)" |
| 40 | C4-5 edges | P | kept-hard | C4-5: kept-hard row "secrets" (table alone gates, fails closed); door: ask the person -- "`secret-patterns.yaml` absent or hook crash on a closed point -> refuse" |
| 41 | C4-5 probe | P | kept-hard | C4-5: class I: probe receipt file, an UNPROVEN point becomes a `floor_unproven` row |
| 42 | C4-6 Delivers | P | kept-hard | C4-6: class I: the journal path is the factory's own record |
| 43 | C4-6 kinds | P | changed | C4-6: kinds stay internal (class I); `no_move` and knowledge items added -- "`no_move` (fields `stage`, `group`, `error`; writer `run_stage.py`, C4-1)" |
| 44 | C4-6 usage | P | default-with-door | C4-6: door: the host profile names the usage source; absent -> `unmeasured` -- "absent -> `unmeasured: <why>`" |
| 45 | C4-6 `dashboard` | P | kept-hard | C4-6: class I: dashboard view rows (view `factory_problems` added by C4-9) |
| 46 | C4-7 Delivers | P | not-applicable | C4-7: the forge's measuring run on its own measuring projects, no project-facing form -- "n/a -- the forge's measuring run on its two measuring projects" |
| 47 | C4-7 Delivers | P | not-applicable | C4-7: the forge's two measuring projects, no project-facing form -- "n/a -- the forge's measuring run on its two measuring projects" |
| 48 | C4-7 Delivers | P | not-applicable | C4-7: the forge's phase-4 acceptance bars, not a project policy or a factory loop -- "2x target, 5x ceiling" |
| 49 | C4-8 Delivers | G | changed | C4-8: the tool leaves; `md` is the default destination, the performer writes it -- "default `md` under `delivery/md/`, the local preview" |
| 50 | C4-8 Delivers | P | changed | C4-8: form: the person's word, else the project's template, else the default -- "the person's word, else the project's template found, else the default forms" |
| 51 | C4-8 Delivers | P | changed | C4-8: same as the cases row: project template first, default bugs form last -- "the person's word, else the project's template found, else the default forms" |
| 52 | C4-8 Delivers | G | changed | C4-8: destination is a key, default `md` -- "at the destination of key `accept_target`" |
| 53 | C4-8 edges | P | changed | C4-8: empty case said in the form taken, nothing invented -- "the text says so in the form taken, nothing invented (AR-23)" |
| 54 | C4-8 edges | G | kept-hard | C4-8: kept-hard row "nothing outward without permission" (X5); wording widened to a project folder inside granted roots -- "`md` and a project folder inside the granted roots are not outward (C3-7)" |
| 55 | A1 Delivers | P | kept-hard | A1: class I: launch kinds are the factory's own table |
| 56 | A1 Delivers | P | default-with-door | A1: door: the person's raise for a stage, key `caps` for the project (class K) -- "Every number here is a default with a door (ruling К)" |
| 57 | A1 Raise | P | kept-hard | A1: class K door kept: a raise is a right, person only (key `caps`, source answer) -- "project-wide -> knowledge key `caps` with `--source answer:<question id>`" |
| 58 | A1 Raise | G | kept-hard | A1: class Zh: comparison no raise; night wording changed to wait for its card -- "Comparison: no raise (ruling Ж); night: waits for the night-mode card" |
| 59 | A1 cut | P | kept-hard | A1: class K: ladder accepted by the owner; story cap at 100 percent asks the conductor first (W-380) -- "Story cap at 100 % -> the 2nd rung first (owner W-380)" |
| 60 | A1 edges | P | kept-hard | A1: class I and the launch fuse (kept-hard row, W-223): no launch uncapped, door names file and card -- "`launches.yaml` absent -> launch refused by `rows.py` (frame 2b), never uncapped" |
| 61 | A2 Delivers | P | changed | A2: guard kept; the test-file form is found by the plan performer and approved -- "found by the `plan` performer and approved by the person" |
| 62 | A2 Delivers | P | changed | A2: the runner table only suggests globs; a runner with no row loses nothing -- "a runner with no row there loses nothing" |
| 63 | A2 edges | P | changed | A2: closed by default stays; the plan performer looks first, the root question waits while work goes on -- "waits for the one root question (frame 2e) while other work goes on" |
| 64 | A2 Delivers | P | kept-hard | A2: kept-hard row "no write into product code without permission"; door: a permission row for that file -- "the factory never writes into a product source file" |
| 65 | A2 F71 | P | changed | A2: "Where tests go" is a default-form plan item the performer fills from the project's tests -- "lists the tests roots, the test-file form per product root and the mock base (A7)" |
| 66 | A2 edges | P | kept-hard | A2: kept-hard row "nothing outside roots without permission"; door: the one root question at the first write -- "only `work_root` writable; a later test write -> the one root question" |
| 67 | A2 edges | G | kept-hard | A2: class Zh: comparison takes launch-time roots only; night waits for its card -- "written into knowledge before the launch for both arms" |
| 68 | A3 Delivers | P | kept-hard | A3: class I (closed ids code reads) with a free word to the conductor (class Д, V4) -- "options -> closed ids code reads (RULES), free words -> the conductor (V4)" |
| 69 | A3 fields | P | changed | A3: source of a late requirement open to a free word -- "`found_while` with `other: <words>` (ruling Д)" |
| 70 | A3 G6.4 | P | kept-hard | A3: kept-hard row "gates"; door `record.py stale <id> --why answer:<qid>` -- "`not_requirement` with the row still live -> debt, door `record.py stale <id> --why answer:<qid>`" |
| 71 | A3 invariant | P | kept-hard | A3: kept-hard row "stops for the person" (owner 20:50 Q8): no second plan stop -- "the test plan is never re-approved for a late requirement (owner 20:50 Q8)" |
| 72 | A3 report | G | changed | A3: list lives in C3-5 facts and the report shows it in its form -- "Facts list "Added after approval" (C3-5; the report shows it in its form)" |
| 73 | A4 Delivers | P | kept-hard | A4: class I (closed ids) with a free word to the conductor (class Д, V4) -- "options -> closed ids, free words -> the conductor" |
| 74 | A4 fields | P | kept-hard | A4: class I: finding kinds and outcomes of the record |
| 75 | A4 Delivers | G | kept-hard | A4: kept-hard row "was/now in an expectation question" (P20); a value a source states is a source -- "with no source, always a question" |
| 76 | A4 Delivers | G | changed | A4: the default autotest stays; the project norm for a known bug replaces it (class В) -- "by default an autotest pinning it (a project norm for a known bug" |
| 77 | A4 guard | P | kept-hard | A4: kept-hard row "gates" (G3.1); door "kind `none` until the answer" -- "door "kind `none` until the answer"" |
| 78 | A4 Delivers | P | kept-hard | A4: kept-hard row P20: no autotest rests on an unconfirmed expectation -- "a rule nobody stated -> a question with its reason, no autotest before the answer" |
| 79 | A5 Delivers | P | default-with-door | A5: a refusal that names its door; the value is the person's named language, else her first message -- "`start` without the argument -> refused naming it" |
| 80 | A5 Delivers | P | default-with-door | A5: door: `chat-language --lang` with a person answer -- "`run_stage.py chat-language --lang <l> --source answer:<qid>`" |
| 81 | A5 Delivers | G | changed | A5: items are default-form items of the understanding document -- "the default-form items sources (read / unreachable + tried), main contradictions" |
| 82 | A5 fields | P | kept-hard | A5: class I: assumption kinds carry `other` |
| 83 | A5 edges | G | changed | A5: no length limit, never a debt -- "any length -> never cut, never a debt (W-353, decision 2)" |
| 84 | A5 stop | P | kept-hard | A5: kept-hard row "stops for the person" (owner 20:50 Q1); door: waived by the standing word (S1), confirming nothing -- "waivable by her standing word (S1)" |
| 85 | A6 Delivers | P | kept-hard | A6: kept-hard row "document language only by the person's word" (W-381) -- "repository document language -> English until her word sets `doc_language`, no question asked" |
| 86 | A6 amends | P | kept-hard | A6: kept-hard row "document language only by the person's word"; door: `--source answer:<qid>` -- "`knowledge.py set doc_language` only with `--source answer:<qid>`" |
| 87 | A6 Delivers | P | default-with-door | A6: door: `templates/<lang>/` data folder, else the rows file; the gap is named, never silent -- "else from the rows file's `h:` entries" |
| 88 | A6 D4 | P | kept-hard | A6: kept-hard row "gates"; narrowed to row and option ids, wording never judged by code; door "write the rows file" -- "each chat text this exit produces draws only on rows its rows file covers" |
| 89 | A6 edges | P | kept-hard | A6: kept-hard row "nothing from outside text is a right" (A10) -- "a ticket in another language -> no word of the person (A10)" |
| 90 | A7 Delivers | G | changed | A7: bases are found by the plan performer and proposed in "Where tests go" -- "The `plan` performer looks for the bases the project keeps (a mocks folder" |
| 91 | A7 Delivers | P | changed | A7: source vocabulary open to `other: <words>`, provisional through X6 -- "`other: <words>` (names the source and why it is reliable, with `source_ref`; never refused" |
| 92 | A7 Delivers | G | kept-hard | A7: kept-hard row P20 (an expectation source is never invention); owner 24.11 answer 3 -- "Never: agent invention or common logic (owner 24.11 answer 3), the product's code" |
| 93 | A7 G4.6 | G | kept-hard | A7: kept-hard row "gates" (G4.6); a source id from the rows or `other` -- "each substituted side names a mock under a `mock_base` path" |
| 94 | A7 fields | P | kept-hard | A7: class I: side reality words of the record |
| 95 | A7 edges | P | kept-hard | A7: kept-hard row "gates" (G4.6); owner answer 1: only what is outside the product -- "the product itself substituted -> G4.6 debt" |
| 96 | A8 Delivers | P | changed | A8: base defaults to a knowledge key, set by the performer or the person -- "(`--base` defaults to key `change_ref`, S9;" |
| 97 | A8 Delivers | P | kept-hard | A8: class I: hunk id form |
| 98 | A8 G3.5 | P | kept-hard | A8: kept-hard row "gates" (G3.5); door: name the file id |
| 99 | A8 Delivers | G | changed | A8: `change_ref` found by the performer, else the person's word -- "found by the performer (the ticket's linked merge request or branch" |
| 100 | A8 edges | P | kept-hard | A8: kept-hard row "unknown named" (AR-28): source unavailable with the attempt -- "no code access -> reason "source unavailable" with attempt (a named gap, V9)" |
| 101 | A9 Delivers | P | changed | A9: the `product` performer finds the stand; account and secret names stay the person's (S10) -- "the `product` performer looks for the stand the project names" |
| 102 | A9 edges | G | changed | A9: timeout is a key, practice or word replaces it (class K) -- "`build_identity_timeout_s` (default 30; the project's practice or the person's word replaces it" |
| 103 | A9 Delivers | P | kept-hard | A9: class I: VCS head field, `unknown: no VCS` named |
| 104 | A9 G6.2 | P | kept-hard | A9: kept-hard row "gates" (G6.2): a green on another build is not counted |
| 105 | A9 edges | P | kept-hard | A9: kept-hard row "unknown named, never passed" (AR-28): greens count and the facts name it -- "no build-identity command -> `unmeasured`, greens count and the facts name "build not identified"" |
| 106 | A10 Delivers | P | changed | A10: person-only list rewritten: test roots by the approval road, places outside roots by the person -- "`docs_place` and `evidence_place` carry `person_outside_roots` (S2" |
| 107 | A10 Delivers | P | kept-hard | A10: kept-hard row "outside text is never a right"; the practice line added -- "a found project practice governs how to work, never a right" |
| 108 | A10 Delivers | P | kept-hard | A10: kept-hard row "rights only by the person"; the road is closed to every caller -- "NOT open to the `knowledge.py set` CLI for ANY caller" |
| 109 | A11 Delivers | P | kept-hard | A11: kept-hard row "nothing outside the project without permission" (P25); door: a question to the person |
| 110 | A12 Delivers | P | kept-hard | A12: class I: tool kinds of the launch table |
| 111 | A12 Delivers | P | kept-hard | A12: kept-hard row "nothing outside roots without permission": write scope per launch kind; door: scoped human permission |
| 112 | A12 Delivers | P | kept-hard | A12: class I: said once per project |
| 113 | A12 door | P | default-with-door | A12: door is the quote (AR-9): other authorized tools by the agent-led path -- "other authorized tool choices remain available by the agent-led path" |
| 114 | A13 Delivers | P | changed | A13: loop threshold keeps every fix and names the rest; the person's word orders one more round -- "the last round reached (a loop threshold, ruling К) -> every fix made is kept" |
| 115 | A14 Delivers | P | changed | A14: loop threshold with the person's word as the door -- "(`timeout_runs_max`, a factory loop threshold, ruling К)" |
| 116 | A14 Delivers | P | kept-hard | A14: class K: advice to the performer, never a refusal |
| 117 | A14 edges | G | changed | A14: timeout is a key, practice or word replaces it -- "timeout from key `test_timeout_s` (C3-6, default 1800, `any`" |
| 118 | A15 Delivers | P | changed | A15: ladder open to the project's own baseline -- "`other: <words>` (the project's own baseline -- a golden file" |
| 119 | A15 edges | P | kept-hard | A15: kept-hard row P20: never from the product's current code -- "the before-state read from the product's current code -> never (P20)" |
| 120 | A16 Delivers | P | kept-hard | A16: class I: snapshot form is the record's own |
| 121 | A16 Delivers | P | kept-hard | A16: class I: closed with `other` (class Д) |
| 122 | A16 G5.4 | P | kept-hard | A16: kept-hard row "gates" (G5.4): errs toward a debt, critic checks the diff |
| 123 | A16 edges | P | kept-hard | A16: kept-hard row "unknown named" (AR-28): `unknowns` row and the facts list it |
| 124 | A17 Delivers | P | changed | A17: the project's own level word is kept, never refused -- "a test level (a `levels` rung or the project's own level word" |
| 125 | A19 Delivers | P | changed | A19: third launcher name accepted -- "check `python3 --version`, `py -3 --version` or `python --version`" |
| 126 | A19 Delivers | G | default-with-door | A19: door: a system not in the table gets the official download page -- "a system not in the table -> the question names the official download page" |
| 127 | A19 edges | G | kept-hard | A19: class Zh: comparison launches no question, refused with reason; night waits for its card -- "comparison -> no question, launch refused, reason in the report" |
| 128 | A20 carried | P | changed | A20: written by the performer in the form taken, tool-recorded -- "screenshots inline or linked in the project's way, still tool-recorded (P26, ruling Е)" |
| 129 | A21 Delivers | G | changed | A21: the implied rules count grows to X7 -- "plus the implied rules X1-X7 on EVERY page" |
| 130 | A21 edges | P | kept-hard | A21: class I: factory-internal ids |
| 131 | A22 Delivers | P | kept-hard | A22: kept-hard row "nothing into product code" (safety) -- "Written: test and mock files under a `tests` root only" |
| 132 | A22 edges | P | kept-hard | A22: kept-hard row "nothing into product code" (owner): `impossible`, no permission question -- "a probe needing product code -> `impossible`, no permission question" |
| 133 | A22 Delivers | P | kept-hard | A22: kept-hard row "gates" (critic probes): a kill counts only on its own function's check -- "a collection, import or setup error, a failure outside the substituted check" |
| 134 | A36 Delivers | P | kept-hard | A36: kept-hard row 1 (route and its steps one for all, P31): a launch, not a stage |
| 135 | A36 Delivers | P | changed | A36: temporary defaults with the person's raise (class K) -- "temporary defaults 600 s, 100000 context tokens and a 30-turn watchdog" |
| 136 | A36 edges | P | changed | A36: a cut keeps the written rows; no relaunch, door: the person's raise -- "a cut at any cap -> the launch ends, written rows kept" |
| 137 | A36 Delivers | P | kept-hard | A36: class K: a bound of the step, a second goal listed `not_done`, never lost -- "one look per `reds` stage -> a bound of the step (F74 (a), F90 (a))" |
| 138 | A36 amends | P | kept-hard | A36: kept-hard row 1 (route in one order, P31): explore is a `kind: launch` row -- "the route stays six stages" |
| 139 | A36 Delivers | P | kept-hard | A36: kept-hard row "nothing outside roots without permission": the person's `work_root` -- "it reads and runs, writes only under `work_root`" |
| 140 | F71 | P | changed | A2: folded into the test-plan approval; a separate question only without a known root -- "F71 (a) folded into the test-plan approval (the plan names the tests root" |
| 141 | F75 | P | changed | A7: one question only when no base is found -- "none found and a story needs a mock -> F75" |
| 142 | F76 | P | open | A15: no draft addressed it (no hit in the p2/p3/p4 drafts); the applied text keeps rung 1 as written; plan position V3 is not a row of the kept-hard table |

## Notes on the ruling

- Rows ruled `kept-hard` by class I are internal record forms (class I); rows with a closed vocabulary also keep a free word that is never refused (class Д), so they are not a gap.
- Rows 57 and 66 and 79 rest on the plan text only through class Г/К and AR-9 (a refusal names its door); no kept-hard table row names them word for word. They are ruled by the draft that carried them (p2d rows 3, 12, 25) and are listed here so the Lead can overrule.
- Row 92 (A7 "Never: agent invention"): the draft rules it hard (P20); the table row P20 speaks of the was/now question, so this is by analogy, owner word 24.11 answer 3 stays in the applied text.
- Row 140 (F71): the fork text in part 4-3 section 3 still reads as the old (a) "one `critical` question at the first test write"; the line above it says F71 (a) is folded into the test-plan approval. The quote stands as history, the decision is in A2.

## Snags found on the way (not decided)

- snag: part 3b C4-6 Delivers keeps a draft pointer "p1b" inside `docs_given` (its items include `knowledge:<id>` per entry delivered, p1b) -> a part reader cannot resolve it (apply rule 3, U24 class) -> cut the word "p1b" at the next edit of C4-6.
- snag: 27 inventory quotes are gone from the spec as quoted (rows 4, 13, 18, 22, 23, 29, 30, 37, 49, 52, 54, 58, 67, 72, 75, 76, 81, 83, 90, 92, 93, 99, 102, 117, 126, 127, 129); each is a scout paraphrase or a sentence the walk rewrote -> a later recon from this inventory re-quotes from the text -> take quotes by script from the spec files.

## Open list

- row 142 (F76): no draft addressed it (no hit in the p2/p3/p4 drafts); the applied text keeps rung 1 as written; plan position V3 is not a row of the kept-hard table. Quote `rung 1 only when an environment already runs the earlier commit` is present in the forks of part 4-3 (F76) and in A15 rung 1 "`earlier_commit_env` (F76)". Question for the Lead: a rule class for a factory refusal to build the earlier commit (plan V3), kept-hard or default with a door.
