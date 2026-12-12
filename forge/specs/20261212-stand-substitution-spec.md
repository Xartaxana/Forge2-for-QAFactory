# Spec: stand substitution (audit fixes plan item 16; t-10183PKP, designer draft r0; fix round r1 t-10191PKP)

## Revision r1

r1 Lead edit after re-review t-10195PKP: R-1 one `stand_substitute` per V -> c2, c5, E; R-2 new pair a8 (BUILD RULE) -> E; R-3 c6 NEW as a double-backtick span.

Review forge/specs/reviews/20261212-stand-substitution-review.md (rulings F1-F7 all (a)), each fix as written: F-1 -> build equal at use, probe at use, rows, residual -> a2, c2, p3, a4, a5, c4, c5, section 1, E; F-2 -> `stand_substitute` in C4-6 -> c1, y1, N1 owns, E; F-3 -> c2, E; F-4 -> c6, E; F-5 -> a6, section 1, E; F-6 -> a2, E; F-7 -> section 1, a2 FACTS, a4, E; F-8 -> section 1 Edges; F-9 -> B Form; F-10 -> Readers.

## Revision r0

First draft; no review yet. Pairs are written for the recommended option of each fork (Forks); a ruling for another option names the pairs and keys it drops or changes.

Brief: forge/specs/20261212-audit-fixes-plan.md row 16 (P1; owner's word W-526PKP: audit fixes run in parallel); audit forge/specs/reports/20261212-audit-light-qa-factory.md section 4 (the lake and the no-way-round rows, the paragraph "Предложение"); seams forge/specs/20261212-page-specs-lead-rulings.md, "Audit wave 2 seams" S1-S4. Form: forge/specs/20261211-test-data-page-spec.md. All OLDs quote HEAD; every OLD hit once (trail). Page text English ASCII, LF.

designer: this file (r0, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (designer draft of an audit fix node, no card carry rows).

## 1. Scope, nodes, invariants, variety

Goal: when the stand a check names is busy or down, another stand is used only when it was allowed for that check (the person's word or the project's knowledge) and compared equal BEFORE the check; the stand actually used and the original obstacle are both kept; a check that needs its own stand (the control case: only A will do) is never closed by a result from elsewhere and stays open; a busy reading is read again at use. Who allows: the person (`answer:<qid>`) or the project's knowledge (`knowledge:<entry id>`, a practice found and read at use); who judges equality: the performer that lists the substitute, checked by the critic of that stage (P27); code checks presence, joins and order only.

Where it lands (S1: this spec owns the body of factory/craft/stand.md outside `How checked`, A9 in part4-2 and A29 in part8):
- the `stand` page: the judgment, for every path (free request, flow, agent-led): pairs p1-p4;
- A9 (part4-2): the record side, one home -- SUBSTITUTE RULE: a check's `substitutes`, the run's `in_place_of` and `obstacle`, the counting, the facts line: pairs a1-a7;
- A29 (part8): the lease side -- a listed free substitute taken at the take in place of a busy unit, the busy unit read first at every take: pairs c1-c7;
- part3: A9 added to three `amended by:` lines (F4 (a)): edit x1;
- part3b: `stand_substitute` in C4-6's A29 kinds (F-2, the F4 form): edit y1.

Nodes (lands after the definition spec, before item 12, S3; one commit):
- N1 page and spec text. owns: /home/user/Forge2-for-QAFactory/factory/craft/stand.md (body outside `How checked`), /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part4-2.md (card A9 only), /home/user/Forge2-for-QAFactory/forge/specs/20261126-forge2-light-factory-spec-part8.md (card A29 only), /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part3.md (three `amended by:` lines, F4 (a)), /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part3b.md (C4-6's kinds list, one line, F-2). Text: B, D.
- N2 witness. owns: scratchpad/<task>-1/ only; runs /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged: `python3 -I <witness.py> <root> forge/specs/20261212-stand-substitution-spec.md`.
- No tool code here: `stand.py`, `run_stage.py`, `run_tests.py`, `evidence.py`, `record.py`, `exit_check.py`, `docs_build.py` are unbuilt (Glob `factory/**/*.{py,go,yaml}`: 3 data files, no tool); their builders take the A9/A29 text as amended here (the owns lines of A29 and C4-4 already name those tools).

DoD: each OLD hits once (`grep -cF`) on its file as the definition spec's landing left it (S3; that spec touches none of these files); witness PASS over E; stand.md: no byte > 0x7F, no CR, `## How checked` and its body byte-identical to HEAD (`git diff` shows no hunk inside it); `wc -c` of stand.md before and after in the report; `git diff --stat` shows only N1's owns; the test-data spec's landed stand.md keys still hold (its witness over `factory/craft/stand.md` only: `python3 -I <witness.py> <root> forge/specs/20261211-test-data-page-spec.md stand.md`).

test: (strongest first) witness over E (N2) | expected from: audit section 4, plan row 16, this spec E; a live run with a busy stand is item 15's matrix and item 18's hand assembly (for-lines below), outside this spec.

Invariants touched -> check (frame section 1; factory/RULES.md):
- AR-27/AR-28, P21: an unknown never passes -> a condition unknown is "not equal" (p3); a substitute `unknown` is never taken (c2); an undeclared or late-listed substitute is never counted (a2). DoD: E keys on those three phrases.
- AR-29, P27: code judges presence, joins, order; meaning by a critic -> a2 states code checks only `substitutes` presence, declared variant, `seq` order, `in_place_of` match; equality and scope of the allowance are the critic's. DoD: E key "code checks presence and joins only".
- Universality precedence (her word -> found practice -> default; a practice never widens rights) -> allowance by her word or a knowledge entry, a variant's `account` her word only (a2, A10 list (3)); no factory default substitute. DoD: E keys "never the factory's".
- RULES Minimal code, the gate boundary ("a gate names the exact open checks and holds only the work that depends on them") -> the control check stays open, the rest goes on (p3, a2, c2). DoD: E keys "the work that does not need that stand goes on", "only `stage` will do" (K12).
- RULES Continuity, every field read has a producer -> `substitutes` written by the check's planner through `record.py`; `in_place_of`, `obstacle` by `run_tests.py`/`evidence.py` flags; read by `result_per_obligation` and `docs_build.py facts` (a1, a2). DoD: E keys on the flags and the facts line.
- RULES Identity and evidence (execution is not coverage) and A9's BUILD RULE -> a result on a substitute names its variant, the build rule applies within it (a2).
- RULES One action, one way; P31 -> one home (A9 SUBSTITUTE RULE); A29 and the page cite it; a stand outside key `stand` is declared as a variant first, never named free-hand (a3, F7).
- RULES Refusals and doors -> `--in-place-of` without `--obstacle` refused naming its door (a2).
- AR-10 told at entry -> the take's block line tells the performer the flags to use (c2).
- RULES Text shown to a person -> the facts line is person text: `allowed by` names her answer or the knowledge entry by its words, not a bare id.
- RULES Contracts between code and roles -> `substitutes` is emitted by the planner's own `record.py add|revise` of `checks`; `--obstacle` by the performer's own run.
- R8 (rulings), P32 -> the page says "where the work keeps its results (on a flow, the story record)"; no stage word on the page.

Checks added or altered (owner, class):
- a `substitutes` entry names a declared variant other than the check's own, an `allowed_by` of form `answer:<qid>` or `knowledge:<entry id>`, and `compared` words -- data, shape/xref (a bad one accepted, never counted: no mid-stage refusal, as C3-3 K8).
- a row on V counts for a check naming W only with `in_place_of: W`, V listed, the listing first in a revision before the row's start, the row's build equal to W's current measured one -- data, xref (`result_per_obligation`, G4.2, G6.2).
- `--in-place-of` needs a non-blank `--obstacle` -- data, presence.
- the take of a listed free `known` substitute, the named unit read first -- data, safety (P13; A29's lease class).
- the two stands are equal for this check and the allowance covers it -- judgment (the critic of the stage that wrote the listing: G3.C at plan; P27).
- the allowance itself -- intent (the person) or a knowledge entry she or the practice gave.
- the page's three rules -- judgment (the critics of the sets holding `stand`, P27); criteria are item 12's (for-line).

Direction of error: `result_per_obligation` takes a more consequential role -- it may now count a green from a variant the check does not name. Every missing piece errs toward open: no listing, a listing after the row, no or another `in_place_of`, a row's build other than W's current measured one (F-1), an undeclared substitute -> not counted, named in Not proven. Residual named: a `compared` the critic wrongly accepts lets a green on an unequal stand count; the facts line `run on <V> in place of <W>` shows it to her; a performer that skips the probe leaves W's current build at its plan reading. Adversarial inputs (K12, K18): listing written after the run; `in_place_of` naming another check's variant; a listing naming the check's own variant; `allowed_by` naming an answer about another check (presence passes, the critic judges scope); a substitute `unknown` or busy; the named unit freed between two takes; a group mixing listing and non-listing checks; a blank or 64 KB obstacle; comparison mode (nothing asked).

Variety walk (frame section 1): axis 7 (stand keys): held by key|role -- substitutes are declared variants of key `stand`, listed per check by the role from her word or a knowledge entry; unknown value (no allowance found) -> no substitute, the busy road and the `stand_busy` question as before. Axis 9 (stops, question forms): variety: none -- no form or option added; `stand_busy` unchanged. Axis 11 (groups): held by role -- a group mixing listing and non-listing checks waits whole (residual named, the plan may split it); no new group rule. Axes 1-6, 8, 10, 12, 13: variety: none -- no language, runner, surface, source, destination, host, language of documents, risk or migration value is read.

project differs: which stand may replace which, for what kind of check -> her word or a project knowledge entry, read at use, listed per check by its planner; never a factory default. Where a stand's busy state is read -> the lease at the take (A29); a source the project's knowledge names (a booking channel) by the performer at use, as the `stand` page says (residual named: a unit booked there and free in the lease is taken). What the comparison covers -> goal, build, settings and flags, data, account and rights, plus what the project names. Another stand outside key `stand` -> declared as a variant first (found practice or her word; `account` her word). Field, flag and journal event names -> n/a -- package-internal.
free agent: no -- a free agent under time pressure runs on whatever stand is up and reports a pass (`estimate, not verified`; the audit's lake example); the page asks it to check allowance and equality first, keep the obstacle and leave a check that needs its own stand open; the A29 take only spares a flow a 1800 s wait for a stand already allowed.

Edges (where each lands): A busy, B allowed and equal (p3, a2, c2); nothing allowed -> busy road as before; only A will do (p3, a2 K12); A down -> probe at use, a run on the unheld B unit (a3); A free again (c2); B `unknown` or busy (c2); listing after the result (a2); B outside key `stand` (a3, F7); free request with no record (p3); comparison/night (c2, c6); C2-8 autonomy case 3 ("another stand" by her answer) unchanged: her answer is the allowance; A redeployed after the listing (a2, c2, p3; F-1); a check naming no variant counts on any declared variant (C3-3 K15) and lists none; the page still asks the obstacle kept (residual named).

Contradictions in the brief:
- K1 "forks as questions, never decided" vs "pairs against HEAD": pairs follow the recommended options; a ruling otherwise drops the named pairs (Revision r0 line).
- K2 the designer rule asks to quote the Lead's readers list; the dispatch carries none -> Readers answered from my own Grep (trail).
- K3 keeping the obstacle and counting a substitute in a flow needs C3-1, C3-3, C3-5 fields and readings, outside S1's three passages -> by A9's `amends:` line (the frame form) plus three `amended by:` back-links (F4).
- K4 stand.md says a blocked area "is never routed around"; the audit wants an allowed equal stand used -> p2 reconciles: the block stays named.
- K5 the DoD line says "the critic builds a scratch tree and runs the witness", the designer has no shell -> verification here is Grep only.

## B. Old/new pairs (node one)

Form: OLD verbatim (in a backtick span; text between the outer spaces of a double-backtick span when both are there, else between the backticks); NEW replaces exactly the OLD; untouched text stays byte-identical. A multi-line NEW is a fenced block.

### Pair p1: stand.md, Outcome
OLD: `You know what stand you are on, whether it is safe to break, and what each check needs from it before step 1.`
NEW: `You know what stand you are on (and, when it is not the one a check named, why and on whose word), whether it is safe to break, and what each check needs from it before step 1.`
("before step 1. A block names its owner" stays: the test-data spec's landed key.)

### Pair p2: stand.md, Craft, the blocked area
OLD: `It is never routed around and never skipped silently, and "chronic" or "pre-existing" is no reason to leave it.`
NEW: `It is never routed around and never skipped silently, and "chronic" or "pre-existing" is no reason to leave it; a check run on another stand allowed for it, chosen as the rules below say, is no routing around: its block stays named.`

### Pair p3: stand.md, Craft, three rules after the questions rule
OLD: `` - When the environments available leave a consequential observation unresolved, ask the person through the `questions-to-person` page; independent work goes on. ``
NEW (four lines, the first unchanged):
```
- When the environments available leave a consequential observation unresolved, ask the person through the `questions-to-person` page; independent work goes on.
- Another stand in place of the one a check names (busy, down) is chosen before the check runs, never after a result. It must be allowed for that check, by the person's word or by the project's knowledge (a practice you find, read again at use), and equal on what the check depends on: its goal, the build, the settings and flags, the data, the account and its rights. Probe both and compare; a condition unknown or different means not equal. Where a plan names each check's stand, it also names which others may replace it and who allowed each; a check that names none runs only on its own.
- When a check runs on another stand, keep both facts where the work keeps its results (on a flow, the story record): the stand it ran on, and what kept the planned one out (who held it or what failed, and when you saw it), with who allowed the other. A check that needs its own stand (its settings, its data, its deployment, a defect seen there), or whose other stand differs where it looks, is not closed by a result from elsewhere: it stays open, named with what it waits for, and the work that does not need that stand goes on.
- A busy or down stand is a reading at a time, not a fact, and so is an equal one: read it again from its source just before you choose, probe both again at use when the choice was made earlier, and use the planned stand once it is free. The project's knowledge keeps which stand may replace which, for what kind of check, and where to read whether a stand is free; never that a stand is busy.
```

### Pair p4: stand.md, Examples, the substitute and the control
OLD: `` A shared resource: two checks both edit the demo member's profile and the stand has one demo member: one `check_group`, the order of its check list as written. ``
NEW (the first line unchanged, a blank line, four lines):
```
A shared resource: two checks both edit the demo member's profile and the stand has one demo member: one `check_group`, the order of its check list as written.

Another stand in place of a busy one:
- Weak: "Stand one was busy, so I ran the booking check on stand two: it passes."
- Good: "Ran the booking check on stand two in place of stand one: stand one was held by the nightly load run at 10:40 and still at 10:55. Stand two is allowed for screen checks by the project's environments page; both run build 4.2.1 with the same flags; its own demo member has the same role."
- Only stand one will do: "The check is that the payment sandbox flag on stand one is off. Stand two keeps its own flag, so its result says nothing about stand one: the check stays open, waiting for stand one; the rest of the run goes on."
```

### Pair a1: part4-2, the stand-probe card, amends line
OLD: `"no environment" with what was tried; critic t-10078PKP).`
NEW: ``"no environment" with what was tried; critic t-10078PKP); C3-1 `checks` + `substitutes`, `runs` and `evidence` + `in_place_of`, `obstacle`; C3-3 `result_per_obligation` reading (a row on a listed substitute); C3-5 facts (the substitute line); C4-4 `run_tests.py` and `evidence.py` flags `--in-place-of`, `--obstacle`: the SUBSTITUTE RULE below (audit fixes plan item 16; the page text is A29's `amend:A29` list).``

### Pair a2: part4-2, the stand-probe card, Delivers (the SUBSTITUTE RULE)
OLD: `C3-2, C3-3, C4-1, C4-4 and A30 cite this rule and restate none of it.`
NEW: ``C3-2, C3-3, C4-1, C4-4 and A30 cite this rule and restate none of it. SUBSTITUTE RULE (audit fixes plan item 16; the one home of a check run on another variant than it names; A29 (b) and the `stand` page cite it): a check (C3-1 `checks`) that names a `variant` may list `substitutes`, each {`variant`: a declared one, not its own; `allowed_by`: `answer:<qid>` (her word) or `knowledge:<entry id>` (a project knowledge entry, a practice found and read at use, P5); `compared`: words naming the check's goal, the build, the settings and flags, the data, the account and its rights on both, read from `stand.py probe` of both}, written before any run of that check by its planner or a later revision of its row (C3-1's revise road); a variant's `account` stays her word (A10 list (3)), so a substitute whose account the key does not give is not equal for a check that signs in. `run_tests.py run|record` and `evidence.py capture` take `--in-place-of <w> --obstacle "<words>"` beside `--variant <v>` and write `in_place_of`, `obstacle` on their row (stored whole, never cut); `--in-place-of` with no or blank `--obstacle` -> refused (`refused: --in-place-of needs --obstacle; door: name what kept <w> out and when you saw it`). COUNTING (`result_per_obligation`, G4.2, G6.2): a row on variant V counts for a check naming W only when the row's `in_place_of` is W, V is a live entry of the check's `substitutes`, and that entry first appears, unchanged, in a revision along the check row's `supersedes` chain whose `seq` precedes the row's start; the build rule applies within V, and the row's build equals W's current build when W has a measured one (else not counted, "substitute on another build: <b>, <W> current <c>"); otherwise as before, "<green or red> on another environment: <V>, check names <W>"; an entry written after the row -> "substitute named after the run: <V>"; a substitute the key does not declare -> accepted (no mid-stage refusal, as C3-3 K8), never counted, "substitute <V> not declared". A check with no `substitutes` is closed only on its own variant: a result elsewhere leaves it open in Not proven, naming what it waits for (the control case). FACTS (C3-5): per check closed on a substitute, `run on <V> in place of <W>: <obstacle>; allowed by <allowed_by>`, `allowed by` naming her answer or the knowledge entry by its words, not a bare id (person text); the check's own variant stays named. Code checks presence and joins only (AR-29): whether the two are equal and whether the allowance covers this check is the critic's of the stage that wrote the listing (G3.C for the plan's; P27), never the factory's default.``

### Pair a3: part4-2, the stand-probe card, edges
OLD: `` probe timeout -> liveness `timeout`, the block still printed. ``
NEW: ``probe timeout -> liveness `timeout`, the block still printed; the variant a check names busy or down and a substitute listed -> the SUBSTITUTE RULE: busy is read again at each take (A29 (b) SUBSTITUTE), down by `stand.py probe` at use, and the named variant once free again is used; nothing listed -> as before (A29's busy road; a down stand is a block with its owner, the `stand` page), never a result elsewhere counted; a substitute of unknown state -> not used until known (A29 (c)); a substitute listed after a result was written -> counts only for rows started after it; a stand outside key `stand` -> declared as a variant first (a found practice or her word; `account` her word), never named free-hand on a row (one road).``

### Pair a4: part4-2, the stand-probe card, keys
OLD: `` an earlier `default` run still counted (W-402JGZ). ``
NEW: ``an earlier `default` run still counted (W-402JGZ). K12 (audit fixes plan item 16) CHK-1 names `stage` and lists `substitutes` [{`stage2`, `answer:Q-3`, compared}] at plan: a green on `stage2` run with `--in-place-of stage --obstacle "held by S-2/tests since 10:40, read 10:55"` -> counted, the facts' line names both variants, the obstacle and Q-3 by its words; the same green with no `--in-place-of` -> not counted, "on another environment"; the entry written after the run -> "substitute named after the run"; `--in-place-of stage` with a blank `--obstacle` -> refused with its door; CHK-2 names `stage` with no `substitutes` (only `stage` will do) -> a green on `stage2` leaves CHK-2 open in Not proven; a substitute `stage9` not declared -> accepted, not counted, named; `stage` redeployed after the listing -> not counted, "substitute on another build".``

### Pair a5: part4-2, the stand-probe card, test
OLD: `probe per variant (the counting rows are C3-3's G6.2 build-rule rows)`
NEW: ``probe per variant (the counting rows are C3-3's G6.2 build-rule rows), substitute flags {`--in-place-of` with an obstacle written, blank obstacle refused, a 64 KB obstacle stored whole} and substitute counting in `f/tests/test_exit_check.py` beside G6.2's rows {listed before -> counted, listed after -> not, no `in_place_of` -> not, no `substitutes` -> open, undeclared -> named, `stage` redeployed after the listing -> not counted, substitute on another build} (K12; audit 20261212 section 4)``

### Pair a6: part4-2, the stand-probe card, project differs
OLD: `probe block layout -> n/a -- package-internal.`
NEW: `` which variant may replace which for a check -> her word (`answer:<qid>`) or a project knowledge entry (`knowledge:<entry id>`), listed per check, never the factory's default; where a stand's busy state is read -> the lease at the take (A29); a source the project's knowledge names (a booking channel) by the performer at use, as the `stand` page says (residual named: a unit booked there and free in the lease is taken); what the comparison covers -> goal, build, settings and flags, data, account and rights, plus what the project names; probe block layout, substitute field and flag names -> n/a -- package-internal. ``

### Pair a7: part4-2, the stand-probe card, free agent
OLD: `on a variant with no build source it counts greens as a free agent would, named "build not identified".`
NEW: `on a variant with no build source it counts greens as a free agent would, named "build not identified". On another stand it asks, as a careful free agent does, whether that stand is allowed and equal before the check and says which stand it used and why; the record keeps the planned variant, so a check that needs it is never closed from elsewhere.`

### Pair a8: part4-2, the stand-probe card, Delivers (BUILD RULE meets the SUBSTITUTE RULE; r1 re-review R-2)
OLD: `another variant's measured build changes nothing for it.`
NEW: `another variant's measured build changes nothing for it, save the named variant's for a row run in place of it (SUBSTITUTE RULE).`

### Pair c1: part8, the one-launch card, amends line (the page rule list)
OLD: ``key `stand` `sharing` stays per lease unit (LEASE UNIT, (b)), never per resource;``
NEW: ``key `stand` `sharing` stays per lease unit (LEASE UNIT, (b)), never per resource; a check runs on another stand only when it was allowed for it and compared before the check, the stand used and what kept the planned one out are kept, a check that needs its own stand stays open, and a busy reading is read again at use (audit fixes plan item 16; the record side: A9 SUBSTITUTE RULE); C4-6 journal kind `stand_substitute`;``

### Pair c2: part8, the one-launch card, (b) STAND LEASE, the SUBSTITUTE take
OLD: `While one group waits, independent work can proceed.`
NEW: ``While one group waits, independent work can proceed. SUBSTITUTE (audit fixes plan item 16; the record side and the counting: A9 SUBSTITUTE RULE). At S5 (i), before the busy road, for each busy unit U of this take: when every check of this work that names U lists in `substitutes` a variant whose unit V is free and `known` at this take, the launch takes V in place of U (per check its first such entry in list order, so one work may take several units; all or none, as above, in the same L2 hold), journals one `stand_substitute` per V taken {U, V, its checks, `obstacle`: `<U> held by <story>/<stage>[/<group>] since <ts>; read <ts>`}, and its block says `stand <U> busy (<obstacle>); checks <ids> run on <V>, listed for them: probe <U> and <V> (stand.py probe), then run with --variant <V> --in-place-of <U> --obstacle "<obstacle>"`. U is read first at every take, so a U freed since the last take is taken and no substitute is used. Not taken: a V `unknown` (its own reset road, (c)), busy, or not declared -- the busy line names it and its state; a work with one check naming U and listing none (only U will do) -> the busy road whole, `stand_wait`, then `stand_busy` (residual named: a group mixing both waits whole; its planner may split it). Nothing is asked for a listed substitute: it was allowed before the check, so comparison and night take it as any run. A down U (not held, failing its probe) is the performer's: a run on V as on any unheld unit, with A9's flags.``

### Pair c3: part8, the one-launch card, the busy step of the take
OLD: ``(i) busy (the sharing rule; a live launch holding an `unknown` unit is its sole holder, so it is busy too) -> L3 `stand_wait` once per wait;``
NEW: ``(i) busy (the sharing rule; a live launch holding an `unknown` unit is its sole holder, so it is busy too) -> the SUBSTITUTE take of (b) first (taken -> on as (ii) with the substitute's unit, L3 `stand_substitute` before `claim`); none -> L3 `stand_wait` once per wait;``

### Pair c4: part8, the one-launch card, keys
OLD: ``a claim with no `kind` -> a performer's.``
NEW: ``a claim with no `kind` -> a performer's. K18 (audit fixes plan item 16) `sharing: one`, story S-2 holds `stage`; group A's checks all name `stage` and list `stage2` (`known`, free) -> A takes `stage2`, `stand_substitute` journaled before `claim`, the block names `--in-place-of stage --obstacle` with S-2 and the time read; S-2 releases before A's next take -> A takes `stage` (read again), no substitute; `stage2` `unknown` or busy -> not taken, the busy line names it and its state, `stand_wait`; group B mixes a listing check and one with none -> B waits whole, `stand_busy` at 1801 s; in comparison mode the listed substitute is taken and nothing is asked; `stage` redeployed after the listing -> the block asks the probe of both; a green on `stage2`'s older build not counted, "substitute on another build" (A9).``

### Pair c5: part8, the one-launch card, test
OLD: `` `one` busy, wait 1800/1801 s, ``
NEW: `` `one` busy, wait 1800/1801 s, substitute {a listed free `known` one taken with `stand_substitute` before `claim`, the named unit free again -> it is taken, an `unknown` or busy substitute not taken, a mixed group waits whole, comparison takes it asking nothing, `stage` redeployed after the listing -> the block asks the probe of both, two checks listing different free substitutes -> both taken in one hold, one `stand_substitute` each} (K18; audit fixes plan item 16), ``

### Pair c6: part8, the one-launch card, project differs
OLD: `Comparison and night -> a busy or unknown stand stops the target, named (Ж).`
NEW: `` Which stand may replace which for a check -> her word or a project knowledge entry, listed per check by its planner (A9 SUBSTITUTE RULE), never the factory's; a listed substitute is taken in comparison and night too (allowed before the run). Comparison and night -> a busy or unknown stand with no listed substitute free and `known` at the take stops the target, named (Ж). ``

### Pair c7: part8, the one-launch card, free agent
OLD: `a torn run costs a reset or one question, never a silent green.`
NEW: `a torn run costs a reset or one question, never a silent green. A busy stand with a listed substitute costs neither: the take spares the wait for a stand the plan already allowed, and a check that needs its own stand still waits for it.`

## D. Spec edits (node one)

### Edit x1: part3, three `amended by:` lines (fork four, option a; insertions)
Add `A9` to the `amended by:` line of C3-1 right after `A7`; of C3-3 right after `A26`; of C3-5 right after `A7`. Nothing else in the lines moves. (C4-4's line already names A9.)

### Edit y1: part3b, the journal kinds list, one kind (F-2; the fork-four form, one line)
OLD: `` `stand_unknown`, `stand_reset` (A29)) ``
NEW: `` `stand_unknown`, `stand_reset`, `stand_substitute` (A29)) ``

### Needs in other passages (seam rule: a need, never a pair)
- for item 12: the `stand` page's How checked and its `critic_criteria` gain: a check run on another stand names that stand, what kept the planned one out and when, and who allowed the other; equality was compared before the check (goal, build, settings and flags, data, account and rights); a check that needs its own stand is left open, never closed from elsewhere; a busy reading is recent.
- for item 15: the matrix's busy-stand scenario has both branches -- an allowed equal stand (run there, the obstacle named) and the only-A control (left open, the rest goes on).
- for Lead (item 18, hand assembly; S4): the "busy stand" obstacle of success measure 1 is walked with both branches above.

## E. Acceptance keys (witness, node two)

td-1/witness.py: `present` lowercase substring, `gone` exact absent, `absent_re` no match; factory files ASCII, no CR; `global_counts` lines over factory/craft/*.md. No count of pages, rows or bytes (R5). The part3 key and the stand.md `How checked` stub key read the files at this landing (S3: item 12 changes the stub after it).

```json
{
 "factory/craft/stand.md": {
  "headings_in_order": ["## Outcome", "## Craft", "## How checked", "## Examples"],
  "present": [
   "(and, when it is not the one a check named, why and on whose word)",
   "before step 1. a block names its owner",
   "is no routing around: its block stays named",
   "is chosen before the check runs, never after a result",
   "by the person's word or by the project's knowledge",
   "its goal, the build, the settings and flags, the data, the account and its rights",
   "a condition unknown or different means not equal",
   "which others may replace it and who allowed each",
   "keep both facts where the work keeps its results (on a flow, the story record)",
   "is not closed by a result from elsewhere: it stays open",
   "the work that does not need that stand goes on",
   "a reading at a time, not a fact, and so is an equal one",
   "probe both again at use when the choice was made earlier",
   "never that a stand is busy",
   "another stand in place of a busy one:",
   "only stand one will do:",
   "follow the `test-data` page.",
   "not generated yet: the rules your work is checked against will be listed here."
  ],
  "gone": ["is no reason to leave it."],
  "absent_re": ["[A-Z]+-[0-9]+", "forge/", "amend:", "refs:", "slices:"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part4-2.md": {
  "present": [
   "c3-1 `checks` + `substitutes`, `runs` and `evidence` + `in_place_of`, `obstacle`",
   "substitute rule (audit fixes plan item 16; the one home of a check run on another variant",
   "`allowed_by`: `answer:<qid>` (her word) or `knowledge:<entry id>`",
   "written before any run of that check",
   "`--in-place-of <w> --obstacle",
   "refused: --in-place-of needs --obstacle; door:",
   "first appears, unchanged, in a revision along the check row's `supersedes` chain",
   "substitute on another build: <b>, <w> current <c>",
   "substitute named after the run: <v>",
   "substitute <v> not declared",
   "a check with no `substitutes` is closed only on its own variant",
   "run on <v> in place of <w>: <obstacle>; allowed by <allowed_by>`, `allowed by` naming her answer",
   "code checks presence and joins only",
   "never the factory's default",
   "busy is read again at each take",
   "k12 (audit fixes plan item 16)",
   "only `stage` will do",
   "substitute flags {",
   "which variant may replace which for a check",
   "where a stand's busy state is read -> the lease at the take (a29)",
   "whether that stand is allowed and equal before the check",
   "save the named variant's for a row run in place of it (substitute rule)"
  ]
 },
 "forge/specs/20261126-forge2-light-factory-spec-part8.md": {
  "present": [
   "a check runs on another stand only when it was allowed for it and compared before the check",
   "substitute (audit fixes plan item 16; the record side and the counting",
   "journals one `stand_substitute` per v taken",
   "u is read first at every take",
   "only u will do",
   "per check its first such entry in list order",
   "probe <u> and <v> (stand.py probe), then run",
   "c4-6 journal kind `stand_substitute`;",
   "the substitute take of (b) first",
   "k18 (audit fixes plan item 16)",
   "substitute {a listed free `known` one taken",
   "both taken in one hold, one `stand_substitute` each",
   "which stand may replace which for a check",
   "a busy or unknown stand with no listed substitute free and",
   "a busy stand with a listed substitute costs neither"
  ],
  "gone": ["so it is busy too) -> L3 `stand_wait` once per wait;", "Comparison and night -> a busy or unknown stand stops the target"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": ["amended by: a26, a7, a9, a22, a25, a27", "amended by: a26, a9, a23, a25", "amended by: a26, a7, a9, a22, a36"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part3b.md": {
  "present": ["`stand_unknown`, `stand_reset`, `stand_substitute` (a29))"]
 },
 "global_counts": {
  "never that a stand is busy": {"stand.md": 1, "others": 0},
  "is no routing around": {"stand.md": 1, "others": 0},
  "closed by a result from elsewhere": {"stand.md": 1, "others": 0}
 }
}
```

## Readers (each file this spec changes)

Lead's readers list: none in the dispatch (K2); each file answered from Grep (trail).
- factory/craft/stand.md -- readers by name (Grep `stand\.md|`stand` page|stand page|craft/stand` -i over READER_ROOTS less RECORDS: 7 files, owner-words.yaml dropped as a record): check-selection.md (`check_group` "by the rule on the stand page") unchanged; regression.md ("name the build or commit and the stand, as the `stand` page asks") unchanged, agrees; test-case.md (case needs; cleared obstacle) unchanged; test-code.md (rerun after an obstacle) unchanged; test-data.md (three links) unchanged, and its landed E keys on stand.md kept (DoD); craft-pages.yaml stand row (`read_when`, `statements` refs:A29, `critic_criteria`) unchanged -- the rule's card is A29 (c1), already the row's ref; criteria go to item 12 (D). part3 C3-2 `craft` cells (stand in `product`, `plan`, `tests`, `reds`) unchanged: the plan performer and its critic read the page at plan. Future: `context.py` pointer and `pages_check.py` (unbuilt) unchanged. part5, part6 A26, part10 -- name stand.md as a page: unchanged.
- part4-2, card A9 -- cited by C3-2, C3-3, C4-1, C4-4, A30 ("cite this rule and restate none of it"): unchanged, the new rule cites itself as its one home; C3-1, C3-3, C3-5 change by the amends line (a1) with back-links x1; C4-4 already names A9. Builders of `stand.py`, `run_tests.py`, `evidence.py` (unbuilt) read it. A29 (amends A9) -> changes in this spec (c1-c7).
- part8, card A29 -- cited by C4-1 (amended by A29), C4-9 (amends A29), part8 section 1 table (lease row: class safety, unchanged; the new take is under it); FACTORY section 10 (Russian summary of the lease) -> F6. C2-8's autonomy case 3 ("another stand" by her answer) unchanged.
- part3 `amended by:` lines -- read by the Lead's amended-by pass and builders of C3-1, C3-3, C3-5: one id added each.
- part3b C4-6 kinds list -- read by the builders of C4-6 and A29: one kind added (y1).
- Blind spots (critic.md, Review form and plan gate): transitive -- `context.py` prints the page by its `file` path (unbuilt); built path -- none new; pinned VALUE -- no count in E (R5); short stem -- `stand` searched as page-name forms; prose out of scope -- plan row 16, audit section 4, FACTORY section 10 (F6); stale base -- not measurable (no shell).

## Forks (questions to the Lead; none decided)

- F1 the flow mechanism. (a) recommended: a check lists `substitutes` before its run; the run row keeps `in_place_of` and `obstacle`; `result_per_obligation` counts a listed substitute; A29 takes a listed free substitute at the take (a1-a7, c1-c7). (b) the same record and counting, no A29 take: a busy unit still waits and asks at 1800 s; a substitute is used only by a launch already running (drops c2, c3, K18). (c) page only, no field: the obstacle is kept in prose; a check naming A is never closed on B in a flow (drops a1-a5, c1-c5; the audit's "chosen before the check" then holds only by discipline).
- F2 who may allow. (a) recommended: her word or a project knowledge entry; `account` her word only. (b) her word only (each new substitute costs one question). (c) also the performer's own comparison for a read-only check (faster; a practice widening rights, against frame Universality).
- F3 where the selection rule lives. (a) recommended: a prose knowledge entry (C3-6 entries, `applies`), copied per check by its planner into `substitutes`; no key field. (b) a structured field on key `stand` `variants` (`may_replace`) read by code: a C3-6 key row, an interview topic, a reader in A29.
- F4 passages outside S1. (a) recommended: A9's `amends:` names C3-1, C3-3, C3-5 (the frame form) and x1 adds the three back-links here (owns widen by three lines). (b) the same amends, the back-links left to the Lead's amended-by pass. (c) direct pairs in C3-1, C3-3, C3-5 text (owns widen to three cards).
- F5 the page's reach on the bug path (the audit's lake row is "on the way to a bug"). (a) recommended: no change -- action `prepare-stand` ("or check that the stand is fit") already puts the page on that line. (b) add `verify-fix` and `reproduce-report` to the stand row's `read_when` (R2), with the craft-pages `cost` re-measured (R5).
- F6 FACTORY section 10 ("Если окружение занято, ... стадия ждёт"). (a) recommended: the Lead adds one sentence in the landing round (a listed equal stand is used, the check that needs its own waits). (b) left as is.
- F7 a stand that is not a variant of key `stand`. (a) recommended: declared as a variant first (one road through key `stand`; its account her word). (b) a free-hand stand name on the run row, never counted by code.

## Small choices closed

- S1 no new option on `stand_busy`; the question is unchanged.
- S2 names: `substitutes`, `allowed_by`, `compared`, `in_place_of`, `obstacle`, journal event `stand_substitute`, flags `--in-place-of`, `--obstacle`.
- S3 an undeclared substitute is accepted and never counted, mirroring C3-3 K8 (no mid-stage refusal).
- S4 a substitute in state `unknown` is never taken (the unit's own reset road stays the only way to `known`).
- S5 the take is all or none per work, as the lease is; a mixed group waits whole (residual named).
- S6 the examples reuse the page's gym-class booking app; times and build numbers are made up; no tool or vendor named.
- S7 the page rule cites no card; the rule's card on the page's row is A29 (c1), so the statement map is unchanged.

## Sizes (estimate, not verified: no shell)

stand.md about 5650 B (the test-data spec's estimate after its landing) -> about 7800 B (+3 rules, +1 example block, +2 clauses); start load: nothing (read by action, W-515PKP). part4-2 +about 4100 B; part8 +about 2900 B; part3 +12 B; part3b +20 B (r1). This draft: 1000-character chunks counted by a multiline Grep (trail), under 40,000 B.

## Reading trail

Read whole: factory/craft/stand.md; audit fixes plan; rulings file; td-1/witness.py; factory/RULES.md. In part: audit 1-145 (sections 1-4); part4-2 1-40 (A7-A9); part8 1-87 (section 1, A28, A29); test-data page spec 1-58, 190-398 (form); part2b C2-4..C2-8; FACTORY section 10-11; frame section 1 invariants and variety walk; craft-pages.yaml stand row and `actions` ids. Grep: card headings A9, A29; `variant` over the card parts and its context in part3 (C3-1 fields, C3-3 `result_per_obligation`, K8, K15); `decisions` row (its code check ties it to her free words: not used, hence the new fields); `knowledge:<entry id>` form in C3-1; `amended by:` lines of part3, part3b (C3-1, C3-3, C3-5 lack A9; C4-4 has it); stand-page readers (7 files, control: the same pattern found test-data.md 3); `stand_busy|substitut` -i over the repo (113 hits, 38 files; control `substitut` found test-doubles); non-ASCII in stand.md 0 (control part8 15); READER_ROOTS in forge/tools/dispatch.py; Glob `factory/**/*.{py,go,yaml}`: 3 data files, no tool. Every OLD hit once: stand.md p1-p4 (4, one Grep), part4-2 a1-a7 (6 phrases, one Grep, plus "probe block layout" 1), part8 c1-c7 (each once; "a claim with no `kind` -> a performer's." once, the test line's form differs). New phrases over factory/: 0 (control "in place of" found 2 pages). Not run: `wc -c`, the witness, `json.load` of E (no shell).
