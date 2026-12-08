# Re-walk fixes RF1-RF14 -- designer draft (t-9730, 08.12.2026), r2

Closes the items of brief `forge/specs/20261208-rewalk-fixes-brief.md` (verdicts `forge/specs/reviews/20261208-rewalk-scenarios-1.md` to `-4.md`) as spec passages in the form of `forge/specs/20261208-spec-walk-prestart-gaps-draft.md`. No card, heading or gate row is added; a New holds no draft pointer.

Two files, one spec: this file (sections 0-2: RF1-RF9, RF12-RF14) and `forge/specs/20261208-rewalk-fixes-draft-2.md` (RF10 and RF11 moved there whole, the new passages RF15-RF36, forks, small choices closed, trail). The applier takes both; every RF id is in exactly one file.

- designer: this file (t-9730). manifest-skip: builder manifest -- a spec-text draft, no builder card; the Lead applies the passages.
- base: the working tree read on 08.12.2026 (branch ccr-8f3f01ea-yyf9dt). Every Old (and every Insert-after anchor) was found exactly once in its part by Grep `-o` with the regex-escaped text (trail). The frame's lines moved by two during this round (another session's edit); every frame Old was re-found once after that. Whether the tree equals origin/main: environment check is outside this role's tools -- a tier with Bash is needed.
- apply order: RF1m before RF1i (RF1i's New holds RF1m's Old text). Otherwise any order.

## Revision r2 (verdict `forge/specs/reviews/20261208-rewalk-fixes-review.md`, rulings Q1 (a), Q2 (a))

- F1 -> the G6.P batch carries one `outward_permission` entry per outward destination (RF25); RF11, RF11b, RF5b cite it -> draft-2 RF25, RF11, RF11b; here RF5b.
- F2 -> C4-5 names the road: a publication command allowed only inside the delivery launch under a live `publish` row, X5 matching targets at the return (RF17-RF19); the other road is fork Q3 -> draft-2.
- F3 -> a `delivery_blocked` entry holds the stage `held`; `retry` -> one more delivery launch for those items (RF11, RF11b, RF11c) -> draft-2.
- F4 -> an unreadable `lease_place` takes A29 (b)'s BUSY road, never a local fallback (RF10, RF10h); section 1 axis 7 and direction of error -> draft-2, section 1.
- F5 -> holder and lock name `host`; another host's holder is kept, its lock never broken by age (RF10, RF10d, RF10h K15); the local-only option is fork Q5 -> draft-2.
- F6 -> `permits` and `closed` join the question fields (RF15 frame, RF16 C3-1); RF1o names form `critical` and cause row `outward_permission` -> draft-2; here RF1o.
- F7 -> `.bin` doors (RF20, RF20b, RF20c), A12 (RF21, RF21b), A28 (c) identity (RF22), C4-3 free agent and third question (RF23, RF24) -> draft-2.
- F8 -> a `publish` target is the `delivery` row's `target`; RF1m names `publish` -> RF1b, RF1m, RF1o.
- F9 -> `permitted` gains `at` (as of the write); revocation keeps a made write, named in the report -> RF1i, RF1r, RF1s.
- F10 -> the first launch after a stop's answer carries the L6 line too -> RF4, RF4b.
- F11 -> her verdict's question `holds` the `pending` row; her row's `from` carries the pending row's `from`; not `person_confirmed` -> RF13, RF13b, RF13c.
- F12 -> block line `deliver:`; X5 debt -> `refused`; `unknown` row before each send -> draft-2 RF11b, RF26.
- F13 -> the route `none` page index names its form (RF31); the `bug` index title (RF14) -> draft-2 RF31; here RF14.
- F14 -> RF1x cites C4-3's waiver confirmation road; one asker for the three roads is fork Q4 -> RF1x; draft-2 forks.
- Q1 (a) -> form `notice`: form row (RF27), exception to the two-option rule (RF28), `closed: shown` (RF15, RF16, RF36), key K19 (RF1z); RF11, RF11b, RF5b name it.
- Q2 (a) -> RF10g kept (draft-2).
- Lead's siblings -> A10 (3) `stand.lease_place` (RF30); C3-2 craft road by A28's `craft_ref` pointer line (RF32); A20 (RF33); C2-4 (RF34); A1 `delivery` launch kind (RF35, the producer of `FACTORY_KIND=delivery`) -> draft-2.
- moved -> RF10 and RF11 groups, sections 3-5 go to draft-2 whole (size: this file was 38841 bytes before the round).

## 0. Contradictions in the brief, answered here

1. RF5 and RF11 change one C3-7 sentence: RF5b carries both; RF11 cites it.
2. RF8 "`runs`/`results` name the test row (`from`)": drafted on `results` and `probes` (V3 F3's fix); a `from` on `runs` would stale the run and leave its artifact unreferenced for X3.
3. RF11 says "item states told through `ask.py`". No `questions.yaml` form carried a message that asks nothing. Ruling Q1 (a): a new form `notice` (RF27, RF28).
4. RF10 says "a shared place by her word or found practice". Frame 2g keeps a place outside the granted roots as the person's word. Drafted: a found practice sets a place only inside the granted roots, and outside them only her word does (`person_outside_roots`, as `docs_place`). RF10g carries this into the C3-6 `stand` row (ruling Q2 (a)), RF30 into A10 (3).
5. RF3 asks for one clause in C4-1 edges. C4-1 `stopped` limits the check to "after a cut or pause". The edges clause therefore makes every end with no `cut` event and no return count as a cut, so no third clause is needed.
6. RF11 asks for X5 at the delivery launch's exit, but C4-5 refused every publication command (V4 F2's write half). The hook road is a choice the critic left to the Lead: drafted (b), fork Q3.

## 1. Scope, invariants, checks, variety

The permission row has one home (frame 2a `permissions`, writer `ask.py`) and one reader (`record.permitted`, C3-1). The hook, X5, `delivery.permission`, A2, A10, A12, A35, the `.bin` doors and C4-3 name it (RF1, RF20, RF21). The leave question is form `critical`, cause `outward_permission`, with `permits`; G6.P asks one per outward destination (RF25). Every relaunch with no cut event takes the saved-story resume check (RF3), and the check, like the first launch after a stop's answer, names A37 L6's re-read (RF4). After G6.P, one delivery launch writes (RF11), the hook letting publication commands through only there (RF17), and the states are told by a `notice` or `delivery_blocked` entries (RF27). Every other item is one clause in its card's own place.

Variety walk (frame section 1):
- axis 3: touched (RF8, RF13). For any runner, `results.from` comes from `links` (a data join, no runner read). Her verdict on a manual run counts by the `pending` row her question holds, whatever tool ran it.
- axis 5: touched (RF4). Any source route: the re-read is A37 L6's, by the route that first read it.
- axis 6: touched (RF1, RF5, RF11, RF17). Any destination: a `publish` row's `target` is the `delivery` row's `target` (a `delivery-targets.yaml` row id). The hook reads no tracker's command syntax (AR-1); X5 matches targets from the `delivery` rows. `not_sent` exists for every destination. With no outward item (`md`, a project place, comparison, night) there is no delivery launch.
- axis 7: touched (RF9, RF10, RF14). `lease_place` is a key field with default `<work_root>`. An unreadable value takes the BUSY road (nothing launched, printed, `stand_busy` after `stand_wait_s`). A holder on another host cannot be checked and is kept. An unidentified build on route `none` is asked at first need.
- axis 8: touched (RF2). On an unknown host, START.md names `--route none`.
- axis 9: touched (RF1, RF9, RF11). New: form `notice` (no options, no class) and cause row `outward_permission` (class `outward_write`). Reused: the build question at first need. No new class.
- axis 11: touched (RF10). Groups in two work roots, or on two hosts, that name one lease place share one lease.
- axis 13: held. A first story has no `permissions` rows, so an outward write asks, as today. No `lease_place` means `<work_root>`, as today. A `results` row written before RF8 has no `from` and never stales (residual named).
- axes 1, 2, 4, 10, 12: variety: none -- no language, surface, readiness, document language or craft axis is read.
- narrows (drafted, not forks): RF8 narrows G6.2 (a result of a superseded test no longer counts). RF14 narrows a "fix confirmed" on an unidentified build to "not yet possible" (judgment). RF10 makes runs in two work roots that name one place wait for each other. RF17 narrows publication commands to the delivery launch.

Invariants touched, with their change checks (DoD):
- Frame 2a ONE writer and RULES One action ("one artifact, one writer"; "a fact with a reader function is read only through it"). Check: `permissions` is written only by `ask.py` (RF1c, RF1h, RF1o) and read only through `record.permitted` (RF1i, RF1l, RF1s, RF1t, RF1w, RF17, RF21).
- AR-29 and RULES Contracts ("a detector never reads wording"). Check: no New lets code derive a scope from words or a destination from a command. `permits` is the performer's literal scope, and her `allow` confirms it (RF1o, RF1x); the hook reads no target from a command (RF17).
- P13 and RULES Refusals ("a ban names its door"). Check: the door of the hook, of A2, A12 and of the `.bin` exits names `ask.py ask` with `permits`, a command the refused role holds (RF1s, RF1t, RF17, RF20-RF21b).
- RULES Continuity, first bullet. Check: every launch end with no cut event resumes through the check (RF3, RF3b), the check and the first launch after a stop's answer name A37 L6 (RF4), and an unidentified build with no due stop is asked at first need (RF9).
- RULES Continuity, "Every field read has a producer". Check against this producer table: `permissions` <- `ask.py` (C4-3 owns); `permitted` <- `record.py` (C3-1); `permits` <- the performer through `ask.py ask`, `closed` <- `ask.py` (`questions.yaml`, C4-3; schema C3-1); the G6.P `publish` entries <- `ask.py ask --form approve` (C4-3); `results.from` <- `run_tests.py` (C4-4); `probes.from` <- `critic.py` (C4-2); `not_sent` and the pre-send `unknown` row <- the delivering performer through `record.py` (schema C3-1); the delivery launch and `FACTORY_KIND=delivery` <- `run_stage.py` (C4-1), its kind row <- `launches.yaml` (A1); the hook's journaled allow <- `outward_write.py` through `journal.py` (C4-5); `stand.lease_place` <- `knowledge.py` (key row C3-6; `stand.py` writes the lease file and its `host`, A29 owns); the her-verdict `results` row <- the asking stage's performer through `record.py revise` (C3-3 counts it).
- RULES Delivery ("a bug that goes outward waits for the person's permission"; "nothing shown as delivered unless confirmed"). Check: every outward write happens in the delivery launch under a live row asked at G6.P, every state is told, a send leaves an `unknown` row first (RF11, RF5b, RF25, RF26).
- RULES Continuity ("a person's word ... void once they move"). Check: her verdict binds to the `pending` row and its run (RF13); a permission reads as of the write (RF1i).
- RULES Universality, the two questions: see Universality below.
- `python -B forge/tools/refs.py check` stays green after apply (no `### <id> ` heading changes).

Checks (owner, class): `permitted` in hook and X5, writer gate, shared lease, the delivery-launch hook road, delivery X5: data, safety (P13); `permits` scope: judgment (P27), her `allow`: intent; G6.2 over `results.from` and her bound verdict: data, xref (her word: intent); `not_sent`, `closed`: data, shape; resume on every road: data, xref, the re-read judgment; RF6, RF12, RF14: judgment (G3/G4/G6 critics, P27).

Direction of error and adversarial inputs (`ask.py` now opens writes, `result_per_obligation` takes her answer, `run_stage.py` launches after G6.P, the hook opens publication commands in one launch):
- Permissions: errs toward closed. Inert: a performer `add` (refused); `allow` under a launch env (C4-3 K7); free words (no row); a `..` path (resolved); a question for another file citing an earlier answer (identity includes `permits`, RF22). Residual: a `permits` wider than her words becomes hers by `allow` (the question shows it, the critic reads it).
- Delivery-launch hook road: errs toward open inside that launch only. A publication command to a destination with no live row is allowed while any `publish` row of the story is live; X5 at the return finds its `delivery` row unpermitted (residual named: the write is already made; a write with no `delivery` row is caught only by the critic and the report). Outside the delivery launch: refused.
- Her verdict on a run: errs toward open. Her answer to a question holding another row, a revoked answer, or a performer-written answer never counts.
- Delivery launch: errs toward not sent. An item with no live row becomes `not_sent`. A death mid-send leaves the pre-send `unknown` row, re-checked before any retry.
- Lease across roots: errs toward waiting. An unreadable place blocks the stand (BUSY road, `stand_busy` after `stand_wait_s`); a holder or lock of another host is kept until her release (residual: two places for one stand still give two leases).

Universality: only A29's `project differs:` changes (RF10f); every other touched card's two lines stay true. RF1: her leave's scope is her word made literal; free agent: no (cost: one restating question for unprompted words). RF11: a free agent also publishes after her yes; with RF25 the factory now asks the leave in the G6.P message and publishes too, so the claim holds. C2-6, A19, `not_sent`, `from`, `notice`: n/a -- package-internal (И). RF6: a project norm against W-214 -> a question with the reason.

Readers. The Lead's list (brief, `dispatch.py context --all --owns`, HEAD b7dedf4e), answered:
- frame, part2b, part4, part4-2, part8, part10 -> `forge/board/plan.json`: unchanged (no card id or title changes). `forge/refs.json`: unchanged (ids and files kept).
- part3, part3b, part5 -> `forge/board/plan.json`: unchanged, same reason.
- Readers of the new names inside the spec: `permissions` -> X5, C4-5 hook, C3-1, C3-7, A2, A10, A12, A35, C4-3, `.bin` doors (all changed in RF1/RF17-RF21b); `permits` -> `ask.py`, the critic, A28 (c) identity (RF22); `closed`/`notice` -> C3-5 Open questions (RF36), C4-1 `at_stop` (RF11b); lease liveness in part8 -> A29 (a) LIVENESS (local pid, unchanged), (b) and S2/S4 "proven gone" (bounded by RF10: another host is never proven gone), L2 (RF10d).
- Blind spots:
  - Grep `forge2-light-factory-spec` (-i) over the repo less `forge/specs/**` gives plan.json 97, refs.json 14, owner-words 14 and logs/journal 22 (both RECORDS), and README.md 1 (outside READER_ROOTS). This is the positive control (r1 count, not re-run).
  - New names `lease_place|not_sent|stand-lease|record\.permitted` (-i) give 11 hits in 6 files, all under `forge/specs/` (RECORDS; r1 count). No live reader.
  - Transitive readers: `dispatch.py context` and `refs.py` read ids only.
  - Built path or name: none built (`factory/` holds only RULES.md and data).
  - Pinned values changed: the door "permission row from the person" (part3b 1, part4 1: RF1s, RF1t); "a person's permission row" (frame 1, part3 1: RF1f, RF1l); "two leases" (part8 2: RF10e, RF10f); "the person's permission naming the file" (frame 1, part3b 1, part5 1: RF20-RF20c); "scoped human permission" (part4-2 2: RF21, RF21b); "the craft page index" (part3b 1: RF31).
  - Prose out of scope: drafts and reviews are history. Part8's own readers list (section 6, naming `<work_root>/stand-lease.json`) is that draft's trail: unchanged, named under similar.
  - Stale base: see the base line.
- Future factory files change in their cards' builds: `record-schema.yaml`, `questions.yaml`, `knowledge-keys.yaml`, `outward_write.py`, `run_stage.py`, `run_tests.py`, `critic.py`, `launches.yaml`, `craft-pages.yaml` (producer table above). "Delivering performer" (V4: 7 hits) resolves to C4-1 `at_stop` through RF11d.

## 2. Passages

### RF1 -- one permission section, one writer, one reader (V1 F1; O3 write half)

**RF1** frame, 2a Sections. Old: «`questions`, `passes`, `reason_verdicts`» New: «`questions`, `passes`, `permissions`, `reason_verdicts`»

**RF1b** frame, 2a typed fields. Old: «pass: `rule`, `rows`, `words`, `speaker`, `stop`.» New: «pass: `rule`, `rows`, `words`, `speaker`, `stop`. permission (writer `ask.py` only, from a trusted live answer, C4-3): `action` (`write|publish|branch_switch`), `paths` (literal paths resolved as A2 resolves them; an entry ending in `/` holds the paths under it) or `target` (`publish`: the `delivery` row's `target`, a `delivery-targets.yaml` row id, C3-7; `branch_switch`: a named working tree and branch), `story`, `question` (the answer it came from), `words` (verbatim), `speaker`; the scope is the performer's judgment in the question (`permits`), never derived from words by code (AR-29); revoked like a pass, history kept (C4-3); read only through `record.permitted` (C3-1).»

**RF1c** frame, 2a ONE writer. Old: «It takes `passes` only from `ask.py`» New: «It takes `permissions` only from `ask.py` (a trusted live human answer choosing its question's `allow` option; C4-3), `passes` only from `ask.py`»

**RF1d** frame, 2a ONE writer. Old: «In `mode: comparison|night` it refuses `passes` and outward permission rows» New: «In `mode: comparison|night` it refuses `passes` and `permissions` rows»

**RF1e** frame, 2e OUTWARD. Old: «Permission: a person's row, never in `mode: comparison|night`.» New: «Permission: a live `permissions` row (2a), written by `ask.py` from her answer, never in `mode: comparison|night`.»

**RF1f** frame, section 3 X5. Old: «| X5 | nothing outward (2e) without a person's permission row |» New: «| X5 | nothing outward (2e) without a live `permissions` row (2a) covering it |»

**RF1g** part3, C3-1 Delivers `delivery`. Old: «`permission` (the X5 permission row of an outward write)» New: «`permission` (the id of the live `permissions` row, frame 2a, that `permitted` returned for this item's outward write)»

**RF1h** part3, C3-1 writer-bound sections. Old: «`passes` only through `ask.py`'s call naming a question whose answer row is tool-written;» New: «`passes` only through `ask.py`'s call naming a question whose answer row is tool-written; `permissions` (prefix `PRM`) likewise, only from an answer choosing its question's `allow` option (C4-3);»

**RF1i** part3, C3-1 CLI (apply after RF1m). Insert after: «Library `load(path)`: the one reader every tool imports (AR-13).» New: « Library `permitted(story, action, path=None, target=None, at=None)`: the one reader of `permissions` -- the id of the latest row of that story live at `at` (a record `seq`: written at or before it, not staled before it; default the latest `seq`) whose `action` matches and whose `paths` hold the path byte for byte after resolving `..` and links (an entry ending in `/` holds the paths under it), or whose `target` equals the target; else `none`; it reads no `words` (AR-29); readers the `outward_write` hook (C4-5; `at` the latest `seq`, journaled with its allow), X5's `outward_permitted` (C3-3; `at` the `delivery` row's own `seq`, or the `seq` the hook journaled for a path write), a `delivery` row's `permission`; a write made under a row revoked later keeps it (C4-3).»

**RF1j** part3, C3-1 refusal text. Old: «In `mode: comparison|night` a `passes` or outward-permission row:» New: «In `mode: comparison|night` a `passes` or `permissions` row:»

**RF1k** part3, C3-1 keys. Insert after: «K13 `delivery` rows for three items of one target (`confirmed` with receipt, `unknown` with attempt, `refused` with why) accepted, a `state` outside its enum refused.» New: « K14 a performer `add` of a `permissions` row refused with its door; `permitted` returns the live row for its exact path, `none` for a sibling path, a stale row or a `..` path resolving outside it; a path under an entry ending in `/` matched; a row revoked after a `delivery` row's `seq` still returned `at` that `seq`.»

**RF1l** part3, C3-3 table X5. Old: «| X5 | exit (hook `outward_write` mid-stage, C4-5) | a person's permission row |» New: «| X5 | exit (hook `outward_write` mid-stage, C4-5) | a live `permissions` row covering the write (frame 2a; `ask.py` from her answer, C4-3), found by `record.permitted` (C3-1) |»

**RF1m** part3, C3-3 predicates (apply before RF1i). Old: «`outward_permitted`» New: «`outward_permitted` (each outward write, by A2's scope, needs a `permissions` row `action: write` for its path, and each `delivery` row to an outward target one `action: publish` for its `target`, each live as of the write by `record.permitted`, C3-1)»

**RF1n** part3, C3-7 Delivers. Old: «`permission` for an outward write;» New: «`permission` for an outward write (the `permissions` row id by `record.permitted`, C3-1);»

**RF1o** part3b, C4-3 Delivers. Insert after: «a person's verdict on a routed `other` reason -> `reason_verdicts` row (N7).» New: « PERMISSIONS (frame 2a): `ask.py` is the only writer of `permissions`. A question for leave to write or publish is form `critical` with cause row `outward_permission` (owner `person`, no ways, class `outward_write`; fixed options `allow` and `go_on_without` -- "do not write it: it stays local, named in the report", on a `publish` entry each item of that target `not_sent` with `why` her answer id, C3-1) and carries `permits` (role-written: `action`, `paths` or `target` -- the literal scope the performer reads in the work or in her words, its judgment, AR-29, shown in the question and read by the critic; a `publish` target is the `delivery` row's `target`, C3-7); her tool-written answer choosing `allow` (`--option allow`, or a reply that is its label alone; the conductor never classes free words into it) makes `ask.py` write one `permissions` row: `action`, `paths` or `target` from `permits`, `story`, `question`, `words`, `speaker`; any other answer writes none. Her unprompted words granting a write (A10 edges) are confirmed by one such question restating them, as a waiver said in free words is confirmed, never a row from the words. A permission needs no refused step (unlike a pass) and opens only its scope. Never in `mode: comparison|night`.»

**RF1p** part3b, C4-3 revocation. Old: «on the pass's question or on a question `about: pass:<id>`» New: «on the pass's or permission's question or on a question `about: pass:<id>` or `about: permission:<id>`»

**RF1q** part3b, C4-3 revocation. Old: «`ask.py` stales the pass row» New: «`ask.py` stales the pass or `permissions` row»

**RF1r** part3b, C4-3 revocation. Old: «an outward write the pass allowed» New: «an outward write a revoked `permissions` row allowed (one already made keeps it: `permitted` reads as of the write, C3-1, and the report names the revocation)»

**RF1s** part3b, C4-5 keys. Old: «K2 a write outside `repositories` + `work_root` refused with door "permission row from the person" (none in comparison/night);» New: «K2 a write outside `repositories` + `work_root` refused with door "ask the person for this write (`ask.py ask` with `permits`, C4-3)"; allowed when `record.permitted` (C3-1) returns a live `permissions` row for that exact path, the row id and `seq` journaled with the allow (none in comparison/night);»

**RF1t** part4, A2 Delivers door. Old: «Refused: door "permission row from the person".» New: «Refused: door "ask the person for this write (`ask.py ask` with `permits`, C4-3)"; a live `permissions` row for the path (frame 2a, by `record.permitted`, C3-1) allows it.»

**RF1u** part4, A2 inline tests. Old: «one question to the person (a permission row for that file)» New: «one question to the person (`permits` naming that file; her `allow` writes a `permissions` row, C4-3)»

**RF1v** part4, A2 edges. Old: «in live work a scoped human permission recorded by C4-3 opens only the named action and files;» New: «in live work a live `permissions` row (frame 2a, C4-3) opens only its `action` and `paths`, matched by `record.permitted` (C3-1);»

**RF1w** part4-2, A10 Delivers (4). Old: «The hook and X5 accept a matching live human decision recorded through C4-3 for the named write;» New: «The hook and X5 accept only a live `permissions` row (frame 2a; written by `ask.py` from her answer, C4-3) covering the named write, read through `record.permitted` (C3-1);»

**RF1x** part4-2, A10 edges. Old: «the person's clear unprompted words in live chat -> the interactive road records them verbatim with their scope; clarify when the intended action or scope is ambiguous;» New: «the person's clear unprompted words in live chat granting a write -> confirmed by one question with `permits` restating them as literal paths or a named destination, as C4-3 confirms a waiver said in free words; her `allow`, written by the session through `ask.py answer`, writes the `permissions` row with her words verbatim; never a row from the words alone;»

**RF1y** part10, A35 Delivers. Old: «the person's word names the switch (a scoped permission row, C4-3)» New: «the person's word names the switch (a `permissions` row `action: branch_switch`, `target` the working tree and branch, C4-3)»

**RF1z** part3b, C4-3 keys. Insert after: «K17 G3.P `approve` plus two `critical` entries in one batch -> three question rows, one message, one `docs_given` event.» New: « K18 a `critical` `outward_permission` question with `permits` (`write`, `ci/nightly.yml`) answered `allow` by the session -> one `permissions` row with that path, her words and the question id; the same answer under a launch env refused (K7); free words "yes, go" -> no row; unprompted words -> one question restating them; a revocation stales the row, history kept; comparison -> no `allow` option. K19 a `notice` -> one message, one question row `closed: shown`, no options, no answer awaited, absent from Open questions; a `notice` batch with an option -> refused. K20 G6.P with three items to `jira-qa` and none live -> the batch carries one `outward_permission` entry (`publish`, `jira-qa`); `allow` -> one `permissions` row before the delivery launch; `go_on_without` -> the three items `not_sent`, `why` that answer.»

test: C3-1 K14 (RF1k), C4-3 K18-K20 (RF1z), C4-5 K2 changed (RF1s).

### RF2 -- START.md names the three starts (V1 F2)

**RF2** part4-2, A19 Delivers. Old: «START.md also names `run_stage.py start --chat-language` (A5).» New: «START.md also names `run_stage.py start --chat-language` (A5) and the three starts of C4-1: `start --route story` for a story; `start --route story --stage <entry>` when material for a later stage is supplied (cases, tests, a run); `start --route none` when no route, host profile or capability fits.»

**RF2b** part4-2, A19 keys. Old: «K1 START.md names the check, the question with costs, the agent-led fallback and the AR-16 exception» New: «K1 START.md names the check, the question with costs, the agent-led fallback, the AR-16 exception and the three starts»

test: A19 K1 changed (RF2b).

### RF3 -- every end with no cut event relaunches through the resume check (V2 F1)

**RF3** part8, A29 (a) LIVENESS. Old: «the work ready again as a relaunch whose block says "previous launch died at <ts>"; written rows kept (A1);» New: «the work ready again as a relaunch whose block says "previous launch died at <ts>"; written rows kept (A1); that relaunch, and the one after `claim_broken: stale` or `claim_broken: released`, first takes C4-1's saved-story resume check (`stopped`), as A1's first cut does;»

**RF3b** part3b, C4-1 edges. Old: «host launch error or timeout -> `no_move` with the error text;» New: «host launch error or timeout -> `no_move` with the error text; a launch that ended with no `cut` event and no return (A29 (a) `claim_broken` gone, stale or released; a host launch error or timeout) is resumed as after a cut: its relaunch first takes the resume check of `stopped`;»

**RF3c** part8, A29 keys. Old: «K3 a claim whose `next` and child are dead -> broken, the relaunch block line;» New: «K3 a claim whose `next` and child are dead -> broken, the relaunch block line, and the relaunch takes C4-1's resume check first (greens on 42, the stand now on 43 -> they open, their checks relaunched);»

test: A29 K3 changed (RF3c).

### RF4 -- a resume, and the first launch after a stop's answer, re-read the sources by A37 L6 (V2 F2)

**RF4** part3b, C4-1 `stopped`. Old: «Reuse applicable results, stale only affected dependents and reopen understanding when the goal or overall scope changes.» New: «The block of a resume's relaunch, and of the first launch after a stop's answer (at G1.P, G3.P or G5.P: the producer's relaunch or the next stage's launch, time having passed), whatever stage it launches, carries A37 L6's re-read by reference (the `requirements` page line, anchor `re-read the sources`) as its first step, before any reuse. Reuse applicable results, stale only affected dependents and reopen understanding when the goal or overall scope changes.»

**RF4b** part3b, C4-1 keys. Insert after: «K11 `docs_given` holds the `knowledge_given:` ids.» New: « K12 a resume at `tests` whose ticket changed REQ-3 since its saved copy -> the relaunch block carries the A37 L6 line; the re-read yields one `critical` question; checks on REQ-3 wait on it, the rest goes on; G3.P answered two days later -> the first `tests` launch carries the same line.»

test: C4-1 K12 (RF4b).

### RF5 -- an item never sent has a state (V2 F3)

**RF5** part3, C3-1 `delivery`. Old: «`state: written|confirmed|unknown|refused`» New: «`state: written|confirmed|unknown|refused|not_sent`»

**RF5a** part3, C3-1 `delivery`. Old: «`refused`: with `why`, the destination's answer;» New: «`refused`: with `why`, the destination's answer; `not_sent`: no attempt, with `why` naming what closed the destination first -- her answer id, a check's `runs` row, or no live `permissions` row at the delivery launch (C4-1 `at_stop`);»

**RF5b** part3, C3-7 edges (also RF11). Old: «The report gives each item its destination and state, receipt or reason.» New: «The report gives each item its destination and state, receipt or reason (`not_sent` with its why among them); the states are those the delivery launch after G6.P left (C4-1 `at_stop`), told to the person through `ask.py` (a `notice`, or a `delivery_blocked` entry per `refused` item, C4-3); the approved report claims no state before that launch.»

**RF5c** part3, C3-7 Receipts. Old: «closed by the destination (no rights, rejected) -> `refused` with its answer;» New: «closed by the destination (no rights, rejected) -> `refused` with its answer; never attempted (closed by her word, found unreachable by a check, or no live `permissions` row) -> `not_sent` with its why;»

**RF5d** part3b, C4-8 edges. Old: «destination unreachable -> the preview kept, the item undelivered with its reason, the work goes on;» New: «destination unreachable, or closed before any attempt (her word, no `permissions` row) -> the preview kept, a `delivery` row `state: not_sent` with its `why`, no attempt, the work goes on;»

**RF5e** part3b, C4-8 keys. Insert after: «K4 stale and superseded rows never delivered.» New: « K5 her word "the case manager is read-only for you" -> that item's `delivery` row `not_sent`, `why` her answer id, no attempt; the report line names it.»

test: C4-8 K5 (RF5e); C3-1 K13's enum check reads the grown enum.

### RF6 -- a home for W-214 (V3 F1)

**RF6** part10, A32 L4. Old: «every Then observable with an oracle grounded in the requirements (P20).» New: «every Then observable with an oracle grounded in the requirements (P20). What the product shows a person is shown to be read: a shown message the person cannot read and act on (gone before it can be read) is a defect even when the same facts are available elsewhere; what nobody needs to read belongs in a log (W-214).»

test: none -- judgment text (P27), read by `plan` and the G3 critic; witness the RF7 manual-pass set.

### RF7 -- the carrier of the craft acceptance examples (V3 F2)

**RF7** part2b, C2-6 Delivers. Old: «a fixture product with three planted bug roots (manual-pass/exploration).» New: «a fixture product with three planted bug roots (manual-pass/exploration); a parametrised test diff in four variants -- clean, one wrong parameter, two independent violations, a failed prerequisite (test-code; W-221); a message shown three seconds after a failed operation, a variant with the same facts on another screen, and a clean control whose message stays until closed (manual-pass; W-214).»

**RF7b** part10, A33 head. Old: «controls from the craft acceptance examples.» New: «controls of C2-6's parametrised test-code set (W-221).»

test: none -- sets are data under C2-6 K1-K6; witnesses C2-7 and C4-7.

### RF8 -- a revised test's results and probes stale (V3 F3)

**RF8** part3b, C4-4 Delivers. Old: «`runs` row (`artifact: <run-id>`, `reports`, `rerun_of` when given) + `results` per linked obligation» New: «`runs` row (`artifact: <run-id>`, `reports`, `rerun_of` when given) + `results` per linked obligation (`from`: its `runs` row and each live `tests` row `links` ties to that obligation, narrowed to `--tests` when given, so a revised test stales its results, frame 2a Derived)»

**RF8b** part3b, C4-4 keys. Insert after: «the critic's `revise` row closes a pending one.» New: « K14 a `results` row's `from` names its `runs` row and the linked `tests` rows; TS-1 revised to TS-2 with no new run -> TS-1's results stale, G6.2 counts none for that obligation (C3-3), its debt open.»

**RF8c** part3b, C4-2 Probe. Old: «`probes` row: test, what broken, `failed|survived|impossible`, run id, restore hash.» New: «`probes` row: test, what broken, `failed|survived|impossible`, run id, restore hash, `from` its `tests` row (a revised test's probe stales; G4.5 sees the new row unprobed).»

**RF8d** part3b, C4-2 keys. Insert after: «a file the run named but no tool kept -> not read.» New: « K9 a probe row's `from` names its `tests` row; that row revised -> the probe stale, G4.5 unmet for the new row.»

**RF8e** part3, C3-3 predicates. Old: «`result_per_obligation` (each row's build read by A9's build rule;» New: «`result_per_obligation` (each row's build read by A9's build rule; a result whose `from` names a superseded or stale `tests` row is stale by frame 2a Derived and never counts, C4-4;»

test: C4-4 K14 (RF8b), C4-2 K9 (RF8d).

### RF9 -- an unidentified build with no due stop is asked at first need (V3 F4)

**RF9** part3b, C4-1 `stopped`. Old: «and the person is asked at the next stop that is due whether the build is the one the saved results name (C4-3: confirmation of a current input);» New: «and the person is asked at the next stop that is due whether the build is the one the saved results name (C4-3: confirmation of a current input); with no stop due (route `none`, or the next due stop past the dependent work) she is asked at first need through `ask.py`, for the dependent checks only, independent work going on;»

**RF9b** part3b, C4-1 keys. Old: «the rows open "build not identified", her word asked at the next due stop;» New: «the rows open "build not identified", her word asked at the next due stop, or at first need through `ask.py` when none is due (route `none`), the independent work going on;»

**RF9c** part3b, C4-3. Old: «Outside those stops, ask for a decision only where intent, risk or permission remains open.» New: «Outside those stops, ask for a decision only where intent, risk or permission remains open, or a current input (a build a check depends on) that other sources cannot establish and no due stop will ask in time.»

test: C4-1 keys, resume line changed (RF9b).

### RF10, RF11 -- in `forge/specs/20261208-rewalk-fixes-draft-2.md` (moved whole in r2)

### RF12 -- the manual pass records its steps (V4 F3)

**RF12** part3, C3-5 table `manual_pass_report`. Old: «per case: expectation verbatim, how it was + source or "not recorded in requirements", what the agent saw, outcome,» New: «per case: expectation verbatim, how it was + source or "not recorded in requirements", the steps as performed, in order, from a stated start (build, account, data and screen it began from), each observation tied to its step (a tool's trace or action log linked where one exists), what the agent saw, outcome,»

test: C3-5 test row "default forms hold every table item" (unchanged) covers it; siblings A20 and C2-4 in draft-2 (RF33, RF34).

### RF13 -- a person's verdict closes a pending run (V4 F4)

**RF13** part3, C3-3 predicates. Old: «a `results` row superseding it counts only when its `by` matches a `critic.py` launch event (N6; C4-2's `record.py revise`) or it rests on its own tool evidence (C4-4 `capture`);» New: «a `results` row superseding it counts only when its `by` matches a `critic.py` launch event (N6; C4-2's `record.py revise`), or it rests on its own tool evidence (C4-4 `capture`), or its `from` names a trusted live answer (C4-3: tool-written, speaker `person`, not revoked) to a question whose `holds` names that `pending` row (so that run's `attempt` and build, A9), and also the `pending` row's own `from` (a revised test stales it too, frame 2a) -- her verdict on what the run showed, the evidence kept beside it; it is not `person_confirmed`, which confirms a build (A9);»

**RF13b** part5, A25 first bullet. Old: «- Before implementation, settle how execution and a human verdict link to an attempt and build using the [replay acceptance](reports/20261128-factory-manual-review.md#параллельные-прогоны-и-повтор-ручных-проверок). This applies to the late-phase replay described below.» New: «- A human verdict on an executed run links to its attempt and build by C3-3 `result_per_obligation`: a `results` row closing a `pending` counts when its `from` names a trusted live answer (C4-3) to a question whose `holds` names that `pending` row, and that row's own `from`; another attempt or build needs her word again. This applies to the late-phase replay described below.»

**RF13c** part3, C3-3 test. Old: «`pending` {no result, closed by a critic-launch revise, a performer row not counted}» New: «`pending` {no result, closed by a critic-launch revise, a performer row not counted, closed by a row naming her trusted answer to a question holding that `pending` row, that row stale when its test is revised, her answer to a question holding another row, a revoked one or a performer-written one not counted}»

test: C3-3 test row changed (RF13c).

### RF14 -- verifying a filed bug's fix (V4 F5)

**RF14** part2b, C2-5 Delivers. Old: «whatever the form it carries steps, expectation and source, fact, evidence and repro (G5.3).» New: «whatever the form it carries steps, expectation and source, fact, evidence and repro (G5.3). Verifying a filed bug's fix (its ticket supplied on `--route none` or a direct `tests` entry, C3-2): the ticket's text is the state before the fix; the expectation comes from the requirement source (P20); outcomes confirmed / same bug / another defect / not yet possible -- a green on a build not identified (A9), or with the original failure unestablished (no supplied evidence of it, no red on an old-build variant), is "not yet possible"; the build is asked per A9's opening when identity matters; judged at G6.C (AR-29). The page's `craft-pages.yaml` row (C2-1) has the `title` "Bug: write one; verify a filed bug's fix", so the route `none` page index (C4-1) and the `craft_ref` pointer line (A28) lead to it by purpose.»

test: none -- craft text (C2-5 `test: none`); judged at G6.C.

Sections 3 (forks), 4 (small choices closed) and 5 (trail): in `forge/specs/20261208-rewalk-fixes-draft-2.md`.
