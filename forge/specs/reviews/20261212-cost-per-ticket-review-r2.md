# Review r2: cost per ticket spec, re-review (L-430PKP; critic t-10242PKP, plan gate)

Reviewed: forge/specs/20261212-cost-per-ticket-spec.md r2 (t-10240PKP) at ea2ce819, with its trail file, against the r0 review (1-12), the r1 review (N1-N3), the rulings' last three cost-per-ticket bullets (revised proposal (1)-(3), W-552PKP (4)-(5), r2 rulings F8-F10 (a)) and the free PDCA spec (R6, R7, R10). Every decision below is proposed; it is the Lead's to take.

## Verdict lines

- spec r2 (31 pairs, nodes B, N-R, N-E, R): blocker -- 2 blocking findings (A, B) of 6; failure_class: capability.
- witness: fit -- apply.py "applied 31"; witness PASS on the build, FAIL on HEAD; every other keyed spec's witness gives the same result on the build as on HEAD (16 PASS, 5 FAIL on both: drift not from this spec).
- per r0 finding: 1 closed (printed_token gone at the root: m35/m39 pair by work id and printed line; E `gone` keys `printed_token`, `session_from`); 2 closed (no session grouping: WORK SPANS chains per work id, K11 FREE-2 in T3 beside FREE-1); 3 closed (m39 launch env, m44, K15); 4 closed (m31 r1's text, K23 `proj-3`); 5 closed (t51 `FACTORY_STORY`, `--request`; t52; K20); 6 closed (m39 `--new`, t52 match line, K10); 7 closed (t54); 8 closed (m39 COUNTER own lock); 9 closed (m39 "own ticket left out", K20); 10 closed (m38, K9 `write` refused); 11 closed (m47); 12 closed (node N-R, OLD hits RULES once).
- per r1 finding: N1 closed (m39 "a copy keeps every field of its line and adds `moved_from`", K10 "every other field equal"); N2 closed (one form `<kind> not marked: <why>` in t59, m44, K9, K15, K22); N3 closed (t52 `FACTORY_STORY=<id> factory context --free --request <FREE-n>`).
- W-552PKP items: (1) implemented -- `FREE-<n>`/`PATH-<n>`, `FACTORY_WORK`, WORK SPANS (t51, t53, t59, m31, m39, f31); (2) implemented with a hole -- line-found transcript, `transcript_env` a shortcut, none -> `unmeasured` (m34, m35, f33), but a readable transcript the launch parse cannot read gives 0 (B); (3) implemented -- m31/K23, N1-N3 as above; (4) implemented -- `journal.py join`, `executor`, t52 review line, K10/K11 (m41's same-transcript case has no rule, D); (5) implemented -- `host_adapter.read_transcript(profile, open_line, close_line, hint)`, no story or journal argument (m35).
- nodes as work-list cards: fit_with_fixes -- B, N-R, N-E carry owns, DoD, test, depends; B's DoD clause "the landed specs' witnesses PASS" cannot be met as written; R has no `owns:`/`DoD:` labels (F).
- one road (P31): fit_with_fixes -- one mark writer, one reader, one counter, one refile and join verb hold; the transcript usage form rides on the launch parse with no data row (B).
- W-546PKP any harness: blocker -- B; nothing else leans on a Claude-only value (`transcript_env` absent -> search; stderr hidden -> `line not found`, F10 (a)).
- VARIETY (axis 8): blocker -- B (an unknown usage form published as 0).
- RULES Measurement and money: blocker -- B; C and D fit_with_fixes.
- RULES Identity / internal consistency: blocker -- A (t52 promises a later correction m39 refuses).
- factory node: fit -- `project differs:` and `free agent:` answered (section 1, t58, m43).
- D-41, AR-13, AR-18: fit -- no `launches` row or gate reader; OPEN STORIES via `record.load`; t59 stdout and exit unchanged, K22 byte-equality.
- PDCA intersection (1a, F8-F10 ruled): fit -- R6 counted by `join`; R7 leaves binding here; R10's launch-env rule is m44/K15's; no pair touches assignments.yaml or a PDCA example; F9 (a) holds since t52 prints in the same `--free` text as A47's assignment.
- DUPLICATION AND CONSISTENCY / CODE QUALITY: none found -- plan gate, no code; mark writers, refusal form and transcript readers grepped (one each).
- probe: none -- plan gate, no new behaviour in code.
- class completeness: surface "a piece's figures" walked on its axes -- which work (chains by id: closed), which transcript (line in 0/1/2 transcripts, hint, reviewer in the agent's transcript: D), which usage form (B), which row counts a minute or a token (C, D), when a mark may still be written (A: free_moved, free_about after an end); neighbours in m39 (MARKS, COUNTER, OPEN STORIES, WORK SPANS, TICKET VIEW) and K9-K12 read.

## Findings

A. m39 MARKS vs t52, m39 `journal.py request` -- a later correction is refused. Blocks: yes. failure_class: capability.
t52: "her answer, or her correction at any later time, is filed the same way" (W-543PKP: "если что, то человек исправит"). m39: "any other kind names a work open in that journal (started there, not ended, not moved out), else not written"; `free_moved` and `free_about` are such kinds; `path_end` ends the request. Trace: LOCAL-2 FREE-1 ends by `collect.py path` 10:00 (R10, the usual end); at 10:30 she says "that was PROJ-3"; `request --id FREE-1 --to PROJ-3` -> `free_moved not marked: FREE-1 not open in LOCAL-2`; the copies either go (FREE-1 then in both journals, its figures in both tickets) or not (the request stays under the wrong ticket for good). K10 tests a move only while open.
Fix (m39): after ``else not written`` add ``; `free_moved` and `free_about` also on an ended request (`journal.py request` refuses only an id not held or moved out)``; in the copy road add ``; a copy prints nothing (its line stays in the transcript that printed it once)`` -- else a refile from a second session prints the `free_start` line into a second transcript and every piece reads `unmeasured: line in 2 transcripts`. K10 adds: FREE-1 ended, `--to PROJ-3` -> moved, copies equal, no stderr mark line for them; K11 nothing changes.

B. m35, m34 -- a readable transcript in another usage form reads 0. Blocks: yes. failure_class: capability.
m35 reads usage "by the same parse as a launch's usage"; the launch parse follows the profile's `usage_stream` (`live|end_only|none`, part4 A1). `unmeasured` arises only for no place or an unreadable transcript. Trace: a profile `usage_stream: none` (or `end_only`, whose total arrives in a final stream event no transcript holds), transcript place readable, both lines found -> the records parse to nothing -> the piece's tokens 0, the row and total without `unmeasured`, against RULES Measurement ("an unknown is never reported as a fact") and m34's claim "any harness whose transcripts are readable gives tokens per work". The cache split has the same surface: a harness without cache fields reads 0 cache, not `unknown`. Only claude-code's form has been checked (measure/runs/20261212-claude-code-session-env/notes.md, as the spec says), so W-546PKP makes this a Claude-shaped road.
Fix (m35): replace ``by the same parse as a launch's usage`` with ``by the profile's transcript usage form (the launch parse where `usage_stream` is `live` and the probe read a transcript with it, else `unknown`); a form `unknown`, or a whole transcript in which that form reads no usage record -> `unmeasured: no usage form for <transcript>`, never 0; a field the form lacks (the cache split) -> `unknown` for that field``. K9 adds: a profile `usage_stream: none` -> `unmeasured: no usage form ...`; T4 whose records carry usage under another key -> the same. (A separate profile field, e.g. `transcript_usage`, is the designer's alternative; the Lead's choice.)

C. m39 WORK SPANS, TICKET VIEW -- a request's wait on its own launches counts twice in the ticket's time. Blocks: no (fix before C4-6's build). failure_class: capability.
Small choice 5 r2: "launches write no mark, so nothing counts twice" -- true of tokens only. Trace: FREE-1 09:00, `run_stage.py start --route story` 09:05, launches 09:05-09:55, `path_end` 10:00 -> FREE-1's row 60 min (one piece; no mark inside), stage rows 50 min, total "time summed over rows" 110 min for a 60-minute ticket. The same holds for K11's rev (09:53-09:58 inside FREE-1's 09:50-10:00 piece), where "beside" does not say whether the total adds it. Proposed fork F11 (the Lead's): (a) the total's time is the union of its rows' intervals (wall time the ticket was worked), each row its own; (b) the sum, the view naming the method "work time summed; waits inside a request counted in its row and in the launch's". K12 then names the total's time.

D. m41, m39 WORK SPANS -- a reviewer in its agent's transcript has no counting rule. Blocks: no. failure_class: capability.
m41: "its records already in the request's pieces, counted once"; WORK SPANS makes `join_start`/`join_end` a chain of their own and dedupes only "once per row". Built as written, rev's piece and FREE-1's 09:50-10:00 piece both read T1's records -> twice in the total. Also "a `join_start` with no `join_end` -> its tokens to its transcript's end": in that case its transcript is the agent's, so every later turn of the agent counts to rev. Fix (m39): ``a reviewer chain whose opening line lies in a transcript a piece of its request reads -> its tokens stay in the request's row, the reviewer's figures `in the request's transcript`, its time kept; to its transcript's end only when no piece of the request reads that transcript``; K11 adds the case.

E. t52 story line vs t53, t59 -- `stage_mark` naming `FREE-<n>`. Blocks: no. failure_class: capability.
t52: name `FACTORY_WORK=<FREE-n>` "on every factory command"; t53/m31: `PATH-<n>` on the path's commands; t59 marks "the `PATH-<n>` its `FACTORY_WORK` names". An agent that follows t52 runs `exit_check.py` with `FREE-1`, which is open: m39 does not say whether the mark is written or refused, and the stage time goes to FREE-1 or `unstaged`. Fix: t52 story line adds ``(an agent-led path's own commands name the `PATH-<n>` its start prints)``; t59 adds ``a `FREE-<n>` -> `stage_mark not marked: <FREE-n> is not a path` ``; K22 a row.

F. Nodes -- B's DoD and R's form. Blocks: no (fix before B's dispatch).
B: "the landed specs' witnesses PASS on the build" -- at ea2ce819 five keyed witnesses fail on HEAD and on the build alike (free-path-card-edits, impact-analysis-page, pointer-sets, stage-task-pointer, test-design-page); a builder cannot pass the item. Replace with ``every keyed spec's witness gives on the build the result it gives on HEAD``. R: add `owns:` (its notes.md) and `DoD:` (successes 1-3, each with the figure read and its carrier), so it loads as a card like the others.

## Seam and class notes

- FACTORY.md section 2 (the reviewer sentence, the entry line's size) is left to the Lead by the rulings' last bullet; not a node here, not a finding.
- A harness that copies history into a new transcript on resume or fork puts every earlier mark line in two transcripts -> `unmeasured`, the safe direction (estimate, not verified).
- Size 44,755 B over the cap: ruled, not judged.

## Spot-checks

- New names: `git grep -ciE "transcript_env|WORK SPANS|join_end" ea2ce819` outside the spec, trail and reviews -> 0 files; control `FACTORY_STORY` outside forge/specs -> 22 files (the trail's "22 files" reproduced).
- N-R OLD `a record of what the factory launched --` in factory/RULES.md -> 1; N-E OLD in craft-pages.yaml -> 1; craft-pages.yaml and forge/mechanisms.json load as JSON.
- No factory code built (`ls factory` -> RULES.md, craft, data): N-E's "depends: B landed" breaks no live reader.
- `usage_stream` values: part4 A1 `live|end_only|none` (B's premise).
- `refs.py check` -> "refs: green" on HEAD and on the build.
- Non-ASCII in the spec: `git grep -c "[^ -~]"` -> none.

## Witness

Build /tmp/claude-0/s/677096537136/scratchpad/t-10242PKP-1 (`git archive HEAD | tar -x`):
```
m47 OLD 1 NEW before 0
f31 OLD 1 NEW before 0
f32 OLD 1 NEW before 0
f33 OLD 1 NEW before 0
applied 31
```
`witness.py <build> 20261212-cost-per-ticket-spec.md` -> `PASS`. On the repo (HEAD), tail:
```
forge/specs/20261125-forge2-light-factory-spec.md: missing 'A work's usage between two marks (a free request, an agent-led stage, a reviewer)'
forge/specs/20261125-forge2-light-factory-spec.md: still there 'time per story and stage; money: factory at display'
```
All 22 keyed 2026121x specs on build vs HEAD: identical results but this spec's.

## Trail

Read: CLAUDE.md, critic.md, dispatch header; the spec r2 whole; trail sections 1 r2, 3 r2, 5 r2, r1-moved, 6 r2; r0 and r1 reviews whole; rulings section "Cost per ticket" whole; free PDCA spec R6, R7, R10, example 1b, readers; PDCA cards A47-A50 headers; owner-words W-543PKP, W-546PKP, W-552PKP, W-553PKP; factory/RULES.md Measurement and money; part3b C4-5 profile fields, C4-9 transcript place; part4 A1 `usage_stream`.
Commands: apply.py and witness.py as above; the 22-spec witness loop on build and HEAD; `refs.py check` x2; the greps in Spot-checks; JSON loads. Traced: K11 pieces (FREE-1 09:00-09:10 and 09:50-10:00, sources 09:10-09:30, product 09:30-09:50, rev 5, FREE-2 35 -- match), A, B, C, D, E as written.
