# Spec: launch-text gaps r2 -- the hand walk r2 and the r3 assembly residuals (L-415PKP; t-10219PKP r0)

Intent: close the gaps the walk r2 (measure/runs/20261212-l10-tests-stage-prompt-r2/prompt.md section 5: N1-N12, N14) and the r3 assembly (measure/runs/20261212-three-modes-hand-assembly/r3-story.md section 8: B1 = N7, B2, B3) found after the three doc-only specs landed (main 1a3d6c87), each by the smallest wording or form line in its card, so a re-walk of text C (agent-led brief) passes the launch-text spec's N3 line and texts A and B carry no residual N2, N3, N14 (the Lead's accept ruling on t-10217PKP: same-class residuals are open gaps). Base: forge/specs/20261212-launch-text-form-spec.md (form of section 3, E, apply rules) and forge/specs/20261212-knowledge-area-spec.md, landed, not edited. English ASCII, LF.

designer: this file (r0, t-10219PKP; for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (spec draft, an action with its carrier).

## Revision r0.1 (the Lead, after the plan review fit_with_fixes, forge/specs/reviews/20261212-launch-text-gaps-r2-review.md)

- finding 1 -> t42: K14's `-> <v>` names the selected value, its bytes are K17's form.
- finding 2 -> t21, t22: every verb but `init` takes its story from `FACTORY_STORY`, refusal and door named; the superseded-then-staled chain has a form and a K19 clause.
- finding 3 -> t38: K19 split: `set`, `add`, `stale` in every text but a critic launch's; the found-change tail in every launch but a critic's.
- finding 4 -> t40: `bugs` at `tests` dropped from the K19 row (K18 checks it).
- finding 5 -> t44: OLD and NEW run through `with ... under this card's source rules`; NEW names `set`, `add` and `stale`.
- finding 6 -> t37: with a live goal the request prints after the story goal line.
- variety -> m24: the agent sets the variable its shell's way.

## Revision r0

- First draft. Pairs implement each fork's recommended option; a fork ruled otherwise drops or rewrites the pairs it names (section 5).

## 1. Scope, nodes, invariants, variety

Goal. Every gap below ends as closed by pair, fork (pairs written for the recommendation) or dropped with its reason. No factory/ byte, no data file, no code; the cards take OLD/NEW pairs a builder applies later.

Nodes (named B, W, R, so they never read as the walk's gap ids N<n>; disjoint owns; paths from /home/user/Forge2-for-QAFactory; OLDs quote HEAD 1a3d6c87 as the working tree holds it):
- B spec edits (builder). owns: forge/specs/20261125-forge2-light-factory-spec-part3.md (t21-t44: C3-1, C3-2, C3-3, C3-6), forge/specs/20261125-forge2-light-factory-spec-part3b.md (m21-m24: C4-1).
- W witness (critic): /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged, `python3 -I <witness.py> <scratch root> <abs path of this spec>` PASS on the scratch build, FAIL on HEAD; the pairs applied by /tmp/claude-0/s/677096537136/scratchpad/l415-1/lt/apply.py (prefixes t, m; forms `NEW`, `NEW: OLD + `), expected "applied 28".
- R re-walk r3 (an action; producer: the Lead's designer dispatch, as the walk r2 was): texts A, B, C walked again on the build; pass: text C meets the launch-text spec's pass line (its node N3); texts A and B show no N2, N3, N14 residual (section 2 maps each to its pairs).

DoD (B): each OLD hits once before (`grep -cF` on HEAD), each NEW once after; witness PASS over E; `python -B forge/tools/refs.py check` green (NEW texts cite A1, A12, A26, A28, C2-1, C3-1, C3-2, C3-6, C4-1, C4-2, C4-5, L-415PKP); `git diff --stat` shows only the two card files; no factory/ byte changed; commit text read for Cyrillic.

test: (strongest first) td-1/witness.py over E | this spec E; `python -B forge/tools/refs.py check` | B13; the re-walk r3 (R) | plan success 1. Built behaviour: C3-1 K19 SHOW, C3-2 K18/K19, C3-6 K17 GET FORM in their cards' tables, built with `record.py`, `context.py`, `knowledge.py`, `run_stage.py`.

Invariants touched (frame section 1, factory/RULES.md) -> how kept -> change check:
- AR-8 (context hands everything, forbids nothing): a row given by reference names a command that reads it (`record.py show`) -> t21, t36, K19 SHOW.
- AR-13 (one reader of the record): `show` reads through `load`, so liveness is the library's, never the agent's -> t21.
- P31 one road: one printer for contexts, `--free` and the brief (the `you write as` line, caps, write scope, stage block); one story road for every tool on the brief, the env as in a launch -> t29, t31-t33, t36, m22, m24.
- AR-11 (start load one number): the brief prints no load line, as `--free` -> t27.
- RULES Identity and evidence: the `--by` value with no launch env is told, never guessed -> t29, t33, m22.
- RULES Writing factory code (terse text every run pays): one short purpose constant per tool line (about 8 constants, under 100 B each: estimate, not verified) -> t34.
- RULES Changing the factory: no factory/ byte here.

Checks added or altered (owner, class): C3-1 K19 SHOW (data; shape, presence); C3-2 K18 result lines (data; presence) and K19 LAUNCH TEXT R2 (data; shape, presence); C3-6 K17 GET FORM (data; shape); C3-3 `debt` words (judgment: the plan critic reads them at build, accepted by the Lead; class judgment, P27). No safety check changes: the brief's write-scope line tells A12's existing rule; hooks unchanged.

Direction of error. `record.py` gains a read verb and `knowledge.py get` a fixed print (more consequential: an agent acts on them). `show` errs toward naming: a superseded or stale id is named with its live row or why, never shown as live. The brief's story env errs toward the common value: AREAS selects an area row only after G1.P closed `answered` (C3-6). Adversarial inputs: `show` of another story's id -> `no such row` (the record is the story's); `FACTORY_STORY=<another story>` on the brief -> that story's rows and area values read, no right gained (an area widens no right, C3-6 AREAS; writes keep their gates, C3-1 N6); `FACTORY_STORY=nosuch` -> no record, `record.py` refused with its door, `knowledge get` the common value; a key value holding a newline -> printed as stored inside `<value> (source: ...)` (the fence rule of A10 unchanged).

Variety walk (frame section 1):
- axis 6: held by key|table -- a `cases` result line names the case files' folder (frame 2a `path` default or a `project:<path>` form); road unchanged.
- axis 8: held by role -- the brief exists where the harness cannot launch; its caps line names none measured and the harness's own limits.
- axis 11: held by table -- another group's checks by reference with `record.py show`; no group split.
- axis 13: held by key -- `knowledge.yaml` absent -> `get` prints the `default:` form, unchanged.
- axes 1-5, 7, 9, 10, 12: variety: none -- package text, one form for every project (P31).

project differs: line forms, purpose constants, the `session` value -> n/a -- package-internal; key values and case folders -> the project's own by their keys and forms (C3-6, frame 2a); caps on the brief -> the harness's own limits.
free agent: no -- a free agent runs commands that exist and knows whom it writes as; this gives the brief and `--free` the same (a runnable read line, the `--by` value, one story road).

Contradictions in the brief:
- non-goal "no new mechanism" vs N2: no `record.py` verb reads a row (the Lead's Grep 0) -> F2.
- walk N1 "X4, G4.2: none named": X4's predicate is `no_unresolved` (A26, part6: `no_stale` renamed), G4.2's is `result_per_obligation` (C3-3: "G4.2, G6.2: a result counts as `result_per_obligation` counts it") -> that half dropped.
- r3 B3 recommends a `get --story` flag; the same no-story gap holds for `record.py` on the brief (C3-1 CLI names no `--story` but `init`), so one env line closes both -> F4 (b).
- C3-2 TRAVEL "none -> no block" vs C4-1 "the brief prints the TRAVEL line" -> m23 (S3).
- "one pair set per gap" vs one OLD hitting once: t25 and t29 each carry several gaps (section 2).

## 2. Gap table

| gap | outcome | pairs |
|---|---|---|
| N1 C3-3 `debt` words | closed by pair: a build value by the card's word, as C4-5's claude-code argv (F1); the predicate half dropped (contradictions above) | t24 |
| N2 read line names no command | closed by pair: `record.py show` and the by-reference line form (F2) | t21, t22, t23, t36 |
| N3 purpose words; `leaves` two parts | closed by pair: a constant per tool; `leaves: required: ...; optional: ...`, ranges one id at a time | t34, t30 |
| N4 `bugs` at `tests` vs K18 | closed by pair: K18's example follows t3's rule (A28 (d)) | t39 |
| N5 case files' folder printed nowhere | closed by pair: `; files <folder>` on the `cases` result line | t35 |
| N6 brief caps and write scope | closed by pair: agent-led forms (F3) | t31, t32 |
| N7 = r3 B1 `you write as` outside a launch | closed by pair: `you write as: session` on `--free` and the brief | t33, t29, m22 |
| N8 unconfirmed-intent words | closed by pair: the constant quoted and placed | t28, t37 |
| N9 brief goal header | closed by pair: request once, no `stage outcome:` line (S1) | t37, m21 |
| N10 `cases` launch writes | closed by pair: every launch but a critic's writes knowledge, as the common line already tells it (F5) | t25, t26, t44 |
| N11 TRAVEL on the brief | closed by pair: the one rule, none -> no block (S3) | m23 |
| N12 brief load line | closed by pair: none, as `--free` (S2) | t27 |
| N14 `get` print form | closed by pair: `<value> (source: <s>)` | t41, t42, t43 |
| B2 `stale` printed nowhere | closed by pair (F6) | t25, t29 |
| B3 `get` on the brief reads common | closed by pair: the story env on every brief command (F4) | m24 |
| walk C3, C9 (record path, stage block: form not given) | closed by pair: gap 7's class on the brief | t36, m21 |
| N13 | not used by the walk | -- |
| r3 B4 | dropped: fixed by the Lead (FACTORY.md), out of scope | -- |

Pass map (R). Text C: goal (N8, N9) t28, t37, m21; gap 7 (N6, C3, C9, N3) t31, t32, t36, t34; gap 18 (N7) t33, m22; gap 16 (N12) t27; N11 m23; B3 m24. Texts A and B: N2 t21, t36; N3 t30, t34; N14 t41; N4, N5, N10 t39, t35, t25.

## 3. Card edits

Form as forge/specs/20261212-launch-text-form-spec.md section 3: OLD verbatim inside one line, hitting once at HEAD; NEW replaces it ("NEW: OLD + x" is OLD, one space, x); a space just inside a ``...`` delimiter is not part of the text. Ids: t part3, m part3b, numbered from 21 so none repeats the landed t1-t9, m1-m12.

t21 C3-1 CLI (N2; F2 (a)). OLD `` `empty --section --kind --stage`; `check`.`` NEW: OLD + `` `show <ids>` (read only, through `load`; it prints rows, never `ok`): each id's live row whole, byte-equal to the record as `context.py` prints a row; a superseded id -> the line `<id>: superseded by <live id>`, then that live row; a staled id -> `<id>: stale: <why>`; an id superseded by a row later staled -> `<id>: superseded by <last id>`, then `<last id>: stale: <why>`; an unknown id -> `<id>: no such row`; exit 0, unreadable 2 (door `record.py check`); the read line of a row given by reference (C3-2 LAUNCH TEXT; L-415PKP). Every verb but `init` takes its story from `FACTORY_STORY` (the launch env, or the command's own prefix outside a launch, C4-1); none, or no record for it -> refused, door "name the story (`FACTORY_STORY=<id>`)".``

t22 C3-1 keys (N2). OLD ``A `fixed` -> absent (the latest per group).`` NEW: OLD + ``K19 SHOW (L-415PKP): CHK-5 live -> its row byte-equal to the record; CHK-5 superseded by CHK-9 -> the superseded line, then CHK-9's row; a staled row -> its stale line with its `why`; CHK-5 superseded by CHK-9, CHK-9 later staled -> `CHK-5: superseded by CHK-9`, then `CHK-9: stale: <why>`; no `FACTORY_STORY` -> refused with its door; CHK-99 -> `CHK-99: no such row`, exit 0; the record's bytes unchanged by the call; unreadable -> exit 2.``

t23 C3-1 test (N2). OLD `` `assumptions.kind` `common_logic` accepted, an unknown kind refused as C3-1's enums | D-63PKP F-2, W-489PKP;`` NEW: OLD + `` `show` {live, superseded, stale, unknown id, no write, unreadable} (K19) | L-415PKP;``

t24 C3-3 Delivers (N1; F1 (a)). OLD ``so the performer knows which debts it can close itself;`` NEW: OLD + ``each row's `debt` words are written at this card's build from frame 3's row for its id and its amending card's reading (A26 X4, A28 G5.3), in plain terms with no forge id, and read by the plan critic: they are the bytes C2-1's due line prints (LINE FORM), quoted by no card (L-415PKP);``

t25 C3-2 tool lines (B2, N10; F5, F6). OLD `` `knowledge.py get <key>`, `list [--all]`, `applicable --stage <s> --story <id>` and, in a performer launch, `set` and `add`, as C3-6 gives them;`` NEW `` `knowledge.py get <key>`, `list [--all]`, `applicable --stage <s> --story <id>` and, in every text but a critic launch's (a `cases` launch included), `set`, `add` and `stale`, as C3-6 gives them;``

t26 C3-2 change line (N10; F5). OLD ``unset)", then in a performer launch`` NEW ``unset)", then in every launch but a critic's``

t27 C3-2 load line (N12; S2). OLD `` `--free` prints its text to stdout and no such line (no launch journals it).`` NEW `` `--free` and the agent-led brief (C4-1) print their text to stdout and no such line (no launch journals them).``

t28 C3-2 goal (N8). OLD ``(the unconfirmed-intent line, its one home a `context.py` constant).`` NEW ``(the unconfirmed-intent line, its one home a `context.py` constant: "story goal: not confirmed yet -- the person's request below stands for it until she confirms what she wants checked; where it reads more than one way, write the reading you work by as an `assumptions` row (`kind: reading`)"; LAUNCH TEXT places it).``

t29 C3-2 FREE PATH (N7, B2; F6). OLD ``the tool lines needing no story (`knowledge.py get`, `list`, `applicable`, `set`, `add`; `collect.py path`, C4-9; `run_stage.py start` for a flow, C4-1).`` NEW ``the line `you write as: session` (LAUNCH TEXT; C3-6 `--by` with no launch env), then the tool lines needing no story (`knowledge.py get`, `list`, `applicable`, `set`, `add`, `stale`; `collect.py path`, C4-9; `run_stage.py start` for a flow, C4-1).``

t30 C3-2 LAUNCH TEXT stage row (N3). OLD ``per frame 2b field the row holds other than `id`, `name` and `outcome`, in frame 2b order,`` NEW: OLD + `` `leaves` in its two parts as `leaves: required: <values>; optional: <values>` and a range of ids (`G4.1-G4.4`) printed one id at a time,``

t31 C3-2 LAUNCH TEXT caps (N6; F3 (a)). OLD ``then `a run made by another tool: <A1's road>`.`` NEW: OLD + ``On the agent-led brief (no launch, so no launch kind and no clock the factory watches; A1 caps launches): `caps (agent-led): none measured by the factory here; your harness's own limits hold`.``

t32 C3-2 LAUNCH TEXT write scope (N6; F3 (a)). OLD ``any other write is refused, door "<A12's door>"`.`` NEW: OLD + ``On the agent-led brief (no launch env, no scope row: A12 judges a write by C4-5 K2's roots and live permissions rows alone): `write scope (agent-led): you may write under <each root>; outside them only what a live permissions row covers; any other write is refused where the project registered the hooks, door "<A12's door>"`.``

t33 C3-2 LAUNCH TEXT `you write as` (N7). OLD ``In a launch, `you write as: <FACTORY_AGENT>:<FACTORY_KIND>` (every `--by`).`` NEW: OLD + ``With no launch env (`--free`, the agent-led brief): `you write as: session` (C3-6 `--by`; every `--by`, `record.py`'s included).``

t34 C3-2 LAUNCH TEXT purpose words (N3). OLD ``Tool lines: `<command>  (<what it is for>)`, one per tool in this paragraph's order,`` NEW: OLD + ``each `<what it is for>` its tool's constant: record `write your rows (add, revise, stale, empty); show reads a row given by reference`; exit_check `see every debt with its doors before your return`; run_tests `run tests or any command so its run and results are recorded`; evidence `capture what a check showed, before and after, by the project's capture command`; ask `put a question or a notice to the person`; knowledge `read what the project knows; write what a later stage or story should know`; collect path `record your path when your work ends`; run_stage start `start a flow when the request fits a whole flow`;``

t35 C3-2 LAUNCH TEXT result kinds (N5). OLD ``(`evidence`, and `manual_pass_report` in a `report` context: its destination alone)`` NEW: OLD + ``and, for `cases`, `; files <folder>` before `; destination`: the folder each case file is written to (frame 2a `path`'s default `<story>/cases/`, or the place a `project:<path>` form names)``

t36 C3-2 LAUNCH TEXT record, by reference, stage block (N2, walk C3, C9). OLD ``Chat: `chat_language: <lang>`.`` NEW: OLD + ``Record line: `record: <the record file's path>` (the brief; a context with rows past the window). By reference (another group's checks; rows past the window): `<section> by reference: <ids>; read: factory record show <ids>` (the `record.py` read line, C3-1 `show`). Stage block (the agent-led brief, one per stage of its route, C4-1): the stage line and field lines as above, `outcome: <outcome>`, the performer's assignment row, its due lines, `checked by: factory exit_check --story <id> --stage <id> --when exit` (and `--when after_critic` where the row holds after_critic ids), then, where `critic` is not `none`, the critic's set line (C4-2).``

t37 C3-2 LAUNCH TEXT goal header (N8, N9; S1). OLD `` `stage outcome: <outcome>`.`` NEW: OLD + ``No live `understanding.goal`: the unconfirmed-intent line in place of the story goal line, then the request verbatim, its lines as she wrote them; the agent-led brief prints this header once, the request in it once (C4-1's request; with a live goal, after the story goal line), and no `stage outcome:` line (each stage's outcome is in its stage block).``

t38 C3-2 keys (all C3-2 pairs). OLD ``stdout holds `start_load_bytes:` (and `over window` when over) and nothing else, the context file neither.`` NEW: OLD + ``K19 LAUNCH TEXT R2 (L-415PKP): `--free` and the brief hold `you write as: session`; the brief holds the agent-led caps and write-scope lines, the goal header with the unconfirmed-intent line and the request once and no `stage outcome:` line, the record line and one stage block per stage, and its plain line names `FACTORY_STORY=<id>` on every factory command; every tool line ends with its purpose constant; the stage line prints `leaves: required: ...; optional: ...` and ids one by one; a row by reference names `factory record show <ids>`; a `cases` launch's result line names its files folder; `set`, `add`, `stale` stand in every text but a critic launch's, a `cases` launch's included; the change line's found-change tail in every launch but a critic's; neither `--free` nor the brief prints `start_load_bytes:`; with no travelling finding the brief holds no TRAVEL block.``

t39 C3-2 K18 result lines (N4). OLD ``{a `tests` group with a manual check -> `manual_pass_report` and `evidence`;`` NEW ``{a `tests` group with a manual check -> `manual_pass_report`, `evidence` and `bugs` (its leaves hold `bugs`, A28 (d));``

t40 C3-2 test (all C3-2 pairs). OLD ``(K18) | W-514PKP, L-415PKP;`` NEW: OLD + ``launch text r2 {`you write as: session` with no launch env; the brief's caps, write scope, goal header, record line, stage blocks and story env; purpose constants; `leaves` in two parts; the read line; the `cases` files folder; `stale` and a `cases` launch's writes; no load line and no empty TRAVEL block on the brief} (K19) | L-415PKP;``

t41 C3-6 CLI `get` (N14). OLD ``- `get <key> [--area <name>]` -> value with its source (the named area's, else the story's area's as AREAS selects it for the caller's story, else the common one), or `default: <v> (absent_means: ...)`.`` NEW: OLD + ``The value is printed `<value> (source: <its source>)`, with `, area: <name>` inside the brackets when an area's row gave it; a key with fields: one `<field>: <value> (source: <its source>)` clause per field holding a row, `; `-joined; these are the bytes `context.py`'s key lines print (C3-2).``

t42 C3-6 keys (N14). OLD ``a found row over a found row -> accepted; plain words rank `found`.`` NEW: OLD + ``K17 GET FORM (L-415PKP): a `commands.test` row `dotnet test` from `found:ci.yml` -> `get commands.test` prints `dotnet test (source: found:ci.yml)`; that row under `--area traders`, read for a `traders` story after its G1.P -> `dotnet test (source: found:ci.yml, area: traders)`; a key with two field rows -> two clauses, `; `-joined; no row -> the `default:` form unchanged; a `context.py` key line holds the same bytes after `<key>: `; K14's `-> <v>` names the selected value, its printed bytes are this form.``

t43 C3-6 test (N14). OLD ``get default/value, set verbatim, append on change | frame 2g;`` NEW: OLD + ``get's printed form {a value with its source, an area's row, a key with fields} (K17) | L-415PKP;``

t44 C3-6 CALLERS (N10; F5, F6). OLD ``every performer launch whose context `context.py` writes (a stage, a group, a relaunch) reads with `get`, `list`, `applicable` and writes what it found or was told with `set` and `add` under this card's source rules`` NEW ``every launch but a critic's whose context `context.py` writes (a stage, a group, a relaunch; the case author's `cases` launch included) reads with `get`, `list`, `applicable` and writes what it found or was told with `set`, `add` and `stale` under this card's source rules``

m21 C4-1 brief head (N9, walk C3). OLD ``the brief printed -- the request verbatim, the record path,`` NEW ``the brief printed -- the goal header with the request verbatim in it, once (C3-2 LAUNCH TEXT), the record path as its `record:` line,``

m22 C4-1 brief tool lines (N7). OLD ``the tool command lines (AR-8; C3-2 LAUNCH TEXT's form, the `factory =` line first; `knowledge.py` and `collect.py path` among them as C3-2 gives them)`` NEW ``the line `you write as: session` (C3-2 LAUNCH TEXT; C3-6 `--by` with no launch env), the tool command lines (AR-8; C3-2 LAUNCH TEXT's form, the `factory =` line first; `knowledge.py` and `collect.py path` among them as C3-2 gives them)``

m23 C4-1 brief TRAVEL (N11; S3). OLD ``C3-2's TRAVEL line from its one `context.py` constant (frame 2c TRAVEL:`` NEW ``C3-2's TRAVEL block by the rule every context follows (`record.travelling(story)`; none -> no block; its line from its one `context.py` constant) (frame 2c TRAVEL:``

m24 C4-1 plain line (B3; F4 (b)). OLD ``name the story on any outward command (`FACTORY_STORY=<id>`);`` NEW ``name the story on every factory command (`FACTORY_STORY=<id>`), so each tool reads this story as a launch's env gives it (`knowledge get` its area's values, C3-6 AREAS; the hook its story, C4-5 K2), the agent setting the variable its shell's way;``

## E. Acceptance keys

td-1/witness.py: `present` case-insensitive, `gone` exact. No factory/ file is keyed: none changes (DoD `git diff --stat`). The landed specs' keys these OLDs touch are kept (section 4).

```json
{
"forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": [
    "`show <ids>` (read only, through `load`; it prints rows, never `ok`)",
    "an unknown id -> `<id>: no such row`",
    "K19 SHOW (L-415PKP)",
    "`show` {live, superseded, stale, unknown id, no write, unreadable} (K19)",
    "each row's `debt` words are written at this card's build",
    "quoted by no card (L-415PKP);",
    "in every text but a critic launch's (a `cases` launch included), `set`, `add` and `stale`",
    "then in every launch but a critic's",
    "`--free` and the agent-led brief (C4-1) print their text to stdout and no such line",
    "story goal: not confirmed yet -- the person's request below stands for it",
    "the line `you write as: session` (LAUNCH TEXT; C3-6 `--by` with no launch env)",
    "`set`, `add`, `stale`; `collect.py path`, C4-9;",
    "`leaves` in its two parts as `leaves: required: <values>; optional: <values>`",
    "`caps (agent-led): none measured by the factory here; your harness's own limits hold`",
    "`write scope (agent-led): you may write under <each root>;",
    "With no launch env (`--free`, the agent-led brief): `you write as: session`",
    "each `<what it is for>` its tool's constant:",
    "show reads a row given by reference`",
    "and, for `cases`, `; files <folder>` before `; destination`",
    "Record line: `record: <the record file's path>`",
    "`<section> by reference: <ids>; read: factory record show <ids>`",
    "Stage block (the agent-led brief, one per stage of its route, C4-1)",
    "No live `understanding.goal`: the unconfirmed-intent line in place of the story goal line",
    "K19 LAUNCH TEXT R2 (L-415PKP)",
    "`manual_pass_report`, `evidence` and `bugs` (its leaves hold `bugs`, A28 (d))",
    "launch text r2 {`you write as: session` with no launch env;",
    "The value is printed `<value> (source: <its source>)`",
    "K17 GET FORM (L-415PKP)",
    "get's printed form {a value with its source, an area's row, a key with fields} (K17)",
    "every launch but a critic's whose context `context.py` writes",
    "- `get <key> [--area <name>]` -> value with its source",
    "In a launch, `you write as: <FACTORY_AGENT>:<FACTORY_KIND>` (every `--by`)",
    "(`evidence`, and `manual_pass_report` in a `report` context: its destination alone)",
    "the `you write as` line} (K18) | W-514PKP, L-415PKP;"
  ],
  "gone": [
    "and, in a performer launch, `set` and `add`, as C3-6 gives them;",
    "unset)\", then in a performer launch",
    "`--free` prints its text to stdout and no such line (no launch journals it).",
    "(the unconfirmed-intent line, its one home a `context.py` constant).",
    "`list`, `applicable`, `set`, `add`; `collect.py path`",
    "manual check -> `manual_pass_report` and `evidence`;",
    "every performer launch whose context"
  ]
},
"forge/specs/20261125-forge2-light-factory-spec-part3b.md": {
  "present": [
    "the goal header with the request verbatim in it, once (C3-2 LAUNCH TEXT)",
    "the record path as its `record:` line",
    "the line `you write as: session` (C3-2 LAUNCH TEXT; C3-6 `--by` with no launch env), the tool command lines",
    "the tool command lines (AR-8; C3-2 LAUNCH TEXT's form, the `factory =` line first;",
    "C3-2's TRAVEL block by the rule every context follows",
    "name the story on every factory command (`FACTORY_STORY=<id>`)"
  ],
  "gone": [
    "the brief printed -- the request verbatim, the record path,",
    "C3-2's TRAVEL line from its one",
    "name the story on any outward command"
  ]
}
}
```

## 4. Readers

Files changed: part3 (C3-1 CLI, keys, test; C3-2 context paragraph, FREE PATH, LAUNCH TEXT, keys, test; C3-3 Delivers; C3-6 CLI, CALLERS, keys, test), part3b (C4-1 Delivers, the brief). New: this spec. No readers list was attached to the brief; the search is the designer's, Grep over `dispatch.py::READER_ROOTS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`) less `RECORDS` (`forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`).

- Pattern `(?i)spec-part3\.md|spec-part3b\.md` over forge/ less specs/ and archive/ (count): forge/FACTORY.md 1 (a link in Russian prose): unchanged; forge/worklist-rows.yaml 2 (source paths): unchanged; owner-words.yaml 7, worklist.yaml 21: RECORDS.
- Pattern `(?i)record\.py show|you write as|knowledge\.py get|unconfirmed-intent|travelling\(|get <key>|start_load_bytes` over `{forge,factory,.claude,measure/tools,.github}/**` (count): 78 in 26 files, every one under forge/specs/ (RECORDS) or forge/archive/; outside them 0. Positive control: the same search hits part3 (9).
- factory/: Glob `factory/**/*` 24 files (RULES.md, 20 craft pages, 3 data files), no tools or hooks: no built reader of any changed text.
- forge/FACTORY.md section 7 (`stale` line, Read): unchanged (it says what `stale` does, not where it prints); section 2 (r3 B4): the Lead's, out of scope.
- Unbuilt readers, in their cards: `record.py` (C3-1: `show` new, t21-t23; changes in B); `context.py` (C3-2: every line t25-t40 prints; changes in B); `run_stage.py` (C4-1: the brief, m21-m24); `knowledge.py` (C3-6: the `get` form t41-t43; CALLERS t44 widens who is told to write, no refusal changes); `exit_check.py` and C2-1's How checked generator (read `gate-rules.yaml` `debt` words, t24: unchanged, the words' source now said); the plan critic (reads the `debt` words at build, t24: new duty, written in B); `critic.py` and a critic context (t25, t26, t44 keep it read-only: unchanged); the `outward_write` hook (C4-5 K2 reads a command naming `FACTORY_STORY=<id>`; m24 prefixes every brief command: unchanged, it records outward writes only); A1, A12 (quoted by t31, t32: unchanged), A26, A28 (cited by t24, t39: unchanged). C3-1 names no `--by` shape refusal (Grep `--by[^;]{0,60}refused|`by` [^;]{0,40}refused` 0; control `--by[^;]{0,60}` 6), so `--by session` lands on `record.py` as on `knowledge.py`.
- Sibling specs (records, landed): the launch-text spec's E present keys that these OLDs touch stay (t33, t35, t40, m22 are `OLD + ` or keep the keyed prefix; listed in E); the knowledge spec's present key "- `get <key> [--area <name>]` -> value with its source" stays (t41 `OLD + `); the free-path card-edits spec quotes t29's OLD in its own pair text, no E key holds it (Grep of E-form lines 0).
- Blind spots: transitive -- refs.py scans the NEW texts (ids in the DoD), witness.py reads only E; a built path or name -- none built (above); a pinned VALUE -- `K19` is new and card-local in C3-1 and C3-2 (C3-3 holds its own K19: lines 104, 109), `K17` new in C3-6 (card-local; C3-1 and C3-2 hold their own); `record.py show`, `you write as: session`, `knowledge.py stale`: 0 in part3 on the base (control `record.py add`: 6); a short stem -- `show` and `session` searched only in their command forms above; prose out of scope -- FACTORY.md (above); stale base -- `base 1a3d6c87 is origin/main`: environment check is outside this role's tools -- a tier with Bash is needed.

## 5. Forks (each with options; pairs implement the recommendation)

- F1 N1 `debt` words. (a) a build value by the card's word, written from frame 3's row and the amending card, read by the plan critic (t24); recommended: no second home, the walk reads it as C4-5's argv. (b) quote every row's words in C3-3 now (about 45 rows: a table beside frame 3, two homes that can disagree; a large card edit). (c) frame 3's `check` cell printed as the words (forge ids such as W-402JGZ reach the factory text). If (b) or (c): t24 drops, a new node writes them.
- F2 N2 the read line. (a) `record.py show <ids>` through `load` (t21-t23, t36); recommended: liveness is derived, never stored (frame 2a Derived), so only the one reader tells a live row; costs one CLI verb in C3-1 (the brief's non-goal "no new mechanism": the Lead decides). (b) the read line names the record file and the agent reads the rows there by id (no code; the agent derives superseded and stale itself: a second road to the record, erring toward a dead row read as live, and over the window it is the agent's own group's rows). (c) other groups' checks printed whole (no read line; reverses the landed Q4 ruling; window bytes). If (b): t21-t23 drop, t34's record constant and t36's line name the file.
- F3 N6 the brief's caps and write scope. (a) agent-led forms: caps none measured, the harness's own limits; write scope by A12's no-env clause (t31, t32); recommended: tells what is. (b) the brief prints neither line (the agent learns its write limits only from the plain line's "hooks only where the project registered them"). (c) each stage's performer caps printed as guidance (an A1 change: numbers nobody measures).
- F4 B3 the story on the brief. (a) `get --story <id>` as r3 recommends (a C3-6 flag; `record.py` on the brief keeps no story road, a sibling left open). (b) the plain line names `FACTORY_STORY=<id>` on every factory command (m24); recommended: one road for every tool, the env a launch gives, already the brief's road for outward commands; cost: the agent sets the variable its shell's way. (c) leave: the brief reads common values (a P31 split by mode).
- F5 N10 the case author's knowledge writes. (a) every launch but a critic's writes (t25, t26, t44); recommended: the common line printed to the case author already tells it to write ("in a critic launch: as a finding instead"). (b) the case author reads only: the common line gains a `cases` clause (the constant's bytes change in every context). (c) leave.
- F6 B2 `stale` in the tool lines. (a) printed beside `set` and `add` (t25, t29); recommended: the verb exists (C3-6, L-418PKP) and an entry with no successor has no other way out. (b) leave (an entry is replaced by `add --supersedes`; one with no successor stays live).

## 6. Small choices closed by the designer

- S1 the brief prints the request once, inside the goal header, and no `stage outcome:` line (N9): one text, the stage outcomes in their blocks.
- S2 the brief prints no load line (N12), as `--free`: no launch journals it (AR-11 is a launch's).
- S3 the brief's TRAVEL block follows the one rule every context follows (N11): `critic_findings` are written only under a `critic.py` launch (C3-1 N6) and none runs on this path, so the line would name findings that cannot exist; C4-1's other words kept.
- Purpose constants' wording (t34) from each tool's card sentence; `exit_check`'s as C3-2 already words it.
- The unconfirmed-intent words (t28) send a two-way reading to the existing `assumptions` `kind: reading` (C3-1), no new road.
- `get`'s form mirrors `default: <v> (absent_means: ...)`: `<value> (source: <s>)`.
- Ranges of rule ids printed one id at a time (t30), as due lines and debts name single ids.
- The `cases` files folder is a `; files` clause on the existing result line (t35), not a new line.
- Pair ids from 21 with the landed prefixes, so lt/apply.py builds them unchanged; new keys card-local.

## 7. Reading trail

Read: the walk r2 whole; r3 whole; the launch-text spec whole; lt/apply.py, kn/apply.py, td-1/witness.py; part3 C3-1 lines 17-36 (CLI, keys, test), C3-2 whole, C3-3 Delivers through test, C3-6 whole; part3b C4-1 Delivers line; part4 A1 whole; frame 2b `leaves`, 2c `debt` field, section 3 rows X1, X4, X6, G4.2, the variety walk; part2b C2-1 LINE FORM; FACTORY.md lines 239-242; critic.md readers line; dispatch.py READER_ROOTS, RECORDS.
Greps (Grep tool on the working tree, taken as HEAD 1a3d6c87: estimate, not verified): every OLD of section 3 with `-o` over its file: t21-t44 1 each in part3, m21-m24 1 each in part3b; `record\.py (read|show|get)|you write as: session|knowledge\.py stale|get <key> \[--story` 0 in part3 (control `record\.py add` 6, same call); `no_unresolved` in part6 (A26: "predicate `no_stale` renamed `no_unresolved`"); `` `session` `` in C3-6 (`--by` with no launch env); `FACTORY_STORY` in part3 (C3-6 AREAS `load(story=None)`, K14); A12 no-env clause in part4-2 ("a write is judged by C4-5 K2's roots and `permissions` rows alone"); frame 2a case `path` default `<story>/cases/`; sibling specs' E-form lines for t29's and t25's OLDs: 0.
Not read: A26, A28 bodies beyond the Grep lines; C4-4, C4-9 bodies (purpose words from their CLI heads); A12 beyond its no-env clause.
Not run (no shell): lt/apply.py, the witness, refs.py, `wc -c` of this file (estimate about 31 KB, under 40,000 B: estimate, not verified). The Lead runs `python3 -I lt/apply.py <tree> forge/specs/20261212-launch-text-gaps-r2-spec.md` (expect "applied 28"), `python3 -I td-1/witness.py <tree> <abs spec>` (PASS) and on the repo (FAIL), `python -B forge/tools/refs.py --root <tree> check`, `wc -c`.
