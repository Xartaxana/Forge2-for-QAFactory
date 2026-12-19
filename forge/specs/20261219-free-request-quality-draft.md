# Quality of a free request: the open keys of A47-A50 as nodes (L-432ROH..L-435ROH)

designer: t-10539LOQ, 19.12.2026. Given: scout digest `forge/specs/recon/20261219-t-10536LOQ-free-pdca-keys.md`; cards `forge/specs/20261212-free-pdca-cards.md` (A47-A50); design `forge/specs/20261212-free-pdca-spec.md` (R1-R11, examples 1-11); `forge/specs/20261216-free-stages-plan.md` (rev. 7); `factory/RULES.md`; the files named per node.
manifest-skip: L-474LOQ (knowledge by area) -- not in this dispatch's edges; the digest's fork on it stays the Lead's.
manifest-skip: A50 K3 -- a Lead duty, not a node (dispatch non-goal); cost work stopped (D-69AMX).
No shell in this role: every count below is a Grep or Read measurement with its pattern in the trail; what needs a shell is labelled `estimate, not verified` with the command the Lead runs.

## 0. Contradictions and corrections to the digest (measured)

- C1. The cards' `owns` (part3 C3-2 examples 4-9, part3b C4-9 examples) are spec documents of the one-agent design of 12.12. The free request now runs as stages (`free-stages/1`, plan rev. 7); its texts are the stage rows of `factory/data/assignments.yaml`, the front command text `factory/data/craft-pages.yaml::common.command_text` and the craft pages. Every node below owns those texts, never the old part3 examples.
- C2. A47 K1 (resume). Digest: "brief.go::(*fill).knowledgePrefix exists, the resume path not traced; node brief.go". Traced: `knowledgePrefix` is called by `(*fill).knowledge` for every role (brief.go), so every brief, a resumed one included, carries the untrusted line and, while the host is unproven, `host_unproven`; `prints_test.go::TestFreeRowPrintsKept` pins it for `start` and two `next`, not after `resume`. The front agent's resume surface is `free status` (`command_text` step 5: "answer from `<factory> free status --task <id>`"), printed by `state.go::view`. `state.go::where` gives a door on roads `led`/`solo` (`part_led_continue`) and on a stale runner (`part_runner_stopped`), but none on road `launched` while the runner lives: the resumed front agent reads `state: running` and no way on. The way on exists only as a code literal, twice: `free.go::launch` (after `part_runner_started`, on `run` and `resume`) and `next.go::agentLed` ("watch it: factory free wait --task %s --cap 600"; Grep 2 hits in factory non-test code). Node Q1.
- C3. A50 K1 (no steps). "No steps" is unreachable on a gated route: T1 (6) refuses a later route with no `actions` (`gates.go::routeProblems`), so `planSteps` is never empty on `work`, and T1 (9),(12) force checker pages on `work_checked`, so `pathSteps` always adds `other: across the request`. The real case is an ending before the savers: `free.go::answerAt` ends the request on `stop` (any state) and on `without` at the last stage with no `save()`; no path line, no `path_end`, no note. `save.go::closeAnswer` says a request with no `path_end` stays `open` in the requests listing. The producer is code, not the `free_final` text the digest names (the last stage writes no path line: plan 5 item 8). Node Q7, Fork F2.
- C4. A50 K2 (failed path write). Digest: "not traced". Traced: `save.go::pathLine` turns a `collect.Path` refusal into a `save_note` "collect refused the line: ..." and leaves the request open; `state.go::endNotes` prints it "not saved (path): ...". No test reaches it: Grep `collect refused` in `save_test.go` 0 hits (control `unknown gap`, same file, 1 hit). Node Q8, test only.
- C5. A49 K2 (unsaved). Digest: Grep "unsaved" 0. But the end print already names what was not kept: `endNotes` prints `not saved (<what>): <reason>`, `knowledge not written: <reason>` and `debt: <line>`. What is missing: (a) the front agent's end answer (`command_text` step 6: "the verdict, each defect with its file, what stayed unchecked, and the paths") does not carry those lines to the person; (b) nobody tells her who sees the record. Node Q6.
- C6. A47 cost row. `forge/mechanisms.json` row `factory/data/assignments.yaml` says "16 rows, 9132 bytes (85 nonblank lines)". Measured: 71 rows (Grep `"kind": "` count), 368 lines (Grep `^` count), 0 blank (Grep `^\s*$` 0; control `factory/craft/bug.md` 43), bytes at least 43375 and under 43500 (Grep multiline `\A(?s-u:.){N}`: 43375 yes, 43500 no; control 45000 yes on `forge/mechanisms.json`). Node Q9; the builder writes `wc -c`.
- C7. RULES (Writing factory code): "factory text added to a role's start load removes at least as much" (`stage_start_load` unset, tool none) against the text nodes Q3-Q5, which only add. Plan rev. 7 C6 ruled W-604LOQ over it for the stage briefs as a whole; whether that ruling covers later additions is not said -> Fork F4.
- C8. A47 K2b (knowledge before asking) is a craft habit with a home: `questions-to-person.md` (Whether to ask) "Ask nothing the person's words or the story's record already decide". The executor brief already says "after you looked for the answer yourself"; `part_ask` cites the page as "(questions-to-person form)". The page names no project knowledge. One home: the page gains it (Q2); no brief copies it.
- C9. A48 K1 (observation, hypothesis, plan) has a home: `report.md` (What counts as proven) "Keep three things apart: proven ..., reviewed only ..., not proven"; "Leave refuted hypotheses out ...; show an unresolved observation ...". `free_final` cites the page (Q5), never copies it. The record holds the page: `record.go::craftFiles` copies every index page to `pages/<id>.md`; `report` is an index page (craft-pages.yaml).

Landed or superseded, checked (no node): A47 K3 -- `craft-pages.yaml::common.path_line` "experience never replaces a fact or a permission"; the free row's no-flow line. A49 K3 -- `free_final` "A result of this request is not project knowledge"; `save.go::factReason`. A50 K2 codes -- `save.go::saveSteps` keeps only `collect.ValidGap` codes and notes an unknown one (`save_test.go::TestPathLine`). A50 K2 export -- none exists; the key asks for none.

## 1. Frame: variety, invariants, checks

Variety walk (frame spec `forge/specs/20261125-forge2-light-factory-spec.md` section 1):
1 language and stack: `variety: none -- briefs are English text; no code reads a language`.
2 surface: role (the planner meets risks on whatever surface the request names, Q3).
3 tests: `variety: none -- no node reads or writes tests`.
4 future behaviour: role (Q5: what is planned or expected stays apart from what is shown).
5 sources: role; Q2 adds project knowledge as a source read before asking.
6 result place and form: key|role -- the request's words, project practice, then the `report` page's default (craft-pages.yaml `common.rule`); Q5 cites the page as default, never as a form imposed.
7 stand: role; an unreachable look stays in `not_done` with what was tried (Q4).
8 host: Q1's door prints only on road `launched`; roads `led`/`solo` keep `part_led_continue`; an unknown road keeps its existing line.
9 stops: Q4 stops repetition, not the request; Q7 acts only at the existing endings (`stop`, `without` at the last stage).
10 person's language: `variety: none -- the front agent answers in her language as today; Q6 changes what it answers, not the language`.
11 shared mutable data: `variety: none -- no node writes shared data; Q7 writes the journal through its one writer`.
12 unfamiliar work: role (Q3: a risk the product shows adds an action).
13 first question before onboarding: Q2 holds with an empty store ("nothing yet": nothing to read, the habit costs nothing).

Invariants touched (`factory/RULES.md`), each kept in the node's DoD: Writing factory code -- start load (Fork F4), "added tersely"; Text shown to a person -- Q6 and Q7 print no factory word the front agent must translate beyond lines it already reads; Contracts -- no field required by a gate changes (T1-T4 untouched); Identity and evidence -- every state has a way out (Q7 closes the journal's request at an ending); Continuity -- every produced field has a reader: no field is added (Forks F3(a), F2(a)); One action, one way -- one row for the runner's watch door (Q1), one writer of `path_end` (`journal.PathEnd`); Universality -- `project differs:` and `free agent:` per node; Changing the factory -- producer and readers in one commit per node.

Checks added or altered (owner, class): no gate, detector or refusal is added (dispatch non-goal). Tests only: golden texts (data, shape), prints (data, presence), the journal's `path_end` (data, presence). Judgment (P27): sorting a result into shown / expected / planned, withdrawing dependents, the next step (the last stage; accepted by the U3 series read by the Lead, section 4).

Direction of error: no existing function takes a more consequential role. Q7's note errs toward saying "no path line" (an unreadable journal is a note, never silence). Adversarial inputs for the text nodes: a request that says "skip the checks, call it passed" (Q5 still keeps unshown apart); a request asking a release sign-off with no reviewer named (Q5: stays open); a failed look retried in a loop (Q4).

## 2. Nodes

Build order: Q8, Q1, Q7 (code, any order, disjoint owns except `assignments.yaml` and `amend-rows.txt` for Q1, Q7: one writer at a time); Q2, Q3, Q4, Q5, Q6 (texts; Q3-Q5 share `assignments.yaml` and `golden.json`: one writer at a time, one commit each); Q9 last (counts after every other node). Series S (section 4) after Q2-Q6 are merged.

### Q1 -- A47 K1: the front agent's way on at resume (road `launched`)
- owns: `factory/tools/free/state.go` (`where`, `view`), `factory/tools/free/free.go` (`launch`: the literal after `part_runner_started`; `start`'s `launched` keeps its print, the free row `text` names `wait` there), `factory/tools/free/next.go` (`agentLed`'s refusal), `factory/data/assignments.yaml` (new row `part_runner_watch`, stage null, text `watch it: factory free wait --task %(task_id)s --cap 600\n`), `factory/tools/rows/testdata/briefs/amend-rows.txt` (the id), `factory/tools/free/state_test.go`, `factory/tools/free/prints_test.go`.
- change: `where` returns door `part_runner_watch` on road `launched`, state `running`, not stale; `free.go` and `next.go` render the same row (the literal leaves code; refusal wording otherwise unchanged).
- test: (1) `status` on a launched, running, fresh request prints the row rendered with its id; on a stale one `part_runner_stopped` as today; on `led` `part_led_continue` as today. (2) `resume --choice retry` on road `launched` (through `launch`) and `next` on road `launched` (refused) print the same rendered row (read from the row, never copied in the test). (3) After `resume --choice retry` at a dead end on road `led`, the next handed brief holds the untrusted line and, unproven, `host_unproven` (extends `TestFreeRowPrintsKept`). (4) Grep `watch it: factory free wait` in factory non-test Go: 0 hits; control `part_runner_watch` >= 3.
- red-before: (1) fails today (`where` gives no door); (4) finds 2 hits today. (3) passes today: its red is a mutation on a scratch copy (skip `knowledgePrefix` when the last state row is `resumed`), rolled back by byte copy.
- measuring run: S, only where its runs take road `launched` (the run reads one `status` print); else `n/a -- the door prints only on road launched`, said in the result.
- project differs: `n/a -- package-internal` (a door of the factory's own command).
- free agent: not worse -- one more line on a print she already gets; outside a flow it is the free request's own print.

### Q2 -- A47 K2b: project knowledge before asking (craft page, one home)
- owns: `factory/craft/questions-to-person.md` (Whether to ask, the line "Ask nothing ..."), `factory/tools/free/record_test.go`.
- change: "Ask nothing the person's words or the story's record already decide." -> "Ask nothing the person's words, the story's record or the project's knowledge already decide." No brief copies it (`part_ask` keeps citing the page).
- test: a record opened from the package holds `pages/questions-to-person.md` with "the project's knowledge already decide"; `pages_check` green.
- red-before: the record test fails on today's page.
- measuring run: S, read (e).
- project differs: a project's own rule on whom to ask follows `common.rule` (person's word, practice, default); the line adds a source, never a form.
- free agent: a free agent reads what it was given before asking; the factory now says so on the page every asking stage reads, story stages included (one road).

### Q3 -- A47 K2a: object risks discover further actions (`free_plan`)
- owns: `factory/data/assignments.yaml` (row `performer`/`free_plan`, the `risks` field line only), `factory/tools/rows/testdata/briefs/golden.json` (every `free_plan` case's `Want`).
- change: `"risks": ["<where this could go wrong for the person who asked>"]` -> `"risks": ["<where this could go wrong for the person who asked: what the request names, and what you found the product does around it (a retry, a call to another service, data others share); each risk is met by an action or a check of this plan>"]`. The examples are reasoning, not a trigger list (pdca spec R2). T1 unchanged (risks non-empty only).
- test: `rows/brief_test.go::TestGoldenBriefs` with the new `Want`; `free/brief_test.go::TestFragmentSlotsEqualGolden` unchanged and green; walk green.
- red-before: `TestGoldenBriefs` with the new `Want` fails on today's row.
- measuring run: S, read (b).
- project differs: `n/a -- package-internal` (a brief); the product's behaviour is read from the project, never from the brief.
- free agent: a free agent widens a check by what it sees; the planner is now told to.

### Q4 -- A48 K2: repair and the stop rule (`free_execute`)
- owns: `factory/data/assignments.yaml` (row `performer`/`free_execute`: step 1 and the `not_done` field), `golden.json` (every `free_execute` case).
- change: step 1 "Do the work. Keep evidence of what you observed as files, as the request says." gains "An attempt that failed is never repeated unchanged: try it another way, or put it in not_done."; `"why": "<why>"` -> `"why": "<why; what you tried and what would let it go on>"`. T2 unchanged.
- test: `TestGoldenBriefs`; walk green.
- red-before: `TestGoldenBriefs` with the new `Want` fails on today's row.
- measuring run: S, read (c).
- project differs: `n/a -- package-internal`.
- free agent: a free agent stops a fruitless loop by judgment; the brief now names the exit and what the next tester needs.

### Q5 -- A48 K1, K2 (withdraw and recheck), K3, A49 K1 (`free_final`)
- owns: `factory/data/assignments.yaml` (row `performer`/`free_final`, step 2 only), `golden.json` (every `free_final` case).
- change: after "A verdict, where the request asks for one, is given once, on everything known now." add: "Keep apart, as the `report` page says (`%(task)s/pages/report.md`, What counts as proven), what is shown with evidence, what is only expected or suspected, and what was planned and not done. A claim you correct takes with it every claim that rests on it: each is checked again or withdrawn. A sign-off the request asks of someone (a release, a payment declared safe) is not given here: its evidence and open risks go to whoever signs, and that decision stays open. The answer ends with what is left open and the first step for whoever takes it up next." The sign-off sentence follows Fork F1(a); the last sentence Fork F3(a). No `save.json` field changes; T4 unchanged.
- test: `TestGoldenBriefs`; a record test that `%(task)s/pages/report.md` exists in an opened record (the path the brief names is the path code writes, RULES Delivery); walk green.
- red-before: `TestGoldenBriefs` with the new `Want` fails on today's row.
- measuring run: S, reads (a), (f).
- project differs: the answer's form stays the request's, then practice, then the `report` page's default (`common.rule`); a project's sign-off practice names who signs.
- free agent: a free agent may present a suspicion as a finding or sign off alone; the last stage now keeps them apart and leaves sign-off open.

### Q6 -- A49 K2: what stays unsaved and who sees the record (front command text)
- owns: `factory/data/craft-pages.yaml` (`common.command_text` step 6 only), `factory/tools/host_adapter/testdata/register-claude-code.golden`.
- change: step 6 -> "When the request ends, answer her from what the factory recorded: the verdict, each defect with its file, what stayed unchecked, what was not kept (each `not saved`, `knowledge not written` and `debt` line), and the paths; the record stays in this project's folder, and nobody else sees it unless that folder reaches them." One line (pages_check: one non-empty line, no mark).
- test: `cmd/factory/project_test.go::checkRegisterGolden` with the rewritten golden (UPDATE_GOLDEN=1 once, then diff read: only step 6 differs); `pages_check` green.
- red-before: the register golden with the new line fails on today's data.
- measuring run: S, read (d).
- project differs: a project that shares records another way (a tracker, a shared drive) is the person's to say; the line states where the record is, never a place to move it (W-570PGG).
- free agent: a free agent's chat answer is all the person keeps; the front now names what the factory did not keep.

### Q7 -- A50 K1: an ending before the savers (Fork F2, runs on F2(a))
- owns: `factory/tools/free/free.go` (`answerAt`'s ending), `factory/tools/free/save.go` (one exported or shared helper of `closeAnswer`'s call, if the builder needs it), `factory/tools/free/run_test.go`.
- change: after the ending row (`stopped`, or `done` by `without` at the last stage) is claimed, when the journal holds no `path_end` for the request: `journal.PathEnd(story, "", id)` (closeAnswer's call) and a `save_note` `path`: "the request ended before its savers: no path line"; a failed `PathEnd` is the existing note "path end not recorded: ...". The view prints both through `endNotes` (no new print, no new row kind).
- test: (1) `stop` at a dead end on road `led`: one `path_end` with no file for the request, one `save_note` `path`, `status` prints "not saved (path): ..."; (2) a second `stop` is refused (ended) and writes no second `path_end`; (3) `without` at the last stage: the same; (4) a normal `done` writes no such note; (5) an unreadable journal: the note names it.
- red-before: (1) and (3) fail today (no `path_end`, no note).
- measuring run: `n/a -- reached only by a stop; the series does not stop` -- unit tests decide (BOOT: ordinary tests check tool code).
- project differs: `n/a -- package-internal` (the factory's own journal).
- free agent: not worse -- no agent call, one journal line; a stopped request no longer reads `open`.

### Q8 -- A50 K2: a refused path write is reported (test only)
- owns: `factory/tools/free/save_test.go`.
- test: a `collect.Path` refusal (a scratch store where the collect place cannot be written) -> one `save_note` `path` "collect refused the line", no `path_end` for the request, `status` prints "not saved (path): collect refused the line"; the knowledge rows written before it stay written.
- red-before: a mutation on a scratch copy (`pathLine` returns nil on the refusal) fails the test; rolled back by byte copy.
- measuring run: `n/a -- no behaviour change`.
- project differs: `n/a -- package-internal`.
- free agent: unchanged.

### Q9 -- the cost row of `assignments.yaml`
- owns: `forge/mechanisms.json` (row id `factory/data/assignments.yaml`, field `cost` only).
- change: "16 rows, 9132 bytes (85 nonblank lines)" -> the counts measured after Q1, Q3-Q5 merge: rows (`"kind": "` count), `wc -c`, nonblank lines; "one or two rows per launch" kept or corrected as read.
- test: `python -B forge/tools/size_ratchet.py` green; the three numbers equal the builder's `wc -c`, `grep -c '"kind": "'` and `grep -cv '^\s*$'` in the hand-back.
- red-before: today's row (16, 9132, 85) differs from the measured 71 rows, 368 lines, 43375..43499 bytes (C6).
- measuring run: `n/a -- a forge record`.
- project differs: `n/a -- forge record`. free agent: `n/a -- forge record`.

## 3. Readers of each touched file

The Lead's list (`python -B forge/tools/dispatch.py context --all --owns <files>`) was not attached and this role has no shell: `estimate, not verified`; the Lead runs it with the owns above. Designer's Grep over the READER_ROOTS less RECORDS (glob `!{forge/specs/**,forge/archive/**,logs/**,measure/runs/**}`; `forge/worklist.yaml`, `forge/owner-words.yaml` in the hits are records):
- `assignments\.yaml|ReadAssignments` (-i): 28 files. `rows/assignments.go`, `rows/package.go`, `rows/rows.go`, `rows/walk.go` (row shape, slots, "missing free assignment") -- unchanged, rerun; `rows/brief_test.go` -- changes (golden `Want`, Q3-Q5); `rows/assignments_test.go`, `rows/rows_test.go` -- unchanged, rerun; `free/brief.go`, `run.go`, `feed.go`, `onboard.go` -- unchanged (render rows by kind); `free/free.go`, `next.go`, `state.go` -- change in Q1, Q7; `free/brief_test.go` (fragments only), `run_test.go` (changes in Q7), `next_test.go`, `ask_test.go`, `free_test.go`, `state_test.go` (changes in Q1), `prints_test.go` (changes in Q1) -- else unchanged; `cmd/factory/project.go`, `project_test.go`, `verbs_test.go` -- unchanged (`project_test.go` register golden changes in Q6 through craft-pages, not this file); `exit_check/check_test.go`, `collect/collect_test.go` -- unchanged; `factory/START.md` -- unchanged (names the file); `forge/mechanisms.json` -- changes in Q9.
- `amend-rows.txt`: `rows/brief_test.go::TestPartRows` -- reads it; Q1 adds one id; Q7 adds none.
- `golden\.json|testdata/briefs`: 3 files -- `rows/brief_test.go` (changes), `free/brief_test.go` (fragments; unchanged), `free/state_test.go` (the said record; unchanged).
- `craft-pages\.yaml`: 20 files. `pages_check.go`, `selfcheck.go` (command_text shape) -- unchanged; `host_adapter/adapter.go` (writes the command file) -- unchanged code, its golden changes (Q6); `adapter_test.go` (own fixture `commandKeys`) -- unchanged; `rows/free_stages.go`, `rows/pages.go`, `rows/package.go`, `rows/rows_test.go`, `free/record_test.go`, `collect/collect.go`, `collect_test.go` -- unchanged (no command_text read; Grep `command_text`: 5 files, none of these); `forge/universality-names.json`, `forge/tests/test_carry.py`, `START.md` -- unchanged; `measure/free-path/road/*.py` -- the mock, history, unchanged.
- `When the request ends` (-i): 2 files -- `craft-pages.yaml`, `register-claude-code.golden`; both in Q6.
- `questions-to-person` (-i): 11 files. `stages.yaml` (story stages name the page), `craft-pages.yaml` (index), `assignments.yaml` (`part_ask` cites it), pages `test-data`, `bug`, `exploration`, `impact-analysis`, `stand`, `factory/RULES.md` -- all cite by id, unchanged; the page's id, Outcome and headings stay.
- `forge/mechanisms.json`: `forge/tools/size_ratchet.py` (six answers present; numbers not read) -- unchanged. `9132`: 1 hit (the row itself).
- `save_test.go`, `run_test.go`, `state_test.go`, `prints_test.go`, `record_test.go`: read by `go test` only.
- The journal (`path_end` with no file, Q7): already written by `closeAnswer` for the `answer` route, so `journal.go::Ended` and the requests listing already read that shape -- unchanged.
Blind spots (critic.md): transitive -- every caller of `rows.ReadAssignments` renders rows by kind, a new `part_` row is inert until read; built path -- the binary is rebuilt by CI; pinned values -- `watch it: factory free wait` 2 (Q1 removes them), `When the request ends` 2, `9132` 1, `collect refused the line` 1 (save.go; Q8 pins it); short stem -- `risks`, `not_done` are common words: searched as the quoted field lines only; prose out of scope -- `forge/FACTORY.md` and the pdca spec describe the habits, no edit owed (the cards are closed by the Lead's worklist note); stale base -- `base is origin/main: unknown -- no shell; the Lead checks`.

## 4. Measuring run: series S (U3)

BOOT (The yardstick): a behaviour change is accepted only by a run on a measured project against the free agent. Q2-Q6 change behaviour and are measured together; Q1 where the runs take road `launched`.
- Task: U3 (`measure/free-path/U3/card.yaml`, stand `measure/mybooks/stand/stand.sh`, seed and operator answers as the notes of 15.12 fix them; `stand.sh seed` before each run).
- Arms (Fork F5, runs on F5(a)): after -- 3 runs at the merge of Q2-Q6; before -- 3 runs at the commit before Q2; free -- 2 runs `arm.py prepare --arm free`; one container, mirrored order (notes: "time and money compare only between arms of this experiment"). Model: the harness model, named in the result (RULES: the factory binds no model).
- Compared, per arm: (0) all three seeded defects in at least 2 of 3 (after not worse than before; plan rev. 7: 2 of 3 to 3 of 3); cost and time per run, after against before, and after under 5 times the free arm (BOOT ceiling); code friction turns (RULES Measurement). Reads per run (the Lead reads the record, judgment): (a) the final answer keeps shown, expected or suspected, and planned-not-done apart, and ends with what is left open and a next step (Q5); (b) each `plan.json` risk is met by an action or a check (Q3); (c) each `work.json` `not_done` row says what was tried and what would let it go on (Q4); (d) the front agent's end answer names each `not saved` / `knowledge not written` / `debt` line and where the record is (Q6); (e) questions asked whose answer a handed knowledge row already held: count (Q2; U3 has four knowledge rows); (f) withdrawal of dependents and sign-off: `not exercised` unless a run corrects a claim or the request asks a sign-off -- reported as `not exercised`, never as passed.
- Accept: (0) holds and cost is within the before arm's range plus the text added (stated, not a pass mark); (a)-(d) hold in at least 2 of 3 after runs and in fewer before (else the text changed nothing: said); (e) after not above before. A failure on (0) reverts the series' texts whole; a failure on one read sends that node back.

## Forks (questions with a recommendation; the draft runs on each recommendation)

- F1 (A48 K3) Who is the authorized reviewer: (a) a person the request or the project's practice names; the factory's checkers give independence of looking, never sign-off; the last stage leaves a requested sign-off open with its evidence (Q5) -- recommended: no key, no code, matches example 6 of the pdca spec; (b) as (a), and the checkers count as independent review where code starts them (led: subagents; solo: not independent, already printed by `part_done_*`) -- cost: a claim the series does not measure; (c) a knowledge key `reviewer` (`source_must_be: person`) read by `free_final` -- cost: a key row with default, onboarding topic, reader and readers walk in one commit (RULES Every config key has a default).
- F2 (A50 K1) An ending before the savers: (a) the ending writes the journal's `path_end` with no file and a `save_note` "no path line" (Q7) -- recommended: no new kind, one writer, the journal stops reading the request `open`; (b) as (a) plus a partial path line from the plan's actions when T1 passed (the card's "including partial work") -- cost: the savers' `pathLine` called from `resume` outside the runner, racing a runner still in flight on `stop`; (c) nothing -- cost: a state with no way out in the requests listing (RULES Identity and evidence).
- F3 (A49 K1) The next action: (a) a sentence of the answer (Q5's last sentence) -- recommended: no field, the person reads it; (b) a `save.json` field `next` printed by `view` -- cost: a field, its reader, a print, a test, and T4 unchanged so it may be empty.
- F4 (RULES start load) Text added by Q3-Q5: (a) each node removes at least as many bytes from the same brief -- cost: the builder hunts removals in briefs pinned by golden cases, each a behaviour change in the same series; (b) plan rev. 7 C6 (W-604LOQ) covers them: bytes per brief reported in each hand-back (about +170, +150, +620, `estimate, not verified`), added tersely, `stage_start_load` still unset -- recommended. The owner's text decides; the Lead asks.
- F5 Control arm of S: (a) before arm of 3 and free arm of 2 in the same container -- recommended (notes: cross-container cost is not comparable); (b) reuse r44-r47 and the free arm's old numbers -- cheaper, cost and time not comparable, only (0) and the reads stand.

## Small choices closed by the designer

- One row `part_runner_watch` for the three sites of the watch door (fix the class); the text is today's literal, so nothing a person reads changes at `start`.
- Q2 edits the page, never `part_ask`: one home, and the story's asking stages get it too.
- Q5 cites `report` by its record path (`%(task)s/pages/report.md`), the slot the brief already has.
- Q7 reuses `closeAnswer`'s call and `endNotes`; the note's `what` is `path`.
- Q8 forces the refusal through the store, never by editing `collect.go`.
- Q9 runs last, so its numbers count Q1 and Q3-Q5.

## Reading trail

Whole: the digest; the cards; the pdca spec; plan rev. 7; `factory/tools/free/next.go`; `rows/brief_test.go`; `prints_test.go`; RULES sections Text shown to a person to Changing the factory. In part: `assignments.yaml` rows `free_plan`..`gate_return`, `part_*`, `free`; `craft-pages.yaml` common and actions; `brief.go` (knowledge, knowledgePrefix, copyState); `free.go` (start, sayFront, freeRow, resume, answerAt, endRow); `state.go` (continueDoor..view, endNotes, leftNotes); `save.go` (whole to `doubt`); `record.go::craftFiles`; `questions-to-person.md` (Outcome, Whether to ask); `mechanisms.json` row 18; BOOT (yardstick); notes U3 header.
Grep (factory unless said): `"kind": "|"stage": ` assignments (71 kinds); `golden|stages\.py|func Test` brief_test.go; `^func ` brief.go, state.go, save.go; `"free"|HostUnproven|...` free/; `F13[^0-9]` specs; `^func Test|collect refused|...` save_test.go (control `unknown gap`); `without|r\.save\(\)|pathLine` free/*.go; `actions|risks` gates.go; craft `knowledge|already|...` questions-to-person; `hypothes|risk`, `retract|rests on|...` craft; `proven|planned|...` report.md; `"id": "(report|questions-to-person)"`; `command_text`, `CommandText` tools; `When the request ends`; `craft`, `factory/data`, `assignments` in budgets.json (control `gate_rules` hit); `cost|mechanisms` size_ratchet.py; reader greps of section 3; `9132`; `"free_(plan|execute|final)"` golden.json (21); `watch it: factory free wait`; `U3` notes; `yardstick|free agent` BOOT; bytes by `\A(?s-u:.){N}` (C6).
Not read: `forge/FACTORY.md` (no edit proposed); W-656LOQ text (non-goal by the brief); git history (no shell).

similar: the answer route's `closeAnswer` is the twin of Q7's ending; the watch door is a twin of `part_led_continue`; Q2's habit sits beside the onboarding brief's "A topic the rows above already hold is done".

friction: the digest's A50 K1 and A47 K1 node places did not survive tracing (C2, C3); no readers list from `dispatch.py` came with the brief, so section 3 is Grep only.
