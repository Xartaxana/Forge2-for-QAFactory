# Review r1: cost per ticket spec, fix round (L-430PKP; critic t-10227PKP, plan gate re-review)

Reviewed: forge/specs/20261212-cost-per-ticket-spec.md r1 (t-10226PKP) at 62933dfa (the worktree's HEAD f3325755 is a journal commit on top; `git diff --stat 62933dfa HEAD` on the spec, trail, rulings and review prints nothing). Against: the r0 review (12 findings), the rulings' last cost-per-ticket bullet, the fix diff cost-r1.diff. Every decision below is proposed; it is the Lead's to take.

## Verdict lines

- spec r1 (31 pairs, node N-R): blocker -- 3 blocking findings (1, 2, 4 partly fixed); failure_class: capability.
- witness: fit -- apply.py "applied 31"; witness PASS on the build, FAIL on HEAD; nine landed sibling witnesses PASS on the same build.
- per r0 finding: 1 partly, 2 partly, 3 fixed, 4 partly, 5 fixed, 6 fixed, 7 fixed, 8 fixed, 9 fixed, 10 fixed, 11 fixed, 12 fixed.
- new defects from the fix diff: N1, N2, N3 (none blocking).
- same story and session rule in every mark writer: fit_with_fixes -- `journal.mark` carries both for all five writers (m39, m38); `run_stage.py start --story` makes its record folder without the NUMBER RULE (4); refile copies (N1).
- K keys match Delivers: fit_with_fixes -- K11 contradicts m39's "open" (2); K10's "original `at`" contradicts MARKS' "adds `at`" (N1); K9, K15, K20, K22, K23 match their Delivers (K20's launch-env refusal is C3-2's standing text after t51's colon).
- one road (P31): fit_with_fixes -- `write` refuses marks (10 fixed); one refusal form missing (N2).
- factory node: fit -- `project differs:` and `free agent:` answered (section 1, t58, m43), F6 figure restated.
- VARIETY (axis 8): blocker -- an unresolved end under `printed_token` reads as `open` with usage to the read moment (1); unknown sessions on one story still split as facts (2).
- RULES Identity: blocker -- 4. RULES Measurement and money: blocker -- 1, 2; N-R fit.
- DUPLICATION AND CONSISTENCY / CODE QUALITY: none found -- plan gate, no code; refusal-text builder checked (N2).
- probe: none -- plan gate, no new behaviour in code.
- class completeness: surface "a mark's identity" walked again on its three axes -- which session (1, 2), which story (4: every entry of an id: `--story` of `context`, `start`, `collect`, `FACTORY_STORY`, `--to`, `--new`), which number (6, 8: counter, lock, rebuild); neighbours in m39 (MARKS, COUNTER, OPEN STORIES, SESSION SPANS, TICKET VIEW) and their K9-K12 read.

## Findings

1. Finding 1 (printed_token) -- partly. Blocks: yes.
m35, K9 take r0's text whole; the at-read resolution (small choice r1) is sound: at write, a `free_start` and `path_start` of one session hold two different tokens and would read as two sessions. Left open: an `unknown: two open sessions` mark closes nothing, and a later mark with no open start mark has no session at all. Trace: S1 `free_start` FREE-1 PROJ-3 09:00, S2 `free_start` FREE-2 PROJ-3 09:05, S1 `path_end` 09:30, S2 `path_end` 09:40 -> both ends `unknown` (both starts still open at 09:40), S1's group holds only its `free_start` -> FREE-1 `open`, `session_usage(S1, 09:00, now)`: S1's later unfiled work counts to FREE-1, and to the total. K11's own case leaves S1's path `unstaged` to the read moment.
m39: replace ``open in two or more sessions -> `unknown: two open sessions on <story>`)`` with ``none open -> `unknown: no open start on <story>`, open in two or more sessions -> `unknown: two open sessions on <story>`, and every start mark open at that `at` ends there for SESSION SPANS, its row partial past it, never `open`)``; K11's `printed_token` case adds ``, S1's path and FREE-2 end at 09:30, both rows partial``.

2. Finding 2 (unknown sessions grouped) -- partly. Blocks: yes.
The grouping by story journal is in m39 and K11, but m39 defines an open request as "its `free_start` not yet followed by a `path_end` or another `free_start`": inside one story's unknown group a second `free_start` closes the first, so "two free requests open" can never hold. K11's "both on PROJ-3" case built on m39's text gives FREE-1 09:00-09:05 (5 min), FREE-2 09:05-09:30 (25 min), 09:30-09:40 nowhere -- r0's wrong output, as facts; K11 says `overlapping`.
m39: replace ``a piece there while two free requests, or two agent-led paths, are open in that journal`` with ``there an unknown end never names its start, so a piece from a second `free_start` (or `path_start`) while the first has no `path_end` after it, until the journal's `path_end`s equal its starts of that kind`` (rest unchanged); K11 "both on PROJ-3" reads ``-> FREE-1 09:00-09:05, then `unmeasured: overlapping` to 09:40, both rows partial``.
Residual guess (no block; the Lead's): under unknown sessions a request and a path opened from two sessions on one story count as one session (small choice r1, "never a request and its own path"): S1 FREE-1 09:00, S2 `path_start` 09:05, S1 `path_end` 09:30, S2 `stage_mark` 09:40 -> the stage 10 min, not 35. The alternative, any request and path open together `overlapping`, makes K11's unknown S1 case time-unmeasured too; section 1's "spans err toward unmeasured over a guess" favours it.

3. Finding 3 (launch marks) -- fixed. m39 "with a launch env ... it writes none", m44 the session's own prefix, K15 a launch env, f31.

4. Finding 4 (the story id) -- partly. Blocks: yes.
`journal.mark` now resolves every mark's story by the NUMBER RULE (m39, K9 `../x`, `proj-3`). Section 1 claims "one NUMBER RULE wherever an id enters, no folder before it passes, case-folded"; `run_stage.py start --story <id>` runs `record.py init` at the id as typed (part3b C4-1: "`record.py init` with route `none` and its `--follows`"), and m31 adds no rule. Trace on a case-sensitive disk: `--free --story PROJ-3` (journal only), then `start --story proj-3 --route none` -> `stories/proj-3/record.yaml`, its `path_start` and later `stage_mark`s case-folded into PROJ-3's journal; OPEN STORIES lists PROJ-3 and proj-3, one ticket in two stories.
m31: NEW starts ``(L-430PKP) on any route `--story` resolves by C3-2's NUMBER RULE before `record.py init` (equal but for case -> that story's spelling), so a free request's ticket and its flow are one story; the start appends ...``; K23 adds ``` `start --story proj-3 --route none` beside a journal-only PROJ-3 -> the record and the `path_start` under PROJ-3``.

5. Finding 5 (`FACTORY_STORY`, reprint) -- fixed (t51, t52, K20). See N3.
6. Finding 6 (`--new`) -- fixed (m39, t52, K10).
7. Finding 7 (K17) -- fixed, r0's text whole (t54).
8. Finding 8 (counter lock) -- fixed: own lock `counters.json.lock` with C3-1's wait; t51's counter-busy arm, K20.
9. Finding 9 (own ticket) -- fixed (m39, K20 "not LOCAL-2").
10. Finding 10 (`write` refuses marks) -- fixed (m38, K9). See N1.
11. Finding 11 (LOCAL-1 clash) -- fixed by m47 per the ruling; the comparison-run spec's E key on the C4-7 text still PASSes (m47 appends after it).
12. Finding 12 (N-R) -- fixed: OLD ``a record of what the factory launched --`` hits factory/RULES.md once; NEW is ASCII and cites a card id as RULES already does (C4-15).

New from the fix diff:

N1. m39, m38 -- refile copies against "journal.mark alone". Blocks: no (fix before C4-6's build).
m38 now says marks are "written by `journal.mark` alone" and MARKS says it "adds `at` (UTC), `by` `session` and `session`"; a `--to` copy keeps "its own `at`" (K10: "the original `at`"). Through `journal.mark` the copy gets the refiler's time and session; around it, a second writer. m39: after ``with `moved_from` and its own `at` `` add ``and `session`, through `journal.mark` (a copy keeps the line's `at`, `by` and `session`)``.

N2. m39, m44, t59 -- three refusal forms for one event. Blocks: no.
`<kind> not marked: no story <id>` (`journal.mark`, K9), `path end not marked: <why>` (m44, K15), `stage mark not written: <why>` (t59, K22). Built as written, `collect.py` prints `path end not marked: path_end not marked: no story X`. One form: m44 and t59 print `journal.mark`'s reason as is (`<kind> not marked: <why>`), K15 and K22 updated to it.

N3. t52 -- the reprint command names no ticket. Blocks: no.
t51 reprints "a request its ticket's journal holds", the ticket by `--story` or `FACTORY_STORY`; t52 tells the agent `factory context --free --request <FREE-n>`, with neither: no ticket, so refused, the agent recovering by the door. t52: ``FACTORY_STORY=<id> factory context --free --request <FREE-n>``.

## Seam and class notes

- The designer departed from three of r0's texts as section 5 "r1" small choices, not as forks (the ruling: "unless the designer returns a fork with a reason"): resolution at read (1), the narrowed overlap (2), the `U-1` prompt "the same in both arms" (11). I read the first and third as sound; the second is in finding 2. It is the Lead's call whether these stand as small choices.
- Fixes 1, 2 and 4 are clauses inside m31, m39 and K11/K23; no new pair, E keys stay valid (they key other substrings), so "applied 31" holds.
- Size: the spec is 39,743 B (`wc -c`), under 40,000; the fixes above add about 1 KB (estimate, not verified), which may push a part to the trail file.

## Spot-checks

- N-R OLD: `grep -cF 'a record of what the factory launched --' factory/RULES.md` -> 1; card ids in RULES: `C4-15` present (control: it hits).
- `--free` in a launch env is refused by standing C3-2 text: built part3 reads `... lists a story's requests": with a launch env (`FACTORY_KIND` set), refused, door ...`.
- `start --story` has no case or NUMBER rule: part3b C4-1 grep `(story id|--story)...(refused|segment|C4-15)` -> 0 hits in C4-1 (control: the same pattern hits C4-9's `--story` line).
- "C agent" is defined: part3b C4-7 `C `free+factory``.
- r0's m39 already held "appends every mark, adding `at`" and "its own `at`" (N1 predates r1; m38's r1 "alone" sharpens it).

## Trail

Read: CLAUDE.md, critic.md, the dispatch header whole, the r0 review whole, rulings (cost per ticket, all bullets), the spec r1 whole, r0 spec (`git show 5258d69f:`) by grep, the trail file sections 3 r1 and 6 r1 by grep, factory/RULES.md line 54, part3 C3-2 FREE PATH and K17, part3b C4-1 start, C4-7 task U.
Commands:
- `git diff --stat 5258d69f cc482fcb` -> spec 200 lines, trail +67; nothing else.
- build at /tmp/claude-0/s/677096537136/scratchpad/t-10227PKP-1 (the five copies as dispatched); `apply.py` tail: "f33 OLD 1 NEW before 0" / "applied 31".
- `witness.py <build> 20261212-cost-per-ticket-spec.md` -> "PASS"; on the repo -> 8 tail lines, among them "missing 'names its ticket `U-1`'", "still there '`model_rank` (A13) and a transcript place (C4-9);'", "still there 'time per story and stage; money: factory at display'".
- siblings on the build: c04-new-arms, comparison-run, free-path-blocks, free-path-card-edits, knowledge-area, launch-text-form, launch-text-gaps-r2, page-self-check, stand-substitution -> PASS each.
Scenarios traced: 1, 2 (both readings), 4, K11 whole, K10 move, N2's print.
