# History taken out of 20261125-forge2-light-factory-spec-part4-3.md (pass 3, R2 (a), D-57HOU, 09.12.2026)

Moved verbatim; never edited again; answers only "why".

## 7. Trail
- Read (r0): frame whole; part 3 whole; part 3b whole; part 2b lines 5-60; part 2 Grep (C1-5, compaction); the plan sections on the story record, its deliverables, caps and late requirements, the V1-V30 list, and the relevant design and owner-decision sections; audit 1-137; mocks plan 1-282; `docs/TESTING.md` 79-94.
- Read (r1): verdict t-1927 whole; the owner-decision and revision sections covering v1.9 and v1.10, 700-719, 772-783, 986-997, 2190-2269 (owner records 20:50 to 21:22); part 3 whole; part 3b whole; part 4b whole; frame 40-199; part 2b 5-20 (C2-1, statement map); `architecture.md` 221-227 (AR-16); measured by Read: context size = input + cache-creation + cache-read tokens at the last turn with usage (`C:/QAFactory/forge-repo/tools/transcripts.py:52, 259-261`), worker caps at `tools/agent_budget.py:46-47`; F9 gate budget 45 (frame line 338, Grep).
- `facts:` used (r1, the Lead's): HEAD 48fc63155; the plan v1.10 revision block; 23 cards, 39985 bytes before r1; exit column the one source (part3:45); closed predicate list (part3:74); no mid-stage block (part3:30); `test_timeout_s` 1800 (part3:191, part3b:53); ORDER (spec:131); `bug_or_not` not asked with no bug drafts (part3b:44); runner forms the test-file form carrier (spec:69).
- Not written: plan 1г p9 (forge workers' cap: B5 of part 4b); plan V9 refactoring thresholds 30 %/50 %; the 24.11 assumption answers 1-2 lose their subject (plan v1.8), nothing carried; retro optional (v1.6) not in this brief.
- Size: over 40000 bytes after r1 (the brief allows it; the Lead splits by cards); `wc -c` by the Lead.


## Fix round r1

- F1: fixed at A3, A6, A7, A8, A16, A21, A23 -- each new row (G3.5 plan, G4.6 tests, G5.4 reds, G6.4 report) and the changed G4.1 states its due stage, when, new predicate, debtor and page; C3-2 exit column and C3-3 predicate list are in section 4; How checked is generated from the due rows (A21).
- F2: fixed at A1 -- the token cap measures the launch's context size (latest call's input + cache tokens, the B5 measure), one measure and one event-name pair for factory and forge.
- F3: fixed at A1, A14 -- the stage wall excludes the intervals of `run_tests.py` children, each bounded by its own timeout.
- F4: fixed at A1 -- `story_wall_s` excludes the time the factory waits for the person (`stop_wait`).
- F5: fixed at A2 -- inside a product root only paths matching the root's test-file form (`runner-forms.yaml` `test_files`) are writable, inline tests go to a separate file or a question, and the test-plan section "Where tests go" is written to knowledge on approval with the answer id as source.
- F6: fixed at A3 -- the launcher asks the `new_requirements` question at the finding stage's exit with closed options, G6.4 reads the option at the report exit (decide later or silence -> `unconfirmed`, never counted proven), and `not_requirement` stales the row.
- F7: fixed at A4 -- the mid-stage `record.py` refusal K1 is withdrawn; an unanswered ground is a G3.1 debt at exit through `answered_ref`.
- F8: fixed at A36 -- the explore launch gets its move after `product`, context, caps, tools, env and exit; the stage-5 road is F90.
- F9: fixed at A12, A5 -- every launch may write under `work_root` (`write_work`); `--rows` also takes stdin.
- F10: fixed at A5 -- `chat_language` is given at `start` (the person's named language, else the first message's, journaled), never the repository language by default.
- F11: fixed at A6 -- every chat text (documents, every `ask.py` form) goes through `--lang` and the performer's rows file, checked by the new row D4.
- F12: fixed at A10 -- person-only keys take only `--source answer:<qid>`, checked as a tool-written person answer about that key; the refusal names its door; `context.py` lists those keys.
- F13: fixed at A8 -- hunk ids come from content (path + changed lines), and a file id names all hunks of a file.
- F14: fixed at A9 -- each `run_tests.py` run measures the build identity itself, `unmeasured` when it cannot, never copied from a probe.
- F15: fixed at A12, A1 -- tools live per launch kind x stage in `launches.yaml` beside the caps, with `write` for the G4 critic.
- F16: fixed at A16, A9 -- test-diff compares with the red run's snapshot, is scoped to the red's own test files and reds-stage launches, `to_approved` names any live expectation, and other launches' changes are theirs.
- F17: fixed at A5, A4 -- the understanding gets "Agent's assumptions" (line + reason, approve all or strike), an approved one grounds `person_word` with the approve id, and a proposed test is a question with its reason before any autotest.
- F18: fixed at A19 -- the Python question is named the one AR-16 exception, and the words go into the first record through `start --preflight-words`.
- F19: fixed at A22 -- a shared run counts only a failure on a probe's own check (else every probe reruns alone), inversion is marked and reported apart, and the C4-2 edge says "test or mock file".
- F20: fixed at A23, A16 -- the G5.4 order is kept by `later_row`'s comparison inside `test_changes_entered`, and `later_row` stays in the list.
- Lead edit after r1 (25.11 ~21:47): F90 (a) decided, A36 gains the stage-5 line.


## Fix round r2

By the Architect, 25.11.2026 (rule 6: a second `blocker` on designer work goes one tier up); verdict `docs/tasks/specs/reviews/t-1932-forge2-part4-rereview.md`. Every changed spot carries the mark `r2 N<k>`.
- F17 (3): fixed by N1 and N2 -- both roads of a proposed test keep the person's yes.
- N1: fixed at A3 -- `late_confirmed` counts the REQ's own accepting `source` answer; the launcher does not ask about such a REQ.
- N2: fixed at A4 -- expectations resting on the plan's own approval are `none` until the stop and are revised to `person_word` by one move of `run_stage.py` at `approved`.
- N3: fixed at A36 -- the explore launch has its own launch row and its own exit over its own rows; no stage state changes; debts end as `stopped: debts`, the route goes on.
- N4: fixed at A10 -- the `sets_keys` road is written only by the approval move from the approved rows; a launch's call is refused.
- N5: fixed at A21 -- X1-X6 are generated into every page's How checked.
- N6: fixed at A3 -- a report rebuilt after an answer goes back to the stop with the changes block.
- N7: the story and launch caps exclude managed test intervals (A1); measured full elapsed work still counts tests (A30).
- N8: fixed at A22 -- no failure location -> the shared-run probe is invalid and rerun alone.
- N9: fixed at A6 -- a code-built form with no template goes out in English, journaled and reported.


## Fix round r3

By the Architect, 25.11.2026; verdict `docs/tasks/specs/reviews/t-1934-forge2-part4-r2-review.md` (F17 and N1-N9 closed; M1-M9 inside the r2 text). Every changed spot carries the mark `r3 M<k>`.
- M1: fixed at A3, A4 -- the accepting answer confirms a REQ only through the finding it was about (`from`), one REQ per answer and finding; else unconfirmed and asked.
- M2: fixed at A4 -- the approval move upgrades only what the plan stop showed; a plan-stage assumption stays `none`.
- M3: fixed at A36 -- the explore exit runs X1-X6 scoped by `group: explore` and by explore's own changes; later exits skip those rows; X3/X5 left open go to the conductor.
- M4: fixed at A36, section 4 -- C3-3 (CLI, output field), frame 2b (`kind: stage|launch`) and 2c named.
- M5: fixed at A3 -- the rebuilt report takes the usual order (fix launch for changed rows, critic re-check, after_critic rules, stop); no exception to frame 2c.
- M6: fixed at A10 -- the CLI refuses the `sets_keys` road for every caller; the approval move's path takes no value.
- M7: fixed at A4 -- a critic criterion before the stop, and an `exits` row plus a report line for the residual.
- M8: fixed at A1 -- named edge: the measuring-run cap is looser by the factory's test-run time.
- M9: fixed at A6 -- `new_requirements` is not a form without a rows file.


## Fix round r4

By the Architect, 25.11.2026; verdict `docs/tasks/specs/reviews/t-1935-forge2-part4-r3-review.md` (M2-M9 closed; M1 open; P1-P4). The two areas patched three times are simplified by the critic's own `simpler:` lines, not patched again; every changed spot carries the mark `r4`. No further critic pass on the plan: the cards are reviewed again with their code (COORDINATOR rule 3).
- M1, P1: removed with the tie -- `ask.py` writes the requirement itself, with the text the person saw; a performer-written REQ is always asked (A3, A4).
- P2, P3: removed with the scoping -- the explore exit keeps X1 (since the run's start), X3, X5; explore rows are advisory, printed with a `stale` mark (A36).
- P4: fixed at A3 -- the report-stop rebuild is a named `fix_round` with its test row.

