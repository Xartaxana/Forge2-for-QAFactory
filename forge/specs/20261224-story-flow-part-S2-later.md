# The story flow, part S2: the later nodes N5 to N13

These are the nodes of forge/specs/20261224-story-flow-part-S2.md ("the part file") that the thin pass does not build, moved here word for word by its revision r3 (t-11003CWD, 24.12.2026). Each node is redrafted before it is built, with its test lines, which r2 cut for size in N5 to N7, N9 and N11 to N13. The seams file, forge/specs/20261224-story-flow-seams.md, wins over this text. The names "the leader", "the record", R, A and Q are the part file's.

Changed in the move, by the reviews and the seams file: N5 (Q21: a pass inside a cut launch), N6 (S2 review F6 and seams Q6: one row per predicate; P review F12: P.2 at `reds`), N10 (F12: the timeout question at `reds`), N11 (S2 review F7 and seams Q5: a late check).

| node | kind | nonblank lines, code / test (estimate) |
|---|---|---|
| N5 limits, reasons, red causes, the knowledge list | data, code | 70 / 60 |
| N6 the other predicates of G1 to G5 | data, code | 130 / 125 |
| N7 second return; `without` at a dead end | code | 30 / 30 |
| N8 critic: step, marks, rounds, travelling findings | code, brief | 120 / 110 |
| N9 the probe | brief, code | 25 / 25 |
| N10 stops | data, code | 120 / 115 |
| N11 late requirement | code | 60 / 55 |
| N12 work goes on while an answer is awaited | code | 40 / 35 |
| N13 back from the report | code | 45 / 45 |

Later: about 640 nonblank lines of code. Estimate, not verified.

## 3. Later nodes

### N5. Limits, reasons, red causes, the knowledge list

`data/gate-rules.yaml` gains three keys beside `rows`. `ReadGates(root)` in `pages_check/due.go` becomes the one reader; `ReadGateRules` returns its rows.

- `limits`: `returns_max` 2, `fix_rounds_max` 2 (fix rounds, so up to three reads: A3), `follow_up_max` 2, for the story only. A missing value is a package defect.
- `reasons`, the words of `results.reason`: why an obligation has no result. `needs` names fields of `results` (R9: `attempts`, `question`, `where` beside P's `why`):

| word | needs |
|---|---|
| `stand unavailable`, `source unavailable`, `time limit twice`, `stand not reset` | `attempts` |
| `no reliable expectation source`, `code not written yet`, `no tool for this surface` | `why` |
| `executed by agent, no evidence`, `unstable: failed, then passed` | `why` |
| `person decided not to check` | `question`, an answered one |
| `waits for an answer` | `question` |
| `not executable here` | `where` |
| `field absent from the response`, `step impossible in the product` | `why`, `question` |
| `other` | `why`, `attempts` |

- `red_causes`, the values of `reds.cause`: `product_bug` (needs `bug`), `test_error`, `case_or_expectation_error`, `expectation_stricter_than_requirement`, `environment`, `wrong_version`, `flaky`, `no_defect`, `mock_stale`, `other`. All need `root_cause`, which may say "not established: why".
- Otherwise: a word outside a list is kept as written, needs what `other` needs, and is shown as provisional under its own name. No reason counts as proven.
- These words are for an obligation with no result. A `passed` from a launch that was cut is a result, not one of them: it stands on its `quote` (seams file, Q21); without one it is `unknown` with `why`.
- **The knowledge list on the led road.** The leader knows it: the ids of the rows it put whole into the brief. They stand in the `stage_start` row as `knowledge` (S1), `[]` for none. S2.1 then also asks one finding per id (`about: knowledge:<id>`, an `outcome` with its ground). A row without the field is unknown: the stage is handed again.

### N6. The other predicates

One row per predicate with a cell `stages`, about 37 rows against the ceiling of 50 (seams file, Q6); N6 is redrafted on this form. G1 to G5 and the rule for their ids do not change. Each row names a predicate of N1's map; one with no function is refused by the reader, as today. Each part writes its functions in its own file (R8). Placements are the seams file's: at the exits of `sources` to `reds` alone, none at `report`. A row with `"once": true` runs at a grouped stage only with its last group, over all groups.

The table is still in the old form, one row per predicate and stage; the redraft turns its first column into ids of one row each and the placements into the cell `stages`.

| row | predicate | what must be in the record | the door |
|---|---|---|---|
| G1.1 | S2.2 | each requirement has `text`, a live `source`, a `placement` (checked or not, and why) | complete the row |
| G1.2 | S2.3 | the understanding is newer (`seq`) than every source and requirement this stage wrote | revise the understanding |
| G2.1 | S2.4 | a run with evidence; with `no_runs`, a finding `unavailable` with attempts | start the product, or record the attempt |
| G3.1 | S2.5 | each requirement placed as checked has an expectation and a check with a `then` | add them, or change the placement |
| G3.2, G3.3 | C.1 `change_named`, C.2 `expectation_sourced` | C | C |
| G4.1 | S2.6 | cases, tests and links agree both ways (`trace.go::gap`) | revise or withdraw |
| G4.2 | S2.7 | each obligation of the group has one live result with a run or evidence, or a reason with its needs | run it, record evidence, or give the reason |
| G4.3 | S2.8, `when: after_critic` | each live automated test has a probe finding (N9) | the critic once more, for those tests |
| G4.4 | C.3 `sides_named` | C, per group | C |
| G4.5, G5.2 | C.5 `red_change_grounded` | C, per group and at `reds` | C |
| G5.1 | S2.9 | each red has `cause`, `root_cause`, `acts`, `evidence`; `product_bug` names a live bug; each bug has `title`, `steps`, `expectation`, `source`, `fact`, `repro`, `file`; each suspicion handed over has an outcome. A missing `severity_why` is no debt | complete the row |
| G5.3 | S2.10 | each obligation of every check has a result or a reason | give the reason |
| G5.4 | S2.11 | each late requirement is confirmed, withdrawn or shown as unconfirmed (N11) | withdraw what the person refused |
| G1 to G5, a row each | C.4 `agent_changes_named`, `once` | C | C |
| the stages P names | P.1 to P.4 | P; P.3 is the one on build and stand; at `reds` all four, P.2 included, read the whole record | P |
| G1, G3, G4, a row each | D.1 `document_due`, `once` | D | D |
| a stage with a due document and a critic | D.2 `document_as_read`, `when: after_critic` | D, from N8's digests | D |

A problem about a row of an earlier stage belongs to the stage that is leaving; one left after the last return is a dead end (N7). Code checks presence and links; whether a reason is good is the critic's and the person's.

Edges: an unrelated new row never reopens a met rule; a story that starts at a later stage owes nothing of the skipped ones; one timeout at `tests` and a second at `reds` on the same checks is seen at `reds`.

The first of these predicates that asks whether a question is answered brings `Input.Answered` with it, by a `questions` id or `answer:<task>/<n>` (seams file, Q10).

### N7. Two returns, and going on without

- For a story the return is given while the stage and group have fewer than `returns_max` `gate_return` rows since their last `gate` row. The free request keeps `r.returned` and its one.
- A story's dead end offers `retry`, `without`, `stop`; at the report `without` is not offered, since nothing follows it (R1). The `dead_end` row carries `"without": true`; `free.go::offeredAt` offers the word only then. With it the `exits` row says `went_on`, the next brief names what is missing, the report lists it. It is her decision, not a pass.

### N8. The critic

**The step.** With the gate met, the leader hands the critic's brief as a step: a `stage_start` row with `"critic": <round>`, the door `part_next_led`; the chat's agent starts it (A5). The critic rows are G3.C, G4.C and, at `report`, T4.C, with `when: "critic"`; the stage row's `critic` names one. If the leading agent did the step itself, it says so with `next --self`, row `self_done` (R12), and the `exits` row reads `not_independent`.

The row also carries `documents`: the sha256 of each due document (a live `delivery` row's `path`) handed to this round, through the extra fields of `startRow` (R3). `Input` then gains `Read`, document to digest of the last round, for D.2.

**The brief** holds: the goal; the craft pages with their `critic_criteria`; the lines C and P give for this stage, as rows S1 enters; the commands that print the sections left; the findings travelling here; at `tests`, the group's planned checks. It says: you change nothing; quote the line; a defect is a finding with mark `open`; what you did not look at is a note; leave at least one note.

**Where it writes.** `findings`, in four fields: `gate` (the critic row), `mark` (`open`, `fixed`, `not_taken`, `taken_failed`, `outside_control`, `travels`, `note`, `critical`), `probe`, `method`. From this node on only a critic's step may write them, by the step in flight (R4).

**Rounds.** While an `open` finding stands and fix rounds are left: the findings go back by `sendBack`, the gate runs, a fresh critic reads the open findings and their rows only, and marks each. After the last round, or at `outside_control`, a finding travels: it holds no gate and is no dead end (W-482XPQ), later briefs name it, only a later critic sets `fixed`, the report lists the rest. A `note` opens no round. Under an approved plan a fix changes no approved expectation; such a finding reaches the person unfixed (W-483XPQ).

Edges: no finding and no note: handed once more, then `critic: silent`, said in the report, and the story goes on (invariant: silence is never shown as approval); `change` at the stop starts the count anew (invariant: only her word gives more rounds).

Tests: an executor's `mark: fixed` is refused; a finding open after two fix rounds travels, never a dead end.

### N9. The probe breaks the test, not the product (A22)

In the tests critic's brief, per automated test, in this order: put the value a broken product would give in place of the product's answer; for a test on a double, change the double's answer; with neither, invert the check and say why; else `impossible` and why. Never the expected value, the matcher or the message, never a product file; on a copy where the runner takes one, else in place, the bytes restored.

Each probe is a finding about the test: `probe` `failed`, `survived` or `impossible`; `method` `value`, `double`, `inversion` or `observed_red` (a red at the test's own check spares the probe). `survived` is an `open` finding. A timeout or a fault in setup is not a failed probe. `impossible` is reported as not proven and holds nothing.

Code: at the critic's hand the leader stores each live test file's sha256 in the `stage_start` row, by `startRow`'s extra fields, and compares at the return. A difference sends the critic back to restore; a second one is a dead end naming the file.

### N10. The stops

**Data.** A stop is a gate row with `when: "stop"` and a field `steps`; the stage row's `stop` names it.

| row | stage | steps and words |
|---|---|---|
| G1.P | sources | `sources`: `agree`, `change`, `stop`; then `understanding`: `approve`, `always`, `change`, `partial`, `stop` |
| G3.P | plan | `approve`, `always`, `change`, `partial`, `intent`, `stop` |
| G5.P | reds | for each draft: `bug`, `not_bug`, `later` |

The text, with the price of each word, is an `assignments.yaml` row of kind `stop_question`, in the form of `changes_question`. The report has no stop while nothing goes outward (fork 2). P adds the key `stops_waived` with this node (R9).

**The timeout question.** When two `timed out` runs of a group (at `reds`, of the whole record) share checks and no later run finished them (P.2's own condition), the leader itself writes the question at the gate, by `writeQuestion`: `form: timeout`, `holds` the ids of those checks, the words `again` (with a longer limit), `without`, `stop`. `free ask` cannot name rows, and P.2 reads `holds`. From then on the brief no longer tells the executor to ask it. Where nobody is asked it is not written: P.2 takes `not run` with `why`. Test: P.2 is a debt before the question and none after.

**Who asks.** The leader, in `gate`, as `changes` does it: `writeQuestion`, then `asked`. The file also holds `stop`, `step` and the sha256 of the document shown. All open questions of the stage park with it in one message; only G1.P comes as two (W-395JGZ).

**The path, extended once for both roads** (`free/ask.go`): one `Q.offers()` for a ban, a changes question and a stop, in place of each kind named; `opened.Add` only for a question with a glob; an option at a stop starts no answer turn, except `change`, `partial` and `not_bug`; an offered word may repeat per item (`1:bug,2:not_bug`), and the question is open until every number has a word (N11 uses the same).

**Words at a stop** never pass it. `answerTurn`, the free request's own step, hands them to the stage's executor, which does the edits and leaves a finding that says how it read them. Then the gate runs, the critic if rows changed, and the stop is asked again with that reading as its first line. After `follow_up_max` such turns no further turn starts; the stop stands.

**The moves.**

- `agree`: the next step. `approve`: the stage is left; at G3.P `approved_plan_seq` is the record's `seq`. `always`: as `approve`, and a knowledge row `stops_waived.<row>` with this answer as its source.
- `change`, `partial`: an answer turn with her words, refused while there are none. `intent`: back to `sources`, `approved_plan_seq` cleared. `stop`: as `resume --choice stop`.
- `bug`, `later`: the story goes on. `not_bug`: one answer turn of the reds, to withdraw the draft and write what she said.

No drafts: no stop. A manual pass with failed cases comes in the same message (W-396JGZ). With nobody to ask the stop is carried, `exits` says `went_on`, the report names it, `approved_plan_seq` stays empty.

Edges:
- The document changed since it was shown: the stop is asked again and says why. Invariant: she approves what she was shown.
- A second word is refused: the first stands.

Tests: "yes, go ahead" passes nothing and the stop comes back; comparison approves nothing; the free request's question tests pass unchanged.

### N11. A late requirement (A3)

W-465JGZ: "точно не утверждать заново, но все новые требования должны быть подтверждены человеком".

- Late: the first row of its chain has a `seq` above `approved_plan_seq`, or, when that is empty, above the last `exits` row of `plan`.
- The stage that finds it writes it with `found_while` and goes on; the plan is not reopened. At `tests` and `reds` the same stage writes its expectation and check. At `report` only the requirement is written; the report's own text shows it as unconfirmed and not proven, with no gate (R1, fork 3).
- A check written into a group after that group's last hand-out leads the group again, once; one that comes later is named in the report as not run.
- With its gate met, the leader writes one question for all late requirements of the stage (`form: late`, per item `yes`, `no`, `later`). It holds no work, as N4's. Open ones come once more at the end (`openList`).
- S2.11, at the exit of `reds`: `yes` is confirmed. `no` with a live row is a problem, whose door is to withdraw it. Everything else passes marked `unconfirmed: <why>` and is never counted as proven. A `no` that comes later goes into the report's brief; no gate sees it.

Edges: comparison and night: every one is `unconfirmed`; a late requirement that changes the goal is a critical question (N13). Invariants: no second plan stop; none proven without her word.

### N12. Work goes on while an answer is awaited (A28)

- A question or a dead end holds its own group; the leader hands the others first and says which waits. Until this node a dead end in a group stops the request (N1). Between stages nothing runs ahead.
- Asked again: `ask --follows <n>` names what is unsettled. After `follow_up_max` the next is refused and the stage ends as a dead end.
- A suspicion: `product` and `tests` may close a finding with outcome `handed` and a `why`; the reds' brief lists them, G5.1 owes each an outcome or a bug.

Edges: all groups wait: one message with all questions; an answer for group 1 while group 2 runs is kept until `next` (invariant: one worker per step); `handed` without `why` is a problem of the stage that wrote it.

### N13. Back from the report, only for a critical error

By W-459HOU and W-462HOU, as FACTORY.md section 3 gives them. Critical: it changes the goal, the bounds or an expected behaviour, or makes the report's conclusion false.

- Whoever finds one at `report` writes it (`mark: critical`, or `ask --critical`), naming the rows. A mark reopens nothing: the leader asks one question, `reopen` the stage for these rows or `leave`. In comparison and night it is `leave`, and the report calls it critical with stage, rows and ground.
- `reopen`: that stage is handed with the words and rows. Then each later gate runs on the record as it stands; a stage with no problem is not handed again, the report always is.

Edge: a doubt whether it is critical is asked the same way.

## What only these nodes add to the part file's other sections

**Differs from the free request.** Two returns, `without`, critic, stops: more returns, a step after the gate, words per item. Reason: spine 4 and 5; approval is the story's.

**Readers.** Rows of N6, N8 and N10 in `data/gate-rules.yaml`: the package walk (S1-1) later knows the `critic` and `stop` cells; `forge/budgets.json` (`gate_rules`) and `forge/mechanisms.json` count each row, about 37 by N6's form. New fields of `Q` for a stop: `state.go` and `brief.go` print a stop's state.

**The answers a factory node owes, for N5 to N13.**

- **project differs:** a project's own words for reasons or causes are kept; `always` removes a stop, one cell of a stage row removes a critic; no automated tests: empty outcomes and manual evidence meet G4; no version control: C and P say what is unknown. At each limit the work is kept and the person can give more. File layout: n/a -- package-internal.
- **free agent:** not shown yet; the pass that builds the node shows it. The nodes give: approval by a chosen word tied to the document shown, no late requirement counted as proven unasked. A free request gets nothing new and loses nothing, shown by its own tests.
- **harness:** no node names one. With no subagent the leading agent does the critic's step, and the record says so.
- **owners of the checks:** S2.2 to S2.11: data (presence, xref). Critic rows: judgment, accepted by the next critic or the person. Stop rows: intent, the person.

| choice | otherwise |
|---|---|
| an unknown reason or red cause | kept under its own word, provisional |
| an answer at a stop outside the offered words | kept, read by the executor, the stop asked again |
| a critic's mark outside the list | the writer names the list; the words stay in `text` |
| a silent critic | once more, then named |
| an unknown `critic` or `stop` name in a stage row | package defect, naming the row |

**Cost.** Four critic reads about 900 s and the price of two steps, a fix round 250 s, free words at a stop one turn, 150 s and 0.4 USD; a stop answered by a word costs nothing. The critics alone take near half of the ceiling. Proposal: switch them on one at a time, the tests' critic first, and keep each by what it caught.

**Small choice closed:** the leader, not the executor, writes the timeout question (N10).
