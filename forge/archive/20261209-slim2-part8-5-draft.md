# Slimming pass 2 -- passages for part 8 and part 5 (t-9875JGZ, designer, 09.12.2026)

source: `forge/specs/20261209-slimming-pass-2-rulings.md` sections 1, 3 (D-54HOU, D-55HOU; W-419HOU); every New comes from them. Each Old is exact and once in its file at HEAD (Grep, section 9). File names in passages:
- part 8 = `forge/specs/20261126-forge2-light-factory-spec-part8.md`
- part 5 = `forge/specs/20261125-forge2-light-factory-spec-part5.md`
A New «» deletes the Old; "(line)" = the Old is a whole line, deleted with its newline.

- designer: this file. manifest-skip: builder cards -- a passage draft.
- variety: none -- no axis gains a value; axis 7 loses `stand.reset_timeout_s` (P2D-7).
- project differs: a long reset -> the launch's own caps (A1) (P2D-34, 59); a huge script -> copied whole (P2D-88); else package-internal.
- free agent: no -- it reads her words, asks when stuck, resets the stand itself, keeps a copy of its script; so does the factory now.
- checks (all data): A28 ways-out (presence), A30 warns (advice) removed; A29 state (safety) -> `known | unknown`; A25 re-hash (safety) gone with the reference. None added.

## 1. Part 8

**P2D-1** part 8, section 1 invariants. Old: «A28's ways out sit in `questions.yaml`, cited on the pages;» New: «A28's causes sit in `questions.yaml` as labels, cited on the pages;»

**P2D-2** part 8, section 1 invariants. Old: «(a `tried` entry per way exists; a follow-up names what is unsettled;» New: «(a follow-up names what is unsettled;»

**P2D-3** part 8, section 1 checks (line). Old: «| a factory-cause question carries a `tried` entry per way out of its cause | A28 (`ask.py`) | data | presence |» New: «»

**P2D-4** part 8, section 1 checks. Old: «| an answered blocking question yields a move `caused_by` it or a follow-up, else the conductor |» New: «| an answered blocking question yields a move `caused_by` it or a follow-up; free words with no class go verbatim to the asking stage's performer; any other no move is the `dead_end` question |»

**P2D-5** part 8, section 1 checks. Old: «an unknown stand state blocks a stand launch until reset or her word; a dead holder, a dead resetter or a stand claim broken as process gone marks the state unknown first; the reset runs with no lock held |» New: «an unknown unit is taken by the next stand launch as its SOLE holder until its `stand.py reset` exits 0 or her word (no reset command -> `stand_unknown`); a dead holder or a stand claim broken as process gone marks the state unknown first |»

**P2D-6** part 8, section 1 checks (line). Old: «| story spend and full wall warn lines (no stop) | A30 | data | presence (advice) |» New: «»

**P2D-7** part 8, section 1 variety. Old: «`stand.sharing`, `stand.reset`, `stand.reset_timeout_s`, `stand.name`» New: «`stand.sharing`, `stand.reset`, `stand.name`»

**P2D-8** part 8, section 1 variety. Old: «`critical` causes with ways out, follow-ups (A28)» New: «`critical` causes as labels, follow-ups (A28)»

**P2D-9** part 8, A28 amends. Old: «conductor on an unclassed answer;» New: «an unclassed answer verbatim to the asking stage's performer (D-54HOU (1));»

**P2D-10** part 8, A28 amends. Old: «the identity and ways-out refusals;» New: «the identity refusal;»

**P2D-11** part 8, A28 amends. Old: «form `conductor` cause `no_move`;» New: «form `dead_end` cause `no_move` (D-54HOU (2));»

**P2D-12** part 8, A28 (a). Old: «form `critical` or `conductor`, or naming rows in `holds`» New: «form `critical` or `dead_end`, or naming rows in `holds`»

**P2D-13** part 8, A28 (a). Old: «Neither (free words with no V4 class; an option whose effect is already in place) -> the conductor seam (C4-1) with the question and the answer verbatim; the conductor moves the target or writes the follow-up.» New: «Neither: free words with no V4 class -> given verbatim to the performer of the stage that asked, relaunched once, which classes them by the `questions` page and writes one `decisions` row `by: <its stage>` (C4-1; D-54HOU (1)); an option whose effect is already in place -> a `no_move`: `stopped` with the `dead_end` question (C4-1; D-54HOU (2)).»

**P2D-14** part 8, A28 (a) FOLLOW-UP LIMIT. Old: «the conductor's word never reopens it;» New: «the `decisions` row of the performer that received her words never reopens it;»

**P2D-15** part 8, A28 (b). Old: «(b) FACTORY-OWNED FIRST (F141 (a)). `questions.yaml` `critical` gains `causes` rows: `id`, `owner` (`factory|product|person|environment`; FR-3 carried), `ways_out` (ids), `options`. Factory rows: `source_unreadable` (ways `routes` -- relevant authorized alternatives under P5, with a reason for inapplicable routes -- and `rerun` when useful); `tool_error` (a factory tool exit 2 or crash, a host launch error; ways `rerun` once, `relaunch`, `conductor`); `factory_refusal` (a debt the performer reports as wrong, or the next refusal of the same debt after `refusal_relaunch_max` relaunches; ways `relaunch`, `conductor`); `cut` (A1's 3rd rung; ways `relaunch`, `conductor`); `other` (owner unknown, no ways: the free word of ruling Д -- a cause id not in the table is asked under `other`, the given id kept as words, printed `cause <id> not in the table: asked as other`; never refused). Form `conductor`: owner factory, way `conductor` twice (C4-1 K5). `ask.py ask --form critical --cause <id> --tried "<way>: <what happened>"...` refuses when a way of the cause has no entry: `refused: cause <id> owes what was tried: <ways>; door: try them, or --tried "<way>: not possible -- <why>"`; the message shows `tried` first.» New: «(b) FACTORY-OWNED FIRST (F141 (b): "try before asking" is the `questions` page's rule, judged where a critic reads the stage; D-54HOU (5)). `questions.yaml` `critical` gains `causes` rows, labels: `id`, `owner` (`factory|product|person|environment`; FR-3 carried), `options`. Factory rows: `source_unreadable` (trying the relevant authorized alternatives is the performer's, P5); `tool_error` (a factory tool exit 2 or crash); `factory_refusal` (a debt the performer reports as wrong; still refused after the last allowed relaunch -> the `dead_end` question, D-54HOU (2)); `cut` (a label kept; A1's 2nd cut on the same set is the `dead_end` question, D-54HOU (2)); `other` (owner unknown: the free word of ruling Д -- a cause id not in the table is asked under `other`, the given id kept as words, printed `cause <id> not in the table: asked as other`; never refused). Form `dead_end` (D-54HOU (2)): owner factory, filled by code (C4-1). `ask.py ask --form critical --cause <id> --tried "<what was tried>"...`: `--tried` is free words, stored whole and shown first in the message; no entry is owed, none refused.»

**P2D-16** part 8, A28 (b) WHO WRITES. Old: «WHO WRITES `tried`: the asker. A performer writes its own; a question `run_stage.py` raises (`cut` at A1's 3rd rung, `tool_error` after a host launch error, A29's `stand_unknown`) carries `tried` written by code from the target's journal, one entry per way: `<way>: <that event's result>` (`relaunch: cut again at rung 1`, `conductor: returned nothing twice`), a way with no event -> `<way>: not reached -- <why>`; so the refusal never meets a code-raised question unfilled.» New: «WHO WRITES `tried`: the asker. A performer writes its own; a question `run_stage.py` raises (the `dead_end` question at a 2nd cut, a host launch error or any other `no_move`, D-54HOU (2); A29's `stand_unknown` with no reset command) carries `tried` written by code from the target's journal: the relaunches, cuts and resets it shows, each with its result (`relaunch: cut again at rung 1`); none -> `tried: none in the journal`.»

**P2D-17** part 8, A28 (b). Old: «the form and `conductor.md` say so;» New: «the form and the `questions` page say so;»

**P2D-18** part 8, A28 (b). Old: «POSITION: the check runs in `ask.py ask` after form validation, before the message is written. INVARIANT: no factory-cause question reaches her without `tried`; a product or requirement question -- `approve`, `bug_or_not` any section, `critical` with a product, person or environment cause -- is never refused or delayed by it.» New: «INVARIANT: `ask.py` refuses or delays no question for what `--tried` holds or lacks (a refusal that stops an agent from asking hinders acting, BOOT provision 4; D-54HOU (5)); a product or requirement question -- `approve`, `bug_or_not` any section, `critical` with a product, person or environment cause -- is asked as before.»

**P2D-19** part 8, A28 (c). Old: «page guidance (the questions craft page and `conductor.md`), never a refusal» New: «page guidance (the questions craft page), never a refusal»

**P2D-20** part 8, A28 owns. Old: «C:/QAFactory/forge2-repo/factory/craft/conductor.md, » New: «»

**P2D-21** part 8, A28 keys. Old: «K2 free words with no class -> the conductor launch holds them verbatim and writes a follow-up;» New: «K2 free words with no class -> the asking stage's performer relaunched once with them verbatim, which classes them and writes one `decisions` row `by: <its stage>`;»

**P2D-22** part 8, A28 keys. Old: «K5 `--cause tool_error` with `tried` holding `rerun` only -> refused naming `relaunch, conductor`; all three -> asked, `tried` first; `relaunch: not possible -- x` -> accepted; `--cause typo_x` -> asked as `other`, the line printed, no `tried` owed;» New: «K5 `--cause tool_error` with `tried` holding one line -> asked, `tried` first; with no `tried` -> asked; `--cause typo_x` -> asked as `other`, the line printed;»

**P2D-23** part 8, A28 keys. Old: «a `cut` question raised by `run_stage.py` carries `tried` from rungs 1 and 2 and is asked;» New: «a `dead_end` question raised by `run_stage.py` at a 2nd cut carries `tried` from the journal (the rung-1 relaunch and its result) and is asked;»

**P2D-24** part 8, A28 edges. Old: «an unknown way id in `--tried` -> kept as an entry, printed `not a way of <cause>`, the cause's own ways still owed (ruling Д); » New: «»

**P2D-25** part 8, A28 edges. Old: «none -> open and the target stops as any unanswered stop (N9), factory causes owe `tried` the same;» New: «none -> open and the target stops as any unanswered stop (N9);»

**P2D-26** part 8, A28 edges. Old: «the ways-out check errs toward asking (a factory failure labelled `environment` passes; `tried` is shown and the dashboard counts `critical` by cause).» New: «`--tried` refuses nothing (`tried` is shown first and the dashboard counts `critical` by cause).»

**P2D-27** part 8, A28 edges. Old: «a code-raised question whose journal holds no event of a way -> `<way>: not reached -- <why>`, never absent;» New: «a code-raised question whose target's journal holds no relaunch, cut or reset -> `tried: none in the journal`, never absent;»

**P2D-28** part 8, A28 test. Old: «causes {factory cause missing a way, every way, `not possible` entry, unknown way kept as an entry, unknown cause asked as `other`,» New: «causes {factory cause with any `tried` or none asked, `tried` shown first, unknown cause asked as `other`,»

**P2D-29** part 8, A28 test. Old: «unclassed -> conductor, follow-up limit -> stopped, G5.P with no reds, `cut` question with code-written `tried`, hand after `reds` exited -> shortfall} | row 3; C4-1 K5; t-1965 F20; link (2).» New: «unclassed -> the asking stage's performer relaunched with her words verbatim, follow-up limit -> stopped, G5.P with no reds, `dead_end` question with code-written `tried`, hand after `reds` exited -> shortfall} | row 3; D-54HOU (1), (2); t-1965 F20; link (2).»

**P2D-30** part 8, A28 free agent. Old: «this card first spends the factory's own ways (so she is never asked what the factory could fix)» New: «the `questions` page has it try the factory's own ways first (so she is not asked what the factory could fix)»

**P2D-31** part 8, A28 third question. Old: «(C4-3; A28 adds the ways-out check, identity and follow-ups)» New: «(C4-3; A28 adds causes as labels, identity and follow-ups)»

**P2D-32** part 8, A29 amends. Old: «the lock order S1-S7 below)» New: «the lock order S1-S5 below)»

**P2D-33** part 8, A29 amends. Old: «the holders and the state `known | unknown | resetting`)» New: «the holders and the state `known | unknown`)»

**P2D-34** part 8, A29 amends. Old: «`reset` (a command; absent -> none), `reset_timeout_s` (seconds; absent -> 600; a value that is not a positive integer -> 600, printed `stand reset_timeout_s unreadable: <value> -> 600`; ruling К: a project's reset may take longer than ours); a `variants` entry takes its own `sharing`, `reset`, `reset_timeout_s` (W-402JGZ; absent, on a variant with its own address: `sharing` the key's, `reset` none, `reset_timeout_s` 600;» New: «`reset` (a command; absent -> none; a reset that takes long is bounded by its holder launch's own caps, A1, no second timer, D-55HOU); a `variants` entry takes its own `sharing`, `reset` (W-402JGZ; absent, on a variant with its own address: `sharing` the key's, `reset` none;»

**P2D-35** part 8, A29 amends. Old: «`stand_unknown` (owner factory after a cut, else environment; way `reset`)» New: «`stand_unknown` (owner factory after a cut, else environment)»

**P2D-36** part 8, A29 (a) LIVENESS (fork Q1). Old: «else a second break of the same work with no return between is A1's 2nd cut (conductor seam), a third the 3rd: `critical` naming what broke (stage, group, kind, each `claim_broken` cause and ts) and how often, options "relaunch once more" / "narrow to <ids>" / "skip with a named reason";» New: «else a second break of the same work with no return between is A1's 2nd cut: `stopped` with the `dead_end` question (C4-1; D-54HOU (2)), its text naming what broke (stage, group, kind, each `claim_broken` cause and ts) and how often;»

**P2D-37** part 8, A29 (b). Old: «`explore`; conductor never)» New: «`explore`)»

**P2D-38** part 8, A29 (b). Old: «by steps S1-S7. LEASE UNIT (W-402JGZ): lease, state (c), `sharing`, `reset`, `reset_timeout_s` are per unit» New: «by steps S1-S5. LEASE UNIT (W-402JGZ): lease, state (c), `sharing`, `reset` are per unit»

**P2D-39** part 8, A29 (b). Old: «S4-S7 run per unit in name order, an `unknown` unit reset by its own `reset`, one busy unit -> busy, nothing taken.» New: «S4-S5 run per unit in name order, an `unknown` unit taken by one launch as its SOLE holder and reset by its own `reset` (S5 (iv)), one busy unit -> busy, nothing taken.»

**P2D-40** part 8, A29 S4. Old: « A state `resetting` whose resetter is proven gone -> `unknown` (L3 `stand_reset: died`).» New: «»

**P2D-41** part 8, A29 S5 (i). Old: «(i) busy (the sharing rule; a live `resetting` launch is the sole holder, so it is busy too)» New: «(i) busy (the sharing rule; a live launch holding an `unknown` unit is its sole holder, so it is busy too)»

**P2D-42** part 8, A29 S5 (iv). Old: «(iv) state `unknown`, a reset command -> set `resetting (<story>/<launch>, next pid + start, ts)` and add this launch as the SOLE holder; L3 `claim`, `stand_reset: start`; release L2; release L1.» New: «(iv) state `unknown`, a reset command -> add this launch as the SOLE holder, the state stays `unknown`; L3 `claim`; release L2; release L1; launch with the block line "stand state unknown after <torn run>: reset it with `stand.py reset`, then rerun <tests>" (D-55HOU).»

**P2D-43** part 8, A29 S6. Old: «- S6. Run the reset with NO lock held (timeout: key field `stand.reset_timeout_s`, default 600).» New: «- RESET BY THE HOLDER (D-55HOU; no S6, S7): `stand.py reset` is the sole holder's own call, like any run: it runs the unit's reset command with no lock held, then takes L2 alone and sets `known` on exit 0; non-zero or the command's death -> the state stays `unknown`; L3 `stand_reset: <result>`; no `runs` row (the journal's `stand_reset` is its record). Called by a launch that does not hold the unit, it takes the unit as SOLE holder or is busy, as any run on an unheld unit (K16). A performer that dies or fails there leaves `unknown`: the next stand launch gets the same block; one that cannot reset asks `critical stand_unknown` itself.»

**P2D-44** part 8, A29 S7 (line; the Old keeps its four leading spaces). Old: «    - S7. Take L1 (waited, C3-1; nothing else is held); write the `runs` row (`obtained_by: stand.py`); take L2 (tried, as above); set the state `known` (exit 0) or `unknown (<story>/<reset run>)` (non-zero, timeout, the command's death); L3 `stand_reset: <result>`. Known -> release L2; release L1; launch with the block line. Unknown -> drop the holder; L3 `claim_broken: reset failed`; release L2; release L1; then `ask.py` `critical stand_unknown`, `tried: reset: <result>`. L1 still busy after its wait -> take L2 alone; set the state from the result; drop the holder; L3 `stand_reset: <result>; runs row not written: record busy`, `claim_broken: record busy`; release L2; nothing launched (the next `next` goes on from the recorded state).» New: «»

**P2D-45** part 8, A29 Other takes. Old: «her `stand.py release`, the one take that removes another host's L2 lock» New: «`stand.py reset` by the unit's holder (RESET BY THE HOLDER above); her `stand.py release`, the one take that removes another host's L2 lock»

**P2D-46** part 8, A29 INVARIANT. Old: «(L1 is held only across S1-S5 and S7's writes, never across S6, and is never held while waiting for L2); a stand left by a dead holder, a dead resetter or a torn run is never reported `known` (every road that drops a holder, or ends a launch without its return, marks `unknown` first, under L2);» New: «(L1 is held only across S1-S5, never by `stand.py reset`, and is never held while waiting for L2); a stand left by a dead holder or a torn run is never reported `known` (every road that drops a holder, or ends a launch without its return, marks `unknown` first, under L2; only `stand.py reset` exit 0 or her word sets `known`);»

**P2D-47** part 8, A29 EDGES. Old: «- EDGES: the reset itself dies (the `next` killed in S6) -> the state stays `resetting` with a dead resetter; the next take (S4) sets `unknown`, journals `stand_reset: died`; its claim breaks as process gone; the next stand launch resets again. Two launches see `unknown` behind a barrier -> the first through L2 sets `resetting`; the second finds it held, busy (S5 (i)); two launches see `resetting` -> both busy, their waits counted toward `stand_wait_s` (AT 1800 s still waiting; beyond -> `stand_busy`). The reset outlives its timeout (default 600 s, else the project's `stand.reset_timeout_s`) -> AT 600 s still waited for; at 601 s its process tree is stopped, result `timeout after 600 s`, state `unknown`, the question as S7. A `resetting` whose resetter cannot be checked -> kept as an uncheckable holder (her release, which marks unknown). The claim's journal write fails in S5 (ii) or (iv) -> the holder (and `resetting`) removed before L2 is released, `no_move` with the error. Sharing `free` -> no holder is ever added, but S4-S7 still read and reset the state: an `unknown` stand is reset before any stand launch, and a live `resetting` makes every other stand launch busy until S7 (invariant: `free` shares the stand, never an unknown one).» New: «- EDGES: the holder dies during its `stand.py reset` -> the state stays `unknown`; its claim breaks as process gone (S2); the next stand launch takes the unit as SOLE holder with the same block. Two launches see `unknown` behind a barrier -> the first through L2 becomes the sole holder; the second finds it held, busy (S5 (i)), its wait counted toward `stand_wait_s` (AT 1800 s still waiting; beyond -> `stand_busy`). A reset that takes long -> bounded by the holder launch's own caps (A1), no second timer; a cut there -> a torn launch, `unknown` (c). The claim's journal write fails in S5 (ii) or (iv) -> the holder removed before L2 is released, `no_move` with the error. Sharing `free` -> no holder is added on a `known` unit; an `unknown` unit is still taken by one stand launch as its SOLE holder, every other stand launch busy until its `stand.py reset` exits 0 (invariant: `free` shares the stand, never an unknown one).»

**P2D-48** part 8, A29 (c). Old: «`known | unknown (<story>/<run id>, ts) | resetting (<story>/<launch>, pid, ts)`;» New: «`known | unknown (<story>/<run id>, ts)`;»

**P2D-49** part 8, A29 (c). Old: «The next stand launch of ANY story resets by S4-S7 (a `runs` row `obtained_by: stand.py` in the launching story): exit 0 -> `known`, the launch goes on, its block names "stand reset after torn run <id>: rerun <tests>"; non-zero, timeout, or no reset command -> `critical` cause `stand_unknown`, `tried` written by code (`reset: <result>` or `reset: not possible -- no reset command`; A28 (b)),» New: «The next stand launch of ANY story takes the unit as its SOLE holder (S5 (iv)), the state stays `unknown`, its block says "stand state unknown after <torn run>: reset it with `stand.py reset`, then rerun <tests>"; `stand.py reset` exit 0 -> `known`; a holder that dies or fails there leaves `unknown`, the next launch gets the same block; one that cannot reset asks `critical` cause `stand_unknown` itself; no reset command -> `critical` cause `stand_unknown` asked by code (S5 (iii)), `tried` written by code (`reset: not possible -- no reset command`; A28 (b)),»

**P2D-50** part 8, A29 K6. Old: «`stand_unknown` journaled before `stand_takeover`, the next launch resets;» New: «`stand_unknown` journaled before `stand_takeover`, the next launch takes the unit as sole holder with the reset block;»

**P2D-51** part 8, A29 K7. Old: «another story's next stand launch runs `reset` first with a runs row; reset exit 1 -> `critical stand_unknown` with `tried`; no reset key -> `reset: not possible`;» New: «another story's next stand launch takes the unit as sole holder, its block naming `stand.py reset` and the tests to rerun; `stand.py reset` exit 0 -> `known`; exit 1 -> `unknown` kept, the next launch gets the same block; no reset key -> `critical stand_unknown` by code, `reset: not possible`;»

**P2D-52** part 8, A29 K12. Old: «K12 the reset killed mid-run -> the next take reads `unknown`, `stand_reset: died`; two launches behind a barrier on an unknown stand -> one reset, the other busy; the reset at 600 s waited for, at 601 s stopped, `unknown`, the question; L1 busy at S7 -> the state recorded, nothing launched;» New: «K12 the holder killed during its `stand.py reset` -> the state `unknown`, the next stand launch gets the same block; two launches behind a barrier on an unknown stand -> one sole holder, the other busy;»

**P2D-53** part 8, A29 K17 (fork Q1). Old: «a performer killed three times on one work -> the conductor seam, then `critical`;» New: «a performer killed twice on one work with no return between -> `stopped` with the `dead_end` question (A1's 2nd cut);»

**P2D-54** part 8, A29 edges. Old: «S1-S7's tried-not-waited rule» New: «S1-S5's tried-not-waited rule»

**P2D-55** part 8, A29 test. Old: «locks {performer `add` during a reset lands, dead holder marked unknown before the takeover, stand claim gone marks unknown, reset dies, two launches on one unknown stand, reset 600/601 s, L1 busy at S7, L2 busy while L1 held}» New: «locks {performer `add` during a `stand.py reset` lands, dead holder marked unknown before the takeover, stand claim gone marks unknown, holder dies in its reset -> `unknown`, two launches on one unknown stand -> one sole holder, L2 busy while L1 held}»

**P2D-56** part 8, A29 test. Old: «torn run {cut -> unknown, reset ok, reset fails, no reset command, night stopped}» New: «torn run {cut -> unknown, the sole holder's block, `stand.py reset` exit 0 -> known, non-zero -> unknown, no reset command -> `stand_unknown`, night stopped}»

**P2D-57** part 8, A29 test. Old: «battery on `stand.sharing`, `stand.reset_timeout_s` and the reset reply {each malformed value, `walks:150` read as 150, `reset_timeout_s` 0/-1/x -> 600, 1200 set -> a 900 s reset kept, non-UTF-8,» New: «battery on `stand.sharing` and the reset reply {each malformed value, `walks:150` read as 150, non-UTF-8,»

**P2D-58** part 8, A29 project differs. Old: «stand name, sharing, reset command, reset timeout, build identity -> key `stand`» New: «stand name, sharing, reset command, build identity -> key `stand`»

**P2D-59** part 8, A29 project differs. Old: «an isolated stand -> `sharing: free` (no lease; an unknown state is still reset first);» New: «an isolated stand -> `sharing: free` (no lease on a `known` unit; an `unknown` one is taken by one launch as SOLE holder, which resets it); a reset that takes long -> bounded by the launch's own caps (A1), not by a second timer (D-55HOU);»

**P2D-60** part 8, A30 amends. Old: «C3-6 knowledge keys + `story_spend_warn_tokens`, `story_wall_full_warn_s` (per project; F146 (a), F181; rows as applied in C3-6, `source_must_be: any`, `since: 1`, spec walk); C4-1 the warn line; C4-6 `dashboard.py` story view + `spend_tokens`, `wall_full_s` (one definition with A27), `test_run_s` (a union), journal kind `spend_warning`;» New: «C4-6 `dashboard.py` story view + `spend_tokens`, `wall_full_s` (one definition with A27), `test_run_s` (a union);»

**P2D-61** part 8, A30 (a). Old: «(the running figure the warn reads, shown `so far`)» New: «(the running figure, shown `so far`)»

**P2D-62** part 8, A30 (a). Old: «(replaces A1's test-time line), and by `run_stage.py next` as a warn line when a sum reaches its warn value: `warn: story spend <n> >= <warn> tokens (no stop)` / `warn: full wall <s> >= <warn> s (no stop)`, journal `spend_warning`, again at each further 50 % of the value (carried from B5's repeat). AT the value -> warned; one below -> none; at 1.5x -> the second warn. WARN VALUES PER PROJECT (t-1965 F32; F181): knowledge keys (C3-6) `story_spend_warn_tokens`, `story_wall_full_warn_s`, default none, `absent_means: not set: C0-5 baseline`, `asked_when: never`, `source_must_be: any`, `since: 1` (C3-6 as applied; a value the project's practice names is taken `found:<how>`); written by `knowledge.py` at 2x that project's C0-5 baseline mean with `source: found:C0-5 baseline <run ids> x2` (F146 (a)); a project with no value -> the line `spend warn not set: C0-5 baseline`, never a warn by default; a value that is not a positive integer -> `spend warn unreadable: <value>`, read as not set (never a default number); a new project stays not set. INVARIANT: these lines never cut, refuse or stop;» New: «(replaces A1's test-time line). No warn line: the spend and time figures stay in the journal and on her dashboard (W-236, W-241; D-54HOU (5)). INVARIANT: these figures never cut, refuse or stop;»

**P2D-63** part 8, A30 owns. Old: «C:/QAFactory/forge2-repo/factory/data/knowledge-keys.yaml (C3-6, the two warn keys); C:/QAFactory/forge2-repo/factory/tools/run_stage.py, C:/QAFactory/forge2-repo/factory/tests/test_run_stage.py (C4-1); » New: «»

**P2D-64** part 8, A30 deps. Old: «C4-1, C4-6; F146-F148, F151, F181.» New: «C4-1, C4-6; F147, F148, F151.»

**P2D-65** part 8, A30 keys. Old: «K2 spend at the knowledge value -> one warn, one below -> none, 1.5x -> a second, no cut; no value -> `not set`; `0` or `x` -> `unreadable`, no warn;» New: «K2 none (the warn lines left, D-54HOU (5));»

**P2D-66** part 8, A30 edges. Old: «shown as total (C4-6 K1), and no warn;» New: «shown as total (C4-6 K1);»

**P2D-67** part 8, A30 test. Old: «`f/tests/test_run_stage.py` rows warn {at, one below, 1.5x, not set, unreadable value} | row 7; t-1965 F32; » New: «»

**P2D-68** part 8, A30 project differs. Old: «warn values -> the project's knowledge (`story_spend_warn_tokens`, `story_wall_full_warn_s`; default none, never a warn by default; her word or a found value). » New: «»

**P2D-69** part 8, A30 free agent. Old: «at no cost to the agent, warns without stopping, and names» New: «at no cost to the agent and names»

**P2D-70** part 8, A30 third question. Old: «`run_stage.py` warn line: advice, never a stop. » New: «»

**P2D-71** part 8, F141. Old: «Rec (a): one table, one presence check, no new tool.» New: «Rec (a): one table, one presence check, no new tool. Closed (b) by D-54HOU (5), 09.12.2026: the check left; `--tried` stays free words.»

**P2D-72** part 8, F142. Old: «(a) conductor, then follow-ups,» New: «(a) her words to the asking stage's performer (D-54HOU (1)), then follow-ups,»

**P2D-73** part 8, F146. Old: «a number with no measurement under it. Rec (a).» New: «a number with no measurement under it. Rec (a). Closed by D-54HOU (5), 09.12.2026: no warn values; the figures stay on her dashboard.»

**P2D-74** part 8, F181. Old: «holds no project id today. Rec (a).» New: «holds no project id today. Rec (a). Closed by D-54HOU (5), 09.12.2026: no warn keys.»

**P2D-75** part 8, section 4. Old: «`stand_wait_s` 1800 carried; `stand.reset_timeout_s` default 600 (a key field, ruling К);» New: «`stand_wait_s` 1800 carried;»

**P2D-76** part 8, section 4. Old: «warn repeats every further 50 % (B5's repeat form); » New: «»

**P2D-77** part 8, section 5. Old: «C3-6 (key `stand`, field `reset_timeout_s`);» New: «C3-6 (key `stand`);»

**P2D-78** part 8, section 5. Old: «follow-up stop, warn line; keys)» New: «follow-up stop; keys)»

**P2D-79** part 8, section 5 r1. Old: «C3-6 (two warn keys, A30); » New: «»

**P2D-80** part 8, section 6. Old: «changes here (A28 causes, A29 two rows); `conductor.md` cites causes -- changes here.» New: «changes here (A28 causes as labels, A29 two rows).»

**P2D-81** part 8, section 6. Old: «column `stand` and warn rows: changes in» New: «column `stand`: changes in»

**P2D-82** part 8, section 6. Old: «`spend_warning`, `stand_wait`)» New: «`stand_wait`)»

**P2D-83** part 8, section 6 r1. Old: «`run_stage.py` (reads the warn keys: changes here, A30), `stand.py` (A29). `<work_root>/stand-lease.json` state `resetting`: `stand.py` (writer), `run_stage.py`, `run_tests.py` (prints it: changes here).» New: «`stand.py` (A29). `<work_root>/stand-lease.json` states `known | unknown` (no `resetting`, D-55HOU): `stand.py` (writer; `reset` sets `known`), `run_stage.py`, `run_tests.py` (prints it: changes here).»

## 2. Part 5

**P2D-84** part 5, section 1 checks (the row at HEAD after b4dc330, "read whole, over its bytes"). Old: «; over `replay_max_bytes` it is held by reference and re-hashed before each run;» New: «; kept as a byte copy with its sha256, any size;»

**P2D-85** part 5, A25 amends. Old: «`sha256`, `stored` (`copy|reference`, plan spec-walk ruling Л), » New: «`sha256`, »

**P2D-86** part 5, A25 amends. Old: «frame 8 data rows `replay_max_bytes` 262144 (the copy threshold: over it a script is kept whole by reference, never refused; ruling Л) and `replay_rewrites_max` 2 (a loop threshold with a door; ruling К).» New: «frame 8 data row `replay_rewrites_max` 2 (a loop threshold with a door; ruling К); no copy threshold: every script is copied whole (D-54HOU (5)).»

**P2D-87** part 5, A25 Delivers. Old: «`kind: replay`, `stored: copy`, `obtained_by: evidence.py` (P26).» New: «`kind: replay`, `obtained_by: evidence.py` (P26).»

**P2D-88** part 5, A25 Delivers. Old: «A script over `replay_max_bytes` (data, 262144) is kept whole by reference, never refused (ruling Л: a limit guards only the factory's own store, a link in place of a copy): no copy is made; the row holds the script's own path (in the resolver's stored form, under a granted root, C4-15, AR-4), its sha256 and `stored: reference`; a script outside the granted roots is copied whatever its size.» New: «A script of any size is copied whole, never refused (ruling Л; D-54HOU (5): as C3-1 stores any size whole).»

**P2D-89** part 5, A25 REPLAY RUN. Old: «(C4-15; cwd as any run; a `stored: reference` row first re-hashes the script: changed or missing -> the run does not start, results `setup_stopped`, line "replay <id> changed or missing at <path>", door "record it again (`evidence.py replay`, superseding <id>)"), checks» New: «(C4-15; cwd as any run), checks»

**P2D-90** part 5, A25 HANDOVER. Old: «its path (copy or reference), the command» New: «its path, the command»

**P2D-91** part 5, A25 project differs. Old: «kept (by reference over `replay_max_bytes`; ruling Л);» New: «kept as a byte copy (ruling Л);»

**P2D-92** part 5, A25 project differs. Old: «`kind: replay`, `stored`, `undecoded_at`» New: «`kind: replay`, `undecoded_at`»

**P2D-93** part 5, A25 free agent. Old: «copy or reference with its sha256» New: «copy with its sha256»

**P2D-94** part 5, A25 K8. Old: «K8 a script of 262144 bytes copied (`stored: copy`), 262145 kept by reference (`stored: reference`, its sha256, no copy, no refusal); a referenced script changed before its run -> `setup_stopped` naming it;» New: «K8 a script of 1 MiB copied byte-equal with its sha256, no refusal;»

**P2D-95** part 5, A25 edges. Old: «a script over `replay_max_bytes` -> kept whole by reference (`stored: reference`, its sha256), never refused; outside the granted roots -> copied whatever its size (invariant: what runs is byte-equal to what was recorded: a copy, or a reference re-hashed before each run);» New: «a script of any size -> copied whole with its sha256, never refused (invariant: what runs is byte-equal to what was recorded: the copy);»

**P2D-96** part 5, A25 edges (the implicit dead end). Old: «a second timeout -> `no_move`);» New: «a second timeout -> `no_move`: `stopped` with the `dead_end` question, C4-1, D-54HOU (2); comparison or night: stopped, named);»

**P2D-97** part 5, A25 test. Old: «262144 copied / 262145 by reference, a referenced script changed -> `setup_stopped`, » New: «any size copied whole (a 1 MiB fixture), »

**P2D-98** part 5, section 4. Old: «262144 bytes is the copy threshold (over it a reference, ruling Л) and 2 rewrites a loop threshold with a person's door (ruling К) (temporary data rows).» New: «every script is copied whole, any size (D-54HOU (5)); 2 rewrites is a loop threshold with a person's door (ruling К) (a temporary data row).»

## 3. Rulings item -> passage ids

- 1 (a) free words to the asking stage's performer: 4, 9, 13, 14, 17, 19-21, 29, 72, 80.
- 1 (b) the `dead_end` question: 4, 11-13, 15, 16, 23, 29, 36, 53, 96.
- 1 (c) A28 ways `conductor`, A29 "killed three times", kind `conductor` in the lease: 15, 16, 22, 36, 37, 53.
- P2-1 A28 ways-out check: 1-3, 8, 10, 15, 16, 18, 22, 24-28, 30, 31, 71.
- P2-2 A30 warnings: 6, 60-70, 73, 74, 76, 78, 79, 81-83.
- P2-6 A29 reset out of the lock order (D-55HOU): 5, 7, 32-35, 38-52, 54-59, 75, 77, 83.
- P2-5 A25 replay by reference: 84-95, 97, 98; part 5 implicit `no_move` at a 2nd replay timeout: 96.

## 4. Siblings: 'conductor' (Grep -i) left in the target files after apply

- part 8: none; its 13 lines at HEAD are seamed by P2D-4, 9, 11-17, 19-22, 29, 36, 37, 53, 72, 80.
- part 5: none at HEAD (0 hits; the same -i call found the replay patterns).
- Left (dated r1 trails, other words of the cut): the fix-round lines "t-1965 F24" and "t-1965 F32" (its A30 (a) heading leaves by P2D-62), and the section 7 note "S1-S7 are its object".
- Russian (seams S11): `[дД]ириж|ДИРИЖ` 0 in both files; the same Grep finds «ложится» in part 8 and «гейтов» in part 5.

## 5. Forks (for the Architect)

- Q1 (A29 (a), K17): when does a repeated break reach the `dead_end` question? (a) at the 2nd break with no return between (A1's ladder, 1 (c); "a second cut on the same set", 1 (b); A29's shared count); (b) at the 3rd (the literal "a third break", "killed three times"). Rec (a). Settled (a) by seams S4 (the Lead; the Architect may overrule): P2D-36, 53 stand; for (b) both would read "a third break".

## 6. Small choices closed

- An option already in effect -> `no_move`, `dead_end`: 1 (b) "one road for every case the conductor took" (P2D-13).
- Empty journal -> `tried: none in the journal` (P2D-16, 27).
- `stand.py reset`: no lock while it runs, L2 alone to record, no `runs` row: L2 across a long reset would block every unit (P2D-43, 45).
- `free` + `unknown`: the sole-holder rule, per the card's invariant (P2D-47, 59).
- F141, F146, F181: one "Closed by" clause each, options kept as history (P2D-71, 73, 74).
- K8: a 1 MiB fixture replaces the threshold pair (P2D-94, 97); A30 owns/deps lose what served only the warns (P2D-63, 64).
- P5 stays the performer's duty to try, never a code refusal (P2D-15). No revision line in the parts: the apply records the round.

## 7. Readers of the two changed files

Grep `spec-part8|spec-part5|part ?8|part ?5` (-i) over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`: `forge/` (specs excluded) 7 files; `factory/` 0 (control `rules|factory` -i: 33 hits); `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md` 0 (control `forge|claude` -i: 119 hits in 17 files).
- `forge/refs.json`: the allow row of the 26.11 plan key for part 8 -- unchanged (no passage touches that token).
- `forge/tests/test_budgets.py`: comments citing B16 lines of part 8 -- unchanged (B16 untouched).
- `forge/tests/test_refs.py`: fixture names only -- unchanged.
- `forge/tests/test_start_tools.py`: a comment "part5 B14 r1" -- unchanged.
- `forge/board/plan.json`: card titles with source files (A25, A28, A29, A30, B14, B16) -- unchanged (no title's meaning moves).
- `forge/worklist.yaml`, `forge/owner-words.yaml`: RECORDS -- unchanged.
- Blind spots: other spec parts citing these cards' text are siblings, section 8.

## 8. Analogs in other designers' files (reported, not written)

- `reset_timeout_s`: part 3 C3-6 -> P2A, part 4-2 A9 -> P2C, by seams S8 (no passage here); part 3 C3-6 the two warn keys (P2A); part 3b C4-3 form `conductor` (P2B).
- Not at HEAD (Grep 0; control: the same call finds part 5 and part 8): frame `replay_max_bytes` (only in the unapplied p3a draft) and part 3b `S1-S7`.
- unapplied spec-walk drafts p3a (12 hits), p3c (17), p1b (1): their appliers rebase.

## 9. Trail

- Read whole: the rulings; part 8 sections 1-7 and fix round; part 5 sections 1, A25, 3-7 and fix round; W-419HOU, D-54HOU, D-55HOU, W-402JGZ; factory/RULES.md Universality; P5; refs.py patterns. In part: part 4 A1 (Grep `rung`: 1st cut relaunch, 2nd conductor, 3rd `critical`), Q1's basis.
- Measured (Grep -o, escaped full Olds): every Old once at HEAD; Olds on one line disjoint; "a `tried` entry per way" stands twice, P2D-2 quotes the invariants form only; the A25 row re-read after b4dc330.
- r1 (t-9883JGZ): read the verdict, seams, part 8 S5-S7 and the next bullet (Read: four spaces), FOLLOW-UP LIMIT, K16, A29 project differs; Grep -o of each changed Old: once.
- Size: 39,584 bytes by Grep: line lengths by bit buckets (`^(?:.{2b})*.{b,2b-1}$`, b = 1..2048) + two-byte characters + newlines; confirm `python -B -c "import os,sys;print(os.path.getsize(sys.argv[1]))" forge/specs/20261209-slim2-part8-5-draft.md`. `refs.py check`: not run (no shell).

## 10. Fix log r1 (finding or seam -> passage ids)

- verdict 1 (blocking) -> P2D-44 (Old with its four leading spaces); 2 -> section 8 (S8 owners; frame and part 3b misstatements); 3 -> P2D-59; 4 -> P2D-14; 5 -> P2D-43 (no `runs` row; non-holder per K16); 6 -> section 4.
- seams S4 -> P2D-36, 53 unchanged, section 5; S11 -> section 4 (0 Russian hits); S3 night wording -> P2D-96; S8 -> section 8. S1, S7: no option list here, dead ends point to C4-1.
