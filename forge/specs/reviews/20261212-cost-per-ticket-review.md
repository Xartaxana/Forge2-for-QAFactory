# Review: cost per ticket spec r0 (L-430PKP; critic t-10225PKP, plan gate)

Reviewed: forge/specs/20261212-cost-per-ticket-spec.md r0 at HEAD 376d073c. Fixes are to the spec's pairs; every decision below is proposed, the Lead's to take.

## Verdict lines

- spec r0 (30 pairs): blocker -- 8 blocking findings (1-8); failure_class: capability.
- witness: fit -- apply.py "applied 30"; witness PASS on the build, FAIL on HEAD; every OLD hits once on HEAD.
- one road (P31): fit_with_fixes -- one mark function, counter, refile verb and view hold; the story-id rule sits outside `journal.mark` (4); m38 opens `journal.py write` to marks (10).
- factory node: fit -- `project differs:` and `free agent:` answered (section 1, t58, m43).
- VARIETY (axis 8): blocker -- an unknown session publishes mixed-session times as facts (2); printed_token ambiguous (1).
- D-41: fit -- no `launches` row; no gate reader in the touched cards.
- AR-18: fit -- t59 writes after compute, before print; stdout and exit unchanged; K22 byte-equality.
- AR-13: fit -- OPEN STORIES through `record.load`.
- RULES Measurement: blocker -- 1, 2, 3; F5's RULES edit has no node (12).
- RULES Identity: blocker -- 4, 5.
- RULES One artifact one writer: blocker -- 8; 10.
- RULES Text shown to a person: fit -- F4 ruled, W-543PKP.
- P18: fit -- no money field; K12 `--out` no money key.
- no usage counted twice (launch rows vs pieces): fit_with_fixes -- pieces partition each session's timeline, launches read their own streams; holds only while a session names one transcript (1) and launches write no bound (3).
- internal consistency (m39, K9-K12, small choices, frame): blocker -- 6, 7; 9.
- designer's contradictions: W-544PKP re-read -- blocker (5); LOCAL-1 clash -- fit_with_fixes (11).
- DUPLICATION AND CONSISTENCY / CODE QUALITY: none found -- plan gate, no code; mark writers checked for a second road (10).
- probe: none -- plan gate, no new behaviour in code.
- class completeness: surface "a mark's identity" on three axes -- which session (1, 2, 3), which story (4, 5), which number (6, 8); m39's neighbours (COUNTER, OPEN STORIES, SESSION SPANS, TICKET VIEW) and t51/t54 read.

## Findings

1. m35, m36, m39 -- printed_token cannot resolve as written. Blocks: yes.
`session_of(profile)` takes no token, yet K9 resolves "the transcript holding `FREE-3`"; at a start mark's write the token is not printed yet, so its stored `session` is undefined; "a later mark takes its story's latest resolved start mark's session" misfiles two sessions on one ticket: S1 `path_start` PROJ-3 09:10, S2 `free_start` PROJ-3 09:15, S1 `stage_mark` 09:30 -> session S2, so S2's 09:15-09:30 becomes stage time and S1's piece stays open. `FREE-3` also matches `FREE-30`, and any session that ran `dashboard.py --story` holds it -- "every session that mentions the ticket", which RULES Measurement excludes; a launch transcript holding it would count its usage twice.
Replace in m35: `` `session_of(profile, token=None)` (the session by `session_from`; under `printed_token` the one transcript holding the whole line the start mark printed, `request: <FREE-n>, started <at>` or `path start: <story> <at>`; none or more than one -> `unknown: <why>`) ``; in m39 the printed_token clause: ``under `printed_token` a start mark stores `session: token:<its printed line>`, resolved by `session_of` when SESSION SPANS reads it; a later mark takes the session of its story's one open start mark, two or more open in different sessions -> `unknown: two open sessions on <story>` ``; K9 adds `FREE-3` in two transcripts -> `unknown`.

2. m39 SESSION SPANS -- unknown sessions grouped together. Blocks: yes.
"grouped by `session`" makes every `unknown: S not set` mark of the project one session. With `env:S` unset everywhere: S1 FREE-1 on PROJ-3 09:00, S2 FREE-2 on PROJ-4 09:05, S1 `path_end` 09:30, S2 `path_end` 09:40 -> FREE-1 5 min, FREE-2 25 min, 09:30-09:40 nowhere, printed as facts. K11 has one unknown session, so it passes.
Replace "a session `unknown: <why>` -> tokens `unmeasured: <why>`, time from the marks" with ``a session `unknown: <why>` -> tokens `unmeasured: <why>`; its marks group by story journal, and a piece there while two requests or paths are open in that journal -> time `unmeasured: overlapping`, else time from the marks``; K11 adds two unknown sessions on two stories and on one.

3. m44, m39 `by` -- marks written inside a launch. Blocks: yes.
Every launched performer runs `collect.py path` (C3-2 tool lines; C4-9 (6) "at the end of any path"); m44 takes `FACTORY_STORY` "from the launch env", so each launch writes a `path_end`. Under printed_token (1) it takes the person's session: S1 `--free --story PROJ-3` 09:00, `run_stage start --route story`, launch L1 `collect path` 09:20 -> FREE-1 ends 09:20 and S1's later usage lands in no row: the total is short, not partial, against W-544PKP's bound.
Replace in m39 ``and `by` (`session` with no launch env)`` with ``and `by` `session`; with a launch env (`FACTORY_KIND` set) no mark is written (a launch is bounded by its `launch` event), the caller's result unchanged``; m44 ``(`FACTORY_STORY` from the session's own prefix, else `--story`; no launch env)``; K15 adds a launch env -> the file, no line.

4. m39 MARKS, m44 -- the story id from `FACTORY_STORY` is unchecked and `journal.mark` makes folders. Blocks: yes.
The segment rule covers `--story` (t51) and `--to` only. `FACTORY_STORY=../../x factory collect path` -> `journal.mark` makes `<work_root>/stories/../../x/runs/`, outside `work_root` (P8); `FACTORY_STORY=proj-3` on a case-sensitive disk makes a second story `proj-3`, listed as open.
Replace ``and makes the story folder and `runs/` when absent, never a record`` with ``resolves the story by C3-2's number rule (one C4-15 segment, else refused with its door, nothing written; equal but for case -> that story's spelling); only `free_start` and `path_start` make an absent story folder and `runs/`, never a record; any other kind on an absent story -> not written, `<kind> not marked: no story <id>` ``; K9 adds `../x` and `proj-3`.

5. t51, t52 -- `--free` ignores `FACTORY_STORY`, and a re-read splits a request (the designer's W-544PKP contradiction, left open). Blocks: yes.
t52's story line says "Name this ticket on every factory command (`FACTORY_STORY=<id>`)"; t51 reads only `--story`. `FACTORY_STORY=LOCAL-2 factory context --free`, to re-read the text, -> `ticket: LOCAL-3 (assigned)`, FREE-2, a new open story: one work in two tickets, against W-544PKP's intent.
t51: replace ``else the next `LOCAL-<n>` `` with ``else `FACTORY_STORY` by the same rule, else the next `LOCAL-<n>` ``, and add ``; `--request <FREE-n>` reprints this text for a request held under its ticket, no mark, no number taken``; t52 story line adds ``To read this text again, `factory context --free --request <FREE-n>`: a new call starts a new request.``; K20 adds both.

6. m39 `journal.py request --new` -- a flag with no behaviour. Blocks: yes.
The usage line offers `--new`; no clause says what it does, K10 has no row, t52's match line never names it, yet her "that is a new task" on a named request needs it.
Add after the `--about` clause: ``--new -> the next `LOCAL-<n>` (COUNTER), then as `--to` that story, the print naming it``; t52 match line ``... `--to <id>`, or `--new` when she says it is a new task``; K10 adds `--new` -> `LOCAL-3`, `free_moved` there.

7. t54 -- K17 contradicts t51. Blocks: yes.
t51 takes `FREE-<n>` from the counter on every call and the mark makes an absent folder; t54 writes the counter only "on assignment". `--story PROJ-3` advances `request` in `counters.json`, so a K17 test built on t54 fails.
NEW ``writing nothing but its `free_start` line (its story folder when absent) and the counter (K20);`` (its E key updated).

8. m39 COUNTER -- "under the journal's lock" names no lock. Blocks: yes.
C3-1's lock is per story; before a number is taken there is no story, so two `--free` calls lock nothing in common and K10's "none twice" has no mechanism (the "counter raced" edge). This text is the Lead's trim; the decision stays the Lead's.
Replace with ``under its own lock `<work_root>/counters.json.lock`, by C3-1's lock and wait (`record_lock_wait_s`)``.

9. m39 OPEN STORIES, t52, K20 -- the caller's own new ticket. Blocks: no.
After an assigned `--free`, LOCAL-2 holds a `free_start`, no record, so it is "open" and heads its own match list; K20 names PROJ-3 and LOCAL-1 only. Add ``, the calling request's own ticket left out`` after ``only requests moved out``.

10. m38 -- the mark kinds join `journal.py write --event`'s list. Blocks: no.
`journal.py write --event stage_mark --json {...}` then appends a mark with no `session` or story check, a second road beside `journal.mark` (P31). Add after `(MARKS below` ``; written by `journal.mark` alone, `write` refuses them``.

11. section 1 LOCAL-1 clash -- kept with no carrier. Blocks: no.
C4-7's UNFAMILIAR arm (task U, "outside LOCAL-1") runs `--free` in a fresh clone and gets `LOCAL-1`, the MyBooks story's name. Proposed node (the Lead's to open; executor the C4-7/C0-4 arms builder; owns forge/specs/20261125-forge2-light-factory-spec-part3b.md C4-7): the arm's prompt names `--story U-1`, or the arm seeds `counters.json` past 1.

12. F5, section 4 -- RULES Measurement edit has no node id. Blocks: no.
"the Lead's package-change round adds ..." has no id; until it lands a reader may refuse marks as spend. Proposed node: owner the Lead, owns factory/RULES.md Measurement first line, before C4-6's build.

## Seam and class notes

- Landed sibling witnesses on my build: stand substitution, gaps r2, free-path blocks PASS.
- Start load (F6, ruled): 20 list lines at up to ~150 B add ~3 KB beyond the 0.9 KB stated (estimate, not verified); record the bound on the `context.py` row.
- K11 traced as written: FREE-1 09:00-09:10 and 09:50-10:00, sources 09:10-09:30, product 09:30-09:50; moved copies give zero-length pieces (`from <= t < to`).

## Spot-checks

- OLD counts on HEAD, each alone: 30 of 30 hit 1. New key ids free (C4-5 K1-K7, K20; C4-6 K1-K8; C4-9 K1-K14, K20; C3-3 K1-K21; C4-1 to K22).
- `--free` reads `--story` only: spec grep for `FACTORY_STORY` (control: t52's story line hits).
- No story-id check off `--story`: `segment` in part3/part3b, 8 hits, all paths (control: C4-15 hits).
- C3-1's lock is the record lock (`record_lock_wait_s`); no `critic.py` launch on the agent-led path (C4-1 brief).
- Base: origin/main b0c4a658 is an ancestor of HEAD; dc3ad0da in HEAD.

## Trail

Read: CLAUDE.md, critic.md, the dispatch header, the spec whole, plan v1, rulings (cost-per-ticket), W-541PKP..W-545PKP, factory/RULES.md, part3 C3-2 and C3-3 CLI, part3b C4-1 (route none, brief), C4-5, C4-6 Delivers, C4-7 task U, C4-9 (6), part2 LOCAL-1, frame AR-13/AR-18, worklist L-430PKP.
Commands: apply.py -> "applied 30"; witness.py on the build -> "PASS", on HEAD -> "... missing 'A session's usage between two marks (a free request, an agent-led stage)'", "... still there 'time per story and stage; money: factory at display'"; OLD count on HEAD -> "t51:1@L62 ... f33:1@L67".
Scenarios traced: K11; findings 1-8 as stated. Scratch: /tmp/claude-0/s/677096537136/scratchpad/t-10225PKP-1.
