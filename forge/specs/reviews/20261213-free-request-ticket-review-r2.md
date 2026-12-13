# Review r2: spec 1a after its fix round (L-430PKP; critic t-10263AMX)

Spec: part B `forge/specs/20261213-free-request-ticket-spec.md`, part A `forge/specs/20261213-free-request-ticket-spec-cards.md` (t-10261AMX). Against: review r1 (F1-F12), seams file "Rulings after the critics r1". Companion 1b: the seam only. Base: HEAD 733fe558 (`base 733fe558 is origin/main: no` -- origin/main 5e9d1cd9, not fetched; the spec commit 25e95d43 differs from HEAD by one journal file only).

## Verdict lines

- spec 1a: blocker -- 1 blocking finding in 1a (N1, failure_class spec), and 1 seam finding blocking the joint apply on 1b's text (N2, failure_class spec, owner 1b's fix round); each with its replacement; the rest non-blocking.
- r1 findings: F1-F12 all fixed (where below); F12's 1b half not landed (S2).
- seams rulings after r1: 1a side met (one identity, `printed:<id>`, F9 (a), F10 (a), F11 (a)); F10's "named to her in the PR" has no carrier (N3); 1b side of F11 and F2 not met (N2).
- OLD/NEW pairs: fit -- 31 OLDs (30 card pairs + N-R) hit once at HEAD; applied in spec order each OLD hits once at its turn, each NEW once after, 0 non-ASCII; then 1b's pairs on the shared files (m1-m22, m24-m29) each hit once after 1a, m23 OLD once (seams 1a F8 order holds).
- 300 B bound: fit -- 300 B at a 25-byte named and a 22-byte assigned ticket, 285 B with `LOCAL-7` (`wc -c`).
- edges: fit_with_fixes -- N5 (doors).
- readers: fit -- part2 added with its readers; base measured above.
- project differs / free agent: fit -- c6, j5, c8, section 1 lines.
- one road (Q12): fit_with_fixes -- 1a: one resolver, one session function; 1b does not call the resolver (S2, a fix with owner).
- VARIETY: fit -- her `LOCAL-12` as given, never a bare `unknown`; 1b's no-id writers: N2.
- architecture: blocker -- N1 (AR-5 "alone" and "not probed" contradicted by 1b's probe).
- tests (Q5): fit_with_fixes -- N4 (a duplicate row).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N4; none else found: `resolve_ticket|session_identity|session_env|host_adapter.session_id` over 1b's two parts (`session_env` 0 outside forge's own `write_session_env` reader line, `resolve_ticket` 0; control `session_identity` 6 in part B).
- CODE QUALITY: none found: plan gate, no code.
- ratchets: none raised.
- class completeness: walked each r1 fix's siblings (F5 -> h1, section 1 AR-5 line, a1/a2, 1b m2/m17/m21/G2; F2/F11 -> every 1b bound writer; F11 (a) doors -> every NUMBER RULE refusal and the k1 door; F10 -> K9/K20/K23/K15/K10 rows; F1 -> c2, K20, R hand pass; F12 -> 1b's stored story).
- probe: none -- plan gate (spec), no code to mutate.

## r1 findings, fixed or not

- F1 fixed: c2 (275/278 B + ticket, 25/22 B, longer adds its bytes), K20 bound rows (c4), `<busy|unwritable>` (c2, j1); bytes reproduced.
- F2 fixed: j1 SESSION `printed:<id>`, `--ticket` `<ended|open|unknown>`, K9 two printed sessions, edges row "one known session".
- F3 fixed: j1 `request` rule, K15 (p2) R1/R2 -> R2, then none.
- F4 fixed: j1 as given, k1 `ticket_prefix`, case-fold and zeros (K9 `local-07` -> `LOCAL-8`), unheld-LOCAL rows dropped (c4, d2, j2, adversarial), c6/j5, axis 6.
- F5 fixed on 1a's side: j1, h1, section 1 AR-5 line; 1b dropped `session_env`; sibling left: N1.
- F6 fixed: e1-e3, node B owns part2, Contracts line, section 3.
- F7 fixed: N-R pair, my replacement verbatim.
- F8 fixed by ruling F10 (a): section 1 start-load line; carrier of "named to her": N3.
- F9 fixed: c7, c8.
- F10 fixed: path-end rows only in K15, the form table in K10, one refused-form row each in K20, K23, K15; a new duplicate: N4.
- F11 fixed: (a) j1, (b) j1 + K10, (c) j1 open, (d) j1 door, (e) c1 + K20, (f) j1 tickets; the (a) door: N5.
- F12 fixed on 1a's side (P31 bullet); 1b's half: S2.

## Findings (new)

**N1 (blocking; spec; F5 sibling, AR-5) -- h1 says the row is read by SESSION alone and not probed; 1b's m17 probes it.** Cards file h1: "read through `host_adapter` (the profile's one reader, AR-5) by C4-6 SESSION alone; ... not probed: a variable unset at use reads as absent". 1b m17 (C4-13 step 3(e)): "(a)'s receipt also holds the child's `session_id_from` value: equal to `result_session` -> `session_id_from` proved." Both land in one joint apply (seams 1a F8): C4-5 then forbids a reader C4-13 adds, and states "not probed" for a row C4-13 proves; a builder of `host_adapter` at C4-5 builds no read for the probe. Replacement in h1's NEW: ``by C4-6 SESSION alone; absent or `unknown: <tried>`: no session id, the line's `printed:<id>` stands for it; not probed: a variable unset at use reads as absent).`` -> ``by C4-6 SESSION, and proved by C4-13 step 3(e) (spec 1b: the child's value equal to its `result_session`); absent or `unknown: <tried>`: no session id, the line's `printed:<id>` stands for it; a variable unset at use reads as absent).`` Section 1, AR-5 line: ``is read through it by `journal.session_identity` alone`` -> ``is read through it by `journal.session_identity`, and proved by the C4-13 probe (spec 1b)``.

**N2 (blocking the joint apply; spec, seam; 1b's text; rulings F2 and F11) -- 1b's bound writers call `journal.session_identity()` with no id and print nothing.** 1a j1 defines `journal.session_identity(<printed id>)` returning `printed:<the id the calling command prints>`; ruling F11 (a): "1b's exit-check line prints its one id only when the profile has none". 1b: m21 "`session` = `journal.session_identity()` ... journal not writable -> nothing printed" (no print of an id anywhere); m2 `caller_session` (`journal.session_identity()`); part B fork G2 `story_start` "0 tokens, nothing printed; session by `journal.session_identity()`". Input: a host with no profile id (Codex `unknown`), a stage ends -> `exit_check` line. Output: the function has no id to return -- a bare `unknown` or a shared value (ruling F2 forbids both), or an id no transcript holds (W-546PKP search: `session not found`, the stage figure unmeasured with no road). Replacements (owner: spec 1b's fix round, the Lead's joint apply; critic t-10264AMX): m21 ``session` = `journal.session_identity()`, spec 1a)`` -> ``session` = `journal.session_identity(<this line's id>)`, spec 1a; when that is `printed:`, one stderr line `exit line <id>`, seams 1a r1 F11)``; m2 ``(`journal.session_identity()`, spec 1a)`` -> ``(`journal.session_identity(<the launch's id>)`, spec 1a; `printed:` -> one stderr line `launch <id>`)``; part B fork G2 (a) ``0 tokens, nothing printed; session by`` -> ``0 tokens, one stderr line `story start <id>` only when the profile has none; session by``. 1a j1 (non-blocking, makes the contract explicit): ``the one function every bound writer calls)`` -> ``the one function every bound writer calls with the id of the line it writes, printing that id when the result is `printed:`; 1b's exit-check, story-start and launch lines alike)``.

**N3 (non-blocking; spec; ruling F10) -- "named to her in the PR" has no carrier; forks F9-F11 still "Open".** `PR`: 0 hits in both parts (control `DoD` 5). Replacements: node B DoD, after ``commit text read for Cyrillic.`` add ``The PR text names to her the start-load addition (the TICKET block, at most 300 B; the list, about 1.1 KB, when no number was named) standing without an offset (seams 1a r1 F10; W-559AMX, W-560AMX).``; section 1, start-load line ``stands on the Lead's ruling (fork F10), else the bytes removed are named there;`` -> ``stands without an offset (seams ruling 1a r1 F10 (a)), named to her in the PR (node B);``; section 4 ``Open (this round):`` -> ``Ruled after r1 (seams, 13.12.2026; options kept for the record): F9 (a), F10 (a), F11 (a).``

**N4 (non-blocking; tests; F10 class) -- `ticket_prefix: QA` is tested twice.** K9 (j2) "`ticket_prefix: QA` -> `QA-1`" and K20 (c4) "`ticket_prefix: QA` -> `QA-1 (assigned)`"; `journal.free_start`'s one door is `context.py --free` (K20). Cut K9's: j2 remove ``; `ticket_prefix: QA` -> `QA-1``, j4 remove ``a set prefix, ``.

**N5 (non-blocking; edges; RULES Refusals and doors; F11 (a) sibling) -- one door for refusals it does not fit.** j1: "UTF-8, not empty, no control byte, at most 64 bytes, else refused, door "name the number with `-` in place of `<char>`"". Input `--to ""` or a 65-byte number: no `<char>` exists; a non-UTF-8 byte cannot be printed as `<char>`. Replacement: ``else refused, door "name the number with `-` in place of `<char>`"`` -> ``else refused, door "name the number with `-` in place of `<char>`" (a bad character or control byte, a non-UTF-8 byte named by its hex), "name a number" (empty), "at most 64 bytes" (longer)``.

**N6 (non-blocking; spec; a refusal text against its check) -- k1's door is narrower than its check.** k1: check "one path segment of at most 16 bytes", door "letters, digits or `-`, at most 16 bytes". Input `ticket_prefix: QA_X`: accepted, yet the door names it not allowed. Replacement (the check stands, her form): door ``"letters, digits or `-`, at most 16 bytes"`` -> ``"one path segment (no `/`, `\` or control byte), at most 16 bytes"``.

## Seam and class notes

- S1: 1b's pairs land after 1a's (all OLDs hit once in order); m22 stands before 1a's p1 clause and names its order: kept.
- S2 (F12, 1b's half; owner spec 1b's fix round): `resolve_ticket` 0 hits in 1b (1a part B 2). m21 ``(`story`, `stage`,`` -> ``(`story` through `journal.resolve_ticket` (spec 1a NUMBER RULE; a refused form -> `story: refused: <why>`), `stage`,``.
- S3 (r1 seam S2, 1b's text, non-blocking): 1b part B "Seam with 1a" still says the three kinds are "each with `ticket`"; `path_end` has `request` and `story`. Replacement: ``each with `ticket`, `at` (UTC), `session`;`` -> ``each with `at` (UTC) and `session`, `free_start` and `free_refile` with `ticket`, `path_end` with `request` and `story`;``.
- Ruling G2's `story_start` has no 1b card pair on C4-1 (part B only, "N6 widens"): 1b's critic's; no 1a OLD is affected.

## Spot-checks

- TICKET bytes: 300 at `ABCDEFGHIJKLMNOPQRSTUVWXY` (25 B, named), 300 at `ABCDEFGHIJKLMNOP-12345` (22 B, assigned), 285 at `LOCAL-7`.
- Removed names: `session_env` in 1b 0 outside its reader line on forge's `write_session_env`; `free_refile` used by 1b (r1 seam note met).
- K13 free on C0-4 (its keys line holds K1-K12).
- h1 "not probed" and "alone" read with Read (cards file, h1); 1b m17 read with Read.
- r1 version of h1 (`git show ad512073`): "not probed" was there when 1b had its own probed `session_env`; it became false when F5 moved the probe onto `session_id_from`.

## Trail

Read: review r1, seams file, both 1a parts whole, 1b cards whole, 1b part B lines 26, 54-58, 102, 167 (grep), part2 C0-4 prepare and keys, part3b C4-13 step 3.
Commands: `python -B scratchpad/t-10263AMX-1/olds.py` -> 1a 31 pairs `OLD at HEAD 1`, `non-ascii 0`; in order `turn OLD 1, NEW after 1` x31; 1b m1-m22, m24-m29 `OLD 1, NEW after 1` (m7 NEW `--all` 6, a short replacement), m23 `OLD count 1` (its own NEW form). `printf ... | wc -c` -> 300, 300, 285. `grep -c -i resolve_ticket` -> 1a 2, 1b 0, 1b cards 0. `grep -c story_start` -> 1b part B 1, cards 0. `grep -i '\bPR\b'` 1a -> none (control `DoD` 5). `git rev-parse` HEAD 733fe558, origin/main 5e9d1cd9; `git diff --stat 25e95d43 HEAD` -> one journal file.
