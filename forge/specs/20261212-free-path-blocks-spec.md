# Spec: the factory's blocks reach a free request, and every path comes back as a path line (t-10160PKP r0, t-10163PKP r1)

Intent: P32 (owner's words W-521PKP), W-522PKP, W-523PKP (the Lead's correction). Plan: forge/specs/20261211-stage-task-and-pages-plan.md (its W-521PKP and W-522PKP sections). Work list: L-421PKP, L-422PKP. Form reused, never a second one: forge/specs/20261211-stage-task-pointer-spec.md (the POINTER, `assignments.yaml`, its witness). Recon: forge/specs/recon/20261211-t-10152PKP-project-knowledge.md, forge/specs/recon/20261211-t-10153PKP-stage-record-handover.md. Audit (the Lead's addition): forge/specs/reports/20261212-audit-light-qa-factory.md sections 2, 3, 4, 6, 8. English ASCII, LF.

designer: this file (r2, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (a designer draft of a spec amending cards, no card carry).

## Revision r3 (review forge/specs/reviews/20261212-free-path-blocks-r2-review.md, t-10179PKP)

- N3 -> "about 0.5 KB" in section 1 (Writing factory code) and d3; N4 -> Direction of error "a secret or URL in"; N1, N2, N3 (e3), N5, N6, N7 -> the split file's B and E.

## Revision r2 (review forge/specs/reviews/20261212-free-path-blocks-review.md; definition review F-3; t-10177PKP)

- 1 -> E `entry_line` "unless the factory already gave you an assignment", p2, p3 NEW, a part3 key; 2 -> p5; 3 -> a3, e7; 4 -> e4, e6; 5 -> e8, k3 (C3-6 K13); 7 -> e3 "about 0.45 KB"; 9 -> g2 "a URL" -> E, the split file B and E.
- 6 -> d3 re-measures; 8 -> Direction of error "X5 where a record exists", an Edges line; 10 -> Readers RULES line -> d, 1, Readers. Definition review F-3 -> b5 NEW narrowed, its key -> split file.
- Size: the fixes pass 40,000 B -> pairs p, k, x, b, a, e, g and their E keys moved verbatim to forge/specs/20261212-free-path-card-edits-spec.md (node N2b); c1 stays (N2) -> 1, Spec edits, E.
- Section 1 edited in place on the Lead's word (the full-rewrite rule noted, as in r1).

## Revision r1 (rulings: forge/specs/20261212-page-specs-lead-rulings.md, free-path section)

- F1-F9 ruled (a) -> one line each -> Forks; F2 (a): b3-b7, a1 apply -> Spec edits.
- F8 (a) -> x1-x4 (C3-3 CLI head, `--outward`, K21, test), b8, b9 (C4-1 plain line, K6), E keys, check, invariant, direction -> 1, Spec edits, E, Readers.
- Size 44,063 B -> texts once, in E (section 2 into d); OLDs e1, e2, e4, e5, b4, b6, g1 cut to unique anchors; prose condensed -> 1, d, Spec edits, E.
- Pointer r3 split -> p1, p3, p4 quote forge/specs/20261212-pointer-part3-edits-spec.md, c1 the pointer spec -> 1, Spec edits. Headings carry no node key -> d, Spec edits, E.
- Pointer r3 review finding 1 -> E `agent_led` key: the pointer's d2 text -> E.

## 1. Scope, nodes, invariants, variety

Goal. Two roads, kept apart (W-523PKP). (i) A FREE REQUEST (no route, the main mode, P32) calls no `run_stage.py`: an ENTRY line in the harness's instruction file names `factory context --free` (the POINTER, the knowledge block by the one function, L-421PKP, the tool lines). (ii) The FLOW FALLBACK (C4-1 `--follows`, visual/6-autopilot-off.png) gets the same block; its X5 call becomes `--outward`, no debt of an absent stage (F8). (iii) Every path ends with one PATH LINE (F3): action ids, pages read, gap kinds; `collect.py path` writes it, `pack` packs it (C4-9), one forge-side reading ranks it (N5).

Nodes (disjoint owns; paths from /home/user/Forge2-for-QAFactory; land AFTER the pointer spec's N1, N2 and N2b, page-specs rulings R1):
- N1 data (builder). owns: factory/data/craft-pages.yaml (`common` only, d1), factory/data/assignments.yaml (one row, d2), forge/mechanisms.json (two answers, d3).
- N2 spec edits (builder). owns, in forge/specs/: 20261125-forge2-light-factory-spec-part2b.md (c1).
- N2b card edits (builder; r2 split): part3, part3b, part4-2 -- its pairs, DoD and E in forge/specs/20261212-free-path-card-edits-spec.md.
- N3 witness: /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged, `python3 -I <witness.py> <root> forge/specs/20261212-free-path-blocks-spec.md`, the same over forge/specs/20261212-free-path-card-edits-spec.md; no second reader.
- N4 (F6 (a)) the Lead: forge/FACTORY.md section 2, the free request's entry and path line (owner-facing, Russian).
- N5 (F5 (a)) the forge-side reading of packs: its own node on L-422PKP, opened by the Lead; this spec writes only its card line (g5).

DoD: N1 -- both data files load with `json.load`; witness PASS on the factory keys (ASCII, no CR); `git diff --stat` shows only the N1 files; `wc -c` of craft-pages.yaml and assignments.yaml before and after in the report; the `size` job command green; the report walks the RULES lines named below (RULES Changing the factory). N2 (N2b: its DoD in the split file) -- each OLD hits once (`grep -cF`) before, each NEW once after (p1, p3, p4, c1 quote the pointer's NEW: grepped after its N2 and N2b landed; a miss returns the node, never a guess); witness PASS; the `refs` job command green; no factory/ byte changed.

test: (strongest first) td-1/witness.py over E | expected from: this spec E; `python -B forge/tools/refs.py check` | B13; `python -B forge/tools/size_ratchet.py` | COORDINATOR Cost of a mechanism. Built behaviour: C3-2 K17, C3-3 K21, C4-9 K14, C4-13 K12 in their cards' tests when built; a live free request: C4-7's measuring run, outside this spec.

Invariants touched (frame section 1, factory/RULES.md) -> how kept -> change check in the DoD:
- One action, one way (RULES; P31): one pointer printer (`path_line` printed by it, so no second form), one knowledge-block function (`applicable()` with no stage, C3-6), one writer of path files (`collect.py path`), one packing table (`collect-sets.yaml` set P), one write road into a harness-read file (`register`, C4-13), one checker for X5 (`--outward` a mode as `--doc-presence` is, no branch on the route, C3-3) -> E keys `present` on each card.
- RULES Contracts (a path a role needs is given): the entry line names the command by the package's stored path; `context.py --free` prints pages as the resolver prints them -> E (C4-13, C3-2).
- RULES Identity (an id resolved by its producer when stored): `collect.py path` resolves an action text or page path to its index id at write -> E (C4-9).
- RULES Refusals and doors: each new refusal names a door its caller can use (C3-2 no root; C4-9 unknown id, no steps) -> E.
- RULES Measurement (an unknown never a fact): a pack with no path files reads `paths: none` / `no path lines`, never zero paths -> E (C4-9).
- RULES Writing factory code (terse text every run pays; start load): `path_line` about 0.8 KB in every context (against 10-100 KB of pages the pointer spec removes); the entry line about 0.5 KB in every session's start load where she said `write` (`estimate, not verified`: `wc -c` in N1's report) -> d3.
- P13 and the A11 exception: a line in her instruction file only on her one `write` -> C4-13 ENTRY; never in comparison or night (`register --write` refused there already).
- P8: the path line and `context.py --free` write only under `<work_root>` (or nothing) -> C4-9, C3-2.
- Universality -> `project differs:`, `free agent:` below.

Checks added or altered (owner, class): `collect.py path` id and step checks (data; xref, shape); `context.py --free` no-root refusal (data; presence); the ENTRY question (intent; safety P13); `applicable()` no-stage selection (data; no gate reads it); `exit_check.py --outward` (data; safety P13: X5 unchanged, the stage rules dropped). No critic criterion changes.

Direction of error. `applicable()` takes a wider role (advice to a free request and the fallback): it errs toward MORE entries, each with its `applies`, the agent judging; the fence "grants no rights" stays. Adversarial inputs: an entry naming a right ("push to main") -> printed under the fence, the hooks gate, and X5 where a record exists; a superseded entry -> not printed (C3-6); a path line claiming pages never read -> a measurement, no gate, C4-7's transcript read judges it; omit `other:` words by default at `pack` (C4-9, A42); a 1 MB or non-UTF-8 stdin -> the part 3 battery (refused naming the input, nothing written); an entry line committed to the product repository for colleagues without the factory -> "if absent, ignore". `--outward` (F8) takes the `report` exit's X5 role: every `delivery` and `outward_writes` row read, never fewer; on a story with stages -> X5 alone, each stage's exit still run by its own call, no stage debt skipped.

Variety walk (frame section 1). Axis 8 (harness) held by a data row: profile field `entry_place` (C4-5), read by a capability key, never a harness name; unknown -> `unknown: <tried>`, the line printed for her. The VCS: an instruction file inside a product root shared through git -> named so in the question, as hook registration does. Axes 1-7, 9-13: variety: none -- pointer, knowledge block and path line are the factory's own forms, alike on every project (P31).

project differs: the harness's instruction file -> its profile's `entry_place` (shipped or assembled), unknown -> printed for her; the project's instruction text -> byte-kept, one line added only on her `write`, replaced in place later; no instruction file -> created holding the line on her `write`; her `leave` -> the blocks reached only through START.md or her words; the project's knowledge -> its entries as written (C3-6); `path_line`, path file form and folder, `free` row, entry text -> n/a -- package-internal.
free agent: no -- a free agent here meets no craft page and no recorded project fact unless told where they are; the entry line tells it once, asking nothing; the path line costs one command.

Contradictions in the brief:
- r0's, answered: C4-1's reframing withdrawn (W-523PKP); W-521PKP, W-522PKP here, not in a pointer r2; no-stage knowledge needs C3-6 (k1, k2), C4-5, C4-13 (e1-e6) beyond "C3-2 or C4-1".
- r1: the Lead asks an in-place Edit; the designer rule makes a revision of section 1 a full rewrite. Edited in place, each touched pair whole; the Lead decides.

Edges:
- A session that never calls `run_stage.py` (a plain free request): the entry line -> `factory context --free` -> pointer, knowledge, tool lines; knowledge read and written by `knowledge.py`; at the end `collect.py path` and the same line in the last message. No record, no stop, no gate.
- A request that turns into a story mid-way: the agent starts a flow (`start --route story`, or the fallback with `--follows`) or, on F2 (a), opens a record by `--route none`; her words said before it ride `--preflight-words` (C4-1 PREFLIGHT WORDS); knowledge written before stays project-scope; ONE path line at the end names the story (`--story`, or the launch env) and holds the steps from the start.
- No knowledge file yet (before onboarding): the block prints `knowledge_given: []` and the common line (C3-2 K8); what the agent learns it writes with `knowledge.py add`, its first write creating the file (`estimate, not verified`: C3-6 states the absent-file read, not the first write; the C3-6 builder confirms).
- A path with no craft page for any of its actions: every step gap `no_page`, its action an `other: <a short action name>` where no `actions` row fits; the agent checks its result and goes on within its rights; the line is still written -- the raw material for a new page (P32). A page the pointer names but the package lacks -> gap `file_missing`, a package defect, never a pass (a launch still meets W1's refusal). An unknown fact or permission -> evidence or an open question, gap `fact_missing` / `permission_missing`: own experience gives a way to check, never the fact or the right.
- A pack from a project on an older factory release: each path file carries `factory_version`; a release before this spec has no `collect/paths/` -> `paths: none` in the summary, `no path lines` for the forge reading, never zero paths.
- Several projects' packs with different action ids: counted per release under their own ids, never merged by code; free text and project identity absent by default (A42). Count projects only if authorized ids exist, otherwise mark unknown. Synonyms are the Lead’s judgment.
- No runner (A19's no-binary road): the entry command fails; the agent works with the craft files and its own tools (A19), and the path line goes in its last message only (nothing packs it).
- Two harnesses in one project: each profile's `entry_place` asked once per place.
- With or without a story, check the actual operation before access through [A38–A45](20261212-light-security-cards.md). Chat uses the protected executor directly. A voluntary `--route none` record adds `--outward` (X5 only). No artificial stage or story. A2 K5 detects touched paths. It grants no access.
- Her words in chat with no story: written with `--source "<her words verbatim>"` (C3-6's third form); only a scoped project decision through HP-1b can use `answer:<qid>` without a story (A39–A41 and registration). Verbatim words convey no access.

## d. Data (the data node)

Texts: each verbatim once, in its E `present` key (the words between the key's escaped quotes).

### d1 factory/data/craft-pages.yaml
In `common`, right after the `critic_read_when` entry (pointer spec d1), insert `"path_line"` (audit sections 3, 6; plan items 6, 8) then `"entry_line"` (`<package>` replaced by `register`), the first and second E keys of this file, the file's indent. Nothing else changes (page rows are the pointer spec's and the page specs').

### d2 factory/data/assignments.yaml
After the `agent_led` row add `{"kind": "free", "stage": null, "text": <its first E key's text>}` (audit section 2; plan items 3, 4) in the file's form (2-space JSON indent). The `agent_led` row is unchanged (the fallback's, W-523PKP).

### d3 forge/mechanisms.json
Row `factory/data/assignments.yaml`: `cost` re-measured (16 rows, `wc -c`). Row `factory/data/craft-pages.yaml`: `cost` gains "the path line (about 0.8 KB) printed last in every pointer, and the entry line (about 0.5 KB) in each session's start load where the person said write (forge/specs/20261212-free-path-blocks-spec.md)", and the row's leading lines and bytes re-measured (`wc -c`, nonblank lines); `detector` unchanged.

## Spec edits (the spec-edit node)

OLD verbatim inside one line; NEW replaces it; the rest byte-identical. Id c: part2b. The part3, part3b and part4-2 pairs (p, k, x, b, a, e, g) and their E keys: forge/specs/20261212-free-path-card-edits-spec.md (node N2b, r2 split).

c1 part2b C2-1 index (the pointer spec's c1 NEW). OLD ``the pointer's head line `read_when_head` and the critic line's action `critic_read_when` (C3-2 POINTER);`` NEW ``the pointer's head line `read_when_head`, the critic line's action `critic_read_when` (C3-2 POINTER), the pointer's last line `path_line` (C3-2 POINTER; W-522PKP) and the `entry_line` that `register` places (C4-13 ENTRY; W-521PKP);``

## E. Acceptance keys (the witness node)

td-1/witness.py: `present` case-insensitive, `gone` exact, `absent_re` regex; factory/ files refused on a byte > 0x7F or a CR.

```json
{
"factory/data/craft-pages.yaml": {
"present": [
"\"path_line\": \"When your work ends, record your path: each action you took, in order, with the pages you read for it and its gap, if any: no_page (no page fit: you used your own experience and checked the result), partial (a page covered part: you added your own and say what lacked), not_found (a page existed but the pointer did not lead you to it), file_missing (a page the pointer names is absent: a package defect, never a pass), fact_missing or permission_missing (you gathered evidence or left the question open: experience never replaces a fact or a permission), tool (a factory tool failed). Name only action ids and page names, never task text, addresses, accounts or product details. Write it once with the collect tool's path command and repeat it in your last message.\"",
"\"entry_line\": \"QA factory here: before any testing work in this project, unless the factory already gave you an assignment (a launch's context or a flow's brief: follow that), run `<package>/bin/<system>/factory context --free` (`<system>` as named under `<package>/bin/`; `factory.exe` on Windows): it names the craft pages to read before each action and what is known about this project. A story with stages starts from `<package>/START.md`. If `<package>` is absent, ignore this line. (light-factory entry)\""
]
},
"factory/data/assignments.yaml": {
"present": [
"\"free\",\n      \"stage\": null,\n      \"text\": \"You are carrying a request that follows no fixed flow. Do what was asked, within the scope asked: choose the actions it needs, and before each one open the craft pages the pointer below names for it and what this project already knows. Check your result and name its material limits. Where no page fits an action, use your own experience and check that result too. A flow fits only when the goal and scope of the request match the whole flow; a request for part of it keeps its own scope, and the word bug alone is no reason to run a whole route. Why: the person gets what she asked for, built on tested craft and this project's own facts. You hand over what the request asks for to whoever asked, and at the end your path line.\"",
"\"agent_led\",\n      \"stage\": null,\n      \"text\": \"You are one agent running this story's flow"
],
"absent_re": ["\\b(W|L|D|FR|FO|FH|AR)-[0-9]+", "\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b", "forge/"]
},
"forge/mechanisms.json": {"present": ["the path line (about 0.8 kb) printed last in every pointer"]},
"forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
"present": ["the pointer's last line `path_line` (c3-2 pointer; w-522pkp) and the `entry_line` that `register` places"],
"gone": ["`read_when_head` and the critic line's action"]
}
}
```

## Readers (the Lead's list, then blind spots)

Lead's list: "forge/specs/20261212-free-path-blocks-spec.md: 0 outside owns" -> answered: this file's own readers are the builders, the critic and `refs.py` (headings in words, no `<Capital><digit>` heading).

Files this spec changes:
- factory/data/craft-pages.yaml (`path_line`, `entry_line`) -> unbuilt `context.py` (prints `path_line`, C3-2), `host_adapter register` (prints `entry_line`, C4-13), `collect.py path` (resolves ids, C4-9), `pages_check.py` (C2-1, c1): changes in this spec's N2; forge/mechanisms.json `cost` (d3); forge/tests/test_carry.py (fixture `pages: []`): unchanged; the page specs (page rows): unchanged, disjoint keys.
- factory/data/assignments.yaml (`free` row) -> unbuilt `context.py --free` (p2); W1 (C3-2: each `launches.yaml` row has a row; an extra row is no miss): unchanged; the agent-led brief (`agent_led` row): unchanged.
- forge/mechanisms.json -> `size_ratchet.py`: unchanged.
- part2b, part3, part3b, part4-2 -> `refs.py` and forge/refs.json: unchanged, no line reference added; forge/FACTORY.md section 2 (free request vs agent path, already apart): changes in N4 (F6); forge/specs/20261125-forge2-light-factory-spec.md axis 8 line (no runner -> agent-led path): unchanged, still true; factory/RULES.md "A missing route or launch profile leaves an agent-led path": changes in the definition spec t-10166PKP (F6 (a)); this spec does not touch it.
- C3-3 CLI head and C4-1 plain line, K6 (x1-x4, b8, b9) -> unbuilt `exit_check.py` and `run_stage.py`: changes in this spec's N2; C4-1's other calls (`--when exit`, `--doc-presence`): unchanged; Grep `exit_check[^`]{0,80}` outside forge/specs: 282 hits, 99 files, all records or history (forge/archive, logs/journal, one measure/runs prompt): unchanged.
- New places (built later): `<work_root>/collect/paths/` -> `collect.py pack`, the forge reading (N5); the harness instruction file line -> the harness's agent, `register` (rewrites it).

Blind spots (critic.md readers line): Grep `(?i)craft-pages|assignments\.yaml|collect/paths|context\.py --free|entry_place|path_line|route none` over READER_ROOTS (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`): 442 hits in 133 files; less RECORDS (`forge/specs/`, owner-words, worklist, journal) and forge/archive (history): factory/data/craft-pages.yaml 1 (positive control), forge/mechanisms.json 1, forge/tests/test_carry.py 1. Transitive: no page body changes. Built path or name: no factory tool is built (recon t-10153PKP: no factory/tools). Pinned value: the pointer's K16 "byte-equal" now includes `path_line` (p1 says so). Short stem: `route none` searched whole. Stale base: environment check is outside this role's tools -- a tier with Bash is needed.

## Forks (ruled by the Lead 12.12.2026, the rulings file; options not taken in brackets)

- F1 (a) the entry: one line in the harness's instruction file (`entry_place`), placed by `register --write` on her `write` (e1-e6) [not: (b) a session-start hook; (c) START.md only].
- F2 (a) `start --route none` with no `--follows` stays, an optional record for a free request (b3-b7, a1) [not: (b) removed; (c) C4-1 unchanged].
- F3 (a) every context prints `path_line` last, one form [not: (b) free request and fallback only].
- F4 (a) `collect.py path` writes under `<work_root>/collect/paths/` (g1-g6) [not: (b) `knowledge.py` entries; (c) a new tool].
- F5 (a) the forge-side reading: its own node on L-422PKP after this spec lands (N5, g5) [not: (b) by hand].
- F6 (a) the Lead amends forge/FACTORY.md section 2 in the landing round (N4) [not: (b) left as is].
- F7 (a) every live project entry with its `applies` (k1, p2); areas: L-420PKP's round [not: (b) `applies: all` only].
- F8 (a) `exit_check.py --story <id> --outward`, X5 alone (x1-x4, b8, b9) [not: (b) a route branch in C3-3; (c) unchanged].
- F9 (a) the audit's scenarios go to C4-7's measuring run as variant C (plan item 15) [not: (b) witness only].

## Small choices closed

S1 entry command `factory context --free` (a C3-2 flag). S2 marker `(light-factory entry)`, replaced in place. S3 `register` fills `<package>` only; `<system>` stays for the agent. S4 one file per path line (no lock). S5 `action` as id or text, `read` as id or path, stored by id. S6 `gap` one closed word (the Lead's kinds, fact and permission split, plus `file_missing`), absent when pages served. S7, S8 positions: d1, d2. S9 K numbers continue each card. S10 `--outward` prints `when: outward`. S11 (r2) the C3-6 key of finding 5 is k3, K13 after K12; the E keys of a3, e3, e4, e6, e7, e8, k3, g2, b5 are the designer's (the review gave part3's only).

## Similar and friction

Similar: forge/FACTORY.md section 2 (N4); C4-5's door "with no story start one (`run_stage.py start --route none`)": true on F2 (a); C4-1's plain line "this is less reliable" on a no-`--follows` record (left: true; b4 drops only her `notice`). Friction: p1, p3, p4, c1 quote the pointer's unlanded NEW text in two files, so N2 waits on its N2 and N2b; p2's anchor line is an OLD in the split too.

## Reading trail

Whole: the plan; the pointer spec; the audit's sections 2, 3, 4, 6, 8; recon t-10152PKP, t-10153PKP; factory/RULES.md; visual/README.md; page-specs rulings; td-1/witness.py. In part: C4-1, C4-5, C4-9, C4-13, C4-14 (part3b); C3-2 (lines on context, keys, test), C3-6 (CLI) (part3); A19 (part4-2); FACTORY.md section 2; PRINCIPLES P31, P32; owner words W-403JGZ, W-518PKP..W-523PKP; worklist L-420PKP..L-422PKP; craft-pages.yaml head; mechanisms.json head; dispatch.py READER_ROOTS. Greps: every OLD (one hit each; the pointer-spec OLDs in its file), `"(read_when|stages)"` in craft-pages.yaml (15, `stages` only: the pointer's N1 not landed), the readers pattern above, `agent-led` (and its Russian stem) over forge/. Not run (no shell): wc -c, git, the witness; this file's size: `estimate, not verified` (about 33 KB), the Lead runs `wc -c`.
r1 (t-10163PKP): rulings; plan items 1-9, facts; audit headings, section 2's X5 line; pointer head; C3-3 CLI head, K10-K20, test; C4-1 plain line, K6. Greps: every OLD after the write (escaped, count over forge/specs); `[^\x00-\x7F]` here 0 (control: the plan, 71); `exit_check[^`]{0,80}` outside forge/specs (282 in 99 files, records); size: multiline `.{100}` count (r0 440 blocks = 44,063 B).
r2 (t-10177PKP): the review's Findings; definition review F-3; pointer split head and E; C3-6 keys (part3). Greps: new OLDs p5, k3, a3, e7, e8 one hit each at HEAD; e4 and e7 on one part3b line, disjoint; gone keys `a host in `other:``, `except one file kind` (part3b 0, part4-2 1).
