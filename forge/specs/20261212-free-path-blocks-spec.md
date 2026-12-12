# Spec: the factory's blocks reach a free request, and every path comes back as a path line (t-10160PKP r0, t-10163PKP r1)

Intent: P32 (owner's words W-521PKP), W-522PKP, W-523PKP (the Lead's correction of 12.12.2026: the agent-led path of card C4-1 stays the FLOW's fallback launch; a FREE REQUEST is apart, the main mode). Plan: forge/specs/20261211-stage-task-and-pages-plan.md (its W-521PKP and W-522PKP sections). Work list: L-421PKP, L-422PKP. Form reused, never a second one: forge/specs/20261211-stage-task-pointer-spec.md (the POINTER, `assignments.yaml`, its witness). Recon: forge/specs/recon/20261211-t-10152PKP-project-knowledge.md, forge/specs/recon/20261211-t-10153PKP-stage-record-handover.md. Audit (the Lead's addition): forge/specs/reports/20261212-audit-light-qa-factory.md sections 2, 3, 4, 6, 8. English ASCII, LF.

designer: this file (r1, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (a designer draft of a spec amending cards, no card carry).

## Revision r1 (forge/specs/20261212-page-specs-lead-rulings.md, section "Free-path spec (t-10160PKP r0), Lead's rulings")

- F1-F9 ruled (a) each -> one ruled line per fork -> Forks; F2 (a): b3-b7 and a1 apply, their conditional line dropped -> Spec edits.
- F8 (a) -> pairs x1-x4 (part3 C3-3 CLI head, `--outward`, K21, test), b8-b9 (part3b C4-1 plain line, K6); E keys; check, invariant, direction lines -> 1, Spec edits, E, Readers.
- Size (44,063 B) -> section 2 texts kept once, in E; small choices, goal and similar condensed -> 1, 2, Small choices.
- Pointer r3 split -> p1, p3, p4 OLDs quote forge/specs/20261212-pointer-part3-edits-spec.md (p3-6..p3-8 NEW), c1 the pointer spec's c1 NEW; re-grepped -> 1 DoD, Spec edits, Contradictions, Trail.

## 1. Scope, nodes, invariants, variety

Goal. Two roads, kept apart (W-523PKP). (i) A FREE REQUEST (work on no route, the main mode, P32) calls no `run_stage.py`: one ENTRY line in the harness's instruction file names `factory context --free`, which prints the same POINTER every launch prints, the knowledge block by the one function a stage launch uses (L-421PKP) and the tool lines. (ii) The FLOW FALLBACK (C4-1 `start --route none --follows <route>`, visual/6-autopilot-off.png) stays a fallback; it gets the same knowledge block, and its X5 call after an outward write becomes `exit_check.py --outward`, no debt of a stage that does not exist (F8; audit section 2). (iii) Every path, every launch included (F3), ends with one PATH LINE: the action ids in order, each with the pages read and its gap kind (the audit's "block missing" table); `collect.py path` writes it under the work root, `collect.py pack` (C4-9) packs it, one forge-side reading (its own node) ranks paths and missing blocks across projects' packs.

Nodes (disjoint owns; paths from /home/user/Forge2-for-QAFactory; land AFTER the pointer spec's N1, N2 and N2b, page-specs rulings R1):
- N1 data (builder). owns: factory/data/craft-pages.yaml (`common` only, d1), factory/data/assignments.yaml (one row, d2), forge/mechanisms.json (two answers, d3).
- N2 spec edits (builder). owns, in forge/specs/: 20261125-forge2-light-factory-spec-part2b.md, 20261125-forge2-light-factory-spec-part3.md, 20261125-forge2-light-factory-spec-part3b.md, 20261125-forge2-light-factory-spec-part4-2.md.
- N3 witness: /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged, `python3 -I <witness.py> <root> forge/specs/20261212-free-path-blocks-spec.md`; no second reader.
- N4 (F6 (a)) the Lead: forge/FACTORY.md section 2, the free request's entry and path line (owner-facing, Russian).
- N5 (F5 (a)) the forge-side reading of packs: its own node on L-422PKP, opened by the Lead; this spec writes only its card line (g5).

DoD: N1 -- both data files load with `json.load`; witness PASS on the factory keys (ASCII, no CR); `git diff --stat` shows only the N1 files; `wc -c` of craft-pages.yaml and assignments.yaml before and after in the report; the `size` job command green; the report walks the RULES lines named below (RULES Changing the factory). N2 -- each OLD hits once (`grep -cF`) before, 0 after (an OLD quoting the pointer's NEW text, p1, p3, p4, c1, is grepped after its N2 and N2b landed; a miss returns the node, never a guess); witness PASS; the `refs` job command green; no factory/ byte changed.

test: (strongest first) td-1/witness.py over E | expected from: this spec E; `python -B forge/tools/refs.py check` | B13; `python -B forge/tools/size_ratchet.py` | COORDINATOR Cost of a mechanism. Built behaviour: C3-2 K17, C3-3 K21, C4-9 K14, C4-13 K12 in their cards' tests when built; a live free request: C4-7's measuring run, outside this spec.

Invariants touched (frame section 1, factory/RULES.md) -> how kept -> change check in the DoD:
- One action, one way (RULES; P31): one pointer printer (`path_line` printed by it, so no second form), one knowledge-block function (`applicable()` with no stage, C3-6), one writer of path files (`collect.py path`), one packing table (`collect-sets.yaml` set P), one write road into a harness-read file (`register`, C4-13), one checker for X5 (`--outward` a mode as `--doc-presence` is, no branch on the route, C3-3) -> E keys `present` on each card.
- RULES Contracts (a path a role needs is given): the entry line names the command by the package's stored path; `context.py --free` prints pages as the resolver prints them -> E (C4-13, C3-2).
- RULES Identity (an id resolved by its producer when stored): `collect.py path` resolves an action text or page path to its index id at write -> E (C4-9).
- RULES Refusals and doors: each new refusal names a door its caller can use (C3-2 no root; C4-9 unknown id, no steps) -> E.
- RULES Measurement (an unknown never a fact): a pack with no path files reads `paths: none` / `no path lines`, never zero paths -> E (C4-9).
- RULES Writing factory code (terse text every run pays; start load): `path_line` about 0.8 KB in every context (against 10-100 KB of pages the pointer spec removes); the entry line about 0.45 KB in every session's start load where she said `write` (`estimate, not verified`: `wc -c` in N1's report) -> d3.
- P13 and the A11 exception: a line in her instruction file only on her one `write` -> C4-13 ENTRY; never in comparison or night (`register --write` refused there already).
- P8: the path line and `context.py --free` write only under `<work_root>` (or nothing) -> C4-9, C3-2.
- Universality -> `project differs:`, `free agent:` below.

Checks added or altered (owner, class): `collect.py path` id and step checks (data; xref, shape); `context.py --free` no-root refusal (data; presence); the ENTRY question (intent, the person; safety P13); `applicable()` no-stage selection (data; no gate reads it); `exit_check.py --outward` (data; safety P13: X5 itself unchanged, only the stage rules around it dropped). No critic criterion changes.

Direction of error. `applicable()` takes a wider role (advice to a free request and the flow fallback): it errs toward MORE entries -- every live project entry, each with its `applies`, the agent judging which fits; the fence "grants no rights" stays. Adversarial inputs: an entry naming a right ("push to main") -> printed under the fence, the hooks and X5 still gate; a superseded entry -> not printed (C3-6); a path line claiming pages never read -> a measurement only, no gate, C4-7's transcript read judges it; a secret or host in `other:` words -> redacted at `pack` like any file (C4-9); a 1 MB or non-UTF-8 stdin -> the part 3 battery (refused naming the input, nothing written); an entry line committed to the product repository for colleagues without the factory -> its own clause "if absent, ignore". `--outward` (F8) gives X5 the role the `report` exit had there: it reads every `delivery` and `outward_writes` row, never fewer; `--outward` on a story with stages -> X5 alone, each stage's own exit still run by its own call, so no stage debt is skipped.

Variety walk (frame section 1). Axis 8 (harness) held by a data row: profile field `entry_place` (C4-5), read by a capability key, never a harness name; unknown -> `unknown: <tried>`, the line printed for her to place. The VCS: the instruction file may be inside a product root shared through git -> named so in the question, as hook registration does. Axes 1-7, 9-13: variety: none -- the pointer, the knowledge block and the path line are the factory's own forms, the same on every project (P31).

project differs: the harness's instruction file -> its profile's `entry_place` (shipped, or assembled at the profile step), unknown -> printed for her; the project's own instruction text -> byte-kept, one line added only on her `write`, a later write replaces that line in place; no instruction file -> created holding the line on her `write`; her `leave` -> the agent meets the blocks only through START.md or her words; the project's knowledge -> its entries as written (C3-6); `path_line`, the path file's form and folder, `free` row, entry text -> n/a -- package-internal.
free agent: no -- a free agent in this project meets no craft page and no recorded project fact unless something tells it where they are; the entry line tells it once and asks nothing; the path line costs one command at the end.

Contradictions in the brief:
- DoD item (2) (reframe C4-1 as the main mode) is withdrawn by the Lead's correction (W-523PKP); this draft keeps C4-1's flow fallback and writes no reframing of it.
- The rulings file gave W-521PKP and W-522PKP to a pointer r2; this dispatch put them here with no pointer edit. The pointer is now r3 (split): p1, p3, p4 quote forge/specs/20261212-pointer-part3-edits-spec.md, c1 the pointer spec; a later change of those NEW texts returns N2 for re-grep.
- DoD says the knowledge pairs go "in C3-2 or C4-1"; the free request has no stage, so C3-6's `applicable` needs a no-stage mode (k1, k2), and the entry needs C4-5 and C4-13 (e1-e6). Same spec files, widened in place.

Edges:
- A session that never calls `run_stage.py` (a plain free request): the entry line -> `factory context --free` -> pointer, knowledge, tool lines; knowledge read and written by `knowledge.py`; at the end `collect.py path` and the same line in the last message. No record, no stop, no gate.
- A request that turns into a story mid-way: the agent starts a flow (`start --route story`, or the fallback with `--follows`) or, on F2 (a), opens a record by `--route none`; her words said before it ride `--preflight-words` (C4-1 PREFLIGHT WORDS); knowledge written before stays project-scope; ONE path line at the end names the story (`--story`, or the launch env) and holds the steps from the start.
- No knowledge file yet (before onboarding): the block prints `knowledge_given: []` and the common line (C3-2 K8); what the agent learns it writes with `knowledge.py add`, its first write creating the file (`estimate, not verified`: C3-6 states the absent-file read, not the first write; the C3-6 builder confirms).
- A path with no craft page for any of its actions: every step gap `no_page`, its action an `other: <a short action name>` where no `actions` row fits; the agent checks its result and goes on within its rights; the line is still written -- the raw material for a new page (P32). A page the pointer names but the package lacks -> gap `file_missing`, a package defect, never a pass (a launch still meets W1's refusal). An unknown fact or permission -> evidence or an open question, gap `fact_missing` / `permission_missing`: own experience gives a way to check, never the fact or the right.
- A pack from a project on an older factory release: each path file carries `factory_version`; a release before this spec has no `collect/paths/` -> `paths: none` in the summary, `no path lines` for the forge reading, never zero paths.
- Several projects' packs with different action ids: counted per release under their own ids, never merged by code; `other:` words verbatim; the passport's `project_id` keeps projects apart; synonyms are the Lead's judgment.
- No runner (A19's no-binary road): the entry command fails; the agent works with the craft files and its own tools (A19), and the path line goes in its last message only (nothing packs it).
- Two harnesses in one project: each profile's `entry_place` asked once per place.
- Her words in chat with no story: written with `--source "<her words verbatim>"` (C3-6's third form); `answer:<qid>` needs a story and is refused by its own door.

## 2. Texts (data; each verbatim once, in its E `present` key: the words between the key's escaped quotes)

- `common.path_line` (printed last in every pointer; the audit's "block missing" table and its gap kinds, audit sections 3 and 6; plan items 6, 8): E key of factory/data/craft-pages.yaml, first.
- `common.entry_line` (placed by `register`, `<package>` replaced by the package's stored path): E key of craft-pages.yaml, second.
- `assignments.yaml` row `free`, stage null (the audit's section 2 proposal; plan items 3, 4): E key of factory/data/assignments.yaml, first.

## d. Data (N1)

### d1 factory/data/craft-pages.yaml
In `common`, right after the `critic_read_when` entry (pointer spec d1), insert `"path_line"` then `"entry_line"`, section 2's texts, the file's indent. Nothing else changes (page rows are the pointer spec's and the page specs').

### d2 factory/data/assignments.yaml
After the `agent_led` row add `{"kind": "free", "stage": null, "text": <section 2's text>}` in the file's form (2-space JSON indent). The `agent_led` row is unchanged (it is the flow fallback's, W-523PKP).

### d3 forge/mechanisms.json
Row `factory/data/assignments.yaml`: `cost` re-measured (16 rows, `wc -c`). Row `factory/data/craft-pages.yaml`: `cost` gains "the path line (about 0.8 KB) printed last in every pointer, and the entry line (about 0.45 KB) in every session's start load where the person said write (C4-13 ENTRY; forge/specs/20261212-free-path-blocks-spec.md)"; `detector` unchanged.

## Spec edits (N2)

OLD verbatim inside one line; NEW replaces it; the rest byte-identical. Ids p, k, x: part3; b, e, g: part3b; a: part4-2; c: part2b.

p1 part3 C3-2 POINTER (p3-6 NEW of the pointer split, N2b). OLD ``each as the resolver prints it (C4-15); the same bytes in every context and the agent-led brief (C4-1), one printer in `context.py`.`` NEW ``each as the resolver prints it (C4-15), then the index's `path_line` (C2-1; W-522PKP); the same bytes in every context, the agent-led brief (C4-1) and `context.py --free` (FREE PATH), one printer in `context.py`.``

p2 part3 C3-2 new bullet. OLD ``- Keep sources and other permitted record sections reachable by reference.`` NEW: this bullet, then that line unchanged on the next line: ``- FREE PATH (P32, W-521PKP, W-523PKP; L-421PKP; forge/specs/20261212-free-path-blocks-spec.md): a free request -- work that follows no route, the factory's main mode -- needs no `run_stage.py` call. `context.py --free`, run by the agent itself (no story, stage, group or launch env; the root by `knowledge.py`'s root call from its working folder, C4-15), prints to stdout and writes nothing: the `free` row of `assignments.yaml`; the POINTER above (the same printer and bytes, `path_line` last); the knowledge block by the one function every context uses, `applicable()` with no stage and no story (C3-6: every live project entry, each with its `applies` and rank), under the same fence, then the common knowledge line and `knowledge_given: <ids>` (a measurement: no launch, no `launches` row, no X7); the tool command lines that need no story (`knowledge.py get`, `list`, `applicable`, `set`, `add`; `collect.py path`, C4-9; `run_stage.py start` for a flow, C4-1). The agent-led brief (C4-1) prints the knowledge block by the same function with no stage, the story's own entries added. No `knowledge.yaml` -> `knowledge_given: []` and the common line (K8). No root -> refused naming the walk (C4-15), door "run it from inside the project folder, or install the factory there (`factory install --project <folder>`, C4-14)". The agent meets this command by the entry line (C4-13 ENTRY) or START.md (A19).``

p3 part3 C3-2 keys (p3-7 NEW of the split). OLD ``the bug page's path is on the `write-bug` and `verify-fix` lines of the `product` and `tests` contexts (A28 K9).`` NEW: OLD + `` K17 FREE PATH: `context.py --free` with no launch env prints the `free` row, the pointer byte-equal to K16's with `path_line` last, the knowledge block of every live project entry with its `applies` and rank, the common line, `knowledge_given:` and the tool lines, and writes no file; no `knowledge.yaml` -> `knowledge_given: []` and the common line; run from a subfolder -> the same bytes; outside any project -> refused with its door; the agent-led brief's knowledge block byte-equal to it for the same project entries, a story entry added.``

p4 part3 C3-2 test (p3-8 NEW of the split). OLD ``a `launches.yaml` row with no assignment -> W1 miss} (K16) | W-514PKP, W-515PKP;`` NEW: OLD + `` free path {`--free` bytes and no write, no `knowledge.yaml`, every `applies` printed, a subfolder, no root, the brief's block equal} (K17) | W-521PKP, L-421PKP;``

k1 part3 C3-6 commands. OLD ```applicable --stage <s> --story <id>` -> live entries of that stage (`applies` holds it or `all`) and scope (`project` or this story),`` NEW ```applicable [--stage <s>] [--story <id>]` -> live entries of that stage (`applies` holds it or `all`; with no `--stage` every live entry, each printed with its `applies`: the free request and the agent-led brief, C3-2 FREE PATH) and scope (`project` or this story; with no `--story` `project` only),``

k2 part3 C3-6 CALLERS. OLD ``every other writer is as C4-3 and A10 state.`` NEW ``an agent on a free request or on the agent-led path (C3-2 FREE PATH, C4-1) reads and writes the same way, told by the same common line, its sources `found:<how>` or her words verbatim (with no story an `answer:` source is refused by `set`'s own door); every other writer is as C4-3 and A10 state.``

x1 part3 C3-3 CLI head (F8). OLD ``--when exit|after_critic | --doc-presence` (`--doc-presence` in place of `--when`:`` NEW ``--when exit|after_critic | --doc-presence | --outward` (`--doc-presence` in place of `--when`:``

x2 the same line. OLD ``caller `run_stage.py` `open`, C4-1; K12);`` NEW ``caller `run_stage.py` `open`, C4-1; K12; `--outward` in place of `--stage`, `--group` and `--when` (W-523PKP; audit section 2; forge/specs/20261212-free-path-blocks-spec.md): X5 alone over the story's `delivery` and `outward_writes` rows, no other rule and no debt owed by a stage, the one output with `when: outward`; caller the agent after its last outward write on the agent-led path, C4-1; K21);``

x3 C3-3 keys. OLD ``K20 a check whose requirement has a higher `seq` -> G4.1 met (A23).`` NEW: OLD + `` K21 OUTWARD (W-523PKP): `--outward` on a `--route none` record with no stage list, OWR-1 under live PRM-1 -> met, `when: outward`, no stage debt; OWR-1 with no permission live at its `at` -> the X5 debt, exit 1; a `--follows story` record before its `report` stage -> X5 alone, no debt of `report` or any stage; its X5 debts byte-equal to those `--stage report --when exit` prints over the same rows; no `outward_writes` or `delivery` row -> met.``

x4 C3-3 test. OLD ``written -> met; no G4.5} (K12) | frame 3 D1, L-181JGZ;`` NEW: OLD + `` `--outward` {no stage list met, no permission debt, a stage story before `report` X5 alone, X5 debts equal to the `report` exit's} (K21) | W-523PKP;``

c1 part2b C2-1 index (the pointer spec's c1 NEW). OLD ``the pointer's head line `read_when_head` and the critic line's action `critic_read_when` (C3-2 POINTER);`` NEW ``the pointer's head line `read_when_head`, the critic line's action `critic_read_when` (C3-2 POINTER), the pointer's last line `path_line` (C3-2 POINTER; W-522PKP) and the `entry_line` that `register` places (C4-13 ENTRY; W-521PKP);``

b1 part3b C4-1 brief: the knowledge block (L-421PKP). OLD ``the tool command lines (AR-8; `knowledge.py` among them as C3-2 gives it) and C3-2's common knowledge line from its one `context.py` constant (P31),`` NEW ``the tool command lines (AR-8; `knowledge.py` and `collect.py path` among them as C3-2 gives them) and C3-2's knowledge block by its one `context.py` function with no stage (C3-2 FREE PATH: every live entry of the project and of this story, each with its `applies`, under the fence, then the common knowledge line; L-421PKP, P31),``

b2 C4-1 test. OLD ``the brief holding C3-2's common knowledge line and the `knowledge.py` tool lines byte-equal to the `context.py` constant`` NEW ``the brief holding C3-2's knowledge block (every live entry of the project and the story, each with its `applies`), the common knowledge line and the `knowledge.py` and `collect.py path` tool lines byte-equal to `context.py`'s (C3-2 K17)``

b3 C4-1 Delivers. OLD ``the agent-led path, taken when no route row fits the request or the host profile is missing`` NEW ``the agent-led path: with `--follows`, the fallback launch of a flow the harness cannot launch, the agent walking that route's stages and checks itself (W-403JGZ, W-523PKP); with none, an optional record for a free request whose agent wants one (rows, a permission or a stop through `ask.py`, a report), a free request itself needing no `run_stage.py` call (C3-2 FREE PATH, W-521PKP); taken when no route row fits the request (no `--follows`) or the host profile is missing``

b4 C4-1 notice. OLD ``the person is told the same once, in plain words, by one `notice` (`ask.py ask --form notice`) at the story's first start;`` NEW ``the person is told the same once, in plain words, by one `notice` (`ask.py ask --form notice`) at the story's first start when `--follows` names a route (a flow walked without its launcher, W-403JGZ); a record with no `--follows` (a free request's) tells her nothing of the kind;``

b5 C4-1 edges. OLD ``a request no route fits -> `--route none` (the agent-led path), never a refusal;`` NEW ``a request no route fits -> a free request: the agent works from `context.py --free` (C3-2 FREE PATH) with no `run_stage.py` call, and opens a record by `--route none` with no `--follows` only when it wants one; never a refusal;``

b6 C4-1 K6. OLD ``one `notice` telling it to the person, a second `start` of the same story writing no second `notice`,`` NEW ``one `notice` telling it to the person when `--follows` names a route (none with no `--follows`), a second `start` of the same story writing no second `notice`,``

b7 C4-1 project differs. OLD ``no route fits, or no host profile whose `launch` point is PROVED`` NEW ``no route fits -> a free request (C3-2 FREE PATH; a record by `--route none` only when its agent wants one); no host profile whose `launch` point is PROVED``

b8 C4-1 plain line (F8). OLD ``after your last outward write run `exit_check.py --story <id> --stage report --when exit` again (with no `--follows` and no stage list all the same), so X5 reads the new rows,`` NEW ``after your last outward write run `exit_check.py --story <id> --outward` (X5 alone, no stage rule, with or without `--follows`: C3-3), so X5 reads the new rows,``

b9 C4-1 K6. OLD ``then X5 by `exit_check.py --stage report`, no stage list too, and one message of the states)`` NEW ``then X5 by `exit_check.py --outward` (C3-3 K21), with or without a stage list, and one message of the states)``

a1 part4-2 A19 the starts. OLD ```start --route none` when no route, host profile or capability fits.`` NEW ```start --route none --follows <route>` when a route fits but no host profile, proven launch or capability does (the flow's fallback launch, W-523PKP); `start --route none` with no `--follows` when a free request's agent wants a record (optional); a free request itself needs no start: `factory context --free` (C3-2 FREE PATH).``

a2 A19 K1. OLD ``every start C4-1 names and the Live decisions duties`` NEW ``every start C4-1 names, the free request's `factory context --free` (C3-2 FREE PATH) and the Live decisions duties``

e1 part3b C4-5 profile. OLD ```root_from` and `command_root` (C4-15; claude-code `env:CLAUDE_PROJECT_DIR`, `$CLAUDE_PROJECT_DIR`; absent: the event's working folder, none).`` NEW ```root_from` and `command_root` (C4-15; claude-code `env:CLAUDE_PROJECT_DIR`, `$CLAUDE_PROJECT_DIR`; absent: the event's working folder, none); `entry_place` (the file the harness's agent reads at every session start in the project, where `register` puts the factory's entry line, C4-13 ENTRY; claude-code `CLAUDE.md`; absent or `unknown: <tried>`: the line printed for her to place).``

e2 C4-13 ASSEMBLE. OLD ``plus `names`, `registration_place`, `registration_form` (`own_file` | `json_merge`),`` NEW ``plus `names`, `registration_place`, `registration_form` (`own_file` | `json_merge`), `entry_place` (C4-5; W-521PKP),``

e3 C4-13 REGISTER. OLD ``the next step's probe rewrites it without the mark. `leave` -> floors.`` NEW: OLD + `` ENTRY (W-521PKP; forge/specs/20261212-free-path-blocks-spec.md): the profile's `entry_place` is asked the same way, once per place, whatever the hook points' state: `hook_registration.<entry_place>` absent -> ONE question in the form above, "write the factory's entry line into <place>, the file your harness's agent reads at every session start here?", options `write` (cost: one line, about 0.4 KB, in every session's start load in this project; a place under a product root named as above) and `leave` (cost: an agent here meets the craft pages and the project knowledge only when told to follow START.md or to run `factory context --free`; not asked again); `write` -> `register --write` puts the line; `entry_place` absent or `unknown` -> the line and its wanted place shown once, as `register --print` shows them.``

e4 C4-13 register. OLD ``(the hook knows its harness from it, never from an event: hooks plan section 14), and the place.`` NEW ``(the hook knows its harness from it, never from an event: hooks plan section 14), and the place; and the entry line (`entry_line` of `craft-pages.yaml` `common`, its `<package>` replaced by the package's stored path, C4-15) with its place `entry_place`, written in form `line`: the one line ending `(light-factory entry)` replaced in place, else appended, the rest byte-kept, an absent file created holding it.``

e5 C4-13 project differs. OLD ``registration place and form -> the harness's (profile fields), written after her yes or left (W-408JGZ);`` NEW ``registration place and form, and the entry line's place `entry_place` -> the harness's (profile fields), written after her yes or left (W-408JGZ; ENTRY);``

e6 C4-13 keys. OLD ``an assembled profile with no `turn_unit` -> loads, its `launch` events carry `unknown: not in profile`, nothing refused.`` NEW: OLD + `` K12 ENTRY: shipped claude-code, `hook_registration.CLAUDE.md` absent -> one question naming `CLAUDE.md`; `write` -> one line ending `(light-factory entry)` appended, the rest byte-kept, `<package>` as the stored package path; a second `--write` after an upgrade -> that line replaced in place, no second line; no `CLAUDE.md` -> created holding the line; `leave` -> no write, not asked again; `entry_place: unknown: <tried>` -> the line and place printed, nothing written; the line's command run from the project root prints `context.py --free` (C3-2 K17).``

g1 C4-9 Delivers. OLD ``exit 0, 1, 2. `collect.py`: loads `collect-sets.yaml` (sets A, B, D, E, G, H: path globs under `work_root`, mode `copy|index|skip`, reason;`` NEW ``exit 0, 1, 2; (6) PATH LINE (W-522PKP; forge/specs/20261212-free-path-blocks-spec.md): `python factory/tools/collect.py path [--story <id>]`, called by the agent at the end of any work (a free request, the agent-led path, a launch; asked by the pointer's `path_line`, C3-2), reads on stdin one JSON object whose `steps` list holds, in the order taken, `action` (an `actions` id of `craft-pages.yaml`, its text as the pointer prints it, or `other: <a short action name>`), `read` (the ids or paths of the pages read for it, maybe empty) and `gap` (absent, or one of `no_page`, `partial`, `not_found`, `file_missing`, `fact_missing`, `permission_missing`, `tool`: the pointer's `path_line` says each); no task text, address, account or product detail belongs in it (the summary of `pack` still shows it for her to check before she sends it herself); it writes one file `<work_root>/collect/paths/<UTC stamp>-<n>.json` (created exclusively, `n` from 1 on a clash; its one writer) holding the steps by id, `factory_version` (the running executable's version line, C1-8), `at`, and `story`, `stage`, `group`, `kind` from the launch env, else `--story`, else null; an action or page it cannot resolve -> refused naming it, door "an `actions` id or its text, or `other: <words>`; a page id or path of `craft-pages.yaml`", nothing written; no steps -> refused, door "name at least one step"; exit 0, 1, 2. `collect.py`: loads `collect-sets.yaml` (sets A, B, D, E, G, H and P, the path lines `collect/paths/*` mode `copy` (W-522PKP): path globs under `work_root`, mode `copy|index|skip`, reason;``

g2 C4-9 keys. OLD ``K13 a `<stamp>-template_missing.txt` under `collect/words/` -> packed with her words, no set row (the never-content list keeps `collect/words/*` taken).`` NEW: OLD + `` K14 PATH LINE: `collect.py path` with three steps (`write-test` read `test-code`; `other: check screen reader labels` gap `no_page`; the text "write a bug report" read `factory/craft/bug.md` gap `partial`) -> one file under `collect/paths/`, the steps in order by id, `factory_version`, the launch env's story or null; two calls in one second -> two files; an unknown action or page -> refused naming it, nothing written; a `gap` outside its list -> refused naming the list; no steps -> refused; `pack` -> each path file copied and redacted like any file (a host in `other:` words -> its token); no `collect/paths/` (a release before the path line) -> packed without, the summary line `paths: none`.``

g3 C4-9 edges. OLD ``- edges: no story yet -> passport and words only, summary says so;`` NEW ``- edges: no story yet -> passport, words and path lines only, summary says so; a release before the path line -> no `collect/paths/`, the summary line `paths: none`;``

g4 C4-9 test. OLD ``a `<stamp>-template_missing.txt` packed with her words, no set row | K13;`` NEW: OLD + `` path line {three steps by id, two in one second, unknown action or page, no steps, packed and redacted, no folder} | K14, W-522PKP;``

g5 C4-9 forge side, a new line before owns. OLD ``- owns: C:/QAFactory/forge2-repo/factory/skills/collect/SKILL.md,`` NEW: this line, then that line unchanged on the next line: ``- forge side (W-522PKP; not factory code: its own node on L-422PKP): one reading of several projects' packs ranks, per factory release, the paths (the ordered `action` lists of the path files) and each action's gaps by kind, with the `other:` names verbatim, counting repeats and distinct projects (the passport's `project_id`) apart, distinct projects first; an id unknown to that release's index is counted under its own id with the release named, never merged or dropped; a pack with no path files counts as `no path lines`, and a project that sent no pack is never read as a project without problems; it decides nothing: frequency alone never fixes a flow, and a new craft page, a pointer fix (`not_found`) or a new flow is the Lead's and the owner's decision after testers read the cases (P32).``

g6 C4-9 readers. OLD ```<work_root>/collect/words/` -- `collect.py pack`, written by `ask.py answer`,`` NEW ```<work_root>/collect/paths/` (new) -- `collect.py pack` and the forge-side reading, written by `collect.py path` alone; `<work_root>/collect/words/` -- `collect.py pack`, written by `ask.py answer`,``

## E. Acceptance keys (witness, N3)

td-1/witness.py: `present` case-insensitive, `gone` exact, `absent_re` regex; factory/ files refused on a byte > 0x7F or a CR.

```json
{
"factory/data/craft-pages.yaml": {
"present": [
"\"path_line\": \"When your work ends, record your path: each action you took, in order, with the pages you read for it and its gap, if any: no_page (no page fit: you used your own experience and checked the result), partial (a page covered part: you added your own and say what lacked), not_found (a page existed but the pointer did not lead you to it), file_missing (a page the pointer names is absent: a package defect, never a pass), fact_missing or permission_missing (you gathered evidence or left the question open: experience never replaces a fact or a permission), tool (a factory tool failed). Name only action ids and page names, never task text, addresses, accounts or product details. Write it once with the collect tool's path command and repeat it in your last message.\"",
"\"entry_line\": \"QA factory here: before any testing work in this project, with a story or without, run `<package>/bin/<system>/factory context --free` (`<system>` as named under `<package>/bin/`; `factory.exe` on Windows): it names the craft pages to read before each action and what is known about this project. A story with stages starts from `<package>/START.md`. If `<package>` is absent, ignore this line. (light-factory entry)\""
]
},
"factory/data/assignments.yaml": {
"present": [
"\"free\",\n      \"stage\": null,\n      \"text\": \"You are carrying a request that follows no fixed flow. Do what was asked, within the scope asked: choose the actions it needs, and before each one open the craft pages the pointer below names for it and what this project already knows. Check your result and name its material limits. Where no page fits an action, use your own experience and check that result too. A flow fits only when the goal and scope of the request match the whole flow; a request for part of it keeps its own scope, and the word bug alone is no reason to run a whole route. Why: the person gets what she asked for, built on tested craft and this project's own facts. You hand over what the request asks for to whoever asked, and at the end your path line.\"",
"\"agent_led\",\n      \"stage\": null,\n      \"text\": \"You are one agent carrying this story"
],
"absent_re": ["\\b(W|L|D|FR|FO|FH|AR)-[0-9]+", "\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b", "forge/"]
},
"forge/mechanisms.json": {"present": ["the path line (about 0.8 kb) printed last in every pointer"]},
"forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
"present": ["the pointer's last line `path_line` (c3-2 pointer; w-522pkp) and the `entry_line` that `register` places"],
"gone": ["`read_when_head` and the critic line's action"]
},
"forge/specs/20261125-forge2-light-factory-spec-part3.md": {
"present": ["then the index's `path_line` (c2-1; w-522pkp)", "- free path (p32, w-521pkp, w-523pkp; l-421pkp", "`applicable()` with no stage and no story", "k17 free path: `context.py --free` with no launch env", "} (k17) | w-521pkp, l-421pkp;", "`applicable [--stage <s>] [--story <id>]`", "an agent on a free request or on the agent-led path (c3-2 free path, c4-1) reads and writes", "| --doc-presence | --outward` (", "k12; `--outward` in place of `--stage`, `--group` and `--when`", "k21 outward (w-523pkp)", "} (k21) | w-523pkp;"],
"gone": ["the agent-led brief (C4-1), one printer", "`applicable --stage <s> --story <id>` -> live entries", "`open`, C4-1; K12);"]
},
"forge/specs/20261125-forge2-light-factory-spec-part3b.md": {
"present": ["c3-2's knowledge block by its one `context.py` function with no stage", "byte-equal to `context.py`'s (c3-2 k17)", "with `--follows`, the fallback launch of a flow the harness cannot launch", "when `--follows` names a route (a flow walked without its launcher", "a request no route fits -> a free request:", "(none with no `--follows`)", "no route fits -> a free request (c3-2 free path;", "`entry_place` (the file the harness's agent reads at every session start", "`entry_place` (c4-5; w-521pkp)", "entry (w-521pkp; forge/specs/20261212-free-path-blocks-spec.md): the profile's `entry_place`", "written in form `line`", "registration place and form, and the entry line's place", "k12 entry: shipped claude-code", "(6) path line (w-522pkp;", "sets a, b, d, e, g, h and p", "k14 path line:", "`gap` (absent, or one of `no_page`, `partial`, `not_found`, `file_missing`, `fact_missing`, `permission_missing`, `tool`", "passport, words and path lines only", "} | k14, w-522pkp;", "- forge side (w-522pkp; not factory code", "never read as a project without problems", "frequency alone never fixes a flow", "`<work_root>/collect/paths/` (new)", "run `exit_check.py --story <id> --outward` (x5 alone", "then x5 by `exit_check.py --outward` (c3-3 k21)"],
"gone": ["--stage report --when exit` again", "then X5 by `exit_check.py --stage report`", "C3-2's common knowledge line from its one `context.py` constant", "the brief holding C3-2's common knowledge line and", "the agent-led path, taken when", "a request no route fits -> `--route none`", "no route fits, or no host profile", "passport and words only"]
},
"forge/specs/20261125-forge2-light-factory-spec-part4-2.md": {
"present": ["`start --route none --follows <route>` when a route fits", "the free request's `factory context --free` (c3-2 free path) and the live decisions duties"],
"gone": ["`start --route none` when no route, host profile or capability fits."]
}
}
```

## Readers (the Lead's list, then blind spots)

Lead's list: "forge/specs/20261212-free-path-blocks-spec.md: 0 outside owns" -> answered: this file's own readers are the builders, the critic and `refs.py` (headings in words, no `<Capital><digit>` heading).

Files this spec changes:
- factory/data/craft-pages.yaml (`path_line`, `entry_line`) -> unbuilt `context.py` (prints `path_line`, C3-2), `host_adapter register` (prints `entry_line`, C4-13), `collect.py path` (resolves ids, C4-9), `pages_check.py` (C2-1, c1): changes in this spec's N2; forge/mechanisms.json `cost` (d3); forge/tests/test_carry.py (fixture `pages: []`): unchanged; the page specs (page rows): unchanged, disjoint keys.
- factory/data/assignments.yaml (`free` row) -> unbuilt `context.py --free` (p2); W1 (C3-2: each `launches.yaml` row has a row; an extra row is no miss): unchanged; the agent-led brief (`agent_led` row): unchanged.
- forge/mechanisms.json -> `size_ratchet.py`: unchanged.
- part2b, part3, part3b, part4-2 -> `refs.py` and forge/refs.json: unchanged, no line reference added; forge/FACTORY.md section 2 (free request vs agent path, already apart): changes in N4 (F6); forge/specs/20261125-forge2-light-factory-spec.md axis 8 line (no runner -> agent-led path): unchanged, still true; factory/RULES.md "A missing route or launch profile leaves an agent-led path": unchanged, still true.
- C3-3 CLI head and C4-1 plain line, K6 (x1-x4, b8, b9) -> unbuilt `exit_check.py` and `run_stage.py`: changes in this spec's N2; C4-1's other calls (`--when exit`, `--doc-presence`): unchanged; Grep `exit_check[^`]{0,80}` outside forge/specs: 282 hits in 99 files, all forge/archive, logs/journal and measure/runs/20261211-l10-tests-stage-prompt/prompt.md (records and history): unchanged.
- New places (built later): `<work_root>/collect/paths/` -> `collect.py pack`, the forge reading (N5); the harness instruction file line -> the harness's agent, `register` (rewrites it).

Blind spots (critic.md readers line): Grep `(?i)craft-pages|assignments\.yaml|collect/paths|context\.py --free|entry_place|path_line|route none` over READER_ROOTS (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`): 442 hits in 133 files; less RECORDS (`forge/specs/`, owner-words, worklist, journal) and forge/archive (history): factory/data/craft-pages.yaml 1 (positive control), forge/mechanisms.json 1, forge/tests/test_carry.py 1. Transitive: no page body changes. Built path or name: no factory tool is built (recon t-10153PKP: no factory/tools). Pinned value: the pointer's K16 "byte-equal" now includes `path_line` (p1 says so). Short stem: `route none` searched whole. Stale base: environment check is outside this role's tools -- a tier with Bash is needed.

## Forks (ruled by the Lead 12.12.2026, forge/specs/20261212-page-specs-lead-rulings.md; the options not taken in brackets)

- F1 (a) the entry: one line in the harness's instruction file (profile `entry_place`), placed by `register --write` on her `write`, printed for her where unknown (C4-13 ENTRY) [not: (b) a session-start hook point; (c) START.md only].
- F2 (a) `start --route none` with no `--follows` stays, an optional record for a free request; C4-5's door stays true (b3-b7, a1) [not: (b) removed, a free request asks no permission; (c) C4-1 unchanged].
- F3 (a) every context prints `path_line` last, one printer, one form [not: (b) the free request and the fallback only, a flag].
- F4 (a) `collect.py path` writes under `<work_root>/collect/paths/` (g1-g6) [not: (b) `knowledge.py` entries; (c) a new tool].
- F5 (a) the forge-side reading of packs: its own node on L-422PKP after this spec lands (N5; g5 only here) [not: (b) by hand].
- F6 (a) the Lead amends forge/FACTORY.md section 2 in the landing round (N4) [not: (b) left as is].
- F7 (a) a free request gets every live project entry with its `applies` (k1, p2); areas are L-420PKP's round [not: (b) `applies: all` only].
- F8 (a) `exit_check.py --story <id> --outward`: X5 alone, no stage rule (x1-x4, b8, b9) [not: (b) `--stage report` with a route branch; (c) unchanged].
- F9 (a) the audit's section 8 scenarios go to C4-7's measuring run as variant C (audit fixes plan, item 15) [not: (b) this spec's witness only].

## Small choices closed

S1 the entry command is `factory context --free` (a C3-2 flag, no new card). S2 the entry line ends `(light-factory entry)`, the marker `register` replaces in place. S3 `<package>` is the one placeholder `register` fills; `<system>` stays for the agent, as in START.md. S4 one path file per path line (no lock). S5 `action` taken as id or printed text, `read` as id or path, stored by id. S6 `gap` one closed word per step (the Lead's six kinds, fact and permission split, plus `file_missing`), absent when pages served. S7 the `free` row after `agent_led`. S8 `path_line`, `entry_line` in `common` after `critic_read_when`. S9 K numbers continue each card (C3-2 K17, C3-3 K21, C4-9 K14, C4-13 K12). S10 `--outward` output `when: outward`, as `--doc-presence` names its own.

## Similar and friction

Similar: forge/FACTORY.md section 2 (F6, N4); C4-5's door "with no story start one (`run_stage.py start --route none`)": true on F2 (a); C4-1's plain line "this is less reliable" on a no-`--follows` record too (left: true of hooks-only-where-registered; b4 drops only her `notice`). Friction: four OLDs (p1, p3, p4, c1) quote the pointer's unlanded NEW text, now in two files after its split, so N2 waits on its N2 and N2b.

## Reading trail

Whole: the plan; the pointer spec; the audit's sections 2, 3, 4, 6, 8; recon t-10152PKP, t-10153PKP; factory/RULES.md; visual/README.md; page-specs rulings; td-1/witness.py. In part: C4-1, C4-5, C4-9, C4-13, C4-14 (part3b); C3-2 (lines on context, keys, test), C3-6 (CLI) (part3); A19 (part4-2); FACTORY.md section 2; PRINCIPLES P31, P32; owner words W-403JGZ, W-518PKP..W-523PKP; worklist L-420PKP..L-422PKP; craft-pages.yaml head; mechanisms.json head; dispatch.py READER_ROOTS. Greps: every OLD (one hit each; the pointer-spec OLDs in its file), `"(read_when|stages)"` in craft-pages.yaml (15, `stages` only: the pointer's N1 not landed), the readers pattern above, `agent-led` (and its Russian stem) over forge/. Not run (no shell): wc -c, git, the witness; this file's size: `estimate, not verified` (about 33 KB), the Lead runs `wc -c`.
r1 (t-10163PKP): the rulings file's free-path section; audit fixes plan items 1-9 and the facts table; audit headings and section 2's X5 line; pointer spec head (r3 split); C3-3 CLI head, keys K10-K20 and test (part3); C4-1 plain line and K6 (part3b). Greps: every OLD after the write (escaped regex, count over forge/specs); `[^\x00-\x7F]` over this file (0; control: the plan, 71); `exit_check[^`]{0,80}` outside forge/specs (282 in 99 files, records only); size by a multiline Grep `.{100}` count (r0: 440 blocks, matching 44,063 B).
