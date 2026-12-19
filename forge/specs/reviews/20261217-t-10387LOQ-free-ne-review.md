# Review t-10387LOQ: NE -- entry through `free start` (e532beb9..8cef3ff2, w/t-10387LOQ)

critic: t-10387LOQ, 17.12.2026. Tree: clone of /home/user/wt/t-10387LOQ at 8cef3ff2 in scratchpad/t-10387LOQ-1.
Checked against: part B "NE -- entry" and the common rules; part A 10a; part C "**NE.**" without its arm.py/test_score.py items; P-NB2, P-NS2 (NS review F6), L-478LOQ; the Lead's rulings (first `next` prints lines[0] once; `free start` takes the ticket through local.SessionTicket).

verdict: blocker -- 4 findings block the merge (F1, F2, F3, F6); failure_class: capability (F1, F2, F6), spec (F3: the build item "journal.go door" points at a function nobody calls any more)

## Verdict lines

- free start ticket (L-459PGG ruling): blocker -- F1 (the refusal names `--story`, which `free start` does not take; the differing-ticket case has no row)
- verbs check B-15 (verbs_test.go): blocker -- F2 (in prose mode an unknown command passes, so a row naming `factory context --free` passes again)
- journal door (journal.go ReadRequest): blocker -- F3 (no production caller is left)
- first `next` no-flow line (next.go): fit_with_fixes -- F6 (a third copy of the free-row length check)
- answer route closes its request (P-NS2, save.go closeAnswer, journal.go PathEnd/safeEnd): fit_with_fixes -- F4, F5 (not blocking)
- grant readers injected (L-478LOQ, project.go, grant.go): fit -- one reader per table (rows.FreeStages with its W-608LOQ checks, rows.ReadLaunches with its A1 checks, rows.ReadAssignments). An unset reader is a package defect that names it. Probe 3 killed.
- one producer of "project knowledge: unavailable" (P-NB2): fit -- free.Unavailable is the only producer. Grep: 1 producer (brief.go:300) and 5 test readers.
- 10a prints: fit -- `free start` prints host_unproven (byte-identical to the row), the no-flow line and refile. Each brief slot starts with host_unproven, then the untrusted line, and every one of the four free performer rows has `%(knowledge)s`. Only the first `next` prints no-flow (keyed on no stage_start). `lines` keeps 0-2 (pinned by sha and prefix in assignments_test). The four other lines are dropped and `text` is rewritten to the front line.
- `context` removed, stale call: fit -- the main.go row is gone. `context` and `context --free` get the usage table (exit 2, no "factory context" in the output, version_test).
- data readers: fit -- 12 knowledge-keys readers changed `context` -> `free` (free reads the keys through knowledge.Context, as context.go did). In record-schema, `goal` moves `context` -> `record` (liveGoal now lives there), and `requirements.text` and `checks.then` drop `context` (context.go never read them; base grep shows only `Live("understanding")`). Walk green, with no "unknown reader".
- START.md and entry_line (part B build, part C NE): fit_with_fixes -- F10 (not blocking)
- TicketDetails move: fit -- git shows the rename local_stage.go -> record/details.go. TestTicketGoals covers the single goal, the competing goal and route none through `journal tickets`. TestTicketDetailsFallback is unchanged.
- tests (Q5): blocker -- F2. Also F5 (survived mutant). Probes: 2 killed, 1 survived.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F6. Seam note S1 covers the injection form.
- CODE QUALITY: blocker -- F3 (dead exported function). Also F8 (stale comments, a comment that claims more than the code does). No function is over 60 lines and nothing nests past 3 levels: freeToolWords is 27 lines with 3 levels.
- one road (Q12): fit -- one entry (`free start`), one reader per table, and the end of the answer route goes through journal.PathEnd as the path route does. F2 is the guard that keeps the old road from coming back.
- factory node: fit -- both commits carry `project differs: n/a -- package-internal (entry text).` and `free agent: S8F; ...`. The node fixes no project form: `--request-file` and `--ticket` are package CLI.
- VARIETY: fit_with_fixes -- an unknown or differing session marker gets a refusal, but the refusal names an unusable door (F1). An unset reader goes to a package defect, not to a person.
- architecture: fit -- the commits name RULES One action one way, Continuity, and Refusals and doors. One producer and its readers changed together: context's readers were re-homed. The exceptions are F3 (a reader-side function whose caller went) and the non-goal files.
- ratchet rows: none -- the diff adds or raises no ratchet row. Pins changed: the assignments_test free-row sha, because the row was trimmed by spec.
- universality: none -- the diff adds no branch on a language, runner or project name.
- hygiene: fit -- no CR in any changed file, base or head. `git diff --check` is empty. Diff and commit messages have 0 Cyrillic characters (control: forge/FACTORY.md 50284).
- class completeness: walked: (1) the ticket choice's door text at all three SessionTicket callers (F1); (2) every free-row length check (F6); (3) every path_end writer: collect.go:266, save.go:102, :230 (F4); (4) readers of removed context symbols: ReadRequest (F3), comments (F8); (5) the verbs check over rows and START spans (F2); (6) the save exits that leave a request open (F8).

## Findings

F1 (blocks). free.go:113-117 calls local.SessionTicket. Its differing-marker refusal (caller.go:34) prints "this session holds ticket A; use --story A". `free start` takes `--ticket` (free.go:35), so `--story` is refused as an unknown option. The door the refusal names cannot be used (RULES Refusals and doors: a test opens every door a refusal names). The sibling in the same function: the empty-marker text "name a ticket or unset the variable" offers "name a ticket", but SessionTicket refuses an empty marker whatever is named (caller.go:30-31), so only "unset" is a real door. The dispatch edge "an empty or differing FACTORY_STORY refused by `free start`" has a row only for the empty case (TestInstalledRequest; probe 1 killed). The differing case has no row. Fix: the door text names the caller's flag (collect.go:124 and record_cli.go:93 use `--story`, free.go:114 uses `--ticket`). Alternatively the Lead rules one flag name for the ticket across commands. The empty text drops "name a ticket". Add a row: FACTORY_STORY=A with `--ticket B` -> exit 1, naming `--ticket A`.

F2 (blocks). verbs_test.go:24-28, 50-58. Every row's `text`, `host_unproven` and `lines` now go through `unshippedVerbs(prose, false)`, which skips a first word that is no command. On the base, the free row's host_unproven and lines were checked strictly ("names factory %s, which is no command"). Input -> wrong output: a row line "run factory context --free" -> `usages["context"]` is missing and strict is false, so no problem is reported. This is the stale command this node removes. The leniency is needed only for `text`: the three prose matches (`factory has`, `factory can`, `factory goes`) are all in `text` of part_solo_unknown, part_grant and free (python walk over assignments.yaml). Fix: strict over every row's host_unproven and lines plus START spans, lenient over `text` only.

F3 (blocks, code quality). journal.go:341-352 `ReadRequest` has no production caller. On the base its one caller was context.go:146 (`git grep 'ReadRequest(' e532beb9`: context.go plus 6 journal_test lines; at the head, journal_test only). The diff rewords its refusal to "use the id printed by factory free start", a text no command can reach. The spec's build item "journal.go door names factory free start" assumed a live door. Fix: remove ReadRequest, with its test rows moved to the reader the tickets listing uses, or name the command that reaches it. Removing it is the Lead's call; the spec item is the cause.

F4 (not blocking). save.go:99-106 (new) and its sibling save.go:226-231 end "the session's open request" (journal.go:377 `openRequest(events, sess)`), not the free request's own id. On the launched road, `start` returns at once. If the agent starts request B in the same session while A's runner still runs, `free_start` B overwrites `open[sess]` (commands.go apply). A's closeAnswer then closes B, and A stays `open`. The runner holds its id (`rec.ID` is the journal request id: "request r-x started; record .light-factory/free/r-x"). Fix: PathEnd takes the request id when the caller has it; collect's CLI keeps the session lookup. This round, or a node for the Lead.

F5 (not blocking, test). Probe 2 survived: dropping PathEnd's no-open guard (journal.go:378) leaves TestWorkLearnedAndAnswerRoute green. safeEnd still refuses the empty "none" row, so the journal does not change. But the second save then writes a `save_note` "path end not recorded: refused: ..." on every takeover rerun, and the row reads only the journal bytes. Fix: the row also asserts that the second save adds no save_note. The read-side clause of safeEnd (journal.go:238) has no journal_test row (journal_test.go owned, row not written, per the builder's note); a forged empty-file path_end with request "none" is the input.

F6 (fix before merge). next.go:44-47 adds a third check of the free row's line count, with its own text. The other two are free.go:158-160 "needs the front lines" and brief.go:308-309 "has no untrusted line". RULES One action one way says a refusal's lines are built once. Fix: one free-package helper that returns the free row, checked once against `FreeLineUntrusted`, used at all three sites.

F8 (not blocking, text). journal.go:64 "as context does". project_test.go:247 "the context says". save.go:97 "as every code-run request, ends with a path_end" is false: pathLine with no steps (:221), a collect refusal (:226), an unreadable save.json (:55) and a knowledge error (:81) all leave the request open. The comment should say what the code does; whether those requests should close is F4's question for the Lead.

F9 (not blocking, spec). Part B's test "Grep `context --free` over READER_ROOTS less RECORDS -> 0" cannot read 0. The hits are version_test.go:52 (the stale-call row the edge asks for), journal_test.go:150 (a negative), forge/archive (3 files, 11 lines, not in dispatch.py RECORDS), and the non-goal files arm.py, test_score.py and FACTORY.md. Control: `free start` has 25 hits. This is the Lead's word, not the builder's.

F10 (not blocking). START.md "Work on one request", first bullet: it still teaches `factory knowledge add` by hand, although 10a drops that line from the free row because code writes knowledge (A 5 item 7). The last bullet says "The factory writes the path line itself when the request ends", which is not true on the answer route (declared empty). Fix: say which routes get a path line. Whether to keep the manual-add bullet is the Lead's call.

## Seam and class notes

S1. The grant readers are package globals set by an `init()` in cmd/factory (project.go:181-183). A second injection form exists: the Store function field `TicketDetails` (local/store.go:22), set in prepare. Globals are defensible here because `adapter()` builds its Store through approvedStore, not prepare. The tests' doubles live in prints_test.go's `init()` and serve every free test. That file name hides the dependency, so stub_test.go is the better home. Not a finding; the Lead may pick one form.

S2. Tests: TestUnshippedVerbIsNamed is the B-15 "fixture row fails" item the spec asks for, so it is not a cut. prints_test builds two worlds (proven, unproven), one per row of a two-row table, in 0.69 s. Deleted context_test rows: the spec removed their behaviour (the context print). TicketDetails stays checked by TestTicketGoals (tickets_test.go), so dropping record/details_test.go is fine.

S3. Analogs outside the owns: forge/FACTORY.md:37, measure/tools/arm.py, forge/tests/test_score.py (non-goal, L-488LOQ); forge/archive (F9).

## Spot-checks

- Size: 108 nonblank non-comment code lines added and 318 removed, against an estimate of 80 (1.35x). Tests: numstat +180 -457 (`git diff -U0`/`--numstat` e532beb9..8cef3ff2, non-test .go / test .go).
- "details.go is local_stage.go moved": `git diff -M --stat` shows the rename `{context/local_stage.go => record/details.go}`, 11 lines changed.
- "safeEnd accepts an empty file only with a real r- request and not under a printed session": read journal.go:234-245. True.
- "doubles via init() because rows imports host_adapter": rows/walk.go uses hostadapter (an import cycle otherwise). True.
- The tools of the free stages in launches.yaml are [read write exec web]. The story rows add write_work, which is why the filter matters (probe 3).
- Builder report: not attached (only the notes in the dispatch), so no `similar:`/`friction:` lines were checked.

## Trail

- Read: RULES.md; parts A 10a, B NE, C NE; NS review F6; worklist L-459PGG, L-476LOQ, L-478LOQ.
- Diff read whole; journal.go, commands.go apply, free save/next/free/brief, local/caller.go, rows/walk_data.go, collect.go finish; base context.go, context_test.go.
- Greps: `context --free` (reader roots less records, -i): 2 tests, 3 non-goal files, 3 archive files, control `free start` 25. `ReadRequest(` base vs head. `knowledge: unavailable`. `PathFile|path_file` readers: journal only. `path_end` in measure/forge tools: none (control: factory has hits). `FreeLine` in rows: constants only. `ReadLaunches|FreeStages(`.
- DoD run (clone): `go test -count=1 ./tools/... ./cmd/factory/` all ok (free 29.1 s, cmd/factory 0.7 s). `rows walk --pilot`: "W1 pilot: shipped checks passed", rc 0. `pages_check`: "pages check: ok", rc 0.
- Probes (forge/tools/mutate_once.py --root clone; `git status --porcelain` empty before and after each, control green each time):
  1. free.go: SessionTicket -> `a["ticket"], error(nil)`; TestInstalledRequest: killed (`free start` exit 0 with FACTORY_STORY="").
  2. journal.go:378 guard -> `pathFile == "" && false`; TestWorkLearnedAndAnswerRoute: survived (F5).
  3. project.go freeToolWords `continue` -> `_ = 0`; TestGrantReadersOverShippedTables: killed ("free tools: [read write_work exec web write]").
