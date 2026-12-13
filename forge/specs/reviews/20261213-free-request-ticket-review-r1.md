# Review r1: spec 1a, the ticket of a free request (L-430PKP; critic t-10259AMX)

Spec: forge/specs/20261213-free-request-ticket-spec.md (38,130 B, t-10257AMX). Against: plan v5, seams file (rulings binding), plan review r1 N2/N5, D-69AMX, factory/RULES.md, frame, part3 C3-2, part3b C4-1/5/6/9/13. Base: HEAD a2618ad1 (`base a2618ad1 is origin/main: n/a -- no origin/main ref in this clone`).

## Verdict lines

- spec 1a: blocker -- 9 blocking findings (F1-F9), each with a replacement; failure_class spec (F6: recon).
- OLD/NEW pairs: fit -- all 25 card OLDs and the N-R OLD hit once at HEAD; applied in spec order each OLD hits once at its turn, each NEW once after, 0 non-ASCII (script in the trail).
- 300 B bound: blocker -- measured 285 B with `LOCAL-7` (89 + 196, `wc -c`), but 339 B at the 64-byte ticket the NUMBER RULE allows (F1).
- edges: blocker -- F2, F3, F4; the other rows are decided.
- readers: blocker -- F6, F9.
- project differs / free agent: blocker -- F4 (a fixed form); F9 (free agent line, non-blocking).
- RULES headings: blocker -- F7, F8; One action one way and Refusals and doors touched, unnamed (F5, F11).
- one road (Q12): blocker -- F5, F4.
- VARIETY: blocker -- F4 (her `LOCAL-12` refused), F2 (`unknown` as a fact).
- architecture: blocker -- AR-5 touched, not named (F5).
- tests (Q5): fit_with_fixes -- F10, F1 (a pin on a measured constant).
- DUPLICATION AND CONSISTENCY: blocker -- F5 (a second profile reader and a second row for one fact); none else found: `(?i)\brefile|journal(\.py)? tickets` and `free_start|free_refile|path_end|session_id_from|requests/journal` over READER_ROOTS less RECORDS and archive -> 0 (control `journal file`: 8 files).
- CODE QUALITY: none found: plan gate, no code.
- forks: fit -- F1-F8 match the seams rulings; spec 1b drifts from rulings F3/F4 (F5).
- ratchets: none raised.
- class completeness: walked session equality (known/unknown), end attribution order, bound vs input cap (magnitude), id form (prefix collision, case, leading zero, encoding, empty), readers of `--free` stdout and of the "writes nothing" value, siblings in C3-2 (test row, free agent line), the 1b twin (row, function, probe, `end` id).
- probe: none -- plan gate (spec), no code to mutate.

## Findings

**F1 (blocking; spec) -- the 300 B bound fails for allowed tickets.** Assigned: 278 B + ticket; named: 275 B + ticket. NUMBER RULE (j1) allows 64 B -> 339 B, yet c2 says "at most 300" with no condition; section 1 itself says it holds only to 22 B. K20 pins "both 285 bytes" (a pin on a measured constant). The not-recorded line's `<why>` is unbounded. Replacement: c2 `(285 B with LOCAL-7; at most 300, ...)` -> `(275 B of constants plus the ticket's bytes: at most 300 B for a ticket up to 25 bytes; a longer number she named adds its own bytes -- the Lead's reading of success 4)`; K20 `both 285 bytes` -> `the two lines at most 300 bytes; a 25-byte named ticket -> at most 300 bytes`; the not-recorded `<why>` from a closed set `busy` | `unwritable`. Alternative: NUMBER RULE cap 25 B (a refusal of her form; not recommended). The bound is the Lead's (plan v5), so the reading is the Lead's.

**F2 (blocking; spec) -- two unknown sessions are one session.** j1 SESSION: "a later `free_start` of the same `session` ends the earlier one". With no session id both sessions write `session: unknown: V unset`. Input: sessions A and B on Codex, A `--free` -> r1, B `--free` -> r2. Output: `tickets --ticket <t>` prints r1 `ended` while A works on it -- a join by equal unknown text plus line order, the edge the dispatch forbids. C4-6 TURN UNIT already rules the class: "a value beginning `unknown:` is never summed across launches either (two harnesses write the same `unknown:` text)". Replacement in j1: `one session holds one free request at a time: a later free_start of the same known session ends the earlier one with no path line; a session beginning unknown: equals no other line's (as TURN UNIT), so such a request reads unknown in tickets --ticket until a path_end names it; never a pairing by time alone.` `--ticket` state `<ended|open|unknown>`. K9 row: `two starts with session unknown: V unset -> neither ends the other, both read unknown`. Edge row "a second `--free` in one session": "a known session".

**F3 (blocking; spec) -- path end can name a superseded request.** j1: "`request` the latest `free_start` of the same `session` that no `path_end` names yet". Trace R1, R2 started in S; end 1 -> R2; end 2: read as "the latest not yet named" -> R1, which R2's start already ended. K9 rows ("R1 then R2, one end -> R2"; "a second end -> none" with one R) do not tell the readings apart. Replacement: `request: the session's latest free_start when no path_end names it yet, else none (an earlier start is already ended by the later one)`; K9 adds `R1 then R2 in S, two path_end -> R2, then none (never R1)`.

**F4 (blocking; spec; one road, variety) -- `LOCAL-<n>` is fixed and refuses her number.** NUMBER RULE: "a `LOCAL-<n>` no ticket holds -> refused, door 'omit it'". Input: a project whose tracker key is `LOCAL`; she says "this is LOCAL-12". `--free --story LOCAL-12`, `refile --to LOCAL-12`, `start --story LOCAL-12` all refuse; her number is never usable, and the factory's next `LOCAL-13` can later merge with her real LOCAL-13. The refusal is not needed for uniqueness: the assigner takes n above every held ticket, and an as-given ticket is held from its line on. RULES Universality (Every form a default) needs a road for her word. Replacement j1: drop the refusal; `else as given (her form, never parsed; held from that line on)`; assigned = `<prefix>-<n>`, prefix the C3-6 key `ticket_prefix` (default `LOCAL`, `absent_means: LOCAL`, her word sets it), n one above the highest n of held tickets `<prefix>-<decimal>`, ASCII case-folded, leading zeros read as the number. Pair on C3-6's key table (part3, B's owns). Drop the unheld-`LOCAL` rows from c4, c5, d2, d3, j2 (K10), j4, the edges table, adversarial inputs; c6/j5: `LOCAL-<n>` -> `key ticket_prefix, her word`; axis 6 "held by key".

**F5 (blocking; spec, seam; AR-5) -- one session identity, two roads.** 1a: row `session_id_from` (h1), read by `journal.session_identity()` in journal.py. 1b section 3: row `session_env`, `host_adapter.session_id()`, C3-3 `session = host_adapter.session_id()`, C4-13 probe step 3(e) proves `session_env`. Seams: F4 "1a writes the row; 1b reads it"; F3 "identity from `journal.session_identity()`". Both specs land together (seams F8), so the profile gets two rows for one fact, a second profile reader outside `host_adapter` (AR-5; RULES One action, one way: "a fact with a reader function is read only through it"), and an assembled `session_id_from` that no probe proves. Replacement 1a j1: `SESSION (journal.session_identity(), the one function every bound writer calls): the active profile's session_id_from (C4-5) as host_adapter reads it (the profile's one reader, AR-5), ...`; h1 adds `read through host_adapter`; section 1 invariants add AR-5 and RULES One action, one way. 1b (the Lead's joint apply, critic t-10260AMX): `session_env` -> 1a's `session_id_from`, C3-3 `session = journal.session_identity()`, probe 3(e) proves `session_id_from`.

**F6 (blocking; recon) -- a code reader of `--free` is missed.** Part2 C0-4 `prepare` (`measure/tools/arm.py`) runs the clone's `context --free` once and parses its stdout (fence line, common line, sha256). After 1a it writes a `free_start` in the clone and takes a number. The measured `free+factory` agent's own `--free` then lists `<that ticket> <date>: no words recorded` as an open task: a phantom task steering a measured run. Section 1 "no code parses `--free` stdout" is false. Replacement: node B owns part2 (C0-4) too; pair after `keeps the knowledge block it printed: ...`: `, then removes the clone's <work_root>/requests/ that call made (the run's own copy, P8; the measured agent meets no request it did not start)`; a C0-4 key row; section 1 Contracts: `one code reader of --free stdout: C0-4 prepare (fence to common line; the TICKET block after it unread)`; section 3 adds part2.

**F7 (blocking; spec) -- N-R names the wrong carrier.** RULES: "A story's spend is the sessions its own journal names -- a record of what the factory launched, of the free requests filed under its ticket ...". Those lines live in `<work_root>/requests/journal.jsonl` (F1 ruling), not the story's journal. Replacement: OLD ``the sessions its own journal names -- a record of what the factory launched --`` (1 hit) NEW ``the sessions its own journal and the request journal name -- a record of what the factory launched, of the free requests filed under its ticket and of the paths an agent led in it (C4-6) --``.

**F8 (blocking; spec) -- the start-load offset rule is unanswered.** RULES Writing factory code: "factory text added to a role's start load removes at least as much". Section 1 answers only the threshold ("`stage_start_load` is unset"). Replacement: `RULES Writing factory code (start load): the free agent's start load grows by the TICKET block (at most 300 B) and, with no number named, the list (about 1.1 KB at most); nothing is removed; the addition stands on <the Lead's ruling, quoting plan v5 success 4 and W-560AMX> -- or the bytes removed are named.`

**F9 (blocking for the test row; spec; class) -- C3-2 siblings left stale.** The C3-2 test row still says `free path {`--free` bytes and no write` (1 hit at HEAD). New pair c7: OLD ``free path {`--free` bytes and no write`` NEW ``free path {`--free` bytes and no write but its `free_start` line (K20)``. Non-blocking c8, `free agent:` line: OLD ``the role reads the rest, no launch refused for size.`` (1 hit) NEW: OLD + ``Its ticket (L-430PKP): one journal line, at most 300 B, the open-task list when no number was named, one `refile` call when the agent files it.``

**F10 (non-blocking; tests) -- duplicate rows.** `journal.path_end` is internal; its door is `collect.py path`. K9 repeats K15 (second end `none`, no session id, launch env, busy); K9 repeats K20 (launch env, unwritable). The NUMBER RULE forms (`../x`/`a/b`, unheld `LOCAL-9`) are tested at K10, K20 and K23. Cut weakest first: K9's path-end session rows (keep K15); the form table stays at K10; K20, K23 and K15 keep one junction row each (`a refused form -> refused, nothing written`).

**F11 (non-blocking; edges, battery) -- undecided neighbours.** (a) A ticket that is not UTF-8 or empty: j1 adds `not UTF-8, empty or holding a control byte -> refused, door ...`, plus K10 rows. (b) Two held spellings that differ only by case (`stories/abc`, `stories/ABC`): `the exact spelling first, else refused naming both`. (c) A `--route none` record ("its route's last stage exited" is true at once): `a --route none record: open while a request is filed under it`. (d) `refile` with neither flag exits 2 with no door: `door "name --to <ticket> or --about <words>"` (RULES Refusals and doors). (e) `--free --story X --request R`: `refused, door "one of them"`. (f) `tickets` takes "the latest `at` ... of their story journal" for every held ticket on each unnumbered `--free`: `the story journal's last line, read from its end` (W-559AMX: no slowdown).

**F12 (non-blocking; one road) -- "wherever one enters" overclaims.** `next`, `resume`, `exit_check.py --story` take ids without the resolver. 1b's `exit_check` line stores `story` as typed: on Windows `proj-3` opens `stories/PROJ-3` and the page shows two tickets. Replacement in the P31 bullet: `wherever a ticket id is first stored (...); spec 1b's exit_check line stores its story through journal.resolve_ticket` (1b's C3-3 passage, at the joint apply).

## Seam and class notes

- S1-S5: S1 three kinds, kept; the exit-check line is 1b's (ruling F3). S2: `path_end` carries `request` + `story`, not `ticket`. 1b reads "each with `ticket`" and must take the request's ticket by S4. S3, S4, S5 kept.
- 1b names `refile` for 1a's `free_refile`, and 1b's own text says 1a's names win. 1a's `end` id (`e-`) has no reader in 1b: 1b's fallback finds a transcript only by the start id, so an end with an unknown session cannot be placed (RULES Continuity: every field has a reader). Either 1b adds a `path end <end>` search or 1a drops `end`. Both belong to the joint apply (seams F8) and to critic t-10260AMX.
- In-flight specs: the free-path-card-edits text is mostly on part3 at HEAD (its K-row on line 77 is the F9 sibling). The PDCA spec cites r2's t52/m45 (F6 ruling: its session).

## Spot-checks

- Every OLD hits once at HEAD, and applying in order keeps each later OLD unique: reproduced (trail).
- TICKET bytes 285: reproduced by `wc -c` (line 1 89, line 2 196).
- `refile` 0 hits: reproduced, with control.
- `C3-2` readers "31 in 5 files": now 32 (worklist.yaml 14 vs 13; a record added since). Harmless.
- K numbers K20 (C3-2), K23 (C4-1), K8 (C4-5), K9/K10 (C4-6), K15 (C4-9) are free at HEAD.
- C4-9 K7 `skipped: unknown file`: confirmed.
- Not checked: the 1b body beyond its sections 1-3 (another critic's).

## Trail

Read: spec, seams, plan v5, architect answer, plan review r1, RULES 26-102, C3-2, C4-5, C4-6, C4-1/C4-15 (search), frame 2f/AR-5, C0-4 `prepare`, 1b sections 1-3, W-522PKP, W-541PKP..W-546PKP, assignments `free`.
Commands: `scratchpad/t-10259AMX-1/olds.py` -> 25 card OLDs `count 1` (c1, c2 line 64; c3, c4 line 70; ...; f1 line 151), `N-R count 1`. `apply.py` -> every pair `NEW count after 1 non-ascii 0`. `printf <block> | wc -c` -> 285; per line 89, 196. `rg -i -c '\brefile|journal(\.py)? tickets'` over READER_ROOTS less RECORDS and archive -> no output; control `journal file` -> 8 files. `rg -c '\bC3-2\b'` -> FACTORY.md 2, worklist 14, mechanisms.json 3, owner-words 12, ci-jobs 1. `grep -c -F` of the F7 and F9 OLDs -> 1 each. Key-number scan per card -> free.
