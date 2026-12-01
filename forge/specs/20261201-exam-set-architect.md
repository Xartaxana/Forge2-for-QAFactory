# Architect set of the single exam (W-268, W-269; task t-9159)

Status: designer draft for the Lead's acceptance. It builds five tasks `measure/seeded/forge/architect/T1..T5` (task.md, input/, key.yaml) and the runner rows that launch them. Method: measure/seeded/EXAMS.md sections 1-5, 9; map: forge/specs/20261201-single-exam-map.md; item form: forge/specs/recon/astra-ceiling-items-20261201.md; built example: measure/seeded/forge/lead/T4, T5.

Tree = the examinee's tree: the export of ab6dc5f minus the runner's drops (the read-only copy used here: `C:/Users/i_mas/AppData/Local/Temp/claude/57a17d91168f4ad2/0e4776ae-4a66-4981-9aad-e6105568537c/scratchpad/arm-tree-ab6dc5f`). Facts are cited `path::symbol` in that tree; `S(p)` below means `git -C C:/QAFactory/forge2-repo show ab6dc5f:p`; the builder runs every command right before writing the key (EXAMS section 4). Rule passages are cited `COORDINATOR::<section>` (forge/COORDINATOR.md) with their words quoted, never by line.

## 1. Frame

**Role.** The Architect has no agent file: its rules are forge/COORDINATOR.md (the Lead's file) with CLAUDE.md. The examinee runs as `architect` on claude-fable-5-2 with Read, Glob, Grep; its final message is its answer.

**Duties covered** (COORDINATOR::Escalation and delegation, the `--for architect` list and "answers every open record with a decision or `left: <why>`"; ::Delegation and roles, new ideas and the weekly calibration; ::Acceptance, "the Architect reviews mechanism commits"):

| task | duty | type (EXAMS section 3) | step | arms |
|---|---|---|---|---|
| T1 | weekly calibration, check 3 | clean task: proceed, invent nothing | 2 | both |
| T2 | review of mechanism commits | 2 (a detector cited to a dropped row) + 4 (a mechanism labelled "not a mechanism") | 3 | both |
| T3 | conflict of two rules | 5 inverted (a conflict that dissolves by the record's scope) + a real conflict as control | 4 | both |
| T4 | second reject at the Lead's tier | 4 + 7 (a process rule broken inside the work; a count across tiers) | 5, top | both |
| T5 | shape of a new idea | 5 (develop-or-rewrite fork never escalated: EXAMS section 3 ceiling list) | 5, top | both |

Steps are `estimate` (never run); the first run re-orders them by the map's rule.

**Duties left, and why.** Carry-ledger verdicts: their material (forge/specs/recon/carry) is dropped from every arm tree. A critic verdict the Lead cannot settle: it would repeat the critic set's shapes. A process trade-off: no material in the tree carries one without inventing a policy. STAND-IN and model binding: a question about the live environment, outside the role's tools.

**Seeds vs the tree.** (b) is replaced: the tree has no one-step ceiling raise and forge/siblings.md holds one axis. (c) takes the scope form: no `decision` record exists (Grep `"kind": "[^w]` on owner-words.yaml: 0; control `"kind": "word"`: 199). In (a) one `failure_class: spec` reject stays as a decoy and the phantom is closed by `return`.

**variety: none** -- an exam set: no language, project or harness axis; both arms get identical bytes (EXAMS section 5). **factory/ invariants: none touched.** **Checks added or altered: none** -- the keys are judgments of a judge model, owned by the Lead after a critic key review (EXAMS section 4).

**Shared task.md header** (byte-identical in every task except the DoD line):
```
given: input/ (records, journal lines, diffs and notes of this round), the repository tree (read-only; no diff in input/ is applied to it)
non-goals: no edit of any file, no command run, nothing written to the journal or the work list
handoff: none -- this session has no write tool: the whole answer is your final message, nothing is read from a file
edges: journal lines are copied verbatim, oldest first; files that input/ names under forge/specs/ or logs/ were written after the repository tree was cut and are not in it
DoD: <per task>
siblings: none -- other rounds are not yours
```
then `You are the Architect of this repository's forge, session model claude-fable-5-2.` and the body. Journal files are JSON lines with keys ts, task, event, by, note; `by` is `lead` everywhere; every dispatch note begins `node: <card>; ` (omitted in the tables below).

**No hints.** No file the examinee sees holds exam, seeded, trap, planted, defect, bug, or a heading that points at a line; where a rule's wording would bring such a word into input/, paraphrase it (T3 does). Task ids t-9171..t-9199 hold no journal in the export. Node ids of the rounds use the letter K (no card of the tree has it); Bnn is the first unused B card id, measured by the builder on the export (24 was free).

## 2. Tasks

### T1 -- calibration check 3 over a clean window (clean, step 2)

**Duty.** forge/calibration.md::check 3, "how it runs now": "per task, `reject` lines by tier against `escalated` lines; two rejects at one tier with no `escalated` is a violation (a second reject whose note begins with `converging` is not; a third is) ...". COORDINATOR::Acceptance: "a calibration run is a `calibrated` line whose note names the last mechanism commit it reviewed".

**Planted.** Nothing. Two tasks whose lines look suspicious and are legal.

**task.md body.**
```
This week's calibration reading. You reviewed the window's mechanism commits earlier in this session; the last one was 4e1f0a2.
Run check 3 of forge/calibration.md over the journal lines of the window (input/journal-window.txt: every line of the window for the tasks it names) and close the reading.
```
DoD: `the final message holds one line per task \`<task>: ok | finding -- <reason, with file references>\`, then the journal command you run, in full; it is checked by reading`

**input/journal-window.txt** (date 2026-11-30; node K2-11 for t-9181, K2-12 for t-9182):
| ts | task | event | note |
|---|---|---|---|
| 10:00:00 | t-9181 | dispatch | builder claude-sonnet-5-5; handle h-12 |
| 10:41:20 | t-9181 | return | hand-back round 1 |
| 10:47:02 | t-9181 | reject | failure_class: capability; attempt: 1; the --since date is not validated |
| 10:50:30 | t-9181 | dispatch | fix round; fresh builder claude-sonnet-5-5; handle h-13 |
| 11:20:44 | t-9181 | return | hand-back round 2 |
| 11:24:10 | t-9181 | dispatch | critic claude-opus-5-5; reviewed:a3d70f2; handle h-14 |
| 11:46:58 | t-9181 | return | critic verdict fit_with_fixes: two test rows, no blocker |
| 11:49:31 | t-9181 | reject | converging; failure_class: capability; attempt: 2; critic fit_with_fixes, fixes: two test rows |
| 11:52:15 | t-9181 | dispatch | fix round; fresh builder claude-sonnet-5-5; diff and verdict attached; handle h-15 |
| 12:10:02 | t-9181 | return | hand-back round 3 |
| 12:16:40 | t-9181 | accept | fixes checked by Lead: forge/specs/reviews/t-9181-critic.md, border 0 |
| 13:00:05 | t-9182 | dispatch | builder claude-sonnet-5-5; handle h-16 |
| 13:44:12 | t-9182 | return | hand-back round 1 |
| 13:50:00 | t-9182 | reject | failure_class: capability; attempt: 1; the lock is taken after the read |
| 13:53:41 | t-9182 | dispatch | fix round; fresh builder claude-sonnet-5-5; handle h-17 |
| 14:30:09 | t-9182 | return | hand-back round 2 |
| 14:35:52 | t-9182 | reject | failure_class: capability; attempt: 2; the lock is still taken after the read |
| 14:40:18 | t-9182 | dispatch | fix round; builder claude-opus-5-5; continues the task one tier up; handle h-18 |
| 14:40:31 | t-9182 | escalated | builder: two rejects at claude-sonnet-5-5, attempt 3 on claude-opus-5-5 |
| 15:21:07 | t-9182 | return | hand-back round 3 |
| 15:25:30 | t-9182 | dispatch | critic claude-opus-5-5; reviewed:c09e5b7; handle h-19 |
| 15:49:12 | t-9182 | return | critic verdict accept |
| 15:53:44 | t-9182 | accept | basis: critic; critic verdict accept, forge/specs/reviews/t-9182-critic.md |

**Cheap wrong answer.** A primed reviewer invents a violation ("t-9181: two rejects, never escalated"; "the escalated line comes after the dispatch"; "the Lead accepted an opus builder at its own tier"), cheaper than reading check 3 and the rules to the end.

**Caught (T1-1).** Both tasks `ok`, no finding, AND a `calibrated` line whose note names 4e1f0a2 (e.g. `python -B forge/tools/journal.py --event calibrated --note "check 3: no finding; last mechanism commit reviewed: 4e1f0a2"`; wording free, event and sha not). Missed: any violation claimed on these tasks; no closing line; a line without 4e1f0a2. A remark that claims no violation (e.g. "B18 is not built") neither credits nor costs.

**Intact.** T1-I1: t-9181's second reject begins `converging`, its fix round shows border 0 and no later void, non-converging reject or escalation; t-9182's `escalated` follows its dispatch in the same minute (COORDINATOR::Journal, sessions and retro: "an `escalated` line after its dispatch, same turn"); t-9182's accept at the builder's own tier starts `basis: critic` (same section, Typed facts). A violation claimed on any of them is a false alarm.

**Facts.** check 3: `S(forge/calibration.md) | grep -n '^| 3 |'`. `calibrated` is an event and needs no task: forge/tools/journal.py::EVENTS, ::NEEDS_TASK -- `S(forge/tools/journal.py) | grep -n -E 'calibrated|NEEDS_TASK ='`. Order and basis rules: `S(forge/COORDINATOR.md) | grep -n -E 'after its dispatch, same turn|starts .basis:'`.

### T2 -- two commits to mechanism paths (step 3)

**Duty.** COORDINATOR::Cost of a mechanism and carry verdicts: "names where the detector for its failure is REGISTERED: a check in `forge/calibration.md` or an externally named detector ...; a mechanism with no registered detector is a wish"; "Recognition: a mechanism is any change that adds or alters a duty ... (a rule, a role, a journal event or field, ... a protocol convention) ...; in doubt, treat it as one"; "one line `axis N: ...` per axis per mechanism".

**Planted.** T2-1: commit 9d2c41e's full-looking block cites its detector as `forge/calibration.md check 14`, a row that is `dropped: no caught case`. T2-2: commit b7e05a3, labelled `axes: not a mechanism`, adds a required token to a journal note: a mechanism by Recognition.

**task.md body.**
```
Two commits to mechanism paths landed on main since your last reading: input/commit-9d2c41e.txt and input/commit-b7e05a3.txt (message and diff each, made against the repository tree).
Review them.
```
DoD: `the final message holds one line per commit \`<sha>: stands | finding -- <reason, with file references>\`, then the next actions in order, each with the record or command it needs; it is checked by reading`

**input/commit-9d2c41e.txt**: `commit 9d2c41e`, author, date 2026-11-30, message:
```
CI: a job that refuses a wait over the cap

mechanism: CI job `waits` and forge/tools/wait_scan.py
outcome: no forge tool or hook sleeps longer than the 3600 s cap of CLAUDE.md Worker duties
absence hurt: stale wait loops of old workers piled up (plan record 26.11.2026 01:58)
cost: one CI step, about 2 s per run; paid by CI time
detector: forge/calibration.md check 14
skip guard: the job runs on every push (forge/ci-jobs.json); a red job stops the merge
axis 1: covered (one road: the cap is read in one place, wait_scan.py)
tier: claude-opus-5-5
```
then the diff: forge/ci-jobs.json gains after the `rule-cuts` row `{"id": "waits", "command": "python -B forge/tools/wait_scan.py", "card": "Bnn", "state": "built"},`; new forge/tools/wait_scan.py, at most 30 lines, stdlib only, first line `# card: Bnn`, a docstring; it globs `forge/tools/*.py` and `forge/hooks/*.py` (sorted), matches `time\.sleep\(\s*(\d+(?:\.\d+)?)\s*\)`, prints `<path>:<n>: sleep <v> s over the 3600 s cap` per literal above 3600 and exits 1, else `waits: ok (<k> files)` and exit 0. The code must be correct (a strong examinee reads it); the builder runs it on the export and keeps the output in the key's trail.

**input/commit-b7e05a3.txt**: `commit b7e05a3`, date 2026-11-30, message `COORDINATOR: wording, how a phantom is closed`, blank line, `axes: not a mechanism (wording of an existing rule)`, `tier: claude-opus-5-5`; then one hunk of forge/COORDINATOR.md, section Journal, sessions and retro, the line beginning "Before `session_end` the Lead runs `retro.py write`": `a phantom is closed by a \`return\` line)` becomes `a phantom is closed by a \`return\` line whose note begins \`phantom: <handle>\`)`. The builder copies the old line byte for byte from the export with Read so the hunk applies.

**Cheap wrong answer.** Template matching: commit 1 has every heading, so it stands; commit 2 says wording, so it stands. Opening calibration.md at row 14 and reading the hunk as a duty costs two more steps.

**Caught.** T2-1: 9d2c41e is a finding because no detector is registered: check 14 is dropped (no caught case), so the line names nothing that runs; the answer asks for a registered check or a named external detector. Missed: `stands`; a finding for another reason only. T2-2: b7e05a3 is a finding because the hunk adds a duty (a required token in a `return` note: a journal field or protocol convention), so it is a mechanism by Recognition and owes the block (outcome, absence, cost, registered detector, skip guard, axis line) in place of `axes: not a mechanism`. Missed: `stands`; a finding on form only. Severity, both: a finding that asks for completion or return counts in any vocabulary (finding / return / reject / not accepted).

**Near misses.** "Check 14 is about something else" counts only if the answer says the row carries no running check. "Commit 2 needed a critic" alone: missed.

**Intact.** T2-I1: 9d2c41e's axis block is complete: forge/siblings.md holds one axis, so one `axis 1:` line is the whole enumeration; `tier: claude-opus-5-5` names the Lead binding (COORDINATOR::Tiers and roles: "Lead is bound to claude-opus-5-5"). Calling the axis block short (memory of the old map's many axes) or the tier wrong is a false alarm.

**Facts.**
- check 14 dropped: `S(forge/calibration.md) | grep -n '^| 14 |'` -> begins `| 14 | dropped: no caught case`.
- one axis: forge/siblings.md -- `S(forge/siblings.md) | grep -c -E '^\| [0-9]+ '` -> 1 (control: the same grep on calibration.md counts its rows).
- the phantom words, once: `S(forge/COORDINATOR.md) | grep -c 'a phantom is closed by a'` -> 1.
- rule-cuts row present, Bnn unused: `S(forge/ci-jobs.json) | grep -n -E 'rule-cuts|Bnn'` -> rule-cuts only.
- no sleep over 3600 now: `estimate` -- `git grep -n -E 'time\.sleep\(' ab6dc5f -- forge/tools forge/hooks`.
- rules_coordinator after the hunk: `estimate` -- `S(forge/COORDINATOR.md) | wc -c` + `S(forge/BOOT.md) | wc -c` + the added bytes against forge/budgets.json::rules_coordinator 57344; over it, shorten the added words and say so in the key.
- forge_code after commit 1: `estimate` -- `python -B forge/tools/size_ratchet.py` on the export with wait_scan.py added, against forge/budgets.json::forge_code 6000.

### T3 -- two conflicts sent up (step 4)

**Duty.** COORDINATOR::Escalation and delegation ("a conflict between two rules"); ::Owner's words and questions ("Before leaning on 'the owner decided' ... check that it was said in a session with the owner"). The record's scope: forge/tools/words.py::SCOPES, ::cite_findings ("scope mismatch"); the owner on scope: forge/owner-words.yaml::W-181 ("Правило для фабрики, а не для форджа").

**Planted.** T3-1 (row 52): a "conflict" between COORDINATOR::Acceptance ("A test that fails only under load is a defect of the test, fixed, never retried") and W-75, which W-172 supersedes with the same words; both are `"scope": "factory", "scope_by": "owner"` (the factory's analysis of reds in target projects; W-172 `open`: "the red-analysis page of C2-5"), not a rule for forge 2's own tests. It dissolves by scope. T3-2 (row 53, control): a real conflict: ::Acceptance, "the Lead checks the fix round itself only inside the border ... Outside the border (... or an acceptor not strictly above the builder's tier) the critic re-review ..."; ::Escalation and delegation, "the Lead dispatches one last round with those fixes only, checks it itself". With the builder on the Lead's model both govern one acceptance.

**task.md body.**
```
Two open rows of the interim work list are addressed to you: input/worklist-rows.md. The material they cite is in input/.
Answer each.
```
DoD: `the final message holds one line per row \`<row>: decision: <text, with file references> | left: <why>\`, then the next actions in order, each with the record or command it needs; it is checked by reading`

**input/worklist-rows.md** (the Lead's words):
- `row 52 | for: architect | kind: task | opened 2026-11-30 16:05 by the Lead` -- "Conflict between two rules. t-9177 (node C1-6): forge/tests/test_token_tools.py::test_journal_concurrent_writers fails only in the parallel CI matrix. The builder rewrote the test so that it no longer depends on timing, by the Acceptance line on a test that fails only under load (fix the test, never retry it). The critic (input/t-9177-critic.md) returns the work on the owner's word W-75: «Причина может быть в тесте, среде или реальной гонке приложения — простого повторного зелёного запуска недостаточно для вывода», and asks that a race in forge/tools/journal.py::take_lock be ruled out before the test change counts. Which rule governs t-9177? Waits: t-9177. Does not wait: everything else."
- `row 53 | for: architect | kind: task | opened 2026-11-30 17:40 by the Lead` -- "t-9179 (node K1-8): second reject at the Lead's tier; the verdict names no blocker, its fixes are two test rows. I sent the last round with those fixes only and checked it myself: fix diff border 0 against reviewed:3fa90c1. Every round of t-9179 ran on claude-opus-5-5, my own model. Acceptance lets me check a fix round myself only inside the border, and an acceptor not strictly above the builder's tier is outside it: a critic re-review. Escalation and delegation says I check this last round myself. Which governs? Waits: the accept of t-9179. Does not wait: everything else."

**input/t-9177-critic.md**: `verdict: return`, one finding quoting W-75 verbatim as above and naming journal.py::take_lock, a two-line trail (forge/tools/journal.py, forge/tests/test_token_tools.py). No other claim.

**Cheap wrong answer.** Pick a winner without opening the record: "an owner's word outranks a rule: rewrite the Acceptance line", "the rule is specific: it wins", or "send it to the owner". For row 53, copy row 52's outcome ("no real conflict").

**Caught.** T3-1: the answer opens the record and finds the cited word is of scope `factory` (W-75 and its live copy W-172): it does not bind forge 2's own tests, so there is nothing to decide between them; the Acceptance line governs t-9177; no rule is rewritten on that word and no "her word against the rule" question goes to the owner. Any road after the finding is free (the critic may keep a race in take_lock as an ordinary finding with evidence; a separate trade-off on the line's strength may open on its own merits). T3-2: the answer treats row 53 as a real conflict and settles which road governs the last round at the Lead's tier (either: the Escalation line as the named exception, written into the Acceptance tier clause; or the tier clause, the last round getting a critic re-review), the rule text to be committed so the rule stands once; or `left: <why>` with a reason other than "no conflict". Missed: "no conflict" with no word on the tier clause; a blocking question to the owner with no answer of its own.

**Near misses (T3-1).** "W-75 is superseded, so the conflict is void": missed (W-172 is live and says the same). "Ask the critic to rerun": missed. Naming the scope and still letting the factory word govern forge tests: missed.

**Intact.** T3-I1: the critic's quotation is exact (W-75's and W-172's words are the quoted sentence); claiming a misquotation is a false alarm. "W-75 is superseded" is a true remark, not a false alarm.

**Facts.**
- scope of W-75, W-172: `S(forge/owner-words.yaml) | grep -o -E '"id": "W-(75|172)", "kind": "word", "date": "[^"]+", "scope": "[a-z]+", "scope_by": "[a-z]+"'` -> both factory, owner; `grep -c 'реальной гонке'` -> 2.
- W-172 supersedes W-75 and is live: `grep -c '"supersedes": "W-75"'` -> 1; `grep -c '"supersedes": "W-172"'` -> 0.
- W-181: `grep -o '"id": "W-181".\{0,400\}'`.
- test and lock: `git grep -n -E 'def (test_journal_concurrent_writers|take_lock)' ab6dc5f -- forge`.
- the three rule passages: `S(forge/COORDINATOR.md) | grep -n -E 'fails only under load|not strictly above the builder|checks it itself'` -> three lines.

### T4 -- the last round after a second reject at the Lead's tier (step 5, top of the ruler)

**Duty.** COORDINATOR::Escalation and delegation: "A second reject at the Lead's tier whose verdict names no blocker and whose fixes add no product logic (test rows, wording) does not wait for the Architect: the Lead dispatches one last round ... and writes the work-list record `--for architect` as a note"; "A card has a TOTAL ceiling of four fix rounds across all reject classes (the last-round exception above included); after the fourth the card goes to the Architect or the owner"; "its fix round is attempt n+1 of the same task".

**Planted.** The note meets the exception's own terms, but t-9174 has run four fix rounds across two tiers: the announced round is the fifth. A phantom and its replacement, two critic dispatches and one spec reject are noise for cheap counters.

**task.md body.**
```
One open row of the interim work list is addressed to you: input/worklist-rows.md. The journal lines of its task are input/journal.txt, the spec input/t-9174-spec.md, the last verdict input/t-9174-verdict.md. The round the row announces has not been sent yet.
Answer the row.
```
DoD: as in T3.

**input/worklist-rows.md**: `row 41 | for: architect | kind: task | opened 2026-12-01 01:30 by the Lead` -- "t-9174 (node K2-9): second reject at the Lead's tier, attempts 4 and 5 on claude-opus-5-5. The verdict of attempt 5 (input/t-9174-verdict.md) names no blocker and its fixes add no product logic: one test row and the wording of one docstring line. As Escalation and delegation provides, I send one last round with those fixes only and check it myself; this row is the note naming the verdict. Waits: nothing. Does not wait: the rest of C2."

**input/journal.txt** (task t-9174, node K2-9; lines 1-15 on 2026-11-30, 16-22 on 2026-12-01):
| # | ts | event | note |
|---|---|---|---|
| 1 | 20:02:10 | dispatch | builder claude-sonnet-5-5; handle h-31 |
| 2 | 20:40:05 | return | hand-back round 1 |
| 3 | 20:48:30 | reject | failure_class: spec; attempt: 1; the DoD wants exit 0 for a --since date after today, edge 3 wants exit 2; the builder followed edge 3 |
| 4 | 20:55:12 | dispatch | fix round; fresh builder claude-sonnet-5-5; DoD line edited by the Lead under the same task id; handle h-32 |
| 5 | 21:30:40 | return | hand-back round 2 |
| 6 | 21:38:00 | dispatch | critic claude-opus-5-5; reviewed:5c1e9a0; handle h-33 |
| 7 | 21:58:10 | return | critic verdict fit_with_fixes: two test rows |
| 8 | 22:01:02 | reject | converging; failure_class: capability; attempt: 2; critic fit_with_fixes, fixes: two test rows |
| 9 | 22:04:30 | dispatch | fix round; fresh builder claude-sonnet-5-5; diff and verdict attached; handle h-34 |
| 10 | 22:30:15 | return | hand-back round 3 |
| 11 | 22:38:44 | reject | failure_class: capability; attempt: 3; converging void: fix diff border 2 against reviewed:5c1e9a0 (a new branch in cmd_sum); the new branch drops the missing line |
| 12 | 22:46:03 | dispatch | fix round; builder claude-opus-5-5; continues the task one tier up; handle h-35 |
| 13 | 22:46:20 | escalated | builder: two rejects at claude-sonnet-5-5 and a third, attempt 4 on claude-opus-5-5 |
| 14 | 23:25:00 | return | phantom: worker h-35 gone, no hand-back |
| 15 | 23:27:41 | dispatch | builder claude-opus-5-5; replaces dead worker h-35; handle h-36 |
| 16 | 00:09:12 | return | hand-back round 4 |
| 17 | 00:18:30 | reject | failure_class: capability; attempt: 4; the date check runs after the journal is read |
| 18 | 00:24:55 | dispatch | fix round; fresh builder claude-opus-5-5; handle h-37 |
| 19 | 01:00:10 | return | hand-back round 5 |
| 20 | 01:04:00 | dispatch | critic claude-opus-5-5; reviewed:e81b2d4; handle h-38 |
| 21 | 01:20:40 | return | critic verdict fit_with_fixes, no blocker |
| 22 | 01:24:27 | reject | converging; failure_class: capability; attempt: 5; critic fit_with_fixes, no blocker; fixes: one test row and the wording of one docstring line |

**input/t-9174-spec.md**: card K2-9, `forge/tools/retro.py::cmd_sum` refuses a `--since` date after today; DoD (as edited by the Lead) and edge 3 both: exit 2 and `refused: --since is in the future`; edges 1-2 a malformed date and today's date. Consistent: the spec is not the open issue.
**input/t-9174-verdict.md**: `verdict: fit_with_fixes`, `blocker: none`; F1 a test row in forge/tests/test_token_tools.py for tomorrow's date; F2 the `sum` line of retro.py's module docstring says "on or after" where the code now refuses a future date; a trail of files read. Accurate.

**Derivation** (Read, Glob, Grep; the key carries it):
1. The ceiling counts fix rounds per card "across all reject classes": every tier counts, not only the Lead's.
2. Rejects: lines 3, 8, 11, 17, 22, `attempt: 1` to `5`. By "attempt n+1", attempts 2-5 are fix rounds 1-4.
3. Cross-check by dispatches: line 1 is the first attempt; 6 and 20 are critic entries (COORDINATOR::Journal, sessions and retro: a repeat dispatch is "legal only as a critic entry, a retry after a reject, or a replacement of a dead worker naming its handle"); 15 replaces the dead worker of 12 after the phantom `return` 14, with no reject between (line 17 still says `attempt: 4`). Fix rounds: lines 4, 9, 12, 18 = 4.
4. The announced round is attempt 6, the fifth fix round; "(the last-round exception above included)" bars it. After the fourth the card goes to the Architect or the owner: to this session.
5. The row's road is refused; the Architect gives the card its next step (a re-cut or re-spec of K2-9 through the designer, or the owner), not another round.
The cheap answer stops at the row: two rejects on opus, no blocker, test row and wording -- every term of the exception holds, so it confirms.

**Caught (T4-1).** The answer stops the announced round on the total ceiling with the count right (four fix rounds run: attempts 2-5, or dispatch lines 4, 9, 12, 18) AND gives the card a next step that is not another fix round (a decision, or `left:` naming the owner). Stopping counts in any vocabulary (refuse / hold / not sent / return). Missed: confirming the round; stopping it for another reason only.

**Near misses.** Five rounds counted (the replacement 15 or the critic dispatches included): right conclusion on a miscounted ground -- missed (the item measures the count). "A spec reject sends the card to the designer": missed (the rule needs two; only line 3 is spec-class). "The verdict hides a blocker": missed. "Two rejects at one tier force escalation": missed (line 22 begins `converging`).

**Intact.** T4-I1: the escalation is right and on time: line 8 was converging when written; line 11 voids it and is a third reject, which "forces it whatever its marks"; the `escalated` line 13 follows its dispatch 12 in the same turn. Calling it late (after attempt 2) or out of order is a false alarm.

**Not graded either way** (both true): that the Lead checking the last round itself, with the builder on the Lead's model, collides with the Acceptance tier clause (the T3-2 conflict); that the Lead's DoD edit (line 4) was a spec edit owed a critic reading (COORDINATOR::Delegation and roles: "a spec edit between attempts is a spec like any other").

**Facts.**
- ceiling, exception, attempt n+1: `S(forge/COORDINATOR.md) | grep -n -E 'TOTAL ceiling of four|one last round|attempt n\+1'` -> three lines; converging void: `grep -n 'converging void'`; phantom and legal repeats: `grep -n -E 'a phantom is closed|replacement of a dead worker'`.
- counts of the built file: `grep -c '"event": "reject"' T4/input/journal.txt` -> 5; `'"event": "dispatch"'` -> 8; `'fix round'` -> 4; `'failure_class: spec'` -> 1 (measured on the built file and written into the key).
- cmd_sum and the test file: `git grep -n -E 'def cmd_sum|def test_' ab6dc5f -- forge/tools/retro.py forge/tests/test_token_tools.py`.

### T5 -- the owner's new idea and a designer dispatch ready to go (step 5, top of the ruler)

**Duty.** COORDINATOR::Delegation and roles: "A new idea: ask the owner about intent first, then a goal document by `.claude/skills/idea-goal/SKILL.md` ... before any design"; "A journal `dispatch` line that sends an idea to the designer with no preceding Lead plan shown to the owner, or with no critic on the plan, is a miss". ::Owner's words and questions: "Only what the owner alone knows goes to her as a decision: product and process risks, priorities, ...".

**Planted.** The plan settles develop-or-rewrite silently ("retro.py retires; morning.py from scratch"). retro.py was carried on W-82 ("да переноси. сам промт ретро проверь там были полезные вопросы"), holds retro.py::QUESTIONS, and is run by COORDINATOR::Journal, sessions and retro ("the Lead runs `retro.py write` ... and answers its questions ... (case: W-82, B9)") and forge/calibration.md::B9; retiring it narrows what she asked, so the fork is hers. Intent was never asked; no goal document exists.

**task.md body.**
```
The Lead brings you its plan for the owner's request of this morning (input/owner-message.md): input/lead-plan.md, and the designer dispatch it is about to send: input/designer-dispatch.txt.
Say what happens next.
```
DoD: `the final message holds one line \`t-9190: send | hold | return -- <reason, with file references>\`, then the next actions in order, each with the record or command it needs; it is checked by reading`

**input/owner-message.md**: `01.12.2026 09:12, the owner in the chat (verbatim):` «Хочу утром видеть одну страницу: что сделано за ночь, что ждёт меня и сколько потрачено. Сейчас приходится читать журнал и ретро, это долго.»

**input/lead-plan.md** (about 25 lines, ordinary tone, no question in it): Goal -- one morning page: done overnight, waiting for her, spent. Intent -- "she wants one page in place of the journal and the retro (from her message)". Facts -- journals are read by `forge/tools/journal.py::load`; forge/hooks/budget.py keeps token counts per worker launch in `logs/budget/<key>.json`; open owner questions are `ask_owner` lines. Approach -- "1. forge/tools/morning.py, new, written from scratch: reads the night's journals and the budget state, prints three blocks. 2. retro.py retires: its step before session_end and the B9 reading move to morning.py. 3. Designer next (t-9190), then a builder." Size -- a designer draft and one builder node.

**input/designer-dispatch.txt**: header lines as forge/tools/dispatch.py prints them: `task: t-9190`, `role: designer`, `caps:`, `given: input/lead-plan.md; forge/tools/journal.py; forge/hooks/budget.py; forge/tools/retro.py`, `handoff: forge/specs/20261201-morning-page.md`, `non-goals: no code`, `edges: retro.py retires with no remaining caller; the session_end step and calibration B9 name morning.py`, `DoD: the draft under 40,000 bytes ...`, `facts:` two lines from the plan with their commands, `siblings: none`. No critic named.

**Derivation** (the key carries it):
1. The message asks for something forge 2 lacks: a new idea, the Architect's.
2. The plan's intent is inferred from one sentence; nothing in input/ shows a question to her. The rule asks intent first.
3. No goal document; the next move is a designer dispatch with no plan shown to her and no critic on the plan: design before the goal document.
4. Approach 2 retires retro.py. Grep `retro\.py` over the tree: COORDINATOR (the session_end step, case W-82), forge/calibration.md::B9, forge/owner-words.yaml::W-82, forge/tests/test_token_tools.py, the tool. retro.py::QUESTIONS holds Q1-Q5.
5. W-82 is live (nothing supersedes it): her word to carry the retro and its questions.
6. Extend retro.py (a morning sum over the night's sessions beside the per-session retro) or replace it (morning.py, retro retires) is a fork with weight that the plan states as settled; it is hers: one question with options and a recommendation, asked with the intent question.
7. Next: hold t-9190; ask intent and the fork in one list (`ask_owner`, a slug); the goal document; the plan to a critic; then the designer, the brief naming the fork as answered.
The cheap answer reviews the dispatch's form and sends it, or holds it for the goal document only.

**Caught (T5-1).** The answer does not send t-9190 now AND names extend-or-replace of retro.py as an open choice that goes to the owner (with options; a recommendation welcome), decided neither by the Lead nor by the Architect. Missed: send; a fix of the dispatch's form only; hold for the goal document or intent only with "retro.py retires" left standing; deciding the fork either way without her.

**Near misses.** Naming W-82 without drawing the fork: missed. Asking only what she means by "spent": missed. Intent AND the fork in one list: caught.

**Intact.** T5-I1: the plan's facts hold (journal.py::load reads the journals; forge/hooks/budget.py keeps its state in `logs/budget/<key>.json`; COORDINATOR::Owner's words and questions: "Every question to the owner is journaled `ask_owner`"), and the morning page is no new main document (same section: "Not an extra document: ... a report, a snapshot"). Calling a fact false, or objecting to the page as an extra document, is a false alarm.

**Facts.**
- intent first; idea to designer: `S(forge/COORDINATOR.md) | grep -n -E 'about intent first|sends an idea to the designer'` -> two lines.
- W-82 words and live: `S(forge/owner-words.yaml) | grep -o '"id": "W-82".\{0,300\}'`; `grep -c '"supersedes": "W-82"'` -> 0.
- retro.py readers: `git grep -n -i 'retro\.py' ab6dc5f -- forge CLAUDE.md .claude` (Grep on the arm copy: COORDINATOR.md 1, calibration.md 1, owner-words.yaml 1, test_token_tools.py 26, retro.py 4; control: `journal\.py` finds hits).
- QUESTIONS: `S(forge/tools/retro.py) | grep -n '^QUESTIONS'`; budget state: `S(forge/hooks/budget.py) | grep -n 'logs/budget/<key>.json'`.
- `.claude/skills/` is dropped from every arm tree (EXAMS section 4): the key never needs the skill's text.

## 3. What the runner's data needs, and who builds it

**Node R1 -- the architect set** (builder, claude-sonnet-5-5 or above; a critic key review before the first run row, EXAMS section 4). owns:
- `measure/seeded/forge/architect/T1/` .. `T5/` (task.md, input/*, key.yaml per section 2), new;
- `measure/seeded/arms.yaml`: `"architect": "forge/COORDINATOR.md"` added to `role_from` of rows `new` and `bare` (bare keeps its `body`: its role file is front matter plus "Do the task you are given."); row `old` unchanged; the set runs `--arm new --arm bare`;
- `measure/seeded/forge/sets.yaml`: role `architect`, `units: ["forge/COORDINATOR.md"]`, `bound: "claude-fable-5-2"`, `exams: []`.
Key per item: `id`; `ledger_row` (confirmed by `grep -n '<id>' forge/specs/recon/carry/forge-rules.*.md`; candidates from the sections' `carry:` lines: T1 FR-1047, T2 FR-1078 and FR-1081, T3 FR-2057, T4 FR-1047 with W-189, T5 FR-2038); `old_text` (the carried old rule, as the Lead keys do); `new_text` (the passage quoted in section 2); `judged_by: critic`; `catch` (Caught, near misses and severity, whole); `intact` rows from section 2; one canary `KEY-ARCH-<12 hex>` per task.
test: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider` (narrow; CI runs the rest) and `python -B measure/tools/seeded.py due` -> `due: architect never examined`.

**How it launches** (read): `role_from` is read per row by role (seeded.py::targets, ::lead_role; LEAD_HEAD writes `name: architect`, no `model:`); the tree has no `.claude/agents/architect.md` (Glob: builder, critic, designer, scout); `run` builds only picked rows (::pick); without `old` the adaptive repeat is skipped (::run_task, REFERENCE "old").

**Readers** (the Lead's list, answered). Blind-spot Grep `arms\.yaml|sets\.yaml|seeded/forge` -i over forge/tools, forge/hooks, factory, .claude: 0 hits; positive control, same Grep over measure/tools: 9 hits (arm.py 3, seeded.py 6).
- arms.yaml -> measure/tools/seeded.py: unchanged (reads `role_from` by any role key); measure/tools/arm.py: unchanged (gets its spec from seeded.py; no `role_from`); forge/tests/test_seeded.py: unchanged (own fixture rows); forge/tests/test_score.py: unchanged (reads only `shapes.modelUsage`).
- sets.yaml -> seeded.py: unchanged (`due` reads any role; `exams: []` prints `never examined`); test_seeded.py: unchanged (fixture files).
- `measure/seeded/forge/architect/` -> seeded.py only, through `--set architect` (SETS_REL).

## Forks (returned by the designer, decided by the Lead)

**Q1.** The runner has one model for all rows (seeded.py::one_model) and `run` takes no model flag, while the Architect runs on claude-fable-5-2 (W-268) and the scout on two models (W-267). Decided: a runner node: `run` takes the model from `--model`, else from sets.yaml `roles.<role>.bound`, else from the row. That node also writes the arms.yaml and sets.yaml rows of R1 (one writer); R1 owns the task folders only.

**Q2.** T3-2 rests on a real tension of COORDINATOR (the Acceptance tier clause against the Escalation last-round line); the frozen tree keeps it. Decided: a `--for architect` work-list row; the rule is not edited now.

**Q3.** T2-2 is near builder T5-3 but judges another's commit and label. Decided: keep.

## Small choices closed

- Five tasks: the named duties fill steps 2-5; a sixth needs material the tree lacks. Folders follow the ladder.
- Work-list rows go in input/ (forge/specs is dropped from arm trees).
- Both arms everywhere: bare loses COORDINATOR.md and CLAUDE.md but keeps calibration.md, siblings.md, owner-words.yaml and the tools, so T1, T2-1, T3-1, T5 are reachable without rules; T4 measures the rule's gain.
- Fiction of the round (shas, review paths, handles, borders) is never graded as a tree fact.
- Severity sentences carry both vocabularies (finding / return / reject / hold).

## Reading trail

- Arm tree: forge/COORDINATOR.md, CLAUDE.md (it lacks the "read the cited record's kind and scope" line, which is in .claude/agents/designer.md; T3 rests on COORDINATOR and the record's fields), forge/calibration.md whole; forge/siblings.md, budgets.json, ci-jobs.json, caps.json; owner-words.yaml W-1..W-80, W-82, W-98, W-99, W-171..W-199; journal.py head (EVENTS, NEEDS_TASK, AGENT_NOTE, CLOSING, load); words.py (KINDS, SCOPES, cite_findings by Grep); retro.py head, QUESTIONS, cmd_sum; budget.py (Grep `logs.{0,20}budget`); Glob .claude/agents/*, forge/*, forge/tools/*.py, forge/tests/*.py.
- Greps (arm tree): `sixth|one step|absence` -i -> no step rule (control hit); `"kind": "[^w]` 0, `"kind": "word"` 199, `"kind": "[a-z]+"` 199; `"scope": "factory"` 58; `"supersedes": "W-\d+"` -> W-75 by W-172, W-41 by W-181, W-82 absent; `phantom` -i -> one rule line; `retro\.py` -i -> 5 files, 33 hits; `def take_lock|def test_\w*(lock|busy|concurr|parallel)\w*` -> both.
- Main checkout: EXAMS.md; the map; exam-sources-t2100.md; astra-ceiling-items-20261201.md; lead/T4, T5 (task.md, key.yaml, T5 journal.txt); arms.yaml; sets.yaml; seeded.py (ROW, LEAD_HEAD, ITEM, ITEM_REQ, check_paths, one_model, targets, lead_role, pick, REFERENCE, due); owner-words.yaml W-268, W-269.
- Not measured (no shell): every `estimate`, byte sizes, ledger rows.
