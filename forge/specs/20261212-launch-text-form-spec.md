# Spec: the launch text's forms -- the hand-walk gaps the pointer spec sent on (L-415PKP; t-10203PKP r0, t-10209PKP r1)

Intent: forge/specs/20261211-stage-task-pointer-spec.md fork F7 (a): gaps 7, 9, 10, 13 (`after_critic`), 14-18, 20 of measure/runs/20261211-l10-tests-stage-prompt/prompt.md section 3 go to one launch-text node under L-415PKP, witnessed by the phase 3 walk; plan forge/specs/20261211-stage-task-and-pages-plan.md (W-514PKP, W-515PKP, W-519PKP). Seams: forge/specs/20261212-page-specs-lead-rulings.md "Doc-only wave seams" K1-K3. Form: forge/specs/20261212-comparison-run-spec.md. English ASCII, LF.

designer: this file (r1, t-10209PKP, fix round of r0 t-10203PKP after forge/specs/reviews/20261212-launch-text-form-review.md; for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (designer fix round of a spec draft).

## Revision r1.1 (the Lead, after the r1 re-review fit_with_fixes)

- R1 fixed: t1, t8, t9, their E keys, AR-8, gap 10, Q4 read "every context but a critic's". R2 fixed: m11 (C1-8's C4-5 hook-command sentence), m6 tail, section 4 clause, DoD refs list (C4-14), two E keys. R3 fixed: m12 and its E key. R4 fixed: the `for knowledge spec:` line (3). R5: routed to the C0-4 arms spec (rulings).

## Revision r1

Fixes of the r0 review, as the rulings section "Launch-text form spec, after the r0 review" takes them (F1, F2 as ruled; F3-F13 as written). Sections 1, 2, 4-7 rewritten where named; pairs t2, t3, t7, m1, m2, f1-f3 byte-identical to r0.
- F1 -> fixed: m7 (C1-8's `PATH` sentence verbatim into C4-1's env clause, new anchor), m8 (C4-1 test row); E keys; Q3 and the Contradictions bullet read "m7, m8 write it (ruling Q3)" -> 3, E, 1, 5.
- F2 -> fixed: t5 "the launching code journals both ... (`run_stage.py`, C4-1; `critic.py`, C4-2; AR-11)" and its parse clause the same; m10 (the review's c1, prefix m so lt/apply.py builds it) on C4-2; N1 owns the C4-2 clause (ruling widening Q1) -> 3, E, 1, 4.
- F3 -> fixed: m4 `{turn_cap}` an element spliced from the profile's `turn_cap_arg`, `unknown` -> nothing; m5 K7 and m6 gain that edge -> 3, E, 4.
- F4 -> fixed: t1 "(a critic context keeps C4-2 K10: the group's list alone)" after the by-reference clause, scoped "in every context but a critic's"; t8 "a performer context's `checks` section"; t9 the same -> 3, E.
- F5 -> fixed: m3 NEW without the tool-lines clause; m9 the brief's tool command lines (LAUNCH TEXT's form, `factory =` first) -> 3, E.
- F6 -> fixed: t4 the found-change line as the C3-6 `set` command (with `--by`, small choice) -> 3, E.
- F7 -> fixed: t6 "In a launch, `you write as: <FACTORY_AGENT>:<FACTORY_KIND>` (every `--by`)"; t8 K18 and t9 hold it -> 3, E.
- F8 -> fixed: t6 stage row "other than `id`, `name` and `outcome`" -> 3, E.
- F9 -> fixed: t6 "(`evidence`, and `manual_pass_report` in a `report` context: its destination alone)" -> 3, E.
- F10 -> fixed: m5 K7 "`stdin` with a `{prompt}` -> refused at load naming the field"; m6 the same -> 3, E.
- F11 -> fixed: section 3 preamble "NEW: OLD + x" is OLD, one space, x -> 3.
- F12 -> fixed: gap 20 row and the `for knowledge spec:` line mark the `mock_base` half open with the knowledge spec's node unless its r1 carries the reader (that spec r0: `mock_base` 0 hits) -> 1, 2.
- F13 -> fixed: t5 "(the project's rows and entries inside: an upper bound of RULES' factory-text load)" -> 3, E.
- class (F2's sibling) -> the adversarial stdout line and the parse clause name the launching code, not C4-1 alone; variety axis 8 and adversarial inputs gain `turn_cap_arg` `unknown` -> 1.
- readers, trail -> the new texts' readers and the r1 measurements -> 4, 7.

## Revision r0

- First draft. Cap note: the token cap warning came before the last checks; what was not done is listed in the Reading trail.

## 1. Scope, nodes, invariants, variety

Goal. Every line `context.py` prints (and the agent-led brief and `--free` print the same way) has one written form, every tool line is a command the agent can run, and the launch line hands the agent its whole text: the hand walk's section 2 then shows no gap for how the text reads, what to run, which rows are whose and how the launch starts. The pointer spec already closed task, goal, hand-over and page-per-action (W-514PKP) with the assignment rows and the pointer; this node changes no row of factory/data/assignments.yaml (no F7 gap is a row's what, why or hand-over; rows stay 323-728 B as measured by the Lead).

Nodes (disjoint owns; paths from /home/user/Forge2-for-QAFactory; lands after the knowledge spec, K2; OLDs quote HEAD, the builder re-greps them then):
- N1 spec edits (builder). owns: forge/specs/20261125-forge2-light-factory-spec-part3.md (t1-t9, C3-2), forge/specs/20261125-forge2-light-factory-spec-part3b.md (m1-m10: C4-1, the C4-2 critic-launch clause, C4-5), forge/specs/20261125-forge2-light-factory-spec.md (f1-f3, the frame). Owns past K1's list: the frame and C4-1 lines -> Q1 (ruled (a)); the C4-2 clause -> the ruling after the r0 review (F2).
- N2 witness (critic): /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged, `python3 -I <witness.py> <scratch root> forge/specs/20261212-launch-text-form-spec.md` PASS on the scratch build (the knowledge spec applied first), FAIL on HEAD.
- N3 the phase 3 walk (an action, S4; producer: the Lead's designer dispatch): after N1 lands, the tests automator, the case author and the agent-led launch walked again from the specs, carrier `measure/runs/<date>-l10-tests-stage-prompt-r2/prompt.md`; pass: its "what the agent learns" table holds no GAP row for task, goal, hand-over, page per action (plan success 1) and none of gaps 7, 9, 10, 13-18, 20 (gap 20's `mock_base` half excepted while F12's node is open).
- Needs in another's passage (K1, never pairs here): `for knowledge spec:` (1) the C3-6 `readers` cell now decides which keys a context prints (t2): keep `context.py` on every key a performer needs at entry; recommended: add `context.py` to the `mock_base` row (A7), so the automator sees the mock base at entry -- the knowledge spec r0 holds no `mock_base` (Grep 0, F12): the Lead routes it to that spec's r1; until a landed pair carries it, gap 20's `mock_base` half stays open with that node; (2) the common knowledge line's `knowledge.py ...` tokens print as `factory knowledge ...` by f1, with no edit of its sentence (its constant holds the printed form). (3) the `--by` value of a writer with no launch, once C3-6 names it, prints as LAUNCH TEXT's `you write as: <value>` line (one form for every context, K18; r1 review R4).

DoD (N1): each OLD of section 3 hits once in its file before (`grep -cF`), on HEAD and on a build with the knowledge spec applied first (K2; a miss is a stop), each NEW once after; witness PASS over E; `python -B forge/tools/refs.py check` green (NEW texts cite C1-8, C3-2, C3-5, C3-6, C3-7, C4-1, C4-2, C4-5, C4-13, C4-14, C4-15, A1, A2, A10, A12, A26, AR-11, W-514PKP, L-415PKP and this file's path); `git diff --stat` shows only the three spec files; no factory/ byte changed; the commit text read for Cyrillic.

test: (strongest first) td-1/witness.py over E | expected from: this spec E; `python -B forge/tools/refs.py check` | B13; the phase 3 walk (N3) | plan success 1. The built behaviour: C3-2 K18 and C4-5 K7 in their cards' tables, built with `context.py`, `run_stage.py`, `critic.py`, `host_adapter.py`.

Invariants touched (frame section 1, factory/RULES.md) -> how kept -> change check:
- AR-8 (context hands everything, forbids nothing): another group's checks go by reference with the read line in every context but a critic's, never cut; a critic context keeps C4-2 K10 -> t1, K18.
- AR-11 (start load one number): `start_load_bytes` on stdout, journaled by the launching code (C4-1, C4-2) -> t5, m2, m10, K18.
- AR-3 (key default and absent_means) and RULES One action one way (a fact with a reader is read only through it): key lines are `knowledge.py get` bytes -> t2, K18.
- AR-4 and RULES Delivery (printed paths by the resolver): roots, places and the `factory =` path by C4-15; the launch `PATH` folder by C4-15 `Executable()`, absolute in the env only -> t6, m7.
- RULES Contracts between code and roles (stdout is a contract; a path a role needs is given to it) -> t5, t6, m7.
- RULES Identity and evidence (an id comes from the tool that produces it): the agent id is the attempt's bytes, one counter, and the launch text tells the agent its `--by` value -> m1, t6 (F7).
- RULES Writing factory code (terse text every run pays for): one short line per part -> t6.
- P31 one road: one printer per line for every context, `--free` and the brief; one tool form for every printed text; one launcher road for `run_stage.py` and `critic.py` (env, `PATH`, load lines) -> t6, m3, m9, m10, f1.
- RULES Changing the factory: no factory/ byte here (the forms bind the builders of C3-2, C4-1, C4-2, C4-5).

Checks added or altered (owner, class): C3-2 K18 LAUNCH TEXT (data; shape: each line equals its constant filled; presence: result kinds per launch, `factory =` line, `you write as` line; xref: key lines = C3-6 rows naming `context.py`); C4-5 K7 LAUNCH LINE (data; shape, presence: load refusal); the C4-1 test row on `PATH` (data; presence); the phase 3 walk (judgment, the walking designer, accepted by the Lead). No critic criterion changes; no safety check changes.

Direction of error. `context.py` and the launch line take a more consequential role (their forms become contracts). Errs toward the agent holding its text and runnable commands: the whole text is the first message (m4); an unknown or refused value prints `unreadable` or `unknown`, never a default silently (t2, t4); narrowing (another group's checks, keys with no `context.py` reader, result kinds the launch does not write) errs toward less shown, bounded by the read line, `knowledge.py get`/`list` and D1 at the exit. Adversarial inputs: a key value holding a fence marker -> escaped (A10); a `change_ref` naming no ref -> `world.py hunks` refused -> "change: unknown: <why>", never a count; a template `arg` text over the OS argument limit -> the process cannot start -> C4-1's host launch error road, never a cut text; `turn_cap_arg` `unknown` -> no element spliced, the wall cap alone, never an empty argument (m4); a profile with `stdin` and a `{prompt}` -> refused at load (m5); an agent typing `record.py` -> not found, friction counted (C4-6), no printed line shows that form; an extra stdout line from `context.py` -> the launching code's parse fails (C4-1, C4-2), a launch error, never a silent journal value.

Variety walk (frame section 1):
- axis 6: held by key|table, road unchanged; a context now names only the kinds its launch writes (C3-5 `when` and `required`, C3-7 `writes`, the stage row's leaves); an unknown kind -> no line, its key readable by `knowledge.py get` (narrows -> Q10).
- axis 8: held by table|role -- the profile's `launch_line`, `prompt_via` and `turn_cap_arg`; an unknown harness -> assembled at the profile step, `launch` UNPROVEN until probed -> the agent-led path (C4-1, C4-13); `turn_cap_arg` `unknown` -> the wall cap alone.
- axis 10: held by key -- stage names are package text in English; the person's chat language is A5's and A6's road, unchanged.
- axis 11: held by table|role -- the group's `checks` once; no label -> one group, its list whole as today.
- axes 1-5, 7, 9, 12, 13: variety: none -- the forms are the factory's own text, one for every project (P31).

project differs: line forms, labels, the stage line, stage names, the stdout lines, `FACTORY_AGENT`, `role`, the `you write as` line -> n/a -- package-internal; key values, result forms and destinations printed -> the project's own values by their keys (C3-6, C3-7; the performer finds, or her word), roads unchanged; the launch line and `turn_cap_arg` -> the harness's profile row, shipped or assembled and probed (C4-5, C4-13); the executable's place -> the install (C4-14) and C4-15 `Command`/`Executable()`.
free agent: no -- a free agent gets its task in one message and runs commands that exist; this gives a launched agent the same (whole text first, runnable `factory <tool>` lines, its keys' values), and an agent on a free request the same tool lines and the `factory =` line through `--free`.

Contradictions in the brief:
- K1 gives this spec "C3-2's other passages, assignments.yaml rows, launch template and printed keys"; gaps 9, 13, 17, 18 also need the frame (reading rule, 2b) and C4-1 (env, launch chain, brief caps clause), owned by no wave spec -> Q1 (ruled (a)); one launcher road also needs C4-2's critic-launch clause -> ruled after the r0 review (F2), m10.
- "printed keys" (ours) beside "C3-2's knowledge-block sentences" (the knowledge spec's): the line is drawn at t2's clause "knowledge values ... printed (C3-6);" (ours); the fenced `knowledge.py applicable` block, the common line and `knowledge_given` stay theirs.
- "assignment rows stay 0.3-0.7 KB": the `free` row is 728 B (the Lead's fact; the free-path spec's row); no row changes here, reported as an analog.
- DoD "witness on a scratch build PASS and on HEAD FAIL reported": this role has no shell (Reading trail).
- C1-8's C4-1 sentence ("first on `PATH`, so a launched role runs `factory <tool>`") is absent from part3b at HEAD (Grep 0) and its C1-8 anchor misses there; f1 and t6 rest on it -> m7, m8 write it (ruling Q3).

## 2. Gap table

| gap | fix, or why none is owed | pair |
|---|---|---|
| 7 wording of goal header, caps, write scope, result kinds, tool lines | LAUNCH TEXT: one constant form per line, content kept by its card; the brief's tool lines in that form | t6, m3, m9 |
| 9 `record.py` vs `factory <tool>` | the frame's reading rule extended to every printed text; tool lines `factory <tool>`; the launch env puts the executable first on `PATH` (C1-8); a `factory =` line where no launch env sets `PATH` | f1, t6, m7, m8 |
| 10 grouped `reads`: whose rows, `checks` twice | the group's list is the `checks` section, once; other groups' checks by reference in every context but a critic's, a critic context by C4-2 K10; other sections whole | t1 |
| 13 `after_critic` not a 2b field | no field: each rule's 2c `when` splits `exit`; printed split in the stage line | f2, t6 |
| 14 change line with `empty: no_change_given` | three forms: base set, `change_ref` unset (with the plan's attempt and the `set` command), `unknown` | t4 |
| 15 which result kinds a context names | derived from C3-5 `when`/`required`, C3-7 `writes` and the stage row's leaves, per launch kind | t3, t6 |
| 16 `start_load_bytes`: file or stdout | stdout alone, n = the context file's bytes; the launching code journals it (C4-1, C4-2) | t5, m2, m10 |
| 17 no `name` value | `name` per row in C3-2; 2b says what it is | t7, f3 |
| 18 launch line template, prompt hand-over, `FACTORY_AGENT`, agent/role | profile `launch_line` with placeholders, `turn_cap_arg` and `prompt_via`; agent = attempt bytes, role = kind, told to the agent; the critic launch the same | m4, m5, m6, m1, t6, m10 |
| 20 which keys print with `absent_means` | rows whose C3-6 `readers` name `context.py` or `every tool`, as `knowledge.py get` prints; `caps` in A1's line; `mock_base`: open with the knowledge spec's node until its pair lands (F12) | t2 |
| K18, K7, test rows | the built checks of all the above | t8, t9, m5, m6, m8 |

Closed elsewhere, none owed here: 1 (L-416PKP, the test-case page landed); 2, 12 (due lines); 3, 4, 11, 19 (assignment rows); 5, 6 (pointer S6 and "amending cards' parts last by card number"); 8 (X rows in due lines); 13's `craft_ref` half (withdrawn by the pointer spec).

## 3. Card edits

OLD verbatim inside one line; NEW replaces it ("NEW: OLD + x" is OLD, one space, x; ruling); the rest byte-identical. A space just inside a ``...`` delimiter is not part of the text. Ids: t part3 C3-2; m part3b (C4-1, C4-2, C4-5); f the frame. Each OLD greps once at HEAD and on the knowledge spec's build (trail).

t1 C3-2 context paragraph (gap 10; F4). OLD `` `product` no list; no craft page whole (POINTER below); `` NEW `` `product` no list; no craft page whole (POINTER below); at a `grouped: yes` stage the group's check list is the `checks` section of `reads`, printed once: another group's live checks go by reference (their ids and the `record.py` read line) in every context but a critic's (a critic context keeps C4-2 K10: the group's list alone), every other `reads` section whole for every group (a requirement or an expectation may serve two groups; LAUNCH TEXT); ``

t2 C3-2 (gap 20). OLD ``knowledge values with `absent_means` printed (C3-6);`` NEW ``knowledge values printed (C3-6): one line per `knowledge-keys.yaml` row whose `readers` cell names `context.py` or `every tool`, in that table's order, `<key>: ` and then the bytes `knowledge.py get <key>` prints (the value with its source, or `default: <v> (absent_means: ...)`; its one reader); `caps` only in A1's caps line (LAUNCH TEXT); a key no row names is never printed (an entry reaches the agent in the block below); `get` refused -> `<key>: unreadable: <its refusal>`, the launch goes on;``

t3 C3-2 (gap 15). OLD ``per result kind the form taken (`word:<answer id>|project:<path>|default`), the facts path (`docs_build.py facts`, C3-5) and the destination (keys `docs_place`, `evidence_place`, `accept_target`),`` NEW ``per result kind -- each C3-5 document whose `when` is this stage and whose `required` holds for the launch's work, to the performer (at `tests` the group's `manual_pass_report` when owed); each C3-7 `writes` kind the launch writes: `cases` to a `cases` launch and to the `reds` performer (A26 STAGE 5), `bugs` where the stage row's leaves hold `bugs`, `report` at `report`; `evidence` where the leaves hold it, its destination alone; no other kind (LAUNCH TEXT) -- the form taken (`word:<answer id>|project:<path>|default`), the facts path (`docs_build.py facts`, C3-5) and the destination (keys `docs_place`, `evidence_place`, `accept_target`),``

t4 C3-2 (gap 14; F6). OLD ``the change line "change: <n> hunks in <m> files; `world.py hunks` lists them", with the base used and its source (G3.5, A8);`` NEW ``the change line "change: <n> hunks in <m> files; `world.py hunks` lists them", with the base used and its source (G3.5, A8) as `; base <ref> (<its source>)` on that line; `change_ref` unset -> "change: no base named (`change_ref` unset)", then in a performer launch "; a change you find: `knowledge.py set change_ref --value <ref> --source found:<how> --by <agent:role>`, then `world.py hunks` lists it", and "; the plan's attempt: <its words>" when `diff_hunks` holds `empty: no_change_given`; `world.py hunks` refused or printing `unknown: <why>` (no VCS) -> "change: unknown: <why>", never a count (LAUNCH TEXT);``

t5 C3-2 (gap 16; F2, F13). OLD ``Prints `start_load_bytes: <n>`; journaled by C4-1 (AR-11).`` NEW ``Prints to its stdout, and nothing else there (the launching code parses it; RULES Contracts between code and roles), the line `start_load_bytes: <n>`, n the bytes of the context file it wrote (the project's rows and entries inside: an upper bound of RULES' factory-text load), and over the window the `over window` line below; neither line is in the context file; the launching code journals both on the launch's journal event (`run_stage.py`, C4-1; `critic.py`, C4-2; AR-11); `--free` prints its text to stdout and no such line (no launch journals it).``

t6 C3-2 new bullet (gaps 7, 9, 13; F7, F8, F9). OLD ``- Keep sources and other permitted record sections reachable by reference.`` NEW: this bullet, then that line unchanged on the next line: ``- LAUNCH TEXT (forge/specs/20261212-launch-text-form-spec.md; L-415PKP, W-514PKP): each line the `context.py` paragraph above names has one form, a `context.py` constant with its `<...>` filled from data, printed by one function used by every context, `--free` (FREE PATH) and the agent-led brief (C4-1) alike; the card that owns a line's content (A1, A2, A10, A12, C3-5, C3-6, C3-7) changes the content, never the form. Goal header (K15), one line each: `manifesto goal: <manifesto_goal>`, `story goal (<row id>): <goal>`, `stage outcome: <outcome>`. Assignment: the row's text alone. Stage row: `stage: <id> (<name>)`, then `<field>: <values, comma-joined>` per frame 2b field the row holds other than `id`, `name` and `outcome`, in frame 2b order, its `exit` ids one line per 2c `when` (`exit:`, `after_critic:`). Caps (A1): `caps (<kind> at <stage>): ` and one clause per cap, `<cap> <value> <unit> (<how measured>)`, `; `-joined; then `at <n> %: <what A1 says>; at 100 %: <what the cut keeps>`; then `a run made by another tool: <A1's road>`. Write scope (A2, A12): `write scope (<kind> at <stage>, tools <the A12 row>): you may write under <each root>; project places: <each place, or none>; any other write is refused, door "<A12's door>"`. Person keys (A10 (3)): `only the person's word sets: <each key or field whose source_must_be is person>; outside the granted roots also: <each person_outside_roots key>`. Key values: as above. Result kinds: `result <kind>: form <word:<answer id>|project:<path>|default>; facts <command, or none>; destination <place>` (`evidence`, and `manual_pass_report` in a `report` context: its destination alone). Chat: `chat_language: <lang>`. In a launch, `you write as: <FACTORY_AGENT>:<FACTORY_KIND>` (every `--by`). Tool lines: `<command>  (<what it is for>)`, one per tool in this paragraph's order, every command as an agent runs it, `factory <tool> ...` (frame: invocation, C1-8), never `<tool>.py`; where no launch env puts the executable first on `PATH` (`--free`, the agent-led brief), one line before them: `factory = <the executable's path from the project root, C4-15 Command>`. Every other line is its constant as quoted in this card, each `<tool>.py` in it printed `factory <tool>`; a value holding a fence marker is escaped as A10 says; every path as the resolver prints it (C4-15).``

t7 C3-2 new bullet after the table (gap 17). OLD ``- The `exit` column is the one source of where a rule falls DUE (N1):`` NEW: this bullet, then that line unchanged on the next line: ``- `name` per row (frame 2b; the person's words for the stage, printed in the stage line (LAUNCH TEXT) and wherever a text for her names a stage, as the `dead_end` question, C4-1): `sources` sources and requirements; `product` product look; `plan` test plan; `tests` tests; `reds` failure analysis; `report` test report; `onboard` project onboarding.``

t8 C3-2 keys (F4, F7). OLD ``a launch env -> refused with its door, no context printed.`` NEW: OLD + `` K18 LAUNCH TEXT: in a `tests` group context, its relaunch, a critic context, `--free` and the agent-led brief each line LAUNCH TEXT names equals its constant with its fields filled; the stage line holds `<id> (<name>)` and the `exit` ids split by `when`; every tool line starts `factory `, no printed line names a factory tool as `<tool>.py`, and the `factory =` line stands only where no launch env sets `PATH`; a launch context holds the line `you write as: <FACTORY_AGENT>:<FACTORY_KIND>` filled with its env's bytes; at a grouped stage every non-critic context's `checks` section is the group's list once, another group's check by id with the read line; the key lines are exactly the rows whose `readers` name `context.py` or `every tool`, each byte-equal to `knowledge.py get`; result lines {a `tests` group with a manual check -> `manual_pass_report` and `evidence`; with none -> no `manual_pass_report`; a `cases` launch -> `cases` alone; a `report` context -> `report` and the `manual_pass_report` destination (K11)}; the change line {base set, `change_ref` unset with and without `empty: no_change_given`, `unknown: no VCS`}; stdout holds `start_load_bytes:` (and `over window` when over) and nothing else, the context file neither.``

t9 C3-2 test (F4, F7). OLD ``| W-521PKP, L-421PKP;`` NEW ``| W-521PKP, L-421PKP; launch text {each line's form in a group, a relaunch, a critic context, `--free` and the brief; the `exit` ids split by `when`; `factory <tool>` lines and the `factory =` line; a grouped `checks` once outside a critic context; key lines by `readers`; result kinds per launch; the change line's three forms; stdout the load lines alone; the `you write as` line} (K18) | W-514PKP, L-415PKP;``

m1 part3b C4-1 Delivers env (gap 18). OLD `` `FACTORY_KIND`: the launch's kind, its row of A1's `launches.yaml`;`` NEW: OLD + `` `FACTORY_AGENT`: the bytes of `FACTORY_ATTEMPT`, and the launch's `role` (frame 2a `launches`; `launch_line`'s `role`) its kind, so a row written under it has `by` `<attempt>:<kind>` (one counter, no second id; C3-2 LAUNCH TEXT);``

m2 C4-1 launch chain (gap 16). OLD ``Launch: `context.py` -> `world.py snapshot` `` NEW ``Launch: `context.py` (its stdout lines `start_load_bytes` and, over the window, `over window` carried on the launch's journal event, C3-2) -> `world.py snapshot` ``

m3 C4-1 agent-led brief (gap 7, one printer; F5). OLD ``the applicable caps and the write scope,`` NEW ``the applicable caps and the write scope (by C3-2 LAUNCH TEXT's printers, as every context prints them),``

m4 C4-5 Delivers profile (gap 18; F3). OLD ``launch line template, `context_window_bytes`,`` NEW ``launch line template (`launch_line`: the argv as a list of strings with the placeholders `{model}`, `{role}` (the launch's kind), `{tools}` (A12's rendering of the launch's tools row), `{turn_cap}` (standing alone as an element: the profile's `turn_cap_arg`, a list of argv elements with `{n}` for A1's turn cap (claude-code: `--max-turns`, `{n}`), spliced there; `unknown` -> nothing spliced, A1's wall cap alone) and, when `prompt_via` is `arg`, `{prompt}`; `prompt_via`: `stdin` (the context file's bytes on the process's standard input) or `arg` (those bytes as `{prompt}`), so the agent's first message is its whole launch text, never a sentence asking it to open the file; claude-code's values written at this card's build, its `launch` point PROVED by C4-13's probe before a launch uses them), `context_window_bytes`,``

m5 C4-5 keys (F3, F10). OLD ``restored, the id edit alone -> allowed.`` NEW: OLD + `` K7 LAUNCH LINE: `launch_line` fills every placeholder of a fixture profile's template; `turn_cap_arg` `unknown` -> no element, no empty argument; `prompt_via: stdin` -> the process reads the context file's bytes, byte-equal, on stdin; `arg` -> they are the `{prompt}` argument; no `prompt_via`, or `arg` with no `{prompt}` -> the profile refused at load naming the field; `stdin` with a `{prompt}` -> refused at load naming the field.``

m6 C4-5 test (F3, F10). OLD ``| L-161JGZ, D-41.`` NEW ``| L-161JGZ, D-41; launch line {placeholders filled, `stdin`, `arg`, a missing `prompt_via` or `{prompt}` refused at load, `stdin` with a `{prompt}` refused at load, `turn_cap_arg` `unknown` with no element} (K7) | W-514PKP, L-415PKP; hook commands {claude-code: the printed command is `"$CLAUDE_PROJECT_DIR/` plus the installed executable's relative path, the same bytes from a second checkout place, started by a hook fired from `proj/src`; an empty `command_root`: the quoted absolute path} | C1-8.``

m7 C4-1 Delivers env (gap 9; F1, C1-8 verbatim). OLD ``the write scope by kind: A12) -> journal event`` NEW ``the write scope by kind: A12) and the folder of the running executable (the resolver's `Executable`, C4-15: links resolved; absolute in the launch env only, never stored or printed) first on `PATH`, so a launched role runs `factory <tool>` (C1-8) -> journal event``

m8 C4-1 test (gap 9; F1). OLD ``(K22) | W-482XPQ, frame 2c TRAVEL.`` NEW ``(K22) | W-482XPQ, frame 2c TRAVEL; the launch env's `PATH` starts with the running executable's folder | C1-8.``

m9 C4-1 agent-led brief tool lines (gap 7; F5). OLD ``the tool command lines (AR-8; `knowledge.py` and `collect.py path` among them as C3-2 gives them)`` NEW ``the tool command lines (AR-8; C3-2 LAUNCH TEXT's form, the `factory =` line first; `knowledge.py` and `collect.py path` among them as C3-2 gives them)``

m10 C4-2 critic launch (gaps 16, 18; F2, P31). OLD ``fresh launch via `host_adapter` with the launch env marking a critic launch (N6)`` NEW: OLD + ``(the env, `FACTORY_AGENT` and `PATH` as C4-1 gives them, and `context.py`'s load lines journaled on its launch event; C3-2 LAUNCH TEXT)``

m11 part3b C4-5 Delivers `register --print` (C1-8's hook-command sentence; r1 review R2). OLD `` `register --print` (the registration fragment;`` NEW: OLD + ``each hook command is the profile's `command_root` (claude-code: `$CLAUDE_PROJECT_DIR`, the harness's project variable) plus the installed executable's path relative to the project root (C4-15 `Command`): it starts from any working folder, and a clone's copy runs the clone's package; an empty `command_root`: the absolute path, written at each install (C4-14), never in a record; a closed-list character refused (C4-15); and its subcommand, in the host's form;``

m12 part3b C4-5 field list (r1 review R3). OLD `` `turn_cap_arg` (A1),`` NEW `` `turn_cap_arg` (A1 reads it; its argv form: `launch_line` above),``

f1 frame, the invocation sentence (gap 9). OLD ``a card's `python -B factory/tools/<x>.py` reads so.`` NEW ``a card's `python -B factory/tools/<x>.py` reads so, and so does `<x>.py` in any text a card gives to be printed or shown (a context line, a constant, a door, a brief): it is printed `factory <x> ...`, the form an agent runs (C1-8 puts the executable first on a launch's `PATH`; where no launch env does, C3-2 LAUNCH TEXT prints its path once).``

f2 frame 2b (gap 13). OLD `` `exit` (rule ids; due from the first, 2c),`` NEW `` `exit` (rule ids due at this stage in both phases: each rule's 2c row `when` says `exit` or `after_critic`, so no `after_critic` field; C3-2's table and its printed stage line show them split; due from the first, 2c),``

f3 frame 2b (gap 17). OLD `` `id`, `name`, `outcome` (short instruction`` NEW `` `id`, `name` (the person's words for the stage, C3-2), `outcome` (short instruction``

## E. Acceptance keys

td-1/witness.py: `present` case-insensitive, `gone` exact. No factory/ file is keyed: none changes (DoD `git diff --stat`).

```json
{
"forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": [
    "at a `grouped: yes` stage the group's check list is the `checks` section of `reads`, printed once",
    "in every context but a critic's (a critic context keeps C4-2 K10: the group's list alone)",
    "knowledge values printed (C3-6): one line per `knowledge-keys.yaml` row whose `readers` cell names `context.py` or `every tool`",
    "`<key>: unreadable: <its refusal>`",
    "per result kind -- each C3-5 document whose `when` is this stage",
    "`cases` to a `cases` launch and to the `reds` performer",
    "\"change: no base named (`change_ref` unset)\"",
    "`knowledge.py set change_ref --value <ref> --source found:<how> --by <agent:role>`",
    "\"change: unknown: <why>\", never a count",
    "Prints to its stdout, and nothing else there",
    "an upper bound of RULES' factory-text load",
    "the launching code journals both on the launch's journal event (`run_stage.py`, C4-1; `critic.py`, C4-2; AR-11)",
    "- LAUNCH TEXT (forge/specs/20261212-launch-text-form-spec.md; L-415PKP, W-514PKP)",
    "`manifesto goal: <manifesto_goal>`",
    "`stage: <id> (<name>)`",
    "per frame 2b field the row holds other than `id`, `name` and `outcome`",
    "its `exit` ids one line per 2c `when` (`exit:`, `after_critic:`)",
    "(`evidence`, and `manual_pass_report` in a `report` context: its destination alone)",
    "In a launch, `you write as: <FACTORY_AGENT>:<FACTORY_KIND>` (every `--by`)",
    "`factory = <the executable's path from the project root, C4-15 Command>`",
    "never `<tool>.py`",
    "- `name` per row (frame 2b; the person's words for the stage",
    "`reds` failure analysis",
    "K18 LAUNCH TEXT:",
    "a launch context holds the line `you write as: <FACTORY_AGENT>:<FACTORY_KIND>` filled",
    "at a grouped stage every non-critic context's `checks` section",
    "the `you write as` line} (K18) | W-514PKP, L-415PKP;",
    "- Keep sources and other permitted record sections reachable by reference.",
    "- The `exit` column is the one source of where a rule falls DUE (N1):"
  ],
  "gone": [
    "knowledge values with `absent_means` printed (C3-6);",
    "per result kind the form taken",
    "Prints `start_load_bytes: <n>`; journaled by C4-1 (AR-11)."
  ]
},
"forge/specs/20261125-forge2-light-factory-spec-part3b.md": {
  "present": [
    "`FACTORY_AGENT`: the bytes of `FACTORY_ATTEMPT`",
    "so a row written under it has `by` `<attempt>:<kind>`",
    "Launch: `context.py` (its stdout lines `start_load_bytes` and, over the window, `over window`",
    "the applicable caps and the write scope (by C3-2 LAUNCH TEXT's printers, as every context prints them),",
    "`prompt_via`: `stdin` (the context file's bytes on the process's standard input)",
    "never a sentence asking it to open the file",
    "the profile's `turn_cap_arg`, a list of argv elements",
    "K7 LAUNCH LINE:",
    "`turn_cap_arg` `unknown` -> no element, no empty argument",
    "`stdin` with a `{prompt}` -> refused at load naming the field",
    "launch line {placeholders filled, `stdin`, `arg`",
    "first on `PATH`, so a launched role runs `factory <tool>`",
    "the launch env's `PATH` starts with",
    "the tool command lines (AR-8; C3-2 LAUNCH TEXT's form, the `factory =` line first;",
    "marking a critic launch (N6) (the env, `FACTORY_AGENT` and `PATH` as C4-1 gives them",
    "each hook command is the profile's `command_root`",
    "hook commands {claude-code: the printed command is",
    "`turn_cap_arg` (A1 reads it; its argv form: `launch_line` above),"
  ],
  "gone": [
    "Launch: `context.py` -> `world.py snapshot`",
    "launch line template, `context_window_bytes`,",
    "the applicable caps and the write scope,",
    "the tool command lines (AR-8; `knowledge.py`",
    "| L-161JGZ, D-41."
  ]
},
"forge/specs/20261125-forge2-light-factory-spec.md": {
  "present": [
    "and so does `<x>.py` in any text a card gives to be printed or shown",
    "where no launch env does, C3-2 LAUNCH TEXT prints its path once",
    "so no `after_critic` field",
    "`name` (the person's words for the stage, C3-2)"
  ],
  "gone": [
    "`exit` (rule ids; due from the first, 2c),"
  ]
}
}
```

## 4. Readers

Files changed: part3 (C3-2), part3b (C4-1, C4-2, C4-5), the frame spec (2b, the invocation sentence). New: this spec. No readers list was attached to the brief; the search is the designer's, Grep over `dispatch.py::READER_ROOTS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`) less `RECORDS` (`forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`), glob `{forge,factory,.claude,measure/tools,.github}/** CLAUDE.md AGENTS.md`.

- Pattern `(?i)spec-part3\.md|spec-part3b\.md|light-factory-spec\.md`: 285 lines in 122 files; outside RECORDS and forge/archive: forge/FACTORY.md 2 lines (a frame link in Russian prose; a C4-6 heading anchor): unchanged, no heading edited; forge/refs.json 1 (the frame's legacy row): unchanged, refs check in the DoD; forge/tests/test_serve.py 1 (writes its own fixture `x-light-factory-spec.md`): unchanged, not a reader; forge/worklist-rows.yaml 3 lines (source paths): unchanged.
- Pattern `(?i)start_load_bytes|launch line template|FACTORY_AGENT|prompt_via|context\.py|world\.py hunks`: 672 lines in 185 files; outside RECORDS and archive: forge/mechanisms.json 1 line (the craft-pages row's "printed in every launch by context.py"): unchanged, still true. The `context.py` hit is the positive control of the same search.
- r1 pattern `(?i)turn_cap_arg|FACTORY_AGENT|you write as|first on `PATH`|marking a critic launch` over the repo (Grep, count): 46 occurrences in 19 files; outside RECORDS, forge/archive and measure/runs (not a reader root): 0. Positive control: the same search hits part3b (2) and part2 (1).
- factory/: Glob `factory/**/*` 24 files, no tools, hooks or `cmd`: no built reader of any changed text. Pattern `(?i)[a-z_]+\.py\b` over factory/craft: 3 hits, all product file names in examples (bug.md, impact-analysis.md), none a factory tool: no page text changes under f1.
- Unbuilt readers, in their cards: `context.py` and `rows.py` (C3-2: t1-t9), `run_stage.py` (C4-1: m1-m3, m7-m9), `critic.py` (C4-2: m10 -- it now takes C4-1's env, `FACTORY_AGENT`, `PATH` and journals the load lines; changes in N1), `host_adapter.py` `launch_line` and C4-13's probe (C4-5: m4-m6; C4-13 unchanged, it launches by the template), A12 (tools rendered into `{tools}`: unchanged), A1 (its turn cap into `turn_cap_arg`'s `{n}`; its line "the host's configured turn argument": unchanged, now the profile's `turn_cap_arg`), `ask.py` `dead_end` text (reads `name`: values now exist), `record.py` and `observe.py` (`by`, `agent`: the value form now defined), `record.py add` and `knowledge.py set`/`add` `--by` (C3-6; the knowledge spec's k4 adds `[--area]`): unchanged, t6's `you write as` line feeds them.
- Texts naming the changed fields: part3b C4-5 field list "`turn_cap_arg` (A1)": unchanged (A1 gives the cap, m4 the argv form); part4 axis-8 line "unknown value -> wall cap only": unchanged, m4 agrees; C4-15 `Executable()` (part3b): unchanged, cited by m7; C4-2 K10: unchanged, t1 and K18 defer to it; part2 C1-8's amend: unchanged, its C4-1 sentence now written by m7, m8 (its C4-5 hook-command sentence written by m11, m6).
- Sibling specs: the knowledge spec lands first (K2): its passages are disjoint from t1-t9 (t2 stops before the fenced block) and its b1, b2 from m3, m7-m9 (b1 is the brief's knowledge clause after m9's OLD); the arms spec's C4-1 b1 is the agent-path causes clause before "and the brief printed", disjoint from m3 and m9 (its r1 trail says so); no wave spec holds a C4-2 pair (the Lead's check, rulings); the page specs write C3-2 set cells (table lines): no OLD here is a table line; the comparison spec edits C4-7: disjoint from C4-1, C4-2, C4-5; the stand-substitution spec edits A9, A29, C4-6: disjoint.
- Records: the hand walk (measure/runs) stays a record; N3 writes a new one.
- Blind spots: transitive -- refs.py scans the NEW texts (ids listed in the DoD), witness.py reads only E; a built path or name -- none built (above); a pinned VALUE -- `K18` is new in C3-2 (C3-1 and C3-3 have card-local K18s, not changed), `K7` is new in C4-5, `FACTORY_ATTEMPT`'s form unchanged, `stage_start_load` stays `null`; a short stem -- `name` searched with its backticks in the frame: 1 line (2b); prose out of scope -- FACTORY.md does not describe the line forms (the second pattern: 0 lines there); stale base -- the review measured origin/main an ancestor of HEAD with the three card files byte-equal; now: environment check is outside this role's tools -- a tier with Bash is needed.

## 5. Forks (ruled by the Lead: all (a); kept as the record of the options)

- Q1 Owns past K1. Gaps 9, 13, 17, 18 need the frame (invocation sentence, 2b) and C4-1 (env, launch chain, brief clause); K1 names C3-2's passages, the rows, the launch template (C4-5) and printed keys. (a) this spec owns them (no other wave spec does; one node, one PR). Ruled; widened after the r0 review by the C4-2 critic-launch clause (m10, F2). (b) `for the Lead:` lines and gaps 9, 13, 17, 18 stay open until another node.
- Q2 Home of the line forms (gap 7). (a) `context.py` constants quoted in C3-2 LAUNCH TEXT, as the TRAVEL and common knowledge lines already are. Ruled: one kind of home. (b) a data file `factory/data/launch-text.yaml` (editable without code; a new mechanism row, a reader, and the existing constants moved too or two homes).
- Q3 Tool form (gap 9). (a) the frame rule: every printed `<x>.py` prints `factory <x>`; one `factory =` path line where no launch env sets `PATH`; C1-8's pending C4-1 `PATH` sentence: m7, m8 write it (ruling Q3). Ruled. (b) the executable's relative path in every tool line (no `PATH` reliance; long lines; K16 and K17 byte-equality across a launch and `--free` holds only if launches print it too). (c) keep `<x>.py` (no such file in the Go build: every command fails).
- Q4 Grouped `reads` (gap 10). (a) the group's `checks` once, other groups' by reference in every context but a critic's (a critic context by C4-2 K10), the rest whole. Ruled. (b) every section filtered to the group's trail (less text; a requirement serving two groups may be lost). (c) unchanged (`checks` twice).
- Q5 `after_critic` (gap 13). (a) no 2b field; the 2c `when` splits `exit`. Ruled: one home of a rule's phase. (b) a 2b `after_critic` field (two homes that can disagree; W1 would need a check).
- Q6 `name` (gap 17). (a) values in C3-2 as t7 lists. Ruled. (b) drop `name`; a text for the person names the stage by its `outcome`. (c) `name` = `id` (the person reads "reds").
- Q7 Prompt hand-over (gap 18). (a) the whole text as the first message, `prompt_via` `stdin|arg`. Ruled: the agent cannot skip it; one profile field for every harness. (b) a short prompt naming the file (one more read turn; the text may go unread).
- Q8 `role` and the agent id (gap 18). (a) `role` = the launch kind, `FACTORY_AGENT` = the attempt's bytes, told to the agent by the `you write as` line. Ruled: one counter. (b) the profile maps each kind to a harness role name, and the agent id is `<stage>-<group>-<n>` (a second form of one count).
- Q9 Printed keys (gap 20). (a) by C3-6 `readers` naming `context.py` or `every tool`, `knowledge.py get` bytes; `caps` in A1's line; `mock_base` via the `for knowledge spec` line (F12: open with that node). Ruled. (b) a key list in C3-2 (a second home beside C3-6).
- Q10 Result kinds (gap 15; narrows). (a) derived per launch from C3-5, C3-7 and the stage row's leaves. Ruled. (b) every kind in every context (simple; noise, and a case author told a report's destination).
- Q11 Load line (gap 16). (a) stdout alone, n = the context file's bytes (an upper bound of the factory-text load, F13). Ruled (RULES Contracts). (b) the line inside the file as well (the agent pays for a number it does not use; byte-equality across contexts breaks).

## 6. Small choices closed by the designer

- Labels (`manifesto goal:`, `story goal (<row id>):`, `stage outcome:`, `caps (...)`, `write scope (...)`, `only the person's word sets:`, `result <kind>:`) follow the hand walk's renderings, so the walk reads as before.
- The assignment row prints with no label (it opens "You are ...").
- Key lines in C3-6 table order; tool lines in the C3-2 paragraph's order.
- n of `start_load_bytes` counts the context file only; a harness's own role text is outside (RULES: a project's or harness's own texts stand outside the factory's sum).
- The `factory =` line form, and its place right before the tool lines.
- Stage names: plain English nouns, no stage numbers (the numbering rule of person texts stays with its page).
- Pair ids t, m, f carry no card-id form (refs.py); r1's new part3b pairs are m7-m10 (the review's c1 is m10, F5's m9 kept), as lt/apply.py reads only t, m, f prefixes.
- F4's clause sits right after the by-reference clause, with "in every context but a critic's", so the scope reads where the rule is.
- F6's command carries `--by <agent:role>`, as C3-6's `set` requires it (the review's text lacked it; F7's line gives its value).
- F7's line sits after the chat line, before the tool lines it serves; its K18 clause names a launch context (a group, a relaunch, a critic).
- m6's test row carries F3's and F10's edges beside K7 (the class of the K7 change).

## 7. Reading trail

r1 (t-10209PKP). Read: the review whole; the rulings from "Doc-only wave seams" to the end (incl. "Launch-text form spec, after the r0 review"); lt/apply.py (pair regex `^([tmf]\d+) .*? OLD`, the three NEW forms) and td-1/witness.py (first ```json after the E heading); part3b C4-1 Delivers line whole, the C4-2 critic-launch clause, C4-2 K10 (keys and test row), the C4-5 field list line (`turn_cap_arg`), C4-15 `Executable()`; part4 A1 turn line and axis-8 line; part2 C1-8's `PATH` sentence; part3 C3-6 `set` form (`--by` required) and the C3-2 line holding t1-t5; the knowledge spec's pair list (r0, no r1 block yet) and the arms spec's r1 trail.
Greps (Grep on the working tree, taken as HEAD: estimate, not verified): the four new OLDs in part3b (`-o`): m7 line 1 hit, m8 1, m9 1, m10 1; the unchanged m4, m5, m6 OLDs: 1 each; `mock_base` in the knowledge spec: 0 (control `knowledge_given`: 1, same tool and flags); the new OLD phrases over the 20261212 specs: no pair of another spec holds them (the arms spec names "applicable caps and the write scope" only in its trail); `` `Executable` `` in part3b 0, in part2 1 (C1-8); `Executable` in part3b C4-15 `Executable()` present; `turn_cap_arg|configured turn argument` over the card files: 3 (part3b field list, part4 axis 8, part4 A1).
Not run (no shell): lt/apply.py on the stacked build, the witness on it and on HEAD, refs.py, `wc -c` of this file (estimate about 45 KB whole, past the 40,000 B draft cap as the knowledge spec r0 was, since nothing here may be trimmed; the r1 section about 3.5 KB, under 40,000 B on its own as the dispatch's edge asks: estimate, not verified). The Lead runs: kn/apply.py then `python3 -I lt/apply.py <tree> forge/specs/20261212-launch-text-form-spec.md` (expect "applied 22"), `python3 -I td-1/witness.py <tree> <abs spec>` (PASS) and on the repo (FAIL), `python -B forge/tools/refs.py --root <tree> check`, `wc -c`.
r0 (t-10203PKP). Read: the pointer spec (whole), its part3 edits spec (whole), the hand walk (whole), the plan (whole), the rulings file (whole), assignments.yaml (whole), factory/RULES.md (whole), the comparison spec (whole, form), td-1/witness.py and build.py head; part3 C3-2 (whole), C3-5 Delivers and table, C3-6 Delivers and key table, C3-7 Delivers; part3b C4-1 Delivers through test, C4-5 whole; part2 C1-8; part4-2 A8 (G3.5) and A10's `context.py` lines; part4 A1, A2 lines naming `context.py`; frame: invocation sentence, 2a `launches` row and `by`, 2b, 2c gate fields, 2f attempt, section 1 invariants and variety walk; dispatch.py READER_ROOTS, RECORDS; critic.md readers line.
Greps r0 (counts, one hit each unless said): every OLD of section 3 at HEAD -- part3 t1-t5 (one line), t6, t7, t8, t9; part3b m1-m3 (one line), m4, m5, m6; frame f1, f2, f3: 1 each. `LAUNCH TEXT` case-insensitive in part3 and the frame: 0 (K18 hits in part3 are C3-1's and C3-3's); `first on \`PATH\`|factory <tool>\`` in part3b: 0 (C1-8's sentence not applied; positive control: the same file gave `launch line template` 1). `name` readers: "route's words" in the frame and C4-1 (the `dead_end` text). `role`: undefined in A1 (Grep 0) and the frame ("as the launch's env and line give them").
Witness r0: the Lead's and the review's build: 18 pairs applied on HEAD and on the knowledge spec r0, PASS there, FAIL on HEAD (38 lines).
