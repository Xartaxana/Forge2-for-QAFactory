# Architect session 2026-12-08: answers to the open `--for architect` records

Session 339087cb, the owner switched it to the Architect ("Разбери очередь архитектора"). One answer per record: a decision or `left: <why>`. Each number names its command.

## L-66 carry ledger forge-hooks: decided
The record named 535 rows; `python -B forge/tools/carry.py unplaced` listed 22 at the start of this session (the rest got their verdicts on 26.11 and 01.12). All 22 have verdicts now: 21 `dropped` with a reason each (decider `architect 2026-12-08`), FH-2080 `carried` at CLAUDE.md Worker duties (the token rule already named it as its case; the id joined that section's `carry:` line). After: `carry.py unplaced` prints `none`. `carry.py check` stays red on 15 rows whose home is forge/calibration.md or forge/siblings.md; they wait for L-57 (the owner's word), not for this record. Commit a9e7687.

## L-146 foreign_write, the class "a named git target judged as main": closed; N6 is no product logic
Read: forge/hooks/foreign_write.py git_chain, git_target, git_writes, main_refusal, main_rule, judged_trees at HEAD, and the verdict forge/specs/reviews/bugs-1208b-rereview3.md.
- One resolver: git_target feeds both git_writes (protected roots) and judged_trees (the main-checkout rule). No second reader of the -C chain or of --git-dir/--work-tree was found in the file.
- My own probe, 20 commands on a scratch clone, a linked worktree and the main checkout (`main_rule` called in memory; nothing written): main named by `--git-dir` (with a trailing slash, with `/.`), by `GIT_DIR=`, by `export GIT_DIR=`, by `-C`, by `cd`, by a `--work-tree` into a subfolder, each from the clone -> refused with the right letter; the clone or a worktree named from main -> not refused; `--git-dir=<clone>/.git checkout -b q` from main (main is the work tree) -> refused. 0 mismatches of 19 expected values.
- N6 (the judged_trees call is made only when the subcommand is in LETTERS): main_refusal already returns None for a subcommand outside LETTERS, so the gate repeats an existing condition one call earlier. No verdict changes on any input where journal.py loads; with journal.py broken it gives back the behaviour of before the round. It is a hoist, not a new branch: border 0 stands.
- Left as it is, knowingly: with journal.py broken, a letter command still skips judge (main_rule raises, the guard warns and passes). The hook's warn mode is its design (a hook crash never blocks work), a broken journal.py reds every store tool at once, and the guard prints `not checked`. No code.
- Wrapper forms (`env GIT_DIR=... git`) are not read: W-253, D-31.

## L-123 t-9226, second reject at the Lead's tier: the Lead's handling stands
The journal trail: reject 1 not converging, reject 2 `converging` with wording-only fixes F8, F9, one last round, accept `fixes checked by Lead ... border 0`. Verdict forge/specs/reviews/t-9226-positive-set-r2.md has no blocker line. This is the second-reject rule of Escalation applied as written. No rule change.

## L-140 gateway N3 (t-9273), four fix rounds: no new rule
left in part: the journal of t-9273 and its verdicts are not in this clone (a positive control of the same grep finds t-9226 and t-9570 in logs/journal), so the trail is read as the record tells it, estimate, not verified. Decision on what the record asks: no rule. The class it names (a guide one-liner that passes while reading nothing; a path relative to the calling shell) is already the positive-control duty of CLAUDE.md Worker duties and the absolute `owns:` of the Dispatch form. The Lead decided under W-357, which covered that week.

## L-80 the Architect's start checklist: the rule now names forge 2's own steps
forge/COORDINATOR.md Tiers and roles pointed to a frozen file on the owner's computer that no cloud session can read and whose steps name old-forge files. The line now reads: the start print, `worklist.py list --for architect`, Delegation and roles (where W-301's "takes first" rule stands). The old file's four-layer commit review is not carried as text: forge 2 reads a mechanism commit by Cost of a mechanism (outcome, origin run, cost, detector, skip, axes). Ledger row FR-1009: `carried-differently`. Cutting the line whole would have needed the owner's word (rule-cuts gate), so it is reworded. .claude/agents/architect.md needs no edit: it sends the Architect to "the checklist named there". This session ran those steps.

## L-118 records of two live sessions: one road
The shared stores (forge/worklist.yaml, forge/owner-words.yaml) are sealed over all their records, so a commit can carry them only whole. Decision: that is the road. A record is a done fact once its tool wrote it, like a journal line, and is not "another session's uncommitted path"; whichever session commits records first commits both shared stores whole and together (a record may cite a word, `worklist.py check` resolves `owner:W-<n>`). Rule text: forge/COORDINATOR.md Parallel writers, gap (4). No code.
Edges, measured in forge/tools/worklist.py::source_problem and cmd_check: a source path is checked for existence only at `add`, a commit sha not found locally is an info line, a W-id must resolve (hence "together"). If a neighbour's record names a hand-written file the neighbour has not committed and a check reds on it, the neighbour's commit clears it; the committing session never edits the record and never commits that file. A neighbour's journal file stays its own path.

## L-108 and L-121 the first calibration: read
One record twice. The reading is forge/specs/reports/20261208-calibration-1.md; the journal carries the `calibrated` line.

## t-9574 (L-88, retro counts store-tool refusals), four rejects: one last round, then closed
Journal: `journal.py rejects t-9574` prints four rejects, all capability. The remaining verdict (forge/specs/reviews/bugs-1208c-rereview3.md on w/t-9574) held one blocking finding of one expression (D1), one regex (N1) and a wrapper-head question (F1).
- Ruled: D1 and N1 are fixed exactly as prescribed; F1's unquoted mention is dropped (closing it needs a table of wrapper heads, the class W-253 cut; 0 misbooked of 858 real results by the critic's count); F1's quoted-mention row is added. Then a critic re-review (the verdict was a blocker), then the Lead's accept.
- Weighed and not taken: moving the count into the journal (each store tool writes a `refuse` line on its own refusal). It would remove the transcript reader, but journal.py cannot journal its own refused write ("a refusal writes nothing"), so two roads would remain. The transcript reader stays the one carrier that sees all the store tools; retro.py's head names it as the one exception to "counters read journal lines".
- The lesson is the Lead's dispatch form, not a new rule: the first DoD of the task did not run forge/tests/test_token_tools.py, so four red rows went unseen for a round.

## Told to the owner
- forge/COORDINATOR.md stands at its ceiling: 59392 of 59392 bytes (`python -B forge/tools/size_ratchet.py`). The next rule line there needs a cut by her word or a `ratchet-raise:`.
- All six roles are due for the exam (`python -B measure/tools/seeded.py due`: 14 to 27 edits since 1d371b2). Exam work waits for her (L-122, L-124, L-125, L-72).
