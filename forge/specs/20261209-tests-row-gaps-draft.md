# Tests-row gaps draft: D1 at G4 and the stage-4 document's `delivery` leave (L-181JGZ, L-182JGZ) -- designer t-9839JGZ (09.12.2026), r0

## Head

- Lead rulings r1 (09.12.2026, the owner may cancel): F-1 (a), F-2 (a), F-3 (a).
- designer: this file. manifest-skip: readers list -- none attached to the brief; own Grep over READER_ROOTS less RECORDS (section 7). manifest-skip: builder `test:` table -- spec passages; tests per passage in section 6.
- owns: this file. Apply: the Lead edits frame (2d), part3 (C3-2, C3-3, C3-5, C3-7), part3b (C4-2). Factory streams with owns (each card's own owns, none widened past its card): C3-2's (`stages.yaml`, `test_rows.py`: TR1-TR7); C3-3's (`exit_check.py`, `test_exit_check.py`: TR8, TR9); C3-5's (`person-docs.yaml`, `docs_build.py` unchanged code, `test_docs_build.py`: TR10-TR13); C4-2's (`critic.py`, `test_critic.py`: TR15, TR16); C3-7, frame 2d: text only (TR14, TR17).
- Base: parts at HEAD; each Old found exactly once across `forge/specs/20261125-*.md` (Grep, section 9); TR2 applies after TC-1a TA7 (its Old is text of TA7's New); TR18 applies to TQ-1's TQ3 New (conditional).
- Fix the class (siblings named by the brief and found): the plan and report rows already carry D1 (no change); the missing `delivery` leave is the same defect at `sources`, `plan` and `reds` (TR3-TR5); C4-2's G4 read (TR15) and the due rule (TR10) are the two other ends of the same road; no new gate row (non-goal kept: D1 exists).
- Size: under 40,000 B; the Lead measures (no shell).

### facts: (claim | where read)

| # | claim | where read |
|---|---|---|
| f1 | D1: "each due document or form present: a live `delivery` row `target: person` for it and its file at `path`; at G3, G4, G6 also the sha256 of the file at the check equals the `doc_sha256` of the critic's last round on that document; `after_critic`" | frame section 3, row D1 (Read) |
| f2 | The C3-2 `tests` row's exit / after_critic cell is `G4.1-G4.4 / G4.5`: no D1; `plan`, `reds`, `report` list D1, `sources` too | part3 C3-2 stage table (Read) |
| f3 | Only the `report` row has `delivery` among its leaves; `sources`, `plan`, `tests`, `reds` have none | part3 C3-2 table (Read); Grep `(?i)delivery leave\|`delivery` leave\|leave `delivery`\|delivery, exits\|exits, delivery` over forge/specs: part3 report row and onboarding draft OB-P8a (the same report row) only -- the report-row hit is the positive control |
| f4 | C3-2: "The `exit` column is the one source of where a rule falls DUE (N1): from that stage on it runs at every exit"; C3-3: DUE "at the stage whose `exit` column (C3-2) first names the rule" | part3 C3-2, C3-3 Delivers (Read) |
| f5 | A21: a page's How checked = "every gate row due at (the exit or after_critic column of, C3-2) any stage whose craft set holds the page, from that stage on" -- so D1 (first in `sources`' after_critic) already stands on the `tests` pages | part4-2 A21 How checked (Grep) |
| f6 | C4-2 hands the critic "at G3/G6 the document file at its `delivery` row's `path` and its facts": no document at G4 | part3b C4-2 Delivers (Read) |
| f7 | frame 2a `in_critic` when: "`exit` rules met, document written, facts given, stage has a critic"; `at_stop`: "rules met (D1 incl.), document written" | frame 2a stage states (Read) |
| f8 | frame 2c ORDER at G3, G4, G6: exit rules (the stage's document is written by then) -> facts "(none without a document)" -> critic reads the document file, its round row holds `doc_sha256` -> fix rounds -> after_critic incl. D1 -> stop; "Invariant: the person never sees a document the critic has not seen" | frame 2c (Read) |
| f9 | frame 2d: documents shown at stops are `understanding`, `test_plan`, `manual_pass_report`, `test_report`, "which document at which stop is fixed by the stage rows"; no row's `stop` cell names `manual_pass_report` | frame 2d; part3 C3-2 `stop` column (Read) |
| f10 | F2 (a): the manual-pass report goes with "bug or not" when cases failed, else with the test report; A20's carried line says "F2 status -> decided by the owner (20:50 Q2 "da")" -- what that file says, not an owner-words row | frame section 7 F2; part4-2 A20 carried (Read) |
| f11 | C3-5 `manual_pass_report` from: checks (mode manual), results, evidence, runs; "Who writes: the stage performer its document"; Where: the performer records a `delivery` row (`target: person`, `doc`, `path`, `form`) "when the document is written and after any change"; file name "default `<id>.md`"; `docs_build.py facts ... [--group <g>]` | part3 C3-5 (Read) |
| f12 | The `tests` craft set holds `manual-pass`; C2-4: "the pass is written as the steps performed ... (C3-5 `manual_pass_report`)"; TC-1a TA8: the automator (the `tests` performer) "walks the manual ones as before" | part3 C3-2 table; part2b C2-4 (Grep); TC-1a TA8 (Read) |
| f13 | The `bug_or_not` body: "manual fails attach `manual_pass_report` (F2 (a))" (shown at G5.P, a critic-less stop); `test_report`: "Checked by hand (link to manual_pass_report)" | part3 C3-5 table; frame 2d (Read) |
| f14 | C3-7's one default row `md` writes `[cases, bugs, report]`: the manual-pass report is no result kind | part3 C3-7 (Read) |
| f15 | `person-docs.yaml` readers: `docs_build.py`, `run_stage.py`, `knowledge.py` (`sets_keys`); `exit_check.py` not named | part4-3 readers line (Grep) |
| f16 | TA7 (TC-1a) replaces the `tests` row's cells up to the craft cell; its Old ends «automate \|» | forge/specs/20261208-tc1a-stage4-flow-draft.md TA7 (Read) |
| f17 | TQ-1 is not applied: the words "waits for L-182JGZ" stand only in the TQ-1 draft and its review, not in part3b | Grep `L-182JGZ\|at G3/G6 the document file` over forge/specs (part3b hit for the second alternative is the control) |
| f18 | `factory/` at HEAD holds `RULES.md` and `data/secret-patterns.yaml` only: no reader built | Glob `factory/**` |

### Contradictions noticed in the brief

1. L-182JGZ asks to "check against C3-7 result kinds": the manual-pass report is a person document (frame 2d), whose road is the `delivery` row `target: person` that C3-5 Where defines, not a C3-7 kind (f14). Both readings answered: the leave is added (TR2), the outward road named inside the report (TR14), the own-kind option is fork F-2.
2. The brief's siblings "D1 at the plan and report rows" hold already (f2); the sibling defect is the missing `delivery` leave at `sources`, `plan`, `reds`, whose documents and form D1 also reads (f1, f3): fixed here (TR3-TR5).
3. Two due readings disagree: A21 reads an after_critic rule as due from its first stage on (f5), C3-3 reads DUE by the `exit` column only (f4). Under A21's reading D1 already runs at G4 and TR1 changes no behaviour; under C3-3's it adds D1 at G4. TR1 is right under both; the real gap is that a `tests` group never records a document for D1 to check (f3, f6, f7).
4. frame 2a `in_critic` asks "document written" while a `tests` group had none (f7): read through the due rule (TR10); the frame row is not edited, since TQ-1's TQ21 holds it (section 9).

## 1. Settling L-181JGZ, the subject, the walk

- WHICH TEXT IS RIGHT: frame D1 (G3, G4, G6) is right; the C3-2 `tests` row is fixed. Reason: the `manual_pass_report` is written at `tests` by the group's performer (f11, f12) and reaches the person at G5.P beside the `bug_or_not` body (f13), a stop with no critic; if G4 did not read it, the person would see a document no critic has read, against frame 2c's invariant (f8). Option (b) (narrow frame D1 and ORDER to G3, G6) is fork F-1.
- THE ROAD (L-182JGZ): the group's `tests` performer writes its `manual_pass_report` and records its `delivery` row `target: person` through `record.py` (optional leave `delivery`, TR2); C3-5 owes it per group when the group holds a live `checks` row `mode: manual` or a live row for it (TR10); `docs_build.py facts --group` gives its facts (f11); the G4 critic reads it and writes its round row with `doc_sha256` (TR15); the after_critic D1 checks presence and the hash (TR1); the person gets it at G5.P (manual fails) or through the report at G6.P (F2 (a), TR17); outward it travels inside the `report` item, or as its own item where a destination is named for it (TR14).
- PRODUCER and readers of every field: `delivery` row of the document <- the group's `tests` performer via `record.py add` (one writer per file: one file per group, TR11); `doc_sha256` <- `critic.py` (C4-2, N6); `person-docs.yaml` `when`, `required` <- C3-5's stream; readers `exit_check.py` D1 (new reader, C3-3 stream), `run_stage.py` ("document written", C4-1 stream reads it; C3-5 K10 runs there), `docs_build.py` (unchanged).
- Invariants touched, each with its DoD check:
  - frame 2c ORDER invariant (the person never sees a document the critic has not seen; P27): the G4 critic reads the group's report; D1 compares. Check: C3-3 K12 rows (TR8); C4-2 K5 at G4 (TR16).
  - P13, AR-9 (a person's word passes any gate except D1, whose door is the critic's read): D1 at G4 has the same door, a fix round, no `passes`. Check: C3-3 K12; no `passes` door added in any passage (in TR1-TR18 `passes` stands only as "no `passes`", TR8).
  - AR-22 (W1 walks leaves and readers): `delivery` at `sources`, `plan`, `tests`, `reds` has reader tools (`exit_check.py` D1, `docs_build.py`, `critic.py`). Check: C3-2 K1 and K10 (TR6).
  - AR-23 and RULES (Continuity: every required list declares its empty outcome): the leave is optional, X1 never owes it; the report not owed without a manual check, declared once in `person-docs.yaml` `required`. Check: C3-5 K10; C3-3 K12 "no manual check owes none".
  - RULES (Refusals and doors: a stage may not require an artifact nothing can produce): not owed when no manual pass ran; owed only when its writer has something to write. Check: C3-3 K12.
  - RULES (One action: one artifact, one writer): one file per group, written by that group's `tests` performer; `reds` never writes it. Check: C3-5 K10 two groups.
  - RULES (Continuity: every field read has a producer): D1 reads `delivery` rows the four stages now declare. Check: C3-2 K10.
  - AR-10 (every check in the page before work): D1 already stands on the `tests` pages by A21's due reading (f5); with the column it stays. Check: C2-1 K4 regenerated How checked equals.
  - Per-group scope (frame 2c, stage-4 rules over the exiting group's rows): each group's D1 sees its own row. Check: C3-3 K12 two groups.
  - AR-27 (nothing shown delivered that is not): no dead link outward (TR14). Check: judgment at G6.C.
  - P31 (one road): one delivery contract per item, one meaning of the `delivery` leave on every stage. Check: K10 rows.
- Variety walk (frame section 1): axis 6 -- unchanged in kind, its road named: the document's place is key `docs_place`, outward it rides the report's destination (key `accept_target`), and a destination named for it (her word, or the project's way found) takes it as its own item by the same contract (TR14); unknown destination -> inside the report, the `md` preview. Axis 9 -- unchanged: shown at G5.P / G6.P by F2 (a); a waived G5.P keeps it critic-seen (G4). Axis 10 -- unchanged: `doc_language`. Axis 11 -- one file per group; unknown -> one group, one file. Axes 1-5, 7, 8, 12, 13: none -- nothing there changes.
- Checks added or altered (owner; class): D1 at the `tests` after_critic per group (data: `exit_check.py` `fields_present`, `doc_seen`; presence, xref); due read from `person-docs.yaml` `required` (data; presence); the G4 critic's read of the manual-pass report against its facts (judgment: the critic, P27, the person reads what it accepted; judgment); Checked by hand opening at the report's destination (judgment: the report performer, accepted at G6.C; judgment); shipped-row pin K10 (data: `test_rows.py`; shape).
- Direction of error, adversarial inputs (`exit_check.py` D1 takes a more consequential role: it now gates `tests` group exits): toward a debt with its fix-round door, never `met` on a file it did not hash at the check. A `delivery` row whose stored `sha256` equals the round but whose file changed -> D1 hashes the file: debt; another group's row -> not this group's, its own still owed; a check revised from `manual` to `auto` after the file was written -> still owed (its live row), read and compared; a `doc: manual_pass_report` row with an outward `target` -> no `target: person` row: presence debt; the file deleted after G4 -> presence debt; a performer-written round row with `doc_sha256` -> refused by `record.py` (N6), no false match.
- project differs / free agent (factory/RULES.md, Universality), per card:
  - C3-2: the `delivery` leave and the after_critic cell -> n/a -- package-internal (stage rows one for all, P31).
  - C3-3: D1 at G4 -> n/a -- package-internal gate; it reads the file in whatever form and place the project's way gave.
  - C3-5: the manual-pass report's form -> her word, else the project's own form found (its manual-run or test-run report template), else the default; place -> `docs_place`; file name -> the form's style, default `<id>-<group>.md` at a grouped stage; a project whose report form holds manual results itself -> the report's Checked by hand carries them in that form, the `tests` document still written for the G4 critic and G5.P; length, language -> unchanged (no limit; `doc_language`); `when`, `required` -> n/a -- package-internal.
  - C3-7: a project keeping manual-run reports at its own destination (a wiki page, a test-management run) -> her word or the project's way names it, and the delivery takes it as its own item by the same contract (X5 when outward); none named -> inside the report.
  - C4-2: n/a -- package-internal (the critic reads the document as written).
  - free agent (once, this node): no -- a free agent walking manual cases writes what it did and hands it over; this node adds a critic read of that write-up before the person sees it and D1's check that the file shown is the file read, with no form, size or place imposed.
- RULES headings walked: Refusals and doors -- D1's door (fix round, the performer revises, the critic re-reads) is reachable by the refused party; nothing owed that nothing can produce. Text shown to a person -- unchanged (`ask.py`). Contracts -- the `delivery` row is emitted by `record.py add`, in the performer's set. Identity -- `doc` ids from `person-docs.yaml`. Delivery and reporting -- no dead link; every form a default. Measurement, Writing factory code -- none. Universality -- above. One action -- one delivery contract, one D1. Continuity -- K10. Changing the factory -- this walk.

## 2. Passages

**TR1** part3, C3-2 stage table, row `tests`, exit / after_critic cell (disjoint from TA7: TA7's Old ends at the craft cell's closing bar, this Old starts after it). Old: «G4.1-G4.4 / G4.5 | craft | none | yes, 2 |» New: «G4.1-G4.4 / G4.5, D1 | craft | none | yes, 2 |»

**TR2** part3, C3-2 stage table, row `tests`, leaves (applies after TC-1a TA7: this Old is text of TA7's New and stands nowhere before it). Old: «evidence, exits / reds, findings, assumptions, questions | test-case,» New: «evidence, exits / delivery, reds, findings, assumptions, questions | test-case,» (if TA7 is dropped: Old «evidence, exits / reds, findings, assumptions, questions | test-code,», New the same with `test-code,`)

**TR3** part3, C3-2 stage table, row `sources`, leaves. Old: «exits / findings, assumptions, unknowns | requirements, questions |» New: «exits / delivery, findings, assumptions, unknowns | requirements, questions |»

**TR4** part3, C3-2 stage table, row `plan`, leaves. Old: «expectations, checks, exits / requirements (new ones),» New: «expectations, checks, exits / delivery, requirements (new ones),»

**TR5** part3, C3-2 stage table, row `reds`, leaves (seam with TC-2, which adds `cases` to this cell for W-416JGZ: this Old ends before the cell's last bar, so an append after `findings` keeps it; a TC-2 insertion right after `exits / ` -> the Lead applies whichever lands second by hand, both words kept). Old: «reds, bugs, exits / runs, findings» New: «reds, bugs, exits / delivery, runs, findings»

**TR6** part3, C3-2 Delivers, the `exit`-column bullet. Old: «D2 only at `sources`; stage-4 rules over the exiting group's rows.» New: «D2 only at `sources`; stage-4 rules over the exiting group's rows. The optional `delivery` leave of `sources`, `plan`, `tests` and `reds` is the `delivery` row `target: person` of the document or form the stage writes (C3-5 Where; at `report` the leave also holds the result items, C3-7); at `tests` it is the group's `manual_pass_report`, owed as C3-5's `required` says, read by the G4 critic (C4-2) and checked by the after_critic D1 as at G3 and G6 (frame 3 D1; L-181JGZ, L-182JGZ). K10 the shipped rows hold `delivery` among the optional leaves of `sources`, `plan`, `tests`, `reds` and D1 in the after_critic cell of every row whose `critic` is not `none`; W1 green with them.»

**TR7** part3, C3-2 test (disjoint from GK-P8, whose Old ends at «| X7, S7;» before this text). Old: «C3-7 rows | C3-7;» New: «C3-7 rows | C3-7; shipped `delivery` leaves and after_critic D1 (K10) | L-181JGZ, L-182JGZ;»

**TR8** part3, C3-3 keys K12. Old: «K12 `doc_seen`: a document changed after the critic's last read -> D1 debt;» New: «K12 `doc_seen`: a document changed after the critic's last read -> D1 debt; at a `tests` group's after_critic: its `manual_pass_report` as the G4 round read it -> met, changed after that round -> D1 debt (door: a fix round, no `passes`), owed with a live `mode: manual` check and no `delivery` row or no file -> D1 debt, a group with no manual check and no such row owes none, group A's exit sees nothing of group B's file; at `report`, a `manual_pass_report` changed after its G4 round -> D1 debt owed by `tests` (the row's own stage, N1), a shortfall;»

**TR9** part3, C3-3 test. Old: «G4.5 after critic | 2c ORDER;» New: «G4.5 after critic | 2c ORDER; D1 at `tests` per group {as read at G4, changed after it, owed and absent, not owed, two groups} and at `report` over a G4-read file | frame 3 D1, L-181JGZ;»

**TR10** part3, C3-5 Delivers, `person-docs.yaml`. Old: «`person-docs.yaml` (frame 2d fields) and `factory/templates/`» New: «`person-docs.yaml` (frame 2d fields; `when`: the stage whose exit first owes the document -- `understanding` `sources`, `test_plan` `plan`, `manual_pass_report` `tests`, `test_report` `report`; `required`: `always`, but `manual_pass_report` `if_manual`: owed per group by a `tests` group whose live rows hold a `checks` row `mode: manual` or a `delivery` row `doc: manual_pass_report`, else not owed and nothing stands for it (its null outcome, declared here: no manual pass ran, nothing to show); a document is due from its `when` stage on (N1); frame 3 D1 checks each due document, its sha compare at G3, G4, G6 over each due document a critic has read (a `critic_findings` round with `doc_sha256`; a document of a critic-less stage, presence only); frame 2a `in_critic` and `at_stop` read "document written" as the stage's due document written, none due -> met; readers `exit_check.py` D1, `run_stage.py`, `docs_build.py`; L-181JGZ, L-182JGZ) and `factory/templates/`»

**TR11** part3, C3-5 Where, file name (the path-resolver node may edit «relative to the project root (AR-4)» after this Old: disjoint). Old: «file name in the form's style, default `<id>.md`» New: «file name in the form's style, default `<id>.md`, at a grouped stage `<id>-<group>.md` (one file per group, written by that group's performer, its own `delivery` row)»

**TR12** part3, C3-5 keys, after K9. Old: «no such question or pass names -> its state alone.» New: «no such question or pass names -> its state alone. K10 `person-docs.yaml`: `manual_pass_report` `when: tests`, `required: if_manual`; a `tests` group with a live `mode: manual` check owes it, one without and with no such row owes nothing and moves `in_critic` -> after_critic with no document (run at C4-1, `test_run_stage.py`); two groups -> two files `manual_pass_report-<group>.md`, two `delivery` rows, facts `--group` each listing only its group's manual checks.»

**TR13** part3, C3-5 test. Old: «lists whole at 300 rows | W-353;» New: «lists whole at 300 rows | W-353; `manual_pass_report` owed per group by a manual check or its live row, facts per group (K10) | L-181JGZ, L-182JGZ;»

**TR14** part3, C3-7 Delivers (disjoint from TC-1a2 TA20, which edits «The performer writes each result itself ...» earlier in the bullet). Old: «a `delivery` row naming a target with no row counts as outward.» New: «a `delivery` row naming a target with no row counts as outward. A person document (frame 2d, C3-5) is no result kind of this file: its `delivery` row is `target: person`, written by the stage that writes it (C3-2 `delivery` leave); the `manual_pass_report` reaches the person beside the `bug_or_not` body at G5.P when a manual case failed, else through the `test_report`'s Checked by hand (F2 (a)), and goes outward inside the `report` item: the report performer writes Checked by hand so that it opens at the report's destination -- a link that resolves there, or the pass in the report's own text in the form taken, never a dead link (AR-27; judged at G6.C); a destination named for it (her word, or the project's way found) takes it as its own item of that delivery (`doc` kept, its own `delivery` row, X5 when outward), by the same contract (L-182JGZ).»

**TR15** part3b, C4-2 Delivers (disjoint from TQ-1's TQ3, whose Old ends at «late rows by name» before this text). Old: «at G3/G6 the document file at its `delivery` row's `path` and its facts (`docs_build.py facts`, C3-5; N4)» New: «at G3/G6 the document file at its `delivery` row's `path` and its facts (`docs_build.py facts`, C3-5; N4), at G4 the same for the group's `manual_pass_report` when C3-5's `required` owes it (facts `--group`; L-182JGZ)»

**TR16** part3b, C4-2 test. Old: «`doc_sha256` per read,» New: «`doc_sha256` per read (at G4 the group's `manual_pass_report` when owed, none read for a group with no manual check),»

**TR17** frame, 2d. Old: «(which document at which stop is fixed by the stage rows; the form is not)» New: «(which document at which stop is fixed by the stage rows -- the `manual_pass_report`, written at `tests` per group (C3-5 `when`), by F2 (a): beside the `bug_or_not` body at G5.P when a manual case failed, else through the `test_report` at G6.P; the form is not)»

**TR18** (conditional) TQ-1's TQ3 New, part3b C4-2 Delivers: its parenthetical becomes stale once TR2 and TR15 land. If TQ3 is applied first, the Lead edits part3b: Old: «a document leave at `tests` waits for L-182JGZ, AR-8 meanwhile» New: «the manual-pass steps: the group's `manual_pass_report`, handed as at G4 below, L-182JGZ»; if TQ3 is applied after, the Lead applies TQ3 with that New in place of its parenthetical (one text either way).

## 3. Keys

New keys: C3-2 K10 (TR6), C3-5 K10 (TR12). Extended: C3-3 K12 (TR8). C4-2 K5 unchanged (one round row per document read, now also at G4). No key removed.

## 4. Edges (invariant in brackets)

- a `tests` group with no `mode: manual` check -> no report owed, no `delivery` row, the G4 critic reads no document, D1 owes nothing for it [RULES: no artifact nothing can produce; null outcome declared in `required`].
- a group with manual checks whose report or `delivery` row is missing at after_critic -> D1 debt, door: a fix round, no `passes` [P13 exception D1; frame 2c invariant].
- the report edited after the G4 round -> D1 unmet, a fix round: the performer revises, facts rewritten, the critic re-reads; rounds spent -> the re-read still runs, findings to the report; the group never exits on an unread file [frame 2c invariant, F8].
- two groups -> two files `manual_pass_report-<group>.md`, two `delivery` rows; each group's D1 sees its own [one artifact one writer; per-group scope].
- one group (grouping unknown) -> one file [axis 11: unknown -> one group].
- every manual pass blocked (stand unavailable) -> the report is still owed: counts, each case's reason, "executed by agent, no evidence: why" where it applies [AR-27: the unknown named, never shown as passed; P26].
- `mode: person` checks only -> no manual pass, no report; Left to you in the report [P21].
- a `tests` relaunch (stale, shortfall) revising manual results -> the report revised, its `delivery` row revised, facts rewritten, G4 re-reads [frame 2c ORDER].
- a manual fail at `reds` -> the `bug_or_not` body attaches the group's report as G4 read it; the `reds` performer never edits it [one writer; frame 2c invariant; F-3 for a breach].
- at `report`, a `manual_pass_report` changed after its G4 round -> D1 debt owed by `tests` (the row's stage), a shortfall: the group relaunched, G4 re-reads [N1 debtor; frame 2c invariant].
- at G4, a `test_plan` changed after its G3 round -> D1 debt owed by `plan`, a shortfall (frame 3 D1 as written) [N1 debtor].
- a project form for manual-run reports found -> followed, recorded in the row's `form`; her word over it [Universality].
- a report destination where the link cannot open (a tracker comment, a page outside the roots) -> the pass in the report's own text, never a dead link [AR-27].
- a destination named for manual-pass reports -> its own item of the delivery, X5 when outward; in `comparison|night` none outward, named in the report [X5 safety; P8].
- direct `tests` entry with supplied manual cases -> the same road, the group's performer writes the report [one road, P31].
- a waived G5.P (`stops_waived`) -> the report still critic-seen (G4) and reaches her through the report [frame 2c: a waived stop keeps ORDER].

## 5. Small choices closed

- `delivery` is an OPTIONAL leave on all four rows, never required: D1 is the one presence check of a document's row; a required leave would add an X1 debt for the same gap with a `passes` door D1 refuses (one road).
- `delivery` placed first among the optional leaves (inserted after `exits / `), so a parallel draft appending to a cell keeps these Olds.
- After_critic order at `tests`: `G4.5, D1` (G4.5 may relaunch the critic, D1 then reads the final round).
- `required` values: `always`, `if_manual` (two rows' worth of data in `person-docs.yaml`, one reader each side).
- Owed also when a live `delivery` row for it exists (errs toward checking a written file).
- Default per-group file name `<id>-<group>.md`; the test report's "Checked by hand (link to manual_pass_report)" reads as one link per group's file: no edit.

## 6. Tests per passage (strongest first)

- TR8, TR9, TR10 -> `f/tests/test_exit_check.py` K12 rows (TR9) | frame 3 D1, frame 2c ORDER, N1.
- TR15, TR16 -> `f/tests/test_critic.py`: `doc_sha256` per read at G4, none read with no manual check | frame 2c ORDER.
- TR10-TR13 -> `f/tests/test_docs_build.py` K10 rows (TR13), its `in_critic` row in `test_run_stage.py` (run at C4-1) | frame 2a, L-182JGZ.
- TR1-TR7 -> `f/tests/test_rows.py` K10 on the shipped rows, W1 green (C3-2 K1) | AR-22.
- TR14, TR17, TR18 -> none: contract text; witness the G6.C judgment and the phase-5 manual walk.

## 7. Readers of every touched file

- Spec texts (frame, part3, part3b): Grep `(?i)spec-part3|C3-2|C3-5|C3-7|C4-2` over the repo less `forge/specs/`, `logs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `measure/seeded/`, `measure/runs/` (glob `!{...}`): 4 files -- `forge/board/plan.json` (the L-181JGZ, L-182JGZ titles; unchanged), `forge/mechanisms.json` (the `w1` row names card C3-2; unchanged, the walk stays), `forge/refs.json` (allow rows of the plan's historic tokens; unchanged, no key added), `forge/ci-jobs.json` (`w1` = `rows.py walk`, card C3-2; unchanged). Grep `(?i)forge2-light-factory-spec|frame 2d|person document`, same filters: 3 files -- `forge/board/plan.json`, `forge/refs.json` (above), `README.md` (outside READER_ROOTS; prose, unchanged).
- `stages.yaml` (C3-2 stream): readers `rows.py` (W1 sees four more leaves: unchanged code), `run_stage.py`, `context.py` (prints the row: unchanged), `exit_check.py` (D1 at `tests`: C3-3 stream), `pages_check.py --write-how-checked` (A21: regenerates on any `stages.yaml` change; D1 already listed on `tests` pages, f5; unchanged code).
- `person-docs.yaml` (C3-5 stream): readers `docs_build.py` (unchanged: `--group` exists), `run_stage.py` ("document written" through `required`: changes in C4-1's stream, its key run as C3-5 K10), `knowledge.py` (`sets_keys`: unchanged), `exit_check.py` (new reader: C3-3 stream).
- `exit_check.py` (C3-3 stream): callers `run_stage.py` and the performer (unchanged command and output shape, AR-18).
- `critic.py` (C4-2 stream): caller `run_stage.py` (unchanged command; one more document read at G4).
- `delivery-targets.yaml` (C3-7): no field changed; TR14 is contract text -- readers `docs_build.py`, `exit_check.py` X5, `context.py`: unchanged.
- Blind spots: transitive readers -- `docs_build.py facts` Goes outward reads `delivery` rows (a `target: person` row is never outward: unchanged); a built name -- the file name `<id>-<group>.md` is built by the performer, read from the row's `path`, never by code (AR-8); a pinned value -- the string `G4.1-G4.4 / G4.5` stands once in forge/specs (Grep, part3 only) and in no file under READER_ROOTS less RECORDS (Grep `(?i)stages\.yaml|person-docs|manual_pass_report|doc_seen|delivery-targets|G4\.1-G4\.4`, same filters: 0 files; positive control `(?i)gate-rules\.yaml`, same filters: 9 files); short stem -- `D1` owes nothing (a common token, read by key); prose out of scope -- forge/specs drafts listed in section 9; stale base -- base is the working branch's HEAD, `origin/main: unknown` (no shell; the Lead runs `git merge-base`). `dispatch.py context --all --owns` not run (no shell).

## 8. Forks (options; recommendation)

**F-1** which text is right (L-181JGZ). (a) Frame D1 right; the `tests` row gains D1, the document its leave, C4-2 its G4 read (drafted): the manual-pass report is critic-seen before G5.P. (b) The row right; frame D1 and 2c ORDER narrowed to G3, G6, the report read by the G6 critic through the test report's link: the person sees it unread at G5.P (manual fails attach it), against frame 2c's invariant; cost: two frame edits and a G5 exception. Rec (a).

**F-2** the outward road of the manual-pass report (L-182JGZ). (a) No result kind; inside the `report` item, or its own item where a destination is named for it, same contract (drafted, TR14). (b) A result kind `manual_pass_report` in the `md` row's `writes` and `forms` (C3-7), with its `accept_target` entry: cost a kind row, a preview copy per story, a Goes outward line each, a template path; nothing (a) cannot reach. Rec (a).

**F-3** D1's hash compare at the critic-less `reds` over a file a critic read (the report attached at G5.P). (a) As frame D1 reads: compare at G3, G4, G6 only (drafted: no frame edit); between G4 and G5.P only the group's `tests` performer may write the file (one writer), and only in a `tests` relaunch that re-passes G4. (b) Frame D1 «at G3, G4, G6 also the sha256» -> «at every after_critic also the sha256 of each due document a critic has read»: guards a breach of the one-writer rule at G5.P; cost: one hash per document per exit, a frame 2c ORDER clause ("Critic-less stop ... (D1, presence)") rewritten. Rec (a); (b) if the Lead wants the guard.

## 9. Seams, analogs, trail

- seam (applies after): TR2 after TC-1a TA7 (Old from its New; fallback Old given). TR18 with TQ-1 TQ3 (conditional). TR5 with TC-2's `reds` leaves (W-416JGZ; TC-1a s9 seam line).
- seam (disjoint, checked): TR1 vs TA7; TR7 vs GK-P8; TR14 vs TC-1a2 TA20; TR15 vs TQ3's Old; TR11 vs the path-resolver node (parallel, unseen: it may edit the sentence's tail «relative to the project root (AR-4)»; this Old ends before it).
- not edited, held by another draft: frame 2a `in_critic` "document written" (TQ-1 TQ21's Old spans the cell) and C4-1 `in_critic` (TQ22): read through TR10's due rule instead.
- analogs (not drafted): the `onboard` stage row (onboarding draft OB-P8a, unapplied) writes no person document and needs no `delivery` leave; case files (TC-1a) are no person documents, kept by their own `sha256` road (TC-1a R11), outside D1; export-cases and export-bugs are C3-7 result items written at the delivery launch, whose `report` row already declares `delivery`; the `bug_or_not` body's due rule stays C4-3's (no drafts -> not asked, `empty: no_bugs`).
- Read: the brief; forge/specs/reports/factory-design.md whole; `factory/RULES.md` whole; frame 1, 2a, 2b, 2c, 2d, 3, 7 (F2) by Read/Grep; part3 C3-1, C3-2, C3-3, C3-5, C3-6, C3-7, C3-8 whole, sections 3-5; part3b C4-2 Delivers, keys, test, C4-1 and C4-3 by Grep; part4-2 A20 carried, A21 How checked (Grep); part5 A25; part4-3 readers line (Grep); TC-1a and TC-1a2 drafts whole; TQ-1 draft TQ1-TQ22 by part and its review (lines on L-181JGZ, L-182JGZ, seams); gate-rules-knowledge draft Olds (Grep); onboarding draft OB-P8a (Grep); worklist L-181JGZ, L-182JGZ; `forge/tools/dispatch.py` READER_ROOTS, RECORDS; `forge/tools/refs.py` token forms; `.claude/agents/critic.md` readers lines.
- Measured (Grep, each Old regex-escaped): over `forge/specs/20261125-*.md` each of TR1, TR3-TR17's Olds once (part3, part3b, frame); over all of forge/specs the same Olds also stand in applied drafts only (p1a, p1c, p2a1, p2a2, l164, prestart-gaps PG46: their New already in the parts, checked for PG46, p2a2, l164 by reading the part); TR2's Old in no part (TA7 not applied: part3's `tests` row still reads `test-code, manual-pass`). Positive controls: the report-row hit for the leave search; `gate-rules\.yaml` 9 files for the readers filters.
- Verification: no shell -- `python -B forge/tools/refs.py check` and `wc -c` not run (environment check is outside this role's tools -- a tier with Bash is needed); the Lead runs both. Card ids cited were checked to have one heading each (Grep `^### (A20|A21|A25|A32|C2-1|C2-4|C4-2|C4-1|C4-3|C3-6) `).
