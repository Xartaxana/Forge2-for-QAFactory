# Review: free-path blocks spec r1 (t-10173PKP, critic)

Spec: forge/specs/20261212-free-path-blocks-spec.md (r1, 39,866 B). Base: HEAD 1e7ac826 (HEAD moved from b0cc5164 during the review; every count and the witness re-run at 1e7ac826).

## Verdict lines

- spec: blocker -- 4 blocking findings (1-4); failure_class: capability
- section 1 Scope, nodes, invariants, variety: blocker -- findings 1, 3, 8
- section d (d1, d2, d3): fit_with_fixes -- finding 6, 7
- Spec edits: blocker -- findings 1, 2, 4, 5
- section E: fit_with_fixes -- keys pass on the scratch build; new keys for findings 1-5
- Readers: fit_with_fixes -- finding 10
- Small choices S1-S10: fit -- each matches its pair (S2 e4, S6 g1, S10 x2)
- Similar and friction: fit -- the friction (pointer NEW) is gone: the pointer landed, its NEWs hit once at HEAD
- r1 cut (anchors e1, e2, e4, e5, b4, b6, g1): fit -- each hits once, inside its card (C4-5 profile, C4-13 ASSEMBLE, register, project differs, C4-1 notice, K6, C4-9 Delivers); r0 to r1 word diff loses no meaning (g1 dropped "a free request, the agent-led path, a launch", covered by "any path")
- F1: fit_with_fixes -- findings 1, 3, 4
- F2: fit
- F3: blocker -- finding 2
- F4: fit_with_fixes -- finding 9
- F5: fit
- F6: fit
- F7: fit_with_fixes -- finding 5 (no C3-6 key)
- F8: fit_with_fixes -- finding 8
- F9: fit
- one road: blocker -- finding 2 (the path-line command reaches the free and agent-led contexts one way, stage contexts not at all)
- factory node (`project differs:`, `free agent:`): fit -- both answered in section 1; b7, e5 carry the card lines
- VARIETY: fit -- axis 8 by the `entry_place` data row, unknown printed, never blocked
- tests (Q5): fit_with_fixes -- finding 5
- DUPLICATION AND CONSISTENCY: none found: one printer, one function, one writer; grep of `register --write`, `applicable`, `collect.py path` NEW texts over part3/part3b; the gap list lives in `path_line` prose and C4-9's closed list (note, no finding)
- CODE QUALITY: n/a -- no code
- class completeness: walked: every context that prints `path_line` (stage, relaunch, critic, free, agent-led: finding 2); every session that reads the instruction file (free, agent-led, a launched stage: finding 1); every file `register` writes (finding 3, 4); every new key and its test line (K12, K14, K17, K21: finding 5)
- probe: none -- a spec gate, no code or tree to mutate
- audit fixes plan items 2-6: carried -- item 2 in the landed `agent_led` row (fresh-context critic, else a pass saying no independent check ran, missing guarantees named); 3, 4 in the `free` row; 5 in x1-x4, b8, b9; 6 in `path_line` gap kinds plus the `free` row's own-experience line

## Findings

1. BLOCKING (P13 class: a foreign assignment). The entry line sits in `CLAUDE.md`, which claude-code loads in EVERY session in the project, a factory launch included, and says "with a story or without, run ... `factory context --free`". A `plan` performer launched by `host_adapter` then runs it and gets the `free` row ("a request that follows no fixed flow ... keeps its own scope") and every project entry unscoped by stage beside its stage assignment; the agent-led agent gets it beside its `agent_led` brief. p2 lists "no ... launch env" as an input, K17 tests only "with no launch env": the launch-env case is silent. Fix (blocks): E `entry_line`: replace `with a story or without, run` by `unless the factory already gave you an assignment (a launch's context or a flow's brief: follow that), run`. p2 NEW: after `writes nothing:` insert `with a launch env (`FACTORY_KIND` set) or a story whose flow already runs, refused, door "your assignment is the context the factory gave you (`context.py` reprints it)";`. p3 NEW: append `; a launch env -> refused with its door, nothing printed`. E part3 present: `with a launch env (`factory_kind` set)`.

2. BLOCKING (RULES Contracts; one road). `path_line` (every context, F3) says "Write it once with the collect tool's path command", but the stage, relaunch and critic contexts' tool lines (part3 C3-2, "the tool command lines (`record.py`; ...") name no `collect.py path`; only p2 (free) and b1 (agent-led) add it. A stage agent cannot find the command; flow paths go unrecorded, so N5 ranks free paths only. New pair p5 (part3 C3-2): OLD ``as C3-6 gives them; AR-8)`` (1 hit at HEAD) NEW ``as C3-6 gives them; `collect.py path` for the path line, C4-9 (W-522PKP); AR-8)``. E part3 present: `` `collect.py path` for the path line``.

3. BLOCKING (frame line contradicted; recon). part4-2 A11's frame line allows "one file kind: the hook registration fragment ... into the profile's `registration_place`"; part3b C4-13 register ends "the one factory write to a harness config (A11)". e3, e4 add a second factory write into a harness-read file, and section 1 cites "the A11 exception" that does not cover it. A builder reading A11 refuses or tests against the entry write. New pair a3 (part4-2 A11): OLD ``except one file kind: the hook registration fragment, which `host_adapter.py register --write` writes into the profile's `registration_place` after the person's one yes,`` (1 hit) NEW ``except two file kinds, both written by `host_adapter.py register --write`, each after the person's one yes for its place: the hook registration fragment into the profile's `registration_place`, and the factory's one entry line into its `entry_place` (C4-13 ENTRY; W-521PKP),``. New pair e7 (C4-13): OLD ``the one factory write to a harness config (A11).`` (1 hit) NEW ``one of the two factory writes to harness-read files (A11; the other the entry line below).``

4. BLOCKING (P13). After e4 one `register --write` writes the hook fragment AND the entry line; the existing gate "only on a person-sourced `write` for that place" names one place. Input: `hook_registration.<settings place>` = `write`, `hook_registration.CLAUDE.md` = `leave` -> output under e4: the entry line written into `CLAUDE.md` against her `leave`. Fix: e4 NEW, before `the one line ending`: `each of the two written only when its own place's `hook_registration.<place>` holds her `write`, the other skipped and named in the output;`. e6 K12: append `; hooks `write`, entry `leave` -> the fragment written, no entry line`.

5. Fix before merge, not blocking (Q5). K12 (e6) gets no row on C4-13's test line; k1's no-`--stage` door gets no C3-6 key (K17 reaches the function through `context.py`, not the CLI). New pair e8: OLD ``loads} (K11) | hooks plan section 3, owner 24.11, W-408JGZ,`` (1 hit) NEW ``loads} (K11), entry {one question, appended, replaced after an upgrade, file created, `leave`, `unknown` printed, per-place write} (K12) | hooks plan section 3, owner 24.11, W-408JGZ, W-521PKP,``. A C3-6 key: `applicable` with no `--stage` -> every live project entry with its `applies` and rank; with `--story` and no `--stage` -> the story's added.

6. Not blocking. d3 leaves craft-pages' measured cost "579 nonblank lines, 25087 bytes" stale: after d1 the scratch file holds 581 lines, 26312 bytes. Fix: d3 adds "re-measure the row's leading lines and bytes (`wc -c`, nonblank lines)".

7. Not blocking. e3 tells her "about 0.4 KB"; section 1 and d3 say about 0.45 KB. Measured: 416 B raw, 484 B with a 26-character package path (scratch build). Fix: e3 `about 0.4 KB` -> `about 0.45 KB`.

8. Not blocking. Direction of error says "the hooks and X5 still gate"; on a free request with no record X5 never runs (no story); `outward_write` judges by C4-5 K2's roots and `permissions` rows alone (part4-2 A2 K5). Fix, an Edges line: `A free request with an outward write and no record: `outward_write` judges it by roots and permissions alone (A2 K5), no X5; an agent wanting X5's delivery check opens a record (`--route none`) and runs `--outward`; the minimum protection on any path is the audit fixes plan item 13's node.` and "the hooks and X5 still gate" -> "the hooks gate, and X5 where a record exists".

9. Not blocking (privacy edge). K14's "a host in `other:` words -> its token": C4-9's redaction class is "a host in a URL"; a bare host would pass to her summary unredacted, and a test built on one fails or widens the class. Fix: g2 `a host in `other:` words` -> `a URL in `other:` words (C4-9's host class)`.

10. Not blocking (readers). "factory/RULES.md 'A missing route ... leaves an agent-led path': unchanged, still true" is false after b5, b7 (no route -> a free request); the definition spec t-10166PKP rewrites it (its F6 (a)). Fix: `changes in the definition spec t-10166PKP (F6 (a)); this spec does not touch it`. Stale base: measurable now (HEAD 1e7ac826 tracks its origin branch).

## Seam and class notes

d1 touches `common` only; the page wave of b0cc5164..1e7ac826 grew craft-pages.yaml by 141 lines without touching `common` (keys at HEAD: rule, manifesto_goal, read_when_head, critic_read_when, critic_criteria): disjoint. N4 waits on t-10166PKP's FACTORY section 2. Neighbour walked, no finding: the entry line holds the stored absolute package path in a file shared through git; the hook fragment already does and the question names a product root (e3).

## Spot-checks

- Every OLD (35, g1 twice) hits once at 1e7ac826, every NEW 0 times; control: a line copied from each file counts 1, the same line plus a NUL counts 0.
- Witness over E on the scratch build: PASS; control: the same witness on the unchanged checkout prints 58 failing lines.
- NEW texts carry no line reference: `refs.line_ref_tokens` over all NEWs empty; control `context.py:58` found.
- `set` with `answer:<qid>` and no story is refused (C3-6 `set`: "unqualified with no `FACTORY_STORY` -> refused"): k2 holds.
- C4-9 Delivers holds items (1)-(5): (6) in g1 continues.

## Trail

Read: the spec, r0 (`git show 02ac1da2:`), rulings (free-path and definition sections), audit fixes plan, witness, PRINCIPLES P13, P25, P31, P32; RULES headings; A11, A2 K5; C3-2 tool lines; C3-6, C4-9, C4-13 (awk extracts); mechanisms.json rows; assignments.yaml `agent_led`.
Commands (scripts in scratchpad/t-10173PKP-s): `pairs.py` (35 pairs), `count.py` at 1e7ac826 (all `OLD@HEAD 1 NEW@HEAD 0`), `ctx.py` (anchor cards), `apply.py` into scratchpad/t-10173PKP-1 from `git show 1e7ac826:` (sizes: path_line 766 B, entry_line 416 B, free text 728 B, assignments 9132 B, craft-pages 26312 B), `python3 -I td-1/witness.py <scratch> <spec>` -> `PASS`, exit 0; diff scratch vs HEAD: only the two common lines, the free row, the two cost fields; grep counts for fix OLDs: 1, 1, 1, 1.
