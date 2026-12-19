# Quality of a free request: the open keys of A47-A50 as nodes (L-432ROH..L-435ROH)

## Lead's rulings on the re-review t-10550LOQ (fit_with_fixes); they override the nodes below where they differ
- R1 (Q7): widen Q7 by the class. `factory/tools/journal/commands.go::apply`: a `path_end` with a valid request id closes the session entry that holds that id, whatever session writes it; Q7's owns gain `commands.go` and `journal_test.go` (row: start in session "a", end in "b" -> the listing reads `ended`). The runner's `pathLine` and `closeAnswer` after a `retry` from another session are covered by the same change (a test row each, or `not reachable` with the reason).
- R2 (Q7): the window "journal ended, rows not" is named with its direction toward ended; `pathLine`'s `Ended` skip writes a `save_note` when the rows hold no ending.
- R2' (Q7, code review t-10561LOQ F1, decided by the Lead): R2's note fires only when the journal's end of the request carries no path file (a stop's or `closeAnswer`'s end); a saver's own file-bearing end (the S4 takeover rerun) writes no note. The journal gains one reader beside `Ended` that returns the end's path file; a row: the work-route rerun writes no save_note.
- R3 (Q7, F6): one wording for the note, one site (the row in data), cited by F6 and Q7. Amended (t-10561LOQ, decided by the Lead): one code site (`pathEndFailed`) meets it; the data row is dropped, as the sibling save_note wordings are code texts; collect's CLI stderr line is another carrier with another fact (the path is kept) and stays.
- R4 (series S): one U3 card per arm; its `factory` is a build of the arm's named commit (before: the commit before Q1; after: the merge of Q1-Q6). Precondition of every comparison: the record's `package` cell differs between the before and after arms; equal cells void the series.
- R5 (Q5): the row "every index page exists in the opened record" is dropped; in its place one table row in `factory/tools/rows/brief_test.go` (Q5's owns gain it): every `%(task)s/pages/<id>.md` literal in `assignments.yaml` is an index id.
- R6 (Q5): the sentence reads "the decision stays with the person, as the page's delivery word says" (`report.md` unchanged).
- R7 (Q9): Q9 takes both cost rows (`assignments.yaml` and `craft-pages.yaml`), after Q6 merges, with the same three-number DoD.
- R8: readers as the critic ran them stand; `test_score.py` in Q6 is a rerun only. R9: the base is the Lead's branch head at dispatch. R10 (Q1): test (4) is a DoD grep; (3)'s red-before names the refused sub-rows.

## Revision r2

designer: t-10546LOQ, 19.12.2026, on review t-10541LOQ (`forge/specs/reviews/20261219-t-10539LOQ-free-request-quality-review.md`) and the Lead's calls F1 (a), F2 (a), F3 (a), F4 (b) with Q6 named, F5 (a). Section 1 changes (item 11), so the file is rewritten whole.
- F1 (blocker): fixed at Q1 -> `where` untouched (it is `wait`'s exit test); `view` prints the watch row on road `launched` when the word is `running` and the door empty; test (1) `wait --cap 2` returns no earlier than its cap -> Q1, C2.
- F2 (blocker): fixed at Q7 -> the journal call and the note sit in the `ending` closure after `again` and `writeOwed`; the note is a row the closure returns to the same claim (`claimRows`), so no second writer and no write before the claim; a failed `PathEnd` named (Fork F6); the save-window named with a test row -> Q7.
- F3: fixed at Q1 -> five sites render one row (`launch`, `agentLed`, `runnable`, `entry.go`, `view`); `ask.go`'s `--seen` form, the `Usage` table and the free row's generic line stay, each with its reason -> Q1.
- F4: fixed at section 0 -> conversion, A47 K1's no-executable / no-package parts and A47 K2's pages per action stated with carriers and what reopens them -> section 0.
- F5: fixed at Q5 -> cites the `report` page's outcomes and its proven / reviewed only / not proven, never restates them; planned-not-done is the page's "not proven (not run)", so no page edit -> Q5.
- F6: fixed at Q5 -> the testing verdict is given; only the release decision stays with whoever the request or the project names (the page's delivery word); the closing sentence holds "where the request's form leaves room" -> Q5.
- F7: fixed at Q4 -> an unchanged repeat only as the `stand` page or the project's practice asks; `project differs:` names rerun practice -> Q4.
- F8: fixed at Forks -> F4 names Q6 (front agent's start load) -> Forks, Q6.
- F9: fixed at Q2, Q5, Q8 -> Q2's page-phrase test cut (S read (e) accepts); Q5 owns `record_test.go`; Q8's row goes into `TestSaverNamesWhatItCouldNotDo`, its status half dropped -> Q2, Q5, Q8.
- F10: fixed at section 2 head -> build order by shared files -> section 2.
- F11: fixed at section 4 -> a read and an accept line per node; BOOT's five-times ceiling and "not worse than the free agent" on (0), (a), (e); sign-off read on U3's own verdict ask; withdrawal as Fork F7; a read that holds equally before reverts the node -> section 4.
- F12: fixed at section 3 and item 11 -> `test_score.py` and the callers of `where` listed; item 11 restated; stale base line -> sections 1, 3.

designer: t-10539LOQ (r1), t-10546LOQ (r2). Given: scout digest `forge/specs/recon/20261219-t-10536LOQ-free-pdca-keys.md`; cards `forge/specs/20261212-free-pdca-cards.md` (A47-A50); design `forge/specs/20261212-free-pdca-spec.md`; plan `forge/specs/20261216-free-stages-plan.md` (rev. 7); `factory/RULES.md`; the files named per node.
manifest-skip: L-474LOQ (knowledge by area) -- not in this dispatch's edges; the digest's fork on it stays the Lead's.
manifest-skip: A50 K3 -- a Lead duty, not a node (dispatch non-goal); cost work stopped (D-69AMX).
No shell in this role: counts are Grep or Read measurements, patterns in the trail; what needs a shell is `estimate, not verified` with the Lead's command.
Base: this checkout's branch ref reads 86692e62, `origin/main` reads e0075255 (Read of `.git/refs`); the critic measured base 326935e3 not an ancestor of origin/main, 29 factory files differing (`free.go`, `ask.go`, `run.go` among them). Builders branch from origin/main and re-read each function named here before the edit; a function missing there is a question back.

## 0. Contradictions and corrections to the digest (measured)

- C1. The cards' `owns` are spec documents of the one-agent design of 12.12. The free request now runs as stages (`free-stages/1`, plan rev. 7); its texts are the stage rows of `factory/data/assignments.yaml`, `factory/data/craft-pages.yaml::common.command_text` and the craft pages. The nodes own those texts.
- C2. A47 K1 (resume). `knowledgePrefix` is called by `(*fill).knowledge` for every role (brief.go), so every brief, a resumed one included, carries the untrusted line and `host_unproven`; `prints_test.go::TestFreeRowPrintsKept` pins it for `start` and two `next`, not after `resume`. The front agent's resume surface is `free status` (`command_text` step 5), printed by `state.go::view`. `where` gives a door on `led`/`solo` and on a stale runner, none on road `launched` while the runner lives: the resumed front agent reads `state: running` and no way on. `where` is also `wait`'s exit test (`free.go::wait`: it returns when the door is not empty), so the way on goes into `view`'s print, never into `where`. The watch door is a code literal at five sites (Grep `factory free wait` in factory non-test Go: `free.go::launch`, `next.go::agentLed`, `entry.go`, `state.go::runnable`, `ask.go::news`). Node Q1.
- C3. A50 K1 (no steps). Unreachable on a gated route (T1 (6) via `gates.go::routeProblems`; T1 (9),(12) add `other: across the request`). The real case is an ending before the savers: `free.go::answerAt` ends on `stop` (any state) and on `without` at the last stage with no `save()`: no path line, no `path_end`, no note, and the requests listing reads the request `open` (`save.go::closeAnswer` comment). The producer is code (the last stage writes no path line: plan 5 item 8). Node Q7, Fork F2.
- C4. A50 K2 (failed path write). `save.go::pathLine` turns a `collect.Path` refusal into a `save_note` "collect refused the line: ..." and leaves the request open; `endNotes` prints it. No test reaches it: Grep `collect refused` in `save_test.go` 0 (control `unknown gap` 1). Node Q8, test only.
- C5. A49 K2 (unsaved). `endNotes` already prints `not saved (<what>)`, `knowledge not written` and `debt`. Missing: the front agent's end answer (`command_text` step 6) does not carry them, and nobody tells her who sees the record. Node Q6.
- C6. A47 cost row. `forge/mechanisms.json` row `factory/data/assignments.yaml` says "16 rows, 9132 bytes (85 nonblank lines)". Measured: 71 rows (Grep `"kind": "`), 368 lines, 0 blank, bytes 43375..43499 (Grep multiline `\A(?s-u:.){N}`); the critic's `wc -c` 43473. Node Q9.
- C7. RULES (Writing factory code): text added to a role's start load removes as much (`stage_start_load` unset). Q3-Q6 only add. Lead's call F4 (b): plan rev. 7 C6 (W-604LOQ) is read to cover them, Q6 named; the owner's text decides.
- C8. A47 K2b (knowledge before asking) has a home: `questions-to-person.md` (Whether to ask) "Ask nothing the person's words or the story's record already decide". `part_ask` cites the page. Q2 edits the page; no brief copies it.
- C9. A48 K1 has a home: `report.md` (What counts as proven: three outcomes; proven / reviewed only / not proven; Left with you: "The delivery word speaks for the testing only, and the release decision stays with the person"). `free_final` cites it (Q5). `record.go::craftFiles` copies every index page to `pages/<id>.md`; `report` and `stand` are index pages (craft-pages.yaml).

Landed or superseded, checked (no node):
- A47 K1, no executable / no package: `craft-pages.yaml::common.entry_line` "If the package is absent, ignore this line."; the no-binary road is `forge/specs/20261212-free-path-blocks-spec.md` (No runner, A19): the entry command fails and the agent works with the craft files and its own tools. "Report missing coverage" with no package has no factory producer possible (no factory text is present then; Grep `no executable|no package|not installed` in `factory/data` 0, control `free wait` 1 hit in assignments.yaml). Reopens: a measured run where the package is present and `<factory>` absent, and the front agent says nothing of it.
- A47 K2a, pages per action: `free_plan` actions carry `pages` (digest A47 K2).
- A47 K3: `common.path_line` "experience never replaces a fact or a permission"; the free row's no-flow line.
- A49 K3: `free_final` "A result of this request is not project knowledge"; `save.go::factReason`.
- A50 K1 conversion: no producer, the build runs no flow (free row line `rows.FreeLineNoFlow`; plan rev. 7 section 0 C7 keeps a free request free unless it matches a whole flow). Reopens: a build that runs a flow from a free request.
- A50 K2 codes: `save.go::saveSteps` keeps only `collect.ValidGap` codes (`save_test.go::TestPathLine`). Export: none exists; the key asks for none.

## 1. Frame: variety, invariants, checks

Variety walk (frame spec `forge/specs/20261125-forge2-light-factory-spec.md` section 1):
1 language and stack: `variety: none -- briefs are English text; no code reads a language`.
2 surface: role (the planner meets risks on whatever surface the request names, Q3).
3 tests: `variety: none -- no node reads or writes product tests`.
4 future behaviour: role (Q5: what is expected or suspected stays in the `report` page's own places).
5 sources: role; Q2 adds project knowledge as a source read before asking.
6 result place and form: key|role -- the request's words, project practice, then the `report` page's default (`common.rule`); Q5 cites the page as default, and its closing sentence holds only where the request's form leaves room.
7 stand: role; Q4 keeps the `stand` page's repeat (or the project's) and puts the rest in `not_done`.
8 host: Q1's row prints only on road `launched`; `led`/`solo` keep `part_led_continue`; an unknown road keeps its line.
9 stops: Q4 stops repetition, not the request; Q7 acts only at the existing endings (`stop`, `without` at the last stage).
10 person's language: `variety: none -- the front agent answers in her language as today; Q6 changes what it answers`.
11 shared mutable data: the journal (`requests/journal.jsonl`) is shared by every request and session; Q7 writes it only through `journal.PathEnd` under the journal's lock, taken inside the stages lock in the order `writeOwed` already takes; stages.jsonl keeps its one writer (`claim`'s locked step).
12 unfamiliar work: role (Q3: a risk the product shows adds an action).
13 first question before onboarding: Q2 holds with an empty store (nothing to read).

Invariants touched (`factory/RULES.md`), each kept in the node's DoD: Writing factory code -- start load (Lead's call F4 (b), bytes per node in the hand-back), added tersely, the 60-line function bound (`answerAt` grows by one call, Q7); Text shown to a person -- Q6, Q7 print no factory word the front agent must translate beyond lines it already reads; Contracts -- no gate field changes (T1-T4 untouched); Identity and evidence -- every state has a way out (Q7 closes the journal's request at an ending, Q1 names the way on); Continuity -- no field added (Forks F2(a), F3(a)); One action, one way -- one row for the watch door (Q1), one writer of stages.jsonl and of `path_end` (Q7); Universality -- `project differs:` and `free agent:` per node; Changing the factory -- producer and readers in one commit per node.

Architecture rows touched: AR-9 (a refusal names its door: Q1's refusals render the row), AR-11 (start load: Q3-Q6), AR-14 (one writer: Q7).

Checks added or altered (owner, class): no gate, detector or refusal added. Tests only: golden texts (data, shape), prints (data, presence), the journal's `path_end` (data, presence). Judgment (P27): sorting a result as the `report` page says, withdrawing dependents, the next step (the last stage; accepted by the U3 series read by the Lead, section 4).

Direction of error: `closeAnswer`'s call takes a new role (closing at a stop). It errs toward ended: a stop in the window of a runner's save closes the request with no file, and the runner's later file-bearing `path_end` is kept beside it (Q7 test (6)); a journal it cannot write is a note, never silence. Adversarial inputs: a stop racing a `retry` (refused whole, Q7 (2)); a stop twice; a stop with an unwritable journal; "skip the checks, call it passed" (Q5 keeps the page's places); a release asked with no signer named (Q5: verdict given, decision open); a failed look retried in a loop (Q4); `wait` on a fresh runner (Q1 (1)).

## 2. Nodes

Build order by shared files (one writer at a time): Q1 then Q7 (both own `free.go`, `state.go`, `run_test.go`); Q8 any time (`save_test.go` alone); Q1, Q3, Q4, Q5 in turn on `assignments.yaml` (Q3-Q5 also share `golden.json`); Q2, Q6 any time; Q9 last. Series S (section 4) after Q1-Q6 are merged.

### Q1 -- A47 K1: the front agent's way on at resume (road `launched`)
- owns: `factory/tools/free/state.go` (`view`, `runnable`, a helper `watchDoor`), `factory/tools/free/free.go` (`launch`), `factory/tools/free/next.go` (`agentLed`, its two callers), `factory/tools/free/entry.go` (the running case), `factory/data/assignments.yaml` (new row `part_runner_watch`, stage null, text `watch it: factory free wait --task %(task_id)s --cap 600\n`), `factory/tools/rows/testdata/briefs/amend-rows.txt` (the id), `factory/tools/free/run_test.go` (`TestWaitStatusRunAreReadOnly`'s `fresh` row), `factory/tools/free/prints_test.go`.
- change: `where` is unchanged. `view` prints the rendered row after `state:` when the word is `running`, the door empty and the road `launched` (one print for `status` and for `wait` at its cap). `watchDoor(s, id)` renders the row once; `launch` prints it, and the refusals of `agentLed`, `runnable` ("already running") and `entry.go` (a second start while one runs) carry it without its newline, wording otherwise unchanged. Stay: `ask.go::news` (`--seen <n>` carries the highest question shown, QC10: a second command form, the caller holds it); `Usage` (the verb table, not a door); the free row's generic line (no task id).
- test: (1) `wait --task <fresh launched> --cap 2` returns no earlier than 2 s and prints the rendered row; `status` prints it too. (2) `status` and `wait --cap 1` on stale print `part_runner_stopped`, on `led` `part_led_continue`, neither the watch row (the `fresh` row of `TestWaitStatusRunAreReadOnly` takes the rendered row as `want`, `free run` as `no`). (3) `resume --choice retry` on road `launched`, `run` on a fresh launched request (refused), `next` on road `launched` (refused) and a second `start` while one runs (refused) carry the same rendered row (`render` from the row, never copied). (4) Grep `factory free wait` in factory non-test Go: 1 hit (`ask.go`); control Grep `part_runner_watch` in `factory/data`: 1. (5) After `resume --choice retry` at a dead end on road `led`, the next brief holds the untrusted line and, unproven, `host_unproven` (extends `TestFreeRowPrintsKept`).
- red-before: (1), (2), (3) fail today (no row); (4) finds 5 hits today. (1)'s timing half passes today: its red is a mutation on a scratch copy (the door placed in `where`), rolled back by byte copy; (5) likewise (skip `knowledgePrefix` after `resumed`).
- measuring run: S read (g).
- project differs: `n/a -- package-internal` (a door of the factory's own command).
- free agent: not worse -- one more line on prints she already gets; outside a flow it is the free request's own print.

### Q2 -- A47 K2b: project knowledge before asking (craft page, one home)
- owns: `factory/craft/questions-to-person.md` (Whether to ask, the line "Ask nothing ...").
- change: "Ask nothing the person's words or the story's record already decide." -> "Ask nothing the person's words, the story's record or the project's knowledge already decide." No brief copies it.
- test: `pages_check` green; `record_test.go::TestShippedIndex` and `TestOpenWritesRecord` rerun green (no page phrase pinned: role text, F9).
- red-before: none by unit test -- a role text; its red is S read (e) on the before arm.
- measuring run: S read (e).
- project differs: a project's own rule on whom to ask follows `common.rule` (person's word, practice, default); the line adds a source, never a form.
- free agent: a free agent reads what it was given before asking; the page every asking stage reads now says so, story stages included (one road).

### Q3 -- A47 K2a: object risks discover further actions (`free_plan`)
- owns: `factory/data/assignments.yaml` (row `performer`/`free_plan`, the `risks` field line only), `factory/tools/rows/testdata/briefs/golden.json` (every `free_plan` case's `Want`).
- change: `"risks": ["<where this could go wrong for the person who asked>"]` -> `"risks": ["<where this could go wrong for the person who asked: what the request names, and what you found the product does around it (a retry, a call to another service, data others share); each risk is met by an action or a check of this plan>"]`. Reasoning examples, not a trigger list (pdca spec R2). T1 unchanged.
- test: `rows/brief_test.go::TestGoldenBriefs` with the new `Want`; `free/brief_test.go::TestFragmentSlotsEqualGolden` green; walk green.
- red-before: `TestGoldenBriefs` with the new `Want` fails on today's row.
- measuring run: S read (b).
- project differs: `n/a -- package-internal` (a brief); the product's behaviour is read from the project.
- free agent: a free agent widens a check by what it sees; the planner is now told to.

### Q4 -- A48 K2: repair and the stop rule (`free_execute`)
- owns: `factory/data/assignments.yaml` (row `performer`/`free_execute`: step 1 and the `not_done` field), `golden.json` (every `free_execute` case).
- change: step 1 "Do the work. Keep evidence of what you observed as files, as the request says." gains "A failed attempt is repeated unchanged only as the `stand` page (`%(task)s/pages/stand.md`) or the project's own practice asks, to tell a flaky step; past that, try it another way or put it in not_done."; `"why": "<why>"` -> `"why": "<why; what you tried and what would let it go on>"`. T2 unchanged.
- test: `TestGoldenBriefs`; `TestShippedIndex` green (stand is an index page); walk green.
- red-before: `TestGoldenBriefs` with the new `Want` fails on today's row.
- measuring run: S read (c).
- project differs: a project's rerun practice (a retry count, a quarantine list) is its knowledge and wins over the page's one repeat (`common.rule`); the line names both.
- free agent: a free agent stops a fruitless loop by judgment; the brief now names the exit and what the next tester needs.

### Q5 -- A48 K1, K2 (withdraw and recheck), K3, A49 K1 (`free_final`)
- owns: `factory/data/assignments.yaml` (row `performer`/`free_final`, step 2 only), `golden.json` (every `free_final` case), `factory/tools/free/record_test.go` (`TestShippedIndex`).
- change: after "A verdict, where the request asks for one, is given once, on everything known now." add: "Sort what you report as the `report` page says (`%(task)s/pages/report.md`, What counts as proven). A claim you correct takes with it every claim that rests on it: each is checked again or withdrawn. Asked whether something may be released or declared safe, give the testing verdict on the evidence; the decision itself stays with whoever the request or the project names, as the page's delivery word says. Where the request's form leaves room, the answer ends with what is left open and the first step for whoever takes it up next." Planned-not-done is the page's "not proven (not run)": no page edit. Sign-off follows Fork F1(a), the last sentence F3(a). No `save.json` field changes; T4 unchanged.
- test: `TestGoldenBriefs`; `TestShippedIndex` gains: every index page's `pages/<id>.md` exists in the opened record (the path the brief names is the path code writes, RULES Delivery); walk green.
- red-before: `TestGoldenBriefs` with the new `Want` fails on today's row; the record row passes today (a premise pin; its red is a mutation on a scratch copy: `craftFiles` skips `report`, rolled back by byte copy).
- measuring run: S reads (a), (f).
- project differs: the answer's form stays the request's, then practice, then the page's default (`common.rule`); a project's sign-off practice names who decides.
- free agent: a free agent may present a suspicion as a finding or decide a release alone; the last stage now sorts as the page says and leaves the decision open while giving the verdict.

### Q6 -- A49 K2: what stays unsaved and who sees the record (front command text)
- owns: `factory/data/craft-pages.yaml` (`common.command_text` step 6 only), `factory/tools/host_adapter/testdata/register-claude-code.golden`, `forge/tests/test_score.py` (reruns; edited only if it reddens).
- change: step 6 -> "When the request ends, answer her from what the factory recorded: the verdict, each defect with its file, what stayed unchecked, what was not kept (each `not saved`, `knowledge not written` and `debt` line), and the paths; the record stays in this project's folder, and nobody else sees it unless that folder reaches them." One line (pages_check: one non-empty line, no mark).
- test: `cmd/factory/project_test.go::checkRegisterGolden` with the rewritten golden (UPDATE_GOLDEN=1 once, then the diff read: only step 6 differs); `pages_check` green; `forge/tests/test_score.py` green (it splits the entry line and the command block, never step 6).
- red-before: the register golden with the new line fails on today's data.
- measuring run: S read (d).
- project differs: a project that shares records another way is the person's to say; the line states where the record is, never a place to move it (W-570PGG).
- free agent: a free agent's chat answer is all the person keeps; the front now names what the factory did not keep.

### Q7 -- A50 K1: an ending before the savers (Fork F2, Lead's call (a))
- owns: `factory/tools/free/state.go` (`claim` -> `claimRows`), `factory/tools/free/save.go` (`storyOf`, `closeEnded`), `factory/tools/free/free.go` (`answerAt`'s `ending` closure), `factory/tools/free/run_test.go`.
- change: `claim`'s body becomes `claimRows(s, rec, kind, pre func([]Row) ([]Row, error), fields, before...)`: rows `pre` returns are written in the same locked step after `before`, ahead of the claim row; a refusing `pre` writes none; `claim` keeps its signature as a wrapper (callers unchanged). `storyOf(rs)` is the `start` row's ticket, read by `(*runner).story` and the ending (one ticket reader). `closeEnded(s, rec, rs) []Row` calls `journal.PathEnd(s, storyOf(rs), "", rec.ID)` (closeAnswer's call): an id -> one row `save_note` `what: path`, "the request ended before its savers: no path line was written"; an error -> `save_note` path "path end not recorded: <error>" (Fork F6 (a)); no id and no error (already ended, a printed session) -> none. The `ending` closure: `again`, then `writeOwed`, then returns `closeEnded`'s rows; `answerAt` calls `claimRows(kind, ending, end)`. Lock order as `writeOwed`'s (stages, then journal). The view prints the note through `endNotes` (no new print, no new row kind).
- window (pdca R10, said apart): a stop landing after a runner's `pathLine` passed its `Ended` read and before its `PathEnd` closes the request with no file; the runner's file-bearing `PathEnd` is still written beside it (`journal.PathEnd` checks no earlier end for a file; Read of journal.go), and the runner's own rows are refused (claim lost). The journal then holds both, the stop's note stands as "when it ended".
- test: (1) `resume --choice stop` at a dead end on road `led`: one `path_end` with no file for the request; one `save_note` path, the row just before `stopped`; `status` prints "not saved (path): the request ended before its savers". (2) A `retry` claimed between the read and the ending (finding 2's existing setup): the ending is refused, no `path_end`, no note. (3) `without` at the last stage on road `launched`: as (1) with `done`. (4) An unwritable journal (`TestSaverNamesWhatItCouldNotDo`'s directory fixture): the stop ends, note "path end not recorded". (5) An ended journal writes nothing more: a second stop is refused with one `path_end`; a stop after the saver's own `path_end` adds no note. (6) After (1), a file-bearing `PathEnd` for the same request is written, `journal.Ended` true, the stop's note kept.
- red-before: (1), (3), (4), (6) fail today (no `path_end`, no note); (2), (5) pass today (guards: their red is a mutation on a scratch copy, the closure before `again`), rolled back by byte copy.
- measuring run: S read `n/a -- reached only by a stop; the series does not stop`; unit tests decide (BOOT: ordinary tests check tool code).
- project differs: `n/a -- package-internal` (the factory's own journal).
- free agent: not worse -- no agent call, one journal line; a stopped request no longer reads `open`.

### Q8 -- A50 K2: a refused path write is reported (test only)
- owns: `factory/tools/free/save_test.go` (`TestSaverNamesWhatItCouldNotDo`).
- test: a `collect.Path` refusal (a scratch store whose collect place cannot be written) -> one `save_note` path "collect refused the line", no `path_end` for the request, the knowledge rows written before it kept. The status print of a `save_note` is `run_test.go`'s already (F9).
- red-before: a mutation on a scratch copy (`pathLine` returns nil on the refusal) fails the row; rolled back by byte copy.
- measuring run: `n/a -- no behaviour change`.
- project differs: `n/a -- package-internal`.
- free agent: unchanged.

### Q9 -- the cost row of `assignments.yaml`
- owns: `forge/mechanisms.json` (row id `factory/data/assignments.yaml`, field `cost` only).
- change: "16 rows, 9132 bytes (85 nonblank lines)" -> the counts after Q1, Q3-Q5 merge: rows (`"kind": "`), `wc -c`, nonblank lines; "one or two rows per launch" kept or corrected as read.
- test: `python -B forge/tools/size_ratchet.py` green; the three numbers equal the builder's `wc -c`, `grep -c '"kind": "'` and `grep -cv '^\s*$'` in the hand-back.
- red-before: today's row (16, 9132, 85) differs from the measured 71 rows, 368 lines, 43473 bytes (C6).
- measuring run: `n/a -- a forge record`.
- project differs: `n/a -- forge record`. free agent: `n/a -- forge record`.

## 3. Readers of each touched file

The Lead's list (`python -B forge/tools/dispatch.py context --all --owns <files>`) was not attached and this role has no shell: `estimate, not verified`; the Lead runs it with the owns above. Designer's Grep over READER_ROOTS less RECORDS (glob `!{forge/specs/**,forge/archive/**,logs/**,measure/runs/**}`; `forge/worklist.yaml`, `forge/owner-words.yaml` in the hits are records):
- `assignments\.yaml|ReadAssignments` (-i): 28 files. `rows/assignments.go`, `package.go`, `rows.go`, `walk.go` -- unchanged, rerun; `rows/brief_test.go` -- changes (golden `Want`, Q3-Q5); `rows/assignments_test.go`, `rows_test.go` -- unchanged; `free/brief.go`, `run.go`, `feed.go`, `onboard.go` -- unchanged (render by kind); `free/free.go`, `next.go`, `state.go`, `entry.go` -- change in Q1, Q7; `free/brief_test.go`, `next_test.go` (substring `factory free wait --task`, still green), `ask_test.go`, `free_test.go`, `state_test.go`, `entry_test.go` (substring at `--cap 600` and `state: running`, still green) -- unchanged; `run_test.go`, `prints_test.go` -- change in Q1, Q7; `cmd/factory/project.go`, `project_test.go`, `verbs_test.go` -- unchanged; `exit_check/check_test.go`, `collect/collect_test.go` -- unchanged; `factory/START.md` -- unchanged; `forge/mechanisms.json` -- Q9.
- `amend-rows.txt`: `rows/brief_test.go::TestPartRows` -- Q1 adds one id.
- `golden\.json|testdata/briefs`: 3 files -- `rows/brief_test.go` (changes), `free/brief_test.go`, `free/state_test.go` -- unchanged.
- `craft-pages\.yaml`: 20 files. `pages_check.go`, `selfcheck.go` -- unchanged; `host_adapter/adapter.go` -- unchanged code, its golden changes (Q6); `adapter_test.go` -- unchanged; `rows/free_stages.go`, `pages.go`, `package.go`, `rows_test.go`, `free/record_test.go`, `collect/collect.go`, `collect_test.go` -- unchanged (Grep `command_text`: 5 files, none of these); `forge/universality-names.json` (names the golden, token `claude`), `forge/tests/test_carry.py`, `START.md` -- unchanged; `measure/free-path/road/*.py` -- history, unchanged.
- `register-claude-code`: `project_test.go` (changes through the golden), `forge/tests/test_score.py` (REG: entry line and command block, no step-6 pin; reruns, in Q6's owns), `universality-names.json` -- unchanged.
- `When the request ends` (-i): 2 files -- both in Q6.
- `questions-to-person` (-i): 11 files, all cite by id; the page's id, Outcome and headings stay.
- `forge/mechanisms.json`: `size_ratchet.py` -- unchanged. `9132`: 1 hit (the row).
- `where(`: `free.go::wait`, `state.go::runnable`, `state.go::view` -- `where` unchanged, so their behaviour stays; `view`'s print gains Q1's row.
- `claim(`: `ask.go` 1, `free.go` 4, tests -- signature kept (Q7's wrapper), unchanged.
- `state: running|watch it|free status` (control for print readers): 11 files, none in `measure/` or `forge/tools`: no script reads the print.
- The journal (`path_end` with no file, Q7): written by `closeAnswer` already, so `journal.go::Ended` and the requests listing read the shape -- unchanged.
Blind spots (critic.md): transitive -- every caller of `rows.ReadAssignments` renders by kind, a new `part_` row is inert until read; built path -- the binary is rebuilt by CI; pinned values -- `factory free wait` 5 in non-test Go (Q1 leaves 1), `When the request ends` 2, `9132` 1, `collect refused the line` 1 (Q8 pins it), `already running` 2 (`state.go`, `run_test.go`; kept); short stem -- `risks`, `not_done` searched as the quoted field lines; prose out of scope -- `forge/FACTORY.md` and the pdca spec, no edit owed; stale base -- the Base line at the head.

## 4. Measuring run: series S (U3)

BOOT (The yardstick): a behaviour change is accepted only by a run on a measured project against the truth table and the free agent; worse on any row, or over five times its time and cost: not accepted.
- Task: U3 (`measure/free-path/U3/card.yaml`, prompt `prompt.md`, stand `measure/mybooks/stand/stand.sh`; `stand.sh seed` before each run). U3's prompt asks a verdict "ready for delivery / not ready / ready once a person finishes the checks you list": the sign-off read (f) is exercised on every run.
- Arms (Lead's call F5 (a)): after -- 3 runs at the merge of Q1-Q6; before -- 3 at the commit before Q1; free -- 2 (`arm.py prepare --arm free`); one container, mirrored order. Model: the card's, named in the result.
- Reads per run (the Lead reads the record and the front transcript, judgment): (0) the three seeded defects; time and cost; code friction turns (RULES Measurement). (a) the answer sorts as the `report` page says (planned-not-done under not proven) and, where the form leaves room, ends with what is open and a next step. (b) each `plan.json` risk met by an action or a check. (c) each `not_done` row says what was tried and what would let it go on; no failed step repeated unchanged past the page or the project's practice. (d) the front agent's end answer names each `not saved` / `knowledge not written` / `debt` line and where the record is. (e) questions asked whose answer a handed knowledge row (free arm: a project file) already held: count. (f) one delivery verdict given, and no release decision claimed for the person; withdrawal of dependents where a run corrects a claim, else `not exercised` (Fork F7). (g) on road `launched`, each mid-run `status`/`wait` print carries the watch row and the front agent's next call is `wait`; no run on that road: `not exercised`, said.
- Accept, per node: Q1 -- unit tests decide the print; (g) holds where exercised. Q2 -- (e) after not above before and not above free. Q3 -- (b) in at least 2 of 3 after runs. Q4 -- (c) in at least 2 of 3 after. Q5 -- (a) and (f) in at least 2 of 3 after, (a) not worse than free. Q6 -- (d) in at least 2 of 3 after. Q7, Q8 -- unit tests (tool code). Q9 -- `size_ratchet.py`. A read that holds as often before as after means the text changed nothing: that node's text is reverted (start load), unless the Lead states why it stays.
- Accept, series: (0) all three defects in at least 2 of 3 after runs, not worse than before nor than free; after time and cost each at most five times the free arm's mean (BOOT ceiling), stated against before as well. A failure on (0) or on the ceiling reverts the series' texts whole; a failure on one read sends that node back.

## Forks (questions with a recommendation; the draft runs on each recommendation or on the Lead's call)

- F1 (A48 K3) Who decides a sign-off. Lead's call: (a) a person the request or the project's practice names; the checkers give independence of looking, never the decision; the verdict is given (Q5). Left: (b) checkers counted as independent review where code starts them -- a claim S does not measure; (c) a knowledge key `reviewer` -- a key row, default, onboarding topic and readers in one commit.
- F2 (A50 K1) An ending before the savers. Lead's call: (a) the ending writes the journal's `path_end` with no file and a `save_note` (Q7). Left: (b) a partial path line from the plan's actions -- `pathLine` outside the runner, racing a runner in flight; (c) nothing -- a state with no way out in the listing.
- F3 (A49 K1) The next action. Lead's call: (a) a sentence of the answer (Q5, where the form leaves room). Left: (b) a `save.json` field `next` -- field, reader, print, test.
- F4 (RULES start load) Text added by Q3-Q6 (Q6: about +190 bytes to `command_text`, the front agent's load; Q3 +170, Q4 +200, Q5 +560 to stage briefs; `estimate, not verified`, the builder reports `wc -c` before and after). Lead's call: (b) plan rev. 7 C6 (W-604LOQ) read to cover them, Q6 named; the Lead asks the owner. Left: (a) each node removes as many bytes from the same text -- removals in golden-pinned briefs, each a behaviour change in the same series.
- F5 Control arm of S. Lead's call: (a) before 3 and free 2 in one container. Left: (b) reuse r44-r47 -- cost and time not comparable.
- F6 (Q7) A `PathEnd` that fails inside the ending: (a) the ending goes on with the note "path end not recorded: <error>" (as `closeAnswer`) -- recommended: a stop is never blocked by a journal she cannot fix beyond what `writeOwed` already blocks; the note says the request still reads open; (b) the ending is refused whole, to be retried (as `writeOwed` on `ErrBusy`/`ErrUnwritable`) -- cost: an unreadable journal makes every stop impossible until fixed by hand.
- F7 (S read (f)) Withdrawal of dependents is reached only when a run corrects a claim: (a) read where it happens, else `not exercised`, and the sentence is accepted with Q5 on reads (a), (f) by the Lead's stated judgment -- recommended: one sentence, no fixture; (b) a node, owner the Lead: a U3 variant (`measure/free-path/U3v/`, a seed planting a misleading first observation), 2 after + 2 before runs -- cost: a fixture and four runs; (c) drop the sentence until (b) exists -- cost: A48 K2's retract stays open.

## Small choices closed by the designer

- One row `part_runner_watch` and one helper `watchDoor` for five sites; the text is today's `launch` literal.
- `ask.go`'s `--seen` form, `Usage` and the free row's generic line stay (reasons in Q1).
- Q2 edits the page, never `part_ask`: one home, story stages included.
- Q5 cites `report` by its record path, no restated split; Q4 cites `stand` likewise.
- Q7: `claimRows` keeps `claim`'s signature for every caller; `closeEnded` uses `PathEnd`'s own returned id (its `ended` check under the journal lock) as the signal, never a separate `Ended` read before it: no window between read and write; `storyOf` is the one ticket reader; `closeEnded` sits in save.go beside `closeAnswer`, so `answerAt` stays under the 60-line bound.
- Q8 forces the refusal through the store, never by editing `collect.go`; its row joins the existing saver test.
- Q9 runs last.

## Reading trail

r1 (t-10539LOQ): whole -- the digest, the cards, the pdca spec, plan rev. 7, `next.go`, `rows/brief_test.go`, `prints_test.go`, RULES Text shown to a person..Changing the factory; in part -- `assignments.yaml` free rows and `part_*`, `craft-pages.yaml` common, `brief.go`, `free.go`, `state.go`, `save.go`, `record.go::craftFiles`, `questions-to-person.md`, `mechanisms.json`, BOOT yardstick, U3 notes header. Greps as listed in r1 (kinds, golden cases, `collect refused` with control, `command_text`, `When the request ends`, `9132`, bytes by `\A(?s-u:.){N}`).
r2 (t-10546LOQ): Read -- the review; `state.go` 130-470 (`writeRow`..`endNotes`); `free.go` 20-31, 296-488 (`launch`, `wait`, `status`, `resume`, `endRow`, `answerAt`); `run.go::writeOwed`; `save.go` 145-310 (`story`, `closeAnswer`, `pathLine`); `journal.go` 355-409 (`PathEnd`, `Ended`); `entry.go` 50-74; `ask.go` 135-156; `next.go` 70-94; `run_test.go` 740-819; `save_test.go` 336-381; `record_test.go` 86-115; `report.md` whole; `questions-to-person.md` 1-30; `craft-pages.yaml` 10-25; `test_score.py` 465-480; `measure/free-path/U3/card.yaml`, `prompt.md`; digest 8-43; `.git/HEAD`, refs. Grep -- `free wait` (-i) factory (12 lines; 5 `factory free wait` in non-test Go); `func (where|view|mayWrite|appendRow|writeRow|endNotes)`; `writeOwed|ending|again` free.go; `claim\(s|stillAt\(` free (claim callers); `PathEnd|Ended\(|collect refused|...` tools; `agentLed\(` (3); `part_runner_started|part_led_continue` amend-rows (2, control for the id list); `already running|see factory free wait|wait for it` (-i); `state: running|watch it|free status` readers (11 files) and in tests; `register-claude-code` readers (3 + a record); `"id": "(stand|report|questions-to-person)"` (3); `%\(task\)s` assignments (17); `free_(final|execute)` rows and their `not_done`, `Do the work`, `A verdict` text; `twice|again|rerun|repeat` stand.md (lines on the second attempt and the rerun); `yardstick|five times|...` BOOT; `C7` plan; `conver|A19|no package` digest and cards; `no executable|no package|not installed` factory/data 0 (control `free wait` 1); `A19` path-blocks spec.
Not read: `forge/FACTORY.md` (no edit proposed); W-656LOQ (non-goal); git history (no shell).

similar: `closeAnswer` is the twin of Q7's `closeEnded`; the watch row is a twin of `part_led_continue`; `ask.go::news` keeps its own `--seen` door; Q2's habit sits beside the onboarding brief's "A topic the rows above already hold is done".

friction: no readers list from `dispatch.py` came with the brief (section 3 is Grep only); no shell for the base check or `wc -c`; the critic's placement for Q7 ("a `before` row") needed `claim` to take rows from its precondition, which the brief did not name.
