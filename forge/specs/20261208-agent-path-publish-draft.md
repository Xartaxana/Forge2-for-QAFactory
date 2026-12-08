# PN-2: her request opens an outward write mid-story, the agent-led path by discipline, case ids written into tests at delivery (draft r1, t-9783JGZ)

designer: forge/specs/20261208-agent-path-publish-draft.md (this draft, r1; full rewrite: section 1 and most cards touched)
source: node PN-2 (L-168JGZ); owner's words W-400JGZ, W-403JGZ, W-405JGZ, W-408JGZ (forge/owner-words.yaml, by id); review t-9791JGZ (forge/specs/reviews/20261208-agent-path-publish-review.md); critic t-9773JGZ F6; architecture gap 14 and the Lead's ruling on it (forge/specs/reports/20261208-factory-architecture.md, section 11 item 14); the Lead's rulings Q1-Q3 and on the agent-led critic step (dispatch of this round).
node owns (for the applier): the frame `forge/specs/20261125-forge2-light-factory-spec.md` and its parts `-part3`, `-part3b`, `-part4-2`; passages per file in section 8.
manifest-skip: readers list from the Lead -- none attached; the designer's own Grep stands in (section 5).
manifest-skip: DoD run `python -B forge/tools/refs.py check` -- no shell in this role; `estimate, not verified`, the Lead runs it (section 8).
non-goals (brief): HP-1's profile, C4-13, the C4-5 host-profile and W-408JGZ registration sentences, A11, A19; SF-1's stop texts and C4-3 K23.

## Revision r1
- F1 -> the id rule rewritten: lines paired by a line diff, only matches the old line lacks removed (one adjacent space or tab each), bytes compared with no normalisation, an inserted line is one match alone, ids are whole receipt tokens -> PN2u, PN2w, PN2x, 1.5, S7
- F2 -> no second snap: `case_ids.check` reads the new `world.py touched` against the delivery launch's own C4-1 snapshot, which gains refs and `--copies`; every touched path in `repositories` is judged -> PN2dd-PN2ff, PN2s, PN2u, PN2bb, PN2ll, S5, S9
- F3 -> no snapshot -> exit 2, A28 `tool_error`, whose relaunch snapshots first; a story with no `tests` rows is snapshotted (every root); the snapshot is kept unless a `tests` row is newer -> PN2s, PN2u, PN2w
- F4 -> C4-3 key K24, its Old SF15's New (dependency: applied after SF15) -> PN2l, 1.2, section 8
- F5 -> A12 no-launch-env clause, K5, test row (Lead's ruling Q3) -> PN2gg, PN2hh, PN2ii
- F6 -> K2's no-env door made usable for tool writes, with its K example and test row -> PN2cc, PN2e
- F7 -> the "waits for the end" sentence only before the end; the agent-led publication clause stated once (PN2q), cited elsewhere -> PN2b, PN2i, PN2o, PN2p, PN2q, PN2l
- F8 -> value `delivery` dropped, absent is the default -> PN2i, PN2o
- F9 -> D5 for HP-1's registration question (W-408JGZ); Q2's read recorded -> sections 3, 6
- F10 -> D3 dropped (OB-1 r2 follows W-403JGZ) -> section 3
- F11 -> append list corrected -> section 8
- F12 -> "or her earlier `opens: story` row" in door 2 and frame 2a `at_stop` -> PN2c, PN2jj
- F13 -> the hook's id-only row dropped -> builder test lines
- Lead's ruling, agent-led critic -> one sentence in the brief, its K row, the free-agent clause -> PN2q, PN2r, PN2kk, 1.1
- found in this round: project-place items the delivery launch writes would fail the widened check -> they pass by their `delivery` row -> PN2u, PN2w

## 0. Contradictions and gaps noticed in the brief
1. W-400JGZ vs C4-5 and frame 2e (publication only in the delivery launch): the default stands; `opens: story` carries her request (PN2i, PN2o).
2. W-403JGZ "only the hooks ... are missing" vs F6's agent-led session with hooks: "hooks only where the project registered them" (PN2q).
3. The missing `FACTORY_*` env meaning: defined for publication, K2 and A12 (PN2b, PN2cc, PN2gg); A18 stays a reminder.
4. Gap 14 had no baseline, form or checker: C4-1's snapshot (C3-4), key `case_id_form` (recon t-9209), `case_ids.py`.
5. A12 had no `delivery` row: PN2bb (in reach). 6. PN1e contradicted W-400JGZ: PN2f.
7. "Route `none` publishing under her word": the K row is the session with hooks and no env; with no profile the brief holds (C4-1 K6).

## 1. Frame

### 1.1 What changes, each check's owner and class
- Publication outside the delivery launch under a live `opens: story` row (PN2b): data (hook); safety (P13).
- No-env story read, the literal `FACTORY_STORY=<id>` on the command line, for publication and K2 (PN2b, PN2cc); A12 reads no scope row there (PN2gg): data; shape.
- `opens: story` in `permits` (PN2i), read from her words by the asker (AR-29), counted only from her `allow`: judgment (the asker), accepted by intent (the person); judgment (P27).
- `record.permitted(..., opens=)` (PN2m, PN2n): data; xref. `world.py touched`, snapshot refs and copies (PN2dd, PN2ee): data; shape.
- `case_ids.check` (PN2u), read by the hook before each delivery-launch publication (PN2a): data; xref at a safety point.
- `case_id_form` (PN2aa), found (`found:<how>`) or her word: intent; presence.
- Agent-led brief, notice, critic sentence (PN2q, PN2r): data prints them; following them, and saying whether the critic was independent, is the agent's (W-403JGZ): judgment; presence.

### 1.2 Invariants touched, each with its change check (DoD)
- RULES Refusals and doors bullet 1, P15 (a usable door, opened by a test). Check: K rows open each door: door 2's `ask.py ask` -> `allow` -> the push passes; no env -> the token added -> passes; no story -> `start --route none`, the ask, the push; K2 -> the write by a command naming the story; the case-id door -> `case_ids.py restore`, the id edit alone, the MR passes; no snapshot -> `tool_error`, the relaunch snapshots (PN2d, PN2e, PN2cc, PN2w).
- RULES Refusals and doors bullet 5, Universality bullet 1 (her word accepted and recorded; P13). Check: in a `tests` launch and a no-env session her request becomes a row, the write is journaled with its id; without a row it stays refused (C4-5 K6). Grep the PN2b New: every allow names `record.permitted`.
- Frame 2a `at_stop`, architecture 2.8 (one write at the end by default). Check: a row without `opens` opens nothing outside the delivery launch (K6); `go_on_without` on an `opens: story` entry marks nothing `not_sent` (C4-3 K24).
- P8, N9 (comparison: no outward trace or permission). Check: no `opens: story` question in comparison (K24); a push in comparison refused, nothing asked (K6).
- D-45HOU (the hook reads no destination). Check: the token names a story, never a target; Grep PN2b's New for `target`: none.
- P31 one road. One hook rule for every launch kind and the session; no route id branched on; one snapshot writer (`world.py`), one touched set (`diff` and `case_ids` share it). Check: Grep the PN2b, PN2c, PN2u News for `route`: only PN2c's door `start --route none`; PN2u names no snapshot writer but `world.py`.
- RULES Universality bullets 2-4 (variety in data, a default, an interview topic). `case_id_form` default none, `absent_means`, topic OB-1 `results` (D2). Check: PN2aa; key absent -> no id written, any touched path fails (C4-8 K6).
- RULES Identity and evidence bullet 2 (an id resolved through its producer). Check: every captured id is a whole token of a `confirmed` row's `receipt` (C4-8 K6).
- RULES One action, one way bullet 3 (one writer). Snapshot: `world.py` called by `run_stage.py`; `permissions`: `ask.py`. Check: PN2s, PN2u name no other writer.

### 1.3 Variety walk (frame section 1, axes)
- axes 1, 2, 4, 5, 11-13: none -- no language (the form is a key), surface, readiness, source route, group, craft or onboarding state read; D2 puts the key's topic in OB-1.
- axis 3: the project's test-file form, in `case_id_form`; a form that is also code syntax is judged byte-exact, a planted match with a real id a named residual (1.5); unknown -> no key, nothing written.
- axis 6: a mid-story destination is judged by X5 at the next exit (C3-3); a receipt with no id -> no id line, named.
- axis 7: "run them there" on CI enters by `run_tests.py record --evidence` (C4-4), unchanged.
- axis 8: no profile -> no hook, the brief by discipline (PN2q, PN2t); a profile and no env -> the token (PN2b); no separate agent possible -> a critic pass named not independent.
- axis 9: G6.P unchanged (D-38); her request is a question. axis 10: texts in `chat_language` through `ask.py`.
- VCS: a root with no VCS is compared over the copied paths `write` reaches (PN2dd, PN2ee).
- narrows: the delivery launch's publications now also need `case_ids.check` to pass; a launch that touches nothing or only delivered project-place items passes as today. widens: a publication outside the delivery launch under an `opens: story` row (1.5).

### 1.4 Factory node answers
- project differs: (1) tests run in CI on a push: before the end only by her request (`opens: story`), else she starts it and it enters by `record` (C4-4); (2) case-id form: `case_id_form`, found or her word, absent -> none written; (3) no case manager: no ids, the check passes only if nothing but delivered items was touched; (4) the shell: the token is literal in any form; (5) publication commands: `publish_commands`, unchanged; (6) no VCS: compared over copies; (7) a harness unable to start a separate agent: the agent judges its harness (AR-2) and names the critic not independent; (8) `opens` values, snapshot files, `case_ids.py` output: n/a -- package-internal.
- free agent: no. It pushes when she asks; the factory does too, her request recorded. It writes case ids after creating cases; the factory does too, and code proves nothing else changed, so the critic's reading stands. On the agent-led path it reviews its own work; the factory asks for a separate critic or a named non-independent pass.

### 1.5 Error direction and adversarial inputs
- Error direction: toward refusing -- no row, an ambiguous token, a missing snapshot, `unknown`, an unpaired line or an id in no receipt each refuse with a door. A forged `FACTORY_KIND` or `FACTORY_STORY` stays PN-1's residual.
- Adversarial inputs:
  - a performer asking `opens: story` unasked: she decides, the critic reads `permits` (AR-29);
  - a `tests` line with `FACTORY_STORY=S-other`: the env's story is read, never the line's;
  - `echo FACTORY_STORY=S-9; git push` in a session: S-9's row opens it; within her granted story the hook errs green, X5 at S-9's next exit the net, on the agent-led path only if the agent runs it (residual named);
  - two different tokens: refused; an unrecorded push: X5 misses it, PN-1's residual, the journal line names it;
  - `assert a[0] == 1` -> `assert a[1] == 1` with form `[{id}]`: `[1]` removed leaves `assert a == 1` -> fails, and `1` is no whole receipt token;
  - an indentation or whitespace change: bytes differ -> fails;
  - `conftest.py` edited or `tests/helpers/skip.py` added: touched, unpaired -> fails;
  - a change committed on another branch, the tree restored: that ref is read -> fails;
  - a fake `delivery` row naming a helper file: passes only under that row's project place, with its sha256 (residual: a file planted inside the cases folder, named);
  - `x = a` -> `x = a[4711]` with a real receipt id: passes -- residual named: a form match where the language reads code; the form is the project's id form and the id a confirmed case's;
  - commits whose net change is id-only: pass; the history holds the reverted change (residual, inert in the tree);
  - the snapshot rewritten under `work_root` by the performer: X3's residual (C3-4), named;
  - on the agent-led path no snapshot and no check: its test edits are the agent's discipline (W-403JGZ), as every gate there.

## 2. Passages (walk-draft form; each Old measured once in its target, section 9)

**PN2a** part3b, C4-5 Delivers. Old: «while `record.permitted` (C3-1) returns a live `publish` row of the story: allowed,» New: «while `record.permitted` (C3-1) returns a live `publish` row of the story and `case_ids.check` (C4-8) passes: allowed,»

**PN2b** part3b, C4-5 Delivers. Old: «(D-45HOU). The refusal's door follows `FACTORY_KIND` alone,» New: «(D-45HOU). HER REQUEST BEFORE THE END (W-400JGZ): outside the delivery launch the same command is allowed while `record.permitted(story, "publish", opens="story")` (C3-1) returns a live row, which only her `allow` on an `outward_permission` question with `opens: story` writes (C4-3, C4-1), journaled and judged the same way: the hook reads no destination, and X5 at the next stage exit judges each `delivery` row the write leaves (C3-3). The story the hook reads, here and for K2, is the launch env's `FACTORY_STORY`; with no launch env (the session: the person's own channel and the agent-led path, C4-1) it is the story the literal token `FACTORY_STORY=<id>` on the command line names; no token, or two different ones -> refused with the door below. The refusal's door follows `FACTORY_KIND` alone,»

**PN2c** part3b, C4-5 Delivers (door 2). Old: «anywhere else (every other launch kind at every stage, A1, and no launch env), door "publication goes out only in the delivery launch after G6.P, under a live `publish` row of the story asked in that stop's message (C4-1 `at_stop`, C4-3); none runs in `mode: comparison|night` or on the agent-led path, where the item stays local; meanwhile the work goes on:» New: «inside the delivery launch with `case_ids.check` failing, the door it names (C4-8); anywhere else (every other launch kind at every stage, A1, and no launch env), door "publication goes out in the delivery launch after G6.P, under a live `publish` row of the story asked in that stop's message or her earlier `opens: story` row (C4-1 `at_stop`, C4-3); before that only when the person herself asked for this write (push the tests there as written, run them there): confirm it by one question quoting her words (`ask.py ask --story <id> --form critical`, cause `outward_permission`, `permits` `action: publish`, `target`, `opens: story`, C4-3), whose `allow` opens it in this story's launches; outside a launch, name the story on the line (`FACTORY_STORY=<id>`), and for work in no story start one (`run_stage.py start --route none`, C4-1); none runs in `mode: comparison|night`, where the item stays local; meanwhile the work goes on:»

**PN2d** part3b, C4-5 keys K6. Old: «an X5 debt on the `gitlab-mr` `delivery` row, named in the report (D-45HOU).» New: «an X5 debt on the `gitlab-mr` `delivery` row, named in the report (D-45HOU). HER REQUEST (W-400JGZ): in a `tests` launch, her "push the autotests to qa/s1 as you write them" confirmed by one `outward_permission` question (`publish`, `gitlab-push`, `opens: story`) the session answers `allow` -> `git push origin qa/s1` allowed, journaled with that row id, its `delivery` row met by X5 at the `tests` exit; that row revoked, her `go_on_without`, or a live row without `opens` -> refused, door 2; with no launch env (route `none`, hooks registered): `git push origin qa/s9` -> refused, door 2; `FACTORY_STORY=S-9 git push origin qa/s9` under S-9's live `opens: story` row -> allowed, journaled to S-9; no story yet -> the door's `run_stage.py start --route none` and `ask.py ask` allowed, then the push passes; two different tokens -> refused; comparison -> refused, nothing asked. CASE IDS (C4-8 K6): in the delivery launch an assertion changed beside an id -> the MR create refused with the restore door; restored and the id edit alone -> allowed.»

**PN2e** part3b, C4-5 test. Old: «a `record` whose label quotes a push are refused | RULES Refusals and doors, P15, K6.» New: «a `record` whose label quotes a push are refused | RULES Refusals and doors, P15, K6; her request in a `tests` launch and with no launch env, K2's no-env door and the case-id door, each refused then opened as K6 and K2 give them | W-400JGZ, gap 14, P15.»

**PN2f** part3b, C4-5 project differs. Old: «never a second publication road (C4-1 `at_stop`);» New: «before the end only by her own request for that push or run (a `publish` row `opens: story`, C4-3, W-400JGZ), never on the performer's own initiative;»

**PN2g** part3b, C4-5 free agent. Old: «(a publication also outside the one delivery launch after G6.P, where her row is asked and read, C4-1 `at_stop`)» New: «(a publication also outside the one delivery launch after G6.P, unless her own request opened it earlier, W-400JGZ)»

**PN2h** part3b, C4-5 deps. Old: «- deps: C1-5 (secret table), C4-11 (its one parser),» New: «- deps: C1-5 (secret table), C4-11 (its one parser), C4-8 (`case_ids.check`),»

**PN2i** part3b, C4-3 Delivers, PERMISSIONS. Old: «a `publish` target is the `delivery` row's `target`, C3-7);» New: «a `publish` target is the `delivery` row's `target`, C3-7; on a `publish` entry, optional `opens: story` (absent by default: the one delivery launch after G6.P, C4-1 `at_stop`) when her own words ask for that write before the end (W-400JGZ), quoted in the question, or where no delivery launch runs (the agent-led path, C4-1); asked before the end, the question says in plain words that the write goes out now, from this story's launches and its session, until she revokes it, where by default it waits for the end);»

**PN2j** part3b, C4-3 Delivers. Old: «on a `publish` entry each item of that target `not_sent` with `why` her answer id, C3-1)» New: «on a `publish` entry each item of that target `not_sent` with `why` her answer id, C3-1; on an `opens: story` entry before the end nothing is marked: the items wait for the end, asked again at G6.P)»

**PN2k** part3b, C4-3 Delivers. Old: «write one `permissions` row: `action`, `paths` or `target` from `permits`,» New: «write one `permissions` row: `action`, `paths` or `target`, and `opens`, from `permits`,»

**PN2l** part3b, C4-3 keys (dependency: applied after SF-1 SF15; its Old is SF15's New tail, 0 in part3b now). Old: «"allow it" inside a sentence on `outward_permission` -> no `permissions` row.» New: «"allow it" inside a sentence on `outward_permission` -> no `permissions` row. K24 a `tests` performer's entry (`outward_permission`, `publish`, `gitlab-push`, `opens: story`) quoting her "push the autotests to qa/s1 as you write them" -> its text says the push goes out now, from this story's launches and its session, until she revokes it, where by default it waits for the end; `allow` from the session -> one `permissions` row with `opens: story`; `go_on_without` -> no row, no item `not_sent`, and the G6.P batch asks for `gitlab-push` again; the same answer under a launch env refused (K7); an `opens: story` entry at the agent-led path's report stop -> no "waits for the end" sentence; comparison -> not offered.»

**PN2m** part3, C3-1 Delivers. Old: «permitted(story, action, path=None, target=None, at=None)`» New: «permitted(story, action, path=None, target=None, at=None, opens=None)`»

**PN2n** part3, C3-1 Delivers. Old: «any target (the hook's call in the delivery launch, C4-5); else `none`;» New: «any target (the hook's call in the delivery launch, C4-5); `opens="story"` narrows to rows written with `opens: story` (the hook's call outside the delivery launch, C4-5, W-400JGZ); else `none`;»

**PN2o** frame, 2a permission row. Old: «`story`, `question` (the answer it came from), `words` (verbatim), `speaker`; the scope is the performer's judgment» New: «`opens` (`publish` only: absent by default, the one delivery launch after G6.P; `story` opens the write in the story's launches and its session, C4-3, C4-5, W-400JGZ), `story`, `question` (the answer it came from), `words` (verbatim), `speaker`; the scope is the performer's judgment»

**PN2p** frame, 2e (PN1g as applied). Old: «a publication is opened by its `publish` row only inside the one delivery launch after G6.P (C4-5; 2a `at_stop`).» New: «a publication is opened by its `publish` row inside the one delivery launch after G6.P (C4-5; 2a `at_stop`), and outside it only by a row with `opens: story` (C4-3), a command outside a launch naming its story by `FACTORY_STORY=<id>` on its line (C4-5).»

**PN2q** part3b, C4-1 Delivers (agent-led path, W-403JGZ). Old: «the applicable caps and the write scope; nothing is launched through `host_adapter`, no stage is entered or exited.» New: «the applicable caps and the write scope, the route `story`'s stages (per stage from `stages.yaml`: outcome, craft page, exit rules and the tools that check them, critic page, stop) and one plain line: "No standard launch here, and hooks only where the project registered them: follow these stages, their pages and exit checks yourself; the critic step is never your own pass: where your harness can start a separate agent, start the critic as one, with a fresh context and the stage's critic page; where it cannot, make a separate pass by that page and say plainly in the report that the critic was not independent; put each stop to the person through `ask.py`, at the report stop each outward destination with `opens: story`, since no delivery launch runs here (C4-3); name the story on any outward command (`FACTORY_STORY=<id>`); the tools you call still check what they check; this is less reliable than the standard launch" (W-403JGZ; the Lead's ruling on the critic step); the person is told the same once, in plain words, by one `notice` (`ask.py ask --form notice`) written at the story's first start; nothing is launched through `host_adapter`, and `run_stage.py` enters or exits no stage (the record holds no stage state on this route).»

**PN2r** part3b, C4-1 keys K6. Old: «K6 `start --route none`, no host profile: one `decisions` row `agent_path`, nothing launched, the brief printed,» New: «K6 `start --route none`, no host profile: one `decisions` row `agent_path`, nothing launched, the brief printed with the route `story`'s stages and the plain line (W-403JGZ), its critic sentence naming both roads (a separate agent with a fresh context and the critic page; else a separate pass the report names not independent), one `notice` telling it to the person, a second `start` of the same story writing no second `notice`,»

**PN2s** part3b, C4-1 `at_stop`. Old: «first the delivery launch: one launch of the `report` performer» New: «first the delivery launch (its launch's snapshot step is `world.py snapshot --story <id> --stage report --group delivery --copies`, C3-4, taken before its first launch and kept for its relaunches unless missing or older than a live `tests` row, then retaken; a failing snapshot launches nothing, A28 `tool_error`): one launch of the `report` performer»

**PN2t** frame, section 1 axis 8. Old: «ask once and keep an agent-led path with the available craft and tools.» New: «ask once and keep an agent-led path with the available craft and tools, the agent following the route's stages, craft pages and critic step by its own discipline, less reliable, said once (C4-1, W-403JGZ).»

**PN2u** part3b, C4-8 Delivers (gap 14). Old: «a changed local file re-delivered is a `revise` with the new sha256.» New: «a changed local file re-delivered is a `revise` with the new sha256. A publication her request opened before the end (C4-5, W-400JGZ) leaves its `delivery` row the same way, written by the performer of the launch that made it. CASE IDS IN TESTS (architecture gap 14, the Lead's ruling): with key `case_id_form` set (C3-6; one `{id}` in the project's literal form), in the delivery launch the cases go out first; then the delivering performer writes each `confirmed` case's id, as its receipt holds it, into the tests linked to that case's checks, in that form (where in the file is its judgment), commits and publishes them. `case_ids.py check --story <id>` (the pure function `case_ids.check`, read by the hook before each publication in that launch, C4-5) reads `world.py touched` against the delivery launch's snapshot (C3-4, C4-1 `at_stop`), so every path the launch may write is judged: a path a live `delivery` row of the story names, under that row's project place with its sha256 (C3-7), passes; any other path `created` or `deleted` fails; a `changed` path is compared, at each place its new bytes live (`at`), with its snapshot bytes (the snapshot's VCS head, or its copy; none kept -> fails) by a line diff: equal lines pass; a replace block pairs line by line only when both sides are equally long, and any other replace or a deletion fails; a paired line passes when removing from it the matches of the form its old line does not hold (counted with repeats), each with at most one adjacent space or tab, leaves its old line byte for byte; an inserted line passes when it is leading whitespace and one match, nothing else; each id such a match captures (`{id}`: letters, digits, `.`, `_`, `-`) must be a whole token (bounded by characters outside that class) of the `receipt` of a live `confirmed` `delivery` row of the story. Exit 0 prints `ids only: <n> lines in <m> files`; exit 1 names each failing path, line or ref with its door: a changed or deleted file -> "`case_ids.py restore --story <id> --path <p>` writes its snapshot bytes back; then make the id edits alone"; a created file -> "record its `delivery` row if it is a delivered item, else remove it"; a ref holding the change -> "move it back to the commit the snapshot names, or delete it"; `unknown` (no snapshot, no VCS and no copies) -> exit 2, A28 `tool_error`, whose `relaunch` takes the snapshot first. The `tests` rows are not revised, so their results and the critic's G4 reading stand (C4-4); a case `unknown` or `refused` gives no id, named in the report; with no `case_id_form` no id is written, and any other touched path fails.»

**PN2v** part3b, C4-8 owns. Old: «- owns: none -- a contract card; data and tests in C3-1» New: «- owns: C:/QAFactory/forge2-repo/factory/tools/case_ids.py, C:/QAFactory/forge2-repo/factory/tests/test_case_ids.py; data and tests otherwise in C3-1»

**PN2w** part3b, C4-8 keys. Old: «the report line names it.» New: «the report line names it. K6 form `[{id}]`, a `confirmed` case row whose receipt ends `workitems/4711`: `test('login works'` -> `test('[4711] login works'` -> exit 0, the MR create allowed (C4-5 K6); form `// case {id}`, an inserted line `    // case 4711` -> exit 0; `assert a[0] == 1` -> `assert a[1] == 1`, an indentation change, a removed line, `[4712]` (in no receipt), `[471]` (part of a token) -> exit 1 each; a new `tests/helpers/skip.py` or a changed `conftest.py` -> exit 1; the change committed on a new branch, the tree restored -> exit 1 naming the ref; an assertion changed beside the id -> the publication refused, `case_ids.py restore` and the id edit alone -> allowed; a project-place item its `delivery` row names -> passes; no snapshot -> exit 2, `tool_error`, its relaunch snapshots first; a story with no `tests` rows -> snapshot taken, the cases go out; a relaunch after a cut -> the first snapshot kept, a `tests` row newer than it -> retaken; no `case_id_form` and one changed line -> exit 1. K7 after an id-only edit the `tests` rows stay unrevised and G6.2 counts their results (C4-4 K14 not triggered).»

**PN2x** part3b, C4-8 test. Old: «- test: none -- a contract card; witnesses:» New: «- test: `factory/tests/test_case_ids.py` one table of the K6 rows, strongest first: the refusals (assertion, index, indentation, unpaired line, part token, no receipt, unsnapped file, ref, no snapshot, no form), then the snapshot kept or retaken, then the passing edits | gap 14, K6, K7; witnesses otherwise:»

**PN2y** part3b, C4-8 project differs. Old: «receipt form -> whatever the destination answers, kept as said.» New: «receipt form -> whatever the destination answers, kept as said; case ids in tests -> key `case_id_form` (the form found in the project's tests or strategy, `found:<how>`, or her word; absent -> none written); a push or CI run before the end -> only by her own request (W-400JGZ).»

**PN2z** part3b, C4-8 third question. Old: «- third question: `export_md.py` --» New: «- third question: `case_ids.py` -- a gate on the delivery launch's writes (case-id lines and delivered items alone pass), the code check the Lead's ruling on gap 14 sets in place of a second critic read; stays. `export_md.py` --»

**PN2aa** part3, C3-6 key table (adds one line). Old: «| publish_commands | none | the factory rows alone | never | any | 1 | `outward_write.py` |» New: «| publish_commands | none | the factory rows alone | never | any | 1 | `outward_write.py` |
| case_id_form | none | no case id written into tests (C4-8) | never (found in the project's tests or strategy, else her word; interview topic: OB-1 `results`, D2) | any | 1 | `case_ids.py`, `outward_write.py` through `case_ids.check` (C4-8) |»

**PN2bb** part4-2, A12 Delivers. Old: «`explore` read+write_work+exec+web (A36).» New: «`explore` read+write_work+exec+web (A36); `delivery` (stage `report`, A1) read+write+exec, every path its launch touches in `repositories` judged by `case_ids.check` before each publication (C4-8, C4-5): case-id lines in tests and delivered project-place items pass, nothing else.»

**PN2cc** part3b, C4-5 keys K2. Old: «allowed when `record.permitted` (C3-1) returns a live `permissions` row for that exact path,» New: «allowed when `record.permitted` (C3-1) returns a live `permissions` row for that exact path in the story the hook reads (Delivers: the launch env, else the command line's `FACTORY_STORY=<id>`; none -> refused, door "name the story on the command line (`FACTORY_STORY=<id>`; a write or edit tool has no line, so make that write by a command), or ask the person (`ask.py ask` with `permits`, C4-3)"; with no launch env a Write tool to `../ci/nightly.yml` -> refused with that door, then `FACTORY_STORY=S-9 cp out/nightly.yml ../ci/nightly.yml` under S-9's live row for that path -> allowed, journaled to S-9),»

**PN2dd** part3, C3-4 Delivers. Old: «VCS head, status, sha256 of dirty and untracked files;» New: «VCS head, every local ref's commit, status, sha256 of dirty and untracked files; with `--copies` (the delivery launch, C4-1 `at_stop`, C4-8) also a byte copy of each file `write` reaches (A12) whose bytes the VCS head does not hold (dirty or untracked; in a root with no VCS every such file, with its sha256);»

**PN2ee** part3, C3-4 Delivers. Old: «runs_unreferenced: [run ids]}` for X3.» New: «runs_unreferenced: [run ids]}` for X3. `world.py touched --story --stage [--group]` prints the snapshot-vs-now set alone, the one `diff` uses with no `observe`: `{status: compared|unknown, why, touched: [{path, op, at}]}`, one entry per place the new bytes live (`at`: the working tree, or a ref created or moved since the snapshot); ignored files and `work_root` out, as in `diff`; no snapshot -> `unknown: no snapshot`; a root with no VCS -> compared over the paths `write` reaches when the snapshot has their copies, else `unknown: no VCS`.»

**PN2ff** part3, C3-4 test. Old: «battery on observe JSON (empty, broken, huge path list, non-UTF-8 path) | rule 11.» New: «battery on observe JSON (empty, broken, huge path list, non-UTF-8 path) | rule 11; `touched` {a committed change, a change committed on a new branch with the tree restored, a dirty file against its copy, no VCS with and without copies, no snapshot} | gap 14, C4-8.»

**PN2gg** part4-2, A12 Delivers. Old: «`outward_write` refuses a write outside the launch's scope (`FACTORY_KIND` + stage -> row),» New: «`outward_write` refuses a write outside the launch's scope (`FACTORY_KIND` + stage -> row; with no launch env -- the session: the person's own channel and the agent-led path, C4-1 -- there is no launch and no scope row, and a write is judged by C4-5 K2's roots and `permissions` rows alone),»

**PN2hh** part4-2, A12 keys. Old: «a `sources` write under a tests root refused with its door.» New: «a `sources` write under a tests root refused with its door. K5 no launch env (the session, a route `none` story): a write under a tests root allowed by K2's roots, a write outside every root refused with K2's door, no scope row read; the same tests-root write from a `plan` launch refused by its row.»

**PN2ii** part4-2, A12 test. Old: «scope x {write_work, write};» New: «scope x {write_work, write, no launch env (K5)};»

**PN2jj** frame, 2a `at_stop` row. Old: «under the `publish` rows her G6.P message wrote, C4-3:» New: «under the `publish` rows her G6.P message wrote or her earlier `opens: story` rows, C4-3:»

**PN2kk** part3b, C4-1 free agent. Old: «gives way to the agent path for one `decisions` row.» New: «gives way to the agent path for one `decisions` row; on that path a free agent with the pages does the same, and the factory adds the stage list, a critic that is never the agent's own pass, and one notice.»

**PN2ll** part3b, C4-8 deps. Old: «- deps: C3-1, C3-5, C3-6 (`accept_target`), C3-7; X5.» New: «- deps: C3-1, C3-4 (`world.py touched`), C3-5, C3-6 (`accept_target`, `case_id_form`), C3-7; X5.»

### Builder's test lines (strongest first)
- test: `factory/tests/test_hooks.py` rows: a `tests` launch {`opens: story` row live -> push allowed, journaled; revoked or no `opens` -> door 2, its `ask.py ask` allowed}; no launch env {token + live row -> allowed; no token, two tokens -> refused, the door's commands allowed; K2 Write refused, the command naming the story allowed; A12 K5}; the delivery launch {a line changed beyond the ids -> refused, restored -> allowed} | W-400JGZ, F6, Q3, gap 14.
- test: `test_case_ids.py` (PN2x); `test_world.py` `touched` (PN2ff); `test_ask.py` K24; `test_run_stage.py` K6 (both critic roads, one notice).

## 3. Dependency notes (not passages)
- D1 (OB-1 OB-P5, frame 4 index row C4-8): after OB-P5 lands, the row's cell "none -- contract card (C3-1 `delivery`, C3-5 forms, C3-7)" reads "`f/tools/case_ids.py`, `f/tests/test_case_ids.py`; contract otherwise (C3-1 `delivery`, C3-5 forms, C3-7)". Executor: OB-P5's applier, or the Lead after it.
- D2 (OB-1, topics table row `results`): its `keys` column gains `case_id_form` (it already looks at "case id form"). Executor: OB-1's fix round or applier.
- D4 (OB-1 OB-P11, the C4-1 start line): PN2q edits another span of the same bullet, no overlap.
- D5 (HP-1, its C4-5 W-408JGZ registration sentence and question): once the session writes the registration into a settings file inside a product repository, the hooks refuse in every session there her own publications and writes outside the roots unless a command names a story (C4-5 door 2, K2); the question names that effect in plain words. Executor: HP-1's fix round.
- SF-1 SF15: PN2l applies after it (section 8).

## 4. Siblings walk (brief: C4-5 K6 rows; frame 2e; C4-1 `at_stop`; RULES Refusals and doors; A12 tools rows; C4-8 index row; C3-4 world.py)
- C4-5: PN2a-PN2g, PN2cc. Frame 2e PN2p, 2a PN2o, PN2jj, axis 8 PN2t. C4-1: PN2s, PN2q, PN2r, PN2kk; `no_move` stays true read with PN2q; the G6.P batch unchanged (S3).
- RULES Refusals and doors: unchanged text, now met in `tests` launches and the session (1.2). A12: PN2bb, PN2gg-PN2ii. C4-8 index row: D1. C3-4: PN2dd-PN2ff; A2 reads existing snapshot fields, unchanged. A18: a reminder, unchanged.
- Analogs outside the spec (report only): architecture sections 2.7 and 9 contradict W-403JGZ (t-9776JGZ's text).

## 5. Readers (who else reads the changed files)
The Lead attached no list. Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS` (designer, this round):
- `spec-part3\.md|spec-part3b|light-factory-spec\.md|spec-part4-2|case_ids|case_id_form|world\.py touched|opens: story`, -i, glob `!forge/specs/**`: 5 files -- RECORDS (the session journal, `forge/owner-words.yaml`); `forge/board/plan.json`, `forge/refs.json` in scope; `README.md` outside the roots. Positive control: plan.json among the hits.
- `world\.py`, glob `!forge/specs/**`: 4 files, all RECORDS (journal, snapshot, worklist, owner-words); no live reader. Positive control: worklist.yaml hit.
- Each reader: plan.json unchanged (no card id, title or state changes); refs.json unchanged (token allow lists, never line contents); README.md unchanged; C4-5, C4-3, C3-1, C4-1, C4-8 builders change through this node; C3-4 builder through PN2dd-PN2ff (`diff` output unchanged, `touched` new); A12 builder through PN2bb, PN2gg-PN2ii; C3-3 X3 reads `diff` (unchanged) and X5 reads `permitted` for a target (unchanged: an `opens: story` row is a live row of its target); A2 reads the snapshot's existing lists (unchanged); C3-7 `delivery-targets.yaml` unchanged; OB-1 D1, D2, D4; HP-1 D5; SF-1 PN2l after SF15.
- Blind spots (critic.md, Review form and plan gate): transitive -- `factory/hooks/` does not exist yet; built names -- `FACTORY_STORY=` built by the agent, read by the hook (PN2b, PN2q); pinned values -- `opens: story`, `world.py touched`: 0 hits outside forge/specs (control above); short stems -- `opens` cited only here; prose out of scope -- the architecture text (section 4); stale base -- not measured (no shell).

## 6. Forks
- Q1 (story outside a launch): ruled (a), the token on the line -- drafted.
- Q2 (no env, no story): ruled (a), refused with door 2. Read for F9: C4-5 says `register --print` is "placed by the person"; W-408JGZ has the session write it after asking once, a settings file in a product repository named as such, so the hooks may reach her ordinary sessions there (a read claim; live state: `environment check is outside this role's tools -- a tier with Bash is needed`). Nothing narrows (the door already refused "no launch env"); the effect goes to HP-1 as D5.
- Q3 (A12 with no env): ruled (a) -- PN2gg-PN2ii.
- questions: none.

## 7. Small choices closed (no design weight)
- S1: `opens` is a field of `publish`, not a new action. S2: the token is read anywhere on the line (PN-1 r4); only `FACTORY_STORY` is read from a line.
- S3: an `opens: story` row covers the G6.P ask for its target (C4-3 "unless a live `publish` row covers it") until revoked.
- S4: key `case_id_form` reused (recon t-9209); one `{id}`; its class package-internal.
- S5: the snapshot is the delivery launch's own C4-1 snapshot with `--copies`, never one the performer takes; group `delivery` names its file.
- S6: the check runs with no form too: any touched path but delivered items fails.
- S7: no normalisation; one adjacent space or tab per removed match, so an id inserted with its space passes; lines split at `\n`, the rest compared as bytes (a CRLF change fails); the diff is a longest-common-subsequence line diff (`difflib`, autojunk off).
- S8: ids read from receipts as kept (C4-8): no per-tracker parsing (AR-1).
- S9: every ref created or moved since the snapshot is read, since a push publishes refs, not the working tree.
- S10: `case_ids.py restore` gives the door for dirty files, whose old bytes only the copy holds.

## 8. DoD
- Before applying, each Old occurs exactly once in its target and each New 0 times (Grep `-o`): part3b PN2a-PN2k, PN2q-PN2s, PN2u-PN2z, PN2cc, PN2kk, PN2ll; part3 PN2m, PN2n, PN2aa, PN2dd-PN2ff; frame PN2o, PN2p, PN2t, PN2jj; part4-2 PN2bb, PN2gg-PN2ii. PN2l: its Old 0 times now, once after SF15 is applied; applied after SF15.
- After applying, each New occurs once. Appends keep their Old once, inside the New: PN2d, PN2h, PN2l, PN2o (a prefix), PN2u, PN2w, PN2aa, PN2ee, PN2ff, PN2hh, PN2kk. Every other Old (PN2e included: `K6.` becomes `K6;`) occurs 0 times.
- Only PN2aa adds a newline (part3, one table row); every other touched file keeps its line count.
- `python -B forge/tools/refs.py check` -> `refs: green` -- `estimate, not verified` (no shell; the Lead runs it). The draft cites no file-with-line token and no plan key; card ids cited (A1, A2, A12, A18, A28, C3-1, C3-3, C3-4, C3-6, C3-7, C4-1, C4-3, C4-4, C4-5, C4-8, C4-11) each have a heading.
- Invariant Greps over the News: every allow in PN2b names `record.permitted`; no `target` in PN2b; no `ask.py` in a comparison clause; `route` in the PN2b, PN2c, PN2u News only as PN2c's `start --route none`.
- No Cyrillic in any New.
- Size: `estimate, not verified`, under 40,000 bytes; the Lead checks with `python -B -c "import os;print(os.path.getsize('forge/specs/20261208-agent-path-publish-draft.md'))"`.

## 9. Trail
- Read this round: the r0 draft and review t-9791JGZ whole; part3 C3-4; part3b C4-1 (Delivers, `at_stop`, keys, free agent), C4-3 (Delivers, keys), C4-5, C4-8; part4-2 A12; part8 A28 `tool_error` (Grep); frame 2a `at_stop`, 2e spans (Grep -o); owner-words W-400JGZ, W-403JGZ, W-405JGZ, W-408JGZ (record lines); SF-1 SF15; HP-1 HP-P1..P10, DN4, DN5; `dispatch.py` READER_ROOTS, RECORDS.
- r0's 29 Olds: review t-9791JGZ measured each once at 98804fc (its olds.py); r1 keeps those Olds byte-identical.
- New Olds measured this round (Grep, count 1 each): part3 `VCS head, status, sha256 of dirty and untracked files;`, `runs_unreferenced: \[run ids\]\}` for X3\.`, `battery on observe JSON (...) \| rule 11\.`; part4-2 the A12 scope, K4 and test spans (one line each); part3b `gives way to the agent path for one .decisions. row\.`, the C4-8 deps line; frame `under the .publish. rows her G6\.P message wrote, C4-3:`. A miscalled first try of the C3-4 output span (a leading backtick) gave 0; corrected, 1.
- PN2l: `inside a sentence on .outward_permission.|K23|K24` over part3b: 0 (control: `K22 .run_stage.py. raises` 1).
- Sibling Olds: Grep of the new spans over `forge/specs/20261208-*-draft.md`: hits only in the old applied spec-walk p2a1 draft (the C4-1 spans) and SF-1 SF15 (PN2l's dependency); none in OB-1, OB-2, HP-1, GK-1, RD-1.
