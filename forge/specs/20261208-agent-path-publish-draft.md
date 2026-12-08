# PN-2: her request opens an outward write mid-story, the agent-led path by discipline, case ids written into tests at delivery (draft r0, t-9783JGZ)

designer: forge/specs/20261208-agent-path-publish-draft.md (this draft, r0)
source: node PN-2 (L-168JGZ); owner's words W-400JGZ, W-403JGZ (read in forge/owner-words.yaml by id); critic t-9773JGZ F6 (forge/specs/reviews/20261208-c45-door-review.md); architecture gap 14 and the Lead's ruling on it (forge/specs/reports/20261208-factory-architecture.md, section 11 item 14).
node owns (for the applier): `forge/specs/20261125-forge2-light-factory-spec-part3b.md` (PN2a-PN2l, PN2q-PN2s, PN2u-PN2z, PN2cc); `forge/specs/20261125-forge2-light-factory-spec-part3.md` (PN2m, PN2n, PN2aa); `forge/specs/20261125-forge2-light-factory-spec.md` (PN2o, PN2p, PN2t); `forge/specs/20261125-forge2-light-factory-spec-part4-2.md` (PN2bb).
manifest-skip: readers list from the Lead -- none attached; the designer's own Grep stands in (section 5).
manifest-skip: DoD run `python -B forge/tools/refs.py check` -- no shell in this role; `estimate, not verified`, the Lead runs it (section 8).
non-goals (brief): profile assembly (HP-1), onboarding (OB-1). Every Old here was measured against the spec as it stands, PN-1 applied.

## 0. Contradictions and gaps noticed in the brief

1. W-400JGZ ("her request opens that write in the launch that needs it, agent-led path included") against C4-5 Delivers (a publication only inside the delivery launch) and the frame 2e sentence PN1g. Both stand as the default; one optional field `opens` on the `publish` permission carries her request (PN2i, PN2o).
2. W-403JGZ says "only the hooks and the standard launch are missing" on the agent-led path, while F6's case is an agent-led path run in a session that carries the profile's hooks. Both are true. The plain line of PN2q says "hooks only where the project registered them", and the hook rule of PN2b holds for that session.
3. "The missing FACTORY_* env meaning": no card states it. A18 edges read "no `FACTORY_STORY` -> allow". C4-5 (PN1b, PN1d) reads "no launch env -> refused, door 2". PN-2 defines it for the publication point and for K2, the hook's other story read (PN2b, PN2cc; Q1, Q2). A12's scope check with no env is offered as Q3.
4. Gap 14's "code check that only id lines changed" has no baseline, no id form and no checker. The node adds the snap, key `case_id_form` (the old factory's key of the same name, recon t-9209) and `case_ids.py` (PN2u-PN2aa). Two places it must touch are OB-1 Olds, so they are dependency notes D1 and D2 (section 3).
5. The delivery launch has no `tools` row in A12. A1 names kind `delivery`, and A12's rows name only performer, critic, conductor and explore. The id edit needs `write`, so PN2bb writes the row. This is a defect in the node's reach.
6. PN1e's "never a second publication road (C4-1 `at_stop`)" contradicts W-400JGZ, so PN2f rewrites it.
7. The brief's test "a route `none` story publishing under her word": with no profile there is no hook to test. The K row is the profile case (hooks registered, no launch env), and the no-profile case is the brief and the notice of K6 in C4-1.

## 1. Frame

### 1.1 What changes, each check's owner and class
- Publication outside the delivery launch (C4-5 Delivers, PN2b). It is allowed while `record.permitted(story, "publish", opens="story")` returns a live row. Only her `allow` on a question that quotes her own request writes such a row. Inside the delivery launch every live row opens, as today. Owner: data (the hook). Class: safety (P13).
- Story read with no launch env (PN2b, PN2cc). The hook reads the literal token `FACTORY_STORY=<id>` on the line, and only when the env names no story. No token, or two different ones, means refused with the door. Owner: data. Class: shape.
- `opens: story` in `permits` (C4-3, PN2i). The performer or session reads it from her words (AR-29), shows it in the question and the critic reads it. It counts only from her `allow`. Owner: judgment (the asking role), accepted by intent (the person). Class: judgment (P27).
- `record.permitted(..., opens=)` (C3-1, PN2m, PN2n). Owner: data. Class: xref.
- `case_ids.check` (C4-8, PN2u). It checks each changed test-file line against the snap, and each id against a receipt of the story. The hook reads it before any publication in the delivery launch (PN2a). Owner: data. Class: xref, held at a safety point.
- `case_id_form` value (C3-6, PN2aa). It is the project's way, found by the performer (`found:<how>`), or her word. Owner: intent. Class: presence (key read).
- Agent-led brief and notice (C4-1, PN2q). Owner: data (code prints the stage list once and writes the notice once). Following the stages is the agent's discipline (W-403JGZ). Class: presence.

### 1.2 Invariants touched, each with its change check (DoD)
- RULES Refusals and doors bullet 1 and P15 (a usable door; a test opens every door). Check: K6 rows (PN2d) and the test row (PN2e). Each door of PN2b and PN2c is opened:
  - door 2's `ask.py ask` with `opens: story` gives `allow`, and the same push is then allowed;
  - with no launch env, the token is added and the push is allowed;
  - with no story, `run_stage.py start --route none` is allowed, then the ask, then the push;
  - the case-id door: restore from the snap, and the MR is allowed.
- RULES Refusals and doors bullet 5 and Universality bullet 1 ("the person's word, which the ban accepts and records"; P13). Check: in a `tests` launch and on a route `none` story with hooks, her request becomes a row and the write is journaled with that row id (K6). Without a row, the write stays refused. Grep each New of PN2b: every allow names `record.permitted`.
- Frame 2a `at_stop`, architecture section 2.8 (one write at the end by default). Check: a `publish` row without `opens` opens nothing outside the delivery launch (K6 row). `go_on_without` on an `opens: story` entry marks nothing `not_sent` (C4-3 K23).
- P8 and N9 (comparison: no outward trace, no outward permission). Check: no `opens: story` question in comparison (C4-3 K23), and a push in comparison is refused with no question (K6).
- D-45HOU (the hook never reads a destination). Check: the token names a story, never a target. Grep the PN2b New for `target`: it appears only in the X5 clause.
- P31 one road. The hook rule is one for every launch kind and for the session: `opens: story` outside the delivery launch. No route id is branched on. The agent-led path asks its outward destinations with `opens: story`, because no delivery launch runs there (PN2i, PN2q). Check: Grep the New texts of PN2b for `route`: only the door's `start --route none` command.
- RULES Universality bullets 2-4 (closed variety in data; every key has a default and an interview topic; every form a default). `case_id_form` is a key row with default none and `absent_means`, and its topic is D2. Check: key row PN2aa; with the key absent, nothing is written (C4-8 K6).
- RULES Identity and evidence bullet 2 (an id resolved through its producer when stored). Check: every captured id occurs in a `confirmed` row's `receipt`, kept as the destination answered (C4-8 K6).
- RULES One action, one way bullet 3 (one writer). The snap is written by `case_ids.py snap` alone, called by `run_stage.py`. `permissions` rows are written by `ask.py` alone. Check: PN2s and PN2u name no other writer.

### 1.3 Variety walk (frame section 1, axes)
- axis 1: none. No language is read, and the id form is a key.
- axis 2: none. No surface is read.
- axis 3: a project's own test file form. The id goes where the performer judges (title, annotation, comment), in `case_id_form`. An unknown form means no key: nothing is written and nothing is blocked.
- axis 4: none. Readiness is not read.
- axis 5: none. No source route is read.
- axis 6: a mid-story destination is judged by X5 at the next stage exit, as a delivery one is (C3-3). A case manager whose receipt holds no id gives no id line, named in the report.
- axis 7: "run them there" on a remote stand or CI enters by `run_tests.py record --evidence` (C4-4), unchanged.
- axis 8: with no profile, no hook runs, and the agent-led path holds by discipline (PN2q, PN2t). With a profile and no launch env, the token rule applies (PN2b).
- axis 9: G6.P is unchanged (D-38). Her request is a question, not a stop.
- axis 10: the question text is in `chat_language` through `ask.py`, and the notice likewise.
- axes 11-13: none. No group, craft or onboarding state is read. D2 places the key's topic in OB-1.
- shell variety: the token is read anywhere on the line as written. It is an env prefix in POSIX shells and a trailing comment elsewhere (S2).
- narrows: none. No verdict that allows today moves to refused, except the delivery launch's test-file edits beyond id lines, which are newly writable under PN2bb and checked. widens: one verdict, a publication outside the delivery launch under an `opens: story` row (1.5).

### 1.4 Factory node answers
- project differs:
  - (1) a project that runs its tests in CI on a push: before the end, only by her request (`opens: story`, C4-3). Otherwise the person starts it and it enters by `record` (C4-4, unchanged);
  - (2) the project's case-id form: key `case_id_form`, found in its tests or strategy, or her word; absent means none written;
  - (3) a project with no case manager: no case rows, no id lines; the check passes only if no test file changed;
  - (4) the project's shell: the token is literal in any harmless form;
  - (5) its publication commands: `publish_commands`, unchanged;
  - (6) the `opens` values, the snap place and `case_ids.py` output: n/a -- package-internal.
- free agent: no. A free agent pushes when she asks and not before; the factory now does the same, with her request recorded. A free agent writes case ids into tests after creating the cases; the factory does that too, and its code proves nothing else changed, so the critic's reading stands.

### 1.5 Error direction and adversarial inputs
- Error direction:
  - the widened verdict errs toward refusing: no row, an ambiguous token, a missing snap or an id with no receipt each refuse with a door;
  - a forged `FACTORY_KIND` or `FACTORY_STORY` in a launch env stays the existing residual (PN-1, 1.5).
- Adversarial inputs:
  - a performer asking `opens: story` when she never asked: she decides, the critic reads `permits` (AR-29), and the default stays;
  - a `tests` line carrying `FACTORY_STORY=S-other`: the env's story is read, never the line's;
  - `echo FACTORY_STORY=S-9; git push` in a session: S-9's row opens it. Her word for S-9 covers its pushes, and the hook never judged destinations (D-45HOU). Residual named: within her granted story the hook errs green; X5 at S-9's next exit is the net, and on the agent-led path only if the agent runs it (W-403JGZ);
  - two different tokens on one line: refused;
  - an unrecorded push: no `delivery` row, so X5 misses it. This is the existing residual of the delivery launch; the hook's journal line names it;
  - an assertion changed on the line that gains the id: caught, because the line minus the form differs from the old line;
  - a whitespace-only change: passes after normalisation. Residual named, inert in code;
  - a form token planted inside an assertion string with a real receipt id: passes. Residual named;
  - a snap taken after the edit: impossible, because only `run_stage.py` snaps, before the launch, and an existing snap is kept.

## 2. Passages (walk-draft form; each Old measured once in its target, section 9)

**PN2a** part3b, C4-5 Delivers. Old: «while `record.permitted` (C3-1) returns a live `publish` row of the story: allowed,» New: «while `record.permitted` (C3-1) returns a live `publish` row of the story and `case_ids.check` (C4-8) finds no test-file line changed since the delivery launch's snap other than a case-id line: allowed,»

**PN2b** part3b, C4-5 Delivers. Old: «(D-45HOU). The refusal's door follows `FACTORY_KIND` alone,» New: «(D-45HOU). HER REQUEST BEFORE THE END (W-400JGZ): outside the delivery launch the same command is allowed while `record.permitted(story, "publish", opens="story")` (C3-1) returns a live row, which only her `allow` on a question quoting her own request for that write writes (C4-3; on the agent-led path, where no delivery launch runs, her report-stop `allow` too, C4-1), journaled the same way and judged the same way: the hook reads no destination, and X5 at the next stage exit judges each `delivery` row the write leaves (C3-3). The story the hook reads, here and for K2, is the launch env's `FACTORY_STORY`; with no launch env (the session itself: the person's own channel and the agent-led path run inside it, C4-1) it is the story the literal token `FACTORY_STORY=<id>` on the line names, read only when the env names none; no token, or two different ones -> refused with the door below. The refusal's door follows `FACTORY_KIND` alone,»

**PN2c** part3b, C4-5 Delivers (door 2). Old: «anywhere else (every other launch kind at every stage, A1, and no launch env), door "publication goes out only in the delivery launch after G6.P, under a live `publish` row of the story asked in that stop's message (C4-1 `at_stop`, C4-3); none runs in `mode: comparison|night` or on the agent-led path, where the item stays local; meanwhile the work goes on:» New: «inside the delivery launch with a test file changed beyond its case-id lines, door "restore the lines `case_ids.py check --story <id>` names from the snap under `<story>/runs/case-ids/before/` (C4-8), then publish"; anywhere else (every other launch kind at every stage, A1, and no launch env), door "publication goes out in the delivery launch after G6.P, under a live `publish` row of the story asked in that stop's message (C4-1 `at_stop`, C4-3); before that only when the person herself asked for this write (push the tests there as written, run them there): confirm it by one question quoting her words (`ask.py ask --story <id> --form critical`, cause `outward_permission`, `permits` `action: publish`, `target`, `opens: story`, C4-3), whose `allow` opens it in this story's launches; outside a launch, name the story on the line (`FACTORY_STORY=<id>`), and for work in no story start one (`run_stage.py start --route none`, C4-1); none runs in `mode: comparison|night`, where the item stays local; meanwhile the work goes on:»

**PN2d** part3b, C4-5 keys K6. Old: «an X5 debt on the `gitlab-mr` `delivery` row, named in the report (D-45HOU).» New: «an X5 debt on the `gitlab-mr` `delivery` row, named in the report (D-45HOU). HER REQUEST (W-400JGZ): in a `tests` launch, her "push the autotests to qa/s1 as you write them", confirmed by one `outward_permission` question (`publish`, `gitlab-push`, `opens: story`) answered `allow` by the session -> `git push origin qa/s1` allowed and journaled with that row id, and its `delivery` row met by X5 at the `tests` exit; that row revoked -> refused with door 2 again; her `go_on_without` -> no row, the push refused with door 2; a live row without `opens` in a `tests` launch -> refused; in a session with no launch env (route `none`, hooks registered): `git push origin qa/s9` -> refused, door 2; `FACTORY_STORY=S-9 git push origin qa/s9` with S-9's live `opens: story` row -> allowed and journaled to S-9; no story yet -> `run_stage.py start --route none`, then the door's `ask.py ask`, are allowed and the push then passes; two different tokens -> refused; in comparison -> refused, no question. CASE IDS (C4-8 K6): in the delivery launch under a live row, test files changed in id lines only -> the MR create allowed; an assertion changed too -> refused with the snap door, and once it is restored the same command is allowed.»

**PN2e** part3b, C4-5 test. Old: «a `record` whose label quotes a push are refused | RULES Refusals and doors, P15, K6.» New: «a `record` whose label quotes a push are refused | RULES Refusals and doors, P15, K6; a `tests` launch {an `opens: story` row live -> push allowed and journaled; revoked, or a row without `opens` -> refused, door 2}; no launch env {token naming a story with a live `opens: story` row -> allowed; no token, two tokens -> refused, and the door's `start --route none` and `ask.py ask` allowed}; the delivery launch {id-only test edit -> allowed; another changed line -> refused, restored -> allowed} | W-400JGZ, gap 14, P15.»

**PN2f** part3b, C4-5 project differs. Old: «never a second publication road (C4-1 `at_stop`);» New: «before the end only by her own request for that push or run (a `publish` row `opens: story`, C4-3, W-400JGZ), never on the performer's own initiative;»

**PN2g** part3b, C4-5 free agent. Old: «(a publication also outside the one delivery launch after G6.P, where her row is asked and read, C4-1 `at_stop`)» New: «(a publication also outside the one delivery launch after G6.P, unless her own request opened it earlier, W-400JGZ)»

**PN2h** part3b, C4-5 deps. Old: «- deps: C1-5 (secret table), C4-11 (its one parser),» New: «- deps: C1-5 (secret table), C4-11 (its one parser), C4-8 (`case_ids.check`),»

**PN2i** part3b, C4-3 Delivers, PERMISSIONS. Old: «a `publish` target is the `delivery` row's `target`, C3-7);» New: «a `publish` target is the `delivery` row's `target`, C3-7; on a `publish` entry, `opens`: absent or `delivery` (the one delivery launch after G6.P, C4-1 `at_stop`), or `story` when her own words ask for that write before the end (W-400JGZ), quoted in the question, and on the agent-led path, where no delivery launch runs (C4-1); the question then says in plain words that the write goes out now, from this story's launches and its agent-led path, until she revokes it, where by default it waits for the end);»

**PN2j** part3b, C4-3 Delivers. Old: «on a `publish` entry each item of that target `not_sent` with `why` her answer id, C3-1)» New: «on a `publish` entry each item of that target `not_sent` with `why` her answer id, C3-1; on an `opens: story` entry before the end nothing is marked: the items wait for the end, asked again at G6.P)»

**PN2k** part3b, C4-3 Delivers. Old: «write one `permissions` row: `action`, `paths` or `target` from `permits`,» New: «write one `permissions` row: `action`, `paths` or `target`, and `opens`, from `permits`,»

**PN2l** part3b, C4-3 keys. Old: «comparison -> never raised.» New: «comparison -> never raised. K23 a `tests` performer's entry (`outward_permission`, `publish`, `gitlab-push`, `opens: story`) quoting her "push the autotests to qa/s1 as you write them" -> its text says the push goes out now, from this story's launches, until she revokes it, where by default it waits for the end; `allow` from the session -> one `permissions` row with `opens: story`; `go_on_without` -> no row, no item `not_sent`, and the G6.P batch asks for `gitlab-push` again; the same answer under a launch env refused (K7); comparison -> not offered.»

**PN2m** part3, C3-1 Delivers. Old: «permitted(story, action, path=None, target=None, at=None)`» New: «permitted(story, action, path=None, target=None, at=None, opens=None)`»

**PN2n** part3, C3-1 Delivers. Old: «any target (the hook's call in the delivery launch, C4-5); else `none`;» New: «any target (the hook's call in the delivery launch, C4-5); `opens="story"` narrows to rows written with `opens: story` (the hook's call outside the delivery launch, C4-5, W-400JGZ); else `none`;»

**PN2o** frame, 2a permission row. Old: «`story`, `question` (the answer it came from), `words` (verbatim), `speaker`; the scope is the performer's judgment» New: «`opens` (`publish` only: absent or `delivery` -- the one delivery launch after G6.P -- or `story` -- her own request for that write before the end, or the agent-led path's report stop, opening it in the story's launches and in its session, W-400JGZ; C4-3, C4-5), `story`, `question` (the answer it came from), `words` (verbatim), `speaker`; the scope is the performer's judgment»

**PN2p** frame, 2e (PN1g as applied). Old: «a publication is opened by its `publish` row only inside the one delivery launch after G6.P (C4-5; 2a `at_stop`).» New: «a publication is opened by its `publish` row inside the one delivery launch after G6.P (C4-5; 2a `at_stop`), and outside it only by a row with `opens: story`, asked by her own request for that write (W-400JGZ) or, on the agent-led path, at its report stop, in that story's launches and its session, where a command outside a launch names its story by `FACTORY_STORY=<id>` on its line (C4-5).»

**PN2q** part3b, C4-1 Delivers (agent-led path, W-403JGZ). Old: «the applicable caps and the write scope; nothing is launched through `host_adapter`, no stage is entered or exited.» New: «the applicable caps and the write scope, the route `story`'s stages (per stage from `stages.yaml`: outcome, craft page, exit rules, critic page, stop) and one plain line: "No standard launch here, and hooks only where the project registered them: follow these stages, their pages and the critic step yourself, put each stop to the person through `ask.py` (at the report stop each outward destination with `opens: story`, since no delivery launch runs here, C4-3), and name the story on any outward command (`FACTORY_STORY=<id>`); the tools you call still check what they check; this is less reliable than the standard launch" (W-403JGZ); the person is told the same once, in plain words, by one `notice` (`ask.py ask --form notice`) written at the story's first start; nothing is launched through `host_adapter`, and `run_stage.py` enters or exits no stage (the record holds no stage state on this route).»

**PN2r** part3b, C4-1 keys K6. Old: «K6 `start --route none`, no host profile: one `decisions` row `agent_path`, nothing launched, the brief printed,» New: «K6 `start --route none`, no host profile: one `decisions` row `agent_path`, nothing launched, the brief printed with the route `story`'s stages and the plain line (W-403JGZ), one `notice` telling it to the person, a second `start` of the same story writing no second `notice`,»

**PN2s** part3b, C4-1 `at_stop`. Old: «first the delivery launch: one launch of the `report` performer» New: «first the delivery launch (before it `run_stage.py` runs `case_ids.py snap --story <id>`, C4-8; a failing snap launches nothing, A28 `tool_error`): one launch of the `report` performer»

**PN2t** frame, section 1 axis 8. Old: «ask once and keep an agent-led path with the available craft and tools.» New: «ask once and keep an agent-led path with the available craft and tools, the agent following the route's stages, craft pages and critic step by its own discipline, less reliable, said once (C4-1, W-403JGZ).»

**PN2u** part3b, C4-8 Delivers (gap 14). Old: «a changed local file re-delivered is a `revise` with the new sha256.» New: «a changed local file re-delivered is a `revise` with the new sha256. A publication her request opened before the end (C4-5, W-400JGZ) leaves its `delivery` row the same way, written by the performer of the launch that made it. CASE IDS IN TESTS (architecture gap 14, the Lead's ruling): with key `case_id_form` set (C3-6; one `{id}` in the project's literal form), in the delivery launch the cases go out first; then the delivering performer writes each `confirmed` case's id, as its receipt holds it, into the tests linked to that case's checks, in that form (where in the file is its judgment: a title, an annotation), then commits and publishes the tests. `run_stage.py` took the snap before the launch (`case_ids.py snap --story <id>`: byte copies with sha256 of the files the story's live `tests` rows name, under `<story>/runs/case-ids/before/`; an existing snap is kept, so a relaunch after a cut or a `retry` compares to the same one). `case_ids.py check --story <id>` (the pure function `case_ids.check`, which the hook reads before any publication in that launch, C4-5) compares each file with its snap: a changed line passes when, with every match of the form removed from both lines and each whitespace run made one space, it equals its old line; an added line passes when only whitespace is left; every id a match captures (`{id}`: letters, digits, `.`, `_`, `-`) must occur in the `receipt` of a live `confirmed` `delivery` row of the story; a removed line, any other change, an id in no receipt, or no snap fails. Exit 0 prints `ids only: <n> lines in <m> files`; exit 1 names each failing file and line, door "restore it from the snap". The `tests` rows are not revised, so their results and the critic's G4 reading stand (C4-4); a case `unknown` or `refused` gives no id, named in the report; with no `case_id_form` no id is written, and any test-file change in the delivery launch fails.»

**PN2v** part3b, C4-8 owns. Old: «- owns: none -- a contract card; data and tests in C3-1» New: «- owns: C:/QAFactory/forge2-repo/factory/tools/case_ids.py, C:/QAFactory/forge2-repo/factory/tests/test_case_ids.py; data and tests otherwise in C3-1»

**PN2w** part3b, C4-8 keys. Old: «the report line names it.» New: «the report line names it. K6 `case_id_form` `[{id}]`, a `confirmed` case row whose receipt ends `workitems/4711`, `test('login works'` changed to `test('[4711] login works'` -> `check` exit 0, the MR create allowed (C4-5 K6); an assertion changed too -> exit 1 naming that line, the publication refused with the snap door, the line restored -> exit 0, allowed; `[4712]` in no receipt -> exit 1; an added line `// [4711]` -> passes; a removed line -> exit 1; no `case_id_form` and one changed line -> exit 1; no snap -> exit 1; a relaunch after a cut -> the first snap kept. K7 after an id-only edit the `tests` rows stay unrevised and G6.2 counts their results (C4-4 K14 not triggered).»

**PN2x** part3b, C4-8 test. Old: «- test: none -- a contract card; witnesses:» New: «- test: `factory/tests/test_case_ids.py` one table, strongest first: id-only change, an added id line, another changed line, an id in no receipt, a removed line, no form key, no snap, a kept snap on relaunch | gap 14, K6, K7; witnesses otherwise:»

**PN2y** part3b, C4-8 project differs. Old: «receipt form -> whatever the destination answers, kept as said.» New: «receipt form -> whatever the destination answers, kept as said; case ids in tests -> key `case_id_form` (the form found in the project's tests or strategy, `found:<how>`, or her word; absent -> none written); a push or CI run before the end -> only by her own request (W-400JGZ).»

**PN2z** part3b, C4-8 third question. Old: «- third question: `export_md.py` --» New: «- third question: `case_ids.py` -- a gate on the delivery launch's one widened write (test files, case-id lines only), the code check the Lead's ruling on gap 14 sets in place of a second critic read; stays. `export_md.py` --»

**PN2aa** part3, C3-6 key table (adds one line). Old: «| publish_commands | none | the factory rows alone | never | any | 1 | `outward_write.py` |» New: «| publish_commands | none | the factory rows alone | never | any | 1 | `outward_write.py` |
| case_id_form | none | no case id written into tests (C4-8) | never (found in the project's tests or strategy, else her word; interview topic: OB-1 `results`, D2) | any | 1 | `case_ids.py`, `outward_write.py` through `case_ids.check` (C4-8) |»

**PN2bb** part4-2, A12 Delivers. Old: «`explore` read+write_work+exec+web (A36).» New: «`explore` read+write_work+exec+web (A36); `delivery` (stage `report`) read+write+exec, its `write` for case-id lines in test files only, checked by `case_ids.check` before any publication (C4-8, C4-5).»

**PN2cc** part3b, C4-5 keys K2 (the story read, same class). Old: «allowed when `record.permitted` (C3-1) returns a live `permissions` row for that exact path,» New: «allowed when `record.permitted` (C3-1) returns a live `permissions` row for that exact path in the story the hook reads (Delivers: the launch env, else the line's `FACTORY_STORY=<id>`; none -> refused with the same door, naming the token),»

### Builder's test lines (strongest first)
- test: `factory/tests/test_hooks.py` row: in a `tests` launch with a live `opens: story` row, `git push` is allowed and journaled. Revoked, or with a row lacking `opens`, it is refused with door 2, and door 2's `ask.py ask` is allowed | W-400JGZ, P15, K6.
- test: same file row: no launch env. A token naming a route `none` story with a live `opens: story` row -> allowed. No token or two tokens -> refused, and the door's `start --route none` and `ask.py ask` are allowed | W-400JGZ, F6.
- test: `factory/tests/test_case_ids.py` table (PN2x). Plus a `test_hooks.py` row: in the delivery launch an id-only edit is allowed; another changed line is refused, and after the restore it is allowed | gap 14.
- test: `test_ask.py` K23. `test_run_stage.py` K6 (brief, notice once).

## 3. Dependency notes (OB-1 Olds; not passages)
- D1 (OB-P5, frame 4 index row C4-8). After OB-P5 lands, the row's cell "none -- contract card (C3-1 `delivery`, C3-5 forms, C3-7)" should read "`f/tools/case_ids.py`, `f/tests/test_case_ids.py`; contract otherwise (C3-1 `delivery`, C3-5 forms, C3-7)". Executor: the applier of OB-P5, or the Lead after it.
- D2 (OB-1 card, the topics table row `results`). Its `keys` column gains `case_id_form`: it already looks at "case id form", so RULES' interview topic for the key is that row. Executor: OB-1's fix round, or its applier.
- D3 (OB-P1, frame 2b "`none` (no stage: the agent-led path, C4-1)"). This stays true in data, since the record holds no stage on route `none`. Read it with PN2q. OB-1's F-OB5 option (a) wording "no stages, gates or critic" is superseded by W-403JGZ, and that text is OB-1's.
- D4 (OB-P11, the C4-1 start line). PN2q edits another span of the same bullet, with no overlap.

## 4. Siblings walk (brief: C4-5 K6 rows; frame 2e; C4-1 `at_stop`; RULES Refusals and doors bullet 5)
- C4-5 K6: PN2d. Test row: PN2e. Delivers: PN2a-PN2c. Project differs and free agent: PN2f, PN2g. K2's story read: PN2cc, same class.
- Frame 2e: PN2p. Frame 2a permission row: PN2o (the field's carrier).
- C4-1 `at_stop`: the snap, PN2s. Items her request already wrote carry `delivery` rows. The delivery launch writes the rest, and a changed file is a `revise` (C4-8), so there is no other change. The G6.P batch's "unless a live `publish` row covers it" (C4-3) is unchanged (S3).
- RULES bullet 5: the text is unchanged and is now met in `tests` launches and on the agent-led path (1.2).
- C4-1 agent path: PN2q, PN2r. Frame axis 8: PN2t. C4-1 `no_move` ("relevant craft, available inputs and authorized tools") stays true, read with PN2q.
- A18 edges "no `FACTORY_STORY` -> prints nothing, allow": unchanged. It is a reminder, not a gate.
- A12 scope with no launch env: Q3.
- Analogs outside the spec (report only): architecture section 9 (the browser-pass row "без принятого пробой профиля Copilot этапов нет") and section 2.7 contradict W-403JGZ. They are the architecture task's text (t-9776JGZ).

## 5. Readers (who else reads the changed files)
The Lead attached no list. The designer ran a Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`:
- Pattern `spec-part3\.md|spec-part3b|light-factory-spec\.md|spec-part4-2|case_ids|case_id_form`, -i, glob `!forge/specs/**`: 5 files.
  - RECORDS: the session journal and `forge/owner-words.yaml`.
  - In scope: `forge/board/plan.json` and `forge/refs.json`.
  - Outside the roots: `README.md`.
  - Positive control: plan.json is among the hits.
- Pattern `publish_commands|outward_permission`, glob `!forge/specs/**`: 0 hits, so no code reads these yet.
- Each reader:
  - plan.json: unchanged, since no card id, title or state changes;
  - refs.json: unchanged, since its rows are token allow lists, never line contents. PN2aa alone adds a line (part3);
  - README.md: unchanged;
  - the C4-5, C4-3, C3-1, C4-1 and C4-8 builders: they change through this node;
  - the A12 builder: changes through PN2bb;
  - C3-3 X5 (reads `permitted` for a target): unchanged, because an `opens: story` row is a live row of its target;
  - C3-7 `delivery-targets.yaml`: unchanged;
  - OB-1: D1-D4.
- Blind spots (critic.md, Review form and plan gate):
  - transitive: `factory/hooks/` does not exist yet;
  - built names: the `FACTORY_STORY=` token, built by the agent and read by the hook, named in PN2b and PN2q;
  - a pinned value: `opens: story`, Grep over the repo gives 0 hits outside this draft (control: `case_id_form` hits 2 recon files);
  - short stems: `opens` is cited only here;
  - prose out of scope: the architecture document (section 4);
  - stale base: not measured (no shell).

## 6. Forks (questions for the Lead)
**Q1** (technical, the Lead's spec tier): how a command outside any launch names its story.
- (a) The literal token `FACTORY_STORY=<id>` on the line (recommended, drafted). It works in any shell, the env wins in a launch, there is no lifetime problem and no new file. Cost: one token read in the hook and one line in the brief and the door.
- (b) The hook reads every route `none` story under `work_root` holding a live `opens: story` row. The line stays unchanged, but a forgotten live row opens the session's publications until she revokes it.
- (c) With no launch env the publication branch does not apply, so the agent path holds by discipline only. Cost: the P13 net is lost where hooks run, and F6 is left unmet.

**Q2** (technical; "the missing FACTORY_* env meaning"): a no-env publication naming no story. This is her own work in a project whose sessions carry the factory's hooks. Whether `register --print`, "placed by the person", reaches her ordinary sessions is `estimate, not verified`: `environment check is outside this role's tools -- a tier with Bash is needed`.
- (a) Refused with door 2 (recommended, drafted). Her word is recorded (RULES bullet 5). Cost: one question and two commands for a push of her own inside the harness; the hook sees nothing outside it.
- (b) Allowed and journaled nowhere. Under Q1 (a), an agent that omits the token publishes unrecorded.

**Q3** (class analog): A12's launch scope (`FACTORY_KIND` + stage) with no launch env is unstated.
- (a) One clause in A12: no launch, no scope row; the session's writes are judged by K2's roots and rows alone (PN2cc). Cost: one clause and a K row.
- (b) A work-list row with an executor (the Lead).
- Recommended: (a), in this node, if the Lead widens the owns to A12's edges.

## 7. Small choices closed (no design weight)
- S1: an optional field `opens` on the `publish` permission, not a new action. A new action would teach every publication reader, while `opens` narrows one read.
- S2: the token is read anywhere on the line as written (the whole-line matching of PN-1 r4). Only `FACTORY_STORY` is read from a line, never `FACTORY_KIND`.
- S3: an `opens: story` row of a target covers the G6.P ask for that target (C4-3 "unless a live `publish` row covers it", unchanged). Her word stands until she revokes it.
- S4: the key name `case_id_form` is reused from the old factory (recon t-9209). There is one `{id}` placeholder, and its character class is package-internal.
- S5: `run_stage.py` takes the snap before the launch, never the performer: a snap taken after the edit would bless it.
- S6: the check runs with no form set too, so any test-file change in the delivery launch fails. It guards the widened `write` of PN2bb.
- S7: whitespace runs are normalised so that an id inserted with its space passes. The residual is named in 1.5.
- S8: ids are read from receipts as kept (C4-8), so there is no per-tracker parsing (AR-1).

## 8. DoD
- Before applying, each Old occurs exactly once in its target and each New 0 times (Grep `-o`):
  - part3b: PN2a-PN2l, PN2q-PN2s, PN2u-PN2z, PN2cc;
  - part3: PN2m, PN2n, PN2aa;
  - frame: PN2o, PN2p, PN2t;
  - part4-2: PN2bb.
- After applying, each New occurs once. Appends keep their Old once, inside the New: PN2d, PN2e, PN2h, PN2l, PN2o (a prefix), PN2u, PN2w, PN2aa. Every other Old occurs 0 times.
- Only PN2aa adds a newline (part3, one table row). Every other touched file keeps its line count.
- `python -B forge/tools/refs.py check` -> `refs: green`. This is `estimate, not verified`: there is no shell in this role, so the Lead runs it.
  - The draft cites no file-with-line token and no plan key.
  - The card ids cited (A1, A12, A18, A28, C3-1, C3-3, C3-6, C3-7, C4-1, C4-3, C4-4, C4-5, C4-8, C4-11) each have a heading (OB-1's trail and PN-1's trail measured them; C4-8 is read in part3b).
  - L-168JGZ: 1 hit in forge/worklist.yaml.
- Invariant checks of 1.2 by Grep over the News:
  - every allow in PN2b names `record.permitted`;
  - `target` appears in PN2b only in the X5 clause;
  - no `ask.py` in a comparison clause.
- No Cyrillic is added to any New.

## 9. Trail
- Read:
  - part3b: C4-1 Delivers, `at_stop`, K6 and edges; C4-3 whole; C4-4 Delivers; C4-5 whole; C4-8 whole.
  - part3: C3-1 `permitted`; C3-6 key table.
  - frame: 2a header, permission row and `at_stop` row; 2b route row; 2e OUTWARD; axis 8; F31.
  - part4-2: A12 whole; A18 edges.
  - part4: the A1 `delivery` kind.
  - Others: the c45 draft (PN-1) whole; the OB-1 draft whole; review t-9773JGZ F6; architecture sections 2.6-2.8, 9 and 11; the coverage report's fork on cases in ADO; factory/RULES.md whole; `forge/tools/refs.py` token forms; `dispatch.py` READER_ROOTS and RECORDS.
- owner-words.yaml by id (Read of each record line after a Grep): W-379, W-397JGZ, W-398JGZ, W-400JGZ, W-403JGZ, D-45HOU, D-49HOU.
- Old measurements (Grep `-o`, regex-escaped, distinctive span of each Old):
  - part3b: 21 spans, 1 hit each (`The refusal's door follows`, `or on the agent-led path, where the item stays local`, `row, named in the report \(D-45HOU\)\.`, `label quotes a push are refused \| RULES`, `never a second publication road`, `where her row is asked and read`, the C4-3 three, `comparison -> never raised\.`, the C4-1 three, the C4-8 six, `returns a live .publish. row of the story: allowed`, `deps: C1-5 \(secret table\), C4-11`);
  - frame: 3 spans, 1 each;
  - part3: 3 spans, 1 each;
  - part4-2: 1.
  - PN2cc's span (`returns a live .permissions. row for that exact path,`): 1 hit in part3b.
- Draft size: `estimate, not verified`, under 40,000 bytes; the Lead checks with `python -B -c "import os;print(os.path.getsize('forge/specs/20261208-agent-path-publish-draft.md'))"`.
- Readers: the two Greps of section 5. `case_ids|case_id_form|opens: story` over the repo: 4 hits in 2 recon files (the old factory's key).
