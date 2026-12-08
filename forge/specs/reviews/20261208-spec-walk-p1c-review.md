# Review t-9597: p1c draft (levels, frame, pages) -- critic, 08.12.2026

Object: the p1c draft r0; brief: plan v4 with fork decisions 1-10. Reviewed at HEAD f2118ad (`git diff --stat a9598ad HEAD -- forge/specs factory` is empty).

## Verdict lines
- p1c draft: blocker -- the stop waiver breaks fork decision 1 twice (F1, F2); failure_class: spec (the draft came before the decisions). 4 blocking findings: F1, F2, F3, F4.
- fit to the plan rulings: fit_with_fixes -- Д, К, Л and З are applied. The gaps are F4 (Л), F5 (Д rung) and F6 (Д `other`).
- old quotes: fit -- 39 of 39 found once (list below).
- t-9211 rows vs ruling rows: fit_with_fixes -- every row of these cards has a ruling. Two sibling counts are wrong (F11).
- third question: fit -- six answers judged below.
- seams with p1a/p1b: blocker -- F3, F7, F8 and F9 write the same thing differently from a sibling.
- one road: fit_with_fixes -- the waiver goes through `ask.py` here but through `run_stage.py` in p1b (F3). A gap waiting on decisions is F10 (C0-4 producer).
- factory node (`project differs:` / `free agent:`): fit -- C7, C13, C17, C18, C21, C23, C25, C27, C29 and C31 cover all 10 cards.
- VARIETY: fit_with_fixes -- the walk has 13 axes. Axis 9 must carry decision 1's two exclusions (F1, F2).
- architecture (AR-n): fit_with_fixes -- AR-1, AR-8, AR-9, AR-15 and AR-27/28 are named. AR-9 is missed at the outward exit (F4b). A producer leaves while a reader stays (F12).
- tests: fit_with_fixes -- the new K rows (C3-1 K8/K9, C3-2 K5/K6, C3-3 K9/K10, C3-8 K3) each guard one behaviour and duplicate no existing K id. A row for the critical-question exclusion is missing (F2).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- C3-3 still keeps its own copy of the ORDER that p1a rewrites (F7).
- CODE QUALITY: n/a -- spec text, no code.
- class completeness: walked: the over-window refusal in the frame, part 3 and part 2b (found C2-8, F12); the waiver over every `stop` cell in the C3-2 table (found `product` = critical, F2); `other` across reasons, red causes, kinds and rung (F6); the D1/G6.1 predicates across C3-3 and p1a (F7).
- probe: none -- a spec-draft gate with no code and no runner.

## Findings
F1 (blocks; C3-2 C9, frame F3/F7/F15; decision 1). The draft takes Q1 option (b): G6.P can be waived even in a story that writes outward, and only the X5 permission stays. Decision 1 says: when a story writes outward, the stop before the write always stands, and the permission is asked as before. Input: `report` stop waived, story opens an MR. Draft: no report wait, only X5 asks. Decision: the report stop stands. Smallest fix: in F15 and C9, replace "never for the stop before an outward write (X5 permission; Q1)" with "never for the `report` stop (G6.P) in a story with an outward write (delivery to a tracker, MR or any foreign system); there the stop and the X5 permission are asked as before (decision 1)". Mirror it in F3 and F7, and drop Q1 from section 7.

F2 (blocks; C9, F3, F15; decision 1). The `product` stop cell is "`critical` only" (part 3, C3-2 stage table). "Any stop but the outward one" makes it waivable, so a critical question would be answered `approved` from knowledge. Grep `critical` on the draft finds 0 hits (control: `waive` finds 21 with the same grep). Smallest fix: add "a question asked as `critical` is never waived: it is a question, not a stop (decision 1)" to F15 and C9, add a K row to C10 ("K7 a `critical` question with a waiver entry is still asked") and add `critical` to C12's waiver row.

F3 (blocks; C9, F15; seam with p1b C3-6 and C4-1/C4-3 lines; decision 9). p1c keeps the waiver as a "knowledge entry (source = the person's verbatim words)", recorded by `ask.py` as an `approved` answer. p1b keeps it as key `stops_waived` (person-only, set with `--source answer:<qid>`, p1b C3-6 table and the C4-3 line), read by `run_stage.py` with a journal line. Input: a performer runs `knowledge.py add --source "the person said skip the plan"`. p1c's error direction lists only `found:`, so this passes as "verbatim words". p1b ranks it `found` and refuses it. Smallest fix: name the key `stops_waived` (decision 9), require source `answer:<qid>` in C9's adversarial list, and give one mover (p1b C4-1 line; `ask.py` only writes the key).

F4 (blocks; C3-1 C4, ruling Л). "A field holding bytes that are not UTF-8 ... kept byte for byte" cannot be reached. The YAML reader fails on the whole stream before any field exists, so the batch lands in "does not parse as YAML -> refused". Measured: `yaml.safe_load(b'- text: caf\xe9\n')` raises `ReaderError unacceptable character #x00e9: invalid continuation byte`; control `b'- text: ok\n'` gives `[{'text': 'ok'}]`. Foreign content is still refused at intake. Smallest fix: "the batch is decoded with `surrogateescape`; a scalar holding escaped bytes is written to the `.bin`; only a structural YAML error refuses". F4b (fix before apply; F21, AR-9): the refusal of unread content at the outward exit names no door. Add "door: the performer's decoded copy checked, or the person's permission naming the file".

F5 (fix before apply; frame 3 G3.3, ruling Д, P16/P19). `rung` is added to the check (F12, C1), but G3.3 still reads "requirement, level, mode, an obligation". The draft never mentions G3.3: grep `G3.3` finds 0 hits (control: `G5.3` finds 10). A check with no rung passes the gate, i.e. a level not mapped to a rung. Smallest fix: one more row change, G3.3 "... level, `rung`, mode ...".

F6 (fix before apply; F19, C14, C19/C20, frame 3 X6). The red-cause and expectation-kind `other` values are called "provisional, routed up" only in prose and K rows. G5.1 ("cause from `red-causes.yaml`") and G3.1 are met by `other` as a file row. X6's `over` column ("rows with `reason`") does not cover `reds` or `expectations`, and `gate-rules.yaml` has one row per frame-3 id, so no rule keeps them provisional. `rung: other:` is not routed at all, against the draft's own AR-27/28 line. Smallest fix: widen X6's `over` to "rows with `reason`, `reds.cause: other`, `expectations.kind: other`" and say `rung: other` is judged at G3.C.

F7 (fix before apply; C3-3 C15, seam with p1a). p1a section 5 has "C3-3 (predicate `within_budget` and `built_after_last_fix` -> one predicate `doc_seen`, D1/G6.1)". p1a's D1 checks the sha256 of the version the critic read. p1c C15 has "`built_after_last_fix`, `linter_passed` ... D1 reads `built_after_last_fix`". Both describe the same predicate list differently. Same class: C3-3 Delivers still has "ORDER per r2 N4: exit -> `docs_build.py` preview ... rebuilding", and its table row "G6.1, D1 | after_critic, on the built document | ... rebuild", which p1a's new 2c ORDER contradicts (decision 5). Smallest fix: C15 lists `doc_seen` in place of both predicates, and C3-3's ORDER copy points to frame 2c.

F8 (fix before apply; C3-1, C3-2, C3-3; decision 7). The X7 lines (`about: knowledge:<id>` + `outcome`; the `context.py` block; predicate `knowledge_outcome`) land in the same passages that C15, C8 and C5 rewrite. Grep `knowledge_outcome|X7` on p1c finds 0 hits (control: `doc_seen` on p1a finds 1). Smallest fix: C15's new list also carries `knowledge_outcome`, and C5/C16 keep K ids free for p1b's rows. The applier merges them in one round.

F9 (fix before apply; F11, F17, C9, C32; decision 9; seam with p1b C3-6). Result places, `parallel_max` and the test timeout are called "a code-read key, C3-6", but no key id is named. p1b's key list has none of them: grep `parallel_max|test_timeout|result_place|evidence_place` finds 0 hits (control: `stops_waived` finds 10). Smallest fix: name them (e.g. `result_places`, `parallel_max`, `test_timeout_s`) with their readers (`run_stage.py`, `run_tests.py`, `record.py check`) and add the rows to p1b's C3-6 table.

F10 (fix before apply; F21, section 5; decision 10). "producer: Q2" should now read "producer: C0-4 `arm.py prepare` (decision 10)". C0-4 appears only in fork Q2 (1 hit), so section 5 needs a C0-4 amend line. Roots there come from the measuring card, not from findings (2e).

F11 (non-blocking; section 3). t-9211 has 7 C3-5 rows (templates, manual_pass_report, trace outcomes, bug form, budgets, language, export), but the draft says "C3-5 rows (6)". It has 5 C3-6 rows (keys, repositories, accept_target, closed list, absent keys), but the draft says "(4)". Smallest fix: write 7 and 5.

F12 (non-blocking; F16/C8, part 2b C2-8). C2-8 says "a context over the host window -> that stage `unmeasured: no_move` (part 1 2a)". F16 removes that trigger, so C2-8 keeps a reader with no producer. Grep `C2-8` on the draft finds 0 hits (control: `C2-5` finds 6). Smallest fix: add a section 5 line for C2-8: "over window -> by reference, journaled `over window` line".

F13 (non-blocking; F22, seam with p1a). p1a's ruling row "C3-5 / bug form" says "the record's `bugs` fields and G5.3 stay". Decision 5 gives G5.3 to p1c, so p1a's row should name p1c's F22. On substance: F22 drops code presence of `fact` and repro, which are fields of the record (position 3, not a project form), and moves them to the G6.C critic. G5 has no critic, so a bug with no repro reaches G5.P unseen. Smallest fix: keep "fact, repro present" in G5.3 (data; presence), and leave only the written-out form to the project.

## Old quotes checked (count in their file)
Matched first-to-last words inside one paragraph; count 1 each: F1, F2, F3, F5, F6, F7, F8, F9, F12, F13, F14, F15, F16, F18, F20, F21 anchor, F22 (frame); F23 (RULES); C1, C2, C3, C4, C5, C6, C8, C10, C11, C12, C14, C15, C16, C19, C20, C32 (part 3); C22, C24, C26, C28, C30 (part 2b). F7's last words alone appear 3 times, but the passage appears once. Anchors: `Header:` 1, `The \`exit\` column` 1, `- error direction` in part 3: 1.

## t-9211 rows vs ruling rows
t-9211 has 74 table lines. For these cards: frame 33 (section 3 has 30 lines, with "2d documents, templates, budgets, forms" covering 4), C1-5 1, C2-1..C2-5 7, C3-1 5, C3-2 5, C3-3 4, C3-4 2, C3-8 1, small choices 1. That makes 59 rows, all ruled. Sibling rows are named (with the miscount in F11), plus one added row (C4). Every row has a ruling.

## Third question
- `record.py` (helper of the record form + gate on writers): correct per plan З. The open `level` and the kept bytes depend on F4.
- `rows.py` (small helper, W1 at build): correct. The launch refusal names the agent-led door (AR-9).
- `context.py` (kept by W-353, size refusal leaves): correct. No launch is refused over the window (C8, C11). Seam F8.
- `exit_check.py` (gate): correct. The predicate list collides with p1a and p1b (F7, F8).
- `world.py` (helper of gate X3): correct.
- `pages_check.py` (build only, untouched): matches the plan table.

## Spot-checks
К and W-353 passages hold. No craft page names a runner, tracker or language as a requirement: the grep over C2-1..C2-5 hit only the example-only rules (C2-1, C2-2, C2-4), which is its own positive control. Comparison gets no pass, permission or root.

## Trail
Read whole: draft, plan v4, t-9211; frame lines 17-210; part 3 C3-1..C3-3, C3-8; part 2b and RULES, p1a, p1b by grep. Ran: q.py (39 quotes, count 1 each); the PyYAML probe (F4); the greps with controls.
