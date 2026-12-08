# Spec walk phase 3, p3c: cards A28, A29, A30 (part 8) -- draft r2 (r0 t-9616; r1 t-9633; r2 t-9646, designer, 08.12.2026)

## Revision r2

Re-review t-9642, rulings U21, U22; U25 by pointer; in place (r1 block cut for size: section 11).
- F2/U21 -> the mark is C4-4's `proof: agent_word`; `not repeatable` reaches G5.P; dead row gone -> 1, P11, 6
- F3/U22 -> R8 note dropped -> 10
- F5/U22 -> C3-1's kinds file -> P20
- F6/U22 -> `resume --word <answer id>` -> P8
- U25 -> C4-4's re-run scope at `reds` cited -> P11

Brief: `forge/specs/20261208-spec-walk-p2-4-brief.md` row p3c. Target file: `forge/specs/20261126-forge2-light-factory-spec-part8.md` ("part 8"). Base: `/home/user/wt/merge-20261208` at cd2b6e0 (phase 1 applied); every Old below was matched once in part 8 there (trail). Rulings: plan `forge/specs/20261208-spec-walk-light-plan.md` "Что меняется" А-Л; decisions 1-10; D-38; seams S1-S12, T1-T7. Coordinator amend of 08.12 (gate-row count after X7) taken in P1, P29.

designer: this file. manifest-skip: builder cards and `test:` tables of a dispatch -- spec text only, no factory code (non-goals); the cards' own `test:` lines are edited as card text.

## 1. Scope, variety, invariants

**Scope.** Card text of A28, A29, A30 (body, amends, keys, edges, test, owns), plus the part 8 sections that restate those cards (section 1 head, sections 4, 5, 6): this writer is F1, closed by U12. B16 (forge card) and the history sections (3 Forks, 7 Trail, Fix round) are untouched. No card id or heading renamed; no gate row added.

**Variety walk (frame section 1 axes).** Axes 1, 2, 4, 5, 8, 10, 11, 12: none (keys stay keys; no surface, readiness, source-path, harness, language, group or risk rule touched). 3 test command and runner forms: a run by the project's own tool is evidence for a `no_test` bug as C4-4 counts it (A28 (d), ruling Е; T5, U1). 6 result destinations: A28's bug fields and A30's cost and not-proven entries become facts items and default-form items (ruling А); the list cut, `tail_by` and the D1 surplus leave. 7 stand and rights: `stand.reset_timeout_s` joins key `stand` (ruling К); `parallel_max` named as the C3-6 key (К); a found practice may set every A29 field (`source_must_be: any`, applied in C3-6); `account`, `secret_names` stay the person's (S10). 9 stops, question forms, who answers: the `causes` table gains `other` (ruling Д); `follow_up_max` named a factory loop threshold with its door (К); PL24 option words. 13 first story without onboarding: holds -- every new value has a default (600, the stage row's `parallel_max`, `other`).

**Frame invariants touched, and how each holds.** AR-9/AR-10: the follow-up refusal names a door its refused party can take; the unknown-cause refusal leaves (nothing to name). AR-29/P27: the decision rows' presence in a document is the critic's (C3-5 kept-fixed row); code lists them. AR-27/AR-28: a stand on a broken lease file is unknown, never known; a fix green on an unidentified build stays `not proven`. AR-14: `stand.py` stays the lease's one writer; `record.py` writes the `unprotected` row. AR-1/AR-3: `reset_timeout_s` has a default and an absent meaning; `causes` stays a data table with one loader. P26: tool evidence for a `no_test` bug unchanged. P13/Ж: no pass in comparison or night. Gate rows: frame 40 + part 4-3's five = 45 = `gate_rules` ceiling; this part adds none.

**Checks altered (owner, class).** `ask.py` unknown cause: refused -> asked as `other` (data; presence removed). `ask.py` follow-up refusal: door text (data; presence, a loop threshold). Claim liveness: the larger of `claim_stale_s` and the launch's wall cap (data; safety). Reset timeout from the key (data; safety). Decision rows listed whole: `docs_build.py facts` (data; presence) and held in the document (judgment, the critic, P27). D1 surplus reading: removed. `unprotected` row: producer `run_stage.py` (data; presence). G5.3: a cited `record` run whose row holds `proof: agent_word` (C4-4's one writer; G5.3 reads it) -> met with steps or `not repeatable: <why>`, shown with the mark; neither -> debt (data; xref; U21, W-383).

**Direction of error.** `other`: errs toward asking -- a factory failure labelled `other` reaches her without `tried` (the old error direction of the ways-out check, kept; the dashboard counts `other`). Liveness: errs toward not relaunching -- a dead uncheckable launch with a raised cap waits up to its cap; door her `run_stage.py release`. Reset timeout: a project's long value holds the stand longer, by the project's own word or practice; door her `stand.py release`. `record` with no evidence: errs toward asking -- the suspicion reaches her marked, never lost (W-383); she rechecks by the steps or weighs the reason. Adversarial inputs: `reset_timeout_s` of `0`, `-1`, `x`, non-UTF-8 -> 600 printed; a cause id `../x` or 64 KB -> kept as words under `other`.

## 2. Passages (Old -> New), part 8

### 2.1 Section 1

**P1** (coordinator amend; S-a). Old: "Gate rows: the frame holds 39 (X 6, G 29, D 3, W 1), with part 4's five 44, one under F9's budget of 45; this part adds none -- G5.3 (A28: due at `product` and `tests` too, over the exiting stage's own rows), G5.2/G6.2 and D1 (A30) readings changed, no new row." New: "Gate rows: the frame holds 40 (X 7, G 29, D 3, W 1; X7 by the spec walk, phase 1), with part 4-3's five 45, exactly F9's budget of 45 (`forge/budgets.json` row `gate_rules`, ceiling 45: no slot left); this part adds none -- G5.3 (A28: due at `product` and `tests` too, over the exiting stage's own rows) and G5.2/G6.2 (A30) readings changed, no new row; a new row here is over the ceiling and goes to the owner as a fork, never added. A30's former D1 reading left with the document budgets (spec walk p1a A30)."

**P2.** Old: "spend and full wall, the list cut, a fix on an unidentified build" New: "spend and full wall, rows awaiting her decision listed whole, a fix on an unidentified build"

**P3.** Old: "| decision rows of a person document and of the `bug_or_not` form are never cut; the tail names hidden rows by kind | A30 (`docs_build.py`) | data | presence |" New: "| the facts list every row awaiting her decision, whole (definition A30 (b)); no list, document or form is cut | A30 (`docs_build.py facts`) | data | presence |"

**P4.** Old: "| D1: a document or form whose surplus is decision rows only is met, with the `over budget` line | A30 (`exit_check.py`) | data | shape |" New: "| the document or form shown holds every row awaiting her decision (C3-5 kept-fixed row) | A30 | judgment (the critic, P27) | - |"

**P5.** Old: "axis 7: held by key -- `stand.sharing`, `stand.reset`, `stand.name` (A29); unknown value -> `one` (F143 (a)), no reset command -> a `critical` question. axis 9: held by table -- `critical` causes with ways out, follow-ups (A28); unknown cause -> refused naming the table." New: "axis 7: held by key -- `stand.sharing`, `stand.reset`, `stand.reset_timeout_s`, `stand.name` (A29; a found practice may set them, `source_must_be: any`), `parallel_max` (C3-6, ruling К); unknown value -> `one` (F143 (a)), no reset command -> a `critical` question. axis 9: held by table -- `critical` causes with ways out, follow-ups (A28); unknown cause -> asked as `other`, never refused (ruling Д)."

**2.2 Card A28**

**P6** (amends; p1a A28). Old: "C3-5 \"Product bugs\" and `q-bug-or-not.md` line `no test: <why>`" New: "C3-5 facts (per bug draft its record fields, `no_test` and the evidence form among them) and default-form items: \"Product bugs\" and `q-bug-or-not.md` show `no test: <why>` (spec walk p1a A28)"

**P7.** Old: "`questions.yaml` form `critical` + `causes` table;" New: "`questions.yaml` form `critical` + `causes` table (with its row `other`, ruling Д);"

**P8** (К, T7; p1c A28; r1: R6, one road; r2: F6, U22). Old: "a 3rd is refused by `ask.py` (`refused: <root> followed up 2 times; door: the target stops`)" New: "a 3rd is refused by `ask.py` (`refused: <root> followed up 2 times; door: the target stops, its written rows kept and what is unsettled named; her answer reopens it by run_stage.py resume --word <answer id>`) -- `follow_up_max` is a factory loop threshold (a frame 8 data row, ruling К), never a project policy; `resume --word` is this line's own road (C4-1, plan V3), `--word` naming a tool-written `ask.py` answer row, never the conductor's word"

**P9** (Д). Old: "`cut` (A1's 3rd rung; ways `relaunch`, `conductor`)." New: "`cut` (A1's 3rd rung; ways `relaunch`, `conductor`); `other` (owner unknown, no ways: the free word of ruling Д -- a cause id not in the table is asked under `other`, the given id kept as words, printed `cause <id> not in the table: asked as other`; never refused)."

**P10** (PL24, as given; kinds by p2c's list, T1). Old: "the others -> \"pass, filed as a factory defect\" (FR-4: the `passes` row plus a `factory_findings` row in her words) / \"stop\"" New: "the others -> \"pass; the factory records the problem for its developers\" (FR-4: the `passes` row plus a `factory_findings` row `kind: factory_cause_passed` in her words) / \"stop\""

**P11** (Е; T5; r1: R1, U1, W-379; r2: U21, U25; the text is C4-4's, p2b). Old: "evidence obtained by a tool (an `evidence` row `obtained_by: evidence.py`, or a `runs` row)" New: "evidence obtained by a tool (an `evidence` row `obtained_by: evidence.py`, which runs the project's capture command (C4-4), or a `runs` row as C4-4 counts it (T5, U1; at `reds` by C4-4's re-run scope, U25): a confirming `record` run whose row holds `proof: agent_word` (`run_tests.py record` writes it, C4-4) still reaches G5.P (bug or not), shown `by the agent's word, no proof` with its repro steps or `not repeatable: <why>` for her decision, never lost, W-383)". Old: "names tool evidence or a source quote;" New: "names tool evidence or a source quote (a cited `record` run whose row holds `proof: agent_word`, C4-4: met with repro steps or `not repeatable: <why>`, shown with the mark);". Old: "agent evidence only -> debt at `product`'s exit," New: the same, then " a cited `record` run with `proof: agent_word` (C4-4) and steps or `not repeatable: <why>` -> met, shown with the mark; neither steps, a reason nor evidence -> debt,"

**P12** (p1a A28). Old: "Report: \"Product bugs\" prints `no test: <why>` and the evidence form; traceability outcome `bug`." New: "Report: the facts give each bug draft's `no_test` and evidence form (C3-5 facts); the document shows them in the form taken -- the default-form item \"Product bugs\" prints `no test: <why>` and the evidence form, a project bug template names them its own way (ruling А); traceability outcome `bug`."

**P13** (Л, Д). Old: "non-UTF-8 -> refused naming the byte offset; an unknown way id or cause -> refused naming the table;" New: "non-UTF-8 -> kept byte for byte by C3-1's foreign-bytes rule (S11), the message line `not UTF-8 at byte <offset>: kept as is`, never refused (ruling Л); an unknown cause -> asked as `other` (b); an unknown way id in `--tried` -> kept as an entry, printed `not a way of <cause>`, the cause's own ways still owed (ruling Д);"

**P14.** Old: "`relaunch: not possible -- x` -> accepted;" New: "`relaunch: not possible -- x` -> accepted; `--cause typo_x` -> asked as `other`, the line printed, no `tried` owed;"

**P15.** Old: "{empty, 64 KB/65 KB stored whole, newline, non-UTF-8}" New: "{empty, 64 KB/65 KB stored whole, newline, non-UTF-8 kept byte for byte}"

**P16.** Old: "`not possible` entry, unknown way, unknown cause, product cause" New: "`not possible` entry, unknown way kept as an entry, unknown cause asked as `other`, product cause"

**P17** (new lines after A28's test line). Old: "C4-1 K5; t-1965 F20; link (2)." New: the same text, then three lines:
"- project differs: who answers and in what words -> her words in any size or encoding, stored as said (C4-3; Л); the addressee by key `who_answers` (C3-6). Question causes -> the factory's own table; a cause it lacks -> `other`, never refused (Д). Follow-up limit -> a factory loop threshold, not the project's (К): the target stops with its rows kept, her word reopens. Bug form -> the project's bug template if found or named, else the default form; the `bugs` record fields stay (C3-5, A35). Bug acceptance -> the G5.P stop, which her word may waive (`stops_waived`, S1; the move is C4-1's); filing to a tracker -> the delivery road (C3-7). Evidence -> the project's capture command (C4-4) or its own test tool (ruling Е), as C4-4 counts it (U1). Comparison and night -> no pass, factory causes offer `stop` (Ж).
- free agent: no -- a free agent asks when stuck and may ask again; this card first spends the factory's own ways (so she is never asked what the factory could fix), cites an answer instead of re-asking, and names what is unsettled. It refuses no product, person or environment question and never her words; a bug without a test is drafted as a free agent would, with tool evidence or a source quote (P26).
- third question: `ask.py` (C4-3; A28 adds the ways-out check, identity and follow-ups): a helper of the record form (position 7) and a guard of her time, presence only. `run_stage.py` (C4-1; the answer move, the follow-up stop): kept by the owner (W-353). `record.py` (`handed`), `context.py` (two lines), `exit_check.py` (G5.3 reading): record-form helper, context (owner's condition: never forbids reading more), gate."

**2.3 Card A29**

**P18** (amends; К; PL14). Old: "`reset` (a command; absent -> none); C4-6 journal kinds" New: "`reset` (a command; absent -> none), `reset_timeout_s` (seconds; absent -> 600; a value that is not a positive integer -> 600, printed `stand reset_timeout_s unreadable: <value> -> 600`; ruling К: a project's reset may take longer than ours); C4-6 journal kinds"

**P19.** Old: "frame 8 rows `claim_stale_s` 7200, `stand_wait_s` 1800 (carried), `stand_reset_timeout_s` 600;" New: "frame 8 rows `claim_stale_s` 7200, `stand_wait_s` 1800 (carried) -- factory loop thresholds, each with a door that keeps the work (her `run_stage.py release`; the `stand_busy` question);"

**P20** (PL14 as given; adapted: p1a's "facts item" yields to it, W-235 keeps factory defects out of the report). Old: "C3-5 \"Factory defects\" line `unprotected`." New: "a `factory_findings` row `kind: unprotected` written by `run_stage.py` through `record.py` (the kinds file of C3-1, U2; T1); the report states only the story effect (a result on a stand of unknown state is `not proven`, A29 (c))."

**P21** (К; p1c A29). Old: "(`parallel_max` counts live claims)" New: "(`parallel_max` counts live claims; it is key `parallel_max` (C3-6, S2), default the stage row's value, which the project's practice or her word replaces, ruling К)"

**P22** (К: a raised cap must not read a live launch as dead). Old: "A process that cannot be checked -> live while its LAST SIGN OF LIFE is within `claim_stale_s` 7200:" New: "A process that cannot be checked -> live while its LAST SIGN OF LIFE is within the larger of `claim_stale_s` 7200 and that launch's own wall cap (A1, as raised for the stage or the project):"

**P23.** Old: "an uncheckable launch silent for over 7200 s -- past its wall cap 1200 s and every open run's timeout -- is read as dead" New: "an uncheckable launch silent for over the larger of 7200 s and its wall cap, and past every open run's timeout, is read as dead"

**P24.** Old: "Run the reset with NO lock held (timeout `stand_reset_timeout_s` 600)." New: "Run the reset with NO lock held (timeout: key field `stand.reset_timeout_s`, default 600)."

**P25.** Old: "The reset outlives its timeout -> AT 600 s still waited for" New: "The reset outlives its timeout (default 600 s, else the project's `stand.reset_timeout_s`) -> AT 600 s still waited for"

**P26** (keys and test rows). Old: "an uncheckable one live at 7200 s after its last sign, broken at 7201;" New: "an uncheckable one live at 7200 s after its last sign, broken at 7201; with its wall cap raised to 10800 s, live at 7201;". Old: "uncheckable at 7200/7201 s after the last sign, open 3-hour run" New: "uncheckable at 7200/7201 s after the last sign, a wall cap raised to 10800 s live at 7201 s, open 3-hour run". Old: "battery on `stand.sharing` and the reset reply {each malformed value, 99/100, non-UTF-8, 0-byte and huge output, a secret in output}" New: "battery on `stand.sharing`, `stand.reset_timeout_s` and the reset reply {each malformed value, `walks:150` read as 150 (r1), `reset_timeout_s` 0/-1/x -> 600, 1200 set -> a 900 s reset kept, non-UTF-8, 0-byte and huge output, a secret in output}"

**P27** (K8 with PL14). Old: "error direction: a broken lease limits only the dependent work on a shared stand. Confirm whether isolation or equivalent protection exists before taking that road (K8)." New: "error direction: a broken lease limits only the dependent work on a shared stand. Confirm whether isolation or equivalent protection exists before taking that road (K8). A launch that proceeds on a broken lease file writes the `unprotected` row (amends, PL14); the stand state lives in that file, so its results are read on a stand of unknown state (c) and the report says `not proven` for them in the story's words."

**P43** (r1: R2, ruling К; edges). Old: "`walks:x`, `walks:100`, an unknown word" New: "`walks:x`, an unknown word". Old: "(n legal 1..99; AT 99 read, 100 unreadable)" New: "(`walks:<n>`: n any positive integer in ASCII digits, read as n: the project's sharing policy, ruling К; `walks:150` read as 150)"

**P28** (new lines after A29's test line). Old: "`f/tests/test_run_tests.py` rows {timeout -> unknown marked, state printed at start} | row 4." New: the same text, then:
"- project differs: stand name, sharing, reset command, reset timeout, build identity -> key `stand`, set by her word or a found practice (`source_must_be: any`; `account`, `secret_names` her word only, S10); how many groups run at once -> key `parallel_max` (К); no stand -> no lease (`stand` absent); an isolated stand -> `sharing: free` (no lease; an unknown state is still reset first); a stand shared by two work roots -> two leases (residual named). Comparison and night -> a busy or unknown stand stops the target, named (Ж).
- free agent: no -- alone a free agent runs one thing at a time and needs no lease; the default `one` is that pace. The lease exists because this factory runs parallel groups and stories on one stand. A busy stand costs a print and a wait, never a refusal; a torn run costs a reset or one question, never a silent green.
- third question: `stand.py` (A9's tool; A29 adds lease, release, status, mark, reset): a helper and a safety guard for shared work -- one run must not corrupt another's stand (F143, the TP1-15045 incident: five runs on one account); a free agent alone does not need it, parallel launches do; `sharing: free` turns the lease off. `run_stage.py` (claim): owner-kept launcher; parallel `next` calls could launch one work twice, a free agent cannot. `run_tests.py` torn mark (C4-4, p2b): the stand-state guard only. `journal.py` (kinds): record-form helper."

**2.4 Card A30**

**P29** (amends; p1a A30). Old: "C3-5 the list cut rule (person documents and the `bug_or_not` form), `person-docs.yaml` + column `tail_by`, test_report line \"Cost\", \"Not proven\" line; frame 3 D1 reading (a decision-row surplus);" New: "C3-5 facts + item `cost` (the figures of (a), taken from `dashboard.py --story <s> --out`, the one counter), the definition of \"rows awaiting the person's decision\" (b) and a Not proven entry (c); C3-5 default form of `test_report` + item \"Cost\" (spec walk p1a A30: the cut rule, `tail_by` and the D1 surplus reading left with the document budgets, decision 2);"

**P30** (p1b A30). Old: "(per project; F146 (a), F181);" New: "(per project; F146 (a), F181; rows as applied in C3-6, `source_must_be: any`, `since: 1`, spec walk p1b);"

**P31** (p1a A30: "Cost" a facts item). Old: "shown in the dashboard story view, in the test_report line `Cost: <n> launches, <spend> tokens, wall <h:mm> of which <h:mm> in test runs; waited for you <h:mm>` (replaces A1's test-time line; one line)," New: "shown in the dashboard story view and given to the report as the facts item `cost` (`docs_build.py facts` takes the figures from `dashboard.py`; no second count), shown in the form taken -- default-form item \"Cost\": `Cost: <n> launches, <spend> tokens, wall <h:mm> of which <h:mm> in test runs; waited for you <h:mm>` (replaces A1's test-time line),"

**P32.** Old: "default none, `absent_means: not set: C0-5 baseline`, `asked_when: never`;" New: "default none, `absent_means: not set: C0-5 baseline`, `asked_when: never`, `source_must_be: any`, `since: 1` (C3-6 as applied; a value the project's practice names is taken `found:<how>`);"

**P33** (p1a A30; decision 2; edge "a row she must decide on is never hidden"). Old: the whole bullet line starting "  - (b) THE LIST CUT." and ending "No decision rows -> as before (C3-5 K2 holds)." (each end once). New:
"  - (b) ROWS AWAITING HER DECISION (spec walk p1a A30; decision 2: no list, document or form is cut, no row budget). A row awaits her decision when it is named in `rows`/`holds` of an open question to the person, or is a bug draft awaiting G5.P, or a late REQ `unconfirmed` (A3); a stale row does not. This is the definition of the C3-5 facts list \"rows awaiting the person's decision\": `docs_build.py facts` lists every such row whole, in record order. The `bug_or_not` form holds every draft awaiting G5.P whole (C4-3; the `reds` performer writes it). Whether the document or form shown holds each of them is the critic's judgment against the facts (C3-5 kept-fixed row \"a row awaiting the person's decision never hidden\"; P27); D1 judges presence and the critic's read version only (frame 3 as applied). INVARIANT: a row she must decide on is never hidden -- code lists it, the critic holds the document to it, and no budget exists to remove it."

**P34** (Д; S10; p1a). Old: "every other cause of `red-causes.yaml`: G5.2 as written, unchanged." New: "every other cause of `red-causes.yaml`, its free `other` included (ruling Д, C3-3 as applied): G5.2 as written, unchanged." Old: "(key `stand` build-identity command) and rerun" New: "(key `stand` build-identity command; one the project's practice names counts, S10) and rerun". Old: "report \"Not proven\": `fix of <red> not proven: green on an unidentified build (<run>)`." New: "the facts' Not proven list carries `fix of <red> not proven: green on an unidentified build (<run>)`, which the report shows in its form and words (spec walk p1a A30)."

**P35** (keys). Old: "K3 the report's `Cost` line;" New: "K3 the facts' `cost` item equals the dashboard story view; the default form shows the `Cost` line;". Old: the run from "K4 16 requirements" through "-> all 7 listed;" (each end once). New: "K4 300 requirements, 2 named by an open question and 1 late REQ `unconfirmed` -> the facts list those 3 whole in record order beside every other row, nothing cut, no `over budget` line; a stale decision row -> not listed; a `bug_or_not` form with 7 drafts -> all 7 in the facts;"

**P36** (edges). Old: "a doc row with `tail_by` naming no field of its section -> W1 red (C3-2); " New: "" (deleted). Old: "decision rows of 0 bytes -> nothing to keep; a document whose decision rows alone exceed the byte budget many times -> still met with the line (no cap on decision rows: the invariant wins; her reading cost is the residual named); " New: "decision rows of any number or size -> all listed, never cut (no budget exists; her reading cost is the residual named); "

**P37** (test). Old: "D1 {decision surplus only with the line met, without the line debt, other surplus debt, at the budget} | t-1965 F30a; `f/tests/test_docs_build.py` rows list cut {decision rows first, decision rows over budget, none, tail by kind, stale decision row, `bug_or_not` form 7 drafts} | plan record 26.11 00:54 row 8; digest K10; t-1965 F31;" New: "`f/tests/test_docs_build.py` rows facts {rows awaiting her decision listed whole among 300 rows, stale decision row out, none, `bug_or_not` facts with 7 drafts, `cost` equals the dashboard} | plan record 26.11 00:54 row 8; digest K10; t-1965 F31; spec walk p1a A30;"

**P38** (owns). Old: "C:/QAFactory/forge2-repo/factory/data/person-docs.yaml, C:/QAFactory/forge2-repo/factory/templates/" New: "C:/QAFactory/forge2-repo/factory/templates/ (the default form's \"Cost\" item)"

**P39** (new lines after A30's test line). Old: "C2-7, C2-8: measuring runs, witness score rows and verdict lines (no test)." New: the same text, then:
"- project differs: warn values -> the project's knowledge (`story_spend_warn_tokens`, `story_wall_full_warn_s`; default none, never a warn by default; her word or a found value). Cost and not-proven entries -> facts items the report shows in its own form and words (ruling А). Decision rows -> always listed whole, any form (P21 content, not form). Build identity -> the project's command (key `stand`, any source); a project with none closes a `product_bug` red by her word or an identified rerun, and `test`/`environment` reds as before. Red causes -> the factory's table with its free `other` (Д). Comparison and night -> no pass, the stop named (Ж). The bars and variants (d) are the factory's own measurement: n/a to a project.
- free agent: no -- a free agent counts nothing and calls a green after a fix \"fixed\" on any build; this card counts spend from the journal at no cost to the agent, warns without stopping, and names a fix unproven when the build is unknown, while the work goes on and her word closes it.
- third question: `dashboard.py` (C4-6; spend, full wall, test time): a helper, the one counter, touches no agent's work. `run_stage.py` warn line: advice, never a stop. `docs_build.py facts` (`cost`, Not proven entry): the record-form helper of C3-5. `exit_check.py` (G5.2/G6.2 readings): gate."

### 2.5 Sections 4, 5, 6

**P40.** Old: "A30: one `Cost` line replaces A1's separate test-time line; `tail_by` per doc row in `person-docs.yaml`; warn repeats every further 50 % (B5's repeat form)." New: "A30: one `cost` facts item replaces A1's separate test-time line; warn repeats every further 50 % (B5's repeat form); `tail_by` left (spec walk p1a A30)." Old: "`stand_reset_timeout_s` 600; walks 1..99." New: "`stand.reset_timeout_s` default 600 (a key field, ruling К); walks: any positive integer (the project's sharing policy, ruling К)." Old (r1, R5 class: an A30 restatement left): "A30 D1: measured twice (whole, without decision rows), no new budget." New: "A30 D1: no decision-row reading (left, spec walk p1a A30)."

**P41** (r1: R5 adds the first pair). Old: "the test-time line -> `Cost`" New: "the test-time line -> facts item `cost` (A30)". Old: "C3-5 (list cut, `tail_by`, `Cost`, bug and not-proven lines)" New: "C3-5 (facts items `cost`, bug `no_test`, the not-proven entry; the decision-rows definition; default-form items)". Old: "C3-6 (key `stand`);" New: "C3-6 (key `stand`, field `reset_timeout_s`);". Old: "frame 3 (G5.3 due at three stages over own rows; G5.2 narrowed to `product_bug`; D1 reading)" New: "frame 3 (G5.3 due at three stages over own rows; G5.2 narrowed to `product_bug`)"

**P42** (coordinator amend; r1: R5 adds the last pair). Old: "row count unchanged by this part (frame 39, with part 4's five 44; F9's budget 45, which is C1-2's gate-rule ceiling)" New: "row count unchanged by this part (frame 40 with X7, with part 4-3's five 45; F9's budget 45, which is C1-2's gate-rule ceiling: no slot left)". Old: "- `f/data/person-docs.yaml`: `docs_build.py` (changes here), W1 (`tail_by` names a field: changes in `rows.py`), `ask.py` (D3 doc ids: unchanged)." New: "- `f/data/person-docs.yaml`: not changed by this part any more (`tail_by` left, spec walk p1a A30); `docs_build.py`, W1, `ask.py` unchanged." Old: "stand_wait_s,tail_by,mechanisms" New: "stand_wait_s,mechanisms" (`tail_by` left, P29).

## 3. Ruling table (t-9214 rows; A28 12, A29 12, A30 10 -- the scout's summary says A30 9, its table holds 10)

| row | ruling | kept / changed / left: why | passage |
|---|---|---|---|
| A28 (a) follow-up limit | К | kept as a factory loop threshold; door now keeps the work, names the unsettled, her word reopens | P8 |
| A28 (b) causes table | Д | changed: closed table kept, free `other` added, an unknown cause never refused | P7, P9, P13, P14, P16 |
| A28 (b) tried | К (factory's own loop) | kept: presence of the factory's own attempts before her time is spent; door `not possible -- <why>` stands | -- |
| A28 (b) options | Ж; PL24 | kept (no pass in comparison/night, frame 2a); option words changed by PL24 | P10 |
| A28 (c) identity | И | kept: internal identity, door `--follows --unsettled` | -- |
| A28 (c)/edges encoding | Л | changed: kept byte for byte, never refused | P13, P15 |
| A28 (d) bug draft evidence | Е (P26); U1 | kept: tool evidence or source quote; the project's capture command and own test tool count as C4-4 counts them | P11 |
| A28 (d) bug fields | А | kept as record fields; the shown form is the project's bug template or the default | P17 |
| A28 (d) acceptance | stop (position 7), S1 | kept: G5.P, waivable by her word; delivery by C3-7 | P17 |
| A28 told at entry | И | kept: internal `craft_ref` pointer | -- |
| A28 hand to reds | И | kept: internal outcome enum, door named | -- |
| A28 report | А | changed: facts item and default-form item | P6, P12 |
| A29 key `stand` sharing | К | kept: a project key, default `one`, any source | P28 |
| A29 n 1..99 | К | changed (r1, R2): n any positive integer, the project's sharing policy; malformed -> `one` | P26, P40, P43 |
| A29 (b) reset | К; her word | kept: the project's command, her words when absent | -- |
| A29 frame-8 limits | К | changed: `stand_reset_timeout_s` -> key field `stand.reset_timeout_s` (default 600); `claim_stale_s` reads a raised wall cap; `stand_wait_s` kept, a loop threshold with its question | P18, P19, P22-P26 |
| A29 (c) torn run | safety (AR-27) | kept: code cannot tell a read-only run; door reset key or her word | -- |
| A29 S1-S7 order | И | left: internal | -- |
| A29 (b) walk | И | kept: internal (`mode: manual`) | -- |
| A29 files | И | left: internal, under the `work_root` key | -- |
| A29 launches column | И | left: internal | -- |
| A29 edges secret mask | Л, AR-15 | kept: one table, project rows addable (C4-10/C4-11, p2c) | -- |
| A29 K8 | К; PL14 | kept; the broken-lease run writes `unprotected`, story effect `not proven` | P20, P27 |
| A29 (b) torn mark | -- | left to C4-4 (p2b) | -- |
| A30 (a) warn keys | К, Б | kept: project keys, default none; `source_must_be: any`, `since: 1` | P30, P32 |
| A30 (a) Cost line | А | changed: facts item `cost`, default-form item | P29, P31, P35 |
| A30 (b) list cut | А, decision 2 | changed: the cut leaves; decision rows listed whole, the critic holds the document to them | P33, P35-P37 |
| A30 (b) tail kinds | А, decision 2 | left: `tail_by` removed | P29, P42 |
| A30 (b) D1 | А, S4 | left: D1 is presence + read version (applied) | P1, P4, P37 |
| A30 (c) fix on unidentified build | gate; К door | kept: G5.2 debt, door an identified rerun (a found command counts) or her word | P34 |
| A30 (c) report line | А | changed: facts Not proven entry | P34 |
| A30 (c) causes | Д | kept, `other` included | P34 |
| A30 (c) modes | Ж | kept | -- |
| A30 (d) bars | И | left: the factory's own acceptance | P39 |

## 4. Third question

Written into the cards (P17, P28, P39), one answer per tool each card extends (these cards own no tool of their own); `stand.py`'s lease reason is in A29 (p1c A29). No disagreement with the plan's table.

## 5. Amend lines of brief section 3

| line | taken | where |
|---|---|---|
| p1a A28 | as given | P6, P12 |
| p1c A28 | adapted: A28 has no `parallel_max`; its К item is `follow_up_max`, a loop threshold with a door (T7) | P8 |
| PL24 | as given; kind named by p2c's list (T1) | P10 |
| p1a A29 | adapted: PL14 (later, W-235) replaces "facts item"; the story effect reaches the facts as `not proven` | P20 |
| p1b A29 | already applied in C3-6 (`stand` row: A29 fields any); the new field `reset_timeout_s` falls under it | P18 |
| p1c A29 | as given: `parallel_max` key; the lease's reason | P21, P28 |
| PL14 | as given | P20, P27 |
| p1a A30 | as given: cut rule, `tail_by`, D1 surplus go; "never hidden" stays (facts list, kept-fixed row); "Cost" a facts item | P29, P31, P33-P38 |
| p1b A30 | already applied in C3-6; A30 cites it | P30, P32 |
| p1c A30 | checked against А with p1a: G5.2/G6.2 readings kept (gate), C3-5 rows -> facts | P34 |
| coordinator 08.12 (gate count after X7) | as given; section 6 pin fixed with it (same class) | P1, P42 |

## 6. Edges with invariants

- Stand lease reason named: A29's third question (P28). INVARIANT: no lease where no parallel launch shares a stand (`free`, `stand` absent).
- `parallel_max` a key the project practice replaces (К): P21. INVARIANT: live claims never exceed the key's value; absent -> the stage row's value.
- A factory cause answered pass -> the `passes` row plus a `factory_findings` row `kind: factory_cause_passed` in her words (PL24): P10. INVARIANT: none in comparison or night (no `passes` row exists, frame 2a); `source_unreadable` keeps FR-50's three answers.
- The report cut rule, `tail_by` and the D1 surplus go (p1a A30): P29, P33, P35-P37, P40-P42. INVARIANT: no list, document or form is cut anywhere in part 8 (other "cut" words there name A1's launch cut or "never cut" -- estimate, not verified: Grep `cut` over part 8 after the apply).
- A row she must decide on is never hidden: P33. INVARIANT: code lists every such row (facts), the critic holds the document to the list, no budget exists.
- `other` cause: INVARIANT: no `critical` question is refused for its cause id; a factory cause in the table still owes `tried`.
- Raised wall cap: INVARIANT: a launch with a sign of life within the larger of 7200 s and its cap is never launched twice.
- `reset_timeout_s` unreadable -> 600, printed; never 0 (that would tear every reset).
- `unprotected`: INVARIANT: no result from a launch on a broken lease file reads as proven.
- Gate rows: INVARIANT: 45 stays 45; this part adds none.
- `record` run (r1, U1; r2, U21; W-383): INVARIANT: a suspected bug is never dropped for want of evidence; with none it reaches G5.P shown `by the agent's word, no proof` (C4-4's `proof: agent_word`) with steps or `not repeatable: <why>`; neither -> G5.3 debt.
- `walks:<n>` (r1, R2): INVARIANT: a positive integer is read as given, never narrowed; only a malformed value reads `one`.

## 7. Readers of every touched file

Touched: part 8 only (this draft is the second file, written once). Facts line quoted: "code readers of the spec files | python -B forge/tools/dispatch.py context --all --owns <spec files> | forge/board/plan.json, forge/refs.json (ids and headings stay)". `forge/board/plan.json` -- unchanged (no card id changes); `forge/refs.json` -- unchanged (no heading added or changed; the draft has no `### A…` heading). Blind-spot Grep over READER_ROOTS less RECORDS (`dispatch.py`: roots `forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`; RECORDS `forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`): pattern `spec-part8|follow_up_max|tail_by|stand_reset_timeout_s|claim_stale_s|story_spend_warn`, -i, glob `!forge/specs/**`, main checkout -> 2 files (`forge/board/plan.json`, `forge/refs.json`), both above. Positive control, same shape: `spec-part3\.md` -> 4 files (the same two plus `forge/owner-words.yaml` and a `logs/journal/` file, both RECORDS). Transitive: the cards' tool readers are unbuilt files (`ls factory` = RULES.md, data); readers of the named data files stay as part 8 section 6 lists them, with P42. Stale base: environment check is outside this role's tools -- a tier with Bash is needed.

## 8. Small choices closed

- Old quotes of a whole long bullet (P33) or a run inside a line (P35) are named by their two ends, each found once (the p1a form "the one line starting ...").
- `reset_timeout_s` lives in key `stand` (an A29 field), not a new C3-6 key (ruling Б: no key per wish; the C3-6 row covers "A29 fields").
- `stand_wait_s` stays a frame 8 row (her question is the door); `walks:<n>` moved to P43 (r1, R2).
- `cost` reaches the facts from `dashboard.py --out` (one counter), not a second count in `docs_build.py`.
- An unknown way id in `--tried` is kept, not refused: the cause's own ways still decide the check.

## 9. Trail

- Read: brief, plan, seams, tools table t-9587, part 8 at base (whole); t-9214 rows A28-A30; p1a/p1b/p1c section 5; L-15 PL table and E list; apply review S-a; applied C3-5 and C3-6 rows (Grep); frame section 8 data rows (Grep).
- Measured by me (Grep, worktree): every Old of P1-P42 matched once in part 8 (`-o`, content; each quoted run listed once). Frame gate rows `^\| (X|G|D|W)[0-9]` -> 40 (S-a's count). `forge/budgets.json` `gate_rules` ceiling 45. C3-6 already carries `source_must_be` for the warn keys and `stand`'s A29 fields (`any`). `factory_findings` kinds `factory_cause_passed`, `unprotected` in the L-15 draft (PL24, PL14, E8).
- Estimates: this file's size -- `wc -c forge/specs/20261208-spec-walk-p3c-draft.md` (the Lead runs it; written to stay under 40000); `python -B forge/tools/refs.py check` with the draft in place (the Lead runs it).
- Not read: parts 4-3, 5, 6, 7, 10 beyond Grep; the p2c draft (not yet written: kinds named from the L-15 draft, T1).
- r1 read: verdict t-9624, seams U1-U12, W-379 (kind `word`, scope factory; `open` names C4-4, G4.5, the p2b round), part 8 at cd2b6e0 at the pins, frame `refused` row. Grep `-o`, part 8 at cd2b6e0: each new Old once (P11, P40-P43); `resume` is A28 (a)'s own word and C4-1's command (part 7).

## 10. Forks

F1, F2: closed by U12, (a) each.

- **F1** (writer of part 8's non-card sections). Brief section 2 names cards only; part 8 sections 1, 4, 5, 6 restate A28-A30 and the gate count, and nobody else writes part 8. (a) p3c writes them (P1-P5, P40-P42), as this draft does; (b) the Lead applies them himself in phase 5. Rec (a): one writer per file, and the coordinator's amend already names section 1.
- **F2** (C3-5 body, a phase-1 card not mine). A30 adds facts item `cost` and defines the decision-rows list; under "edits go into card text" (plan, Решила сама 2) C3-5's body should say so. (a) the Lead applies, in C3-5's `docs_build.py facts` bullet: after "reads the live record through `record.py load` and key `docs_place`," insert "and the story figures of `dashboard.py --story <s> --out` (A30)," and after "rows awaiting the person's decision" insert " (defined in A30 (b))", and in the list add "; Cost (A30)" after "Goes outward (per result kind, C3-7)"; (b) leave it to A30's amends line until the amended-by pass. Rec (a): one text a builder reads.

## 11. Fix log (r1)

- R1: fixed (U1, W-379) -- P11 cites C4-4, carries U1's A28 sentence; G5.3 row, test row; sections 1, 3, 6, P17.
- R2: fixed, option (a) -- P43, P26, P40, sections 3, 6, 8.
- R5: fixed -- P41 (A1 entry `cost`), P42 (`--names`); same class: P40, section 4's "A30 D1" line.
- R6: fixed -- P8's door names `resume` with her words, the road A28 (a) already names.
- R8: not fixed, by the Lead's note -- a note in section 10; A36 is p2f's.
- U1: fixed, as R1.
- U2: not this draft's. Analog, not fixed (non-goals): P20 cites C4-9 for the `unprotected` row; the kinds file is now C3-1's.
- U3: not this draft's.
- U4: not this draft's.
- U5: not this draft's; P17's `stops_waived` cite unchanged.
- U6: no amended-by line here.
- U7: not this draft's.
- U8: not this draft's; P34 unchanged.
- U9: holds -- no line reference here (verdict).
- U10: not this draft's.
- U11: not this draft's.
- U12: fixed -- F1, F2 closed (section 10); the Lead applies F2's text.
- W-383: fixed -- no evidence -> still reaches G5.P, marked; P11, sections 1, 6.
