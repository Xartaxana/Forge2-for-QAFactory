# Draft t-10012JGZ, revised by t-10019JGZ: one work tracker, phase 4 (cleanup: plan.json and the texts that state the order of work)

## Revision r1 (verdict forge/specs/reviews/20261209-one-tracker-p4-plan-review.md; Lead: F9 (b), F10-F15 (a), F16 (a) widened)

Section 1 is touched, so the file is rewritten whole.
- F1 -> N7 for F9 (b): `git mv` to forge/archive/20261209-board-plan.json with a sha256 byte check; step 0 gone; I11 restated; K-l dropped; comment on CARRIED_RE; CARRIED_PREFIX deleted; test row 2 redone -> 1, 2 row 1, 3, N7, E17-E21, 8 s3, 10
- F2 -> N9 commit carries the two `rule-reworded:` lines; DoD runs rule_cuts.py -> N9
- F3 -> K-h fullmatches the exact line STATE_LINE (`re.escape`); K-i also reds other `state:` lines (class sibling, s9); the adversarial line joins the N9 table -> 1, N9, E24
- F4 -> N8 drops "phase 0 is in work" (README line 3); measure gains `phase [0-9]+ is in work` -> 3, N8, 6, 7, s6
- F5 -> 16 carried records (394 lines, 595 places); BOOT line 88 bytes, BOOT 20 shorter -> 1, 3, N9, 6, 9
- F6 -> N7 DoD Grep list redone (base 18 hits in 4 files) -> N7, 6, 9
- F7 -> N7 scope row cut; N9 names BOOT_OK and the word rows 96, 99 replace -> N7, N9
- F8 -> F14 stays (a); F14 (b) offered to the Architect with the critic's reason -> N9 gate, 10
- F9 -> F16 names the craft roadmap report; the work-row premise withdrawn; the spec-walk plan.json line joins N8 -> C13, N8, 6, 10
- siblings (delete for plan.json) -> C12, section 3 title, N7, E19-E21, 6, 9: all say moved

Brief: forge/specs/20261209-one-work-tracker-plan.md (v6, W-475HOU): Phases row 4, "Что меняется", "Чего план сознательно не делает", "Ответы владельца". Inputs: forge/specs/drafts/20261209-one-tracker-p1-3-draft.md (its phase-4 deferrals); scout table (1) of forge/specs/reviews/20261209-t-9980JGZ-work-carriers.md (8 carriers); the Lead's readers list /tmp/claude-0/s/162320899550/scratchpad/tq1-1/ctx4.txt.
designer: this file once accepted. manifest-skip: none.
Base: main after N5 and N6 merge (this checkout: serve.py, test_serve.py hold no plan.json, Grep 0, control answers.py 1). Each node its own PR (W-471HOU). Keys go on from the phases 1-3 draft: N7..N9, E17.., I10.., F9...

## 0. Contradictions in the brief and dispatch

- C8. Check 2 wants 8 carriers -> 1, but the plan keeps two: the owner-words registry ("Не трогает реестр слов владельца") and the archive plan's "Порядок фаз" (history; check_coverage.py reads its phase keys). 6 carriers are live text (section 7). F12.
- C9. The plan lets the designer pick "remove or print" for FACTORY section 13 and the BOOT line; the dispatch makes both proposed text (Architect's document, boot file). Road by cost (pointer, s1), words to the Architect (N9 gate, F13, F14).
- C10. The non-goal "rule files are not cleaned (W-474HOU (1))" meets three readers that say a state line goes on BOOT: forge/COORDINATOR.md (Journal), .claude/skills/session-handoff/SKILL.md, forge/carriers.json row 6. F13 (a) keeps a state line (a pointer); K-h and K-i keep state off it (F3).
- C11. Not in the brief: words.py::boot_findings demands `phase <n>: <state> -- <date>` exactly once (EXEMPT[1]; card B1 K2); N9 changes the check with the line.
- C12. Not in the brief: import-board is the only writer of `doc` (add and set take no --doc); L-394JGZ has `doc: board/plan.json`, which check_coverage.py asserts. Moving plan.json reds it; removing import-board leaves `doc` with no producer. N7 adds `--doc` and repoints L-394JGZ.
- C13. "4 specs": 5 files in forge/specs name plan.json outside reviews (ins1 draft 2, spec-walk plan 1, prestart-gaps part2 draft 3, the one-tracker plan 4, drafts/p1-3 21; Grep count). Four are records: unchanged. The spec-walk plan's line naming `forge/board/plan.json` as a code reader is live and goes stale: N8 edits it (review F9).

## 1. Section 1: variety, invariants, checks

variety: none -- a forge cleanup; no factory/ path and no customer project reads the work list, the board, BOOT or FACTORY section 13. project differs / free agent: not asked (not a factory node). factory/ invariants touched: none.

Invariants (I1-I9 of the phases 1-3 draft stand; each DoD re-checks those it touches):
- I10 one place: after phase 4 the measure (section 7) lists forge/worklist.yaml alone.
- I11 history resolvable: every `carried` value `forge/board/plan.json@ba28d47ef877` (16 records; the string stands on 394 lines in 595 places: 16 carried, 2 reason, 577 note) names the bytes now at forge/archive/20261209-board-plan.json. N7's byte check proves it once: sha256 of the archived file = sha256 of `git show ba28d47ef877:forge/board/plan.json` (critic t-10017JGZ: 18f6fe5f6b92... at HEAD, ba28d47 and origin/main). The sha is not on origin/main (is-ancestor exit 1), so nothing resolves it through git.
- I12 history untouched: no forge/archive file and no owner-words.yaml record is edited; a move into forge/archive is a byte-identical rename or a verbatim block.
- I13 every field has a producer: `doc` gets add/set before import-board leaves.
- I14 BOOT stays valid: `words.py check` green; boot_page 5120 (forge/budgets.json) not raised (68 bytes against 88: BOOT 20 shorter); rule-cuts green by the commit lines (F2).
- I15 rule files unedited (W-474HOU (1)): CLAUDE.md, forge/COORDINATOR.md, .claude/agents, .claude/skills untouched; their "state line" texts stay true (F13 a).
- I16 one road (axis 1): BOOT and FACTORY point at the store, never copy the order (s1); the BOOT pointer admits no free text (K-h, K-i).

Checks added, altered or removed (owner; class):
- K-h words.py: the required exempt line becomes ONE exact line, the constant STATE_LINE (Architect's accepted text; proposed `state: order, milestones and priority of work -- forge/worklist.yaml`); EXEMPT[1] = `re.compile(re.escape(STATE_LINE))`, fullmatch as now; data (code), text by the Architect (judgment); presence.
- K-i words.py: a BOOT line that is not exempt and starts `phase <n>:` or `state:` is red ("order of work on BOOT"); data; shape. Guards I10 against the rule text that still tells sessions to write a state line.
- K-j words.py::cite_findings: the `forge/board/plan.json` scope exemption removed; data; xref.
- K-k worklist.py add/set `--doc`: doc_problem (relative to forge/, 1-200 characters); data; shape. Existence stays check_coverage's.
- K-l dropped (r1, F9 b): no check reads git for `carried`; CARRIED_RE keeps the shape check. The key stays retired.
- Removed with import-board: the phases 1-3 draft's K-f refusals.

Direction of error: K-h and K-i gate the push (CI `words` under `all-green`) and err RED on no pointer, two pointers, an edited pointer, a `phase <n>:` line, any other `state:` line (door: state goes into the store through worklist.py; a new pointer text needs the Architect and STATE_LINE in the same commit). `Phase 1:`, `State:` or `phase 1` with no colon pass (s8). K-k errs REFUSED (store bytes unchanged). N7's byte check errs STOP before commit (E17).
Adversarial inputs: the pointer plus `phase 2: x -- 2026-12-10`; `state: phase 2 open, N7 next -- forge/worklist.yaml` in place of and beside the pointer; the pointer naming another file; `--doc` absolute, `forge/`-prefixed, `..`, 201 characters, a backslash; `import-board` after N7.

## 2. The eight carriers: fate and the invariant each protects

| # | carrier (table (1)) | fate | node | invariant |
|---|---|---|---|---|
| 1 | forge/board/plan.json | MOVED by `git mv` to forge/archive/20261209-board-plan.json, sha256 checked against `git show ba28d47ef877:forge/board/plan.json` (F9 b) | N7 | I1, I10, I11, I12 |
| 2 | forge/worklist.yaml | STAYS: the one place | -- | I1, I2, I10 |
| 3 | forge/owner-words.yaml | STAYS untouched: her words, not a queue (plan: "Не трогает реестр") | -- | P27, I12 |
| 4 | forge/specs/do-koda-fabriki.md | MOVED to forge/archive/do-koda-fabriki.md (rename 100 %); citations resolve by words.archive_twin | N8 | I10, I12 |
| 5 | spec-walk plan, "Что осталось до старта кода фабрики" (with "Состояние на 09.12.2026") | MOVED verbatim to forge/archive/20261208-spec-walk-light-plan-remaining.md; one POINTER line stays (F15) | N8 | I10, I12; open items keep a record |
| 6 | forge/FACTORY.md section 13 (phase table 0-4) | a POINTER to the work list; Architect's text (F14) | N9 | I10, I16 |
| 7 | archive plan 20261125-forge2-light-factory-plan.md, "#### Порядок фаз" | STAYS (history; check_coverage keys, words.PLAN keys; F12) | -- | I12 |
| 8 | forge/BOOT.md `phase 1: ... -- 2026-11-27` | the POINTER line STATE_LINE; Architect's text (F13) | N9 | I10, I14, I15, I16 |

## 3. plan.json: its remaining readers, each with its change (the file moves to forge/archive)

| reader | what it reads | change |
|---|---|---|
| forge/board/serve.py, forge/tests/test_serve.py | nothing since N5 (Grep 0) | none |
| forge/tools/worklist.py import-board (PLAN_REL, CARRIED_PREFIX, plan_read, plan_sha, RAW_STATES, shape_causes, id_causes, import_state, import_stage, import_card, import_plan, import_report, cmd_import_board, parser row, COMMANDS row, docstring line) | the file, once | DELETED (F11); CARRIED_PREFIX's only reader is cmd_import_board (review F1). KEPT: CARRIED_RE (gains the comment), `carried` in STATE_FIELDS, record_problems' carried check, column_of, new_record, change_field |
| forge/tests/test_worklist.py | test_import_board_world, _refusals, _refuses_her_number, _once_and_dry_run, their plan helper | DELETED; the carried-shape test kept |
| forge/tools/words.py::cite_findings | literal `"forge/board/plan.json"` | removed: `rel != WORKLIST` (K-j) |
| forge/board/answers.py BOARD_ANSWER `"forge/board/plan.json#question?"` | a parse key of board-answer carriers (serve.py writes `BOARD_ANSWER + urlencode(...)`) | KEPT as a key plus one comment line (F10) |
| forge/worklist.yaml L-394JGZ `doc: board/plan.json` | check_coverage asserts it | `set --doc` through the tool (N7) |
| forge/worklist.yaml `carried` (16 records) | history | unchanged; bytes are the archive file (I11) |
| forge/owner-words.yaml (4 carriers, 4 executed_in `forge/board/plan.json · L-n`) | provenance | unchanged; words.py judges only `file:line` carrier tokens |
| README.md | no plan.json (Grep 0; control `Status:` 1) | do-koda sentence and "phase 0 is in work" leave (N8) |
| spec-walk plan, the code-readers line | live prose | N8 marks it as before phase 4 |
| forge/specs/** other (4 files, C13), forge/archive/** (148 files) | prose | unchanged |

## 4. Nodes

Order: N7 and N8 in parallel (disjoint owns; forge/worklist.yaml only through worklist.py); N9 after N7 (shared words.py, test_words.py) and after the Architect accepts its text. Every node: one narrow pytest run after the last edit. N7 and N9 touch MECHANISM paths: their commits carry the axis block of forge/COORDINATOR.md (Cost of a mechanism) and a `tier:` line.

### N7 (phase 4): plan.json moved to forge/archive; its code readers follow

owns: forge/board/plan.json -> forge/archive/20261209-board-plan.json (git mv), forge/tools/worklist.py, forge/tests/test_worklist.py, forge/tools/words.py, forge/tests/test_words.py, forge/board/answers.py (one comment), forge/worklist.yaml (through worklist.py only)
- `git mv forge/board/plan.json forge/archive/20261209-board-plan.json`; byte check: `git show ba28d47ef877:forge/board/plan.json | sha256sum` and `sha256sum forge/archive/20261209-board-plan.json` print one digest (expected 18f6fe5f6b92...). A mismatch or a failing `git show`: stop before commit, hand back `snag: carried bytes not provable -> I11 breaks -> the Lead names the source commit` (E17).
- worklist.py: delete the import-board names of section 3, CARRIED_PREFIX included; drop `--dry-run` from the store_true tuple if no other subcommand takes it; delete helpers left with no caller (Grep each; `git` stays). One comment line above CARRIED_RE: `# carried names bytes now at forge/archive/20261209-board-plan.json (git mv, phase 4; import L-219HOU)`.
- worklist.py: `--doc PATH` on add and set; refused by doc_problem with its text; `set --doc none` drops the field; usage lines name it. MERGE_RULES has `doc` (I5).
- Store, same PR: `python -B forge/tools/worklist.py --session <S> set L-394JGZ --doc specs/20261209-one-work-tracker-plan.md`.
- words.py::cite_findings: `rel not in (WORKLIST, "forge/board/plan.json")` -> `rel != WORKLIST`.
- answers.py, above BOARD_ANSWER: `# a parse key of board-answer carriers in forge/owner-words.yaml, kept after the board file moved to forge/archive (phase 4); never opened as a path`.
test (strongest first):
- test_set_doc (one table, `box`): add and set `--doc specs/x.md` stored; `set --doc none` drops it; `/x`, `forge/x`, `a/../x`, 201 characters, a backslash -> refused with doc_problem's text, store bytes unchanged (hash). expected from: doc_problem, K-k.
- test_carried_after_import_board: `worklist.py import-board` exits 2 (invalid choice); a done record carrying `forge/board/plan.json@abc1234` -> `check` exits 0, no line names it. expected from: I11, F11.
DoD: both digests equal, printed in the hand-back; `git diff --stat -M HEAD~1` shows the rename at 100 %; `python -B -m pytest forge/tests/test_worklist.py -q -k "doc or carried or import"`; `python -B -m pytest forge/tests/test_words.py -q` (row 78 "only forge/worklist.yaml is skipped" witnesses K-j); `python -B forge/tools/worklist.py check` green; `python -B forge/board/check_coverage.py` prints its line, no assertion; `python -B forge/tools/words.py check` and `python -B forge/tools/refs.py check`: no red absent at the base; Grep `(?i)plan\.json` over forge/ glob `*.py`: worklist.py 2 lines (CARRIED_RE comment, record_problems' text), answers.py 1 (BOARD_ANSWER), test_worklist.py at most 3 (carried values), nothing else (control at the base: 18 hits in 4 files, answers.py 1, test_worklist.py 9, words.py 1, worklist.py 7).

### N8 (phase 4): the order documents leave the live tree

owns: forge/specs/do-koda-fabriki.md -> forge/archive/do-koda-fabriki.md (git mv), forge/specs/20261208-spec-walk-light-plan.md, forge/archive/20261208-spec-walk-light-plan-remaining.md (new), README.md, forge/worklist.yaml (through `worklist.py add` only)
- `git mv forge/specs/do-koda-fabriki.md forge/archive/do-koda-fabriki.md`, bytes unchanged.
- Spec-walk plan: the block from `## Что осталось до старта кода фабрики` to the file's end (`### Состояние на 09.12.2026` included) moves verbatim to the new archive file under one head line: `Перенесено из forge/specs/20261208-spec-walk-light-plan.md при уборке фазы 4 плана одного трекера: порядок и состояние работ живут в forge/worklist.yaml.` In its place: `Остаток работ и их порядок — в списке работ (доска, \`python -B forge/tools/worklist.py list\`); прежний раздел — forge/archive/20261208-spec-walk-light-plan-remaining.md.`
- Spec-walk plan, the line "Кто читает части спецификации кодом": `доска фабрики (\`forge/board/plan.json\`)` -> `доска фабрики (\`forge/board/plan.json\` до фазы 4 плана одного трекера; порядок работ теперь в \`forge/worklist.yaml\`)`; the rest stays (review F9).
- Open items of the moved block, each mapped to an open record id in the PR text: O3 (agree the revocation, pass the scenario again); the manual pass of the five unlike projects; the repeat of the 27-28 November scenarios (W-219, W-222); the owner's approval of forge/FACTORY.md (L-204HOU is `done`: add branch unless an open record covers it). One with no open record: `worklist.py --session <S> add --kind task --topic <t> --text <en> --title-ru <ru> --milestones precode`.
- README.md: drop `Обязательные зависимости описаны отдельно в [решениях о порядке работ](forge/specs/do-koda-fabriki.md).` (rest of N5's line stays); line 3 `Status: the plan is approved; phase 0 is in work. The light factory itself is not built yet.` -> `Status: the plan is approved. The light factory itself is not built yet.`
test: none -- documents and a rename; witness: section 7 lists none of do-koda, the spec-walk plan, README.md; Grep `do-koda|phase [0-9]+ is in work` over README.md 0 (control `Status:` 1).
DoD: `git diff --stat -M` shows the rename at 100 %; the archive file's body equals the removed block byte for byte (script); `words.py check` and `refs.py check`: no red absent at the base (do-koda reads as archived); the open-item map in the PR text.

### N9 (phase 4): FACTORY section 13 and the BOOT state line become pointers (the Architect's text)

Gate: dispatched only after the Architect accepts or replaces both texts; the builder applies them verbatim; STATE_LINE, BOOT_OK line 2, the word rows 96 and 99 replace and the second rule-reworded gist follow the accepted BOOT line (E28). The Architect is offered F14 (b) with review F8's reason (section 10); F14 (a) stands unless taken.
owns: forge/FACTORY.md, forge/BOOT.md, forge/tools/words.py, forge/tests/test_words.py
- PROPOSED FACTORY.md section 13 (verbatim; the table goes, the three paragraphs after it stay under F14 a):

```
## 13. Что строится и в каком порядке

Порядок работ, вехи (фазы и контрольные точки на одной временной оси) и номера по порядку живут в одном месте — в списке работ `forge/worklist.yaml`; их показывают доска и `python -B forge/tools/worklist.py list`. Своей нумерации фаз в этом документе нет.
```
- PROPOSED BOOT.md line in "Decisions and state", replacing `phase 1: the forge 2 skeleton is being built; the session moved to forge 2 -- 2026-11-27` (88 bytes): `state: order, milestones and priority of work -- forge/worklist.yaml` (68). The start-condition line above it stays.
- words.py: `STATE_LINE = "state: order, milestones and priority of work -- forge/worklist.yaml"`; EXEMPT[1] = `re.compile(re.escape(STATE_LINE))`. boot_line, after the exempt loop, before the `(plan ...)` branch: `re.match(r"(phase \d+|state):", s)` returns `order of work on BOOT: it lives in forge/worklist.yaml (door: a milestone or number through worklist.py)`. Id checks stay first; "exactly once" unchanged; the docstring names the class.
- Commit message (F2): `rule-reworded: "the forge 2 skeleton is being built" -- "order, milestones and priority of work"` and `rule-reworded: "the session moved to forge 2" -- "order, milestones and priority of work"`.
test (strongest first):
- test_boot_state_line (one table): pointer once -> 0 red; absent -> `exempt line 2 must stand exactly once, found 0`; twice -> `found 2`; `phase 2: x -- 2026-12-10` beside it -> `order of work on BOOT`; `state: phase 2 open, N7 next -- forge/worklist.yaml` in its place -> `found 0` and `order of work on BOOT`; that line beside it -> `order of work on BOOT`; the pointer naming `forge/plan.md` -> `found 0`. expected from: F13 (a), K-h, K-i.
- `BOOT_OK = ("decided by the owner: forge/owner-words.yaml\nstate: order, milestones and priority of work -- forge/worklist.yaml\n# Heading\n" "## Sub\na plan line (plan 3.2)\n")`; rows 96 and 99 replace `"priority"`, not `"build"` (expected `BOOT.md:2: ...` unchanged; reasons say "exempt state line"); other BOOT rows stay green.
DoD: `python -B -m pytest forge/tests/test_words.py -q -k boot`; `python -B forge/tools/words.py check`: green on BOOT; `python -B forge/tools/rule_cuts.py --root . --base <N9's base commit>` exits 0 with `2 covered` (critic measured); `wc -c forge/BOOT.md` at most 5120; section 7 prints `forge/worklist.yaml` alone (after the last of N7-N9 merges; the Lead runs it if N9 lands first).

## 5. Edges

- E17 the byte check fails (ba28d47 unreadable after a gc or in a fresh clone, or a digest mismatch): N7 stops before commit; the main checkout holds the object (critic: cat-file 0). I11.
- E18 a shallow clone (CI: 1000 commits) lacks ba28d47: nothing reads it; the bytes are the archive file; `check` judges carried by shape only. CI green.
- E19 a branch cut before N7 that edits forge/board/plan.json: rename detection may carry the edit onto the archive file with no conflict. No writer exists after N4 and N5 (Grep 0 in serve.py); a diff under forge/archive is visible in review (I12).
- E20 the owner's board on a checkout still holding the file: serve.py never reads it; the next pull moves it.
- E21 a record whose doc or ref source names a moved file: check_coverage asserts. Measured: L-394JGZ only (`"(doc|source)": "[^"]*board/[^"]*"` 1; none names do-koda or the spec-walk plan; control `"doc": "worklist.yaml"` many). N7 repoints it.
- E22 owner-words carriers `forge/board/plan.json#question?...`: opaque keys, never opened (F10 a).
- E23 a citation of forge/specs/do-koda-fabriki.md: words.twin_state reads it as archived.
- E24 a session follows COORDINATOR's state-line rule: `phase 2: ...` or a second `state: ...` line -> K-i red; an edited pointer -> K-h red (`found 0`). I10, I16.
- E25 N9 merges before N7 or N8: the Lead runs the measure after the last merge.
- E26 build records added before N7 have no doc; after N7 `add --doc` gives one.
- E27 words.py's citation count drops by plan.json's W-ids (forge/archive is skipped): a printed count only.
- E28 the Architect replaces the BOOT text: STATE_LINE, BOOT_OK, the rows 96/99 word and the gists follow; a gist under `gist_min` words reds rule-cuts, so the builder re-runs rule_cuts.py.

## 6. Readers of every touched file

Lead's list (ctx4.txt, `dispatch.py context --all` at b98d9cbb: plan.json, do-koda, spec-walk plan, FACTORY.md, BOOT.md, README.md, answers.py) answered line by line; files the draft adds by Grep.

| file (readers outside owns) | reader | answer |
|---|---|---|
| forge/board/plan.json (153) | 148 under forge/archive | unchanged (cite the old path) |
| | serve.py, test_serve.py; worklist.py, test_worklist.py, words.py | unchanged (N5); N7 (section 3) |
| forge/archive/20261209-board-plan.json (new) | words.py (EXEMPT_DIRS skips forge/archive); check_coverage (glob `*light-factory-plan.md` misses it, critic); section 7 (excluded) | not judged |
| forge/specs/do-koda-fabriki.md (3) | 3 under forge/archive/reviews | unchanged; resolves as archived |
| | README.md (outside READER_ROOTS, Grep) | N8 |
| | forge/owner-words.yaml 5, forge/worklist.yaml 2 (RECORDS) | unchanged (archived twin) |
| forge/specs/20261208-spec-walk-light-plan.md (25) | 25 under forge/archive | unchanged: they link the file, not the section (Grep `(?i)что-осталось` 0 outside the plan and two reviews) |
| forge/FACTORY.md (21) | 17 under forge/archive | unchanged |
| | session_start.py (prints the path) | unchanged |
| | words.py::factory_design_findings, test_words.py | unchanged: the text cites no W/D id |
| | forge/worklist-rows.yaml (epic sources, no anchor) | unchanged (`(?i)FACTORY\.md#` 0; control 22 hits in 14 files) |
| forge/BOOT.md (83) | 63 under forge/archive | unchanged |
| | architect.md, boot-diet SKILL.md, CLAUDE.md, PRINCIPLES.md | unchanged (route to BOOT) |
| | COORDINATOR.md, session-handoff SKILL.md, carriers.json (state line) | unchanged: a state line stays (F13 a); state there reds (E24) |
| | budgets.json (boot_page 5120, rules_coordinator 60416) | unchanged; BOOT 20 bytes shorter |
| | calibration.md (rows 33(h), B1) | unchanged |
| | session_start.py (prints BOOT) | unchanged code; output 20 bytes shorter |
| | rule-cuts.json `files` via rule_cuts.py | unchanged; N9's commit lines (F2) |
| | mechanisms.json, refs.json | unchanged (no row names the line) |
| | test_hooks.py, test_rule_cuts.py, test_seeded.py, test_start_tools.py, test_token_tools.py | unchanged (`phase 1:` hits test_words.py only) |
| | words.py, test_words.py | N9 |
| README.md (62) | 60 under forge/archive | unchanged |
| | test_refs.py, test_words.py (`README.md:12` in fixtures) | unchanged |
| forge/board/answers.py (3) | 3 under forge/archive | unchanged |
| | serve.py, worklist.py (importers) | unchanged: a comment |
| forge/tools/worklist.py (import-board names: 48 hits in 5 files) | test_worklist.py 14 | N7 |
| | serve.py 1 (N4's guard comment) | gone since N5 |
| | refs.json 1, owner-words.yaml 1 | prose: unchanged |
| | `--doc`: test_worklist.py box; foreign_write.py (owner-set argv only); the pane (view --json) | N7; unchanged; unchanged |
| forge/tools/words.py (EXEMPT, STATE_LINE, boot_line) | test_words.py | N7, N9 |
| | measure/runs/forge-roles/critic/20261126/set/T5/input/change.diff (frozen EXEMPT) | unchanged (exam input, W-375) |
| forge/archive/20261208-spec-walk-light-plan-remaining.md (new) | words.py skips forge/archive; check_coverage glob misses it | not judged |
| forge/worklist.yaml (the tool) | read_store readers (board, list, line, view, check_coverage, session start) | unchanged code; L-394JGZ doc, N8's records |

Blind spots of the critic's readers-search line:
- transitive: check_coverage via doc fields (E21), session_start via BOOT and `line`, the board's `/source` allowlist via docs (L-394JGZ would 404 without N7), words.py rule_files (forge/archive skipped), rule_cuts.py via rule-cuts.json (F2).
- a built path or name: BOARD_ANSWER (F10), words.py's literal (K-j), PLAN_REL and CARRIED_PREFIX (deleted). Grep `(?i)plan\.json` over forge/ `*.py`: 18 hits in 4 files (section 4 N7); forge/archive 148 files; .claude, factory, measure/tools, .github, CLAUDE.md, AGENTS.md: 0 (control `(?i)BOOT\.md` 7 hits in 4 files).
- a pinned value: `phase \d+: .+ -- \S+` (EXEMPT) 1 live hit plus BOOT_OK; BOOT_OK's `build` in rows 96, 99 (F7); `plan\.json@ba28d47ef877` 394 lines = `plan\.json@[0-9a-f]+` 394 (one sha).
- a short stem: `board`, `phase`, `state`; the measure and K-i are anchored.
- prose out of scope: specs naming plan.json (C13; the spec-walk line in N8), factory-security plan ("Место в порядке фаз плана фабрики — 7а"), spec part5 ("after B1 the state line is BOOT's"), forge/specs/reports/20261128-factory-craft-roadmap.md ("приёмке фаз 0–10", "предусмотрены в фазе 5"): F16.
- stale base: base 51b95e27 is origin/main: no (origin/main 4f54aab9 at the last fetch). Nodes cut from main after N5 and N6.

## 7. Success measure (plan check 2: 8 places with order -> 1) as a command

```
git grep -lE '^[|] Фаза [|] Что [|] Состояние [|]|^phase [0-9]+: |phase [0-9]+ is in work|^## Порядок работ|^## Что осталось до старта кода фабрики|"milestones": [[]' -- . ':!forge/archive' ':!logs' ':!forge/specs/reviews' ':!forge/specs/drafts' ':!forge/tests'
```
Expected after N7-N9: `forge/worklist.yaml` alone. Positive control (Grep tool, same pattern and exclusions): forge/BOOT.md 1, forge/FACTORY.md 1, forge/board/plan.json 184, the spec-walk plan 1, do-koda 1, forge/worklist.yaml 183 (critic reproduced with git grep), plus README.md:3 for the r1 marker (its other hits, the review and a journal line, are excluded): 7 files. The Lead runs the git grep before N7 (expected those 7). Owner-words and the archive plan stay by F12. One marker per carrier: `"milestones": [` (plan.json, store), the table head (FACTORY), the old state form (BOOT), the status phrase (README), headings (do-koda, spec-walk).

## 8. Small choices closed by the designer

- s1 Pointer, not printing: a printed copy is a second carrier needing a freshness check; `worklist.py line` already prints the top at session start (N6).
- s2 L-394JGZ's doc is the one-tracker plan (the board card's design source).
- s3 (r1) no reader of the archive file is added; the byte check runs once in N7.
- s4 `set --doc none` drops the field (the `--milestones none` form).
- s5 archive names: `<plan>-remaining.md` (the live plan keeps its name); `20261209-board-plan.json` by the Lead's ruling.
- s6 README: the do-koda sentence and "; phase 0 is in work" leave; no new pointer on line 3 (N5's line names the work list).
- s7 N7 and N8 in parallel, N9 last; the measure is a DoD command. Offered, not a fork: a CI row running it.
- s8 K-i is case-sensitive with a colon, the old form exactly.
- s9 (r1, F3 class) K-i covers `state:` lines that are not the pointer: else a second free state line passes K-h (found 1); cost one regex alternative and two rows.

## 9. Reading trail and measurements

Read (r0): CLAUDE.md; the brief; the phases 1-3 draft; the scout digest; ctx4.txt; worklist.py (import section, doc_problem, cmd_check, parser, COMMANDS); words.py (constants, rule_files, cite_findings, boot_line, boot_findings); answers.py; check_coverage.py; BOOT.md; FACTORY.md section 13; do-koda (head); spec-walk plan (headings, tail); owner-words.yaml W-466JGZ..W-479JGZ; carriers.json; budgets.json; mechanisms.json; siblings.md; COORDINATOR.md (Cost of a mechanism); dispatch.py MECHANISM, READER_ROOTS, RECORDS; critic.md blind-spot line; history card B1; .gitattributes; N5 head serve.py, README.md.
Read (r1): the review t-10017JGZ; the r0 draft with the rulings; words.py boot_line, boot_findings, EXEMPT, archive_twin, twin_state; test_words.py BOOT_OK, rows 76-100; rule_cuts.py docstring; rule-cuts.json `files`; BOOT.md state lines.
Measured with Grep (no shell; negatives with same-shape controls):
- `(?i)plan\.json` over forge/ `*.py` (r1): 18 hits in 4 files (r0: 25 in 7 before N5 reached this checkout); worklist.py 7 (docstring, import comment, PLAN_REL/CARRIED_PREFIX, two plan_sha texts, a --plan cause, record_problems; CARRIED_RE's `plan\.json` is no literal hit); CARRIED_PREFIX 2 hits (definition, cmd_import_board); test_worklist.py 9 (2 carried-shape, 7 import).
- worklist.yaml: `plan\.json@ba28d47ef877` 394 lines = `plan\.json@[0-9a-f]+` 394; by kind (critic, json): 16 carried, 2 reason, 577 note; `"(doc|source)": "[^"]*board/[^"]*"` 1; `do-koda-fabriki|20261208-spec-walk-light-plan` 2, no doc or source; L-216HOU, L-217HOU `"state": "done"` (state field on their lines).
- BOOT line 88 bytes (by hand = critic's `wc -c`), pointer 68.
- README.md: `phase [0-9]+ is in work` line 3; `(?i)plan\.json` 0 (control `Status:` 1).
- spec-walk plan `(?i)plan\.json` 1 line; craft roadmap `(?i)phase|фаз` 2 lines, design links to the archive plan's phases.
- ba28d47ef877 loose in this checkout (Glob .git/objects/ba/); not on origin/main (Lead, critic: is-ancestor 1).
- import-board names 48 hits in 5 files; `(?i)что-осталось|Что осталось до старта` 3 files; `(?i)FACTORY\.md#` 0 (control 22).
Estimates (the Lead or builder runs): BOOT at most 5120 (`wc -c forge/BOOT.md`); session start at most 9500 (`python -B forge/hooks/session_start.py < /dev/null | wc -c`); this file under 40,000 bytes (`wc -c`; estimate from Grep line-length buckets `.{n}` at n = 25, 75, ... 675, midpoint sum about 33,000 characters plus 17 Cyrillic lines: about 35,000 bytes).

## 10. Forks (ruled by the Lead; owner away, W-479JGZ)

- F9 plan.json. (a) delete, history by `git show` -- fails: the sha is not on origin/main. (b) RULED: `git mv` to forge/archive/20261209-board-plan.json; bytes survive any squash; cost one archive file. (c) keep it in place: breaks check 2, invites a second writer.
- F10 BOARD_ANSWER. (a) RULED: keep the literal as an opaque key plus a comment. (b) a new prefix `forge/worklist.yaml#question?`, both parsed: about 3 lines and a test, two carrier forms. (c) rewrite the 4 old carriers: edits her registry (against I12).
- F11 import-board. (a) RULED: delete it and its tests, keep the carried shape check. (b) keep it: about 150 dead lines, four tests.
- F12 measure scope. (a) RULED: live text only (section 7); the Lead tells the owner "8 -> 1, counted as 6 live -> 1 (plus README's status phrase); the registry and the archive plan stay as records". (b) also strip the archive plan: edits history and check_coverage.
- F13 BOOT state line. (a) RULED: an exact pointer, K-h literal and K-i; no rule file edit. (b) delete the line and amend carriers.json row 6 and two rule lines: needs W-474HOU (1) lifted. (c) print from the store: a second copy (s1).
- F14 FACTORY section 13. (a) RULED: the table becomes the pointer paragraph; the A27, A25 and acceptance paragraphs stay. (b) OFFERED TO THE ARCHITECT (review F8): also cut "Раньше ворот строится тонкий проход" and "Отложено ... до последней фазы": records A27 and A25 carry their placement, so the sentences are a second copy against I16, and "до последней фазы" stands beside "Своей нумерации фаз в этом документе нет". (c) a generated table (s1).
- F15 spec-walk section. (a) RULED: verbatim block to a new archive file, a pointer stays. (b) archive the whole plan: outside this phase.
- F16 order statements outside the 8: factory-security plan ("7а"), spec part5 (state line), spec part2 ("Order (plan «Фазы»)"), forge/specs/reports/20261128-factory-craft-roadmap.md (phases 0-10, phase 5). (a) RULED, widened by review F9: none carries the queue (design dependencies, links to the archive plan's phases); nothing owed, no record; the r0 premise "the specs-cleaning work row" is withdrawn (L-216HOU, L-217HOU `done`). (b) widen N8 to edit them: outside this phase.

Lead rulings 09.12.2026 as carried by r1 (owner away, W-479JGZ; until the owner's word): F9 (b), measured is-ancestor exit 1: N7 moves plan.json by `git mv` with the sha256 check, I11 reads the archive file, K-l dropped, CARRIED_PREFIX deleted; F10 (a); F11 (a); F12 (a); F13 (a), K-h exact and K-i covering `state:` (review F3); F14 (a), N9 waits for the Architect, who is offered F14 (b) (review F8); F15 (a); F16 (a), no record, widened to the craft roadmap report (review F9); the spec-walk plan.json line is edited in N8.
