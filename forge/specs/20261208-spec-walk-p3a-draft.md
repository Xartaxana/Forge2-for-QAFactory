# Spec walk phase 3, p3a: cards A24 and A25 (part 5) -- designer draft (t-9614, 08.12.2026)

Brief `forge/specs/20261208-spec-walk-p2-4-brief.md` row p3a; plan v6 rulings А-Л. Target: `forge/specs/20261125-forge2-light-factory-spec-part5.md` (part 5). Each Old quote counted once in part 5 at `/home/user/wt/merge-20261208` (base cd2b6e0 per the dispatch: `estimate, not verified`, no shell; `git -C /home/user/wt/merge-20261208 rev-parse --short HEAD`).
designer: this file. manifest-skip: test -- spec text only, no factory code, no builder (as in phase 1). Cards in scope: A24, A25. No heading or card id changes; no heading starts with a card id.

## Revision r2 (t-9645)

One line per finding: fix log at the end (r1 t-9631: R3 touched section 1, a full rewrite; r2: F1 only). Texts the log names nowhere are unchanged.

## 1. Scope, invariants, checks, variety

**Scope.** A24 and A25 (A25 still deferred to the last phase by the owner's word of 26.11; its STATUS stands); part 5's gate-row pins (Lead's amend line, t-9607 S-a); part 5 sections 1, 4-6 lines restating A24/A25. B14 untouched but for the shared count line of the fix-round log.

**Invariants touched and how each holds** (frame section 1; `factory/RULES.md`):
- AR-29 / P27: code checks presence (a look row, a replay or `no_replay`, live `expects` ids, a facts list); meaning (does the report agree with its facts, does a run's outcome agree with its evidence, is an expectation taken from the screen) is the critic's. Change check: no New text gives code a judgment of wording or agreement (DoD 6).
- P26 / AR-7: manual-pass evidence is recorded by the tool, never by the agent; the agent with no capture tool gets the honest reason `executed by agent, no evidence: <why>`, and a replay never stands in for it. Change check: no New text lets an agent-written file count as G4.2 evidence (DoD 6).
- AR-15, P13 safety: one secret table scans every stored replay; a known secret is refused at intake (irreversible), unread bytes are refused at the outward exit (frame 2e, ruling Л). Change check: the secret refusal and its door survive in K2 and edges.
- Ruling Л / RULES "Every form of the factory is a default ... a limit on the project's content": no replay is refused for size or encoding. Change check: no New text refuses a script for size or encoding (DoD 6).
- Ruling К / RULES "Refusals and doors" (every ban names its door and the person's word, P13): `replay_rewrites_max` keeps the work, names the rest and takes a person's word.
- AR-4 and RULES "Delivery and reporting" (stored paths relative; Left with you lists every handed-over item, P21): replay paths relative; replays listed whole in Left to you.
- AR-27/AR-28: a changed or missing referenced script never runs as the recorded one; unknown stays unknown.
- P20, P24: unchanged (expectations from requirements; the in-story replay is not the project's regression).
- Gate budget: frame section 3 holds 40 rows after X7 (count of `^| (X|G|D|W)\d` in the frame at the base: 40), with part 4-3's five 45 = `forge/budgets.json` `gate_rules` ceiling 45. These cards add no row (A24: X1 filter; A25: G4.2 meaning). Change check: no new gate row in any New text.

**Checks added or altered** (owner; class):
| check | owner | class |
|---|---|---|
| `evidence.py replay`: no secret in the script read whole (S11), not empty, `{file}` present, `expects` live | data (code) | safety, shape, xref |
| a `stored: reference` replay is re-hashed before each run; changed or missing -> not run | data (code) | xref |
| `replay_rewrites_max` refuses one more superseding replay; door `no_replay` or a person's `--word` | data; the word: intent (the person) | shape (loop threshold), P13 door |
| facts lists "Looked at beyond", replays in Left to you, per-case replay | data (code counts and lists) | presence |
| the document agrees with its facts; a run's outcome agrees with its evidence | judgment (critic, accepted by the Lead's acceptance of the gate design) | judgment (P27) |

**Direction of error and adversarial inputs** (`evidence.py replay` keeps a gate role, now with a reference road): toward refusing for a secret (a stored secret is irreversible, a refusal costs a `no_replay` line); toward not running for a changed reference (a run of a script that is not the recorded one would be false evidence; the cost is one re-record). Adversarial inputs that stay refused or stopped: a secret past the first foreign byte of a non-UTF-8 script; a referenced script edited after recording; `--word` naming a performer-written or unanswered question; `--command` without `{file}`; an empty file.

**Variety walk** (frame axes): 1, 2, 4, 5, 8, 11, 12 none (nothing of theirs fixed here); 3, 6, 9 touched as P7 says; 7 unchanged (secrets only through `--needs-env` names, person-only, S10); 10 none (facts carry no language); 13 held (a first story uses the defaults `<story>/evidence/` and the default forms).

## 2. Passages (Old -> New)

### 2.1 Gate-row count (amend line of 08.12; part 5 head, section 1, section 4, F108, fix-round log)

P1. Old: `the frame holds 39 gate rows, 44 with part 4's five, one under F9's 45; the A24 argument "45 reached" replaced -> sections 1, 4, F108 (c).`
New: `the frame holds 39 gate rows, 44 with part 4's five, one under F9's 45; the A24 argument "45 reached" replaced -> sections 1, 4, F108 (c). Spec walk p3a (08.12.2026; apply review t-9607 S-a): after X7 the frame holds 40 gate rows, with part 4-3's five 45, exactly F9's ceiling (`forge/budgets.json` `gate_rules` 45) -> sections 1, 4, F108 (c) carry that count.`

P2. Old: `Gate rows: the frame holds 39 (section 3: X 6, G 29, D 3, W 1), with part 4's five rows 44, one under F9's budget of 45 (plan record 26.11 01:58); this part adds none`
New: `Gate rows: the frame holds 40 (section 3: X 7, G 29, D 3, W 1; X7 added by the spec walk phase 1, 08.12.2026), with part 4-3's five rows (G3.5, G4.6, G5.4, G6.4, D4) 45, exactly F9's ceiling (`forge/budgets.json` `gate_rules` 45; apply review t-9607 S-a); a new row in these cards would be over the ceiling and goes to the owner as a fork, never added; this part adds none`

P3. Old: `it would be the 45th row, the last of F9's budget (the frame 39 + part 4's 5 = 44, plan record 26.11 01:58; r1 correction of "raised to 46").`
New: `it would be the 46th row, over F9's ceiling of 45 (the frame 40 after X7 + part 4-3's 5 = 45; apply review t-9607 S-a, 08.12.2026; before X7 it was the 45th, plan record 26.11 01:58), so (c) needs the owner's word raising the ceiling (F9).`

P4. Old: `Not because the budget is full: the frame holds 39 gate rows, 44 with part 4's five, one under F9's 45 (plan record 26.11 01:58, the choice kept, its argument replaced; r1).`
New: `The budget is not the reason either, though it is now full: after X7 the frame holds 40 gate rows, with part 4-3's five 45, exactly F9's ceiling (`forge/budgets.json` `gate_rules` 45; apply review t-9607 S-a, 08.12.2026), so a new row here would need the owner's word (F9); the choice predates the count and stands (plan record 26.11 01:58; r1).`

P5. Old: `the gate-row count corrected in sections 1, 4 and F108 (c) (39, with part 4 44, one under 45; the X1 filter kept because less is told at entry);`
New: `the gate-row count corrected in sections 1, 4 and F108 (c) (39, with part 4 44, one under 45 -- after X7 40, with part 4-3 45, at the ceiling: spec walk p3a, 08.12.2026; the X1 filter kept because less is told at entry);`

### 2.2 Section 1 rows of part 5 that restate A25

P6. Old: `| a stored replay holds no secret, is text, within size, names live `expects` ids |`
New: `| a stored replay holds no secret (read whole, S11), is not empty, names live `expects` ids; over `replay_max_bytes` it is held by reference and re-hashed before each run; size and encoding never refused (ruling Л) |`

P7. Old: `Other axes: none (A24 moves a look inside a stage; B14 is forge-side).`
New: `Axis 3 also: a replay of any size or encoding kept (ruling Л); a runner form a helper, an exit-code verdict named (ruling Е). Axis 6: replays under key `evidence_place` (S2); report items are facts and default-form items (C3-5, ruling А). Axis 9: a person's `--word` passes the rewrite threshold (ruling К). Other axes: none (A24 moves a look inside a stage; B14 is forge-side).`

### 2.3 Card A24 passages

P8 (amends, C3-5 line). Old: `C3-5 test_report "Looked at beyond the requirements" (below).`
New: `C3-5: the `test_report` facts list and default-form item "Looked at beyond the requirements" (REPORT below; plan spec-walk ruling А, p1a section 5).`

P9 (Delivers, REPORT). Old: `REPORT: "Looked at beyond the requirements" has two groups: "at stage 2" (each beyond row of `product` with outcome and reason, or the `nothing_beyond` reason; when both exist the empty line is not printed) and "at stage 5" (r1's explore lines with the `stale` mark and the `exits` outcome, or `not done at stage 5: no goal named`); A4's question count over both.`
New: `REPORT (plan spec-walk ruling А; C3-5 as applied): the `test_report` facts (`docs_build.py facts`) gain the list "Looked at beyond the requirements", whole, in two groups: "at stage 2" (each beyond row of `product` with its outcome and reason, and the `nothing_beyond` reason with its tried list) and "at stage 5" (r1's explore rows with the `stale` mark and the `exits` outcome, or the fact `not done at stage 5: no goal named`); A4's question count over both, by code. The default form `test_report.md` gains the item "Looked at beyond the requirements" with the two groups; the performer writes it in the form taken (a project form names, orders and merges it its own way, C3-5); when beyond rows and a `nothing_beyond` both stand the form may leave the empty line out, the facts keep both; the critic judges that the section agrees with its facts (P27, G6.C).`

P10 (deps + the three questions). Old: `- deps: C3-1, C3-2, C3-3, C3-5, C4-1, C2-4, A1, A4, A21; F90 (a).`
New:
```
- deps: C3-1, C3-2, C3-3, C3-5, C4-1, C2-4, A1, A4, A21; F90 (a).
- project differs: how and where the performer looks (the product's start, its files and screens, the stand) -> its own way as a free agent; code checks only that each look is a row (AR-29); no stand -> a `not_done` row "stand unavailable" with the attempt (edges); the body of a suspicious look's question -> the bug form taken in C3-5's order (the person's word -> the project's form, found -> the default `q-bug-or-not.md`); the report section -> a facts list the performer writes in the project's report form (ruling А); the stage-2 bound -> A1's caps, defaults the person raises per stage or project (ruling К); the stage order `product` -> `plan` -> `reds` and the explore launch at `reds` only -> n/a -- the factory's own route (P31; plan "what stays hard"); `outcome` words, `kind: beyond`, the goal row, the leave filter, `--stage reds` -> n/a -- package-internal (rulings И, Д: the free words in `reason` and `--tried` are never refused).
- free agent: no -- a free agent also looks around before it plans; the card adds only that each look is written as a row while it is done and that stage 2 does not exit without a look row or a nothing-found with what was tried (presence, AR-29), inside the stage's existing caps; it prescribes no technique, template or count of looks.
- third question: no tool of its own; the lines it adds to other cards' tools: `exit_check.py` (X1 leave filter) -- gate; `record.py empty --reason` -- helper of the record form; `context.py` look line -- helper, prints and never limits; `run_stage.py` (no explore step after `product`) -- kept by the owner (W-353); `docs_build.py` -- helper, `facts` only (C3-5); `rows.py` W1 filter check and `pages_check.py` How checked -- helpers at the factory's build, never run in the project; all stay (plan spec-walk ruling З).
```

P11 (keys, K7). Old: `K7 the report shows the stage-2 group and `not done at stage 5: no goal named`;`
New: `K7 the `test_report` facts list the stage-2 group and `not done at stage 5: no goal named`; the default form `test_report.md` holds the item and no factory id (C3-5 K3);`

P12 (edges, modes). Old: `comparison/night -> the same, beyond questions answered from `answers/` by option or left open (A4);`
New: `comparison -> the same, beyond questions answered from `answers/` by option or left open (A4; ruling Ж: no pass, no outward permission, no new root); night -> waits for the night-mode card (plan phase 8);`

P13 (test). Old: ``f/tests/test_docs_build.py` rows beyond section {stage-2 rows, `nothing_beyond`, stage 5 no goal} | A4, this card.`
New: ``f/tests/test_docs_build.py` rows `facts` beyond list {stage-2 rows with outcome and reason, `nothing_beyond` with its reason and tried list, both standing -> both listed, stage 5 no goal} | A4, this card, ruling А.`

P38 (goal-row bullet, R4). Old: `and the report prints the row as the goal`
New: `and the `test_report` facts list the row as the goal (ruling А)`

### 2.4 Card A25 passages

P14 (STATUS, list of waiting amendments). Old: `its amendments to C3-1, C3-3, C3-5, C4-2, C4-3, C4-4, C4-8, pages C2-3 to C2-5`
New: `its amendments to C3-1, C3-3, C3-5 (with the `export-cases.md` item that was C4-8's line), C4-2, C4-3, C4-4, pages C2-3 to C2-5`

P15 (amends, C3-1 fields). Old: ``obligations`, `sha256`; the manual obligation's `results` row`
New: ``obligations`, `sha256`, `stored` (`copy|reference`, plan spec-walk ruling Л), `undecoded_at` (offset of the first byte that is not UTF-8; absent when the script decodes; never the scan's end); the manual obligation's `results` row`

P16 (amends, C4-4). Old: ``run_tests.py run` + `--replay <evidence id>`;`
New: ``run_tests.py run` and `run_tests.py record` + `--replay <evidence id>` (one binding on both roads, C4-4);`

P17 (amends, C3-5). Old: `C3-5 manual_pass_report per case, test_report "Left to you", `q-bug-or-not.md` section `unclear`;`
New: `C3-5 (plan spec-walk ruling А, p1a section 5): the `manual_pass_report` facts carry per case its replay with result or its `no_replay` why, its default form the item "replay: <path> (<result>)" / "no replay: <why>"; the `test_report` facts list Left to you gains "Replays to keep as regression" (the default form's Left to you item holds it); the `q-bug-or-not.md` default form gains the item section `unclear`;`

P18 (amends, C4-8 and frame 8). Old: `C4-8 `cases.md` per obligation; frame 8 data rows `replay_max_bytes` 262144, `replay_rewrites_max` 2.`
New: `C3-5 `export-cases.md` default form: the replay under its obligation (C4-8's `export_md.py` leaves, plan decision 3; the delivering performer writes the cases, C3-7); frame 8 data rows `replay_max_bytes` 262144 (the copy threshold: over it a script is kept whole by reference, never refused; ruling Л) and `replay_rewrites_max` 2 (a loop threshold with a door; ruling К).`

P19 (Delivers, WHEN, the store). Old: `copies it byte for byte into `<story>/evidence/<evidence id>/`, records sha256 and time, and writes the `evidence` row `kind: replay`, `obtained_by: evidence.py` (P26).`
New: `copies it byte for byte into `<evidence place>/<evidence id>/` (key `evidence_place`, C3-6, S2; default `<story>/evidence/`; a project evidence folder inside the granted roots is followed without a question), records sha256 and time, and writes the `evidence` row `kind: replay`, `stored: copy`, `obtained_by: evidence.py` (P26). A script over `replay_max_bytes` (data, 262144) is kept whole by reference, never refused (ruling Л: a limit guards only the factory's own store, a link in place of a copy): no copy is made; the row holds the script's own path (relative, under a granted root, AR-4), its sha256 and `stored: reference`; a script outside the granted roots is copied whatever its size. A script that is not UTF-8 is stored byte for byte with `undecoded_at`; the secret scan reads the whole script as phase-1 seam S11 decodes it (`surrogateescape`, escaped bytes mapped to U+F780..U+F7FF): every byte but the escaped ones, never only the part before `undecoded_at`; the escaped bytes count as unread content for `secrets` and `outward_write` (frame 2e): an outward delivery of it is refused at the outward exit, never at intake, door "the performer's decoded copy checked, or the person's permission naming the file".`

P20 (REPLAY RUN, the reference check). Old: `runs the row's command with `{file}` replaced by the stored path (cwd as any run),`
New: `runs the row's command with `{file}` replaced by the stored path (cwd as any run; a `stored: reference` row first re-hashes the script: changed or missing -> the run does not start, results `setup_stopped`, line "replay <id> changed or missing at <path>", door "record it again (`evidence.py replay`, superseding <id>)"),`

P21 (REPLAY RUN, the verdict source). Old: `An assertion-bearing replay records the tested obligation results from the matching runner form, or by exit code when no form matches (0 = every expectation in the script held; non-zero = red).`
New: `An assertion-bearing replay records the tested obligation results from a matching runner form (a helper, never a condition: ruling Е, C4-4), or by exit code when no form matches (0 = every expectation in the script held; non-zero = red); the run row says which (`summary: by exit code`), and whether the outcome agrees with its evidence is the critic's at the tests gate (G4.C, P27). A replay through the project's own tool is a `run_tests.py run --replay` run with the agent's command (`command_from: agent`: the critic's one re-run), or a `record --replay` run where code cannot reach the tool (proven only by evidence the critic opens, else kept and shown "by the agent's word, no proof", W-383); a probe replaces neither; the rest is C4-4's one text (U1), cited, never restated.`

P22 (NOT A THIRD KIND, the honest reason). Old: `the replay is evidence that the pass repeats; coverage counts it manual.`
New: `the replay is evidence that the pass repeats; coverage counts it manual. With no capture tool the manual verdict closes by the reason `executed by agent, no evidence: <why>` (C4-4, N8), never by the replay: a replay records that the pass repeats, never what the agent saw (P26); a replay recorded for such a case stands beside the reason and never replaces it.`

P23 (RED REPLAY, `unclear`). Old: `asked in `bug_or_not` section `unclear`, options `bug` / `not_a_bug` / `decide_later`.`
New: `asked in `bug_or_not` section `unclear`, options `bug` / `not_a_bug` / `decide_later` (the person may answer in her own words, kept verbatim, C4-3; a cause no row fits stays `other` with its own words, C3-3; ruling Д).`

P24 (HANDOVER). Old: `HANDOVER: test_report "Left to you" gains "Replays to keep as regression": per replay the stored path, the command, the `needs_env` names, obligation and requirement, last result; manual_pass_report per case "replay: <path> (<result>)" or "no replay: <why>"; C4-8 `cases.md` lists the replay under its obligation.`
New: `HANDOVER (ruling А; C3-5 as applied): the `test_report` facts list Left to you gains "Replays to keep as regression": per live replay its path (copy or reference), the command, the `needs_env` names, obligation and requirement, last result; the `manual_pass_report` facts carry per case its replay with result or its `no_replay` why; the default forms hold these as items (`test_report.md` Left to you; `manual_pass_report.md` per case "replay: <path> (<result>)" or "no replay: <why>"; `export-cases.md` the replay under its obligation), written by the performer in the form taken, the cases by the delivering performer (C3-7; C4-8's `export_md.py` leaves, plan decision 3); Left to you is kept whole in any form (P21), judged by the critic (G6.C).`

P25 (owns). Old: `red-analysis.md (C2-5); C:/QAFactory/forge2-repo/factory/tools/export_md.py (C4-8); ` (ends with one space)
New: `red-analysis.md (C2-5); ` (ends with one space)

P26 (deps + the three questions). Old: `- deps: C3-1, C3-3, C3-5, C4-3, C4-4, C2-3..C2-5, C4-2, C4-8, A9 (key `stand` secret names), A14, A21; F107, F108.`
New:
```
- deps: C3-1, C3-3, C3-5, C3-6 (`evidence_place`, S2), C3-7 (cases written by the delivering performer), C4-3, C4-4 (the evidence contract, brief T5), C2-3..C2-5, C4-2, A9 (key `stand` secret names, person-only, S10), A14, A21; frame 2e (unread content); F107, F108.
- project differs: the replay's language, driver and form -> the performer's road, named by `--command` (open variety, axis 3); the project's runner -> its `runner-forms.yaml` row when one matches, else exit code, said on the run row (ruling Е); a replay run by the project's own tool -> `run_tests.py run|record --replay` as C4-4's two roads say; where evidence lives -> key `evidence_place` (S2), a project evidence folder inside the granted roots followed without a question, outside them the person's word; a script of any size or encoding -> kept (by reference over `replay_max_bytes`; ruling Л); the project's secrets -> never in the script, read from variables named by `--needs-env` (safety, AR-15); the project's case store and report forms -> the replays listed in the form taken (C3-5, C3-7); making them part of the project's regression suite -> the person's (P24); the red-cause list, `kind: replay`, `stored`, `undecoded_at` -> n/a -- package-internal (rulings И, Д; `other` and the person's own words stay free); `replay_rewrites_max` -> n/a -- the factory's own loop threshold, passed by the person's word (ruling К).
- free agent: no -- a free agent would also keep the script it drove the product with and hand it over; the card adds what such an agent skips: a tool-recorded copy or reference with its sha256 (P26), a secret scan before storing (safety), one replay run showing the script repeats, and G4.2's presence check that a manual case says replay or why not (free words); no template, no size or encoding limit.
- third question: `evidence.py replay` -- kept by the owner for manual-pass evidence (W-353, ruling Е) and safety (the one secret table, AR-15): a free agent can save a script but cannot record it beyond its own word (P26); `run_tests.py run|record --replay` -- helper binding the run to the record (form parsing optional, ruling Е); `exit_check.py` G4.2 -- gate; `critic.py` replay criterion -- gate; `docs_build.py` -- helper, `facts` only (C3-5); `export_md.py` -- leaves (plan decision 3): the replay goes into the cases the performer writes.
```

P27 (keys, K5). Old: `the third rewrite refused by `replay_rewrites_max` -> the line "write `no_replay`"`
New: `the third rewrite refused naming `replay_rewrites_max` (a loop threshold), every recorded replay and the manual verdict kept, door "write `no_replay: <why>`, or a person's answer `--word <answer id>`"; with `--word` naming a tool-written answer row -> stored, one rewrite more; a performer-written or unanswered question -> refused`

P28 (keys, K8). Old: `K8 a script of 262144 bytes stored, 262145 refused; a non-UTF-8 or empty script refused.`
New: `K8 a script of 262144 bytes copied (`stored: copy`), 262145 kept by reference (`stored: reference`, its sha256, no copy, no refusal); a referenced script changed before its run -> `setup_stopped` naming it; a non-UTF-8 script stored byte-equal with `undecoded_at`, its outward delivery refused at the outward exit; a secret past its first foreign byte refused; an empty script refused "nothing to record" with the `no_replay` door; K9 `evidence_place` naming a project folder inside the roots -> the copy lands there, the row's path relative to the project root.`

P29 (edges, rewrites). Old: `rewrites per obligation at most `replay_rewrites_max`, then `no_replay: replay could not be made to repeat: <why>` and the manual verdict stands (invariant: rewriting never loops; a broken replay never removes a manual verdict);`
New: `rewrites per obligation at most `replay_rewrites_max` (a loop threshold, ruling К, brief T7): one more replay superseding one of that obligation's is refused naming the threshold; every recorded replay and its runs stay, the manual verdict stands, the rest is named; door "write `no_replay: replay could not be made to repeat: <why>`, or a person's answer naming this obligation (`--word <answer id>`, a tool-written `ask.py` answer row) allows one rewrite more per answer" (comparison: no word, the threshold holds, ruling Ж; night: waits for the night-mode card) (invariant: rewriting never loops without a person's word; a broken replay never removes a manual verdict);`

P30 (edges, size and encoding). Old: `a script huge or binary -> over `replay_max_bytes`, not UTF-8, or empty -> refused naming size or byte offset, door "keep the script small text; data it needs goes to a tests-root fixture it reads, or write `no_replay: <why>`";`
New: `a script over `replay_max_bytes` -> kept whole by reference (`stored: reference`, its sha256), never refused; outside the granted roots -> copied whatever its size (invariant: what runs is byte-equal to what was recorded: a copy, or a reference re-hashed before each run); a script not UTF-8 -> stored byte for byte with `undecoded_at`, scanned whole as S11 decodes (past `undecoded_at` too), the escaped bytes unread content for `secrets` and `outward_write` (frame 2e: refused at the outward exit, never at intake); an empty script -> refused "nothing to record: an empty script replays nothing", door "write `no_replay: <why>`" (nothing is lost; not a size or encoding refusal);`

P31 (edges, modes). Old: `comparison/night -> the same; an `unclear` question answered from `answers/` by option, else open;`
New: `comparison -> the same (ruling Ж: no pass, no outward permission, no new root, no `--word` past a threshold); an `unclear` question answered from `answers/` by option, else open; night -> waits for the night-mode card;`

P32 (test, store). Old: `replay store {secret refused, byte-equal with sha256, 262144/262145 bytes, non-UTF-8, empty, no `{file}`, stale `expects`}`
New: `replay store {secret refused, byte-equal with sha256, 262144 copied / 262145 by reference, a referenced script changed -> `setup_stopped`, non-UTF-8 stored with `undecoded_at`, a secret past a foreign byte refused, empty refused, no `{file}`, stale `expects`, `evidence_place` honoured, rewrite threshold with and without `--word`}`

P33 (test, documents). Old: ``f/tests/test_docs_build.py` rows handover {replays listed, no replay why, `unclear` section} | plan record 23:50;`
New: ``f/tests/test_docs_build.py` rows `facts` {replays in Left to you, per-case replay or `no_replay` why in `manual_pass_report`} and the template test {item `unclear` in `q-bug-or-not.md`, the replay item in `export-cases.md`, no factory id (C3-5 K3)} | plan record 23:50; ruling А;`

P39 (keys, K7, R4). Old: `K7 test_report lists each live replay under "Replays to keep as regression" with command and env names;`
New: `K7 the `test_report` facts list each live replay under "Replays to keep as regression" with command and env names; the default form `test_report.md` holds the item;`

### 2.5 Part 5 sections 4-6 lines restating A25

P34 (section 4). Old: `A25: replays stored under `evidence/` by `evidence.py` (the one evidence writer), run by `run_tests.py` (the one runner); exit code decides only for `--replay` runs without a form; `{file}` placeholder; `unclear` is a red-cause row asked in the existing `bug_or_not` form; limits 262144 bytes and 2 rewrites (temporary data rows).`
New: `A25: replays stored under key `evidence_place` (default `<story>/evidence/`, S2) by `evidence.py` (the one evidence writer), run by `run_tests.py` (the one runner; the project's own tool: `run_tests.py run|record --replay` as C4-4's two roads say); exit code decides only for `--replay` runs without a form, said on the run row; `{file}` placeholder; `unclear` is a red-cause row asked in the existing `bug_or_not` form; 262144 bytes is the copy threshold (over it a reference, ruling Л) and 2 rewrites a loop threshold with a person's door (ruling К) (temporary data rows).`

P35 (section 5). Old: `C3-5 (beyond section groups; replays handover; manual_pass_report line; `unclear` section);`
New: `C3-5 (facts lists and default-form items: "Looked at beyond" in two groups, replays in Left to you, per-case replay in `manual_pass_report`, section `unclear`, the replay in `export-cases.md`);`

P36 (section 5). Old: `C4-8 (replays in `cases.md`).`
New: `C4-8 (none: its tool leaves, plan decision 3; the replay item is C3-5's `export-cases.md`; `A25` leaves its `amended by:` line in the phase-5 amended-by pass, U6).`

P37 (section 6). Old: `readers `exit_check.py` (G4.2), `run_tests.py`, `docs_build.py`, `export_md.py`, `critic.py` -- changes here (A25).`
New: `readers `exit_check.py` (G4.2), `run_tests.py`, `docs_build.py facts`, `critic.py` -- changes here (A25); `export_md.py` reads nothing: it leaves (plan decision 3, S8).`

P40 (section 5, R4). Old: `C4-4 (`evidence.py replay`, `run_tests.py --replay`);`
New: `C4-4 (`evidence.py replay`, `run_tests.py run|record --replay`);`

## 3. Ruling per inventory row (t-9213, A24 and A25)

| # | row (card / item) | ruling | kept/changed/left: why |
|---|---|---|---|
| 1 | A24 Delivers `outcome: matched\|asked\|not_done` | Д | kept: internal; free words in `reason`, `--tried` (A26 widens it) |
| 2 | A24 `ask.py ask --form bug_or_not --section beyond` | А, И | kept: one question road (C4-3); body form by C3-5's order (P10) |
| 3 | A24 EXIT / K2 X1 filtered leave | И (gate) | kept: presence gate with its door + `passes` |
| 4 | A24 K1 `product` exits -> `plan` | plan "what stays hard" (P31) | kept: the factory's own route, a data row |
| 5 | A24 C3-3 `--stage reds` only, exit 2 | И | kept: an internal launcher call; the refusal names its door (`reds`) |
| 6 | A24 goal row `about: plan:exploration` | И | kept: internal |
| 7 | A24 STAGE 5 `not done at stage 5: no goal named` | А, AR-27 | changed: now a fact in the facts list (P9), the unknown named |
| 8 | A24 BOUND: A1 caps cut the launch | К | kept: A1's caps are defaults with a door; a cut keeps written rows (A1) |
| 9 | A24 REPORT "Looked at beyond" groups | А | changed: facts list + default-form item (P8, P9, P11, P13, P38) |
| 10 | A24 edges "stand unavailable" with attempt | Д | kept: a reason row with free words, already a door |
| 11 | A25 amends `kind: replay` fields | И | changed: + `stored`, `undecoded_at` (P15); `command` stays free |
| 12 | A25 copy into `<story>/evidence/<evidence id>/` | А (S2) | changed: key `evidence_place`, default kept (P19) |
| 13 | A25 K8 262144 stored, 262145 refused; non-UTF-8, empty refused | Л | changed: by reference over the threshold, non-UTF-8 kept (unread for outward); empty stays refused, door `no_replay` (P19, P28, P30) |
| 14 | A25 exit code when no runner form | Е | changed: form a helper, exit-code verdict named, critic judges (P21) |
| 15 | A25 secret -> `--needs-env` | safety (AR-15) | kept: a safety refusal with its door (S10) |
| 16 | A25 G4.2 neither -> debt | И (gate) | kept: free-words door `no_replay`, + `passes`; no new row |
| 17 | A25 `unclear` row and `bug_or_not` options | Д | kept: `other` stays (C3-3); own words accepted (P23) |
| 18 | A25 script language and form open | -- (door) | kept: `--command` |
| 19 | A25 Left to you "Replays to keep as regression" | А | changed: facts list item and default-form item (P17, P24, P39) |
| 20 | A25 frame 8 rows `replay_max_bytes`, `replay_rewrites_max` | Л; К | changed: the first a copy threshold, the second a loop threshold with a door (P18) |
| 21 | A25 rewrites at most `replay_rewrites_max`, then `no_replay` | К | changed: work kept, rest named, a person's word continues (P27, P29) |

Comparison and night (ruling Ж): A24 and A25 edges rewritten (P12, P31): comparison unchanged in substance, night "waits for the night-mode card".

## 4. Third question (ruling З)

No new tool (t-9587). The answers stand in each card's `third question:` line (P10, P26); `export_md.py` leaves, its owns path removed (P25).

## 5. Amend lines of brief section 3, taken

- p1a A24 (facts item): taken, P8, P9, P11, P13 (plus the default-form item, C3-5's wording). p1c A24 (kept, Д): rows 1, 10.
- p1a A25 (default-form and facts items; `unclear`; C4-8 as below): P17, P24, P33; C4-8 leaves: P14, P18, P25, P36; its `amended by` line: fork Q1.
- p1c A25 (Л by reference; К loop threshold): P19, P20, P28, P30; P27, P29.
- Gate-row count after X7 (Lead, 08.12): P1-P5; P2 states the ceiling rule.
- Cited, not written: T3 (P9, P17, P24); T5 and the L-114 notes, C4-4's one text by p2b (P21, P22); T7 (P29); S2, S8 (P37), S10.

## 6. Edges with invariants

- A replay over 262144 bytes -> kept whole by reference, never refused (ruling Л); invariant: the script that runs is byte-equal to the one recorded (copy, or reference re-hashed before each run).
- A referenced script changed or deleted -> the run does not start, `setup_stopped`, door re-record; invariant: a changed script never yields a result under the old evidence id (AR-28).
- A rewrite maximum -> a loop threshold with a door (ruling К): written replays and runs kept, the manual verdict stands, the rest named, the person's `--word` continues; invariant: no loop without a person's word, no work lost.
- Manual-pass evidence -> recorded by the tool (`evidence.py`), never by the agent (P26); the agent with no capture tool -> `executed by agent, no evidence: <why>`, no evidence, a replay beside it never replaces it.
- A non-UTF-8 script -> stored, scanned whole (S11, past its first foreign byte), its escaped bytes unread for `secrets`/`outward_write`; invariant: unread bytes never leave the roots unchecked (frame 2e), and are never refused at intake.
- A known secret -> refused at intake, door `--needs-env`; invariant: no secret value in a stored replay, a run row or a print.
- Comparison -> no `--word`, no pass, no new root (ruling Ж); night -> waits for the night-mode card.
- A24: a project report form with no place for the beyond section -> the item is added in its style (C3-5); invariant: no beyond row is hidden from the person (C3-5 content held in any form).

## 7. Readers of the touched file

Touched: `forge/specs/20261125-forge2-light-factory-spec-part5.md` only. The brief's readers line, quoted: "code readers of the spec files | `python -B forge/tools/dispatch.py context --all --owns <spec files>` | forge/board/plan.json, forge/refs.json (ids and headings stay)".
| reader | reads | answer |
|---|---|---|
| `forge/board/plan.json` | card ids, titles, source path (3 hits for `spec-part5`) | unchanged: no heading or id changes |
| `forge/refs.json` | spec keys | unchanged (0 hits for `A24`, `A25` or `part5`; positive control `light-factory-spec` 12 hits) |
| `forge/board/check_coverage.py` | `^### ` card headings over `*light-factory-spec*.md` | unchanged: no heading added or changed |
| `forge/tests/test_refs.py` | a synthetic `x-spec-part5.md` fixture | unchanged: never reads the real file |
| spec siblings citing A24/A25 (parts 2b, 3b, 4-2, 6, 7, 8, 10; the amended-by map) | A25's deferred status, `amended by` ids, the `amend:A25` range | unchanged, except C4-8's `amended by: A25` and the map's C4-8 entry -- fork Q1 |
| sibling drafts p2b (C4-4, T5), p2d (A4), p2f (A36), p3b (A26) | A24/A25 by pointer | p2b: A25 cites its C4-4 text and `evidence_place`, no text of its own; p2d, p2f, p3b: unchanged (A24's ids, X1 filter and goal-row rules stay) |
| future factory files of these cards (`evidence.py`, `run_tests.py`, `record-schema.yaml`, templates, `docs_build.py`) | -- | none exist (`ls factory`: RULES.md, data -- the Lead's fact); their readers change in the streams the card names when A25 is built |

Blind spots (critic.md readers search): Grep -i `spec-part5|replay_max_bytes|replay_rewrites_max|nothing_beyond|evidence\.py replay`, glob `!forge/specs/**`, over the repository -> 4 hits, 2 files, both in `READER_ROOTS` less `RECORDS`: `forge/board/plan.json` 3, `forge/tests/test_refs.py` 1 (answered above). Positive control, same tool, pattern and flags over `forge/specs/` -> 75 hits, 26 files. Transitive: none (nothing parses part 5 but the three above); built path: none (no factory code); stale base: environment check is outside this role's tools -- a tier with Bash is needed.

## 8. Contradictions noticed in the brief

- The review names the five extra rows part 4-3's (G3.5, G4.6, G5.4, G6.4, D4); part 5 wrote "part 4's"; New texts follow the review.
- Brief rule 4 says HEAD after the apply, the dispatch base cd2b6e0: read as one tree, not verified.
- A25's C4-8 item leaves (p1a) while C4-8's `amended by: A25` is p2b's: fork Q1.
- Inventory row 20: frame section 8 holds no `replay` row yet (A25 deferred); only A25's amends text changes.

## 9. Small choices closed

- Over the threshold: a reference under a granted root, a copy outside them; field names `stored`, `undecoded_at`.
- The door past `replay_rewrites_max` is `--word <answer id>`, only for a tool-written `ask.py` answer row (as `passes`, C3-1 N6); one rewrite per answer.
- An empty script stays refused ("nothing to record"), as S11 refuses an empty key value; door `no_replay`.
- `run_tests.py record --replay`: one binding flag on both run roads (one road).
- History lines P1, P5 get an appended clause, not a rewrite; P5 is a sibling pin beyond the Lead's list.
- Part 5 sections 1, 4-6 lines restating A25 are fixed with the cards (P6, P7, P34-P37).

## 10. Trail

- Read: the brief (whole); the plan (whole, rulings А-Л, phase-1 decisions); seams S1-S12; p1a sections 3.4-9; p1c sections 3-9 and F21; inventory t-9213 (whole); tools table t-9587 (whole); part 5 whole at the worktree; part 3 C3-1, C3-3 (`red-causes.yaml`), C3-5, C3-6 rows (Grep); part 3b C4-4; frame section 8, 2a line on `.bin`, 2e "never at intake"; `factory/RULES.md` sections Refusals and doors .. Universality; `forge/budgets.json` `gate_rules`; apply review S-a; the amended-by map (Grep A24, A25); `forge/tools/dispatch.py` `READER_ROOTS`, `RECORDS`.
- Measured: each Old quote P1-P40, Grep count over part 5 at the worktree with the quote regex-escaped -> 1 line each (40 checks; P38 control `(?i)` upper-case -> 1; count mode counts lines, each quote is longer than any repeat); frame gate rows `^\| (X|G|D|W)\d` -> 40; readers searches as in section 7; `F21` text in p1c; `replay` in the frame -> 0 (control `262144|65536` -> 1 line).
- Estimates: base commit cd2b6e0 (command in the header); this file's size, `wc -c forge/specs/20261208-spec-walk-p3a-draft.md` (written to stay under 40,000); `python -B forge/tools/refs.py check` with the draft in place (the Lead runs it; no heading here starts with a card id).

## Forks

- Q1 (C4-8 `amended by: A25`; p2b's card and the map): closed by U12 -- A25 no longer amends C4-8 (P18, P24); form per p3 R7 (U6): the phase-5 amended-by pass strikes `A25` with no prose and adds the map's existing "not an amendment:" line. Drafted (a) and (b) withdrawn.

## Fix log (r1 t-9631, r2 t-9645)

- R3 -> fixed: whole-script scan as S11 decodes -> P19, P30; class: section 1, P6, P15, P28, P32, section 6.
- R4 -> fixed: P38, P39, P40; section 3 rows 9, 19.
- R9, U9 -> fixed: trail "part 5 whole"; no `<file>:<n>`.
- U12 -> Q1 closed, form per R7, U6 -> Forks, P36.
- F1 (U20, U14) -> fixed: P21 in the critic's text (C4-4's two roads, the W-383 clause); siblings P26, P34 "`run_tests.py run|record --replay` as C4-4's two roads say".
- U23 -> checked: no Old here sits in part 5's `## 7. Trail`. Other U rulings -> other drafts'.
