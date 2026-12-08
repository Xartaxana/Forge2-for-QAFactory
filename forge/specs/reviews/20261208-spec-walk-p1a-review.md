# Review t-9595: spec walk p1a draft (result forms: frame 2d, axis 6, C3-5, C3-7)

Reviewed: `forge/specs/20261208-spec-walk-p1a-result-forms-draft.md` at a9598ad (HEAD f2118ad adds one journal file only; the two spec files are byte-equal to origin/main 4b12a8e: `git diff --stat origin/main a9598ad -- <frame> <part3>` -> empty). Brief: plan v4 rulings А, З, И, the kept-fixed table, forks 1-10.

draft p1a: blocker -- three blocking findings (1, 2, 3); failure_class: capability
plan fit (rulings, forks 1-10): fit_with_fixes -- forks 4, 6, 9 not carried (findings 5, 6, 4)
one road: fit_with_fixes -- `export_md.py` leaves, one writer per artifact; the fixed `form:` line is a fixed form with no road for the project (finding 1)
factory node (C3-5, C3-7 `project differs:` / `free agent:`): fit -- both present, every axis answered; no work left worse than a free agent except finding 1
VARIETY: fit -- unknown form -> default, unknown target -> `md` preview + authorized tool, missing document -> debt with door; no block, no silent default
order invariant (frame 2c): blocker -- the version check has no named producer and does not hash the file on disk (finding 3)
kept-fixed content rows (P21, P9, P18, P20, AR-27): blocker -- all listed in C3-5, but the draft's own `form:` line puts a factory id into every person document against P9 (finding 1)
DUPLICATION AND CONSISTENCY: fit_with_fixes -- G6.1 restates D1 at G6 (note under finding 3); seams with p1b/p1c in findings 4, 6, 7
CODE QUALITY: none found: spec text only, no code in `factory/` (`ls factory`: RULES.md, data/)
tests (C3-5 test line): fit -- one table, a row per key K1-K7; no pins
class completeness: walked the frame's other `docs_build|export_md|budget|templates/` hits (`grep -n -E` over the frame, 13 lines): field readers 2a (still valid: facts read `readiness`), 2a Readers, 2c ORDER, 2d, D1, G6.1, section 8 carried; card index rows C3-5 and C4-8 not carried (finding 9); C3-3 predicate and C3-6 readers are siblings' zones (findings 4, 7)
probe: none -- plan/spec-draft gate, no new behaviour in code, no runner

## Findings

1. BLOCKING. Draft 3.3 (C3-5 "Who writes") and 3.1 (frame 2d): "The document carries one line `form: <the person's word, answer id | project: where found | factory default>`"; section 7 closes its wording. A fixed line imposed on every document, including one written in the project's own form, is a fixed template element on a document a person reads (W-353, ruling А), and the answer id is a factory row id in what the person reads (P9, kept-fixed). Failure: a project report template followed exactly still gets `form: the person's word, Q-7` injected. Smallest fix: record the form taken in the `delivery` row (`form: word:<answer id>|project:<path>|default`), read by the critic and `context.py`; in 3.1/3.3 replace the line with "the document may say in its own words which form it follows".

2. BLOCKING. Draft 3.3 deletes the C3-5 table (per-document `from` sections and fixed sections) and the `q-bug-or-not.md` line, and puts in their place only "a short Markdown skeleton naming the content items below". The items below are the facts lists and the kept-fixed rows; they do not hold the understanding and test-plan items (Sources read/unavailable/tried, What else may be affected, Contradictions, Pyramid decision per level, Techniques, Seams, Non-functional, Regression or "no regression: why" (P24), Environment, Questions to the team) or the bug-form "options with cost". Failure: the builder of `factory/templates/` has no spec for the default forms; section 5 entries A5, A25, A27, A35 ("-> default-form items") point at a list that no longer exists. Smallest fix: keep the table as `doc | from (record) | default form items`, drop only the budget column and the word "fixed"; keep the `q-bug-or-not.md` items without "40 lines, 5 bugs".

3. BLOCKING (order invariant). Draft 3.5 D1 row: "the shown version is the one the critic last read (sha256)"; 3.3: the performer "records it again after each fix round". (a) "Shown version" is not defined as the file on disk: if D1 compares the `delivery` row's hash, a performer who edits the file after the last critic round and adds no new row passes D1, and the person sees a version no critic saw (the adversarial input that 1.3 claims is refused). (b) The "critic last read" hash has no producer: section 5 C4-2 says the critic "records the sha256 of the version it read" but names no record field; C3-1 is named only for the `delivery` row. Smallest fix: D1 text "the sha256 of the file at the check equals the sha256 recorded by the critic's last round (a `critic_findings` round row field `doc_sha256`, written via `critic.py`)"; add that field to the C3-1 entry of section 5 (see 6). Note: G6.1 now restates D1 at G6 for `test_report`; either cite "D1 for `test_report`" or drop the duplication.

4. Seam, C3-3 predicate (fork 6). p1a section 5: "C3-3 (predicate `within_budget` and `built_after_last_fix` -> one predicate `doc_seen`, D1/G6.1)", filed under "other phase-1 dispatches, or no phase -- fork Q4". p1c C15: "`built_after_last_fix`, `linter_passed` (`within_budget` left with the document budgets, frame 2d; D1 reads `built_after_last_fix`)". Two texts for one passage; fork 6 places C3-3 in p1c. Also the C3-2 lines p1a needs ("context.py prints the form taken, the facts path and the destination per result kind") have no passage in p1c (`grep -c -i 'form taken'`: p1c 0; control p1a 4). Smallest fix: p1a section 5 drops "or no phase -- fork Q4" and gives exact new text for p1c C15 (`doc_seen`, reading finding 3's fields) and one C3-2 context line; the Lead applies them with p1c.

5. Fork 9 not followed. Fork 9: "Места результата (документы, свидетельства) ... — ключи в таблице знаний". p1a 3.3 "Where:" and 3.4 name no key for the document place; p1c F11 says "(a code-read key, C3-6; fork Q3)"; the p1b key table has no such row (`grep -n -E '^\| [a-z_]+ \|'` on p1b: 10 rows incl. header, `stops_waived` and `accept_target` present, no document/evidence place key). Failure: D1 and `context.py` read a place nobody stores. Smallest fix: 3.3 "Where:" names the key (e.g. `doc_place`, reader `context.py`, `exit_check.py` D1) and section 5 names the p1b row to add.

6. Fork 4, C3-1 `delivery` row written by no draft. p1a cites it 7 times and defers to "C3-1 ... fork Q2"; p1c (owner of C3-1) has 0 hits for `delivery` row and `target: person` (control: the same grep on p1a -> 7 and 4). Smallest fix: p1a section 5 carries the exact C3-1 field text (`delivery`: `target: person|<target id>`, `doc`, `path`, `form`, `sha256` computed by `record.py add`) for the Lead to put into p1c's C3-1 passage.

7. Seam, C3-6 readers. p1b key table: `accept_target` readers "docs_build.py, export_md.py, exit_check.py", `doc_language` readers "docs_build.py, ask.py". p1a: `export_md.py` leaves (fork 3) and the performer reads `doc_language` through `context.py`. Smallest fix: p1a section 5 gives the two reader cells verbatim (`accept_target`: `context.py`, `exit_check.py`; `doc_language`: `context.py`, `ask.py`) for p1b.

8. Old quote not unique. 3.3 end anchor "| rule 11." -> 4 hits in part 3 (C3-2, C3-4, C3-5, C3-6 test lines). Smallest fix: quote the C3-5 test line's distinct tail "language fallback, template names) | plan 1в, frame 2d; battery on author fields (huge, nested markdown, non-UTF-8, empty) | rule 11." (or name it as the first hit after the start anchor).

9. Draft-local ids in spec text, and the class left in the frame index. New C3-5/C3-7 text says "sha256 by fork Q2" (3 times), 3.5 "only if fork Q3 (a) is taken" (decided by fork 3), and cites "ruling B/Z/D" with no plan key; after apply these resolve to nothing in the spec. The frame card index rows C4-8 ("`f/tools/export_md.py`") and C3-5 ("templates incl. ... C4-8's") stay. Smallest fix: write the decided rules in place of the fork ids; cite `plan spec-walk ruling <letter>`; add the two index rows to 3.5 or name them in section 5 with an executor.

10. DoD (4) is narrower than fork 2. Pattern `40 lines|6144|and N more` misses `2048`, `2 KB`, `5 items`, `5 bugs`, `15 then`. Smallest fix: widen the pattern.

11. C3-7 (3.4): `deps: C3-2.` while the body reads C3-1 (`record.py` delivery row), C3-5 and C3-6; field `forms: [export-cases.md, export-bugs.md, test_report]` mixes file names with a document id. Smallest fix: deps "C3-1, C3-2, C3-5, C3-6"; `forms` all file names or all ids.

## Seam and class notes

- Frame 2c: p1c adds F19 after "Reasons:" and states "ORDER ... hold for a waived stop too"; p1a rewrites the ORDER bullet. Different bullets, additive; the Lead applies both.
- Frame 3: p1c carries G5.3 and leaves D1, G6.1 to p1a (p1c Q4) -- consistent with fork 5.
- Forks 1, 2, 3 followed; 7, 8, 10 outside these cards.
- AR-29: no new text has code parse or check a project form; D1 and G6.1 read presence and a hash, D2 stays an xref over record rows.

## Spot-checks

- Old quotes, `grep -F -c` on their files: frame -- "- Documents, closed: `understanding`, `test_plan`" 1; `absent record section: "not recorded: <section>".` 1; "- axis 6: delivery targets by result kind" 1; "name what was actually delivered." 1; "ORDER at G3, G4, G6: `exit` rules -> `docs_build.py` preview" 1; "Critic-less stop (stages 1, 2, 5): ... -> stop." 1; "Invariant: the person never sees ..." 1; D1 row 1; G6.1 row 1; "- Readers: `context.py`, `exit_check.py`" 1; "`export_md.py`, `dashboard.py`." 1; section 8 line 1. Part 3 -- "- Delivers: `person-docs.yaml` (frame 2d fields)" 1; "| rule 11." 4 (finding 8); "- Delivers: `delivery-targets.yaml`, one row" 1; C3-7 test line 1.
- t-9211 rows of these cards against ruling rows: Frame 2d 4/4, Frame 1 axis 6 1/1, C3-5 7/7, C3-7 1/1, "other way" C3-7 edges and C3-5 language 2/2 = 15/15. Carrier: `grep -c -E '^- (Frame 2d|Frame 1 axis 6|C3-5|C3-7) '` -> 14 (13 rows + "- C3-7 edges"), plus "- C3-5: language" (colon form) = 15; control: the same pattern for all frame/C3 rows -> 72.
- Field rename `template` -> `default_form`: `grep -c '`template`'` over the 18 spec parts -> 1 hit (frame 2d itself); no other reader.
- DoD (2) premise: `grep -c -E '^### C3-[0-9] '` part 3 -> 8; DoD (3) premise: `project differs:` in part 3 -> 0 today.

## Trail

- Read whole: the draft; the plan v4. Read in ranges: frame axis lines, 2a, 2c, 2d, section 3; part 3 C3-5..C3-7; t-9211 rows and "other way"; p1b/p1c at the seams (grep hits, p1c 2c and C15).
- Commands: `git rev-parse` (HEAD f2118ad; origin/main 4b12a8e; spec diff a9598ad vs origin/main empty); the `grep -F -c` loop above; `grep -c` for `delivery row`, `target: person`, `doc_seen`, `built_after_last_fix`, `form taken` over the three drafts (p1a 7/4/1/1/4, p1b 0/0/0/0/0, p1c 0/0/0/3/0).
- Not read: parts 4-10 bodies (section 5 entries taken as listed); `forge/PRINCIPLES.md` (principles as the plan cites them).
